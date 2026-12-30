package p172

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p162"
	"math"
	"unsafe"
)

func Fn37(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12707(m, l0)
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
	Fn12710(m, l0)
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
		d = Fn12366(m, c, 5, 28465296)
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
func Fn73(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn75(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a + 17
}
func Fn118(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn119(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, x, j, t, k, u, y, g, z, l, A, B, n, C, D int32
	var E, F, G, H, e, d, o, I, p, v, q, w, J, h, K, r int32
	var L, N, s, O, P, Q, R, S, T, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 0
	x = m.G0
	j = x - 16
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == i {
		goto h
	}
	g = t
i:
	if g != 0 {
		goto j
	}
k:
	l = g
c:
	m.StepsLeft = b - 1
	A = Fn5597(m, l)
	a = m.M
	b = m.StepsLeft
	n = A
l:
	if c == 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == n {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if F&128 == 0 {
		e = c
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&31 != 30 {
		e = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = H
a:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 0
	I = m.G0
	p = I - 16
	m.G0 = p
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if v == o {
		goto m
	}
	h = v
n:
	if h != 0 {
		goto o
	}
e:
	r = h
f:
	m.StepsLeft = b - 1
	L = Fn5597(m, r)
	a = m.M
	b = m.StepsLeft
	s = L
p:
	if d == 0 {
		f = d
		goto b
	}
	if d&3 != 0 {
		f = d
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if O == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+36)))
	if Q == s {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if R&128 == 0 {
		f = d
		goto b
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&31 != 30 {
		f = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	f = T
b:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	m.StepsLeft = b
	return
q:
	B = *(*int32)(unsafe.Add(a, uint32(g+328)))
	n = B
	goto l
h:
	m.StepsLeft = b - 1
	k = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	if k == 0 {
		l = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if u == 0 {
		l = i
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(u+12)))
	g = y
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == 0 {
		goto q
	}
	goto k
r:
	N = *(*int32)(unsafe.Add(a, uint32(h+328)))
	s = N
	goto p
m:
	m.StepsLeft = b - 1
	q = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	if q == 0 {
		r = o
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if w == 0 {
		r = o
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+12)))
	h = J
	goto n
o:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn145(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		Fn5815(m, c, d<<4)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn146(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 4
}
func Fn150(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		m.StepsLeft = a - 1
		Fn5815(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn151(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 2
}
func Fn155(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	return b<<4 + c<<2
}
func Fn210(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn261(m *base.Module, l0 int32) int32 {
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
	d = Fn12707(m, c)
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn262(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn12710(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn263(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, b, c int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	d = Fn12693(m, l0)
	a = m.StepsLeft
	b = d + 1
	m.StepsLeft = a - 1
	c = Fn12706(m, b)
	a = m.StepsLeft
	if c == 0 {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy(m, c, l0, b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	return base.B2i32(c == 0)
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) < uint32(l1) {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b == 10 {
		a = 1
		goto c
	}
	goto a
	goto a
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[6])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn327(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, _consts[7]))
	if b == 2 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	return base.B2i32(c == 0)
}
func Fn398(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn467(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn471(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn475(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn516(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn634(m *base.Module, l0 int32) int32 {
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
func Fn666(m *base.Module, l0 int32) int32 {
	return 33
}
func Fn686(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn693(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn754(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn785(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn828(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn829(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn830(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn831(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn832(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn834(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn835(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn836(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn837(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn838(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn840(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127) | base.B2i32(a&254 == 142)
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	return base.B2i32(c == 0)
}
func Fn884(m *base.Module) {
	return
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))))
	return base.B2i32(c == 0)
}
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 44
	d = 25627984
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 33
	d = 25629776
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 44
	d = 25630896
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 34
	d = 25632096
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 41
	d = 25633216
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 40
	d = 25634400
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 34
	d = 25635568
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[11]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 40
	d = 25636688
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[12]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var g, b, q, r, h, i, c, j, s, t, k, l, n, o, p, e int32
	var f int64
	g = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) <= 25 {
		goto b
	}
	if uint32((b-97)&255) <= 25 {
		goto c
	}
	if b == 223 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	n = 115
	o = 4
	p = 72
g:
	*(*int32)(unsafe.Add(a, uint32(l3+p))) = n
	e = o
a:
	m.StepsLeft = d
	return e
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = q + 32
	e = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = r - 32
	e = 1
	goto a
f:
	i = 46
	c = 25637856
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b != t {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	l = j
k:
	n = l
	o = 1
	p = 8
	goto g
d:
	h = g
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = s
	goto k
j:
	k = i - 1
	if k == 0 {
		e = g
		goto a
	}
	i = k
	c = c + 8
	goto h
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[13]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[14]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var g, b, q, r, h, i, c, j, s, t, k, l, n, o, p, e int32
	var f int64
	g = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) <= 25 {
		goto b
	}
	if uint32((b-97)&255) <= 25 {
		goto c
	}
	if b == 223 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	n = 115
	o = 4
	p = 72
g:
	*(*int32)(unsafe.Add(a, uint32(l3+p))) = n
	e = o
a:
	m.StepsLeft = d
	return e
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = q + 32
	e = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = r - 32
	e = 1
	goto a
f:
	i = 34
	c = 25639664
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b != t {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	l = j
k:
	n = l
	o = 1
	p = 8
	goto g
d:
	h = g
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = s
	goto k
j:
	k = i - 1
	if k == 0 {
		e = g
		goto a
	}
	i = k
	c = c + 8
	goto h
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[15]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[16]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 29
	d = 25641376
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[17]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var g, b, q, r, h, i, c, j, s, t, k, l, n, o, p, e int32
	var f int64
	g = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) <= 25 {
		goto b
	}
	if uint32((b-97)&255) <= 25 {
		goto c
	}
	if b == 223 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	n = 115
	o = 4
	p = 72
g:
	*(*int32)(unsafe.Add(a, uint32(l3+p))) = n
	e = o
a:
	m.StepsLeft = d
	return e
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = q + 32
	e = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = r - 32
	e = 1
	goto a
f:
	i = 33
	c = 25642464
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b != t {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	l = j
k:
	n = l
	o = 1
	p = 8
	goto g
d:
	h = g
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = s
	goto k
j:
	k = i - 1
	if k == 0 {
		e = g
		goto a
	}
	i = k
	c = c + 8
	goto h
}
func Fn975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[18]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var g, b, q, r, h, i, c, j, s, t, k, l, n, o, p, e int32
	var f int64
	g = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) <= 25 {
		goto b
	}
	if uint32((b-97)&255) <= 25 {
		goto c
	}
	if b == 223 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	n = 115
	o = 4
	p = 72
g:
	*(*int32)(unsafe.Add(a, uint32(l3+p))) = n
	e = o
a:
	m.StepsLeft = d
	return e
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = q + 32
	e = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = r - 32
	e = 1
	goto a
f:
	i = 37
	c = 25643584
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b != t {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	l = j
k:
	n = l
	o = 1
	p = 8
	goto g
d:
	h = g
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = s
	goto k
j:
	k = i - 1
	if k == 0 {
		e = g
		goto a
	}
	i = k
	c = c + 8
	goto h
}
func Fn980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[19]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 0
}
func Fn1013(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, i, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 5 <= uint32(b) {
		g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[21])))
		d = g << 2
	} else {
		d = 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 5 <= uint32(c) {
		i = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[21])))
		e = i << 2
	} else {
		e = 0
	}
	return int32(int64(int32(12)<<(uint(b)%32))+int64(d)) + 24 + (int32(int64(int32(12)<<(uint(c)%32))+int64(e)) + 24) + 24
}
func Fn1106(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(b, _consts[20]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return 2
c:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
func Fn1113(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	return 2
}
func Fn1305(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	c = b | 4096
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(c)
	return
}
func Fn1331(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+241)))
	return a & 1
}
func Fn1332(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = l1
	return
}
func Fn1333(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+240)))
	return int32(uint32(a)>>12) & 1
}
func Fn1334(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	return a
}
func Fn1335(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l1
	return
}
func Fn1336(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	return a
}
func Fn1337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l1
	return
}
func Fn1339(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+260))
	return a
}
func Fn1340(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	return a
}
func Fn1341(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	return a
}
func Fn1342(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	return a
}
func Fn1343(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	return a
}
func Fn1347(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a != 0)
}
func Fn1349(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return b - c
}
func Fn1350(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return b - c
}
func Fn1351(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	return a
}
func Fn1354(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	return a
}
func Fn1433(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, n, o, p, A, q, g, r, h, B, s, d, t, C, i, u int32
	var D, v, E, w, x, F, G, j, H, y, k, l, z, I, e, J int32
	var K, f, L int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		goto d
	}
e:
	G = m.G0
	j = G - 16
	m.G0 = j
	if l0 == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(b, _consts[20]))
	if H != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = j + 16
	m.StepsLeft = a
	return
d:
	n = *(*int32)(unsafe.Add(b, uint32(c)+204))
	if n != 0 {
		goto g
	}
h:
	o = *(*int32)(unsafe.Add(b, uint32(c)+212))
	if o != 0 {
		goto i
	}
j:
	p = *(*int32)(unsafe.Add(b, uint32(c)+124))
	if p != 0 {
		goto k
	}
l:
	q = *(*int32)(unsafe.Add(b, uint32(c)+128))
	if q != 0 {
		goto m
	}
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(b, uint32(c)+160))
	if h != 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)+20))
	if s != 0 {
		goto o
	}
p:
	w = *(*int32)(unsafe.Add(b, uint32(c)+132))
	if w != 0 {
		goto q
	}
r:
	x = *(*int32)(unsafe.Add(b, uint32(c)+164))
	if 2 <= uint32(x) {
		goto s
	}
t:
	F = *(*int32)(unsafe.Add(b, uint32(c)+8))
	m.StepsLeft = a - 1
	Fn5718(m, F)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn5718(m, c)
	b = m.M
	a = m.StepsLeft
	goto e
g:
	m.StepsLeft = a - 1
	Fn7386(m, n)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn9396(m, o)
	b = m.M
	a = m.StepsLeft
	goto j
k:
	A = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn5815(m, p, A)
	b = m.M
	a = m.StepsLeft
	goto l
m:
	g = q
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = *(*int32)(unsafe.Add(b, uint32(g)+12))
	m.StepsLeft = a - 1
	Fn1304(m, g)
	b = m.M
	a = m.StepsLeft
	if r != 0 {
		g = r
		goto u
	}
	goto c
n:
	B = *(*int32)(unsafe.Add(b, uint32(h)+20))
	*(*int32)(unsafe.Add(b, uint32(c)+160)) = B
	m.StepsLeft = a - 1
	Fn5718(m, h)
	b = m.M
	a = m.StepsLeft
	goto c
o:
	d = s
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = *(*int32)(unsafe.Add(b, uint32(d)))
	C = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if 0 < C {
		goto w
	}
x:
	m.StepsLeft = a - 1
	Fn5718(m, d)
	b = m.M
	a = m.StepsLeft
	if t != 0 {
		d = t
		goto v
	}
	goto p
w:
	i = d + 12
	u = 0
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(i)))
	m.StepsLeft = a - 1
	Fn7768(m, c, D)
	b = m.M
	a = m.StepsLeft
	v = u + 1
	E = *(*int32)(unsafe.Add(b, uint32(d)+8))
	if v < E {
		i = i + 4
		u = v
		goto y
	}
	goto x
q:
	m.StepsLeft = a - 1
	Fn9396(m, w)
	b = m.M
	a = m.StepsLeft
	goto r
s:
	m.StepsLeft = a - 1
	Fn9396(m, x)
	b = m.M
	a = m.StepsLeft
	goto t
f:
	y = *(*int32)(unsafe.Add(b, _consts[2]))
	if y == 0 {
		goto z
	}
	e = y
A:
	if e == 0 {
		f = e
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[4]))
	if J != 0 {
		f = e
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(e+328)))
	m.StepsLeft = a - 1
	Fn5715(m, K, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	L = Fn5597(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, L, l0)
	b = m.M
	a = m.StepsLeft
	goto b
z:
	m.StepsLeft = a - 1
	k = Fn11109(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(j)+12)) = k
	l = 0
	if k == l {
		f = l
		goto a
	}
	z = *(*int32)(unsafe.Add(b, uint32(k+28)))
	if z == 0 {
		f = l
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(z+12)))
	e = I
	goto A
}
func Fn1434(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, n, f, g, d, h, i, j, o, e, k, l int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	n = *(*int32)(unsafe.Add(b, uint32(c)+108))
	f = n + 280
	g = *(*int32)(unsafe.Add(b, uint32(c)+128))
	if g != 0 {
		d = g
		h = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			i = h + 32
			j = *(*int32)(unsafe.Add(b, uint32(d)+4))
			if j != 0 {
				o = *(*int32)(unsafe.Add(b, uint32(j)+8))
				e = o<<2 + i
			} else {
				e = i
			}
			k = *(*int32)(unsafe.Add(b, uint32(d)+12))
			if k != 0 {
				d = k
				h = e
				continue
			}
			break
			break
		}
		l = e
	} else {
		l = f
	}
	m.StepsLeft = a
	return l
}
func Fn1472(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1468(m, l0, q)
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
	Fn1468(m, l0, s)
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
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))))
	return base.B2i32(c == 0)
}
func Fn1536(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn1559(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, i, l, e, n, j, f, g, k, o, c, p, q, d, r int32
	h = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	i = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+20)) = h - i
	if h == i {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[20]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	goto d
e:
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if j == 0 {
		goto f
	}
	c = j
g:
	if c == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	f = Fn11109(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if k == 0 {
		d = g
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(k+12)))
	c = o
	goto g
}
func Fn1560(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn1565(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn1616(m *base.Module, l0 int32) {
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
			Fn12709(m, f)
			b = m.M
			a = m.StepsLeft
			g = *(*int32)(unsafe.Add(b, uint32(l0+28)))
			m.StepsLeft = a - 1
			Fn12709(m, g)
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
func Fn1617(m *base.Module, l0 int32) int32 {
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
func Fn1618(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, i, x, j, t, k, u, y, g, z, l, A, B, n, C, D int32
	var E, F, G, H, e, d, o, I, p, v, q, w, J, h, K, r int32
	var L, N, s, O, P, Q, R, S, T, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 0
	x = m.G0
	j = x - 16
	m.G0 = j
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == i {
		goto h
	}
	g = t
i:
	if g != 0 {
		goto j
	}
k:
	l = g
c:
	m.StepsLeft = b - 1
	A = Fn5597(m, l)
	a = m.M
	b = m.StepsLeft
	n = A
l:
	if c == 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == n {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if F&128 == 0 {
		e = c
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&31 != 30 {
		e = c
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = H
a:
	m.G0 = j + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	o = 0
	I = m.G0
	p = I - 16
	m.G0 = p
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	if v == o {
		goto m
	}
	h = v
n:
	if h != 0 {
		goto o
	}
e:
	r = h
f:
	m.StepsLeft = b - 1
	L = Fn5597(m, r)
	a = m.M
	b = m.StepsLeft
	s = L
p:
	if d == 0 {
		f = d
		goto b
	}
	if d&3 != 0 {
		f = d
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if O == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+36)))
	if Q == s {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if R&128 == 0 {
		f = d
		goto b
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&31 != 30 {
		f = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d+8)))
	f = T
b:
	m.G0 = p + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	m.StepsLeft = b
	return
q:
	B = *(*int32)(unsafe.Add(a, uint32(g+328)))
	n = B
	goto l
h:
	m.StepsLeft = b - 1
	k = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	if k == 0 {
		l = i
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if u == 0 {
		l = i
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(u+12)))
	g = y
	goto i
j:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == 0 {
		goto q
	}
	goto k
r:
	N = *(*int32)(unsafe.Add(a, uint32(h+328)))
	s = N
	goto p
m:
	m.StepsLeft = b - 1
	q = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	if q == 0 {
		r = o
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+28)))
	if w == 0 {
		r = o
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+12)))
	h = J
	goto n
o:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn1634(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1639(m *base.Module, l0 int32) int32 {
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
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	return 2
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, d int32
	b = 146
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(d)
	return 3
}
func Fn1664(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1675(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1684(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 16711935
	return base.I32_rotr(a&b, int32(8)) | base.I32_rotr(a, int32(24))&b
}
func Fn1693(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = 16711935
	*(*int32)(unsafe.Add(b, uint32(l1))) = base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
	return 4
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn1702(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 4
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 40
	d = 27685632
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[23]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var g, b, q, r, h, i, c, j, s, t, k, l, n, o, p, e int32
	var f int64
	g = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) <= 25 {
		goto b
	}
	if uint32((b-97)&255) <= 25 {
		goto c
	}
	if b == 223 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	n = 115
	o = 4
	p = 72
g:
	*(*int32)(unsafe.Add(a, uint32(l3+p))) = n
	e = o
a:
	m.StepsLeft = d
	return e
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = q + 32
	e = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = r - 32
	e = 1
	goto a
f:
	i = 47
	c = 27686800
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b != t {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	l = j
k:
	n = l
	o = 1
	p = 8
	goto g
d:
	h = g
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = s
	goto k
j:
	k = i - 1
	if k == 0 {
		e = g
		goto a
	}
	i = k
	c = c + 8
	goto h
}
func Fn1717(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[24]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 34
	d = 27688032
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[25]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var g, b, q, r, h, i, c, j, s, t, k, l, n, o, p, e int32
	var f int64
	g = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) <= 25 {
		goto b
	}
	if uint32((b-97)&255) <= 25 {
		goto c
	}
	if b == 223 {
		goto d
	}
	h = 0
e:
	if h == 0 {
		goto f
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	n = 115
	o = 4
	p = 72
g:
	*(*int32)(unsafe.Add(a, uint32(l3+p))) = n
	e = o
a:
	m.StepsLeft = d
	return e
b:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = q + 32
	e = 1
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = r - 32
	e = 1
	goto a
f:
	i = 34
	c = 27689152
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == j {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if b != t {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	l = j
k:
	n = l
	o = 1
	p = 8
	goto g
d:
	h = g
	goto e
i:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	l = s
	goto k
j:
	k = i - 1
	if k == 0 {
		e = g
		goto a
	}
	i = k
	c = c + 8
	goto h
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[26]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 33
	d = 27690272
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[27]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var c, t, g, u, l, v, w, h, x, n, y, o, p, d, q, z int32
	var A, r, s, i, j, k, b int32
	var f int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((c-65)&255) <= 25 {
		goto d
	}
	if uint32((c-97)&255) <= 25 {
		goto e
	}
	if c == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	f = 8589934593
	*(*int64)(unsafe.Add(a, uint32(l3))) = f
	*(*int32)(unsafe.Add(a, uint32(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint32(l3+60))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint32(l3+40))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = f
	*(*int64)(unsafe.Add(a, uint32(l3+8))) = 493921239155
	i = 115
	j = 4
	k = 72
b:
	*(*int32)(unsafe.Add(a, uint32(l3+k))) = i
	b = j
a:
	m.StepsLeft = e
	return b
c:
	i = 223
	j = 2
	k = 28
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = t + 32
	g = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u != 83 {
		b = g
		goto a
	}
	l = l1 + 1
	if uint32(l2) <= uint32(l) {
		b = g
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v|32 != 115 {
		b = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
e:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = w - 32
	h = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 115 {
		b = h
		goto a
	}
	n = l1 + 1
	if uint32(l2) <= uint32(n) {
		b = h
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y|32 != 115 {
		b = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3+20))) = 4294967298
	goto c
h:
	p = 33
	d = 27691392
i:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == q {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if c != A {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	s = q
l:
	i = s
	j = 1
	k = 8
	goto b
f:
	o = 1
	goto g
j:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = z
	goto l
k:
	r = p - 1
	if r == 0 {
		b = 0
		goto a
	}
	p = r
	d = d + 8
	goto i
}
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[28]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[29]))))
	return base.B2i32(c == 0)
}
func Fn1758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1760(m *base.Module) int32 {
	return 27695200
}
func Fn1762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cj = *(*int32)(unsafe.Add(a, uint32((ci^G)&255<<2)+uint32(_consts[30])))
	R = cj ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	cl = *(*int32)(unsafe.Add(a, uint32((ck^R)&255<<(uint(a4)%32))+uint32(_consts[30])))
	S = cl ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^S)&255<<2)+uint32(_consts[30])))
	T = cn ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^T)&255<<2)+uint32(_consts[30])))
	U = cp ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^U)&255<<2)+uint32(_consts[30])))
	V = cr ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^V)&255<<2)+uint32(_consts[30])))
	W = ct ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^W)&255<<2)+uint32(_consts[30])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32((a6^z)&255<<2)+uint32(_consts[30])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32((a8^H)&255<<(uint(I)%32))+uint32(_consts[30])))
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
	bb = *(*int32)(unsafe.Add(a, uint32((ba^J)&255<<2)+uint32(_consts[30])))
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
	bd = *(*int32)(unsafe.Add(a, uint32((bc^K)&255<<2)+uint32(_consts[30])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[31])))
	v = 14
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[32])))
	w = 6
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[33])))
	x = 255
	y = 2
	bi = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[34])))
	an = bf ^ (bg ^ (bh ^ bi))
	bj = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bj ^ al
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[31])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[32])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[33])))
	bn = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[34])))
	ao = bk ^ (bl ^ (bm ^ bn))
	bo = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bo ^ ak
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[31])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[32])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[33])))
	bs = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[34])))
	ap = bp ^ (bq ^ (br ^ bs))
	bt = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bt ^ ai
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[31])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[32])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[33])))
	bx = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[34])))
	aq = bu ^ (bv ^ (bw ^ bx))
	by = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = by ^ aj
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[31])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[32])))
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[33])))
	bC = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[34])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[30])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[30])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[30])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[30])))
	aD = bG ^ (bL ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bM = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[30])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[30])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[30])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[30])))
	aH = bF ^ (bP ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[30])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[30])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[30])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[30])))
	aL = bE ^ (bT ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[30])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[30])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[30])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[30])))
	aP = bD ^ (bX ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[30])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[30])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[30])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[30])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32((b2^P)&k<<(uint(i)%32))+uint32(_consts[30])))
	g = 8
	aU = b3 ^ int32(uint32(P)>>(uint(g)%32))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b5 = *(*int32)(unsafe.Add(a, uint32((b4^aU)&k<<(uint(i)%32))+uint32(_consts[30])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^aV)&k<<(uint(i)%32))+uint32(_consts[30])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&k<<(uint(i)%32))+uint32(_consts[30])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&k<<(uint(i)%32))+uint32(_consts[30])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&k<<(uint(i)%32))+uint32(_consts[30])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&k<<(uint(i)%32))+uint32(_consts[30])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	a1 = 7
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^a0)&k<<(uint(i)%32))+uint32(_consts[30])))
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
func Fn1803(m *base.Module) int32 {
	return 25340209
}
func Fn1804(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0-3) < 4294967287 {
		a = 9
	} else {
		a = 2 - l0
	}
	b = *(*int32)(unsafe.Add(c, uint32(a<<2)+uint32(_consts[35])))
	return b
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12707(m, l1*l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1806(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12710(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1900(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c & -65
	return 2
}
func Fn1902(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn1940(m *base.Module, l0 int32) int32 {
	return 80
}
func Fn1944(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
}
func Fn1948(m *base.Module, l0 int32) int32 {
	return 152
}
func Fn2004(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn2007(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn2009(m *base.Module, l0 int32) int32 {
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
func Fn2010(m *base.Module, l0 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 8589934594
	return
}
func Fn2025(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l1))) = 8589934594
	return
}
func Fn2032(m *base.Module, l0 int32) int32 {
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
func Fn2080(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, l, f, n, j, g, h, k, o, c, p, q, e, r int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = a
	return
d:
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		goto f
	}
c:
	l = m.G0
	f = l - 16
	m.G0 = f
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[20]))
	if n != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto e
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		m.StepsLeft = a - 1
		Fn5718(m, d)
		b = m.M
		a = m.StepsLeft
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = i - 1
	goto c
g:
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if j == 0 {
		goto h
	}
	c = j
i:
	if c == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
h:
	m.StepsLeft = a - 1
	g = Fn11109(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if k == 0 {
		e = h
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(k+12)))
	c = o
	goto i
}
func Fn2081(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if a == 0 {
		return 20
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	d = base.I32_div_u_s(int32(1028), c+1)
	return d + 20
}
func Fn2089(m *base.Module, l0 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l0)+356)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = 256
	return
}
func Fn2129(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn2137(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	return e
}
func Fn2160(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn2208(m *base.Module, l0 int32) int32 {
	return 64
}
func Fn2216(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2218(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2250(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[36]))
	return a
}
func Fn2378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	return b
}
func Fn2395(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	return a
}
func Fn2396(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2410(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b&63)+uint32(_consts[37]))))
	return c
}
func Fn2431(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn2443(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+144)))
	return a
}
func Fn2461(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*int16)(unsafe.Add(b, uint32(l0)+16)))
	return a
}
func Fn2464(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn2465(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+151)))
	return base.B2i32(a == 2)
}
func Fn2467(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	return a
}
func Fn2534(m *base.Module, l0 int32) int32 {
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
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))))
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
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[38]))))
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z<<3|G)+uint32(_consts[39]))))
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
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[40]))))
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
	B = W + 27706880
	C = 25260858
j:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = C
	E = aV
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[41]))))
	if E != aX {
		d = g
		goto a
	}
	d = 4
	goto a
aa:
	B = e + 27706880
	C = 25260853
	goto j
ab:
	D = 25260854
	E = A
	goto k
ac:
	B = S + 27706880
	C = 25260854
	goto j
ad:
	D = 25260855
	E = A
	goto k
ae:
	B = T + 27706880
	C = 25260855
	goto j
af:
	D = 25260856
	E = A
	goto k
ag:
	B = U + 27706880
	C = 25260856
	goto j
ah:
	D = 25260857
	E = A
	goto k
ai:
	B = V + 27706880
	C = 25260857
	goto j
aj:
	D = 25260858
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
	i = an + 27706880
	j = 25167913
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = j
	l = a4
c:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[41]))))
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
	N = af + 27706880
	O = 25222706
m:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = O
	Q = a1
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[41]))))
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
	o = ac + 27706880
	p = 25218086
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = p
	r = aY
f:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[41]))))
	if r != a0 {
		d = g
		goto a
	}
	d = 6
	goto a
aH:
	o = e + 27706880
	p = 25218080
	goto e
aI:
	q = 25218081
	r = n
	goto f
aJ:
	o = X + 27706880
	p = 25218081
	goto e
aK:
	q = 25218082
	r = n
	goto f
aL:
	o = Y + 27706880
	p = 25218082
	goto e
aM:
	q = 25218083
	r = n
	goto f
aN:
	o = Z + 27706880
	p = 25218083
	goto e
aO:
	q = 25218084
	r = n
	goto f
aP:
	o = aa + 27706880
	p = 25218084
	goto e
aQ:
	q = 25218085
	r = n
	goto f
aR:
	o = ab + 27706880
	p = 25218085
	goto e
aS:
	q = 25218086
	r = n
	goto f
aB:
	N = e + 27706880
	O = 25222703
	goto m
aC:
	P = 25222704
	Q = L
	goto n
aD:
	N = ad + 27706880
	O = 25222704
	goto m
aE:
	P = 25222705
	Q = L
	goto n
aF:
	N = ae + 27706880
	O = 25222705
	goto m
aG:
	P = 25222706
	Q = L
	goto n
al:
	i = e + 27706880
	j = 25167905
	goto b
am:
	k = 25167906
	l = h
	goto c
an:
	i = ag + 27706880
	j = 25167906
	goto b
ao:
	k = 25167907
	l = h
	goto c
ap:
	i = ah + 27706880
	j = 25167907
	goto b
aq:
	k = 25167908
	l = h
	goto c
ar:
	i = ai + 27706880
	j = 25167908
	goto b
as:
	k = 25167909
	l = h
	goto c
at:
	i = aj + 27706880
	j = 25167909
	goto b
au:
	k = 25167910
	l = h
	goto c
av:
	i = ak + 27706880
	j = 25167910
	goto b
aw:
	k = 25167911
	l = h
	goto c
ax:
	i = al + 27706880
	j = 25167911
	goto b
ay:
	k = 25167912
	l = h
	goto c
az:
	i = am + 27706880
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
	t = aA + 27706880
	u = 25234658
g:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = u
	w = ba
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[41]))))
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
	ar = aq + 27706880
	as = 25283212
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = as
	au = a7
t:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[41]))))
	if au != a9 {
		d = g
		goto a
	}
	d = 7
	goto a
a6:
	ar = e + 27706880
	as = 25283210
	goto s
a7:
	at = 25283211
	au = ao
	goto t
a8:
	ar = ap + 27706880
	as = 25283211
	goto s
a9:
	at = 25283212
	au = ao
	goto t
aT:
	t = e + 27706880
	u = 25234652
	goto g
aU:
	v = 25234653
	w = s
	goto h
aV:
	t = av + 27706880
	u = 25234653
	goto g
aW:
	v = 25234654
	w = s
	goto h
aX:
	t = aw + 27706880
	u = 25234654
	goto g
aY:
	v = 25234655
	w = s
	goto h
aZ:
	t = ax + 27706880
	u = 25234655
	goto g
a0:
	v = 25234656
	w = s
	goto h
a1:
	t = ay + 27706880
	u = 25234656
	goto g
a2:
	v = 25234657
	w = s
	goto h
a3:
	t = az + 27706880
	u = 25234657
	goto g
a4:
	v = 25234658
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
func Fn2535(m *base.Module) int32 {
	return 27706632
}
func Fn2536(m *base.Module) int32 {
	return 3055000
}
func Fn2537(m *base.Module) int32 {
	return 0
}
func Fn2543(m *base.Module, l0 int32) int64 {
	b := m.M
	var a int64
	a = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2544(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	return a
}
func Fn2545(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	return a
}
func Fn2553(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 1
	return
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	k := m.M
	var b, c, d, g, l, n, h, e, i, f, j int32
	if l1 < l3 {
		goto a
	}
	b = l3
b:
	if b != 0 {
		goto c
	}
d:
	f = 0
e:
	if f != 0 {
		goto f
	}
	j = l1 - l3
g:
	m.StepsLeft = a
	return j
a:
	b = l1
	goto b
c:
	c = l2
	d = l4
	g = b
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = int32(*(*uint8)(unsafe.Add(k, uint32(c))))
	n = int32(*(*uint8)(unsafe.Add(k, uint32(d))))
	h = l - n
	if h != 0 {
		f = h
		goto e
	}
	e = 1
	i = g - e
	if i != 0 {
		c = c + e
		d = d + e
		g = i
		goto h
	}
	goto d
f:
	j = f
	goto g
}
func Fn2580(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+81)))
	return a
}
func Fn2584(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 != 0 {
		a = -1
	} else {
		a = 255
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+72)) = a
	return 0
}
func Fn2598(m *base.Module, l0 int32, l1 int32) int32 {
	return 27709908
}
func Fn2619(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2620(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2621(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = a
	return a
}
func Fn2626(m *base.Module, l0 int32, l1 int32) int32 {
	return 27709984
}
func Fn2627(m *base.Module, l0 int32, l1 int32) int32 {
	return 27710060
}
func Fn2632(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	var c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	return 0
}
func Fn2637(m *base.Module, l0 int32) int32 {
	return 5633
}
func Fn2639(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2671(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2758(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l0
	return
}
func Fn2876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = a
	return a
}
func Fn2894(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn2904(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return base.B2i32(a == 0)
}
func Fn2906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2923(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return base.B2i32(uint32(c) <= uint32(b))
}
func Fn2926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn3023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(a)
	return 2
}
func Fn3118(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3120(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - 1
	return
}
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 1
	return 0
}
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	return base.B2i32(l1 != a)
}
func Fn3344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 169 {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
		e = c + d
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(e)
	} else {
	}
	return 0
}
func Fn3345(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3405(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if c&32 != 0 {
		d = 0
		*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(d)
		a = 2
	} else {
		a = 1
	}
	return a
}
func Fn3453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn3583(m *base.Module, l0 int32) {
	return
}
func Fn3633(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12710(m, l0-8)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3635(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	return a
}
func Fn3636(m *base.Module, l0 int32) int32 {
	return (l0 + 7) & -8
}
func Fn3637(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3638(m *base.Module, l0 int32) {
	return
}
func Fn3640(m *base.Module, l0 int32) {
	base.MemoryFill(m, int32(28481024), int32(0), int32(100))
	return
}
func Fn3646(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	return a
}
func Fn3699(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	return a & 1
}
func Fn3734(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3810(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3838(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	return
}
func Fn3840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
}
func Fn3859(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn3860(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	return d
}
func Fn3864(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+16))
	return c
}
func Fn3869(m *base.Module, l0 int32) int64 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b int32
	if l1&1 == 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	} else {
	}
	return 0
}
func Fn3902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b + 1
	return 0
}
func Fn3933(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return a
}
func Fn3935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn3940(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, e, f, c, g, h, d, i, j, o, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = l0 + 8
	f = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c != 0 {
		goto b
	}
a:
	h = 61
	m.StepsLeft = b - 1
	d = Fn12712(m, c, h)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 61
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	i = d
	j = h
d:
	m.StepsLeft = b - 1
	o = Fn3942(m, l, n, i, j)
	a = m.M
	b = m.StepsLeft
	k = o
e:
	m.StepsLeft = b
	return k
c:
	*(*int32)(unsafe.Add(a, _consts[36])) = 48
	k = 0
	goto e
b:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 60 < g {
		i = c
		j = g
		goto d
	}
	goto a
	goto a
}
func Fn3961(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&8192 != 0 {
		return int32(uint32(a)>>15) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return c
}
func Fn3966(m *base.Module, l0 int32) int32 {
	return 128
}
func Fn4022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l2 | 1 + 2
}
func Fn4071(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4143(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4186(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn4296(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn4310(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 6
	return
}
func Fn4312(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[42])) = b
	return
}
func Fn4313(m *base.Module) {
	b := m.M
	var a int32
	a = 1
	*(*uint8)(unsafe.Add(b, _consts[43])) = uint8(a)
	return
}
func Fn4314(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[44]))
	if a != 0 {
		b = a
	} else {
		b = 28490624
	}
	return b
}
func Fn4315(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[45]))
	return a
}
func Fn4324(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn4326(m *base.Module, l0 int32) {
	return
}
func Fn4337(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[46]))
	return a
}
func Fn4338(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[44]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4339(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[45]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4343(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[47])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn4371(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return base.B2i32(a&8223 == 8194)
}
func Fn4372(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+91))))
	return a
}
func Fn4486(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4487(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn4534(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn4545(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4551(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn4570(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return base.B2i32(a&-2 == 27747200)
}
func Fn4572(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	return a & 16777215
}
func Fn4573(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+71))))
	return a & 1
}
func Fn4587(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	c = *(*int32)(unsafe.Add(a, uint32(b&16777215<<4)+uint32(_consts[48])))
	return base.B2i32(c == 0)
}
func Fn4594(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[49]))
	return a
}
func Fn4596(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+72)))
	return a & 1
}
func Fn4610(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[49]))
	if b == l0 {
		return 25360892
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c
}
func Fn4624(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 127 {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+uint32(_consts[50]))))
		a = b
	} else {
		a = l0
	}
	return a
}
func Fn4625(m *base.Module) int32 {
	return 0
}
func Fn4626(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[51]))
	return a
}
func Fn4627(m *base.Module) int32 {
	return 1
}
func Fn4628(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[52]))
	return a
}
func Fn4629(m *base.Module) int32 {
	return 2
}
func Fn4632(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[53]))
	return a
}
func Fn4653(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4811(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 10
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn4824(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4825(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[54]))))
	return int32(uint32(a)>>3) & 1
}
func Fn4826(m *base.Module) {
	return
}
func Fn4841(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[2]))
	if a == 0 {
	} else {
	}
	return
}
func Fn4859(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[55]))
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	return d
}
func Fn4873(m *base.Module, l0 int32) int32 {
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
	e = Fn11109(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	g = *(*int32)(unsafe.Add(b, uint32(e+28)))
	h = *(*int32)(unsafe.Add(b, uint32(g+244)))
	m.G0 = c + d
	m.StepsLeft = a
	return h
}
func Fn4875(m *base.Module, l0 int32) int32 {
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
	d = Fn11109(m)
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
func Fn4929(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn5013(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5026(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l1+8)))
	if b != 2 {
		a = l1
	} else {
		a = 0
	}
	return a
}
func Fn5039(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5043(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn5045(m *base.Module, l0 int32) int32 {
	return 8
}
func Fn5047(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn5057(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[56]))
	return base.B2i32(int32(uint32(a)>>(uint(l0)%32))&1 == 0)
}
func Fn5074(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn9970(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5078(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[57])) = l0
	return
}
func Fn5082(m *base.Module) {
	a := m.M
	switch int32(-3) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[36])) = 28
	default:
		*(*int32)(unsafe.Add(a, _consts[58])) = 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5123(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5152(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d-b)))
	return base.B2i32(e == 2)
}
func Fn5205(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[59]))
	return base.B2i32(l0 == a)
}
func Fn5223(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn9970(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5287(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn11109(m)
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
func Fn5315(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[36]))
	return a
}
func Fn5316(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = l0
	return
}
func Fn5317(m *base.Module) int32 {
	return 28745588
}
func Fn5323(m *base.Module, l0 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn5392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, k, l, r, n, g, c, o, h, i, j, d, p, e, f int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = 4
	l = *(*int32)(unsafe.Add(a, uint32(q+k)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(r+k)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if c == 0 {
		e = g
		f = c
		goto a
	}
	if g != c {
		e = g
		f = c
		goto a
	}
	o = 1
	h = l + o
	i = n + o
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if d == 0 {
		e = j
		f = d
		goto a
	}
	p = 1
	if j == d {
		h = h + p
		i = i + p
		goto b
	}
	e = j
	f = d
a:
	m.StepsLeft = b
	return f - e
}
func Fn5416(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l0
}
func Fn5434(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(a == 47)
}
func Fn5527(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5528(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5535(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5536(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 52
	return -1
}
func Fn5573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn5580(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 52
	return -1
}
func Fn5581(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn5583(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	return -1
}
func Fn5608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+1404))) = l1
	return
}
func Fn5612(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	return c
}
func Fn5631(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b&-2)))
	return c
}
func Fn5642(m *base.Module, l0 int32) int32 {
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
		g = 25320241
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
	a = 25226874
a:
	return a
c:
	a = g
	goto a
D:
	j = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[60])))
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
	f = 25328186
G:
	a = f
	goto a
B:
	a = 25321087
	goto a
C:
	a = 25326741
	goto a
A:
	a = 25308626
	goto a
z:
	a = 25313114
	goto a
y:
	a = 25318955
	goto a
x:
	a = 25315628
	goto a
w:
	a = 25315858
	goto a
v:
	a = 25319845
	goto a
u:
	a = 25319476
	goto a
t:
	a = 25316222
	goto a
s:
	a = 25316948
	goto a
r:
	a = 25304613
	goto a
q:
	a = 25317710
	goto a
o:
	a = 25320795
	goto a
n:
	a = 25315637
	goto a
m:
	a = 25307589
	goto a
l:
	a = 25317678
	goto a
k:
	a = 25304323
	goto a
j:
	a = 25312797
	goto a
i:
	a = 25318090
	goto a
h:
	a = 25307729
	goto a
g:
	a = 25320718
	goto a
f:
	a = 25308570
	goto a
e:
	a = 25307713
	goto a
E:
	a = 25328186
	goto a
F:
	f = e
	goto G
}
func Fn5659(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, a, b int32
	d = *(*int32)(unsafe.Add(c, uint32(l1)))
	a = *(*int32)(unsafe.Add(c, uint32(d+44)))
	if uint32(l0) < uint32(a) {
		b = -1
	} else {
		b = base.B2i32(uint32(a+65536) <= uint32(l0))
	}
	return b
}
func Fn5749(m *base.Module) int32 {
	return 1
}
func Fn5758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = Fn5597(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn5759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = Fn5597(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
	A = Fn5597(m, j)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	u = *(*int32)(unsafe.Add(a, _consts[2]))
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
	K = Fn5597(m, p)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	i = Fn11109(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
	o = Fn11109(m)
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
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if J == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn5763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = Fn5597(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn5764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = Fn5597(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5784(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	a = l0 + 16
	b = int32(*(*uint16)(unsafe.Add(c, uint32(a))))
	d = b | 8
	*(*uint16)(unsafe.Add(c, uint32(a))) = uint16(d)
	return b << 28 >> 31 & 6
}
func Fn5801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[61])) = l1
	*(*int32)(unsafe.Add(a, _consts[62])) = l0
	return
}
func Fn5816(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12710(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5820(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12707(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5821(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12707(m, b)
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
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn5904(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = Fn5597(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5905(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b&31 == 30 {
		a = 4
	} else {
		a = 0
	}
	return a
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		Fn10001(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l1 == 0 {
		m.StepsLeft = a - 1
		Fn5815(m, l0, 80)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5954(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, g, d int32
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if e&128 != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0+36)))
		c = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
		if 5 <= uint32(c) {
			g = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[21])))
			d = g << 2
		} else {
			d = 0
		}
		m.StepsLeft = a - 1
		Fn5815(m, f, int32(int64(d)+int64(int32(12)<<(uint(c)%32))))
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6003(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn6025(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 7 >> 31 & 6
}
func Fn6032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = l2
		a = 0
	} else {
		a = 1
	}
	return a
}
func Fn6041(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[63]))
	return a
}
func Fn6049(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn6093(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn6119(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	return 1
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn6184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn6190(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0&1 != 0 {
		return int32(uint32(l0) >> 17)
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn6204(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	return
}
func Fn6209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5815(m, l0, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn6257(m *base.Module, l0 int32) {
	return
}
func Fn6258(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn6345(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn6378(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[64]))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn6408(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, d, r, c, s, t, u, v, j, w, x, f, y, k, z, g int32
	var A, B, l, e, C, D, n, E, F, o, p, h, G, H, i int32
	q = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn6422(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, e, k, l, n, f, g, o, p, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	if j == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[65])) = l0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	if f == 0 {
		goto e
	}
	h = f
f:
	*(*int32)(unsafe.Add(a, uint32(h+300))) = l0
	goto c
a:
	m.StepsLeft = b - 1
	d = Fn11109(m)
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
	g = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	o = *(*int32)(unsafe.Add(a, uint32(g+28)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	h = p
	goto f
}
func Fn6474(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	return c
}
func Fn6497(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c+42))))
	if d != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn6504(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	a = 1
	return d<<(uint(a)%32) | a
}
func Fn6511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c+20)))
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = 1
	return e<<(uint(b)%32) | b
}
func Fn6516(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn6520(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6589(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn6708(m *base.Module, l0 int32) {
	return
}
func Fn6746(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 5 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[66])))
		a = b
	} else {
		a = -1
	}
	return a
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2+l1<<2))) = l0
	return 0
}
func Fn6794(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var k, d, l, f, n, i, g, h, j, o, c, p, q, e, r int32
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+96))))
	if k == 1 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = *(*int32)(unsafe.Add(b, uint32(l0+88)))
	l = m.G0
	f = l - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[20]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto f
	}
	c = i
g:
	if c == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, r, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
	o = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = o
	goto g
}
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn7029(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5815(m, l0, 72)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7030(m *base.Module, l0 int32) int32 {
	return 72
}
func Fn7102(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, _consts[67])))
	return base.I32_extend16_s(a<<8) >> 14
}
func Fn7127(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	return c
}
func Fn7132(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if b == 0 {
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	return d
}
func Fn7140(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn7154(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[68]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[21])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5815(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5815(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7205(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 28745296
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	return c
}
func Fn7219(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, e, i, j, d, k, f, l int32
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == 0 {
		b = *(*int32)(unsafe.Add(a, _consts[20]))
		h = *(*int32)(unsafe.Add(a, uint32(b+184)))
		e = *(*int32)(unsafe.Add(a, uint32(b+44)))
		if h != e {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b+188)))
			j = *(*int32)(unsafe.Add(a, uint32(b+48)))
			if i != j {
			} else {
				m.StepsLeft = c - 1
				Fn10068(m, b, e)
				a = m.M
				c = m.StepsLeft
			}
		}
		d = b + 48
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		f = k - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = f
		*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
		l = *(*int32)(unsafe.Add(a, uint32(d)))
		if l == 0 {
			*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
			m.StepsLeft = c - 1
			Fn10050(m, b+40)
			a = m.M
			c = m.StepsLeft
		} else {
		}
	} else {
	}
	m.StepsLeft = c
	return 2
}
func Fn7234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return 0
}
func Fn7285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5815(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn7286(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[21])))
		c = d << 2
	} else {
		c = 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return int32(int64(int32(12)<<(uint(a)%32))+int64(c)) + 24 + e<<4
}
func Fn7374(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, g, l, h, i, n, o, e, p, f, q, j int32
	c = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 5 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c+20)))
		g = int32(int64(k) + int64(int32(12)<<(uint(d)%32)))
		if g == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[21])))
			h = l << 2
			if h == 0 {
			} else {
				base.MemoryFill(m, g, int32(0), h)
			}
		}
	}
	i = c + 3
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	o = n + 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(o)
	e = *(*int32)(unsafe.Add(a, _consts[70]))
	p = *(*int32)(unsafe.Add(a, uint32(e+20)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(f) {
		q = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[21])))
		j = q << 2
	} else {
		j = 0
	}
	m.StepsLeft = b - 1
	Fn5815(m, p, int32(int64(j)+int64(int32(12)<<(uint(f)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5815(m, e, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[70])) = 0
	m.StepsLeft = b
	return
}
func Fn7379(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 111 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[71])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn7384(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn7386(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	m.StepsLeft = a - 1
	Fn7387(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn7389(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = c&-32513 | l1<<8&32512
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn7405(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, f, j, u, g, k, l, v, n, o, p, h, i, q, w, r int32
	var b, d, s, t int32
	if l0&1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&16384 == 0 {
		goto f
	}
	g = 1
	k = e & 16744448
	if k == 0 {
		b = g
		goto a
	}
	l = l0 + 12
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto g
	}
	d = 0
b:
	s = base.B2i32(d != 0)
h:
	if s != 0 {
		goto i
	}
	t = 0
j:
	m.StepsLeft = c
	return t
e:
	s = base.B2i32(l0 == 1)
	goto h
a:
	d = b
	goto b
c:
	b = 1
	goto a
d:
	i = h<<2 + p - 4
	q = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		goto l
	}
	r = q - 1
	if r != 0 {
		i = i - 4
		q = r
		goto k
	}
	goto c
g:
	if k == 32768 {
		b = g
		goto a
	}
	o = int32(uint32(e)>>15) & 511
	if o == 0 {
		b = g
		goto a
	}
	p = l
	h = o
	goto d
m:
	n = 1
	if f != n {
		p = j
		h = f
		goto d
	}
	b = n
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto m
	}
	d = 0
	goto b
l:
	d = 0
	goto b
i:
	t = 6
	goto j
}
func Fn7490(m *base.Module, l0 int32) int32 {
	var a int32
	a = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(l0)))
	return a - base.B2i32(uint32(l0) < uint32(a*a))
}
func Fn7497(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn7545(m *base.Module, l0 int32) int32 {
	c := m.M
	var a float64
	var b int32
	a = *(*float64)(unsafe.Add(c, uint32(l0+12)))
	if base.F64_ne(a, a) != 0 {
		b = 6
	} else {
		b = 0
	}
	return b
}
func Fn7557(m *base.Module, l0 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn7564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, d, h, e int32
	if l1&1 != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c&16384 == 0 {
		goto c
	}
	if c&16744448 == 0 {
		goto a
	}
	d = l1 + 12
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&1 != 0 {
		e = 0
		goto e
	}
a:
	e = 6
e:
	return e
b:
	if l1&2 != 0 {
		goto f
	}
	b = 6
g:
	return b
f:
	b = 0
	goto g
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	d = g
	goto d
}
func Fn7565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, b int32
	if l1&1 != 0 {
		goto b
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d&16384 == c {
		goto c
	}
	if d&16744448 == 0 {
		goto d
	}
	e = l1 + 12
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	b = (c - h&1) & 6
a:
	return b
b:
	return l1 << 30 >> 31 & 6
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	e = g
	goto e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	b = 0
	goto a
}
func Fn7569(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, f, j, u, g, k, l, v, n, o, p, h, i, q, w, r int32
	var b, d, s, t int32
	if l1&1 != 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e&16384 == 0 {
		goto f
	}
	g = 1
	k = e & 16744448
	if k == 0 {
		b = g
		goto a
	}
	l = l1 + 12
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if v == 0 {
		goto g
	}
	d = 0
b:
	s = base.B2i32(d != 0)
h:
	if s != 0 {
		goto i
	}
	t = 0
j:
	m.StepsLeft = c
	return t
e:
	s = base.B2i32(l1 == 1)
	goto h
a:
	d = b
	goto b
c:
	b = 1
	goto a
d:
	i = h<<2 + p - 4
	q = h
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if w != 0 {
		goto l
	}
	r = q - 1
	if r != 0 {
		i = i - 4
		q = r
		goto k
	}
	goto c
g:
	if k == 32768 {
		b = g
		goto a
	}
	o = int32(uint32(e)>>15) & 511
	if o == 0 {
		b = g
		goto a
	}
	p = l
	h = o
	goto d
m:
	n = 1
	if f != n {
		p = j
		h = f
		goto d
	}
	b = n
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if f == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u == 0 {
		goto m
	}
	d = 0
	goto b
l:
	d = 0
	goto b
i:
	t = 6
	goto j
}
func Fn7578(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+12)))
	if base.F64_eq(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7579(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+12)))
	if base.F64_gt(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7580(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b float64
	var a int32
	b = *(*float64)(unsafe.Add(c, uint32(l1+12)))
	if base.F64_lt(b, float64(0)) != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7581(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn9970(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7589(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7590(m *base.Module, l0 int32) int32 {
	var a int32
	if l0&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if l2&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 3
}
func Fn7619(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[72]))
	return a
}
func Fn7620(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[73]))
	return a
}
func Fn7621(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[74]))
	return a
}
func Fn7622(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn7669(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7670(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7674(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn7677(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7688(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7689(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn7690(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7691(m *base.Module, l0 int32) int32 {
	return 6
}
func Fn7709(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b&8223 == 8194 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7713(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn7714(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7747(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		m.StepsLeft = a - 1
		Fn5815(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7748(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a << 2
}
func Fn7768(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, h, t, o, i, j, p, u, c, v, w, f, x, y, k int32
	var z, q, l, n, r, A, d, B, C, g, D int32
	if l1 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	s = m.G0
	h = s - 16
	m.G0 = h
	if e == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if t != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12709(m, e)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = h + 16
	y = m.G0
	k = y - 16
	m.G0 = k
	if l1 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	if z != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12709(m, l1)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o == 0 {
		goto i
	}
	c = o
j:
	if c == 0 {
		f = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v != 0 {
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn5715(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn5597(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5715(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	m.StepsLeft = b - 1
	i = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	j = 0
	if i == j {
		f = j
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if p == 0 {
		f = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+12)))
	c = u
	goto j
h:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == 0 {
		goto k
	}
	d = q
l:
	if d == 0 {
		g = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B != 0 {
		g = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5715(m, C, l1)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn5597(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5715(m, D, l1)
	a = m.M
	b = m.StepsLeft
	goto d
k:
	m.StepsLeft = b - 1
	l = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	n = 0
	if l == n {
		g = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if r == 0 {
		g = n
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+12)))
	d = A
	goto l
}
func Fn7979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	*(*int32)(unsafe.Add(b, uint32(l0+236))) = l1
	if l2 != 0 {
		a = 0
	} else {
		a = 2
	}
	*(*int32)(unsafe.Add(b, uint32(l0+260))) = a
	return l0
}
func Fn7993(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d int32
	a = l0 + 256
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	d = c | 16
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(d)
	return
}
func Fn7995(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+156)))
	return a
}
func Fn7996(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0+240))))
	return int32(uint32(a)>>7) & 1
}
func Fn8059(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5815(m, l0, 28)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8060(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn8063(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-3904) < 144)
}
func Fn8089(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn9970(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8102(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn8116(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c == 3829 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		a = d
	} else {
		a = 0
	}
	return a
}
func Fn8128(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8196(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn8211(m *base.Module) {
	return
}
func Fn8238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return b - c
}
func Fn8239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8281(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8298(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8299(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8300(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8301(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8308(m *base.Module) {
	return
}
func Fn8309(m *base.Module) {
	return
}
func Fn8312(m *base.Module, l0 int32) int32 {
	return 96
}
func Fn8336(m *base.Module) int32 {
	b := m.M
	var a int32
	a = 28472664
	*(*int32)(unsafe.Add(b, _consts[2])) = a
	return a
}
func Fn8350(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	return
}
func Fn8351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c - 1
	return
}
func Fn8366(m *base.Module, l0 int32) int32 {
	return l0 + 36
}
func Fn8380(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn8456(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+256)))
	return c
}
func Fn8457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+260)))
	return c
}
func Fn8458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	d = *(*int32)(unsafe.Add(b, uint32(c+264)))
	if d == 3 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn8460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+256)))
	return c
}
func Fn8468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn8471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+80)))
	return c
}
func Fn8492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	if c == 0 {
		h = 0
	} else {
		d = 0
		e = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = d + 28
			g = *(*int32)(unsafe.Add(b, uint32(e+16)))
			if g != 0 {
				d = f
				e = g
				continue
			}
			break
			break
		}
		h = f
	}
	i = *(*int32)(unsafe.Add(b, uint32(l2)))
	*(*int32)(unsafe.Add(b, uint32(l2))) = h + i + 20
	m.StepsLeft = a
	return 0
}
func Fn8493(m *base.Module, l0 int32) {
	return
}
func Fn8497(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[21])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5815(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5815(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5815(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8498(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 4
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[21])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 28
}
func Fn8516(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, _consts[75]))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[20]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
func Fn8522(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn8527(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[76]))
	return a + l0
}
func Fn8528(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, j, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, k, K, L, N, b, az, O, aA, P int64
	var aB, Q, aC, R, aD, S, aE, T, aF, l, U, f, V, W, g, X int64
	var d, Y, Z, h, aa, ab, ac, ad, i, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, c, n, ay int32
	o = *(*int64)(unsafe.Add(a, _consts[77]))
	p = o ^ 7816392313619706465
	q = o ^ 8317987319222330741
	ax = l1 & -8
	c = l0 + ax
	r = *(*int64)(unsafe.Add(a, _consts[78]))
	s = r ^ 8387220255154660723
	t = r ^ 7237128888997146477
	if ax != 0 {
		goto g
	}
	k = t
	K = p
	L = q
	N = s
h:
	b = base.I64_extend_i32_u(l1) << 56
	switch l1&7 - 1 {
	case 0:
		T = b
		goto a
	case 1:
		S = b
		goto b
	case 2:
		R = b
		goto c
	case 3:
		Q = b
		goto d
	case 4:
		P = b
		goto e
	case 5:
		O = b
		goto f
	case 6:
		goto i
	default:
		l = b
	}
j:
	U = l ^ N
	f = 16
	V = K + U
	W = base.I64_rotl(U, f) ^ V
	g = 21
	X = k + L
	d = 32
	Y = W + base.I64_rotl(X, d)
	Z = base.I64_rotl(W, g) ^ Y
	h = 13
	aa = X ^ base.I64_rotl(k, h)
	ab = V + aa
	ac = base.I64_rotl(ab, d) ^ 255 + Z
	ad = base.I64_rotl(Z, f) ^ ac
	i = 17
	ae = ab ^ base.I64_rotl(aa, i)
	af = ae + (l ^ Y)
	ag = base.I64_rotl(af, d) + ad
	ah = base.I64_rotl(ad, g) ^ ag
	ai = af ^ base.I64_rotl(ae, h)
	aj = ai + ac
	ak = base.I64_rotl(aj, d) + ah
	al = base.I64_rotl(ah, f) ^ ak
	am = base.I64_rotl(ai, i) ^ aj
	an = am + ag
	ao = base.I64_rotl(an, d) + al
	ap = base.I64_rotl(al, g) ^ ao
	aq = base.I64_rotl(am, h) ^ an
	ar = aq + ak
	as = base.I64_rotl(ar, d) + ap
	at = base.I64_rotl(aq, i) ^ ar
	au = base.I64_rotl(at, h) ^ (at + ao)
	av = au + as
	aw = base.I64_rotl(base.I64_rotl(ap, f)^as, g) ^ base.I64_rotl(au, i) ^ base.I64_rotl(av, d) ^ av
	m.StepsLeft = e
	return base.I32_wrap_i64(int64(uint64(aw)>>32) ^ aw)
g:
	n = l0
	j = t
	u = p
	v = q
	w = s
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	x = *(*int64)(unsafe.Add(a, uint32(n)))
	y = x ^ w
	z = y + u
	A = j + v
	B = A ^ base.I64_rotl(j, int64(13))
	C = z + B
	D = C ^ base.I64_rotl(B, int64(17))
	E = base.I64_rotl(y, int64(16)) ^ z
	F = 32
	G = E + base.I64_rotl(A, F)
	H = base.I64_rotl(E, int64(21)) ^ G
	I = base.I64_rotl(C, F)
	J = x ^ G
	ay = n + 8
	if ay != c {
		n = ay
		j = D
		u = I
		v = J
		w = H
		goto k
	}
	k = D
	K = I
	L = J
	N = H
	goto h
a:
	aF = int64(*(*uint8)(unsafe.Add(a, uint32(c))))
	l = T | aF
	goto j
b:
	aE = int64(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	T = aE<<8 | S
	goto a
c:
	aD = int64(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	S = aD<<16 | R
	goto b
d:
	aC = int64(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	R = aC<<24 | Q
	goto c
e:
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	Q = aB<<32 | P
	goto d
f:
	aA = int64(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	P = aA<<40 | O
	goto e
i:
	az = int64(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	O = az<<48 | b
	goto f
}
func Fn8559(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8561(m *base.Module, l0 int32) int32 {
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
func Fn8563(m *base.Module, l0 int32) int32 {
	return 2508
}
func Fn8598(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		if l0&3 != 0 {
			b = a
		} else {
			c = *(*int32)(unsafe.Add(d, uint32(l0)))
			b = c >> 31 & 6
		}
	}
	return b
}
func Fn8678(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8679(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8680(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8681(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8705(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8712(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8735(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[20]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[4]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
func Fn8741(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	if l0 == 0 {
	} else {
		if l0&3 != 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = b & -4097
		}
	}
	return
}
func Fn8742(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if l0 != 2 {
		b = *(*int32)(unsafe.Add(c, uint32(l0+28)))
		a = b
	} else {
		a = -1
	}
	return a
}
func Fn8871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8877(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn8921(m *base.Module) int32 {
	return 0
}
func Fn8922(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[79])) = l0
	return 0
}
func Fn8937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -2
}
func Fn8938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) < uint32(l1) {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b == 10 {
		a = 1
		goto c
	}
	goto a
	goto a
}
func Fn8940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return a
}
func Fn8942(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 255 < uint32(l0) {
		a = -400
	} else {
		a = 1
	}
	return a
}
func Fn8943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = l0
	if uint32(a) <= 255 {
		*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(a)
		b = 1
	} else {
		b = -400
	}
	return b
}
func Fn8944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l1
}
func Fn8945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn8950(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if uint32(l0) < 65536 {
		a = 2
	} else {
		a = -401
	}
	if uint32(l0) < 256 {
		b = 1
	} else {
		b = a
	}
	return b
}
func Fn8968(m *base.Module, l0 int32) {
	b := m.M
	var a int64
	a = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a
	*(*int64)(unsafe.Add(b, uint32(l0))) = a
	return
}
func Fn8984(m *base.Module, l0 int32) {
	return
}
func Fn8985(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[80])) = l0
	return
}
func Fn8986(m *base.Module, l0 int32) {
	return
}
func Fn8990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn12710(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	m.StepsLeft = a - 1
	Fn12710(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12710(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12710(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn8994(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a+12)))
	return c
}
func Fn9002(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn12710(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn12710(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l2
	return
}
func Fn9058(m *base.Module) {
	return
}
func Fn9066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, e, f, i, b, g int32
	h = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[55]))
		*(*int32)(unsafe.Add(a, uint32(h-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = i
		}
	}
	if l0&-3 != 0 {
		g = 6
	} else {
		g = l0
	}
	*(*int32)(unsafe.Add(a, uint32(b+312))) = g
	return
}
func Fn9069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[55]))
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
func Fn9072(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	return c
}
func Fn9101(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn9102(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn9139(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3750763034362895579
	return
}
func Fn9141(m *base.Module, l0 int32) int64 {
	d := m.M
	var a, b, c int64
	a = 1
	b = *(*int64)(unsafe.Add(d, uint32(l0)))
	if uint64(b) <= uint64(a) {
		c = a
	} else {
		c = b
	}
	return c
}
func Fn9146(m *base.Module, l0 int32) int32 {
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
func Fn9147(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7387(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5718(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9161(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 2
	*(*int32)(unsafe.Add(b, uint32(l0+244))) = a
	return a
}
func Fn9197(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn9198(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn9217(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn9295(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(8) << (uint(c) % 32)
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[21])))
		e = int32(int64(f<<2) + int64(d))
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn5815(m, g, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9296(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[21])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b)+int64(int32(8)<<(uint(a)%32))) - 24
}
func Fn9298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = Fn5597(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn9306(m *base.Module) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[81]))
	d = *(*int32)(unsafe.Add(b, _consts[82]))
	if d != 0 {
		a = c
	} else {
		a = 0
	}
	return a
}
func Fn9307(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[83]))
	return a
}
func Fn9330(m *base.Module) {
	return
}
func Fn9335(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[81]))
	d = *(*int32)(unsafe.Add(b, _consts[82]))
	if d != 0 {
		a = c << 4
	} else {
		a = 0
	}
	return a
}
func Fn9336(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[84])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn9337(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[84])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn9342(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[85]))
	return a
}
func Fn9349(m *base.Module) {
	a := m.M
	var c, d, b int32
	_ = c
	switch int32(-7) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[36])) = 28
		b = 4433
	default:
		c = 8
		d = *(*int32)(unsafe.Add(a, _consts[86]))
		*(*int32)(unsafe.Add(a, _consts[86])) = 4426
		b = d
	}
	if b == 4425 {
		switch int32(-7) {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[36])) = 28
		default:
			*(*int32)(unsafe.Add(a, _consts[86])) = 0
		}
	} else {
	}
	return
}
func Fn9361(m *base.Module, l0 int32) {
	return
}
func Fn9365(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9386(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9429(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn9432(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn9433(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn9441(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9460(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9461(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var a9, o, ba, p, bb, R, q, bc, z, f, S, T, U, V, A, W int32
	var X, Y, B, Z, aa, bd, j, c, g, ab, d, ac, r, ad, ae, C int32
	var D, af, s, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, E, be, av, bf, aw, bg, ax, k, F, ay, G, t, u, v int32
	var az, aA, aB, aC, aD, H, I, J, K, w, aE, aF, aG, L, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, N, h, x, e int32
	var O, aV, bh, l, bi, aW, bj, aX, bk, aY, P, aZ, i, n, y, a0 int32
	var bl, a1, bm, a2, bn, a3, Q, a4, a5, a6, a7, a8 int32
	_ = bh
	if l0&3 == 0 {
		f = l0
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if a9 == 0 {
		goto l
	}
	o = l0 + 1
	if o&3 == 0 {
		f = o
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ba == 0 {
		j = o
		goto b
	}
	p = l0 + 2
	if p&3 == 0 {
		f = p
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if bb == 0 {
		j = p
		goto b
	}
	R = 3
	q = l0 + R
	if q&R == 0 {
		f = q
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bc == 0 {
		j = q
		goto b
	}
	z = l0 + 4
	if z&3 != 0 {
		j = z
		goto b
	}
	f = z
a:
	S = f - 5
	T = f - 4
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	A = T + U
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = A
		goto m
	}
	Y = V
	B = A
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bd != 0 {
		Y = aa
		B = B + Z
		goto n
	}
	j = aa
b:
	c = j - l0
o:
	g = -2128831035
	ab = 0
	if uint32(c) < 4 {
		goto p
	}
	d = l0 & 3
	switch d - 1 {
	case 0:
		goto q
	case 1:
		av = ab
		goto d
	case 2:
		aw = ab
		goto e
	default:
	}
	ac = 4
	r = c - ac
	if r&ac != 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = int32(uint32(ad*-862048943)>>15) | ad*1520566272 ^ g
	C = l0 + 4
	D = int32(uint32(ae*461845907)>>21) | ae*967612416
	af = r
s:
	if uint32(r) < 4 {
		i = C
		n = D
		y = r
		goto c
	}
	s = C
	ag = D
	ah = af
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aj = -862048943
	ak = 15
	al = 1520566272
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	an = int32(uint32(am*aj)>>(uint(ak)%32)) | am*al ^ ag
	ao = 461845907
	ap = 21
	aq = 967612416
	ar = int32(uint32(ai*aj)>>(uint(ak)%32)) | ai*al ^ (int32(uint32(an*ao)>>(uint(ap)%32)) | an*aq)
	as = int32(uint32(ar*ao)>>(uint(ap)%32)) | ar*aq
	at = 8
	au = s + at
	E = ah - at
	if 3 < uint32(E) {
		s = au
		ag = as
		ah = E
		goto t
	}
	i = au
	n = as
	y = E
c:
	a0 = 0
	switch y - 1 {
	case 0:
		a2 = a0
		goto f
	case 1:
		a1 = a0
		goto g
	case 2:
		goto u
	default:
		a4 = n
	}
v:
	a5 = c ^ a4
	a6 = 16
	a7 = (int32(uint32(a5)>>(uint(a6)%32)) ^ a5) * -2048144789
	a8 = (int32(uint32(a7)>>13) ^ a7) * -1028477387
	m.StepsLeft = b
	return int32(uint32(a8)>>(uint(a6)%32)) ^ a8
l:
	c = 0
	goto o
h:
	a4 = (a3 ^ Q - base.I32_rotl(Q, int32(7))) * 461845907
	goto v
p:
	i = l0
	n = g
	y = c
	goto c
e:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ax = 3
	k = d << (uint(ax) % 32)
	F = (aw | bg) << (uint(k) % 32)
	ay = 4
	G = ay - d
	t = G << (uint(ax) % 32)
	u = l0 + G
	v = c - G
	if uint32(v) < uint32(ay) {
		h = u
		x = g
		e = v
		O = F
		goto i
	}
	az = c + d
	if az&4 == 0 {
		goto w
	}
	H = u
	I = g
	J = v
	K = F
x:
	if az&-4 == 8 {
		h = H
		x = I
		e = J
		O = K
		goto i
	}
	w = H
	aE = I
	aF = J
	aG = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = int32(int64(L<<(uint(t)%32)) | int64(int32(uint32(aH)>>(uint(k)%32))))
	aJ = -862048943
	aK = 15
	aL = 1520566272
	aM = int32(int64(int32(uint32(aG)>>(uint(k)%32))) | int64(aH<<(uint(t)%32)))
	aN = int32(uint32(aM*aJ)>>(uint(aK)%32)) | aM*aL ^ aE
	aO = 461845907
	aP = 21
	aQ = 967612416
	aR = int32(uint32(aI*aJ)>>(uint(aK)%32)) | aI*aL ^ (int32(uint32(aN*aO)>>(uint(aP)%32)) | aN*aQ)
	aS = int32(uint32(aR*aO)>>(uint(aP)%32)) | aR*aQ
	aT = 8
	aU = w + aT
	N = aF - aT
	if 3 < uint32(N) {
		w = aU
		aE = aS
		aF = N
		aG = L
		goto y
	}
	h = aU
	x = aS
	e = N
	O = L
i:
	aV = 0
	bh = base.B2i32(uint32(e) < uint32(d))
	if uint32(e) < uint32(d) {
		goto z
	}
	l = d
A:
	switch l - 1 {
	case 0:
		aX = aV
		goto j
	case 1:
		aW = aV
		goto k
	case 2:
		goto B
	default:
		aY = l
	}
C:
	P = int32(int64(aY<<(uint(t)%32)) | int64(int32(uint32(O)>>(uint(k)%32))))
	if uint32(e) < uint32(d) {
		a3 = x
		Q = P
		goto h
	}
	aZ = P*1520566272 | int32(uint32(P*-862048943)>>15) ^ x
	i = h + l
	n = int32(uint32(aZ*461845907)>>21) | aZ*967612416
	y = e - l
	goto c
d:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	aw = bf<<8 | av
	goto e
q:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	av = be << 16
	goto d
r:
	C = l0
	D = g
	af = c
	goto s
w:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = int32(int64(int32(uint32(F)>>(uint(k)%32))) | int64(aA<<(uint(t)%32)))
	aC = int32(uint32(aB*-862048943)>>15) | aB*1520566272 ^ g
	aD = 4
	H = u + aD
	I = int32(uint32(aC*461845907)>>21) | aC*967612416
	J = v - aD
	K = aA
	goto x
z:
	l = e
	goto A
j:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	aY = aX | bk
	goto C
k:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	aX = bj<<8 | aW
	goto j
B:
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	aW = bi << 16
	goto k
f:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	a3 = n
	Q = a2 | bn
	goto h
g:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	a2 = bm<<8 | a1
	goto f
u:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	a1 = bl << 16
	goto g
}
func Fn9471(m *base.Module, l0 int32) {
	return
}
func Fn9472(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5815(m, c, d<<3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9473(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a<<3 + 20
}
func Fn9482(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5815(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9499(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[87]))
	return base.B2i32(l0 == a)
}
func Fn9695(m *base.Module, l0 int32) int32 {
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
func Fn9875(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
		m.StepsLeft = a - 1
		Fn5815(m, c, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var i, d, l, f, n, j, g, h, k, o, c, p, q, e, r int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	if i&1 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 2
c:
	d = i & -2
	l = m.G0
	f = l - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[20]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	j = *(*int32)(unsafe.Add(b, _consts[2]))
	if j == 0 {
		goto f
	}
	c = j
g:
	if c == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, r, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn11109(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(f)+12)) = g
	h = 0
	if g == h {
		e = h
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(g+28)))
	if k == 0 {
		e = h
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(k+12)))
	c = o
	goto g
}
func Fn9965(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[88]))
	return base.B2i32(l0 == a)
}
func Fn9977(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[89]))
	return a - 1
}
func Fn9978(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 10) & base.B2i32(174 < uint32(l0))
}
func Fn9979(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 12) & base.B2i32(174 < uint32(l0))
}
func Fn9980(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 2) & base.B2i32(174 < uint32(l0))
}
func Fn9982(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(174 < uint32(l0))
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
	l = *(*int32)(unsafe.Add(b, _consts[20]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
func Fn10001(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, s, h, t, o, i, j, p, u, c, v, w, f, x, y, k int32
	var z, q, l, n, r, A, d, B, C, g, D int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = m.G0
	h = s - 16
	m.G0 = h
	if e == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[20]))
	if t != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12709(m, e)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = h + 16
	y = m.G0
	k = y - 16
	m.G0 = k
	if l0 == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[20]))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12709(m, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	if o == 0 {
		goto g
	}
	c = o
h:
	if c == 0 {
		f = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v != 0 {
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn5715(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn5597(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5715(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
g:
	m.StepsLeft = b - 1
	i = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	j = 0
	if i == j {
		f = j
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if p == 0 {
		f = j
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+12)))
	c = u
	goto h
f:
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == 0 {
		goto i
	}
	d = q
j:
	if d == 0 {
		g = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B != 0 {
		g = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5715(m, C, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn5597(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5715(m, D, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	m.StepsLeft = b - 1
	l = Fn11109(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	n = 0
	if l == n {
		g = n
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if r == 0 {
		g = n
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+12)))
	d = A
	goto j
}
func Fn10002(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn10003(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn10011(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[20]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
func Fn10012(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 3
}
func Fn10036(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	if l0&1 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	d = l0 & -2
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[20]))
	if l != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto f
	}
	c = i
g:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
	goto g
}
func Fn10038(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, e, n, h, f, g, i, o, c, p, q, d, r int32
	j = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5815(m, j, k<<2)
	b = m.M
	a = m.StepsLeft
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[20]))
	if n != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[2]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5597(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11109(m)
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
	o = *(*int32)(unsafe.Add(b, uint32(i+12)))
	c = o
	goto e
}
func Fn10039(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 8
}
func Fn10042(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		m.StepsLeft = a - 1
		Fn5815(m, l0, c<<3+8)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn10043(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 8
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 8
}
func Fn10045(m *base.Module) {
	return
}
func Fn10047(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10048(m *base.Module, l0 int32) {
	return
}
func Fn10050(m *base.Module, l0 int32) {
	return
}
func Fn10052(m *base.Module, l0 int32) {
	return
}
func Fn10053(m *base.Module, l0 int32) {
	return
}
func Fn10054(m *base.Module, l0 int32) {
	return
}
func Fn10055(m *base.Module, l0 int32) {
	return
}
func Fn10056(m *base.Module, l0 int32) {
	return
}
func Fn10057(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10059(m *base.Module) {
	return
}
func Fn10060(m *base.Module, l0 int32) {
	return
}
func Fn10061(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn10062(m *base.Module, l0 int32) {
	return
}
func Fn10063(m *base.Module, l0 int32) {
	return
}
func Fn10064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn10065(m *base.Module, l0 int32) {
	return
}
func Fn10066(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10068(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10070(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn10071(m *base.Module) int32 {
	return 0
}
func Fn10072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn10073(m *base.Module, l0 int32) {
	return
}
func Fn10108(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a << 14 >> 31 & 6
}
func Fn10149(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	return
}
func Fn10150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[90]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(c+100))) = b
	return
}
func Fn10166(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a - 4
	return
}
func Fn10207(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn10210(m *base.Module) {
	return
}
func Fn10211(m *base.Module) {
	return
}
func Fn10212(m *base.Module) {
	return
}
func Fn10215(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(b+560)))
	return c
}
func Fn10294(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[20]))
	c = *(*int32)(unsafe.Add(a, uint32(b+572)))
	return c
}
func Fn10309(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10312(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 40
}
func Fn10317(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 56
}
func Fn10318(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn10320(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[2]))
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
	s = Fn5597(m, h)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn10331(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[91])) = a
	*(*uint8)(unsafe.Add(b, _consts[92])) = uint8(a)
	return
}
func Fn10463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5815(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn10482(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if b == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(d+32)))
	return e
}
func Fn10578(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10591(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[93]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[21])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5815(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5815(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10605(m *base.Module, l0 int32) {
	return
}
func Fn10606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 == 0 {
		return 2
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a
}
func Fn10607(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	return
}
func Fn10624(m *base.Module, l0 int32) {
	return
}
func Fn10625(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn9970(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 0
	if base.B2i32(l0&14 == 2)&base.B2i32(174 < uint32(l0)) != 0 {
		a = b
	} else {
		if base.B2i32(l0&14 == 12)&base.B2i32(174 < uint32(l0)) != 0 {
			a = b
		} else {
			c = 1
			*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(c)
			a = c
		}
	}
	return a
}
func Fn10741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = l2
		a = 0
	} else {
		a = 1
	}
	return a
}
func Fn10782(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10785(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn10789(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[94]))
	return a
}
func Fn10790(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[94])) = l0
	return
}
func Fn10796(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return int32(uint32(c)>>10) & 1
}
func Fn10810(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = l0 + 8
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 28
	return
}
func Fn10859(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 4983
	return
}
func Fn10887(m *base.Module) {
	return
}
func Fn10895(m *base.Module, l0 int32) {
	return
}
func Fn10904(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn10919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 8388608
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d != 0 {
		b = 2
	} else {
		b = 0
	}
	return b
}
func Fn10924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.M
	var b, a int32
	if l3 != 0 {
		goto b
	}
a:
	a = 1
c:
	return a
b:
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b == l2 {
		a = 2
		goto c
	}
	goto a
	goto a
}
func Fn10966(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0+68)))
	if a != -1 {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn10981(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	if l0&1 != 0 {
		m.StepsLeft = a
		return l0<<8 | 14
	}
	m.StepsLeft = a - 1
	b = Fn9970(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn11071(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[20]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
func Fn11103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 == 0 {
		*(*int32)(unsafe.Add(b, uint32(l1))) = 6
		a = 0
	} else {
		a = 1
	}
	return a
}
func Fn11107(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[55]))
	return a
}
func Fn11108(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[55])) = l0
	return
}
func Fn11109(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[55]))
	return a
}
func Fn11112(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 28509544
	c = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = c + 1
	return
}
func Fn11162(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 4096
	return
}
func Fn11174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c int32
	if l1&1 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		if 5 <= uint32(b) {
			e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[21])))
			c = e<<2 + 24
		} else {
			c = 24
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = d + int32(int64(c)+int64(int32(8)<<(uint(b)%32)))
	} else {
	}
	return 0
}
func Fn11181(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[2]))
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
	r = Fn5597(m, h)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11184(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn11185(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 2
	return
}
func Fn11191(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[96])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn11192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*uint8)(unsafe.Add(a, _consts[96])) = uint8(base.B2i32(l1&-3 != 0))
	return l1
}
func Fn11215(m *base.Module) {
	return
}
func Fn11216(m *base.Module) {
	return
}
func Fn11220(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, _consts[97])))
	return a
}
func Fn11340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 12
	m.StepsLeft = a - 1
	Fn5815(m, l0, d*b+b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn11342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 12
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + d*b + b
	return 0
}
func Fn11345(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[20]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12709(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5715(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5597(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5715(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11109(m)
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
func Fn11346(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a << 2
}
func Fn11442(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[2]))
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
	r = Fn5597(m, h)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11448(m *base.Module, l0 int32) {
	return
}
func Fn11526(m *base.Module) int32 {
	return 260
}
func Fn11559(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn11560(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn11561(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[21])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5815(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5815(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11562(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[21])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 24
}
func Fn11565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[2]))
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
	q = Fn5597(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	g = Fn11109(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, C, D, E, j, F, k, G, H, I, l, e, n, J, K int32
	var L, o, N, p, q, O, b, r, s, i, f, P, Q, R, t, S int32
	var u, T, U, V, v, g, w, W, X, Y, x, Z, y, z, aa, c int32
	var A, B int32
	var ab, ac, ad, ae int64
	h = 1
	if l0 == 0 {
		b = h
		goto a
	}
	if l0&3 != 0 {
		b = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if D == l2 {
		goto c
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if E&128 == 0 {
		b = h
		goto a
	}
c:
	j = 0
	ab = *(*int64)(unsafe.Add(a, uint32(d+8)))
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	k = base.I32_wrap_i64(int64(uint64(ab*base.I64_extend_i32_u(l0-F)) >> 48))
	G = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(k)>>3)&8188+316)))
	if int32(uint32(G)>>(uint(k)%32))&1 == j {
		b = j
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l2+776))))
	if H != 1 {
		goto e
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if I&32 != 0 {
		b = 1
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2+780)))
	e = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	n = e + 28
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	K = J | 2
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(K)
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+776))) = uint8(L)
	o = 1
	ac = *(*int64)(unsafe.Add(a, uint32(e+8)))
	N = *(*int32)(unsafe.Add(a, uint32(e+4)))
	p = base.I32_wrap_i64(int64(uint64(ac*base.I64_extend_i32_u(l-N)) >> 48))
	q = e + int32(uint32(p)>>3)&8188 + 1084
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(int64(O) | int64(o<<(uint(p)%32)))
	b = o
a:
	r = b
f:
	if r != 0 {
		goto g
	}
h:
	B = 2
i:
	return B
e:
	r = 1
	goto f
g:
	s = 0
	i = 1
	if l1 == s {
		c = i
		goto b
	}
	if l1&3 != 0 {
		c = i
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	P = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if P == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if Q == l2 {
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if R&128 == 0 {
		c = i
		goto b
	}
d:
	t = 0
	ad = *(*int64)(unsafe.Add(a, uint32(f+8)))
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	u = base.I32_wrap_i64(int64(uint64(ad*base.I64_extend_i32_u(l1-S)) >> 48))
	T = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(u)>>3)&8188+316)))
	if int32(uint32(T)>>(uint(u)%32))&1 == t {
		c = t
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l2+776))))
	if U != 1 {
		goto j
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if V&32 != 0 {
		c = 1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+780)))
	g = *(*int32)(unsafe.Add(a, uint32(v&-65536)))
	w = g + 28
	W = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = W | 2
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(X)
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+776))) = uint8(Y)
	x = 1
	ae = *(*int64)(unsafe.Add(a, uint32(g+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	y = base.I32_wrap_i64(int64(uint64(ae*base.I64_extend_i32_u(v-Z)) >> 48))
	z = g + int32(uint32(y)>>3)&8188 + 1084
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = int32(int64(aa) | int64(x<<(uint(y)%32)))
	c = x
b:
	A = c
k:
	if A != 0 {
		B = s
		goto i
	}
	goto h
j:
	A = 1
	goto k
}
func Fn11570(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[21])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5815(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5815(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11571(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[21])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 24
}
func Fn11574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
	A = Fn5597(m, j)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	u = *(*int32)(unsafe.Add(a, _consts[2]))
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
	K = Fn5597(m, p)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
	i = Fn11109(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[4]))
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
	o = Fn11109(m)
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
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if J == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn11576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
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
func Fn11587(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn11588(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11609(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn11610(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5815(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11611(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5815(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5815(m, l0, 12)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11622(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&254 == 48)
}
func Fn11623(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn11624(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn11625(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[98]))))
	return int32(uint32(a&64) >> 6)
}
func Fn11638(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11639(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn11641(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11642(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn11643(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[99]))))
	return d
}
func Fn11644(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[99]))))
	return d
}
func Fn11645(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[99]))))
	return d
}
func Fn11646(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11675(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn11679(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11841(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	return
}
func Fn11842(m *base.Module, l0 int32) int32 {
	return l0 + 8
}
func Fn11843(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 8
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11844(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11845(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+47))) = uint8(a)
	return
}
func Fn11846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	return
}
func Fn11847(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l1 != 0 {
		a = 1
	} else {
		a = -1
	}
	*(*uint8)(unsafe.Add(b, uint32(l0+45))) = uint8(a)
	return
}
func Fn11848(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+44))) = uint8(a)
	return
}
func Fn11850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn11618(m, l1+k, l)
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
func Fn11852(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	return
}
func Fn11853(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 4
	return
}
func Fn11854(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+48))) = uint8(a)
	return
}
func Fn11855(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+49))) = uint8(a)
	return
}
func Fn11856(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+50))))
	return a
}
func Fn11857(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+50))) = uint8(a)
	return
}
func Fn11858(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+51))) = uint8(a)
	return
}
func Fn11859(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+46))))
	return a
}
func Fn11860(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+46))) = uint8(a)
	return
}
func Fn11861(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l1
	return
}
func Fn11863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	return a + l1*12
}
func Fn11864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	return a + l1*12
}
func Fn11867(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a + l1<<3
}
func Fn11868(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a + l1<<3
}
func Fn11869(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(a)
	return
}
func Fn11872(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = l1
	return
}
func Fn11873(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+348))) = l1
	return
}
func Fn11874(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+352)))
	return a
}
func Fn11875(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	return a
}
func Fn11876(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+176)))
	return a
}
func Fn11877(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+452)))
	return a
}
func Fn11878(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn11880(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+336)))
	return base.B2i32(a == 27879884)
}
func Fn11882(m *base.Module, l0 int32) int32 {
	return l0 + 356
}
func Fn11883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11633(m, l0+364, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11885(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0+477))))
	return a
}
func Fn11886(m *base.Module, l0 int32) int32 {
	return l0 + 380
}
func Fn11887(m *base.Module, l0 int32) int32 {
	return l0 + 256
}
func Fn11889(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+484))))
	return a
}
func Fn11890(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+44)))
	return a
}
func Fn11891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11892(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn11893(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11894(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+216)))
	return a
}
func Fn11895(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+220)))
	return a
}
func Fn11898(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+240)))
	return a
}
func Fn11899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+12)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11901(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11902(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+244)))
	return a
}
func Fn11903(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+248)))
	return a
}
func Fn11904(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+276)))
	return a
}
func Fn11905(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+264)))
	return a
}
func Fn11906(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+280)))
	return a
}
func Fn11907(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+268)))
	return a
}
func Fn11908(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+372)))
	return a
}
func Fn11910(m *base.Module, l0 float64) int32 {
	return base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0)) >> 63))
}
func Fn11938(m *base.Module) int32 {
	return 25341831
}
func Fn11939(m *base.Module) int32 {
	return 18
}
func Fn12243(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12244(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12251(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		m.StepsLeft = a - 1
		Fn5815(m, d, c<<4)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn12254(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn12256(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12257(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return a>>7 | 1
}
func Fn12330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) < uint32(l1) {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if b == 10 {
		a = 1
		goto c
	}
	goto a
	goto a
}
func Fn12336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[6])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn12339(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	return a
}
func Fn12343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	return -1
}
func Fn12344(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12345(m *base.Module) {
	return
}
func Fn12346(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12352(m *base.Module) int32 {
	return 0
}
func Fn12353(m *base.Module) int32 {
	return 0
}
func Fn12354(m *base.Module) int32 {
	return 0
}
func Fn12355(m *base.Module) int32 {
	return 0
}
func Fn12356(m *base.Module) int32 {
	return 0
}
func Fn12357(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return 0
}
func Fn12358(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn12359(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return 0
}
func Fn12361(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12363(m *base.Module) {
	return
}
func Fn12364(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	return -1
}
func Fn12372(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[90]))
	return a
}
func Fn12384(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn12385(m *base.Module, l0 int32) {
	return
}
func Fn12386(m *base.Module) {
	return
}
func Fn12387(m *base.Module) {
	return
}
func Fn12388(m *base.Module) {
	return
}
func Fn12389(m *base.Module) {
	return
}
func Fn12391(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = 25287349
	return -1
}
func Fn12392(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 28745296
	c = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, _consts[69])) = 0
	return c
}
func Fn12393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = 25287304
	return 0
}
func Fn12394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[69])) = 25287327
	return 0
}
func Fn12397(m *base.Module, l0 int32) {
	return
}
func Fn12398(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12403(m *base.Module, l0 int32) {
	return
}
func Fn12406(m *base.Module) int32 {
	return 42
}
func Fn12420(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[100]))
	return a
}
func Fn12422(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12710(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12423(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12709(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12425(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12426(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn12710(m, d)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn12710(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12710(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn12429(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn12430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(l1)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn12431(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	return a
}
func Fn12539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 52
	return -1
}
func Fn12540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[36])) = 52
	return -1
}
func Fn12556(m *base.Module) {
	return
}
func Fn12561(m *base.Module, l0 int32) int32 {
	var a int32
	a = 16711935
	return base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
}
func Fn12562(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0)>>(uint(a)%32))) & 65535
}
func Fn12566(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f int32
	var d, h int64
	e = 28745804
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 18310926899920143615 <= uint64(d-67908586878892801) {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, _consts[36])) = 61
	f = 0
c:
	m.StepsLeft = a
	return f
b:
	c = 0
	m.StepsLeft = a - 1
	Fn12564(m, d, c, 28745836, 28745840, c, 28745844)
	b = m.M
	a = m.StepsLeft
	h = int64(*(*int32)(unsafe.Add(b, _consts[101])))
	m.StepsLeft = a - 1
	g = Fn12563(m, d+h, e)
	b = m.M
	a = m.StepsLeft
	if c <= g {
		f = e
		goto c
	}
	goto a
	goto a
}
func Fn12573(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn12574(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn12596(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn12597(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn12598(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn12606(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn12608(m *base.Module, l0 int32) float64 {
	var a float64
	if l0 != 0 {
		a = math.Float64frombits(uint64(0xfff0000000000000))
	} else {
		a = math.Float64frombits(uint64(0x7ff0000000000000))
	}
	return a
}
func Fn12609(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn12628(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		goto b
	}
	if l0 != 0 {
		goto c
	}
	k = 1
d:
	c = k
a:
	return c
b:
	return 0
c:
	if uint32(a) <= 127 {
		goto e
	}
	f = *(*int32)(unsafe.Add(b, _consts[102]))
	if f == 0 {
		goto f
	}
	h = f
g:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l == 0 {
		goto h
	}
	if uint32(a) <= 2047 {
		goto i
	}
	if base.B2i32(a&-8192 != 57344)&base.B2i32(55296 <= uint32(a)) == 0 {
		goto j
	}
	if uint32(a-65536) <= 1048575 {
		goto k
	}
	*(*int32)(unsafe.Add(b, _consts[36])) = 25
l:
	k = -1
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	g = 28745668
	*(*int32)(unsafe.Add(b, _consts[102])) = g
	h = g
	goto g
h:
	if a&-128 == 57216 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[36])) = 25
	goto l
i:
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
j:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
k:
	d = 63
	e = 128
	s = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
	t = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
	u = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
	v = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
	c = 4
	goto a
}
func Fn12642(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	if a < 0 {
		*(*int32)(unsafe.Add(c, _consts[36])) = 8
		b = -1
	} else {
		b = a
	}
	return b
}
func Fn12652(m *base.Module) int32 {
	return 28745852
}
func Fn12674(m *base.Module, l0 int32, l1 int32) {
	if l1 != 0 {
		base.MemoryFill(m, l0, int32(0), l1)
	} else {
	}
	return
}
func Fn12688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var L, r, s, t, i, u, v, w, j, x, k, y, l, z, A, d int32
	var c, e, B, n, C, D, E, F, o, f, G, g, p, h, q, H int32
	var I, J, K int32
	if (l0^l1)&3 != 0 {
		goto d
	}
	if l1&3 == 0 {
		d = l0
		c = l1
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	if r == 0 {
		goto a
	}
	s = 1
	t = l0 + s
	i = l1 + s
	if i&3 == 0 {
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	if u == 0 {
		goto a
	}
	v = 2
	w = l0 + v
	j = l1 + v
	if j&3 == 0 {
		goto f
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	if x == 0 {
		goto a
	}
	k = 3
	y = l0 + k
	l = l1 + k
	if l&k == 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	if z == 0 {
		goto a
	}
	A = 4
	d = l0 + A
	c = l1 + A
b:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	B = -2139062144
	if (16843008-e|e)&B != B {
		g = d
		p = c
		h = e
		goto c
	}
	n = d
	C = c
	D = e
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	E = 4
	F = n + E
	o = C + E
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	G = -2139062144
	if (16843008-f|f)&G == G {
		n = F
		C = o
		D = f
		goto h
	}
	g = F
	p = o
	h = f
c:
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(h)
	if h&255 == 0 {
		goto a
	}
	q = p + 1
	H = g
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	J = H + I
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	if K != 0 {
		q = q + I
		H = J
		goto i
	}
a:
	m.StepsLeft = b
	return l0
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = l0
	p = l1
	h = L
	goto c
e:
	d = t
	c = i
	goto b
f:
	d = w
	c = j
	goto b
g:
	d = y
	c = l
	goto b
	goto a
}
func Fn12697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var t, c, f, u, v, g, h, l, w, n, o, p, i, j, x, k int32
	var q, d, r, y, s int32
	var e int64
	t = m.G0
	c = t - 32
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if f != 0 {
		goto b
	}
c:
	m.StepsLeft = a - 1
	v = Fn12685(m, l0, base.I32_extend8_s(f))
	b = m.M
	a = m.StepsLeft
	d = v
a:
	m.G0 = c + 32
	r = d - l0 + l0
	y = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if y != 0 {
		goto d
	}
	s = 0
e:
	m.StepsLeft = a
	return s
f:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+16)) = e
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(c))) = e
	g = l1 + 1
	h = f
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = c + int32(uint32(h)>>3)&28
	w = *(*int32)(unsafe.Add(b, uint32(l)))
	n = 1
	*(*int32)(unsafe.Add(b, uint32(l))) = int32(int64(w) | int64(n<<(uint(h)%32)))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if o != 0 {
		g = g + n
		h = o
		goto g
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if p == 0 {
		d = l0
		goto a
	}
	i = l0
	j = p
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(c+int32(uint32(j)>>3)&28)))
	if int32(uint32(x)>>(uint(j)%32))&1 != 0 {
		d = i
		goto a
	}
	k = i + 1
	q = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if q != 0 {
		i = k
		j = q
		goto h
	}
	d = k
	goto a
b:
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if u != 0 {
		goto f
	}
	goto c
d:
	s = r
	goto e
}
func Fn12700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var A, e, B, f, C, l, g, D, h, c, n, o, p, q, i, r int32
	var s, t, j, u, v, E, d, w, k, x, y, F, z int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if A == 0 {
		goto c
	}
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if B == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if C == 0 {
		d = f
		goto b
	}
	l = 3
	g = l0 + l
	if g&l == 0 {
		c = g
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if D == 0 {
		d = g
		goto b
	}
	h = l0 + 4
	if h&3 != 0 {
		d = h
		goto b
	}
	c = h
a:
	n = c - 5
	o = c - 4
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	i = o + p
	r = *(*int32)(unsafe.Add(b, uint32(i)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = i
		goto d
	}
	t = q
	j = i
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if E != 0 {
		t = v
		j = j + u
		goto e
	}
	d = v
b:
	w = d - l0
f:
	k = w + 1
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if k == 0 {
		goto h
	}
	x = k - 1
	y = x + l0
	F = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if F != l1&255 {
		k = x
		goto g
	}
	z = y
i:
	m.StepsLeft = a
	return z
c:
	w = 0
	goto f
h:
	z = 0
	goto i
}
func Fn12709(m *base.Module, l0 int32) {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[103]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[104]))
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
	*(*int32)(unsafe.Add(a, _consts[105])) = i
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
	at = *(*int32)(unsafe.Add(a, _consts[106]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto o
	}
	if r != 31 {
		goto p
	}
	av = 0
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107])))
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
	a6 = 28747976
	a7 = *(*int32)(unsafe.Add(a, _consts[108]))
	aH = a7 - 1
	if aH != 0 {
		goto v
	}
	aI = -1
w:
	*(*int32)(unsafe.Add(a, _consts[108])) = aI
	goto b
e:
	if s == 0 {
		e = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107])))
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
	aL = 28747944
	aM = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[107]))) = g
	if g != 0 {
		goto A
	}
	aO = 28747948
	aP = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = aP & base.I32_rotl(int32(-2), aa)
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
	*(*int32)(unsafe.Add(a, _consts[105])) = v
	goto d
f:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[107])))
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
	aR = *(*int32)(unsafe.Add(a, _consts[110]))
	if aR == d {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[104]))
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
	*(*int32)(unsafe.Add(a, _consts[110])) = b
	aS = 28747956
	aT = *(*int32)(unsafe.Add(a, _consts[111]))
	ac = aT + e
	*(*int32)(unsafe.Add(a, _consts[111])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[104]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = ad
	*(*int32)(unsafe.Add(a, _consts[104])) = ad
	goto d
R:
	*(*int32)(unsafe.Add(a, _consts[104])) = b
	aV = 28747952
	aW = *(*int32)(unsafe.Add(a, _consts[105]))
	B = aW + e
	*(*int32)(unsafe.Add(a, _consts[105])) = B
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
	aX = 28747944
	aY = *(*int32)(unsafe.Add(a, _consts[109]))
	*(*int32)(unsafe.Add(a, _consts[109])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[107]))) = h
	if h != 0 {
		goto M
	}
	a0 = 28747948
	a1 = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, _consts[106])) = a1 & base.I32_rotl(int32(-2), am)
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
	ao = N + 28747984
	ap = *(*int32)(unsafe.Add(a, _consts[109]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	O = a3
X:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto d
W:
	*(*int32)(unsafe.Add(a, _consts[109])) = int32(int64(aq) | int64(ap))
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
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[107]))) = b
	*(*int32)(unsafe.Add(a, _consts[106])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 28748248
	aA = 8
	goto t
p:
	av = 25 - int32(uint32(r)>>1)
	goto q
v:
	aI = aH
	goto w
}
func Fn12728(m *base.Module) int32 {
	return 0
}
func Fn12729(m *base.Module) int32 {
	return 0
}
func Fn12734(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 1
	m.G2 = l0
	b = dynamicOffset(m.G2)
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn12735(m *base.Module) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 0
	b = dynamicOffset(m.G2)
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn12736(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 2
	m.G2 = l0
	b = dynamicOffset(m.G2)
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn12737(m *base.Module) {
	a := m.M
	var b, c, d, e int32
	m.G1 = 0
	b = dynamicOffset(m.G2)
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(e) < uint32(c) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn12738(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}

//go:noinline
func dynamicOffset(i int32) int32 { return i }
