package semantic

import (
	"fmt"
	"math/big"

	"github.com/Saku0512/tanebi/internal/ast"
	"github.com/Saku0512/tanebi/internal/source"
	"github.com/Saku0512/tanebi/internal/token"
)

var (
	maximumInt32       = big.NewInt(2147483647)
	minimumInt32Extent = big.NewInt(2147483648)
)

// Error describes one source-spanned semantic failure.
type Error struct {
	Span    source.Span
	Message string
}

func (err *Error) Error() string { return err.Message }

// Result contains all facts code generation needs from semantic analysis.
type Result struct {
	ExpressionTypes map[ast.Expr]Type
	Declarations    map[*ast.VariableDecl]*Symbol
	Assignments     map[*ast.Assignment]*Symbol
	Identifiers     map[*ast.Identifier]*Symbol
	Parameters      map[*ast.Parameter]*Symbol
	Calls           map[*ast.CallExpr]*FunctionSymbol
	Functions       map[*ast.FunctionDecl]*FunctionSymbol
	Symbols         []*Symbol
}

// Analyze resolves names and checks the currently supported program subset.
func Analyze(program *ast.Program) (*Result, error) {
	if program == nil || len(program.Functions) == 0 {
		return nil, &Error{Message: "program must contain at least one function"}
	}
	analyzer := analyzer{
		result: &Result{
			ExpressionTypes: make(map[ast.Expr]Type),
			Declarations:    make(map[*ast.VariableDecl]*Symbol),
			Assignments:     make(map[*ast.Assignment]*Symbol),
			Identifiers:     make(map[*ast.Identifier]*Symbol),
			Parameters:      make(map[*ast.Parameter]*Symbol),
			Calls:           make(map[*ast.CallExpr]*FunctionSymbol),
			Functions:       make(map[*ast.FunctionDecl]*FunctionSymbol),
		},
		nextSymbolID: 1,
		functions:    make(map[string]*FunctionSymbol),
	}
	for _, function := range program.Functions {
		parameterTypes := make([]Type, len(function.Parameters))
		for index, parameter := range function.Parameters {
			parameterTypes[index] = typeFromToken(parameter.Type)
		}
		symbol := &FunctionSymbol{Name: function.Name.Literal, Parameters: parameterTypes, ReturnType: typeFromToken(function.ReturnType), Declaration: function}
		if _, exists := analyzer.functions[symbol.Name]; exists {
			return nil, &Error{Span: function.Name.Span, Message: fmt.Sprintf("duplicate function %q", symbol.Name)}
		}
		analyzer.functions[symbol.Name] = symbol
		analyzer.result.Functions[function] = symbol
	}
	main, ok := analyzer.functions["main"]
	if !ok {
		return nil, &Error{Message: "program must define main"}
	}
	if len(main.Parameters) != 0 || main.ReturnType != Int {
		return nil, &Error{Span: main.Declaration.Name.Span, Message: "main must have no parameters and return int"}
	}
	for _, function := range program.Functions {
		if err := analyzer.analyzeFunction(function); err != nil {
			return nil, err
		}
	}
	return analyzer.result, nil
}

type analyzer struct {
	result        *Result
	nextSymbolID  SymbolID
	functions     map[string]*FunctionSymbol
	currentReturn Type
}

func (analyzer *analyzer) analyzeFunction(function *ast.FunctionDecl) error {
	if function == nil || function.Body == nil {
		return &Error{Message: "function must have a body"}
	}
	scope := NewScope(nil)
	analyzer.currentReturn = typeFromToken(function.ReturnType)
	for _, parameter := range function.Parameters {
		symbol := &Symbol{ID: analyzer.nextSymbolID, Name: parameter.Name.Literal, Type: typeFromToken(parameter.Type), Parameter: parameter}
		if !scope.Define(symbol) {
			return &Error{Span: parameter.Name.Span, Message: fmt.Sprintf("duplicate variable %q", parameter.Name.Literal)}
		}
		analyzer.nextSymbolID++
		analyzer.result.Parameters[parameter] = symbol
		analyzer.result.Symbols = append(analyzer.result.Symbols, symbol)
	}
	returned, err := analyzer.analyzeBlock(scope, function.Body)
	if err != nil {
		return err
	}
	if analyzer.currentReturn != Void && !returned {
		return &Error{Span: function.Body.Span(), Message: "function must end with a return statement"}
	}
	return nil
}

func (analyzer *analyzer) analyzeBlock(scope *Scope, block *ast.BlockStmt) (bool, error) {
	returned := false
	for _, statement := range block.Statements {
		if returned {
			return false, &Error{Span: statement.Span(), Message: "statement after return is unreachable"}
		}
		switch statement := statement.(type) {
		case *ast.VariableDecl:
			declaredType := typeFromToken(statement.Type)
			initializerType, err := analyzer.analyzeExpression(scope, statement.Initializer)
			if err != nil {
				return false, err
			}
			if initializerType != declaredType {
				return false, typeMismatch(statement.Initializer.Span(), "initializer", declaredType, initializerType)
			}
			symbol := &Symbol{ID: analyzer.nextSymbolID, Name: statement.Name.Literal, Type: declaredType, Declaration: statement}
			if !scope.Define(symbol) {
				return false, &Error{Span: statement.Name.Span, Message: fmt.Sprintf("duplicate variable %q", statement.Name.Literal)}
			}
			analyzer.nextSymbolID++
			analyzer.result.Declarations[statement] = symbol
			analyzer.result.Symbols = append(analyzer.result.Symbols, symbol)
		case *ast.Assignment:
			symbol, ok := scope.Resolve(statement.Name.Literal)
			if !ok {
				return false, undeclared(statement.Name)
			}
			valueType, err := analyzer.analyzeExpression(scope, statement.Value)
			if err != nil {
				return false, err
			}
			if valueType != symbol.Type {
				return false, typeMismatch(statement.Value.Span(), "assignment", symbol.Type, valueType)
			}
			analyzer.result.Assignments[statement] = symbol
		case *ast.ReturnStmt:
			if analyzer.currentReturn == Void {
				if statement.Value != nil {
					return false, &Error{Span: statement.Value.Span(), Message: "void function cannot return a value"}
				}
			} else {
				if statement.Value == nil {
					return false, &Error{Span: statement.Span(), Message: fmt.Sprintf("return requires %s value", analyzer.currentReturn)}
				}
				valueType, err := analyzer.analyzeExpression(scope, statement.Value)
				if err != nil {
					return false, err
				}
				if valueType != analyzer.currentReturn {
					return false, typeMismatch(statement.Value.Span(), "return", analyzer.currentReturn, valueType)
				}
			}
			returned = true
		case *ast.PrintStmt:
			if statement.String == nil {
				if _, err := analyzer.analyzeExpression(scope, statement.Value); err != nil {
					return false, err
				}
			}
		case *ast.IfStmt:
			conditionType, err := analyzer.analyzeExpression(scope, statement.Condition)
			if err != nil {
				return false, err
			}
			if conditionType != Bool {
				return false, typeMismatch(statement.Condition.Span(), "if condition", Bool, conditionType)
			}
			thenReturned, err := analyzer.analyzeBlock(NewScope(scope), statement.Then)
			if err != nil {
				return false, err
			}
			elseReturned := false
			if statement.Else != nil {
				elseReturned, err = analyzer.analyzeBlock(NewScope(scope), statement.Else)
				if err != nil {
					return false, err
				}
			}
			returned = statement.Else != nil && thenReturned && elseReturned
		case *ast.WhileStmt:
			conditionType, err := analyzer.analyzeExpression(scope, statement.Condition)
			if err != nil {
				return false, err
			}
			if conditionType != Bool {
				return false, typeMismatch(statement.Condition.Span(), "while condition", Bool, conditionType)
			}
			if _, err := analyzer.analyzeBlock(NewScope(scope), statement.Body); err != nil {
				return false, err
			}
		case *ast.CallStmt:
			if _, err := analyzer.analyzeCall(scope, statement.Call, true); err != nil {
				return false, err
			}
		default:
			return false, &Error{Span: statement.Span(), Message: fmt.Sprintf("unsupported statement %T", statement)}
		}
	}
	return returned, nil
}

func (analyzer *analyzer) analyzeExpression(scope *Scope, expression ast.Expr) (Type, error) {
	switch expression := expression.(type) {
	case *ast.IntegerLiteral:
		return analyzer.analyzeInteger(expression, false)
	case *ast.BooleanLiteral:
		return analyzer.recordType(expression, Bool), nil
	case *ast.InputExpr:
		return analyzer.recordType(expression, Int), nil
	case *ast.CallExpr:
		return analyzer.analyzeCall(scope, expression, false)
	case *ast.Identifier:
		symbol, ok := scope.Resolve(expression.Token.Literal)
		if !ok {
			return Invalid, undeclared(expression.Token)
		}
		analyzer.result.Identifiers[expression] = symbol
		return analyzer.recordType(expression, symbol.Type), nil
	case *ast.UnaryExpr:
		if expression.Operator.Kind == token.Minus {
			if literal, ok := expression.Operand.(*ast.IntegerLiteral); ok && !expression.OperandParenthesized {
				if _, err := analyzer.analyzeInteger(literal, true); err != nil {
					return Invalid, err
				}
				return analyzer.recordType(expression, Int), nil
			}
			operandType, err := analyzer.analyzeExpression(scope, expression.Operand)
			if err != nil {
				return Invalid, err
			}
			if operandType != Int {
				return Invalid, operatorTypeError(expression.Operator, "int")
			}
			return analyzer.recordType(expression, Int), nil
		}
		if expression.Operator.Kind == token.Bang {
			operandType, err := analyzer.analyzeExpression(scope, expression.Operand)
			if err != nil {
				return Invalid, err
			}
			if operandType != Bool {
				return Invalid, operatorTypeError(expression.Operator, "bool")
			}
			return analyzer.recordType(expression, Bool), nil
		}
		return Invalid, &Error{Span: expression.Operator.Span, Message: fmt.Sprintf("unsupported unary operator %q", expression.Operator.Literal)}
	case *ast.BinaryExpr:
		leftType, err := analyzer.analyzeExpression(scope, expression.Left)
		if err != nil {
			return Invalid, err
		}
		rightType, err := analyzer.analyzeExpression(scope, expression.Right)
		if err != nil {
			return Invalid, err
		}
		switch expression.Operator.Kind {
		case token.Plus, token.Minus, token.Star, token.Slash, token.Percent:
			if leftType != Int || rightType != Int {
				return Invalid, operatorOperandError(expression.Operator, "int operands")
			}
			return analyzer.recordType(expression, Int), nil
		case token.Less, token.LessEqual, token.Greater, token.GreaterEqual:
			if leftType != Int || rightType != Int {
				return Invalid, operatorOperandError(expression.Operator, "int operands")
			}
			return analyzer.recordType(expression, Bool), nil
		case token.Equal, token.NotEqual:
			if leftType != rightType || (leftType != Int && leftType != Bool) {
				return Invalid, operatorOperandError(expression.Operator, "matching operand types")
			}
			return analyzer.recordType(expression, Bool), nil
		default:
			return Invalid, &Error{Span: expression.Operator.Span, Message: fmt.Sprintf("unsupported binary operator %q", expression.Operator.Literal)}
		}
	default:
		if expression == nil {
			return Invalid, &Error{Message: "cannot analyze a nil expression"}
		}
		return Invalid, &Error{Span: expression.Span(), Message: fmt.Sprintf("unsupported expression %T", expression)}
	}
}

func (analyzer *analyzer) analyzeInteger(literal *ast.IntegerLiteral, allowMinimumMagnitude bool) (Type, error) {
	value, ok := new(big.Int).SetString(literal.Token.Literal, 10)
	if !ok || value.Sign() < 0 {
		return Invalid, &Error{Span: literal.Token.Span, Message: fmt.Sprintf("integer literal %q is not a valid 32-bit decimal value", literal.Token.Literal)}
	}
	maximum := maximumInt32
	if allowMinimumMagnitude {
		maximum = minimumInt32Extent
	}
	if value.Cmp(maximum) > 0 {
		return Invalid, &Error{Span: literal.Token.Span, Message: fmt.Sprintf("integer literal %q is outside the supported 32-bit range", literal.Token.Literal)}
	}
	return analyzer.recordType(literal, Int), nil
}

func (analyzer *analyzer) recordType(expression ast.Expr, value Type) Type {
	analyzer.result.ExpressionTypes[expression] = value
	return value
}

func typeFromToken(typeToken token.Token) Type {
	if typeToken.Kind == token.VoidType {
		return Void
	}
	if typeToken.Kind == token.BoolType {
		return Bool
	}
	return Int
}

func (analyzer *analyzer) analyzeCall(scope *Scope, call *ast.CallExpr, asStatement bool) (Type, error) {
	function, ok := analyzer.functions[call.Name.Literal]
	if !ok {
		return Invalid, &Error{Span: call.Name.Span, Message: fmt.Sprintf("undeclared function %q", call.Name.Literal)}
	}
	if len(call.Arguments) != len(function.Parameters) {
		return Invalid, &Error{Span: call.Span(), Message: fmt.Sprintf("function %q expects %d arguments, got %d", function.Name, len(function.Parameters), len(call.Arguments))}
	}
	for index, argument := range call.Arguments {
		actual, err := analyzer.analyzeExpression(scope, argument)
		if err != nil {
			return Invalid, err
		}
		if actual != function.Parameters[index] {
			return Invalid, typeMismatch(argument.Span(), fmt.Sprintf("argument %d", index+1), function.Parameters[index], actual)
		}
	}
	analyzer.result.Calls[call] = function
	if function.ReturnType == Void && !asStatement {
		return Invalid, &Error{Span: call.Span(), Message: "void call cannot be used as a value"}
	}
	if function.ReturnType != Void {
		analyzer.recordType(call, function.ReturnType)
	}
	return function.ReturnType, nil
}

func undeclared(identifier token.Token) *Error {
	return &Error{Span: identifier.Span, Message: fmt.Sprintf("undeclared variable %q", identifier.Literal)}
}

func typeMismatch(span source.Span, context string, expected Type, actual Type) *Error {
	return &Error{Span: span, Message: fmt.Sprintf("%s type mismatch: expected %s, got %s", context, expected, actual)}
}

func operatorTypeError(operator token.Token, required string) *Error {
	return &Error{Span: operator.Span, Message: fmt.Sprintf("operator %q requires %s", operator.Literal, required)}
}

func operatorOperandError(operator token.Token, required string) *Error {
	return &Error{Span: operator.Span, Message: fmt.Sprintf("operator %q requires %s", operator.Literal, required)}
}
