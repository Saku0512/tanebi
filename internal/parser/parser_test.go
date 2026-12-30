package parser_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

func TestParseFunctionBlockAndReturn(t *testing.T) {
	input := []byte("fn main(): int { return 42; }")
	program := parseSource(t, input)

	if program.Span() != (source.Span{Start: 0, End: 29}) {
		t.Fatalf("program span = %+v", program.Span())
	}
	if len(program.Functions) != 1 {
		t.Fatalf("function count = %d, want 1", len(program.Functions))
	}
	function := program.Functions[0]
	if function.Name.Kind != token.Identifier || function.Name.Literal != "main" {
		t.Fatalf("function name = %+v", function.Name)
	}
	if function.ReturnType.Kind != token.IntType || function.ReturnType.Literal != "int" {
		t.Fatalf("return type = %+v", function.ReturnType)
	}
	if function.Span() != (source.Span{Start: 0, End: 29}) {
		t.Fatalf("function span = %+v", function.Span())
	}
	if function.Body.Span() != (source.Span{Start: 15, End: 29}) {
		t.Fatalf("body span = %+v", function.Body.Span())
	}
	if len(function.Body.Statements) != 1 {
		t.Fatalf("statement count = %d, want 1", len(function.Body.Statements))
	}
	returnStatement, ok := function.Body.Statements[0].(*ast.ReturnStmt)
	if !ok {
		t.Fatalf("statement type = %T, want *ast.ReturnStmt", function.Body.Statements[0])
	}
	if returnStatement.Span() != (source.Span{Start: 17, End: 27}) {
		t.Fatalf("return span = %+v", returnStatement.Span())
	}
	integer, ok := returnStatement.Value.(*ast.IntegerLiteral)
	if !ok {
		t.Fatalf("return value type = %T, want *ast.IntegerLiteral", returnStatement.Value)
	}
	if integer.Token.Literal != "42" || integer.Span() != (source.Span{Start: 24, End: 26}) {
		t.Fatalf("integer = %+v", integer)
	}
}

func TestParseMultipleFunctions(t *testing.T) {
	program := parseSource(t, []byte("fn first(): int { return 1; } fn second(): int { return 2; }"))
	if len(program.Functions) != 2 {
		t.Fatalf("function count = %d, want 2", len(program.Functions))
	}
	if got := program.Functions[0].Name.Literal; got != "first" {
		t.Fatalf("first function = %q", got)
	}
	if got := program.Functions[1].Name.Literal; got != "second" {
		t.Fatalf("second function = %q", got)
	}
}

func TestParseRejectsMalformedStructure(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		mutate      func([]token.Token) []token.Token
		wantLine    int
		wantColumn  int
		wantMessage string
	}{
		{name: "empty token input", mutate: func([]token.Token) []token.Token { return nil }, wantLine: 1, wantColumn: 1, wantMessage: "EOF"},
		{name: "stream without EOF", input: "fn main(): int { return 0; }", mutate: dropEOF, wantLine: 1, wantColumn: 29, wantMessage: "EOF"},
		{name: "duplicate EOF", input: "fn main(): int { return 0; }", mutate: duplicateEOF, wantLine: 1, wantColumn: 29, wantMessage: "EOF"},
		{name: "empty source", input: "", wantLine: 1, wantColumn: 1, wantMessage: "fn"},
		{name: "missing function name", input: "fn (): int { return 0; }", wantLine: 1, wantColumn: 4, wantMessage: "identifier"},
		{name: "malformed parameter", input: "fn main(x): int { return 0; }", wantLine: 1, wantColumn: 10, wantMessage: ":"},
		{name: "invalid return type", input: "fn main(): true { return 0; }", wantLine: 1, wantColumn: 12, wantMessage: "return type"},
		{name: "unsupported statement", input: "fn main(): int { else {} }", wantLine: 1, wantColumn: 18, wantMessage: "return"},
		{name: "missing semicolon", input: "fn main(): int { return 0 }", wantLine: 1, wantColumn: 27, wantMessage: ";"},
		{name: "missing closing brace", input: "fn main(): int { return 0;", wantLine: 1, wantColumn: 27, wantMessage: "}"},
		{name: "extra non-function input", input: "fn main(): int { return 0; } 42", wantLine: 1, wantColumn: 30, wantMessage: "fn"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := []byte(test.input)
			tokens, err := lexer.Lex("broken.tbi", input)
			if err != nil {
				t.Fatalf("Lex() error = %v", err)
			}
			if test.mutate != nil {
				tokens = test.mutate(tokens)
			}

			program, err := parser.Parse("broken.tbi", input, tokens)
			if err == nil {
				t.Fatalf("Parse() = %+v, nil; want error", program)
			}
			if program != nil {
				t.Fatalf("Parse() program = %+v, want nil", program)
			}
			var parseError *parser.Error
			if !errors.As(err, &parseError) {
				t.Fatalf("error type = %T, want *parser.Error", err)
			}
			if parseError.Filename != "broken.tbi" {
				t.Fatalf("filename = %q", parseError.Filename)
			}
			if parseError.Position.Line != test.wantLine || parseError.Position.Column != test.wantColumn {
				t.Fatalf("position = %d:%d, want %d:%d (span %+v)", parseError.Position.Line, parseError.Position.Column, test.wantLine, test.wantColumn, parseError.Span)
			}
			if !strings.Contains(parseError.Message, test.wantMessage) {
				t.Fatalf("message = %q, want substring %q", parseError.Message, test.wantMessage)
			}
		})
	}
}

func TestParseArithmeticPrecedence(t *testing.T) {
	root := requireBinary(t, returnValue(t, "10 + 20 * 3"), token.Plus)
	requireInteger(t, root.Left, "10")
	multiply := requireBinary(t, root.Right, token.Star)
	requireInteger(t, multiply.Left, "20")
	requireInteger(t, multiply.Right, "3")
}

func TestParseLeftAssociativeSubtraction(t *testing.T) {
	root := requireBinary(t, returnValue(t, "20 - 5 - 3"), token.Minus)
	left := requireBinary(t, root.Left, token.Minus)
	requireInteger(t, left.Left, "20")
	requireInteger(t, left.Right, "5")
	requireInteger(t, root.Right, "3")
}

func TestParseParenthesesOverridePrecedence(t *testing.T) {
	root := requireBinary(t, returnValue(t, "(10 + 20) * 3"), token.Star)
	addition := requireBinary(t, root.Left, token.Plus)
	requireInteger(t, addition.Left, "10")
	requireInteger(t, addition.Right, "20")
	requireInteger(t, root.Right, "3")
}

func TestParseUnaryMinusIsRightAssociative(t *testing.T) {
	outer, ok := returnValue(t, "--1").(*ast.UnaryExpr)
	if !ok || outer.Operator.Kind != token.Minus {
		t.Fatalf("outer expression = %#v, want unary minus", outer)
	}
	inner, ok := outer.Operand.(*ast.UnaryExpr)
	if !ok || inner.Operator.Kind != token.Minus {
		t.Fatalf("inner expression = %#v, want unary minus", outer.Operand)
	}
	requireInteger(t, inner.Operand, "1")
}

func TestParseUnaryRecordsParenthesizedOperand(t *testing.T) {
	tests := []struct {
		expression string
		want       bool
	}{
		{expression: "-2147483648", want: false},
		{expression: "-(2147483648)", want: true},
		{expression: "-((2147483648))", want: true},
	}

	for _, test := range tests {
		t.Run(test.expression, func(t *testing.T) {
			unary, ok := returnValue(t, test.expression).(*ast.UnaryExpr)
			if !ok {
				t.Fatalf("expression type is not *ast.UnaryExpr")
			}
			if unary.OperandParenthesized != test.want {
				t.Fatalf("OperandParenthesized = %t, want %t", unary.OperandParenthesized, test.want)
			}
		})
	}
}

func TestParseRejectsMalformedExpression(t *testing.T) {
	tests := []struct {
		name        string
		expression  string
		offender    string
		wantMessage string
	}{
		{name: "operator without right operand", expression: "1 +;", offender: ";", wantMessage: "literal"},
		{name: "empty parentheses", expression: "();", offender: ")", wantMessage: "literal"},
		{name: "missing right parenthesis", expression: "(1 + 2;", offender: ";", wantMessage: ")"},
		{name: "equality without right operand", expression: "1 ==;", offender: ";", wantMessage: "literal"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := []byte("fn main(): int { return " + test.expression + " }")
			tokens, err := lexer.Lex("expression.tbi", input)
			if err != nil {
				t.Fatalf("Lex() error = %v", err)
			}
			program, err := parser.Parse("expression.tbi", input, tokens)
			if err == nil {
				t.Fatalf("Parse() = %+v, nil; want error", program)
			}
			var parseError *parser.Error
			if !errors.As(err, &parseError) {
				t.Fatalf("error type = %T, want *parser.Error", err)
			}
			offset := strings.LastIndex(string(input), test.offender)
			if parseError.Span.Start != offset || parseError.Position.Line != 1 || parseError.Position.Column != offset+1 {
				t.Fatalf("error span/position = %+v %d:%d, want offset %d at 1:%d", parseError.Span, parseError.Position.Line, parseError.Position.Column, offset, offset+1)
			}
			if !strings.Contains(parseError.Message, test.wantMessage) {
				t.Fatalf("message = %q, want substring %q", parseError.Message, test.wantMessage)
			}
		})
	}
}

func TestParseVariableDeclarationAssignmentAndReference(t *testing.T) {
	inputText := "fn main(): int {\n    let x: int = 10;\n    x = x + 20;\n    return x;\n}\n"
	program := parseSource(t, []byte(inputText))
	statements := program.Functions[0].Body.Statements
	if len(statements) != 3 {
		t.Fatalf("statement count = %d, want 3", len(statements))
	}

	declaration, ok := statements[0].(*ast.VariableDecl)
	if !ok {
		t.Fatalf("statement 0 = %T, want *ast.VariableDecl", statements[0])
	}
	if declaration.Name.Literal != "x" || declaration.Type.Kind != token.IntType {
		t.Fatalf("declaration name/type = %+v/%+v", declaration.Name, declaration.Type)
	}
	declarationStart := strings.Index(inputText, "let x")
	declarationEnd := strings.Index(inputText, ";") + 1
	if declaration.Span() != (source.Span{Start: declarationStart, End: declarationEnd}) {
		t.Fatalf("declaration span = %+v", declaration.Span())
	}

	assignment, ok := statements[1].(*ast.Assignment)
	if !ok {
		t.Fatalf("statement 1 = %T, want *ast.Assignment", statements[1])
	}
	if assignment.Name.Literal != "x" {
		t.Fatalf("assignment name = %q", assignment.Name.Literal)
	}
	binary, ok := assignment.Value.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("assignment value = %T, want *ast.BinaryExpr", assignment.Value)
	}
	identifier, ok := binary.Left.(*ast.Identifier)
	if !ok || identifier.Token.Literal != "x" || identifier.Span() != identifier.Token.Span {
		t.Fatalf("assignment identifier = %#v", binary.Left)
	}

	returnStatement := statements[2].(*ast.ReturnStmt)
	returnIdentifier, ok := returnStatement.Value.(*ast.Identifier)
	if !ok || returnIdentifier.Token.Literal != "x" {
		t.Fatalf("return value = %#v, want identifier x", returnStatement.Value)
	}
}

func TestParseBooleanComparisonAndEqualityPrecedence(t *testing.T) {
	input := []byte("fn main(): int { let flag: bool = !(1 + 2 < 4) == false; return 0; }")
	program := parseSource(t, input)
	declaration := program.Functions[0].Body.Statements[0].(*ast.VariableDecl)
	if declaration.Type.Kind != token.BoolType {
		t.Fatalf("declaration type = %s, want BoolType", declaration.Type.Kind)
	}
	equality, ok := declaration.Initializer.(*ast.BinaryExpr)
	if !ok || equality.Operator.Kind != token.Equal {
		t.Fatalf("initializer = %#v, want equality", declaration.Initializer)
	}
	logicalNot, ok := equality.Left.(*ast.UnaryExpr)
	if !ok || logicalNot.Operator.Kind != token.Bang {
		t.Fatalf("equality left = %#v, want logical not", equality.Left)
	}
	comparison, ok := logicalNot.Operand.(*ast.BinaryExpr)
	if !ok || comparison.Operator.Kind != token.Less {
		t.Fatalf("logical-not operand = %#v, want comparison", logicalNot.Operand)
	}
	addition, ok := comparison.Left.(*ast.BinaryExpr)
	if !ok || addition.Operator.Kind != token.Plus {
		t.Fatalf("comparison left = %#v, want addition", comparison.Left)
	}
	boolean, ok := equality.Right.(*ast.BooleanLiteral)
	if !ok || boolean.Token.Kind != token.False {
		t.Fatalf("equality right = %#v, want false literal", equality.Right)
	}
}

func TestParsePrintAndInput(t *testing.T) {
	program := parseSource(t, []byte(`fn main(): int {
    print("Enter:\n");
    let x: int = input();
    print(x);
    print(true);
    return 0;
}`))
	statements := program.Functions[0].Body.Statements
	if len(statements) != 5 {
		t.Fatalf("statement count = %d, want 5", len(statements))
	}
	stringPrint := statements[0].(*ast.PrintStmt)
	if stringPrint.String == nil || stringPrint.String.Token.Decoded != "Enter:\n" || stringPrint.Value != nil {
		t.Fatalf("string print = %#v", stringPrint)
	}
	declaration := statements[1].(*ast.VariableDecl)
	if _, ok := declaration.Initializer.(*ast.InputExpr); !ok {
		t.Fatalf("initializer = %T, want *ast.InputExpr", declaration.Initializer)
	}
	if statements[2].(*ast.PrintStmt).Value.(*ast.Identifier).Token.Literal != "x" {
		t.Fatal("print(x) did not retain identifier")
	}
	if _, ok := statements[3].(*ast.PrintStmt).Value.(*ast.BooleanLiteral); !ok {
		t.Fatalf("print(true) value = %T", statements[3].(*ast.PrintStmt).Value)
	}
}

func TestParseIfElseWithNestedStatements(t *testing.T) {
	program := parseSource(t, []byte(`fn main(): int {
    if 1 < 2 { print("yes"); } else { print("no"); }
    return 0;
}`))
	conditional, ok := program.Functions[0].Body.Statements[0].(*ast.IfStmt)
	if !ok || conditional.Else == nil || len(conditional.Then.Statements) != 1 || len(conditional.Else.Statements) != 1 {
		t.Fatalf("conditional = %#v", program.Functions[0].Body.Statements[0])
	}
	if condition, ok := conditional.Condition.(*ast.BinaryExpr); !ok || condition.Operator.Kind != token.Less {
		t.Fatalf("condition = %#v", conditional.Condition)
	}
}

func TestParseWhile(t *testing.T) {
	program := parseSource(t, []byte("fn main(): int { while false { print(1); } return 0; }"))
	loop, ok := program.Functions[0].Body.Statements[0].(*ast.WhileStmt)
	if !ok || len(loop.Body.Statements) != 1 {
		t.Fatalf("loop = %#v", program.Functions[0].Body.Statements[0])
	}
}

func TestParseFunctionParametersAndCalls(t *testing.T) {
	program := parseSource(t, []byte("fn add(a: int, b: int): int { return a+b; } fn main(): int { add(1,2); return add(3,4); }"))
	if len(program.Functions[0].Parameters) != 2 {
		t.Fatalf("parameters=%d", len(program.Functions[0].Parameters))
	}
	if _, ok := program.Functions[1].Body.Statements[0].(*ast.CallStmt); !ok {
		t.Fatalf("call statement=%T", program.Functions[1].Body.Statements[0])
	}
	if _, ok := program.Functions[1].Body.Statements[1].(*ast.ReturnStmt).Value.(*ast.CallExpr); !ok {
		t.Fatal("return is not call")
	}
}

func TestParseRejectsMalformedIO(t *testing.T) {
	for _, text := range []string{
		"fn main(): int { print(); return 0; }",
		"fn main(): int { print(1, 2); return 0; }",
		"fn main(): int { let x: int = input(1); return x; }",
	} {
		input := []byte(text)
		tokens, err := lexer.Lex("io.tbi", input)
		if err != nil {
			t.Fatalf("Lex() error = %v", err)
		}
		if _, err := parser.Parse("io.tbi", input, tokens); err == nil {
			t.Fatalf("Parse(%q) error = nil", text)
		}
	}
}

func TestParseRejectsMalformedVariableStatement(t *testing.T) {
	tests := []struct {
		name        string
		statement   string
		wantMessage string
	}{
		{name: "missing name", statement: "let : int = 1;", wantMessage: "identifier"},
		{name: "missing variable type", statement: "let x: = 1;", wantMessage: "int or bool"},
		{name: "missing assign", statement: "let x: int 1;", wantMessage: "="},
		{name: "missing semicolon", statement: "let x: int = 1", wantMessage: ";"},
		{name: "identifier statement is not assignment", statement: "x + 1;", wantMessage: "="},
		{name: "void variable type", statement: "let x: void = 1;", wantMessage: "int or bool"},
		{name: "missing logical operand", statement: "let x: bool = !;", wantMessage: "expression"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input := []byte("fn main(): int { " + test.statement + " return 0; }")
			tokens, err := lexer.Lex("variable.tbi", input)
			if err != nil {
				t.Fatalf("Lex() error = %v", err)
			}
			_, err = parser.Parse("variable.tbi", input, tokens)
			if err == nil || !strings.Contains(err.Error(), test.wantMessage) {
				t.Fatalf("Parse() error = %v, want substring %q", err, test.wantMessage)
			}
		})
	}
}

func FuzzParseTerminates(f *testing.F) {
	seeds := [][]byte{
		{},
		[]byte("fn main(): int { return 1 + 2; }"),
		[]byte("fn main(): int { return 1 - 2; }"),
		[]byte("fn main(): int { return 1 * 2; }"),
		[]byte("fn main(): int { return 1 / 2; }"),
		[]byte("fn main(): int { return 1 % 2; }"),
		[]byte("fn main(): int { return -1; }"),
		[]byte("fn main(): int { return (((1))); }"),
		[]byte("fn main(): int { return (1 + 2; }"),
		[]byte("fn one(): int { return 1; } fn two(): int { return 2; }"),
		{0xff},
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		tokens, err := lexer.Lex("fuzz.tbi", input)
		if err != nil {
			return
		}
		_, _ = parser.Parse("fuzz.tbi", input, tokens)
	})
}

func parseSource(t *testing.T, input []byte) *ast.Program {
	t.Helper()
	tokens, err := lexer.Lex("test.tbi", input)
	if err != nil {
		t.Fatalf("Lex() error = %v", err)
	}
	program, err := parser.Parse("test.tbi", input, tokens)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return program
}

func dropEOF(tokens []token.Token) []token.Token {
	return tokens[:len(tokens)-1]
}

func duplicateEOF(tokens []token.Token) []token.Token {
	return append(tokens, tokens[len(tokens)-1])
}

func returnValue(t *testing.T, expression string) ast.Expr {
	t.Helper()
	program := parseSource(t, []byte("fn main(): int { return "+expression+"; }"))
	return program.Functions[0].Body.Statements[0].(*ast.ReturnStmt).Value
}

func requireBinary(t *testing.T, expression ast.Expr, operator token.Kind) *ast.BinaryExpr {
	t.Helper()
	binary, ok := expression.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expression type = %T, want *ast.BinaryExpr", expression)
	}
	if binary.Operator.Kind != operator {
		t.Fatalf("operator = %s, want %s", binary.Operator.Kind, operator)
	}
	return binary
}

func requireInteger(t *testing.T, expression ast.Expr, literal string) {
	t.Helper()
	integer, ok := expression.(*ast.IntegerLiteral)
	if !ok {
		t.Fatalf("expression type = %T, want *ast.IntegerLiteral", expression)
	}
	if integer.Token.Literal != literal {
		t.Fatalf("integer literal = %q, want %q", integer.Token.Literal, literal)
	}
}
