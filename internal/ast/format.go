package ast

import (
	"fmt"
	"strings"
)

// Format returns a deterministic tree representation of node.
func Format(node Node) string {
	root := formatNode(node)
	var result strings.Builder
	result.WriteString(root.label)
	result.WriteByte('\n')
	writeChildren(&result, root.children, "")
	return result.String()
}

type formattedNode struct {
	label    string
	children []formattedNode
}

func formatNode(node Node) formattedNode {
	switch node := node.(type) {
	case *Program:
		children := make([]formattedNode, 0, len(node.Functions))
		for _, function := range node.Functions {
			children = append(children, formatNode(function))
		}
		return formattedNode{label: "Program", children: children}
	case *FunctionDecl:
		children := make([]formattedNode, 0, len(node.Parameters)+1)
		for _, parameter := range node.Parameters {
			children = append(children, formatNode(parameter))
		}
		children = append(children, formatNode(node.Body))
		return formattedNode{
			label:    fmt.Sprintf("Function %s -> %s", node.Name.Literal, node.ReturnType.Literal),
			children: children,
		}
	case *Parameter:
		return formattedNode{label: fmt.Sprintf("Parameter %s: %s", node.Name.Literal, node.Type.Literal)}
	case *BlockStmt:
		children := make([]formattedNode, 0, len(node.Statements))
		for _, statement := range node.Statements {
			children = append(children, formatNode(statement))
		}
		return formattedNode{label: "Block", children: children}
	case *ReturnStmt:
		if node.Value == nil {
			return formattedNode{label: "Return"}
		}
		return formattedNode{label: "Return", children: []formattedNode{formatNode(node.Value)}}
	case *VariableDecl:
		return formattedNode{
			label:    fmt.Sprintf("Let %s: %s", node.Name.Literal, node.Type.Literal),
			children: []formattedNode{formatNode(node.Initializer)},
		}
	case *Assignment:
		return formattedNode{label: "Assign " + node.Name.Literal, children: []formattedNode{formatNode(node.Value)}}
	case *PrintStmt:
		if node.String != nil {
			return formattedNode{label: "Print", children: []formattedNode{formatNode(node.String)}}
		}
		return formattedNode{label: "Print", children: []formattedNode{formatNode(node.Value)}}
	case *IfStmt:
		children := []formattedNode{{label: "Condition", children: []formattedNode{formatNode(node.Condition)}}, {label: "Then", children: []formattedNode{formatNode(node.Then)}}}
		if node.Else != nil {
			children = append(children, formattedNode{label: "Else", children: []formattedNode{formatNode(node.Else)}})
		}
		return formattedNode{label: "If", children: children}
	case *WhileStmt:
		return formattedNode{label: "While", children: []formattedNode{{label: "Condition", children: []formattedNode{formatNode(node.Condition)}}, {label: "Body", children: []formattedNode{formatNode(node.Body)}}}}
	case *CallStmt:
		return formattedNode{label: "Call statement", children: []formattedNode{formatNode(node.Call)}}
	case *IntegerLiteral:
		return formattedNode{label: "Integer " + node.Token.Literal}
	case *BooleanLiteral:
		return formattedNode{label: "Boolean " + node.Token.Literal}
	case *StringLiteral:
		return formattedNode{label: fmt.Sprintf("String %q", node.Token.Decoded)}
	case *InputExpr:
		return formattedNode{label: "Input"}
	case *CallExpr:
		children := make([]formattedNode, 0, len(node.Arguments))
		for _, argument := range node.Arguments {
			children = append(children, formatNode(argument))
		}
		return formattedNode{label: "Call " + node.Name.Literal, children: children}
	case *Identifier:
		return formattedNode{label: "Identifier " + node.Token.Literal}
	case *UnaryExpr:
		return formattedNode{label: "Unary " + node.Operator.Literal, children: []formattedNode{formatNode(node.Operand)}}
	case *BinaryExpr:
		return formattedNode{
			label:    "Binary " + node.Operator.Literal,
			children: []formattedNode{formatNode(node.Left), formatNode(node.Right)},
		}
	case nil:
		return formattedNode{label: "<nil>"}
	default:
		return formattedNode{label: fmt.Sprintf("%T", node)}
	}
}

func writeChildren(result *strings.Builder, children []formattedNode, prefix string) {
	for index, child := range children {
		last := index == len(children)-1
		connector := "├── "
		continuation := "│   "
		if last {
			connector = "└── "
			continuation = "    "
		}

		result.WriteString(prefix)
		result.WriteString(connector)
		result.WriteString(child.label)
		result.WriteByte('\n')
		writeChildren(result, child.children, prefix+continuation)
	}
}
