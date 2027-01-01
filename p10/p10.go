package p10

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p0"
)

var _consts = [15]uint64{28522752, 28522744, 18446744073709551592, 18446744073709551600, 18446744073709551608, 28619744, 28619736, 28629480, 28629472, 28606216, 28616664, 28616656, 28600536, 28605464, 28605456}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
