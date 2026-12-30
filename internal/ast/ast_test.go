package ast_test

import (
	"testing"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/source"
)

var (
	_ ast.Expr = (*ast.IntegerLiteral)(nil)
	_ ast.Expr = (*ast.BooleanLiteral)(nil)
	_ ast.Expr = (*ast.UnaryExpr)(nil)
	_ ast.Expr = (*ast.BinaryExpr)(nil)
	_ ast.Expr = (*ast.Identifier)(nil)
	_ ast.Expr = (*ast.InputExpr)(nil)
	_ ast.Expr = (*ast.CallExpr)(nil)
	_ ast.Stmt = (*ast.ReturnStmt)(nil)
	_ ast.Stmt = (*ast.VariableDecl)(nil)
	_ ast.Stmt = (*ast.Assignment)(nil)
	_ ast.Stmt = (*ast.PrintStmt)(nil)
	_ ast.Stmt = (*ast.IfStmt)(nil)
	_ ast.Stmt = (*ast.WhileStmt)(nil)
	_ ast.Stmt = (*ast.CallStmt)(nil)
)

func TestConcreteNodesReturnTheirSourceSpan(t *testing.T) {
	tests := []struct {
		name string
		node ast.Node
		want source.Span
	}{
		{"program", &ast.Program{Source: source.Span{Start: 1, End: 2}}, source.Span{Start: 1, End: 2}},
		{"function", &ast.FunctionDecl{Source: source.Span{Start: 2, End: 4}}, source.Span{Start: 2, End: 4}},
		{"parameter", &ast.Parameter{Source: source.Span{Start: 3, End: 4}}, source.Span{Start: 3, End: 4}},
		{"block", &ast.BlockStmt{Source: source.Span{Start: 4, End: 7}}, source.Span{Start: 4, End: 7}},
		{"return", &ast.ReturnStmt{Source: source.Span{Start: 7, End: 11}}, source.Span{Start: 7, End: 11}},
		{"integer", &ast.IntegerLiteral{Source: source.Span{Start: 11, End: 16}}, source.Span{Start: 11, End: 16}},
		{"boolean", &ast.BooleanLiteral{Source: source.Span{Start: 16, End: 20}}, source.Span{Start: 16, End: 20}},
		{"unary", &ast.UnaryExpr{Source: source.Span{Start: 20, End: 22}}, source.Span{Start: 20, End: 22}},
		{"binary", &ast.BinaryExpr{Source: source.Span{Start: 22, End: 29}}, source.Span{Start: 22, End: 29}},
		{"identifier", &ast.Identifier{Source: source.Span{Start: 29, End: 31}}, source.Span{Start: 29, End: 31}},
		{"variable declaration", &ast.VariableDecl{Source: source.Span{Start: 31, End: 35}}, source.Span{Start: 31, End: 35}},
		{"assignment", &ast.Assignment{Source: source.Span{Start: 35, End: 40}}, source.Span{Start: 35, End: 40}},
		{"input", &ast.InputExpr{Source: source.Span{Start: 40, End: 47}}, source.Span{Start: 40, End: 47}},
		{"string", &ast.StringLiteral{Source: source.Span{Start: 47, End: 52}}, source.Span{Start: 47, End: 52}},
		{"print", &ast.PrintStmt{Source: source.Span{Start: 52, End: 60}}, source.Span{Start: 52, End: 60}},
		{"call expression", &ast.CallExpr{Source: source.Span{Start: 60, End: 65}}, source.Span{Start: 60, End: 65}},
		{"call statement", &ast.CallStmt{Source: source.Span{Start: 65, End: 71}}, source.Span{Start: 65, End: 71}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.node.Span(); got != test.want {
				t.Fatalf("Span() = %+v, want %+v", got, test.want)
			}
		})
	}

	if _, ok := any(&ast.Program{}).(ast.Expr); ok {
		t.Fatal("Program unexpectedly satisfies ast.Expr")
	}
	if _, ok := any(&ast.BlockStmt{}).(ast.Stmt); ok {
		t.Fatal("BlockStmt unexpectedly satisfies ast.Stmt")
	}
}
