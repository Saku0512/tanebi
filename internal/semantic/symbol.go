package semantic

import "github.com/Saku0512/tanebi/internal/ast"

// SymbolID identifies one declaration independently of its source spelling.
type SymbolID uint64

// Symbol is a resolved local variable.
type Symbol struct {
	ID          SymbolID
	Name        string
	Type        Type
	Declaration *ast.VariableDecl
	Parameter   *ast.Parameter
}

type FunctionSymbol struct {
	Name        string
	Parameters  []Type
	ReturnType  Type
	Declaration *ast.FunctionDecl
}
