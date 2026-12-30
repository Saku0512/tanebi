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
