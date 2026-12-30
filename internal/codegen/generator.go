package codegen

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

var (
	maxInt32          = big.NewInt(2147483647)
	minInt32Magnitude = big.NewInt(2147483648)
)

// Error reports a source-spanned LLVM generation failure.
type Error struct {
	Span    source.Span
	Message string
}

func (err *Error) Error() string { return err.Message }

// Generate lowers a Chapter 8 AST into a textual LLVM IR module.
func Generate(program *ast.Program) (string, error) {
	if program == nil || len(program.Functions) == 0 {
		return "", &Error{Message: "program must contain at least one function"}
	}

	functions := make([]string, 0, len(program.Functions))
	needsExit := false
	for _, function := range program.Functions {
		generator := functionGenerator{function: function}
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
	allocas   strings.Builder
	body      strings.Builder
	nextValue int
	nextBlock int
	nextSlot  int
	slots     map[string]string
	visible   map[string]string

	needsArithmeticError bool
}

func (generator *functionGenerator) generate() (string, error) {
	if generator.function == nil || generator.function.Body == nil {
		return "", &Error{Message: "function must have a body"}
	}
	generator.slots = make(map[string]string)
	generator.visible = make(map[string]string)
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
			slot := generator.slots[statement.Name.Literal]
			fmt.Fprintf(&generator.body, "  store i32 %s, ptr %s\n", value, slot)
			generator.visible[statement.Name.Literal] = slot
		case *ast.Assignment:
			slot, ok := generator.visible[statement.Name.Literal]
			if !ok {
				return "", undeclaredVariable(statement.Name)
			}
			value, err := generator.generateExpression(statement.Value)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&generator.body, "  store i32 %s, ptr %s\n", value, slot)
		case *ast.ReturnStmt:
			value, err := generator.generateExpression(statement.Value)
			if err != nil {
				return "", err
			}
			fmt.Fprintf(&generator.body, "  ret i32 %s\n", value)
			returned = true
		default:
			return "", &Error{Span: statement.Span(), Message: fmt.Sprintf("unsupported Chapter 8 statement %T", statement)}
		}
	}
	if !returned {
		return "", &Error{Span: generator.function.Body.Span(), Message: "Chapter 8 functions must end with a return statement"}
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
		name := declaration.Name.Literal
		if _, exists := generator.slots[name]; exists {
			return &Error{Span: declaration.Name.Span, Message: fmt.Sprintf("duplicate variable %q", name)}
		}
		slot := fmt.Sprintf("%%var.%d", generator.nextSlot)
		generator.nextSlot++
		generator.slots[name] = slot
		fmt.Fprintf(&generator.allocas, "  %s = alloca i32\n", slot)
	}
	return nil
}

func (generator *functionGenerator) generateExpression(expression ast.Expr) (string, error) {
	switch expression := expression.(type) {
	case *ast.IntegerLiteral:
		return generateInteger(expression)
	case *ast.Identifier:
		slot, ok := generator.visible[expression.Token.Literal]
		if !ok {
			return "", undeclaredVariable(expression.Token)
		}
		result := generator.valueName()
		fmt.Fprintf(&generator.body, "  %s = load i32, ptr %s\n", result, slot)
		return result, nil
	case *ast.UnaryExpr:
		if expression.Operator.Kind != token.Minus {
			return "", &Error{Span: expression.Operator.Span, Message: fmt.Sprintf("unsupported unary operator %q", expression.Operator.Literal)}
		}
		if literal, ok := expression.Operand.(*ast.IntegerLiteral); ok && !expression.OperandParenthesized {
			if value, valid := decimalInteger(literal.Token.Literal); valid && value.Cmp(minInt32Magnitude) == 0 {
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

func undeclaredVariable(identifier token.Token) *Error {
	return &Error{Span: identifier.Span, Message: fmt.Sprintf("undeclared variable %q", identifier.Literal)}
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

func generateInteger(literal *ast.IntegerLiteral) (string, error) {
	value, valid := decimalInteger(literal.Token.Literal)
	if !valid {
		return "", &Error{Span: literal.Token.Span, Message: fmt.Sprintf("integer literal %q is not a valid 32-bit decimal value", literal.Token.Literal)}
	}
	if value.Cmp(maxInt32) > 0 {
		return "", &Error{Span: literal.Token.Span, Message: fmt.Sprintf("integer literal %q is outside the supported 32-bit range", literal.Token.Literal)}
	}
	return literal.Token.Literal, nil
}

func decimalInteger(literal string) (*big.Int, bool) {
	value, ok := new(big.Int).SetString(literal, 10)
	return value, ok && value.Sign() >= 0
}

func (generator *functionGenerator) valueName() string {
	name := fmt.Sprintf("%%v%d", generator.nextValue)
	generator.nextValue++
	return name
}
