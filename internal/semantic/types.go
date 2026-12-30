// Package semantic resolves names and checks Tanebi types.
package semantic

// Type is a statically known Tanebi value type.
type Type uint8

const (
	Invalid Type = iota
	Int
	Bool
	Void
)

// String returns the source spelling of a type.
func (value Type) String() string {
	switch value {
	case Int:
		return "int"
	case Bool:
		return "bool"
	case Void:
		return "void"
	default:
		return "invalid"
	}
}
