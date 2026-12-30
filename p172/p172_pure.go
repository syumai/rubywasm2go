package p172

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p162"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12695(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn38(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12698(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn48(m *base.Module) int32 {
	return 0
}
func Fn51(m *base.Module) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, d int32
	var e int64
	f = int32(*(*uint8)(unsafe.Add(b, _consts[0])))
	if f == 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, _consts[0])) = uint8(c)
		m.StepsLeft = a - 1
		d = Fn12357(m, c, 5, 28465056)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[1])) = d
		e = base.I64_extend_i32_s(d)
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn108(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn136(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 4
}
func Fn141(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 2
}
func Fn200(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn251(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int32
	b = 1
	if uint32(l0) <= uint32(b) {
		c = b
	} else {
		c = l0
	}
	m.StepsLeft = a - 1
	d = Fn12695(m, c)
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn252(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn12698(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))))
	return base.B2i32(c == 0)
}
func Fn322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))))
	return base.B2i32(c == 0)
}
func Fn388(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn457(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn461(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn465(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn506(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn624(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if b != 0 {
		a = 5176
	} else {
		a = 8
	}
	return a
}
func Fn656(m *base.Module, l0 int32) int32 {
	return 33
}
func Fn676(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn683(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn744(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn775(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn818(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn819(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn820(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn821(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn822(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn824(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn825(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn826(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn827(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn828(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn830(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))))
	return base.B2i32(c == 0)
}
func Fn874(m *base.Module) {
	return
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	return base.B2i32(c == 0)
}
func Fn996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 0
}
func Fn1096(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return 2
c:
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5587(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto e
}
func Fn1103(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	return 2
}
func Fn1321(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+241)))
	return a & 1
}
func Fn1322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = l1
	return
}
func Fn1323(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+240)))
	return int32(uint32(a)>>12) & 1
}
func Fn1324(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	return a
}
func Fn1325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l1
	return
}
func Fn1326(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	return a
}
func Fn1327(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l1
	return
}
func Fn1329(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+260))
	return a
}
func Fn1330(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	return a
}
func Fn1331(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	return a
}
func Fn1332(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	return a
}
func Fn1333(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	return a
}
func Fn1337(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a != 0)
}
func Fn1339(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return b - c
}
func Fn1340(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return b - c
}
func Fn1341(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	return a
}
func Fn1344(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	return a
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, x, l, y, n, o, p, z int64
	var g, q, r, c, h, f, s, i, t, u, v, j, w, e int32
	if l2 == 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	g = int32(uint32(base.I32_wrap_i64(d))>>3) & 127
	if g != 0 {
		goto c
	}
	h = l1
	f = l2
d:
	if 128 <= uint32(f) {
		goto e
	}
	w = h
	e = f
f:
	if e == 0 {
		goto a
	}
	if e != 0 {
		goto g
	}
h:
	n = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	o = n + base.I64_extend_i32_u(e<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = o
	if uint64(o) < uint64(n) {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	z = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = z + 1
	goto a
i:
	if l2 != 0 {
		goto j
	}
k:
	p = d + base.I64_extend_i32_u(l2<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = p
	if uint64(d) <= uint64(p) {
		goto a
	}
	goto b
c:
	q = l0 + 80
	r = q + g
	c = 128 - g
	if uint32(l2) < uint32(c) {
		goto i
	}
	if c != 0 {
		goto l
	}
m:
	k = d + base.I64_extend_i32_u(c<<3)
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = k
	if uint64(k) < uint64(d) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1458(m, l0, q)
	a = m.M
	b = m.StepsLeft
	h = l1 + c
	f = l2 - c
	goto d
l:
	base.MemoryCopy(m, r, l1, c)
	goto m
n:
	x = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = x + 1
	goto o
e:
	s = l0 + 80
	i = h
	t = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy(m, s, i, int32(128))
	m.StepsLeft = b - 1
	Fn1458(m, l0, s)
	a = m.M
	b = m.StepsLeft
	l = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = l + 1024
	if 18446744073709550592 <= uint64(l) {
		goto q
	}
r:
	u = 128
	v = i + u
	j = t - u
	if 127 < uint32(j) {
		i = v
		t = j
		goto p
	}
	w = v
	e = j
	goto f
q:
	y = *(*int64)(unsafe.Add(a, uint32(l0)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = y + 1
	goto r
g:
	base.MemoryCopy(m, l0+80, w, e)
	goto h
j:
	base.MemoryCopy(m, r, l1, l2)
	goto k
}
func Fn1477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	return base.B2i32(c == 0)
}
func Fn1526(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn1550(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn1555(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn1606(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g int32
	var d int64
	c = l0 + 16
	if c != 0 {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		if 0 < e {
			f = *(*int32)(unsafe.Add(b, uint32(l0+24)))
			m.StepsLeft = a - 1
			Fn12697(m, f)
			b = m.M
			a = m.StepsLeft
			g = *(*int32)(unsafe.Add(b, uint32(l0+28)))
			m.StepsLeft = a - 1
			Fn12697(m, g)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		d = 0
		*(*int64)(unsafe.Add(b, uint32(c)+8)) = d
		*(*int64)(unsafe.Add(b, uint32(c))) = d
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn1607(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = l0 + 16
	if a == 0 {
		b = 0
	} else {
		c = *(*int32)(unsafe.Add(d, uint32(a)))
		b = c<<3 + 16
	}
	return b - 16
}
func Fn1624(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1629(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b != 0 {
		a = 3
	} else {
		a = 0
	}
	return a
}
func Fn1654(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1665(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1674(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1683(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn1692(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 4
}
func Fn1745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))))
	return base.B2i32(c == 0)
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, R, bC, q, r, S, T, U, s, V, W, X, Y, Z, t int32
	var d, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af, bJ, ag, bK int32
	var ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, an, bR, ao, bS int32
	var u, ap, aq, ar, l, n, as, v, g, at, au, av, aw, c, ax, ay int32
	var az, bT, aA, bU, aB, bV, aC, bW, aD, bX, aE, bY, aF, bZ, aG, b0 int32
	var aH, b1, aI, b2, aJ, b3, aK, b4, aL, b5, aM, b6, aN, b7, aO, aP int32
	var b8, o, w, aQ, aR, p, x, j, y, z, aS, aT, aU, A, aV, aW int32
	var aX, B, aY, aZ, b9, C, a0, a1, a2, a3, D, E, a4, h, a5, a6 int32
	var ca, a7, cb, a8, cc, a9, cd, F, ba, bb, bc, k, G, bd, ce, be int32
	var bf, H, bg, bh, bi, I, bj, bk, cf, J, bl, bm, bn, bo, K, L int32
	var bp, i, bq, br, cg, bs, ch, bt, ci, bu, cj, N, bv, bw, bx, O int32
	var P, by, ck, cl, bz, bA, bB, Q int32
	e = l0 & 65535
	f = int32(uint32(l0) >> 16)
	R = 1
	if l2 == R {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	bB = R
h:
	Q = bB
b:
	m.StepsLeft = b
	return Q
f:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = e + bC
	if 65520 < uint32(q) {
		goto i
	}
	r = q
j:
	S = r + f
	T = S << 16
	if 65520 < uint32(S) {
		goto k
	}
	U = T
l:
	Q = U | r
	goto b
i:
	r = q - 65521
	goto j
k:
	U = T + 983040
	goto l
g:
	if 16 <= uint32(l2) {
		goto m
	}
	if l2 == 0 {
		k = e
		G = f
		goto c
	}
	aT = l2 & 3
	if aT == 0 {
		goto n
	}
	aU = l2
	A = l1
	aV = e
	aW = f
	aX = aT
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	aY = A + B
	aZ = aU - B
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = aV + b9
	a0 = C + aW
	a1 = aX - B
	if a1 != 0 {
		aU = aZ
		A = aY
		aV = C
		aW = a0
		aX = a1
		goto o
	}
	a2 = aZ
	a3 = aY
	D = C
	E = a0
p:
	if uint32(l2) < 4 {
		k = D
		G = E
		goto c
	}
	a4 = a2
	h = a3
	a5 = D
	a6 = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a7 = a5 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	a8 = a7 + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	a9 = a8 + cc
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	F = a9 + cd
	ba = F + (a9 + (a8 + (a6 + a7)))
	bb = 4
	bc = a4 - bb
	if bc != 0 {
		a4 = bc
		h = h + bb
		a5 = F
		a6 = ba
		goto q
	}
	k = F
	G = ba
c:
	bd = 65521
	ce = base.I32_rem_u_s(G, bd)
	if 65520 < uint32(k) {
		goto r
	}
	be = k
s:
	Q = ce<<16 | be
	goto b
d:
	bB = bA<<16 | bz
	goto h
a:
	by = 65521
	ck = base.I32_rem_u_s(P, by)
	cl = base.I32_rem_u_s(O, by)
	bz = cl
	bA = ck
	goto d
e:
	if uint32(j) < 4 {
		O = K
		P = L
		goto a
	}
	bp = bn
	i = bo
	bq = K
	br = L
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bs = bq + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	bt = bs + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bu = bt + ci
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	N = bu + cj
	bv = N + (bu + (bt + (br + bs)))
	bw = 4
	bx = bp - bw
	if bx != 0 {
		bp = bx
		i = i + bw
		bq = N
		br = bv
		goto t
	}
	O = N
	P = bv
	goto a
u:
	bf = j
	H = x
	bg = y
	bh = z
	bi = aS
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	bj = H + I
	bk = bf - I
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = bg + cf
	bl = J + bh
	bm = bi - I
	if bm != 0 {
		bf = bk
		H = bj
		bg = J
		bh = bl
		bi = bm
		goto v
	}
	bn = bk
	bo = bj
	K = J
	L = bl
	goto e
m:
	if 5552 <= uint32(l2) {
		goto w
	}
	at = l1
	au = l2
	av = e
	aw = f
x:
	c = at
	ax = au
	ay = av
	az = aw
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aA = ay + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aB = aA + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aC = aB + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aD = aC + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aE = aD + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aF = aE + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aG = aF + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aH = aG + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aI = aH + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aJ = aI + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aK = aJ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aL = aK + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aM = aL + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aN = aM + b6
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aO = aN + b7
	aP = 15
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aP))))
	o = aO + b8
	w = aA + az + aB + aC + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + aO + o
	aQ = 16
	aR = c + aQ
	p = ax - aQ
	if uint32(aP) < uint32(p) {
		c = aR
		ax = p
		ay = o
		az = w
		goto y
	}
	if p == 0 {
		O = o
		P = w
		goto a
	}
	x = aR
	j = p
	y = o
	z = w
z:
	aS = j & 3
	if aS != 0 {
		goto u
	}
	bn = j
	bo = x
	K = y
	L = z
	goto e
w:
	s = l1
	V = l2
	W = e
	X = f
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = W
	Z = X
	t = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = s + t
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aa = Y + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	an = am + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	ao = an + bR
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	u = ao + bS
	ap = aa + Z + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + an + ao + u
	aq = t + 16
	if aq != 5552 {
		Y = u
		Z = ap
		t = aq
		goto B
	}
	ar = 65521
	l = base.I32_rem_u_s(ap, ar)
	n = base.I32_rem_u_s(u, ar)
	as = 5552
	v = s + as
	g = V - as
	if 5551 < uint32(g) {
		s = v
		V = g
		W = n
		X = l
		goto A
	}
	if g == 0 {
		bz = n
		bA = l
		goto d
	}
	if uint32(g) < 16 {
		x = v
		j = g
		y = n
		z = l
		goto z
	}
	at = v
	au = g
	av = n
	aw = l
	goto x
n:
	a2 = l2
	a3 = l1
	D = e
	E = f
	goto p
r:
	be = k - bd
	goto s
}
func Fn1750(m *base.Module) int32 {
	return 27694960
}
func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.StepsLeft
	a := m.M
	var h, z, a6, a7, H, X, Y, Z, a8, I, a9, J, aa, ab, ba, bb int32
	var K, ac, ad, ae, bc, bd, af, s, p, t, L, ag, ah, q, ai, aj int32
	var ak, al, am, be, A, u, e, bf, v, bg, w, bh, x, y, bi, an int32
	var bj, B, bk, bl, bm, bn, ao, bo, C, bp, bq, br, bs, ap, bt, D int32
	var bu, bv, bw, bx, aq, by, E, bz, bA, bB, bC, ar, as, at, au, r int32
	var av, aw, ax, ay, bD, bE, bF, bG, bH, az, b, c, d, bI, aA, bJ int32
	var aB, bK, aC, bL, aD, bM, aE, bN, aF, bO, aG, bP, aH, bQ, aI, bR int32
	var aJ, bS, aK, bT, aL, bU, aM, bV, aN, bW, aO, bX, aP, bY, aQ, bZ int32
	var aR, b0, aS, b1, N, O, F, P, f, aT, b2, k, i, b3, g, aU int32
	var b4, b5, aV, b6, b7, aW, b8, b9, aX, ca, cb, aY, cc, cd, aZ, ce int32
	var cf, a0, a1, cg, ch, a2, a3, Q, G, l, n, ci, cj, R, ck, a4 int32
	var cl, S, cm, cn, T, co, cp, U, cq, cr, V, cs, ct, W, cu, cv int32
	var o, a5 int32
	h = 0
	if l1 == h {
		goto f
	}
	z = l0 ^ -1
	if 23 <= uint32(l2) {
		goto g
	}
	N = z
	O = l1
	F = l2
h:
	if 8 <= uint32(F) {
		goto i
	}
	G = N
	l = O
	n = F
j:
	if n == 0 {
		o = G
		goto a
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	cj = *(*int32)(unsafe.Add(a, uint32((ci^G)&255<<2)+uint32(_consts[11])))
	R = cj ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	cl = *(*int32)(unsafe.Add(a, uint32((ck^R)&255<<(uint(a4)%32))+uint32(_consts[11])))
	S = cl ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^S)&255<<2)+uint32(_consts[11])))
	T = cn ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^T)&255<<2)+uint32(_consts[11])))
	U = cp ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^U)&255<<2)+uint32(_consts[11])))
	V = cr ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^V)&255<<2)+uint32(_consts[11])))
	W = ct ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^W)&255<<2)+uint32(_consts[11])))
	o = cv ^ int32(uint32(W)>>8)
a:
	a5 = o ^ -1
k:
	m.StepsLeft = j
	return a5
f:
	a5 = 0
	goto k
g:
	if l1&3 == 0 {
		s = z
		p = l1
		t = l2
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	a7 = *(*int32)(unsafe.Add(a, uint32((a6^z)&255<<2)+uint32(_consts[11])))
	H = a7 ^ int32(uint32(z)>>8)
	X = 1
	Y = l1 + X
	Z = l2 - X
	if Z == 0 {
		goto c
	}
	if Y&3 == 0 {
		goto c
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	I = 2
	a9 = *(*int32)(unsafe.Add(a, uint32((a8^H)&255<<(uint(I)%32))+uint32(_consts[11])))
	J = a9 ^ int32(uint32(H)>>8)
	aa = l1 + I
	ab = l2 - I
	if ab == 0 {
		goto d
	}
	if aa&3 == 0 {
		goto d
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	bb = *(*int32)(unsafe.Add(a, uint32((ba^J)&255<<2)+uint32(_consts[11])))
	K = bb ^ int32(uint32(J)>>8)
	ac = 3
	ad = l1 + ac
	ae = l2 - ac
	if ae == 0 {
		goto e
	}
	if ad&3 == 0 {
		goto e
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	bd = *(*int32)(unsafe.Add(a, uint32((bc^K)&255<<2)+uint32(_consts[11])))
	af = 4
	s = bd ^ int32(uint32(K)>>8)
	p = l1 + af
	t = l2 - af
b:
	L = base.I32_div_u_s(t, int32(20))
	ag = L - 1
	if ag == 0 {
		goto l
	}
	ah = s
	q = p
	ai = h
	aj = h
	ak = h
	al = h
	am = ag
m:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	A = be ^ ah
	u = 22
	e = 1020
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[12])))
	v = 14
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[13])))
	w = 6
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[14])))
	x = 255
	y = 2
	bi = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[15])))
	an = bf ^ (bg ^ (bh ^ bi))
	bj = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bj ^ al
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[12])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[13])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[14])))
	bn = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[15])))
	ao = bk ^ (bl ^ (bm ^ bn))
	bo = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bo ^ ak
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[12])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[13])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[14])))
	bs = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[15])))
	ap = bp ^ (bq ^ (br ^ bs))
	bt = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bt ^ ai
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[12])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[13])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[14])))
	bx = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[15])))
	aq = bu ^ (bv ^ (bw ^ bx))
	by = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = by ^ aj
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[12])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[13])))
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[14])))
	bC = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[15])))
	ar = bz ^ (bA ^ (bB ^ bC))
	as = am - 1
	if as != 0 {
		ah = an
		q = q + 20
		ai = aq
		aj = ar
		ak = ap
		al = ao
		am = as
		goto m
	}
	at = 20
	au = an
	r = p + L*at - at
	av = aq
	aw = ar
	ax = ap
	ay = ao
n:
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	az = bH ^ au
	b = 8
	c = 255
	d = 2
	bI = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[11])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[11])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[11])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[11])))
	aD = bG ^ (bL ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bM = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[11])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[11])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[11])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[11])))
	aH = bF ^ (bP ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[11])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[11])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[11])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[11])))
	aL = bE ^ (bT ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[11])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[11])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[11])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[11])))
	aP = bD ^ (bX ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[11])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[11])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[11])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[11])))
	N = int32(uint32(aS)>>(uint(b)%32)) ^ b1
	O = r + 20
	F = t + L*-20
	goto h
c:
	s = H
	p = Y
	t = Z
	goto b
d:
	s = J
	p = aa
	t = ab
	goto b
e:
	s = K
	p = ad
	t = ae
	goto b
l:
	au = s
	r = p
	av = h
	aw = h
	ax = h
	ay = h
	goto n
i:
	P = N
	f = O
	aT = F
o:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	k = 255
	i = 2
	b3 = *(*int32)(unsafe.Add(a, uint32((b2^P)&k<<(uint(i)%32))+uint32(_consts[11])))
	g = 8
	aU = b3 ^ int32(uint32(P)>>(uint(g)%32))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b5 = *(*int32)(unsafe.Add(a, uint32((b4^aU)&k<<(uint(i)%32))+uint32(_consts[11])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^aV)&k<<(uint(i)%32))+uint32(_consts[11])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&k<<(uint(i)%32))+uint32(_consts[11])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&k<<(uint(i)%32))+uint32(_consts[11])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&k<<(uint(i)%32))+uint32(_consts[11])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&k<<(uint(i)%32))+uint32(_consts[11])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	a1 = 7
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^a0)&k<<(uint(i)%32))+uint32(_consts[11])))
	a2 = int32(uint32(a0)>>(uint(g)%32)) ^ ch
	a3 = f + g
	Q = aT - g
	if uint32(a1) < uint32(Q) {
		P = a2
		f = a3
		aT = Q
		goto o
	}
	G = a2
	l = a3
	n = Q
	goto j
}
func Fn1793(m *base.Module) int32 {
	return 25340039
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12695(m, l1*l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1796(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12698(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1892(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn1934(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
}
func Fn1938(m *base.Module, l0 int32) int32 {
	return 152
}
func Fn1994(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn1997(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn1999(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var e, f, a, g, h, k, l, n, d, i, j int32
	e = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if f == e {
		j = 0
	} else {
		a = f
		g = e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = g + 24
			k = *(*int32)(unsafe.Add(c, uint32(a)+16))
			if k != 0 {
				l = *(*int32)(unsafe.Add(c, uint32(a)+4))
				n = *(*int32)(unsafe.Add(c, uint32(a)))
				d = h + l - n
			} else {
				d = h
			}
			i = *(*int32)(unsafe.Add(c, uint32(a)+12))
			if i != 0 {
				a = i
				g = d
				continue
			}
			break
			break
		}
		j = d
	}
	m.StepsLeft = b
	return j + 80
}
func Fn2000(m *base.Module, l0 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 8589934594
	return
}
func Fn2015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l1))) = 8589934594
	return
}
func Fn2022(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var e, f, a, g, h, k, l, n, d, i, j int32
	e = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if f == e {
		j = 0
	} else {
		a = f
		g = e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			h = g + 24
			k = *(*int32)(unsafe.Add(c, uint32(a)+16))
			if k != 0 {
				l = *(*int32)(unsafe.Add(c, uint32(a)+4))
				n = *(*int32)(unsafe.Add(c, uint32(a)))
				d = h + l - n
			} else {
				d = h
			}
			i = *(*int32)(unsafe.Add(c, uint32(a)+12))
			if i != 0 {
				a = i
				g = d
				continue
			}
			break
			break
		}
		j = d
	}
	m.StepsLeft = b
	return j + 104
}
func Fn2119(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn2150(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn2198(m *base.Module, l0 int32) int32 {
	return 64
}
func Fn2206(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2208(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2240(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[16]))
	return a
}
func Fn2368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	return b
}
func Fn2385(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	return a
}
func Fn2386(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2421(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn2524(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var aF, b, f, z, aG, e, aQ, I, aH, aR, aS, R, aI, J, aT, aU int32
	var g, A, S, T, U, V, W, B, C, aV, D, E, aW, aX, n, X int32
	var Y, Z, aa, ab, ac, o, p, aY, q, r, aZ, a0, L, ad, ae, af int32
	var N, O, a1, P, Q, a2, a3, h, ag, ah, ai, aj, ak, al, am, an int32
	var i, j, a4, k, l, a5, a6, ao, ap, aq, ar, as, a7, at, au, a8 int32
	var a9, s, av, aw, ax, ay, az, aA, t, u, ba, v, w, bb, bc, d int32
	var aJ, aB, aC, aK, aD, aL, bd, aE, aM, aN, be, x, y, F, G, H int32
	var bf, K int32
	var aO, bg, aP int64
	aF = 0
	b = l0
	f = aF
	z = aF
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch e {
	case 0:
		goto o
	default:
	case 9, 10, 12, 13, 32:
		goto v
	case 34, 39, 96:
		goto w
	case 40:
		goto x
	case 41:
		goto y
	case 45:
		goto z
	case 47:
		goto A
	case 59:
		F = b
		G = aG
		H = f
		goto i
	case 91:
		goto B
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))))
	if aS&70 == 0 {
		x = b
		y = f
		goto d
	}
	R = aG
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = 1
	J = R + aI
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b+R+aI))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[17]))))
	if aU&70 != 0 {
		R = J
		goto C
	}
	g = 2
	switch e - 67 {
	case 0, 32:
		goto D
	default:
		d = g
	case 2, 34:
		goto E
	case 17, 49:
		goto F
	}
a:
	F = b + J - 1
	G = d
	H = f
i:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z<<3|G)+uint32(_consts[18]))))
	b = F + 1
	f = H
	z = bf
	goto u
p:
	m.StepsLeft = c
	return base.B2i32(aP == 0)
l:
	if z != 1 {
		goto G
	}
	aO = 0
H:
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[19]))))
	aP = base.I64_extend_i32_u(K)<<16 | aO | bg<<8 | base.I64_extend_i32_u(base.B2i32(K != 0)|base.B2i32(1 < uint32(z)))
	goto p
I:
	K = 45
	goto l
d:
	F = x
	G = 2
	H = y
	goto i
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if bd != 45 {
		x = b
		y = f
		goto d
	}
	aE = b
	aM = 45
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	switch aM & 255 {
	case 0:
		goto I
	default:
	case 10:
		goto K
	}
	aN = aE + 1
	be = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	aE = aN
	aM = be
	goto J
B:
	aK = b
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aD = aK + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if aL != 0 {
		goto M
	}
	K = 93
	goto l
o:
	if (e|z)&255 != 0 {
		K = e
		goto l
	}
	aP = 16
	goto p
w:
	aJ = b
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aB = aJ + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if aC != 0 {
		goto O
	}
P:
	if aC != 0 {
		x = aB
		y = f
		goto d
	}
	goto o
y:
	x = b
	y = f - 1
	goto d
x:
	x = b
	y = f + 1
	goto d
A:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aQ != 42 {
		x = b
		y = f
		goto d
	}
	I = b + 3
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(I-1))))
	if aH != 42 {
		goto R
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aR != 47 {
		goto q
	}
	F = I
	G = 1
	H = f
	goto i
v:
	F = b
	G = 1
	H = f
	goto i
q:
	I = I + 1
	goto Q
S:
	K = 47
	goto l
R:
	if aH == 0 {
		goto S
	}
	goto q
T:
	d = 7
	goto a
r:
	d = 5
	goto a
U:
	d = 6
	goto a
E:
	switch J - 3 {
	case 0:
		goto V
	default:
		d = g
		goto a
	case 4:
		goto W
	}
F:
	switch J - 4 {
	case 0:
		goto X
	default:
		d = g
		goto a
	case 3:
		goto Y
	case 5:
		goto Z
	}
D:
	if J != 6 {
		d = g
		goto a
	}
	if e&223 != 67 {
		goto aa
	}
	A = 0
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if S == A {
		goto ab
	}
	if S&223 != 82 {
		goto ac
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if T == 0 {
		goto ad
	}
	if T&223 != 69 {
		goto ae
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if U == 0 {
		goto af
	}
	if U&223 != 65 {
		goto ag
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V == 0 {
		goto ah
	}
	if V&223 != 84 {
		goto ai
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if W == 0 {
		goto aj
	}
	if W&223 == 69 {
		goto ak
	}
	B = W + 27706640
	C = 25260792
j:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = C
	E = aV
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[20]))))
	if E != aX {
		d = g
		goto a
	}
	d = 4
	goto a
aa:
	B = e + 27706640
	C = 25260787
	goto j
ab:
	D = 25260788
	E = A
	goto k
ac:
	B = S + 27706640
	C = 25260788
	goto j
ad:
	D = 25260789
	E = A
	goto k
ae:
	B = T + 27706640
	C = 25260789
	goto j
af:
	D = 25260790
	E = A
	goto k
ag:
	B = U + 27706640
	C = 25260790
	goto j
ah:
	D = 25260791
	E = A
	goto k
ai:
	B = V + 27706640
	C = 25260791
	goto j
aj:
	D = 25260792
	E = A
	goto k
ak:
	d = 4
	goto a
Z:
	if e&223 != 84 {
		goto al
	}
	h = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ag == h {
		goto am
	}
	if ag&223 != 69 {
		goto an
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ah == 0 {
		goto ao
	}
	if ah&223 != 77 {
		goto ap
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ai == 0 {
		goto aq
	}
	if ai&223 != 80 {
		goto ar
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aj == 0 {
		goto as
	}
	if aj&223 != 79 {
		goto at
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ak == 0 {
		goto au
	}
	if ak&223 != 82 {
		goto av
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if al == 0 {
		goto aw
	}
	if al&223 != 65 {
		goto ax
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if am == 0 {
		goto ay
	}
	if am&223 != 82 {
		goto az
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if an == 0 {
		goto aA
	}
	if an&223 == 89 {
		goto r
	}
	i = an + 27706640
	j = 25167913
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = j
	l = a4
c:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[20]))))
	if l != a6 {
		d = g
		goto a
	}
	d = 5
	goto a
X:
	if e&223 != 84 {
		goto aB
	}
	L = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ad == L {
		goto aC
	}
	if ad&223 != 69 {
		goto aD
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if ae == 0 {
		goto aE
	}
	if ae&223 != 77 {
		goto aF
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if af == 0 {
		goto aG
	}
	if af&223 == 80 {
		goto r
	}
	N = af + 27706640
	O = 25222640
m:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = O
	Q = a1
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[20]))))
	if Q != a3 {
		d = g
		goto a
	}
	d = 5
	goto a
Y:
	if e&223 != 84 {
		goto aH
	}
	n = 0
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if X == n {
		goto aI
	}
	if X&223 != 82 {
		goto aJ
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y == 0 {
		goto aK
	}
	if Y&223 != 73 {
		goto aL
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if Z == 0 {
		goto aM
	}
	if Z&223 != 71 {
		goto aN
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aa == 0 {
		goto aO
	}
	if aa&223 != 71 {
		goto aP
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if ab == 0 {
		goto aQ
	}
	if ab&223 != 69 {
		goto aR
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if ac == 0 {
		goto aS
	}
	if ac&223 == 82 {
		goto U
	}
	o = ac + 27706640
	p = 25218020
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = p
	r = aY
f:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[20]))))
	if r != a0 {
		d = g
		goto a
	}
	d = 6
	goto a
aH:
	o = e + 27706640
	p = 25218014
	goto e
aI:
	q = 25218015
	r = n
	goto f
aJ:
	o = X + 27706640
	p = 25218015
	goto e
aK:
	q = 25218016
	r = n
	goto f
aL:
	o = Y + 27706640
	p = 25218016
	goto e
aM:
	q = 25218017
	r = n
	goto f
aN:
	o = Z + 27706640
	p = 25218017
	goto e
aO:
	q = 25218018
	r = n
	goto f
aP:
	o = aa + 27706640
	p = 25218018
	goto e
aQ:
	q = 25218019
	r = n
	goto f
aR:
	o = ab + 27706640
	p = 25218019
	goto e
aS:
	q = 25218020
	r = n
	goto f
aB:
	N = e + 27706640
	O = 25222637
	goto m
aC:
	P = 25222638
	Q = L
	goto n
aD:
	N = ad + 27706640
	O = 25222638
	goto m
aE:
	P = 25222639
	Q = L
	goto n
aF:
	N = ae + 27706640
	O = 25222639
	goto m
aG:
	P = 25222640
	Q = L
	goto n
al:
	i = e + 27706640
	j = 25167905
	goto b
am:
	k = 25167906
	l = h
	goto c
an:
	i = ag + 27706640
	j = 25167906
	goto b
ao:
	k = 25167907
	l = h
	goto c
ap:
	i = ah + 27706640
	j = 25167907
	goto b
aq:
	k = 25167908
	l = h
	goto c
ar:
	i = ai + 27706640
	j = 25167908
	goto b
as:
	k = 25167909
	l = h
	goto c
at:
	i = aj + 27706640
	j = 25167909
	goto b
au:
	k = 25167910
	l = h
	goto c
av:
	i = ak + 27706640
	j = 25167910
	goto b
aw:
	k = 25167911
	l = h
	goto c
ax:
	i = al + 27706640
	j = 25167911
	goto b
ay:
	k = 25167912
	l = h
	goto c
az:
	i = am + 27706640
	j = 25167912
	goto b
aA:
	k = 25167913
	l = h
	goto c
W:
	if e&223 != 69 {
		goto aT
	}
	s = 0
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if av == s {
		goto aU
	}
	if av&223 != 88 {
		goto aV
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aw == 0 {
		goto aW
	}
	if aw&223 != 80 {
		goto aX
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if ax == 0 {
		goto aY
	}
	if ax&223 != 76 {
		goto aZ
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ay == 0 {
		goto a0
	}
	if ay&223 != 65 {
		goto a1
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if az == 0 {
		goto a2
	}
	if az&223 != 73 {
		goto a3
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	if aA == 0 {
		goto a4
	}
	if aA&223 == 78 {
		goto a5
	}
	t = aA + 27706640
	u = 25234592
g:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = u
	w = ba
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[20]))))
	if w != bc {
		d = g
		goto a
	}
a5:
	d = 3
	goto a
V:
	if e&223 != 69 {
		goto a6
	}
	ao = 0
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if ap == ao {
		goto a7
	}
	if ap&223 != 78 {
		goto a8
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if aq == 0 {
		goto a9
	}
	if aq&223 == 68 {
		goto T
	}
	ar = aq + 27706640
	as = 25283116
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = as
	au = a7
t:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[20]))))
	if au != a9 {
		d = g
		goto a
	}
	d = 7
	goto a
a6:
	ar = e + 27706640
	as = 25283114
	goto s
a7:
	at = 25283115
	au = ao
	goto t
a8:
	ar = ap + 27706640
	as = 25283115
	goto s
a9:
	at = 25283116
	au = ao
	goto t
aT:
	t = e + 27706640
	u = 25234586
	goto g
aU:
	v = 25234587
	w = s
	goto h
aV:
	t = av + 27706640
	u = 25234587
	goto g
aW:
	v = 25234588
	w = s
	goto h
aX:
	t = aw + 27706640
	u = 25234588
	goto g
aY:
	v = 25234589
	w = s
	goto h
aZ:
	t = ax + 27706640
	u = 25234589
	goto g
a0:
	v = 25234590
	w = s
	goto h
a1:
	t = ay + 27706640
	u = 25234590
	goto g
a2:
	v = 25234591
	w = s
	goto h
a3:
	t = az + 27706640
	u = 25234591
	goto g
a4:
	v = 25234592
	w = s
	goto h
O:
	if e != aC {
		aJ = aB
		goto N
	}
	goto P
M:
	if aL != 93 {
		aK = aD
		goto L
	}
	x = aD
	y = f
	goto d
K:
	F = aE
	G = 1
	H = f
	goto i
G:
	aO = base.I64_extend_i32_u(f) << 32
	goto H
}
func Fn2525(m *base.Module) int32 {
	return 27706392
}
func Fn2526(m *base.Module) int32 {
	return 3055000
}
func Fn2527(m *base.Module) int32 {
	return 0
}
func Fn2533(m *base.Module, l0 int32) int64 {
	b := m.M
	var a int64
	a = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2534(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	return a
}
func Fn2535(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	return a
}
func Fn2543(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 1
	return
}
func Fn2570(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+81)))
	return a
}
func Fn2588(m *base.Module, l0 int32, l1 int32) int32 {
	return 27709668
}
func Fn2609(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2610(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = a
	return a
}
func Fn2616(m *base.Module, l0 int32, l1 int32) int32 {
	return 27709744
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	return 27709820
}
func Fn2622(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2627(m *base.Module, l0 int32) int32 {
	return 5633
}
func Fn2629(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2661(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = a
	return a
}
func Fn2884(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn2894(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return base.B2i32(a == 0)
}
func Fn2896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2913(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return base.B2i32(uint32(c) <= uint32(b))
}
func Fn2916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn3013(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(a)
	return 2
}
func Fn3108(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - 1
	return
}
func Fn3308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	return base.B2i32(l1 != a)
}
func Fn3335(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn3573(m *base.Module, l0 int32) {
	return
}
func Fn3623(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12698(m, l0-8)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3625(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	return a
}
func Fn3626(m *base.Module, l0 int32) int32 {
	return (l0 + 7) & -8
}
func Fn3627(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3628(m *base.Module, l0 int32) {
	return
}
func Fn3630(m *base.Module, l0 int32) {
	base.MemoryFill(m, int32(28480768), int32(0), int32(100))
	return
}
func Fn3636(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	return a
}
func Fn3689(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	return a & 1
}
func Fn3724(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3800(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3849(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn3850(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	return d
}
func Fn3859(m *base.Module, l0 int32) int64 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3923(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return a
}
func Fn3925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn3956(m *base.Module, l0 int32) int32 {
	return 128
}
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l2 | 1 + 2
}
func Fn4061(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4133(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4176(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn4286(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn4300(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 6
	return
}
func Fn4302(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[21])) = b
	return
}
func Fn4303(m *base.Module) {
	b := m.M
	var a int32
	a = 1
	*(*uint8)(unsafe.Add(b, _consts[22])) = uint8(a)
	return
}
func Fn4305(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[23]))
	return a
}
func Fn4314(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn4316(m *base.Module, l0 int32) {
	return
}
func Fn4327(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[24]))
	return a
}
func Fn4328(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[25]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4329(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[23]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4333(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[26])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn4362(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+91))))
	return a
}
func Fn4476(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4477(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn4524(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn4535(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4541(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn4563(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+71))))
	return a & 1
}
func Fn4584(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[27]))
	return a
}
func Fn4586(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+72)))
	return a & 1
}
func Fn4615(m *base.Module) int32 {
	return 0
}
func Fn4616(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[28]))
	return a
}
func Fn4617(m *base.Module) int32 {
	return 1
}
func Fn4618(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[29]))
	return a
}
func Fn4619(m *base.Module) int32 {
	return 2
}
func Fn4622(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[30]))
	return a
}
func Fn4643(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 10
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn4814(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4816(m *base.Module) {
	return
}
func Fn4863(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, c, e, g, h int32
	f = m.G0
	d = 16
	c = f - d
	m.G0 = c
	m.StepsLeft = a - 1
	e = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	g = *(*int32)(unsafe.Add(b, uint32(e+28)))
	h = *(*int32)(unsafe.Add(b, uint32(g+244)))
	m.G0 = c + d
	m.StepsLeft = a
	return h
}
func Fn4865(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, c, d, e, h, i, f int32
	g = m.G0
	c = g - 16
	m.G0 = c
	m.StepsLeft = a - 1
	d = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d
	e = *(*int32)(unsafe.Add(b, uint32(d+28)))
	h = *(*int32)(unsafe.Add(b, uint32(e+248)))
	if h == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(e+244)))
		f = i
	} else {
		f = 2
	}
	m.G0 = c + 16
	m.StepsLeft = a
	return f
}
func Fn4919(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn5003(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5016(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn5029(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5033(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn5035(m *base.Module, l0 int32) int32 {
	return 8
}
func Fn5037(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn5068(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[31])) = l0
	return
}
func Fn5072(m *base.Module) {
	a := m.M
	switch int32(-3) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[16])) = 28
	default:
		*(*int32)(unsafe.Add(a, _consts[32])) = 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5113(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5142(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5195(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[33]))
	return base.B2i32(l0 == a)
}
func Fn5277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, h, c, i, u, v, n, o, e, j, w, x, p, y, z, k int32
	var f, A, q, d, r, g, B, s, l int32
	t = m.G0
	h = t - 16
	m.G0 = h
	m.StepsLeft = b - 1
	c = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	i = 2
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = u + v<<(uint(i)%32)
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if uint32(o) < uint32(n) {
		goto e
	}
f:
	d = 0
a:
	if d != 0 {
		goto g
	}
	r = c + 76
h:
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g == 0 {
		l = i
		goto c
	}
	if g&3 != 0 {
		l = i
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if B&31 != 1 {
		goto i
	}
	s = g
j:
	l = s
c:
	m.G0 = h + 16
	m.StepsLeft = b
	return l
e:
	e = o
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+16)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w&128 != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+8)))
	p = 4
	y = *(*int32)(unsafe.Add(a, uint32(x+p)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+84))))
	switch z&31 - p {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	q = e + 28
	if uint32(q) < uint32(n) {
		e = q
		goto k
	}
	goto f
m:
	k = j - 12
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A&31 == 26 {
		goto b
	}
	d = k
	goto a
l:
	d = j - 12
	goto a
d:
	if f&1 == 0 {
		d = k
		goto a
	}
	goto b
g:
	r = d
	goto h
i:
	s = 2
	goto j
}
func Fn5305(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[16]))
	return a
}
func Fn5306(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = l0
	return
}
func Fn5307(m *base.Module) int32 {
	return 28745332
}
func Fn5313(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn5406(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l0
}
func Fn5424(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(a == 47)
}
func Fn5517(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5518(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5525(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5526(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 52
	return -1
}
func Fn5598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+1404))) = l1
	return
}
func Fn5632(m *base.Module, l0 int32) int32 {
	b := m.M
	var h, c, d, i, e, f, j, g, a int32
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = h & 31
d:
	switch d {
	case 0:
		g = 25320071
		goto c
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	case 4:
		goto h
	case 5:
		goto i
	case 6:
		goto j
	case 7:
		goto k
	case 8:
		goto l
	case 9:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 12:
		goto p
	case 13:
		goto q
	case 14:
		goto r
	case 15:
		goto s
	default:
	case 17:
		goto t
	case 18:
		goto u
	case 19:
		goto v
	case 20:
		goto w
	case 21:
		goto x
	case 22:
		goto y
	case 26:
		goto z
	case 28:
		goto A
	case 29:
		goto B
	case 30:
		goto C
	}
	a = 25226808
a:
	return a
c:
	a = g
	goto a
D:
	j = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[34])))
	g = j
	goto c
b:
	c = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(c) <= 5)&(int32(base.Ui32(int32(43))>>(uint(c)%32))&1) != 0 {
		goto D
	}
	d = l0&1 | 20
	goto d
p:
	if l0 == 0 {
		goto E
	}
	i = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	e = *(*int32)(unsafe.Add(b, uint32(i&-2)))
	if e != 0 {
		goto F
	}
	f = 25328016
G:
	a = f
	goto a
B:
	a = 25320917
	goto a
C:
	a = 25326571
	goto a
A:
	a = 25308456
	goto a
z:
	a = 25312944
	goto a
y:
	a = 25318785
	goto a
x:
	a = 25315458
	goto a
w:
	a = 25315688
	goto a
v:
	a = 25319675
	goto a
u:
	a = 25319306
	goto a
t:
	a = 25316052
	goto a
s:
	a = 25316778
	goto a
r:
	a = 25304443
	goto a
q:
	a = 25317540
	goto a
o:
	a = 25320625
	goto a
n:
	a = 25315467
	goto a
m:
	a = 25307419
	goto a
l:
	a = 25317508
	goto a
k:
	a = 25304153
	goto a
j:
	a = 25312627
	goto a
i:
	a = 25317920
	goto a
h:
	a = 25307559
	goto a
g:
	a = 25320548
	goto a
f:
	a = 25308400
	goto a
e:
	a = 25307543
	goto a
E:
	a = 25328016
	goto a
F:
	f = e
	goto G
}
func Fn5739(m *base.Module) int32 {
	return 1
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, f, j, g, k, o, e, p, h, q, r, i, s, t, u int32
	var v, w, x, c, l int32
	d = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == d {
		goto d
	}
	e = j
e:
	if e != 0 {
		goto f
	}
g:
	h = e
b:
	m.StepsLeft = b - 1
	q = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	if l1 == 0 {
		c = l1
		goto a
	}
	if l1&3 != 0 {
		c = l1
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		c = l1
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w&31 != 30 {
		c = l1
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	c = x
a:
	m.G0 = f + 16
	if c != l1 {
		goto i
	}
	l = d
j:
	m.StepsLeft = b
	return l
k:
	r = *(*int32)(unsafe.Add(a, uint32(e+328)))
	i = r
	goto h
d:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	e = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn5749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, f, j, g, k, o, d, p, h, q, r, i, c, s, t int32
	var u, v, w, l int32
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == e {
		goto e
	}
	d = j
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = b - 1
	q = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&31 != 30 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = r
	goto h
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, h, r, i, s, y, e, z, j, A, B, k, c, C, D int32
	var E, F, G, t, l, H, n, u, o, v, I, f, J, p, K, L int32
	var q, d, N, O, P, Q, R, w int32
	g = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if r == g {
		goto h
	}
	e = r
i:
	if e != 0 {
		goto j
	}
k:
	j = e
c:
	m.StepsLeft = b - 1
	A = Fn5587(m, j)
	a = m.M
	b = m.StepsLeft
	k = A
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == k {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if F&128 == 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&31 != 30 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
a:
	m.G0 = h + 16
	l = 0
	H = m.G0
	n = H - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if u == l {
		goto m
	}
	f = u
n:
	if f != 0 {
		goto o
	}
e:
	p = f
f:
	m.StepsLeft = b - 1
	K = Fn5587(m, p)
	a = m.M
	b = m.StepsLeft
	q = K
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	P = *(*int32)(unsafe.Add(a, uint32(O+36)))
	if P == q {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if Q&128 == 0 {
		goto b
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&31 != 30 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if w == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(e+328)))
	k = B
	goto l
h:
	m.StepsLeft = b - 1
	i = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	if i == 0 {
		j = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if s == 0 {
		j = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = y
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if z == 0 {
		goto q
	}
	goto k
r:
	L = *(*int32)(unsafe.Add(a, uint32(f+328)))
	q = L
	goto p
m:
	m.StepsLeft = b - 1
	o = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = l
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if v == 0 {
		p = l
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(v+12)))
	f = I
	goto n
o:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if J == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn5753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, f, j, g, k, o, e, p, h, q, r, i, s, t, u int32
	var v, w, x, c, l int32
	d = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == d {
		goto d
	}
	e = j
e:
	if e != 0 {
		goto f
	}
g:
	h = e
b:
	m.StepsLeft = b - 1
	q = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	if l0 == 0 {
		c = l0
		goto a
	}
	if l0&3 != 0 {
		c = l0
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		c = l0
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&31 != 30 {
		c = l0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = x
a:
	m.G0 = f + 16
	if c != l0 {
		goto i
	}
	l = d
j:
	m.StepsLeft = b
	return l
k:
	r = *(*int32)(unsafe.Add(a, uint32(e+328)))
	i = r
	goto h
d:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	e = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn5754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, f, j, g, k, o, d, p, h, q, r, i, c, s, t int32
	var u, v, w, l int32
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == e {
		goto e
	}
	d = j
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = b - 1
	q = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&31 != 30 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = r
	goto h
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5806(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12698(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5810(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12695(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h := m.M
	var d, e, f, b, c, i int32
	var g int64
	d = 0
	if l0 == d {
		b = d
	} else {
		g = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
		e = base.I32_wrap_i64(g)
		if uint32(l0|l1) < 65536 {
			b = e
		} else {
			if base.I32_wrap_i64(int64(uint64(g)>>32)) != 0 {
				f = -1
			} else {
				f = e
			}
			b = f
		}
	}
	m.StepsLeft = a - 1
	c = Fn12695(m, b)
	h = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		i = int32(*(*uint8)(unsafe.Add(h, uint32(c-4))))
		if i&3 == 0 {
		} else {
			if b == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), b)
			}
		}
	}
	m.StepsLeft = a
	return c
}
func Fn5858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn5894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, f, j, g, k, o, d, p, h, q, r, i, c, s, t int32
	var u, v, w, l int32
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == e {
		goto e
	}
	d = j
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = b - 1
	q = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&31 != 30 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = r
	goto h
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0+78))))
	if c&12 == 4 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		m.StepsLeft = a - 1
		Fn9990(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l1 == 0 {
		m.StepsLeft = a - 1
		Fn5805(m, l0, 80)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn6031(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[36]))
	return a
}
func Fn6039(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn6083(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn6109(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn6174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn6194(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	return
}
func Fn6199(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5805(m, l0, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn6247(m *base.Module, l0 int32) {
	return
}
func Fn6248(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn6335(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn6398(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, d, r, c, s, t, u, v, j, w, x, f, y, k, z, g int32
	var A, B, l, e, C, D, n, E, F, o, p, h, G, H, i int32
	q = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(q-16)+12)) = d
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	c = r
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s != 0 {
		goto g
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v&2147418113 == 1717960705 {
		goto h
	}
	j = c + 28
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(j) < uint32(w+x<<2) {
		c = j
		goto f
	}
a:
	o = d + 68
i:
	p = 2
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if h == 0 {
		i = p
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G&126976 != 8192 {
		i = p
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = H
d:
	m.StepsLeft = b
	return i
e:
	o = e - 8
	goto i
b:
	C = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	if C == e {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	n = 5
	if D&n != n {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	if F&1 == 0 {
		goto e
	}
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	l = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if l == 0 {
		goto a
	}
	e = l
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y&2 != 0 {
		e = f
		goto b
	}
	k = f
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(k-4)))
	g = z & -4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if A&2 == 0 {
		k = g
		goto k
	}
	e = g
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn6412(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn6455(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, e, k, l, n, f, g, o, p, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[38])) = l0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[7]))
	if f == 0 {
		goto e
	}
	h = f
f:
	*(*int32)(unsafe.Add(a, uint32(h+300))) = l0
	goto c
a:
	m.StepsLeft = b - 1
	d = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d+28)))
	k = *(*int32)(unsafe.Add(a, uint32(e+12)))
	l = *(*int32)(unsafe.Add(a, uint32(e+16)))
	n = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if k != n {
		goto d
	}
	goto b
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	o = *(*int32)(unsafe.Add(a, uint32(g+28)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	h = p
	goto f
}
func Fn6510(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6579(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn6698(m *base.Module, l0 int32) {
	return
}
func Fn6879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn7019(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5805(m, l0, 72)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7020(m *base.Module, l0 int32) int32 {
	return 72
}
func Fn7130(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, r, s, t, u, c int64
	var v, b, h, w, i, j, k, d, l, n, e, o, p, x, q, f int32
	g = 0
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = *(*int32)(unsafe.Add(a, uint32(v+60)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	switch h {
	case 0:
		c = g
		goto a
	case 1:
		goto b
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	i = b + (w+h<<3+15)&-8
	if l2 <= 53 {
		goto c
	}
	d = l2 - 54
	l = i + int32(uint32(d)>>9)*80
	n = l + 48
	e = int32(uint32(d)>>6) & 7
	if e != 0 {
		goto d
	}
	p = 0
e:
	t = *(*int64)(unsafe.Add(a, uint32(n+e<<3+16)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	q = base.I32_wrap_i64(base.I64_popcnt(t<<(uint(base.I64_extend_i32_u(d^-1))%64))) + (x + p)
f:
	f = b + q<<3
g:
	if f == 0 {
		c = g
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	c = u
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
b:
	f = b + 8
	goto g
c:
	j = 9
	k = base.I32_div_s(l2, j)
	r = *(*int64)(unsafe.Add(a, uint32(i+k<<3)))
	q = base.I32_wrap_i64(int64(uint64(r)>>(uint(base.I64_extend_i32_u((l2-k*j)*7))%64))) & 127
	goto f
d:
	s = *(*int64)(unsafe.Add(a, uint32(l+56)))
	o = 9
	p = base.I32_wrap_i64(int64(uint64(s)>>(uint(base.I64_extend_i32_u(e*o-o))%64))) & 511
	goto e
}
func Fn7144(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[39]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[40])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5805(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5805(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7195(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 28745040
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	*(*int32)(unsafe.Add(a, _consts[41])) = 0
	return c
}
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return 0
}
func Fn7275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5805(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn7374(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn7376(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	m.StepsLeft = a - 1
	Fn7377(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn7487(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn7547(m *base.Module, l0 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn7579(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7580(m *base.Module, l0 int32) int32 {
	var a int32
	if l0&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if l2&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 3
}
func Fn7609(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[42]))
	return a
}
func Fn7610(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[43]))
	return a
}
func Fn7611(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[44]))
	return a
}
func Fn7612(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn7659(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7660(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7664(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn7667(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7678(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7679(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn7680(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7681(m *base.Module, l0 int32) int32 {
	return 6
}
func Fn7703(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn7704(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7738(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a << 2
}
func Fn7969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, e, k, l, n, f, h, o, g, i, p, j, d int32
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+86))))
	if k&32 != 0 {
		goto b
	}
	f = e
c:
	h = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if h == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(f+24)))
	g = o
	i = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if l1 != p {
		goto e
	}
	d = 1
a:
	m.StepsLeft = b
	return d
b:
	l = *(*int32)(unsafe.Add(a, uint32(e+108)))
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	f = n
	goto c
e:
	j = i - 1
	if j != 0 {
		g = g + 4
		i = j
		goto d
	}
	d = c
	goto a
}
func Fn7985(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+156)))
	return a
}
func Fn8049(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5805(m, l0, 28)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8050(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn8053(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-3904) < 144)
}
func Fn8092(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn8118(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8186(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn8200(m *base.Module) {
	return
}
func Fn8227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return b - c
}
func Fn8228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8270(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8287(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8288(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8289(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8290(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8297(m *base.Module) {
	return
}
func Fn8298(m *base.Module) {
	return
}
func Fn8301(m *base.Module, l0 int32) int32 {
	return 96
}
func Fn8355(m *base.Module, l0 int32) int32 {
	return l0 + 36
}
func Fn8369(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8482(m *base.Module, l0 int32) {
	return
}
func Fn8505(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, _consts[45]))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5587(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto e
}
func Fn8511(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn8548(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var x, d, y, c, h, i, j, e, k, l, n, o, p, q, r, s int32
	var z, A, B, C, D, t, f, E, F, u, R, S, G, H, T, v int32
	var I, J, K, g, L, w, U, N, O, V, P, Q int32
	x = 4
	d = l0 + x
	y = 19650218
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	h = x
	j = y
	k = l0 + 20
	n = 1
	c = h
	i = j
	e = k
	l = n
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		o = 30
		p = 1812433253
		q = c + (int32(uint32(i)>>(uint(o)%32))^i)*p - 3
		*(*int32)(unsafe.Add(a, uint32(e-12))) = q
		r = c + (int32(uint32(q)>>(uint(o)%32))^q)*p - 2
		*(*int32)(unsafe.Add(a, uint32(e-8))) = r
		s = c + (int32(uint32(r)>>(uint(o)%32))^r)*p - 1
		*(*int32)(unsafe.Add(a, uint32(e-4))) = s
		if base.B2i32(c == 624) == 0 {
			z = (int32(uint32(s)>>30) ^ s) * 1812433253
			*(*int32)(unsafe.Add(a, uint32(e))) = c + z
			A = 4
			h = c + A
			j = z + (l + 3)
			k = e + 16
			n = l + A
			c = h
			i = j
			e = k
			l = n
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2504))) = 1
	B = l0 + 2500
	*(*int32)(unsafe.Add(a, uint32(B))) = B
	C = 624
	if l2 <= C {
		D = C
	} else {
		D = l2
	}
	t = 1
	f = 0
	E = D
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		F = 2
		u = d + t<<(uint(F)%32)
		R = *(*int32)(unsafe.Add(a, uint32(l1+f<<(uint(F)%32))))
		S = *(*int32)(unsafe.Add(a, uint32(u)))
		G = *(*int32)(unsafe.Add(a, uint32(u-4)))
		*(*int32)(unsafe.Add(a, uint32(u))) = R + f + (S ^ (int32(uint32(G)>>30)^G)*1664525)
		H = t + 1
		if 624 <= H {
			T = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
			*(*int32)(unsafe.Add(a, uint32(d))) = T
			v = 1
		} else {
			v = H
		}
		I = f + 1
		if I < l2 {
			J = I
		} else {
			J = 0
		}
		K = E - 1
		if K != 0 {
			t = v
			f = J
			E = K
			continue
		}
		break
		break
	}
	g = v
	L = -623
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		w = d + g<<2
		U = *(*int32)(unsafe.Add(a, uint32(w)))
		N = *(*int32)(unsafe.Add(a, uint32(w-4)))
		*(*int32)(unsafe.Add(a, uint32(w))) = U ^ (int32(uint32(N)>>30)^N)*1566083941 - g
		O = g + 1
		if 624 <= O {
			V = *(*int32)(unsafe.Add(a, uint32(l0+2496)))
			*(*int32)(unsafe.Add(a, uint32(d))) = V
			P = 1
		} else {
			P = O
		}
		Q = L + 1
		if Q != 0 {
			g = P
			L = Q
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = -2147483648
	m.StepsLeft = b
	return
}
func Fn8550(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, q, j, L, r, N, O, f, s, c, P, t, g, u, v, k int32
	var d, Q, w, x, y, l, h, z, A, B, R, i, n, C, S, D int32
	var E, T, F, o, G, p, H, I, J, K int32
	e = l0 + 4
	q = 0
	j = l0 + 2504
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	r = L - 1
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if q < r {
		N = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
		p = N
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 624
		O = *(*int32)(unsafe.Add(a, uint32(e)))
		f = q
		s = O
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = e + f
			P = *(*int32)(unsafe.Add(a, uint32(c+1588)))
			t = c + 4
			g = *(*int32)(unsafe.Add(a, uint32(t)))
			u = 1
			*(*int32)(unsafe.Add(a, uint32(c))) = P ^ (0-g&u)&-1727483681 ^ int32(uint32(g&2147483646|s&-2147483648)>>(uint(u)%32))
			if f == 904 {
				break
			}
			T = *(*int32)(unsafe.Add(a, uint32(c+1592)))
			F = 8
			o = *(*int32)(unsafe.Add(a, uint32(c+F)))
			G = 1
			*(*int32)(unsafe.Add(a, uint32(t))) = T ^ (0-o&G)&-1727483681 ^ int32(uint32(o&2147483646|g&-2147483648)>>(uint(G)%32))
			f = f + F
			s = o
			continue
			break
		}
		v = g
		k = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			d = c + k
			Q = *(*int32)(unsafe.Add(a, uint32(d-904)))
			w = 0
			x = 8
			y = d + x
			l = *(*int32)(unsafe.Add(a, uint32(y)))
			h = 1
			z = -1727483681
			A = 2147483646
			B = -2147483648
			*(*int32)(unsafe.Add(a, uint32(d+4))) = Q ^ (w-l&h)&z ^ int32(uint32(l&A|v&B)>>(uint(h)%32))
			R = *(*int32)(unsafe.Add(a, uint32(d-900)))
			i = *(*int32)(unsafe.Add(a, uint32(d+12)))
			*(*int32)(unsafe.Add(a, uint32(y))) = R ^ (w-i&h)&z ^ int32(uint32(i&A|l&B)>>(uint(h)%32))
			n = k + x
			if n != 1584 {
				v = i
				k = n
				continue
			}
			break
			break
		}
		C = c + n
		S = *(*int32)(unsafe.Add(a, uint32(C-904)))
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		E = 1
		*(*int32)(unsafe.Add(a, uint32(C+4))) = S ^ (0-D&E)&-1727483681 ^ int32(uint32(D&2147483646|i&-2147483648)>>(uint(E)%32))
		p = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+2500))) = p + 4
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = int32(uint32(H)>>11) ^ H
	J = I<<7&-1658038656 ^ I
	K = J<<15&-272236544 ^ J
	m.StepsLeft = b
	return int32(uint32(K)>>18) ^ K
}
func Fn8552(m *base.Module, l0 int32) int32 {
	return 2508
}
func Fn8667(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8668(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8669(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8670(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8694(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8701(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8724(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[6]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[7]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[8]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5587(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	i = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if i == 0 {
		d = g
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = l
	goto e
}
func Fn8860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8910(m *base.Module) int32 {
	return 0
}
func Fn8911(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[46])) = l0
	return 0
}
func Fn8926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -2
}
func Fn8929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return a
}
func Fn8931(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 255 < uint32(l0) {
		a = -400
	} else {
		a = 1
	}
	return a
}
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l1
}
func Fn8934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn8973(m *base.Module, l0 int32) {
	return
}
func Fn8974(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[47])) = l0
	return
}
func Fn8975(m *base.Module, l0 int32) {
	return
}
func Fn9047(m *base.Module) {
	return
}
func Fn9055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+312)))
	return i
}
func Fn9058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+316)))
	return i
}
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[7]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[37]))
		*(*int32)(unsafe.Add(a, uint32(g-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = h
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b+316))) = l0
	return
}
func Fn9090(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn9091(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn9135(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, n, f, g, c, h, i, j, o, d, k, l int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(e+108)))
	f = n + 280
	g = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if g != 0 {
		c = g
		h = f
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = h + 32
			j = *(*int32)(unsafe.Add(a, uint32(c+4)))
			if j != 0 {
				o = *(*int32)(unsafe.Add(a, uint32(j+8)))
				d = o<<2 + i
			} else {
				d = i
			}
			k = *(*int32)(unsafe.Add(a, uint32(c+12)))
			if k != 0 {
				c = k
				h = d
				continue
			}
			break
			break
		}
		l = d
	} else {
		l = f
	}
	m.StepsLeft = b
	return l
}
func Fn9136(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7377(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5708(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9150(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 2
	*(*int32)(unsafe.Add(b, uint32(l0+244))) = a
	return a
}
func Fn9186(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn9187(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn9206(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn9284(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(8) << (uint(c) % 32)
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[40])))
		e = int32(int64(f<<2) + int64(d))
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn5805(m, g, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9285(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[40])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b)+int64(int32(8)<<(uint(a)%32))) - 24
}
func Fn9287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, n, f, j, g, k, o, e, p, h, q, r, i, s, t, u int32
	var v, w, x, c, l int32
	d = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == d {
		goto d
	}
	e = j
e:
	if e != 0 {
		goto f
	}
g:
	h = e
b:
	m.StepsLeft = b - 1
	q = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	if l0 == 0 {
		c = l0
		goto a
	}
	if l0&3 != 0 {
		c = l0
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		c = l0
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w&31 != 30 {
		c = l0
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = x
a:
	m.G0 = f + 16
	if c != l0 {
		goto i
	}
	l = d
j:
	m.StepsLeft = b
	return l
k:
	r = *(*int32)(unsafe.Add(a, uint32(e+328)))
	i = r
	goto h
d:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = d
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	e = o
	goto e
f:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn9296(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[48]))
	return a
}
func Fn9319(m *base.Module) {
	return
}
func Fn9331(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[49]))
	return a
}
func Fn9350(m *base.Module, l0 int32) {
	return
}
func Fn9354(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9375(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9418(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn9421(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn9430(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9449(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var g, b, k, h, i, j, c, l, d, e int32
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if b == 0 {
		d = g
		e = b
		goto a
	}
	if g != b {
		d = g
		e = b
		goto a
	}
	k = 1
	h = l0 + k
	i = l1 + k
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(i))))
	c = int32(*(*uint8)(unsafe.Add(f, uint32(h))))
	if c == 0 {
		d = j
		e = c
		goto a
	}
	l = 1
	if j == c {
		h = h + l
		i = i + l
		goto b
	}
	d = j
	e = c
a:
	m.StepsLeft = a
	return e - d
}
func Fn9460(m *base.Module, l0 int32) {
	return
}
func Fn9471(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5805(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9488(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[50]))
	return base.B2i32(l0 == a)
}
func Fn9684(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0+12)))
	if b != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn9954(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[51]))
	return base.B2i32(l0 == a)
}
func Fn9966(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[52]))
	return a - 1
}
func Fn9971(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(174 < uint32(l0))
}
func Fn9989(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5587(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto e
}
func Fn9991(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn9992(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn10000(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5587(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto e
}
func Fn10001(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 3
}
func Fn10028(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 8
}
func Fn10034(m *base.Module) {
	return
}
func Fn10036(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10037(m *base.Module, l0 int32) {
	return
}
func Fn10038(m *base.Module, l0 int32) {
	return
}
func Fn10039(m *base.Module, l0 int32) {
	return
}
func Fn10041(m *base.Module, l0 int32) {
	return
}
func Fn10042(m *base.Module, l0 int32) {
	return
}
func Fn10043(m *base.Module, l0 int32) {
	return
}
func Fn10044(m *base.Module, l0 int32) {
	return
}
func Fn10045(m *base.Module, l0 int32) {
	return
}
func Fn10046(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10048(m *base.Module) {
	return
}
func Fn10049(m *base.Module, l0 int32) {
	return
}
func Fn10050(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn10051(m *base.Module, l0 int32) {
	return
}
func Fn10052(m *base.Module, l0 int32) {
	return
}
func Fn10053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn10054(m *base.Module, l0 int32) {
	return
}
func Fn10055(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10056(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10057(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10059(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10060(m *base.Module) int32 {
	return 0
}
func Fn10061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn10062(m *base.Module, l0 int32) {
	return
}
func Fn10138(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	return
}
func Fn10155(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a - 4
	return
}
func Fn10196(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn10199(m *base.Module) {
	return
}
func Fn10200(m *base.Module) {
	return
}
func Fn10201(m *base.Module) {
	return
}
func Fn10298(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10307(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn10309(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, k, e, p, f, l, g, n, q, d, r, h, s, t, i, c int32
	var u, v, w, x, y, o int32
	j = 16
	k = l0 + j
	e = 0
	p = m.G0
	f = p - j
	m.G0 = f
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	if l == e {
		goto e
	}
	d = l
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = b - 1
	s = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = s
h:
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if u == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	w = *(*int32)(unsafe.Add(a, uint32(v+36)))
	if w == i {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if x&128 == 0 {
		goto a
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&31 != 30 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if o == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
i:
	t = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = t
	goto h
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if n == 0 {
		h = e
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(n+12)))
	d = q
	goto f
g:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if r == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn10452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5805(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn10567(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10580(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[53]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[40])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5805(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5805(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10593(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10594(m *base.Module, l0 int32) {
	return
}
func Fn10595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 == 0 {
		return 2
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a
}
func Fn10596(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	return
}
func Fn10613(m *base.Module, l0 int32) {
	return
}
func Fn10771(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10774(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn10778(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[54]))
	return a
}
func Fn10779(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[54])) = l0
	return
}
func Fn10848(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 4975
	return
}
func Fn10876(m *base.Module) {
	return
}
func Fn10893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn10991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn11060(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5587(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto e
}
func Fn11096(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[37]))
	return a
}
func Fn11097(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[37])) = l0
	return
}
func Fn11098(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[37]))
	return a
}
func Fn11170(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, o, f, k, g, l, p, d, q, h, r, s, i, c, t int32
	var u, v, w, x, n int32
	j = l0 + 8
	e = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if k == e {
		goto e
	}
	d = k
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = b - 1
	r = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = r
h:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	v = *(*int32)(unsafe.Add(a, uint32(u+36)))
	if v == i {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if w&128 == 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&31 != 30 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = s
	goto h
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if l == 0 {
		h = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = p
	goto f
g:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11174(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 2
	return
}
func Fn11180(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[55])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn11204(m *base.Module) {
	return
}
func Fn11205(m *base.Module) {
	return
}
func Fn11209(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, _consts[56])))
	return a
}
func Fn11334(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[6]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12697(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[7]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[8]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5705(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5587(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5705(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11098(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if j == 0 {
		e = h
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto e
}
func Fn11335(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a << 2
}
func Fn11431(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, e, o, f, k, g, l, p, d, q, h, r, s, i, c, t int32
	var u, v, w, x, n int32
	j = l0 + 4
	e = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[7]))
	if k == e {
		goto e
	}
	d = k
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = b - 1
	r = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = r
h:
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	v = *(*int32)(unsafe.Add(a, uint32(u+36)))
	if v == i {
		goto d
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if w&128 == 0 {
		goto a
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x&31 != 30 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if n == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = n
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return
i:
	s = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = s
	goto h
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if l == 0 {
		h = e
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d = p
	goto f
g:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11437(m *base.Module, l0 int32) {
	return
}
func Fn11515(m *base.Module) int32 {
	return 260
}
func Fn11548(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn11549(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn11550(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[40])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5805(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5805(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, f, j, g, k, o, d, p, h, q, r, i, c, s, t int32
	var u, v, w, l int32
	e = 0
	n = m.G0
	f = n - 16
	m.G0 = f
	j = *(*int32)(unsafe.Add(a, _consts[7]))
	if j == e {
		goto e
	}
	d = j
f:
	if d != 0 {
		goto g
	}
b:
	h = d
c:
	m.StepsLeft = b - 1
	q = Fn5587(m, h)
	a = m.M
	b = m.StepsLeft
	i = q
h:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if s == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	u = *(*int32)(unsafe.Add(a, uint32(t+36)))
	if u == i {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if v&128 == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if w&31 != 30 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if l == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(d+328)))
	i = r
	goto h
e:
	m.StepsLeft = b - 1
	g = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	if g == 0 {
		h = e
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if k == 0 {
		h = e
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+12)))
	d = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11559(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[40])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5805(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5805(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, x, h, r, i, s, y, e, z, j, A, B, k, c, C, D int32
	var E, F, G, t, l, H, n, u, o, v, I, f, J, p, K, L int32
	var q, d, N, O, P, Q, R, w int32
	g = 0
	x = m.G0
	h = x - 16
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if r == g {
		goto h
	}
	e = r
i:
	if e != 0 {
		goto j
	}
k:
	j = e
c:
	m.StepsLeft = b - 1
	A = Fn5587(m, j)
	a = m.M
	b = m.StepsLeft
	k = A
l:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == k {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if F&128 == 0 {
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&31 != 30 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if t == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
a:
	m.G0 = h + 16
	l = 0
	H = m.G0
	n = H - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	if u == l {
		goto m
	}
	f = u
n:
	if f != 0 {
		goto o
	}
e:
	p = f
f:
	m.StepsLeft = b - 1
	K = Fn5587(m, p)
	a = m.M
	b = m.StepsLeft
	q = K
p:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d == 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if N == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	P = *(*int32)(unsafe.Add(a, uint32(O+36)))
	if P == q {
		goto g
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if Q&128 == 0 {
		goto b
	}
g:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&31 != 30 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if w == d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
b:
	m.G0 = n + 16
	m.StepsLeft = b
	return 0
q:
	B = *(*int32)(unsafe.Add(a, uint32(e+328)))
	k = B
	goto l
h:
	m.StepsLeft = b - 1
	i = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	if i == 0 {
		j = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if s == 0 {
		j = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = y
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if z == 0 {
		goto q
	}
	goto k
r:
	L = *(*int32)(unsafe.Add(a, uint32(f+328)))
	q = L
	goto p
m:
	m.StepsLeft = b - 1
	o = Fn11098(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = l
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if v == 0 {
		p = l
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(v+12)))
	f = I
	goto n
o:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if J == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, e, c, q, r, s, g, t, h, u, v, w, i, d, j, x int32
	var y, z, k, A, l, n, B, b, o, p int32
	var C, D int64
	f = 0
	e = 1
	if l0 == f {
		b = e
		goto a
	}
	if l0&3 != 0 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	q = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if r == l2 {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if s&128 == 0 {
		b = e
		goto a
	}
b:
	g = 0
	C = *(*int64)(unsafe.Add(a, uint32(c+8)))
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	h = base.I32_wrap_i64(int64(uint64(C*base.I64_extend_i32_u(l0-t)) >> 48))
	u = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(h)>>3)&8188+316)))
	if int32(uint32(u)>>(uint(h)%32))&1 == g {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l2+776))))
	if v != 1 {
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w&32 != 0 {
		b = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+780)))
	d = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	j = d + 28
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = x | 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(y)
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+776))) = uint8(z)
	k = 1
	D = *(*int64)(unsafe.Add(a, uint32(d+8)))
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	l = base.I32_wrap_i64(int64(uint64(D*base.I64_extend_i32_u(i-A)) >> 48))
	n = d + int32(uint32(l)>>3)&8188 + 1084
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(B) | int64(k<<(uint(l)%32)))
	b = k
a:
	o = b
d:
	if o != 0 {
		goto e
	}
	p = 2
f:
	return p
c:
	o = 1
	goto d
e:
	p = f
	goto f
}
func Fn11576(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn11577(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11598(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn11611(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&254 == 48)
}
func Fn11612(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn11613(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn11627(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11628(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn11630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11631(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn11635(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11664(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn11668(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11831(m *base.Module, l0 int32) int32 {
	return l0 + 8
}
func Fn11832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 8
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11834(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+47))) = uint8(a)
	return
}
func Fn11835(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	return
}
func Fn11837(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+44))) = uint8(a)
	return
}
func Fn11839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c := m.M
	var a, h, n, i, g, j, k, l, o, e, p, q, d, b int32
	a = 0
	h = 4
	if l1 == a {
		d = h
		goto b
	}
	if l2 == 3 {
		goto f
	}
	if uint32(l2) < 5 {
		b = a
		goto a
	}
	k = 4
	l = l2 - k
	m.StepsLeft = f - 1
	o = Fn11607(m, l1+k, l)
	c = m.M
	f = m.StepsLeft
	if o != l {
		goto d
	}
	e = *(*int32)(unsafe.Add(c, uint32(l1)))
	if e <= 775106098 {
		goto g
	}
	if e == 775106099 {
		goto h
	}
	if e == 775237171 {
		goto c
	}
	if e != 775171635 {
		goto d
	}
i:
	d = 2
b:
	*(*int32)(unsafe.Add(c, uint32(l0+40))) = d
	b = 1
a:
	m.StepsLeft = f
	return b
c:
	d = 3
	goto b
e:
	d = 4
	goto b
d:
	if l2 != 6 {
		b = a
		goto a
	}
	p = *(*int32)(unsafe.Add(c, uint32(l1)))
	if p != 1702125932 {
		b = a
		goto a
	}
	q = *(*int32)(unsafe.Add(c, uint32(l1+2)))
	if q != 1953719668 {
		b = a
		goto a
	}
	goto e
f:
	n = int32(*(*uint16)(unsafe.Add(c, uint32(l1))))
	switch n - 11827 {
	case 0:
		goto j
	case 1:
	default:
		b = a
		goto a
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint32(l1+1))))
	if j == 12590 {
		d = h
		goto b
	}
	if j != 12334 {
		b = a
		goto a
	}
	goto c
j:
	i = 1
	g = int32(*(*uint16)(unsafe.Add(c, uint32(l1+i))))
	if g == 13102 {
		d = i
		goto b
	}
	if g == 13614 {
		goto c
	}
	if g == 13358 {
		goto i
	}
	b = a
	goto a
g:
	if e == 774909492 {
		goto c
	}
	if e == 774975028 {
		goto e
	}
	goto d
h:
	d = 1
	goto b
}
func Fn11841(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	return
}
func Fn11842(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 4
	return
}
func Fn11843(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+48))) = uint8(a)
	return
}
func Fn11844(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+49))) = uint8(a)
	return
}
func Fn11845(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+50))))
	return a
}
func Fn11846(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+50))) = uint8(a)
	return
}
func Fn11847(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+51))) = uint8(a)
	return
}
func Fn11848(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+46))))
	return a
}
func Fn11849(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+46))) = uint8(a)
	return
}
func Fn11850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l1
	return
}
func Fn11858(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(a)
	return
}
func Fn11861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = l1
	return
}
func Fn11863(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+352)))
	return a
}
func Fn11864(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	return a
}
func Fn11865(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+176)))
	return a
}
func Fn11866(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+452)))
	return a
}
func Fn11867(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn11872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11622(m, l0+364, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11874(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0+477))))
	return a
}
func Fn11878(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+484))))
	return a
}
func Fn11879(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+44)))
	return a
}
func Fn11880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11881(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn11882(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11883(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+216)))
	return a
}
func Fn11884(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+220)))
	return a
}
func Fn11887(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+240)))
	return a
}
func Fn11888(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+12)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11890(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11891(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+244)))
	return a
}
func Fn11892(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+248)))
	return a
}
func Fn11893(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+276)))
	return a
}
func Fn11894(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+264)))
	return a
}
func Fn11895(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+280)))
	return a
}
func Fn11896(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+268)))
	return a
}
func Fn11897(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+372)))
	return a
}
func Fn11899(m *base.Module, l0 float64) int32 {
	return base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0)) >> 63))
}
func Fn11927(m *base.Module) int32 {
	return 25341661
}
func Fn11928(m *base.Module) int32 {
	return 18
}
func Fn12232(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12233(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12245(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12246(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return a>>7 | 1
}
func Fn12328(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	return a
}
func Fn12332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 28
	return -1
}
func Fn12333(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12334(m *base.Module) {
	return
}
func Fn12335(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12337(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12338(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12340(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12343(m *base.Module) int32 {
	return 0
}
func Fn12344(m *base.Module) int32 {
	return 0
}
func Fn12345(m *base.Module) int32 {
	return 0
}
func Fn12346(m *base.Module) int32 {
	return 0
}
func Fn12347(m *base.Module) int32 {
	return 0
}
func Fn12348(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return 0
}
func Fn12349(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn12350(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return 0
}
func Fn12352(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12354(m *base.Module) {
	return
}
func Fn12355(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 58
	return -1
}
func Fn12362(m *base.Module) int32 {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, _consts[57])) = a
	return 0
}
func Fn12363(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[57]))
	return a
}
func Fn12370(m *base.Module) int32 {
	var a int32
	a = m.G0
	return a
}
func Fn12375(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn12376(m *base.Module, l0 int32) {
	return
}
func Fn12377(m *base.Module) {
	return
}
func Fn12378(m *base.Module) {
	return
}
func Fn12379(m *base.Module) {
	return
}
func Fn12380(m *base.Module) {
	return
}
func Fn12388(m *base.Module, l0 int32) {
	return
}
func Fn12389(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12394(m *base.Module, l0 int32) {
	return
}
func Fn12397(m *base.Module) int32 {
	return 42
}
func Fn12411(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[58]))
	return a
}
func Fn12413(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12698(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12414(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12697(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12416(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12422(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	return a
}
func Fn12530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 52
	return -1
}
func Fn12531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[16])) = 52
	return -1
}
func Fn12547(m *base.Module) {
	return
}
func Fn12557(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f int32
	var d, h int64
	e = 28745548
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 18310926899920143615 <= uint64(d-67908586878892801) {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, _consts[16])) = 61
	f = 0
c:
	m.StepsLeft = a
	return f
b:
	c = 0
	m.StepsLeft = a - 1
	Fn12555(m, d, c, 28745580, 28745584, c, 28745588)
	b = m.M
	a = m.StepsLeft
	h = int64(*(*int32)(unsafe.Add(b, _consts[59])))
	m.StepsLeft = a - 1
	g = Fn12554(m, d+h, e)
	b = m.M
	a = m.StepsLeft
	if c <= g {
		f = e
		goto c
	}
	goto a
	goto a
}
func Fn12564(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn12565(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn12587(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn12597(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if 1024 <= l1 {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if uint32(l1) < 2047 {
			a = c
			b = l1 - 1023
		} else {
			e = 3069
			if uint32(e) <= uint32(l1) {
				f = e
			} else {
				f = l1
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f - 2046
		}
	} else {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if 4294965304 < uint32(l1) {
				a = d
				b = l1 + 969
			} else {
				g = -2960
				if uint32(l1) <= uint32(g) {
					h = g
				} else {
					h = l1
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			}
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn12600(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn12643(m *base.Module) int32 {
	return 28745596
}
func Fn12685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var K, L, N, s, t, i, O, u, P, v, w, j, Q, x, R, k int32
	var y, l, S, z, T, A, U, e, b, c, h, ae, n, B, o, C int32
	var V, D, W, X, E, F, p, q, Y, Z, aa, G, H, r, ab, I int32
	var ac, ad, J, g, f int32
	if (l0^l1)&3 != 0 {
		goto h
	}
	K = 0
	L = base.B2i32(l2 != K)
	if l1&3 == K {
		goto i
	}
	if l2 == 0 {
		goto j
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	if N == 0 {
		goto k
	}
	s = 1
	t = l0 + s
	i = l2 - s
	O = 0
	u = l1 + s
	if u&3 == O {
		goto c
	}
	if i == 0 {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(P)
	if P == 0 {
		g = t
		f = i
		goto a
	}
	v = 2
	w = l0 + v
	j = l2 - v
	Q = 0
	x = l1 + v
	if x&3 == Q {
		goto d
	}
	if j == 0 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(R)
	if R == 0 {
		g = w
		f = j
		goto a
	}
	k = 3
	y = l0 + k
	l = l2 - k
	S = 0
	z = l1 + k
	if z&k == S {
		goto e
	}
	if l == 0 {
		goto e
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(T)
	if T == 0 {
		g = y
		f = l
		goto a
	}
	A = 4
	U = l2 - A
	e = l1 + A
	b = U
	c = l0 + A
	h = base.B2i32(U != 0)
b:
	if h == 0 {
		J = c
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if ae == 0 {
		goto l
	}
	if uint32(b) < 4 {
		F = e
		p = b
		q = c
		goto g
	}
	n = e
	B = b
	o = c
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	V = -2139062144
	if (16843008-C|C)&V != V {
		Y = n
		Z = B
		aa = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	D = 4
	W = o + D
	X = n + D
	E = B - D
	if 3 < uint32(E) {
		n = X
		B = E
		o = W
		goto m
	}
	F = X
	p = E
	q = W
g:
	if p == 0 {
		J = q
		goto f
	}
	Y = F
	Z = p
	aa = q
n:
	G = Y
	H = Z
	r = aa
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ab)
	if ab == 0 {
		goto p
	}
	I = 1
	ac = r + I
	ad = H - I
	if ad != 0 {
		G = G + I
		H = ad
		r = ac
		goto o
	}
	J = ac
f:
	g = J
	f = 0
a:
	if f != 0 {
		goto q
	}
r:
	m.StepsLeft = d
	return l0
h:
	F = l1
	p = l2
	q = l0
	goto g
i:
	e = l1
	b = l2
	c = l0
	h = L
	goto b
j:
	e = l1
	b = l2
	c = l0
	h = L
	goto b
k:
	g = l0
	f = l2
	goto a
c:
	e = u
	b = i
	c = t
	h = base.B2i32(i != O)
	goto b
d:
	e = x
	b = j
	c = w
	h = base.B2i32(j != Q)
	goto b
e:
	e = z
	b = l
	c = y
	h = base.B2i32(l != S)
	goto b
l:
	g = c
	f = b
	goto a
p:
	g = r
	f = H
	goto a
q:
	base.MemoryFill(m, g, int32(0), f)
	goto r
}
func Fn12697(m *base.Module, l0 int32) {
	f := m.StepsLeft
	a := m.M
	var z, C, D, d, A, c, aJ, i, aK, k, E, aL, aM, s, R, S int32
	var T, U, V, l, t, F, u, W, X, Y, Z, g, aa, ab, aN, aO int32
	var aP, aQ, G, H, e, b, q, aR, aS, aT, ac, aU, ad, ae, aV, aW int32
	var B, v, n, I, aX, aY, w, af, ag, ah, ai, aj, o, x, J, y int32
	var ak, al, h, am, an, aZ, a0, a1, a2, K, L, j, N, ao, ap, aq int32
	var a3, O, ar, as, r, P, at, au, av, a4, Q, p, a5, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, a6, a7, aH, aI int32
	_, _, _, _, _, _, _ = aL, aO, aS, aV, aX, a0, a6
	if l0 == 0 {
		goto b
	}
	z = l0 - 8
	C = *(*int32)(unsafe.Add(a, uint32(l0-4)))
	D = C & -8
	d = z + D
	if C&1 != 0 {
		e = D
		b = z
		goto a
	}
	if C&2 == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	c = z - A
	aJ = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[61]))
	if aK != c {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = 3
	if Y&Z != Z {
		e = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Y & -2
	*(*int32)(unsafe.Add(a, _consts[62])) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i | 1
d:
	m.StepsLeft = f
	return
b:
	goto d
a:
	if uint32(d) <= uint32(b) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if q&1 == 0 {
		goto b
	}
	if q&2 == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q & -2
	*(*int32)(unsafe.Add(a, uint32(e+b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e | 1
	j = e
k:
	if uint32(j) <= 255 {
		goto l
	}
	if uint32(j) <= 16777215 {
		goto m
	}
	r = 31
n:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	P = r << 2
	at = *(*int32)(unsafe.Add(a, _consts[63]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto o
	}
	if r != 31 {
		goto p
	}
	av = 0
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[64])))
	Q = j << (uint(av) % 32)
	p = a4
r:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if a5&-8 == j {
		goto s
	}
	aw = p + int32(uint32(Q)>>29)&4
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+16))
	if ax != 0 {
		Q = Q << 1
		p = ax
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aw+16))) = b
	ay = 24
	az = p
	aA = 8
t:
	aC = aA
	aD = ay
	aE = b
	aF = az
	aG = b
u:
	*(*int32)(unsafe.Add(a, uint32(aD+b))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aC+b))) = aG
	a6 = 28747720
	a7 = *(*int32)(unsafe.Add(a, _consts[65]))
	aH = a7 - 1
	if aH != 0 {
		goto v
	}
	aI = -1
w:
	*(*int32)(unsafe.Add(a, _consts[65])) = aI
	goto b
e:
	if s == 0 {
		e = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
	if aN == c {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if c == aQ {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = g
z:
	if g == 0 {
		e = i
		b = c
		goto a
	}
A:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if G != 0 {
		goto B
	}
C:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if H == 0 {
		e = i
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g
	e = i
	b = c
	goto a
D:
	g = 0
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	e = i
	b = c
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) <= 255 {
		goto F
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k != c {
		goto G
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if S != 0 {
		goto H
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if T == 0 {
		goto D
	}
	U = T
	V = c + 16
I:
	t = U
	u = V
	l = t
	F = u
g:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if W != 0 {
		t = W
		u = l + 20
		l = t
		F = u
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if X != 0 {
		t = X
		u = l + 16
		l = t
		F = u
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	g = l
	goto e
F:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != E {
		goto E
	}
	aL = 28747688
	aM = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
	e = i
	b = c
	goto a
G:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	g = k
	goto e
H:
	U = S
	V = c + 20
	goto I
x:
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[64]))) = g
	if g != 0 {
		goto A
	}
	aO = 28747692
	aP = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = aP & base.I32_rotl(int32(-2), aa)
	e = i
	b = c
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = g
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = g
	goto C
c:
	*(*int32)(unsafe.Add(a, uint32(v+b))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v | 1
	if b != ae {
		j = v
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[62])) = v
	goto d
f:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[64])))
	if aZ == d {
		goto J
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if d == a2 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = h
L:
	if h == 0 {
		goto c
	}
M:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if K != 0 {
		goto N
	}
O:
	L = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if L == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+24)) = h
	goto c
P:
	h = 0
	goto f
j:
	aR = *(*int32)(unsafe.Add(a, _consts[67]))
	if aR == d {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[61]))
	if ae == d {
		goto R
	}
	v = q&-8 + e
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(q) <= 255 {
		goto S
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if n != d {
		goto T
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ag != 0 {
		goto U
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if ah == 0 {
		goto P
	}
	ai = ah
	aj = d + 16
V:
	x = ai
	y = aj
	o = x
	J = y
h:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if ak != 0 {
		x = ak
		y = o + 20
		o = x
		J = y
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if al != 0 {
		x = al
		y = o + 16
		o = x
		J = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	h = o
	goto f
Q:
	*(*int32)(unsafe.Add(a, _consts[67])) = b
	aS = 28747700
	aT = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = aT + e
	*(*int32)(unsafe.Add(a, _consts[68])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[61]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = ad
	*(*int32)(unsafe.Add(a, _consts[61])) = ad
	goto d
R:
	*(*int32)(unsafe.Add(a, _consts[61])) = b
	aV = 28747696
	aW = *(*int32)(unsafe.Add(a, _consts[62]))
	B = aW + e
	*(*int32)(unsafe.Add(a, _consts[62])) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B | 1
	*(*int32)(unsafe.Add(a, uint32(B+b))) = B
	goto d
S:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if I != n {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
		*(*int32)(unsafe.Add(a, uint32(I)+12)) = n
		goto c
	}
	aX = 28747688
	aY = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, _consts[66])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
	goto c
T:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = af
	h = n
	goto f
U:
	ai = ag
	aj = d + 20
	goto V
J:
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[64]))) = h
	if h != 0 {
		goto M
	}
	a0 = 28747692
	a1 = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = a1 & base.I32_rotl(int32(-2), am)
	goto c
K:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = h
	goto O
l:
	N = j & 248
	ao = N + 28747728
	ap = *(*int32)(unsafe.Add(a, _consts[66]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	O = a3
X:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto d
W:
	*(*int32)(unsafe.Add(a, _consts[66])) = int32(int64(aq) | int64(ap))
	O = ao
	goto X
m:
	ar = base.I32_clz(int32(uint32(j) >> 8))
	as = 1
	r = int32(uint32(j)>>(uint(38-ar)%32))&as | ar<<(uint(as)%32) ^ 62
	goto n
s:
	aB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b
	aC = 24
	aD = 8
	aE = p
	aF = aB
	aG = 0
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[64]))) = b
	*(*int32)(unsafe.Add(a, _consts[63])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 28747992
	aA = 8
	goto t
p:
	av = 25 - int32(uint32(r)>>1)
	goto q
v:
	aI = aH
	goto w
}
func Fn12716(m *base.Module) int32 {
	return 0
}
func Fn12717(m *base.Module) int32 {
	return 0
}
func Fn12726(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}
