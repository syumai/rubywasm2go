package p16

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p6"
)

var _consts = [14]uint64{28524204, 28524200, 28524248, 28524240, 28524264, 28524256, 28550232, 28550224, 28550304, 28550296, 28538700, 28538696, 28522752, 28522744}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds

func InitElemSeg_16_0(m *base.Module) {
	m.T0[1655] = Fn2241
}
