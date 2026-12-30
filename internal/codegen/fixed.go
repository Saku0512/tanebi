// Package codegen generates textual LLVM IR.
package codegen

// FixedModule returns the minimal LLVM module used in Chapter 4.
func FixedModule() string {
	return `; Target selected by Clang

define i32 @main() {
entry:
    ret i32 42
}
`
}
