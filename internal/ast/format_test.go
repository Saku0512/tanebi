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
