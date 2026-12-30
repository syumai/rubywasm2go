package p138

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p128"
	"math"
	"unsafe"
)

func Fn40(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, c int32
	var z, A, B, C, D, E, F, G, H int64
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(d) <= uint32(b) {
		c = 0
		goto a
	}
	e = 1
	f = b + e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	z = base.I64_extend_i32_u(g & 127)
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	if 0 <= g {
		c = e
		goto a
	}
	if uint32(d) <= uint32(f) {
		goto b
	}
	h = b + 2
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	A = base.I64_extend_i32_u(i&127)<<7 | z
	*(*int64)(unsafe.Add(a, uint32(l1))) = A
	if 0 <= i {
		c = e
		goto a
	}
	if uint32(d) <= uint32(h) {
		goto c
	}
	j = b + 3
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+2)))
	B = base.I64_extend_i32_u(k&127)<<14 | A
	*(*int64)(unsafe.Add(a, uint32(l1))) = B
	if 0 <= k {
		c = e
		goto a
	}
	if uint32(d) <= uint32(j) {
		goto d
	}
	l = b + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = int32(*(*int8)(unsafe.Add(a, uint32(b)+3)))
	C = base.I64_extend_i32_u(n&127)<<21 | B
	*(*int64)(unsafe.Add(a, uint32(l1))) = C
	if 0 <= n {
		c = e
		goto a
	}
	if uint32(d) <= uint32(l) {
		goto e
	}
	o = b + 5
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	p = int32(*(*int8)(unsafe.Add(a, uint32(b)+4)))
	D = base.I64_extend_i32_u(p&127)<<28 | C
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	if 0 <= p {
		c = e
		goto a
	}
	if uint32(d) <= uint32(o) {
		goto f
	}
	q = b + 6
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	r = int32(*(*int8)(unsafe.Add(a, uint32(b)+5)))
	E = base.I64_extend_i32_u(r&127)<<35 | D
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	if 0 <= r {
		c = e
		goto a
	}
	if uint32(d) <= uint32(q) {
		goto g
	}
	s = b + 7
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = int32(*(*int8)(unsafe.Add(a, uint32(b)+6)))
	F = base.I64_extend_i32_u(t&127)<<42 | E
	*(*int64)(unsafe.Add(a, uint32(l1))) = F
	if 0 <= t {
		c = e
		goto a
	}
	if uint32(d) <= uint32(s) {
		goto h
	}
	u = b + 8
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	v = int32(*(*int8)(unsafe.Add(a, uint32(b)+7)))
	G = base.I64_extend_i32_u(v&127)<<49 | F
	*(*int64)(unsafe.Add(a, uint32(l1))) = G
	if 0 <= v {
		c = e
		goto a
	}
	if uint32(d) <= uint32(u) {
		goto i
	}
	w = b + 9
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	x = int32(*(*int8)(unsafe.Add(a, uint32(b)+8)))
	H = base.I64_extend_i32_u(x&127)<<56 | G
	*(*int64)(unsafe.Add(a, uint32(l1))) = H
	if 0 <= x {
		c = e
		goto a
	}
	if uint32(d) <= uint32(w) {
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 10
	y = int32(*(*int8)(unsafe.Add(a, uint32(b)+9)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(y)<<63 | H
	c = base.B2i32(0 <= y)
a:
	return c
b:
	return 0
c:
	return 0
d:
	return 0
e:
	return 0
f:
	return 0
g:
	return 0
h:
	return 0
i:
	return 0
}
func Fn143(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ah, ai, aj, ak, al, p, am, an, ao, ap, c, I, e, f, aq int32
	var ar, as, at, au, av, aw, d, ax, ay, q, az, J, aA, aB, aC, r int32
	var aD, K, aE, aF, aG, s, aH, L, aI, N, O, P, l, t, Q, aJ int32
	var aK, aL, u, aM, aN, aO, R, v, S, T, U, V, W, E, w, x int32
	var aP, aQ, y, aR, X, Y, n, z, Z, aS, aT, A, aU, aV, aW, aa int32
	var B, ab, ac, ad, ae, af, ag, F, G, aX, aY, C, aZ, a0, a1, a2 int32
	var H, a3, a4, g, h, i, j, k, a5, a6, a7, a8, a9, ba, D, bb int32
	var bc, bd int32
	o = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	I = o
	e = o
	f = o
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = o
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	q = I
i:
	az = m.G1
	J = 0
	if base.B2i32(az == J)|base.B2i32(d == J) != 0 {
		goto j
	}
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	r = q
m:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(d == 1) != 0 {
		goto n
	}
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	s = r
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	O = s
	P = e
s:
	l = O
	t = P
	Q = f
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
	u = Q
v:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
	U = l
	V = t
	W = u
z:
	E = U
	w = V
	x = W
b:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	y = E
B:
	aR = m.G1
	if aR == 0 {
		goto C
	}
	X = y
	Y = w
D:
	n = X
	z = Y
	Z = x
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto F
	}
	A = Z
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	ad = n
	ae = z
	af = A
K:
	ag = ad
	F = ae
	G = af
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	C = ag
N:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 4) != 0 {
		goto O
	}
P:
	a1 = m.G1
	if a1 == 0 {
		goto Q
	}
	H = c
R:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 5) != 0 {
		goto S
	}
c:
	m.StepsLeft = b
	return
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	an = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = am
	I = an
	e = ap
	f = ao
	goto e
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = k
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 16
	m.StepsLeft = b
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	d = aw
	goto g
h:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ay
	goto i
j:
	m.StepsLeft = b - 1
	Fn5585(m, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		g = c
		h = q
		i = e
		j = f
		k = 0
		goto a
	}
	goto k
l:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = aC
	goto m
n:
	m.StepsLeft = b - 1
	Fn5585(m, r)
	a = m.M
	b = m.StepsLeft
	K = 1
	aE = m.G1
	if aE == K {
		g = c
		h = r
		i = e
		j = f
		k = K
		goto a
	}
	goto o
p:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+340))
	s = base.B2i32(aG == 0)
	goto q
r:
	if s != 0 {
		E = s
		w = e
		x = f
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+336))
	aI = base.B2i32(L == 0)
	if L == 0 {
		E = aI
		w = e
		x = f
		goto b
	}
	N = 0
	O = N
	P = N
	goto s
u:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+340))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+l)))
	u = aL
	goto v
w:
	m.StepsLeft = b - 1
	Fn5585(m, u)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = c
		h = l
		i = t
		j = u
		k = 2
		goto a
	}
	goto x
y:
	R = l + 4
	v = t + 1
	S = *(*int32)(unsafe.Add(a, uint32(c)+336))
	T = base.B2i32(uint32(v) < uint32(S))
	if uint32(v) < uint32(S) {
		l = R
		t = v
		Q = T
		goto t
	}
	U = R
	V = v
	W = T
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	y = base.B2i32(aQ <= 0)
	goto B
C:
	if y != 0 {
		ag = y
		F = w
		G = x
		goto L
	}
	X = c + 56
	Y = 0
	goto D
F:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	A = aT
	goto G
H:
	m.StepsLeft = b - 1
	Fn5585(m, A)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = c
		h = n
		i = z
		j = A
		k = 3
		goto a
	}
	goto I
J:
	aa = n + 4
	B = z + 1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ac = base.B2i32(B < ab)
	if B < ab {
		n = aa
		z = B
		Z = ac
		goto E
	}
	ad = aa
	ae = B
	af = ac
	goto K
M:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+360))
	C = aY
	goto N
O:
	m.StepsLeft = b - 1
	Fn5589(m, C)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = c
		h = C
		i = F
		j = G
		k = 4
		goto a
	}
	goto P
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	H = a2
	goto R
S:
	m.StepsLeft = b - 1
	Fn5585(m, H)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		g = H
		h = C
		i = F
		j = G
		k = 5
		goto a
	}
	goto c
	goto c
}
func Fn183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, am, an, ao, ap, aq, g, ar, as, at, au, av, c, h, x, d int32
	var R, aw, ax, ay, az, aA, aB, aC, e, aD, f, aE, y, z, i, aF int32
	var S, aG, T, aH, aI, aJ, U, A, aK, V, W, D, j, k, aL, B int32
	var E, F, aM, X, aN, aO, G, aP, Y, aQ, H, Z, l, n, o, aR int32
	var aS, aT, I, J, K, aU, aV, aW, aa, ab, ac, ad, aX, ae, aY, aZ int32
	var a0, a1, a2, L, a3, a4, a5, p, N, af, a6, a7, a8, a9, ba, bb int32
	var bc, O, bd, be, C, ag, bf, ah, ai, bg, bh, bi, bj, P, bk, aj int32
	var bl, bm, ak, al, bn, bo, bp, bq, br, bs, Q, bt, bu, bv, bw, bx int32
	var q, r, s, t, u, by, bz, bA, bB, bC, bD, v, bE, bF, bG int32
	w = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	c = l0
	h = l1
	x = w
	d = w
	R = w
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	e = w
g:
	aD = m.G1
	if aD != 0 {
		goto h
	}
	f = base.B2i32(c == 0)
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	z = x
	i = f
k:
	aF = m.G1
	if i != 0 {
		goto l
	}
	S = 1
m:
	if S != 0 {
		goto n
	}
	A = z
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	D = A
	j = d
	k = i
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	F = D
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aO = m.G1
	if aO == 0 {
		goto v
	}
	G = F
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	l = G
	n = j
	o = k
b:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	I = l
	J = n
	K = o
B:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aW = m.G1
	if aW == 0 {
		goto E
	}
	aa = c
	ab = I
	ac = J
	ad = K
F:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = *(*int32)(unsafe.Add(a, uint32(g)+8))
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c = ar
	h = as
	x = at
	d = av
	R = au
	goto e
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = u
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	m.StepsLeft = b
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto g
h:
	f = R
	goto i
j:
	if f != 0 {
		l = x
		n = d
		o = f
		goto b
	}
	if c&3 != 0 {
		l = x
		n = d
		o = f
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&2048 != 0 {
		l = y
		n = d
		o = f
		goto b
	}
	z = y
	i = base.B2i32(y&16415 != 16389)
	goto k
l:
	S = aF
	goto m
n:
	aG = m.G1
	T = 0
	if base.B2i32(aG == T)|base.B2i32(e == T) != 0 {
		goto J
	}
K:
	aI = m.G1
	if aI != 0 {
		goto L
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = aJ
M:
	A = U
	goto o
J:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		q = c
		r = z
		s = d
		t = i
		u = 0
		goto a
	}
	goto K
L:
	U = z
	goto M
p:
	if A&31 != 12 {
		I = A
		J = d
		K = i
		goto B
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = V & -2
	D = W
	j = V
	k = W
	goto q
r:
	B = D
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17199216 {
		G = B
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if E != 0 {
		B = E
		goto N
	}
	F = E
	goto s
t:
	m.StepsLeft = b - 1
	Fn4999(m, k, 17199216)
	a = m.M
	b = m.StepsLeft
	X = 1
	aN = m.G1
	if aN == X {
		q = c
		r = F
		s = j
		t = k
		u = X
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Y = c + 20
	if j&1 == 0 {
		goto O
	}
	H = Y
P:
	if h&1 == 0 {
		aa = H
		ab = G
		ac = j
		ad = k
		goto F
	}
	Z = h >> 1
	if 0 < Z {
		goto Q
	}
R:
	m.StepsLeft = b
	return 2
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	H = aQ
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = Z
	goto R
y:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		q = c
		r = l
		s = n
		t = o
		u = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16869468)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		q = c
		r = I
		s = J
		t = K
		u = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ae = 0
	aY = m.G1
	if aY == 2 {
		goto S
	}
	p = h
	N = 21
	af = ae
T:
	a6 = m.G1
	if a6 == 2 {
		goto U
	}
	O = ae
V:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto W
	}
	C = base.B2i32(p != 10)
X:
	if C != 0 {
		goto Y
	}
	ag = 1
Z:
	if ag != 0 {
		goto aa
	}
ab:
	bi = m.G1
	if bi == 0 {
		goto ac
	}
	P = C
ad:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(O == 1) != 0 {
		goto ae
	}
af:
	bm = m.G1
	if bm == 0 {
		goto ag
	}
ah:
	bw = m.G1
	if bw == 1 {
		q = aa
		r = ab
		s = ac
		t = ad
		u = 4
		goto a
	}
	goto H
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	p = a3
	N = a4
	af = a5
	goto T
c:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = al
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ak
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 12
	goto ah
U:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	O = bc
	goto V
W:
	C = af
	goto X
Y:
	ag = bd
	goto Z
aa:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(O == ah) != 0 {
		goto ai
	}
aj:
	bh = m.G1
	if bh == 0 {
		goto ak
	}
	goto ab
ai:
	ai = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, ai)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		ak = C
		al = ai
		goto c
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	bj = Fn5003(m, p)
	a = m.M
	b = m.StepsLeft
	P = bj
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5002(m, p, P, N)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bl = m.G1
	if bl == aj {
		ak = P
		al = aj
		goto c
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn443(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var k, aV, aW, aX, aY, aZ, i, a0, a1, a2, a3, a4, a5, b, ac, ad int32
	var ae, J, p, a6, a7, a8, a9, ba, bb, bc, q, bd, be, af, ag, w int32
	var h, x, bf, ah, bg, ai, y, bh, bi, bj, bk, bl, z, bm, bn, bo int32
	var c, aj, ak, bp, bq, br, bs, bt, bu, bv, al, bw, bx, am, an, A int32
	var ao, g, by, bz, bA, K, ap, aq, r, ar, as, L, at, au, bB, av int32
	var aw, N, bC, ax, bD, bE, ay, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, B, bR, bS, bT, bU, bV, bW, az, s, bX, bY, t, u int32
	var bZ, aA, b0, aB, l, n, e, b1, aC, b2, b3, aD, aE, b4, f, aF int32
	var b5, aG, aH, aI, aJ, b6, b7, O, P, b8, aK, aL, aM, aN, b9, ca int32
	var Q, aO, aP, aQ, aR, aS, cb, cc, aT, R, S, T, cd, ce, U, V int32
	var W, cf, cg, X, Y, ch, ci, cj, ck, C, D, E, F, G, H, cl int32
	var cm, cn, co, cp, cq, j, cr, cs, ct int32
	var cu, o, cv, Z, cw, aU, cx, v, aa, ab, I float64
	k = 0
	aV = m.G1
	if aV == 2 {
		goto e
	}
	b = l0
	ac = k
	ad = k
	ae = k
	J = k
	o = float64(0)
	p = k
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	q = k
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	w = ac
	h = ad
	x = ae
j:
	bf = m.G1
	if x != 0 {
		goto k
	}
	ah = 1
l:
	if ah != 0 {
		goto m
	}
	s = w
n:
	bX = m.G1
	if bX == 0 {
		goto o
	}
	t = x
	u = J
p:
	bZ = m.G1
	if bZ == 0 {
		goto q
	}
	l = s
	n = u
	e = p
r:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	v = o
t:
	b3 = m.G1
	if b3 == 0 {
		goto u
	}
	R = l
	S = n
	aa = v
	T = e
v:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
x:
	U = R
	V = S
	ab = aa
	W = T
b:
	cf = m.G1
	if cf == 0 {
		goto y
	}
	X = b
	Y = U
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(q == 3) != 0 {
		goto A
	}
B:
	cj = m.G1
	if cj == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 32
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cu = *(*float64)(unsafe.Add(a, uint32(i)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = a0
	ac = a5
	ad = a1
	ae = a2
	J = a3
	o = cu
	p = a4
	goto f
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = H
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = G
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = I
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 32
	m.StepsLeft = d
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	q = bc
	goto h
i:
	be = m.G0
	af = be - 16
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	w = ag
	h = af
	x = base.B2i32(ag&128 == 0)
	goto j
k:
	ah = bf
	goto l
m:
	bg = m.G1
	ai = 0
	if base.B2i32(bg == ai)|base.B2i32(q == ai) != 0 {
		goto D
	}
E:
	bV = m.G1
	if bV != 0 {
		goto F
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)))
	az = bW
G:
	s = az
	goto n
D:
	y = 0
	bh = m.G1
	if bh == 2 {
		goto H
	}
	c = b
	aj = y
	ak = y
	Z = float64(0)
I:
	bp = m.G1
	if bp == 2 {
		goto J
	}
	al = y
K:
	bw = m.G1
	if bw == 0 {
		goto L
	}
	A = aj
	ao = y
	g = ak
M:
	by = m.G1
	if by == 0 {
		goto N
	}
	N = A
O:
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(al == ax) != 0 {
		goto P
	}
	aU = Z
Q:
	bE = m.G1
	if bE == 0 {
		goto R
	}
c:
	bK = m.G1
	if bK == 0 {
		goto S
	}
d:
	bU = m.G1
	if bU == 1 {
		C = b
		D = w
		E = x
		F = J
		I = o
		G = p
		H = 0
		goto a
	}
	goto E
H:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 20
	bl = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cv = *(*float64)(unsafe.Add(a, uint32(z)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bm
	aj = bo
	ak = bn
	Z = cv
	goto I
T:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = Z
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	goto d
J:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	al = bv
	goto K
L:
	bx = m.G0
	am = bx - 16
	m.G0 = am
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	A = an
	ao = an & 4
	g = am
	goto M
N:
	if ao != 0 {
		goto c
	}
	if A&2 != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A | 2
	K = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = 63
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = K&ap - aq + int32(uint32(K)>>12)&31*3600 + int32(uint32(K)>>6)&ap*60
	ar = 86400
	if 86399 < uint32(r) {
		goto V
	}
	as = r
W:
	if r < 0 {
		goto X
	}
	L = as
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	at = L
	au = aq
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = at + au
	if av < 0 {
		goto aa
	}
	aw = base.B2i32(86399 < uint32(av))
ab:
	N = bB + aw
	goto O
U:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	at = bA
	au = bz
	goto Z
V:
	as = r - ar
	goto W
X:
	L = r + ar
	goto Y
aa:
	aw = -1
	goto ab
P:
	m.StepsLeft = d - 1
	cw = Fn452(m, c)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto T
	}
	aU = cw
	goto Q
R:
	ay = 4
	m.StepsLeft = d - 1
	Fn450(m, N, aU, g+12, g+8, g+ay)
	a = m.M
	d = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG | ay
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH&131071 | bI<<22 | bJ<<17
	goto c
S:
	m.G0 = g + 16
	goto d
F:
	az = w
	goto G
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = bY
	u = s & 128
	goto p
q:
	if u != 0 {
		R = s
		S = u
		aa = o
		T = p
		goto v
	}
	aA = s & 1
	if aA != 0 {
		U = aA
		V = u
		ab = o
		W = p
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = int32(uint32(aB)>>17) & 31
	n = b0
	e = int32(uint32(aB)>>22) & 15
	goto r
s:
	m.StepsLeft = d - 1
	cx = Fn449(m, b)
	a = m.M
	d = m.StepsLeft
	aC = 1
	b2 = m.G1
	if b2 == aC {
		C = b
		D = l
		E = t
		F = n
		I = o
		G = e
		H = aC
		goto a
	}
	v = cx
	goto t
u:
	aD = h + 12
	aE = h + 8
	b4 = base.B2i32(e < 3)
	f = n - b4
	if base.F64_eq(v, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto ac
	}
	if e < 3 {
		goto ad
	}
	P = e
ae:
	b8 = base.I32_div_s(P*979-2919, int32(32))
	aK = f * 1461
	aL = 2
	if f < 0 {
		goto af
	}
	aM = int32(uint32(aK) >> (uint(aL) % 32))
ag:
	if f < 0 {
		goto ah
	}
	ca = base.I32_div_u_s(f, int32(100))
	Q = ca
ai:
	aO = l + b8 + aM - Q + Q>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(aO), v) != 0 {
		goto aj
	}
	aR = aO
	aS = 1
ak:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aS
	*(*int32)(unsafe.Add(a, uint32(aD))) = aR
al:
	cb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(b)))
	aT = cc | 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	U = aT
	V = n
	ab = v
	W = e
	goto b
ac:
	if e < 3 {
		goto am
	}
	aF = e
an:
	b5 = base.I32_div_s(aF*979-2919, int32(32))
	aG = f * 1461
	aH = 2
	if f < 0 {
		goto ao
	}
	aI = int32(uint32(aG) >> (uint(aH) % 32))
ap:
	if f < 0 {
		goto aq
	}
	b7 = base.I32_div_u_s(f, int32(100))
	O = b7
ar:
	*(*int32)(unsafe.Add(a, uint32(aD))) = l + b5 + aI - O + O>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	goto al
am:
	aF = e + 12
	goto an
ao:
	aI = aG >> (uint(aH) % 32)
	goto ap
aq:
	aJ = -1
	b6 = base.I32_div_u_s(f^aJ, int32(100))
	O = b6 ^ aJ
	goto ar
ad:
	P = e + 12
	goto ae
af:
	aM = aK >> (uint(aL) % 32)
	goto ag
ah:
	aN = -1
	b9 = base.I32_div_u_s(f^aN, int32(100))
	Q = b9 ^ aN
	goto ai
aj:
	aP = 0
	if e < 3 {
		goto as
	}
	aQ = aP
at:
	aR = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(n+aQ+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(P+1), float64(30.6001)))), base.F64_convert_i32_s(l)), float64(-1524)))
	aS = aP
	goto ak
as:
	aQ = -1
	goto at
w:
	m.StepsLeft = d - 1
	Fn455(m, b)
	a = m.M
	d = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		C = b
		D = R
		E = t
		F = S
		I = aa
		G = T
		H = 2
		goto a
	}
	goto x
y:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = cg
	Y = h + 4
	goto z
A:
	m.StepsLeft = d - 1
	Fn446(m, t, X, Y)
	a = m.M
	d = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = X
		D = Y
		E = t
		F = V
		I = ab
		G = W
		H = 3
		goto a
	}
	goto B
C:
	ck = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.G0 = h + 16
	m.StepsLeft = d
	return ck
}
func Fn455(m *base.Module, l0 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, ak, al, am, an, ao, g, ap, aq, ar, as, at, b, v, w, x int32
	var y, au, av, aw, ax, ay, az, aA, z, aB, aC, A, aD, B, h, aE int32
	var aF, C, j, l, c, aG, D, aH, aI, E, F, aJ, d, G, aK, H int32
	var I, J, K, aL, aM, o, p, aN, L, N, O, P, aO, aP, q, Q int32
	var R, S, T, U, V, r, aQ, W, aR, k, X, Y, s, Z, aa, ab int32
	var ac, ad, ae, n, af, ag, aS, ah, ai, aj, aT, aU, aV, aW, aX, aY int32
	var aZ, i, a0, a1, a2 int32
	var a3, t, a4, u float64
	f = 0
	ak = m.G1
	if ak == 2 {
		goto b
	}
	b = l0
	v = f
	w = f
	x = f
	y = f
	t = float64(0)
c:
	au = m.G1
	if au == 2 {
		goto d
	}
	z = f
e:
	aB = m.G1
	if aB == 0 {
		goto f
	}
	B = f
	h = v
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	j = w
	l = x
	c = y
i:
	aG = m.G1
	D = 0
	if base.B2i32(aG == D)|base.B2i32(z == D) != 0 {
		goto j
	}
	u = t
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
a:
	aT = m.G1
	if aT == 0 {
		goto m
	}
n:
	m.StepsLeft = e
	return
b:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a3 = *(*float64)(unsafe.Add(a, uint32(g)+20))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = ap
	v = at
	w = aq
	x = ar
	y = as
	t = a3
	goto c
o:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	*(*float64)(unsafe.Add(a, uint32(i)+20)) = t
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 28
	m.StepsLeft = e
	return
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	z = aA
	goto e
f:
	aC = m.G0
	A = aC - 16
	m.G0 = A
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = aD & 1
	h = A
	goto g
h:
	if B != 0 {
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = int32(uint32(C)>>17) & 31
	l = aF
	c = int32(uint32(C)>>22) & 15
	goto i
j:
	m.StepsLeft = e - 1
	a4 = Fn452(m, b)
	a = m.M
	e = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto o
	}
	u = a4
	goto k
l:
	E = h + 12
	F = h + 8
	aJ = base.B2i32(c < 3)
	d = l - aJ
	if base.F64_eq(u, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto p
	}
	if c < 3 {
		goto q
	}
	p = c
r:
	aN = base.I32_div_s(p*979-2919, int32(32))
	L = d * 1461
	N = 2
	if d < 0 {
		goto s
	}
	O = int32(uint32(L) >> (uint(N) % 32))
t:
	if d < 0 {
		goto u
	}
	aP = base.I32_div_u_s(d, int32(100))
	q = aP
v:
	Q = j + aN + O - q + q>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(Q), u) != 0 {
		goto w
	}
	T = Q
	U = 1
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = U
	*(*int32)(unsafe.Add(a, uint32(E))) = T
y:
	V = *(*int32)(unsafe.Add(a, uint32(b)+20))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r&8 != 0 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = W + aR
	X = 86400
	if 86399 < uint32(k) {
		goto A
	}
	Y = k
B:
	if k < 0 {
		goto C
	}
	s = Y
D:
	Z = 3600
	aa = base.I32_div_s(s, Z)
	ab = s - aa*Z
	ac = 60
	ad = base.I32_div_s(base.I32_extend16_s(ab), ac)
	ae = V&66977792 | aa<<12 | base.I32_extend16_s(ab-ad*ac) | base.I32_extend16_s(ad)<<6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	n = ae
	af = r | 8
	ag = W
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = af | 1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ah = 63
	ai = n&ah - ag + int32(uint32(n)>>12)&31*3600 + int32(uint32(n)>>6)&ah*60
	if ai < 0 {
		goto F
	}
	aj = base.B2i32(86399 < uint32(ai))
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS + aj
	goto a
p:
	if c < 3 {
		goto H
	}
	G = c
I:
	aK = base.I32_div_s(G*979-2919, int32(32))
	H = d * 1461
	I = 2
	if d < 0 {
		goto J
	}
	J = int32(uint32(H) >> (uint(I) % 32))
K:
	if d < 0 {
		goto L
	}
	aM = base.I32_div_u_s(d, int32(100))
	o = aM
M:
	*(*int32)(unsafe.Add(a, uint32(E))) = j + aK + J - o + o>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	goto y
H:
	G = c + 12
	goto I
J:
	J = H >> (uint(I) % 32)
	goto K
L:
	K = -1
	aL = base.I32_div_u_s(d^K, int32(100))
	o = aL ^ K
	goto M
q:
	p = c + 12
	goto r
s:
	O = L >> (uint(N) % 32)
	goto t
u:
	P = -1
	aO = base.I32_div_u_s(d^P, int32(100))
	q = aO ^ P
	goto v
w:
	R = 0
	if c < 3 {
		goto N
	}
	S = R
O:
	T = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(l+S+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(p+1), float64(30.6001)))), base.F64_convert_i32_s(j)), float64(-1524)))
	U = R
	goto x
N:
	S = -1
	goto O
z:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = V
	af = r
	ag = aQ
	goto E
A:
	Y = k - X
	goto B
C:
	s = k + X
	goto D
F:
	aj = -1
	goto G
m:
	m.G0 = h + 16
	goto n
}
func Fn587(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, b8, b9, ca, cb, cc, y, cd, ce, cf, cg, ch, bg, bh, X, bi int32
	var k, ci, cj, ck, cl, cm, cn, co, j, cp, cq, aH, bj, cr, aI, bk int32
	var cs, ct, cu, Y, Z, z, cv, bl, bm, cw, cx, cy, cz, cA, aJ, cB int32
	var cC, cD, aa, ab, bn, cE, cF, cG, cH, cI, cJ, cK, bo, cL, cM, bp int32
	var A, cN, bq, cO, cP, aK, cQ, cR, cS, cT, br, cU, cV, bs, aL, cW int32
	var cX, cY, cZ, c0, c1, aM, c2, c3, c4, bt, c5, ac, c6, ad, c7, c8 int32
	var bu, aN, bv, c9, da, db, ae, af, B, dc, aO, dd, de, df, dg, dh int32
	var C, di, dj, dk, dl, dm, c, D, e, bw, l, dn, do, dp, dq, dr int32
	var ds, dt, E, du, F, dv, dw, aP, aQ, dx, bx, dy, dz, n, dA, by int32
	var dB, f, G, dC, dD, dE, bz, dF, dG, bA, dH, aR, dI, dJ, ag, dK int32
	var dL, dM, bB, bC, dN, H, ah, ai, dO, dP, dQ, aj, ak, al, am, dR int32
	var dS, dT, dU, dV, dW, I, dX, dY, dZ, an, bD, d0, aS, d1, ao, aT int32
	var aU, d2, aV, d3, d4, d5, d6, d7, aW, d8, d9, ea, ap, bE, bF, eb int32
	var ec, ed, ee, ef, eg, eh, aq, ei, ej, aX, g, ar, ek, bG, el, em int32
	var o, en, eo, as, ep, eq, at, au, er, bH, es, et, J, p, eu, ev int32
	var av, ew, ex, ey, aY, aZ, ez, a0, a1, a2, a3, eA, eB, eC, eD, eE int32
	var eF, a4, eG, eH, eI, bI, eJ, a5, bJ, eK, bK, K, bL, a6, eL, aw int32
	var eM, eN, eO, ax, eP, eQ, bM, a7, bN, eR, eS, eT, L, ay, eU, a8 int32
	var eV, eW, eX, eY, eZ, N, e0, e1, e2, e3, e4, d, O, h, bO, q int32
	var e5, e6, e7, e8, e9, fa, fb, P, fc, Q, fd, fe, a9, ba, ff, bP int32
	var fg, fh, r, fi, bQ, fj, i, R, fk, fl, fm, bR, fn, fo, bS, fp int32
	var bb, fq, fr, az, fs, ft, fu, bT, bU, fv, S, aA, aB, fw, fx, fy int32
	var aC, aD, aE, aF, fz, fA, fB, fC, fD, fE, T, fF, fG, fH, aG, fI int32
	var bV, fJ, fK, bW, bc, bX, bY, fL, bd, fM, fN, fO, fP, fQ, bZ, fR int32
	var fS, U, b0, fT, fU, fV, fW, fX, fY, fZ, be, f0, f1, b1, V, b2 int32
	var f2, f3, b3, f4, f5, f6, f7, bf, f8, b4, f9, ga, b5, b6, gb, gc int32
	var gd, ge, gf, gg, b7, gh, gi, gj, gk, gl, gm, s, t, u, v, w int32
	var gn, gp, gq, gr, gs, gt, W, gu, gv, gw int32
	_, _ = dD, fl
	x = 0
	b8 = m.G1
	if b8 == 2 {
		goto n
	}
	bg = l0
	bh = x
	X = x
	bi = x
	k = x
o:
	ci = m.G1
	if ci == 2 {
		goto p
	}
	j = x
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	Y = bg
	Z = bh
	z = bi
s:
	cv = m.G1
	bl = 0
	if base.B2i32(cv == bl)|base.B2i32(j == bl) != 0 {
		goto t
	}
	ac = Y
u:
	c6 = m.G1
	if c6 != 0 {
		goto v
	}
	ad = base.B2i32(ac != 2)
w:
	c7 = m.G1
	if c7 == 0 {
		goto x
	}
	ae = ac
	af = ad
	B = X
y:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(j == 1) != 0 {
		goto z
	}
	aS = af
A:
	d1 = m.G1
	if d1 == 0 {
		K = ae
		bL = aS
		a6 = B
		goto B
	}
	ao = ae
	aT = aS
	aU = B
C:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	a5 = ao
E:
	bJ = 1
	eK = m.G1
	if eK != 0 {
		goto F
	}
	bK = a5<<(uint(bJ)%32) | bJ
G:
	K = bK
	bL = aT
	a6 = aU
B:
	eL = m.G1
	if eL != 0 {
		goto H
	}
	aw = z + 12
I:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
	ax = aw
K:
	eP = m.G1
	if eP == 0 {
		goto L
	}
	L = a6
	ay = k
M:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	bV = K
O:
	fJ = m.G1
	fK = m.G1
	if fK != 0 {
		goto P
	}
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bc = bW
	bX = base.B2i32(bW == 0)
Q:
	if bX != 0 {
		goto R
	}
	bY = 1
S:
	if bY != 0 {
		goto T
	}
U:
	gm = m.G1
	if gm == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 20
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = cd
	bh = ch
	X = ce
	bi = cf
	k = cg
	goto o
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = w
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(W))) = s
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = v
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 20
	m.StepsLeft = b
	return 0
p:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	j = co
	goto q
r:
	cq = m.G0
	aH = 16
	bj = cq - aH
	m.G0 = bj
	cr = m.G0
	aI = cr - aH
	m.G0 = aI
	m.StepsLeft = b - 1
	bk = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bk
	cs = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	m.G0 = aI + aH
	cu = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = ct
	Z = cu
	z = bj
	goto s
t:
	bm = 0
	cw = m.G1
	if cw == 2 {
		goto W
	}
	aa = Y
	ab = Z
	bn = bm
X:
	cE = m.G1
	if cE == 2 {
		goto Y
	}
	bo = bm
Z:
	cL = m.G1
	if cL == 0 {
		goto aa
	}
	A = bn
ab:
	cN = m.G1
	bq = 0
	if base.B2i32(cN == bq)|base.B2i32(bo == bq) != 0 {
		goto ac
	}
	aK = aa
ad:
	cQ = m.G1
	if cQ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c5 = m.G1
	if c5 == 1 {
		s = Y
		t = Z
		u = X
		v = k
		w = 0
		goto a
	}
	ac = bt
	goto u
W:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cC = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aa = cB
	ab = cC
	bn = cD
	goto X
af:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aa
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = A
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	bt = 0
	goto i
Y:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bo = cK
	goto Z
aa:
	cM = m.G0
	bp = cM - 16
	m.G0 = bp
	A = bp
	goto ab
ac:
	m.StepsLeft = b - 1
	cO = Fn5004(m, aa, 19480624)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto af
	}
	aK = cO
	goto ad
ae:
	if ab == 3249 {
		goto ag
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	br = *(*int32)(unsafe.Add(a, uint32(cT+48)))
	if br == 0 {
		aL = 2
		goto j
	}
	m.StepsLeft = b - 1
	cU = Fn9902(m, br, ab, A+12)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if cU != 0 {
		goto ah
	}
	bs = 2
ai:
	aL = bs
j:
	m.G0 = A + 16
	bt = aL
	goto i
ag:
	cR = *(*int32)(unsafe.Add(a, uint32(aK+24)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR+52)))
	aL = cS
	goto j
ah:
	bs = cV
	goto ai
v:
	ad = Z
	goto w
x:
	if ad != 0 {
		ao = ac
		aT = ad
		aU = X
		goto C
	}
	c8 = m.G0
	bu = 16
	aN = c8 - bu
	m.G0 = aN
	m.StepsLeft = b - 1
	bv = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bv
	c9 = *(*int32)(unsafe.Add(a, uint32(bv+28)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+8)))
	m.G0 = aN + bu
	db = *(*int32)(unsafe.Add(a, _consts[0]))
	ae = 1
	af = da
	B = db
	goto y
z:
	aO = 0
	dd = m.G1
	if dd == 2 {
		goto aj
	}
	c = af
	D = B
	e = 1
	bw = aO
	l = aO
ak:
	dn = m.G1
	if dn == 2 {
		goto al
	}
	E = aO
am:
	du = m.G1
	if du != 0 {
		goto an
	}
	F = base.B2i32(c == 0)
ao:
	dv = m.G1
	if dv == 0 {
		goto ap
	}
	aQ = F
aq:
	dx = m.G1
	bx = 0
	if base.B2i32(dx == bx)|base.B2i32(E == bx) != 0 {
		goto ar
	}
	n = aQ
as:
	dA = m.G1
	if dA == 0 {
		goto at
	}
	f = c
	G = l
au:
	dC = m.G1
	if dC|G == 0 {
		goto av
	}
	dE = m.G1
	if f != 0 {
		goto aw
	}
	bz = 1
ax:
	if bz != 0 {
		goto ay
	}
	ag = f
az:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(E == 2) != 0 {
		goto aA
	}
	bB = ag
aB:
	bC = bB
aC:
	dN = m.G1
	if dN == 0 {
		goto aD
	}
	H = bC
	ah = n
	ai = G
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(E == 3) != 0 {
		goto aE
	}
aF:
	dQ = m.G1
	if dQ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bD = 1
	d0 = m.G1
	if d0 == bD {
		s = ae
		t = af
		u = B
		v = k
		w = bD
		goto a
	}
	aS = an
	goto A
aj:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 20
	dh = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(C)))
	dj = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	c = di
	D = dm
	e = dj
	bw = dk
	l = dl
	goto ak
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = am
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = al
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	an = 0
	goto b
al:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	E = dt
	goto am
an:
	F = bw
	goto ao
ap:
	if F != 0 {
		H = c
		ah = F
		ai = l
		goto f
	}
	if c&3 != 0 {
		H = c
		ah = F
		ai = l
		goto f
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aP = dw & 8
	if aP != 0 {
		H = c
		ah = aP
		ai = l
		goto f
	}
	aQ = aP
	goto aq
ar:
	m.StepsLeft = b - 1
	dy = Fn5004(m, c, 19480624)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		aj = c
		ak = aQ
		al = l
		am = 0
		goto c
	}
	n = dy
	goto as
at:
	by = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if D != 3249 {
		dB = *(*int32)(unsafe.Add(a, uint32(by+48)))
		f = dB
		G = base.B2i32(e != 2)
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(by+52))) = e
	an = e
	goto b
av:
	if f == 0 {
		bC = f
		goto aC
	}
	m.StepsLeft = b - 1
	dD = Fn9905(m, f, D)
	a = m.M
	b = m.StepsLeft
	an = e
	goto b
aw:
	bz = dE
	goto ax
ay:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(E == 1) != 0 {
		goto aH
	}
	aR = f
aI:
	dI = m.G1
	if dI == 0 {
		goto aJ
	}
aK:
	ag = aR
	goto az
aH:
	m.StepsLeft = b - 1
	dG = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dH = m.G1
	if dH == bA {
		aj = f
		ak = n
		al = G
		am = bA
		goto c
	}
	aR = dG
	goto aI
aJ:
	dJ = *(*int32)(unsafe.Add(a, uint32(n+24)))
	*(*int32)(unsafe.Add(a, uint32(dJ+48))) = aR
	goto aK
aA:
	m.StepsLeft = b - 1
	dL = Fn9903(m, ag, D, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		aj = ag
		ak = n
		al = G
		am = 2
		goto c
	}
	bB = dL
	goto aB
aD:
	an = e
	goto b
aE:
	m.StepsLeft = b - 1
	Fn5099(m, H, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		aj = H
		ak = ah
		al = ai
		am = 3
		goto c
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aV = 0
	d3 = m.G1
	if d3 == 2 {
		goto aL
	}
	ap = ao
	bE = aV
	bF = aV
aM:
	eb = m.G1
	if eb == 2 {
		goto aN
	}
	aq = aV
aO:
	ei = m.G1
	if ei == 0 {
		goto aP
	}
	g = bE
	ar = bF
aQ:
	ek = m.G1
	bG = 0
	if base.B2i32(ek == bG)|base.B2i32(aq == bG) != 0 {
		goto aR
	}
	o = ap
aS:
	en = m.G1
	if en == 0 {
		goto aT
	}
	as = ar
aU:
	ep = m.G1
	if ep == 0 {
		goto aV
	}
	at = o
	au = g
aW:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aq == 1) != 0 {
		goto aX
	}
aY:
	et = m.G1
	if et == 0 {
		goto aZ
	}
	J = at
	p = au
a0:
	eu = m.G1
	if eu == 0 {
		goto a1
	}
	av = J
a2:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(aq == 2) != 0 {
		goto a3
	}
a4:
	ey = m.G1
	if ey == 0 {
		goto a5
	}
	aY = av
	aZ = p
k:
	ez = m.G1
	if ez == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eJ = m.G1
	if eJ == 1 {
		s = ao
		t = aT
		u = aU
		v = k
		w = 2
		goto a
	}
	a5 = bI
	goto E
aL:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ap = d8
	bE = ea
	bF = d9
	goto aM
g:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = a3
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 12
	bI = 0
	goto l
aN:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aq = eh
	goto aO
aP:
	ej = m.G0
	aX = ej - 32
	m.G0 = aX
	g = aX
	ar = aX + 28
	goto aQ
aR:
	m.StepsLeft = b - 1
	el = Fn7348(m, ap, ar)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		a0 = ap
		a1 = g
		a2 = ar
		a3 = 0
		goto g
	}
	o = el
	goto aS
aT:
	eo = *(*int32)(unsafe.Add(a, uint32(g)+28))
	as = base.B2i32(eo == 0)
	goto aU
aV:
	if as != 0 {
		J = o
		p = g
		goto a0
	}
	if 4294934527 < uint32(o) {
		aY = o
		aZ = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	eq = *(*int32)(unsafe.Add(a, _consts[1]))
	at = eq
	au = g + 16
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4959(m, at, 16977963, au)
	a = m.M
	b = m.StepsLeft
	bH = 1
	es = m.G1
	if es == bH {
		a0 = at
		a1 = au
		a2 = as
		a3 = bH
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	if uint32(J) < 65536 {
		aY = J
		aZ = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	ev = *(*int32)(unsafe.Add(a, _consts[1]))
	av = ev
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4959(m, av, 16978016, p)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		a0 = av
		a1 = p
		a2 = as
		a3 = 2
		goto g
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	m.G0 = aZ + 32
	bI = aY & 65535
	goto l
F:
	bK = a5
	goto G
H:
	aw = bL
	goto I
J:
	m.StepsLeft = b - 1
	eN = Fn5172(m, 462, 2, aw)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		s = K
		t = aw
		u = a6
		v = k
		w = 3
		goto a
	}
	ax = eN
	goto K
L:
	eQ = m.G0
	bM = 16
	a7 = eQ - bM
	m.G0 = a7
	m.StepsLeft = b - 1
	bN = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = bN
	eR = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR+8)))
	m.G0 = a7 + bM
	eT = *(*int32)(unsafe.Add(a, _consts[0]))
	L = eS
	ay = eT
	goto M
N:
	a8 = 0
	eV = m.G1
	if eV == 2 {
		goto a7
	}
	d = L
	O = ay
	h = K
	bO = a8
	q = a8
a8:
	e5 = m.G1
	if e5 == 2 {
		goto a9
	}
	P = a8
ba:
	fc = m.G1
	if fc != 0 {
		goto bb
	}
	Q = base.B2i32(d == 0)
bc:
	fd = m.G1
	if fd == 0 {
		goto bd
	}
	ba = Q
be:
	ff = m.G1
	bP = 0
	if base.B2i32(ff == bP)|base.B2i32(P == bP) != 0 {
		goto bf
	}
	r = ba
bg:
	fi = m.G1
	if fi == 0 {
		goto bh
	}
	i = d
	R = q
bi:
	fk = m.G1
	if fk|R == 0 {
		goto bj
	}
	fm = m.G1
	if i != 0 {
		goto bk
	}
	bR = 1
bl:
	if bR != 0 {
		goto bm
	}
	az = i
bn:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(P == 2) != 0 {
		goto bo
	}
	bT = az
bp:
	bU = bT
bq:
	fv = m.G1
	if fv == 0 {
		goto br
	}
	S = bU
	aA = r
	aB = R
h:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(P == 3) != 0 {
		goto bs
	}
bt:
	fy = m.G1
	if fy == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fI = m.G1
	if fI == 1 {
		s = K
		t = ax
		u = L
		v = ay
		w = 4
		goto a
	}
	bV = aG
	goto O
a7:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 20
	eZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(N)))
	e1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d = e0
	O = e4
	h = e1
	bO = e2
	q = e3
	goto a8
e:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = aF
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aC
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aE
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	aG = 0
	goto d
a9:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	P = fb
	goto ba
bb:
	Q = bO
	goto bc
bd:
	if Q != 0 {
		S = d
		aA = Q
		aB = q
		goto h
	}
	if d&3 != 0 {
		S = d
		aA = Q
		aB = q
		goto h
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	a9 = fe & 8
	if a9 != 0 {
		S = d
		aA = a9
		aB = q
		goto h
	}
	ba = a9
	goto be
bf:
	m.StepsLeft = b - 1
	fg = Fn5004(m, d, 19480624)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		aC = d
		aD = ba
		aE = q
		aF = 0
		goto e
	}
	r = fg
	goto bg
bh:
	bQ = *(*int32)(unsafe.Add(a, uint32(r+24)))
	if O != 3249 {
		fj = *(*int32)(unsafe.Add(a, uint32(bQ+48)))
		i = fj
		R = base.B2i32(h != 2)
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bQ+52))) = h
	aG = h
	goto d
bj:
	if i == 0 {
		bU = i
		goto bq
	}
	m.StepsLeft = b - 1
	fl = Fn9905(m, i, O)
	a = m.M
	b = m.StepsLeft
	aG = h
	goto d
bk:
	bR = fm
	goto bl
bm:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(P == 1) != 0 {
		goto bv
	}
	bb = i
bw:
	fq = m.G1
	if fq == 0 {
		goto bx
	}
by:
	az = bb
	goto bn
bv:
	m.StepsLeft = b - 1
	fo = Fn9897(m, 0)
	a = m.M
	b = m.StepsLeft
	bS = 1
	fp = m.G1
	if fp == bS {
		aC = i
		aD = r
		aE = R
		aF = bS
		goto e
	}
	bb = fo
	goto bw
bx:
	fr = *(*int32)(unsafe.Add(a, uint32(r+24)))
	*(*int32)(unsafe.Add(a, uint32(fr+48))) = bb
	goto by
bo:
	m.StepsLeft = b - 1
	ft = Fn9903(m, az, O, h)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		aC = az
		aD = r
		aE = R
		aF = 2
		goto e
	}
	bT = ft
	goto bp
br:
	aG = h
	goto d
bs:
	m.StepsLeft = b - 1
	Fn5099(m, S, 16807536, 0)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		aC = S
		aD = aA
		aE = aB
		aF = 3
		goto e
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bc = bV
	bX = L
	goto Q
R:
	bY = fJ
	goto S
T:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(j == 5) != 0 {
		goto bz
	}
bA:
	gl = m.G1
	if gl == 0 {
		goto bB
	}
	goto U
bz:
	bd = 0
	fM = m.G1
	if fM == 2 {
		goto bC
	}
	U = bc
	b0 = bd
bD:
	fT = m.G1
	if fT == 2 {
		goto bE
	}
	be = bd
bF:
	f0 = m.G1
	if f0 == 0 {
		goto bG
	}
	V = b0
	b2 = bd
bH:
	f2 = m.G1
	if f2 == 0 {
		goto bI
	}
bJ:
	f3 = m.G1
	b3 = 0
	if base.B2i32(f3 == b3)|base.B2i32(be == b3) != 0 {
		goto bK
	}
bL:
	f5 = m.G1
	if f5 == 0 {
		goto bM
	}
bN:
	f6 = m.G1
	if f6 == 0 {
		goto bO
	}
	bf = V
bP:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(be == 1) != 0 {
		goto bQ
	}
bR:
	ga = m.G1
	if ga == 0 {
		goto bS
	}
bT:
	gk = m.G1
	if gk == 1 {
		s = bc
		t = ax
		u = L
		v = ay
		w = 5
		goto a
	}
	goto bA
bC:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 8
	fQ = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fS = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	U = fR
	b0 = fS
	goto bD
m:
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = b6
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 4
	gg = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = U
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 8
	goto bT
bE:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	be = fZ
	goto bF
bG:
	f1 = m.G0
	b1 = f1 - 16
	m.G0 = b1
	V = b1
	b2 = base.B2i32(4294967287 < uint32(U-9))
	goto bH
bI:
	if b2 != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn4989(m, 16906043, V)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		b5 = V
		b6 = 0
		goto m
	}
	goto bL
bM:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.StepsLeft = b - 1
	f7 = Fn5140(m)
	a = m.M
	b = m.StepsLeft
	bf = f7
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn5165(m, bf, U)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	f9 = m.G1
	if f9 == b4 {
		b5 = bf
		b6 = b4
		goto m
	}
	goto bR
bS:
	base.Wasm_trap_unreachable()
	for {
	}
bB:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.G0 = z + 16
	m.StepsLeft = b
	return ax
}
func Fn629(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, az, aA, aB, aC, aD, n, aE, aF, aG, aH, o, U, V, p, aI int32
	var aJ, aK, aL, aM, aN, aO, f, aP, aQ, J, q, c, aR, W, X, Y int32
	var aS, aT, g, aU, Z, h, aa, ab, aV, r, s, i, t, K, aW, u int32
	var aX, aY, aZ, a0, a1, v, a2, a3, a4, a5, w, L, ac, ad, a6, a7 int32
	var a8, a9, ba, bb, bc, ae, bd, be, bf, N, O, bg, af, bh, bi, ag int32
	var bj, bk, bl, bm, bn, bo, bp, x, bq, br, bs, ah, ai, bt, j, bu int32
	var aj, bv, bw, ak, bx, by, y, z, bz, al, bA, bB, A, am, bC, bD int32
	var d, bE, B, bF, C, bG, an, D, bH, P, e, ao, ap, aq, ar, Q int32
	var as, at, au, R, av, aw, bI, k, ax, S, T, ay, bJ, bK, bL, bM int32
	var bN, E, F, G, H, bO, bP, bQ, bR, bS, bT, I, bU, bV, bW int32
	_ = bK
	l = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	o = l0
	U = l
	V = l
	p = l
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	f = l
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	q = U
	c = V
k:
	aR = m.G1
	W = 0
	if base.B2i32(aR == W)|base.B2i32(f == W) != 0 {
		goto l
	}
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	i = o
	t = q
	K = p
o:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	j = t
q:
	bu = m.G1
	if bu == 0 {
		goto r
	}
	y = j
	z = K
s:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
u:
	bB = m.G1
	if bB == 0 {
		goto v
	}
	S = i
	T = y
	ay = z
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 3) != 0 {
		goto x
	}
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = aE
	U = aG
	V = aH
	p = aF
	goto g
a:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = H
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	m.StepsLeft = b
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	f = aO
	goto i
j:
	aQ = m.G0
	J = aQ - 32
	m.G0 = J
	q = J + 24
	c = J
	goto k
l:
	X = 0
	Y = 1
	m.StepsLeft = b - 1
	Fn555(m, q, o, X, Y)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == Y {
		E = o
		F = q
		G = p
		H = X
		goto a
	}
	goto m
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	if g == 0 {
		goto A
	}
	Z = 32
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	switch h {
	case 0, 3:
		r = Z
		s = h
		goto d
	case 1, 2:
		ab = h
		goto B
	default:
	}
	aa = base.B2i32(h == 65533)
	if h == 65533 {
		r = Z
		s = aa
		goto d
	}
	ab = aa
B:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = aV*9 + 25
	s = ab
d:
	i = g
	t = r
	K = s
	goto o
A:
	r = 24
	s = p
	goto d
p:
	u = 0
	aX = m.G1
	if aX == 2 {
		goto C
	}
	w = u
	L = t
	ac = u
	ad = u
D:
	a6 = m.G1
	if a6 == 2 {
		goto E
	}
	ae = u
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
	N = ac
	O = ad
H:
	bg = m.G1
	af = 0
	if base.B2i32(bg == af)|base.B2i32(ae == af) != 0 {
		goto I
	}
	ag = w
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = 1
	bt = m.G1
	if bt == ai {
		E = i
		F = t
		G = K
		H = ai
		goto a
	}
	j = ah
	goto q
C:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = a2
	L = a3
	ac = a5
	ad = a4
	goto D
L:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = N
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	ah = 0
	goto e
E:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	ae = bc
	goto F
G:
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bf = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	N = be
	O = bf
	goto H
I:
	m.StepsLeft = b - 1
	bh = Fn9388(m, N, w, L, O)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto L
	}
	ag = bh
	goto J
K:
	ah = ag
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	aj = j + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bv&32 != 0 {
		goto M
	}
	ak = aj
N:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	y = ak
	z = by
	goto s
M:
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bw
	goto N
t:
	al = 0
	m.StepsLeft = b - 1
	Fn652(m, i, y, z, al, al)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		E = i
		F = y
		G = z
		H = 2
		goto a
	}
	goto u
v:
	A = *(*int32)(unsafe.Add(a, uint32(c)+24))
	am = A + 16
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if bC&32 != 0 {
		goto O
	}
	d = am
P:
	if d&3 == 0 {
		e = d
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bE == 0 {
		goto Q
	}
	B = d + 1
	if B&3 == 0 {
		e = B
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bF == 0 {
		k = B
		goto c
	}
	C = d + 2
	if C&3 == 0 {
		e = C
		goto b
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bG == 0 {
		k = C
		goto c
	}
	an = 3
	D = d + an
	if D&an == 0 {
		e = D
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if bH == 0 {
		k = D
		goto c
	}
	P = d + 4
	if P&3 != 0 {
		k = P
		goto c
	}
	e = P
b:
	ao = e - 5
	ap = e - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 4
	ar = ao + aq
	Q = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = Q
		goto R
	}
	au = ar
	R = Q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	aw = au + av
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bI != 0 {
		au = aw
		R = R + av
		goto S
	}
	k = aw
c:
	ax = k - d
T:
	S = ax
	T = A
	ay = A
	goto w
O:
	bD = *(*int32)(unsafe.Add(a, uint32(am)))
	d = bD
	goto P
Q:
	ax = 0
	goto T
x:
	m.StepsLeft = b - 1
	bK = Fn9391(m, T, S)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		E = S
		F = T
		G = ay
		H = 3
		goto a
	}
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 16
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.G0 = c + 32
	m.StepsLeft = b
	return bN
}
func Fn643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, by, bz, bA, bB, bC, G, bD, bE, bF, bG, ai, i, aH, H, bH int32
	var bI, bJ, bK, bL, bM, bN, l, bO, bP, I, J, c, bQ, aI, aj, bR int32
	var bS, bT, bU, bV, aJ, bW, bX, K, aK, bY, bZ, b0, b1, b2, b3, b4 int32
	var aL, b5, aM, j, aN, b6, b7, b8, aO, b9, ca, ak, cb, aP, cc, cd int32
	var ce, cf, cg, ch, ci, aQ, cj, ck, cl, aR, cm, aS, cn, co, L, cp int32
	var al, cq, cr, cs, ct, cu, am, cv, cw, cx, N, aT, an, cy, cz, cA int32
	var cB, cC, cD, cE, O, cF, cG, aU, p, cH, aV, cI, cJ, q, cK, P int32
	var cL, Q, cM, cN, cO, R, cP, aW, cQ, cR, S, cS, cT, cU, ao, cV int32
	var cW, cX, ap, aq, ar, cY, cZ, c0, c1, c2, c3, as, c4, c5, c6, aX int32
	var c7, c8, at, aY, c9, da, f, aZ, g, db, a0, r, a1, a2, s, dc int32
	var a3, t, a4, a5, u, dd, au, v, a6, a7, w, de, a8, a9, d, e int32
	var h, df, T, av, dg, ba, bb, bc, bd, aw, ax, U, n, o, V, be int32
	var dh, bf, bg, bh, x, W, di, X, dj, dk, dl, dm, dn, ay, do, dp int32
	var dq, y, bi, bj, dr, ds, dt, du, dv, dw, dx, z, dy, dz, bk, bl int32
	var k, bm, A, dA, dB, dC, bn, dD, dE, az, dF, Y, dG, B, dH, dI int32
	var bo, dJ, Z, dK, bp, dL, aa, dM, dN, dO, aA, dP, aB, dQ, dR, dS int32
	var ab, ac, ad, dT, dU, dV, dW, dX, dY, aC, dZ, d0, d1, bq, d2, ae int32
	var d3, af, d4, br, d5, d6, bs, bt, aD, aE, aF, d7, bu, aG, d8, d9 int32
	var ea, bv, bw, eb, bx, ec, C, D, E, F, ed, ee, ef, eg, eh, ei int32
	var ag, ej, ek, el int32
	var em int64
	ah = 0
	by = m.G1
	if by == 2 {
		goto o
	}
	ai = l0
	i = l1
	aH = ah
	H = ah
p:
	bH = m.G1
	if bH == 2 {
		goto q
	}
	l = ah
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	J = ai
	c = aH
t:
	bQ = m.G1
	aI = 0
	if base.B2i32(bQ == aI)|base.B2i32(l == aI) != 0 {
		goto u
	}
	aS = J
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	L = aS
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	c8 = m.G1
	if c8 == 0 {
		goto A
	}
	x = L
	W = H
B:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	ae = W
D:
	d3 = m.G1
	if d3 != 0 {
		goto E
	}
	af = base.B2i32(i != 0)
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
H:
	d6 = m.G1
	if d6 == 0 {
		goto I
	}
	aD = x
	aE = af
	aF = ae
J:
	d7 = m.G1
	if d7 == 0 {
		goto K
	}
	aG = aD
L:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	bv = aG
N:
	bw = bv
O:
	eb = m.G1
	if eb == 0 {
		goto P
	}
Q:
	bx = bw
R:
	ec = m.G1
	if ec == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	bE = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ai = bD
	i = bG
	aH = bE
	H = bF
	goto p
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = F
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	m.StepsLeft = b
	return 0
q:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	l = bN
	goto r
s:
	bP = m.G0
	I = bP - 32
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ai
	J = I + 12
	c = I
	goto t
u:
	aj = 0
	bR = m.G1
	if bR == 2 {
		goto T
	}
	K = J
	aK = aj
U:
	bY = m.G1
	if bY == 2 {
		goto V
	}
	aL = aj
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	j = aK
	aN = aj
Y:
	b6 = m.G1
	if b6 == 0 {
		goto Z
	}
aa:
	b8 = m.G1
	aO = 0
	if base.B2i32(b8 == aO)|base.B2i32(aL == aO) != 0 {
		goto ab
	}
	ak = j
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
ae:
	aP = ak
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cm = m.G1
	if cm == 1 {
		C = J
		D = i
		E = H
		F = 0
		goto b
	}
	aS = aR
	goto v
T:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	K = bW
	aK = bX
	goto U
ah:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = j
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	aR = 0
	goto f
V:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aL = b4
	goto W
X:
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	j = aM
	aN = base.B2i32(aM == 0)
	goto Y
Z:
	if aN != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b7&31 == 5 {
		aP = j
		goto af
	}
g:
	goto aa
ab:
	m.StepsLeft = b - 1
	b9 = Fn7537(m, j, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ah
	}
	ak = b9
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	goto ae
ag:
	aR = aP
	goto f
w:
	co = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = co
	goto x
y:
	al = 0
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	N = L
	aT = al
	an = al
aj:
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	O = al
al:
	cF = m.G1
	if cF == 0 {
		goto am
	}
	p = aT
an:
	cH = m.G1
	aV = 0
	if base.B2i32(cH == aV)|base.B2i32(O == aV) != 0 {
		goto ao
	}
	q = N
ap:
	cK = m.G1
	if cK != 0 {
		goto aq
	}
	P = base.B2i32(q == -1)
ar:
	cL = m.G1
	if cL == 0 {
		goto as
	}
	R = q
at:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(O == 1) != 0 {
		goto au
	}
av:
	cR = m.G1
	if cR == 0 {
		goto aw
	}
	S = R
h:
	cS = m.G1
	if cS == 0 {
		goto ax
	}
	ao = S
ay:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(O == 2) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
i:
	aX = 1
	c7 = m.G1
	if c7 == aX {
		C = L
		D = i
		E = H
		F = aX
		goto b
	}
	goto z
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(am)))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	N = cv
	aT = cx
	an = cw
	goto aj
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ar
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto i
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	O = cE
	goto al
am:
	cG = m.G0
	aU = cG - 16
	m.G0 = aU
	p = aU
	goto an
ao:
	m.StepsLeft = b - 1
	cI = Fn4484(m, N)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		ap = N
		aq = an
		ar = 0
		goto e
	}
	q = cI
	goto ap
aq:
	P = an
	goto ar
as:
	if P != 0 {
		cO = *(*int32)(unsafe.Add(a, _consts[3]))
		R = cO
		goto at
	}
	if 3 <= uint32(q) {
		goto aC
	}
aD:
	m.G0 = p + 16
	goto i
aC:
	m.StepsLeft = b - 1
	Q = Fn4491(m, q)
	a = m.M
	b = m.StepsLeft
	cM = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if cM != 1 {
		S = Q
		goto h
	}
	m.StepsLeft = b - 1
	cN = Fn4481(m, Q)
	a = m.M
	b = m.StepsLeft
	if cN != 0 {
		S = Q
		goto h
	}
	goto aD
au:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16798099, 0)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cQ = m.G1
	if cQ == aW {
		ap = R
		aq = P
		ar = aW
		goto e
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(S+4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	cU = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = cU
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16816994, p)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		ap = ao
		aq = P
		ar = 2
		goto e
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if i == 0 {
		goto aE
	}
aF:
	x = c + 24
	W = c + 12
	goto B
aE:
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = at + 16
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if c9&32 != 0 {
		goto aG
	}
	f = aY
aH:
	aZ = 0
	g = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if f&3 == aZ {
		goto j
	}
	if g == 0 {
		goto j
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if db == 0 {
		goto aI
	}
	a0 = 1
	r = g - a0
	a1 = 0
	a2 = base.B2i32(r != a1)
	s = f + a0
	if s&3 == a1 {
		d = s
		e = r
		h = a2
		goto a
	}
	if r == 0 {
		d = s
		e = r
		h = a2
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if dc == 0 {
		n = s
		o = r
		goto c
	}
	a3 = 2
	t = g - a3
	a4 = 0
	a5 = base.B2i32(t != a4)
	u = f + a3
	if u&3 == a4 {
		d = u
		e = t
		h = a5
		goto a
	}
	if t == 0 {
		d = u
		e = t
		h = a5
		goto a
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if dd == 0 {
		n = u
		o = t
		goto c
	}
	au = 3
	v = g - au
	a6 = 0
	a7 = base.B2i32(v != a6)
	w = f + au
	if w&au == a6 {
		d = w
		e = v
		h = a7
		goto a
	}
	if v == 0 {
		d = w
		e = v
		h = a7
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if de == 0 {
		n = w
		o = v
		goto c
	}
	a8 = 4
	a9 = g - a8
	d = f + a8
	e = a9
	h = base.B2i32(a9 != 0)
a:
	if h == 0 {
		goto k
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if df == 0 {
		ax = d
		U = e
		goto l
	}
	if uint32(e) < 4 {
		ax = d
		U = e
		goto l
	}
	T = d
	av = e
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	ba = dg ^ 0
	bb = -2139062144
	if (16843008-ba|ba)&bb != bb {
		n = T
		o = av
		goto c
	}
	bc = 4
	bd = T + bc
	aw = av - bc
	if 3 < uint32(aw) {
		T = bd
		av = aw
		goto aJ
	}
	ax = bd
	U = aw
l:
	if U == 0 {
		goto k
	}
	n = ax
	o = U
c:
	V = n
	be = o
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if 0 == dh {
		goto aL
	}
	bf = 1
	bg = be - bf
	if bg != 0 {
		V = V + bf
		be = bg
		goto aK
	}
k:
	bh = 0
aM:
	if bh != 0 {
		bx = 2
		goto R
	}
	goto aF
aG:
	da = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = da
	goto aH
j:
	d = f
	e = g
	h = base.B2i32(g != aZ)
	goto a
aI:
	n = f
	o = g
	goto c
aL:
	bh = V
	goto aM
C:
	X = 0
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	y = W
	bi = X
	bj = X
aO:
	dr = m.G1
	if dr == 2 {
		goto aP
	}
	z = X
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	k = bi
	bm = X
	A = bj
aS:
	dA = m.G1
	if dA == 0 {
		goto aT
	}
aU:
	dC = m.G1
	bn = 0
	if base.B2i32(dC == bn)|base.B2i32(z == bn) != 0 {
		goto aV
	}
	az = k
aW:
	dF = m.G1
	if dF == 0 {
		goto aX
	}
aY:
	Y = az
aZ:
	dG = m.G1
	if dG != 0 {
		goto a0
	}
	B = A + 12
a1:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(z == 1) != 0 {
		goto a2
	}
	Z = Y
a3:
	dK = m.G1
	if dK == 0 {
		goto a4
	}
	aa = Z
a5:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(z == 2) != 0 {
		goto a6
	}
a7:
	dO = m.G1
	if dO == 0 {
		goto a8
	}
	aA = aa
a9:
	dP = m.G1
	if dP == 0 {
		goto ba
	}
	aB = aA
bb:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(z == 3) != 0 {
		goto bc
	}
bd:
	dS = m.G1
	if dS == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d2 = m.G1
	if d2 == 1 {
		C = x
		D = i
		E = W
		F = 2
		goto b
	}
	ae = bq
	goto D
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	dp = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	y = do
	bi = dp
	bj = dq
	goto aO
d:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = ad
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ab
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = A
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	bq = 0
	goto m
aP:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	z = dx
	goto aQ
aR:
	dz = m.G0
	bk = dz - 16
	m.G0 = bk
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	k = bl
	bm = base.B2i32(bl == 0)
	A = bk
	goto aS
aT:
	if bm != 0 {
		goto n
	}
	if k&3 != 0 {
		goto n
	}
	dB = *(*int32)(unsafe.Add(a, uint32(k)))
	if dB&31 == 5 {
		Y = k
		goto aZ
	}
n:
	goto aU
aV:
	m.StepsLeft = b - 1
	dD = Fn7537(m, k, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ab = y
		ac = k
		ad = 0
		goto d
	}
	az = dD
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(y))) = az
	goto aY
a0:
	B = y
	goto a1
a2:
	m.StepsLeft = b - 1
	dI = Fn9492(m, Y, B)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dJ = m.G1
	if dJ == bo {
		ab = B
		ac = Y
		ad = bo
		goto d
	}
	Z = dI
	goto a3
a4:
	if Z != 0 {
		aA = Z
		goto a9
	}
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	dL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dL != 0 {
		aB = bp
		goto bb
	}
	aa = bp
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4959(m, aa, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		ab = B
		ac = aa
		ad = 2
		goto d
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.G0 = A + 16
	bq = aA
	goto m
bc:
	m.StepsLeft = b - 1
	Fn4959(m, aB, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		ab = B
		ac = aB
		ad = 3
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	af = i
	goto F
G:
	br = 1
	m.StepsLeft = b - 1
	Fn645(m, x, ae, br, af)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == br {
		C = x
		D = af
		E = ae
		F = 3
		goto b
	}
	goto H
I:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bt = 2
	aD = bt
	aE = bs
	aF = base.B2i32(bs == bt)
	goto J
K:
	if aF != 0 {
		bw = aD
		goto O
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	em = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = em
	aG = bu
	goto L
M:
	m.StepsLeft = b - 1
	d9 = Fn646(m, c)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		C = aG
		D = aE
		E = aF
		F = 4
		goto b
	}
	bv = d9
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 12
	goto Q
S:
	m.G0 = c + 32
	m.StepsLeft = b
	return bx
}
func Fn738(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, V, W, X, Y, Z, p, aa, ab, ac, ad, c, N, q, r, ae int32
	var af, ag, ah, ai, aj, ak, e, al, am, s, an, O, ao, t, ap, P int32
	var Q, C, aq, ar, D, as, at, au, u, v, f, av, aw, R, ax, w int32
	var ay, az, g, E, aA, F, aB, aC, G, aD, d, x, S, H, aE, aF int32
	var y, aG, aH, aI, I, aJ, J, aK, aL, z, K, L, aM, aN, aO, T int32
	var aP, A, aQ, U, h, aR, i, j, k, l, n, aS, aT, aU, aV, aW int32
	var aX, B, aY, aZ, a0 int32
	o = 0
	V = m.G1
	if V == 2 {
		goto d
	}
	c = l0
	N = o
	q = o
	r = o
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	e = o
g:
	al = m.G1
	if al == 0 {
		goto h
	}
	s = N
i:
	an = m.G1
	if an == 0 {
		goto j
	}
	t = s
k:
	ap = m.G1
	P = 0
	if base.B2i32(ap == P)|base.B2i32(e == P) != 0 {
		goto l
	}
	D = q
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	u = t
	v = D
	f = r
o:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto p
	}
	w = v
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	g = u
	E = w
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	G = c
u:
	aD = m.G1
	if aD == 0 {
		goto v
	}
	d = G
	x = g
	S = E
	H = f
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	y = S
y:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	I = x
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	z = I
	K = y
	L = H
C:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
	T = d
E:
	aP = m.G1
	if T|aP == 0 {
		h = z
		goto b
	}
	A = z
c:
	aQ = m.G1
	if aQ != 0 {
		goto F
	}
	U = 1
G:
	h = U
b:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aa
	N = ad
	q = ac
	r = ab
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto g
h:
	am = *(*int32)(unsafe.Add(a, uint32(c)+196))
	s = am
	goto i
j:
	if s != 0 {
		d = c
		x = s
		S = q
		H = r
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ao = base.B2i32(O == 0)
	if O == 0 {
		A = ao
		goto c
	}
	t = 0
	goto k
l:
	Q = 1
	C = 0
	m.StepsLeft = b - 1
	aq = Fn729(m, c, 16943551, Q, C, C)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == Q {
		i = c
		j = t
		k = q
		l = r
		n = C
		goto a
	}
	D = aq
	goto m
n:
	if D == 0 {
		h = t
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+208))
	au = *(*int32)(unsafe.Add(a, uint32(c)+204))
	u = 0
	v = au
	f = at
	goto o
p:
	m.StepsLeft = b - 1
	aw = Fn736(m, c, v, f, 0)
	a = m.M
	b = m.StepsLeft
	R = 1
	ax = m.G1
	if ax == R {
		i = c
		j = u
		k = v
		l = f
		n = R
		goto a
	}
	w = aw
	goto q
r:
	az = base.B2i32(w == 0)
	if w == 0 {
		h = u
		goto b
	}
	g = 0
	E = az
	goto s
t:
	F = 0
	m.StepsLeft = b - 1
	aB = Fn729(m, c, 16942691, F, F, F)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = c
		j = g
		k = E
		l = f
		n = 2
		goto a
	}
	G = aB
	goto u
v:
	if G != 0 {
		A = g
		goto c
	}
	h = g
	goto b
x:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+200))
	y = aF
	goto y
z:
	m.StepsLeft = b - 1
	aH = Fn735(m, d, x, y)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = d
		j = x
		k = y
		l = H
		n = 3
		goto a
	}
	I = aH
	goto A
B:
	if I == 0 {
		goto I
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+204))
	aK = base.B2i32(J == 0)
	if J == 0 {
		A = aK
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+208))
	z = 0
	K = J
	L = aL
	goto C
I:
	m.StepsLeft = b
	return 0
D:
	m.StepsLeft = b - 1
	aN = Fn736(m, d, K, L, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = d
		j = z
		k = K
		l = L
		n = 4
		goto a
	}
	T = aN
	goto E
F:
	U = A
	goto G
H:
	m.StepsLeft = b
	return h
}
func Fn942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, a1, a2, a3, a4, a5, L, a6, a7, a8, an, c, n, a9, ba, bb int32
	var bc, bd, be, bf, u, bg, bh, bi, v, ao, ap, bj, g, o, w, f int32
	var x, bk, aq, y, bl, z, ar, as, A, N, bm, at, h, bn, bo, bp int32
	var bq, br, i, bs, bt, bu, bv, bw, bx, e, au, O, av, P, Q, by int32
	var bz, bA, bB, bC, bD, bE, R, bF, bG, aw, bH, S, p, bI, ax, T int32
	var bJ, ay, bK, bL, j, bM, bN, bO, bP, az, k, U, bQ, aA, bR, B int32
	var V, W, bS, bT, aB, bU, aC, bV, bW, aD, q, aE, bX, aF, X, bY int32
	var bZ, aG, aH, aI, aJ, aK, b0, b1, b2, b3, b4, b5, l, b6, b7, b8 int32
	var aL, b9, d, ca, C, cb, cc, aM, D, cd, ce, E, cf, F, cg, ch int32
	var ci, cj, ck, r, cl, cm, cn, co, cp, Y, Z, s, aN, aO, cq, cr int32
	var cs, ct, cu, cv, cw, aa, cx, cy, ab, aP, cz, ac, aQ, G, cA, cB int32
	var H, cC, aR, aS, cD, cE, ad, cF, cG, cH, cI, ae, cJ, cK, aT, cL int32
	var aU, cM, aV, aW, aX, cN, cO, cP, cQ, cR, cS, t, cT, cU, cV, aY int32
	var aZ, cW, a0, af, cX, I, J, K, cY, cZ, ag, c0, c1, c2, ah, ai int32
	var aj, ak, c3, c4, c5, c6, c7, c8, al, c9, da, db int32
	am = 0
	a1 = m.G1
	if a1 == 2 {
		goto l
	}
	an = l0
	c = l1
	n = am
m:
	a9 = m.G1
	if a9 == 2 {
		goto n
	}
	u = am
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	w = an
	f = c
	x = n
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	A = w
	N = x
s:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(u == at) != 0 {
		goto t
	}
	d = f
u:
	ca = m.G1
	if ca != 0 {
		goto v
	}
	C = base.B2i32(d&-3 == 0)
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	E = A
y:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	a0 = E
A:
	af = a0
B:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	I = af
	J = d
	K = C
b:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	ag = I
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(L)))
	a7 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	an = a6
	c = a8
	n = a7
	goto m
c:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = ak
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	m.StepsLeft = b
	return 0
n:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	u = bf
	goto o
p:
	if c == 0 {
		g = c
		o = n
		goto a
	}
	if c&3 != 0 {
		g = c
		o = n
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh&31 != 12 {
		g = c
		o = n
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	v = bi & -2
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = base.B2i32(v == 17254556)
	if v == 17254556 {
		goto J
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if ap != 0 {
		v = ap
		goto I
	}
	g = c
	o = ao
a:
	w = base.B2i32(g == 0)
	f = g
	x = o
	goto q
J:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = bj
	o = ao
	goto a
r:
	if w != 0 {
		I = w
		J = f
		K = x
		goto b
	}
	aq = f & 3
	if aq != 0 {
		I = aq
		J = f
		K = x
		goto b
	}
	y = 2
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	z = bl & 31
	if uint32(y) <= uint32(z-y) {
		goto K
	}
	as = z
L:
	A = y
	N = as
	goto s
K:
	ar = base.B2i32(z != 28)
	if z != 28 {
		I = y
		J = f
		K = ar
		goto b
	}
	as = ar
	goto L
t:
	h = 0
	bn = m.G1
	if bn == 2 {
		goto M
	}
	e = f
	au = h
	O = h
	av = h
	P = h
	Q = h
N:
	by = m.G1
	if by == 2 {
		goto O
	}
	R = h
P:
	bF = m.G1
	if bF == 0 {
		goto Q
	}
	S = au
	p = av
R:
	bI = m.G1
	if bI == 0 {
		goto S
	}
	T = S
T:
	bJ = m.G1
	ay = 0
	if base.B2i32(bJ == ay)|base.B2i32(R == ay) != 0 {
		goto U
	}
	j = T
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	k = O
	U = P
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	B = j
	V = U
	W = Q
Z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(R == 1) != 0 {
		goto aa
	}
	aC = B
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	aD = k
ad:
	q = aD
d:
	if q != 0 {
		goto ae
	}
	aE = e + 16
af:
	bX = m.G1
	if bX != 0 {
		goto ag
	}
	aF = aE
ah:
	X = aF
f:
	bY = m.G1
	if bY == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b9 = m.G1
	if b9 == 1 {
		ah = A
		ai = f
		aj = N
		ak = 0
		goto c
	}
	d = aL
	goto u
M:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 24
	br = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = bs
	au = bx
	O = bt
	av = bu
	P = bv
	Q = bw
	goto N
h:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aK
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aJ
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 24
	aL = 0
	goto g
O:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	R = bE
	goto P
Q:
	bG = m.G0
	aw = bG - 16
	m.G0 = aw
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	S = base.B2i32(bH&1 == 0)
	p = aw
	goto R
S:
	if S == 0 {
		goto aj
	}
ak:
	X = e + 16
	goto f
al:
	T = ax
	goto T
aj:
	ax = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if ax != 0 {
		goto al
	}
	goto ak
U:
	m.StepsLeft = b - 1
	bK = Fn4224(m)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		aG = T
		aH = O
		aI = P
		aJ = Q
		aK = 0
		goto h
	}
	j = bK
	goto V
W:
	if j == 0 {
		goto i
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(j+72))))
	if bN != 0 {
		goto i
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j+73))))
	if bO == 0 {
		X = e + 16
		goto f
	}
i:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	az = 0
	k = az
	U = base.B2i32(bP&1 == az)
	goto X
Y:
	if U != 0 {
		q = k
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if aA == 0 {
		q = k
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	B = bR
	V = aA
	W = p + 12
	goto Z
aa:
	m.StepsLeft = b - 1
	bT = Fn9298(m, V, B, W)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		aG = B
		aH = k
		aI = V
		aJ = W
		aK = aB
		goto h
	}
	aC = bT
	goto ab
ac:
	if aC == 0 {
		q = k
		goto d
	}
	bW = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aD = bW
	goto ad
ae:
	aE = q
	goto af
ag:
	aF = e
	goto ah
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(X+4)))
	m.G0 = p + 16
	aL = bZ
	goto g
v:
	C = N
	goto w
x:
	if C != 0 {
		af = A
		goto B
	}
	if d&3 == 0 {
		goto am
	}
	switch d - 2 {
	case 0:
		D = 20116348
		goto e
	default:
	case 4:
		goto an
	}
	if d&1 != 0 {
		goto ao
	}
	aM = 20117852
ap:
	D = aM
e:
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	if cd != 0 {
		m.StepsLeft = b
		return d
	}
aq:
	ce = *(*int32)(unsafe.Add(a, _consts[6]))
	E = ce
	goto y
am:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if cc&31 == 28 {
		goto aq
	}
	D = d + 4
	goto e
an:
	D = 20116352
	goto e
ao:
	aM = 20116284
	goto ap
z:
	F = 0
	cg = m.G1
	if cg == 2 {
		goto ar
	}
	Y = E
	Z = d
	s = 17254556
	aN = F
	aO = F
as:
	cq = m.G1
	if cq == 2 {
		goto at
	}
	aa = F
au:
	cx = m.G1
	if cx == 0 {
		goto av
	}
	ac = aN
	aQ = F
	G = aO
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
	H = Y
ay:
	cC = m.G1
	aR = 0
	if base.B2i32(cC == aR)|base.B2i32(aa == aR) != 0 {
		goto az
	}
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	ad = H
aC:
	cF = m.G1
	if cF == 0 {
		goto aD
	}
	ae = G
aE:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(aa == 1) != 0 {
		goto aF
	}
	aU = s
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = 1
	cW = m.G1
	if cW == aZ {
		ah = E
		ai = d
		aj = C
		ak = aZ
		goto c
	}
	a0 = aY
	goto A
ar:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 20
	ck = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	co = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(r)+16))
	Y = cl
	Z = cm
	s = cn
	aN = cp
	aO = co
	goto as
k:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aX
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ac
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 20
	aY = 0
	goto j
at:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aa = cw
	goto au
av:
	cy = m.G0
	ab = cy - 16
	m.G0 = ab
	m.StepsLeft = b - 1
	aP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aP
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(s+60))))
	ac = ab
	aQ = base.B2i32(cz&2 == 0)
	G = aP
	goto aw
ax:
	if aQ != 0 {
		ad = Y
		goto aC
	}
	cB = *(*int32)(unsafe.Add(a, _consts[3]))
	H = cB
	goto ay
az:
	aS = 0
	m.StepsLeft = b - 1
	Fn4959(m, H, 16910768, aS)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aV = H
		aW = G
		aX = aS
		goto k
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	cG = *(*int32)(unsafe.Add(a, uint32(G+28)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG+12)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH+328)))
	ae = cI
	goto aE
aF:
	m.StepsLeft = b - 1
	cK = Fn5530(m, ae, ad, 0, Z, s, 24)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cL = m.G1
	if cL == aT {
		aV = ad
		aW = ae
		aX = aT
		goto k
	}
	aU = cK
	goto aG
aH:
	m.G0 = ac + 16
	aY = aU
	goto j
C:
	m.StepsLeft = b
	return af
D:
	cZ = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = cZ
	goto E
F:
	m.StepsLeft = b - 1
	Fn4959(m, ag, 16898593, 0)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ah = ag
		ai = J
		aj = K
		ak = 2
		goto c
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, y, z, o, A, p, g, B, q, r, s, h, C, i, j, D int32
	var L, N, c, E, O, d, k, F, P, l, t, G, Q, u, H, v int32
	var I, w, R, S, e, T, U, J, V, W, x, X, n, K int32
	var Y int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	if y == z {
		goto c
	}
	o = y
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if g == 0 {
		i = p
		j = g
		goto a
	}
	if p != g {
		i = p
		j = g
		goto a
	}
	B = 1
	q = f + B
	r = A + B
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if h == 0 {
		i = s
		j = h
		goto a
	}
	C = 1
	if s == h {
		q = q + C
		r = r + C
		goto f
	}
	i = s
	j = h
a:
	if j-i != 0 {
		goto g
	}
	if l2 != 0 {
		K = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16866345
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = L
i:
	K = 0
h:
	m.StepsLeft = b
	return K
c:
	if f == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	N = Fn12573(m, f)
	a = m.M
	b = m.StepsLeft
	c = N
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if E == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	O = Fn12573(m, E)
	a = m.M
	b = m.StepsLeft
	d = O
m:
	if c == 0 {
		goto b
	}
	if d == 0 {
		goto b
	}
	k = l0 + 228
	F = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	P = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if F == P {
		goto n
	}
	n = F
o:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 8
	m.StepsLeft = b
	return 1
g:
	D = o + 8
	if z != D {
		o = D
		goto e
	}
	goto c
j:
	c = 0
	goto k
l:
	d = 0
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	if c != 0 {
		goto p
	}
q:
	if d != 0 {
		goto r
	}
s:
	goto i
n:
	l = l0 + 220
	t = l0 + 224
	G = 0
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	H = Q - u
	if 1073741822 < H {
		x = G
		goto d
	}
	v = 1
	I = H << (uint(v) % 32)
	if uint32(I) <= uint32(v) {
		goto t
	}
	w = I
u:
	if u != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	S = Fn12589(m, w)
	a = m.M
	b = m.StepsLeft
	e = S
w:
	if e == 0 {
		x = G
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e + (T - U)
	J = 1
	V = *(*int32)(unsafe.Add(a, uint32(t)))
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(t))) = e + (V-W)<<(uint(J)%32)
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	x = J
d:
	if x == 0 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	n = X
	goto o
t:
	w = v
	goto u
v:
	m.StepsLeft = b - 1
	R = Fn12595(m, u, w)
	a = m.M
	b = m.StepsLeft
	e = R
	goto w
p:
	m.StepsLeft = b - 1
	Fn12592(m, c)
	a = m.M
	b = m.StepsLeft
	goto q
r:
	m.StepsLeft = b - 1
	Fn12592(m, d)
	a = m.M
	b = m.StepsLeft
	goto s
}
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, I, J, K, L, N, d, O, P, Q, R, S, T, U, V, W int32
	var f, h, q, i, g, k, l, n, v, X, Y, Z, aa, ab, ac, ad int32
	var r, ae, af, o, w, ag, x, s, ah, ai, t, aj, ak, p, al, am int32
	var y, an, b, ao, z, ap, aq, j, A, B, C, D, ar, E, F, G int32
	var as, at, au, av, aw, ax, e, ay, az, aA int32
	var H, aB, aC, aD, aE, aF, aG, aH, aI int64
	u = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	f = l0
	h = l1
	q = l2
	i = l3
	g = l4
	k = l5
	l = l6
	n = l7
	v = u
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	r = u
e:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto f
	}
	o = base.B2i32(h == 0)
g:
	if o != 0 {
		goto h
	}
	w = 1
i:
	if w != 0 {
		goto j
	}
	D = i
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 36
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = O
	h = W
	q = P
	i = Q
	g = R
	k = S
	l = T
	n = U
	v = V
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = G
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 36
	m.StepsLeft = c
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto e
f:
	o = v
	goto g
h:
	w = ae
	goto i
j:
	ag = m.G1
	x = 0
	if base.B2i32(ag == x)|base.B2i32(r == x) != 0 {
		goto m
	}
	t = o
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	p = h
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	b = p
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	C = i
t:
	D = C
	goto k
m:
	s = 1
	m.StepsLeft = c - 1
	ah = Fn1071(m, f, h, s, g, s)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == s {
		E = h
		F = o
		G = 0
		goto a
	}
	t = ah
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+204))
	p = ak
	goto p
q:
	m.StepsLeft = c - 1
	am = Fn7281(m, p, 2, 84, 4)
	a = m.M
	c = m.StepsLeft
	y = 1
	an = m.G1
	if an == y {
		E = p
		F = t
		G = y
		goto a
	}
	b = am
	goto r
s:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = H
	*(*int64)(unsafe.Add(a, uint32(b+12))) = H
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 512
	aB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	z = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = z + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap&32767 | aq<<15
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aI
	j = b
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A&32512 != 4608 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if B != 0 {
		j = B
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = A | 128
	C = j
	goto t
l:
	m.StepsLeft = c
	return D
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, I, J, K, L, N, d, O, P, Q, R, S, T, U, V, W int32
	var f, h, q, i, g, k, l, n, v, X, Y, Z, aa, ab, ac, ad int32
	var r, ae, af, o, w, ag, x, s, ah, ai, t, aj, ak, p, al, am int32
	var y, an, b, ao, z, ap, aq, j, A, B, C, D, ar, E, F, G int32
	var as, at, au, av, aw, ax, e, ay, az, aA int32
	var H, aB, aC, aD, aE, aF, aG, aH, aI int64
	u = 0
	I = m.G1
	if I == 2 {
		goto b
	}
	f = l0
	h = l1
	q = l2
	i = l3
	g = l4
	k = l5
	l = l6
	n = l7
	v = u
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	r = u
e:
	ae = m.G1
	af = m.G1
	if af != 0 {
		goto f
	}
	o = base.B2i32(h == 0)
g:
	if o != 0 {
		goto h
	}
	w = 1
i:
	if w != 0 {
		goto j
	}
	D = i
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 36
	N = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	U = *(*int32)(unsafe.Add(a, uint32(d)+28))
	V = *(*int32)(unsafe.Add(a, uint32(d)+32))
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = O
	h = W
	q = P
	i = Q
	g = R
	k = S
	l = T
	n = U
	v = V
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = G
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = F
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 36
	m.StepsLeft = c
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	r = ad
	goto e
f:
	o = v
	goto g
h:
	w = ae
	goto i
j:
	ag = m.G1
	x = 0
	if base.B2i32(ag == x)|base.B2i32(r == x) != 0 {
		goto m
	}
	t = o
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	p = h
p:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	b = p
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	C = i
t:
	D = C
	goto k
m:
	s = 1
	m.StepsLeft = c - 1
	ah = Fn1071(m, f, h, s, g, s)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == s {
		E = h
		F = o
		G = 0
		goto a
	}
	t = ah
	goto n
o:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+204))
	p = ak
	goto p
q:
	m.StepsLeft = c - 1
	am = Fn7281(m, p, 3, 84, 4)
	a = m.M
	c = m.StepsLeft
	y = 1
	an = m.G1
	if an == y {
		E = p
		F = t
		G = y
		goto a
	}
	b = am
	goto r
s:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = H
	*(*int64)(unsafe.Add(a, uint32(b+12))) = H
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 768
	aB = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	z = *(*int32)(unsafe.Add(a, uint32(f)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = z + 1
	ap = *(*int32)(unsafe.Add(a, uint32(b)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap&32767 | aq<<15
	aD = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = aI
	j = b
u:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A&32512 != 4608 {
		goto v
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if B != 0 {
		j = B
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, uint32(j))) = A | 128
	C = j
	goto t
l:
	m.StepsLeft = c
	return D
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, H, I, J, K, L, h, N, O, P, Q, R, g, j, d, k int32
	var p, S, T, U, V, W, X, Y, q, Z, aa, l, ab, s, ac, ad int32
	var b, ae, t, u, af, ag, f, v, ah, w, ai, x, aj, ak, n, r int32
	var al, am, y, an, c, ao, z, A, ap, aq, ar, B, C, D, E, as int32
	var at, au, av, aw, ax, i, ay, az, aA int32
	var F, aB, aC, G, aD, aE, aF int64
	o = 0
	H = m.G1
	if H == 2 {
		goto b
	}
	g = l0
	j = l1
	d = l2
	k = o
	p = o
c:
	S = m.G1
	if S == 2 {
		goto d
	}
	q = o
e:
	Z = m.G1
	if Z == 0 {
		goto f
	}
	l = j
g:
	ab = m.G1
	s = 0
	if base.B2i32(ab == s)|base.B2i32(q == s) != 0 {
		goto h
	}
	b = k
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	f = l
	v = b
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	n = v
	r = p
m:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(q == 1) != 0 {
		goto n
	}
	c = n
o:
	ao = m.G1
	if ao == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	P = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+16))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = N
	j = R
	d = O
	k = P
	p = Q
	goto c
a:
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(at))) = E
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 4
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 20
	m.StepsLeft = e
	return 0
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	q = Y
	goto e
f:
	if j != 0 {
		f = j
		v = k
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+204))
	l = aa
	goto g
h:
	m.StepsLeft = e - 1
	ac = Fn7281(m, l, 43, 36, 4)
	a = m.M
	e = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		B = l
		C = k
		D = p
		E = 0
		goto a
	}
	b = ac
	goto i
j:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = F
	*(*int64)(unsafe.Add(a, uint32(b+12))) = F
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	aB = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aC
	t = *(*int32)(unsafe.Add(a, uint32(g)+208))
	u = 1
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = t + u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(b))) = af&32767 | ag<<15
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u
	m.StepsLeft = e
	return b
l:
	w = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if w != 0 {
		goto q
	}
	x = f
r:
	aj = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(g)+204))
	n = ak
	r = x
	goto m
q:
	ai = *(*int32)(unsafe.Add(a, uint32(w)+28))
	x = ai
	goto r
n:
	m.StepsLeft = e - 1
	am = Fn7281(m, n, 43, 36, 4)
	a = m.M
	e = m.StepsLeft
	y = 1
	an = m.G1
	if an == y {
		B = f
		C = n
		D = r
		E = y
		goto a
	}
	c = am
	goto o
p:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = G
	*(*int64)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	aD = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = aE
	z = *(*int32)(unsafe.Add(a, uint32(g)+208))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(g)+208)) = z + A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq&32767 | ap<<15
	ar = *(*int32)(unsafe.Add(a, uint32(f)+32))
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = c
	aF = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = aF
	m.StepsLeft = e
	return f
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var q, K, L, N, O, P, h, Q, R, S, T, U, f, g, e, j int32
	var t, V, W, X, Y, Z, aa, ab, r, ac, u, v, ad, w, x, y int32
	var c, ae, k, af, z, s, ag, ah, ai, A, aj, ak, l, n, al, B int32
	var am, an, b, ao, C, D, ap, aq, ar, o, p, as, at, E, au, F int32
	var av, G, H, I, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	var J, aF, aG, aH int64
	q = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	f = l0
	g = l1
	e = l2
	j = l3
	t = q
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	r = q
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	y = q
	c = t
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	l = g
	n = j
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(r == B) != 0 {
		goto l
	}
	b = l
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	o = b
	p = n
a:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(r == 1) != 0 {
		goto o
	}
	F = f
p:
	av = m.G1
	if av == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	U = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f = Q
	g = R
	e = S
	j = T
	t = U
	goto e
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = I
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = d
	return 0
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	r = ab
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u&32512 == 19968 {
		goto r
	}
	w = g
	x = u
s:
	y = base.B2i32(x&32512 != 11008)
	c = w
	goto i
r:
	v = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	w = v
	x = ad
	goto s
j:
	if y != 0 {
		o = g
		p = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if k != 0 {
		goto t
	}
	z = c
u:
	s = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if s == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if ag&32512 != 11520 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)+28))
	if ah == 0 {
		o = g
		p = j
		goto a
	}
c:
	if k != 0 {
		goto v
	}
	A = c
w:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aj + 1
	ak = *(*int32)(unsafe.Add(a, uint32(f)+204))
	l = ak
	n = A
	goto k
t:
	af = *(*int32)(unsafe.Add(a, uint32(k)+28))
	z = af
	goto u
v:
	ai = *(*int32)(unsafe.Add(a, uint32(k)+28))
	A = ai
	goto w
l:
	m.StepsLeft = d - 1
	am = Fn7281(m, l, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	an = m.G1
	if an == 1 {
		G = l
		H = n
		I = 0
		goto b
	}
	b = am
	goto m
n:
	J = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = J
	*(*int64)(unsafe.Add(a, uint32(b+12))) = J
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	aF = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aG
	C = *(*int32)(unsafe.Add(a, uint32(f)+208))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(f)+208)) = C + D
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aq&32767 | ap<<15
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ar)+28)) = b
	aH = *(*int64)(unsafe.Add(a, uint32(e)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aH
	m.StepsLeft = d
	return c
o:
	m.StepsLeft = d - 1
	at = Fn1130(m, f, o, e, p)
	a = m.M
	d = m.StepsLeft
	E = 1
	au = m.G1
	if au == E {
		G = o
		H = p
		I = E
		goto b
	}
	F = at
	goto p
q:
	m.StepsLeft = d
	return F
}
func Fn1429(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aN, aO, aP, aQ, aR, f, aS, aT, aU, aV, aW, aX, aY, y, z int32
	var A, V, B, C, D, aZ, a0, a1, a2, a3, a4, a5, k, a6, an, ao int32
	var a7, a8, a9, ba, bb, ap, bc, bd, c, aq, be, bf, bg, bh, bi, bj int32
	var bk, i, bl, l, bm, W, n, bn, ar, X, bo, as, bp, bq, br, at int32
	var bs, g, bt, bu, bv, au, bw, o, bx, by, bz, Y, bA, bB, E, bC int32
	var bD, bE, Z, aa, bF, bG, ab, bH, bI, bJ, p, q, r, bK, bL, bM int32
	var bN, bO, bP, av, bQ, bR, bS, aw, bT, d, bU, bV, s, bW, F, ac int32
	var bX, ad, G, ae, bY, ax, bZ, b0, b1, b2, b3, ay, b4, b5, H, az int32
	var b6, af, b7, b8, b9, ca, cb, cc, cd, ce, aA, cf, cg, ag, ch, aB int32
	var ci, cj, ah, ck, cl, cm, cn, co, cp, aC, cq, cr, cs, aD, aE, ct int32
	var aF, aG, aH, t, aI, cu, ai, u, aj, aJ, ak, cv, cw, al, I, j int32
	var v, J, w, cx, cy, cz, x, cA, cB, cC, aK, cD, aL, am, cE, K int32
	var cF, cG, cH, aM, L, cI, N, O, P, Q, R, S, T, U, cJ, cK int32
	var cL, cM, cN, cO, h, cP, cQ, cR int32
	e = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	y = l0
	z = e
	A = e
	V = e
	B = e
	C = e
	D = e
j:
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	k = e
l:
	a6 = m.G1
	an = 0
	if base.B2i32(a6 == an)|base.B2i32(k == an) != 0 {
		goto m
	}
	d = y
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	s = V
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	ad = z
	G = A
	ae = B
r:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
	aF = s
t:
	aG = ad
	aH = G
	t = aF
	aI = ae
u:
	cu = m.G1
	if cu == 0 {
		goto v
	}
	I = aG
	j = aH
	v = aI
	J = C
	w = D
w:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	x = I
y:
	cA = m.G1
	if cA == 0 {
		goto z
	}
	K = x
A:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 3) != 0 {
		goto B
	}
	aM = K
C:
	L = aM
c:
	cI = m.G1
	if cI == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = aS
	z = aY
	A = aT
	V = aU
	B = aV
	C = aW
	D = aX
	goto j
b:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = U
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = T
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto l
m:
	ao = 0
	a7 = m.G1
	if a7 == 2 {
		goto E
	}
	c = y
	aq = ao
F:
	be = m.G1
	if be == 2 {
		goto G
	}
	i = ao
H:
	bl = m.G1
	if bl != 0 {
		goto I
	}
	l = base.B2i32(c == 0)
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	n = l
L:
	bn = m.G1
	if n != 0 {
		goto M
	}
	ar = 1
N:
	X = 0
	bo = m.G1
	if base.B2i32(bo == X)|base.B2i32(i == X) != 0 {
		goto O
	}
	as = X
P:
	if as != 0 {
		goto Q
	}
R:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	g = n
T:
	bt = m.G1
	if bt == 0 {
		goto U
	}
	o = g
d:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	Y = o
Y:
	bA = m.G1
	if bA == 0 {
		goto Z
	}
	E = c
aa:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 3) != 0 {
		goto ab
	}
ac:
	bE = m.G1
	if bE == 0 {
		goto ad
	}
	Z = E
	aa = Y
e:
	bF = m.G1
	if bF == 0 {
		goto ae
	}
	ab = Z
af:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 4) != 0 {
		goto ag
	}
ah:
	bJ = m.G1
	if bJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		N = y
		O = z
		P = A
		Q = V
		R = B
		S = C
		T = D
		U = 0
		goto b
	}
	d = aw
	goto n
E:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 8
	bb = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c = bc
	aq = bd
	goto F
a:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = r
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(av))) = p
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = q
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	aw = 0
	goto f
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	i = bk
	goto H
I:
	l = aq
	goto J
K:
	if l != 0 {
		o = l
		goto d
	}
	if c&3 != 0 {
		o = l
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&2048 != 0 {
		o = W
		goto d
	}
	n = base.B2i32(W&16415 != 16389)
	goto L
M:
	ar = bn
	goto N
O:
	as = ar
	goto P
Q:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		p = c
		q = n
		r = 0
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	br = Fn5004(m, c, 17353756)
	a = m.M
	b = m.StepsLeft
	at = 1
	bs = m.G1
	if bs == at {
		p = c
		q = n
		r = at
		goto a
	}
	g = br
	goto T
U:
	if g == 0 {
		Y = g
		goto Y
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if bu&1 == 0 {
		Z = c
		aa = g
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+16)))
	bw = base.B2i32(au&1 == 0)
	if au&1 == 0 {
		Z = bw
		aa = g
		goto e
	}
	aw = g
	goto f
V:
	m.StepsLeft = b - 1
	Fn5100(m, c)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = c
		q = o
		r = 2
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	E = bB
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4959(m, E, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		p = E
		q = Y
		r = 3
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bG = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = bG
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, ab, 16862960, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		p = ab
		q = aa
		r = 4
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = bV
	goto p
q:
	if s != 0 {
		aG = z
		aH = A
		t = s
		aI = B
		goto u
	}
	F = 2
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	bX = base.B2i32(ac == F)
	if ac == F {
		L = F
		goto c
	}
	ad = F
	G = ac
	ae = bX
	goto r
s:
	ax = 0
	bZ = m.G1
	if bZ == 2 {
		goto aj
	}
	H = G
	az = ax
ak:
	b6 = m.G1
	if b6 != 0 {
		goto al
	}
	af = 0
am:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto an
	}
	aA = ax
ao:
	if base.B2i32(b7 == 0)|base.B2i32(aA == 0) != 0 {
		goto ap
	}
	ag = H
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aE = 1
	ct = m.G1
	if ct == aE {
		N = d
		O = ad
		P = G
		Q = s
		R = ae
		S = C
		T = D
		U = aE
		goto b
	}
	aF = aD
	goto t
as:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = H
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = af
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	aD = 0
	goto g
aj:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	H = b4
	az = b5
	goto ak
al:
	af = az
	goto am
an:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aA = ce
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn4484(m, H)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto as
	}
	ag = cf
	goto aq
ar:
	if ag < 0 {
		ah = af
		goto h
	}
	aB = ag & 16777215
	ci = *(*int32)(unsafe.Add(a, _consts[8]))
	if ci <= aB {
		ah = 0
		goto h
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[9])))
	ah = cj
h:
	aD = ah
	goto g
v:
	ai = 2
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == ai {
		L = ai
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aJ <= aj {
		L = ai
		goto c
	}
	ak = u + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if cv&32 != 0 {
		goto at
	}
	al = ak
au:
	I = aJ + al
	j = u
	v = ak
	J = aj
	w = al + aj
	goto w
at:
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = cw
	goto au
x:
	m.StepsLeft = b - 1
	cy = Fn4528(m, w, I, t)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		N = d
		O = I
		P = j
		Q = t
		R = v
		S = J
		T = w
		U = 2
		goto b
	}
	x = cy
	goto y
z:
	if x <= -2 {
		goto av
	}
	if x == -1 {
		goto aw
	}
	aL = x
ax:
	am = aL
ay:
	cE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am + cE
	K = am
	goto A
av:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if cB&32 != 0 {
		goto az
	}
	aK = v
aA:
	cD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = aK + cD - w
	goto ay
az:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	aK = cC
	goto aA
aw:
	aL = 1
	goto ax
B:
	m.StepsLeft = b - 1
	cG = Fn1459(m, j, J, K, t)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		N = d
		O = K
		P = j
		Q = t
		R = v
		S = J
		T = w
		U = 3
		goto b
	}
	aM = cG
	goto C
D:
	m.StepsLeft = b
	return L
}
func Fn1451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, a4, a5, a6, a7, a8, g, a9, ba, bb, bc, bd, be, c, e, R int32
	var an, S, T, bf, bg, bh, bi, bj, bk, bl, h, bm, U, bn, ao, bo int32
	var bp, ap, V, aq, bq, br, ar, o, f, B, bs, bt, as, W, bu, bv int32
	var bw, bx, by, at, bz, bA, i, au, bB, bC, bD, bE, bF, bG, bH, X int32
	var bI, av, C, aw, bJ, D, bK, ax, bL, bM, Y, bN, p, ay, bO, bP int32
	var Z, bQ, bR, az, bS, aA, bT, aB, aC, aD, bU, bV, bW, bX, bY, bZ int32
	var aE, b0, b1, b2, aa, b3, E, b4, aF, j, d, b5, aG, aH, aI, F int32
	var q, b6, b7, aJ, b8, k, b9, r, ca, cb, G, cc, ab, cd, ce, cf int32
	var cg, ch, s, ci, cj, ck, cl, cm, ac, H, ad, aK, aL, cn, co, cp int32
	var cq, cr, cs, ct, aM, cu, cv, ae, af, I, cw, aN, cx, cy, aO, cz int32
	var cA, aP, cB, cC, cD, cE, cF, cG, t, cH, cI, cJ, aQ, cK, J, cL int32
	var aR, aS, cM, K, cN, aT, cO, cP, cQ, cR, cS, cT, cU, aU, cV, cW int32
	var cX, cY, cZ, c0, c1, aV, c2, c3, ag, c4, aW, aX, c5, c6, c7, c8 int32
	var c9, da, db, aY, dc, dd, de, df, dg, dh, di, L, N, u, O, P int32
	var dj, aZ, dk, dl, dm, dn, do, ah, dp, dq, dr, Q, ai, aj, ds, dt int32
	var du, dv, dw, dx, dy, ak, dz, a0, dA, dB, al, dC, a1, dD, dE, a2 int32
	var a3, dF, dG, dH, dI, dJ, dK, am, dL, dM, dN, dO, dP, v, w, x int32
	var y, z, A, dQ, dR, dS, dT, dU, dV, l, dW, dX, dY int32
	n = 0
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	c = l0
	e = l1
	R = l2
	an = n
	S = n
	T = n
j:
	bf = m.G1
	if bf == 2 {
		goto k
	}
	h = n
l:
	bm = m.G1
	if bm != 0 {
		goto m
	}
	U = base.B2i32(0 < c)
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	ar = n
	o = U
	f = S
	B = T
p:
	bs = m.G1
	if ar&base.B2i32(bs == 0) != 0 {
		j = o
		d = B
		goto d
	}
	bt = m.G1
	as = 0
	if base.B2i32(bt == as)|base.B2i32(h == as) != 0 {
		goto q
	}
	E = B
r:
	b4 = m.G1
	if b4 == 0 {
		goto s
	}
	j = o
	d = E
d:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	F = c
	q = j
u:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	k = F
w:
	b9 = m.G1
	if b9 != 0 {
		goto x
	}
	r = base.B2i32(k != 2)
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	G = r
A:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	J = G
C:
	cL = m.G1
	if J != 0 {
		goto D
	}
	aR = 1
E:
	if aR == 0 {
		K = J
		goto e
	}
	aS = J
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	K = aS
e:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	di = m.G1
	if di == 0 {
		goto J
	}
	L = k
	N = K
	u = q
	O = f
	P = d
b:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	dP = m.G1
	if dP == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = a9
	e = ba
	R = bb
	an = bc
	S = be
	T = bd
	goto j
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = A
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	m.StepsLeft = b
	return 0
k:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = bl
	goto l
m:
	U = an
	goto n
o:
	if U != 0 {
		ao = 2
		bo = *(*int32)(unsafe.Add(a, uint32(c<<(uint(ao)%32)+e-4)))
		bp = m.G0
		ap = 16
		V = bp - ap
		m.G0 = V
		m.StepsLeft = b - 1
		aq = Fn10996(m)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(V)+12)) = aq
		bq = *(*int32)(unsafe.Add(a, uint32(aq+8)))
		m.StepsLeft = b - 1
		br = Fn10683(m, bq)
		a = m.M
		b = m.StepsLeft
		m.G0 = V + ap
		ar = base.B2i32(br == 0)
		o = c
		f = bo
		B = ao
		goto p
	}
	L = c
	N = e
	u = c
	O = S
	P = T
	goto b
q:
	W = 0
	bu = m.G1
	if bu == 2 {
		goto N
	}
	i = f
	au = W
O:
	bB = m.G1
	if bB == 2 {
		goto P
	}
	X = W
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	C = au
	aw = W
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	D = C
U:
	bK = m.G1
	ax = 0
	if base.B2i32(bK == ax)|base.B2i32(X == ax) != 0 {
		goto V
	}
	Y = i
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
	p = Y
	ay = D
Y:
	bO = m.G1
	if bO == 0 {
		goto Z
	}
	Z = ay
aa:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(X == 1) != 0 {
		goto ab
	}
	aA = p
ac:
	bT = m.G1
	if bT == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		v = c
		w = e
		x = o
		y = f
		z = B
		A = 0
		goto a
	}
	E = aa
	goto r
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(at)))
	bA = *(*int32)(unsafe.Add(a, uint32(at)+4))
	i = bz
	au = bA
	goto O
f:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aD
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	aa = 0
	goto c
P:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	X = bH
	goto Q
R:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	C = av
	aw = av & 32768
	goto S
T:
	if aw != 0 {
		p = i
		ay = C
		goto Y
	}
	D = int32(uint32(C)>>16) & 15
	goto U
V:
	m.StepsLeft = b - 1
	bL = Fn5876(m, i, D)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aB = i
		aC = D
		aD = 0
		goto f
	}
	Y = bL
	goto W
X:
	aa = Y
	goto c
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(p+28)))
	Z = bP
	goto aa
ab:
	m.StepsLeft = b - 1
	bR = Fn5876(m, p, Z)
	a = m.M
	b = m.StepsLeft
	az = 1
	bS = m.G1
	if bS == az {
		aB = p
		aC = Z
		aD = az
		goto f
	}
	aA = bR
	goto ac
ad:
	aa = aA
	goto c
s:
	aF = o - 1
	if aF != 0 {
		j = aF
		d = E
		goto d
	}
	L = c
	N = e
	u = 0
	O = f
	P = E
	goto b
t:
	aG = 1
	if uint32(aG) < uint32(j) {
		goto ae
	}
	aH = aG
af:
	if aH != j {
		L = c
		N = e
		u = j
		O = f
		P = d
		goto b
	}
	aI = base.B2i32(d != 2)
	F = c - aI
	q = aI
	goto u
ae:
	aH = 2
	goto af
v:
	m.StepsLeft = b - 1
	b7 = Fn1435(m, F, e, R)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	b8 = m.G1
	if b8 == aJ {
		v = F
		w = e
		x = q
		y = f
		z = d
		A = aJ
		goto a
	}
	k = b7
	goto w
x:
	r = e
	goto y
z:
	if r != 0 {
		aS = r
		goto F
	}
	if d == 2 {
		K = r
		goto e
	}
	cb = *(*int32)(unsafe.Add(a, _consts[10]))
	G = cb
	goto A
B:
	ab = 0
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	ac = d
	H = G
	ad = 10
	aK = ab
	aL = ab
ah:
	cn = m.G1
	if cn == 2 {
		goto ai
	}
	aM = ab
aj:
	cu = m.G1
	if cu == 0 {
		goto ak
	}
	af = aK
	I = aL
al:
	cw = m.G1
	aN = 0
	if base.B2i32(cw == aN)|base.B2i32(aM == aN) != 0 {
		goto am
	}
	aO = H
an:
	cz = m.G1
	if cz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cK = m.G1
	if cK == 1 {
		v = k
		w = G
		x = q
		y = f
		z = d
		A = 2
		goto a
	}
	J = aQ
	goto C
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 20
	ch = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(s)))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ac = ci
	H = cj
	ad = ck
	aK = cm
	aL = cl
	goto ah
ap:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ac
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = af
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	aQ = 0
	goto g
ai:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aM = ct
	goto aj
ak:
	cv = m.G0
	ae = cv - 16
	m.G0 = ae
	af = ae + 12
	I = ae
	goto al
am:
	m.StepsLeft = b - 1
	cx = Fn5893(m, ac, H, af)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ap
	}
	aO = cx
	goto an
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(I)+12))
	m.G0 = I + 16
	if aO != 0 {
		goto aq
	}
	aP = ad
ar:
	aQ = aP
	goto g
aq:
	aP = cA
	goto ar
D:
	aR = cL
	goto E
G:
	m.StepsLeft = b
	return k
H:
	aT = 0
	cO = m.G1
	if cO == 2 {
		goto as
	}
	aU = aT
at:
	cV = m.G1
	if cV == 2 {
		goto au
	}
	aV = aT
av:
	c2 = m.G1
	if c2 == 0 {
		goto aw
	}
	ag = aU
ax:
	c4 = m.G1
	aW = 0
	if base.B2i32(c4 == aW)|base.B2i32(aV == aW) != 0 {
		goto ay
	}
az:
	c6 = m.G1
	if c6 == 0 {
		goto aA
	}
aB:
	dh = m.G1
	if dh == 1 {
		v = k
		w = K
		x = q
		y = f
		z = d
		A = 3
		goto a
	}
	goto I
as:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aU = cU
	goto at
aC:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aX
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + aY
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = ag
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aY
	goto aB
au:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aV = c1
	goto av
aw:
	c3 = *(*int32)(unsafe.Add(a, _consts[11]))
	ag = c3
	goto ax
ay:
	aX = 0
	m.StepsLeft = b - 1
	Fn4959(m, ag, 16903252, aX)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aC
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aZ = 2
	dk = m.G1
	if dk == aZ {
		goto aD
	}
	Q = u
	ai = 1
	aj = aZ
aE:
	ds = m.G1
	if ds == 2 {
		goto aF
	}
	ak = 0
aG:
	dz = m.G1
	a0 = 0
	if base.B2i32(dz == a0)|base.B2i32(ak == a0) != 0 {
		goto aH
	}
	al = Q
aI:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(ak == 1) != 0 {
		goto aJ
	}
aK:
	dE = m.G1
	if dE == 0 {
		goto aL
	}
aM:
	dO = m.G1
	if dO == 1 {
		v = L
		w = N
		x = u
		y = O
		z = P
		A = 4
		goto a
	}
	goto L
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 12
	do = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ah)))
	dq = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	Q = dp
	ai = dq
	aj = dr
	goto aE
h:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = a3
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 12
	goto aM
aF:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ak = dy
	goto aG
aH:
	m.StepsLeft = b - 1
	dA = Fn10703(m, Q, ai, aj)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		a2 = Q
		a3 = 0
		goto h
	}
	al = dA
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5130(m, al)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dD = m.G1
	if dD == a1 {
		a2 = al
		a3 = a1
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bp, bq, br, bs, bt, i, bu, bv, bw, bx, by, bz, c, L, d int32
	var am, an, ao, bA, bB, bC, bD, bE, bF, bG, N, bH, bI, O, ap, u int32
	var aq, o, p, bJ, ar, v, bK, as, j, bL, bM, bN, bO, bP, f, bQ int32
	var bR, bS, bT, bU, bV, bW, P, q, Q, at, au, w, x, bX, bY, bZ int32
	var b0, b1, b2, b3, y, b4, b5, av, z, A, b6, b7, B, b8, aw, ax int32
	var b9, ca, r, cb, ay, C, cc, az, cd, aA, ce, g, cf, aB, cg, aC int32
	var R, S, ch, ci, cj, T, ck, U, V, W, X, Y, cl, cm, cn, co int32
	var cp, cq, h, cr, cs, ct, aD, cu, aE, k, cv, aF, aG, cw, cx, Z int32
	var cy, cz, aH, cA, aa, cB, cC, cD, cE, cF, D, cG, cH, cI, cJ, E int32
	var s, aI, aJ, cK, cL, cM, cN, cO, cP, cQ, ab, cR, cS, ac, aK, F int32
	var ad, cT, aL, aM, cU, cV, t, cW, cX, aN, cY, cZ, c0, aO, aP, aQ int32
	var c1, c2, c3, c4, c5, c6, G, c7, c8, c9, aR, aS, da, aT, db, ae int32
	var dc, af, aU, dd, aV, de, df, dg, ag, ah, H, aW, aX, aY, I, aZ int32
	var J, e, K, ai, a0, a1, aj, a2, a3, ak, al, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, bd, dh, be, bf, bg, di, bh, bi, dj, dk, bj, dl int32
	var dm, dn, do, dp, dq, dr, bk, ds, bl, bm, bn, dt, du, dv, dw, dx int32
	var dy, l, dz, dA, dB int32
	var bo int64
	n = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	c = l0
	L = l1
	d = l2
	am = n
	an = n
	ao = n
l:
	bA = m.G1
	if bA == 2 {
		goto m
	}
	N = n
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	u = am
	aq = n
	o = an
	p = ao
p:
	bJ = m.G1
	if bJ == 0 {
		goto q
	}
	v = u
r:
	bK = m.G1
	as = 0
	if base.B2i32(bK == as)|base.B2i32(N == as) != 0 {
		goto s
	}
	aE = v
t:
	k = aE
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	aH = p
w:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(N == 1) != 0 {
		goto x
	}
	aT = k
y:
	db = m.G1
	if db == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = bu
	L = bv
	d = bw
	am = bx
	an = bz
	ao = by
	goto l
c:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bn
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bm
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = o
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 24
	m.StepsLeft = b
	return 0
m:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	N = bG
	goto n
o:
	bI = m.G0
	O = bI - 16
	m.G0 = O
	ap = d + 1
	u = O
	aq = base.B2i32(1023 < uint32(ap))
	o = O
	p = ap
	goto p
q:
	if aq != 0 {
		v = o + 12
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	ar = u - (p+15)&-16
	m.G0 = ar
	k = ar
	goto u
s:
	j = 0
	bL = m.G1
	if bL == 2 {
		goto A
	}
	P = v
	q = p
	Q = j
	at = j
	au = j
	w = j
	x = j
B:
	bX = m.G1
	if bX == 2 {
		goto C
	}
	y = j
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	z = at
	A = au
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	B = P
H:
	b8 = m.G1
	aw = 0
	if base.B2i32(b8 == aw)|base.B2i32(y == aw) != 0 {
		goto I
	}
J:
	ca = m.G1
	if ca == 0 {
		goto K
	}
	r = B
L:
	cb = m.G1
	if cb == 0 {
		goto M
	}
	C = z
N:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(y == 1) != 0 {
		goto O
	}
	g = C
P:
	cf = m.G1
	if cf == 0 {
		goto Q
	}
	R = w
	S = x
R:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(y == 2) != 0 {
		goto S
	}
	T = r
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		bl = v
		bm = p
		bn = 0
		goto c
	}
	aE = aD
	goto t
A:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	P = bQ
	q = bW
	Q = bR
	at = bS
	au = bT
	w = bU
	x = bV
	goto B
b:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 28
	aD = 0
	goto d
C:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	y = b3
	goto D
E:
	b5 = m.G0
	av = b5 - 16
	m.G0 = av
	z = base.B2i32(0 <= q)
	A = av
	goto F
G:
	if z != 0 {
		r = P
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[5]))
	B = b7
	goto H
I:
	ax = 0
	m.StepsLeft = b - 1
	Fn4959(m, B, 16967202, ax)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		U = B
		V = z
		W = w
		X = x
		Y = ax
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	ay = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	C = ay
	goto N
O:
	az = 0
	m.StepsLeft = b - 1
	cd = Fn5518(m, C, az, 32794, 1610612736, az, 16)
	a = m.M
	b = m.StepsLeft
	aA = 1
	ce = m.G1
	if ce == aA {
		U = r
		V = C
		W = w
		X = x
		Y = aA
		goto b
	}
	g = cd
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5528(m, g)
	a = m.M
	b = m.StepsLeft
	aB = g + 12
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(cg)
	aC = g + 4
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	R = aB
	S = aC
	goto R
S:
	m.StepsLeft = b - 1
	ci = Fn5695(m, q)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		U = r
		V = g
		W = R
		X = S
		Y = 2
		goto b
	}
	T = ci
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = q
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(Q)
	m.G0 = A + 16
	aD = T
	goto d
v:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = aF + 16
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if cw&32 != 0 {
		goto V
	}
	Z = aG
W:
	if d == 0 {
		goto e
	}
	if d == 0 {
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, k, Z+cy, d)
e:
	cz = 0
	*(*uint8)(unsafe.Add(a, uint32(d+k))) = uint8(cz)
	aH = Z
	goto w
V:
	cx = *(*int32)(unsafe.Add(a, uint32(aG)))
	Z = cx
	goto W
x:
	aa = 0
	cB = m.G1
	if cB == 2 {
		goto X
	}
	E = k
	s = L
	aI = aa
	aJ = aa
Y:
	cK = m.G1
	if cK == 2 {
		goto Z
	}
	ab = aa
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	F = aI
	ad = aJ
ac:
	cT = m.G1
	aL = 0
	if base.B2i32(cT == aL)|base.B2i32(ab == aL) != 0 {
		goto ad
	}
	t = F
ae:
	cW = m.G1
	if cW == 0 {
		goto af
	}
ag:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ab == 1) != 0 {
		goto ah
	}
ai:
	cZ = m.G1
	if cZ == 0 {
		goto aj
	}
f:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = 1
	da = m.G1
	if da == aS {
		bl = k
		bm = aH
		bn = aS
		goto c
	}
	aT = aR
	goto y
X:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(D)))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = cG
	s = cJ
	aI = cH
	aJ = cI
	goto Y
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aQ
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	aR = 0
	goto g
Z:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ab = cQ
	goto aa
ab:
	cS = m.G0
	ac = cS - 16
	m.G0 = ac
	if s != 0 {
		goto al
	}
	aK = 0
am:
	F = aK
	ad = ac
	goto ac
al:
	aK = ac + 12
	goto am
ad:
	aM = 0
	m.StepsLeft = b - 1
	cU = Fn4131(m, E, -1, F, aM, s, 7)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		aP = F
		aQ = aM
		goto h
	}
	t = cU
	goto ae
af:
	if s != 0 {
		goto f
	}
	if t != 2 {
		goto f
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5026(m, E, 16975118)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cY = m.G1
	if cY == aN {
		aP = t
		aQ = aN
		goto h
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.G0 = ad + 16
	if t == 2 {
		goto an
	}
	aO = t
ao:
	aR = aO
	goto g
an:
	aO = 1
	goto ao
z:
	ae = o + 12
	dc = *(*int32)(unsafe.Add(a, uint32(ae)))
	if dc == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU
	if af == aU {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af+8)))
	aV = af + 4
	de = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, de, dd)
	a = m.M
	b = m.StepsLeft
i:
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + df
	dg = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dg | 1
	ag = c + 16
	ah = 0
	H = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if H <= ah {
		goto j
	}
	aW = H & 3
	aX = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if 4 <= uint32(H) {
		goto ap
	}
	a2 = ah
aq:
	a3 = a2 << 2
	ak = aY + a3
	al = a3 + aX
	a4 = aW
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	*(*int32)(unsafe.Add(a, uint32(al))) = a5
	a6 = 4
	a7 = a4 - 1
	if a7 != 0 {
		ak = ak + a6
		al = al + a6
		a4 = a7
		goto ar
	}
j:
	a8 = 4
	a9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a9 == 0 {
		goto as
	}
	if a8 <= a9 {
		goto at
	}
	bd = c + 24
	dh = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = 16
	m.StepsLeft = b - 1
	bf = Fn12595(m, dh, be)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf
	bg = c + 28
	di = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = b - 1
	bh = Fn12595(m, di, be)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
au:
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
at:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 1
	bj = 0
av:
	if bj == 0 {
		goto aw
	}
ax:
	m.G0 = o + 16
	m.StepsLeft = b
	return aT
ap:
	I = 0
	aZ = ah
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = I + aY
	e = -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e
	K = I + aX
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(J+ai))) = e
	*(*int32)(unsafe.Add(a, uint32(K+ai))) = e
	a0 = 8
	*(*int32)(unsafe.Add(a, uint32(J+a0))) = e
	*(*int32)(unsafe.Add(a, uint32(K+a0))) = e
	a1 = 12
	*(*int32)(unsafe.Add(a, uint32(J+a1))) = e
	*(*int32)(unsafe.Add(a, uint32(K+a1))) = e
	aj = aZ + ai
	if H&2147483644 != aj {
		I = I + 16
		aZ = aj
		goto ay
	}
	if aW == 0 {
		goto j
	}
	a2 = aj
	goto aq
a:
	bi = c + 24
	dj = *(*int32)(unsafe.Add(a, uint32(bi)))
	m.StepsLeft = b - 1
	Fn12592(m, dj)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(c+28)))
	m.StepsLeft = b - 1
	Fn12592(m, dk)
	a = m.M
	b = m.StepsLeft
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(bi))) = bo
	*(*int64)(unsafe.Add(a, uint32(ag))) = bo
	bj = -5
	goto av
as:
	ba = 16
	m.StepsLeft = b - 1
	bb = Fn12589(m, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bb
	m.StepsLeft = b - 1
	bc = Fn12589(m, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+28))) = bc
	if bb == 0 {
		goto a
	}
	if bc != 0 {
		goto au
	}
	goto a
aw:
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if dl == 1 {
		goto az
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(dp))) = 0
	dq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = dq - dr
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ds))) = bk
	goto ax
az:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = do
	goto aA
}
func Fn1521(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, v, ag, ah, ai int32
	var N, aW, aX, aY, aZ, a0, a1, a2, c, a3, aj, ak, al, w, p, x int32
	var y, a4, am, a5, an, O, a6, a7, a8, a9, ba, P, bb, bc, bd, z int32
	var Q, ao, be, bf, bg, bh, bi, bj, bk, ap, bl, bm, R, bn, aq, ar int32
	var bo, bp, as, bq, br, bs, bt, bu, bv, bw, S, bx, by, bz, at, bA int32
	var T, bB, q, bC, au, bD, A, r, d, e, bE, av, aw, bF, U, B int32
	var C, s, bG, V, bH, bI, bJ, bK, bL, D, bM, bN, bO, bP, E, W int32
	var ax, ay, bQ, bR, bS, bT, bU, bV, bW, az, bX, bY, bZ, X, Y, b0 int32
	var aA, b1, b2, aB, b3, b4, b5, b6, b7, b8, b9, F, ca, cb, cc, aC int32
	var aD, cd, f, ce, cf, cg, Z, ch, ci, cj, aa, ck, ab, G, t, cl int32
	var cm, aE, H, cn, ac, co, cp, cq, cr, cs, I, ct, cu, cv, cw, J int32
	var ad, aF, aG, cx, cy, cz, cA, cB, cC, cD, aH, cE, cF, cG, ae, af int32
	var cH, aI, cI, cJ, aJ, cK, cL, cM, cN, cO, cP, cQ, K, cR, cS, cT int32
	var aK, cU, L, cV, cW, cX, aL, cY, g, h, i, j, k, l, cZ, c0 int32
	var c1, c2, c3, c4, u, c5, c6, c7 int32
	n = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	v = l0
	ag = n
	ah = n
	ai = n
	N = n
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	c = n
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	w = v
	p = ag
	x = ah
	y = ai
j:
	a4 = m.G1
	if x != 0 {
		goto k
	}
	am = 1
l:
	if am != 0 {
		goto m
	}
	q = w
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	A = p
	r = x
	d = y
	e = N
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	B = q
	C = A
	s = r
r:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(c == 1) != 0 {
		goto s
	}
	f = B
t:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(c == 2) != 0 {
		goto u
	}
	Z = C
v:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(c == 3) != 0 {
		goto w
	}
	aa = f
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	ab = aa
	G = Z
	t = s
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	H = ab
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(c == 4) != 0 {
		goto C
	}
	L = H
D:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(c == 5) != 0 {
		goto E
	}
	aL = L
F:
	cY = m.G1
	if cY == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	v = aR
	ag = aU
	ah = aV
	ai = aS
	N = aT
	goto f
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = l
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	m.StepsLeft = b
	return 0
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c = a2
	goto h
i:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	al = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = al
	p = aj
	x = base.B2i32(al < ak)
	y = ak
	goto j
k:
	am = a4
	goto l
m:
	a5 = m.G1
	an = 0
	if base.B2i32(a5 == an)|base.B2i32(c == an) != 0 {
		goto H
	}
	T = w
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	q = T
	goto n
H:
	O = 0
	a6 = m.G1
	if a6 == 2 {
		goto K
	}
	z = 17014558
	Q = O
	ao = O
L:
	be = m.G1
	if be == 2 {
		goto M
	}
	ap = O
N:
	bl = m.G1
	if bl == 0 {
		goto O
	}
	R = ao
P:
	bn = m.G1
	aq = 0
	if base.B2i32(bn == aq)|base.B2i32(ap == aq) != 0 {
		goto Q
	}
	as = z
R:
	bq = m.G1
	if bq == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bA = m.G1
	if bA == 1 {
		g = w
		h = p
		i = x
		j = y
		k = N
		l = 0
		goto a
	}
	T = at
	goto I
K:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 12
	ba = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(P)))
	bc = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(P)+8))
	z = bb
	Q = bc
	ao = bd
	goto L
T:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ar
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(S))) = z
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 12
	at = 0
	goto b
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ap = bk
	goto N
O:
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	R = bm
	goto P
Q:
	ar = 0
	m.StepsLeft = b - 1
	bo = Fn9419(m, R, z, Q, ar)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto T
	}
	as = bo
	goto R
S:
	at = as
	goto b
J:
	m.StepsLeft = b
	return T
o:
	au = y - q
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	A = bD & 8192
	r = p + 16
	d = au
	e = base.B2i32(au < 6)
	goto p
q:
	if e != 0 {
		ab = q
		G = A
		t = r
		goto z
	}
	av = 0
	aw = base.B2i32(A == av)
	if aw == av {
		goto U
	}
	U = r
V:
	B = q + U
	C = aw
	s = U
	goto r
U:
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	U = bF
	goto V
s:
	V = 0
	bH = m.G1
	if bH == 2 {
		goto W
	}
	E = B
	W = 5
	ax = V
	ay = V
X:
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	az = V
Z:
	bX = m.G1
	if bX == 0 {
		goto aa
	}
	X = ax
	Y = ay
ab:
	b0 = m.G1
	aA = 0
	if base.B2i32(b0 == aA)|base.B2i32(az == aA) != 0 {
		goto ac
	}
	aB = E
ad:
	b3 = m.G1
	if b3 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aD = 1
	cd = m.G1
	if cd == aD {
		g = B
		h = C
		i = s
		j = d
		k = e
		l = aD
		goto a
	}
	f = aC
	goto t
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	bN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bM
	W = bN
	ax = bP
	ay = bO
	goto X
af:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	aC = 0
	goto c
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	az = bW
	goto Z
aa:
	bY = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bZ = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	X = bY
	Y = bZ
	goto ab
ac:
	m.StepsLeft = b - 1
	b1 = Fn9388(m, X, E, W, Y)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto af
	}
	aB = b1
	goto ad
ae:
	aC = aB
	goto c
u:
	m.StepsLeft = b - 1
	cf = Fn9433(m, f, 16958420, 3)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		g = f
		h = C
		i = s
		j = d
		k = e
		l = 2
		goto a
	}
	Z = cf
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn9556(m, f)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = f
		h = Z
		i = s
		j = d
		k = e
		l = 3
		goto a
	}
	aa = ci
	goto x
y:
	m.StepsLeft = b
	return aa
A:
	if G != 0 {
		goto ag
	}
	aE = t
ah:
	H = aE + ab
	goto B
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	aE = cm
	goto ah
C:
	ac = 0
	co = m.G1
	if co == 2 {
		goto ai
	}
	J = H
	ad = d
	aF = ac
	aG = ac
aj:
	cx = m.G1
	if cx == 2 {
		goto ak
	}
	aH = ac
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
	ae = aF
	af = aG
an:
	cH = m.G1
	aI = 0
	if base.B2i32(cH == aI)|base.B2i32(aH == aI) != 0 {
		goto ao
	}
	aJ = J
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cU = m.G1
	if cU == 1 {
		g = H
		h = G
		i = t
		j = d
		k = e
		l = 4
		goto a
	}
	L = aK
	goto D
ai:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(I)))
	cu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = ct
	ad = cu
	aF = cw
	aG = cv
	goto aj
ar:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ae
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	aK = 0
	goto d
ak:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aH = cD
	goto al
am:
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cG = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	ae = cF
	af = cG
	goto an
ao:
	m.StepsLeft = b - 1
	cI = Fn9388(m, ae, J, ad, af)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ar
	}
	aJ = cI
	goto ap
aq:
	aK = aJ
	goto d
E:
	m.StepsLeft = b - 1
	cW = Fn9556(m, L)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = L
		h = G
		i = t
		j = d
		k = e
		l = 5
		goto a
	}
	aL = cW
	goto F
G:
	m.StepsLeft = b
	return aL
}
func Fn1688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var v, t, aa, w, u, ab, x, y, z, p, A, B, c, C, ac, ad int32
	var ae, af, q, d, D, i, j, r, E, ag, ah, ai, aj, ak, al, n int32
	var e, F, G, am, f, an, H, I, ao, ap, J, K, aq, ar, L, N int32
	var as, at, O, P, au, av, Q, R, aw, ax, S, T, ay, az, U, V int32
	var aA, aB, g, W, o, aC, aD, h, k, l, X, Y, s, Z int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if uint32(t) < uint32(aa) {
		goto d
	}
	w = int32(uint32(v) >> 2)
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	x = u - ab + 262
	if uint32(x) <= uint32(u) {
		goto f
	}
	y = 0
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(z) < uint32(p) {
		goto h
	}
	A = p
i:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = B + u
	C = t + c
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(C-1))))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	q = l1
	d = t
	D = w
	i = ac
	j = ad
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + B
	E = r + d
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ag != i {
		h = d
		k = i
		l = j
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(E-1))))
	if ah != j {
		h = d
		k = i
		l = j
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ai != aj {
		h = d
		k = i
		l = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ak != al {
		h = d
		k = i
		l = j
		goto b
	}
	n = 0
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = c + n
	F = 3
	G = e + F
	am = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	f = n + r
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f+F))))
	if am != an {
		g = G
		goto a
	}
	H = 4
	I = e + H
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(f+H))))
	if ao != ap {
		g = I
		goto a
	}
	J = 5
	K = e + J
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	if aq != ar {
		g = K
		goto a
	}
	L = 6
	N = e + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(f+L))))
	if as != at {
		g = N
		goto a
	}
	O = 7
	P = e + O
	au = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(f+O))))
	if au != av {
		g = P
		goto a
	}
	Q = 8
	R = e + Q
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(f+Q))))
	if aw != ax {
		g = R
		goto a
	}
	S = 9
	T = e + S
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f+S))))
	if ay != az {
		g = T
		goto a
	}
	U = n + 8
	V = 10
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+V))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(f+V))))
	if aA == aB {
		goto l
	}
m:
	g = U + c + 2
a:
	W = g - (c + 258)
	o = W + 258
	if o <= d {
		h = d
		k = i
		l = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = q
	if A <= o {
		goto n
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(o+c))))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(W+c+257))))
	h = o
	k = aC
	l = aD
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(af+q&ae<<1))))
	if uint32(X) <= uint32(y) {
		s = h
		goto c
	}
	Y = D - 1
	if Y != 0 {
		q = X
		d = h
		D = Y
		i = k
		j = l
		goto j
	}
	s = h
c:
	if uint32(s) < uint32(p) {
		goto o
	}
	Z = p
p:
	m.StepsLeft = b
	return Z
d:
	w = v
	goto e
f:
	y = x
	goto g
h:
	A = z
	goto i
l:
	if uint32(n+2) < 250 {
		n = U
		goto k
	}
	goto m
n:
	s = o
	goto c
o:
	Z = s
	goto p
}
func Fn1734(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, as, at, au, av, aw, z, ax, ay, az, aA, c, T, j, k, aB int32
	var aC, aD, aE, aF, aG, aH, e, aI, f, aJ, aK, U, V, l, H, d int32
	var aL, A, I, J, aM, W, aN, aO, K, aP, X, aQ, n, aR, Y, o int32
	var p, B, aS, Z, aT, C, aU, aV, aW, aX, aY, L, aZ, a0, a1, D int32
	var N, aa, a2, a3, a4, a5, a6, a7, a8, ab, a9, ba, O, bb, ac, ad int32
	var bc, bd, ae, be, bf, bg, bh, bi, bj, bk, P, bl, bm, bn, af, ag int32
	var bo, Q, bp, E, bq, br, F, bs, ah, bt, bu, bv, bw, bx, ai, by int32
	var bz, g, h, bA, bB, bC, bD, bE, bF, bG, aj, bH, ak, bI, bJ, al int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, am, bS, bT, bU, bV, an, R, bW int32
	var i, q, r, s, bX, bY, bZ, ao, ap, aq, ar, b0, b1, S, b2, b3 int32
	var b4, t, u, v, w, x, b5, b6, b7, b8, b9, ca, G, cb, cc, cd int32
	y = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	c = l0
	T = y
	j = y
	k = y
g:
	aB = m.G1
	if aB == 2 {
		goto h
	}
	e = y
i:
	aI = m.G1
	if aI != 0 {
		goto j
	}
	f = base.B2i32(c == 0)
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	l = f
	H = j
	d = k
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	J = H
o:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(e == W) != 0 {
		goto p
	}
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	K = J
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	o = c
	p = l
	B = K
u:
	aS = m.G1
	if p != 0 {
		goto v
	}
	Z = 1
w:
	if Z != 0 {
		goto x
	}
	E = B
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	F = p
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
C:
	an = F
	R = E
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	i = o
	q = an
	r = R
	s = d
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	ao = i
	ap = q
	aq = r
	ar = s
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	S = ao
K:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	b4 = m.G1
	if b4 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(z)))
	ay = *(*int32)(unsafe.Add(a, uint32(z)+12))
	az = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = ax
	T = aA
	j = az
	k = ay
	goto g
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = x
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(G))) = t
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = w
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	m.StepsLeft = b
	return 0
h:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	e = aH
	goto i
j:
	f = T
	goto k
l:
	if f != 0 {
		i = c
		q = f
		r = j
		s = k
		goto c
	}
	if c&3 != 0 {
		i = c
		q = f
		r = j
		s = k
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		i = c
		q = f
		r = j
		s = k
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+16))
	V = U & -2
	l = V
	H = V
	d = U
	goto m
n:
	A = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 19315800 {
		K = A
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if I != 0 {
		A = I
		goto O
	}
	J = I
	goto o
p:
	m.StepsLeft = b - 1
	Fn4999(m, l, 19315800)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		t = c
		u = l
		v = J
		w = d
		x = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	X = c + 20
	if d&1 == 0 {
		goto P
	}
	n = X
Q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aR&64 != 0 {
		ao = n
		ap = l
		aq = K
		ar = d
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = n
	p = base.B2i32(Y != 2)
	B = Y
	goto u
P:
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	n = aQ
	goto Q
v:
	Z = aS
	goto w
x:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 1) != 0 {
		goto R
	}
	Q = B
S:
	bp = m.G1
	if bp == 0 {
		an = p
		R = Q
		goto D
	}
	E = Q
	goto y
R:
	C = 0
	aU = m.G1
	if aU == 2 {
		goto T
	}
	D = C
	N = C
	aa = C
U:
	a2 = m.G1
	if a2 == 2 {
		goto V
	}
	ab = C
W:
	a9 = m.G1
	if a9 == 0 {
		goto X
	}
	O = aa
Y:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(ab == ac) != 0 {
		goto Z
	}
	ae = D
aa:
	be = m.G1
	if be == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bo = m.G1
	if bo == ag {
		t = o
		u = p
		v = B
		w = d
		x = ag
		goto a
	}
	Q = af
	goto S
T:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	D = aZ
	N = a0
	aa = a1
	goto U
ac:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ad
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	af = 0
	goto d
V:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = a8
	goto W
X:
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	O = ba
	goto Y
Z:
	ad = 0
	m.StepsLeft = b - 1
	bc = Fn9419(m, O, D, N, ad)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto ac
	}
	ae = bc
	goto aa
ab:
	af = ae
	goto d
z:
	br = *(*int32)(unsafe.Add(a, _consts[2]))
	F = br
	goto A
B:
	ah = 0
	bt = m.G1
	if bt == 2 {
		goto ad
	}
	g = E
	h = F
ae:
	bA = m.G1
	if bA == 2 {
		goto af
	}
	aj = ah
ag:
	bH = m.G1
	if bH != 0 {
		goto ah
	}
	ak = base.B2i32(g == 0)
ai:
	bI = m.G1
	if bI == 0 {
		goto aj
	}
ak:
	bJ = m.G1
	al = 0
	if base.B2i32(bJ == al)|base.B2i32(aj == al) != 0 {
		goto al
	}
b:
	bL = m.G1
	if bL == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bV = m.G1
	if bV == 1 {
		t = o
		u = F
		v = E
		w = d
		x = 2
		goto a
	}
	goto C
ad:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	g = by
	h = bz
	goto ae
am:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(am))) = g
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = h
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto e
af:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aj = bG
	goto ag
ah:
	ak = ah
	goto ai
aj:
	if ak != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	if h == 0 {
		goto b
	}
	if h&3 != 0 {
		goto b
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5526(m, g, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto am
	}
	goto b
E:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2
	m.StepsLeft = b
	return R
F:
	m.StepsLeft = b - 1
	Fn5000(m, i, 16849033)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		t = i
		u = q
		v = r
		w = s
		x = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	b1 = *(*int32)(unsafe.Add(a, _consts[12]))
	S = b1
	goto K
L:
	m.StepsLeft = b - 1
	Fn4959(m, S, 16802718, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		t = S
		u = ap
		v = aq
		w = ar
		x = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1745(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, ay, az, aA, aB, aC, y, aD, aE, aF, V, z, i, aG, aH, aI int32
	var aJ, aK, aL, aM, f, aN, aO, p, b, q, aP, W, A, aQ, aR, aS int32
	var aT, aU, X, aV, aW, r, Y, aX, aY, aZ, a0, a1, a2, a3, Z, a4 int32
	var aa, e, ab, a5, a6, a7, ac, a8, a9, B, ba, ad, bb, bc, bd, be int32
	var bf, bg, bh, ae, bi, bj, bk, af, bl, C, bm, bn, D, bo, bp, bq int32
	var br, bs, ag, bt, bu, ah, E, bv, bw, bx, by, bz, bA, bB, ai, bC int32
	var bD, F, bE, aj, bF, bG, s, bH, ak, bI, bJ, G, H, bK, bL, bM int32
	var bN, bO, bP, al, bQ, bR, bS, am, an, bT, I, bU, t, bV, bW, bX int32
	var j, bY, u, bZ, b0, v, b1, b2, b3, d, b4, b5, b6, ao, w, J int32
	var b7, K, b8, b9, ca, cb, cc, g, cd, ce, cf, cg, ch, ci, L, N int32
	var O, x, ap, aq, cj, ck, cl, cm, cn, co, cp, ar, cq, cr, P, as int32
	var Q, R, cs, at, ct, cu, au, cv, cw, cx, cy, cz, cA, cB, h, cC int32
	var cD, cE, av, cF, aw, cG, k, l, n, o, cH, cI, cJ, cK, cL, cM int32
	var S, cN, cO, cP int32
	var ax, T int64
	U = 0
	ay = m.G1
	if ay == 2 {
		goto f
	}
	V = l0
	z = l1
	i = U
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	f = U
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	b = V
	q = z
k:
	aP = m.G1
	W = 0
	if base.B2i32(aP == W)|base.B2i32(f == W) != 0 {
		goto l
	}
	C = q
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
o:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
	I = C
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	t = I
s:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto t
	}
	j = t
u:
	bY = m.G1
	if bY != 0 {
		goto v
	}
	u = base.B2i32(j == 0)
w:
	bZ = m.G1
	if bZ == 0 {
		goto x
	}
	v = b
y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(f == 3) != 0 {
		goto z
	}
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	d = v
C:
	b4 = m.G1
	if b4 == 0 {
		goto D
	}
	w = j
	J = u
E:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	aw = w
G:
	cG = m.G1
	if cG == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = aD
	z = aF
	i = aE
	goto g
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = o
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = n
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	m.StepsLeft = c
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	f = aM
	goto i
j:
	aO = m.G0
	p = aO - 96
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+92)) = z
	b = p
	q = p + 92
	goto k
l:
	A = 0
	aQ = m.G1
	if aQ == 2 {
		goto I
	}
	r = q
	Y = A
J:
	aX = m.G1
	if aX == 2 {
		goto K
	}
	Z = A
L:
	a4 = m.G1
	if a4 == 0 {
		goto M
	}
	e = Y
	ab = A
N:
	a5 = m.G1
	if a5 == 0 {
		goto O
	}
P:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(Z == ac) != 0 {
		goto Q
	}
	B = e
R:
	ba = m.G1
	if ba == 0 {
		goto S
	}
T:
	ad = B
U:
	bb = m.G1
	if bb == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		k = b
		l = q
		n = i
		o = 0
		goto a
	}
	C = af
	goto m
I:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	aW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	r = aV
	Y = aW
	goto J
W:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = e
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	af = 0
	goto b
K:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Z = a3
	goto L
M:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	e = aa
	ab = base.B2i32(aa == 0)
	goto N
O:
	if ab != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a6&31 == 5 {
		ad = e
		goto U
	}
c:
	goto P
Q:
	m.StepsLeft = c - 1
	a8 = Fn7537(m, e, 5, 16861417, 3377)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto W
	}
	B = a8
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = B
	goto T
V:
	af = ad
	goto b
n:
	ax = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = ax
	goto o
p:
	D = 0
	bo = m.G1
	if bo == 2 {
		goto X
	}
	ah = D
	E = D
Y:
	bv = m.G1
	if bv == 2 {
		goto Z
	}
	ai = D
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	F = ah
ac:
	bE = m.G1
	aj = 0
	if base.B2i32(bE == aj)|base.B2i32(ai == aj) != 0 {
		goto ad
	}
	s = E
ae:
	bH = m.G1
	if bH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = 1
	bT = m.G1
	if bT == an {
		k = b
		l = C
		n = i
		o = an
		goto a
	}
	I = am
	goto q
X:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bt
	E = bu
	goto Y
ag:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(al))) = F
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = E
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 8
	am = 0
	goto d
Z:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ai = bB
	goto aa
ab:
	bD = *(*int32)(unsafe.Add(a, _consts[13]))
	F = bD
	goto ac
ad:
	m.StepsLeft = c - 1
	bF = Fn5532(m, F, 24, 19475808)
	a = m.M
	c = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto ag
	}
	s = bF
	goto ae
af:
	ak = s + 20
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if bI&1 == 0 {
		goto ah
	}
	G = ak
ai:
	H = G + 16
	*(*int32)(unsafe.Add(a, uint32(G+20))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = H
	am = s
	goto d
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = bJ
	goto ai
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1125
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 1126
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 19315876
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	t = b + 32
	goto s
t:
	m.StepsLeft = c - 1
	bW = Fn1694(m, t, 16950614, 56)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		k = b
		l = t
		n = i
		o = 2
		goto a
	}
	j = bW
	goto u
v:
	u = i
	goto w
x:
	if u != 0 {
		d = b
		goto C
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = b0
	goto y
z:
	m.StepsLeft = c - 1
	Fn1806(m, j, v)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		k = v
		l = j
		n = u
		o = 3
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b6 | 1
	ao = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ao
	w = d + 4
	J = ao
	goto E
F:
	K = 0
	b8 = m.G1
	if b8 == 2 {
		goto aj
	}
	L = 1130
	N = w
	O = 1128
	x = J
	ap = K
	aq = K
ak:
	cj = m.G1
	if cj == 2 {
		goto al
	}
	ar = K
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	Q = ap
	R = aq
ao:
	cs = m.G1
	at = 0
	if base.B2i32(cs == at)|base.B2i32(ar == at) != 0 {
		goto ap
	}
	au = x
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		k = d
		l = w
		n = J
		o = 4
		goto a
	}
	aw = av
	goto G
aj:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+20))
	L = cd
	N = ce
	O = cf
	x = cg
	ap = ci
	aq = ch
	goto ak
as:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 24
	av = 0
	goto e
al:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ar = cp
	goto am
an:
	cr = m.G0
	P = cr - 16
	m.G0 = P
	m.StepsLeft = c - 1
	as = Fn10996(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = as
	Q = as
	R = P
	goto ao
ap:
	m.StepsLeft = c - 1
	ct = Fn5173(m, Q, L, N, O, x)
	a = m.M
	c = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto as
	}
	au = ct
	goto aq
ar:
	m.G0 = R + 16
	av = au
	goto e
H:
	m.G0 = d + 96
	m.StepsLeft = c
	return aw
}
func Fn1749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, X, Y, Z, aa, ab, g, ac, ad, ae, af, ag, ah, d, e, c int32
	var o, I, p, ai, aj, ak, al, am, an, ao, q, ap, aq, J, D, f int32
	var ar, as, K, L, N, h, i, at, E, O, au, P, av, aw, ax, Q int32
	var ay, j, az, aA, v, w, F, aB, aC, R, aD, G, aE, r, s, k int32
	var t, u, aF, aG, aH, S, T, U, V, W, aI, aJ, H, aK, aL, aM int32
	var x, y, z, A, B, C, aN, aO, aP, aQ, aR, aS, l, aT, aU, aV int32
	n = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	d = l0
	e = l1
	c = l2
	o = n
	I = n
	p = n
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	q = n
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	D = n
	f = I
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	N = D
	h = o
	i = p
j:
	at = m.G1
	if at == 0 {
		goto k
	}
l:
	au = m.G1
	P = 0
	if base.B2i32(au == P)|base.B2i32(q == P) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	v = d
	w = e
	F = c
r:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
	G = F
t:
	aE = m.G1
	if aE == 0 {
		goto u
	}
	r = v
	s = w
	k = G
	t = h
	u = i
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	S = r
	T = s
	U = k
	V = t
	W = u
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	H = S
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(q == 3) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(g)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = ac
	e = ad
	c = ae
	o = ah
	I = af
	p = ag
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = C
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 24
	m.StepsLeft = b
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	q = ao
	goto f
g:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	D = base.B2i32(c == 0)
	f = J
	goto h
i:
	if D != 0 {
		r = d
		s = e
		k = c
		t = o
		u = p
		goto b
	}
	if c&3 != 0 {
		r = d
		s = e
		k = c
		t = o
		u = p
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		r = d
		s = e
		k = c
		t = o
		u = p
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = K & -2
	N = L
	h = L
	i = K
	goto j
k:
	E = N
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 19315800 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if O != 0 {
		E = O
		goto E
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4999(m, h, 19315800)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		x = d
		y = e
		z = c
		A = h
		B = i
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = c + 20
	if i&1 == 0 {
		goto F
	}
	j = Q
G:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if az&1 == 0 {
		S = d
		T = e
		U = j
		V = h
		W = i
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = aA
	w = f + 4
	F = j
	goto r
F:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = ay
	goto G
s:
	m.StepsLeft = b - 1
	aC = Fn9993(m, v, 1131, w)
	a = m.M
	b = m.StepsLeft
	R = 1
	aD = m.G1
	if aD == R {
		x = v
		y = w
		z = F
		A = h
		B = i
		C = R
		goto a
	}
	G = aC
	goto t
u:
	m.G0 = f + 16
	m.StepsLeft = b
	return G
v:
	m.StepsLeft = b - 1
	Fn5000(m, k, 16849033)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		x = r
		y = s
		z = k
		A = t
		B = u
		C = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = *(*int32)(unsafe.Add(a, _consts[14]))
	H = aJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn4959(m, H, 16780922, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		x = H
		y = T
		z = U
		A = V
		B = W
		C = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aG, bV, bW, bX, bY, bZ, N, b0, b1, b2, b3, B, O, h, af, b4 int32
	var b5, b6, b7, b8, b9, ca, x, cb, aH, cc, cd, n, ce, P, cf, Q int32
	var cg, ag, ah, ch, ci, aI, cj, aJ, ck, ai, R, cl, C, cm, aK, cn int32
	var S, co, cp, cq, cr, cs, aj, ct, cu, cv, T, ak, aL, cw, cx, cy int32
	var cz, cA, cB, cC, aM, cD, cE, al, cF, aN, aO, cG, cH, aP, cI, cJ int32
	var cK, cL, cM, cN, cO, am, cP, cQ, cR, aQ, cS, an, cT, ao, cU, cV int32
	var cW, aR, cX, s, cY, U, cZ, c0, c1, y, c2, V, ap, aS, c3, c4 int32
	var c5, aT, g, t, k, W, c6, c7, aq, aU, aV, aW, c8, ar, c9, as int32
	var aX, aY, da, db, at, aZ, a0, a1, dc, dd, a2, z, u, A, au, a3 int32
	var a4, v, a5, a6, a7, a8, a9, de, X, D, f, df, E, dg, F, dh int32
	var G, H, di, ba, dj, Y, dk, dl, dm, dn, bb, do, Z, dp, dq, dr int32
	var ds, bc, dt, aa, du, dv, dw, dx, bd, dy, ab, dz, dA, dB, dC, be int32
	var bf, bg, bh, w, bi, bj, bk, bl, dD, dE, dF, dG, dH, bm, c, d int32
	var e, dI, bn, dJ, bo, dK, bp, dL, bq, dM, br, dN, bs, dO, bt, dP int32
	var bu, dQ, bv, dR, bw, dS, bx, dT, by, dU, bz, dV, bA, dW, bB, dX int32
	var bC, dY, bD, dZ, bE, d0, bF, d1, av, aw, ac, ax, i, bG, d2, o int32
	var l, d3, j, bH, d4, d5, bI, d6, d7, bJ, d8, d9, bK, ea, eb, bL int32
	var ec, ed, bM, ee, ef, bN, bO, eg, eh, bP, bQ, ay, ad, p, q, ei int32
	var ej, az, ek, bR, el, aA, em, en, aB, eo, ep, aC, eq, er, aD, es int32
	var et, aE, eu, ev, r, bS, bT, bU, aF, ew, I, J, K, L, ex, ey int32
	var ez, eA, eB, eC, ae, eD, eE, eF int32
	aG = 0
	bV = m.G1
	if bV == 2 {
		goto i
	}
	B = l0
	O = l1
	h = l2
	af = aG
j:
	b4 = m.G1
	if b4 == 2 {
		goto k
	}
	x = aG
l:
	cb = m.G1
	aH = 0
	if base.B2i32(cb == aH)|base.B2i32(x == aH) != 0 {
		goto m
	}
	n = O
n:
	ce = m.G1
	if ce != 0 {
		goto o
	}
	P = base.B2i32(0 <= n)
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	ag = B
	ah = P
r:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(x == 1) != 0 {
		goto s
	}
	aJ = ag
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	ai = aJ
	R = ah
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	C = ai
x:
	cm = m.G1
	if C != 0 {
		goto y
	}
	aK = 1
z:
	if aK != 0 {
		goto A
	}
	ao = C
B:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(x == 3) != 0 {
		goto C
	}
	aR = ao
D:
	cX = m.G1
	if cX == 0 {
		goto E
	}
	s = aR
F:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	U = 2
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(x == 4) != 0 {
		goto I
	}
	y = h
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bU = U
L:
	aF = bU
d:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 16
	bZ = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(N)))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	B = b0
	O = b3
	h = b1
	af = b2
	goto j
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = L
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = I
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = K
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 16
	m.StepsLeft = b
	return 0
k:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	x = ca
	goto l
m:
	m.StepsLeft = b - 1
	cc = Fn1866(m, B, O, h)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		I = B
		J = O
		K = af
		L = 0
		goto b
	}
	n = cc
	goto n
o:
	P = af
	goto p
q:
	if P != 0 {
		ai = B
		R = P
		goto v
	}
	Q = 2
	cg = base.B2i32(h == Q)
	if h == Q {
		aF = Q
		goto d
	}
	ag = cg
	ah = Q
	goto r
s:
	m.StepsLeft = b - 1
	ci = Fn9391(m, h, 0)
	a = m.M
	b = m.StepsLeft
	aI = 1
	cj = m.G1
	if cj == aI {
		I = ag
		J = n
		K = ah
		L = aI
		goto b
	}
	aJ = ci
	goto t
u:
	m.StepsLeft = b
	return 2
w:
	if n != 0 {
		s = ai
		goto F
	}
	C = base.B2i32(h != 2)
	goto x
y:
	aK = cm
	goto z
A:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(x == 2) != 0 {
		goto N
	}
	an = C
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	ao = an
	goto B
N:
	S = 0
	co = m.G1
	if co == 2 {
		goto Q
	}
	T = S
	ak = S
	aL = S
R:
	cw = m.G1
	if cw == 2 {
		goto S
	}
	aM = S
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	al = aL
V:
	cF = m.G1
	aN = 0
	if base.B2i32(cF == aN)|base.B2i32(aM == aN) != 0 {
		goto W
	}
	aP = T
X:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		I = C
		J = n
		K = R
		L = 2
		goto b
	}
	an = aQ
	goto O
Q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 12
	cs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	cu = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	T = ct
	ak = cu
	aL = cv
	goto R
Z:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aO
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = T
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	aQ = 0
	goto e
S:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aM = cC
	goto T
U:
	cE = *(*int32)(unsafe.Add(a, _consts[2]))
	al = cE
	goto V
W:
	aO = 0
	m.StepsLeft = b - 1
	cG = Fn9419(m, al, T, ak, aO)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto Z
	}
	aP = cG
	goto X
Y:
	aQ = aP
	goto e
P:
	m.StepsLeft = b
	return an
C:
	m.StepsLeft = b - 1
	cV = Fn9391(m, h, 0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		I = ao
		J = n
		K = R
		L = 3
		goto b
	}
	aR = cV
	goto D
E:
	m.StepsLeft = b
	return h
G:
	U = R
	goto H
I:
	m.StepsLeft = b - 1
	c0 = Fn1836(m, s, n, h)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		I = s
		J = n
		K = U
		L = 4
		goto b
	}
	y = c0
	goto J
K:
	if y == 2 {
		aF = U
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)+124))
	ap = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if ap <= V {
		goto aa
	}
	aS = y + 16
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+112))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if c4&32 != 0 {
		goto ab
	}
	aT = aS
ac:
	g = aT + V
	t = ap - V
	k = 0
	if g == k {
		goto ad
	}
	W = c3 ^ -1
	if 23 <= uint32(t) {
		goto ae
	}
	av = W
	aw = g
	ac = t
af:
	if 8 <= uint32(ac) {
		goto ag
	}
	ad = av
	p = aw
	q = ac
ah:
	if q == 0 {
		r = ad
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ej = *(*int32)(unsafe.Add(a, uint32((ei^ad)&255<<2)+uint32(_consts[15])))
	az = ej ^ int32(uint32(ad)>>8)
	if q == 1 {
		r = az
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	bR = 2
	el = *(*int32)(unsafe.Add(a, uint32((ek^az)&255<<(uint(bR)%32))+uint32(_consts[15])))
	aA = el ^ int32(uint32(az)>>8)
	if q == bR {
		r = aA
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	en = *(*int32)(unsafe.Add(a, uint32((em^aA)&255<<2)+uint32(_consts[15])))
	aB = en ^ int32(uint32(aA)>>8)
	if q == 3 {
		r = aB
		goto a
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	ep = *(*int32)(unsafe.Add(a, uint32((eo^aB)&255<<2)+uint32(_consts[15])))
	aC = ep ^ int32(uint32(aB)>>8)
	if q == 4 {
		r = aC
		goto a
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	er = *(*int32)(unsafe.Add(a, uint32((eq^aC)&255<<2)+uint32(_consts[15])))
	aD = er ^ int32(uint32(aC)>>8)
	if q == 5 {
		r = aD
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(p)+5)))
	et = *(*int32)(unsafe.Add(a, uint32((es^aD)&255<<2)+uint32(_consts[15])))
	aE = et ^ int32(uint32(aD)>>8)
	if q == 6 {
		r = aE
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(p)+6)))
	ev = *(*int32)(unsafe.Add(a, uint32((eu^aE)&255<<2)+uint32(_consts[15])))
	r = ev ^ int32(uint32(aE)>>8)
a:
	bS = r ^ -1
ai:
	*(*int32)(unsafe.Add(a, uint32(s)+112)) = bS
	bT = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(s)+124)) = bT
	bU = y
	goto L
aa:
	bT = V - ap
	goto aj
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = c5
	goto ac
ad:
	bS = 0
	goto ai
ae:
	if g&3 == 0 {
		z = W
		u = g
		A = t
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c7 = *(*int32)(unsafe.Add(a, uint32((c6^W)&255<<2)+uint32(_consts[15])))
	aq = c7 ^ int32(uint32(W)>>8)
	aU = 1
	aV = g + aU
	aW = t - aU
	if aW == 0 {
		goto f
	}
	if aV&3 == 0 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	ar = 2
	c9 = *(*int32)(unsafe.Add(a, uint32((c8^aq)&255<<(uint(ar)%32))+uint32(_consts[15])))
	as = c9 ^ int32(uint32(aq)>>8)
	aX = g + ar
	aY = t - ar
	if aY == 0 {
		goto g
	}
	if aX&3 == 0 {
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	db = *(*int32)(unsafe.Add(a, uint32((da^as)&255<<2)+uint32(_consts[15])))
	at = db ^ int32(uint32(as)>>8)
	aZ = 3
	a0 = g + aZ
	a1 = t - aZ
	if a1 == 0 {
		goto h
	}
	if a0&3 == 0 {
		goto h
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	dd = *(*int32)(unsafe.Add(a, uint32((dc^at)&255<<2)+uint32(_consts[15])))
	a2 = 4
	z = dd ^ int32(uint32(at)>>8)
	u = g + a2
	A = t - a2
c:
	au = base.I32_div_u_s(A, int32(20))
	a3 = au - 1
	if a3 == 0 {
		goto ak
	}
	a4 = z
	v = u
	a5 = k
	a6 = k
	a7 = k
	a8 = k
	a9 = a3
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(v)))
	X = de ^ a4
	D = 22
	f = 1020
	df = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(D)%32))&f)+uint32(_consts[16])))
	E = 14
	dg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(E)%32))&f)+uint32(_consts[17])))
	F = 6
	dh = *(*int32)(unsafe.Add(a, uint32(int32(uint32(X)>>(uint(F)%32))&f)+uint32(_consts[18])))
	G = 255
	H = 2
	di = *(*int32)(unsafe.Add(a, uint32(X&G<<(uint(H)%32))+uint32(_consts[19])))
	ba = df ^ (dg ^ (dh ^ di))
	dj = *(*int32)(unsafe.Add(a, uint32(v+16)))
	Y = dj ^ a8
	dk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(D)%32))&f)+uint32(_consts[16])))
	dl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(E)%32))&f)+uint32(_consts[17])))
	dm = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Y)>>(uint(F)%32))&f)+uint32(_consts[18])))
	dn = *(*int32)(unsafe.Add(a, uint32(Y&G<<(uint(H)%32))+uint32(_consts[19])))
	bb = dk ^ (dl ^ (dm ^ dn))
	do = *(*int32)(unsafe.Add(a, uint32(v+12)))
	Z = do ^ a7
	dp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(D)%32))&f)+uint32(_consts[16])))
	dq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(E)%32))&f)+uint32(_consts[17])))
	dr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(Z)>>(uint(F)%32))&f)+uint32(_consts[18])))
	ds = *(*int32)(unsafe.Add(a, uint32(Z&G<<(uint(H)%32))+uint32(_consts[19])))
	bc = dp ^ (dq ^ (dr ^ ds))
	dt = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aa = dt ^ a5
	du = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(D)%32))&f)+uint32(_consts[16])))
	dv = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(E)%32))&f)+uint32(_consts[17])))
	dw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aa)>>(uint(F)%32))&f)+uint32(_consts[18])))
	dx = *(*int32)(unsafe.Add(a, uint32(aa&G<<(uint(H)%32))+uint32(_consts[19])))
	bd = du ^ (dv ^ (dw ^ dx))
	dy = *(*int32)(unsafe.Add(a, uint32(v+4)))
	ab = dy ^ a6
	dz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(D)%32))&f)+uint32(_consts[16])))
	dA = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(E)%32))&f)+uint32(_consts[17])))
	dB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(ab)>>(uint(F)%32))&f)+uint32(_consts[18])))
	dC = *(*int32)(unsafe.Add(a, uint32(ab&G<<(uint(H)%32))+uint32(_consts[19])))
	be = dz ^ (dA ^ (dB ^ dC))
	bf = a9 - 1
	if bf != 0 {
		a4 = ba
		v = v + 20
		a5 = bd
		a6 = be
		a7 = bc
		a8 = bb
		a9 = bf
		goto al
	}
	bg = 20
	bh = ba
	w = u + au*bg - bg
	bi = bd
	bj = be
	bk = bc
	bl = bb
am:
	dD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = dH ^ bh
	c = 8
	d = 255
	e = 2
	dI = *(*int32)(unsafe.Add(a, uint32(bm&d<<(uint(e)%32))+uint32(_consts[15])))
	bn = int32(uint32(bm)>>(uint(c)%32)) ^ dI
	dJ = *(*int32)(unsafe.Add(a, uint32(bn&d<<(uint(e)%32))+uint32(_consts[15])))
	bo = int32(uint32(bn)>>(uint(c)%32)) ^ dJ
	dK = *(*int32)(unsafe.Add(a, uint32(bo&d<<(uint(e)%32))+uint32(_consts[15])))
	bp = int32(uint32(bo)>>(uint(c)%32)) ^ dK
	dL = *(*int32)(unsafe.Add(a, uint32(bp&d<<(uint(e)%32))+uint32(_consts[15])))
	bq = dG ^ (dL ^ bj) ^ int32(uint32(bp)>>(uint(c)%32))
	dM = *(*int32)(unsafe.Add(a, uint32(bq&d<<(uint(e)%32))+uint32(_consts[15])))
	br = int32(uint32(bq)>>(uint(c)%32)) ^ dM
	dN = *(*int32)(unsafe.Add(a, uint32(br&d<<(uint(e)%32))+uint32(_consts[15])))
	bs = int32(uint32(br)>>(uint(c)%32)) ^ dN
	dO = *(*int32)(unsafe.Add(a, uint32(bs&d<<(uint(e)%32))+uint32(_consts[15])))
	bt = int32(uint32(bs)>>(uint(c)%32)) ^ dO
	dP = *(*int32)(unsafe.Add(a, uint32(bt&d<<(uint(e)%32))+uint32(_consts[15])))
	bu = dF ^ (dP ^ bi) ^ int32(uint32(bt)>>(uint(c)%32))
	dQ = *(*int32)(unsafe.Add(a, uint32(bu&d<<(uint(e)%32))+uint32(_consts[15])))
	bv = int32(uint32(bu)>>(uint(c)%32)) ^ dQ
	dR = *(*int32)(unsafe.Add(a, uint32(bv&d<<(uint(e)%32))+uint32(_consts[15])))
	bw = int32(uint32(bv)>>(uint(c)%32)) ^ dR
	dS = *(*int32)(unsafe.Add(a, uint32(bw&d<<(uint(e)%32))+uint32(_consts[15])))
	bx = int32(uint32(bw)>>(uint(c)%32)) ^ dS
	dT = *(*int32)(unsafe.Add(a, uint32(bx&d<<(uint(e)%32))+uint32(_consts[15])))
	by = dE ^ (dT ^ bk) ^ int32(uint32(bx)>>(uint(c)%32))
	dU = *(*int32)(unsafe.Add(a, uint32(by&d<<(uint(e)%32))+uint32(_consts[15])))
	bz = int32(uint32(by)>>(uint(c)%32)) ^ dU
	dV = *(*int32)(unsafe.Add(a, uint32(bz&d<<(uint(e)%32))+uint32(_consts[15])))
	bA = int32(uint32(bz)>>(uint(c)%32)) ^ dV
	dW = *(*int32)(unsafe.Add(a, uint32(bA&d<<(uint(e)%32))+uint32(_consts[15])))
	bB = int32(uint32(bA)>>(uint(c)%32)) ^ dW
	dX = *(*int32)(unsafe.Add(a, uint32(bB&d<<(uint(e)%32))+uint32(_consts[15])))
	bC = dD ^ (dX ^ bl) ^ int32(uint32(bB)>>(uint(c)%32))
	dY = *(*int32)(unsafe.Add(a, uint32(bC&d<<(uint(e)%32))+uint32(_consts[15])))
	bD = int32(uint32(bC)>>(uint(c)%32)) ^ dY
	dZ = *(*int32)(unsafe.Add(a, uint32(bD&d<<(uint(e)%32))+uint32(_consts[15])))
	bE = int32(uint32(bD)>>(uint(c)%32)) ^ dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bE&d<<(uint(e)%32))+uint32(_consts[15])))
	bF = int32(uint32(bE)>>(uint(c)%32)) ^ d0
	d1 = *(*int32)(unsafe.Add(a, uint32(bF&d<<(uint(e)%32))+uint32(_consts[15])))
	av = int32(uint32(bF)>>(uint(c)%32)) ^ d1
	aw = w + 20
	ac = A + au*-20
	goto af
f:
	z = aq
	u = aV
	A = aW
	goto c
g:
	z = as
	u = aX
	A = aY
	goto c
h:
	z = at
	u = a0
	A = a1
	goto c
ak:
	bh = z
	w = u
	bi = k
	bj = k
	bk = k
	bl = k
	goto am
ag:
	ax = av
	i = aw
	bG = ac
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	o = 255
	l = 2
	d3 = *(*int32)(unsafe.Add(a, uint32((d2^ax)&o<<(uint(l)%32))+uint32(_consts[15])))
	j = 8
	bH = d3 ^ int32(uint32(ax)>>(uint(j)%32))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	d5 = *(*int32)(unsafe.Add(a, uint32((d4^bH)&o<<(uint(l)%32))+uint32(_consts[15])))
	bI = int32(uint32(bH)>>(uint(j)%32)) ^ d5
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(i+l))))
	d7 = *(*int32)(unsafe.Add(a, uint32((d6^bI)&o<<(uint(l)%32))+uint32(_consts[15])))
	bJ = int32(uint32(bI)>>(uint(j)%32)) ^ d7
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	d9 = *(*int32)(unsafe.Add(a, uint32((d8^bJ)&o<<(uint(l)%32))+uint32(_consts[15])))
	bK = int32(uint32(bJ)>>(uint(j)%32)) ^ d9
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	eb = *(*int32)(unsafe.Add(a, uint32((ea^bK)&o<<(uint(l)%32))+uint32(_consts[15])))
	bL = int32(uint32(bK)>>(uint(j)%32)) ^ eb
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	ed = *(*int32)(unsafe.Add(a, uint32((ec^bL)&o<<(uint(l)%32))+uint32(_consts[15])))
	bM = int32(uint32(bL)>>(uint(j)%32)) ^ ed
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(i+6))))
	ef = *(*int32)(unsafe.Add(a, uint32((ee^bM)&o<<(uint(l)%32))+uint32(_consts[15])))
	bN = int32(uint32(bM)>>(uint(j)%32)) ^ ef
	bO = 7
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(i+bO))))
	eh = *(*int32)(unsafe.Add(a, uint32((eg^bN)&o<<(uint(l)%32))+uint32(_consts[15])))
	bP = int32(uint32(bN)>>(uint(j)%32)) ^ eh
	bQ = i + j
	ay = bG - j
	if uint32(bO) < uint32(ay) {
		ax = bP
		i = bQ
		bG = ay
		goto an
	}
	ad = bP
	p = bQ
	q = ay
	goto ah
M:
	m.StepsLeft = b
	return aF
}
func Fn1896(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ay, az, aA, aB, aC, l, aD, aE, aF, aG, aH, d, W, f, I int32
	var g, aI, aJ, aK, aL, aM, aN, aO, h, aP, aQ, w, aR, X, aS, aT int32
	var aU, aV, aW, Y, aX, aY, x, J, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var Z, a7, a8, aa, a9, ba, bb, bc, bd, be, bf, ab, bg, bh, bi, ac int32
	var bj, K, bk, ad, y, e, bl, ae, af, bm, ag, ah, z, L, i, bn int32
	var A, N, O, bo, ai, bp, bq, B, br, aj, ak, C, al, am, an, D int32
	var P, bs, Q, bt, bu, bv, bw, bx, R, by, bz, bA, c, ao, ap, bB int32
	var bC, bD, bE, bF, bG, bH, aq, bI, bJ, ar, S, E, bK, bL, bM, as int32
	var bN, bO, F, T, bP, bQ, bR, bS, bT, bU, bV, bW, bX, U, bY, bZ int32
	var b0, b1, b2, j, G, n, o, b3, b4, H, b5, b6, b7, at, au, av int32
	var aw, b8, b9, V, ca, cb, cc, p, q, r, s, t, u, cd, ce, cf int32
	var cg, ch, ci, v, cj, ck, cl int32
	var ax int64
	k = 0
	ay = m.G1
	if ay == 2 {
		goto e
	}
	d = l0
	W = k
	f = k
	I = k
	g = k
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	h = k
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	w = W
j:
	aR = m.G1
	X = 0
	if base.B2i32(aR == X)|base.B2i32(h == X) != 0 {
		goto k
	}
	K = w
l:
	bk = m.G1
	if bk == 0 {
		goto m
	}
	y = K
	e = I
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	z = y
	L = f
	i = g
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	O = L
r:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	bq = m.G1
	if bq == 0 {
		goto u
	}
	B = O
v:
	br = m.G1
	if br == 0 {
		goto w
	}
	D = d
	P = z
x:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	j = D
	G = P
	n = B
	o = i
b:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	H = G
C:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	at = j
	au = H
	av = n
	aw = o
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	V = at
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 20
	aC = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = aD
	W = aH
	f = aE
	I = aF
	g = aG
	goto f
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = u
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = b
	return 0
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	h = aO
	goto h
i:
	aQ = *(*int32)(unsafe.Add(a, _consts[20]))
	w = aQ
	goto j
k:
	aS = m.G1
	if aS == 2 {
		goto M
	}
	x = d
	J = w
N:
	aZ = m.G1
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(aZ == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
	aa = x
R:
	a9 = m.G1
	if a9 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = m.G1
	if bj == 1 {
		p = d
		q = w
		r = f
		s = I
		t = g
		u = 0
		goto a
	}
	K = ac
	goto l
M:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(Y)))
	aY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	x = aX
	J = aY
	goto N
T:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = x
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = J
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 8
	ac = 0
	goto c
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	Z = a6
	goto P
Q:
	m.StepsLeft = b - 1
	a7 = Fn10545(m, x, J, 2)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto T
	}
	aa = a7
	goto R
S:
	ac = aa
	goto c
m:
	if K&-3 != 0 {
		goto U
	}
	ad = 19316084
V:
	y = base.B2i32(d == 0)
	e = ad
	goto n
U:
	ad = 19316020
	goto V
o:
	if y != 0 {
		j = d
		G = y
		n = f
		o = g
		goto b
	}
	ae = d & 3
	if ae != 0 {
		j = d
		G = ae
		n = f
		o = g
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = base.B2i32(af&31 != 12)
	if af&31 != 12 {
		j = d
		G = bm
		n = f
		o = g
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = ag & -2
	z = ah
	L = ah
	i = ag
	goto p
q:
	A = L
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == e {
		B = A
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if N != 0 {
		A = N
		goto W
	}
	O = N
	goto r
s:
	m.StepsLeft = b - 1
	Fn4999(m, z, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bp = m.G1
	if bp == ai {
		p = d
		q = z
		r = O
		s = e
		t = i
		u = ai
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aj = d + 20
	ak = i & 1
	if ak == 0 {
		goto X
	}
	am = aj
	an = ak
Y:
	D = am
	P = an
	goto x
X:
	C = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = base.B2i32(C == 0)
	if C == 0 {
		at = C
		au = al
		av = B
		aw = i
		goto G
	}
	am = C
	an = al
	goto Y
y:
	Q = 0
	bt = m.G1
	if bt == 2 {
		goto Z
	}
	c = D
	ao = Q
	ap = Q
aa:
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	aq = Q
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	ar = ao
	S = ap
ae:
	E = ar
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto ag
	}
ah:
	bM = m.G1
	as = 0
	if base.B2i32(bM == as)|base.B2i32(aq == as) != 0 {
		goto ai
	}
aj:
	bO = m.G1
	if bO == 0 {
		goto ak
	}
al:
	bR = m.G1
	if bR == 0 {
		goto am
	}
d:
	b1 = m.G1
	if b1 == 1 {
		p = D
		q = P
		r = B
		s = e
		t = i
		u = 2
		goto a
	}
	goto z
Z:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c = by
	ao = bz
	ap = bA
	goto aa
an:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(U))) = c
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	goto d
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aq = bH
	goto ac
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ar = bJ
	S = c + 8
	goto ae
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if bL == E+8 {
		goto ao
	}
ap:
	goto ah
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto ap
ai:
	m.StepsLeft = b - 1
	Fn1873(m, E)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto an
	}
	goto aj
ak:
	F = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if F == S {
		goto al
	}
	T = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bP
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = T
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	E = T
	goto af
am:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ax
	goto d
A:
	m.StepsLeft = b
	return 2
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	H = b4
	goto C
D:
	m.StepsLeft = b - 1
	Fn5000(m, j, H)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		p = j
		q = H
		r = n
		s = e
		t = o
		u = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[5]))
	V = b9
	goto I
J:
	m.StepsLeft = b - 1
	Fn4959(m, V, 16797869, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		p = V
		q = au
		r = av
		s = e
		t = aw
		u = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1909(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, al, am, an, ao, ap, k, aq, ar, as, at, au, c, P, e, F int32
	var f, av, aw, ax, ay, az, aA, aB, g, aC, aD, v, aE, Q, aF, aG int32
	var aH, aI, aJ, R, aK, aL, w, G, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var S, aU, aV, T, aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V int32
	var a6, H, a7, W, x, d, a8, X, Y, a9, Z, aa, y, I, h, ba int32
	var z, J, K, bb, ab, bc, bd, A, be, ac, ad, B, ae, af, ag, C int32
	var L, bf, bg, bh, N, bi, i, D, l, n, bj, bk, E, bl, bm, bn int32
	var ah, ai, aj, ak, bo, bp, O, bq, br, bs, o, p, q, r, s, t int32
	var bt, bu, bv, bw, bx, by, u, bz, bA, bB int32
	j = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	c = l0
	P = j
	e = j
	F = j
	f = j
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	g = j
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	v = P
i:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(g == Q) != 0 {
		goto j
	}
	H = v
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	x = H
	d = F
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	y = x
	I = e
	h = f
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	K = I
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = K
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	C = c
	L = y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	N = C
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	i = N
	D = L
	l = A
	n = h
b:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	E = D
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ah = i
	ai = E
	aj = l
	ak = n
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	O = ah
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aq
	P = au
	e = ar
	F = as
	f = at
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = t
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto g
h:
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
	v = aD
	goto i
j:
	aF = m.G1
	if aF == 2 {
		goto L
	}
	w = c
	G = v
M:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto N
	}
	S = 0
O:
	if base.B2i32(aM == 0)|base.B2i32(S == 0) != 0 {
		goto P
	}
	T = w
Q:
	aW = m.G1
	if aW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		o = c
		p = v
		q = e
		r = F
		s = f
		t = 0
		goto a
	}
	H = V
	goto k
L:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	w = aK
	G = aL
	goto M
S:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	V = 0
	goto c
N:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	S = aT
	goto O
P:
	m.StepsLeft = b - 1
	aU = Fn10545(m, w, G, 2)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto S
	}
	T = aU
	goto Q
R:
	V = T
	goto c
l:
	if H&-3 != 0 {
		goto T
	}
	W = 19316084
U:
	x = base.B2i32(c == 0)
	d = W
	goto m
T:
	W = 19316020
	goto U
n:
	if x != 0 {
		i = c
		D = x
		l = e
		n = f
		goto b
	}
	X = c & 3
	if X != 0 {
		i = c
		D = X
		l = e
		n = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(Y&31 != 12)
	if Y&31 != 12 {
		i = c
		D = a9
		l = e
		n = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	y = aa
	I = aa
	h = Z
	goto o
p:
	z = I
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == d {
		A = z
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if J != 0 {
		z = J
		goto V
	}
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	Fn4999(m, y, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		o = c
		p = y
		q = K
		r = d
		s = h
		t = ab
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = c + 20
	ad = h & 1
	if ad == 0 {
		goto W
	}
	af = ac
	ag = ad
X:
	C = af
	L = ag
	goto w
W:
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(B == 0)
	if B == 0 {
		ah = B
		ai = ae
		aj = A
		ak = h
		goto F
	}
	af = B
	ag = ae
	goto X
x:
	m.StepsLeft = b - 1
	bg = Fn1886(m, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = C
		p = L
		q = A
		r = d
		s = h
		t = 2
		goto a
	}
	N = bg
	goto y
z:
	m.StepsLeft = b
	return N
A:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	E = bk
	goto B
C:
	m.StepsLeft = b - 1
	Fn5000(m, i, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = E
		q = l
		r = d
		s = n
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	O = bp
	goto H
I:
	m.StepsLeft = b - 1
	Fn4959(m, O, 16797869, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = O
		p = ai
		q = aj
		r = d
		s = ak
		t = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1910(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, al, am, an, ao, ap, k, aq, ar, as, at, au, c, P, e, F int32
	var f, av, aw, ax, ay, az, aA, aB, g, aC, aD, v, aE, Q, aF, aG int32
	var aH, aI, aJ, R, aK, aL, w, G, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var S, aU, aV, T, aW, aX, aY, aZ, a0, a1, a2, U, a3, a4, a5, V int32
	var a6, H, a7, W, x, d, a8, X, Y, a9, Z, aa, y, I, h, ba int32
	var z, J, K, bb, ab, bc, bd, A, be, ac, ad, B, ae, af, ag, C int32
	var L, bf, bg, bh, N, bi, i, D, l, n, bj, bk, E, bl, bm, bn int32
	var ah, ai, aj, ak, bo, bp, O, bq, br, bs, o, p, q, r, s, t int32
	var bt, bu, bv, bw, bx, by, u, bz, bA, bB int32
	j = 0
	al = m.G1
	if al == 2 {
		goto d
	}
	c = l0
	P = j
	e = j
	F = j
	f = j
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	g = j
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	v = P
i:
	aE = m.G1
	Q = 0
	if base.B2i32(aE == Q)|base.B2i32(g == Q) != 0 {
		goto j
	}
	H = v
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	x = H
	d = F
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	y = x
	I = e
	h = f
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	K = I
q:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	A = K
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	C = c
	L = y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	N = C
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	i = N
	D = L
	l = A
	n = h
b:
	bj = m.G1
	if bj == 0 {
		goto A
	}
	E = D
B:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bn = m.G1
	if bn == 0 {
		goto E
	}
	ah = i
	ai = E
	aj = l
	ak = n
F:
	bo = m.G1
	if bo == 0 {
		goto G
	}
	O = ah
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	bs = m.G1
	if bs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+8))
	as = *(*int32)(unsafe.Add(a, uint32(k)+12))
	at = *(*int32)(unsafe.Add(a, uint32(k)+16))
	au = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aq
	P = au
	e = ar
	F = as
	f = at
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = t
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	g = aB
	goto g
h:
	aD = *(*int32)(unsafe.Add(a, _consts[20]))
	v = aD
	goto i
j:
	aF = m.G1
	if aF == 2 {
		goto L
	}
	w = c
	G = v
M:
	aM = m.G1
	aN = m.G1
	if aN == 2 {
		goto N
	}
	S = 0
O:
	if base.B2i32(aM == 0)|base.B2i32(S == 0) != 0 {
		goto P
	}
	T = w
Q:
	aW = m.G1
	if aW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		o = c
		p = v
		q = e
		r = F
		s = f
		t = 0
		goto a
	}
	H = V
	goto k
L:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 8
	aJ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(R)))
	aL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	w = aK
	G = aL
	goto M
S:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(U))) = w
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 8
	V = 0
	goto c
N:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	S = aT
	goto O
P:
	m.StepsLeft = b - 1
	aU = Fn10545(m, w, G, 2)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		goto S
	}
	T = aU
	goto Q
R:
	V = T
	goto c
l:
	if H&-3 != 0 {
		goto T
	}
	W = 19316084
U:
	x = base.B2i32(c == 0)
	d = W
	goto m
T:
	W = 19316020
	goto U
n:
	if x != 0 {
		i = c
		D = x
		l = e
		n = f
		goto b
	}
	X = c & 3
	if X != 0 {
		i = c
		D = X
		l = e
		n = f
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = base.B2i32(Y&31 != 12)
	if Y&31 != 12 {
		i = c
		D = a9
		l = e
		n = f
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	y = aa
	I = aa
	h = Z
	goto o
p:
	z = I
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == d {
		A = z
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if J != 0 {
		z = J
		goto V
	}
	K = J
	goto q
r:
	m.StepsLeft = b - 1
	Fn4999(m, y, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		o = c
		p = y
		q = K
		r = d
		s = h
		t = ab
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = c + 20
	ad = h & 1
	if ad == 0 {
		goto W
	}
	af = ac
	ag = ad
X:
	C = af
	L = ag
	goto w
W:
	B = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = base.B2i32(B == 0)
	if B == 0 {
		ah = B
		ai = ae
		aj = A
		ak = h
		goto F
	}
	af = B
	ag = ae
	goto X
x:
	m.StepsLeft = b - 1
	bg = Fn1887(m, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = C
		p = L
		q = A
		r = d
		s = h
		t = 2
		goto a
	}
	N = bg
	goto y
z:
	m.StepsLeft = b
	return N
A:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	E = bk
	goto B
C:
	m.StepsLeft = b - 1
	Fn5000(m, i, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = i
		p = E
		q = l
		r = d
		s = n
		t = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bp = *(*int32)(unsafe.Add(a, _consts[5]))
	O = bp
	goto H
I:
	m.StepsLeft = b - 1
	Fn4959(m, O, 16797869, 0)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		o = O
		p = ai
		q = aj
		r = d
		s = ak
		t = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1975(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, P, Q, R, S, T, e, U, V, W, X, b, d, w, r, Y int32
	var Z, aa, ab, ac, ad, ae, f, af, g, ag, ah, x, h, i, ai, y int32
	var aj, z, A, B, ak, al, am, C, j, an, D, ao, ap, aq, E, F int32
	var ar, as, at, k, l, au, n, av, G, aw, s, ax, ay, H, az, aA int32
	var I, aB, aC, o, aD, aE, J, K, aF, L, aG, aH, N, aI, aJ, O int32
	var aK, t, u, v, aL, aM, aN, aO, aP, aQ, p, aR, aS, aT int32
	q = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	b = l0
	d = l1
	w = q
	r = q
c:
	Y = m.G1
	if Y == 2 {
		goto d
	}
	f = q
e:
	af = m.G1
	if af != 0 {
		goto f
	}
	g = base.B2i32(255 < uint32(d))
g:
	ag = m.G1
	if ag == 0 {
		goto h
	}
	h = g
	i = r
i:
	ai = m.G1
	y = 0
	if i&base.B2i32(ai == y) == y {
		goto j
	}
	j = h
k:
	an = m.G1
	if an == 0 {
		goto l
	}
	E = j
	F = i
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	k = E
	l = F
o:
	au = m.G1
	if au == 0 {
		goto p
	}
	n = k
q:
	av = m.G1
	if n != 0 {
		goto r
	}
	G = 1
s:
	if G != 0 {
		goto t
	}
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	o = n
w:
	aD = m.G1
	aE = m.G1
	if aE != 0 {
		goto x
	}
	J = base.B2i32(4 < uint32(o))
y:
	if J != 0 {
		goto z
	}
	K = 1
A:
	if K != 0 {
		goto B
	}
C:
	aH = m.G1
	if aH == 0 {
		goto D
	}
E:
	m.StepsLeft = c
	return
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 16
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = U
	d = V
	w = W
	r = X
	goto c
a:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = v
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = u
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	m.StepsLeft = c
	return
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 4
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	f = ae
	goto e
f:
	g = w
	goto g
h:
	if g != 0 {
		E = g
		F = r
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = x
	i = base.B2i32(1 < uint32(ah-x))
	goto i
j:
	aj = m.G1
	z = 0
	if base.B2i32(aj == z)|base.B2i32(f == z) != 0 {
		goto F
	}
G:
	al = m.G1
	if al != 0 {
		goto H
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = am
I:
	j = C
	goto k
F:
	A = 0
	B = 1
	m.StepsLeft = c - 1
	Fn1885(m, b, A, 2, B)
	a = m.M
	c = m.StepsLeft
	ak = m.G1
	if ak == B {
		t = h
		u = i
		v = A
		goto a
	}
	goto G
H:
	C = h
	goto I
l:
	D = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + D
	ao = 196
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(d)
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + D
	m.StepsLeft = c
	return
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = as - at
	l = base.B2i32(65535 < uint32(d))
	goto o
p:
	if l != 0 {
		o = k
		goto w
	}
	n = base.B2i32(2 < uint32(k))
	goto q
r:
	G = av
	goto s
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
K:
	goto u
J:
	s = 1
	m.StepsLeft = c - 1
	Fn1885(m, b, 0, 3, s)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == s {
		t = n
		u = l
		v = s
		goto a
	}
	goto K
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 1
	az = 197
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = 8
	aB = (d<<(uint(I)%32) | int32(uint32(d)>>(uint(I)%32))) & 65535
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC + 2
	m.StepsLeft = c
	return
x:
	J = o
	goto y
z:
	K = aD
	goto A
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
M:
	goto C
L:
	L = 1
	m.StepsLeft = c - 1
	Fn1885(m, b, 0, 5, L)
	a = m.M
	c = m.StepsLeft
	aG = m.G1
	if aG == L {
		t = o
		u = l
		v = 2
		goto a
	}
	goto M
D:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N + 1
	aI = 198
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = 16711935
	*(*int32)(unsafe.Add(a, uint32(aJ))) = base.I32_rotr(d, int32(24))&O | base.I32_rotr(d&O, int32(8))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK + 4
	goto E
}
func Fn2052(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, c, C, r int32
	var v, s, D, at, au, av, aw, ax, ay, az, d, aA, J, aB, aC, e int32
	var aD, aE, w, aF, K, aG, aH, aI, aJ, aK, L, aL, aM, x, N, aN int32
	var aO, aP, aQ, aR, aS, aT, O, aU, aV, E, aW, P, aX, aY, Q, aZ int32
	var a0, a1, a2, a3, a4, a5, R, a6, a7, a8, S, T, a9, f, ba, bb int32
	var y, bc, U, V, W, i, X, t, bd, be, bf, z, bg, bh, bi, A int32
	var bj, bk, bl, bm, Y, B, Z, aa, ab, ac, ad, ae, F, G, bn, bo int32
	var u, bp, af, bq, ag, br, bs, H, bt, I, bu, bv, bw, ah, bx, j int32
	var k, l, n, o, p, by, bz, bA, bB, bC, bD, q, bE, bF, bG int32
	_ = bk
	g = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	c = l0
	C = g
	r = g
	v = g
	s = g
	D = g
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	d = g
f:
	aA = m.G1
	J = 0
	if base.B2i32(aA == J)|base.B2i32(d == J) != 0 {
		goto g
	}
	e = D
h:
	aD = m.G1
	if aD == 0 {
		goto i
	}
	w = C
j:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(d == 1) != 0 {
		goto k
	}
	f = v
l:
	ba = m.G1
	if ba == 0 {
		goto m
	}
	y = w
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	V = y
	W = s
p:
	i = V
	X = r
	t = W
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto r
	}
	z = X
s:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(d == 2) != 0 {
		goto t
	}
	A = z
u:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 3) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	ab = i
	ac = A
	ad = t
y:
	ae = ab
	F = ac
	G = ad
z:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	u = ae
B:
	bp = m.G1
	if u != 0 {
		goto C
	}
	af = 1
D:
	if af != 0 {
		goto E
	}
	I = u
F:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
	ah = c
H:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+20))
	as = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = an
	C = as
	r = ao
	v = ap
	s = aq
	D = ar
	goto d
a:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = b
	return 0
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	d = az
	goto f
g:
	m.StepsLeft = b - 1
	aB = Fn2056(m, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		j = C
		k = r
		l = v
		n = s
		o = D
		p = 0
		goto a
	}
	e = aB
	goto h
i:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aE
	goto j
k:
	K = 0
	aG = m.G1
	if aG == 2 {
		goto J
	}
	x = w
	N = K
K:
	aN = m.G1
	if aN == 2 {
		goto L
	}
	O = K
M:
	aU = m.G1
	if aU == 0 {
		goto N
	}
	E = N
O:
	aW = m.G1
	P = 0
	if base.B2i32(aW == P)|base.B2i32(O == P) != 0 {
		goto P
	}
	Q = x
Q:
	aZ = m.G1
	if aZ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	T = 1
	a9 = m.G1
	if a9 == T {
		j = w
		k = r
		l = v
		n = s
		o = e
		p = T
		goto a
	}
	f = S
	goto l
J:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 8
	aK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = aL
	N = aM
	goto K
S:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(R))) = x
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = E
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 8
	S = 0
	goto b
L:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	O = aT
	goto M
N:
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	E = aV
	goto O
P:
	m.StepsLeft = b - 1
	aX = Fn3887(m, E, x)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto S
	}
	Q = aX
	goto Q
R:
	S = Q
	goto b
m:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = base.B2i32(bb <= 0)
	goto n
o:
	if y != 0 {
		ae = y
		F = r
		G = s
		goto z
	}
	U = 0
	V = U
	W = U
	goto p
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(be+i)))
	z = bf
	goto s
t:
	m.StepsLeft = b - 1
	bh = Fn2070(m, z)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = i
		k = z
		l = f
		n = t
		o = e
		p = 2
		goto a
	}
	A = bh
	goto u
v:
	m.StepsLeft = b - 1
	bk = Fn3907(m, f, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		j = i
		k = A
		l = f
		n = t
		o = e
		p = 3
		goto a
	}
	goto w
x:
	Y = i + 4
	B = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = base.B2i32(B < Z)
	if B < Z {
		i = Y
		X = aa
		t = B
		goto q
	}
	ab = Y
	ac = aa
	ad = B
	goto y
A:
	bo = *(*int32)(unsafe.Add(a, _consts[22]))
	u = bo
	goto B
C:
	af = bp
	goto D
E:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 4) != 0 {
		goto T
	}
	H = u
U:
	bt = m.G1
	if bt == 0 {
		goto V
	}
W:
	I = H
	goto F
T:
	ag = 4
	m.StepsLeft = b - 1
	br = Fn9860(m, 16833924, ag)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		j = u
		k = F
		l = f
		n = G
		o = e
		p = ag
		goto a
	}
	H = br
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[22])) = H
	goto W
G:
	m.StepsLeft = b - 1
	bv = Fn10926(m, e, I, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = I
		k = F
		l = f
		n = G
		o = e
		p = 5
		goto a
	}
	ah = bv
	goto H
I:
	m.StepsLeft = b
	return ah
}
func Fn2155(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a8, a9, ba, bb, bc, k, bd, be, bf, bg, bh, c, an, ao, ap int32
	var t, bi, bj, bk, bl, bm, bn, bo, K, bp, bq, L, br, u, bs, v int32
	var bt, aq, w, bu, N, i, ar, as, at, au, O, av, aw, ax, P, ay int32
	var az, bv, l, Q, x, aA, n, d, bw, o, bx, aB, j, by, bz, bA int32
	var bB, bC, e, bD, bE, bF, bG, bH, bI, bJ, R, p, S, aC, aD, y int32
	var z, bK, bL, bM, bN, bO, bP, bQ, A, bR, bS, aE, B, C, bT, bU int32
	var D, bV, aF, aG, bW, bX, q, bY, aH, E, bZ, aI, b0, aJ, b1, f int32
	var b2, aK, b3, aL, T, U, b4, b5, b6, V, b7, W, X, Y, Z, aa int32
	var b8, b9, ca, cb, cc, cd, g, ce, cf, cg, aM, ch, ab, ci, ac, aN int32
	var cj, ad, ae, aO, aP, aQ, aR, r, ck, aS, F, aT, aU, af, aV, aW int32
	var ag, aX, G, ah, H, ai, aY, aZ, aj, I, J, cl, cm, ak, cn, co int32
	var a0, cp, a1, cq, al, cr, am, a2, cs, a3, ct, a4, a5, a6, a7, cu int32
	var cv, cw, cx, cy, cz, s, cA, cB, cC int32
	h = 0
	a8 = m.G1
	if a8 == 2 {
		goto h
	}
	c = l0
	an = h
	ao = h
	ap = h
	t = h
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	K = h
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	x = an
	aA = h
	n = ao
	d = ap
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	o = x
o:
	bx = m.G1
	aB = 0
	if base.B2i32(bx == aB)|base.B2i32(K == aB) != 0 {
		goto p
	}
	ab = t
q:
	ci = m.G1
	if ci == 0 {
		aR = o
		r = ab
		goto r
	}
	ac = o
	aN = ab
s:
	cj = m.G1
	if cj == 0 {
		goto t
	}
	aP = ac
	aQ = aN
u:
	aR = aP
	r = aQ
r:
	ck = m.G1
	if ck == 0 {
		goto v
	}
	aY = c
	aZ = aR
w:
	aj = aY
	I = aZ
	J = r
d:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	ak = aj
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(K == 1) != 0 {
		goto z
	}
	a1 = I
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c = bd
	an = be
	ao = bh
	ap = bf
	t = bg
	goto i
e:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = a7
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	K = bo
	goto k
l:
	bq = m.G0
	L = bq - 16
	m.G0 = L
	if c&3 == 0 {
		i = c
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if br == 0 {
		goto C
	}
	u = c + 1
	if u&3 == 0 {
		i = u
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bs == 0 {
		l = u
		goto b
	}
	v = c + 2
	if v&3 == 0 {
		i = v
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bt == 0 {
		l = v
		goto b
	}
	aq = 3
	w = c + aq
	if w&aq == 0 {
		i = w
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bu == 0 {
		l = w
		goto b
	}
	N = c + 4
	if N&3 != 0 {
		l = N
		goto b
	}
	i = N
a:
	ar = i - 5
	as = i - 4
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 4
	au = ar + at
	O = as + at
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	aw = -2139062144
	if (16843008-av|av)&aw == aw {
		ar = au
		as = O
		goto D
	}
	ax = au
	P = O
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = 1
	az = ax + ay
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bv != 0 {
		ax = az
		P = P + ay
		goto E
	}
	l = az
b:
	Q = l - c
F:
	x = L
	aA = base.B2i32(uint32(Q) < 1024)
	n = L
	d = Q
	goto m
C:
	Q = 0
	goto F
n:
	if aA != 0 {
		ac = x
		aN = t
		goto s
	}
	o = x + 12
	goto o
p:
	j = 0
	by = m.G1
	if by == 2 {
		goto G
	}
	R = o
	p = d
	S = j
	aC = j
	aD = j
	y = j
	z = j
H:
	bK = m.G1
	if bK == 2 {
		goto I
	}
	A = j
J:
	bR = m.G1
	if bR == 0 {
		goto K
	}
	B = aC
	C = aD
L:
	bT = m.G1
	if bT == 0 {
		goto M
	}
	D = R
N:
	bV = m.G1
	aF = 0
	if base.B2i32(bV == aF)|base.B2i32(A == aF) != 0 {
		goto O
	}
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
	q = D
R:
	bY = m.G1
	if bY == 0 {
		goto S
	}
	E = B
T:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(A == 1) != 0 {
		goto U
	}
	f = E
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	T = y
	U = z
X:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(A == 2) != 0 {
		goto Y
	}
	V = q
Z:
	b7 = m.G1
	if b7 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		a4 = c
		a5 = o
		a6 = t
		a7 = 0
		goto e
	}
	ab = aM
	goto q
G:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = bD
	p = bJ
	S = bE
	aC = bF
	aD = bG
	y = bH
	z = bI
	goto H
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Z
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 28
	aM = 0
	goto f
I:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	A = bQ
	goto J
K:
	bS = m.G0
	aE = bS - 16
	m.G0 = aE
	B = base.B2i32(0 <= p)
	C = aE
	goto L
M:
	if B != 0 {
		q = R
		goto R
	}
	bU = *(*int32)(unsafe.Add(a, _consts[5]))
	D = bU
	goto N
O:
	aG = 0
	m.StepsLeft = b - 1
	Fn4959(m, D, 16967202, aG)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		W = D
		X = B
		Y = y
		Z = z
		aa = aG
		goto c
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	aH = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aH
	E = aH
	goto T
U:
	aI = 0
	m.StepsLeft = b - 1
	b0 = Fn5518(m, E, aI, 32794, 1610612736, aI, 16)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	b1 = m.G1
	if b1 == aJ {
		W = q
		X = E
		Y = y
		Z = z
		aa = aJ
		goto c
	}
	f = b0
	goto V
W:
	m.StepsLeft = b - 1
	Fn5528(m, f)
	a = m.M
	b = m.StepsLeft
	aK = f + 12
	b3 = 0
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(b3)
	aL = f + 4
	*(*int64)(unsafe.Add(a, uint32(aL))) = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	T = aK
	U = aL
	goto X
Y:
	m.StepsLeft = b - 1
	b5 = Fn5695(m, p)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		W = q
		X = f
		Y = T
		Z = U
		aa = 2
		goto c
	}
	V = b5
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = p
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(S)
	m.G0 = C + 16
	aM = V
	goto f
t:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ad
	ae = ac - (d+15)&-16
	m.G0 = ae
	aO = base.B2i32(d == ad)
	if d == ad {
		aj = c
		I = aO
		J = ae
		goto d
	}
	aP = aO
	aQ = ae
	goto u
v:
	aS = 0
	if d != 1 {
		goto ab
	}
	ah = aS
ac:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(c+ah))))
	if uint32((H-65)&255) < 26 {
		goto ad
	}
	ai = H
ae:
	*(*uint8)(unsafe.Add(a, uint32(ah+r))) = uint8(ai)
	aY = ai
	aZ = H
	goto w
ab:
	F = aS
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = F + r
	aU = c + F
	af = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if uint32((af-65)&255) < 26 {
		goto ag
	}
	aV = af
ah:
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(aV)
	aW = 1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(aU+aW))))
	if uint32((ag-65)&255) < 26 {
		goto ai
	}
	aX = ag
aj:
	*(*uint8)(unsafe.Add(a, uint32(aT+aW))) = uint8(aX)
	G = F + 2
	if d&-2 != G {
		F = G
		goto af
	}
	if d&1 == 0 {
		aj = c
		I = G
		J = r
		goto d
	}
	ah = G
	goto ac
ag:
	aV = af + 32
	goto ah
ai:
	aX = ag + 32
	goto aj
ad:
	ai = H + 32
	goto ae
x:
	cm = *(*int32)(unsafe.Add(a, _consts[23]))
	ak = cm
	goto y
z:
	m.StepsLeft = b - 1
	co = Fn9578(m, J, d, ak)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cp = m.G1
	if cp == a0 {
		a4 = ak
		a5 = I
		a6 = J
		a7 = a0
		goto e
	}
	a1 = co
	goto A
B:
	al = n + 12
	cr = *(*int32)(unsafe.Add(a, uint32(al)))
	if cr == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = a2
	if am == a2 {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(am+8)))
	a3 = am + 4
	ct = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, ct, cs)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = n + 16
	m.StepsLeft = b
	return a1
}
func Fn2223(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ap, aq, ar, as, at, i, au, av, aw, ax, d, j, O, P, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, n, o, aG, p, aH, Q, R, q int32
	var y, aI, S, aJ, z, e, A, aK, B, T, U, V, f, aL, aM, W int32
	var k, aN, aO, aP, aQ, g, C, X, aR, aS, aT, r, s, aU, D, aV int32
	var E, aW, F, aX, aY, aZ, a0, a1, Y, a2, a3, b, t, a4, a5, a6 int32
	var a7, a8, a9, ba, Z, bb, bc, u, aa, bd, be, ab, v, bf, ac, bg int32
	var G, H, I, bh, ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, br int32
	var af, bs, bt, bu, J, ag, bv, ah, ai, bw, bx, aj, ak, al, am, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG int32
	var bH, K, bI, an, bJ, h, L, ao int64
	var N float64
	_ = aQ
	w = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	j = l1
	O = w
	P = w
	K = 0
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	x = w
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	n = O
	o = P
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	q = j
	y = o
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	z = q
	e = n
	A = y
c:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	C = z
	X = A
	L = K
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	r = e
	s = X
t:
	aU = m.G1
	if aU|s == 0 {
		goto u
	}
	E = C
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	ah = E
x:
	ai = ah
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
d:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = au
	j = ax
	O = av
	P = aw
	K = bH
	goto h
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = c
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto j
k:
	n = 19321496
	o = base.B2i32(d == 0)
	goto l
m:
	if o != 0 {
		z = j
		e = n
		A = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if p == 0 {
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	if !(uint32(aH) <= uint32(j)) {
		Q = j * 40
		z = Q
		e = p + Q
		A = p
		goto c
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 25
	q = R
	y = p
	goto n
o:
	m.StepsLeft = c - 1
	Fn2242(m, q, 25)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		aj = q
		ak = n
		al = y
		ao = K
		am = 0
		goto e
	}
	goto p
q:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	T = 0
	U = base.B2i32(B&36 == T)
	if U == T {
		goto C
	}
	V = 0
	f = base.B2i32(B&8 == V)
	if f == V {
		goto D
	}
	an = 0
	if B&18 == 0 {
		g = f
		h = an
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		g = f
		h = an
		goto a
	}
	aM = m.G0
	W = 16
	k = aM - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = c - 1
	aQ = Fn2383(m, aN, k+8, aO, aP)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + W
	g = f
	h = bJ
a:
	C = base.B2i32(d == 0)
	X = g
	L = h
	goto r
C:
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	g = U
	h = bI
	goto a
D:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto E
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto F
	}
	g = f
	h = base.I64_trunc_sat_f64_s(N)
	goto a
E:
	g = f
	h = int64(-9223372036854775807 - 1)
	goto a
F:
	g = f
	h = 9223372036854775807
	goto a
s:
	if C != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aT
	s = aS
	goto t
u:
	D = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if aV == D {
		ai = D
		goto y
	}
	E = D
	goto v
w:
	F = 0
	aX = m.G1
	if aX == 2 {
		goto G
	}
	b = r
	t = s
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	Z = F
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	u = F
	aa = F
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	I = t
N:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(Z == ad) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	ae = I
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bv = m.G1
	if bv == ag {
		aj = E
		ak = r
		al = s
		ao = L
		am = ag
		goto e
	}
	ah = J
	goto x
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = a2
	t = a3
	goto H
T:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	J = 0
	goto b
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Z = ba
	goto J
K:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	u = bc
	aa = base.B2i32(t == 3082)
	goto L
M:
	if aa|u&255 == 0 {
		ae = t
		goto R
	}
	be = base.B2i32(u&255 == 0)
	if u&255 == 0 {
		H = be
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ab != 0 {
		H = ab
		goto f
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(v)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	if ac == v {
		goto U
	}
	G = v
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(G)
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	I = H
	goto N
U:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	G = bg
	goto V
O:
	m.StepsLeft = c - 1
	Fn2242(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	goto P
Q:
	J = 7
	goto b
S:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = ae & bl
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	goto d
A:
	m.StepsLeft = c
	return L
}
func Fn2226(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, ap, aq, ar, as, at, i, au, av, aw, ax, d, j, O, P, ay int32
	var az, aA, aB, aC, aD, aE, x, aF, n, o, aG, p, aH, Q, R, q int32
	var y, aI, S, aJ, z, e, A, aK, B, T, U, V, f, aL, aM, W int32
	var k, aN, aO, aP, aQ, g, C, X, aR, aS, aT, r, s, aU, D, aV int32
	var E, aW, F, aX, aY, aZ, a0, a1, Y, a2, a3, b, t, a4, a5, a6 int32
	var a7, a8, a9, ba, Z, bb, bc, u, aa, bd, be, ab, v, bf, ac, bg int32
	var G, H, I, bh, ad, bi, bj, ae, bk, bl, bm, bn, bo, bp, bq, br int32
	var af, bs, bt, bu, J, ag, bv, ah, ai, bw, bx, aj, ak, al, am, by int32
	var bz, bA, bB, bC, bD, l, bE, bF, bG int32
	var bH, K, bI, an, bJ, h, L, ao int64
	var N float64
	_ = aQ
	w = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	d = l0
	j = l1
	O = w
	P = w
	K = 0
h:
	ay = m.G1
	if ay == 2 {
		goto i
	}
	x = w
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
	n = O
	o = P
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	q = j
	y = o
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	z = q
	e = n
	A = y
c:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	C = z
	X = A
	L = K
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	r = e
	s = X
t:
	aU = m.G1
	if aU|s == 0 {
		goto u
	}
	E = C
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	ah = E
x:
	ai = ah
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
d:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 24
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = au
	j = ax
	O = av
	P = aw
	K = bH
	goto h
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = am
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = al
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = ao
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	m.StepsLeft = c
	return 0
i:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	x = aE
	goto j
k:
	n = 19321496
	o = base.B2i32(d == 0)
	goto l
m:
	if o != 0 {
		z = j
		e = n
		A = o
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if p == 0 {
		goto B
	}
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d)+144)))
	if !(uint32(aH) <= uint32(j)) {
		Q = j * 40
		z = Q
		e = p + Q
		A = p
		goto c
	}
B:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = 25
	q = R
	y = p
	goto n
o:
	m.StepsLeft = c - 1
	Fn2242(m, q, 25)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		aj = q
		ak = n
		al = y
		ao = K
		am = 0
		goto e
	}
	goto p
q:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	T = 0
	U = base.B2i32(B&36 == T)
	if U == T {
		goto C
	}
	V = 0
	f = base.B2i32(B&8 == V)
	if f == V {
		goto D
	}
	an = 0
	if B&18 == 0 {
		g = f
		h = an
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 0 {
		g = f
		h = an
		goto a
	}
	aM = m.G0
	W = 16
	k = aM - W
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = c - 1
	aQ = Fn2383(m, aN, k+8, aO, aP)
	a = m.M
	c = m.StepsLeft
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	m.G0 = k + W
	g = f
	h = bJ
a:
	C = base.B2i32(d == 0)
	X = g
	L = h
	goto r
C:
	bI = *(*int64)(unsafe.Add(a, uint32(e)))
	g = U
	h = bI
	goto a
D:
	N = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(N, float64(-9.223372036854775e+18)) != 0 {
		goto E
	}
	if base.F64_gt(N, float64(9.223372036854775e+18)) != 0 {
		goto F
	}
	g = f
	h = base.I64_trunc_sat_f64_s(N)
	goto a
E:
	g = f
	h = int64(-9223372036854775807 - 1)
	goto a
F:
	g = f
	h = 9223372036854775807
	goto a
s:
	if C != 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	r = aT
	s = aS
	goto t
u:
	D = 0
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if aV == D {
		ai = D
		goto y
	}
	E = D
	goto v
w:
	F = 0
	aX = m.G1
	if aX == 2 {
		goto G
	}
	b = r
	t = s
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	Z = F
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	u = F
	aa = F
L:
	bd = m.G1
	if bd == 0 {
		goto M
	}
	I = t
N:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(Z == ad) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	ae = I
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = 1
	bv = m.G1
	if bv == ag {
		aj = E
		ak = r
		al = s
		ao = L
		am = ag
		goto e
	}
	ah = J
	goto x
G:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b = a2
	t = a3
	goto H
T:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(af))) = b
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	J = 0
	goto b
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	Z = ba
	goto J
K:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+83)))
	u = bc
	aa = base.B2i32(t == 3082)
	goto L
M:
	if aa|u&255 == 0 {
		ae = t
		goto R
	}
	be = base.B2i32(u&255 == 0)
	if u&255 == 0 {
		H = be
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if ab != 0 {
		H = ab
		goto f
	}
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+83)) = uint8(v)
	bf = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ac = bf - 1
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ac
	if ac == v {
		goto U
	}
	G = v
V:
	*(*uint16)(unsafe.Add(a, uint32(b)+332)) = uint16(G)
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 7
	I = H
	goto N
U:
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+334)))
	G = bg
	goto V
O:
	m.StepsLeft = c - 1
	Fn2242(m, b, 7)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto T
	}
	goto P
Q:
	J = 7
	goto b
S:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	J = ae & bl
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
	goto d
A:
	m.StepsLeft = c
	return base.I32_wrap_i64(L)
}
func Fn2228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, o, ae, af, ag, ah, d, G, H, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, f, ar, K, p, k, as int32
	var l, at, L, w, au, N, av, aw, ax, O, ay, g, az, aA, aB, x int32
	var aC, y, aD, z, aE, aF, aG, aH, aI, P, aJ, aK, c, q, aL, aM int32
	var aN, aO, aP, aQ, aR, Q, aS, aT, r, R, aU, aV, S, s, aW, T int32
	var aX, A, B, C, aY, U, aZ, a0, V, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, W, a9, ba, bb, D, bc, X, t, bd, be, bf, Y, E, bg, u int32
	var bh, bi, bj, bk, bl, F, bm, h, i, j, bn, bo, bp, bq, br, bs int32
	var v, bt, bu, bv int32
	var bw int64
	n = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	d = l0
	G = n
	H = n
	I = n
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = n
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	f = H
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	p = G
	k = I
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	l = p
n:
	at = m.G1
	if l != 0 {
		goto o
	}
	L = 1
p:
	w = 0
	au = m.G1
	if base.B2i32(au == w)|base.B2i32(e == w) != 0 {
		goto q
	}
	N = w
r:
	if N != 0 {
		goto s
	}
t:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	g = l
v:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aB = m.G1
	if aB|g == 0 {
		goto y
	}
	y = d
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	X = y
B:
	t = X
C:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(e == 4) != 0 {
		goto D
	}
E:
	bf = m.G1
	if bf == 0 {
		F = t
		goto c
	}
	Y = t
	E = g
F:
	bg = m.G1
	if bg != 0 {
		goto G
	}
	u = 21
H:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	bj = m.G1
	if bj == 0 {
		goto K
	}
L:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	F = u
c:
	bm = m.G1
	if bm == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = ae
	G = ah
	H = af
	I = ag
	goto f
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = j
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	e = ao
	goto h
i:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	f = J
	goto j
k:
	if d != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(d)))
		p = base.B2i32(K == 0)
		k = K
		goto l
	}
	F = 0
	goto c
m:
	if p != 0 {
		Y = d
		E = p
		goto F
	}
	bw = *(*int64)(unsafe.Add(a, uint32(d)+136))
	l = base.B2i32(bw <= 0)
	goto n
o:
	L = at
	goto p
q:
	N = L
	goto r
s:
	m.StepsLeft = b - 1
	Fn2231(m, k, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		h = d
		i = l
		j = 0
		goto a
	}
	goto t
u:
	m.StepsLeft = b - 1
	ax = Fn2232(m, d)
	a = m.M
	b = m.StepsLeft
	O = 1
	ay = m.G1
	if ay == O {
		h = d
		i = l
		j = O
		goto a
	}
	g = ax
	goto v
w:
	m.StepsLeft = b - 1
	Fn2163(m, d)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		h = d
		i = g
		j = 2
		goto a
	}
	goto x
y:
	x = 0
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(k)+83)))
	if aC == x {
		t = x
		goto C
	}
	y = x
	goto z
A:
	z = 0
	aE = m.G1
	if aE == 2 {
		goto P
	}
	c = k
	q = g
Q:
	aL = m.G1
	if aL == 2 {
		goto R
	}
	Q = z
S:
	aS = m.G1
	if aS == 0 {
		goto T
	}
	r = z
	R = z
U:
	aU = m.G1
	if aU == 0 {
		goto V
	}
	C = q
W:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(Q == U) != 0 {
		goto X
	}
Y:
	a0 = m.G1
	if a0 == 0 {
		goto Z
	}
	V = C
aa:
	a1 = m.G1
	if a1 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bc = m.G1
	if bc == 1 {
		h = y
		i = g
		j = 3
		goto a
	}
	X = D
	goto B
P:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	aK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = aJ
	q = aK
	goto Q
ac:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = C
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	D = 0
	goto b
R:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Q = aR
	goto S
T:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	r = aT
	R = base.B2i32(q == 3082)
	goto U
V:
	if R|r&255 == 0 {
		V = q
		goto aa
	}
	aV = base.B2i32(r&255 == 0)
	if r&255 == 0 {
		B = aV
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if S != 0 {
		B = S
		goto d
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = s
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(s)
	aW = *(*int32)(unsafe.Add(a, uint32(c)+328))
	T = aW - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = T
	if T == s {
		goto ad
	}
	A = s
ae:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(A)
	B = A
d:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	C = B
	goto W
ad:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	A = aX
	goto ae
X:
	m.StepsLeft = b - 1
	Fn2242(m, c, 7)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto ac
	}
	goto Y
Z:
	D = 7
	goto b
ab:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	D = V & a2
	goto b
D:
	m.StepsLeft = b - 1
	Fn2246(m, k)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		h = t
		i = g
		j = 4
		goto a
	}
	goto E
G:
	u = Y
	goto H
I:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16792109, 0)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		h = u
		i = E
		j = 5
		goto a
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16947982
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 94981
	*(*int32)(unsafe.Add(a, uint32(f))) = 16872197
	goto L
M:
	m.StepsLeft = b - 1
	Fn2159(m, 21, 16913728, f)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		h = u
		i = E
		j = 6
		goto a
	}
	goto N
O:
	m.G0 = f + 16
	m.StepsLeft = b
	return F
}
func Fn2270(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, U, V, W, X, Y, h, Z, aa, ab, ac, ad, d, i, C, D int32
	var E, ae, af, ag, ah, ai, aj, ak, l, al, F, G, s, t, u, am int32
	var H, I, v, n, e, an, J, ao, o, b, ap, aq, ar, as, K, at int32
	var au, av, p, aw, L, N, ax, ay, f, az, aA, O, g, aB, q, aC int32
	var P, aD, aE, r, aF, Q, aG, aH, R, w, S, aI, aJ, aK, T, x int32
	var aL, y, z, A, B, aM, aN, aO, aP, aQ, aR, j, aS, aT, aU int32
	k = 0
	U = m.G1
	if U == 2 {
		goto f
	}
	d = l0
	i = l1
	C = k
	D = k
	E = k
g:
	ae = m.G1
	if ae == 2 {
		goto h
	}
	l = k
i:
	al = m.G1
	if al == 0 {
		goto j
	}
	s = C
	t = D
	u = E
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	v = s
	n = t
	e = u
m:
	an = m.G1
	if an == 0 {
		goto n
	}
	o = v
	b = n
o:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	p = o
q:
	aw = m.G1
	L = 0
	if base.B2i32(aw == L)|base.B2i32(l == L) != 0 {
		goto r
	}
	f = p
s:
	az = m.G1
	if az == 0 {
		goto t
	}
u:
	g = f
b:
	aB = m.G1
	if aB == 0 {
		goto v
	}
w:
	q = g
c:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	r = i
y:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(l == 1) != 0 {
		goto z
	}
A:
	aH = m.G1
	if aH == 0 {
		goto B
	}
C:
	R = r
	w = q
	S = b
D:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	aK = m.G1
	if aK != 0 {
		goto G
	}
	T = 0
H:
	x = T
d:
	aL = m.G1
	if aL == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = Z
	i = ad
	C = aa
	D = ab
	E = ac
	goto g
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = B
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 20
	m.StepsLeft = c
	return 0
h:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	l = ak
	goto i
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	G = 0
	s = G
	t = F
	u = base.B2i32(F == G)
	goto k
l:
	if u != 0 {
		x = s
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = I
	v = I
	n = base.B2i32(t != 2)
	e = H
	goto m
n:
	if n != 0 {
		R = i
		w = v
		S = n
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(J)+44))
	o = ao
	b = J
	goto o
p:
	if o != 0 {
		g = o
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq + 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if ar != 2 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if as == 0 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	at = base.B2i32(K != 1)
	if K == 1 {
		au = 1
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(au)
		q = at
		goto c
	}
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	p = av
	goto q
r:
	N = 1
	m.StepsLeft = c - 1
	ax = Fn2285(m, b, p, N)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == N {
		y = i
		z = p
		A = b
		B = 0
		goto a
	}
	f = ax
	goto s
t:
	switch f&255 - 10 {
	case 0, 3:
	default:
		g = f
		goto b
	}
	aA = 6
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	if f != 0 {
		goto J
	}
	O = 1362
K:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = O
	goto u
J:
	O = 1361
	goto K
v:
	if i != 0 {
		q = g
		goto c
	}
	if g != 0 {
		x = g
		goto d
	}
	goto w
x:
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(P)
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aD - P
	aE = *(*int32)(unsafe.Add(a, uint32(e)+64))
	r = aE
	goto y
z:
	m.StepsLeft = c - 1
	Fn2288(m, r)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aG = m.G1
	if aG == Q {
		y = r
		z = q
		A = b
		B = Q
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 0
	goto C
E:
	m.StepsLeft = c - 1
	Fn2289(m, d)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = R
		z = w
		A = S
		B = 2
		goto a
	}
	goto F
G:
	T = w
	goto H
I:
	m.StepsLeft = c
	return x
}
func Fn2301(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var t, G, H, I, J, K, g, L, N, O, P, d, b, x, y, Q int32
	var R, S, T, U, V, W, e, X, Y, z, u, Z, A, h, i, aa int32
	var ab, j, ac, B, ad, k, ae, f, af, ag, ah, ai, aj, ak, al, am int32
	var C, an, ao, ap, aq, l, ar, as, n, at, au, av, v, aw, ax, ay int32
	var az, aA, D, E, F, aB, aC, w, aD, aE, o, p, q, r, aF, aG int32
	var aH, aI, aJ, aK, s, aL, aM, aN int32
	_, _ = ax, az
	t = 0
	G = m.G1
	if G == 2 {
		goto d
	}
	d = l0
	b = l1
	x = t
	y = t
e:
	Q = m.G1
	if Q == 2 {
		goto f
	}
	e = t
g:
	X = m.G1
	if X == 0 {
		goto h
	}
	u = x
i:
	Z = m.G1
	if Z == 0 {
		goto j
	}
	h = u
	i = y
k:
	aa = m.G1
	if aa == 0 {
		goto l
	}
	j = i
m:
	ac = m.G1
	B = 0
	if base.B2i32(ac == B)|base.B2i32(e == B) != 0 {
		goto n
	}
o:
	k = j
p:
	ae = m.G1
	if ae != 0 {
		goto q
	}
	f = base.B2i32(d == 0)
r:
	af = m.G1
	if af == 0 {
		goto s
	}
t:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
v:
	ao = m.G1
	if ao == 0 {
		goto w
	}
c:
	ap = m.G1
	if ap == 0 {
		goto x
	}
	l = d
y:
	ar = m.G1
	if ar == 0 {
		goto z
	}
	n = l
A:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	v = n
C:
	aw = m.G1
	if aw == 0 {
		goto D
	}
	E = v
E:
	F = E
F:
	aB = m.G1
	if aB == 0 {
		goto G
	}
	w = F
H:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
b:
	m.StepsLeft = c
	return
d:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 16
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = L
	b = P
	x = N
	y = O
	goto e
a:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = r
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = q
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 16
	m.StepsLeft = c
	return
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	e = W
	goto g
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = Y - 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	u = z
	goto i
j:
	if u != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h = A
	i = base.B2i32(A == 0)
	goto k
l:
	if i != 0 {
		k = i
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = ab
	goto m
n:
	m.StepsLeft = c - 1
	m.T0[h].(func(*base.Module, int32))(m, j)
	a = m.M
	c = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		o = d
		p = h
		q = j
		r = 0
		goto a
	}
	goto o
q:
	f = h
	goto r
s:
	if f != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ag) <= uint32(b) {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ah) <= uint32(b) {
		goto K
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(aj)) {
		ak = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = ak
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(d)+552))
	if al == 0 {
		goto c
	}
	goto t
K:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return
u:
	m.StepsLeft = c - 1
	Fn2165(m, d, b)
	a = m.M
	c = m.StepsLeft
	C = 1
	an = m.G1
	if an == C {
		o = d
		p = f
		q = k
		r = C
		goto a
	}
	goto v
w:
	m.StepsLeft = c
	return
x:
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	l = base.B2i32(aq == 0)
	goto y
z:
	if l != 0 {
		F = l
		goto F
	}
	as = *(*int32)(unsafe.Add(a, _consts[26]))
	n = as
	goto A
B:
	m.StepsLeft = c - 1
	au = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	av = m.G1
	if av == 1 {
		o = n
		p = f
		q = k
		r = 2
		goto a
	}
	v = au
	goto C
D:
	ax = 20090600
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ay - v
	az = 20090636
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	D = aA - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = D
	E = D
	goto E
G:
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	w = aC
	goto H
I:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		o = w
		p = f
		q = k
		r = 3
		goto a
	}
	goto b
	goto b
}
func Fn2353(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var o, aC, aD, aE, aF, aG, i, aH, aI, aJ, aK, aL, e, g, Z, aa int32
	var B, aM, aN, aO, aP, aQ, aR, aS, p, aT, q, r, aU, j, aV, ab int32
	var ac, ad, ae, af, s, C, D, aW, ag, aX, E, b, F, t, aY, ah int32
	var G, f, aZ, a0, a1, ai, aj, ak, al, H, I, J, a2, a3, a4, a5 int32
	var a6, a7, am, a8, a9, u, v, ba, bb, bc, bd, be, bf, bg, bh, an int32
	var bi, bj, ao, bk, bl, bm, bn, bo, bp, bq, br, ap, bs, bt, bu, K int32
	var aq, bv, ar, k, l, h, bw, L, bx, by, bz, w, x, bA, N, bB int32
	var O, bC, P, bD, bE, bF, bG, bH, as, bI, bJ, c, y, bK, bL, bM int32
	var bN, bO, bP, bQ, at, bR, bS, z, au, bT, bU, av, A, bV, aw, bW int32
	var Q, R, S, bX, ax, bY, bZ, ay, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var az, b8, b9, ca, T, cb, aA, aB, cc, cd, U, V, W, X, Y, ce int32
	var cf, cg, ch, ci, cj, n, ck, cl, cm int32
	o = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	e = l0
	g = l1
	Z = o
	aa = o
	B = o
j:
	aM = m.G1
	if aM == 2 {
		goto k
	}
	p = o
l:
	aT = m.G1
	if aT == 0 {
		goto m
	}
	q = Z
	r = aa
n:
	aU = m.G1
	if aU == 0 {
		goto o
	}
	s = g
	C = r
	D = B
p:
	aW = m.G1
	ag = 0
	if base.B2i32(aW == ag)|base.B2i32(p == ag) != 0 {
		goto q
	}
r:
	E = s
	b = q
	F = C
	t = D
e:
	aY = m.G1
	if aY == 0 {
		goto s
	}
	G = E
	f = F
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	I = G
	J = f
v:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	ar = I
x:
	k = b
	l = J
	h = ar
a:
	bw = m.G1
	if bw != 0 {
		goto y
	}
	L = base.B2i32(e == 0)
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	w = L
	x = t
B:
	bA = m.G1
	if bA|x == 0 {
		goto C
	}
	O = l
D:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
	aA = O
F:
	aB = aA
G:
	cc = m.G1
	if cc == 0 {
		goto H
	}
f:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = aH
	g = aL
	Z = aI
	aa = aJ
	B = aK
	goto j
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = Y
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = X
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	m.StepsLeft = d
	return 0
k:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	p = aS
	goto l
m:
	q = 19321496
	r = base.B2i32(e == 0)
	goto n
o:
	if r != 0 {
		E = g
		b = q
		F = r
		t = B
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+120))
	aV = base.B2i32(j == 0)
	if j == 0 {
		ae = aV
		goto g
	}
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(e)+144)))
	ac = base.B2i32(uint32(ab) <= uint32(g))
	if uint32(ab) <= uint32(g) {
		ae = ac
		goto g
	}
	ad = g * 40
	E = ad
	b = j + ad
	F = j
	t = ac
	goto e
g:
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = 25
	s = af
	C = j
	D = ae
	goto p
q:
	m.StepsLeft = d - 1
	Fn2242(m, s, 25)
	a = m.M
	d = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		U = s
		V = q
		W = C
		X = D
		Y = 0
		goto b
	}
	goto r
s:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	G = base.B2i32(ah&2 == 0)
	f = ah
	goto t
u:
	if G != 0 {
		goto J
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if a0 == 1 {
		a1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = b
		l = f
		h = a1
		goto a
	}
J:
	if f&16 != 0 {
		goto K
	}
	al = 0
	H = f & 1
	if H != 0 {
		k = b
		l = H
		h = al
		goto a
	}
	I = al
	J = H
	goto v
K:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = base.B2i32(f&1024 == 0)
	if f&1024 == 0 {
		k = b
		l = aj
		h = ai
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	k = ak
	l = aj
	h = ak + ai
	goto a
w:
	a3 = m.G1
	if a3 == 2 {
		goto L
	}
	u = b
	v = 1
M:
	ba = m.G1
	bb = m.G1
	if bb == 2 {
		goto N
	}
	an = 0
O:
	if base.B2i32(ba == 0)|base.B2i32(an == 0) != 0 {
		goto P
	}
	ao = v
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = 1
	bv = m.G1
	if bv == aq {
		U = I
		V = b
		W = J
		X = t
		Y = aq
		goto b
	}
	ar = K
	goto x
L:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(am)))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	u = a8
	v = a9
	goto M
S:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = v
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	K = 0
	goto c
N:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	an = bh
	goto O
P:
	m.StepsLeft = d - 1
	bi = Fn2183(m, u, v)
	a = m.M
	d = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto S
	}
	ao = bi
	goto Q
R:
	if ao != 0 {
		bl = *(*int32)(unsafe.Add(a, uint32(u)+12))
		K = bl
		goto c
	}
	K = 0
	goto c
y:
	L = k
	goto z
A:
	if L != 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	w = bz
	x = by
	goto B
C:
	N = 0
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w)+83)))
	if bB == N {
		aB = N
		goto G
	}
	O = N
	goto D
E:
	P = 0
	bD = m.G1
	if bD == 2 {
		goto T
	}
	c = w
	y = x
U:
	bK = m.G1
	if bK == 2 {
		goto V
	}
	at = P
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	z = P
	au = P
Y:
	bT = m.G1
	if bT == 0 {
		goto Z
	}
	S = y
aa:
	bX = m.G1
	ax = 0
	if base.B2i32(bX == ax)|base.B2i32(at == ax) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	ay = S
ae:
	b0 = m.G1
	if b0 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cb = m.G1
	if cb == 1 {
		U = h
		V = w
		W = O
		X = x
		Y = 2
		goto b
	}
	aA = T
	goto F
T:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 8
	bH = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(as)))
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	c = bI
	y = bJ
	goto U
ag:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(az))) = c
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	T = 0
	goto d
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	at = bQ
	goto W
X:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	z = bS
	au = base.B2i32(y == 3082)
	goto Y
Z:
	if au|z&255 == 0 {
		ay = y
		goto ae
	}
	bU = base.B2i32(z&255 == 0)
	if z&255 == 0 {
		R = bU
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if av != 0 {
		R = av
		goto h
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = A
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(A)
	bV = *(*int32)(unsafe.Add(a, uint32(c)+328))
	aw = bV - 1
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = aw
	if aw == A {
		goto ah
	}
	Q = A
ai:
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(Q)
	R = Q
h:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 7
	S = R
	goto aa
ah:
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(c)+334)))
	Q = bW
	goto ai
ab:
	m.StepsLeft = d - 1
	Fn2242(m, c, 7)
	a = m.M
	d = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ag
	}
	goto ac
ad:
	T = 7
	goto d
af:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	T = ay & b1
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	goto f
I:
	m.StepsLeft = d
	return h
}
func Fn2482(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, N, O, P, Q, R, i, S, T, U, V, c, t, u, q, W int32
	var X, Y, Z, aa, ab, ac, e, ad, v, w, r, f, ae, x, y, z int32
	var af, ag, j, ah, ai, aj, A, ak, d, al, am, B, C, an, D, E int32
	var k, ao, ap, l, aq, ar, F, G, as, at, au, av, aw, H, ax, I int32
	var s, ay, az, aA, J, K, g, aB, L, aC, n, o, aD, aE, aF, aG int32
	var aH, aI, p, aJ, aK, aL int32
	h = 0
	N = m.G1
	if N == 2 {
		goto c
	}
	c = l0
	t = h
	u = h
	q = h
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	e = h
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	r = t
	f = u
h:
	ae = m.G1
	x = 0
	if base.B2i32(ae == x)|base.B2i32(e == x) != 0 {
		goto i
	}
	j = r
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
l:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(e == 1) != 0 {
		goto m
	}
	d = j
n:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto o
	}
	B = base.B2i32(d == 0)
p:
	if B != 0 {
		goto q
	}
	C = 1
r:
	if C != 0 {
		goto s
	}
	G = d
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	s = G
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto w
	}
x:
	aA = m.G1
	if aA == 0 {
		goto y
	}
a:
	aC = m.G1
	if aC == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
c:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = S
	t = V
	u = T
	q = U
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = o
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 16
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto f
g:
	v = m.G0
	w = v - 16
	m.G0 = w
	r = v
	f = w
	goto h
i:
	y = 1
	z = 0
	m.StepsLeft = b - 1
	af = Fn2465(m, c, 16928261, 2, y, z)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == y {
		n = r
		o = z
		goto b
	}
	j = af
	goto j
k:
	if j != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16928261
	goto l
m:
	m.StepsLeft = b - 1
	aj = Fn2195(m, 16819720, f)
	a = m.M
	b = m.StepsLeft
	A = 1
	ak = m.G1
	if ak == A {
		n = j
		o = A
		goto b
	}
	d = aj
	goto n
o:
	B = q
	goto p
q:
	C = al
	goto r
s:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	l = d
C:
	aq = m.G1
	if aq == 0 {
		goto D
	}
	F = l
E:
	G = F
	goto t
B:
	D = 2
	E = 1
	k = 0
	m.StepsLeft = b - 1
	ao = Fn2464(m, c, 16928261, D, E, d, 1375, k, k, k, k, 1353)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == E {
		n = d
		o = D
		goto b
	}
	l = ao
	goto C
D:
	ar = base.B2i32(l != 7)
	if l != 7 {
		goto a
	}
	F = ar
	goto E
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if at != 0 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if au != 0 {
		goto a
	}
	av = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(av)
	aw = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < aw {
		goto F
	}
G:
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(H)
	ax = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = ax + 1
	I = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if I == H {
		goto a
	}
	s = I
	goto v
F:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto G
w:
	m.StepsLeft = b - 1
	Fn2234(m, s, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		n = s
		o = 3
		goto b
	}
	goto x
y:
	J = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 7
	K = *(*int32)(unsafe.Add(a, uint32(J)+164))
	if K == 0 {
		goto a
	}
	g = K
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 7
	aB = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aB + 1
	L = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if L != 0 {
		g = L
		goto H
	}
	goto a
z:
	m.G0 = f + 16
	goto A
}
func Fn2634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, N, O, P, Q, R, d, S, T, U, V, W, X, Y, f, h int32
	var i, o, y, D, z, Z, aa, ab, ac, ad, ae, af, j, ag, E, k int32
	var ah, F, ai, aj, c, ak, al, l, g, am, an, G, ao, n, ap, aq int32
	var p, ar, as, q, at, au, av, A, aw, ax, ay, az, aA, H, I, J int32
	var K, aB, aC, B, aD, aE, aF, r, s, t, u, v, w, aG, aH, aI int32
	var aJ, aK, aL, e, aM, aN, aO int32
	var aP, L, C int64
	_, _ = ax, az
	x = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	f = l0
	h = l1
	i = l2
	o = l3
	y = l4
	D = x
	z = x
	L = 0
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	j = x
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	k = D
	C = L
g:
	ah = m.G1
	F = 0
	if base.B2i32(ah == F)|base.B2i32(j == F) != 0 {
		goto h
	}
	c = z
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	l = o
	g = k
k:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
	n = f
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	p = h
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	q = p
q:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto r
	}
	A = g
s:
	aw = m.G1
	if aw == 0 {
		goto t
	}
	I = q
u:
	J = I
	K = A
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	B = J
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	aF = m.G1
	if aF == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 36
	R = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	W = *(*int32)(unsafe.Add(a, uint32(d)+20))
	X = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int64)(unsafe.Add(a, uint32(d)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = S
	h = Y
	i = T
	o = U
	y = V
	D = W
	z = X
	L = aP
	goto c
a:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = w
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = C
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 36
	m.StepsLeft = b
	return 0
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	j = af
	goto e
f:
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = E
	C = base.I64_extend_i32_s(E)
	goto g
h:
	m.StepsLeft = b - 1
	ai = Fn2174(m, C)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		r = f
		s = h
		t = o
		u = k
		v = z
		w = 0
		goto a
	}
	c = ai
	goto i
j:
	if c == 0 {
		goto B
	}
	if k != 0 {
		goto C
	}
D:
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	l = o & 32639
	g = al
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return 7
C:
	base.MemoryFill(m, c, int32(0), k)
	goto D
l:
	m.StepsLeft = b - 1
	an = m.T0[g].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, h, c, l, y)
	a = m.M
	b = m.StepsLeft
	G = 1
	ao = m.G1
	if ao == G {
		r = f
		s = h
		t = l
		u = g
		v = c
		w = G
		goto a
	}
	n = an
	goto m
n:
	if n != 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[24]))
		p = base.B2i32(aq == 0)
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	m.StepsLeft = b
	return 0
p:
	if p != 0 {
		J = p
		K = g
		goto v
	}
	as = *(*int32)(unsafe.Add(a, _consts[26]))
	q = as
	goto q
r:
	m.StepsLeft = b - 1
	au = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		r = n
		s = q
		t = l
		u = g
		v = c
		w = 2
		goto a
	}
	A = au
	goto s
t:
	ax = 20090600
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ay - A
	az = 20090636
	aA = *(*int32)(unsafe.Add(a, _consts[28]))
	H = aA - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = H
	I = H
	goto u
w:
	aC = *(*int32)(unsafe.Add(a, _consts[25]))
	B = aC
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		r = n
		s = B
		t = l
		u = K
		v = c
		w = 3
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	m.StepsLeft = b
	return n
}
func Fn2669(m *base.Module, l0 int32, l1 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, ae, af, ag, ah, ai, k, aj, ak, al, b, J, u, am, an, ao int32
	var ap, aq, ar, as, K, at, au, l, av, c, aw, ax, ay, L, N, az int32
	var v, aA, w, aB, aC, O, x, n, y, aD, P, z, aE, aF, aG, aH int32
	var aI, o, aJ, aK, aL, e, A, B, aM, aN, aO, aP, aQ, aR, aS, C int32
	var aT, Q, aU, aV, p, aW, aX, aY, aZ, a0, R, a1, S, D, a2, T int32
	var a3, a4, U, V, g, a5, W, a6, X, Y, Z, a7, a8, a9, ba, bb int32
	var bc, q, bd, be, bf, aa, bg, h, bh, bi, E, ab, bj, bk, F, i int32
	var G, bl, bm, ac, j, bn, bo, bp, ad, f, bq, H, br, bs, bt, bu int32
	var bv, bw, bx, by, r, bz, bA, bB int32
	var bC, s, bD, I, bE int64
	t = 0
	ae = m.G1
	if ae == 2 {
		goto g
	}
	b = l0
	s = l1
	J = t
	u = t
h:
	am = m.G1
	if am == 2 {
		goto i
	}
	K = t
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	l = J
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	n = l
	y = u
n:
	aD = m.G1
	P = 0
	if base.B2i32(aD == P)|base.B2i32(K == P) != 0 {
		goto o
	}
	h = y
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	E = n
	ab = h
r:
	bj = m.G1
	if bj == 0 {
		goto s
	}
	i = E
	G = ab
c:
	bl = m.G1
	if bl == 0 {
		goto t
	}
u:
	ac = i
	j = G
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	ad = ac
x:
	f = ad
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
b:
	m.StepsLeft = d
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	bC = *(*int64)(unsafe.Add(a, uint32(k)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	al = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b = aj
	s = bC
	J = ak
	u = al
	goto h
A:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = y
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 20
	m.StepsLeft = d
	return
i:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	K = as
	goto j
k:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(b)+24)))
	l = au
	goto l
m:
	if l != 0 {
		E = l
		ab = u
		goto r
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+332)))
	if uint32(aw) <= 1015 {
		goto B
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if v != 0 {
		goto C
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+356))
	if w != 0 {
		goto D
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+352))
	O = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = O
	x = O
d:
	n = c
	y = x
	goto n
B:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if ax == 0 {
		goto E
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	az = base.B2i32(N == 0)
	if N == 0 {
		x = az
		goto d
	}
	goto b
E:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+348))
	L = ay + 1
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = L
	x = L
	goto d
C:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = aA
	i = c
	G = v
	goto c
D:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = aB
	i = c
	G = w
	goto c
o:
	z = 0
	aE = m.G1
	if aE == 2 {
		goto F
	}
	e = n
	I = 1016
	A = z
	B = z
G:
	aM = m.G1
	if aM == 2 {
		goto H
	}
	C = z
I:
	aT = m.G1
	Q = 0
	if base.B2i32(aT == Q)|base.B2i32(C == Q) != 0 {
		goto J
	}
	p = A
K:
	aW = m.G1
	if aW == 0 {
		goto L
	}
	D = B
M:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(C == 1) != 0 {
		goto N
	}
O:
	a4 = m.G1
	if a4 == 0 {
		goto P
	}
a:
	a6 = m.G1
	if a6 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = m.G1
	if bg == 1 {
		goto A
	}
	h = aa
	goto p
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bD = *(*int64)(unsafe.Add(a, uint32(o)+4))
	e = aJ
	I = bD
	A = aK
	B = aL
	goto G
f:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = Z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = Y
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 20
	aa = 0
	goto e
H:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	C = aS
	goto I
J:
	m.StepsLeft = d - 1
	aU = Fn2174(m, I)
	a = m.M
	d = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		X = A
		Y = B
		Z = 0
		goto f
	}
	p = aU
	goto K
L:
	if p != 0 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+83)))
	if aX != 0 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if aY != 0 {
		goto a
	}
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < a0 {
		goto R
	}
S:
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(R)
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = a1 + 1
	S = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if S == R {
		goto a
	}
	D = S
	goto M
R:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto S
N:
	m.StepsLeft = d - 1
	Fn2234(m, D, 16779118, 0)
	a = m.M
	d = m.StepsLeft
	T = 1
	a3 = m.G1
	if a3 == T {
		X = p
		Y = D
		Z = T
		goto f
	}
	goto O
P:
	U = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 7
	V = *(*int32)(unsafe.Add(a, uint32(U)+164))
	if V == 0 {
		goto a
	}
	g = V
T:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 7
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = a5 + 1
	W = *(*int32)(unsafe.Add(a, uint32(g)+164))
	if W != 0 {
		g = W
		goto T
	}
	goto a
Q:
	aa = p
	goto e
q:
	bi = base.B2i32(h == 0)
	if h == 0 {
		goto b
	}
	ac = bi
	j = h
	goto v
s:
	bk = E - 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bk)
	F = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 16
	if F == 0 {
		goto b
	}
	f = F
	goto y
t:
	bm = *(*int32)(unsafe.Add(a, uint32(i)+344))
	*(*int32)(unsafe.Add(a, uint32(i)+344)) = bm + 1
	goto u
w:
	bo = 62
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(bo)
	bp = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j + 24
	ad = j + 8
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if H != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	goto b
U:
	bE = *(*int64)(unsafe.Add(a, uint32(H)))
	if s <= bE {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	goto V
W:
	br = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	bs = br & 65534
	*(*uint16)(unsafe.Add(a, uint32(b)+26)) = uint16(bs)
	goto X
}
func Fn2918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, J, K, L, N, O, d, P, Q, R, S, T, U, o, p, e int32
	var q, r, x, V, W, X, Y, Z, aa, ab, y, ac, ad, s, t, ae int32
	var z, af, ag, b, ah, u, ai, f, v, aj, ak, A, B, i, al, C int32
	var j, k, l, D, E, am, F, G, H, an, ao, ap, aq, ar, as, at int32
	var g, au, av, aw int32
	var ax, I, w, h int64
	n = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	o = l0
	p = l1
	e = l2
	q = l3
	r = n
	x = n
	I = 0
c:
	V = m.G1
	if V == 2 {
		goto d
	}
	y = n
e:
	ac = m.G1
	if ac == 0 {
		goto f
	}
	t = x
	w = I
g:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(y == z) != 0 {
		goto h
	}
	b = r
i:
	ah = m.G1
	if ah == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 32
	O = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	S = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ax = *(*int64)(unsafe.Add(a, uint32(d)+24))
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = P
	p = U
	e = Q
	q = R
	r = S
	x = T
	I = ax
	goto c
k:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = w
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 32
	m.StepsLeft = c
	return 0
d:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	y = ab
	goto e
f:
	if e != 0 {
		goto l
	}
	s = 0
m:
	t = s
	w = base.I64_extend_i32_u(s + 52)
	goto g
l:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = ad + 1
	goto m
h:
	m.StepsLeft = c - 1
	af = Fn2190(m, o, w)
	a = m.M
	c = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		goto k
	}
	b = af
	goto i
j:
	if b != 0 {
		goto n
	}
o:
	m.StepsLeft = c
	return b
n:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ai = 65535
	*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(ai)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if t == u {
		goto a
	}
	f = b + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if v != 0 {
		goto p
	}
	A = u
q:
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(A+f))) = uint8(B)
	if q == B {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	al = int32(*(*int8)(unsafe.Add(a, uint32(i)+uint32(_consts[29]))))
	if 0 <= al {
		goto a
	}
	if i == 34 {
		goto r
	}
	C = 67108864
s:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if i == 91 {
		goto t
	}
	j = i
u:
	k = 1
	l = f
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k+f))))
	if D == j {
		goto w
	}
	F = D
	G = k
x:
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(F)
	H = 1
	k = G + H
	l = l + H
	goto v
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	goto o
p:
	if v != 0 {
		goto y
	}
z:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = ak
	goto q
y:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, f, aj, v)
	goto z
r:
	C = 67108992
	goto s
t:
	j = 93
	goto u
A:
	an = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(an)
	goto a
w:
	E = k + 1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	if j != am {
		goto A
	}
	F = j
	G = E
	goto x
}
func Fn2935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aH, aI, aJ, aK, aL, f, aM, aN, aO, aP, aQ, aR, aS, aT, i int32
	var x, y, P, Q, aj, ak, z, aU, aV, aW, aX, aY, aZ, a0, n, a1 int32
	var al, am, A, o, a2, a3, B, a4, an, R, a5, a6, a7, a8, a9, S int32
	var ba, bb, bc, C, p, T, bd, be, bf, bg, bh, bi, bj, U, bk, ao int32
	var bl, bm, d, bn, bo, ap, bp, bq, br, bs, aq, ar, bt, bu, bv, bw int32
	var bx, by, V, bz, bA, bB, W, bC, X, bD, j, bE, as, bF, Y, q int32
	var bG, bH, r, bI, D, bJ, bK, bL, bM, bN, s, bO, bP, bQ, bR, e int32
	var c, t, at, bS, bT, bU, bV, bW, bX, bY, E, bZ, au, b0, g, av int32
	var b1, b2, b3, b4, b5, aw, b6, b7, k, b8, ax, b9, ay, ca, cb, cc int32
	var F, az, cd, ce, cf, Z, aa, cg, aA, u, ch, aB, ab, ac, ad, ae int32
	var ci, cj, ck, cl, cm, cn, v, co, cp, cq, af, aC, cr, ag, cs, G int32
	var H, ct, ah, aD, l, I, J, cu, cv, cw, cx, cy, cz, aE, cA, cB int32
	var K, L, N, O, cC, cD, cE, cF, cG, cH, h, cI, cJ, cK int32
	var cL, aF, ai, aG, cM int64
	w = 0
	aH = m.G1
	if aH == 2 {
		goto k
	}
	i = l0
	x = l1
	y = l2
	P = l3
	Q = l4
	aj = w
	ak = w
	z = w
l:
	aU = m.G1
	if aU == 2 {
		goto m
	}
	n = w
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	A = aj
	o = ak
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	B = x
r:
	a4 = m.G1
	an = 0
	if base.B2i32(a4 == an)|base.B2i32(n == an) != 0 {
		goto s
	}
	X = B
t:
	bD = m.G1
	if bD == 0 {
		l = X
		I = A
		J = z
		goto g
	}
	j = X
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	Y = A
	q = z
w:
	bG = m.G1
	if bG == 0 {
		goto x
	}
	r = Y
y:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ag = j
A:
	cs = m.G1
	if cs == 0 {
		l = ag
		I = r
		J = q
		goto g
	}
	G = ag
	H = r
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	aD = H
D:
	l = G
	I = aD
	J = q
g:
	cu = m.G1
	if cu == 0 {
		goto E
	}
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
b:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 32
	aL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = aM
	x = aT
	y = aN
	P = aO
	Q = aP
	aj = aQ
	ak = aR
	z = aS
	goto l
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = O
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = N
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 32
	m.StepsLeft = b
	return 0
m:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	n = a0
	goto n
o:
	al = m.G0
	am = al - 16
	m.G0 = am
	A = al
	o = am
	goto p
q:
	if x != 0 {
		j = x
		goto u
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	B = a3
	goto r
s:
	R = 0
	a5 = m.G1
	if a5 == 2 {
		goto K
	}
	C = B
	p = R
	T = R
L:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	U = R
N:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(U == ao) != 0 {
		goto O
	}
	d = T
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
R:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(U == 1) != 0 {
		goto S
	}
T:
	bq = m.G1
	if bq == 0 {
		goto U
	}
V:
	br = m.G1
	if br == 0 {
		goto W
	}
h:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bC = m.G1
	if bC == 1 {
		K = B
		L = A
		N = z
		O = 0
		goto a
	}
	X = W
	goto t
K:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(S)))
	bb = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(S)+4))
	C = ba
	p = bc
	T = bb
	goto L
i:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ar
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aq
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	W = 0
	goto c
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	U = bj
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn2190(m, C, 72)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		aq = T
		ar = 0
		goto i
	}
	d = bl
	goto P
Q:
	if d != 0 {
		goto V
	}
	if p == 0 {
		goto h
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn2166(m, C, p)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bp = m.G1
	if bp == ap {
		aq = d
		ar = ap
		goto i
	}
	goto T
U:
	W = d
	goto c
W:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	goto h
X:
	W = d
	goto c
v:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Y = as
	q = base.B2i32(as < bF)
	goto w
x:
	if q != 0 {
		G = j
		H = Y
		goto B
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	r = bH
	goto y
z:
	D = 0
	bJ = m.G1
	if bJ == 2 {
		goto Y
	}
	e = r
	c = j
	t = D
	at = D
	aF = 0
Z:
	bS = m.G1
	if bS == 2 {
		goto aa
	}
	E = D
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	g = at
	av = D
ad:
	b1 = m.G1
	if b1 == 0 {
		goto ae
	}
	ai = aF
af:
	b5 = m.G1
	aw = 0
	if base.B2i32(b5 == aw)|base.B2i32(E == aw) != 0 {
		goto ag
	}
	k = g
ah:
	b8 = m.G1
	if k != 0 {
		goto ai
	}
	ax = 1
aj:
	if ax == 0 {
		u = k
		goto ak
	}
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(E == 1) != 0 {
		goto al
	}
am:
	cb = m.G1
	cc = m.G1
	if cc != 0 {
		goto an
	}
	F = base.B2i32(t == 0)
ao:
	if F != 0 {
		goto ap
	}
	az = 1
aq:
	if az != 0 {
		goto ar
	}
as:
	cf = m.G1
	if cf == 0 {
		goto at
	}
	Z = F
	aa = k
j:
	cg = m.G1
	if cg != 0 {
		goto au
	}
	aA = Z
av:
	u = aA
ak:
	ch = m.G1
	if ch == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	cr = m.G1
	if cr == aC {
		K = j
		L = r
		N = q
		O = aC
		goto a
	}
	ag = af
	goto A
Y:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cL = *(*int64)(unsafe.Add(a, uint32(s)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bO
	c = bR
	t = bP
	at = bQ
	aF = cL
	goto Z
e:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ae
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ad
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ai
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 24
	af = 0
	goto d
aa:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	E = bY
	goto ab
ac:
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = au << 1
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+380))
	g = au<<5 | 8
	av = base.B2i32(uint32(b0) <= uint32(c))
	goto ad
ae:
	if av != 0 {
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(b2) <= uint32(c) {
		goto ax
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+376))
	if uint32(c) < uint32(b3) {
		goto f
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	if uint32(g) <= uint32(b4) {
		Z = c
		aa = g
		goto j
	}
f:
	ai = base.I64_extend_i32_u(g)
	goto af
ax:
	if 129 <= uint32(g) {
		goto f
	}
	Z = c
	aa = g
	goto j
ag:
	m.StepsLeft = b - 1
	b6 = Fn2191(m, e, c, ai)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ac = c
		ad = g
		ae = 0
		goto e
	}
	k = b6
	goto ah
ai:
	ax = b8
	goto aj
al:
	m.StepsLeft = b - 1
	Fn2411(m, e, c)
	a = m.M
	b = m.StepsLeft
	ay = 1
	ca = m.G1
	if ca == ay {
		ac = c
		ad = k
		ae = ay
		goto e
	}
	goto am
an:
	F = c
	goto ao
ap:
	az = cb
	goto aq
ar:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(E == 2) != 0 {
		goto ay
	}
az:
	goto as
ay:
	m.StepsLeft = b - 1
	Fn2166(m, e, t)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		ac = F
		ad = k
		ae = 2
		goto e
	}
	goto az
at:
	af = 0
	goto d
au:
	aA = aa
	goto av
aw:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aB + 1
	ab = u + aB<<4
	*(*int32)(unsafe.Add(a, uint32(ab+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ab+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ab+8))) = t
	af = u
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(G))) = H + 1
	ah = H<<4 + G
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(ah+8))) = aG
	*(*int64)(unsafe.Add(a, uint32(ah+16))) = aG
	aD = ah
	goto D
E:
	if base.B2i32(P == 0)&base.B2i32(Q == -1) != 0 {
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(i)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(cv)+201)))
	if cw != 0 {
		goto b
	}
	cM = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_rotl(cM, int64(32))
	goto F
G:
	m.StepsLeft = b - 1
	Fn2234(m, i, 16982236, o)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		K = l
		L = I
		N = J
		O = 2
		goto a
	}
	goto b
H:
	aE = 1
	m.StepsLeft = b - 1
	Fn2900(m, i, l, y, aE)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aE {
		K = l
		L = I
		N = J
		O = 3
		goto a
	}
	goto I
J:
	m.G0 = o + 16
	m.StepsLeft = b
	return l
}
func Fn3138(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, P, Q, R, S, T, f, U, V, W, X, Y, Z, c, d, s int32
	var A, B, z, aa, ab, ac, ad, ae, af, ag, g, ah, ai, C, aj, t int32
	var e, ak, al, u, am, v, an, D, ao, ap, E, aq, F, ar, w, as int32
	var at, G, au, H, av, j, I, aw, J, x, k, ax, K, ay, az, L int32
	var y, l, h, aA, aB, aC, N, O, aD, aE, aF, aG, aH, aI, n, o int32
	var p, q, aJ, aK, aL, aM, aN, aO, i, aP, aQ, aR int32
	r = 0
	P = m.G1
	if P == 2 {
		goto e
	}
	c = l0
	d = l1
	s = l2
	A = r
	B = r
	z = r
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = r
h:
	ah = m.G1
	if ah == 0 {
		goto i
	}
	t = A
	e = B
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	u = t
l:
	am = m.G1
	if am == 0 {
		goto m
	}
	v = u
n:
	an = m.G1
	D = 0
	if base.B2i32(an == D)|base.B2i32(g == D) != 0 {
		goto o
	}
	E = v
p:
	aq = m.G1
	if aq == 0 {
		goto q
	}
	w = E
c:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	H = c
s:
	av = m.G1
	if av == 0 {
		goto b
	}
	j = H
	I = w
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	x = j
	k = I
d:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	L = d
w:
	y = x
	l = k
	h = L
x:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto y
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l)+83)))
	N = aC
z:
	if N != 0 {
		goto A
	}
	O = 1
B:
	if O != 0 {
		goto C
	}
D:
	aF = m.G1
	if aF|h == 0 {
		goto b
	}
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
b:
	aI = m.G1
	if aI == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = U
	d = Z
	s = V
	A = W
	B = X
	z = Y
	goto f
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = q
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = z
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto h
i:
	ai = m.G0
	C = ai - 32
	m.G0 = C
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	t = base.B2i32(aj&128 == 0)
	e = C
	goto j
k:
	if t != 0 {
		j = c
		I = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1367
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1368
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	al = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+24)) = uint16(al)
	u = base.B2i32(d == 0)
	goto l
m:
	if u != 0 {
		w = u
		goto c
	}
	v = e + 4
	goto n
o:
	m.StepsLeft = b - 1
	ao = Fn2389(m, v, d)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		n = c
		o = d
		p = v
		q = 0
		goto a
	}
	E = ao
	goto p
q:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if F != 0 {
		w = F
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	x = c
	k = ar
	goto d
r:
	m.StepsLeft = b - 1
	at = Fn3197(m, c, d, s)
	a = m.M
	b = m.StepsLeft
	G = 1
	au = m.G1
	if au == G {
		n = c
		o = d
		p = w
		q = G
		goto a
	}
	H = at
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if d != 0 {
		x = j
		k = J
		goto d
	}
	y = j
	l = J
	h = 0
	goto x
v:
	K = 0
	m.StepsLeft = b - 1
	ay = Fn2993(m, k, d, K, K)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		n = x
		o = d
		p = k
		q = 2
		goto a
	}
	L = ay
	goto w
y:
	N = z
	goto z
A:
	O = aA
	goto B
C:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	goto D
H:
	m.StepsLeft = b - 1
	Fn2970(m, y, h, s)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		n = y
		o = h
		p = l
		q = 3
		goto a
	}
	goto I
E:
	m.StepsLeft = b - 1
	Fn2166(m, l, h)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		n = y
		o = h
		p = l
		q = 4
		goto a
	}
	goto b
F:
	m.G0 = e + 32
	goto G
}
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, ap, aq, ar int32
	var i, c, D, E, F, G, H, I, J, as, at, au, av, aw, ax, ay int32
	var K, az, aA, aB, v, w, aC, L, aD, N, aE, O, P, aF, Q, n int32
	var R, x, f, j, h, S, T, y, aG, U, o, k, aH, V, W, aI int32
	var X, Y, Z, aJ, aK, aa, ab, aL, aM, p, z, q, A, aN, ac, B int32
	var aO, aP, C, aQ, r, s, t, u, aR, ad, l, aS, aT, aU, aV, aW int32
	var aX, aY, e, aZ, a0, a1 int32
	g = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	i = l0
	c = l1
	D = l2
	E = g
	F = g
	G = g
	H = g
	I = g
	J = g
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	K = g
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	v = E
	w = G
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	Q = v
	n = w
	R = I
	x = J
j:
	f = i
	j = D
	h = Q
	S = F
	T = H
	y = R
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto l
	}
	o = S
	k = T
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	p = f
	z = j
	q = h
	A = o
o:
	aN = m.G1
	ac = 0
	if base.B2i32(aN == ac)|base.B2i32(K == ac) != 0 {
		goto p
	}
	C = p
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	r = C
	s = z
	t = q
	u = A
b:
	aR = m.G1
	if aR == 0 {
		goto s
	}
t:
	l = n
a:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 36
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aj
	c = ar
	D = ak
	E = al
	F = am
	G = an
	H = ao
	I = ap
	J = aq
	goto d
v:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = B
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 36
	m.StepsLeft = b
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	K = ay
	goto f
g:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	v = aB
	w = 1
	goto h
i:
	if v != 0 {
		l = w
		goto a
	}
	L = 0
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aD != 168 {
		l = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if N&(aE|32) != 0 {
		l = L
		goto a
	}
	O = 1
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if P <= 0 {
		l = O
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+24))
	Q = aF
	n = O
	R = P
	x = N
	goto j
l:
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	o = base.B2i32(U == c)
	k = U
	goto m
n:
	if o != 0 {
		r = f
		s = j
		t = h
		u = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+28))
	W = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = base.B2i32(V != W)
	if V != W {
		r = f
		s = j
		t = h
		u = aI
		goto b
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(k)+32)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(c)+32)))
	Z = base.B2i32(X != Y)
	if X != Y {
		r = f
		s = j
		t = h
		u = Z
		goto b
	}
	if j != 0 {
		goto w
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x&-8388641 | 32
	aK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aK + 1
	aa = h + 4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ab == 0 {
		goto y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	p = aM
	z = aa
	q = ab
	A = Z
	goto o
w:
	m.StepsLeft = b - 1
	aJ = Fn3102(m, k)
	a = m.M
	b = m.StepsLeft
	if aJ < 66 {
		l = n
		goto a
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	m.StepsLeft = b
	return 1
p:
	B = 0
	m.StepsLeft = b - 1
	aO = Fn2993(m, p, q, B, B)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto v
	}
	C = aO
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	m.StepsLeft = b
	return 1
s:
	ad = y - 1
	if ad != 0 {
		f = r
		j = s
		h = t + 8
		S = u
		T = k
		y = ad
		goto k
	}
	goto t
u:
	m.StepsLeft = b
	return l
}
func Fn3418(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, am, an, ao, ap, v, aq, ar, as, h, H, y, at, au, av, aw int32
	var ax, ay, az, i, aA, e, z, aB, aC, I, l, aD, aE, aF, aG, J int32
	var aH, j, n, aI, aJ, K, L, N, aK, aL, O, aM, f, aN, aO, P int32
	var aP, g, aQ, Q, aR, R, aS, aT, aU, aV, aW, S, aX, aY, k, A int32
	var aZ, a0, a1, a2, a3, a4, a5, B, a6, a7, T, a8, o, U, V, a9 int32
	var W, ba, bb, bc, bd, be, C, bf, X, bg, c, D, bh, bi, bj, bk int32
	var Y, bl, Z, E, bm, aa, bn, bo, ab, ac, p, bp, ad, ae, af, ag int32
	var bq, br, bs, bt, bu, bv, ah, bw, bx, by, bz, bA, bB, q, bC, bD int32
	var bE, bF, r, s, t, u, bG, bH, bI, bJ, bK, bL, w, bM, bN, bO int32
	var bP, ai, bQ, aj, bR, d, ak, F, bS, x int64
	var G float64
	_ = aG
	al = m.G1
	if al == 2 {
		goto f
	}
	h = l0
	H = l1
	y = l2
	ai = 0
g:
	at = m.G1
	if at == 2 {
		goto h
	}
	i = 0
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	j = H
	n = y
	x = ai
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
m:
	aJ = m.G1
	K = 0
	if base.B2i32(aJ == K)|base.B2i32(i == K) != 0 {
		goto n
	}
	O = h
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	f = O
q:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	g = n
s:
	aQ = m.G1
	if g != 0 {
		goto t
	}
	Q = 1
u:
	if Q != 0 {
		goto v
	}
w:
	bB = m.G1
	if bB != 0 {
		goto x
	}
	q = base.I32_wrap_i64(x)
y:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 3) != 0 {
		goto z
	}
A:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
d:
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	ar = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(v)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)+4))
	h = aq
	H = as
	y = ar
	ai = bP
	goto g
c:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = u
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(w)+12)) = x
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 20
	m.StepsLeft = b
	return
h:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	i = az
	goto i
j:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	if z&36 != 0 {
		goto C
	}
	if z&8 != 0 {
		goto D
	}
	aj = 0
	if z&18 == 0 {
		d = aj
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aB == 0 {
		d = aj
		goto a
	}
	aC = m.G0
	I = 16
	l = aC - I
	m.G0 = l
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	m.StepsLeft = b - 1
	aG = Fn2383(m, aD, l+8, aE, aF)
	a = m.M
	b = m.StepsLeft
	bR = *(*int64)(unsafe.Add(a, uint32(l)+8))
	m.G0 = l + I
	d = bR
a:
	ak = 1
	if d <= ak {
		goto E
	}
	F = d
F:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bS = int64(*(*int32)(unsafe.Add(a, uint32(aH)+128)))
	j = base.B2i32(F <= bS)
	n = J
	x = F
	goto k
C:
	bQ = *(*int64)(unsafe.Add(a, uint32(e)))
	d = bQ
	goto a
D:
	G = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(G, float64(-9.223372036854775e+18)) != 0 {
		goto G
	}
	if base.F64_gt(G, float64(9.223372036854775e+18)) != 0 {
		goto H
	}
	d = base.I64_trunc_sat_f64_s(G)
	goto a
G:
	d = int64(-9223372036854775807 - 1)
	goto a
H:
	d = 9223372036854775807
	goto a
E:
	F = ak
	goto F
l:
	if j != 0 {
		f = h
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 18
	goto m
n:
	L = 1
	N = 0
	m.StepsLeft = b - 1
	aK = Fn2238(m, n, 16863410, -1, L, N)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == L {
		r = h
		s = j
		t = n
		u = N
		goto c
	}
	O = aK
	goto o
p:
	m.StepsLeft = b
	return
r:
	m.StepsLeft = b - 1
	aO = Fn2174(m, x)
	a = m.M
	b = m.StepsLeft
	P = 1
	aP = m.G1
	if aP == P {
		r = f
		s = j
		t = n
		u = P
		goto c
	}
	g = aO
	goto s
t:
	Q = aQ
	goto u
v:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	goto w
I:
	R = 0
	aS = m.G1
	if aS == 2 {
		goto L
	}
	k = f
	A = R
M:
	aZ = m.G1
	if aZ == 2 {
		goto N
	}
	B = R
O:
	a6 = m.G1
	a7 = m.G1
	if a7 != 0 {
		goto P
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	o = T
	U = base.B2i32(a8&144 == 0)
Q:
	if U != 0 {
		goto R
	}
	V = 1
S:
	if V != 0 {
		goto T
	}
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
W:
	C = o
X:
	bf = m.G1
	if bf == 0 {
		goto Y
	}
	c = k
	D = C
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	E = D
ab:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(B == 1) != 0 {
		goto ac
	}
ad:
	bo = m.G1
	if bo == 0 {
		goto ae
	}
b:
	bz = m.G1
	if bz == 1 {
		r = f
		s = j
		t = g
		u = 2
		goto c
	}
	goto J
L:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 8
	aW = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = aX
	A = aY
	goto M
e:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ag
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto b
N:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	B = a5
	goto O
P:
	o = A
	U = A
	goto Q
R:
	V = a6
	goto S
T:
	a9 = m.G1
	W = 0
	if base.B2i32(a9 == W)|base.B2i32(B == W) != 0 {
		goto af
	}
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	goto U
af:
	m.StepsLeft = b - 1
	Fn2239(m, o)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ae = k
		af = o
		ag = 0
		goto e
	}
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	C = bc
	goto X
V:
	be = 1
	*(*uint16)(unsafe.Add(a, uint32(o)+16)) = uint16(be)
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 7
	X = *(*int32)(unsafe.Add(a, uint32(C)+20))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(X)+83)))
	c = X
	D = bg
	goto Z
aa:
	if D != 0 {
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bi != 0 {
		goto b
	}
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(bj)
	bk = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bk {
		goto ai
	}
aj:
	Y = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(Y)
	bl = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bl + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if Z == Y {
		goto b
	}
	E = Z
	goto ab
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aj
ac:
	m.StepsLeft = b - 1
	Fn2234(m, E, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bn = m.G1
	if bn == aa {
		ae = c
		af = E
		ag = aa
		goto e
	}
	goto ad
ae:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = 7
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+164))
	if ac == 0 {
		goto b
	}
	p = ac
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 7
	bp = *(*int32)(unsafe.Add(a, uint32(p)+40))
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = bp + 1
	ad = *(*int32)(unsafe.Add(a, uint32(p)+164))
	if ad != 0 {
		p = ad
		goto ak
	}
	goto b
K:
	m.StepsLeft = b
	return
x:
	q = j
	goto y
z:
	m.StepsLeft = b - 1
	Fn2197(m, q, g)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = f
		s = q
		t = g
		u = 3
		goto c
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn2323(m, f, g, q, 0, 1353)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		r = f
		s = q
		t = g
		u = 4
		goto c
	}
	goto d
	goto d
}
func Fn3443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ah, ai, aj, ak, al, c, am, an, ao, ap, n, G, h, H, aq int32
	var ar, as, at, au, av, aw, o, ax, I, i, p, ay, az, J, K, aA int32
	var aB, aC, L, v, aD, aE, w, aF, N, O, j, d, q, aG, aH, P int32
	var aI, aJ, aK, Q, aL, k, R, S, aM, T, aN, aO, aP, aQ, aR, U int32
	var aS, e, aT, aU, aV, aW, aX, aY, aZ, V, a0, a1, a2, W, X, x int32
	var a3, Y, a4, a5, a6, a7, a8, a9, ba, bb, bc, Z, bd, be, bf, bg int32
	var bh, bi, bj, y, z, A, B, bk, bl, bm, bn, bo, bp, f, bq, br int32
	var bs int32
	var bt, aa, ab, r, ac, l, ad, s, ae, t, bu, C, D int64
	var bv, u, bw, bx, af, g, ag, E float64
	F = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	n = l0
	G = l1
	h = l2
	H = F
	aa = 0
	u = float64(0)
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	o = F
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	i = G
	p = H
	r = aa
j:
	ay = m.G1
	if ay|p == 0 {
		goto k
	}
	az = m.G1
	J = 0
	if base.B2i32(az == J)|base.B2i32(o == J) != 0 {
		goto l
	}
m:
	aB = m.G1
	if aB != 0 {
		goto n
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	L = aC & 63
o:
	l = r
	v = L
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	w = v
r:
	aF = m.G1
	if aF == 0 {
		goto s
	}
	j = w
	d = h
	q = p
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
v:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	af = u
x:
	s = l
	g = af
a:
	aJ = m.G1
	aK = m.G1
	if aK != 0 {
		goto y
	}
	ag = float64(0)
	if base.F64_lt(g, ag) != 0 {
		goto z
	}
	ae = base.I64_extend_i32_u(base.F64_gt(g, ag))
A:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+17)))
	k = Q
	t = ae
	R = base.B2i32(aL&144 == 0)
B:
	if R != 0 {
		goto C
	}
	S = 1
D:
	if S != 0 {
		goto E
	}
F:
	bi = m.G1
	if bi == 0 {
		goto G
	}
c:
	m.StepsLeft = b
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 32
	al = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(c)+12))
	bv = *(*float64)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+28))
	n = am
	G = an
	h = ao
	H = ap
	aa = bt
	u = bv
	goto f
b:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = B
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = D
	*(*float64)(unsafe.Add(a, uint32(f)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 32
	m.StepsLeft = b
	return
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	o = aw
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	ab = int64(*(*uint16)(unsafe.Add(a, uint32(I)+16)))
	i = I
	p = base.B2i32(int64(1)<<(uint(ab)%64)&1125899907104772 != 0)
	r = ab
	goto j
k:
	ac = r & 63
	l = ac
	v = base.I32_wrap_i64(ac)
	goto p
l:
	K = 0
	m.StepsLeft = b - 1
	Fn2381(m, i, K)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		y = i
		z = h
		A = p
		D = r
		E = u
		B = K
		goto b
	}
	goto m
n:
	L = i
	goto o
q:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))))
	w = base.B2i32(uint32((aE-3)&255) < 254)
	goto r
s:
	if w != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N)+16)))
	j = O
	d = N
	q = base.B2i32(O&8 == 0)
	goto t
u:
	if q == 0 {
		goto H
	}
	if j&36 != 0 {
		goto I
	}
	if j&18 == 0 {
		s = l
		g = float64(0)
		goto a
	}
	goto v
H:
	bw = *(*float64)(unsafe.Add(a, uint32(d)))
	s = l
	g = bw
	goto a
I:
	ad = *(*int64)(unsafe.Add(a, uint32(d)))
	s = ad
	g = base.F64_convert_i64_s(ad)
	goto a
w:
	m.StepsLeft = b - 1
	bx = Fn2182(m, d)
	a = m.M
	b = m.StepsLeft
	P = 1
	aI = m.G1
	if aI == P {
		y = j
		z = d
		A = q
		D = l
		E = u
		B = P
		goto b
	}
	af = bx
	goto x
y:
	k = d
	t = s
	R = n
	goto B
z:
	ae = -1
	goto A
C:
	S = aJ
	goto D
E:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(o == 2) != 0 {
		goto J
	}
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
	goto F
J:
	T = 0
	aN = m.G1
	if aN == 2 {
		goto M
	}
	e = k
	C = t
N:
	aT = m.G1
	if aT == 2 {
		goto O
	}
	V = T
P:
	a0 = m.G1
	a1 = m.G1
	if a1 != 0 {
		goto Q
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+17)))
	W = base.B2i32(a2&144 == 0)
R:
	if W != 0 {
		goto S
	}
	X = 1
T:
	x = 0
	a3 = m.G1
	if base.B2i32(a3 == x)|base.B2i32(V == x) != 0 {
		goto U
	}
	Y = x
V:
	if Y != 0 {
		goto W
	}
X:
	a5 = m.G1
	if a5 == 0 {
		goto Y
	}
d:
	bg = m.G1
	if bg == 1 {
		y = j
		z = k
		A = q
		D = t
		E = g
		B = 2
		goto b
	}
	goto K
M:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 12
	aR = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	bu = *(*int64)(unsafe.Add(a, uint32(U)+4))
	e = aS
	C = bu
	goto N
Z:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = e
	*(*int64)(unsafe.Add(a, uint32(Z)+4)) = C
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 12
	goto d
O:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	V = aZ
	goto P
Q:
	W = T
	goto R
S:
	X = a0
	goto T
U:
	Y = X
	goto V
W:
	m.StepsLeft = b - 1
	Fn2239(m, e)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto Z
	}
	goto X
Y:
	a6 = 4
	*(*uint16)(unsafe.Add(a, uint32(e)+16)) = uint16(a6)
	*(*int64)(unsafe.Add(a, uint32(e))) = C
	goto d
L:
	m.StepsLeft = b
	return
G:
	bj = 4
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(bj)
	*(*int64)(unsafe.Add(a, uint32(k))) = t
	goto c
}
func Fn3687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, G, H, I, J, K, g, L, N, O, P, o, d, p, x, Q int32
	var R, S, T, U, V, W, k, X, Y, Z, aa, l, c, ab, ac, h int32
	var ad, y, ae, z, A, af, ag, ah, ai, e, aj, q, ak, al, am, an int32
	var B, ao, ap, i, aq, C, ar, r, as, at, au, D, n, av, aw, ax int32
	var s, t, E, ay, az, aA, u, v, aB, aC, aD, aE, aF, aG, j, aH int32
	var aI, aJ int32
	var aK, f, F, aL int64
	w = 0
	G = m.G1
	if G == 2 {
		goto e
	}
	o = l0
	d = l1
	p = l2
	f = l3
	x = w
f:
	Q = m.G1
	if Q == 2 {
		goto g
	}
	k = w
h:
	X = m.G1
	if X == 0 {
		goto i
	}
	l = p
	c = x
j:
	ab = m.G1
	if ab == 0 {
		goto k
	}
	h = l
l:
	ad = m.G1
	if h != 0 {
		goto m
	}
	y = 1
n:
	if y != 0 {
		goto o
	}
p:
	ah = m.G1
	if ah == 0 {
		goto q
	}
	e = h
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = m.G1
	if base.B2i32(aj == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
s:
	al = m.G1
	if al == 0 {
		goto t
	}
u:
	i = e
a:
	aq = m.G1
	if aq == 0 {
		goto v
	}
	r = i
w:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
	D = r
y:
	n = D
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 24
	K = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(g)+12))
	O = *(*int32)(unsafe.Add(a, uint32(g)+20))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = L
	d = P
	p = N
	f = aK
	x = O
	goto f
c:
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = v
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + 4
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 24
	m.StepsLeft = b
	return 0
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	k = W
	goto h
i:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	l = base.B2i32(p == 0)
	c = aa
	goto j
k:
	if l != 0 {
		r = l
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = ac
	goto l
m:
	y = ad
	goto n
o:
	ae = m.G1
	z = 0
	if base.B2i32(ae == z)|base.B2i32(k == z) != 0 {
		goto B
	}
C:
	ag = m.G1
	if ag == 0 {
		i = h
		goto a
	}
	goto p
B:
	A = 1
	m.StepsLeft = b - 1
	Fn3692(m, c, A, f)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == A {
		u = h
		v = 0
		goto c
	}
	goto C
q:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = ai
	goto b
r:
	q = 1
	m.StepsLeft = b - 1
	Fn3693(m, e, c, q, f)
	a = m.M
	b = m.StepsLeft
	ak = m.G1
	if ak == q {
		u = e
		v = q
		goto c
	}
	goto s
t:
	am = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if am != 0 {
		i = e
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if an != 0 {
		i = e
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao)+4)))
	F = *(*int64)(unsafe.Add(a, uint32(c+ap*104)+168))
	if base.B2i32(B == 0)&base.B2i32(f <= F) != 0 {
		i = e
		goto a
	}
	if B == 0 {
		goto b
	}
	if f < F {
		goto b
	}
	goto u
v:
	C = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+44))
	*(*int32)(unsafe.Add(a, uint32(C)+44)) = 0
	n = ar
	goto z
x:
	m.StepsLeft = b - 1
	at = Fn3694(m, c)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		u = r
		v = 2
		goto c
	}
	D = at
	goto y
A:
	if n != 0 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if aw != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+32))
	s = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	t = *(*int32)(unsafe.Add(a, uint32(s)+36))
	E = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	if az == 0 {
		goto D
	}
E:
	aL = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = base.B2i32(E == 0)
	m.StepsLeft = b
	return n
d:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	m.StepsLeft = b
	return n
D:
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aA
	goto E
}
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, L, N, O, P, Q, g, R, S, T, U, V, W, d, n, x int32
	var y, z, A, X, Y, Z, aa, ab, ac, ad, k, ae, E, af, ag, e int32
	var ah, F, ai, B, G, aj, C, ak, o, f, h, l, al, am, H, an int32
	var c, ao, ap, aq, I, p, ar, as, at, au, av, J, D, aw, ax, ay int32
	var K, q, r, s, t, u, v, w, az, aA, aB, aC, aD, aE, i, aF int32
	var aG, aH int32
	j = 0
	L = m.G1
	if L == 2 {
		goto b
	}
	d = l0
	n = l1
	x = j
	y = j
	z = j
	A = j
c:
	X = m.G1
	if X == 2 {
		goto d
	}
	k = j
e:
	ae = m.G1
	E = 0
	if base.B2i32(ae == E)|base.B2i32(k == E) != 0 {
		goto f
	}
	e = x
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	o = n
	f = y
	h = z
	l = A
i:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(k == 1) != 0 {
		goto j
	}
	c = o
k:
	ao = m.G1
	if ao == 0 {
		goto l
	}
	p = d
m:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(k == 2) != 0 {
		goto n
	}
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	D = p
q:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(k == 3) != 0 {
		goto r
	}
s:
	ay = m.G1
	if ay == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P - 24
	Q = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(g)+16))
	V = *(*int32)(unsafe.Add(a, uint32(g)+20))
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = R
	n = W
	x = S
	y = T
	z = U
	A = V
	goto c
a:
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = w
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 4
	aE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 24
	m.StepsLeft = b
	return 0
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	k = ad
	goto e
f:
	m.StepsLeft = b - 1
	af = Fn7537(m, n, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	ag = m.G1
	if ag == 1 {
		q = d
		r = n
		s = x
		t = y
		u = z
		v = A
		w = 0
		goto a
	}
	e = af
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&8192 != 0 {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = ai
v:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G&8192 != 0 {
		goto w
	}
	aj = *(*int32)(unsafe.Add(a, uint32(e+12)))
	C = aj
x:
	ak = *(*int32)(unsafe.Add(a, _consts[21]))
	o = ak
	f = B + C
	h = B
	l = C
	goto i
u:
	B = int32(uint32(F)>>15) & 127
	goto v
w:
	C = int32(uint32(G)>>15) & 127
	goto x
j:
	m.StepsLeft = b - 1
	am = Fn3887(m, o, f)
	a = m.M
	b = m.StepsLeft
	H = 1
	an = m.G1
	if an == H {
		q = d
		r = o
		s = e
		t = f
		u = h
		v = l
		w = H
		goto a
	}
	c = am
	goto k
l:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ap&32 != 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d+20)))
	I = aq
z:
	p = I
	goto m
y:
	I = d + 12
	goto z
n:
	m.StepsLeft = b - 1
	Fn3891(m, c, 0, h, p, c)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		q = p
		r = c
		s = e
		t = f
		u = h
		v = l
		w = 2
		goto a
	}
	goto o
p:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if au&32 != 0 {
		goto A
	}
	av = *(*int32)(unsafe.Add(a, uint32(e+20)))
	J = av
B:
	D = J
	goto q
A:
	J = e + 12
	goto B
r:
	m.StepsLeft = b - 1
	Fn3891(m, c, h, l, D, c)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		q = D
		r = c
		s = e
		t = f
		u = h
		v = l
		w = 3
		goto a
	}
	goto s
t:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(c+12))) = f
		m.StepsLeft = b
		return c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K&-4161537 | f<<15
	m.StepsLeft = b
	return c
}
func Fn4098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	a := m.M
	var s, t, e, u, b, i, j, d, v, k, f, w, x, l, g, y int32
	var n, z, A, ab, B, o, C, ac, h, D, E, F, G, ad int32
	var ae, H, I, J, p, af, K, L, N, q, O, ag, P, Q, ah, R int64
	var S, T, U, V, r, ai, W, X, aj, Y, Z, aa int64
	_ = ab
	s = 0
	if l1 == s {
	} else {
		t = l1 << 2
		if t == 0 {
		} else {
			base.MemoryFill(m, l0, int32(0), t)
		}
	}
	if l3 == 0 {
	} else {
		e = l3 - 1
		if e != 0 {
			u = 2
			b = s
			i = l0
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				j = b << 2
				d = *(*int32)(unsafe.Add(a, uint32(l2+j)))
				if d == 0 {
					h = b + 1
				} else {
					v = l0 + b<<3
					ae = int64(*(*uint32)(unsafe.Add(a, uint32(v))))
					H = base.I64_extend_i32_u(d)
					I = ae + H*H
					*(*uint32)(unsafe.Add(a, uint32(v))) = uint32(I)
					k = 1
					f = b + k
					J = int64(uint64(I) >> 32)
					p = base.I64_extend_i32_u(d << (uint(k) % 32))
					if (e-b)&k != 0 {
						w = f << 2
						x = w + (l0 + j)
						af = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
						K = int64(*(*uint32)(unsafe.Add(a, uint32(w+l2))))
						L = J + af + K*p
						*(*uint32)(unsafe.Add(a, uint32(x))) = uint32(L)
						if d < 0 {
							N = K
						} else {
							N = 0
						}
						q = int64(uint64(L)>>32) + N
						l = b + 2
					} else {
						q = J
						l = f
					}
					if b != l3-u {
						g = l << 2
						O = q
						y = l3 - l
						for {
							c--
							if c < 0 {
								c = base.StepsOut(m, c)
							}
							n = g + i
							ag = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
							z = g + l2
							P = int64(*(*uint32)(unsafe.Add(a, uint32(z))))
							Q = O + ag + P*p
							*(*uint32)(unsafe.Add(a, uint32(n))) = uint32(Q)
							A = n + 4
							ah = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
							ab = base.B2i32(d < 0)
							if d < 0 {
								R = P
							} else {
								R = 0
							}
							S = int64(*(*uint32)(unsafe.Add(a, uint32(z+4))))
							T = ah + (int64(uint64(Q)>>32) + R) + S*p
							*(*uint32)(unsafe.Add(a, uint32(A))) = uint32(T)
							if d < 0 {
								U = S
							} else {
								U = 0
							}
							V = int64(uint64(T)>>32) + U
							B = y - 2
							if B != 0 {
								g = g + 8
								O = V
								y = B
								continue
							}
							break
							break
						}
						r = V
					} else {
						r = q
					}
					if r == 0 {
						h = f
					} else {
						o = j + (l0 + l3<<(uint(u)%32))
						ai = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
						W = r + ai
						*(*uint32)(unsafe.Add(a, uint32(o))) = uint32(W)
						X = int64(uint64(W) >> 32)
						if X == 0 {
							h = f
						} else {
							C = o + 4
							ac = *(*int32)(unsafe.Add(a, uint32(C)))
							*(*int32)(unsafe.Add(a, uint32(C))) = ac + base.I32_wrap_i64(X)
							h = f
						}
					}
				}
				if e != h {
					b = b + 1
					i = i + 4
					continue
				}
				break
				break
			}
		} else {
		}
		D = *(*int32)(unsafe.Add(a, uint32(l2+e<<2)))
		if D == 0 {
		} else {
			E = l0 + e<<3
			aj = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
			Y = base.I64_extend_i32_u(D)
			Z = aj + Y*Y
			*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(Z)
			aa = int64(uint64(Z) >> 32)
			if aa == 0 {
			} else {
				F = 2
				G = l0 + e<<(uint(F)%32) + l3<<(uint(F)%32)
				ad = *(*int32)(unsafe.Add(a, uint32(G)))
				*(*int32)(unsafe.Add(a, uint32(G))) = ad + base.I32_wrap_i64(aa)
			}
		}
	}
	m.StepsLeft = c
	return
}
func Fn4116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, F, G, H, I, J, t, K, L, c, u, N, O, P, Q, R int32
	var S, T, v, U, w, V, g, W, X, n, h, o, p, Y, x, i int32
	var y, z, d, q, A, Z, aa, B, j, f, r, ab, ac, C, k, s int32
	var ad, D, ae, e, af, ag, ah, ai, aj, ak, al, E, am, an, ao int32
	l = 0
	F = m.G1
	if F == 2 {
		goto c
	}
	c = l0
	u = l
d:
	N = m.G1
	if N == 2 {
		goto e
	}
	v = l
f:
	U = m.G1
	if U != 0 {
		goto g
	}
	w = base.B2i32(c == 0)
h:
	V = m.G1
	if V == 0 {
		goto i
	}
	k = c
	s = u
j:
	ad = m.G1
	D = 0
	if base.B2i32(ad == D)|base.B2i32(v == D) != 0 {
		goto k
	}
l:
	e = k
a:
	af = m.G1
	if af == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 8
	J = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = K
	u = L
	goto d
n:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = s
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 8
	m.StepsLeft = b
	return 0
e:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	v = T
	goto f
g:
	w = l
	goto h
i:
	if w != 0 {
		e = c
		goto a
	}
	if c&3 != 0 {
		e = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&31 != 10 {
		e = c
		goto a
	}
	if g&16384 != 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+16)))
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	n = W
	h = X
p:
	if h == 0 {
		goto q
	}
	o = h
	p = n + h<<2 - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if Y != 0 {
		goto s
	}
	x = o - 1
	if x != 0 {
		o = x
		p = p - 4
		goto r
	}
	m.StepsLeft = b
	return 1
o:
	n = c + 12
	h = int32(uint32(g)>>15) & 511
	goto p
q:
	m.StepsLeft = b
	return 1
s:
	if o != 1 {
		d = c
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	if g&8192 != 0 {
		goto t
	}
	if 1073741824 < uint32(i) {
		d = c
		goto b
	}
	z = 1
	d = z - i<<(uint(z)%32)
b:
	if d&1 != 0 {
		e = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	A = q & 16384
	if A != 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = Z
	j = aa
v:
	if j == 0 {
		e = d
		goto a
	}
	f = j
	r = j<<2 + B - 4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f == 1 {
		goto x
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if ab == 0 {
		f = f - 1
		r = r - 4
		goto w
	}
x:
	if A == 0 {
		goto y
	}
	C = int32(uint32(q)>>15) & 511
z:
	if uint32(C) <= uint32(f) {
		e = d
		goto a
	}
	k = d
	s = f
	goto j
t:
	if 1073741823 < uint32(i) {
		d = c
		goto b
	}
	y = 1
	d = i<<(uint(y)%32) | y
	goto b
u:
	B = d + 12
	j = int32(uint32(q)>>15) & 511
	goto v
y:
	ac = *(*int32)(unsafe.Add(a, uint32(d+12)))
	C = ac
	goto z
k:
	m.StepsLeft = b - 1
	Fn4108(m, k, s)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		goto n
	}
	goto l
m:
	m.StepsLeft = b
	return e
}
func Fn4179(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aN, aO, aP, aQ, aR, l, aS, aT, aU, aV, aW, aX, e, Q, R int32
	var S, x, p, aY, aZ, a0, a1, a2, a3, a4, s, a5, a6, y, T, a7 int32
	var z, t, c, q, a8, a9, u, h, ba, U, V, bb, bc, i, bd, be int32
	var bf, W, bg, bh, X, f, d, Y, bi, Z, aa, n, ab, g, A, B int32
	var j, ac, C, r, ad, ae, D, v, af, E, ag, ah, bj, ai, F, aj int32
	var bk, w, ak, al, am, an, bl, bm, ao, ap, bn, bo, aq, ar, as, at int32
	var bp, bq, G, br, bs, bt, H, I, J, K, L, bu, bv, bw, bx, by int32
	var bz, o, bA, bB, bC int32
	var bD, au, av, aw, N, bE, ax, ay, az, O, aA, bF, aB, aC, bG, aD int64
	var aE, aF, aG, aH, P, bH, aI, aJ, bI, aK, aL, aM int64
	_ = bj
	k = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	e = l0
	Q = k
	R = k
	S = k
	x = k
	p = k
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	s = k
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	t = Q
	c = R
	q = S
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	u = t
	h = x
m:
	ba = m.G1
	U = 0
	if base.B2i32(ba == U)|base.B2i32(s == U) != 0 {
		goto n
	}
	i = u
o:
	bd = m.G1
	if bd != 0 {
		goto p
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if be&64 != 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e+16)))
	W = bf
r:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bg&64 != 0 {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(i+16)))
	X = bh
t:
	f = W
	d = X
	Y = base.B2i32(69 < c)
u:
	bi = m.G1
	if Y|bi == 0 {
		goto v
	}
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
d:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	aq = f
	ar = i
	as = h
	at = d
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	G = aq
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 2) != 0 {
		goto B
	}
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(l)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aS
	Q = aX
	R = aT
	S = aU
	x = aV
	p = aW
	goto g
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = L
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = K
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 24
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	s = a4
	goto i
j:
	a6 = m.G0
	y = a6 - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = e
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&16384 == 0 {
		goto E
	}
	z = int32(uint32(T)>>15) & 511
F:
	t = base.B2i32(z+1073741824 < 0)
	c = z
	q = y
	goto k
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	z = a7
	goto F
l:
	if t != 0 {
		aq = e
		ar = t
		as = x
		at = p
		goto y
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[31]))
	u = a9
	h = c << 1
	goto m
n:
	V = 1
	m.StepsLeft = b - 1
	bb = Fn4097(m, u, h, V)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == V {
		H = e
		I = u
		J = h
		K = p
		L = 0
		goto a
	}
	i = bb
	goto o
p:
	f = e
	d = p
	Y = p
	goto u
q:
	W = e + 12
	goto r
s:
	X = i + 12
	goto t
v:
	Z = 0
	if h == Z {
		goto e
	}
	aa = h << 2
	if aa == 0 {
		goto e
	}
	base.MemoryFill(m, d, int32(0), aa)
e:
	if c == 0 {
		goto b
	}
	n = c - 1
	if n != 0 {
		goto G
	}
H:
	ak = *(*int32)(unsafe.Add(a, uint32(f+n<<2)))
	if ak == 0 {
		goto b
	}
	al = d + n<<3
	bI = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	aK = base.I64_extend_i32_u(ak)
	aL = bI + aK*aK
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(aL)
	aM = int64(uint64(aL) >> 32)
	if aM == 0 {
		goto b
	}
	am = 2
	an = d + n<<(uint(am)%32) + c<<(uint(am)%32)
	bl = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bl + base.I32_wrap_i64(aM)
b:
	goto d
G:
	ab = 2
	g = Z
	A = d
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = g << 2
	j = *(*int32)(unsafe.Add(a, uint32(f+B)))
	if j == 0 {
		goto J
	}
	ac = d + g<<3
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(ac))))
	au = base.I64_extend_i32_u(j)
	av = bD + au*au
	*(*uint32)(unsafe.Add(a, uint32(ac))) = uint32(av)
	C = 1
	r = g + C
	aw = int64(uint64(av) >> 32)
	N = base.I64_extend_i32_u(j << (uint(C) % 32))
	if (n-g)&C != 0 {
		goto K
	}
	O = aw
	D = r
L:
	if g != c-ab {
		goto M
	}
	P = O
N:
	if P == 0 {
		w = r
		goto c
	}
	F = B + (d + c<<(uint(ab)%32))
	bH = int64(*(*uint32)(unsafe.Add(a, uint32(F))))
	aI = P + bH
	*(*uint32)(unsafe.Add(a, uint32(F))) = uint32(aI)
	aJ = int64(uint64(aI) >> 32)
	if aJ == 0 {
		w = r
		goto c
	}
	aj = F + 4
	bk = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bk + base.I32_wrap_i64(aJ)
	w = r
c:
	if n != w {
		g = g + 1
		A = A + 4
		goto I
	}
	goto H
J:
	w = g + 1
	goto c
K:
	ad = r << 2
	ae = ad + (d + B)
	bE = int64(*(*uint32)(unsafe.Add(a, uint32(ae))))
	ax = int64(*(*uint32)(unsafe.Add(a, uint32(ad+f))))
	ay = aw + bE + ax*N
	*(*uint32)(unsafe.Add(a, uint32(ae))) = uint32(ay)
	if j < 0 {
		goto O
	}
	az = 0
P:
	O = int64(uint64(ay)>>32) + az
	D = g + 2
	goto L
O:
	az = ax
	goto P
M:
	v = D << 2
	aA = O
	af = c - D
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = v + A
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(E))))
	ag = v + f
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(ag))))
	aC = aA + bF + aB*N
	*(*uint32)(unsafe.Add(a, uint32(E))) = uint32(aC)
	ah = E + 4
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(ah))))
	bj = base.B2i32(j < 0)
	if j < 0 {
		goto R
	}
	aD = 0
S:
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(ag+4))))
	aF = bG + (int64(uint64(aC)>>32) + aD) + aE*N
	*(*uint32)(unsafe.Add(a, uint32(ah))) = uint32(aF)
	if j < 0 {
		goto T
	}
	aG = 0
U:
	aH = int64(uint64(aF)>>32) + aG
	ai = af - 2
	if ai != 0 {
		v = v + 8
		aA = aH
		af = ai
		goto Q
	}
	P = aH
	goto N
R:
	aD = aB
	goto S
T:
	aG = aE
	goto U
w:
	ao = 0
	m.StepsLeft = b - 1
	Fn4099(m, d, h, f, c, f, c, ao, ao)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bn = m.G1
	if bn == ap {
		H = f
		I = i
		J = h
		K = d
		L = ap
		goto a
	}
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	m.G0 = q + 16
	m.StepsLeft = b
	return i
z:
	bq = *(*int32)(unsafe.Add(a, _consts[5]))
	G = bq
	goto A
B:
	m.StepsLeft = b - 1
	Fn4959(m, G, 16783380, 0)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		H = G
		I = ar
		J = as
		K = at
		L = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4205(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, T, U, V, W, i, X, Y, Z, aa, c, A, B, C, ab int32
	var ac, ad, ae, af, ag, ah, D, ai, aj, E, F, j, n, e, ak, G int32
	var H, o, p, q, al, r, I, J, s, t, am, K, an, ao, d, ap int32
	var L, N, aq, ar, u, O, k, v, f, w, P, Q, as, at, x, y int32
	var z, au, R, g, av, aw, ax, ay, az, aA, aB, l, aC, aD, aE int32
	h = 0
	S = m.G1
	if S == 2 {
		goto d
	}
	c = l0
	A = h
	B = h
	C = h
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	D = h
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	j = A
	n = B
	e = C
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	s = j
	t = n
k:
	am = m.G1
	K = 0
	if base.B2i32(am == K)|base.B2i32(D == K) != 0 {
		goto l
	}
	d = c
m:
	ap = m.G1
	if ap == 0 {
		goto n
	}
	x = d
	y = s
	z = t
b:
	au = m.G1
	if au != 0 {
		goto o
	}
	R = y - int32(uint32(base.I32_clz(z))>>3)
p:
	g = R
a:
	av = m.G1
	if av == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = X
	A = aa
	B = Y
	C = Z
	goto e
r:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 16
	m.StepsLeft = b
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	D = ah
	goto g
h:
	aj = m.G0
	E = aj - 16
	m.G0 = E
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	j = F
	n = F & 16384
	e = E
	goto i
j:
	if n == 0 {
		goto s
	}
	H = 0
	if j&16744448 == H {
		g = H
		goto a
	}
	o = int32(uint32(j)>>13) & 2044
	p = *(*int32)(unsafe.Add(a, uint32(o+c+8)))
	if p == 0 {
		I = o
		J = p
		goto c
	}
	x = c
	y = o
	z = p
	goto b
c:
	s = I
	t = J
	goto k
t:
	q = G << 2
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = *(*int32)(unsafe.Add(a, uint32(q+al-4)))
	if r != 0 {
		x = c
		y = q
		z = r
		goto b
	}
	I = q
	J = r
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if G != 0 {
		goto t
	}
	g = 0
	goto a
l:
	m.StepsLeft = b - 1
	an = Fn7542(m, c)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		goto r
	}
	d = an
	goto m
n:
	if d&1 != 0 {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N&16384 == 0 {
		goto v
	}
	u = d + 12
	O = int32(uint32(N)>>15) & 511
w:
	k = u
	v = O<<2 + u
x:
	f = v
	w = k - v
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f) <= uint32(k) {
		goto z
	}
	P = 4
	Q = f - P
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if as == 0 {
		f = Q
		w = w + P
		goto y
	}
z:
	if f == k {
		g = 0
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(f-4)))
	g = 0 - (w + int32(uint32(base.I32_clz(at))>>3))
	goto a
u:
	L = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d>>1 ^ L - L
	k = e + 12
	v = e + 16
	goto x
v:
	aq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+12)))
	u = aq
	O = ar
	goto w
o:
	R = x
	goto p
q:
	m.G0 = e + 16
	m.StepsLeft = b
	return g
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, j, A int32
	var Q, R, S, T, U, aL, aM, aN, aO, aP, aQ, aR, B, aS, aT, V int32
	var C, D, k, aU, W, c, X, Y, q, l, aV, aW, r, aX, Z, E int32
	var aa, F, s, aY, ab, G, aZ, a0, a1, a2, a3, ac, a4, a5, ad, ae int32
	var a6, a7, a8, a9, ba, bb, bc, af, bd, be, ag, bf, t, u, bg, bh int32
	var ah, v, bi, ai, bj, bk, aj, H, bl, bm, bn, bo, bp, bq, br, ak int32
	var bs, bt, bu, al, bv, d, bw, bx, am, by, an, h, w, bz, I, bA int32
	var bB, x, n, o, bC, bD, ao, bE, ap, bF, bG, aq, i, y, z, ar int32
	var bH, as, J, K, L, N, bI, p, O, bJ, at, P, bK, au, av, aw int32
	var ax, ay, bL, bM, bN, bO, bP, bQ, f, bR, bS, bT int32
	g = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	j = l0
	A = l1
	Q = g
	R = g
	S = g
	T = g
	U = g
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	B = g
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	C = Q
	D = R
	k = U
m:
	aU = m.G1
	if D != 0 {
		goto n
	}
	W = 1
o:
	if W == 0 {
		P = C
		goto b
	}
	c = A
	X = C
	Y = D
	q = S
	l = T
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto q
	}
	r = X
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	F = r
	s = Y
t:
	aY = m.G1
	ab = 0
	if base.B2i32(aY == ab)|base.B2i32(B == ab) != 0 {
		goto u
	}
	d = q
v:
	bw = m.G1
	if bw == 0 {
		goto w
	}
	h = F
	w = l
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	x = s
	n = d
	o = w
z:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(B == 1) != 0 {
		goto A
	}
	ap = x
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
	aq = h
D:
	i = aq
	y = n
	z = o
a:
	if i != 0 {
		goto E
	}
	ar = c + 16
F:
	bH = m.G1
	if bH != 0 {
		goto G
	}
	as = ar
H:
	J = i
	K = y
	L = z
	N = as
c:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	at = J
J:
	P = at
b:
	bK = m.G1
	if bK == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 28
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = aE
	A = aK
	Q = aF
	R = aG
	S = aH
	T = aI
	U = aJ
	goto i
d:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ay
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = k
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 28
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	B = aR
	goto k
l:
	aT = m.G0
	V = aT - 16
	m.G0 = V
	C = 1
	D = base.B2i32(j == A)
	k = V
	goto m
n:
	W = aU
	goto o
q:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	r = base.B2i32(aW&1 == 0)
	goto r
s:
	if r == 0 {
		goto L
	}
	aa = r
M:
	J = aa
	K = q
	L = l
	N = c + 16
	goto c
N:
	F = E
	s = Z
	goto t
L:
	Z = c + 96
	E = *(*int32)(unsafe.Add(a, uint32(Z)))
	if E != 0 {
		goto N
	}
	aa = E
	goto M
u:
	G = 0
	aZ = m.G1
	if aZ == 2 {
		goto O
	}
	ad = G
	ae = G
P:
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	af = G
R:
	bd = m.G1
	if bd == 0 {
		goto S
	}
	t = ad
	u = ae
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
	v = t
V:
	bi = m.G1
	ai = 0
	if base.B2i32(bi == ai)|base.B2i32(af == ai) != 0 {
		goto W
	}
	aj = v
X:
	H = aj
e:
	bl = m.G1
	if bl == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		au = F
		av = s
		aw = q
		ax = l
		ay = 0
		goto d
	}
	d = al
	goto v
O:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 8
	a3 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ad = a4
	ae = a5
	goto P
Z:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = v
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = u
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	al = 0
	goto f
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	af = bc
	goto R
S:
	be = m.G0
	ag = be - 16
	m.G0 = ag
	bf = *(*int32)(unsafe.Add(a, _consts[32]))
	t = bf
	u = ag
	goto T
U:
	if t == 0 {
		goto aa
	}
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	if bh == 0 {
		H = t
		goto e
	}
	m.StepsLeft = b - 1
	ah = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ah
	v = ah
	goto V
aa:
	H = 20100480
	goto e
W:
	m.StepsLeft = b - 1
	bj = Fn11049(m, v)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto Z
	}
	aj = bj
	goto X
Y:
	m.G0 = u + 16
	al = H
	goto f
w:
	if d == 0 {
		goto g
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bx != 0 {
		goto g
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if am == 0 {
		J = am
		K = d
		L = l
		N = c + 16
		goto c
	}
g:
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	an = 0
	h = an
	w = base.B2i32(by&1 == an)
	goto x
y:
	if w != 0 {
		i = h
		y = d
		z = w
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	bA = base.B2i32(I == 0)
	if I == 0 {
		i = h
		y = d
		z = bA
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	x = I
	n = bB
	o = k + 12
	goto z
A:
	m.StepsLeft = b - 1
	bD = Fn9298(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bE = m.G1
	if bE == ao {
		au = h
		av = x
		aw = n
		ax = o
		ay = ao
		goto d
	}
	ap = bD
	goto B
C:
	if ap == 0 {
		i = h
		y = n
		z = o
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aq = bG
	goto D
E:
	ar = i
	goto F
G:
	as = c
	goto H
I:
	p = *(*int32)(unsafe.Add(a, uint32(N+4)))
	O = base.B2i32(p != 0)
	bJ = base.B2i32(j == p)
	if j == p {
		P = O
		goto b
	}
	if p != 0 {
		c = p
		X = O
		Y = bJ
		q = K
		l = L
		goto p
	}
	at = O
	goto J
K:
	m.G0 = k + 16
	m.StepsLeft = b
	return P
}
func Fn4452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, d, c, X, Y int32
	var e, aJ, aK, aL, aM, aN, aO, aP, h, aQ, aR, Z, q, i, aS, aa int32
	var r, ab, aT, ac, ad, aU, aV, s, j, aW, ae, aX, aY, aZ, a0, a1 int32
	var G, a2, a3, a4, t, H, u, a5, a6, a7, a8, a9, ba, bb, I, bc int32
	var af, bd, be, bf, ag, bg, bh, ah, bi, bj, bk, bl, bm, bn, J, bo int32
	var bp, bq, ai, br, aj, bs, bt, bu, bv, ak, bw, v, w, bx, by, bz int32
	var bA, bB, bC, K, bD, bE, bF, x, L, y, bG, bH, bI, bJ, bK, bL int32
	var bM, N, bN, al, bO, bP, bQ, am, bR, bS, an, bT, bU, bV, bW, bX int32
	var bY, O, bZ, b0, b1, ao, ap, b2, aq, b3, f, k, l, b4, ar, b5 int32
	var b6, b7, b8, b9, P, ca, cb, cc, n, Q, as, cd, ce, cf, cg, ch int32
	var ci, cj, R, ck, cl, z, at, cm, au, av, cn, co, cp, cq, S, cr int32
	var aw, cs, ct, ax, ay, cu, cv, cw, cx, cy, cz, T, cA, cB, cC, cD int32
	var cE, U, A, V, cF, cG, W, cH, cI, cJ, B, C, D, E, F, cK int32
	var cL, cM, cN, cO, cP, o, cQ, cR, cS int32
	_, _ = bf, bQ
	p = 0
	az = m.G1
	if az == 2 {
		goto i
	}
	d = l0
	c = l1
	X = p
	Y = p
	e = p
j:
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	h = p
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	q = X
	i = Y
n:
	aS = m.G1
	if aS == 0 {
		goto o
	}
	s = q
	j = e
p:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(h == ae) != 0 {
		goto q
	}
	aj = s
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	v = c
	w = aj
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	aq = v
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	f = aq
	k = w
	l = j
b:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
y:
	cE = m.G1
	if cE == 0 {
		goto z
	}
	U = f
	A = k
	V = l
c:
	cF = m.G1
	if cF == 0 {
		goto A
	}
	W = d
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aE
	c = aI
	X = aF
	Y = aG
	e = aH
	goto j
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = F
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 20
	m.StepsLeft = b
	return 0
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	h = aP
	goto l
m:
	aR = m.G0
	Z = aR - 16
	m.G0 = Z
	q = base.B2i32(c == 0)
	i = Z
	goto n
o:
	if q != 0 {
		f = c
		k = q
		l = e
		goto b
	}
	aa = c & 3
	if aa != 0 {
		f = c
		k = aa
		l = e
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r&31 != 7 {
		f = c
		k = r
		l = e
		goto b
	}
	if r&8192 == 0 {
		goto F
	}
	ac = int32(uint32(r)>>15) & 127
	if ac != 2 {
		U = c
		A = ac
		V = e
		goto c
	}
	ad = c + 12
G:
	aU = *(*int32)(unsafe.Add(a, _consts[34]))
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	s = aV
	j = aU
	goto p
F:
	ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ab != 2 {
		U = c
		A = ab
		V = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ad = aT
	goto G
q:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	t = d
	H = j
	u = s
I:
	a5 = m.G1
	if a5 == 2 {
		goto J
	}
	I = 0
K:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(I == af) != 0 {
		goto L
	}
M:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(I == 1) != 0 {
		goto N
	}
O:
	bh = m.G1
	if bh == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	br = m.G1
	if br == 1 {
		B = d
		C = c
		D = s
		E = j
		F = 0
		goto a
	}
	aj = ai
	goto r
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	t = a2
	H = a3
	u = a4
	goto I
e:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ah
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 12
	ai = 0
	goto d
J:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	I = bb
	goto K
L:
	m.StepsLeft = b - 1
	Fn10561(m, t)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		ah = 0
		goto e
	}
	goto M
N:
	m.StepsLeft = b - 1
	bf = Fn10565(m, t, H, u)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bg = m.G1
	if bg == ag {
		ah = ag
		goto e
	}
	goto O
P:
	ai = u
	goto d
s:
	bt = *(*int32)(unsafe.Add(a, _consts[35]))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bu&32 != 0 {
		goto Q
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ak = bv
R:
	bw = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	v = bw
	w = bt
	goto t
Q:
	ak = c + 12
	goto R
u:
	by = m.G1
	if by == 2 {
		goto S
	}
	x = d
	L = w
	y = v
T:
	bG = m.G1
	if bG == 2 {
		goto U
	}
	N = 0
V:
	bN = m.G1
	al = 0
	if base.B2i32(bN == al)|base.B2i32(N == al) != 0 {
		goto W
	}
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(N == 1) != 0 {
		goto Y
	}
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = 1
	b2 = m.G1
	if b2 == ap {
		B = d
		C = v
		D = w
		E = j
		F = ap
		goto a
	}
	aq = ao
	goto v
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	bE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	x = bD
	L = bE
	y = bF
	goto T
g:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = an
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = y
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 12
	ao = 0
	goto f
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	N = bM
	goto V
W:
	m.StepsLeft = b - 1
	Fn10561(m, x)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		an = 0
		goto g
	}
	goto X
Y:
	m.StepsLeft = b - 1
	bQ = Fn10565(m, x, L, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bR = m.G1
	if bR == am {
		an = am
		goto g
	}
	goto Z
aa:
	ao = y
	goto f
w:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
x:
	ar = 0
	b5 = m.G1
	if b5 == 2 {
		goto ab
	}
	n = f
	Q = 7
	as = ar
ac:
	cd = m.G1
	if cd == 2 {
		goto ad
	}
	R = ar
ae:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto af
	}
	z = base.B2i32(n != 10)
ag:
	if z != 0 {
		goto ah
	}
	at = 1
ai:
	if at != 0 {
		goto aj
	}
ak:
	cp = m.G1
	if cp == 0 {
		goto al
	}
	S = z
am:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(R == 1) != 0 {
		goto an
	}
ao:
	ct = m.G1
	if ct == 0 {
		goto ap
	}
aq:
	cD = m.G1
	if cD == 1 {
		B = d
		C = f
		D = k
		E = l
		F = 2
		goto a
	}
	goto y
ab:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 12
	b9 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	cb = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(P)+8))
	n = ca
	Q = cb
	as = cc
	goto ac
h:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = ay
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = n
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ax
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto aq
ad:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	R = cj
	goto ae
af:
	z = as
	goto ag
ah:
	at = ck
	goto ai
aj:
	cm = m.G1
	au = 0
	if base.B2i32(cm == au)|base.B2i32(R == au) != 0 {
		goto ar
	}
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	goto ak
ar:
	av = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, av)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		ax = z
		ay = av
		goto h
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	cq = Fn5003(m, n)
	a = m.M
	b = m.StepsLeft
	S = cq
	goto am
an:
	m.StepsLeft = b - 1
	Fn5002(m, n, S, Q)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cs = m.G1
	if cs == aw {
		ax = S
		ay = aw
		goto h
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	cG = *(*int32)(unsafe.Add(a, _consts[5]))
	W = cG
	goto B
C:
	m.StepsLeft = b - 1
	Fn4959(m, W, 16894823, i)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		B = W
		C = U
		D = A
		E = V
		F = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, bA, bB, bC, bD, bE, E, bF, bG, bH, bI, F, Y, Z, u, bJ int32
	var bK, bL, bM, bN, bO, bP, e, bQ, bR, aO, aa, aP, bS, bT, aQ, ab int32
	var G, bU, aR, bV, bW, ac, bX, aS, k, v, bY, aT, aU, bZ, aV, ad int32
	var aW, b0, b1, ae, af, ag, b2, w, b3, b4, b5, b6, b7, x, b8, b9 int32
	var ca, cb, cc, y, l, aX, aY, ah, cd, ce, cf, cg, ch, ci, cj, H int32
	var ck, cl, aZ, cm, cn, ai, c, co, I, cp, a0, cq, cr, J, cs, ct int32
	var K, cu, cv, a1, cw, aj, cx, cy, cz, ak, al, am, cA, a2, cB, cC int32
	var cD, an, ao, ap, aq, ar, cE, cF, cG, cH, cI, cJ, z, cK, cL, cM int32
	var a3, cN, f, n, d, cO, L, cP, cQ, cR, cS, cT, N, cU, cV, cW int32
	var cX, as, at, au, av, cY, cZ, c0, c1, c2, c3, c4, c5, a4, a5, c6 int32
	var c7, A, c8, c9, da, db, dc, dd, de, O, df, dg, dh, a6, di, o int32
	var dj, P, dk, dl, dm, dn, do, g, dp, dq, dr, ds, dt, du, dv, aw int32
	var Q, R, ax, ay, B, a7, dw, dx, dy, dz, dA, dB, dC, az, dD, dE int32
	var h, a8, aA, C, dF, a9, ba, dG, dH, D, dI, dJ, bb, aB, aC, dK int32
	var dL, bc, dM, bd, dN, be, bf, bg, bh, dO, dP, dQ, dR, dS, dT, i int32
	var dU, dV, dW, bi, dX, bj, dY, dZ, d0, j, S, d1, bk, d2, bl, d3 int32
	var d4, d5, d6, d7, bm, d8, d9, T, bn, ea, eb, ec, ed, ee, ef, eg int32
	var bo, eh, ei, U, ej, bp, aD, ek, el, p, em, bq, en, br, eo, ep int32
	var eq, er, es, et, bs, eu, ev, ew, bt, ex, bu, aE, ey, V, aF, aG int32
	var ez, bv, eA, eB, eC, eD, eE, aH, eF, eG, eH, W, aI, aJ, eI, eJ int32
	var eK, eL, eM, eN, eO, aK, eP, bw, eQ, eR, aL, eS, bx, eT, eU, by int32
	var bz, eV, eW, eX, eY, eZ, e0, aM, e1, e2, e3, e4, e5, q, r, s int32
	var t, e6, e7, e8, e9, fa, fb, X, fc, fd, fe int32
	_ = cB
	aN = 0
	bA = m.G1
	if bA == 2 {
		goto l
	}
	F = l0
	Y = l1
	Z = l2
	u = aN
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	e = aN
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	ab = F
	G = Y
q:
	bU = m.G1
	aR = 0
	if base.B2i32(bU == aR)|base.B2i32(e == aR) != 0 {
		goto r
	}
	ac = ab
s:
	bX = m.G1
	if bX == 0 {
		goto t
	}
	k = ac
	v = G
u:
	bY = m.G1
	if bY == 0 {
		goto v
	}
	ae = k
	af = v
	ag = u
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	f = ae
	n = af
	d = ag
b:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	o = n
A:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	bj = f
C:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	j = bj
	S = o
E:
	d1 = m.G1
	if d1 == 0 {
		goto F
	}
G:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	bu = j
I:
	aE = bu
J:
	ey = m.G1
	if ey == 0 {
		goto K
	}
	V = aE
	aF = S
	aG = d
d:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
M:
	e5 = m.G1
	if e5 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	bG = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = bF
	Y = bI
	Z = bG
	u = bH
	goto m
a:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = t
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(X))) = q
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = s
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	m.StepsLeft = b
	return 0
n:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	e = bP
	goto o
p:
	if F != 0 {
		k = F
		v = Y
		goto u
	}
	bR = m.G0
	aO = 16
	aa = bR - aO
	m.G0 = aa
	m.StepsLeft = b - 1
	aP = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aP
	bS = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bT = Fn10684(m, bS)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aO
	aQ = base.B2i32(bT != 0)
	if aQ != 0 {
		ab = aQ
		G = 2
		goto q
	}
	f = 0
	n = 2
	d = 2185
	goto b
r:
	m.StepsLeft = b - 1
	bV = Fn7979(m)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		q = ab
		r = G
		s = u
		t = 0
		goto a
	}
	ac = bV
	goto s
t:
	if ac != 0 {
		goto O
	}
	aS = 0
P:
	f = aS
	n = G
	d = 2186
	goto b
O:
	aS = 2
	goto P
v:
	if k <= 0 {
		V = k
		aF = v
		aG = u
		goto d
	}
	if k != 1 {
		V = k
		aF = v
		aG = u
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	aU = 2187
	bZ = m.G0
	aV = 16
	ad = bZ - aV
	m.G0 = ad
	m.StepsLeft = b - 1
	aW = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aW
	b0 = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	b1 = Fn10684(m, b0)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + aV
	if base.B2i32(b1 != 0) != 0 {
		ae = 0
		af = aT
		ag = aU
		goto w
	}
	f = 0
	n = aT
	d = aU
	goto b
x:
	w = 0
	b3 = m.G1
	if b3 == 2 {
		goto Q
	}
	y = 16899435
	l = w
	aX = w
	aY = w
	ah = w
R:
	cd = m.G1
	if cd == 2 {
		goto S
	}
	H = w
T:
	ck = m.G1
	if ck == 0 {
		goto U
	}
	ai = aX
	c = aY
V:
	co = m.G1
	if co == 0 {
		goto W
	}
	I = ai
X:
	cp = m.G1
	a0 = 0
	if base.B2i32(cp == a0)|base.B2i32(H == a0) != 0 {
		goto Y
	}
	J = I
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	K = ah
ab:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(H == 1) != 0 {
		goto ac
	}
	aj = l
ad:
	cx = m.G1
	if cx == 0 {
		goto ae
	}
	ak = y
	al = aj
	am = J
af:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(H == 2) != 0 {
		goto ag
	}
e:
	cD = m.G1
	if cD == 0 {
		goto ah
	}
f:
	a3 = 1
	cN = m.G1
	if cN == a3 {
		q = ae
		r = af
		s = ag
		t = a3
		goto a
	}
	goto y
Q:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = b8
	l = cc
	aX = b9
	aY = ca
	ah = cb
	goto R
c:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ar
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(z))) = an
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aq
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	goto f
S:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	H = cj
	goto T
U:
	cl = m.G0
	aZ = cl - 16
	m.G0 = aZ
	m.StepsLeft = b - 1
	cm = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ai = base.B2i32(cn == 2)
	c = aZ
	goto V
W:
	if ai != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	I = c + 8
	goto X
Y:
	m.StepsLeft = b - 1
	cq = Fn11001(m, I)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		an = y
		ao = l
		ap = I
		aq = ah
		ar = 0
		goto c
	}
	J = cq
	goto Z
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = ct
	goto ab
ac:
	m.StepsLeft = b - 1
	cv = Fn4967(m, 0, J, K, y, l)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cw = m.G1
	if cw == a1 {
		an = y
		ao = l
		ap = J
		aq = K
		ar = a1
		goto c
	}
	aj = cv
	goto ad
ae:
	cy = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aj
	cz = *(*int32)(unsafe.Add(a, _consts[37]))
	ak = cy
	al = cz
	am = c + 12
	goto af
ag:
	a2 = 1
	m.StepsLeft = b - 1
	cB = Fn10856(m, ak, al, a2, am)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == a2 {
		an = ak
		ao = al
		ap = am
		aq = K
		ar = 2
		goto c
	}
	goto e
ah:
	m.G0 = c + 16
	goto f
z:
	L = 0
	cP = m.G1
	if cP == 2 {
		goto ai
	}
	as = n
	at = L
	au = L
	av = L
aj:
	cY = m.G1
	cZ = m.G1
	if cZ == 2 {
		goto ak
	}
	a4 = L
al:
	if base.B2i32(cY == 0)|base.B2i32(a4 == 0) != 0 {
		goto am
	}
	A = av
an:
	c8 = m.G1
	if c8 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	di = m.G1
	if di == 1 {
		q = f
		r = n
		s = d
		t = 2
		goto a
	}
	o = a6
	goto A
ai:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 16
	cT = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(N)))
	cV = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(N)+12))
	as = cU
	at = cV
	au = cW
	av = cX
	goto aj
ap:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = a5
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 16
	a6 = 0
	goto g
ak:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a4 = c5
	goto al
am:
	a5 = 0
	m.StepsLeft = b - 1
	c6 = Fn5522(m, a5, 20506, 16)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		goto ap
	}
	A = c6
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = au
	*(*int32)(unsafe.Add(a, uint32(A+8))) = at
	*(*int32)(unsafe.Add(a, uint32(A+4))) = as
	a6 = A
	goto g
B:
	P = 0
	dk = m.G1
	if dk == 2 {
		goto aq
	}
	aw = Z
	Q = 3169
	R = P
	ax = d
	ay = o
	B = f
	a7 = P
ar:
	dw = m.G1
	if dw == 2 {
		goto as
	}
	az = P
at:
	dD = m.G1
	if dD == 0 {
		goto au
	}
	aA = aw
	C = a7
av:
	dF = m.G1
	a9 = 0
	if base.B2i32(dF == a9)|base.B2i32(az == a9) != 0 {
		goto aw
	}
	D = R
ax:
	dI = m.G1
	if dI == 0 {
		goto ay
	}
	aB = aA
	aC = Q
az:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(az == 1) != 0 {
		goto aA
	}
	bd = B
aB:
	dN = m.G1
	if dN == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dX = m.G1
	if dX == 1 {
		q = f
		r = o
		s = d
		t = 3
		goto a
	}
	bj = bi
	goto C
aq:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 28
	do = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(g)))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+16))
	du = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aw = dp
	Q = dq
	R = dr
	ax = ds
	ay = dt
	B = du
	a7 = dv
	goto ar
i:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = bh
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 28
	bi = 0
	goto h
as:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	az = dC
	goto at
au:
	dE = m.G0
	h = dE - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aw
	a8 = B & 1
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a8
	aA = a8
	C = h
	goto av
aw:
	ba = 0
	m.StepsLeft = b - 1
	dG = Fn7965(m, ax, ay, ba, -1)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		be = aA
		bf = Q
		bg = R
		bh = ba
		goto i
	}
	D = dG
	goto ax
ay:
	if B&2 != 0 {
		goto aD
	}
aE:
	bb = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bb
	aB = C + 8
	aC = bb
	goto az
aD:
	dJ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = dJ | 262144
	goto aE
aA:
	m.StepsLeft = b - 1
	dL = Fn10944(m, 4949, aB, D, aC)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dM = m.G1
	if dM == bc {
		be = aB
		bf = aC
		bg = D
		bh = bc
		goto i
	}
	bd = dL
	goto aB
aC:
	m.G0 = C + 32
	bi = bd
	goto h
D:
	dZ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	j = dZ
	S = d0 & 4
	goto E
F:
	if S != 0 {
		aE = j
		goto J
	}
	if !(uint32(j) <= 1073741823) {
		goto G
	}
	bk = 1
	m.StepsLeft = b
	return j<<(uint(bk)%32) | bk
H:
	bl = 0
	d3 = m.G1
	if d3 == 2 {
		goto aF
	}
	T = j
	bn = bl
aG:
	ea = m.G1
	if ea == 2 {
		goto aH
	}
	bo = bl
aI:
	eh = m.G1
	if eh == 0 {
		goto aJ
	}
	U = bn
aK:
	ej = m.G1
	bp = 0
	if base.B2i32(ej == bp)|base.B2i32(bo == bp) != 0 {
		goto aL
	}
	p = U
aM:
	em = m.G1
	if em == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ex = m.G1
	if ex == 1 {
		q = j
		r = S
		s = d
		t = 4
		goto a
	}
	bu = bt
	goto I
aF:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 8
	d7 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	T = d8
	bn = d9
	goto aG
aO:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = 0
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = T
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = U
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 8
	bt = 0
	goto j
aH:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bo = eg
	goto aI
aJ:
	ei = *(*int32)(unsafe.Add(a, _consts[31]))
	U = ei
	goto aK
aL:
	aD = 1
	m.StepsLeft = b - 1
	ek = Fn4097(m, U, aD, aD)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == aD {
		goto aO
	}
	p = ek
	goto aM
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if bq&16384 != 0 {
		goto aP
	}
	en = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(en))) = T
	br = 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = br
	bt = p
	goto j
aP:
	*(*int32)(unsafe.Add(a, uint32(p))) = bq&-16744449 | 32768
	br = T
	goto aQ
K:
	m.StepsLeft = b
	return aE
L:
	bv = 1
	eA = m.G1
	if eA == 2 {
		goto aR
	}
	W = V
	aI = bv
	aJ = bv
aS:
	eI = m.G1
	if eI == 2 {
		goto aT
	}
	aK = 0
aU:
	eP = m.G1
	bw = 0
	if base.B2i32(eP == bw)|base.B2i32(aK == bw) != 0 {
		goto aV
	}
	aL = W
aW:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(aK == 1) != 0 {
		goto aX
	}
aY:
	eU = m.G1
	if eU == 0 {
		goto aZ
	}
a0:
	e4 = m.G1
	if e4 == 1 {
		q = V
		r = aF
		s = aG
		t = 5
		goto a
	}
	goto M
aR:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 12
	eE = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(aH)))
	eG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	W = eF
	aI = eG
	aJ = eH
	goto aS
k:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = bz
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = by
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aJ
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 12
	goto a0
aT:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	aK = eO
	goto aU
aV:
	m.StepsLeft = b - 1
	eQ = Fn10703(m, W, aI, aJ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		by = W
		bz = 0
		goto k
	}
	aL = eQ
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5130(m, aL)
	a = m.M
	b = m.StepsLeft
	bx = 1
	eT = m.G1
	if eT == bx {
		by = aL
		bz = bx
		goto k
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bJ, bK, bL, bM, bN, t, bO, bP, bQ, bR, bS, u, i, ac, aT int32
	var j, bT, bU, bV, bW, bX, bY, bZ, d, b0, v, b1, H, b2, b3, I int32
	var k, b4, aU, ad, b5, b6, b7, b8, b9, J, ca, cb, cc, cd, ae, af int32
	var ag, ah, ce, cf, cg, ch, ci, cj, ck, cl, aV, aW, cm, cn, w, co int32
	var cp, cq, cr, cs, ct, cu, K, cv, cw, cx, aX, cy, x, cz, cA, aY int32
	var ai, aZ, cB, a0, a1, L, cC, y, cD, cE, cF, cG, cH, z, cI, cJ int32
	var cK, cL, cM, A, l, a2, a3, aj, cN, cO, cP, cQ, cR, cS, cT, N int32
	var cU, cV, a4, cW, cX, ak, c, cY, O, cZ, a5, c0, c1, P, c2, c3 int32
	var Q, c4, c5, a6, c6, al, c7, c8, c9, am, an, ao, da, a7, db, dc int32
	var dd, ap, aq, ar, as, at, de, df, dg, dh, di, dj, B, dk, dl, dm int32
	var a8, dn, do, au, av, aw, dp, R, dq, dr, ds, dt, du, S, dv, dw int32
	var dx, dy, ax, ay, az, aA, dz, dA, dB, dC, dD, dE, dF, dG, a9, ba int32
	var dH, dI, C, dJ, dK, dL, dM, dN, dO, dP, T, dQ, dR, dS, bb, dT int32
	var bc, dU, dV, bd, aB, be, dW, bf, dX, bg, bh, bi, e, aC, n, dY int32
	var dZ, bj, aD, bk, d0, d1, bl, U, D, d2, bm, d3, d4, d5, aE, bn int32
	var d6, bo, V, d7, W, d8, d9, ea, eb, ec, f, ed, ee, ef, eg, eh int32
	var ei, ej, aF, X, Y, aG, aH, Z, bp, ek, el, em, en, eo, ep, eq int32
	var aI, er, es, g, bq, aJ, E, et, br, bs, eu, ev, F, ew, ex, bt int32
	var aK, aL, ey, ez, bu, eA, eB, bv, bw, bx, by, eC, eD, eE, eF, eG int32
	var eH, h, eI, eJ, eK, eL, eM, bz, bA, aM, bB, bC, bD, eN, bE, eO int32
	var eP, eQ, eR, eS, aN, eT, eU, eV, aa, aO, aP, eW, eX, eY, eZ, e0 int32
	var e1, e2, aQ, e3, bF, e4, e5, aR, e6, bG, e7, e8, bH, bI, e9, fa int32
	var fb, fc, fd, fe, aS, ff, fg, fh, fi, fj, o, p, q, r, s, fk int32
	var fl, fm, fn, fo, fp, G, fq, fr, fs int32
	_, _ = db, ez
	ab = 0
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	u = l0
	i = l1
	ac = l2
	aT = ab
	j = ab
l:
	bT = m.G1
	if bT == 2 {
		goto m
	}
	d = ab
n:
	b0 = m.G1
	if b0 != 0 {
		goto o
	}
	v = base.B2i32(2 <= uint32(u))
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	H = u
r:
	b2 = m.G1
	if b2 == 0 {
		goto s
	}
	I = H
	k = v
t:
	b4 = m.G1
	aU = 0
	if base.B2i32(b4 == aU)|base.B2i32(d == aU) != 0 {
		goto u
	}
	x = I
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	L = i
x:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	do = m.G1
	if do == 0 {
		e = x
		aC = L
		n = k
		goto c
	}
	au = x
	av = L
	aw = k
A:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	bc = au
C:
	dU = m.G1
	if dU == 0 {
		goto D
	}
	bh = av
	bi = aw
E:
	e = bc
	aC = bh
	n = bi
c:
	dY = m.G1
	if dY == 0 {
		goto F
	}
	U = aC
	D = j
G:
	d2 = m.G1
	if D != 0 {
		goto H
	}
	bm = 1
I:
	if bm != 0 {
		goto J
	}
	V = U
K:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	eM = m.G1
	if eM == 0 {
		goto N
	}
	aM = e
	bB = V
	bC = n
	bD = D
O:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	fj = m.G1
	if fj == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = bO
	i = bS
	ac = bP
	aT = bQ
	j = bR
	goto l
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = s
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = r
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	m.StepsLeft = b
	return 0
m:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	d = bZ
	goto n
o:
	v = aT
	goto p
q:
	if v != 0 {
		aM = u
		bB = i
		bC = v
		bD = j
		goto O
	}
	H = base.B2i32(u == 0)
	goto r
s:
	if H != 0 {
		au = H
		av = i
		aw = v
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	I = b3
	k = 2210
	goto t
u:
	ad = 0
	b5 = m.G1
	if b5 == 2 {
		goto S
	}
	ae = 10
	af = I
	ag = ad
	ah = ad
T:
	ce = m.G1
	cf = m.G1
	if cf == 2 {
		goto U
	}
	aV = ad
V:
	if base.B2i32(ce == 0)|base.B2i32(aV == 0) != 0 {
		goto W
	}
	w = ah
X:
	co = m.G1
	if co == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cy = m.G1
	if cy == 1 {
		o = I
		p = i
		q = k
		r = j
		s = 0
		goto a
	}
	x = aX
	goto v
S:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 16
	b9 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(J)))
	cb = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ae = ca
	af = cb
	ag = cc
	ah = cd
	goto T
Z:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ah
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aX = 0
	goto d
U:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aV = cl
	goto V
W:
	aW = 0
	m.StepsLeft = b - 1
	cm = Fn5522(m, aW, 20506, 16)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto Z
	}
	w = cm
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ag
	*(*int32)(unsafe.Add(a, uint32(w+8))) = af
	*(*int32)(unsafe.Add(a, uint32(w+4))) = ae
	aX = w
	goto d
w:
	cA = m.G0
	aY = 16
	ai = cA - aY
	m.G0 = ai
	m.StepsLeft = b - 1
	aZ = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aZ
	cB = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn10684(m, cB)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + aY
	a1 = base.B2i32(base.B2i32(a0 != 0) == 0)
	if base.B2i32(a0 != 0) == 0 {
		e = x
		aC = a1
		n = k
		goto c
	}
	L = a1
	goto x
y:
	y = 0
	cD = m.G1
	if cD == 2 {
		goto aa
	}
	A = 16899435
	l = y
	a2 = y
	a3 = y
	aj = y
ab:
	cN = m.G1
	if cN == 2 {
		goto ac
	}
	N = y
ad:
	cU = m.G1
	if cU == 0 {
		goto ae
	}
	ak = a2
	c = a3
af:
	cY = m.G1
	if cY == 0 {
		goto ag
	}
	O = ak
ah:
	cZ = m.G1
	a5 = 0
	if base.B2i32(cZ == a5)|base.B2i32(N == a5) != 0 {
		goto ai
	}
	P = O
aj:
	c2 = m.G1
	if c2 == 0 {
		goto ak
	}
	Q = aj
al:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(N == 1) != 0 {
		goto am
	}
	al = l
an:
	c7 = m.G1
	if c7 == 0 {
		goto ao
	}
	am = A
	an = al
	ao = P
ap:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(N == 2) != 0 {
		goto aq
	}
e:
	dd = m.G1
	if dd == 0 {
		goto ar
	}
f:
	a8 = 1
	dn = m.G1
	if dn == a8 {
		o = x
		p = L
		q = k
		r = j
		s = a8
		goto a
	}
	goto z
aa:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	cJ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = cI
	l = cM
	a2 = cJ
	a3 = cK
	aj = cL
	goto ab
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = at
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ap
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = as
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	goto f
ac:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	N = cT
	goto ad
ae:
	cV = m.G0
	a4 = cV - 16
	m.G0 = a4
	m.StepsLeft = b - 1
	cW = Fn10879(m)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ak = base.B2i32(cX == 2)
	c = a4
	goto af
ag:
	if ak != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	O = c + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	c0 = Fn11001(m, O)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		ap = A
		aq = l
		ar = O
		as = aj
		at = 0
		goto b
	}
	P = c0
	goto aj
ak:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = c3
	goto al
am:
	m.StepsLeft = b - 1
	c5 = Fn4967(m, 0, P, Q, A, l)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	c6 = m.G1
	if c6 == a6 {
		ap = A
		aq = l
		ar = P
		as = Q
		at = a6
		goto b
	}
	al = c5
	goto an
ao:
	c8 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	c9 = *(*int32)(unsafe.Add(a, _consts[37]))
	am = c8
	an = c9
	ao = c + 12
	goto ap
aq:
	a7 = 1
	m.StepsLeft = b - 1
	db = Fn10856(m, am, an, a7, ao)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == a7 {
		ap = am
		aq = an
		ar = ao
		as = Q
		at = 2
		goto b
	}
	goto e
ar:
	m.G0 = c + 16
	goto f
B:
	R = 0
	dq = m.G1
	if dq == 2 {
		goto as
	}
	ax = 10
	ay = R
	az = R
	aA = R
at:
	dz = m.G1
	dA = m.G1
	if dA == 2 {
		goto au
	}
	a9 = R
av:
	if base.B2i32(dz == 0)|base.B2i32(a9 == 0) != 0 {
		goto aw
	}
	C = aA
ax:
	dJ = m.G1
	if dJ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dT = m.G1
	if dT == 1 {
		o = au
		p = av
		q = aw
		r = j
		s = 2
		goto a
	}
	bc = bb
	goto C
as:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	dw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(S)+12))
	ax = dv
	ay = dw
	az = dx
	aA = dy
	goto at
az:
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = ba
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 4
	dP = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(T))) = ax
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aA
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 16
	bb = 0
	goto g
au:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	a9 = dG
	goto av
aw:
	ba = 0
	m.StepsLeft = b - 1
	dH = Fn5522(m, ba, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		goto az
	}
	C = dH
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = az
	*(*int32)(unsafe.Add(a, uint32(C+8))) = ay
	*(*int32)(unsafe.Add(a, uint32(C+4))) = ax
	bb = C
	goto g
D:
	dV = m.G0
	bd = 16
	aB = dV - bd
	m.G0 = aB
	m.StepsLeft = b - 1
	be = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = be
	dW = *(*int32)(unsafe.Add(a, uint32(be+8)))
	m.StepsLeft = b - 1
	bf = Fn10684(m, dW)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + bd
	dX = base.B2i32(bf != 0)
	if bf != 0 {
		goto aA
	}
	bg = 2212
aB:
	bh = dX
	bi = bg
	goto E
aA:
	bg = 2211
	goto aB
F:
	dZ = m.G0
	bj = 16
	aD = dZ - bj
	m.G0 = aD
	m.StepsLeft = b - 1
	bk = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bk
	d0 = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	d1 = Fn10684(m, d0)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + bj
	bl = 0
	U = bl
	D = base.B2i32(base.B2i32(d1 != 0) == bl)
	goto G
H:
	bm = d2
	goto I
J:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 3) != 0 {
		goto aC
	}
	aE = U
aD:
	if aE != 0 {
		goto aE
	}
	bn = 0
aF:
	d6 = m.G1
	if d6 != 0 {
		goto aG
	}
	bo = bn
aH:
	V = bo
	goto K
aC:
	m.StepsLeft = b - 1
	d4 = Fn7979(m)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		o = e
		p = U
		q = n
		r = D
		s = 3
		goto a
	}
	aE = d4
	goto aD
aE:
	bn = 2
	goto aF
aG:
	bo = aE
	goto aH
L:
	W = 0
	d8 = m.G1
	if d8 == 2 {
		goto aI
	}
	aF = ac
	X = 3169
	Y = W
	aG = n
	aH = e
	Z = V
	bp = W
aJ:
	ek = m.G1
	if ek == 2 {
		goto aK
	}
	aI = W
aL:
	er = m.G1
	if er == 0 {
		goto aM
	}
	aJ = aF
	E = bp
aN:
	et = m.G1
	br = 0
	if base.B2i32(et == br)|base.B2i32(aI == br) != 0 {
		goto aO
	}
	F = Y
aP:
	ew = m.G1
	if ew == 0 {
		goto aQ
	}
	aK = aJ
	aL = X
aR:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aI == 1) != 0 {
		goto aS
	}
aT:
	eB = m.G1
	if eB == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eL = m.G1
	if eL == 1 {
		o = e
		p = V
		q = n
		r = D
		s = 4
		goto a
	}
	goto M
aI:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 28
	ec = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(f)))
	ee = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(f)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aF = ed
	X = ee
	Y = ef
	aG = eg
	aH = eh
	Z = ei
	bp = ej
	goto aJ
i:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = by
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 28
	goto h
aK:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aI = eq
	goto aL
aM:
	es = m.G0
	g = es - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aF
	bq = Z & 1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bq
	aJ = bq
	E = g
	goto aN
aO:
	bs = 0
	m.StepsLeft = b - 1
	eu = Fn7965(m, aG, aH, bs, -1)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		bv = aJ
		bw = X
		bx = Y
		by = bs
		goto i
	}
	F = eu
	goto aP
aQ:
	if Z&2 != 0 {
		goto aV
	}
aW:
	bt = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = bt
	aK = E + 8
	aL = bt
	goto aR
aV:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ex | 262144
	goto aW
aS:
	m.StepsLeft = b - 1
	ez = Fn10944(m, 4949, aK, F, aL)
	a = m.M
	b = m.StepsLeft
	bu = 1
	eA = m.G1
	if eA == bu {
		bv = aK
		bw = aL
		bx = F
		by = bu
		goto i
	}
	goto aT
aU:
	m.G0 = E + 32
	goto h
N:
	bz = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bz == 10 {
		goto aX
	}
	bA = bz
aY:
	m.StepsLeft = b
	return bA
aX:
	bA = 0
	goto aY
P:
	bE = 0
	eO = m.G1
	if eO == 2 {
		goto aZ
	}
	aa = aM
	aO = bE
	aP = 1
a0:
	eW = m.G1
	if eW == 2 {
		goto a1
	}
	aQ = bE
a2:
	e3 = m.G1
	bF = 0
	if base.B2i32(e3 == bF)|base.B2i32(aQ == bF) != 0 {
		goto a3
	}
	aR = aa
a4:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(aQ == 1) != 0 {
		goto a5
	}
a6:
	e8 = m.G1
	if e8 == 0 {
		goto a7
	}
a8:
	fi = m.G1
	if fi == 1 {
		o = aM
		p = bB
		q = bC
		r = bD
		s = 5
		goto a
	}
	goto Q
aZ:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	eU = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aa = eT
	aO = eU
	aP = eV
	goto a0
j:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = bI
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aP
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	goto a8
a1:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	aQ = e2
	goto a2
a3:
	m.StepsLeft = b - 1
	e4 = Fn10703(m, aa, aO, aP)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		bH = aa
		bI = 0
		goto j
	}
	aR = e4
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5130(m, aR)
	a = m.M
	b = m.StepsLeft
	bG = 1
	e7 = m.G1
	if e7 == bG {
		bH = aR
		bI = bG
		goto j
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, c, o int32
	var p, q, L, h, i, al, am, an, ao, ap, aq, ar, j, as, f, at int32
	var au, N, O, D, r, g, av, s, E, F, aw, P, ax, ay, Q, az int32
	var R, aA, S, G, aB, T, t, u, aC, k, aD, aE, U, aF, H, aG int32
	var I, J, aH, aI, V, W, aJ, X, Y, K, aK, l, v, w, x, aL int32
	var aM, aN, y, z, A, B, C, aO, aP, aQ, aR, aS, aT, e, aU, aV int32
	var aW int32
	n = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	c = l0
	o = l1
	p = l2
	q = l3
	L = n
	h = n
	i = n
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	j = n
f:
	as = m.G1
	if as != 0 {
		goto g
	}
	f = base.B2i32(c == 0)
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	D = f
	r = h
	g = i
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	F = D
l:
	aw = m.G1
	P = 0
	if base.B2i32(aw == P)|base.B2i32(j == P) != 0 {
		goto m
	}
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	Q = F
p:
	az = m.G1
	if az == 0 {
		goto q
	}
	t = Q
	u = r
r:
	aC = m.G1
	if aC == 0 {
		goto s
	}
	k = t
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
	H = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	J = H
x:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	V = J
	W = k
A:
	aJ = m.G1
	if aJ != 0 {
		goto B
	}
	X = o
C:
	Y = V
	K = X
D:
	aK = m.G1
	if aK == 0 {
		goto E
	}
	l = Y
	v = K
	w = u
	x = g
b:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	aN = m.G1
	if aN == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ae
	o = ak
	p = af
	q = ag
	L = ah
	h = ai
	i = aj
	goto d
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = C
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 28
	m.StepsLeft = b
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	j = ar
	goto f
g:
	f = L
	goto h
i:
	if f != 0 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	if c&3 != 0 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if au&31 != 12 {
		l = c
		v = f
		w = h
		x = i
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+16)))
	O = N & -2
	D = O
	r = N
	g = O
	goto j
k:
	s = D
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 19357624 {
		Q = s
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if E != 0 {
		s = E
		goto I
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn4999(m, g, 19357624)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = c
		z = F
		A = r
		B = g
		C = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	R = c + 20
	if r&1 == 0 {
		goto J
	}
	S = R
K:
	m.StepsLeft = b - 1
	G = Fn3917(m, p, q)
	a = m.M
	b = m.StepsLeft
	if G == 2 {
		goto L
	}
	T = G
M:
	t = T & -3
	u = G
	goto r
J:
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	S = aA
	goto K
L:
	aB = *(*int32)(unsafe.Add(a, uint32(S+4)))
	T = aB
	goto M
s:
	if t != 0 {
		V = c
		W = t
		goto A
	}
	k = 0
	goto t
u:
	m.StepsLeft = b - 1
	aE = Fn4920(m, c, o)
	a = m.M
	b = m.StepsLeft
	U = 1
	aF = m.G1
	if aF == U {
		y = c
		z = k
		A = u
		B = g
		C = U
		goto a
	}
	H = aE
	goto v
w:
	I = H & -3
	if I != 0 {
		Y = I
		K = k
		goto D
	}
	J = I
	goto x
y:
	m.StepsLeft = b - 1
	Fn3904(m, p, q, 6)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		y = J
		z = k
		A = u
		B = g
		C = 2
		goto a
	}
	goto z
B:
	X = W
	goto C
E:
	m.StepsLeft = b
	return K
F:
	m.StepsLeft = b - 1
	Fn5000(m, l, 16778307)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		y = l
		z = v
		A = w
		B = x
		C = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5096(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aW, aX, aY, aZ, a0, e, a1, a2, a3, a4, a5, a6, a7, p, f int32
	var h, ah, ai, aj, N, a8, a9, ba, bb, bc, bd, be, i, bf, bg, ak int32
	var al, bh, am, an, ao, ap, bi, O, bj, c, P, bk, bl, q, C, bm int32
	var aq, j, bn, bo, bp, bq, br, r, bs, bt, bu, bv, bw, k, ar, as int32
	var at, au, bx, by, bz, bA, bB, bC, bD, av, bE, bF, Q, D, bG, bH int32
	var aw, ax, R, S, s, T, ay, bI, E, bJ, bK, az, aA, F, G, bL int32
	var aB, bM, aC, bN, bO, aD, bP, bQ, bR, U, aE, bS, bT, aF, t, bU int32
	var bV, bW, bX, bY, bZ, b0, u, b1, b2, b3, aG, b4, l, b5, b6, n int32
	var b7, b8, aH, b9, d, ca, cb, H, cc, cd, ce, aI, aJ, aK, aL, cf int32
	var cg, aM, V, ch, aN, ci, cj, ck, cl, cm, I, cn, co, cp, cq, W int32
	var X, v, aO, cr, cs, ct, cu, cv, cw, cx, aP, cy, cz, Y, Z, cA int32
	var aQ, cB, cC, aR, cD, cE, cF, cG, cH, cI, cJ, J, cK, cL, cM, aS int32
	var cN, aT, cO, cP, cQ, aa, ab, ac, cR, cS, cT, cU, cV, cW, K, cX int32
	var cY, cZ, c0, ad, ae, af, ag, c1, c2, c3, c4, c5, c6, c7, c8, aU int32
	var aV, c9, da, db, dc, dd, de, df, dg, dh, L, di, dj, dk, dl, dm int32
	var dn, w, x, y, z, A, B, do, dp, dq, dr, ds, dt, g, du, dv int32
	var dw int32
	_ = c9
	o = 0
	aW = m.G1
	if aW == 2 {
		goto h
	}
	p = l0
	f = l1
	h = l2
	ah = o
	ai = o
	aj = o
	N = o
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	i = o
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	c = ah
	P = ai
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	q = P
	C = aj
o:
	bm = m.G1
	aq = 0
	if base.B2i32(bm == aq)|base.B2i32(i == aq) != 0 {
		goto p
	}
	l = C
q:
	b5 = m.G1
	if b5 == 0 {
		goto r
	}
	n = N
s:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	d = h
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	H = p
w:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
y:
	ce = m.G1
	if ce == 0 {
		goto z
	}
	V = H
A:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	aT = V
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	aa = aT
	ab = f
	ac = d
E:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
G:
	dm = m.G1
	if dm == 0 {
		goto H
	}
c:
	dn = m.G1
	if dn == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = a1
	f = a7
	h = a2
	ah = a3
	ai = a4
	aj = a5
	N = a6
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = B
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = A
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 28
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	i = be
	goto k
l:
	bg = m.G0
	ak = 16
	al = bg - ak
	m.G0 = al
	bh = m.G0
	am = *(*int32)(unsafe.Add(a, _consts[39]))
	if am != 0 {
		O = am
		goto d
	}
	an = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(bh-ak)+12)) = an
	ao = 0
	ap = *(*int32)(unsafe.Add(a, uint32(an+28)))
	if ap == ao {
		O = ao
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	O = bi
d:
	bj = *(*int32)(unsafe.Add(a, uint32(O+312)))
	c = al
	P = base.B2i32(bj&-3 == 0)
	goto m
n:
	if P != 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	q = bl
	C = c + 12
	goto o
p:
	j = 0
	bn = m.G1
	if bn == 2 {
		goto K
	}
	k = C
	ar = j
	as = j
	at = j
	au = j
L:
	bx = m.G1
	if bx == 2 {
		goto M
	}
	av = j
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	R = ar
	S = as
	s = at
	T = au
	ay = j
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	F = R
	G = S
R:
	bL = m.G1
	if G != 0 {
		goto S
	}
	aB = 1
T:
	if aB != 0 {
		goto U
	}
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
	aF = s
X:
	t = aF
b:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b4 = m.G1
	if b4 == 1 {
		w = p
		x = f
		y = h
		z = C
		A = N
		B = 0
		goto a
	}
	l = aG
	goto q
K:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 20
	br = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	bt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k = bs
	ar = bw
	as = bv
	at = bt
	au = bu
	goto L
Z:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = T
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	aG = 0
	goto e
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	av = bD
	goto N
O:
	bF = m.G0
	Q = bF - 16
	m.G0 = Q
	D = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	bH = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aw = bG + bH<<2
	ax = *(*int32)(unsafe.Add(a, uint32(D+8)))
	R = ax
	S = aw
	s = 0
	T = Q
	ay = base.B2i32(uint32(aw) <= uint32(ax))
	goto P
Q:
	if ay == 0 {
		goto aa
	}
ab:
	if k == 0 {
		t = s
		goto b
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	t = aA
	goto b
ac:
	F = E
	G = base.B2i32(k == 0)
	goto R
aa:
	E = R
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E+16)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK&128 == 0 {
		goto ac
	}
	az = E + 28
	if uint32(az) < uint32(S) {
		E = az
		goto ad
	}
	goto ab
S:
	aB = bL
	goto T
U:
	bM = m.G1
	aC = 0
	if base.B2i32(bM == aC)|base.B2i32(av == aC) != 0 {
		goto ae
	}
	aD = G
af:
	bP = m.G1
	if bP == 0 {
		goto ag
	}
ah:
	goto V
ae:
	m.StepsLeft = b - 1
	bN = Fn11278(m, F)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto Z
	}
	aD = bN
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	goto ah
W:
	bR = *(*int32)(unsafe.Add(a, uint32(F+8)))
	m.StepsLeft = b - 1
	U = Fn7028(m, bR)
	a = m.M
	b = m.StepsLeft
	if U == 2 {
		t = s
		goto b
	}
	aE = U + 16
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(U)+1)))
	if bS&32 == 0 {
		t = aE
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bT
	goto X
Y:
	m.G0 = T + 16
	aG = t
	goto e
r:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = b6
	goto s
t:
	m.StepsLeft = b - 1
	b8 = Fn4967(m, p, l, n, f, h)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b9 = m.G1
	if b9 == aH {
		w = p
		x = f
		y = h
		z = l
		A = n
		B = aH
		goto a
	}
	d = b8
	goto u
v:
	cb = *(*int32)(unsafe.Add(a, uint32(d+12)))
	H = cb - 1
	goto w
x:
	m.StepsLeft = b - 1
	Fn9429(m, d, H)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		w = H
		x = f
		y = d
		z = l
		A = n
		B = 2
		goto a
	}
	goto y
z:
	aI = *(*int32)(unsafe.Add(a, _consts[41]))
	if aI == 0 {
		goto ai
	}
	aK = aI
aj:
	if uint32(q) <= 76 {
		goto ak
	}
	aL = 0
al:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<1)+uint32(_consts[42]))))
	cg = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	m.StepsLeft = b - 1
	aM = Fn12460(m, cf+20056176, cg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	V = aM
	goto A
ai:
	aJ = 20306372
	*(*int32)(unsafe.Add(a, _consts[41])) = aJ
	aK = aJ
	goto aj
ak:
	aL = q
	goto al
B:
	aN = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	W = d
	X = 17001683
	v = c
	aO = aN
an:
	cr = m.G1
	if cr == 2 {
		goto ao
	}
	aP = aN
ap:
	cy = m.G1
	if cy == 0 {
		goto aq
	}
	Z = aO
ar:
	cA = m.G1
	aQ = 0
	if base.B2i32(cA == aQ)|base.B2i32(aP == aQ) != 0 {
		goto as
	}
	aR = v
at:
	cD = m.G1
	if cD == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cN = m.G1
	if cN == 1 {
		w = V
		x = f
		y = d
		z = l
		A = n
		B = 3
		goto a
	}
	aT = aS
	goto C
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	co = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	W = cn
	X = co
	v = cp
	aO = cq
	goto an
av:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = W
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Z
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	aS = 0
	goto f
ao:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aP = cx
	goto ap
aq:
	cz = m.G0
	Y = cz - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = v
	Z = Y
	goto ar
as:
	m.StepsLeft = b - 1
	cB = Fn9272(m, W, X, v)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto av
	}
	aR = cB
	goto at
au:
	m.G0 = Z + 16
	aS = aR
	goto f
D:
	cP = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	cQ = *(*int32)(unsafe.Add(a, _consts[37]))
	aa = cQ
	ab = cP
	ac = c + 12
	goto E
F:
	cS = m.G1
	if cS == 2 {
		goto aw
	}
	ad = ab
	ae = aa
	af = 1
	ag = ac
ax:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto ay
	}
	aU = 0
az:
	if base.B2i32(c1 == 0)|base.B2i32(aU == 0) != 0 {
		goto aA
	}
aB:
	db = m.G1
	if db == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dl = m.G1
	if dl == 1 {
		w = aa
		x = ab
		y = ac
		z = l
		A = n
		B = 4
		goto a
	}
	goto G
aw:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(K)))
	cY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ad = cX
	ae = cY
	af = cZ
	ag = c0
	goto ax
aC:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ag
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	goto g
ay:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aU = c8
	goto az
aA:
	aV = 1
	m.StepsLeft = b - 1
	c9 = Fn10770(m, ad, ae, af, ag, aV)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == aV {
		goto aC
	}
	goto aB
H:
	*(*int32)(unsafe.Add(a, _consts[40])) = q
	goto c
I:
	m.G0 = c + 16
	goto J
}
func Fn5289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bK, bL, bM, bN, bO, f, bP, bQ, bR, bS, bT, bU, bV, bW, l int32
	var aV, aW, aX, aY, ai, aj, aZ, bX, bY, bZ, b0, b1, b2, b3, x, b4 int32
	var y, z, a0, b5, A, b6, a1, ak, B, al, n, am, an, b7, a2, C int32
	var b8, b9, ca, cb, cc, D, cd, ce, cf, cg, q, a3, a4, E, ch, ci int32
	var cj, ck, cl, cm, cn, F, co, cp, a5, G, r, cq, s, cr, a6, a7 int32
	var cs, ct, ao, cu, H, a8, cv, cw, I, J, cx, cy, a9, cz, ba, K int32
	var bb, bc, cA, bd, ap, aq, cB, cC, L, cD, cE, cF, be, bf, cG, ar int32
	var as, at, au, cH, cI, cJ, cK, cL, cM, N, cN, cO, cP, bg, cQ, O int32
	var cR, t, P, av, aw, cS, Q, cT, cU, cV, cW, cX, o, cY, cZ, c0 int32
	var c1, c2, c3, ax, i, R, bh, bi, bj, c4, c5, c6, c7, c8, c9, da int32
	var bk, db, dc, ay, az, aA, dd, bl, aB, g, bm, S, de, df, aC, dg int32
	var T, dh, bn, aD, di, U, dj, dk, dl, bo, dm, bp, aE, V, dn, do int32
	var aF, dp, dq, dr, ds, dt, du, dv, p, dw, dx, dy, bq, br, dz, c int32
	var dA, dB, bs, dC, bt, dD, dE, aG, aH, dF, W, dG, dH, dI, dJ, dK int32
	var X, dL, dM, dN, dO, u, bu, bv, Y, dP, dQ, dR, dS, dT, dU, dV int32
	var Z, dW, dX, bw, aa, v, dY, w, dZ, bx, by, d0, d1, aI, d2, ab int32
	var bz, d3, d4, ac, ad, d5, d6, bA, d7, bB, ae, bC, bD, d8, bE, aJ int32
	var aK, d9, ea, af, eb, ec, ed, bF, bG, ee, aL, aM, aN, aO, ef, eg int32
	var eh, ei, ej, ek, ag, el, em, en, bH, eo, d, ep, eq, ah, bI, er int32
	var j, k, es, bJ, aP, et, aQ, aR, aS, aT, aU, eu, ev, ew, ex, ey int32
	var ez, h, eA, eB, eC int32
	e = 0
	bK = m.G1
	if bK == 2 {
		goto l
	}
	l = l0
	aV = e
	aW = e
	aX = e
	aY = e
	ai = e
	aj = e
	aZ = e
m:
	bX = m.G1
	if bX == 2 {
		goto n
	}
	x = e
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	B = aV
	al = aW
	n = aX
	am = aY
	an = aZ
q:
	b7 = m.G1
	a2 = 0
	if base.B2i32(b7 == a2)|base.B2i32(x == a2) != 0 {
		goto r
	}
	O = al
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	t = ai
u:
	P = B
	av = O
	aw = aj
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(x == 1) != 0 {
		goto w
	}
	c = P
x:
	dA = m.G1
	if dA == 0 {
		goto y
	}
	aG = av
	aH = aw
z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(x == 2) != 0 {
		goto A
	}
	d = aG
B:
	ep = m.G1
	if ep == 0 {
		goto C
	}
D:
	j = c
	k = d
a:
	es = m.G1
	if es != 0 {
		goto E
	}
	bJ = k
F:
	aP = bJ
e:
	et = m.G1
	if et == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = bP
	aV = bW
	aW = bV
	aX = bQ
	aY = bR
	ai = bS
	aj = bT
	aZ = bU
	goto m
b:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = aU
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aS
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = an
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 32
	m.StepsLeft = b
	return 0
n:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	x = b3
	goto o
p:
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	z = *(*int32)(unsafe.Add(a, uint32(l+4)))
	a0 = l + 8
	b5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if uint32(z) <= uint32(y) {
		ak = y
		goto f
	}
	A = y
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if b6 != 47 {
		ak = A
		goto f
	}
	a1 = A + 1
	if a1 != z {
		A = a1
		goto H
	}
	ak = z
f:
	B = z
	al = a0
	n = y
	am = ak
	an = b5
	goto q
r:
	C = 0
	b8 = m.G1
	if b8 == 2 {
		goto I
	}
	q = n
	a3 = C
	a4 = C
	E = C
J:
	ch = m.G1
	if ch == 2 {
		goto K
	}
	F = C
L:
	co = m.G1
	if co == 0 {
		goto M
	}
	G = a3
	r = a4
N:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	s = G
P:
	cr = m.G1
	a6 = 0
	if base.B2i32(cr == a6)|base.B2i32(F == a6) != 0 {
		goto Q
	}
	ao = q
R:
	cu = m.G1
	if cu == 0 {
		K = ao
		bb = s
		bc = E
		goto S
	}
	H = ao
	a8 = s
T:
	cv = m.G1
	if cv == 0 {
		goto U
	}
	I = a8
	J = E
V:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(F == 1) != 0 {
		goto W
	}
	ba = H
X:
	K = ba
	bb = I
	bc = J
S:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	ap = bb
	aq = bc
Z:
	cB = m.G1
	if cB == 0 {
		goto aa
	}
	L = ap
ab:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(F == 2) != 0 {
		goto ac
	}
	be = L
ad:
	bf = be
ae:
	cG = m.G1
	if cG == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cQ = m.G1
	if cQ == 1 {
		aQ = B
		aR = al
		aS = ai
		aT = aj
		aU = 0
		goto b
	}
	O = bg
	goto s
I:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(D)))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	q = cd
	a3 = cg
	a4 = ce
	E = cf
	goto J
c:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = au
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ar
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = at
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	bg = 0
	goto g
K:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	F = cn
	goto L
M:
	cp = m.G0
	a5 = cp - 16
	m.G0 = a5
	G = 0
	r = a5
	goto N
O:
	if G != 0 {
		H = q
		a8 = G
		goto T
	}
	s = r + 12
	goto P
Q:
	a7 = 1
	m.StepsLeft = b - 1
	cs = Fn12404(m, q, s, 20306324, 20306328, a7)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == a7 {
		ar = q
		as = s
		at = E
		au = 0
		goto c
	}
	ao = cs
	goto R
U:
	cw = *(*int32)(unsafe.Add(a, _consts[43]))
	I = r + 12
	J = cw
	goto V
W:
	m.StepsLeft = b - 1
	cy = Fn12431(m, H, I, 20306324, J)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cz = m.G1
	if cz == a9 {
		ar = H
		as = I
		at = J
		au = a9
		goto c
	}
	ba = cy
	goto X
Y:
	bd = -1
	ap = bd
	aq = base.B2i32(K != bd)
	goto Z
aa:
	if aq != 0 {
		cC = *(*int32)(unsafe.Add(a, _consts[44]))
		L = cC
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 44
	bf = ap
	goto ae
ac:
	m.StepsLeft = b - 1
	cE = Fn12396(m, K, L)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ar = K
		as = L
		at = aq
		au = 2
		goto c
	}
	be = cE
	goto ad
af:
	m.G0 = r + 16
	bg = bf
	goto g
t:
	if O != 0 {
		j = B
		k = O
		goto a
	}
	t = n + 1
	goto u
w:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto ag
	}
	ax = am
	i = P
	R = an
	bh = Q
	bi = Q
	bj = Q
ah:
	c4 = m.G1
	if c4 == 2 {
		goto ai
	}
	bk = Q
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
	ay = bh
	az = bi
	aA = bj
al:
	dd = m.G1
	if dd == 0 {
		goto am
	}
	bl = az
	aB = aA
an:
	g = ax
	bm = ay
	S = bl
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto ap
	}
	aC = bm
aq:
	dg = m.G1
	if dg == 0 {
		goto ar
	}
	aD = aC
as:
	di = m.G1
	U = 0
	dj = m.G1
	if base.B2i32(aB&base.B2i32(di == U) == U)&(base.B2i32(dj == U)|base.B2i32(bk == U)) != 0 {
		goto at
	}
	bo = aD
au:
	dm = m.G1
	if dm != 0 {
		goto av
	}
	bp = bo + g
aw:
	aE = S
	V = bp
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
az:
	aF = aE
h:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	br = 1
	dz = m.G1
	if dz == br {
		aQ = P
		aR = av
		aS = t
		aT = aw
		aU = br
		goto b
	}
	c = bq
	goto x
ag:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(o)))
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ax = cY
	i = c3
	R = cZ
	bh = c0
	bi = c1
	bj = c2
	goto ah
aB:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aB
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	bq = 0
	goto i
ai:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bk = da
	goto aj
ak:
	m.StepsLeft = b - 1
	dc = Fn4480(m, R)
	a = m.M
	b = m.StepsLeft
	ay = dc
	az = 0
	aA = base.B2i32(uint32(i) <= uint32(ax))
	goto al
am:
	if aA != 0 {
		aF = az
		goto h
	}
	bl = 0
	aB = base.B2i32(uint32(ay) < 3)
	goto an
ap:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	aC = base.B2i32(df != 47)
	goto aq
ar:
	if aC != 0 {
		aD = 1
		goto as
	}
	T = g + 1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(T) {
		aF = S
		goto h
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	bn = T + 1
	if dh == 47 {
		T = bn
		goto aC
	}
	aE = g
	V = bn - 1
	goto ax
at:
	m.StepsLeft = b - 1
	dk = Fn4527(m, g, i, R)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		goto aB
	}
	bo = dk
	goto au
av:
	bp = g
	goto aw
ay:
	do = base.B2i32(uint32(V) < uint32(i))
	if uint32(V) < uint32(i) {
		g = V
		bm = do
		S = aE
		goto ao
	}
	goto az
aA:
	bq = aF
	goto i
y:
	if c == 0 {
		goto aD
	}
	dB = base.B2i32(c != t)
	if c != t {
		bt = dB
		goto j
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	dC = base.B2i32(bs != 46)
	if bs != 46 {
		bt = dC
		goto j
	}
	j = c
	k = 0
	goto a
aD:
	j = c
	k = 0
	goto a
j:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dE)
	aG = bt
	aH = dD
	goto z
A:
	W = 0
	dG = m.G1
	if dG == 2 {
		goto aE
	}
	u = n
	bu = W
	bv = W
	Y = W
aF:
	dP = m.G1
	if dP == 2 {
		goto aG
	}
	Z = W
aH:
	dW = m.G1
	if dW == 0 {
		goto aI
	}
	aa = bu
	v = bv
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	w = aa
aL:
	dZ = m.G1
	bx = 0
	if base.B2i32(dZ == bx)|base.B2i32(Z == bx) != 0 {
		goto aM
	}
	aI = u
aN:
	d2 = m.G1
	if d2 == 0 {
		ae = aI
		bC = w
		bD = Y
		goto aO
	}
	ab = aI
	bz = w
aP:
	d3 = m.G1
	if d3 == 0 {
		goto aQ
	}
	ac = bz
	ad = Y
aR:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(Z == 1) != 0 {
		goto aS
	}
	bB = ab
aT:
	ae = bB
	bC = ac
	bD = ad
aO:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
	aJ = bC
	aK = bD
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
	af = aJ
aX:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(Z == 2) != 0 {
		goto aY
	}
	bF = af
aZ:
	bG = bF
a0:
	ee = m.G1
	if ee == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eo = m.G1
	if eo == 1 {
		aQ = c
		aR = aG
		aS = t
		aT = aH
		aU = 2
		goto b
	}
	d = bH
	goto B
aE:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 16
	dK = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(X)))
	dM = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	u = dL
	bu = dO
	bv = dM
	Y = dN
	goto aF
d:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aO
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aL
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aN
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	bH = 0
	goto k
aG:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	Z = dV
	goto aH
aI:
	dX = m.G0
	bw = dX - 16
	m.G0 = bw
	aa = 0
	v = bw
	goto aJ
aK:
	if aa != 0 {
		ab = u
		bz = aa
		goto aP
	}
	w = v + 12
	goto aL
aM:
	by = 1
	m.StepsLeft = b - 1
	d0 = Fn12404(m, u, w, 20306324, 20306328, by)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == by {
		aL = u
		aM = w
		aN = Y
		aO = 0
		goto d
	}
	aI = d0
	goto aN
aQ:
	d4 = *(*int32)(unsafe.Add(a, _consts[43]))
	ac = v + 12
	ad = d4
	goto aR
aS:
	m.StepsLeft = b - 1
	d6 = Fn12431(m, ab, ac, 20306324, ad)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d7 = m.G1
	if d7 == bA {
		aL = ab
		aM = ac
		aN = ad
		aO = bA
		goto d
	}
	bB = d6
	goto aT
aU:
	bE = -1
	aJ = bE
	aK = base.B2i32(ae != bE)
	goto aV
aW:
	if aK != 0 {
		ea = *(*int32)(unsafe.Add(a, _consts[44]))
		af = ea
		goto aX
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 44
	bG = aJ
	goto a0
aY:
	m.StepsLeft = b - 1
	ec = Fn12396(m, ae, af)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		aL = ae
		aM = af
		aN = aK
		aO = 2
		goto d
	}
	bF = ec
	goto aZ
a1:
	m.G0 = v + 16
	bH = bG
	goto k
C:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aH)
	if d < 0 {
		goto a2
	}
	er = base.B2i32(d == 0)
	if d == 0 {
		P = c
		av = d
		aw = er
		goto v
	}
	goto D
a2:
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	if eq != 1 {
		j = c
		k = d
		goto a
	}
	ah = 0
	bI = *(*int32)(unsafe.Add(a, _consts[40]))
	switch bI - 44 {
	case 0, 11:
		aP = ah
		goto e
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10:
		j = ah
		k = d
		goto a
	default:
	}
	if bI != 20 {
		j = ah
		k = d
		goto a
	}
	aP = ah
	goto e
E:
	bJ = j
	goto F
G:
	m.StepsLeft = b
	return aP
}
func Fn5356(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bP, bQ, bR, bS, bT, I, bU, bV, bW, bX, d, aX, az, aY, bY int32
	var bZ, b0, b1, b2, b3, b4, e, b5, aZ, a0, aA, t, b6, a1, u, b7 int32
	var b8, b9, ca, cb, g, cc, cd, ce, cf, cg, ch, J, K, L, a2, aB int32
	var a3, ci, cj, ck, cl, cm, cn, co, v, cp, cq, N, O, w, cr, a4 int32
	var cs, ct, P, cu, Q, cv, a5, a6, x, cw, aC, cx, cy, aD, cz, cA int32
	var a7, cB, aE, cC, R, cD, cE, cF, S, cG, h, a8, cH, cI, cJ, T int32
	var cK, U, V, W, cL, cM, cN, cO, cP, cQ, i, cR, cS, cT, a9, cU int32
	var X, cV, y, cW, cX, z, cY, aF, cZ, c0, c1, c2, c3, c4, c5, ba int32
	var c6, c7, c8, c9, da, db, dc, bb, dd, bc, bd, A, be, de, df, bf int32
	var dg, dh, bg, aG, di, dj, dk, dl, dm, dn, bh, do, dp, dq, dr, ds int32
	var bi, bj, dt, Y, du, Z, dv, B, dw, dx, dy, dz, dA, j, dB, dC int32
	var dD, dE, dF, dG, aa, ab, ac, bk, aH, bl, dH, dI, dJ, dK, dL, dM int32
	var dN, C, dO, dP, ad, ae, D, dQ, bm, dR, dS, af, dT, ag, dU, bn int32
	var bo, E, dV, aI, dW, dX, aJ, dY, dZ, bp, d0, aK, d1, ah, d2, d3 int32
	var d4, ai, d5, k, bq, d6, d7, d8, aj, d9, ak, al, am, ea, eb, ec int32
	var ed, ee, ef, l, eg, eh, ei, br, ej, an, ek, el, bs, ao, f, ap int32
	var em, aq, en, eo, ep, eq, er, ar, es, et, eu, ev, c, bt, aL, bu int32
	var ew, ex, ey, ez, eA, eB, eC, aM, eD, eE, bv, as, F, eF, at, bw int32
	var aN, G, eG, bx, by, eH, eI, au, eJ, eK, eL, bz, eM, n, bA, bB int32
	var bC, aO, aP, eN, bD, bE, eO, eP, bF, eQ, eR, bG, bH, bI, eS, eT int32
	var eU, eV, eW, eX, av, eY, eZ, e0, e1, e2, e3, e4, aw, e5, bJ, e6 int32
	var o, aQ, aR, aS, bK, aT, e7, e8, e9, fa, fb, fc, fd, fe, ax, ff int32
	var fg, fh, fi, fj, fk, fl, aU, fm, bL, fn, fo, fp, bM, fq, aV, fr int32
	var bN, fs, ft, fu, fv, fw, bO, fx, fy, fz, fA, fB, fC, aW, fD, p int32
	var q, r, s, fE, fF, fG, fH, fI, fJ, ay, fK, fL, fM int32
	_ = eM
	H = 0
	bP = m.G1
	if bP == 2 {
		goto r
	}
	d = l0
	aX = H
	az = H
	aY = H
s:
	bY = m.G1
	if bY == 2 {
		goto t
	}
	e = H
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	aA = aX
	t = aY
w:
	b6 = m.G1
	a1 = 0
	if base.B2i32(b6 == a1)|base.B2i32(e == a1) != 0 {
		goto x
	}
	X = aA
y:
	cV = m.G1
	if cV != 0 {
		goto z
	}
	y = base.B2i32(0 <= X)
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	z = X
C:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	Y = z
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	Z = y
G:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	an = Y
I:
	ek = m.G1
	if ek == 0 {
		goto J
	}
	bs = d
K:
	ao = bs
	f = an
	ap = Z
L:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
N:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	aw = ao
P:
	e5 = m.G1
	if e5 == 0 {
		goto Q
	}
	bK = aw
	aT = ap
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(e == 5) != 0 {
		goto S
	}
T:
	aW = aT
g:
	fD = m.G1
	if fD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 16
	bT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(I)))
	bV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(I)+4))
	d = bU
	aX = bX
	az = bV
	aY = bW
	goto s
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = s
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = p
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = t
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 16
	m.StepsLeft = b
	return 0
t:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e = b4
	goto u
v:
	aZ = m.G0
	a0 = aZ - 144
	m.G0 = a0
	aA = aZ
	t = a0
	goto w
x:
	u = 0
	b7 = m.G1
	if b7 == 2 {
		goto V
	}
	J = d
	K = 67108868
	L = u
	a2 = u
	aB = u
	a3 = u
W:
	ci = m.G1
	if ci == 2 {
		goto X
	}
	v = u
Y:
	cp = m.G1
	if cp == 0 {
		goto Z
	}
	O = a2
	w = a3
aa:
	cr = m.G1
	a4 = 0
	if base.B2i32(cr == a4)|base.B2i32(v == a4) != 0 {
		goto ab
	}
	P = O
ac:
	cu = m.G1
	if cu != 0 {
		goto ad
	}
	Q = base.B2i32(P != -1)
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	a5 = Q
ag:
	a6 = P
	x = a5
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	aD = a6
aj:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(v == 1) != 0 {
		goto ak
	}
	aE = aD
al:
	cC = m.G1
	if cC == 0 {
		goto am
	}
	R = x
an:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(v == 2) != 0 {
		goto ao
	}
	S = aE
ap:
	cG = m.G1
	if base.B2i32(cG == 0)&base.B2i32(S == -1) != 0 {
		a6 = S
		x = R
		goto ah
	}
	h = S
	a8 = R
aq:
	cH = m.G1
	if base.B2i32(cH == 0)&base.B2i32(2 < uint32(h)) != 0 {
		T = h
		goto d
	}
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(v == 3) != 0 {
		goto ar
	}
as:
	T = h
d:
	cK = m.G1
	if cK == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cU = m.G1
	if cU == 1 {
		p = d
		q = aA
		r = az
		s = 0
		goto a
	}
	X = a9
	goto y
V:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = cc
	K = ch
	L = cd
	a2 = ce
	aB = cf
	a3 = cg
	goto W
b:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = W
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 24
	a9 = 0
	goto h
X:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	v = co
	goto Y
Z:
	cq = m.G0
	N = cq - 32
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	O = N + 16
	w = N
	goto aa
ab:
	m.StepsLeft = b - 1
	cs = Fn12411(m, J, K, O)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		U = O
		V = aB
		W = 0
		goto b
	}
	P = cs
	goto ac
ad:
	Q = aB
	goto ae
af:
	if Q != 0 {
		h = P
		a8 = Q
		goto aq
	}
	a5 = 0
	goto ag
ai:
	aC = -1
	m.StepsLeft = b - 1
	cx = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	if cy != 6 {
		T = aC
		goto d
	}
	if 9999 < uint32(x) {
		T = aC
		goto d
	}
	aD = aC
	goto aj
ak:
	m.StepsLeft = b - 1
	cA = Fn12342(m, 0)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cB = m.G1
	if cB == a7 {
		U = aD
		V = x
		W = a7
		goto b
	}
	aE = cA
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	R = x + 1
	goto an
ao:
	m.StepsLeft = b - 1
	cE = Fn12411(m, J, K, w)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		U = aE
		V = R
		W = 2
		goto b
	}
	S = cE
	goto ap
ar:
	m.StepsLeft = b - 1
	Fn6168(m, h)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		U = h
		V = a8
		W = 3
		goto b
	}
	goto as
at:
	m.G0 = w + 32
	a9 = T
	goto h
z:
	y = az
	goto A
B:
	if y != 0 {
		ao = d
		f = X
		ap = y
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, _consts[40]))
	z = cX
	goto C
D:
	aF = 0
	cZ = m.G1
	if cZ == 2 {
		goto au
	}
	ba = aF
av:
	c6 = m.G1
	if c6 == 2 {
		goto aw
	}
	bb = aF
ax:
	dd = m.G1
	if dd == 0 {
		goto ay
	}
	bd = z
	A = ba
	be = aF
az:
	de = m.G1
	if de == 0 {
		goto aA
	}
aB:
	df = m.G1
	bf = 0
	if base.B2i32(df == bf)|base.B2i32(bb == bf) != 0 {
		goto aC
	}
aD:
	dh = m.G1
	if dh != 0 {
		goto aE
	}
	bg = 1
aF:
	aG = bg
i:
	di = m.G1
	if di == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bj = 1
	dt = m.G1
	if dt == bj {
		p = d
		q = z
		r = y
		s = bj
		goto a
	}
	Y = bi
	goto E
au:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ba = c5
	goto av
aH:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bh = 4
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + bh
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = A
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + bh
	bi = 0
	goto j
aw:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bb = dc
	goto ax
ay:
	bc = z - 33
	bd = bc
	A = 0
	be = base.B2i32(15 < uint32(bc))
	goto az
aA:
	if be != 0 {
		aG = A
		goto i
	}
	if int32(1)<<(uint(bd)%32)&33025 == 0 {
		aG = A
		goto i
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5677(m)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aH
	}
	goto aD
aE:
	bg = A
	goto aF
aG:
	bi = aG
	goto j
F:
	if Y != 0 {
		Z = 0
		goto G
	}
	aW = 0
	goto g
H:
	B = 0
	dw = m.G1
	if dw == 2 {
		goto aI
	}
	aa = d
	ab = 67108868
	ac = B
	bk = B
	aH = B
	bl = B
aJ:
	dH = m.G1
	if dH == 2 {
		goto aK
	}
	C = B
aL:
	dO = m.G1
	if dO == 0 {
		goto aM
	}
	ae = bk
	D = bl
aN:
	dQ = m.G1
	bm = 0
	if base.B2i32(dQ == bm)|base.B2i32(C == bm) != 0 {
		goto aO
	}
	af = ae
aP:
	dT = m.G1
	if dT != 0 {
		goto aQ
	}
	ag = base.B2i32(af != -1)
aR:
	dU = m.G1
	if dU == 0 {
		goto aS
	}
	bn = ag
aT:
	bo = af
	E = bn
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = m.G1
	if dV == 0 {
		goto aV
	}
	aJ = bo
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(C == 1) != 0 {
		goto aX
	}
	aK = aJ
aY:
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
	ah = E
a0:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(C == 2) != 0 {
		goto a1
	}
	ai = aK
a2:
	d5 = m.G1
	if base.B2i32(d5 == 0)&base.B2i32(ai == -1) != 0 {
		bo = ai
		E = ah
		goto aU
	}
	k = ai
	bq = ah
a3:
	d6 = m.G1
	if base.B2i32(d6 == 0)&base.B2i32(2 < uint32(k)) != 0 {
		aj = k
		goto e
	}
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(C == 3) != 0 {
		goto a4
	}
a5:
	aj = k
e:
	d9 = m.G1
	if d9 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ej = m.G1
	if ej == 1 {
		p = d
		q = Y
		r = Z
		s = 2
		goto a
	}
	an = br
	goto I
aI:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 24
	dA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(j)))
	dC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aa = dB
	ab = dG
	ac = dC
	bk = dD
	aH = dE
	bl = dF
	goto aJ
c:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = am
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = D
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	br = 0
	goto k
aK:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	C = dN
	goto aL
aM:
	dP = m.G0
	ad = dP - 32
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = ac
	ae = ad + 16
	D = ad
	goto aN
aO:
	m.StepsLeft = b - 1
	dR = Fn12411(m, aa, ab, ae)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		ak = ae
		al = aH
		am = 0
		goto c
	}
	af = dR
	goto aP
aQ:
	ag = aH
	goto aR
aS:
	if ag != 0 {
		k = af
		bq = ag
		goto a3
	}
	bn = 0
	goto aT
aV:
	aI = -1
	m.StepsLeft = b - 1
	dW = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	if dX != 6 {
		aj = aI
		goto e
	}
	if 9999 < uint32(E) {
		aj = aI
		goto e
	}
	aJ = aI
	goto aW
aX:
	m.StepsLeft = b - 1
	dZ = Fn12342(m, 0)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d0 = m.G1
	if d0 == bp {
		ak = aJ
		al = E
		am = bp
		goto c
	}
	aK = dZ
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	ah = E + 1
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn12411(m, aa, ab, D)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		ak = aK
		al = ah
		am = 2
		goto c
	}
	ai = d3
	goto a2
a4:
	m.StepsLeft = b - 1
	Fn6168(m, k)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		ak = k
		al = bq
		am = 3
		goto c
	}
	goto a5
a6:
	m.G0 = D + 32
	br = aj
	goto k
J:
	el = base.B2i32(an < 0)
	if an < 0 {
		aW = Z
		goto g
	}
	bs = el
	goto K
M:
	aq = 0
	en = m.G1
	if en == 2 {
		goto a7
	}
	c = f
	bt = aq
	aL = aq
	bu = aq
a8:
	ew = m.G1
	if ew == 2 {
		goto a9
	}
	aM = aq
ba:
	eD = m.G1
	if eD == 0 {
		goto bb
	}
	as = bt
	F = bu
bc:
	eF = m.G1
	if eF == 0 {
		goto bd
	}
	aN = as
	G = aL
be:
	eG = m.G1
	bx = 0
	if base.B2i32(eG == bx)|base.B2i32(aM == bx) != 0 {
		goto bf
	}
	au = aN
bg:
	eJ = m.G1
	if eJ == 0 {
		goto bh
	}
	bB = au
	bC = G
bi:
	aO = bB
	aP = bC
l:
	eN = m.G1
	if eN == 0 {
		goto bj
	}
	bD = aO
	bE = aP
bk:
	eO = m.G1
	if eO == 0 {
		goto bl
	}
bm:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(aM == 1) != 0 {
		goto bn
	}
bo:
	eR = m.G1
	if eR == 0 {
		goto bp
	}
m:
	e1 = m.G1
	if e1 == 1 {
		p = ao
		q = f
		r = ap
		s = 3
		goto a
	}
	goto N
a7:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ar)))
	et = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	c = es
	bt = ev
	aL = et
	bu = eu
	goto a8
n:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = bI
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(av))) = c
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bH
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = F
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 16
	goto m
a9:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aM = eC
	goto ba
bb:
	eE = m.G0
	bv = eE - 16
	m.G0 = bv
	as = base.B2i32(c < 0)
	F = bv
	goto bc
bd:
	if as != 0 {
		aO = as
		aP = aL
		goto l
	}
	at = *(*int32)(unsafe.Add(a, _consts[45]))
	bw = base.B2i32(uint32(c) <= uint32(at))
	if uint32(c) <= uint32(at) {
		aO = bw
		aP = at
		goto l
	}
	aN = bw
	G = at
	goto be
bf:
	by = 0
	m.StepsLeft = b - 1
	eH = Fn12318(m, c, 3, by)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		bG = aN
		bH = G
		bI = by
		goto n
	}
	au = eH
	goto bg
bh:
	if au == -1 {
		goto bq
	}
br:
	bz = G
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = 20082584
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if bz == n {
		goto bt
	}
	bA = n
bu:
	*(*int32)(unsafe.Add(a, _consts[45])) = bA
	if uint32(n) < uint32(c) {
		bz = n
		goto bs
	}
	bB = n
	bC = n
	goto bi
bq:
	m.StepsLeft = b - 1
	eK = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	if eL == 8 {
		bD = au
		bE = G
		goto bk
	}
	goto br
bt:
	bA = c
	goto bu
bj:
	m.G0 = F + 16
	goto m
bl:
	*(*int32)(unsafe.Add(a, uint32(F))) = c
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4989(m, 16955679, F)
	a = m.M
	b = m.StepsLeft
	bF = 1
	eQ = m.G1
	if eQ == bF {
		bG = bD
		bH = bE
		bI = bF
		goto n
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	e3 = Fn12327(m, f, t)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		p = ao
		q = f
		r = ap
		s = 4
		goto a
	}
	aw = e3
	goto P
Q:
	if aw < 0 {
		aQ = aw
		goto o
	}
	bJ = 1
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	o = e6 & 61440
	if base.I32_popcnt(o) == bJ {
		goto bv
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = 60
	aQ = o
o:
	aR = aQ
	aS = 0
p:
	bK = aR
	aT = aS
	goto R
bv:
	switch base.I32_ctz(o) - 14 {
	case 0:
		goto bw
	case 1:
		aR = o
		aS = bJ
		goto p
	default:
	}
	aR = o
	aS = -1
	goto p
bw:
	*(*int32)(unsafe.Add(a, _consts[40])) = 31
	aQ = o
	goto o
S:
	e8 = m.G1
	if e8 == 2 {
		goto bx
	}
	ax = f
by:
	ff = m.G1
	if ff == 2 {
		goto bz
	}
	aU = 0
bA:
	fm = m.G1
	bL = 0
	if base.B2i32(fm == bL)|base.B2i32(aU == bL) != 0 {
		goto bB
	}
bC:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aU == 1) != 0 {
		goto bD
	}
	aV = ax
bE:
	fr = m.G1
	if fr == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fC = m.G1
	if fC == 1 {
		p = bK
		q = f
		r = aT
		s = 5
		goto a
	}
	goto T
bx:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ax = fe
	goto by
q:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = bN
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + bO
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = ax
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + bO
	goto f
bz:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	aU = fl
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn12429(m)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		bN = 0
		goto q
	}
	goto bC
bD:
	m.StepsLeft = b - 1
	fp = Fn12353(m, ax)
	a = m.M
	b = m.StepsLeft
	bM = 1
	fq = m.G1
	if fq == bM {
		bN = bM
		goto q
	}
	aV = fp
	goto bE
bF:
	if aV == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[40])) = aV
	goto f
U:
	m.G0 = t + 144
	m.StepsLeft = b
	return aW
}
func Fn5603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, j, af, ag, ah, ai, aj, d, H, k, I int32
	var e, ak, al, am, an, ao, ap, aq, t, ar, u, as, J, at, o, v int32
	var au, w, b, av, aw, K, L, ax, p, x, ay, y, az, aA, aB, f int32
	var aC, N, z, A, O, P, B, aD, Q, g, h, i, C, q, D, E int32
	var aE, R, aF, aG, l, S, r, T, aH, aI, aJ, F, G, aK, U, aL int32
	var aM, aN, V, W, X, Y, Z, aO, aP, aQ, aR, aS, aT, n, aU, aV int32
	var aW int32
	var aX int64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	d = l0
	H = l1
	k = l2
	I = s
	e = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	t = s
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	u = base.B2i32(d == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	o = u
	v = I
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	C = o
	q = k
	D = v
	E = e
m:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(t == R) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	l = C
	S = q
	r = D
	T = E
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	F = S
	G = T
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
b:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = af
	H = ag
	k = ah
	I = ai
	e = aj
	goto e
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	t = aq
	goto g
h:
	u = H
	goto i
j:
	if u != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	o = at
	v = J
	goto k
l:
	if o != 0 {
		l = o
		S = k
		r = v
		T = e
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(w+16))))
	av = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		g = b
		h = av
		i = e
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	K = 0
	L = base.B2i32(aw == K)
	if L == K {
		goto x
	}
	aA = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = aA
		h = L
		i = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	f = aB
y:
	aX = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = base.I32_wrap_i64(int64(uint64(aX*base.I64_extend_i32_u(d-aC)) >> 48))
	z = int32(1) << (uint(N) % 32)
	A = int32(uint32(N)>>3)&8188 + f + 1852
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if z&O != 0 {
		g = f
		h = A
		i = z
		goto a
	}
	P = int32(int64(z) | int64(O))
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	B = f + 24
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	Q = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(Q)
	g = B
	h = Q
	i = P
a:
	C = g
	q = w
	D = h
	E = i
	goto m
x:
	ax = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = b
		h = ax
		i = e
		goto a
	}
	p = 0
	x = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ay = *(*int32)(unsafe.Add(a, uint32(x+36)))
	y = base.B2i32(ay != w)
	az = base.B2i32(base.B2i32(b&128 == p)&y == p)
	if base.B2i32(b&128 == p)&y == p {
		f = x
		goto y
	}
	g = x
	h = az
	i = y
	goto a
n:
	m.StepsLeft = c - 1
	Fn5586(m, q, d)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		V = C
		W = q
		X = D
		Y = E
		Z = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = c
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aJ
	G = aI
	goto s
t:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, d, F)
	a = m.M
	c = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		V = l
		W = F
		X = r
		Y = G
		Z = U
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	goto b
w:
	m.StepsLeft = c
	return 0
}
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, aa, ab, ac, ad, ae, j, af, ag, ah, ai, aj, H, d, k, I int32
	var e, ak, al, am, an, ao, ap, aq, t, ar, u, as, J, at, o, v int32
	var au, w, b, av, aw, K, L, ax, p, x, ay, y, az, aA, aB, f int32
	var aC, N, z, A, O, P, B, aD, Q, g, h, i, C, q, D, E int32
	var aE, R, aF, aG, l, S, r, T, aH, aI, aJ, F, G, aK, U, aL int32
	var aM, aN, V, W, X, Y, Z, aO, aP, aQ, aR, aS, aT, n, aU, aV int32
	var aW int32
	var aX int64
	s = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	H = l0
	d = l1
	k = l2
	I = s
	e = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	t = s
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	u = base.B2i32(d == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	o = u
	v = I
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	C = o
	q = k
	D = v
	E = e
m:
	aE = m.G1
	R = 0
	if base.B2i32(aE == R)|base.B2i32(t == R) != 0 {
		goto n
	}
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	l = C
	S = q
	r = D
	T = E
q:
	aH = m.G1
	if aH == 0 {
		goto r
	}
	F = S
	G = T
s:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(t == 1) != 0 {
		goto t
	}
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
b:
	aN = m.G1
	if aN == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 20
	ae = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	ag = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	H = af
	d = ag
	k = ah
	I = ai
	e = aj
	goto e
c:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Y
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 20
	m.StepsLeft = c
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	t = aq
	goto g
h:
	u = H
	goto i
j:
	if u != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(k+4)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	o = at
	v = J
	goto k
l:
	if o != 0 {
		l = o
		S = k
		r = v
		T = e
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	b = int32(*(*uint16)(unsafe.Add(a, uint32(w+16))))
	av = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		g = b
		h = av
		i = e
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	K = 0
	L = base.B2i32(aw == K)
	if L == K {
		goto x
	}
	aA = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = aA
		h = L
		i = e
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	f = aB
y:
	aX = *(*int64)(unsafe.Add(a, uint32(f+8)))
	aC = *(*int32)(unsafe.Add(a, uint32(f+4)))
	N = base.I32_wrap_i64(int64(uint64(aX*base.I64_extend_i32_u(d-aC)) >> 48))
	z = int32(1) << (uint(N) % 32)
	A = int32(uint32(N)>>3)&8188 + f + 1852
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if z&O != 0 {
		g = f
		h = A
		i = z
		goto a
	}
	P = int32(int64(z) | int64(O))
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	B = f + 24
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	Q = aD + 1
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(Q)
	g = B
	h = Q
	i = P
a:
	C = g
	q = w
	D = h
	E = i
	goto m
x:
	ax = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		g = b
		h = ax
		i = e
		goto a
	}
	p = 0
	x = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	ay = *(*int32)(unsafe.Add(a, uint32(x+36)))
	y = base.B2i32(ay != w)
	az = base.B2i32(base.B2i32(b&128 == p)&y == p)
	if base.B2i32(b&128 == p)&y == p {
		f = x
		goto y
	}
	g = x
	h = az
	i = y
	goto a
n:
	m.StepsLeft = c - 1
	Fn5586(m, q, d)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		V = C
		W = q
		X = D
		Y = E
		Z = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = c
	return 0
r:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	F = aJ
	G = aI
	goto s
t:
	m.StepsLeft = c - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, d, F)
	a = m.M
	c = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		V = l
		W = F
		X = r
		Y = G
		Z = U
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	goto b
w:
	m.StepsLeft = c
	return 0
}
func Fn5621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, a3, a4, a5, a6, a7, i, a8, a9, ba, bb, bc, c, j, w, ao int32
	var ap, bd, be, bf, bg, bh, bi, bj, k, bk, bl, aq, ar, bm, S, l int32
	var bn, bo, T, as, bp, x, at, au, n, d, bq, av, br, aw, y, bs int32
	var bt, bu, bv, bw, U, bx, by, bz, o, ax, ay, bA, bB, bC, bD, bE int32
	var bF, bG, z, bH, bI, az, bJ, f, V, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, aA, aB, A, aC, bS, B, bT, aD, bU, bV, aE, bW, p, bX, aF int32
	var bY, bZ, b0, b1, W, X, b2, b3, b4, b5, b6, b7, Y, b8, b9, ca int32
	var cb, cc, Z, aa, cd, C, ce, cf, cg, ch, ci, D, cj, ck, cl, cm int32
	var q, E, aG, aH, cn, co, cp, cq, cr, cs, ct, F, cu, cv, aI, cw int32
	var cx, ab, g, h, cy, cz, cA, cB, aJ, cC, G, cD, aK, cE, cF, ac int32
	var cG, r, cH, aL, cI, cJ, cK, s, cL, ad, ae, cM, cN, cO, cP, cQ int32
	var cR, H, cS, cT, cU, aM, aN, cV, I, cW, aO, cX, af, aP, ag, cY int32
	var ah, cZ, aQ, ai, aj, c0, c1, c2, c3, c4, c5, aR, c6, c7, ak, J int32
	var c8, c9, da, db, dc, dd, de, aS, df, dg, aT, dh, aU, di, dj, dk int32
	var dl, dm, dn, do, dp, aV, dq, dr, ds, dt, du, K, al, t, dv, aW int32
	var u, e, L, dw, aX, aY, aZ, a0, a1, am, dx, a2, dy, an, dz, N int32
	var O, P, Q, dA, dB, dC, dD, dE, dF, v, dG, dH, dI int32
	R = 0
	a3 = m.G1
	if a3 == 2 {
		goto n
	}
	c = l0
	j = l1
	w = l2
	ao = R
	ap = R
o:
	bd = m.G1
	if bd == 2 {
		goto p
	}
	k = R
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	S = ao
	l = ap
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	n = j
	d = S
u:
	bq = m.G1
	if n != 0 {
		goto v
	}
	av = 1
w:
	if av != 0 {
		goto x
	}
	aO = n
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	aP = aO
	ag = d
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
	ai = c
	aj = aP
C:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	K = ai
	al = aj
	t = ag
g:
	dv = m.G1
	if dv == 0 {
		goto G
	}
	u = K
	e = al
	L = t
d:
	dw = m.G1
	if dw == 0 {
		goto H
	}
	am = L
I:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	an = e
h:
	dz = m.G1
	if dz == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = a8
	j = bc
	w = a9
	ao = ba
	ap = bb
	goto o
b:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = Q
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 20
	m.StepsLeft = b
	return 0
p:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	k = bj
	goto q
r:
	bl = m.G0
	aq = 16
	ar = bl - aq
	m.G0 = ar
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+aq))))
	S = base.B2i32(bm&72 != 64)
	l = ar
	goto s
t:
	if S != 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, _consts[39]))
	if bo == 0 {
		goto i
	}
	T = 0
	as = *(*int32)(unsafe.Add(a, _consts[48]))
	if as == T {
		x = T
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(as+168)))
	if bp != 0 {
		x = T
		goto j
	}
	x = 1
j:
	if x != 0 {
		aP = j
		ag = x
		goto A
	}
i:
	at = 1
	if uint32(j) <= uint32(at) {
		goto M
	}
	au = j
N:
	n = base.B2i32(w == 0)
	d = au
	goto u
M:
	au = at
	goto N
v:
	av = bq
	goto w
x:
	br = m.G1
	aw = 0
	if base.B2i32(br == aw)|base.B2i32(k == aw) != 0 {
		goto O
	}
P:
	cc = m.G1
	if cc == 0 {
		goto Q
	}
	aa = n
R:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 1) != 0 {
		goto S
	}
	I = aa
T:
	cW = m.G1
	if cW == 0 {
		goto U
	}
	aO = I
	goto y
O:
	y = 0
	bs = m.G1
	if bs == 2 {
		goto V
	}
	o = c
	ax = y
	ay = y
W:
	bA = m.G1
	if bA == 2 {
		goto X
	}
	z = y
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	f = ax
	V = ay
aa:
	bK = m.G1
	if bK == 0 {
		goto ab
	}
	A = V
	aC = y
ac:
	bS = m.G1
	if bS == 0 {
		goto ad
	}
	B = o
ae:
	bT = m.G1
	aD = 0
	if base.B2i32(bT == aD)|base.B2i32(z == aD) != 0 {
		goto af
	}
	aE = B
ag:
	bW = m.G1
	if bW == 0 {
		goto a
	}
	p = aE
ah:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(z == 1) != 0 {
		goto ai
	}
aj:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(z == 2) != 0 {
		goto ak
	}
a:
	b1 = m.G1
	if b1 == 0 {
		goto al
	}
k:
	cb = m.G1
	if cb == 1 {
		N = c
		O = n
		P = d
		Q = 0
		goto b
	}
	goto P
V:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(U)))
	by = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(U)+8))
	o = bx
	ax = bz
	ay = by
	goto W
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = f
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	goto k
X:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	z = bG
	goto Y
Z:
	bI = m.G0
	az = bI - 16
	m.G0 = az
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	f = az
	V = base.B2i32(bJ != 1)
	goto aa
ab:
	if V != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bL = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	if bL == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, _consts[49]))
	bN = *(*int32)(unsafe.Add(a, _consts[50]))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+608)))
	if bO != 0 {
		goto a
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bP&8 != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bQ = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn10080(m)
	a = m.M
	b = m.StepsLeft
	aA = 9
	if bM&aA == aA {
		goto am
	}
	aB = 45568
an:
	A = aB
	aC = bR
	goto ac
am:
	aB = 111104
	goto an
ad:
	if aC != 0 {
		p = o
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	B = f + 8
	goto ae
af:
	m.StepsLeft = b - 1
	bU = Fn10079(m, 2765, B)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		W = B
		X = 0
		goto e
	}
	aE = bU
	goto ag
ai:
	m.StepsLeft = b - 1
	Fn5568(m, p)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bY = m.G1
	if bY == aF {
		W = p
		X = aF
		goto e
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5647(m, p, A)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		W = p
		X = 2
		goto e
	}
	goto a
al:
	m.G0 = f + 16
	goto k
Q:
	m.StepsLeft = b - 1
	Z = Fn12590(m, d)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		u = c
		e = Z
		L = d
		goto d
	}
	aa = Z
	goto R
S:
	C = 0
	ce = m.G1
	if ce == 2 {
		goto ao
	}
	q = c
	E = 107008
	aG = C
	aH = C
ap:
	cn = m.G1
	if cn == 2 {
		goto aq
	}
	F = C
ar:
	cu = m.G1
	if cu == 0 {
		goto as
	}
	ab = C
	g = aG
	h = aH
at:
	cy = m.G1
	if cy == 0 {
		goto au
	}
	aJ = ab
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	G = q
ax:
	cD = m.G1
	aK = 0
	if base.B2i32(cD == aK)|base.B2i32(F == aK) != 0 {
		goto ay
	}
	ac = G
az:
	cG = m.G1
	if cG == 0 {
		goto aA
	}
	r = ac
aB:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(F == 1) != 0 {
		goto aC
	}
aD:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(F == 2) != 0 {
		goto aE
	}
aF:
	s = g
c:
	cL = m.G1
	if cL == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = 1
	cV = m.G1
	if cV == aN {
		N = c
		O = aa
		P = d
		Q = aN
		goto b
	}
	I = aM
	goto T
ao:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = cj
	E = ck
	aG = cm
	aH = cl
	goto ap
f:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ae
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 16
	aM = 0
	goto l
aq:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	F = ct
	goto ar
as:
	cv = m.G0
	aI = cv - 16
	m.G0 = aI
	cw = *(*int32)(unsafe.Add(a, _consts[50]))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+608)))
	ab = cx
	g = 1
	h = aI
	goto at
au:
	if ab != 0 {
		s = g
		goto c
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if cz&8 != 0 {
		s = g
		goto c
	}
	m.StepsLeft = b - 1
	cA = Fn10186(m)
	a = m.M
	b = m.StepsLeft
	if cA == 0 {
		s = g
		goto c
	}
	m.StepsLeft = b - 1
	cB = Fn10080(m)
	a = m.M
	b = m.StepsLeft
	aJ = cB
	goto av
aw:
	if aJ != 0 {
		r = q
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q
	G = h + 8
	goto ax
ay:
	m.StepsLeft = b - 1
	cE = Fn10079(m, 2765, G)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ad = G
		ae = 0
		goto f
	}
	ac = cE
	goto az
aA:
	s = base.B2i32(ac != 0)
	goto c
aC:
	m.StepsLeft = b - 1
	Fn5568(m, r)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cI = m.G1
	if cI == aL {
		ad = r
		ae = aL
		goto f
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5647(m, r, E)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ad = r
		ae = 2
		goto f
	}
	goto aF
aG:
	m.G0 = h + 16
	aM = s
	goto l
U:
	if I != 0 {
		K = c
		al = I
		t = d
		goto g
	}
	an = 0
	goto h
z:
	m.StepsLeft = b - 1
	af = Fn12590(m, d)
	a = m.M
	b = m.StepsLeft
	if af == 0 {
		K = c
		al = af
		t = d
		goto g
	}
	u = c
	e = af
	L = d
	goto d
B:
	ah = c + 16
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(ah))))
	aQ = cZ&65463 | 8
	*(*uint16)(unsafe.Add(a, uint32(ah))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(l))) = 16908477
	ai = ah
	aj = aQ
	goto C
D:
	c1 = m.G1
	if c1 == 2 {
		goto aH
	}
	ak = 16938248
	J = l
aI:
	c8 = m.G1
	if c8 == 2 {
		goto aJ
	}
	aS = 0
aK:
	df = m.G1
	if df == 0 {
		goto aL
	}
aM:
	dh = m.G1
	aU = 0
	if base.B2i32(dh == aU)|base.B2i32(aS == aU) != 0 {
		goto aN
	}
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
aQ:
	dt = m.G1
	if dt == 1 {
		N = ai
		O = aj
		P = ag
		Q = 2
		goto b
	}
	goto E
aH:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 8
	c5 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	ak = c6
	J = c7
	goto aI
aR:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ak
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = J
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 8
	goto aQ
aJ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	aS = de
	goto aK
aL:
	dg = m.G0
	aT = dg - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = J
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4987(m, ak, J)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aR
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	aW = Fn12590(m, t)
	a = m.M
	b = m.StepsLeft
	if aW != 0 {
		u = K
		e = aW
		L = t
		goto d
	}
	an = 0
	goto h
H:
	if e == 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e-4)))
	aY = aX & 3
	if aY == 1 {
		goto m
	}
	aZ = -8
	if aY != 0 {
		goto aS
	}
	a0 = aZ
aT:
	a1 = aX&aZ + a0
aU:
	am = a1
	goto I
m:
	a1 = 0
	goto aU
aS:
	a0 = -4
	goto aT
J:
	a2 = 0
	m.StepsLeft = b - 1
	Fn5714(m, u, am, a2, a2, w)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		N = u
		O = e
		P = am
		Q = 3
		goto b
	}
	goto K
L:
	m.G0 = l + 16
	m.StepsLeft = b
	return an
}
func Fn5730(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, Y, Z, aa, ab, ac, n, ad, ae, af, ag, c, d, z, A, ah int32
	var ai, aj, ak, al, am, an, e, ao, ap, B, aq, r, l, ar, as, at int32
	var s, au, C, av, D, aw, t, g, ax, E, F, ay, az, G, aA, aB int32
	var f, aC, aD, aE, aF, aG, aH, aI, aJ, u, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, H, aS, aT, aU, aV, aW, aX, I, aY, aZ, a0, a1, a2, J int32
	var a3, a4, K, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, v, bf, bg int32
	var bh, bi, bj, bk, bl, bm, L, bn, bo, bp, bq, br, bs, N, bt, bu int32
	var bv, bw, bx, by, bz, O, bA, bB, bC, w, bD, P, Q, R, bE, S int32
	var bF, bG, bH, bI, bJ, T, bK, bL, x, o, bM, bN, bO, bP, bQ, bR int32
	var bS, U, bT, bU, V, bV, W, bW, bX, bY, bZ, b0, b1, b2, b3, X int32
	var b4, b5, b6, b7, b8, y, b9, h, i, j, k, ca, cb, cc, cd, ce int32
	var cf, p, cg, ch, ci int32
	var cj int64
	_, _ = a5, bA
	q = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	c = l0
	d = l1
	z = q
	A = q
f:
	ah = m.G1
	if ah == 2 {
		goto g
	}
	e = q
h:
	ao = m.G1
	if ao == 0 {
		goto i
	}
	r = z
	l = A
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	t = r
	g = l
l:
	ax = m.G1
	E = 0
	if base.B2i32(ax == E)|base.B2i32(e == E) != 0 {
		goto m
	}
	G = t
n:
	aA = m.G1
	if aA == 0 {
		goto o
	}
	f = G
p:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
r:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 3) != 0 {
		goto u
	}
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	Q = c
	R = d
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 5) != 0 {
		goto A
	}
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	y = g
b:
	b9 = m.G1
	if b9 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = ad
	d = ag
	z = ae
	A = af
	goto f
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = k
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = g
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = b
	return
g:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	e = an
	goto h
i:
	ap = m.G0
	B = ap - 16
	m.G0 = B
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = aq & 1
	l = B
	goto j
k:
	if r != 0 {
		y = l
		goto b
	}
	as = *(*int32)(unsafe.Add(a, _consts[39]))
	if as == 0 {
		goto F
	}
G:
	s = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cj = *(*int64)(unsafe.Add(a, uint32(s+8)))
	au = *(*int32)(unsafe.Add(a, uint32(s+4)))
	C = base.I32_wrap_i64(int64(uint64(cj*base.I64_extend_i32_u(c-au)) >> 48))
	av = *(*int32)(unsafe.Add(a, uint32(s+int32(uint32(C)>>3)&8188+1596)))
	D = int32(uint32(av)>>(uint(C)%32)) & 1
	if D != 0 {
		y = l
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, _consts[51]))
	t = D
	g = aw
	goto l
F:
	at = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = at
	goto G
m:
	F = 1
	m.StepsLeft = b - 1
	ay = Fn12537(m, 16994877, 4, F, g)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == F {
		h = c
		i = d
		j = t
		k = 0
		goto a
	}
	G = ay
	goto n
o:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aB
	goto p
q:
	aD = m.G1
	if aD == 2 {
		goto H
	}
	u = f
I:
	aK = m.G1
	aL = m.G1
	if aL == 2 {
		goto J
	}
	H = 0
K:
	if base.B2i32(aK == 0)|base.B2i32(H == 0) != 0 {
		goto L
	}
c:
	J = 1
	a3 = m.G1
	if a3 == J {
		h = c
		i = d
		j = f
		k = J
		goto a
	}
	goto r
H:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto I
M:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = 0
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	I = 4
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + I
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = u
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + I
	goto c
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	H = aR
	goto K
L:
	m.StepsLeft = b - 1
	Fn5728(m, u, 16909660, 7091, 16832929)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto M
	}
	goto c
s:
	K = 1
	m.StepsLeft = b - 1
	a5 = Fn12537(m, 16994872, 4, K, g)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == K {
		h = c
		i = d
		j = f
		k = 2
		goto a
	}
	goto t
u:
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	v = c
O:
	bf = m.G1
	bg = m.G1
	if bg == 2 {
		goto P
	}
	L = 0
Q:
	if base.B2i32(bf == 0)|base.B2i32(L == 0) != 0 {
		goto R
	}
d:
	by = m.G1
	if by == 1 {
		h = c
		i = d
		j = f
		k = 3
		goto a
	}
	goto v
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	v = be
	goto O
S:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	N = 4
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + N
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = v
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + N
	goto d
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	L = bm
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5728(m, v, 16909660, 7091, 16832929)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto S
	}
	goto d
w:
	O = 1
	m.StepsLeft = b - 1
	bA = Fn12537(m, 17004622, 75, O, g)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == O {
		h = c
		i = d
		j = f
		k = 4
		goto a
	}
	goto x
y:
	w = d + 4
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	P = bD + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = P
	Q = w
	R = P
	goto z
A:
	S = 0
	bF = m.G1
	if bF == 2 {
		goto T
	}
	x = 16987702
	o = S
U:
	bM = m.G1
	if bM == 2 {
		goto V
	}
	U = S
W:
	bT = m.G1
	if bT == 0 {
		goto X
	}
Y:
	bV = m.G1
	W = 0
	if base.B2i32(bV == W)|base.B2i32(U == W) != 0 {
		goto Z
	}
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
ac:
	b7 = m.G1
	if b7 == 1 {
		h = Q
		i = R
		j = f
		k = 5
		goto a
	}
	goto B
T:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	bL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	x = bK
	o = bL
	goto U
ad:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = o
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto ac
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	U = bS
	goto W
X:
	bU = m.G0
	V = bU - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = o
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4987(m, x, o)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.G0 = y + 16
	goto E
}
func Fn5894(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, g, ax, ay, az, aA, aB, c, e, U, V int32
	var E, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, F, o, d, aL, W int32
	var aM, aN, G, aO, H, aP, aQ, X, aR, p, f, aS, Y, Z, aT, aa int32
	var aU, aV, aW, aX, aY, I, aZ, a0, a1, i, J, ab, a2, a3, a4, a5 int32
	var a6, a7, a8, ac, a9, j, ba, ad, ae, bb, bc, q, bd, af, be, bf int32
	var r, bg, bh, bi, bj, bk, bl, K, bm, bn, bo, L, ag, bp, s, bq int32
	var ah, ai, aj, br, ak, bs, al, t, N, u, bt, O, bu, bv, bw, bx int32
	var by, v, bz, bA, bB, bC, w, P, Q, R, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, am, an, bL, bM, ao, bN, bO, bP, bQ, bR, bS, bT, x, bU int32
	var bV, bW, ap, bX, S, bY, y, z, T, bZ, b0, aq, b1, b2, ar, k int32
	var b3, A, B, C, D, b4, b5, b6, b7, b8, b9, l, ca, cb, cc int32
	n = 0
	as = m.G1
	if as == 2 {
		goto g
	}
	c = l0
	e = l1
	U = n
	V = n
	E = n
h:
	aC = m.G1
	if aC == 2 {
		goto i
	}
	h = n
j:
	aJ = m.G1
	if aJ == 0 {
		goto k
	}
	o = U
	d = V
l:
	aL = m.G1
	W = 0
	if base.B2i32(aL == W)|base.B2i32(h == W) != 0 {
		goto m
	}
	G = o
n:
	aO = m.G1
	if aO != 0 {
		goto o
	}
	H = base.B2i32(G == 0)
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	p = H
	f = E
r:
	aS = m.G1
	if aS|f == 0 {
		goto s
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	s = p
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	ai = s
w:
	aj = ai
x:
	br = m.G1
	if br == 0 {
		goto y
	}
	t = c
	N = aj
	u = f
z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	S = N
B:
	bY = m.G1
	if bY == 0 {
		k = S
		goto a
	}
	y = t
	z = S
	T = u
e:
	bZ = m.G1
	if bZ == 0 {
		goto C
	}
D:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	ar = z
F:
	k = ar
a:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ax
	e = aB
	U = ay
	V = az
	E = aA
	goto h
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = D
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	m.StepsLeft = b
	return 0
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = aI
	goto j
k:
	aK = m.G0
	F = aK - 16
	m.G0 = F
	o = F + 4
	d = F
	goto l
m:
	m.StepsLeft = b - 1
	aM = Fn5893(m, c, e, o)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = c
		B = o
		C = E
		D = 0
		goto b
	}
	G = aM
	goto n
o:
	H = G
	goto p
q:
	if H != 0 {
		X = *(*int32)(unsafe.Add(a, uint32(c+4)))
		aR = *(*int32)(unsafe.Add(a, _consts[52]))
		p = X
		f = base.B2i32(X != aR)
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aQ
	goto a
s:
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	Z = base.B2i32(Y&16 == 0)
	if Y&16 == 0 {
		aj = Z
		goto x
	}
	y = c
	z = Z
	T = f
	goto e
t:
	aa = 0
	aU = m.G1
	if aU == 2 {
		goto H
	}
	i = p
	J = 4065
	ab = aa
I:
	a2 = m.G1
	if a2 == 2 {
		goto J
	}
	ac = aa
K:
	a9 = m.G1
	if a9 == 0 {
		goto L
	}
	j = ab
M:
	ba = m.G1
	ad = 0
	if base.B2i32(ba == ad)|base.B2i32(ac == ad) != 0 {
		goto N
	}
	q = i
O:
	bd = m.G1
	if bd == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = 1
	bp = m.G1
	if bp == ag {
		A = c
		B = p
		C = f
		D = ag
		goto b
	}
	s = L
	goto u
H:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	a0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	i = aZ
	J = a0
	ab = a1
	goto I
Q:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = j
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	L = 0
	goto c
J:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ac = a8
	goto K
L:
	if i != 0 {
		j = 0
		goto M
	}
	L = 1
	goto c
N:
	ae = 0
	m.StepsLeft = b - 1
	bb = Fn10728(m, i, J, ae)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto Q
	}
	q = bb
	goto O
P:
	if q == 0 {
		r = j
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if af == 0 {
		r = j
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if be&15 == 7 {
		r = j
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(bf)>>20) & 1
d:
	L = r
	goto c
v:
	ah = base.B2i32(s == 0)
	if s == 0 {
		y = c
		z = ah
		T = f
		goto e
	}
	ai = ah
	goto w
y:
	ak = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bs&64 == 0 {
		goto R
	}
	al = 2
	if e == 10 {
		k = al
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	t = d + 8
	N = al
	u = ak
	goto z
R:
	k = ak
	goto a
A:
	O = 2
	bu = m.G1
	if bu == O {
		goto S
	}
	w = u
	P = O
	Q = t
	R = O
T:
	bD = m.G1
	bE = m.G1
	if bE == 2 {
		goto U
	}
	am = 0
V:
	if base.B2i32(bD == 0)|base.B2i32(am == 0) != 0 {
		goto W
	}
	ao = w
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bX = m.G1
	if bX == 1 {
		A = t
		B = N
		C = u
		D = 2
		goto b
	}
	S = ap
	goto B
S:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bz
	P = bA
	Q = bB
	R = bC
	goto T
Z:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = R
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	ap = 0
	goto f
U:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	am = bK
	goto V
W:
	an = 0
	m.StepsLeft = b - 1
	bL = Fn7973(m, w, P, Q, R, an)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto Z
	}
	ao = bL
	goto X
Y:
	ap = ao
	goto f
C:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto D
E:
	aq = 1
	m.StepsLeft = b - 1
	b1 = Fn10737(m, y, 4065, aq, d)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == aq {
		A = y
		B = z
		C = T
		D = 3
		goto b
	}
	ar = b1
	goto F
G:
	m.G0 = d + 16
	m.StepsLeft = b
	return k
}
func Fn6111(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aL, aM, aN, aO, aP, t, aQ, aR, aS, c, Y, Z, aT, aU, aV int32
	var aW, aX, aY, aZ, l, a0, aa, d, ab, e, a1, u, a2, a3, n, o int32
	var j, a4, ac, ad, ae, p, a5, a6, a7, a8, a9, v, ba, bb, bc, w int32
	var af, x, bd, be, bf, bg, bh, bi, bj, y, bk, bl, ag, f, ah, bm int32
	var ai, z, A, bn, B, bo, aj, bp, bq, C, br, ak, bs, al, bt, bu int32
	var am, an, bv, bw, bx, by, bz, bA, D, bB, bC, bD, ao, bE, E, bF int32
	var bG, bH, q, F, G, bI, bJ, ap, bK, H, bL, aq, ar, as, bM, I int32
	var at, au, bN, bO, h, i, r, bP, bQ, J, bR, av, K, L, N, bS int32
	var bT, O, aw, ax, bU, P, bV, ay, Q, R, az, bW, aA, bX, bY, bZ int32
	var b0, b1, aB, b2, b3, S, s, b4, b5, b6, b7, b8, b9, ca, aC, cb int32
	var cc, aD, cd, aE, ce, cf, cg, ch, ci, cj, ck, cl, aF, cm, cn, co int32
	var cp, cq, aG, aH, cr, cs, aI, g, ct, T, U, V, W, cu, cv, cw int32
	var cx, cy, cz, X, cA, cB, cC int32
	var aJ, aK int64
	k = 0
	aL = m.G1
	if aL == 2 {
		goto e
	}
	c = l0
	Y = k
	Z = k
f:
	aT = m.G1
	if aT == 2 {
		goto g
	}
	l = k
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	d = Y
	ab = k
	e = Z
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	n = c
	o = d
	j = e
l:
	a4 = m.G1
	ac = 0
	if base.B2i32(a4 == ac)|base.B2i32(l == ac) != 0 {
		goto m
	}
	E = j
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	q = n
	F = o
	G = E
p:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	H = q
r:
	bL = m.G1
	if bL == 0 {
		goto s
	}
	aq = H
	ar = F
	as = G
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	I = aq
	at = ar
	au = as
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	h = I
	i = at
	r = au
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	K = h
	L = i
	N = r
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	O = K
	aw = L
	ax = N
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	Q = O
	R = aw
	az = ax
D:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	aG = Q
	aH = R
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	aI = aH
J:
	g = aI
a:
	ct = m.G1
	if ct == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	aR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = aQ
	Y = aS
	Z = aR
	goto f
b:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = W
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	m.StepsLeft = b
	return 0
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	l = aZ
	goto h
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	d = 0
	ab = int32(uint32(aa)>>12) & 31
	e = aa
	goto j
k:
	switch ab {
	case 0:
		aG = c
		aH = d
		goto H
	case 1, 2, 3, 4, 5, 9, 11, 12, 16:
		g = d
		goto a
	case 6:
		aq = c
		ar = d
		as = e
		goto t
	case 7:
		q = c
		F = d
		G = e
		goto p
	case 8:
		I = c
		at = d
		au = e
		goto v
	case 10:
	case 13:
		h = c
		i = d
		r = e
		goto x
	case 14:
		K = c
		L = d
		N = e
		goto z
	case 15:
		O = c
		aw = d
		ax = e
		goto B
	default:
		Q = c
		R = d
		az = e
		goto D
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if u == 0 {
		g = d
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	a3 = *(*int32)(unsafe.Add(a, _consts[54]))
	n = u
	o = a3
	j = a2
	goto l
m:
	ad = 4
	ae = 8
	p = 0
	a5 = m.G1
	if a5 == 2 {
		goto L
	}
	w = o
	af = p
	x = p
M:
	bd = m.G1
	if bd == 2 {
		goto N
	}
	y = p
O:
	bk = m.G1
	if bk == 0 {
		goto P
	}
	f = af
	ah = p
	aK = 0
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	B = x
S:
	bo = m.G1
	aj = 0
	if base.B2i32(bo == aj)|base.B2i32(y == aj) != 0 {
		goto T
	}
U:
	bq = m.G1
	if bq == 0 {
		goto V
	}
	C = B
W:
	br = m.G1
	if br == 0 {
		goto X
	}
	ak = C
Y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(y == 1) != 0 {
		goto Z
	}
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bE = m.G1
	if bE == 1 {
		T = n
		U = o
		V = j
		W = 0
		goto b
	}
	E = ao
	goto n
L:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = ba
	af = bb
	x = bc
	goto M
d:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = an
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(D))) = w
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = am
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	ao = 0
	goto c
N:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	y = bj
	goto O
P:
	bl = m.G0
	ag = bl - 16
	m.G0 = ag
	aJ = base.I64_extend_i32_u(j) * base.I64_extend_i32_u(ad)
	f = ag
	ah = base.I32_wrap_i64(int64(uint64(aJ) >> 32))
	aK = aJ
	goto Q
R:
	if ah == 0 {
		goto ac
	}
	A = x
ad:
	m.StepsLeft = b - 1
	bn = Fn5505(m)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		ak = A
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	B = A
	goto S
ac:
	ai = base.I32_wrap_i64(aK)
	z = ai + ae
	if uint32(ai) <= uint32(z) {
		C = z
		goto W
	}
	A = z
	goto ad
T:
	m.StepsLeft = b - 1
	Fn5506(m, w, 16784132, f)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		am = B
		an = 0
		goto d
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.G0 = f + 16
	ao = C
	goto c
Z:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	al = 1
	bt = m.G1
	if bt == al {
		am = ak
		an = al
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bH = base.I32_div_u_s(E, bG)
	m.StepsLeft = b
	return bH
q:
	m.StepsLeft = b - 1
	bJ = Fn6992(m, q)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bK = m.G1
	if bK == ap {
		T = q
		U = F
		V = G
		W = ap
		goto b
	}
	H = bJ
	goto r
s:
	m.StepsLeft = b
	return H
u:
	m.StepsLeft = b
	return 48
w:
	bO = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b
	return bO
y:
	if h == 0 {
		g = i
		goto a
	}
	if h&3 != 0 {
		g = i
		goto a
	}
	if base.B2i32(r&31 == 26)&base.B2i32(r&127002 != 53274) != 0 {
		g = i
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h+11))))
	if bQ&4 == 0 {
		g = i
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+12))))
	if 5 <= uint32(J) {
		goto ae
	}
	av = 0
af:
	m.StepsLeft = b
	return int32(int64(int32(12)<<(uint(J)%32))+int64(av)) + 24 - 24
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(J<<3)+uint32(_consts[55])))
	av = bR << 2
	goto af
A:
	if N&262144 == 0 {
		g = L
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K+8)))
	m.StepsLeft = b
	return bT << 2
C:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+4))))
	if 5 <= uint32(P) {
		goto ag
	}
	ay = 0
ah:
	m.StepsLeft = b
	return int32(int64(int32(12)<<(uint(P)%32))+int64(ay)) + 24 - 24
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(P<<3)+uint32(_consts[55])))
	ay = bV << 2
	goto ah
E:
	aA = 0
	bX = m.G1
	if bX == 2 {
		goto ai
	}
	S = 16883389
	s = aA
aj:
	b4 = m.G1
	if b4 == 2 {
		goto ak
	}
	aC = aA
al:
	cb = m.G1
	if cb == 0 {
		goto am
	}
an:
	cd = m.G1
	aE = 0
	if base.B2i32(cd == aE)|base.B2i32(aC == aE) != 0 {
		goto ao
	}
ap:
	cf = m.G1
	if cf == 0 {
		goto aq
	}
ar:
	cp = m.G1
	if cp == 1 {
		T = Q
		U = R
		V = az
		W = 2
		goto b
	}
	goto F
ai:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 8
	b1 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	S = b2
	s = b3
	goto aj
as:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = S
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = s
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 8
	goto ar
ak:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aC = ca
	goto al
am:
	cc = m.G0
	aD = cc - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = s
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4987(m, S, s)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cs = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	aI = cs << 2
	goto J
K:
	m.StepsLeft = b
	return g
}
func Fn6149(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, az, aA, aB, aC, aD, D, aE, aF, aG, W, E, k, aH, aI, aJ int32
	var aK, aL, aM, aN, e, aO, aP, l, aQ, X, aR, aS, n, aT, aU, Y int32
	var aV, j, aW, aX, aY, aZ, o, a0, a1, p, a2, a3, a4, a5, a6, a7 int32
	var F, a8, a9, ba, G, H, w, bb, bc, bd, be, bf, bg, bh, I, bi int32
	var Z, bj, bk, x, bl, aa, bm, bn, ab, ac, bo, bp, bq, br, bs, bt int32
	var J, bu, bv, bw, ad, bx, K, by, bz, q, bA, bB, bC, r, bD, bE int32
	var s, bF, bG, bH, bI, bJ, bK, L, bL, bM, bN, N, O, y, bO, bP int32
	var bQ, bR, bS, bT, bU, P, bV, ae, bW, bX, z, bY, af, bZ, b0, ag int32
	var ah, b1, b2, b3, b4, b5, b6, Q, b7, b8, b9, ai, ca, R, cb, cc int32
	var A, cd, aj, ce, cf, cg, ch, ci, cj, ck, c, cl, cm, cn, co, cp int32
	var cq, cr, S, cs, ak, ct, cu, cv, t, al, B, am, cw, an, cx, cy int32
	var cz, ao, cA, cB, ap, cC, cD, cE, cF, cG, aq, cH, cI, cJ, cK, cL int32
	var cM, cN, cO, T, cP, ar, cQ, cR, cS, cT, cU, cV, cW, d, cX, cY int32
	var cZ, c0, c1, c2, c3, U, c4, as, c5, c6, c7, u, at, C, au, c8 int32
	var av, c9, da, db, aw, dc, dd, ax, de, df, dg, dh, di, ay, dj, dk int32
	var dl, dm, dn, do, f, g, h, i, dp, dq, dr, ds, dt, du, V, dv int32
	var dw, dx int32
	v = 0
	az = m.G1
	if az == 2 {
		goto l
	}
	W = v
	E = v
	k = v
m:
	aH = m.G1
	if aH == 2 {
		goto n
	}
	e = v
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	l = W
q:
	aQ = m.G1
	X = 0
	if base.B2i32(aQ == X)|base.B2i32(e == X) != 0 {
		goto r
	}
	n = E
s:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	j = l
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
w:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	o = n
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	p = k
A:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	K = j
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	q = K
E:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	r = o
G:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	s = p
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	R = q
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	A = R
M:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
O:
	cN = m.G1
	if cN == 0 {
		goto P
	}
	T = A
Q:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
l:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	W = aE
	E = aG
	k = aF
	goto m
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = i
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	m.StepsLeft = b
	return
n:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	e = aN
	goto o
p:
	aP = *(*int32)(unsafe.Add(a, _consts[56]))
	l = aP
	goto q
r:
	m.StepsLeft = b - 1
	aR = Fn9860(m, 16885854, 18)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = l
		g = E
		h = k
		i = 0
		goto a
	}
	n = aR
	goto s
t:
	m.StepsLeft = b - 1
	aU = Fn4319(m, l, n)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aV = m.G1
	if aV == Y {
		f = l
		g = n
		h = k
		i = Y
		goto a
	}
	j = aU
	goto u
v:
	*(*int32)(unsafe.Add(a, _consts[57])) = j
	goto w
x:
	m.StepsLeft = b - 1
	aY = Fn9860(m, 16889250, 4)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		f = j
		g = n
		h = k
		i = 2
		goto a
	}
	o = aY
	goto y
z:
	a1 = *(*int32)(unsafe.Add(a, _consts[58]))
	p = a1
	goto A
B:
	a3 = m.G1
	if a3 == 2 {
		goto T
	}
	G = j
	H = o
	w = p
U:
	bb = m.G1
	if bb == 2 {
		goto V
	}
	I = 0
W:
	bi = m.G1
	Z = 0
	if base.B2i32(bi == Z)|base.B2i32(I == Z) != 0 {
		goto X
	}
	x = w
Y:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	bn = m.G1
	if bn == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bx = m.G1
	if bx == 1 {
		f = j
		g = o
		h = p
		i = 3
		goto a
	}
	K = ad
	goto C
T:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(F)+8))
	G = a8
	H = a9
	w = ba
	goto U
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ac
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(J))) = G
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ab
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	ad = 0
	goto d
V:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	I = bh
	goto W
X:
	m.StepsLeft = b - 1
	bj = Fn4314(m, G, H, w)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		ab = w
		ac = 0
		goto e
	}
	x = bj
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10974(m, x)
	a = m.M
	b = m.StepsLeft
	aa = 1
	bm = m.G1
	if bm == aa {
		ab = x
		ac = aa
		goto e
	}
	goto aa
ab:
	ad = x
	goto d
D:
	*(*int32)(unsafe.Add(a, _consts[59])) = K
	bz = *(*int32)(unsafe.Add(a, _consts[57]))
	q = bz
	goto E
F:
	m.StepsLeft = b - 1
	bB = Fn9860(m, 16843089, 8)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		f = q
		g = o
		h = p
		i = 4
		goto a
	}
	r = bB
	goto G
H:
	bE = *(*int32)(unsafe.Add(a, _consts[58]))
	s = bE
	goto I
J:
	bG = m.G1
	if bG == 2 {
		goto ac
	}
	N = q
	O = r
	y = s
ad:
	bO = m.G1
	if bO == 2 {
		goto ae
	}
	P = 0
af:
	bV = m.G1
	ae = 0
	if base.B2i32(bV == ae)|base.B2i32(P == ae) != 0 {
		goto ag
	}
	z = y
ah:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(P == 1) != 0 {
		goto ai
	}
aj:
	b0 = m.G1
	if b0 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		f = q
		g = r
		h = s
		i = 5
		goto a
	}
	R = ai
	goto K
ac:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	N = bL
	O = bM
	y = bN
	goto ad
g:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = ah
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	ai = 0
	goto f
ae:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	P = bU
	goto af
ag:
	m.StepsLeft = b - 1
	bW = Fn4314(m, N, O, y)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ag = y
		ah = 0
		goto g
	}
	z = bW
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn10974(m, z)
	a = m.M
	b = m.StepsLeft
	af = 1
	bZ = m.G1
	if bZ == af {
		ag = z
		ah = af
		goto g
	}
	goto aj
ak:
	ai = z
	goto f
L:
	*(*int32)(unsafe.Add(a, _consts[60])) = R
	cc = *(*int32)(unsafe.Add(a, _consts[59]))
	A = cc
	goto M
N:
	aj = 0
	ce = m.G1
	if ce == 2 {
		goto al
	}
	c = A
am:
	cl = m.G1
	if cl == 2 {
		goto an
	}
	S = aj
ao:
	cs = m.G1
	if cs != 0 {
		goto ap
	}
	ak = base.B2i32(c == 0)
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
as:
	cw = m.G1
	an = 0
	if base.B2i32(cw == an)|base.B2i32(S == an) != 0 {
		goto at
	}
au:
	cy = m.G1
	if cy == 0 {
		goto h
	}
b:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
h:
	cM = m.G1
	if cM == 1 {
		f = A
		g = r
		h = s
		i = 6
		goto a
	}
	goto O
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	c = ck
	goto am
i:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = ap
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aq
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = c
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aq
	goto h
an:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	S = cr
	goto ao
ap:
	ak = aj
	goto aq
ar:
	if ak != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if cu&31 != 2 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = -1
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	t = cv
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = t | 131072
	if t != al {
		goto az
	}
aA:
	goto as
az:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if t == B {
		goto aB
	}
	am = B
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if t != B {
		t = B
		goto ay
	}
	goto aA
aB:
	am = al
	goto aC
at:
	m.StepsLeft = b - 1
	Fn4283(m, c, 4927, -1)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		ap = 0
		goto i
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn4962(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ao = 1
	cA = m.G1
	if cA == ao {
		ap = ao
		goto i
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cO = *(*int32)(unsafe.Add(a, _consts[60]))
	T = cO
	goto Q
R:
	ar = 0
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	d = T
aE:
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	U = ar
aG:
	c4 = m.G1
	if c4 != 0 {
		goto aH
	}
	as = base.B2i32(d == 0)
aI:
	c5 = m.G1
	if c5 == 0 {
		goto aJ
	}
aK:
	c8 = m.G1
	av = 0
	if base.B2i32(c8 == av)|base.B2i32(U == av) != 0 {
		goto aL
	}
aM:
	da = m.G1
	if da == 0 {
		goto j
	}
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(U == 1) != 0 {
		goto aN
	}
aO:
	dd = m.G1
	if dd == 0 {
		goto aP
	}
j:
	do = m.G1
	if do == 1 {
		f = T
		g = r
		h = s
		i = 7
		goto a
	}
	goto S
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	d = cW
	goto aE
k:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = ax
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ay = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + ay
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = d
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + ay
	goto j
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	U = c3
	goto aG
aH:
	as = ar
	goto aI
aJ:
	if as != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6&31 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d+68))) = -1
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	u = c7
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = u | 131072
	if u != at {
		goto aR
	}
aS:
	goto aK
aR:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if u == C {
		goto aT
	}
	au = C
aU:
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if u != C {
		u = C
		goto aQ
	}
	goto aS
aT:
	au = at
	goto aU
aL:
	m.StepsLeft = b - 1
	Fn4283(m, d, 4927, -1)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		ax = 0
		goto k
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4962(m, d, 2)
	a = m.M
	b = m.StepsLeft
	aw = 1
	dc = m.G1
	if dc == aw {
		ax = aw
		goto k
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6172(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aY, aZ, a0, a1, a2, n, a3, a4, a5, a6, a7, a8, g, av, af int32
	var aw, w, ax, a9, ba, bb, bc, bd, be, bf, h, bg, bh, ay, ag, i int32
	var ah, bi, bj, F, bk, az, G, bl, bm, bn, bo, bp, H, bq, br, bs int32
	var bt, e, ai, aA, aj, bu, bv, bw, bx, by, bz, bA, x, bB, bC, aB int32
	var c, bD, aC, aD, aE, bE, bF, o, bG, I, bH, aF, J, y, bI, K int32
	var bJ, bK, aG, bL, L, bM, aH, aI, bN, ak, al, bO, bP, bQ, bR, bS int32
	var bT, bU, aJ, am, bV, bW, bX, bY, an, bZ, b0, b1, N, O, P, Q int32
	var b2, b3, b4, b5, b6, b7, R, b8, b9, ca, cb, cc, aK, cd, j, z int32
	var ce, S, cf, cg, ch, ci, cj, T, ck, cl, cm, cn, f, ao, aL, ap int32
	var co, cp, cq, cr, cs, ct, cu, A, cv, cw, aM, d, cx, aN, aO, aP int32
	var cy, cz, p, cA, U, cB, aQ, V, B, cC, W, cD, cE, aR, cF, X int32
	var cG, aS, aT, cH, aq, ar, cI, cJ, cK, cL, cM, cN, cO, aU, as, cP int32
	var cQ, cR, cS, at, cT, cU, cV, Y, Z, aa, ab, cW, cX, cY, cZ, c0 int32
	var c1, ac, c2, c3, c4, aV, c5, c6, c7, k, c8, c9, da, C, db, D int32
	var dc, ad, dd, de, df, aW, aX, au, dg, dh, E, di, dj, dk, ae, dl int32
	var dm, dn, do, dp, q, r, s, t, u, dq, dr, ds, dt, du, dv, v int32
	var dw, dx, dy int32
	_ = dn
	l = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	g = l0
	av = l
	af = l
	aw = l
	w = l
	ax = l
h:
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	h = l
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	ag = av
	i = aw
	ah = ax
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	F = ag
n:
	bk = m.G1
	az = 0
	if base.B2i32(bk == az)|base.B2i32(h == az) != 0 {
		goto o
	}
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	j = F
	z = af
r:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	c6 = m.G1
	if c6 == 0 {
		goto u
	}
	k = g
v:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	C = z
x:
	db = m.G1
	if db != 0 {
		goto y
	}
	D = C & 4
z:
	dc = m.G1
	if dc == 0 {
		goto A
	}
	ad = C
B:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	aW = k
D:
	aX = aW
	au = ad
E:
	dg = m.G1
	if dg == 0 {
		goto F
	}
	E = aX
G:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
	ae = j
I:
	dl = m.G1
	if dl == 0 {
		goto J
	}
K:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
d:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = a3
	av = a8
	af = a4
	aw = a5
	w = a6
	ax = a7
	goto h
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = u
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ah
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	m.StepsLeft = b
	return 0
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	h = bf
	goto j
k:
	bh = m.G0
	ay = bh - 32
	m.G0 = ay
	*(*int32)(unsafe.Add(a, _consts[40])) = 58
	ag = 1
	i = ay
	ah = -1
	goto l
m:
	if ag != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	F = bj
	goto n
o:
	G = 0
	bl = m.G1
	if bl == 2 {
		goto N
	}
	e = F
	ai = G
	aA = G
	aj = G
O:
	bu = m.G1
	if bu == 2 {
		goto P
	}
	x = G
Q:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	c = aA
S:
	bD = m.G1
	aC = 0
	if base.B2i32(bD == aC)|base.B2i32(x == aC) != 0 {
		goto T
	}
	o = ai
U:
	bG = m.G1
	if bG != 0 {
		goto V
	}
	I = base.B2i32(o == -1)
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	J = o
	y = I
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	K = J
aa:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(x == 1) != 0 {
		goto ab
	}
	L = K
ac:
	bM = m.G1
	if L != 0 {
		goto ad
	}
	aH = 1
ae:
	if aH == 0 {
		aJ = L
		am = y
		goto af
	}
	aI = L
ag:
	bN = m.G1
	if bN == 0 {
		goto ah
	}
	ak = aI
	al = y
ai:
	bO = m.G1
	if bO == 0 {
		goto aj
	}
ak:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(x == 2) != 0 {
		goto al
	}
am:
	bU = m.G1
	if bU == 0 {
		goto an
	}
	aJ = ak
	am = al
af:
	bV = m.G1
	if bV == 0 {
		goto ao
	}
	an = e
ap:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(x == 3) != 0 {
		goto aq
	}
ar:
	b1 = m.G1
	if b1 == 0 {
		goto as
	}
e:
	cb = m.G1
	if cb == 1 {
		q = g
		r = F
		s = af
		t = w
		u = 0
		goto a
	}
	goto p
N:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	br = *(*int32)(unsafe.Add(a, uint32(H)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = bq
	ai = bs
	aA = bt
	aj = br
	goto O
b:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	goto e
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	x = bA
	goto Q
R:
	bC = m.G0
	aB = bC - 48
	m.G0 = aB
	c = aB
	goto S
T:
	aD = 1
	aE = 0
	m.StepsLeft = b - 1
	bE = Fn12318(m, e, aD, aE)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == aD {
		N = e
		O = ai
		P = aj
		Q = aE
		goto b
	}
	o = bE
	goto U
V:
	I = aj
	goto W
X:
	if I != 0 {
		ak = o
		al = I
		goto ai
	}
	aF = o&-2 | base.B2i32(2 < e)
	J = base.B2i32(aF == o)
	y = aF
	goto Y
Z:
	if J != 0 {
		aI = J
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	K = c + 32
	goto aa
ab:
	m.StepsLeft = b - 1
	bK = Fn12318(m, e, 2, K)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bL = m.G1
	if bL == aG {
		N = e
		O = K
		P = y
		Q = aG
		goto b
	}
	L = bK
	goto ac
ad:
	aH = bM
	goto ae
ah:
	m.G0 = c + 48
	goto e
aj:
	m.StepsLeft = b - 1
	bP = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	m.StepsLeft = b - 1
	bR = Fn12440(m, bQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	goto ak
al:
	m.StepsLeft = b - 1
	Fn4989(m, 16818772, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		N = e
		O = ak
		P = al
		Q = 2
		goto b
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	bW = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.StepsLeft = b - 1
	bY = Fn12440(m, bX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	an = c + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4989(m, 16818712, an)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		N = an
		O = aJ
		P = am
		Q = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aK = g + 4
	cd = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = aK
	z = cd
	goto r
s:
	S = 0
	cf = m.G1
	if cf == 2 {
		goto at
	}
	f = z
	ao = S
	aL = S
	ap = S
au:
	co = m.G1
	if co == 2 {
		goto av
	}
	A = S
aw:
	cv = m.G1
	if cv == 0 {
		goto ax
	}
	d = aL
ay:
	cx = m.G1
	aN = 0
	if base.B2i32(cx == aN)|base.B2i32(A == aN) != 0 {
		goto az
	}
	p = ao
aA:
	cA = m.G1
	if cA != 0 {
		goto aB
	}
	U = base.B2i32(p == -1)
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	V = p
	B = U
aE:
	cC = m.G1
	if cC == 0 {
		goto aF
	}
	W = V
aG:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(A == 1) != 0 {
		goto aH
	}
	X = W
aI:
	cG = m.G1
	if X != 0 {
		goto aJ
	}
	aS = 1
aK:
	if aS == 0 {
		aU = X
		as = B
		goto aL
	}
	aT = X
aM:
	cH = m.G1
	if cH == 0 {
		goto aN
	}
	aq = aT
	ar = B
aO:
	cI = m.G1
	if cI == 0 {
		goto aP
	}
aQ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(A == 2) != 0 {
		goto aR
	}
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	aU = aq
	as = ar
aL:
	cP = m.G1
	if cP == 0 {
		goto aU
	}
	at = f
aV:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(A == 3) != 0 {
		goto aW
	}
aX:
	cV = m.G1
	if cV == 0 {
		goto aY
	}
f:
	aV = 1
	c5 = m.G1
	if c5 == aV {
		q = g
		r = j
		s = z
		t = w
		u = aV
		goto a
	}
	goto t
at:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(T)))
	cl = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(T)+8))
	f = ck
	ao = cm
	aL = cn
	ap = cl
	goto au
c:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = ab
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aa
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	goto f
av:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	A = cu
	goto aw
ax:
	cw = m.G0
	aM = cw - 48
	m.G0 = aM
	d = aM
	goto ay
az:
	aO = 1
	aP = 0
	m.StepsLeft = b - 1
	cy = Fn12318(m, f, aO, aP)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aO {
		Y = f
		Z = ao
		aa = ap
		ab = aP
		goto c
	}
	p = cy
	goto aA
aB:
	U = ap
	goto aC
aD:
	if U != 0 {
		aq = p
		ar = U
		goto aO
	}
	aQ = p&-2 | base.B2i32(2 < f)
	V = base.B2i32(aQ == p)
	B = aQ
	goto aE
aF:
	if V != 0 {
		aT = V
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	W = d + 32
	goto aG
aH:
	m.StepsLeft = b - 1
	cE = Fn12318(m, f, 2, W)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cF = m.G1
	if cF == aR {
		Y = f
		Z = W
		aa = B
		ab = aR
		goto c
	}
	X = cE
	goto aI
aJ:
	aS = cG
	goto aK
aN:
	m.G0 = d + 48
	goto f
aP:
	m.StepsLeft = b - 1
	cJ = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	m.StepsLeft = b - 1
	cL = Fn12440(m, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cL
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4989(m, 16818772, d)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		Y = f
		Z = aq
		aa = ar
		ab = 2
		goto c
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	cQ = Fn5222(m)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	m.StepsLeft = b - 1
	cS = Fn12440(m, cR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = cS
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	at = d + 16
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4989(m, 16818712, at)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		Y = at
		Z = aU
		aa = as
		ab = 3
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c7 = *(*int32)(unsafe.Add(a, uint32(g)))
	k = c7
	goto v
w:
	m.StepsLeft = b - 1
	c9 = Fn12318(m, k, 3, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		q = k
		r = j
		s = z
		t = w
		u = 2
		goto a
	}
	C = c9
	goto x
y:
	D = w
	goto z
A:
	if D != 0 {
		aX = k
		au = C
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C | 4
	ad = i + 16
	goto B
C:
	m.StepsLeft = b - 1
	de = Fn12318(m, k, 4, ad)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		q = k
		r = j
		s = ad
		t = D
		u = 3
		goto a
	}
	aW = de
	goto D
F:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	E = dh
	goto G
H:
	m.StepsLeft = b - 1
	dj = Fn12318(m, E, 3, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		q = E
		r = j
		s = au
		t = D
		u = 4
		goto a
	}
	ae = dj
	goto I
J:
	if ae&4 != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae | 4
	goto K
L:
	m.StepsLeft = b - 1
	dn = Fn12318(m, E, 4, i)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		q = E
		r = ae
		s = au
		t = D
		u = 5
		goto a
	}
	goto d
M:
	m.G0 = i + 32
	m.StepsLeft = b
	return ah
}
func Fn6330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, U, V, W, X, x, Y, Z, h, k, aa, ab, ac, ad, ae int32
	var af, ag, d, ah, y, p, z, ai, aj, A, c, B, i, C, D, q int32
	var ak, E, al, am, j, an, F, ao, G, H, ap, aq, l, ar, I, as int32
	var at, e, au, av, aw, J, ax, ay, n, az, aA, aB, r, aC, s, aD int32
	var aE, aF, aG, aH, K, aI, aJ, L, N, aK, aL, aM, aN, aO, aP, aQ int32
	var O, aR, aS, t, P, u, v, aT, Q, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, R, a2, a3, a4, a5, a6, a7, w, a8, a9, ba, f, g, bb, bc int32
	var bd, be, bf, bg, S, bh, bi, bj int32
	o = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	h = l0
	k = l1
e:
	aa = m.G1
	if aa == 2 {
		goto f
	}
	d = o
g:
	ah = m.G1
	if ah == 0 {
		goto h
	}
	p = o
	z = o
i:
	ai = m.G1
	aj = m.G1
	if aj != 0 {
		goto j
	}
	if z != 0 {
		H = h
		goto k
	}
	A = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	if A != 0 {
		goto l
	}
	c = h
m:
	if c == 0 {
		e = c
		goto b
	}
	if c&3 != 0 {
		e = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&2048 != 0 {
		e = c
		goto b
	}
	i = c
	C = base.B2i32(B&16415 != 16389)
n:
	if C != 0 {
		goto o
	}
	D = 1
p:
	q = 0
	ak = m.G1
	if base.B2i32(ak == q)|base.B2i32(d == q) != 0 {
		goto q
	}
	E = q
r:
	if E != 0 {
		goto s
	}
t:
	am = m.G1
	if am == 0 {
		goto u
	}
	H = i
k:
	ap = m.G1
	if ap == 0 {
		goto v
	}
	l = H
w:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	at = m.G1
	if at == 0 {
		goto z
	}
	e = l
b:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
B:
	aw = m.G1
	if aw == 0 {
		goto C
	}
	J = e
D:
	ax = m.G1
	if ax == 0 {
		goto E
	}
	n = J
F:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
H:
	aB = m.G1
	if aB == 0 {
		goto I
	}
	r = n
J:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	a6 = m.G1
	if a6 == 0 {
		goto M
	}
	w = r
N:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	ba = m.G1
	if ba == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 8
	X = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = Y
	k = Z
	goto e
a:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = g
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = k
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 8
	m.StepsLeft = b
	return 0
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	d = ag
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(h+12)))
	p = y
	z = base.B2i32(y == 0)
	goto i
j:
	i = h
	C = p
	goto n
l:
	c = A
	goto m
o:
	D = ai
	goto p
q:
	E = D
	goto r
s:
	m.StepsLeft = b - 1
	Fn9432(m, i)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		f = i
		g = 0
		goto a
	}
	goto t
u:
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if j == 0 {
		J = j
		goto D
	}
	an = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if an < 0 {
		r = j
		goto J
	}
	F = j + 12
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if k&-3 != 0 {
		goto R
	}
	G = 0
S:
	*(*int32)(unsafe.Add(a, uint32(F))) = ao&-9 | G
	m.StepsLeft = b
	return k
R:
	G = 8
	goto S
v:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	l = aq
	goto w
x:
	m.StepsLeft = b - 1
	Fn4959(m, l, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	I = 1
	as = m.G1
	if as == I {
		f = l
		g = I
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn5100(m, e)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		f = e
		g = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ay = *(*int32)(unsafe.Add(a, _consts[7]))
	n = ay
	goto F
G:
	m.StepsLeft = b - 1
	Fn4959(m, n, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		f = n
		g = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	s = 0
	aD = m.G1
	if aD == 2 {
		goto T
	}
	L = s
	N = s
U:
	aK = m.G1
	if aK == 2 {
		goto V
	}
	O = s
W:
	aR = m.G1
	if aR == 0 {
		goto X
	}
	u = L
	v = N
Y:
	aT = m.G1
	Q = 0
	if base.B2i32(aT == Q)|base.B2i32(O == Q) != 0 {
		goto Z
	}
aa:
	aV = m.G1
	if aV == 0 {
		goto ab
	}
c:
	a5 = m.G1
	if a5 == 1 {
		f = r
		g = 4
		goto a
	}
	goto L
T:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 8
	aH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(K)))
	aJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	L = aJ
	N = aI
	goto U
ac:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = v
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = u
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 8
	goto c
V:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = aQ
	goto W
X:
	aS = m.G0
	t = aS - 16
	m.G0 = t
	m.StepsLeft = b - 1
	P = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = P
	u = P
	v = t
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10059(m, u)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = v + 16
	goto c
M:
	a7 = *(*int32)(unsafe.Add(a, _consts[7]))
	w = a7
	goto N
O:
	m.StepsLeft = b - 1
	Fn4959(m, w, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		f = w
		g = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, W, X, Y, Z, aa, r, ab, ac, ad, c, h, G, ae, af, ag int32
	var ah, ai, aj, ak, d, al, k, am, s, l, an, H, t, ao, I, ap int32
	var aq, n, J, K, i, u, ar, L, as, at, p, au, av, aw, ax, N int32
	var v, ay, j, o, az, aA, aB, O, w, aC, aD, q, aE, aF, aG, x int32
	var y, aH, z, aI, aJ, aK, aL, aM, P, aN, aO, Q, R, aP, aQ, aR int32
	var aS, aT, aU, aV, S, aW, aX, A, T, B, C, aY, U, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, V, a7, a8, a9, ba, bb, bc, D, bd, be, bf int32
	var e, f, g, bg, bh, bi, bj, bk, bl, E, bm, bn, bo int32
	F = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	c = l0
	h = l1
	G = F
e:
	ae = m.G1
	if ae == 2 {
		goto f
	}
	d = F
g:
	al = m.G1
	if al != 0 {
		goto h
	}
	k = base.B2i32(c == 0)
i:
	am = m.G1
	if am == 0 {
		goto j
	}
	l = k
k:
	an = m.G1
	if l != 0 {
		goto l
	}
	H = 1
m:
	t = 0
	ao = m.G1
	if base.B2i32(ao == t)|base.B2i32(d == t) != 0 {
		goto n
	}
	I = t
o:
	if I != 0 {
		goto p
	}
q:
	aq = m.G1
	if aq == 0 {
		goto r
	}
	i = c
	u = l
s:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
u:
	at = m.G1
	if at != 0 {
		goto v
	}
	p = base.B2i32(h&1 == 0)
w:
	au = m.G1
	if p|au != 0 {
		goto x
	}
	v = h >> 1
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	j = i
	o = v
b:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	aB = m.G1
	if aB == 0 {
		goto C
	}
	O = j
	w = o
D:
	aC = m.G1
	if aC == 0 {
		goto E
	}
	q = O
F:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	aG = m.G1
	if aG == 0 {
		goto I
	}
	x = q
	y = w
J:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	D = x
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
P:
	bf = m.G1
	if bf == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = ab
	h = ad
	G = ac
	goto e
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = g
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = f
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 12
	m.StepsLeft = b
	return 0
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	d = ak
	goto g
h:
	k = G
	goto i
j:
	if k != 0 {
		j = c
		o = k
		goto b
	}
	if c&3 != 0 {
		j = c
		o = k
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s&2048 != 0 {
		j = c
		o = s
		goto b
	}
	l = base.B2i32(s&16415 != 16389)
	goto k
l:
	H = an
	goto m
n:
	I = H
	goto o
p:
	m.StepsLeft = b - 1
	Fn9432(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		e = c
		f = l
		g = 0
		goto a
	}
	goto q
r:
	n = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if n == 0 {
		O = n
		w = l
		goto D
	}
	J = *(*int32)(unsafe.Add(a, uint32(n+8)))
	K = base.B2i32(J < 0)
	if J < 0 {
		x = n
		y = K
		goto J
	}
	i = n
	u = K
	goto s
t:
	m.StepsLeft = b - 1
	Fn6181(m, i)
	a = m.M
	b = m.StepsLeft
	L = 1
	as = m.G1
	if as == L {
		e = i
		f = u
		g = L
		goto a
	}
	goto u
v:
	p = u
	goto w
x:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 2) != 0 {
		goto R
	}
	N = p
S:
	v = N
	goto y
R:
	m.StepsLeft = b - 1
	aw = Fn7322(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		e = i
		f = p
		g = 2
		goto a
	}
	N = aw
	goto S
z:
	*(*int32)(unsafe.Add(a, uint32(i+20))) = v
	m.StepsLeft = b
	return h
A:
	m.StepsLeft = b - 1
	Fn5100(m, j)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		e = j
		f = o
		g = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	q = aD
	goto F
G:
	m.StepsLeft = b - 1
	Fn4959(m, q, 16849150, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		e = q
		f = w
		g = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	z = 0
	aI = m.G1
	if aI == 2 {
		goto T
	}
	Q = z
	R = z
U:
	aP = m.G1
	if aP == 2 {
		goto V
	}
	S = z
W:
	aW = m.G1
	if aW == 0 {
		goto X
	}
	B = Q
	C = R
Y:
	aY = m.G1
	U = 0
	if base.B2i32(aY == U)|base.B2i32(S == U) != 0 {
		goto Z
	}
aa:
	a0 = m.G1
	if a0 == 0 {
		goto ab
	}
c:
	ba = m.G1
	if ba == 1 {
		e = x
		f = y
		g = 5
		goto a
	}
	goto L
T:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(P)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = aO
	R = aN
	goto U
ac:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(V))) = C
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = B
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 8
	goto c
V:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	S = aV
	goto W
X:
	aX = m.G0
	A = aX - 16
	m.G0 = A
	m.StepsLeft = b - 1
	T = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	B = T
	C = A
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10059(m, B)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = C + 16
	goto c
M:
	bc = *(*int32)(unsafe.Add(a, _consts[7]))
	D = bc
	goto N
O:
	m.StepsLeft = b - 1
	Fn4959(m, D, 19360624, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		e = D
		f = y
		g = 6
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, Y, Z, aa, ab, h, ac, ad, ae, af, ag, ah, d, e, i, c int32
	var j, f, ai, aj, ak, al, am, an, ao, l, ap, o, aq, G, H, I int32
	var J, n, p, ar, K, q, as, L, N, at, au, r, av, s, aw, g int32
	var ax, O, ay, P, az, t, aA, z, aB, aC, u, aD, aE, aF, aG, aH int32
	var aI, Q, aJ, aK, v, A, aL, aM, aN, aO, aP, aQ, aR, B, aS, R int32
	var aT, aU, C, aV, S, aW, aX, T, U, aY, aZ, a0, a1, a2, a3, V int32
	var a4, a5, a6, a7, a8, D, E, a9, ba, F, bb, bc, bd, w, x, y int32
	var be, bf, bg, bh, bi, bj, k, bk, bl, bm int32
	var W int64
	X = m.G1
	if X == 2 {
		goto h
	}
	d = l0
	e = l1
	i = l2
	c = l3
	j = l4
	f = l5
i:
	ai = m.G1
	if ai == 2 {
		goto j
	}
	l = 0
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	o = i
m:
	aq = m.G1
	if aq == 0 {
		goto n
	}
	q = o
o:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(l == L) != 0 {
		goto p
	}
	r = q
q:
	av = m.G1
	if av == 0 {
		goto r
	}
s:
	s = r
t:
	aw = m.G1
	if aw|s == 0 {
		D = d
		E = s
		goto d
	}
	g = s
e:
	ax = m.G1
	if ax == 0 {
		goto u
	}
v:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
x:
	t = g
b:
	aA = m.G1
	if aA == 0 {
		goto y
	}
	z = t
z:
	aB = m.G1
	if aB == 0 {
		goto A
	}
	u = d
B:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	D = u
	E = z
d:
	a9 = m.G1
	if a9 == 0 {
		goto F
	}
	F = D
G:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	bd = m.G1
	if bd == 0 {
		goto J
	}
	m.StepsLeft = b
	return
h:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d = ac
	e = ad
	i = ae
	c = af
	j = ag
	f = ah
	goto i
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = y
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = f
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 24
	m.StepsLeft = b
	return
j:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	l = ao
	goto k
l:
	if i != 0 {
		g = i
		goto e
	}
	if f != 2 {
		g = i
		goto e
	}
	if c == 0 {
		t = i
		goto b
	}
	o = base.B2i32(j&2 == 0)
	goto m
n:
	if o == 0 {
		goto K
	}
	if j&4 == 0 {
		D = d
		E = o
		goto d
	}
	if j&8 != 0 {
		goto L
	}
	K = 34
M:
	q = K
	goto o
K:
	G = 1
	H = 0
	if c == H {
		n = H
		goto f
	}
	W = base.I64_extend_i32_u(c) * base.I64_extend_i32_u(G)
	I = base.I32_wrap_i64(W)
	if uint32(c|G) < 65536 {
		n = I
		goto f
	}
	if base.I32_wrap_i64(int64(uint64(W)>>32)) != 0 {
		goto N
	}
	J = I
O:
	n = J
f:
	m.StepsLeft = b - 1
	p = Fn12590(m, n)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p-4))))
	if ar&3 == 0 {
		goto c
	}
	if n == 0 {
		goto c
	}
	base.MemoryFill(m, p, int32(0), n)
c:
	s = p
	goto t
N:
	J = -1
	goto O
L:
	K = 33
	goto M
p:
	N = 0
	m.StepsLeft = b - 1
	at = Fn12281(m, N, c, 3, q, -1, 0)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		w = d
		x = q
		y = N
		goto a
	}
	r = at
	goto q
r:
	if r == -1 {
		z = r
		goto z
	}
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	O = 0
	*(*int32)(unsafe.Add(a, uint32(e+16))) = O
	*(*int32)(unsafe.Add(a, uint32(e+8))) = j & -513
	*(*int32)(unsafe.Add(a, uint32(e+4))) = c
	*(*int32)(unsafe.Add(a, uint32(e+12))) = f
	if f == O {
		t = g
		goto b
	}
	if f&3 != 0 {
		t = g
		goto b
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5526(m, d, f)
	a = m.M
	b = m.StepsLeft
	P = 1
	az = m.G1
	if az == P {
		w = d
		x = g
		y = P
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return
A:
	aC = *(*int32)(unsafe.Add(a, _consts[40]))
	u = aC
	goto B
C:
	aE = m.G1
	if aE == 2 {
		goto P
	}
	v = u
	A = 16834314
Q:
	aL = m.G1
	if aL == 2 {
		goto R
	}
	B = 0
S:
	aS = m.G1
	R = 0
	if base.B2i32(aS == R)|base.B2i32(B == R) != 0 {
		goto T
	}
	C = v
U:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(B == 1) != 0 {
		goto V
	}
W:
	aX = m.G1
	if aX == 0 {
		goto X
	}
Y:
	a7 = m.G1
	if a7 == 1 {
		w = u
		x = z
		y = 2
		goto a
	}
	goto D
P:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	v = aJ
	A = aK
	goto Q
g:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = U
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(V))) = T
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = A
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 8
	goto Y
R:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	B = aR
	goto S
T:
	m.StepsLeft = b - 1
	aT = Fn5085(m, v, A)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		T = v
		U = 0
		goto g
	}
	C = aT
	goto U
V:
	m.StepsLeft = b - 1
	Fn5130(m, C)
	a = m.M
	b = m.StepsLeft
	S = 1
	aW = m.G1
	if aW == S {
		T = C
		U = S
		goto g
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ba = *(*int32)(unsafe.Add(a, _consts[61]))
	F = ba
	goto G
H:
	m.StepsLeft = b - 1
	Fn4959(m, F, 16985585, 0)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		w = F
		x = E
		y = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6518(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, ah, c, B int32
	var C, H, I, l, n, ai, aj, ak, al, am, an, ao, o, ap, aq, J int32
	var f, g, ar, as, K, L, D, h, i, at, t, E, F, au, N, av int32
	var aw, O, ax, P, ay, Q, u, p, az, aA, R, aB, v, aC, aD, aE int32
	var j, q, r, s, aF, aG, aH, S, T, U, V, aI, aJ, G, aK, aL int32
	var aM, w, x, y, z, A, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	k = 0
	W = m.G1
	if W == 2 {
		goto c
	}
	c = l0
	B = l1
	C = l2
	H = k
	I = k
	l = k
	n = k
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	o = k
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	f = H
	g = I
h:
	ar = m.G1
	if ar == 0 {
		goto i
	}
	D = f
	h = l
	i = n
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	F = D
l:
	au = m.G1
	N = 0
	if base.B2i32(au == N)|base.B2i32(o == N) != 0 {
		goto m
	}
n:
	aw = m.G1
	if aw == 0 {
		goto o
	}
	O = F
p:
	ax = m.G1
	if ax == 0 {
		goto q
	}
	u = c
	p = O
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(o == 1) != 0 {
		goto s
	}
	v = u
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	j = v
	q = p
	r = h
	s = i
b:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	aH = m.G1
	if aH == 0 {
		goto x
	}
	S = j
	T = q
	U = r
	V = s
y:
	aI = m.G1
	if aI == 0 {
		goto z
	}
	G = S
A:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(o == 3) != 0 {
		goto B
	}
C:
	aM = m.G1
	if aM == 0 {
		goto D
	}
	m.StepsLeft = b
	return
c:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 28
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ab
	B = ah
	C = ac
	H = ad
	I = ae
	l = af
	n = ag
	goto d
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 28
	m.StepsLeft = b
	return
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	o = ao
	goto f
g:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	f = base.B2i32(c == 0)
	g = J
	goto h
i:
	if f != 0 {
		j = c
		q = f
		r = l
		s = n
		goto b
	}
	if c&3 != 0 {
		j = c
		q = f
		r = l
		s = n
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if as&31 != 12 {
		j = c
		q = f
		r = l
		s = n
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	D = L
	h = K
	i = L
	goto j
k:
	t = D
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 19360848 {
		O = t
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if E != 0 {
		t = E
		goto E
	}
	F = E
	goto l
m:
	m.StepsLeft = b - 1
	Fn4999(m, i, 19360848)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		w = c
		x = F
		y = h
		z = i
		A = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	P = c + 20
	if h&1 == 0 {
		goto F
	}
	Q = P
G:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	u = Q
	p = g + 12
	goto r
F:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = ay
	goto G
s:
	m.StepsLeft = b - 1
	aA = Fn6516(m, u, p, C)
	a = m.M
	b = m.StepsLeft
	R = 1
	aB = m.G1
	if aB == R {
		w = u
		x = p
		y = h
		z = i
		A = R
		goto a
	}
	v = aA
	goto t
u:
	aD = base.B2i32(v == 0)
	if v == 0 {
		S = aD
		T = p
		U = h
		V = i
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(B))) = aE
	m.G0 = g + 16
	m.StepsLeft = b
	return
v:
	m.StepsLeft = b - 1
	Fn5000(m, j, 16829921)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		w = j
		x = q
		y = r
		z = s
		A = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aJ = *(*int32)(unsafe.Add(a, _consts[62]))
	G = aJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn4959(m, G, 16987301, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		w = G
		x = T
		y = U
		z = V
		A = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aY, aZ, a0, a1, a2, c, a3, a4, a5, a6, a7, a8, a9, v, d int32
	var n, ak, al, am, an, ba, bb, bc, bd, be, bf, bg, w, bh, bi, ao int32
	var K, x, bj, L, o, bk, N, ap, bl, bm, O, aq, bn, bo, P, ar int32
	var bp, bq, as, y, br, Q, R, at, au, j, av, z, p, q, r, bs int32
	var aw, A, bt, ax, k, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD int32
	var bE, bF, S, s, T, ay, az, B, C, bG, bH, bI, bJ, bK, bL, bM int32
	var D, bN, bO, aA, E, F, bP, bQ, G, bR, aB, aC, bS, bT, t, bU int32
	var aD, H, bV, aE, bW, aF, bX, f, bY, aG, bZ, aH, U, V, b0, b1 int32
	var b2, W, b3, X, Y, Z, aa, ab, b4, b5, b6, b7, b8, b9, g, ca int32
	var cb, cc, aI, cd, aJ, l, ce, aK, aL, cf, aM, aN, cg, aO, aP, I int32
	var J, ch, aQ, ci, cj, aR, ck, aS, u, cl, aT, aU, cm, cn, ac, ad int32
	var co, cp, cq, aV, cr, ae, cs, af, aW, ct, aX, cu, ag, ah, ai, aj int32
	var cv, cw, cx, cy, cz, cA, h, cB, cC, cD int32
	i = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	v = l0
	d = l1
	n = l2
	ak = i
	al = i
	am = i
	an = i
j:
	ba = m.G1
	if ba == 2 {
		goto k
	}
	w = i
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	j = n
	av = i
	z = ak
	p = al
	q = am
	r = an
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	A = z
p:
	bt = m.G1
	ax = 0
	if base.B2i32(bt == ax)|base.B2i32(w == ax) != 0 {
		goto q
	}
	aJ = A
r:
	l = aJ
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	I = v
	J = d
u:
	ch = m.G1
	if I != 0 {
		goto v
	}
	aQ = 1
w:
	if aQ != 0 {
		goto x
	}
	u = J
y:
	cl = m.G1
	if cl == 0 {
		goto z
	}
	ad = I
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(w == 2) != 0 {
		goto B
	}
	aV = u
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 28
	a2 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = a3
	d = a4
	n = a5
	ak = a6
	al = a9
	am = a7
	an = a8
	goto j
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aj
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	m.StepsLeft = b
	return 0
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	w = bg
	goto l
m:
	bi = m.G0
	ao = 16
	K = bi - ao
	m.G0 = K
	x = 0
	bj = m.G0
	L = bj - ao
	if 174 < uint32(n) {
		goto E
	}
	o = n
F:
	if o == 0 {
		Q = x
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(bk) <= uint32(o) {
		Q = x
		goto c
	}
	N = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = N
	ap = N + 20
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if bl&1 == 0 {
		goto G
	}
	O = ap
H:
	aq = int32(uint32(o) >> 9)
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(bn) <= uint32(aq) {
		y = x
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O+4)))
	P = *(*int32)(unsafe.Add(a, uint32(bo+aq<<2)))
	if P == 0 {
		y = x
		goto d
	}
	ar = P + 20
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bp&1 == 0 {
		goto I
	}
	as = ar
J:
	y = as + o&511<<3 + 8
d:
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = L + 12
	if y == 0 {
		goto K
	}
	br = *(*int32)(unsafe.Add(a, uint32(y+4)))
	Q = br
c:
	R = Q
L:
	at = *(*int32)(unsafe.Add(a, uint32(R+12)))
	au = at + d + 1
	j = at
	av = base.B2i32(1023 < uint32(au))
	z = K
	p = au
	q = K
	r = R
	goto n
E:
	o = int32(uint32(n) >> 4)
	goto F
G:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	O = bm
	goto H
I:
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bq
	goto J
K:
	R = 0
	goto L
o:
	if av != 0 {
		A = q + 12
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 0
	aw = z - (p+15)&-16
	m.G0 = aw
	l = aw
	goto s
q:
	k = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	S = A
	s = p
	T = k
	ay = k
	az = k
	B = k
	C = k
N:
	bG = m.G1
	if bG == 2 {
		goto O
	}
	D = k
P:
	bN = m.G1
	if bN == 0 {
		goto Q
	}
	E = ay
	F = az
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	G = S
T:
	bR = m.G1
	aB = 0
	if base.B2i32(bR == aB)|base.B2i32(D == aB) != 0 {
		goto U
	}
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	t = G
X:
	bU = m.G1
	if bU == 0 {
		goto Y
	}
	H = E
Z:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(D == 1) != 0 {
		goto aa
	}
	f = H
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
	U = B
	V = C
ad:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(D == 2) != 0 {
		goto ae
	}
	W = t
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cd = m.G1
	if cd == 1 {
		ag = v
		ah = d
		ai = A
		aj = 0
		goto a
	}
	aJ = aI
	goto r
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	S = bz
	s = bF
	T = bA
	ay = bB
	az = bC
	B = bD
	C = bE
	goto N
b:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ab
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aa
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 28
	aI = 0
	goto e
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	D = bM
	goto P
Q:
	bO = m.G0
	aA = bO - 16
	m.G0 = aA
	E = base.B2i32(0 <= s)
	F = aA
	goto R
S:
	if E != 0 {
		t = S
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	G = bQ
	goto T
U:
	aC = 0
	m.StepsLeft = b - 1
	Fn4959(m, G, 16967202, aC)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		X = G
		Y = E
		Z = B
		aa = C
		ab = aC
		goto b
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	aD = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	H = aD
	goto Z
aa:
	aE = 0
	m.StepsLeft = b - 1
	bW = Fn5518(m, H, aE, 32794, 1610612736, aE, 16)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bX = m.G1
	if bX == aF {
		X = t
		Y = H
		Z = B
		aa = C
		ab = aF
		goto b
	}
	f = bW
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5528(m, f)
	a = m.M
	b = m.StepsLeft
	aG = f + 12
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(bZ)
	aH = f + 4
	*(*int64)(unsafe.Add(a, uint32(aH))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	U = aG
	V = aH
	goto ad
ae:
	m.StepsLeft = b - 1
	b1 = Fn5695(m, s)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		X = t
		Y = f
		Z = U
		aa = V
		ab = 2
		goto b
	}
	W = b1
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = s
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(T)
	m.G0 = F + 16
	aI = W
	goto e
t:
	if d != 0 {
		goto ah
	}
ai:
	aK = r + 16
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if aL&8192 != 0 {
		goto aj
	}
	aM = aK
ak:
	aN = d + l
	if j == 0 {
		goto f
	}
	if j == 0 {
		goto f
	}
	base.MemoryCopy(m, aN, aM, j)
f:
	cg = 62
	*(*uint8)(unsafe.Add(a, uint32(aN+j))) = uint8(cg)
	aO = 127
	aP = int32(uint32(aL)>>22) & aO
	I = base.B2i32(aP != aO)
	J = aP
	goto u
ah:
	base.MemoryCopy(m, l, v, d)
	goto ai
aj:
	cf = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = cf
	goto ak
v:
	aQ = ch
	goto w
x:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(w == 1) != 0 {
		goto al
	}
	aS = J
am:
	u = aS
	goto y
al:
	m.StepsLeft = b - 1
	cj = Fn4484(m, r)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		ag = I
		ah = J
		ai = l
		aj = aR
		goto a
	}
	aS = cj
	goto am
z:
	aT = 0
	if u < aT {
		ac = aT
		goto g
	}
	aU = u & 16777215
	cm = *(*int32)(unsafe.Add(a, _consts[8]))
	if cm <= aU {
		ac = 0
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aU<<4)+uint32(_consts[9])))
	ac = cn
g:
	ad = ac
	goto A
B:
	m.StepsLeft = b - 1
	cp = Fn9578(m, l, p, ad)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ag = ad
		ah = u
		ai = l
		aj = 2
		goto a
	}
	aV = cp
	goto C
D:
	ae = q + 12
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cs == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW
	if af == aW {
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(af+8)))
	aX = af + 4
	cu = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(aX))) = 0
	m.StepsLeft = b - 1
	Fn5720(m, cu, ct)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = q + 16
	m.StepsLeft = b
	return aV
}
func Fn6742(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, aA, aB, aC, aD, aE, l, aF, aG, aH, g, W, X, aI, aJ, aK int32
	var aL, aM, aN, aO, n, aP, Y, t, j, aQ, aR, k, aS, Z, aa, G int32
	var aT, ab, aU, aV, H, aW, I, aX, J, ac, ad, K, u, aY, ae, aZ int32
	var a0, a1, a2, a3, L, a4, af, a5, a6, a7, a8, a9, ba, bb, ag, bc int32
	var ah, bd, v, be, ai, aj, bf, bg, d, bh, ak, al, am, bi, an, bj int32
	var bk, bl, bm, bn, bo, bp, N, bq, br, bs, O, ao, bt, P, bu, w int32
	var ap, bv, bw, bx, aq, ar, x, y, by, bz, bA, as, e, o, bB, Q int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, R, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, at, bT, bU, bV, bW, bX, bY, bZ, au, b0, b1, b2, b3, b4 int32
	var b5, b6, z, A, B, C, b7, b8, b9, ca, cb, cc, p, cd, ce, cf int32
	var av, cg, ch, S, h, ci, b, T, q, cj, ck, i, aw, ax, f, ay int64
	var az, U, V, r, s, D, E int64
	F = 0
	av = 0
	aA = m.G1
	if aA == 2 {
		goto f
	}
	g = l0
	W = F
	S = av
	X = F
	h = av
g:
	aI = m.G1
	if aI == 2 {
		goto h
	}
	n = F
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	t = W
	j = X
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	k = t
	b = S
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	G = g
o:
	aT = m.G1
	ab = 0
	if base.B2i32(aT == ab)|base.B2i32(n == ab) != 0 {
		goto p
	}
	H = G
q:
	aW = m.G1
	if aW == 0 {
		e = H
		o = k
		r = b
		s = h
		goto a
	}
	I = H
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	K = I
	u = k
	q = h
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	P = K
v:
	bu = m.G1
	if bu == 0 {
		e = P
		o = u
		r = b
		s = q
		goto a
	}
	w = P
	ap = u
	ay = b
	az = q
w:
	bv = m.G1
	if bv != 0 {
		goto x
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(w+4))))
	bx = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aq = bw<<9 | 66
	ar = bx
y:
	x = aq
	U = ay
	V = az
	y = ar
z:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto A
	}
	as = y
B:
	e = as
	o = x
	r = U
	s = V
a:
	bB = m.G1
	if bB != 0 {
		goto C
	}
	Q = base.B2i32(e == 0)
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
F:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 3) != 0 {
		goto G
	}
c:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 28
	aE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	cg = *(*int64)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ch = *(*int64)(unsafe.Add(a, uint32(l)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	g = aF
	W = aH
	S = cg
	X = aG
	h = ch
	goto g
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = C
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(p))) = z
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = A
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = E
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 28
	m.StepsLeft = c
	return 0
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	n = aO
	goto i
j:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	t = base.B2i32(2 < uint32(Y))
	j = Y
	goto k
l:
	if t != 0 {
		w = g
		ap = t
		ay = S
		az = h
		goto w
	}
	ci = *(*int64)(unsafe.Add(a, uint32(g+8)))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	k = aR
	b = ci
	goto m
n:
	if k != 0 {
		I = g
		goto r
	}
	Z = base.B2i32(1073741823 < uint64(b))
	if Z != 0 {
		G = Z
		goto o
	}
	aa = 1
	e = base.I32_wrap_i64(b)<<(uint(aa)%32) | aa
	o = k
	r = b
	s = h
	goto a
p:
	m.StepsLeft = c - 1
	aU = Fn4140(m, b)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		z = G
		A = k
		D = b
		B = j
		E = h
		C = 0
		goto b
	}
	H = aU
	goto q
s:
	J = base.B2i32(0 <= b)
	if J == 0 {
		goto I
	}
	T = 0 - b
	ac = base.B2i32(1073741824 < uint64(b))
	if ac == 0 {
		goto J
	}
	K = ac
	u = J
	q = T
	goto t
I:
	x = 578
	U = b
	V = h
	y = I + 8
	goto z
J:
	ad = 1
	e = base.I32_wrap_i64(T)<<(uint(ad)%32) | ad
	o = J
	r = b
	s = T
	goto a
u:
	ae = 0
	aZ = m.G1
	if aZ == 2 {
		goto K
	}
	i = q
	af = ae
	aw = 0
L:
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	ag = ae
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	v = af
	f = aw
P:
	be = m.G1
	ai = 0
	if base.B2i32(be == ai)|base.B2i32(ag == ai) != 0 {
		goto Q
	}
	d = v
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	bt = m.G1
	if bt == ao {
		z = K
		A = u
		D = b
		B = j
		E = q
		C = ao
		goto b
	}
	P = O
	goto v
K:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(a3)))
	cj = *(*int64)(unsafe.Add(a, uint32(L)))
	ck = *(*int64)(unsafe.Add(a, uint32(L)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	i = cj
	af = a4
	aw = ck
	goto L
T:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(N))) = i
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(N)+12)) = f
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 20
	O = 0
	goto d
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ag = bb
	goto N
O:
	if !(uint64(i+1073741824) <= 2147483647) {
		ax = i >> 63
		bd = *(*int32)(unsafe.Add(a, _consts[31]))
		v = bd
		f = ax ^ i - ax
		goto P
	}
	ah = 1
	O = base.I32_wrap_i64(i)<<(uint(ah)%32) | ah
	goto d
Q:
	aj = 1
	m.StepsLeft = c - 1
	bf = Fn4097(m, v, 2, aj)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == aj {
		goto T
	}
	d = bf
	goto R
S:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak&16384 != 0 {
		goto U
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = f
	if 4294967296 <= uint64(f) {
		goto V
	}
	an = base.B2i32(base.I32_wrap_i64(f) != 0)
W:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = an
X:
	if i < 0 {
		goto Y
	}
Z:
	O = d
	goto d
U:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto aa
	}
	al = 0
ab:
	if 4294967296 <= uint64(f) {
		goto ac
	}
	am = al
ad:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak&-16744449 | am
	goto X
aa:
	al = 32768
	goto ab
ac:
	am = 65536
	goto ad
V:
	an = 2
	goto W
Y:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bj & -8193
	goto Z
x:
	aq = ap
	ar = w
	goto y
A:
	m.StepsLeft = c - 1
	bz = Fn4123(m, y, j, 4, 0, x)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		z = y
		A = x
		D = U
		B = j
		E = V
		C = 2
		goto b
	}
	as = bz
	goto B
C:
	Q = j
	goto D
E:
	if Q != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto F
G:
	bE = m.G1
	if bE == 2 {
		goto ae
	}
	R = e
af:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ag
	}
	at = 0
ah:
	if base.B2i32(bL == 0)|base.B2i32(at == 0) != 0 {
		goto ai
	}
aj:
	bU = m.G1
	if bU == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		z = e
		A = o
		D = r
		B = Q
		E = s
		C = 3
		goto b
	}
	goto c
ae:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	R = bK
	goto af
ak:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + au
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = R
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + au
	goto e
ag:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	at = bS
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn8231(m, R)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ak
	}
	goto aj
H:
	m.StepsLeft = c
	return e
}
func Fn6912(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, p, h int32
	var C, aa, ab, D, E, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, ac int32
	var ad, a9, e, q, ba, ae, bb, af, bc, bd, O, be, c, bf, F, bg int32
	var G, bh, ag, H, bi, P, j, ah, ai, aj, ak, Q, al, am, an, R int32
	var ao, ap, bj, r, aq, ar, as, at, au, bk, av, bl, aw, k, s, I int32
	var l, n, o, bm, J, bn, bo, ax, bp, ay, bq, br, bs, az, K, aA int32
	var bt, t, bu, bv, bw, S, bx, by, bz, L, bA, bB, bC, bD, aB, T int32
	var aC, aD, aE, aF, bE, aG, bF, bG, bH, bI, bJ, U, bK, bL, bM, aH int32
	var N, aI, bN, bO, bP, bQ, bR, bS, bT, V, bU, bV, W, u, X, bW int32
	var aJ, bX, bY, aK, bZ, b0, Y, b1, aL, b2, b3, aM, aN, b4, b5, b6 int32
	var b7, b8, b9, Z, ca, cb, cc, cd, ce, v, w, x, y, z, A, B int32
	var cf, cg, ch, ci, cj, ck, f, cl, cm, cn int32
	_ = bB
	g = 0
	aO = m.G1
	if aO == 2 {
		goto e
	}
	p = l0
	h = l1
	C = g
	aa = g
	ab = g
	D = g
	E = g
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	i = g
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	e = aa
	q = ab
j:
	ba = m.G1
	if q != 0 {
		goto k
	}
	ae = 1
l:
	if ae != 0 {
		goto m
	}
	aB = p
	T = h
	aC = C
	aD = q
	aE = D
	aF = E
n:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto o
	}
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	m.StepsLeft = b
	return
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aT
	h = aZ
	C = aU
	aa = aV
	ab = aW
	D = aX
	E = aY
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = B
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 28
	m.StepsLeft = b
	return
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto h
i:
	a8 = m.G0
	ac = 16
	ad = a8 - ac
	m.G0 = ad
	a9 = *(*int32)(unsafe.Add(a, uint32(h+ac)))
	e = ad
	q = base.B2i32(base.B2i32(a9&-2 == 19357168) == 0)
	goto j
k:
	ae = ba
	goto l
m:
	bb = m.G1
	af = 0
	if base.B2i32(bb == af)|base.B2i32(i == af) != 0 {
		goto r
	}
	O = h
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	k = p
	s = O
	I = C
	l = q
	n = D
	o = E
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	J = I
w:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
	ay = s
y:
	bq = m.G1
	if bq == 0 {
		goto z
	}
	az = ay
A:
	K = az
	aA = J
B:
	bt = m.G1
	if bt != 0 {
		goto C
	}
	t = e + 8
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	S = K
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	L = k
H:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
J:
	bD = m.G1
	if bD == 0 {
		goto K
	}
	aB = L
	T = S
	aC = t
	aD = l
	aE = n
	aF = o
	goto n
r:
	m.StepsLeft = b - 1
	bc = Fn4488(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		v = p
		w = h
		x = C
		y = q
		z = D
		A = E
		B = 0
		goto a
	}
	O = bc
	goto s
t:
	c = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if c&3 == 0 {
		j = c
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bf == 0 {
		goto L
	}
	F = c + 1
	if F&3 == 0 {
		j = F
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if bg == 0 {
		r = F
		goto c
	}
	G = c + 2
	if G&3 == 0 {
		j = G
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bh == 0 {
		r = G
		goto c
	}
	ag = 3
	H = c + ag
	if H&ag == 0 {
		j = H
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bi == 0 {
		r = H
		goto c
	}
	P = c + 4
	if P&3 != 0 {
		r = P
		goto c
	}
	j = P
b:
	ah = j - 5
	ai = j - 4
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 4
	ak = ah + aj
	Q = ai + aj
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	am = -2139062144
	if (16843008-al|al)&am == am {
		ah = ak
		ai = Q
		goto M
	}
	an = ak
	R = Q
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 1
	ap = an + ao
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj != 0 {
		an = ap
		R = R + ao
		goto N
	}
	r = ap
c:
	aq = r - c
O:
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ar
	as = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
	at = 12
	au = p + at
	bk = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(av+at)))
	aw = bl & 3
	k = au
	s = av
	I = aw
	l = c
	n = base.B2i32(aw == as)
	o = ar
	goto u
L:
	aq = 0
	goto O
v:
	if n != 0 {
		K = s
		aA = I
		goto B
	}
	J = 4 - I
	goto w
x:
	m.StepsLeft = b - 1
	bo = Fn9433(m, s, 19361303, J)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bp = m.G1
	if bp == ax {
		v = k
		w = s
		x = J
		y = l
		z = n
		A = o
		B = ax
		goto a
	}
	ay = bo
	goto y
z:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	az = bs
	goto A
C:
	t = aA
	goto D
E:
	m.StepsLeft = b - 1
	bv = Fn9433(m, K, t, 8)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		v = k
		w = K
		x = t
		y = l
		z = n
		A = o
		B = 2
		goto a
	}
	S = bv
	goto F
G:
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	L = bz
	goto H
I:
	m.StepsLeft = b - 1
	bB = Fn9433(m, L, l, o)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		v = L
		w = S
		x = t
		y = l
		z = n
		A = o
		B = 3
		goto a
	}
	goto J
K:
	m.G0 = e + 16
	m.StepsLeft = b
	return
o:
	aG = 0
	bF = m.G1
	if bF == 2 {
		goto P
	}
	aH = e
	N = T
	aI = aG
Q:
	bN = m.G1
	if bN == 2 {
		goto R
	}
	V = aG
S:
	bU = m.G1
	if bU == 0 {
		goto T
	}
	u = aH
	X = aI
U:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(V == aJ) != 0 {
		goto V
	}
	aK = N
W:
	bZ = m.G1
	if bZ == 0 {
		goto X
	}
	Y = aK
Y:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(V == 1) != 0 {
		goto Z
	}
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
ac:
	cd = m.G1
	if cd == 1 {
		v = aB
		w = T
		x = aC
		y = aD
		z = aE
		A = aF
		B = 4
		goto a
	}
	goto p
P:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(U)))
	bL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aH = bK
	N = bM
	aI = bL
	goto Q
d:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aN
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = u
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 12
	goto ac
R:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	V = bT
	goto S
T:
	bV = m.G0
	W = bV - 272
	m.G0 = W
	u = W
	X = W + 16
	goto U
V:
	m.StepsLeft = b - 1
	bX = Fn5708(m, X, 256, N)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		aM = N
		aN = 0
		goto d
	}
	aK = bX
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = u + 16
	b0 = *(*int32)(unsafe.Add(a, _consts[65]))
	Y = b0
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4959(m, Y, 16818526, u)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b2 = m.G1
	if b2 == aL {
		aM = Y
		aN = aL
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6927(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, y, j, z, F int32
	var G, am, an, ao, ap, aq, ar, as, f, at, au, H, I, J, K, av int32
	var k, l, n, g, aw, ax, L, A, N, O, o, p, d, ay, P, Q int32
	var az, aA, b, aB, R, aC, S, q, aD, r, aE, T, aF, B, C, aG int32
	var U, aH, h, aI, aJ, aK, aL, aM, aN, aO, aP, s, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, V, aY, aZ, a0, a1, a2, a3, a4, W, a5, a6, a7 int32
	var a8, a9, X, ba, Y, Z, bb, aa, D, ab, bc, bd, E, be, bf, bg int32
	var t, u, v, w, bh, bi, bj, bk, bl, bm, i, bn, bo, bp int32
	x = 0
	ac = m.G1
	if ac == 2 {
		goto e
	}
	y = l0
	j = l1
	z = l2
	F = x
	G = x
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	f = x
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	k = y
	l = z
	n = F
	g = G
j:
	aw = m.G1
	if aw == 0 {
		goto k
	}
	o = k
	p = l
	d = n
l:
	ay = m.G1
	P = 0
	if base.B2i32(ay == P)|base.B2i32(f == P) != 0 {
		goto m
	}
	b = p
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	q = o
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	r = q
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	C = r
t:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	h = C
b:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Y = h
x:
	Z = Y
y:
	bb = m.G1
	if bb == 0 {
		goto z
	}
	aa = Z
	D = b
	ab = d
A:
	bc = m.G1
	if bc == 0 {
		goto B
	}
	E = aa
C:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	bg = m.G1
	if bg == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 20
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = ah
	j = al
	z = ai
	F = aj
	G = ak
	goto f
a:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = w
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 20
	m.StepsLeft = c
	return 0
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	f = as
	goto h
i:
	au = m.G0
	H = au - 16
	m.G0 = H
	I = 4
	J = (z-1)&-4 + I
	K = *(*int32)(unsafe.Add(a, uint32(y - -64)))
	av = *(*int32)(unsafe.Add(a, uint32(K+I)))
	k = K
	l = J
	n = base.B2i32(uint32(av) <= uint32(J))
	g = H
	goto j
k:
	if n != 0 {
		aa = k
		D = l
		ab = n
		goto A
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	L = l + ax
	A = *(*int32)(unsafe.Add(a, uint32(L)))
	N = A >> 31
	if A <= 0 {
		goto G
	}
	O = 66
H:
	o = N ^ A - N
	p = O
	d = L + 4
	goto l
G:
	O = 578
	goto H
m:
	Q = 0
	m.StepsLeft = c - 1
	az = Fn4123(m, d, o, 4, Q, p)
	a = m.M
	c = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		t = o
		u = p
		v = d
		w = Q
		goto a
	}
	b = az
	goto n
o:
	R = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if R < 0 {
		goto I
	}
	S = R
J:
	q = base.B2i32(S&64 == 0)
	goto p
I:
	if b == 0 {
		goto c
	}
	if b&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 0
c:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	S = aC
	goto J
q:
	if q != 0 {
		Z = q
		goto y
	}
	r = base.B2i32(b == 0)
	goto r
s:
	if r != 0 {
		h = r
		goto b
	}
	T = b & 3
	if T != 0 {
		h = T
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	B = aF & 8
	if B != 0 {
		h = B
		goto b
	}
	C = B
	goto t
u:
	m.StepsLeft = c - 1
	Fn10463(m, b)
	a = m.M
	c = m.StepsLeft
	U = 1
	aH = m.G1
	if aH == U {
		t = C
		u = b
		v = d
		w = U
		goto a
	}
	goto v
w:
	aJ = m.G1
	if aJ == 2 {
		goto K
	}
	s = b
L:
	aQ = m.G1
	aR = m.G1
	if aR == 2 {
		goto M
	}
	V = 0
N:
	if base.B2i32(aQ == 0)|base.B2i32(V == 0) != 0 {
		goto O
	}
P:
	aZ = m.G1
	if aZ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = m.G1
	if ba == 1 {
		t = h
		u = b
		v = d
		w = 2
		goto a
	}
	Y = X
	goto x
K:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto L
R:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + W
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + W
	X = 0
	goto d
M:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	V = aX
	goto N
O:
	m.StepsLeft = c - 1
	Fn8231(m, s)
	a = m.M
	c = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto R
	}
	goto P
Q:
	X = s
	goto d
z:
	m.G0 = g + 16
	m.StepsLeft = c
	return b
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	bd = *(*int32)(unsafe.Add(a, _consts[66]))
	E = bd
	goto C
D:
	m.StepsLeft = c - 1
	Fn4959(m, E, 16891863, g)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		t = E
		u = D
		v = ab
		w = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aK, aL, aM, aN, aO, l, aP, aQ, aR, aS, d, c, V, W, aT int32
	var aU, aV, aW, aX, aY, aZ, e, a0, a1, X, Y, Z, aa, a2, a3, ab int32
	var a4, a5, n, ac, ad, a6, a7, B, ae, af, a8, a9, ag, o, p, ba int32
	var C, f, bb, D, ah, bc, bd, E, ai, be, bf, F, aj, bg, bh, ak int32
	var q, bi, G, al, r, H, g, h, bj, am, bk, an, ao, bl, bm, bn int32
	var bo, bp, I, bq, br, bs, s, J, ap, bt, bu, bv, bw, bx, by, bz int32
	var aq, bA, bB, K, bC, ar, as, bD, bE, at, bF, bG, bH, bI, bJ, bK int32
	var bL, L, bM, bN, bO, au, bP, N, bQ, t, bR, i, bS, av, bT, bU int32
	var aw, bV, O, bW, P, bX, ax, bY, bZ, b0, b1, b2, ay, b3, b4, j int32
	var az, b5, b6, b7, b8, b9, ca, cb, aA, cc, cd, Q, ce, aB, cf, cg int32
	var aC, ch, ci, cj, ck, cl, cm, cn, aD, co, cp, cq, aE, cr, aF, k int32
	var cs, ct, aG, cu, cv, cw, cx, cy, u, cz, cA, cB, cC, R, S, v int32
	var aH, cD, cE, cF, cG, cH, cI, cJ, aI, cK, cL, T, U, cM, aJ, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, cV, w, cW, cX, cY, cZ, c0, x, y int32
	var c1, c2, c3, c4, c5, c6, z, c7, c8, c9 int32
	_ = cN
	A = 0
	aK = m.G1
	if aK == 2 {
		goto i
	}
	d = l0
	c = l1
	V = A
	W = A
j:
	aT = m.G1
	if aT == 2 {
		goto k
	}
	e = A
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	r = d
	H = c
	g = V
	h = W
n:
	bj = m.G1
	if g != 0 {
		goto o
	}
	am = 1
p:
	if am != 0 {
		goto q
	}
	t = r
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	i = t
t:
	bS = m.G1
	if i != 0 {
		goto u
	}
	av = 1
v:
	if av != 0 {
		goto w
	}
	P = i
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	aF = P
z:
	k = aF
b:
	cs = m.G1
	if cs == 0 {
		goto A
	}
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 16
	aO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	d = aP
	c = aQ
	V = aR
	W = aS
	goto j
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = y
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = h
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	m.StepsLeft = b
	return 0
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	e = aZ
	goto l
m:
	a1 = m.G0
	X = a1 - 16
	m.G0 = X
	if c == 0 {
		B = d
		goto c
	}
	if c != 1 {
		goto F
	}
	ad = d
G:
	a6 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+104)))
	B = a7
c:
	ae = 4
	af = *(*int32)(unsafe.Add(a, uint32(B+ae)))
	a8 = *(*int32)(unsafe.Add(a, uint32(af+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	ag = a9 + (l2 ^ -1)
	o = *(*int32)(unsafe.Add(a, uint32(a8+ag<<2)))
	p = 0
	ba = m.G0
	C = ba - 16
	if 174 < uint32(o) {
		goto H
	}
	f = o
I:
	if f == 0 {
		G = p
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(bb) <= uint32(f) {
		G = p
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = D
	ah = D + 20
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if bc&1 == 0 {
		goto J
	}
	E = ah
K:
	ai = int32(uint32(f) >> 9)
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if uint32(be) <= uint32(ai) {
		q = p
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = *(*int32)(unsafe.Add(a, uint32(bf+ai<<2)))
	if F == 0 {
		q = p
		goto e
	}
	aj = F + 20
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(F+16))))
	if bg&1 == 0 {
		goto L
	}
	ak = aj
M:
	q = ak + f&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	if q == 0 {
		goto N
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q+4)))
	G = bi
d:
	al = G
O:
	r = o
	H = ag
	g = al
	h = X
	goto n
F:
	Y = d
	Z = c & -2
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = 4
	a2 = *(*int32)(unsafe.Add(a, uint32(Y+aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+104)))
	ab = *(*int32)(unsafe.Add(a, uint32(a3+aa)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86))))
	if a4&32 != 0 {
		goto Q
	}
	n = 0
R:
	ac = Z - 2
	if ac != 0 {
		Y = n
		Z = ac
		goto P
	}
	if c&1 == 0 {
		B = n
		goto c
	}
	ad = n
	goto G
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+104)))
	n = a5
	goto R
H:
	f = int32(uint32(o) >> (uint(ae) % 32))
	goto I
J:
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	E = bd
	goto K
L:
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bh
	goto M
N:
	al = 0
	goto O
o:
	am = bj
	goto p
q:
	bk = m.G1
	an = 0
	if base.B2i32(bk == an)|base.B2i32(e == an) != 0 {
		goto S
	}
	N = r
T:
	bQ = m.G1
	if bQ == 0 {
		k = N
		goto b
	}
	t = N
	goto r
S:
	ao = 0
	bl = m.G1
	if bl == 2 {
		goto U
	}
	s = 16941523
	J = 1
	ap = ao
V:
	bt = m.G1
	if bt == 2 {
		goto W
	}
	aq = ao
X:
	bA = m.G1
	if bA == 0 {
		goto Y
	}
	K = ap
Z:
	bC = m.G1
	ar = 0
	if base.B2i32(bC == ar)|base.B2i32(aq == ar) != 0 {
		goto aa
	}
	at = s
ab:
	bF = m.G1
	if bF == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bP = m.G1
	if bP == 1 {
		x = r
		y = 0
		goto a
	}
	N = au
	goto T
U:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	br = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(I)+8))
	s = bq
	J = br
	ap = bs
	goto V
ad:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = as
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	au = 0
	goto f
W:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aq = bz
	goto X
Y:
	bB = *(*int32)(unsafe.Add(a, _consts[2]))
	K = bB
	goto Z
aa:
	as = 0
	m.StepsLeft = b - 1
	bD = Fn9419(m, K, s, J, as)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		goto ad
	}
	at = bD
	goto ab
ac:
	au = at
	goto f
s:
	i = base.B2i32(t&14 == 0) & base.B2i32(174 < uint32(t))
	goto t
u:
	av = bS
	goto v
w:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 1) != 0 {
		goto ae
	}
	O = i
af:
	bW = m.G1
	if bW == 0 {
		k = O
		goto b
	}
	P = O
	goto x
ae:
	m.StepsLeft = b - 1
	bU = Fn9555(m, g)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bV = m.G1
	if bV == aw {
		x = i
		y = aw
		goto a
	}
	O = bU
	goto af
y:
	ax = 0
	bY = m.G1
	if bY == 2 {
		goto ag
	}
	j = g
	az = ax
ah:
	b5 = m.G1
	if b5 == 2 {
		goto ai
	}
	aA = ax
aj:
	cc = m.G1
	if cc == 0 {
		goto ak
	}
	Q = az
al:
	ce = m.G1
	aB = 0
	if base.B2i32(ce == aB)|base.B2i32(aA == aB) != 0 {
		goto am
	}
	aC = j
an:
	ch = m.G1
	if ch == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cr = m.G1
	if cr == 1 {
		x = P
		y = 2
		goto a
	}
	aF = aE
	goto z
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	j = b3
	az = b4
	goto ah
ap:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = j
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = Q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	aE = 0
	goto g
ai:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aA = cb
	goto aj
ak:
	m.StepsLeft = b - 1
	cd = Fn7494(m, j)
	a = m.M
	b = m.StepsLeft
	Q = cd
	goto al
am:
	m.StepsLeft = b - 1
	cf = Fn9425(m, Q, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ap
	}
	aC = cf
	goto an
ao:
	aE = aC
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	goto B
C:
	aG = 0
	cu = m.G1
	if cu == 2 {
		goto aq
	}
	R = k
	S = 16905034
	v = h
	aH = aG
ar:
	cD = m.G1
	if cD == 2 {
		goto as
	}
	aI = aG
at:
	cK = m.G1
	if cK == 0 {
		goto au
	}
	U = aH
av:
	cM = m.G1
	aJ = 0
	if base.B2i32(cM == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aw
	}
ax:
	cP = m.G1
	if cP == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		x = k
		y = 3
		goto a
	}
	goto D
aq:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(u)))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	R = cz
	S = cA
	v = cB
	aH = cC
	goto ar
az:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = U
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	goto h
as:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aI = cJ
	goto at
au:
	cL = m.G0
	T = cL - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = v
	U = T
	goto av
aw:
	m.StepsLeft = b - 1
	cN = Fn9272(m, R, S, v)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto az
	}
	goto ax
ay:
	m.G0 = U + 16
	goto h
E:
	m.G0 = h + 16
	m.StepsLeft = b
	return k
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bt, bu, bv, bw, bx, H, by, bz, bA, bB, c, aM, ab, j, bC int32
	var bD, bE, bF, bG, bH, bI, h, bJ, I, bK, d, bL, aN, aO, bM, ac int32
	var f, bN, aP, aQ, bO, ad, ae, i, aR, aS, af, ag, ah, ai, s, t int32
	var u, bP, aT, bQ, bR, J, bS, aj, bT, bU, bV, bW, bX, ak, bY, bZ int32
	var b0, g, aU, al, b1, b2, b3, b4, b5, b6, b7, v, b8, b9, K, ca int32
	var aV, cb, cc, e, cd, aW, ce, cf, aX, w, cg, ch, aY, ci, cj, L int32
	var ck, cl, cm, cn, co, cp, cq, cr, N, O, P, Q, cs, ct, cu, cv int32
	var cw, cx, am, cy, cz, cA, aZ, a0, cB, an, cC, R, ao, ap, aq, cD int32
	var cE, cF, cG, cH, cI, ar, cJ, cK, cL, S, as, at, cM, cN, cO, cP int32
	var cQ, cR, cS, au, cT, a1, cU, cV, av, cW, a2, cX, cY, a3, a4, cZ int32
	var c0, c1, c2, c3, c4, aw, c5, c6, c7, c8, c9, x, y, k, z, da int32
	var a5, db, dc, dd, de, df, ax, dg, dh, di, A, ay, a6, dj, dk, dl int32
	var dm, dn, do, dp, az, dq, dr, T, a7, ds, a8, a9, dt, du, dv, dw int32
	var aA, dx, ba, dy, dz, bb, bc, dA, dB, dC, dD, dE, dF, aB, dG, dH int32
	var dI, dJ, dK, B, C, D, l, dL, bd, dM, dN, dO, dP, dQ, aC, dR int32
	var dS, dT, E, aD, be, dU, dV, dW, dX, dY, dZ, d0, aE, d1, d2, U int32
	var bf, d3, bg, bh, d4, d5, d6, d7, aF, d8, bi, d9, ea, bj, bk, eb int32
	var ec, ed, ee, ef, eg, aG, eh, ei, ej, ek, el, V, F, W, X, em int32
	var bl, en, eo, ep, eq, er, aH, es, et, eu, G, aI, bm, ev, ew, ex int32
	var ey, ez, eA, eB, aJ, eC, eD, Y, bn, eE, bo, bp, eF, eG, eH, eI int32
	var aK, eJ, bq, eK, eL, br, bs, eM, eN, eO, eP, eQ, eR, aL, eS, eT int32
	var eU, eV, eW, n, o, p, q, r, eX, eY, eZ, e0, e1, e2, Z, e3 int32
	var e4, e5 int32
	_ = cp
	aa = 0
	bt = m.G1
	if bt == 2 {
		goto n
	}
	c = l0
	aM = l2
	ab = aa
	j = aa
o:
	bC = m.G1
	if bC == 2 {
		goto p
	}
	h = aa
q:
	bJ = m.G1
	if bJ != 0 {
		goto r
	}
	I = base.B2i32(uint32(c-4) <= 4294967292)
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	ai = c
	s = I
	t = ab
	u = j
u:
	bP = m.G1
	aT = 0
	if base.B2i32(bP == aT)|base.B2i32(h == aT) != 0 {
		goto v
	}
	J = ai
w:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
	an = J
y:
	cC = m.G1
	if cC == 0 {
		goto z
	}
	R = an
	ao = s
	ap = t
	aq = u
A:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	x = R
	y = ao
	k = ap
	z = aq
d:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
F:
	dK = m.G1
	if dK == 0 {
		goto G
	}
	B = x
	C = y
	D = k
	l = z
e:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	el = m.G1
	if el == 0 {
		goto J
	}
	V = B
	F = C
	W = D
	X = l
f:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 5) != 0 {
		goto K
	}
L:
	eW = m.G1
	if eW == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(H)))
	bz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c = by
	aM = bz
	ab = bB
	j = bA
	goto o
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = r
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = n
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = p
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	m.StepsLeft = b
	return 0
p:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto q
r:
	I = aM
	goto s
t:
	if I != 0 {
		R = c
		ao = I
		ap = ab
		aq = j
		goto A
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = base.B2i32(d == 0)
	if d == 0 {
		x = c
		y = bL
		k = d
		z = j
		goto d
	}
	aN = d & 3
	if aN != 0 {
		x = c
		y = aN
		k = d
		z = j
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = base.B2i32(aO&31 != 5)
	if aO&31 != 5 {
		x = c
		y = bM
		k = d
		z = j
		goto d
	}
	ac = 2
	if uint32(c) < uint32(ac) {
		af = c
		ag = ac
		ah = ac
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	bN = base.B2i32(f == 0)
	if f == 0 {
		B = c
		C = bN
		D = d
		l = f
		goto e
	}
	aP = f & 3
	if aP != 0 {
		B = c
		C = aP
		D = d
		l = f
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = base.B2i32(aQ&31 != 5)
	if aQ&31 != 5 {
		B = c
		C = bO
		D = d
		l = f
		goto e
	}
	ad = 2
	ae = base.B2i32(c == ad)
	if c == ad {
		af = ae
		ag = ad
		ah = f
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i == 0 {
		V = ae
		F = i
		W = d
		X = f
		goto f
	}
	if i&3 != 0 {
		V = ae
		F = i
		W = d
		X = f
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	aS = base.B2i32(aR&31 != 5)
	if aR&31 != 5 {
		V = aS
		F = i
		W = d
		X = f
		goto f
	}
	af = aS
	ag = i
	ah = f
h:
	ai = af
	s = ag
	t = d
	u = ah
	goto u
v:
	m.StepsLeft = b - 1
	bQ = Fn6687(m, t, u, s)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = ai
		o = s
		p = t
		q = u
		r = 0
		goto a
	}
	J = bQ
	goto w
x:
	aj = 0
	bT = m.G1
	if bT == 2 {
		goto N
	}
	g = J
	aU = aj
	al = aj
O:
	b1 = m.G1
	if b1 == 2 {
		goto P
	}
	v = aj
Q:
	b8 = m.G1
	if b8 == 0 {
		goto R
	}
	K = aU
S:
	ca = m.G1
	aV = 0
	if base.B2i32(ca == aV)|base.B2i32(v == aV) != 0 {
		goto T
	}
	e = K
U:
	cd = m.G1
	if cd == 0 {
		goto V
	}
	w = al
W:
	cg = m.G1
	if cg == 0 {
		goto X
	}
Y:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(v == 1) != 0 {
		goto Z
	}
g:
	cj = m.G1
	if cj != 0 {
		goto aa
	}
	L = base.B2i32(e == 0)
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
ad:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(v == 2) != 0 {
		goto ae
	}
b:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(v == 3) != 0 {
		goto af
	}
ag:
	cr = m.G1
	if cr == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a0 = 1
	cB = m.G1
	if cB == a0 {
		n = J
		o = s
		p = t
		q = u
		r = a0
		goto a
	}
	an = aZ
	goto y
N:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(ak)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = bY
	aU = b0
	al = bZ
	goto O
c:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = P
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 12
	aZ = 0
	goto i
P:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	v = b7
	goto Q
R:
	b9 = *(*int32)(unsafe.Add(a, _consts[67]))
	K = b9
	goto S
T:
	m.StepsLeft = b - 1
	cb = Fn5532(m, K, 4, 19367060)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		N = g
		O = K
		P = al
		Q = 0
		goto c
	}
	e = cb
	goto U
V:
	aW = e + 20
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if ce&1 != 0 {
		goto ai
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cf
aj:
	*(*int32)(unsafe.Add(a, uint32(aX))) = g
	w = base.B2i32(g == 0)
	goto W
ai:
	aX = aW
	goto aj
X:
	if w != 0 {
		goto g
	}
	if g&3 != 0 {
		goto g
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5526(m, e, g)
	a = m.M
	b = m.StepsLeft
	aY = 1
	ci = m.G1
	if ci == aY {
		N = g
		O = e
		P = w
		Q = aY
		goto c
	}
	goto g
aa:
	L = g
	goto ab
ac:
	if L != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cl&8 != 0 {
		goto b
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn10463(m, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		N = L
		O = e
		P = w
		Q = 2
		goto c
	}
	goto b
af:
	m.StepsLeft = b - 1
	cp = Fn8232(m, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		N = L
		O = e
		P = w
		Q = 3
		goto c
	}
	goto ag
ah:
	aZ = e
	goto i
z:
	m.StepsLeft = b
	return an
B:
	cE = m.G1
	if cE == 2 {
		goto ak
	}
	S = R
	as = 1
	at = 3
al:
	cM = m.G1
	if cM == 2 {
		goto am
	}
	au = 0
an:
	cT = m.G1
	a1 = 0
	if base.B2i32(cT == a1)|base.B2i32(au == a1) != 0 {
		goto ao
	}
	av = S
ap:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(au == 1) != 0 {
		goto aq
	}
ar:
	cY = m.G1
	if cY == 0 {
		goto as
	}
at:
	c8 = m.G1
	if c8 == 1 {
		n = R
		o = ao
		p = ap
		q = aq
		r = 2
		goto a
	}
	goto C
ak:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	S = cJ
	as = cK
	at = cL
	goto al
j:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a4
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 12
	goto at
am:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	au = cS
	goto an
ao:
	m.StepsLeft = b - 1
	cU = Fn10703(m, S, as, at)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		a3 = S
		a4 = 0
		goto j
	}
	av = cU
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5130(m, av)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cX = m.G1
	if cX == a2 {
		a3 = av
		a4 = a2
		goto j
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	a5 = 0
	db = m.G1
	if db == 2 {
		goto au
	}
	A = k
	ay = 5
	a6 = a5
av:
	dj = m.G1
	if dj == 2 {
		goto aw
	}
	az = a5
ax:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto ay
	}
	T = base.B2i32(A != 10)
az:
	if T != 0 {
		goto aA
	}
	a7 = 1
aB:
	if a7 != 0 {
		goto aC
	}
aD:
	dv = m.G1
	if dv == 0 {
		goto aE
	}
	aA = T
aF:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(az == 1) != 0 {
		goto aG
	}
aH:
	dz = m.G1
	if dz == 0 {
		goto aI
	}
aJ:
	dJ = m.G1
	if dJ == 1 {
		n = x
		o = y
		p = k
		q = z
		r = 3
		goto a
	}
	goto F
au:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	dh = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	A = dg
	ay = dh
	a6 = di
	goto av
k:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bc
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = A
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bb
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	goto aJ
aw:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	az = dp
	goto ax
ay:
	T = a6
	goto az
aA:
	a7 = dq
	goto aB
aC:
	ds = m.G1
	a8 = 0
	if base.B2i32(ds == a8)|base.B2i32(az == a8) != 0 {
		goto aK
	}
aL:
	du = m.G1
	if du == 0 {
		goto aM
	}
	goto aD
aK:
	a9 = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, a9)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		bb = T
		bc = a9
		goto k
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	dw = Fn5003(m, A)
	a = m.M
	b = m.StepsLeft
	aA = dw
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5002(m, A, aA, ay)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dy = m.G1
	if dy == ba {
		bb = aA
		bc = ba
		goto k
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bd = 0
	dM = m.G1
	if dM == 2 {
		goto aN
	}
	E = l
	aD = 5
	be = bd
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aE = bd
aQ:
	d1 = m.G1
	d2 = m.G1
	if d2 != 0 {
		goto aR
	}
	U = base.B2i32(E != 10)
aS:
	if U != 0 {
		goto aT
	}
	bf = 1
aU:
	if bf != 0 {
		goto aV
	}
aW:
	d6 = m.G1
	if d6 == 0 {
		goto aX
	}
	aF = U
aY:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aE == 1) != 0 {
		goto aZ
	}
a0:
	ea = m.G1
	if ea == 0 {
		goto a1
	}
a2:
	ek = m.G1
	if ek == 1 {
		n = B
		o = C
		p = D
		q = l
		r = 4
		goto a
	}
	goto I
aN:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aC)))
	dS = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	E = dR
	aD = dS
	be = dT
	goto aO
l:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bk
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = E
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bj
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	goto a2
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aE = d0
	goto aQ
aR:
	U = be
	goto aS
aT:
	bf = d1
	goto aU
aV:
	d3 = m.G1
	bg = 0
	if base.B2i32(d3 == bg)|base.B2i32(aE == bg) != 0 {
		goto a3
	}
a4:
	d5 = m.G1
	if d5 == 0 {
		goto a5
	}
	goto aW
a3:
	bh = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bh)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bj = U
		bk = bh
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	d7 = Fn5003(m, E)
	a = m.M
	b = m.StepsLeft
	aF = d7
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5002(m, E, aF, aD)
	a = m.M
	b = m.StepsLeft
	bi = 1
	d9 = m.G1
	if d9 == bi {
		bj = aF
		bk = bi
		goto l
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bl = 0
	en = m.G1
	if en == 2 {
		goto a6
	}
	G = F
	aI = 5
	bm = bl
a7:
	ev = m.G1
	if ev == 2 {
		goto a8
	}
	aJ = bl
a9:
	eC = m.G1
	eD = m.G1
	if eD != 0 {
		goto ba
	}
	Y = base.B2i32(G != 10)
bb:
	if Y != 0 {
		goto bc
	}
	bn = 1
bd:
	if bn != 0 {
		goto be
	}
bf:
	eH = m.G1
	if eH == 0 {
		goto bg
	}
	aK = Y
bh:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aJ == 1) != 0 {
		goto bi
	}
bj:
	eL = m.G1
	if eL == 0 {
		goto bk
	}
bl:
	eV = m.G1
	if eV == 1 {
		n = V
		o = F
		p = W
		q = X
		r = 5
		goto a
	}
	goto L
a6:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 12
	er = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	et = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	G = es
	aI = et
	bm = eu
	goto a7
m:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bs
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = G
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = br
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 12
	goto bl
a8:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	aJ = eB
	goto a9
ba:
	Y = bm
	goto bb
bc:
	bn = eC
	goto bd
be:
	eE = m.G1
	bo = 0
	if base.B2i32(eE == bo)|base.B2i32(aJ == bo) != 0 {
		goto bm
	}
bn:
	eG = m.G1
	if eG == 0 {
		goto bo
	}
	goto bf
bm:
	bp = 0
	m.StepsLeft = b - 1
	Fn4989(m, 16891487, bp)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		br = Y
		bs = bp
		goto m
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	m.StepsLeft = b - 1
	eI = Fn5003(m, G)
	a = m.M
	b = m.StepsLeft
	aK = eI
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5002(m, G, aK, aI)
	a = m.M
	b = m.StepsLeft
	bq = 1
	eK = m.G1
	if eK == bq {
		br = aK
		bs = bq
		goto m
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, W, X, Y, Z, aa, d, ab, ac, ad, ae, af, ag, e, k, K int32
	var L, N, v, ah, ai, aj, ak, al, am, an, l, ao, ap, w, aq, x int32
	var c, ar, n, o, p, as, O, at, au, av, aw, ax, y, ay, az, aA int32
	var q, z, A, aB, aC, aD, aE, aF, aG, aH, aI, P, aJ, aK, Q, aL int32
	var aM, aN, aO, aP, aQ, aR, B, aS, aT, aU, R, aV, C, aW, f, S int32
	var j, aX, T, U, aY, g, r, s, t, aZ, a0, V, a1, D, a2, a3 int32
	var a4, E, a5, a6, a7, u, a8, F, G, H, I, J, a9, ba, bb, bc int32
	var bd, be, h, bf, bg, bh int32
	_ = a6
	i = 0
	W = m.G1
	if W == 2 {
		goto f
	}
	e = l0
	k = l1
	K = i
	L = i
	N = i
	v = i
g:
	ah = m.G1
	if ah == 2 {
		goto h
	}
	l = i
i:
	ao = m.G1
	if ao == 0 {
		goto j
	}
	x = K
	c = L
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
	n = k
	o = x
	p = N
m:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(l == O) != 0 {
		goto n
	}
	C = n
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	g = C
	r = o
	s = p
	t = v
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	D = r
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
	E = D
u:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	u = g
b:
	a8 = m.G1
	if a8 == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+16))
	af = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = ab
	k = ag
	K = ac
	L = ad
	N = ae
	v = af
	goto g
c:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = J
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 24
	m.StepsLeft = b
	return 0
h:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	l = an
	goto i
j:
	ap = m.G0
	w = ap - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(k+127))))
	x = base.B2i32(aq == 1)
	c = w
	goto k
l:
	if x != 0 {
		n = k + 100
		o = c + 8
		p = c + 12
		goto m
	}
	u = e
	goto b
n:
	at = m.G1
	if at == 2 {
		goto y
	}
	q = n
	z = o
	A = p
z:
	aB = m.G1
	aC = m.G1
	if aC == 2 {
		goto A
	}
	P = 0
B:
	if base.B2i32(aB == 0)|base.B2i32(P == 0) != 0 {
		goto C
	}
	Q = q
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = m.G1
	if aV == 1 {
		F = n
		G = o
		H = p
		I = v
		J = 0
		goto c
	}
	C = R
	goto o
y:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	q = ay
	z = az
	A = aA
	goto z
F:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 12
	R = 0
	goto d
A:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	P = aI
	goto B
C:
	m.StepsLeft = b - 1
	aJ = Fn9312(m, q, z, A)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto F
	}
	Q = aJ
	goto D
E:
	R = Q
	goto d
p:
	if C == 0 {
		goto G
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	j = f + 4
a:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	T = *(*int32)(unsafe.Add(a, uint32(aX+68)))
	if T != -1 {
		goto H
	}
	U = 0
I:
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	g = f
	r = U
	s = aY
	t = c + 12
	goto q
G:
	u = e
	goto b
e:
	switch f {
	case 0:
		j = 20116356
		goto a
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if f&1 != 0 {
		goto L
	}
	S = 20117852
M:
	j = S
	goto a
K:
	j = 20116352
	goto a
J:
	j = 20116348
	goto a
L:
	S = 20116284
	goto M
H:
	U = T
	goto I
r:
	m.StepsLeft = b - 1
	a0 = Fn9298(m, s, r, t)
	a = m.M
	b = m.StepsLeft
	V = 1
	a1 = m.G1
	if a1 == V {
		F = g
		G = r
		H = s
		I = t
		J = V
		goto c
	}
	D = a0
	goto s
t:
	if D == 0 {
		u = g
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	E = a4
	goto u
v:
	m.StepsLeft = b - 1
	a6 = m.T0[E].(func(*base.Module, int32, int32) int32)(m, g, e)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		F = g
		G = E
		H = s
		I = t
		J = 2
		goto c
	}
	goto w
x:
	m.G0 = c + 16
	m.StepsLeft = b
	return u
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, y, S int32
	var n, o, T, U, V, aQ, aR, aS, aT, aU, aV, aW, z, aX, W, X int32
	var p, A, Y, B, Z, h, q, r, j, k, C, aa, aY, aZ, a0, a1 int32
	var ab, ac, ad, l, a2, a3, a4, a5, a6, s, a7, a8, a9, ba, f, ae int32
	var af, D, bb, bc, bd, be, bf, bg, bh, t, bi, bj, ag, bk, E, d int32
	var ah, bl, ai, F, G, bm, H, bn, aj, bo, bp, u, bq, br, ak, bs int32
	var I, bt, al, am, bu, bv, bw, J, K, L, bx, by, bz, bA, bB, bC int32
	var v, bD, bE, bF, an, bG, c, bH, bI, ao, bJ, ap, aq, ar, bK, w int32
	var N, bL, bM, as, bN, O, bO, bP, at, au, av, x, P, Q, aw, R int32
	var bQ, ax, ay, az, aA, aB, bR, bS, bT, bU, bV, bW, g, bX, bY, bZ int32
	var aC, aD int64
	i = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	y = l0
	S = l1
	n = l2
	o = l3
	T = i
	U = i
	V = i
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	z = i
g:
	aX = m.G1
	if aX != 0 {
		goto h
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	p = *(*int32)(unsafe.Add(a, uint32(X)))
	A = *(*int32)(unsafe.Add(a, uint32(p+12)))
	Y = base.I32_rem_u_s(p+A+20, o)
	if Y != 0 {
		goto i
	}
	B = W
j:
	Z = *(*int32)(unsafe.Add(a, uint32(p+8)))
	h = p
	q = A
	r = B
	j = X
	k = Z
	C = W
	aa = base.B2i32(uint32(Z) < uint32(n+A+B))
k:
	aY = m.G1
	if aa|aY == 0 {
		goto l
	}
	a1 = m.G1
	ab = 0
	if base.B2i32(a1 == ab)|base.B2i32(z == ab) != 0 {
		goto m
	}
	c = h
n:
	bH = m.G1
	if bH == 0 {
		goto o
	}
	w = q
	N = r
p:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(z == 1) != 0 {
		goto q
	}
	O = k
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	au = w
	av = N
t:
	x = c
	P = au
	Q = av
	aw = O
	R = C
u:
	bQ = m.G1
	if bQ == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 28
	aI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = aJ
	S = aK
	n = aL
	o = aM
	T = aP
	U = aN
	V = aO
	goto e
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aB
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = j
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 28
	m.StepsLeft = b
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto g
h:
	h = y
	q = S
	r = o
	j = T
	k = U
	C = V
	aa = i
	goto k
i:
	B = o - Y
	goto j
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	x = h
	P = q
	Q = r
	aw = a0
	R = aZ
	goto u
m:
	ac = 2
	ad = 20
	l = 0
	a2 = m.G1
	if a2 == ac {
		goto w
	}
	f = ac
	ae = l
	af = l
	D = l
x:
	bb = m.G1
	if bb == 2 {
		goto y
	}
	t = l
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	E = ae
	d = af
	ah = l
	aD = 0
B:
	bl = m.G1
	if bl == 0 {
		goto C
	}
	H = D
D:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(t == aj) != 0 {
		goto E
	}
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	u = H
H:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(t == 1) != 0 {
		goto I
	}
	I = f
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	al = I
	am = u
L:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(t == 2) != 0 {
		goto M
	}
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		ay = h
		az = q
		aA = r
		aB = 0
		goto b
	}
	c = an
	goto n
w:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+12))
	f = a7
	ae = ba
	af = a8
	D = a9
	goto x
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = L
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	an = 0
	goto c
y:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	t = bh
	goto z
A:
	bj = m.G0
	ag = bj - 16
	m.G0 = ag
	aC = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(f)
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	E = bk
	d = ag
	ah = base.I32_wrap_i64(int64(uint64(aC) >> 32))
	aD = aC
	goto B
C:
	if ah == 0 {
		goto P
	}
	G = D
Q:
	m.StepsLeft = b - 1
	bm = Fn5505(m)
	a = m.M
	b = m.StepsLeft
	if bm != 0 {
		al = f
		am = G
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	H = G
	goto D
P:
	ai = base.I32_wrap_i64(aD)
	F = ai + ad
	if uint32(ai) <= uint32(F) {
		u = F
		goto H
	}
	G = F
	goto Q
E:
	m.StepsLeft = b - 1
	Fn5506(m, E, 16784132, d)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		J = f
		K = H
		L = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	br = Fn5695(m, u)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bs = m.G1
	if bs == ak {
		J = f
		K = u
		L = ak
		goto a
	}
	I = br
	goto J
K:
	m.G0 = d + 16
	an = I
	goto c
M:
	m.StepsLeft = b - 1
	Fn5507(m)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		J = al
		K = am
		L = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+ao)))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+4))) = ap
	aq = c + ao
	ar = bJ << 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	bK = base.I32_div_u_s(ar, int32(24))
	w = bK << 2
	N = aq
	goto p
q:
	m.StepsLeft = b - 1
	bM = Fn5695(m, w)
	a = m.M
	b = m.StepsLeft
	as = 1
	bN = m.G1
	if bN == as {
		ay = c
		az = w
		aA = N
		aB = as
		goto b
	}
	O = bM
	goto r
s:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	*(*int32)(unsafe.Add(a, uint32(c+16))) = O
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	at = 0
	au = at
	av = at
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x+4))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(x+12))) = Q + (P + n)
	ax = Q + (x + P) + 20
	*(*int32)(unsafe.Add(a, uint32(aw+R<<2))) = ax
	m.StepsLeft = b
	return ax
}
func Fn7303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, v, l, w int32
	var J, K, L, aj, ak, al, am, an, ao, ap, n, aq, ar, o, as, p int32
	var e, f, x, at, N, au, av, aw, ax, ay, q, az, aA, aB, aC, r int32
	var y, z, A, aD, aE, aF, aG, aH, aI, aJ, aK, O, P, aL, aM, Q int32
	var aN, aO, aP, aQ, aR, aS, aT, s, aU, aV, aW, R, aX, b, aY, t int32
	var aZ, g, a0, a1, S, T, a2, a3, U, V, B, u, a4, C, a5, a6 int32
	var W, X, D, a7, h, i, a8, a9, E, ba, bb, bc, F, G, H, I int32
	var bd, be, bf, bg, bh, bi, j, bj, bk, bl int32
	k = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	v = l0
	l = l1
	w = l2
	J = k
	K = k
	L = k
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	n = k
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	p = v
	e = J
	f = K
	x = L
i:
	at = m.G1
	N = 0
	if base.B2i32(at == N)|base.B2i32(n == N) != 0 {
		goto j
	}
	b = p
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	t = b - 2
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	B = b
	u = e
o:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
	W = u
q:
	X = B
	D = W
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	h = X
	i = D
a:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	E = h
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(n == 2) != 0 {
		goto v
	}
w:
	bc = m.G1
	if bc == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = ad
	l = ai
	w = ae
	J = af
	K = ag
	L = ah
	goto e
b:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = I
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = x
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 24
	m.StepsLeft = c
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	n = ap
	goto g
h:
	ar = m.G0
	o = ar - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	as = *(*int32)(unsafe.Add(a, _consts[69]))
	p = as
	e = 2
	f = o
	x = o + 12
	goto i
j:
	au = m.G1
	if au == 2 {
		goto y
	}
	r = l
	y = p
	z = 1
	A = x
z:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto A
	}
	O = 0
B:
	if base.B2i32(aD == 0)|base.B2i32(O == 0) != 0 {
		goto C
	}
	Q = r
D:
	aN = m.G1
	if aN == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aX = m.G1
	if aX == 1 {
		F = p
		G = l
		H = e
		I = 0
		goto b
	}
	b = R
	goto k
y:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = az
	y = aA
	z = aB
	A = aC
	goto z
F:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = P
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = A
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	R = 0
	goto c
A:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto B
C:
	P = 0
	m.StepsLeft = c - 1
	aL = Fn10752(m, r, y, z, A, 10, P)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto F
	}
	Q = aL
	goto D
E:
	R = Q
	goto c
l:
	t = l
	goto m
n:
	switch t {
	case 0, 8:
		X = b
		D = e
		goto r
	default:
	}
	if b == 0 {
		h = b
		i = e
		goto a
	}
	if b&3 != 0 {
		h = b
		i = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g&31 != 7 {
		h = b
		i = g
		goto a
	}
	if g&8192 == 0 {
		goto G
	}
	if g&4161536 != 65536 {
		h = b
		i = g
		goto a
	}
	S = b + 12
H:
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a2&32 != 0 {
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = a3
J:
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	B = V
	u = T
	goto o
G:
	a0 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if a0 != 2 {
		h = b
		i = g
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = a1
	goto H
I:
	U = b + 12
	goto J
p:
	C = 1
	m.StepsLeft = c - 1
	a5 = Fn10737(m, u, w, C, f)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == C {
		F = B
		G = t
		H = u
		I = C
		goto b
	}
	W = a5
	goto q
s:
	m.G0 = f + 16
	m.StepsLeft = c
	return D
t:
	a9 = *(*int32)(unsafe.Add(a, _consts[3]))
	E = a9
	goto u
v:
	m.StepsLeft = c - 1
	Fn4959(m, E, 16913695, 0)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = E
		G = t
		H = i
		I = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7402(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a7, a8, a9, ba, bb, Q, bc, bd, be, c, ar, as, bf, bg, bh int32
	var bi, bj, bk, bl, e, bm, bn, at, u, d, bo, bp, v, bq, au, av int32
	var br, bs, bt, bu, bv, R, bw, bx, by, i, S, aw, bz, bA, bB, bC int32
	var bD, bE, bF, ax, bG, j, bH, ay, az, bI, bJ, w, bK, aA, bL, bM int32
	var x, bN, bO, bP, bQ, bR, bS, T, bT, bU, bV, U, bW, y, bX, V int32
	var aB, bY, bZ, aC, aD, b0, b1, z, b2, aE, b3, b4, b5, b6, b7, W int32
	var b8, b9, ca, k, X, aF, cb, cc, cd, ce, cf, cg, ch, aG, ci, l int32
	var cj, aH, aI, ck, cl, A, cm, aJ, cn, co, B, cp, cq, cr, cs, ct int32
	var cu, Y, cv, cw, cx, Z, aK, cy, C, cz, aa, cA, f, cB, D, cC int32
	var cD, cE, cF, cG, cH, E, cI, cJ, cK, cL, F, ab, ac, ad, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, aL, aM, cU, cV, aN, cW, cX, cY, cZ, c0 int32
	var c1, c2, G, c3, c4, c5, aO, c6, g, c7, H, c8, aP, c9, da, db int32
	var dc, dd, I, de, df, dg, dh, J, ae, af, aQ, di, dj, dk, dl, dm int32
	var dn, do, aR, dp, dq, ag, dr, aS, ah, ds, dt, aT, du, dv, dw, dx int32
	var dy, dz, dA, K, dB, dC, dD, aU, dE, aV, n, L, dF, ai, aW, dG int32
	var dH, aj, dI, ak, dJ, dK, dL, dM, dN, o, dO, dP, dQ, dR, dS, N int32
	var O, al, aX, am, dT, dU, dV, dW, dX, dY, dZ, an, d0, d1, aY, h int32
	var d2, aZ, d3, d4, ao, d5, d6, a0, a1, ap, d7, a2, d8, d9, a3, a4 int32
	var a5, a6, ea, eb, ec, ed, ee, ef, p, eg, eh, ei, ej, ek, q, r int32
	var s, t, el, em, en, eo, ep, eq, aq, er, es, et int32
	P = 0
	a7 = m.G1
	if a7 == 2 {
		goto l
	}
	c = l0
	ar = P
	as = P
m:
	bf = m.G1
	if bf == 2 {
		goto n
	}
	e = P
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	u = ar
	d = as
q:
	bo = m.G1
	if bo == 0 {
		goto r
	}
	v = u
s:
	bq = m.G1
	au = 0
	if base.B2i32(bq == au)|base.B2i32(e == au) != 0 {
		goto t
	}
	y = v
u:
	bX = m.G1
	if bX == 0 {
		goto v
	}
	aB = y
w:
	bY = m.G1
	if bY == 0 {
		goto x
	}
	z = aB
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
	C = z
A:
	cz = m.G1
	if cz == 0 {
		goto B
	}
	f = C
a:
	cB = m.G1
	if cB == 0 {
		goto C
	}
	D = f
D:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	g = D
F:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
H:
	H = g
h:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aV = c
J:
	n = aV
	L = H
c:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	ai = n
	aW = L
L:
	dG = m.G1
	if dG == 0 {
		goto M
	}
	aj = d
N:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	ek = m.G1
	if ek == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	bd = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	be = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	c = bc
	ar = be
	as = bd
	goto m
b:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = t
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = q
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = s
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 12
	m.StepsLeft = b
	return 0
n:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	e = bl
	goto o
p:
	bn = m.G0
	at = bn - 16
	m.G0 = at
	u = base.B2i32(c&1 == 0)
	d = at
	goto q
r:
	if u != 0 {
		aB = u
		goto w
	}
	bp = *(*int32)(unsafe.Add(a, _consts[31]))
	v = bp
	goto s
t:
	av = 0
	br = m.G1
	if br == 2 {
		goto R
	}
	i = v
	S = 60
	aw = av
S:
	bz = m.G1
	if bz == 2 {
		goto T
	}
	ax = av
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	j = aw
W:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(ax == ay) != 0 {
		goto X
	}
	w = i
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bW = m.G1
	if bW == 1 {
		q = c
		r = v
		s = d
		t = 0
		goto b
	}
	y = U
	goto u
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	by = *(*int32)(unsafe.Add(a, uint32(R)+8))
	i = bw
	S = bx
	aw = by
	goto S
aa:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = az
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(T))) = i
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 12
	U = 0
	goto d
T:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ax = bF
	goto U
V:
	if i != 0 {
		j = 0
		goto W
	}
	U = 1
	goto d
X:
	az = 0
	m.StepsLeft = b - 1
	bI = Fn10728(m, i, S, az)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto aa
	}
	w = bI
	goto Y
Z:
	if w == 0 {
		x = j
		goto e
	}
	aA = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if aA == 0 {
		x = j
		goto e
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bL&15 == 7 {
		x = j
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	x = int32(uint32(bM)>>20) & 1
e:
	U = x
	goto d
v:
	V = base.B2i32(y == 0)
	if y == 0 {
		f = V
		goto a
	}
	if c < 0 {
		H = V
		goto h
	}
	n = c
	L = V
	goto c
x:
	bZ = base.B2i32(c == 0)
	if c == 0 {
		f = bZ
		goto a
	}
	aC = c & 2
	if aC != 0 {
		f = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = base.B2i32(aD&31 != 10)
	if aD&31 != 10 {
		f = b0
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, _consts[31]))
	z = b1
	goto y
z:
	aE = 0
	b3 = m.G1
	if b3 == 2 {
		goto ab
	}
	k = z
	X = 60
	aF = aE
ac:
	cb = m.G1
	if cb == 2 {
		goto ad
	}
	aG = aE
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
	l = aF
ag:
	cj = m.G1
	aH = 0
	if base.B2i32(cj == aH)|base.B2i32(aG == aH) != 0 {
		goto ah
	}
	A = k
ai:
	cm = m.G1
	if cm == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = 1
	cy = m.G1
	if cy == aK {
		q = c
		r = z
		s = d
		t = aK
		goto b
	}
	C = Z
	goto A
ab:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	b9 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(W)+8))
	k = b8
	X = b9
	aF = ca
	goto ac
ak:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aI
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = k
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = l
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	Z = 0
	goto f
ad:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aG = ch
	goto ae
af:
	if k != 0 {
		l = 0
		goto ag
	}
	Z = 1
	goto f
ah:
	aI = 0
	m.StepsLeft = b - 1
	ck = Fn10728(m, k, X, aI)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ak
	}
	A = ck
	goto ai
aj:
	if A == 0 {
		B = l
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if aJ == 0 {
		B = l
		goto g
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if cn&15 == 7 {
		B = l
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(A)))
	B = int32(uint32(co)>>20) & 1
g:
	Z = B
	goto f
B:
	aa = base.B2i32(C == 0)
	if C == 0 {
		f = aa
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cA&32 == 0 {
		H = aa
		goto h
	}
	n = c
	L = aa
	goto c
C:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 1
	D = d + 12
	goto D
E:
	cD = m.G1
	if cD == 2 {
		goto al
	}
	F = c
	ab = 60
	ac = 1
	ad = D
am:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto an
	}
	aL = 0
ao:
	if base.B2i32(cM == 0)|base.B2i32(aL == 0) != 0 {
		goto ap
	}
	aN = F
aq:
	cW = m.G1
	if cW == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c6 = m.G1
	if c6 == 1 {
		q = c
		r = D
		s = d
		t = 2
		goto b
	}
	g = aO
	goto F
al:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(E)))
	cJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = cI
	ab = cJ
	ac = cK
	ad = cL
	goto am
as:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aM
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ad
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aO = 0
	goto i
an:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aL = cT
	goto ao
ap:
	aM = 0
	m.StepsLeft = b - 1
	cU = Fn10752(m, F, ab, ac, ad, 10, aM)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto as
	}
	aN = cU
	goto aq
ar:
	aO = aN
	goto i
G:
	if g == 10 {
		ai = c
		aW = g
		goto L
	}
	if g&-3 == 0 {
		n = c
		L = g
		goto c
	}
	goto H
I:
	aP = 0
	c9 = m.G1
	if c9 == 2 {
		goto at
	}
	J = 3583
	ae = c
	af = 133
	aQ = aP
au:
	di = m.G1
	if di == 2 {
		goto av
	}
	aR = aP
aw:
	dp = m.G1
	if dp == 0 {
		goto ax
	}
	ag = aQ
ay:
	dr = m.G1
	aS = 0
	if base.B2i32(dr == aS)|base.B2i32(aR == aS) != 0 {
		goto az
	}
	aT = J
aA:
	du = m.G1
	if du == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dE = m.G1
	if dE == 1 {
		q = c
		r = H
		s = d
		t = 3
		goto b
	}
	aV = aU
	goto J
at:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(I)))
	df = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = de
	ae = df
	af = dg
	aQ = dh
	goto au
aC:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ah
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ag
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	aU = 0
	goto j
av:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aR = do
	goto aw
ax:
	m.StepsLeft = b - 1
	dq = Fn5177(m)
	a = m.M
	b = m.StepsLeft
	ag = dq
	goto ay
az:
	ah = 0
	m.StepsLeft = b - 1
	ds = Fn10118(m, J, ae, ah, af, ah, ag)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aC
	}
	aT = ds
	goto aA
aB:
	aU = aT
	goto j
K:
	m.G0 = d + 16
	m.StepsLeft = b
	return n
M:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = dH
	goto N
O:
	ak = 0
	dJ = m.G1
	if dJ == 2 {
		goto aD
	}
	N = ai
	O = aj
	al = 16837092
	aX = ak
	am = ak
aE:
	dT = m.G1
	if dT == 2 {
		goto aF
	}
	an = ak
aG:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
	h = aX
aI:
	d2 = m.G1
	aZ = 0
	if base.B2i32(d2 == aZ)|base.B2i32(an == aZ) != 0 {
		goto aJ
	}
	ao = O
aK:
	d5 = m.G1
	if d5 == 0 {
		goto aL
	}
	a1 = N
	ap = am
aM:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
aO:
	d9 = m.G1
	if d9 == 0 {
		goto aP
	}
aQ:
	ej = m.G1
	if ej == 1 {
		q = ai
		r = aW
		s = aj
		t = 4
		goto b
	}
	goto P
aD:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 20
	dN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(o)))
	dP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	N = dO
	O = dS
	al = dP
	aX = dQ
	am = dR
	goto aE
k:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = a6
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = a5
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 20
	goto aQ
aF:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	an = dZ
	goto aG
aH:
	d1 = m.G0
	aY = d1 - 16
	m.G0 = aY
	h = aY
	goto aI
aJ:
	m.StepsLeft = b - 1
	d3 = Fn4378(m, O)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a3 = N
		a4 = O
		a5 = am
		a6 = 0
		goto k
	}
	ao = d3
	goto aK
aL:
	d6 = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	a0 = Fn7494(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	a1 = a0
	ap = d6
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4959(m, ap, 16818828, h)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	d8 = m.G1
	if d8 == a2 {
		a3 = a1
		a4 = ao
		a5 = ap
		a6 = a2
		goto k
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7421(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bb, bc, bd, be, bf, v, bg, bh, bi, c, ak, al, bj, bk, bl int32
	var bm, bn, bo, bp, g, bq, br, am, w, h, bs, an, bt, ao, ap, aq int32
	var T, bu, ar, bv, bw, bx, by, bz, as, bA, x, bB, bC, bD, bE, bF int32
	var bG, bH, U, bI, at, bJ, bK, bL, au, av, bM, aw, bN, bO, bP, ax int32
	var bQ, bR, bS, bT, bU, bV, ay, bW, bX, bY, bZ, az, aA, b0, aB, b1 int32
	var y, z, b2, V, b3, b4, b5, b6, b7, i, b8, b9, ca, cb, cc, cd int32
	var W, A, B, C, aC, aD, ce, cf, cg, ch, ci, cj, ck, X, cl, cm int32
	var Y, aE, cn, co, cp, D, E, Z, cq, aF, aG, cr, cs, e, ct, cu int32
	var aH, F, G, aa, cv, aI, aJ, aK, cw, aL, aM, aN, aO, cx, aP, cy int32
	var cz, aQ, aR, aS, aT, cA, cB, cC, cD, cE, cF, j, cG, cH, cI, aU int32
	var aV, cJ, d, cK, H, cL, aW, cM, ab, ac, cN, cO, I, cP, k, J int32
	var cQ, cR, K, cS, L, cT, cU, cV, cW, cX, N, cY, cZ, c0, c1, f int32
	var aX, aY, aZ, c2, c3, c4, c5, c6, c7, c8, a0, c9, da, ad, a1, o int32
	var db, dc, ae, O, af, ag, dd, a2, de, df, P, dg, a3, dh, di, ah int32
	var dj, dk, dl, dm, dn, do, Q, dp, dq, dr, a4, ds, ai, dt, du, dv int32
	var dw, p, q, r, dx, dy, dz, dA, dB, dC, R, dD, dE, dF int32
	var dG, l, dH, aj, dI, n, a5, a6, a7, a8, a9, ba, s, t, u float64
	S = 0
	bb = m.G1
	if bb == 2 {
		goto m
	}
	c = l0
	ak = S
	al = S
	l = float64(0)
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	g = S
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	w = ak
	h = al
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	T = w
t:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(g == ar) != 0 {
		goto u
	}
	ba = l
v:
	az = c
	aA = T
	s = ba
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	y = az
	z = aA
y:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	d = y
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	H = z
C:
	cL = m.G1
	if cL == 0 {
		goto D
	}
	ac = H
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	I = ac
c:
	cP = m.G1
	if cP == 0 {
		goto H
	}
	k = d
	J = I
	t = s
d:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	K = J
J:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	ai = k
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
N:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	dw = m.G1
	if dw == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	bh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dG = *(*float64)(unsafe.Add(a, uint32(v)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bg
	ak = bi
	al = bh
	l = dG
	goto n
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = r
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = p
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(R)+12)) = u
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	g = bp
	goto p
q:
	br = m.G0
	am = br - 16
	m.G0 = am
	w = base.B2i32(c&1 == 0)
	h = am
	goto r
s:
	if w == 0 {
		goto R
	}
	bt = base.B2i32(c == 0)
	if c == 0 {
		k = c
		J = bt
		t = l
		goto d
	}
	ao = c & 2
	if ao != 0 {
		k = c
		J = ao
		t = l
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 10)
	if ap&31 != 10 {
		k = c
		J = aq
		t = l
		goto d
	}
	T = aq
	goto t
R:
	an = c >> 1
	az = an
	aA = w
	s = base.F64_convert_i32_s(an)
	goto w
u:
	bv = m.G1
	if bv == 2 {
		goto S
	}
	x = c
	aj = float64(0)
T:
	bB = m.G1
	if bB == 2 {
		goto U
	}
	U = 0
V:
	bI = m.G1
	at = 0
	if base.B2i32(bI == at)|base.B2i32(U == at) != 0 {
		goto W
	}
	n = aj
X:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto Y
	}
	au = base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
Z:
	if au != 0 {
		goto aa
	}
	av = 1
ab:
	if av != 0 {
		goto ac
	}
	a7 = n
ad:
	bP = m.G1
	if bP == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bZ = m.G1
	if bZ == 1 {
		p = c
		q = T
		u = l
		r = 0
		goto a
	}
	ba = a9
	goto v
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 12
	bz = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(as)))
	dH = *(*float64)(unsafe.Add(a, uint32(as)+4))
	x = bA
	aj = dH
	goto T
g:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ax
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*float64)(unsafe.Add(a, uint32(ay)+4)) = a8
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 12
	a9 = float64(0)
	goto f
U:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	U = bH
	goto V
W:
	m.StepsLeft = b - 1
	dI = Fn4157(m, x)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		a8 = aj
		ax = 0
		goto g
	}
	n = dI
	goto X
Y:
	au = x
	goto Z
aa:
	av = bK
	goto ab
ac:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(U == 1) != 0 {
		goto af
	}
ag:
	bO = m.G1
	if bO != 0 {
		goto ah
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto ai
	}
	a5 = math.Float64frombits(uint64(0x7ff0000000000000))
aj:
	a6 = a5
ak:
	a7 = a6
	goto ad
af:
	m.StepsLeft = b - 1
	Fn4977(m, 16884249, 0)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bN = m.G1
	if bN == aw {
		a8 = n
		ax = aw
		goto g
	}
	goto ag
ah:
	a6 = n
	goto ak
ai:
	a5 = math.Float64frombits(uint64(0xfff0000000000000))
	goto aj
ae:
	a9 = a7
	goto f
x:
	aB = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aB
	b1 = *(*int32)(unsafe.Add(a, _consts[70]))
	y = aB
	z = b1
	goto y
z:
	V = 0
	b3 = m.G1
	if b3 == 2 {
		goto al
	}
	W = y
	A = z
	B = 4
	C = 20
	aC = V
	aD = V
am:
	ce = m.G1
	if ce == 2 {
		goto an
	}
	X = V
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
	D = W
	E = aC
	Z = aD
aq:
	cq = m.G1
	aF = 0
	if base.B2i32(cq == aF)|base.B2i32(X == aF) != 0 {
		goto ar
	}
	e = D
as:
	ct = m.G1
	cu = m.G1
	if cu != 0 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if e&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F&31 != 26 {
		goto e
	}
	if F&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F & -131078
	aJ = F
	aK = aH
au:
	cw = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	aL = aJ
	aM = aK
	aN = base.B2i32(cw&64 == 0)
av:
	if aN != 0 {
		goto aw
	}
	aO = 1
ax:
	if aO != 0 {
		goto ay
	}
az:
	cz = m.G1
	if cz == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = 1
	cJ = m.G1
	if cJ == aV {
		p = y
		q = z
		u = s
		r = aV
		goto a
	}
	d = aU
	goto A
al:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	W = b8
	A = cd
	B = b9
	C = ca
	aC = cb
	aD = cc
	goto am
i:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aT
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aU = 0
	goto h
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	X = ck
	goto ao
ap:
	cm = m.G0
	Y = cm - 16
	m.G0 = Y
	aE = 12
	cn = *(*int32)(unsafe.Add(a, uint32(W+28)))
	co = *(*int32)(unsafe.Add(a, uint32(cn+aE)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+328)))
	D = cp
	E = Y
	Z = Y + aE
	goto aq
ar:
	aG = 1
	m.StepsLeft = b - 1
	cr = Fn5519(m, D, A, B, aG, C, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aG {
		aQ = D
		aR = B
		aS = C
		aT = 0
		goto i
	}
	e = cr
	goto as
at:
	aL = B
	aM = C
	aN = A
	goto av
e:
	G = int32(uint32(aH-12) >> 2)
	aa = 127
	cv = base.B2i32(uint32(G) < uint32(aa))
	if uint32(G) < uint32(aa) {
		goto aB
	}
	aI = aa
aC:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aI<<19 | 1610612736
	aJ = cv
	aK = G
	goto au
aB:
	aI = G
	goto aC
aw:
	aO = ct
	goto ax
ay:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
aE:
	goto az
aD:
	m.StepsLeft = b - 1
	Fn5520(m, e)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cy = m.G1
	if cy == aP {
		aQ = e
		aR = aL
		aS = aM
		aT = aP
		goto i
	}
	goto aE
aA:
	m.G0 = E + 16
	aU = e
	goto h
B:
	*(*float64)(unsafe.Add(a, uint32(d+12))) = s
	H = base.B2i32(d == 0)
	goto C
D:
	if H != 0 {
		I = H
		goto c
	}
	aW = d & 3
	if aW != 0 {
		I = aW
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ab = cM & 8
	if ab != 0 {
		I = ab
		goto c
	}
	ac = ab
	goto E
F:
	m.StepsLeft = b - 1
	Fn10463(m, d)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = d
		q = ac
		u = s
		r = 2
		goto a
	}
	goto G
H:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
I:
	cR = *(*int32)(unsafe.Add(a, _consts[65]))
	K = cR
	goto J
K:
	L = 0
	cT = m.G1
	if cT == 2 {
		goto aF
	}
	f = k
	aX = L
	aY = L
	aZ = L
aG:
	c2 = m.G1
	if c2 == 2 {
		goto aH
	}
	a0 = L
aI:
	c9 = m.G1
	if c9 == 0 {
		goto aJ
	}
	ae = f
	O = aX
	af = aY
	ag = aZ
aK:
	dd = m.G1
	a2 = 0
	if base.B2i32(dd == a2)|base.B2i32(a0 == a2) != 0 {
		goto aL
	}
	P = O
aM:
	dg = m.G1
	if dg == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		p = k
		q = K
		u = t
		r = 3
		goto a
	}
	ai = a4
	goto L
aF:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f = cY
	aX = cZ
	aY = c1
	aZ = c0
	goto aG
aO:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a4 = 0
	goto j
aH:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a0 = c8
	goto aI
aJ:
	da = m.G0
	ad = da - 16
	m.G0 = ad
	if f == 0 {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	o = f + 4
b:
	db = *(*int32)(unsafe.Add(a, uint32(o)))
	m.StepsLeft = b - 1
	dc = Fn7493(m, db)
	a = m.M
	b = m.StepsLeft
	ae = 0
	O = dc
	af = ad + 15
	ag = ad
	goto aK
k:
	switch f {
	case 0:
		o = 20116356
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if f&1 != 0 {
		goto aR
	}
	a1 = 20117852
aS:
	o = a1
	goto b
aQ:
	o = 20116352
	goto b
aP:
	o = 20116348
	goto b
aR:
	a1 = 20116284
	goto aS
aL:
	m.StepsLeft = b - 1
	de = Fn10462(m, O, af, 4850)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aO
	}
	P = de
	goto aM
aN:
	if P == 2 {
		ah = ae
		goto l
	}
	a3 = P + 16
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	if dh&32 == 0 {
		ah = a3
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(a3)))
	ah = di
l:
	m.G0 = ag + 16
	a4 = ah
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	goto N
O:
	m.StepsLeft = b - 1
	Fn4959(m, K, 16817051, h)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		p = ai
		q = K
		u = t
		r = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aC, aD, aE, aF, aG, l, aH, aI, aJ, aK, e, J, K, ag, aL int32
	var aM, aN, aO, aP, aQ, aR, g, aS, aT, n, o, f, aU, ah, L, aV int32
	var aW, aX, aY, aZ, p, a0, a1, a2, a3, q, h, N, O, a4, a5, a6 int32
	var a7, a8, a9, ba, i, bb, ai, bc, bd, d, be, bf, P, j, bg, bh int32
	var bi, r, bj, aj, bk, bl, k, bm, bn, bo, Q, bp, ak, bq, br, bs int32
	var bt, s, t, u, v, bu, bv, bw, bx, by, bz, w, bA, bB, bC, al int32
	var bD, c, bE, bF, bG, am, bH, bI, x, bJ, an, bK, R, bL, ao, ap int32
	var bM, bN, y, bO, S, bP, bQ, z, bR, bS, T, aq, A, bT, bU, bV int32
	var bW, bX, bY, U, bZ, b0, b1, B, V, W, b2, b3, b4, b5, b6, b7 int32
	var b8, X, b9, ar, ca, cb, Y, cc, as, cd, ce, at, au, cf, cg, ch int32
	var ci, cj, ck, Z, cl, cm, cn, co, cp, av, cq, cr, aw, C, cs, ct int32
	var cu, cv, cw, cx, aa, cy, cz, cA, D, ab, ac, cB, cC, cD, cE, cF int32
	var cG, cH, ad, cI, ax, cJ, cK, ae, cL, ay, cM, cN, az, aA, cO, cP int32
	var cQ, cR, cS, cT, af, cU, cV, cW, cX, cY, aB, cZ, c0, E, F, G int32
	var c1, c2, c3, c4, c5, c6, H, c7, c8, c9 int32
	I = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	e = l0
	J = l1
	K = I
	ag = I
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	g = I
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	o = J
	f = ag
l:
	aU = m.G1
	ah = 0
	if base.B2i32(aU == ah)|base.B2i32(g == ah) != 0 {
		goto m
	}
	c = K
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	y = o
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	z = y
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	aq = z
t:
	A = aq
u:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	av = A
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	C = av
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	aB = C
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aH
	J = aK
	K = aJ
	ag = aI
	goto h
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = G
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	m.StepsLeft = b
	return 0
i:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto j
k:
	aT = m.G0
	n = aT - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	o = n + 12
	f = n
	goto l
m:
	L = 0
	aV = m.G1
	if aV == 2 {
		goto G
	}
	q = e
	h = o
	N = L
	O = L
H:
	a4 = m.G1
	if a4 == 2 {
		goto I
	}
	i = L
J:
	bb = m.G1
	ai = 0
	if base.B2i32(bb == ai)|base.B2i32(i == ai) != 0 {
		goto K
	}
	d = N
L:
	be = m.G1
	if be == 0 {
		goto M
	}
	P = h
	j = O
N:
	bg = m.G1
	if bg == 0 {
		goto O
	}
	r = P
P:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto Q
	}
R:
	bl = m.G1
	if bl == 0 {
		goto S
	}
	k = r
T:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto U
	}
	Q = j
V:
	bp = m.G1
	if Q != 0 {
		goto W
	}
	ak = 1
X:
	if ak == 0 {
		goto c
	}
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
c:
	bt = m.G1
	if bt == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		E = o
		F = K
		G = 0
		goto a
	}
	c = al
	goto n
G:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 16
	aZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = a0
	h = a3
	N = a1
	O = a2
	goto H
b:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = v
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	al = 0
	goto d
I:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	i = ba
	goto J
K:
	m.StepsLeft = b - 1
	bc = Fn9883(m, h)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		s = h
		t = N
		u = O
		v = 0
		goto b
	}
	d = bc
	goto L
M:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	P = bf
	j = base.B2i32(d == 0)
	goto N
O:
	if j != 0 {
		k = P
		goto T
	}
	m.StepsLeft = b - 1
	bh = Fn9880(m, d)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bi = Fn7989(m, d)
	a = m.M
	b = m.StepsLeft
	r = bi
	goto P
Q:
	m.StepsLeft = b - 1
	Fn8003(m, 16820114, q, r)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bk = m.G1
	if bk == aj {
		s = r
		t = d
		u = j
		v = aj
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	bn = Fn9895(m, k)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		s = k
		t = d
		u = j
		v = 2
		goto b
	}
	Q = bn
	goto V
W:
	ak = bp
	goto X
Y:
	m.StepsLeft = b - 1
	Fn8003(m, 16820114, q, k)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		s = k
		t = d
		u = Q
		v = 3
		goto b
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	al = d
	goto d
o:
	if c == 0 {
		goto ac
	}
	bG = base.B2i32(4294967152 <= uint32(c-4048))
	if 4294967152 <= uint32(c-4048) {
		av = bG
		goto y
	}
	am = e + 20
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bH&1 == 0 {
		goto ad
	}
	x = am
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bJ == 3 {
		goto af
	}
	ao = x
ag:
	ap = 8
	bM = *(*int32)(unsafe.Add(a, uint32(ao+ap)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bN
	y = f + ap
	goto p
ac:
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = bF
	goto u
ad:
	bI = *(*int32)(unsafe.Add(a, uint32(am)))
	x = bI
	goto ae
af:
	an = x
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(an+4)))
	R = *(*int32)(unsafe.Add(a, uint32(bK+20)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bL == 3 {
		an = R
		goto ah
	}
	ao = R
	goto ag
q:
	S = 1
	m.StepsLeft = b - 1
	bP = Fn8095(m, y, c, S)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == S {
		E = y
		F = c
		G = S
		goto a
	}
	z = bP
	goto r
s:
	if z != 0 {
		aB = z
		goto E
	}
	if c&1 != 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	bS = Fn9868(m, c)
	a = m.M
	b = m.StepsLeft
	T = bS
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	aq = T
	goto t
ai:
	T = c<<8 | 14
	goto aj
v:
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	B = 16820027
	V = e
	W = A
al:
	b2 = m.G1
	if b2 == 2 {
		goto am
	}
	X = 0
an:
	b9 = m.G1
	ar = 0
	if base.B2i32(b9 == ar)|base.B2i32(X == ar) != 0 {
		goto ao
	}
	Y = B
ap:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
ar:
	ce = m.G1
	if ce == 0 {
		goto as
	}
at:
	co = m.G1
	if co == 1 {
		E = A
		F = c
		G = 2
		goto a
	}
	goto w
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	B = bZ
	V = b0
	W = b1
	goto al
e:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = au
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = at
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	goto at
am:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	X = b8
	goto an
ao:
	m.StepsLeft = b - 1
	ca = Fn9404(m, B)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		at = B
		au = 0
		goto e
	}
	Y = ca
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn7994(m, Y, V, W)
	a = m.M
	b = m.StepsLeft
	as = 1
	cd = m.G1
	if cd == as {
		at = Y
		au = as
		goto e
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if c&1 != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	cr = Fn9868(m, c)
	a = m.M
	b = m.StepsLeft
	aw = cr
av:
	C = aw
	goto A
au:
	aw = c<<8 | 14
	goto av
B:
	ct = m.G1
	if ct == 2 {
		goto aw
	}
	D = 16882656
	ab = e
	ac = C
ax:
	cB = m.G1
	if cB == 2 {
		goto ay
	}
	ad = 0
az:
	cI = m.G1
	ax = 0
	if base.B2i32(cI == ax)|base.B2i32(ad == ax) != 0 {
		goto aA
	}
	ae = D
aB:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ad == 1) != 0 {
		goto aC
	}
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
aF:
	cX = m.G1
	if cX == 1 {
		E = C
		F = c
		G = 3
		goto a
	}
	goto C
aw:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aa)))
	cz = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	D = cy
	ab = cz
	ac = cA
	goto ax
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aA
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(af))) = az
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	goto aF
ay:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	ad = cH
	goto az
aA:
	m.StepsLeft = b - 1
	cJ = Fn9404(m, D)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		az = D
		aA = 0
		goto f
	}
	ae = cJ
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn7994(m, ae, ab, ac)
	a = m.M
	b = m.StepsLeft
	ay = 1
	cM = m.G1
	if cM == ay {
		az = ae
		aA = ay
		goto f
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.G0 = f + 16
	m.StepsLeft = b
	return c0
}
func Fn8089(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, e, N, aj, O, aN int32
	var aO, aP, aQ, aR, aS, aT, g, aU, aV, n, o, f, aW, ak, P, aX int32
	var aY, aZ, a0, a1, p, a2, a3, a4, a5, q, h, Q, R, a6, a7, a8 int32
	var a9, ba, bb, bc, i, bd, al, be, bf, d, bg, bh, S, j, bi, bj int32
	var bk, r, bl, am, bm, bn, k, bo, bp, bq, T, br, an, bs, bt, bu int32
	var bv, s, t, u, v, bw, bx, by, bz, bA, bB, w, bC, bD, bE, ao int32
	var bF, x, bG, U, y, c, bH, bI, ap, bJ, bK, z, bL, aq, bM, V int32
	var bN, ar, as, bO, bP, A, bQ, bR, at, bS, B, bT, C, bU, au, D int32
	var bV, bW, bX, bY, bZ, b0, W, b1, b2, b3, E, X, Y, b4, b5, b6 int32
	var b7, b8, b9, ca, Z, cb, av, cc, cd, aa, ce, aw, cf, cg, ax, ay int32
	var ch, ci, cj, ck, cl, cm, ab, cn, co, cp, cq, cr, ac, cs, ct, F int32
	var cu, cv, cw, cx, cy, cz, ad, cA, cB, cC, G, ae, af, cD, cE, cF int32
	var cG, cH, cI, cJ, ag, cK, az, cL, cM, ah, cN, aA, cO, cP, aB, aC int32
	var cQ, cR, cS, cT, cU, cV, ai, cW, cX, cY, cZ, c0, aD, c1, c2, H int32
	var I, J, c3, c4, c5, c6, c7, c8, K, c9, da, db int32
	L = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	e = l0
	N = l1
	aj = L
	O = L
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	g = L
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	o = N
	f = aj
m:
	aW = m.G1
	ak = 0
	if base.B2i32(aW == ak)|base.B2i32(g == ak) != 0 {
		goto n
	}
	x = o
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	y = x
	c = O
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	A = y
s:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	B = A
u:
	bT = m.G1
	if bT == 0 {
		goto v
	}
	D = B
w:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	ac = D
c:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	F = ac
B:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	aD = F
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aJ
	N = aM
	aj = aK
	O = aL
	goto i
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(K))) = e
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	m.StepsLeft = b
	return 0
j:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto k
l:
	aV = m.G0
	n = aV - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	o = n + 12
	f = n
	goto m
n:
	P = 0
	aX = m.G1
	if aX == 2 {
		goto H
	}
	q = e
	h = o
	Q = P
	R = P
I:
	a6 = m.G1
	if a6 == 2 {
		goto J
	}
	i = P
K:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(i == al) != 0 {
		goto L
	}
	d = Q
M:
	bg = m.G1
	if bg == 0 {
		goto N
	}
	S = h
	j = R
O:
	bi = m.G1
	if bi == 0 {
		goto P
	}
	r = S
Q:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(i == 1) != 0 {
		goto R
	}
S:
	bn = m.G1
	if bn == 0 {
		goto T
	}
	k = r
U:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(i == 2) != 0 {
		goto V
	}
	T = j
W:
	br = m.G1
	if T != 0 {
		goto X
	}
	an = 1
Y:
	if an == 0 {
		goto d
	}
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(i == 3) != 0 {
		goto Z
	}
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
d:
	bv = m.G1
	if bv == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bF = m.G1
	if bF == 1 {
		H = o
		I = O
		J = 0
		goto a
	}
	x = ao
	goto o
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = a2
	h = a5
	Q = a3
	R = a4
	goto I
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = v
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	ao = 0
	goto e
J:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	i = bc
	goto K
L:
	m.StepsLeft = b - 1
	be = Fn9883(m, h)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		s = h
		t = Q
		u = R
		v = 0
		goto b
	}
	d = be
	goto M
N:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	S = bh
	j = base.B2i32(d == 0)
	goto O
P:
	if j != 0 {
		k = S
		goto U
	}
	m.StepsLeft = b - 1
	bj = Fn9880(m, d)
	a = m.M
	b = m.StepsLeft
	if bj != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bk = Fn7989(m, d)
	a = m.M
	b = m.StepsLeft
	r = bk
	goto Q
R:
	m.StepsLeft = b - 1
	Fn8003(m, 16820114, q, r)
	a = m.M
	b = m.StepsLeft
	am = 1
	bm = m.G1
	if bm == am {
		s = r
		t = d
		u = j
		v = am
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	bp = Fn9895(m, k)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		s = k
		t = d
		u = j
		v = 2
		goto b
	}
	T = bp
	goto W
X:
	an = br
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8003(m, 16820114, q, k)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		s = k
		t = d
		u = T
		v = 3
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ao = d
	goto e
p:
	if x == 4049 {
		goto ad
	}
	U = x
ae:
	y = base.B2i32(U == 0)
	c = U
	goto q
ad:
	U = 153
	goto ae
r:
	if y != 0 {
		ac = y
		goto c
	}
	if c != 153 {
		goto af
	}
ag:
	ap = e + 20
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bJ&1 == 0 {
		goto ah
	}
	z = ap
ai:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bL == 3 {
		goto aj
	}
	ar = z
ak:
	as = 8
	bO = *(*int32)(unsafe.Add(a, uint32(ar+as)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bP
	A = f + as
	goto s
af:
	bI = base.B2i32(uint32(c-4048) <= 4294967151)
	if uint32(c-4048) <= 4294967151 {
		ac = bI
		goto c
	}
	goto ag
ah:
	bK = *(*int32)(unsafe.Add(a, uint32(ap)))
	z = bK
	goto ai
aj:
	aq = z
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aq+4)))
	V = *(*int32)(unsafe.Add(a, uint32(bM+20)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if bN == 3 {
		aq = V
		goto al
	}
	ar = V
	goto ak
t:
	m.StepsLeft = b - 1
	bR = Fn8095(m, A, c, 0)
	a = m.M
	b = m.StepsLeft
	at = 1
	bS = m.G1
	if bS == at {
		H = A
		I = c
		J = at
		goto a
	}
	B = bR
	goto u
v:
	if B != 0 {
		aD = B
		goto F
	}
	if c == 153 {
		goto am
	}
	C = c
an:
	if C&1 != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	bU = Fn9868(m, C)
	a = m.M
	b = m.StepsLeft
	au = bU
ap:
	D = au
	goto w
am:
	C = 4049
	goto an
ao:
	au = C<<8 | 14
	goto ap
x:
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	E = 16819977
	X = e
	Y = D
ar:
	b4 = m.G1
	if b4 == 2 {
		goto as
	}
	Z = 0
at:
	cb = m.G1
	av = 0
	if base.B2i32(cb == av)|base.B2i32(Z == av) != 0 {
		goto au
	}
	aa = E
av:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(Z == 1) != 0 {
		goto aw
	}
ax:
	cg = m.G1
	if cg == 0 {
		goto ay
	}
az:
	cq = m.G1
	if cq == 1 {
		H = D
		I = c
		J = 2
		goto a
	}
	goto y
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	b2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	E = b1
	X = b2
	Y = b3
	goto ar
f:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	goto az
as:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	Z = ca
	goto at
au:
	m.StepsLeft = b - 1
	cc = Fn9404(m, E)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ax = E
		ay = 0
		goto f
	}
	aa = cc
	goto av
aw:
	m.StepsLeft = b - 1
	Fn7994(m, aa, X, Y)
	a = m.M
	b = m.StepsLeft
	aw = 1
	cf = m.G1
	if cf == aw {
		ax = aa
		ay = aw
		goto f
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = ct
	goto B
C:
	cv = m.G1
	if cv == 2 {
		goto aA
	}
	G = 16827065
	ae = e
	af = F
aB:
	cD = m.G1
	if cD == 2 {
		goto aC
	}
	ag = 0
aD:
	cK = m.G1
	az = 0
	if base.B2i32(cK == az)|base.B2i32(ag == az) != 0 {
		goto aE
	}
	ah = G
aF:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(ag == 1) != 0 {
		goto aG
	}
aH:
	cP = m.G1
	if cP == 0 {
		goto aI
	}
aJ:
	cZ = m.G1
	if cZ == 1 {
		H = F
		I = c
		J = 3
		goto a
	}
	goto D
aA:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(ad)))
	cB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	G = cA
	ae = cB
	af = cC
	goto aB
g:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aC
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aB
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = af
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	goto aJ
aC:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ag = cJ
	goto aD
aE:
	m.StepsLeft = b - 1
	cL = Fn9404(m, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		aB = G
		aC = 0
		goto g
	}
	ah = cL
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn7994(m, ah, ae, af)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cO = m.G1
	if cO == aA {
		aB = ah
		aC = aA
		goto g
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	c2 = *(*int32)(unsafe.Add(a, uint32(aD)))
	m.G0 = f + 16
	m.StepsLeft = b
	return c2
}
func Fn8247(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, as, at, au, av, aw, g, ax, ay, az, aA, c, e, D, E, aB int32
	var aC, aD, aE, aF, aG, aH, n, aI, F, aJ, aK, aL, G, H, I, J int32
	var aM, K, aN, aO, aP, aQ, h, o, aR, L, p, aS, N, f, aT, aU int32
	var aV, aW, aX, i, aY, aZ, a0, a1, O, P, Q, R, a2, a3, a4, a5 int32
	var a6, a7, a8, S, a9, ba, q, T, U, V, W, X, bb, r, s, t int32
	var u, v, bc, Y, w, bd, be, bf, bg, bh, bi, bj, bk, j, bl, bm int32
	var bn, bo, bp, Z, aa, ab, ac, ad, bq, ae, af, br, bs, x, bt, bu int32
	var ag, ah, ai, y, z, A, bv, aj, bw, ak, bx, by, bz, bA, d, al int32
	var B, am, bB, bC, bD, C, an, ao, ap, aq, ar, bE, bF, bG, bH, bI int32
	var bJ, k, bK, bL, bM int32
	l = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	e = l1
	D = l
	E = l
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	n = l
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	h = D
	o = E
j:
	aR = m.G1
	if h != 0 {
		goto k
	}
	L = 1
l:
	p = 0
	aS = m.G1
	if base.B2i32(aS == p)|base.B2i32(n == p) != 0 {
		goto m
	}
	N = p
n:
	if N != 0 {
		goto o
	}
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	y = e
	z = h
	A = o
r:
	bv = m.G1
	if z != 0 {
		goto s
	}
	aj = 1
t:
	if aj != 0 {
		goto u
	}
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 16
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+4))
	az = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c = ax
	e = ay
	D = az
	E = aA
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = ar
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aq
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	m.StepsLeft = b
	return
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	n = aH
	goto h
i:
	F = *(*int32)(unsafe.Add(a, _consts[38]))
	if F != 0 {
		goto y
	}
z:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	H = 4
	I = *(*int32)(unsafe.Add(a, uint32(e+H)))
	*(*int32)(unsafe.Add(a, uint32(G+H))) = I
	*(*int32)(unsafe.Add(a, uint32(I))) = G
	J = c + 168
	aM = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aM - 1
	K = *(*int32)(unsafe.Add(a, _consts[38]))
	if K != 0 {
		goto A
	}
B:
	aQ = *(*int32)(unsafe.Add(a, _consts[39]))
	h = aQ
	o = c - -64
	goto j
y:
	aJ = *(*int32)(unsafe.Add(a, uint32(F+28)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK+320))) = uint8(aL)
	goto z
A:
	aN = *(*int32)(unsafe.Add(a, uint32(K+28)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(aO+320))) = uint8(aP)
	goto B
k:
	L = aR
	goto l
m:
	N = L
	goto n
o:
	f = 0
	aT = m.G1
	if aT == 2 {
		goto C
	}
	O = f
	P = f
	Q = f
	R = f
D:
	a2 = m.G1
	if a2 == 2 {
		goto E
	}
	S = f
F:
	a9 = m.G1
	if a9 == 0 {
		goto G
	}
	s = O
	t = P
	u = Q
	v = R
H:
	bc = m.G1
	Y = 0
	if base.B2i32(bc == Y)|base.B2i32(S == Y) != 0 {
		goto I
	}
J:
	be = m.G1
	if be == 0 {
		goto K
	}
b:
	bo = m.G1
	if bo == 1 {
		ao = e
		ap = h
		aq = o
		ar = 0
		goto a
	}
	goto p
C:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = a1
	P = aY
	Q = aZ
	R = a0
	goto D
L:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = w
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	goto b
E:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	S = a8
	goto F
G:
	ba = m.G0
	q = ba - 16
	m.G0 = q
	T = *(*int32)(unsafe.Add(a, _consts[50]))
	U = *(*int32)(unsafe.Add(a, _consts[39]))
	if U != 0 {
		r = U
		goto c
	}
	m.StepsLeft = b - 1
	V = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, uint32(V+28)))
	if X == W {
		r = W
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(X+12)))
	r = bb
c:
	s = T
	t = T + 48
	u = q
	v = r
	goto H
I:
	w = 0
	m.StepsLeft = b - 1
	Fn11339(m, v, s, w, w, t)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto L
	}
	goto J
K:
	m.G0 = u + 16
	goto b
q:
	Z = *(*int32)(unsafe.Add(a, uint32(c+272)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+268)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	*(*int32)(unsafe.Add(a, uint32(aa+4))) = Z
	ab = 16
	ac = *(*int32)(unsafe.Add(a, uint32(e+ab)))
	ad = ac + 24
	bq = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bq - ae
	af = ac + 28
	br = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = br - ae
	bs = m.G0
	x = bs - ab
	m.G0 = x
	bt = *(*int32)(unsafe.Add(a, _consts[39]))
	if bt == 0 {
		goto M
	}
N:
	m.G0 = x + 16
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(c+324))) = ag
	ah = c + 328
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = ah
	z = base.B2i32(ai == ag)
	A = ai
	goto r
M:
	m.StepsLeft = b - 1
	bu = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = bu
	goto N
s:
	aj = bv
	goto t
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(n == 1) != 0 {
		goto O
	}
P:
	by = m.G1
	if by == 0 {
		goto Q
	}
R:
	goto v
O:
	m.StepsLeft = b - 1
	Fn5651(m, A)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bx = m.G1
	if bx == ak {
		ao = y
		ap = z
		aq = A
		ar = ak
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	goto R
w:
	*(*int32)(unsafe.Add(a, uint32(c+264))) = 3
	*(*int32)(unsafe.Add(a, uint32(c+248))) = 1
	bA = *(*int32)(unsafe.Add(a, _consts[39]))
	if bA == 0 {
		goto S
	}
T:
	goto x
S:
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	al = d + 48
	B = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bB = *(*int32)(unsafe.Add(a, uint32(d+184)))
	if am != bB {
		C = B
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d+188)))
	if bC != B {
		C = B
		goto d
	}
	m.StepsLeft = b - 1
	Fn9966(m, d, am)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(d+48)))
	C = bD
d:
	an = C - 1
	*(*int32)(unsafe.Add(a, uint32(al))) = an
	if an == 0 {
		goto U
	}
V:
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto V
}
func Fn8274(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aJ, aK, aL, aM, aN, r, aO, aP, aQ, aR, e, ac, ad, ae, aS int32
	var aT, aU, aV, aW, aX, aY, f, aZ, a0, d, a1, c, s, H, a2, af int32
	var a3, a4, I, a5, J, a6, a7, h, a8, a9, i, ba, t, bb, bc, bd int32
	var be, bf, j, bg, bh, bi, bj, bk, K, u, ag, L, ah, bl, bm, bn int32
	var bo, bp, bq, br, N, bs, ai, O, P, Q, bt, aj, bu, bv, g, bw int32
	var ak, bx, by, al, R, bz, am, bA, bB, an, ao, ap, bC, bD, bE, bF int32
	var bG, bH, k, bI, bJ, bK, aq, ar, bL, v, bM, as, bN, bO, bP, bQ int32
	var bR, S, bS, bT, bU, T, U, at, bV, bW, bX, bY, bZ, b0, b1, V int32
	var b2, b3, l, b4, w, x, b5, au, b6, b7, av, b8, y, b9, W, ca int32
	var cb, aw, cc, ax, ay, cd, ce, cf, cg, ch, ci, X, cj, ck, cl, az int32
	var cm, Y, cn, aA, z, co, A, cp, cq, cr, B, cs, aB, ct, cu, cv int32
	var cw, cx, Z, cy, cz, cA, C, D, aC, cB, cC, cD, cE, cF, cG, cH int32
	var aa, cI, E, cJ, cK, F, cL, aD, cM, cN, aE, cO, aF, cP, cQ, aG int32
	var aH, cR, cS, cT, cU, cV, cW, ab, cX, cY, cZ, c0, c1, aI, c2, n int32
	var o, p, c3, c4, c5, c6, c7, c8, G, c9, da, db int32
	var dc, dd int64
	_ = cM
	q = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	e = l0
	ac = q
	ad = q
	ae = q
h:
	aS = m.G1
	if aS == 2 {
		goto i
	}
	f = q
j:
	aZ = m.G1
	if aZ == 0 {
		goto k
	}
	c = ac
	s = ad
	H = ae
l:
	a2 = m.G1
	af = 0
	if base.B2i32(a2 == af)|base.B2i32(f == af) != 0 {
		goto m
	}
	I = s
n:
	a5 = m.G1
	if a5 != 0 {
		goto o
	}
	J = base.B2i32(I == 0)
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	h = J
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	i = e
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	v = h
v:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Y = v
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
z:
	aA = i
	z = Y
A:
	co = m.G1
	if co != 0 {
		goto B
	}
	A = c + 24
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	B = A
E:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	c1 = m.G1
	if c1 == 0 {
		goto H
	}
	aI = B
I:
	c2 = m.G1
	if c2 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = aO
	ac = aR
	ad = aQ
	ae = aP
	goto h
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = p
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	m.StepsLeft = b
	return 0
i:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto j
k:
	a0 = m.G0
	d = a0 - 48
	m.G0 = d
	a1 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = a1
	dc = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = dc
	dd = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dd
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	c = d
	s = d + 24
	H = d + 20
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn8276(m, e, 3923, s, H)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		n = e
		o = s
		p = 0
		goto a
	}
	I = a3
	goto n
o:
	J = I
	goto p
q:
	if J != 0 {
		aI = e
		goto I
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h = a7
	goto r
s:
	if h != 0 {
		aA = e
		z = h
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	a9 = *(*int32)(unsafe.Add(a, _consts[75]))
	i = a9
	goto t
u:
	t = 0
	bb = m.G1
	if bb == 2 {
		goto K
	}
	K = 16995023
	u = c
	ag = t
	L = t
	ah = t
L:
	bl = m.G1
	if bl == 2 {
		goto M
	}
	N = t
N:
	bs = m.G1
	if bs == 0 {
		goto O
	}
	P = ag
	Q = ah
P:
	bt = m.G1
	aj = 0
	if base.B2i32(bt == aj)|base.B2i32(N == aj) != 0 {
		goto Q
	}
	g = P
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	R = L
T:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(N == 1) != 0 {
		goto U
	}
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ar = 1
	bL = m.G1
	if bL == ar {
		n = i
		o = h
		p = ar
		goto a
	}
	v = aq
	goto v
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	K = bg
	u = bk
	ag = bh
	L = bi
	ah = bj
	goto L
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = K
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	aq = 0
	goto b
M:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	N = br
	goto N
O:
	ai = m.G0
	O = ai - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = u
	P = ai
	Q = O
	goto P
Q:
	m.StepsLeft = b - 1
	bu = Fn9426(m, 120)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		an = P
		ao = L
		ap = 0
		goto c
	}
	g = bu
	goto R
S:
	ak = g + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bx&32 != 0 {
		goto X
	}
	al = ak
Y:
	R = al
	goto T
X:
	by = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = by
	goto Y
U:
	m.StepsLeft = b - 1
	Fn9277(m, g, R, K, u)
	a = m.M
	b = m.StepsLeft
	am = 1
	bA = m.G1
	if bA == am {
		an = g
		ao = R
		ap = am
		goto c
	}
	goto V
W:
	m.G0 = Q + 16
	aq = g
	goto b
w:
	as = 0
	bN = m.G1
	if bN == 2 {
		goto Z
	}
	T = i
	U = v
	at = as
aa:
	bV = m.G1
	if bV == 2 {
		goto ab
	}
	V = as
ac:
	b2 = m.G1
	if b2 == 0 {
		goto ad
	}
	w = U
	x = at
ae:
	b5 = m.G1
	au = 0
	if base.B2i32(b5 == au)|base.B2i32(V == au) != 0 {
		goto af
	}
	av = w
ag:
	b8 = m.G1
	if b8 != 0 {
		goto ah
	}
	y = x + 8
ai:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(V == 1) != 0 {
		goto aj
	}
	aw = y
ak:
	cc = m.G1
	if cc == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = m.G1
	if cm == 1 {
		n = i
		o = v
		p = 2
		goto a
	}
	Y = az
	goto x
Z:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 12
	bR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = bS
	U = bU
	at = bT
	goto aa
e:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ay
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = x
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	az = 0
	goto d
ab:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	V = b1
	goto ac
ad:
	b3 = m.G0
	l = b3 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = U
	m.StepsLeft = b - 1
	b4 = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b4
	w = l + 8
	x = l
	goto ae
af:
	m.StepsLeft = b - 1
	b6 = Fn9482(m, w)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = w
		ay = 0
		goto e
	}
	av = b6
	goto ag
ah:
	y = av
	goto ai
aj:
	W = 1
	m.StepsLeft = b - 1
	ca = Fn7528(m, W, y, T)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == W {
		ax = y
		ay = W
		goto e
	}
	aw = ca
	goto ak
al:
	m.G0 = x + 16
	az = aw
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Y
	goto z
B:
	A = aA
	goto C
D:
	m.StepsLeft = b - 1
	cq = Fn8277(m, A)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = A
		o = z
		p = 3
		goto a
	}
	B = cq
	goto E
F:
	aB = 0
	ct = m.G1
	if ct == 2 {
		goto am
	}
	C = z
	D = B
	aC = aB
an:
	cB = m.G1
	if cB == 2 {
		goto ao
	}
	aa = aB
ap:
	cI = m.G1
	if cI != 0 {
		goto aq
	}
	E = base.B2i32(D == 2)
ar:
	cJ = m.G1
	if cJ == 0 {
		goto as
	}
	F = E
at:
	cL = m.G1
	aD = 0
	if base.B2i32(cL == aD)|base.B2i32(aa == aD) != 0 {
		goto au
	}
av:
	aE = F
aw:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(aa == 1) != 0 {
		goto ax
	}
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
aA:
	c0 = m.G1
	if c0 == 1 {
		n = B
		o = z
		p = 4
		goto a
	}
	goto G
am:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 12
	cx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)))
	cz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	C = cy
	D = cz
	aC = cA
	goto an
f:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aH
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = C
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aG
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 12
	goto aA
ao:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aa = cH
	goto ap
aq:
	E = aC
	goto ar
as:
	if E != 0 {
		aE = E
		goto aw
	}
	cK = *(*int32)(unsafe.Add(a, _consts[76]))
	F = cK
	goto at
au:
	m.StepsLeft = b - 1
	cM = Fn10564(m, C, F, D)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aG = F
		aH = 0
		goto f
	}
	goto av
ax:
	m.StepsLeft = b - 1
	Fn5130(m, C)
	a = m.M
	b = m.StepsLeft
	aF = 1
	cP = m.G1
	if cP == aF {
		aG = aE
		aH = aF
		goto f
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 20
	m.G0 = c + 48
	m.StepsLeft = b
	return aI
}
func Fn8528(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aH, aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, d, c, X, Y int32
	var y, aR, aS, aT, aU, aV, aW, aX, G, aY, H, q, aZ, a0, z, a1 int32
	var g, Z, a2, f, k, h, a3, a4, aa, I, ab, a5, r, J, a6, ac int32
	var a7, a8, K, a9, ad, ba, bb, L, ae, bc, bd, N, O, P, af, be int32
	var bf, ag, Q, ah, ai, aj, R, ak, bg, bh, i, l, n, bi, A, bj int32
	var bk, bl, bm, bn, s, bo, bp, bq, br, bs, o, B, al, am, an, bt int32
	var bu, bv, bw, bx, by, bz, S, bA, bB, j, ao, t, C, D, bC, ap int32
	var bD, bE, u, bF, T, bG, U, E, bH, bI, aq, F, ar, bJ, V, bK int32
	var bL, W, bM, as, at, au, bN, av, aw, ax, bO, bP, bQ, bR, bS, bT int32
	var v, bU, bV, bW, ay, az, bX, aA, e, bY, aB, aC, bZ, aD, aE, aF int32
	var aG, b0, b1, b2, b3, b4, b5, w, b6, b7, b8 int32
	x = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	d = l0
	c = l1
	X = x
	Y = x
	y = x
h:
	aR = m.G1
	if aR == 2 {
		goto i
	}
	G = x
j:
	aY = m.G1
	if aY == 0 {
		goto k
	}
	H = X
	q = Y
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	z = H
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	f = z
	k = q
	h = y
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	r = k
	J = h
r:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(G == ac) != 0 {
		goto s
	}
	K = J
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	R = r
	ak = K
v:
	bg = m.G1
	if bg == 0 {
		goto w
	}
x:
	i = f
	l = R
	n = ak
b:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(G == 1) != 0 {
		goto y
	}
	aA = i
z:
	e = aA
a:
	bY = m.G1
	if bY != 0 {
		goto A
	}
	aB = base.B2i32(e&-3 != 0)
B:
	aC = aB
C:
	bZ = m.G1
	if bZ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = aM
	c = aQ
	X = aN
	Y = aO
	y = aP
	goto h
d:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aG
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = d
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aF
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return 0
i:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	G = aX
	goto j
k:
	H = 1
	q = base.B2i32(d == c)
	goto l
m:
	if q != 0 {
		aC = H
		goto C
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	z = a0 & 32
	goto n
o:
	if z != 0 {
		i = z
		l = q
		n = y
		goto b
	}
	g = 0
	if d == g {
		e = g
		goto a
	}
	if d&3 == 0 {
		Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
		a2 = *(*int32)(unsafe.Add(a, _consts[2]))
		f = g
		k = Z
		h = base.B2i32(Z != a2)
		goto p
	}
	if d&1 == 0 {
		e = g
		goto a
	}
	if c == 0 {
		e = g
		goto a
	}
	if c&3 == 0 {
		i = g
		l = q
		n = y
		goto b
	}
	e = g
	goto a
q:
	if h != 0 {
		R = k
		ak = h
		goto v
	}
	if c == 0 {
		i = f
		l = k
		n = h
		goto b
	}
	if c&3 != 0 {
		i = f
		l = k
		n = h
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&31 != 5 {
		i = f
		l = k
		n = h
		goto b
	}
	aa = 12
	I = *(*int32)(unsafe.Add(a, uint32(d+aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(c+aa)))
	a5 = base.B2i32(I != ab)
	if I != ab {
		e = f
		goto a
	}
	r = I
	J = a5
	goto r
s:
	m.StepsLeft = b - 1
	a7 = Fn9530(m, d, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		aD = f
		aE = r
		aF = J
		aG = 0
		goto d
	}
	K = a7
	goto t
u:
	if K == 0 {
		e = f
		goto a
	}
	ad = d + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if ba&32 != 0 {
		goto E
	}
	L = ad
F:
	ae = c + 16
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bc&32 != 0 {
		goto G
	}
	N = ae
H:
	if N == L {
		goto I
	}
	if r != 0 {
		goto J
	}
K:
	ai = 0
L:
	if ai != 0 {
		goto M
	}
	aj = 6
N:
	e = aj
	goto a
E:
	bb = *(*int32)(unsafe.Add(a, uint32(ad)))
	L = bb
	goto F
G:
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = bd
	goto H
I:
	e = 6
	goto a
J:
	O = L
	P = N
	af = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	ag = be - bf
	if ag != 0 {
		ai = ag
		goto L
	}
	Q = 1
	ah = af - Q
	if ah != 0 {
		O = O + Q
		P = P + Q
		af = ah
		goto O
	}
	goto K
M:
	aj = 0
	goto N
w:
	bh = *(*int32)(unsafe.Add(a, _consts[78]))
	if bh == R {
		e = f
		goto a
	}
	goto x
y:
	A = 0
	bj = m.G1
	if bj == 2 {
		goto P
	}
	o = d
	B = c
	al = A
	am = A
	an = A
Q:
	bt = m.G1
	if bt == 2 {
		goto R
	}
	S = A
S:
	bA = m.G1
	if bA == 0 {
		goto T
	}
	t = al
	C = am
	D = an
U:
	bC = m.G1
	ap = 0
	if base.B2i32(bC == ap)|base.B2i32(S == ap) != 0 {
		goto V
	}
	u = C
W:
	bF = m.G1
	if bF != 0 {
		goto X
	}
	T = base.B2i32(u == 0)
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
	ar = u
aa:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(S == 1) != 0 {
		goto ab
	}
	W = o
ac:
	bM = m.G1
	if bM != 0 {
		goto ad
	}
	if W&-3 != 0 {
		goto ae
	}
	as = 0
af:
	at = as
ag:
	au = at
ah:
	bN = m.G1
	if bN == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	az = 1
	bX = m.G1
	if bX == az {
		aD = i
		aE = l
		aF = n
		aG = az
		goto d
	}
	aA = ay
	goto z
P:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+12))
	br = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bo
	B = bs
	al = bp
	am = bq
	an = br
	goto Q
f:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = ax
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aw
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 20
	ay = 0
	goto e
R:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	S = bz
	goto S
T:
	bB = m.G0
	j = bB - 32
	m.G0 = j
	ao = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 156
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 303130
	t = j
	C = ao
	D = j + 8
	goto U
V:
	m.StepsLeft = b - 1
	bD = Fn10736(m, C, o, 156, D)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		av = C
		aw = D
		ax = 0
		goto f
	}
	u = bD
	goto W
X:
	T = D
	goto Y
Z:
	if T != 0 {
		F = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if U == 0 {
		F = U
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if bH&15 != 1 {
		F = E
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if bI != 3612 {
		F = E
		goto c
	}
	if o == B {
		goto aj
	}
	aq = 0
ak:
	au = aq
	goto ah
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = B
	ar = F
	goto aa
aj:
	aq = 6
	goto ak
ab:
	V = 1
	m.StepsLeft = b - 1
	bK = Fn10737(m, o, 156, V, t)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == V {
		av = ar
		aw = T
		ax = V
		goto f
	}
	W = bK
	goto ac
ad:
	at = W
	goto ag
ae:
	as = 6
	goto af
ai:
	m.G0 = t + 32
	ay = au
	goto e
A:
	aB = e
	goto B
D:
	m.StepsLeft = b
	return aC
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, N, O, P, Q, R, g, S, T, U, V, W, k, h, l, q int32
	var v, X, Y, Z, aa, ab, ac, ad, w, ae, x, c, r, af, y, ag int32
	var z, s, f, n, o, A, ah, ai, B, C, d, p, D, aj, E, t int32
	var e, ak, F, u, al, G, am, an, H, ao, ap, I, J, aq, ar, K int32
	var L, as, at, au, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	j = 0
	N = m.G1
	if N == 2 {
		goto d
	}
	k = l0
	h = l2
	l = l3
	q = l5
	v = j
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	w = j
g:
	ae = m.G1
	if ae == 0 {
		goto h
	}
	c = v
	r = j
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	f = l1
	n = h
	o = r
	A = j
k:
	ah = m.G1
	if ah == 0 {
		goto l
	}
	d = l
	p = l4
	D = o
m:
	aj = m.G1
	if aj == 0 {
		goto n
	}
	t = k
	e = n
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	u = t
q:
	al = m.G1
	G = 0
	if base.B2i32(al == G)|base.B2i32(w == G) != 0 {
		goto r
	}
	H = u
s:
	ao = m.G1
	if ao == 0 {
		goto t
	}
	I = d
u:
	J = I
v:
	aq = m.G1
	if aq == 0 {
		goto w
	}
	K = e
x:
	L = K
y:
	as = m.G1
	if as == 0 {
		goto z
	}
a:
	at = m.G1
	if at == 0 {
		goto A
	}
b:
	au = m.G1
	if au == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 20
	R = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = S
	h = T
	l = U
	q = V
	v = W
	goto e
C:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = c
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = b
	return 0
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	w = ad
	goto g
h:
	m.StepsLeft = b - 1
	x = Fn12590(m, 24)
	a = m.M
	b = m.StepsLeft
	c = x
	r = base.B2i32(x == 0)
	goto i
j:
	if r != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = h
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	y = l1 - k
	*(*int32)(unsafe.Add(a, uint32(c+4))) = y
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ag
	z = h << 2
	m.StepsLeft = b - 1
	s = Fn12590(m, z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+20))) = s
	f = y
	n = s
	o = z
	A = base.B2i32(s == 0)
	goto k
l:
	if A != 0 {
		goto a
	}
	if o != 0 {
		goto D
	}
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l4+60)))
	B = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	m.StepsLeft = b - 1
	C = Fn12590(m, B+f)
	a = m.M
	b = m.StepsLeft
	d = C
	p = B
	D = base.B2i32(C == 0)
	goto m
D:
	base.MemoryCopy(m, n, l, o)
	goto E
n:
	if D != 0 {
		L = n
		goto y
	}
	if f != 0 {
		goto F
	}
G:
	if p <= 0 {
		goto c
	}
	if p == 0 {
		goto c
	}
	base.MemoryFill(m, f+d, int32(0), p)
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	m.StepsLeft = b - 1
	E = Fn12590(m, 8)
	a = m.M
	b = m.StepsLeft
	t = base.B2i32(E == 0)
	e = E
	goto o
F:
	base.MemoryCopy(m, d, k, f)
	goto G
p:
	if t != 0 {
		J = d
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	F = e + 4
	*(*int32)(unsafe.Add(a, uint32(F))) = f + d
	u = F
	goto q
r:
	m.StepsLeft = b - 1
	am = Fn9301(m, q, e, c)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto C
	}
	H = am
	goto s
t:
	if H != 0 {
		m.StepsLeft = b - 1
		Fn12593(m, e)
		a = m.M
		b = m.StepsLeft
		ap = *(*int32)(unsafe.Add(a, uint32(c)))
		I = ap
		goto u
	}
	m.StepsLeft = b
	return 0
w:
	m.StepsLeft = b - 1
	Fn12593(m, J)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = ar
	goto x
z:
	m.StepsLeft = b - 1
	Fn12593(m, L)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	m.StepsLeft = b - 1
	Fn12593(m, c)
	a = m.M
	b = m.StepsLeft
	goto b
B:
	m.StepsLeft = b
	return -1
}
func Fn8987(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ax, ay, az, aA, aB, f, aC, aD, aE, aF, aG, aH, p, S, T int32
	var U, V, W, aI, aJ, aK, aL, aM, aN, aO, q, aP, X, Y, y, z int32
	var aQ, A, aR, Z, aS, aa, ab, ac, B, d, j, C, D, k, aT, ad int32
	var r, s, aU, ae, t, l, aV, aW, af, aX, ag, E, F, g, aY, ah int32
	var G, aZ, a0, a1, a2, a3, u, a4, a5, a6, a7, v, H, ai, aj, a8 int32
	var a9, ba, bb, bc, bd, be, ak, bf, bg, bh, I, J, bi, al, bj, bk int32
	var am, bl, bm, bn, bo, bp, bq, br, w, bs, bt, bu, an, bv, c, bw int32
	var ao, bx, by, K, n, x, bz, bA, L, bB, N, bC, bD, ap, bE, aq int32
	var h, o, bF, bG, bH, bI, ar, as, at, au, av, bJ, aw, bK, O, P int32
	var Q, R, bL, bM, bN, bO, bP, bQ, i, bR, bS, bT int32
	_ = bG
	e = 0
	ax = m.G1
	if ax == 2 {
		goto g
	}
	p = l0
	S = e
	T = e
	U = e
	V = e
	W = e
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	q = e
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	y = S
	z = U
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	aa = y
	ab = T
	ac = z
	B = W
n:
	d = p
	j = aa
	C = ab
	D = ac
	k = V
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = m.G1
	if aT == 0 {
		goto o
	}
	r = C
	s = D
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	E = j
	F = r
	g = s
r:
	aY = m.G1
	ah = 0
	if base.B2i32(aY == ah)|base.B2i32(q == ah) != 0 {
		goto s
	}
	c = F
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	n = E
	x = k
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	N = x
x:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	aq = c
z:
	h = aq
	o = N
d:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	at = h
	au = g
	av = o
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
a:
	m.StepsLeft = b
	return
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 24
	aB = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = aC
	S = aH
	T = aG
	U = aD
	V = aE
	W = aF
	goto h
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = R
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 24
	m.StepsLeft = b
	return
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	q = aO
	goto j
k:
	X = *(*int32)(unsafe.Add(a, _consts[32]))
	if X != 0 {
		goto F
	}
	Y = 20100480
G:
	y = base.B2i32(p == 0)
	z = Y
	goto l
F:
	Y = X
	goto G
m:
	if y != 0 {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aR = base.B2i32(A == 0)
	if A == 0 {
		goto a
	}
	Z = z + 12
	aS = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = A
	ab = aR
	ac = Z
	B = aS
	goto n
o:
	ad = j & 255
	r = base.B2i32(ad == 58)
	s = ad
	goto p
q:
	if r != 0 {
		at = r
		au = s
		av = k
		goto D
	}
	if s == 0 {
		goto a
	}
	ae = j
	t = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = ae & 255
	aV = base.B2i32(l == 0)
	if l == 0 {
		ag = l
		goto e
	}
	aW = base.B2i32(l == 58)
	if l == 58 {
		ag = aW
		goto e
	}
	af = 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d+t+af))))
	ae = aX
	t = t + af
	goto H
I:
	E = ag
	F = aV
	g = t
	goto r
e:
	goto I
s:
	G = 0
	aZ = m.G1
	if aZ == 2 {
		goto J
	}
	v = d
	H = g
	ai = G
	aj = G
K:
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	ak = G
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	I = ai
	J = aj
O:
	bi = m.G1
	al = 0
	if base.B2i32(bi == al)|base.B2i32(ak == al) != 0 {
		goto P
	}
	am = v
Q:
	bl = m.G1
	if bl == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G1
	if bv == 1 {
		O = E
		P = F
		Q = k
		R = 0
		goto b
	}
	c = an
	goto t
J:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	v = a4
	H = a5
	ai = a7
	aj = a6
	goto K
S:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = I
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	an = 0
	goto f
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ak = be
	goto M
N:
	bg = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	bh = Fn4502(m)
	a = m.M
	b = m.StepsLeft
	I = bg
	J = bh
	goto O
P:
	m.StepsLeft = b - 1
	bj = Fn9388(m, I, v, H, J)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto S
	}
	am = bj
	goto Q
R:
	an = am
	goto f
u:
	ao = c + 16
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bx&32 != 0 {
		goto T
	}
	K = ao
U:
	n = K
	x = base.B2i32(K == 0)
	goto v
T:
	by = *(*int32)(unsafe.Add(a, uint32(ao)))
	K = by
	goto U
w:
	if x != 0 {
		h = c
		o = x
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	L = base.B2i32(bA != 46)
	if L == 0 {
		goto V
	}
W:
	N = L
	goto x
V:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	if bB == 47 {
		h = c
		o = L
		goto d
	}
	goto W
y:
	m.StepsLeft = b - 1
	bD = Fn5341(m, c, 2)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bE = m.G1
	if bE == ap {
		O = n
		P = c
		Q = N
		R = ap
		goto b
	}
	aq = bD
	goto z
A:
	m.StepsLeft = b - 1
	bG = Fn3907(m, B, h)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		O = n
		P = h
		Q = o
		R = 2
		goto b
	}
	goto B
C:
	ar = d + g
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as != 0 {
		d = ar
		j = as
		C = h
		D = g
		k = o
		goto c
	}
	goto a
E:
	aw = d + 1
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	d = aw
	j = bK
	C = at
	D = au
	k = av
	goto c
}
func Fn9029(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, br, bs, bt, bu, bv, r, bw, bx, by, bz, d, aH, h, i, bA int32
	var bB, bC, bD, bE, bF, bG, g, bH, bI, j, bJ, aI, ah, bK, aJ, I int32
	var bL, bM, bN, bO, bP, J, bQ, bR, bS, aK, aL, aM, bT, bU, bV, bW int32
	var bX, bY, bZ, ai, b0, b1, aj, aN, b2, K, L, ak, b3, aO, b4, b5 int32
	var e, b6, al, b7, b8, b9, aP, ca, cb, aQ, aR, aS, cc, cd, ce, cf int32
	var cg, ch, N, ci, cj, ck, aT, cl, am, cm, aU, cn, co, cp, cq, O int32
	var s, t, cr, cs, aV, ct, an, cu, ao, ap, aq, cv, aW, cw, cx, cy int32
	var cz, cA, aX, cB, cC, ar, P, cD, cE, cF, cG, cH, cI, cJ, aY, cK int32
	var cL, aZ, cM, a0, cN, cO, cP, cQ, cR, cS, cT, cU, a1, cV, cW, cX int32
	var cY, cZ, a2, a3, as, c0, c1, c2, Q, R, c3, S, c4, c5, c6, c7 int32
	var c8, u, c9, da, db, dc, dd, T, U, v, a4, a5, de, df, dg, dh int32
	var di, dj, dk, at, dl, dm, au, a6, av, aw, dn, a7, a8, do, dp, w int32
	var dq, ax, dr, ds, a9, dt, du, dv, ba, bb, bc, bd, dw, dx, dy, dz int32
	var dA, dB, x, dC, dD, dE, be, dF, bf, y, V, W, dG, X, dH, dI int32
	var dJ, dK, dL, z, dM, dN, dO, dP, dQ, f, k, bg, bh, bi, dR, dS int32
	var dT, dU, dV, dW, dX, A, dY, dZ, ay, d0, bj, Y, Z, az, d1, bk int32
	var d2, d3, c, d4, B, d5, d6, bl, d7, d8, aa, d9, aA, aB, ea, eb int32
	var aC, ec, aD, ed, ee, ef, eg, eh, ab, ac, ad, ae, ei, ej, ek, el int32
	var em, en, C, eo, ep, eq, bm, er, D, es, et, eu, bn, bo, ev, ew int32
	var ex, bp, bq, ey, l, n, o, p, ez, eA, eB, eC, eD, eE, E, eF int32
	var eG, eH int32
	var eI, F, eJ, G, eK, aE, af, aF, aG, ag, q float64
	H = 0
	br = m.G1
	if br == 2 {
		goto n
	}
	d = l0
	aH = H
	h = H
	F = float64(0)
	i = H
o:
	bA = m.G1
	if bA == 2 {
		goto p
	}
	g = H
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	j = aH
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	ah = j
	G = F
u:
	bK = m.G1
	aJ = 0
	if base.B2i32(bK == aJ)|base.B2i32(g == aJ) != 0 {
		goto v
	}
	am = ah
w:
	cm = m.G1
	if cm == 0 {
		y = am
		V = h
		ag = G
		W = i
		goto f
	}
	aU = am
	af = G
x:
	cn = m.G1
	if cn == 0 {
		goto y
	}
	O = aU
	s = h
	t = i
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	an = O
B:
	cu = m.G1
	if cu == 0 {
		y = an
		V = s
		ag = af
		W = t
		goto f
	}
	ao = an
	ap = s
	aF = af
	aq = t
C:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	a2 = ao
	a3 = ap
	aG = aF
	as = aq
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	Q = a2
	R = a3
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	bf = Q
K:
	y = bf
	V = R
	ag = aG
	W = as
f:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	D = y
M:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto N
	}
	eu = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bn = base.B2i32(eu == 0)
O:
	if bn != 0 {
		goto P
	}
	bo = 1
Q:
	if bo != 0 {
		goto R
	}
	bq = D
S:
	ey = m.G1
	if ey == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	bx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eI = *(*float64)(unsafe.Add(a, uint32(r)+12))
	by = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = bw
	aH = bz
	h = bx
	F = eI
	i = by
	goto o
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = p
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = n
	*(*float64)(unsafe.Add(a, uint32(E)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = o
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 24
	m.StepsLeft = b
	return 0
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	g = bG
	goto q
r:
	bI = *(*int32)(unsafe.Add(a, uint32(d+40)))
	j = bI
	goto s
t:
	switch j {
	case 0:
		a2 = j
		a3 = h
		aG = F
		as = i
		goto G
	case 1:
	case 2:
		aU = j
		af = F
		goto x
	default:
		ao = j
		ap = h
		aF = F
		aq = i
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	eJ = Fn10440(m, aI, 0)
	a = m.M
	b = m.StepsLeft
	ah = aI
	G = eJ
	goto u
v:
	I = 0
	bL = m.G1
	if bL == 2 {
		goto U
	}
	aE = G
	aK = I
	aL = I
	aM = I
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	ai = I
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	K = aK
	L = aL
	ak = aM
Z:
	b3 = m.G1
	aO = 0
	if base.B2i32(b3 == aO)|base.B2i32(ai == aO) != 0 {
		goto aa
	}
	e = K
ab:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	al = L
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
af:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ai == 1) != 0 {
		goto ag
	}
b:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cl = m.G1
	if cl == 1 {
		l = ah
		n = h
		q = G
		o = i
		p = 0
		goto a
	}
	am = aT
	goto w
U:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bP)))
	eK = *(*float64)(unsafe.Add(a, uint32(J)))
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(J)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aE = eK
	aK = bS
	aL = bQ
	aM = bR
	goto V
h:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aS
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*float64)(unsafe.Add(a, uint32(N))) = aE
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = ak
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	aT = 0
	goto g
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ai = bZ
	goto X
Y:
	b1 = m.G0
	aj = b1 - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	aN = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aN
	b2 = *(*int32)(unsafe.Add(a, _consts[70]))
	K = aN
	L = b2
	ak = aj
	goto Z
aa:
	m.StepsLeft = b - 1
	b4 = Fn5521(m, K, L, 4, 20)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aQ = K
		aR = L
		aS = 0
		goto h
	}
	e = b4
	goto ab
ac:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = aE
	al = base.B2i32(e == 0)
	goto ad
ae:
	if al != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if b8&8 != 0 {
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn10463(m, e)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ca = m.G1
	if ca == aP {
		aQ = e
		aR = al
		aS = aP
		goto h
	}
	goto b
ah:
	m.G0 = ak + 16
	aT = e
	goto g
y:
	co = *(*int32)(unsafe.Add(a, uint32(d+32)))
	cp = *(*int32)(unsafe.Add(a, uint32(d+36)))
	cq = *(*int32)(unsafe.Add(a, uint32(d+24)))
	O = cq
	s = co
	t = cp
	goto z
A:
	m.StepsLeft = b - 1
	cs = Fn9028(m, O, s, t)
	a = m.M
	b = m.StepsLeft
	aV = 1
	ct = m.G1
	if ct == aV {
		l = O
		n = s
		q = af
		o = t
		p = aV
		goto a
	}
	an = cs
	goto B
D:
	aW = 0
	cw = m.G1
	if cw == 2 {
		goto ai
	}
	ar = 16883389
	P = aW
aj:
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	aY = aW
al:
	cK = m.G1
	if cK == 0 {
		goto am
	}
an:
	cM = m.G1
	a0 = 0
	if base.B2i32(cM == a0)|base.B2i32(aY == a0) != 0 {
		goto ao
	}
ap:
	cO = m.G1
	if cO == 0 {
		goto aq
	}
ar:
	cY = m.G1
	if cY == 1 {
		l = ao
		n = ap
		q = aF
		o = aq
		p = 2
		goto a
	}
	goto E
ai:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ar = cB
	P = cC
	goto aj
as:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ar
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = P
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	goto ar
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aY = cJ
	goto al
am:
	cL = m.G0
	aZ = cL - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = P
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4987(m, ar, P)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	c1 = *(*int32)(unsafe.Add(a, uint32(d+32)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Q = c2
	R = c1
	goto I
J:
	S = 0
	c4 = m.G1
	if c4 == 2 {
		goto at
	}
	T = Q
	U = R
	v = S
	a4 = S
	a5 = S
au:
	de = m.G1
	if de == 2 {
		goto av
	}
	at = S
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	av = a4
	aw = a5
ay:
	dn = m.G1
	a7 = 0
	if base.B2i32(dn == a7)|base.B2i32(at == a7) != 0 {
		goto az
	}
	w = U
aA:
	dq = m.G1
	if dq != 0 {
		goto aB
	}
	ax = base.B2i32(v == 0)
aC:
	dr = m.G1
	if dr == 0 {
		goto aD
	}
aE:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(at == 1) != 0 {
		goto aF
	}
aG:
	du = m.G1
	if du == 0 {
		goto aH
	}
i:
	dv = m.G1
	if dv == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dF = m.G1
	if dF == 1 {
		l = Q
		n = R
		q = aG
		o = as
		p = 3
		goto a
	}
	bf = be
	goto K
at:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	da = *(*int32)(unsafe.Add(a, uint32(u)+8))
	db = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+4))
	T = c9
	U = dd
	v = da
	a4 = db
	a5 = dc
	goto au
k:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = bd
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aw
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 20
	be = 0
	goto j
av:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	at = dk
	goto aw
ax:
	dm = m.G0
	au = dm - 16
	m.G0 = au
	if v != 0 {
		goto aJ
	}
	a6 = au + 12
aK:
	av = au
	aw = a6
	goto ay
aJ:
	a6 = 0
	goto aK
az:
	a8 = 0
	m.StepsLeft = b - 1
	do = Fn4131(m, T, -1, aw, a8, U, 7)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		bb = U
		bc = v
		bd = a8
		goto k
	}
	w = do
	goto aA
aB:
	ax = v
	goto aC
aD:
	if ax != 0 {
		goto i
	}
	if w != 2 {
		goto i
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn5026(m, T, 16975118)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dt = m.G1
	if dt == a9 {
		bb = w
		bc = ax
		bd = a9
		goto k
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.G0 = av + 16
	if w == 2 {
		goto aL
	}
	ba = w
aM:
	be = ba
	goto j
aL:
	ba = 1
	goto aM
L:
	X = 0
	dH = m.G1
	if dH == 2 {
		goto aN
	}
	f = 1
	k = y
	bg = X
	bh = X
	bi = X
aO:
	dR = m.G1
	if dR == 2 {
		goto aP
	}
	A = X
aQ:
	dY = m.G1
	if dY == 0 {
		goto aR
	}
	Y = bg
	Z = bh
	az = bi
aS:
	d1 = m.G1
	bk = 0
	if base.B2i32(d1 == bk)|base.B2i32(A == bk) != 0 {
		goto aT
	}
	c = Y
aU:
	d4 = m.G1
	if d4 == 0 {
		goto aV
	}
	B = Z
aW:
	d5 = m.G1
	if d5 == 0 {
		goto aX
	}
aY:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(A == 1) != 0 {
		goto aZ
	}
e:
	d8 = m.G1
	if d8 == 0 {
		goto a0
	}
	aa = f
a1:
	d9 = m.G1
	if d9 == 0 {
		goto a2
	}
	aB = aa
a3:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(A == 2) != 0 {
		goto a4
	}
a5:
	aC = aB
l:
	ec = m.G1
	if ec != 0 {
		goto a6
	}
	aD = base.B2i32(c == 0)
a7:
	ed = m.G1
	if ed == 0 {
		goto a8
	}
a9:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(A == 3) != 0 {
		goto ba
	}
c:
	eh = m.G1
	if eh == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	er = m.G1
	if er == 1 {
		l = y
		n = V
		q = ag
		o = W
		p = 4
		goto a
	}
	D = bm
	goto M
aN:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(z)))
	dN = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = dM
	k = dQ
	bg = dN
	bh = dO
	bi = dP
	goto aO
d:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = ae
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = az
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 20
	bm = 0
	goto m
aP:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	A = dX
	goto aQ
aR:
	dZ = m.G0
	ay = dZ - 16
	m.G0 = ay
	d0 = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	bj = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bj
	Y = d0
	Z = bj
	az = ay
	goto aS
aT:
	m.StepsLeft = b - 1
	d2 = Fn5521(m, Z, Y, 14, 20)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		ab = f
		ac = Y
		ad = Z
		ae = 0
		goto d
	}
	c = d2
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	B = base.B2i32(f == 0)
	goto aW
aX:
	if B != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5526(m, c, f)
	a = m.M
	b = m.StepsLeft
	bl = 1
	d7 = m.G1
	if d7 == bl {
		ab = f
		ac = c
		ad = B
		ae = bl
		goto d
	}
	goto e
a0:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = k
	aa = base.B2i32(k == 0)
	goto a1
a2:
	if aa != 0 {
		aC = aa
		goto l
	}
	aA = k & 3
	if aA != 0 {
		aC = aA
		goto l
	}
	aB = aA
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5526(m, c, k)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		ab = aB
		ac = c
		ad = B
		ae = 2
		goto d
	}
	goto a5
a6:
	aD = aC
	goto a7
a8:
	if aD != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ee&8 != 0 {
		goto c
	}
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn10463(m, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		ab = aD
		ac = c
		ad = B
		ae = 3
		goto d
	}
	goto c
bb:
	m.G0 = az + 16
	bm = c
	goto m
N:
	bn = d
	goto O
P:
	bo = es
	goto Q
R:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 5) != 0 {
		goto bc
	}
	bp = D
bd:
	bq = bp
	goto S
bc:
	m.StepsLeft = b - 1
	ew = Fn9025(m, D)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		l = D
		n = V
		q = ag
		o = W
		p = 5
		goto a
	}
	bp = ew
	goto bd
T:
	m.StepsLeft = b
	return bq
}
func Fn9056(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, aN, c, af, l, ag int32
	var n, aO, aP, aQ, aR, aS, aT, aU, o, aV, aW, ah, f, p, aX, aY int32
	var ai, aj, x, R, g, aZ, y, S, T, a0, ak, a1, a2, al, a3, am int32
	var a4, U, a5, e, z, h, a6, a7, A, a8, B, a9, ba, bb, bc, bd int32
	var V, be, bf, bg, d, q, an, bh, bi, bj, bk, bl, bm, bn, C, bo int32
	var i, bp, bq, ao, ap, r, s, aq, br, W, ar, bs, as, bt, bu, bv int32
	var at, bw, D, bx, au, av, t, u, by, aw, bz, bA, ax, ay, az, bB int32
	var bC, X, bD, bE, bF, Y, Z, aa, ab, bG, bH, bI, bJ, bK, bL, ac int32
	var bM, bN, bO, aA, aB, bP, E, bQ, bR, bS, F, G, bT, aC, bU, bV int32
	var aD, ad, ae, H, bW, v, I, J, K, bX, bY, bZ, L, N, O, P int32
	var Q, b0, b1, b2, b3, b4, b5, w, b6, b7, b8 int32
	j = 0
	aE = m.G1
	if aE == 2 {
		goto g
	}
	c = l0
	af = j
	l = j
	ag = j
	n = j
h:
	aO = m.G1
	if aO == 2 {
		goto i
	}
	o = j
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	f = af
	p = ag
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	x = f
	R = l
	g = n
n:
	aZ = m.G1
	if aZ == 0 {
		goto o
	}
	T = R
p:
	a0 = m.G1
	ak = 0
	if base.B2i32(a0 == ak)|base.B2i32(o == ak) != 0 {
		goto q
	}
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	al = T
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	e = c
	z = x
	h = al
v:
	a6 = m.G1
	if a6 == 0 {
		goto w
	}
	A = z
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	E = A
z:
	bQ = m.G1
	if bQ == 0 {
		goto A
	}
	F = e
	G = E
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	aD = h
D:
	ad = F
	ae = G
	H = aD
e:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	v = ad
	I = ae
	J = H
	K = g
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aJ
	af = aN
	l = aK
	ag = aL
	n = aM
	goto h
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	m.StepsLeft = b
	return 0
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	o = aU
	goto j
k:
	aW = m.G0
	ah = aW - 16
	m.G0 = ah
	f = base.B2i32(c == 0)
	p = ah
	goto l
m:
	if f != 0 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	if c&3 != 0 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		v = c
		I = f
		J = l
		K = n
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aj = ai & -2
	x = aj
	R = aj
	g = ai
	goto n
o:
	y = R
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 19472348 {
		al = y
		goto t
	}
	S = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if S != 0 {
		y = S
		goto I
	}
	T = S
	goto p
q:
	m.StepsLeft = b - 1
	Fn4999(m, x, 19472348)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		L = c
		N = x
		O = T
		P = g
		Q = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	am = c + 20
	if g&1 == 0 {
		goto J
	}
	U = am
K:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(U+8))))
	e = U
	z = base.B2i32(a5 != 1)
	h = 2
	goto v
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(am)))
	U = a4
	goto K
w:
	if z != 0 {
		ad = e
		ae = z
		H = h
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	A = a7
	goto x
y:
	B = 0
	a9 = m.G1
	if a9 == 2 {
		goto L
	}
	d = A
	q = B
	an = B
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	C = B
O:
	bo = m.G1
	if bo != 0 {
		goto P
	}
	i = base.B2i32(d == 0)
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
	r = q
	s = i
	aq = B
S:
	br = m.G1
	if br == 0 {
		goto T
	}
U:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(C == as) != 0 {
		goto V
	}
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
Y:
	bv = m.G1
	if bv == 0 {
		goto Z
	}
	t = r
	u = s
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(C == 1) != 0 {
		goto aa
	}
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	ax = d
	ay = t
	az = u
ad:
	bB = m.G1
	if bB == 0 {
		goto ae
	}
	X = ax
af:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(C == 2) != 0 {
		goto ag
	}
ah:
	bF = m.G1
	if bF == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aB = 1
	bP = m.G1
	if bP == aB {
		L = e
		N = A
		O = h
		P = g
		Q = aB
		goto a
	}
	E = aA
	goto z
L:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(V)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+8))
	d = be
	q = bg
	an = bf
	goto M
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = Z
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	aA = 0
	goto f
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	C = bn
	goto O
P:
	i = an
	goto Q
R:
	if i != 0 {
		t = q
		u = i
		goto c
	}
	if d&3 != 0 {
		t = q
		u = i
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 12 {
		t = q
		u = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao & -2
	r = ao
	s = ap
	aq = ap
	goto S
T:
	W = aq
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 19357236 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ar != 0 {
		W = ar
		goto aj
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn4999(m, s, 19357236)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		Y = d
		Z = r
		aa = s
		ab = 0
		goto d
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	at = d + 20
	if r&1 == 0 {
		goto ak
	}
	D = at
al:
	if D == 0 {
		ax = D
		ay = r
		az = s
		goto ad
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[80]))))
	au = 3
	if bx&au != au {
		goto am
	}
	av = 0
an:
	aA = av
	goto f
ak:
	bw = *(*int32)(unsafe.Add(a, uint32(at)))
	D = bw
	goto al
am:
	av = 6
	goto an
aa:
	m.StepsLeft = b - 1
	Fn5000(m, d, 16831297)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bz = m.G1
	if bz == aw {
		Y = d
		Z = t
		aa = u
		ab = aw
		goto d
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	bC = *(*int32)(unsafe.Add(a, _consts[81]))
	X = bC
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4959(m, X, 16831206, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		Y = X
		Z = ay
		aa = az
		ab = 2
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	if E&-3 == 0 {
		ad = e
		ae = E
		H = h
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	F = p + 12
	G = bS
	goto B
C:
	aC = 1
	m.StepsLeft = b - 1
	bU = Fn4763(m, G, aC, F)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == aC {
		L = F
		N = G
		O = h
		P = g
		Q = 2
		goto a
	}
	aD = bU
	goto D
E:
	m.G0 = p + 16
	m.StepsLeft = b
	return H
F:
	m.StepsLeft = b - 1
	Fn5000(m, v, 16796635)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		L = v
		N = I
		O = J
		P = K
		Q = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, au, av, aw, ax, ay, h, az, aA, aB, aC, aD, aE, f, q, d int32
	var i, S, r, aF, aG, aH, aI, aJ, aK, aL, k, aM, T, l, s, aN int32
	var U, D, aO, V, W, aP, t, aQ, aR, X, aS, E, F, aT, Y, Z int32
	var aU, aV, aW, aX, aY, aZ, a0, c, a1, a2, a3, a4, a5, a6, a7, G int32
	var a8, aa, u, a9, ba, ab, ac, H, n, ad, bb, ae, I, af, bc, ag int32
	var bd, be, bf, ah, bg, bh, J, bi, g, bj, bk, ai, bl, aj, bm, ak int32
	var al, bn, bo, bp, bq, br, am, bs, bt, bu, bv, bw, K, bx, an, e int32
	var o, by, bz, bA, v, bB, bC, ao, bD, p, bE, ap, aq, bF, L, ar int32
	var as, bG, at, w, N, bH, O, P, bI, bJ, Q, bK, R, bL, bM, bN int32
	var x, y, z, A, B, bO, bP, bQ, bR, bS, bT, j, bU, bV, bW int32
	C = 0
	au = m.G1
	if au == 2 {
		goto m
	}
	f = l0
	q = l1
	d = l2
	i = l3
	S = C
	r = C
n:
	aF = m.G1
	if aF == 2 {
		goto o
	}
	k = C
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	t = S
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	F = t
t:
	aT = m.G1
	Y = 0
	if base.B2i32(aT == Y)|base.B2i32(k == Y) != 0 {
		goto u
	}
	an = d
v:
	e = an
	o = F
a:
	by = m.G1
	if by == 0 {
		goto w
	}
	v = o
x:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	p = r
z:
	bE = m.G1
	if bE == 0 {
		goto A
	}
	w = f
	N = v
B:
	bH = m.G1
	if bH == 0 {
		goto C
	}
	P = w
D:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(k == 2) != 0 {
		goto E
	}
F:
	Q = P
j:
	bK = m.G1
	if bK != 0 {
		goto G
	}
	R = base.B2i32(i == 0)
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
J:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(k == 3) != 0 {
		goto K
	}
b:
	m.StepsLeft = b
	return
m:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 24
	ay = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = az
	q = aE
	d = aA
	i = aB
	S = aC
	r = aD
	goto n
c:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = B
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 24
	m.StepsLeft = b
	return
o:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	k = aL
	goto p
q:
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	l = d + 4
d:
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if s == 0 {
		goto L
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if aN&8220 != 0 {
		goto M
	}
	V = s
N:
	W = V
O:
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	t = base.B2i32(W != aP)
	goto r
k:
	switch d {
	case 0:
		l = 20116356
		goto d
	default:
	case 2:
		goto P
	case 6:
		goto Q
	}
	if d&1 != 0 {
		goto R
	}
	T = 20117852
S:
	l = T
	goto d
Q:
	l = 20116352
	goto d
P:
	l = 20116348
	goto d
R:
	T = 20116284
	goto S
L:
	W = 0
	goto O
M:
	U = s
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(U+20)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if aO&8220 != 0 {
		U = D
		goto T
	}
	V = D
	goto N
s:
	if t != 0 {
		e = d
		o = t
		goto a
	}
	aR = base.B2i32(d == 0)
	if d == 0 {
		e = d
		o = aR
		goto a
	}
	X = d & 3
	if X != 0 {
		e = d
		o = X
		goto a
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	E = aS & 8
	if E != 0 {
		e = d
		o = E
		goto a
	}
	F = E
	goto t
u:
	Z = 0
	aU = m.G1
	if aU == 2 {
		goto U
	}
	c = d
V:
	a1 = m.G1
	if a1 == 2 {
		goto W
	}
	G = Z
X:
	a8 = m.G1
	if a8 == 0 {
		goto Y
	}
	u = Z
Z:
	a9 = m.G1
	if a9 == 0 {
		goto aa
	}
ab:
	bf = m.G1
	ah = 0
	if base.B2i32(bf == ah)|base.B2i32(G == ah) != 0 {
		goto ac
	}
	J = c
ad:
	bi = m.G1
	if bi == 0 {
		goto ae
	}
	g = J
e:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(G == 1) != 0 {
		goto af
	}
	aj = g
ag:
	bm = m.G1
	if bm == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G1
	if bx == 1 {
		x = f
		y = d
		z = F
		A = r
		B = 0
		goto c
	}
	an = K
	goto v
U:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	c = a0
	goto V
l:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = al
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = 4
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + am
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + am
	K = 0
	goto g
W:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	G = a7
	goto X
Y:
	aa = 0
	u = base.B2i32(c == aa) | base.B2i32(c&3 != aa)
	goto Z
aa:
	if u == 0 {
		goto ai
	}
	ab = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(ab)%32)&43 != 0 {
		goto aj
	}
	ac = 0
ak:
	if ac != 0 {
		goto f
	}
	H = c&1 | 20
al:
	if uint32(H) < 4 {
		goto h
	}
	if H == 26 {
		goto am
	}
	if u != 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&31 != 26 {
		goto f
	}
	if I&127002 == 53274 {
		goto f
	}
	if I&131072 != 0 {
		goto an
	}
	af = 1610612736
ao:
	ag = af
ap:
	if ag&67633151 != 0 {
		g = c
		goto e
	}
h:
	bd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	if bd != be {
		g = c
		goto e
	}
	goto ab
aq:
	if n&131072 != 0 {
		g = c
		goto e
	}
	goto h
f:
	bc = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ag = bc
	goto ap
ai:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	H = ba & 31
	goto al
aj:
	ac = base.B2i32(uint32(ab) <= 5)
	goto ak
am:
	if u != 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n&127007 == 53274 {
		goto aq
	}
	if n&31 != 26 {
		goto i
	}
	if n&127002 == 53274 {
		goto i
	}
	if n&131072 != 0 {
		goto ar
	}
	ad = 1610612736
as:
	ae = ad
at:
	if ae&67633151 == 0 {
		goto h
	}
	g = c
	goto e
i:
	bb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = bb
	goto at
ar:
	ad = 1879048193
	goto as
an:
	af = 1879048193
	goto ao
ac:
	m.StepsLeft = b - 1
	bg = Fn9387(m, c)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ak = c
		al = 0
		goto l
	}
	J = bg
	goto ad
ae:
	K = J
	goto g
af:
	m.StepsLeft = b - 1
	bk = Fn9441(m, g)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bl = m.G1
	if bl == ai {
		ak = g
		al = ai
		goto l
	}
	aj = bk
	goto ag
ah:
	K = aj
	goto g
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	v = bA
	goto x
y:
	m.StepsLeft = b - 1
	bC = m.T0[v].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bD = m.G1
	if bD == ao {
		x = f
		y = e
		z = v
		A = r
		B = ao
		goto c
	}
	p = bC
	goto z
A:
	ap = f + 16
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq + 1
	bF = *(*int32)(unsafe.Add(a, uint32(f+20)))
	L = bF + aq*12
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = e
	if p != -1 {
		goto au
	}
	ar = 0
av:
	*(*int32)(unsafe.Add(a, uint32(L))) = ar
	as = f + 12
	bG = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bG + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	w = base.B2i32(e == 0)
	N = at
	goto B
au:
	ar = p
	goto av
C:
	if w != 0 {
		Q = w
		goto j
	}
	O = e & 3
	if O != 0 {
		Q = O
		goto j
	}
	P = O
	goto D
E:
	m.StepsLeft = b - 1
	Fn5526(m, q, e)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		x = P
		y = e
		z = N
		A = p
		B = 2
		goto c
	}
	goto F
G:
	R = Q
	goto H
I:
	if R != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn5526(m, q, i)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		x = R
		y = e
		z = N
		A = p
		B = 3
		goto c
	}
	goto b
	goto b
}
func Fn9988(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ak, al, am, an, ao, i, ap, aq, ar, as, v, I, J, w, at int32
	var au, av, aw, ax, ay, az, j, aA, aB, K, L, N, O, c, k, g int32
	var aC, P, Q, R, S, T, U, l, V, e, aD, W, X, aE, aF, n int32
	var h, aG, Y, aH, aI, x, aJ, y, d, aK, aL, Z, aM, aa, aN, z int32
	var A, aO, o, p, B, aP, ab, aQ, q, r, s, aR, C, ac, ad, aS int32
	var ae, aT, aU, aV, aW, aX, aY, af, aZ, a0, D, t, a1, a2, a3, a4 int32
	var a5, a6, a7, ag, a8, a9, ah, ba, ai, bb, bc, bd, be, bf, bg, bh int32
	var bi, aj, bj, bk, bl, bm, bn, E, F, G, H, bo, bp, bq, br, bs int32
	var bt, u, bu, bv, bw int32
	f = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	v = l0
	I = f
	J = f
	w = f
e:
	at = m.G1
	if at == 2 {
		goto f
	}
	j = f
g:
	aA = m.G1
	if aA == 0 {
		goto h
	}
	c = v
	k = I
	g = J
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	l = k
	V = f
	e = w
k:
	aD = m.G1
	if aD == 0 {
		goto l
	}
	n = c
	h = l
m:
	aG = m.G1
	Y = 0
	if base.B2i32(aG == Y)|base.B2i32(j == Y) != 0 {
		goto n
	}
	x = n
o:
	aJ = m.G1
	if aJ == 0 {
		q = x
		r = h
		s = e
		goto a
	}
	y = x
	d = h
c:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	o = y
	p = d
	B = e
q:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	q = o
	r = p
	s = B
a:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	C = q
	ac = r
	ad = s
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	m.StepsLeft = b
	return
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 16
	ao = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = *(*int32)(unsafe.Add(a, uint32(i)+12))
	v = ap
	I = aq
	J = as
	w = ar
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = H
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto g
h:
	aB = m.G0
	K = 16
	L = aB - K
	m.G0 = L
	N = v + K
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	c = O
	k = base.B2i32(O == N)
	g = L
	goto i
j:
	if k != 0 {
		q = c
		r = k
		s = w
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = 4
	R = c + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(P+Q))) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = P
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	T = *(*int32)(unsafe.Add(a, uint32(c-8)))
	U = *(*int32)(unsafe.Add(a, uint32(T+244)))
	l = T
	V = base.B2i32(U == 2)
	e = U
	goto k
l:
	if V != 0 {
		y = c
		d = l
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(c-4)))
	if W == 0 {
		y = c
		d = l
		goto c
	}
	X = 12
	aE = *(*int32)(unsafe.Add(a, uint32(c-X)))
	aF = *(*int32)(unsafe.Add(a, uint32(W+X)))
	n = aE
	h = aF
	goto m
n:
	m.StepsLeft = b - 1
	aH = Fn9069(m, e, n, h)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		E = n
		F = h
		G = e
		H = 0
		goto b
	}
	x = aH
	goto o
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d+160))))
	Z = aL & 3
	switch Z - 1 {
	case 0, 2:
		C = Z
		ac = d
		ad = e
		goto u
	default:
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d+24)))
	aa = aM + 16
	aN = *(*int32)(unsafe.Add(a, uint32(aa)))
	z = aN | 2
	*(*int32)(unsafe.Add(a, uint32(aa))) = z
	A = *(*int32)(unsafe.Add(a, uint32(d+192)))
	if A == 0 {
		q = A
		r = d
		s = z
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d+196)))
	o = A
	p = aO
	B = z
	goto q
r:
	m.StepsLeft = b - 1
	m.T0[o].(func(*base.Module, int32))(m, p)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aQ = m.G1
	if aQ == ab {
		E = o
		F = p
		G = B
		H = ab
		goto b
	}
	goto s
t:
	m.G0 = g + 16
	m.StepsLeft = b
	return
v:
	if C == 1 {
		goto A
	}
	ae = 16937413
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	goto w
A:
	ae = 16937361
	goto B
x:
	aU = m.G1
	if aU == 2 {
		goto C
	}
	D = 16814892
	t = g
D:
	a1 = m.G1
	if a1 == 2 {
		goto E
	}
	ag = 0
F:
	a8 = m.G1
	if a8 == 0 {
		goto G
	}
H:
	ba = m.G1
	ai = 0
	if base.B2i32(ba == ai)|base.B2i32(ag == ai) != 0 {
		goto I
	}
J:
	bc = m.G1
	if bc == 0 {
		goto K
	}
L:
	bm = m.G1
	if bm == 1 {
		E = C
		F = ac
		G = ad
		H = 2
		goto b
	}
	goto y
C:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)))
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	D = aZ
	t = a0
	goto D
M:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = t
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 8
	goto L
E:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ag = a7
	goto F
G:
	a9 = m.G0
	ah = a9 - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = t
	goto H
I:
	m.StepsLeft = b - 1
	Fn4987(m, D, t)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto M
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10008(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, T, U, V, W, X, e, Y, Z, aa, ab, ac, C, d, f, D int32
	var g, ad, ae, af, ag, ah, ai, aj, p, ak, al, E, q, h, am, F int32
	var G, an, H, I, t, i, r, ao, s, u, v, ap, J, aq, ar, K int32
	var as, L, at, c, au, w, av, aw, N, j, k, l, ax, O, ay, az int32
	var P, Q, R, aA, aB, x, aC, aD, aE, y, z, A, B, aF, aG, aH int32
	var aI, aJ, aK, n, aL, aM, aN int32
	var S, aO int64
	o = 0
	T = m.G1
	if T == 2 {
		goto c
	}
	C = l0
	d = l1
	f = o
	D = o
	g = o
d:
	ad = m.G1
	if ad == 2 {
		goto e
	}
	p = o
f:
	ak = m.G1
	if ak == 0 {
		goto g
	}
	q = C
	h = D
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	t = q
	i = f
	r = g
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	v = t
l:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(p == J) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	K = v
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	j = K
	k = i
	l = r
a:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	az = m.G1
	if az == 0 {
		goto t
	}
	P = j
	Q = k
	R = l
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	x = P
w:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 20
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = Y
	d = Z
	f = ac
	D = aa
	g = ab
	goto d
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = B
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 20
	m.StepsLeft = b
	return 0
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	p = aj
	goto f
g:
	al = m.G0
	E = al - 16
	m.G0 = E
	q = base.B2i32(d == 0)
	h = E
	goto h
i:
	if q != 0 {
		j = q
		k = f
		l = g
		goto a
	}
	F = d & 3
	if F != 0 {
		j = F
		k = f
		l = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	an = base.B2i32(G&31 != 12)
	if G&31 != 12 {
		j = an
		k = f
		l = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+16)))
	I = H & -2
	t = I
	i = I
	r = H
	goto j
k:
	s = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 19476512 {
		K = s
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if u != 0 {
		s = u
		goto A
	}
	v = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn4999(m, i, 19476512)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		y = v
		z = i
		A = r
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = d + 20
	if r&1 == 0 {
		goto B
	}
	c = L
C:
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	S = *(*int64)(unsafe.Add(a, uint32(au+192)))
	w = c + 8
	aO = *(*int64)(unsafe.Add(a, uint32(w)))
	if S != aO {
		goto D
	}
E:
	av = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if av == 0 {
		P = c
		Q = i
		R = w
		goto u
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+20)))
	m.G0 = h + 16
	if aw != 0 {
		goto F
	}
	N = 6
G:
	m.StepsLeft = b
	return N
B:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	c = at
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(w))) = S
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	goto E
F:
	N = 0
	goto G
r:
	m.StepsLeft = b - 1
	Fn5000(m, d, 16868439)
	a = m.M
	b = m.StepsLeft
	O = 1
	ay = m.G1
	if ay == O {
		y = j
		z = k
		A = l
		B = O
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	aB = *(*int32)(unsafe.Add(a, _consts[3]))
	x = aB
	goto w
x:
	m.StepsLeft = b - 1
	Fn4959(m, x, 16896645, h)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		y = x
		z = Q
		A = R
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10009(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, S, T, U, V, W, e, X, Y, Z, aa, ab, C, c, f, D int32
	var g, ac, ad, ae, af, ag, ah, ai, p, aj, ak, E, q, h, al, F int32
	var G, am, H, I, t, i, r, an, s, u, v, ao, J, ap, aq, K int32
	var ar, L, as, d, at, w, au, j, k, l, av, N, aw, ax, O, P int32
	var Q, ay, az, x, aA, aB, aC, y, z, A, B, aD, aE, aF, aG, aH int32
	var aI, n, aJ, aK, aL int32
	var R, aM int64
	o = 0
	S = m.G1
	if S == 2 {
		goto c
	}
	C = l0
	c = l1
	f = o
	D = o
	g = o
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	p = o
f:
	aj = m.G1
	if aj == 0 {
		goto g
	}
	q = C
	h = D
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	t = q
	i = f
	r = g
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	v = t
l:
	ao = m.G1
	J = 0
	if base.B2i32(ao == J)|base.B2i32(p == J) != 0 {
		goto m
	}
n:
	aq = m.G1
	if aq == 0 {
		goto o
	}
	K = v
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
	j = K
	k = i
	l = r
a:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(p == 1) != 0 {
		goto r
	}
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	O = j
	P = k
	Q = l
u:
	ay = m.G1
	if ay == 0 {
		goto v
	}
	x = O
w:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(p == 2) != 0 {
		goto x
	}
y:
	aC = m.G1
	if aC == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 20
	W = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = X
	c = Y
	f = ab
	D = Z
	g = aa
	goto d
b:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = z
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 20
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	p = ai
	goto f
g:
	ak = m.G0
	E = ak - 16
	m.G0 = E
	q = base.B2i32(c == 0)
	h = E
	goto h
i:
	if q != 0 {
		j = q
		k = f
		l = g
		goto a
	}
	F = c & 3
	if F != 0 {
		j = F
		k = f
		l = g
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	am = base.B2i32(G&31 != 12)
	if G&31 != 12 {
		j = am
		k = f
		l = g
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+16)))
	I = H & -2
	t = I
	i = I
	r = H
	goto j
k:
	s = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 19476512 {
		K = s
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if u != 0 {
		s = u
		goto A
	}
	v = u
	goto l
m:
	m.StepsLeft = b - 1
	Fn4999(m, i, 19476512)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		y = v
		z = i
		A = r
		B = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = c + 20
	if r&1 == 0 {
		goto B
	}
	d = L
C:
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	R = *(*int64)(unsafe.Add(a, uint32(at+192)))
	w = d + 8
	aM = *(*int64)(unsafe.Add(a, uint32(w)))
	if R != aM {
		goto D
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if au == 0 {
		O = d
		P = i
		Q = w
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(d+20))) = 0
	m.G0 = h + 16
	m.StepsLeft = b
	return c
B:
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	d = as
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto E
r:
	m.StepsLeft = b - 1
	Fn5000(m, c, 16868439)
	a = m.M
	b = m.StepsLeft
	N = 1
	aw = m.G1
	if aw == N {
		y = j
		z = k
		A = l
		B = N
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	az = *(*int32)(unsafe.Add(a, _consts[3]))
	x = az
	goto w
x:
	m.StepsLeft = b - 1
	Fn4959(m, x, 16896645, h)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		y = x
		z = P
		A = Q
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10038(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, ab, ac, ad, ae, af, r, ag, ah, ai, aj, O, c, i, j, ak int32
	var al, am, an, ao, ap, aq, k, ar, g, as, at, P, Q, H, e, f int32
	var au, s, I, J, av, R, aw, ax, l, ay, S, az, T, d, aA, U int32
	var V, K, t, u, v, aB, w, L, N, aC, W, aD, aE, X, aF, Y int32
	var aG, Z, aa, n, h, o, p, aH, aI, aJ, x, q, y, z, aK, aL int32
	var aM, A, B, C, D, E, aN, aO, aP, aQ, aR, aS, F, aT, aU, aV int32
	var aW int64
	G = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	O = l0
	c = l1
	i = G
	j = G
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	k = G
g:
	ar = m.G1
	if ar != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	as = m.G1
	if as == 0 {
		goto j
	}
	H = g
	e = i
	f = j
k:
	au = m.G1
	if au == 0 {
		goto l
	}
	J = H
m:
	av = m.G1
	R = 0
	if base.B2i32(av == R)|base.B2i32(k == R) != 0 {
		goto n
	}
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	l = J
q:
	ay = m.G1
	if ay == 0 {
		goto r
	}
	K = l
	t = c
	u = e
	v = f
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	N = K
u:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
w:
	aE = m.G1
	if aE == 0 {
		goto x
	}
	X = N
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	n = X
	h = t
	o = u
	p = v
b:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	x = n
	q = h
	y = o
	z = p
c:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	aM = m.G1
	if aM == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 16
	af = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	ah = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+12))
	O = ag
	c = ah
	i = aj
	j = ai
	goto e
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = C
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 16
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	k = aq
	goto g
h:
	g = O
	goto i
j:
	if g != 0 {
		n = g
		h = c
		o = i
		p = j
		goto b
	}
	if c&3 != 0 {
		n = g
		h = c
		o = i
		p = j
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 12 {
		n = g
		h = c
		o = i
		p = j
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Q = P & -2
	H = Q
	e = Q
	f = P
	goto k
l:
	s = H
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 19476704 {
		l = s
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if I != 0 {
		s = I
		goto G
	}
	J = I
	goto m
n:
	m.StepsLeft = b - 1
	Fn4999(m, e, 19476704)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		A = J
		B = c
		C = e
		D = f
		E = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	S = c + 20
	if f&1 != 0 {
		goto H
	}
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	T = az
I:
	d = *(*int32)(unsafe.Add(a, uint32(T+16)))
	if d == 0 {
		x = l
		q = d
		y = e
		z = f
		goto c
	}
	if d&3 != 0 {
		x = l
		q = d
		y = e
		z = f
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&31 != 12 {
		x = l
		q = d
		y = e
		z = f
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+16)))
	V = U & -2
	K = V
	t = d
	u = V
	v = U
	goto s
H:
	T = S
	goto I
t:
	w = K
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 19475808 {
		X = w
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if L != 0 {
		w = L
		goto J
	}
	N = L
	goto u
v:
	m.StepsLeft = b - 1
	Fn4999(m, u, 19475808)
	a = m.M
	b = m.StepsLeft
	W = 1
	aD = m.G1
	if aD == W {
		A = N
		B = t
		C = u
		D = v
		E = W
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	Y = t + 20
	if v&1 != 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aG
L:
	aW = *(*int64)(unsafe.Add(a, uint32(Z)))
	if aW == 0 {
		goto M
	}
	aa = 6
N:
	m.StepsLeft = b
	return aa
K:
	Z = Y
	goto L
M:
	aa = 0
	goto N
A:
	m.StepsLeft = b - 1
	Fn5000(m, h, 16820704)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		A = n
		B = h
		C = o
		D = p
		E = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn5000(m, q, 16782526)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		A = x
		B = q
		C = y
		D = z
		E = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bd, be, bf, bg, bh, h, bi, bj, bk, bl, bm, bn, e, W, B int32
	var X, ap, Y, bo, bp, bq, br, bs, bt, bu, i, bv, bw, aq, j, bx int32
	var ar, p, by, bz, bA, bB, bC, q, bD, bE, bF, bG, bH, C, as, at int32
	var D, au, bI, bJ, bK, bL, bM, bN, bO, r, bP, bQ, Z, av, aw, bR int32
	var bS, ax, ay, bT, E, F, G, bU, az, bV, bW, f, bX, bY, aA, bZ int32
	var g, b0, aB, aC, aD, aE, b1, aa, aF, H, b2, b3, b4, b5, b6, I int32
	var J, K, L, b7, b8, b9, ca, cb, cc, s, cd, ce, cf, aG, cg, c int32
	var ch, aH, aI, ci, cj, aJ, ck, cl, aK, N, cm, cn, aL, ab, aM, co int32
	var cp, k, cq, aN, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, ac int32
	var ad, ae, af, aO, cB, cC, cD, cE, cF, cG, cH, aP, cI, cJ, aQ, ag int32
	var ah, aR, cK, cL, cM, aS, cN, ai, cO, aT, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, u, cY, cZ, c0, aU, c1, c2, O, c3, c4, c5, c6, c7 int32
	var P, c8, c9, da, db, d, l, v, aV, dc, dd, de, df, dg, dh, di int32
	var aj, dj, n, dk, dl, aW, aX, aY, Q, R, dm, ak, aZ, dn, a0, do int32
	var dp, dq, a1, dr, a2, S, T, ds, dt, al, du, a3, dv, dw, a4, a5 int32
	var a6, a7, dx, dy, dz, dA, dB, dC, U, dD, dE, dF, a8, dG, am, dH int32
	var a9, dI, ba, an, dJ, dK, V, dL, dM, dN, bb, bc, dO, dP, ao, dQ int32
	var dR, dS, w, x, y, z, dT, dU, dV, dW, dX, dY, o, dZ, d0, d1 int32
	_ = cP
	A = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	e = l0
	W = l1
	B = l2
	X = A
	ap = A
	Y = A
j:
	bo = m.G1
	if bo == 2 {
		goto k
	}
	i = A
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	j = ap
n:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(i == ar) != 0 {
		goto o
	}
	c = Y
p:
	ch = m.G1
	if ch == 0 {
		goto q
	}
	N = X
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	k = N
t:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
v:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	am = e
x:
	dH = m.G1
	if dH == 0 {
		goto y
	}
	ba = am
	an = k
z:
	dJ = m.G1
	if dJ == 0 {
		goto A
	}
	V = ba
B:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 3) != 0 {
		goto C
	}
D:
	dN = m.G1
	if dN == 0 {
		goto E
	}
	bb = V
	bc = an
F:
	dO = m.G1
	if dO == 0 {
		goto G
	}
	ao = bb
H:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	dS = m.G1
	if dS == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 24
	bh = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = bi
	W = bn
	B = bj
	X = bk
	ap = bl
	Y = bm
	goto j
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = z
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	m.StepsLeft = b
	return 0
k:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	i = bu
	goto l
m:
	bw = m.G0
	aq = bw - 16
	m.G0 = aq
	j = aq
	goto n
o:
	p = 0
	by = m.G1
	if by == 2 {
		goto L
	}
	C = B
	as = p
	at = p
	D = p
	au = p
M:
	bI = m.G1
	if bI == 2 {
		goto N
	}
	r = p
O:
	bP = m.G1
	if bP == 0 {
		goto P
	}
	E = as
	F = at
	G = au
Q:
	bU = m.G1
	az = 0
	if base.B2i32(bU == az)|base.B2i32(r == az) != 0 {
		goto R
	}
	f = C
S:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(r == 1) != 0 {
		goto T
	}
	g = E
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	H = D
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(r == 3) != 0 {
		goto Z
	}
aa:
	b6 = m.G1
	if b6 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		w = e
		x = X
		y = Y
		z = 0
		goto a
	}
	c = aG
	goto p
L:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = bD
	as = bH
	at = bE
	D = bF
	au = bG
	goto M
b:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = L
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = G
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aG = 0
	goto d
N:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	r = bO
	goto O
P:
	bQ = m.G0
	Z = bQ - 16
	m.G0 = Z
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	if av != 0 {
		goto ac
	}
	aw = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aw
	bR = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	ax = bS
ad:
	ay = ax + 328
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	E = ay
	F = Z
	G = bT
	goto Q
ac:
	ax = av
	goto ad
R:
	m.StepsLeft = b - 1
	bV = Fn5535(m, G, C, 264, 19480624)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		I = C
		J = E
		K = D
		L = 0
		goto b
	}
	f = bV
	goto S
T:
	m.StepsLeft = b - 1
	bY = Fn5004(m, f, 19480624)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bZ = m.G1
	if bZ == aA {
		I = f
		J = E
		K = D
		L = aA
		goto b
	}
	g = bY
	goto U
V:
	aB = *(*int32)(unsafe.Add(a, _consts[39]))
	if aB != 0 {
		aa = aB
		goto e
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aE == aC {
		aa = aC
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	aa = b1
e:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aa
	aF = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	H = aF
	goto W
X:
	m.StepsLeft = b - 1
	Fn11073(m, g, f, H)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		I = f
		J = g
		K = H
		L = 2
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4745(m, g, G)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		I = f
		J = g
		K = H
		L = 3
		goto b
	}
	goto aa
ab:
	m.G0 = F + 16
	aG = f
	goto d
q:
	aH = *(*int32)(unsafe.Add(a, _consts[39]))
	if aH != 0 {
		goto ae
	}
	aI = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aI
	ci = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	aJ = cj
af:
	ck = *(*int32)(unsafe.Add(a, uint32(aJ+232)))
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck+160))))
	aK = 3
	N = base.B2i32(cl&aK == aK)
	goto r
ae:
	aJ = aH
	goto af
s:
	if N != 0 {
		ba = e
		an = N
		goto z
	}
	cn = m.G0
	aL = 16
	ab = cn - aL
	m.G0 = ab
	m.StepsLeft = b - 1
	aM = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aM
	co = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	cp = Fn10683(m, co)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aL
	k = base.B2i32(cp != 0)
	goto t
u:
	aN = 0
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	ac = c
	ad = e
	ae = W
	af = k
	aO = aN
ah:
	cB = m.G1
	if cB == 2 {
		goto ai
	}
	aP = aN
aj:
	cI = m.G1
	if cI == 0 {
		goto ak
	}
	ai = aO
al:
	cO = m.G1
	aT = 0
	if base.B2i32(cO == aT)|base.B2i32(aP == aT) != 0 {
		goto am
	}
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
f:
	aU = 1
	c1 = m.G1
	if c1 == aU {
		w = e
		x = k
		y = c
		z = aU
		goto a
	}
	goto v
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ac = cw
	ad = cx
	ae = cy
	af = cz
	aO = cA
	goto ah
ap:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ai
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 20
	goto f
ai:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aP = cH
	goto aj
ak:
	cJ = m.G0
	aQ = 16
	ag = cJ - aQ
	m.G0 = ag
	m.StepsLeft = b - 1
	ah = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	aR = ah + 8
	cK = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	cL = Fn10684(m, cK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ah+80))) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(cM+aQ)))
	cN = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = cN | 2048
	ai = ag
	goto al
am:
	m.StepsLeft = b - 1
	cP = Fn10925(m, ac, 3281, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto ap
	}
	goto an
ao:
	m.G0 = ai + 16
	goto f
w:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aq
	}
	d = c
	l = 19480624
	v = O
	aV = O
ar:
	dc = m.G1
	if dc == 2 {
		goto as
	}
	aj = O
at:
	dj = m.G1
	if dj != 0 {
		goto au
	}
	n = base.B2i32(d == 0)
av:
	dk = m.G1
	if dk == 0 {
		goto aw
	}
	aY = O
	Q = v
	R = n
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
az:
	dn = m.G1
	a0 = 0
	if base.B2i32(dn == a0)|base.B2i32(aj == a0) != 0 {
		goto aA
	}
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
aD:
	dq = m.G1
	if dq == 0 {
		goto aE
	}
	S = Q
	T = R
c:
	ds = m.G1
	if ds == 0 {
		goto aF
	}
	al = l
aG:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aj == 1) != 0 {
		goto aH
	}
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		w = e
		x = k
		y = c
		z = 2
		goto a
	}
	am = a8
	goto x
aq:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	da = *(*int32)(unsafe.Add(a, uint32(P)+8))
	db = *(*int32)(unsafe.Add(a, uint32(P)+12))
	d = c8
	l = c9
	v = db
	aV = da
	goto ar
h:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = a7
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(U))) = d
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a5
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 16
	a8 = 0
	goto g
as:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aj = di
	goto at
au:
	n = aV
	goto av
aw:
	if n != 0 {
		S = v
		T = n
		goto c
	}
	if d&3 != 0 {
		S = v
		T = n
		goto c
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if dl&31 != 12 {
		S = v
		T = n
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = aW & -2
	aY = aX
	Q = aW
	R = aX
	goto ax
ay:
	ak = aY
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == ak {
		goto aD
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aZ != 0 {
		ak = aZ
		goto aK
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4999(m, R, l)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		a4 = l
		a5 = Q
		a6 = R
		a7 = 0
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	a1 = d + 20
	if Q&1 != 0 {
		goto aL
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = dr
aM:
	a8 = a2
	goto g
aL:
	a2 = a1
	goto aM
aF:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	al = dt
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5000(m, d, al)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dv = m.G1
	if dv == a3 {
		a4 = al
		a5 = S
		a6 = T
		a7 = a3
		goto h
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	a9 = *(*int32)(unsafe.Add(a, uint32(am+236)))
	dI = base.B2i32(a9 == 0)
	if a9 == 0 {
		bb = dI
		bc = k
		goto F
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return c
A:
	dK = *(*int32)(unsafe.Add(a, _consts[82]))
	V = dK
	goto B
C:
	m.StepsLeft = b - 1
	Fn4959(m, V, 16904479, 0)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		w = V
		x = an
		y = c
		z = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	dP = *(*int32)(unsafe.Add(a, _consts[82]))
	ao = dP
	goto H
I:
	m.StepsLeft = b - 1
	Fn4959(m, ao, 16979405, j)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		w = ao
		x = bc
		y = c
		z = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, ba, bb, bc, bd, be, y, bf, bg, bh, bi, z, o, an, ao, bj int32
	var bk, bl, bm, bn, bo, bp, i, bq, br, X, j, c, bs, ap, A, bt int32
	var bu, bv, bw, bx, B, by, bz, bA, bB, d, k, p, aq, bC, bD, bE int32
	var bF, bG, bH, bI, Y, bJ, l, bK, bL, ar, as, at, C, D, bM, Z int32
	var au, bN, av, bO, bP, bQ, aw, bR, ax, E, F, bS, bT, aa, bU, ay int32
	var bV, bW, az, aA, aB, aC, bX, bY, bZ, b0, b1, b2, G, b3, b4, b5 int32
	var aD, b6, e, b7, H, b8, I, b9, J, ca, cb, cc, cd, ce, ab, cf int32
	var cg, ch, q, aE, aF, ci, cj, ck, cl, cm, cn, co, r, cp, cq, aG int32
	var aH, f, aI, s, cr, cs, ct, aJ, cu, cv, ac, cw, K, cx, t, cy int32
	var cz, aK, cA, L, cB, aL, cC, N, cD, cE, cF, ad, cG, ae, cH, cI int32
	var cJ, O, P, Q, cK, cL, cM, cN, cO, cP, af, cQ, cR, cS, aM, aN int32
	var cT, aO, cU, cV, n, cW, aP, cX, cY, cZ, c0, c1, aQ, c2, c3, R int32
	var aR, c4, ag, c5, c6, c7, c8, c9, da, db, dc, aS, dd, de, ah, df int32
	var aT, dg, dh, ai, di, dj, dk, dl, dm, dn, aU, do, dp, dq, aV, dr int32
	var g, ds, dt, du, dv, S, dw, aW, dx, dy, dz, dA, dB, aX, dC, dD int32
	var h, aY, dE, dF, dG, dH, dI, dJ, dK, aZ, dL, dM, aj, dN, dO, ak int32
	var dP, a0, a1, dQ, dR, a2, a3, dS, dT, dU, dV, dW, dX, dY, a4, dZ int32
	var d0, d1, a5, d2, a6, a7, T, d3, d4, a8, a9, al, U, d5, d6, d7 int32
	var am, d8, d9, ea, u, v, w, x, eb, ec, ed, ee, ef, eg, V, eh int32
	var ei, ej int32
	W = 0
	ba = m.G1
	if ba == 2 {
		goto m
	}
	z = l0
	o = l1
	an = W
	ao = W
n:
	bj = m.G1
	if bj == 2 {
		goto o
	}
	i = W
p:
	bq = m.G1
	if bq == 0 {
		goto q
	}
	j = an
	c = ao
r:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(i == ap) != 0 {
		goto s
	}
	e = z
t:
	b7 = m.G1
	if b7 != 0 {
		goto u
	}
	H = base.B2i32(o == 2)
v:
	b8 = m.G1
	if b8 == 0 {
		goto w
	}
	I = H
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	aO = I
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	n = aO
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	g = j
D:
	ds = m.G1
	if ds == 0 {
		goto E
	}
	S = n
F:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	a6 = g
H:
	a7 = S
	T = a6
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	al = a7
	U = T
d:
	d5 = m.G1
	if d5 == 0 {
		goto K
	}
	am = e
L:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	bg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = bf
	o = bi
	an = bg
	ao = bh
	goto n
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = x
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	m.StepsLeft = b
	return 0
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	i = bp
	goto p
q:
	br = m.G0
	X = br - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = o
	j = 2
	c = X
	goto r
s:
	A = 0
	bt = m.G1
	if bt == 2 {
		goto P
	}
	d = z
	k = 19480624
	p = A
	aq = A
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	Y = A
S:
	bJ = m.G1
	if bJ != 0 {
		goto T
	}
	l = base.B2i32(d == 0)
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
	at = A
	C = p
	D = l
W:
	bM = m.G1
	if bM == 0 {
		goto X
	}
Y:
	bN = m.G1
	av = 0
	if base.B2i32(bN == av)|base.B2i32(Y == av) != 0 {
		goto Z
	}
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	E = C
	F = D
c:
	bS = m.G1
	if bS == 0 {
		goto ae
	}
	aa = k
af:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Y == 1) != 0 {
		goto ag
	}
ah:
	bW = m.G1
	if bW == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		u = z
		v = o
		w = j
		x = 0
		goto a
	}
	e = aD
	goto t
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d = by
	k = bz
	p = bB
	aq = bA
	goto Q
f:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aC
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aA
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aD = 0
	goto e
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = bI
	goto S
T:
	l = aq
	goto U
V:
	if l != 0 {
		E = p
		F = l
		goto c
	}
	if d&3 != 0 {
		E = p
		F = l
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if bL&31 != 12 {
		E = p
		F = l
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = ar & -2
	at = as
	C = ar
	D = as
	goto W
X:
	Z = at
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == Z {
		goto ac
	}
	au = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if au != 0 {
		Z = au
		goto aj
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4999(m, D, k)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		az = k
		aA = C
		aB = D
		aC = 0
		goto f
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aw = d + 20
	if C&1 != 0 {
		goto ak
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = bR
al:
	aD = ax
	goto e
ak:
	ax = aw
	goto al
ae:
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = bT
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5000(m, d, aa)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bV = m.G1
	if bV == ay {
		az = aa
		aA = E
		aB = F
		aC = ay
		goto f
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	H = o
	goto v
w:
	if H != 0 {
		a7 = H
		T = j
		goto I
	}
	I = c + 12
	goto x
y:
	J = 0
	ca = m.G1
	if ca == 2 {
		goto am
	}
	q = I
	aE = J
	aF = J
an:
	ci = m.G1
	if ci == 2 {
		goto ao
	}
	r = J
ap:
	cp = m.G1
	if cp == 0 {
		goto aq
	}
	f = aE
	aI = J
	s = aF
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
at:
	ct = m.G1
	aJ = 0
	if base.B2i32(ct == aJ)|base.B2i32(r == aJ) != 0 {
		goto au
	}
	ac = f
av:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	K = ac
ay:
	cx = m.G1
	if cx != 0 {
		goto az
	}
	t = s + 12
aA:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(r == 1) != 0 {
		goto aB
	}
	L = K
aC:
	cB = m.G1
	if cB == 0 {
		goto aD
	}
	N = L
aE:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(r == 2) != 0 {
		goto aF
	}
aG:
	cF = m.G1
	if cF == 0 {
		goto aH
	}
	ad = N
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	ae = ad
aK:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(r == 3) != 0 {
		goto aL
	}
aM:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = 1
	cT = m.G1
	if cT == aN {
		u = e
		v = I
		w = j
		x = aN
		goto a
	}
	aO = aM
	goto z
am:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	q = cf
	aE = cg
	aF = ch
	goto an
b:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = Q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(af))) = O
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = s
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	aM = 0
	goto g
ao:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	r = co
	goto ap
aq:
	cq = m.G0
	aG = cq - 16
	m.G0 = aG
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	f = aH
	aI = base.B2i32(aH == 0)
	s = aG
	goto ar
as:
	if aI != 0 {
		goto h
	}
	if f&3 != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if cs&31 == 5 {
		K = f
		goto ay
	}
h:
	goto at
au:
	m.StepsLeft = b - 1
	cu = Fn7537(m, f, 5, 16861417, 3377)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		O = q
		P = f
		Q = 0
		goto b
	}
	ac = cu
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	goto ax
az:
	t = q
	goto aA
aB:
	m.StepsLeft = b - 1
	cz = Fn9492(m, K, t)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cA = m.G1
	if cA == aK {
		O = t
		P = K
		Q = aK
		goto b
	}
	L = cz
	goto aC
aD:
	if L != 0 {
		ad = L
		goto aI
	}
	aL = *(*int32)(unsafe.Add(a, _consts[5]))
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cC != 0 {
		ae = aL
		goto aK
	}
	N = aL
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4959(m, N, 16868703, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		O = t
		P = N
		Q = 2
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = s + 16
	aM = ad
	goto g
aL:
	m.StepsLeft = b - 1
	Fn4959(m, ae, 16831989, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		O = t
		P = ae
		Q = 3
		goto b
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = cV
	goto B
C:
	aP = 0
	cX = m.G1
	if cX == 2 {
		goto aO
	}
	R = n
	aR = aP
aP:
	c4 = m.G1
	if c4 != 0 {
		goto aQ
	}
	ag = 0
aR:
	c5 = m.G1
	c6 = m.G1
	if c6 == 2 {
		goto aS
	}
	aS = aP
aT:
	if base.B2i32(c5 == 0)|base.B2i32(aS == 0) != 0 {
		goto aU
	}
	ah = R
aV:
	df = m.G1
	if df == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dr = m.G1
	if dr == 1 {
		u = e
		v = n
		w = j
		x = 2
		goto a
	}
	g = aV
	goto D
aX:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = R
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ag
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	aV = 0
	goto i
aO:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	R = c2
	aR = c3
	goto aP
aQ:
	ag = aR
	goto aR
aS:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aS = dc
	goto aT
aU:
	m.StepsLeft = b - 1
	dd = Fn4484(m, R)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aX
	}
	ah = dd
	goto aV
aW:
	if ah < 0 {
		ai = ag
		goto j
	}
	aT = ah & 16777215
	dg = *(*int32)(unsafe.Add(a, _consts[8]))
	if dg <= aT {
		ai = 0
		goto j
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aT<<4)+uint32(_consts[9])))
	ai = dh
j:
	aV = ai
	goto i
E:
	dt = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if dt != 1 {
		al = n
		U = g
		goto d
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g+71))))
	if du&1 != 0 {
		al = n
		U = g
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = dv
	goto F
G:
	aW = 0
	dx = m.G1
	if dx == 2 {
		goto aY
	}
	h = S
	aY = aW
aZ:
	dE = m.G1
	if dE == 2 {
		goto a0
	}
	aZ = aW
a1:
	dL = m.G1
	if dL == 0 {
		goto a2
	}
	aj = aY
a3:
	dN = m.G1
	if dN == 0 {
		goto a4
	}
	ak = aj
a5:
	dP = m.G1
	a0 = 0
	if base.B2i32(dP == a0)|base.B2i32(aZ == a0) != 0 {
		goto a6
	}
	a2 = h
a7:
	a3 = a2
a8:
	dS = m.G1
	if dS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d2 = m.G1
	if d2 == 1 {
		u = e
		v = S
		w = g
		x = 3
		goto a
	}
	a6 = a5
	goto H
aY:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 8
	dB = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aX)))
	dD = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h = dC
	aY = dD
	goto aZ
ba:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = h
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = ak
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	a5 = 0
	goto k
a0:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aZ = dK
	goto a1
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	aj = base.B2i32(dM&18432 == 2048)
	goto a3
a4:
	if aj != 0 {
		a3 = h
		goto a8
	}
	m.StepsLeft = b - 1
	dO = Fn7494(m, h)
	a = m.M
	b = m.StepsLeft
	ak = dO
	goto a5
a6:
	a1 = 1
	m.StepsLeft = b - 1
	dQ = Fn9395(m, ak, h, a1)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == a1 {
		goto ba
	}
	a2 = dQ
	goto a7
a9:
	a5 = a3
	goto k
J:
	*(*int32)(unsafe.Add(a, uint32(e+252))) = T
	d4 = *(*int32)(unsafe.Add(a, uint32(e+236)))
	if d4 == 0 {
		goto l
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	if a8&8 == 0 {
		goto l
	}
	a9 = 3
	if a8&a9 != a9 {
	}
l:
	m.G0 = c + 16
	m.StepsLeft = b
	return T
K:
	d6 = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	d7 = *(*int32)(unsafe.Add(a, _consts[5]))
	am = d7
	goto L
M:
	m.StepsLeft = b - 1
	Fn4959(m, am, 16963378, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		u = am
		v = al
		w = U
		x = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10267(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bb, bc, bd, be, bf, P, bg, bh, bi, bj, Q, d, az, ad, bk int32
	var bl, bm, bn, bo, bp, bq, g, br, bs, aA, c, bt, aB, q, bu, bv int32
	var bw, bx, by, r, bz, bA, bB, bC, bD, e, s, t, aC, aD, bE, bF int32
	var bG, bH, bI, bJ, bK, R, bL, bM, aE, h, u, bN, bO, aF, aG, ae int32
	var v, w, bP, S, af, ag, bQ, aH, bR, bS, aI, bT, aJ, bU, T, bV int32
	var x, y, z, bW, aK, bX, bY, aL, aM, aN, bZ, b0, b1, ah, b2, b3 int32
	var b4, ai, aj, ak, al, b5, b6, b7, b8, b9, ca, A, cb, cc, cd, aO int32
	var ce, i, cf, am, cg, ch, ci, U, aP, cj, V, ck, cl, aQ, cm, an int32
	var cn, ao, W, co, B, cp, cq, cr, cs, ct, C, cu, cv, cw, cx, cy int32
	var f, D, E, aR, aS, cz, cA, cB, cC, cD, cE, cF, X, cG, cH, aT int32
	var j, F, cI, cJ, aU, aV, ap, G, H, cK, Y, aq, ar, cL, aW, cM int32
	var cN, aX, cO, aY, cP, Z, cQ, I, J, K, cR, aZ, cS, cT, a0, a1 int32
	var a2, cU, cV, cW, as, cX, cY, cZ, at, au, av, aw, c0, c1, c2, c3 int32
	var c4, c5, L, c6, c7, c8, a3, c9, ax, da, N, k, O, db, dc, dd int32
	var de, df, dg, ay, dh, di, dj, dk, dl, dm, dn, do, aa, dp, dq, dr int32
	var ds, dt, du, dv, dw, a4, a5, dx, dy, a6, dz, dA, dB, dC, dD, dE int32
	var a7, dF, dG, dH, dI, dJ, a8, dK, a9, ba, dL, l, n, o, p, dM int32
	var dN, dO, dP, dQ, dR, ab, dS, dT, dU int32
	var dV, dW, dX int64
	ac = 0
	bb = m.G1
	if bb == 2 {
		goto j
	}
	Q = l0
	d = l1
	az = ac
	ad = ac
k:
	bk = m.G1
	if bk == 2 {
		goto l
	}
	g = ac
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	c = az
o:
	bt = m.G1
	aB = 0
	if base.B2i32(bt == aB)|base.B2i32(g == aB) != 0 {
		goto p
	}
	i = ad
q:
	cf = m.G1
	if cf != 0 {
		goto r
	}
	am = base.B2i32(d == 0)
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	V = am
u:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	an = d
w:
	cn = m.G1
	if cn == 0 {
		ba = an
		goto x
	}
	ao = V
	W = an
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	ax = W
A:
	da = m.G1
	if da == 0 {
		goto B
	}
	N = ao
	k = ax
	O = i
C:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	dd = m.G1
	if dd == 0 {
		goto F
	}
G:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
	ay = N
I:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	a9 = k
K:
	ba = a9
x:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	bh = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = bg
	d = bj
	az = bh
	ad = bi
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = p
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = o
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	m.StepsLeft = b
	return 0
l:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto m
n:
	bs = m.G0
	aA = bs - 32
	m.G0 = aA
	c = aA
	goto o
p:
	q = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	e = Q
	s = q
	t = q
	aC = q
	aD = q
N:
	bE = m.G1
	if bE == 2 {
		goto O
	}
	R = q
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	h = aC
	u = aD
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	ae = s
	v = t
	w = h
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	ag = ae
V:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(R == aH) != 0 {
		goto W
	}
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	aI = ag
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	x = aI
	y = v
	z = w
b:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(R == 1) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	aL = x
	aM = y
	aN = z
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	ah = aL
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(R == 2) != 0 {
		goto ah
	}
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ce = m.G1
	if ce == 1 {
		l = Q
		n = d
		o = ad
		p = 0
		goto a
	}
	i = aO
	goto q
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+16))
	e = bz
	s = bA
	t = bD
	aC = bB
	aD = bC
	goto N
c:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = al
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aj
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aO = 0
	goto g
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	R = bK
	goto P
Q:
	bM = m.G0
	aE = bM - 16
	m.G0 = aE
	h = base.B2i32(e == 0)
	u = aE
	goto R
S:
	if h != 0 {
		x = s
		y = t
		z = h
		goto b
	}
	if e&3 != 0 {
		x = s
		y = t
		z = h
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO&31 != 12 {
		x = s
		y = t
		z = h
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aG = aF & -2
	ae = aG
	v = aF
	w = aG
	goto T
U:
	S = ae
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 19477072 {
		aI = S
		goto Z
	}
	af = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if af != 0 {
		S = af
		goto ak
	}
	ag = af
	goto V
W:
	m.StepsLeft = b - 1
	Fn4999(m, w, 19477072)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ai = ag
		aj = v
		ak = w
		al = 0
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aJ = e + 20
	if v&1 == 0 {
		goto al
	}
	T = aJ
am:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(T+28))))
	if bV&14336 == 6144 {
		aL = T
		aM = v
		aN = w
		goto ae
	}
	m.G0 = u + 16
	aO = T
	goto g
al:
	bU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	T = bU
	goto am
ab:
	m.StepsLeft = b - 1
	Fn5000(m, e, 16877973)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bX = m.G1
	if bX == aK {
		ai = x
		aj = y
		ak = z
		al = aK
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	b1 = Fn7494(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	ah = b0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4959(m, ah, 16996858, u)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ai = ah
		aj = aM
		ak = aN
		al = 2
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = Q
	goto s
t:
	if am != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d)))
	if ch&31 != 12 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = ci & -2
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 19477072 {
		ao = U
		W = d
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aP != 0 {
		U = aP
		goto an
	}
d:
	cj = *(*int32)(unsafe.Add(a, _consts[83]))
	V = cj
	goto u
v:
	m.StepsLeft = b - 1
	cl = Fn10310(m, V, i, d, -1)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cm = m.G1
	if cm == aQ {
		l = V
		n = d
		o = i
		p = aQ
		goto a
	}
	an = cl
	goto w
z:
	B = 0
	cp = m.G1
	if cp == 2 {
		goto ao
	}
	f = W
	D = B
	E = B
	aR = B
	aS = B
ap:
	cz = m.G1
	if cz == 2 {
		goto aq
	}
	X = B
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	j = aR
	F = aS
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	ap = D
	G = E
	H = j
av:
	cK = m.G1
	if cK == 0 {
		goto aw
	}
	ar = ap
ax:
	cL = m.G1
	aW = 0
	if base.B2i32(cL == aW)|base.B2i32(X == aW) != 0 {
		goto ay
	}
az:
	cN = m.G1
	if cN == 0 {
		goto aA
	}
	aX = ar
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	I = aX
	J = G
	K = H
e:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
	a0 = I
	a1 = J
	a2 = K
aG:
	cU = m.G1
	if cU == 0 {
		goto aH
	}
	as = a0
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(X == 2) != 0 {
		goto aJ
	}
aK:
	cZ = m.G1
	if cZ == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c9 = m.G1
	if c9 == 1 {
		l = ao
		n = W
		o = i
		p = 2
		goto a
	}
	ax = a3
	goto A
ao:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 20
	ct = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	f = cu
	D = cv
	E = cy
	aR = cw
	aS = cx
	goto ap
f:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = aw
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = au
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 20
	a3 = 0
	goto h
aq:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	X = cF
	goto ar
as:
	cH = m.G0
	aT = cH - 16
	m.G0 = aT
	j = base.B2i32(f == 0)
	F = aT
	goto at
au:
	if j != 0 {
		I = D
		J = E
		K = j
		goto e
	}
	if f&3 != 0 {
		I = D
		J = E
		K = j
		goto e
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if cJ&31 != 12 {
		I = D
		J = E
		K = j
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aV = aU & -2
	ap = aV
	G = aU
	H = aV
	goto av
aw:
	Y = ap
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 19477072 {
		aX = Y
		goto aB
	}
	aq = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aq != 0 {
		Y = aq
		goto aM
	}
	ar = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4999(m, H, 19477072)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		at = ar
		au = G
		av = H
		aw = 0
		goto f
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aY = f + 20
	if G&1 == 0 {
		goto aN
	}
	Z = aY
aO:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z+28))))
	if cQ&14336 == 6144 {
		a0 = Z
		a1 = G
		a2 = H
		goto aG
	}
	m.G0 = F + 16
	a3 = Z
	goto h
aN:
	cP = *(*int32)(unsafe.Add(a, uint32(aY)))
	Z = cP
	goto aO
aD:
	m.StepsLeft = b - 1
	Fn5000(m, f, 16877973)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cS = m.G1
	if cS == aZ {
		at = I
		au = J
		av = K
		aw = aZ
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cV = *(*int32)(unsafe.Add(a, _consts[3]))
	m.StepsLeft = b - 1
	cW = Fn7494(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F))) = cW
	as = cV
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn4959(m, as, 16996858, F)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		at = as
		au = a1
		av = a2
		aw = 2
		goto f
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dV = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dW
	N = c + 24
	k = c + 16
	O = c + 8
	goto C
D:
	m.StepsLeft = b - 1
	Fn10246(m, N, k, O)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		l = N
		n = k
		o = O
		p = 3
		goto a
	}
	goto E
F:
	dX = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = dX
	goto G
H:
	m.StepsLeft = b - 1
	df = Fn10303(m, c)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		l = N
		n = k
		o = O
		p = 4
		goto a
	}
	ay = df
	goto I
J:
	di = m.G1
	if di == 2 {
		goto aP
	}
	aa = ay
aQ:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto aR
	}
	a4 = 0
aS:
	if base.B2i32(dp == 0)|base.B2i32(a4 == 0) != 0 {
		goto aT
	}
	a6 = aa
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dK = m.G1
	if dK == 1 {
		l = ay
		n = k
		o = O
		p = 5
		goto a
	}
	a9 = a8
	goto K
aP:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aa = do
	goto aQ
aW:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a7
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aa
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + a7
	a8 = 0
	goto i
aR:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a4 = dw
	goto aS
aT:
	a5 = 1
	m.StepsLeft = b - 1
	dx = Fn7556(m, aa, a5)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == a5 {
		goto aW
	}
	a6 = dx
	goto aU
aV:
	a8 = a6
	goto i
L:
	m.G0 = c + 32
	m.StepsLeft = b
	return ba
}
func Fn10663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aH, aI, aJ, aK, aL, p, aM, aN, aO, aP, aQ, c, D, g, ag int32
	var ah, aR, aS, aT, aU, aV, aW, aX, k, aY, aZ, ai, E, F, a0, a1 int32
	var G, a2, aj, a3, a4, l, a5, ak, f, a6, a7, al, am, an, ao, d int32
	var n, a8, h, Y, o, H, a9, ap, ba, aq, bb, bc, I, bd, be, bf int32
	var ar, as, at, au, av, bg, J, aw, K, Z, bh, bi, L, bj, ax, aa int32
	var bk, bl, bm, bn, bo, q, bp, bq, br, bs, bt, i, j, r, ay, az int32
	var bu, bv, bw, bx, by, bz, bA, s, bB, bC, aA, bD, e, N, bE, aB int32
	var bF, O, bG, aC, bH, bI, aD, bJ, bK, bL, t, u, bM, bN, aE, bO int32
	var ab, bP, P, bQ, bR, bS, ac, ad, ae, bT, aF, af, aG, bU, bV, bW int32
	var Q, R, S, T, bX, bY, bZ, b0, b1, b2, v, b3, b4, b5, b6, b7 int32
	var U, V, w, W, b8, b9, ca, x, y, z, A, B, cb, cc, cd, ce int32
	var cf, cg, C, ch, ci, cj int32
	X = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	c = l0
	D = l1
	g = l2
	ag = X
	ah = X
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	k = X
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	E = ag
	F = ah
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	G = D
l:
	a2 = m.G1
	aj = 0
	if base.B2i32(a2 == aj)|base.B2i32(k == aj) != 0 {
		goto m
	}
	l = G
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	f = l
p:
	a6 = m.G1
	if a6 == 0 {
		goto q
	}
	ao = E
r:
	d = f
	n = ao
c:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	o = g
	H = n
t:
	a9 = m.G1
	if H != 0 {
		goto u
	}
	ap = 1
v:
	if ap != 0 {
		goto w
	}
x:
	bc = m.G1
	if bc != 0 {
		goto y
	}
	I = F + 15
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	ar = c
B:
	as = ar
	at = d
	au = o
	av = I
C:
	bg = m.G1
	if bg == 0 {
		goto D
	}
	J = as
	aw = at
	K = au
	Z = av
E:
	bh = m.G1
	if bh == 0 {
		goto F
	}
	L = aw
G:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	b7 = m.G1
	if b7 == 0 {
		goto J
	}
	U = J
	V = L
	w = K
	W = Z
d:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	aN = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = aM
	D = aQ
	g = aN
	ag = aO
	ah = aP
	goto f
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = B
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = x
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = F
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	m.StepsLeft = b
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	k = aX
	goto h
i:
	aZ = m.G0
	ai = aZ - 16
	m.G0 = ai
	E = base.B2i32(D != 18)
	F = ai
	goto j
k:
	if E != 0 {
		f = D
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	G = a1
	goto l
m:
	m.StepsLeft = b - 1
	a3 = Fn10547(m, G, c, 10)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		x = c
		y = G
		z = g
		A = E
		B = 0
		goto a
	}
	l = a3
	goto n
o:
	ak = base.B2i32(l != 10)
	if l != 10 {
		d = l
		n = ak
		goto c
	}
	as = c
	at = l
	au = g
	av = ak
	goto C
q:
	a7 = base.B2i32(f == 0)
	if f == 0 {
		d = f
		n = a7
		goto c
	}
	al = f & 3
	if al != 0 {
		d = f
		n = al
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	an = base.B2i32(am&1 == 0)
	if am&1 == 0 {
		J = c
		aw = f
		K = g
		Z = an
		goto E
	}
	ao = an
	goto r
s:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		U = c
		V = d
		w = h
		W = n
		goto d
	}
	if h&3 != 0 {
		U = c
		V = d
		w = h
		W = n
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if Y&2048 != 0 {
		U = c
		V = d
		w = h
		W = Y
		goto d
	}
	o = h
	H = base.B2i32(Y&16415 != 16389)
	goto t
u:
	ap = a9
	goto v
w:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(k == 1) != 0 {
		goto N
	}
O:
	goto x
N:
	m.StepsLeft = b - 1
	Fn9432(m, o)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bb = m.G1
	if bb == aq {
		x = c
		y = d
		z = o
		A = H
		B = aq
		goto a
	}
	goto O
y:
	I = H
	goto z
A:
	m.StepsLeft = b - 1
	be = Fn10566(m, o, c, d, I)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		x = c
		y = d
		z = o
		A = I
		B = 2
		goto a
	}
	ar = be
	goto B
D:
	m.G0 = F + 16
	m.StepsLeft = b
	return 0
F:
	bi = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = bi
	goto G
H:
	ax = 2
	aa = 0
	bk = m.G1
	if bk == ax {
		goto P
	}
	i = L
	j = J
	r = ax
	ay = aa
	az = aa
Q:
	bu = m.G1
	if bu == 2 {
		goto R
	}
	s = aa
S:
	bB = m.G1
	if bB == 0 {
		goto T
	}
	e = ay
	N = az
U:
	bE = m.G1
	if bE == 0 {
		goto V
	}
	O = N
W:
	bG = m.G1
	aC = 0
	if base.B2i32(bG == aC)|base.B2i32(s == aC) != 0 {
		goto X
	}
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	aD = O
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	t = j
	u = aD
ac:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(s == 1) != 0 {
		goto ad
	}
	ab = i
ae:
	bP = m.G1
	if bP == 0 {
		goto af
	}
	P = ab
ag:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto ah
	}
ai:
	bS = m.G1
	if bS == 0 {
		goto aj
	}
	ac = P
	ad = t
	ae = u
ak:
	bT = m.G1
	if bT == 0 {
		goto al
	}
	af = ac
	aG = ad
am:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(s == 3) != 0 {
		goto an
	}
ao:
	bW = m.G1
	if bW == 0 {
		goto ap
	}
aq:
	b6 = m.G1
	if b6 == 1 {
		x = J
		y = L
		z = K
		A = Z
		B = 3
		goto a
	}
	goto I
P:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	br = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	i = bp
	j = bt
	r = bq
	ay = br
	az = bs
	goto Q
b:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = S
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	goto aq
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	s = bA
	goto S
T:
	bC = m.G0
	aA = bC - 48
	m.G0 = aA
	m.StepsLeft = b - 1
	bD = Fn9878(m, j)
	a = m.M
	b = m.StepsLeft
	e = aA
	N = bD
	goto U
V:
	if N != 0 {
		aD = N
		goto aa
	}
	aB = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	bF = Fn9877(m, j)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		ac = i
		ad = j
		ae = aB
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	O = aB
	goto W
X:
	m.StepsLeft = b - 1
	Fn8297(m, O, r, 16821268, e)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		Q = i
		R = j
		S = O
		T = 0
		goto b
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bK = *(*int32)(unsafe.Add(a, _consts[84]))
	m.StepsLeft = b - 1
	bL = Fn9847(m, j)
	a = m.M
	b = m.StepsLeft
	t = bL
	u = bK
	goto ac
ad:
	m.StepsLeft = b - 1
	bN = Fn10460(m, i)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bO = m.G1
	if bO == aE {
		Q = i
		R = t
		S = u
		T = aE
		goto b
	}
	ab = bN
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	P = e + 32
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn8297(m, u, r, 16977128, P)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		Q = P
		R = t
		S = u
		T = 2
		goto b
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	m.StepsLeft = b - 1
	aF = Fn9847(m, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aF
	af = e + 16
	aG = aF
	goto am
an:
	m.StepsLeft = b - 1
	Fn8297(m, ae, r, 16821122, af)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		Q = af
		R = aG
		S = ae
		T = 3
		goto b
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn5100(m, w)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		x = U
		y = V
		z = w
		A = W
		B = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aD, aE, aF, aG, aH, c, aI, aJ, aK, aL, aM, aN, aO, aP, f int32
	var n, i, I, V, J, W, X, aQ, aR, aS, aT, aU, aV, aW, o, aX int32
	var Y, Z, g, K, j, aY, aa, aZ, a0, p, a1, L, a2, ab, a3, q int32
	var a4, ac, ad, a5, t, h, r, a6, u, a7, s, a8, a9, ba, bb, bc int32
	var v, bd, be, bf, bg, w, ae, af, ag, bh, bi, bj, bk, bl, bm, bn int32
	var ah, bo, bp, N, ai, aj, ak, al, am, bq, x, br, an, y, ao, z int32
	var bs, ap, bt, aq, ar, as, at, au, bu, O, P, bv, av, Q, bw, bx int32
	var by, bz, bA, bB, bC, bD, A, bE, bF, bG, aw, bH, R, bI, bJ, bK int32
	var S, bL, bM, T, bN, ax, bO, bP, B, bQ, bR, d, bS, ay, bT, bU int32
	var U, bV, az, bW, aA, aB, bX, aC, k, bY, C, D, E, F, G, H int32
	var bZ, b0, b1, b2, b3, b4, e, b5, b6, b7 int32
	l = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	f = l0
	n = l1
	i = l2
	I = l3
	V = l
	J = l
	W = l
	X = l
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	o = l
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	g = V
	K = W
	j = X
m:
	aY = m.G1
	aa = 0
	if base.B2i32(aY == aa)|base.B2i32(o == aa) != 0 {
		goto n
	}
	p = K
o:
	a1 = m.G1
	if a1 != 0 {
		goto p
	}
	L = base.B2i32(p == 0)
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	q = L
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	t = i
	h = g
	r = p
u:
	a6 = m.G1
	if a6 == 0 {
		goto v
	}
	u = t
w:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
y:
	R = u
z:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(o == 2) != 0 {
		goto A
	}
	S = R
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	T = f
D:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(o == 3) != 0 {
		goto E
	}
	B = h
F:
	bQ = m.G1
	if bQ == 0 {
		goto G
	}
	aA = B
	aB = r
H:
	bX = m.G1
	if bX != 0 {
		goto I
	}
	aC = aB
J:
	k = aC
a:
	bY = m.G1
	if bY == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 32
	aH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aI
	n = aP
	i = aJ
	I = aK
	V = aL
	J = aM
	W = aN
	X = aO
	goto i
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = H
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = j
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 32
	m.StepsLeft = b
	return 0
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	o = aW
	goto k
l:
	Y = m.G0
	Z = Y - 16
	m.G0 = Z
	g = 0
	K = Y
	j = Z
	goto m
n:
	m.StepsLeft = b - 1
	aZ = Fn10728(m, f, n, i)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		C = f
		D = i
		E = g
		F = J
		G = K
		H = 0
		goto b
	}
	p = aZ
	goto o
p:
	L = J
	goto q
r:
	if L != 0 {
		k = g
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ab == 0 {
		k = g
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	q = a3&15 - 7
	goto s
t:
	switch q {
	case 0:
		k = g
		goto a
	default:
		aA = g
		aB = p
		goto H
	case 4:
	}
	ac = j + 12
	if i != 0 {
		goto L
	}
	ad = ac
M:
	a5 = *(*int32)(unsafe.Add(a, _consts[39]))
	t = a5
	h = ad
	r = ac
	goto u
L:
	ad = i
	goto M
v:
	if t != 0 {
		R = t
		goto z
	}
	u = j + 8
	goto w
x:
	s = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	w = u
	ae = s
	af = s
	ag = s
O:
	bh = m.G1
	if bh == 2 {
		goto P
	}
	ah = s
Q:
	bo = m.G1
	if bo == 0 {
		goto R
	}
	an = s
	y = ae
	ao = af
	z = ag
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	P = ao
U:
	bv = m.G1
	av = 0
	if base.B2i32(bv == av)|base.B2i32(ah == av) != 0 {
		goto V
	}
c:
	bx = m.G1
	if bx == 0 {
		goto W
	}
d:
	aw = 1
	bH = m.G1
	if bH == aw {
		C = f
		D = u
		E = h
		F = q
		G = r
		H = aw
		goto b
	}
	goto y
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = bd
	ae = bg
	af = be
	ag = bf
	goto O
X:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	goto d
P:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ah = bn
	goto Q
R:
	bp = m.G0
	N = bp - 16
	m.G0 = N
	ai = *(*int32)(unsafe.Add(a, _consts[50]))
	aj = *(*int32)(unsafe.Add(a, _consts[39]))
	if aj != 0 {
		x = aj
		goto e
	}
	m.StepsLeft = b - 1
	ak = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if am == al {
		x = al
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(am+12)))
	x = bq
e:
	br = *(*int32)(unsafe.Add(a, uint32(ai+44)))
	an = base.B2i32(x != br)
	y = N
	ao = x
	z = ai
	goto S
T:
	if an == 0 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, _consts[39]))
	if ar != 0 {
		O = ar
		goto f
	}
	m.StepsLeft = b - 1
	as = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = as
	at = 0
	au = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if au == at {
		O = at
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(au+12)))
	O = bu
f:
	P = O
	goto U
Y:
	ap = z + 48
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bt + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	goto c
V:
	Q = 0
	m.StepsLeft = b - 1
	Fn11339(m, P, z, Q, Q, w)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto X
	}
	goto c
W:
	m.G0 = y + 16
	goto d
A:
	m.StepsLeft = b - 1
	bJ = Fn10860(m, f, n, I, h)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = f
		D = R
		E = h
		F = q
		G = r
		H = 2
		goto b
	}
	S = bJ
	goto B
C:
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	T = bM
	goto D
E:
	ax = 1
	m.StepsLeft = b - 1
	bO = Fn10858(m, T, n, S, ax)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == ax {
		C = T
		D = S
		E = h
		F = q
		G = r
		H = 3
		goto b
	}
	B = bO
	goto F
G:
	bR = *(*int32)(unsafe.Add(a, _consts[39]))
	if bR != 0 {
		k = B
		goto a
	}
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	bS = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if bS != ay {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d+188)))
	bU = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bT != bU {
		goto g
	}
	m.StepsLeft = b - 1
	Fn9966(m, d, ay)
	a = m.M
	b = m.StepsLeft
g:
	U = d + 48
	bV = *(*int32)(unsafe.Add(a, uint32(U)))
	az = bV - 1
	*(*int32)(unsafe.Add(a, uint32(U))) = az
	*(*int32)(unsafe.Add(a, uint32(j+8))) = az
	bW = *(*int32)(unsafe.Add(a, uint32(U)))
	if bW == 0 {
		goto Z
	}
aa:
	k = B
	goto a
Z:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn9948(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto aa
I:
	aC = aA
	goto J
K:
	m.G0 = j + 16
	m.StepsLeft = b
	return k
}
func Fn10872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, X, Y, Z, aa, ab, ac, ad, A, ae, af, s, l, ag, ah, B int32
	var C, n, h, D, E, ai, t, u, aj, ak, v, al, F, o, G, w int32
	var am, an, x, p, ao, H, ap, I, aq, y, ar, J, f, j, as, K int32
	var at, au, q, av, L, aw, ax, e, g, N, ay, k, O, i, az, P int32
	var d, aA, Q, R, aB, aC, aD, aE, aF, S, aG, aH, z, r, aI, aJ int32
	var aK, aL, aM, aN, aO, T, aP, aQ, U, aR, V, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, W, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	c = 0
	X = m.G1
	if X == 2 {
		goto i
	}
	A = c
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
l:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(A == Q) != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	m.StepsLeft = b
	return 0
i:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	A = ad
	goto j
k:
	af = m.G0
	s = af - 16
	m.G0 = s
	l = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	B = ag + ah<<2
	C = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if uint32(B) <= uint32(C) {
		d = c
		goto a
	}
	n = C
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(n+16)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if D&128 == 0 {
		goto r
	}
	E = n + 28
	if uint32(E) < uint32(B) {
		n = E
		goto q
	}
	d = c
a:
	m.G0 = s + 16
	m.StepsLeft = b
	return d
r:
	ai = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ai != l0 {
		d = c
		goto a
	}
	if D&2 == 0 {
		goto s
	}
	F = h
t:
	o = *(*int32)(unsafe.Add(a, uint32(F-8)))
	if o == 0 {
		d = c
		goto a
	}
	if o&3 != 0 {
		d = c
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if G&31 != 26 {
		d = c
		goto a
	}
	switch int32(uint32(G)>>12)&31 - 1 {
	case 0:
	case 1:
		goto u
	default:
		d = c
		goto a
	}
f:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if an&2 == 0 {
		goto v
	}
	J = h
w:
	f = 0
	j = *(*int32)(unsafe.Add(a, uint32(J-8)))
	if j == f {
		e = f
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	switch int32(uint32(as)>>12)&31 - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		e = f
	case 5:
		goto z
	}
b:
	g = e
d:
	if g == 0 {
		goto l
	}
	N = g + 8
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if ay&32 == 0 {
		i = N
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	i = k + 4
c:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 == az {
		goto A
	}
	P = 0
B:
	d = P
	goto a
s:
	t = h
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(t-8)))
	if u == 0 {
		goto h
	}
	if u&3 != 0 {
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if aj&127007 == 4122 {
		goto f
	}
h:
	ak = *(*int32)(unsafe.Add(a, uint32(t-4)))
	v = ak & -4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if al&2 == 0 {
		t = v
		goto C
	}
	F = v
	goto t
u:
	w = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if w == 0 {
		d = c
		goto a
	}
	if w&3 != 0 {
		d = c
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if am&127007 != 4122 {
		d = c
		goto a
	}
	goto f
v:
	x = h
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(x-8)))
	if p == 0 {
		goto e
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	switch int32(uint32(ao)>>12)&31 - 1 {
	case 0:
		e = p
		goto b
	default:
	case 5:
		goto E
	}
e:
	aq = *(*int32)(unsafe.Add(a, uint32(x-4)))
	y = aq & -4
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ar&2 == 0 {
		x = y
		goto D
	}
	J = y
	goto w
E:
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if ap&15 != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if I != 0 {
		e = I
		goto b
	}
	goto e
y:
	q = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if q == 0 {
		e = f
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	switch int32(uint32(av)>>12)&31 - 1 {
	case 0:
		goto F
	default:
		e = f
		goto b
	case 5:
		goto G
	}
x:
	g = j
	goto d
z:
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if at&15 != 0 {
		e = f
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(K+12)))
	g = au
	goto d
F:
	e = q
	goto b
G:
	L = *(*int32)(unsafe.Add(a, uint32(q+8)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aw&15 != 0 {
		e = f
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(L+12)))
	g = ax
	goto d
g:
	switch k {
	case 0:
		i = 20116356
		goto c
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if k&1 != 0 {
		goto J
	}
	O = 20117852
K:
	i = O
	goto c
I:
	i = 20116352
	goto c
H:
	i = 20116348
	goto c
J:
	O = 20116284
	goto K
A:
	P = g
	goto B
m:
	R = 0
	aB = m.G1
	if aB == 2 {
		goto L
	}
	z = 16883234
	r = R
M:
	aI = m.G1
	if aI == 2 {
		goto N
	}
	T = R
O:
	aP = m.G1
	if aP == 0 {
		goto P
	}
Q:
	aR = m.G1
	V = 0
	if base.B2i32(aR == V)|base.B2i32(T == V) != 0 {
		goto R
	}
S:
	aT = m.G1
	if aT == 0 {
		goto T
	}
U:
	a3 = m.G1
	if a3 == 1 {
		goto p
	}
	goto n
L:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 8
	aF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(S)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	z = aG
	r = aH
	goto M
V:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(W))) = z
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = r
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	goto U
N:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	T = aO
	goto O
P:
	aQ = m.G0
	U = aQ - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = r
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4987(m, z, r)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto V
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4990(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10877(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, at, au, av, aw, ax, h, ay, az, aA, aB, i, v, D, E, aC int32
	var aD, aE, aF, aG, aH, aI, w, aJ, aK, F, G, aL, H, I, J, x int32
	var b, f, aM, d, aN, g, y, K, L, aO, N, aP, O, P, Q, aQ int32
	var R, S, aR, T, U, aS, j, z, aT, V, aU, aV, A, aW, W, B int32
	var k, aX, aY, X, Y, Z, l, n, aZ, a0, aa, ab, ac, a1, ad, ae int32
	var o, p, q, a2, a3, a4, a5, a6, a7, a8, af, a9, ba, C, r, bb int32
	var bc, bd, be, bf, bg, bh, ag, bi, bj, ah, bk, ai, bl, bm, bn, bo int32
	var bp, bq, br, bs, aj, bt, bu, bv, ak, bw, bx, al, s, by, bz, bA int32
	var am, an, ao, e, bB, ap, aq, ar, as, bC, bD, bE, bF, bG, bH, t int32
	var bI, bJ, bK int32
	u = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	i = l0
	v = l1
	D = u
	E = u
f:
	aC = m.G1
	if aC == 2 {
		goto g
	}
	w = u
h:
	aJ = m.G1
	if aJ == 0 {
		goto i
	}
	x = v
	b = D
	f = E
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	j = i
	z = x
l:
	aT = m.G1
	V = 0
	if base.B2i32(aT == V)|base.B2i32(w == V) != 0 {
		goto m
	}
	A = b
n:
	aW = m.G1
	if aW == 0 {
		e = A
		goto a
	}
	W = j
	B = z
	k = A
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	Z = W
	l = B
	n = k
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	o = Z
	p = l
	q = n
b:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
t:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	al = p
	s = q
x:
	by = m.G1
	if by == 0 {
		goto y
	}
	ao = s
z:
	e = ao
a:
	bB = m.G1
	if bB == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 16
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = ay
	v = aB
	D = az
	E = aA
	goto f
c:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = as
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = f
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	m.StepsLeft = c
	return 0
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	w = aI
	goto h
i:
	aK = m.G0
	F = aK - 16
	m.G0 = F
	G = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	H = 15
	I = i + aL&H
	J = int32(uint32(I*-862048943)>>(uint(H)%32)) | I*1520566272 ^ i
	x = G
	b = int32(uint32(J*461845907)>>21) | J*967612416
	f = F
	goto j
k:
	d = x
d:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	g = aN & 15
	switch g {
	case 0:
		al = d
		s = b
		goto x
	case 1:
		goto B
	case 2, 3:
		goto C
	case 4:
	case 5, 7, 8:
		e = b
		goto a
	case 6:
		goto D
	case 9:
		Z = g
		l = d
		n = b
		goto q
	case 10:
		W = g
		B = d
		k = b
		goto o
	case 11:
		goto E
	default:
		o = g
		p = d
		q = b
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d+8)))
	j = aS
	z = d
	goto l
C:
	aR = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = b + aR
	U = int32(uint32(T*-862048943)>>15) | T*1520566272 ^ b
	e = int32(uint32(U*461845907)>>21) | U*967612416
	goto a
B:
	aP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	O = b + aP
	P = int32(uint32(O*-862048943)>>15) | O*1520566272 ^ b
	Q = int32(uint32(P*461845907)>>21) | P*967612416
	aQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = Q + aQ
	S = int32(uint32(R*-862048943)>>15) | R*1520566272 ^ Q
	e = int32(uint32(S*461845907)>>21) | S*967612416
	goto a
F:
	e = b
	goto a
D:
	L = 8
	aO = *(*int32)(unsafe.Add(a, uint32(d+L)))
	N = *(*int32)(unsafe.Add(a, uint32(aO+L)))
	if N != 0 {
		d = N
		goto d
	}
	goto F
E:
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if y == 0 {
		o = g
		p = y
		q = b
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if K != 0 {
		d = K
		goto d
	}
	e = b
	goto a
m:
	m.StepsLeft = c - 1
	aU = Fn7990(m, b, j)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		ap = j
		aq = z
		ar = b
		as = 0
		goto c
	}
	A = aU
	goto n
p:
	aY = *(*int32)(unsafe.Add(a, uint32(B+32)))
	X = k + aY
	Y = int32(uint32(X*-862048943)>>15) | X*1520566272 ^ k
	e = int32(uint32(Y*461845907)>>21) | Y*967612416
	goto a
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	aa = n + a0
	ab = int32(uint32(aa*-862048943)>>15) | aa*1520566272 ^ n
	ac = int32(uint32(ab*461845907)>>21) | ab*967612416
	a1 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	ad = ac + a1
	ae = int32(uint32(ad*-862048943)>>15) | ad*1520566272 ^ ac
	e = int32(uint32(ae*461845907)>>21) | ae*967612416
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	goto t
u:
	a4 = m.G1
	if a4 == 2 {
		goto G
	}
	C = 16970135
	r = f
H:
	bb = m.G1
	if bb == 2 {
		goto I
	}
	ag = 0
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
L:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(ag == ai) != 0 {
		goto M
	}
N:
	bm = m.G1
	if bm == 0 {
		goto O
	}
P:
	ak = 1
	bw = m.G1
	if bw == ak {
		ap = o
		aq = p
		ar = q
		as = ak
		goto c
	}
	goto v
G:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	ba = *(*int32)(unsafe.Add(a, uint32(af)+4))
	C = a9
	r = ba
	goto H
Q:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = r
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	goto P
I:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ag = bh
	goto J
K:
	bj = m.G0
	ah = bj - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = r
	goto L
M:
	m.StepsLeft = c - 1
	Fn4987(m, C, r)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto Q
	}
	goto N
O:
	m.StepsLeft = c - 1
	Fn4990(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bz = *(*int32)(unsafe.Add(a, uint32(al+8)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	am = s + bA
	an = int32(uint32(am*-862048943)>>15) | am*1520566272 ^ s
	ao = int32(uint32(an*461845907)>>21) | an*967612416
	goto z
A:
	m.G0 = f + 16
	m.StepsLeft = c
	return e
}
func Fn11267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, O, P, Q, R, S, b, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, g, x, c, h, y, z, A, B, C int32
	var D, E, F, G, H, I, J, aj, ak, al, am, an, ao, ap, K, aq int32
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, aF, L, aG, aH int32
	var N, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	e = 0
	O = m.G1
	if O == 2 {
		goto a
	}
	g = l0
	x = l1
	c = l2
	h = l3
	y = e
	z = e
	A = e
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
	I = e
	J = e
b:
	aj = m.G1
	if aj == 2 {
		goto c
	}
	K = e
d:
	aq = m.G1
	if aq == 0 {
		goto e
	}
	i = x
	j = c
	k = y
	l = z
	n = A
	o = B
	p = C
	q = D
	r = E
	s = F
	t = G
	u = H
	v = I
	w = J
f:
	aF = m.G1
	L = 0
	if base.B2i32(aF == L)|base.B2i32(K == L) != 0 {
		goto g
	}
	N = g
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R + -64
	S = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g = T
	x = U
	c = V
	h = W
	y = ai
	z = X
	A = Y
	B = Z
	C = aa
	D = ab
	E = ac
	F = ad
	G = ae
	H = af
	I = ag
	J = ah
	goto b
j:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = 0
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = k
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - -64
	m.StepsLeft = f
	return 0
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	K = ap
	goto d
e:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = *(*int32)(unsafe.Add(a, uint32(c+8)))
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ax = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+28)))
	az = *(*int32)(unsafe.Add(a, uint32(c+32)))
	aA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aB = *(*int32)(unsafe.Add(a, uint32(c+40)))
	aC = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aD = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aE = *(*int32)(unsafe.Add(a, uint32(c+52)))
	i = ar
	j = aE
	k = aD
	l = as
	n = at
	o = au
	p = av
	q = aw
	r = ax
	s = ay
	t = az
	u = aA
	v = aB
	w = aC
	goto f
g:
	m.StepsLeft = f - 1
	aG = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, i, l, n, o, p, q, r, s, t, u, v, w, k, j)
	a = m.M
	f = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto j
	}
	N = aG
	goto h
i:
	m.StepsLeft = f
	return N
}
func Fn11405(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, au, av, aw, ax, ay, X, az, aA, J, K, aB, aC, aD, aE, aF int32
	var aG, aH, d, aI, Y, aJ, aK, j, aL, aM, aN, L, N, z, aO, O int32
	var aP, aQ, aR, aS, aT, o, aU, aV, aW, aX, aY, h, A, B, Z, P int32
	var aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, i, a8, aa, a9, ba, l int32
	var bb, ab, bc, bd, be, bf, C, bg, bh, bi, Q, bj, ac, bk, p, q int32
	var r, s, bl, bm, bn, bo, bp, bq, t, br, bs, bt, ad, bu, bv, bw int32
	var u, bx, by, bz, v, bA, ae, bB, bC, bD, w, bE, bF, bG, x, bH int32
	var af, bI, bJ, bK, n, bL, bM, bN, D, bO, bP, bQ, bR, bS, bT, R int32
	var bU, bV, bW, S, T, E, bX, bY, bZ, b0, b1, b2, b3, U, b4, ag int32
	var b5, b6, F, b7, ah, b8, b9, ai, aj, ca, cb, cc, cd, ce, cf, V int32
	var cg, ch, ci, ak, cj, G, ck, cl, al, cm, cn, co, cp, cq, cr, cs int32
	var c, ct, cu, cv, cw, cx, cy, cz, W, cA, am, cB, cC, cD, y, an int32
	var H, ao, cE, ap, cF, cG, cH, aq, cI, cJ, ar, cK, cL, cM, cN, cO int32
	var as, cP, cQ, cR, cS, cT, cU, e, f, g, cV, cW, cX, cY, cZ, c0 int32
	var at, c1, c2, c3 int32
	I = 0
	au = m.G1
	if au == 2 {
		goto i
	}
	J = I
	K = I
j:
	aB = m.G1
	if aB == 2 {
		goto k
	}
	d = I
l:
	aI = m.G1
	Y = 0
	if base.B2i32(aI == Y)|base.B2i32(d == Y) != 0 {
		goto m
	}
	j = J
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	N = j
	z = K
p:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	u = N
t:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	v = z
v:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	w = u
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
	x = v
B:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(d == 5) != 0 {
		goto C
	}
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	n = w
F:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 6) != 0 {
		goto G
	}
	D = x
H:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 7) != 0 {
		goto I
	}
	G = n
J:
	ck = m.G1
	if ck == 0 {
		goto K
	}
L:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 8) != 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 8
	ay = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	aA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	J = az
	K = aA
	goto j
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = g
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(at))) = e
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = f
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	m.StepsLeft = b
	return
k:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	d = aH
	goto l
m:
	m.StepsLeft = b - 1
	aJ = Fn9860(m, 16794038, 7)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		e = J
		f = K
		g = 0
		goto a
	}
	j = aJ
	goto n
o:
	aM = base.B2i32(j&1 == 0)
	if j&1 == 0 {
		goto O
	}
	L = j<<8 | 14
P:
	*(*int32)(unsafe.Add(a, _consts[85])) = L
	N = L
	z = aM
	goto p
O:
	m.StepsLeft = b - 1
	aN = Fn9868(m, j)
	a = m.M
	b = m.StepsLeft
	L = aN
	goto P
q:
	O = 0
	aP = m.G1
	if aP == 2 {
		goto Q
	}
	h = 16908653
	A = 5143
	B = 1
	Z = O
	P = O
R:
	aZ = m.G1
	if aZ == 2 {
		goto S
	}
	k = O
T:
	a6 = m.G1
	if a6 == 0 {
		goto U
	}
	i = Z
V:
	a8 = m.G1
	aa = 0
	if base.B2i32(a8 == aa)|base.B2i32(k == aa) != 0 {
		goto W
	}
	l = P
X:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 1) != 0 {
		goto Y
	}
Z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 2) != 0 {
		goto aa
	}
	C = i
ab:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto ac
	}
	Q = h
ad:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 4) != 0 {
		goto ae
	}
d:
	ad = 1
	bu = m.G1
	if bu == ad {
		e = N
		f = z
		g = ad
		goto a
	}
	goto r
Q:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = aU
	A = aY
	B = aV
	Z = aW
	P = aX
	goto R
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = s
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(t))) = p
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = r
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 20
	goto d
S:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto T
U:
	a7 = *(*int32)(unsafe.Add(a, _consts[86]))
	i = a7
	goto V
W:
	m.StepsLeft = b - 1
	a9 = Fn9861(m, h)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		p = h
		q = i
		r = P
		s = 0
		goto b
	}
	l = a9
	goto X
Y:
	m.StepsLeft = b - 1
	Fn10817(m, i, l, A, B, 2)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bc = m.G1
	if bc == ab {
		p = h
		q = i
		r = l
		s = ab
		goto b
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	be = Fn4325(m, i, 0, 10)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		p = h
		q = i
		r = l
		s = 2
		goto b
	}
	C = be
	goto ab
ac:
	m.StepsLeft = b - 1
	bh = Fn9861(m, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		p = h
		q = C
		r = l
		s = 3
		goto b
	}
	Q = bh
	goto ad
ae:
	ac = 1
	m.StepsLeft = b - 1
	Fn10817(m, C, Q, A, B, ac)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ac {
		p = Q
		q = C
		r = l
		s = 4
		goto b
	}
	goto d
s:
	bw = *(*int32)(unsafe.Add(a, _consts[87]))
	u = bw
	goto t
u:
	m.StepsLeft = b - 1
	by = Fn9860(m, 16908653, 14)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		e = u
		f = z
		g = 2
		goto a
	}
	v = by
	goto v
w:
	ae = 1
	m.StepsLeft = b - 1
	Fn4361(m, u, v, 5144, ae)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == ae {
		e = u
		f = v
		g = 3
		goto a
	}
	goto x
y:
	bD = *(*int32)(unsafe.Add(a, _consts[87]))
	w = bD
	goto z
A:
	m.StepsLeft = b - 1
	bF = Fn9860(m, 16908668, 14)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		e = w
		f = v
		g = 4
		goto a
	}
	x = bF
	goto B
C:
	af = 1
	m.StepsLeft = b - 1
	Fn4361(m, w, x, 5145, af)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == af {
		e = w
		f = x
		g = 5
		goto a
	}
	goto D
E:
	bK = *(*int32)(unsafe.Add(a, _consts[58]))
	n = bK
	goto F
G:
	m.StepsLeft = b - 1
	bM = Fn9860(m, 16789195, 10)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		e = n
		f = x
		g = 6
		goto a
	}
	D = bM
	goto H
I:
	bP = m.G1
	if bP == 2 {
		goto af
	}
	S = n
	T = D
	E = n
ag:
	bX = m.G1
	if bX == 2 {
		goto ah
	}
	U = 0
ai:
	b4 = m.G1
	ag = 0
	if base.B2i32(b4 == ag)|base.B2i32(U == ag) != 0 {
		goto aj
	}
	F = E
ak:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(U == 1) != 0 {
		goto al
	}
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		e = n
		f = D
		g = 7
		goto a
	}
	G = ak
	goto J
af:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	bV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = bU
	T = bV
	E = bW
	goto ag
f:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aj
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ai
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 12
	ak = 0
	goto e
ah:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	U = b3
	goto ai
aj:
	m.StepsLeft = b - 1
	b5 = Fn4314(m, S, T, E)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ai = E
		aj = 0
		goto f
	}
	F = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn10974(m, F)
	a = m.M
	b = m.StepsLeft
	ah = 1
	b8 = m.G1
	if b8 == ah {
		ai = F
		aj = ah
		goto f
	}
	goto am
an:
	ak = F
	goto e
K:
	*(*int32)(unsafe.Add(a, _consts[88])) = G
	goto L
M:
	al = 0
	cm = m.G1
	if cm == 2 {
		goto ao
	}
	c = G
ap:
	ct = m.G1
	if ct == 2 {
		goto aq
	}
	W = al
ar:
	cA = m.G1
	if cA != 0 {
		goto as
	}
	am = base.B2i32(c == 0)
at:
	cB = m.G1
	if cB == 0 {
		goto au
	}
av:
	cE = m.G1
	ap = 0
	if base.B2i32(cE == ap)|base.B2i32(W == ap) != 0 {
		goto aw
	}
ax:
	cG = m.G1
	if cG == 0 {
		goto g
	}
c:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(W == 1) != 0 {
		goto ay
	}
az:
	cJ = m.G1
	if cJ == 0 {
		goto aA
	}
g:
	cU = m.G1
	if cU == 1 {
		e = G
		f = D
		g = 8
		goto a
	}
	goto N
ao:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	c = cs
	goto ap
h:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ar
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + as
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = c
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + as
	goto g
aq:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	W = cz
	goto ar
as:
	am = al
	goto at
au:
	if am != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if cC&31 != 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+68))) = -1
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	y = cD
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = y | 131072
	if y != an {
		goto aC
	}
aD:
	goto av
aC:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == H {
		goto aE
	}
	ao = H
aF:
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if y != H {
		y = H
		goto aB
	}
	goto aD
aE:
	ao = an
	goto aF
aw:
	m.StepsLeft = b - 1
	Fn4283(m, c, 4927, -1)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ar = 0
		goto h
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4962(m, c, 2)
	a = m.M
	b = m.StepsLeft
	aq = 1
	cI = m.G1
	if cI == aq {
		ar = aq
		goto h
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11423(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, c, q, Q int32
	var R, j, k, as, at, au, av, aw, ax, ay, l, az, aA, S, f, d int32
	var aB, aC, T, U, E, r, g, aD, s, F, G, aE, V, aF, aG, W int32
	var aH, X, aI, Y, aJ, t, n, o, aK, aL, aM, aN, aO, aP, H, aQ int32
	var aR, aS, u, I, J, aT, aU, aV, aW, aX, aY, aZ, a0, Z, a1, a2 int32
	var aa, a3, a4, a5, a6, a7, a8, a9, K, ba, bb, bc, ab, ac, bd, L int32
	var be, N, bf, bg, bh, ad, O, ae, bi, bj, af, P, bk, bl, bm, ag int32
	var v, bn, p, w, x, y, bo, bp, bq, z, A, B, C, D, br, bs int32
	var bt, bu, bv, bw, h, bx, by, bz int32
	i = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	c = l0
	q = l1
	Q = i
	R = i
	j = i
	k = i
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	l = i
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	f = Q
	d = R
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	E = f
	r = j
	g = k
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	G = E
n:
	aE = m.G1
	V = 0
	if base.B2i32(aE == V)|base.B2i32(l == V) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	W = G
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	t = c
	n = W
	o = r
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	L = t
v:
	be = m.G1
	if be != 0 {
		goto w
	}
	N = base.B2i32(L == 0)
x:
	bf = m.G1
	if bf == 0 {
		goto y
	}
	P = N
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ag = P
B:
	v = ag
c:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	p = v
	w = n
	x = o
	y = g
b:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = am
	q = ar
	Q = an
	R = ao
	j = ap
	k = aq
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 24
	m.StepsLeft = b
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	l = ay
	goto h
i:
	aA = m.G0
	S = aA - 16
	m.G0 = S
	f = base.B2i32(c == 0)
	d = S
	goto j
k:
	if f != 0 {
		p = c
		w = f
		x = j
		y = k
		goto b
	}
	if c&3 != 0 {
		p = c
		w = f
		x = j
		y = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		p = c
		w = f
		x = j
		y = k
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	E = U
	r = U
	g = T
	goto l
m:
	s = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 19482900 {
		W = s
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto G
	}
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	Fn4999(m, r, 19482900)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		z = c
		A = G
		B = r
		C = g
		D = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	X = c + 20
	if g&1 == 0 {
		goto H
	}
	Y = X
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	t = aJ
	n = d + 12
	o = d + 8
	goto t
H:
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aI
	goto I
u:
	aL = m.G1
	if aL == 2 {
		goto J
	}
	u = t
	I = n
	J = o
K:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto L
	}
	Z = 0
M:
	if base.B2i32(aT == 0)|base.B2i32(Z == 0) != 0 {
		goto N
	}
	aa = u
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	bd = m.G1
	if bd == ac {
		z = t
		A = n
		B = o
		C = g
		D = ac
		goto a
	}
	L = ab
	goto v
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	aR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	u = aQ
	I = aR
	J = aS
	goto K
Q:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ab = 0
	goto d
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto M
N:
	m.StepsLeft = b - 1
	a1 = Fn9312(m, u, I, J)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Q
	}
	aa = a1
	goto O
P:
	ab = aa
	goto d
w:
	N = L
	goto x
y:
	if N == 0 {
		goto R
	}
	bh = m.G0
	ad = 16
	O = bh - ad
	m.G0 = O
	m.StepsLeft = b - 1
	ae = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ae
	bi = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	bj = Fn10684(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + ad
	af = base.B2i32(bj != 0)
	if af == 0 {
		v = 2
		goto c
	}
	P = af
	goto z
R:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = bg
	goto c
A:
	m.StepsLeft = b - 1
	bl = Fn10936(m, q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		z = P
		A = n
		B = o
		C = g
		D = 2
		goto a
	}
	ag = bl
	goto B
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
D:
	m.StepsLeft = b - 1
	Fn5000(m, p, 16834372)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		z = p
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ah, ai, aj, ak, al, e, am, an, ao, ap, aq, ar, c, q, Q int32
	var R, j, k, as, at, au, av, aw, ax, ay, l, az, aA, S, f, d int32
	var aB, aC, T, U, E, r, g, aD, s, F, G, aE, V, aF, aG, W int32
	var aH, X, aI, Y, aJ, t, n, o, aK, aL, aM, aN, aO, aP, H, aQ int32
	var aR, aS, u, I, J, aT, aU, aV, aW, aX, aY, aZ, a0, Z, a1, a2 int32
	var aa, a3, a4, a5, a6, a7, a8, a9, K, ba, bb, bc, ab, ac, bd, L int32
	var be, N, bf, bg, bh, ad, O, ae, bi, bj, af, P, bk, bl, bm, ag int32
	var v, bn, p, w, x, y, bo, bp, bq, z, A, B, C, D, br, bs int32
	var bt, bu, bv, bw, h, bx, by, bz int32
	i = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	c = l0
	q = l1
	Q = i
	R = i
	j = i
	k = i
f:
	as = m.G1
	if as == 2 {
		goto g
	}
	l = i
h:
	az = m.G1
	if az == 0 {
		goto i
	}
	f = Q
	d = R
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	E = f
	r = j
	g = k
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	G = E
n:
	aE = m.G1
	V = 0
	if base.B2i32(aE == V)|base.B2i32(l == V) != 0 {
		goto o
	}
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	W = G
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	t = c
	n = W
	o = r
t:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	L = t
v:
	be = m.G1
	if be != 0 {
		goto w
	}
	N = base.B2i32(L == 0)
x:
	bf = m.G1
	if bf == 0 {
		goto y
	}
	P = N
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	ag = P
B:
	v = ag
c:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	p = v
	w = n
	x = o
	y = g
b:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = am
	q = ar
	Q = an
	R = ao
	j = ap
	k = aq
	goto f
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = C
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 24
	m.StepsLeft = b
	return 0
g:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	l = ay
	goto h
i:
	aA = m.G0
	S = aA - 16
	m.G0 = S
	f = base.B2i32(c == 0)
	d = S
	goto j
k:
	if f != 0 {
		p = c
		w = f
		x = j
		y = k
		goto b
	}
	if c&3 != 0 {
		p = c
		w = f
		x = j
		y = k
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&31 != 12 {
		p = c
		w = f
		x = j
		y = k
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	E = U
	r = U
	g = T
	goto l
m:
	s = E
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 19482972 {
		W = s
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if F != 0 {
		s = F
		goto G
	}
	G = F
	goto n
o:
	m.StepsLeft = b - 1
	Fn4999(m, r, 19482972)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		z = c
		A = G
		B = r
		C = g
		D = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	X = c + 20
	if g&1 == 0 {
		goto H
	}
	Y = X
I:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	aJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	t = aJ
	n = d + 12
	o = d + 8
	goto t
H:
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = aI
	goto I
u:
	aL = m.G1
	if aL == 2 {
		goto J
	}
	u = t
	I = n
	J = o
K:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto L
	}
	Z = 0
M:
	if base.B2i32(aT == 0)|base.B2i32(Z == 0) != 0 {
		goto N
	}
	aa = u
O:
	a3 = m.G1
	if a3 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = 1
	bd = m.G1
	if bd == ac {
		z = t
		A = n
		B = o
		C = g
		D = ac
		goto a
	}
	L = ab
	goto v
J:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 12
	aP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	aR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	u = aQ
	I = aR
	J = aS
	goto K
Q:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = u
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	ab = 0
	goto d
L:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto M
N:
	m.StepsLeft = b - 1
	a1 = Fn9312(m, u, I, J)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Q
	}
	aa = a1
	goto O
P:
	ab = aa
	goto d
w:
	N = L
	goto x
y:
	if N == 0 {
		goto R
	}
	bh = m.G0
	ad = 16
	O = bh - ad
	m.G0 = O
	m.StepsLeft = b - 1
	ae = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ae
	bi = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	m.StepsLeft = b - 1
	bj = Fn10684(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + ad
	af = base.B2i32(bj != 0)
	if af == 0 {
		v = 2
		goto c
	}
	P = af
	goto z
R:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = bg
	goto c
A:
	m.StepsLeft = b - 1
	bl = Fn10936(m, q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		z = P
		A = n
		B = o
		C = g
		D = 2
		goto a
	}
	ag = bl
	goto B
C:
	m.G0 = d + 16
	m.StepsLeft = b
	return v
D:
	m.StepsLeft = b - 1
	Fn5000(m, p, 16834281)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		z = p
		A = w
		B = x
		C = y
		D = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, E, F, G, H, I, J, g, K, L, e, h, i, j, k, l int32
	var n, N, o, p, q, O, r, s, P, Q, t, R, S, T, U, u int32
	var V, W, X, v, Y, w, Z, aa, c, ab, x, y, ac, ad, ae, af int32
	var ag, ah, ai, z, aj, ak, al, am, an, ao, ap, A, aq, ar, d, f int32
	var as, B, at, au, av, aw, ax, ay, az, aA, C, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM int32
	_ = at
	D = m.G1
	if D == 2 {
		goto b
	}
	g = 0
c:
	K = m.G1
	if K == 0 {
		goto d
	}
e:
	ab = m.G1
	x = 0
	if base.B2i32(ab == x)|base.B2i32(g == x) != 0 {
		goto f
	}
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	m.StepsLeft = b
	return 0
b:
	E = m.G2
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(E))) = G - 4
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	g = J
	goto c
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	switch L - 2 {
	case 0:
		goto j
	default:
		c = -1
	case 4:
		goto k
	}
a:
	m.StepsLeft = b
	return c
k:
	switch l2 - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+5))))
	v = 63
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	w = 15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	c = X&v | (Y&w<<16 | Z&v<<10) | aa&w<<6 + 65536
	goto a
j:
	if l2 < 0 {
		goto e
	}
	e = 0
	if l2 == e {
		c = e
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[89]))))
	j = h & int32(base.Ui32(int32(255))>>(uint(i)%32))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))))
	if k == 0 {
		goto o
	}
	if l2 == 1 {
		c = e
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	n = l&63 | j<<6
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[89]))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(N+k<<4)+uint32(_consts[90]))))
	if o == 0 {
		goto p
	}
	if l2 == 2 {
		c = e
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	q = p&63 | n<<6
	O = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[89]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(O+o<<4)+uint32(_consts[90]))))
	if r == 0 {
		goto q
	}
	if l2 == 3 {
		c = e
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[89]))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+r<<4)+uint32(_consts[90]))))
	if Q != 0 {
		goto r
	}
	t = s&63 | q<<6
s:
	m.StepsLeft = b
	return t
o:
	m.StepsLeft = b
	return j
p:
	m.StepsLeft = b
	return n
q:
	m.StepsLeft = b
	return q
r:
	t = 0
	goto s
n:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	u = 63
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = b
	return U&u | (V&u<<6 | W&15<<12)
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = b
	return S&63 | T&31<<6
l:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	m.StepsLeft = b
	return R
f:
	y = 0
	ac = m.G1
	if ac == 2 {
		goto t
	}
	z = y
u:
	aj = m.G1
	if aj == 2 {
		goto v
	}
	A = y
w:
	aq = m.G1
	if aq == 0 {
		goto x
	}
	f = z
y:
	as = m.G1
	B = 0
	if base.B2i32(as == B)|base.B2i32(A == B) != 0 {
		goto z
	}
A:
	av = m.G1
	if av == 0 {
		goto B
	}
C:
	aG = m.G1
	if aG == 1 {
		goto i
	}
	goto g
t:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	z = ai
	goto u
D:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	C = 4
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + C
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = f
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF + C
	goto C
v:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	A = ap
	goto w
x:
	ar = m.G0
	d = ar - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 335
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16789062
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16909586
	*(*int32)(unsafe.Add(a, uint32(d))) = 16952671
	f = d
	goto y
z:
	m.StepsLeft = b - 1
	at = Fn12531(m, 20085344, 17012581, f)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto D
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn12384(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab, n int32
	var e, h, i, x, y, j, z, ac, ad, ae, af, ag, ah, ai, A, aj int32
	var u, ak, B, al, C, D, E, k, F, f, G, am, v, an, o, p int32
	var ao, H, ap, aq, q, ar, as, r, at, s, l, I, w, J, au, K int32
	var L, t, av, aw, ax, ay, az, aA, aB, d, aC, aD, aE int32
	var aF, N, O int64
	g = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	n = l0
	e = l1
	h = l2
	i = l3
	x = g
	y = g
	j = g
	z = g
d:
	ac = m.G1
	if ac == 2 {
		goto e
	}
	A = g
f:
	aj = m.G1
	if aj != 0 {
		goto g
	}
	u = base.B2i32(i == 19489840)
h:
	ak = m.G1
	if ak == 0 {
		goto i
	}
	D = u
	E = y
	k = j
j:
	F = D
	f = E
	G = z
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = m.G1
	if am == 0 {
		goto l
	}
	o = F
	p = G
m:
	ao = m.G1
	H = 0
	if base.B2i32(ao == H)|base.B2i32(A == H) != 0 {
		goto n
	}
	q = o
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
q:
	as = m.G1
	if as == 0 {
		t = k
		goto a
	}
	r = k
b:
	at = m.G1
	if at == 0 {
		goto r
	}
	L = r
s:
	t = L
a:
	av = m.G1
	if av == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 32
	T = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = U
	e = ab
	h = V
	i = W
	x = X
	y = Y
	j = Z
	z = aa
	goto d
u:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 32
	m.StepsLeft = b
	return 0
e:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = ai
	goto f
g:
	u = x
	goto h
i:
	if u != 0 {
		r = j
		goto b
	}
	if uint32(e) < 64 {
		r = j
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(i+8))))
	al = base.B2i32(uint32(B) < 2)
	if uint32(B) < 2 {
		r = j
		goto b
	}
	C = 0
	D = al
	E = C
	k = C
	goto j
l:
	if uint32(h) <= uint32(f) {
		t = k
		goto a
	}
	v = n + f
	an = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if e != an {
		o = v
		p = h - f
		goto m
	}
	m.StepsLeft = b
	return v
n:
	m.StepsLeft = b - 1
	ap = Fn11547(m, i, o, p)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		goto u
	}
	q = ap
	goto o
p:
	if q != 0 {
		F = q
		f = q + f
		G = p
		goto k
	}
	goto q
r:
	s = n
	l = h
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(l) < 8 {
		goto w
	}
	I = 8
	aF = *(*int64)(unsafe.Add(a, uint32(s)))
	N = base.I64_extend_i32_u(e)*72340172838076673 ^ aF
	O = -9187201950435737472
	if (N|(72340172838076672-N))&O == O {
		s = s + I
		l = l - I
		goto v
	}
x:
	w = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = w + s
	au = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if e == au {
		t = J
		goto a
	}
	K = w + 1
	if l != K {
		w = K
		goto y
	}
z:
	L = 0
	goto s
w:
	if l == 0 {
		goto z
	}
	goto x
t:
	m.StepsLeft = b
	return t
}
func Fn11928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, a1, p, s, d int32
	var af, ag, G, a2, a3, a4, a5, a6, a7, a8, t, a9, ah, ai, H, c int32
	var ba, aj, bb, ak, bc, bd, j, q, u, v, be, al, I, bf, bg, bh int32
	var bi, bj, w, bk, bl, bm, bn, x, y, J, am, bo, bp, bq, br, bs int32
	var bt, bu, an, bv, ao, e, ap, bw, bx, K, aq, ar, z, by, as, at int32
	var bz, bA, au, L, bB, bC, bD, bE, bF, bG, bH, A, bI, bJ, bK, bL int32
	var bM, av, B, C, D, bN, N, bO, bP, bQ, bR, bS, k, bT, bU, bV int32
	var bW, bX, bY, E, O, P, Q, R, aw, bZ, b0, b1, b2, b3, b4, b5 int32
	var ax, b6, ay, f, az, b7, b8, S, aA, aB, F, b9, aC, ca, cb, aD int32
	var g, cc, cd, ce, cf, cg, ch, ci, cj, l, ck, cl, cm, aE, aF, cn int32
	var T, co, U, h, n, aG, aH, cp, aI, cq, aJ, cr, aK, aL, V, cs int32
	var ct, aM, W, aN, cu, aO, cv, X, Y, aP, cw, cx, aQ, cy, Z, aa int32
	var ab, ac, ad, ae, cz, cA, cB, cC, cD, cE, o, cF, cG, cH int32
	var cI, cJ, cK, cL int64
	r = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	p = l0
	s = l1
	d = l2
	af = r
	ag = r
	G = r
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	t = r
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	H = af
	c = ag
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	j = p
	q = s
	u = H
	v = G
m:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(t == al) != 0 {
		goto n
	}
o:
	bM = m.G1
	if bM == 0 {
		goto p
	}
	B = d
	C = u
	D = v
q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
	T = q
s:
	co = m.G1
	if co == 0 {
		aQ = T
		goto t
	}
	U = j
	h = T
	n = B
	aG = C
	aH = D
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	X = U
	Y = aG
	aP = aH
w:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(t == 2) != 0 {
		goto x
	}
y:
	aQ = h
t:
	cy = m.G1
	if cy == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p = aW
	s = a1
	d = aX
	af = aY
	ag = aZ
	G = a0
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ae
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ad
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	t = a8
	goto i
j:
	ah = m.G0
	ai = ah - 32
	m.G0 = ai
	H = ah
	c = ai
	goto k
l:
	if s != 0 {
		U = p
		h = s
		n = d
		aG = H
		aH = G
		goto u
	}
	aj = p + 28
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = bb + 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	j = bd
	q = ak
	u = c + 24
	v = bc
	goto m
n:
	I = 0
	bf = m.G1
	if bf == 2 {
		goto A
	}
	x = u
	y = j
	J = d
	am = I
B:
	bo = m.G1
	if bo == 2 {
		goto C
	}
	an = I
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	e = am
	ap = I
F:
	bw = m.G1
	if bw == 0 {
		goto G
	}
H:
	by = m.G1
	as = 0
	if base.B2i32(by == as)|base.B2i32(an == as) != 0 {
		goto I
	}
	au = e
J:
	L = au
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
b:
	bL = m.G1
	if bL == 1 {
		Z = j
		aa = q
		ab = d
		ac = u
		ad = v
		ae = 0
		goto a
	}
	goto o
A:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = bk
	y = bn
	J = bl
	am = bm
	goto B
M:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = x
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = e
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 16
	goto b
C:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	an = bu
	goto D
E:
	ao = *(*int32)(unsafe.Add(a, uint32(y)))
	e = ao
	ap = base.B2i32(ao == 0)
	goto F
G:
	if ap != 0 {
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+4)))
	K = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = bx - K
	ar = e + K
	z = (-12 - ar) & 3
	if uint32(aq) < uint32(z) {
		goto c
	}
	if !(uint32(aq-z) < 4) {
		*(*int32)(unsafe.Add(a, uint32(e+8))) = z + K + 4
		L = z + (ar + 12)
		goto K
	}
c:
	goto H
I:
	at = 4
	m.StepsLeft = b - 1
	bz = Fn11465(m, y, at, at)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto M
	}
	au = bz
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = J
	goto b
p:
	cI = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cJ
	if v == 140 {
		goto N
	}
	av = 0
O:
	B = c + 8
	C = c + 16
	D = av
	goto q
N:
	av = 32
	goto O
r:
	N = 0
	bO = m.G1
	if bO == 2 {
		goto P
	}
	E = j
	O = q
	P = D
	Q = C
	R = B
	aw = N
Q:
	bZ = m.G1
	if bZ == 2 {
		goto R
	}
	ax = N
S:
	b6 = m.G1
	if b6 == 0 {
		goto T
	}
	f = aw
	az = N
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
W:
	b9 = m.G1
	aC = 0
	if base.B2i32(b9 == aC)|base.B2i32(ax == aC) != 0 {
		goto X
	}
	aD = f
Y:
	g = aD
Z:
	cc = m.G1
	if cc == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cn = m.G1
	if cn == aF {
		Z = j
		aa = q
		ab = B
		ac = C
		ad = D
		ae = aF
		goto a
	}
	T = aE
	goto s
P:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	bU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = bT
	O = bY
	P = bU
	Q = bV
	R = bW
	aw = bX
	goto Q
ab:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	aE = 0
	goto d
R:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ax = b5
	goto S
T:
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	f = ay
	az = base.B2i32(ay == 0)
	goto U
V:
	if az != 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aA = b8 - S
	aB = f + S
	F = (-12 - aB) & 3
	if uint32(aA) < uint32(F) {
		goto e
	}
	if !(uint32(aA-F) < 24) {
		*(*int32)(unsafe.Add(a, uint32(f+8))) = F + S + 24
		g = F + (aB + 12)
		goto Z
	}
e:
	goto W
X:
	m.StepsLeft = b - 1
	ca = Fn11465(m, E, 24, 4)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ab
	}
	aD = ca
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(P)
	cd = 5
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(cd)
	cK = *(*int64)(unsafe.Add(a, uint32(R)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cL
	aE = g
	goto d
v:
	aI = 8
	cq = *(*int32)(unsafe.Add(a, uint32(n+aI)))
	aJ = 12
	cr = *(*int32)(unsafe.Add(a, uint32(n+aJ)))
	aK = cq + cr
	aL = *(*int32)(unsafe.Add(a, uint32(h+aI)))
	V = h + aJ
	cs = *(*int32)(unsafe.Add(a, uint32(V)))
	if uint32(aL+cs) < uint32(aK) {
		goto ac
	}
ad:
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if ct == 140 {
		goto ae
	}
	aO = V
af:
	cv = *(*int32)(unsafe.Add(a, uint32(U)))
	X = h + 16
	Y = cv
	aP = aO
	goto w
ac:
	*(*int32)(unsafe.Add(a, uint32(V))) = aK - aL
	goto ad
ae:
	aM = h + 2
	W = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	aN = 32
	cu = W&aN + aN | W
	*(*uint16)(unsafe.Add(a, uint32(aM))) = uint16(cu)
	aO = W
	goto af
x:
	m.StepsLeft = b - 1
	Fn11571(m, Y, X, n)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		Z = X
		aa = h
		ab = n
		ac = Y
		ad = aP
		ae = 2
		goto a
	}
	goto y
z:
	m.G0 = c + 32
	m.StepsLeft = b
	return aQ
}
func Fn12174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, q int32
	var r, S, T, F, G, H, I, ap, aq, ar, as, at, au, av, j, aw int32
	var ax, J, c, s, ay, U, az, aA, aB, aC, aD, aE, aF, aG, t, g int32
	var k, l, n, o, p, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var aR, aS, u, K, L, N, O, P, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var V, a1, a2, W, a3, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, bd int32
	var X, Y, be, Q, bf, v, bg, bh, bi, w, bj, bk, bl, Z, bm, bn int32
	var R, bo, bp, bq, br, aa, ab, bs, x, y, z, A, B, C, D, E int32
	var bt, bu, bv, bw, bx, by, e, bz, bA, bB int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	q = l0
	r = l1
	S = l2
	T = f
	F = f
	G = f
	H = f
	I = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	j = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = S
	s = T
h:
	ay = m.G1
	U = 0
	if base.B2i32(ay == U)|base.B2i32(j == U) != 0 {
		goto i
	}
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	t = q
	g = r
	k = s
	l = F
	n = G
	o = H
	p = I
l:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	Q = t
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	v = Q + 2
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	w = v
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	Z = w
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	R = Z
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
B:
	br = m.G1
	if br != 0 {
		goto C
	}
	aa = 0
D:
	ab = aa
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = ah
	r = ao
	S = ai
	T = aj
	F = ak
	G = al
	H = am
	I = an
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto f
g:
	ax = m.G0
	J = ax - 32
	m.G0 = J
	c = J
	s = J + 4
	goto h
i:
	m.StepsLeft = b - 1
	Fn12192(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = q
		y = r
		z = s
		A = F
		B = G
		C = H
		D = I
		E = 0
		goto a
	}
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aG
	g = 6
	k = aB
	l = aC
	n = aD
	o = aE
	p = aF
	goto l
m:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	u = t
	K = k
	L = l
	N = n
	O = o
	P = p
H:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto I
	}
	V = 0
J:
	if base.B2i32(aT == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
	W = u
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	be = m.G1
	if be == Y {
		x = t
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = Y
		goto a
	}
	Q = X
	goto n
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = aN
	K = aO
	L = aP
	N = aQ
	O = aR
	P = aS
	goto H
N:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	X = 0
	goto b
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = a0
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn12152(m, u, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	W = a1
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[91])))
	X = a4
	goto b
o:
	v = Q
	goto p
q:
	switch v {
	case 0:
	case 1:
		Z = v
		goto v
	default:
		goto B
	case 3:
		ab = g
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	w = bi
	goto r
s:
	m.StepsLeft = b - 1
	Fn4959(m, w, 16997538, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		x = w
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	R = bn
	goto x
y:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16862645, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = R
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = g
	goto D
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
}
func Fn12175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, q int32
	var r, S, T, F, G, H, I, ap, aq, ar, as, at, au, av, j, aw int32
	var ax, J, c, s, ay, U, az, aA, aB, aC, aD, aE, aF, aG, t, g int32
	var k, l, n, o, p, aH, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ int32
	var aR, aS, u, K, L, N, O, P, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var V, a1, a2, W, a3, a4, a5, a6, a7, a8, a9, ba, i, bb, bc, bd int32
	var X, Y, be, Q, bf, v, bg, bh, bi, w, bj, bk, bl, Z, bm, bn int32
	var R, bo, bp, bq, br, aa, ab, bs, x, y, z, A, B, C, D, E int32
	var bt, bu, bv, bw, bx, by, e, bz, bA, bB int32
	f = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	q = l0
	r = l1
	S = l2
	T = f
	F = f
	G = f
	H = f
	I = f
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	j = f
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	c = S
	s = T
h:
	ay = m.G1
	U = 0
	if base.B2i32(ay == U)|base.B2i32(j == U) != 0 {
		goto i
	}
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	t = q
	g = r
	k = s
	l = F
	n = G
	o = H
	p = I
l:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto m
	}
	Q = t
n:
	bf = m.G1
	if bf != 0 {
		goto o
	}
	v = Q + 2
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
	w = v
r:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	Z = w
v:
	bm = m.G1
	if bm == 0 {
		goto w
	}
	R = Z
x:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(j == 3) != 0 {
		goto y
	}
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
B:
	br = m.G1
	if br != 0 {
		goto C
	}
	aa = 0
D:
	ab = aa
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+16))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = ah
	r = ao
	S = ai
	T = aj
	F = ak
	G = al
	H = am
	I = an
	goto d
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = E
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = D
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 32
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto f
g:
	ax = m.G0
	J = ax - 32
	m.G0 = J
	c = J
	s = J + 4
	goto h
i:
	m.StepsLeft = b - 1
	Fn12192(m, q, r, s)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = q
		y = r
		z = s
		A = F
		B = G
		C = H
		D = I
		E = 0
		goto a
	}
	goto j
k:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = aG
	g = 6
	k = aB
	l = aC
	n = aD
	o = aE
	p = aF
	goto l
m:
	aI = m.G1
	if aI == 2 {
		goto G
	}
	u = t
	K = k
	L = l
	N = n
	O = o
	P = p
H:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto I
	}
	V = 0
J:
	if base.B2i32(aT == 0)|base.B2i32(V == 0) != 0 {
		goto K
	}
	W = u
L:
	a3 = m.G1
	if a3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Y = 1
	be = m.G1
	if be == Y {
		x = t
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = Y
		goto a
	}
	Q = X
	goto n
G:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u = aN
	K = aO
	L = aP
	N = aQ
	O = aR
	P = aS
	goto H
N:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = 0
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 24
	X = 0
	goto b
I:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	V = a0
	goto J
K:
	m.StepsLeft = b - 1
	a1 = Fn12152(m, u, K, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto N
	}
	W = a1
	goto L
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[92])))
	X = a4
	goto b
o:
	v = Q
	goto p
q:
	switch v {
	case 0:
	case 1:
		Z = v
		goto v
	default:
		goto B
	case 3:
		ab = g
		goto E
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	bi = *(*int32)(unsafe.Add(a, _consts[5]))
	w = bi
	goto r
s:
	m.StepsLeft = b - 1
	Fn4959(m, w, 16997538, c)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		x = w
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 2
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	R = bn
	goto x
y:
	m.StepsLeft = b - 1
	Fn4959(m, R, 16862645, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		x = R
		y = g
		z = k
		A = l
		B = n
		C = o
		D = p
		E = 3
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = g
	goto D
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return ab
}
func Fn12176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, R, S, T, U, V, d, W, X, Y, Z, aa, ab, ac, ad, o int32
	var p, J, K, C, D, E, F, ae, af, ag, ah, ai, aj, ak, h, al int32
	var am, G, c, q, an, L, ao, ap, aq, ar, as, at, au, av, r, g int32
	var i, j, k, l, n, aw, ax, N, ay, H, az, s, aA, aB, aC, t int32
	var aD, aE, aF, O, aG, aH, I, aI, aJ, aK, aL, P, Q, aM, u, v int32
	var w, x, y, z, A, B, aN, aO, aP, aQ, aR, aS, e, aT, aU, aV int32
	f = 0
	R = m.G1
	if R == 2 {
		goto b
	}
	o = l0
	p = l1
	J = l2
	K = f
	C = f
	D = f
	E = f
	F = f
c:
	ae = m.G1
	if ae == 2 {
		goto d
	}
	h = f
e:
	al = m.G1
	if al == 0 {
		goto f
	}
	c = J
	q = K
g:
	an = m.G1
	L = 0
	if base.B2i32(an == L)|base.B2i32(h == L) != 0 {
		goto h
	}
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	r = o
	g = p
	i = q
	j = C
	k = D
	l = E
	n = F
k:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(h == 1) != 0 {
		goto l
	}
	H = r
m:
	az = m.G1
	if az != 0 {
		goto n
	}
	s = H + 2
o:
	aA = m.G1
	if aA == 0 {
		goto p
	}
	t = s
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(h == 2) != 0 {
		goto r
	}
s:
	aF = m.G1
	if aF == 0 {
		goto t
	}
	O = t
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	I = O
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
y:
	aK = m.G1
	if aK == 0 {
		goto z
	}
A:
	aL = m.G1
	if aL != 0 {
		goto B
	}
	P = 0
C:
	Q = P
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = W
	p = ad
	J = X
	K = Y
	C = Z
	D = aa
	E = ab
	F = ac
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = B
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 32
	m.StepsLeft = b
	return 0
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = ak
	goto e
f:
	am = m.G0
	G = am - 32
	m.G0 = G
	c = G
	q = G + 4
	goto g
h:
	m.StepsLeft = b - 1
	Fn12192(m, o, p, q)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		u = o
		v = p
		w = q
		x = C
		y = D
		z = E
		A = F
		B = 0
		goto a
	}
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = av
	g = 6
	i = aq
	j = ar
	k = as
	l = at
	n = au
	goto k
l:
	m.StepsLeft = b - 1
	ax = Fn12154(m, r, i, j, k, l, n)
	a = m.M
	b = m.StepsLeft
	N = 1
	ay = m.G1
	if ay == N {
		u = r
		v = g
		w = i
		x = j
		y = k
		z = l
		A = n
		B = N
		goto a
	}
	H = ax
	goto m
n:
	s = H
	goto o
p:
	switch s {
	case 0:
	case 1:
		O = s
		goto u
	default:
		goto A
	case 3:
		Q = g
		goto D
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	t = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn4959(m, t, 16997538, c)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		u = t
		v = g
		w = i
		x = j
		y = k
		z = l
		A = n
		B = 2
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	I = aH
	goto w
x:
	m.StepsLeft = b - 1
	Fn4959(m, I, 16862645, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		u = I
		v = g
		w = i
		x = j
		y = k
		z = l
		A = n
		B = 3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	P = g
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return Q
}
func Fn12178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bo, bp, bq, br, bs, j, bt, bu, bv, bw, bx, by, bz, f, g int32
	var k, U, V, as, at, bA, bB, bC, bD, bE, bF, bG, p, bH, bI, au int32
	var x, q, bJ, av, bK, bL, aw, W, ax, bM, bN, ay, h, y, bO, bP int32
	var az, X, bQ, bR, bS, bT, bU, aA, bV, bW, n, aB, bX, bY, bZ, b0 int32
	var b1, b2, b3, Y, b4, aC, z, aD, b5, A, b6, aE, b7, b8, Z, b9 int32
	var r, aF, ca, cb, aa, cc, cd, aG, ce, aH, cf, aI, aJ, aK, cg, ch int32
	var ci, cj, ck, cl, aL, cm, cn, co, ab, cp, B, cq, aM, s, i, cr int32
	var aN, c, C, cs, aO, aP, aQ, ac, ct, aR, D, cu, cv, cw, cx, cy int32
	var E, cz, cA, cB, cC, e, t, aS, aT, cD, cE, cF, cG, cH, cI, cJ int32
	var ad, cK, cL, aU, cM, aV, cN, aW, F, d, aX, cO, u, cP, aY, cQ int32
	var cR, ae, cS, cT, aZ, af, cU, a0, a1, cV, cW, ag, cX, a2, cY, cZ int32
	var a3, a4, a5, a6, c0, c1, c2, c3, c4, c5, G, c6, c7, c8, a7, a8 int32
	var c9, ah, da, H, db, a9, ba, dc, ai, bb, dd, bc, de, df, bd, be int32
	var bf, dg, dh, bg, v, I, di, bh, aj, dj, bi, ak, al, J, dk, dl int32
	var dm, w, K, L, N, dn, bj, do, dp, dq, dr, ds, am, dt, du, dv int32
	var O, an, ao, dw, dx, dy, dz, dA, dB, dC, ap, dD, bk, dE, dF, aq int32
	var dG, bl, dH, dI, bm, bn, dJ, dK, dL, dM, dN, dO, ar, dP, dQ, dR int32
	var dS, dT, P, Q, R, S, T, dU, dV, dW, dX, dY, dZ, l, d0, d1 int32
	var d2 int32
	o = 0
	bo = m.G1
	if bo == 2 {
		goto n
	}
	f = l0
	g = l1
	k = l2
	U = l3
	V = o
	as = o
	at = o
o:
	bA = m.G1
	if bA == 2 {
		goto p
	}
	p = o
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	x = as
	q = at
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	ay = o
	h = V
	y = x
u:
	bO = m.G1
	if ay&base.B2i32(bO == 0) != 0 {
		s = f
		i = y
		goto f
	}
	bP = m.G1
	az = 0
	if base.B2i32(bP == az)|base.B2i32(p == az) != 0 {
		goto v
	}
	B = y
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	s = f
	i = B
f:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	c = s
	C = g
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	ac = C
B:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 1) != 0 {
		goto C
	}
	ah = ac
D:
	da = m.G1
	if da == 0 {
		goto E
	}
	H = ah
c:
	db = m.G1
	if db == 0 {
		goto F
	}
	al = c
	J = H
G:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
I:
	dm = m.G1
	if dm == 0 {
		goto J
	}
	w = al
	K = J
	L = h
	N = i
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
L:
	dT = m.G1
	if dT == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 28
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+16))
	by = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+24))
	f = bt
	g = bu
	k = bv
	U = bw
	V = bz
	as = bx
	at = by
	goto o
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = T
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = R
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 28
	m.StepsLeft = b
	return 0
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	p = bG
	goto q
r:
	bI = m.G0
	au = bI - 16
	m.G0 = au
	x = base.B2i32(f <= 0)
	q = au
	goto s
t:
	if x != 0 {
		w = f
		K = g
		L = V
		N = x
		goto d
	}
	av = 2
	bK = *(*int32)(unsafe.Add(a, uint32(f<<(uint(av)%32)+g-4)))
	bL = m.G0
	aw = 16
	W = bL - aw
	m.G0 = W
	m.StepsLeft = b - 1
	ax = Fn10996(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ax
	bM = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bN = Fn10683(m, bM)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + aw
	ay = base.B2i32(bN == 0)
	h = bK
	y = av
	goto u
v:
	X = 0
	bQ = m.G1
	if bQ == 2 {
		goto N
	}
	n = h
	aB = X
O:
	bX = m.G1
	if bX == 2 {
		goto P
	}
	Y = X
Q:
	b4 = m.G1
	if b4 == 0 {
		goto R
	}
	z = aB
	aD = X
S:
	b5 = m.G1
	if b5 == 0 {
		goto T
	}
	A = z
U:
	b6 = m.G1
	aE = 0
	if base.B2i32(b6 == aE)|base.B2i32(Y == aE) != 0 {
		goto V
	}
	Z = n
W:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	r = Z
	aF = A
Y:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	aa = aF
aa:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(Y == 1) != 0 {
		goto ab
	}
	aH = r
ac:
	cf = m.G1
	if cf == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		P = f
		Q = g
		R = h
		S = y
		T = 0
		goto a
	}
	B = ab
	goto w
N:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aA)))
	bW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	n = bV
	aB = bW
	goto O
g:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aK
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 8
	ab = 0
	goto e
P:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Y = b3
	goto Q
R:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	z = aC
	aD = aC & 32768
	goto S
T:
	if aD != 0 {
		r = n
		aF = z
		goto Y
	}
	A = int32(uint32(z)>>16) & 15
	goto U
V:
	m.StepsLeft = b - 1
	b7 = Fn5876(m, n, A)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aI = n
		aJ = A
		aK = 0
		goto g
	}
	Z = b7
	goto W
X:
	ab = Z
	goto e
Z:
	cb = *(*int32)(unsafe.Add(a, uint32(r+28)))
	aa = cb
	goto aa
ab:
	m.StepsLeft = b - 1
	cd = Fn5876(m, r, aa)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ce = m.G1
	if ce == aG {
		aI = r
		aJ = aa
		aK = aG
		goto g
	}
	aH = cd
	goto ac
ad:
	ab = aH
	goto e
x:
	aM = f - 1
	if aM != 0 {
		s = aM
		i = B
		goto f
	}
	w = 0
	K = g
	L = h
	N = B
	goto d
y:
	if s != 1 {
		w = s
		K = g
		L = h
		N = i
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	c = aN
	C = base.B2i32(aN == 0)
	goto z
A:
	if C != 0 {
		H = C
		goto c
	}
	aO = c & 3
	if aO != 0 {
		H = aO
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = base.B2i32(aP&31 != 5)
	if aP&31 != 5 {
		H = aQ
		goto c
	}
	ac = aQ
	goto B
C:
	aR = 2
	D = 0
	cu = m.G1
	if cu == aR {
		goto ae
	}
	e = k
	t = aR
	aS = D
	aT = D
af:
	cD = m.G1
	if cD == 2 {
		goto ag
	}
	ad = D
ah:
	cK = m.G1
	if cK == 0 {
		goto ai
	}
	F = aS
	d = aT
	aX = D
aj:
	cO = m.G1
	if cO == 0 {
		goto ak
	}
	u = t
al:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(ad == aY) != 0 {
		goto am
	}
	ae = F
an:
	cS = m.G1
	if cS == 0 {
		goto ao
	}
ap:
	aZ = u
	af = ae
aq:
	cU = m.G1
	if cU == 0 {
		goto ar
	}
	a0 = aZ
	a1 = af
as:
	cV = m.G1
	if cV == 0 {
		goto at
	}
	ag = e
au:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ad == 1) != 0 {
		goto av
	}
aw:
	cZ = m.G1
	if cZ == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = 1
	c9 = m.G1
	if c9 == a8 {
		P = c
		Q = ac
		R = h
		S = i
		T = a8
		goto a
	}
	ah = a7
	goto D
ae:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+12))
	e = cz
	t = cA
	aS = cC
	aT = cB
	goto af
i:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = a6
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a5
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	a7 = 0
	goto h
ag:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ad = cJ
	goto ah
ai:
	cL = m.G0
	aU = cL - 16
	m.G0 = aU
	m.StepsLeft = b - 1
	Fn11730(m, e, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cM = Fn11734(m, e, 19480084, 3)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		goto j
	}
	aV = int32(*(*int8)(unsafe.Add(a, _consts[93])))
	if 51 <= aV {
		goto ay
	}
az:
	m.StepsLeft = b - 1
	Fn11736(m, e)
	a = m.M
	b = m.StepsLeft
j:
	aW = 2
	F = aW
	d = aU
	aX = base.B2i32(t != aW)
	goto aj
k:
	m.StepsLeft = b - 1
	Fn11737(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
ay:
	if aV != 51 {
		goto k
	}
	cN = int32(*(*int8)(unsafe.Add(a, _consts[94])))
	if 50 < cN {
		goto k
	}
	goto az
ak:
	if base.B2i32(aX == 0)&base.B2i32(i == 2) != 0 {
		aZ = t
		af = F
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	u = d + 4
	goto al
am:
	m.StepsLeft = b - 1
	cQ = Fn5172(m, 5241, u, d)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a3 = e
		a4 = u
		a5 = F
		a6 = 0
		goto i
	}
	ae = cQ
	goto an
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if cT != 0 {
		a0 = u
		a1 = ae
		goto as
	}
	goto ap
ar:
	m.G0 = d + 16
	a7 = af
	goto h
at:
	m.StepsLeft = b - 1
	Fn11724(m, e)
	a = m.M
	b = m.StepsLeft
	cW = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = cW
	goto au
av:
	m.StepsLeft = b - 1
	Fn5164(m, ag)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cY = m.G1
	if cY == a2 {
		a3 = ag
		a4 = a0
		a5 = a1
		a6 = a2
		goto i
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(U))) = ah
	m.G0 = q + 16
	m.StepsLeft = b
	return c
F:
	a9 = 0
	ba = k + 32
	dc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if dc != 0 {
		goto aA
	}
	bf = 0
aB:
	dg = *(*int32)(unsafe.Add(a, uint32(k+36)))
	m.StepsLeft = b - 1
	Fn5720(m, dg, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5720(m, k, 52)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, _consts[3]))
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	v = c + 4
b:
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if I == 0 {
		goto aC
	}
	di = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if di&8220 != 0 {
		goto aD
	}
	bi = I
aE:
	ak = bi
aF:
	*(*int32)(unsafe.Add(a, uint32(q))) = ak
	al = ak
	J = dh
	goto G
aA:
	ai = a9
	bb = a9
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(k+36)))
	bc = dd + ai
	de = *(*int32)(unsafe.Add(a, uint32(bc+4)))
	df = *(*int32)(unsafe.Add(a, uint32(bc)))
	m.StepsLeft = b - 1
	Fn5720(m, de, df<<3)
	a = m.M
	b = m.StepsLeft
	bd = bb + 1
	be = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(bd) < uint32(be) {
		ai = ai + 12
		bb = bd
		goto aG
	}
	bf = be * 12
	goto aB
l:
	switch c {
	case 0:
		v = 20116356
		goto b
	default:
	case 2:
		goto aH
	case 6:
		goto aI
	}
	if c&1 != 0 {
		goto aJ
	}
	bg = 20117852
aK:
	v = bg
	goto b
aI:
	v = 20116352
	goto b
aH:
	v = 20116348
	goto b
aJ:
	bg = 20116284
	goto aK
aC:
	ak = 0
	goto aF
aD:
	bh = I
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bh+20)))
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if dj&8220 != 0 {
		bh = aj
		goto aL
	}
	bi = aj
	goto aE
H:
	m.StepsLeft = b - 1
	Fn4959(m, J, 16966973, q)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		P = al
		Q = J
		R = h
		S = i
		T = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bj = 1
	do = m.G1
	if do == 2 {
		goto aM
	}
	O = w
	an = bj
	ao = bj
aN:
	dw = m.G1
	if dw == 2 {
		goto aO
	}
	ap = 0
aP:
	dD = m.G1
	bk = 0
	if base.B2i32(dD == bk)|base.B2i32(ap == bk) != 0 {
		goto aQ
	}
	aq = O
aR:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(ap == 1) != 0 {
		goto aS
	}
aT:
	dI = m.G1
	if dI == 0 {
		goto aU
	}
aV:
	dS = m.G1
	if dS == 1 {
		P = w
		Q = K
		R = L
		S = N
		T = 3
		goto a
	}
	goto L
aM:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(am)))
	du = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(am)+8))
	O = dt
	an = du
	ao = dv
	goto aN
m:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bn
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bm
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ao
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	goto aV
aO:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ap = dC
	goto aP
aQ:
	m.StepsLeft = b - 1
	dE = Fn10703(m, O, an, ao)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bm = O
		bn = 0
		goto m
	}
	aq = dE
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5130(m, aq)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dH = m.G1
	if dH == bl {
		bm = aq
		bn = bl
		goto m
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12496(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, i, j int64
	var b, l, e, n, o, p, f, g, x, y, z, A, B, C, D, E float64
	var F, G, q, r, H, I, s, J, K, L, c, t, k, N, O, P float64
	var Q, R, S, u float64
	var v, w, h int32
	d = base.I64_reinterpret_f64(l0)
	if uint64(d-4606619468846596096) <= 854320534781951 {
		goto a
	}
	v = base.I32_wrap_i64(int64(uint64(d) >> 48))
	if uint32(v-32752) <= 4294934559 {
		goto b
	}
	i = d
c:
	j = i - 4604367669032910848
	r = base.F64_convert_i64_s(j >> 52)
	H = *(*float64)(unsafe.Add(a, _consts[106]))
	h = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	I = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	s = base.F64_add(base.F64_mul(r, H), I)
	J = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	K = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	L = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	c = base.F64_mul(J, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), K), L))
	t = base.F64_add(s, c)
	k = base.F64_mul(c, c)
	N = *(*float64)(unsafe.Add(a, _consts[111]))
	O = *(*float64)(unsafe.Add(a, _consts[112]))
	P = *(*float64)(unsafe.Add(a, _consts[113]))
	Q = *(*float64)(unsafe.Add(a, _consts[114]))
	R = *(*float64)(unsafe.Add(a, _consts[115]))
	S = *(*float64)(unsafe.Add(a, _consts[116]))
	u = base.F64_add(t, base.F64_add(base.F64_mul(base.F64_mul(c, k), base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(c, N), O)), base.F64_add(base.F64_mul(c, P), Q))), base.F64_add(base.F64_mul(k, R), base.F64_add(base.F64_mul(r, S), base.F64_add(c, base.F64_sub(s, t))))))
d:
	return u
a:
	b = base.F64_add(l0, float64(-1))
	l = base.F64_mul(b, float64(1.34217728e+08))
	e = base.F64_sub(base.F64_add(b, l), l)
	n = *(*float64)(unsafe.Add(a, _consts[95]))
	o = base.F64_mul(base.F64_mul(e, e), n)
	p = base.F64_add(b, o)
	f = base.F64_mul(b, b)
	g = base.F64_mul(b, f)
	x = *(*float64)(unsafe.Add(a, _consts[96]))
	y = *(*float64)(unsafe.Add(a, _consts[97]))
	z = *(*float64)(unsafe.Add(a, _consts[98]))
	A = *(*float64)(unsafe.Add(a, _consts[99]))
	B = *(*float64)(unsafe.Add(a, _consts[100]))
	C = *(*float64)(unsafe.Add(a, _consts[101]))
	D = *(*float64)(unsafe.Add(a, _consts[102]))
	E = *(*float64)(unsafe.Add(a, _consts[103]))
	F = *(*float64)(unsafe.Add(a, _consts[104]))
	G = *(*float64)(unsafe.Add(a, _consts[105]))
	return base.F64_add(p, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(g, x), base.F64_add(base.F64_mul(f, y), base.F64_add(base.F64_mul(b, z), A)))), base.F64_add(base.F64_mul(f, B), base.F64_add(base.F64_mul(b, C), D)))), base.F64_add(base.F64_mul(f, E), base.F64_add(base.F64_mul(b, F), G)))), base.F64_add(base.F64_mul(base.F64_mul(base.F64_sub(b, e), n), base.F64_add(b, e)), base.F64_add(o, base.F64_sub(b, p)))))
b:
	if base.F64_eq(l0, float64(0)) != 0 {
		goto e
	}
	if d == 9218868437227405312 {
		u = l0
		goto d
	}
	w = 32752
	if base.B2i32(v&w != w)&base.B2i32(0 <= d) == 0 {
		goto f
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) - 234187180623265792
	goto c
e:
	return math.Float64frombits(uint64(0xfff0000000000000))
f:
	q = base.F64_sub(l0, l0)
	return base.F64_div(q, q)
}
func Fn12536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, at, l, d int32
	var b, J, z, A, K, au, av, aw, ax, ay, az, aA, B, aB, aC, p int32
	var aD, L, N, O, C, aE, P, aF, Q, R, S, q, n, i, aG, aH int32
	var r, aI, T, aJ, aK, D, aL, e, U, aM, V, aN, E, s, aO, F int32
	var o, aP, W, aQ, t, G, H, j, aR, aS, X, aT, u, aU, aV, Y int32
	var Z, aa, v, g, w, x, y, aW, aX, ab, I, aY, ac, ad, ae, af int32
	var ag, ah, aZ, a0, a1, a2, a3, a4, h, a5, a6, a7 int32
	k = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	l = l0
	d = l1
	b = l2
	J = k
	z = k
	A = k
	K = k
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	B = k
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	p = J
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	q = p
	n = z
	i = K
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
	r = q
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(B == T) != 0 {
		goto n
	}
	D = l
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	e = D
	U = r
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	E = U
	s = A
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	t = d
	G = E
	H = n
	j = s
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(B == 1) != 0 {
		goto v
	}
	u = H
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	Y = e
	Z = t
	aa = i
y:
	v = Y
	g = Z
	w = u
	x = j
	y = aa
a:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	ab = w
A:
	I = ab
b:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+20))
	as = *(*int32)(unsafe.Add(a, uint32(f)+24))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = an
	d = at
	b = ao
	J = ap
	z = aq
	A = ar
	K = as
	goto e
c:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ah
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 28
	m.StepsLeft = c
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	B = aA
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = aC
	goto i
j:
	if p != 0 {
		goto C
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N - 1 | N
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O&8 != 0 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	aE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + aE
	P = 0
E:
	if P != 0 {
		I = L
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = L
	R = aF
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = base.B2i32(uint32(d) <= uint32(R-S))
	n = Q
	i = S
	goto k
C:
	Q = z
	R = p
	goto F
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = O | 32
	P = -1
	goto E
l:
	if q != 0 {
		e = l
		U = q
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	r = aH
	goto m
n:
	m.StepsLeft = c - 1
	aJ = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, b, l, d)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		ac = l
		ad = d
		ae = r
		af = n
		ag = A
		ah = 0
		goto c
	}
	D = aJ
	goto o
p:
	m.StepsLeft = c
	return D
r:
	V = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	E = base.B2i32(aN < V)
	s = V
	goto s
t:
	if E != 0 {
		v = e
		g = d
		w = n
		x = s
		y = i
		goto a
	}
	if d == 0 {
		v = e
		g = d
		w = n
		x = s
		y = i
		goto a
	}
	F = e + d
	o = 0
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(o+F-1))))
	if aP == 10 {
		goto H
	}
	W = o - 1
	if W+d != 0 {
		o = W
		goto G
	}
	v = e
	g = d
	w = F
	x = 0
	y = i
	goto a
H:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	t = aQ
	G = o
	H = F
	j = d + o
	goto u
v:
	m.StepsLeft = c - 1
	aS = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, b, e, j)
	a = m.M
	c = m.StepsLeft
	X = 1
	aT = m.G1
	if aT == X {
		ac = e
		ad = t
		ae = G
		af = H
		ag = j
		ah = X
		goto c
	}
	u = aS
	goto w
x:
	if uint32(u) < uint32(j) {
		I = u
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Y = e + j
	Z = 0 - G
	aa = aV
	goto y
z:
	if g != 0 {
		goto I
	}
J:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + aX
	ab = g + x
	goto A
I:
	base.MemoryCopy(m, y, v, g)
	goto J
B:
	m.StepsLeft = c
	return I
}
