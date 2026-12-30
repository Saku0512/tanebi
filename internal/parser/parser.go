// Package parser converts Tanebi tokens into an abstract syntax tree.
package parser

import (
	"fmt"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

// Error describes the first syntax error in a source file.
type Error struct {
	Filename string
	Span     source.Span
	Position source.Position
	Message  string
}

// Error formats a compact positioned diagnostic.
func (err *Error) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", err.Filename, err.Position.Line, err.Position.Column, err.Message)
}

// Parse converts a complete lexer token stream into the Chapter 13 AST subset.
func Parse(filename string, input []byte, tokens []token.Token) (*ast.Program, error) {
	if len(tokens) == 0 || tokens[len(tokens)-1].Kind != token.EOF {
		span := source.Span{Start: len(input), End: len(input)}
		return nil, syntaxError(filename, input, span, "token stream must end with EOF")
	}
	for index, current := range tokens[:len(tokens)-1] {
		if current.Kind == token.EOF {
			return nil, syntaxError(
				filename,
				input,
				current.Span,
				fmt.Sprintf("EOF token at index %d must appear only at the end of the token stream", index),
			)
		}
	}

	parser := parser{filename: filename, input: input, tokens: tokens}
	return parser.parseProgram()
}

type parser struct {
	filename string
	input    []byte
	tokens   []token.Token
	index    int
}

func (parser *parser) parseProgram() (*ast.Program, error) {
	if parser.current().Kind == token.EOF {
		return nil, parser.unexpected("fn")
	}

	functions := make([]*ast.FunctionDecl, 0)
	for parser.current().Kind != token.EOF {
		if parser.current().Kind != token.Fn {
			return nil, parser.unexpected("fn")
		}
		function, err := parser.parseFunction()
		if err != nil {
			return nil, err
		}
		functions = append(functions, function)
	}

	return &ast.Program{
		Functions: functions,
		Source: source.Span{
			Start: functions[0].Span().Start,
			End:   functions[len(functions)-1].Span().End,
		},
	}, nil
}

func (parser *parser) parseFunction() (*ast.FunctionDecl, error) {
	fn, err := parser.expect(token.Fn, "fn")
	if err != nil {
		return nil, err
	}
	name, err := parser.expect(token.Identifier, "function name identifier")
	if err != nil {
		return nil, err
	}
	if _, err := parser.expect(token.LeftParen, "("); err != nil {
		return nil, err
	}
	parameters := make([]*ast.Parameter, 0)
	if parser.current().Kind != token.RightParen {
		for {
			name, err := parser.expect(token.Identifier, "parameter name identifier")
			if err != nil {
				return nil, err
			}
			colon, err := parser.expect(token.Colon, ":")
			if err != nil {
				return nil, err
			}
			typeToken := parser.current()
			if typeToken.Kind != token.IntType && typeToken.Kind != token.BoolType {
				return nil, parser.unexpected("int or bool parameter type")
			}
			parser.advance()
			parameters = append(parameters, &ast.Parameter{Name: name, Colon: colon, Type: typeToken, Source: source.Span{Start: name.Span.Start, End: typeToken.Span.End}})
			if parser.current().Kind != token.Comma {
				break
			}
			parser.advance()
		}
	}
	if _, err := parser.expect(token.RightParen, ")"); err != nil {
		return nil, err
	}
	if _, err := parser.expect(token.Colon, ":"); err != nil {
		return nil, err
	}
	returnType := parser.current()
	if returnType.Kind != token.IntType && returnType.Kind != token.BoolType && returnType.Kind != token.VoidType {
		return nil, parser.unexpected("return type")
	}
	parser.advance()
	body, err := parser.parseBlock()
	if err != nil {
		return nil, err
	}

	return &ast.FunctionDecl{
		Fn:         fn,
		Name:       name,
		Parameters: parameters,
		ReturnType: returnType,
		Body:       body,
		Source:     source.Span{Start: fn.Span.Start, End: body.Span().End},
	}, nil
}

func (parser *parser) parseBlock() (*ast.BlockStmt, error) {
	leftBrace, err := parser.expect(token.LeftBrace, "{")
	if err != nil {
		return nil, err
	}

	statements := make([]ast.Stmt, 0)
	for parser.current().Kind != token.RightBrace {
		if parser.current().Kind == token.EOF {
			return nil, parser.unexpected("}")
		}
		statement, err := parser.parseStatement()
		if err != nil {
			return nil, err
		}
		statements = append(statements, statement)
	}

	rightBrace, err := parser.expect(token.RightBrace, "}")
	if err != nil {
		return nil, err
	}
	return &ast.BlockStmt{
		Statements: statements,
		Source:     source.Span{Start: leftBrace.Span.Start, End: rightBrace.Span.End},
	}, nil
}

func (parser *parser) parseStatement() (ast.Stmt, error) {
	switch parser.current().Kind {
	case token.Return:
		return parser.parseReturnStatement()
	case token.Let:
		return parser.parseVariableDeclaration()
	case token.Identifier:
		if parser.peek().Kind == token.LeftParen {
			return parser.parseCallStatement()
		}
		return parser.parseAssignment()
	case token.Print:
		return parser.parsePrintStatement()
	case token.If:
		return parser.parseIfStatement()
	case token.While:
		return parser.parseWhileStatement()
	default:
		return nil, parser.unexpected("return, let, assignment, print, or }")
	}
}

func (parser *parser) parseCallStatement() (*ast.CallStmt, error) {
	call, err := parser.parseCall()
	if err != nil {
		return nil, err
	}
	semicolon, err := parser.expect(token.Semicolon, ";")
	if err != nil {
		return nil, err
	}
	return &ast.CallStmt{Call: call, Semicolon: semicolon, Source: source.Span{Start: call.Span().Start, End: semicolon.Span.End}}, nil
}

func (parser *parser) parseWhileStatement() (*ast.WhileStmt, error) {
	keyword, err := parser.expect(token.While, "while")
	if err != nil {
		return nil, err
	}
	condition, err := parser.parseExpression()
	if err != nil {
		return nil, err
	}
	body, err := parser.parseBlock()
	if err != nil {
		return nil, err
	}
	return &ast.WhileStmt{Keyword: keyword, Condition: condition, Body: body, Source: source.Span{Start: keyword.Span.Start, End: body.Span().End}}, nil
}

func (parser *parser) parseIfStatement() (*ast.IfStmt, error) {
	keyword, err := parser.expect(token.If, "if")
	if err != nil {
		return nil, err
	}
	condition, err := parser.parseExpression()
	if err != nil {
		return nil, err
	}
	thenBlock, err := parser.parseBlock()
	if err != nil {
		return nil, err
	}
	statement := &ast.IfStmt{Keyword: keyword, Condition: condition, Then: thenBlock, Source: source.Span{Start: keyword.Span.Start, End: thenBlock.Span().End}}
	if parser.current().Kind == token.Else {
		statement.ElseKeyword = parser.advance()
		statement.Else, err = parser.parseBlock()
		if err != nil {
			return nil, err
		}
		statement.Source.End = statement.Else.Span().End
	}
	return statement, nil
}

func (parser *parser) parsePrintStatement() (*ast.PrintStmt, error) {
	keyword, err := parser.expect(token.Print, "print")
	if err != nil {
		return nil, err
	}
	leftParen, err := parser.expect(token.LeftParen, "(")
	if err != nil {
		return nil, err
	}
	var value ast.Expr
	var stringLiteral *ast.StringLiteral
	if parser.current().Kind == token.String {
		literal := parser.advance()
		stringLiteral = &ast.StringLiteral{Token: literal, Source: literal.Span}
	} else {
		value, err = parser.parseExpression()
		if err != nil {
			return nil, err
		}
	}
	rightParen, err := parser.expect(token.RightParen, ")")
	if err != nil {
		return nil, err
	}
	semicolon, err := parser.expect(token.Semicolon, ";")
	if err != nil {
		return nil, err
	}
	return &ast.PrintStmt{Keyword: keyword, LeftParen: leftParen, Value: value, String: stringLiteral, RightParen: rightParen, Semicolon: semicolon, Source: source.Span{Start: keyword.Span.Start, End: semicolon.Span.End}}, nil
}

func (parser *parser) parseVariableDeclaration() (*ast.VariableDecl, error) {
	keyword, err := parser.expect(token.Let, "let")
	if err != nil {
		return nil, err
	}
	name, err := parser.expect(token.Identifier, "variable name identifier")
	if err != nil {
		return nil, err
	}
	colon, err := parser.expect(token.Colon, ":")
	if err != nil {
		return nil, err
	}
	typeToken := parser.current()
	if typeToken.Kind != token.IntType && typeToken.Kind != token.BoolType {
		return nil, parser.unexpected("int or bool variable type")
	}
	parser.advance()
	assign, err := parser.expect(token.Assign, "=")
	if err != nil {
		return nil, err
	}
	initializer, err := parser.parseExpression()
	if err != nil {
		return nil, err
	}
	semicolon, err := parser.expect(token.Semicolon, ";")
	if err != nil {
		return nil, err
	}
	return &ast.VariableDecl{
		Keyword:     keyword,
		Name:        name,
		Colon:       colon,
		Type:        typeToken,
		Assign:      assign,
		Initializer: initializer,
		Semicolon:   semicolon,
		Source:      source.Span{Start: keyword.Span.Start, End: semicolon.Span.End},
	}, nil
}

func (parser *parser) parseAssignment() (*ast.Assignment, error) {
	name, err := parser.expect(token.Identifier, "variable name identifier")
	if err != nil {
		return nil, err
	}
	assign, err := parser.expect(token.Assign, "=")
	if err != nil {
		return nil, err
	}
	value, err := parser.parseExpression()
	if err != nil {
		return nil, err
	}
	semicolon, err := parser.expect(token.Semicolon, ";")
	if err != nil {
		return nil, err
	}
	return &ast.Assignment{
		Name:      name,
		Assign:    assign,
		Value:     value,
		Semicolon: semicolon,
		Source:    source.Span{Start: name.Span.Start, End: semicolon.Span.End},
	}, nil
}

func (parser *parser) parseReturnStatement() (*ast.ReturnStmt, error) {
	keyword, err := parser.expect(token.Return, "return")
	if err != nil {
		return nil, err
	}
	var value ast.Expr
	if parser.current().Kind != token.Semicolon {
		value, err = parser.parseExpression()
		if err != nil {
			return nil, err
		}
	}
	semicolon, err := parser.expect(token.Semicolon, ";")
	if err != nil {
		return nil, err
	}
	return &ast.ReturnStmt{
		Keyword:   keyword,
		Value:     value,
		Semicolon: semicolon,
		Source:    source.Span{Start: keyword.Span.Start, End: semicolon.Span.End},
	}, nil
}

func (parser *parser) parseExpression() (ast.Expr, error) {
	return parser.parseEquality()
}

func (parser *parser) parseEquality() (ast.Expr, error) {
	left, err := parser.parseComparison()
	if err != nil {
		return nil, err
	}
	for parser.current().Kind == token.Equal || parser.current().Kind == token.NotEqual {
		operator := parser.advance()
		right, err := parser.parseComparison()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Left: left, Operator: operator, Right: right, Source: source.Span{Start: left.Span().Start, End: right.Span().End}}
	}
	return left, nil
}

func (parser *parser) parseComparison() (ast.Expr, error) {
	left, err := parser.parseAdditive()
	if err != nil {
		return nil, err
	}
	for isComparison(parser.current().Kind) {
		operator := parser.advance()
		right, err := parser.parseAdditive()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{Left: left, Operator: operator, Right: right, Source: source.Span{Start: left.Span().Start, End: right.Span().End}}
	}
	return left, nil
}

func (parser *parser) parseAdditive() (ast.Expr, error) {
	left, err := parser.parseMultiplicative()
	if err != nil {
		return nil, err
	}

	for parser.current().Kind == token.Plus || parser.current().Kind == token.Minus {
		operator := parser.advance()
		right, err := parser.parseMultiplicative()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{
			Left:     left,
			Operator: operator,
			Right:    right,
			Source:   source.Span{Start: left.Span().Start, End: right.Span().End},
		}
	}
	return left, nil
}

func (parser *parser) parseMultiplicative() (ast.Expr, error) {
	left, err := parser.parseUnary()
	if err != nil {
		return nil, err
	}

	for parser.current().Kind == token.Star || parser.current().Kind == token.Slash || parser.current().Kind == token.Percent {
		operator := parser.advance()
		right, err := parser.parseUnary()
		if err != nil {
			return nil, err
		}
		left = &ast.BinaryExpr{
			Left:     left,
			Operator: operator,
			Right:    right,
			Source:   source.Span{Start: left.Span().Start, End: right.Span().End},
		}
	}
	return left, nil
}

func (parser *parser) parseUnary() (ast.Expr, error) {
	if parser.current().Kind == token.Minus || parser.current().Kind == token.Bang {
		operator := parser.advance()
		operandParenthesized := parser.current().Kind == token.LeftParen
		operand, err := parser.parseUnary()
		if err != nil {
			return nil, err
		}
		return &ast.UnaryExpr{
			Operator:             operator,
			Operand:              operand,
			OperandParenthesized: operandParenthesized,
			Source:               source.Span{Start: operator.Span.Start, End: operand.Span().End},
		}, nil
	}
	return parser.parsePrimary()
}

func (parser *parser) parsePrimary() (ast.Expr, error) {
	if parser.current().Kind == token.Input {
		keyword := parser.advance()
		leftParen, err := parser.expect(token.LeftParen, "(")
		if err != nil {
			return nil, err
		}
		rightParen, err := parser.expect(token.RightParen, ")")
		if err != nil {
			return nil, err
		}
		return &ast.InputExpr{Keyword: keyword, LeftParen: leftParen, RightParen: rightParen, Source: source.Span{Start: keyword.Span.Start, End: rightParen.Span.End}}, nil
	}
	if parser.current().Kind == token.Identifier {
		if parser.peek().Kind == token.LeftParen {
			return parser.parseCall()
		}
		identifier := parser.advance()
		return &ast.Identifier{Token: identifier, Source: identifier.Span}, nil
	}
	if parser.current().Kind == token.Integer {
		literal := parser.advance()
		return &ast.IntegerLiteral{Token: literal, Source: literal.Span}, nil
	}
	if parser.current().Kind == token.True || parser.current().Kind == token.False {
		literal := parser.advance()
		return &ast.BooleanLiteral{Token: literal, Source: literal.Span}, nil
	}
	if parser.current().Kind == token.LeftParen {
		parser.advance()
		expression, err := parser.parseExpression()
		if err != nil {
			return nil, err
		}
		if _, err := parser.expect(token.RightParen, ")"); err != nil {
			return nil, err
		}
		return expression, nil
	}
	return nil, parser.unexpected("identifier, literal expression, or (")
}

func (parser *parser) parseCall() (*ast.CallExpr, error) {
	name, err := parser.expect(token.Identifier, "function name")
	if err != nil {
		return nil, err
	}
	left, err := parser.expect(token.LeftParen, "(")
	if err != nil {
		return nil, err
	}
	arguments := make([]ast.Expr, 0)
	if parser.current().Kind != token.RightParen {
		for {
			argument, err := parser.parseExpression()
			if err != nil {
				return nil, err
			}
			arguments = append(arguments, argument)
			if parser.current().Kind != token.Comma {
				break
			}
			parser.advance()
		}
	}
	right, err := parser.expect(token.RightParen, ")")
	if err != nil {
		return nil, err
	}
	return &ast.CallExpr{Name: name, LeftParen: left, Arguments: arguments, RightParen: right, Source: source.Span{Start: name.Span.Start, End: right.Span.End}}, nil
}

func isComparison(kind token.Kind) bool {
	return kind == token.Less || kind == token.LessEqual || kind == token.Greater || kind == token.GreaterEqual
}

func (parser *parser) current() token.Token {
	if parser.index >= len(parser.tokens) {
		return token.Token{Kind: token.EOF, Span: source.Span{Start: len(parser.input), End: len(parser.input)}}
	}
	return parser.tokens[parser.index]
}

func (parser *parser) peek() token.Token {
	if parser.index+1 >= len(parser.tokens) {
		return token.Token{Kind: token.EOF, Span: source.Span{Start: len(parser.input), End: len(parser.input)}}
	}
	return parser.tokens[parser.index+1]
}

func (parser *parser) expect(kind token.Kind, description string) (token.Token, error) {
	current := parser.current()
	if current.Kind != kind {
		return token.Token{}, parser.unexpected(description)
	}
	return parser.advance(), nil
}

func (parser *parser) advance() token.Token {
	current := parser.current()
	if parser.index < len(parser.tokens) {
		parser.index++
	}
	return current
}

func (parser *parser) unexpected(expected string) *Error {
	current := parser.current()
	return syntaxError(
		parser.filename,
		parser.input,
		current.Span,
		fmt.Sprintf("expected %s, found %s", expected, current.Kind),
	)
}

func syntaxError(filename string, input []byte, span source.Span, message string) *Error {
	position, err := source.PositionAt(input, span.Start)
	if err != nil {
		position = source.Position{Offset: span.Start, Line: 1, Column: 1}
	}
	return &Error{Filename: filename, Span: span, Position: position, Message: message}
}
