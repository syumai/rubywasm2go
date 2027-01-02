package p16

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p6"
)

var _consts = [14]uint64{53690108, 53690104, 53690152, 53690144, 53690168, 53690160, 53716184, 53716176, 53716256, 53716248, 53704604, 53704600, 53688656, 53688648}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds

func InitElemSeg_16_0(m *base.Module) {
	m.T0[1655] = Fn2241
}
