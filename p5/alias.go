package p5

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "unsafe"
)

//go:linkname Fn5800 github.com/syumai/rubywasm2go/p140.Fn5800
func Fn5800(*base.Module, int32, int32, int32) int32

//go:linkname Fn5805 github.com/syumai/rubywasm2go/p132.Fn5805
func Fn5805(*base.Module, int32, int32)

//go:linkname Fn11579 github.com/syumai/rubywasm2go/p169.Fn11579
func Fn11579(*base.Module)

//go:linkname Fn11589 github.com/syumai/rubywasm2go/p143.Fn11589
func Fn11589(*base.Module, int32, int32, int32)

//go:linkname Fn11590 github.com/syumai/rubywasm2go/p148.Fn11590
func Fn11590(*base.Module, int32, int32)

//go:linkname Fn11591 github.com/syumai/rubywasm2go/p115.Fn11591
func Fn11591(*base.Module, int32, int32)

//go:linkname Fn12489 github.com/syumai/rubywasm2go/p25.Fn12489
func Fn12489(*base.Module)

//go:linkname Fn12642 github.com/syumai/rubywasm2go/p132.Fn12642
func Fn12642(*base.Module, int32, int32, int32, int32) int32
