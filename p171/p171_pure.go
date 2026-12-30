package p171

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p161"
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
	b = Fn12628(m, l0)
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
	Fn12631(m, l0)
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
		d = Fn12290(m, c, 5, 20075680)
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
func Fn67(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a + 17
}
func Fn108(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn109(m *base.Module, l0 int32) {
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
	A = Fn5522(m, l)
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
	L = Fn5522(m, r)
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
	k = Fn11031(m)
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
	q = Fn11031(m)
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
func Fn135(m *base.Module, l0 int32) {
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
		Fn5740(m, c, d<<4)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn136(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 4
}
func Fn140(m *base.Module, l0 int32) {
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
		Fn5740(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, uint32(l0)+12)) = 0
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn141(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return a << 2
}
func Fn145(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+332))
	return b<<4 + c<<2
}
func Fn198(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(c)))
		if e != 0 {
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(c)+12))
			m.StepsLeft = a - 1
			Fn5740(m, d, f)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 10
}
func Fn200(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn241(m *base.Module, l0 int32) int32 {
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
	d = Fn12628(m, c)
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn242(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn12631(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn243(m *base.Module, l0 int32) int32 {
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
	d = Fn12614(m, l0)
	a = m.StepsLeft
	b = d + 1
	m.StepsLeft = a - 1
	c = Fn12627(m, b)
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
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))))
	return base.B2i32(c == 0)
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn303(m *base.Module, l0 int32) int32 {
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
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if c&32 != 0 {
		b = l2 + 12
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		b = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(b+e<<1&-4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	return 0
}
func Fn321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))))
	return base.B2i32(c == 0)
}
func Fn374(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn443(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn447(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn451(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn492(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn605(m *base.Module, l0 int32) int32 {
	return 33
}
func Fn625(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn632(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn693(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn702(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn12628(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, uint32(b)+4)) = l0
		*(*int64)(unsafe.Add(c, uint32(b)+12)) = 0
		*(*int32)(unsafe.Add(c, uint32(b)+8)) = int32(1) << (uint(l0) % 32)
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn724(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn767(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn768(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn769(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn770(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn771(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn773(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn774(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn775(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn776(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn777(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn779(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127) | base.B2i32(a&254 == 142)
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[9]))))
	return base.B2i32(c == 0)
}
func Fn822(m *base.Module) {
	return
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))))
	return base.B2i32(c == 0)
}
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17238400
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
func Fn841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17240192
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
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17241312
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
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17242512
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
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17243632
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
func Fn867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17244816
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
func Fn873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17245984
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
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17247104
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
func Fn885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[20]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17248272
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
func Fn891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[22]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17250080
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
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17251792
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
func Fn907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[28]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17252880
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
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[29]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17254000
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
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[31]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn920(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return 1
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l1)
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
	Fn5640(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 0
}
func Fn946(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, i, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 5 <= uint32(b) {
		g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[33])))
		d = g << 2
	} else {
		d = 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 5 <= uint32(c) {
		i = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[33])))
		e = i << 2
	} else {
		e = 0
	}
	return int32(int64(int32(12)<<(uint(b)%32))+int64(d)) + 24 + (int32(int64(int32(12)<<(uint(c)%32))+int64(e)) + 24) + 24
}
func Fn1039(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn1046(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	return 2
}
func Fn1238(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	c = b | 4096
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(c)
	return
}
func Fn1264(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+241)))
	return a & 1
}
func Fn1265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = l1
	return
}
func Fn1266(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+240)))
	return int32(uint32(a)>>12) & 1
}
func Fn1267(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	return a
}
func Fn1268(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l1
	return
}
func Fn1269(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	return a
}
func Fn1270(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l1
	return
}
func Fn1272(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+260))
	return a
}
func Fn1273(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	return a
}
func Fn1274(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	return a
}
func Fn1275(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	return a
}
func Fn1276(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	return a
}
func Fn1280(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a != 0)
}
func Fn1282(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return b - c
}
func Fn1283(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return b - c
}
func Fn1284(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	return a
}
func Fn1287(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	return a
}
func Fn1366(m *base.Module, l0 int32) {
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
	H = *(*int32)(unsafe.Add(b, _consts[32]))
	if H != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5643(m, F)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn5643(m, c)
	b = m.M
	a = m.StepsLeft
	goto e
g:
	m.StepsLeft = a - 1
	Fn7310(m, n)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn9319(m, o)
	b = m.M
	a = m.StepsLeft
	goto j
k:
	A = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn5740(m, p, A)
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
	Fn1237(m, g)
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
	Fn5643(m, h)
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
	Fn5643(m, d)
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
	Fn7692(m, c, D)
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
	Fn9319(m, w)
	b = m.M
	a = m.StepsLeft
	goto r
s:
	m.StepsLeft = a - 1
	Fn9319(m, x)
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
	Fn5640(m, K, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	L = Fn5522(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, L, l0)
	b = m.M
	a = m.StepsLeft
	goto b
z:
	m.StepsLeft = a - 1
	k = Fn11031(m)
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
func Fn1367(m *base.Module, l0 int32) int32 {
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
func Fn1400(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1396(m, l0, q)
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
	Fn1396(m, l0, s)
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
func Fn1407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, b int32
	a = l0
	if a&65280 != 0 {
		d = int32(uint32(a) >> 8)
		*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(d)
		b = l1 + 1
	} else {
		b = l1
	}
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(a)
	return b - l1 + 1
}
func Fn1415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[34]))))
	return base.B2i32(c == 0)
}
func Fn1464(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn1487(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[32]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn1488(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn1493(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn1544(m *base.Module, l0 int32) {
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
			Fn12630(m, f)
			b = m.M
			a = m.StepsLeft
			g = *(*int32)(unsafe.Add(b, uint32(l0+28)))
			m.StepsLeft = a - 1
			Fn12630(m, g)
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
func Fn1545(m *base.Module, l0 int32) int32 {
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
func Fn1546(m *base.Module, l0 int32) {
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
	A = Fn5522(m, l)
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
	L = Fn5522(m, r)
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
	k = Fn11031(m)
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
	q = Fn11031(m)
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
func Fn1562(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, a int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c == 0 {
		return 1
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if uint32((d-33)&255) < 94 {
		a = 64
	} else {
		a = 7
	}
	return a
}
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b == 0 {
		return 0
	}
	c = 66
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(c)
	d = 10267
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(d)
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	return 3
}
func Fn1567(m *base.Module, l0 int32) int32 {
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
func Fn1568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	return 2
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn1592(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 1
	if uint32(l1) <= uint32(a) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1603(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 1
	if uint32(l1) <= uint32(a) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1612(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 16711935
	return base.I32_rotr(a&b, int32(8)) | base.I32_rotr(a, int32(24))&b
}
func Fn1621(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = 16711935
	*(*int32)(unsafe.Add(b, uint32(l1))) = base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
	return 4
}
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn1630(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 4
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[35]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19296016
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
func Fn1639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[36]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 19297184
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
func Fn1645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[38]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19298416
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
func Fn1651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[40]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 19299536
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
func Fn1657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[42]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19300656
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
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[43]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19301776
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
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[44]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, d, b int32
	a = l0
	if a&65280 != 0 {
		d = int32(uint32(a) >> 8)
		*(*uint8)(unsafe.Add(c, uint32(l1))) = uint8(d)
		b = l1 + 1
	} else {
		b = l1
	}
	*(*uint8)(unsafe.Add(c, uint32(b))) = uint8(a)
	return b - l1 + 1
}
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))))
	return base.B2i32(c == 0)
}
func Fn1686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1688(m *base.Module) int32 {
	return 19305584
}
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cj = *(*int32)(unsafe.Add(a, uint32((ci^G)&255<<2)+uint32(_consts[46])))
	R = cj ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	cl = *(*int32)(unsafe.Add(a, uint32((ck^R)&255<<(uint(a4)%32))+uint32(_consts[46])))
	S = cl ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^S)&255<<2)+uint32(_consts[46])))
	T = cn ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^T)&255<<2)+uint32(_consts[46])))
	U = cp ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^U)&255<<2)+uint32(_consts[46])))
	V = cr ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^V)&255<<2)+uint32(_consts[46])))
	W = ct ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^W)&255<<2)+uint32(_consts[46])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32((a6^z)&255<<2)+uint32(_consts[46])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32((a8^H)&255<<(uint(I)%32))+uint32(_consts[46])))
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
	bb = *(*int32)(unsafe.Add(a, uint32((ba^J)&255<<2)+uint32(_consts[46])))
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
	bd = *(*int32)(unsafe.Add(a, uint32((bc^K)&255<<2)+uint32(_consts[46])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[47])))
	v = 14
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[48])))
	w = 6
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[49])))
	x = 255
	y = 2
	bi = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[50])))
	an = bf ^ (bg ^ (bh ^ bi))
	bj = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bj ^ al
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[47])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[48])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[49])))
	bn = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[50])))
	ao = bk ^ (bl ^ (bm ^ bn))
	bo = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bo ^ ak
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[47])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[48])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[49])))
	bs = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[50])))
	ap = bp ^ (bq ^ (br ^ bs))
	bt = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bt ^ ai
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[47])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[48])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[49])))
	bx = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[50])))
	aq = bu ^ (bv ^ (bw ^ bx))
	by = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = by ^ aj
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[47])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[48])))
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[49])))
	bC = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[50])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[46])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[46])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[46])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[46])))
	aD = bG ^ (bL ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bM = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[46])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[46])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[46])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[46])))
	aH = bF ^ (bP ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[46])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[46])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[46])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[46])))
	aL = bE ^ (bT ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[46])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[46])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[46])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[46])))
	aP = bD ^ (bX ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[46])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[46])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[46])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[46])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32((b2^P)&k<<(uint(i)%32))+uint32(_consts[46])))
	g = 8
	aU = b3 ^ int32(uint32(P)>>(uint(g)%32))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b5 = *(*int32)(unsafe.Add(a, uint32((b4^aU)&k<<(uint(i)%32))+uint32(_consts[46])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^aV)&k<<(uint(i)%32))+uint32(_consts[46])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&k<<(uint(i)%32))+uint32(_consts[46])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&k<<(uint(i)%32))+uint32(_consts[46])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&k<<(uint(i)%32))+uint32(_consts[46])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&k<<(uint(i)%32))+uint32(_consts[46])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	a1 = 7
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^a0)&k<<(uint(i)%32))+uint32(_consts[46])))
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
func Fn1731(m *base.Module) int32 {
	return 16951027
}
func Fn1732(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0-3) < 4294967287 {
		a = 9
	} else {
		a = 2 - l0
	}
	b = *(*int32)(unsafe.Add(c, uint32(a<<2)+uint32(_consts[51])))
	return b
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12628(m, l1*l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1734(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12631(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1828(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c & -65
	return 2
}
func Fn1830(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l1)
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
	Fn5640(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn1868(m *base.Module, l0 int32) int32 {
	return 80
}
func Fn1872(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
}
func Fn1876(m *base.Module, l0 int32) int32 {
	return 152
}
func Fn1932(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn1935(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn1937(m *base.Module, l0 int32) int32 {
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
func Fn1938(m *base.Module, l0 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 8589934594
	return
}
func Fn1953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l1))) = 8589934594
	return
}
func Fn1960(m *base.Module, l0 int32) int32 {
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
func Fn2008(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[32]))
	if n != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto e
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		m.StepsLeft = a - 1
		Fn5643(m, d)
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
	Fn5640(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
h:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn2009(m *base.Module, l0 int32) int32 {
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
func Fn2017(m *base.Module, l0 int32) {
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
func Fn2057(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn2059(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var h, k, e, l, i, f, g, j, n, c, o, p, d, q int32
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if h != 0 {
		goto e
	}
	k = m.G0
	e = k - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	goto d
e:
	*(*int32)(unsafe.Add(b, uint32(l0))) = h - 1
	m.StepsLeft = a
	return
f:
	i = *(*int32)(unsafe.Add(b, _consts[2]))
	if i == 0 {
		goto g
	}
	c = i
h:
	if c == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[4]))
	if o != 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5640(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	m.StepsLeft = a - 1
	f = Fn11031(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(e)+12)) = f
	g = 0
	if f == g {
		d = g
		goto a
	}
	j = *(*int32)(unsafe.Add(b, uint32(f+28)))
	if j == 0 {
		d = g
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(j+12)))
	c = n
	goto h
}
func Fn2065(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	return e
}
func Fn2088(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn2136(m *base.Module, l0 int32) int32 {
	return 64
}
func Fn2144(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2146(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2178(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn2234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[52]))
	return a
}
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	return b
}
func Fn2323(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	return a
}
func Fn2324(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2338(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b&63)+uint32(_consts[53]))))
	return c
}
func Fn2359(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn2371(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+144)))
	return a
}
func Fn2389(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*int16)(unsafe.Add(b, uint32(l0)+16)))
	return a
}
func Fn2392(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn2393(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+151)))
	return base.B2i32(a == 2)
}
func Fn2395(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	return a
}
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 168 {
		b = c
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
		if e != f {
			b = c
		} else {
			g = 1
			*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(g)
			b = 2
		}
	}
	return b
}
func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, c, f, e int32
	*(*int32)(unsafe.Add(b, uint32(l0)+392)) = l2
	*(*int32)(unsafe.Add(b, uint32(l0)+388)) = l1
	d = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	if d != 0 {
		c = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = 2
			*(*uint8)(unsafe.Add(b, uint32(c)+152)) = uint8(f)
			e = *(*int32)(unsafe.Add(b, uint32(c)+8))
			if e != 0 {
				c = e
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return 0
}
func Fn2462(m *base.Module, l0 int32) int32 {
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
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[54]))))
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
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[54]))))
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z<<3|G)+uint32(_consts[55]))))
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
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[56]))))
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
	B = W + 19317264
	C = 16872005
j:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = C
	E = aV
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[57]))))
	if E != aX {
		d = g
		goto a
	}
	d = 4
	goto a
aa:
	B = e + 19317264
	C = 16872000
	goto j
ab:
	D = 16872001
	E = A
	goto k
ac:
	B = S + 19317264
	C = 16872001
	goto j
ad:
	D = 16872002
	E = A
	goto k
ae:
	B = T + 19317264
	C = 16872002
	goto j
af:
	D = 16872003
	E = A
	goto k
ag:
	B = U + 19317264
	C = 16872003
	goto j
ah:
	D = 16872004
	E = A
	goto k
ai:
	B = V + 19317264
	C = 16872004
	goto j
aj:
	D = 16872005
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
	i = an + 19317264
	j = 16779305
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = j
	l = a4
c:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[57]))))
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
	N = af + 19317264
	O = 16833958
m:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = O
	Q = a1
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[57]))))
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
	o = ac + 19317264
	p = 16829338
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = p
	r = aY
f:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[57]))))
	if r != a0 {
		d = g
		goto a
	}
	d = 6
	goto a
aH:
	o = e + 19317264
	p = 16829332
	goto e
aI:
	q = 16829333
	r = n
	goto f
aJ:
	o = X + 19317264
	p = 16829333
	goto e
aK:
	q = 16829334
	r = n
	goto f
aL:
	o = Y + 19317264
	p = 16829334
	goto e
aM:
	q = 16829335
	r = n
	goto f
aN:
	o = Z + 19317264
	p = 16829335
	goto e
aO:
	q = 16829336
	r = n
	goto f
aP:
	o = aa + 19317264
	p = 16829336
	goto e
aQ:
	q = 16829337
	r = n
	goto f
aR:
	o = ab + 19317264
	p = 16829337
	goto e
aS:
	q = 16829338
	r = n
	goto f
aB:
	N = e + 19317264
	O = 16833955
	goto m
aC:
	P = 16833956
	Q = L
	goto n
aD:
	N = ad + 19317264
	O = 16833956
	goto m
aE:
	P = 16833957
	Q = L
	goto n
aF:
	N = ae + 19317264
	O = 16833957
	goto m
aG:
	P = 16833958
	Q = L
	goto n
al:
	i = e + 19317264
	j = 16779297
	goto b
am:
	k = 16779298
	l = h
	goto c
an:
	i = ag + 19317264
	j = 16779298
	goto b
ao:
	k = 16779299
	l = h
	goto c
ap:
	i = ah + 19317264
	j = 16779299
	goto b
aq:
	k = 16779300
	l = h
	goto c
ar:
	i = ai + 19317264
	j = 16779300
	goto b
as:
	k = 16779301
	l = h
	goto c
at:
	i = aj + 19317264
	j = 16779301
	goto b
au:
	k = 16779302
	l = h
	goto c
av:
	i = ak + 19317264
	j = 16779302
	goto b
aw:
	k = 16779303
	l = h
	goto c
ax:
	i = al + 19317264
	j = 16779303
	goto b
ay:
	k = 16779304
	l = h
	goto c
az:
	i = am + 19317264
	j = 16779304
	goto b
aA:
	k = 16779305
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
	t = aA + 19317264
	u = 16845839
g:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = u
	w = ba
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[57]))))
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
	ar = aq + 19317264
	as = 16894286
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = as
	au = a7
t:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[57]))))
	if au != a9 {
		d = g
		goto a
	}
	d = 7
	goto a
a6:
	ar = e + 19317264
	as = 16894284
	goto s
a7:
	at = 16894285
	au = ao
	goto t
a8:
	ar = ap + 19317264
	as = 16894285
	goto s
a9:
	at = 16894286
	au = ao
	goto t
aT:
	t = e + 19317264
	u = 16845833
	goto g
aU:
	v = 16845834
	w = s
	goto h
aV:
	t = av + 19317264
	u = 16845834
	goto g
aW:
	v = 16845835
	w = s
	goto h
aX:
	t = aw + 19317264
	u = 16845835
	goto g
aY:
	v = 16845836
	w = s
	goto h
aZ:
	t = ax + 19317264
	u = 16845836
	goto g
a0:
	v = 16845837
	w = s
	goto h
a1:
	t = ay + 19317264
	u = 16845837
	goto g
a2:
	v = 16845838
	w = s
	goto h
a3:
	t = az + 19317264
	u = 16845838
	goto g
a4:
	v = 16845839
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
func Fn2463(m *base.Module) int32 {
	return 19317016
}
func Fn2464(m *base.Module) int32 {
	return 3055000
}
func Fn2465(m *base.Module) int32 {
	return 0
}
func Fn2471(m *base.Module, l0 int32) int64 {
	b := m.M
	var a int64
	a = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2472(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	return a
}
func Fn2473(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	return a
}
func Fn2477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = l1
	return b
}
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var a, f, c, d, e int32
	_ = f
	a = 0
	f = base.B2i32(a < l1)
	if a < l1 {
		c = l1
	} else {
		c = a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+404)) = c
	if a < l1 {
		d = l2
	} else {
		d = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+396)) = d
	if a < l1 {
		e = l3
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+400)) = e
	return
}
func Fn2481(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 1
	return
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+236)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = l2
	if l1 != 0 {
		b = 64
	} else {
		b = 0
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+90)) = uint8(b)
	return c
}
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn2508(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+81)))
	return a
}
func Fn2512(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2522(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, e, f, b int32
	a = 0
	if l1 < a {
		b = a
	} else {
		d = *(*int32)(unsafe.Add(c, uint32(l0)+20))
		if d <= l1 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(l0)+16))
			f = *(*int32)(unsafe.Add(c, uint32(e+l1<<4)))
			b = f
		}
	}
	return b
}
func Fn2526(m *base.Module, l0 int32, l1 int32) int32 {
	return 19320292
}
func Fn2547(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2548(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2549(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = a
	return a
}
func Fn2554(m *base.Module, l0 int32, l1 int32) int32 {
	return 19320368
}
func Fn2555(m *base.Module, l0 int32, l1 int32) int32 {
	return 19320444
}
func Fn2559(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var b, c int32
	var d int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int64)(unsafe.Add(a, uint32(b)))
	if l1 <= d {
		*(*int64)(unsafe.Add(a, uint32(b))) = l1
		c = 0
	} else {
		c = 11
	}
	return c
}
func Fn2560(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	var c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	return 0
}
func Fn2565(m *base.Module, l0 int32) int32 {
	return 5633
}
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2686(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l0
	return
}
func Fn2804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = a
	return a
}
func Fn2822(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn2832(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return base.B2i32(a == 0)
}
func Fn2834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2851(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return base.B2i32(uint32(c) <= uint32(b))
}
func Fn2854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(a)
	return 2
}
func Fn3046(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - 1
	return
}
func Fn3049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 1
	return 0
}
func Fn3057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 169 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
		if b < d {
		} else {
			e = b + 1
			*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(e)
		}
	}
	return 0
}
func Fn3060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b&1 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+36))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if c != d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b & -4
		}
	}
	return 0
}
func Fn3246(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	return base.B2i32(l1 != a)
}
func Fn3261(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d int32
	var c, e int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		e = int64(*(*int32)(unsafe.Add(a, uint32(d))))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c - e
	} else {
	}
	return
}
func Fn3272(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3273(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3295(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d != 172 {
		a = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+6)))
		if e&16 != 0 {
			a = c
		} else {
			f = 0
			*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(f)
			a = 2
		}
	}
	return a
}
func Fn3333(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn3394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b&4096 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
		if d&32 == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = b | 64
		}
	}
	return 0
}
func Fn3403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d != 168 {
		a = c
	} else {
		e = int32(*(*int16)(unsafe.Add(b, uint32(l1)+32)))
		if 0 <= e {
			a = c
		} else {
			f = 1
			*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(f)
			a = 2
		}
	}
	return a
}
func Fn3511(m *base.Module, l0 int32) {
	return
}
func Fn3561(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12631(m, l0-8)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3563(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	return a
}
func Fn3564(m *base.Module, l0 int32) int32 {
	return (l0 + 7) & -8
}
func Fn3565(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3566(m *base.Module, l0 int32) {
	return
}
func Fn3568(m *base.Module, l0 int32) {
	base.MemoryFill(m, int32(20091360), int32(0), int32(100))
	return
}
func Fn3574(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	return a
}
func Fn3627(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	return a & 1
}
func Fn3662(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3738(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3766(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	return
}
func Fn3768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
}
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	if 0 < l3 {
		if l3 != 0 {
			b = *(*int32)(unsafe.Add(a, uint32(l1)))
			c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			base.MemoryCopy(m, b+c, l2, l3)
		} else {
		}
		d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = d + l3
	} else {
	}
	return
}
func Fn3787(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn3788(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	return d
}
func Fn3792(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+16))
	return c
}
func Fn3793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	b = 0
	if l1 < b {
		c = b
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		e = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if e <= l1 {
			c = b
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)+20))
			g = *(*int32)(unsafe.Add(a, uint32(f+l1<<2)))
			h = *(*int32)(unsafe.Add(a, uint32(g)+16))
			c = h
		}
	}
	return c
}
func Fn3801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b int32
	if l1&1 == 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	} else {
	}
	return 0
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b + 1
	return 0
}
func Fn3861(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return a
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn3868(m *base.Module, l0 int32) int32 {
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
	d = Fn12633(m, c, h)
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
	o = Fn3870(m, l, n, i, j)
	a = m.M
	b = m.StepsLeft
	k = o
e:
	m.StepsLeft = b
	return k
c:
	*(*int32)(unsafe.Add(a, _consts[52])) = 48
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
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d int32
	m.StepsLeft = a - 1
	c = Fn3870(m, l0, l1, l2, 61)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
		e = 0
		*(*uint8)(unsafe.Add(b, uint32(l2)+2)) = uint8(e)
		f = 12330
		*(*uint16)(unsafe.Add(b, uint32(l2))) = uint16(f)
		g = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
		if g != 42 {
		} else {
			h = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
			if h != 48 {
			} else {
				i = 49
				*(*uint8)(unsafe.Add(b, uint32(l2)+1)) = uint8(i)
			}
		}
		d = l2
	} else {
		d = c
	}
	m.StepsLeft = a
	return d
}
func Fn3889(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&8192 != 0 {
		return int32(uint32(a)>>15) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return c
}
func Fn3894(m *base.Module, l0 int32) int32 {
	return 128
}
func Fn3901(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&8192 != 0 {
		return int32(uint32(a)>>15) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return c
}
func Fn3918(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, f, d int32
	a = 0
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b&12288 == a {
		if b&16777216 != 0 {
			c = 12
		} else {
			c = 16
		}
		f = *(*int32)(unsafe.Add(e, uint32(l0+c)))
		d = f << 2
	} else {
		d = a
	}
	return d
}
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, b, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c&32 != 0 {
		b = l1 + 12
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		b = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+l2<<1&-4)))
	return e
}
func Fn3950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l2 | 1 + 2
}
func Fn3999(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4016(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&8192 != 0 {
		b = int32(uint32(a)>>15) & 127
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+12)))
		b = e
	}
	if b != 0 {
		c = 0
	} else {
		c = 6
	}
	return c
}
func Fn4071(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4114(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn4224(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn4238(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 6
	return
}
func Fn4240(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	return
}
func Fn4241(m *base.Module) {
	b := m.M
	var a int32
	a = 1
	*(*uint8)(unsafe.Add(b, _consts[59])) = uint8(a)
	return
}
func Fn4242(m *base.Module) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, _consts[60]))
	if a != 0 {
		b = a
	} else {
		b = 20100960
	}
	return b
}
func Fn4243(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[61]))
	return a
}
func Fn4252(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn4254(m *base.Module, l0 int32) {
	return
}
func Fn4265(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[62]))
	return a
}
func Fn4266(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[60]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4267(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[61]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4271(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[63])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn4282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l1 == 0 {
	} else {
		if l1&1 != 0 {
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			m.StepsLeft = a - 1
			Fn5740(m, l1, c<<2+8)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn4288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1+78))))
	if d&12 == 4 {
		c = *(*int32)(unsafe.Add(b, uint32(l1+16)))
		e = *(*int32)(unsafe.Add(b, uint32(c+12)))
		m.StepsLeft = a - 1
		Fn5643(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn5643(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l2 == 0 {
		m.StepsLeft = a - 1
		Fn5740(m, l1, 80)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4299(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return base.B2i32(a&8223 == 8194)
}
func Fn4300(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+91))))
	return a
}
func Fn4414(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4415(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn4462(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn4473(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4479(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn4498(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return base.B2i32(a&-2 == 19357584)
}
func Fn4500(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	return a & 16777215
}
func Fn4501(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+71))))
	return a & 1
}
func Fn4515(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	c = *(*int32)(unsafe.Add(a, uint32(b&16777215<<4)+uint32(_consts[64])))
	return base.B2i32(c == 0)
}
func Fn4522(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[65]))
	return a
}
func Fn4524(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+72)))
	return a & 1
}
func Fn4538(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[65]))
	if b == l0 {
		return 16971649
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c
}
func Fn4552(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 127 {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+uint32(_consts[66]))))
		a = b
	} else {
		a = l0
	}
	return a
}
func Fn4553(m *base.Module) int32 {
	return 0
}
func Fn4554(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[67]))
	return a
}
func Fn4555(m *base.Module) int32 {
	return 1
}
func Fn4556(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[68]))
	return a
}
func Fn4557(m *base.Module) int32 {
	return 2
}
func Fn4560(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[69]))
	return a
}
func Fn4581(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4739(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 10
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn4746(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = *(*int32)(unsafe.Add(c, _consts[70]))
	if d != 0 {
		b = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = *(*int32)(unsafe.Add(c, uint32(b+20)))
			m.StepsLeft = a - 1
			Fn12630(m, b)
			c = m.M
			a = m.StepsLeft
			if e != 0 {
				b = e
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4752(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4753(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[71]))))
	return int32(uint32(a)>>3) & 1
}
func Fn4754(m *base.Module) {
	return
}
func Fn4766(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[72]))
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	return d
}
func Fn4769(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[2]))
	if a == 0 {
	} else {
	}
	return
}
func Fn4787(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[72]))
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	return d
}
func Fn4801(m *base.Module, l0 int32) int32 {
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
	e = Fn11031(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	g = *(*int32)(unsafe.Add(b, uint32(e+28)))
	h = *(*int32)(unsafe.Add(b, uint32(g+244)))
	m.G0 = c + d
	m.StepsLeft = a
	return h
}
func Fn4803(m *base.Module, l0 int32) int32 {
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
	d = Fn11031(m)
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
func Fn4857(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn4941(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4954(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn4965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4967(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4971(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn4973(m *base.Module, l0 int32) int32 {
	return 8
}
func Fn4975(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn4984(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a int32
	_ = c
	c = 20082884
	a = *(*int32)(unsafe.Add(b, _consts[73]))
	*(*int32)(unsafe.Add(b, _consts[73])) = (l1^a^-1)&l0 ^ a
	return
}
func Fn4985(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[73]))
	return base.B2i32(int32(uint32(a)>>(uint(l0)%32))&1 == 0)
}
func Fn5002(m *base.Module, l0 int32) int32 {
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
	b = Fn9892(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5006(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[74])) = l0
	return
}
func Fn5010(m *base.Module) {
	a := m.M
	switch int32(-3) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[52])) = 28
	default:
		*(*int32)(unsafe.Add(a, _consts[75])) = 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5017(m *base.Module, l0 int32) int32 {
	var a, b int32
	if uint32(l0) <= 28 {
		if int32(1)<<(uint(l0)%32)&58785793 != 0 {
			a = 0
		} else {
			a = l0*10 + 19358624
		}
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn5048(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, i, e, o, f, p, j, g, q, h, r, k int32
	c = *(*int32)(unsafe.Add(a, _consts[76]))
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(d) {
		n = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[33])))
		i = n << 2
	} else {
		i = 0
	}
	m.StepsLeft = b - 1
	Fn5740(m, l, int32(int64(i)+int64(int32(12)<<(uint(d)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, c, 24)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, _consts[77]))
	o = *(*int32)(unsafe.Add(a, uint32(e+20)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(f) {
		p = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[33])))
		j = p << 2
	} else {
		j = 0
	}
	m.StepsLeft = b - 1
	Fn5740(m, o, int32(int64(j)+int64(int32(12)<<(uint(f)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, e, 24)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, _consts[78]))
	q = *(*int32)(unsafe.Add(a, uint32(g+20)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 5 <= uint32(h) {
		r = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[33])))
		k = r << 2
	} else {
		k = 0
	}
	m.StepsLeft = b - 1
	Fn5740(m, q, int32(int64(k)+int64(int32(12)<<(uint(h)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, g, 24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5051(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5080(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d-b)))
	return base.B2i32(e == 2)
}
func Fn5130(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[79]))
	return base.B2i32(l0 == a)
}
func Fn5148(m *base.Module, l0 int32) int32 {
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
	b = Fn9892(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5160(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[72]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn5187(m *base.Module) int32 {
	a := m.M
	var d, b, c, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e+16)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	m.G0 = b + 16
	return int32(uint32(g)>>10) & 1
}
func Fn5207(m *base.Module) int32 {
	b := m.M
	var d, a, c, e int32
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, _consts[72]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	e = *(*int32)(unsafe.Add(b, uint32(c+76)))
	m.G0 = a + 16
	return e
}
func Fn5212(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn11031(m)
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
func Fn5240(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[52]))
	return a
}
func Fn5241(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = l0
	return
}
func Fn5242(m *base.Module) int32 {
	return 20323188
}
func Fn5248(m *base.Module, l0 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn5317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5341(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l0
}
func Fn5352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, e, d, c int32
	if uint32(l1) <= uint32(l0) {
		c = l0
		goto a
	}
	b = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	if e != 47 {
		c = b
		goto a
	}
	d = b + 1
	if d != l1 {
		b = d
		goto b
	}
	c = l1
a:
	m.StepsLeft = a
	return c
}
func Fn5359(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(a == 47)
}
func Fn5452(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5453(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5460(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5461(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 52
	return -1
}
func Fn5498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn5505(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 52
	return -1
}
func Fn5506(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn5508(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
	return -1
}
func Fn5533(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+1404))) = l1
	return
}
func Fn5537(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(b+16))))
	return c
}
func Fn5548(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[72]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn5556(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b&-2)))
	return c
}
func Fn5567(m *base.Module, l0 int32) int32 {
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
		g = 16931124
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
	a = 16838055
a:
	return a
c:
	a = g
	goto a
D:
	j = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[80])))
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
	f = 16939024
G:
	a = f
	goto a
B:
	a = 16931970
	goto a
C:
	a = 16937596
	goto a
A:
	a = 16919549
	goto a
z:
	a = 16924021
	goto a
y:
	a = 16929838
	goto a
x:
	a = 16926535
	goto a
w:
	a = 16926761
	goto a
v:
	a = 16930728
	goto a
u:
	a = 16930359
	goto a
t:
	a = 16927125
	goto a
s:
	a = 16927833
	goto a
r:
	a = 16915546
	goto a
q:
	a = 16928593
	goto a
o:
	a = 16931678
	goto a
n:
	a = 16926544
	goto a
m:
	a = 16918522
	goto a
l:
	a = 16928561
	goto a
k:
	a = 16915256
	goto a
j:
	a = 16923704
	goto a
i:
	a = 16928973
	goto a
h:
	a = 16918662
	goto a
g:
	a = 16931601
	goto a
f:
	a = 16919493
	goto a
e:
	a = 16918646
	goto a
E:
	a = 16939024
	goto a
F:
	f = e
	goto G
}
func Fn5584(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+77))))
	if b == 1 {
		c = *(*int32)(unsafe.Add(a, uint32(l3)))
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+72))))
		*(*int32)(unsafe.Add(a, uint32(l3))) = c + d<<2 + 4
	} else {
	}
	return
}
func Fn5656(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[72]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return 0
}
func Fn5657(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[72]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn5663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
		e = *(*int32)(unsafe.Add(a, uint32(d+36)))
		b = base.B2i32(l0 == e)
	} else {
		b = 1
	}
	return b
}
func Fn5674(m *base.Module) int32 {
	return 1
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn5684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn5685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, i, r, j, s, y, e, z, k, A, B, l, C, D, E int32
	var F, G, H, c, f, I, n, t, o, u, J, g, K, p, L, N int32
	var q, O, P, Q, R, S, T, d, v, w int32
	h = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r == h {
		goto g
	}
	e = r
h:
	if e != 0 {
		goto i
	}
j:
	k = e
c:
	m.StepsLeft = b - 1
	A = Fn5522(m, k)
	a = m.M
	b = m.StepsLeft
	l = A
k:
	if l0 == 0 {
		c = l0
		goto a
	}
	if l0&3 != 0 {
		c = l0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == l {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if F&128 == 0 {
		c = l0
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G&31 != 30 {
		c = l0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = H
a:
	m.G0 = i + 16
	if c == l0 {
		goto l
	}
	w = 4
m:
	m.StepsLeft = b
	return w
n:
	B = *(*int32)(unsafe.Add(a, uint32(e+328)))
	l = B
	goto k
g:
	m.StepsLeft = b - 1
	j = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	if j == 0 {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if s == 0 {
		k = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == 0 {
		goto n
	}
	goto j
l:
	f = 0
	I = m.G0
	n = I - 16
	m.G0 = n
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == f {
		goto o
	}
	g = t
p:
	if g != 0 {
		goto q
	}
r:
	p = g
e:
	m.StepsLeft = b - 1
	L = Fn5522(m, p)
	a = m.M
	b = m.StepsLeft
	q = L
s:
	if l1 == 0 {
		d = l1
		goto b
	}
	if l1&3 != 0 {
		d = l1
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+36)))
	if Q == q {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if R&128 == 0 {
		d = l1
		goto b
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S&31 != 30 {
		d = l1
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = T
b:
	m.G0 = n + 16
	if d != l1 {
		goto t
	}
	v = f
u:
	w = v
	goto m
v:
	N = *(*int32)(unsafe.Add(a, uint32(g+328)))
	q = N
	goto s
o:
	m.StepsLeft = b - 1
	o = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = f
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if u == 0 {
		p = f
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+12)))
	g = J
	goto p
q:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K == 0 {
		goto v
	}
	goto r
t:
	v = 4
	goto u
}
func Fn5686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = Fn5522(m, j)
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
	K = Fn5522(m, p)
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
	i = Fn11031(m)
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
	o = Fn11031(m)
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
func Fn5688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn5689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn5707(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	a = l0 + 16
	b = int32(*(*uint16)(unsafe.Add(c, uint32(a))))
	d = b & 65527
	*(*uint16)(unsafe.Add(c, uint32(a))) = uint16(d)
	return b << 28 >> 31 & 6
}
func Fn5709(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	a = l0 + 16
	b = int32(*(*uint16)(unsafe.Add(c, uint32(a))))
	d = b | 8
	*(*uint16)(unsafe.Add(c, uint32(a))) = uint16(d)
	return b << 28 >> 31 & 6
}
func Fn5726(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[81])) = l1
	*(*int32)(unsafe.Add(a, _consts[82])) = l0
	return
}
func Fn5741(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12631(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5745(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12628(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12628(m, b)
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
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn5829(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn5830(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		Fn9923(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l1 == 0 {
		m.StepsLeft = a - 1
		Fn5740(m, l0, 80)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5842(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, d, c, b int32
	a = 0
	if l0 == a {
		b = a
	} else {
		if l0&3 != 0 {
			b = a
		} else {
			d = *(*int32)(unsafe.Add(e, uint32(l0)))
			if d&31 == 30 {
				c = 4
			} else {
				c = 0
			}
			b = c
		}
	}
	return b
}
func Fn5849(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+396)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+308)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+220)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return b + (c + (d + (e + f)))
}
func Fn5850(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+400)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+312)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	return b + (c + (d + (e + f)))
}
func Fn5879(m *base.Module, l0 int32) {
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
			g = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[33])))
			d = g << 2
		} else {
			d = 0
		}
		m.StepsLeft = a - 1
		Fn5740(m, f, int32(int64(d)+int64(int32(12)<<(uint(c)%32))))
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&32768 == 0 {
		b = int32(uint32(a)>>16) & 15
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+28)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn5928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn5937(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a&32768 == 0 {
		b = int32(uint32(a)>>16) & 15
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l0+28)))
		b = e
	}
	c = 1
	return b<<(uint(c)%32) | c
}
func Fn5938(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&32768 == 0 {
		return int32(uint32(a)>>16) & 15
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	return c
}
func Fn5939(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, f, c, d int32
	a = 0
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b&32768 == a {
		c = int32(uint32(b)>>16) & 15
	} else {
		f = *(*int32)(unsafe.Add(e, uint32(l0+28)))
		c = f
	}
	if c != 0 {
		d = a
	} else {
		d = 6
	}
	return d
}
func Fn5950(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 7 >> 31 & 6
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5966(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[83]))
	return a
}
func Fn5974(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5983(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, a int32
	b = 2
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			d = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+1)))
			if d&64 == 0 {
				a = b
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(l0+12)))
				a = e
			}
		}
	}
	return a
}
func Fn6018(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn6044(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	return 1
}
func Fn6085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn6115(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0&1 != 0 {
		return int32(uint32(l0) >> 17)
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn6129(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	return
}
func Fn6134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5740(m, l0, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn6139(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[72]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn6173(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, d, s, f, c, t, g, n, u, v, h, o, w, x, i, p int32
	var y, z, q, e, A, j, r, B, k int32
	l = 2
	if l0 == 0 {
		k = l
		goto a
	}
	d = 0
	s = m.G0
	f = s - 16
	if 174 < uint32(l0) {
		goto d
	}
	c = l0
e:
	if c == 0 {
		j = d
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(t) <= uint32(c) {
		j = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	n = g + 20
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if u&1 == 0 {
		goto f
	}
	h = n
g:
	o = int32(uint32(c) >> 9)
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(w) <= uint32(o) {
		e = d
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = *(*int32)(unsafe.Add(a, uint32(x+o<<2)))
	if i == 0 {
		e = d
		goto c
	}
	p = i + 20
	y = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if y&1 == 0 {
		goto h
	}
	q = p
i:
	e = q + c&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	if e == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = A
b:
	r = j
k:
	if r == 0 {
		k = l
		goto a
	}
	if l0&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	B = Fn9892(m, l0)
	a = m.M
	b = m.StepsLeft
	k = B
a:
	m.StepsLeft = b
	return k
d:
	c = int32(uint32(l0) >> 4)
	goto e
f:
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	h = v
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	q = z
	goto i
j:
	r = 0
	goto k
l:
	m.StepsLeft = b
	return l0<<8 | 14
}
func Fn6182(m *base.Module, l0 int32) {
	return
}
func Fn6183(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn6269(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn6292(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 20113364
	d = *(*int32)(unsafe.Add(a, _consts[86]))
	b = 20
	e = *(*int32)(unsafe.Add(a, uint32(d+b)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l0
	f = *(*int32)(unsafe.Add(a, _consts[86]))
	g = *(*int32)(unsafe.Add(a, uint32(f+b)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l0
	return
}
func Fn6302(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[86]))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, d, r, c, s, t, u, v, j, w, x, f, y, k, z, g int32
	var A, B, l, e, C, D, n, E, F, o, p, h, G, H, i int32
	q = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn6346(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn6389(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[87])) = l0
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
	d = Fn11031(m)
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
	g = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	o = *(*int32)(unsafe.Add(a, uint32(g+28)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	h = p
	goto f
}
func Fn6398(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	return c
}
func Fn6421(m *base.Module, l0 int32) int32 {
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
func Fn6428(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	a = 1
	return d<<(uint(a)%32) | a
}
func Fn6435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c+20)))
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = 1
	return e<<(uint(b)%32) | b
}
func Fn6440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn6444(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6513(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn6629(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, a, e, c int32
	b = *(*int32)(unsafe.Add(d, uint32(l0+8)))
	if b&512 != 0 {
		a = 16
	} else {
		a = 20
	}
	if b&6 != 0 {
		e = *(*int32)(unsafe.Add(d, uint32(l0+4)))
		c = e + a
	} else {
		c = a
	}
	return c
}
func Fn6631(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		base.MemoryCopy(m, c, d, b)
	} else {
	}
	return 0
}
func Fn6632(m *base.Module, l0 int32) {
	return
}
func Fn6670(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 5 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[88])))
		a = b
	} else {
		a = -1
	}
	return a
}
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2+l1<<2))) = l0
	return 0
}
func Fn6718(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[32]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, r, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn6797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == d {
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
		b = 2
	} else {
		b = 1
	}
	return b
}
func Fn6813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn6814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b&-2+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c - (d + e)
	return 0
}
func Fn6918(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, j, f, c, g, d, k, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if 5 <= uint32(b) {
			j = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[33])))
			f = j << 2
		} else {
			f = 0
		}
		c = int32(int64(int32(12)<<(uint(b)%32))+int64(f)) + 24
	} else {
		c = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		if 5 <= uint32(d) {
			k = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[33])))
			h = k << 2
		} else {
			h = 0
		}
		i = int32(int64(int32(12)<<(uint(d)%32))+int64(h)) + 24 + c
	} else {
		i = c
	}
	return i
}
func Fn6953(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5740(m, l0, 72)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6954(m *base.Module, l0 int32) int32 {
	return 72
}
func Fn7026(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, _consts[89])))
	return base.I32_extend16_s(a<<8) >> 14
}
func Fn7051(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	return c
}
func Fn7056(m *base.Module, l0 int32) int32 {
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
func Fn7064(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn7078(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[90]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[33])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5740(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5740(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7125(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[72]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn7129(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 20322896
	c = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	return c
}
func Fn7143(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, e, i, j, d, k, f, l int32
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	if g == 0 {
		b = *(*int32)(unsafe.Add(a, _consts[32]))
		h = *(*int32)(unsafe.Add(a, uint32(b+184)))
		e = *(*int32)(unsafe.Add(a, uint32(b+44)))
		if h != e {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b+188)))
			j = *(*int32)(unsafe.Add(a, uint32(b+48)))
			if i != j {
			} else {
				m.StepsLeft = c - 1
				Fn9990(m, b, e)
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
			Fn9972(m, b+40)
			a = m.M
			c = m.StepsLeft
		} else {
		}
	} else {
	}
	m.StepsLeft = c
	return 2
}
func Fn7158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return 0
}
func Fn7160(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f int32
	d = l0
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(f+260))) = uint8(d)
	m.G0 = b + 16
	return
}
func Fn7184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l1 == 0 {
	} else {
		if l1&3 != 0 {
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l1+4)))
			m.StepsLeft = a - 1
			Fn5740(m, l1, c<<2+8)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5740(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn7210(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[33])))
		c = d << 2
	} else {
		c = 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return int32(int64(int32(12)<<(uint(a)%32))+int64(c)) + 24 + e<<4
}
func Fn7298(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, g, l, h, i, n, o, e, p, f, q, j int32
	c = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 5 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c+20)))
		g = int32(int64(k) + int64(int32(12)<<(uint(d)%32)))
		if g == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[33])))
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
	e = *(*int32)(unsafe.Add(a, _consts[92]))
	p = *(*int32)(unsafe.Add(a, uint32(e+20)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(f) {
		q = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[33])))
		j = q << 2
	} else {
		j = 0
	}
	m.StepsLeft = b - 1
	Fn5740(m, p, int32(int64(j)+int64(int32(12)<<(uint(f)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, e, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[92])) = 0
	m.StepsLeft = b
	return
}
func Fn7302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1 << 8 & 32512
	return
}
func Fn7303(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 111 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[93])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn7308(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn7310(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	m.StepsLeft = a - 1
	Fn7311(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn7313(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = c&-32513 | l1<<8&32512
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn7329(m *base.Module, l0 int32) int32 {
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
func Fn7343(m *base.Module, l0 float64, l1 float64) int32 {
	var a int32
	if base.F64_ne(l0, l0)|base.F64_ne(l1, l1) != 0 {
		return 2
	}
	if base.F64_eq(l0, l1) != 0 {
		return 1
	}
	if base.F64_gt(l0, l1) != 0 {
		return 3
	}
	if base.F64_lt(l0, l1) != 0 {
		a = -1
	} else {
		a = 2
	}
	return a
}
func Fn7350(m *base.Module, l0 int32) int32 {
	d := m.M
	var a float64
	var b, c int32
	a = *(*float64)(unsafe.Add(d, uint32(l0+12)))
	if base.F64_lt(a, float64(0)) != 0 {
		b = -1
	} else {
		b = 3
	}
	if base.F64_ne(base.F64_abs(a), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = 2
	} else {
		c = b
	}
	return c
}
func Fn7351(m *base.Module, l0 int32) int32 {
	c := m.M
	var b int64
	var a int32
	b = *(*int64)(unsafe.Add(c, uint32(l0+12)))
	if uint64(b&9223372036854775807) < 9218868437227405312 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7380(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, f, g, e, h, b int32
	if l0&1 != 0 {
		goto b
	}
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d&16384 == c {
		goto c
	}
	if d&16744448 == 0 {
		goto d
	}
	e = l0 + 12
e:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	b = (c - h&1) & 6
a:
	return b
b:
	return l0 << 30 >> 31 & 6
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	e = g
	goto e
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	b = 0
	goto a
}
func Fn7414(m *base.Module, l0 int32) int32 {
	var a int32
	a = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(l0)))
	return a - base.B2i32(uint32(l0) < uint32(a*a))
}
func Fn7421(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn7464(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, g float64
	var j, b, h, i, c int32
	e = *(*float64)(unsafe.Add(d, uint32(l0+12)))
	j = m.G0
	b = j - 16
	m.G0 = b
	f = float64(0)
	if base.F64_eq(e, f) != 0 {
		g = f
	} else {
		g = e
	}
	*(*float64)(unsafe.Add(d, uint32(b)+8)) = g
	h = 8
	m.StepsLeft = a - 1
	i = Fn8451(m, b+h, h)
	d = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	c = 1
	m.StepsLeft = a
	return (int32(uint32(i)>>(uint(c)%32))&1073741824|i&1073741823)<<(uint(c)%32) | c
}
func Fn7469(m *base.Module, l0 int32) int32 {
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
func Fn7481(m *base.Module, l0 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn7488(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7489(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7493(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7502(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7503(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7504(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7505(m *base.Module, l0 int32) int32 {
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
	b = Fn9892(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7509(m *base.Module, l0 int32) int32 {
	a := m.M
	if l0 == 0 {
	} else {
		if l0&3 != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
		}
	}
	return l0
}
func Fn7513(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7514(m *base.Module, l0 int32) int32 {
	var a int32
	if l0&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if l2&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7517(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, d, b, g, e int32
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	f = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	if f&8220 != 0 {
		d = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			b = *(*int32)(unsafe.Add(c, uint32(d+20)))
			g = int32(*(*uint16)(unsafe.Add(c, uint32(b))))
			if g&8220 != 0 {
				d = b
				continue
			}
			break
			break
		}
		e = b
	} else {
		e = l0
	}
	m.StepsLeft = a
	return e
}
func Fn7531(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 3
}
func Fn7542(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = 0
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if c&2048 == a {
		b = a
		goto b
	}
a:
	b = 6
b:
	return b
}
func Fn7543(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[94]))
	return a
}
func Fn7544(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[95]))
	return a
}
func Fn7545(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[96]))
	return a
}
func Fn7546(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn7593(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7594(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7598(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn7601(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7612(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7613(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn7614(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7615(m *base.Module, l0 int32) int32 {
	return 6
}
func Fn7633(m *base.Module, l0 int32) int32 {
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
func Fn7637(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn7638(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7645(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, c, b int32
	if l1 == 0 {
		goto a
	}
	if l1&3 != 0 {
		goto a
	}
	a = 0
	c = *(*int32)(unsafe.Add(d, uint32(l1)))
	if c&2048 == a {
		b = a
		goto b
	}
a:
	b = 6
b:
	return b
}
func Fn7671(m *base.Module, l0 int32) {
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
		Fn5740(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7672(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a << 2
}
func Fn7692(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if t != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12630(m, e)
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
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	if z != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12630(m, l1)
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
	Fn5640(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn5522(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	m.StepsLeft = b - 1
	i = Fn11031(m)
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
	Fn5640(m, C, l1)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn5522(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, D, l1)
	a = m.M
	b = m.StepsLeft
	goto d
k:
	m.StepsLeft = b - 1
	l = Fn11031(m)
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
func Fn7903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7917(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d int32
	a = l0 + 256
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	d = c | 16
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(d)
	return
}
func Fn7919(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+156)))
	return a
}
func Fn7920(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0+240))))
	return int32(uint32(a)>>7) & 1
}
func Fn7921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 240
	c = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	d = c&65279 | l1<<8&256
	*(*uint16)(unsafe.Add(b, uint32(a))) = uint16(d)
	return l1
}
func Fn7976(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, e, a, b int32
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if uint32(d) <= 1 {
		e = *(*int32)(unsafe.Add(c, uint32(l0+8)))
		if e == l0+20 {
			a = 32
		} else {
			a = 16
		}
		b = a
	} else {
		b = 8
	}
	return b
}
func Fn7981(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = l0 + 20
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if d&1 == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		c = e
	} else {
		c = b
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	return f << 30 >> 31 & 6
}
func Fn7983(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5740(m, l0, 28)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7984(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn7987(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-3904) < 144)
}
func Fn8013(m *base.Module, l0 int32) int32 {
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
	b = Fn9892(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn8026(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn8040(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c == 3772 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		a = d
	} else {
		a = 0
	}
	return a
}
func Fn8052(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8120(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn8127(m *base.Module) {
	a := m.M
	var d, b, c, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(e+144))) = 2
	m.G0 = b + 16
	return
}
func Fn8129(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = -1
	return 0
}
func Fn8134(m *base.Module) {
	return
}
func Fn8147(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, g, n, o, h, b, i, c, p, j, q, r, e, f, s, t int32
	var w, k, x, u, v int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 0 {
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == 0 {
		goto c
	}
	o = 1
	h = l + o
	b = l1
	i = g - o
	c = n
d:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != p {
		e = b
		f = c
		goto a
	}
	if p == 0 {
		e = b
		f = c
		goto a
	}
	if i == 0 {
		e = b
		f = c
		goto a
	}
	j = 1
	q = b + j
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != 0 {
		h = h + j
		b = q
		i = i - j
		c = r
		goto d
	}
	e = q
	f = 0
a:
	s = e
	t = f
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	k = t - w
f:
	if k == 0 {
		goto g
	}
	v = k
h:
	m.StepsLeft = d
	return v
b:
	k = 0
	goto f
c:
	s = l1
	t = 0
	goto e
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g))))
	if x != 0 {
		goto i
	}
	u = 0
j:
	v = u
	goto h
i:
	u = -1
	goto j
}
func Fn8161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return b - c
}
func Fn8162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8204(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8221(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8222(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8223(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8224(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8231(m *base.Module) {
	return
}
func Fn8232(m *base.Module) {
	return
}
func Fn8235(m *base.Module, l0 int32) int32 {
	return 96
}
func Fn8259(m *base.Module) int32 {
	b := m.M
	var a int32
	a = 20083048
	*(*int32)(unsafe.Add(b, _consts[2])) = a
	return a
}
func Fn8273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	return
}
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c - 1
	return
}
func Fn8276(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	b = *(*int32)(unsafe.Add(a, uint32(d+228)))
	if b == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		f = *(*int32)(unsafe.Add(a, uint32(e+24)))
		c = f
	} else {
		c = b
	}
	return c
}
func Fn8289(m *base.Module, l0 int32) int32 {
	return l0 + 36
}
func Fn8303(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn8379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+256)))
	return c
}
func Fn8380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+260)))
	return c
}
func Fn8381(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+256)))
	return c
}
func Fn8391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn8392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = e
	} else {
		c = 0
	}
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	g = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if c == g {
		d = 6
	} else {
		d = 0
	}
	return d
}
func Fn8394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+80)))
	return c
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8416(m *base.Module, l0 int32) {
	return
}
func Fn8420(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[33])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5740(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5740(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5740(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8421(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 4
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[33])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 28
}
func Fn8439(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, _consts[97]))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn8445(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn8450(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[98]))
	return a + l0
}
func Fn8451(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, j, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, k, K, L, N, b, az, O, aA, P int64
	var aB, Q, aC, R, aD, S, aE, T, aF, l, U, f, V, W, g, X int64
	var d, Y, Z, h, aa, ab, ac, ad, i, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, c, n, ay int32
	o = *(*int64)(unsafe.Add(a, _consts[99]))
	p = o ^ 7816392313619706465
	q = o ^ 8317987319222330741
	ax = l1 & -8
	c = l0 + ax
	r = *(*int64)(unsafe.Add(a, _consts[100]))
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
func Fn8482(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8484(m *base.Module, l0 int32) int32 {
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
func Fn8486(m *base.Module, l0 int32) int32 {
	return 2508
}
func Fn8521(m *base.Module, l0 int32) int32 {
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
func Fn8601(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8602(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8603(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8604(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8621(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+12)))
	if a&1 != 0 {
		b = base.B2i32(1 < a)
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
		b = int32(uint32(e&32) >> 5)
	}
	if b != 0 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn8622(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0+12)))
	if a&1 != 0 {
		b = int32(uint32(a) >> 31)
	} else {
		e = int32(*(*uint8)(unsafe.Add(d, uint32(a)+1)))
		b = base.B2i32(e&32 == 0)
	}
	if b != 0 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn8628(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8635(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8658(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[32]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn8664(m *base.Module, l0 int32) {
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
func Fn8665(m *base.Module, l0 int32) int32 {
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
func Fn8744(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	if b&65536 != 0 {
		a = 6
		goto b
	}
a:
	a = 0
b:
	return a
}
func Fn8794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8800(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn8844(m *base.Module) int32 {
	return 0
}
func Fn8845(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[101])) = l0
	return 0
}
func Fn8860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -2
}
func Fn8861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn8863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return a
}
func Fn8865(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 255 < uint32(l0) {
		a = -400
	} else {
		a = 1
	}
	return a
}
func Fn8866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l1
}
func Fn8868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn8870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 127 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[103]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn8873(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8874(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 16777215 < uint32(l0) {
		return 4
	}
	if 65535 < uint32(l0) {
		return 3
	}
	if uint32(l0) < 256 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn8891(m *base.Module, l0 int32) {
	b := m.M
	var a int64
	a = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a
	*(*int64)(unsafe.Add(b, uint32(l0))) = a
	return
}
func Fn8907(m *base.Module, l0 int32) {
	return
}
func Fn8908(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[104])) = l0
	return
}
func Fn8909(m *base.Module, l0 int32) {
	return
}
func Fn8913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn12631(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	m.StepsLeft = a - 1
	Fn12631(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12631(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12631(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn8917(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a+12)))
	return c
}
func Fn8925(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn12631(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn12631(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8926(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn12628(m, 44)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		d = 8
		*(*int32)(unsafe.Add(c, uint32(b))) = d
		*(*int32)(unsafe.Add(c, uint32(b+d))) = l1
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l0
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn8928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn12628(m, 44)
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, uint32(b))) = 9
		*(*int32)(unsafe.Add(c, uint32(b+8))) = l1
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l0
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn8940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l2
	return
}
func Fn8981(m *base.Module) {
	return
}
func Fn8989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn8990(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, e, f, i, b, g int32
	h = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn8991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, e, f, j, b, g, k, h int32
	i = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[72]))
		*(*int32)(unsafe.Add(a, uint32(i-16)+12)) = d
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(d+28)))
		if f == e {
			b = e
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(f+12)))
			b = j
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+312)))
	if uint32(g) <= 6 {
		k = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[105])))
		h = k
	} else {
		h = 2
	}
	return h
}
func Fn8992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn8993(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[72]))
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
func Fn8995(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	return c
}
func Fn9024(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn9025(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn9062(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3750763034362895579
	return
}
func Fn9064(m *base.Module, l0 int32) int64 {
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
func Fn9069(m *base.Module, l0 int32) int32 {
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
func Fn9070(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7311(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5643(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9084(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 2
	*(*int32)(unsafe.Add(b, uint32(l0+244))) = a
	return a
}
func Fn9087(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+248)))
	if c == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+244)))
		a = d
	} else {
		a = 2
	}
	return a
}
func Fn9120(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn9121(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn9140(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn9218(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(8) << (uint(c) % 32)
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[33])))
		e = int32(int64(f<<2) + int64(d))
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn5740(m, g, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9219(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[33])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b)+int64(int32(8)<<(uint(a)%32))) - 24
}
func Fn9221(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn9229(m *base.Module) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[106]))
	d = *(*int32)(unsafe.Add(b, _consts[107]))
	if d != 0 {
		a = c
	} else {
		a = 0
	}
	return a
}
func Fn9230(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[108]))
	return a
}
func Fn9249(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, f, i, j, g, k, c int32
	d = 0
	h = *(*int32)(unsafe.Add(a, _consts[109]))
	b = *(*int32)(unsafe.Add(a, uint32(h+l0&524287*20)))
	if b == d {
		c = d
	} else {
		e = 1
		if b&e != 0 {
			c = e
		} else {
			f = b + 20
			i = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
			if i&1 == 0 {
				j = *(*int32)(unsafe.Add(a, uint32(f)))
				g = j
			} else {
				g = f
			}
			k = *(*int32)(unsafe.Add(a, uint32(g+4)))
			c = k
		}
	}
	return c
}
func Fn9253(m *base.Module) {
	return
}
func Fn9258(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[106]))
	d = *(*int32)(unsafe.Add(b, _consts[107]))
	if d != 0 {
		a = c << 4
	} else {
		a = 0
	}
	return a
}
func Fn9259(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[110])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn9260(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[110])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn9265(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[111]))
	return a
}
func Fn9272(m *base.Module) {
	a := m.M
	var c, d, b int32
	_ = c
	switch int32(-7) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[52])) = 28
		b = 4376
	default:
		c = 8
		d = *(*int32)(unsafe.Add(a, _consts[112]))
		*(*int32)(unsafe.Add(a, _consts[112])) = 4369
		b = d
	}
	if b == 4368 {
		switch int32(-7) {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[52])) = 28
		default:
			*(*int32)(unsafe.Add(a, _consts[112])) = 0
		}
	} else {
	}
	return
}
func Fn9284(m *base.Module, l0 int32) {
	return
}
func Fn9288(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9309(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9320(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[33])))
		b = d << 2
	} else {
		b = 0
	}
	return int32(int64(b) + int64(int32(12)<<(uint(a)%32)))
}
func Fn9321(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[33])))
		b = d << 2
	} else {
		b = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(b)) + 24
}
func Fn9349(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = l1*1520566272 | int32(uint32(l1*-862048943)>>15) ^ l0
	return int32(uint32(a*461845907)>>21) | a*967612416
}
func Fn9351(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = 16
	b = (int32(uint32(l0)>>(uint(a)%32)) ^ l0) * -2048144789
	c = (int32(uint32(b)>>13) ^ b) * -1028477387
	return int32(uint32(c)>>(uint(a)%32)) ^ c
}
func Fn9352(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn9355(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn9356(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn9364(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9368(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[33])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b) + int64(int32(8)<<(uint(a)%32)))
}
func Fn9383(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9384(m *base.Module, l0 int32) int32 {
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
func Fn9388(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = l0 + 20
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if d&1 == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		c = e
	} else {
		c = b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	return f
}
func Fn9394(m *base.Module, l0 int32) {
	return
}
func Fn9395(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5740(m, c, d<<3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9396(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a<<3 + 20
}
func Fn9397(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 1
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			c = *(*int32)(unsafe.Add(d, uint32(l0)))
			a = base.B2i32(c&1073876992 == 0)
		}
	}
	return a
}
func Fn9398(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d int32
	a = 0
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	if b&8192 == a {
		c = 0
		d = base.B2i32(l0&3 == c) & (int32(uint32(b)>>17) & base.B2i32(l0 != c))
	} else {
		d = a
	}
	return d
}
func Fn9405(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5740(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9422(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[113]))
	return base.B2i32(l0 == a)
}
func Fn9474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, c, b int32
	a = 0
	if l1 == a {
		b = a
	} else {
		if l1&3 != 0 {
			b = a
		} else {
			e = int32(*(*uint8)(unsafe.Add(d, uint32(l1)+1)))
			if e&1 != 0 {
				b = a
			} else {
				c = 1
				*(*uint8)(unsafe.Add(d, uint32(l2))) = uint8(c)
				b = c
			}
		}
	}
	return b
}
func Fn9617(m *base.Module, l0 int32) int32 {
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
func Fn9789(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d, e int32
	if l0 != 0 {
		b = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = *(*int32)(unsafe.Add(c, uint32(b+8)))
			e = *(*int32)(unsafe.Add(c, uint32(b)))
			m.StepsLeft = a - 1
			Fn5740(m, b, e+12)
			c = m.M
			a = m.StepsLeft
			if d != 0 {
				b = d
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9797(m *base.Module, l0 int32) {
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
		Fn5740(m, c, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9803(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&1040384 != 0 {
		return int32(uint32(a)>>13) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return c
}
func Fn9869(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(b, _consts[32]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, r, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn9887(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[114]))
	return base.B2i32(l0 == a)
}
func Fn9899(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[84]))
	return a - 1
}
func Fn9900(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 10) & base.B2i32(174 < uint32(l0))
}
func Fn9901(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 12) & base.B2i32(174 < uint32(l0))
}
func Fn9902(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 2) & base.B2i32(174 < uint32(l0))
}
func Fn9903(m *base.Module, l0 int32) int32 {
	var a int32
	if l0 != 146 {
		a = base.B2i32(l0&14 == 8) & base.B2i32(174 < uint32(l0))
	} else {
		a = 1
	}
	return a
}
func Fn9904(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(174 < uint32(l0))
}
func Fn9922(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn9923(m *base.Module, l0 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	if t != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12630(m, e)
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
	z = *(*int32)(unsafe.Add(a, _consts[32]))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12630(m, l0)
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
	Fn5640(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn5522(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
g:
	m.StepsLeft = b - 1
	i = Fn11031(m)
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
	Fn5640(m, C, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn5522(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, D, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	m.StepsLeft = b - 1
	l = Fn11031(m)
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
func Fn9924(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn9925(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn9933(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn9934(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 3
}
func Fn9943(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, f int32
	b = l0 + 20
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if d&1 == 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		c = e
	} else {
		c = b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	return f
}
func Fn9958(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn9960(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, e, n, h, f, g, i, o, c, p, q, d, r int32
	j = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5740(m, j, k<<2)
	b = m.M
	a = m.StepsLeft
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[32]))
	if n != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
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
	Fn5640(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5522(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn11031(m)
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
func Fn9961(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 8
}
func Fn9964(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		m.StepsLeft = a - 1
		Fn5740(m, l0, c<<3+8)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9965(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 8
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 8
}
func Fn9967(m *base.Module) {
	return
}
func Fn9969(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9970(m *base.Module, l0 int32) {
	return
}
func Fn9971(m *base.Module, l0 int32) {
	return
}
func Fn9972(m *base.Module, l0 int32) {
	return
}
func Fn9974(m *base.Module, l0 int32) {
	return
}
func Fn9975(m *base.Module, l0 int32) {
	return
}
func Fn9976(m *base.Module, l0 int32) {
	return
}
func Fn9977(m *base.Module, l0 int32) {
	return
}
func Fn9978(m *base.Module, l0 int32) {
	return
}
func Fn9979(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9981(m *base.Module) {
	return
}
func Fn9982(m *base.Module, l0 int32) {
	return
}
func Fn9983(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn9984(m *base.Module, l0 int32) {
	return
}
func Fn9985(m *base.Module, l0 int32) {
	return
}
func Fn9986(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn9987(m *base.Module, l0 int32) {
	return
}
func Fn9988(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9989(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9990(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9992(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9993(m *base.Module) int32 {
	return 0
}
func Fn9994(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn9995(m *base.Module, l0 int32) {
	return
}
func Fn10001(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[72]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn10030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a << 14 >> 31 & 6
}
func Fn10053(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	return 2
}
func Fn10071(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	return
}
func Fn10072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[115]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(c+100))) = b
	return
}
func Fn10088(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a - 4
	return
}
func Fn10104(m *base.Module) int32 {
	d := m.M
	var a, c, e, b int32
	a = 0
	c = *(*int32)(unsafe.Add(d, _consts[116]))
	if c == a {
		b = a
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(c+168)))
		if e != 0 {
			b = a
		} else {
			b = 1
		}
	}
	return b
}
func Fn10113(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, f, d int32
	a = 1
	b = l0 + 84
	c = int32(*(*uint8)(unsafe.Add(e, uint32(b))))
	if c&a == 0 {
		f = c | 1
		*(*uint8)(unsafe.Add(e, uint32(b))) = uint8(f)
		d = 0
	} else {
		d = a
	}
	return d
}
func Fn10114(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, b, e, c int32
	a = l0 + 84
	b = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	if b&1 != 0 {
		e = b & 254
		*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(e)
		c = 1
	} else {
		c = 0
	}
	return c
}
func Fn10129(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn10132(m *base.Module) {
	return
}
func Fn10133(m *base.Module) {
	return
}
func Fn10134(m *base.Module) {
	return
}
func Fn10137(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	c = *(*int32)(unsafe.Add(a, uint32(b+560)))
	return c
}
func Fn10150(m *base.Module) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[72]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	m.G0 = a + 16
	return
}
func Fn10155(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.G0 = b + 16
	return f
}
func Fn10216(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[32]))
	c = *(*int32)(unsafe.Add(a, uint32(b+572)))
	return c
}
func Fn10231(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10233(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		m.StepsLeft = a - 1
		Fn5740(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn5740(m, l0, 40)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10234(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 40
}
func Fn10238(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	if c != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		m.StepsLeft = a - 1
		Fn5740(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn5740(m, l0, 56)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10239(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 56
}
func Fn10240(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn10242(m *base.Module, l0 int32) {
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
	s = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn10253(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[117])) = a
	*(*uint8)(unsafe.Add(b, _consts[118])) = uint8(a)
	return
}
func Fn10385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5740(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn10404(m *base.Module, l0 int32) int32 {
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
func Fn10500(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10513(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[119]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[33])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5740(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5740(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10526(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10527(m *base.Module, l0 int32) {
	return
}
func Fn10528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 == 0 {
		return 2
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a
}
func Fn10529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	return
}
func Fn10546(m *base.Module, l0 int32) {
	return
}
func Fn10547(m *base.Module, l0 int32) int32 {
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
	b = Fn9892(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 8
	return 0
}
func Fn10663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10685(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	if l0 == 0 {
		a = l0
	} else {
		if l0&3 != 0 {
			a = l0
		} else {
			c = *(*int32)(unsafe.Add(b, uint32(l0)))
			if c&31 != 28 {
				a = l0
			} else {
				d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
				a = d
			}
		}
	}
	return a
}
func Fn10704(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10706(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 4
	e = *(*int32)(unsafe.Add(b, uint32(l0+d)))
	*(*int32)(unsafe.Add(b, uint32(c+d))) = e
	*(*int32)(unsafe.Add(b, uint32(e))) = c
	m.StepsLeft = a - 1
	Fn5740(m, l0, 44)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10707(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn10711(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[120]))
	return a
}
func Fn10712(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[120])) = l0
	return
}
func Fn10717(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, d, g, b, h, e int32
	f = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if f&2 == 0 {
		d = l0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			g = *(*int32)(unsafe.Add(c, uint32(d-4)))
			b = g & -4
			h = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
			if h&2 == 0 {
				d = b
				continue
			}
			break
			break
		}
		e = b
	} else {
		e = l0
	}
	m.StepsLeft = a
	return e
}
func Fn10718(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return int32(uint32(c)>>10) & 1
}
func Fn10722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var b, c, a int32
	b = 0
	if l0&255 != 14 {
		goto c
	}
b:
	a = 2
a:
	return a
c:
	if l0 == 0 {
		a = b
		goto a
	}
	if l0&3 != 0 {
		a = b
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if c&31 != 20 {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn10732(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = l0 + 8
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 28
	return
}
func Fn10781(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 4926
	return
}
func Fn10809(m *base.Module) {
	return
}
func Fn10817(m *base.Module, l0 int32) {
	return
}
func Fn10823(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn10826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn10841(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(b, uint32(c)))
	*(*int32)(unsafe.Add(b, uint32(c))) = e | 8388608
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = 12
	m.StepsLeft = a - 1
	Fn5740(m, l0, f*d+d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn10846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10861(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	if c != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		e = d | 64
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	} else {
	}
	return
}
func Fn10888(m *base.Module, l0 int32) int32 {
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
func Fn10903(m *base.Module, l0 int32) int32 {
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
	b = Fn9892(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn10948(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, _consts[32]))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[121]))))
	if c == 1 {
		base.MemoryFill(m, a+744, int32(0), int32(4093))
	} else {
	}
	return 2
}
func Fn10957(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 30 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[122])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn10993(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn11025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn11029(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[72]))
	return a
}
func Fn11030(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[72])) = l0
	return
}
func Fn11031(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[72]))
	return a
}
func Fn11034(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 20119912
	c = *(*int32)(unsafe.Add(a, _consts[123]))
	*(*int32)(unsafe.Add(a, _consts[123])) = c + 1
	return
}
func Fn11039(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, e int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f&2 == b {
		d = 4
		g = *(*int32)(unsafe.Add(a, uint32(c-d)))
		h = *(*int32)(unsafe.Add(a, uint32(g&-4+d)))
		e = h
	} else {
		e = b
	}
	return e
}
func Fn11084(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 4096
	return
}
func Fn11096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c int32
	if l1&1 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		if 5 <= uint32(b) {
			e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[33])))
			c = e<<2 + 24
		} else {
			c = 24
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = d + int32(int64(c)+int64(int32(8)<<(uint(b)%32)))
	} else {
	}
	return 0
}
func Fn11102(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	b = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if b == 0 {
		return 264
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	return d<<3 + 280
}
func Fn11103(m *base.Module, l0 int32) {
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
	r = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn11106(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn11107(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 2
	return
}
func Fn11113(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[124])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn11114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*uint8)(unsafe.Add(a, _consts[124])) = uint8(base.B2i32(l1&-3 != 0))
	return l1
}
func Fn11137(m *base.Module) {
	return
}
func Fn11138(m *base.Module) {
	return
}
func Fn11142(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, _consts[125])))
	return a
}
func Fn11262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 12
	m.StepsLeft = a - 1
	Fn5740(m, l0, d*b+b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn11264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 12
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + d*b + b
	return 0
}
func Fn11267(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[32]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12630(m, d)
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
	Fn5640(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5522(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5640(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn11031(m)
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
func Fn11268(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a << 2
}
func Fn11364(m *base.Module, l0 int32) {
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
	r = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn11370(m *base.Module, l0 int32) {
	return
}
func Fn11388(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(g, uint32(l0)))
	if b == 0 {
		m.StepsLeft = a
		return 0
	}
	c = 0
	d = b
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = c + 28
		f = *(*int32)(unsafe.Add(g, uint32(d+16)))
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return e
}
func Fn11448(m *base.Module) int32 {
	return 260
}
func Fn11481(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn11482(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn11483(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[33])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5740(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5740(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11484(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[33])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 24
}
func Fn11487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	q = Fn5522(m, h)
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
	g = Fn11031(m)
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
func Fn11489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11492(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[33])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5740(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5740(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11493(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[33])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 24
}
func Fn11495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, x, i, r, j, s, y, e, z, k, A, B, l, C, D, E int32
	var F, G, H, c, f, I, n, t, o, u, J, g, K, p, L, N int32
	var q, O, P, Q, R, S, T, d, v, w int32
	h = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r == h {
		goto g
	}
	e = r
h:
	if e != 0 {
		goto i
	}
j:
	k = e
c:
	m.StepsLeft = b - 1
	A = Fn5522(m, k)
	a = m.M
	b = m.StepsLeft
	l = A
k:
	if l0 == 0 {
		c = l0
		goto a
	}
	if l0&3 != 0 {
		c = l0
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == l {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if F&128 == 0 {
		c = l0
		goto a
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G&31 != 30 {
		c = l0
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = H
a:
	m.G0 = i + 16
	if c == l0 {
		goto l
	}
	w = 4
m:
	m.StepsLeft = b
	return w
n:
	B = *(*int32)(unsafe.Add(a, uint32(e+328)))
	l = B
	goto k
g:
	m.StepsLeft = b - 1
	j = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	if j == 0 {
		k = h
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if s == 0 {
		k = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+12)))
	e = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == 0 {
		goto n
	}
	goto j
l:
	f = 0
	I = m.G0
	n = I - 16
	m.G0 = n
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == f {
		goto o
	}
	g = t
p:
	if g != 0 {
		goto q
	}
r:
	p = g
e:
	m.StepsLeft = b - 1
	L = Fn5522(m, p)
	a = m.M
	b = m.StepsLeft
	q = L
s:
	if l1 == 0 {
		d = l1
		goto b
	}
	if l1&3 != 0 {
		d = l1
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if O == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+36)))
	if Q == q {
		goto f
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if R&128 == 0 {
		d = l1
		goto b
	}
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S&31 != 30 {
		d = l1
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = T
b:
	m.G0 = n + 16
	if d != l1 {
		goto t
	}
	v = f
u:
	w = v
	goto m
v:
	N = *(*int32)(unsafe.Add(a, uint32(g+328)))
	q = N
	goto s
o:
	m.StepsLeft = b - 1
	o = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = f
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if u == 0 {
		p = f
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+12)))
	g = J
	goto p
q:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	if K == 0 {
		goto v
	}
	goto r
t:
	v = 4
	goto u
}
func Fn11496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	A = Fn5522(m, j)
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
	K = Fn5522(m, p)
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
	i = Fn11031(m)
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
	o = Fn11031(m)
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
func Fn11498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11509(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn11510(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11517(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0&15)+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>4))+uint32(_consts[126]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	return
}
func Fn11531(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn11532(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5740(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11533(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5740(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5740(m, l0, 12)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11544(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&254 == 48)
}
func Fn11545(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn11546(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn11547(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[127]))))
	return int32(uint32(a&64) >> 6)
}
func Fn11560(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11561(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn11563(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11564(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn11565(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[128]))))
	return d
}
func Fn11566(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[128]))))
	return d
}
func Fn11567(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[128]))))
	return d
}
func Fn11568(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11597(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn11601(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11614(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = (l0 - 1) & 65535
	if uint32(a) <= 151 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[129])))
		b = c
	} else {
		b = 17014971
	}
	return b
}
func Fn11763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	return
}
func Fn11764(m *base.Module, l0 int32) int32 {
	return l0 + 8
}
func Fn11765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 8
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11767(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+47))) = uint8(a)
	return
}
func Fn11768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	return
}
func Fn11769(m *base.Module, l0 int32, l1 int32) {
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
func Fn11770(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+44))) = uint8(a)
	return
}
func Fn11772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn11540(m, l1+k, l)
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
func Fn11773(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c := m.M
	var a, o, g, i, p, j, h, k, l, n, q, e, r, s, d, b int32
	a = 0
	o = m.G0
	g = o - 16
	m.G0 = g
	i = 4
	if l0 == a {
		d = i
		goto b
	}
	if l1 == 3 {
		goto f
	}
	if uint32(l1) < 5 {
		b = a
		goto a
	}
	l = 4
	n = l1 - l
	m.StepsLeft = f - 1
	q = Fn11540(m, l0+l, n)
	c = m.M
	f = m.StepsLeft
	if q != n {
		goto d
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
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
	*(*int32)(unsafe.Add(c, uint32(g+12))) = d
	b = 1
a:
	m.G0 = g + 16
	m.StepsLeft = f
	return b
c:
	d = 3
	goto b
e:
	d = 4
	goto b
d:
	if l1 != 6 {
		b = a
		goto a
	}
	r = *(*int32)(unsafe.Add(c, uint32(l0)))
	if r != 1702125932 {
		b = a
		goto a
	}
	s = *(*int32)(unsafe.Add(c, uint32(l0+2)))
	if s != 1953719668 {
		b = a
		goto a
	}
	goto e
f:
	p = int32(*(*uint16)(unsafe.Add(c, uint32(l0))))
	switch p - 11827 {
	case 0:
		goto j
	case 1:
	default:
		b = a
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(c, uint32(l0+1))))
	if k == 12590 {
		d = i
		goto b
	}
	if k != 12334 {
		b = a
		goto a
	}
	goto c
j:
	j = 1
	h = int32(*(*uint16)(unsafe.Add(c, uint32(l0+j))))
	if h == 13102 {
		d = j
		goto b
	}
	if h == 13614 {
		goto c
	}
	if h == 13358 {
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
func Fn11774(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	return
}
func Fn11775(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 4
	return
}
func Fn11776(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+48))) = uint8(a)
	return
}
func Fn11777(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+49))) = uint8(a)
	return
}
func Fn11778(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+50))))
	return a
}
func Fn11779(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+50))) = uint8(a)
	return
}
func Fn11780(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+51))) = uint8(a)
	return
}
func Fn11781(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+46))))
	return a
}
func Fn11782(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+46))) = uint8(a)
	return
}
func Fn11783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l1
	return
}
func Fn11785(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	return a + l1*12
}
func Fn11786(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	return a + l1*12
}
func Fn11789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a + l1<<3
}
func Fn11790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a + l1<<3
}
func Fn11791(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(a)
	return
}
func Fn11794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = l1
	return
}
func Fn11795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+348))) = l1
	return
}
func Fn11796(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+352)))
	return a
}
func Fn11797(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	return a
}
func Fn11798(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+176)))
	return a
}
func Fn11799(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+452)))
	return a
}
func Fn11800(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn11802(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+336)))
	return base.B2i32(a == 19490268)
}
func Fn11804(m *base.Module, l0 int32) int32 {
	return l0 + 356
}
func Fn11805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11555(m, l0+364, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11807(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0+477))))
	return a
}
func Fn11808(m *base.Module, l0 int32) int32 {
	return l0 + 380
}
func Fn11809(m *base.Module, l0 int32) int32 {
	return l0 + 256
}
func Fn11811(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+484))))
	return a
}
func Fn11812(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+44)))
	return a
}
func Fn11813(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11814(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn11815(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11816(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+216)))
	return a
}
func Fn11817(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+220)))
	return a
}
func Fn11818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	var d int64
	b = *(*int32)(unsafe.Add(a, uint32(l1+240)))
	if uint32(b) <= uint32(l2) {
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+236)))
	d = *(*int64)(unsafe.Add(a, uint32(c+l2<<3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn11820(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+240)))
	return a
}
func Fn11821(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11822(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+12)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11823(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11824(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+244)))
	return a
}
func Fn11825(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+248)))
	return a
}
func Fn11826(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+276)))
	return a
}
func Fn11827(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+264)))
	return a
}
func Fn11828(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+280)))
	return a
}
func Fn11829(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+268)))
	return a
}
func Fn11830(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+372)))
	return a
}
func Fn11832(m *base.Module, l0 float64) int32 {
	return base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0)) >> 63))
}
func Fn11860(m *base.Module) int32 {
	return 16952642
}
func Fn11861(m *base.Module) int32 {
	return 18
}
func Fn11872(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, s, g, i, c, j, t, k, d, l, u, h, n, e, o, v int32
	var p, f, q, w int32
	r = *(*int32)(unsafe.Add(b, uint32(l0+432)))
	s = *(*int32)(unsafe.Add(b, uint32(l0+428)))
	m.StepsLeft = a - 1
	Fn5740(m, r, s)
	b = m.M
	a = m.StepsLeft
	g = l0 + 4
	i = *(*int32)(unsafe.Add(b, uint32(g)))
	if i != 0 {
		c = i
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			j = *(*int32)(unsafe.Add(b, uint32(c)))
			t = *(*int32)(unsafe.Add(b, uint32(c+4)))
			m.StepsLeft = a - 1
			Fn5740(m, c, t+12)
			b = m.M
			a = m.StepsLeft
			if j != 0 {
				c = j
				continue
			}
			break
			break
		}
	} else {
	}
	k = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if k != 0 {
		d = k
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = *(*int32)(unsafe.Add(b, uint32(d)))
			u = *(*int32)(unsafe.Add(b, uint32(d+4)))
			m.StepsLeft = a - 1
			Fn5740(m, d, u+12)
			b = m.M
			a = m.StepsLeft
			if l != 0 {
				d = l
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(g))) = 0
	h = l0 + 16
	n = *(*int32)(unsafe.Add(b, uint32(h)))
	if n != 0 {
		e = n
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			o = *(*int32)(unsafe.Add(b, uint32(e)))
			v = *(*int32)(unsafe.Add(b, uint32(e+4)))
			m.StepsLeft = a - 1
			Fn5740(m, e, v+12)
			b = m.M
			a = m.StepsLeft
			if o != 0 {
				e = o
				continue
			}
			break
			break
		}
	} else {
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	if p != 0 {
		f = p
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			q = *(*int32)(unsafe.Add(b, uint32(f)))
			w = *(*int32)(unsafe.Add(b, uint32(f+4)))
			m.StepsLeft = a - 1
			Fn5740(m, f, w+12)
			b = m.M
			a = m.StepsLeft
			if q != 0 {
				f = q
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(h))) = 0
	m.StepsLeft = a - 1
	Fn5740(m, l0, 576)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12165(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12166(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn12178(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12179(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, i, g, q, e, c, r, j, s, t, k, h, u, f, l int32
	var v, w, n, x, y, d int32
	var z, A, B, C int64
	m.StepsLeft = b - 1
	o = Fn11589(m, l2, l2+l3)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto d
	}
	if l4 == 0 {
		goto b
	}
	p = m.G0
	i = 16
	g = p - i
	m.G0 = g
	m.StepsLeft = b - 1
	q = Fn11771(m, l4, l5, g+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = g + i
	if q != 0 {
		goto b
	}
	m.StepsLeft = b
	return -2
d:
	m.StepsLeft = b
	return -1
b:
	e = 0
	c = l0 + l1 - l0
	if uint32(c-13) < 4294967285 {
		d = e
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	j = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(c)>>(uint(j)%32))))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c-j))))
	k = r | s<<8 | t<<16 | c<<24
	h = int32(uint32(k*1979160285)>>26) * 20
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[130])))
	if u != k {
		d = e
		goto a
	}
	if uint32(c) < 4 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	if 8 <= uint32(c) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if v != w {
		d = e
		goto a
	}
	n = c - 4
	x = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	y = *(*int32)(unsafe.Add(a, uint32(n+f)))
	if x != y {
		d = e
		goto a
	}
c:
	d = base.B2i32(h+19495552 != 0)
a:
	m.StepsLeft = b
	return d
e:
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	if z != A {
		d = e
		goto a
	}
	l = c - 8
	B = *(*int64)(unsafe.Add(a, uint32(l0+l)))
	C = *(*int64)(unsafe.Add(a, uint32(l+f)))
	if B == C {
		goto c
	}
	d = e
	goto a
}
func Fn12241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return a>>7 | 1
}
func Fn12243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a int32
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[6])))
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
		a = 0
	} else {
		a = -6
	}
	return a
}
func Fn12244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[6])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn12252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn12261(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	return a
}
func Fn12265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 28
	return -1
}
func Fn12266(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12267(m *base.Module) {
	return
}
func Fn12268(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12270(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12276(m *base.Module) int32 {
	return 0
}
func Fn12277(m *base.Module) int32 {
	return 0
}
func Fn12278(m *base.Module) int32 {
	return 0
}
func Fn12279(m *base.Module) int32 {
	return 0
}
func Fn12280(m *base.Module) int32 {
	return 0
}
func Fn12281(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return 0
}
func Fn12282(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn12283(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12284(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return 0
}
func Fn12285(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12287(m *base.Module) {
	return
}
func Fn12288(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	return -1
}
func Fn12295(m *base.Module) int32 {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, _consts[115])) = a
	return 0
}
func Fn12296(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[115]))
	return a
}
func Fn12300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	return
}
func Fn12303(m *base.Module) int32 {
	var a int32
	a = m.G0
	return a
}
func Fn12308(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn12309(m *base.Module, l0 int32) {
	return
}
func Fn12310(m *base.Module) {
	return
}
func Fn12311(m *base.Module) {
	return
}
func Fn12312(m *base.Module) {
	return
}
func Fn12313(m *base.Module) {
	return
}
func Fn12315(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = 16898360
	return -1
}
func Fn12316(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 20322896
	c = *(*int32)(unsafe.Add(a, _consts[91]))
	*(*int32)(unsafe.Add(a, _consts[91])) = 0
	return c
}
func Fn12317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = 16898315
	return 0
}
func Fn12318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = 16898338
	return 0
}
func Fn12320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if l1 != c {
		*(*int32)(unsafe.Add(b, _consts[52])) = 28
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a - 1
	Fn12631(m, l0-24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn12321(m *base.Module, l0 int32) {
	return
}
func Fn12322(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12327(m *base.Module, l0 int32) {
	return
}
func Fn12330(m *base.Module) int32 {
	return 42
}
func Fn12344(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[132]))
	return a
}
func Fn12346(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12631(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12347(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12630(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12349(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12350(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn12631(m, d)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn12631(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12631(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn12353(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn12354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(l1)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn12355(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	return a
}
func Fn12383(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0-4096, int32(20))
	if uint32(a) <= 11 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[133])))
		b = c
	} else {
		b = 0
	}
	return b
}
func Fn12463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 52
	return -1
}
func Fn12464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[52])) = 52
	return -1
}
func Fn12480(m *base.Module) {
	return
}
func Fn12485(m *base.Module, l0 int32) int32 {
	var a int32
	a = 16711935
	return base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
}
func Fn12486(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0)>>(uint(a)%32))) & 65535
}
func Fn12489(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, u, v, w, j, x, k, y, z, l, A, B int64
	var C, D, d, E, X, e, n, F, Y, f, o, G, Z, g, H, b int32
	var I, p, J, K, L, q, N, h, O, aa, r, P, Q, R, S, T int32
	var i, ab, U, V, ac, W, s int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	C = -1
	if uint64(t-67908586878892801) < 18310926899920143615 {
		s = C
	} else {
		u = t - 951868800
		v = 86400
		w = base.I64_div_s(u, v)
		j = u - w*v
		x = 63
		k = j>>(uint(x)%64) + w
		y = 146097
		z = base.I64_div_s(k, y)
		l = k - z*y
		D = base.I32_wrap_i64(l)
		if l < 0 {
			d = D + 146097
		} else {
			d = D
		}
		E = 36524
		X = base.I32_div_u_s(d, E)
		if uint32(d-146096) < uint32(E) {
			e = 3
		} else {
			e = X
		}
		n = e*-36524 + d
		F = 1461
		Y = base.I32_div_s(n, F)
		if uint32(n-36525) < uint32(F) {
			f = 24
		} else {
			f = Y
		}
		o = f*-1461 + n
		G = 365
		Z = base.I32_div_s(o, G)
		if uint32(o-1460) < uint32(G) {
			g = 3
		} else {
			g = Z
		}
		H = 31
		A = base.I64_rem_s(k+3, int64(7))
		b = g*-365 + o
		I = 0
		if H <= b {
			p = I
			J = b
			K = H
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				L = p + 1
				q = J - K
				N = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[134]))))
				if N <= q {
					p = L
					J = q
					K = N
					continue
				}
				break
				break
			}
			h = L
			O = q
		} else {
			h = I
			O = b
		}
		aa = base.B2i32(9 < uint32(h))
		B = (l>>(uint(x)%64)+z)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(aa)
		if uint64(B-2147483548) < 18446744069414584320 {
			s = C
		} else {
			r = 0
			P = 306
			if b < P {
				Q = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
			} else {
				Q = b - P
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = Q
			R = base.I32_wrap_i64(A)
			if A < 0 {
				S = R + 7
			} else {
				S = R
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = S
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = O + 1
			T = base.I32_wrap_i64(j)
			if j < 0 {
				i = T + 86400
			} else {
				i = T
			}
			ab = base.I32_div_u_s(i, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ab
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(B) + 100
			U = 60
			V = base.I32_div_u_s(i, U)
			ac = base.I32_rem_u_s(V, U)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ac
			if 9 < uint32(h) {
				W = -10
			} else {
				W = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = W + h
			*(*int32)(unsafe.Add(a, uint32(l1))) = i - V*60
			s = 0
		}
	}
	if s < 0 {
		*(*int32)(unsafe.Add(a, _consts[52])) = 61
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 20058310
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
	m.StepsLeft = c
	return l1
}
func Fn12490(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f int32
	var d, h int64
	e = 20323404
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 18310926899920143615 <= uint64(d-67908586878892801) {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, _consts[52])) = 61
	f = 0
c:
	m.StepsLeft = a
	return f
b:
	c = 0
	m.StepsLeft = a - 1
	Fn12488(m, d, c, 20323436, 20323440, c, 20323444)
	b = m.M
	a = m.StepsLeft
	h = int64(*(*int32)(unsafe.Add(b, _consts[135])))
	m.StepsLeft = a - 1
	g = Fn12487(m, d+h, e)
	b = m.M
	a = m.StepsLeft
	if c <= g {
		f = e
		goto c
	}
	goto a
	goto a
}
func Fn12493(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[136])))
	if l1 != 0 {
		b = a + 86400
	} else {
		b = a
	}
	if 1 < l0 {
		c = b
	} else {
		c = a
	}
	return c
}
func Fn12497(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn12499(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[137]))
	if b == 0 {
		*(*int32)(unsafe.Add(a, _consts[137])) = 20323268
	} else {
	}
	return l0
}
func Fn12501(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, o, g, x, p, f, q, d, r, s, e, h, j, t, y, u int32
	var v, w, k, i, z, A, B, b, l int32
	n = *(*int32)(unsafe.Add(c, _consts[137]))
	if n == 0 {
		goto f
	}
	g = n
g:
	if l0 == 14 {
		goto h
	}
	f = l0 >> 16
	q = 65535
	d = l0 & q
	if d != q {
		goto c
	}
	if 5 < f {
		goto c
	}
	r = *(*int32)(unsafe.Add(c, uint32(g+f<<2)))
	if r != 0 {
		goto i
	}
	s = 16938872
j:
	l = s
d:
	m.StepsLeft = a
	return l
f:
	o = 20323268
	*(*int32)(unsafe.Add(c, _consts[137])) = o
	g = o
	goto g
h:
	x = *(*int32)(unsafe.Add(c, uint32(g)))
	if x != 0 {
		goto k
	}
	p = 16928363
l:
	l = p
	goto d
k:
	p = 16947783
	goto l
c:
	e = 17014971
	switch f - 1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		b = e
	case 3:
		goto o
	case 4:
		goto p
	}
a:
	l = b
	goto d
i:
	s = r + 8
	goto j
e:
	z = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if z == 0 {
		b = i
		goto a
	}
	A = *(*int32)(unsafe.Add(c, uint32(g+f<<2)))
	m.StepsLeft = a - 1
	B = Fn12498(m, i, A)
	c = m.M
	a = m.StepsLeft
	b = B
	goto a
b:
	if d != 0 {
		goto q
	}
	k = h
r:
	if f == 1 {
		b = k
		goto a
	}
	i = k
	goto e
p:
	if 3 < uint32(d) {
		b = e
		goto a
	}
	h = 20059200
	goto b
o:
	if d == 0 {
		i = e
		goto e
	}
	b = e
	goto a
n:
	if 49 < uint32(d) {
		b = e
		goto a
	}
	h = 20058880
	goto b
m:
	if 1 < uint32(d) {
		b = e
		goto a
	}
	h = 20058870
	goto b
q:
	j = h
	t = d
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	y = Fn12614(m, j)
	c = m.M
	a = m.StepsLeft
	u = 1
	v = y + j + u
	w = t - u
	if w != 0 {
		j = v
		t = w
		goto s
	}
	k = v
	goto r
}
func Fn12515(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, t, u, v, j, k, l, w, x, d, g, y, z, A, B, C float64
	var n, D, o, c, p float64
	var h, i, E, q int64
	var e, r, s int32
	f = base.F64_add(l0, float64(-1416.0996898839683))
	h = base.I64_reinterpret_f64(f)
	e = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if uint32(e-969) < 63 {
		goto c
	}
	if uint32(e) < 969 {
		goto d
	}
	if uint32(e) < 1033 {
		r = 0
		goto b
	}
	if h == -4503599627370496 {
		goto e
	}
	if e == 2047 {
		goto f
	}
	if h < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	u = Fn12522(m, 0)
	a = m.M
	b = m.StepsLeft
	c = u
a:
	p = float64(2.247116418577895e+307)
	m.StepsLeft = b
	return base.F64_mul(base.F64_mul(c, p), p)
b:
	v = *(*float64)(unsafe.Add(a, _consts[138]))
	j = *(*float64)(unsafe.Add(a, _consts[139]))
	k = base.F64_add(base.F64_mul(f, v), j)
	l = base.F64_sub(k, j)
	w = *(*float64)(unsafe.Add(a, _consts[140]))
	x = *(*float64)(unsafe.Add(a, _consts[141]))
	d = base.F64_add(base.F64_mul(l, w), base.F64_add(base.F64_mul(l, x), f))
	g = base.F64_mul(d, d)
	y = *(*float64)(unsafe.Add(a, _consts[142]))
	z = *(*float64)(unsafe.Add(a, _consts[143]))
	A = *(*float64)(unsafe.Add(a, _consts[144]))
	B = *(*float64)(unsafe.Add(a, _consts[145]))
	i = base.I64_reinterpret_f64(k)
	s = base.I32_wrap_i64(i) << 4 & 2032
	C = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	n = base.F64_add(base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(d, y), z)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(d, A), B)), base.F64_add(C, d)))
	E = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	q = E + i<<45
	if r == 0 {
		goto h
	}
	o = base.F64_reinterpret_i64(q)
	c = base.F64_add(base.F64_mul(o, n), o)
	goto a
c:
	r = e
	goto b
d:
	c = float64(1)
	goto a
e:
	c = float64(0)
	goto a
f:
	c = base.F64_add(f, float64(1))
	goto a
g:
	m.StepsLeft = b - 1
	t = Fn12521(m, 0)
	a = m.M
	b = m.StepsLeft
	c = t
	goto a
h:
	m.StepsLeft = b - 1
	D = Fn12524(m, n, q, i)
	a = m.M
	b = m.StepsLeft
	c = D
	goto a
}
func Fn12520(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn12521(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn12522(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn12530(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn12532(m *base.Module, l0 int32) float64 {
	var a float64
	if l0 != 0 {
		a = math.Float64frombits(uint64(0xfff0000000000000))
	} else {
		a = math.Float64frombits(uint64(0x7ff0000000000000))
	}
	return a
}
func Fn12533(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn12576(m *base.Module) int32 {
	return 20323452
}
func Fn12578(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 20323452
	b = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = l0
	return l0
}
func Fn12595(m *base.Module, l0 int32, l1 int32) {
	if l1 != 0 {
		base.MemoryFill(m, l0, int32(0), l1)
	} else {
	}
	return
}
func Fn12602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, c, d, e int32
	b = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 0 {
		goto b
	}
	c = b - 1
	d = c + l0
	e = int32(*(*uint8)(unsafe.Add(f, uint32(d))))
	if e != l1&255 {
		b = c
		goto a
	}
	m.StepsLeft = a
	return d
b:
	m.StepsLeft = a
	return 0
}
func Fn12603(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
func Fn12609(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12611(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var y, e, z, f, A, n, g, B, h, c, o, p, q, r, i, s int32
	var t, u, j, v, w, C, d, x, k, l int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if y == 0 {
		goto d
	}
	e = l0 + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if z == 0 {
		d = e
		goto b
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if A == 0 {
		d = f
		goto b
	}
	n = 3
	g = l0 + n
	if g&n == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if B == 0 {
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
	o = c - 5
	p = c - 4
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = 4
	r = o + q
	i = p + q
	s = *(*int32)(unsafe.Add(b, uint32(i)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = i
		goto e
	}
	u = r
	j = i
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = 1
	w = u + v
	C = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if C != 0 {
		u = w
		j = j + v
		goto f
	}
	d = w
b:
	x = d - l0
g:
	k = x + 1
	m.StepsLeft = a - 1
	l = Fn12628(m, k)
	b = m.M
	a = m.StepsLeft
	if l == 0 {
		goto c
	}
	if k == 0 {
		goto c
	}
	base.MemoryCopy(m, l, l0, k)
c:
	m.StepsLeft = a
	return l
d:
	x = 0
	goto g
}
func Fn12612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var V, h, aH, A, aI, B, aJ, W, C, aK, L, i, X, Y, Z, aa int32
	var N, ab, ac, ad, O, ae, af, aL, o, ag, d, j, p, ah, ai, aj int32
	var D, q, ak, al, r, am, an, E, ao, s, ap, aq, t, ar, P, F int32
	var u, as, at, v, au, av, aw, e, c, f, g, aM, G, H, Q, R int32
	var ax, S, ay, az, T, w, x, y, k, l, n, I, J, aA, aB, U int32
	var aC, aD, aE, z, K, aN, aF, aG, aO int32
	m.StepsLeft = a - 1
	V = Fn12596(m, l0, 0, l2)
	b = m.M
	a = m.StepsLeft
	if V != 0 {
		goto h
	}
	h = l2
i:
	if h == l2 {
		goto j
	}
	d = l0 + h
	j = l2 - h
	if j == 0 {
		goto k
	}
	p = j - 1
	if (d^l1)&3 != 0 {
		goto l
	}
	ah = 0
	if l1&3 == ah {
		goto g
	}
	if p == 0 {
		goto g
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ai)
	if ai == 0 {
		goto m
	}
	aj = 1
	D = d + aj
	q = j - 2
	ak = 0
	al = base.B2i32(q != ak)
	r = l1 + aj
	if r&3 == ak {
		e = D
		c = r
		f = q
		g = al
		goto a
	}
	if q == 0 {
		e = D
		c = r
		f = q
		g = al
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	*(*uint8)(unsafe.Add(b, uint32(D))) = uint8(am)
	if am == 0 {
		k = D
		l = r
		n = q
		goto b
	}
	an = 2
	E = d + an
	ao = 3
	s = j - ao
	ap = 0
	aq = base.B2i32(s != ap)
	t = l1 + an
	if t&ao == ap {
		e = E
		c = t
		f = s
		g = aq
		goto a
	}
	if s == 0 {
		e = E
		c = t
		f = s
		g = aq
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	*(*uint8)(unsafe.Add(b, uint32(E))) = uint8(ar)
	if ar == 0 {
		k = E
		l = t
		n = s
		goto b
	}
	P = 3
	F = d + P
	u = j - 4
	as = 0
	at = base.B2i32(u != as)
	v = l1 + P
	if v&P == as {
		e = F
		c = v
		f = u
		g = at
		goto a
	}
	if u == 0 {
		e = F
		c = v
		f = u
		g = at
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(b, uint32(v))))
	*(*uint8)(unsafe.Add(b, uint32(F))) = uint8(au)
	if au == 0 {
		k = F
		l = v
		n = u
		goto b
	}
	av = 4
	aw = j - 5
	e = d + av
	c = l1 + av
	f = aw
	g = base.B2i32(aw != 0)
a:
	if g == 0 {
		z = e
		K = c
		goto e
	}
	aM = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if aM == 0 {
		w = e
		x = c
		y = f
		goto f
	}
	if uint32(f) < 4 {
		w = e
		x = c
		y = f
		goto f
	}
	G = e
	H = c
	Q = f
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = *(*int32)(unsafe.Add(b, uint32(H)))
	ax = -2139062144
	if (16843008-R|R)&ax != ax {
		k = G
		l = H
		n = Q
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(G))) = R
	S = 4
	ay = G + S
	az = H + S
	T = Q - S
	if 3 < uint32(T) {
		G = ay
		H = az
		Q = T
		goto n
	}
	w = ay
	x = az
	y = T
f:
	if y == 0 {
		z = w
		K = x
		goto e
	}
	k = w
	l = x
	n = y
b:
	I = k
	J = l
	aA = n
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aB = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	*(*uint8)(unsafe.Add(b, uint32(I))) = uint8(aB)
	if aB == 0 {
		z = I
		K = J
		goto e
	}
	U = 1
	aC = I + U
	aD = J + U
	aE = aA - U
	if aE != 0 {
		I = aC
		J = aD
		aA = aE
		goto o
	}
	z = aC
	K = aD
e:
	aN = 0
	*(*uint8)(unsafe.Add(b, uint32(z))) = uint8(aN)
	aF = z
	aG = K
p:
	m.StepsLeft = a - 1
	aO = Fn12614(m, aG)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return aO + (aF - d) + h
h:
	h = V - l0
	goto i
j:
	if l1&3 == 0 {
		i = l1
		goto c
	}
	aH = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if aH == 0 {
		goto q
	}
	A = l1 + 1
	if A&3 == 0 {
		i = A
		goto c
	}
	aI = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if aI == 0 {
		o = A
		goto d
	}
	B = l1 + 2
	if B&3 == 0 {
		i = B
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(B))))
	if aJ == 0 {
		o = B
		goto d
	}
	W = 3
	C = l1 + W
	if C&W == 0 {
		i = C
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(b, uint32(C))))
	if aK == 0 {
		o = C
		goto d
	}
	L = l1 + 4
	if L&3 != 0 {
		o = L
		goto d
	}
	i = L
c:
	X = i - 5
	Y = i - 4
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Z = 4
	aa = X + Z
	N = Y + Z
	ab = *(*int32)(unsafe.Add(b, uint32(N)))
	ac = -2139062144
	if (16843008-ab|ab)&ac == ac {
		X = aa
		Y = N
		goto r
	}
	ad = aa
	O = N
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = 1
	af = ad + ae
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(O))))
	if aL != 0 {
		ad = af
		O = O + ae
		goto s
	}
	o = af
d:
	ag = o - l1
t:
	m.StepsLeft = a
	return ag + h
q:
	ag = 0
	goto t
k:
	aF = d
	aG = l1
	goto p
l:
	w = d
	x = l1
	y = p
	goto f
g:
	e = d
	c = l1
	f = p
	g = base.B2i32(p != ah)
	goto a
m:
	k = d
	l = l1
	n = p
	goto b
}
func Fn12618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12620(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn12606(m, l0, base.I32_extend8_s(f))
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
func Fn12621(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12630(m *base.Module, l0 int32) {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[149]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[150]))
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
	*(*int32)(unsafe.Add(a, _consts[151])) = i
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
	at = *(*int32)(unsafe.Add(a, _consts[152]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto o
	}
	if r != 31 {
		goto p
	}
	av = 0
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153])))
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
	a6 = 20325576
	a7 = *(*int32)(unsafe.Add(a, _consts[154]))
	aH = a7 - 1
	if aH != 0 {
		goto v
	}
	aI = -1
w:
	*(*int32)(unsafe.Add(a, _consts[154])) = aI
	goto b
e:
	if s == 0 {
		e = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153])))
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
	aL = 20325544
	aM = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[153]))) = g
	if g != 0 {
		goto A
	}
	aO = 20325548
	aP = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = aP & base.I32_rotl(int32(-2), aa)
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
	*(*int32)(unsafe.Add(a, _consts[151])) = v
	goto d
f:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[153])))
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
	aR = *(*int32)(unsafe.Add(a, _consts[156]))
	if aR == d {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[150]))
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
	*(*int32)(unsafe.Add(a, _consts[156])) = b
	aS = 20325556
	aT = *(*int32)(unsafe.Add(a, _consts[157]))
	ac = aT + e
	*(*int32)(unsafe.Add(a, _consts[157])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[150]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = ad
	*(*int32)(unsafe.Add(a, _consts[150])) = ad
	goto d
R:
	*(*int32)(unsafe.Add(a, _consts[150])) = b
	aV = 20325552
	aW = *(*int32)(unsafe.Add(a, _consts[151]))
	B = aW + e
	*(*int32)(unsafe.Add(a, _consts[151])) = B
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
	aX = 20325544
	aY = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[155])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[153]))) = h
	if h != 0 {
		goto M
	}
	a0 = 20325548
	a1 = *(*int32)(unsafe.Add(a, _consts[152]))
	*(*int32)(unsafe.Add(a, _consts[152])) = a1 & base.I32_rotl(int32(-2), am)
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
	ao = N + 20325584
	ap = *(*int32)(unsafe.Add(a, _consts[155]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158])))
	O = a3
X:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto d
W:
	*(*int32)(unsafe.Add(a, _consts[155])) = int32(int64(aq) | int64(ap))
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
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153]))) = b
	*(*int32)(unsafe.Add(a, _consts[152])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 20325848
	aA = 8
	goto t
p:
	av = 25 - int32(uint32(r)>>1)
	goto q
v:
	aI = aH
	goto w
}
func Fn12637(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if l0 == 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(e, uint32(l0-4)))
	b = a & 3
	if b == 1 {
		goto a
	}
	c = -8
	if b != 0 {
		goto b
	}
	d = c
c:
	return a&c + d
a:
	return 0
b:
	d = -4
	goto c
}
func Fn12649(m *base.Module) int32 {
	return 0
}
func Fn12650(m *base.Module) int32 {
	return 0
}
func Fn12655(m *base.Module, l0 int32) {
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
func Fn12656(m *base.Module) {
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
func Fn12658(m *base.Module) {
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
func Fn12659(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}

//go:noinline
func dynamicOffset(i int32) int32 { return i }
