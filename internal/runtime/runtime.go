// Package runtime embeds the C support library linked into Tanebi programs.
package runtime

import _ "embed"

// Source is the complete C11 runtime implementation.
//
//go:embed source/runtime.c
var Source string
