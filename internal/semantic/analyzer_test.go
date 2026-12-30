package semantic_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/lexer"
	"github.com/Saku0512/tanebi/internal/parser"
	"github.com/Saku0512/tanebi/internal/semantic"
)

func TestScopeResolvesParentsAndRejectsShadowing(t *testing.T) {
	root := semantic.NewScope(nil)
	x := &semantic.Symbol{ID: 1, Name: "x", Type: semantic.Int}
	if !root.Define(x) {
		t.Fatal("Define(x) = false, want true")
	}
	child := semantic.NewScope(root)
	if got, ok := child.Resolve("x"); !ok || got != x {
		t.Fatalf("Resolve(x) = %#v, %t; want parent symbol", got, ok)
	}
	if child.Define(&semantic.Symbol{ID: 2, Name: "x", Type: semantic.Int}) {
		t.Fatal("child Define(x) = true, want shadowing rejection")
	}
	y := &semantic.Symbol{ID: 3, Name: "y", Type: semantic.Bool}
	if !child.Define(y) {
		t.Fatal("child Define(y) = false, want true")
	}
	if _, ok := root.Resolve("y"); ok {
		t.Fatal("parent resolved child symbol y")
	}
}

func TestAnalyzeRecordsTypesAndResolvedSymbols(t *testing.T) {
	program := parseProgram(t, `fn main(): int {
    let x: int = 10;
    let positive: bool = x > 0;
    let same: bool = positive == true;
    x = x + 1;
    return x;
}`)
	result, err := semantic.Analyze(program)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(result.ExpressionTypes) != 11 {
		t.Fatalf("expression type count = %d, want 11", len(result.ExpressionTypes))
	}
	if len(result.Declarations) != 3 || len(result.Assignments) != 1 || len(result.Identifiers) != 4 {
		t.Fatalf("result map sizes = declarations %d, assignments %d, identifiers %d", len(result.Declarations), len(result.Assignments), len(result.Identifiers))
	}

	statements := program.Functions[0].Body.Statements
	xDeclaration := statements[0].(*ast.VariableDecl)
	positiveDeclaration := statements[1].(*ast.VariableDecl)
	sameDeclaration := statements[2].(*ast.VariableDecl)
	if result.Declarations[xDeclaration].ID != 1 || result.Declarations[xDeclaration].Type != semantic.Int {
		t.Fatalf("x symbol = %+v", result.Declarations[xDeclaration])
	}
	if result.Declarations[positiveDeclaration].ID != 2 || result.Declarations[positiveDeclaration].Type != semantic.Bool {
		t.Fatalf("positive symbol = %+v", result.Declarations[positiveDeclaration])
	}
	if result.Declarations[sameDeclaration].ID != 3 || result.Declarations[sameDeclaration].Type != semantic.Bool {
		t.Fatalf("same symbol = %+v", result.Declarations[sameDeclaration])
	}
	assignment := statements[3].(*ast.Assignment)
	if result.Assignments[assignment] != result.Declarations[xDeclaration] {
		t.Fatal("assignment did not resolve to x declaration")
	}
	comparison := positiveDeclaration.Initializer.(*ast.BinaryExpr)
	if result.ExpressionTypes[comparison] != semantic.Bool || result.ExpressionTypes[comparison.Left] != semantic.Int {
		t.Fatalf("comparison types = result %s, left %s", result.ExpressionTypes[comparison], result.ExpressionTypes[comparison.Left])
	}
	for identifier, symbol := range result.Identifiers {
		if result.ExpressionTypes[identifier] != symbol.Type {
			t.Fatalf("identifier %q type = %s, symbol type = %s", identifier.Token.Literal, result.ExpressionTypes[identifier], symbol.Type)
		}
	}
}

func TestAnalyzeAcceptsInt32Minimum(t *testing.T) {
	program := parseProgram(t, "fn main(): int { let x: int = -2147483648; return x; }")
	if _, err := semantic.Analyze(program); err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
}

func TestAnalyzeAcceptsTypedPrintAndInput(t *testing.T) {
	program := parseProgram(t, `fn main(): int {
    print("value");
    let x: int = input();
    print(x);
    print(x > 0);
    return 0;
}`)
	result, err := semantic.Analyze(program)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	input := program.Functions[0].Body.Statements[1].(*ast.VariableDecl).Initializer
	if result.ExpressionTypes[input] != semantic.Int {
		t.Fatalf("input type = %s, want int", result.ExpressionTypes[input])
	}
}

func TestAnalyzeAcceptsFunctionsForwardCallsAndVoidReturn(t *testing.T) {
	program := parseProgram(t, `fn main(): int {
    announce();
    return add(20, 22);
}
fn add(left: int, right: int): int {
    return left + right;
}
fn announce(): void {
    return;
}`)
	result, err := semantic.Analyze(program)
	if err != nil {
		t.Fatalf("Analyze() error = %v", err)
	}
	if len(result.Functions) != 3 || len(result.Parameters) != 2 || len(result.Calls) != 2 {
		t.Fatalf("result map sizes = functions %d, parameters %d, calls %d", len(result.Functions), len(result.Parameters), len(result.Calls))
	}
	add := program.Functions[1]
	if result.Functions[add].ReturnType != semantic.Int || result.Parameters[add.Parameters[0]].Type != semantic.Int {
		t.Fatalf("function facts = %+v, parameter = %+v", result.Functions[add], result.Parameters[add.Parameters[0]])
	}
}

func TestAnalyzeRejectsFunctionErrors(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		offender    string
		wantMessage string
	}{
		{name: "duplicate function", source: "fn helper(): int { return 1; } fn helper(): int { return 2; } fn main(): int { return 0; }", offender: "helper(): int { return 2", wantMessage: `duplicate function "helper"`},
		{name: "invalid main signature", source: "fn main(value: int): int { return value; }", offender: "main", wantMessage: "main must have no parameters and return int"},
		{name: "undeclared function", source: "fn main(): int { return missing(); }", offender: "missing", wantMessage: `undeclared function "missing"`},
		{name: "argument count", source: "fn add(x: int): int { return x; } fn main(): int { return add(); }", offender: "add();", wantMessage: `function "add" expects 1 arguments, got 0`},
		{name: "argument type", source: "fn id(x: int): int { return x; } fn main(): int { return id(true); }", offender: "true", wantMessage: "argument 1 type mismatch: expected int, got bool"},
		{name: "void value", source: "fn greet(): void {} fn main(): int { return greet(); }", offender: "greet();", wantMessage: "void call cannot be used as a value"},
		{name: "void return value", source: "fn stop(): void { return 1; } fn main(): int { return 0; }", offender: "1", wantMessage: "void function cannot return a value"},
		{name: "non-void empty return", source: "fn main(): int { return; }", offender: "return", wantMessage: "return requires int value"},
		{name: "duplicate parameter", source: "fn same(x: int, x: int): int { return x; } fn main(): int { return same(1, 2); }", offender: "x: int): int", wantMessage: `duplicate variable "x"`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := parseProgram(t, test.source)
			_, err := semantic.Analyze(program)
			if err == nil {
				t.Fatal("Analyze() error = nil, want semantic error")
			}
			var semanticError *semantic.Error
			if !errors.As(err, &semanticError) {
				t.Fatalf("error type = %T, want *semantic.Error", err)
			}
			if semanticError.Message != test.wantMessage {
				t.Fatalf("message = %q, want %q", semanticError.Message, test.wantMessage)
			}
			offset := strings.Index(test.source, test.offender)
			if offset < 0 {
				t.Fatalf("offender %q not found", test.offender)
			}
			if semanticError.Span.Start != offset {
				t.Fatalf("span = %+v, want start %d", semanticError.Span, offset)
			}
		})
	}
}

func TestAnalyzeRequiresMain(t *testing.T) {
	program := parseProgram(t, "fn helper(): int { return 1; }")
	_, err := semantic.Analyze(program)
	if err == nil || err.Error() != "program must define main" {
		t.Fatalf("Analyze() error = %v, want missing-main error", err)
	}
}

func TestAnalyzeRejectsSemanticErrors(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		offender    string
		wantMessage string
	}{
		{name: "undeclared", source: "fn main(): int { return missing; }", offender: "missing", wantMessage: `undeclared variable "missing"`},
		{name: "self reference", source: "fn main(): int { let x: int = x; return x; }", offender: "x; return", wantMessage: `undeclared variable "x"`},
		{name: "duplicate", source: "fn main(): int { let x: int = 1; let x: int = 2; return x; }", offender: "x: int = 2", wantMessage: `duplicate variable "x"`},
		{name: "initializer mismatch", source: "fn main(): int { let x: int = true; return 0; }", offender: "true", wantMessage: "initializer type mismatch: expected int, got bool"},
		{name: "assignment mismatch", source: "fn main(): int { let x: int = 1; x = false; return x; }", offender: "false", wantMessage: "assignment type mismatch: expected int, got bool"},
		{name: "return mismatch", source: "fn main(): int { return true; }", offender: "true", wantMessage: "return type mismatch: expected int, got bool"},
		{name: "logical not int", source: "fn main(): int { let x: bool = !1; return 0; }", offender: "!", wantMessage: `operator "!" requires bool`},
		{name: "arithmetic bool", source: "fn main(): int { let x: bool = true + false; return 0; }", offender: "+", wantMessage: `operator "+" requires int operands`},
		{name: "mixed equality", source: "fn main(): int { let x: bool = 1 == true; return 0; }", offender: "==", wantMessage: `operator "==" requires matching operand types`},
		{name: "bool comparison", source: "fn main(): int { let x: bool = true < false; return 0; }", offender: "<", wantMessage: `operator "<" requires int operands`},
		{name: "literal overflow", source: "fn main(): int { return 2147483648; }", offender: "2147483648", wantMessage: `integer literal "2147483648" is outside the supported 32-bit range`},
		{name: "parenthesized minimum magnitude", source: "fn main(): int { return -(2147483648); }", offender: "2147483648", wantMessage: `integer literal "2147483648" is outside the supported 32-bit range`},
		{name: "missing return", source: "fn main(): int { let x: int = 1; }", offender: "{", wantMessage: "function must end with a return statement"},
		{name: "unreachable", source: "fn main(): int { return 0; let x: int = 1; }", offender: "let", wantMessage: "statement after return is unreachable"},
		{name: "if condition int", source: "fn main(): int { if 1 { return 0; } return 0; }", offender: "1", wantMessage: "if condition type mismatch: expected bool, got int"},
		{name: "shadowing", source: "fn main(): int { let x: int = 1; if true { let x: int = 2; } return x; }", offender: "x: int = 2", wantMessage: `duplicate variable "x"`},
		{name: "while condition int", source: "fn main(): int { while 1 { print(1); } return 0; }", offender: "1", wantMessage: "while condition type mismatch: expected bool, got int"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			program := parseProgram(t, test.source)
			_, err := semantic.Analyze(program)
			if err == nil {
				t.Fatal("Analyze() error = nil, want semantic error")
			}
			var semanticError *semantic.Error
			if !errors.As(err, &semanticError) {
				t.Fatalf("error type = %T, want *semantic.Error", err)
			}
			if semanticError.Message != test.wantMessage {
				t.Fatalf("message = %q, want %q", semanticError.Message, test.wantMessage)
			}
			offset := strings.Index(test.source, test.offender)
			if offset < 0 {
				t.Fatalf("offender %q not found", test.offender)
			}
			if semanticError.Span.Start != offset {
				t.Fatalf("span = %+v, want start %d", semanticError.Span, offset)
			}
		})
	}
}

func TestAnalyzeRejectsNilOrEmptyProgram(t *testing.T) {
	tests := []*ast.Program{nil, {}}
	for _, program := range tests {
		if _, err := semantic.Analyze(program); err == nil {
			t.Fatal("Analyze() error = nil, want invalid-program error")
		}
	}
}

func parseProgram(t *testing.T, text string) *ast.Program {
	t.Helper()
	input := []byte(text)
	tokens, err := lexer.Lex("semantic.tbi", input)
	if err != nil {
		t.Fatalf("Lex() error = %v", err)
	}
	program, err := parser.Parse("semantic.tbi", input, tokens)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	return program
}
