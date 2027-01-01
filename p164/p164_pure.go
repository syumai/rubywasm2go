package p164

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p154"
	"unsafe"
)

func Fn65(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.StepsLeft
	d := m.M
	var e, h, i, a, g, f, j, b int64
	e = 4
	if l1 == 0 {
		b = e
		goto a
	}
	if l1&7 != 0 {
		b = e
		goto a
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(d, uint64(l1)))
	if h&31 != 12 {
		b = e
		goto a
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+32)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(d, uint64(l1)+24))
	a = i & -2
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a != 25405728 {
		goto c
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+40)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(l1)+32))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(d, uint64(f)))
	b = j
a:
	m.StepsLeft = c
	return b
c:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+112)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(a)+104))
	if g != 0 {
		a = g
		goto b
	}
	b = e
	goto a
}
func Fn72(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a<<3 + 8
}
func Fn74(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	return a + 25
}
func Fn121(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, t, z, g, x, h, n, A, e, u, B, C, i, r, D, E int64
	var F, o, c, v, G, j, y, k, p, H, f, w, I, J, l, s int64
	var K, L, N, q int64
	var O, P, Q, R, S, T int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)))
	t = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, _consts[1]))
	if x == t {
		goto h
	}
	e = x
i:
	if e != 0 {
		goto j
	}
k:
	u = e
c:
	m.StepsLeft = d - 1
	B = Fn4772(m, u)
	a = m.M
	d = m.StepsLeft
	i = B
l:
	if b == 0 {
		o = b
		goto a
	}
	if b&7 != 0 {
		o = b
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if P == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(r+48) >= 1073741824 || !guarded && uint64(r+48)|(m.MemSize.Load()-uint64(r+48+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(r+48)))
	if D == i {
		goto d
	}
	if guarded && uint64(i+28) >= 1073741824 || !guarded && uint64(i+28)|(m.MemSize.Load()-uint64(i+28+1)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(i+28))))
	if Q&128 == 0 {
		o = b
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(b)))
	if E&31 != 30 {
		o = b
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(b+16)))
	o = F
a:
	m.G0 = g + 16
	*(*int64)(unsafe.Add(a, uint64(l0))) = o
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	v = 0
	G = m.G0
	j = G - 16
	m.G0 = j
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	if y == v {
		goto m
	}
	f = y
n:
	if f != 0 {
		goto o
	}
e:
	w = f
f:
	m.StepsLeft = d - 1
	I = Fn4772(m, w)
	a = m.M
	d = m.StepsLeft
	l = I
p:
	if c == 0 {
		q = c
		goto b
	}
	if c&7 != 0 {
		q = c
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if S == 0 {
		goto g
	}
	if guarded && uint64(c&-65536) >= 1073741824 || !guarded && uint64(c&-65536)|(m.MemSize.Load()-uint64(c&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(c&-65536)))
	if guarded && uint64(s+48) >= 1073741824 || !guarded && uint64(s+48)|(m.MemSize.Load()-uint64(s+48+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(s+48)))
	if K == l {
		goto g
	}
	if guarded && uint64(l+28) >= 1073741824 || !guarded && uint64(l+28)|(m.MemSize.Load()-uint64(l+28+1)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l+28))))
	if T&128 == 0 {
		q = c
		goto b
	}
g:
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(c)))
	if L&31 != 30 {
		q = c
		goto b
	}
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(c+16)))
	q = N
b:
	m.G0 = j + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = q
	m.StepsLeft = d
	return
q:
	if guarded && uint64(e+592) >= 1073741824 || !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(e+592)))
	i = C
	goto l
h:
	h = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = h
	if h == 0 {
		u = t
		goto c
	}
	if guarded && uint64(h+48) >= 1073741824 || !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if n == 0 {
		u = t
		goto c
	}
	if guarded && uint64(n+24) >= 1073741824 || !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(n+24)))
	e = A
	goto i
j:
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	if O == 0 {
		goto q
	}
	goto k
r:
	if guarded && uint64(f+592) >= 1073741824 || !guarded && uint64(f+592)|(m.MemSize.Load()-uint64(f+592+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(f+592)))
	l = J
	goto p
m:
	k = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(j) >= 1073741824 || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = k
	if k == 0 {
		w = v
		goto f
	}
	if guarded && uint64(k+48) >= 1073741824 || !guarded && uint64(k+48)|(m.MemSize.Load()-uint64(k+48+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(k+48)))
	if p == 0 {
		w = v
		goto f
	}
	if guarded && uint64(p+24) >= 1073741824 || !guarded && uint64(p+24)|(m.MemSize.Load()-uint64(p+24+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(p+24)))
	f = H
	goto n
o:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if R == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn144(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	return a * 24
}
func Fn147(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	return a << 3
}
func Fn148(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, r, v, c, i, s, b, p, w, f, t, g, j, x, e, q int64
	var y, z, h, n, A, B, C, k, l, u, D int64
	var E, F, G int32
	o = 0
	if l0 == o {
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+32)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(l0)+24))
	if r == 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if v == 0 {
		goto b
	}
	c = o
	i = r
	s = o
f:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if guarded && uint64(c+i) >= 1073741824 || !guarded && uint64(c+i)|(m.MemSize.Load()-uint64(c+i+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(c+i)))
	p = 0
	w = m.G0
	f = w - 16
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, _consts[1]))
	if t == p {
		goto g
	}
	e = t
h:
	if e != 0 {
		goto i
	}
c:
	q = e
d:
	m.StepsLeft = d - 1
	y = Fn4772(m, q)
	a = m.M
	d = m.StepsLeft
	h = y
j:
	if b == 0 {
		k = b
		goto a
	}
	if b&7 != 0 {
		k = b
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if F == 0 {
		goto e
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(n+48) >= 1073741824 || !guarded && uint64(n+48)|(m.MemSize.Load()-uint64(n+48+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(n+48)))
	if A == h {
		goto e
	}
	if guarded && uint64(h+28) >= 1073741824 || !guarded && uint64(h+28)|(m.MemSize.Load()-uint64(h+28+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(h+28))))
	if G&128 == 0 {
		k = b
		goto a
	}
e:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(b)))
	if B&31 != 30 {
		k = b
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(b+16)))
	k = C
a:
	m.G0 = f + 16
	l = *(*int64)(unsafe.Add(a, uint64(l0)+24))
	if guarded && uint64(l+c) >= 1073741824 || !guarded && uint64(l+c)|(m.MemSize.Load()-uint64(l+c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+c))) = k
	u = s + 1
	D = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if uint64(u) < uint64(D) {
		c = c + 8
		i = l
		s = u
		goto f
	}
b:
	m.StepsLeft = d
	return
k:
	if guarded && uint64(e+592) >= 1073741824 || !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(e+592)))
	h = z
	goto j
g:
	g = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = g
	if g == 0 {
		q = p
		goto d
	}
	if guarded && uint64(g+48) >= 1073741824 || !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(g+48)))
	if j == 0 {
		q = p
		goto d
	}
	if guarded && uint64(j+24) >= 1073741824 || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(j+24)))
	e = x
	goto h
i:
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	if E == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn151(m *base.Module, l0 int64) int64 {
	a := m.M
	var b, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+696)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+688))
	c = *(*int64)(unsafe.Add(a, uint64(l0)+656))
	return b*24 + c<<3
}
func Fn206(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ai, aD, r, aw, s, N, aE, j, aj, aF, aG, t, ab, aH, aI int64
	var aJ, O, d, ak, aK, u, ax, v, P, aL, k, al, aM, aN, w, ac int64
	var aO, aP, aQ, Q, e, am, aR, x, ay, y, R, aS, l, an, aT, aU int64
	var z, ad, aV, aW, aX, S, f, ao, aY, A, az, B, T, aZ, n, ap int64
	var a0, a1, C, ae, a2, a3, a4, U, g, aq, a5, D, aA, E, V, a6 int64
	var o, ar, a7, a8, F, af, a9, ba, bb, W, h, as, bc, G, aB, H int64
	var X, bd, p, at, be, bf, I, ag, bg, bh, bi, Y, i, au, bj, J int64
	var aC, K, Z, bk, q, av, bl, bm, L, ah, bn, bo, bp, aa int64
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)))
	ai = 0
	aD = m.G0
	r = aD - 16
	m.G0 = r
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, _consts[1]))
	if aw == ai {
		goto w
	}
	j = aw
x:
	if j != 0 {
		goto y
	}
z:
	aj = j
h:
	m.StepsLeft = b - 1
	aF = Fn4772(m, aj)
	a = m.M
	b = m.StepsLeft
	t = aF
A:
	if c == 0 {
		O = c
		goto a
	}
	if c&7 != 0 {
		O = c
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if br == 0 {
		goto i
	}
	if guarded && uint64(c&-65536) >= 1073741824 || !guarded && uint64(c&-65536)|(m.MemSize.Load()-uint64(c&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int64)(unsafe.Add(a, uint64(c&-65536)))
	if guarded && uint64(ab+48) >= 1073741824 || !guarded && uint64(ab+48)|(m.MemSize.Load()-uint64(ab+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aH = *(*int64)(unsafe.Add(a, uint64(ab+48)))
	if aH == t {
		goto i
	}
	if guarded && uint64(t+28) >= 1073741824 || !guarded && uint64(t+28)|(m.MemSize.Load()-uint64(t+28+1)) >= 1<<48 {
		panic(oob{})
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint64(t+28))))
	if bs&128 == 0 {
		O = c
		goto a
	}
i:
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(c)))
	if aI&31 != 30 {
		O = c
		goto a
	}
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aJ = *(*int64)(unsafe.Add(a, uint64(c+16)))
	O = aJ
a:
	m.G0 = r + 16
	*(*int64)(unsafe.Add(a, uint64(l0))) = O
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ak = 0
	aK = m.G0
	u = aK - 16
	m.G0 = u
	ax = *(*int64)(unsafe.Add(a, _consts[1]))
	if ax == ak {
		goto B
	}
	k = ax
C:
	if k != 0 {
		goto D
	}
E:
	al = k
j:
	m.StepsLeft = b - 1
	aM = Fn4772(m, al)
	a = m.M
	b = m.StepsLeft
	w = aM
F:
	if d == 0 {
		Q = d
		goto b
	}
	if d&7 != 0 {
		Q = d
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if bu == 0 {
		goto k
	}
	if guarded && uint64(d&-65536) >= 1073741824 || !guarded && uint64(d&-65536)|(m.MemSize.Load()-uint64(d&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	ac = *(*int64)(unsafe.Add(a, uint64(d&-65536)))
	if guarded && uint64(ac+48) >= 1073741824 || !guarded && uint64(ac+48)|(m.MemSize.Load()-uint64(ac+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aO = *(*int64)(unsafe.Add(a, uint64(ac+48)))
	if aO == w {
		goto k
	}
	if guarded && uint64(w+28) >= 1073741824 || !guarded && uint64(w+28)|(m.MemSize.Load()-uint64(w+28+1)) >= 1<<48 {
		panic(oob{})
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint64(w+28))))
	if bv&128 == 0 {
		Q = d
		goto b
	}
k:
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	aP = *(*int64)(unsafe.Add(a, uint64(d)))
	if aP&31 != 30 {
		Q = d
		goto b
	}
	if !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aQ = *(*int64)(unsafe.Add(a, uint64(d+16)))
	Q = aQ
b:
	m.G0 = u + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Q
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	am = 0
	aR = m.G0
	x = aR - 16
	m.G0 = x
	ay = *(*int64)(unsafe.Add(a, _consts[1]))
	if ay == am {
		goto G
	}
	l = ay
H:
	if l != 0 {
		goto I
	}
J:
	an = l
l:
	m.StepsLeft = b - 1
	aT = Fn4772(m, an)
	a = m.M
	b = m.StepsLeft
	z = aT
K:
	if e == 0 {
		S = e
		goto c
	}
	if e&7 != 0 {
		S = e
		goto c
	}
	bx = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if bx == 0 {
		goto m
	}
	if guarded && uint64(e&-65536) >= 1073741824 || !guarded && uint64(e&-65536)|(m.MemSize.Load()-uint64(e&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(e&-65536)))
	if guarded && uint64(ad+48) >= 1073741824 || !guarded && uint64(ad+48)|(m.MemSize.Load()-uint64(ad+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aV = *(*int64)(unsafe.Add(a, uint64(ad+48)))
	if aV == z {
		goto m
	}
	if guarded && uint64(z+28) >= 1073741824 || !guarded && uint64(z+28)|(m.MemSize.Load()-uint64(z+28+1)) >= 1<<48 {
		panic(oob{})
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint64(z+28))))
	if by&128 == 0 {
		S = e
		goto c
	}
m:
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	aW = *(*int64)(unsafe.Add(a, uint64(e)))
	if aW&31 != 30 {
		S = e
		goto c
	}
	if !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aX = *(*int64)(unsafe.Add(a, uint64(e+16)))
	S = aX
c:
	m.G0 = x + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = S
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+32)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(l0)+24))
	ao = 0
	aY = m.G0
	A = aY - 16
	m.G0 = A
	az = *(*int64)(unsafe.Add(a, _consts[1]))
	if az == ao {
		goto L
	}
	n = az
M:
	if n != 0 {
		goto N
	}
O:
	ap = n
n:
	m.StepsLeft = b - 1
	a0 = Fn4772(m, ap)
	a = m.M
	b = m.StepsLeft
	C = a0
P:
	if f == 0 {
		U = f
		goto d
	}
	if f&7 != 0 {
		U = f
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if bA == 0 {
		goto o
	}
	if guarded && uint64(f&-65536) >= 1073741824 || !guarded && uint64(f&-65536)|(m.MemSize.Load()-uint64(f&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(f&-65536)))
	if guarded && uint64(ae+48) >= 1073741824 || !guarded && uint64(ae+48)|(m.MemSize.Load()-uint64(ae+48+8)) >= 1<<48 {
		panic(oob{})
	}
	a2 = *(*int64)(unsafe.Add(a, uint64(ae+48)))
	if a2 == C {
		goto o
	}
	if guarded && uint64(C+28) >= 1073741824 || !guarded && uint64(C+28)|(m.MemSize.Load()-uint64(C+28+1)) >= 1<<48 {
		panic(oob{})
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint64(C+28))))
	if bB&128 == 0 {
		U = f
		goto d
	}
o:
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	a3 = *(*int64)(unsafe.Add(a, uint64(f)))
	if a3&31 != 30 {
		U = f
		goto d
	}
	if !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a4 = *(*int64)(unsafe.Add(a, uint64(f+16)))
	U = a4
d:
	m.G0 = A + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+24)) = U
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+40)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0)+32))
	aq = 0
	a5 = m.G0
	D = a5 - 16
	m.G0 = D
	aA = *(*int64)(unsafe.Add(a, _consts[1]))
	if aA == aq {
		goto Q
	}
	o = aA
R:
	if o != 0 {
		goto S
	}
T:
	ar = o
p:
	m.StepsLeft = b - 1
	a7 = Fn4772(m, ar)
	a = m.M
	b = m.StepsLeft
	F = a7
U:
	if g == 0 {
		W = g
		goto e
	}
	if g&7 != 0 {
		W = g
		goto e
	}
	bD = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if bD == 0 {
		goto q
	}
	if guarded && uint64(g&-65536) >= 1073741824 || !guarded && uint64(g&-65536)|(m.MemSize.Load()-uint64(g&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(g&-65536)))
	if guarded && uint64(af+48) >= 1073741824 || !guarded && uint64(af+48)|(m.MemSize.Load()-uint64(af+48+8)) >= 1<<48 {
		panic(oob{})
	}
	a9 = *(*int64)(unsafe.Add(a, uint64(af+48)))
	if a9 == F {
		goto q
	}
	if guarded && uint64(F+28) >= 1073741824 || !guarded && uint64(F+28)|(m.MemSize.Load()-uint64(F+28+1)) >= 1<<48 {
		panic(oob{})
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint64(F+28))))
	if bE&128 == 0 {
		W = g
		goto e
	}
q:
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	ba = *(*int64)(unsafe.Add(a, uint64(g)))
	if ba&31 != 30 {
		W = g
		goto e
	}
	if !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int64)(unsafe.Add(a, uint64(g+16)))
	W = bb
e:
	m.G0 = D + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+32)) = W
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+48)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0)+40))
	as = 0
	bc = m.G0
	G = bc - 16
	m.G0 = G
	aB = *(*int64)(unsafe.Add(a, _consts[1]))
	if aB == as {
		goto V
	}
	p = aB
W:
	if p != 0 {
		goto X
	}
Y:
	at = p
r:
	m.StepsLeft = b - 1
	be = Fn4772(m, at)
	a = m.M
	b = m.StepsLeft
	I = be
Z:
	if h == 0 {
		Y = h
		goto f
	}
	if h&7 != 0 {
		Y = h
		goto f
	}
	bG = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if bG == 0 {
		goto s
	}
	if guarded && uint64(h&-65536) >= 1073741824 || !guarded && uint64(h&-65536)|(m.MemSize.Load()-uint64(h&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(h&-65536)))
	if guarded && uint64(ag+48) >= 1073741824 || !guarded && uint64(ag+48)|(m.MemSize.Load()-uint64(ag+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bg = *(*int64)(unsafe.Add(a, uint64(ag+48)))
	if bg == I {
		goto s
	}
	if guarded && uint64(I+28) >= 1073741824 || !guarded && uint64(I+28)|(m.MemSize.Load()-uint64(I+28+1)) >= 1<<48 {
		panic(oob{})
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint64(I+28))))
	if bH&128 == 0 {
		Y = h
		goto f
	}
s:
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	bh = *(*int64)(unsafe.Add(a, uint64(h)))
	if bh&31 != 30 {
		Y = h
		goto f
	}
	if !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bi = *(*int64)(unsafe.Add(a, uint64(h+16)))
	Y = bi
f:
	m.G0 = G + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+40)) = Y
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+88)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l0)+80))
	au = 0
	bj = m.G0
	J = bj - 16
	m.G0 = J
	aC = *(*int64)(unsafe.Add(a, _consts[1]))
	if aC == au {
		goto aa
	}
	q = aC
ab:
	if q != 0 {
		goto ac
	}
t:
	av = q
u:
	m.StepsLeft = b - 1
	bl = Fn4772(m, av)
	a = m.M
	b = m.StepsLeft
	L = bl
ad:
	if i == 0 {
		aa = i
		goto g
	}
	if i&7 != 0 {
		aa = i
		goto g
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if bJ == 0 {
		goto v
	}
	if guarded && uint64(i&-65536) >= 1073741824 || !guarded && uint64(i&-65536)|(m.MemSize.Load()-uint64(i&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(i&-65536)))
	if guarded && uint64(ah+48) >= 1073741824 || !guarded && uint64(ah+48)|(m.MemSize.Load()-uint64(ah+48+8)) >= 1<<48 {
		panic(oob{})
	}
	bn = *(*int64)(unsafe.Add(a, uint64(ah+48)))
	if bn == L {
		goto v
	}
	if guarded && uint64(L+28) >= 1073741824 || !guarded && uint64(L+28)|(m.MemSize.Load()-uint64(L+28+1)) >= 1<<48 {
		panic(oob{})
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint64(L+28))))
	if bK&128 == 0 {
		aa = i
		goto g
	}
v:
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	bo = *(*int64)(unsafe.Add(a, uint64(i)))
	if bo&31 != 30 {
		aa = i
		goto g
	}
	if !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int64)(unsafe.Add(a, uint64(i+16)))
	aa = bp
g:
	m.G0 = J + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+80)) = aa
	m.StepsLeft = b
	return
ae:
	if guarded && uint64(j+592) >= 1073741824 || !guarded && uint64(j+592)|(m.MemSize.Load()-uint64(j+592+8)) >= 1<<48 {
		panic(oob{})
	}
	aG = *(*int64)(unsafe.Add(a, uint64(j+592)))
	t = aG
	goto A
w:
	s = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(r) >= 1073741824 || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+8)) = s
	if s == 0 {
		aj = ai
		goto h
	}
	if guarded && uint64(s+48) >= 1073741824 || !guarded && uint64(s+48)|(m.MemSize.Load()-uint64(s+48+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(s+48)))
	if N == 0 {
		aj = ai
		goto h
	}
	if guarded && uint64(N+24) >= 1073741824 || !guarded && uint64(N+24)|(m.MemSize.Load()-uint64(N+24+8)) >= 1<<48 {
		panic(oob{})
	}
	aE = *(*int64)(unsafe.Add(a, uint64(N+24)))
	j = aE
	goto x
y:
	bq = *(*int32)(unsafe.Add(a, _consts[4]))
	if bq == 0 {
		goto ae
	}
	goto z
af:
	if guarded && uint64(k+592) >= 1073741824 || !guarded && uint64(k+592)|(m.MemSize.Load()-uint64(k+592+8)) >= 1<<48 {
		panic(oob{})
	}
	aN = *(*int64)(unsafe.Add(a, uint64(k+592)))
	w = aN
	goto F
B:
	v = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(u) >= 1073741824 || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+8)) = v
	if v == 0 {
		al = ak
		goto j
	}
	if guarded && uint64(v+48) >= 1073741824 || !guarded && uint64(v+48)|(m.MemSize.Load()-uint64(v+48+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(v+48)))
	if P == 0 {
		al = ak
		goto j
	}
	if guarded && uint64(P+24) >= 1073741824 || !guarded && uint64(P+24)|(m.MemSize.Load()-uint64(P+24+8)) >= 1<<48 {
		panic(oob{})
	}
	aL = *(*int64)(unsafe.Add(a, uint64(P+24)))
	k = aL
	goto C
D:
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	if bt == 0 {
		goto af
	}
	goto E
ag:
	if guarded && uint64(l+592) >= 1073741824 || !guarded && uint64(l+592)|(m.MemSize.Load()-uint64(l+592+8)) >= 1<<48 {
		panic(oob{})
	}
	aU = *(*int64)(unsafe.Add(a, uint64(l+592)))
	z = aU
	goto K
G:
	y = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(x) >= 1073741824 || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = y
	if y == 0 {
		an = am
		goto l
	}
	if guarded && uint64(y+48) >= 1073741824 || !guarded && uint64(y+48)|(m.MemSize.Load()-uint64(y+48+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(y+48)))
	if R == 0 {
		an = am
		goto l
	}
	if guarded && uint64(R+24) >= 1073741824 || !guarded && uint64(R+24)|(m.MemSize.Load()-uint64(R+24+8)) >= 1<<48 {
		panic(oob{})
	}
	aS = *(*int64)(unsafe.Add(a, uint64(R+24)))
	l = aS
	goto H
I:
	bw = *(*int32)(unsafe.Add(a, _consts[4]))
	if bw == 0 {
		goto ag
	}
	goto J
ah:
	if guarded && uint64(n+592) >= 1073741824 || !guarded && uint64(n+592)|(m.MemSize.Load()-uint64(n+592+8)) >= 1<<48 {
		panic(oob{})
	}
	a1 = *(*int64)(unsafe.Add(a, uint64(n+592)))
	C = a1
	goto P
L:
	B = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(A) >= 1073741824 || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+8)) = B
	if B == 0 {
		ap = ao
		goto n
	}
	if guarded && uint64(B+48) >= 1073741824 || !guarded && uint64(B+48)|(m.MemSize.Load()-uint64(B+48+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(B+48)))
	if T == 0 {
		ap = ao
		goto n
	}
	if guarded && uint64(T+24) >= 1073741824 || !guarded && uint64(T+24)|(m.MemSize.Load()-uint64(T+24+8)) >= 1<<48 {
		panic(oob{})
	}
	aZ = *(*int64)(unsafe.Add(a, uint64(T+24)))
	n = aZ
	goto M
N:
	bz = *(*int32)(unsafe.Add(a, _consts[4]))
	if bz == 0 {
		goto ah
	}
	goto O
ai:
	if guarded && uint64(o+592) >= 1073741824 || !guarded && uint64(o+592)|(m.MemSize.Load()-uint64(o+592+8)) >= 1<<48 {
		panic(oob{})
	}
	a8 = *(*int64)(unsafe.Add(a, uint64(o+592)))
	F = a8
	goto U
Q:
	E = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(D) >= 1073741824 || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+8)) = E
	if E == 0 {
		ar = aq
		goto p
	}
	if guarded && uint64(E+48) >= 1073741824 || !guarded && uint64(E+48)|(m.MemSize.Load()-uint64(E+48+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(E+48)))
	if V == 0 {
		ar = aq
		goto p
	}
	if guarded && uint64(V+24) >= 1073741824 || !guarded && uint64(V+24)|(m.MemSize.Load()-uint64(V+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a6 = *(*int64)(unsafe.Add(a, uint64(V+24)))
	o = a6
	goto R
S:
	bC = *(*int32)(unsafe.Add(a, _consts[4]))
	if bC == 0 {
		goto ai
	}
	goto T
aj:
	if guarded && uint64(p+592) >= 1073741824 || !guarded && uint64(p+592)|(m.MemSize.Load()-uint64(p+592+8)) >= 1<<48 {
		panic(oob{})
	}
	bf = *(*int64)(unsafe.Add(a, uint64(p+592)))
	I = bf
	goto Z
V:
	H = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(G) >= 1073741824 || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+8)) = H
	if H == 0 {
		at = as
		goto r
	}
	if guarded && uint64(H+48) >= 1073741824 || !guarded && uint64(H+48)|(m.MemSize.Load()-uint64(H+48+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(H+48)))
	if X == 0 {
		at = as
		goto r
	}
	if guarded && uint64(X+24) >= 1073741824 || !guarded && uint64(X+24)|(m.MemSize.Load()-uint64(X+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bd = *(*int64)(unsafe.Add(a, uint64(X+24)))
	p = bd
	goto W
X:
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	if bF == 0 {
		goto aj
	}
	goto Y
ak:
	if guarded && uint64(q+592) >= 1073741824 || !guarded && uint64(q+592)|(m.MemSize.Load()-uint64(q+592+8)) >= 1<<48 {
		panic(oob{})
	}
	bm = *(*int64)(unsafe.Add(a, uint64(q+592)))
	L = bm
	goto ad
aa:
	K = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(J) >= 1073741824 || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+8)) = K
	if K == 0 {
		av = au
		goto u
	}
	if guarded && uint64(K+48) >= 1073741824 || !guarded && uint64(K+48)|(m.MemSize.Load()-uint64(K+48+8)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int64)(unsafe.Add(a, uint64(K+48)))
	if Z == 0 {
		av = au
		goto u
	}
	if guarded && uint64(Z+24) >= 1073741824 || !guarded && uint64(Z+24)|(m.MemSize.Load()-uint64(Z+24+8)) >= 1<<48 {
		panic(oob{})
	}
	bk = *(*int64)(unsafe.Add(a, uint64(Z+24)))
	q = bk
	goto ab
ac:
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	if bI == 0 {
		goto ak
	}
	goto t
	goto t
}
func Fn237(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b, c, d int64
	b = 1
	if uint64(l0) <= uint64(b) {
		c = b
	} else {
		c = l0
	}
	m.StepsLeft = a - 1
	d = Fn10236(m, c)
	a = m.StepsLeft
	m.StepsLeft = a
	return d
}
func Fn238(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if l0 != 0 {
		m.StepsLeft = a - 1
		Fn10237(m, l0)
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn239(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, b, c int64
	if l0 == 0 {
		m.StepsLeft = a
		return 0
	}
	m.StepsLeft = a - 1
	d = Fn10228(m, l0)
	a = m.StepsLeft
	b = d + 1
	m.StepsLeft = a - 1
	c = Fn10236(m, b)
	a = m.StepsLeft
	if c == 0 {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy64(m, c, l0, b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn247(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	b := m.M
	var c, d, e, a, g, f int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+128)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0)+120))
	d = *(*int64)(unsafe.Add(b, uint64(l0)+112))
	if c == d {
		f = 0
	} else {
		e = d - c
		if uint64(l2) < uint64(e) {
			a = l2
		} else {
			a = e
		}
		if a != 0 {
			base.MemoryCopy64(m, l1, c, a)
		} else {
		}
		g = *(*int64)(unsafe.Add(b, uint64(l0)+120))
		*(*int64)(unsafe.Add(b, uint64(l0)+120)) = g + a
		f = a
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l3))) = f
	return 1
}
func Fn255(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var a, d, e int64
	var b, f, g, i, j, h int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*int8)(unsafe.Add(c, uint64(a)+uint64(_consts[6]))))
	if b < 0 {
		f = -1
		if b == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	d = l0 + 1
	if l1 == d {
		if guarded && uint64(a<<2) >= 1073741824 || !guarded && uint64(a<<2)|(m.MemSize.Load()-uint64(a<<2+int64(_consts[7]))) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(a<<2)+uint64(_consts[8])))
		return 0 - i
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
	if guarded && uint64(e|base.I64_extend_i32_s(b)<<8) >= 1073741824 || !guarded && uint64(e|base.I64_extend_i32_s(b)<<8)|(m.MemSize.Load()-uint64(e|base.I64_extend_i32_s(b)<<8+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint64(e|base.I64_extend_i32_s(b)<<8)+uint64(_consts[6]))))
	if j == 255 {
		h = 2
	} else {
		h = -1
	}
	return h
}
func Fn261(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var a, d, e int64
	var b, f, g, i, j, h int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*int8)(unsafe.Add(c, uint64(a)+uint64(_consts[10]))))
	if b < 0 {
		f = -1
		if b == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	d = l0 + 1
	if l1 == d {
		if guarded && uint64(a<<2) >= 1073741824 || !guarded && uint64(a<<2)|(m.MemSize.Load()-uint64(a<<2+int64(_consts[11]))) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(a<<2)+uint64(_consts[12])))
		return 0 - i
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
	if guarded && uint64(e|base.I64_extend_i32_s(b)<<8) >= 1073741824 || !guarded && uint64(e|base.I64_extend_i32_s(b)<<8)|(m.MemSize.Load()-uint64(e|base.I64_extend_i32_s(b)<<8+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint64(e|base.I64_extend_i32_s(b)<<8)+uint64(_consts[6]))))
	if j == 255 {
		h = 2
	} else {
		h = -1
	}
	return h
}
func Fn262(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var a, d, e int64
	var b, f, g, i, j, h int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*int8)(unsafe.Add(c, uint64(a)+uint64(_consts[10]))))
	if b < 0 {
		f = -1
		if b == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	d = l0 + 1
	if l1 == d {
		if guarded && uint64(a<<2) >= 1073741824 || !guarded && uint64(a<<2)|(m.MemSize.Load()-uint64(a<<2+int64(_consts[13]))) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(a<<2)+uint64(_consts[14])))
		return 0 - i
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
	if guarded && uint64(e|base.I64_extend_i32_s(b)<<8) >= 1073741824 || !guarded && uint64(e|base.I64_extend_i32_s(b)<<8)|(m.MemSize.Load()-uint64(e|base.I64_extend_i32_s(b)<<8+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint64(e|base.I64_extend_i32_s(b)<<8)+uint64(_consts[6]))))
	if j == 255 {
		h = 2
	} else {
		h = -1
	}
	return h
}
func Fn263(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[15]))) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a)+uint64(_consts[16]))))
	return base.B2i32(c == 0)
}
func Fn270(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint64(l0) < uint64(l1) {
		goto b
	}
a:
	a = 0
c:
	return a
b:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if b == 10 {
		a = 1
		goto c
	}
	goto a
	goto a
}
func Fn272(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn276(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32 {
	a := m.M
	var c int64
	var b int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1))) = 128
	if l0 <= 695 {
		if guarded && uint64(base.I64_extend_i32_s(l0)<<3+27945680) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_s(l0)<<3+27945680)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l0)<<3+27945680+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l0)<<3+27945680)))
		if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn296(m *base.Module, l0 int64) int64 {
	c := m.M
	var b int32
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[17]) {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(c, _consts[18]))
	if b == 2 {
		a = 20
	} else {
		a = 0
	}
	return a
}
func Fn304(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	b := m.M
	var d int32
	var e, a, c, f int64
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+2)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l2)+1)))
	if d&32 != 0 {
		a = l2 + 16
	} else {
		if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+40)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(b, uint64(l2)+32))
		a = e
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1)))
	if guarded && uint64(a+c<<2&-8) >= 1073741824 || !guarded && uint64(a+c<<2&-8)|(m.MemSize.Load()-uint64(a+c<<2&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(a+c<<2&-8)))
	*(*int64)(unsafe.Add(b, uint64(l1))) = f
	return 0
}
func Fn309(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[19]))) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a)+uint64(_consts[20]))))
	return base.B2i32(c == 0)
}
func Fn362(m *base.Module, l0 int64) int64 {
	return 1
}
func Fn429(m *base.Module, l0 int64) int64 {
	return l0
}
func Fn576(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)+8))
	if b == 0 {
		a = 16
	} else {
		a = 5208
	}
	return a
}
func Fn608(m *base.Module, l0 int64) int64 {
	return 33
}
func Fn724(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn727(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	b := m.StepsLeft
	f := m.M
	var a, d, c int64
	var e int32
	if uint64(l1) <= uint64(l0) {
		c = l1
		goto a
	}
	if uint64(l2) <= uint64(l1) {
		c = l1
		goto a
	}
	a = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = a - 1
	if uint64(a) <= uint64(l0) {
		goto c
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint64(a))))
	if 157 < uint32(e) {
		a = d
		goto b
	}
c:
	c = d + 1
a:
	m.StepsLeft = b
	return c
}
func Fn749(m *base.Module, l0 int32, l1 int64, l2 int64) int64 {
	return 4
}
func Fn750(m *base.Module, l0 int64, l1 int64) int64 {
	return 4
}
func Fn751(m *base.Module, l0 int64) int64 {
	return 4
}
func Fn765(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	return base.B2i32(uint32(a) < 127) | base.B2i32(a&254 == 142)
}
func Fn768(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	return base.B2i32(uint32(a) < 127)
}
func Fn777(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[21]))) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a)+uint64(_consts[22]))))
	return base.B2i32(c == 0)
}
func Fn781(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[23]))) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a)+uint64(_consts[24]))))
	return base.B2i32(c == 0)
}
func Fn791(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[25]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25633264
	r = base.I64_extend_i32_u(int32(44))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn792(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[26]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[27]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn795(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[28]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[29]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn799(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[30]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25635184
	r = base.I64_extend_i32_u(int32(33))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[31]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[32]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn805(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[33]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25636368
	r = base.I64_extend_i32_u(int32(44))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[34]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[35]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn811(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[36]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25637632
	r = base.I64_extend_i32_u(int32(34))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn812(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[37]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[38]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn817(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[39]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25638816
	r = base.I64_extend_i32_u(int32(41))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn818(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[40]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[41]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn823(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[42]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25640064
	r = base.I64_extend_i32_u(int32(40))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn824(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[43]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[44]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn829(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[45]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25641296
	r = base.I64_extend_i32_u(int32(34))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[46]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[47]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn835(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[48]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25642480
	r = base.I64_extend_i32_u(int32(40))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[49]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[50]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn841(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var h, c, q, r, i, j, s, t, k, l, n, f int32
	var g, b, o, p, d int64
	h = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((c-65)&255) <= 25 {
		goto b
	}
	if uint32((c-97)&255) <= 25 {
		goto c
	}
	if c == 223 {
		goto d
	}
	i = 0
e:
	if i == 0 {
		goto f
	}
	g = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = g
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
g:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	f = n
a:
	m.StepsLeft = e
	return f
b:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = q + 32
	f = 1
	goto a
c:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = r - 32
	f = 1
	goto a
f:
	if guarded {
		if uint64(_consts[51]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25643712
	o = base.I64_extend_i32_u(int32(46))
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(b)))
	if c == j {
		goto i
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if c != t {
		goto j
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	k = j
k:
	l = k
	n = 1
	d = 8
	goto g
d:
	i = h
	goto e
i:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(b+4)))
	k = s
	goto k
j:
	p = o - 1
	if p == 0 {
		f = h
		goto a
	}
	b = b + 8
	o = p
	goto h
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[52]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[53]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn845(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[54]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[55]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn847(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+int64(_consts[56]))) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[57]))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn849(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var h, c, q, r, i, j, s, t, k, l, n, f int32
	var g, b, o, p, d int64
	h = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((c-65)&255) <= 25 {
		goto b
	}
	if uint32((c-97)&255) <= 25 {
		goto c
	}
	if c == 223 {
		goto d
	}
	i = 0
e:
	if i == 0 {
		goto f
	}
	g = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = g
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
g:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	f = n
a:
	m.StepsLeft = e
	return f
b:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = q + 32
	f = 1
	goto a
c:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = r - 32
	f = 1
	goto a
f:
	if guarded {
		if uint64(_consts[58]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25645648
	o = base.I64_extend_i32_u(int32(34))
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(b)))
	if c == j {
		goto i
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if c != t {
		goto j
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	k = j
k:
	l = k
	n = 1
	d = 8
	goto g
d:
	i = h
	goto e
i:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(b+4)))
	k = s
	goto k
j:
	p = o - 1
	if p == 0 {
		f = h
		goto a
	}
	b = b + 8
	o = p
	goto h
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[59]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[60]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[61]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[62]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn857(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[63]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25647488
	r = base.I64_extend_i32_u(int32(29))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[64]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[65]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn861(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+int64(_consts[66]))) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[67]))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn863(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var h, c, q, r, i, j, s, t, k, l, n, f int32
	var g, b, o, p, d int64
	h = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((c-65)&255) <= 25 {
		goto b
	}
	if uint32((c-97)&255) <= 25 {
		goto c
	}
	if c == 223 {
		goto d
	}
	i = 0
e:
	if i == 0 {
		goto f
	}
	g = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = g
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
g:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	f = n
a:
	m.StepsLeft = e
	return f
b:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = q + 32
	f = 1
	goto a
c:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = r - 32
	f = 1
	goto a
f:
	if guarded {
		if uint64(_consts[68]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25648640
	o = base.I64_extend_i32_u(int32(33))
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(b)))
	if c == j {
		goto i
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if c != t {
		goto j
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	k = j
k:
	l = k
	n = 1
	d = 8
	goto g
d:
	i = h
	goto e
i:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(b+4)))
	k = s
	goto k
j:
	p = o - 1
	if p == 0 {
		f = h
		goto a
	}
	b = b + 8
	o = p
	goto h
}
func Fn864(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[69]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[70]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn866(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+int64(_consts[71]))) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[72]))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn868(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var h, c, q, r, i, j, s, t, k, l, n, f int32
	var g, b, o, p, d int64
	h = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((c-65)&255) <= 25 {
		goto b
	}
	if uint32((c-97)&255) <= 25 {
		goto c
	}
	if c == 223 {
		goto d
	}
	i = 0
e:
	if i == 0 {
		goto f
	}
	g = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = g
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
g:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	f = n
a:
	m.StepsLeft = e
	return f
b:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = q + 32
	f = 1
	goto a
c:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = r - 32
	f = 1
	goto a
f:
	if guarded {
		if uint64(_consts[73]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 25649824
	o = base.I64_extend_i32_u(int32(37))
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(b)))
	if c == j {
		goto i
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if c != t {
		goto j
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	k = j
k:
	l = k
	n = 1
	d = 8
	goto g
d:
	i = h
	goto e
i:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(b+4)))
	k = s
	goto k
j:
	p = o - 1
	if p == 0 {
		f = h
		goto a
	}
	b = b + 8
	o = p
	goto h
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[74]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[75]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn870(m *base.Module, l0 int64) int32 {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint64(l0))) = 0
	return 1
}
func Fn892(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, i, e, h, f, l, c, n, g, o int64
	var p int32
	j = m.G0
	d = j - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[76]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10237(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return 0
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, _consts[1]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		g = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(c+592)))
	m.StepsLeft = a - 1
	Fn4860(m, n, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	o = Fn4772(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4860(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(f+24)))
	c = l
	goto e
}
func Fn893(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, i, e, h, f, l, c, n, g, o int64
	var p int32
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[76]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10237(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return 0
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, _consts[1]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		g = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(c+592)))
	m.StepsLeft = a - 1
	Fn4860(m, n, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	o = Fn4772(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4860(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(f+24)))
	c = l
	goto e
}
func Fn896(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.M
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1))) = l2
	return 0
}
func Fn899(m *base.Module, l0 int64) int64 {
	c := m.M
	var d, a, h, f, e, b, i, g int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0)+16))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
		f = h << 3
	} else {
		f = 0
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+32)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0)+24))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*uint8)(unsafe.Add(c, uint64(e))))
	if 5 <= uint64(b) {
		if guarded && uint64(b<<4+27909880) >= 1073741824 || !guarded && uint64(b<<4+27909880)|(m.MemSize.Load()-uint64(b<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(c, uint64(b<<4+27909880)))
		g = i << 3
	} else {
		g = 0
	}
	return f + int64(24)<<(uint(a)%64) + 40 + (g + int64(24)<<(uint(b)%64) + 40) + 40
}
func Fn924(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var b, c, d, e int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)))
	if b&31 == 20 {
		goto a
	}
b:
	return
a:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+40)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)+32))
	if c&-15 != 0 {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(a, uint64(l1)+8))
		*(*int64)(unsafe.Add(a, uint64(l1)+8)) = e + 1
		goto b
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return
}
func Fn986(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, d, l, j, e, i, f, n, c, o, h, p int64
	var q int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+40)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0)+32))
	k = m.G0
	d = k - 16
	m.G0 = d
	if g == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[76]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10237(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return 4
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[1]))
	if j == 0 {
		goto d
	}
	c = j
e:
	if c == 0 {
		h = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 0 {
		h = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, o, g)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	p = Fn4772(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, p, g)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	i = 0
	if e == i {
		h = i
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if f == 0 {
		h = i
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(f+24)))
	c = n
	goto e
}
func Fn992(m *base.Module, l0 int64) int64 {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+484)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+480)) = 0
	return 4
}
func Fn1090(m *base.Module, l0 int64, l1 int32) {
	b := m.M
	var a int64
	if l0 == 0 {
	} else {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		a = *(*int64)(unsafe.Add(b, uint64(l0)))
		switch int32(uint32(base.I32_wrap_i64(a))>>8)&127 - 19 {
		case 0, 2:
			*(*int64)(unsafe.Add(b, uint64(l0))) = a&32767 | base.I64_extend_i32_s(l1)<<15
		default:
		}
	}
	return
}
func Fn1150(m *base.Module, l0 int64) int64 {
	a := m.M
	var b, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+104)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+96))
	c = *(*int64)(unsafe.Add(a, uint64(l0)+72))
	return b - c
}
func Fn1162(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var e, f, g, h int32
	var d, b, i, c int64
	if l1 == -1 {
	} else {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+410)) >= 1<<48 {
			panic(oob{})
		}
		e = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+408)))
		f = e & 65471
		*(*uint16)(unsafe.Add(a, uint64(l0)+408)) = uint16(f)
		d = *(*int64)(unsafe.Add(a, uint64(l0)+80))
		b = d - 1
		*(*int64)(unsafe.Add(a, uint64(l0)+80)) = b
		i = *(*int64)(unsafe.Add(a, uint64(l0)+72))
		if uint64(b) <= uint64(i) {
		} else {
			if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
				panic(oob{})
			}
			g = int32(*(*uint8)(unsafe.Add(a, uint64(b))))
			if g != 10 {
			} else {
				c = d - 2
				if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
					panic(oob{})
				}
				h = int32(*(*uint8)(unsafe.Add(a, uint64(c))))
				if h != 13 {
				} else {
					*(*int64)(unsafe.Add(a, uint64(l0)+80)) = c
				}
			}
		}
	}
	return
}
func Fn1179(m *base.Module, l0 int32) int32 {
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
func Fn1217(m *base.Module, l0 int64) int32 {
	a := m.M
	var b int32
	b = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint64(l0))) = -1167088121787636991
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+92)) = b
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 3285377520
	return 1
}
func Fn1234(m *base.Module, l0 int64) int32 {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = 1167088121787636990
	*(*int64)(unsafe.Add(a, uint64(l0))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 3285377520
	return 1
}
func Fn1238(m *base.Module, l0 int64) int32 {
	a := m.M
	var b, c, d, e int64
	if l0 == 0 {
		return 0
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[77]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, _consts[78]))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+24)) = b
	c = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = c
	d = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = d
	e = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint64(l0))) = e
	base.MemoryFill64(m, l0+32, int32(0), int64(72))
	return 1
}
func Fn1247(m *base.Module, l0 int64, l1 int64, l2 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, g, k, z int32
	var c, l, n, d, o, A, h, f, p, i, q, r, B, s, t, j int64
	var u, e, v, w, x, C int64
	y = base.B2i32(l2 == 0)
	if l2 == 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+72)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)+64))
	g = int32(uint32(base.I32_wrap_i64(c))>>3) & 127
	if g != 0 {
		goto c
	}
	h = l1
	f = l2
d:
	if 128 <= uint64(f) {
		goto e
	}
	u = h
	e = f
f:
	z = base.B2i32(e == 0)
	if e == 0 {
		goto a
	}
	if z == 0 {
		goto g
	}
h:
	v = *(*int64)(unsafe.Add(a, uint64(l0)+64))
	w = v + e<<3
	*(*int64)(unsafe.Add(a, uint64(l0)+64)) = w
	if uint64(w) < uint64(v) {
		goto b
	}
a:
	m.StepsLeft = b
	return
b:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+80)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(l0)+72))
	*(*int64)(unsafe.Add(a, uint64(l0)+72)) = C + 1
	goto a
i:
	if y == 0 {
		goto j
	}
k:
	x = c + l2<<3
	*(*int64)(unsafe.Add(a, uint64(l0)+64)) = x
	if uint64(c) <= uint64(x) {
		goto a
	}
	goto b
c:
	l = l0 + 80
	n = l + base.I64_extend_i32_u(g)
	k = 128 - g
	d = base.I64_extend_i32_u(k)
	if uint64(l2) < uint64(d) {
		goto i
	}
	if d != 0 {
		goto l
	}
m:
	o = c + base.I64_extend_i32_u(k<<3)
	*(*int64)(unsafe.Add(a, uint64(l0)+64)) = o
	if uint64(o) < uint64(c) {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn1243(m, l0, l)
	a = m.M
	b = m.StepsLeft
	h = l1 + d
	f = l2 - d
	goto d
l:
	base.MemoryCopy64(m, n, l1, d)
	goto m
n:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+80)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(l0)+72))
	*(*int64)(unsafe.Add(a, uint64(l0)+72)) = A + 1
	goto o
e:
	p = l0 + 80
	i = h
	q = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	base.MemoryCopy64(m, p, i, int64(128))
	m.StepsLeft = b - 1
	Fn1243(m, l0, p)
	a = m.M
	b = m.StepsLeft
	r = *(*int64)(unsafe.Add(a, uint64(l0)+64))
	*(*int64)(unsafe.Add(a, uint64(l0)+64)) = r + 1024
	if 18446744073709550592 <= uint64(r) {
		goto q
	}
r:
	s = 128
	t = i + s
	j = q - s
	if 127 < uint64(j) {
		i = t
		q = j
		goto p
	}
	u = t
	e = j
	goto f
q:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+80)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(l0)+72))
	*(*int64)(unsafe.Add(a, uint64(l0)+72)) = B + 1
	goto r
g:
	base.MemoryCopy64(m, l0+80, u, e)
	goto h
j:
	base.MemoryCopy64(m, n, l1, l2)
	goto k
}
func Fn1251(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var a, d, e int64
	var b, f, g, i, j, h int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[82]))) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*int8)(unsafe.Add(c, uint64(a)+uint64(_consts[83]))))
	if b < 0 {
		f = -1
		if b == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	d = l0 + 1
	if l1 == d {
		if guarded && uint64(a<<2) >= 1073741824 || !guarded && uint64(a<<2)|(m.MemSize.Load()-uint64(a<<2+int64(_consts[84]))) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(a<<2)+uint64(_consts[85])))
		return 0 - i
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
	if guarded && uint64(e|base.I64_extend_i32_s(b)<<8) >= 1073741824 || !guarded && uint64(e|base.I64_extend_i32_s(b)<<8)|(m.MemSize.Load()-uint64(e|base.I64_extend_i32_s(b)<<8+int64(_consts[82]))) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint64(e|base.I64_extend_i32_s(b)<<8)+uint64(_consts[83]))))
	if j == 255 {
		h = 2
	} else {
		h = -1
	}
	return h
}
func Fn1253(m *base.Module, l0 int32, l1 int64) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		if guarded && uint64(base.I64_extend_i32_u(l0)<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<2+int64(_consts[84]))) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int32)(unsafe.Add(e, uint64(base.I64_extend_i32_u(l0)<<2)+uint64(_consts[85])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		if guarded && uint64(base.I64_extend_i32_u(l0)&255+25751376) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)&255+25751376)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)&255+25751376+1)) >= 1<<48 {
			panic(oob{})
		}
		g = int32(*(*uint8)(unsafe.Add(e, uint64(base.I64_extend_i32_u(l0)&255+25751376))))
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
func Fn1254(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.M
	var b, d int32
	var a int64
	b = l0
	if b&65280 != 0 {
		d = int32(uint32(b) >> 8)
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(c, uint64(l1))) = uint8(d)
		a = l1 + 1
	} else {
		a = l1
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(c, uint64(a))) = uint8(b)
	return base.I32_wrap_i64(a-l1) + 1
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	h := m.M
	var t, e, j, k, l, n, f, c, q, o, u, i, p, d, v, r int32
	var s int32
	var g, a int64
	_ = u
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[86]))) >= 1<<48 {
				panic(oob{})
			}
			t = int32(*(*uint16)(unsafe.Add(h, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[87]))))
			m.StepsLeft = b
			return int32(uint32(t)>>(uint(l1)%32)) & 1
		}
		m.StepsLeft = b
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	e = l1 - 15
	if uint32(e) <= 5 {
		if guarded && uint64(base.I64_extend_i32_u(e)<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(e)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(e)<<3+int64(_consts[88]))) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(h, uint64(base.I64_extend_i32_u(e)<<3)+uint64(_consts[89])))
		j = 0
		a = g + 4
		if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
			panic(oob{})
		}
		k = *(*int32)(unsafe.Add(h, uint64(g)))
		if k != 0 {
			l = j
			n = k
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = l + n
				c = 1
				q = int32(uint32(f) >> (uint(c) % 32))
				if guarded && uint64(a+base.I64_extend_i32_u(f|c)<<2) >= 1073741824 || !guarded && uint64(a+base.I64_extend_i32_u(f|c)<<2)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(f|c)<<2+4)) >= 1<<48 {
					panic(oob{})
				}
				o = *(*int32)(unsafe.Add(h, uint64(a+base.I64_extend_i32_u(f|c)<<2)))
				u = base.B2i32(uint32(o) < uint32(l0))
				if uint32(o) < uint32(l0) {
					i = q + c
				} else {
					i = l
				}
				if uint32(o) < uint32(l0) {
					p = n
				} else {
					p = q
				}
				if uint32(i) < uint32(p) {
					l = i
					n = p
					continue
				}
				break
				break
			}
			d = i
		} else {
			d = j
		}
		if uint32(d) < uint32(k) {
			if guarded && uint64(a+base.I64_extend_i32_u(d<<1)<<2) >= 1073741824 || !guarded && uint64(a+base.I64_extend_i32_u(d<<1)<<2)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(d<<1)<<2+4)) >= 1<<48 {
				panic(oob{})
			}
			v = *(*int32)(unsafe.Add(h, uint64(a+base.I64_extend_i32_u(d<<1)<<2)))
			r = base.B2i32(uint32(v) <= uint32(l0))
		} else {
			r = j
		}
		s = r
	} else {
		s = -6
	}
	m.StepsLeft = b
	return s
}
func Fn1260(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32 {
	b := m.M
	var a int32
	var c int64
	if uint32(l0) < 15 {
		return -2
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l1))) = 128
	a = l0 - 15
	if 5 < uint32(a) {
		return -6
	}
	if guarded && uint64(base.I64_extend_i32_u(a)<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(a)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(a)<<3+int64(_consts[88]))) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(base.I64_extend_i32_u(a)<<3)+uint64(_consts[89])))
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l2))) = c
	return 0
}
func Fn1262(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[90]))) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a)+uint64(_consts[91]))))
	return base.B2i32(c == 0)
}
func Fn1331(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, j, l int32
	var n, d, o, k, e, h, f, p, c, q, g, r int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+40)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(a, uint64(l0)+36))
	j = 1
	*(*int32)(unsafe.Add(a, uint64(l0)+36)) = i - j
	if i == j {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	n = m.G0
	d = n - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[76]))
	if o != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10237(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	goto d
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[1]))
	if k == 0 {
		goto f
	}
	c = k
g:
	if c == 0 {
		g = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if l != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, q, l0)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	r = Fn4772(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, r, l0)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(f+24)))
	c = p
	goto g
}
func Fn1332(m *base.Module, l0 int64) int64 {
	return 40
}
func Fn1387(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a, e, f, d int64
	var g int32
	a = l0 + 32
	if a != 0 {
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int32)(unsafe.Add(c, uint64(a)))
		if 0 < g {
			if !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
				panic(oob{})
			}
			e = *(*int64)(unsafe.Add(c, uint64(l0+40)))
			m.StepsLeft = b - 1
			Fn10237(m, e)
			c = m.M
			b = m.StepsLeft
			if !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
				panic(oob{})
			}
			f = *(*int64)(unsafe.Add(c, uint64(l0+48)))
			m.StepsLeft = b - 1
			Fn10237(m, f)
			c = m.M
			b = m.StepsLeft
		} else {
		}
		d = 0
		if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a)+16)) = d
		*(*int64)(unsafe.Add(c, uint64(a)+8)) = d
		*(*int64)(unsafe.Add(c, uint64(a))) = d
	} else {
	}
	m.StepsLeft = b
	return
}
func Fn1388(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, c, b int64
	a = l0 + 32
	if a == 0 {
		b = 0
	} else {
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
			panic(oob{})
		}
		c = int64(*(*int32)(unsafe.Add(d, uint64(a))))
		b = c<<4 + 24
	}
	return b - 24
}
func Fn1389(m *base.Module, l0 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var b, t, z, g, x, h, n, A, e, u, B, C, i, r, D, E int64
	var F, o, c, v, G, j, y, k, p, H, f, w, I, J, l, s int64
	var K, L, N, q int64
	var O, P, Q, R, S, T int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	t = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, _consts[1]))
	if x == t {
		goto h
	}
	e = x
i:
	if e != 0 {
		goto j
	}
k:
	u = e
c:
	m.StepsLeft = d - 1
	B = Fn4772(m, u)
	a = m.M
	d = m.StepsLeft
	i = B
l:
	if b == 0 {
		o = b
		goto a
	}
	if b&7 != 0 {
		o = b
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if P == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(r+48) >= 1073741824 || !guarded && uint64(r+48)|(m.MemSize.Load()-uint64(r+48+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(r+48)))
	if D == i {
		goto d
	}
	if guarded && uint64(i+28) >= 1073741824 || !guarded && uint64(i+28)|(m.MemSize.Load()-uint64(i+28+1)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(i+28))))
	if Q&128 == 0 {
		o = b
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(b)))
	if E&31 != 30 {
		o = b
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(b+16)))
	o = F
a:
	m.G0 = g + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = o
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+64)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)+56))
	v = 0
	G = m.G0
	j = G - 16
	m.G0 = j
	y = *(*int64)(unsafe.Add(a, _consts[1]))
	if y == v {
		goto m
	}
	f = y
n:
	if f != 0 {
		goto o
	}
e:
	w = f
f:
	m.StepsLeft = d - 1
	I = Fn4772(m, w)
	a = m.M
	d = m.StepsLeft
	l = I
p:
	if c == 0 {
		q = c
		goto b
	}
	if c&7 != 0 {
		q = c
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if S == 0 {
		goto g
	}
	if guarded && uint64(c&-65536) >= 1073741824 || !guarded && uint64(c&-65536)|(m.MemSize.Load()-uint64(c&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(c&-65536)))
	if guarded && uint64(s+48) >= 1073741824 || !guarded && uint64(s+48)|(m.MemSize.Load()-uint64(s+48+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(s+48)))
	if K == l {
		goto g
	}
	if guarded && uint64(l+28) >= 1073741824 || !guarded && uint64(l+28)|(m.MemSize.Load()-uint64(l+28+1)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l+28))))
	if T&128 == 0 {
		q = c
		goto b
	}
g:
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(c)))
	if L&31 != 30 {
		q = c
		goto b
	}
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(c+16)))
	q = N
b:
	m.G0 = j + 16
	*(*int64)(unsafe.Add(a, uint64(l0)+56)) = q
	m.StepsLeft = d
	return
q:
	if guarded && uint64(e+592) >= 1073741824 || !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(e+592)))
	i = C
	goto l
h:
	h = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = h
	if h == 0 {
		u = t
		goto c
	}
	if guarded && uint64(h+48) >= 1073741824 || !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if n == 0 {
		u = t
		goto c
	}
	if guarded && uint64(n+24) >= 1073741824 || !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(n+24)))
	e = A
	goto i
j:
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	if O == 0 {
		goto q
	}
	goto k
r:
	if guarded && uint64(f+592) >= 1073741824 || !guarded && uint64(f+592)|(m.MemSize.Load()-uint64(f+592+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(f+592)))
	l = J
	goto p
m:
	k = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(j) >= 1073741824 || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = k
	if k == 0 {
		w = v
		goto f
	}
	if guarded && uint64(k+48) >= 1073741824 || !guarded && uint64(k+48)|(m.MemSize.Load()-uint64(k+48+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(k+48)))
	if p == 0 {
		w = v
		goto f
	}
	if guarded && uint64(p+24) >= 1073741824 || !guarded && uint64(p+24)|(m.MemSize.Load()-uint64(p+24+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(p+24)))
	f = H
	goto n
o:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if R == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn1399(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0))) = uint8(a)
	return a
}
func Fn1400(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	b := m.M
	var c, e, d, f, a, g int32
	c = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if e == c {
		d = 1
		*(*uint8)(unsafe.Add(b, uint64(l0))) = uint8(d)
		f = 34
		if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(b, uint64(l3))) = uint8(f)
		a = d
	} else {
		a = c
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
	if guarded && uint64(l3+base.I64_extend_i32_u(a)) >= 1073741824 || !guarded && uint64(l3+base.I64_extend_i32_u(a))|(m.MemSize.Load()-uint64(l3+base.I64_extend_i32_u(a)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l3+base.I64_extend_i32_u(a)))) = uint8(g)
	return base.I64_extend_i32_u(a + 1)
}
func Fn1401(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	b := m.M
	var c, d, e, a, f, g int32
	c = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if d == c {
		e = 34
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(b, uint64(l1))) = uint8(e)
		a = 1
	} else {
		a = c
	}
	f = 34
	if guarded && uint64(l1+base.I64_extend_i32_u(a)) >= 1073741824 || !guarded && uint64(l1+base.I64_extend_i32_u(a))|(m.MemSize.Load()-uint64(l1+base.I64_extend_i32_u(a)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l1+base.I64_extend_i32_u(a)))) = uint8(f)
	g = 0
	*(*uint8)(unsafe.Add(b, uint64(l0))) = uint8(g)
	return base.I64_extend_i32_u(a + 1)
}
func Fn1409(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	b := m.M
	var c, d int32
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if c == 0 {
		return 1
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
	if uint32((d-33)&255) < 94 {
		a = 64
	} else {
		a = 7
	}
	return a
}
func Fn1412(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b, c, d, e int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if b == 0 {
		return 0
	}
	c = 66
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l1)+2)) = uint8(c)
	d = 10267
	*(*uint16)(unsafe.Add(a, uint64(l1))) = uint16(d)
	e = 0
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(e)
	return 3
}
func Fn1413(m *base.Module, l0 int64) int64 {
	c := m.M
	var b int32
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if b != 0 {
		a = 3
	} else {
		a = 0
	}
	return a
}
func Fn1415(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.M
	var b, c, d int32
	b = 146
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(b)
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(c)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(d)
	return 3
}
func Fn1438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.M
	var B, b, h, C, l, D, E, F, G, H, I, n, J, K, L, d int32
	var o, N, p, q, O, P, r, s, i, Q, R, S, T, U, V, W int32
	var c, j, X, t, Y, Z, aa, ab, ac, ad, u, ae, af, ag, e, v int32
	var ah, w, x, ai, aj, y, z, k, ak, al, am, an, ao, ap, aq int32
	var f, g, A int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	switch B - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		A = 0
	}
e:
	return A
d:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	if c == 0 {
		goto f
	}
	if 7 < uint32(c) {
		goto g
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	t = X
h:
	Y = int32(uint32(t)>>6)&3 | c<<2 | 192
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	aa = Z&63 | 128
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(aa)
	g = 2
a:
	A = g
	goto e
c:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if b == 0 {
		goto i
	}
	if 7 < uint32(b) {
		goto j
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	l = C
k:
	D = int32(uint32(l)>>6)&3 | b<<2 | 192
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(D)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	F = E&63 | 128
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(F)
	f = 2
b:
	return f
j:
	if b&248 != 216 {
		goto l
	}
	d = 2
	o = 12
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	p = 6
	q = b<<(uint(d)%32)&o | int32(uint32(N)>>(uint(p)%32)) + 1
	O = int32(uint32(q)>>(uint(d)%32)) | 240
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(O)
	P = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	r = 4
	s = 48
	i = 128
	Q = int32(uint32(P)>>(uint(d)%32))&15 | q<<(uint(r)%32)&s | i
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	U = R<<(uint(r)%32)&s | S<<(uint(d)%32)&o | int32(uint32(T)>>(uint(p)%32)) | i
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	W = V&63 | i
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+3)) = uint8(W)
	f = 4
	goto b
i:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*int8)(unsafe.Add(a, uint64(l1)+1)))
	if h < 0 {
		l = h
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(h)
	f = 1
	goto b
l:
	G = int32(uint32(b)>>4) | 224
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	n = 128
	J = H<<2&60 | int32(uint32(I)>>6) | n
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	L = K&63 | n
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(L)
	f = 3
	goto b
g:
	if c&248 != 216 {
		goto m
	}
	e = 2
	v = 12
	ah = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	w = 6
	x = c<<(uint(e)%32)&v | int32(uint32(ah)>>(uint(w)%32)) + 1
	ai = int32(uint32(x)>>(uint(e)%32)) | 240
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	y = 4
	z = 48
	k = 128
	ak = int32(uint32(aj)>>(uint(e)%32))&15 | x<<(uint(y)%32)&z | k
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(ak)
	al = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	ao = al<<(uint(y)%32)&z | am<<(uint(e)%32)&v | int32(uint32(an)>>(uint(w)%32)) | k
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(ao)
	ap = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	aq = ap&63 | k
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+3)) = uint8(aq)
	g = 4
	goto a
f:
	j = int32(*(*int8)(unsafe.Add(a, uint64(l1))))
	if j < 0 {
		t = j
		goto h
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(j)
	g = 1
	goto a
m:
	ab = int32(uint32(c)>>4) | 224
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(ab)
	ac = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	u = 128
	ae = ac<<2&60 | int32(uint32(ad)>>6) | u
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(ae)
	af = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	ag = af&63 | u
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(ag)
	g = 3
	goto a
}
func Fn1439(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.M
	var z, A, B, e, i, C, D, E, F, G, H, I, J, K, f, L int32
	var n, o, p, N, O, P, q, Q, R, S, T, U, j, r, g, k int32
	var V, W, X, Y, Z, aa, ab, ac, ad, h, ae, s, t, u, af, ag int32
	var ah, v, ai, aj, ak, al, am, l, w int32
	var b, x, c, y, d int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if z == 0 {
		goto c
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	k = base.I32_extend8_s(g)
	if 0 <= k {
		goto d
	}
	if g&224 == 192 {
		goto e
	}
	if g&240 == 224 {
		goto f
	}
	h = 2
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	s = 4
	t = 3
	u = g<<(uint(h)%32)&28 | int32(uint32(ae)>>(uint(s)%32))&t - 1
	af = int32(uint32(u)>>(uint(h)%32)) | 216
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(af)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	v = 6
	ai = int32(uint32(ag)>>(uint(s)%32)) + 248 | (ah<<(uint(h)%32)&60 | u<<(uint(v)%32))
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(ai)
	aj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	ak = int32(uint32(aj)>>(uint(h)%32))&t | 220
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(ak)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	am = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	y = 4
	w = al&127 | am<<(uint(v)%32)
	d = 3
g:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+l3))) = uint8(w)
	return y
c:
	A = 65534
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l3))) = uint16(A)
	B = 1
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(B)
	b = l3 + 2
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	i = base.I32_extend8_s(e)
	if 0 <= i {
		goto h
	}
	if e&224 == 192 {
		goto i
	}
	if e&240 == 224 {
		goto j
	}
	f = 2
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	n = 4
	o = 3
	p = e<<(uint(f)%32)&28 | int32(uint32(L)>>(uint(n)%32))&o - 1
	N = int32(uint32(p)>>(uint(f)%32)) | 216
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(N)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	P = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	q = 6
	Q = int32(uint32(O)>>(uint(n)%32)) + 248 | (P<<(uint(f)%32)&60 | p<<(uint(q)%32))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1)) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	S = int32(uint32(R)>>(uint(f)%32))&o | 220
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+2)) = uint8(S)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	x = 4
	r = T&127 | U<<(uint(q)%32)
	c = 3
k:
	if guarded && uint64(c+b) >= 1073741824 || !guarded && uint64(c+b)|(m.MemSize.Load()-uint64(c+b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+b))) = uint8(r)
	return x + 2
a:
	x = 2
	r = j
	c = 1
	goto k
h:
	C = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(C)
	D = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	j = D
	goto a
i:
	E = int32(uint32(i)>>2) & 7
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(E)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	G = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	j = F&63 | G<<6
	goto a
j:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	I = int32(uint32(H)>>2) ^ 32 | i<<4
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(I)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	K = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	j = J ^ -128 | K<<6
	goto a
b:
	y = 2
	w = l
	d = 1
	goto g
d:
	V = 0
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(V)
	W = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	l = W
	goto b
e:
	X = int32(uint32(k)>>2) & 7
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(X)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	l = Y&63 | Z<<6
	goto b
f:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	ab = int32(uint32(aa)>>2) ^ 32 | k<<4
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(ab)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	l = ac ^ -128 | ad<<6
	goto b
}
func Fn1441(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	a := m.M
	var v, j, b, f, w, k, x, y, z, A, B, C, l, D, E, F int32
	var n, G, H, o, I, g, J, K, L, N, O, P, p, c, h, Q int32
	var q, R, S, T, U, V, W, r, X, Y, Z, s, aa, ab, t, ac int32
	var i, ad, ae, af, ag, ah, ai int32
	var d, e, u int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	switch v - 1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		u = 0
	}
e:
	return u
d:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	if p == 0 {
		goto f
	}
	s = 2
	aa = int32(uint32(p)>>(uint(s)%32)) | 240
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	t = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	i = 128
	ad = ab<<(uint(t)%32)&48 | int32(uint32(ac)>>(uint(t)%32)) | i
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	ag = ae<<(uint(s)%32)&60 | int32(uint32(af)>>6) | i
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	ai = ah&63 | i
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+3)) = uint8(ai)
	e = 4
a:
	u = e
	goto e
c:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	if j == 0 {
		goto g
	}
	n = 2
	G = int32(uint32(j)>>(uint(n)%32)) | 240
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(G)
	H = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	o = 4
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	g = 128
	J = H<<(uint(o)%32)&48 | int32(uint32(I)>>(uint(o)%32)) | g
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(J)
	K = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	N = K<<(uint(n)%32)&60 | int32(uint32(L)>>6) | g
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	P = O&63 | g
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+3)) = uint8(P)
	d = 4
b:
	return d
g:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	if b == 0 {
		goto h
	}
	if 7 < uint32(b) {
		goto i
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	k = w
j:
	x = int32(uint32(k)>>6)&3 | b<<2 | 192
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(x)
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	z = y&63 | 128
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(z)
	d = 2
	goto b
i:
	A = int32(uint32(b)>>4) | 224
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(A)
	B = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	l = 128
	D = B<<2&60 | int32(uint32(C)>>6) | l
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(D)
	E = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	F = E&63 | l
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(F)
	d = 3
	goto b
h:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*int8)(unsafe.Add(a, uint64(l1)+3)))
	if f < 0 {
		k = f
		goto j
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(f)
	d = 1
	goto b
f:
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	if c == 0 {
		goto k
	}
	if 7 < uint32(c) {
		goto l
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	q = Q
m:
	R = int32(uint32(q)>>6)&3 | c<<2 | 192
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	T = S&63 | 128
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(T)
	e = 2
	goto a
l:
	U = int32(uint32(c)>>4) | 224
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	W = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	r = 128
	X = V<<2&60 | int32(uint32(W)>>6) | r
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+1)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	Z = Y&63 | r
	if !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3)+2)) = uint8(Z)
	e = 3
	goto a
k:
	h = int32(*(*int8)(unsafe.Add(a, uint64(l1))))
	if h < 0 {
		q = h
		goto m
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(h)
	e = 1
	goto a
}
func Fn1442(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64 {
	b := m.M
	var j, k, e, d, f, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, g, h, A, B, C, D, E, F, c int32
	var i, a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if j == 0 {
		if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, uint64(l3))) = -131072
		k = 1
		*(*uint8)(unsafe.Add(b, uint64(l0))) = uint8(k)
		i = 8
		a = l3 + 4
	} else {
		i = 4
		a = l3
	}
	e = 0
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a))) = uint8(e)
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
	f = base.I32_extend8_s(d)
	if e <= f {
		l = 0
		if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+3)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(b, uint64(a)+1)) = uint16(l)
		n = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
		c = n
	} else {
		if d&224 == 192 {
			o = 0
			if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint8)(unsafe.Add(b, uint64(a)+1)) = uint8(o)
			p = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
			q = int32(uint32(p)>>2) & 7
			if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+3)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint8)(unsafe.Add(b, uint64(a)+2)) = uint8(q)
			if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
				panic(oob{})
			}
			r = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+1)))
			s = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
			c = r&63 | s<<6
		} else {
			if d&240 == 224 {
				t = 0
				if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
					panic(oob{})
				}
				*(*uint8)(unsafe.Add(b, uint64(a)+1)) = uint8(t)
				if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
					panic(oob{})
				}
				u = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+1)))
				v = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
				w = int32(uint32(u)>>2) ^ 32 | v<<4
				if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+3)) >= 1<<48 {
					panic(oob{})
				}
				*(*uint8)(unsafe.Add(b, uint64(a)+2)) = uint8(w)
				if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
					panic(oob{})
				}
				x = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+2)))
				y = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+1)))
				c = x ^ -128 | y<<6
			} else {
				if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
					panic(oob{})
				}
				z = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+1)))
				g = 4
				h = 2
				A = int32(uint32(z)>>(uint(g)%32))&3 | f<<(uint(h)%32)&28
				if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
					panic(oob{})
				}
				*(*uint8)(unsafe.Add(b, uint64(a)+1)) = uint8(A)
				if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
					panic(oob{})
				}
				B = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+2)))
				C = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+1)))
				D = int32(uint32(B)>>(uint(h)%32))&15 | C<<(uint(g)%32)
				if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+3)) >= 1<<48 {
					panic(oob{})
				}
				*(*uint8)(unsafe.Add(b, uint64(a)+2)) = uint8(D)
				if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
					panic(oob{})
				}
				E = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+3)))
				F = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+2)))
				c = E&63 | F<<6
			}
		}
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(a)+3)) = uint8(c)
	return i
}
func Fn1445(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c, d int32
	a = l0 + 1
	if uint64(l1) <= uint64(a) {
		goto a
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if c != 10 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1446(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	c = b << 8
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+1)))
	if b&252 == 216 {
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
			panic(oob{})
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+3)))
		g = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+2)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1447(m *base.Module, l0 int32, l1 int64) int32 {
	var a int32
	if 65535 < uint32(l0) {
		a = 4
	} else {
		a = 2
	}
	return a
}
func Fn1448(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.M
	var a, f, b, d, e, g int32
	a = l0
	if 65536 <= uint32(a) {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(c, uint64(l1)+3)) = uint8(a)
		f = int32(uint32(a)>>8)&3 | 220
		*(*uint8)(unsafe.Add(c, uint64(l1)+2)) = uint8(f)
		b = int32(uint32(a)>>10) + 55232
		d = 4
	} else {
		b = a
		d = 2
	}
	e = 8
	g = b<<(uint(e)%32) | int32(uint32(b&65280)>>(uint(e)%32))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(c, uint64(l1))) = uint16(g)
	return d
}
func Fn1450(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	g := m.M
	var c, a, d, e, b int64
	var f int32
	if uint64(l1) <= uint64(l0) {
		b = l1
	} else {
		if uint64(l2) <= uint64(l1) {
			b = l1
		} else {
			c = 1
			a = l1 - base.I64_extend_i32_u(base.B2i32((l1-l0)&-9223372036854775807 == c))
			if uint64(l0+c) < uint64(a) {
				d = -2
			} else {
				d = 0
			}
			if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
				panic(oob{})
			}
			f = int32(*(*uint8)(unsafe.Add(g, uint64(a))))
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
func Fn1452(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var a int64
	var b, d int32
	a = l1 - l0
	if a < 2 {
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(c, uint64(l0)+1)))
	if b&248 != 216 {
		goto c
	}
	if b&220 != 216 {
		goto a
	}
	if uint64(a) <= 3 {
		goto d
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint64(l0)+3)))
	if d&252 != 220 {
		goto a
	}
	return 4
b:
	return -2
c:
	return 2
a:
	return -1
d:
	return base.I32_wrap_i64(a) - 5
}
func Fn1453(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c, d int32
	a = l0 + 1
	if uint64(l1) <= uint64(a) {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if c != 10 {
		goto a
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if d == 0 {
		return 1
	}
a:
	return 0
}
func Fn1454(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+1)))
	c = b << 8
	d = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if b&252 == 216 {
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
			panic(oob{})
		}
		f = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+2)))
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
			panic(oob{})
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+3)))
		e = 768
		return f | g<<8&e | (c&e|d)<<10 + 65536
	}
	return c | d
}
func Fn1455(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.M
	var a, e, c, d int32
	a = l0
	if 65536 <= uint32(a) {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(b, uint64(l1)+2)) = uint8(a)
		e = int32(uint32(a)>>8)&3 | 220
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(b, uint64(l1)+3)) = uint8(e)
		c = 4
		d = int32(uint32(a)>>10) + 55232
	} else {
		c = 2
		d = a
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(l1))) = uint16(d)
	return c
}
func Fn1457(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	g := m.M
	var c, a, d, e, b int64
	var f int32
	if uint64(l1) <= uint64(l0) {
		b = l1
	} else {
		c = 1
		a = l1 - base.I64_extend_i32_u(base.B2i32((l1-l0)&-9223372036854775807 == c))
		if uint64(l2) <= uint64(a+c) {
			b = a
		} else {
			if uint64(l0+1) < uint64(a) {
				d = -2
			} else {
				d = 0
			}
			if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
				panic(oob{})
			}
			f = int32(*(*uint8)(unsafe.Add(g, uint64(a)+1)))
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
func Fn1459(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var c, i, j, d, e, k, f, g, a int32
	var h int64
	c = -1
	if uint64(l1) < uint64(l0) {
		a = c
		goto a
	}
	h = l1 - l0
	if h <= 3 {
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(l0)+1)))
	j = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	d = i<<16 | j<<24
	if 1114111 < uint32(d) {
		a = c
		goto a
	}
	e = 4
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(l0)+2)))
	if k&248 == 216 {
		goto c
	}
	f = e
d:
	if d != 0 {
		goto e
	}
	g = f
f:
	a = g
a:
	return a
b:
	return base.I32_wrap_i64(h) - 5
c:
	f = -1
	goto d
e:
	g = e
	goto f
}
func Fn1460(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c, d, e, f int32
	a = l0 + 3
	if uint64(l1) <= uint64(a) {
		goto a
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if c != 10 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l0)+2)))
	if d != 0 {
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint64(l0)+1)))
	if e != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1461(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var a, b int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(c, uint64(l0)))
	b = 16711935
	return base.I32_rotr(a&b, int32(8)) | base.I32_rotr(a, int32(24))&b
}
func Fn1462(m *base.Module, l0 int32, l1 int64) int32 {
	return 4
}
func Fn1463(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	a = 16711935
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l1))) = base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
	return 4
}
func Fn1467(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	f := m.M
	var b, c, d, a int32
	var e int64
	b = -1
	if uint64(l1) < uint64(l0) {
		a = b
		goto a
	}
	e = l1 - l0
	if e <= 3 {
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(f, uint64(l0)))
	if 1114111 < uint32(c) {
		a = b
		goto a
	}
	if c&2095104 == 55296 {
		goto c
	}
	d = 4
d:
	a = d
a:
	return a
b:
	return base.I32_wrap_i64(e) - 5
c:
	d = -1
	goto d
}
func Fn1468(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c, d, e, f int32
	a = l0 + 3
	if uint64(l1) <= uint64(a) {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if c != 10 {
		goto a
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l0)+1)))
	if d != 0 {
		goto a
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint64(l0)+2)))
	if e != 0 {
		goto a
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if f == 0 {
		return 1
	}
a:
	return 0
}
func Fn1469(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)))
	return a
}
func Fn1470(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	a := m.M
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1))) = l0
	return 4
}
func Fn1473(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+int64(_consts[92]))) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[93]))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn1475(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[94]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 27708256
	r = base.I64_extend_i32_u(int32(40))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn1476(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[95]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[96]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn1479(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+int64(_consts[97]))) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[98]))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn1481(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var h, c, q, r, i, j, s, t, k, l, n, f int32
	var g, b, o, p, d int64
	h = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((c-65)&255) <= 25 {
		goto b
	}
	if uint32((c-97)&255) <= 25 {
		goto c
	}
	if c == 223 {
		goto d
	}
	i = 0
e:
	if i == 0 {
		goto f
	}
	g = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = g
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
g:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	f = n
a:
	m.StepsLeft = e
	return f
b:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = q + 32
	f = 1
	goto a
c:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = r - 32
	f = 1
	goto a
f:
	if guarded {
		if uint64(_consts[99]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 27709488
	o = base.I64_extend_i32_u(int32(47))
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(b)))
	if c == j {
		goto i
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if c != t {
		goto j
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	k = j
k:
	l = k
	n = 1
	d = 8
	goto g
d:
	i = h
	goto e
i:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(b+4)))
	k = s
	goto k
j:
	p = o - 1
	if p == 0 {
		f = h
		goto a
	}
	b = b + 8
	o = p
	goto h
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[100]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[101]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn1485(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+int64(_consts[102]))) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[103]))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn1487(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[104]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 27710784
	r = base.I64_extend_i32_u(int32(34))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[105]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[106]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn1491(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+int64(_consts[107]))) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[108]))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn1493(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var h, c, q, r, i, j, s, t, k, l, n, f int32
	var g, b, o, p, d int64
	h = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((c-65)&255) <= 25 {
		goto b
	}
	if uint32((c-97)&255) <= 25 {
		goto c
	}
	if c == 223 {
		goto d
	}
	i = 0
e:
	if i == 0 {
		goto f
	}
	g = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = g
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = g
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
g:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	f = n
a:
	m.StepsLeft = e
	return f
b:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = q + 32
	f = 1
	goto a
c:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	r = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = r - 32
	f = 1
	goto a
f:
	if guarded {
		if uint64(_consts[109]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 27711968
	o = base.I64_extend_i32_u(int32(34))
h:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(a, uint64(b)))
	if c == j {
		goto i
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if c != t {
		goto j
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	k = j
k:
	l = k
	n = 1
	d = 8
	goto g
d:
	i = h
	goto e
i:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int32)(unsafe.Add(a, uint64(b+4)))
	k = s
	goto k
j:
	p = o - 1
	if p == 0 {
		f = h
		goto a
	}
	b = b + 8
	o = p
	goto h
}
func Fn1494(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[110]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[111]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn1499(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[112]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 27713152
	r = base.I64_extend_i32_u(int32(33))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn1500(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[113]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[114]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn1505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var e, t, j, u, v, w, k, x, y, o, p, z, A, q, l, n int32
	var c int32
	var g, h, i, b, r, s, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((e-65)&255) <= 25 {
		goto d
	}
	if uint32((e-97)&255) <= 25 {
		goto e
	}
	if e == 223 {
		goto f
	}
	o = 0
g:
	if o == 0 {
		goto h
	}
	i = 8589934593
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = i
	if !guarded && uint64(l3+68)|(m.MemSize.Load()-uint64(l3+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+68))) = 83
	*(*int64)(unsafe.Add(a, uint64(l3+60))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+48))) = 356482285683
	*(*int64)(unsafe.Add(a, uint64(l3+40))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+28))) = 356482285651
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = i
	*(*int64)(unsafe.Add(a, uint64(l3+8))) = 493921239155
	l = 115
	n = 4
	d = 72
b:
	if guarded && uint64(d+l3) >= 1073741824 || !guarded && uint64(d+l3)|(m.MemSize.Load()-uint64(d+l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+l3))) = l
	c = n
a:
	m.StepsLeft = f
	return c
c:
	l = 223
	n = 2
	d = 28
	goto b
d:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = t + 32
	j = 1
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if u != 83 {
		c = j
		goto a
	}
	g = l1 + 1
	if uint64(l2) <= uint64(g) {
		c = j
		goto a
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if v|32 != 115 {
		c = j
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
e:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	w = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = w - 32
	k = 1
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if x != 115 {
		c = k
		goto a
	}
	h = l1 + 1
	if uint64(l2) <= uint64(h) {
		c = k
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if y|32 != 115 {
		c = k
		goto a
	}
	if !guarded && uint64(l3+20)|(m.MemSize.Load()-uint64(l3+20+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3+20))) = 4294967298
	goto c
h:
	if guarded {
		if uint64(_consts[115]) >= 1073741824 {
			panic(oob{})
		}
	}
	b = 27714336
	r = base.I64_extend_i32_u(int32(33))
i:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(b)))
	if e == p {
		goto j
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e != A {
		goto k
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	q = p
l:
	l = q
	n = 1
	d = 8
	goto b
f:
	o = 1
	goto g
j:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(b+4)))
	q = z
	goto l
k:
	s = r - 1
	if s == 0 {
		c = 0
		goto a
	}
	b = b + 8
	r = s
	goto i
}
func Fn1506(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 255 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[116]))) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[117]))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn1511(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var a, d, e int64
	var b, f, g, i, j, h int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[118]))) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*int8)(unsafe.Add(c, uint64(a)+uint64(_consts[119]))))
	if b < 0 {
		f = -1
		if b == f {
			g = 1
		} else {
			g = f
		}
		return g
	}
	d = l0 + 1
	if l1 == d {
		if guarded && uint64(a<<2) >= 1073741824 || !guarded && uint64(a<<2)|(m.MemSize.Load()-uint64(a<<2+int64(_consts[120]))) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int32)(unsafe.Add(c, uint64(a<<2)+uint64(_consts[121])))
		return 0 - i
	}
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
	if guarded && uint64(e|base.I64_extend_i32_s(b)<<8) >= 1073741824 || !guarded && uint64(e|base.I64_extend_i32_s(b)<<8)|(m.MemSize.Load()-uint64(e|base.I64_extend_i32_s(b)<<8+int64(_consts[118]))) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint64(e|base.I64_extend_i32_s(b)<<8)+uint64(_consts[119]))))
	if j == 255 {
		h = 2
	} else {
		h = -1
	}
	return h
}
func Fn1513(m *base.Module, l0 int32, l1 int64) int32 {
	e := m.M
	var a, f, b, g, c, d int32
	if uint32(l0) <= 255 {
		a = 1
		if guarded && uint64(base.I64_extend_i32_u(l0)<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<2+int64(_consts[120]))) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int32)(unsafe.Add(e, uint64(base.I64_extend_i32_u(l0)<<2)+uint64(_consts[121])))
		if f == a {
			b = a
		} else {
			b = -400
		}
		return b
	}
	if uint32(l0) <= 65535 {
		if guarded && uint64(base.I64_extend_i32_u(l0)&255+27724400) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)&255+27724400)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)&255+27724400+1)) >= 1<<48 {
			panic(oob{})
		}
		g = int32(*(*uint8)(unsafe.Add(e, uint64(base.I64_extend_i32_u(l0)&255+27724400))))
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
func Fn1518(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	b := m.StepsLeft
	h := m.M
	var t, e, j, k, l, n, f, c, q, o, u, i, p, d, v, r int32
	var s int32
	var g, a int64
	_ = u
	if uint32(l1) <= 14 {
		if uint32(l0) <= 127 {
			if guarded && uint64(base.I64_extend_i32_u(l0)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+int64(_consts[86]))) >= 1<<48 {
				panic(oob{})
			}
			t = int32(*(*uint16)(unsafe.Add(h, uint64(base.I64_extend_i32_u(l0)<<1)+uint64(_consts[87]))))
			m.StepsLeft = b
			return int32(uint32(t)>>(uint(l1)%32)) & 1
		}
		m.StepsLeft = b
		return base.B2i32(l1 == 12) | base.B2i32(l1&13 == 5)
	}
	e = l1 - 15
	if uint32(e) <= 5 {
		if guarded && uint64(base.I64_extend_i32_u(e)<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(e)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(e)<<3+int64(_consts[122]))) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(h, uint64(base.I64_extend_i32_u(e)<<3)+uint64(_consts[123])))
		j = 0
		a = g + 4
		if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
			panic(oob{})
		}
		k = *(*int32)(unsafe.Add(h, uint64(g)))
		if k != 0 {
			l = j
			n = k
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				f = l + n
				c = 1
				q = int32(uint32(f) >> (uint(c) % 32))
				if guarded && uint64(a+base.I64_extend_i32_u(f|c)<<2) >= 1073741824 || !guarded && uint64(a+base.I64_extend_i32_u(f|c)<<2)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(f|c)<<2+4)) >= 1<<48 {
					panic(oob{})
				}
				o = *(*int32)(unsafe.Add(h, uint64(a+base.I64_extend_i32_u(f|c)<<2)))
				u = base.B2i32(uint32(o) < uint32(l0))
				if uint32(o) < uint32(l0) {
					i = q + c
				} else {
					i = l
				}
				if uint32(o) < uint32(l0) {
					p = n
				} else {
					p = q
				}
				if uint32(i) < uint32(p) {
					l = i
					n = p
					continue
				}
				break
				break
			}
			d = i
		} else {
			d = j
		}
		if uint32(d) < uint32(k) {
			if guarded && uint64(a+base.I64_extend_i32_u(d<<1)<<2) >= 1073741824 || !guarded && uint64(a+base.I64_extend_i32_u(d<<1)<<2)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(d<<1)<<2+4)) >= 1<<48 {
				panic(oob{})
			}
			v = *(*int32)(unsafe.Add(h, uint64(a+base.I64_extend_i32_u(d<<1)<<2)))
			r = base.B2i32(uint32(v) <= uint32(l0))
		} else {
			r = j
		}
		s = r
	} else {
		s = -6
	}
	m.StepsLeft = b
	return s
}
func Fn1519(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32 {
	b := m.M
	var a int32
	var c int64
	if uint32(l0) < 15 {
		return -2
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l1))) = 128
	a = l0 - 15
	if 5 < uint32(a) {
		return -6
	}
	if guarded && uint64(base.I64_extend_i32_u(a)<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(a)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(a)<<3+int64(_consts[122]))) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(base.I64_extend_i32_u(a)<<3)+uint64(_consts[123])))
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l2))) = c
	return 0
}
func Fn1521(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+int64(_consts[124]))) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a)+uint64(_consts[125]))))
	return base.B2i32(c == 0)
}
func Fn1524(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	d := m.StepsLeft
	c := m.M
	var g, V, h, i, W, bE, w, x, X, Y, Z, p, aa, ab, ac, a int64
	var ad, ae, bF, af, bG, ag, bH, ah, bI, ai, bJ, aj, bK, ak, bL, al int64
	var bM, am, bN, an, bO, ao, bP, ap, bQ, aq, bR, ar, bS, as, bT, at int64
	var bU, y, au, av, q, r, aw, z, j, A, ax, ay, az, b, aA, aB int64
	var aC, bV, aD, bW, aE, bX, aF, bY, aG, bZ, aH, b0, aI, b1, aJ, b2 int64
	var aK, b3, aL, b4, aM, b5, aN, b6, aO, b7, aP, b8, aQ, b9, aR, s int64
	var ca, t, B, aS, aT, u, v, k, C, D, aU, aV, aW, l, aX, aY int64
	var aZ, E, a0, a1, cb, F, a2, a3, a4, G, H, I, a5, e, a6, a7 int64
	var cc, a8, cd, a9, ce, ba, cf, J, bb, bc, bd, n, K, be, cg, bf int64
	var bg, o, bh, bi, bj, L, bk, bl, ch, N, bm, bn, bo, O, P, Q int64
	var bp, f, bq, br, ci, bs, cj, bt, ck, bu, cl, R, bv, bw, bx, S int64
	var T, by, cm, cn, bz, bA, bB, U int64
	var bC, bD int32
	g = base.I64_extend_i32_u(l2)
	V = 65535
	h = l0 & V
	i = int64(uint64(l0)>>16) & V
	W = 1
	if g == W {
		goto f
	}
	if l1 != 0 {
		goto g
	}
	bB = W
h:
	U = bB
b:
	m.StepsLeft = d
	return U
f:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	bE = int64(*(*uint8)(unsafe.Add(c, uint64(l1))))
	w = h + bE
	if 65520 < uint64(w) {
		goto i
	}
	x = w
j:
	X = x + i
	Y = X << 16
	if 65520 < uint64(X) {
		goto k
	}
	Z = Y
l:
	U = Z | x
	goto b
i:
	x = w - 65521
	goto j
k:
	Z = Y - 4293984256
	goto l
g:
	if 16 <= uint64(g) {
		goto m
	}
	if g == 0 {
		n = h
		K = i
		goto c
	}
	aV = g & 3
	if aV == 0 {
		goto n
	}
	if guarded {
		if uint64(l1) >= 1073741824 {
			panic(oob{})
		}
	}
	aW = g
	l = l1
	aX = h
	aY = i
	aZ = aV
o:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	E = 1
	a0 = l + E
	a1 = aW - E
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	cb = int64(*(*uint8)(unsafe.Add(c, uint64(l))))
	F = aX + cb
	a2 = F + aY
	a3 = aZ - E
	if a3 != 0 {
		aW = a1
		l = a0
		aX = F
		aY = a2
		aZ = a3
		goto o
	}
	a4 = a1
	G = a0
	H = F
	I = a2
p:
	if uint64(g) < 4 {
		n = H
		K = I
		goto c
	}
	if guarded {
		if uint64(G) >= 1073741824 {
			panic(oob{})
		}
	}
	a5 = a4
	e = G
	a6 = H
	a7 = I
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	cc = int64(*(*uint8)(unsafe.Add(c, uint64(e))))
	a8 = a6 + cc
	if !guarded && uint64(e+1)|(m.MemSize.Load()-uint64(e+1+1)) >= 1<<48 {
		panic(oob{})
	}
	cd = int64(*(*uint8)(unsafe.Add(c, uint64(e+1))))
	a9 = a8 + cd
	if !guarded && uint64(e+2)|(m.MemSize.Load()-uint64(e+2+1)) >= 1<<48 {
		panic(oob{})
	}
	ce = int64(*(*uint8)(unsafe.Add(c, uint64(e+2))))
	ba = a9 + ce
	if !guarded && uint64(e+3)|(m.MemSize.Load()-uint64(e+3+1)) >= 1<<48 {
		panic(oob{})
	}
	cf = int64(*(*uint8)(unsafe.Add(c, uint64(e+3))))
	J = ba + cf
	bb = J + (ba + (a9 + (a8 + a7)))
	bc = 4
	bd = a5 - bc
	if bd != 0 {
		a5 = bd
		e = e + bc
		a6 = J
		a7 = bb
		goto q
	}
	n = J
	K = bb
c:
	be = 65521
	cg = base.I64_rem_u_s(K, be)
	if 65520 < uint64(n) {
		goto r
	}
	bf = n
s:
	U = cg<<16 | bf
	goto b
d:
	bB = bA<<16 | bz
	goto h
a:
	by = 65521
	cm = base.I64_rem_u_s(T, by)
	cn = base.I64_rem_u_s(S, by)
	bz = cn
	bA = cm
	goto d
e:
	if uint64(k) < 4 {
		S = P
		T = Q
		goto a
	}
	if guarded {
		if uint64(O) >= 1073741824 {
			panic(oob{})
		}
	}
	bp = bo
	f = O
	bq = P
	br = Q
t:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	ci = int64(*(*uint8)(unsafe.Add(c, uint64(f))))
	bs = bq + ci
	if !guarded && uint64(f+1)|(m.MemSize.Load()-uint64(f+1+1)) >= 1<<48 {
		panic(oob{})
	}
	cj = int64(*(*uint8)(unsafe.Add(c, uint64(f+1))))
	bt = bs + cj
	if !guarded && uint64(f+2)|(m.MemSize.Load()-uint64(f+2+1)) >= 1<<48 {
		panic(oob{})
	}
	ck = int64(*(*uint8)(unsafe.Add(c, uint64(f+2))))
	bu = bt + ck
	if !guarded && uint64(f+3)|(m.MemSize.Load()-uint64(f+3+1)) >= 1<<48 {
		panic(oob{})
	}
	cl = int64(*(*uint8)(unsafe.Add(c, uint64(f+3))))
	R = bu + cl
	bv = R + (bu + (bt + (bs + br)))
	bw = 4
	bx = bp - bw
	if bx != 0 {
		bp = bx
		f = f + bw
		bq = R
		br = bv
		goto t
	}
	S = R
	T = bv
	goto a
u:
	if guarded {
		if uint64(v) >= 1073741824 {
			panic(oob{})
		}
	}
	bg = k
	o = v
	bh = C
	bi = D
	bj = aU
v:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	L = 1
	bk = o + L
	bl = bg - L
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+1)) >= 1<<48 {
		panic(oob{})
	}
	ch = int64(*(*uint8)(unsafe.Add(c, uint64(o))))
	N = bh + ch
	bm = N + bi
	bn = bj - L
	if bn != 0 {
		bg = bl
		o = bk
		bh = N
		bi = bm
		bj = bn
		goto v
	}
	bo = bl
	O = bk
	P = N
	Q = bm
	goto e
m:
	if 5552 <= uint64(g) {
		goto w
	}
	A = l1
	ax = g
	ay = h
	az = i
x:
	if guarded {
		if uint64(A) >= 1073741824 {
			panic(oob{})
		}
	}
	b = A
	aA = ax
	aB = ay
	aC = az
y:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	bV = int64(*(*uint8)(unsafe.Add(c, uint64(b))))
	aD = aB + bV
	if !guarded && uint64(b+1)|(m.MemSize.Load()-uint64(b+1+1)) >= 1<<48 {
		panic(oob{})
	}
	bW = int64(*(*uint8)(unsafe.Add(c, uint64(b+1))))
	aE = aD + bW
	if !guarded && uint64(b+2)|(m.MemSize.Load()-uint64(b+2+1)) >= 1<<48 {
		panic(oob{})
	}
	bX = int64(*(*uint8)(unsafe.Add(c, uint64(b+2))))
	aF = aE + bX
	if !guarded && uint64(b+3)|(m.MemSize.Load()-uint64(b+3+1)) >= 1<<48 {
		panic(oob{})
	}
	bY = int64(*(*uint8)(unsafe.Add(c, uint64(b+3))))
	aG = aF + bY
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+1)) >= 1<<48 {
		panic(oob{})
	}
	bZ = int64(*(*uint8)(unsafe.Add(c, uint64(b+4))))
	aH = aG + bZ
	if !guarded && uint64(b+5)|(m.MemSize.Load()-uint64(b+5+1)) >= 1<<48 {
		panic(oob{})
	}
	b0 = int64(*(*uint8)(unsafe.Add(c, uint64(b+5))))
	aI = aH + b0
	if !guarded && uint64(b+6)|(m.MemSize.Load()-uint64(b+6+1)) >= 1<<48 {
		panic(oob{})
	}
	b1 = int64(*(*uint8)(unsafe.Add(c, uint64(b+6))))
	aJ = aI + b1
	if !guarded && uint64(b+7)|(m.MemSize.Load()-uint64(b+7+1)) >= 1<<48 {
		panic(oob{})
	}
	b2 = int64(*(*uint8)(unsafe.Add(c, uint64(b+7))))
	aK = aJ + b2
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+1)) >= 1<<48 {
		panic(oob{})
	}
	b3 = int64(*(*uint8)(unsafe.Add(c, uint64(b+8))))
	aL = aK + b3
	if !guarded && uint64(b+9)|(m.MemSize.Load()-uint64(b+9+1)) >= 1<<48 {
		panic(oob{})
	}
	b4 = int64(*(*uint8)(unsafe.Add(c, uint64(b+9))))
	aM = aL + b4
	if !guarded && uint64(b+10)|(m.MemSize.Load()-uint64(b+10+1)) >= 1<<48 {
		panic(oob{})
	}
	b5 = int64(*(*uint8)(unsafe.Add(c, uint64(b+10))))
	aN = aM + b5
	if !guarded && uint64(b+11)|(m.MemSize.Load()-uint64(b+11+1)) >= 1<<48 {
		panic(oob{})
	}
	b6 = int64(*(*uint8)(unsafe.Add(c, uint64(b+11))))
	aO = aN + b6
	if !guarded && uint64(b+12)|(m.MemSize.Load()-uint64(b+12+1)) >= 1<<48 {
		panic(oob{})
	}
	b7 = int64(*(*uint8)(unsafe.Add(c, uint64(b+12))))
	aP = aO + b7
	if !guarded && uint64(b+13)|(m.MemSize.Load()-uint64(b+13+1)) >= 1<<48 {
		panic(oob{})
	}
	b8 = int64(*(*uint8)(unsafe.Add(c, uint64(b+13))))
	aQ = aP + b8
	if !guarded && uint64(b+14)|(m.MemSize.Load()-uint64(b+14+1)) >= 1<<48 {
		panic(oob{})
	}
	b9 = int64(*(*uint8)(unsafe.Add(c, uint64(b+14))))
	aR = aQ + b9
	s = 15
	if !guarded && uint64(b+s)|(m.MemSize.Load()-uint64(b+s+1)) >= 1<<48 {
		panic(oob{})
	}
	ca = int64(*(*uint8)(unsafe.Add(c, uint64(b+s))))
	t = aR + ca
	B = aD + aC + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + aO + aP + aQ + aR + t
	aS = 16
	aT = b + aS
	u = aA - aS
	if uint64(s) < uint64(u) {
		b = aT
		aA = u
		aB = t
		aC = B
		goto y
	}
	if u == 0 {
		S = t
		T = B
		goto a
	}
	v = aT
	k = u
	C = t
	D = B
z:
	aU = k & 3
	if aU != 0 {
		goto u
	}
	bo = k
	O = v
	P = C
	Q = D
	goto e
w:
	p = l1
	aa = g
	ab = h
	ac = i
A:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if guarded {
		if uint64(p) >= 1073741824 {
			panic(oob{})
		}
	}
	a = p
	ad = ab
	ae = ac
	bC = -347
B:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	bF = int64(*(*uint8)(unsafe.Add(c, uint64(a))))
	af = ad + bF
	if !guarded && uint64(a+1)|(m.MemSize.Load()-uint64(a+1+1)) >= 1<<48 {
		panic(oob{})
	}
	bG = int64(*(*uint8)(unsafe.Add(c, uint64(a+1))))
	ag = af + bG
	if !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+1)) >= 1<<48 {
		panic(oob{})
	}
	bH = int64(*(*uint8)(unsafe.Add(c, uint64(a+2))))
	ah = ag + bH
	if !guarded && uint64(a+3)|(m.MemSize.Load()-uint64(a+3+1)) >= 1<<48 {
		panic(oob{})
	}
	bI = int64(*(*uint8)(unsafe.Add(c, uint64(a+3))))
	ai = ah + bI
	if !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+1)) >= 1<<48 {
		panic(oob{})
	}
	bJ = int64(*(*uint8)(unsafe.Add(c, uint64(a+4))))
	aj = ai + bJ
	if !guarded && uint64(a+5)|(m.MemSize.Load()-uint64(a+5+1)) >= 1<<48 {
		panic(oob{})
	}
	bK = int64(*(*uint8)(unsafe.Add(c, uint64(a+5))))
	ak = aj + bK
	if !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+1)) >= 1<<48 {
		panic(oob{})
	}
	bL = int64(*(*uint8)(unsafe.Add(c, uint64(a+6))))
	al = ak + bL
	if !guarded && uint64(a+7)|(m.MemSize.Load()-uint64(a+7+1)) >= 1<<48 {
		panic(oob{})
	}
	bM = int64(*(*uint8)(unsafe.Add(c, uint64(a+7))))
	am = al + bM
	if !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+1)) >= 1<<48 {
		panic(oob{})
	}
	bN = int64(*(*uint8)(unsafe.Add(c, uint64(a+8))))
	an = am + bN
	if !guarded && uint64(a+9)|(m.MemSize.Load()-uint64(a+9+1)) >= 1<<48 {
		panic(oob{})
	}
	bO = int64(*(*uint8)(unsafe.Add(c, uint64(a+9))))
	ao = an + bO
	if !guarded && uint64(a+10)|(m.MemSize.Load()-uint64(a+10+1)) >= 1<<48 {
		panic(oob{})
	}
	bP = int64(*(*uint8)(unsafe.Add(c, uint64(a+10))))
	ap = ao + bP
	if !guarded && uint64(a+11)|(m.MemSize.Load()-uint64(a+11+1)) >= 1<<48 {
		panic(oob{})
	}
	bQ = int64(*(*uint8)(unsafe.Add(c, uint64(a+11))))
	aq = ap + bQ
	if !guarded && uint64(a+12)|(m.MemSize.Load()-uint64(a+12+1)) >= 1<<48 {
		panic(oob{})
	}
	bR = int64(*(*uint8)(unsafe.Add(c, uint64(a+12))))
	ar = aq + bR
	if !guarded && uint64(a+13)|(m.MemSize.Load()-uint64(a+13+1)) >= 1<<48 {
		panic(oob{})
	}
	bS = int64(*(*uint8)(unsafe.Add(c, uint64(a+13))))
	as = ar + bS
	if !guarded && uint64(a+14)|(m.MemSize.Load()-uint64(a+14+1)) >= 1<<48 {
		panic(oob{})
	}
	bT = int64(*(*uint8)(unsafe.Add(c, uint64(a+14))))
	at = as + bT
	if !guarded && uint64(a+15)|(m.MemSize.Load()-uint64(a+15+1)) >= 1<<48 {
		panic(oob{})
	}
	bU = int64(*(*uint8)(unsafe.Add(c, uint64(a+15))))
	y = at + bU
	au = af + ae + ag + ah + ai + aj + ak + al + am + an + ao + ap + aq + ar + as + at + y
	bD = bC + 1
	if bD != 0 {
		a = a + 16
		ad = y
		ae = au
		bC = bD
		goto B
	}
	av = 65521
	q = base.I64_rem_u_s(au, av)
	r = base.I64_rem_u_s(y, av)
	aw = 5552
	z = p + aw
	j = aa - aw
	if 5551 < uint64(j) {
		p = z
		aa = j
		ab = r
		ac = q
		goto A
	}
	if j == 0 {
		bz = r
		bA = q
		goto d
	}
	if uint64(j) < 16 {
		v = z
		k = j
		C = r
		D = q
		goto z
	}
	A = z
	ax = j
	ay = r
	az = q
	goto x
n:
	a4 = g
	G = l1
	H = h
	I = i
	goto p
r:
	bf = n - be
	goto s
}
func Fn1526(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	w := m.StepsLeft
	a := m.M
	var B, C, bq, E, aT, aU, aV, F, br, G, aW, aX, bs, H, aY, aZ int64
	var a0, bt, a1, R, x, I, aQ, a2, t, a3, b, a4, a5, u, c, aR int64
	var au, av, J, h, a6, g, f, bu, v, S, bv, T, bw, U, bx, V int64
	var by, W, bz, X, bA, Y, aw, bB, a7, a8, aS, D, i, y, bC, K int64
	var Z, bD, L, bE, N, bF, O, bG, P, bH, Q, bI, z, a9 int64
	var A, ax, ay, az, aA, ba, bb, bc, bd, be, bf, bJ, o, j, bK, k int32
	var e, bL, l, bM, bN, bg, bO, p, bP, bQ, bR, bS, bh, bT, q, bU int32
	var bV, bW, bX, bi, bY, r, bZ, b0, b1, b2, bj, b3, s, b4, b5, b6 int32
	var b7, bk, bl, bm, bn, bo, bp, b8, b9, ca, cb, cc, aa, n, d, cd int32
	var ab, ce, ac, cf, ad, cg, ae, ch, af, ci, ag, cj, ah, ck, ai, cl int32
	var aj, cm, ak, cn, al, co, am, cp, an, cq, ao, cr, ap, cs, aq, ct int32
	var ar, cu, as, cv, at, cw, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP int32
	B = base.I64_extend_i32_u(l2)
	A = 0
	if l1 == 0 {
		goto f
	}
	C = (l0 ^ -1) & 4294967295
	if 23 <= uint64(B) {
		goto g
	}
	aR = C
	au = l1
	av = B
h:
	if 8 <= uint64(av) {
		goto i
	}
	D = aR
	i = au
	y = av
j:
	if y == 0 {
		z = D
		goto a
	}
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if guarded && uint64(base.I64_extend_i32_u(aJ^base.I32_wrap_i64(D))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aJ^base.I32_wrap_i64(D))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aJ^base.I32_wrap_i64(D))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bC = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aJ^base.I32_wrap_i64(D))&255<<2)+uint64(_consts[127]))))
	K = bC ^ int64(uint64(D)>>8)
	if y == 1 {
		z = K
		goto a
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+2)) >= 1<<48 {
		panic(oob{})
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint64(i)+1)))
	Z = 2
	if guarded && uint64(base.I64_extend_i32_u(aK^base.I32_wrap_i64(K))&255<<(uint(Z)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aK^base.I32_wrap_i64(K))&255<<(uint(Z)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aK^base.I32_wrap_i64(K))&255<<(uint(Z)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bD = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aK^base.I32_wrap_i64(K))&255<<(uint(Z)%64))+uint64(_consts[127]))))
	L = bD ^ int64(uint64(K)>>8)
	if y == Z {
		z = L
		goto a
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+3)) >= 1<<48 {
		panic(oob{})
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint64(i)+2)))
	if guarded && uint64(base.I64_extend_i32_u(aL^base.I32_wrap_i64(L))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aL^base.I32_wrap_i64(L))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aL^base.I32_wrap_i64(L))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bE = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aL^base.I32_wrap_i64(L))&255<<2)+uint64(_consts[127]))))
	N = bE ^ int64(uint64(L)>>8)
	if y == 3 {
		z = N
		goto a
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint64(i)+3)))
	if guarded && uint64(base.I64_extend_i32_u(aM^base.I32_wrap_i64(N))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aM^base.I32_wrap_i64(N))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aM^base.I32_wrap_i64(N))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bF = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aM^base.I32_wrap_i64(N))&255<<2)+uint64(_consts[127]))))
	O = bF ^ int64(uint64(N)>>8)
	if y == 4 {
		z = O
		goto a
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+5)) >= 1<<48 {
		panic(oob{})
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint64(i)+4)))
	if guarded && uint64(base.I64_extend_i32_u(aN^base.I32_wrap_i64(O))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aN^base.I32_wrap_i64(O))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aN^base.I32_wrap_i64(O))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bG = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aN^base.I32_wrap_i64(O))&255<<2)+uint64(_consts[127]))))
	P = bG ^ int64(uint64(O)>>8)
	if y == 5 {
		z = P
		goto a
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+6)) >= 1<<48 {
		panic(oob{})
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint64(i)+5)))
	if guarded && uint64(base.I64_extend_i32_u(aO^base.I32_wrap_i64(P))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aO^base.I32_wrap_i64(P))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aO^base.I32_wrap_i64(P))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bH = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aO^base.I32_wrap_i64(P))&255<<2)+uint64(_consts[127]))))
	Q = bH ^ int64(uint64(P)>>8)
	if y == 6 {
		z = Q
		goto a
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+7)) >= 1<<48 {
		panic(oob{})
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint64(i)+6)))
	if guarded && uint64(base.I64_extend_i32_u(aP^base.I32_wrap_i64(Q))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aP^base.I32_wrap_i64(Q))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aP^base.I32_wrap_i64(Q))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bI = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aP^base.I32_wrap_i64(Q))&255<<2)+uint64(_consts[127]))))
	z = bI ^ int64(uint64(Q)>>8)
a:
	a9 = z ^ 4294967295
k:
	m.StepsLeft = w
	return a9
f:
	a9 = 0
	goto k
g:
	if l1&3 == 0 {
		R = C
		x = l1
		I = B
		goto b
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if guarded && uint64(base.I64_extend_i32_u(ax^base.I32_wrap_i64(C))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ax^base.I32_wrap_i64(C))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ax^base.I32_wrap_i64(C))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bq = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ax^base.I32_wrap_i64(C))&255<<2)+uint64(_consts[127]))))
	E = bq ^ int64(uint64(C)>>8)
	aT = 1
	aU = l1 + aT
	aV = B - aT
	if aV == 0 {
		goto c
	}
	if aU&3 == 0 {
		goto c
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+1)))
	F = 2
	if guarded && uint64(base.I64_extend_i32_u(ay^base.I32_wrap_i64(E))&255<<(uint(F)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ay^base.I32_wrap_i64(E))&255<<(uint(F)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ay^base.I32_wrap_i64(E))&255<<(uint(F)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	br = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ay^base.I32_wrap_i64(E))&255<<(uint(F)%64))+uint64(_consts[127]))))
	G = br ^ int64(uint64(E)>>8)
	aW = l1 + F
	aX = B - F
	if aX == 0 {
		goto d
	}
	if aW&3 == 0 {
		goto d
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
		panic(oob{})
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
	if guarded && uint64(base.I64_extend_i32_u(az^base.I32_wrap_i64(G))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(az^base.I32_wrap_i64(G))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(az^base.I32_wrap_i64(G))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bs = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(az^base.I32_wrap_i64(G))&255<<2)+uint64(_consts[127]))))
	H = bs ^ int64(uint64(G)>>8)
	aY = 3
	aZ = l1 + aY
	a0 = B - aY
	if a0 == 0 {
		goto e
	}
	if aZ&3 == 0 {
		goto e
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+3)))
	if guarded && uint64(base.I64_extend_i32_u(aA^base.I32_wrap_i64(H))&255<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aA^base.I32_wrap_i64(H))&255<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aA^base.I32_wrap_i64(H))&255<<2+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bt = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aA^base.I32_wrap_i64(H))&255<<2)+uint64(_consts[127]))))
	a1 = 4
	R = bt ^ int64(uint64(H)>>8)
	x = l1 + a1
	I = B - a1
b:
	aQ = base.I64_div_u_s(I, int64(20))
	ba = base.I32_wrap_i64(R)
	a2 = aQ - 1
	if a2 == 0 {
		goto l
	}
	if guarded {
		if uint64(x) >= 1073741824 {
			panic(oob{})
		}
	}
	t = x
	bb = A
	bc = A
	bd = A
	be = A
	bf = ba
	a3 = a2
m:
	w--
	if w < 0 {
		w = base.StepsOut(m, w)
	}
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+4)) >= 1<<48 {
		panic(oob{})
	}
	bJ = *(*int32)(unsafe.Add(a, uint64(t)))
	o = bJ ^ bf
	j = 24
	b = 2
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(j)%32)))<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(j)%32)))<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(j)%32)))<<(uint(b)%64)+int64(_consts[128]))) >= 1<<48 {
		panic(oob{})
	}
	bK = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(j)%32)))<<(uint(b)%64))+uint64(_consts[129])))
	k = 16
	e = 255
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(k)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(k)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(k)%32))&e)<<(uint(b)%64)+int64(_consts[130]))) >= 1<<48 {
		panic(oob{})
	}
	bL = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(k)%32))&e)<<(uint(b)%64))+uint64(_consts[131])))
	l = 8
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(l)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(l)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(l)%32))&e)<<(uint(b)%64)+int64(_consts[132]))) >= 1<<48 {
		panic(oob{})
	}
	bM = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(o)>>(uint(l)%32))&e)<<(uint(b)%64))+uint64(_consts[133])))
	if guarded && uint64(base.I64_extend_i32_u(o&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(o&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(o&e)<<(uint(b)%64)+int64(_consts[134]))) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(o&e)<<(uint(b)%64))+uint64(_consts[135])))
	bg = bK ^ (bL ^ (bM ^ bN))
	if !guarded && uint64(t+16)|(m.MemSize.Load()-uint64(t+16+4)) >= 1<<48 {
		panic(oob{})
	}
	bO = *(*int32)(unsafe.Add(a, uint64(t+16)))
	p = bO ^ be
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(j)%32)))<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(j)%32)))<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(j)%32)))<<(uint(b)%64)+int64(_consts[128]))) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(j)%32)))<<(uint(b)%64))+uint64(_consts[129])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(k)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(k)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(k)%32))&e)<<(uint(b)%64)+int64(_consts[130]))) >= 1<<48 {
		panic(oob{})
	}
	bQ = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(k)%32))&e)<<(uint(b)%64))+uint64(_consts[131])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(l)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(l)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(l)%32))&e)<<(uint(b)%64)+int64(_consts[132]))) >= 1<<48 {
		panic(oob{})
	}
	bR = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(p)>>(uint(l)%32))&e)<<(uint(b)%64))+uint64(_consts[133])))
	if guarded && uint64(base.I64_extend_i32_u(p&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(p&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p&e)<<(uint(b)%64)+int64(_consts[134]))) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p&e)<<(uint(b)%64))+uint64(_consts[135])))
	bh = bP ^ (bQ ^ (bR ^ bS))
	bT = *(*int32)(unsafe.Add(a, uint64(t+12)))
	q = bT ^ bd
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(j)%32)))<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(j)%32)))<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(j)%32)))<<(uint(b)%64)+int64(_consts[128]))) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(j)%32)))<<(uint(b)%64))+uint64(_consts[129])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(k)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(k)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(k)%32))&e)<<(uint(b)%64)+int64(_consts[130]))) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(k)%32))&e)<<(uint(b)%64))+uint64(_consts[131])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(l)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(l)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(l)%32))&e)<<(uint(b)%64)+int64(_consts[132]))) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(q)>>(uint(l)%32))&e)<<(uint(b)%64))+uint64(_consts[133])))
	if guarded && uint64(base.I64_extend_i32_u(q&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(q&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(q&e)<<(uint(b)%64)+int64(_consts[134]))) >= 1<<48 {
		panic(oob{})
	}
	bX = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(q&e)<<(uint(b)%64))+uint64(_consts[135])))
	bi = bU ^ (bV ^ (bW ^ bX))
	bY = *(*int32)(unsafe.Add(a, uint64(t+8)))
	r = bY ^ bb
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(j)%32)))<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(j)%32)))<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(j)%32)))<<(uint(b)%64)+int64(_consts[128]))) >= 1<<48 {
		panic(oob{})
	}
	bZ = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(j)%32)))<<(uint(b)%64))+uint64(_consts[129])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(k)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(k)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(k)%32))&e)<<(uint(b)%64)+int64(_consts[130]))) >= 1<<48 {
		panic(oob{})
	}
	b0 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(k)%32))&e)<<(uint(b)%64))+uint64(_consts[131])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(l)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(l)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(l)%32))&e)<<(uint(b)%64)+int64(_consts[132]))) >= 1<<48 {
		panic(oob{})
	}
	b1 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(r)>>(uint(l)%32))&e)<<(uint(b)%64))+uint64(_consts[133])))
	if guarded && uint64(base.I64_extend_i32_u(r&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(r&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(r&e)<<(uint(b)%64)+int64(_consts[134]))) >= 1<<48 {
		panic(oob{})
	}
	b2 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(r&e)<<(uint(b)%64))+uint64(_consts[135])))
	bj = bZ ^ (b0 ^ (b1 ^ b2))
	b3 = *(*int32)(unsafe.Add(a, uint64(t+4)))
	s = b3 ^ bc
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(j)%32)))<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(j)%32)))<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(j)%32)))<<(uint(b)%64)+int64(_consts[128]))) >= 1<<48 {
		panic(oob{})
	}
	b4 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(j)%32)))<<(uint(b)%64))+uint64(_consts[129])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(k)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(k)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(k)%32))&e)<<(uint(b)%64)+int64(_consts[130]))) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(k)%32))&e)<<(uint(b)%64))+uint64(_consts[131])))
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(l)%32))&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(l)%32))&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(l)%32))&e)<<(uint(b)%64)+int64(_consts[132]))) >= 1<<48 {
		panic(oob{})
	}
	b6 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(s)>>(uint(l)%32))&e)<<(uint(b)%64))+uint64(_consts[133])))
	if guarded && uint64(base.I64_extend_i32_u(s&e)<<(uint(b)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(s&e)<<(uint(b)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(s&e)<<(uint(b)%64)+int64(_consts[134]))) >= 1<<48 {
		panic(oob{})
	}
	b7 = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(s&e)<<(uint(b)%64))+uint64(_consts[135])))
	bk = b4 ^ (b5 ^ (b6 ^ b7))
	a4 = a3 - 1
	if a4 != 0 {
		t = t + 20
		bb = bj
		bc = bk
		bd = bi
		be = bh
		bf = bg
		a3 = a4
		goto m
	}
	a5 = 20
	u = x + aQ*a5 - a5
	bl = bj
	bm = bk
	bn = bi
	bo = bh
	bp = bg
n:
	if guarded && uint64(u) >= 1073741824 || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+20)) >= 1<<48 {
		panic(oob{})
	}
	b8 = *(*int32)(unsafe.Add(a, uint64(u)+16))
	b9 = *(*int32)(unsafe.Add(a, uint64(u)+12))
	ca = *(*int32)(unsafe.Add(a, uint64(u)+8))
	cb = *(*int32)(unsafe.Add(a, uint64(u)+4))
	cc = *(*int32)(unsafe.Add(a, uint64(u)))
	aa = cc ^ bp
	n = 8
	d = 255
	c = 2
	if guarded && uint64(base.I64_extend_i32_u(aa&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aa&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aa&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cd = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aa&d)<<(uint(c)%64))+uint64(_consts[127])))
	ab = int32(uint32(aa)>>(uint(n)%32)) ^ cd
	if guarded && uint64(base.I64_extend_i32_u(ab&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ab&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ab&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ab&d)<<(uint(c)%64))+uint64(_consts[127])))
	ac = int32(uint32(ab)>>(uint(n)%32)) ^ ce
	if guarded && uint64(base.I64_extend_i32_u(ac&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ac&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ac&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ac&d)<<(uint(c)%64))+uint64(_consts[127])))
	ad = int32(uint32(ac)>>(uint(n)%32)) ^ cf
	if guarded && uint64(base.I64_extend_i32_u(ad&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ad&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ad&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cg = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ad&d)<<(uint(c)%64))+uint64(_consts[127])))
	ae = cb ^ (cg ^ bm) ^ int32(uint32(ad)>>(uint(n)%32))
	if guarded && uint64(base.I64_extend_i32_u(ae&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ae&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ae&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	ch = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ae&d)<<(uint(c)%64))+uint64(_consts[127])))
	af = int32(uint32(ae)>>(uint(n)%32)) ^ ch
	if guarded && uint64(base.I64_extend_i32_u(af&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(af&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(af&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	ci = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(af&d)<<(uint(c)%64))+uint64(_consts[127])))
	ag = int32(uint32(af)>>(uint(n)%32)) ^ ci
	if guarded && uint64(base.I64_extend_i32_u(ag&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ag&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ag&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ag&d)<<(uint(c)%64))+uint64(_consts[127])))
	ah = int32(uint32(ag)>>(uint(n)%32)) ^ cj
	if guarded && uint64(base.I64_extend_i32_u(ah&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ah&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ah&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ah&d)<<(uint(c)%64))+uint64(_consts[127])))
	ai = ca ^ (ck ^ bl) ^ int32(uint32(ah)>>(uint(n)%32))
	if guarded && uint64(base.I64_extend_i32_u(ai&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ai&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ai&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cl = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ai&d)<<(uint(c)%64))+uint64(_consts[127])))
	aj = int32(uint32(ai)>>(uint(n)%32)) ^ cl
	if guarded && uint64(base.I64_extend_i32_u(aj&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aj&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aj&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cm = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aj&d)<<(uint(c)%64))+uint64(_consts[127])))
	ak = int32(uint32(aj)>>(uint(n)%32)) ^ cm
	if guarded && uint64(base.I64_extend_i32_u(ak&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ak&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ak&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cn = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ak&d)<<(uint(c)%64))+uint64(_consts[127])))
	al = int32(uint32(ak)>>(uint(n)%32)) ^ cn
	if guarded && uint64(base.I64_extend_i32_u(al&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(al&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(al&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(al&d)<<(uint(c)%64))+uint64(_consts[127])))
	am = b9 ^ (co ^ bn) ^ int32(uint32(al)>>(uint(n)%32))
	if guarded && uint64(base.I64_extend_i32_u(am&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(am&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(am&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(am&d)<<(uint(c)%64))+uint64(_consts[127])))
	an = int32(uint32(am)>>(uint(n)%32)) ^ cp
	if guarded && uint64(base.I64_extend_i32_u(an&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(an&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(an&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(an&d)<<(uint(c)%64))+uint64(_consts[127])))
	ao = int32(uint32(an)>>(uint(n)%32)) ^ cq
	if guarded && uint64(base.I64_extend_i32_u(ao&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ao&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ao&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ao&d)<<(uint(c)%64))+uint64(_consts[127])))
	ap = int32(uint32(ao)>>(uint(n)%32)) ^ cr
	if guarded && uint64(base.I64_extend_i32_u(ap&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ap&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ap&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cs = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ap&d)<<(uint(c)%64))+uint64(_consts[127])))
	aq = b8 ^ (cs ^ bo) ^ int32(uint32(ap)>>(uint(n)%32))
	if guarded && uint64(base.I64_extend_i32_u(aq&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aq&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aq&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aq&d)<<(uint(c)%64))+uint64(_consts[127])))
	ar = int32(uint32(aq)>>(uint(n)%32)) ^ ct
	if guarded && uint64(base.I64_extend_i32_u(ar&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(ar&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ar&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ar&d)<<(uint(c)%64))+uint64(_consts[127])))
	as = int32(uint32(ar)>>(uint(n)%32)) ^ cu
	if guarded && uint64(base.I64_extend_i32_u(as&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(as&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(as&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(as&d)<<(uint(c)%64))+uint64(_consts[127])))
	at = int32(uint32(as)>>(uint(n)%32)) ^ cv
	if guarded && uint64(base.I64_extend_i32_u(at&d)<<(uint(c)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(at&d)<<(uint(c)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(at&d)<<(uint(c)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(at&d)<<(uint(c)%64))+uint64(_consts[127])))
	aR = base.I64_extend_i32_u(int32(uint32(at)>>(uint(n)%32)) ^ cw)
	au = u + 20
	av = I + aQ*-20
	goto h
c:
	R = E
	x = aU
	I = aV
	goto b
d:
	R = G
	x = aW
	I = aX
	goto b
e:
	R = H
	x = aZ
	I = a0
	goto b
l:
	u = x
	bl = A
	bm = A
	bn = A
	bo = A
	bp = ba
	goto n
i:
	if guarded {
		if uint64(au) >= 1073741824 {
			panic(oob{})
		}
	}
	J = aR
	h = au
	a6 = av
o:
	w--
	if w < 0 {
		w = base.StepsOut(m, w)
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	g = 255
	f = 2
	if guarded && uint64(base.I64_extend_i32_u(aB^base.I32_wrap_i64(J))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aB^base.I32_wrap_i64(J))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aB^base.I32_wrap_i64(J))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bu = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aB^base.I32_wrap_i64(J))&g<<(uint(f)%64))+uint64(_consts[127]))))
	v = 8
	S = bu ^ int64(uint64(J)>>(uint(v)%64))
	if !guarded && uint64(h+1)|(m.MemSize.Load()-uint64(h+1+1)) >= 1<<48 {
		panic(oob{})
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint64(h+1))))
	if guarded && uint64(base.I64_extend_i32_u(aC^base.I32_wrap_i64(S))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aC^base.I32_wrap_i64(S))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aC^base.I32_wrap_i64(S))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bv = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aC^base.I32_wrap_i64(S))&g<<(uint(f)%64))+uint64(_consts[127]))))
	T = int64(uint64(S)>>(uint(v)%64)) ^ bv
	if !guarded && uint64(h+f)|(m.MemSize.Load()-uint64(h+f+1)) >= 1<<48 {
		panic(oob{})
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint64(h+f))))
	if guarded && uint64(base.I64_extend_i32_u(aD^base.I32_wrap_i64(T))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aD^base.I32_wrap_i64(T))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aD^base.I32_wrap_i64(T))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bw = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aD^base.I32_wrap_i64(T))&g<<(uint(f)%64))+uint64(_consts[127]))))
	U = int64(uint64(T)>>(uint(v)%64)) ^ bw
	if !guarded && uint64(h+3)|(m.MemSize.Load()-uint64(h+3+1)) >= 1<<48 {
		panic(oob{})
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint64(h+3))))
	if guarded && uint64(base.I64_extend_i32_u(aE^base.I32_wrap_i64(U))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aE^base.I32_wrap_i64(U))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aE^base.I32_wrap_i64(U))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bx = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aE^base.I32_wrap_i64(U))&g<<(uint(f)%64))+uint64(_consts[127]))))
	V = int64(uint64(U)>>(uint(v)%64)) ^ bx
	if !guarded && uint64(h+4)|(m.MemSize.Load()-uint64(h+4+1)) >= 1<<48 {
		panic(oob{})
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint64(h+4))))
	if guarded && uint64(base.I64_extend_i32_u(aF^base.I32_wrap_i64(V))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aF^base.I32_wrap_i64(V))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aF^base.I32_wrap_i64(V))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	by = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aF^base.I32_wrap_i64(V))&g<<(uint(f)%64))+uint64(_consts[127]))))
	W = int64(uint64(V)>>(uint(v)%64)) ^ by
	if !guarded && uint64(h+5)|(m.MemSize.Load()-uint64(h+5+1)) >= 1<<48 {
		panic(oob{})
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint64(h+5))))
	if guarded && uint64(base.I64_extend_i32_u(aG^base.I32_wrap_i64(W))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aG^base.I32_wrap_i64(W))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aG^base.I32_wrap_i64(W))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bz = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aG^base.I32_wrap_i64(W))&g<<(uint(f)%64))+uint64(_consts[127]))))
	X = int64(uint64(W)>>(uint(v)%64)) ^ bz
	if !guarded && uint64(h+6)|(m.MemSize.Load()-uint64(h+6+1)) >= 1<<48 {
		panic(oob{})
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint64(h+6))))
	if guarded && uint64(base.I64_extend_i32_u(aH^base.I32_wrap_i64(X))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aH^base.I32_wrap_i64(X))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aH^base.I32_wrap_i64(X))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bA = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aH^base.I32_wrap_i64(X))&g<<(uint(f)%64))+uint64(_consts[127]))))
	Y = int64(uint64(X)>>(uint(v)%64)) ^ bA
	aw = 7
	if !guarded && uint64(h+aw)|(m.MemSize.Load()-uint64(h+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint64(h+aw))))
	if guarded && uint64(base.I64_extend_i32_u(aI^base.I32_wrap_i64(Y))&g<<(uint(f)%64)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(aI^base.I32_wrap_i64(Y))&g<<(uint(f)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aI^base.I32_wrap_i64(Y))&g<<(uint(f)%64)+int64(_consts[126]))) >= 1<<48 {
		panic(oob{})
	}
	bB = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aI^base.I32_wrap_i64(Y))&g<<(uint(f)%64))+uint64(_consts[127]))))
	a7 = int64(uint64(Y)>>(uint(v)%64)) ^ bB
	a8 = h + v
	aS = a6 - v
	if uint64(aw) < uint64(aS) {
		J = a7
		h = a8
		a6 = aS
		goto o
	}
	D = a7
	i = a8
	y = aS
	goto j
}
func Fn1554(m *base.Module, l0 int64, l1 int32, l2 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	m.StepsLeft = a - 1
	b = Fn10236(m, base.I64_extend_i32_u(l1*l2))
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1555(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10237(m, l1)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn1649(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)))
	*(*int64)(unsafe.Add(b, uint64(a))) = c & -65
	return 4
}
func Fn1651(m *base.Module, l0 int64, l1 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, i, e, h, f, l, c, n, g, o int64
	var p int32
	j = m.G0
	d = j - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[76]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10237(m, l1)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, _consts[1]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		g = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(c+592)))
	m.StepsLeft = a - 1
	Fn4860(m, n, l1)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	o = Fn4772(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4860(m, o, l1)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(f+24)))
	c = l
	goto e
}
func Fn1694(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+36)) = 1
	return
}
func Fn1712(m *base.Module, l0 int64) {
	a := m.M
	var b int64
	base.MemoryFill64(m, l0, int32(0), int64(136))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+152)) = 32768
	*(*int64)(unsafe.Add(a, uint64(l0)+144)) = 256
	*(*int64)(unsafe.Add(a, uint64(l0)+136)) = 524288
	*(*int64)(unsafe.Add(a, uint64(l0)+64)) = l0 + 16
	b = 4
	*(*int64)(unsafe.Add(a, uint64(l0)+112)) = b
	*(*int64)(unsafe.Add(a, uint64(l0)+104)) = b
	return
}
func Fn1715(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	c := m.M
	var e, f, a, g, h, j, k, l, d, i int64
	e = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+72)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(l0)+64))
	if f == e {
		m.StepsLeft = b
		return 0
	}
	a = f
	g = e
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		h = g + 48
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+40)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int64)(unsafe.Add(c, uint64(a)+32))
		if j != 0 {
			k = *(*int64)(unsafe.Add(c, uint64(a)+8))
			l = *(*int64)(unsafe.Add(c, uint64(a)))
			d = h + k - l
		} else {
			d = h
		}
		i = *(*int64)(unsafe.Add(c, uint64(a)+24))
		if i != 0 {
			a = i
			g = d
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return d
}
func Fn1721(m *base.Module, l0 int64) int64 {
	e := m.StepsLeft
	c := m.M
	var b, k, l, f, g, d, h, a, n, o, i, j int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+72)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)+64))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(c, uint64(b)+8))
	l = *(*int64)(unsafe.Add(c, uint64(l0)))
	f = k - l
	g = l0 + 16
	if g != b {
		d = b
		h = f
		for {
			e--
			if e < 0 {
				e = base.StepsOut(m, e)
			}
			if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+32)) >= 1<<48 {
				panic(oob{})
			}
			a = *(*int64)(unsafe.Add(c, uint64(d)+24))
			if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
				panic(oob{})
			}
			n = *(*int64)(unsafe.Add(c, uint64(a)+8))
			o = *(*int64)(unsafe.Add(c, uint64(a)))
			i = n - o + h
			if g != a {
				d = a
				h = i
				continue
			}
			break
			break
		}
		j = i
	} else {
		j = f
	}
	m.StepsLeft = e
	return j
}
func Fn1753(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a<<3 + 8
}
func Fn1755(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	c := m.M
	var e, f, a, g, h, k, l, n, d, i, j int64
	e = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+72)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(l0)+64))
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
			h = g + 48
			if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+40)) >= 1<<48 {
				panic(oob{})
			}
			k = *(*int64)(unsafe.Add(c, uint64(a)+32))
			if k != 0 {
				l = *(*int64)(unsafe.Add(c, uint64(a)+8))
				n = *(*int64)(unsafe.Add(c, uint64(a)))
				d = h + l - n
			} else {
				d = h
			}
			i = *(*int64)(unsafe.Add(c, uint64(a)+24))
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
	return j + 160
}
func Fn1768(m *base.Module, l0 int64) {
	b := m.M
	var a int64
	a = 4
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0)+8)) = a
	*(*int64)(unsafe.Add(b, uint64(l0))) = a
	return
}
func Fn1773(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	c := m.M
	var e, f, a, g, h, k, l, n, d, i, j int64
	e = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+72)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(l0)+64))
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
			h = g + 48
			if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+40)) >= 1<<48 {
				panic(oob{})
			}
			k = *(*int64)(unsafe.Add(c, uint64(a)+32))
			if k != 0 {
				l = *(*int64)(unsafe.Add(c, uint64(a)+8))
				n = *(*int64)(unsafe.Add(c, uint64(a)))
				d = h + l - n
			} else {
				d = h
			}
			i = *(*int64)(unsafe.Add(c, uint64(a)+24))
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
	return j + 208
}
func Fn1816(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, l, e, n, j, f, i, g, o, c, p, h, q int64
	var k, r int32
	if l0 != 0 {
		goto d
	}
e:
	m.StepsLeft = b
	return
d:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if d != 0 {
		goto f
	}
c:
	l = m.G0
	e = l - 16
	m.G0 = e
	if l0 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[76]))
	if n != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10237(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = e + 16
	goto e
f:
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(a, uint64(d)))
	if k == 0 {
		m.StepsLeft = b - 1
		Fn4863(m, d)
		a = m.M
		b = m.StepsLeft
		goto c
	}
	*(*int32)(unsafe.Add(a, uint64(d))) = k - 1
	goto c
g:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[1]))
	if j == 0 {
		goto h
	}
	c = j
i:
	if c == 0 {
		h = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 0 {
		h = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, p, l0)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	q = Fn4772(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, q, l0)
	a = m.M
	b = m.StepsLeft
	goto b
h:
	f = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	i = 0
	if f == i {
		h = i
		goto a
	}
	if guarded && uint64(f+48) >= 1073741824 || !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(f+48)))
	if g == 0 {
		h = i
		goto a
	}
	if guarded && uint64(g+24) >= 1073741824 || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(g+24)))
	c = o
	goto i
}
func Fn1817(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	var c, d int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+16))
	if a == 0 {
		return 32
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a)))
	d = base.I32_div_u_s(int32(2056), c+1)
	return base.I64_extend_i32_u(d + 32)
}
func Fn1831(m *base.Module, l0 int64) int64 {
	d := m.StepsLeft
	a := m.M
	var c, e, o, p, g, h, i, b, j, k, q, r, s, f, l, n int64
	var t, u int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+752)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)+744))
	if c == 0 {
		e = 776
	} else {
		if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		t = *(*int32)(unsafe.Add(a, uint64(c)))
		u = base.I32_div_u_s(int32(2056), t+1)
		e = base.I64_extend_i32_u(u + 776)
	}
	o = *(*int64)(unsafe.Add(a, uint64(l0)+184))
	if o != 0 {
		p = *(*int64)(unsafe.Add(a, uint64(l0)+160))
		g = e + p<<5 + 32
	} else {
		g = e
	}
	h = 0
	i = *(*int64)(unsafe.Add(a, uint64(l0)+64))
	if i == h {
		n = 0
	} else {
		b = i
		j = h
		for {
			d--
			if d < 0 {
				d = base.StepsOut(m, d)
			}
			k = j + 48
			if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+40)) >= 1<<48 {
				panic(oob{})
			}
			q = *(*int64)(unsafe.Add(a, uint64(b)+32))
			if q != 0 {
				r = *(*int64)(unsafe.Add(a, uint64(b)+8))
				s = *(*int64)(unsafe.Add(a, uint64(b)))
				f = k + r - s
			} else {
				f = k
			}
			l = *(*int64)(unsafe.Add(a, uint64(b)+24))
			if l != 0 {
				b = l
				j = f
				continue
			}
			break
			break
		}
		n = f
	}
	m.StepsLeft = d
	return n + g
}
func Fn1853(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, k int32
	var l, d, n, j, e, h, f, o, c, p, g, q int64
	if l0 != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return
c:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(a, uint64(l0)))
	if i != 0 {
		goto e
	}
	l = m.G0
	d = l - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[76]))
	if n != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10237(m, l0)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	goto d
e:
	*(*int32)(unsafe.Add(a, uint64(l0))) = i - 1
	m.StepsLeft = b
	return
f:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[1]))
	if j == 0 {
		goto g
	}
	c = j
h:
	if c == 0 {
		g = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, p, l0)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	q = Fn4772(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, q, l0)
	a = m.M
	b = m.StepsLeft
	goto b
g:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(f+24)))
	c = o
	goto h
}
func Fn1858(m *base.Module, l0 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+40)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(b)+32))
	d = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = d
	e = *(*int32)(unsafe.Add(a, uint64(l0)))
	return e
}
func Fn1876(m *base.Module, l0 int64) int64 {
	return 48
}
func Fn1928(m *base.Module, l0 int64) int64 {
	return 6110001
}
func Fn1955(m *base.Module, l0 int64) int64 {
	return 24
}
func Fn1976(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	b := m.M
	var w, an, f, g, x, q, R, u, h, y, e, z, A, j, i, B int64
	var d, k, C, S, T, D, U, E, V, W, l, v, X, Y, n, o int64
	var Z, ao int64
	var aa, r, F, G, H, ab, I, ap, ac, J, K, ad, ae, c, af, s int32
	var aq, p, ar, L, as, N, ag, O, ah, ai, aj, ak, t, at, al, P int32
	var Q, au, av, am int32
	w = 0
	an = m.G0
	f = an - 16
	m.G0 = f
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(f)+8)) = w
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	x = f + 8
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+20)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int32)(unsafe.Add(b, uint64(l0)+16))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+23)) >= 1<<48 {
		panic(oob{})
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint64(l0)+22)))
	F = 0
	G = 1
	if r == G {
		goto i
	}
	H = 3 - r
	ab = aa & -2
	if ab <= H {
		J = H
		K = F
		goto c
	}
	if guarded {
		if uint64(base.I64_extend_i32_s(3-r))+uint64(g) >= 1073741824 {
			panic(oob{})
		}
	}
	q = base.I64_extend_i32_s(3 - r)
	I = H
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(g+q)|(m.MemSize.Load()-uint64(g+q+1)) >= 1<<48 {
		panic(oob{})
	}
	ap = int32(*(*uint8)(unsafe.Add(b, uint64(g+q))))
	if ap != 0 {
		goto k
	}
	ac = I + 2
	R = q + 2
	if R < base.I64_extend_i32_s(ab) {
		q = R
		I = ac
		goto j
	}
	J = ac
	K = F
c:
	ad = 1
	ae = J ^ ad
	c = 2
	af = K
	u = g + base.I64_extend_i32_u(r&ad)
l:
	h = g + base.I64_extend_i32_s(ae)
	if uint64(h) <= uint64(u) {
		j = u
		p = G
		goto d
	}
	y = base.I64_extend_i32_u(c)
	e = u
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint64(e))))
	if guarded && uint64(base.I64_extend_i32_u(s)) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(s))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(s)+int64(_consts[136]))) >= 1<<48 {
		panic(oob{})
	}
	aq = int32(*(*uint8)(unsafe.Add(b, uint64(base.I64_extend_i32_u(s))+uint64(_consts[137]))))
	if aq&1 != 0 {
		goto n
	}
	switch s - 43 {
	case 0:
		goto o
	default:
		A = e
	case 2:
		goto p
	}
e:
	j = A
	p = G
d:
	if uint64(h) <= uint64(j) {
		d = j
		goto f
	}
	i = j
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(b, uint64(i))))
	if ar != 48 {
		d = i
		goto f
	}
	B = i + base.I64_extend_i32_u(c)
	if uint64(B) < uint64(h) {
		i = B
		goto q
	}
	d = B
f:
	if uint64(h) <= uint64(d) {
		goto r
	}
	k = d
	C = w
	L = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(k) >= 1073741824 || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+1)) >= 1<<48 {
		panic(oob{})
	}
	as = int32(*(*int8)(unsafe.Add(b, uint64(k))))
	N = as - 48
	if uint32(N) <= 9 {
		goto t
	}
	D = C
	O = L
u:
	ah = base.B2i32(uint32(N) < 10)
	if 0 <= D {
		ai = ah
		E = D
		aj = O
		goto g
	}
	if p != 0 {
		goto v
	}
	U = int64(-9223372036854775807 - 1)
w:
	ak = ah
	t = O
	W = U
x:
	*(*int64)(unsafe.Add(b, uint64(x))) = W
	if t != 0 {
		goto h
	}
	if d != j {
		goto h
	}
a:
	al = c * 19
	if uint32(t) < uint32(al) {
		goto b
	}
	if uint32(al) < uint32(t) {
		goto y
	}
	if guarded {
		if uint64(_consts[138]) >= 1073741824 {
			panic(oob{})
		}
	}
	n = d
	o = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(n) >= 1073741824 || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint64(n))))
	if !guarded && uint64(o+25342070)|(m.MemSize.Load()-uint64(o+25342070+1)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint64(o+25342070))))
	au = base.B2i32(P != Q)
	if au == 0 {
		goto A
	}
B:
	if P != Q {
		goto C
	}
	if guarded && uint64(d+base.I64_extend_i32_u(c*18)) >= 1073741824 || !guarded && uint64(d+base.I64_extend_i32_u(c*18))|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(c*18)+1)) >= 1<<48 {
		panic(oob{})
	}
	av = int32(*(*int8)(unsafe.Add(b, uint64(d+base.I64_extend_i32_u(c*18)))))
	am = av - 56
D:
	if am < 0 {
		goto b
	}
	if p != 0 {
		goto E
	}
	Z = int64(-9223372036854775807 - 1)
F:
	*(*int64)(unsafe.Add(b, uint64(x))) = Z
b:
	ao = *(*int64)(unsafe.Add(b, uint64(f)+8))
	m.G0 = f + 16
	m.StepsLeft = a
	return ao
i:
	ae = aa
	c = 1
	af = F
	u = g
	goto l
k:
	J = I
	K = 1
	goto c
n:
	z = y + e
	if uint64(z) < uint64(h) {
		e = z
		goto m
	}
	A = z
	goto e
o:
	A = y + e
	goto e
p:
	j = y + e
	p = 0
	goto d
g:
	if p != 0 {
		goto G
	}
	V = 0 - E
H:
	ak = ai
	t = aj
	W = V
	goto x
r:
	ai = 1
	E = w
	aj = 0
	goto g
t:
	ag = L + c
	S = base.I64_extend_i32_u(N) + C*10
	T = k + base.I64_extend_i32_u(c)
	if uint64(T) < uint64(h) {
		k = T
		C = S
		L = ag
		goto s
	}
	D = S
	O = ag
	goto u
v:
	U = 9223372036854775807
	goto w
G:
	V = E
	goto H
h:
	if ak|af != 0 {
		goto a
	}
	l = d + base.I64_extend_i32_u(t)
I:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if guarded && uint64(l) >= 1073741824 || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int64(*(*uint8)(unsafe.Add(b, uint64(l))))
	if guarded && uint64(v) >= 1073741824 || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+int64(_consts[136]))) >= 1<<48 {
		panic(oob{})
	}
	at = int32(*(*uint8)(unsafe.Add(b, uint64(v)+uint64(_consts[137]))))
	if at&1 == 0 {
		goto a
	}
	X = l + base.I64_extend_i32_u(c)
	if uint64(X) < uint64(h) {
		l = X
		goto I
	}
	goto a
y:
	if p != 0 {
		goto J
	}
	Y = int64(-9223372036854775807 - 1)
K:
	*(*int64)(unsafe.Add(b, uint64(x))) = Y
	goto b
J:
	Y = 9223372036854775807
	goto K
A:
	if uint64(o) < 17 {
		n = n + base.I64_extend_i32_u(c)
		o = o + 1
		goto z
	}
	goto B
C:
	am = (base.I32_extend8_s(P) - base.I32_extend8_s(Q)) * 10
	goto D
E:
	Z = 9223372036854775807
	goto F
}
func Fn2007(m *base.Module, l0 int64, l1 int32, l2 int64) int32 {
	b := m.M
	var a int32
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, _consts[140]))
	return a
}
func Fn2010(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	d := m.M
	var b, c, g, e, f, o, p, q int64
	var l, h, n, i, j, k int32
	if guarded {
		if uint64(_consts[141]) >= 1073741824 {
			panic(oob{})
		}
		if uint64(l1) >= 1073741824 {
			panic(oob{})
		}
	}
	b = -696
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(b+28525336)|(m.MemSize.Load()-uint64(b+28525336+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+28525336)))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(d, uint64(c))))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint64(l1))))
	if h == 0 {
		j = l
		k = h
		goto a
	}
	if l != h {
		j = l
		k = h
		goto a
	}
	g = 1
	if guarded {
		if uint64(c+g) >= 1073741824 {
			panic(oob{})
		}
		if uint64(l1+g) >= 1073741824 {
			panic(oob{})
		}
	}
	e = l1 + g
	f = c + g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(d, uint64(f))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint64(e))))
	if i == 0 {
		j = n
		k = i
		goto a
	}
	o = 1
	if n == i {
		e = e + o
		f = f + o
		goto c
	}
	j = n
	k = i
a:
	if k-j == 0 {
		goto d
	}
	p = b + 24
	if p != 0 {
		b = p
		goto b
	}
	m.StepsLeft = a
	return 0
d:
	if !guarded && uint64(b+28525344)|(m.MemSize.Load()-uint64(b+28525344+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(d, uint64(b+28525344)))
	m.StepsLeft = a
	return q
}
func Fn2070(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32 {
	a := m.M
	var b int32
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+52)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0)+48))
	return b
}
func Fn2110(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)+8))
	return c
}
func Fn2120(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+194)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint64(l0)+192)))
	return a
}
func Fn2127(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+34)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*int16)(unsafe.Add(b, uint64(l0)+32)))
	return a
}
func Fn2128(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a
}
func Fn2141(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if d != 168 {
		b = c
	} else {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+44)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int32)(unsafe.Add(a, uint64(l0)+40))
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+50)) >= 1<<48 {
			panic(oob{})
		}
		f = int32(*(*int16)(unsafe.Add(a, uint64(l1)+48)))
		if e != f {
			b = c
		} else {
			g = 1
			*(*uint16)(unsafe.Add(a, uint64(l0)+36)) = uint16(g)
			b = 2
		}
	}
	return b
}
func Fn2159(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var e, f, g, h, i int32
	var b, c, d int64
	e = 1
	f = e << (uint(l1) % 32)
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+208)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int32)(unsafe.Add(a, uint64(l0)+204))
	*(*int32)(unsafe.Add(a, uint64(l0)+204)) = int32(int64(f) | int64(g))
	if l1 == e {
	} else {
		b = *(*int64)(unsafe.Add(a, uint64(l0)))
		if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+40)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(a, uint64(b)+32))
		if guarded && uint64(c+base.I64_extend_i32_s(l1)<<5) >= 1073741824 || !guarded && uint64(c+base.I64_extend_i32_s(l1)<<5)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_s(l1)<<5+16)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_s(l1)<<5)+8))
		if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+18)) >= 1<<48 {
			panic(oob{})
		}
		h = int32(*(*uint8)(unsafe.Add(a, uint64(d)+17)))
		if h == 0 {
		} else {
			if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+212)) >= 1<<48 {
				panic(oob{})
			}
			i = *(*int32)(unsafe.Add(a, uint64(l0)+208))
			*(*int32)(unsafe.Add(a, uint64(l0)+208)) = int32(int64(i) | int64(f))
		}
	}
	return
}
func Fn2202(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64) int32 {
	c := m.StepsLeft
	l := m.M
	var f, n, o, g, d, h int32
	var i, a, b, j, e, k int64
	if l1 < l3 {
		goto a
	}
	f = l3
b:
	i = base.I64_extend_i32_s(f)
	if i != 0 {
		goto c
	}
d:
	d = 0
e:
	if d != 0 {
		goto f
	}
	h = l1 - l3
g:
	m.StepsLeft = c
	return h
a:
	f = l1
	goto b
c:
	if guarded {
		if uint64(l2) >= 1073741824 {
			panic(oob{})
		}
		if uint64(l4) >= 1073741824 {
			panic(oob{})
		}
	}
	a = l2
	b = l4
	j = i
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(l, uint64(a))))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	o = int32(*(*uint8)(unsafe.Add(l, uint64(b))))
	g = n - o
	if g != 0 {
		d = g
		goto e
	}
	e = 1
	k = j - e
	if k != 0 {
		a = a + e
		b = b + e
		j = k
		goto h
	}
	goto d
f:
	h = d
	goto g
}
func Fn2211(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var f, g, b int32
	var d, h, i, e int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+15)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint64(l0)+14)))
	if f&4 != 0 {
		d = *(*int64)(unsafe.Add(c, uint64(l0)))
		m.StepsLeft = a - 1
		h = Fn10228(m, d)
		c = m.M
		a = m.StepsLeft
		m.StepsLeft = a
		return h + d + 1
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint64(l0)+8)))
	b = int32(uint32(g) >> 4)
	if b != 0 {
		if guarded && uint64((base.I64_extend_i32_u(b)-1)&4294967295<<3+28525344) >= 1073741824 || !guarded && uint64((base.I64_extend_i32_u(b)-1)&4294967295<<3+28525344)|(m.MemSize.Load()-uint64((base.I64_extend_i32_u(b)-1)&4294967295<<3+28525344+8)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(c, uint64((base.I64_extend_i32_u(b)-1)&4294967295<<3+28525344)))
		e = i
	} else {
		e = l1
	}
	m.StepsLeft = a
	return e
}
func Fn2212(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d int32
	var c, e, f, i, g, h int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint64(l0)+14)))
	if d&512 != 0 {
		c = *(*int64)(unsafe.Add(b, uint64(l0)))
		m.StepsLeft = a - 1
		e = Fn10228(m, c)
		b = m.M
		a = m.StepsLeft
		if d&4 != 0 {
			f = c + e + 1
			m.StepsLeft = a - 1
			i = Fn10228(m, f)
			b = m.M
			a = m.StepsLeft
			g = i + f
		} else {
			g = c + e
		}
		h = g + 1
	} else {
		h = 0
	}
	m.StepsLeft = a
	return h
}
func Fn2220(m *base.Module, l0 int64, l1 int32) int64 {
	c := m.M
	var d, a, e, b int64
	var f int32
	d = 0
	if l1 < 0 {
		b = d
	} else {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+44)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int32)(unsafe.Add(c, uint64(l0)+40))
		if f <= l1 {
			b = d
		} else {
			a = *(*int64)(unsafe.Add(c, uint64(l0)+32))
			if guarded && uint64(a+base.I64_extend_i32_u(l1)<<5) >= 1073741824 || !guarded && uint64(a+base.I64_extend_i32_u(l1)<<5)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(l1)<<5+8)) >= 1<<48 {
				panic(oob{})
			}
			e = *(*int64)(unsafe.Add(c, uint64(a+base.I64_extend_i32_u(l1)<<5)))
			b = e
		}
	}
	return b
}
func Fn2222(m *base.Module, l0 int64, l1 int64) int64 {
	return 27741480
}
func Fn2235(m *base.Module, l0 int64) int32 {
	a := m.M
	var c, b, e, f, d int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+80)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l0)+76))
	if c != 0 {
		d = c
	} else {
		b = 4096
		*(*int32)(unsafe.Add(a, uint64(l0)+76)) = b
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+84)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int32)(unsafe.Add(a, uint64(l0)+80))
		f = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+30)))
		*(*int32)(unsafe.Add(a, uint64(l0)+80)) = e | f<<8&b | 32768
		d = b
	}
	return d
}
func Fn2236(m *base.Module, l0 int64) int32 {
	a := m.M
	var d, e, b, f, g, c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+80)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(a, uint64(l0)+76))
	if d != 0 {
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+84)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int32)(unsafe.Add(a, uint64(l0)+80))
		return e
	}
	b = 4096
	*(*int32)(unsafe.Add(a, uint64(l0)+76)) = b
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+84)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(a, uint64(l0)+80))
	g = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+30)))
	c = f | g<<8&b | 32768
	*(*int32)(unsafe.Add(a, uint64(l0)+80)) = c
	return c
}
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32 {
	a := m.M
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 0
	return 0
}
func Fn2238(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return 0
}
func Fn2243(m *base.Module, l0 int64, l1 int32) int32 {
	return 0
}
func Fn2244(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l1))) = a
	return a
}
func Fn2249(m *base.Module, l0 int64, l1 int64) int64 {
	return 27741632
}
func Fn2250(m *base.Module, l0 int64, l1 int64) int64 {
	return 27741784
}
func Fn2254(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a, d int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(a)))
	if l1 <= d {
		*(*int64)(unsafe.Add(b, uint64(a))) = l1
		c = 0
	} else {
		c = 11
	}
	return c
}
func Fn2255(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l1))) = c
	return 0
}
func Fn2260(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32 {
	b := m.M
	var d, a, e, f, c int64
	var g, h int32
	d = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(a)))
	if e < l1+base.I64_extend_i32_s(l2) {
		c = d
	} else {
		if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+45)) >= 1<<48 {
			panic(oob{})
		}
		g = int32(*(*uint8)(unsafe.Add(b, uint64(a)+44)))
		if g&2 != 0 {
			c = d
		} else {
			h = *(*int32)(unsafe.Add(b, uint64(a)+40))
			*(*int32)(unsafe.Add(b, uint64(a)+40)) = h + 1
			f = *(*int64)(unsafe.Add(b, uint64(a)+24))
			c = f + l1
		}
	}
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l3))) = c
	return 0
}
func Fn2261(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+44)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a)+40))
	*(*int32)(unsafe.Add(b, uint64(a)+40)) = c - 1
	return 0
}
func Fn2287(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+32)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+24))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1))) = b
	return 0
}
func Fn2303(m *base.Module, l0 int64, l1 int64, l2 int64) {
	b := m.M
	var a, e, f, g, h, i, j, k, l, n, x, c, d int64
	var o, p, q, r, s, t, u, v, w, y int32
	a = l1 + 4
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	o = int32(*(*int8)(unsafe.Add(b, uint64(a))))
	e = base.I64_extend_i32_u(o) & 255
	if 0 <= o {
		c = e
		d = a
	} else {
		if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
			panic(oob{})
		}
		p = int32(*(*int8)(unsafe.Add(b, uint64(a)+1)))
		f = base.I64_extend_i32_u(p)&255 ^ e<<7
		if p < 0 {
			if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+3)) >= 1<<48 {
				panic(oob{})
			}
			q = int32(*(*int8)(unsafe.Add(b, uint64(a)+2)))
			g = base.I64_extend_i32_u(q)&255 ^ f<<7
			if q < 0 {
				if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
					panic(oob{})
				}
				r = int32(*(*int8)(unsafe.Add(b, uint64(a)+3)))
				h = 7
				i = base.I64_extend_i32_u(r)&255 ^ g<<(uint(h)%64) ^ 270548992
				if 0 <= r {
					c = i
					d = l1 + h
				} else {
					if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+5)) >= 1<<48 {
						panic(oob{})
					}
					s = int32(*(*int8)(unsafe.Add(b, uint64(a)+4)))
					j = base.I64_extend_i32_u(s)&255 ^ i<<7 ^ 16384
					if 0 <= s {
						c = j
						d = l1 + 8
					} else {
						if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+6)) >= 1<<48 {
							panic(oob{})
						}
						t = int32(*(*int8)(unsafe.Add(b, uint64(a)+5)))
						k = base.I64_extend_i32_u(t)&255 ^ j<<7 ^ 16384
						if 0 <= t {
							c = k
							d = l1 + 9
						} else {
							if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+7)) >= 1<<48 {
								panic(oob{})
							}
							u = int32(*(*int8)(unsafe.Add(b, uint64(a)+6)))
							l = base.I64_extend_i32_u(u)&255 ^ k<<7 ^ 16384
							if 0 <= u {
								c = l
								d = l1 + 10
							} else {
								if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
									panic(oob{})
								}
								v = int32(*(*int8)(unsafe.Add(b, uint64(a)+7)))
								n = base.I64_extend_i32_u(v)&255 ^ l<<7 ^ 16384
								if 0 <= v {
									c = n
									d = l1 + 11
								} else {
									if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+9)) >= 1<<48 {
										panic(oob{})
									}
									x = int64(*(*uint8)(unsafe.Add(b, uint64(a)+8)))
									c = x | n<<8 ^ 32768
									d = l1 + 12
								}
							}
						}
					}
				}
			} else {
				c = g ^ 2113536
				d = l1 + 6
			}
		} else {
			c = f & 16383
			d = l1 + 5
		}
	}
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l2))) = c
	w = 0
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+22)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(l2)+20)) = uint16(w)
	*(*int32)(unsafe.Add(b, uint64(l2)+16)) = w
	*(*int64)(unsafe.Add(b, uint64(l2)+8)) = 0
	y = (base.I32_wrap_i64(d-a)+1)&255 + 4
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(l2)+22)) = uint16(y)
	return
}
func Fn2304(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	e := m.M
	var a, c int64
	var d int32
	if guarded {
		if uint64(l1)+4 >= 1073741824 {
			panic(oob{})
		}
	}
	a = 4
a:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = a + 1
	if !guarded && uint64(a+l1)|(m.MemSize.Load()-uint64(a+l1+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*int8)(unsafe.Add(e, uint64(a+l1))))
	if 0 <= d {
		goto b
	}
	if uint64(a) < 12 {
		a = c
		goto a
	}
b:
	m.StepsLeft = b
	return base.I32_wrap_i64(c)
}
func Fn2305(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.M
	var c, f, g, h, e, i, d, j int32
	var b, k int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+18)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+16)))
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+20)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(a, uint64(l2)+16))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+80)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+72))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+60)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int32)(unsafe.Add(a, uint64(b)+56))
	h = base.I32_rem_u_s(f-c, g-4)
	e = c + h
	i = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+14)))
	if i < e {
		d = c
	} else {
		d = e
	}
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+22)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l2)+20)) = uint16(d)
	k = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	j = base.I32_wrap_i64(k+base.I64_extend_i32_u(d)-l1) + 4
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l2)+22)) = uint16(j)
	return
}
func Fn2357(m *base.Module, l0 int64) {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+280)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)+272))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint64(a)+272)) = l0
	return
}
func Fn2389(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	a := m.M
	var d, z, f, p, q, r, h, s, t, A, B, C, D, b, u, e int64
	var i, j, k, E, o, v, F, l, n, G, w, H int64
	var I, K, L, x, N, O, P, Q, R, S, T, U, y, g, V, W int32
	var X, Y, Z, aa, ab, ac, J int32
	d = l1
	if uint64(d) <= 127 {
		goto a
	}
	if uint64(d) <= 16383 {
		goto b
	}
	if uint64(d) <= 72057594037927935 {
		goto c
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+8)) = uint8(d)
	y = base.I32_wrap_i64(d)
	g = 128
	V = int32(uint32(y)>>8) | g
	*(*uint8)(unsafe.Add(a, uint64(l0)+7)) = uint8(V)
	W = int32(uint32(y)>>15) | g
	*(*uint8)(unsafe.Add(a, uint64(l0)+6)) = uint8(W)
	X = int32(uint32(y)>>22) | g
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(X)
	Y = base.I32_wrap_i64(int64(uint64(d)>>29)) | g
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(Y)
	Z = base.I32_wrap_i64(int64(uint64(d)>>36)) | g
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Z)
	aa = base.I32_wrap_i64(int64(uint64(d)>>43)) | g
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aa)
	ab = base.I32_wrap_i64(int64(uint64(d)>>50)) | g
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ab)
	ac = base.I32_wrap_i64(int64(uint64(d)>>57)) | g
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ac)
	J = 9
d:
	m.StepsLeft = c
	return J
a:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(d)
	m.StepsLeft = c
	return 1
b:
	I = base.I32_wrap_i64(d)
	K = I & 127
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(K)
	L = int32(uint32(I)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(L)
	m.StepsLeft = c
	return 2
c:
	z = m.G0
	f = z - 16
	if guarded {
		if uint64(z)+uint64(_consts[142]) >= 1073741824 {
			panic(oob{})
		}
	}
	p = d
	q = 1
	r = f + 3
	h = 0
	x = 1
e:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = base.I32_wrap_i64(p) | 128
	if !guarded && uint64(h+(f+6))|(m.MemSize.Load()-uint64(h+(f+6)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h+(f+6)))) = uint8(N)
	s = 1
	t = h + s
	A = int64(uint64(p) >> 7)
	if A != 0 {
		p = A
		q = q + s
		r = r + s
		h = t
		x = x + 1
		goto e
	}
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+7)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint64(f)+6)))
	P = O & 127
	*(*uint8)(unsafe.Add(a, uint64(f)+6)) = uint8(P)
	B = 3
	C = base.I64_extend_i32_u(x) & B
	D = 0
	if uint64(B) <= uint64(h) {
		goto f
	}
	v = D
	F = h
g:
	if guarded {
		if uint64(l0+v) >= 1073741824 {
			panic(oob{})
		}
	}
	l = f + 6 + F
	n = l0 + v
	G = C
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(l) >= 1073741824 || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n))) = uint8(U)
	w = 1
	H = G - w
	if H != 0 {
		l = l - w
		n = n + w
		G = H
		goto h
	}
i:
	J = base.I32_wrap_i64(t)
	goto d
f:
	if guarded {
		if uint64(l0) >= 1073741824 {
			panic(oob{})
		}
	}
	b = r
	u = D
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e = l0 + u
	i = 3
	if guarded && uint64(b+i) >= 1073741824 || !guarded && uint64(b+i)|(m.MemSize.Load()-uint64(b+i+1)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(b+i))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(Q)
	j = 1
	k = 2
	if guarded && uint64(b+k) >= 1073741824 || !guarded && uint64(b+k)|(m.MemSize.Load()-uint64(b+k+1)) >= 1<<48 {
		panic(oob{})
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint64(b+k))))
	if !guarded && uint64(e+j)|(m.MemSize.Load()-uint64(e+j+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+j))) = uint8(R)
	if guarded && uint64(b+j) >= 1073741824 || !guarded && uint64(b+j)|(m.MemSize.Load()-uint64(b+j+1)) >= 1<<48 {
		panic(oob{})
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint64(b+j))))
	if !guarded && uint64(e+k)|(m.MemSize.Load()-uint64(e+k+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+k))) = uint8(S)
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(b))))
	if !guarded && uint64(e+i)|(m.MemSize.Load()-uint64(e+i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+i))) = uint8(T)
	E = 4
	o = u + E
	if q&-4 != o {
		b = b - E
		u = o
		goto j
	}
	if C == 0 {
		goto i
	}
	v = o
	F = o ^ -1 + t
	goto g
}
func Fn2421(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.M
	var a, e int64
	var f, g, c, d int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	e = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = e
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+41)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint64(a)+40)))
	if f&2 != 0 {
		goto b
	}
a:
	*(*uint8)(unsafe.Add(b, uint64(a)+34)) = uint8(base.B2i32(l1 == 2))
	c = 0
	*(*uint8)(unsafe.Add(b, uint64(a)+33)) = uint8(base.B2i32(l1 != c))
	d = c
c:
	return d
b:
	g = int32(*(*uint8)(unsafe.Add(b, uint64(a)+33)))
	if g != base.B2i32(l1 != 0) {
		d = 8
		goto c
	}
	goto a
	goto a
}
func Fn2450(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l3))) = a
	return a
}
func Fn2468(m *base.Module, l0 int64, l1 int64) {
	e := m.StepsLeft
	b := m.M
	var c, g, h, a, f, d, i int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+440)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(c)+432))
	if g == 0 {
	} else {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+80)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(b, uint64(l1)+72))
		if h != 0 {
		} else {
			a = l1
			for {
				e--
				if e < 0 {
					e = base.StepsOut(m, e)
				}
				if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+88)) >= 1<<48 {
					panic(oob{})
				}
				f = *(*int64)(unsafe.Add(b, uint64(a)+80))
				if f != 0 {
					a = f
					continue
				}
				break
				break
			}
			if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+104)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(b, uint64(a)+96))
			if d == 0 {
			} else {
				if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
					panic(oob{})
				}
				i = *(*int64)(unsafe.Add(b, uint64(d)+8))
				*(*int64)(unsafe.Add(b, uint64(c)+432)) = i
			}
		}
	}
	m.StepsLeft = e
	return
}
func Fn2477(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+8))
	return base.B2i32(a == 0)
}
func Fn2479(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1))) = b
	return 0
}
func Fn2496(m *base.Module, l0 int64) int32 {
	a := m.M
	var b, c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0)+12))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+20)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l0)+16))
	return base.B2i32(uint32(c) <= uint32(b))
}
func Fn2499(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+12)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*uint32)(unsafe.Add(a, uint64(l0)+8)))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1))) = b
	return 0
}
func Fn2578(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+38)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(l0)+36)) = uint16(a)
	return 2
}
func Fn2625(m *base.Module, l0 int64) int32 {
	a := m.M
	var d, e, c, f, b int32
	var g, h int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+52)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+51)))
	if d&16 == 0 {
		goto a
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+600)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0)+592))
	if g != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint64(l0)+244))
	if e != 0 {
		goto a
	}
	c = 1
	f = *(*int32)(unsafe.Add(a, uint64(l0)+564))
	if f <= 0 {
		b = c
		goto b
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+608)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0)+600))
	if h != 0 {
		b = c
		goto b
	}
a:
	b = 0
b:
	return b
}
func Fn2638(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var e int32
	var a, c, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+7)))
	if e&1 == 0 {
	} else {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+72)) >= 1<<48 {
			panic(oob{})
		}
		a = *(*int64)(unsafe.Add(b, uint64(l1)+64))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+64)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(a)+56))
		if c == 0 {
		} else {
			if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+72)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(b, uint64(a)+64))
			if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(b, uint64(c))) = d
			if d != 0 {
				if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+64)) >= 1<<48 {
					panic(oob{})
				}
				*(*int64)(unsafe.Add(b, uint64(d)+56)) = c
			} else {
			}
			*(*int64)(unsafe.Add(b, uint64(a)+56)) = 0
		}
	}
	return 0
}
func Fn2644(m *base.Module, l0 int64, l1 int64) int32 {
	return 0
}
func Fn2646(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var b int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+36)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0)+32))
	*(*int32)(unsafe.Add(a, uint64(l0)+32)) = b - 1
	return
}
func Fn2647(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+36)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0)+32))
	*(*int32)(unsafe.Add(a, uint64(l0)+32)) = b + 1
	return 0
}
func Fn2655(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var c, b, d, e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if c != 169 {
	} else {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+36)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int32)(unsafe.Add(a, uint64(l0)+32))
		if b < d {
		} else {
			e = b + 1
			*(*uint8)(unsafe.Add(a, uint64(l1)+2)) = uint8(e)
		}
	}
	return 0
}
func Fn2658(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c, d int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l1)+4))
	if b&1 == 0 {
	} else {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+56)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int32)(unsafe.Add(a, uint64(l1)+52))
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+44)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int32)(unsafe.Add(a, uint64(l0)+40))
		if c != d {
		} else {
			*(*int32)(unsafe.Add(a, uint64(l1)+4)) = b & -4
		}
	}
	return 0
}
func Fn2678(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	d := m.M
	var a, g, c, e int64
	var f, h int32
	if l0 == 0 {
		goto a
	}
	a = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(d, uint64(a)+4))
	if f&532480 == 0 {
		goto c
	}
	if f&524288 != 0 {
		goto d
	}
	h = int32(*(*uint8)(unsafe.Add(d, uint64(a))))
	if h != 114 {
		goto e
	}
	c = a + 16
f:
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(c)))
	if e != 0 {
		a = e
		goto b
	}
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 0
c:
	m.StepsLeft = b
	return a
d:
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+40)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(a)+32))
	c = g + 8
	goto f
e:
	m.StepsLeft = b
	return a
}
func Fn2716(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var e, f, d, g, h int32
	var b, c int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if e != 168 {
		goto a
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+50)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*int16)(unsafe.Add(a, uint64(l1)+48)))
	if b < 0 {
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+48)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)+40))
	if guarded && uint64(c+b<<2) >= 1073741824 || !guarded && uint64(c+b<<2)|(m.MemSize.Load()-uint64(c+b<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(a, uint64(c+b<<2)))
	if f < 0 {
		goto a
	}
	d = 1
c:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+38)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+36)))
	h = d | g
	*(*uint16)(unsafe.Add(a, uint64(l0)+36)) = uint16(h)
a:
	return 0
b:
	d = 2
	goto c
}
func Fn2770(m *base.Module, l0 int64) int32 {
	f := m.StepsLeft
	b := m.M
	var h, i, k, j, l int32
	var a, n, e, c, d, g int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(b, uint64(l0)+4))
	if h&532480 == 0 {
		d = l0
		goto a
	}
	a = l0
	i = h
b:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if i&524288 != 0 {
		goto c
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if k != 114 {
		d = a
		goto a
	}
	e = a + 16
d:
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(e)))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(b, uint64(c)+4))
	if j&532480 != 0 {
		a = c
		i = j
		goto b
	}
	d = c
a:
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(d)+8))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+5)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(g)+4)))
	m.StepsLeft = f
	return base.B2i32(l == 0)
c:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+40)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(a)+32))
	e = n + 8
	goto d
}
func Fn2797(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+48)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+40))
	return base.B2i32(l1 != a)
}
func Fn2807(m *base.Module, l0 int64, l1 int64) {
	b := m.M
	var a, d, c, e int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+48)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+40))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+24)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(a)+16))
	if d != 0 {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+40)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(l1)+32))
		if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		e = int64(*(*int32)(unsafe.Add(b, uint64(c))))
		*(*int64)(unsafe.Add(b, uint64(a)+16)) = d - e
	} else {
	}
	return
}
func Fn2817(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c, d, e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if b == 169 {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+3)) >= 1<<48 {
			panic(oob{})
		}
		c = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+2)))
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+41)) >= 1<<48 {
			panic(oob{})
		}
		d = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+40)))
		e = c + d
		*(*uint8)(unsafe.Add(a, uint64(l1)+2)) = uint8(e)
	} else {
	}
	return 0
}
func Fn2836(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
	if d != 172 {
		a = c
	} else {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+7)) >= 1<<48 {
			panic(oob{})
		}
		e = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+6)))
		if e&16 != 0 {
			a = c
		} else {
			f = 0
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+38)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint16)(unsafe.Add(b, uint64(l0)+36)) = uint16(f)
			a = 2
		}
	}
	return a
}
func Fn2863(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var c, d, a int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+7)))
	if c&32 != 0 {
		d = 0
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+38)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(b, uint64(l0)+36)) = uint16(d)
		a = 2
	} else {
		a = 1
	}
	return a
}
func Fn2908(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var c, d int32
	var a int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(l1)+4))
	if c&4096 == 0 {
	} else {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+40)) >= 1<<48 {
			panic(oob{})
		}
		a = *(*int64)(unsafe.Add(b, uint64(l1)+32))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		d = int32(*(*uint8)(unsafe.Add(b, uint64(a)+7)))
		if d&32 == 0 {
		} else {
			*(*int32)(unsafe.Add(b, uint64(l1)+4)) = c | 64
		}
	}
	return 0
}
func Fn2912(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var e, f, g, h int32
	var b, c, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if e != 168 {
	} else {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+50)) >= 1<<48 {
			panic(oob{})
		}
		b = int64(*(*int16)(unsafe.Add(a, uint64(l1)+48)))
		if b < 0 {
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+38)) >= 1<<48 {
				panic(oob{})
			}
			f = int32(*(*uint16)(unsafe.Add(a, uint64(l0)+36)))
			if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+48)) >= 1<<48 {
				panic(oob{})
			}
			c = *(*int64)(unsafe.Add(a, uint64(l0)+40))
			if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(a, uint64(c)+8))
			if guarded && uint64(d+b<<4) >= 1073741824 || !guarded && uint64(d+b<<4)|(m.MemSize.Load()-uint64(d+b<<4+16)) >= 1<<48 {
				panic(oob{})
			}
			g = int32(*(*uint16)(unsafe.Add(a, uint64(d+b<<4)+14)))
			h = f | g
			*(*uint16)(unsafe.Add(a, uint64(l0)+36)) = uint16(h)
		}
	}
	return 0
}
func Fn2916(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.M
	var c, d, e, f, a int32
	c = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint64(l1))))
	if d != 168 {
		a = c
	} else {
		if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+50)) >= 1<<48 {
			panic(oob{})
		}
		e = int32(*(*int16)(unsafe.Add(b, uint64(l1)+48)))
		if 0 <= e {
			a = c
		} else {
			f = 1
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+38)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint16)(unsafe.Add(b, uint64(l0)+36)) = uint16(f)
			a = 2
		}
	}
	return a
}
func Fn3068(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn10237(m, l0-8)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn3070(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0-8) >= 1073741824 || !guarded && uint64(l0-8)|(m.MemSize.Load()-uint64(l0-8+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0-8)))
	return a
}
func Fn3071(m *base.Module, l0 int32) int32 {
	return (l0 + 7) & -8
}
func Fn3072(m *base.Module, l0 int64) int32 {
	return 0
}
func Fn3073(m *base.Module, l0 int64) int32 {
	a := m.M
	var b, e, f, c int32
	var d int64
	b = 0
	base.MemoryFill64(m, int64(28550600), b, int64(144))
	if !guarded && m.MemSize.Load() < uint64(_consts[143]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
	*(*int32)(unsafe.Add(a, _consts[145])) = 10
	d = *(*int64)(unsafe.Add(a, _consts[146]))
	e = base.B2i32(d == 0)
	if !guarded && m.MemSize.Load() < uint64(_consts[147]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[143])) = e
	f = *(*int32)(unsafe.Add(a, _consts[148]))
	if d == 0 {
		c = f
	} else {
		c = b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[149]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[147])) = c
	return 0
}
func Fn3074(m *base.Module, l0 int64) {
	base.MemoryFill64(m, int64(28550600), int32(0), int64(144))
	return
}
func Fn3080(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+60)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)+56))
	return a
}
func Fn3098(m *base.Module, l0 int64, l1 int32, l2 int64) {
	g := m.StepsLeft
	a := m.M
	var b, h, q, c, d, e, p, f int64
	var r, s, n, i, o, j, k, l int32
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l2)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+22)) >= 1<<48 {
		panic(oob{})
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint64(b)+20)))
	if r&4031 != 2561 {
		goto a
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+24)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint64(b)+23)))
	if s != 112 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(h)+8))
	c = *(*int64)(unsafe.Add(a, uint64(b)))
	if !guarded && m.MemSize.Load() < uint64(_consts[150]) {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[151])))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint64(c))))
	if i == 0 {
		k = n
		l = i
		goto b
	}
	if n != i {
		k = n
		l = i
		goto b
	}
	if guarded {
		if uint64(_consts[150]) >= 1073741824 {
			panic(oob{})
		}
		if uint64(c+1) >= 1073741824 {
			panic(oob{})
		}
	}
	d = c + 1
	e = 25209870
c:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if j == 0 {
		k = o
		l = j
		goto b
	}
	p = 1
	if o == j {
		d = d + p
		e = e + p
		goto c
	}
	k = o
	l = j
b:
	if l-k != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if f == 0 {
		goto a
	}
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = q
a:
	m.StepsLeft = g
	return
}
func Fn3132(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+84)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)+80))
	return a & 1
}
func Fn3227(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var j, k int32
	var d, f, b, e, g, l, h, n, i, o int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(l0)+4)) = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+44)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(c, uint64(l0)+40))
	if 0 < j {
		if guarded {
			if uint64(l0+48) >= 1073741824 {
				panic(oob{})
			}
		}
		d = l0 + 48
		f = 0
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
				panic(oob{})
			}
			b = *(*int64)(unsafe.Add(c, uint64(d)))
			if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+12)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(c, uint64(b)+4)) = 1
			if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+44)) >= 1<<48 {
				panic(oob{})
			}
			k = *(*int32)(unsafe.Add(c, uint64(b)+40))
			if 0 < k {
				if guarded {
					if uint64(b+48) >= 1073741824 {
						panic(oob{})
					}
				}
				e = b + 48
				g = 0
				for {
					a--
					if a < 0 {
						a = base.StepsOut(m, a)
					}
					if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
						panic(oob{})
					}
					l = *(*int64)(unsafe.Add(c, uint64(e)))
					m.StepsLeft = a - 1
					Fn3227(m, l)
					c = m.M
					a = m.StepsLeft
					h = g + 1
					n = int64(*(*int32)(unsafe.Add(c, uint64(b)+40)))
					if h < n {
						e = e + 8
						g = h
						continue
					}
					break
					break
				}
			} else {
			}
			i = f + 1
			o = int64(*(*int32)(unsafe.Add(c, uint64(l0)+40)))
			if i < o {
				d = d + 8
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
func Fn3257(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var b int64
	var c int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+120)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)+112))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = b
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+124)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l1)+120))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+20)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+16)) = c
	return
}
func Fn3259(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var b int32
	b = 1
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+21)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+20)) = uint8(b)
	*(*int32)(unsafe.Add(a, uint64(l0)+16)) = 0
	return
}
func Fn3272(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var b, c, d int64
	var e int32
	if 0 < l3 {
		b = base.I64_extend_i32_u(l3)
		if b != 0 {
			if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
				panic(oob{})
			}
			c = *(*int64)(unsafe.Add(a, uint64(l1)))
			if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+12)) >= 1<<48 {
				panic(oob{})
			}
			d = int64(*(*int32)(unsafe.Add(a, uint64(l1)+8)))
			base.MemoryCopy64(m, c+d, l2, b)
		} else {
		}
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+12)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int32)(unsafe.Add(a, uint64(l1)+8))
		*(*int32)(unsafe.Add(a, uint64(l1)+8)) = e + l3
	} else {
	}
	return
}
func Fn3275(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+152)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+144))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+24)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)+16))
	return c
}
func Fn3276(m *base.Module, l0 int64) int32 {
	c := m.M
	var a, b int64
	var d int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(a)+24))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+36)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(c, uint64(b)+32))
	return d
}
func Fn3280(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+72)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)+64))
	if a == 0 {
		return 0
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a)+28))
	return c
}
func Fn3281(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.M
	var e, g, h, f int32
	var a, c, d int64
	e = 0
	if l1 < e {
		f = e
	} else {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+72)) >= 1<<48 {
			panic(oob{})
		}
		a = *(*int64)(unsafe.Add(b, uint64(l0)+64))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int32)(unsafe.Add(b, uint64(a)+28))
		if g <= l1 {
			f = e
		} else {
			if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+40)) >= 1<<48 {
				panic(oob{})
			}
			c = *(*int64)(unsafe.Add(b, uint64(a)+32))
			if guarded && uint64(c+base.I64_extend_i32_u(l1)<<3) >= 1073741824 || !guarded && uint64(c+base.I64_extend_i32_u(l1)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(l1)<<3+8)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(b, uint64(c+base.I64_extend_i32_u(l1)<<3)))
			if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+28)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int32)(unsafe.Add(b, uint64(d)+24))
			f = h
		}
	}
	return f
}
func Fn3289(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var b int32
	if l1&1 == 0 {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
			panic(oob{})
		}
		b = *(*int32)(unsafe.Add(a, uint64(l0)))
		*(*int32)(unsafe.Add(a, uint64(l0))) = b + 1
	} else {
	}
	return 0
}
func Fn3292(m *base.Module, l0 int64, l1 int32) int64 {
	c := m.StepsLeft
	b := m.M
	var f, g, k, a, l, h, i, d, j, e int64
	f = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+160)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l0)+152))
	if g == f {
		e = f
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint64(l0)+144))
	a = g
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(a)))
	if k != l {
		goto c
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(a)+8))
	if l1 == 0 {
		e = i
		goto a
	}
	d = a + 8
	j = 0
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = j
	*(*int64)(unsafe.Add(b, uint64(d))) = j
	e = i
a:
	m.StepsLeft = c
	return e
c:
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(a)+24))
	if h != 0 {
		a = h
		goto b
	}
	e = f
	goto a
}
func Fn3303(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var o, p, q, r int32
	var d, j, c, e, k, s, l, t, f, g, n, u, h, i int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(b, uint64(l0)))
	switch o - 4 {
	case 0, 5:
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+40)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(b, uint64(l0)+32))
		if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+32)) >= 1<<48 {
			panic(oob{})
		}
		i = *(*int64)(unsafe.Add(b, uint64(h)+24))
		if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+20)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, uint64(i)+16)) = 0
		m.StepsLeft = a
		return
	default:
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+44)) >= 1<<48 {
			panic(oob{})
		}
		p = *(*int32)(unsafe.Add(b, uint64(l0)+40))
		if 0 < p {
			if guarded {
				if uint64(l0+48) >= 1073741824 {
					panic(oob{})
				}
			}
			d = l0 + 48
			j = 0
			for {
				a--
				if a < 0 {
					a = base.StepsOut(m, a)
				}
				if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
					panic(oob{})
				}
				c = *(*int64)(unsafe.Add(b, uint64(d)))
				if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
					panic(oob{})
				}
				q = *(*int32)(unsafe.Add(b, uint64(c)))
				switch q - 4 {
				case 0, 5:
					if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+40)) >= 1<<48 {
						panic(oob{})
					}
					f = *(*int64)(unsafe.Add(b, uint64(c)+32))
					if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+32)) >= 1<<48 {
						panic(oob{})
					}
					g = *(*int64)(unsafe.Add(b, uint64(f)+24))
					if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+20)) >= 1<<48 {
						panic(oob{})
					}
					*(*int32)(unsafe.Add(b, uint64(g)+16)) = 0
				default:
					if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+44)) >= 1<<48 {
						panic(oob{})
					}
					r = *(*int32)(unsafe.Add(b, uint64(c)+40))
					if 0 < r {
						if guarded {
							if uint64(c+48) >= 1073741824 {
								panic(oob{})
							}
						}
						e = c + 48
						k = 0
						for {
							a--
							if a < 0 {
								a = base.StepsOut(m, a)
							}
							if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
								panic(oob{})
							}
							s = *(*int64)(unsafe.Add(b, uint64(e)))
							m.StepsLeft = a - 1
							Fn3303(m, s)
							b = m.M
							a = m.StepsLeft
							l = k + 1
							t = int64(*(*int32)(unsafe.Add(b, uint64(c)+40)))
							if l < t {
								e = e + 8
								k = l
								continue
							}
							break
							break
						}
					} else {
					}
				}
				n = j + 1
				u = int64(*(*int32)(unsafe.Add(b, uint64(l0)+40)))
				if n < u {
					d = d + 8
					j = n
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
func Fn3314(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	var b int64
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l2)))
	*(*int64)(unsafe.Add(a, uint64(l2))) = b + 1
	return 0
}
func Fn3329(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.StepsLeft
	e := m.M
	var r, at, E, F, s, t, G, H, I, J, K, L, d, h, N, O int32
	var P, Q, R, i, au, S, T, u, v, U, f, w, V, W, X, x int32
	var y, Y, Z, aa, ab, ac, ad, c, g, ae, af, ag, ah, ai, j, av int32
	var aj, ak, z, al, am int32
	var A, k, an, ao, ap, l, B, n, b, C, o, aq, ar, as, p, D int64
	var q int64
	r = 0
	if l1 <= r {
		goto h
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	at = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	E = at - 97
	F = (E<<7 | int32(uint32(E&254)>>1)) & 255
	if uint32(F) < 11 {
		goto i
	}
j:
	s = 1
	if l1 == s {
		d = s
		h = s
		goto b
	}
	A = 1
	if guarded {
		if uint64(l0+A) >= 1073741824 {
			panic(oob{})
		}
	}
	t = s
	k = l0 + A
	an = base.I64_extend_i32_u(l1) - A
k:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(e, uint64(k))))
	H = G - 97
	I = 1
	J = (H<<7 | int32(uint32(H&254)>>(uint(I)%32))) & 255
	if I<<(uint(J)%32)&1173 != 0 {
		goto l
	}
	K = 0
m:
	if K != 0 {
		goto n
	}
	if G&255 == 121 {
		goto o
	}
	ao = 1
	L = 1
	ap = an - ao
	if ap != 0 {
		t = t + L
		k = k + ao
		an = ap
		goto k
	}
	d = l1
	h = L
b:
	if l1 <= d+1 {
		goto e
	}
	l = base.I64_extend_i32_u(d)
	if guarded && uint64(l+l0) >= 1073741824 || !guarded && uint64(l+l0)|(m.MemSize.Load()-uint64(l+l0+2)) >= 1<<48 {
		panic(oob{})
	}
	N = int32(*(*uint8)(unsafe.Add(e, uint64(l+l0)+1)))
	O = N - 97
	P = 1
	Q = (O<<7 | int32(uint32(O&254)>>(uint(P)%32))) & 255
	if P<<(uint(Q)%32)&1173 != 0 {
		goto p
	}
	R = 0
q:
	if R == 0 {
		goto r
	}
s:
	B = l + 2
	if l1 <= base.I32_wrap_i64(B) {
		goto e
	}
	if guarded {
		if uint64(l0+B) >= 1073741824 {
			panic(oob{})
		}
	}
	n = l0 + B
	i = d + 1
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	au = int32(*(*uint8)(unsafe.Add(e, uint64(n))))
	S = au - 97
	T = (S<<7 | int32(uint32(S&254)>>1)) & 255
	if 10 < uint32(T) {
		u = i
		goto c
	}
	if int32(1)<<(uint(T)%32)&1173 == 0 {
		u = i
		goto c
	}
	if i+2 < l1 {
		n = n + 1
		i = i + 1
		goto t
	}
e:
	v = 0
u:
	if v != 0 {
		goto v
	}
w:
	am = 0
x:
	m.StepsLeft = a
	return am
h:
	d = r
	h = r
	goto b
i:
	if int32(base.Ui32(int32(1173))>>(uint(F)%32))&1 != 0 {
		d = 0
		h = r
		goto b
	}
	goto j
n:
	d = t
	h = 0
	goto b
l:
	K = base.B2i32(uint32(J) <= 10)
	goto m
o:
	d = t
	h = 0
	goto b
c:
	v = u + 2
	goto u
p:
	R = base.B2i32(uint32(Q) <= 10)
	goto q
r:
	if h == 0 {
		u = d
		goto c
	}
	if N != 121 {
		u = d
		goto c
	}
	goto s
v:
	U = 1
	b = l0 + base.I64_extend_i32_s(v)
	f = l1 - v
	w = 0
	if f <= w {
		goto y
	}
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	V = int32(*(*uint8)(unsafe.Add(e, uint64(b))))
	W = V - 97
	X = (W<<7 | int32(uint32(W&254)>>1)) & 255
	if uint32(X) < 11 {
		goto z
	}
A:
	if V != 121 {
		goto B
	}
	c = 0
	g = w
a:
	if f <= c+1 {
		goto f
	}
	p = base.I64_extend_i32_u(c)
	if guarded && uint64(p+b) >= 1073741824 || !guarded && uint64(p+b)|(m.MemSize.Load()-uint64(p+b+2)) >= 1<<48 {
		panic(oob{})
	}
	ae = int32(*(*uint8)(unsafe.Add(e, uint64(p+b)+1)))
	af = ae - 97
	ag = 1
	ah = (af<<7 | int32(uint32(af&254)>>(uint(ag)%32))) & 255
	if ag<<(uint(ah)%32)&1173 != 0 {
		goto C
	}
	ai = 0
D:
	if ai == 0 {
		goto E
	}
g:
	D = p + 2
	if f <= base.I32_wrap_i64(D) {
		goto f
	}
	if guarded {
		if uint64(b+D) >= 1073741824 {
			panic(oob{})
		}
	}
	q = b + D
	j = c + 1
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+1)) >= 1<<48 {
		panic(oob{})
	}
	av = int32(*(*uint8)(unsafe.Add(e, uint64(q))))
	aj = av - 97
	ak = (aj<<7 | int32(uint32(aj&254)>>1)) & 255
	if 10 < uint32(ak) {
		z = j
		goto d
	}
	if int32(1)<<(uint(ak)%32)&1173 == 0 {
		z = j
		goto d
	}
	if j+2 < f {
		q = q + 1
		j = j + 1
		goto F
	}
f:
	al = 0
G:
	if al != 0 {
		am = U
		goto x
	}
	goto w
y:
	c = w
	g = U
	goto a
z:
	if int32(base.Ui32(int32(1173))>>(uint(X)%32))&1 != 0 {
		c = 0
		g = w
		goto a
	}
	goto A
B:
	x = 1
	if f == x {
		c = x
		g = x
		goto a
	}
	C = 1
	if guarded {
		if uint64(b+C) >= 1073741824 {
			panic(oob{})
		}
	}
	y = x
	o = b + C
	aq = base.I64_extend_i32_u(f) - C
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+1)) >= 1<<48 {
		panic(oob{})
	}
	Y = int32(*(*uint8)(unsafe.Add(e, uint64(o))))
	Z = Y - 97
	aa = 1
	ab = (Z<<7 | int32(uint32(Z&254)>>(uint(aa)%32))) & 255
	if aa<<(uint(ab)%32)&1173 != 0 {
		goto I
	}
	ac = 0
J:
	if ac != 0 {
		goto K
	}
	if Y&255 == 121 {
		goto L
	}
	ar = 1
	ad = 1
	as = aq - ar
	if as != 0 {
		y = y + ad
		o = o + ar
		aq = as
		goto H
	}
	c = f
	g = ad
	goto a
K:
	c = y
	g = 0
	goto a
I:
	ac = base.B2i32(uint32(ab) <= 10)
	goto J
L:
	c = y
	g = 0
	goto a
d:
	al = z + 2
	goto G
C:
	ai = base.B2i32(uint32(ah) <= 10)
	goto D
E:
	if g == 0 {
		z = c
		goto d
	}
	if ae != 121 {
		z = c
		goto d
	}
	goto g
	goto g
}
func Fn3339(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+28)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)+24))
	return a
}
func Fn3341(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+96)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+88))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l1))) = b
	return 0
}
func Fn3347(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	a := m.M
	var d, e, f, b, g int64
	var h int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1))) = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+168)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(d)+160))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e)+16))
	if f != 0 {
		b = f
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+180)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int32)(unsafe.Add(a, uint64(b)+176))
			if 2 <= h {
				*(*int32)(unsafe.Add(a, uint64(l1))) = 1
			} else {
			}
			g = *(*int64)(unsafe.Add(a, uint64(b)+168))
			if g != 0 {
				b = g
				continue
			}
			break
			break
		}
	} else {
	}
	m.StepsLeft = c
	return 0
}
func Fn3348(m *base.Module, l0 int64, l1 int32) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+180)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a)+176))
	if l1 < c {
		*(*int32)(unsafe.Add(b, uint64(a)+176)) = l1
	} else {
	}
	return 0
}
func Fn3369(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	if a&8192 != 0 {
		return int64(uint64(a)>>15) & 127
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0)+16))
	return c
}
func Fn3374(m *base.Module, l0 int64) int64 {
	return 248
}
func Fn3380(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var e, f, a, g, h, c, i, j, d int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0)))
	if e&12288 != 4096 {
		goto a
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l1)))
	if f&12288 != 4096 {
		goto a
	}
	a = 24
	if !guarded && uint64(l0+a)|(m.MemSize.Load()-uint64(l0+a+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l0+a)))
	if !guarded && uint64(l1+a)|(m.MemSize.Load()-uint64(l1+a+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(l1+a)))
	if g != h {
		goto a
	}
	c = 16
	i = *(*int64)(unsafe.Add(b, uint64(l0+c)))
	j = *(*int64)(unsafe.Add(b, uint64(l1+c)))
	if i == j {
		d = 20
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn3390(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var b int64
	if !guarded && m.MemSize.Load() < uint64(_consts[152]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, _consts[153]))
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+32))) = l1
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = b
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = l2
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = l2
	return l0
}
func Fn3417(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	e := m.M
	var a, b, f, c, d int64
	a = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(e, uint64(l1)))
	if b&8192 != a {
		c = int64(uint64(b)>>15) & 127
	} else {
		if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(e, uint64(l1+16)))
		c = f
	}
	if c <= l2>>1 {
		d = 20
	} else {
		d = a
	}
	return d
}
func Fn3418(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	b := m.M
	var c int32
	var d, a, e int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(l1)+1)))
	if c&32 != 0 {
		a = l1 + 16
	} else {
		if !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(l1+32)))
		a = d
	}
	if guarded && uint64(a+l2<<2&-8) >= 1073741824 || !guarded && uint64(a+l2<<2&-8)|(m.MemSize.Load()-uint64(a+l2<<2&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(a+l2<<2&-8)))
	return e
}
func Fn3419(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return l2 | 1 + 2
}
func Fn3420(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	var c, d, e, b, f int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1)))
	if c&8192 == 0 {
		if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(a, uint64(l1+16)))
		if d != 0 {
			if !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
				panic(oob{})
			}
			b = *(*int64)(unsafe.Add(a, uint64(l1+32)))
			if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
				panic(oob{})
			}
			f = *(*int64)(unsafe.Add(a, uint64(b)))
			return f
		}
		return 4
	}
	if c&4161536 == 0 {
		return 4
	}
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	return e
}
func Fn3421(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var d, e, f, g, a, b, h int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1)))
	if d&8192 == 0 {
		goto a
	}
	f = int64(uint64(d)>>15) & 127
	if f == 0 {
		goto b
	}
	a = f
	b = l1 + 16
c:
	if guarded && uint64(b+a<<3-8) >= 1073741824 || !guarded && uint64(b+a<<3-8)|(m.MemSize.Load()-uint64(b+a<<3-8+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(b+a<<3-8)))
	return h
d:
	if !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	a = e
	b = g
	goto c
a:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l1+16)))
	if e != 0 {
		goto d
	}
	return 4
b:
	return 4
}
func Fn3481(m *base.Module, l0 int64) int64 {
	e := m.M
	var a, b, f, c, d int64
	a = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(e, uint64(l0)))
	if b&8192 != a {
		c = int64(uint64(b)>>15) & 127
	} else {
		if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(e, uint64(l0+16)))
		c = f
	}
	if c == 0 {
		d = 20
	} else {
		d = a
	}
	return d
}
func Fn3569(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, s, e, p, b, l, t, f, q, g, i, u, d, n, v, w int64
	var h, k, x, y, z, j, r, A int64
	var B, C, D int32
	o = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0)))
	if s != o {
		goto e
	}
f:
	m.StepsLeft = c
	return
e:
	if guarded {
		if uint64(l0+8) >= 1073741824 {
			panic(oob{})
		}
	}
	e = l0 + 8
	p = o
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(e)))
	l = 0
	t = m.G0
	f = t - 16
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, _consts[1]))
	if q == l {
		goto h
	}
	d = q
i:
	if d != 0 {
		goto j
	}
b:
	n = d
c:
	m.StepsLeft = c - 1
	v = Fn4772(m, n)
	a = m.M
	c = m.StepsLeft
	h = v
k:
	if b == 0 {
		j = b
		goto a
	}
	if b&7 != 0 {
		j = b
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(k+48) >= 1073741824 || !guarded && uint64(k+48)|(m.MemSize.Load()-uint64(k+48+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(k+48)))
	if x == h {
		goto d
	}
	if guarded && uint64(h+28) >= 1073741824 || !guarded && uint64(h+28)|(m.MemSize.Load()-uint64(h+28+1)) >= 1<<48 {
		panic(oob{})
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint64(h+28))))
	if D&128 == 0 {
		j = b
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(b)))
	if y&31 != 30 {
		j = b
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(b+16)))
	j = z
a:
	m.G0 = f + 16
	*(*int64)(unsafe.Add(a, uint64(e))) = j
	r = p + 1
	A = *(*int64)(unsafe.Add(a, uint64(l0)))
	if uint64(r) < uint64(A) {
		e = e + 8
		p = r
		goto g
	}
	goto f
l:
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(d+592)))
	h = w
	goto k
h:
	g = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = g
	if g == 0 {
		n = l
		goto c
	}
	if guarded && uint64(g+48) >= 1073741824 || !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(g+48)))
	if i == 0 {
		n = l
		goto c
	}
	if guarded && uint64(i+24) >= 1073741824 || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(i+24)))
	d = u
	goto i
j:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn3658(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0)))
	return int32(uint32(a)>>13) & 1
}
func Fn3662(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, e, g, h, a, f, d int64
	var i int32
	b = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0)))
	if e&16384 == b {
		goto b
	}
	if e&16744448 == 0 {
		d = b
		goto a
	}
	a = l0 + 16
c:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(a))))
	if i&1 != 0 {
		goto d
	}
	f = b
e:
	d = f
a:
	return d
b:
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l0+16)))
	if g == 0 {
		d = b
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(l0+24)))
	a = h
	goto c
d:
	f = 20
	goto e
}
func Fn3663(m *base.Module, l0 int64) int64 {
	b := m.M
	var c, e, f, a, d int64
	var g int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0)))
	if c&16384 == 0 {
		goto b
	}
	if c&16744448 == 0 {
		goto a
	}
	a = l0 + 16
c:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if g&1 != 0 {
		d = 0
		goto d
	}
a:
	d = 20
d:
	return d
b:
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	if e == 0 {
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	a = f
	goto c
}
func Fn3669(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+32))) = 20
	return
}
func Fn3682(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[154]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[155]))
	return a
}
func Fn3683(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[156]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[157]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)))
	return c
}
func Fn3684(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[158]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[156]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)))
	return c
}
func Fn3688(m *base.Module, l0 int64) int64 {
	c := m.M
	var b int32
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[159]) {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(c, _consts[160])))
	if b != 0 {
		a = 20
	} else {
		a = 0
	}
	return a
}
func Fn3698(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, i, e, h, f, l, c, n, g, o int64
	var p int32
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[76]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10237(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return 2
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, _consts[1]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		g = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(c+592)))
	m.StepsLeft = a - 1
	Fn4860(m, n, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	o = Fn4772(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4860(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(f+24)))
	c = l
	goto e
}
func Fn3700(m *base.Module, l0 int64) int64 {
	c := m.M
	var d, a, j, g, f, e, b, k, h, i int64
	if guarded && uint64(l0+96) >= 1073741824 || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+96)))
	if d == 0 {
		f = 152
	} else {
		if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
			panic(oob{})
		}
		a = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
		if 5 <= uint64(a) {
			if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
				panic(oob{})
			}
			j = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
			g = j << 3
		} else {
			g = 0
		}
		f = g + int64(24)<<(uint(a)%64) + 192
	}
	if !guarded && uint64(l0+104)|(m.MemSize.Load()-uint64(l0+104+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0+104)))
	if e != 0 {
		if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
			panic(oob{})
		}
		b = int64(*(*uint8)(unsafe.Add(c, uint64(e))))
		if 5 <= uint64(b) {
			if guarded && uint64(b<<4+27909880) >= 1073741824 || !guarded && uint64(b<<4+27909880)|(m.MemSize.Load()-uint64(b<<4+27909880+8)) >= 1<<48 {
				panic(oob{})
			}
			k = *(*int64)(unsafe.Add(c, uint64(b<<4+27909880)))
			h = k << 3
		} else {
			h = 0
		}
		i = h + int64(24)<<(uint(b)%64) + 40 + f
	} else {
		i = f
	}
	return i
}
func Fn3718(m *base.Module, l0 int64) int32 {
	b := m.M
	var g, a, f, c, e, h, d, i int64
	g = m.G0
	a = g - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, _consts[1]))
	if f == 0 {
		c = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a)+8)) = c
		if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(b, uint64(c+48)))
		if guarded && uint64(e+24) >= 1073741824 || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+8)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(b, uint64(e+24)))
		d = h
	} else {
		d = f
	}
	if guarded && uint64(d+8) >= 1073741824 || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(d+8)))
	m.G0 = a + 16
	return base.B2i32(l0 == i)
}
func Fn3811(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	return a
}
func Fn3812(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	return a
}
func Fn3883(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0+128) >= 1073741824 || !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+128)))
	return a & 16777215
}
func Fn3884(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+131) >= 1073741824 || !guarded && uint64(l0+131)|(m.MemSize.Load()-uint64(l0+131+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+131))))
	return a & 1
}
func Fn3894(m *base.Module, l0 int32) int64 {
	c := m.M
	var a, d int32
	var e, b int64
	if l0 < 0 {
		return 0
	}
	a = l0 & 16777215
	if !guarded && m.MemSize.Load() < uint64(_consts[161]) {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(c, _consts[162]))
	if a < d {
		if guarded && uint64(base.I64_extend_i32_u(a)<<5+28592320) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(a)<<5+28592320)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(a)<<5+28592320+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(c, uint64(base.I64_extend_i32_u(a)<<5+28592320)))
		b = e
	} else {
		b = 0
	}
	return b
}
func Fn3905(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+132) >= 1073741824 || !guarded && uint64(l0+132)|(m.MemSize.Load()-uint64(l0+132+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+132)))
	return a & 1
}
func Fn3932(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 127 {
		if guarded && uint64(base.I64_extend_i32_u(l0)+27902304) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)+27902304)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)+27902304+1)) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint8)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)+27902304))))
		a = b
	} else {
		a = l0
	}
	return a
}
func Fn3935(m *base.Module) int64 {
	c := m.M
	var d, a, e int32
	var f, b int64
	if !guarded && m.MemSize.Load() < uint64(_consts[163]) {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(c, _consts[164]))
	if d < 0 {
		b = 0
	} else {
		a = d & 16777215
		e = *(*int32)(unsafe.Add(c, _consts[162]))
		if e <= a {
			b = 0
		} else {
			if guarded && uint64(base.I64_extend_i32_u(a)<<5+28592320) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(a)<<5+28592320)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(a)<<5+28592320+8)) >= 1<<48 {
				panic(oob{})
			}
			f = *(*int64)(unsafe.Add(c, uint64(base.I64_extend_i32_u(a)<<5+28592320)))
			b = f
		}
	}
	return b
}
func Fn3953(m *base.Module, l0 int64, l1 int64) int64 {
	return l1
}
func Fn4108(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	a = 36
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0))) = a
	return a
}
func Fn4117(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+197008) >= 1073741824 || !guarded && uint64(l0+197008)|(m.MemSize.Load()-uint64(l0+197008+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+197008))))
	return int32(uint32(a)>>3) & 1
}
func Fn4124(m *base.Module) int64 {
	c := m.M
	var a, b, d int64
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, _consts[2]))
	if guarded && uint64(a+40) >= 1073741824 || !guarded && uint64(a+40)|(m.MemSize.Load()-uint64(a+40+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(a+40)))
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b+16)))
	return d
}
func Fn4139(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, b, d int64
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, _consts[2]))
	if guarded && uint64(a+40) >= 1073741824 || !guarded && uint64(a+40)|(m.MemSize.Load()-uint64(a+40+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(a+40)))
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b+16)))
	return d
}
func Fn4153(m *base.Module, l0 int64) int64 {
	d := m.M
	var f, e, a, b, c, g int64
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+48)))
	if guarded && uint64(c+408) >= 1073741824 || !guarded && uint64(c+408)|(m.MemSize.Load()-uint64(c+408+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(c+408)))
	m.G0 = a + e
	return g
}
func Fn4155(m *base.Module, l0 int64) int64 {
	d := m.M
	var f, b, c, a, g, e int64
	var h int32
	f = m.G0
	b = f - 16
	m.G0 = b
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(b)+8)) = c
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(c+48)))
	if guarded && uint64(a+416) >= 1073741824 || !guarded && uint64(a+416)|(m.MemSize.Load()-uint64(a+416+4)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(d, uint64(a+416)))
	if h == 0 {
		if guarded && uint64(a+408) >= 1073741824 || !guarded && uint64(a+408)|(m.MemSize.Load()-uint64(a+408+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(d, uint64(a+408)))
		e = g
	} else {
		e = 4
	}
	m.G0 = b + 16
	return e
}
func Fn4162(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var h, d, b, w, x, y, i, z, j, f, k, A, B, r, l, C int64
	var e, c, D, E, F, n, G, o, g, p, H, I, s, q, J, t int64
	var K, L, N, O, P, Q, R, u, S, T, U, V, W, X, Y, v int32
	if l0 == 0 {
		goto c
	}
	h = l0 + 248
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(h)))
	if d == 0 {
		goto a
	}
	if d&7 != 0 {
		goto a
	}
	if guarded && uint64(d&-65536) >= 1073741824 || !guarded && uint64(d&-65536)|(m.MemSize.Load()-uint64(d&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(d&-65536)))
	if !guarded && m.MemSize.Load() < uint64(_consts[166]) {
		panic(oob{})
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if K == 0 {
		goto d
	}
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if w == l1 {
		goto d
	}
	if guarded && uint64(l1+28) >= 1073741824 || !guarded && uint64(l1+28)|(m.MemSize.Load()-uint64(l1+28+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(l1+28))))
	if L&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if guarded && uint64(b+8) >= 1073741824 || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(b+8)))
	i = x * (d - y)
	if guarded && uint64(b+int64(uint64(i)>>51)&8184+352) >= 1073741824 || !guarded && uint64(b+int64(uint64(i)>>51)&8184+352)|(m.MemSize.Load()-uint64(b+int64(uint64(i)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(b+int64(uint64(i)>>51)&8184+352)))
	if int64(uint64(z)>>(uint(int64(uint64(i)>>48))%64))&1 == 0 {
		goto f
	}
	if guarded && uint64(l1+2600) >= 1073741824 || !guarded && uint64(l1+2600)|(m.MemSize.Load()-uint64(l1+2600+1)) >= 1<<48 {
		panic(oob{})
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2600))))
	if N != 1 {
		goto a
	}
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint64(d))))
	if O&32 != 0 {
		goto a
	}
	if !guarded && uint64(l1+2608)|(m.MemSize.Load()-uint64(l1+2608+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(l1+2608)))
	if guarded && uint64(j&-65536) >= 1073741824 || !guarded && uint64(j&-65536)|(m.MemSize.Load()-uint64(j&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(j&-65536)))
	k = f + 36
	if guarded && uint64(k) >= 1073741824 || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+1)) >= 1<<48 {
		panic(oob{})
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint64(k))))
	Q = P | 2
	*(*uint8)(unsafe.Add(a, uint64(k))) = uint8(Q)
	R = 0
	*(*uint8)(unsafe.Add(a, uint64(l1+2600))) = uint8(R)
	if guarded && uint64(f+16) >= 1073741824 || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(f+16)))
	if guarded && uint64(f+8) >= 1073741824 || !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(f+8)))
	r = A * (j - B)
	l = f + int64(uint64(r)>>51)&8184 + 1120
	if guarded && uint64(l) >= 1073741824 || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(l)))
	*(*int64)(unsafe.Add(a, uint64(l))) = C | int64(1)<<(uint(int64(uint64(r)>>48))%64)
a:
	u = 1
g:
	if u != 0 {
		goto h
	}
i:
	t = 36
	if !guarded && uint64(l0+256)|(m.MemSize.Load()-uint64(l0+256+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+256))) = t
	*(*int64)(unsafe.Add(a, uint64(h))) = t
c:
	return
f:
	u = 0
	goto g
h:
	if !guarded && uint64(l0+256)|(m.MemSize.Load()-uint64(l0+256+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+256)))
	if e == 0 {
		goto b
	}
	if e&7 != 0 {
		goto b
	}
	if guarded && uint64(e&-65536) >= 1073741824 || !guarded && uint64(e&-65536)|(m.MemSize.Load()-uint64(e&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(e&-65536)))
	if !guarded && m.MemSize.Load() < uint64(_consts[166]) {
		panic(oob{})
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if S == 0 {
		goto e
	}
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(c+48)))
	if D == l1 {
		goto e
	}
	if guarded && uint64(l1+28) >= 1073741824 || !guarded && uint64(l1+28)|(m.MemSize.Load()-uint64(l1+28+1)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l1+28))))
	if T&128 == 0 {
		goto b
	}
e:
	if guarded && uint64(c+16) >= 1073741824 || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(c+8) >= 1073741824 || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(c+8)))
	n = E * (e - F)
	if guarded && uint64(c+int64(uint64(n)>>51)&8184+352) >= 1073741824 || !guarded && uint64(c+int64(uint64(n)>>51)&8184+352)|(m.MemSize.Load()-uint64(c+int64(uint64(n)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(c+int64(uint64(n)>>51)&8184+352)))
	if int64(uint64(G)>>(uint(int64(uint64(n)>>48))%64))&1 == 0 {
		goto j
	}
	if guarded && uint64(l1+2600) >= 1073741824 || !guarded && uint64(l1+2600)|(m.MemSize.Load()-uint64(l1+2600+1)) >= 1<<48 {
		panic(oob{})
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint64(l1+2600))))
	if U != 1 {
		goto b
	}
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if V&32 != 0 {
		goto b
	}
	if !guarded && uint64(l1+2608)|(m.MemSize.Load()-uint64(l1+2608+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(l1+2608)))
	if guarded && uint64(o&-65536) >= 1073741824 || !guarded && uint64(o&-65536)|(m.MemSize.Load()-uint64(o&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(o&-65536)))
	p = g + 36
	if guarded && uint64(p) >= 1073741824 || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+1)) >= 1<<48 {
		panic(oob{})
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint64(p))))
	X = W | 2
	*(*uint8)(unsafe.Add(a, uint64(p))) = uint8(X)
	Y = 0
	*(*uint8)(unsafe.Add(a, uint64(l1+2600))) = uint8(Y)
	if guarded && uint64(g+16) >= 1073741824 || !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(g+16)))
	if guarded && uint64(g+8) >= 1073741824 || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(g+8)))
	s = H * (o - I)
	q = g + int64(uint64(s)>>51)&8184 + 1120
	if guarded && uint64(q) >= 1073741824 || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(q)))
	*(*int64)(unsafe.Add(a, uint64(q))) = J | int64(1)<<(uint(int64(uint64(s)>>48))%64)
b:
	v = 1
k:
	if v != 0 {
		goto c
	}
	goto i
j:
	v = 0
	goto k
}
func Fn4263(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return 4
}
func Fn4276(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.M
	var b, a int32
	var d int64
	b = 0
	if l0&255 == 12 {
		a = b
		goto a
	}
	if l0 == 0 {
		goto b
	}
	if l0&7 != 0 {
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0)))
	if d&31 == 20 {
		a = b
		goto a
	}
b:
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(l2))) = 0
	a = 1
a:
	return a
}
func Fn4305(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	c := m.M
	var b, a int64
	if guarded && uint64(l1+16) >= 1073741824 || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l1+16)))
	if b != 4 {
		a = l1
	} else {
		a = 0
	}
	return a
}
func Fn4309(m *base.Module, l0 int64) int64 {
	return 16
}
func Fn4310(m *base.Module, l0 int64) int64 {
	return 8
}
func Fn4319(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if !guarded && m.MemSize.Load() < uint64(_consts[167]) {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, _consts[168]))
	return base.B2i32(int32(uint32(a)>>(uint(l0)%32))&1 == 0)
}
func Fn4331(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int64
	if base.I32_wrap_i64(l0&1) != 0 {
		m.StepsLeft = a
		return l0<<8 | 12
	}
	m.StepsLeft = a - 1
	b = Fn8315(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn4335(m *base.Module) {
	a := m.M
	switch int32(-3) {
	case 0, 10:
		if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, _consts[140])) = 28
	default:
		if guarded && uint64(base.I64_extend_i32_u(int32(6))<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(6))<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(6))<<3+int64(_consts[169]))) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(6))<<3)+uint64(_consts[170]))) = 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4430(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var b, a, c, e int64
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(l0+16)))
	a = 32
	if guarded && uint64(b+a) >= 1073741824 || !guarded && uint64(b+a)|(m.MemSize.Load()-uint64(b+a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+a)))
	if guarded && uint64(c-a) >= 1073741824 || !guarded && uint64(c-a)|(m.MemSize.Load()-uint64(c-a+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(c-a)))
	return base.I64_extend_i32_u(base.B2i32(e == 4))
}
func Fn4451(m *base.Module) int64 {
	d := m.M
	var e, b, a, c int64
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a)+8)) = c
	m.G0 = a + b
	return c
}
func Fn4467(m *base.Module) int32 {
	j := m.StepsLeft
	a := m.M
	var k, r, e, b, f, l, c, p, n, g, s, d, q, h, o, t int64
	var i int64
	k = 0
	r = m.G0
	e = 16
	b = r - e
	m.G0 = b
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = f
	if guarded && uint64(f+e) >= 1073741824 || !guarded && uint64(f+e)|(m.MemSize.Load()-uint64(f+e+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(f+e)))
	if guarded && uint64(l+32) >= 1073741824 || !guarded && uint64(l+32)|(m.MemSize.Load()-uint64(l+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l+32)))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(c)))
	n = p & 2147418113
	if n == 858980353 {
		i = k
	} else {
		if n == 1145307137 {
			i = k
		} else {
			if p&2 == 0 {
				g = c
				for {
					j--
					if j < 0 {
						j = base.StepsOut(m, j)
					}
					if guarded && uint64(g-8) >= 1073741824 || !guarded && uint64(g-8)|(m.MemSize.Load()-uint64(g-8+8)) >= 1<<48 {
						panic(oob{})
					}
					s = *(*int64)(unsafe.Add(a, uint64(g-8)))
					d = s & -4
					if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
						panic(oob{})
					}
					q = *(*int64)(unsafe.Add(a, uint64(d)))
					if q&2 == 0 {
						g = d
						continue
					}
					break
					break
				}
				h = d
				o = q & 2147418113
			} else {
				h = c
				o = n
			}
			if o == 858980353 {
				i = k
			} else {
				if o == 1145307137 {
					i = k
				} else {
					if guarded && uint64(h-8) >= 1073741824 || !guarded && uint64(h-8)|(m.MemSize.Load()-uint64(h-8+8)) >= 1<<48 {
						panic(oob{})
					}
					t = *(*int64)(unsafe.Add(a, uint64(h-8)))
					i = t
				}
			}
		}
	}
	m.G0 = b + 16
	m.StepsLeft = j
	return base.B2i32(i != 0)
}
func Fn4475(m *base.Module) int64 {
	o := m.StepsLeft
	a := m.M
	var u, j, d, k, p, e, b, f, v, w, g, l, q, c, h, x int64
	var s, n, i, r, y, t int64
	var z, A, B int32
	u = m.G0
	j = 16
	d = u - j
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = k
	if guarded && uint64(k+j) >= 1073741824 || !guarded && uint64(k+j)|(m.MemSize.Load()-uint64(k+j+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(k+j)))
	if guarded && uint64(p+32) >= 1073741824 || !guarded && uint64(p+32)|(m.MemSize.Load()-uint64(p+32+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(p+32)))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if z&2 == 0 {
		goto b
	}
	l = e
c:
	q = 0
	if guarded && uint64(l-16) >= 1073741824 || !guarded && uint64(l-16)|(m.MemSize.Load()-uint64(l-16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l-16)))
	if c == q {
		n = q
		goto a
	}
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(c)))
	switch int32(uint32(B)>>12)&31 - 2 {
	case 0:
		goto d
	default:
		n = q
	case 4:
		goto e
	}
a:
	i = n
f:
	if i == 0 {
		goto g
	}
	if guarded && uint64(i+16) >= 1073741824 || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(i+16)))
	if guarded && uint64(r+32) >= 1073741824 || !guarded && uint64(r+32)|(m.MemSize.Load()-uint64(r+32+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(r+32)))
	t = y
h:
	m.G0 = d + 16
	m.StepsLeft = o
	return t
b:
	b = e
i:
	o--
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	if guarded && uint64(b-16) >= 1073741824 || !guarded && uint64(b-16)|(m.MemSize.Load()-uint64(b-16+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(b-16)))
	if f != 0 {
		goto j
	}
k:
	if guarded && uint64(b-8) >= 1073741824 || !guarded && uint64(b-8)|(m.MemSize.Load()-uint64(b-8+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b-8)))
	g = w & -4
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if A&2 == 0 {
		b = g
		goto i
	}
	l = g
	goto c
j:
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(f)))
	if v&126976 == 24576 {
		n = f
		goto a
	}
	goto k
d:
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if h == 0 {
		n = q
		goto a
	}
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(h)))
	if x&126976 == 24576 {
		goto l
	}
	s = 0
m:
	n = s
	goto a
e:
	i = c
	goto f
l:
	s = h
	goto m
g:
	t = 0
	goto h
}
func Fn4476(m *base.Module) int64 {
	o := m.StepsLeft
	a := m.M
	var t, j, d, k, p, e, b, f, u, v, g, l, q, c, h, w int64
	var r, n, i, x, s int64
	var y, z, A int32
	t = m.G0
	j = 16
	d = t - j
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = k
	if guarded && uint64(k+j) >= 1073741824 || !guarded && uint64(k+j)|(m.MemSize.Load()-uint64(k+j+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(k+j)))
	if guarded && uint64(p+32) >= 1073741824 || !guarded && uint64(p+32)|(m.MemSize.Load()-uint64(p+32+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(p+32)))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(e))))
	if y&2 == 0 {
		goto b
	}
	l = e
c:
	q = 0
	if guarded && uint64(l-16) >= 1073741824 || !guarded && uint64(l-16)|(m.MemSize.Load()-uint64(l-16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l-16)))
	if c == q {
		n = q
		goto a
	}
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, uint64(c)))
	switch int32(uint32(A)>>12)&31 - 2 {
	case 0:
		goto d
	default:
		n = q
	case 4:
		goto e
	}
a:
	i = n
f:
	if i == 0 {
		goto g
	}
	if guarded && uint64(i+24) >= 1073741824 || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(i+24)))
	s = x
h:
	m.G0 = d + 16
	m.StepsLeft = o
	return s
b:
	b = e
i:
	o--
	if o < 0 {
		o = base.StepsOut(m, o)
	}
	if guarded && uint64(b-16) >= 1073741824 || !guarded && uint64(b-16)|(m.MemSize.Load()-uint64(b-16+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(b-16)))
	if f != 0 {
		goto j
	}
k:
	if guarded && uint64(b-8) >= 1073741824 || !guarded && uint64(b-8)|(m.MemSize.Load()-uint64(b-8+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(b-8)))
	g = v & -4
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if z&2 == 0 {
		b = g
		goto i
	}
	l = g
	goto c
j:
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(f)))
	if u&126976 == 24576 {
		n = f
		goto a
	}
	goto k
d:
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if h == 0 {
		n = q
		goto a
	}
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(h)))
	if w&126976 == 24576 {
		goto l
	}
	r = 0
m:
	n = r
	goto a
e:
	i = c
	goto f
l:
	r = h
	goto m
g:
	s = 0
	goto h
}
func Fn4484(m *base.Module) int64 {
	c := m.M
	var e, d, a, b, f int64
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = b
	if guarded && uint64(b+128) >= 1073741824 || !guarded && uint64(b+128)|(m.MemSize.Load()-uint64(b+128+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(b+128)))
	m.G0 = a + d
	return f
}
func Fn4488(m *base.Module, l0 int64, l1 int64) int64 {
	k := m.StepsLeft
	a := m.M
	var v, l, f, b, w, x, r, p, c, g, n, o, h, d, y, s int64
	var i, t, j, e, z, u, q int64
	var A, B int32
	v = m.G0
	l = 16
	f = v - l
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = b
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b)))
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(b+8)))
	r = w + x<<3
	if !guarded && uint64(b+l)|(m.MemSize.Load()-uint64(b+l+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(b+l)))
	if uint64(p) < uint64(r) {
		goto e
	}
f:
	i = 0
a:
	t = 4
	if i == 0 {
		goto g
	}
	j = i
h:
	if guarded && uint64(j) >= 1073741824 || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(j)))
	if e == 0 {
		q = t
		goto c
	}
	if e&7 != 0 {
		q = t
		goto c
	}
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(e)))
	if z&31 != 1 {
		goto i
	}
	u = e
j:
	q = u
c:
	m.G0 = f + 16
	m.StepsLeft = k
	return q
e:
	if guarded {
		if uint64(p)+32 >= 1073741824 {
			panic(oob{})
		}
	}
	c = p
k:
	k--
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	if !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(c+32)))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+1)) >= 1<<48 {
		panic(oob{})
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint64(g))))
	if A&128 != 0 {
		goto b
	}
	if guarded && uint64(c+16) >= 1073741824 || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(n+8) >= 1073741824 || !guarded && uint64(n+8)|(m.MemSize.Load()-uint64(n+8+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(n+8)))
	if guarded && uint64(o+120) >= 1073741824 || !guarded && uint64(o+120)|(m.MemSize.Load()-uint64(o+120+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(o+120))))
	switch B&31 - 4 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
b:
	s = c + 56
	if uint64(s) < uint64(r) {
		c = s
		goto k
	}
	goto f
m:
	h = g - 24
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(h)))
	if d == 0 {
		goto d
	}
	if d&7 != 0 {
		goto d
	}
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(d)))
	if y&31 == 26 {
		goto b
	}
	i = h
	goto a
l:
	i = g - 24
	goto a
d:
	if d&1 == 0 {
		i = h
		goto a
	}
	goto b
g:
	j = b + 128
	goto h
i:
	u = 4
	goto j
}
func Fn4516(m *base.Module, l0 int32) {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = l0
	return
}
func Fn4520(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, i, e, h, f, l, c, n, g, o int64
	var p int32
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[76]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10237(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return 4
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, _consts[1]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		g = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(c+592)))
	m.StepsLeft = a - 1
	Fn4860(m, n, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	o = Fn4772(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4860(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(f+24)))
	c = l
	goto e
}
func Fn4587(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	g := m.StepsLeft
	b := m.M
	var h, a, c, i, d, j, e, f, r int64
	var p, k, q, l, n, o int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(l0)))
	a = 8
	if guarded && uint64(h+a) >= 1073741824 || !guarded && uint64(h+a)|(m.MemSize.Load()-uint64(h+a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(h+a)))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(l1)))
	if guarded && uint64(i+a) >= 1073741824 || !guarded && uint64(i+a)|(m.MemSize.Load()-uint64(i+a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(i+a)))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint64(d))))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(b, uint64(c))))
	if k == 0 {
		n = p
		o = k
		goto a
	}
	if p != k {
		n = p
		o = k
		goto a
	}
	j = 1
	if guarded {
		if uint64(d+j) >= 1073741824 {
			panic(oob{})
		}
		if uint64(c+j) >= 1073741824 {
			panic(oob{})
		}
	}
	e = c + j
	f = d + j
b:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint64(f))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(b, uint64(e))))
	if l == 0 {
		n = q
		o = l
		goto a
	}
	r = 1
	if q == l {
		e = e + r
		f = f + r
		goto b
	}
	n = q
	o = l
a:
	m.StepsLeft = g
	return o - n
}
func Fn4620(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	f := m.M
	var a, d, c int64
	var e int32
	if uint64(l1) <= uint64(l0) {
		c = l0
		goto a
	}
	if guarded {
		if uint64(l0) >= 1073741824 {
			panic(oob{})
		}
	}
	a = l0
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint64(a))))
	if e != 47 {
		c = a
		goto a
	}
	d = a + 1
	if d != l1 {
		a = d
		goto b
	}
	c = l1
a:
	m.StepsLeft = b
	return c
}
func Fn4627(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	return base.B2i32(a == 47)
}
func Fn4750(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 52
	return -1
}
func Fn4752(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 58
	return -1
}
func Fn4759(m *base.Module, l0 int64) int64 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 52
	return base.I64_extend_i32_s(int32(-1))
}
func Fn4760(m *base.Module, l0 int64) int64 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 58
	return base.I64_extend_i32_s(int32(-1))
}
func Fn4762(m *base.Module, l0 int64) int64 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 28
	return -1
}
func Fn4772(m *base.Module, l0 int64) int64 {
	a := m.M
	var f int32
	var g, b, h, d, e, i, c, j int64
	if !guarded && m.MemSize.Load() < uint64(_consts[171]) {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[172])))
	if f == 1 {
		goto a
	}
b:
	if l0 == 0 {
		goto c
	}
	c = l0 + 592
d:
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(c)))
	return j
a:
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, _consts[76]))
	b = g + 1120
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(b)))
	if h != 0 {
		c = b
		goto d
	}
	goto b
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, _consts[76]))
	if guarded && uint64(d+48) >= 1073741824 || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if guarded && uint64(e+592) >= 1073741824 || !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(e+592)))
	return i
}
func Fn4783(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0&-65536) >= 1073741824 || !guarded && uint64(l0&-65536)|(m.MemSize.Load()-uint64(l0&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0&-65536)))
	if guarded && uint64(a+24) >= 1073741824 || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+2)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint16)(unsafe.Add(b, uint64(a+24))))
	return c
}
func Fn4792(m *base.Module) {
	b := m.M
	var c, a, d, e int64
	c = m.G0
	a = c - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[1]))
	if d == 0 {
		e = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a)+8)) = e
	} else {
	}
	m.G0 = a + 16
	return
}
func Fn4818(m *base.Module, l0 int64, l1 int64) int32 {
	d := m.M
	var a, b int64
	var c int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(l1)))
	if guarded && uint64(a - -64) >= 1073741824 || !guarded && uint64(a - -64)|(m.MemSize.Load()-uint64(a - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(a - -64)))
	if uint64(l0) < uint64(b) {
		c = -1
	} else {
		c = base.B2i32(uint64(b+65536) <= uint64(l0))
	}
	return c
}
func Fn4827(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) {
	a := m.M
	var b int32
	var c, d int64
	if guarded && uint64(l0+133) >= 1073741824 || !guarded && uint64(l0+133)|(m.MemSize.Load()-uint64(l0+133+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l0+133))))
	if b == 1 {
		if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(a, uint64(l3)))
		if guarded && uint64(l0+128) >= 1073741824 || !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+2)) >= 1<<48 {
			panic(oob{})
		}
		d = int64(*(*uint16)(unsafe.Add(a, uint64(l0+128))))
		*(*int64)(unsafe.Add(a, uint64(l3))) = c + d<<3 + 8
	} else {
	}
	return
}
func Fn4828(m *base.Module, l0 int64) int32 {
	d := m.M
	var e, a, b, f, g int64
	var c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	b = 8
	f = m.G0
	if guarded && uint64(a+b) >= 1073741824 || !guarded && uint64(a+b)|(m.MemSize.Load()-uint64(a+b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a+b))) = f - b
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(a)+8))
	if uint64(l0) < uint64(g) {
		c = 1
	} else {
		c = -1
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[173]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(d, _consts[174])) = c
	m.G0 = a + 16
	return c
}
func Fn4872(m *base.Module) int64 {
	b := m.M
	var c, a, d, e int64
	c = m.G0
	a = c - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[1]))
	if d == 0 {
		e = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a)+8)) = e
	} else {
	}
	m.G0 = a + 16
	return 0
}
func Fn4882(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, n, o, p, l, q int32
	var c, d, r, e, f, g, h, i, j, s int64
	k = 0
	n = m.G1
	o = m.G1
	if o == 2 {
		goto b
	}
	l = k
c:
	if base.B2i32(n == k)|base.B2i32(l == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	g = m.G2
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h))) = 0
	i = m.G2
	j = m.G2
	if guarded && uint64(j) >= 1073741824 || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = s + 4
	m.StepsLeft = b
	return
b:
	c = m.G2
	d = m.G2
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = r - 4
	e = m.G2
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(f)))
	l = p
	goto c
d:
	m.StepsLeft = b - 1
	Fn4891(m)
	a = m.M
	b = m.StepsLeft
	q = m.G1
	if q == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn4886(m *base.Module, l0 int64) int64 {
	b := m.M
	var e, a, f, g, c, d, h int64
	e = m.G0
	a = e - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, _consts[1]))
	if f == 0 {
		g = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a)+8)) = g
	} else {
	}
	if guarded && uint64(l0&-65536) >= 1073741824 || !guarded && uint64(l0&-65536)|(m.MemSize.Load()-uint64(l0&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0&-65536)))
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(c+48)))
	if guarded && uint64(d+3800) >= 1073741824 || !guarded && uint64(d+3800)|(m.MemSize.Load()-uint64(d+3800+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(d+3800)))
	m.G0 = a + 16
	return h
}
func Fn4892(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var j, o, c, l, d, g, p, b, k, q, r, e, i, s, t, u int64
	var h int64
	var v, w, x, n int32
	j = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[1]))
	if l == j {
		goto d
	}
	b = l
e:
	if b != 0 {
		goto f
	}
g:
	k = b
b:
	m.StepsLeft = f - 1
	q = Fn4772(m, k)
	a = m.M
	f = m.StepsLeft
	e = q
h:
	if l1 == 0 {
		h = l1
		goto a
	}
	if l1&7 != 0 {
		h = l1
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if w == 0 {
		goto c
	}
	if guarded && uint64(l1&-65536) >= 1073741824 || !guarded && uint64(l1&-65536)|(m.MemSize.Load()-uint64(l1&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l1&-65536)))
	if guarded && uint64(i+48) >= 1073741824 || !guarded && uint64(i+48)|(m.MemSize.Load()-uint64(i+48+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(i+48)))
	if s == e {
		goto c
	}
	if guarded && uint64(e+28) >= 1073741824 || !guarded && uint64(e+28)|(m.MemSize.Load()-uint64(e+28+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint64(e+28))))
	if x&128 == 0 {
		h = l1
		goto a
	}
c:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l1)))
	if t&31 != 30 {
		h = l1
		goto a
	}
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	h = u
a:
	m.G0 = c + 16
	if h != l1 {
		goto i
	}
	n = 0
j:
	m.StepsLeft = f
	return n
k:
	if guarded && uint64(b+592) >= 1073741824 || !guarded && uint64(b+592)|(m.MemSize.Load()-uint64(b+592+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(b+592)))
	e = r
	goto h
d:
	d = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = d
	if d == 0 {
		k = j
		goto b
	}
	if guarded && uint64(d+48) >= 1073741824 || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if g == 0 {
		k = j
		goto b
	}
	if guarded && uint64(g+24) >= 1073741824 || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(g+24)))
	b = p
	goto e
f:
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v == 0 {
		goto k
	}
	goto g
i:
	n = 4
	goto j
}
func Fn4893(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, o, d, l, e, h, p, c, k, q, r, f, b, i, s, t int64
	var n int64
	var u, v, w int32
	j = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[1]))
	if l == j {
		goto e
	}
	c = l
f:
	if c != 0 {
		goto g
	}
b:
	k = c
c:
	m.StepsLeft = g - 1
	q = Fn4772(m, k)
	a = m.M
	g = m.StepsLeft
	f = q
h:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if v == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(i+48) >= 1073741824 || !guarded && uint64(i+48)|(m.MemSize.Load()-uint64(i+48+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(i+48)))
	if s == f {
		goto d
	}
	if guarded && uint64(f+28) >= 1073741824 || !guarded && uint64(f+28)|(m.MemSize.Load()-uint64(f+28+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(f+28))))
	if w&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(b)))
	if t&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if n == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(l1))) = n
a:
	m.G0 = d + 16
	m.StepsLeft = g
	return 0
i:
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(c+592)))
	f = r
	goto h
e:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	if e == 0 {
		k = j
		goto c
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if h == 0 {
		k = j
		goto c
	}
	if guarded && uint64(h+24) >= 1073741824 || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(h+24)))
	c = p
	goto f
g:
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn4894(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, z, e, v, f, k, A, c, s, B, C, g, p, D, E, F int64
	var l, t, G, h, w, i, n, H, d, u, I, J, j, q, K, L int64
	var N, o int64
	var O, P, Q, R, S, T, x, y int32
	r = 0
	z = m.G0
	e = z - 16
	m.G0 = e
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, _consts[1]))
	if v == r {
		goto g
	}
	c = v
h:
	if c != 0 {
		goto i
	}
j:
	s = c
c:
	m.StepsLeft = b - 1
	B = Fn4772(m, s)
	a = m.M
	b = m.StepsLeft
	g = B
k:
	if l0 == 0 {
		l = l0
		goto a
	}
	if l0&7 != 0 {
		l = l0
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if P == 0 {
		goto d
	}
	if guarded && uint64(l0&-65536) >= 1073741824 || !guarded && uint64(l0&-65536)|(m.MemSize.Load()-uint64(l0&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(l0&-65536)))
	if guarded && uint64(p+48) >= 1073741824 || !guarded && uint64(p+48)|(m.MemSize.Load()-uint64(p+48+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(p+48)))
	if D == g {
		goto d
	}
	if guarded && uint64(g+28) >= 1073741824 || !guarded && uint64(g+28)|(m.MemSize.Load()-uint64(g+28+1)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(g+28))))
	if Q&128 == 0 {
		l = l0
		goto a
	}
d:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(l0)))
	if E&31 != 30 {
		l = l0
		goto a
	}
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	l = F
a:
	m.G0 = e + 16
	if l == l0 {
		goto l
	}
	y = 4
m:
	m.StepsLeft = b
	return y
n:
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(c+592)))
	g = C
	goto k
g:
	f = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	if f == 0 {
		s = r
		goto c
	}
	if guarded && uint64(f+48) >= 1073741824 || !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(f+48)))
	if k == 0 {
		s = r
		goto c
	}
	if guarded && uint64(k+24) >= 1073741824 || !guarded && uint64(k+24)|(m.MemSize.Load()-uint64(k+24+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(k+24)))
	c = A
	goto h
i:
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	if O == 0 {
		goto n
	}
	goto j
l:
	t = 0
	G = m.G0
	h = G - 16
	m.G0 = h
	w = *(*int64)(unsafe.Add(a, _consts[1]))
	if w == t {
		goto o
	}
	d = w
p:
	if d != 0 {
		goto q
	}
r:
	u = d
e:
	m.StepsLeft = b - 1
	I = Fn4772(m, u)
	a = m.M
	b = m.StepsLeft
	j = I
s:
	if l1 == 0 {
		o = l1
		goto b
	}
	if l1&7 != 0 {
		o = l1
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if S == 0 {
		goto f
	}
	if guarded && uint64(l1&-65536) >= 1073741824 || !guarded && uint64(l1&-65536)|(m.MemSize.Load()-uint64(l1&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(l1&-65536)))
	if guarded && uint64(q+48) >= 1073741824 || !guarded && uint64(q+48)|(m.MemSize.Load()-uint64(q+48+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(q+48)))
	if K == j {
		goto f
	}
	if guarded && uint64(j+28) >= 1073741824 || !guarded && uint64(j+28)|(m.MemSize.Load()-uint64(j+28+1)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(j+28))))
	if T&128 == 0 {
		o = l1
		goto b
	}
f:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(l1)))
	if L&31 != 30 {
		o = l1
		goto b
	}
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	o = N
b:
	m.G0 = h + 16
	if o != l1 {
		goto t
	}
	x = 0
u:
	y = x
	goto m
v:
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(d+592)))
	j = J
	goto s
o:
	i = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = i
	if i == 0 {
		u = t
		goto e
	}
	if guarded && uint64(i+48) >= 1073741824 || !guarded && uint64(i+48)|(m.MemSize.Load()-uint64(i+48+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(i+48)))
	if n == 0 {
		u = t
		goto e
	}
	if guarded && uint64(n+24) >= 1073741824 || !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(n+24)))
	d = H
	goto p
q:
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if R == 0 {
		goto v
	}
	goto r
t:
	x = 4
	goto u
}
func Fn4895(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, z, g, v, h, n, A, e, s, B, C, i, b, p, D, E int64
	var w, t, F, j, x, k, o, G, f, u, H, I, l, c, q, J int64
	var K, y int64
	var L, N, O, P, Q, R int32
	r = 0
	z = m.G0
	g = z - 16
	m.G0 = g
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, _consts[1]))
	if v == r {
		goto h
	}
	e = v
i:
	if e != 0 {
		goto j
	}
k:
	s = e
c:
	m.StepsLeft = d - 1
	B = Fn4772(m, s)
	a = m.M
	d = m.StepsLeft
	i = B
l:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if N == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(p+48) >= 1073741824 || !guarded && uint64(p+48)|(m.MemSize.Load()-uint64(p+48+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(p+48)))
	if D == i {
		goto d
	}
	if guarded && uint64(i+28) >= 1073741824 || !guarded && uint64(i+28)|(m.MemSize.Load()-uint64(i+28+1)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint64(i+28))))
	if O&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(b)))
	if E&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if w == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = w
a:
	m.G0 = g + 16
	t = 0
	F = m.G0
	j = F - 16
	m.G0 = j
	x = *(*int64)(unsafe.Add(a, _consts[1]))
	if x == t {
		goto m
	}
	f = x
n:
	if f != 0 {
		goto o
	}
e:
	u = f
f:
	m.StepsLeft = d - 1
	H = Fn4772(m, u)
	a = m.M
	d = m.StepsLeft
	l = H
p:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1)))
	if c == 0 {
		goto b
	}
	if c&7 != 0 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if Q == 0 {
		goto g
	}
	if guarded && uint64(c&-65536) >= 1073741824 || !guarded && uint64(c&-65536)|(m.MemSize.Load()-uint64(c&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(c&-65536)))
	if guarded && uint64(q+48) >= 1073741824 || !guarded && uint64(q+48)|(m.MemSize.Load()-uint64(q+48+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(q+48)))
	if J == l {
		goto g
	}
	if guarded && uint64(l+28) >= 1073741824 || !guarded && uint64(l+28)|(m.MemSize.Load()-uint64(l+28+1)) >= 1<<48 {
		panic(oob{})
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint64(l+28))))
	if R&128 == 0 {
		goto b
	}
g:
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(c)))
	if K&31 != 30 {
		goto b
	}
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if y == c {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint64(l1))) = y
b:
	m.G0 = j + 16
	m.StepsLeft = d
	return 0
q:
	if guarded && uint64(e+592) >= 1073741824 || !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(e+592)))
	i = C
	goto l
h:
	h = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = h
	if h == 0 {
		s = r
		goto c
	}
	if guarded && uint64(h+48) >= 1073741824 || !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if n == 0 {
		s = r
		goto c
	}
	if guarded && uint64(n+24) >= 1073741824 || !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(n+24)))
	e = A
	goto i
j:
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if L == 0 {
		goto q
	}
	goto k
r:
	if guarded && uint64(f+592) >= 1073741824 || !guarded && uint64(f+592)|(m.MemSize.Load()-uint64(f+592+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(f+592)))
	l = I
	goto p
m:
	k = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(j) >= 1073741824 || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+8)) = k
	if k == 0 {
		u = t
		goto f
	}
	if guarded && uint64(k+48) >= 1073741824 || !guarded && uint64(k+48)|(m.MemSize.Load()-uint64(k+48+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(k+48)))
	if o == 0 {
		u = t
		goto f
	}
	if guarded && uint64(o+24) >= 1073741824 || !guarded && uint64(o+24)|(m.MemSize.Load()-uint64(o+24+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(o+24)))
	f = G
	goto n
o:
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	if P == 0 {
		goto r
	}
	goto e
	goto e
}
func Fn4896(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var j, o, c, l, d, g, p, b, k, q, r, e, i, s, t, u int64
	var h int64
	var v, w, x, n int32
	j = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[1]))
	if l == j {
		goto d
	}
	b = l
e:
	if b != 0 {
		goto f
	}
g:
	k = b
b:
	m.StepsLeft = f - 1
	q = Fn4772(m, k)
	a = m.M
	f = m.StepsLeft
	e = q
h:
	if l0 == 0 {
		h = l0
		goto a
	}
	if l0&7 != 0 {
		h = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if w == 0 {
		goto c
	}
	if guarded && uint64(l0&-65536) >= 1073741824 || !guarded && uint64(l0&-65536)|(m.MemSize.Load()-uint64(l0&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l0&-65536)))
	if guarded && uint64(i+48) >= 1073741824 || !guarded && uint64(i+48)|(m.MemSize.Load()-uint64(i+48+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(i+48)))
	if s == e {
		goto c
	}
	if guarded && uint64(e+28) >= 1073741824 || !guarded && uint64(e+28)|(m.MemSize.Load()-uint64(e+28+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint64(e+28))))
	if x&128 == 0 {
		h = l0
		goto a
	}
c:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l0)))
	if t&31 != 30 {
		h = l0
		goto a
	}
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	h = u
a:
	m.G0 = c + 16
	if h != l0 {
		goto i
	}
	n = 0
j:
	m.StepsLeft = f
	return n
k:
	if guarded && uint64(b+592) >= 1073741824 || !guarded && uint64(b+592)|(m.MemSize.Load()-uint64(b+592+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(b+592)))
	e = r
	goto h
d:
	d = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = d
	if d == 0 {
		k = j
		goto b
	}
	if guarded && uint64(d+48) >= 1073741824 || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if g == 0 {
		k = j
		goto b
	}
	if guarded && uint64(g+24) >= 1073741824 || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(g+24)))
	b = p
	goto e
f:
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v == 0 {
		goto k
	}
	goto g
i:
	n = 4
	goto j
}
func Fn4897(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, o, d, l, e, h, p, c, k, q, r, f, b, i, s, t int64
	var n int64
	var u, v, w int32
	j = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[1]))
	if l == j {
		goto e
	}
	c = l
f:
	if c != 0 {
		goto g
	}
b:
	k = c
c:
	m.StepsLeft = g - 1
	q = Fn4772(m, k)
	a = m.M
	g = m.StepsLeft
	f = q
h:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if v == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(i+48) >= 1073741824 || !guarded && uint64(i+48)|(m.MemSize.Load()-uint64(i+48+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(i+48)))
	if s == f {
		goto d
	}
	if guarded && uint64(f+28) >= 1073741824 || !guarded && uint64(f+28)|(m.MemSize.Load()-uint64(f+28+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(f+28))))
	if w&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(b)))
	if t&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if n == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = n
a:
	m.G0 = d + 16
	m.StepsLeft = g
	return 0
i:
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(c+592)))
	f = r
	goto h
e:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	if e == 0 {
		k = j
		goto c
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if h == 0 {
		k = j
		goto c
	}
	if guarded && uint64(h+24) >= 1073741824 || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(h+24)))
	c = p
	goto f
g:
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn4901(m *base.Module, l0 int64) int32 {
	return base.B2i32(uint64(l0) < 1025)
}
func Fn4928(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[175]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[176])) = l1
	*(*int64)(unsafe.Add(a, _consts[177])) = l0
	return
}
func Fn4955(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var c, a, d, e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, _consts[1]))
	if d == 0 {
		e = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a)+8)) = e
	} else {
	}
	f = *(*int64)(unsafe.Add(b, _consts[178]))
	m.G0 = a + 16
	return f
}
func Fn4961(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var e, b, c, a, h, g, f int64
	e = 0
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(l0+16)))
	if guarded && uint64(b+32) >= 1073741824 || !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+32)))
	if guarded && uint64(c-24) >= 1073741824 || !guarded && uint64(c-24)|(m.MemSize.Load()-uint64(c-24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(c-24)))
	if a == e {
		f = e
	} else {
		if a&7 != 0 {
			f = e
		} else {
			if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(d, uint64(a)))
			if h&31 == 8 {
				g = 20
			} else {
				g = 0
			}
			f = g
		}
	}
	return f
}
func Fn4975(m *base.Module, l0 int64) int64 {
	c := m.M
	var b int32
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[179]) {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(c, _consts[180])))
	if b != 0 {
		a = 20
	} else {
		a = 0
	}
	return a
}
func Fn5016(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var b, a, c int64
	var e, f int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(l0)))
	a = 32
	if guarded && uint64(b+a) >= 1073741824 || !guarded && uint64(b+a)|(m.MemSize.Load()-uint64(b+a+2)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint16)(unsafe.Add(d, uint64(b+a))))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l1)))
	if guarded && uint64(c+a) >= 1073741824 || !guarded && uint64(c+a)|(m.MemSize.Load()-uint64(c+a+2)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint16)(unsafe.Add(d, uint64(c+a))))
	return e - f
}
func Fn5022(m *base.Module, l0 int64, l1 int64) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, o, d, l, e, h, p, c, k, q, r, f, b, i, s, t int64
	var n int64
	var u, v, w int32
	j = 0
	o = m.G0
	d = o - 16
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[1]))
	if l == j {
		goto e
	}
	c = l
f:
	if c != 0 {
		goto g
	}
b:
	k = c
c:
	m.StepsLeft = g - 1
	q = Fn4772(m, k)
	a = m.M
	g = m.StepsLeft
	f = q
h:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if v == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(i+48) >= 1073741824 || !guarded && uint64(i+48)|(m.MemSize.Load()-uint64(i+48+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(i+48)))
	if s == f {
		goto d
	}
	if guarded && uint64(f+28) >= 1073741824 || !guarded && uint64(f+28)|(m.MemSize.Load()-uint64(f+28+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(f+28))))
	if w&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(b)))
	if t&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if n == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = n
a:
	m.G0 = d + 16
	m.StepsLeft = g
	return 0
i:
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(c+592)))
	f = r
	goto h
e:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	if e == 0 {
		k = j
		goto c
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if h == 0 {
		k = j
		goto c
	}
	if guarded && uint64(h+24) >= 1073741824 || !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(h+24)))
	c = p
	goto f
g:
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if u == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn5023(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.M
	var b int64
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)))
	if b&31 == 30 {
		a = 4
	} else {
		a = 0
	}
	return a
}
func Fn5034(m *base.Module, l0 int64, l1 int64) int32 {
	e := m.M
	var b, c, a int32
	var d int64
	b = 0
	if l0 == 0 {
		a = b
	} else {
		if l0&7 != 0 {
			a = b
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(e, uint64(l0)))
			if d&31 == 30 {
				c = 4
			} else {
				c = 0
			}
			a = c
		}
	}
	return a
}
func Fn5041(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	var d, e int32
	var b, f, g, h, c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[166]) {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if d == 0 {
		goto a
	}
	if guarded && uint64(l1&-65536) >= 1073741824 || !guarded && uint64(l1&-65536)|(m.MemSize.Load()-uint64(l1&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1&-65536)))
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if f == l0 {
		goto a
	}
	if guarded && uint64(l0+28) >= 1073741824 || !guarded && uint64(l0+28)|(m.MemSize.Load()-uint64(l0+28+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l0+28))))
	if e&128 == 0 {
		c = l1
		goto b
	}
a:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l1)))
	if g&31 != 30 {
		c = l1
		goto b
	}
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	c = h
b:
	return c
}
func Fn5050(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var b, a, c int64
	var e, f int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(l0)))
	a = 28
	if guarded && uint64(b+a) >= 1073741824 || !guarded && uint64(b+a)|(m.MemSize.Load()-uint64(b+a+2)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint16)(unsafe.Add(d, uint64(b+a))))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l1)))
	if guarded && uint64(c+a) >= 1073741824 || !guarded && uint64(c+a)|(m.MemSize.Load()-uint64(c+a+2)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint16)(unsafe.Add(d, uint64(c+a))))
	return e - f
}
func Fn5062(m *base.Module, l0 float64) int64 {
	c := m.M
	var q, a, r, d, f, b, g, h, e, i, j, k, l, n, s, t int64
	var o, p float64
	q = m.G0
	a = q - 16
	m.G0 = a
	o = float64(0)
	if base.F64_eq(l0, o) != 0 {
		p = o
	} else {
		p = l0
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[181]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(c, _consts[182]))
	d = r + base.I64_reinterpret_f64(p) + 2198850233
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
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = d*f + f + g*h + int64(uint64(l)>>(uint(b)%64)) + int64(uint64(n)>>(uint(b)%64))
	*(*int64)(unsafe.Add(c, uint64(a))) = k&e | n<<(uint(b)%64)
	s = *(*int64)(unsafe.Add(c, uint64(a)))
	t = *(*int64)(unsafe.Add(c, uint64(a)+8))
	m.G0 = a + 16
	return s ^ t
}
func Fn5112(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	d := m.M
	var a, e, b, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(l0)))
	if a&32768 == 0 {
		b = int64(uint64(a)>>16) & 15
	} else {
		if !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(d, uint64(l0+40)))
		b = e
	}
	c = 1
	return b<<(uint(c)%64) | c
}
func Fn5115(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return 2
}
func Fn5123(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, e, b, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(l0)))
	if a&32768 == 0 {
		b = int64(uint64(a)>>16) & 15
	} else {
		if !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(d, uint64(l0+40)))
		b = e
	}
	c = 1
	return b<<(uint(c)%64) | c
}
func Fn5124(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	if a&32768 == 0 {
		return int64(uint64(a)>>16) & 15
	}
	if !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+40)))
	return c
}
func Fn5125(m *base.Module, l0 int64) int64 {
	e := m.M
	var a, b, f, c, d int64
	a = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(e, uint64(l0)))
	if b&32768 == a {
		c = int64(uint64(b)>>16) & 15
	} else {
		if !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(e, uint64(l0+40)))
		c = f
	}
	if c == 0 {
		d = 20
	} else {
		d = a
	}
	return d
}
func Fn5135(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a << 39 >> 63 & 20
}
func Fn5136(m *base.Module, l0 int64) int64 {
	b := m.M
	var r, a, f, s, d, g, c, h, i, e, j, k, l, n, o, t int64
	var u int64
	var v, p, q float64
	r = m.G0
	a = r - 16
	m.G0 = a
	if l0&3 == 2 {
		goto a
	}
	f = l0
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[181]) {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, _consts[182]))
	d = s + f + 2198850233
	g = 0
	c = 32
	h = 772520036
	i = int64(uint64(d) >> (uint(c) % 64))
	e = 4294967295
	j = 3924458997
	k = d & e
	l = j * k
	n = int64(uint64(l)>>(uint(c)%64)) + j*i
	o = k*h + n&e
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = d*g + g + h*i + int64(uint64(n)>>(uint(c)%64)) + int64(uint64(o)>>(uint(c)%64))
	*(*int64)(unsafe.Add(b, uint64(a))) = l&e | o<<(uint(c)%64)
	t = *(*int64)(unsafe.Add(b, uint64(a)))
	u = *(*int64)(unsafe.Add(b, uint64(a)+8))
	m.G0 = a + 16
	return t ^ u
a:
	if l0&3 == 2 {
		goto c
	}
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*float64)(unsafe.Add(b, uint64(l0+16)))
	p = v
d:
	q = p
e:
	f = l0 ^ base.I64_reinterpret_f64(q)
	goto b
c:
	if l0 == -9223372036854775806 {
		p = float64(0)
		goto d
	}
	q = base.F64_reinterpret_i64(base.I64_rotl(l0>>63+2|l0&-4, int64(61)))
	goto e
}
func Fn5141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 != 0 {
		a = 1
	} else {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(l1))) = l2
		a = 0
	}
	return a
}
func Fn5162(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, d, a int64
	var e int32
	b = 4
	if l0 == 0 {
		a = b
	} else {
		if l0&7 != 0 {
			a = b
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
				panic(oob{})
			}
			e = int32(*(*uint8)(unsafe.Add(c, uint64(l0)+1)))
			if e&64 == 0 {
				a = b
			} else {
				if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
					panic(oob{})
				}
				d = *(*int64)(unsafe.Add(c, uint64(l0+16)))
				a = d
			}
		}
	}
	return a
}
func Fn5197(m *base.Module, l0 int64, l1 int64) int64 {
	return l0
}
func Fn5254(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = l0
	if !guarded && uint64(l2+8)|(m.MemSize.Load()-uint64(l2+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2+8))) = l1
	return 1
}
func Fn5263(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var a int32
	if l1 == 4 {
		a = 2
	} else {
		a = 0
	}
	return a
}
func Fn5302(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = 0
	return
}
func Fn5339(m *base.Module, l0 int64) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, i, u, e, j, f, k, v, b, h, w, l, g, n, x, r int64
	var c, y, o, s, z, p int64
	var t, A, B, C int32
	q = 4
	if l0 == 0 {
		p = q
		goto a
	}
	i = 0
	u = m.G0
	e = u - 16
	if 174 < uint64(l0) {
		goto d
	}
	j = l0
e:
	t = base.I32_wrap_i64(j)
	if t == 0 {
		o = i
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[183]) {
		panic(oob{})
	}
	A = *(*int32)(unsafe.Add(a, _consts[184]))
	if uint32(A) <= uint32(t) {
		o = i
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[185]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, _consts[186]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	k = f + 32
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(f+24))))
	if B&1 == 0 {
		goto f
	}
	b = k
g:
	h = int64(uint64(j)>>9) & 8388607
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b)))
	if uint64(w) <= uint64(h) {
		c = i
		goto c
	}
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(b+8)))
	if guarded && uint64(l+h<<3) >= 1073741824 || !guarded && uint64(l+h<<3)|(m.MemSize.Load()-uint64(l+h<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l+h<<3)))
	if g == 0 {
		c = i
		goto c
	}
	n = g + 32
	if guarded && uint64(g+24) >= 1073741824 || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(g+24))))
	if C&1 != 0 {
		goto h
	}
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(n)))
	r = x
i:
	c = r + j&511<<4 + 16
c:
	*(*int64)(unsafe.Add(a, uint64(e))) = e + 8
	if c == 0 {
		goto j
	}
	if guarded && uint64(c+8) >= 1073741824 || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(c+8)))
	o = y
b:
	s = o
k:
	if s == 0 {
		p = q
		goto a
	}
	if base.I32_wrap_i64(l0&1) != 0 {
		goto l
	}
	m.StepsLeft = d - 1
	z = Fn8315(m, l0)
	a = m.M
	d = m.StepsLeft
	p = z
a:
	m.StepsLeft = d
	return p
d:
	j = int64(uint64(l0) >> 4)
	goto e
f:
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(k)))
	b = v
	goto g
h:
	r = n
	goto i
j:
	s = 0
	goto k
l:
	m.StepsLeft = d
	return l0<<8 | 12
}
func Fn5417(m *base.Module, l0 int64, l1 int64) int64 {
	return 0
}
func Fn5434(m *base.Module) {
	b := m.M
	var h, c, a, d, g, e, f int64
	_ = h
	h = 28608448
	if !guarded && m.MemSize.Load() < uint64(_consts[187]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[188]))
	a = 32
	if guarded && uint64(c+a) >= 1073741824 || !guarded && uint64(c+a)|(m.MemSize.Load()-uint64(c+a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(c+a)))
	g = 0
	if guarded && uint64(d+24) >= 1073741824 || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d+24))) = g
	e = *(*int64)(unsafe.Add(b, _consts[188]))
	if guarded && uint64(e+a) >= 1073741824 || !guarded && uint64(e+a)|(m.MemSize.Load()-uint64(e+a+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+a)))
	if guarded && uint64(f+16) >= 1073741824 || !guarded && uint64(f+16)|(m.MemSize.Load()-uint64(f+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(f+16))) = g
	return
}
func Fn5442(m *base.Module) int64 {
	d := m.M
	var b, a, c, e int64
	if !guarded && m.MemSize.Load() < uint64(_consts[187]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, _consts[188]))
	a = 32
	if guarded && uint64(b+a) >= 1073741824 || !guarded && uint64(b+a)|(m.MemSize.Load()-uint64(b+a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+a)))
	if guarded && uint64(c+a) >= 1073741824 || !guarded && uint64(c+a)|(m.MemSize.Load()-uint64(c+a+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(c+a)))
	return e
}
func Fn5470(m *base.Module, l0 int64, l1 int64) int64 {
	e := m.StepsLeft
	a := m.M
	var l, f, c, r, b, w, x, n, y, s, z, A, h, j, B, i int64
	var o, t, d, C, D, u, p, k, v, g, E, F, q int64
	var G, H, I int32
	l = m.G0
	f = 16
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(l-f) >= 1073741824 || !guarded && uint64(l-f)|(m.MemSize.Load()-uint64(l-f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l-f)+8)) = c
	if guarded && uint64(c+f) >= 1073741824 || !guarded && uint64(c+f)|(m.MemSize.Load()-uint64(c+f+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(c+f)))
	if guarded {
		if uint64(r) >= 1073741824 {
			panic(oob{})
		}
	}
	b = r
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b)))
	if w != 0 {
		goto g
	}
c:
	if !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(b+32)))
	if guarded && uint64(n) >= 1073741824 || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(n)))
	if y&2147418113 == 1717960705 {
		goto h
	}
	s = b + 56
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(c)))
	A = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if uint64(s) < uint64(z+A<<3) {
		b = s
		goto f
	}
a:
	k = c + 112
i:
	v = 4
	if guarded && uint64(k) >= 1073741824 || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(k)))
	if g == 0 {
		q = v
		goto d
	}
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(g)))
	if E&126976 != 8192 {
		q = v
		goto d
	}
	if !guarded && uint64(g+16)|(m.MemSize.Load()-uint64(g+16+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(g+16)))
	q = F
d:
	m.StepsLeft = e
	return q
e:
	k = d - 16
	goto i
b:
	if !guarded && uint64(c+104)|(m.MemSize.Load()-uint64(c+104+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(c+104)))
	if C == d {
		goto a
	}
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(d)))
	u = 5
	if D&u != u {
		goto e
	}
	if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(d+8)))
	if guarded && uint64(p) >= 1073741824 || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+2)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint64(p)+1)))
	if I&1 == 0 {
		goto e
	}
	goto a
h:
	o = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if guarded && uint64(o+8) >= 1073741824 || !guarded && uint64(o+8)|(m.MemSize.Load()-uint64(o+8+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(o+8)))
	if t == 0 {
		goto a
	}
	d = t
	goto b
j:
	if !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(b+32)))
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if G&2 != 0 {
		d = h
		goto b
	}
	j = h
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if guarded && uint64(j-8) >= 1073741824 || !guarded && uint64(j-8)|(m.MemSize.Load()-uint64(j-8+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(j-8)))
	i = B & -4
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if H&2 == 0 {
		j = i
		goto k
	}
	d = i
	goto b
g:
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if x != 0 {
		goto j
	}
	goto c
	goto c
}
func Fn5535(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, b, d int64
	a = 32
	if guarded && uint64(l0+a) >= 1073741824 || !guarded && uint64(l0+a)|(m.MemSize.Load()-uint64(l0+a+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+a)))
	if guarded && uint64(b+a) >= 1073741824 || !guarded && uint64(b+a)|(m.MemSize.Load()-uint64(b+a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b+a)))
	return d
}
func Fn5558(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, b int64
	var d int32
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+32)))
	if guarded && uint64(a+82) >= 1073741824 || !guarded && uint64(a+82)|(m.MemSize.Load()-uint64(a+82+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint64(a+82))))
	if d != 0 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn5565(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, d, b int64
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+32)))
	if guarded && uint64(a+24) >= 1073741824 || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a+24)))
	b = 1
	return d<<(uint(b)%64) | b
}
func Fn5572(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var a, b, e, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l1)))
	if guarded && uint64(a+32) >= 1073741824 || !guarded && uint64(a+32)|(m.MemSize.Load()-uint64(a+32+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(a+32)))
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(b+16)))
	d = 1
	return e<<(uint(d)%64) | d
}
func Fn5577(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var b, a, c, e int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(l1)))
	a = 32
	if guarded && uint64(b+a) >= 1073741824 || !guarded && uint64(b+a)|(m.MemSize.Load()-uint64(b+a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+a)))
	if guarded && uint64(c+a) >= 1073741824 || !guarded && uint64(c+a)|(m.MemSize.Load()-uint64(c+a+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(c+a)))
	return e
}
func Fn5644(m *base.Module, l0 int64) int64 {
	return 88
}
func Fn5748(m *base.Module, l0 int64) int64 {
	d := m.M
	var b int32
	var a, e, c int64
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(d, uint64(l0+16)))
	if b&512 != 0 {
		a = 32
	} else {
		a = 40
	}
	if b&6 != 0 {
		if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(d, uint64(l0+8)))
		c = e + a
	} else {
		c = a
	}
	return c
}
func Fn5749(m *base.Module, l0 int64) {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var e, c, q, l, r, f, o, g, j, s, d, n, t, u, h, b int64
	var k, v, w, p int64
	var x, y, z int32
	e = l0 + 24
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(e)))
	if c == 4 {
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&7 != 0 {
		goto c
	}
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(c)))
	if q&31 == 5 {
		goto b
	}
c:
	l = 0
	r = m.G0
	f = r - 16
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[1]))
	if o == l {
		goto g
	}
	d = o
h:
	if d != 0 {
		goto i
	}
d:
	n = d
e:
	m.StepsLeft = i - 1
	t = Fn4772(m, n)
	a = m.M
	i = m.StepsLeft
	h = t
j:
	b = *(*int64)(unsafe.Add(a, uint64(e)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if y == 0 {
		goto f
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(k+48) >= 1073741824 || !guarded && uint64(k+48)|(m.MemSize.Load()-uint64(k+48+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(k+48)))
	if v == h {
		goto f
	}
	if guarded && uint64(h+28) >= 1073741824 || !guarded && uint64(h+28)|(m.MemSize.Load()-uint64(h+28+1)) >= 1<<48 {
		panic(oob{})
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint64(h+28))))
	if z&128 == 0 {
		goto a
	}
f:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b)))
	if w&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if p == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = p
a:
	m.G0 = f + 16
b:
	m.StepsLeft = i
	return
k:
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(d+592)))
	h = u
	goto j
g:
	g = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = g
	if g == 0 {
		n = l
		goto e
	}
	if guarded && uint64(g+48) >= 1073741824 || !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(g+48)))
	if j == 0 {
		n = l
		goto e
	}
	if guarded && uint64(j+24) >= 1073741824 || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(j+24)))
	d = s
	goto h
i:
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	if x == 0 {
		goto k
	}
	goto d
	goto d
}
func Fn5750(m *base.Module, l0 int64) int64 {
	a := m.M
	var b, c, d int64
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	if b != 0 {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(a, uint64(l0)))
		d = *(*int64)(unsafe.Add(a, uint64(l0+8)))
		base.MemoryCopy64(m, c, d, b)
	} else {
	}
	return 0
}
func Fn5783(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	if guarded && uint64(l2+l1<<32>>29) >= 1073741824 || !guarded && uint64(l2+l1<<32>>29)|(m.MemSize.Load()-uint64(l2+l1<<32>>29+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2+l1<<32>>29))) = l0
	return 0
}
func Fn5836(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var c, d, b int32
	if guarded && uint64(l0+4) >= 1073741824 || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l0+4)))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(a, uint64(l1)))
	if c == d {
		if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l1+8))) = l0
		b = 2
	} else {
		b = 1
	}
	return b
}
func Fn5846(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	a := m.M
	var b int64
	var c, d, e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b&-2+28) >= 1073741824 || !guarded && uint64(b&-2+28)|(m.MemSize.Load()-uint64(b&-2+28+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(b&-2+28)))
	if guarded && uint64(l2+8) >= 1073741824 || !guarded && uint64(l2+8)|(m.MemSize.Load()-uint64(l2+8+4)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(a, uint64(l2+8)))
	if !guarded && uint64(l2+12)|(m.MemSize.Load()-uint64(l2+12+4)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int32)(unsafe.Add(a, uint64(l2+12)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = base.I64_extend_i32_s(c - (d + e))
	return 0
}
func Fn5903(m *base.Module, l0 int64) int64 {
	c := m.M
	var d, a, j, g, f, e, b, k, h, i int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0)))
	if d == 0 {
		f = 0
	} else {
		if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
			panic(oob{})
		}
		a = int64(*(*uint8)(unsafe.Add(c, uint64(d))))
		if 5 <= uint64(a) {
			if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
				panic(oob{})
			}
			j = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
			g = j << 3
		} else {
			g = 0
		}
		f = g + int64(24)<<(uint(a)%64) + 40
	}
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0+16)))
	if e != 0 {
		if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
			panic(oob{})
		}
		b = int64(*(*uint8)(unsafe.Add(c, uint64(e))))
		if 5 <= uint64(b) {
			if guarded && uint64(b<<4+27909880) >= 1073741824 || !guarded && uint64(b<<4+27909880)|(m.MemSize.Load()-uint64(b<<4+27909880+8)) >= 1<<48 {
				panic(oob{})
			}
			k = *(*int64)(unsafe.Add(c, uint64(b<<4+27909880)))
			h = k << 3
		} else {
			h = 0
		}
		i = h + int64(24)<<(uint(b)%64) + 40 + f
	} else {
		i = f
	}
	return i
}
func Fn5939(m *base.Module, l0 int64) int64 {
	return 136
}
func Fn5996(m *base.Module) int32 {
	b := m.M
	var a int32
	if !guarded && m.MemSize.Load() < uint64(_consts[189]) {
		panic(oob{})
	}
	a = int32(*(*uint16)(unsafe.Add(b, _consts[190])))
	return base.I32_extend16_s(a<<8) >> 14
}
func Fn6009(m *base.Module, l0 int64) int64 {
	c := m.M
	var d, a, e, g, b, h, f int64
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+8)))
	if guarded && uint64(d+32) >= 1073741824 || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(d+32)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(a)))
	if a == 0 {
		goto a
	}
	if a&7 != 0 {
		goto a
	}
	if e&31 == 5 {
		f = a
		goto b
	}
a:
	if e&8192 != 0 {
		goto c
	}
	if !guarded && uint64(a+32)|(m.MemSize.Load()-uint64(a+32+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(a+32)))
	b = g
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(b)))
	f = h
b:
	return f
c:
	b = a + 16
	goto d
}
func Fn6013(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, d, b int64
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+8)))
	if guarded && uint64(a+48) >= 1073741824 || !guarded && uint64(a+48)|(m.MemSize.Load()-uint64(a+48+4)) >= 1<<48 {
		panic(oob{})
	}
	d = int64(*(*int32)(unsafe.Add(c, uint64(a+48))))
	b = 1
	return d<<(uint(b)%64) | b
}
func Fn6014(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a, d int64
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+8)))
	if guarded && uint64(b+112) >= 1073741824 || !guarded && uint64(b+112)|(m.MemSize.Load()-uint64(b+112+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(b+112)))
	if a == 0 {
		return 0
	}
	if guarded && uint64(a+16) >= 1073741824 || !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a+16)))
	return d
}
func Fn6031(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int64
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&7 != 0 {
				} else {
					if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
						panic(oob{})
					}
					e = *(*int64)(unsafe.Add(d, uint64(a)))
					if e&389151 != 307226 {
					} else {
						if !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
							panic(oob{})
						}
						*(*int64)(unsafe.Add(d, uint64(a+24))) = 5022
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
func Fn6032(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, n, o, p, l, q int32
	var c, d, r, e, f, g, h, i, j, s int64
	k = 0
	n = m.G1
	o = m.G1
	if o == 2 {
		goto b
	}
	l = k
c:
	if base.B2i32(n == k)|base.B2i32(l == 0) != 0 {
		goto d
	}
a:
	m.StepsLeft = b
	return
e:
	g = m.G2
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(g)))
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h))) = 0
	i = m.G2
	j = m.G2
	if guarded && uint64(j) >= 1073741824 || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = s + 4
	m.StepsLeft = b
	return
b:
	c = m.G2
	d = m.G2
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = r - 4
	e = m.G2
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(a, uint64(f)))
	l = p
	goto c
d:
	m.StepsLeft = b - 1
	Fn4879(m, 3491, 0)
	a = m.M
	b = m.StepsLeft
	q = m.G1
	if q == 1 {
		goto e
	}
	goto a
	goto a
}
func Fn6033(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	b := m.StepsLeft
	d := m.M
	var a, e, c int64
	if l0 != l1 {
		a = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if a == 0 {
			} else {
				if a&7 != 0 {
				} else {
					if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
						panic(oob{})
					}
					e = *(*int64)(unsafe.Add(d, uint64(a)))
					if e&651295 != 569370 {
					} else {
						if !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
							panic(oob{})
						}
						*(*int64)(unsafe.Add(d, uint64(a+24))) = 5022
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
func Fn6078(m *base.Module, l0 int64) int64 {
	b := m.M
	var e, a, f, g, c int64
	var h, d, i int32
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, _consts[1]))
	if e == 0 {
		a = *(*int64)(unsafe.Add(b, _consts[76]))
		if guarded && uint64(a+296) >= 1073741824 || !guarded && uint64(a+296)|(m.MemSize.Load()-uint64(a+296+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(b, uint64(a+296)))
		if guarded && uint64(a+72) >= 1073741824 || !guarded && uint64(a+72)|(m.MemSize.Load()-uint64(a+72+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(b, uint64(a+72)))
		if f != g {
		} else {
		}
		c = a + 80
		h = *(*int32)(unsafe.Add(b, uint64(c)))
		d = h - 1
		*(*int32)(unsafe.Add(b, uint64(c))) = d
		if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, uint64(l0+24))) = d
		i = *(*int32)(unsafe.Add(b, uint64(c)))
		if i == 0 {
			*(*int64)(unsafe.Add(b, uint64(a+72))) = 0
		} else {
		}
	} else {
	}
	return 4
}
func Fn6087(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32 {
	return 0
}
func Fn6089(m *base.Module, l0 int32) {
	d := m.M
	var f int32
	var g, e, a, b, c int64
	f = l0
	g = m.G0
	e = 16
	a = g - e
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+48)))
	if guarded && uint64(c+440) >= 1073741824 || !guarded && uint64(c+440)|(m.MemSize.Load()-uint64(c+440+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(d, uint64(c+440))) = uint8(f)
	m.G0 = a + e
	return
}
func Fn6135(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, d, c, e int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(b, uint64(l0))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(a<<4+27909880)))
		c = d << 3
	} else {
		c = 0
	}
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	return c + int64(24)<<(uint(a)%64) + 40 + e<<5
}
func Fn6213(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var b int64
	b = 0
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = b
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = b
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+24))) = -1
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = base.I64_extend_i32_u(l1<<8) & 32512
	return
}
func Fn6219(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var j, d, k, i, e, h, f, l, c, n, g, o int64
	var p int32
	m.StepsLeft = a - 1
	Fn6220(m, l0)
	b = m.M
	a = m.StepsLeft
	j = m.G0
	d = j - 16
	m.G0 = d
	if l0 == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(b, _consts[76]))
	if k != 0 {
		goto c
	}
	m.StepsLeft = a - 1
	Fn10237(m, l0)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = a
	return
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, _consts[1]))
	if i == 0 {
		goto d
	}
	c = i
e:
	if c == 0 {
		g = c
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[4]))
	if p != 0 {
		g = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(c+592)))
	m.StepsLeft = a - 1
	Fn4860(m, n, l0)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	o = Fn4772(m, g)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4860(m, o, l0)
	b = m.M
	a = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = e
	h = 0
	if e == h {
		g = h
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+48)))
	if f == 0 {
		g = h
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, uint64(f+24)))
	c = l
	goto e
}
func Fn6221(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	var b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = b&-32513 | base.I64_extend_i32_u(l1<<8)&32512
	return
}
func Fn6234(m *base.Module, l0 int64) int64 {
	e := m.StepsLeft
	c := m.M
	var i, j, d, n, f, o, p, k, a, q, r, s int64
	var l, v, g, w, t, x, b, h, u int32
	if base.I32_wrap_i64(l0&1) != 0 {
		goto d
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(l0)))
	if i&16384 == 0 {
		goto e
	}
	g = 1
	n = i & 16744448
	if n == 0 {
		b = g
		goto a
	}
	f = l0 + 16
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(c, uint64(f)))
	if w == 0 {
		goto f
	}
	h = 0
b:
	u = h
g:
	if u != 0 {
		goto h
	}
	s = 0
i:
	m.StepsLeft = e
	return s
d:
	u = base.B2i32(l0 == 1)
	goto g
a:
	h = b
	goto b
c:
	a = k<<2 + p - 4
	q = k
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(c, uint64(a)))
	if x != 0 {
		goto k
	}
	r = q - 1
	if r != 0 {
		a = a - 4
		q = r
		goto j
	}
	b = t
	goto a
f:
	if n == 32768 {
		b = g
		goto a
	}
	o = int64(uint64(i)>>15) & 511
	if o == 0 {
		b = g
		goto a
	}
	p = f
	k = o
	t = g
	goto c
l:
	if j != 1 {
		p = d
		k = j
		t = l
		goto c
	}
	b = l
	goto a
e:
	l = 1
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(l0+16)))
	if j == 0 {
		b = l
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+24)))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(c, uint64(d)))
	if v == 0 {
		goto l
	}
	h = 0
	goto b
k:
	h = 0
	goto b
h:
	s = 20
	goto i
}
func Fn6247(m *base.Module, l0 float64, l1 float64) int64 {
	var a int64
	if base.F64_ne(l0, l0)|base.F64_ne(l1, l1) != 0 {
		return 4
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
		a = 4
	}
	return a
}
func Fn6288(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, e, g, h, a, f, d int64
	var i int32
	if base.I32_wrap_i64(l0&1) != 0 {
		goto b
	}
	b = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0)))
	if e&16384 == b {
		goto c
	}
	if e&16744448 == 0 {
		d = b
		goto a
	}
	a = l0 + 16
d:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(a))))
	if i&1 != 0 {
		goto e
	}
	f = b
f:
	d = f
a:
	return d
b:
	return l0 << 62 >> 63 & 20
c:
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l0+16)))
	if g == 0 {
		d = b
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(l0+24)))
	a = h
	goto d
e:
	f = 20
	goto f
}
func Fn6325(m *base.Module, l0 int64, l1 int64) int64 {
	var a int64
	if l0 == l1 {
		a = 1
	} else {
		a = 4
	}
	return a
}
func Fn6373(m *base.Module, l0 int64) int64 {
	d := m.M
	var c, a float64
	var b int64
	if l0&3 == 2 {
		if l0 == -9223372036854775806 {
			a = float64(0)
		} else {
			a = base.F64_reinterpret_i64(base.I64_rotl(l0>>63+2|l0&-4, int64(61)))
		}
	} else {
		if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*float64)(unsafe.Add(d, uint64(l0+16)))
		a = c
	}
	if base.F64_ne(a, a) != 0 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn6385(m *base.Module, l0 int64) float64 {
	c := m.M
	var b, a float64
	if l0&3 == 2 {
		goto a
	}
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*float64)(unsafe.Add(c, uint64(l0+16)))
	a = b
b:
	return a
a:
	if l0 == -9223372036854775806 {
		a = float64(0)
		goto b
	}
	return base.F64_reinterpret_i64(base.I64_rotl(l0>>63+2|l0&-4, int64(61)))
}
func Fn6390(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var c, d, e, g, h, a, f int64
	var i int32
	if base.I32_wrap_i64(l1&1) != 0 {
		goto b
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l1)))
	if e&16384 == 0 {
		goto c
	}
	if e&16744448 == 0 {
		goto a
	}
	a = l1 + 16
d:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if i&1 != 0 {
		f = 0
		goto e
	}
a:
	f = 20
e:
	return f
b:
	c = 0
	if l1&2 == c {
		goto f
	}
	d = c
g:
	return d
f:
	d = 20
	goto g
c:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(b, uint64(l1+16)))
	if g == 0 {
		goto a
	}
	if !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(l1+24)))
	a = h
	goto d
}
func Fn6391(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var b, e, g, h, a, f, d int64
	var i int32
	if base.I32_wrap_i64(l1&1) != 0 {
		goto b
	}
	b = 0
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l1)))
	if e&16384 == b {
		goto c
	}
	if e&16744448 == 0 {
		d = b
		goto a
	}
	a = l1 + 16
d:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(a))))
	if i&1 != 0 {
		goto e
	}
	f = b
f:
	d = f
a:
	return d
b:
	return l1 << 62 >> 63 & 20
c:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l1+16)))
	if g == 0 {
		d = b
		goto a
	}
	if !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(l1+24)))
	a = h
	goto d
e:
	f = 20
	goto f
}
func Fn6395(m *base.Module, l0 int64, l1 int64) int64 {
	e := m.StepsLeft
	c := m.M
	var i, j, d, n, f, o, p, k, a, q, r, s int64
	var l, v, g, w, t, x, b, h, u int32
	if base.I32_wrap_i64(l1&1) != 0 {
		goto d
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(l1)))
	if i&16384 == 0 {
		goto e
	}
	g = 1
	n = i & 16744448
	if n == 0 {
		b = g
		goto a
	}
	f = l1 + 16
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(c, uint64(f)))
	if w == 0 {
		goto f
	}
	h = 0
b:
	u = h
g:
	if u != 0 {
		goto h
	}
	s = 0
i:
	m.StepsLeft = e
	return s
d:
	u = base.B2i32(l1 == 1)
	goto g
a:
	h = b
	goto b
c:
	a = k<<2 + p - 4
	q = k
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int32)(unsafe.Add(c, uint64(a)))
	if x != 0 {
		goto k
	}
	r = q - 1
	if r != 0 {
		a = a - 4
		q = r
		goto j
	}
	b = t
	goto a
f:
	if n == 32768 {
		b = g
		goto a
	}
	o = int64(uint64(i)>>15) & 511
	if o == 0 {
		b = g
		goto a
	}
	p = f
	k = o
	t = g
	goto c
l:
	if j != 1 {
		p = d
		k = j
		t = l
		goto c
	}
	b = l
	goto a
e:
	l = 1
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, uint64(l1+16)))
	if j == 0 {
		b = l
		goto a
	}
	if !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1+24)))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(c, uint64(d)))
	if v == 0 {
		goto l
	}
	h = 0
	goto b
k:
	h = 0
	goto b
h:
	s = 20
	goto i
}
func Fn6402(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var c, a float64
	var b int64
	if l1&3 == 2 {
		if l1 == -9223372036854775806 {
			a = float64(0)
		} else {
			a = base.F64_reinterpret_i64(base.I64_rotl(l1>>63+2|l1&-4, int64(61)))
		}
	} else {
		if guarded && uint64(l1+16) >= 1073741824 || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*float64)(unsafe.Add(d, uint64(l1+16)))
		a = c
	}
	if base.F64_eq(a, float64(0)) != 0 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn6403(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var c, a float64
	var b int64
	if l1&3 == 2 {
		if l1 == -9223372036854775806 {
			a = float64(0)
		} else {
			a = base.F64_reinterpret_i64(base.I64_rotl(l1>>63+2|l1&-4, int64(61)))
		}
	} else {
		if guarded && uint64(l1+16) >= 1073741824 || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*float64)(unsafe.Add(d, uint64(l1+16)))
		a = c
	}
	if base.F64_gt(a, float64(0)) != 0 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn6404(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var c, a float64
	var b int64
	if l1&3 == 2 {
		if l1 == -9223372036854775806 {
			a = float64(0)
		} else {
			a = base.F64_reinterpret_i64(base.I64_rotl(l1>>63+2|l1&-4, int64(61)))
		}
	} else {
		if guarded && uint64(l1+16) >= 1073741824 || !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*float64)(unsafe.Add(d, uint64(l1+16)))
		a = c
	}
	if base.F64_lt(a, float64(0)) != 0 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn6405(m *base.Module, l0 int64) int64 {
	a := m.M
	if l0 == 0 {
	} else {
		if l0&7 != 0 {
		} else {
			if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(l0+8))) = 0
		}
	}
	return l0
}
func Fn6408(m *base.Module, l0 int64, l1 int64) int64 {
	var a int64
	if l0 == l1 {
		a = 20
	} else {
		a = 0
	}
	return a
}
func Fn6409(m *base.Module, l0 int64) int64 {
	var a, b int64
	a = 0
	if l0&-5 == a {
		b = 20
	} else {
		b = a
	}
	return b
}
func Fn6410(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	var a, b int64
	a = 0
	if l2&-5 == a {
		b = 20
	} else {
		b = a
	}
	return b
}
func Fn6412(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	d := m.M
	var f, g int32
	var c, a, e int64
	if l0 == 0 {
		m.StepsLeft = b
		return 0
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint16)(unsafe.Add(d, uint64(l0))))
	if f&8220 != 0 {
		c = l0
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			if guarded && uint64(c+32) >= 1073741824 || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
				panic(oob{})
			}
			a = *(*int64)(unsafe.Add(d, uint64(c+32)))
			if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
				panic(oob{})
			}
			g = int32(*(*uint16)(unsafe.Add(d, uint64(a))))
			if g&8220 != 0 {
				c = a
				continue
			}
			break
			break
		}
		e = a
	} else {
		e = l0
	}
	m.StepsLeft = b
	return e
}
func Fn6425(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return 3
}
func Fn6434(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, c, b int64
	a = 0
	if l0 == a {
		goto a
	}
	if l0&7 != 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l0)))
	if c&2048 == 0 {
		b = a
		goto b
	}
a:
	b = 20
b:
	return b
}
func Fn6435(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[191]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[192]))
	return a
}
func Fn6436(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[193]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[191]))
	return a
}
func Fn6437(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[194]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[193]))
	return a
}
func Fn6444(m *base.Module, l0 int64) int64 {
	c := m.M
	var e, f, b, g, d int64
	var a int32
	e = 4
	if !guarded && m.MemSize.Load() < uint64(_consts[195]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, _consts[196]))
	if l0 == f {
		d = e
	} else {
		if guarded && uint64(l0+152) >= 1073741824 || !guarded && uint64(l0+152)|(m.MemSize.Load()-uint64(l0+152+2)) >= 1<<48 {
			panic(oob{})
		}
		a = int32(*(*uint16)(unsafe.Add(c, uint64(l0+152))))
		if a == 0 {
			d = e
		} else {
			if guarded && uint64(l0+96) >= 1073741824 || !guarded && uint64(l0+96)|(m.MemSize.Load()-uint64(l0+96+8)) >= 1<<48 {
				panic(oob{})
			}
			b = *(*int64)(unsafe.Add(c, uint64(l0+96)))
			if guarded && uint64(b+base.I64_extend_i32_u(a)&65535<<3-8) >= 1073741824 || !guarded && uint64(b+base.I64_extend_i32_u(a)&65535<<3-8)|(m.MemSize.Load()-uint64(b+base.I64_extend_i32_u(a)&65535<<3-8+8)) >= 1<<48 {
				panic(oob{})
			}
			g = *(*int64)(unsafe.Add(c, uint64(b+base.I64_extend_i32_u(a)&65535<<3-8)))
			d = g
		}
	}
	return d
}
func Fn6493(m *base.Module, l0 int64, l1 int64) int64 {
	var a, b int64
	a = 0
	if l1&-5 == a {
		b = a
	} else {
		b = 20
	}
	return b
}
func Fn6494(m *base.Module, l0 int64) int64 {
	return 20
}
func Fn6512(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)))
	if b&8223 == 8194 {
		a = 20
	} else {
		a = 0
	}
	return a
}
func Fn6516(m *base.Module, l0 int64, l1 int64) int64 {
	return 20
}
func Fn6517(m *base.Module, l0 int64, l1 int64) int64 {
	var a, b int64
	a = 0
	if l1&-5 == a {
		b = 20
	} else {
		b = a
	}
	return b
}
func Fn6523(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var a, c, b int64
	if l1 == 0 {
		goto a
	}
	a = 0
	if l1&7 != a {
		goto a
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l1)))
	if c&2048 == 0 {
		b = a
		goto b
	}
a:
	b = 20
b:
	return b
}
func Fn6544(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	return a << 3
}
func Fn6559(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, s, e, t, q, f, o, i, u, c, v, l, w, x, g, y int64
	var r, h, p, j, z, d, A, n, B int64
	var C, D int32
	if l0 != 0 {
		goto e
	}
f:
	m.StepsLeft = b
	return
e:
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(l0+24)))
	s = m.G0
	e = s - 16
	m.G0 = e
	if k == 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, _consts[76]))
	if t != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10237(m, k)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 16
	x = m.G0
	g = x - 16
	m.G0 = g
	if l0 == 0 {
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, _consts[76]))
	if y != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn10237(m, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = g + 16
	goto f
g:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, _consts[1]))
	if q == 0 {
		goto i
	}
	c = q
j:
	if c == 0 {
		l = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if C != 0 {
		l = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, v, k)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	w = Fn4772(m, l)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, w, k)
	a = m.M
	b = m.StepsLeft
	goto c
i:
	f = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	o = 0
	if f == o {
		l = o
		goto a
	}
	if guarded && uint64(f+48) >= 1073741824 || !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(f+48)))
	if i == 0 {
		l = o
		goto a
	}
	if guarded && uint64(i+24) >= 1073741824 || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(i+24)))
	c = u
	goto j
h:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, _consts[1]))
	if r == 0 {
		goto k
	}
	d = r
l:
	if d == 0 {
		n = d
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D != 0 {
		n = d
		goto b
	}
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(d+592)))
	m.StepsLeft = b - 1
	Fn4860(m, A, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	B = Fn4772(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, B, l0)
	a = m.M
	b = m.StepsLeft
	goto d
k:
	h = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = h
	p = 0
	if h == p {
		n = p
		goto b
	}
	if guarded && uint64(h+48) >= 1073741824 || !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if j == 0 {
		n = p
		goto b
	}
	if guarded && uint64(j+24) >= 1073741824 || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(j+24)))
	d = z
	goto l
}
func Fn6719(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+256) >= 1073741824 || !guarded && uint64(l0+256)|(m.MemSize.Load()-uint64(l0+256+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+256)))
	return a
}
func Fn6720(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+408) >= 1073741824 || !guarded && uint64(l0+408)|(m.MemSize.Load()-uint64(l0+408+2)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint16)(unsafe.Add(b, uint64(l0+408))))
	return int32(uint32(a)>>7) & 1
}
func Fn6760(m *base.Module, l0 int64) int64 {
	c := m.M
	var d int32
	var e, a, b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if uint32(d) <= 1 {
		if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(c, uint64(l0+16)))
		if e == l0+40 {
			a = 64
		} else {
			a = 32
		}
		b = a
	} else {
		b = 16
	}
	return b
}
func Fn6762(m *base.Module, l0 int64) int64 {
	c := m.StepsLeft
	e := m.M
	var d, h, i, a, f, g, b int64
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	if l0&7 != 0 {
		b = d
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(e, uint64(l0)))
	if h&31 != 12 {
		b = d
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(e, uint64(l0+24)))
	a = i & -2
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a == 27898576 {
		b = 20
		goto a
	}
	f = 0
	if guarded && uint64(a+104) >= 1073741824 || !guarded && uint64(a+104)|(m.MemSize.Load()-uint64(a+104+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(e, uint64(a+104)))
	if g != f {
		a = g
		goto b
	}
	b = f
a:
	m.StepsLeft = c
	return b
}
func Fn6765(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, e, a, d int64
	var f, g int32
	b = l0 + 32
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint64(l0+24))))
	if f&1 != 0 {
		a = b
	} else {
		if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(c, uint64(b)))
		a = e
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(c, uint64(a)+1)))
	if g&2 != 0 {
		d = 20
	} else {
		d = 0
	}
	return d
}
func Fn6769(m *base.Module, l0 int64) int32 {
	return base.B2i32(uint64(l0-3904) < 144)
}
func Fn6794(m *base.Module, l0 int64) int64 {
	c := m.StepsLeft
	e := m.M
	var d, h, i, a, f, g, b int64
	d = 0
	if l0 == d {
		b = d
		goto a
	}
	if l0&7 != 0 {
		b = d
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(e, uint64(l0)))
	if h&31 != 12 {
		b = d
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(e, uint64(l0+24)))
	a = i & -2
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a == 27898832 {
		b = 20
		goto a
	}
	f = 0
	if guarded && uint64(a+104) >= 1073741824 || !guarded && uint64(a+104)|(m.MemSize.Load()-uint64(a+104+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(e, uint64(a+104)))
	if g != f {
		a = g
		goto b
	}
	b = f
a:
	m.StepsLeft = c
	return b
}
func Fn6811(m *base.Module, l0 int64) int64 {
	b := m.M
	var c, d, a int64
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	if c == 3867 {
		if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(l0+24)))
		a = d
	} else {
		a = 0
	}
	return a
}
func Fn6881(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	c := m.M
	var d, h, f, a, i, e, j int64
	var k, g int32
	d = l0 + 32
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(c, uint64(l0+24))))
	if k&1 == 0 {
		if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
			panic(oob{})
		}
		h = *(*int64)(unsafe.Add(c, uint64(d)))
		f = h
	} else {
		f = d
	}
	a = f
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
			panic(oob{})
		}
		g = int32(*(*uint8)(unsafe.Add(c, uint64(a))))
		if g != 3 {
			break
		}
		if !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(c, uint64(a+8)))
		if guarded && uint64(e+32) >= 1073741824 || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int64)(unsafe.Add(c, uint64(e+32)))
		a = j
		continue
		break
	}
	if g == 2 {
		m.StepsLeft = b
		return 36
	}
	if !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(a+8)))
	m.StepsLeft = b
	return i
}
func Fn6886(m *base.Module, l0 int64) int64 {
	return 32
}
func Fn6893(m *base.Module) {
	d := m.M
	var f, e, a, b, c int64
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+48)))
	if guarded && uint64(c+216) >= 1073741824 || !guarded && uint64(c+216)|(m.MemSize.Load()-uint64(c+216+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(c+216))) = 4
	m.G0 = a + e
	return
}
func Fn6895(m *base.Module, l0 int64) int64 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 58
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+32))) = -1
	return 0
}
func Fn6907(m *base.Module, l0 int64, l1 int64) int32 {
	h := m.StepsLeft
	b := m.M
	var e, c, o, d, a, k, l, p, i, f int64
	var q, g, r, s, j, t, w, n, x, u, v int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0)))
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	if c == 0 {
		goto b
	}
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+1)) >= 1<<48 {
		panic(oob{})
	}
	q = int32(*(*uint8)(unsafe.Add(b, uint64(e))))
	if q == 0 {
		goto c
	}
	o = 1
	if guarded {
		if uint64(l1) >= 1073741824 {
			panic(oob{})
		}
	}
	d = e + o
	a = l1
	k = c - o
	g = q
d:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	r = int32(*(*uint8)(unsafe.Add(b, uint64(a))))
	if g != r {
		i = a
		j = g
		goto a
	}
	if r == 0 {
		i = a
		j = g
		goto a
	}
	if k == 0 {
		i = a
		j = g
		goto a
	}
	l = 1
	p = a + l
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint64(d))))
	if s != 0 {
		d = d + l
		a = p
		k = k - l
		g = s
		goto d
	}
	i = p
	j = 0
a:
	f = i
	t = j
e:
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint64(f))))
	n = t - w
f:
	if n != 0 {
		goto g
	}
	if guarded && uint64(c+l1) >= 1073741824 || !guarded && uint64(c+l1)|(m.MemSize.Load()-uint64(c+l1+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint64(c+l1))))
	if x != 0 {
		goto h
	}
	u = 0
i:
	v = u
j:
	m.StepsLeft = h
	return v
b:
	n = 0
	goto f
c:
	f = l1
	t = 0
	goto e
g:
	v = n
	goto j
h:
	u = -1
	goto i
}
func Fn6917(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l1)))
	return b - c
}
func Fn6918(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int32)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(a, uint64(l0)))
	return b - c
}
func Fn6925(m *base.Module, l0 int64, l1 int64) int64 {
	d := m.M
	var f, e, a, b, c, g int64
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+48)))
	if guarded && uint64(c+216) >= 1073741824 || !guarded && uint64(c+216)|(m.MemSize.Load()-uint64(c+216+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(c+216)))
	m.G0 = a + e
	return g
}
func Fn6926(m *base.Module, l0 int64, l1 int64) int64 {
	e := m.M
	var a, b, c int32
	var d int64
	if !guarded && m.MemSize.Load() < uint64(_consts[197]) {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(e, _consts[198]))
	if a == 0 {
		b = 42
		*(*int32)(unsafe.Add(e, _consts[198])) = b
		c = b
	} else {
		c = a
	}
	d = 1
	return base.I64_extend_i32_s(c)<<(uint(d)%64) | d
}
func Fn6934(m *base.Module, l0 int64) int64 {
	d := m.M
	var f, e, a, b, c, g int64
	f = m.G0
	e = 16
	a = f - e
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(b+48)))
	if guarded && uint64(c+216) >= 1073741824 || !guarded && uint64(c+216)|(m.MemSize.Load()-uint64(c+216+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(c+216)))
	m.G0 = a + e
	return g
}
func Fn6957(m *base.Module, l0 int64) int64 {
	e := m.M
	var a, b, c int32
	var d int64
	if !guarded && m.MemSize.Load() < uint64(_consts[197]) {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(e, _consts[198]))
	if a == 0 {
		b = 42
		*(*int32)(unsafe.Add(e, _consts[198])) = b
		c = b
	} else {
		c = a
	}
	d = 1
	return base.I64_extend_i32_s(c)<<(uint(d)%64) | d
}
func Fn6959(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[199]) {
		panic(oob{})
	}
	b = int64(*(*uint32)(unsafe.Add(c, _consts[200])))
	a = 1
	return b<<(uint(a)%64) | a
}
func Fn6960(m *base.Module, l0 int64) int64 {
	b := m.M
	var f, c, g, h, d, i int32
	var j, e, a, k int64
	if !guarded && m.MemSize.Load() < uint64(_consts[201]) {
		panic(oob{})
	}
	f = *(*int32)(unsafe.Add(b, _consts[202]))
	if f < 0 {
		goto c
	}
	i = f
d:
	k = 1
	return base.I64_extend_i32_s(i)<<(uint(k)%64) | k
c:
	if guarded && uint64(base.I64_extend_i32_u(int32(3))<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(int32(3))<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(3))<<1+int64(_consts[203]))) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint16)(unsafe.Add(b, uint64(base.I64_extend_i32_u(int32(3))<<1)+uint64(_consts[204]))))
	if c != 0 {
		goto e
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, _consts[140])) = 28
	a = -1
a:
	h = base.I32_wrap_i64(a)
	if h < 0 {
		goto f
	}
	d = h
g:
	*(*int32)(unsafe.Add(b, _consts[202])) = d
	i = d
	goto d
e:
	j = base.I64_extend16_s(base.I64_extend_i32_u(c))
	g = base.I32_extend16_s(c)
	if -1 <= g {
		e = j
		goto b
	}
	switch g&255 - 1 {
	case 0:
		e = 200809
		goto b
	case 1:
		goto h
	default:
	case 3:
		goto i
	case 5, 6:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	}
	e = j
b:
	a = e
	goto a
k:
	a = 0
	goto a
j:
	a = 1
	goto a
l:
	a = 2147483647
	goto a
i:
	a = 65536
	goto a
h:
	a = 131072
	goto a
f:
	d = 65536
	goto g
}
func Fn6971(m *base.Module, l0 int64) int64 {
	return 176
}
func Fn6985(m *base.Module, l0 int64) int32 {
	c := m.StepsLeft
	e := m.M
	var d, f, b int32
	var h, i, a, g int64
	d = 0
	if l0 == 0 {
		b = d
		goto a
	}
	if l0&7 != 0 {
		b = d
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(e, uint64(l0)))
	if h&31 != 12 {
		b = d
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(e, uint64(l0+24)))
	a = i & -2
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	f = base.B2i32(a == 27899640)
	if a == 27899640 {
		b = f
		goto a
	}
	if guarded && uint64(a+104) >= 1073741824 || !guarded && uint64(a+104)|(m.MemSize.Load()-uint64(a+104+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(e, uint64(a+104)))
	if g != 0 {
		a = g
		goto b
	}
	b = f
a:
	m.StepsLeft = c
	return b
}
func Fn7000(m *base.Module) int32 {
	d := m.M
	var h, g, c, e, a, b, i, f, j int64
	h = m.G0
	g = 16
	c = h - g
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, _consts[2]))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(c)+8)) = e
	a = 48
	if guarded && uint64(e+a) >= 1073741824 || !guarded && uint64(e+a)|(m.MemSize.Load()-uint64(e+a+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(e+a)))
	if guarded && uint64(b+24) >= 1073741824 || !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(d, uint64(b+24)))
	if !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(b+32)))
	if guarded && uint64(f+a) >= 1073741824 || !guarded && uint64(f+a)|(m.MemSize.Load()-uint64(f+a+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(d, uint64(f+a)))
	m.G0 = c + g
	return base.B2i32(j == i)
}
func Fn7002(m *base.Module, l0 int64) {
	b := m.M
	var a int64
	var c int32
	a = l0 + 300
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a)))
	*(*int32)(unsafe.Add(b, uint64(a))) = c + 1
	return
}
func Fn7003(m *base.Module, l0 int64) {
	b := m.M
	var a int64
	var c int32
	a = l0 + 300
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a)))
	*(*int32)(unsafe.Add(b, uint64(a))) = c - 1
	return
}
func Fn7013(m *base.Module, l0 int64) int64 {
	return l0 + 40
}
func Fn7079(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var a, b, d int64
	if guarded && uint64(l0+48) >= 1073741824 || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+48)))
	if guarded && uint64(a+24) >= 1073741824 || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(a+24)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b)))
	return d
}
func Fn7080(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var a, d, b int64
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, _consts[76]))
	if guarded && uint64(a+40) >= 1073741824 || !guarded && uint64(a+40)|(m.MemSize.Load()-uint64(a+40+4)) >= 1<<48 {
		panic(oob{})
	}
	d = int64(*(*uint32)(unsafe.Add(c, uint64(a+40))))
	b = 1
	return d<<(uint(b)%64) | b
}
func Fn7083(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l1+32) >= 1073741824 || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1+32)))
	if guarded && uint64(a+456) >= 1073741824 || !guarded && uint64(a+456)|(m.MemSize.Load()-uint64(a+456+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+456)))
	return c
}
func Fn7084(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l1+32) >= 1073741824 || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1+32)))
	if guarded && uint64(a+464) >= 1073741824 || !guarded && uint64(a+464)|(m.MemSize.Load()-uint64(a+464+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+464)))
	return c
}
func Fn7085(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var a, b int64
	var d int32
	if guarded && uint64(l1+32) >= 1073741824 || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l1+32)))
	if guarded && uint64(a+472) >= 1073741824 || !guarded && uint64(a+472)|(m.MemSize.Load()-uint64(a+472+4)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(c, uint64(a+472)))
	if d == 3 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn7094(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var a, b, d int64
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, _consts[76]))
	if guarded && uint64(a+48) >= 1073741824 || !guarded && uint64(a+48)|(m.MemSize.Load()-uint64(a+48+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(a+48)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b)))
	return d
}
func Fn7095(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.M
	var d, a, g, e, b, h, f int64
	d = 0
	if guarded && uint64(l0+48) >= 1073741824 || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+48)))
	if a != d {
		if guarded && uint64(a+24) >= 1073741824 || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
			panic(oob{})
		}
		g = *(*int64)(unsafe.Add(c, uint64(a+24)))
		e = g
	} else {
		e = d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, _consts[76]))
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(b+48)))
	if e == h {
		f = 20
	} else {
		f = d
	}
	return f
}
func Fn7097(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l1+32) >= 1073741824 || !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1+32)))
	if guarded && uint64(a+120) >= 1073741824 || !guarded && uint64(a+120)|(m.MemSize.Load()-uint64(a+120+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+120)))
	return c
}
func Fn7116(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	c := m.M
	var d, e, a, f, g, h, i int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l1)))
	if d == 0 {
		h = 0
	} else {
		e = 0
		a = d
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			f = e + 48
			if guarded && uint64(a+24) >= 1073741824 || !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
				panic(oob{})
			}
			g = *(*int64)(unsafe.Add(c, uint64(a+24)))
			if g != 0 {
				e = f
				a = g
				continue
			}
			break
			break
		}
		h = f
	}
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(c, uint64(l2)))
	*(*int64)(unsafe.Add(c, uint64(l2))) = h + i + 24
	m.StepsLeft = b
	return 0
}
func Fn7120(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a, e, d int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)))
	if b == 0 {
		return 8
	}
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(b))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
		d = e << 3
	} else {
		d = 0
	}
	return d + int64(24)<<(uint(a)%64) + 48
}
func Fn7142(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[181]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[182]))
	return a + l0
}
func Fn7169(m *base.Module, l0 int64, l1 int64, l2 int64) {
	c := m.StepsLeft
	a := m.M
	var b, p, r, s, t, d, q, E, e, j, k, l int64
	var u, F, v, w, i, x, y, z, A, B, C, G, H, I, g, h int32
	var J, V, W, n, K, L, X, D, N, O, P, Q, f, Y, o, R int32
	var S, Z, T, U int32
	b = l0 + 8
	u = base.I32_wrap_i64(l2)
	F = 19650218
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b))) = F
	if guarded {
		if uint64(l0)+12 >= 1073741824 {
			panic(oob{})
		}
	}
	w = F
	x = 4
	r = 0
	t = 1
	v = w
	i = x
	p = r
	s = t
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		d = b + p
		y = 30
		z = 1812433253
		A = i + (int32(uint32(v)>>(uint(y)%32))^v)*z - 3
		if !guarded && uint64(d+4)|(m.MemSize.Load()-uint64(d+4+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(d+4))) = A
		B = i + (int32(uint32(A)>>(uint(y)%32))^A)*z - 2
		if !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(d+8))) = B
		C = i + (int32(uint32(B)>>(uint(y)%32))^B)*z - 1
		if !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(d+12))) = C
		if base.B2i32(p == 2480) == 0 {
			q = 16
			G = (int32(uint32(C)>>30) ^ C) * 1812433253
			if !guarded && uint64(d+q)|(m.MemSize.Load()-uint64(d+q+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(a, uint64(d+q))) = i + G
			w = G + base.I32_wrap_i64(s+3)
			x = i + 4
			r = p + q
			t = s + 4
			v = w
			i = x
			p = r
			s = t
			continue
		}
		break
		break
	}
	if !guarded && uint64(l0+2512)|(m.MemSize.Load()-uint64(l0+2512+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+2512))) = 1
	E = l0 + 2504
	*(*int64)(unsafe.Add(a, uint64(E))) = E
	H = 624
	if u <= H {
		I = H
	} else {
		I = u
	}
	g = 0
	h = 1
	J = I
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		e = 2
		j = b + base.I64_extend_i32_s(h)<<(uint(e)%64)
		if guarded && uint64(l1+base.I64_extend_i32_s(g)<<(uint(e)%64)) >= 1073741824 || !guarded && uint64(l1+base.I64_extend_i32_s(g)<<(uint(e)%64))|(m.MemSize.Load()-uint64(l1+base.I64_extend_i32_s(g)<<(uint(e)%64)+4)) >= 1<<48 {
			panic(oob{})
		}
		V = *(*int32)(unsafe.Add(a, uint64(l1+base.I64_extend_i32_s(g)<<(uint(e)%64))))
		if guarded && uint64(j) >= 1073741824 || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
			panic(oob{})
		}
		W = *(*int32)(unsafe.Add(a, uint64(j)))
		n = 1
		if guarded && uint64(b+base.I64_extend_i32_s(h-n)<<(uint(e)%64)) >= 1073741824 || !guarded && uint64(b+base.I64_extend_i32_s(h-n)<<(uint(e)%64))|(m.MemSize.Load()-uint64(b+base.I64_extend_i32_s(h-n)<<(uint(e)%64)+4)) >= 1<<48 {
			panic(oob{})
		}
		K = *(*int32)(unsafe.Add(a, uint64(b+base.I64_extend_i32_s(h-n)<<(uint(e)%64))))
		*(*int32)(unsafe.Add(a, uint64(j))) = V + g + (W ^ (int32(uint32(K)>>30)^K)*1664525)
		L = h + n
		if 624 <= L {
			X = *(*int32)(unsafe.Add(a, uint64(l0+2500)))
			*(*int32)(unsafe.Add(a, uint64(b))) = X
			D = 1
		} else {
			D = L
		}
		N = g + 1
		if N < u {
			O = N
		} else {
			O = 0
		}
		P = J - 1
		if P != 0 {
			g = O
			h = D
			J = P
			continue
		}
		break
		break
	}
	Q = -623
	f = D
	for {
		c--
		if c < 0 {
			c = base.StepsOut(m, c)
		}
		k = 2
		l = b + base.I64_extend_i32_s(f)<<(uint(k)%64)
		if guarded && uint64(l) >= 1073741824 || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+4)) >= 1<<48 {
			panic(oob{})
		}
		Y = *(*int32)(unsafe.Add(a, uint64(l)))
		o = 1
		if guarded && uint64(b+base.I64_extend_i32_s(f-o)<<(uint(k)%64)) >= 1073741824 || !guarded && uint64(b+base.I64_extend_i32_s(f-o)<<(uint(k)%64))|(m.MemSize.Load()-uint64(b+base.I64_extend_i32_s(f-o)<<(uint(k)%64)+4)) >= 1<<48 {
			panic(oob{})
		}
		R = *(*int32)(unsafe.Add(a, uint64(b+base.I64_extend_i32_s(f-o)<<(uint(k)%64))))
		*(*int32)(unsafe.Add(a, uint64(l))) = Y ^ (int32(uint32(R)>>30)^R)*1566083941 - f
		S = f + o
		if 624 <= S {
			Z = *(*int32)(unsafe.Add(a, uint64(l0+2500)))
			*(*int32)(unsafe.Add(a, uint64(b))) = Z
			T = 1
		} else {
			T = S
		}
		U = Q + 1
		if U != 0 {
			Q = U
			f = T
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(a, uint64(b))) = -2147483648
	m.StepsLeft = c
	return
}
func Fn7171(m *base.Module, l0 int64) int32 {
	f := m.StepsLeft
	a := m.M
	var d, g, K, c, j, s, b, k, i, e, h int64
	var L, t, N, u, p, O, l, v, P, q, w, x, y, Q, z, n int32
	var o, A, B, r, C, R, D, S, E, F, G, H, I, J int32
	d = l0 + 8
	g = l0 + 2512
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+4)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int32)(unsafe.Add(a, uint64(g)))
	t = L - 1
	*(*int32)(unsafe.Add(a, uint64(g))) = t
	if 0 < t {
		if guarded && uint64(l0+2504) >= 1073741824 || !guarded && uint64(l0+2504)|(m.MemSize.Load()-uint64(l0+2504+8)) >= 1<<48 {
			panic(oob{})
		}
		K = *(*int64)(unsafe.Add(a, uint64(l0+2504)))
		h = K
	} else {
		*(*int32)(unsafe.Add(a, uint64(g))) = 624
		if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
			panic(oob{})
		}
		N = *(*int32)(unsafe.Add(a, uint64(d)))
		if guarded {
			if uint64(d)+1588 >= 1073741824 {
				panic(oob{})
			}
			if uint64(d)+4 >= 1073741824 {
				panic(oob{})
			}
			if uint64(d) >= 1073741824 {
				panic(oob{})
			}
		}
		c = d
		u = N
		p = -226
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			if !guarded && uint64(c+1588)|(m.MemSize.Load()-uint64(c+1588+4)) >= 1<<48 {
				panic(oob{})
			}
			O = *(*int32)(unsafe.Add(a, uint64(c+1588)))
			j = c + 4
			if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+4)) >= 1<<48 {
				panic(oob{})
			}
			l = *(*int32)(unsafe.Add(a, uint64(j)))
			v = 1
			if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(a, uint64(c))) = O ^ (0-l&v)&-1727483681 ^ int32(uint32(l&2147483646|u&-2147483648)>>(uint(v)%32))
			if p != 0 {
				if !guarded && uint64(c+1592)|(m.MemSize.Load()-uint64(c+1592+4)) >= 1<<48 {
					panic(oob{})
				}
				P = *(*int32)(unsafe.Add(a, uint64(c+1592)))
				s = c + 8
				q = *(*int32)(unsafe.Add(a, uint64(s)))
				w = 1
				*(*int32)(unsafe.Add(a, uint64(j))) = P ^ (0-q&w)&-1727483681 ^ int32(uint32(q&2147483646|l&-2147483648)>>(uint(w)%32))
				c = s
				u = q
				p = p + 2
				continue
			}
			break
			break
		}
		if guarded {
			if uint64(c+12)+uint64(_consts[205]) >= 1073741824 {
				panic(oob{})
			}
			if uint64(c+12) >= 1073741824 {
				panic(oob{})
			}
			if uint64(c+12)+uint64(_consts[206]) >= 1073741824 {
				panic(oob{})
			}
		}
		b = c + 12
		x = l
		y = -396
		for {
			f--
			if f < 0 {
				f = base.StepsOut(m, f)
			}
			k = b - 4
			if !guarded && uint64(b-912)|(m.MemSize.Load()-uint64(b-912+4)) >= 1<<48 {
				panic(oob{})
			}
			Q = *(*int32)(unsafe.Add(a, uint64(b-912)))
			z = 0
			if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
				panic(oob{})
			}
			n = *(*int32)(unsafe.Add(a, uint64(b)))
			o = 1
			A = -1727483681
			B = 2147483646
			if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
				panic(oob{})
			}
			r = *(*int32)(unsafe.Add(a, uint64(k)))
			C = -2147483648
			*(*int32)(unsafe.Add(a, uint64(k))) = Q ^ (z-n&o)&A ^ int32(uint32(n&B|r&C)>>(uint(o)%32))
			i = 8
			if guarded && uint64(b-916) >= 1073741824 || !guarded && uint64(b-916)|(m.MemSize.Load()-uint64(b-916+4)) >= 1<<48 {
				panic(oob{})
			}
			R = *(*int32)(unsafe.Add(a, uint64(b-916)))
			if guarded && uint64(b-i) >= 1073741824 || !guarded && uint64(b-i)|(m.MemSize.Load()-uint64(b-i+4)) >= 1<<48 {
				panic(oob{})
			}
			*(*int32)(unsafe.Add(a, uint64(b-i))) = R ^ (z-r&o)&A ^ int32(uint32(r&B|x&C)>>(uint(o)%32))
			e = b + i
			D = y + 2
			if D != 0 {
				b = e
				x = n
				y = D
				continue
			}
			break
			break
		}
		if guarded && uint64(e-916) >= 1073741824 || !guarded && uint64(e-916)|(m.MemSize.Load()-uint64(e-916+4)) >= 1<<48 {
			panic(oob{})
		}
		S = *(*int32)(unsafe.Add(a, uint64(e-916)))
		E = *(*int32)(unsafe.Add(a, uint64(d)))
		F = 1
		if guarded && uint64(e-8) >= 1073741824 || !guarded && uint64(e-8)|(m.MemSize.Load()-uint64(e-8+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(e-8))) = S ^ (0-E&F)&-1727483681 ^ int32(uint32(E&2147483646|n&-2147483648)>>(uint(F)%32))
		h = d
	}
	if guarded && uint64(l0+2504) >= 1073741824 || !guarded && uint64(l0+2504)|(m.MemSize.Load()-uint64(l0+2504+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+2504))) = h + 4
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+4)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int32)(unsafe.Add(a, uint64(h)))
	H = int32(uint32(G)>>11) ^ G
	I = H<<7&-1658038656 ^ H
	J = I<<15&-272236544 ^ I
	m.StepsLeft = f
	return int32(uint32(J)>>18) ^ J
}
func Fn7173(m *base.Module, l0 int64) int64 {
	return 2520
}
func Fn7206(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, c, b int64
	a = 0
	if l0 == a {
		b = a
	} else {
		if l0&7 != 0 {
			b = a
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
				panic(oob{})
			}
			c = *(*int64)(unsafe.Add(d, uint64(l0)))
			b = c << 32 >> 63 & 20
		}
	}
	return b
}
func Fn7279(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, b int64
	var e, c int32
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(l0+16)))
	if base.I32_wrap_i64(a&1) != 0 {
		c = base.B2i32(1 < a)
	} else {
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
			panic(oob{})
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint64(a)+1)))
		c = int32(uint32(e&32) >> 5)
	}
	if c != 0 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn7280(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, b int64
	var e, c int32
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(l0+16)))
	if base.I32_wrap_i64(a&1) != 0 {
		c = base.I32_wrap_i64(int64(uint64(a) >> 63))
	} else {
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+2)) >= 1<<48 {
			panic(oob{})
		}
		e = int32(*(*uint8)(unsafe.Add(d, uint64(a)+1)))
		c = base.B2i32(e&32 == 0)
	}
	if c != 0 {
		b = 20
	} else {
		b = 0
	}
	return b
}
func Fn7297(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.StepsLeft
	g := m.M
	var b, c, h, e, f, i, a int64
	var k, l, j int32
	b = l0
	c = l1
	h = l2
a:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if h == 0 {
		goto b
	}
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*uint8)(unsafe.Add(g, uint64(c))))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int64(*(*uint8)(unsafe.Add(g, uint64(b))))
	i = 1
	a = 27901312
	if guarded && uint64(f+a) >= 1073741824 || !guarded && uint64(f+a)|(m.MemSize.Load()-uint64(f+a+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*int8)(unsafe.Add(g, uint64(f+a))))
	if guarded && uint64(e+a) >= 1073741824 || !guarded && uint64(e+a)|(m.MemSize.Load()-uint64(e+a+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*int8)(unsafe.Add(g, uint64(e+a))))
	j = k - l
	if j == 0 {
		b = b + i
		c = c + i
		h = h - i
		goto a
	}
	m.StepsLeft = d
	return j
b:
	m.StepsLeft = d
	return 0
}
func Fn7307(m *base.Module, l0 int64) {
	b := m.StepsLeft
	d := m.M
	var g, a, e, c, f int64
	if l0 == 0 {
		goto a
	}
	if l0&7 != 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(l0)))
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
	c = *(*int64)(unsafe.Add(d, uint64(l0)))
	if a == c {
		goto c
	}
	f = c
d:
	*(*int64)(unsafe.Add(d, uint64(l0))) = f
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
func Fn7308(m *base.Module, l0 int64) {
	a := m.M
	var b int64
	if l0 == 0 {
	} else {
		if l0&7 != 0 {
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
				panic(oob{})
			}
			b = *(*int64)(unsafe.Add(a, uint64(l0)))
			*(*int64)(unsafe.Add(a, uint64(l0))) = b & -4097
		}
	}
	return
}
func Fn7373(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a int64
	if l0 == 0 {
		goto a
	}
	if l0&7 != 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)))
	if b&65536 != 0 {
		a = 20
		goto b
	}
a:
	a = 0
b:
	return a
}
func Fn7419(m *base.Module, l0 int64, l1 int64) int32 {
	e := m.M
	var a, b int64
	var c, d int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(e, uint64(l0)))
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(e, uint64(l1)))
	if 0 < a-b {
		c = 1
	} else {
		c = -1
	}
	if a != b {
		d = c
	} else {
		d = 0
	}
	return d
}
func Fn7420(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	var e int32
	c = l1
	if c == 0 {
		goto a
	}
	m.StepsLeft = a - 1
	d = Fn10236(m, c)
	b = m.M
	a = m.StepsLeft
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0))) = d
	if d == 0 {
		m.StepsLeft = a
		return -5
	}
b:
	e = 0
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(b, uint64(l0+8))) = e
	if !guarded && uint64(l0+12)|(m.MemSize.Load()-uint64(l0+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(b, uint64(l0+12))) = uint32(c)
	m.StepsLeft = a
	return e
a:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0))) = 0
	goto b
}
func Fn7425(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if l0 == 0 {
		return 0
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*int32)(unsafe.Add(b, uint64(l0))))
	return a<<4 + 24
}
func Fn7474(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, e, d int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if uint32((b-65)&255) < 26 {
		goto a
	}
	if 25 < uint32((b-97)&255) {
		d = 0
		goto b
	}
	c = -32
c:
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l3))) = 4294967297
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if !guarded && uint64(l3+8)|(m.MemSize.Load()-uint64(l3+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l3+8))) = c + e
	d = 1
b:
	return d
a:
	c = 32
	goto c
}
func Fn7477(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32 {
	return -2
}
func Fn7478(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32 {
	a := m.M
	var b, c, d int64
	var e int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(c+27902048) >= 1073741824 || !guarded && uint64(c+27902048)|(m.MemSize.Load()-uint64(c+27902048+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(c+27902048))))
	if guarded && uint64(l3) >= 1073741824 || !guarded && uint64(l3)|(m.MemSize.Load()-uint64(l3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l3))) = uint8(e)
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(l1))) = d + 1
	return 1
}
func Fn7479(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	return 1
}
func Fn7480(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0))))
	return a
}
func Fn7481(m *base.Module, l0 int32, l1 int64) int32 {
	var a int32
	if 255 < uint32(l0) {
		a = -400
	} else {
		a = 1
	}
	return a
}
func Fn7482(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	c := m.M
	var a, b int32
	a = l0
	if uint32(a) <= 255 {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(c, uint64(l1))) = uint8(a)
		b = 1
	} else {
		b = -400
	}
	return b
}
func Fn7483(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	return l1
}
func Fn7484(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.M
	var b, a int32
	if uint32(l0) <= 127 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1+27902560) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1+27902560)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+27902560+2)) >= 1<<48 {
			panic(oob{})
		}
		b = int32(*(*uint16)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<1+27902560))))
		a = int32(uint32(b)>>(uint(l1)%32)) & 1
	} else {
		a = 0
	}
	return a
}
func Fn7485(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn7486(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn7497(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d int32
	var e, f, c int64
	if l0 != 0 {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int32)(unsafe.Add(b, uint64(l0)))
		if 0 < d {
			if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
				panic(oob{})
			}
			e = *(*int64)(unsafe.Add(b, uint64(l0+8)))
			m.StepsLeft = a - 1
			Fn10237(m, e)
			b = m.M
			a = m.StepsLeft
			if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
				panic(oob{})
			}
			f = *(*int64)(unsafe.Add(b, uint64(l0+16)))
			m.StepsLeft = a - 1
			Fn10237(m, f)
			b = m.M
			a = m.StepsLeft
		} else {
		}
		c = 0
		if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(l0)+16)) = c
		*(*int64)(unsafe.Add(b, uint64(l0)+8)) = c
		*(*int64)(unsafe.Add(b, uint64(l0))) = c
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7503(m *base.Module, l0 int64, l1 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var j, k, d, z, p, g, J, A, K, B, C, D, l, E, F, G int64
	var n, H, s, b, c int64
	var L, o, t, f, N, O, u, v, w, h, x, P, q, y, i, Q int32
	var r, I int32
	_ = P
	if guarded && uint64(l0+120) >= 1073741824 || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	if j != 0 {
		goto b
	}
	if !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l0+128)))
	z = l1 + 1
	o = 0
	p = z >> 16
	if guarded && uint64(d+24) >= 1073741824 || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(d+24)))
	if g != 0 {
		goto c
	}
d:
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(d)))
	K = *(*int64)(unsafe.Add(a, uint64(d+8)))
	B = K - 1
	C = p * -7046029254386353131
	D = B & (int64(uint64(C)>>32) ^ C)
	l = A + D*24
	if guarded && uint64(l) >= 1073741824 || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(l)))
	if E < 0 {
		r = o
		goto a
	}
	if p != E {
		goto e
	}
	s = l
f:
	*(*int64)(unsafe.Add(a, uint64(d+24))) = s
	b = s
g:
	t = base.I32_wrap_i64(z)
	f = t & 65535
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if guarded && uint64(b+12) >= 1073741824 || !guarded && uint64(b+12)|(m.MemSize.Load()-uint64(b+12+4)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int32)(unsafe.Add(a, uint64(b+12)))
	if N == -1 {
		goto h
	}
	if guarded && uint64(b+8) >= 1073741824 || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(a, uint64(b+8)))
	if 0 < u {
		goto i
	}
	i = o
j:
	if u <= i {
		r = o
		goto a
	}
	if guarded && uint64(c+base.I64_extend_i32_s(i)<<1) >= 1073741824 || !guarded && uint64(c+base.I64_extend_i32_s(i)<<1)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_s(i)<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint64(c+base.I64_extend_i32_s(i)<<1))))
	r = base.B2i32(Q == t&65535)
a:
	I = r
k:
	m.StepsLeft = e
	return I
b:
	k = l1 + 1
	if guarded && uint64(j+k>>3) >= 1073741824 || !guarded && uint64(j+k>>3)|(m.MemSize.Load()-uint64(j+k>>3+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(j+k>>3))))
	m.StepsLeft = e
	return int32(uint32(L)>>(uint(base.I32_wrap_i64(k)&7)%32)) & 1
c:
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(g)))
	if J == p {
		b = g
		goto g
	}
	goto d
e:
	F = D
l:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	G = (F + 1) & B
	n = A + G*24
	if guarded && uint64(n) >= 1073741824 || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(n)))
	if H < 0 {
		r = o
		goto a
	}
	if p != H {
		F = G
		goto l
	}
	s = n
	goto f
h:
	if guarded && uint64(c+base.I64_extend_i32_u(int32(uint32(f)>>3))) >= 1073741824 || !guarded && uint64(c+base.I64_extend_i32_u(int32(uint32(f)>>3)))|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(int32(uint32(f)>>3))+1)) >= 1<<48 {
		panic(oob{})
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(int32(uint32(f)>>3))))))
	I = int32(uint32(O)>>(uint(t&7)%32)) & 1
	goto k
i:
	v = o
	w = u
m:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	h = base.I32_div_s(v+w, int32(2))
	if guarded && uint64(c+base.I64_extend_i32_s(h)<<1) >= 1073741824 || !guarded && uint64(c+base.I64_extend_i32_s(h)<<1)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_s(h)<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint64(c+base.I64_extend_i32_s(h)<<1))))
	P = base.B2i32(uint32(x) < uint32(f))
	if uint32(x) < uint32(f) {
		goto n
	}
	q = v
o:
	if uint32(x) < uint32(f) {
		goto p
	}
	y = h
q:
	if q < y {
		v = q
		w = y
		goto m
	}
	i = q
	goto j
n:
	q = h + 1
	goto o
p:
	y = w
	goto q
}
func Fn7514(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c, d int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l1)))
	m.StepsLeft = a - 1
	Fn10237(m, c)
	b = m.M
	a = m.StepsLeft
	if !guarded && uint64(l1+32)|(m.MemSize.Load()-uint64(l1+32+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(l1+32)))
	m.StepsLeft = a - 1
	Fn10237(m, d)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10237(m, l0)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn10237(m, l1)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 2
}
func Fn7517(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0+88) >= 1073741824 || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+88)))
	if a == 0 {
		return 0
	}
	if guarded && uint64(a+16) >= 1073741824 || !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a+16)))
	return c
}
func Fn7523(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if l0 != 0 {
		if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(b, uint64(l0)))
		m.StepsLeft = a - 1
		Fn10237(m, c)
		b = m.M
		a = m.StepsLeft
		m.StepsLeft = a - 1
		Fn10237(m, l0)
		b = m.M
		a = m.StepsLeft
	} else {
	}
	m.StepsLeft = a
	return
}
func Fn7524(m *base.Module, l0 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var a int64
	m.StepsLeft = b - 1
	a = Fn10236(m, 56)
	c = m.M
	b = m.StepsLeft
	if a != 0 {
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(c, uint64(a))) = 8
		if !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(a+16))) = 0
		*(*int64)(unsafe.Add(c, uint64(a+8))) = l0
	} else {
	}
	m.StepsLeft = b
	return a
}
func Fn7525(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d := m.M
	var a, e, c, f int64
	m.StepsLeft = b - 1
	a = Fn10236(m, 56)
	d = m.M
	b = m.StepsLeft
	if a == 0 {
	} else {
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(d, uint64(a))) = 8
		e = 0
		if !guarded && uint64(a+16)|(m.MemSize.Load()-uint64(a+16+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(d, uint64(a+16))) = e
		*(*int64)(unsafe.Add(d, uint64(a+8))) = l1
		if l0 == e {
		} else {
			c = l0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				if guarded && uint64(c+16) >= 1073741824 || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
					panic(oob{})
				}
				f = *(*int64)(unsafe.Add(d, uint64(c+16)))
				if f != 0 {
					c = f
					continue
				}
				break
				break
			}
			*(*int64)(unsafe.Add(d, uint64(c+16))) = a
		}
	}
	m.StepsLeft = b
	return a
}
func Fn7529(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, s, t, e, A, h, f, n, u, j, g, v, B, C, p, k int64
	var o, l, D, c, q, E, w, i, F, G, H, I, J int64
	var x, y, K, L, N, O, r, z, P int32
	m.StepsLeft = b - 1
	d = Fn10236(m, 56)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto f
	}
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d))) = 0
	s = 0
	if !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+24))) = s
	t = d + 32
	*(*int64)(unsafe.Add(a, uint64(d+16))) = t
	*(*int64)(unsafe.Add(a, uint64(d+8))) = t
	e = l1 - l0
	if s < e {
		goto g
	}
h:
	r = 0
c:
	if r == 0 {
		goto i
	}
	if d == 0 {
		goto d
	}
	c = d
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, uint64(c)))
	if 2 <= uint32(z-8) {
		goto k
	}
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(c+8)))
	m.StepsLeft = b - 1
	Fn7522(m, E)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(c+16)))
	m.StepsLeft = b - 1
	Fn10237(m, c)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		c = w
		goto j
	}
d:
	m.StepsLeft = b
	return 0
f:
	m.StepsLeft = b
	return 0
g:
	x = *(*int32)(unsafe.Add(a, uint64(d+28)))
	y = 0
	A = *(*int64)(unsafe.Add(a, uint64(d+16)))
	h = *(*int64)(unsafe.Add(a, uint64(d+8)))
	f = A - h
	n = f + e
	if base.B2i32(x <= y)&base.B2i32(n < 24) == y {
		goto l
	}
	k = h + f
	if e != 0 {
		goto m
	}
n:
	N = 0
	if guarded && uint64(e+k) >= 1073741824 || !guarded && uint64(e+k)|(m.MemSize.Load()-uint64(e+k+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+k))) = uint8(N)
e:
	D = *(*int64)(unsafe.Add(a, uint64(d+8)))
	*(*int64)(unsafe.Add(a, uint64(d+16))) = D + f + e
	goto h
b:
	l = o + f
	if e != 0 {
		goto o
	}
p:
	O = 0
	if guarded && uint64(e+l) >= 1073741824 || !guarded && uint64(e+l)|(m.MemSize.Load()-uint64(e+l+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+l))) = uint8(O)
	*(*uint32)(unsafe.Add(a, uint64(d+28))) = uint32(u)
	*(*int64)(unsafe.Add(a, uint64(d+8))) = o
	goto e
l:
	u = n + 16
	if u <= base.I64_extend_i32_s(x) {
		goto q
	}
	if d+32 == h {
		goto r
	}
	v = n + 17
	if h != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	C = Fn10236(m, v)
	a = m.M
	b = m.StepsLeft
	p = C
t:
	if p != 0 {
		o = p
		goto b
	}
	r = -5
	goto c
q:
	j = h + f
	if e != 0 {
		goto u
	}
v:
	K = 0
	if guarded && uint64(e+j) >= 1073741824 || !guarded && uint64(e+j)|(m.MemSize.Load()-uint64(e+j+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+j))) = uint8(K)
	goto e
u:
	base.MemoryCopy64(m, j, l0, e)
	goto v
r:
	m.StepsLeft = b - 1
	g = Fn10236(m, n+17)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto w
	}
	if f <= 0 {
		o = g
		goto b
	}
	if f != 0 {
		goto x
	}
y:
	L = 0
	if guarded && uint64(g+f) >= 1073741824 || !guarded && uint64(g+f)|(m.MemSize.Load()-uint64(g+f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g+f))) = uint8(L)
	o = g
	goto b
w:
	r = -5
	goto c
x:
	base.MemoryCopy64(m, g, h, f)
	goto y
s:
	m.StepsLeft = b - 1
	B = Fn10239(m, h, v)
	a = m.M
	b = m.StepsLeft
	p = B
	goto t
m:
	base.MemoryCopy64(m, k, l0, e)
	goto n
o:
	base.MemoryCopy64(m, l, l0, e)
	goto p
i:
	m.StepsLeft = b
	return d
a:
	m.StepsLeft = b - 1
	Fn10237(m, c)
	a = m.M
	b = m.StepsLeft
	goto d
z:
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(c+8)))
	m.StepsLeft = b - 1
	Fn7522(m, J)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	if !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(c+40)))
	m.StepsLeft = b - 1
	Fn10237(m, I)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	if !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(c+24)))
	m.StepsLeft = b - 1
	Fn7522(m, H)
	a = m.M
	b = m.StepsLeft
	goto a
C:
	if !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(c+8)))
	m.StepsLeft = b - 1
	Fn7522(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	if !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(c+40)))
	if i == 0 {
		goto a
	}
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(i)))
	m.StepsLeft = b - 1
	Fn10237(m, F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10237(m, i)
	a = m.M
	b = m.StepsLeft
	goto a
k:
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
	if !guarded && uint64(c+28)|(m.MemSize.Load()-uint64(c+28+4)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int32)(unsafe.Add(a, uint64(c+28)))
	if P == 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if q == 0 {
		goto a
	}
	if q == c+32 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10237(m, q)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn7534(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.M
	if guarded && uint64(l0 - -64) >= 1073741824 || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0 - -64))) = l2
	if guarded && uint64(l0+56) >= 1073741824 || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = l1
	return
}
func Fn7543(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var a int64
	m.StepsLeft = c - 1
	a = Fn10236(m, 56)
	b = m.M
	c = m.StepsLeft
	if a != 0 {
		if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a))) = 6
		if !guarded && uint64(a+24)|(m.MemSize.Load()-uint64(a+24+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(a+24))) = 0
		*(*int64)(unsafe.Add(b, uint64(a+8))) = 1
		if !guarded && uint64(a+52)|(m.MemSize.Load()-uint64(a+52+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, uint64(a+52))) = 0
		*(*int32)(unsafe.Add(b, uint64(a+20))) = -1
		if l1 != 0 {
			*(*int32)(unsafe.Add(b, uint64(a+4))) = 1024
		} else {
		}
		*(*int32)(unsafe.Add(b, uint64(a+16))) = l0
	} else {
	}
	m.StepsLeft = c
	return a
}
func Fn7569(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var e, f, c, g, d, h, a, i int64
	e = m.G0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, _consts[1]))
	if f != 0 {
		a = f
	} else {
		c = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(e-16) >= 1073741824 || !guarded && uint64(e-16)|(m.MemSize.Load()-uint64(e-16+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(e-16)+8)) = c
		g = 0
		if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(c+48)))
		if d == g {
			a = g
		} else {
			if guarded && uint64(d+24) >= 1073741824 || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(b, uint64(d+24)))
			a = h
		}
	}
	if guarded && uint64(a+560) >= 1073741824 || !guarded && uint64(a+560)|(m.MemSize.Load()-uint64(a+560+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(a+560)))
	return i
}
func Fn7570(m *base.Module, l0 int64, l1 int64, l2 int64) {
	b := m.M
	var e, f, c, g, d, i, a, h int64
	e = m.G0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, _consts[1]))
	if f != 0 {
		a = f
	} else {
		c = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(e-16) >= 1073741824 || !guarded && uint64(e-16)|(m.MemSize.Load()-uint64(e-16+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(e-16)+8)) = c
		g = 0
		if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(c+48)))
		if d == g {
			a = g
		} else {
			if guarded && uint64(d+24) >= 1073741824 || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
				panic(oob{})
			}
			i = *(*int64)(unsafe.Add(b, uint64(d+24)))
			a = i
		}
	}
	if l0&-5 == 0 {
		h = l0
	} else {
		h = 20
	}
	if guarded && uint64(a+560) >= 1073741824 || !guarded && uint64(a+560)|(m.MemSize.Load()-uint64(a+560+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+560))) = h
	return
}
func Fn7571(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var e, f, c, g, d, j, a, h, i int64
	e = m.G0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, _consts[1]))
	if f != 0 {
		a = f
		goto a
	}
	c = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(e-16) >= 1073741824 || !guarded && uint64(e-16)|(m.MemSize.Load()-uint64(e-16+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(e-16)+8)) = c
	g = 0
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(b, uint64(c+48)))
	if d == g {
		a = g
		goto a
	}
	if guarded && uint64(d+24) >= 1073741824 || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, uint64(d+24)))
	a = j
a:
	if guarded && uint64(a+560) >= 1073741824 || !guarded && uint64(a+560)|(m.MemSize.Load()-uint64(a+560+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(a+560)))
	if 20 < uint64(h) {
		goto b
	}
	switch base.I32_wrap_i64(h) - 1 {
	case 0, 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b
	case 3:
		i = 1
		goto c
	case 19:
		goto d
	default:
	}
	return 3
c:
	return i
b:
	i = 4
	goto c
d:
	return 5
}
func Fn7572(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var e, f, c, g, d, h, a, i int64
	e = m.G0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, _consts[1]))
	if f != 0 {
		a = f
	} else {
		c = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(e-16) >= 1073741824 || !guarded && uint64(e-16)|(m.MemSize.Load()-uint64(e-16+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(e-16)+8)) = c
		g = 0
		if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(c+48)))
		if d == g {
			a = g
		} else {
			if guarded && uint64(d+24) >= 1073741824 || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(b, uint64(d+24)))
			a = h
		}
	}
	if guarded && uint64(a+568) >= 1073741824 || !guarded && uint64(a+568)|(m.MemSize.Load()-uint64(a+568+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(b, uint64(a+568)))
	return i
}
func Fn7573(m *base.Module, l0 int64, l1 int64, l2 int64) {
	b := m.M
	var e, f, c, g, d, h, a int64
	e = m.G0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, _consts[1]))
	if f != 0 {
		a = f
	} else {
		c = *(*int64)(unsafe.Add(b, _consts[2]))
		if guarded && uint64(e-16) >= 1073741824 || !guarded && uint64(e-16)|(m.MemSize.Load()-uint64(e-16+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(e-16)+8)) = c
		g = 0
		if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(c+48)))
		if d == g {
			a = g
		} else {
			if guarded && uint64(d+24) >= 1073741824 || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(b, uint64(d+24)))
			a = h
		}
	}
	if guarded && uint64(a+568) >= 1073741824 || !guarded && uint64(a+568)|(m.MemSize.Load()-uint64(a+568+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+568))) = l0
	return
}
func Fn7575(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[76]))
	if guarded && uint64(a+1000) >= 1073741824 || !guarded && uint64(a+1000)|(m.MemSize.Load()-uint64(a+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+1000)))
	return c
}
func Fn7623(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a int64
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+4)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*int32)(unsafe.Add(c, uint64(l0+8))))
	a = 1
	return b<<(uint(a)%64) | a
}
func Fn7625(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = -3750763034362895579
	return
}
func Fn7627(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, b, c int64
	a = 1
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(d, uint64(l0)))
	if uint64(b) <= uint64(a) {
		c = a
	} else {
		c = b
	}
	return c
}
func Fn7633(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn6220(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4863(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn7642(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	a = 4
	if guarded && uint64(l0+408) >= 1073741824 || !guarded && uint64(l0+408)|(m.MemSize.Load()-uint64(l0+408+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+408))) = a
	return a
}
func Fn7664(m *base.Module, l0 int64) int64 {
	return 56
}
func Fn7681(m *base.Module, l0 int64, l1 int64) int32 {
	return 2
}
func Fn7754(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, d, b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
		b = d<<3 + 40
	} else {
		b = 40
	}
	return b + int64(16)<<(uint(a)%64) - 40
}
func Fn7756(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var j, o, c, l, d, g, p, b, k, q, r, e, i, s, t, u int64
	var h int64
	var v, w, x, n int32
	j = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[1]))
	if l == j {
		goto d
	}
	b = l
e:
	if b != 0 {
		goto f
	}
g:
	k = b
b:
	m.StepsLeft = f - 1
	q = Fn4772(m, k)
	a = m.M
	f = m.StepsLeft
	e = q
h:
	if l0 == 0 {
		h = l0
		goto a
	}
	if l0&7 != 0 {
		h = l0
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if w == 0 {
		goto c
	}
	if guarded && uint64(l0&-65536) >= 1073741824 || !guarded && uint64(l0&-65536)|(m.MemSize.Load()-uint64(l0&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(l0&-65536)))
	if guarded && uint64(i+48) >= 1073741824 || !guarded && uint64(i+48)|(m.MemSize.Load()-uint64(i+48+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(i+48)))
	if s == e {
		goto c
	}
	if guarded && uint64(e+28) >= 1073741824 || !guarded && uint64(e+28)|(m.MemSize.Load()-uint64(e+28+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint64(e+28))))
	if x&128 == 0 {
		h = l0
		goto a
	}
c:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l0)))
	if t&31 != 30 {
		h = l0
		goto a
	}
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l0+16)))
	h = u
a:
	m.G0 = c + 16
	if h != l0 {
		goto i
	}
	n = 0
j:
	m.StepsLeft = f
	return n
k:
	if guarded && uint64(b+592) >= 1073741824 || !guarded && uint64(b+592)|(m.MemSize.Load()-uint64(b+592+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(b+592)))
	e = r
	goto h
d:
	d = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = d
	if d == 0 {
		k = j
		goto b
	}
	if guarded && uint64(d+48) >= 1073741824 || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(d+48)))
	if g == 0 {
		k = j
		goto b
	}
	if guarded && uint64(g+24) >= 1073741824 || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(g+24)))
	b = p
	goto e
f:
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v == 0 {
		goto k
	}
	goto g
i:
	n = 4
	goto j
}
func Fn7763(m *base.Module) int64 {
	c := m.M
	var a, d, e, b int64
	a = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[207]) {
		panic(oob{})
	}
	d = int64(*(*uint32)(unsafe.Add(c, _consts[208])))
	e = *(*int64)(unsafe.Add(c, _consts[209]))
	if e == a {
		b = a
	} else {
		b = d
	}
	return b
}
func Fn7774(m *base.Module, l0 int32, l1 int64, l2 int64) int32 {
	e := m.StepsLeft
	a := m.M
	var C, d, o, j, c, p, q, b, D, r, g, i, s, E, k, l int64
	var h, n, t, F, u, v, w, x, y, z, G, A, B, f, H, I int32
	C = m.G0
	d = C - 16
	m.G0 = d
	h = 0
	if 174 < uint64(l1) {
		goto d
	}
	o = l1
e:
	n = base.I32_wrap_i64(o)
	if !guarded && m.MemSize.Load() < uint64(_consts[210]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[211]))
	c = j + base.I64_extend_i32_u(l0&524287)*24
	if guarded && uint64(c+12) >= 1073741824 || !guarded && uint64(c+12)|(m.MemSize.Load()-uint64(c+12+4)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int32)(unsafe.Add(a, uint64(c+12)))
	if t == 0 {
		goto b
	}
	if !guarded && uint64(c+20)|(m.MemSize.Load()-uint64(c+20+1)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint64(c+20))))
	if uint32(F) < 10 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[212]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[209]))
	q = p + base.I64_extend_i32_u(t-1)<<4
	if q == 0 {
		f = h
		goto a
	}
	b = q
f:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(a, uint64(b)))
	if n != u {
		goto g
	}
	if !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+4)) >= 1<<48 {
		panic(oob{})
	}
	D = int64(*(*uint32)(unsafe.Add(a, uint64(b+4))))
	s = j + D&524287*24
h:
	E = base.I64_div_s(s-j, int64(24))
	if guarded && uint64(d+12) >= 1073741824 || !guarded && uint64(d+12)|(m.MemSize.Load()-uint64(d+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+12))) = base.I32_wrap_i64(E) | l0&2146959360
	f = 1
a:
	if f != 0 {
		goto i
	}
j:
	m.G0 = d + 16
	m.StepsLeft = e
	return f
d:
	o = int64(uint64(l1) >> 4)
	goto e
b:
	if !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+4)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int32)(unsafe.Add(a, uint64(c+16)))
	if y == 524287 {
		f = h
		goto a
	}
	g = c
	z = y
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if guarded && uint64(g+8) >= 1073741824 || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+4)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int32)(unsafe.Add(a, uint64(g+8)))
	if G == n {
		s = g
		goto h
	}
	A = 524287
	i = j + base.I64_extend_i32_u(z&A)*24
	if guarded && uint64(i+16) >= 1073741824 || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+4)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(i+16)))
	if B != A {
		g = i
		z = B
		goto k
	}
	f = h
	goto a
l:
	f = h
	goto a
c:
	r = p + base.I64_extend_i32_u(x-1)<<4
	if r != 0 {
		b = r
		goto f
	}
	goto l
g:
	if uint32(n) < uint32(u) {
		goto m
	}
	if !guarded && uint64(b+12)|(m.MemSize.Load()-uint64(b+12+4)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int32)(unsafe.Add(a, uint64(b+12)))
	if w != 0 {
		x = w
		goto c
	}
	f = h
	goto a
m:
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+4)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int32)(unsafe.Add(a, uint64(b+8)))
	if v == 0 {
		f = h
		goto a
	}
	x = v
	goto c
i:
	k = *(*int64)(unsafe.Add(a, _consts[211]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	l = int64(*(*uint32)(unsafe.Add(a, uint64(d)+12)))
	if guarded && uint64(k+l&524287*24+20) >= 1073741824 || !guarded && uint64(k+l&524287*24+20)|(m.MemSize.Load()-uint64(k+l&524287*24+20+1)) >= 1<<48 {
		panic(oob{})
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint64(k+l&524287*24+20))))
	I = H - 1
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2))) = uint8(I)
	goto j
}
func Fn7782(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, d, e, b int64
	a = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[207]) {
		panic(oob{})
	}
	d = int64(*(*uint32)(unsafe.Add(c, _consts[208])))
	e = *(*int64)(unsafe.Add(c, _consts[209]))
	if e == a {
		b = a
	} else {
		b = d << 4
	}
	return b
}
func Fn7783(m *base.Module, l0 int32) int64 {
	c := m.M
	var b, a int64
	if uint32(l0) <= 31 {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<3+int64(_consts[213]))) >= 1<<48 {
			panic(oob{})
		}
		b = *(*int64)(unsafe.Add(c, uint64(base.I64_extend_i32_u(l0)<<3)+uint64(_consts[214])))
		a = b
	} else {
		a = 0
	}
	return a
}
func Fn7786(m *base.Module, l0 int32) {
	a := m.M
	var d, e, c, f int32
	var b, g int64
	_ = g
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	d = *(*int32)(unsafe.Add(a, _consts[140]))
	b = base.I64_extend_i32_s(l0)<<2 + 28616336
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+4)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int32)(unsafe.Add(a, uint64(b)))
	c = 1
	*(*int32)(unsafe.Add(a, uint64(b))) = e + c
	g = 28616596
	f = *(*int32)(unsafe.Add(a, _consts[215]))
	*(*int32)(unsafe.Add(a, _consts[215])) = f + c
	if 65 <= uint32(l0) {
		*(*int32)(unsafe.Add(a, _consts[140])) = 28
	} else {
		switch l0 - 9 {
		case 0, 10:
			*(*int32)(unsafe.Add(a, _consts[140])) = 28
		default:
			if guarded && uint64(base.I64_extend_i32_u(l0)<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<3+int64(_consts[169]))) >= 1<<48 {
				panic(oob{})
			}
			*(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l0)<<3)+uint64(_consts[170]))) = 4464
		}
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = d
	return
}
func Fn7829(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, d, b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
		b = d << 3
	} else {
		b = 0
	}
	return b + int64(24)<<(uint(a)%64)
}
func Fn7830(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, d, b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
		b = d << 3
	} else {
		b = 0
	}
	return b + int64(24)<<(uint(a)%64) + 40
}
func Fn7852(m *base.Module, l0 int64, l1 int32) int64 {
	var a, b int64
	a = base.I64_extend_i32_u(l1)
	b = l0 ^ (int64(uint64(a*-8663945395140668459)>>31) | a*2487297242801635328)
	return int64(uint64(b*5545529020109919103)>>40) | b*4838912824426102784
}
func Fn7853(m *base.Module, l0 int64, l1 int64) int64 {
	var a, b int64
	a = l0 + l1
	b = int64(uint64(a*-8663945395140668459)>>31) | a*2487297242801635328 ^ l0
	return int64(uint64(b*5545529020109919103)>>40) | b*4838912824426102784
}
func Fn7854(m *base.Module, l0 int64) int64 {
	var a, b int64
	a = (int64(uint64(l0)>>30) ^ l0) * -4658895280553007687
	b = (int64(uint64(a)>>27) ^ a) * -7723592293110705685
	return int64(uint64(b)>>31) ^ b
}
func Fn7855(m *base.Module, l0 int64, l1 int64) int32 {
	return base.B2i32(l0 != l1)
}
func Fn7856(m *base.Module, l0 int64) int64 {
	var a int64
	a = 3
	return l0<<(uint(a)%64) | int64(uint64(l0)>>11) ^ int64(uint64(l0)>>(uint(a)%64))
}
func Fn7864(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, d, b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
		b = d<<3 + 40
	} else {
		b = 40
	}
	return b + int64(16)<<(uint(a)%64)
}
func Fn7875(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	i := m.M
	var j, d, k, e, f, g int32
	var h, a, b, l int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint64(l1))))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(i, uint64(l0))))
	if d == 0 {
		f = j
		g = d
		goto a
	}
	if j != d {
		f = j
		g = d
		goto a
	}
	h = 1
	if guarded {
		if uint64(l1+h) >= 1073741824 {
			panic(oob{})
		}
		if uint64(l0+h) >= 1073741824 {
			panic(oob{})
		}
	}
	a = l0 + h
	b = l1 + h
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(i, uint64(b))))
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(i, uint64(a))))
	if e == 0 {
		f = k
		g = e
		goto a
	}
	l = 1
	if k == e {
		a = a + l
		b = b + l
		goto b
	}
	f = k
	g = e
a:
	m.StepsLeft = c
	return g - f
}
func Fn7876(m *base.Module, l0 int64) int64 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c := m.M
	var h, l, n, e, J, t, K, L, p, x, N, f, O, P, Q, R int64
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, y, a5, ad, a6, ae int64
	var a7, af, a8, ag, a9, ah, ba, ai, bb, q, z, aj, ak, i, u, A int64
	var al, am, an, ao, ap, r, B, C, D, g, aq, ar, as, E, at, au int64
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, F, a, v, j int64
	var G, k, bc, aH, bd, aI, be, aJ, bf, aK, bg, aL, bh, aM, bi, aN int64
	var H, aO, b, s, w, aP, o, bj, aQ, bk, aR, bl, aS, bm, aT, bn int64
	var aU, bo, aV, bp, aW, I, aX, aY, aZ, a0 int64
	var a1, a2, a3, bq, a4 int32
	_ = bq
	m.StepsLeft = d - 1
	h = Fn10228(m, l0)
	c = m.M
	d = m.StepsLeft
	l = 2166136261
	n = 0
	if uint64(h) < 8 {
		goto t
	}
	e = l0 & 7
	switch base.I32_wrap_i64(e) - 1 {
	case 0:
		goto u
	case 1:
		ad = n
		goto b
	case 2:
		ae = n
		goto c
	case 3:
		af = n
		goto d
	case 4:
		ag = n
		goto e
	case 5:
		ah = n
		goto f
	case 6:
		ai = n
		goto g
	default:
	}
	J = 8
	t = h - J
	if t&J != 0 {
		goto v
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(c, uint64(l0)))
	L = int64(uint64(K*-8663945395140668459)>>31) | K*2487297242801635328 ^ l
	p = l0 + 8
	x = int64(uint64(L*5545529020109919103)>>40) | L*4838912824426102784
	N = t
w:
	if uint64(t) < 8 {
		b = p
		s = x
		w = t
		goto a
	}
	if guarded {
		if uint64(p)+8 >= 1073741824 {
			panic(oob{})
		}
		if uint64(p) >= 1073741824 {
			panic(oob{})
		}
	}
	f = p
	O = x
	P = N
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(c, uint64(f+8)))
	R = -8663945395140668459
	S = 31
	T = 2487297242801635328
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	U = *(*int64)(unsafe.Add(c, uint64(f)))
	V = int64(uint64(U*R)>>(uint(S)%64)) | U*T ^ O
	W = 5545529020109919103
	X = 40
	Y = 4838912824426102784
	Z = int64(uint64(Q*R)>>(uint(S)%64)) | Q*T ^ (int64(uint64(V*W)>>(uint(X)%64)) | V*Y)
	aa = int64(uint64(Z*W)>>(uint(X)%64)) | Z*Y
	ab = 16
	ac = f + ab
	y = P - ab
	if 7 < uint64(y) {
		f = ac
		O = aa
		P = y
		goto x
	}
	b = ac
	s = aa
	w = y
a:
	aP = w - 1
	if 6 < uint64(aP) {
		aX = s
		goto y
	}
	o = 0
	switch base.I32_wrap_i64(aP) - 1 {
	case 0:
		aU = o
		goto h
	case 1:
		aT = o
		goto i
	case 2:
		aS = o
		goto j
	case 3:
		aR = o
		goto k
	case 4:
		aQ = o
		goto l
	case 5:
		goto z
	default:
		aV = o
	}
A:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	bp = int64(*(*uint8)(unsafe.Add(c, uint64(b))))
	aW = s
	I = aV | bp
B:
	aX = (aW ^ I - base.I64_rotl(I, int64(7))) * 5545529020109919103
y:
	aY = h ^ aX
	aZ = (int64(uint64(aY)>>30) ^ aY) * -4658895280553007687
	a0 = (int64(uint64(aZ)>>27) ^ aZ) * -7723592293110705685
	m.StepsLeft = d
	return int64(uint64(a0)>>31) ^ a0
t:
	b = l0
	s = l
	w = h
	goto a
g:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	bb = int64(*(*uint8)(unsafe.Add(c, uint64(l0))))
	a1 = base.I32_wrap_i64(l0) & 7
	a2 = a1 << 3
	q = base.I64_extend_i32_u(a2)
	z = (ai | bb) << (uint(q) % 64)
	a3 = 64 - a2
	aj = 8
	ak = aj - e
	i = l0 + ak
	u = h - ak
	if uint64(u) < uint64(aj) {
		a = i
		v = l
		j = u
		G = z
		goto m
	}
	A = base.I64_extend_i32_u(a3)
	al = h + e
	if al&8 == 0 {
		goto C
	}
	r = i
	B = l
	C = u
	D = z
D:
	if al&-8 == 16 {
		a = r
		v = B
		j = C
		G = D
		goto m
	}
	if guarded {
		if uint64(r)+8 >= 1073741824 {
			panic(oob{})
		}
		if uint64(r) >= 1073741824 {
			panic(oob{})
		}
	}
	g = r
	aq = B
	ar = C
	as = D
E:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(c, uint64(g+8)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	at = *(*int64)(unsafe.Add(c, uint64(g)))
	au = E<<(uint(A)%64) | int64(uint64(at)>>(uint(q)%64))
	av = -8663945395140668459
	aw = 31
	ax = 2487297242801635328
	ay = int64(uint64(as)>>(uint(q)%64)) | at<<(uint(A)%64)
	az = int64(uint64(ay*av)>>(uint(aw)%64)) | ay*ax ^ aq
	aA = 5545529020109919103
	aB = 40
	aC = 4838912824426102784
	aD = int64(uint64(au*av)>>(uint(aw)%64)) | au*ax ^ (int64(uint64(az*aA)>>(uint(aB)%64)) | az*aC)
	aE = int64(uint64(aD*aA)>>(uint(aB)%64)) | aD*aC
	aF = 16
	aG = g + aF
	F = ar - aF
	if 7 < uint64(F) {
		g = aG
		aq = aE
		ar = F
		as = E
		goto E
	}
	a = aG
	v = aE
	j = F
	G = E
m:
	k = 0
	bq = base.B2i32(uint64(j) < uint64(e))
	if uint64(j) < uint64(e) {
		goto F
	}
	a4 = a1
G:
	switch a4 - 1 {
	case 0:
		aM = k
		goto n
	case 1:
		aL = k
		goto o
	case 2:
		aK = k
		goto p
	case 3:
		aJ = k
		goto q
	case 4:
		aI = k
		goto r
	case 5:
		aH = k
		goto s
	case 6:
		goto H
	default:
		aN = k
	}
I:
	H = aN<<(uint(base.I64_extend_i32_u(a3))%64) | int64(uint64(G)>>(uint(q)%64))
	if uint64(j) < uint64(e) {
		aW = v
		I = H
		goto B
	}
	aO = H*2487297242801635328 | int64(uint64(H*-8663945395140668459)>>31) ^ v
	b = a + e
	s = int64(uint64(aO*5545529020109919103)>>40) | aO*4838912824426102784
	w = j - e
	goto a
f:
	if guarded && uint64(l0+1) >= 1073741824 || !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ba = int64(*(*uint8)(unsafe.Add(c, uint64(l0+1))))
	ai = ba<<8 | ah
	goto g
e:
	if guarded && uint64(l0+2) >= 1073741824 || !guarded && uint64(l0+2)|(m.MemSize.Load()-uint64(l0+2+1)) >= 1<<48 {
		panic(oob{})
	}
	a9 = int64(*(*uint8)(unsafe.Add(c, uint64(l0+2))))
	ah = a9<<16 | ag
	goto f
d:
	if guarded && uint64(l0+3) >= 1073741824 || !guarded && uint64(l0+3)|(m.MemSize.Load()-uint64(l0+3+1)) >= 1<<48 {
		panic(oob{})
	}
	a8 = int64(*(*uint8)(unsafe.Add(c, uint64(l0+3))))
	ag = a8<<24 | af
	goto e
c:
	if guarded && uint64(l0+4) >= 1073741824 || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+1)) >= 1<<48 {
		panic(oob{})
	}
	a7 = int64(*(*uint8)(unsafe.Add(c, uint64(l0+4))))
	af = a7<<32 | ae
	goto d
b:
	if guarded && uint64(l0+5) >= 1073741824 || !guarded && uint64(l0+5)|(m.MemSize.Load()-uint64(l0+5+1)) >= 1<<48 {
		panic(oob{})
	}
	a6 = int64(*(*uint8)(unsafe.Add(c, uint64(l0+5))))
	ae = a6<<40 | ad
	goto c
u:
	if guarded && uint64(l0+6) >= 1073741824 || !guarded && uint64(l0+6)|(m.MemSize.Load()-uint64(l0+6+1)) >= 1<<48 {
		panic(oob{})
	}
	a5 = int64(*(*uint8)(unsafe.Add(c, uint64(l0+6))))
	ad = a5 << 48
	goto b
v:
	p = l0
	x = l
	N = h
	goto w
C:
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	am = *(*int64)(unsafe.Add(c, uint64(i)))
	an = int64(uint64(z)>>(uint(q)%64)) | am<<(uint(A)%64)
	ao = int64(uint64(an*-8663945395140668459)>>31) | an*2487297242801635328 ^ l
	ap = 8
	r = i + ap
	B = int64(uint64(ao*5545529020109919103)>>40) | ao*4838912824426102784
	C = u - ap
	D = am
	goto D
n:
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	bi = int64(*(*uint8)(unsafe.Add(c, uint64(a))))
	aN = aM | bi
	goto I
o:
	if guarded && uint64(a+1) >= 1073741824 || !guarded && uint64(a+1)|(m.MemSize.Load()-uint64(a+1+1)) >= 1<<48 {
		panic(oob{})
	}
	bh = int64(*(*uint8)(unsafe.Add(c, uint64(a+1))))
	aM = bh<<8 | aL
	goto n
p:
	if guarded && uint64(a+2) >= 1073741824 || !guarded && uint64(a+2)|(m.MemSize.Load()-uint64(a+2+1)) >= 1<<48 {
		panic(oob{})
	}
	bg = int64(*(*uint8)(unsafe.Add(c, uint64(a+2))))
	aL = bg<<16 | aK
	goto o
q:
	if guarded && uint64(a+3) >= 1073741824 || !guarded && uint64(a+3)|(m.MemSize.Load()-uint64(a+3+1)) >= 1<<48 {
		panic(oob{})
	}
	bf = int64(*(*uint8)(unsafe.Add(c, uint64(a+3))))
	aK = bf<<24 | aJ
	goto p
r:
	if guarded && uint64(a+4) >= 1073741824 || !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+1)) >= 1<<48 {
		panic(oob{})
	}
	be = int64(*(*uint8)(unsafe.Add(c, uint64(a+4))))
	aJ = be<<32 | aI
	goto q
s:
	if guarded && uint64(a+5) >= 1073741824 || !guarded && uint64(a+5)|(m.MemSize.Load()-uint64(a+5+1)) >= 1<<48 {
		panic(oob{})
	}
	bd = int64(*(*uint8)(unsafe.Add(c, uint64(a+5))))
	aI = bd<<40 | aH
	goto r
H:
	if guarded && uint64(a+6) >= 1073741824 || !guarded && uint64(a+6)|(m.MemSize.Load()-uint64(a+6+1)) >= 1<<48 {
		panic(oob{})
	}
	bc = int64(*(*uint8)(unsafe.Add(c, uint64(a+6))))
	aH = bc << 48
	goto s
F:
	a4 = base.I32_wrap_i64(j)
	goto G
h:
	if guarded && uint64(b+1) >= 1073741824 || !guarded && uint64(b+1)|(m.MemSize.Load()-uint64(b+1+1)) >= 1<<48 {
		panic(oob{})
	}
	bo = int64(*(*uint8)(unsafe.Add(c, uint64(b+1))))
	aV = bo<<8 | aU
	goto A
i:
	if guarded && uint64(b+2) >= 1073741824 || !guarded && uint64(b+2)|(m.MemSize.Load()-uint64(b+2+1)) >= 1<<48 {
		panic(oob{})
	}
	bn = int64(*(*uint8)(unsafe.Add(c, uint64(b+2))))
	aU = bn<<16 | aT
	goto h
j:
	if guarded && uint64(b+3) >= 1073741824 || !guarded && uint64(b+3)|(m.MemSize.Load()-uint64(b+3+1)) >= 1<<48 {
		panic(oob{})
	}
	bm = int64(*(*uint8)(unsafe.Add(c, uint64(b+3))))
	aT = bm<<24 | aS
	goto i
k:
	if guarded && uint64(b+4) >= 1073741824 || !guarded && uint64(b+4)|(m.MemSize.Load()-uint64(b+4+1)) >= 1<<48 {
		panic(oob{})
	}
	bl = int64(*(*uint8)(unsafe.Add(c, uint64(b+4))))
	aS = bl<<32 | aR
	goto j
l:
	if guarded && uint64(b+5) >= 1073741824 || !guarded && uint64(b+5)|(m.MemSize.Load()-uint64(b+5+1)) >= 1<<48 {
		panic(oob{})
	}
	bk = int64(*(*uint8)(unsafe.Add(c, uint64(b+5))))
	aR = bk<<40 | aQ
	goto k
z:
	if guarded && uint64(b+6) >= 1073741824 || !guarded && uint64(b+6)|(m.MemSize.Load()-uint64(b+6+1)) >= 1<<48 {
		panic(oob{})
	}
	bj = int64(*(*uint8)(unsafe.Add(c, uint64(b+6))))
	aQ = bj << 48
	goto l
}
func Fn7884(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, b int64
	a = 4
	if guarded && uint64(l0+a) >= 1073741824 || !guarded && uint64(l0+a)|(m.MemSize.Load()-uint64(l0+a+4)) >= 1<<48 {
		panic(oob{})
	}
	b = int64(*(*uint32)(unsafe.Add(c, uint64(l0+a))))
	return b<<(uint(a)%64) + 32
}
func Fn7885(m *base.Module, l0 int64) int32 {
	d := m.M
	var b, c, a int32
	b = 1
	if l0 == 0 {
		a = b
	} else {
		if l0&7 != 0 {
			a = b
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
				panic(oob{})
			}
			c = *(*int32)(unsafe.Add(d, uint64(l0)))
			a = base.B2i32(c&1073876992 == 0)
		}
	}
	return a
}
func Fn7950(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var b, e, c, a int32
	b = 0
	if l1 == 0 {
		a = b
	} else {
		if l1&7 != 0 {
			a = b
		} else {
			if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
				panic(oob{})
			}
			e = int32(*(*uint8)(unsafe.Add(d, uint64(l1)+1)))
			if e&1 != 0 {
				a = b
			} else {
				c = 1
				if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
					panic(oob{})
				}
				*(*uint8)(unsafe.Add(d, uint64(l2))) = uint8(c)
				a = c
			}
		}
	}
	return a
}
func Fn8066(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, c, b int64
	a = 0
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l0+16)))
	if c == a {
		b = 20
	} else {
		b = a
	}
	return b
}
func Fn8298(m *base.Module, l0 int64, l1 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, g, l, d, n, k, e, i, f, o, c, p, h, q int64
	var r int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(l0)))
	if base.I32_wrap_i64(j&1) != 0 {
		goto c
	}
d:
	m.StepsLeft = b
	return 2
c:
	g = j & -2
	l = m.G0
	d = l - 16
	m.G0 = d
	if g == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[76]))
	if n != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10237(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	goto d
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[1]))
	if k == 0 {
		goto f
	}
	c = k
g:
	if c == 0 {
		h = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 0 {
		h = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, p, g)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	q = Fn4772(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, q, g)
	a = m.M
	b = m.StepsLeft
	goto b
f:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	i = 0
	if e == i {
		h = i
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if f == 0 {
		h = i
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(f+24)))
	c = o
	goto g
}
func Fn8321(m *base.Module, l0 int64) int32 {
	return base.B2i32(l0&14 == 10) & base.B2i32(174 < uint64(l0))
}
func Fn8322(m *base.Module, l0 int64) int32 {
	return base.B2i32(l0&14 == 12) & base.B2i32(174 < uint64(l0))
}
func Fn8323(m *base.Module, l0 int64) int32 {
	return base.B2i32(l0&14 == 2) & base.B2i32(174 < uint64(l0))
}
func Fn8324(m *base.Module, l0 int64) int32 {
	return base.B2i32(l0&14 == 0) & base.B2i32(174 < uint64(l0))
}
func Fn8325(m *base.Module, l0 int64) int32 {
	d := m.M
	var c, a int64
	var b int32
	if l0&255 == 12 {
		goto a
	}
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l0+32)))
	a = c
b:
	b = base.B2i32(a&14 == 10)
c:
	return b
a:
	if uint64(l0) < 44800 {
		b = 0
		goto c
	}
	a = int64(uint64(l0) >> 8)
	goto b
}
func Fn8326(m *base.Module, l0 int64) int32 {
	d := m.M
	var c, a int64
	var b int32
	if l0&255 == 12 {
		goto a
	}
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l0+32)))
	a = c
b:
	b = base.B2i32(a&14 == 8)
c:
	return b
a:
	if uint64(l0) < 44800 {
		b = 0
		goto c
	}
	a = int64(uint64(l0) >> 8)
	goto b
}
func Fn8340(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, h, l, d, n, k, e, j, g, o, c, p, i, q int64
	var r int32
	f = 16
	if guarded && uint64(l0+f) >= 1073741824 || !guarded && uint64(l0+f)|(m.MemSize.Load()-uint64(l0+f+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(l0+f)))
	l = m.G0
	d = l - f
	m.G0 = d
	if h == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[76]))
	if n != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10237(m, h)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, _consts[1]))
	if k == 0 {
		goto d
	}
	c = k
e:
	if c == 0 {
		i = c
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r != 0 {
		i = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, p, h)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	q = Fn4772(m, i)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, q, h)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	j = 0
	if e == j {
		i = j
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if g == 0 {
		i = j
		goto a
	}
	if guarded && uint64(g+24) >= 1073741824 || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(g+24)))
	c = o
	goto e
}
func Fn8341(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, l, t, e, u, r, f, p, j, v, c, w, n, x, y, g int64
	var z, s, h, q, k, A, d, B, o, C int64
	var D, E int32
	i = 16
	if guarded && uint64(l0+i) >= 1073741824 || !guarded && uint64(l0+i)|(m.MemSize.Load()-uint64(l0+i+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(l0+i)))
	t = m.G0
	e = t - i
	m.G0 = e
	if l == 0 {
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, _consts[76]))
	if u != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn10237(m, l)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = e + 16
	y = m.G0
	g = y - 16
	m.G0 = g
	if l0 == 0 {
		goto d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, _consts[76]))
	if z != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn10237(m, l0)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = g + 16
	m.StepsLeft = b
	return
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, _consts[1]))
	if r == 0 {
		goto g
	}
	c = r
h:
	if c == 0 {
		n = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D != 0 {
		n = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, w, l)
	a = m.M
	b = m.StepsLeft
	goto c
a:
	m.StepsLeft = b - 1
	x = Fn4772(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, x, l)
	a = m.M
	b = m.StepsLeft
	goto c
g:
	f = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	p = 0
	if f == p {
		n = p
		goto a
	}
	if guarded && uint64(f+48) >= 1073741824 || !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(f+48)))
	if j == 0 {
		n = p
		goto a
	}
	if guarded && uint64(j+24) >= 1073741824 || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(j+24)))
	c = v
	goto h
f:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, _consts[1]))
	if s == 0 {
		goto i
	}
	d = s
j:
	if d == 0 {
		o = d
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	if E != 0 {
		o = d
		goto b
	}
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(d+592)))
	m.StepsLeft = b - 1
	Fn4860(m, B, l0)
	a = m.M
	b = m.StepsLeft
	goto d
b:
	m.StepsLeft = b - 1
	C = Fn4772(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, C, l0)
	a = m.M
	b = m.StepsLeft
	goto d
i:
	h = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = h
	q = 0
	if h == q {
		o = q
		goto b
	}
	if guarded && uint64(h+48) >= 1073741824 || !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if k == 0 {
		o = q
		goto b
	}
	if guarded && uint64(k+24) >= 1073741824 || !guarded && uint64(k+24)|(m.MemSize.Load()-uint64(k+24+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(k+24)))
	d = A
	goto j
}
func Fn8342(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+4) >= 1073741824 || !guarded && uint64(l0+4)|(m.MemSize.Load()-uint64(l0+4+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*int32)(unsafe.Add(b, uint64(l0+4))))
	return a
}
func Fn8343(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*int32)(unsafe.Add(b, uint64(l0))))
	return a*12 + 24
}
func Fn8351(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*int32)(unsafe.Add(b, uint64(l0))))
	return a * 12
}
func Fn8360(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, d, a, e int64
	var f int32
	b = l0 + 32
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	f = int32(*(*uint8)(unsafe.Add(c, uint64(l0+24))))
	if f&1 != 0 {
		a = b
	} else {
		if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(c, uint64(b)))
		a = d
	}
	if guarded && uint64(a+4) >= 1073741824 || !guarded && uint64(a+4)|(m.MemSize.Load()-uint64(a+4+4)) >= 1<<48 {
		panic(oob{})
	}
	e = int64(*(*int32)(unsafe.Add(c, uint64(a+4))))
	return e
}
func Fn8369(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	var g, s, d, t, u, p, l, e, i, v, b, h, w, j, f, k int64
	var x, q, c, y, n, o int64
	var r, z, A, B int32
	g = 0
	s = m.G0
	d = s - 16
	if l1 == g {
		goto a
	}
	if l1&7 != 0 {
		goto a
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(l1)))
	if t&31 != 20 {
		goto a
	}
	if !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l1+24)))
	o = u
b:
	return o
a:
	if 44799 < uint64(l1) {
		goto e
	}
	p = 8
f:
	l = int64(uint64(l1) >> (uint(p) % 64))
	r = base.I32_wrap_i64(l)
	if r == 0 {
		n = g
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[183]) {
		panic(oob{})
	}
	z = *(*int32)(unsafe.Add(a, _consts[184]))
	if uint32(z) <= uint32(r) {
		n = g
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[185]) {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, _consts[186]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	i = e + 32
	if guarded && uint64(e+24) >= 1073741824 || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+1)) >= 1<<48 {
		panic(oob{})
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint64(e+24))))
	if A&1 == 0 {
		goto g
	}
	b = i
h:
	h = int64(uint64(l)>>9) & 8388607
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b)))
	if uint64(w) <= uint64(h) {
		c = g
		goto d
	}
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(b+8)))
	if guarded && uint64(j+h<<3) >= 1073741824 || !guarded && uint64(j+h<<3)|(m.MemSize.Load()-uint64(j+h<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(j+h<<3)))
	if f == 0 {
		c = g
		goto d
	}
	k = f + 32
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+1)) >= 1<<48 {
		panic(oob{})
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint64(f+24))))
	if B&1 != 0 {
		goto i
	}
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(k)))
	q = x
j:
	c = q + l&511<<4 + 16
d:
	*(*int64)(unsafe.Add(a, uint64(d))) = d + 8
	if c == 0 {
		goto k
	}
	if guarded && uint64(c+8) >= 1073741824 || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(c+8)))
	n = y
c:
	o = n
	goto b
e:
	p = 12
	goto f
g:
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(i)))
	b = v
	goto h
i:
	q = k
	goto j
k:
	o = 0
	goto b
}
func Fn8370(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	var d, t, e, u, v, p, n, f, j, w, b, i, x, k, g, l int64
	var y, q, c, z, o, h, A, r int64
	var s, B, C, D int32
	d = 0
	t = m.G0
	e = t - 16
	if l1 == d {
		goto a
	}
	if l1&7 != 0 {
		goto a
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l1)))
	if u&31 != 20 {
		goto a
	}
	if !guarded && uint64(l1+24)|(m.MemSize.Load()-uint64(l1+24+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(l1+24)))
	h = v
b:
	if guarded && uint64(h+16) >= 1073741824 || !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(h+16)))
	if A == 0 {
		goto e
	}
	r = d
f:
	return r
a:
	if 44799 < uint64(l1) {
		goto g
	}
	p = 8
h:
	n = int64(uint64(l1) >> (uint(p) % 64))
	s = base.I32_wrap_i64(n)
	if s == 0 {
		o = d
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[183]) {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, _consts[184]))
	if uint32(B) <= uint32(s) {
		o = d
		goto c
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[185]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, _consts[186]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	j = f + 32
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(f+24))))
	if C&1 == 0 {
		goto i
	}
	b = j
j:
	i = int64(uint64(n)>>9) & 8388607
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(b)))
	if uint64(x) <= uint64(i) {
		c = d
		goto d
	}
	if !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(b+8)))
	if guarded && uint64(k+i<<3) >= 1073741824 || !guarded && uint64(k+i<<3)|(m.MemSize.Load()-uint64(k+i<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(k+i<<3)))
	if g == 0 {
		c = d
		goto d
	}
	l = g + 32
	if guarded && uint64(g+24) >= 1073741824 || !guarded && uint64(g+24)|(m.MemSize.Load()-uint64(g+24+1)) >= 1<<48 {
		panic(oob{})
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint64(g+24))))
	if D&1 != 0 {
		goto k
	}
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l)))
	q = y
l:
	c = q + n&511<<4 + 16
d:
	*(*int64)(unsafe.Add(a, uint64(e))) = e + 8
	if c == 0 {
		goto m
	}
	if guarded && uint64(c+8) >= 1073741824 || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(c+8)))
	o = z
c:
	h = o
	goto b
g:
	p = 12
	goto h
i:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(j)))
	b = w
	goto j
k:
	q = l
	goto l
m:
	h = 0
	goto b
e:
	r = 20
	goto f
}
func Fn8374(m *base.Module, l0 int64) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var g, k, d, l, j, e, i, f, n, c, o, h, p int64
	var q int32
	if base.I32_wrap_i64(l0&1) != 0 {
		goto c
	}
d:
	m.StepsLeft = a
	return
c:
	g = l0 & -2
	k = m.G0
	d = k - 16
	m.G0 = d
	if g == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(b, _consts[76]))
	if l != 0 {
		goto e
	}
	m.StepsLeft = a - 1
	Fn10237(m, g)
	b = m.M
	a = m.StepsLeft
b:
	m.G0 = d + 16
	goto d
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(b, _consts[1]))
	if j == 0 {
		goto f
	}
	c = j
g:
	if c == 0 {
		h = c
		goto a
	}
	q = *(*int32)(unsafe.Add(b, _consts[4]))
	if q != 0 {
		h = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, uint64(c+592)))
	m.StepsLeft = a - 1
	Fn4860(m, o, g)
	b = m.M
	a = m.StepsLeft
	goto b
a:
	m.StepsLeft = a - 1
	p = Fn4772(m, h)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn4860(m, p, g)
	b = m.M
	a = m.StepsLeft
	goto b
f:
	e = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(d)+8)) = e
	i = 0
	if e == i {
		h = i
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(e+48)))
	if f == 0 {
		h = i
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(b, uint64(f+24)))
	c = n
	goto g
}
func Fn8377(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a<<3 + 16
}
func Fn8378(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, q, r, l, s, w, e, x, n, y, f, t, g, i, z, d int64
	var o, A, B, h, b, j, C, D, u, E, p, v int64
	var F, G, H int32
	k = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(l0)))
	if k < q {
		goto e
	}
f:
	m.StepsLeft = c
	return
e:
	r = q
	l = k
	s = k
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	e = w + l
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(e)))
	if x != 0 {
		goto h
	}
	p = r
i:
	v = s + 1
	if v < p {
		r = p
		l = l + 8
		s = v
		goto g
	}
	goto f
h:
	n = 0
	y = m.G0
	f = y - 16
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, _consts[1]))
	if t == n {
		goto j
	}
	d = t
k:
	if d != 0 {
		goto l
	}
b:
	o = d
c:
	m.StepsLeft = c - 1
	A = Fn4772(m, o)
	a = m.M
	c = m.StepsLeft
	h = A
m:
	b = *(*int64)(unsafe.Add(a, uint64(e)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if G == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(j+48) >= 1073741824 || !guarded && uint64(j+48)|(m.MemSize.Load()-uint64(j+48+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(j+48)))
	if C == h {
		goto d
	}
	if guarded && uint64(h+28) >= 1073741824 || !guarded && uint64(h+28)|(m.MemSize.Load()-uint64(h+28+1)) >= 1<<48 {
		panic(oob{})
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint64(h+28))))
	if H&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(b)))
	if D&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if u == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = u
a:
	m.G0 = f + 16
	E = *(*int64)(unsafe.Add(a, uint64(l0)))
	p = E
	goto i
n:
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(d+592)))
	h = B
	goto m
j:
	g = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = g
	if g == 0 {
		o = n
		goto c
	}
	if guarded && uint64(g+48) >= 1073741824 || !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(g+48)))
	if i == 0 {
		o = n
		goto c
	}
	if guarded && uint64(i+24) >= 1073741824 || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(i+24)))
	d = z
	goto k
l:
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if F == 0 {
		goto n
	}
	goto b
	goto b
}
func Fn8381(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if l0 == 0 {
		return 16
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0)))
	return a<<4 + 16
}
func Fn8382(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, s, d, o, k, t, f, p, g, i, u, e, l, v, w, h int64
	var b, j, x, y, q, r, z int64
	var A, B, C int32
	n = 0
	if l0 == n {
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(l0)))
	if s == 0 {
		goto b
	}
	d = l0 + 24
	o = n
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if d == 8 {
		goto b
	}
	k = 0
	t = m.G0
	f = t - 16
	m.G0 = f
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, _consts[1]))
	if p == k {
		goto g
	}
	e = p
h:
	if e != 0 {
		goto i
	}
c:
	l = e
d:
	m.StepsLeft = c - 1
	v = Fn4772(m, l)
	a = m.M
	c = m.StepsLeft
	h = v
j:
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(d)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if B == 0 {
		goto e
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(j+48) >= 1073741824 || !guarded && uint64(j+48)|(m.MemSize.Load()-uint64(j+48+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(j+48)))
	if x == h {
		goto e
	}
	if guarded && uint64(h+28) >= 1073741824 || !guarded && uint64(h+28)|(m.MemSize.Load()-uint64(h+28+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(h+28))))
	if C&128 == 0 {
		goto a
	}
e:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(b)))
	if y&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if q == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = q
a:
	m.G0 = f + 16
	r = o + 1
	z = *(*int64)(unsafe.Add(a, uint64(l0)))
	if uint64(r) < uint64(z) {
		d = d + 16
		o = r
		goto f
	}
b:
	m.StepsLeft = c
	return
k:
	if guarded && uint64(e+592) >= 1073741824 || !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(e+592)))
	h = w
	goto j
g:
	g = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = g
	if g == 0 {
		l = k
		goto d
	}
	if guarded && uint64(g+48) >= 1073741824 || !guarded && uint64(g+48)|(m.MemSize.Load()-uint64(g+48+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(g+48)))
	if i == 0 {
		l = k
		goto d
	}
	if guarded && uint64(i+24) >= 1073741824 || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(i+24)))
	e = u
	goto h
i:
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if A == 0 {
		goto k
	}
	goto c
	goto c
}
func Fn8415(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return a << 46 >> 63 & 20
}
func Fn8438(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, b int64
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+32)))
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+24)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a))) = b
	if guarded && uint64(b+8) >= 1073741824 || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(b+8))) = a
	return 4
}
func Fn8480(m *base.Module, l0 int64) int32 {
	e := m.M
	var b, c, f, d int32
	var a int64
	b = 1
	a = l0 + 144
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(e, uint64(a))))
	if c&b != 0 {
		d = b
	} else {
		f = c | 1
		*(*uint8)(unsafe.Add(e, uint64(a))) = uint8(f)
		d = 0
	}
	return d
}
func Fn8481(m *base.Module, l0 int64) int32 {
	d := m.M
	var a int64
	var b, e, c int32
	a = l0 + 144
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(d, uint64(a))))
	if b&1 != 0 {
		e = b & 254
		*(*uint8)(unsafe.Add(d, uint64(a))) = uint8(e)
		c = 1
	} else {
		c = 0
	}
	return c
}
func Fn8488(m *base.Module) int64 {
	e := m.M
	var f, a, b, c, d, g int64
	f = m.G0
	a = 16
	b = f - a
	m.G0 = b
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(e, _consts[2]))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(b)+8)) = c
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(e, uint64(c+48)))
	if guarded && uint64(d+a) >= 1073741824 || !guarded && uint64(d+a)|(m.MemSize.Load()-uint64(d+a+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(e, uint64(d+a)))
	m.G0 = b + a
	return g
}
func Fn8496(m *base.Module) int64 {
	b := m.M
	var a, c int64
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[76]))
	if guarded && uint64(a+1016) >= 1073741824 || !guarded && uint64(a+1016)|(m.MemSize.Load()-uint64(a+1016+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a+1016)))
	return c
}
func Fn8504(m *base.Module, l0 int64) int64 {
	a := m.M
	var i, b, h, c, f, j, d, g, e, k int64
	i = m.G0
	b = i - 16
	m.G0 = b
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, _consts[1]))
	if h == 0 {
		c = *(*int64)(unsafe.Add(a, _consts[2]))
		if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b)+8)) = c
		if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(a, uint64(c+48)))
		if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
			panic(oob{})
		}
		j = *(*int64)(unsafe.Add(a, uint64(f+24)))
		d = j
	} else {
		d = h
	}
	if guarded && uint64(d+408) >= 1073741824 || !guarded && uint64(d+408)|(m.MemSize.Load()-uint64(d+408+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(d+408)))
	e = 16
	if guarded && uint64(g+e) >= 1073741824 || !guarded && uint64(g+e)|(m.MemSize.Load()-uint64(g+e+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(g+e)))
	m.G0 = b + e
	return k
}
func Fn8505(m *base.Module, l0 int64) int64 {
	e := m.M
	var f, a, b, c, d, g int64
	f = m.G0
	a = 16
	b = f - a
	m.G0 = b
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(e, _consts[2]))
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(e, uint64(b)+8)) = c
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(e, uint64(c+48)))
	if guarded && uint64(d+a) >= 1073741824 || !guarded && uint64(d+a)|(m.MemSize.Load()-uint64(d+a+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(e, uint64(d+a)))
	m.G0 = b + a
	return g
}
func Fn8511(m *base.Module, l0 int64) int64 {
	c := m.M
	var h, f, a, b, d, e, g int64
	var i int32
	h = m.G0
	f = 16
	a = h - f
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b+48)))
	if guarded && uint64(d+32) >= 1073741824 || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(d+32)))
	if guarded && uint64(e+320) >= 1073741824 || !guarded && uint64(e+320)|(m.MemSize.Load()-uint64(e+320+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(e+320))))
	m.G0 = a + f
	if i&2 != 0 {
		g = 20
	} else {
		g = 0
	}
	return g
}
func Fn8512(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var g, a, c, e, h, d int64
	var i, f, j int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = c
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(c+48)))
	if guarded && uint64(e+32) >= 1073741824 || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(e+32)))
	d = h + 320
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(d))))
	if l1&-5 == 0 {
		f = 0
	} else {
		f = 2
	}
	j = i&253 | f
	*(*uint8)(unsafe.Add(b, uint64(d))) = uint8(j)
	m.G0 = a + 16
	return l1
}
func Fn8513(m *base.Module, l0 int64) int64 {
	c := m.M
	var h, f, a, b, d, e, g int64
	var i int32
	h = m.G0
	f = 16
	a = h - f
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b+48)))
	if guarded && uint64(d+32) >= 1073741824 || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(d+32)))
	if guarded && uint64(e+320) >= 1073741824 || !guarded && uint64(e+320)|(m.MemSize.Load()-uint64(e+320+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(e+320))))
	m.G0 = a + f
	if i&4 != 0 {
		g = 20
	} else {
		g = 0
	}
	return g
}
func Fn8514(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var g, a, c, e, h, d int64
	var i, f, j int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = c
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(c+48)))
	if guarded && uint64(e+32) >= 1073741824 || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(e+32)))
	d = h + 320
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(d))))
	if l1&-5 == 0 {
		f = 0
	} else {
		f = 4
	}
	j = i&251 | f
	*(*uint8)(unsafe.Add(b, uint64(d))) = uint8(j)
	m.G0 = a + 16
	return l1
}
func Fn8515(m *base.Module, l0 int64) int64 {
	c := m.M
	var h, f, a, b, d, e, g int64
	var i int32
	h = m.G0
	f = 16
	a = h - f
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(a)+8)) = b
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(b+48)))
	if guarded && uint64(d+32) >= 1073741824 || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(d+32)))
	if guarded && uint64(e+320) >= 1073741824 || !guarded && uint64(e+320)|(m.MemSize.Load()-uint64(e+320+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(e+320))))
	m.G0 = a + f
	if i&8 != 0 {
		g = 20
	} else {
		g = 0
	}
	return g
}
func Fn8516(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var g, a, c, e, h, d int64
	var i, f, j int32
	g = m.G0
	a = g - 16
	m.G0 = a
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[2]))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = c
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(c+48)))
	if guarded && uint64(e+32) >= 1073741824 || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(b, uint64(e+32)))
	d = h + 320
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint64(d))))
	if l1&-5 == 0 {
		f = 0
	} else {
		f = 8
	}
	j = i&247 | f
	*(*uint8)(unsafe.Add(b, uint64(d))) = uint8(j)
	m.G0 = a + 16
	return l1
}
func Fn8561(m *base.Module) int32 {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[216]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[217]))
	return base.B2i32(a != 0)
}
func Fn8564(m *base.Module) int32 {
	b := m.M
	var a int64
	var c int32
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[76]))
	if guarded && uint64(a+1040) >= 1073741824 || !guarded && uint64(a+1040)|(m.MemSize.Load()-uint64(a+1040+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a+1040)))
	return c
}
func Fn8577(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	return a<<3 - -64
}
func Fn8580(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+24)))
	return a<<3 + 96
}
func Fn8582(m *base.Module, l0 int64) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var n, h, k, q, d, o, e, i, r, c, l, s, t, f, b, j int64
	var u, v, p int64
	var w, x, y int32
	n = 16
	h = l0 + n
	k = 0
	q = m.G0
	d = q - n
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, _consts[1]))
	if o == k {
		goto e
	}
	c = o
f:
	if c != 0 {
		goto g
	}
b:
	l = c
c:
	m.StepsLeft = g - 1
	s = Fn4772(m, l)
	a = m.M
	g = m.StepsLeft
	f = s
h:
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(h)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if x == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(j+48) >= 1073741824 || !guarded && uint64(j+48)|(m.MemSize.Load()-uint64(j+48+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(j+48)))
	if u == f {
		goto d
	}
	if guarded && uint64(f+28) >= 1073741824 || !guarded && uint64(f+28)|(m.MemSize.Load()-uint64(f+28+1)) >= 1<<48 {
		panic(oob{})
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint64(f+28))))
	if y&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(b)))
	if v&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if p == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = p
a:
	m.G0 = d + 16
	m.StepsLeft = g
	return
i:
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(c+592)))
	f = t
	goto h
e:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	if e == 0 {
		l = k
		goto c
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if i == 0 {
		l = k
		goto c
	}
	if guarded && uint64(i+24) >= 1073741824 || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(i+24)))
	c = r
	goto f
g:
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	if w == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn8584(m *base.Module, l0 int64) int64 {
	e := m.StepsLeft
	c := m.M
	var d, b, a, g, h int64
	var i, f int32
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(l0+8)))
	if guarded && uint64(d+248) >= 1073741824 || !guarded && uint64(d+248)|(m.MemSize.Load()-uint64(d+248+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(c, uint64(d+248))))
	f = 3
	if i&f == f {
		goto a
	}
	b = d + 360
b:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(b)))
	if a == 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l0)))
	if a != g {
		b = a
		goto b
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(c, uint64(a)))
	*(*int64)(unsafe.Add(c, uint64(b))) = h
a:
	m.StepsLeft = e
	return 4
}
func Fn8589(m *base.Module) {
	a := m.M
	var b int32
	b = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[218]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, _consts[219])) = uint8(b)
	if !guarded && m.MemSize.Load() < uint64(_consts[220]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[221])) = 0
	return
}
func Fn8824(m *base.Module, l0 int64) {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var t, c, i, o, p, l, u, e, q, f, j, v, d, n, w, x int64
	var g, b, k, y, z, r, s, A int64
	var B, C, D int32
	t = m.G0
	c = t - 16
	m.G0 = c
	i = l0 + 8
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(i)))
	if o == 0 {
		goto b
	}
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = o
	p = c + 8
	l = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, _consts[1]))
	if q == l {
		goto f
	}
	d = q
g:
	if d != 0 {
		goto h
	}
c:
	n = d
d:
	m.StepsLeft = h - 1
	w = Fn4772(m, n)
	a = m.M
	h = m.StepsLeft
	g = w
i:
	b = *(*int64)(unsafe.Add(a, uint64(p)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if C == 0 {
		goto e
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(k+48) >= 1073741824 || !guarded && uint64(k+48)|(m.MemSize.Load()-uint64(k+48+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(k+48)))
	if y == g {
		goto e
	}
	if guarded && uint64(g+28) >= 1073741824 || !guarded && uint64(g+28)|(m.MemSize.Load()-uint64(g+28+1)) >= 1<<48 {
		panic(oob{})
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint64(g+28))))
	if D&128 == 0 {
		goto a
	}
e:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(b)))
	if z&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if r == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(p))) = r
a:
	m.G0 = e + 16
	s = *(*int64)(unsafe.Add(a, uint64(c)+8))
	A = *(*int64)(unsafe.Add(a, uint64(i)))
	if s == A {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = s
b:
	m.G0 = c + 16
	m.StepsLeft = h
	return
j:
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(d+592)))
	g = x
	goto i
f:
	f = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	if f == 0 {
		n = l
		goto d
	}
	if guarded && uint64(f+48) >= 1073741824 || !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(f+48)))
	if j == 0 {
		n = l
		goto d
	}
	if guarded && uint64(j+24) >= 1073741824 || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(j+24)))
	d = v
	goto g
h:
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if B == 0 {
		goto j
	}
	goto c
	goto c
}
func Fn8827(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if l1 == 0 {
		return 4
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l1)))
	return a
}
func Fn8828(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.M
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = l0
	return
}
func Fn8846(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var b, c, a int32
	b = 0
	if base.B2i32(l0&14 == 2)&base.B2i32(174 < uint64(l0)) != 0 {
		a = b
	} else {
		if base.B2i32(l0&14 == 12)&base.B2i32(174 < uint64(l0)) != 0 {
			a = b
		} else {
			c = 1
			if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
				panic(oob{})
			}
			*(*uint8)(unsafe.Add(d, uint64(l2))) = uint8(c)
			a = c
		}
	}
	return a
}
func Fn8887(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l2)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a))) = l0
	if !guarded && uint64(a+8)|(m.MemSize.Load()-uint64(a+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a+8))) = l1
	*(*int64)(unsafe.Add(b, uint64(l2))) = a + 16
	return 0
}
func Fn8943(m *base.Module, l0 int64) int64 {
	b := m.M
	var c, d, a int64
	if l0 == 0 {
		a = l0
	} else {
		if l0&7 != 0 {
			a = l0
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
				panic(oob{})
			}
			c = *(*int64)(unsafe.Add(b, uint64(l0)))
			if c&31 != 28 {
				a = l0
			} else {
				if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
					panic(oob{})
				}
				d = *(*int64)(unsafe.Add(b, uint64(l0+8)))
				a = d
			}
		}
	}
	return a
}
func Fn8961(m *base.Module, l0 int32) {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[222]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[223])) = l0
	return
}
func Fn8962(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+32)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int32)(unsafe.Add(b, uint64(a)))
	return int32(uint32(c)>>10) & 1
}
func Fn8966(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	d := m.M
	var b, a int32
	var c int64
	b = 0
	if l0&255 != 12 {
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
	if l0&7 != 0 {
		a = b
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(l0)))
	if c&31 != 20 {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn9006(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+24) >= 1073741824 || !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = 5022
	return
}
func Fn9029(m *base.Module, l0 int64) int64 {
	return 0
}
func Fn9035(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 0
	return 0
}
func Fn9047(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var d, e, I, l, D, n, B, r, J, i, K, x, L, f, y, N int64
	var b, O, P, s, Q, E, R, o, F, p, C, t, S, j, T, z int64
	var U, g, A, V, c, W, X, u, Y, G int64
	var v, Z, aa, ab, ac, ad, q, w, ae, af, ag, ah, ai, k, H int32
	if l3 == 0 {
		goto g
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0)))
	v = 0
	I = m.G0
	l = I - 16
	m.G0 = l
	if e == 0 {
		q = v
		goto a
	}
	if e&7 != 0 {
		q = v
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, _consts[1]))
	if D == 0 {
		goto h
	}
	i = D
i:
	if i == 0 {
		x = i
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	if Z != 0 {
		x = i
		goto c
	}
	if guarded && uint64(i+592) >= 1073741824 || !guarded && uint64(i+592)|(m.MemSize.Load()-uint64(i+592+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(i+592)))
	f = K
j:
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if aa == 0 {
		goto e
	}
	if guarded && uint64(e&-65536) >= 1073741824 || !guarded && uint64(e&-65536)|(m.MemSize.Load()-uint64(e&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(e&-65536)))
	if guarded && uint64(y+48) >= 1073741824 || !guarded && uint64(y+48)|(m.MemSize.Load()-uint64(y+48+8)) >= 1<<48 {
		panic(oob{})
	}
	N = *(*int64)(unsafe.Add(a, uint64(y+48)))
	if N == f {
		goto e
	}
	if guarded && uint64(f+28) >= 1073741824 || !guarded && uint64(f+28)|(m.MemSize.Load()-uint64(f+28+1)) >= 1<<48 {
		panic(oob{})
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint64(f+28))))
	if ab&128 == 0 {
		q = v
		goto a
	}
e:
	if guarded && uint64(f+3728) >= 1073741824 || !guarded && uint64(f+3728)|(m.MemSize.Load()-uint64(f+3728+4)) >= 1<<48 {
		panic(oob{})
	}
	ac = *(*int32)(unsafe.Add(a, uint64(f+3728)))
	if ac == 0 {
		q = v
		goto a
	}
	if guarded && uint64(e&-65536) >= 1073741824 || !guarded && uint64(e&-65536)|(m.MemSize.Load()-uint64(e&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(e&-65536)))
	if guarded && uint64(b+36) >= 1073741824 || !guarded && uint64(b+36)|(m.MemSize.Load()-uint64(b+36+1)) >= 1<<48 {
		panic(oob{})
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint64(b+36))))
	if ad&1 == 0 {
		q = v
		goto a
	}
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if guarded && uint64(b+8) >= 1073741824 || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(b+8)))
	s = O * (e - P)
	if guarded && uint64(b+int64(uint64(s)>>51)&8184+352) >= 1073741824 || !guarded && uint64(b+int64(uint64(s)>>51)&8184+352)|(m.MemSize.Load()-uint64(b+int64(uint64(s)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int64)(unsafe.Add(a, uint64(b+int64(uint64(s)>>51)&8184+352)))
	q = base.I32_wrap_i64(int64(uint64(Q^-1)>>(uint(int64(uint64(s)>>48))%64))) & 1
a:
	m.G0 = l + 16
	if q != 0 {
		goto k
	}
	E = 0
	w = 0
	R = m.G0
	o = R - 16
	m.G0 = o
	if d == E {
		k = w
		goto b
	}
	if d&7 != 0 {
		k = w
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, _consts[1]))
	if F == 0 {
		goto l
	}
	j = F
m:
	if j == 0 {
		z = j
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	if ae != 0 {
		z = j
		goto d
	}
	if guarded && uint64(j+592) >= 1073741824 || !guarded && uint64(j+592)|(m.MemSize.Load()-uint64(j+592+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(j+592)))
	g = T
n:
	af = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if af == 0 {
		goto f
	}
	if guarded && uint64(d&-65536) >= 1073741824 || !guarded && uint64(d&-65536)|(m.MemSize.Load()-uint64(d&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(d&-65536)))
	if guarded && uint64(A+48) >= 1073741824 || !guarded && uint64(A+48)|(m.MemSize.Load()-uint64(A+48+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(A+48)))
	if V == g {
		goto f
	}
	if guarded && uint64(g+28) >= 1073741824 || !guarded && uint64(g+28)|(m.MemSize.Load()-uint64(g+28+1)) >= 1<<48 {
		panic(oob{})
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint64(g+28))))
	if ag&128 == 0 {
		k = w
		goto b
	}
f:
	if guarded && uint64(g+3728) >= 1073741824 || !guarded && uint64(g+3728)|(m.MemSize.Load()-uint64(g+3728+4)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int32)(unsafe.Add(a, uint64(g+3728)))
	if ah == 0 {
		k = w
		goto b
	}
	if guarded && uint64(d&-65536) >= 1073741824 || !guarded && uint64(d&-65536)|(m.MemSize.Load()-uint64(d&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(d&-65536)))
	if guarded && uint64(c+36) >= 1073741824 || !guarded && uint64(c+36)|(m.MemSize.Load()-uint64(c+36+1)) >= 1<<48 {
		panic(oob{})
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint64(c+36))))
	if ai&1 == 0 {
		k = w
		goto b
	}
	if guarded && uint64(c+16) >= 1073741824 || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	W = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(c+8) >= 1073741824 || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(c+8)))
	u = W * (d - X)
	if guarded && uint64(c+int64(uint64(u)>>51)&8184+352) >= 1073741824 || !guarded && uint64(c+int64(uint64(u)>>51)&8184+352)|(m.MemSize.Load()-uint64(c+int64(uint64(u)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(c+int64(uint64(u)>>51)&8184+352)))
	k = base.I32_wrap_i64(int64(uint64(Y^-1)>>(uint(int64(uint64(u)>>48))%64))) & 1
b:
	m.G0 = o + 16
	if k != 0 {
		goto o
	}
	G = d
p:
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = G
	if k != 0 {
		goto q
	}
	H = 1
r:
	m.StepsLeft = h
	return H
g:
	m.StepsLeft = h
	return 1
c:
	m.StepsLeft = h - 1
	L = Fn4772(m, x)
	a = m.M
	h = m.StepsLeft
	f = L
	goto j
h:
	n = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(l) >= 1073741824 || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = n
	B = 0
	if n == B {
		x = B
		goto c
	}
	if guarded && uint64(n+48) >= 1073741824 || !guarded && uint64(n+48)|(m.MemSize.Load()-uint64(n+48+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(n+48)))
	if r == 0 {
		x = B
		goto c
	}
	if guarded && uint64(r+24) >= 1073741824 || !guarded && uint64(r+24)|(m.MemSize.Load()-uint64(r+24+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(r+24)))
	i = J
	goto i
k:
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = 0
	m.StepsLeft = h
	return 2
d:
	m.StepsLeft = h - 1
	U = Fn4772(m, z)
	a = m.M
	h = m.StepsLeft
	g = U
	goto n
l:
	p = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(o) >= 1073741824 || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o)+8)) = p
	C = 0
	if p == C {
		z = C
		goto d
	}
	if guarded && uint64(p+48) >= 1073741824 || !guarded && uint64(p+48)|(m.MemSize.Load()-uint64(p+48+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(p+48)))
	if t == 0 {
		z = C
		goto d
	}
	if guarded && uint64(t+24) >= 1073741824 || !guarded && uint64(t+24)|(m.MemSize.Load()-uint64(t+24+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(t+24)))
	j = S
	goto m
o:
	G = E
	goto p
q:
	H = 2
	goto r
}
func Fn9048(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var c, d int64
	var b int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)))
	*(*int64)(unsafe.Add(a, uint64(l0))) = c | 8388608
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, _consts[1]))
	if d == 0 {
		b = 0
	} else {
		b = 2
	}
	return b
}
func Fn9051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var c, r, g, q, h, p, j, s, e, t, n, u, d, o, v, b int64
	var w, x, k, y, z int64
	var l, A, B, C, D, E, i int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l0)))
	if l3 == 0 {
		if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l2))) = c
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l1))) = c
		*(*int64)(unsafe.Add(a, uint64(l0))) = c
		m.StepsLeft = f
		return 0
	}
	l = 0
	r = m.G0
	g = r - 16
	m.G0 = g
	if c == 0 {
		i = l
		goto a
	}
	if c&7 != 0 {
		i = l
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, _consts[1]))
	if q == 0 {
		goto d
	}
	e = q
e:
	if e == 0 {
		n = e
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if A != 0 {
		n = e
		goto b
	}
	if guarded && uint64(e+592) >= 1073741824 || !guarded && uint64(e+592)|(m.MemSize.Load()-uint64(e+592+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(e+592)))
	d = t
f:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if B == 0 {
		goto c
	}
	if guarded && uint64(c&-65536) >= 1073741824 || !guarded && uint64(c&-65536)|(m.MemSize.Load()-uint64(c&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(c&-65536)))
	if guarded && uint64(o+48) >= 1073741824 || !guarded && uint64(o+48)|(m.MemSize.Load()-uint64(o+48+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(o+48)))
	if v == d {
		goto c
	}
	if guarded && uint64(d+28) >= 1073741824 || !guarded && uint64(d+28)|(m.MemSize.Load()-uint64(d+28+1)) >= 1<<48 {
		panic(oob{})
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint64(d+28))))
	if C&128 == 0 {
		i = l
		goto a
	}
c:
	if guarded && uint64(d+3728) >= 1073741824 || !guarded && uint64(d+3728)|(m.MemSize.Load()-uint64(d+3728+4)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int32)(unsafe.Add(a, uint64(d+3728)))
	if D == 0 {
		i = l
		goto a
	}
	if guarded && uint64(c&-65536) >= 1073741824 || !guarded && uint64(c&-65536)|(m.MemSize.Load()-uint64(c&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(c&-65536)))
	if guarded && uint64(b+36) >= 1073741824 || !guarded && uint64(b+36)|(m.MemSize.Load()-uint64(b+36+1)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint64(b+36))))
	if E&1 == 0 {
		i = l
		goto a
	}
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if guarded && uint64(b+8) >= 1073741824 || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(b+8)))
	k = w * (c - x)
	if guarded && uint64(b+int64(uint64(k)>>51)&8184+352) >= 1073741824 || !guarded && uint64(b+int64(uint64(k)>>51)&8184+352)|(m.MemSize.Load()-uint64(b+int64(uint64(k)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(b+int64(uint64(k)>>51)&8184+352)))
	i = base.I32_wrap_i64(int64(uint64(y^-1)>>(uint(int64(uint64(k)>>48))%64))) & 1
a:
	m.G0 = g + 16
	if i != 0 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = z
	m.StepsLeft = f
	return 1
b:
	m.StepsLeft = f - 1
	u = Fn4772(m, n)
	a = m.M
	f = m.StepsLeft
	d = u
	goto f
d:
	h = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = h
	p = 0
	if h == p {
		n = p
		goto b
	}
	if guarded && uint64(h+48) >= 1073741824 || !guarded && uint64(h+48)|(m.MemSize.Load()-uint64(h+48+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(h+48)))
	if j == 0 {
		n = p
		goto b
	}
	if guarded && uint64(j+24) >= 1073741824 || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(j+24)))
	e = s
	goto e
g:
	if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l2))) = 0
	m.StepsLeft = f
	return 2
}
func Fn9052(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	c := m.M
	var b int64
	var a int32
	if l3 != 0 {
		goto b
	}
a:
	a = 1
c:
	return a
b:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)))
	if b == l2 {
		a = 2
		goto c
	}
	goto a
	goto a
}
func Fn9064(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	d := m.M
	var g, h, e, a, c, f int64
	var i int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(d, uint64(l0)))
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(d, uint64(l0+8)))
	e = g + h<<3
	if uint64(l1) < uint64(e) {
		goto a
	}
b:
	m.StepsLeft = b
	return 0
a:
	if guarded {
		if uint64(l1)+32 >= 1073741824 {
			panic(oob{})
		}
	}
	a = l1
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(a+32)|(m.MemSize.Load()-uint64(a+32+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(d, uint64(a+32)))
	if guarded && uint64(c) >= 1073741824 || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint8)(unsafe.Add(d, uint64(c))))
	if i&128 == 0 {
		goto d
	}
	f = a + 56
	if uint64(f) < uint64(e) {
		a = f
		goto c
	}
	goto b
d:
	m.StepsLeft = b
	return a
}
func Fn9084(m *base.Module, l0 int64) int64 {
	c := m.M
	var a, b int64
	if guarded && uint64(l0+128) >= 1073741824 || !guarded && uint64(l0+128)|(m.MemSize.Load()-uint64(l0+128+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(l0+128)))
	if a != -1 {
		b = a
	} else {
		b = 0
	}
	return b
}
func Fn9102(m *base.Module) int64 {
	c := m.M
	var d, f, a, g, b, h, e int64
	d = m.G0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, _consts[1]))
	if f != 0 {
		e = f
	} else {
		a = *(*int64)(unsafe.Add(c, _consts[2]))
		if guarded && uint64(d-16) >= 1073741824 || !guarded && uint64(d-16)|(m.MemSize.Load()-uint64(d-16+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(d-16)+8)) = a
		g = 0
		if guarded && uint64(a+48) >= 1073741824 || !guarded && uint64(a+48)|(m.MemSize.Load()-uint64(a+48+8)) >= 1<<48 {
			panic(oob{})
		}
		b = *(*int64)(unsafe.Add(c, uint64(a+48)))
		if b == g {
			e = g
		} else {
			if guarded && uint64(b+24) >= 1073741824 || !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(c, uint64(b+24)))
			e = h
		}
	}
	return e + 560
}
func Fn9111(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	return 0
}
func Fn9172(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, k, d, l, j, e, i, f, n, c, o, h, p int64
	var q int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l0)))
	k = m.G0
	d = k - 16
	m.G0 = d
	if g == 0 {
		goto b
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, _consts[76]))
	if l != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn10237(m, g)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, _consts[1]))
	if j == 0 {
		goto d
	}
	c = j
e:
	if c == 0 {
		h = c
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q != 0 {
		h = c
		goto a
	}
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(c+592)))
	m.StepsLeft = b - 1
	Fn4860(m, o, g)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	p = Fn4772(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4860(m, p, g)
	a = m.M
	b = m.StepsLeft
	goto b
d:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	i = 0
	if e == i {
		h = i
		goto a
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if f == 0 {
		h = i
		goto a
	}
	if guarded && uint64(f+24) >= 1073741824 || !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(f+24)))
	c = n
	goto e
}
func Fn9199(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32 {
	b := m.M
	var a int32
	if l3 != 0 {
		a = 1
	} else {
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(b, uint64(l1))) = 20
		a = 0
	}
	return a
}
func Fn9203(m *base.Module, l0 int64) {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[165]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[2])) = l0
	return
}
func Fn9206(m *base.Module) {
	a := m.M
	var b, c int64
	_ = b
	b = 28619728
	if !guarded && m.MemSize.Load() < uint64(_consts[76]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, _consts[224]))
	*(*int64)(unsafe.Add(a, _consts[224])) = c + 1
	return
}
func Fn9209(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, b, c, f, e int64
	var g int32
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(d, uint64(l0+16)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(d, uint64(a))))
	if g&2 != 0 {
		e = 0
	} else {
		b = 8
		if guarded && uint64(a-b) >= 1073741824 || !guarded && uint64(a-b)|(m.MemSize.Load()-uint64(a-b+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(d, uint64(a-b)))
		if guarded && uint64(c&-4+b) >= 1073741824 || !guarded && uint64(c&-4+b)|(m.MemSize.Load()-uint64(c&-4+b+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(d, uint64(c&-4+b)))
		e = f
	}
	return e
}
func Fn9241(m *base.Module, l0 int64) {
	c := m.M
	var b, a, d int64
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+16)))
	if guarded && uint64(b+32) >= 1073741824 || !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(b+32)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a)))
	*(*int64)(unsafe.Add(c, uint64(a))) = d | 4096
	return
}
func Fn9249(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var d, a, e, c int64
	if base.I32_wrap_i64(l1)&1 == 0 {
		if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
			panic(oob{})
		}
		d = *(*int64)(unsafe.Add(b, uint64(l2)))
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
			panic(oob{})
		}
		a = int64(*(*uint8)(unsafe.Add(b, uint64(l1))))
		if 5 <= uint64(a) {
			if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
				panic(oob{})
			}
			e = *(*int64)(unsafe.Add(b, uint64(a<<4+27909880)))
			c = e<<3 + 40
		} else {
			c = 40
		}
		*(*int64)(unsafe.Add(b, uint64(l2))) = d + (c + int64(16)<<(uint(a)%64))
	} else {
	}
	return 0
}
func Fn9255(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a, d int64
	if guarded && uint64(l0+48) >= 1073741824 || !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0+48)))
	if guarded && uint64(b+72) >= 1073741824 || !guarded && uint64(b+72)|(m.MemSize.Load()-uint64(b+72+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(c, uint64(b+72)))
	if a == 0 {
		return 448
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+4)) >= 1<<48 {
		panic(oob{})
	}
	d = int64(*(*int32)(unsafe.Add(c, uint64(a))))
	return d*12 + 472
}
func Fn9256(m *base.Module, l0 int64) {
	b := m.M
	var a int64
	a = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0))) = a
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0)+8)) = a
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0+16))) = a
	return
}
func Fn9260(m *base.Module, l0 int64) int64 {
	c := m.M
	var b int32
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[225]) {
		panic(oob{})
	}
	b = int32(*(*uint8)(unsafe.Add(c, _consts[0])))
	if b != 0 {
		a = 20
	} else {
		a = 0
	}
	return a
}
func Fn9261(m *base.Module, l0 int64, l1 int64) int64 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[225]) {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(base.B2i32(l1&-5 != 0))
	return l1
}
func Fn9277(m *base.Module) int64 {
	c := m.M
	var d, f, a, g, b, h, e int64
	d = m.G0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, _consts[1]))
	if f != 0 {
		e = f
	} else {
		a = *(*int64)(unsafe.Add(c, _consts[2]))
		if guarded && uint64(d-16) >= 1073741824 || !guarded && uint64(d-16)|(m.MemSize.Load()-uint64(d-16+16)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(c, uint64(d-16)+8)) = a
		g = 0
		if guarded && uint64(a+48) >= 1073741824 || !guarded && uint64(a+48)|(m.MemSize.Load()-uint64(a+48+8)) >= 1<<48 {
			panic(oob{})
		}
		b = *(*int64)(unsafe.Add(c, uint64(a+48)))
		if b == g {
			e = g
		} else {
			if guarded && uint64(b+24) >= 1073741824 || !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
				panic(oob{})
			}
			h = *(*int64)(unsafe.Add(c, uint64(b+24)))
			e = h
		}
	}
	return e + 568
}
func Fn9381(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.M
	var b, c int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*int32)(unsafe.Add(a, uint64(l0))))
	*(*int64)(unsafe.Add(a, uint64(l1))) = b + c<<4 + 16
	return 0
}
func Fn9384(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+16)))
	return a << 3
}
func Fn9385(m *base.Module, l0 int64) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, h, u, n, q, v, i, o, w, e, r, f, j, x, d, p int64
	var y, z, g, b, k, A, B, s, t, C int64
	var D, E, F int32
	l = 0
	h = l0 + 8
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(h)))
	if u != l {
		goto e
	}
f:
	m.StepsLeft = c
	return
e:
	if guarded {
		if uint64(l0) >= 1073741824 {
			panic(oob{})
		}
	}
	n = l
	q = l
g:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(l0)))
	i = v + n
	o = 0
	w = m.G0
	e = w - 16
	m.G0 = e
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, _consts[1]))
	if r == o {
		goto h
	}
	d = r
i:
	if d != 0 {
		goto j
	}
b:
	p = d
c:
	m.StepsLeft = c - 1
	y = Fn4772(m, p)
	a = m.M
	c = m.StepsLeft
	g = y
k:
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(i)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if E == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(k+48) >= 1073741824 || !guarded && uint64(k+48)|(m.MemSize.Load()-uint64(k+48+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(k+48)))
	if A == g {
		goto d
	}
	if guarded && uint64(g+28) >= 1073741824 || !guarded && uint64(g+28)|(m.MemSize.Load()-uint64(g+28+1)) >= 1<<48 {
		panic(oob{})
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint64(g+28))))
	if F&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(b)))
	if B&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if s == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = s
a:
	m.G0 = e + 16
	t = q + 1
	C = *(*int64)(unsafe.Add(a, uint64(h)))
	if uint64(t) < uint64(C) {
		n = n + 8
		q = t
		goto g
	}
	goto f
l:
	if guarded && uint64(d+592) >= 1073741824 || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(d+592)))
	g = z
	goto k
h:
	f = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(e) >= 1073741824 || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = f
	if f == 0 {
		p = o
		goto c
	}
	if guarded && uint64(f+48) >= 1073741824 || !guarded && uint64(f+48)|(m.MemSize.Load()-uint64(f+48+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(f+48)))
	if j == 0 {
		p = o
		goto c
	}
	if guarded && uint64(j+24) >= 1073741824 || !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(j+24)))
	d = x
	goto i
j:
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D == 0 {
		goto l
	}
	goto b
	goto b
}
func Fn9425(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, d, e, a int64
	var f int32
	b = 4
	if l0 == 0 {
		a = b
	} else {
		if l0&7 != 0 {
			a = b
		} else {
			if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
				panic(oob{})
			}
			d = *(*int64)(unsafe.Add(c, uint64(l0)))
			if d&31 != 26 {
				a = b
			} else {
				if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+4)) >= 1<<48 {
					panic(oob{})
				}
				f = *(*int32)(unsafe.Add(c, uint64(l0+24)))
				if f != 2 {
					a = b
				} else {
					if d&262144 != 0 {
						a = b
					} else {
						e = *(*int64)(unsafe.Add(c, uint64(l0+8)))
						a = e
					}
				}
			}
		}
	}
	return a
}
func Fn9429(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	c := m.M
	var f, g, a, d int64
	var e int32
	if l0 == 0 {
		goto a
	}
	if l0&7 != 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(l0)))
	if f&31 != 12 {
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l0+24)))
	a = g & -2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a == 27921384 {
		e = 1
		goto c
	}
	if guarded && uint64(a+104) >= 1073741824 || !guarded && uint64(a+104)|(m.MemSize.Load()-uint64(a+104+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a+104)))
	if d != 0 {
		a = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = b
	return e
}
func Fn9433(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	c := m.M
	var f, g, a, d int64
	var e int32
	if l0 == 0 {
		goto a
	}
	if l0&7 != 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(l0)))
	if f&31 != 12 {
		goto a
	}
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l0+24)))
	a = g & -2
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a == 27921512 {
		e = 1
		goto c
	}
	if guarded && uint64(a+104) >= 1073741824 || !guarded && uint64(a+104)|(m.MemSize.Load()-uint64(a+104+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a+104)))
	if d != 0 {
		a = d
		goto b
	}
a:
	e = 0
c:
	m.StepsLeft = b
	return e
}
func Fn9464(m *base.Module, l0 int64) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var h, k, p, d, n, e, i, q, c, l, r, s, f, b, j, t int64
	var u, o int64
	var v, w, x int32
	h = l0 + 8
	k = 0
	p = m.G0
	d = p - 16
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, _consts[1]))
	if n == k {
		goto e
	}
	c = n
f:
	if c != 0 {
		goto g
	}
b:
	l = c
c:
	m.StepsLeft = g - 1
	r = Fn4772(m, l)
	a = m.M
	g = m.StepsLeft
	f = r
h:
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(h)))
	if b == 0 {
		goto a
	}
	if b&7 != 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if w == 0 {
		goto d
	}
	if guarded && uint64(b&-65536) >= 1073741824 || !guarded && uint64(b&-65536)|(m.MemSize.Load()-uint64(b&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(b&-65536)))
	if guarded && uint64(j+48) >= 1073741824 || !guarded && uint64(j+48)|(m.MemSize.Load()-uint64(j+48+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(j+48)))
	if t == f {
		goto d
	}
	if guarded && uint64(f+28) >= 1073741824 || !guarded && uint64(f+28)|(m.MemSize.Load()-uint64(f+28+1)) >= 1<<48 {
		panic(oob{})
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint64(f+28))))
	if x&128 == 0 {
		goto a
	}
d:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(b)))
	if u&31 != 30 {
		goto a
	}
	if !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if o == b {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = o
a:
	m.G0 = d + 16
	m.StepsLeft = g
	return
i:
	if guarded && uint64(c+592) >= 1073741824 || !guarded && uint64(c+592)|(m.MemSize.Load()-uint64(c+592+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(c+592)))
	f = s
	goto h
e:
	e = *(*int64)(unsafe.Add(a, _consts[2]))
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = e
	if e == 0 {
		l = k
		goto c
	}
	if guarded && uint64(e+48) >= 1073741824 || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if i == 0 {
		l = k
		goto c
	}
	if guarded && uint64(i+24) >= 1073741824 || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(i+24)))
	c = q
	goto f
g:
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if v == 0 {
		goto i
	}
	goto b
	goto b
}
func Fn9476(m *base.Module) {
	b := m.M
	var a int64
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, _consts[1]))
	if a != 0 {
	} else {
	}
	return
}
func Fn9483(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	g := m.M
	var c, d, b, e, f int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(g, uint64(l0)))
	if c == 0 {
		m.StepsLeft = a
		return 0
	}
	d = 0
	b = c
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		e = d + 48
		if guarded && uint64(b+24) >= 1073741824 || !guarded && uint64(b+24)|(m.MemSize.Load()-uint64(b+24+8)) >= 1<<48 {
			panic(oob{})
		}
		f = *(*int64)(unsafe.Add(g, uint64(b+24)))
		if f != 0 {
			d = e
			b = f
			continue
		}
		break
		break
	}
	m.StepsLeft = a
	return e
}
func Fn9554(m *base.Module, l0 int64) int64 {
	var a int64
	a = 3
	return l0<<(uint(a)%64) | int64(uint64(l0)>>11) ^ int64(uint64(l0)>>(uint(a)%64))
}
func Fn9556(m *base.Module, l0 int64) int64 {
	c := m.M
	var b, a, e, d int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(c, uint64(l0)))
	if b == 0 {
		return 0
	}
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint8)(unsafe.Add(c, uint64(b))))
	if 5 <= uint64(a) {
		if guarded && uint64(a<<4+27909880) >= 1073741824 || !guarded && uint64(a<<4+27909880)|(m.MemSize.Load()-uint64(a<<4+27909880+8)) >= 1<<48 {
			panic(oob{})
		}
		e = *(*int64)(unsafe.Add(c, uint64(a<<4+27909880)))
		d = e << 3
	} else {
		d = 0
	}
	return d + int64(24)<<(uint(a)%64) + 40
}
func Fn9560(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	var b, t, u, v, f, w, g, d, h, x, y, o, i, z, c, A int64
	var B, C, j, D, k, e, l, E, F, p, n, G int64
	var H, I, J, K, L, N, O, q, P, Q, R, S, T, U, V, r int32
	var s int32
	if l0 == 0 {
		goto a
	}
	if l0&7 != 0 {
		goto a
	}
	if guarded && uint64(l0&-65536) >= 1073741824 || !guarded && uint64(l0&-65536)|(m.MemSize.Load()-uint64(l0&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0&-65536)))
	if !guarded && m.MemSize.Load() < uint64(_consts[166]) {
		panic(oob{})
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if H == 0 {
		goto c
	}
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if t == l2 {
		goto c
	}
	if guarded && uint64(l2+28) >= 1073741824 || !guarded && uint64(l2+28)|(m.MemSize.Load()-uint64(l2+28+1)) >= 1<<48 {
		panic(oob{})
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint64(l2+28))))
	if I&128 == 0 {
		goto a
	}
c:
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if guarded && uint64(b+8) >= 1073741824 || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(b+8)))
	f = u * (l0 - v)
	if guarded && uint64(b+int64(uint64(f)>>51)&8184+352) >= 1073741824 || !guarded && uint64(b+int64(uint64(f)>>51)&8184+352)|(m.MemSize.Load()-uint64(b+int64(uint64(f)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(b+int64(uint64(f)>>51)&8184+352)))
	if int64(uint64(w)>>(uint(int64(uint64(f)>>48))%64))&1 == 0 {
		goto e
	}
	if guarded && uint64(l2+2600) >= 1073741824 || !guarded && uint64(l2+2600)|(m.MemSize.Load()-uint64(l2+2600+1)) >= 1<<48 {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint64(l2+2600))))
	if J != 1 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if K&32 != 0 {
		goto a
	}
	if !guarded && uint64(l2+2608)|(m.MemSize.Load()-uint64(l2+2608+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(a, uint64(l2+2608)))
	if guarded && uint64(g&-65536) >= 1073741824 || !guarded && uint64(g&-65536)|(m.MemSize.Load()-uint64(g&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(g&-65536)))
	h = d + 36
	if guarded && uint64(h) >= 1073741824 || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	N = L | 2
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(N)
	O = 0
	*(*uint8)(unsafe.Add(a, uint64(l2+2600))) = uint8(O)
	if guarded && uint64(d+16) >= 1073741824 || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(d+16)))
	if guarded && uint64(d+8) >= 1073741824 || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(d+8)))
	o = x * (g - y)
	i = d + int64(uint64(o)>>51)&8184 + 1120
	if guarded && uint64(i) >= 1073741824 || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(i)))
	*(*int64)(unsafe.Add(a, uint64(i))) = z | int64(1)<<(uint(int64(uint64(o)>>48))%64)
a:
	q = 1
f:
	if q != 0 {
		goto g
	}
h:
	s = 2
i:
	return s
e:
	q = 0
	goto f
g:
	if l1 == 0 {
		goto b
	}
	if l1&7 != 0 {
		goto b
	}
	if guarded && uint64(l1&-65536) >= 1073741824 || !guarded && uint64(l1&-65536)|(m.MemSize.Load()-uint64(l1&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1&-65536)))
	if !guarded && m.MemSize.Load() < uint64(_consts[166]) {
		panic(oob{})
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if P == 0 {
		goto d
	}
	if guarded && uint64(c+48) >= 1073741824 || !guarded && uint64(c+48)|(m.MemSize.Load()-uint64(c+48+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(c+48)))
	if A == l2 {
		goto d
	}
	if guarded && uint64(l2+28) >= 1073741824 || !guarded && uint64(l2+28)|(m.MemSize.Load()-uint64(l2+28+1)) >= 1<<48 {
		panic(oob{})
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(l2+28))))
	if Q&128 == 0 {
		goto b
	}
d:
	if guarded && uint64(c+16) >= 1073741824 || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(c+8) >= 1073741824 || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(c+8)))
	j = B * (l1 - C)
	if guarded && uint64(c+int64(uint64(j)>>51)&8184+352) >= 1073741824 || !guarded && uint64(c+int64(uint64(j)>>51)&8184+352)|(m.MemSize.Load()-uint64(c+int64(uint64(j)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	D = *(*int64)(unsafe.Add(a, uint64(c+int64(uint64(j)>>51)&8184+352)))
	if int64(uint64(D)>>(uint(int64(uint64(j)>>48))%64))&1 == 0 {
		goto j
	}
	if guarded && uint64(l2+2600) >= 1073741824 || !guarded && uint64(l2+2600)|(m.MemSize.Load()-uint64(l2+2600+1)) >= 1<<48 {
		panic(oob{})
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint64(l2+2600))))
	if R != 1 {
		goto b
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint64(l1))))
	if S&32 != 0 {
		goto b
	}
	if !guarded && uint64(l2+2608)|(m.MemSize.Load()-uint64(l2+2608+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(l2+2608)))
	if guarded && uint64(k&-65536) >= 1073741824 || !guarded && uint64(k&-65536)|(m.MemSize.Load()-uint64(k&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(k&-65536)))
	l = e + 36
	if guarded && uint64(l) >= 1073741824 || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	U = T | 2
	*(*uint8)(unsafe.Add(a, uint64(l))) = uint8(U)
	V = 0
	*(*uint8)(unsafe.Add(a, uint64(l2+2600))) = uint8(V)
	if guarded && uint64(e+16) >= 1073741824 || !guarded && uint64(e+16)|(m.MemSize.Load()-uint64(e+16+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(e+16)))
	if guarded && uint64(e+8) >= 1073741824 || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(e+8)))
	p = E * (k - F)
	n = e + int64(uint64(p)>>51)&8184 + 1120
	if guarded && uint64(n) >= 1073741824 || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int64)(unsafe.Add(a, uint64(n)))
	*(*int64)(unsafe.Add(a, uint64(n))) = G | int64(1)<<(uint(int64(uint64(p)>>48))%64)
b:
	r = 1
k:
	if r != 0 {
		s = 0
		goto i
	}
	goto h
j:
	r = 0
	goto k
}
func Fn9565(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.M
	var b, k, l, n, d, o, e, c, f, p, q, h, g, r int64
	var s, t, u, v, w, x, y, i, j int32
	if l0 == 0 {
		goto a
	}
	if l0&7 != 0 {
		goto a
	}
	if guarded && uint64(l0&-65536) >= 1073741824 || !guarded && uint64(l0&-65536)|(m.MemSize.Load()-uint64(l0&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0&-65536)))
	if !guarded && m.MemSize.Load() < uint64(_consts[166]) {
		panic(oob{})
	}
	s = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	if s == 0 {
		goto b
	}
	if guarded && uint64(b+48) >= 1073741824 || !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if k == l2 {
		goto b
	}
	if guarded && uint64(l2+28) >= 1073741824 || !guarded && uint64(l2+28)|(m.MemSize.Load()-uint64(l2+28+1)) >= 1<<48 {
		panic(oob{})
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint64(l2+28))))
	if t&128 == 0 {
		goto a
	}
b:
	if guarded && uint64(b+16) >= 1073741824 || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(b+16)))
	if guarded && uint64(b+8) >= 1073741824 || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(b+8)))
	d = l * (l0 - n)
	if guarded && uint64(b+int64(uint64(d)>>51)&8184+352) >= 1073741824 || !guarded && uint64(b+int64(uint64(d)>>51)&8184+352)|(m.MemSize.Load()-uint64(b+int64(uint64(d)>>51)&8184+352+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(b+int64(uint64(d)>>51)&8184+352)))
	if int64(uint64(o)>>(uint(int64(uint64(d)>>48))%64))&1 == 0 {
		goto c
	}
	if guarded && uint64(l2+2600) >= 1073741824 || !guarded && uint64(l2+2600)|(m.MemSize.Load()-uint64(l2+2600+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l2+2600))))
	if u != 1 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if v&32 != 0 {
		goto a
	}
	if !guarded && uint64(l2+2608)|(m.MemSize.Load()-uint64(l2+2608+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l2+2608)))
	if guarded && uint64(e&-65536) >= 1073741824 || !guarded && uint64(e&-65536)|(m.MemSize.Load()-uint64(e&-65536+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(e&-65536)))
	f = c + 36
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint64(f))))
	x = w | 2
	*(*uint8)(unsafe.Add(a, uint64(f))) = uint8(x)
	y = 0
	*(*uint8)(unsafe.Add(a, uint64(l2+2600))) = uint8(y)
	if guarded && uint64(c+16) >= 1073741824 || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(c+16)))
	if guarded && uint64(c+8) >= 1073741824 || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(c+8)))
	h = p * (e - q)
	g = c + int64(uint64(h)>>51)&8184 + 1120
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(g)))
	*(*int64)(unsafe.Add(a, uint64(g))) = r | int64(1)<<(uint(int64(uint64(h)>>48))%64)
a:
	i = 1
d:
	if i != 0 {
		goto e
	}
	j = 2
f:
	return j
c:
	i = 0
	goto d
e:
	j = 0
	goto f
}
func Fn9583(m *base.Module, l0 int32) int32 {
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
func Fn9593(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	g := m.M
	var d, a, c, f, e int64
	var h int32
	d = 0
	if l1 <= d {
		e = d
		goto a
	}
	if guarded {
		if uint64(l0) >= 1073741824 {
			panic(oob{})
		}
	}
	a = d
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+a)|(m.MemSize.Load()-uint64(l0+a+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(g, uint64(l0+a))))
	if guarded && uint64(c+27922784) >= 1073741824 || !guarded && uint64(c+27922784)|(m.MemSize.Load()-uint64(c+27922784+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(g, uint64(c+27922784))))
	if h&1 == 0 {
		e = a
		goto a
	}
	f = a + 1
	if l1 != f {
		a = f
		goto b
	}
	e = l1
a:
	m.StepsLeft = b
	return e
}
func Fn9594(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.StepsLeft
	g := m.M
	var d, a, c, f, e int64
	var h int32
	d = 0
	if l1 <= d {
		e = d
		goto a
	}
	if guarded {
		if uint64(l0) >= 1073741824 {
			panic(oob{})
		}
	}
	a = d
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+a)|(m.MemSize.Load()-uint64(l0+a+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int64(*(*uint8)(unsafe.Add(g, uint64(l0+a))))
	if guarded && uint64(c+27922784) >= 1073741824 || !guarded && uint64(c+27922784)|(m.MemSize.Load()-uint64(c+27922784+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(g, uint64(c+27922784))))
	if h&4 == 0 {
		e = a
		goto a
	}
	f = a + 1
	if l1 != f {
		a = f
		goto b
	}
	e = l1
a:
	m.StepsLeft = b
	return e
}
func Fn9599(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0&248 == 48)
}
func Fn9600(m *base.Module, l0 int32) int32 {
	return base.B2i32(uint32((l0-48)&255) < 10)
}
func Fn9601(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	if guarded && uint64(base.I64_extend_i32_u(l0)+27923040) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)+27923040)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)+27923040+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(base.I64_extend_i32_u(l0)+27923040))))
	return int32(uint32(a&64) >> 6)
}
func Fn9610(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	return a
}
func Fn9612(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	var b int64
	if guarded && uint64(l1+8) >= 1073741824 || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = b
	return
}
func Fn9613(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	var c int32
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint32)(unsafe.Add(b, uint64(l0+16))))
	if guarded && uint64(a<<4+27923304) >= 1073741824 || !guarded && uint64(a<<4+27923304)|(m.MemSize.Load()-uint64(a<<4+27923304+1)) >= 1<<48 {
		panic(oob{})
	}
	c = int32(*(*uint8)(unsafe.Add(b, uint64(a<<4+27923304))))
	return c
}
func Fn9645(m *base.Module, l0 int32) int64 {
	d := m.M
	var a int32
	var c, b int64
	a = l0 - 1
	if uint32(a&65535) <= 151 {
		if guarded && uint64(base.I64_extend_i32_u(a)&65535<<3) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(a)&65535<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(a)&65535<<3+int64(_consts[226]))) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(d, uint64(base.I64_extend_i32_u(a)&65535<<3)+uint64(_consts[227])))
		b = c
	} else {
		b = 25405320
	}
	return b
}
func Fn9687(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = 4336
	if !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = l1
	return
}
func Fn9688(m *base.Module, l0 int64) int64 {
	return l0 + 16
}
func Fn9689(m *base.Module, l0 int64, l1 int64, l2 int64) {
	b := m.M
	var a int64
	a = l0 + 16
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = l2
	*(*int64)(unsafe.Add(b, uint64(a))) = l1
	return
}
func Fn9690(m *base.Module, l0 int64, l1 int64, l2 int64) {
	b := m.M
	var a int64
	a = l0 + 40
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(a)+8)) = l2
	*(*int64)(unsafe.Add(b, uint64(a))) = l1
	return
}
func Fn9691(m *base.Module, l0 int64, l1 int32) {
	a := m.M
	if guarded && uint64(l0+32) >= 1073741824 || !guarded && uint64(l0+32)|(m.MemSize.Load()-uint64(l0+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+32))) = l1
	return
}
func Fn9692(m *base.Module, l0 int64, l1 int32) {
	b := m.M
	var a int32
	if l1 != 0 {
		a = 1
	} else {
		a = -1
	}
	if guarded && uint64(l0+85) >= 1073741824 || !guarded && uint64(l0+85)|(m.MemSize.Load()-uint64(l0+85+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0+85))) = uint8(a)
	return
}
func Fn9693(m *base.Module, l0 int64, l1 int32) {
	b := m.M
	var a int32
	a = l1
	if guarded && uint64(l0+84) >= 1073741824 || !guarded && uint64(l0+84)|(m.MemSize.Load()-uint64(l0+84+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0+84))) = uint8(a)
	return
}
func Fn9695(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	c := m.M
	var d, g, l, h, i, e, n, o, a, b int32
	var j, k, p int64
	d = 0
	g = 4
	if l1 == 0 {
		a = g
		goto a
	}
	if l2 == 3 {
		goto e
	}
	if uint64(l2) < 5 {
		b = d
		goto b
	}
	j = 4
	k = l2 - j
	m.StepsLeft = f - 1
	p = Fn9596(m, l1+j, k)
	c = m.M
	f = m.StepsLeft
	if p != k {
		goto d
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int32)(unsafe.Add(c, uint64(l1)))
	if e <= 775106098 {
		goto f
	}
	if e == 775106099 {
		goto g
	}
	if e == 775237171 {
		goto c
	}
	if e != 775171635 {
		goto d
	}
h:
	a = 2
a:
	if guarded && uint64(l0+80) >= 1073741824 || !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(l0+80))) = a
	b = 1
b:
	m.StepsLeft = f
	return b
c:
	a = 3
	goto a
d:
	if l2 != 6 {
		b = d
		goto b
	}
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(c, uint64(l1)))
	if n != 1702125932 {
		b = d
		goto b
	}
	if !guarded && uint64(l1+2)|(m.MemSize.Load()-uint64(l1+2+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(c, uint64(l1+2)))
	if o == 1953719668 {
		a = g
		goto a
	}
	b = d
	goto b
e:
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+2)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint16)(unsafe.Add(c, uint64(l1))))
	switch l - 11827 {
	case 0:
		goto i
	case 1:
	default:
		b = d
		goto b
	}
	if !guarded && uint64(l1+1)|(m.MemSize.Load()-uint64(l1+1+2)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint16)(unsafe.Add(c, uint64(l1+1))))
	if i == 12590 {
		a = g
		goto a
	}
	if i != 12334 {
		b = d
		goto b
	}
	goto c
i:
	if !guarded && uint64(l1+1)|(m.MemSize.Load()-uint64(l1+1+2)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint16)(unsafe.Add(c, uint64(l1+1))))
	if h == 13102 {
		goto j
	}
	if h == 13614 {
		goto c
	}
	if h == 13358 {
		goto h
	}
	b = d
	goto b
j:
	a = 1
	goto a
f:
	if e == 774909492 {
		goto c
	}
	if e == 774975028 {
		a = g
		goto a
	}
	goto d
g:
	a = 1
	goto a
}
func Fn9696(m *base.Module, l0 int64, l1 int64) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	c := m.M
	var d, h, n, i, j, e, o, p, a, b int32
	var q, f, k, l, r int64
	d = 0
	q = m.G0
	f = q - 16
	m.G0 = f
	h = 4
	if l0 == 0 {
		a = h
		goto a
	}
	if l1 == 3 {
		goto e
	}
	if uint64(l1) < 5 {
		b = d
		goto b
	}
	k = 4
	l = l1 - k
	m.StepsLeft = g - 1
	r = Fn9596(m, l0+k, l)
	c = m.M
	g = m.StepsLeft
	if r != l {
		goto d
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int32)(unsafe.Add(c, uint64(l0)))
	if e <= 775106098 {
		goto f
	}
	if e == 775106099 {
		goto g
	}
	if e == 775237171 {
		goto c
	}
	if e != 775171635 {
		goto d
	}
h:
	a = 2
a:
	if guarded && uint64(f+12) >= 1073741824 || !guarded && uint64(f+12)|(m.MemSize.Load()-uint64(f+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(c, uint64(f+12))) = a
	b = 1
b:
	m.G0 = f + 16
	m.StepsLeft = g
	return b
c:
	a = 3
	goto a
d:
	if l1 != 6 {
		b = d
		goto b
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int32)(unsafe.Add(c, uint64(l0)))
	if o != 1702125932 {
		b = d
		goto b
	}
	if !guarded && uint64(l0+2)|(m.MemSize.Load()-uint64(l0+2+4)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int32)(unsafe.Add(c, uint64(l0+2)))
	if p == 1953719668 {
		a = h
		goto a
	}
	b = d
	goto b
e:
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint16)(unsafe.Add(c, uint64(l0))))
	switch n - 11827 {
	case 0:
		goto i
	case 1:
	default:
		b = d
		goto b
	}
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+2)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint16)(unsafe.Add(c, uint64(l0+1))))
	if j == 12590 {
		a = h
		goto a
	}
	if j != 12334 {
		b = d
		goto b
	}
	goto c
i:
	if !guarded && uint64(l0+1)|(m.MemSize.Load()-uint64(l0+1+2)) >= 1<<48 {
		panic(oob{})
	}
	i = int32(*(*uint16)(unsafe.Add(c, uint64(l0+1))))
	if i == 13102 {
		goto j
	}
	if i == 13614 {
		goto c
	}
	if i == 13358 {
		goto h
	}
	b = d
	goto b
j:
	a = 1
	goto a
f:
	if e == 774909492 {
		goto c
	}
	if e == 774975028 {
		a = h
		goto a
	}
	goto d
g:
	a = 1
	goto a
}
func Fn9697(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+80) >= 1073741824 || !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+80))) = 1
	return
}
func Fn9698(m *base.Module, l0 int64) {
	a := m.M
	if guarded && uint64(l0+80) >= 1073741824 || !guarded && uint64(l0+80)|(m.MemSize.Load()-uint64(l0+80+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0+80))) = 4
	return
}
func Fn9699(m *base.Module, l0 int64, l1 int32) {
	b := m.M
	var a int32
	a = l1
	if guarded && uint64(l0+88) >= 1073741824 || !guarded && uint64(l0+88)|(m.MemSize.Load()-uint64(l0+88+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0+88))) = uint8(a)
	return
}
func Fn9700(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+90) >= 1073741824 || !guarded && uint64(l0+90)|(m.MemSize.Load()-uint64(l0+90+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*uint8)(unsafe.Add(b, uint64(l0+90))))
	return a
}
func Fn9701(m *base.Module, l0 int64, l1 int32) {
	b := m.M
	var a int32
	a = l1
	if guarded && uint64(l0+86) >= 1073741824 || !guarded && uint64(l0+86)|(m.MemSize.Load()-uint64(l0+86+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0+86))) = uint8(a)
	return
}
func Fn9702(m *base.Module, l0 int64, l1 int64) {
	a := m.M
	if guarded && uint64(l0+56) >= 1073741824 || !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = l1
	return
}
func Fn9704(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+72) >= 1073741824 || !guarded && uint64(l0+72)|(m.MemSize.Load()-uint64(l0+72+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+72)))
	return a + l1*24
}
func Fn9706(m *base.Module, l0 int64, l1 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+8)))
	return a + l1<<4
}
func Fn9707(m *base.Module, l0 int64, l1 int32) {
	b := m.M
	var a int32
	a = l1
	if guarded && uint64(l0+16) >= 1073741824 || !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l0+16))) = uint8(a)
	return
}
func Fn9710(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+264) >= 1073741824 || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+264)))
	return a
}
func Fn9711(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+272) >= 1073741824 || !guarded && uint64(l0+272)|(m.MemSize.Load()-uint64(l0+272+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+272)))
	return a
}
func Fn9712(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+760) >= 1073741824 || !guarded && uint64(l0+760)|(m.MemSize.Load()-uint64(l0+760+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+760)))
	return a
}
func Fn9713(m *base.Module, l0 int64) int64 {
	b := m.M
	var a, c int64
	if guarded && uint64(l0+560) >= 1073741824 || !guarded && uint64(l0+560)|(m.MemSize.Load()-uint64(l0+560+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+560)))
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(a)))
	return c
}
func Fn9715(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int64
	if guarded && uint64(l0+560) >= 1073741824 || !guarded && uint64(l0+560)|(m.MemSize.Load()-uint64(l0+560+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+560)))
	return base.B2i32(a == 27932216)
}
func Fn9717(m *base.Module, l0 int64) int64 {
	return l0 + 600
}
func Fn9718(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn9605(m, l0+616, l1, l2)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn9719(m *base.Module, l0 int64) int64 {
	return l0 + 640
}
func Fn9720(m *base.Module, l0 int64) int64 {
	return l0 + 432
}
func Fn9721(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var g, e, b, d, j, s, k, l, h, f, n, i, o, p, q, t int64
	var r, u int32
	if guarded && uint64(l0+280) >= 1073741824 || !guarded && uint64(l0+280)|(m.MemSize.Load()-uint64(l0+280+8)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(l0+280)))
	if guarded && uint64(l0+272) >= 1073741824 || !guarded && uint64(l0+272)|(m.MemSize.Load()-uint64(l0+272+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0+272)))
	if g != e {
		goto a
	}
	p = e
b:
	if guarded && uint64(l0+264) >= 1073741824 || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(c, uint64(l0+264)))
	m.StepsLeft = a - 1
	t = Fn9979(m, q, p-q)
	c = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return t
a:
	r = 10
	b = g
	d = e - g
c:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint64(d) < 8 {
		goto d
	}
	j = 8
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(c, uint64(b)))
	k = s ^ base.I64_extend_i32_u(r)*72340172838076673
	l = -9187201950435737472
	if (72340172838076672-k|k)&l == l {
		b = b + j
		d = d - j
		goto c
	}
e:
	if guarded {
		if uint64(b) >= 1073741824 {
			panic(oob{})
		}
	}
	h = 0
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f = h + b
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	u = int32(*(*uint8)(unsafe.Add(c, uint64(f))))
	if u == r {
		i = f
		goto g
	}
	n = h + 1
	if d != n {
		h = n
		goto f
	}
h:
	i = 0
g:
	if i == 0 {
		goto i
	}
	o = i + 1
j:
	p = o
	goto b
d:
	if d == 0 {
		goto h
	}
	goto e
i:
	o = e
	goto j
}
func Fn9722(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+352) >= 1073741824 || !guarded && uint64(l0+352)|(m.MemSize.Load()-uint64(l0+352+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+352)))
	return a
}
func Fn9723(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0+400) >= 1073741824 || !guarded && uint64(l0+400)|(m.MemSize.Load()-uint64(l0+400+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(b, uint64(l0+400)))
	return a
}
func Fn9724(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+464) >= 1073741824 || !guarded && uint64(l0+464)|(m.MemSize.Load()-uint64(l0+464+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+464)))
	return a
}
func Fn9725(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+448) >= 1073741824 || !guarded && uint64(l0+448)|(m.MemSize.Load()-uint64(l0+448+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(b, uint64(l0+448)))
	return a
}
func Fn9726(m *base.Module, l0 int64) int64 {
	b := m.M
	var a int64
	if guarded && uint64(l0+632) >= 1073741824 || !guarded && uint64(l0+632)|(m.MemSize.Load()-uint64(l0+632+4)) >= 1<<48 {
		panic(oob{})
	}
	a = int64(*(*uint32)(unsafe.Add(b, uint64(l0+632))))
	return a
}
func Fn9827(m *base.Module, l0 int64) int64 {
	d := m.StepsLeft
	b := m.M
	var c, o, p, q, r, s, e, f, j, a, g, k int64
	var h, l, i, t, n int32
	_ = t
	c = l0 + 640
	if guarded && uint64(l0+344) >= 1073741824 || !guarded && uint64(l0+344)|(m.MemSize.Load()-uint64(l0+344+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(b, uint64(l0+344)))
	if o == 0 {
		goto a
	}
	if guarded && uint64(l0+320) >= 1073741824 || !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(b, uint64(l0+320)))
	if guarded && uint64(l0+264) >= 1073741824 || !guarded && uint64(l0+264)|(m.MemSize.Load()-uint64(l0+264+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(b, uint64(l0+264)))
	h = base.I32_wrap_i64(q - r)
	l = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(b, uint64(c)))
	if !guarded && uint64(l0+656)|(m.MemSize.Load()-uint64(l0+656+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(b, uint64(l0+656)))
	f = 0
	j = s - 1
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a = int64(uint64(j-f)>>1) + f
	if guarded && uint64(e+a<<2) >= 1073741824 || !guarded && uint64(e+a<<2)|(m.MemSize.Load()-uint64(e+a<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(b, uint64(e+a<<2)))
	if h == i {
		goto c
	}
	t = base.B2i32(uint32(i) < uint32(h))
	if uint32(i) < uint32(h) {
		goto d
	}
	g = f
e:
	if uint32(i) < uint32(h) {
		goto f
	}
	k = a - 1
g:
	if uint64(g) <= uint64(k) {
		f = g
		j = k
		goto b
	}
	n = base.I32_wrap_i64(g) - 1 + l
h:
	m.StepsLeft = d
	return base.I64_extend_i32_s(n)
a:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(b, uint64(c)))
	m.StepsLeft = d
	return p - 1
c:
	n = base.I32_wrap_i64(a) + l
	goto h
d:
	g = a + 1
	goto e
f:
	k = j
	goto g
}
func Fn9974(m *base.Module, l0 int64, l1 int64, l2 int64) {
	a := m.M
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = l2
	*(*int64)(unsafe.Add(a, uint64(l0))) = l1
	return
}
func Fn9975(m *base.Module, l0 int64) int32 {
	a := m.StepsLeft
	d := m.M
	var e, f, b, c, g int64
	var h, i int32
	if guarded && uint64(l0+8) >= 1073741824 || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(d, uint64(l0+8)))
	if e == 0 {
		goto a
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(d, uint64(l0)))
	if guarded {
		if uint64(f) >= 1073741824 {
			panic(oob{})
		}
	}
	b = f
	c = e - 1
b:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*int8)(unsafe.Add(d, uint64(b))))
	i = 0
	if h < i {
		goto c
	}
	g = 1
	if c != 0 {
		b = b + g
		c = c - g
		goto b
	}
c:
	m.StepsLeft = a
	return base.B2i32(i <= h)
a:
	m.StepsLeft = a
	return 1
}
func Fn10026(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.M
	var a int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	a = int32(*(*int8)(unsafe.Add(b, uint64(l0))))
	return a>>7 | 1
}
func Fn10027(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	d := m.StepsLeft
	g := m.M
	var s, i, j, k, l, e, b, p, n, t, h, o, c, u, q, r int32
	var f, a int64
	_ = t
	if 255 < uint32(l0) {
		goto a
	}
	if !(14 < uint32(l1)) {
		if guarded && uint64(base.I64_extend_i32_u(l0)<<1+27945168) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l0)<<1+27945168)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l0)<<1+27945168+2)) >= 1<<48 {
			panic(oob{})
		}
		s = int32(*(*uint16)(unsafe.Add(g, uint64(base.I64_extend_i32_u(l0)<<1+27945168))))
		m.StepsLeft = d
		return int32(uint32(s)>>(uint(l1)%32)) & 1
	}
a:
	if uint32(l1) <= 695 {
		goto b
	}
	r = -6
c:
	m.StepsLeft = d
	return r
b:
	if guarded && uint64(base.I64_extend_i32_u(l1)<<3+27945680) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(l1)<<3+27945680)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1)<<3+27945680+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(g, uint64(base.I64_extend_i32_u(l1)<<3+27945680)))
	i = 0
	a = f + 4
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int32)(unsafe.Add(g, uint64(f)))
	if j != 0 {
		goto d
	}
	c = i
e:
	if uint32(c) < uint32(j) {
		goto f
	}
	q = i
g:
	r = q
	goto c
d:
	k = i
	l = j
h:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	e = k + l
	b = 1
	p = int32(uint32(e) >> (uint(b) % 32))
	if guarded && uint64(a+base.I64_extend_i32_u(e|b)<<2) >= 1073741824 || !guarded && uint64(a+base.I64_extend_i32_u(e|b)<<2)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(e|b)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(g, uint64(a+base.I64_extend_i32_u(e|b)<<2)))
	t = base.B2i32(uint32(n) < uint32(l0))
	if uint32(n) < uint32(l0) {
		goto i
	}
	h = k
j:
	if uint32(n) < uint32(l0) {
		goto k
	}
	o = p
l:
	if uint32(h) < uint32(o) {
		k = h
		l = o
		goto h
	}
	c = h
	goto e
i:
	h = p + b
	goto j
k:
	o = l
	goto l
f:
	if guarded && uint64(a+base.I64_extend_i32_u(c<<1)<<2) >= 1073741824 || !guarded && uint64(a+base.I64_extend_i32_u(c<<1)<<2)|(m.MemSize.Load()-uint64(a+base.I64_extend_i32_u(c<<1)<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int32)(unsafe.Add(g, uint64(a+base.I64_extend_i32_u(c<<1)<<2)))
	q = base.B2i32(uint32(u) <= uint32(l0))
	goto g
}
func Fn10028(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32 {
	a := m.M
	var c int64
	var b int32
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l1))) = 0
	if l0 <= 695 {
		if guarded && uint64(base.I64_extend_i32_s(l0)<<3+27945680) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_s(l0)<<3+27945680)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l0)<<3+27945680+8)) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l0)<<3+27945680)))
		if guarded && uint64(l2) >= 1073741824 || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(l2))) = c
		b = 0
	} else {
		b = -6
	}
	return b
}
func Fn10036(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn10039(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64 {
	b := m.StepsLeft
	f := m.M
	var a, d, c int64
	var e int32
	if uint64(l1) <= uint64(l0) {
		c = l1
		goto a
	}
	if uint64(l2) <= uint64(l1) {
		c = l1
		goto a
	}
	a = l1
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = a - 1
	if uint64(a) <= uint64(l0) {
		goto c
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*int8)(unsafe.Add(f, uint64(a))))
	if e < -64 {
		a = d
		goto b
	}
c:
	c = d + 1
a:
	m.StepsLeft = b
	return c
}
func Fn10040(m *base.Module, l0 int64) int32 {
	b := m.M
	var a int32
	a = 0
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(b, uint64(l0))) = uint16(a)
	return a
}
func Fn10042(m *base.Module, l0 int64, l1 int64, l2 int64) int64 {
	a := m.M
	var e, f, g, h, i int32
	var c, b, d int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint64(l0))))
	if e == 1 {
		f = 10
		if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(l1))) = uint8(f)
		c = 1
		b = l0 + c
		if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
			panic(oob{})
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint64(b))))
		h = g | 4
		*(*uint8)(unsafe.Add(a, uint64(b))) = uint8(h)
		d = c
	} else {
		d = 0
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(i)
	return d
}
func Fn10043(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	c := m.StepsLeft
	i := m.M
	var a, b, e, d, f int64
	var j, k, g, h int32
	if l2 != 0 {
		goto b
	}
a:
	h = 0
c:
	m.StepsLeft = c
	return h
b:
	if guarded {
		if uint64(l0) >= 1073741824 {
			panic(oob{})
		}
		if uint64(l1) >= 1073741824 {
			panic(oob{})
		}
	}
	a = l0
	b = l1
	e = l2
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint64(a))))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(i, uint64(b))))
	g = j - k
	if g != 0 {
		h = g
		goto c
	}
	d = 1
	f = e - d
	if f != 0 {
		a = a + d
		b = b + d
		e = f
		goto d
	}
	goto a
	goto a
}
func Fn10044(m *base.Module) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 58
	return -1
}
func Fn10046(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) {
	a := m.M
	var b int64
	var c int32
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = l1
	b = l0 + 65576
	c = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b))) = uint16(c)
	*(*int64)(unsafe.Add(a, uint64(l0+32))) = b
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = l0 + 40
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = l3
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = l2
	return
}
func Fn10050(m *base.Module) int64 {
	a := m.M
	var b, c int64
	_ = b
	b = 28861592
	if !guarded && m.MemSize.Load() < uint64(_consts[170]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, _consts[228]))
	*(*int64)(unsafe.Add(a, _consts[228])) = 0
	return c
}
func Fn10052(m *base.Module, l0 int64, l1 int64) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var c int64
	if guarded && uint64(l0-8) >= 1073741824 || !guarded && uint64(l0-8)|(m.MemSize.Load()-uint64(l0-8+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, uint64(l0-8)))
	if l1 != c {
		if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(b, _consts[140])) = 28
		m.StepsLeft = a
		return -1
	}
	m.StepsLeft = a - 1
	Fn10237(m, l0-24)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn10053(m *base.Module, l0 int32) {
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10058(m *base.Module, l0 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var d, b, i, e, f, j int64
	var g, h int32
	d = 28502912
	if 4294967232 <= uint32(l0-65) {
		g = l0
		b = d
		for {
			a--
			if a < 0 {
				a = base.StepsOut(m, a)
			}
			m.StepsLeft = a - 1
			i = Fn10228(m, b)
			c = m.M
			a = m.StepsLeft
			e = i + b + 1
			h = g - 1
			if h != 0 {
				g = h
				b = e
				continue
			}
			break
			break
		}
		f = e
	} else {
		f = d
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[229]) {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(c, _consts[230]))
	if j == 0 {
		*(*int64)(unsafe.Add(c, _consts[230])) = 28862312
	} else {
	}
	m.StepsLeft = a
	return f
}
func Fn10069(m *base.Module, l0 int64) {
	a := m.M
	var b int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+40)) >= 1<<48 {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, uint64(l0)+32))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+40)) = b
	*(*int64)(unsafe.Add(a, uint64(l0)+24)) = b
	return
}
func Fn10089(m *base.Module, l0 int32) int32 {
	d := m.M
	var a, c, b int32
	a = base.I32_rotl(l0-4096, int32(20))
	if uint32(a) <= 11 {
		if guarded && uint64(base.I64_extend_i32_u(a)<<2) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(a)<<2)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(a)<<2+int64(_consts[231]))) >= 1<<48 {
			panic(oob{})
		}
		c = *(*int32)(unsafe.Add(d, uint64(base.I64_extend_i32_u(a)<<2)+uint64(_consts[232])))
		b = c
	} else {
		b = 0
	}
	return b
}
func Fn10112(m *base.Module, l0 int64, l1 int64) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b, aj, C, r, ak, G, s, h, H, t, i, I, u, j, J, v int64
	var k, K, w, l, L, x, n, D, y, o, N, d, e, z, O, P int64
	var Q, p, R, S, g, A, T, U, V, W, E, f, q, X, Y, B int64
	var Z int64
	var al, aa, ab, ac, ad, ae, af, ag, ah, F, ai int32
	if !guarded && m.MemSize.Load() < uint64(_consts[233]) {
		panic(oob{})
	}
	b = *(*int64)(unsafe.Add(a, _consts[234]))
	if l0 == 0 {
		goto d
	}
	m.StepsLeft = c - 1
	ak = Fn10228(m, b)
	a = m.M
	c = m.StepsLeft
	if uint64(l1) < uint64(ak+1) {
		goto e
	}
	if (b^l0)&7 != 0 {
		goto f
	}
	if b&7 == 0 {
		d = b
		e = l0
		goto b
	}
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint64(b))))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aa)
	if aa == 0 {
		goto a
	}
	G = 1
	s = l0 + G
	h = b + G
	if h&7 == 0 {
		goto g
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(ab)
	if ab == 0 {
		goto a
	}
	H = 2
	t = l0 + H
	i = b + H
	if i&7 == 0 {
		goto h
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(ac)
	if ac == 0 {
		goto a
	}
	I = 3
	u = l0 + I
	j = b + I
	if j&7 == 0 {
		goto i
	}
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+1)) >= 1<<48 {
		panic(oob{})
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint64(j))))
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u))) = uint8(ad)
	if ad == 0 {
		goto a
	}
	J = 4
	v = l0 + J
	k = b + J
	if k&7 == 0 {
		goto j
	}
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+1)) >= 1<<48 {
		panic(oob{})
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint64(k))))
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(ae)
	if ae == 0 {
		goto a
	}
	K = 5
	w = l0 + K
	l = b + K
	if l&7 == 0 {
		goto k
	}
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w))) = uint8(af)
	if af == 0 {
		goto a
	}
	L = 6
	x = l0 + L
	n = b + L
	if n&7 == 0 {
		goto l
	}
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint64(n))))
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(ag)
	if ag == 0 {
		goto a
	}
	D = 7
	y = l0 + D
	o = b + D
	if o&D == 0 {
		goto m
	}
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+1)) >= 1<<48 {
		panic(oob{})
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint64(o))))
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(ah)
	if ah == 0 {
		goto a
	}
	N = 8
	d = b + N
	e = l0 + N
b:
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(d)))
	O = -9187201950435737472
	if (72340172838076672-z|z)&O == O {
		goto n
	}
	U = d
	V = z
	W = e
o:
	E = U
	f = W
	F = base.I32_wrap_i64(V)
p:
	if guarded && uint64(f) >= 1073741824 || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f))) = uint8(F)
	if F&255 == 0 {
		goto a
	}
	if guarded {
		if uint64(E+1) >= 1073741824 {
			panic(oob{})
		}
		if uint64(f)+1 >= 1073741824 {
			panic(oob{})
		}
	}
	q = E + 1
	X = f
q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	Y = 1
	B = X + Y
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+1)) >= 1<<48 {
		panic(oob{})
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint64(q))))
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B))) = uint8(ai)
	if ai != 0 {
		q = q + Y
		X = B
		goto q
	}
a:
	Z = l0
r:
	m.StepsLeft = c
	return Z
d:
	m.StepsLeft = c - 1
	aj = Fn10228(m, b)
	a = m.M
	c = m.StepsLeft
	C = aj + 1
	m.StepsLeft = c - 1
	r = Fn10236(m, C)
	a = m.M
	c = m.StepsLeft
	if r == 0 {
		goto c
	}
	if C == 0 {
		goto c
	}
	base.MemoryCopy64(m, r, b, C)
c:
	if r != 0 {
		Z = r
		goto r
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 48
	m.StepsLeft = c
	return 0
e:
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 68
	m.StepsLeft = c
	return 0
f:
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint64(b))))
	E = b
	f = l0
	F = al
	goto p
g:
	d = h
	e = s
	goto b
h:
	d = i
	e = t
	goto b
i:
	d = j
	e = u
	goto b
j:
	d = k
	e = v
	goto b
k:
	d = l
	e = w
	goto b
l:
	d = n
	e = x
	goto b
m:
	d = o
	e = y
	goto b
n:
	if guarded {
		if uint64(e) >= 1073741824 {
			panic(oob{})
		}
	}
	P = d
	Q = z
	p = e
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p))) = Q
	R = 8
	S = p + R
	g = P + R
	if guarded && uint64(g) >= 1073741824 || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(g)))
	T = -9187201950435737472
	if (72340172838076672-A|A)&T == T {
		P = g
		Q = A
		p = S
		goto s
	}
	U = g
	V = A
	W = S
	goto o
}
func Fn10125(m *base.Module) int32 {
	a := m.M
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, _consts[140])) = 52
	return -1
}
func Fn10130(m *base.Module, l0 int32) int64 {
	b := m.M
	var c, d int64
	var a int32
	if !guarded && m.MemSize.Load() < uint64(_consts[229]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[230]))
	if c == 0 {
		*(*int64)(unsafe.Add(b, _consts[230])) = 28862312
	} else {
	}
	if uint32(l0) <= 76 {
		a = l0
	} else {
		a = 0
	}
	if guarded && uint64(base.I64_extend_i32_u(a)<<1) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_u(a)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(a)<<1+int64(_consts[235]))) >= 1<<48 {
		panic(oob{})
	}
	d = int64(*(*uint16)(unsafe.Add(b, uint64(base.I64_extend_i32_u(a)<<1)+uint64(_consts[236]))))
	return d + 28504172
}
func Fn10133(m *base.Module, l0 int64) {
	a := m.M
	var b, c, d int64
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+184)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+176)) = 0
	b = *(*int64)(unsafe.Add(a, uint64(l0)+80))
	c = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+184)) = b - c
	d = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	*(*int64)(unsafe.Add(a, uint64(l0)+168)) = d
	return
}
func Fn10135(m *base.Module, l0 int32) int32 {
	var a int32
	a = 16711935
	return base.I32_rotr(l0, int32(24))&a | base.I32_rotr(l0&a, int32(8))
}
func Fn10136(m *base.Module, l0 int32) int32 {
	var a int32
	a = 8
	return (l0<<(uint(a)%32) | int32(uint32(l0)>>(uint(a)%32))) & 65535
}
func Fn10139(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var a, b, c int32
	if guarded && uint64(base.I64_extend_i32_s(l0)<<2+28505904) >= 1073741824 || !guarded && uint64(base.I64_extend_i32_s(l0)<<2+28505904)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l0)<<2+28505904+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(d, uint64(base.I64_extend_i32_s(l0)<<2+28505904)))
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
func Fn10147(m *base.Module) int64 {
	b := m.M
	var c, d, a, f, e int64
	if !guarded && m.MemSize.Load() < uint64(_consts[229]) {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(b, _consts[230]))
	if c == 0 {
		d = 28862312
		*(*int64)(unsafe.Add(b, _consts[230])) = d
		a = d
	} else {
		a = c
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(b, uint64(a)))
	if f == 0 {
		e = 25318386
	} else {
		e = 25337920
	}
	return e
}
func Fn10154(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, B, C, D, p, q, r, E, F, e, i, G, H, I, J, K float64
	var j, s, k, t, f, u, v, w, x, y, c, z float64
	var l, n, d, L, o int64
	var g, A int32
	h = base.F64_add(l0, float64(-1416.0996898839683))
	l = base.I64_reinterpret_f64(h)
	g = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if uint32(g-969) < 63 {
		goto c
	}
	if uint32(g) < 969 {
		goto d
	}
	if uint32(g) < 1033 {
		A = 0
		goto b
	}
	if l == -4503599627370496 {
		goto e
	}
	if g == 2047 {
		goto f
	}
	if l < 0 {
		goto g
	}
	m.StepsLeft = b - 1
	C = Fn10159(m, 0)
	a = m.M
	b = m.StepsLeft
	c = C
a:
	z = float64(2.247116418577895e+307)
	m.StepsLeft = b
	return base.F64_mul(base.F64_mul(c, z), z)
b:
	if !guarded && m.MemSize.Load() < uint64(_consts[237]) {
		panic(oob{})
	}
	D = *(*float64)(unsafe.Add(a, _consts[238]))
	if !guarded && m.MemSize.Load() < uint64(_consts[239]) {
		panic(oob{})
	}
	p = *(*float64)(unsafe.Add(a, _consts[237]))
	q = base.F64_add(base.F64_mul(h, D), p)
	r = base.F64_sub(q, p)
	if !guarded && m.MemSize.Load() < uint64(_consts[240]) {
		panic(oob{})
	}
	E = *(*float64)(unsafe.Add(a, _consts[241]))
	F = *(*float64)(unsafe.Add(a, _consts[239]))
	e = base.F64_add(base.F64_mul(r, E), base.F64_add(base.F64_mul(r, F), h))
	i = base.F64_mul(e, e)
	if !guarded && m.MemSize.Load() < uint64(_consts[242]) {
		panic(oob{})
	}
	G = *(*float64)(unsafe.Add(a, _consts[243]))
	H = *(*float64)(unsafe.Add(a, _consts[244]))
	I = *(*float64)(unsafe.Add(a, _consts[245]))
	J = *(*float64)(unsafe.Add(a, _consts[240]))
	n = base.I64_reinterpret_f64(q)
	d = n << 4 & 2032
	if guarded && uint64(d) >= 1073741824 || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+int64(_consts[246]))) >= 1<<48 {
		panic(oob{})
	}
	K = *(*float64)(unsafe.Add(a, uint64(d)+uint64(_consts[247])))
	j = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(e, G), H)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(e, I), J)), base.F64_add(K, e)))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+int64(_consts[248]))) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(d)+uint64(_consts[246])))
	o = L + n<<45
	if A == 0 {
		goto h
	}
	y = base.F64_reinterpret_i64(o)
	c = base.F64_add(base.F64_mul(y, j), y)
	goto a
c:
	A = g
	goto b
d:
	c = float64(1)
	goto a
e:
	c = float64(0)
	goto a
f:
	c = base.F64_add(h, float64(1))
	goto a
g:
	m.StepsLeft = b - 1
	B = Fn10158(m, 0)
	a = m.M
	b = m.StepsLeft
	c = B
	goto a
h:
	if n&2147483648 == 0 {
		goto i
	}
	k = base.F64_reinterpret_i64(o + 4602678819172646912)
	t = base.F64_mul(k, j)
	f = base.F64_add(t, k)
	if base.F64_lt(f, float64(1)) != 0 {
		goto j
	}
	w = f
k:
	x = base.F64_mul(w, float64(2.2250738585072014e-308))
l:
	c = x
	goto a
i:
	s = base.F64_reinterpret_i64(o - 4544132024016830464)
	x = base.F64_mul(base.F64_add(base.F64_mul(s, j), s), float64(5.486124068793689e+303))
	goto l
j:
	u = float64(1)
	v = base.F64_add(f, u)
	w = base.F64_add(base.F64_add(v, base.F64_add(base.F64_add(t, base.F64_sub(k, f)), base.F64_add(f, base.F64_sub(u, v)))), float64(-1))
	goto k
}
func Fn10157(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn10158(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn10159(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn10166(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn10173(m *base.Module, l0 int64) int32 {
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
func Fn10182(m *base.Module, l0 int64) {
	b := m.StepsLeft
	e := m.M
	var c int64
	var a, d int32
	c = l0 + 132
	if guarded {
		if uint64(l0)+132 >= 1073741824 {
			panic(oob{})
		}
	}
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		a = *(*int32)(unsafe.Add(e, uint64(c)))
		if a != a {
			d = a
		} else {
			d = 0
		}
		*(*int32)(unsafe.Add(e, uint64(c))) = d
		if a != a {
			continue
		}
		break
		break
	}
	m.StepsLeft = b
	return
}
func Fn10202(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var b, d, c int32
	var e int64
	b = -1
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+140)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+136)) = b
	if l1 == 2 {
		goto b
	}
	if 1 < uint32(l1) {
		c = b
		goto c
	}
	if l1 != 1 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0)+88))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint64(l0)+136)) = 10
a:
	d = *(*int32)(unsafe.Add(a, uint64(l0)))
	*(*int32)(unsafe.Add(a, uint64(l0))) = d | 64
	c = 0
c:
	return c
b:
	*(*int64)(unsafe.Add(a, uint64(l0)+88)) = 0
	goto a
}
func Fn10216(m *base.Module, l0 int64, l1 int64) {
	if l1 != 0 {
		base.MemoryFill64(m, l0, int32(0), l1)
	} else {
	}
	return
}
func Fn10218(m *base.Module, l0 int64, l1 int32, l2 int64) int64 {
	a := m.StepsLeft
	f := m.M
	var c, d, b int64
	var e int32
	c = l2
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	d = c - 1
	b = d + l0
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(f, uint64(b))))
	if e != l1&255 {
		c = d
		goto a
	}
	m.StepsLeft = a
	return b
b:
	m.StepsLeft = a
	return 0
}
func Fn10219(m *base.Module, l0 int32) int32 {
	var a int32
	if uint32(l0-65) < 26 {
		a = l0 | 32
	} else {
		a = l0
	}
	return a
}
func Fn10221(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	d := m.M
	var b, c int64
	var e int32
	m.StepsLeft = a - 1
	b = Fn10222(m, l0, l1)
	d = m.M
	a = m.StepsLeft
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(d, uint64(b))))
	if e == l1&255 {
		c = b
	} else {
		c = 0
	}
	m.StepsLeft = a
	return c
}
func Fn10223(m *base.Module, l0 int64, l1 int64) int32 {
	c := m.StepsLeft
	i := m.M
	var j, d, k, e, f, g int32
	var h, a, b, l int64
	if guarded && uint64(l1) >= 1073741824 || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+1)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(i, uint64(l1))))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	d = int32(*(*uint8)(unsafe.Add(i, uint64(l0))))
	if d == 0 {
		f = j
		g = d
		goto a
	}
	if j != d {
		f = j
		g = d
		goto a
	}
	h = 1
	if guarded {
		if uint64(l1+h) >= 1073741824 {
			panic(oob{})
		}
		if uint64(l0+h) >= 1073741824 {
			panic(oob{})
		}
	}
	a = l0 + h
	b = l1 + h
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(i, uint64(b))))
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	e = int32(*(*uint8)(unsafe.Add(i, uint64(a))))
	if e == 0 {
		f = k
		g = e
		goto a
	}
	l = 1
	if k == e {
		a = a + l
		b = b + l
		goto b
	}
	f = k
	g = e
a:
	m.StepsLeft = c
	return g - f
}
func Fn10226(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var d, b, c int64
	m.StepsLeft = a - 1
	d = Fn10228(m, l0)
	a = m.StepsLeft
	b = d + 1
	m.StepsLeft = a - 1
	c = Fn10236(m, b)
	a = m.StepsLeft
	if c == 0 {
	} else {
		if b == 0 {
		} else {
			base.MemoryCopy64(m, c, l0, b)
		}
	}
	m.StepsLeft = a
	return c
}
func Fn10231(m *base.Module, l0 int64, l1 int64) int64 {
	g := m.StepsLeft
	e := m.M
	var z, F, r, G, h, H, s, I, i, J, t, K, j, L, u, N int64
	var k, O, v, P, l, Q, w, R, n, A, x, S, o, T, U, a int64
	var b, p, B, ak, V, W, X, Y, C, D, y, d, f, q, Z, aa int64
	var ab, E, ac int64
	var al, ad, am, ae, an, af, ao, ag, ap, ah, aq, ai, ar, aj, as, c int32
	var at, au int32
	z = 0
	if l0&7 == z {
		goto c
	}
	if l1 == 0 {
		goto c
	}
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	al = int32(*(*uint8)(unsafe.Add(e, uint64(l0))))
	if al == 0 {
		goto f
	}
	F = 1
	r = l1 - F
	G = 0
	ad = base.B2i32(r != G)
	h = l0 + F
	if h&7 == G {
		a = h
		b = r
		c = ad
		goto a
	}
	if r == 0 {
		a = h
		b = r
		c = ad
		goto a
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+1)) >= 1<<48 {
		panic(oob{})
	}
	am = int32(*(*uint8)(unsafe.Add(e, uint64(h))))
	if am == 0 {
		d = h
		f = r
		goto b
	}
	H = 2
	s = l1 - H
	I = 0
	ae = base.B2i32(s != I)
	i = l0 + H
	if i&7 == I {
		a = i
		b = s
		c = ae
		goto a
	}
	if s == 0 {
		a = i
		b = s
		c = ae
		goto a
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	an = int32(*(*uint8)(unsafe.Add(e, uint64(i))))
	if an == 0 {
		d = i
		f = s
		goto b
	}
	J = 3
	t = l1 - J
	K = 0
	af = base.B2i32(t != K)
	j = l0 + J
	if j&7 == K {
		a = j
		b = t
		c = af
		goto a
	}
	if t == 0 {
		a = j
		b = t
		c = af
		goto a
	}
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+1)) >= 1<<48 {
		panic(oob{})
	}
	ao = int32(*(*uint8)(unsafe.Add(e, uint64(j))))
	if ao == 0 {
		d = j
		f = t
		goto b
	}
	L = 4
	u = l1 - L
	N = 0
	ag = base.B2i32(u != N)
	k = l0 + L
	if k&7 == N {
		a = k
		b = u
		c = ag
		goto a
	}
	if u == 0 {
		a = k
		b = u
		c = ag
		goto a
	}
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+1)) >= 1<<48 {
		panic(oob{})
	}
	ap = int32(*(*uint8)(unsafe.Add(e, uint64(k))))
	if ap == 0 {
		d = k
		f = u
		goto b
	}
	O = 5
	v = l1 - O
	P = 0
	ah = base.B2i32(v != P)
	l = l0 + O
	if l&7 == P {
		a = l
		b = v
		c = ah
		goto a
	}
	if v == 0 {
		a = l
		b = v
		c = ah
		goto a
	}
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+1)) >= 1<<48 {
		panic(oob{})
	}
	aq = int32(*(*uint8)(unsafe.Add(e, uint64(l))))
	if aq == 0 {
		d = l
		f = v
		goto b
	}
	Q = 6
	w = l1 - Q
	R = 0
	ai = base.B2i32(w != R)
	n = l0 + Q
	if n&7 == R {
		a = n
		b = w
		c = ai
		goto a
	}
	if w == 0 {
		a = n
		b = w
		c = ai
		goto a
	}
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(e, uint64(n))))
	if ar == 0 {
		d = n
		f = w
		goto b
	}
	A = 7
	x = l1 - A
	S = 0
	aj = base.B2i32(x != S)
	o = l0 + A
	if o&A == S {
		a = o
		b = x
		c = aj
		goto a
	}
	if x == 0 {
		a = o
		b = x
		c = aj
		goto a
	}
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+1)) >= 1<<48 {
		panic(oob{})
	}
	as = int32(*(*uint8)(unsafe.Add(e, uint64(o))))
	if as == 0 {
		d = o
		f = x
		goto b
	}
	T = 8
	U = l1 - T
	a = l0 + T
	b = U
	c = base.B2i32(U != 0)
a:
	if c == 0 {
		goto d
	}
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+1)) >= 1<<48 {
		panic(oob{})
	}
	at = int32(*(*uint8)(unsafe.Add(e, uint64(a))))
	if at == 0 {
		D = a
		y = b
		goto e
	}
	if uint64(b) < 8 {
		D = a
		y = b
		goto e
	}
	if guarded {
		if uint64(a) >= 1073741824 {
			panic(oob{})
		}
	}
	p = a
	B = b
g:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(e, uint64(p)))
	V = ak ^ base.I64_extend_i32_u(int32(0))*72340172838076673
	W = -9187201950435737472
	if (72340172838076672-V|V)&W != W {
		d = p
		f = B
		goto b
	}
	X = 8
	Y = p + X
	C = B - X
	if 7 < uint64(C) {
		p = Y
		B = C
		goto g
	}
	D = Y
	y = C
e:
	if y == 0 {
		goto d
	}
	d = D
	f = y
b:
	if guarded {
		if uint64(d) >= 1073741824 {
			panic(oob{})
		}
	}
	q = d
	Z = f
h:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+1)) >= 1<<48 {
		panic(oob{})
	}
	au = int32(*(*uint8)(unsafe.Add(e, uint64(q))))
	if 0 == au {
		goto i
	}
	aa = 1
	ab = Z - aa
	if ab != 0 {
		q = q + aa
		Z = ab
		goto h
	}
d:
	E = z
j:
	if E == 0 {
		goto k
	}
	ac = E - l0
l:
	m.StepsLeft = g
	return ac
c:
	a = l0
	b = l1
	c = base.B2i32(l1 != z)
	goto a
f:
	d = l0
	f = l1
	goto b
i:
	E = q
	goto j
k:
	ac = l1
	goto l
}
func Fn10232(m *base.Module, l0 int64, l1 int32) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	f := m.M
	var g, c, d, b, e int64
	var h int32
	m.StepsLeft = a - 1
	g = Fn10228(m, l0)
	f = m.M
	a = m.StepsLeft
	c = g + 1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c == 0 {
		goto b
	}
	d = c - 1
	b = d + l0
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1)) >= 1<<48 {
		panic(oob{})
	}
	h = int32(*(*uint8)(unsafe.Add(f, uint64(b))))
	if h != l1&255 {
		c = d
		goto a
	}
	e = b
c:
	m.StepsLeft = a
	return e
b:
	e = 0
	goto c
}
func Fn10235(m *base.Module, l0 int64) int64 {
	d := m.M
	var a, b, c int64
	if l0 == 0 {
		goto b
	}
	a = 16
	b = int64(uint64(l0) >> (uint(a) % 64))
	if b<<(uint(a)%64) != l0 {
		goto a
	}
	if l0 < 0 {
		goto a
	}
	c = base.MemoryGrow64(m, b)
	d = m.M
	if c == -1 {
		goto c
	}
	return c << 16
b:
	return base.MemorySize64(m) << 16
a:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[139]) {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(d, _consts[140])) = 48
	return -1
}
func Fn10241(m *base.Module, l0 int64) int64 {
	e := m.M
	var a, b, c, d int64
	if l0 == 0 {
		goto a
	}
	if guarded && uint64(l0-8) >= 1073741824 || !guarded && uint64(l0-8)|(m.MemSize.Load()-uint64(l0-8+8)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int64)(unsafe.Add(e, uint64(l0-8)))
	b = a & 3
	if b == 1 {
		goto a
	}
	c = -8
	if b == 0 {
		goto b
	}
	d = c
c:
	return a&c + d
a:
	return 0
b:
	d = -16
	goto c
}
func Fn10243(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) {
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
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(l0))) = a
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(l0)+8)) = b
	return
}
func Fn10247(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) {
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
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(l0))) = a
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(d, uint64(l0)+8)) = b
	return
}
func Fn10252(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, d, a, f, g int64
	e = m.G0
	d = 16
	a = e - d
	m.G0 = a
	m.StepsLeft = b - 1
	Fn10242(m, a, l1, l2, l3, l4^int64(-9223372036854775807-1))
	c = m.M
	b = m.StepsLeft
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+16)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(a)+8))
	g = *(*int64)(unsafe.Add(c, uint64(a)))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(l0))) = g
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(l0)+8)) = f
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn10254(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c := m.M
	var e, d, a, f, g int64
	e = m.G0
	d = 32
	a = e - d
	m.G0 = a
	m.StepsLeft = b - 1
	Fn10253(m, a, l1, l2, l3, 0, a+16)
	c = m.M
	b = m.StepsLeft
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+24)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(c, uint64(a)+16))
	if !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+32)) >= 1<<48 {
		panic(oob{})
	}
	g = *(*int64)(unsafe.Add(c, uint64(a)+24))
	if guarded && uint64(l0) >= 1073741824 || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(c, uint64(l0)+8)) = g
	*(*int64)(unsafe.Add(c, uint64(l0))) = f
	m.G0 = a + d
	m.StepsLeft = b
	return
}
func Fn10255(m *base.Module, l0 int64) {
	c := m.M
	var a, d, b, e int64
	m.G1 = 1
	m.G2 = l0
	a = m.G2
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a)))
	b = m.G2
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(b)+8))
	if uint64(e) < uint64(d) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn10256(m *base.Module) {
	c := m.M
	var a, d, b, e int64
	m.G1 = 0
	a = m.G2
	if guarded && uint64(a) >= 1073741824 || !guarded && uint64(a)|(m.MemSize.Load()-uint64(a+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(c, uint64(a)))
	b = m.G2
	if guarded && uint64(b) >= 1073741824 || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(b)+8))
	if uint64(e) < uint64(d) {
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return
	}
}
func Fn10258(m *base.Module) int32 {
	var a int32
	a = m.G1
	return a
}
