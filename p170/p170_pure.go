package p170

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p160"
	"math"
	"unsafe"
)

func Fn35(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, n, o, p, q, r, s, c, t, d, e, u, v, w, x, y int32
	var z, A, B, f, g, C, D, E, F, G, H, I, J, K, h, L int32
	var N, O, P, Q, R, S, T, i, U, V, W, X, Y, Z, j, aa int32
	var ab, ac, k, ad, ae, af, ag, ah int32
	_ = C
	l = m.G1
	if l == 2 {
		goto e
	}
	c = 0
f:
	t = m.G1
	d = 0
	if base.B2i32(t == d)|base.B2i32(c == d) != 0 {
		goto g
	}
h:
	K = m.G1
	if base.B2i32(K == 0)|base.B2i32(c == 1) != 0 {
		goto i
	}
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
a:
	m.StepsLeft = b
	return
b:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = k
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	m.StepsLeft = b
	return
e:
	n = m.G2
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p - 4
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	c = s
	goto f
g:
	e = 0
	u = m.G1
	v = m.G1
	if v == 2 {
		goto l
	}
	f = e
m:
	if base.B2i32(u == e)|base.B2i32(f == 0) != 0 {
		goto n
	}
c:
	J = m.G1
	if J == 1 {
		k = 0
		goto b
	}
	goto h
o:
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I + 4
	goto c
l:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 4
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	f = B
	goto m
n:
	g = 1
	m.StepsLeft = b - 1
	C = Fn12351(m, g, 0, 20306280)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == g {
		goto o
	}
	goto c
i:
	h = 0
	L = m.G1
	N = m.G1
	if N == 2 {
		goto p
	}
	i = h
q:
	if base.B2i32(L == h)|base.B2i32(i == 0) != 0 {
		goto r
	}
d:
	j = 1
	aa = m.G1
	if aa == j {
		k = j
		goto b
	}
	goto j
s:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	goto d
p:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	i = T
	goto q
r:
	m.StepsLeft = b - 1
	Fn12406(m)
	a = m.M
	b = m.StepsLeft
	U = m.G1
	if U == 1 {
		goto s
	}
	goto d
k:
	m.StepsLeft = b - 1
	ac = Fn12265(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ac
	goto a
	goto a
}
func Fn37(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12590(m, l0)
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
	Fn12593(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn44(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, l, n, o, p, q, r, s, t, f, g, u, v, w, x, y int32
	var z, A, h, B, C, D, E, F, G, H, i, I, J, c, d, K int32
	var j, L, N, O, P, Q, R, S, k, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	e = 0
	l = m.G1
	n = m.G1
	if n == 2 {
		goto a
	}
	f = e
b:
	if base.B2i32(l == e)|base.B2i32(f == 0) != 0 {
		goto c
	}
d:
	Z = m.G1
	if Z == 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	m.StepsLeft = b
	return
a:
	o = m.G2
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o))) = q - 4
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	f = t
	goto b
c:
	g = 0
	u = m.G1
	if u == 2 {
		goto g
	}
	h = g
h:
	B = m.G1
	if B == 2 {
		goto i
	}
	i = g
j:
	I = m.G1
	if I == 0 {
		goto k
	}
	d = h
l:
	K = m.G1
	j = 0
	if base.B2i32(K == j)|base.B2i32(i == j) != 0 {
		goto m
	}
n:
	N = m.G1
	if N == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 1 {
		goto f
	}
	goto d
g:
	v = m.G2
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(v))) = x - 4
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = A
	goto h
q:
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	k = 4
	*(*int32)(unsafe.Add(a, uint32(Q))) = S + k
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + k
	goto p
i:
	C = m.G2
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C))) = E - 4
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	i = H
	goto j
k:
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16860199
	d = c
	goto l
m:
	m.StepsLeft = b - 1
	Fn12304(m, 16982984, d)
	a = m.M
	b = m.StepsLeft
	L = m.G1
	if L == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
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
	f = int32(*(*uint8)(unsafe.Add(b, _consts[1])))
	if f == 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, _consts[1])) = uint8(c)
		m.StepsLeft = a - 1
		d = Fn12252(m, c, 5, 20075264)
		b = m.M
		a = m.StepsLeft
		*(*int32)(unsafe.Add(b, _consts[2])) = d
		e = base.I64_extend_i32_s(d)
	} else {
		e = 0
	}
	m.StepsLeft = a
	return e
}
func Fn58(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var d, g, h, e, f, i, j, a int32
	d = 2
	if l1 == 0 {
		a = d
		goto a
	}
	if l1&3 != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l1)))
	if g&31 != 12 {
		a = d
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	e = h & -2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e != 17014560 {
		goto c
	}
	i = *(*int32)(unsafe.Add(c, uint32(l1)+20))
	j = *(*int32)(unsafe.Add(c, uint32(i)))
	a = j
a:
	m.StepsLeft = b
	return a
c:
	f = *(*int32)(unsafe.Add(c, uint32(e)+52))
	if f != 0 {
		e = f
		goto b
	}
	a = d
	goto a
}
func Fn60(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, f, e, i, j, k, c int32
	d = 0
	if l0 != 1 {
		c = d
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[2]))
		if g == 0 {
			c = d
		} else {
			*(*int32)(unsafe.Add(a, _consts[3])) = l1
			*(*int32)(unsafe.Add(a, _consts[4])) = base.B2i32(l3 == 1)
			h = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
			if h != 0 {
				f = l2
			} else {
				f = 16966275
			}
			*(*int32)(unsafe.Add(a, _consts[5])) = f
			e = 0
			m.StepsLeft = b - 1
			i = Fn12252(m, 6, e, e)
			a = m.M
			b = m.StepsLeft
			if i == e {
				c = d
			} else {
				j = *(*int32)(unsafe.Add(a, _consts[6]))
				*(*int32)(unsafe.Add(a, uint32(l4))) = j
				k = *(*int32)(unsafe.Add(a, _consts[7]))
				c = k
			}
		}
	}
	m.StepsLeft = b
	return c
}
func Fn64(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, f, b, g, c int32
	e = -1
	if l0 != 1 {
		c = e
	} else {
		f = *(*int32)(unsafe.Add(d, _consts[2]))
		if f == 0 {
			c = e
		} else {
			b = 0
			*(*int32)(unsafe.Add(d, _consts[2])) = b
			m.StepsLeft = a - 1
			g = Fn12252(m, 9, b, b)
			d = m.M
			a = m.StepsLeft
			c = g
		}
	}
	m.StepsLeft = a
	return c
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
	t = *(*int32)(unsafe.Add(a, _consts[8]))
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
	A = Fn5502(m, l)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	v = *(*int32)(unsafe.Add(a, _consts[8]))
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
	L = Fn5502(m, r)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	k = Fn10996(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	q = Fn10996(m)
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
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
		Fn5720(m, c, d<<4)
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
		Fn5720(m, c, d<<2)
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
func Fn142(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, n, u, e, o, p, c, h, v, i, q, j, r, w, f, x int32
	var k, y, z, l, A, B, C, D, E, F, d, s, t, G int32
	g = 0
	if l0 == g {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u == 0 {
		goto b
	}
	e = g
	o = n
	p = g
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+o)))
	h = 0
	v = m.G0
	i = v - 16
	m.G0 = i
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == h {
		goto g
	}
	f = q
h:
	if f != 0 {
		goto i
	}
c:
	k = f
d:
	m.StepsLeft = b - 1
	y = Fn5502(m, k)
	a = m.M
	b = m.StepsLeft
	l = y
j:
	if c == 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	C = *(*int32)(unsafe.Add(a, uint32(B+36)))
	if C == l {
		goto e
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	if D&128 == 0 {
		d = c
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 30 {
		d = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = F
a:
	m.G0 = i + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(s+e))) = d
	t = p + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(t) < uint32(G) {
		e = e + 4
		o = s
		p = t
		goto f
	}
b:
	m.StepsLeft = b
	return
k:
	z = *(*int32)(unsafe.Add(a, uint32(f+328)))
	l = z
	goto j
g:
	m.StepsLeft = b - 1
	j = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	if j == 0 {
		k = h
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+28)))
	if r == 0 {
		k = h
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(r+12)))
	f = w
	goto h
i:
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	if x == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn144(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+340))
	e = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	m.StepsLeft = a - 1
	Fn5720(m, d, e<<2)
	b = m.M
	a = m.StepsLeft
	c = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+340)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l0)+356))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+348))
	m.StepsLeft = a - 1
	Fn5720(m, f, g<<4)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0)+356)) = c
	m.StepsLeft = a
	return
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
			Fn5720(m, d, f)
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
func Fn201(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, aw, z, ai, A, aj, ax, r, ay, B, az, aA, C, aB, aC int32
	var aD, aE, aF, aG, j, d, D, aH, E, ak, F, al, aI, s, aJ, G int32
	var aK, aL, H, aM, aN, aO, aP, aQ, aR, k, e, I, aS, J, am, K int32
	var an, aT, t, aU, L, aV, aW, N, aX, aY, aZ, a0, a1, a2, l, f int32
	var O, a3, P, ao, Q, ap, a4, u, a5, R, a6, a7, S, a8, a9, ba int32
	var bb, bc, bd, n, g, T, be, U, aq, V, ar, bf, v, bg, W, bh int32
	var bi, X, bj, bk, bl, bm, bn, bo, o, h, Y, bp, Z, as, aa, at int32
	var bq, w, br, ab, bs, bt, ac, bu, bv, bw, bx, by, bz, p, i, ad int32
	var bA, ae, au, af, av, bB, x, bC, ag, bD, bE, ah, bF, bG, bH, bI int32
	var bJ, bK, q int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = 0
	aw = m.G0
	z = aw - 16
	m.G0 = z
	ai = *(*int32)(unsafe.Add(a, _consts[8]))
	if ai == y {
		goto w
	}
	r = ai
x:
	if r != 0 {
		goto y
	}
z:
	B = r
h:
	m.StepsLeft = b - 1
	az = Fn5502(m, B)
	a = m.M
	b = m.StepsLeft
	C = az
A:
	if c == 0 {
		j = c
		goto a
	}
	if c&3 != 0 {
		j = c
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aB == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+36)))
	if aD == C {
		goto i
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if aE&128 == 0 {
		j = c
		goto a
	}
i:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF&31 != 30 {
		j = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = aG
a:
	m.G0 = z + 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = 0
	aH = m.G0
	E = aH - 16
	m.G0 = E
	ak = *(*int32)(unsafe.Add(a, _consts[8]))
	if ak == D {
		goto B
	}
	s = ak
C:
	if s != 0 {
		goto D
	}
E:
	G = s
j:
	m.StepsLeft = b - 1
	aK = Fn5502(m, G)
	a = m.M
	b = m.StepsLeft
	H = aK
F:
	if d == 0 {
		k = d
		goto b
	}
	if d&3 != 0 {
		k = d
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aM == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+36)))
	if aO == H {
		goto k
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if aP&128 == 0 {
		k = d
		goto b
	}
k:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ&31 != 30 {
		k = d
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	k = aR
b:
	m.G0 = E + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	I = 0
	aS = m.G0
	J = aS - 16
	m.G0 = J
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	if am == I {
		goto G
	}
	t = am
H:
	if t != 0 {
		goto I
	}
J:
	L = t
l:
	m.StepsLeft = b - 1
	aV = Fn5502(m, L)
	a = m.M
	b = m.StepsLeft
	N = aV
K:
	if e == 0 {
		l = e
		goto c
	}
	if e&3 != 0 {
		l = e
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aX == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY+36)))
	if aZ == N {
		goto m
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if a0&128 == 0 {
		l = e
		goto c
	}
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a1&31 != 30 {
		l = e
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	l = a2
c:
	m.G0 = J + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = 0
	a3 = m.G0
	P = a3 - 16
	m.G0 = P
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	if ao == O {
		goto L
	}
	u = ao
M:
	if u != 0 {
		goto N
	}
O:
	R = u
n:
	m.StepsLeft = b - 1
	a6 = Fn5502(m, R)
	a = m.M
	b = m.StepsLeft
	S = a6
P:
	if f == 0 {
		n = f
		goto d
	}
	if f&3 != 0 {
		n = f
		goto d
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if a8 == 0 {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9+36)))
	if ba == S {
		goto o
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if bb&128 == 0 {
		n = f
		goto d
	}
o:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc&31 != 30 {
		n = f
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(f+8)))
	n = bd
d:
	m.G0 = P + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	T = 0
	be = m.G0
	U = be - 16
	m.G0 = U
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq == T {
		goto Q
	}
	v = aq
R:
	if v != 0 {
		goto S
	}
T:
	W = v
p:
	m.StepsLeft = b - 1
	bh = Fn5502(m, W)
	a = m.M
	b = m.StepsLeft
	X = bh
U:
	if g == 0 {
		o = g
		goto e
	}
	if g&3 != 0 {
		o = g
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bj == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+36)))
	if bl == X {
		goto q
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if bm&128 == 0 {
		o = g
		goto e
	}
q:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if bn&31 != 30 {
		o = g
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g+8)))
	o = bo
e:
	m.G0 = U + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = o
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 0
	bp = m.G0
	Z = bp - 16
	m.G0 = Z
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	if as == Y {
		goto V
	}
	w = as
W:
	if w != 0 {
		goto X
	}
Y:
	ab = w
r:
	m.StepsLeft = b - 1
	bs = Fn5502(m, ab)
	a = m.M
	b = m.StepsLeft
	ac = bs
Z:
	if h == 0 {
		p = h
		goto f
	}
	if h&3 != 0 {
		p = h
		goto f
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bu == 0 {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+36)))
	if bw == ac {
		goto s
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if bx&128 == 0 {
		p = h
		goto f
	}
s:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if by&31 != 30 {
		p = h
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h+8)))
	p = bz
f:
	m.G0 = Z + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ad = 0
	bA = m.G0
	ae = bA - 16
	m.G0 = ae
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	if au == ad {
		goto aa
	}
	x = au
ab:
	if x != 0 {
		goto ac
	}
t:
	ag = x
u:
	m.StepsLeft = b - 1
	bD = Fn5502(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = bD
ad:
	if i == 0 {
		q = i
		goto g
	}
	if i&3 != 0 {
		q = i
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bF == 0 {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+36)))
	if bH == ah {
		goto v
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if bI&128 == 0 {
		q = i
		goto g
	}
v:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if bJ&31 != 30 {
		q = i
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(i+8)))
	q = bK
g:
	m.G0 = ae + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = q
	m.StepsLeft = b
	return
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(r+328)))
	C = aA
	goto A
w:
	m.StepsLeft = b - 1
	A = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = A
	if A == 0 {
		B = y
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if aj == 0 {
		B = y
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	r = ax
	goto x
y:
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	if ay == 0 {
		goto ae
	}
	goto z
af:
	aL = *(*int32)(unsafe.Add(a, uint32(s+328)))
	H = aL
	goto F
B:
	m.StepsLeft = b - 1
	F = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	if F == 0 {
		G = D
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if al == 0 {
		G = D
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(al+12)))
	s = aI
	goto C
D:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	if aJ == 0 {
		goto af
	}
	goto E
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(t+328)))
	N = aW
	goto K
G:
	m.StepsLeft = b - 1
	K = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = K
	if K == 0 {
		L = I
		goto l
	}
	an = *(*int32)(unsafe.Add(a, uint32(K+28)))
	if an == 0 {
		L = I
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(an+12)))
	t = aT
	goto H
I:
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	if aU == 0 {
		goto ag
	}
	goto J
ah:
	a7 = *(*int32)(unsafe.Add(a, uint32(u+328)))
	S = a7
	goto P
L:
	m.StepsLeft = b - 1
	Q = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Q
	if Q == 0 {
		R = O
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if ap == 0 {
		R = O
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	u = a4
	goto M
N:
	a5 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a5 == 0 {
		goto ah
	}
	goto O
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(v+328)))
	X = bi
	goto U
Q:
	m.StepsLeft = b - 1
	V = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = V
	if V == 0 {
		W = T
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if ar == 0 {
		W = T
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	v = bf
	goto R
S:
	bg = *(*int32)(unsafe.Add(a, _consts[10]))
	if bg == 0 {
		goto ai
	}
	goto T
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(w+328)))
	ac = bt
	goto Z
V:
	m.StepsLeft = b - 1
	aa = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	if aa == 0 {
		ab = Y
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if at == 0 {
		ab = Y
		goto r
	}
	bq = *(*int32)(unsafe.Add(a, uint32(at+12)))
	w = bq
	goto W
X:
	br = *(*int32)(unsafe.Add(a, _consts[10]))
	if br == 0 {
		goto aj
	}
	goto Y
ak:
	bE = *(*int32)(unsafe.Add(a, uint32(x+328)))
	ah = bE
	goto ad
aa:
	m.StepsLeft = b - 1
	af = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	if af == 0 {
		ag = ad
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if av == 0 {
		ag = ad
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(av+12)))
	x = bB
	goto ab
ac:
	bC = *(*int32)(unsafe.Add(a, _consts[10]))
	if bC == 0 {
		goto ak
	}
	goto t
	goto t
}
func Fn221(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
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
	d = Fn12590(m, c)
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
		Fn12593(m, l0)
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
	d = Fn12576(m, l0)
	a = m.StepsLeft
	b = d + 1
	m.StepsLeft = a - 1
	c = Fn12589(m, b)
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
func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, l, d, i, e, j, f, n, o, c, p, q, k, r, s, g int32
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = l - d
	if 1073741822 < i {
		g = h
	} else {
		e = 1
		j = i << (uint(e) % 32)
		if uint32(j) <= uint32(e) {
			f = e
		} else {
			f = j
		}
		if d != 0 {
			m.StepsLeft = b - 1
			n = Fn12595(m, d, f)
			a = m.M
			b = m.StepsLeft
			c = n
		} else {
			m.StepsLeft = b - 1
			o = Fn12590(m, f)
			a = m.M
			b = m.StepsLeft
			c = o
		}
		if c == 0 {
			g = h
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l1)))
			q = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + (p - q)
			k = 1
			r = *(*int32)(unsafe.Add(a, uint32(l2)))
			s = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l2))) = c + (r-s)<<(uint(k)%32)
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			g = k
		}
	}
	m.StepsLeft = b
	return g
}
func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var c, d, e, a, g, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	if c == d {
		f = 0
	} else {
		e = d - c
		if uint32(l2) < uint32(e) {
			a = l2
		} else {
			a = e
		}
		if a != 0 {
			base.MemoryCopy(m, l1, c, a)
		} else {
		}
		g = *(*int32)(unsafe.Add(b, uint32(l0)+60))
		*(*int32)(unsafe.Add(b, uint32(l0)+60)) = g + a
		f = a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = f
	return 1
}
func Fn274(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947921, 17201624)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn275(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[14])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[13]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[16])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[13]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[17])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[13]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[18]))))
	return base.B2i32(c == 0)
}
func Fn284(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947361, 17205808)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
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
func Fn288(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if uint32(l0) < 128 {
		return 1
	}
	if uint32(l0) < 2048 {
		return 2
	}
	if uint32(l0) < 65536 {
		return 3
	}
	if uint32(l0) < 1114112 {
		return 6
	}
	if 4294967293 < uint32(l0) {
		a = 1
	} else {
		a = -401
	}
	return a
}
func Fn292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[19])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn294(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16946983, 17208960)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, i, j, g int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[20]))))
	if uint32((b+1)&255) <= 129 {
		d = -1
		if c == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[21])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|c<<8)+uint32(_consts[20]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[22]))))
	return base.B2i32(c == 0)
}
func Fn354(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn423(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn427(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn431(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn472(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn585(m *base.Module, l0 int32) int32 {
	return 33
}
func Fn605(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn612(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn644(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, c, i, n, j, o, k, l int32
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+12)))
	if d == 1 {
		goto a
	}
	if d == 65535 {
		goto a
	}
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+12)))
	if e == 65535 {
		goto a
	}
	if e != 1 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(g) < uint32(f) {
		goto c
	}
	h = g
d:
	return h
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c < b {
		goto e
	}
	i = c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = b - n
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = c - o
	if j < k {
		goto g
	}
	l = k
h:
	return i - l
c:
	h = f
	goto d
e:
	i = b
	goto f
g:
	l = j
	goto h
}
func Fn673(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var k, d, e, b, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(c, uint32(l0)+16))
	d = *(*int32)(unsafe.Add(c, uint32(l1)+16))
	e = k - d
	if e == 0 {
		goto a
	}
	j = e
b:
	m.StepsLeft = a
	return j
a:
	b = d<<2 + 16
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0+b)))
	g = *(*int32)(unsafe.Add(c, uint32(l1+b)))
	if f != g {
		goto d
	}
	i = 4
	if 24 < b+i {
		b = b - i
		goto c
	}
	j = 0
	goto b
d:
	if uint32(f) < uint32(g) {
		goto e
	}
	h = 1
f:
	m.StepsLeft = a
	return h
e:
	h = -1
	goto f
}
func Fn682(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn12590(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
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
func Fn704(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn716(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16879819, 17223216)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn719(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if uint32(l0) < 128 {
		return 1
	}
	a = -2139062144
	if l0&a == a {
		return 4
	}
	if l0&-8355712 == 8421504 {
		return 3
	}
	if l0&-32640 == 32896 {
		b = 2
	} else {
		b = -400
	}
	return b
}
func Fn722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, c, e, d, a int32
	b = 0
	if uint32(l0) <= 127 {
		c = 1
		e = int32(*(*uint16)(unsafe.Add(f, uint32(l0<<(uint(c)%32))+uint32(_consts[23]))))
		return int32(uint32(e)>>(uint(l1)%32)) & c
	}
	if 12 < uint32(l1) {
		a = b
	} else {
		if int32(1)<<(uint(l1)%32)&4256 == 0 {
			a = b
		} else {
			d = -2139062144
			a = base.B2i32(l0&d == d) | base.B2i32(l0&-8355712 == 8421504) | base.B2i32(l0&-32640 == 32896)
		}
	}
	return a
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, d, e, c int32
	if uint32(l1) <= uint32(l0) {
		c = l1
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		c = l1
		goto a
	}
	b = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = b - 1
	if uint32(b) <= uint32(l0) {
		goto c
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint32(b))))
	if 157 < uint32(e) {
		b = d
		goto b
	}
c:
	c = d + 1
a:
	m.StepsLeft = a
	return c
}
func Fn746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn747(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn748(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn749(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn750(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn751(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn753(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn754(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn755(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn756(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn757(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn759(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn760(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16923466, 17226136)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn763(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	if uint32(l0) < 128 {
		return 1
	}
	if 16777215 < uint32(l0) {
		return -401
	}
	a = 8421504
	if l0&a == a {
		return 3
	}
	if l0&16744576 == 32896 {
		b = 2
	} else {
		b = -400
	}
	return b
}
func Fn770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127) | base.B2i32(a&254 == 142)
}
func Fn773(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16921784, 17229124)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, i, j, g int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))))
	if uint32((b+1)&255) <= 161 {
		d = -1
		if c == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[26])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|c<<8)+uint32(_consts[25]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn781(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16916386, 17230736)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn794(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16951657, 17233588)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[27]))))
	return base.B2i32(c == 0)
}
func Fn802(m *base.Module) {
	return
}
func Fn803(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16927832, 17234944)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, h, i, j, g int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*int8)(unsafe.Add(a, uint32(b)+uint32(_consts[28]))))
	if uint32((b+1)&255) <= 129 {
		d = -1
		if c == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[29])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|c<<8)+uint32(_consts[28]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))))
	return base.B2i32(c == 0)
}
func Fn811(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16950670, 17236816)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))))
	d = g
	e = 1
	goto b
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[32]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn817(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16951823, 17237648)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))))
	d = g
	e = 1
	goto b
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17237984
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
func Fn821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[34]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn823(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16950540, 17238848)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[35]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn825(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16949256, 17239440)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))))
	d = g
	e = 1
	goto b
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17239776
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
func Fn829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[37]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn831(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16948805, 17240560)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))))
	d = g
	e = 1
	goto b
}
func Fn834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17240896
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
func Fn835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[39]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn837(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16948318, 17241760)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))))
	d = g
	e = 1
	goto b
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
	p = 34
	d = 17242096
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
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[41]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn843(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947861, 17242880)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))))
	d = g
	e = 1
	goto b
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17243216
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
func Fn847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn849(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16950010, 17244064)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))))
	d = g
	e = 1
	goto b
}
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17244400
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
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[45]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn855(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16949294, 17245232)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))))
	d = g
	e = 1
	goto b
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17245568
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
func Fn859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[47]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn861(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16948853, 17246352)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))))
	d = g
	e = 1
	goto b
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17246688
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
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[49]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn867(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16948397, 17247520)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17247856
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
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[51]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn873(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947897, 17248736)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[52]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn875(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947590, 17249328)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[53]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17249664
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
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[54]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn881(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947386, 17250448)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[55]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn883(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947050, 17251040)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[56]))))
	d = g
	e = 1
	goto b
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 17251376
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
func Fn887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[57]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn889(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16922725, 17252128)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17252464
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
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[59]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn894(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16916671, 17253248)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 17253584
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
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[61]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn900(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	return 1
}
func Fn919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 0
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	return 0
}
func Fn926(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, d, h, c, i, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 5 <= uint32(b) {
		g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[63])))
		d = g << 2
	} else {
		d = 0
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if 5 <= uint32(c) {
		i = *(*int32)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[63])))
		e = i << 2
	} else {
		e = 0
	}
	return int32(int64(int32(12)<<(uint(b)%32))+int64(d)) + 24 + (int32(int64(int32(12)<<(uint(c)%32))+int64(e)) + 24) + 24
}
func Fn951(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 == 20 {
		goto a
	}
b:
	return
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c&-15 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = e + 1
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return
}
func Fn979(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a&31 != 26 {
		goto a
	}
	if a&127002 == 53274 {
		goto a
	}
	if a&131072 != 0 {
		goto b
	}
	b = 1610612736
c:
	return b
a:
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	return d
b:
	b = 1879048193
	goto c
}
func Fn980(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 != 53274 {
		goto b
	}
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if d&96 == 0 {
		c = l0
		goto c
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = e
c:
	return c
}
func Fn1019(m *base.Module, l0 int32) int32 {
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
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return 2
c:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn1026(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 0
	return 2
}
func Fn1053(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var g, d, l, j, e, h, b, i, n, o, p, q, k, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	l = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if g < l {
		goto b
	}
c:
	m.StepsLeft = c
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto d
	}
	h = d
	i = j
	e = h
	b = i
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if n < g {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	p = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	k = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if k != 0 {
		h = b
		i = k
		e = h
		b = i
		goto e
	}
	f = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = g
	goto c
d:
	f = d
	goto a
f:
	f = e
	goto a
}
func Fn1140(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l0 == 0 {
	} else {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		switch int32(uint32(a)>>8)&127 - 19 {
		case 0, 2:
			*(*int32)(unsafe.Add(b, uint32(l0))) = a&32767 | l1<<15
		default:
		}
	}
	return
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ag, c, ah, s, L, t, u, N, O, P, v, k, w, l, Q int32
	var ai, x, aj, ak, e, n, f, R, al, y, S, am, T, U, V, an int32
	var o, W, ao, X, z, ap, g, p, d, A, B, C, aq, ar, h, q int32
	var i, Y, as, D, Z, at, aa, ab, au, r, ac, av, ad, E, F, aw int32
	var G, ax, ae, af, ay, az, H, aA, j, I, J, aB int32
	K = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if l1 == K {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(ah)>>8)&127 - 25 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB | -2147483648
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	A = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if 2 <= uint32(C) {
		goto o
	}
	ae = C
p:
	af = 0
	if ae != 1 {
		j = af
		goto b
	}
	if uint32(d) < 3904 {
		goto g
	}
	if d&14 != 0 {
		goto g
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-253) {
		j = af
		goto b
	}
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	m.StepsLeft = b - 1
	az = Fn6675(m, d, ay)
	a = m.M
	b = m.StepsLeft
	I = az
h:
	if I == 0 {
		goto a
	}
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = c + 12
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	N = *(*int32)(unsafe.Add(a, uint32(u)+8))
	O = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if P == t {
		goto q
	}
	v = O
	k = N
	w = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if 2 <= uint32(l) {
		goto s
	}
	if l != 1 {
		e = v
		n = k
		f = w
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	m.StepsLeft = b - 1
	ak = Fn7879(m, l0, s, aj)
	a = m.M
	b = m.StepsLeft
	p = ak
e:
	if p != 0 {
		goto f
	}
	goto a
d:
	if uint32(e) < 2 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if R <= 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	y = al
	S = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if s == am {
		goto u
	}
	T = S - 1
	if T != 0 {
		y = y + 4
		S = T
		goto t
	}
i:
	U = 0
	if uint32(f) < 2 {
		g = U
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if V <= 0 {
		g = U
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	W = V
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o+an)))
	if ao == s {
		goto w
	}
	X = W - 1
	if X != 0 {
		o = o + 4
		W = X
		goto v
	}
	p = 0
	goto e
q:
	e = O
	n = N
	f = t
	goto d
s:
	Q = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if k != 0 {
		goto x
	}
	x = 0
y:
	if l != 0 {
		v = Q
		k = x
		w = l
		goto r
	}
	e = Q
	n = x
	f = t
	goto d
x:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	x = ai
	goto y
u:
	p = 1
	goto e
c:
	p = g
	goto e
w:
	z = 1
	if L == 0 {
		g = z
		goto c
	}
	if n == 0 {
		g = z
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + o
	g = z
	goto c
b:
	I = j
	goto h
z:
	H = 1
	if A == 0 {
		j = H
		goto b
	}
	if h == 0 {
		j = H
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + r
	j = H
	goto b
o:
	aq = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	h = aq
	q = C
	i = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Y <= 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	D = as
	Z = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == at {
		goto C
	}
	aa = Z - 1
	if aa != 0 {
		D = D + 4
		Z = aa
		goto B
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < ab {
		goto D
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(q+12)))
	F = 0
	if A == F {
		G = F
		goto l
	}
	if h == 0 {
		G = F
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h+12)))
	G = aw
l:
	ax = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 1 < uint32(E) {
		h = G
		q = E
		i = ax
		goto A
	}
	ae = E
	goto p
C:
	I = 1
	goto h
D:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ac = ab
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+au)))
	if av == d {
		goto z
	}
	ad = ac - 1
	if ad != 0 {
		r = r + 4
		ac = ad
		goto E
	}
	goto k
	goto k
}
func Fn1174(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, i, j, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if d != 0 {
		a = c
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0)+12))
		if e != 0 {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
			if f != 0 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(l0)+36))
				if g != 0 {
					a = c
				} else {
					h = *(*int32)(unsafe.Add(b, uint32(l0)+24))
					if h != 0 {
						a = c
					} else {
						i = *(*int32)(unsafe.Add(b, uint32(l0)+28))
						if i != 0 {
							a = c
						} else {
							j = *(*int32)(unsafe.Add(b, uint32(l0)+32))
							a = base.B2i32(j == 0)
						}
					}
				}
			}
		}
	}
	return a
}
func Fn1188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, i, e, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b)+28))
		c = f
	} else {
		c = l0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g + h
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(d)+28))
		e = i
	} else {
		e = l1
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	return l0
}
func Fn1213(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, g, h, i, f, d, e int32
	if l0 != 0 {
		goto c
	}
d:
	e = 0
a:
	m.StepsLeft = b
	return e
c:
	a = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(c, uint32(a)))
	switch int32(uint32(g)>>8)&127 - 1 {
	case 0:
		goto f
	default:
		e = a
		goto a
	case 17:
		goto g
	}
h:
	goto d
b:
	if d != 0 {
		a = d
		goto e
	}
	goto h
g:
	f = *(*int32)(unsafe.Add(c, uint32(a)+24))
	if f == 0 {
		e = a
		goto a
	}
	d = f
	goto b
f:
	h = *(*int32)(unsafe.Add(c, uint32(a)+28))
	i = *(*int32)(unsafe.Add(c, uint32(h)+24))
	d = i
	goto b
}
func Fn1218(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	c = b | 4096
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(c)
	return
}
func Fn1226(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	switch int32(uint32(b)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn1243(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, e, f, c, g, h, i, n, d, j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0)+108))
	e = l + 280
	f = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if f != 0 {
		c = f
		g = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = g + 32
			i = *(*int32)(unsafe.Add(b, uint32(c)+4))
			if i != 0 {
				n = *(*int32)(unsafe.Add(b, uint32(i)+8))
				d = n<<2 + h
			} else {
				d = h
			}
			j = *(*int32)(unsafe.Add(b, uint32(c)+12))
			if j != 0 {
				c = j
				g = d
				continue
			}
			break
			break
		}
		k = d
	} else {
		k = e
	}
	m.StepsLeft = a
	return k
}
func Fn1244(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+241)))
	return a & 1
}
func Fn1245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = l1
	return
}
func Fn1246(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+240)))
	return int32(uint32(a)>>12) & 1
}
func Fn1247(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+180))
	return a
}
func Fn1248(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = l1
	return
}
func Fn1249(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+264))
	return a
}
func Fn1250(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+264)) = l1
	return
}
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var b, c int32
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = l5
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
	c = b & 65471
	*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(c)
	return
}
func Fn1252(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+260))
	return a
}
func Fn1253(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+156))
	return a
}
func Fn1254(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+152))
	return a
}
func Fn1255(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+144))
	return a
}
func Fn1256(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	return a
}
func Fn1260(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	return base.B2i32(a != 0)
}
func Fn1262(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	return b - c
}
func Fn1263(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	return b - c
}
func Fn1264(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+28))
	return a
}
func Fn1267(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+256))
	return a
}
func Fn1279(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, b, g, h, d, i int32
	if l1 == -1 {
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+240)))
		f = e & 65471
		*(*uint16)(unsafe.Add(a, uint32(l0)+240)) = uint16(f)
		c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		b = c - 1
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
		g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if uint32(b) <= uint32(g) {
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if h != 10 {
			} else {
				d = c - 2
				i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
				if i != 13 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+40)) = d
				}
			}
		}
	}
	return
}
func Fn1280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, h, n, o, i, b, j, c, p, k, q, r, e, f, s, t int32
	var x, u, v, w, y, z, g int32
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if l2 == l {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n == 0 {
		goto d
	}
	o = 1
	i = h + o
	b = l1
	j = l2 - o
	c = n
e:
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
	if j == 0 {
		e = b
		f = c
		goto a
	}
	k = 1
	q = b + k
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		i = i + k
		b = q
		j = j - k
		c = r
		goto e
	}
	e = q
	f = 0
a:
	s = e
	t = f
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = t - x
g:
	if u != 0 {
		g = l
		goto b
	}
	v = 1
	w = l2 + h
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(y) <= uint32(w) {
		g = v
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch z {
	case 0, 4, 9, 10, 11, 12, 13, 26, 32:
		g = v
		goto b
	default:
	}
	g = 0
b:
	m.StepsLeft = d
	return g
c:
	u = 0
	goto g
d:
	s = l1
	t = 0
	goto f
}
func Fn1303(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 36 {
	case 0, 5, 6, 7, 10, 26, 27, 57, 58, 88, 89:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn1307(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 9 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
		a = 0
	case 23:
		goto f
	}
g:
	return a
d:
	a = 102
	goto g
e:
	return 114
c:
	return 118
a:
	return 116
b:
	return 110
f:
	return 115
}
func Fn1346(m *base.Module, l0 int32) {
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
	H = *(*int32)(unsafe.Add(b, _consts[62]))
	if H != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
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
	Fn5623(m, F)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = 0
	m.StepsLeft = a - 1
	Fn5623(m, c)
	b = m.M
	a = m.StepsLeft
	goto e
g:
	m.StepsLeft = a - 1
	Fn7286(m, n)
	b = m.M
	a = m.StepsLeft
	goto h
i:
	m.StepsLeft = a - 1
	Fn9295(m, o)
	b = m.M
	a = m.StepsLeft
	goto j
k:
	A = *(*int32)(unsafe.Add(b, uint32(c)+108))
	m.StepsLeft = a - 1
	Fn5720(m, p, A)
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
	Fn1217(m, g)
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
	Fn5623(m, h)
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
	Fn5623(m, d)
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
	Fn7668(m, c, D)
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
	Fn9295(m, w)
	b = m.M
	a = m.StepsLeft
	goto r
s:
	m.StepsLeft = a - 1
	Fn9295(m, x)
	b = m.M
	a = m.StepsLeft
	goto t
f:
	y = *(*int32)(unsafe.Add(b, _consts[8]))
	if y == 0 {
		goto z
	}
	e = y
A:
	if e == 0 {
		f = e
		goto a
	}
	J = *(*int32)(unsafe.Add(b, _consts[10]))
	if J != 0 {
		f = e
		goto a
	}
	K = *(*int32)(unsafe.Add(b, uint32(e+328)))
	m.StepsLeft = a - 1
	Fn5620(m, K, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	L = Fn5502(m, f)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, L, l0)
	b = m.M
	a = m.StepsLeft
	goto b
z:
	m.StepsLeft = a - 1
	k = Fn10996(m)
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
func Fn1347(m *base.Module, l0 int32) int32 {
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
func Fn1367(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint32(l0))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 3285377520
	return 1
}
func Fn1371(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	c = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = c
	d = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	base.MemoryFill(m, l0+32, int32(0), int32(72))
	return 1
}
func Fn1375(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[72]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn1379(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int64
	if l0 == 0 {
		return 0
	}
	b = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	c = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = c
	d = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = d
	e = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	f = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = f
	g = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	base.MemoryFill(m, l0 - -64, int32(0), int32(144))
	return 1
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1376(m, l0, q)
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
	Fn1376(m, l0, s)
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
func Fn1383(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16919541, 17350756)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[85])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[84]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn1386(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		f = *(*int32)(unsafe.Add(e, uint32(l0<<2)+uint32(_consts[85])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		g = int32(*(*uint8)(unsafe.Add(e, uint32(l0&255)+uint32(_consts[86]))))
		if g != 0 {
			c = 2
		} else {
			c = -400
		}
		d = c
	} else {
		d = -401
	}
	return d
}
func Fn1387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, u, l, n, d, o, e, f, g, p, q, r, h, v, c, i int32
	var j, w, s, t int32
	_ = v
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			k = 1
			u = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[23]))))
			m.StepsLeft = a
			return int32(uint32(u)>>(uint(l1)%32)) & k
		}
		m.StepsLeft = a
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	l = l1 - 15
	if uint32(l) <= 5 {
		n = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[87])))
		d = 0
		o = n + 4
		e = *(*int32)(unsafe.Add(b, uint32(n)))
		if e != 0 {
			f = e
			g = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = f + g
				q = 1
				r = int32(uint32(p) >> (uint(q) % 32))
				h = *(*int32)(unsafe.Add(b, uint32(o+(p<<2|4))))
				v = base.B2i32(uint32(h) < uint32(l0))
				if uint32(h) < uint32(l0) {
					c = r + q
				} else {
					c = g
				}
				if uint32(h) < uint32(l0) {
					i = f
				} else {
					i = r
				}
				if uint32(c) < uint32(i) {
					f = i
					g = c
					continue
				}
				break
				break
			}
			j = c
		} else {
			j = d
		}
		if uint32(j) < uint32(e) {
			w = *(*int32)(unsafe.Add(b, uint32(o+j<<3)))
			s = base.B2i32(uint32(w) <= uint32(l0))
		} else {
			s = d
		}
		t = s
	} else {
		t = -6
	}
	m.StepsLeft = a
	return t
}
func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn1395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))))
	return base.B2i32(c == 0)
}
func Fn1444(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn1467(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[62]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	goto d
e:
	j = *(*int32)(unsafe.Add(b, _consts[8]))
	if j == 0 {
		goto f
	}
	c = j
g:
	if c == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[10]))
	if p != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn1468(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn1473(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn1524(m *base.Module, l0 int32) {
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
			Fn12592(m, f)
			b = m.M
			a = m.StepsLeft
			g = *(*int32)(unsafe.Add(b, uint32(l0+28)))
			m.StepsLeft = a - 1
			Fn12592(m, g)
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
func Fn1525(m *base.Module, l0 int32) int32 {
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
func Fn1526(m *base.Module, l0 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[8]))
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
	A = Fn5502(m, l)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	v = *(*int32)(unsafe.Add(a, _consts[8]))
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
	L = Fn5502(m, r)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	k = Fn10996(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	q = Fn10996(m)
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	if K == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn1529(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, d, o, p, q, e, r, f, c, g, j, s, t, k, u int32
	var v, l, n, w, x, y, z, A, B, C, D, E, F, P, G, H int32
	var I, Q, J, K, R, S, L, T, U, V, W, X, N, Y int32
	var O int64
	h = 0
	i = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d <= h {
		goto b
	}
	o = d & 3
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if 4 <= uint32(d) {
		goto c
	}
	u = h
d:
	v = u << 2
	l = q + v
	n = v + p
	w = o
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	y = 4
	z = w - 1
	if z != 0 {
		l = l + y
		n = n + y
		w = z
		goto e
	}
b:
	A = 4
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if B == 0 {
		goto f
	}
	if A <= B {
		goto g
	}
	F = l0 + 24
	P = *(*int32)(unsafe.Add(a, uint32(F)))
	G = 16
	m.StepsLeft = b - 1
	H = Fn12595(m, P, G)
	a = m.M
	b = m.StepsLeft
	if H == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = H
	I = l0 + 28
	Q = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	J = Fn12595(m, Q, G)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = A
g:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 1
	L = 0
i:
	if L == 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	e = 0
	r = h
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = e + q
	c = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	g = e + p
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	j = 4
	*(*int32)(unsafe.Add(a, uint32(f+j))) = c
	*(*int32)(unsafe.Add(a, uint32(g+j))) = c
	s = 8
	*(*int32)(unsafe.Add(a, uint32(f+s))) = c
	*(*int32)(unsafe.Add(a, uint32(g+s))) = c
	t = 12
	*(*int32)(unsafe.Add(a, uint32(f+t))) = c
	*(*int32)(unsafe.Add(a, uint32(g+t))) = c
	k = r + j
	if d&2147483644 != k {
		e = e + 16
		r = k
		goto l
	}
	if o == 0 {
		goto b
	}
	u = k
	goto d
a:
	K = l0 + 24
	R = *(*int32)(unsafe.Add(a, uint32(K)))
	m.StepsLeft = b - 1
	Fn12592(m, R)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	m.StepsLeft = b - 1
	Fn12592(m, S)
	a = m.M
	b = m.StepsLeft
	O = 0
	*(*int64)(unsafe.Add(a, uint32(K))) = O
	*(*int64)(unsafe.Add(a, uint32(i))) = O
	L = -5
	goto i
f:
	C = 16
	m.StepsLeft = b - 1
	D = Fn12589(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = D
	m.StepsLeft = b - 1
	E = Fn12589(m, C)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = E
	if D == 0 {
		goto a
	}
	if E != 0 {
		goto h
	}
	goto a
j:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if T == 1 {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(X))) = l1
	N = l1 + l2
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(Y))) = N
	goto k
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(U))) = V + l1
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = W + (l1 + l2)
	goto n
}
func Fn1531(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 17925732
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11338(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10352(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[88]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11342(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn4959(m, B, 16900386, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 17925824
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11338(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10352(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[88]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11342(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn4959(m, I, 16900386, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, i, j, k, b, c, l, d, e, f, n, g, o, p int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	b = 63
	c = 128
	l = k&b | c
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(l)
	d = 15
	e = 6
	f = i&b<<10 | j&d<<16 | h&d<<(uint(e)%32)
	n = int32(uint32(f)>>(uint(e)%32))&b | c
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(n)
	g = f + 65536
	o = int32(uint32(g)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(o)
	p = int32(uint32(g)>>12)&b | c
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(p)
	return 4
}
func Fn1535(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 18104248
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11338(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10352(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[88]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11342(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn4959(m, B, 16900386, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 18104340
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11338(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10352(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[88]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11342(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn4959(m, I, 16900386, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, d, i, j, k, l int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	b = e + (f*12600 + g*1260 + h*10) - 1810682
	c = 63
	d = 128
	i = b&c | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(i)
	j = int32(uint32(b)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(j)
	k = int32(uint32(b)>>6)&c | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(k)
	l = int32(uint32(b)>>12)&c | d
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(l)
	return 4
}
func Fn1538(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, h, i, j, b, k, l, d, e, n, o, p, q, f, r int32
	var s int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	c = 63
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	b = g&c | (h&7<<18 | i&c<<12) | j&c<<6 - 65536
	k = base.I32_div_u_s(b, int32(12600))
	l = k - 112
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(l)
	d = 10
	e = base.I32_div_u_s(b, d)
	n = base.I32_rem_u_s(e, int32(126))
	o = n - 127
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(o)
	p = base.I32_div_u_s(b, int32(1260))
	q = base.I32_rem_u_s(p, d)
	f = 48
	r = q | f
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(r)
	s = b - e*d | f
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(s)
	return 4
}
func Fn1540(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 18276208
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11338(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10352(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[88]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11342(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn4959(m, B, 16900386, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 18276300
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11338(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10352(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[88]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11342(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn4959(m, I, 16900386, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1542(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1547(m *base.Module, l0 int32) int32 {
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
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	return 2
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn1555(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, ah, ai, aj, ak, al, am, x, an, N, g, ao, ap, aq, ar, as int32
	var h, at, au, av, aw, ax, e, O, P, Q, R, ay, az, aA, aB, aC int32
	var aD, aE, n, aF, aG, S, aH, aI, aJ, o, c, p, q, aK, r, aL int32
	var T, aM, y, aN, aO, U, aP, z, aQ, A, aR, aS, aT, B, V, aU int32
	var aV, aW, C, D, E, aX, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6 int32
	var a7, j, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, f, W, X int32
	var Y, Z, bi, bj, bk, bl, bm, bn, bo, s, bp, bq, aa, br, bs, bt int32
	var t, d, u, v, bu, w, bv, ab, bw, F, bx, by, ac, bz, G, bA int32
	var H, bB, bC, bD, I, ad, bE, bF, bG, J, K, L, bH, bI, bJ, bK int32
	var bL, bM, l, bN, bO, bP, ae, bQ, af, bR, bS, bT, bU, bV int32
	ag = m.G1
	if ag == 2 {
		goto f
	}
	x = 0
g:
	an = m.G1
	N = 0
	if base.B2i32(an == N)|base.B2i32(x == N) != 0 {
		goto h
	}
i:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(x == 1) != 0 {
		goto j
	}
k:
	m.StepsLeft = b
	return
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = af
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	m.StepsLeft = b
	return
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	x = am
	goto g
h:
	g = 0
	ao = m.G1
	if ao == 2 {
		goto l
	}
	e = 18467984
	O = g
	P = g
	Q = g
	R = g
m:
	ay = m.G1
	if ay == 2 {
		goto n
	}
	n = g
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	o = O
	c = P
	p = Q
	q = R
q:
	aK = m.G1
	if aK == 0 {
		goto r
	}
	r = o
s:
	aL = m.G1
	T = 0
	if base.B2i32(aL == T)|base.B2i32(n == T) != 0 {
		goto t
	}
u:
	y = r
v:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
	z = y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	B = e
	V = z
z:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
B:
	aW = m.G1
	if aW == 0 {
		goto C
	}
d:
	a6 = m.G1
	if a6 == 1 {
		af = 0
		goto c
	}
	goto i
l:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+8))
	av = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = at
	O = ax
	P = au
	Q = av
	R = aw
	goto m
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = E
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = q
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	goto d
n:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	n = aE
	goto o
p:
	aG = m.G0
	S = aG - 16
	m.G0 = S
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	o = aJ
	c = S
	p = aH
	q = aI
	goto q
r:
	if o != 0 {
		y = o
		goto v
	}
	r = c + 12
	goto s
t:
	m.StepsLeft = b - 1
	Fn11338(m, r)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		C = e
		D = r
		E = 0
		goto a
	}
	goto u
w:
	m.StepsLeft = b - 1
	aO = Fn10352(m, q, p)
	a = m.M
	b = m.StepsLeft
	U = 1
	aP = m.G1
	if aP == U {
		C = e
		D = y
		E = U
		goto a
	}
	z = aO
	goto x
y:
	A = z + 12
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if aR != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = q
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
		aT = *(*int32)(unsafe.Add(a, _consts[88]))
		B = aT
		V = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	aS = *(*int32)(unsafe.Add(a, _consts[8]))
	if aS == 0 {
		goto D
	}
E:
	m.G0 = c + 16
	goto d
D:
	m.StepsLeft = b - 1
	Fn11342(m, c+12)
	a = m.M
	b = m.StepsLeft
	goto E
A:
	m.StepsLeft = b - 1
	Fn4959(m, B, 16900386, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = B
		D = V
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = 0
	a8 = m.G1
	if a8 == 2 {
		goto F
	}
	f = 18468076
	W = j
	X = j
	Y = j
	Z = j
G:
	bi = m.G1
	if bi == 2 {
		goto H
	}
	s = j
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
	t = W
	d = X
	u = Y
	v = Z
K:
	bu = m.G1
	if bu == 0 {
		goto L
	}
	w = t
M:
	bv = m.G1
	ab = 0
	if base.B2i32(bv == ab)|base.B2i32(s == ab) != 0 {
		goto N
	}
O:
	F = w
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 1) != 0 {
		goto Q
	}
	G = F
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	I = f
	ad = G
T:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(s == 2) != 0 {
		goto U
	}
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
e:
	ae = 1
	bQ = m.G1
	if bQ == ae {
		af = ae
		goto c
	}
	goto k
F:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = bd
	W = bh
	X = be
	Y = bf
	Z = bg
	goto G
b:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = J
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	goto e
H:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	s = bo
	goto I
J:
	bq = m.G0
	aa = bq - 16
	m.G0 = aa
	br = *(*int32)(unsafe.Add(a, uint32(f+4)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	t = bt
	d = aa
	u = br
	v = bs
	goto K
L:
	if t != 0 {
		F = t
		goto P
	}
	w = d + 12
	goto M
N:
	m.StepsLeft = b - 1
	Fn11338(m, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		J = f
		K = w
		L = 0
		goto b
	}
	goto O
Q:
	m.StepsLeft = b - 1
	by = Fn10352(m, v, u)
	a = m.M
	b = m.StepsLeft
	ac = 1
	bz = m.G1
	if bz == ac {
		J = f
		K = F
		L = ac
		goto b
	}
	G = by
	goto R
S:
	H = G + 12
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = v
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
		bD = *(*int32)(unsafe.Add(a, _consts[88]))
		I = bD
		ad = H
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = f
	bC = *(*int32)(unsafe.Add(a, _consts[8]))
	if bC == 0 {
		goto X
	}
Y:
	m.G0 = d + 16
	goto e
X:
	m.StepsLeft = b - 1
	Fn11342(m, d+12)
	a = m.M
	b = m.StepsLeft
	goto Y
U:
	m.StepsLeft = b - 1
	Fn4959(m, I, 16900386, d)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		J = I
		K = ad
		L = 2
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, g, h, c, d, e, i, f, j int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 142 {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(g)
		return 1
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	c = b & 1
	d = h + c*-94
	if 129 < d {
		e = 254
	} else {
		e = 253
	}
	i = e + d
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(i)
	if uint32(b) < 223 {
		f = 48
	} else {
		f = 112
	}
	j = int32(uint32(b+c)>>1) + f
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(j)
	return 2
}
func Fn1557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, l, c, d, b, n, e, f, g, h, o, i, j int32
	_ = n
	if l2 == 1 {
		k = 142
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
		l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		j = l
	} else {
		c = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
		if 0 <= c {
			d = 97
		} else {
			d = 96
		}
		b = d + c&255
		n = base.B2i32(254 < uint32(b))
		if 254 < uint32(b) {
			e = -96
		} else {
			e = -97
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		g = f << 1
		if 223 < uint32(f) {
			h = g ^ 128
		} else {
			h = g
		}
		o = e + h
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(o)
		if 254 < uint32(b) {
			i = b + 162
		} else {
			i = b
		}
		j = i
	}
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(j)
	return 2
}
func Fn1572(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return a
}
func Fn1574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, b, h, E, o, p, F, G, H, I, J, K, q, L, N, O int32
	var d, r, P, s, t, Q, R, i, u, j, S, T, U, V, W, X int32
	var Y, e, c, k, Z, v, w, aa, ab, ac, ad, ae, af, x, ag, ah int32
	var ai, f, y, aj, z, A, ak, al, l, B, n, am, an, ao, ap, aq int32
	var ar, as, g, C int32
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch D - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		C = 0
	}
e:
	return C
d:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if c == 0 {
		goto f
	}
	if 7 < uint32(c) {
		goto g
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = Z
h:
	w = 2
	aa = int32(uint32(v)>>6)&3 | c<<(uint(w)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ac = ab&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ac)
	g = w
a:
	C = g
	goto e
c:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 0 {
		goto i
	}
	if 7 < uint32(b) {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	o = E
k:
	p = 2
	F = int32(uint32(o)>>6)&3 | b<<(uint(p)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	H = G&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(H)
	e = p
b:
	return e
j:
	if b&248 != 216 {
		goto l
	}
	d = 2
	r = 12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	s = 6
	t = b<<(uint(d)%32)&r | int32(uint32(P)>>(uint(s)%32)) + 1
	Q = int32(uint32(t)>>(uint(d)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	i = 4
	u = 48
	j = 128
	S = int32(uint32(R)>>(uint(d)%32))&15 | t<<(uint(i)%32)&u | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(S)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	W = T<<(uint(i)%32)&u | U<<(uint(d)%32)&r | int32(uint32(V)>>(uint(s)%32)) | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	Y = X&63 | j
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(Y)
	e = i
	goto b
i:
	h = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	if h < 0 {
		o = h
		goto k
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(h)
	e = 1
	goto b
l:
	I = int32(uint32(b)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	q = 128
	L = J<<2&60 | int32(uint32(K)>>6) | q
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	O = N&63 | q
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(O)
	e = 3
	goto b
g:
	if c&248 != 216 {
		goto m
	}
	f = 2
	y = 12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	z = 6
	A = c<<(uint(f)%32)&y | int32(uint32(aj)>>(uint(z)%32)) + 1
	ak = int32(uint32(A)>>(uint(f)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	l = 4
	B = 48
	n = 128
	am = int32(uint32(al)>>(uint(f)%32))&15 | A<<(uint(l)%32)&B | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	aq = an<<(uint(l)%32)&B | ao<<(uint(f)%32)&y | int32(uint32(ap)>>(uint(z)%32)) | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(aq)
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	as = ar&63 | n
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(as)
	g = l
	goto a
f:
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if k < 0 {
		v = k
		goto h
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
	g = 1
	goto a
m:
	ad = int32(uint32(c)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	x = 128
	ag = ae<<2&60 | int32(uint32(af)>>6) | x
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ai = ah&63 | x
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ai)
	g = 3
	goto a
}
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var B, C, D, b, c, n, E, F, t, G, H, I, u, J, K, L int32
	var N, o, p, d, O, v, P, Q, R, w, S, T, U, V, W, e int32
	var f, g, h, q, X, Y, x, Z, aa, ab, y, ac, ad, ae, af, r int32
	var s, i, ag, z, ah, ai, aj, A, ak, al, am, an, ao, j, k, l int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if B == 0 {
		C = 65534
		*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(C)
		D = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(D)
		b = l3 + 2
		c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		n = base.I32_extend8_s(c)
		if 0 <= n {
			E = 0
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			e = 1
			f = 2
			g = F
		} else {
			if c&224 == 192 {
				t = 2
				G = int32(uint32(n)>>(uint(t)%32)) & 7
				*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(G)
				H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				e = 1
				f = t
				g = H&63 | I<<6
			} else {
				if c&240 == 224 {
					u = 2
					J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					K = int32(uint32(J)>>(uint(u)%32)) ^ 32 | n<<4
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(K)
					L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					e = 1
					f = u
					g = L ^ -128 | N<<6
				} else {
					o = 4
					p = 3
					d = 2
					O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					v = c<<(uint(d)%32)&28 | int32(uint32(O)>>(uint(o)%32))&p - 1
					P = int32(uint32(v)>>(uint(d)%32)) | 216
					*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(P)
					Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					R = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
					w = 6
					S = int32(uint32(Q)>>(uint(o)%32)) + 248 | (R<<(uint(d)%32)&60 | v<<(uint(w)%32))
					*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
					T = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					U = int32(uint32(T)>>(uint(d)%32))&p | 220
					*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(U)
					V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
					W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
					e = p
					f = o
					g = V&127 | W<<(uint(w)%32)
				}
			}
		}
		*(*uint8)(unsafe.Add(a, uint32(b+e))) = uint8(g)
		return f + 2
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = base.I32_extend8_s(h)
	if 0 <= q {
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(X)
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		j = 1
		k = 2
		l = Y
	} else {
		if h&224 == 192 {
			x = 2
			Z = int32(uint32(q)>>(uint(x)%32)) & 7
			*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(Z)
			aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			j = 1
			k = x
			l = aa&63 | ab<<6
		} else {
			if h&240 == 224 {
				y = 2
				ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				ad = int32(uint32(ac)>>(uint(y)%32)) ^ 32 | q<<4
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ad)
				ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				j = 1
				k = y
				l = ae ^ -128 | af<<6
			} else {
				r = 4
				s = 3
				i = 2
				ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				z = h<<(uint(i)%32)&28 | int32(uint32(ag)>>(uint(r)%32))&s - 1
				ah = int32(uint32(z)>>(uint(i)%32)) | 216
				*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ah)
				ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				A = 6
				ak = int32(uint32(ai)>>(uint(r)%32)) + 248 | (aj<<(uint(i)%32)&60 | z<<(uint(A)%32))
				*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(ak)
				al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				am = int32(uint32(al)>>(uint(i)%32))&s | 220
				*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(am)
				an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				ao = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				j = s
				k = r
				l = an&127 | ao<<(uint(A)%32)
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(l3+j))) = uint8(l)
	return k
}
func Fn1577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, l, b, f, y, n, o, z, A, B, C, D, E, p, F, G int32
	var H, q, I, J, g, K, h, L, N, O, P, Q, R, c, r, d int32
	var i, S, s, t, T, U, V, W, X, Y, u, Z, aa, ab, v, ac int32
	var ad, j, ae, k, af, ag, ah, ai, aj, ak, e, w int32
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch x - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		w = 0
	}
e:
	return w
d:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if r == 0 {
		goto f
	}
	v = 2
	ac = int32(uint32(r)>>(uint(v)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	j = 4
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = 128
	af = ad<<(uint(j)%32)&48 | int32(uint32(ae)>>(uint(j)%32)) | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ai = ag<<(uint(v)%32)&60 | int32(uint32(ah)>>6) | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ak = aj&63 | k
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(ak)
	e = j
a:
	w = e
	goto e
c:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if l == 0 {
		goto g
	}
	q = 2
	I = int32(uint32(l)>>(uint(q)%32)) | 240
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(I)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	g = 4
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	h = 128
	L = J<<(uint(g)%32)&48 | int32(uint32(K)>>(uint(g)%32)) | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(L)
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	P = N<<(uint(q)%32)&60 | int32(uint32(O)>>6) | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	R = Q&63 | h
	*(*uint8)(unsafe.Add(a, uint32(l3)+3)) = uint8(R)
	c = g
b:
	return c
g:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if b == 0 {
		goto h
	}
	if 7 < uint32(b) {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	n = y
j:
	o = 2
	z = int32(uint32(n)>>6)&3 | b<<(uint(o)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(z)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	B = A&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(B)
	c = o
	goto b
i:
	C = int32(uint32(b)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	p = 128
	F = D<<2&60 | int32(uint32(E)>>6) | p
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(F)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
	H = G&63 | p
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(H)
	c = 3
	goto b
h:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1)+3)))
	if f < 0 {
		n = f
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(f)
	c = 1
	goto b
f:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if d == 0 {
		goto k
	}
	if 7 < uint32(d) {
		goto l
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	s = S
m:
	t = 2
	T = int32(uint32(s)>>6)&3 | d<<(uint(t)%32) | 192
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	V = U&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(V)
	e = t
	goto a
l:
	W = int32(uint32(d)>>4) | 224
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(W)
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	u = 128
	Z = X<<2&60 | int32(uint32(Y)>>6) | u
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(Z)
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	ab = aa&63 | u
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(ab)
	e = 3
	goto a
k:
	i = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if i < 0 {
		s = i
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(i)
	e = 1
	goto a
}
func Fn1578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, b, e, f, d, g, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, h, i, A, B, C, D, E, F, c int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = -131072
		k = 1
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		b = l3 + 4
		e = 8
	} else {
		b = l3
		e = 4
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(f)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(d)
	if f <= g {
		l = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(l)
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		c = n
	} else {
		if d&224 == 192 {
			o = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(o)
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			q = int32(uint32(p)>>2) & 7
			*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(q)
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			c = r&63 | s<<6
		} else {
			if d&240 == 224 {
				t = 0
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(t)
				u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				v = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
				w = int32(uint32(u)>>2) ^ 32 | v<<4
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(w)
				x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				c = x ^ -128 | y<<6
			} else {
				z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				h = 4
				i = 2
				A = int32(uint32(z)>>(uint(h)%32))&3 | g<<(uint(i)%32)&28
				*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(A)
				B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				C = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
				D = int32(uint32(B)>>(uint(i)%32))&15 | C<<(uint(h)%32)
				*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(D)
				E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+3)))
				F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
				c = E&63 | F<<6
			}
		}
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(c)
	return e
}
func Fn1579(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16936027, 19294952)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b&248 != 216 {
		goto c
	}
	if b&220 != 216 {
		goto a
	}
	switch l0 ^ -1 + l1 {
	case 0:
		e = -4
		goto b
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g&252 != 220 {
		goto a
	}
	return 4
c:
	c = 2
	if l1-l0 < c {
		goto f
	}
	d = c
g:
	return d
f:
	d = -2
	goto g
b:
	return e
a:
	e = -1
	goto b
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if f&252 != 220 {
		goto a
	}
	return -2
d:
	return -3
}
func Fn1581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = b << 8
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b&252 == 216 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1583(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, f, b, d, e, g int32
	a = l0
	if 65536 <= uint32(a) {
		*(*uint8)(unsafe.Add(c, uint32(l1)+3)) = uint8(a)
		f = int32(uint32(a)>>8)&3 | 220
		*(*uint8)(unsafe.Add(c, uint32(l1)+2)) = uint8(f)
		b = int32(uint32(a)>>10) + 55232
		d = 4
	} else {
		b = a
		d = 2
	}
	e = 8
	g = b<<(uint(e)%32) | int32(uint32(b&65280)>>(uint(e)%32))
	*(*uint16)(unsafe.Add(c, uint32(l1))) = uint16(g)
	return d
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var c, a, d, f, e, b int32
	if uint32(l1) <= uint32(l0) {
		b = l1
	} else {
		if uint32(l2) <= uint32(l1) {
			b = l1
		} else {
			c = 1
			a = l1 - base.B2i32((l1-l0)&-2147483647 == c)
			if uint32(l0+c) < uint32(a) {
				d = -2
			} else {
				d = 0
			}
			f = int32(*(*uint8)(unsafe.Add(g, uint32(a))))
			if f&252 == 220 {
				e = d
			} else {
				e = 0
			}
			b = a + e
		}
	}
	return b
}
func Fn1588(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16931531, 19295028)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var b, a, c, f, d int32
	b = 2
	a = l1 - l0
	if a < b {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+1)))
	if c&248 == 216 {
		goto b
	}
	d = b
c:
	return d
a:
	return -2
b:
	if c&220 != 216 {
		goto d
	}
	if uint32(a) <= 3 {
		goto e
	}
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+3)))
	if f&252 == 220 {
		return 4
	}
d:
	d = -1
	goto c
e:
	return a - 5
}
func Fn1590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	c = b << 8
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b&252 == 216 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1592(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = l0
	if 65536 <= uint32(a) {
		*(*uint8)(unsafe.Add(b, uint32(l1)+2)) = uint8(a)
		e = int32(uint32(a)>>8)&3 | 220
		*(*uint8)(unsafe.Add(b, uint32(l1)+3)) = uint8(e)
		c = int32(uint32(a)>>10) + 55232
		d = 4
	} else {
		c = a
		d = 2
	}
	*(*uint16)(unsafe.Add(b, uint32(l1))) = uint16(c)
	return d
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	g := m.M
	var c, a, d, f, e, b int32
	if uint32(l1) <= uint32(l0) {
		b = l1
	} else {
		c = 1
		a = l1 - base.B2i32((l1-l0)&-2147483647 == c)
		if uint32(l2) <= uint32(a+c) {
			b = a
		} else {
			if uint32(l0+1) < uint32(a) {
				d = -2
			} else {
				d = 0
			}
			f = int32(*(*uint8)(unsafe.Add(g, uint32(a)+1)))
			if f&252 == 220 {
				e = d
			} else {
				e = 0
			}
			b = a + e
		}
	}
	return b
}
func Fn1597(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16936044, 19295104)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, i, j, e, f, k, g, h, a int32
	c = -1
	if uint32(l1) < uint32(l0) {
		a = c
		goto a
	}
	d = l1 - l0
	if d <= 3 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	e = i<<16 | j<<24
	if 1114111 < uint32(e) {
		a = c
		goto a
	}
	f = 4
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+2)))
	if k&248 == 216 {
		goto c
	}
	g = f
d:
	if e != 0 {
		goto e
	}
	h = g
f:
	a = h
a:
	return a
b:
	return d - 5
c:
	g = -1
	goto d
e:
	h = f
	goto f
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = l0 + 3
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 16711935
	return base.I32_rotr(a&b, int32(8)) | base.I32_rotr(a, int32(24))&b
}
func Fn1601(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = 16711935
	*(*int32)(unsafe.Add(b, uint32(l1))) = base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
	return 4
}
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1606(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16931548, 19295180)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	f := m.M
	var b, c, d, e, a int32
	b = -1
	if uint32(l1) < uint32(l0) {
		a = b
		goto a
	}
	c = l1 - l0
	if c <= 3 {
		goto b
	}
	d = *(*int32)(unsafe.Add(f, uint32(l0)))
	if 1114111 < uint32(d) {
		a = b
		goto a
	}
	if d&2095104 == 55296 {
		goto c
	}
	e = 4
d:
	a = e
a:
	return a
b:
	return c - 5
c:
	e = -1
	goto d
}
func Fn1608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = l0 + 3
	if uint32(l1) <= uint32(b) {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 10 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn1610(m *base.Module, l0 int32, l1 int32) int32 {
	return 4
}
func Fn1611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 4
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var b, a int32
	if uint32(l0) < uint32(l1) {
		b = base.I32_rem_s(l1-l0, int32(4))
		a = l1 - b
	} else {
		a = l1
	}
	return a
}
func Fn1615(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16951598, 19295256)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19295600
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
func Fn1619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[90]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1621(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16950445, 19296432)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 19296768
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
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[92]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1627(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16949732, 19297664)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[93]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19298000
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
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[94]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1633(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16949186, 19298784)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn1636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	c = 19299120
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
func Fn1637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[96]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1639(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16948683, 19299904)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))))
	d = g
	e = 1
	goto b
}
func Fn1642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19300240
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
func Fn1643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[98]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1645(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16947445, 19301024)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, c, g, d, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if l0&1073741824 == 0 {
		goto a
	}
	if b != 223 {
		goto a
	}
	c = 115
	*(*uint8)(unsafe.Add(a, uint32(l3)+1)) = uint8(c)
	d = c
	e = 2
b:
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(d)
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
	return e
a:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))))
	d = g
	e = 1
	goto b
}
func Fn1648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	d = 19301360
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
func Fn1649(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 255 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[100]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn1651(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	_ = n
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	n = Fn4492(m, 16927874, 19302144)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, h, i, j, g int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	b = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))))
	if b < 0 {
		d = -1
		if b == d {
			e = 1
		} else {
			e = d
		}
		return e
	}
	f = l0 + 1
	if l1 == f {
		h = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[102])))
		return 0 - h
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i|b<<8)+uint32(_consts[101]))))
	if j == 255 {
		g = 2
	} else {
		g = -1
	}
	return g
}
func Fn1654(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		f = *(*int32)(unsafe.Add(e, uint32(l0<<2)+uint32(_consts[102])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		g = int32(*(*uint8)(unsafe.Add(e, uint32(l0&255)+uint32(_consts[103]))))
		if g != 0 {
			c = 2
		} else {
			c = -400
		}
		d = c
	} else {
		d = -401
	}
	return d
}
func Fn1655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, u, l, n, d, o, e, f, g, p, q, r, h, v, c, i int32
	var j, w, s, t int32
	_ = v
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			k = 1
			u = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[23]))))
			m.StepsLeft = a
			return int32(uint32(u)>>(uint(l1)%32)) & k
		}
		m.StepsLeft = a
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	l = l1 - 15
	if uint32(l) <= 5 {
		n = *(*int32)(unsafe.Add(b, uint32(l<<2)+uint32(_consts[104])))
		d = 0
		o = n + 4
		e = *(*int32)(unsafe.Add(b, uint32(n)))
		if e != 0 {
			f = e
			g = d
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				p = f + g
				q = 1
				r = int32(uint32(p) >> (uint(q) % 32))
				h = *(*int32)(unsafe.Add(b, uint32(o+(p<<2|4))))
				v = base.B2i32(uint32(h) < uint32(l0))
				if uint32(h) < uint32(l0) {
					c = r + q
				} else {
					c = g
				}
				if uint32(h) < uint32(l0) {
					i = f
				} else {
					i = r
				}
				if uint32(c) < uint32(i) {
					f = i
					g = c
					continue
				}
				break
				break
			}
			j = c
		} else {
			j = d
		}
		if uint32(j) < uint32(e) {
			w = *(*int32)(unsafe.Add(b, uint32(o+j<<3)))
			s = base.B2i32(uint32(w) <= uint32(l0))
		} else {
			s = d
		}
		t = s
	} else {
		t = -6
	}
	m.StepsLeft = a
	return t
}
func Fn1661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	if uint32(l0) < 15 {
		return -2
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	b = l0 - 15
	if 5 < uint32(b) {
		return -6
	}
	c = *(*int32)(unsafe.Add(a, uint32(b<<2)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	return 0
}
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	return base.B2i32(c == 0)
}
func Fn1666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1668(m *base.Module) int32 {
	return 19305168
}
func Fn1670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cj = *(*int32)(unsafe.Add(a, uint32((ci^G)&255<<2)+uint32(_consts[105])))
	R = cj ^ int32(uint32(G)>>8)
	if n == 1 {
		o = R
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	a4 = 2
	cl = *(*int32)(unsafe.Add(a, uint32((ck^R)&255<<(uint(a4)%32))+uint32(_consts[105])))
	S = cl ^ int32(uint32(R)>>8)
	if n == a4 {
		o = S
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	cn = *(*int32)(unsafe.Add(a, uint32((cm^S)&255<<2)+uint32(_consts[105])))
	T = cn ^ int32(uint32(S)>>8)
	if n == 3 {
		o = T
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	cp = *(*int32)(unsafe.Add(a, uint32((co^T)&255<<2)+uint32(_consts[105])))
	U = cp ^ int32(uint32(T)>>8)
	if n == 4 {
		o = U
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32((cq^U)&255<<2)+uint32(_consts[105])))
	V = cr ^ int32(uint32(U)>>8)
	if n == 5 {
		o = V
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l)+5)))
	ct = *(*int32)(unsafe.Add(a, uint32((cs^V)&255<<2)+uint32(_consts[105])))
	W = ct ^ int32(uint32(V)>>8)
	if n == 6 {
		o = W
		goto a
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l)+6)))
	cv = *(*int32)(unsafe.Add(a, uint32((cu^W)&255<<2)+uint32(_consts[105])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32((a6^z)&255<<2)+uint32(_consts[105])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32((a8^H)&255<<(uint(I)%32))+uint32(_consts[105])))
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
	bb = *(*int32)(unsafe.Add(a, uint32((ba^J)&255<<2)+uint32(_consts[105])))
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
	bd = *(*int32)(unsafe.Add(a, uint32((bc^K)&255<<2)+uint32(_consts[105])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(u)%32))&e)+uint32(_consts[106])))
	v = 14
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(v)%32))&e)+uint32(_consts[107])))
	w = 6
	bh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(A)>>(uint(w)%32))&e)+uint32(_consts[108])))
	x = 255
	y = 2
	bi = *(*int32)(unsafe.Add(a, uint32(A&x<<(uint(y)%32))+uint32(_consts[109])))
	an = bf ^ (bg ^ (bh ^ bi))
	bj = *(*int32)(unsafe.Add(a, uint32(q+16)))
	B = bj ^ al
	bk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(u)%32))&e)+uint32(_consts[106])))
	bl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(v)%32))&e)+uint32(_consts[107])))
	bm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(B)>>(uint(w)%32))&e)+uint32(_consts[108])))
	bn = *(*int32)(unsafe.Add(a, uint32(B&x<<(uint(y)%32))+uint32(_consts[109])))
	ao = bk ^ (bl ^ (bm ^ bn))
	bo = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bo ^ ak
	bp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(u)%32))&e)+uint32(_consts[106])))
	bq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(v)%32))&e)+uint32(_consts[107])))
	br = *(*int32)(unsafe.Add(a, uint32(int32(uint32(C)>>(uint(w)%32))&e)+uint32(_consts[108])))
	bs = *(*int32)(unsafe.Add(a, uint32(C&x<<(uint(y)%32))+uint32(_consts[109])))
	ap = bp ^ (bq ^ (br ^ bs))
	bt = *(*int32)(unsafe.Add(a, uint32(q+8)))
	D = bt ^ ai
	bu = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(u)%32))&e)+uint32(_consts[106])))
	bv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(v)%32))&e)+uint32(_consts[107])))
	bw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(D)>>(uint(w)%32))&e)+uint32(_consts[108])))
	bx = *(*int32)(unsafe.Add(a, uint32(D&x<<(uint(y)%32))+uint32(_consts[109])))
	aq = bu ^ (bv ^ (bw ^ bx))
	by = *(*int32)(unsafe.Add(a, uint32(q+4)))
	E = by ^ aj
	bz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(u)%32))&e)+uint32(_consts[106])))
	bA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(v)%32))&e)+uint32(_consts[107])))
	bB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(E)>>(uint(w)%32))&e)+uint32(_consts[108])))
	bC = *(*int32)(unsafe.Add(a, uint32(E&x<<(uint(y)%32))+uint32(_consts[109])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(az&c<<(uint(d)%32))+uint32(_consts[105])))
	aA = int32(uint32(az)>>(uint(b)%32)) ^ bI
	bJ = *(*int32)(unsafe.Add(a, uint32(aA&c<<(uint(d)%32))+uint32(_consts[105])))
	aB = int32(uint32(aA)>>(uint(b)%32)) ^ bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aB&c<<(uint(d)%32))+uint32(_consts[105])))
	aC = int32(uint32(aB)>>(uint(b)%32)) ^ bK
	bL = *(*int32)(unsafe.Add(a, uint32(aC&c<<(uint(d)%32))+uint32(_consts[105])))
	aD = bG ^ (bL ^ aw) ^ int32(uint32(aC)>>(uint(b)%32))
	bM = *(*int32)(unsafe.Add(a, uint32(aD&c<<(uint(d)%32))+uint32(_consts[105])))
	aE = int32(uint32(aD)>>(uint(b)%32)) ^ bM
	bN = *(*int32)(unsafe.Add(a, uint32(aE&c<<(uint(d)%32))+uint32(_consts[105])))
	aF = int32(uint32(aE)>>(uint(b)%32)) ^ bN
	bO = *(*int32)(unsafe.Add(a, uint32(aF&c<<(uint(d)%32))+uint32(_consts[105])))
	aG = int32(uint32(aF)>>(uint(b)%32)) ^ bO
	bP = *(*int32)(unsafe.Add(a, uint32(aG&c<<(uint(d)%32))+uint32(_consts[105])))
	aH = bF ^ (bP ^ av) ^ int32(uint32(aG)>>(uint(b)%32))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH&c<<(uint(d)%32))+uint32(_consts[105])))
	aI = int32(uint32(aH)>>(uint(b)%32)) ^ bQ
	bR = *(*int32)(unsafe.Add(a, uint32(aI&c<<(uint(d)%32))+uint32(_consts[105])))
	aJ = int32(uint32(aI)>>(uint(b)%32)) ^ bR
	bS = *(*int32)(unsafe.Add(a, uint32(aJ&c<<(uint(d)%32))+uint32(_consts[105])))
	aK = int32(uint32(aJ)>>(uint(b)%32)) ^ bS
	bT = *(*int32)(unsafe.Add(a, uint32(aK&c<<(uint(d)%32))+uint32(_consts[105])))
	aL = bE ^ (bT ^ ax) ^ int32(uint32(aK)>>(uint(b)%32))
	bU = *(*int32)(unsafe.Add(a, uint32(aL&c<<(uint(d)%32))+uint32(_consts[105])))
	aM = int32(uint32(aL)>>(uint(b)%32)) ^ bU
	bV = *(*int32)(unsafe.Add(a, uint32(aM&c<<(uint(d)%32))+uint32(_consts[105])))
	aN = int32(uint32(aM)>>(uint(b)%32)) ^ bV
	bW = *(*int32)(unsafe.Add(a, uint32(aN&c<<(uint(d)%32))+uint32(_consts[105])))
	aO = int32(uint32(aN)>>(uint(b)%32)) ^ bW
	bX = *(*int32)(unsafe.Add(a, uint32(aO&c<<(uint(d)%32))+uint32(_consts[105])))
	aP = bD ^ (bX ^ ay) ^ int32(uint32(aO)>>(uint(b)%32))
	bY = *(*int32)(unsafe.Add(a, uint32(aP&c<<(uint(d)%32))+uint32(_consts[105])))
	aQ = int32(uint32(aP)>>(uint(b)%32)) ^ bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ&c<<(uint(d)%32))+uint32(_consts[105])))
	aR = int32(uint32(aQ)>>(uint(b)%32)) ^ bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aR&c<<(uint(d)%32))+uint32(_consts[105])))
	aS = int32(uint32(aR)>>(uint(b)%32)) ^ b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aS&c<<(uint(d)%32))+uint32(_consts[105])))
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
	b3 = *(*int32)(unsafe.Add(a, uint32((b2^P)&k<<(uint(i)%32))+uint32(_consts[105])))
	g = 8
	aU = b3 ^ int32(uint32(P)>>(uint(g)%32))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	b5 = *(*int32)(unsafe.Add(a, uint32((b4^aU)&k<<(uint(i)%32))+uint32(_consts[105])))
	aV = int32(uint32(aU)>>(uint(g)%32)) ^ b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	b7 = *(*int32)(unsafe.Add(a, uint32((b6^aV)&k<<(uint(i)%32))+uint32(_consts[105])))
	aW = int32(uint32(aV)>>(uint(g)%32)) ^ b7
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	b9 = *(*int32)(unsafe.Add(a, uint32((b8^aW)&k<<(uint(i)%32))+uint32(_consts[105])))
	aX = int32(uint32(aW)>>(uint(g)%32)) ^ b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f+4))))
	cb = *(*int32)(unsafe.Add(a, uint32((ca^aX)&k<<(uint(i)%32))+uint32(_consts[105])))
	aY = int32(uint32(aX)>>(uint(g)%32)) ^ cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	cd = *(*int32)(unsafe.Add(a, uint32((cc^aY)&k<<(uint(i)%32))+uint32(_consts[105])))
	aZ = int32(uint32(aY)>>(uint(g)%32)) ^ cd
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	cf = *(*int32)(unsafe.Add(a, uint32((ce^aZ)&k<<(uint(i)%32))+uint32(_consts[105])))
	a0 = int32(uint32(aZ)>>(uint(g)%32)) ^ cf
	a1 = 7
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	ch = *(*int32)(unsafe.Add(a, uint32((cg^a0)&k<<(uint(i)%32))+uint32(_consts[105])))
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
func Fn1700(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, f, g, d, h, e, i, a int32
	b = -2
	if l0 == 0 {
		a = b
	} else {
		f = *(*int32)(unsafe.Add(c, uint32(l0)+32))
		if f == 0 {
			a = b
		} else {
			g = *(*int32)(unsafe.Add(c, uint32(l0)+36))
			if g == 0 {
				a = b
			} else {
				d = *(*int32)(unsafe.Add(c, uint32(l0)+28))
				if d == 0 {
					a = b
				} else {
					h = *(*int32)(unsafe.Add(c, uint32(d)))
					if h != l0 {
						a = b
					} else {
						e = *(*int32)(unsafe.Add(c, uint32(d)+4))
						if 31 < uint32(e-16180) {
							a = b
						} else {
							if e != 16193 {
								a = 0
							} else {
								i = *(*int32)(unsafe.Add(c, uint32(d)+64))
								a = base.B2i32(i == 0)
							}
						}
					}
				}
			}
		}
	}
	return a
}
func Fn1702(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var d, e, f, g, h, b, i int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110]))) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[111]))) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+2872)) = 19313832
	*(*int32)(unsafe.Add(a, uint32(l0)+2860)) = 19313812
	*(*int32)(unsafe.Add(a, uint32(l0)+2848)) = 19313792
	*(*int32)(unsafe.Add(a, uint32(l0)+2864)) = l0 + 2684
	*(*int32)(unsafe.Add(a, uint32(l0)+2852)) = l0 + 2440
	*(*int32)(unsafe.Add(a, uint32(l0)+2840)) = l0 + 148
	e = d
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		f = l0 + e
		g = 0
		*(*uint16)(unsafe.Add(a, uint32(f+152))) = uint16(g)
		*(*uint16)(unsafe.Add(a, uint32(f+148))) = uint16(g)
		h = e + 8
		if h != 1144 {
			e = h
			continue
		}
		break
		break
	}
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2756)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2752)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2748)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2744)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2740)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2736)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2732)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2728)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2724)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2720)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2716)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2712)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2708)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2704)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2700)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2696)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2692)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2688)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2684)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2556)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2552)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2548)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2544)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2540)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2536)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2532)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2528)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2524)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2520)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2516)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2512)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2508)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2504)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2500)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2496)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2492)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2488)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2484)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2480)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2476)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2472)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2468)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2464)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2460)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2456)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2452)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2448)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2444)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0)+2440)) = uint16(b)
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[112]))) = 0
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+1172)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113]))) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))) = b
	m.StepsLeft = c
	return
}
func Fn1711(m *base.Module) int32 {
	return 16950614
}
func Fn1712(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0-3) < 4294967287 {
		a = 9
	} else {
		a = 2 - l0
	}
	b = *(*int32)(unsafe.Add(c, uint32(a<<2)+uint32(_consts[115])))
	return b
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12590(m, l1*l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1714(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12593(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1808(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c & -65
	return 2
}
func Fn1810(m *base.Module, l0 int32, l1 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn1852(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 1
	return
}
func Fn1856(m *base.Module, l0 int32) int32 {
	return 152
}
func Fn1871(m *base.Module, l0 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 8589934594
	return
}
func Fn1874(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, f, b, g, h, j, k, l, d, i int32
	e = 0
	f = *(*int32)(unsafe.Add(c, uint32(l0)+32))
	if f == e {
		m.StepsLeft = a
		return 0
	}
	b = f
	g = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		h = g + 24
		j = *(*int32)(unsafe.Add(c, uint32(b)+16))
		if j != 0 {
			k = *(*int32)(unsafe.Add(c, uint32(b)+4))
			l = *(*int32)(unsafe.Add(c, uint32(b)))
			d = h + k - l
		} else {
			d = h
		}
		i = *(*int32)(unsafe.Add(c, uint32(b)+12))
		if i != 0 {
			b = i
			g = d
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return d
}
func Fn1880(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, k, l, e, f, g, h, c, n, o, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = k - l
	f = l0 + 8
	if f != d {
		g = d
		h = e
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			c = *(*int32)(unsafe.Add(a, uint32(g)+12))
			n = *(*int32)(unsafe.Add(a, uint32(c)+4))
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			i = n - o + h
			if f != c {
				g = c
				h = i
				continue
			}
			break
			break
		}
		j = i
	} else {
		j = e
	}
	m.StepsLeft = b
	return j
}
func Fn1912(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn1915(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn1917(m *base.Module, l0 int32) int32 {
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
func Fn1918(m *base.Module, l0 int32) {
	a := m.M
	base.MemoryFill(m, l0, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 32768
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = 1099512152064
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l0 + 8
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = 8589934594
	return
}
func Fn1933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l1))) = 8589934594
	return
}
func Fn1940(m *base.Module, l0 int32) int32 {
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
func Fn1988(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[62]))
	if n != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto e
f:
	i = *(*int32)(unsafe.Add(b, uint32(d)))
	if i == 0 {
		m.StepsLeft = a - 1
		Fn5623(m, d)
		b = m.M
		a = m.StepsLeft
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(d))) = i - 1
	goto c
g:
	j = *(*int32)(unsafe.Add(b, _consts[8]))
	if j == 0 {
		goto h
	}
	c = j
i:
	if c == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[10]))
	if p != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
h:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn1989(m *base.Module, l0 int32) int32 {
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
func Fn1995(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, l, n, d, o, g, p, j, h, i, k, q, c, r, s, e int32
	var t, u int32
	var v, w, x int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l != -1 {
		w = *(*int64)(unsafe.Add(a, uint32(f)))
		x = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(f))) = x
		*(*int64)(unsafe.Add(a, uint32(l1))) = w
		m.StepsLeft = b
		return
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = n - 8
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G0
	g = o - 16
	m.G0 = g
	if d == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[62]))
	if p != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = g + 16
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	v = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	m.StepsLeft = b
	return
c:
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j == 0 {
		goto d
	}
	c = j
e:
	if c == 0 {
		e = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	if r != 0 {
		e = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn5620(m, s, d)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	t = Fn5502(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, t, d)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	m.StepsLeft = b - 1
	h = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	i = 0
	if h == i {
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if k == 0 {
		e = i
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = q
	goto e
}
func Fn1996(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, o, p, q, r, s, t, u, v, f, g, w, x, y, z, A int32
	var h, B, C, b, d, D, E, F, G, H, I, J, i, K, L, j int32
	var N, O, k, P, Q, R, S, T, U, V, l, W, X, Y, Z, aa int32
	var ab, ac, ad, ae int32
	var n int64
	e = 0
	o = m.G1
	p = m.G1
	if p == 2 {
		goto b
	}
	f = e
c:
	if base.B2i32(o == e)|base.B2i32(f == 0) != 0 {
		goto d
	}
e:
	m.StepsLeft = c
	return
f:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	m.StepsLeft = c
	return
b:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	f = v
	goto c
d:
	g = 0
	w = m.G1
	if w == 2 {
		goto g
	}
	b = 20090340
	d = g
h:
	D = m.G1
	if D == 2 {
		goto i
	}
	i = g
j:
	K = m.G1
	if K == 0 {
		goto k
	}
l:
	L = m.G1
	j = 0
	if base.B2i32(L == j)|base.B2i32(i == j) != 0 {
		goto m
	}
	k = d
n:
	P = m.G1
	if P == 0 {
		goto o
	}
a:
	Z = m.G1
	if Z == 1 {
		goto f
	}
	goto e
g:
	x = m.G2
	y = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(x))) = z - 8
	A = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = B
	d = C
	goto h
p:
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 0
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U + 4
	V = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 8
	goto a
i:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	i = J
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	goto l
m:
	m.StepsLeft = c - 1
	N = Fn5695(m, 131072)
	a = m.M
	c = m.StepsLeft
	O = m.G1
	if O == 1 {
		goto p
	}
	k = N
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	goto a
}
func Fn1997(m *base.Module, l0 int32) {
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
func Fn2015(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, o, p, d, q, r, g, h, i, b, j, k, s, t, u, e int32
	var l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if f != 0 {
		o = *(*int32)(unsafe.Add(a, uint32(f)))
		p = base.I32_div_u_s(int32(1028), o+1)
		d = p + 396
	} else {
		d = 396
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if q != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
		g = d + r<<4 + 16
	} else {
		g = d
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == h {
		n = 0
	} else {
		b = i
		j = h
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			k = j + 24
			s = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if s != 0 {
				t = *(*int32)(unsafe.Add(a, uint32(b)+4))
				u = *(*int32)(unsafe.Add(a, uint32(b)))
				e = k + t - u
			} else {
				e = k
			}
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if l != 0 {
				b = l
				j = e
				continue
			}
			break
			break
		}
		n = e
	}
	m.StepsLeft = c
	return n + g
}
func Fn2037(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn2039(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto f
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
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
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto g
	}
	c = i
h:
	if c == 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
g:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn2045(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	return e
}
func Fn2068(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn2072(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn2116(m *base.Module, l0 int32) int32 {
	return 64
}
func Fn2124(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2126(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn2154(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn2158(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn2181(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	b := m.M
	var N, aj, i, k, r, O, s, t, u, P, l, Q, R, v, w, x int32
	var S, T, c, U, n, e, f, V, ak, y, z, g, h, o, al, A int32
	var d, p, am, B, C, D, W, X, Y, Z, j, E, an, ao, aa, ab int32
	var q, F, G, H, ap, aq, ac int32
	var I, J, ad, K, ae, L, af, ag, ah, ai, ar int64
	N = 0
	I = 0
	aj = m.G0
	i = aj - 16
	m.G0 = i
	*(*int64)(unsafe.Add(b, uint32(i)+8)) = I
	k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	r = i + 8
	O = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	s = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
	t = 1
	if s == t {
		goto i
	}
	u = 3 - s
	P = O & -2
	if P <= u {
		w = u
		x = N
		goto c
	}
	l = u
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(k+l))))
	R = base.B2i32(Q != 0)
	if Q != 0 {
		w = l
		x = R
		goto c
	}
	v = l + 2
	if v < P {
		l = v
		goto j
	}
	w = v
	x = R
c:
	S = 1
	T = w ^ S
	c = 2
	U = x
	n = k + s&S
k:
	e = k + T
	if uint32(e) <= uint32(n) {
		g = n
		h = t
		goto d
	}
	f = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[116]))))
	if ak&1 != 0 {
		goto m
	}
	switch V - 43 {
	case 0:
		goto n
	default:
		z = f
	case 2:
		goto o
	}
e:
	g = z
	h = t
d:
	if uint32(e) <= uint32(g) {
		d = g
		goto f
	}
	o = g
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	al = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if al != 48 {
		d = o
		goto f
	}
	A = o + c
	if uint32(A) < uint32(e) {
		o = A
		goto p
	}
	d = A
f:
	if uint32(e) <= uint32(d) {
		goto q
	}
	p = 0
	J = I
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = int32(*(*int8)(unsafe.Add(b, uint32(p+d))))
	B = am - 48
	if uint32(B) <= 9 {
		goto s
	}
	D = p
	K = J
t:
	W = base.B2i32(uint32(B) < 10)
	if 0 <= K {
		X = W
		Y = D
		L = K
		goto g
	}
	if h != 0 {
		goto u
	}
	ae = int64(-9223372036854775807 - 1)
v:
	Z = W
	j = D
	ag = ae
w:
	*(*int64)(unsafe.Add(b, uint32(r))) = ag
	if j != 0 {
		goto h
	}
	if g != d {
		goto h
	}
a:
	ab = c * 19
	if uint32(j) < uint32(ab) {
		goto b
	}
	if uint32(ab) < uint32(j) {
		goto x
	}
	q = 0
	F = d
y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	H = int32(*(*uint8)(unsafe.Add(b, uint32(q)+uint32(_consts[117]))))
	ap = base.B2i32(G != H)
	if ap == 0 {
		goto z
	}
A:
	if G != H {
		goto B
	}
	aq = int32(*(*int8)(unsafe.Add(b, uint32(d+c*18))))
	ac = aq - 56
C:
	if ac < 0 {
		goto b
	}
	if h != 0 {
		goto D
	}
	ah = int64(-9223372036854775807 - 1)
E:
	*(*int64)(unsafe.Add(b, uint32(r))) = ah
b:
	ar = *(*int64)(unsafe.Add(b, uint32(i)+8))
	m.G0 = i + 16
	m.StepsLeft = a
	return ar
i:
	T = O
	c = 1
	U = N
	n = k
	goto k
m:
	y = f + c
	if uint32(y) < uint32(e) {
		f = y
		goto l
	}
	z = y
	goto e
n:
	z = f + c
	goto e
o:
	g = f + c
	h = 0
	goto d
g:
	if h != 0 {
		goto F
	}
	af = 0 - L
G:
	Z = X
	j = Y
	ag = af
	goto w
q:
	X = 1
	Y = 0
	L = I
	goto g
s:
	ad = base.I64_extend_i32_u(B) + J*10
	C = p + c
	if uint32(d+C) < uint32(e) {
		p = C
		J = ad
		goto r
	}
	D = C
	K = ad
	goto t
u:
	ae = 9223372036854775807
	goto v
F:
	af = L
	goto G
h:
	if Z|U != 0 {
		goto a
	}
	E = j + d
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(an)+uint32(_consts[116]))))
	if ao&1 == 0 {
		goto a
	}
	aa = E + c
	if uint32(aa) < uint32(e) {
		E = aa
		goto H
	}
	goto a
x:
	if h != 0 {
		goto I
	}
	ai = int64(-9223372036854775807 - 1)
J:
	*(*int64)(unsafe.Add(b, uint32(r))) = ai
	goto b
z:
	if uint32(q) < 17 {
		q = q + 1
		F = F + c
		goto y
	}
	goto A
B:
	ac = (base.I32_extend8_s(G) - base.I32_extend8_s(H)) * 10
	goto C
D:
	ah = 9223372036854775807
	goto E
I:
	ai = 9223372036854775807
	goto J
}
func Fn2198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, c, d, e, g, k, l, h, i, j int32
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto c
	}
	c = l0
	d = l1
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if e == g {
		goto e
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[118]))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[118]))))
	h = k - l
	if h != 0 {
		j = h
		goto a
	}
f:
	i = 1
	c = c + i
	d = d + i
	goto d
a:
	m.StepsLeft = a
	return j
b:
	if l1 != 0 {
		goto g
	}
	f = 0
h:
	j = f
	goto a
g:
	f = -1
	goto h
c:
	m.StepsLeft = a
	return 1
e:
	if e != 0 {
		goto f
	}
	m.StepsLeft = a
	return 0
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[119]))
	return a
}
func Fn2217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, l, h, d, n, i, j, k, e, o, f, g, p, q int32
	c = -348
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[120])))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if d == 0 {
		f = h
		g = d
		goto a
	}
	if h != d {
		f = h
		g = d
		goto a
	}
	n = 1
	i = l1 + n
	j = l + n
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if e == 0 {
		f = k
		g = e
		goto a
	}
	o = 1
	if k == e {
		i = i + o
		j = j + o
		goto c
	}
	f = k
	g = e
a:
	if g-f == 0 {
		goto d
	}
	p = c + 12
	if p != 0 {
		c = p
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	q = *(*int32)(unsafe.Add(b, uint32(c)+uint32(_consts[121])))
	m.StepsLeft = a
	return q
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	return b
}
func Fn2303(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	return a
}
func Fn2304(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2314(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return base.I32_wrap_i64(i)
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 0
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return -1
		}
		m.StepsLeft = a
		return base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn2383(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return base.I32_wrap_i64(d)
}
func Fn2315(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return i
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return int64(-9223372036854775807 - 1)
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 9223372036854775807
		}
		m.StepsLeft = a
		return base.I64_trunc_sat_f64_s(f)
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn2383(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return d
}
func Fn2316(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, i, j, d int64
	var e, k, l, h, c, n, o, p, q int32
	var f float64
	_ = q
	g = 0
	e = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+16)))
	if e&36 != 0 {
		i = *(*int64)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a
		return i
	}
	if e&8 != 0 {
		f = *(*float64)(unsafe.Add(b, uint32(l0)))
		if base.F64_lt(f, float64(-9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return int64(-9223372036854775807 - 1)
		}
		if base.F64_gt(f, float64(9.223372036854775e+18)) != 0 {
			m.StepsLeft = a
			return 9223372036854775807
		}
		m.StepsLeft = a
		return base.I64_trunc_sat_f64_s(f)
	}
	if e&18 == 0 {
		d = g
	} else {
		k = *(*int32)(unsafe.Add(b, uint32(l0)+8))
		if k == 0 {
			d = g
		} else {
			l = m.G0
			h = 16
			c = l - h
			m.G0 = c
			*(*int64)(unsafe.Add(b, uint32(c)+8)) = 0
			n = *(*int32)(unsafe.Add(b, uint32(l0)+8))
			o = *(*int32)(unsafe.Add(b, uint32(l0)+12))
			p = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+18)))
			m.StepsLeft = a - 1
			q = Fn2383(m, n, c+8, o, p)
			b = m.M
			a = m.StepsLeft
			j = *(*int64)(unsafe.Add(b, uint32(c)+8))
			m.G0 = c + h
			d = j
		}
	}
	m.StepsLeft = a
	return d
}
func Fn2318(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b&63)+uint32(_consts[122]))))
	return c
}
func Fn2339(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn2351(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+144)))
	return a
}
func Fn2369(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*int16)(unsafe.Add(b, uint32(l0)+16)))
	return a
}
func Fn2370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, g, d, e, h, i, f int32
	if l0 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(c)+4))
	d = 2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	e = c + d<<2
	h = *(*int32)(unsafe.Add(b, uint32(e)))
	if l1 == h {
		goto c
	}
	i = *(*int32)(unsafe.Add(b, uint32(e+4)))
	f = i + d
	if f < g {
		d = f
		goto b
	}
a:
	m.StepsLeft = a
	return 0
c:
	m.StepsLeft = a
	return e + 8
}
func Fn2371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var R, g, S, h, T, w, i, U, n, c, x, y, z, A, o, B int32
	var C, D, p, E, F, V, e, G, q, r, W, s, j, H, I, t int32
	var d, u, f, J, v, K, L, k, l, N, O, X, P, Y, Z, aa int32
	var Q int32
	if l1 == 0 {
		goto a
	}
	if l1&3 == 0 {
		c = l1
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if R == 0 {
		goto f
	}
	g = l1 + 1
	if g&3 == 0 {
		c = g
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if S == 0 {
		e = g
		goto c
	}
	h = l1 + 2
	if h&3 == 0 {
		c = h
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if T == 0 {
		e = h
		goto c
	}
	w = 3
	i = l1 + w
	if i&w == 0 {
		c = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if U == 0 {
		e = i
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		e = n
		goto c
	}
	c = n
b:
	x = c - 5
	y = c - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = 4
	A = x + z
	o = y + z
	B = *(*int32)(unsafe.Add(b, uint32(o)))
	C = -2139062144
	if (16843008-B|B)&C == C {
		x = A
		y = o
		goto g
	}
	D = A
	p = o
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = 1
	F = D + E
	V = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if V != 0 {
		D = F
		p = p + E
		goto h
	}
	e = F
c:
	G = e - l1
i:
	if l0 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(l0)+128))
	if q == 0 {
		goto a
	}
	r = G & 1073741823
	W = *(*int32)(unsafe.Add(b, uint32(q)+4))
	s = 2
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = q + s<<2
	H = j + 8
	if r == 0 {
		goto k
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	if I == 0 {
		goto l
	}
	t = j + 9
	d = l1
	u = r - 1
	f = I
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	J = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if f != J {
		k = d
		l = f
		goto d
	}
	if J == 0 {
		k = d
		l = f
		goto d
	}
	if u == 0 {
		k = d
		l = f
		goto d
	}
	v = 1
	K = d + v
	L = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	if L != 0 {
		t = t + v
		d = K
		u = u - v
		f = L
		goto m
	}
	k = K
	l = 0
d:
	N = k
	O = l
n:
	X = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	P = O - X
o:
	if P != 0 {
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(r+H))))
	if Y != 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(b, uint32(j)))
	m.StepsLeft = a
	return Z
a:
	m.StepsLeft = a
	return 0
f:
	G = 0
	goto i
e:
	aa = *(*int32)(unsafe.Add(b, uint32(j+4)))
	Q = aa + s
	if Q < W {
		s = Q
		goto j
	}
	goto a
k:
	P = 0
	goto o
l:
	N = l1
	O = 0
	goto n
}
func Fn2372(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn2373(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+151)))
	return base.B2i32(a == 2)
}
func Fn2375(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)+200))
	return a
}
func Fn2388(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2442(m *base.Module, l0 int32) int32 {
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
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))))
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
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+uint32(_consts[116]))))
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
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z<<3|G)+uint32(_consts[123]))))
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
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[124]))))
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
	B = W + 19316848
	C = 16871670
j:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	D = C
	E = aV
k:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[118]))))
	if E != aX {
		d = g
		goto a
	}
	d = 4
	goto a
aa:
	B = e + 19316848
	C = 16871665
	goto j
ab:
	D = 16871666
	E = A
	goto k
ac:
	B = S + 19316848
	C = 16871666
	goto j
ad:
	D = 16871667
	E = A
	goto k
ae:
	B = T + 19316848
	C = 16871667
	goto j
af:
	D = 16871668
	E = A
	goto k
ag:
	B = U + 19316848
	C = 16871668
	goto j
ah:
	D = 16871669
	E = A
	goto k
ai:
	B = V + 19316848
	C = 16871669
	goto j
aj:
	D = 16871670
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
	i = an + 19316848
	j = 16779305
b:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	k = j
	l = a4
c:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[118]))))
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
	N = af + 19316848
	O = 16833711
m:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	P = O
	Q = a1
n:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[118]))))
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
	o = ac + 19316848
	p = 16829148
e:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	q = p
	r = aY
f:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[118]))))
	if r != a0 {
		d = g
		goto a
	}
	d = 6
	goto a
aH:
	o = e + 19316848
	p = 16829142
	goto e
aI:
	q = 16829143
	r = n
	goto f
aJ:
	o = X + 19316848
	p = 16829143
	goto e
aK:
	q = 16829144
	r = n
	goto f
aL:
	o = Y + 19316848
	p = 16829144
	goto e
aM:
	q = 16829145
	r = n
	goto f
aN:
	o = Z + 19316848
	p = 16829145
	goto e
aO:
	q = 16829146
	r = n
	goto f
aP:
	o = aa + 19316848
	p = 16829146
	goto e
aQ:
	q = 16829147
	r = n
	goto f
aR:
	o = ab + 19316848
	p = 16829147
	goto e
aS:
	q = 16829148
	r = n
	goto f
aB:
	N = e + 19316848
	O = 16833708
	goto m
aC:
	P = 16833709
	Q = L
	goto n
aD:
	N = ad + 19316848
	O = 16833709
	goto m
aE:
	P = 16833710
	Q = L
	goto n
aF:
	N = ae + 19316848
	O = 16833710
	goto m
aG:
	P = 16833711
	Q = L
	goto n
al:
	i = e + 19316848
	j = 16779297
	goto b
am:
	k = 16779298
	l = h
	goto c
an:
	i = ag + 19316848
	j = 16779298
	goto b
ao:
	k = 16779299
	l = h
	goto c
ap:
	i = ah + 19316848
	j = 16779299
	goto b
aq:
	k = 16779300
	l = h
	goto c
ar:
	i = ai + 19316848
	j = 16779300
	goto b
as:
	k = 16779301
	l = h
	goto c
at:
	i = aj + 19316848
	j = 16779301
	goto b
au:
	k = 16779302
	l = h
	goto c
av:
	i = ak + 19316848
	j = 16779302
	goto b
aw:
	k = 16779303
	l = h
	goto c
ax:
	i = al + 19316848
	j = 16779303
	goto b
ay:
	k = 16779304
	l = h
	goto c
az:
	i = am + 19316848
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
	t = aA + 19316848
	u = 16845580
g:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	v = u
	w = ba
h:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+uint32(_consts[118]))))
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
	ar = aq + 19316848
	as = 16893929
s:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = as
	au = a7
t:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+uint32(_consts[118]))))
	if au != a9 {
		d = g
		goto a
	}
	d = 7
	goto a
a6:
	ar = e + 19316848
	as = 16893927
	goto s
a7:
	at = 16893928
	au = ao
	goto t
a8:
	ar = ap + 19316848
	as = 16893928
	goto s
a9:
	at = 16893929
	au = ao
	goto t
aT:
	t = e + 19316848
	u = 16845574
	goto g
aU:
	v = 16845575
	w = s
	goto h
aV:
	t = av + 19316848
	u = 16845575
	goto g
aW:
	v = 16845576
	w = s
	goto h
aX:
	t = aw + 19316848
	u = 16845576
	goto g
aY:
	v = 16845577
	w = s
	goto h
aZ:
	t = ax + 19316848
	u = 16845577
	goto g
a0:
	v = 16845578
	w = s
	goto h
a1:
	t = ay + 19316848
	u = 16845578
	goto g
a2:
	v = 16845579
	w = s
	goto h
a3:
	t = az + 19316848
	u = 16845579
	goto g
a4:
	v = 16845580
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
func Fn2443(m *base.Module) int32 {
	return 19316600
}
func Fn2444(m *base.Module) int32 {
	return 3055000
}
func Fn2445(m *base.Module) int32 {
	return 0
}
func Fn2451(m *base.Module, l0 int32) int64 {
	b := m.M
	var a int64
	a = *(*int64)(unsafe.Add(b, uint32(l0)+40))
	return a
}
func Fn2452(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+104))
	return a
}
func Fn2453(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	return a
}
func Fn2457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+524)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+480)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+476)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+472)) = l1
	return b
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, c, d, e int32
	_ = f
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0)+480)) = a
	f = base.B2i32(a < l1)
	if a < l1 {
		c = l1
	} else {
		c = a
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+524)) = c
	if a < l1 {
		d = l0
	} else {
		d = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+476)) = d
	if a < l1 {
		e = 1369
	} else {
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+472)) = e
	return 0
}
func Fn2461(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+320)) = 1
	return
}
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn2478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var d, e, t, n, b, f, u, o, c, h, i, j, p, v, w, q int32
	var k, r, l, s int32
	d = 0
	if l1 == d {
		b = d
		goto a
	}
	e = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(g, uint32(e+(l2-1)))))
	if t != 32 {
		b = e
		goto a
	}
	n = e - 1
	if n != 0 {
		e = n
		goto c
	}
	b = 0
a:
	if l3 == 0 {
		c = d
		goto b
	}
	f = l3
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(g, uint32(l4-1+f))))
	if u != 32 {
		goto e
	}
	o = f - 1
	if o != 0 {
		f = o
		goto d
	}
	c = d
b:
	if b < c {
		goto f
	}
	h = c
g:
	if h != 0 {
		goto h
	}
i:
	l = 0
j:
	if l != 0 {
		goto k
	}
	s = b - c
l:
	m.StepsLeft = a
	return s
e:
	c = f
	goto b
f:
	h = b
	goto g
h:
	i = l2
	j = l4
	p = h
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	w = int32(*(*uint8)(unsafe.Add(g, uint32(j))))
	q = v - w
	if q != 0 {
		l = q
		goto j
	}
	k = 1
	r = p - k
	if r != 0 {
		i = i + k
		j = j + k
		p = r
		goto m
	}
	goto i
k:
	s = l
	goto l
}
func Fn2488(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+81)))
	return a
}
func Fn2490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var z, c, A, f, B, g, C, l, h, D, i, d, n, o, p, q int32
	var j, r, s, t, k, u, v, E, e, w, F, x, G, y int32
	z = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+10)))
	if z&4 != 0 {
		goto c
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	x = int32(uint32(F) >> 4)
	if x != 0 {
		goto d
	}
	y = l1
e:
	m.StepsLeft = a
	return y
c:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&3 == 0 {
		d = c
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if A == 0 {
		goto f
	}
	f = c + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if B == 0 {
		e = f
		goto b
	}
	g = c + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		e = g
		goto b
	}
	l = 3
	h = c + l
	if h&l == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		e = h
		goto b
	}
	i = c + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	n = d - 5
	o = d - 4
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	p = 4
	q = n + p
	j = o + p
	r = *(*int32)(unsafe.Add(b, uint32(j)))
	s = -2139062144
	if (16843008-r|r)&s == s {
		n = q
		o = j
		goto g
	}
	t = q
	k = j
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = 1
	v = t + u
	E = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if E != 0 {
		t = v
		k = k + u
		goto h
	}
	e = v
b:
	w = e - c
i:
	m.StepsLeft = a
	return w + c + 1
f:
	w = 0
	goto i
d:
	G = *(*int32)(unsafe.Add(b, uint32(x<<2)+uint32(_consts[120])))
	y = G
	goto e
}
func Fn2491(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, c, W, j, X, k, Y, y, l, Z, q, d, z, A, B, C int32
	var r, D, E, F, s, G, H, aa, f, t, g, h, ab, n, ac, o int32
	var ad, p, ae, u, e, I, J, K, L, v, N, O, P, w, Q, R int32
	var af, i, S, T, U, V int32
	x = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+10)))
	if x&512 != 0 {
		goto e
	}
	U = 0
f:
	m.StepsLeft = a
	return U
e:
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&3 == 0 {
		d = c
		goto a
	}
	W = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if W == 0 {
		goto g
	}
	j = c + 1
	if j&3 == 0 {
		d = j
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if X == 0 {
		f = j
		goto b
	}
	k = c + 2
	if k&3 == 0 {
		d = k
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if Y == 0 {
		f = k
		goto b
	}
	y = 3
	l = c + y
	if l&y == 0 {
		d = l
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Z == 0 {
		f = l
		goto b
	}
	q = c + 4
	if q&3 != 0 {
		f = q
		goto b
	}
	d = q
a:
	z = d - 5
	A = d - 4
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = 4
	C = z + B
	r = A + B
	D = *(*int32)(unsafe.Add(b, uint32(r)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = r
		goto h
	}
	F = C
	s = r
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = F + G
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if aa != 0 {
		F = H
		s = s + G
		goto i
	}
	f = H
b:
	t = f - c
j:
	if x&4 != 0 {
		goto k
	}
	T = c + t
l:
	U = T + 1
	goto f
g:
	t = 0
	goto j
k:
	g = c + t
	h = g + 1
	if h&3 == 0 {
		e = h
		goto c
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if ab == 0 {
		goto m
	}
	n = g + 2
	if n&3 == 0 {
		e = n
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if ac == 0 {
		i = n
		goto d
	}
	V = 3
	o = g + V
	if o&V == 0 {
		e = o
		goto c
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(o))))
	if ad == 0 {
		i = o
		goto d
	}
	p = g + 4
	if p&3 == 0 {
		e = p
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if ae == 0 {
		i = p
		goto d
	}
	u = g + 5
	if u&3 != 0 {
		i = u
		goto d
	}
	e = u
c:
	I = e - 5
	J = e - 4
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = 4
	L = I + K
	v = J + K
	N = *(*int32)(unsafe.Add(b, uint32(v)))
	O = -2139062144
	if (16843008-N|N)&O == O {
		I = L
		J = v
		goto n
	}
	P = L
	w = v
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	Q = 1
	R = P + Q
	af = int32(*(*uint8)(unsafe.Add(b, uint32(w))))
	if af != 0 {
		P = R
		w = w + Q
		goto o
	}
	i = R
d:
	S = i - h
p:
	T = S + h
	goto l
m:
	S = 0
	goto p
}
func Fn2492(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2502(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2506(m *base.Module, l0 int32, l1 int32) int32 {
	return 19319876
}
func Fn2519(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, e, f, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if c == 0 {
		b = 4096
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
		e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		f = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e | f<<8&b | 32768
		d = b
	} else {
		d = c
	}
	return d
}
func Fn2520(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
		return e
	}
	b = 4096
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+18)))
	c = f | g<<8&b | 32768
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	return c
}
func Fn2527(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2528(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2529(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l1))) = a
	return a
}
func Fn2534(m *base.Module, l0 int32, l1 int32) int32 {
	return 19319952
}
func Fn2535(m *base.Module, l0 int32, l1 int32) int32 {
	return 19320028
}
func Fn2537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	a := m.M
	var b, d, e, g, h, c int32
	var i, f int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int64)(unsafe.Add(a, uint32(b)))
	if i < l3+base.I64_extend_i32_s(l2) {
		goto b
	}
	if l2 != 0 {
		goto c
	}
d:
	c = 0
a:
	return c
b:
	if l2 != 0 {
		goto e
	}
f:
	d = 522
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	if f <= l3 {
		c = d
		goto a
	}
	e = base.I32_wrap_i64(f - l3)
	if e == 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, l1, g+base.I32_wrap_i64(l3), e)
	return 522
e:
	base.MemoryFill(m, l1, int32(0), l2)
	goto f
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, l1, h+base.I32_wrap_i64(l3), l2)
	goto d
}
func Fn2539(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn2540(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	var c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = c
	return 0
}
func Fn2543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 < c {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if l1 == 1 {
			d = *(*int32)(unsafe.Add(a, uint32(b)+44))
			*(*int32)(unsafe.Add(a, uint32(b)+44)) = d - 1
		} else {
			if 2 <= c {
				e = *(*int32)(unsafe.Add(a, uint32(b)+44))
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = e - 1
			} else {
			}
			f = *(*int32)(unsafe.Add(a, uint32(b)+40))
			*(*int32)(unsafe.Add(a, uint32(b)+40)) = f - 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	} else {
	}
	return 0
}
func Fn2545(m *base.Module, l0 int32) int32 {
	return 5633
}
func Fn2579(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var b, c, d int32
	b = 4
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = b + 1
	d = int32(*(*int8)(unsafe.Add(e, uint32(l1+b))))
	if 0 <= d {
		goto b
	}
	if uint32(b) < 12 {
		b = c
		goto a
	}
b:
	m.StepsLeft = a
	return c
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, d, i, c, j, k int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	g = *(*int32)(unsafe.Add(a, uint32(f)+40))
	h = base.I32_rem_u_s(e-b, g-4)
	d = b + h
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+14)))
	if i < d {
		c = b
	} else {
		c = d
	}
	*(*uint16)(unsafe.Add(a, uint32(l2)+16)) = uint16(c)
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = j + c - l1 + 4
	*(*uint16)(unsafe.Add(a, uint32(l2)+18)) = uint16(k)
	return
}
func Fn2666(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+212))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = l0
	return
}
func Fn2683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	a := m.M
	var l, e, f, c, g, n, h, i, d, j, o, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l+l1<<4)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f != 0 {
		c = f
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = *(*int32)(unsafe.Add(a, uint32(c)+8))
			n = *(*int32)(unsafe.Add(a, uint32(g)+20))
			if l2 == n {
				*(*int32)(unsafe.Add(a, uint32(g)+20)) = l3
			} else {
			}
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if h != 0 {
				c = h
				continue
			}
			break
			break
		}
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if i != 0 {
		d = i
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(d)+8))
			o = *(*int32)(unsafe.Add(a, uint32(j)+44))
			if l2 == o {
				*(*int32)(unsafe.Add(a, uint32(j)+44)) = l3
			} else {
			}
			k = *(*int32)(unsafe.Add(a, uint32(d)))
			if k != 0 {
				d = k
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn2709(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var c, k, u int64
	var v, H, I, J, f, g, l, h, K, n, o, L, N, w, x, e int32
	var p, i, y, O, z, A, P, Q, R, B, j, C, D, q, r, E int32
	var S, s, F, t, d, T, U, V, W, X, Y, Z, aa, G int32
	c = l1
	if uint64(c) <= 127 {
		goto a
	}
	if uint64(c) <= 16383 {
		goto b
	}
	if uint64(c) <= 72057594037927935 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
	t = base.I32_wrap_i64(c)
	d = 128
	T = int32(uint32(t)>>8) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(T)
	U = int32(uint32(t)>>15) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(U)
	V = int32(uint32(t)>>22) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(V)
	W = base.I32_wrap_i64(int64(uint64(c)>>29)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(W)
	X = base.I32_wrap_i64(int64(uint64(c)>>36)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(X)
	Y = base.I32_wrap_i64(int64(uint64(c)>>43)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(Y)
	Z = base.I32_wrap_i64(int64(uint64(c)>>50)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Z)
	aa = base.I32_wrap_i64(int64(uint64(c)>>57)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aa)
	G = 9
d:
	m.StepsLeft = b
	return G
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	m.StepsLeft = b
	return 1
b:
	v = base.I32_wrap_i64(c)
	H = v & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = int32(uint32(v)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	m.StepsLeft = b
	return 2
c:
	J = m.G0
	f = J - 16
	k = c
	g = 1
	l = f + 3
	h = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = base.I32_wrap_i64(k) | 128
	*(*uint8)(unsafe.Add(a, uint32(h+(f+6)))) = uint8(K)
	n = 1
	o = h + n
	u = int64(uint64(k) >> 7)
	if u != 0 {
		k = u
		g = g + n
		l = l + n
		h = o
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	N = L & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(N)
	w = g & 3
	x = 0
	if 4 <= uint32(g) {
		goto f
	}
	C = h
	D = x
g:
	q = l0 + D
	r = f + 6 + C
	E = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(S)
	s = 1
	F = E - s
	if F != 0 {
		q = q + s
		r = r - s
		E = F
		goto h
	}
i:
	G = o
	goto d
f:
	e = l
	p = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l0 + p
	y = 3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(O)
	z = 1
	A = 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+A))))
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(R)
	B = 4
	j = p + B
	if g&-4 != j {
		e = e - B
		p = j
		goto j
	}
	if w == 0 {
		goto i
	}
	C = j ^ -1 + o
	D = j
	goto g
}
func Fn2720(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	if l1 == 15 {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		h = *(*int32)(unsafe.Add(a, uint32(g)+108))
		*(*int32)(unsafe.Add(a, uint32(l2))) = f + h
		return
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(i)+56))
	c = *(*int32)(unsafe.Add(a, uint32(j+l1<<2+36)))
	d = 16711935
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.I32_rotr(c&d, int32(8)) | base.I32_rotr(c, int32(24))&d
	return
}
func Fn2737(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var f, g, d, b, h, i, j, k, e int32
	var l int64
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d != 0 {
		goto c
	}
d:
	m.StepsLeft = c
	return
c:
	b = d
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if h&16 == 0 {
		goto a
	}
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+11)) = uint8(i)
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if j != l1 {
		goto a
	}
	if l3 == 0 {
		goto f
	}
b:
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e != 0 {
		b = e
		goto e
	}
	goto d
f:
	l = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if l != l2 {
		goto a
	}
	goto b
	goto b
}
func Fn2747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, l, n, c, q, r, s, d, e, f, o, p, g, t int32
	var u, v, k, w int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h == 0 {
		m.StepsLeft = b
		return 0
	}
	if 2 <= l1 {
		i = l1 - 1
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		if j == 0 {
			d = 0
		} else {
			if 2 <= i {
				l = i - 1
				m.StepsLeft = b - 1
				n = Fn2747(m, l0, l)
				a = m.M
				b = m.StepsLeft
				c = *(*int32)(unsafe.Add(a, uint32(l0)))
				if c == 0 {
					d = n
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
					q = *(*int32)(unsafe.Add(a, uint32(c)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = q
					m.StepsLeft = b - 1
					r = Fn2747(m, l0, l)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
					d = c
				}
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(j)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = s
				*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
				d = j
			}
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
			m.StepsLeft = b
			return d
		}
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		f = *(*int32)(unsafe.Add(a, uint32(e)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		if f == 0 {
			k = 0
		} else {
			if 2 <= i {
				o = i - 1
				m.StepsLeft = b - 1
				p = Fn2747(m, l0, o)
				a = m.M
				b = m.StepsLeft
				g = *(*int32)(unsafe.Add(a, uint32(l0)))
				if g == 0 {
					k = p
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
					t = *(*int32)(unsafe.Add(a, uint32(g)+8))
					*(*int32)(unsafe.Add(a, uint32(l0))) = t
					m.StepsLeft = b - 1
					u = Fn2747(m, l0, o)
					a = m.M
					b = m.StepsLeft
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
					k = g
				}
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(f)+8))
				*(*int32)(unsafe.Add(a, uint32(l0))) = v
				*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
				k = f
			}
		}
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
		m.StepsLeft = b
		return e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	m.StepsLeft = b
	return h
}
func Fn2748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var r, e, c, g, h, i, n, s, f, d, j, k, l, o, t, p int32
	var u, q int32
	r = m.G0
	e = r - 16
	m.G0 = e
	g = l0
	i = l1
	c = g
	h = i
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		n = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if n != 0 {
			s = m.G0
			f = s - 16
			m.G0 = f
			j = n
			l = h
			d = j
			k = l
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				o = *(*int32)(unsafe.Add(b, uint32(d)+12))
				if o != 0 {
					m.StepsLeft = a - 1
					Fn2748(m, o, k, f+12)
					b = m.M
					a = m.StepsLeft
					t = *(*int32)(unsafe.Add(b, uint32(f)+12))
					*(*int32)(unsafe.Add(b, uint32(t)+8)) = d
				} else {
					*(*int32)(unsafe.Add(b, uint32(k))) = d
				}
				p = *(*int32)(unsafe.Add(b, uint32(d)+8))
				if p != 0 {
					j = p
					l = d + 8
					d = j
					k = l
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(b, uint32(e+12))) = d
			m.G0 = f + 16
			u = *(*int32)(unsafe.Add(b, uint32(e)+12))
			*(*int32)(unsafe.Add(b, uint32(u)+8)) = c
		} else {
			*(*int32)(unsafe.Add(b, uint32(h))) = c
		}
		q = *(*int32)(unsafe.Add(b, uint32(c)+8))
		if q != 0 {
			g = q
			i = c + 8
			c = g
			h = i
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = c
	m.G0 = e + 16
	m.StepsLeft = a
	return
}
func Fn2751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if f&2 != 0 {
		goto b
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(base.B2i32(l1 == 2))
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(base.B2i32(l1 != c))
	d = c
c:
	return d
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if g != base.B2i32(l1 != 0) {
		d = 8
		goto c
	}
	goto a
	goto a
}
func Fn2782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, g, c, h, d, e, i, f, j, k, l, n, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 1
	c = q + g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+c<<2))) = l1
	h = int32(uint32(c) >> (uint(g) % 32))
	if h == 0 {
		goto a
	}
	e = h
	f = c
	d = e
	i = f
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 2
	k = l0 + d<<(uint(j)%32)
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = l0 + i<<(uint(j)%32)
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(l) <= uint32(o) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	p = int32(uint32(d) >> 1)
	if p != 0 {
		e = p
		f = d
		d = e
		i = f
		goto b
	}
a:
	m.StepsLeft = b
	return
}
func Fn2784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l3))) = a
	return a
}
func Fn2802(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn2803(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var d, g, h, c, e, f, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(d)+296))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		if h != 0 {
		} else {
			c = l1
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				e = *(*int32)(unsafe.Add(a, uint32(c)+48))
				if e != 0 {
					c = e
					continue
				}
				break
				break
			}
			f = *(*int32)(unsafe.Add(a, uint32(c)+56))
			if f == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(f)+8))
				*(*int32)(unsafe.Add(a, uint32(d)+296)) = i
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn2812(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	return base.B2i32(a == 0)
}
func Fn2814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2831(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return base.B2i32(uint32(c) <= uint32(b))
}
func Fn2834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn2846(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, c int32
	b = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))))
	if e&8 == b {
		c = b
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))))
		if g&8 == 0 {
			c = b
		} else {
			h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
			i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[116]))))
			if i&8 == 0 {
				c = b
			} else {
				j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
				k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))))
				c = int32(uint32(k)>>3) & 1
			}
		}
	}
	return c
}
func Fn2849(m *base.Module, l0 int32) int32 {
	d := m.M
	var f, a, b, c, e, g, h, i int32
	f = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+1)))
	a = 1
	b = 7
	c = 9
	e = 15
	g = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+2)))
	i = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+3)))
	return (int32(uint32(base.I32_extend8_s(f<<(uint(a)%32)))>>(uint(b)%32))&c+f)&e<<8 | (int32(uint32(base.I32_extend8_s(g<<(uint(a)%32)))>>(uint(b)%32))&c+g)&e<<12 | (int32(uint32(base.I32_extend8_s(h<<(uint(a)%32)))>>(uint(b)%32))&c+h)<<4&240 | (int32(uint32(base.I32_extend8_s(i<<(uint(a)%32)))>>(uint(b)%32))&c+i)&e
}
func Fn2931(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0)+20)) = uint16(a)
	return 2
}
func Fn2996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var i, e, c, j, f, k, d, l, g, h int32
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	e = *(*int32)(unsafe.Add(b, uint32(i)+300))
	if e == 0 {
		goto a
	}
	c = e
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	if l1 == j {
		goto c
	}
	f = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if f != 0 {
		c = f
		goto b
	}
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+7)))
	if k&3 != 0 {
		goto a
	}
	d = e
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l1+44 == l {
		goto f
	}
	h = *(*int32)(unsafe.Add(b, uint32(d)+12))
	if h != 0 {
		d = h
		goto e
	}
a:
	m.StepsLeft = a
	return 0
c:
	*(*int32)(unsafe.Add(b, uint32(c))) = 0
	goto d
f:
	g = 0
	*(*int32)(unsafe.Add(b, uint32(d))) = g
	m.StepsLeft = a
	return g
}
func Fn3000(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, c, g, h, b int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if d&16 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	if f != 0 {
		goto a
	}
	c = 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	if g <= 0 {
		b = c
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if h != 0 {
		b = c
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn3003(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch d - 114 {
	case 0:
		goto c
	default:
	case 4:
		c = l0
		goto a
	}
b:
	return
a:
	f = 60
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(f)
	goto b
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if e != 118 {
		goto b
	}
	c = b
	goto a
}
func Fn3020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+7)))
	if e&1 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+44))
		c = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)+36))
			*(*int32)(unsafe.Add(a, uint32(c))) = d
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		}
	}
	return 0
}
func Fn3026(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3028(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b - 1
	return
}
func Fn3029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 1
	return 0
}
func Fn3036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, q, c, g, h, r, i, s, t, u, e, j, v, d, k, l int32
	var w, n, x, y, z, A, o, B, p, C int32
	f = 0
	if l1 == f {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		if q <= 0 {
		} else {
			c = l1 + 52
			g = f
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				h = c - 28
				r = *(*int32)(unsafe.Add(a, uint32(h)))
				if 0 <= r {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
					*(*int32)(unsafe.Add(a, uint32(l0)+44)) = i + 1
					*(*int32)(unsafe.Add(a, uint32(h))) = i
					s = int32(*(*uint8)(unsafe.Add(a, uint32(c-31))))
					if s&4 == 0 {
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(c)))
						u = *(*int32)(unsafe.Add(a, uint32(t)))
						e = *(*int32)(unsafe.Add(a, uint32(u)+24))
						j = 0
						if e == j {
						} else {
							v = *(*int32)(unsafe.Add(a, uint32(e)))
							if v <= 0 {
							} else {
								d = e + 52
								k = j
								for {
									b--
									if b < 0 {
										b = base.StepsOut(m, b)
									}
									l = d - 28
									w = *(*int32)(unsafe.Add(a, uint32(l)))
									if 0 <= w {
									} else {
										n = *(*int32)(unsafe.Add(a, uint32(l0)+44))
										*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n + 1
										*(*int32)(unsafe.Add(a, uint32(l))) = n
										x = int32(*(*uint8)(unsafe.Add(a, uint32(d-31))))
										if x&4 == 0 {
										} else {
											y = *(*int32)(unsafe.Add(a, uint32(d)))
											z = *(*int32)(unsafe.Add(a, uint32(y)))
											A = *(*int32)(unsafe.Add(a, uint32(z)+24))
											m.StepsLeft = b - 1
											Fn3036(m, l0, A)
											a = m.M
											b = m.StepsLeft
										}
									}
									o = k + 1
									B = *(*int32)(unsafe.Add(a, uint32(e)))
									if o < B {
										d = d + 48
										k = o
										continue
									}
									break
									break
								}
							}
						}
					}
				}
				p = g + 1
				C = *(*int32)(unsafe.Add(a, uint32(l1)))
				if p < C {
					c = c + 48
					g = p
					continue
				}
				break
				break
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn3037(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3040(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, e, f, g int32
	if l1 == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
		if b == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			c = h + 1
			*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
			return c
		}
		d = b - 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+19)) = uint8(d)
		i = *(*int32)(unsafe.Add(a, uint32(l0+d&255<<2)+132))
		return i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if l1 <= e {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e - l1
		f = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f + l1
		return f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = g + l1
	return g + 1
}
func Fn3072(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, d, g, h, e, f int32
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
a:
	a = l0
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(c, uint32(a)+4))
	if d&532480 == 0 {
		goto d
	}
	if d&524288 != 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if h != 114 {
		goto f
	}
	e = a + 12
g:
	f = *(*int32)(unsafe.Add(c, uint32(e)))
	if f != 0 {
		a = f
		goto c
	}
	goto b
d:
	m.StepsLeft = b
	return a
e:
	g = *(*int32)(unsafe.Add(c, uint32(a)+20))
	e = g + 8
	goto g
f:
	m.StepsLeft = b
	return a
}
func Fn3086(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, c, h, k, l, i, d, n, o, p, j int32
	e = 0
	f = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	g = *(*int32)(unsafe.Add(b, uint32(f)))
	if e < g {
		goto b
	}
a:
	m.StepsLeft = a
	return 0
b:
	c = e
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = c << 4
	k = *(*int32)(unsafe.Add(b, uint32(f+8+h)))
	m.StepsLeft = a - 1
	l = Fn3102(m, k)
	b = m.M
	a = m.StepsLeft
	i = l0
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(i)+44))
	if d == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(d)+20))
	o = *(*int32)(unsafe.Add(b, uint32(n+h)+8))
	m.StepsLeft = a - 1
	p = Fn3102(m, o)
	b = m.M
	a = m.StepsLeft
	if p == l {
		i = d
		goto d
	}
	m.StepsLeft = a
	return 1
e:
	j = c + 1
	if j != g {
		c = j
		goto c
	}
	goto a
	goto a
}
func Fn3087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, h, c, i, j, x, k, e, l, n, o, d, p, q, y, r int32
	var f, z, A, s, t, u, v, w int32
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	if g < h {
		goto e
	}
f:
	m.StepsLeft = a
	return 0
e:
	c = g
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l1 == c {
		goto a
	}
	i = l0 + 8 + c*48
	j = int32(*(*uint16)(unsafe.Add(b, uint32(i)+13)))
	if j&64 != 0 {
		goto c
	}
	if j&4 == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(i)+44))
	k = *(*int32)(unsafe.Add(b, uint32(x)))
	if k == 0 {
		goto a
	}
	e = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(e)+24))
	n = 0
	o = *(*int32)(unsafe.Add(b, uint32(l)))
	if n < o {
		goto i
	}
j:
	u = 0
k:
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, uint32(e)+44))
	if v != 0 {
		e = v
		goto h
	}
a:
	w = c + 1
	if w != h {
		c = w
		goto g
	}
	goto f
c:
	m.StepsLeft = a
	return 1
i:
	d = n
l:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if -1 == d {
		goto b
	}
	p = l + 8 + d*48
	q = int32(*(*uint16)(unsafe.Add(b, uint32(p)+13)))
	if q&64 != 0 {
		goto d
	}
	if q&4 == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(b, uint32(p)+44))
	r = *(*int32)(unsafe.Add(b, uint32(y)))
	if r == 0 {
		goto b
	}
	f = r
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	z = *(*int32)(unsafe.Add(b, uint32(f)+24))
	m.StepsLeft = a - 1
	A = Fn3087(m, z, -1)
	b = m.M
	a = m.StepsLeft
	if A != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, uint32(f)+44))
	if s != 0 {
		f = s
		goto m
	}
b:
	t = d + 1
	if t != o {
		d = t
		goto l
	}
	goto j
d:
	u = 1
	goto k
}
func Fn3118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, c, g, h int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if d != 168 {
		goto a
	}
	b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
	if b < 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(e+b<<2)))
	if f < 0 {
		goto a
	}
	c = 1
c:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
	h = c | g
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(h)
a:
	return 0
b:
	c = 2
	goto c
}
func Fn3190(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var f, b, g, j, k, h, d, i, e, l, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f&532480 == 0 {
		e = l0
		goto a
	}
	b = l0
	g = f
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g&524288 != 0 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 114 {
		e = b
		goto a
	}
	h = b + 12
d:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if i&532480 != 0 {
		b = d
		g = i
		goto b
	}
	e = d
a:
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+4)))
	m.StepsLeft = c
	return base.B2i32(n == 0)
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	h = j + 8
	goto d
}
func Fn3203(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, c, i, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if f == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+104))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		b = 20
		c = g + h*b - b
	} else {
		c = 20091016
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if i != 81 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+108))
		if d <= 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+104))
			k = 1
			*(*uint16)(unsafe.Add(a, uint32(j+d*20-18))) = uint16(k)
		}
	}
	return
}
func Fn3226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	return base.B2i32(l1 != a)
}
func Fn3235(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, b, e, h, i, j, d int32
	var f float64
	_ = j
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(c, uint32(b)+8)) = -4616189618054758400
	e = -1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if h != 154 {
		d = e
	} else {
		i = *(*int32)(unsafe.Add(c, uint32(l0)+8))
		m.StepsLeft = a - 1
		j = Fn2499(m, i, b+8)
		c = m.M
		a = m.StepsLeft
		f = *(*float64)(unsafe.Add(c, uint32(b)+8))
		if base.F64_gt(f, float64(1)) != 0 {
			d = e
		} else {
			d = base.I32_trunc_sat_f64_s(base.F64_mul(f, float64(1.34217728e+08)))
		}
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return d
}
func Fn3241(m *base.Module, l0 int32, l1 int32) {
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
func Fn3252(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn3275(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, i, e, f, g, j, k, l, n, h, o, p, c int32
	b = 0
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if d == b {
		c = b
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		e = i - 169
		if int32(1)<<(uint(e)%32)&1027 != 0 {
			f = base.B2i32(uint32(e) <= 10)
		} else {
			f = 0
		}
		if f != 0 {
			c = b
		} else {
			g = int32(*(*int16)(unsafe.Add(a, uint32(l1)+34)))
			j = *(*int32)(unsafe.Add(a, uint32(d)+28))
			if j <= g {
				c = b
			} else {
				k = 170
				*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(k)
				l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
				*(*int32)(unsafe.Add(a, uint32(l1)+4)) = l & -532993
				n = *(*int32)(unsafe.Add(a, uint32(d)+24))
				h = n + g*20
				o = *(*int32)(unsafe.Add(a, uint32(h)+8))
				*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
				p = *(*int32)(unsafe.Add(a, uint32(h)+12))
				*(*uint16)(unsafe.Add(a, uint32(l1)+32)) = uint16(p)
				c = 1
			}
		}
	}
	return c
}
func Fn3313(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if d&2 == 0 {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
		if e&2 == 0 {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			g = int32(*(*int16)(unsafe.Add(a, uint32(f)+48)))
			h = *(*int32)(unsafe.Add(a, uint32(l1)+32))
			i = int32(*(*int16)(unsafe.Add(a, uint32(h)+48)))
			b = base.B2i32(i <= g)
		}
	}
	return b
}
func Fn3333(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, h, i, c, j, k, d, f, l, n, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+54)))
	if h == 0 {
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+46)))
	if i != 0 {
		goto a
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+24)))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+50)))
	if c != j {
		goto a
	}
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = k
	f = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l)+12)))
	if n&384 != 0 {
		goto a
	}
	g = f - 1
	if g != 0 {
		d = d + 4
		f = g
		goto c
	}
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return 0
b:
	m.StepsLeft = b
	return 1
}
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, k, l, f, n, g, h, o, p, e, i, q, j, r, c int32
	d = 0
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if k != 168 {
		c = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	n = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if l != n {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+52)))
	if h != 0 {
		goto c
	}
b:
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(r)
	c = 2
a:
	m.StepsLeft = b
	return c
c:
	o = *(*int32)(unsafe.Add(a, uint32(g)+4))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+32)))
	e = o
	i = h
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if p == q {
		c = d
		goto a
	}
	j = i - 1
	if j != 0 {
		e = e + 2
		i = j
		goto d
	}
	goto b
	goto b
}
func Fn3344(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	s := m.M
	var f, c, g, b, d, h, i int64
	var j, k, l, e, n, o, p, r, q int32
	if 11 <= l0 {
		f = base.I64_extend_i32_s(l0)
		j = 40
		if 256 <= uint32(l0) {
			k = j
			c = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = int64(uint64(c) >> 4)
				l = k + 40
				if 4095 < uint64(c) {
					k = l
					c = g
					continue
				}
				break
				break
			}
			e = l
			b = g
		} else {
			e = j
			b = f
		}
		if 16 <= uint64(b) {
			n = e
			d = b
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = int64(uint64(d) >> 1)
				o = n + 10
				if 31 < uint64(d) {
					n = o
					d = h
					continue
				}
				break
				break
			}
			p = o
			i = h
		} else {
			p = e
			i = b
		}
		r = int32(*(*uint16)(unsafe.Add(s, uint32(base.I32_wrap_i64(i)&7<<1)+uint32(_consts[125]))))
		q = p + r - 43
	} else {
		q = 0
	}
	m.StepsLeft = a
	return base.I32_extend16_s(q)
}
func Fn3361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, h, c, f, i, g, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e <= 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = d + 16
	f = e
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != i {
		goto c
	}
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(j)
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k | 536870912
a:
	m.StepsLeft = b
	return 0
c:
	g = f - 1
	if g != 0 {
		c = c + 48
		f = g
		goto b
	}
	goto a
	goto a
}
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c != 168 {
	} else {
		b = int32(*(*int16)(unsafe.Add(a, uint32(l1)+32)))
		if b < 0 {
		} else {
			d = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+20)))
			e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
			f = *(*int32)(unsafe.Add(a, uint32(e)+4))
			g = int32(*(*uint16)(unsafe.Add(a, uint32(f+b*12)+10)))
			h = d | g
			*(*uint16)(unsafe.Add(a, uint32(l0)+20)) = uint16(h)
		}
	}
	return 0
}
func Fn3383(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3468(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var e, b, c, f int32
	var g int64
	e = m.G0
	b = e - 16
	m.G0 = b
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		*(*int32)(unsafe.Add(d, uint32(b)+12)) = 0
		m.StepsLeft = a - 1
		g = Fn2378(m, c+l0, b+12)
		d = m.M
		a = m.StepsLeft
		f = *(*int32)(unsafe.Add(d, uint32(b)+12))
		if 4294967293 < uint32(f-186) {
			c = base.I32_wrap_i64(g) + c
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	m.StepsLeft = a
	return c
}
func Fn3491(m *base.Module, l0 int32) {
	return
}
func Fn3511(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, h, i, a, f, g int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if int32(1)<<(uint(d)%32)&5546 != 0 {
		goto b
	}
	if d != 2 {
		goto c
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if c&3 == 0 {
		goto d
	}
e:
	a = 28
a:
	f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	if a < f {
		goto f
	}
	g = 0
g:
	*(*uint8)(unsafe.Add(b, uint32(l0)+43)) = uint8(g)
	return
b:
	a = 31
	goto a
c:
	a = 30
	goto a
d:
	e = 29
	h = base.I32_rem_s(c, int32(100))
	if h != 0 {
		a = e
		goto a
	}
	i = base.I32_rem_s(c, int32(400))
	if i == 0 {
		a = e
		goto a
	}
	goto e
f:
	g = f - a
	goto g
}
func Fn3541(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12593(m, l0-8)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3543(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	return a
}
func Fn3544(m *base.Module, l0 int32) int32 {
	return (l0 + 7) & -8
}
func Fn3545(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3546(m *base.Module, l0 int32) {
	return
}
func Fn3547(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = 0
	base.MemoryFill(m, int32(20090880), b, int32(100))
	*(*int32)(unsafe.Add(a, _consts[126])) = 1
	*(*int32)(unsafe.Add(a, _consts[127])) = 10
	c = *(*int32)(unsafe.Add(a, _consts[128]))
	*(*int32)(unsafe.Add(a, _consts[129])) = base.B2i32(c == b)
	e = *(*int32)(unsafe.Add(a, _consts[130]))
	if c != 0 {
		d = b
	} else {
		d = e
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = d
	return 0
}
func Fn3548(m *base.Module, l0 int32) {
	base.MemoryFill(m, int32(20090880), int32(0), int32(100))
	return
}
func Fn3554(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	return a
}
func Fn3573(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var c, p, q, r, s, l, h, d, i, j, k, e, n, f, g, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	if p&4031 != 2561 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+19)))
	if q != 112 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if d == 0 {
		f = h
		g = d
		goto b
	}
	if h != d {
		f = h
		g = d
		goto b
	}
	i = l + 1
	j = 16820414
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		f = k
		g = e
		goto b
	}
	n = 1
	if k == e {
		i = i + n
		j = j + n
		goto c
	}
	f = k
	g = e
b:
	if g-f != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s
a:
	m.StepsLeft = b
	return
}
func Fn3607(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+60))
	return a & 1
}
func Fn3642(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3669(m *base.Module, l0 int32, l1 int64) int32 {
	b := m.StepsLeft
	a := m.M
	var c, k, u int64
	var v, H, I, J, f, g, l, h, K, n, o, L, N, w, x, e int32
	var p, i, y, O, z, A, P, Q, R, B, j, C, D, q, r, E int32
	var S, s, F, t, d, T, U, V, W, X, Y, Z, aa, G int32
	c = l1
	if uint64(c) <= 127 {
		goto a
	}
	if uint64(c) <= 16383 {
		goto b
	}
	if uint64(c) <= 72057594037927935 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
	t = base.I32_wrap_i64(c)
	d = 128
	T = int32(uint32(t)>>8) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+7)) = uint8(T)
	U = int32(uint32(t)>>15) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+6)) = uint8(U)
	V = int32(uint32(t)>>22) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(V)
	W = base.I32_wrap_i64(int64(uint64(c)>>29)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(W)
	X = base.I32_wrap_i64(int64(uint64(c)>>36)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(X)
	Y = base.I32_wrap_i64(int64(uint64(c)>>43)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(Y)
	Z = base.I32_wrap_i64(int64(uint64(c)>>50)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Z)
	aa = base.I32_wrap_i64(int64(uint64(c)>>57)) | d
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aa)
	G = 9
d:
	m.StepsLeft = b
	return G
a:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
	m.StepsLeft = b
	return 1
b:
	v = base.I32_wrap_i64(c)
	H = v & 127
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(H)
	I = int32(uint32(v)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
	m.StepsLeft = b
	return 2
c:
	J = m.G0
	f = J - 16
	k = c
	g = 1
	l = f + 3
	h = 0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = base.I32_wrap_i64(k) | 128
	*(*uint8)(unsafe.Add(a, uint32(h+(f+6)))) = uint8(K)
	n = 1
	o = h + n
	u = int64(uint64(k) >> 7)
	if u != 0 {
		k = u
		g = g + n
		l = l + n
		h = o
		goto e
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	N = L & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(N)
	w = g & 3
	x = 0
	if 4 <= uint32(g) {
		goto f
	}
	C = h
	D = x
g:
	q = l0 + D
	r = f + 6 + C
	E = w
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(S)
	s = 1
	F = E - s
	if F != 0 {
		q = q + s
		r = r - s
		E = F
		goto h
	}
i:
	G = o
	goto d
f:
	e = l
	p = x
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = l0 + p
	y = 3
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e+y))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(O)
	z = 1
	A = 2
	P = int32(*(*uint8)(unsafe.Add(a, uint32(e+A))))
	*(*uint8)(unsafe.Add(a, uint32(i+z))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e+z))))
	*(*uint8)(unsafe.Add(a, uint32(i+A))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(i+y))) = uint8(R)
	B = 4
	j = p + B
	if g&-4 != j {
		e = e - B
		p = j
		goto j
	}
	if w == 0 {
		goto i
	}
	C = j ^ -1 + o
	D = j
	goto g
}
func Fn3714(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, l, d, g, c, h, n, e, i, o, j, p, k, q int32
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+4)) = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if f < l {
		d = l0 + 40
		g = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			c = *(*int32)(unsafe.Add(b, uint32(d)))
			h = 0
			*(*int64)(unsafe.Add(b, uint32(c)+4)) = 1
			n = *(*int32)(unsafe.Add(b, uint32(c)+36))
			if h < n {
				e = c + 40
				i = h
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					o = *(*int32)(unsafe.Add(b, uint32(e)))
					m.StepsLeft = a - 1
					Fn3714(m, o)
					b = m.M
					a = m.StepsLeft
					j = i + 1
					p = *(*int32)(unsafe.Add(b, uint32(c)+36))
					if j < p {
						e = e + 4
						i = j
						continue
					}
					break
					break
				}
			} else {
			}
			k = g + 1
			q = *(*int32)(unsafe.Add(b, uint32(l0)+36))
			if k < q {
				d = d + 4
				g = k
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
func Fn3715(m *base.Module, l0 int32, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var s, t int64
	var u, v, d, i, c, w, x, e, j, y, k, z, l, A, n, B int32
	var C, f, o, D, p, E, g, F, h, q, G, r, H int32
	s = *(*int64)(unsafe.Add(b, uint32(l0)+24))
	if s != l1 {
		goto c
	}
	u = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch u - 4 {
	case 0, 5:
		goto d
	default:
	}
	v = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if v <= 0 {
		goto c
	}
	d = l0 + 40
	i = 0
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = *(*int32)(unsafe.Add(b, uint32(d)))
	t = *(*int64)(unsafe.Add(b, uint32(c)+24))
	if t != l1 {
		goto b
	}
	w = *(*int32)(unsafe.Add(b, uint32(c)))
	switch w - 4 {
	case 0, 5:
		goto f
	default:
	}
	x = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if x <= 0 {
		goto b
	}
	e = c + 40
	j = 0
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(e)))
	m.StepsLeft = a - 1
	Fn3715(m, y, l1)
	b = m.M
	a = m.StepsLeft
	k = j + 1
	z = *(*int32)(unsafe.Add(b, uint32(c)+36))
	if k < z {
		e = e + 4
		j = k
		goto g
	}
b:
	l = i + 1
	A = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if l < A {
		d = d + 4
		i = l
		goto e
	}
c:
	m.StepsLeft = a
	return
d:
	n = 0
	B = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch B - 4 {
	case 0, 5:
		goto h
	default:
	}
	C = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if C <= 0 {
		goto a
	}
	f = l0 + 40
	o = n
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	D = *(*int32)(unsafe.Add(b, uint32(f)))
	m.StepsLeft = a - 1
	Fn3716(m, D)
	b = m.M
	a = m.StepsLeft
	p = o + 1
	E = *(*int32)(unsafe.Add(b, uint32(l0)+36))
	if p < E {
		f = f + 4
		o = p
		goto i
	}
a:
	m.StepsLeft = a
	return
f:
	m.StepsLeft = a - 1
	Fn3716(m, c)
	b = m.M
	a = m.StepsLeft
	goto b
h:
	g = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	F = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if F <= 0 {
		goto a
	}
	h = g + 12
	q = n
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(G)+8)) = 0
	r = q + 1
	H = *(*int32)(unsafe.Add(b, uint32(g)+8))
	if r < H {
		h = h + 4
		q = r
		goto j
	}
	goto a
	goto a
}
func Fn3718(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn3746(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+88))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	return
}
func Fn3748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	return
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3767(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	return c
}
func Fn3768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(c)+16))
	return d
}
func Fn3772(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+52))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+16))
	return c
}
func Fn3773(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3777(m *base.Module, l0 int32) int64 {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b int32
	if l1&1 == 0 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = b + 1
	} else {
	}
	return 0
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, f, i, b, j, g, h, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if f == e {
		d = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	b = f
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != j {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l1 == 0 {
		d = h
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	d = h
a:
	m.StepsLeft = c
	return d
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g != 0 {
		b = g
		goto b
	}
	d = e
	goto a
}
func Fn3790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, g, h, e, i, f, j, k, b int32
	c = 25
	if l1 < 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		g = *(*int32)(unsafe.Add(a, uint32(d)+16))
		if g <= l1 {
			b = c
		} else {
			if l2 < 0 {
				b = c
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(d)+20))
				e = *(*int32)(unsafe.Add(a, uint32(h+l1<<2)))
				i = *(*int32)(unsafe.Add(a, uint32(e)+16))
				if i <= l2 {
					b = c
				} else {
					f = e + l2*24
					j = *(*int32)(unsafe.Add(a, uint32(f)+24))
					*(*int32)(unsafe.Add(a, uint32(l3))) = j
					k = *(*int32)(unsafe.Add(a, uint32(f)+32))
					*(*int32)(unsafe.Add(a, uint32(l4))) = k
					b = 0
				}
			}
		}
	}
	return b
}
func Fn3796(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, d, f, c, l, n, e, g, o, h, p, q, r, i, s int32
	var t, u int32
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch j - 4 {
	case 0, 5:
		t = *(*int32)(unsafe.Add(b, uint32(l0)+32))
		u = *(*int32)(unsafe.Add(b, uint32(t)+12))
		*(*int32)(unsafe.Add(b, uint32(u)+8)) = 0
		m.StepsLeft = a
		return
	default:
		k = *(*int32)(unsafe.Add(b, uint32(l0)+36))
		if 0 < k {
			d = l0 + 40
			f = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = *(*int32)(unsafe.Add(b, uint32(d)))
				l = *(*int32)(unsafe.Add(b, uint32(c)))
				switch l - 4 {
				case 0, 5:
					q = *(*int32)(unsafe.Add(b, uint32(c)+32))
					r = *(*int32)(unsafe.Add(b, uint32(q)+12))
					*(*int32)(unsafe.Add(b, uint32(r)+8)) = 0
				default:
					n = *(*int32)(unsafe.Add(b, uint32(c)+36))
					if 0 < n {
						e = c + 40
						g = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							o = *(*int32)(unsafe.Add(b, uint32(e)))
							m.StepsLeft = a - 1
							Fn3796(m, o)
							b = m.M
							a = m.StepsLeft
							h = g + 1
							p = *(*int32)(unsafe.Add(b, uint32(c)+36))
							if h < p {
								e = e + 4
								g = h
								continue
							}
							break
							break
						}
					} else {
					}
				}
				i = f + 1
				s = *(*int32)(unsafe.Add(b, uint32(l0)+36))
				if i < s {
					d = d + 4
					f = i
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
}
func Fn3810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = b + 1
	return 0
}
func Fn3841(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return a
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	return 0
}
func Fn3848(m *base.Module, l0 int32) int32 {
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
	d = Fn12595(m, c, h)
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
	o = Fn3850(m, l, n, i, j)
	a = m.M
	b = m.StepsLeft
	k = o
e:
	m.StepsLeft = b
	return k
c:
	*(*int32)(unsafe.Add(a, _consts[119])) = 48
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
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, c int32
	if l2 < 3 {
		c = -1
	} else {
		b = 0
		*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(b)
		d = 12330
		*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(d)
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if e != 42 {
			c = b
		} else {
			f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
			if f != 48 {
				c = b
			} else {
				g = 49
				*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(g)
				c = b
			}
		}
	}
	return c
}
func Fn3856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b, e, c, f, g, h, i, j, d int32
	if l3 < 2 {
		goto a
	}
	if l5 < 3 {
		goto a
	}
	if l1 != 25 {
		goto d
	}
	b = 0
e:
	if b != 0 {
		goto b
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	c = 63
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e&c)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+2)) = uint8(h)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g&c)+uint32(_consts[133]))))
	*(*uint8)(unsafe.Add(a, uint32(l4)+1)) = uint8(i)
	return l4
c:
	if l5 < 3 {
		goto f
	}
	d = 28
g:
	*(*int32)(unsafe.Add(a, _consts[119])) = d
	return 0
b:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(j)
	goto c
a:
	if l5 <= 0 {
		goto c
	}
	goto b
d:
	b = l1
	goto e
f:
	d = 68
	goto g
}
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, d, g, h, i int32
	c = *(*int32)(unsafe.Add(b, uint32(l2)))
	if c != 0 {
		goto b
	}
a:
	f = 61
	m.StepsLeft = a - 1
	d = Fn12595(m, c, f)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = 61
	*(*int32)(unsafe.Add(b, uint32(l2))) = d
	g = d
	h = f
d:
	m.StepsLeft = a - 1
	i = Fn3850(m, l0, l1, g, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
c:
	*(*int32)(unsafe.Add(b, _consts[119])) = 48
	m.StepsLeft = a
	return 0
b:
	e = *(*int32)(unsafe.Add(b, uint32(l3)))
	if 60 < e {
		g = c
		h = e
		goto d
	}
	goto a
	goto a
}
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, f, g, h, i, d int32
	m.StepsLeft = a - 1
	c = Fn3850(m, l0, l1, l2, 61)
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
func Fn3869(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&8192 != 0 {
		return int32(uint32(a)>>15) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	return c
}
func Fn3874(m *base.Module, l0 int32) int32 {
	return 128
}
func Fn3875(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, a int32
	b = 0
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if c&16777216 != 0 {
		a = b
	} else {
		if l0 == 0 {
			a = b
		} else {
			if c&6144|l0&3 != 0 {
				a = b
			} else {
				e = *(*int32)(unsafe.Add(d, uint32(l0+16)))
				a = base.B2i32(e < 128)
			}
		}
	}
	return a
}
func Fn3876(m *base.Module, l0 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = 0
	c = *(*int32)(unsafe.Add(e, uint32(l0)))
	if c&8192 == b {
		a = b
	} else {
		d = 1
		if l0 == 0 {
			a = d
		} else {
			if l0&3 != 0 {
				a = d
			} else {
				a = int32(uint32(c&2048) >> 11)
			}
		}
	}
	return a
}
func Fn3877(m *base.Module, l0 int32) int32 {
	k := m.M
	var b, d, e, f, c, g, h, i, j, a int32
	b = *(*int32)(unsafe.Add(k, uint32(l0)))
	if b&8192 != 0 {
		d = 12
		e = int32(uint32(b)>>13) & 508
		if uint32(e) <= uint32(d) {
			f = d
		} else {
			f = e
		}
		return f + 12
	}
	c = 24
	if b&16777216 != 0 {
		a = c
	} else {
		if l0 == 0 {
			a = c
		} else {
			if b&6144|l0&3 != 0 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(k, uint32(l0+16)))
				if 127 < g {
					a = c
				} else {
					h = 24
					i = g<<2 + 12
					if uint32(i) <= uint32(h) {
						j = h
					} else {
						j = i
					}
					a = j
				}
			}
		}
	}
	return a
}
func Fn3881(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&8192 != 0 {
		return int32(uint32(a)>>15) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return c
}
func Fn3882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, g, c, e, h, i, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if b&131072 != 0 {
		goto b
	}
	d = 1610612736
c:
	c = d
d:
	e = 66584576
	if c&e != e {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h+16))))
	f = i - 12
f:
	return int32(uint32(f) >> 2)
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = g
	goto d
b:
	d = 1879048193
	goto c
e:
	f = int32(uint32(c)>>17) & 508
	goto f
}
func Fn3885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, i, j, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e&12288 != 4096 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f&12288 != 4096 {
		goto a
	}
	b = 16
	g = *(*int32)(unsafe.Add(a, uint32(l0+b)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	if g != h {
		goto a
	}
	c = 12
	i = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	if i == j {
		d = 6
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn3896(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, e, d, f int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c&12288 == 0 {
		e = *(*int32)(unsafe.Add(b, uint32(l0+20)))
		if c&16777216 != 0 {
			d = 12
		} else {
			d = 16
		}
		f = *(*int32)(unsafe.Add(b, uint32(l0+d)))
		m.StepsLeft = a - 1
		Fn5720(m, e, f<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn3897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l2
	return l0
}
func Fn3898(m *base.Module, l0 int32) int32 {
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
func Fn3917(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, i, j, f, a, d, g, h, k, b int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e&8192 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(c, uint32(l0+12)))
	f = i
	a = j
c:
	d = 2
	if a == 0 {
		b = d
		goto a
	}
	if l1 < 0 {
		goto d
	}
	if a <= l1 {
		b = d
		goto a
	}
	h = l1
e:
	k = *(*int32)(unsafe.Add(c, uint32(f+h<<2)))
	b = k
a:
	return b
b:
	f = l0 + 12
	a = int32(uint32(e)>>15) & 127
	goto c
d:
	g = a + l1
	if 0 <= g {
		h = g
		goto e
	}
	b = d
	goto a
}
func Fn3928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, e, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l1)))
	if a&8192 != 0 {
		b = int32(uint32(a)>>15) & 127
	} else {
		e = *(*int32)(unsafe.Add(d, uint32(l1+12)))
		b = e
	}
	if b <= l2>>1 {
		c = 6
	} else {
		c = 0
	}
	return c
}
func Fn3929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l2 | 1 + 2
}
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&8192 == 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		if c != 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l1+20)))
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			return f
		}
		return 2
	}
	if b&4161536 == 0 {
		return 2
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	return d
}
func Fn3932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, g, e, f, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b&8192 == 0 {
		goto a
	}
	d = int32(uint32(b)>>15) & 127
	if d == 0 {
		goto b
	}
	e = d
	f = l1 + 12
c:
	h = *(*int32)(unsafe.Add(a, uint32(f+e<<2-4)))
	return h
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	e = c
	f = g
	goto c
a:
	c = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if c != 0 {
		goto d
	}
	return 2
b:
	return 2
}
func Fn3979(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn3996(m *base.Module, l0 int32) int32 {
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
func Fn4051(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4076(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16781370, 19355776)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn4094(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 4
}
func Fn4095(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, e, l, c, g, r, h, n, i, o, s, f, t, j, u, v int32
	var k, w, x, y, z, A, B, d, p, C int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	e = l0 + 4
	l = 0
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = 0
	r = m.G0
	h = r - 16
	m.G0 = h
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if n == g {
		goto h
	}
	f = n
i:
	if f != 0 {
		goto j
	}
b:
	j = f
c:
	m.StepsLeft = b - 1
	u = Fn5502(m, j)
	a = m.M
	b = m.StepsLeft
	k = u
k:
	if c == 0 {
		d = c
		goto a
	}
	if c&3 != 0 {
		d = c
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if w == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	y = *(*int32)(unsafe.Add(a, uint32(x+36)))
	if y == k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if z&128 == 0 {
		d = c
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&31 != 30 {
		d = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = B
a:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	p = l + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(p) < uint32(C) {
		e = e + 4
		l = p
		goto g
	}
	goto f
l:
	v = *(*int32)(unsafe.Add(a, uint32(f+328)))
	k = v
	goto k
h:
	m.StepsLeft = b - 1
	i = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	if i == 0 {
		j = g
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if o == 0 {
		j = g
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(o+12)))
	f = s
	goto i
j:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	if t == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn4111(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var e, i, j, b, f, d, g, k, h int32
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e&16384 == 0 {
		goto a
	}
	b = int32(uint32(e)>>15) & 511
	f = l0 + 12
b:
	if b != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return 1
a:
	i = *(*int32)(unsafe.Add(c, uint32(l0+12)))
	j = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = i
	f = j
	goto b
c:
	d = b<<2 + f - 4
	g = b
e:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = *(*int32)(unsafe.Add(c, uint32(d)))
	if k != 0 {
		goto f
	}
	h = g - 1
	if h != 0 {
		d = d - 4
		g = h
		goto e
	}
	goto d
f:
	m.StepsLeft = a
	return 0
}
func Fn4202(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, i, j, e, f, g, c, k int32
	var h int64
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d&16384 == 0 {
		i = *(*int32)(unsafe.Add(b, uint32(l0+16)))
		j = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		e = i
		f = j
	} else {
		e = l0 + 12
		f = int32(uint32(d)>>15) & 511
	}
	m.StepsLeft = a - 1
	h = Fn8425(m, 20117016, e, f<<2)
	b = m.M
	a = m.StepsLeft
	g = base.I32_wrap_i64(int64(uint64(h)>>32) ^ h)
	c = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a
	return (int32(uint32(g)>>(uint(c)%32))&1073741824|(int32(uint32(k)>>13)&c^g&1073741823))<<(uint(c)%32) | c
}
func Fn4204(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn4210(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, e, f, d, g int32
	b = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c&16384 == b {
		goto a
	}
	if c&16744448 == 0 {
		goto b
	}
	d = l0 + 12
c:
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	return (b - g&1) & 6
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = f
	goto c
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		goto d
	}
	return 0
b:
	return 0
}
func Fn4211(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, c, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&16384 == 0 {
		goto b
	}
	if b&16744448 == 0 {
		goto a
	}
	c = l0 + 12
c:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if g&1 != 0 {
		d = 0
		goto d
	}
a:
	d = 6
d:
	return d
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = f
	goto c
}
func Fn4218(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 6
	return
}
func Fn4220(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, _consts[135])) = b
	return
}
func Fn4221(m *base.Module) {
	b := m.M
	var a int32
	a = 1
	*(*uint8)(unsafe.Add(b, _consts[136])) = uint8(a)
	return
}
func Fn4223(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[137]))
	return a
}
func Fn4227(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bw, B, bx, C, aM, D, aN, by, p, bz, E, bA, bB, F, c, bC int32
	var bD, bE, bF, bG, aO, G, bH, H, bI, I, aP, J, aQ, bJ, q, bK int32
	var K, bL, bM, L, d, bN, bO, bP, bQ, bR, aR, aS, N, bS, O, aT int32
	var P, aU, bT, r, bU, Q, bV, bW, R, e, bX, bY, bZ, b0, b1, aV int32
	var aW, S, b2, T, aX, U, aY, b3, s, b4, V, b5, b6, W, f, b7 int32
	var b8, b9, ca, cb, aZ, a0, a1, X, cc, Y, a2, Z, a3, cd, t, ce int32
	var aa, cf, cg, ab, g, ch, ci, cj, ck, cl, a4, ac, cm, ad, cn, ae int32
	var a5, af, a6, co, u, cp, ag, cq, cr, ah, h, cs, ct, cu, cv, cw int32
	var a7, a8, ai, cx, aj, a9, ak, ba, cy, v, cz, al, cA, cB, am, i int32
	var cC, cD, cE, cF, cG, bb, bc, an, cH, ao, bd, ap, be, cI, w, cJ int32
	var aq, cK, cL, ar, j, cM, cN, cO, cP, cQ, bf, bg, as, cR, at, bh int32
	var au, bi, cS, x, cT, av, cU, cV, aw, k, cW, cX, cY, cZ, c0, bj int32
	var bk, ax, c1, ay, bl, az, bm, c2, y, c3, aA, c4, c5, aB, l, c6 int32
	var c7, c8, c9, da, bn, bo, aC, db, aD, bp, aE, bq, dc, z, dd, aF int32
	var de, df, aG, n, dg, dh, di, dj, dk, br, bs, aH, dl, aI, bt, aJ int32
	var bu, dm, A, dn, aK, do, dp, aL, o, dq, dr, ds, dt, du, bv int32
	if l0 != 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
L:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bw != 0 {
		goto N
	}
O:
	G = l0 + 8
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	if bH != 0 {
		goto P
	}
Q:
	aS = l0 + 12
	N = 0
	bS = m.G0
	O = bS - 16
	m.G0 = O
	aT = *(*int32)(unsafe.Add(a, _consts[8]))
	if aT == N {
		goto R
	}
	r = aT
S:
	if r != 0 {
		goto T
	}
U:
	Q = r
m:
	m.StepsLeft = b - 1
	bV = Fn5502(m, Q)
	a = m.M
	b = m.StepsLeft
	R = bV
V:
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	bX = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bX == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+36)))
	if bZ == R {
		goto n
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if b0&128 == 0 {
		goto a
	}
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b1&31 != 30 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aV == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = aV
a:
	m.G0 = O + 16
	aW = l0 + 24
	S = 0
	b2 = m.G0
	T = b2 - 16
	m.G0 = T
	aX = *(*int32)(unsafe.Add(a, _consts[8]))
	if aX == S {
		goto W
	}
	s = aX
X:
	if s != 0 {
		goto Y
	}
Z:
	V = s
o:
	m.StepsLeft = b - 1
	b5 = Fn5502(m, V)
	a = m.M
	b = m.StepsLeft
	W = b5
aa:
	f = *(*int32)(unsafe.Add(a, uint32(aW)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if b7 == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+36)))
	if b9 == W {
		goto p
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	if ca&128 == 0 {
		goto b
	}
p:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if cb&31 != 30 {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if aZ == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = aZ
b:
	m.G0 = T + 16
	a0 = 16
	a1 = l0 + a0
	X = 0
	cc = m.G0
	Y = cc - a0
	m.G0 = Y
	a2 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a2 == X {
		goto ab
	}
	t = a2
ac:
	if t != 0 {
		goto ad
	}
ae:
	aa = t
q:
	m.StepsLeft = b - 1
	cf = Fn5502(m, aa)
	a = m.M
	b = m.StepsLeft
	ab = cf
af:
	g = *(*int32)(unsafe.Add(a, uint32(a1)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if ch == 0 {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+36)))
	if cj == ab {
		goto r
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ab+16))))
	if ck&128 == 0 {
		goto c
	}
r:
	cl = *(*int32)(unsafe.Add(a, uint32(g)))
	if cl&31 != 30 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a4 == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = a4
c:
	m.G0 = Y + 16
	ac = l0 + 20
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cm != 0 {
		goto ag
	}
ah:
	a8 = l0 + 32
	ai = 0
	cx = m.G0
	aj = cx - 16
	m.G0 = aj
	a9 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a9 == ai {
		goto ai
	}
	v = a9
aj:
	if v != 0 {
		goto ak
	}
al:
	al = v
s:
	m.StepsLeft = b - 1
	cA = Fn5502(m, al)
	a = m.M
	b = m.StepsLeft
	am = cA
am:
	i = *(*int32)(unsafe.Add(a, uint32(a8)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	cC = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if cC == 0 {
		goto t
	}
	cD = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+36)))
	if cE == am {
		goto t
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cF&128 == 0 {
		goto d
	}
t:
	cG = *(*int32)(unsafe.Add(a, uint32(i)))
	if cG&31 != 30 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bb == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bb
d:
	m.G0 = aj + 16
	bc = l0 + 36
	an = 0
	cH = m.G0
	ao = cH - 16
	m.G0 = ao
	bd = *(*int32)(unsafe.Add(a, _consts[8]))
	if bd == an {
		goto an
	}
	w = bd
ao:
	if w != 0 {
		goto ap
	}
aq:
	aq = w
u:
	m.StepsLeft = b - 1
	cK = Fn5502(m, aq)
	a = m.M
	b = m.StepsLeft
	ar = cK
ar:
	j = *(*int32)(unsafe.Add(a, uint32(bc)))
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	cM = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if cM == 0 {
		goto v
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN+36)))
	if cO == ar {
		goto v
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(ar+16))))
	if cP&128 == 0 {
		goto e
	}
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if cQ&31 != 30 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bf == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bf
e:
	m.G0 = ao + 16
	bg = l0 + 40
	as = 0
	cR = m.G0
	at = cR - 16
	m.G0 = at
	bh = *(*int32)(unsafe.Add(a, _consts[8]))
	if bh == as {
		goto as
	}
	x = bh
at:
	if x != 0 {
		goto au
	}
av:
	av = x
w:
	m.StepsLeft = b - 1
	cU = Fn5502(m, av)
	a = m.M
	b = m.StepsLeft
	aw = cU
aw:
	k = *(*int32)(unsafe.Add(a, uint32(bg)))
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if cW == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+36)))
	if cY == aw {
		goto x
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if cZ&128 == 0 {
		goto f
	}
x:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if c0&31 != 30 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bj == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bj
f:
	m.G0 = at + 16
	bk = l0 + 44
	ax = 0
	c1 = m.G0
	ay = c1 - 16
	m.G0 = ay
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	if bl == ax {
		goto ax
	}
	y = bl
ay:
	if y != 0 {
		goto az
	}
aA:
	aA = y
y:
	m.StepsLeft = b - 1
	c4 = Fn5502(m, aA)
	a = m.M
	b = m.StepsLeft
	aB = c4
aB:
	l = *(*int32)(unsafe.Add(a, uint32(bk)))
	if l == 0 {
		goto g
	}
	if l&3 != 0 {
		goto g
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if c6 == 0 {
		goto z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7+36)))
	if c8 == aB {
		goto z
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(aB+16))))
	if c9&128 == 0 {
		goto g
	}
z:
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	if da&31 != 30 {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bn == l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bn
g:
	m.G0 = ay + 16
	bo = l0 + 60
	aC = 0
	db = m.G0
	aD = db - 16
	m.G0 = aD
	bp = *(*int32)(unsafe.Add(a, _consts[8]))
	if bp == aC {
		goto aC
	}
	z = bp
aD:
	if z != 0 {
		goto aE
	}
aF:
	aF = z
A:
	m.StepsLeft = b - 1
	de = Fn5502(m, aF)
	a = m.M
	b = m.StepsLeft
	aG = de
aG:
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	if n == 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	dg = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if dg == 0 {
		goto B
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n&-65536)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+36)))
	if di == aG {
		goto B
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(aG+16))))
	if dj&128 == 0 {
		goto h
	}
B:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if dk&31 != 30 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if br == n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = br
h:
	m.G0 = aD + 16
	bs = l0 - -64
	aH = 0
	dl = m.G0
	aI = dl - 16
	m.G0 = aI
	bt = *(*int32)(unsafe.Add(a, _consts[8]))
	if bt == aH {
		goto aH
	}
	A = bt
aI:
	if A != 0 {
		goto aJ
	}
C:
	aK = A
D:
	m.StepsLeft = b - 1
	do = Fn5502(m, aK)
	a = m.M
	b = m.StepsLeft
	aL = do
aK:
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	if o == 0 {
		goto i
	}
	if o&3 != 0 {
		goto i
	}
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if dq == 0 {
		goto E
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o&-65536)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+36)))
	if ds == aL {
		goto E
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aL+16))))
	if dt&128 == 0 {
		goto i
	}
E:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if du&31 != 30 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bv == o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = bv
i:
	m.G0 = aI + 16
	goto M
N:
	B = 0
	bx = m.G0
	C = bx - 16
	m.G0 = C
	aM = *(*int32)(unsafe.Add(a, _consts[8]))
	if aM == B {
		goto aL
	}
	p = aM
aM:
	if p != 0 {
		goto aN
	}
aO:
	E = p
F:
	m.StepsLeft = b - 1
	bA = Fn5502(m, E)
	a = m.M
	b = m.StepsLeft
	F = bA
aP:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bC == 0 {
		goto G
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+36)))
	if bE == F {
		goto G
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if bF&128 == 0 {
		goto j
	}
G:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 30 {
		goto j
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if aO == c {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aO
j:
	m.G0 = C + 16
	goto O
aQ:
	bB = *(*int32)(unsafe.Add(a, uint32(p+328)))
	F = bB
	goto aP
aL:
	m.StepsLeft = b - 1
	D = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	if D == 0 {
		E = B
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if aN == 0 {
		E = B
		goto F
	}
	by = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	p = by
	goto aM
aN:
	bz = *(*int32)(unsafe.Add(a, _consts[10]))
	if bz == 0 {
		goto aQ
	}
	goto aO
P:
	H = 0
	bI = m.G0
	I = bI - 16
	m.G0 = I
	aP = *(*int32)(unsafe.Add(a, _consts[8]))
	if aP == H {
		goto aR
	}
	q = aP
aS:
	if q != 0 {
		goto aT
	}
aU:
	K = q
H:
	m.StepsLeft = b - 1
	bL = Fn5502(m, K)
	a = m.M
	b = m.StepsLeft
	L = bL
aV:
	d = *(*int32)(unsafe.Add(a, uint32(G)))
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	bN = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bN == 0 {
		goto I
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+36)))
	if bP == L {
		goto I
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if bQ&128 == 0 {
		goto k
	}
I:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if bR&31 != 30 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aR == d {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR
k:
	m.G0 = I + 16
	goto Q
aW:
	bM = *(*int32)(unsafe.Add(a, uint32(q+328)))
	L = bM
	goto aV
aR:
	m.StepsLeft = b - 1
	J = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	if J == 0 {
		K = H
		goto H
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if aQ == 0 {
		K = H
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	q = bJ
	goto aS
aT:
	bK = *(*int32)(unsafe.Add(a, _consts[10]))
	if bK == 0 {
		goto aW
	}
	goto aU
aX:
	bW = *(*int32)(unsafe.Add(a, uint32(r+328)))
	R = bW
	goto V
R:
	m.StepsLeft = b - 1
	P = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	if P == 0 {
		Q = N
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(P+28)))
	if aU == 0 {
		Q = N
		goto m
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	r = bT
	goto S
T:
	bU = *(*int32)(unsafe.Add(a, _consts[10]))
	if bU == 0 {
		goto aX
	}
	goto U
aY:
	b6 = *(*int32)(unsafe.Add(a, uint32(s+328)))
	W = b6
	goto aa
W:
	m.StepsLeft = b - 1
	U = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	if U == 0 {
		V = S
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if aY == 0 {
		V = S
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	s = b3
	goto X
Y:
	b4 = *(*int32)(unsafe.Add(a, _consts[10]))
	if b4 == 0 {
		goto aY
	}
	goto Z
aZ:
	cg = *(*int32)(unsafe.Add(a, uint32(t+328)))
	ab = cg
	goto af
ab:
	m.StepsLeft = b - 1
	Z = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = Z
	if Z == 0 {
		aa = X
		goto q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	if a3 == 0 {
		aa = X
		goto q
	}
	cd = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	t = cd
	goto ac
ad:
	ce = *(*int32)(unsafe.Add(a, _consts[10]))
	if ce == 0 {
		goto aZ
	}
	goto ae
ag:
	ad = 0
	cn = m.G0
	ae = cn - 16
	m.G0 = ae
	a5 = *(*int32)(unsafe.Add(a, _consts[8]))
	if a5 == ad {
		goto a0
	}
	u = a5
a1:
	if u != 0 {
		goto a2
	}
a3:
	ag = u
J:
	m.StepsLeft = b - 1
	cq = Fn5502(m, ag)
	a = m.M
	b = m.StepsLeft
	ah = cq
a4:
	h = *(*int32)(unsafe.Add(a, uint32(ac)))
	if h == 0 {
		goto l
	}
	if h&3 != 0 {
		goto l
	}
	cs = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if cs == 0 {
		goto K
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+36)))
	if cu == ah {
		goto K
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+16))))
	if cv&128 == 0 {
		goto l
	}
K:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if cw&31 != 30 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a7 == h {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a7
l:
	m.G0 = ae + 16
	goto ah
a5:
	cr = *(*int32)(unsafe.Add(a, uint32(u+328)))
	ah = cr
	goto a4
a0:
	m.StepsLeft = b - 1
	af = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = af
	if af == 0 {
		ag = ad
		goto J
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(af+28)))
	if a6 == 0 {
		ag = ad
		goto J
	}
	co = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	u = co
	goto a1
a2:
	cp = *(*int32)(unsafe.Add(a, _consts[10]))
	if cp == 0 {
		goto a5
	}
	goto a3
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(v+328)))
	am = cB
	goto am
ai:
	m.StepsLeft = b - 1
	ak = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ak
	if ak == 0 {
		al = ai
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if ba == 0 {
		al = ai
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	v = cy
	goto aj
ak:
	cz = *(*int32)(unsafe.Add(a, _consts[10]))
	if cz == 0 {
		goto a6
	}
	goto al
a7:
	cL = *(*int32)(unsafe.Add(a, uint32(w+328)))
	ar = cL
	goto ar
an:
	m.StepsLeft = b - 1
	ap = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ap
	if ap == 0 {
		aq = an
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if be == 0 {
		aq = an
		goto u
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be+12)))
	w = cI
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, _consts[10]))
	if cJ == 0 {
		goto a7
	}
	goto aq
a8:
	cV = *(*int32)(unsafe.Add(a, uint32(x+328)))
	aw = cV
	goto aw
as:
	m.StepsLeft = b - 1
	au = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	if au == 0 {
		av = as
		goto w
	}
	bi = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if bi == 0 {
		av = as
		goto w
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	x = cS
	goto at
au:
	cT = *(*int32)(unsafe.Add(a, _consts[10]))
	if cT == 0 {
		goto a8
	}
	goto av
a9:
	c5 = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aB = c5
	goto aB
ax:
	m.StepsLeft = b - 1
	az = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = az
	if az == 0 {
		aA = ax
		goto y
	}
	bm = *(*int32)(unsafe.Add(a, uint32(az+28)))
	if bm == 0 {
		aA = ax
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	y = c2
	goto ay
az:
	c3 = *(*int32)(unsafe.Add(a, _consts[10]))
	if c3 == 0 {
		goto a9
	}
	goto aA
ba:
	df = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aG = df
	goto aG
aC:
	m.StepsLeft = b - 1
	aE = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	if aE == 0 {
		aF = aC
		goto A
	}
	bq = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	if bq == 0 {
		aF = aC
		goto A
	}
	dc = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	z = dc
	goto aD
aE:
	dd = *(*int32)(unsafe.Add(a, _consts[10]))
	if dd == 0 {
		goto ba
	}
	goto aF
bb:
	dp = *(*int32)(unsafe.Add(a, uint32(A+328)))
	aL = dp
	goto aK
aH:
	m.StepsLeft = b - 1
	aJ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = aJ
	if aJ == 0 {
		aK = aH
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aJ+28)))
	if bu == 0 {
		aK = aH
		goto D
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	A = dm
	goto aI
aJ:
	dn = *(*int32)(unsafe.Add(a, _consts[10]))
	if dn == 0 {
		goto bb
	}
	goto C
	goto C
}
func Fn4232(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn4234(m *base.Module, l0 int32) {
	return
}
func Fn4245(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[138]))
	return a
}
func Fn4246(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[139]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4247(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[137]))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn4251(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[140])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn4262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			Fn5720(m, l1, c<<2+8)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 0
}
func Fn4263(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, j, f, c, g, d, k, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if e != 0 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if 5 <= uint32(b) {
			j = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[63])))
			f = j << 2
		} else {
			f = 0
		}
		c = int32(int64(int32(12)<<(uint(b)%32))+int64(f)) + 100
	} else {
		c = 76
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if g != 0 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		if 5 <= uint32(d) {
			k = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[63])))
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
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		Fn5623(m, e)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn5623(m, c)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l2 == 0 {
		m.StepsLeft = a - 1
		Fn5720(m, l1, 80)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn4279(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return base.B2i32(a&8223 == 8194)
}
func Fn4280(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+91))))
	return a
}
func Fn4284(m *base.Module, l0 int64) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	var i int64
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c == 0 {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		g = *(*int32)(unsafe.Add(a, uint32(d+28)))
		h = *(*int32)(unsafe.Add(a, uint32(g+12)))
		e = h
	} else {
		e = c
	}
	i = *(*int64)(unsafe.Add(a, uint32(e+8)))
	m.G0 = b + 16
	return base.B2i32(l0 == i)
}
func Fn4285(m *base.Module) int32 {
	a := m.M
	var h, b, d, e, f, g, i, c int32
	h = m.G0
	b = h - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 0 {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
		f = 0
		g = *(*int32)(unsafe.Add(a, uint32(e+28)))
		if g == f {
			c = f
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(g+12)))
			c = i
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4306(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, e, f, g, b int32
	a = 0
	d = *(*int32)(unsafe.Add(c, uint32(l0+68)))
	if d == a {
		b = a
	} else {
		if d&3 != 0 {
			b = a
		} else {
			e = *(*int32)(unsafe.Add(c, uint32(d)))
			if e&31 != 2 {
				b = a
			} else {
				f = *(*int32)(unsafe.Add(c, uint32(l0+4)))
				g = *(*int32)(unsafe.Add(c, uint32(f+68)))
				b = base.B2i32(g != l0)
			}
		}
	}
	return b
}
func Fn4366(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b int32
	switch l0 {
	case 0:
		goto a
	default:
		b = 2
	case 2:
		goto b
	case 6:
		goto c
	}
d:
	return b
c:
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	b = e
	goto d
a:
	d = *(*int32)(unsafe.Add(a, _consts[142]))
	return d
b:
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	return c
}
func Fn4368(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, h, b, i, j, d, e int32
	if l0&3 != 0 {
		goto a
	}
	c = l0
b:
	if c == 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&8223 != 8194 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if j != l0 {
		goto e
	}
	d = b
f:
	e = d
g:
	return e
a:
	c = 0
	goto b
c:
	switch l0 {
	case 0:
		goto h
	default:
		e = 2
		goto g
	case 2:
		goto i
	case 6:
	}
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	return h
h:
	g = *(*int32)(unsafe.Add(a, _consts[142]))
	return g
i:
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	return f
d:
	return 2
e:
	d = 2
	goto f
}
func Fn4394(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4395(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn4399(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn4442(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn4453(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4459(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn4478(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return base.B2i32(a&-2 == 19357168)
}
func Fn4480(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	return a & 16777215
}
func Fn4481(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+71))))
	return a & 1
}
func Fn4491(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, c, e, f, a int32
	b = 0
	if l0 < b {
		a = b
	} else {
		c = l0 & 16777215
		e = *(*int32)(unsafe.Add(d, _consts[143]))
		if e <= c {
			a = 0
		} else {
			f = *(*int32)(unsafe.Add(d, uint32(c<<4)+uint32(_consts[144])))
			a = f
		}
	}
	return a
}
func Fn4495(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	c = *(*int32)(unsafe.Add(a, uint32(b&16777215<<4)+uint32(_consts[145])))
	return base.B2i32(c == 0)
}
func Fn4502(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[146]))
	return a
}
func Fn4504(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+72)))
	return a & 1
}
func Fn4511(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, a, e int32
	if l0&3 != 0 {
		goto b
	}
	b = l0
c:
	if b == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	a = d & 31
	if 20 < uint32(a) {
		goto a
	}
	if int32(1)<<(uint(a)%32)&1050720 != 0 {
		goto e
	}
	if a != 12 {
		goto a
	}
	e = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if e&-2 != 19357168 {
		goto a
	}
	return 1
b:
	b = 0
	goto c
d:
	return base.B2i32(l0&255 == 14)
a:
	return 0
e:
	return 1
}
func Fn4518(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[146]))
	if b == l0 {
		return 16971236
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	return c
}
func Fn4532(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 127 {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0)+uint32(_consts[147]))))
		a = b
	} else {
		a = l0
	}
	return a
}
func Fn4533(m *base.Module) int32 {
	return 0
}
func Fn4534(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[148]))
	return a
}
func Fn4535(m *base.Module) int32 {
	return 1
}
func Fn4536(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[149]))
	return a
}
func Fn4537(m *base.Module) int32 {
	return 2
}
func Fn4540(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[150]))
	return a
}
func Fn4541(m *base.Module) int32 {
	b := m.M
	var c, d, e, f, g, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, _consts[150]))
	if d < c {
		a = c
	} else {
		e = d & 16777215
		f = *(*int32)(unsafe.Add(b, _consts[143]))
		if f <= e {
			a = 0
		} else {
			g = *(*int32)(unsafe.Add(b, uint32(e<<4)+uint32(_consts[144])))
			a = g
		}
	}
	return a
}
func Fn4546(m *base.Module) int32 {
	a := m.M
	var b, e, f, g, h, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[151]))
	if b != 0 {
		d = b
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[152]))
		if e < 0 {
			d = b
		} else {
			f = e & 16777215
			g = *(*int32)(unsafe.Add(a, _consts[143]))
			if f < g {
				h = *(*int32)(unsafe.Add(a, uint32(f<<4)+uint32(_consts[144])))
				c = h
			} else {
				c = 0
			}
			*(*int32)(unsafe.Add(a, _consts[151])) = c
			d = c
		}
	}
	return d
}
func Fn4561(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 10
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn4726(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = *(*int32)(unsafe.Add(c, _consts[153]))
	if d != 0 {
		b = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = *(*int32)(unsafe.Add(c, uint32(b+20)))
			m.StepsLeft = a - 1
			Fn12592(m, b)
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
func Fn4730(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 19357236 {
		e = 6
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn4731(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, e int32
	d = *(*int32)(unsafe.Add(c, _consts[154]))
	if d != 0 {
		b = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			e = *(*int32)(unsafe.Add(c, uint32(b+8)))
			m.StepsLeft = a - 1
			Fn12592(m, b)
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
func Fn4732(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn4733(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[155]))))
	return int32(uint32(a)>>3) & 1
}
func Fn4734(m *base.Module) {
	return
}
func Fn4749(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[8]))
	if a == 0 {
	} else {
	}
	return
}
func Fn4760(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+240)))
	c = 24
	d = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(a, uint32(d+c)))
	if b != e {
		f = *(*int32)(unsafe.Add(a, uint32(b+96)))
		*(*int32)(unsafe.Add(a, uint32(d+48))) = f
	} else {
	}
	return
}
func Fn4767(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[141]))
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	return d
}
func Fn4781(m *base.Module, l0 int32) int32 {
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
	e = Fn10996(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = e
	g = *(*int32)(unsafe.Add(b, uint32(e+28)))
	h = *(*int32)(unsafe.Add(b, uint32(g+244)))
	m.G0 = c + d
	m.StepsLeft = a
	return h
}
func Fn4783(m *base.Module, l0 int32) int32 {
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
	d = Fn10996(m)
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
func Fn4788(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, e, g, f, o, h, p, q, r, i, s, t, u, v, c, d int32
	var w, j, k, x, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	if g == l0+48 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if f != 0 {
		goto c
	}
d:
	h = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[156]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[157]))) = 0
	m.StepsLeft = b - 1
	Fn4729(m, l0)
	a = m.M
	b = m.StepsLeft
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	m.StepsLeft = b - 1
	Fn5720(m, u, v<<2)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[158])))
	if c != 0 {
		goto g
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if x != 0 {
		goto i
	}
	l = 98520
j:
	m.StepsLeft = b - 1
	Fn5720(m, l0, l)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = e + 16
	m.StepsLeft = b
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	goto k
c:
	o = *(*int32)(unsafe.Add(a, uint32(f+12)))
	m.StepsLeft = b - 1
	Fn5623(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5623(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	i = 2
	m.StepsLeft = b - 1
	Fn5720(m, q, r<<(uint(i)%32))
	a = m.M
	b = m.StepsLeft
	s = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	m.StepsLeft = b - 1
	Fn5720(m, s, t<<(uint(i)%32))
	a = m.M
	b = m.StepsLeft
	goto f
g:
	m.StepsLeft = b - 1
	Fn9947(m, 20109048)
	a = m.M
	b = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = *(*int32)(unsafe.Add(a, _consts[154]))
	if w == c {
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = d
	if d == 0 {
		goto a
	}
	k = j
m:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = k
a:
	m.StepsLeft = b - 1
	Fn9948(m, 20109048)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5721(m, c)
	a = m.M
	b = m.StepsLeft
	goto h
l:
	*(*int32)(unsafe.Add(a, _consts[154])) = d
	if d != 0 {
		k = h
		goto m
	}
	goto a
i:
	l = 164144
	goto j
}
func Fn4790(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aN, v, Z, w, aa, aO, o, aP, x, aQ, aR, y, f, aS, aT int32
	var aU, aV, aW, ab, c, z, aX, A, aY, B, ac, C, ad, aZ, p, a0 int32
	var D, a1, a2, E, g, a3, a4, a5, a6, a7, ae, a8, d, q, a9, af int32
	var ag, F, ba, ah, G, ai, aj, h, l, ak, H, bb, al, bc, I, bd int32
	var am, be, an, ao, bf, ap, bg, bh, aq, ar, J, bi, K, bj, L, as int32
	var N, at, bk, r, bl, O, bm, bn, P, i, bo, bp, bq, br, bs, au int32
	var av, aw, Q, bt, R, ax, S, ay, bu, s, bv, T, bw, bx, U, j int32
	var by, bz, bA, bB, bC, az, bD, e, t, bE, aA, aB, V, bF, aC, W int32
	var aD, aE, k, n, aF, X, bG, aG, bH, Y, bI, aH, bJ, aI, aJ, bK int32
	var aK, bL, bM, aL, aM int32
	u = 0
	aN = m.G0
	v = aN - 16
	m.G0 = v
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
	if Z == u {
		goto r
	}
	o = Z
s:
	if o != 0 {
		goto t
	}
u:
	x = o
e:
	m.StepsLeft = b - 1
	aQ = Fn5502(m, x)
	a = m.M
	b = m.StepsLeft
	y = aQ
v:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[159])))
	if f == 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aS == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT+36)))
	if aU == y {
		goto f
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if aV&128 == 0 {
		goto a
	}
f:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW&31 != 30 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ab == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[159]))) = ab
a:
	m.G0 = v + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[160])))
	if c == 0 {
		goto g
	}
	z = c + 12
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if aX != 0 {
		goto w
	}
	a8 = m.G0
	d = a8 - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if q == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c+52)))
	af = 2
	ag = q + a9<<(uint(af)%32)
	F = *(*int32)(unsafe.Add(a, uint32(c+56)))
	ba = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ah = (ba - q) >> (uint(af) % 32)
	if 0 < ah {
		goto x
	}
y:
	if F == ag {
		goto h
	}
	h = F
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ak = 12
	m.StepsLeft = b - 1
	Fn5607(m, h+ak)
	a = m.M
	b = m.StepsLeft
	H = h + 8
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bb
	m.StepsLeft = b - 1
	Fn5607(m, d+ak)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if al != bc {
		goto A
	}
B:
	I = h + 20
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	m.StepsLeft = b - 1
	Fn5607(m, d+8)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if am != be {
		goto C
	}
D:
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if an&2 != 0 {
		goto i
	}
	ao = 4
	bf = *(*int32)(unsafe.Add(a, uint32(l-ao)))
	ap = bf & -4
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bg&ao != 0 {
		goto E
	}
	aq = an
F:
	if aq&4 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn5607(m, l+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, l-8)
	a = m.M
	b = m.StepsLeft
i:
	ar = h + 28
	if ar != ag {
		h = ar
		goto z
	}
h:
	m.StepsLeft = b - 1
	Fn5607(m, c+108)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+140)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+144)
	a = m.M
	b = m.StepsLeft
	m.G0 = d + 16
g:
	J = l0 + 12
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if bi != 0 {
		goto G
	}
H:
	av = 16
	aw = l0 + av
	Q = 0
	bt = m.G0
	R = bt - av
	m.G0 = R
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	if ax == Q {
		goto I
	}
	s = ax
J:
	if s != 0 {
		goto K
	}
L:
	T = s
j:
	m.StepsLeft = b - 1
	bw = Fn5502(m, T)
	a = m.M
	b = m.StepsLeft
	U = bw
M:
	j = *(*int32)(unsafe.Add(a, uint32(aw)))
	if j == 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if by == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+36)))
	if bA == U {
		goto k
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bB&128 == 0 {
		goto b
	}
k:
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if bC&31 != 30 {
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if az == j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = az
b:
	m.G0 = R + 16
	bD = m.G0
	e = bD - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if t == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	aA = 2
	aB = t + bE<<(uint(aA)%32)
	V = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bF = *(*int32)(unsafe.Add(a, uint32(V+4)))
	aC = (bF - t) >> (uint(aA) % 32)
	if 0 < aC {
		goto N
	}
O:
	if V == aB {
		goto l
	}
	k = V
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aF = 12
	m.StepsLeft = b - 1
	Fn5607(m, k+aF)
	a = m.M
	b = m.StepsLeft
	X = k + 8
	bG = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bG
	m.StepsLeft = b - 1
	Fn5607(m, e+aF)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(X)))
	if aG != bH {
		goto Q
	}
R:
	Y = k + 20
	bI = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bI
	m.StepsLeft = b - 1
	Fn5607(m, e+8)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aH != bJ {
		goto S
	}
T:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if aI&2 != 0 {
		goto m
	}
	aJ = 4
	bK = *(*int32)(unsafe.Add(a, uint32(n-aJ)))
	aK = bK & -4
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if bL&aJ != 0 {
		goto U
	}
	aL = aI
V:
	if aL&4 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5607(m, n+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, n-8)
	a = m.M
	b = m.StepsLeft
m:
	aM = k + 28
	if aM != aB {
		k = aM
		goto P
	}
l:
	m.StepsLeft = b - 1
	Fn5607(m, l0+108)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, l0+140)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, l0+144)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	m.StepsLeft = b
	return
W:
	aR = *(*int32)(unsafe.Add(a, uint32(o+328)))
	y = aR
	goto v
r:
	m.StepsLeft = b - 1
	w = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	if w == 0 {
		x = u
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if aa == 0 {
		x = u
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	o = aO
	goto s
t:
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	if aP == 0 {
		goto W
	}
	goto u
w:
	A = 0
	aY = m.G0
	B = aY - 16
	m.G0 = B
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if ac == A {
		goto X
	}
	p = ac
Y:
	if p != 0 {
		goto Z
	}
aa:
	D = p
n:
	m.StepsLeft = b - 1
	a1 = Fn5502(m, D)
	a = m.M
	b = m.StepsLeft
	E = a1
ab:
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if a3 == 0 {
		goto o
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+36)))
	if a5 == E {
		goto o
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(E+16))))
	if a6&128 == 0 {
		goto c
	}
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a7&31 != 30 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ae == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ae
c:
	m.G0 = B + 16
	goto g
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(p+328)))
	E = a2
	goto ab
X:
	m.StepsLeft = b - 1
	C = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = C
	if C == 0 {
		D = A
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(C+28)))
	if ad == 0 {
		D = A
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	p = aZ
	goto Y
Z:
	a0 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a0 == 0 {
		goto ac
	}
	goto aa
x:
	G = q
	ai = ah
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5607(m, G)
	a = m.M
	b = m.StepsLeft
	aj = ai - 1
	if aj != 0 {
		G = G + 4
		ai = aj
		goto ad
	}
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(H))) = al
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	goto D
E:
	m.StepsLeft = b - 1
	Fn5607(m, ap+4)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = bh
	goto F
G:
	K = 0
	bj = m.G0
	L = bj - 16
	m.G0 = L
	as = *(*int32)(unsafe.Add(a, _consts[8]))
	if as == K {
		goto ae
	}
	r = as
af:
	if r != 0 {
		goto ag
	}
ah:
	O = r
p:
	m.StepsLeft = b - 1
	bm = Fn5502(m, O)
	a = m.M
	b = m.StepsLeft
	P = bm
ai:
	i = *(*int32)(unsafe.Add(a, uint32(J)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bo == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp+36)))
	if bq == P {
		goto q
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if br&128 == 0 {
		goto d
	}
q:
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if bs&31 != 30 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if au == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au
d:
	m.G0 = L + 16
	goto H
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(r+328)))
	P = bn
	goto ai
ae:
	m.StepsLeft = b - 1
	N = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	if N == 0 {
		O = K
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if at == 0 {
		O = K
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(at+12)))
	r = bk
	goto af
ag:
	bl = *(*int32)(unsafe.Add(a, _consts[10]))
	if bl == 0 {
		goto aj
	}
	goto ah
ak:
	bx = *(*int32)(unsafe.Add(a, uint32(s+328)))
	U = bx
	goto M
I:
	m.StepsLeft = b - 1
	S = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if ay == 0 {
		T = Q
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	s = bu
	goto J
K:
	bv = *(*int32)(unsafe.Add(a, _consts[10]))
	if bv == 0 {
		goto ak
	}
	goto L
N:
	W = t
	aD = aC
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn5607(m, W)
	a = m.M
	b = m.StepsLeft
	aE = aD - 1
	if aE != 0 {
		W = W + 4
		aD = aE
		goto al
	}
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(X))) = aG
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH
	goto T
U:
	m.StepsLeft = b - 1
	Fn5607(m, aK+4)
	a = m.M
	b = m.StepsLeft
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = bM
	goto V
}
func Fn4791(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, d, j, f, D, E, F, n, G, o, H, I, J, p, g, q int32
	var K, L, N, r, O, s, t, P, b, u, e, k, h, Q, R, S int32
	var v, T, w, U, V, W, x, i, y, X, Y, Z, z, aa, A, B int32
	var ab, c, C int32
	var ac, ad, ae, af int64
	if l0 == 0 {
		goto c
	}
	l = l0 + 140
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	j = 1
	if d == 0 {
		b = j
		goto a
	}
	if d&3 != 0 {
		b = j
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	D = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if D == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if E == l1 {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if F&128 == 0 {
		b = j
		goto a
	}
d:
	n = 0
	ac = *(*int64)(unsafe.Add(a, uint32(f+8)))
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	o = base.I32_wrap_i64(int64(uint64(ac*base.I64_extend_i32_u(d-G)) >> 48))
	H = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(o)>>3)&8188+316)))
	if int32(uint32(H)>>(uint(o)%32))&1 == n {
		b = n
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1+776))))
	if I != 1 {
		goto f
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J&32 != 0 {
		b = 1
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	g = *(*int32)(unsafe.Add(a, uint32(p&-65536)))
	q = g + 28
	K = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	L = K | 2
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(L)
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+776))) = uint8(N)
	r = 1
	ad = *(*int64)(unsafe.Add(a, uint32(g+8)))
	O = *(*int32)(unsafe.Add(a, uint32(g+4)))
	s = base.I32_wrap_i64(int64(uint64(ad*base.I64_extend_i32_u(p-O)) >> 48))
	t = g + int32(uint32(s)>>3)&8188 + 1084
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = int32(int64(P) | int64(r<<(uint(s)%32)))
	b = r
a:
	u = b
g:
	if u != 0 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l))) = 42949672970
c:
	return
f:
	u = 1
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	k = 1
	if e == 0 {
		c = k
		goto b
	}
	if e&3 != 0 {
		c = k
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if Q == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if R == l1 {
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if S&128 == 0 {
		c = k
		goto b
	}
e:
	v = 0
	ae = *(*int64)(unsafe.Add(a, uint32(h+8)))
	T = *(*int32)(unsafe.Add(a, uint32(h+4)))
	w = base.I32_wrap_i64(int64(uint64(ae*base.I64_extend_i32_u(e-T)) >> 48))
	U = *(*int32)(unsafe.Add(a, uint32(h+int32(uint32(w)>>3)&8188+316)))
	if int32(uint32(U)>>(uint(w)%32))&1 == v {
		c = v
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+776))))
	if V != 1 {
		goto j
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if W&32 != 0 {
		c = 1
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	i = *(*int32)(unsafe.Add(a, uint32(x&-65536)))
	y = i + 28
	X = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	Y = X | 2
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(Y)
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+776))) = uint8(Z)
	z = 1
	af = *(*int64)(unsafe.Add(a, uint32(i+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
	A = base.I32_wrap_i64(int64(uint64(af*base.I64_extend_i32_u(x-aa)) >> 48))
	B = i + int32(uint32(A)>>3)&8188 + 1084
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = int32(int64(ab) | int64(z<<(uint(A)%32)))
	c = z
b:
	C = c
k:
	if C != 0 {
		goto c
	}
	goto i
j:
	C = 1
	goto k
}
func Fn4792(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, c, h int32
	b = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, _consts[141])) = b
	*(*int32)(unsafe.Add(a, uint32(d+228))) = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(e+36)))
	if f != l0 {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[161]))
		if g <= 0 {
		} else {
			c = l1 - -64
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = h | 8
		}
	}
	return
}
func Fn4837(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn4898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var b, d, a int32
	b = 0
	if l0&255 == 14 {
		a = b
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l0&3 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	if d&31 == 20 {
		a = b
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, uint32(l2))) = 0
	a = 1
a:
	return a
}
func Fn4921(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4934(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn4947(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn4951(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn4953(m *base.Module, l0 int32) int32 {
	return 8
}
func Fn4955(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn4964(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a int32
	_ = c
	c = 20082452
	a = *(*int32)(unsafe.Add(b, _consts[162]))
	*(*int32)(unsafe.Add(b, _consts[162])) = (l1^a^-1)&l0 ^ a
	return
}
func Fn4965(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[162]))
	return base.B2i32(int32(uint32(a)>>(uint(l0)%32))&1 == 0)
}
func Fn4982(m *base.Module, l0 int32) int32 {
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
	b = Fn9868(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, _consts[163]))
	if b <= 255 {
		c = 1
		*(*int32)(unsafe.Add(a, _consts[163])) = b + c
		d = b << 3
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164]))) = l1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))) = l0
		e = c
	} else {
		e = 0
	}
	return e
}
func Fn4986(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[166])) = l0
	return
}
func Fn4990(m *base.Module) {
	a := m.M
	switch int32(-3) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[119])) = 28
	default:
		*(*int32)(unsafe.Add(a, _consts[167])) = 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4997(m *base.Module, l0 int32) int32 {
	var a, b int32
	if uint32(l0) <= 28 {
		if int32(1)<<(uint(l0)%32)&58785793 != 0 {
			a = 0
		} else {
			a = l0*10 + 19358208
		}
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn5003(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		return c & 31
	}
a:
	a = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(a) <= 5)&(int32(base.Ui32(int32(43))>>(uint(a)%32))&1) != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[168])))
		return d
	}
	return l0&1 | 20
}
func Fn5028(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, l, d, n, i, e, o, f, p, j, g, q, h, r, k int32
	c = *(*int32)(unsafe.Add(a, _consts[169]))
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(d) {
		n = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[63])))
		i = n << 2
	} else {
		i = 0
	}
	m.StepsLeft = b - 1
	Fn5720(m, l, int32(int64(i)+int64(int32(12)<<(uint(d)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, c, 24)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, _consts[170]))
	o = *(*int32)(unsafe.Add(a, uint32(e+20)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(f) {
		p = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[63])))
		j = p << 2
	} else {
		j = 0
	}
	m.StepsLeft = b - 1
	Fn5720(m, o, int32(int64(j)+int64(int32(12)<<(uint(f)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, e, 24)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, _consts[171]))
	q = *(*int32)(unsafe.Add(a, uint32(g+20)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 5 <= uint32(h) {
		r = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[63])))
		k = r << 2
	} else {
		k = 0
	}
	m.StepsLeft = b - 1
	Fn5720(m, q, int32(int64(k)+int64(int32(12)<<(uint(h)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, g, 24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn5031(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5060(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn5105(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16861592, 19358512)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn5106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = 16
	d = *(*int32)(unsafe.Add(a, uint32(c+b)))
	e = *(*int32)(unsafe.Add(a, uint32(d-b)))
	return base.B2i32(e == 2)
}
func Fn5110(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[172]))
	return base.B2i32(l0 == a)
}
func Fn5128(m *base.Module, l0 int32) int32 {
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
	b = Fn9868(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5136(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, z, A, B, C, D, E, F, G, u, n, H, I, J, K, L int32
	var g, N, O, P, Q, R, c, o, p, v, r, S, T, U, V, W int32
	var X, Y, e, Z, aa, d, ab, w, ac, ad, f, ae, x, af, ag, ah int32
	var ai, q, aj, ak, al, s, am, y, an, h, i, j, k, ao, ap, aq int32
	var ar, as, at, l, au, av, aw, ax, ay, az, aA, aB, aC int32
	t = 0
	z = m.G1
	A = m.G1
	if A == 2 {
		goto c
	}
	u = t
d:
	if base.B2i32(z == t)|base.B2i32(u == 0) != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	m.StepsLeft = b
	return
c:
	B = m.G2
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(B))) = D - 4
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	u = G
	goto d
e:
	n = 0
	H = m.G1
	if H == 2 {
		goto h
	}
	c = 16794143
	o = 2494
	p = n
	v = n
	r = n
i:
	S = m.G1
	if S == 2 {
		goto j
	}
	e = n
k:
	Z = m.G1
	if Z == 0 {
		goto l
	}
	d = v
m:
	ab = m.G1
	w = 0
	if base.B2i32(ab == w)|base.B2i32(e == w) != 0 {
		goto n
	}
	f = r
o:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
q:
	ag = m.G1
	if base.B2i32(ag == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
	q = d
s:
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(e == 3) != 0 {
		goto t
	}
	s = c
u:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 4) != 0 {
		goto v
	}
b:
	ax = m.G1
	if ax == 1 {
		goto g
	}
	goto f
h:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	P = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	R = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = N
	o = R
	p = O
	v = P
	r = Q
	goto i
a:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = k
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	goto b
j:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	e = Y
	goto k
l:
	aa = *(*int32)(unsafe.Add(a, _consts[173]))
	d = aa
	goto m
n:
	m.StepsLeft = b - 1
	ac = Fn9861(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		h = c
		i = d
		j = r
		k = 0
		goto a
	}
	f = ac
	goto o
p:
	m.StepsLeft = b - 1
	Fn10817(m, d, f, o, p, 2)
	a = m.M
	b = m.StepsLeft
	x = 1
	af = m.G1
	if af == x {
		h = c
		i = d
		j = f
		k = x
		goto a
	}
	goto q
r:
	m.StepsLeft = b - 1
	ah = Fn4325(m, d, 0, 10)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		h = c
		i = d
		j = f
		k = 2
		goto a
	}
	q = ah
	goto s
t:
	m.StepsLeft = b - 1
	ak = Fn9861(m, c)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		h = c
		i = q
		j = f
		k = 3
		goto a
	}
	s = ak
	goto u
v:
	y = 1
	m.StepsLeft = b - 1
	Fn10817(m, q, s, o, p, y)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == y {
		h = s
		i = q
		j = f
		k = 4
		goto a
	}
	goto b
	goto b
}
func Fn5140(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[141]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn5148(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var b, a, c int32
	switch l0 {
	case 0:
		goto b
	default:
	case 6:
		a = 0
		goto a
	}
	b = 1
	if l0&b == 0 {
		c = b
		goto c
	}
	a = l0 >> 1
a:
	if l1 != 0 {
		goto d
	}
e:
	c = 0
c:
	return c
b:
	a = 1
	goto a
d:
	*(*int32)(unsafe.Add(d, uint32(l1))) = a
	goto e
}
func Fn5166(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var p, e, j, q, d, f, k, g, l, r, h, n, o, i, s, b int32
	p = m.G0
	e = p - 16
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	q = *(*int32)(unsafe.Add(a, uint32(j+8)))
	d = 0
	f = *(*int32)(unsafe.Add(a, uint32(q+16)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	g = k & 2147418113
	if g == 858980353 {
		b = d
	} else {
		if g == 1145307137 {
			b = d
		} else {
			if k&2 == 0 {
				l = f
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					r = *(*int32)(unsafe.Add(a, uint32(l-4)))
					h = r & -4
					n = *(*int32)(unsafe.Add(a, uint32(h)))
					if n&2 == 0 {
						l = h
						continue
					}
					break
					break
				}
				o = h
				i = n & 2147418113
			} else {
				o = f
				i = g
			}
			if i == 858980353 {
				b = d
			} else {
				if i == 1145307137 {
					b = d
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(o-4)))
					b = s
				}
			}
		}
	}
	m.G0 = e + 16
	m.StepsLeft = c
	return base.B2i32(b != 0)
}
func Fn5167(m *base.Module) int32 {
	a := m.M
	var d, b, c, e, f, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = *(*int32)(unsafe.Add(a, uint32(e+16)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	m.G0 = b + 16
	return int32(uint32(g)>>10) & 1
}
func Fn5175(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var r, f, n, s, g, t, h, i, u, v, j, w, o, d, e, x int32
	var k, y, p, b, l, z, A, q int32
	r = m.G0
	f = r - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	s = *(*int32)(unsafe.Add(a, uint32(n+8)))
	g = *(*int32)(unsafe.Add(a, uint32(s+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t&2 == 0 {
		goto b
	}
	o = g
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if e == d {
		b = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(x)>>12)&31 - 2 {
	case 0:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	l = b
f:
	if l != 0 {
		goto g
	}
	q = 0
h:
	m.G0 = f + 16
	m.StepsLeft = c
	return q
b:
	h = g
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if i != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(h-4)))
	j = v & -4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w&2 == 0 {
		h = j
		goto i
	}
	o = j
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u&126976 == 24576 {
		b = i
		goto a
	}
	goto k
d:
	k = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if k == 0 {
		b = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y&126976 == 24576 {
		goto l
	}
	p = 0
m:
	b = p
	goto a
e:
	l = e
	goto f
l:
	p = k
	goto m
g:
	z = *(*int32)(unsafe.Add(a, uint32(l+8)))
	A = *(*int32)(unsafe.Add(a, uint32(z+32)))
	q = A
	goto h
}
func Fn5176(m *base.Module) int32 {
	c := m.StepsLeft
	a := m.M
	var r, f, n, s, g, t, h, i, u, v, j, w, o, d, e, x int32
	var k, y, p, b, l, z, q int32
	r = m.G0
	f = r - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	s = *(*int32)(unsafe.Add(a, uint32(n+8)))
	g = *(*int32)(unsafe.Add(a, uint32(s+16)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if t&2 == 0 {
		goto b
	}
	o = g
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(o-8)))
	if e == d {
		b = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	switch int32(uint32(x)>>12)&31 - 2 {
	case 0:
		goto d
	default:
		b = d
	case 4:
		goto e
	}
a:
	l = b
f:
	if l != 0 {
		goto g
	}
	q = 0
h:
	m.G0 = f + 16
	m.StepsLeft = c
	return q
b:
	h = g
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if i != 0 {
		goto j
	}
k:
	v = *(*int32)(unsafe.Add(a, uint32(h-4)))
	j = v & -4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w&2 == 0 {
		h = j
		goto i
	}
	o = j
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u&126976 == 24576 {
		b = i
		goto a
	}
	goto k
d:
	k = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if k == 0 {
		b = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if y&126976 == 24576 {
		goto l
	}
	p = 0
m:
	b = p
	goto a
e:
	l = e
	goto f
l:
	p = k
	goto m
g:
	z = *(*int32)(unsafe.Add(a, uint32(l+12)))
	q = z
	goto h
}
func Fn5177(m *base.Module) int32 {
	b := m.StepsLeft
	a := m.M
	var u, g, d, v, h, i, w, j, k, x, y, l, z, p, e, f int32
	var A, n, B, q, c, o, C, r, s, D, E, t int32
	u = m.G0
	g = u - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	v = *(*int32)(unsafe.Add(a, uint32(d+8)))
	h = v
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+16)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w&2 == 0 {
		goto d
	}
	p = i
e:
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(p-8)))
	if f == e {
		c = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(A)>>12)&31 - 2 {
	case 0:
		goto f
	default:
		c = e
	case 4:
		goto g
	}
a:
	o = c
h:
	if o != 0 {
		goto i
	}
b:
	s = h + 28
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(s) < uint32(D+E<<2) {
		h = s
		goto c
	}
	t = 0
j:
	m.G0 = g + 16
	m.StepsLeft = b
	return t
d:
	j = i
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = *(*int32)(unsafe.Add(a, uint32(j-8)))
	if k != 0 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(a, uint32(j-4)))
	l = y & -4
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if z&2 == 0 {
		j = l
		goto k
	}
	p = l
	goto e
l:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x&126976 == 24576 {
		c = k
		goto a
	}
	goto m
f:
	n = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if n == 0 {
		c = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if B&126976 == 24576 {
		goto n
	}
	q = 0
o:
	c = q
	goto a
g:
	o = f
	goto h
n:
	q = n
	goto o
i:
	C = *(*int32)(unsafe.Add(a, uint32(o+8)))
	r = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if r != 0 {
		t = r
		goto j
	}
	goto b
	goto b
}
func Fn5187(m *base.Module) int32 {
	b := m.M
	var d, a, c, e int32
	d = m.G0
	a = d - 16
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, _consts[141]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	e = *(*int32)(unsafe.Add(b, uint32(c+76)))
	m.G0 = a + 16
	return e
}
func Fn5192(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn10996(m)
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
func Fn5220(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[119]))
	return a
}
func Fn5221(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = l0
	return
}
func Fn5222(m *base.Module) int32 {
	return 20306292
}
func Fn5228(m *base.Module, l0 int32) int32 {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return 2
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn5275(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16825798, 19359024)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5321(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return l0
}
func Fn5332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5339(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return base.B2i32(a == 47)
}
func Fn5432(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5433(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5440(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5441(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn5476(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 52
	return -1
}
func Fn5478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn5485(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 52
	return -1
}
func Fn5486(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn5488(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 28
	return -1
}
func Fn5502(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, i, c, j int32
	d = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if d == 1 {
		goto a
	}
b:
	if l0 == 0 {
		goto c
	}
	c = l0 + 328
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	return j
a:
	e = *(*int32)(unsafe.Add(a, _consts[62]))
	b = e + 616
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		c = b
		goto d
	}
	goto b
c:
	g = *(*int32)(unsafe.Add(a, _consts[62]))
	h = *(*int32)(unsafe.Add(a, uint32(g+32)))
	i = *(*int32)(unsafe.Add(a, uint32(h+328)))
	return i
}
func Fn5503(m *base.Module) int32 {
	a := m.M
	var d, n, e, g, f, h, o, b, p, c, q, r, i, s, t, u int32
	var v, j, w, k, x, l int32
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if g == d {
		goto b
	}
	b = g
c:
	if b != 0 {
		goto d
	}
e:
	c = b
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if q == 1 {
		goto f
	}
g:
	if c == 0 {
		goto h
	}
	j = c + 328
i:
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	k = w
j:
	l = k
k:
	m.G0 = e + 16
	return l
l:
	x = *(*int32)(unsafe.Add(a, uint32(b+328)))
	l = x
	goto k
b:
	f = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if h == 0 {
		c = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+12)))
	b = o
	goto c
d:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto l
	}
	goto e
f:
	r = *(*int32)(unsafe.Add(a, _consts[62]))
	i = r + 616
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s != 0 {
		j = i
		goto i
	}
	goto g
h:
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	u = *(*int32)(unsafe.Add(a, uint32(t+32)))
	v = *(*int32)(unsafe.Add(a, uint32(u+328)))
	k = v
	goto j
}
func Fn5513(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+1404))) = l1
	return
}
func Fn5528(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[8]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[141]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn5536(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b&-2)))
	return c
}
func Fn5541(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, e, d, f, g, i, b int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e != 0 {
		b = e
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if l0 != 0 {
		goto b
	}
	if d != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = c + 16
	return b
b:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if g == f {
		b = f
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(g+12)))
	b = i
	goto a
}
func Fn5547(m *base.Module, l0 int32) int32 {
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
		g = 16930731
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
	a = 16837796
a:
	return a
c:
	a = g
	goto a
D:
	j = *(*int32)(unsafe.Add(b, uint32(c<<2)+uint32(_consts[175])))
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
	f = 16938631
G:
	a = f
	goto a
B:
	a = 16931577
	goto a
C:
	a = 16937203
	goto a
A:
	a = 16919156
	goto a
z:
	a = 16923628
	goto a
y:
	a = 16929445
	goto a
x:
	a = 16926142
	goto a
w:
	a = 16926368
	goto a
v:
	a = 16930335
	goto a
u:
	a = 16929966
	goto a
t:
	a = 16926732
	goto a
s:
	a = 16927440
	goto a
r:
	a = 16915153
	goto a
q:
	a = 16928200
	goto a
o:
	a = 16931285
	goto a
n:
	a = 16926151
	goto a
m:
	a = 16918129
	goto a
l:
	a = 16928168
	goto a
k:
	a = 16914863
	goto a
j:
	a = 16923311
	goto a
i:
	a = 16928580
	goto a
h:
	a = 16918269
	goto a
g:
	a = 16931208
	goto a
f:
	a = 16919100
	goto a
e:
	a = 16918253
	goto a
E:
	a = 16938631
	goto a
F:
	f = e
	goto G
}
func Fn5564(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5570(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, c, f, g, h, i, j, k, l int32
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0+4))))
	if d == 1 {
		e = *(*int32)(unsafe.Add(b, uint32(l0)))
		c = e + 16
		f = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
		g = f & 65503
		*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(g)
	} else {
	}
	h = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn12593(m, h)
	b = m.M
	a = m.StepsLeft
	i = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	m.StepsLeft = a - 1
	Fn12593(m, i)
	b = m.M
	a = m.StepsLeft
	j = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	m.StepsLeft = a - 1
	Fn12593(m, j)
	b = m.M
	a = m.StepsLeft
	k = *(*int32)(unsafe.Add(b, uint32(l0+32)))
	m.StepsLeft = a - 1
	Fn12593(m, k)
	b = m.M
	a = m.StepsLeft
	l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn12593(m, l)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn5573(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a&31 != 26 {
		goto a
	}
	if a&127002 == 53274 {
		goto a
	}
	if a&131072 != 0 {
		goto b
	}
	b = 1610612736
c:
	return b
a:
	d = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	return d
b:
	b = 1879048193
	goto c
}
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, h, b, f, i, c, j, k, d, l, g int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		b = h<<3 + 16
	} else {
		b = 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(f)))
		c = i<<3 + 16 + b
	} else {
		c = b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+77))))
	if j == 1 {
		k = int32(*(*uint16)(unsafe.Add(a, uint32(l0+72))))
		d = c + k<<2 + 4
	} else {
		d = c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l1 != 0 {
		g = d
	} else {
		g = d + 80
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + g
	return
}
func Fn5578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5580(m *base.Module, l0 int32) int32 {
	c := m.M
	var d, a, e, f, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	e = m.G0
	*(*int32)(unsafe.Add(c, uint32(a+12))) = e - 4
	f = *(*int32)(unsafe.Add(c, uint32(a)+12))
	if uint32(l0) < uint32(f) {
		b = 1
	} else {
		b = -1
	}
	*(*int32)(unsafe.Add(c, _consts[176])) = b
	m.G0 = a + 16
	return b
}
func Fn5581(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, c, e, f, g int32
	d = l0 + 104
	h = m.G0
	*(*int32)(unsafe.Add(a, uint32(d))) = h - 4
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if uint32(b) < uint32(c) {
		e = (c - b) >> 2
	} else {
		e = (b-c)>>2 + 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	g = int32(uint32(f) >> 2)
	if g == 0 {
		return 0
	}
	if uint32(f) < 8196 {
		return 1
	}
	return base.B2i32(uint32(g-2048) < uint32(e))
}
func Fn5608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, c, f, g, h, i, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if e == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if c == g {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if h&128 == 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i&31 != 30 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d == b {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
a:
	return
}
func Fn5624(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, d, e, f, g, i, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	k = *(*int64)(unsafe.Add(a, uint32(b+8)))
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = base.I32_wrap_i64(int64(uint64(k*base.I64_extend_i32_u(l0-h)) >> 48))
	d = int32(1) << (uint(c) % 32)
	e = b + int32(uint32(c)>>3)&8188 + 1084
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if d&f == 0 {
		*(*int32)(unsafe.Add(a, uint32(e))) = int32(int64(d) | int64(f))
		g = b + 28
		i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		j = i | 2
		*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(j)
	} else {
	}
	return
}
func Fn5626(m *base.Module, l0 int32) {
	c := m.StepsLeft
	a := m.M
	var r, ay, s, A, t, B, az, i, aA, j, aB, aC, C, aD, aE, aF int32
	var aG, D, aH, E, aI, F, k, b, G, l, e, n, aJ, aK, aL, H int32
	var I, J, K, aM, u, L, N, O, aN, P, aO, Q, aP, f, R, o int32
	var aQ, S, v, T, U, V, W, X, Y, aR, Z, aS, aa, aT, g, ab int32
	var p, aU, ac, ad, d, ae, af, ag, ah, aV, aW, ai, aX, aj, w, ak int32
	var al, am, an, aY, ao, aZ, ap, a0, x, a1, aq, ar, a2, as, a3, at int32
	var a4, h, a5, au, av, a6 int32
	var y, aw, a7, z, ax, q int64
	r = 0
	ay = m.G0
	s = ay - 16
	m.G0 = s
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A == r {
		goto e
	}
	i = A
f:
	if i != 0 {
		goto g
	}
h:
	j = i
b:
	aB = int32(*(*uint8)(unsafe.Add(a, _consts[174])))
	if aB == 1 {
		goto i
	}
j:
	if j == 0 {
		goto k
	}
	D = j + 328
l:
	aH = *(*int32)(unsafe.Add(a, uint32(D)))
	E = aH
m:
	F = E
n:
	k = l0 & -65536
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	y = *(*int64)(unsafe.Add(a, uint32(b+8)))
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = base.I32_wrap_i64(int64(uint64(y*base.I64_extend_i32_u(l0-G)) >> 48))
	e = int32(1) << (uint(l) % 32)
	n = int32(uint32(l) >> 5)
	aJ = *(*int32)(unsafe.Add(a, uint32(b+n<<2+60)))
	if e&aJ == 0 {
		goto o
	}
p:
	m.G0 = s + 16
	m.StepsLeft = c
	return
q:
	aI = *(*int32)(unsafe.Add(a, uint32(i+328)))
	F = aI
	goto n
e:
	t = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	if t == 0 {
		j = r
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if B == 0 {
		j = r
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(B+12)))
	i = az
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	if aA == 0 {
		goto q
	}
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, _consts[62]))
	C = aC + 616
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD != 0 {
		D = C
		goto l
	}
	goto j
k:
	aE = *(*int32)(unsafe.Add(a, _consts[62]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+32)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+328)))
	E = aG
	goto m
o:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aK&32 != 0 {
		goto r
	}
	V = b + 2108
	W = int32(uint32(l) >> 2)
	X = V + W&16376
	Y = int32(int64(e) ^ int64(int32(-1)))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y & aR
	Z = V + (W|4)&16380
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aS & Y
	aa = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aa&256 == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = aT
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ab = g & -33
	if g != ab {
		goto u
	}
v:
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int64)(unsafe.Add(a, uint32(ad+8)))
	h = ad
	q = a7
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	au = base.I32_wrap_i64(int64(uint64(q*base.I64_extend_i32_u(l0-a5)) >> 48))
	av = h + int32(uint32(au)>>3)&8188 + 60
	a6 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = int32(int64(a6) | int64(int32(1)<<(uint(au)%32)))
	goto p
c:
	ah = d + 316
	aV = *(*int32)(unsafe.Add(a, uint32(ah+af<<2)))
	if aV&ae != 0 {
		goto w
	}
x:
	aj = base.I32_wrap_i64(int64(uint64(z*base.I64_extend_i32_u(l0-ag)) >> 48))
	w = int32(1) << (uint(aj) % 32)
	ak = int32(uint32(aj) >> 5)
	al = ah + ak<<2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if w&am == 0 {
		goto y
	}
z:
	an = d + 572
	aY = *(*int32)(unsafe.Add(a, uint32(an+ak<<2)))
	if w&aY != 0 {
		goto A
	}
	ao = d + 28
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = 4
	a0 = aZ | ap
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(a0)
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int64)(unsafe.Add(a, uint32(x+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(x+ap)))
	aq = base.I32_wrap_i64(int64(uint64(ax*base.I64_extend_i32_u(l0-a1)) >> 48))
	ar = an + int32(uint32(aq)>>3)&8188
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = int32(int64(a2) | int64(as<<(uint(aq)%32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	at = a3 + 792
	a4 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a4 + as
	h = x
	q = ax
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = aa & -289
	h = b
	q = y
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q & -289
	d = b
	ae = e
	af = n
	ag = G
	z = y
	goto c
r:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(F+1400))))
	if aL != 0 {
		goto d
	}
	H = b + n<<2 + 1084
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I&e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I & int32(int64(e)^int64(int32(-1)))
d:
	J = 2
	K = b + n<<(uint(J)%32) + 572
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	u = int32(int64(e) ^ int64(int32(-1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aM & u
	L = b + 2108
	N = int32(uint32(l) >> (uint(J) % 32))
	O = L + N&16376
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aN & u
	P = L + (N|4)&16380
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aO & u
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Q&256 == 0 {
		goto B
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = aP
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	R = f & -33
	if f != R {
		goto D
	}
E:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int64)(unsafe.Add(a, uint32(v+8)))
	T = *(*int32)(unsafe.Add(a, uint32(v+4)))
	U = base.I32_wrap_i64(int64(uint64(aw*base.I64_extend_i32_u(l0-T)) >> 48))
	d = v
	ae = int32(1) << (uint(U) % 32)
	af = int32(uint32(U) >> 5)
	ag = T
	z = aw
	goto c
D:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = base.B2i32(o == f)
	if o == f {
		goto F
	}
	S = o
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S
	if aQ == 0 {
		f = o
		goto C
	}
	goto E
F:
	S = R
	goto G
u:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	aU = base.B2i32(p == g)
	if p == g {
		goto H
	}
	ac = p
I:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	if aU == 0 {
		g = p
		goto t
	}
	goto v
H:
	ac = ab
	goto I
w:
	aW = *(*int32)(unsafe.Add(a, uint32(d+36)))
	ai = aW + 804
	aX = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aX - 1
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(al))) = int32(int64(w) | int64(am))
	goto z
A:
	h = d
	q = z
	goto a
}
func Fn5636(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[8]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[141]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return 0
}
func Fn5637(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d, e int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[8]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(b, _consts[141]))
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn5640(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var i, d, e, c, f, j, g, h, k, l int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+152))))
	if i == 1 {
		goto b
	}
c:
	m.StepsLeft = b
	return
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+600)))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+596)))
	c = e
	f = d
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 != j {
		goto e
	}
	h = d - 1
	*(*int32)(unsafe.Add(a, uint32(l0+600))) = h
	k = *(*int32)(unsafe.Add(a, uint32(e+h<<2)))
	*(*int32)(unsafe.Add(a, uint32(c))) = k
a:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+152))) = uint8(l)
	goto c
e:
	g = f - 1
	if g != 0 {
		c = c + 4
		f = g
		goto d
	}
	goto a
	goto a
}
func Fn5641(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, f, g, k, h, d, i, l, n, o, p, q, j, r, e int32
	c = 0
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	g = f + 584
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k == c {
		e = c
		goto a
	}
	h = 0
	d = h
	i = h
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f+580)))
	o = *(*int32)(unsafe.Add(a, uint32(n+d)))
	p = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	q = *(*int32)(unsafe.Add(a, uint32(p+36)))
	if o == q {
		goto b
	}
	j = i + 1
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(j) < uint32(r) {
		d = d + 12
		i = j
		goto c
	}
	e = c
a:
	m.StepsLeft = b
	return e
d:
	e = 1
	goto a
b:
	goto d
}
func Fn5643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if c != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
		e = *(*int32)(unsafe.Add(a, uint32(d+36)))
		b = base.B2i32(l0 == e)
	} else {
		b = 1
	}
	return b
}
func Fn5650(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn5661(m)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn5654(m *base.Module) int32 {
	return 1
}
func Fn5655(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	h = *(*int32)(unsafe.Add(a, uint32(g+1404)))
	m.G0 = b + 16
	return h
}
func Fn5656(m *base.Module) int32 {
	a := m.M
	var c, d, f, g, h, i, j, e, k, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f == c {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(d+584)))
	if h != 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[177]))
	if i != 0 {
		b = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	if j&1 != 0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if e == 0 {
		b = 1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+332)))
	b = base.B2i32(k == 0)
a:
	return b
c:
	g = *(*int32)(unsafe.Add(a, uint32(d+24)))
	if g != 1 {
		b = c
		goto a
	}
	goto b
	goto b
}
func Fn5663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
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
	q = Fn5502(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn5664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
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
	q = Fn5502(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[8]))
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
	A = Fn5502(m, k)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	j = Fn10996(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	if z == 0 {
		goto n
	}
	goto j
l:
	f = 0
	I = m.G0
	n = I - 16
	m.G0 = n
	t = *(*int32)(unsafe.Add(a, _consts[8]))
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
	L = Fn5502(m, p)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	o = Fn10996(m)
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	if K == 0 {
		goto v
	}
	goto r
t:
	v = 4
	goto u
}
func Fn5666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[8]))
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
	A = Fn5502(m, j)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	u = *(*int32)(unsafe.Add(a, _consts[8]))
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
	K = Fn5502(m, p)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	i = Fn10996(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	o = Fn10996(m)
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
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn5668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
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
	q = Fn5502(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn5669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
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
	q = Fn5502(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5687(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	a = l0 + 16
	b = int32(*(*uint16)(unsafe.Add(c, uint32(a))))
	d = b & 65527
	*(*uint16)(unsafe.Add(c, uint32(a))) = uint16(d)
	return b << 28 >> 31 & 6
}
func Fn5689(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	a = l0 + 16
	b = int32(*(*uint16)(unsafe.Add(c, uint32(a))))
	d = b | 8
	*(*uint16)(unsafe.Add(c, uint32(a))) = uint16(d)
	return b << 28 >> 31 & 6
}
func Fn5706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[179])) = l1
	*(*int32)(unsafe.Add(a, _consts[180])) = l0
	return
}
func Fn5721(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12593(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn5725(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn12590(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn5726(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12590(m, b)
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
func Fn5736(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16908978, 19359472)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn5740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == 0 {
		e = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	} else {
	}
	f = *(*int32)(unsafe.Add(a, _consts[181]))
	m.G0 = b + 16
	return f
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, c, d, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	if h == 0 {
		i = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	} else {
	}
	c = l2 & -3
	d = 0
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(base.B2i32(c != d))
	if c != 0 {
		e = 6
	} else {
		e = d
	}
	if l2&1 != 0 {
		f = l2
	} else {
		f = e
	}
	*(*int32)(unsafe.Add(a, _consts[181])) = f
	m.G0 = b + 16
	return l2
}
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, g, c, h, e, d int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(f+16)))
	c = *(*int32)(unsafe.Add(a, uint32(g-12)))
	if c == b {
		d = b
	} else {
		if c&3 != 0 {
			d = b
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if h&31 == 8 {
				e = 6
			} else {
				e = 0
			}
			d = e
		}
	}
	return d
}
func Fn5750(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, g, a, d, h, i, e, b int32
	f = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(c, uint32(f+16)))
	a = *(*int32)(unsafe.Add(c, uint32(g-12)))
	if a&255 == 14 {
		b = 0
	} else {
		d = 6
		if a == 0 {
			b = d
		} else {
			if a&3 != 0 {
				b = d
			} else {
				h = *(*int32)(unsafe.Add(c, uint32(a)))
				if h&31 == 20 {
					b = 0
				} else {
					i = *(*int32)(unsafe.Add(c, uint32(a)))
					if i&31 != 8 {
						e = 6
					} else {
						e = 0
					}
					b = e
				}
			}
		}
	}
	return b
}
func Fn5773(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn5778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, h, i, c, d, j, e, k, f, l int32
	var n int64
	b = l0 + 28
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = g | 16
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	n = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = base.I32_wrap_i64(int64(uint64(n*base.I64_extend_i32_u(l1-i)) >> 48))
	d = l0 + int32(uint32(c)>>3)&8188 + 1340
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(j) | int64(e<<(uint(c)%32)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = k + 512
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + e
	return
}
func Fn5801(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, d, h, e, i, f, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l0&-65536)))
	k = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = base.I32_wrap_i64(int64(uint64(k*base.I64_extend_i32_u(l0-g)) >> 48))
	d = b + int32(uint32(c)>>3)&8188 + 572
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(h) | int64(e<<(uint(c)%32)))
	i = *(*int32)(unsafe.Add(a, uint32(b+36)))
	f = i + 804
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j + e
	return
}
func Fn5802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, g, c, d, h, e, i, f, j int32
	var k int64
	b = *(*int32)(unsafe.Add(a, uint32(l1&-65536)))
	k = *(*int64)(unsafe.Add(a, uint32(b+8)))
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	c = base.I32_wrap_i64(int64(uint64(k*base.I64_extend_i32_u(l1-g)) >> 48))
	d = l0 + int32(uint32(c)>>3)&8188 + 572
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(int64(h) | int64(e<<(uint(c)%32)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = i + 804
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j + e
	return
}
func Fn5809(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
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
	q = Fn5502(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5810(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		Fn9899(m, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	if l1 == 0 {
		m.StepsLeft = a - 1
		Fn5720(m, l0, 80)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn5822(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	if b&3 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&31 != 30 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if g == l1 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if h&128 == 0 {
		c = b
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = i
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
a:
	return 0
}
func Fn5829(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+396)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+308)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+220)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return b + (c + (d + (e + f)))
}
func Fn5830(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+400)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+312)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+224)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	return b + (c + (d + (e + f)))
}
func Fn5832(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn5833(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	var t int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto a
	}
	d = c
b:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto c
	}
d:
	o = m.G1
	if o == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return 0
a:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto b
c:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto f
	}
	goto d
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5851(m *base.Module, l0 float64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g := m.M
	var h, b, c int32
	var d, e float64
	var f int64
	h = m.G0
	b = h - 16
	m.G0 = b
	d = float64(0)
	if base.F64_eq(l0, d) != 0 {
		e = d
	} else {
		e = l0
	}
	*(*float64)(unsafe.Add(g, uint32(b)+8)) = e
	c = 8
	m.StepsLeft = a - 1
	f = Fn8425(m, 20117016, b+c, c)
	g = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	m.StepsLeft = a
	return base.I32_wrap_i64(int64(uint64(f)>>32) ^ f)
}
func Fn5905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 2
}
func Fn5917(m *base.Module, l0 int32) int32 {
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
func Fn5918(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&32768 == 0 {
		return int32(uint32(a)>>16) & 15
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	return c
}
func Fn5919(m *base.Module, l0 int32) int32 {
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
func Fn5930(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 7 >> 31 & 6
}
func Fn5931(m *base.Module, l0 int32) int32 {
	c := m.M
	var o, a, p int32
	var d, f, b, g, h, e, i, j, k, l, n, q, r int64
	o = m.G0
	a = o - 16
	m.G0 = a
	p = *(*int32)(unsafe.Add(c, _consts[183]))
	d = base.I64_extend_i32_u(p+l0) + 2198850233
	f = 0
	b = 32
	g = 772520036
	h = int64(uint64(d) >> (uint(b) % 64))
	e = 4294967295
	i = 3924458997
	j = d & e
	k = i * j
	l = int64(uint64(k)>>(uint(b)%64)) + i*h
	n = j*g + l&e
	*(*int64)(unsafe.Add(c, uint32(a)+8)) = d*f + f + g*h + int64(uint64(l)>>(uint(b)%64)) + int64(uint64(n)>>(uint(b)%64))
	*(*int64)(unsafe.Add(c, uint32(a))) = k&e | n<<(uint(b)%64)
	q = *(*int64)(unsafe.Add(c, uint32(a)))
	r = *(*int64)(unsafe.Add(c, uint32(a)+8))
	m.G0 = a + 16
	return base.I32_wrap_i64(q ^ r)
}
func Fn5937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn5946(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[184]))
	return a
}
func Fn5954(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn5963(m *base.Module, l0 int32) int32 {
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
func Fn5998(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn6024(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = l1
	return 1
}
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = 2
	if l1 == a {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn6079(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16858225, 19359968)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn6089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn6095(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0&1 != 0 {
		return int32(uint32(l0) >> 17)
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn6096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b != 10 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		d = *(*int32)(unsafe.Add(a, uint32(c+12)))
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = d
	} else {
	}
	return base.B2i32(b != 10)
}
func Fn6100(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, d, g, e, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if c == d {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c+8)))
			e = c + 4
			h = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int64)(unsafe.Add(a, uint32(e))) = 0
			m.StepsLeft = b - 1
			Fn5720(m, h, g)
			a = m.M
			b = m.StepsLeft
		}
	}
	m.StepsLeft = b
	return
}
func Fn6109(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	return
}
func Fn6114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn6119(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[141]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn6121(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16787442, 19360144)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn6153(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[185]))
	if uint32(t) <= uint32(c) {
		j = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[186]))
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
	B = Fn9868(m, l0)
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
func Fn6162(m *base.Module, l0 int32) {
	return
}
func Fn6163(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn6249(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn6272(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g int32
	_ = c
	c = 20112884
	d = *(*int32)(unsafe.Add(a, _consts[187]))
	b = 20
	e = *(*int32)(unsafe.Add(a, uint32(d+b)))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = l0
	f = *(*int32)(unsafe.Add(a, _consts[187]))
	g = *(*int32)(unsafe.Add(a, uint32(f+b)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = l0
	return
}
func Fn6282(m *base.Module) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[187]))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn6312(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, d, r, c, s, t, u, v, j, w, x, f, y, k, z, g int32
	var A, B, l, e, C, D, n, E, F, o, p, h, G, H, i int32
	q = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[141]))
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
func Fn6326(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, j, d, e, k, l, n, f, g, o, p, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, _consts[188])) = l0
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if f == 0 {
		goto e
	}
	h = f
f:
	*(*int32)(unsafe.Add(a, uint32(h+300))) = l0
	goto c
a:
	m.StepsLeft = b - 1
	d = Fn10996(m)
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
	g = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	o = *(*int32)(unsafe.Add(a, uint32(g+28)))
	p = *(*int32)(unsafe.Add(a, uint32(o+12)))
	h = p
	goto f
}
func Fn6378(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+16)))
	return c
}
func Fn6401(m *base.Module, l0 int32) int32 {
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
func Fn6408(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(b, uint32(c+12)))
	a = 1
	return d<<(uint(a)%32) | a
}
func Fn6415(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c+20)))
	e = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = 1
	return e<<(uint(b)%32) | b
}
func Fn6420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b+20)))
	d = *(*int32)(unsafe.Add(a, uint32(c+16)))
	return d
}
func Fn6424(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn6493(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn6608(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, g, e, f, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c&512 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d == 0 {
		} else {
			if c&2 != 0 {
				m.StepsLeft = b - 1
				Fn12593(m, d)
				a = m.M
				b = m.StepsLeft
				g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				e = g
			} else {
				e = c
			}
			if e&4 == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)))
				h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
				i = *(*int32)(unsafe.Add(a, uint32(f-8)))
				if h != i {
					*(*int32)(unsafe.Add(a, _consts[119])) = 28
				} else {
					m.StepsLeft = b - 1
					Fn12592(m, f-24)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = 0
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 8589934592
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6609(m *base.Module, l0 int32) int32 {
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
func Fn6610(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, d, p, g, q, h, l, i, n, r, e, s, j, t, u, k int32
	var c, v, w, x, y, z, o int32
	f = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 2 {
		goto b
	}
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if p&31 == 5 {
		goto b
	}
c:
	g = 0
	q = m.G0
	h = q - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	if l == g {
		goto g
	}
	e = l
h:
	if e != 0 {
		goto i
	}
d:
	j = e
e:
	m.StepsLeft = b - 1
	t = Fn5502(m, j)
	a = m.M
	b = m.StepsLeft
	k = t
j:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if v == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	x = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if x == k {
		goto f
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+16))))
	if y&128 == 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&31 != 30 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if o == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
a:
	m.G0 = h + 16
b:
	m.StepsLeft = b
	return
k:
	u = *(*int32)(unsafe.Add(a, uint32(e+328)))
	k = u
	goto j
g:
	m.StepsLeft = b - 1
	i = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i
	if i == 0 {
		j = g
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if n == 0 {
		j = g
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = r
	goto h
i:
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	if s == 0 {
		goto k
	}
	goto d
	goto d
}
func Fn6611(m *base.Module, l0 int32) int32 {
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
func Fn6612(m *base.Module, l0 int32) {
	return
}
func Fn6650(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 5 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[189])))
		a = b
	} else {
		a = -1
	}
	return a
}
func Fn6676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var c, e, k, l, n, f, h, o, g, i, p, j, d int32
	c = 0
	if l1 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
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
	if l0 != p {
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
func Fn6686(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		return c & 31
	}
a:
	a = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(a) <= 5)&(int32(base.Ui32(int32(43))>>(uint(a)%32))&1) != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[190])))
		return d
	}
	return l0&1 | 20
}
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2+l1<<2))) = l0
	return 0
}
func Fn6698(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(b, _consts[62]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto f
	}
	c = i
g:
	if c == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[10]))
	if p != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, r, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn6777(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return 4
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(b&-2+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = c - (d + e)
	return 0
}
func Fn6795(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn6895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var n, f, o, p, g, c, d, h, q, r, i, e, j, k, l int32
	n = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	if l2 == n {
		goto b
	}
	l = 0
c:
	m.StepsLeft = a
	return l
b:
	f = l0 + 16
	o = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1)))
	if o&32 != 0 {
		goto d
	}
	g = f
e:
	if l2 != 0 {
		goto f
	}
a:
	k = 0
g:
	l = base.B2i32(k == 0)
	goto c
d:
	p = *(*int32)(unsafe.Add(b, uint32(f)))
	g = p
	goto e
f:
	c = g
	d = l1
	h = l2
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = q - r
	if i != 0 {
		k = i
		goto g
	}
	e = 1
	j = h - e
	if j != 0 {
		c = c + e
		d = d + e
		h = j
		goto h
	}
	goto a
	goto a
}
func Fn6897(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, c, j, e, k, h, d, l, f, n, i int32
	g = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(c+20)))
		e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		if 5 <= uint32(e) {
			k = *(*int32)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[63])))
			h = k << 2
		} else {
			h = 0
		}
		m.StepsLeft = b - 1
		Fn5720(m, j, int32(int64(h)+int64(int32(12)<<(uint(e)%32))))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn5720(m, c, 24)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(d+20)))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		if 5 <= uint32(f) {
			n = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[63])))
			i = n << 2
		} else {
			i = 0
		}
		m.StepsLeft = b - 1
		Fn5720(m, l, int32(int64(i)+int64(int32(12)<<(uint(f)%32))))
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn5720(m, d, 24)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn6898(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, j, f, c, g, d, k, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 0 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
		if 5 <= uint32(b) {
			j = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[63])))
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
			k = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[63])))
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
func Fn6933(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 72)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn6934(m *base.Module, l0 int32) int32 {
	return 72
}
func Fn6976(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, c, g, j, h, d, i, k, e, l int32
	if l0 != 0 {
		f = *(*int32)(unsafe.Add(b, uint32(l0+40)))
		if f != 0 {
			c = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = *(*int32)(unsafe.Add(b, uint32(c)))
				j = *(*int32)(unsafe.Add(b, uint32(c+8)))
				m.StepsLeft = a - 1
				Fn5720(m, c, j+12)
				b = m.M
				a = m.StepsLeft
				if g != 0 {
					c = g
					continue
				}
				break
				break
			}
		} else {
		}
		h = *(*int32)(unsafe.Add(b, uint32(l0+48)))
		if h != 0 {
			d = h
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				i = *(*int32)(unsafe.Add(b, uint32(d)))
				k = *(*int32)(unsafe.Add(b, uint32(d+8)))
				m.StepsLeft = a - 1
				Fn5720(m, d, k+12)
				b = m.M
				a = m.StepsLeft
				if i != 0 {
					d = i
					continue
				}
				break
				break
			}
		} else {
		}
		e = *(*int32)(unsafe.Add(b, uint32(l0+104)))
		if e != 0 {
			l = *(*int32)(unsafe.Add(b, uint32(e+12)))
			m.StepsLeft = a - 1
			Fn5623(m, l)
			b = m.M
			a = m.StepsLeft
			m.StepsLeft = a - 1
			Fn5623(m, e)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		m.StepsLeft = a - 1
		Fn5720(m, l0, 120)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn6985(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	switch d & 31 {
	case 0, 3:
		goto c
	default:
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h & -33554433
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if e != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+80)))
	if c != 0 {
		goto d
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g | 33554432
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f != 2 {
		goto a
	}
	goto b
	goto b
}
func Fn6988(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, d, p, q, r, g, s, h, t, u, v, i, e, j, w int32
	var x, y, k, z, l, n, A, c, o, B, C, D, E int32
	var F, G int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 0 {
		goto b
	}
	f = 1
	if b == 0 {
		c = f
		goto a
	}
	if b&3 != 0 {
		c = f
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if q == l1 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if r&128 == 0 {
		c = f
		goto a
	}
c:
	g = 0
	F = *(*int64)(unsafe.Add(a, uint32(d+8)))
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	h = base.I32_wrap_i64(int64(uint64(F*base.I64_extend_i32_u(b-s)) >> 48))
	t = *(*int32)(unsafe.Add(a, uint32(d+int32(uint32(h)>>3)&8188+316)))
	if int32(uint32(t)>>(uint(h)%32))&1 == g {
		c = g
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+776))))
	if u != 1 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if v&32 != 0 {
		c = 1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	e = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	j = e + 28
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = w | 2
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(x)
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+776))) = uint8(y)
	k = 1
	G = *(*int64)(unsafe.Add(a, uint32(e+8)))
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = base.I32_wrap_i64(int64(uint64(G*base.I64_extend_i32_u(i-z)) >> 48))
	n = e + int32(uint32(l)>>3)&8188 + 1084
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = int32(int64(A) | int64(k<<(uint(l)%32)))
	c = k
a:
	o = c
e:
	if o == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	if D&2 != 0 {
		goto g
	}
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E & -513
g:
	return
d:
	o = 1
	goto e
f:
	B = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = B
	goto b
}
func Fn7006(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, _consts[192])))
	return base.I32_extend16_s(a<<8) >> 14
}
func Fn7028(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, a, c, g, d, h, e int32
	f = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	a = *(*int32)(unsafe.Add(b, uint32(f+28)))
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto a
	}
	if a&3 != 0 {
		goto a
	}
	if c&31 == 5 {
		e = a
		goto b
	}
a:
	if c&8192 != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(b, uint32(a+20)))
	d = g
d:
	h = *(*int32)(unsafe.Add(b, uint32(d)))
	e = h
b:
	return e
c:
	d = a + 12
	goto d
}
func Fn7029(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, g, a, e, h, f, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+84))))
	if g&64 != 0 {
		c = 2
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(d+28)))
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto b
	}
	if a&3 != 0 {
		goto b
	}
	if e&31 == 5 {
		c = a
		goto a
	}
b:
	if e&8192 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(a+20)))
	f = h
d:
	i = *(*int32)(unsafe.Add(b, uint32(f+4)))
	c = i
a:
	return c
c:
	f = a + 12
	goto d
}
func Fn7030(m *base.Module, l0 int32) int32 {
	b := m.M
	var d, g, a, e, h, f, i, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d+84))))
	if g&64 != 0 {
		c = 2
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(d+28)))
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if a == 0 {
		goto b
	}
	if a&3 != 0 {
		goto b
	}
	if e&31 == 5 {
		c = a
		goto a
	}
b:
	if e&8192 != 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(b, uint32(a+20)))
	f = h
d:
	i = *(*int32)(unsafe.Add(b, uint32(f+4)))
	c = i
a:
	return base.B2i32(c == 2)
c:
	f = a + 12
	goto d
}
func Fn7031(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	return c
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn7054(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[193]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[63])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5720(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7062(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, l, n, d, e, o, p, q, r, s int32
	var t int32
	c = 0
	f = m.G1
	g = m.G1
	if g == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(f == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = n
	goto c
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5646(m, 3374, e)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int32
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&3 != 0 {
				} else {
					e = *(*int32)(unsafe.Add(d, uint32(a)))
					if e&389151 != 307226 {
					} else {
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 4901
					}
				}
			}
			c = a + l2
			if l1 != c {
				a = c
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn7064(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, l, n, d, e, o, p, q, r, s int32
	var t int32
	c = 0
	f = m.G1
	g = m.G1
	if g == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(f == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t + 4
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = n
	goto c
d:
	e = 0
	m.StepsLeft = b - 1
	Fn5646(m, 3375, e)
	a = m.M
	b = m.StepsLeft
	o = m.G1
	if o == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int32
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&3 != 0 {
				} else {
					e = *(*int32)(unsafe.Add(d, uint32(a)))
					if e&651295 != 569370 {
					} else {
						*(*int32)(unsafe.Add(d, uint32(a+12))) = 4901
					}
				}
			}
			c = a + l2
			if l1 != c {
				a = c
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = b
	return 0
}
func Fn7101(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[141]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn7105(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 20306000
	c = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	return c
}
func Fn7119(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b, h, e, i, j, d, k, f, l int32
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if g == 0 {
		b = *(*int32)(unsafe.Add(a, _consts[62]))
		h = *(*int32)(unsafe.Add(a, uint32(b+184)))
		e = *(*int32)(unsafe.Add(a, uint32(b+44)))
		if h != e {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b+188)))
			j = *(*int32)(unsafe.Add(a, uint32(b+48)))
			if i != j {
			} else {
				m.StepsLeft = c - 1
				Fn9966(m, b, e)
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
			Fn9948(m, b+40)
			a = m.M
			c = m.StepsLeft
		} else {
		}
	} else {
	}
	m.StepsLeft = c
	return 2
}
func Fn7134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	return 0
}
func Fn7136(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c, f int32
	d = l0
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint8)(unsafe.Add(a, uint32(f+260))) = uint8(d)
	m.G0 = b + 16
	return
}
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			Fn5720(m, l1, c<<2+8)
			b = m.M
			a = m.StepsLeft
		}
	}
	m.StepsLeft = a
	return 2
}
func Fn7169(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16852900, 19367360)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7181(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		return c & 31
	}
a:
	a = base.I32_rotl(l0, int32(31))
	if base.B2i32(uint32(a) <= 5)&(int32(base.Ui32(int32(43))>>(uint(a)%32))&1) != 0 {
		d = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[195])))
		return d
	}
	return l0&1 | 20
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5720(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn7186(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c, e int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[63])))
		c = d << 2
	} else {
		c = 0
	}
	e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return int32(int64(int32(12)<<(uint(a)%32))+int64(c)) + 24 + e<<4
}
func Fn7196(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn7215(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, i, c, q, d, r, j, e, s, f, t, k, g, u int32
	var h, v, l, n int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+124))))
	if o == 1 {
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
		if 5 <= uint32(b) {
			p = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[63])))
			i = p << 2
		} else {
			i = 0
		}
		c = int32(int64(i) + int64(int32(12)<<(uint(b)%32)))
	} else {
		c = 0
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+125))))
	if q == 1 {
		d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+48))))
		if 5 <= uint32(d) {
			r = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[63])))
			j = r << 2
		} else {
			j = 0
		}
		e = int32(int64(j)+int64(int32(12)<<(uint(d)%32))) + c
	} else {
		e = c
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+126))))
	if s == 1 {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72))))
		if 5 <= uint32(f) {
			t = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[63])))
			k = t << 2
		} else {
			k = 0
		}
		g = int32(int64(k)+int64(int32(12)<<(uint(f)%32))) + e
	} else {
		g = e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+127))))
	if u == 1 {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+100))))
		if 5 <= uint32(h) {
			v = *(*int32)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[63])))
			l = v << 2
		} else {
			l = 0
		}
		n = int32(int64(l)+int64(int32(12)<<(uint(h)%32))) + g
	} else {
		n = g
	}
	return n
}
func Fn7271(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn7249(m)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7274(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, d, k, g, l, h, i, n, o, e, p, f, q, j int32
	c = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if uint32(d) < 5 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c+20)))
		g = int32(int64(k) + int64(int32(12)<<(uint(d)%32)))
		if g == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[63])))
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
	e = *(*int32)(unsafe.Add(a, _consts[196]))
	p = *(*int32)(unsafe.Add(a, uint32(e+20)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 5 <= uint32(f) {
		q = *(*int32)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[63])))
		j = q << 2
	} else {
		j = 0
	}
	m.StepsLeft = b - 1
	Fn5720(m, p, int32(int64(j)+int64(int32(12)<<(uint(f)%32))))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, e, 24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[196])) = 0
	m.StepsLeft = b
	return
}
func Fn7276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, c int32
	var b int64
	d = l4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = b
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(l0+12))) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = b
	return c
}
func Fn7279(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 111 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[197])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn7284(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn7286(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, e, k, h, f, g, i, l, c, n, o, d, p int32
	m.StepsLeft = a - 1
	Fn7287(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.G0
	e = j - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	a = c&-32513 | l1<<8&32512
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn7305(m *base.Module, l0 int32) int32 {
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
func Fn7319(m *base.Module, l0 float64, l1 float64) int32 {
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
func Fn7324(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, f, d, e, b int32
	var g, h float64
	a = 0
	if l1 == a {
		b = a
	} else {
		if l1&3 != 0 {
			b = a
		} else {
			f = *(*int32)(unsafe.Add(c, uint32(l1)))
			if f&31 != 4 {
				b = a
			} else {
				d = 12
				g = *(*float64)(unsafe.Add(c, uint32(l0+d)))
				h = *(*float64)(unsafe.Add(c, uint32(l1+d)))
				if base.F64_eq(g, h) != 0 {
					e = 6
				} else {
					e = 0
				}
				b = e
			}
		}
	}
	return b
}
func Fn7326(m *base.Module, l0 int32) int32 {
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
func Fn7327(m *base.Module, l0 int32) int32 {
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
func Fn7356(m *base.Module, l0 int32) int32 {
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
func Fn7390(m *base.Module, l0 int32) int32 {
	var a int32
	a = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(l0)))
	return a - base.B2i32(uint32(l0) < uint32(a*a))
}
func Fn7391(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	var b, f, g, h, d int32
	var e, i, j, k, c, l int64
	if 9007199254740992 <= uint64(l0) {
		b = 1
		f = base.I32_wrap_i64(base.I64_clz(l0))
		g = int32(int64(b<<(uint(int32(uint32(f)>>(uint(b)%32))^31)%32)) | int64(base.I32_wrap_i64(int64(uint64(l0)>>(uint(base.I64_extend_i32_u(int32(uint32(64-f)>>(uint(b)%32))+b))%64)))))
		e = base.I64_extend_i32_u(g)
		i = base.I64_div_u_s(l0, e)
		if uint64(i) < uint64(e) {
			j = e
			k = i
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				c = int64(uint64(j+k) >> 1)
				l = base.I64_div_u_s(l0, c)
				if uint64(l) < uint64(c) {
					j = c
					k = l
					continue
				}
				break
				break
			}
			h = base.I32_wrap_i64(c)
		} else {
			h = g
		}
		m.StepsLeft = a
		return h
	}
	d = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i64_u(l0)))
	m.StepsLeft = a
	return d - base.B2i32(uint64(l0) < uint64(base.I64_extend_i32_u(d*d)))
}
func Fn7397(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 1
	} else {
		a = 2
	}
	return a
}
func Fn7440(m *base.Module, l0 int32) int32 {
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
	i = Fn8427(m, b+h, h)
	d = m.M
	a = m.StepsLeft
	m.G0 = b + 16
	c = 1
	m.StepsLeft = a
	return (int32(uint32(i)>>(uint(c)%32))&1073741824|i&1073741823)<<(uint(c)%32) | c
}
func Fn7445(m *base.Module, l0 int32) int32 {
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
func Fn7457(m *base.Module, l0 int32) float64 {
	b := m.M
	var a float64
	a = *(*float64)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn7459(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16908880, 19368384)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7464(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7465(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7469(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7479(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7480(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7481(m *base.Module, l0 int32) int32 {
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
	b = Fn9868(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7485(m *base.Module, l0 int32) int32 {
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
func Fn7489(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l0 == l1 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7490(m *base.Module, l0 int32) int32 {
	var a int32
	if l0&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	if l2&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7493(m *base.Module, l0 int32) int32 {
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
func Fn7495(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 3
}
func Fn7518(m *base.Module, l0 int32) int32 {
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
func Fn7519(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[198]))
	return a
}
func Fn7520(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[199]))
	return a
}
func Fn7521(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[200]))
	return a
}
func Fn7522(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn7529(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, d, f, g, b int32
	c = 2
	e = *(*int32)(unsafe.Add(a, _consts[201]))
	if l0 == e {
		b = c
	} else {
		d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+88))))
		if d == 0 {
			b = c
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0+52)))
			g = *(*int32)(unsafe.Add(a, uint32(f+d<<2-4)))
			b = g
		}
	}
	return b
}
func Fn7569(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7570(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7574(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn7577(m *base.Module, l0 int32) int32 {
	return 2
}
func Fn7588(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn7589(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn7590(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn7591(m *base.Module, l0 int32) int32 {
	return 6
}
func Fn7609(m *base.Module, l0 int32) int32 {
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
func Fn7613(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn7614(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if l1&-3 != 0 {
		a = 0
	} else {
		a = 6
	}
	return a
}
func Fn7618(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16851184, 19368784)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7621(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7629(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16803160, 19368944)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7630(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16797602, 19368960)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7641(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16855922, 19369312)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7647(m *base.Module, l0 int32) {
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
		Fn5720(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7648(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a << 2
}
func Fn7651(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16845136, 19369968)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn7668(m *base.Module, l0 int32, l1 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	if t != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn12592(m, e)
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
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	if z != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn12592(m, l1)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	goto f
g:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == 0 {
		goto i
	}
	c = o
j:
	if c == 0 {
		f = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	if v != 0 {
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn5620(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn5502(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	m.StepsLeft = b - 1
	i = Fn10996(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == 0 {
		goto k
	}
	d = q
l:
	if d == 0 {
		g = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	if B != 0 {
		g = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5620(m, C, l1)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn5502(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, D, l1)
	a = m.M
	b = m.StepsLeft
	goto d
k:
	m.StepsLeft = b - 1
	l = Fn10996(m)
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
func Fn7765(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l0 == 0 {
	} else {
		a = *(*int32)(unsafe.Add(b, uint32(l0)))
		switch int32(uint32(a)>>8)&127 - 19 {
		case 0, 2:
			*(*int32)(unsafe.Add(b, uint32(l0))) = a&32767 | l1<<15
		default:
		}
	}
	return
}
func Fn7793(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, ag, c, ah, s, L, t, u, N, O, P, v, k, w, l, Q int32
	var ai, x, aj, ak, e, n, f, R, al, y, S, am, T, U, V, an int32
	var o, W, ao, X, z, ap, g, p, d, A, B, C, aq, ar, h, q int32
	var i, Y, as, D, Z, at, aa, ab, au, r, ac, av, ad, E, F, aw int32
	var G, ax, ae, af, ay, az, H, aA, j, I, J, aB int32
	K = 0
	ag = m.G0
	c = ag - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if l1 == K {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch int32(uint32(ah)>>8)&127 - 25 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
a:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if J == 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aB | -2147483648
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	A = c + 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	C = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if 2 <= uint32(C) {
		goto o
	}
	ae = C
p:
	af = 0
	if ae != 1 {
		j = af
		goto b
	}
	if uint32(d) < 3904 {
		goto g
	}
	if d&14 != 0 {
		goto g
	}
	if 4294967285 < uint32(int32(uint32(d)>>4)-253) {
		j = af
		goto b
	}
g:
	ay = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	m.StepsLeft = b - 1
	az = Fn6675(m, d, ay)
	a = m.M
	b = m.StepsLeft
	I = az
h:
	if I == 0 {
		goto a
	}
	goto f
m:
	s = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	L = c + 12
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	O = *(*int32)(unsafe.Add(a, uint32(u+8)))
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if P == t {
		goto q
	}
	v = N
	k = O
	w = P
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if 2 <= uint32(l) {
		goto s
	}
	if l != 1 {
		e = v
		n = k
		f = w
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+236)))
	m.StepsLeft = b - 1
	ak = Fn6676(m, s, aj)
	a = m.M
	b = m.StepsLeft
	p = ak
e:
	if p != 0 {
		goto f
	}
	goto a
d:
	if uint32(e) < 2 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if R <= 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	y = al
	S = R
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if s == am {
		goto u
	}
	T = S - 1
	if T != 0 {
		y = y + 4
		S = T
		goto t
	}
i:
	U = 0
	if uint32(f) < 2 {
		g = U
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if V <= 0 {
		g = U
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	o = 0
	W = V
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o+an)))
	if ao == s {
		goto w
	}
	X = W - 1
	if X != 0 {
		o = o + 4
		W = X
		goto v
	}
	p = 0
	goto e
q:
	e = N
	n = O
	f = t
	goto d
s:
	Q = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if k != 0 {
		goto x
	}
	x = 0
y:
	if l != 0 {
		v = Q
		k = x
		w = l
		goto r
	}
	e = Q
	n = x
	f = t
	goto d
x:
	ai = *(*int32)(unsafe.Add(a, uint32(k+12)))
	x = ai
	goto y
u:
	p = 1
	goto e
c:
	p = g
	goto e
w:
	z = 1
	if L == 0 {
		g = z
		goto c
	}
	if n == 0 {
		g = z
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ap + o
	g = z
	goto c
b:
	I = j
	goto h
z:
	H = 1
	if A == 0 {
		j = H
		goto b
	}
	if h == 0 {
		j = H
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + r
	j = H
	goto b
o:
	aq = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ar = *(*int32)(unsafe.Add(a, uint32(B)))
	h = aq
	q = C
	i = ar
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) < 2 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if Y <= 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	D = as
	Z = Y
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if d == at {
		goto C
	}
	aa = Z - 1
	if aa != 0 {
		D = D + 4
		Z = aa
		goto B
	}
j:
	ab = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if 0 < ab {
		goto D
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(q+12)))
	F = 0
	if A == F {
		G = F
		goto l
	}
	if h == 0 {
		G = F
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(h+12)))
	G = aw
l:
	ax = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if 1 < uint32(E) {
		h = G
		q = E
		i = ax
		goto A
	}
	ae = E
	goto p
C:
	I = 1
	goto h
D:
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 0
	ac = ab
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(r+au)))
	if av == d {
		goto z
	}
	ad = ac - 1
	if ad != 0 {
		r = r + 4
		ac = ad
		goto E
	}
	goto k
	goto k
}
func Fn7802(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, i, j, a int32
	c = 0
	d = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if d != 0 {
		a = c
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		if e != 0 {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(l0+20)))
			if f != 0 {
				a = c
			} else {
				g = *(*int32)(unsafe.Add(b, uint32(l0+36)))
				if g != 0 {
					a = c
				} else {
					h = *(*int32)(unsafe.Add(b, uint32(l0+24)))
					if h != 0 {
						a = c
					} else {
						i = *(*int32)(unsafe.Add(b, uint32(l0+28)))
						if i != 0 {
							a = c
						} else {
							j = *(*int32)(unsafe.Add(b, uint32(l0+32)))
							a = base.B2i32(j == 0)
						}
					}
				}
			}
		}
	}
	return a
}
func Fn7815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, d, e, k, l, f, g, n, h, o, i int32
	var p int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if b != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b+28)))
		c = j
	} else {
		c = l0
	}
	d = 28
	e = l0 + d
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k + l
	f = 32
	*(*int32)(unsafe.Add(a, uint32(c+f))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	if g != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(g+28)))
		h = n
	} else {
		h = l1
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	*(*int32)(unsafe.Add(a, uint32(o+28))) = h
	i = 12
	p = *(*int64)(unsafe.Add(a, uint32(l1+i)))
	*(*int64)(unsafe.Add(a, uint32(l0+i))) = p
	return l0
}
func Fn7839(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	c := m.M
	var a, g, h, i, f, d, e int32
	if l0 != 0 {
		goto c
	}
d:
	e = 0
a:
	m.StepsLeft = b
	return e
c:
	a = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(c, uint32(a)))
	switch int32(uint32(g)>>8)&127 - 1 {
	case 0:
		goto f
	default:
		e = a
		goto a
	case 17:
		goto g
	}
h:
	goto d
b:
	if d != 0 {
		a = d
		goto e
	}
	goto h
g:
	f = *(*int32)(unsafe.Add(c, uint32(a+24)))
	if f == 0 {
		e = a
		goto a
	}
	d = f
	goto b
f:
	h = *(*int32)(unsafe.Add(c, uint32(a+28)))
	i = *(*int32)(unsafe.Add(c, uint32(h+24)))
	d = i
	goto b
}
func Fn7842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	c = d - e
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = c
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = c
	return l1
}
func Fn7855(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	switch int32(uint32(b)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		a = 1
	default:
		a = 0
	}
	return a
}
func Fn7877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, h, e, f, g, i int32
	b = 8
	c = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	*(*int32)(unsafe.Add(a, uint32(l2+b))) = c
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	d = 12
	h = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	e = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	*(*int32)(unsafe.Add(a, uint32(l2+d))) = h + (f + g)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+17))))
	*(*int32)(unsafe.Add(a, uint32(l2+e))) = f - (g + int32(uint32(i)>>5)&1) - 2
	return l2
}
func Fn7878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = d - c
	e = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = e - c
	return l1
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var a, e, b, c, f int32
	a = l0 + 256
	e = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	b = 2
	c = 1
	f = e&240 | (l4<<3&8 | (l3<<(uint(b)%32)&4 | (l2<<(uint(c)%32)&b | l1&c)))
	*(*uint8)(unsafe.Add(d, uint32(a))) = uint8(f)
	return
}
func Fn7888(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var l, e, f, c, g, h, i, n, d, j, k int32
	l = *(*int32)(unsafe.Add(b, uint32(l0+108)))
	e = l + 280
	f = *(*int32)(unsafe.Add(b, uint32(l0+128)))
	if f != 0 {
		c = f
		g = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = g + 32
			i = *(*int32)(unsafe.Add(b, uint32(c+4)))
			if i != 0 {
				n = *(*int32)(unsafe.Add(b, uint32(i+8)))
				d = n<<2 + h
			} else {
				d = h
			}
			j = *(*int32)(unsafe.Add(b, uint32(c+12)))
			if j != 0 {
				c = j
				g = d
				continue
			}
			break
			break
		}
		k = d
	} else {
		k = e
	}
	m.StepsLeft = a
	return k
}
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7893(m *base.Module, l0 int32) {
	b := m.M
	var a, c, d int32
	a = l0 + 256
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	d = c | 16
	*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(d)
	return
}
func Fn7895(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+156)))
	return a
}
func Fn7896(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint16)(unsafe.Add(b, uint32(l0+240))))
	return int32(uint32(a)>>7) & 1
}
func Fn7897(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, d int32
	a = l0 + 240
	c = int32(*(*uint16)(unsafe.Add(b, uint32(a))))
	d = c&65279 | l1<<8&256
	*(*uint16)(unsafe.Add(b, uint32(a))) = uint16(d)
	return l1
}
func Fn7901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, g, h, d, e, b, i, j, f, k int32
	if l1 == -1 {
	} else {
		c = l0 + 240
		g = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
		h = g & 65471
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(h)
		d = l0 + 40
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		b = e - 1
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		if uint32(b) <= uint32(i) {
		} else {
			j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
			if j != 10 {
			} else {
				f = e - 2
				k = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				if k != 13 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+40))) = f
				}
			}
		}
	}
	return
}
func Fn7911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var l, h, n, o, i, b, j, c, p, k, q, r, e, f, s, t int32
	var x, u, v, w, y, z, g int32
	l = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if l2 == l {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if n == 0 {
		goto d
	}
	o = 1
	i = h + o
	b = l1
	j = l2 - o
	c = n
e:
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
	if j == 0 {
		e = b
		f = c
		goto a
	}
	k = 1
	q = b + k
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if r != 0 {
		i = i + k
		b = q
		j = j - k
		c = r
		goto e
	}
	e = q
	f = 0
a:
	s = e
	t = f
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	u = t - x
g:
	if u != 0 {
		g = l
		goto b
	}
	v = 1
	w = l2 + h
	y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if uint32(y) <= uint32(w) {
		g = v
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	switch z {
	case 0, 4, 9, 10, 11, 12, 13, 26, 32:
		g = v
		goto b
	default:
	}
	g = 0
b:
	m.StepsLeft = d
	return g
c:
	u = 0
	goto g
d:
	s = l1
	t = 0
	goto f
}
func Fn7936(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 9 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	case 4:
		goto e
	default:
		a = 0
	case 23:
		goto f
	}
g:
	return a
d:
	a = 102
	goto g
e:
	return 114
c:
	return 118
a:
	return 116
b:
	return 110
f:
	return 115
}
func Fn7952(m *base.Module, l0 int32) int32 {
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
func Fn7954(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 19465792 {
		e = 6
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn7957(m *base.Module, l0 int32) int32 {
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
func Fn7959(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 28)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7960(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn7963(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32(l0-3904) < 144)
}
func Fn7989(m *base.Module, l0 int32) int32 {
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
	b = Fn9868(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn7992(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 19465920 {
		e = 6
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn8002(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn8016(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	if c == 3751 {
		d = *(*int32)(unsafe.Add(b, uint32(l0+12)))
		a = d
	} else {
		a = 0
	}
	return a
}
func Fn8028(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8091(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var d, g, h, e, c, f, i, j, k int32
	d = l0 + 20
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+16))))
	if g&1 == 0 {
		h = *(*int32)(unsafe.Add(b, uint32(d)))
		e = h
	} else {
		e = d
	}
	c = e
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		f = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
		if f != 3 {
			break
		}
		j = *(*int32)(unsafe.Add(b, uint32(c+4)))
		k = *(*int32)(unsafe.Add(b, uint32(j+20)))
		c = k
		continue
		break
	}
	if f == 2 {
		m.StepsLeft = a
		return 10
	}
	i = *(*int32)(unsafe.Add(b, uint32(c+4)))
	m.StepsLeft = a
	return i
}
func Fn8096(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn8103(m *base.Module) {
	a := m.M
	var d, b, c, e int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(e+144))) = 2
	m.G0 = b + 16
	return
}
func Fn8105(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = -1
	return 0
}
func Fn8110(m *base.Module) {
	return
}
func Fn8123(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	return b - c
}
func Fn8138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+144)))
	m.G0 = b + 16
	return f
}
func Fn8157(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+144)))
	m.G0 = b + 16
	return f
}
func Fn8180(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8188(m *base.Module, l0 int32) int32 {
	c := m.M
	var e, b, f, a, d, g, h int32
	e = *(*int32)(unsafe.Add(c, _consts[202]))
	if e < 0 {
		goto b
	}
	g = e
c:
	h = 1
	return g<<(uint(h)%32) | h
b:
	b = int32(*(*int16)(unsafe.Add(c, _consts[203])))
	if b != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(c, _consts[119])) = 28
	a = -1
a:
	if a < 0 {
		goto e
	}
	d = a
f:
	*(*int32)(unsafe.Add(c, _consts[202])) = d
	g = d
	goto c
d:
	if -2 < b {
		goto g
	}
	switch b&255 - 1 {
	case 0:
		f = 200809
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	case 5, 6:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	}
g:
	f = b
h:
	a = f
	goto a
l:
	a = 0
	goto a
k:
	a = 1
	goto a
m:
	a = 2147483647
	goto a
j:
	a = 65536
	goto a
i:
	a = 131072
	goto a
e:
	d = 65536
	goto f
}
func Fn8195(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, g, w, x, h, c, y, z, A, B int32
	var C, i, D, E, j, k, F, G, H, I, J, K, L, l, N, O int32
	var d, P, Q, R, e, f, S, n, T, U, V, W, X, Y, Z, aa int32
	var o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	p = m.G1
	if p == 2 {
		goto a
	}
	g = 0
b:
	w = m.G1
	if w != 0 {
	}
	x = m.G1
	h = 0
	if base.B2i32(x == h)|base.B2i32(g == h) != 0 {
		goto c
	}
d:
	af = m.G1
	if af == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	m.StepsLeft = b
	return 0
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = v
	goto b
c:
	c = 0
	y = m.G1
	if y == 2 {
		goto g
	}
	j = c
	k = c
h:
	F = m.G1
	if F == 2 {
		goto i
	}
	l = c
j:
	N = m.G1
	if N == 0 {
		goto k
	}
	e = j
	f = k
l:
	S = m.G1
	n = 0
	if base.B2i32(S == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	U = m.G1
	if U == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 1 {
		goto f
	}
	goto d
g:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = E
	k = D
	goto h
q:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	goto p
i:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto j
k:
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	Q = Fn5175(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn9847(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	e = P
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn4959(m, e, 16877536, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8196(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, q, r, s, t, u, v, g, w, x, h, c, y, z, A, B int32
	var C, i, D, E, j, k, F, G, H, I, J, K, L, l, N, O int32
	var d, P, Q, R, e, f, S, n, T, U, V, W, X, Y, Z, aa int32
	var o, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	p = m.G1
	if p == 2 {
		goto a
	}
	g = 0
b:
	w = m.G1
	if w != 0 {
	}
	x = m.G1
	h = 0
	if base.B2i32(x == h)|base.B2i32(g == h) != 0 {
		goto c
	}
d:
	af = m.G1
	if af == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	m.StepsLeft = b
	return 0
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 4
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	g = v
	goto b
c:
	c = 0
	y = m.G1
	if y == 2 {
		goto g
	}
	j = c
	k = c
h:
	F = m.G1
	if F == 2 {
		goto i
	}
	l = c
j:
	N = m.G1
	if N == 0 {
		goto k
	}
	e = j
	f = k
l:
	S = m.G1
	n = 0
	if base.B2i32(S == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	U = m.G1
	if U == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 1 {
		goto f
	}
	goto d
g:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = E
	k = D
	goto h
q:
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z + 4
	aa = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad + 8
	goto p
i:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto j
k:
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	Q = Fn5175(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	R = Fn9847(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	e = P
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn4959(m, e, 16877536, f)
	a = m.M
	b = m.StepsLeft
	T = m.G1
	if T == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8197(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8198(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8199(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8200(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8207(m *base.Module) {
	return
}
func Fn8208(m *base.Module) {
	return
}
func Fn8211(m *base.Module, l0 int32) int32 {
	return 96
}
func Fn8225(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	e := m.M
	var c, h, i, d, f, g, a int32
	c = 0
	if l0 == c {
		a = c
		goto a
	}
	if l0&3 != 0 {
		a = c
		goto a
	}
	h = *(*int32)(unsafe.Add(e, uint32(l0)))
	if h&31 != 12 {
		a = c
		goto a
	}
	i = *(*int32)(unsafe.Add(e, uint32(l0+16)))
	d = i & -2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = base.B2i32(d == 19466520)
	if d == 19466520 {
		a = f
		goto a
	}
	g = *(*int32)(unsafe.Add(e, uint32(d+52)))
	if g != 0 {
		d = g
		goto b
	}
	a = f
a:
	m.StepsLeft = b
	return a
}
func Fn8235(m *base.Module) int32 {
	b := m.M
	var a int32
	a = 20082616
	*(*int32)(unsafe.Add(b, _consts[8])) = a
	return a
}
func Fn8244(m *base.Module) int32 {
	a := m.M
	var f, b, c, d, g, e, h, i int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	g = *(*int32)(unsafe.Add(a, uint32(d+12)))
	e = 16
	h = *(*int32)(unsafe.Add(a, uint32(d+e)))
	i = *(*int32)(unsafe.Add(a, uint32(h+32)))
	m.G0 = b + e
	return base.B2i32(i == g)
}
func Fn8249(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 1
	return
}
func Fn8250(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a, c int32
	a = l0 + 172
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c - 1
	return
}
func Fn8252(m *base.Module, l0 int32) int32 {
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
func Fn8265(m *base.Module, l0 int32) int32 {
	return l0 + 36
}
func Fn8266(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	if a&31 != 26 {
		goto a
	}
	if a&127002 == 53274 {
		goto a
	}
	if a&131072 != 0 {
		goto b
	}
	b = 1610612736
c:
	return b
a:
	d = *(*int32)(unsafe.Add(c, uint32(l0+8)))
	return d
b:
	b = 1879048193
	goto c
}
func Fn8267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if l1&268435456 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & -131078
	return
a:
	c = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d&1677197312 | l1&-1677197313
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 131072
	return
}
func Fn8279(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn8333(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f int32
	c = 4
	d = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(d))) = e
	*(*int32)(unsafe.Add(b, uint32(e+c))) = d
	f = *(*int32)(unsafe.Add(b, uint32(l0+48)))
	if f != 0 {
		m.StepsLeft = a - 1
		Fn12592(m, f)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8349(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16820855, 19466656)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn8351(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	c = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn8355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+256)))
	return c
}
func Fn8356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+260)))
	return c
}
func Fn8357(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+256)))
	return c
}
func Fn8367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	c = *(*int32)(unsafe.Add(a, uint32(b+32)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	return d
}
func Fn8368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, g, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if b != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = e
	} else {
		c = 0
	}
	f = *(*int32)(unsafe.Add(a, _consts[62]))
	g = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if c == g {
		d = 6
	} else {
		d = 0
	}
	return d
}
func Fn8370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = *(*int32)(unsafe.Add(a, uint32(b+80)))
	return c
}
func Fn8391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8392(m *base.Module, l0 int32) {
	return
}
func Fn8396(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[63])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5720(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, l0, 4)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8397(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 4
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[63])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 28
}
func Fn8403(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn8408(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 1
	if l0 == 0 {
		a = c
		goto a
	}
	if l0&3 != 0 {
		a = c
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	switch d&31 - 11 {
	case 0:
		a = 0
		goto a
	case 1:
		goto b
	default:
	}
	a = 1
a:
	return a
b:
	e = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(b, uint32(e&-2+60)))
	return int32(uint32(f)>>8) & 1
}
func Fn8415(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, k, f, l, i, g, h, j, n, c, o, p, e, q int32
	d = *(*int32)(unsafe.Add(b, _consts[205]))
	k = m.G0
	f = k - 16
	m.G0 = f
	if d == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn8421(m *base.Module, l0 int32) int32 {
	return 4
}
func Fn8426(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[183]))
	return a + l0
}
func Fn8427(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	a := m.M
	var o, p, q, r, s, t, j, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H, I, J, k, K, L, N, b, az, O, aA, P int64
	var aB, Q, aC, R, aD, S, aE, T, aF, l, U, f, V, W, g, X int64
	var d, Y, Z, h, aa, ab, ac, ad, i, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw int64
	var ax, c, n, ay int32
	o = *(*int64)(unsafe.Add(a, _consts[206]))
	p = o ^ 7816392313619706465
	q = o ^ 8317987319222330741
	ax = l1 & -8
	c = l0 + ax
	r = *(*int64)(unsafe.Add(a, _consts[207]))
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
func Fn8458(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn8460(m *base.Module, l0 int32) int32 {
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
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	a := m.M
	var g, t, I, J, u, aC, K, aD, aE, h, L, c, aF, N, i, O int32
	var P, v, e, aG, Q, R, S, w, j, T, U, V, aH, k, x, W int32
	var aI, X, Y, aJ, Z, y, aa, z, ab, ac, ad, ae, af, ag, A, l int32
	var n, o, ah, B, aK, ai, aL, aM, p, aj, d, aN, ak, q, al, am int32
	var C, f, aO, an, ao, ap, D, r, aq, ar, as, aP, s, E, at, aQ int32
	var au, av, aR, aw, F, ax, G, ay, az, aA, aB, H, aS, aT int32
	if 4 <= uint32(l2) {
		g = l0 + 4
		t = l1
		I = l2
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			J = 0
			u = l0 + 2504
			aC = *(*int32)(unsafe.Add(a, uint32(u)))
			K = aC - 1
			*(*int32)(unsafe.Add(a, uint32(u))) = K
			if J < K {
				aD = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
				z = aD
			} else {
				*(*int32)(unsafe.Add(a, uint32(u))) = 624
				aE = *(*int32)(unsafe.Add(a, uint32(g)))
				h = J
				L = aE
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					c = g + h
					aF = *(*int32)(unsafe.Add(a, uint32(c+1588)))
					N = c + 4
					i = *(*int32)(unsafe.Add(a, uint32(N)))
					O = 1
					*(*int32)(unsafe.Add(a, uint32(c))) = aF ^ (0-i&O)&-1727483681 ^ int32(uint32(i&2147483646|L&-2147483648)>>(uint(O)%32))
					if h == 904 {
						break
					}
					aJ = *(*int32)(unsafe.Add(a, uint32(c+1592)))
					Z = 8
					y = *(*int32)(unsafe.Add(a, uint32(c+Z)))
					aa = 1
					*(*int32)(unsafe.Add(a, uint32(N))) = aJ ^ (0-y&aa)&-1727483681 ^ int32(uint32(y&2147483646|i&-2147483648)>>(uint(aa)%32))
					h = h + Z
					L = y
					continue
					break
				}
				P = i
				v = 0
				for {
					b--
					if b < 0 {
						b = base.StepsOut(m, b)
					}
					e = c + v
					aG = *(*int32)(unsafe.Add(a, uint32(e-904)))
					Q = 0
					R = 8
					S = e + R
					w = *(*int32)(unsafe.Add(a, uint32(S)))
					j = 1
					T = -1727483681
					U = 2147483646
					V = -2147483648
					*(*int32)(unsafe.Add(a, uint32(e+4))) = aG ^ (Q-w&j)&T ^ int32(uint32(w&U|P&V)>>(uint(j)%32))
					aH = *(*int32)(unsafe.Add(a, uint32(e-900)))
					k = *(*int32)(unsafe.Add(a, uint32(e+12)))
					*(*int32)(unsafe.Add(a, uint32(S))) = aH ^ (Q-k&j)&T ^ int32(uint32(k&U|w&V)>>(uint(j)%32))
					x = v + R
					if x != 1584 {
						P = k
						v = x
						continue
					}
					break
					break
				}
				W = c + x
				aI = *(*int32)(unsafe.Add(a, uint32(W-904)))
				X = *(*int32)(unsafe.Add(a, uint32(g)))
				Y = 1
				*(*int32)(unsafe.Add(a, uint32(W+4))) = aI ^ (0-X&Y)&-1727483681 ^ int32(uint32(X&2147483646|k&-2147483648)>>(uint(Y)%32))
				z = g
			}
			*(*int32)(unsafe.Add(a, uint32(l0+2500))) = z + 4
			ab = *(*int32)(unsafe.Add(a, uint32(z)))
			ac = int32(uint32(ab)>>11) ^ ab
			ad = ac<<7&-1658038656 ^ ac
			ae = ad<<15&-272236544 ^ ad
			*(*int32)(unsafe.Add(a, uint32(t))) = int32(uint32(ae)>>18) ^ ae
			af = 4
			ag = t + af
			A = I - af
			if 3 < uint32(A) {
				t = ag
				I = A
				continue
			}
			break
			break
		}
		l = ag
		n = A
	} else {
		l = l1
		n = l2
	}
	if n == 0 {
	} else {
		o = l0 + 4
		ah = 0
		B = l0 + 2504
		aK = *(*int32)(unsafe.Add(a, uint32(B)))
		ai = aK - 1
		*(*int32)(unsafe.Add(a, uint32(B))) = ai
		if ah < ai {
			aL = *(*int32)(unsafe.Add(a, uint32(l0+2500)))
			G = aL
		} else {
			*(*int32)(unsafe.Add(a, uint32(B))) = 624
			aM = *(*int32)(unsafe.Add(a, uint32(o)))
			p = ah
			aj = aM
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				d = o + p
				aN = *(*int32)(unsafe.Add(a, uint32(d+1588)))
				ak = d + 4
				q = *(*int32)(unsafe.Add(a, uint32(ak)))
				al = 1
				*(*int32)(unsafe.Add(a, uint32(d))) = aN ^ (0-q&al)&-1727483681 ^ int32(uint32(q&2147483646|aj&-2147483648)>>(uint(al)%32))
				if p == 904 {
					break
				}
				aR = *(*int32)(unsafe.Add(a, uint32(d+1592)))
				aw = 8
				F = *(*int32)(unsafe.Add(a, uint32(d+aw)))
				ax = 1
				*(*int32)(unsafe.Add(a, uint32(ak))) = aR ^ (0-F&ax)&-1727483681 ^ int32(uint32(F&2147483646|q&-2147483648)>>(uint(ax)%32))
				p = p + aw
				aj = F
				continue
				break
			}
			am = q
			C = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = d + C
				aO = *(*int32)(unsafe.Add(a, uint32(f-904)))
				an = 0
				ao = 8
				ap = f + ao
				D = *(*int32)(unsafe.Add(a, uint32(ap)))
				r = 1
				aq = -1727483681
				ar = 2147483646
				as = -2147483648
				*(*int32)(unsafe.Add(a, uint32(f+4))) = aO ^ (an-D&r)&aq ^ int32(uint32(D&ar|am&as)>>(uint(r)%32))
				aP = *(*int32)(unsafe.Add(a, uint32(f-900)))
				s = *(*int32)(unsafe.Add(a, uint32(f+12)))
				*(*int32)(unsafe.Add(a, uint32(ap))) = aP ^ (an-s&r)&aq ^ int32(uint32(s&ar|D&as)>>(uint(r)%32))
				E = C + ao
				if E != 1584 {
					am = s
					C = E
					continue
				}
				break
				break
			}
			at = d + E
			aQ = *(*int32)(unsafe.Add(a, uint32(at-904)))
			au = *(*int32)(unsafe.Add(a, uint32(o)))
			av = 1
			*(*int32)(unsafe.Add(a, uint32(at+4))) = aQ ^ (0-au&av)&-1727483681 ^ int32(uint32(au&2147483646|s&-2147483648)>>(uint(av)%32))
			G = o
		}
		*(*int32)(unsafe.Add(a, uint32(l0+2500))) = G + 4
		ay = *(*int32)(unsafe.Add(a, uint32(G)))
		az = int32(uint32(ay)>>11) ^ ay
		aA = az<<7&-1658038656 ^ az
		aB = aA<<15&-272236544 ^ aA
		H = int32(uint32(aB)>>18) ^ aB
		*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(H)
		if n == 1 {
		} else {
			aS = int32(uint32(H) >> 8)
			*(*uint8)(unsafe.Add(a, uint32(l+1))) = uint8(aS)
			if n == 2 {
			} else {
				aT = int32(uint32(H) >> 16)
				*(*uint8)(unsafe.Add(a, uint32(l+2))) = uint8(aT)
			}
		}
	}
	m.StepsLeft = b
	return
}
func Fn8462(m *base.Module, l0 int32) int32 {
	return 2508
}
func Fn8497(m *base.Module, l0 int32) int32 {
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
func Fn8521(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn8533(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn8577(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8578(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn8579(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8580(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn8597(m *base.Module, l0 int32) int32 {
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
func Fn8598(m *base.Module, l0 int32) int32 {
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
func Fn8604(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8611(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn8620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var c, d, e, h, i, f, j, k, g int32
	c = l0
	d = l1
	e = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if e == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	f = 1
	j = int32(*(*int8)(unsafe.Add(b, uint32(i)+uint32(_consts[208]))))
	k = int32(*(*int8)(unsafe.Add(b, uint32(h)+uint32(_consts[208]))))
	g = j - k
	if g == 0 {
		c = c + f
		d = d + f
		e = e - f
		goto a
	}
	m.StepsLeft = a
	return g
b:
	m.StepsLeft = a
	return 0
}
func Fn8623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, j, k, s, b, d, t, e, f, l, u, v, n, g, o int32
	var p, q, r int32
	h = 0
	i = l3 - l1
	if h <= i {
		goto b
	}
c:
	m.StepsLeft = a
	return -1
b:
	j = 1
	k = l1 - j
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	b = l2
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if s != t {
		goto e
	}
	if k != 0 {
		goto f
	}
a:
	p = 0
g:
	if p == 0 {
		m.StepsLeft = a
		return 0 - d
	}
e:
	q = 2
	r = d - q
	if 1 < i+2+r {
		b = b + q
		d = r
		goto d
	}
	goto c
f:
	e = l0 + j
	f = b + 1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	n = u - v
	if n != 0 {
		p = n
		goto g
	}
	g = 1
	o = l - g
	if o != 0 {
		e = e + g
		f = f + g
		l = o
		goto h
	}
	goto a
	goto a
}
func Fn8624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var h, i, j, k, s, b, d, t, e, f, l, u, v, n, g, o int32
	var p, q, r int32
	h = 0
	i = l3 - l1
	if h <= i {
		goto b
	}
c:
	m.StepsLeft = a
	return -1
b:
	j = 1
	k = l1 - j
	s = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	b = l2
	d = h
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if s != t {
		goto e
	}
	if k != 0 {
		goto f
	}
a:
	p = 0
g:
	if p == 0 {
		m.StepsLeft = a
		return 0 - d
	}
e:
	q = 4
	r = d - q
	if 3 < i+4+r {
		b = b + q
		d = r
		goto d
	}
	goto c
f:
	e = l0 + j
	f = b + 1
	l = k
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	v = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	n = u - v
	if n != 0 {
		p = n
		goto g
	}
	g = 1
	o = l - g
	if o != 0 {
		e = e + g
		f = f + g
		l = o
		goto h
	}
	goto a
	goto a
}
func Fn8626(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, q, r, s, t, u, v, w, x, h, c, y, z, A, B, C int32
	var i, D, E, j, k, F, G, H, I, J, K, L, l, N, O, d int32
	var n, e, f, P, o, Q, R, S, T, U, V, W, X, p, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah int32
	g = 0
	q = m.G1
	r = m.G1
	if r == 2 {
		goto b
	}
	h = g
c:
	if base.B2i32(q == g)|base.B2i32(h == 0) != 0 {
		goto d
	}
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = 0
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah + 4
	m.StepsLeft = b
	return 0
b:
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u - 4
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = x
	goto c
d:
	c = 0
	y = m.G1
	if y == 2 {
		goto h
	}
	j = c
	k = c
i:
	F = m.G1
	if F == 2 {
		goto j
	}
	l = c
k:
	N = m.G1
	if N == 0 {
		goto l
	}
	e = j
	f = k
m:
	P = m.G1
	o = 0
	if base.B2i32(P == o)|base.B2i32(l == o) != 0 {
		goto n
	}
o:
	R = m.G1
	if R == 0 {
		goto p
	}
a:
	ab = m.G1
	if ab == 1 {
		goto g
	}
	goto e
h:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 8
	C = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = E
	k = D
	goto i
q:
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(T))) = 0
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W + 4
	X = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa + 8
	goto a
j:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	l = L
	goto k
l:
	O = m.G0
	d = O - 16
	m.G0 = d
	m.StepsLeft = b - 1
	n = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	e = n
	f = d
	goto m
n:
	m.StepsLeft = b - 1
	Fn10059(m, e)
	a = m.M
	b = m.StepsLeft
	Q = m.G1
	if Q == 1 {
		goto q
	}
	goto o
p:
	m.G0 = f + 16
	goto a
f:
	m.StepsLeft = b
	return 2
}
func Fn8634(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(b, _consts[62]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	n = *(*int32)(unsafe.Add(b, _consts[10]))
	if n != 0 {
		d = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, p, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn8639(m *base.Module, l0 int32) {
	b := m.StepsLeft
	d := m.M
	var g, a, e, c, f int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(d, uint32(l0)))
	a = g
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = a | 4096
	if e == a {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	if a == c {
		goto c
	}
	f = c
d:
	*(*int32)(unsafe.Add(d, uint32(l0))) = f
	if a != c {
		a = c
		goto b
	}
a:
	m.StepsLeft = b
	return
c:
	f = e
	goto d
}
func Fn8640(m *base.Module, l0 int32) {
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
func Fn8641(m *base.Module, l0 int32) int32 {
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
func Fn8698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, e, v, d, w, x, y, z, l, A, B, i, C, n, D, j int32
	var E, F, o, f, G, H, p, I, J, q, r, k, K, L, c, N int32
	var g, s, h, t int32
	u = m.G0
	e = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(u-16)+12)) = e
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	d = v
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w != 0 {
		goto g
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z&2147418113 == 1717960705 {
		goto i
	}
	l = d + 28
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(l) < uint32(A+B<<2) {
		d = l
		goto f
	}
b:
	q = e + 68
j:
	r = 2
	k = *(*int32)(unsafe.Add(a, uint32(q)))
	if k == 0 {
		c = r
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K&126976 != 8192 {
		c = r
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = L
d:
	if c == 2 {
		goto a
	}
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	g = N
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = g | 4096
	if s == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == h {
		goto l
	}
	t = h
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if g != h {
		g = h
		goto k
	}
a:
	m.StepsLeft = b
	return c
e:
	q = f - 8
	goto j
c:
	G = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	if G == f {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	p = 5
	if H&p != p {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(f+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if J&1 == 0 {
		goto e
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(d+8)))
	o = *(*int32)(unsafe.Add(a, uint32(F+4)))
	if o == 0 {
		goto b
	}
	f = o
	goto c
n:
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if C&2 != 0 {
		f = i
		goto c
	}
	n = i
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(n-4)))
	j = D & -4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if E&2 == 0 {
		n = j
		goto o
	}
	f = j
	goto c
g:
	x = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if x != 0 {
		goto n
	}
	goto h
l:
	t = s
	goto m
}
func Fn8704(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, E, F, G, H, I, J, K, L, y, g, N, O, P, Q, R int32
	var d, S, T, U, V, W, X, c, h, l, z, A, u, Y, Z, aa int32
	var ab, ac, ad, ae, i, af, ag, B, ah, ai, v, e, aj, ak, n, al int32
	var C, am, an, j, ao, ap, k, aq, ar, D, as, o, at, au, av, w int32
	var aw, ax, ay, p, q, r, s, t, az, aA, aB, aC, aD, aE, f, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	x = 0
	E = m.G1
	F = m.G1
	if F == 2 {
		goto d
	}
	y = x
e:
	if base.B2i32(E == x)|base.B2i32(y == 0) != 0 {
		goto f
	}
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	m.StepsLeft = b
	return 0
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	y = L
	goto e
f:
	g = 0
	N = m.G1
	if N == 2 {
		goto j
	}
	c = 1
	h = 16866644
	l = g
	z = g
	A = g
	u = g
k:
	Y = m.G1
	if Y == 2 {
		goto l
	}
	i = g
m:
	af = m.G1
	if af == 0 {
		goto n
	}
	v = z
	e = A
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	n = v
q:
	al = m.G1
	C = 0
	if base.B2i32(al == C)|base.B2i32(i == C) != 0 {
		goto r
	}
	j = n
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	k = u
u:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	o = h
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	w = c
y:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
b:
	ay = m.G1
	if ay == 0 {
		goto A
	}
c:
	aI = m.G1
	if aI == 1 {
		goto i
	}
	goto g
j:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = S
	h = X
	l = T
	z = U
	A = V
	u = W
	goto k
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = t
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	goto c
l:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = ae
	goto m
n:
	ag = m.G0
	B = ag - 16
	m.G0 = B
	m.StepsLeft = b - 1
	ah = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = base.B2i32(ai == 2)
	e = B
	goto o
p:
	if v != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[162]))
	if int32(uint32(ak)>>(uint(c)%32))&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	n = e + 12
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn11001(m, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = c
		q = h
		r = n
		s = u
		t = 0
		goto a
	}
	j = am
	goto s
t:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = ap
	goto u
v:
	m.StepsLeft = b - 1
	ar = Fn4967(m, 0, j, k, h, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	as = m.G1
	if as == D {
		p = c
		q = h
		r = j
		s = k
		t = D
		goto a
	}
	o = ar
	goto w
x:
	m.StepsLeft = b - 1
	au = Fn4973(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		p = c
		q = o
		r = j
		s = k
		t = 2
		goto a
	}
	w = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn4972(m, o, w)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = w
		q = o
		r = j
		s = k
		t = 3
		goto a
	}
	goto b
A:
	m.G0 = e + 16
	goto c
h:
	m.StepsLeft = b
	return 0
}
func Fn8705(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, E, F, G, H, I, J, K, L, y, g, N, O, P, Q, R int32
	var d, S, T, U, V, W, X, c, h, l, z, A, u, Y, Z, aa int32
	var ab, ac, ad, ae, i, af, ag, B, ah, ai, v, e, aj, ak, n, al int32
	var C, am, an, j, ao, ap, k, aq, ar, D, as, o, at, au, av, w int32
	var aw, ax, ay, p, q, r, s, t, az, aA, aB, aC, aD, aE, f, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN int32
	x = 0
	E = m.G1
	F = m.G1
	if F == 2 {
		goto d
	}
	y = x
e:
	if base.B2i32(E == x)|base.B2i32(y == 0) != 0 {
		goto f
	}
g:
	m.StepsLeft = b
	return
h:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	m.StepsLeft = b
	return
d:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	y = L
	goto e
f:
	g = 0
	N = m.G1
	if N == 2 {
		goto i
	}
	c = 1
	h = 16900182
	l = g
	z = g
	A = g
	u = g
j:
	Y = m.G1
	if Y == 2 {
		goto k
	}
	i = g
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	v = z
	e = A
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	n = v
p:
	al = m.G1
	C = 0
	if base.B2i32(al == C)|base.B2i32(i == C) != 0 {
		goto q
	}
	j = n
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	k = u
t:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	o = h
v:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	w = c
x:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
b:
	ay = m.G1
	if ay == 0 {
		goto z
	}
c:
	aI = m.G1
	if aI == 1 {
		goto h
	}
	goto g
i:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 24
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = S
	h = X
	l = T
	z = U
	A = V
	u = W
	goto j
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = t
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	goto c
k:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	i = ae
	goto l
m:
	ag = m.G0
	B = ag - 16
	m.G0 = B
	m.StepsLeft = b - 1
	ah = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	v = base.B2i32(ai == 2)
	e = B
	goto n
o:
	if v != 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[162]))
	if int32(uint32(ak)>>(uint(c)%32))&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	n = e + 12
	goto p
q:
	m.StepsLeft = b - 1
	am = Fn11001(m, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		p = c
		q = h
		r = n
		s = u
		t = 0
		goto a
	}
	j = am
	goto r
s:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	k = ap
	goto t
u:
	m.StepsLeft = b - 1
	ar = Fn4967(m, 0, j, k, h, l)
	a = m.M
	b = m.StepsLeft
	D = 1
	as = m.G1
	if as == D {
		p = c
		q = h
		r = j
		s = k
		t = D
		goto a
	}
	o = ar
	goto v
w:
	m.StepsLeft = b - 1
	au = Fn4973(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		p = c
		q = o
		r = j
		s = k
		t = 2
		goto a
	}
	w = au
	goto x
y:
	m.StepsLeft = b - 1
	Fn4972(m, o, w)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		p = w
		q = o
		r = j
		s = k
		t = 3
		goto a
	}
	goto b
z:
	m.G0 = e + 16
	goto c
}
func Fn8720(m *base.Module, l0 int32) int32 {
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
func Fn8770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	return b - c
}
func Fn8771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	if l1 == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	c = Fn12590(m, l1)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l0))) = c
	if c == 0 {
		m.StepsLeft = a
		return -5
	}
b:
	d = 0
	*(*int32)(unsafe.Add(b, uint32(l0+4))) = d
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = l1
	m.StepsLeft = a
	return d
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	goto b
}
func Fn8775(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	b := m.M
	var h, a, d, k, l, e, i, n, f, o, p, g, j int32
	h = 0
	if l0 == h {
		m.StepsLeft = c
		return 0
	}
	a = l0
	d = h
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		k = *(*int32)(unsafe.Add(b, uint32(a)))
		if k != 0 {
			l = *(*int32)(unsafe.Add(b, uint32(a+8)))
			e = l + 400
		} else {
			e = 400
		}
		i = *(*int32)(unsafe.Add(b, uint32(a+100)))
		if i != 0 {
			n = *(*int32)(unsafe.Add(b, uint32(a+104)))
			f = n + (e - i)
		} else {
			f = e
		}
		o = *(*int32)(unsafe.Add(b, uint32(a+56)))
		if o != 0 {
			p = *(*int32)(unsafe.Add(b, uint32(a+48)))
			g = p<<3 + f
		} else {
			g = f
		}
		j = *(*int32)(unsafe.Add(b, uint32(a+392)))
		if j != 0 {
			a = j
			d = g + d
			continue
		}
		break
		break
	}
	m.StepsLeft = c
	return g + d
}
func Fn8776(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn8780(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, c, v, f, w, k, d, x, g, y, l, n, o, z, A, p int32
	var q, h, e, r, s, B, C, t, u, i int32
	j = 0
	c = l0
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = *(*int32)(unsafe.Add(b, uint32(c)))
	switch v - 4 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		s = 24
		goto b
	case 3:
		goto j
	case 4, 5:
		goto k
	default:
		i = j
	}
c:
	m.StepsLeft = a
	return i
j:
	u = *(*int32)(unsafe.Add(b, uint32(c+8)))
	if u != 0 {
		c = u
		goto a
	}
	i = j
	goto c
h:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c+5))))
	if C&8 != 0 {
		goto l
	}
	t = -209
m:
	m.StepsLeft = a
	return t
b:
	B = *(*int32)(unsafe.Add(b, uint32(c+s)))
	c = B
	goto a
i:
	s = 8
	goto b
k:
	f = c
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = *(*int32)(unsafe.Add(b, uint32(f+4)))
	k = 0
	d = w
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = *(*int32)(unsafe.Add(b, uint32(d)))
	switch x - 4 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		o = 24
		goto e
	case 3:
		goto q
	case 4, 5:
		goto r
	default:
		h = k
	}
f:
	e = h
g:
	if e != 0 {
		i = e
		goto c
	}
	r = *(*int32)(unsafe.Add(b, uint32(f+8)))
	if r != 0 {
		f = r
		goto n
	}
	m.StepsLeft = a
	return 0
q:
	q = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if q != 0 {
		d = q
		goto d
	}
	h = k
	goto f
o:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(d+5))))
	if A&8 != 0 {
		goto s
	}
	p = -209
t:
	e = p
	goto g
e:
	z = *(*int32)(unsafe.Add(b, uint32(d+o)))
	d = z
	goto d
p:
	o = 8
	goto e
r:
	g = d
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	y = *(*int32)(unsafe.Add(b, uint32(g+4)))
	m.StepsLeft = a - 1
	l = Fn8780(m, y)
	b = m.M
	a = m.StepsLeft
	if l != 0 {
		h = l
		goto f
	}
	n = *(*int32)(unsafe.Add(b, uint32(g+8)))
	if n != 0 {
		g = n
		goto u
	}
	e = 0
	goto g
s:
	p = 0
	goto t
l:
	t = 0
	goto m
}
func Fn8814(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	j := m.M
	var c, k, d, e, f, l, n, o, g, q, b, h, i, r, p int32
	_ = q
	c = 0
	k = l0 + 4
	d = *(*int32)(unsafe.Add(j, uint32(l0)))
	if d != 0 {
		e = d
		f = c
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = e + f
			n = 1
			o = int32(uint32(l) >> (uint(n) % 32))
			g = *(*int32)(unsafe.Add(j, uint32(k+(l<<2|4))))
			q = base.B2i32(uint32(g) < uint32(l1))
			if uint32(g) < uint32(l1) {
				b = o + n
			} else {
				b = f
			}
			if uint32(g) < uint32(l1) {
				h = e
			} else {
				h = o
			}
			if uint32(b) < uint32(h) {
				e = h
				f = b
				continue
			}
			break
			break
		}
		i = b
	} else {
		i = c
	}
	if uint32(i) < uint32(d) {
		r = *(*int32)(unsafe.Add(j, uint32(k+i<<3)))
		p = base.B2i32(uint32(r) <= uint32(l1))
	} else {
		p = c
	}
	m.StepsLeft = a
	return p
}
func Fn8820(m *base.Module) int32 {
	return 0
}
func Fn8821(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[209])) = l0
	return 0
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32((b-65)&255) < 26 {
		goto a
	}
	if 25 < uint32((b-97)&255) {
		d = 0
		goto b
	}
	c = -32
c:
	*(*int64)(unsafe.Add(a, uint32(l3))) = 4294967297
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*int32)(unsafe.Add(a, uint32(l3+8))) = c + e
	d = 1
b:
	return d
a:
	c = 32
	goto c
}
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return -2
}
func Fn8837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[210]))))
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + b
	return b
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	return a
}
func Fn8841(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if 255 < uint32(l0) {
		a = -400
	} else {
		a = 1
	}
	return a
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	return l1
}
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 1
}
func Fn8845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var a, c, b int32
	if uint32(l0) <= 127 {
		a = 1
		c = int32(*(*uint16)(unsafe.Add(d, uint32(l0<<(uint(a)%32))+uint32(_consts[23]))))
		b = int32(uint32(c)>>(uint(l1)%32)) & a
	} else {
		b = 0
	}
	return b
}
func Fn8849(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8850(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8867(m *base.Module, l0 int32) {
	b := m.M
	var a int64
	a = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = a
	*(*int64)(unsafe.Add(b, uint32(l0))) = a
	return
}
func Fn8868(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, f int32
	var c int64
	if l0 != 0 {
		goto a
	}
b:
	m.StepsLeft = a
	return
a:
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if 0 < d {
		goto c
	}
d:
	if l1 != 0 {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	goto b
c:
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	m.StepsLeft = a - 1
	Fn12593(m, e)
	b = m.M
	a = m.StepsLeft
	f = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	m.StepsLeft = a - 1
	Fn12593(m, f)
	b = m.M
	a = m.StepsLeft
	goto d
e:
	m.StepsLeft = a - 1
	Fn12593(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn8876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var w, x, y, N, c, d, j, e, k, O, z, A, P, B, C, D int32
	var E, F, G, H, I, l, f, g, n, Q, R, o, p, q, r, s int32
	var J, t, S, h, u, v, T, i, K int32
	var L int64
	_ = S
	w = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if w != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	d = l1 + 1
	j = 0
	e = d >> 16
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k != 0 {
		goto c
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = 4
	P = *(*int32)(unsafe.Add(a, uint32(c+A)))
	B = P - 1
	L = base.I64_extend_i32_s(e) * -7046029254386353131
	C = B & base.I32_wrap_i64(int64(uint64(L)>>32)^L)
	D = z + C<<(uint(A)%32)
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E < 0 {
		i = j
		goto a
	}
	if e != E {
		goto e
	}
	l = D
f:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l
	f = l
g:
	g = d & 65535
	n = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if Q == -1 {
		goto h
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o < p {
		goto i
	}
	v = o
j:
	if p <= v {
		i = j
		goto a
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(n+v<<1))))
	i = base.B2i32(T == d&65535)
a:
	K = i
k:
	m.StepsLeft = b
	return K
b:
	x = 1
	y = l1 + x
	N = int32(*(*uint8)(unsafe.Add(a, uint32(w+y>>3))))
	m.StepsLeft = b
	return int32(uint32(N)>>(uint(y&7)%32)) & x
c:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == e {
		f = k
		goto g
	}
	goto d
e:
	F = C
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = (F + 1) & B
	H = z + G<<4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I < 0 {
		i = j
		goto a
	}
	if e != I {
		F = G
		goto l
	}
	l = H
	goto f
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(g)>>3)))))
	K = int32(uint32(R)>>(uint(d&7)%32)) & 1
	goto k
i:
	q = p
	r = o
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = base.I32_div_s(q+r, int32(2))
	J = 1
	t = int32(*(*uint16)(unsafe.Add(a, uint32(n+s<<(uint(J)%32)))))
	S = base.B2i32(uint32(t) < uint32(g))
	if uint32(t) < uint32(g) {
		goto n
	}
	h = r
o:
	if uint32(t) < uint32(g) {
		goto p
	}
	u = s
q:
	if h < u {
		q = u
		r = h
		goto m
	}
	v = h
	goto j
n:
	h = s + J
	goto o
p:
	u = q
	goto q
}
func Fn8883(m *base.Module, l0 int32) {
	return
}
func Fn8884(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[211])) = l0
	return
}
func Fn8885(m *base.Module, l0 int32) {
	return
}
func Fn8886(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var h, c, d, n, i, e, f, o, p, j, k, l, g int32
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c-d != n-i {
		g = 1
		goto a
	}
	if uint32(d) < uint32(c) {
		goto c
	}
b:
	g = 0
a:
	m.StepsLeft = b
	return g
c:
	e = d
	f = i
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = o - p
	if j != 0 {
		g = j
		goto a
	}
	k = 1
	l = e + k
	if l != c {
		e = l
		f = f + k
		goto d
	}
	goto b
	goto b
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l1)))
	m.StepsLeft = a - 1
	Fn12593(m, c)
	b = m.M
	a = m.StepsLeft
	d = *(*int32)(unsafe.Add(b, uint32(l1+20)))
	m.StepsLeft = a - 1
	Fn12593(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12593(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12593(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn8893(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+68)))
	if a == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(b, uint32(a+12)))
	return c
}
func Fn8896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var d, e, i, c, f, j, k, g, l, h, n, o int32
	d = l1 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= e {
		i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		c = i
		f = 0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			k = *(*int32)(unsafe.Add(a, uint32(l2+j<<2)))
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			g = f + 1
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if g < l {
				c = c + 4
				f = g
				continue
			}
			break
			break
		}
	} else {
		if e != 1 {
		} else {
			h = l1 + 16
			n = *(*int32)(unsafe.Add(a, uint32(h)))
			o = *(*int32)(unsafe.Add(a, uint32(l2+n<<2)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o
		}
	}
	m.StepsLeft = b
	return 0
}
func Fn8899(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if d&128 != 0 {
		b = c
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if f <= 0 {
		goto a
	}
	if d&256 != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h&128 != 0 {
		b = c
		goto b
	}
a:
	b = 1
b:
	return b
}
func Fn8901(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0)))
		m.StepsLeft = a - 1
		Fn12593(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn12593(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn8902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, d int32
	m.StepsLeft = a - 1
	b = Fn12590(m, 44)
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
func Fn8903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, d, g int32
	m.StepsLeft = a - 1
	b = Fn12590(m, 44)
	c = m.M
	a = m.StepsLeft
	if b == 0 {
	} else {
		e = 8
		*(*int32)(unsafe.Add(c, uint32(b))) = e
		f = 0
		*(*int32)(unsafe.Add(c, uint32(b+e))) = f
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l1
		if l0 == f {
		} else {
			d = l0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = *(*int32)(unsafe.Add(c, uint32(d+8)))
				if g != 0 {
					d = g
					continue
				}
				break
				break
			}
			*(*int32)(unsafe.Add(c, uint32(d+8))) = b
		}
	}
	m.StepsLeft = a
	return b
}
func Fn8904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn12590(m, 44)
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
func Fn8905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn12590(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int32)(unsafe.Add(c, uint32(a))) = 7
		*(*int32)(unsafe.Add(c, uint32(a+16))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+8))) = -4294967296
		*(*int32)(unsafe.Add(c, uint32(a+4))) = l0
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn8906(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn12590(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int32)(unsafe.Add(c, uint32(a+8))) = l0
		*(*int64)(unsafe.Add(c, uint32(a+12))) = 0
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn8907(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn12590(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int32)(unsafe.Add(c, uint32(a+8))) = l0
		*(*int64)(unsafe.Add(c, uint32(a+12))) = 0
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, i, l, b, v, e, d, g, n, o, p, q, w, f, x, r int32
	var y, z, j, s, A, h, t, B, C, k int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 0 {
		goto b
	}
	if i != l0+20 {
		m.StepsLeft = c - 1
		Fn12593(m, i)
		a = m.M
		c = m.StepsLeft
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	l = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l
	b = l2 - l1
	if 0 < b {
		goto e
	}
f:
	k = 0
c:
	m.StepsLeft = c
	return k
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = v - e
	g = d + b
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = 0
	if base.B2i32(g < 24)&base.B2i32(n <= o) == o {
		goto g
	}
	s = e + d
	if b != 0 {
		goto h
	}
i:
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(b+s))) = uint8(A)
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = C + d + b
	goto f
a:
	t = h + d
	if b != 0 {
		goto j
	}
k:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(b+t))) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = h
	goto d
g:
	p = g + 16
	if p <= n {
		goto l
	}
	if l0+20 == e {
		goto m
	}
	r = g + 17
	if e != 0 {
		goto n
	}
	m.StepsLeft = c - 1
	z = Fn12589(m, r)
	a = m.M
	c = m.StepsLeft
	j = z
o:
	if j != 0 {
		h = j
		goto a
	}
	k = -5
	goto c
l:
	q = e + d
	if b != 0 {
		goto p
	}
q:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(b+q))) = uint8(w)
	goto d
p:
	base.MemoryCopy(m, q, l1, b)
	goto q
m:
	m.StepsLeft = c - 1
	f = Fn12589(m, g+17)
	a = m.M
	c = m.StepsLeft
	if f == 0 {
		goto r
	}
	if d <= 0 {
		h = f
		goto a
	}
	if d != 0 {
		goto s
	}
t:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(f+d))) = uint8(x)
	h = f
	goto a
r:
	k = -5
	goto c
s:
	base.MemoryCopy(m, f, e, d)
	goto t
n:
	m.StepsLeft = c - 1
	y = Fn12595(m, e, r)
	a = m.M
	c = m.StepsLeft
	j = y
	goto o
h:
	base.MemoryCopy(m, s, l1, b)
	goto i
j:
	base.MemoryCopy(m, t, l1, b)
	goto k
}
func Fn8910(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, p, q, e, A, g, f, i, r, s, t, u, B, h, C, v int32
	var D, E, k, w, F, j, x, G, H, l, d, y, I, n, J, z int32
	var o, K, L, N, O, P int32
	m.StepsLeft = b - 1
	c = Fn12590(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	q = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	*(*int32)(unsafe.Add(a, uint32(c+4))) = q
	e = l1 - l0
	if p < e {
		goto g
	}
h:
	l = 0
c:
	if l == 0 {
		goto i
	}
	if c == 0 {
		goto d
	}
	d = c
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(y-8) {
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn8900(m, J)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	if z != 0 {
		d = z
		goto j
	}
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
g:
	A = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = A - g
	i = f + e
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	s = 0
	if base.B2i32(i < 24)&base.B2i32(r <= s) == s {
		goto l
	}
	w = g + f
	if e != 0 {
		goto m
	}
n:
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e+w))) = uint8(F)
e:
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = H + f + e
	goto h
b:
	x = j + f
	if e != 0 {
		goto o
	}
p:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(G)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = t
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	goto e
l:
	t = i + 16
	if t <= r {
		goto q
	}
	if c+20 == g {
		goto r
	}
	v = i + 17
	if g != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	E = Fn12589(m, v)
	a = m.M
	b = m.StepsLeft
	k = E
t:
	if k != 0 {
		j = k
		goto b
	}
	l = -5
	goto c
q:
	u = g + f
	if e != 0 {
		goto u
	}
v:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+u))) = uint8(B)
	goto e
u:
	base.MemoryCopy(m, u, l0, e)
	goto v
r:
	m.StepsLeft = b - 1
	h = Fn12589(m, i+17)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto w
	}
	if f <= 0 {
		j = h
		goto b
	}
	if f != 0 {
		goto x
	}
y:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(C)
	j = h
	goto b
w:
	l = -5
	goto c
x:
	base.MemoryCopy(m, h, g, f)
	goto y
s:
	m.StepsLeft = b - 1
	D = Fn12595(m, g, v)
	a = m.M
	b = m.StepsLeft
	k = D
	goto t
m:
	base.MemoryCopy(m, w, l0, e)
	goto n
o:
	base.MemoryCopy(m, x, l0, e)
	goto p
i:
	m.StepsLeft = b
	return c
a:
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	goto d
z:
	P = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8900(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	O = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12592(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn8900(m, N)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8900(m, L)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	o = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if o == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	Fn12592(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	switch y {
	case 0:
	case 1:
		goto D
	default:
		goto a
	case 4:
		goto A
	case 5:
		goto C
	case 6:
		goto B
	case 7:
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if I == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if n == 0 {
		goto a
	}
	if n == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12592(m, n)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn8916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = l2
	return
}
func Fn8926(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a int32
	m.StepsLeft = c - 1
	a = Fn12590(m, 44)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(a))) = 6
		*(*int64)(unsafe.Add(b, uint32(a+8))) = 1
		*(*int32)(unsafe.Add(b, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(b, uint32(a+20))) = 4294967295
		if l1 != 0 {
			*(*int32)(unsafe.Add(b, uint32(a+4))) = 1024
		} else {
		}
		*(*int32)(unsafe.Add(b, uint32(a+16))) = l0
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn8930(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int32
	m.StepsLeft = b - 1
	a = Fn12590(m, 44)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		*(*int64)(unsafe.Add(c, uint32(a))) = 6
		*(*int64)(unsafe.Add(c, uint32(a+8))) = 2
		*(*int32)(unsafe.Add(c, uint32(a+40))) = 0
		*(*int64)(unsafe.Add(c, uint32(a+20))) = 4294967295
		*(*int32)(unsafe.Add(c, uint32(a+16))) = l0
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn8941(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, q, k, r, e, B, g, f, i, s, t, u, v, C, h, D int32
	var w, E, F, l, x, G, j, y, H, I, n, d, z, J, o, K int32
	var A, p, L, N, O, P, Q, R int32
	m.StepsLeft = b - 1
	c = Fn12590(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto f
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	k = c + 12
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	r = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	e = l1 - l0
	if q < e {
		goto g
	}
h:
	n = 0
c:
	if n != 0 {
		goto i
	}
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R | 1
	m.StepsLeft = b
	return c
f:
	m.StepsLeft = b
	return 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	f = B - g
	i = f + e
	s = *(*int32)(unsafe.Add(a, uint32(c+16)))
	t = 0
	if base.B2i32(i < 24)&base.B2i32(s <= t) == t {
		goto j
	}
	x = g + f
	if e != 0 {
		goto k
	}
l:
	G = 0
	*(*uint8)(unsafe.Add(a, uint32(e+x))) = uint8(G)
d:
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = I + f + e
	goto h
b:
	y = j + f
	if e != 0 {
		goto m
	}
n:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(e+y))) = uint8(H)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = u
	*(*int32)(unsafe.Add(a, uint32(c+4))) = j
	goto d
j:
	u = i + 16
	if u <= s {
		goto o
	}
	if c+20 == g {
		goto p
	}
	w = i + 17
	if g != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	F = Fn12589(m, w)
	a = m.M
	b = m.StepsLeft
	l = F
r:
	if l != 0 {
		j = l
		goto b
	}
	n = -5
	goto c
o:
	v = g + f
	if e != 0 {
		goto s
	}
t:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(e+v))) = uint8(C)
	goto d
s:
	base.MemoryCopy(m, v, l0, e)
	goto t
p:
	m.StepsLeft = b - 1
	h = Fn12589(m, i+17)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto u
	}
	if f <= 0 {
		j = h
		goto b
	}
	if f != 0 {
		goto v
	}
w:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(h+f))) = uint8(D)
	j = h
	goto b
u:
	n = -5
	goto c
v:
	base.MemoryCopy(m, h, g, f)
	goto w
q:
	m.StepsLeft = b - 1
	E = Fn12595(m, g, w)
	a = m.M
	b = m.StepsLeft
	l = E
	goto r
k:
	base.MemoryCopy(m, x, l0, e)
	goto l
m:
	base.MemoryCopy(m, y, l0, e)
	goto n
i:
	if c == 0 {
		goto e
	}
	d = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(z-8) {
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn8900(m, K)
	a = m.M
	b = m.StepsLeft
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	if A != 0 {
		d = A
		goto x
	}
e:
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
z:
	Q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8900(m, Q)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	P = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn12592(m, P)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	O = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn8900(m, O)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8900(m, N)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	p = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if p == 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	Fn12592(m, L)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, p)
	a = m.M
	b = m.StepsLeft
	goto a
y:
	switch z {
	case 0:
	case 1:
		goto D
	default:
		goto a
	case 4:
		goto A
	case 5:
		goto C
	case 6:
		goto B
	case 7:
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if J == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o == 0 {
		goto a
	}
	if o == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12592(m, o)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn8957(m *base.Module) {
	return
}
func Fn8965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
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
func Fn8966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, d, e, f, i, b, g int32
	h = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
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
func Fn8967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, e, f, j, b, g, k, h int32
	i = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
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
		k = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[212])))
		h = k
	} else {
		h = 2
	}
	return h
}
func Fn8968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, e, f, h, b, i int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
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
func Fn8969(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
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
func Fn8971(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	c = *(*int32)(unsafe.Add(a, uint32(b+552)))
	return c
}
func Fn9000(m *base.Module, l0 int32, l1 int32) int32 {
	return 6
}
func Fn9001(m *base.Module, l0 int32, l1 int32) int32 {
	return 0
}
func Fn9038(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3750763034362895579
	return
}
func Fn9040(m *base.Module, l0 int32) int64 {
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
func Fn9045(m *base.Module, l0 int32) int32 {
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
func Fn9046(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn7287(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5623(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9057(m *base.Module) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+244)))
	m.G0 = b + 16
	return f
}
func Fn9060(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 2
	*(*int32)(unsafe.Add(b, uint32(l0+244))) = a
	return a
}
func Fn9061(m *base.Module) int32 {
	a := m.M
	var f, b, c, d, g, h, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c+28)))
	g = *(*int32)(unsafe.Add(a, uint32(d+248)))
	if g == 0 {
		h = *(*int32)(unsafe.Add(a, uint32(d+244)))
		e = h
	} else {
		e = 2
	}
	m.G0 = b + 16
	return e
}
func Fn9063(m *base.Module, l0 int32) int32 {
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
func Fn9096(m *base.Module, l0 int32) int32 {
	return 12
}
func Fn9097(m *base.Module, l0 int32) int32 {
	return 28
}
func Fn9116(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn9194(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(8) << (uint(c) % 32)
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[63])))
		e = int32(int64(f<<2) + int64(d))
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn5720(m, g, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9195(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[63])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b)+int64(int32(8)<<(uint(a)%32))) - 24
}
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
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
	q = Fn5502(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto k
	}
	goto g
i:
	l = 4
	goto j
}
func Fn9199(m *base.Module, l0 int32) int32 {
	c := m.M
	var o, a, p int32
	var d, f, b, g, h, e, i, j, k, l, n, q, r int64
	o = m.G0
	a = o - 16
	m.G0 = a
	p = *(*int32)(unsafe.Add(c, _consts[183]))
	d = base.I64_extend_i32_u(p+l0) + 2198850233
	f = 0
	b = 32
	g = 772520036
	h = int64(uint64(d) >> (uint(b) % 64))
	e = 4294967295
	i = 3924458997
	j = d & e
	k = i * j
	l = int64(uint64(k)>>(uint(b)%64)) + i*h
	n = j*g + l&e
	*(*int64)(unsafe.Add(c, uint32(a)+8)) = d*f + f + g*h + int64(uint64(l)>>(uint(b)%64)) + int64(uint64(n)>>(uint(b)%64))
	*(*int64)(unsafe.Add(c, uint32(a))) = k&e | n<<(uint(b)%64)
	q = *(*int64)(unsafe.Add(c, uint32(a)))
	r = *(*int64)(unsafe.Add(c, uint32(a)+8))
	m.G0 = a + 16
	return base.I32_wrap_i64(q ^ r)
}
func Fn9205(m *base.Module) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[213]))
	d = *(*int32)(unsafe.Add(b, _consts[214]))
	if d != 0 {
		a = c
	} else {
		a = 0
	}
	return a
}
func Fn9206(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[215]))
	return a
}
func Fn9211(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var h, b, c, d, e, f int32
	h = *(*int32)(unsafe.Add(g, _consts[216]))
	b = l0
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = c + 1
		e = 524287
		f = *(*int32)(unsafe.Add(g, uint32(h+b&e*20+12)))
		if f != e {
			b = f
			c = d
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return d
}
func Fn9225(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, h, b, e, f, i, j, g, k, c int32
	d = 0
	h = *(*int32)(unsafe.Add(a, _consts[216]))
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
func Fn9226(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, b, e, h, i, f, j, d int32
	c = 20
	g = *(*int32)(unsafe.Add(a, _consts[216]))
	b = *(*int32)(unsafe.Add(a, uint32(g+l0&524287*c)))
	if b == 0 {
		d = c
	} else {
		if b&1 != 0 {
			d = c
		} else {
			e = b + 20
			h = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
			if h&1 == 0 {
				i = *(*int32)(unsafe.Add(a, uint32(e)))
				f = i
			} else {
				f = e
			}
			j = *(*int32)(unsafe.Add(a, uint32(f+4)))
			d = j + 20
		}
	}
	return d
}
func Fn9229(m *base.Module) {
	return
}
func Fn9234(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, d, a int32
	c = *(*int32)(unsafe.Add(b, _consts[213]))
	d = *(*int32)(unsafe.Add(b, _consts[214]))
	if d != 0 {
		a = c << 4
	} else {
		a = 0
	}
	return a
}
func Fn9235(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[217])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn9236(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 31 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[217])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn9240(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, c, f, g int32
	_ = f
	d = *(*int32)(unsafe.Add(a, _consts[119]))
	b = l0 << 2
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218])))
	c = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[218]))) = e + c
	f = 20117772
	g = *(*int32)(unsafe.Add(a, _consts[161]))
	*(*int32)(unsafe.Add(a, _consts[161])) = g + c
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[119])) = 28
	} else {
		switch l0 - 9 {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[119])) = 28
		default:
			*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[219]))) = 4347
		}
	}
	*(*int32)(unsafe.Add(a, _consts[119])) = d
	return
}
func Fn9241(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[161]))
	return a
}
func Fn9248(m *base.Module) {
	a := m.M
	var c, d, b int32
	_ = c
	switch int32(-7) {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[119])) = 28
		b = 4355
	default:
		c = 8
		d = *(*int32)(unsafe.Add(a, _consts[220]))
		*(*int32)(unsafe.Add(a, _consts[220])) = 4348
		b = d
	}
	if b == 4347 {
		switch int32(-7) {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[119])) = 28
		default:
			*(*int32)(unsafe.Add(a, _consts[220])) = 0
		}
	} else {
	}
	return
}
func Fn9260(m *base.Module, l0 int32) {
	return
}
func Fn9261(m *base.Module, l0 int32) int32 {
	var a int32
	switch l0 - 1 {
	case 0, 1, 2, 9, 11, 13, 14, 16:
		a = 4347
		goto a
	default:
	case 6:
		goto b
	case 10:
		goto c
	case 12, 30:
		goto d
	}
	a = 0
a:
	return a
d:
	return 4360
c:
	return 4358
b:
	return 4356
}
func Fn9264(m *base.Module) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9285(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9293(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, e, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 5 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		c = int32(int64(f) + int64(int32(12)<<(uint(b)%32)))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[63])))
			d = g << 2
			if d == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), d)
			}
		}
	}
	e = l0 + 3
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = h + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
	return
}
func Fn9294(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[63])))
		d = f << 2
	} else {
		d = 0
	}
	m.StepsLeft = a - 1
	Fn5720(m, e, int32(int64(d)+int64(int32(12)<<(uint(c)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9295(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[63])))
		d = f << 2
	} else {
		d = 0
	}
	m.StepsLeft = a - 1
	Fn5720(m, e, int32(int64(d)+int64(int32(12)<<(uint(c)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, l0, 24)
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
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[63])))
		b = d << 2
	} else {
		b = 0
	}
	return int32(int64(b) + int64(int32(12)<<(uint(a)%32)))
}
func Fn9297(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[63])))
		b = d << 2
	} else {
		b = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(b)) + 24
}
func Fn9325(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = l1*1520566272 | int32(uint32(l1*-862048943)>>15) ^ l0
	return int32(uint32(a*461845907)>>21) | a*967612416
}
func Fn9326(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = l0 + l1
	b = int32(uint32(a*-862048943)>>15) | a*1520566272 ^ l0
	return int32(uint32(b*461845907)>>21) | b*967612416
}
func Fn9327(m *base.Module, l0 int32) int32 {
	var a, b, c int32
	a = 16
	b = (int32(uint32(l0)>>(uint(a)%32)) ^ l0) * -2048144789
	c = (int32(uint32(b)>>13) ^ b) * -1028477387
	return int32(uint32(c)>>(uint(a)%32)) ^ c
}
func Fn9328(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn9331(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn9332(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn9340(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn9341(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, e, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 5 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		c = int32(int64(f) + int64(int32(8)<<(uint(b)%32)))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[63])))
			d = g << 2
			if d == 0 {
			} else {
				base.MemoryFill(m, c, int32(0), d)
			}
		}
	}
	e = l0 + 3
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = h + 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
	return
}
func Fn9342(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(8) << (uint(c) % 32)
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[63])))
		e = int32(int64(f<<2) + int64(d))
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn5720(m, g, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9343(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, f, e, g int32
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	d = int32(8) << (uint(c) % 32)
	if 5 <= uint32(c) {
		f = *(*int32)(unsafe.Add(b, uint32(c<<3)+uint32(_consts[63])))
		e = int32(int64(f<<2) + int64(d))
	} else {
		e = d
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	m.StepsLeft = a - 1
	Fn5720(m, g, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, l0, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9344(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, b int32
	a = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	if 5 <= uint32(a) {
		d = *(*int32)(unsafe.Add(c, uint32(a<<3)+uint32(_consts[63])))
		b = d<<2 + 24
	} else {
		b = 24
	}
	return int32(int64(b) + int64(int32(8)<<(uint(a)%32)))
}
func Fn9359(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9360(m *base.Module, l0 int32) int32 {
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
func Fn9361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	n := m.M
	var d, e, b, c, h, i, j, k, f, g, l int32
	d = l0
	e = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(n, uint32(d))))
	c = int32(*(*uint8)(unsafe.Add(n, uint32(e))))
	if c != 0 {
		goto b
	}
	h = 0
c:
	if h == 0 {
		goto d
	}
	k = 1
	if uint32((b-65)&255) < 26 {
		goto e
	}
	f = b
f:
	if uint32((c-65)&255) < 26 {
		goto g
	}
	g = c
h:
	if f == g&255 {
		d = d + k
		e = e + k
		goto a
	}
	if base.I32_extend8_s(g) < base.I32_extend8_s(f) {
		goto i
	}
	l = -1
j:
	m.StepsLeft = a
	return l
b:
	h = b
	goto c
d:
	if c&255 != 0 {
		goto k
	}
	i = 0
l:
	if b != 0 {
		goto m
	}
	j = i
n:
	m.StepsLeft = a
	return j
k:
	i = -1
	goto l
m:
	j = 1
	goto n
e:
	f = b | 32
	goto f
g:
	g = c | 32
	goto h
i:
	l = 1
	goto j
}
func Fn9362(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var d, c, b, e, f, g, h int32
	d = int32(*(*uint8)(unsafe.Add(i, uint32(l0))))
	if d == 0 {
		m.StepsLeft = a
		return -2128831035
	}
	c = l0 + 1
	b = d
	e = -2128831035
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		if uint32((b-65)&255) < 26 {
			f = b | 32
		} else {
			f = b
		}
		g = (f ^ e) * 16777619
		h = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
		if h != 0 {
			c = c + 1
			b = h
			e = g
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return g
}
func Fn9364(m *base.Module, l0 int32) int32 {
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
func Fn9370(m *base.Module, l0 int32) {
	return
}
func Fn9371(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5720(m, c, d<<3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9372(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a<<3 + 20
}
func Fn9373(m *base.Module, l0 int32) int32 {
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
func Fn9374(m *base.Module, l0 int32) int32 {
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
func Fn9375(m *base.Module, l0 int32) {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 12288
	if a&b != b {
		*(*int32)(unsafe.Add(c, uint32(l0))) = a | 131072
	} else {
	}
	return
}
func Fn9381(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn9398(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[221]))
	return base.B2i32(l0 == a)
}
func Fn9450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9593(m *base.Module, l0 int32) int32 {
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
func Fn9757(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16861388, 19474400)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn9765(m *base.Module, l0 int32) {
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
			Fn5720(m, b, e+12)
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
func Fn9773(m *base.Module, l0 int32) {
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
		Fn5720(m, c, d)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9779(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&1040384 != 0 {
		return int32(uint32(a)>>13) & 127
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return c
}
func Fn9839(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn9811(m)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn9843(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, h, i, j, k, l, n, c, o, d, p, q, e, r, f, s int32
	var t, u, v, w int32
	g = m.G1
	if g == 2 {
		goto c
	}
	c = 0
d:
	o = m.G1
	d = 0
	if base.B2i32(o == d)|base.B2i32(c == d) != 0 {
		goto e
	}
f:
	q = m.G1
	if base.B2i32(q == 0)|base.B2i32(c == 1) != 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return
b:
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	u = m.G2
	v = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w + 4
	m.StepsLeft = b
	return
c:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	c = n
	goto d
e:
	m.StepsLeft = b - 1
	Fn5596(m, 20082984)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == 1 {
		f = 0
		goto b
	}
	goto f
g:
	m.StepsLeft = b - 1
	Fn5596(m, 20082988)
	a = m.M
	b = m.StepsLeft
	e = 1
	r = m.G1
	if r == e {
		f = e
		goto b
	}
	goto a
	goto a
}
func Fn9845(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(b, _consts[62]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	j = *(*int32)(unsafe.Add(b, _consts[8]))
	if j == 0 {
		goto f
	}
	c = j
g:
	if c == 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[10]))
	if p != 0 {
		e = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, r, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn9863(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[222]))
	return base.B2i32(l0 == a)
}
func Fn9875(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[185]))
	return a - 1
}
func Fn9876(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 10) & base.B2i32(174 < uint32(l0))
}
func Fn9877(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 12) & base.B2i32(174 < uint32(l0))
}
func Fn9878(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 2) & base.B2i32(174 < uint32(l0))
}
func Fn9879(m *base.Module, l0 int32) int32 {
	var a int32
	if l0 != 146 {
		a = base.B2i32(l0&14 == 8) & base.B2i32(174 < uint32(l0))
	} else {
		a = 1
	}
	return a
}
func Fn9880(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(174 < uint32(l0))
}
func Fn9881(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, b int32
	if l0&255 == 14 {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0+20)))
	a = c
b:
	b = base.B2i32(a&14 == 10)
c:
	return b
a:
	if uint32(l0) < 44800 {
		b = 0
		goto c
	}
	a = int32(uint32(l0) >> 8)
	goto b
}
func Fn9882(m *base.Module, l0 int32) int32 {
	d := m.M
	var c, a, b int32
	if l0&255 == 14 {
		goto a
	}
	c = *(*int32)(unsafe.Add(d, uint32(l0+20)))
	a = c
b:
	b = base.B2i32(a&14 == 8)
c:
	return b
a:
	if uint32(l0) < 44800 {
		b = 0
		goto c
	}
	a = int32(uint32(l0) >> 8)
	goto b
}
func Fn9898(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn9899(m *base.Module, l0 int32) {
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
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	if t != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn12592(m, e)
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
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn12592(m, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = k + 16
	m.StepsLeft = b
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == 0 {
		goto g
	}
	c = o
h:
	if c == 0 {
		f = c
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	if v != 0 {
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+328)))
	m.StepsLeft = b - 1
	Fn5620(m, w, e)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn5502(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, x, e)
	a = m.M
	b = m.StepsLeft
	goto c
g:
	m.StepsLeft = b - 1
	i = Fn10996(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == 0 {
		goto i
	}
	d = q
j:
	if d == 0 {
		g = d
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	if B != 0 {
		g = d
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+328)))
	m.StepsLeft = b - 1
	Fn5620(m, C, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	D = Fn5502(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5620(m, D, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	m.StepsLeft = b - 1
	l = Fn10996(m)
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
func Fn9900(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn9901(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 16
}
func Fn9909(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn9910(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a << 3
}
func Fn9928(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16849844, 19475488)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn9934(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	goto d
e:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto f
	}
	c = i
g:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn9936(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, k, l, e, n, h, f, g, i, o, c, p, q, d, r int32
	j = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(b, uint32(l0)))
	m.StepsLeft = a - 1
	Fn5720(m, j, k<<2)
	b = m.M
	a = m.StepsLeft
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[62]))
	if n != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = e + 16
	m.StepsLeft = a
	return
c:
	h = *(*int32)(unsafe.Add(b, _consts[8]))
	if h == 0 {
		goto d
	}
	c = h
e:
	if c == 0 {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[10]))
	if p != 0 {
		d = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, q, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	r = Fn5502(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, r, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	f = Fn10996(m)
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
func Fn9937(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<2 + 8
}
func Fn9938(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, p, f, q, v, g, w, h, x, i, r, j, s, y, d int32
	var z, k, A, B, l, c, C, D, E, F, G, t, H, n, u int32
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e < o {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	p = o
	f = e
	q = e
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = v + f
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w != 0 {
		goto h
	}
	n = p
i:
	u = q + 1
	if u < n {
		p = n
		f = f + 4
		q = u
		goto g
	}
	goto f
h:
	h = 0
	x = m.G0
	i = x - 16
	m.G0 = i
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if r == h {
		goto j
	}
	d = r
k:
	if d != 0 {
		goto l
	}
b:
	k = d
c:
	m.StepsLeft = b - 1
	A = Fn5502(m, k)
	a = m.M
	b = m.StepsLeft
	l = A
m:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if C == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	if E == l {
		goto d
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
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
	*(*int32)(unsafe.Add(a, uint32(g))) = t
a:
	m.G0 = i + 16
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = H
	goto i
n:
	B = *(*int32)(unsafe.Add(a, uint32(d+328)))
	l = B
	goto m
j:
	m.StepsLeft = b - 1
	j = Fn10996(m)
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
	d = y
	goto k
l:
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	if z == 0 {
		goto n
	}
	goto b
	goto b
}
func Fn9940(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	if l0 != 0 {
		c = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		m.StepsLeft = a - 1
		Fn5720(m, l0, c<<3+8)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn9941(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 8
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a<<3 + 8
}
func Fn9942(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, r, d, l, f, s, g, n, h, o, t, e, u, i, v, w int32
	var j, c, x, y, z, A, B, p, q, C int32
	k = 0
	if l0 == k {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto b
	}
	d = l0 + 12
	l = k
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d == 4 {
		goto b
	}
	f = 0
	s = m.G0
	g = s - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if n == f {
		goto g
	}
	e = n
h:
	if e != 0 {
		goto i
	}
c:
	i = e
d:
	m.StepsLeft = b - 1
	v = Fn5502(m, i)
	a = m.M
	b = m.StepsLeft
	j = v
j:
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if x == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	z = *(*int32)(unsafe.Add(a, uint32(y+36)))
	if z == j {
		goto e
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if A&128 == 0 {
		goto a
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&31 != 30 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if p == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p
a:
	m.G0 = g + 16
	q = l + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(q) < uint32(C) {
		d = d + 8
		l = q
		goto f
	}
b:
	m.StepsLeft = b
	return
k:
	w = *(*int32)(unsafe.Add(a, uint32(e+328)))
	j = w
	goto j
g:
	m.StepsLeft = b - 1
	h = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h == 0 {
		i = f
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if o == 0 {
		i = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(o+12)))
	e = t
	goto h
i:
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	if u == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn9943(m *base.Module) {
	return
}
func Fn9945(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9946(m *base.Module, l0 int32) {
	return
}
func Fn9947(m *base.Module, l0 int32) {
	return
}
func Fn9948(m *base.Module, l0 int32) {
	return
}
func Fn9950(m *base.Module, l0 int32) {
	return
}
func Fn9951(m *base.Module, l0 int32) {
	return
}
func Fn9952(m *base.Module, l0 int32) {
	return
}
func Fn9953(m *base.Module, l0 int32) {
	return
}
func Fn9954(m *base.Module, l0 int32) {
	return
}
func Fn9955(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9956(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		if b == 0 {
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			*(*int32)(unsafe.Add(a, _consts[141])) = b
			*(*int32)(unsafe.Add(a, uint32(c+228))) = b
		}
	}
	*(*int32)(unsafe.Add(a, _consts[223])) = l0
	return
}
func Fn9957(m *base.Module) {
	return
}
func Fn9958(m *base.Module, l0 int32) {
	return
}
func Fn9959(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn9960(m *base.Module, l0 int32) {
	return
}
func Fn9961(m *base.Module, l0 int32) {
	return
}
func Fn9962(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn9963(m *base.Module, l0 int32) {
	return
}
func Fn9964(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9965(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9966(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, n, o, p, q, r, s, t, u, f, g, v, w, x, y, z int32
	var h, A, B, d, c, C, D, E, F, G, H, I, i, J, K, j int32
	var L, k, N, O, P, Q, R, S, T, U, l, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae int32
	e = 0
	n = m.G1
	o = m.G1
	if o == 2 {
		goto a
	}
	f = e
b:
	if base.B2i32(n == e)|base.B2i32(f == 0) != 0 {
		goto c
	}
d:
	Z = m.G1
	if Z == 0 {
		goto e
	}
	m.StepsLeft = b
	return
f:
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = 0
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae + 4
	m.StepsLeft = b
	return
a:
	p = m.G2
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = r - 4
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	f = u
	goto b
c:
	g = 0
	v = m.G1
	if v == 2 {
		goto g
	}
	d = 16883389
	c = g
h:
	C = m.G1
	if C == 2 {
		goto i
	}
	i = g
j:
	J = m.G1
	if J == 0 {
		goto k
	}
l:
	L = m.G1
	k = 0
	if base.B2i32(L == k)|base.B2i32(i == k) != 0 {
		goto m
	}
n:
	O = m.G1
	if O == 0 {
		goto o
	}
p:
	Y = m.G1
	if Y == 1 {
		goto f
	}
	goto d
g:
	w = m.G2
	x = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(w))) = y - 8
	z = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	B = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = A
	c = B
	goto h
q:
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = 0
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 4
	U = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X + 8
	goto p
i:
	D = m.G2
	E = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(D))) = F - 4
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	i = I
	goto j
k:
	K = m.G0
	j = K - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	goto l
m:
	m.StepsLeft = b - 1
	Fn4987(m, d, c)
	a = m.M
	b = m.StepsLeft
	N = m.G1
	if N == 1 {
		goto q
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9968(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn9969(m *base.Module) int32 {
	return 0
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32) {
	return
}
func Fn9971(m *base.Module, l0 int32) {
	return
}
func Fn9972(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 19475808 {
		e = 6
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn9977(m *base.Module) int32 {
	c := m.M
	var d, a, b int32
	d = m.G0
	a = d - 16
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, _consts[141]))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b
	m.G0 = a + 16
	return b
}
func Fn9998(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16908606, 19475872)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn10006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a << 14 >> 31 & 6
}
func Fn10029(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	return 2
}
func Fn10047(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	return
}
func Fn10048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(c+100))) = b
	return
}
func Fn10049(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var f, d, g, j, c, k, h, l, e, n, i int32
	f = l0
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f+20)))
	g = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if g != 3 {
		goto c
	}
	j = *(*int32)(unsafe.Add(b, uint32(d+4)))
	f = j
	goto b
a:
	m.StepsLeft = a
	return 0
d:
	c = *(*int32)(unsafe.Add(b, uint32(d+8)))
	if c == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if k&2 == 0 {
		goto e
	}
	i = c
f:
	m.StepsLeft = a
	return i
c:
	if g-2 != 0 {
		goto d
	}
	goto a
e:
	h = c
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	l = *(*int32)(unsafe.Add(b, uint32(h-4)))
	e = l & -4
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if n&2 == 0 {
		h = e
		goto g
	}
	i = e
	goto f
}
func Fn10064(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a - 4
	return
}
func Fn10069(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var i, f, d, e, g, c, j int32
	var h, k int64
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	h = *(*int64)(unsafe.Add(a, uint32(i+192)))
	f = l0 + 152
	k = *(*int64)(unsafe.Add(a, uint32(f)))
	if h != k {
		goto b
	}
c:
	e = l0 + 132
	g = e
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != c {
		goto e
	}
a:
	m.StepsLeft = b
	return base.B2i32(c != e)
b:
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	d = l0 + 132
	*(*int32)(unsafe.Add(a, uint32(l0+136))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto c
e:
	j = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if j == 2 {
		g = c
		goto d
	}
	goto a
	goto a
}
func Fn10080(m *base.Module) int32 {
	d := m.M
	var a, c, e, b int32
	a = 0
	c = *(*int32)(unsafe.Add(d, _consts[223]))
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
func Fn10089(m *base.Module, l0 int32) int32 {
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
func Fn10090(m *base.Module, l0 int32) int32 {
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
func Fn10099(m *base.Module) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.G0 = b + 16
	return f
}
func Fn10105(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn10108(m *base.Module) {
	return
}
func Fn10109(m *base.Module) {
	return
}
func Fn10110(m *base.Module) {
	return
}
func Fn10111(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	c = *(*int32)(unsafe.Add(a, uint32(b+560)))
	return c
}
func Fn10124(m *base.Module) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, _consts[141]))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	m.G0 = a + 16
	return
}
func Fn10128(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, d, g, h, e, i, j int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c == 0 {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		g = *(*int32)(unsafe.Add(a, uint32(d+28)))
		h = *(*int32)(unsafe.Add(a, uint32(g+12)))
		e = h
	} else {
		e = c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+232)))
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	m.G0 = b + 16
	return j
}
func Fn10129(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, f int32
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	e = *(*int32)(unsafe.Add(a, uint32(c+28)))
	f = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.G0 = b + 16
	return f
}
func Fn10130(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, D, E, F, G, H, I, J, K, n, f, L, N, O, P, Q int32
	var o, R, S, p, q, T, U, V, W, X, Y, Z, g, aa, ab, h int32
	var r, s, t, u, ac, i, ad, j, c, ae, af, d, ag, v, w, ah int32
	var ai, e, aj, x, ak, k, al, y, am, an, z, A, B, ao, ap, aq int32
	var ar, as, at, C, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	l = 0
	D = m.G1
	E = m.G1
	if E == 2 {
		goto d
	}
	n = l
e:
	if base.B2i32(D == l)|base.B2i32(n == 0) != 0 {
		goto f
	}
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	m.StepsLeft = b
	return 0
d:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	n = K
	goto e
f:
	f = 0
	L = m.G1
	if L == 2 {
		goto j
	}
	p = f
	q = f
k:
	T = m.G1
	if T == 2 {
		goto l
	}
	g = f
m:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	j = p
	c = q
o:
	ae = m.G1
	if ae == 0 {
		goto p
	}
	d = j
q:
	ag = m.G1
	v = 0
	if base.B2i32(ag == v)|base.B2i32(g == v) != 0 {
		goto r
	}
s:
	ai = m.G1
	if ai == 0 {
		goto t
	}
	e = d
u:
	aj = m.G1
	if aj == 0 {
		goto v
	}
	k = c
w:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	an = m.G1
	if an == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	ax = m.G1
	if ax == 1 {
		goto i
	}
	goto g
j:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 8
	Q = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = S
	q = R
	goto k
b:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = B
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = z
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 8
	goto a
l:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = Z
	goto m
n:
	ab = m.G0
	h = ab - 16
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	if r != 0 {
		i = r
		goto c
	}
	m.StepsLeft = b - 1
	s = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if u == t {
		i = t
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u+12)))
	i = ac
c:
	m.StepsLeft = b - 1
	ad = Fn8245(m, i)
	a = m.M
	b = m.StepsLeft
	j = h
	c = base.B2i32(ad != 1)
	goto o
p:
	if c != 0 {
		e = j
		goto u
	}
	af = *(*int32)(unsafe.Add(a, _consts[224]))
	d = af
	goto q
r:
	w = 0
	m.StepsLeft = b - 1
	Fn4959(m, d, 16826060, w)
	a = m.M
	b = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		z = d
		A = c
		B = w
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.StepsLeft = b - 1
	x = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	ak = *(*int32)(unsafe.Add(a, uint32(x+28)))
	k = ak
	goto w
x:
	m.StepsLeft = b - 1
	Fn10056(m, k, 3)
	a = m.M
	b = m.StepsLeft
	y = 1
	am = m.G1
	if am == y {
		z = e
		A = k
		B = y
		goto b
	}
	goto y
z:
	m.G0 = e + 16
	goto a
h:
	m.StepsLeft = b
	return 2
}
func Fn10135(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d = 16
	g = *(*int32)(unsafe.Add(a, uint32(f+d)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+200))))
	m.G0 = b + d
	return h << 30 >> 31 & 6
}
func Fn10136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, i, e, j int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = *(*int32)(unsafe.Add(a, uint32(c+28)))
	h = *(*int32)(unsafe.Add(a, uint32(g+16)))
	d = h + 200
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l1&-3 != 0 {
		e = 2
	} else {
		e = 0
	}
	j = i&253 | e
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j)
	m.G0 = b + 16
	return l1
}
func Fn10137(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, c, f, d, g, h int32
	e = m.G0
	b = e - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(c+28)))
	d = 16
	g = *(*int32)(unsafe.Add(a, uint32(f+d)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+200))))
	m.G0 = b + d
	return h << 29 >> 31 & 6
}
func Fn10138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, i, e, j int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = *(*int32)(unsafe.Add(a, uint32(c+28)))
	h = *(*int32)(unsafe.Add(a, uint32(g+16)))
	d = h + 200
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l1&-3 != 0 {
		e = 4
	} else {
		e = 0
	}
	j = i&251 | e
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j)
	m.G0 = b + 16
	return l1
}
func Fn10139(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, c, d, g, e, h, i int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = 28
	g = *(*int32)(unsafe.Add(a, uint32(c+d)))
	e = 16
	h = *(*int32)(unsafe.Add(a, uint32(g+e)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+200))))
	m.G0 = b + e
	return i << (uint(d) % 32) >> 31 & 6
}
func Fn10140(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, c, g, h, d, i, e, j int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	g = *(*int32)(unsafe.Add(a, uint32(c+28)))
	h = *(*int32)(unsafe.Add(a, uint32(g+16)))
	d = h + 200
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if l1&-3 != 0 {
		e = 8
	} else {
		e = 0
	}
	j = i&247 | e
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(j)
	m.G0 = b + 16
	return l1
}
func Fn10189(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	c = *(*int32)(unsafe.Add(a, uint32(b+572)))
	return c
}
func Fn10195(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n int64
	var o, f, d, j, p, q, g, r, k, h, i, l, s, c, t, u int32
	var e, v int32
	n = *(*int64)(unsafe.Add(b, uint32(l0)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	f = o + 208
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = *(*int32)(unsafe.Add(b, uint32(f)))
	if d != 0 {
		goto e
	}
f:
	if d == 0 {
		goto c
	}
	j = l0 + 12
	p = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(f))) = p
	*(*int32)(unsafe.Add(b, uint32(j))) = 0
c:
	q = m.G0
	g = q - 16
	m.G0 = g
	if l0 == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(b, _consts[62]))
	if r != 0 {
		goto g
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = g + 16
	m.StepsLeft = a
	return
e:
	if l0 != d {
		f = d + 12
		goto d
	}
	goto f
g:
	k = *(*int32)(unsafe.Add(b, _consts[8]))
	if k == 0 {
		goto h
	}
	c = k
i:
	if c == 0 {
		e = c
		goto a
	}
	t = *(*int32)(unsafe.Add(b, _consts[10]))
	if t != 0 {
		e = c
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, u, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	v = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, v, l0)
	b = m.M
	a = m.StepsLeft
	goto b
h:
	m.StepsLeft = a - 1
	h = Fn10996(m)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = h
	i = 0
	if h == i {
		e = i
		goto a
	}
	l = *(*int32)(unsafe.Add(b, uint32(h+28)))
	if l == 0 {
		e = i
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(l+12)))
	c = s
	goto i
}
func Fn10196(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10198(m *base.Module, l0 int32) {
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
		Fn5720(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 40)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10199(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 40
}
func Fn10203(m *base.Module, l0 int32) {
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
		Fn5720(m, c, d<<2)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 56)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10204(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a<<2 + 56
}
func Fn10205(m *base.Module, l0 int32) int32 {
	return 16
}
func Fn10207(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(a, _consts[8]))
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
	s = Fn5502(m, h)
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
	u = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	if r == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn10210(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, g, f, d, c, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	f = 3
	if g&f == f {
		goto a
	}
	d = e + 220
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != h {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
a:
	m.StepsLeft = b
	return 2
}
func Fn10218(m *base.Module, l0 int32) {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, _consts[225])) = a
	*(*uint8)(unsafe.Add(b, _consts[226])) = uint8(a)
	return
}
func Fn10317(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16783940, 19477136)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn10335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	j := m.M
	var g, h, a, c, d, e, f, b, i int32
	if l0 < 0 {
		g = base.I32_rem_u_s(l0^-1, int32(400))
		a = 399 - g
	} else {
		h = base.I32_rem_u_s(l0, int32(400))
		a = h
	}
	if a&3 != 0 {
		b = 19478784
	} else {
		c = a + 1900
		d = 100
		e = base.I32_div_u_s(c, d)
		if c != e*d {
			b = 19478752
		} else {
			if e&3 != 0 {
				f = 19478784
			} else {
				f = 19478752
			}
			b = f
		}
	}
	i = int32(*(*int16)(unsafe.Add(j, uint32(b+l1<<1))))
	return l2 + i
}
func Fn10350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn5720(m, l1, 16)
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn10369(m *base.Module, l0 int32) int32 {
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
func Fn10370(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, b, d, e, i, j, k, f, c, l, n, o int32
	if l2 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0+60)))
		if g == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			b = *(*int32)(unsafe.Add(a, uint32(h)))
			d = 36
			e = b + d
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			j = *(*int32)(unsafe.Add(a, uint32(i+d)))
			if 9 <= j {
				k = *(*int32)(unsafe.Add(a, uint32(e)))
				f = k
			} else {
				f = e
			}
			c = b + 32
			if l2 != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				n = *(*int32)(unsafe.Add(a, uint32(b+28)))
				base.MemoryCopy(m, l1, l+(f+n)-l2, l2)
			} else {
			}
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = o - l2
		}
	}
	return
}
func Fn10431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var k, l, e, a, c, o, f, g, h, n, i, j int32
	k = 0
	if l1 == k {
		goto c
	}
	e = l1
	a = l0
	c = k
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	f = int32(*(*int8)(unsafe.Add(d, uint32(o)+uint32(_consts[227]))))
	if f == -1 {
		i = a
		j = c
		goto b
	}
	if 7 < f {
		i = a
		j = c
		goto b
	}
	g = a + 1
	h = c<<3 + f
	if e < 0 {
		a = g
		c = h
		goto a
	}
	n = e - 1
	if n != 0 {
		e = n
		a = g
		c = h
		goto a
	}
	i = g
	j = h
b:
	*(*int32)(unsafe.Add(d, uint32(l2))) = i - l0
	m.StepsLeft = b
	return j
c:
	l = 0
	*(*int32)(unsafe.Add(d, uint32(l2))) = l
	m.StepsLeft = b
	return l
}
func Fn10433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	d := m.M
	var k, l, e, a, c, o, f, g, h, n, i, j int32
	k = 0
	if l1 == k {
		goto c
	}
	e = l1
	a = l0
	c = k
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = int32(*(*uint8)(unsafe.Add(d, uint32(a))))
	f = int32(*(*int8)(unsafe.Add(d, uint32(o)+uint32(_consts[227]))))
	if f == -1 {
		i = a
		j = c
		goto b
	}
	if 15 < f {
		i = a
		j = c
		goto b
	}
	g = a + 1
	h = c<<4 + f
	if e < 0 {
		a = g
		c = h
		goto a
	}
	n = e - 1
	if n != 0 {
		e = n
		a = g
		c = h
		goto a
	}
	i = g
	j = h
b:
	*(*int32)(unsafe.Add(d, uint32(l2))) = i - l0
	m.StepsLeft = b
	return j
c:
	l = 0
	*(*int32)(unsafe.Add(d, uint32(l2))) = l
	m.StepsLeft = b
	return l
}
func Fn10448(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b int32
	m.StepsLeft = a - 1
	b = Fn12590(m, int32(int64(int32(4)<<(uint(l0)%32))+int64(int32(20))))
	c = m.M
	a = m.StepsLeft
	if b != 0 {
		*(*int32)(unsafe.Add(c, uint32(b+8))) = int32(1) << (uint(l0) % 32)
		*(*int32)(unsafe.Add(c, uint32(b+4))) = l0
		*(*int64)(unsafe.Add(c, uint32(b+12))) = 0
	} else {
	}
	m.StepsLeft = a
	return b
}
func Fn10452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, h, e, i, j int32
	m.StepsLeft = a - 1
	c = Fn12590(m, l2)
	b = m.M
	a = m.StepsLeft
	if c == 0 {
	} else {
		f = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
		*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(f)
		if f != 0 {
			d = l0 + 1
			g = c
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				h = 1
				e = g + h
				i = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
				*(*uint8)(unsafe.Add(b, uint32(e))) = uint8(i)
				if i != 0 {
					d = d + h
					g = e
					continue
				}
				break
				break
			}
			j = e
		} else {
			j = c
		}
		if l1 == 0 {
		} else {
			*(*int32)(unsafe.Add(b, uint32(l1))) = j
		}
	}
	m.StepsLeft = a
	return c
}
func Fn10465(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, h, e, f, d, g int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	h = *(*int32)(unsafe.Add(b, uint32(c)))
	e = h - 1
	*(*int32)(unsafe.Add(b, uint32(c))) = e
	if e == 0 {
		f = *(*int32)(unsafe.Add(b, uint32(c+28)))
		if f != 0 {
			d = f
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				g = *(*int32)(unsafe.Add(b, uint32(d+12)))
				m.StepsLeft = a - 1
				Fn5720(m, d, 16)
				b = m.M
				a = m.StepsLeft
				if g != 0 {
					d = g
					continue
				}
				break
				break
			}
		} else {
		}
		m.StepsLeft = a - 1
		Fn5720(m, c, 40)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 12)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn10478(m *base.Module) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, f, d, g, e int32
	c = *(*int32)(unsafe.Add(b, _consts[228]))
	f = *(*int32)(unsafe.Add(b, uint32(c+20)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(d) {
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[63])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5720(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10488(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, d, k, l, n, f, t, g, o, h, p, u, e, v, i, w int32
	var x, j, c, y, z, A, B, C, q, r, D int32
	s = m.G0
	d = s - 16
	m.G0 = d
	k = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	n = d + 12
	f = 0
	t = m.G0
	g = t - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == f {
		goto f
	}
	e = o
g:
	if e != 0 {
		goto h
	}
c:
	i = e
d:
	m.StepsLeft = b - 1
	w = Fn5502(m, i)
	a = m.M
	b = m.StepsLeft
	j = w
i:
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if y == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	A = *(*int32)(unsafe.Add(a, uint32(z+36)))
	if A == j {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if B&128 == 0 {
		goto a
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&31 != 30 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if q == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q
a:
	m.G0 = g + 16
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if r == D {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
j:
	x = *(*int32)(unsafe.Add(a, uint32(e+328)))
	j = x
	goto i
f:
	m.StepsLeft = b - 1
	h = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h == 0 {
		i = f
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if p == 0 {
		i = f
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(p+12)))
	e = u
	goto g
h:
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	if v == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn10491(m *base.Module, l0 int32, l1 int32) int32 {
	return l1
}
func Fn10492(m *base.Module, l0 int32) {
	return
}
func Fn10493(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	if l1 == 0 {
		return 2
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	return a
}
func Fn10494(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l0
	return
}
func Fn10511(m *base.Module, l0 int32) {
	return
}
func Fn10512(m *base.Module, l0 int32) int32 {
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
	b = Fn9868(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if l1&268435456 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & -131078
	return
a:
	c = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d&1677197312 | l1&-1677197313
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 131072
	return
}
func Fn10572(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 != 53274 {
		goto b
	}
a:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
	if d&96 == 0 {
		c = l0
		goto c
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = e
c:
	return c
}
func Fn10573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&31 != 26 {
		goto a
	}
	if b&127002 == 53274 {
		goto a
	}
	if l1&268435456 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b & -131078
	return
a:
	c = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d&1677197312 | l1&-1677197313
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 131072
	return
}
func Fn10575(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a&31 != 26 {
		goto a
	}
	if a&127002 == 53274 {
		goto a
	}
	if l1&268435456 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = a & -131078
	return
a:
	*(*int32)(unsafe.Add(b, uint32(l0+8))) = l1
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0))) = a | 131072
	return
}
func Fn10585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	*(*int32)(unsafe.Add(a, uint32(l2))) = b + 8
	return 0
}
func Fn10628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10650(m *base.Module, l0 int32) int32 {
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
func Fn10668(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, c, d, g, h, i int32
	e = l0 + 16
	f = *(*int32)(unsafe.Add(b, uint32(e)))
	if f != e {
		c = f
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			d = *(*int32)(unsafe.Add(b, uint32(c)))
			g = 4
			h = c + g
			i = *(*int32)(unsafe.Add(b, uint32(h)))
			*(*int32)(unsafe.Add(b, uint32(d+g))) = i
			*(*int32)(unsafe.Add(b, uint32(i))) = d
			*(*int32)(unsafe.Add(b, uint32(h))) = c
			*(*int32)(unsafe.Add(b, uint32(c))) = c
			if d != e {
				c = d
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10669(m *base.Module, l0 int32) int32 {
	return 24
}
func Fn10671(m *base.Module, l0 int32) {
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
	Fn5720(m, l0, 44)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn10672(m *base.Module, l0 int32) int32 {
	return 44
}
func Fn10676(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[229]))
	return a
}
func Fn10677(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[229])) = l0
	return
}
func Fn10678(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn10679(m, 17014558)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn10682(m *base.Module, l0 int32) int32 {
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
func Fn10683(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return int32(uint32(c)>>10) & 1
}
func Fn10687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10697(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = l0 + 8
	c = *(*int32)(unsafe.Add(b, uint32(a)))
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 28
	return
}
func Fn10707(m *base.Module, l0 int32) int32 {
	e := m.M
	var c, b, d, a int32
	c = l0 & 3
	switch c - 1 {
	case 0:
		a = 0
		goto a
	default:
	case 2:
		goto c
	}
	if l0&255 != 14 {
		goto d
	}
b:
	return 2
a:
	return a
c:
	a = 1
	goto a
d:
	b = 3
	if l0 == 0 {
		a = b
		goto a
	}
	if c != 0 {
		a = b
		goto a
	}
	d = *(*int32)(unsafe.Add(e, uint32(l0)))
	if d&31 != 20 {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn10733(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn10746(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 4901
	return
}
func Fn10774(m *base.Module) {
	return
}
func Fn10781(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 2 <= uint32(c) {
	} else {
	}
	return 0
}
func Fn10782(m *base.Module, l0 int32) {
	return
}
func Fn10788(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn10791(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*int32)(unsafe.Add(b, uint32(l0))) = a
	return a
}
func Fn10804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, g, h, F, r, x, s, y, G, i, H, t, I, J, j, k int32
	var K, L, N, O, P, l, Q, R, z, S, e, f, T, u, A, v int32
	var B, U, n, V, w, W, X, o, p, Y, Z, aa, ab, ac, q, ad int32
	var ae, C, af, c, D, E int32
	var ag, ah int64
	if l3 == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 0
	F = m.G0
	r = F - 16
	m.G0 = r
	if g == h {
		e = h
		goto a
	}
	if g&3 != 0 {
		e = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if x == 0 {
		goto h
	}
	i = x
i:
	if i != 0 {
		goto j
	}
k:
	t = i
c:
	m.StepsLeft = b - 1
	I = Fn5502(m, t)
	a = m.M
	b = m.StepsLeft
	j = I
l:
	k = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if K == k {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	N = *(*int32)(unsafe.Add(a, uint32(L+36)))
	if N == j {
		goto d
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if O&128 == 0 {
		e = k
		goto a
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(j+1340)))
	if P == 0 {
		e = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l+28))))
	if Q&1 == 0 {
		e = k
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l+4)))
	z = base.I32_wrap_i64(int64(uint64(ag*base.I64_extend_i32_u(g-R)) >> 48))
	S = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(z)>>3)&8188+316)))
	e = int32(uint32(S^-1)>>(uint(z)%32)) & 1
a:
	m.G0 = r + 16
	if e != 0 {
		goto m
	}
	f = 0
	T = m.G0
	u = T - 16
	m.G0 = u
	if d == f {
		c = f
		goto b
	}
	if d&3 != 0 {
		c = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	if A == 0 {
		goto n
	}
	n = A
o:
	if n != 0 {
		goto p
	}
q:
	w = n
e:
	m.StepsLeft = b - 1
	W = Fn5502(m, w)
	a = m.M
	b = m.StepsLeft
	o = W
r:
	p = 0
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if Y == p {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+36)))
	if aa == o {
		goto f
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if ab&128 == 0 {
		c = p
		goto b
	}
f:
	ac = *(*int32)(unsafe.Add(a, uint32(o+1340)))
	if ac == 0 {
		c = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q+28))))
	if ad&1 == 0 {
		c = p
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(q+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(q+4)))
	C = base.I32_wrap_i64(int64(uint64(ah*base.I64_extend_i32_u(d-ae)) >> 48))
	af = *(*int32)(unsafe.Add(a, uint32(q+int32(uint32(C)>>3)&8188+316)))
	c = int32(uint32(af^-1)>>(uint(C)%32)) & 1
b:
	m.G0 = u + 16
	if c != 0 {
		goto s
	}
	D = d
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	if c != 0 {
		goto u
	}
	E = 1
v:
	m.StepsLeft = b
	return E
g:
	m.StepsLeft = b
	return 1
w:
	J = *(*int32)(unsafe.Add(a, uint32(i+328)))
	j = J
	goto l
h:
	m.StepsLeft = b - 1
	s = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = s
	if s == 0 {
		t = h
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if y == 0 {
		t = h
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(y+12)))
	i = G
	goto i
j:
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	if H == 0 {
		goto w
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 2
x:
	X = *(*int32)(unsafe.Add(a, uint32(n+328)))
	o = X
	goto r
n:
	m.StepsLeft = b - 1
	v = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	if v == 0 {
		w = f
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(v+28)))
	if B == 0 {
		w = f
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(B+12)))
	n = U
	goto o
p:
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	if V == 0 {
		goto x
	}
	goto q
s:
	D = f
	goto t
u:
	E = 2
	goto v
}
func Fn10806(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = c | 8388608
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 0 {
		b = 2
	} else {
		b = 0
	}
	return b
}
func Fn10807(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5720(m, l0, f*d+d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn10809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, q, j, n, k, o, r, f, s, l, t, u, g, h, v int32
	var w, x, y, z, i, A, B, p, C, d, D int32
	var E int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l3 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		m.StepsLeft = b
		return 0
	}
	e = 0
	q = m.G0
	j = q - 16
	m.G0 = j
	if c == e {
		d = e
		goto a
	}
	if c&3 != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if n == 0 {
		goto d
	}
	f = n
e:
	if f != 0 {
		goto f
	}
g:
	l = f
b:
	m.StepsLeft = b - 1
	t = Fn5502(m, l)
	a = m.M
	b = m.StepsLeft
	g = t
h:
	h = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if v == h {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	x = *(*int32)(unsafe.Add(a, uint32(w+36)))
	if x == g {
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	if y&128 == 0 {
		d = h
		goto a
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(g+1340)))
	if z == 0 {
		d = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i+28))))
	if A&1 == 0 {
		d = h
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(i+8)))
	B = *(*int32)(unsafe.Add(a, uint32(i+4)))
	p = base.I32_wrap_i64(int64(uint64(E*base.I64_extend_i32_u(c-B)) >> 48))
	C = *(*int32)(unsafe.Add(a, uint32(i+int32(uint32(p)>>3)&8188+316)))
	d = int32(uint32(C^-1)>>(uint(p)%32)) & 1
a:
	m.G0 = j + 16
	if d != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = D
	m.StepsLeft = b
	return 1
j:
	u = *(*int32)(unsafe.Add(a, uint32(f+328)))
	g = u
	goto h
d:
	m.StepsLeft = b - 1
	k = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	if k == 0 {
		l = e
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(k+28)))
	if o == 0 {
		l = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(o+12)))
	f = r
	goto e
f:
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	if s == 0 {
		goto j
	}
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return 2
}
func Fn10811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, w, h, c, x, y, z, A, B int32
	var i, C, D, j, k, E, F, G, H, I, J, K, l, L, N, d int32
	var O, P, Q, e, f, R, n, S, T, U, V, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	g = 0
	p = m.G1
	q = m.G1
	if q == 2 {
		goto a
	}
	h = g
b:
	if base.B2i32(p == g)|base.B2i32(h == 0) != 0 {
		goto c
	}
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = w
	goto b
c:
	c = 0
	x = m.G1
	if x == 2 {
		goto g
	}
	j = c
	k = c
h:
	E = m.G1
	if E == 2 {
		goto i
	}
	l = c
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	e = j
	f = k
l:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 1 {
		goto f
	}
	goto d
g:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	k = C
	goto h
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto p
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto j
k:
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	P = Fn5175(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn9847(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	e = O
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn4959(m, e, 16877536, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, w, h, c, x, y, z, A, B int32
	var i, C, D, j, k, E, F, G, H, I, J, K, l, L, N, d int32
	var O, P, Q, e, f, R, n, S, T, U, V, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	g = 0
	p = m.G1
	q = m.G1
	if q == 2 {
		goto a
	}
	h = g
b:
	if base.B2i32(p == g)|base.B2i32(h == 0) != 0 {
		goto c
	}
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = w
	goto b
c:
	c = 0
	x = m.G1
	if x == 2 {
		goto g
	}
	j = c
	k = c
h:
	E = m.G1
	if E == 2 {
		goto i
	}
	l = c
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	e = j
	f = k
l:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 1 {
		goto f
	}
	goto d
g:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	k = C
	goto h
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto p
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto j
k:
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	P = Fn5175(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn9847(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	e = O
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn4959(m, e, 16877536, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10826(m *base.Module, l0 int32) {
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
func Fn10853(m *base.Module, l0 int32) int32 {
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
func Fn10868(m *base.Module, l0 int32) int32 {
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
	b = Fn9868(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn10879(m *base.Module) int32 {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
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
	return b + 312
}
func Fn10889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	return 0
}
func Fn10913(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, _consts[62]))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(a)+uint32(_consts[230]))))
	if c == 1 {
		base.MemoryFill(m, a+744, int32(0), int32(4093))
	} else {
	}
	return 2
}
func Fn10922(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 30 {
		b = *(*int32)(unsafe.Add(c, uint32(l0<<2)+uint32(_consts[231])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn10958(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn10990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
func Fn10994(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[141]))
	return a
}
func Fn10995(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[141])) = l0
	return
}
func Fn10996(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[141]))
	return a
}
func Fn10999(m *base.Module) {
	a := m.M
	var b, c int32
	_ = b
	b = 20119400
	c = *(*int32)(unsafe.Add(a, _consts[232]))
	*(*int32)(unsafe.Add(a, _consts[232])) = c + 1
	return
}
func Fn11002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, d, b, h, e int32
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	g = *(*int32)(unsafe.Add(c, uint32(l0+4)))
	d = f + g<<2
	if uint32(l1) < uint32(d) {
		goto a
	}
b:
	m.StepsLeft = a
	return 0
a:
	b = l1
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h = *(*int32)(unsafe.Add(c, uint32(b+8)))
	if h != 0 {
		goto d
	}
	e = b + 28
	if uint32(e) < uint32(d) {
		b = e
		goto c
	}
	goto b
d:
	m.StepsLeft = a
	return b
}
func Fn11004(m *base.Module, l0 int32) int32 {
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
func Fn11048(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(c+16)))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d | 4096
	return
}
func Fn11052(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aK, v, af, w, ag, aL, l, aM, x, aN, aO, y, e, aP, aQ int32
	var aR, aS, aT, ah, ai, z, aU, A, aj, B, ak, aV, n, aW, C, aX int32
	var aY, D, f, aZ, a0, a1, a2, a3, al, am, E, a4, F, an, G, ao int32
	var a5, o, a6, H, a7, a8, I, g, a9, ba, bb, bc, bd, ap, c, be int32
	var aq, bf, ar, bg, d, bh, as, bi, at, bj, J, bk, K, au, L, av int32
	var bl, p, bm, N, bn, bo, O, bp, aw, q, h, bq, br, bs, bt, bu int32
	var ax, ay, P, bv, Q, bw, R, az, S, aA, bx, r, by, T, bz, bA int32
	var U, i, bB, bC, bD, bE, bF, aB, aC, V, bG, W, aD, X, aE, bH int32
	var s, bI, Y, bJ, bK, Z, j, bL, bM, bN, bO, bP, aF, aG, aa, bQ int32
	var ab, aH, ac, aI, bR, t, bS, ad, bT, bU, ae, k, bV, bW, bX, bY int32
	var bZ, aJ int32
	if l0 == 0 {
		goto h
	}
	u = 0
	aK = m.G0
	v = aK - 16
	m.G0 = v
	af = *(*int32)(unsafe.Add(a, _consts[8]))
	if af == u {
		goto x
	}
	l = af
y:
	if l != 0 {
		goto z
	}
A:
	x = l
i:
	m.StepsLeft = b - 1
	aN = Fn5502(m, x)
	a = m.M
	b = m.StepsLeft
	y = aN
B:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aP == 0 {
		goto j
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+36)))
	if aR == y {
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if aS&128 == 0 {
		goto a
	}
j:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT&31 != 30 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ah == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ah
a:
	m.G0 = v + 16
	ai = l0 + 552
	z = 0
	aU = m.G0
	A = aU - 16
	m.G0 = A
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if aj == z {
		goto C
	}
	n = aj
D:
	if n != 0 {
		goto E
	}
F:
	C = n
k:
	m.StepsLeft = b - 1
	aX = Fn5502(m, C)
	a = m.M
	b = m.StepsLeft
	D = aX
G:
	f = *(*int32)(unsafe.Add(a, uint32(ai)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aZ == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+36)))
	if a1 == D {
		goto l
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if a2&128 == 0 {
		goto b
	}
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a3&31 != 30 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if al == f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = al
b:
	m.G0 = A + 16
	am = l0 + 716
	E = 0
	a4 = m.G0
	F = a4 - 16
	m.G0 = F
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	if an == E {
		goto H
	}
	o = an
I:
	if o != 0 {
		goto J
	}
K:
	H = o
m:
	m.StepsLeft = b - 1
	a7 = Fn5502(m, H)
	a = m.M
	b = m.StepsLeft
	I = a7
L:
	g = *(*int32)(unsafe.Add(a, uint32(am)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if a9 == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba+36)))
	if bb == I {
		goto n
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if bc&128 == 0 {
		goto c
	}
n:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if bd&31 != 30 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if ap == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ap
c:
	m.G0 = F + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0+228)))
	if c != 0 {
		goto M
	}
N:
	d = *(*int32)(unsafe.Add(a, uint32(l0+232)))
	if d != 0 {
		goto O
	}
P:
	J = 0
	bk = m.G0
	K = bk - 16
	m.G0 = K
	au = *(*int32)(unsafe.Add(a, _consts[8]))
	if au == J {
		goto Q
	}
	p = au
R:
	if p != 0 {
		goto S
	}
T:
	N = p
o:
	m.StepsLeft = b - 1
	bn = Fn5502(m, N)
	a = m.M
	b = m.StepsLeft
	O = bn
U:
	bp = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	aw = 65
	q = l0 + 260
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(q)))
	if h == 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 != 30 {
		goto g
	}
	if bp&1 == 0 {
		goto p
	}
	br = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+36)))
	if bs == O {
		goto p
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(O+16))))
	if bt&128 == 0 {
		ax = h
		goto W
	}
p:
	bu = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ax = bu
W:
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
g:
	ay = aw - 1
	if ay != 0 {
		aw = ay
		q = q + 4
		goto V
	}
	m.G0 = K + 16
	P = l0 + 560
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if bv == 0 {
		goto h
	}
	Q = 0
	bw = m.G0
	R = bw - 16
	m.G0 = R
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	if az == Q {
		goto X
	}
	r = az
Y:
	if r != 0 {
		goto Z
	}
aa:
	T = r
q:
	m.StepsLeft = b - 1
	bz = Fn5502(m, T)
	a = m.M
	b = m.StepsLeft
	U = bz
ab:
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	if i == 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bB == 0 {
		goto r
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC+36)))
	if bD == U {
		goto r
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bE&128 == 0 {
		goto d
	}
r:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if bF&31 != 30 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aB == i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB
d:
	m.G0 = R + 16
	aC = l0 + 564
	V = 0
	bG = m.G0
	W = bG - 16
	m.G0 = W
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	if aD == V {
		goto ac
	}
	s = aD
ad:
	if s != 0 {
		goto ae
	}
af:
	Y = s
s:
	m.StepsLeft = b - 1
	bJ = Fn5502(m, Y)
	a = m.M
	b = m.StepsLeft
	Z = bJ
ag:
	j = *(*int32)(unsafe.Add(a, uint32(aC)))
	if j == 0 {
		goto e
	}
	if j&3 != 0 {
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bL == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+36)))
	if bN == Z {
		goto t
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if bO&128 == 0 {
		goto e
	}
t:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP&31 != 30 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aF == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = aF
e:
	m.G0 = W + 16
	aG = l0 + 568
	aa = 0
	bQ = m.G0
	ab = bQ - 16
	m.G0 = ab
	aH = *(*int32)(unsafe.Add(a, _consts[8]))
	if aH == aa {
		goto ah
	}
	t = aH
ai:
	if t != 0 {
		goto aj
	}
u:
	ad = t
v:
	m.StepsLeft = b - 1
	bT = Fn5502(m, ad)
	a = m.M
	b = m.StepsLeft
	ae = bT
ak:
	k = *(*int32)(unsafe.Add(a, uint32(aG)))
	if k == 0 {
		goto f
	}
	if k&3 != 0 {
		goto f
	}
	bV = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if bV == 0 {
		goto w
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+36)))
	if bX == ae {
		goto w
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if bY&128 == 0 {
		goto f
	}
w:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if bZ&31 != 30 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if aJ == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aJ
f:
	m.G0 = ab + 16
h:
	m.StepsLeft = b
	return
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l+328)))
	y = aO
	goto B
x:
	m.StepsLeft = b - 1
	w = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = w
	if w == 0 {
		x = u
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if ag == 0 {
		x = u
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	l = aL
	goto y
z:
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	if aM == 0 {
		goto al
	}
	goto A
am:
	aY = *(*int32)(unsafe.Add(a, uint32(n+328)))
	D = aY
	goto G
C:
	m.StepsLeft = b - 1
	B = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	if B == 0 {
		C = z
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if ak == 0 {
		C = z
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	n = aV
	goto D
E:
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	if aW == 0 {
		goto am
	}
	goto F
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(o+328)))
	I = a8
	goto L
H:
	m.StepsLeft = b - 1
	G = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = G
	if G == 0 {
		H = E
		goto m
	}
	ao = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if ao == 0 {
		H = E
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	o = a5
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	if a6 == 0 {
		goto an
	}
	goto K
M:
	if c != 0 {
		goto ao
	}
ap:
	goto N
ao:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if be != 0 {
		goto aq
	}
ar:
	aq = c + 8
	bf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bf != 0 {
		goto as
	}
at:
	m.StepsLeft = b - 1
	Fn5607(m, c+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+16)
	a = m.M
	b = m.StepsLeft
	ar = c + 20
	bg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bg != 0 {
		goto au
	}
av:
	m.StepsLeft = b - 1
	Fn5607(m, c+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, c - -64)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5607(m, c)
	a = m.M
	b = m.StepsLeft
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5607(m, aq)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn5607(m, ar)
	a = m.M
	b = m.StepsLeft
	goto av
O:
	if d != 0 {
		goto aw
	}
ax:
	goto P
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh != 0 {
		goto ay
	}
az:
	as = d + 8
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if bi != 0 {
		goto aA
	}
aB:
	m.StepsLeft = b - 1
	Fn5607(m, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, d+24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, d+16)
	a = m.M
	b = m.StepsLeft
	at = d + 20
	bj = *(*int32)(unsafe.Add(a, uint32(at)))
	if bj != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b - 1
	Fn5607(m, d+32)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, d+36)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, d+40)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, d+44)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, d+60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5607(m, d - -64)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5607(m, d)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5607(m, as)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5607(m, at)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(p+328)))
	O = bo
	goto U
Q:
	m.StepsLeft = b - 1
	L = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	if L == 0 {
		N = J
		goto o
	}
	av = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if av == 0 {
		N = J
		goto o
	}
	bl = *(*int32)(unsafe.Add(a, uint32(av+12)))
	p = bl
	goto R
S:
	bm = *(*int32)(unsafe.Add(a, _consts[10]))
	if bm == 0 {
		goto aE
	}
	goto T
aF:
	bA = *(*int32)(unsafe.Add(a, uint32(r+328)))
	U = bA
	goto ab
X:
	m.StepsLeft = b - 1
	S = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if aA == 0 {
		T = Q
		goto q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	r = bx
	goto Y
Z:
	by = *(*int32)(unsafe.Add(a, _consts[10]))
	if by == 0 {
		goto aF
	}
	goto aa
aG:
	bK = *(*int32)(unsafe.Add(a, uint32(s+328)))
	Z = bK
	goto ag
ac:
	m.StepsLeft = b - 1
	X = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = V
		goto s
	}
	aE = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if aE == 0 {
		Y = V
		goto s
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	s = bH
	goto ad
ae:
	bI = *(*int32)(unsafe.Add(a, _consts[10]))
	if bI == 0 {
		goto aG
	}
	goto af
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(t+328)))
	ae = bU
	goto ak
ah:
	m.StepsLeft = b - 1
	ac = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = ac
	if ac == 0 {
		ad = aa
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if aI == 0 {
		ad = aa
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	t = bR
	goto ai
aj:
	bS = *(*int32)(unsafe.Add(a, _consts[10]))
	if bS == 0 {
		goto aH
	}
	goto u
	goto u
}
func Fn11060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, c int32
	if l1&1 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		if 5 <= uint32(b) {
			e = *(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[63])))
			c = e<<2 + 24
		} else {
			c = 24
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = d + int32(int64(c)+int64(int32(8)<<(uint(b)%32)))
	} else {
	}
	return 0
}
func Fn11066(m *base.Module, l0 int32) int32 {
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
func Fn11067(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[8]))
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
	r = Fn5502(m, h)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11068(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 19480624 {
		e = 6
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn11070(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return
}
func Fn11071(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 2
	return
}
func Fn11077(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = int32(*(*uint8)(unsafe.Add(c, _consts[233])))
	if b != 0 {
		a = 6
	} else {
		a = 0
	}
	return a
}
func Fn11078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*uint8)(unsafe.Add(a, _consts[233])) = uint8(base.B2i32(l1&-3 != 0))
	return l1
}
func Fn11099(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16853225, 19480704)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn11100(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16864408, 19480720)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn11101(m *base.Module) {
	return
}
func Fn11102(m *base.Module) {
	return
}
func Fn11105(m *base.Module) int32 {
	a := m.M
	var g, c, d, e, f, h, b int32
	g = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
		b = c
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[141]))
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
	return b + 316
}
func Fn11106(m *base.Module) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, _consts[234])))
	return a
}
func Fn11138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, b, l, n, e, f, g, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	c = 8
	i = *(*int32)(unsafe.Add(a, uint32(h+c)))
	j = *(*int32)(unsafe.Add(a, uint32(i+c)))
	d = 12
	k = *(*int32)(unsafe.Add(a, uint32(j+d)))
	b = *(*int32)(unsafe.Add(a, uint32(l2+d)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1)))
	if l&4064 != 0 {
		e = b + 16
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b+20)))
		e = n
	}
	f = 4
	g = l1 + f
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o - f
	p = *(*int32)(unsafe.Add(a, uint32(e+k<<2)))
	return p
}
func Fn11146(m *base.Module, l0 int32) int32 {
	d := m.M
	var a int64
	var b, e, c int32
	a = *(*int64)(unsafe.Add(d, uint32(l0+16)))
	b = base.I32_wrap_i64(a)
	if b&1 == 0 {
		e = *(*int32)(unsafe.Add(d, uint32(b+32)))
		return e
	}
	c = 255
	return base.I32_wrap_i64(int64(uint64(a)>>56)) + int32(uint32(b)>>24) + base.I32_wrap_i64(int64(uint64(a)>>32))&c + int32(uint32(b)>>10)&1 + base.I32_wrap_i64(int64(uint64(a)>>48))&c
}
func Fn11193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, n, e, i, f, j, o, c, p, g, q, r, k, s, l int32
	var t int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h&2048 == 0 {
		goto b
	}
	l = h
c:
	if l&8192 != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.StepsLeft = b
	return t
b:
	d = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	if i == d {
		goto e
	}
	c = i
f:
	if c != 0 {
		goto g
	}
h:
	g = c
a:
	m.StepsLeft = b - 1
	q = Fn5502(m, g)
	a = m.M
	b = m.StepsLeft
	k = q
i:
	m.StepsLeft = b - 1
	Fn5627(m, k, l0)
	a = m.M
	b = m.StepsLeft
	m.G0 = e + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = s
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(c+328)))
	k = r
	goto i
e:
	m.StepsLeft = b - 1
	f = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	if f == 0 {
		g = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if j == 0 {
		g = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = o
	goto f
g:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto j
	}
	goto h
d:
	m.StepsLeft = b
	return l0 + 12
}
func Fn11198(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, b, c, d int32
	if l0&1 == 0 {
		a = *(*int32)(unsafe.Add(e, uint32(l0+12)))
		c = a
		d = a & (int32(uint32(a^-1)>>10)&8 | 4)
	} else {
		b = int32(uint32(l0) >> 4)
		c = b
		d = b & 12
	}
	return d | int32(uint32(c)>>4)&16
}
func Fn11226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b int32
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	b = 12
	m.StepsLeft = a - 1
	Fn5720(m, l0, d*b+b)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn11228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = 12
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + d*b + b
	return 0
}
func Fn11231(m *base.Module, l0 int32) {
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
	l = *(*int32)(unsafe.Add(b, _consts[62]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn12592(m, d)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = f + 16
	m.StepsLeft = a
	return
c:
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		e = c
		goto a
	}
	o = *(*int32)(unsafe.Add(b, _consts[10]))
	if o != 0 {
		e = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, uint32(c+328)))
	m.StepsLeft = a - 1
	Fn5620(m, p, d)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	q = Fn5502(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5620(m, q, d)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	m.StepsLeft = a - 1
	g = Fn10996(m)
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
func Fn11232(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a << 2
}
func Fn11233(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, l, t, e, n, u, o, f, v, g, p, h, q, w, d, x int32
	var i, y, z, j, c, A, B, C, D, E, r, s, F int32
	k = 0
	l = l0 + 4
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	e = k
	n = k
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = u + e
	f = 0
	v = m.G0
	g = v - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	if p == f {
		goto h
	}
	d = p
i:
	if d != 0 {
		goto j
	}
b:
	i = d
c:
	m.StepsLeft = b - 1
	y = Fn5502(m, i)
	a = m.M
	b = m.StepsLeft
	j = y
k:
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	C = *(*int32)(unsafe.Add(a, uint32(B+36)))
	if C == j {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if D&128 == 0 {
		goto a
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&31 != 30 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if r == c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r
a:
	m.G0 = g + 16
	s = n + 1
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(s) < uint32(F) {
		e = e + 4
		n = s
		goto g
	}
	goto f
l:
	z = *(*int32)(unsafe.Add(a, uint32(d+328)))
	j = z
	goto k
h:
	m.StepsLeft = b - 1
	h = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = h
	if h == 0 {
		i = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+28)))
	if q == 0 {
		i = f
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(q+12)))
	d = w
	goto i
j:
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	if x == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn11234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, L, n, u, o, v, N, h, O, p, P, Q, w, x, R, f int32
	var q, S, T, U, V, W, y, X, d, r, Y, i, j, z, Z, g int32
	var s, k, aa, ab, ac, A, ad, B, ae, af, ag, C, l, D, ah, ai int32
	var aj, E, ak, F, G, al, e, H, I, am, t, J, an, K int32
	var ao, ap int64
	c = 0
	L = m.G0
	n = L - 16
	m.G0 = n
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	if u == c {
		goto e
	}
	h = u
f:
	if h != 0 {
		goto g
	}
h:
	p = h
c:
	m.StepsLeft = b - 1
	P = Fn5502(m, p)
	a = m.M
	b = m.StepsLeft
	w = P
i:
	x = 16
	R = int32(*(*uint8)(unsafe.Add(a, uint32(w+x))))
	m.G0 = n + x
	if int32(uint32(R)>>7) == 0 {
		goto j
	}
k:
	r = l0 + 4
	Y = *(*int32)(unsafe.Add(a, uint32(r)))
	if Y == 0 {
		goto l
	}
	i = c
	j = c
	z = c
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(Z+j)))
	s = 1
	if g == 0 {
		e = s
		goto a
	}
	if g&3 != 0 {
		e = s
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if aa == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k+36)))
	if ab == l1 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if ac&128 == 0 {
		e = s
		goto a
	}
d:
	A = 0
	ao = *(*int64)(unsafe.Add(a, uint32(k+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(k+4)))
	B = base.I32_wrap_i64(int64(uint64(ao*base.I64_extend_i32_u(g-ad)) >> 48))
	ae = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(B)>>3)&8188+316)))
	if int32(uint32(ae)>>(uint(B)%32))&1 == A {
		e = A
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+776))))
	if af != 1 {
		goto n
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ag&32 != 0 {
		e = 1
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+780)))
	l = *(*int32)(unsafe.Add(a, uint32(C&-65536)))
	D = l + 28
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	ai = ah | 2
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ai)
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+776))) = uint8(aj)
	E = 1
	ap = *(*int64)(unsafe.Add(a, uint32(l+8)))
	ak = *(*int32)(unsafe.Add(a, uint32(l+4)))
	F = base.I32_wrap_i64(int64(uint64(ap*base.I64_extend_i32_u(C-ak)) >> 48))
	G = l + int32(uint32(F)>>3)&8188 + 1084
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = int32(int64(al) | int64(E<<(uint(F)%32)))
	e = E
a:
	H = e
o:
	if H != 0 {
		goto p
	}
	t = i
q:
	J = z + 1
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(J) < uint32(an) {
		i = t
		j = j + 4
		z = J
		goto m
	}
	K = t
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = K
s:
	m.StepsLeft = b
	return
t:
	Q = *(*int32)(unsafe.Add(a, uint32(h+328)))
	w = Q
	goto i
e:
	m.StepsLeft = b - 1
	o = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = o
	if o == 0 {
		p = c
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if v == 0 {
		p = c
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+12)))
	h = N
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	if O == 0 {
		goto t
	}
	goto h
j:
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[62]))
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if S == f {
		goto u
	}
v:
	U = *(*int32)(unsafe.Add(a, uint32(q+584)))
	if U != 0 {
		d = f
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[177]))
	if V != 0 {
		d = f
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, _consts[178])))
	if W&1 != 0 {
		d = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(q+32)))
	if y == 0 {
		d = 1
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(y+332)))
	d = base.B2i32(X == 0)
b:
	if d == 0 {
		goto s
	}
	goto k
u:
	T = *(*int32)(unsafe.Add(a, uint32(q+24)))
	if T != 1 {
		d = f
		goto b
	}
	goto v
l:
	K = c
	goto r
n:
	H = 1
	goto o
p:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = *(*int32)(unsafe.Add(a, uint32(j+I)))
	*(*int32)(unsafe.Add(a, uint32(I+i<<2))) = am
	t = i + 1
	goto q
}
func Fn11275(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, d, e, f, a int32
	b = 2
	if l0 == 0 {
		a = b
	} else {
		if l0&3 != 0 {
			a = b
		} else {
			d = *(*int32)(unsafe.Add(c, uint32(l0)))
			if d&31 != 26 {
				a = b
			} else {
				e = *(*int32)(unsafe.Add(c, uint32(l0+12)))
				if e != 2 {
					a = b
				} else {
					if d&262144 != 0 {
						a = b
					} else {
						f = *(*int32)(unsafe.Add(c, uint32(l0+4)))
						a = f
					}
				}
			}
		}
	}
	return a
}
func Fn11277(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var u, v, h, w, i, j, k, x, l, n, c, d, o, e, f, p int32
	var y, q, r, s, t, g int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, _consts[183]))
	h = v + u
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = h + w
	j = int32(uint32(i*-862048943)>>15) | i*1520566272 ^ h
	k = int32(uint32(j*461845907)>>21) | j*967612416
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = k + x
	n = int32(uint32(l*-862048943)>>15) | l*1520566272 ^ k
	c = int32(uint32(n*461845907)>>21) | n*967612416
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 0 {
		g = c
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if o <= 0 {
			g = c
		} else {
			e = d + 8
			f = c
			p = o
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				y = *(*int32)(unsafe.Add(a, uint32(e)))
				q = f + y
				r = int32(uint32(q*-862048943)>>15) | q*1520566272 ^ f
				s = int32(uint32(r*461845907)>>21) | r*967612416
				t = p - 1
				if t != 0 {
					e = e + 4
					f = s
					p = t
					continue
				}
				break
				break
			}
			g = s
		}
	}
	m.StepsLeft = b
	return g
}
func Fn11279(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 19482264 {
		e = 1
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn11283(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var f, g, b, d, e int32
	if l0 == 0 {
		goto a
	}
	if l0&3 != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)))
	if f&31 != 12 {
		goto a
	}
	g = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	b = g & -2
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b == 19482328 {
		e = 1
		goto c
	}
	d = *(*int32)(unsafe.Add(c, uint32(b+52)))
	if d != 0 {
		b = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = a
	return e
}
func Fn11307(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, w, h, c, x, y, z, A, B int32
	var i, C, D, j, k, E, F, G, H, I, J, K, l, L, N, d int32
	var O, P, Q, e, f, R, n, S, T, U, V, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	g = 0
	p = m.G1
	q = m.G1
	if q == 2 {
		goto a
	}
	h = g
b:
	if base.B2i32(p == g)|base.B2i32(h == 0) != 0 {
		goto c
	}
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = w
	goto b
c:
	c = 0
	x = m.G1
	if x == 2 {
		goto g
	}
	j = c
	k = c
h:
	E = m.G1
	if E == 2 {
		goto i
	}
	l = c
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	e = j
	f = k
l:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 1 {
		goto f
	}
	goto d
g:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	k = C
	goto h
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto p
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto j
k:
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	P = Fn5175(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn9847(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	e = O
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn4959(m, e, 16877536, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11312(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, p, q, r, s, t, u, v, w, h, c, x, y, z, A, B int32
	var i, C, D, j, k, E, F, G, H, I, J, K, l, L, N, d int32
	var O, P, Q, e, f, R, n, S, T, U, V, W, X, Y, Z, o int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj int32
	g = 0
	p = m.G1
	q = m.G1
	if q == 2 {
		goto a
	}
	h = g
b:
	if base.B2i32(p == g)|base.B2i32(h == 0) != 0 {
		goto c
	}
d:
	ae = m.G1
	if ae == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 4
	m.StepsLeft = b
	return 0
a:
	r = m.G2
	s = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r))) = t - 4
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = w
	goto b
c:
	c = 0
	x = m.G1
	if x == 2 {
		goto g
	}
	j = c
	k = c
h:
	E = m.G1
	if E == 2 {
		goto i
	}
	l = c
j:
	L = m.G1
	if L == 0 {
		goto k
	}
	e = j
	f = k
l:
	R = m.G1
	n = 0
	if base.B2i32(R == n)|base.B2i32(l == n) != 0 {
		goto m
	}
n:
	T = m.G1
	if T == 0 {
		goto o
	}
p:
	ad = m.G1
	if ad == 1 {
		goto f
	}
	goto d
g:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 8
	B = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = D
	k = C
	goto h
q:
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y + 4
	Z = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac + 8
	goto p
i:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 4
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	l = K
	goto j
k:
	N = m.G0
	d = N - 16
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, _consts[204]))
	m.StepsLeft = b - 1
	P = Fn5175(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Q = Fn9847(m, P)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	e = O
	f = d
	goto l
m:
	m.StepsLeft = b - 1
	Fn4959(m, e, 16877536, f)
	a = m.M
	b = m.StepsLeft
	S = m.G1
	if S == 1 {
		goto q
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11328(m *base.Module, l0 int32) {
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
	k = *(*int32)(unsafe.Add(a, _consts[8]))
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
	r = Fn5502(m, h)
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
	t = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if q == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11334(m *base.Module, l0 int32) {
	return
}
func Fn11336(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, b, c, g int32
	if l0 == 0 {
		goto a
	}
	if l0&3 == 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		return d
	}
a:
	switch l0 {
	case 0:
		c = 20116356
		goto b
	default:
	case 2:
		goto c
	case 6:
		goto d
	}
	if l0&1 != 0 {
		goto e
	}
	b = 20117852
f:
	c = b
b:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	return g
d:
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	return f
c:
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	return e
e:
	b = 20116284
	goto f
}
func Fn11337(m *base.Module) int32 {
	a := m.M
	var h, b, i, d, e, f, g, j, c, k int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 0 {
		c = d
	} else {
		e = *(*int32)(unsafe.Add(a, _consts[141]))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
		f = 0
		g = *(*int32)(unsafe.Add(a, uint32(e+28)))
		if g == f {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(g+12)))
			c = j
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(i+44)))
	m.G0 = b + 16
	return base.B2i32(k == c)
}
func Fn11341(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d, j int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	e = *(*int32)(unsafe.Add(a, uint32(b+184)))
	f = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if e != f {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b+188)))
		h = *(*int32)(unsafe.Add(a, uint32(b+48)))
		if g != h {
		} else {
		}
	}
	c = b + 48
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	} else {
	}
	return
}
func Fn11342(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, h, c, i, d, j int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	e = *(*int32)(unsafe.Add(a, uint32(b+184)))
	f = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if e != f {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b+188)))
		h = *(*int32)(unsafe.Add(a, uint32(b+48)))
		if g != h {
		} else {
		}
	}
	c = b + 48
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	d = i - 1
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	} else {
	}
	return
}
func Fn11344(m *base.Module) {
	a := m.M
	var b, e, c, g, h, i, j, d, f int32
	b = *(*int32)(unsafe.Add(a, _consts[62]))
	e = b + 48
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(b+44)))
	h = *(*int32)(unsafe.Add(a, uint32(b+184)))
	if g != h {
		d = c
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b+188)))
		if i != c {
			d = c
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b+48)))
			d = j
		}
	}
	f = d - 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+44))) = 0
	} else {
	}
	return
}
func Fn11345(m *base.Module) {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[62]))
		d = *(*int32)(unsafe.Add(a, uint32(b+184)))
		e = *(*int32)(unsafe.Add(a, uint32(b+44)))
		if d == e {
		} else {
		}
	}
	return
}
func Fn11352(m *base.Module, l0 int32) int32 {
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
func Fn11354(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	c := m.M
	var d, e, b, f, j, g, h, i int32
	d = 0
	e = *(*int32)(unsafe.Add(c, uint32(l0)))
	if e == d {
		m.StepsLeft = a
		return 0
	}
	b = e
	f = d
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		j = *(*int32)(unsafe.Add(c, uint32(b)))
		g = 1
		h = int32(uint32(j^-1)>>(uint(g)%32))&g + f
		i = *(*int32)(unsafe.Add(c, uint32(b+16)))
		if i != 0 {
			b = i
			f = h
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return h
}
func Fn11370(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var e, g, v, w, p, q, r, h, x, i, j, y, z, k, A, s int32
	var f, B, l, C, c, D, E, F, G, t, b, H, I, n, o, u int32
	e = l0 + 24
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if v == 0 {
		goto e
	}
	u = g
f:
	m.StepsLeft = d
	return u
e:
	if g != 0 {
		b = g
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	p = 16
	q = l0 + p
	r = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(w+p)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if x&2 == 0 {
		goto g
	}
	s = h
h:
	f = *(*int32)(unsafe.Add(a, uint32(s-8)))
	if f == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	switch int32(uint32(B)>>12)&31 - 2 {
	case 0:
		goto i
	default:
	case 4:
		c = f
		goto b
	}
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t != 0 {
		b = t
		goto c
	}
	n = 2
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	o = n
d:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	u = o
	goto f
c:
	if b&3 != 0 {
		o = b
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H&31 != 28 {
		o = b
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = I
	goto j
b:
	if q != 0 {
		goto k
	}
l:
	if r != 0 {
		goto m
	}
n:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	goto a
g:
	i = h
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = *(*int32)(unsafe.Add(a, uint32(i-8)))
	if j != 0 {
		goto p
	}
q:
	z = *(*int32)(unsafe.Add(a, uint32(i-4)))
	k = z & -4
	A = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if A&2 == 0 {
		i = k
		goto o
	}
	s = k
	goto h
p:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y&126976 == 24576 {
		c = j
		goto b
	}
	goto q
i:
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C&126976 != 24576 {
		goto a
	}
	c = l
	goto b
k:
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	E = *(*int32)(unsafe.Add(a, uint32(D+32)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	goto l
m:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	goto n
}
func Fn11378(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	a := m.M
	var c, i, b, e, h, j, p, k, q, f, g, l, n, o int32
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == c {
		n = c
		o = c
	} else {
		b = i
		e = c
		h = c
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			p = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if l1 == p {
				k = 1
				*(*uint8)(unsafe.Add(a, uint32(l0+16))) = uint8(k)
				*(*int32)(unsafe.Add(a, uint32(b))) = j | 2
				f = e
				g = k
			} else {
				if j&2 != 0 {
					f = e
					g = h
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(b+4)))
					f = q | e
					g = h
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(b+16)))
			if l != 0 {
				b = l
				e = f
				h = g
				continue
			}
			break
			break
		}
		n = f
		o = g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = n
	m.StepsLeft = d
	return o
}
func Fn11381(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, f, g, h, i, j, k, l, d, n, o, p, q, r, s int32
	c = 0
	e = m.G1
	f = m.G1
	if f == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(e == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s + 4
	m.StepsLeft = b
	return
b:
	g = m.G2
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i - 4
	j = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l
	goto c
d:
	m.StepsLeft = b - 1
	Fn12269(m, 16789118, 19482416)
	a = m.M
	b = m.StepsLeft
	n = m.G1
	if n == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn11410(m *base.Module) int32 {
	return 260
}
func Fn11412(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, l, d, c, n, e, o, p, f, g, h, i, q int32
	_ = k
	j = m.G0
	b = j - 16
	m.G0 = b
	k = 20124740
	l = *(*int32)(unsafe.Add(a, _consts[235]))
	*(*int32)(unsafe.Add(a, _consts[235])) = int32(int64(l) | int64(int32(1)<<(uint(l0)%32)))
	d = *(*int32)(unsafe.Add(a, _consts[62]))
	c = *(*int32)(unsafe.Add(a, _consts[141]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d+32)))
		e = *(*int32)(unsafe.Add(a, uint32(n+228)))
		if e == 0 {
			o = *(*int32)(unsafe.Add(a, uint32(d+36)))
			p = *(*int32)(unsafe.Add(a, uint32(o+24)))
			f = p
		} else {
			f = e
		}
		g = f
	} else {
		g = c
	}
	h = 16
	i = g + h
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q | 4
	m.G0 = b + h
	return
}
func Fn11413(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, i, d, e, f, g, h, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	c = b + 244
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = int32(int64(i) | int64(int32(1)<<(uint(l0)%32)))
	d = *(*int32)(unsafe.Add(a, uint32(b+228)))
	if d == 0 {
		goto b
	}
	g = d
c:
	h = g + 16
	j = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j | 4
a:
	return
b:
	e = *(*int32)(unsafe.Add(a, uint32(b+232)))
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if f == 0 {
		goto a
	}
	g = f
	goto c
}
func Fn11443(m *base.Module, l0 int32, l1 int32) int32 {
	return base.B2i32(l0 != l1)
}
func Fn11444(m *base.Module, l0 int32) int32 {
	var a int32
	a = 3
	return l0<<(uint(a)%32) | int32(uint32(l0)>>11) ^ int32(uint32(l0)>>(uint(a)%32))
}
func Fn11445(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[63])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5720(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11446(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[63])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 24
}
func Fn11449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[8]))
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
	q = Fn5502(m, h)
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
	s = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	g = Fn10996(m)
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
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if p == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn11451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	P = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
func Fn11454(m *base.Module, l0 int32) {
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
		g = *(*int32)(unsafe.Add(b, uint32(d<<3)+uint32(_consts[63])))
		e = g << 2
	} else {
		e = 0
	}
	m.StepsLeft = a - 1
	Fn5720(m, f, int32(int64(e)+int64(int32(12)<<(uint(d)%32))))
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, c, 24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11455(m *base.Module, l0 int32) int32 {
	b := m.M
	var c, a, e, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
		return 0
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if 5 <= uint32(a) {
		e = *(*int32)(unsafe.Add(b, uint32(a<<3)+uint32(_consts[63])))
		d = e << 2
	} else {
		d = 0
	}
	return int32(int64(int32(12)<<(uint(a)%32))+int64(d)) + 24
}
func Fn11457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[8]))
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
	A = Fn5502(m, k)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	j = Fn10996(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	if z == 0 {
		goto n
	}
	goto j
l:
	f = 0
	I = m.G0
	n = I - 16
	m.G0 = n
	t = *(*int32)(unsafe.Add(a, _consts[8]))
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
	L = Fn5502(m, p)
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
	O = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	o = Fn10996(m)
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
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	if K == 0 {
		goto v
	}
	goto r
t:
	v = 4
	goto u
}
func Fn11458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[8]))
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
	A = Fn5502(m, j)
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
	C = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	u = *(*int32)(unsafe.Add(a, _consts[8]))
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
	K = Fn5502(m, p)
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
	N = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
	i = Fn10996(m)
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
	z = *(*int32)(unsafe.Add(a, _consts[10]))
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
	o = Fn10996(m)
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
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	if J == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn11460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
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
func Fn11467(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, i, g, d, h, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			i = *(*int32)(unsafe.Add(b, uint32(c+4)))
			m.StepsLeft = a - 1
			Fn5720(m, c, i+12)
			b = m.M
			a = m.StepsLeft
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if g != 0 {
		d = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = *(*int32)(unsafe.Add(b, uint32(d)))
			j = *(*int32)(unsafe.Add(b, uint32(d+4)))
			m.StepsLeft = a - 1
			Fn5720(m, d, j+12)
			b = m.M
			a = m.StepsLeft
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a
	return
}
func Fn11468(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, f, i, g, d, h, j int32
	e = *(*int32)(unsafe.Add(b, uint32(l0)))
	if e != 0 {
		c = e
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			f = *(*int32)(unsafe.Add(b, uint32(c)))
			i = *(*int32)(unsafe.Add(b, uint32(c+4)))
			m.StepsLeft = a - 1
			Fn5720(m, c, i+12)
			b = m.M
			a = m.StepsLeft
			if f != 0 {
				c = f
				continue
			}
			break
			break
		}
	} else {
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	if g != 0 {
		d = g
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			h = *(*int32)(unsafe.Add(b, uint32(d)))
			j = *(*int32)(unsafe.Add(b, uint32(d+4)))
			m.StepsLeft = a - 1
			Fn5720(m, d, j+12)
			b = m.M
			a = m.StepsLeft
			if h != 0 {
				d = h
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
	m.StepsLeft = a - 1
	Fn5720(m, l0, 12)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11471(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	return a
}
func Fn11472(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11479(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0&15)+uint32(_consts[236]))))
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(b)
	c = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>4))+uint32(_consts[236]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	return
}
func Fn11481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var f, b, c, d, g, j, e, k, h int32
	f = l0 >> 31
	b = l0 ^ f - f
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = 10
		g = base.I32_div_u_s(b, d)
		j = b - g*d | 48
		*(*uint8)(unsafe.Add(i, uint32(l1-c&255+d))) = uint8(j)
		e = c + 1
		if 9 < uint32(b) {
			b = g
			c = e
			continue
		}
		break
		break
	}
	if l0 < 0 {
		k = 45
		*(*uint8)(unsafe.Add(i, uint32(l1-e&255+10))) = uint8(k)
		h = c + 2
	} else {
		h = e
	}
	m.StepsLeft = a
	return h & 255
}
func Fn11482(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	var d, b, c, e, g, f int32
	d = l0 >> 31
	b = l0 ^ d - d
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = c + 1
		g = base.I32_div_u_s(b, int32(10))
		if 9 < uint32(b) {
			b = g
			c = e
			continue
		}
		break
		break
	}
	if l0 < 0 {
		f = c + 2
	} else {
		f = e
	}
	m.StepsLeft = a
	return f & 255
}
func Fn11493(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn11494(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5720(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11495(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	m.StepsLeft = a - 1
	Fn5720(m, c, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, l0, 12)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[237]))))
	if h&1 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn11497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var d, b, c, i, j, e, f, g int32
	d = 0
	if l1 <= d {
		goto a
	}
	b = l0 - 1
	c = d
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i = int32(*(*uint8)(unsafe.Add(h, uint32(b+l1))))
	j = int32(*(*uint8)(unsafe.Add(h, uint32(i)+uint32(_consts[237]))))
	if j&1 == 0 {
		g = c
		goto c
	}
	e = 1
	f = c + e
	if l1 != f {
		b = b - e
		c = f
		goto b
	}
	g = l1
c:
	m.StepsLeft = a
	return g
a:
	m.StepsLeft = a
	return 0
}
func Fn11499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[237]))))
	if h&4 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn11502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	g := m.M
	var c, b, f, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*uint8)(unsafe.Add(g, uint32(l0+b))))
	if uint32((f-58)&255) < 246 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn11504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var c, b, g, h, e, d int32
	c = 0
	if l1 <= c {
		d = c
		goto a
	}
	b = c
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = int32(*(*uint8)(unsafe.Add(f, uint32(l0+b))))
	h = int32(*(*uint8)(unsafe.Add(f, uint32(g)+uint32(_consts[238]))))
	if h&64 == 0 {
		d = b
		goto a
	}
	e = b + 1
	if l1 != e {
		b = e
		goto b
	}
	d = l1
a:
	m.StepsLeft = a
	return d
}
func Fn11506(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&254 == 48)
}
func Fn11507(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn11508(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn11509(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+uint32(_consts[238]))))
	return int32(uint32(a&64) >> 6)
}
func Fn11522(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11523(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn11525(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11526(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+16)))
	return a
}
func Fn11527(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[239]))))
	return d
}
func Fn11528(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[239]))))
	return d
}
func Fn11529(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 12
	c = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	d = int32(*(*uint8)(unsafe.Add(b, uint32(c*a)+uint32(_consts[239]))))
	return d
}
func Fn11530(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, f, g, d, e int32
	if uint32(l0) <= 130047 {
		a = 3
		c = 8
		f = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(l0)>>(uint(c)%32)))+uint32(_consts[240]))))
		g = int32(*(*uint8)(unsafe.Add(b, uint32(int32(uint32(l0)>>(uint(a)%32))&31|f<<5)+uint32(_consts[241]))))
		d = int32(*(*uint8)(unsafe.Add(b, uint32(l0&7|g<<(uint(a)%32))+uint32(_consts[242]))))
		e = base.B2i32(uint32(int32(uint32(d&240)>>4)) <= uint32(l1)) & int32(uint32(d&c)>>(uint(a)%32))
	} else {
		e = 0
	}
	return e
}
func Fn11559(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn11561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	h := m.M
	var j, k, b, f, c, d, l, e, g, i int32
	_ = l
	j = *(*int32)(unsafe.Add(h, uint32(l0)))
	k = *(*int32)(unsafe.Add(h, uint32(l0+8)))
	b = 0
	f = j - 1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c = int32(uint32(f-b)>>1) + b
	d = *(*int32)(unsafe.Add(h, uint32(k+c<<2)))
	if d == l1 {
		i = c
		goto b
	}
	l = base.B2i32(uint32(d) < uint32(l1))
	if uint32(d) < uint32(l1) {
		goto c
	}
	e = b
d:
	if uint32(d) < uint32(l1) {
		goto e
	}
	g = c - 1
f:
	if uint32(e) <= uint32(g) {
		b = e
		f = g
		goto a
	}
	i = e - 1
b:
	m.StepsLeft = a
	return l2 + i
c:
	e = c + 1
	goto d
e:
	g = f
	goto f
}
func Fn11563(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11576(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = (l0 - 1) & 65535
	if uint32(a) <= 151 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[243])))
		b = c
	} else {
		b = 17014558
	}
	return b
}
func Fn11724(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, e, k, c, f, l, g, n, o, h, i, j, p int32
	d = 0
	e = l0 + 32
	k = *(*int32)(unsafe.Add(b, uint32(e)))
	if k != 0 {
		c = d
		f = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			l = *(*int32)(unsafe.Add(b, uint32(l0+36)))
			g = l + c
			n = *(*int32)(unsafe.Add(b, uint32(g+4)))
			o = *(*int32)(unsafe.Add(b, uint32(g)))
			m.StepsLeft = a - 1
			Fn5720(m, n, o<<3)
			b = m.M
			a = m.StepsLeft
			h = f + 1
			i = *(*int32)(unsafe.Add(b, uint32(e)))
			if uint32(h) < uint32(i) {
				c = c + 12
				f = h
				continue
			}
			break
			break
		}
		j = i * 12
	} else {
		j = 0
	}
	p = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	m.StepsLeft = a - 1
	Fn5720(m, p, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn5720(m, l0, 52)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11725(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	return
}
func Fn11726(m *base.Module, l0 int32) int32 {
	return l0 + 8
}
func Fn11727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 8
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var a int32
	a = l0 + 20
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	return
}
func Fn11729(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+47))) = uint8(a)
	return
}
func Fn11730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	return
}
func Fn11731(m *base.Module, l0 int32, l1 int32) {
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
func Fn11732(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+44))) = uint8(a)
	return
}
func Fn11734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = Fn11502(m, l1+k, l)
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
func Fn11735(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = Fn11502(m, l0+l, n)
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
func Fn11736(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 1
	return
}
func Fn11737(m *base.Module, l0 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = 4
	return
}
func Fn11738(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+48))) = uint8(a)
	return
}
func Fn11739(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+49))) = uint8(a)
	return
}
func Fn11740(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+50))))
	return a
}
func Fn11741(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+50))) = uint8(a)
	return
}
func Fn11742(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+51))) = uint8(a)
	return
}
func Fn11743(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+46))))
	return a
}
func Fn11744(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+46))) = uint8(a)
	return
}
func Fn11745(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l1
	return
}
func Fn11747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	return a + l1*12
}
func Fn11748(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+36)))
	return a + l1*12
}
func Fn11751(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a + l1<<3
}
func Fn11752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a + l1<<3
}
func Fn11753(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = l1
	*(*uint8)(unsafe.Add(b, uint32(l0+8))) = uint8(a)
	return
}
func Fn11756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+340))) = l1
	return
}
func Fn11757(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0+352))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+348))) = l1
	return
}
func Fn11758(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+352)))
	return a
}
func Fn11759(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	return a
}
func Fn11760(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+176)))
	return a
}
func Fn11761(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+452)))
	return a
}
func Fn11762(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+336)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	return c
}
func Fn11764(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+336)))
	return base.B2i32(a == 19489852)
}
func Fn11766(m *base.Module, l0 int32) int32 {
	return l0 + 356
}
func Fn11767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn11517(m, l0+364, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn11769(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0+477))))
	return a
}
func Fn11770(m *base.Module, l0 int32) int32 {
	return l0 + 380
}
func Fn11771(m *base.Module, l0 int32) int32 {
	return l0 + 256
}
func Fn11772(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var f, d, i, e, c, j, g, k, s, l, h, n, o, p int32
	var t, q, r, u int64
	f = *(*int32)(unsafe.Add(b, uint32(l0+180)))
	d = *(*int32)(unsafe.Add(b, uint32(l0+176)))
	if f != d {
		goto a
	}
	o = d
b:
	p = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	m.StepsLeft = a - 1
	u = Fn12146(m, p, o-p)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return u
a:
	i = 10
	e = f
	c = d - f
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(c) < 8 {
		goto d
	}
	j = 8
	t = *(*int64)(unsafe.Add(b, uint32(e)))
	q = t ^ base.I64_extend_i32_u(i)*72340172838076673
	r = -9187201950435737472
	if (72340172838076672-q|q)&r == r {
		e = e + j
		c = c - j
		goto c
	}
e:
	g = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	k = g + e
	s = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if s == i {
		h = k
		goto g
	}
	l = g + 1
	if c != l {
		g = l
		goto f
	}
h:
	h = 0
g:
	if h != 0 {
		goto i
	}
	n = d
j:
	o = n
	goto b
d:
	if c == 0 {
		goto h
	}
	goto e
i:
	n = h + 1
	goto j
}
func Fn11773(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0+484))))
	return a
}
func Fn11774(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+44)))
	return a
}
func Fn11775(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11776(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	return a
}
func Fn11777(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11778(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+216)))
	return a
}
func Fn11779(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+220)))
	return a
}
func Fn11780(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn11781(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = -1
	d = *(*int32)(unsafe.Add(b, uint32(l0+232)))
	if d == 0 {
		a = c
	} else {
		e = *(*int32)(unsafe.Add(b, uint32(l0+216)))
		if uint32(e) <= uint32(l1) {
			a = c
		} else {
			f = *(*int32)(unsafe.Add(b, uint32(d+l1<<2)))
			a = f
		}
	}
	return a
}
func Fn11782(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+240)))
	return a
}
func Fn11783(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1+12)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn11785(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn11786(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+244)))
	return a
}
func Fn11787(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+248)))
	return a
}
func Fn11788(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+276)))
	return a
}
func Fn11789(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+264)))
	return a
}
func Fn11790(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+280)))
	return a
}
func Fn11791(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+268)))
	return a
}
func Fn11792(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+372)))
	return a
}
func Fn11794(m *base.Module, l0 float64) int32 {
	return base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0)) >> 63))
}
func Fn11822(m *base.Module) int32 {
	return 16952229
}
func Fn11823(m *base.Module) int32 {
	return 18
}
func Fn11834(m *base.Module, l0 int32) {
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
	Fn5720(m, r, s)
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
			Fn5720(m, c, t+12)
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
			Fn5720(m, d, u+12)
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
			Fn5720(m, e, v+12)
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
			Fn5720(m, f, w+12)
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
	Fn5720(m, l0, 576)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn11862(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, d, c, f, g, h, i, a int32
	e = 1
	d = *(*int32)(unsafe.Add(b, uint32(l0+200)))
	c = *(*int32)(unsafe.Add(b, uint32(l0+172)))
	if d == c {
		a = e
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(d-1))))
	if f == 10 {
		a = e
		goto a
	}
	if f == 191 {
		goto b
	}
	a = 0
a:
	return a
b:
	g = 0
	if d-c != 3 {
		a = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if h != 239 {
		a = g
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	return base.B2i32(i == 187)
}
func Fn11869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, f, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+176)))
	if uint32(b) <= uint32(l1) {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch e - 10 {
	case 0:
		d = 1
		goto b
	default:
	case 3:
		goto c
	}
a:
	d = 0
b:
	return d
c:
	c = l1 + 1
	if uint32(b) <= uint32(c) {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if f != 10 {
		goto a
	}
	return 2
}
func Fn11938(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, n, o, p, q, c, k, r, s, d, h, e, f, t, g, i int32
	var l int32
	_ = t
	j = l0 + 380
	n = *(*int32)(unsafe.Add(a, uint32(l0+212)))
	if n == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+200)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	c = p - q
	k = 0
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+388)))
	d = k
	h = r - 1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = int32(uint32(h-d)>>1) + d
	f = *(*int32)(unsafe.Add(a, uint32(s+e<<2)))
	if f == c {
		l = e
		goto c
	}
	t = base.B2i32(uint32(f) < uint32(c))
	if uint32(f) < uint32(c) {
		goto d
	}
	g = d
e:
	if uint32(f) < uint32(c) {
		goto f
	}
	i = e - 1
g:
	if uint32(g) <= uint32(i) {
		d = g
		h = i
		goto b
	}
	l = g - 1
c:
	m.StepsLeft = b
	return k + l
a:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b
	return o - 1
d:
	g = e + 1
	goto e
f:
	i = h
	goto g
}
func Fn11965(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var j, k, e, f, d, c, l, g, n, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+316)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+320)))
	e = j + k<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto c
	}
a:
	i = 0
d:
	m.StepsLeft = b
	return i
c:
	d = f
	c = e + 5
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 31 < uint32(g) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[244])))
	if int32(uint32(n)>>(uint(g)%32))&1 != 0 {
		i = d
		goto d
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(c-13)))
	if h != 0 {
		d = h
		c = c - 8
		goto e
	}
	goto a
	goto a
}
func Fn12126(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, f, g, d, c, h, i int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+8)))
	switch e - 2 {
	case 0:
		f = *(*int32)(unsafe.Add(b, uint32(l0)))
		g = *(*int32)(unsafe.Add(b, uint32(l0+4)))
		m.StepsLeft = a - 1
		Fn5720(m, f, g)
		b = m.M
		a = m.StepsLeft
	default:
	case 2:
		d = 12
		c = *(*int32)(unsafe.Add(b, uint32(l0+d)))
		h = *(*int32)(unsafe.Add(b, uint32(c+8)))
		i = *(*int32)(unsafe.Add(b, uint32(c+4)))
		m.StepsLeft = a - 1
		Fn5720(m, h, i)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn5720(m, c, d)
		b = m.M
		a = m.StepsLeft
	}
	m.StepsLeft = a - 1
	Fn5720(m, l0, 32)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12127(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12128(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12135(m *base.Module, l0 int32) {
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
		Fn5720(m, d, c<<4)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn12138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn12139(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	d := m.M
	var e, i, b, c, f, g, h int32
	e = *(*int32)(unsafe.Add(d, uint32(l0+4)))
	if e == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(d, uint32(l0)))
	b = i
	c = e - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = int32(*(*int8)(unsafe.Add(d, uint32(b))))
	g = 0
	if f < g {
		goto c
	}
	h = 1
	if c != 0 {
		b = b + h
		c = c - h
		goto b
	}
c:
	m.StepsLeft = a
	return base.B2i32(g <= f)
a:
	m.StepsLeft = a
	return 1
}
func Fn12140(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12141(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	return a
}
func Fn12142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	l := m.M
	var c, d, e, b, h, f, i, j, g, k int32
	if l2 == 0 {
		goto a
	}
	c = l0
	d = l1
	e = l2 - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b = int32(*(*uint8)(unsafe.Add(l, uint32(c))))
	if uint32((b-65)&255) < 26 {
		goto c
	}
	h = b
d:
	f = int32(*(*uint8)(unsafe.Add(l, uint32(d))))
	if uint32((f-65)&255) < 26 {
		goto e
	}
	i = f
f:
	j = h - i
	if j != 0 {
		k = j
		goto g
	}
	if b == 0 {
		goto a
	}
	g = 1
	if e != 0 {
		c = c + g
		d = d + g
		e = e - g
		goto b
	}
a:
	k = 0
g:
	m.StepsLeft = a
	return k
c:
	h = b | 32
	goto d
e:
	i = f | 32
	goto f
}
func Fn12155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, p, i, g, q, e, c, r, j, s, t, k, h, u, f, l int32
	var v, w, n, x, y, d int32
	var z, A, B, C int64
	m.StepsLeft = b - 1
	o = Fn11551(m, l2, l2+l3)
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
	q = Fn11733(m, l4, l5, g+12)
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
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[245])))
	if u != k {
		d = e
		goto a
	}
	if uint32(c) < 4 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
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
	d = base.B2i32(h+19495136 != 0)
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
func Fn12196(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, c, e int32
	m.StepsLeft = a - 1
	d = Fn11733(m, 19480084, 3, l0+40)
	b = m.M
	a = m.StepsLeft
	if d == 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	c = int32(*(*int8)(unsafe.Add(b, _consts[247])))
	if 51 <= c {
		goto e
	}
a:
	*(*int32)(unsafe.Add(b, uint32(l0+40))) = 1
	m.StepsLeft = a
	return
b:
	*(*int32)(unsafe.Add(b, uint32(l0+40))) = 4
	goto d
e:
	if c != 51 {
		goto b
	}
	e = int32(*(*int8)(unsafe.Add(b, _consts[248])))
	if 50 < e {
		goto b
	}
	goto a
	goto a
}
func Fn12200(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, w, x, y, z, A, B, C, D, s, i, E, F, G, H, I int32
	var d, J, K, L, N, e, j, k, t, O, P, Q, R, S, T, U int32
	var f, V, W, c, X, u, Y, Z, g, aa, ab, v, ac, l, ad, n int32
	var ae, af, ag, o, p, q, ah, ai, aj, ak, al, am, h, an, ao, ap int32
	var aq, ar, as, at, au, av int32
	_ = af
	r = 0
	w = m.G1
	x = m.G1
	if x == 2 {
		goto c
	}
	s = r
d:
	if base.B2i32(w == r)|base.B2i32(s == 0) != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
g:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	m.StepsLeft = b
	return
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	s = D
	goto d
e:
	i = 0
	E = m.G1
	if E == 2 {
		goto h
	}
	e = 16835931
	j = 5243
	k = i
	t = i
i:
	O = m.G1
	if O == 2 {
		goto j
	}
	f = i
k:
	V = m.G1
	if V == 0 {
		goto l
	}
	c = t
m:
	X = m.G1
	u = 0
	if base.B2i32(X == u)|base.B2i32(f == u) != 0 {
		goto n
	}
	g = k
o:
	aa = m.G1
	if base.B2i32(aa == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	l = g
q:
	ad = m.G1
	if ad == 0 {
		goto r
	}
	n = c
s:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
a:
	aq = m.G1
	if aq == 1 {
		goto g
	}
	goto f
h:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 16
	I = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	K = *(*int32)(unsafe.Add(a, uint32(d)+4))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = J
	j = K
	k = N
	t = L
	goto i
b:
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = q
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al + 4
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap + 16
	goto a
j:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 4
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	f = U
	goto k
l:
	W = *(*int32)(unsafe.Add(a, _consts[62]))
	c = W
	goto m
n:
	m.StepsLeft = b - 1
	Y = Fn4225(m)
	a = m.M
	b = m.StepsLeft
	Z = m.G1
	if Z == 1 {
		o = k
		p = c
		q = 0
		goto b
	}
	g = Y
	goto o
p:
	m.StepsLeft = b - 1
	ab = Fn7111(m, g, e, 0)
	a = m.M
	b = m.StepsLeft
	v = 1
	ac = m.G1
	if ac == v {
		o = g
		p = c
		q = v
		goto b
	}
	l = ab
	goto q
r:
	if l != 0 {
		goto a
	}
	n = c + 236
	goto s
t:
	m.StepsLeft = b - 1
	af = Fn9315(m, n, e, 3427, j)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		o = l
		p = n
		q = 2
		goto b
	}
	goto a
	goto a
}
func Fn12203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*int8)(unsafe.Add(b, uint32(l0))))
	return a>>7 | 1
}
func Fn12204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var k, t, l, d, n, e, f, g, o, p, q, h, u, c, i, j int32
	var v, r, s int32
	_ = u
	if 255 < uint32(l0) {
		goto a
	}
	if !(14 < uint32(l1)) {
		k = 1
		t = int32(*(*uint16)(unsafe.Add(b, uint32(l0<<(uint(k)%32))+uint32(_consts[249]))))
		m.StepsLeft = a
		return int32(uint32(t)>>(uint(l1)%32)) & k
	}
a:
	if uint32(l1) <= 695 {
		goto b
	}
	s = -6
c:
	m.StepsLeft = a
	return s
b:
	l = *(*int32)(unsafe.Add(b, uint32(l1<<2)+uint32(_consts[19])))
	d = 0
	n = l + 4
	e = *(*int32)(unsafe.Add(b, uint32(l)))
	if e != 0 {
		goto d
	}
	j = d
e:
	if uint32(j) < uint32(e) {
		goto f
	}
	r = d
g:
	s = r
	goto c
d:
	f = e
	g = d
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = f + g
	p = 1
	q = int32(uint32(o) >> (uint(p) % 32))
	h = *(*int32)(unsafe.Add(b, uint32(n+(o<<2|4))))
	u = base.B2i32(uint32(h) < uint32(l0))
	if uint32(h) < uint32(l0) {
		goto i
	}
	c = g
j:
	if uint32(h) < uint32(l0) {
		goto k
	}
	i = q
l:
	if uint32(c) < uint32(i) {
		f = i
		g = c
		goto h
	}
	j = c
	goto e
i:
	c = q + p
	goto j
k:
	i = f
	goto l
f:
	v = *(*int32)(unsafe.Add(b, uint32(n+j<<3)))
	r = base.B2i32(uint32(v) <= uint32(l0))
	goto g
}
func Fn12205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a int32
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(b, uint32(l0<<2)+uint32(_consts[19])))
		*(*int32)(unsafe.Add(b, uint32(l1))) = c
		a = 0
	} else {
		a = -6
	}
	return a
}
func Fn12206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[19])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn12214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12216(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	if uint32(l0) < 128 {
		return 1
	}
	if uint32(l0) < 2048 {
		return 2
	}
	if uint32(l0) < 65536 {
		return 3
	}
	if uint32(l0) < 1114112 {
		return 4
	}
	if 4294967293 < uint32(l0) {
		a = 1
	} else {
		a = -401
	}
	return a
}
func Fn12220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, b int32
	*(*int32)(unsafe.Add(a, uint32(l1))) = 128
	if l0 <= 695 {
		c = *(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[19])))
		*(*int32)(unsafe.Add(a, uint32(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn12221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	f := m.M
	var b, d, e, c int32
	if uint32(l1) <= uint32(l0) {
		c = l1
		goto a
	}
	if uint32(l2) <= uint32(l1) {
		c = l1
		goto a
	}
	b = l1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d = b - 1
	if uint32(b) <= uint32(l0) {
		goto c
	}
	e = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	if e < -64 {
		b = d
		goto b
	}
c:
	c = d + 1
a:
	m.StepsLeft = a
	return c
}
func Fn12223(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = 0
	*(*uint16)(unsafe.Add(b, uint32(l0))) = uint16(a)
	return a
}
func Fn12225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d, i int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e == 1 {
		f = 10
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
		b = 1
		c = l0 + b
		g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
		h = g | 4
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(h)
		d = b
	} else {
		d = 0
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	return d
}
func Fn12226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var b, c, e, j, k, f, d, g, h int32
	if l2 != 0 {
		goto b
	}
a:
	h = 0
c:
	m.StepsLeft = a
	return h
b:
	b = l0
	c = l1
	e = l2
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint32(b))))
	k = int32(*(*uint8)(unsafe.Add(i, uint32(c))))
	f = j - k
	if f != 0 {
		h = f
		goto c
	}
	d = 1
	g = e - d
	if g != 0 {
		b = b + d
		c = c + d
		e = g
		goto d
	}
	goto a
	goto a
}
func Fn12227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 28
	return -1
}
func Fn12228(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12229(m *base.Module) {
	return
}
func Fn12230(m *base.Module, l0 int32, l1 int32) {
	return
}
func Fn12231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12232(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12235(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12236(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12238(m *base.Module) int32 {
	return 0
}
func Fn12239(m *base.Module) int32 {
	return 0
}
func Fn12240(m *base.Module) int32 {
	return 0
}
func Fn12241(m *base.Module) int32 {
	return 0
}
func Fn12242(m *base.Module) int32 {
	return 0
}
func Fn12243(m *base.Module) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return 0
}
func Fn12244(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn12245(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return 0
}
func Fn12247(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12249(m *base.Module) {
	return
}
func Fn12250(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12251(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 58
	return -1
}
func Fn12253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	b = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[250]))) = uint16(b)
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l0 + 65556
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	return
}
func Fn12254(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, b, i, j, k, l int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[250]))))
	if c == 1 {
		m.G1 = 0
		d = dynamicOffset(m.G2)
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		f = m.G2
		g = *(*int32)(unsafe.Add(a, uint32(f)+4))
		if uint32(g) < uint32(e) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			h = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[250]))) = uint8(h)
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[251])) = l1
		b = l0 + 12
		*(*int32)(unsafe.Add(a, _consts[252])) = b
		m.G1 = 1
		m.G2 = b
		i = dynamicOffset(m.G2)
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = m.G2
		l = *(*int32)(unsafe.Add(a, uint32(k)+4))
		if uint32(l) < uint32(j) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			return
		}
	}
}
func Fn12255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d, f, g, h, i, e, j, k int32
	b = *(*int32)(unsafe.Add(a, _consts[251]))
	if b == 0 {
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(c)
		return c
	}
	d = 0
	*(*int32)(unsafe.Add(a, _consts[251])) = d
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))))
	if i == d {
		e = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[253]))) = uint8(e)
		*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(e)
		return 0
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[250]))) = uint8(j)
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l3))) = uint8(k)
	return b + 12
}
func Fn12256(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, g, c, d, h, i, j, k, l, n, o, p, e, q, r int32
	f = int32(*(*uint8)(unsafe.Add(a, _consts[254])))
	if f == 0 {
		g = 20256820
		*(*int32)(unsafe.Add(a, _consts[255])) = g
		c = 20125740
		*(*int32)(unsafe.Add(a, _consts[256])) = 20125748
		d = 1
		*(*uint8)(unsafe.Add(a, _consts[254])) = uint8(d)
		*(*int32)(unsafe.Add(a, _consts[257])) = c
		*(*int32)(unsafe.Add(a, _consts[252])) = c
		m.G1 = d
		m.G2 = c
		h = dynamicOffset(m.G2)
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		j = m.G2
		k = *(*int32)(unsafe.Add(a, uint32(j)+4))
		if uint32(k) < uint32(i) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			m.StepsLeft = b
			return
		}
	} else {
		m.G1 = 0
		l = dynamicOffset(m.G2)
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		o = m.G2
		p = *(*int32)(unsafe.Add(a, uint32(o)+4))
		if uint32(p) < uint32(n) {
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 0
			*(*int32)(unsafe.Add(a, _consts[257])) = e
			*(*uint8)(unsafe.Add(a, _consts[254])) = uint8(e)
			q = *(*int32)(unsafe.Add(a, _consts[256]))
			r = *(*int32)(unsafe.Add(a, _consts[255]))
			m.StepsLeft = b - 1
			m.T0[l0].(func(*base.Module, int32, int32))(m, q, r)
			a = m.M
			b = m.StepsLeft
			m.StepsLeft = b
			return
		}
	}
}
func Fn12257(m *base.Module) int32 {
	b := m.M
	var a int32
	a = m.G0
	*(*int32)(unsafe.Add(b, _consts[0])) = a
	return 0
}
func Fn12258(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[0]))
	return a
}
func Fn12262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l2
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = 0
	return
}
func Fn12270(m *base.Module, l0 int32, l1 int32) int32 {
	return 2
}
func Fn12271(m *base.Module, l0 int32) {
	return
}
func Fn12272(m *base.Module) {
	return
}
func Fn12273(m *base.Module) {
	return
}
func Fn12274(m *base.Module) {
	return
}
func Fn12275(m *base.Module) {
	return
}
func Fn12277(m *base.Module, l0 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[194])) = 16898003
	return -1
}
func Fn12278(m *base.Module) int32 {
	a := m.M
	var b, c int32
	_ = b
	b = 20306000
	c = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, _consts[194])) = 0
	return c
}
func Fn12279(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[194])) = 16897958
	return 0
}
func Fn12280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[194])) = 16897981
	return 0
}
func Fn12282(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int32
	c = *(*int32)(unsafe.Add(b, uint32(l0-8)))
	if l1 != c {
		*(*int32)(unsafe.Add(b, _consts[119])) = 28
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a - 1
	Fn12593(m, l0-24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn12283(m *base.Module, l0 int32) {
	return
}
func Fn12284(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[119])) = 28
		return 4355
	}
	switch l0 - 9 {
	case 0, 10:
		*(*int32)(unsafe.Add(a, _consts[119])) = 28
		return 4355
	default:
		b = l0 << 2
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219])))
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[219]))) = l1
		return c
	}
}
func Fn12289(m *base.Module, l0 int32) {
	return
}
func Fn12291(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var l, n, b, G, f, H, g, I, o, h, J, i, d, p, q, r int32
	var s, j, t, u, v, k, w, x, K, e, y, z, A, B, C, D int32
	var E, F, L, N int32
	l = 20054656
	if 4294967232 <= uint32(l0-65) {
		goto c
	}
	C = l
d:
	D = *(*int32)(unsafe.Add(c, _consts[258]))
	if D == 0 {
		goto e
	}
	F = D
f:
	L = *(*int32)(unsafe.Add(c, uint32(F)+20))
	m.StepsLeft = a - 1
	N = Fn12459(m, C, L)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return N
c:
	n = l0
	b = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if b&3 == 0 {
		d = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(c, uint32(b))))
	if G == 0 {
		goto h
	}
	f = b + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(c, uint32(f))))
	if H == 0 {
		e = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(c, uint32(g))))
	if I == 0 {
		e = g
		goto b
	}
	o = 3
	h = b + o
	if h&o == 0 {
		d = h
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	if J == 0 {
		e = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	d = i
a:
	p = d - 5
	q = d - 4
i:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(c, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto i
	}
	v = s
	k = j
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	K = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if K != 0 {
		v = x
		k = k + w
		goto j
	}
	e = x
b:
	y = e - b
k:
	z = 1
	A = y + b + z
	B = n - z
	if B != 0 {
		n = B
		b = A
		goto g
	}
	C = A
	goto d
h:
	y = 0
	goto k
e:
	E = 20306372
	*(*int32)(unsafe.Add(c, _consts[258])) = E
	F = E
	goto f
}
func Fn12292(m *base.Module) int32 {
	return 42
}
func Fn12293(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, h, i, j, k, l, n, d, e, o, p, q, r, s int32
	var t, u int32
	_ = o
	c = 0
	f = m.G1
	g = m.G1
	if g == 2 {
		goto b
	}
	d = c
c:
	if base.B2i32(f == c)|base.B2i32(d == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	q = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	s = m.G2
	t = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(s))) = u + 4
	m.StepsLeft = b
	return
b:
	h = m.G2
	i = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j - 4
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = n
	goto c
d:
	e = 1
	m.StepsLeft = b - 1
	o = Fn12351(m, e, 0, 20306280)
	a = m.M
	b = m.StepsLeft
	p = m.G1
	if p == e {
		goto e
	}
	goto a
	goto a
}
func Fn12308(m *base.Module, l0 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12593(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12309(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn12592(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn12311(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	return a
}
func Fn12312(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	m.StepsLeft = a - 1
	Fn12593(m, d)
	b = m.M
	a = m.StepsLeft
	e = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	m.StepsLeft = a - 1
	Fn12593(m, e)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn12593(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return c
}
func Fn12315(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn12316(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(l1)
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	return
}
func Fn12317(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	return a
}
func Fn12345(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0-4096, int32(20))
	if uint32(a) <= 11 {
		c = *(*int32)(unsafe.Add(d, uint32(a<<2)+uint32(_consts[259])))
		b = c
	} else {
		b = 0
	}
	return b
}
func Fn12405(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, V, W, X, Y, Z, aa, I, ab, ac, ad, J, e, ae, af, ag int32
	var ah, ai, l, aj, ak, al, am, K, L, N, f, an, ao, ap, aq, ar int32
	var as, at, g, au, av, n, o, h, i, aw, O, ax, ay, p, az, P int32
	var Q, j, q, aA, aB, c, w, x, y, z, A, B, C, D, aC, R int32
	var aD, aE, d, k, E, aF, aG, aH, F, aI, G, S, T, aJ, aK, aL int32
	var H, aM, r, s, t, u, aN, aO, aP, aQ, aR, aS, v, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1 int32
	U = m.G1
	if U == 2 {
		goto f
	}
	I = 0
g:
	ab = m.G1
	if ab == 0 {
		goto h
	}
i:
	ad = m.G1
	J = 0
	if base.B2i32(ad == J)|base.B2i32(I == J) != 0 {
		goto j
	}
b:
	m.StepsLeft = b
	return
k:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	m.StepsLeft = b
	return
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 4
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	I = aa
	goto g
h:
	ac = *(*int32)(unsafe.Add(a, _consts[260]))
	if ac != -1 {
		goto b
	}
	goto i
j:
	e = 0
	ae = m.G1
	if ae == 2 {
		goto l
	}
	K = e
	L = e
	N = e
	f = e
m:
	an = m.G1
	if an == 2 {
		goto n
	}
	g = e
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	o = K
	h = L
	i = N
q:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(g == O) != 0 {
		goto r
	}
	p = o
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	j = p
	q = h
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	B = j
	C = q
	D = f
w:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	d = B
	k = C
	E = D
A:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	F = E
C:
	aI = m.G1
	if aI == 0 {
		goto D
	}
E:
	G = d
	S = k
	T = F
F:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	H = G
c:
	aM = m.G1
	if aM == 0 {
		goto J
	}
d:
	aW = m.G1
	if aW == 1 {
		goto k
	}
	goto b
l:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 16
	ai = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+8))
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = aj
	L = am
	N = ak
	f = al
	goto m
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = u
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	goto d
n:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	g = at
	goto o
p:
	av = m.G0
	n = av - 16
	m.G0 = n
	o = n + 12
	h = n + 8
	i = n
	goto q
r:
	m.StepsLeft = b - 1
	ax = Fn12349(m, o, h)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		r = o
		s = h
		t = f
		u = 0
		goto a
	}
	p = ax
	goto s
t:
	if p != 0 {
		G = p
		S = h
		T = f
		goto F
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P != 0 {
		Q = P + 1
		j = Q
		q = base.B2i32(Q == 0)
		goto u
	}
	H = 20306316
	goto c
v:
	if q != 0 {
		y = j
		z = q
		A = f
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	c = Fn12589(m, aB)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(c == 0)
	if c == 0 {
		y = j
		z = c
		A = w
		goto e
	}
	m.StepsLeft = b - 1
	x = Fn12594(m, j, 4)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		d = x
		k = c
		E = w
		goto A
	}
	m.StepsLeft = b - 1
	Fn12592(m, c)
	a = m.M
	b = m.StepsLeft
	y = x
	z = c
	A = w
e:
	B = y
	C = z
	D = A
	goto w
x:
	m.StepsLeft = b - 1
	Fn12320(m, 70)
	a = m.M
	b = m.StepsLeft
	R = 1
	aD = m.G1
	if aD == R {
		r = B
		s = C
		t = D
		u = R
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	aG = Fn12348(m, d, k)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		r = d
		s = k
		t = E
		u = 2
		goto a
	}
	F = aG
	goto C
D:
	if F == 0 {
		H = d
		goto c
	}
	m.StepsLeft = b - 1
	Fn12592(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	goto E
G:
	m.StepsLeft = b - 1
	Fn12320(m, 71)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		r = G
		s = S
		t = T
		u = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[260])) = H
	m.G0 = i + 16
	goto d
}
func Fn12407(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, U, V, W, X, Y, Z, aa, ab, J, e, ac, ad, ae, af, ag int32
	var l, ah, ai, aj, ak, K, L, N, f, al, am, an, ao, ap, aq, ar int32
	var g, as, at, n, o, h, i, au, O, av, aw, p, ax, P, Q, j int32
	var q, ay, az, c, w, x, y, z, A, B, C, D, aA, R, aB, aC int32
	var d, k, E, aD, aE, aF, F, aG, G, S, T, aH, aI, aJ, H, aK int32
	var r, s, t, u, aL, aM, aN, aO, aP, aQ, v, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ int32
	I = 0
	U = m.G1
	V = m.G1
	if V == 2 {
		goto e
	}
	J = I
f:
	if base.B2i32(U == I)|base.B2i32(J == 0) != 0 {
		goto g
	}
h:
	m.StepsLeft = b
	return
i:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	m.StepsLeft = b
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	J = ab
	goto f
g:
	e = 0
	ac = m.G1
	if ac == 2 {
		goto j
	}
	K = e
	L = e
	N = e
	f = e
k:
	al = m.G1
	if al == 2 {
		goto l
	}
	g = e
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	o = K
	h = L
	i = N
o:
	au = m.G1
	O = 0
	if base.B2i32(au == O)|base.B2i32(g == O) != 0 {
		goto p
	}
	p = o
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	j = p
	q = h
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	B = j
	C = q
	D = f
u:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	d = B
	k = C
	E = D
y:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	F = E
A:
	aG = m.G1
	if aG == 0 {
		goto B
	}
C:
	G = d
	S = k
	T = F
D:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
F:
	aJ = m.G1
	if aJ == 0 {
		goto G
	}
	H = G
b:
	aK = m.G1
	if aK == 0 {
		goto H
	}
c:
	aU = m.G1
	if aU == 1 {
		goto i
	}
	goto h
j:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 16
	ag = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	K = ah
	L = ak
	N = ai
	f = aj
	goto k
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = u
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	goto c
l:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	g = ar
	goto m
n:
	at = m.G0
	n = at - 16
	m.G0 = n
	o = n + 12
	h = n + 8
	i = n
	goto o
p:
	m.StepsLeft = b - 1
	av = Fn12349(m, o, h)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		r = o
		s = h
		t = f
		u = 0
		goto a
	}
	p = av
	goto q
r:
	if p != 0 {
		G = p
		S = h
		T = f
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if P != 0 {
		Q = P + 1
		j = Q
		q = base.B2i32(Q == 0)
		goto s
	}
	H = 20306316
	goto b
t:
	if q != 0 {
		y = j
		z = q
		A = f
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m.StepsLeft = b - 1
	c = Fn12589(m, az)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(c == 0)
	if c == 0 {
		y = j
		z = c
		A = w
		goto d
	}
	m.StepsLeft = b - 1
	x = Fn12594(m, j, 4)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		d = x
		k = c
		E = w
		goto y
	}
	m.StepsLeft = b - 1
	Fn12592(m, c)
	a = m.M
	b = m.StepsLeft
	y = x
	z = c
	A = w
d:
	B = y
	C = z
	D = A
	goto u
v:
	m.StepsLeft = b - 1
	Fn12320(m, 70)
	a = m.M
	b = m.StepsLeft
	R = 1
	aB = m.G1
	if aB == R {
		r = B
		s = C
		t = D
		u = R
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	aE = Fn12348(m, d, k)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		r = d
		s = k
		t = E
		u = 2
		goto a
	}
	F = aE
	goto A
B:
	if F == 0 {
		H = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn12592(m, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	goto C
E:
	m.StepsLeft = b - 1
	Fn12320(m, 71)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		r = G
		s = S
		t = T
		u = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, _consts[260])) = H
	m.G0 = i + 16
	goto c
}
func Fn12408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, A, j, f, B, g, C, h, D, o, i, E, k, d, p, q int32
	var r, s, l, t, u, v, n, w, x, F, e, y, G, z int32
	_ = G
	c = *(*int32)(unsafe.Add(b, _consts[261]))
	if l0 == 0 {
		goto d
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if B == 0 {
		goto e
	}
	g = c + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if C == 0 {
		e = g
		goto b
	}
	h = c + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if D == 0 {
		e = h
		goto b
	}
	o = 3
	i = c + o
	if i&o == 0 {
		d = i
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if E == 0 {
		e = i
		goto b
	}
	k = c + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
a:
	p = d - 5
	q = d - 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	r = 4
	s = p + r
	l = q + r
	t = *(*int32)(unsafe.Add(b, uint32(l)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = l
		goto f
	}
	v = s
	n = l
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = 1
	x = v + w
	F = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if F != 0 {
		v = x
		n = n + w
		goto g
	}
	e = x
b:
	y = e - c
h:
	if uint32(l1) < uint32(y+1) {
		goto i
	}
	m.StepsLeft = a - 1
	G = Fn12570(m, l0, c)
	b = m.M
	a = m.StepsLeft
	z = l0
j:
	m.StepsLeft = a
	return z
d:
	m.StepsLeft = a - 1
	A = Fn12576(m, c)
	b = m.M
	a = m.StepsLeft
	j = A + 1
	m.StepsLeft = a - 1
	f = Fn12589(m, j)
	b = m.M
	a = m.StepsLeft
	if f == 0 {
		goto c
	}
	if j == 0 {
		goto c
	}
	base.MemoryCopy(m, f, c, j)
c:
	if f != 0 {
		z = f
		goto j
	}
	*(*int32)(unsafe.Add(b, _consts[119])) = 48
	m.StepsLeft = a
	return 0
e:
	y = 0
	goto h
i:
	*(*int32)(unsafe.Add(b, _consts[119])) = 68
	m.StepsLeft = a
	return 0
}
func Fn12425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 52
	return -1
}
func Fn12426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = 52
	return -1
}
func Fn12434(m *base.Module) {
	a := m.M
	var b, c, d int32
	b = 20306400
	*(*int32)(unsafe.Add(a, _consts[262])) = b
	*(*int32)(unsafe.Add(a, _consts[263])) = 0
	c = 16777216
	*(*int32)(unsafe.Add(a, _consts[264])) = c
	*(*int32)(unsafe.Add(a, _consts[265])) = c
	*(*int32)(unsafe.Add(a, _consts[266])) = b
	*(*int32)(unsafe.Add(a, _consts[267])) = b
	d = *(*int32)(unsafe.Add(a, _consts[268]))
	*(*int32)(unsafe.Add(a, _consts[269])) = d
	*(*int32)(unsafe.Add(a, _consts[270])) = 8388608
	return
}
func Fn12440(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(b, _consts[258]))
	if c == 0 {
		d = 20306372
		*(*int32)(unsafe.Add(b, _consts[258])) = d
		e = d
	} else {
		e = c
	}
	if uint32(l0) <= 76 {
		f = l0
	} else {
		f = 0
	}
	g = int32(*(*uint16)(unsafe.Add(b, uint32(f<<1)+uint32(_consts[271]))))
	h = *(*int32)(unsafe.Add(b, uint32(e)+20))
	m.StepsLeft = a - 1
	i = Fn12459(m, g+20056176, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return i
}
func Fn12442(m *base.Module) {
	return
}
func Fn12444(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var e, b, c, d int32
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = l1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = base.I64_extend_i32_s(e - b)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l1 == 0 {
		d = c
	} else {
		if base.I64_extend_i32_s(c-b) <= l1 {
			d = c
		} else {
			d = b + base.I32_wrap_i64(l1)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d
	return
}
func Fn12447(m *base.Module, l0 int32) int32 {
	var a int32
	a = 16711935
	return base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
}
func Fn12448(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0)>>(uint(a)%32))) & 65535
}
func Fn12450(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	} else {
	}
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	} else {
	}
	if l4 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l4))) = 0
	} else {
	}
	if l5 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l5))) = 20057894
	} else {
	}
	return
}
func Fn12451(m *base.Module, l0 int32, l1 int32) int32 {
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
				N = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[272]))))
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
		*(*int32)(unsafe.Add(a, _consts[119])) = 61
		m.StepsLeft = c
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = 20057894
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = 0
	m.StepsLeft = c
	return l1
}
func Fn12452(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var e, c, g, f int32
	var d, h int64
	e = 20306508
	d = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 18310926899920143615 <= uint64(d-67908586878892801) {
		goto b
	}
a:
	*(*int32)(unsafe.Add(b, _consts[119])) = 61
	f = 0
c:
	m.StepsLeft = a
	return f
b:
	c = 0
	m.StepsLeft = a - 1
	Fn12450(m, d, c, 20306540, 20306544, c, 20306548)
	b = m.M
	a = m.StepsLeft
	h = int64(*(*int32)(unsafe.Add(b, _consts[273])))
	m.StepsLeft = a - 1
	g = Fn12449(m, d+h, e)
	b = m.M
	a = m.StepsLeft
	if c <= g {
		f = e
		goto c
	}
	goto a
	goto a
}
func Fn12453(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var t, ac, u, v, w, x, j, y, k, z, A, l, B, C int64
	var D, E, F, G, H, d, I, ad, e, n, J, ae, f, o, K, af int32
	var g, L, b, N, p, O, P, Q, q, R, h, S, ag, r, T, U int32
	var V, W, X, i, ah, Y, Z, ai, aa, s, ab int32
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(t-67908586878892801) {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[119])) = 61
	ab = 0
d:
	m.StepsLeft = c
	return ab
b:
	D = l1 + 32
	E = l1 + 36
	F = l1 + 40
	if D != 0 {
		goto e
	}
f:
	if E != 0 {
		goto g
	}
h:
	if F != 0 {
		goto i
	}
j:
	ac = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	u = t + ac
	G = -1
	if uint64(u-67908586878892801) < 18310926899920143615 {
		s = G
		goto a
	}
	v = u - 951868800
	w = 86400
	x = base.I64_div_s(v, w)
	j = v - x*w
	y = 63
	k = j>>(uint(y)%64) + x
	z = 146097
	A = base.I64_div_s(k, z)
	l = k - A*z
	H = base.I32_wrap_i64(l)
	if l < 0 {
		goto k
	}
	d = H
l:
	I = 36524
	ad = base.I32_div_u_s(d, I)
	if uint32(d-146096) < uint32(I) {
		goto m
	}
	e = ad
n:
	n = e*-36524 + d
	J = 1461
	ae = base.I32_div_s(n, J)
	if uint32(n-36525) < uint32(J) {
		goto o
	}
	f = ae
p:
	o = f*-1461 + n
	K = 365
	af = base.I32_div_s(o, K)
	if uint32(o-1460) < uint32(K) {
		goto q
	}
	g = af
r:
	L = 31
	B = base.I64_rem_s(k+3, int64(7))
	b = g*-365 + o
	N = 0
	if L <= b {
		goto s
	}
	h = N
	S = b
t:
	ag = base.B2i32(9 < uint32(h))
	C = (l>>(uint(y)%64)+A)*400 + base.I64_extend_i32_s(f<<2+e*100+g) + base.I64_extend_i32_u(ag)
	if uint64(C-2147483548) < 18446744069414584320 {
		s = G
		goto a
	}
	r = 0
	T = 306
	if b < T {
		goto u
	}
	U = b - T
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = U
	V = base.I32_wrap_i64(B)
	if B < 0 {
		goto w
	}
	W = V
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = S + 1
	X = base.I32_wrap_i64(j)
	if j < 0 {
		goto y
	}
	i = X
z:
	ah = base.I32_div_u_s(i, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(C) + 100
	Y = 60
	Z = base.I32_div_u_s(i, Y)
	ai = base.I32_rem_u_s(Z, Y)
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ai
	if 9 < uint32(h) {
		goto A
	}
	aa = 2
B:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = aa + h
	*(*int32)(unsafe.Add(a, uint32(l1))) = i - Z*60
	s = 0
a:
	if 0 <= s {
		ab = l1
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto h
i:
	*(*int32)(unsafe.Add(a, uint32(F))) = 20057894
	goto j
k:
	d = H + 146097
	goto l
m:
	e = 3
	goto n
o:
	f = 24
	goto p
q:
	g = 3
	goto r
s:
	p = N
	O = b
	P = L
C:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Q = p + 1
	q = O - P
	R = int32(*(*int8)(unsafe.Add(a, uint32(p)+uint32(_consts[272]))))
	if R <= q {
		p = Q
		O = q
		P = R
		goto C
	}
	h = Q
	S = q
	goto t
u:
	U = b + base.B2i32(g == r)&(base.B2i32(e == r)|base.B2i32(f != r)) + 59
	goto v
w:
	W = V + 7
	goto x
y:
	i = X + 86400
	goto z
A:
	aa = -10
	goto B
}
func Fn12455(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	a = *(*int32)(unsafe.Add(d, uint32(l0<<2)+uint32(_consts[274])))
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
func Fn12458(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if uint32(l0) <= 250 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(c, _consts[119])) = 28
	return -1
c:
	if -2 < a {
		goto d
	}
	switch a&255 - 1 {
	case 0:
		b = 200809
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	case 5, 6:
		goto h
	case 9:
		goto i
	case 10:
		goto j
	}
d:
	b = a
e:
	return b
a:
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[275]))))
	if a != 0 {
		goto c
	}
	goto b
i:
	return 0
h:
	return 1
j:
	return 2147483647
g:
	return 65536
f:
	return 131072
}
func Fn12459(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn12461(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, _consts[258]))
	if b == 0 {
		*(*int32)(unsafe.Add(a, _consts[258])) = 20306372
	} else {
	}
	return l0
}
func Fn12463(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var n, o, g, x, p, f, q, d, r, s, e, h, j, t, y, u int32
	var v, w, k, i, z, A, B, b, l int32
	n = *(*int32)(unsafe.Add(c, _consts[258]))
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
	s = 16938479
j:
	l = s
d:
	m.StepsLeft = a
	return l
f:
	o = 20306372
	*(*int32)(unsafe.Add(c, _consts[258])) = o
	g = o
	goto g
h:
	x = *(*int32)(unsafe.Add(c, uint32(g)))
	if x != 0 {
		goto k
	}
	p = 16927970
l:
	l = p
	goto d
k:
	p = 16947370
	goto l
c:
	e = 17014558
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
	B = Fn12460(m, i, A)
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
	h = 20058784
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
	h = 20058464
	goto b
m:
	if 1 < uint32(d) {
		b = e
		goto a
	}
	h = 20058454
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
	y = Fn12576(m, j)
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
func Fn12465(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	var n, g int32
	var e, a, j, h, o, p, q, c, r, s, k, t, l, d, u, i float64
	var v, x, y float64
	var f, w int64
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>52)) & 2047
	if uint32(n) <= 1023 {
		goto e
	}
	if uint32(n) <= 1048 {
		goto f
	}
	m.StepsLeft = b - 1
	y = Fn12496(m, l0)
	b = m.StepsLeft
	m.StepsLeft = b
	return base.F64_add(y, float64(0.6931471805599453))
e:
	e = base.F64_add(l0, float64(-1))
	a = base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(e, e), base.F64_add(e, e))))
	j = float64(0)
	f = base.I64_reinterpret_f64(a)
	if f <= 4601133429810003967 {
		goto g
	}
	if uint64(f) <= 9218868437227405311 {
		goto b
	}
	i = a
a:
	m.StepsLeft = b
	return i
c:
	i = u
	goto a
d:
	k = base.F64_div(c, base.F64_add(c, float64(2)))
	t = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	l = base.F64_mul(k, k)
	d = base.F64_mul(l, l)
	u = base.F64_add(base.F64_mul(r, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(k, base.F64_add(t, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(l, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), s), t)))
	goto c
b:
	h = base.F64_add(a, float64(1))
	w = base.I64_reinterpret_f64(h)
	g = base.I32_wrap_i64(int64(uint64(w)>>32)) + 614242
	if uint32(g) <= 1129316351 {
		goto h
	}
	p = j
i:
	q = base.F64_convert_i32_s(int32(uint32(g)>>20) - 1023)
	c = base.F64_add(base.F64_reinterpret_i64(w&4294967295|base.I64_extend_i32_u(g&1048575+1072079006)<<32), float64(-1))
	r = q
	s = base.F64_add(base.F64_mul(q, float64(1.9082149292705877e-10)), p)
	goto d
g:
	if 13830554455654793216 <= uint64(f) {
		goto j
	}
	if uint32(base.I32_wrap_i64(int64(uint64(f)>>31))) < 2034237440 {
		goto k
	}
	if 13822319959671308288 <= uint64(f) {
		goto b
	}
	c = a
	r = j
	s = j
	goto d
j:
	if base.F64_eq(a, float64(-1)) != 0 {
		u = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	i = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
k:
	i = a
	goto a
h:
	if 1074790399 < uint32(g) {
		goto l
	}
	o = base.F64_sub(a, base.F64_add(h, float64(-1)))
m:
	p = base.F64_div(o, h)
	goto i
l:
	o = base.F64_add(base.F64_sub(a, h), float64(1))
	goto m
f:
	v = float64(-1)
	m.StepsLeft = b - 1
	x = Fn12496(m, base.F64_add(base.F64_add(l0, l0), base.F64_div(v, base.F64_add(l0, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), v))))))
	b = m.StepsLeft
	m.StepsLeft = b
	return x
}
func Fn12470(m *base.Module, l0 float64) float64 {
	var b, n, o, a, i, f, p, q, r, c, s, t, j, u, k, d float64
	var v, g, l, w float64
	var x, e, y int64
	var z, h int32
	b = base.F64_abs(l0)
	x = base.I64_reinterpret_f64(l0)
	z = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if uint32(z) <= 1021 {
		goto e
	}
	o = base.F64_div(b, base.F64_sub(float64(1), b))
	a = base.F64_add(o, o)
f:
	i = float64(0)
	e = base.I64_reinterpret_f64(a)
	if e <= 4601133429810003967 {
		goto g
	}
	if uint64(e) <= 9218868437227405311 {
		goto b
	}
	g = a
a:
	l = base.F64_mul(g, float64(0.5))
h:
	if x < 0 {
		goto i
	}
	w = l
j:
	return w
e:
	if uint32(z) < 991 {
		l = b
		goto h
	}
	n = base.F64_add(b, b)
	a = base.F64_add(n, base.F64_div(base.F64_mul(b, n), base.F64_sub(float64(1), b)))
	goto f
c:
	g = v
	goto a
d:
	j = base.F64_div(c, base.F64_add(c, float64(2)))
	u = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	k = base.F64_mul(j, j)
	d = base.F64_mul(k, k)
	v = base.F64_add(base.F64_mul(s, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(j, base.F64_add(u, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), t), u)))
	goto c
b:
	f = base.F64_add(a, float64(1))
	y = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(int64(uint64(y)>>32)) + 614242
	if uint32(h) <= 1129316351 {
		goto k
	}
	q = i
l:
	r = base.F64_convert_i32_s(int32(uint32(h)>>20) - 1023)
	c = base.F64_add(base.F64_reinterpret_i64(y&4294967295|base.I64_extend_i32_u(h&1048575+1072079006)<<32), float64(-1))
	s = r
	t = base.F64_add(base.F64_mul(r, float64(1.9082149292705877e-10)), q)
	goto d
g:
	if 13830554455654793216 <= uint64(e) {
		goto m
	}
	if uint32(base.I32_wrap_i64(int64(uint64(e)>>31))) < 2034237440 {
		goto n
	}
	if 13822319959671308288 <= uint64(e) {
		goto b
	}
	c = a
	s = i
	t = i
	goto d
m:
	if base.F64_eq(a, float64(-1)) != 0 {
		v = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	g = base.F64_div(base.F64_sub(a, a), float64(0))
	goto a
n:
	g = a
	goto a
k:
	if 1074790399 < uint32(h) {
		goto o
	}
	p = base.F64_sub(a, base.F64_add(f, float64(-1)))
p:
	q = base.F64_div(p, f)
	goto l
o:
	p = base.F64_add(base.F64_sub(a, f), float64(1))
	goto p
i:
	w = base.F64_neg(l)
	goto j
}
func Fn12477(m *base.Module, l0 float64) float64 {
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
	u = Fn12484(m, 0)
	a = m.M
	b = m.StepsLeft
	c = u
a:
	p = float64(2.247116418577895e+307)
	m.StepsLeft = b
	return base.F64_mul(base.F64_mul(c, p), p)
b:
	v = *(*float64)(unsafe.Add(a, _consts[276]))
	j = *(*float64)(unsafe.Add(a, _consts[277]))
	k = base.F64_add(base.F64_mul(f, v), j)
	l = base.F64_sub(k, j)
	w = *(*float64)(unsafe.Add(a, _consts[278]))
	x = *(*float64)(unsafe.Add(a, _consts[279]))
	d = base.F64_add(base.F64_mul(l, w), base.F64_add(base.F64_mul(l, x), f))
	g = base.F64_mul(d, d)
	y = *(*float64)(unsafe.Add(a, _consts[280]))
	z = *(*float64)(unsafe.Add(a, _consts[281]))
	A = *(*float64)(unsafe.Add(a, _consts[282]))
	B = *(*float64)(unsafe.Add(a, _consts[283]))
	i = base.I64_reinterpret_f64(k)
	s = base.I32_wrap_i64(i) << 4 & 2032
	C = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	n = base.F64_add(base.F64_mul(base.F64_mul(g, g), base.F64_add(base.F64_mul(d, y), z)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(d, A), B)), base.F64_add(C, d)))
	E = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[285])))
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
	t = Fn12483(m, 0)
	a = m.M
	b = m.StepsLeft
	c = t
	goto a
h:
	m.StepsLeft = b - 1
	D = Fn12486(m, n, q, i)
	a = m.M
	b = m.StepsLeft
	c = D
	goto a
}
func Fn12482(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn12483(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn12484(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn12492(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn12494(m *base.Module, l0 int32) float64 {
	var a float64
	if l0 != 0 {
		a = math.Float64frombits(uint64(0xfff0000000000000))
	} else {
		a = math.Float64frombits(uint64(0x7ff0000000000000))
	}
	return a
}
func Fn12495(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn12503(m *base.Module, l0 int64) int32 {
	var b, c, a int32
	var d, e int64
	b = base.I32_wrap_i64(int64(uint64(l0)>>52)) & 2047
	if uint32(b) < 1023 {
		a = 0
	} else {
		if 1075 < uint32(b) {
			a = 2
		} else {
			d = 1
			e = d << (uint(base.I64_extend_i32_u(1075-b)) % 64)
			if (e-d)&l0 != 0 {
				a = 0
			} else {
				if l0&e == 0 {
					c = 2
				} else {
					c = 1
				}
				a = c
			}
		}
	}
	return a
}
func Fn12510(m *base.Module, l0 float64) float64 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	w := m.M
	var Z, g, l, x, y, aa, z, ab, A, B, C, ac, D, E int32
	var n, F, d, o, h, G, a, H, j, I, J, K, L, N, p, q float64
	var O, c, r, i, P, b, s, e, Q, R, S, T, U, t, V, W float64
	var X, k float64
	var u, v, Y int64
	Z = m.G0
	g = Z - 16
	m.G0 = g
	l = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if uint32(l) <= 1072243195 {
		if uint32(l) < 1044381696 {
			k = l0
		} else {
			n = float64(0)
			x = 0
			u = base.I64_reinterpret_f64(l0)
			y = base.B2i32(uint64(u&9223372002495037440) < 4604249089280835585)
			if y == x {
				aa = base.B2i32(0 <= u)
				if 0 <= u {
					F = n
				} else {
					F = base.F64_neg(n)
				}
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), F))
				o = float64(0)
				z = aa
			} else {
				d = l0
				o = n
				z = x
			}
			h = base.F64_mul(d, d)
			G = base.F64_mul(d, h)
			a = base.F64_mul(h, h)
			H = base.F64_add(base.F64_mul(G, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(G, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), o)), o))
			j = base.F64_add(d, H)
			if y == 0 {
				I = base.F64_convert_i32_s(int32(1))
				J = base.F64_add(d, base.F64_sub(H, base.F64_div(base.F64_mul(j, j), base.F64_add(j, I))))
				K = base.F64_sub(I, base.F64_add(J, J))
				if z != 0 {
					L = K
				} else {
					L = base.F64_neg(K)
				}
				N = L
			} else {
				N = j
			}
			k = N
		}
	} else {
		if 2146435072 <= uint32(l) {
			k = base.F64_sub(l0, l0)
		} else {
			m.StepsLeft = f - 1
			ab = Fn12474(m, l0, g)
			w = m.M
			f = m.StepsLeft
			p = *(*float64)(unsafe.Add(w, uint32(g)))
			q = *(*float64)(unsafe.Add(w, uint32(g)+8))
			A = ab & 1
			B = 0
			v = base.I64_reinterpret_f64(p)
			C = base.B2i32(uint64(v&9223372002495037440) < 4604249089280835585)
			if C == B {
				ac = base.B2i32(0 <= v)
				if 0 <= v {
					O = q
				} else {
					O = base.F64_neg(q)
				}
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(p)), base.F64_sub(float64(3.061616997868383e-17), O))
				r = float64(0)
				D = ac
			} else {
				c = p
				r = q
				D = B
			}
			i = base.F64_mul(c, c)
			P = base.F64_mul(c, i)
			b = base.F64_mul(i, i)
			s = base.F64_add(base.F64_mul(P, float64(0.3333333333333341)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(P, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), r)), r))
			e = base.F64_add(c, s)
			if C == 0 {
				E = 1
				Q = base.F64_convert_i32_s(E - A<<(uint(E)%32))
				R = base.F64_add(c, base.F64_sub(s, base.F64_div(base.F64_mul(e, e), base.F64_add(e, Q))))
				S = base.F64_sub(Q, base.F64_add(R, R))
				if D != 0 {
					T = S
				} else {
					T = base.F64_neg(S)
				}
				X = T
			} else {
				if A != 0 {
					U = base.F64_div(float64(-1), e)
					Y = -4294967296
					t = base.F64_reinterpret_i64(base.I64_reinterpret_f64(U) & Y)
					V = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & Y)
					W = base.F64_add(base.F64_mul(U, base.F64_add(base.F64_mul(t, base.F64_sub(s, base.F64_sub(V, c))), base.F64_add(base.F64_mul(t, V), float64(1)))), t)
				} else {
					W = e
				}
				X = W
			}
			k = X
		}
	}
	m.G0 = g + 16
	m.StepsLeft = f
	return k
}
func Fn12514(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = *(*int32)(unsafe.Add(b, _consts[258]))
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
	*(*int32)(unsafe.Add(b, _consts[119])) = 25
l:
	k = -1
	goto d
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
f:
	g = 20306372
	*(*int32)(unsafe.Add(b, _consts[258])) = g
	h = g
	goto g
h:
	if a&-128 == 57216 {
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
		c = 1
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[119])) = 25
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
func Fn12528(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+56))
	if a < 0 {
		*(*int32)(unsafe.Add(c, _consts[119])) = 8
		b = -1
	} else {
		b = a
	}
	return b
}
func Fn12529(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, p, g, h, i, q, j, d, k, l, r, n, e, f, o int32
	_ = p
	b = int32(*(*uint8)(unsafe.Add(c, uint32(l0))))
	p = base.B2i32(b == 114)
	if b == 114 {
		g = 67108864
	} else {
		g = 268435456
	}
	h = 43
	m.StepsLeft = a - 1
	i = Fn12568(m, l0, h)
	c = m.M
	a = m.StepsLeft
	q = int32(*(*uint8)(unsafe.Add(c, uint32(i))))
	if q == h {
		j = i
	} else {
		j = 0
	}
	if j != 0 {
		d = 335544320
	} else {
		d = g
	}
	k = 120
	m.StepsLeft = a - 1
	l = Fn12568(m, l0, k)
	c = m.M
	a = m.StepsLeft
	r = int32(*(*uint8)(unsafe.Add(c, uint32(l))))
	if r == k {
		n = l
	} else {
		n = 0
	}
	if n != 0 {
		e = d | 16384
	} else {
		e = d
	}
	if b == 114 {
		f = e
	} else {
		f = e | 4096
	}
	if b == 119 {
		o = f | 32768
	} else {
		o = f
	}
	m.StepsLeft = a
	return o | base.B2i32(b == 97)
}
func Fn12538(m *base.Module) int32 {
	return 20306556
}
func Fn12540(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 20306556
	b = *(*int32)(unsafe.Add(a, _consts[286]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	} else {
	}
	*(*int32)(unsafe.Add(a, _consts[286])) = l0
	return l0
}
func Fn12544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, e, f, d int32
	b = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if l2 == 2 {
		goto c
	}
	if 1 < uint32(l2) {
		d = b
		goto d
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l3) < 8 {
		goto b
	}
	c = 8
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l3 - c
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1 + c
b:
	if l2 != 1 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 10
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f | 64
	d = 0
d:
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	goto a
}
func Fn12557(m *base.Module, l0 int32, l1 int32) {
	if l1 != 0 {
		base.MemoryFill(m, l0, int32(0), l1)
	} else {
	}
	return
}
func Fn12564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12565(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
func Fn12566(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	g := m.M
	var h, k, i, c, a, d, l, n, o, p, q, f, b, r, j, s int32
	h = 0
	k = int32(*(*uint8)(unsafe.Add(g, uint32(l0))))
	if k == h {
		f = l1
		b = h
		goto a
	}
	i = l0 + 1
	c = l1
	a = k
c:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	d = int32(*(*uint8)(unsafe.Add(g, uint32(c))))
	if d == 0 {
		goto d
	}
	if a == d {
		goto b
	}
	if uint32(a-65) < 26 {
		goto e
	}
	l = a
f:
	if uint32(d-65) < 26 {
		goto g
	}
	n = d
h:
	if l == n {
		goto b
	}
	f = c
	b = a
a:
	if uint32(b-65) < 26 {
		goto i
	}
	r = b
j:
	j = int32(*(*uint8)(unsafe.Add(g, uint32(f))))
	if uint32(j-65) < 26 {
		goto k
	}
	s = j
l:
	m.StepsLeft = e
	return r - s
m:
	f = p
	b = h
	goto a
d:
	f = c
	b = a
	goto a
b:
	o = 1
	p = c + o
	q = int32(*(*uint8)(unsafe.Add(g, uint32(i))))
	if q != 0 {
		i = i + o
		c = p
		a = q
		goto c
	}
	goto m
e:
	l = a | 32
	goto f
g:
	n = d | 32
	goto h
i:
	r = b | 32
	goto j
k:
	s = j | 32
	goto l
}
func Fn12569(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12571(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12573(m *base.Module, l0 int32) int32 {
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
	l = Fn12590(m, k)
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
func Fn12574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	V = Fn12558(m, l0, 0, l2)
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
	aO = Fn12576(m, aG)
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
func Fn12578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	f := m.M
	var j, k, g, a, h, c, l, i, n, o, d, e, p, q, r int32
	if l2 == 0 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	if j == 0 {
		goto c
	}
	k = 1
	g = l0 + k
	a = l1
	h = l2 - k
	c = j
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = int32(*(*uint8)(unsafe.Add(f, uint32(a))))
	if c != l {
		d = a
		e = c
		goto a
	}
	if l == 0 {
		d = a
		e = c
		goto a
	}
	if h == 0 {
		d = a
		e = c
		goto a
	}
	i = 1
	n = a + i
	o = int32(*(*uint8)(unsafe.Add(f, uint32(g))))
	if o != 0 {
		g = g + i
		a = n
		h = h - i
		c = o
		goto d
	}
	d = n
	e = 0
a:
	p = d
	q = e
e:
	r = int32(*(*uint8)(unsafe.Add(f, uint32(p))))
	m.StepsLeft = b
	return q - r
b:
	m.StepsLeft = b
	return 0
c:
	p = l1
	q = 0
	goto e
}
func Fn12580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12582(m *base.Module, l0 int32, l1 int32) int32 {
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
	v = Fn12568(m, l0, base.I32_extend8_s(f))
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
func Fn12583(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12592(m *base.Module, l0 int32) {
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
	aJ = *(*int32)(unsafe.Add(a, _consts[287]))
	if uint32(c) < uint32(aJ) {
		goto b
	}
	i = D + A
	aK = *(*int32)(unsafe.Add(a, _consts[288]))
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
	*(*int32)(unsafe.Add(a, _consts[289])) = i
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
	at = *(*int32)(unsafe.Add(a, _consts[290]))
	au = int32(1) << (uint(r) % 32)
	if at&au == 0 {
		goto o
	}
	if r != 31 {
		goto p
	}
	av = 0
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[291])))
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
	a6 = 20308680
	a7 = *(*int32)(unsafe.Add(a, _consts[292]))
	aH = a7 - 1
	if aH != 0 {
		goto v
	}
	aI = -1
w:
	*(*int32)(unsafe.Add(a, _consts[292])) = aI
	goto b
e:
	if s == 0 {
		e = i
		b = c
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = aa << 2
	aN = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[291])))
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
	aL = 20308648
	aM = *(*int32)(unsafe.Add(a, _consts[293]))
	*(*int32)(unsafe.Add(a, _consts[293])) = aM & base.I32_rotl(int32(-2), int32(uint32(A)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[291]))) = g
	if g != 0 {
		goto A
	}
	aO = 20308652
	aP = *(*int32)(unsafe.Add(a, _consts[290]))
	*(*int32)(unsafe.Add(a, _consts[290])) = aP & base.I32_rotl(int32(-2), aa)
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
	*(*int32)(unsafe.Add(a, _consts[289])) = v
	goto d
f:
	if w == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = am << 2
	aZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[291])))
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
	aR = *(*int32)(unsafe.Add(a, _consts[294]))
	if aR == d {
		goto Q
	}
	ae = *(*int32)(unsafe.Add(a, _consts[288]))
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
	*(*int32)(unsafe.Add(a, _consts[294])) = b
	aS = 20308660
	aT = *(*int32)(unsafe.Add(a, _consts[295]))
	ac = aT + e
	*(*int32)(unsafe.Add(a, _consts[295])) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac | 1
	aU = *(*int32)(unsafe.Add(a, _consts[288]))
	if b != aU {
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, _consts[289])) = ad
	*(*int32)(unsafe.Add(a, _consts[288])) = ad
	goto d
R:
	*(*int32)(unsafe.Add(a, _consts[288])) = b
	aV = 20308656
	aW = *(*int32)(unsafe.Add(a, _consts[289]))
	B = aW + e
	*(*int32)(unsafe.Add(a, _consts[289])) = B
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
	aX = 20308648
	aY = *(*int32)(unsafe.Add(a, _consts[293]))
	*(*int32)(unsafe.Add(a, _consts[293])) = aY & base.I32_rotl(int32(-2), int32(uint32(q)>>3))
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
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[291]))) = h
	if h != 0 {
		goto M
	}
	a0 = 20308652
	a1 = *(*int32)(unsafe.Add(a, _consts[290]))
	*(*int32)(unsafe.Add(a, _consts[290])) = a1 & base.I32_rotl(int32(-2), am)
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
	ao = N + 20308688
	ap = *(*int32)(unsafe.Add(a, _consts[293]))
	aq = int32(1) << (uint(int32(uint32(j)>>3)) % 32)
	if ap&aq == 0 {
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[296])))
	O = a3
X:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[296]))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	goto d
W:
	*(*int32)(unsafe.Add(a, _consts[293])) = int32(int64(aq) | int64(ap))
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
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[291]))) = b
	*(*int32)(unsafe.Add(a, _consts[290])) = int32(int64(at) | int64(au))
	ay = 24
	az = P + 20308952
	aA = 8
	goto t
p:
	av = 25 - int32(uint32(r)>>1)
	goto q
v:
	aI = aH
	goto w
}
func Fn12594(m *base.Module, l0 int32, l1 int32) int32 {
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
	c = Fn12590(m, b)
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
func Fn12597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, o, w, x, p, y, h, k, d, f, i, g, q, z, A, B int32
	var C, c, j, r, L, N, l, D, E, O, P, F, Q, e, s, t int32
	var G, H, I, J, R, u, v, n int32
	if l1 == 16 {
		goto e
	}
	o = 28
	if l1&3 != 0 {
		n = o
		goto a
	}
	w = int32(uint32(l1) >> 2)
	if w == 0 {
		n = o
		goto a
	}
	if 1 < uint32(base.I32_popcnt(w)) {
		n = o
		goto a
	}
	if uint32(-64-l1) < uint32(l2) {
		goto f
	}
	x = 16
	if uint32(l1) <= uint32(x) {
		goto g
	}
	p = l1
h:
	y = 16
	if uint32(p) <= uint32(y) {
		goto i
	}
	h = p
j:
	if h&(h-1) == 0 {
		goto k
	}
	k = 32
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) < uint32(h) {
		k = k << 1
		goto l
	}
	d = k
m:
	if uint32(-64-d) <= uint32(l2) {
		goto n
	}
	if uint32(l2) < 11 {
		goto o
	}
	f = (l2 + 19) & -16
p:
	m.StepsLeft = b - 1
	i = Fn12590(m, d+f+12)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto q
	}
	g = i - 8
	if (d-1)&i == 0 {
		goto r
	}
	q = i - 4
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	A = 0
	B = (d+i-1)&(A-d) - 8
	if uint32(B-g) <= 15 {
		goto s
	}
	C = A
t:
	c = B + C
	j = c - g
	r = z&-8 - j
	if z&3 == 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = 1
	D = 2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r | N&l | D
	E = c + r
	O = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = O | l
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j | P&l | D
	F = j + g
	Q = *(*int32)(unsafe.Add(a, uint32(F)+4))
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q | l
	m.StepsLeft = b - 1
	Fn12596(m, g, j)
	a = m.M
	b = m.StepsLeft
	e = c
b:
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if s&3 == 0 {
		goto c
	}
	t = s & -8
	if uint32(t) <= uint32(f+16) {
		goto c
	}
	G = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f | s&G | 2
	H = e + f
	I = t - f
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I | 3
	J = e + t
	R = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = R | G
	m.StepsLeft = b - 1
	Fn12596(m, H, I)
	a = m.M
	b = m.StepsLeft
c:
	u = e + 8
d:
	v = u
v:
	if v == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	n = 0
a:
	m.StepsLeft = b
	return n
e:
	m.StepsLeft = b - 1
	K = Fn12590(m, l2)
	a = m.M
	b = m.StepsLeft
	v = K
	goto v
f:
	m.StepsLeft = b
	return 48
g:
	p = x
	goto h
i:
	h = y
	goto j
k:
	d = h
	goto m
n:
	*(*int32)(unsafe.Add(a, _consts[119])) = 48
	u = 0
	goto d
o:
	f = 16
	goto p
q:
	u = 0
	goto d
r:
	e = g
	goto b
s:
	C = d
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L + j
	e = c
	goto b
w:
	m.StepsLeft = b
	return 48
}
func Fn12599(m *base.Module, l0 int32) int32 {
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
func Fn12602(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	var a, b, c, d int64
	var e, f int32
	a = l1 & 9223372036854775807
	b = 9223090561878065152
	if a == b {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(b) < uint64(a))
	}
	c = l3 & 9223372036854775807
	d = 9223090561878065152
	if c == d {
		f = base.B2i32(l2 != 0)
	} else {
		f = base.B2i32(uint64(d) < uint64(c))
	}
	return e | f
}
func Fn12604(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.M
	var l, a, d, b, i, j, e int32
	var c, k, f, g int64
	l = m.G0
	a = l - 16
	m.G0 = a
	d = base.I32_wrap_i64(int64(uint64(l1)>>48)) & 32767
	if uint32(d) < 16383 {
		e = 0
	} else {
		if uint32(d-16415) <= 4294967263 {
			e = base.I32_wrap_i64(l1>>63) ^ 2147483647
		} else {
			c = l1&281474976710655 | 281474976710656
			b = 16495 - d
			if b&64 != 0 {
				f = int64(uint64(c) >> (uint(base.I64_extend_i32_u(b+-64)) % 64))
				g = 0
			} else {
				if b == 0 {
					f = l0
					g = c
				} else {
					k = base.I64_extend_i32_u(b)
					f = c<<(uint(base.I64_extend_i32_u(64-b))%64) | int64(uint64(l0)>>(uint(k)%64))
					g = int64(uint64(c) >> (uint(k) % 64))
				}
			}
			*(*int64)(unsafe.Add(h, uint32(a))) = f
			*(*int64)(unsafe.Add(h, uint32(a)+8)) = g
			i = *(*int32)(unsafe.Add(h, uint32(a)))
			if 0 <= l1 {
				j = i
			} else {
				j = 0 - i
			}
			e = j
		}
	}
	m.G0 = a + 16
	return e
}
func Fn12607(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, g, c int32
	var d, h, i, e, f, n, o, j, k int64
	l = m.G0
	a = l - 16
	m.G0 = a
	if l1 == 0 {
		j = 0
		k = 0
	} else {
		d = base.I64_extend_i32_u(l1)
		h = 0
		g = base.I32_clz(l1)
		c = 112 - (g ^ 31)
		if c&64 != 0 {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c+-64)) % 64)
		} else {
			if c == 0 {
				e = d
				f = h
			} else {
				i = base.I64_extend_i32_u(c)
				e = d << (uint(i) % 64)
				f = h<<(uint(i)%64) | int64(uint64(d)>>(uint(base.I64_extend_i32_u(64-c))%64))
			}
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		n = *(*int64)(unsafe.Add(b, uint32(a)+8))
		o = *(*int64)(unsafe.Add(b, uint32(a)))
		j = n ^ 281474976710656 + base.I64_extend_i32_u(16414-g)<<48
		k = o
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = k
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
	m.G0 = a + 16
	return
}
func Fn12609(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b int32
	var f, g int64
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	m.StepsLeft = a - 1
	Fn12600(m, b, l1, l2, l3, l4^int64(-9223372036854775807-1))
	c = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(c, uint32(b)+8))
	g = *(*int64)(unsafe.Add(c, uint32(b)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	m.G0 = b + d
	m.StepsLeft = a
	return
}
func Fn12610(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = 0
		b = l1 << (uint(base.I64_extend_i32_u(l3+-64)) % 64)
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l1 << (uint(c) % 64)
			b = l2<<(uint(c)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-l3))%64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn12611(m *base.Module) int32 {
	return 0
}
func Fn12612(m *base.Module) int32 {
	return 0
}
func Fn12613(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	d := m.M
	var c, a, b int64
	if l3&64 != 0 {
		a = int64(uint64(l2) >> (uint(base.I64_extend_i32_u(l3+-64)) % 64))
		b = 0
	} else {
		if l3 == 0 {
			a = l1
			b = l2
		} else {
			c = base.I64_extend_i32_u(l3)
			a = l2<<(uint(base.I64_extend_i32_u(64-l3))%64) | int64(uint64(l1)>>(uint(c)%64))
			b = int64(uint64(l2) >> (uint(c) % 64))
		}
	}
	*(*int64)(unsafe.Add(d, uint32(l0))) = a
	*(*int64)(unsafe.Add(d, uint32(l0)+8)) = b
	return
}
func Fn12614(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	j := m.M
	var a, c, d, b, e, f, g, h, i int64
	a = 32
	c = int64(uint64(l3) >> (uint(a) % 64))
	d = int64(uint64(l1) >> (uint(a) % 64))
	b = 4294967295
	e = l3 & b
	f = l1 & b
	g = e * f
	h = int64(uint64(g)>>(uint(a)%64)) + e*d
	i = f*c + h&b
	*(*int64)(unsafe.Add(j, uint32(l0)+8)) = l1*l4 + l2*l3 + c*d + int64(uint64(h)>>(uint(a)%64)) + int64(uint64(i)>>(uint(a)%64))
	*(*int64)(unsafe.Add(j, uint32(l0))) = g&b | i<<(uint(a)%64)
	return
}
func Fn12616(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var e, d, b int32
	var f, g int64
	e = m.G0
	d = 16
	b = e - d
	m.G0 = b
	m.StepsLeft = a - 1
	Fn12615(m, b, l1, l2, l3, l4, 0)
	c = m.M
	a = m.StepsLeft
	f = *(*int64)(unsafe.Add(c, uint32(b)+8))
	g = *(*int64)(unsafe.Add(c, uint32(b)))
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	m.G0 = b + d
	m.StepsLeft = a
	return
}
func Fn12617(m *base.Module, l0 int32) {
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
func Fn12618(m *base.Module) {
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
func Fn12619(m *base.Module, l0 int32) {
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
func Fn12620(m *base.Module) {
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
func Fn12621(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}

//go:noinline
func dynamicOffset(i int32) int32 { return i }
