package p18

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p8"
)

var _consts = [19]uint64{53690108, 53690104, 53690168, 53690160, 53716184, 53716176, 53716256, 53716248, 53690152, 53690144, 53781704, 53781700, 53781640, 53781632, 53785704, 53785696, 53796100, 53796096, 53785688}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
