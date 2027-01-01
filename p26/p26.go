package p26

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p16"
)

var _consts = [20]uint64{28524544, 28524540, 28524204, 28524200, 28524264, 28524256, 28550232, 28550224, 28550304, 28550296, 28524248, 28524240, 28608256, 28608248, 28619752, 28619744, 27797888, 27797880, 28522752, 28522744}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds

func InitElemSeg_26_0(m *base.Module) {
	m.T0[3128] = Fn5326
}
