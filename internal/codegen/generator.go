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

// Generate lowers a Chapter 7 AST into a textual LLVM IR module.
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
	body      strings.Builder
	nextValue int
	nextBlock int

	needsArithmeticError bool
}

func (generator *functionGenerator) generate() (string, error) {
	if generator.function == nil || generator.function.Body == nil {
		return "", &Error{Message: "function must have a body"}
	}
	if len(generator.function.Body.Statements) != 1 {
		return "", &Error{
			Span:    generator.function.Body.Span(),
			Message: "Chapter 7 functions must contain exactly one return statement",
		}
	}
	returnStatement, ok := generator.function.Body.Statements[0].(*ast.ReturnStmt)
	if !ok {
		return "", &Error{
			Span:    generator.function.Body.Statements[0].Span(),
			Message: "unsupported Chapter 7 statement",
		}
	}

	value, err := generator.generateExpression(returnStatement.Value)
	if err != nil {
		return "", err
	}
	fmt.Fprintf(&generator.body, "  ret i32 %s\n", value)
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
	result.WriteString(generator.body.String())
	result.WriteString("}\n")
	return result.String(), nil
}

func (generator *functionGenerator) generateExpression(expression ast.Expr) (string, error) {
	switch expression := expression.(type) {
	case *ast.IntegerLiteral:
		return generateInteger(expression)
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
