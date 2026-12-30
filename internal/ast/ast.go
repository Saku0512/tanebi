// Package ast defines Tanebi's syntax-only abstract syntax tree.
package ast

import (
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

// Node is any source-spanned AST node.
type Node interface {
	Span() source.Span
}

// Expr is an expression node.
type Expr interface {
	Node
	exprNode()
}

// Stmt is a statement node.
type Stmt interface {
	Node
	stmtNode()
}

// Program is a complete Tanebi compilation unit.
type Program struct {
	Functions []*FunctionDecl
	Source    source.Span
}

// FunctionDecl is a top-level function definition.
type FunctionDecl struct {
	Fn         token.Token
	Name       token.Token
	Parameters []*Parameter
	ReturnType token.Token
	Body       *BlockStmt
	Source     source.Span
}

// Parameter declares one named function input.
type Parameter struct {
	Name   token.Token
	Colon  token.Token
	Type   token.Token
	Source source.Span
}

// BlockStmt is a braced sequence of statements.
// It is not a Stmt because Tanebi has no standalone block statement.
type BlockStmt struct {
	Statements []Stmt
	Source     source.Span
}

// ReturnStmt returns a value from the current function.
type ReturnStmt struct {
	Keyword   token.Token
	Value     Expr
	Semicolon token.Token
	Source    source.Span
}

// VariableDecl binds an integer variable to an initializer value.
type VariableDecl struct {
	Keyword     token.Token
	Name        token.Token
	Colon       token.Token
	Type        token.Token
	Assign      token.Token
	Initializer Expr
	Semicolon   token.Token
	Source      source.Span
}

// Assignment replaces the value stored in an existing variable.
type Assignment struct {
	Name      token.Token
	Assign    token.Token
	Value     Expr
	Semicolon token.Token
	Source    source.Span
}

// PrintStmt writes one value or string literal followed by a newline.
type PrintStmt struct {
	Keyword    token.Token
	LeftParen  token.Token
	Value      Expr
	String     *StringLiteral
	RightParen token.Token
	Semicolon  token.Token
	Source     source.Span
}

// IfStmt conditionally executes one of two blocks.
type IfStmt struct {
	Keyword     token.Token
	Condition   Expr
	Then        *BlockStmt
	ElseKeyword token.Token
	Else        *BlockStmt
	Source      source.Span
}

// WhileStmt repeatedly executes a block while its condition is true.
type WhileStmt struct {
	Keyword   token.Token
	Condition Expr
	Body      *BlockStmt
	Source    source.Span
}

// CallStmt evaluates a call and discards its result.
type CallStmt struct {
	Call      *CallExpr
	Semicolon token.Token
	Source    source.Span
}

// IntegerLiteral is an unvalidated decimal integer spelling.
type IntegerLiteral struct {
	Token  token.Token
	Source source.Span
}

// BooleanLiteral is a true or false value.
type BooleanLiteral struct {
	Token  token.Token
	Source source.Span
}

// StringLiteral is a print-only decoded UTF-8 string.
type StringLiteral struct {
	Token  token.Token
	Source source.Span
}

// InputExpr reads one signed 32-bit integer from standard input.
type InputExpr struct {
	Keyword    token.Token
	LeftParen  token.Token
	RightParen token.Token
	Source     source.Span
}

// CallExpr invokes a user-defined function.
type CallExpr struct {
	Name       token.Token
	LeftParen  token.Token
	Arguments  []Expr
	RightParen token.Token
	Source     source.Span
}

// Identifier refers to a variable by name.
type Identifier struct {
	Token  token.Token
	Source source.Span
}

// UnaryExpr applies one prefix operator to an operand.
type UnaryExpr struct {
	Operator             token.Token
	Operand              Expr
	OperandParenthesized bool
	Source               source.Span
}

// BinaryExpr applies one infix operator to two operands.
type BinaryExpr struct {
	Left     Expr
	Operator token.Token
	Right    Expr
	Source   source.Span
}

func (node *Program) Span() source.Span        { return node.Source }
func (node *FunctionDecl) Span() source.Span   { return node.Source }
func (node *Parameter) Span() source.Span      { return node.Source }
func (node *BlockStmt) Span() source.Span      { return node.Source }
func (node *ReturnStmt) Span() source.Span     { return node.Source }
func (node *VariableDecl) Span() source.Span   { return node.Source }
func (node *Assignment) Span() source.Span     { return node.Source }
func (node *PrintStmt) Span() source.Span      { return node.Source }
func (node *IfStmt) Span() source.Span         { return node.Source }
func (node *WhileStmt) Span() source.Span      { return node.Source }
func (node *CallStmt) Span() source.Span       { return node.Source }
func (node *IntegerLiteral) Span() source.Span { return node.Source }
func (node *BooleanLiteral) Span() source.Span { return node.Source }
func (node *StringLiteral) Span() source.Span  { return node.Source }
func (node *InputExpr) Span() source.Span      { return node.Source }
func (node *CallExpr) Span() source.Span       { return node.Source }
func (node *Identifier) Span() source.Span     { return node.Source }
func (node *UnaryExpr) Span() source.Span      { return node.Source }
func (node *BinaryExpr) Span() source.Span     { return node.Source }

func (*ReturnStmt) stmtNode()   {}
func (*VariableDecl) stmtNode() {}
func (*Assignment) stmtNode()   {}
func (*PrintStmt) stmtNode()    {}
func (*IfStmt) stmtNode()       {}
func (*WhileStmt) stmtNode()    {}
func (*CallStmt) stmtNode()     {}

func (*IntegerLiteral) exprNode() {}
func (*BooleanLiteral) exprNode() {}
func (*InputExpr) exprNode()      {}
func (*CallExpr) exprNode()       {}
func (*Identifier) exprNode()     {}
func (*UnaryExpr) exprNode()      {}
func (*BinaryExpr) exprNode()     {}
