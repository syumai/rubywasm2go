package p10

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p0"
)

var _consts = [15]uint64{53688656, 53688648, 18446744073709551592, 18446744073709551600, 18446744073709551608, 53785696, 53785688, 53795432, 53795424, 53772168, 53782616, 53782608, 53766488, 53771416, 53771408}

const guarded = base.GuardedLinearMemory

type oob = base.MemoryOutOfBounds
