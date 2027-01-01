package wasm2go

import (
	base "github.com/syumai/rubywasm2go/base"
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"
	_ "github.com/syumai/rubywasm2go/p163"
	_ "github.com/syumai/rubywasm2go/p164"
	_ "github.com/syumai/rubywasm2go/p165"
	_ "github.com/syumai/rubywasm2go/p166"
	_ "github.com/syumai/rubywasm2go/p167"
	_ "github.com/syumai/rubywasm2go/p168"
	_ "github.com/syumai/rubywasm2go/p169"
	_ "github.com/syumai/rubywasm2go/p170"
	_ "github.com/syumai/rubywasm2go/p171"
	_ "github.com/syumai/rubywasm2go/p172"
	_ "embed"
)

func NewWithWASIReserve(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, reserveBytes int) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	__memcap := reserveBytes
	if __memcap < 28770304 {
		__memcap = 28770304
	}
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = 1073741824
	m.Memory = base.InitLinearMemory(m, uint64(28770304), uint64(__memcap))
	m.MemSize.Store(28770304)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 5392)
	m.G0 = int32(25165824)
	m.G1 = int32(0)
	m.G2 = int32(0)
	InitElemSeg_7_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_132_0(m)
	InitElemSeg_133_0(m)
	InitElemSeg_134_0(m)
	InitElemSeg_135_0(m)
	InitElemSeg_136_0(m)
	InitElemSeg_137_0(m)
	InitElemSeg_138_0(m)
	InitElemSeg_139_0(m)
	InitElemSeg_140_0(m)
	InitElemSeg_141_0(m)
	InitElemSeg_142_0(m)
	InitElemSeg_143_0(m)
	InitElemSeg_144_0(m)
	InitElemSeg_145_0(m)
	InitElemSeg_146_0(m)
	InitElemSeg_147_0(m)
	InitElemSeg_148_0(m)
	InitElemSeg_149_0(m)
	InitElemSeg_150_0(m)
	InitElemSeg_151_0(m)
	InitElemSeg_152_0(m)
	InitElemSeg_153_0(m)
	InitElemSeg_154_0(m)
	InitElemSeg_155_0(m)
	InitElemSeg_156_0(m)
	InitElemSeg_157_0(m)
	InitElemSeg_158_0(m)
	InitElemSeg_159_0(m)
	InitElemSeg_160_0(m)
	InitElemSeg_161_0(m)
	InitElemSeg_162_0(m)
	InitElemSeg_163_0(m)
	InitElemSeg_164_0(m)
	InitElemSeg_165_0(m)
	InitElemSeg_166_0(m)
	InitElemSeg_167_0(m)
	InitElemSeg_168_0(m)
	InitElemSeg_169_0(m)
	InitElemSeg_170_0(m)
	InitElemSeg_171_0(m)
	InitElemSeg_172_0(m)
	InitElemSeg_172_1(m)
	InitElemSeg_172_2(m)
	m.DataEnd = 28487460
	initData_0(m)
	return m
}

// NewWithWASI constructs a *Module with a custom
// wasi_snapshot_preview1 implementation and a default initial
// linear-memory reservation. Use NewWithWASIReserve to pre-size
// the reservation (e.g. to cover an interpreter's whole boot and
// avoid reallocating/copying linear memory on the first grow).
func NewWithWASI(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports) *base.Module {
	return NewWithWASIReserve(wasi_snapshot_preview1, 35962880)
}

// New constructs a *Module using NewWASI(WASIConfig{}) for the
// wasi_snapshot_preview1 import, which gives the guest nothing it
// is not configured with. Use NewWithWASI to plug in another
// configuration (NewWASI(HostWASIConfig()), ...) or implementation.
func New() *base.Module {
	return NewWithWASI(base.NewWASI(base.WASIConfig{}))
}

const InitialMemoryBytes = 28770304

func NewWithMemory(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 5392)
	m.G0 = int32(25165824)
	m.G1 = int32(0)
	m.G2 = int32(0)
	InitElemSeg_7_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_132_0(m)
	InitElemSeg_133_0(m)
	InitElemSeg_134_0(m)
	InitElemSeg_135_0(m)
	InitElemSeg_136_0(m)
	InitElemSeg_137_0(m)
	InitElemSeg_138_0(m)
	InitElemSeg_139_0(m)
	InitElemSeg_140_0(m)
	InitElemSeg_141_0(m)
	InitElemSeg_142_0(m)
	InitElemSeg_143_0(m)
	InitElemSeg_144_0(m)
	InitElemSeg_145_0(m)
	InitElemSeg_146_0(m)
	InitElemSeg_147_0(m)
	InitElemSeg_148_0(m)
	InitElemSeg_149_0(m)
	InitElemSeg_150_0(m)
	InitElemSeg_151_0(m)
	InitElemSeg_152_0(m)
	InitElemSeg_153_0(m)
	InitElemSeg_154_0(m)
	InitElemSeg_155_0(m)
	InitElemSeg_156_0(m)
	InitElemSeg_157_0(m)
	InitElemSeg_158_0(m)
	InitElemSeg_159_0(m)
	InitElemSeg_160_0(m)
	InitElemSeg_161_0(m)
	InitElemSeg_162_0(m)
	InitElemSeg_163_0(m)
	InitElemSeg_164_0(m)
	InitElemSeg_165_0(m)
	InitElemSeg_166_0(m)
	InitElemSeg_167_0(m)
	InitElemSeg_168_0(m)
	InitElemSeg_169_0(m)
	InitElemSeg_170_0(m)
	InitElemSeg_171_0(m)
	InitElemSeg_172_0(m)
	InitElemSeg_172_1(m)
	InitElemSeg_172_2(m)
	m.DataEnd = 28487460
	return m
}
func NewFromSnapshot(wasi_snapshot_preview1 base.Wasi_snapshot_preview1Imports, memory []byte, memSize uint64, globals []uint64) *base.Module {
	m := &base.Module{Wasi_snapshot_preview1: wasi_snapshot_preview1, StepsShared: &base.StepBudget{}}
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	m.MemMu = &sync.Mutex{}
	m.MemSize = &atomic.Uint64{}
	m.Threads = &base.ThreadPool{}
	m.MaxMem = uint64(len(memory))
	m.Memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.Memory = base.AdoptCallerMemory(m, memory, memSize, false)
	m.MemSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.Memory))
	m.T0 = make([]any, 5392)
	m.G0 = int32(25165824)
	m.G1 = int32(0)
	m.G2 = int32(0)
	InitElemSeg_7_0(m)
	InitElemSeg_12_0(m)
	InitElemSeg_18_0(m)
	InitElemSeg_19_0(m)
	InitElemSeg_20_0(m)
	InitElemSeg_23_0(m)
	InitElemSeg_24_0(m)
	InitElemSeg_26_0(m)
	InitElemSeg_27_0(m)
	InitElemSeg_28_0(m)
	InitElemSeg_29_0(m)
	InitElemSeg_30_0(m)
	InitElemSeg_31_0(m)
	InitElemSeg_32_0(m)
	InitElemSeg_34_0(m)
	InitElemSeg_35_0(m)
	InitElemSeg_36_0(m)
	InitElemSeg_38_0(m)
	InitElemSeg_39_0(m)
	InitElemSeg_40_0(m)
	InitElemSeg_41_0(m)
	InitElemSeg_42_0(m)
	InitElemSeg_43_0(m)
	InitElemSeg_44_0(m)
	InitElemSeg_45_0(m)
	InitElemSeg_46_0(m)
	InitElemSeg_47_0(m)
	InitElemSeg_48_0(m)
	InitElemSeg_49_0(m)
	InitElemSeg_50_0(m)
	InitElemSeg_51_0(m)
	InitElemSeg_52_0(m)
	InitElemSeg_53_0(m)
	InitElemSeg_54_0(m)
	InitElemSeg_55_0(m)
	InitElemSeg_56_0(m)
	InitElemSeg_57_0(m)
	InitElemSeg_58_0(m)
	InitElemSeg_59_0(m)
	InitElemSeg_60_0(m)
	InitElemSeg_61_0(m)
	InitElemSeg_62_0(m)
	InitElemSeg_63_0(m)
	InitElemSeg_64_0(m)
	InitElemSeg_65_0(m)
	InitElemSeg_66_0(m)
	InitElemSeg_67_0(m)
	InitElemSeg_68_0(m)
	InitElemSeg_69_0(m)
	InitElemSeg_70_0(m)
	InitElemSeg_71_0(m)
	InitElemSeg_72_0(m)
	InitElemSeg_73_0(m)
	InitElemSeg_74_0(m)
	InitElemSeg_75_0(m)
	InitElemSeg_76_0(m)
	InitElemSeg_77_0(m)
	InitElemSeg_78_0(m)
	InitElemSeg_79_0(m)
	InitElemSeg_80_0(m)
	InitElemSeg_81_0(m)
	InitElemSeg_82_0(m)
	InitElemSeg_83_0(m)
	InitElemSeg_84_0(m)
	InitElemSeg_85_0(m)
	InitElemSeg_86_0(m)
	InitElemSeg_87_0(m)
	InitElemSeg_88_0(m)
	InitElemSeg_89_0(m)
	InitElemSeg_90_0(m)
	InitElemSeg_91_0(m)
	InitElemSeg_92_0(m)
	InitElemSeg_93_0(m)
	InitElemSeg_94_0(m)
	InitElemSeg_95_0(m)
	InitElemSeg_96_0(m)
	InitElemSeg_97_0(m)
	InitElemSeg_98_0(m)
	InitElemSeg_99_0(m)
	InitElemSeg_100_0(m)
	InitElemSeg_101_0(m)
	InitElemSeg_102_0(m)
	InitElemSeg_103_0(m)
	InitElemSeg_104_0(m)
	InitElemSeg_105_0(m)
	InitElemSeg_106_0(m)
	InitElemSeg_107_0(m)
	InitElemSeg_108_0(m)
	InitElemSeg_109_0(m)
	InitElemSeg_110_0(m)
	InitElemSeg_111_0(m)
	InitElemSeg_112_0(m)
	InitElemSeg_113_0(m)
	InitElemSeg_114_0(m)
	InitElemSeg_115_0(m)
	InitElemSeg_116_0(m)
	InitElemSeg_117_0(m)
	InitElemSeg_118_0(m)
	InitElemSeg_119_0(m)
	InitElemSeg_120_0(m)
	InitElemSeg_121_0(m)
	InitElemSeg_122_0(m)
	InitElemSeg_123_0(m)
	InitElemSeg_124_0(m)
	InitElemSeg_125_0(m)
	InitElemSeg_126_0(m)
	InitElemSeg_127_0(m)
	InitElemSeg_128_0(m)
	InitElemSeg_129_0(m)
	InitElemSeg_130_0(m)
	InitElemSeg_131_0(m)
	InitElemSeg_132_0(m)
	InitElemSeg_133_0(m)
	InitElemSeg_134_0(m)
	InitElemSeg_135_0(m)
	InitElemSeg_136_0(m)
	InitElemSeg_137_0(m)
	InitElemSeg_138_0(m)
	InitElemSeg_139_0(m)
	InitElemSeg_140_0(m)
	InitElemSeg_141_0(m)
	InitElemSeg_142_0(m)
	InitElemSeg_143_0(m)
	InitElemSeg_144_0(m)
	InitElemSeg_145_0(m)
	InitElemSeg_146_0(m)
	InitElemSeg_147_0(m)
	InitElemSeg_148_0(m)
	InitElemSeg_149_0(m)
	InitElemSeg_150_0(m)
	InitElemSeg_151_0(m)
	InitElemSeg_152_0(m)
	InitElemSeg_153_0(m)
	InitElemSeg_154_0(m)
	InitElemSeg_155_0(m)
	InitElemSeg_156_0(m)
	InitElemSeg_157_0(m)
	InitElemSeg_158_0(m)
	InitElemSeg_159_0(m)
	InitElemSeg_160_0(m)
	InitElemSeg_161_0(m)
	InitElemSeg_162_0(m)
	InitElemSeg_163_0(m)
	InitElemSeg_164_0(m)
	InitElemSeg_165_0(m)
	InitElemSeg_166_0(m)
	InitElemSeg_167_0(m)
	InitElemSeg_168_0(m)
	InitElemSeg_169_0(m)
	InitElemSeg_170_0(m)
	InitElemSeg_171_0(m)
	InitElemSeg_172_0(m)
	InitElemSeg_172_1(m)
	InitElemSeg_172_2(m)
	m.DataEnd = 28487460
	base.RestoreGlobals(m, globals)
	return m
}
func initData_0(m *base.Module) {
	copy(m.Memory[25165824:], wasm2goData_data_bin[0:434229])
	copy(m.Memory[25601600:], wasm2goData_data_bin[434229:3320089])
}

// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &base.Module{}
	m.Memory = memory
	initData_0(m)
}
func Initialize(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn36(m)
}
func WasmAlloc(m *base.Module, l0 int32) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn37(m, l0)
}
func WasmFree(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn38(m, l0)
}
func WasmifyGetTypeName(m *base.Module, l0 int32, l1 int32) int64 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn46(m, l0, l1)
}
func WasmInit(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn48(m)
}
func WasmShutdown(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn49(m)
}
func AsyncifyStartUnwind(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn12795(m, l0)
}
func AsyncifyStopUnwind(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn12796(m)
}
func AsyncifyStartRewind(m *base.Module, l0 int32) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn12797(m, l0)
}
func AsyncifyStopRewind(m *base.Module) {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	Fn12798(m)
}
func AsyncifyGetState(m *base.Module) int32 {
	defer func(old bool) {
		base.SetPanicOnFault(old)
		if r := recover(); r != nil {
			panic(base.MemoryAccessTrap(m, r))
		}
	}(base.SetPanicOnFault(true))
	return Fn12799(m)
}
func Inv_0_0(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	savedG1 := m.G1
	savedG2 := m.G2
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			m.G1 = savedG1
			m.G2 = savedG2
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn39(m, l0, l1)
	return
}
func Inv_0_1(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	savedG1 := m.G1
	savedG2 := m.G2
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			m.G1 = savedG1
			m.G2 = savedG2
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn43(m, l0, l1)
	return
}
func Inv_0_2(m *base.Module, l0, l1 int32) (packed int64, err error) {
	defer base.SetPanicOnFault(base.SetPanicOnFault(true))
	savedG0 := m.G0
	savedG1 := m.G1
	savedG2 := m.G2
	defer func() {
		r := recover()
		if r != nil {
			r = base.MemoryAccessTrap(m, r)
			m.G0 = savedG0
			m.G1 = savedG1
			m.G2 = savedG2
			if trapErr, trapIsErr := r.(error); trapIsErr {
				err = fmt.Errorf("wasm trap: %w", trapErr)
			} else {
				err = fmt.Errorf("wasm trap: %v", r)
			}
		}
	}()
	packed = Fn45(m, l0, l1)
	return
}

// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func Memory(m *base.Module) []byte {
	return m.Memory
}

// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func GrowMemory(m *base.Module, pages int32) int32 {
	return base.MemoryGrow(m, pages)
}

// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func ReleaseMemory(m *base.Module) {
	base.ReleaseMemory(m)
}

//go:embed data.bin
var wasm2goData_data_bin []byte
