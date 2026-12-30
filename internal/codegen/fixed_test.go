package codegen

import "testing"

func TestFixedModuleDefinesMainReturning42(t *testing.T) {
	want := `; Target selected by Clang

define i32 @main() {
entry:
    ret i32 42
}
`

	if got := FixedModule(); got != want {
		t.Fatalf("FixedModule() mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}
