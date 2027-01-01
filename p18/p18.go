package p18

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p8"
)

var _consts = [19]uint64{28524204, 28524200, 28524264, 28524256, 28550232, 28550224, 28550304, 28550296, 28524248, 28524240, 28615768, 28615764, 28615704, 28615696, 28619752, 28619744, 28630148, 28630144, 28619736}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
