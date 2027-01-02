package p26

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p16"
)

var _consts = [20]uint64{53690448, 53690444, 53690108, 53690104, 53690168, 53690160, 53716184, 53716176, 53716256, 53716248, 53690152, 53690144, 53774208, 53774200, 53785704, 53785696, 52963792, 52963784, 53688656, 53688648}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds

func InitElemSeg_26_0(m *base.Module) {
	m.T0[3128] = Fn5326
}
