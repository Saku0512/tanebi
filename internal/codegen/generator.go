package codegen

import (
	"fmt"
	"strings"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/semantic"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

// Error reports a source-spanned LLVM generation failure.
type Error struct {
	Span    source.Span
	Message string
}

func (err *Error) Error() string { return err.Message }

// Generate lowers a semantically analyzed Chapter 9 AST into textual LLVM IR.
func Generate(program *ast.Program, analysis *semantic.Result) (string, error) {
	if program == nil || len(program.Functions) == 0 {
		return "", &Error{Message: "program must contain at least one function"}
	}
	if analysis == nil {
		return "", &Error{Message: "semantic analysis result is required"}
	}

	functions := make([]string, 0, len(program.Functions))
	needsExit := false
	for _, function := range program.Functions {
		generator := functionGenerator{function: function, analysis: analysis}
		generated, err := generator.generate()
		if err != nil {
			return "", err
		}
		functions = append(functions, generated)
		needsExit = needsExit || generator.needsArithmeticError
	}

	var module strings.Builder
	module.WriteString("; Target selected by Clang\n\n")
	if needsExit {
		module.WriteString("declare void @exit(i32) noreturn\n\n")
	}
	for index, function := range functions {
		if index > 0 {
			module.WriteByte('\n')
		}
		module.WriteString(function)
	}
	return module.String(), nil
}

type functionGenerator struct {
	function  *ast.FunctionDecl
	analysis  *semantic.Result
	allocas   strings.Builder
	body      strings.Builder
	nextValue int
	nextBlock int
	nextSlot  int
	slots     map[semantic.SymbolID]string

	needsArithmeticError bool
}

func (generator *functionGenerator) generate() (string, error) {
	if generator.function == nil || generator.function.Body == nil {
		return "", &Error{Message: "function must have a body"}
	}
	generator.slots = make(map[semantic.SymbolID]string)
	if err := generator.preallocateVariables(); err != nil {
		return "", err
	}

	returned := false
	for _, statement := range generator.function.Body.Statements {
		if returned {
			return "", &Error{Span: statement.Span(), Message: "statement after return is unreachable"}
		}
		switch statement := statement.(type) {
		case *ast.VariableDecl:
			value, err := generator.generateExpression(statement.Initializer)
			if err != nil {
				return "", err
			}
			symbol := generator.analysis.Declarations[statement]
			if symbol == nil {
				return "", &Error{Span: statement.Name.Span, Message: "missing resolved declaration symbol"}
			}
			slot := generator.slots[symbol.ID]
			fmt.Fprintf(&generator.body, "  store %s %s, ptr %s\n", llvmType(symbol.Type), value, slot)
		case *ast.Assignment:
			symbol := generator.analysis.Assignments[statement]
			if symbol == nil {
				return "", &Error{Span: statement.Name.Span, Message: "missing resolved assignment symbol"}
			}
			slot := generator.slots[symbol.ID]
			value, err := generator.generateExpression(statement.Value)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&generator.body, "  store %s %s, ptr %s\n", llvmType(symbol.Type), value, slot)
		case *ast.ReturnStmt:
			value, err := generator.generateExpression(statement.Value)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&generator.body, "  ret i32 %s\n", value)
			returned = true
		default:
			return "", &Error{Span: statement.Span(), Message: fmt.Sprintf("unsupported Chapter 9 statement %T", statement)}
		}
	}
	if !returned {
		return "", &Error{Span: generator.function.Body.Span(), Message: "Chapter 9 functions must end with a return statement"}
	}
	if generator.needsArithmeticError {
		generator.body.WriteString("arith.error:\n")
		generator.body.WriteString("  call void @exit(i32 1)\n")
		generator.body.WriteString("  unreachable\n")
	}

	name := generator.function.Name.Literal
	if name != "main" {
		name = "ml_user_" + name
	}
	var result strings.Builder
	fmt.Fprintf(&result, "define i32 @%s() {\n", name)
	result.WriteString("entry:\n")
	result.WriteString(generator.allocas.String())
	result.WriteString(generator.body.String())
	result.WriteString("}\n")
	return result.String(), nil
}

func (generator *functionGenerator) preallocateVariables() error {
	for _, statement := range generator.function.Body.Statements {
		declaration, ok := statement.(*ast.VariableDecl)
		if !ok {
			continue
		}
		symbol := generator.analysis.Declarations[declaration]
		if symbol == nil {
			return &Error{Span: declaration.Name.Span, Message: "missing resolved declaration symbol"}
		}
		slot := fmt.Sprintf("%%var.%d", generator.nextSlot)
		generator.nextSlot++
		generator.slots[symbol.ID] = slot
		fmt.Fprintf(&generator.allocas, "  %s = alloca %s\n", slot, llvmType(symbol.Type))
	}
	return nil
}

func (generator *functionGenerator) generateExpression(expression ast.Expr) (string, error) {
	switch expression := expression.(type) {
	case *ast.IntegerLiteral:
		return expression.Token.Literal, nil
	case *ast.BooleanLiteral:
		if expression.Token.Kind == token.True {
			return "1", nil
		}
		return "0", nil
	case *ast.Identifier:
		symbol := generator.analysis.Identifiers[expression]
		if symbol == nil {
			return "", &Error{Span: expression.Token.Span, Message: "missing resolved identifier symbol"}
		}
		slot := generator.slots[symbol.ID]
		result := generator.valueName()
		fmt.Fprintf(&generator.body, "  %s = load %s, ptr %s\n", result, llvmType(symbol.Type), slot)
		return result, nil
	case *ast.UnaryExpr:
		if expression.Operator.Kind == token.Minus {
			if literal, ok := expression.Operand.(*ast.IntegerLiteral); ok && !expression.OperandParenthesized {
				if literal.Token.Literal == "2147483648" {
					return "-2147483648", nil
				}
			}
			operand, err := generator.generateExpression(expression.Operand)
			if err != nil {
				return "", err
			}
			result := generator.valueName()
			fmt.Fprintf(&generator.body, "  %s = sub i32 0, %s\n", result, operand)
			return result, nil
		}
		if expression.Operator.Kind == token.Bang {
			operand, err := generator.generateExpression(expression.Operand)
			if err != nil {
				return "", err
			}
			result := generator.valueName()
			fmt.Fprintf(&generator.body, "  %s = xor i1 %s, true\n", result, operand)
			return result, nil
		}
		return "", &Error{Span: expression.Operator.Span, Message: fmt.Sprintf("unsupported unary operator %q", expression.Operator.Literal)}
	case *ast.BinaryExpr:
		left, err := generator.generateExpression(expression.Left)
		if err != nil {
			return "", err
		}
		right, err := generator.generateExpression(expression.Right)
		if err != nil {
			return "", err
		}
		instruction := ""
		switch expression.Operator.Kind {
		case token.Plus:
			instruction = "add"
		case token.Minus:
			instruction = "sub"
		case token.Star:
			instruction = "mul"
		case token.Slash:
			return generator.generateDivision("sdiv", left, right), nil
		case token.Percent:
			return generator.generateDivision("srem", left, right), nil
		case token.Less, token.LessEqual, token.Greater, token.GreaterEqual:
			predicates := map[token.Kind]string{token.Less: "slt", token.LessEqual: "sle", token.Greater: "sgt", token.GreaterEqual: "sge"}
			result := generator.valueName()
			fmt.Fprintf(&generator.body, "  %s = icmp %s i32 %s, %s\n", result, predicates[expression.Operator.Kind], left, right)
			return result, nil
		case token.Equal, token.NotEqual:
			predicate := "eq"
			if expression.Operator.Kind == token.NotEqual {
				predicate = "ne"
			}
			result := generator.valueName()
			fmt.Fprintf(&generator.body, "  %s = icmp %s %s %s, %s\n", result, predicate, llvmType(generator.analysis.ExpressionTypes[expression.Left]), left, right)
			return result, nil
		default:
			return "", &Error{Span: expression.Operator.Span, Message: fmt.Sprintf("unsupported binary operator %q", expression.Operator.Literal)}
		}
		result := generator.valueName()
		fmt.Fprintf(&generator.body, "  %s = %s i32 %s, %s\n", result, instruction, left, right)
		return result, nil
	default:
		if expression == nil {
			return "", &Error{Message: "cannot generate a nil expression"}
		}
		return "", &Error{Span: expression.Span(), Message: fmt.Sprintf("unsupported expression %T", expression)}
	}
}

func (generator *functionGenerator) generateDivision(instruction string, left string, right string) string {
	generator.needsArithmeticError = true
	block := generator.nextBlock
	generator.nextBlock++

	zero := generator.valueName()
	fmt.Fprintf(&generator.body, "  %s = icmp eq i32 %s, 0\n", zero, right)
	fmt.Fprintf(&generator.body, "  br i1 %s, label %%arith.error, label %%arith.check.%d\n", zero, block)
	fmt.Fprintf(&generator.body, "arith.check.%d:\n", block)

	minimum := generator.valueName()
	fmt.Fprintf(&generator.body, "  %s = icmp eq i32 %s, -2147483648\n", minimum, left)
	minusOne := generator.valueName()
	fmt.Fprintf(&generator.body, "  %s = icmp eq i32 %s, -1\n", minusOne, right)
	overflow := generator.valueName()
	fmt.Fprintf(&generator.body, "  %s = and i1 %s, %s\n", overflow, minimum, minusOne)
	fmt.Fprintf(&generator.body, "  br i1 %s, label %%arith.error, label %%arith.ok.%d\n", overflow, block)
	fmt.Fprintf(&generator.body, "arith.ok.%d:\n", block)

	result := generator.valueName()
	fmt.Fprintf(&generator.body, "  %s = %s i32 %s, %s\n", result, instruction, left, right)
	return result
}

func llvmType(value semantic.Type) string {
	if value == semantic.Bool {
		return "i1"
	}
	return "i32"
}

func (generator *functionGenerator) valueName() string {
	name := fmt.Sprintf("%%v%d", generator.nextValue)
	generator.nextValue++
	return name
}
