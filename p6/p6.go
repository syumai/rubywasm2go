package p6

import (
	base "github.com/syumai/rubywasm2go/base"
)

var _consts = [2]uint64{53688656, 53688648}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
