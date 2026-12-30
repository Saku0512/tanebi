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

// Generate lowers a semantically analyzed Chapter 13 AST into textual LLVM IR.
func Generate(program *ast.Program, analysis *semantic.Result) (string, error) {
	if program == nil || len(program.Functions) == 0 {
		return "", &Error{Message: "program must contain at least one function"}
	}
	if analysis == nil {
		return "", &Error{Message: "semantic analysis result is required"}
	}

	stringNames, stringGlobals := collectStrings(program)
	functions := make([]string, 0, len(program.Functions))
	needsArithmetic := false
	needsPrintInt, needsPrintBool := false, false
	needsPrintString, needsInput := false, false
	for _, function := range program.Functions {
		generator := functionGenerator{function: function, analysis: analysis, stringNames: stringNames}
		generated, err := generator.generate()
		if err != nil {
			return "", err
		}
		functions = append(functions, generated)
		needsArithmetic = needsArithmetic || generator.needsArithmeticError
		needsPrintInt = needsPrintInt || generator.needsPrintInt
		needsPrintBool = needsPrintBool || generator.needsPrintBool
		needsPrintString = needsPrintString || generator.needsPrintString
		needsInput = needsInput || generator.needsInput
	}

	var module strings.Builder
	module.WriteString("; Target selected by Clang\n\n")
	if stringGlobals != "" {
		module.WriteString(stringGlobals)
		module.WriteByte('\n')
	}
	if needsPrintInt {
		module.WriteString("declare void @ml_print_int(i32)\n")
	}
	if needsPrintBool {
		module.WriteString("declare void @ml_print_bool(i32)\n")
	}
	if needsPrintString {
		module.WriteString("declare void @ml_print_string(ptr)\n")
	}
	if needsInput {
		module.WriteString("declare i32 @ml_input_int()\n")
	}
	if needsArithmetic {
		module.WriteString("declare void @ml_arithmetic_error(i32) noreturn\n")
	}
	if needsPrintInt || needsPrintBool || needsPrintString || needsInput || needsArithmetic {
		module.WriteByte('\n')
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
	function    *ast.FunctionDecl
	analysis    *semantic.Result
	allocas     strings.Builder
	body        strings.Builder
	nextValue   int
	nextBlock   int
	nextSlot    int
	slots       map[semantic.SymbolID]string
	stringNames map[*ast.StringLiteral]string

	needsArithmeticError bool
	needsPrintInt        bool
	needsPrintBool       bool
	needsPrintString     bool
	needsInput           bool
}

func (generator *functionGenerator) generate() (string, error) {
	if generator.function == nil || generator.function.Body == nil {
		return "", &Error{Message: "function must have a body"}
	}
	generator.slots = make(map[semantic.SymbolID]string)
	for index, parameter := range generator.function.Parameters {
		symbol := generator.analysis.Parameters[parameter]
		slot := fmt.Sprintf("%%var.%d", generator.nextSlot)
		generator.nextSlot++
		generator.slots[symbol.ID] = slot
		fmt.Fprintf(&generator.allocas, "  %s = alloca %s\n", slot, llvmType(symbol.Type))
		fmt.Fprintf(&generator.body, "  store %s %%arg.%d, ptr %s\n", llvmType(symbol.Type), index, slot)
	}
	if err := generator.preallocateVariables(); err != nil {
		return "", err
	}

	returned, err := generator.generateBlock(generator.function.Body)
	if err != nil {
		return "", err
	}
	if !returned {
		if generator.analysis.Functions[generator.function].ReturnType == semantic.Void {
			generator.body.WriteString("  ret void\n")
		} else {
			return "", &Error{Span: generator.function.Body.Span(), Message: "non-void function must end with a return statement"}
		}
	}
	if generator.needsArithmeticError {
		generator.body.WriteString("arith.error:\n")
		generator.body.WriteString("  call void @ml_arithmetic_error(i32 1)\n")
		generator.body.WriteString("  unreachable\n")
		generator.body.WriteString("arith.overflow:\n")
		generator.body.WriteString("  call void @ml_arithmetic_error(i32 2)\n")
		generator.body.WriteString("  unreachable\n")
	}

	functionSymbol := generator.analysis.Functions[generator.function]
	name := generator.function.Name.Literal
	if name != "main" {
		name = "ml_user_" + name
	}
	var result strings.Builder
	fmt.Fprintf(&result, "define %s @%s(", llvmType(functionSymbol.ReturnType), name)
	for index, parameterType := range functionSymbol.Parameters {
		if index > 0 {
			result.WriteString(", ")
		}
		fmt.Fprintf(&result, "%s %%arg.%d", llvmType(parameterType), index)
	}
	result.WriteString(") {\n")
	result.WriteString("entry:\n")
	result.WriteString(generator.allocas.String())
	result.WriteString(generator.body.String())
	result.WriteString("}\n")
	return result.String(), nil
}

func (generator *functionGenerator) generateBlock(block *ast.BlockStmt) (bool, error) {
	returned := false
	for _, statement := range block.Statements {
		if returned {
			return false, &Error{Span: statement.Span(), Message: "statement after return is unreachable"}
		}
		switch statement := statement.(type) {
		case *ast.VariableDecl:
			value, err := generator.generateExpression(statement.Initializer)
			if err != nil {
				return false, err
			}
			symbol := generator.analysis.Declarations[statement]
			if symbol == nil {
				return false, &Error{Span: statement.Name.Span, Message: "missing resolved declaration symbol"}
			}
			slot := generator.slots[symbol.ID]
			fmt.Fprintf(&generator.body, "  store %s %s, ptr %s\n", llvmType(symbol.Type), value, slot)
		case *ast.Assignment:
			symbol := generator.analysis.Assignments[statement]
			if symbol == nil {
				return false, &Error{Span: statement.Name.Span, Message: "missing resolved assignment symbol"}
			}
			slot := generator.slots[symbol.ID]
			value, err := generator.generateExpression(statement.Value)
			if err != nil {
				return false, err
			}
			fmt.Fprintf(&generator.body, "  store %s %s, ptr %s\n", llvmType(symbol.Type), value, slot)
		case *ast.ReturnStmt:
			if statement.Value == nil {
				generator.body.WriteString("  ret void\n")
			} else {
				value, err := generator.generateExpression(statement.Value)
				if err != nil {
					return false, err
				}
				fmt.Fprintf(&generator.body, "  ret %s %s\n", llvmType(generator.analysis.ExpressionTypes[statement.Value]), value)
			}
			returned = true
		case *ast.PrintStmt:
			if statement.String != nil {
				generator.needsPrintString = true
				fmt.Fprintf(&generator.body, "  call void @ml_print_string(ptr %s)\n", generator.stringNames[statement.String])
				continue
			}
			value, err := generator.generateExpression(statement.Value)
			if err != nil {
				return false, err
			}
			if generator.analysis.ExpressionTypes[statement.Value] == semantic.Bool {
				generator.needsPrintBool = true
				wide := generator.valueName()
				fmt.Fprintf(&generator.body, "  %s = zext i1 %s to i32\n", wide, value)
				fmt.Fprintf(&generator.body, "  call void @ml_print_bool(i32 %s)\n", wide)
			} else {
				generator.needsPrintInt = true
				fmt.Fprintf(&generator.body, "  call void @ml_print_int(i32 %s)\n", value)
			}
		case *ast.IfStmt:
			condition, err := generator.generateExpression(statement.Condition)
			if err != nil {
				return false, err
			}
			blockID := generator.nextBlock
			generator.nextBlock++
			if statement.Else == nil {
				fmt.Fprintf(&generator.body, "  br i1 %s, label %%if.then.%d, label %%if.end.%d\n", condition, blockID, blockID)
				fmt.Fprintf(&generator.body, "if.then.%d:\n", blockID)
				thenReturned, err := generator.generateBlock(statement.Then)
				if err != nil {
					return false, err
				}
				if !thenReturned {
					fmt.Fprintf(&generator.body, "  br label %%if.end.%d\n", blockID)
				}
				fmt.Fprintf(&generator.body, "if.end.%d:\n", blockID)
				continue
			}
			fmt.Fprintf(&generator.body, "  br i1 %s, label %%if.then.%d, label %%if.else.%d\n", condition, blockID, blockID)
			fmt.Fprintf(&generator.body, "if.then.%d:\n", blockID)
			thenReturned, err := generator.generateBlock(statement.Then)
			if err != nil {
				return false, err
			}
			if !thenReturned {
				fmt.Fprintf(&generator.body, "  br label %%if.end.%d\n", blockID)
			}
			fmt.Fprintf(&generator.body, "if.else.%d:\n", blockID)
			elseReturned, err := generator.generateBlock(statement.Else)
			if err != nil {
				return false, err
			}
			if !elseReturned {
				fmt.Fprintf(&generator.body, "  br label %%if.end.%d\n", blockID)
			}
			if thenReturned && elseReturned {
				returned = true
			} else {
				fmt.Fprintf(&generator.body, "if.end.%d:\n", blockID)
			}
		case *ast.WhileStmt:
			blockID := generator.nextBlock
			generator.nextBlock++
			fmt.Fprintf(&generator.body, "  br label %%while.cond.%d\n", blockID)
			fmt.Fprintf(&generator.body, "while.cond.%d:\n", blockID)
			condition, err := generator.generateExpression(statement.Condition)
			if err != nil {
				return false, err
			}
			fmt.Fprintf(&generator.body, "  br i1 %s, label %%while.body.%d, label %%while.end.%d\n", condition, blockID, blockID)
			fmt.Fprintf(&generator.body, "while.body.%d:\n", blockID)
			bodyReturned, err := generator.generateBlock(statement.Body)
			if err != nil {
				return false, err
			}
			if !bodyReturned {
				fmt.Fprintf(&generator.body, "  br label %%while.cond.%d\n", blockID)
			}
			fmt.Fprintf(&generator.body, "while.end.%d:\n", blockID)
		case *ast.CallStmt:
			if _, err := generator.generateCall(statement.Call); err != nil {
				return false, err
			}
		default:
			return false, &Error{Span: statement.Span(), Message: fmt.Sprintf("unsupported Chapter 13 statement %T", statement)}
		}
	}
	return returned, nil
}

func (generator *functionGenerator) preallocateVariables() error {
	return generator.preallocateBlock(generator.function.Body)
}

func (generator *functionGenerator) preallocateBlock(block *ast.BlockStmt) error {
	for _, statement := range block.Statements {
		declaration, ok := statement.(*ast.VariableDecl)
		if ok {
			symbol := generator.analysis.Declarations[declaration]
			if symbol == nil {
				return &Error{Span: declaration.Name.Span, Message: "missing resolved declaration symbol"}
			}
			slot := fmt.Sprintf("%%var.%d", generator.nextSlot)
			generator.nextSlot++
			generator.slots[symbol.ID] = slot
			fmt.Fprintf(&generator.allocas, "  %s = alloca %s\n", slot, llvmType(symbol.Type))
		}
		if conditional, ok := statement.(*ast.IfStmt); ok {
			if err := generator.preallocateBlock(conditional.Then); err != nil {
				return err
			}
			if conditional.Else != nil {
				if err := generator.preallocateBlock(conditional.Else); err != nil {
					return err
				}
			}
		}
		if loop, ok := statement.(*ast.WhileStmt); ok {
			if err := generator.preallocateBlock(loop.Body); err != nil {
				return err
			}
		}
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
	case *ast.InputExpr:
		generator.needsInput = true
		result := generator.valueName()
		fmt.Fprintf(&generator.body, "  %s = call i32 @ml_input_int()\n", result)
		return result, nil
	case *ast.CallExpr:
		return generator.generateCall(expression)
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
	fmt.Fprintf(&generator.body, "  br i1 %s, label %%arith.overflow, label %%arith.ok.%d\n", overflow, block)
	fmt.Fprintf(&generator.body, "arith.ok.%d:\n", block)

	result := generator.valueName()
	fmt.Fprintf(&generator.body, "  %s = %s i32 %s, %s\n", result, instruction, left, right)
	return result
}

func collectStrings(program *ast.Program) (map[*ast.StringLiteral]string, string) {
	names := make(map[*ast.StringLiteral]string)
	var globals strings.Builder
	index := 0
	for _, function := range program.Functions {
		collectStringsFromBlock(function.Body, names, &globals, &index)
	}
	return names, globals.String()
}

func collectStringsFromBlock(block *ast.BlockStmt, names map[*ast.StringLiteral]string, globals *strings.Builder, index *int) {
	for _, statement := range block.Statements {
		printStatement, ok := statement.(*ast.PrintStmt)
		if ok && printStatement.String != nil {
			name := fmt.Sprintf("@.str.%d", *index)
			*index++
			names[printStatement.String] = name
			value := append([]byte(printStatement.String.Token.Decoded), 0)
			fmt.Fprintf(globals, "%s = private unnamed_addr constant [%d x i8] c\"", name, len(value))
			for _, current := range value {
				fmt.Fprintf(globals, "\\%02X", current)
			}
			globals.WriteString("\"\n")
		}
		if conditional, ok := statement.(*ast.IfStmt); ok {
			collectStringsFromBlock(conditional.Then, names, globals, index)
			if conditional.Else != nil {
				collectStringsFromBlock(conditional.Else, names, globals, index)
			}
		}
		if loop, ok := statement.(*ast.WhileStmt); ok {
			collectStringsFromBlock(loop.Body, names, globals, index)
		}
	}
}

func llvmType(value semantic.Type) string {
	if value == semantic.Void {
		return "void"
	}
	if value == semantic.Bool {
		return "i1"
	}
	return "i32"
}

func (generator *functionGenerator) generateCall(call *ast.CallExpr) (string, error) {
	function := generator.analysis.Calls[call]
	arguments := make([]string, len(call.Arguments))
	for index, argument := range call.Arguments {
		value, err := generator.generateExpression(argument)
		if err != nil {
			return "", err
		}
		arguments[index] = fmt.Sprintf("%s %s", llvmType(function.Parameters[index]), value)
	}
	name := function.Name
	if name != "main" {
		name = "ml_user_" + name
	}
	joined := strings.Join(arguments, ", ")
	if function.ReturnType == semantic.Void {
		fmt.Fprintf(&generator.body, "  call void @%s(%s)\n", name, joined)
		return "", nil
	}
	result := generator.valueName()
	fmt.Fprintf(&generator.body, "  %s = call %s @%s(%s)\n", result, llvmType(function.ReturnType), name, joined)
	return result, nil
}

func (generator *functionGenerator) valueName() string {
	name := fmt.Sprintf("%%v%d", generator.nextValue)
	generator.nextValue++
	return name
}
