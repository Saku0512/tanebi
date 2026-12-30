package ast_test

import (
	"testing"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/token"
)

func TestFormatShowsExpressionPrecedence(t *testing.T) {
	program := &ast.Program{Functions: []*ast.FunctionDecl{
		{
			Name:       token.Token{Kind: token.Identifier, Literal: "main"},
			ReturnType: token.Token{Kind: token.IntType, Literal: "int"},
			Body: &ast.BlockStmt{Statements: []ast.Stmt{
				&ast.ReturnStmt{Value: &ast.BinaryExpr{
					Left:     &ast.IntegerLiteral{Token: token.Token{Kind: token.Integer, Literal: "10"}},
					Operator: token.Token{Kind: token.Plus, Literal: "+"},
					Right: &ast.BinaryExpr{
						Left:     &ast.IntegerLiteral{Token: token.Token{Kind: token.Integer, Literal: "20"}},
						Operator: token.Token{Kind: token.Star, Literal: "*"},
						Right:    &ast.IntegerLiteral{Token: token.Token{Kind: token.Integer, Literal: "3"}},
					},
				}},
			}},
		},
	}}

	want := "Program\n" +
		"└── Function main -> int\n" +
		"    └── Block\n" +
		"        └── Return\n" +
		"            └── Binary +\n" +
		"                ├── Integer 10\n" +
		"                └── Binary *\n" +
		"                    ├── Integer 20\n" +
		"                    └── Integer 3\n"

	if got := ast.Format(program); got != want {
		t.Fatalf("Format() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatShowsVariableStatements(t *testing.T) {
	program := &ast.Program{Functions: []*ast.FunctionDecl{{
		Name:       token.Token{Literal: "main"},
		ReturnType: token.Token{Literal: "int"},
		Body: &ast.BlockStmt{Statements: []ast.Stmt{
			&ast.VariableDecl{
				Name:        token.Token{Literal: "x"},
				Type:        token.Token{Literal: "int"},
				Initializer: &ast.IntegerLiteral{Token: token.Token{Literal: "10"}},
			},
			&ast.Assignment{
				Name: token.Token{Literal: "x"},
				Value: &ast.BinaryExpr{
					Left:     &ast.Identifier{Token: token.Token{Literal: "x"}},
					Operator: token.Token{Literal: "+"},
					Right:    &ast.IntegerLiteral{Token: token.Token{Literal: "20"}},
				},
			},
			&ast.ReturnStmt{Value: &ast.Identifier{Token: token.Token{Literal: "x"}}},
		}},
	}}}

	want := "Program\n" +
		"└── Function main -> int\n" +
		"    └── Block\n" +
		"        ├── Let x: int\n" +
		"        │   └── Integer 10\n" +
		"        ├── Assign x\n" +
		"        │   └── Binary +\n" +
		"        │       ├── Identifier x\n" +
		"        │       └── Integer 20\n" +
		"        └── Return\n" +
		"            └── Identifier x\n"
	if got := ast.Format(program); got != want {
		t.Fatalf("Format() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatShowsBooleanComparisonPrecedence(t *testing.T) {
	expression := &ast.BinaryExpr{
		Left: &ast.UnaryExpr{
			Operator: token.Token{Literal: "!"},
			Operand: &ast.BinaryExpr{
				Left: &ast.BinaryExpr{
					Left:     &ast.IntegerLiteral{Token: token.Token{Literal: "1"}},
					Operator: token.Token{Literal: "+"},
					Right:    &ast.IntegerLiteral{Token: token.Token{Literal: "2"}},
				},
				Operator: token.Token{Literal: "<"},
				Right:    &ast.IntegerLiteral{Token: token.Token{Literal: "4"}},
			},
		},
		Operator: token.Token{Literal: "=="},
		Right:    &ast.BooleanLiteral{Token: token.Token{Literal: "false"}},
	}
	root := &ast.Program{Functions: []*ast.FunctionDecl{{
		Name:       token.Token{Literal: "main"},
		ReturnType: token.Token{Literal: "int"},
		Body: &ast.BlockStmt{Statements: []ast.Stmt{&ast.VariableDecl{
			Name: token.Token{Literal: "flag"}, Type: token.Token{Literal: "bool"}, Initializer: expression,
		}}},
	}}}
	want := "Program\n" +
		"└── Function main -> int\n" +
		"    └── Block\n" +
		"        └── Let flag: bool\n" +
		"            └── Binary ==\n" +
		"                ├── Unary !\n" +
		"                │   └── Binary <\n" +
		"                │       ├── Binary +\n" +
		"                │       │   ├── Integer 1\n" +
		"                │       │   └── Integer 2\n" +
		"                │       └── Integer 4\n" +
		"                └── Boolean false\n"
	if got := ast.Format(root); got != want {
		t.Fatalf("Format() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatShowsParametersCallsAndVoidReturn(t *testing.T) {
	program := &ast.Program{Functions: []*ast.FunctionDecl{{
		Name:       token.Token{Literal: "apply"},
		ReturnType: token.Token{Literal: "void"},
		Parameters: []*ast.Parameter{{Name: token.Token{Literal: "value"}, Type: token.Token{Literal: "int"}}},
		Body: &ast.BlockStmt{Statements: []ast.Stmt{
			&ast.CallStmt{Call: &ast.CallExpr{Name: token.Token{Literal: "show"}, Arguments: []ast.Expr{&ast.Identifier{Token: token.Token{Literal: "value"}}}}},
			&ast.ReturnStmt{},
		}},
	}}}
	want := "Program\n" +
		"└── Function apply -> void\n" +
		"    ├── Parameter value: int\n" +
		"    └── Block\n" +
		"        ├── Call statement\n" +
		"        │   └── Call show\n" +
		"        │       └── Identifier value\n" +
		"        └── Return\n"
	if got := ast.Format(program); got != want {
		t.Fatalf("Format() =\n%s\nwant:\n%s", got, want)
	}
}
