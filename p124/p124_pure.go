package p124

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p114"
	"math"
	"unsafe"
)

func Fn110(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, H, I, J, K, L, o, N, O, P, d, g, w, Q, R, S int32
	var T, U, V, W, n, X, e, Y, Z, x, y, z, h, i, aa, p int32
	var A, ab, B, ac, ad, ae, C, af, b, ag, ah, f, j, k, ai, D int32
	var aj, ak, E, F, al, am, q, an, ao, ap, r, s, t, u, aq, ar int32
	var as, at, au, av, v, aw, ax, ay int32
	var G int64
	l = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	d = l0
	g = l
	w = l
d:
	Q = m.G1
	if Q == 2 {
		goto e
	}
	n = l
f:
	X = m.G1
	if X != 0 {
		goto g
	}
	e = base.B2i32(d == 0)
h:
	Y = m.G1
	if Y == 0 {
		goto i
	}
	z = l
	h = g
	i = e
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
l:
	ab = m.G1
	B = 0
	if base.B2i32(ab == B)|base.B2i32(n == B) != 0 {
		goto m
	}
n:
	ad = m.G1
	if ad == 0 {
		goto o
	}
p:
	ae = m.G1
	if ae == 0 {
		goto q
	}
	j = h
	k = i
a:
	ai = m.G1
	if base.B2i32(ai == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	ak = m.G1
	if ak == 0 {
		goto t
	}
	E = j
	F = k
u:
	al = m.G1
	if al == 0 {
		goto v
	}
	q = d
w:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	ap = m.G1
	if ap == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 12
	L = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	O = *(*int32)(unsafe.Add(a, uint32(o)+4))
	P = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d = N
	g = P
	w = O
	goto d
b:
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au + 4
	av = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + 12
	m.StepsLeft = c
	return 0
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	n = W
	goto f
g:
	e = w
	goto h
i:
	if e != 0 {
		j = g
		k = e
		goto a
	}
	if d&3 != 0 {
		j = g
		k = e
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if Z&31 != 12 {
		j = g
		k = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+16))
	y = x & -2
	z = y
	h = x
	i = y
	goto j
k:
	p = z
A:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if p == 25589520 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(p)+52))
	if A != 0 {
		p = A
		goto A
	}
	goto l
m:
	m.StepsLeft = c - 1
	Fn5123(m, i, 25589520)
	a = m.M
	c = m.StepsLeft
	ac = m.G1
	if ac == 1 {
		r = d
		s = h
		t = i
		u = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	C = d + 20
	if h&1 == 0 {
		goto B
	}
	b = C
C:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+381)))
	if ag == 1 {
		E = h
		F = i
		goto u
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+380)) = uint8(ah)
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = f
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+364)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+308)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 344
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 328
	m.StepsLeft = c
	return d
B:
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	b = af
	goto C
r:
	m.StepsLeft = c - 1
	Fn5124(m, d, 25217590)
	a = m.M
	c = m.StepsLeft
	D = 1
	aj = m.G1
	if aj == D {
		r = d
		s = j
		t = k
		u = D
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	q = am
	goto w
x:
	m.StepsLeft = c - 1
	Fn5083(m, q, 25168929, 0)
	a = m.M
	c = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		r = q
		s = E
		t = F
		u = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn278(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, V, W, X, Y, Z, j, aa, ab, ac, ad, ae, b, o, u, E int32
	var v, af, ag, ah, ai, aj, ak, al, F, am, p, an, e, d, ao, f int32
	var ap, g, q, r, w, aq, G, H, ar, as, at, au, av, aw, ax, I int32
	var ay, az, aA, aB, aC, aD, aE, J, aF, aG, h, x, aH, K, aI, aJ int32
	var aK, aL, aM, aN, aO, aP, L, aQ, aR, aS, aT, aU, aV, aW, y, z int32
	var A, B, aX, N, O, P, k, s, t, l, aY, aZ, C, Q, a0, R int32
	var S, T, a1, a2, a3, a4, a5, a6, n, a7, a8, a9 int32
	var D, U int64
	_ = aI
	i = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	b = l0
	o = i
	u = i
	E = i
	v = i
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	F = i
h:
	am = m.G1
	if am != 0 {
		goto i
	}
	p = base.B2i32(b == 0)
j:
	an = m.G1
	if p|an == 0 {
		goto k
	}
	aq = m.G1
	G = 0
	if base.B2i32(aq == G)|base.B2i32(F == G) != 0 {
		goto l
	}
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	y = o
	z = u
	A = p
	B = v
c:
	aX = m.G1
	if aX == 0 {
		goto o
	}
	O = y
	P = z
p:
	k = O
	s = P
	t = A
	l = B
a:
	aY = m.G1
	if aY == 0 {
		goto q
	}
b:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b = aa
	o = ae
	u = ab
	E = ac
	v = ad
	goto f
s:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = o
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = c
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	F = al
	goto h
i:
	p = E
	goto j
k:
	base.MemoryFill(m, b, int32(0), int32(264))
	m.StepsLeft = c - 1
	e = Fn12756(m, 16384)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	if e == 0 {
		w = 0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = w
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
		D = 0
		*(*int64)(unsafe.Add(a, uint32(b)+28)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
		*(*int64)(unsafe.Add(a, uint32(b)+84)) = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 16384
	m.StepsLeft = c - 1
	d = Fn12756(m, 32770)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	ao = base.B2i32(d == 0)
	if d == 0 {
		y = o
		z = ao
		A = e
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d + 32770
	m.StepsLeft = c - 1
	f = Fn12756(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	ap = base.B2i32(f == 0)
	if f == 0 {
		y = f
		z = ap
		A = e
		B = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f - -64
	m.StepsLeft = c - 1
	g = Fn12756(m, 896)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	if g == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g + 896
	m.StepsLeft = c - 1
	q = Fn12756(m, 64)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	if q == 0 {
		k = f
		s = g
		t = e
		l = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q - -64
	m.StepsLeft = c - 1
	r = Fn12756(m, 128)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	if r == 0 {
		k = f
		s = g
		t = e
		l = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r + 128
	m.StepsLeft = c
	return 1
t:
	k = f
	s = 0
	t = e
	l = d
	goto a
l:
	H = 0
	ar = m.G1
	if ar == 2 {
		goto u
	}
	I = H
v:
	ay = m.G1
	if ay == 2 {
		goto w
	}
	J = H
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	x = I
z:
	aH = m.G1
	K = 0
	if base.B2i32(aH == K)|base.B2i32(J == K) != 0 {
		goto A
	}
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
D:
	aV = m.G1
	if aV == 1 {
		goto s
	}
	goto m
u:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	I = ax
	goto v
E:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	L = 4
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + L
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = x
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + L
	goto D
w:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	J = aE
	goto x
y:
	aG = m.G0
	h = aG - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 357
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25255478
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25299517
	*(*int32)(unsafe.Add(a, uint32(h))) = 25215424
	x = h
	goto z
A:
	m.StepsLeft = c - 1
	aI = Fn12694(m, 28479568, 25402852, x)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto E
	}
	goto B
C:
	m.StepsLeft = c - 1
	Fn12547(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	N = 0
	O = N
	P = N
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c - 1
	Fn12759(m, t)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 0
	if l != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	if k != 0 {
		goto H
	}
	C = s
I:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 0
	if C == Q {
		goto b
	}
	m.StepsLeft = c - 1
	Fn12759(m, C)
	a = m.M
	c = m.StepsLeft
	goto b
F:
	m.StepsLeft = c - 1
	Fn12759(m, l)
	a = m.M
	c = m.StepsLeft
	goto G
H:
	m.StepsLeft = c - 1
	Fn12759(m, k)
	a = m.M
	c = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	C = aZ
	goto I
r:
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = U
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S != 0 {
		goto L
	}
d:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	m.StepsLeft = c
	return T
J:
	m.StepsLeft = c - 1
	Fn12759(m, R)
	a = m.M
	c = m.StepsLeft
	goto K
L:
	m.StepsLeft = c - 1
	Fn12759(m, S)
	a = m.M
	c = m.StepsLeft
	goto d
	goto d
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bT, bU, bV, bW, bX, d, bY, bZ, b0, b1, b2, b3, b4, j, A int32
	var p, B, aQ, aR, aS, b5, b6, b7, b8, b9, ca, cb, C, cc, cd, aa int32
	var ab, ac, k, ce, l, cf, ad, ae, af, aT, c, D, ag, cg, E, aU int32
	var n, aV, aW, ch, ci, cj, ck, F, ah, aX, aY, aZ, cl, a0, a1, ai int32
	var a2, a3, a4, a5, a6, aj, a7, G, a8, a9, ba, bb, ak, al, H, am int32
	var cm, bc, an, cn, co, cp, cq, cr, ao, cs, ct, cu, q, bd, be, cv int32
	var cw, cx, cy, cz, cA, cB, bf, cC, bg, cD, I, J, cE, bh, ap, cF int32
	var cG, e, cH, aq, bi, cI, bj, bk, cJ, cK, cL, cM, cN, cO, ar, cP int32
	var cQ, cR, bl, cS, as, cT, K, bm, bn, L, cU, bo, N, r, cV, bp int32
	var O, cW, o, cX, cY, cZ, c0, c1, f, c2, c3, c4, c5, c6, c7, c8 int32
	var at, s, au, bq, br, P, Q, c9, da, db, dc, dd, de, df, R, dg int32
	var dh, bs, S, T, di, dj, U, dk, bt, bu, dl, dm, t, dn, bv, V int32
	var do, bw, dp, bx, dq, g, dr, by, ds, bz, av, aw, dt, du, dv, ax int32
	var dw, ay, az, aA, aB, aC, dx, dy, dz, dA, dB, dC, h, dD, dE, dF int32
	var bA, bB, dG, bC, bD, u, dH, bE, dI, aD, dJ, W, dK, dL, dM, dN int32
	var dO, v, dP, dQ, dR, dS, dT, X, Y, w, bF, bG, dU, dV, dW, dX int32
	var dY, dZ, d0, aE, d1, d2, aF, bH, aG, aH, d3, bI, bJ, d4, d5, x int32
	var d6, aI, d7, d8, bK, d9, ea, eb, bL, bM, bN, bO, ec, ed, ee, ef int32
	var eg, eh, y, ei, ej, ek, bP, el, bQ, em, aJ, en, aK, bR, eo, bS int32
	var ep, Z, eq, aL, aM, aN, aO, aP, er, es, et, eu, ev, ew, i, ex int32
	var ey, ez int32
	z = 0
	bT = m.G1
	if bT == 2 {
		goto k
	}
	j = l0
	A = l1
	p = l2
	B = l3
	aQ = z
	aR = z
	aS = z
l:
	b5 = m.G1
	if b5 == 2 {
		goto m
	}
	C = z
n:
	cc = m.G1
	if cc == 0 {
		goto o
	}
	ab = aQ
	ac = aR
	k = aS
p:
	ce = m.G1
	if ce == 0 {
		goto q
	}
	c = A
	D = B
	ag = ab
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	ak = j
	al = D
	H = ag
	am = ac
t:
	cm = m.G1
	bc = 0
	if base.B2i32(cm == bc)|base.B2i32(C == bc) != 0 {
		goto u
	}
	as = ak
v:
	cT = m.G1
	if cT == 0 {
		goto w
	}
	K = as
	bm = al
	bn = H
	L = am
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	N = bm
	r = bn
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	O = N
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(C == 1) != 0 {
		goto C
	}
	bC = r
D:
	bD = O
	u = bC
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	aD = K
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(C == 2) != 0 {
		goto H
	}
	bQ = aD
I:
	em = m.G1
	if em == 0 {
		goto J
	}
K:
	Z = c
a:
	eq = m.G1
	if eq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 28
	bX = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = bY
	A = b4
	p = bZ
	B = b0
	aQ = b1
	aR = b2
	aS = b3
	goto l
b:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = aP
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 28
	m.StepsLeft = b
	return 0
m:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	C = cb
	goto n
o:
	cd = m.G0
	aa = cd - 16
	m.G0 = aa
	ab = 0
	ac = aa
	k = aa
	goto p
q:
	l = ab
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A != l {
		goto N
	}
	ad = A
O:
	if ad != 0 {
		af = ad
		aT = l
		goto d
	}
	Z = 0
	goto a
d:
	c = af
	D = base.B2i32(32 < uint32(af<<2))
	ag = aT
	goto r
P:
	af = B
	aT = ae
	goto d
Q:
	ae = l + 1
	if ae != B {
		l = ae
		goto M
	}
	goto P
N:
	cf = int32(*(*int8)(unsafe.Add(a, uint32(j+l))))
	if 4294967286 <= uint32(cf-58) {
		goto Q
	}
	ad = l
	goto O
s:
	if D != 0 {
		K = j
		bm = D
		bn = ag
		L = ac
		goto x
	}
	E = c & 3
	aU = 0
	if 4 <= uint32(c) {
		goto R
	}
	a0 = j
	a1 = aU
S:
	ai = a0
	a2 = E
	a3 = a1
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	a5 = a4 + a3*10 - 48
	a6 = 1
	aj = a2 - a6
	if aj != 0 {
		ai = ai + a6
		a2 = aj
		a3 = a5
		goto T
	}
	a7 = aj
	G = a5
	a8 = a4
U:
	a9 = 0
	ba = base.B2i32(G+1073741824 < a9)
	if ba == a9 {
		goto V
	}
	ak = ba
	al = a7
	H = G
	am = a8
	goto t
R:
	n = j
	aV = aU
	aW = c & -4
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*int8)(unsafe.Add(a, uint32(n+3))))
	ci = int32(*(*int8)(unsafe.Add(a, uint32(n+2))))
	cj = int32(*(*int8)(unsafe.Add(a, uint32(n+1))))
	ck = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	F = 10
	ah = ch + (ci+(cj+(ck+aV*F)*F)*F)*F - 53328
	aX = 4
	aY = n + aX
	aZ = aW - aX
	if aZ != 0 {
		n = aY
		aV = ah
		aW = aZ
		goto W
	}
	cl = base.B2i32(E == 0)
	if E == 0 {
		a7 = E
		G = ah
		a8 = cl
		goto U
	}
	a0 = aY
	a1 = ah
	goto S
V:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G<<(uint(bb)%32) | bb
	Z = c
	goto a
u:
	an = 0
	cn = m.G1
	if cn == 2 {
		goto X
	}
	q = H
	bd = an
	be = an
Y:
	cv = m.G1
	if cv == 2 {
		goto Z
	}
	bf = an
aa:
	cC = m.G1
	if cC == 0 {
		goto ab
	}
	I = bd
	J = be
ac:
	cE = m.G1
	bh = 0
	if base.B2i32(cE == bh)|base.B2i32(bf == bh) != 0 {
		goto ad
	}
	e = I
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cS = m.G1
	if cS == 1 {
		aL = ak
		aM = al
		aN = H
		aO = am
		aP = 0
		goto b
	}
	as = bl
	goto v
X:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(ao)))
	ct = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	q = cs
	bd = ct
	be = cu
	goto Y
ag:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = q
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = J
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 12
	bl = 0
	goto e
Z:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bf = cB
	goto aa
ab:
	bg = q >> 31
	cD = *(*int32)(unsafe.Add(a, _consts[1]))
	I = cD
	J = bg ^ q - bg
	goto ac
ad:
	ap = 1
	m.StepsLeft = b - 1
	cF = Fn4221(m, I, ap, ap)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == ap {
		goto ag
	}
	e = cF
	goto ae
af:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&16384 != 0 {
		goto ah
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = J
	bj = aq
	bk = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = bk
	if q < 0 {
		goto aj
	}
ak:
	bl = e
	goto e
ah:
	bi = aq&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	bj = bi
	bk = J
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = bj & -8193
	goto ak
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	Z = c
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	bo = c + 1
	N = base.B2i32(1023 < uint32(bo))
	r = bo
	goto z
A:
	if N != 0 {
		O = k + 12
		goto B
	}
	bp = L - (r+15)&-16
	m.G0 = bp
	bD = N
	u = bp
	goto E
C:
	o = 0
	cX = m.G1
	if cX == 2 {
		goto al
	}
	at = O
	s = r
	au = o
	bq = o
	br = o
	P = o
	Q = o
am:
	c9 = m.G1
	if c9 == 2 {
		goto an
	}
	R = o
ao:
	dg = m.G1
	if dg == 0 {
		goto ap
	}
	S = bq
	T = br
aq:
	di = m.G1
	if di == 0 {
		goto ar
	}
	U = at
as:
	dk = m.G1
	bt = 0
	if base.B2i32(dk == bt)|base.B2i32(R == bt) != 0 {
		goto at
	}
au:
	dm = m.G1
	if dm == 0 {
		goto av
	}
	t = U
aw:
	dn = m.G1
	if dn == 0 {
		goto ax
	}
	V = S
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(R == 1) != 0 {
		goto az
	}
	g = V
aA:
	dr = m.G1
	if dr == 0 {
		goto aB
	}
	av = P
	aw = Q
aC:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(R == 2) != 0 {
		goto aD
	}
	ax = t
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bB = 1
	dG = m.G1
	if dG == bB {
		aL = K
		aM = O
		aN = r
		aO = L
		aP = bB
		goto b
	}
	bC = bA
	goto D
al:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 28
	c1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	c3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	at = c2
	s = c8
	au = c3
	bq = c4
	br = c5
	P = c6
	Q = c7
	goto am
c:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aC
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aB
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
	bA = 0
	goto f
an:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	R = df
	goto ao
ap:
	dh = m.G0
	bs = dh - 16
	m.G0 = bs
	S = base.B2i32(0 <= s)
	T = bs
	goto aq
ar:
	if S != 0 {
		t = at
		goto aw
	}
	dj = *(*int32)(unsafe.Add(a, _consts[0]))
	U = dj
	goto as
at:
	bu = 0
	m.StepsLeft = b - 1
	Fn5083(m, U, 25357428, bu)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		ay = U
		az = S
		aA = P
		aB = Q
		aC = bu
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	bv = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bv
	V = bv
	goto ay
az:
	bw = 0
	m.StepsLeft = b - 1
	dp = Fn5645(m, V, bw, 32794, 1610612736, bw, 16)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dq = m.G1
	if dq == bx {
		ay = t
		az = V
		aA = P
		aB = Q
		aC = bx
		goto c
	}
	g = dp
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5655(m, g)
	a = m.M
	b = m.StepsLeft
	by = g + 12
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(ds)
	bz = g + 4
	*(*int64)(unsafe.Add(a, uint32(bz))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	av = by
	aw = bz
	goto aC
aD:
	m.StepsLeft = b - 1
	du = Fn5822(m, s)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		ay = t
		az = g
		aA = av
		aB = aw
		aC = 2
		goto c
	}
	ax = du
	goto aE
aF:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = s
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	*(*uint8)(unsafe.Add(a, uint32(av))) = uint8(au)
	m.G0 = T + 16
	bA = ax
	goto f
F:
	if c != 0 {
		goto aG
	}
aH:
	bE = c + u
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(dI)
	aD = bE
	goto G
aG:
	base.MemoryCopy(m, u, K, c)
	goto aH
H:
	W = 0
	dK = m.G1
	if dK == 2 {
		goto aI
	}
	X = u
	Y = 10
	w = W
	bF = W
	bG = W
aJ:
	dU = m.G1
	if dU == 2 {
		goto aK
	}
	aE = W
aL:
	d1 = m.G1
	if d1 == 0 {
		goto aM
	}
	aG = bF
	aH = bG
aN:
	d3 = m.G1
	bI = 0
	if base.B2i32(d3 == bI)|base.B2i32(aE == bI) != 0 {
		goto aO
	}
	x = Y
aP:
	d6 = m.G1
	if d6 != 0 {
		goto aQ
	}
	aI = base.B2i32(w == 0)
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
aT:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aE == 1) != 0 {
		goto aU
	}
aV:
	ea = m.G1
	if ea == 0 {
		goto aW
	}
g:
	eb = m.G1
	if eb == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	el = m.G1
	if el == 1 {
		aL = aD
		aM = bD
		aN = u
		aO = L
		aP = 2
		goto b
	}
	bQ = bP
	goto I
aI:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(v)))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	X = dP
	Y = dT
	w = dQ
	bF = dR
	bG = dS
	goto aJ
i:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bO
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bN
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aH
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 20
	bP = 0
	goto h
aK:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aE = d0
	goto aL
aM:
	d2 = m.G0
	aF = d2 - 16
	m.G0 = aF
	if w != 0 {
		goto aY
	}
	bH = aF + 12
aZ:
	aG = aF
	aH = bH
	goto aN
aY:
	bH = 0
	goto aZ
aO:
	bJ = 0
	m.StepsLeft = b - 1
	d4 = Fn4255(m, X, -1, aH, bJ, Y, 7)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		bM = Y
		bN = w
		bO = bJ
		goto i
	}
	x = d4
	goto aP
aQ:
	aI = w
	goto aR
aS:
	if aI != 0 {
		goto g
	}
	if x != 2 {
		goto g
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5150(m, X, 25365344)
	a = m.M
	b = m.StepsLeft
	bK = 1
	d9 = m.G1
	if d9 == bK {
		bM = x
		bN = aI
		bO = bK
		goto i
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = aG + 16
	if x == 2 {
		goto a0
	}
	bL = x
a1:
	bP = bL
	goto h
a0:
	bL = 1
	goto a1
J:
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	aJ = k + 12
	en = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if en == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bR
	if aK == bR {
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	bS = aK + 4
	ep = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int64)(unsafe.Add(a, uint32(bS))) = 0
	m.StepsLeft = b - 1
	Fn5847(m, ep, eo)
	a = m.M
	b = m.StepsLeft
j:
	goto K
L:
	m.G0 = k + 16
	m.StepsLeft = b
	return Z
}
func Fn631(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, w, bR, bS, bT, bU, bV, e, x, aK, aL int32
	var y, bW, bX, bY, bZ, b0, b1, b2, g, b3, b4, aM, c, q, b5, b6 int32
	var aN, aO, r, al, o, b7, L, am, an, b8, aP, b9, ca, aQ, cb, aR int32
	var cc, aS, N, aT, f, ao, cd, s, ce, cf, cg, ch, ci, z, cj, ck int32
	var cl, cm, cn, aU, aV, aW, ap, O, co, cp, cq, cr, cs, ct, cu, P int32
	var cv, cw, aX, cx, cy, A, Q, R, cz, aY, cA, aZ, cB, cC, aq, cD int32
	var S, cE, a0, T, cF, cG, a1, cH, B, cI, a2, a3, ar, as, cJ, cK int32
	var cL, a4, cM, a5, cN, at, au, av, aw, cO, cP, cQ, cR, cS, cT, C int32
	var cU, cV, cW, a6, a7, cX, h, cY, U, cZ, ax, c0, c1, c2, c3, c4 int32
	var D, c5, c6, c7, c8, E, d, a8, a9, c9, da, db, dc, dd, de, df int32
	var V, dg, dh, ba, di, W, t, dj, bb, bc, dk, dl, X, dm, dn, F int32
	var do, dp, bd, dq, Y, dr, be, bf, bg, ds, dt, bh, bi, du, ay, dv int32
	var dw, az, aA, aB, dx, dy, dz, dA, dB, dC, G, dD, dE, dF, dG, dH int32
	var Z, dI, bj, bk, bl, dJ, aa, ab, dK, dL, dM, dN, dO, ac, p, dP int32
	var aC, dQ, dR, dS, dT, dU, ad, dV, dW, dX, dY, ae, aD, bm, bn, dZ int32
	var d0, d1, d2, d3, d4, d5, bo, d6, d7, d8, aE, aF, d9, bp, ea, eb int32
	var bq, ec, ed, ee, ef, eg, eh, ei, af, ej, ek, el, br, em, ag, en int32
	var eo, ep, bs, eq, ah, er, es, et, eu, ev, ew, bt, ex, ey, ai, aj int32
	var ez, eA, eB, eC, eD, eE, eF, bu, eG, eH, eI, bv, eJ, eK, eL, eM int32
	var eN, eO, eP, bw, eQ, eR, eS, eT, eU, aG, bx, by, bz, eV, u, H int32
	var I, J, eW, eX, eY, bA, bB, bC, bD, eZ, bE, e0, e1, e2, e3, e4 int32
	var e5, e6, bF, e7, e8, e9, fa, fb, fc, fd, bG, fe, ff, aH, fg, bH int32
	var bI, fh, fi, fj, fk, fl, fm, fn, bJ, fo, fp, fq, fr, fs, ft, fu int32
	var i, j, k, l, n, fv, fw, fx, fy, fz, fA, K, fB, fC, fD int32
	var fE, aI, fF, fG, ak, fH, aJ, bK, fI, fJ, bL int64
	v = 0
	bM = m.G1
	if bM == 2 {
		goto i
	}
	e = l0
	x = v
	aK = v
	aL = v
	y = v
j:
	bW = m.G1
	if bW == 2 {
		goto k
	}
	g = v
l:
	b3 = m.G1
	if b3 == 0 {
		goto m
	}
	c = aK
	q = aL
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	r = x
	al = q
	o = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	an = al
r:
	b8 = m.G1
	aP = 0
	if base.B2i32(b8 == aP)|base.B2i32(g == aP) != 0 {
		goto s
	}
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	aQ = an
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	f = e
	ao = aQ
x:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto y
	}
	h = ao
z:
	cY = m.G1
	if cY != 0 {
		goto A
	}
	U = c + 16
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	Z = U
F:
	dI = m.G1
	if Z != 0 {
		goto G
	}
	bj = 1
H:
	if bj != 0 {
		goto I
	}
	by = Z
	bz = o
J:
	eV = m.G1
	if eV == 0 {
		goto K
	}
	u = f
	H = by
	I = h
	J = bz
c:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 7) != 0 {
		goto L
	}
M:
	eY = m.G1
	if eY == 0 {
		goto N
	}
	bA = u
	bB = H
	bC = I
	bD = J
O:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(g == 8) != 0 {
		goto P
	}
Q:
	fu = m.G1
	if fu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bR
	x = bV
	aK = bS
	aL = bT
	y = bU
	goto j
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = n
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(K))) = i
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = l
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	m.StepsLeft = b
	return 0
k:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	g = b2
	goto l
m:
	b4 = m.G0
	aM = b4 - 32
	m.G0 = aM
	c = aM
	q = base.B2i32(e == 0)
	goto n
o:
	if q != 0 {
		u = e
		H = x
		I = q
		J = y
		goto c
	}
	if e&3 != 0 {
		u = e
		H = x
		I = q
		J = y
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b6&31 != 12 {
		u = e
		H = x
		I = q
		J = y
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = aN & -2
	r = aO
	al = aO
	o = aN
	goto p
q:
	L = al
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 25615220 {
		aQ = L
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if am != 0 {
		L = am
		goto S
	}
	an = am
	goto r
s:
	m.StepsLeft = b - 1
	Fn5123(m, r, 25615220)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = e
		j = r
		k = an
		l = o
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aR = e + 20
	if o&1 != 0 {
		goto T
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cc
U:
	N = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = base.B2i32(N == 0)
	if N == 0 {
		bA = N
		bB = r
		bC = aT
		bD = o
		goto O
	}
	f = N
	ao = aT
	goto x
T:
	aS = aR
	goto U
y:
	s = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	aU = s
	aV = s
	aW = s
	ap = s
	O = s
W:
	co = m.G1
	if co == 2 {
		goto X
	}
	P = s
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	A = aU
	Q = aV
	R = aW
aa:
	cz = m.G1
	if Q != 0 {
		goto ab
	}
	aY = 1
ac:
	if aY != 0 {
		goto ad
	}
	S = A
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	T = Q
ag:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(P == 1) != 0 {
		goto ah
	}
	B = S
ai:
	cI = m.G1
	if cI == 0 {
		goto aj
	}
	ar = T
	as = O
ak:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(P == 2) != 0 {
		goto al
	}
	a4 = ap
am:
	cM = m.G1
	if cM == 0 {
		goto an
	}
ao:
	a5 = B
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = 1
	cX = m.G1
	if cX == a7 {
		i = f
		j = r
		k = ao
		l = o
		n = a7
		goto a
	}
	h = a6
	goto z
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aU = cj
	aV = cn
	aW = ck
	ap = cm
	O = cl
	goto W
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aw
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(C))) = at
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = ap
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	a6 = 0
	goto g
X:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	P = cu
	goto Y
Z:
	cw = m.G0
	aX = cw - 16
	m.G0 = aX
	cx = *(*int32)(unsafe.Add(a, _consts[2]))
	m.StepsLeft = b - 1
	cy = Fn5802(m, 24)
	a = m.M
	b = m.StepsLeft
	A = cx
	Q = base.B2i32(cy == 0)
	R = aX
	goto aa
ab:
	aY = cz
	goto ac
ad:
	cA = m.G1
	aZ = 0
	if base.B2i32(cA == aZ)|base.B2i32(P == aZ) != 0 {
		goto ar
	}
	aq = A
as:
	cD = m.G1
	if cD == 0 {
		a5 = aq
		goto ap
	}
	S = aq
	goto ae
ar:
	m.StepsLeft = b - 1
	cB = Fn5649(m, A, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		at = A
		au = Q
		av = O
		aw = 0
		goto d
	}
	aq = cB
	goto as
af:
	m.StepsLeft = b - 1
	a0 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = a0
	T = a0
	goto ag
ah:
	m.StepsLeft = b - 1
	cG = Fn5648(m, T, S, 7, 24)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cH = m.G1
	if cH == a1 {
		at = S
		au = T
		av = O
		aw = a1
		goto d
	}
	B = cG
	goto ai
aj:
	a2 = B + 20
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = B + 12
	*(*int64)(unsafe.Add(a, uint32(a3))) = 0
	ar = a2
	as = a3
	goto ak
al:
	m.StepsLeft = b - 1
	cK = Fn5746(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		at = B
		au = ar
		av = as
		aw = 2
		goto d
	}
	a4 = cK
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = a4
	goto ao
aq:
	m.G0 = R + 16
	a6 = a5
	goto g
A:
	U = r
	goto B
C:
	ax = 0
	c0 = m.G1
	if c0 == 2 {
		goto at
	}
	E = U
	d = f
	a8 = ax
	a9 = ax
	aI = 0
au:
	c9 = m.G1
	if c9 == 2 {
		goto av
	}
	V = ax
aw:
	dg = m.G1
	if dg == 0 {
		goto ax
	}
	W = a8
	t = a9
ay:
	dj = m.G1
	bb = 0
	if base.B2i32(dj == bb)|base.B2i32(V == bb) != 0 {
		goto az
	}
	ak = aI
aA:
	dl = m.G1
	if dl != 0 {
		goto aB
	}
	X = base.B2i32(ak < 0)
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	F = X
aE:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(V == 1) != 0 {
		goto aF
	}
	Y = t
aG:
	dr = m.G1
	be = 0
	if base.B2i32(dr == be)&base.B2i32(be <= Y) != 0 {
		bh = F
		bi = Y
		goto aH
	}
	bf = F
	bg = Y
aI:
	ds = m.G1
	if ds == 0 {
		goto aJ
	}
	bh = bf
	bi = bg
aH:
	du = m.G1
	if du == 0 {
		goto aK
	}
aL:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(V == 2) != 0 {
		goto aM
	}
b:
	dG = m.G1
	if dG == 1 {
		i = f
		j = U
		k = h
		l = o
		n = 2
		goto a
	}
	goto D
at:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 24
	c4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(D)))
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fE = *(*int64)(unsafe.Add(a, uint32(D)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = c5
	d = c8
	a8 = c6
	a9 = c7
	aI = fE
	goto au
e:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aB
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = E
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aA
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = aJ
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	goto b
av:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	V = df
	goto aw
ax:
	if d != 0 {
		ba = d + 44
		base.MemoryFill(m, ba, int32(0), int32(1024))
		di = *(*int32)(unsafe.Add(a, uint32(d)+4))
		W = di
		t = ba
		goto ay
	}
	m.StepsLeft = b - 1
	dh = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dh))) = 28
	fF = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(E))) = fF
	goto b
az:
	bc = 0
	m.StepsLeft = b - 1
	fG = Fn12501(m, W, 0, bc)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		az = W
		aA = t
		aJ = aI
		aB = bc
		goto e
	}
	ak = fG
	goto aA
aB:
	X = W
	goto aC
aD:
	if X != 0 {
		bf = X
		bg = t
		goto aI
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = dn
	goto aE
aF:
	m.StepsLeft = b - 1
	dp = Fn12504(m, F, t, 1024)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dq = m.G1
	if dq == bd {
		az = F
		aA = t
		aJ = ak
		aB = bd
		goto e
	}
	Y = dp
	goto aG
aJ:
	fH = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(E))) = fH
	dt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dt | 2
	goto b
aK:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn261(m, E, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		az = bh
		aA = bi
		aJ = ak
		aB = 2
		goto e
	}
	goto b
E:
	bK = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bK
	Z = base.B2i32(base.I32_wrap_i64(bK) == 0)
	goto F
G:
	bj = dI
	goto H
I:
	bk = Z
	bl = o
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto aO
	}
	aa = bk
	ab = bl
aP:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto aQ
	}
aR:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	ac = aa
	p = ab
aT:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 4) != 0 {
		goto aU
	}
	ag = ac
aV:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 5) != 0 {
		goto aW
	}
	bs = ag
aX:
	eq = m.G1
	if eq != 0 {
		goto aY
	}
	ah = c + 16
aZ:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(g == 6) != 0 {
		goto a0
	}
a1:
	eU = m.G1
	if eU == 0 {
		goto a2
	}
	bx = ah
a3:
	by = bx
	bz = p
	goto J
aO:
	fI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = fI
	aa = c + 16
	ab = c + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn256(m, aa, f, ab)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		i = f
		j = aa
		k = h
		l = ab
		n = 3
		goto a
	}
	goto aR
aS:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = dO
	p = dN
	goto aT
aU:
	aC = 0
	dQ = m.G1
	if dQ == 2 {
		goto a4
	}
	ae = ac
	aD = p
	bm = aC
	bn = aC
a5:
	dZ = m.G1
	if dZ == 2 {
		goto a6
	}
	bo = aC
a7:
	d6 = m.G1
	if d6 == 0 {
		goto a8
	}
	aE = bm
	aF = bn
a9:
	d9 = m.G1
	bp = 0
	if base.B2i32(d9 == bp)|base.B2i32(bo == bp) != 0 {
		goto ba
	}
	bq = ae
bb:
	ec = m.G1
	if ec == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		i = f
		j = ac
		k = h
		l = p
		n = 4
		goto a
	}
	ag = br
	goto aV
a4:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ad)))
	dW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = dV
	aD = dW
	bm = dY
	bn = dX
	goto a5
bd:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aE
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	br = 0
	goto h
a6:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bo = d5
	goto a7
a8:
	d7 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	d8 = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aE = d7
	aF = d8
	goto a9
ba:
	m.StepsLeft = b - 1
	ea = Fn9538(m, aE, ae, aD, aF)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto bd
	}
	bq = ea
	goto bb
bc:
	br = bq
	goto h
aW:
	m.StepsLeft = b - 1
	eo = Fn4031(m, h, ag)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = f
		j = ag
		k = h
		l = p
		n = 5
		goto a
	}
	bs = eo
	goto aX
aY:
	ah = bs
	goto aZ
a0:
	es = m.G1
	if es == 2 {
		goto be
	}
	ai = ah
	aj = f
bf:
	ez = m.G1
	if ez == 2 {
		goto bg
	}
	bu = 0
bh:
	eG = m.G1
	if eG|aj == 0 {
		goto bi
	}
	eI = m.G1
	bv = 0
	if base.B2i32(eI == bv)|base.B2i32(bu == bv) != 0 {
		goto bj
	}
f:
	eT = m.G1
	if eT == 1 {
		i = f
		j = ah
		k = h
		l = p
		n = 6
		goto a
	}
	goto a1
be:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 8
	ew = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(bt)))
	ey = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ai = ex
	aj = ey
	goto bf
bk:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = aj
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 8
	goto f
bg:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bu = eF
	goto bh
bi:
	m.StepsLeft = b - 1
	eH = Fn5349(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(eH))) = 28
	fJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint32(ai))) = fJ
	goto f
bj:
	m.StepsLeft = b - 1
	Fn261(m, ai, aj)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bk
	}
	goto f
a2:
	bL = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bL
	aG = base.I32_wrap_i64(bL)
	if aG != 0 {
		bk = aG
		bl = p
		goto aN
	}
	bx = aG
	goto a3
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
L:
	m.StepsLeft = b - 1
	Fn5124(m, u, 25238335)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		i = u
		j = H
		k = I
		l = J
		n = 7
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bE = 0
	e0 = m.G1
	if e0 == 2 {
		goto bl
	}
	bF = bE
bm:
	e7 = m.G1
	if e7 == 2 {
		goto bn
	}
	bG = bE
bo:
	fe = m.G1
	if fe == 0 {
		goto bp
	}
	aH = bF
bq:
	fg = m.G1
	bH = 0
	if base.B2i32(fg == bH)|base.B2i32(bG == bH) != 0 {
		goto br
	}
bs:
	fi = m.G1
	if fi == 0 {
		goto bt
	}
bu:
	ft = m.G1
	if ft == 1 {
		i = bA
		j = bB
		k = bC
		l = bD
		n = 8
		goto a
	}
	goto Q
bl:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bF = e6
	goto bm
bv:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = bI
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bJ = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + bJ
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = aH
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + bJ
	goto bu
bn:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bG = fd
	goto bo
bp:
	ff = *(*int32)(unsafe.Add(a, _consts[5]))
	aH = ff
	goto bq
br:
	bI = 0
	m.StepsLeft = b - 1
	Fn5083(m, aH, 25270311, bI)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bv
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn742(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ai, aj, ak, al, am, A, an, ao, ap, d, T, U, aq, ar, as int32
	var at, au, av, aw, j, ax, ay, V, B, g, az, aA, W, X, Y, C int32
	var aB, Z, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aa, aZ, a0, k, a1, D int32
	var a2, a3, a4, a5, a6, E, a7, a8, a9, n, ab, ac, ba, bb, bc, bd int32
	var be, bf, bg, o, bh, bi, F, f, p, bj, ad, bk, bl, h, bm, bn int32
	var q, bo, bp, r, s, bq, ae, br, bs, l, i, bt, bu, t, bv, bw int32
	var bx, G, H, by, I, J, K, L, bz, bA, bB, bC, bD, bE, N, bF int32
	var bG, bH, af, ag, bI, u, bJ, e, bK, O, bL, bM, v, bN, bO, bP int32
	var P, ah, bQ, bR, Q, R, bS, bT, bU, w, x, y, bV, bW, bX, bY int32
	var bZ, b0, S, b1, b2, b3 int32
	z = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	d = l0
	T = z
	U = z
h:
	aq = m.G1
	if aq == 2 {
		goto i
	}
	j = z
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	B = T
	g = U
l:
	az = m.G1
	if az|B == 0 {
		goto m
	}
	C = B
n:
	aB = m.G1
	Z = 0
	if base.B2i32(aB == Z)|base.B2i32(j == Z) != 0 {
		goto o
	}
	c = C
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	k = c
c:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	u = k
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
u:
	e = u
a:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	O = e
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	v = d
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	P = v
	ah = O
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	Q = P
	R = ah
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 12
	am = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = an
	T = ap
	U = ao
	goto h
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = g
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	m.StepsLeft = b
	return 0
i:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = aw
	goto j
k:
	ay = m.G0
	V = ay - 32
	m.G0 = V
	B = base.B2i32(d&255 == 14)
	g = V
	goto l
m:
	aA = base.B2i32(d == 0)
	if d == 0 {
		k = aA
		goto c
	}
	W = d & 3
	if W != 0 {
		k = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	Y = base.B2i32(X&31 != 20)
	if X&31 != 20 {
		k = Y
		goto c
	}
	C = Y
	goto n
o:
	m.StepsLeft = b - 1
	aC = Fn10001(m, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		w = d
		x = C
		y = 0
		goto b
	}
	c = aC
	goto p
q:
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	if aF == c {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	if aH == c {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aJ == c {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, _consts[9]))
	if aL == c {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[10]))
	if aN == c {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	if aP == c {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, _consts[12]))
	if aR == c {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, _consts[13]))
	if aT == c {
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, _consts[14]))
	if aV == c {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, _consts[15]))
	if aX == c {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, _consts[16]))
	aZ = base.B2i32(c != aa)
	if c != aa {
		O = aZ
		goto w
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	e = a0
	goto a
I:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	e = aG
	goto a
J:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	e = aI
	goto a
K:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	e = aK
	goto a
L:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	e = aM
	goto a
M:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	e = aO
	goto a
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	e = aQ
	goto a
O:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	e = aS
	goto a
P:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	e = aU
	goto a
Q:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	e = aW
	goto a
R:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	e = aY
	goto a
r:
	D = 0
	a2 = m.G1
	if a2 == 2 {
		goto S
	}
	n = d
	ab = D
	ac = D
T:
	ba = m.G1
	if ba == 2 {
		goto U
	}
	o = D
V:
	bh = m.G1
	if bh == 0 {
		goto W
	}
	f = ab
	p = ac
X:
	bj = m.G1
	ad = 0
	if base.B2i32(bj == ad)|base.B2i32(o == ad) != 0 {
		goto Y
	}
	h = n
Z:
	bm = m.G1
	if bm == 0 {
		goto aa
	}
	q = p
ab:
	bo = m.G1
	if bo == 0 {
		goto ac
	}
	r = h
	s = f
ad:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 1) != 0 {
		goto ae
	}
af:
	bs = m.G1
	if bs == 0 {
		goto ag
	}
	l = r
	i = s
ah:
	bt = m.G1
	if bt == 0 {
		goto ai
	}
	t = l
aj:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 2) != 0 {
		goto ak
	}
al:
	bx = m.G1
	if bx == 0 {
		goto am
	}
	G = t
	H = i
e:
	by = m.G1
	if by == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = 1
	bI = m.G1
	if bI == ag {
		w = d
		x = k
		y = ag
		goto b
	}
	u = af
	goto s
S:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 12
	a6 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	a8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	n = a7
	ab = a9
	ac = a8
	goto T
d:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = K
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	af = 0
	goto f
U:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	o = bg
	goto V
W:
	bi = m.G0
	F = bi - 32
	m.G0 = F
	f = F
	p = F + 28
	goto X
Y:
	m.StepsLeft = b - 1
	bk = Fn7494(m, n, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		I = n
		J = f
		K = p
		L = 0
		goto d
	}
	h = bk
	goto Z
aa:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	q = base.B2i32(bn == 0)
	goto ab
ac:
	if q != 0 {
		l = h
		i = f
		goto ah
	}
	if 4294934527 < uint32(h) {
		G = h
		H = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	bp = *(*int32)(unsafe.Add(a, _consts[28]))
	r = bp
	s = f + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5083(m, r, 25368189, s)
	a = m.M
	b = m.StepsLeft
	ae = 1
	br = m.G1
	if br == ae {
		I = r
		J = s
		K = q
		L = ae
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if uint32(l) < 65536 {
		G = l
		H = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	bu = *(*int32)(unsafe.Add(a, _consts[28]))
	t = bu
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5083(m, t, 25368242, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		I = t
		J = i
		K = q
		L = 2
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.G0 = H + 32
	af = G & 65535
	goto f
t:
	if uint32((u-8)&65535) <= 65528 {
		P = d
		ah = u
		goto C
	}
	goto u
v:
	m.G0 = g + 32
	m.StepsLeft = b
	return e
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	bM = *(*int32)(unsafe.Add(a, _consts[0]))
	v = bM
	goto y
z:
	m.StepsLeft = b - 1
	Fn5083(m, v, 25367070, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		w = v
		x = O
		y = 2
		goto b
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = P
	bR = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = bR
	R = g + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn5083(m, Q, 25367070, R)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		w = Q
		x = R
		y = 3
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aR, aS, aT, aU, aV, e, aW, aX, aY, aZ, a0, a1, a2, o, j int32
	var H, aa, ab, p, h, a3, a4, a5, a6, a7, a8, a9, k, ba, bb, ac int32
	var bc, c, I, bd, ad, be, bf, bg, bh, bi, q, bj, bk, bl, bm, r int32
	var J, K, L, bn, bo, bp, bq, br, bs, bt, bu, ae, af, bv, bw, ag int32
	var bx, by, bz, bA, bB, bC, bD, s, bE, bF, bG, ah, bH, N, bI, t int32
	var bJ, O, bK, bL, bM, bN, bO, ai, bP, bQ, u, aj, bR, bS, bT, bU int32
	var bV, bW, bX, ak, bY, al, f, am, bZ, b0, b1, an, b2, b3, P, b4 int32
	var ao, b5, b6, b7, b8, b9, ca, cb, ap, cc, cd, ce, aq, ar, cf, as int32
	var cg, Q, at, ch, ci, au, av, v, d, l, cj, w, ck, x, cl, cm int32
	var cn, co, cp, y, cq, cr, cs, ct, z, R, aw, ax, cu, cv, cw, cx int32
	var cy, cz, cA, ay, cB, cC, cD, S, T, cE, az, cF, cG, aA, cH, cI int32
	var cJ, cK, cL, cM, cN, A, cO, cP, cQ, aB, cR, n, cS, aC, cT, cU int32
	var U, aD, aE, V, W, B, aF, aG, aH, aI, cV, X, cW, aJ, cX, aK int32
	var cY, aL, aM, Y, aN, aO, cZ, c0, aP, aQ, c1, c2, Z, c3, c4, c5 int32
	var C, D, E, F, G, c6, c7, c8, c9, da, db, g, dc, dd, de int32
	i = 0
	aR = m.G1
	if aR == 2 {
		goto g
	}
	o = l0
	j = l1
	H = l2
	aa = i
	ab = i
	p = i
	h = i
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	k = i
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	c = aa
	I = ab
l:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(k == ad) != 0 {
		goto m
	}
	N = o
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
	t = N
p:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	as = t
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	v = as
	d = j
	l = p
t:
	cj = m.G1
	if cj == 0 {
		goto u
	}
	w = v
v:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
	n = h
x:
	cS = m.G1
	if cS == 0 {
		goto y
	}
	aP = w
	aQ = n
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	Z = aP
B:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 3) != 0 {
		goto C
	}
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = aW
	j = a2
	H = aX
	aa = aY
	ab = aZ
	p = a0
	h = a1
	goto h
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = G
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 28
	m.StepsLeft = b
	return 0
i:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	k = a9
	goto j
k:
	bb = m.G0
	ac = bb - 16
	m.G0 = ac
	bc = *(*int32)(unsafe.Add(a, _consts[29]))
	c = ac
	I = bc
	goto l
m:
	be = m.G1
	if be == 2 {
		goto F
	}
	r = H
	J = I
	K = o
	L = j
G:
	bn = m.G1
	bo = m.G1
	if bo == 2 {
		goto H
	}
	ae = 0
I:
	if base.B2i32(bn == 0)|base.B2i32(ae == 0) != 0 {
		goto J
	}
	ag = r
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bH = m.G1
	if bH == 1 {
		C = o
		D = j
		E = p
		F = h
		G = 0
		goto a
	}
	N = ah
	goto n
F:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bj
	J = bk
	K = bl
	L = bm
	goto G
M:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = L
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	ah = 0
	goto b
H:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	ae = bu
	goto I
J:
	af = 1
	m.StepsLeft = b - 1
	bv = Fn10932(m, r, J, K, L, af)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == af {
		goto M
	}
	ag = bv
	goto K
L:
	ah = ag
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = N
	t = c + 12
	goto p
q:
	O = 0
	bK = m.G1
	if bK == 2 {
		goto N
	}
	u = t
	aj = O
O:
	bR = m.G1
	if bR == 2 {
		goto P
	}
	ak = O
Q:
	bY = m.G1
	if bY == 0 {
		goto R
	}
	f = aj
	am = O
S:
	bZ = m.G1
	if bZ == 0 {
		goto T
	}
U:
	b1 = m.G1
	an = 0
	if base.B2i32(b1 == an)|base.B2i32(ak == an) != 0 {
		goto V
	}
	P = f
W:
	b4 = m.G1
	if b4 == 0 {
		goto X
	}
Y:
	ao = P
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	cf = m.G1
	if cf == ar {
		C = t
		D = j
		E = p
		F = h
		G = ar
		goto a
	}
	as = aq
	goto r
N:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(ai)))
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	u = bP
	aj = bQ
	goto O
ab:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = f
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	aq = 0
	goto c
P:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ak = bX
	goto Q
R:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	f = al
	am = base.B2i32(al == 0)
	goto S
T:
	if am != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b0&31 == 5 {
		ao = f
		goto Z
	}
d:
	goto U
V:
	m.StepsLeft = b - 1
	b2 = Fn7683(m, f, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ab
	}
	P = b2
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(u))) = P
	goto Y
aa:
	aq = ao
	goto c
s:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	at = Q + 16
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if ch&32 != 0 {
		goto ac
	}
	au = at
ad:
	av = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = base.B2i32(1073741824 <= uint32(av))
	d = av
	l = au
	goto t
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(at)))
	au = ci
	goto ad
u:
	if v != 0 {
		aP = v
		aQ = h
		goto z
	}
	w = d << 1
	goto v
w:
	x = 0
	cl = m.G1
	if cl == 2 {
		goto ae
	}
	z = x
	R = w
	aw = x
	ax = x
af:
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	ay = x
ah:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	S = aw
	T = ax
aj:
	cE = m.G1
	az = 0
	if base.B2i32(cE == az)|base.B2i32(ay == az) != 0 {
		goto ak
	}
	aA = z
al:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cR = m.G1
	if cR == 1 {
		C = w
		D = d
		E = l
		F = h
		G = 2
		goto a
	}
	n = aB
	goto x
ae:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 16
	cp = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(y)))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cq
	R = cr
	aw = ct
	ax = cs
	goto af
an:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = S
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	aB = 0
	goto e
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ay = cA
	goto ah
ai:
	cC = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	cD = Fn4660(m)
	a = m.M
	b = m.StepsLeft
	S = cC
	T = cD
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn9538(m, S, z, R, T)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto an
	}
	aA = cF
	goto al
am:
	aB = aA
	goto e
y:
	aC = n + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	if cT&32 != 0 {
		goto ao
	}
	U = aC
ap:
	if d == 0 {
		goto f
	}
	aD = 0
	if d != 1 {
		goto aq
	}
	Y = aD
ar:
	aN = U + Y<<1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(Y+l))))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(aO&15)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(aN)+1)) = uint8(cZ)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aO)>>4))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(c0)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return n
ao:
	cU = *(*int32)(unsafe.Add(a, uint32(aC)))
	U = cU
	goto ap
aq:
	aE = 1
	V = aD
	W = 0
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = W + U
	aF = 1
	aG = V + l
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aI = 15
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(aH&aI)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(B+aF))) = uint8(cV)
	X = 4
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aH)>>(uint(X)%32)))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(cW)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aG+aF))))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aJ&aI)+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(B+3))) = uint8(cX)
	aK = 2
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aJ)>>(uint(X)%32)))+uint32(_consts[30]))))
	*(*uint8)(unsafe.Add(a, uint32(B+aK))) = uint8(cY)
	aL = V + aK
	aM = W + X
	if d<<(uint(aE)%32)&2147483644 != aM {
		V = aL
		W = aM
		goto as
	}
	if d&aE == 0 {
		goto f
	}
	Y = aL
	goto ar
A:
	c2 = *(*int32)(unsafe.Add(a, _consts[31]))
	Z = c2
	goto B
C:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25249090, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		C = Z
		D = d
		E = l
		F = aQ
		G = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ag, ah, ai, aj, ak, e, al, am, an, ao, ap, b, j, f, B int32
	var v, aq, ar, as, at, au, av, aw, w, ax, ay, k, az, aA, C, l int32
	var n, aB, D, aC, E, aD, aE, x, aF, aG, F, o, aH, G, H, aI int32
	var aJ, I, J, K, L, N, aK, y, aL, p, d, O, P, aM, aN, aO int32
	var q, aP, Q, aQ, aR, R, aS, S, aT, aU, g, h, T, aV, U, V int32
	var aW, W, aX, X, z, aY, Y, aZ, Z, a0, r, s, A, t, aa, a1 int32
	var a2, a3, ab, ac, ad, ae, af, a4, a5, a6, a7, a8, a9, i, ba, bb int32
	var bc int32
	u = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	b = l0
	j = l1
	f = l2
	B = u
	v = u
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	w = u
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	k = B
j:
	az = m.G1
	if az == 0 {
		goto k
	}
	l = k
	n = v
l:
	aB = m.G1
	if n != 0 {
		goto m
	}
	D = 1
n:
	if D != 0 {
		goto o
	}
	o = l
p:
	aH = m.G1
	if aH == 0 {
		goto q
	}
	J = o
	K = n
r:
	L = J
	N = K
s:
	aK = m.G1
	if aK != 0 {
		goto t
	}
	y = base.B2i32(f == 0)
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	p = N
w:
	d = j
	O = f
	P = y
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aM = m.G1
	if aM == 0 {
		goto y
	}
	q = O
z:
	aP = m.G1
	if q != 0 {
		goto A
	}
	Q = 1
B:
	if Q == 0 {
		goto b
	}
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
	S = q
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
b:
	aU = m.G1
	if aU == 0 {
		goto F
	}
c:
	a3 = m.G1
	if a3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = al
	j = ap
	f = am
	B = an
	v = ao
	goto f
d:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = af
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = c
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	w = aw
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+172))
	k = ay
	goto j
k:
	if k != 0 {
		L = k
		N = v
		goto s
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = *(*int32)(unsafe.Add(a, uint32(b)+36))
	l = C
	n = base.B2i32(uint32(C+5) < uint32(aA))
	goto l
m:
	D = aB
	goto n
o:
	aC = m.G1
	E = 0
	if base.B2i32(aC == E)|base.B2i32(w == E) != 0 {
		goto H
	}
	x = l
I:
	aF = m.G1
	if aF != 0 {
		goto J
	}
	if x == 0 {
		goto K
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	F = aG
L:
	o = F
	goto p
H:
	m.StepsLeft = c - 1
	aD = Fn1774(m, b)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		ab = j
		ac = f
		ad = l
		ae = n
		af = 0
		goto d
	}
	x = aD
	goto I
J:
	F = x
	goto L
K:
	m.StepsLeft = c
	return 0
q:
	G = 1
	H = o + G
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	aI = 32
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	I = aJ + G
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = I
	J = I
	K = H
	goto r
t:
	y = L
	goto u
v:
	if y != 0 {
		goto c
	}
	p = j + f
	goto w
y:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	q = base.B2i32(uint32(aO+5) < uint32(aN))
	goto z
A:
	Q = aP
	goto B
C:
	m.StepsLeft = c - 1
	aR = Fn1774(m, b)
	a = m.M
	c = m.StepsLeft
	R = 1
	aS = m.G1
	if aS == R {
		ab = d
		ac = q
		ad = P
		ae = p
		af = R
		goto d
	}
	S = aR
	goto D
E:
	if S != 0 {
		goto b
	}
	m.StepsLeft = c
	return 0
F:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	h = base.I32_extend8_s(g)
	if 0 <= h {
		r = h
		s = d + 1
		goto a
	}
	if g&224 == 192 {
		goto M
	}
	if g&240 == 224 {
		goto N
	}
	if g&248 != 240 {
		t = d
		aa = g
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + z
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(h)
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y + z
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(aY)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + z
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aZ)
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	r = a0
	s = d + 4
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 1
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(r)
	t = s
	aa = A
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a1 + 1
	a2 = base.B2i32(t != p)
	if t != p {
		d = t
		O = a2
		P = aa
		goto x
	}
	goto c
M:
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(h)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	r = aV
	s = d + 2
	goto a
N:
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + V
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(h)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + V
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(aW)
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	r = aX
	s = d + 3
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	m.StepsLeft = c
	return 1
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, be, bf, bg, bh, bi, i, bj, bk, bl, bm, bn, bo, bp, j, d int32
	var C, aw, ax, ay, D, bq, br, bs, bt, bu, bv, bw, k, bx, by, az int32
	var bz, aA, o, V, E, bA, bB, bC, aB, bD, aC, bE, bF, bG, aD, F int32
	var aE, bH, bI, bJ, aF, bK, aG, aH, bL, p, aI, W, aJ, X, c, e int32
	var bM, bN, aK, bO, aL, G, f, g, bP, H, bQ, aM, bR, bS, aN, bT int32
	var aO, Y, x, bU, I, bV, aP, bW, bX, bY, bZ, b0, Z, b1, b2, b3 int32
	var J, aa, ab, b4, b5, b6, b7, b8, b9, ca, cb, aQ, cc, cd, aR, ce int32
	var cf, cg, ch, ci, cj, ck, ac, cl, cm, cn, aS, aT, co, aU, cp, y int32
	var cq, ad, cr, aV, ae, af, aW, cs, z, ct, cu, K, cv, ag, cw, L int32
	var cx, cy, cz, aX, aY, cA, cB, aZ, a0, l, N, cC, a1, ah, h, cD int32
	var O, cE, cF, cG, a2, cH, a3, ai, P, cI, Q, cJ, a4, cK, cL, cM int32
	var cN, cO, aj, cP, cQ, cR, R, ak, al, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, a5, c0, c1, a6, c2, c3, c4, c5, c6, c7, c8, am, c9, da, db int32
	var a7, dc, a8, dd, S, de, an, df, a9, ao, ap, ba, dg, A, dh, di int32
	var T, dj, aq, dk, ar, dl, dm, dn, do, dp, as, dq, bb, at, au, bc int32
	var dr, B, ds, dt, U, du, bd, av, dv, q, r, s, t, u, v, dw int32
	var dx, dy, dz, dA, dB, n, dC, dD, dE int32
	var dF, dG int64
	_ = dm
	w = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	j = l0
	d = l1
	C = l2
	aw = w
	ax = w
	ay = w
	D = w
o:
	bq = m.G1
	if bq == 2 {
		goto p
	}
	k = w
q:
	bx = m.G1
	if bx == 0 {
		goto r
	}
	W = j
	aJ = C
	X = aw
	c = ax
	e = ay
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	G = W
	f = aJ
	g = X
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	H = G
w:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(k == aM) != 0 {
		goto x
	}
	aN = H
y:
	bT = m.G1
	if bT == 0 {
		goto z
	}
	Y = aN
	x = D
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	I = Y
C:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	aU = I
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	ag = aU
G:
	cw = m.G1
	if cw != 0 {
		goto H
	}
	L = ag - 1
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(k == 2) != 0 {
		goto J
	}
	aX = L
K:
	aY = aX
L:
	cA = m.G1
	if cA == 0 {
		goto M
	}
	aZ = f
N:
	a0 = aY
	l = aZ
	N = x
O:
	cC = m.G1
	if cC == 0 {
		goto P
	}
	ah = a0
	h = g
Q:
	cD = m.G1
	if cD == 0 {
		goto R
	}
	O = ah
S:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 3) != 0 {
		goto T
	}
	a2 = O
U:
	cH = m.G1
	if cH == 0 {
		goto V
	}
	ai = a2
	P = e
W:
	cI = m.G1
	if cI == 0 {
		goto X
	}
	Q = ai
Y:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 4) != 0 {
		goto Z
	}
	a8 = Q
aa:
	dd = m.G1
	if dd == 0 {
		goto ab
	}
	aq = a8
ac:
	dk = m.G1
	if dk != 0 {
		goto ad
	}
	ar = aq - 1
ae:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(k == 5) != 0 {
		goto af
	}
f:
	do = m.G1
	if do == 0 {
		goto ag
	}
	bd = h
ah:
	av = bd
j:
	dv = m.G1
	if dv == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bj
	d = bp
	C = bk
	aw = bl
	ax = bm
	ay = bn
	D = bo
	goto o
a:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = v
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 4
	dB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(n))) = q
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 28
	m.StepsLeft = b
	return 0
p:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	k = bw
	goto q
r:
	by = m.G0
	az = by - 16
	m.G0 = az
	bz = *(*int32)(unsafe.Add(a, uint32(C)))
	aA = 0
	o = *(*int32)(unsafe.Add(a, uint32(C)+4))
	V = 1
	if j == aA {
		p = V
		goto b
	}
	if j&3 != 0 {
		p = V
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	bA = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bA == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E+36)))
	if bB == o {
		goto k
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(o+16))))
	if bC&128 == 0 {
		p = V
		goto b
	}
k:
	aB = 0
	dF = *(*int64)(unsafe.Add(a, uint32(E+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aC = base.I32_wrap_i64(int64(uint64(dF*base.I64_extend_i32_u(j-bD)) >> 48))
	bE = *(*int32)(unsafe.Add(a, uint32(E+int32(uint32(aC)>>3)&8188+316)))
	if int32(uint32(bE)>>(uint(aC)%32))&1 == aB {
		p = aB
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o+776))))
	if bF != 1 {
		goto aj
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if bG&32 != 0 {
		p = 1
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o+780)))
	F = *(*int32)(unsafe.Add(a, uint32(aD&-65536)))
	aE = F + 28
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	bI = bH | 2
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(bI)
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(o+776))) = uint8(bJ)
	aF = 1
	dG = *(*int64)(unsafe.Add(a, uint32(F+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aG = base.I32_wrap_i64(int64(uint64(dG*base.I64_extend_i32_u(aD-bK)) >> 48))
	aH = F + int32(uint32(aG)>>3)&8188 + 1084
	bL = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = int32(int64(bL) | int64(aF<<(uint(aG)%32)))
	p = aF
b:
	aI = p
ak:
	W = aI
	aJ = o
	X = aA
	c = az
	e = bz
	goto s
aj:
	aI = 1
	goto ak
t:
	if W != 0 {
		av = X
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bN == 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(e)+16))
		aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
		G = base.B2i32(aL == 0)
		f = bO
		g = aL
		goto u
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	av = aK
	goto j
v:
	if G != 0 {
		a0 = G
		l = f
		N = D
		goto O
	}
	H = c + 8
	goto w
x:
	m.StepsLeft = b - 1
	bR = Fn9448(m, f, g, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = H
		r = f
		s = g
		t = e
		u = D
		v = 0
		goto a
	}
	aN = bR
	goto y
z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Y = aO
	x = base.B2i32(aO != 1)
	goto A
B:
	if x != 0 {
		ag = Y
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	I = c + 8
	goto C
D:
	aP = 0
	bW = m.G1
	if bW == 2 {
		goto al
	}
	J = f
	aa = I
	ab = aP
am:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto an
	}
	aQ = aP
ao:
	if base.B2i32(b4 == 0)|base.B2i32(aQ == 0) != 0 {
		goto ap
	}
	aR = J
aq:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aT = 1
	co = m.G1
	if co == aT {
		q = I
		r = f
		s = g
		t = e
		u = x
		v = aT
		goto a
	}
	aU = aS
	goto E
al:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	J = b1
	aa = b2
	ab = b3
	goto am
as:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = J
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ab
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aS = 0
	goto l
an:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aQ = cb
	goto ao
ap:
	m.StepsLeft = b - 1
	cc = Fn9462(m, J, aa, ab)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto as
	}
	aR = cc
	goto aq
ar:
	aS = aR
	goto l
F:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cq = m.G0
	ad = cq - 16
	m.G0 = ad
	if y == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, _consts[33]))
	if cr != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn12758(m, y)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = ad + 16
	aY = y
	goto L
at:
	aV = *(*int32)(unsafe.Add(a, _consts[34]))
	if aV == 0 {
		goto au
	}
	z = aV
av:
	if z == 0 {
		K = z
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, _consts[35]))
	if ct != 0 {
		K = z
		goto c
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z+328)))
	m.StepsLeft = b - 1
	Fn5747(m, cu, y)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	cv = Fn5629(m, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, cv, y)
	a = m.M
	b = m.StepsLeft
	goto g
au:
	m.StepsLeft = b - 1
	ae = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	af = 0
	if ae == af {
		K = af
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aW == 0 {
		K = af
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	z = cs
	goto av
H:
	L = ag
	goto I
J:
	m.StepsLeft = b - 1
	cy = Fn9465(m, f, g, 736, L)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		q = L
		r = f
		s = g
		t = e
		u = x
		v = 2
		goto a
	}
	aX = cy
	goto K
M:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = cB
	goto N
P:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ah = base.B2i32(a1 == 0)
	h = a1
	goto Q
R:
	if ah != 0 {
		goto f
	}
	O = c + 12
	goto S
T:
	m.StepsLeft = b - 1
	cF = Fn9448(m, l, h, O)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		q = O
		r = l
		s = h
		t = e
		u = N
		v = 3
		goto a
	}
	a2 = cF
	goto U
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = a3
	P = base.B2i32(a3 != 1)
	goto W
X:
	if P != 0 {
		aq = ai
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	Q = c + 12
	goto Y
Z:
	a4 = 0
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	R = l
	ak = Q
	al = a4
ax:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto ay
	}
	a5 = a4
az:
	if base.B2i32(cS == 0)|base.B2i32(a5 == 0) != 0 {
		goto aA
	}
	a6 = R
aB:
	c2 = m.G1
	if c2 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dc = m.G1
	if dc == 1 {
		q = Q
		r = l
		s = h
		t = P
		u = N
		v = 4
		goto a
	}
	a8 = a7
	goto aa
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	R = cP
	ak = cQ
	al = cR
	goto ax
aD:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(am))) = R
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = al
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	a7 = 0
	goto m
ay:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a5 = cZ
	goto az
aA:
	m.StepsLeft = b - 1
	c0 = Fn9462(m, R, ak, al)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto aD
	}
	a6 = c0
	goto aB
aC:
	a7 = a6
	goto m
ab:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = m.G0
	an = de - 16
	m.G0 = an
	if S == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, _consts[33]))
	if df != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn12758(m, S)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = an + 16
	goto f
aE:
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a9 == 0 {
		goto aF
	}
	A = a9
aG:
	if A == 0 {
		T = A
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, _consts[35]))
	if dh != 0 {
		T = A
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(A+328)))
	m.StepsLeft = b - 1
	Fn5747(m, di, S)
	a = m.M
	b = m.StepsLeft
	goto h
d:
	m.StepsLeft = b - 1
	dj = Fn5629(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, dj, S)
	a = m.M
	b = m.StepsLeft
	goto h
aF:
	m.StepsLeft = b - 1
	ao = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ao
	ap = 0
	if ao == ap {
		T = ap
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	if ba == 0 {
		T = ap
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	A = dg
	goto aG
ad:
	ar = aq
	goto ae
af:
	m.StepsLeft = b - 1
	dm = Fn9465(m, l, h, 736, ar)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		q = ar
		r = l
		s = h
		t = P
		u = N
		v = 5
		goto a
	}
	goto f
ag:
	dp = m.G0
	as = dp - 16
	m.G0 = as
	if d == 0 {
		goto i
	}
	dq = *(*int32)(unsafe.Add(a, _consts[33]))
	if dq != 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn12758(m, d)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = as + 16
	bd = 2
	goto ah
aH:
	bb = *(*int32)(unsafe.Add(a, _consts[34]))
	if bb == 0 {
		goto aI
	}
	B = bb
aJ:
	if B == 0 {
		U = B
		goto e
	}
	ds = *(*int32)(unsafe.Add(a, _consts[35]))
	if ds != 0 {
		U = B
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B+328)))
	m.StepsLeft = b - 1
	Fn5747(m, dt, d)
	a = m.M
	b = m.StepsLeft
	goto i
e:
	m.StepsLeft = b - 1
	du = Fn5629(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5747(m, du, d)
	a = m.M
	b = m.StepsLeft
	goto i
aI:
	m.StepsLeft = b - 1
	at = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = at
	au = 0
	if at == au {
		U = au
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at+28)))
	if bc == 0 {
		U = au
		goto e
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	B = dr
	goto aJ
ai:
	m.G0 = c + 16
	m.StepsLeft = b
	return av
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var C, Q, R, S, T, U, c, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, i, j, g, t, u, h, k, n, o, p, v, ag, ah, ai int32
	var aj, ak, al, am, q, an, D, ao, ap, l, aq, ar, as, E, at, r int32
	var au, av, F, aw, d, ax, w, ay, az, G, H, I, x, J, K, aA int32
	var aB, s, aC, aD, aE, b, aF, L, aG, aH, N, aI, y, z, A, B int32
	var aJ, aK, aL, aM, aN, aO, e, aP, aQ, aR int32
	var aS, aT, O, aU, aV, P, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	C = 0
	Q = m.G1
	if Q == 2 {
		goto b
	}
	i = l0
	j = l1
	g = l2
	t = l3
	u = l4
	h = l5
	k = l6
	n = l7
	o = l8
	p = l9
	v = C
c:
	ag = m.G1
	if ag == 2 {
		goto d
	}
	q = C
e:
	an = m.G1
	D = 0
	if base.B2i32(an == D)|base.B2i32(q == D) != 0 {
		goto f
	}
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	l = base.B2i32(g == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	r = g
k:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto l
	}
	d = r
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
	H = h
	I = l
o:
	x = d
	J = H
	K = I
p:
	aA = m.G1
	if aA == 0 {
		goto q
	}
	s = J
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(q == 2) != 0 {
		goto s
	}
	b = s
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 44
	U = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+40))
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = V
	j = af
	g = W
	t = X
	u = Y
	h = Z
	k = aa
	n = ab
	o = ac
	p = ad
	v = ae
	goto c
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = B
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = A
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 44
	m.StepsLeft = f
	return 0
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	q = am
	goto e
f:
	m.StepsLeft = f - 1
	Fn1320(m, i, g)
	a = m.M
	f = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		y = g
		z = h
		A = v
		B = 0
		goto a
	}
	goto g
h:
	l = v
	goto i
j:
	if l != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(i)+204))
		r = at
		goto k
	}
	aS = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aT
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	E = ar&32767 | as<<15
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	x = g
	J = E
	K = l
	goto p
l:
	m.StepsLeft = f - 1
	av = Fn7427(m, r, 44, 24, 4)
	a = m.M
	f = m.StepsLeft
	F = 1
	aw = m.G1
	if aw == F {
		y = r
		z = h
		A = l
		B = F
		goto a
	}
	d = av
	goto m
n:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = O
	*(*int64)(unsafe.Add(a, uint32(d+12))) = O
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11264
	aU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = aV
	w = *(*int32)(unsafe.Add(a, uint32(i)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = w + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	G = ay&32767 | az<<15
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	H = G
	I = w
	goto o
q:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+204))
	s = aB
	goto r
s:
	m.StepsLeft = f - 1
	aD = Fn7427(m, s, 31, 104, 4)
	a = m.M
	f = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		y = x
		z = s
		A = K
		B = 2
		goto a
	}
	b = aD
	goto t
u:
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = P
	*(*int64)(unsafe.Add(a, uint32(b+12))) = P
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 7936
	aW = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = aX
	L = *(*int32)(unsafe.Add(a, uint32(i)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+208)) = L + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aZ
	aH = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aH & 32767
	*(*int32)(unsafe.Add(a, uint32(b))) = N | aG<<15
	a0 = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a5
	if j != 0 {
		goto v
	}
w:
	m.StepsLeft = f
	return b
v:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI&-32768 | N
	goto w
}
func Fn1260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var F, ap, aq, ar, as, at, s, au, av, aw, ax, b, i, x, y, ay int32
	var az, aA, aB, aC, aD, aE, G, aF, aG, aH, H, aI, aJ, c, aK, aL int32
	var j, aM, I, k, aN, g, aO, t, l, e, J, K, L, N, u, O int32
	var P, Q, R, S, T, aP, U, z, V, n, aQ, aR, aS, aT, aU, aV int32
	var v, aW, aX, aY int32
	var o, W, X, aZ, a0, f, h, Y, Z, aa, ab, A, B, p, w, ac int64
	var ad, q, C, ae, af, ag, D, ah, ai, aj, ak, r, E, al, am, an int64
	var ao int64
	F = 0
	ap = m.G1
	if ap == 2 {
		goto d
	}
	b = l0
	i = l1
	x = l2
	y = F
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	G = F
g:
	aF = m.G1
	if aF == 0 {
		goto h
	}
i:
	aH = m.G1
	H = 0
	if base.B2i32(aH == H)|base.B2i32(G == H) != 0 {
		goto j
	}
	c = y
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
b:
	m.StepsLeft = d
	return
d:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	av = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b = au
	i = av
	x = aw
	y = ax
	goto e
m:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = y
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = d
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	G = aE
	goto g
h:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+241)))
	if aG&8 == 0 {
		goto b
	}
	goto i
j:
	m.StepsLeft = d - 1
	aI = Fn5822(m, 40)
	a = m.M
	d = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto m
	}
	c = aI
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 4294967296
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aL
	o = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = o
	j = 0
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aM != 45 {
		goto n
	}
	I = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = I
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k == 0 {
		n = j
		goto a
	}
	if o < 0 {
		n = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN != base.I32_wrap_i64(o) {
		n = j
		goto a
	}
	g = base.I32_wrap_i64(int64(uint64(o) >> 32))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aO-k < g {
		n = j
		goto a
	}
	W = 0
	X = 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if t <= 0 {
		goto p
	}
	if g < t {
		goto q
	}
	aZ = int64(*(*int32)(unsafe.Add(a, uint32(b)+60)))
	a0 = int64(*(*int32)(unsafe.Add(a, uint32(b)+56)))
	l = k + t
	e = t
	f = aZ
	h = a0
c:
	if e < g {
		goto r
	}
	r = f
	E = h
	T = e
s:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	aP = base.B2i32(r != 0)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aP
	al = 2147483647
	if uint64(al) <= uint64(r) {
		goto t
	}
	am = r
u:
	U = base.I32_wrap_i64(am)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	an = 2147483647
	if uint64(an) <= uint64(E) {
		goto v
	}
	ao = E
w:
	z = base.I32_wrap_i64(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if r != 0 {
		goto x
	}
	V = z
y:
	n = V
a:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	goto b
n:
	I = i
	goto o
p:
	l = k
	e = 0
	f = W
	h = X
	goto c
q:
	l = k
	e = 0
	f = W
	h = X
	goto c
r:
	if (g-e)&1 != 0 {
		goto z
	}
	L = l
	A = f
	B = h
	N = e
A:
	if e != g-1 {
		goto B
	}
	aj = A
	ak = B
C:
	r = aj
	E = ak
	T = g
	goto s
z:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if J != 9 {
		goto D
	}
	aa = f
	ab = (h-1)&-8 + 8
E:
	K = 1
	L = l + K
	A = aa
	B = ab + 1
	N = e + K
	goto A
D:
	if f != 0 {
		goto F
	}
	Y = h
G:
	if J == 32 {
		goto H
	}
	Z = Y
I:
	aa = Z
	ab = h
	goto E
F:
	Y = f
	goto G
H:
	Z = f
	goto I
B:
	u = L
	O = g - N
	p = A
	w = B
J:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if P == 9 {
		goto K
	}
	if p != 0 {
		goto L
	}
	ac = w
M:
	if P == 32 {
		goto N
	}
	ad = ac
O:
	q = ad
	C = w
P:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u+1))))
	if Q != 9 {
		goto Q
	}
	D = q
	ah = C&-8 + 8
R:
	R = 2
	ai = ah + 1
	S = O - R
	if S != 0 {
		u = u + R
		O = S
		p = D
		w = ai
		goto J
	}
	aj = D
	ak = ai
	goto C
K:
	q = p
	C = (w-1)&-8 + 8
	goto P
L:
	ac = p
	goto M
N:
	ad = p
	goto O
Q:
	ae = C + 1
	if q != 0 {
		goto S
	}
	af = ae
T:
	if Q == 32 {
		goto U
	}
	ag = af
V:
	D = ag
	ah = ae
	goto R
S:
	af = q
	goto T
U:
	ag = q
	goto V
t:
	am = al
	goto u
v:
	ao = an
	goto w
x:
	V = U
	goto y
}
func Fn1534(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cn, co, cp, cq, cr, r, cs, ct, cu, cv, cw, cx, cy, H, bf int32
	var I, x, ah, y, bg, cz, cA, cB, cC, cD, cE, cF, g, cG, cH, aB int32
	var bh, cI, aC, bi, cJ, cK, ai, J, cL, cM, aD, bj, cN, bk, cO, cP int32
	var bl, cQ, aj, cR, bm, K, cS, cT, cU, cV, cW, z, cX, cY, cZ, c0 int32
	var c1, c2, ak, aE, aF, aG, aH, bn, c3, c4, c5, c6, c7, c8, c9, bo int32
	var da, db, aI, dc, bp, dd, de, bq, df, dg, dh, di, dj, dk, dl, A int32
	var dm, dn, do, br, dp, aJ, dq, c, aK, dr, bs, ds, dt, du, dv, dw int32
	var bt, dx, dy, d, bu, dz, dA, dB, dC, dD, dE, dF, B, dG, L, dH int32
	var aL, N, dI, bv, aM, dJ, bw, dK, dL, dM, bx, dN, s, dO, dP, dQ int32
	var by, dR, O, dS, dT, dU, aN, dV, dW, al, dX, dY, dZ, aO, aP, d0 int32
	var d1, aQ, d2, d3, d4, P, Q, R, d5, d6, d7, d8, d9, ea, bz, eb int32
	var ec, ed, bA, bB, ee, S, ef, eg, am, eh, bC, an, bD, ao, aR, aS int32
	var ei, bE, ej, ek, el, em, en, bF, eo, ep, ap, bG, eq, aT, er, es int32
	var et, eu, ev, ew, ex, ey, bH, ez, eA, aU, eB, bI, eC, eD, aV, eE int32
	var eF, eG, eH, eI, eJ, bJ, eK, eL, eM, bK, eN, bL, aq, ar, h, eO int32
	var bM, eP, eQ, eR, eS, eT, bN, eU, eV, e, bO, eW, eX, eY, eZ, e0 int32
	var e1, e2, C, e3, T, e4, aW, U, e5, bP, aX, e6, bQ, e7, e8, e9 int32
	var bR, fa, t, fb, fc, fd, bS, fe, V, ff, fg, fh, aY, fi, fj, as int32
	var fk, fl, fm, aZ, a0, fn, fo, a1, fp, fq, fr, W, X, Y, fs, ft int32
	var fu, fv, fw, fx, bT, fy, fz, fA, bU, fB, a2, fC, a3, fD, bV, bW int32
	var D, Z, bX, bY, fE, bZ, b0, b1, fF, fG, a4, at, E, au, fH, fI int32
	var fJ, u, fK, b2, fL, av, aa, fM, fN, b3, fO, fP, fQ, fR, fS, b4 int32
	var fT, fU, aw, b5, fV, fW, fX, fY, fZ, f0, f1, b6, f2, f3, ax, f4 int32
	var b7, a5, f5, f6, F, f7, b8, f8, b9, f9, ga, gb, gc, gd, ge, ca int32
	var gf, gg, gh, cb, gi, cc, cd, ay, gj, gk, gl, a6, gm, ce, gn, gp int32
	var gq, gr, gs, cf, gt, gu, f, cg, gv, gw, gx, gy, gz, gA, gB, G int32
	var gC, ab, gD, a7, ac, gE, ch, a8, gF, ci, gG, gH, gI, cj, gJ, v int32
	var gK, gL, gM, ck, gN, ad, gO, gP, gQ, a9, gR, gS, az, gT, gU, gV int32
	var ba, bb, gW, gX, bc, gY, gZ, g0, ae, af, ag, g1, g2, g3, g4, g5 int32
	var g6, cl, g7, g8, g9, cm, ha, bd, hb, be, hc, aA, hd, i, j, k int32
	var l, n, o, p, he, hf, hg, hh, hi, hj, w, hk, hl, hm int32
	q = 0
	cn = m.G1
	if cn == 2 {
		goto t
	}
	H = l0
	bf = q
	I = q
	x = q
	ah = q
	y = q
	bg = q
u:
	cz = m.G1
	if cz == 2 {
		goto v
	}
	g = q
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	ai = bf
	J = bg
y:
	cL = m.G1
	if cL == 0 {
		goto z
	}
	aj = ai
A:
	cR = m.G1
	bm = 0
	if base.B2i32(cR == bm)|base.B2i32(g == bm) != 0 {
		goto B
	}
	aJ = H
C:
	dq = m.G1
	if dq == 0 {
		aA = aJ
		goto e
	}
	c = aJ
	aK = aj
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
	S = aK
F:
	ef = m.G1
	if ef == 0 {
		goto G
	}
	am = ah
H:
	eh = m.G1
	if eh == 0 {
		goto I
	}
	ao = S
	aR = I
	aS = am
J:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	bL = aS
L:
	aq = ao
	ar = aR
	h = bL
i:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
	a2 = aq
N:
	fC = m.G1
	if fC == 0 {
		goto O
	}
	bV = ar
	bW = x
P:
	D = a2
	Z = bV
	bX = bW
	bY = y
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = m.G1
	if fE == 0 {
		goto R
	}
	at = Z
	E = bX
	au = bY
S:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	u = at
U:
	fK = m.G1
	if fK == 0 {
		goto V
	}
	av = D
	aa = au
W:
	fM = m.G1
	if fM|av != 0 {
		goto X
	}
	cd = 1
	ay = u<<(uint(cd)%32) | cd
Y:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	a6 = ay
aa:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	bd = a6
ac:
	hb = m.G1
	if hb == 0 {
		goto ad
	}
ae:
	aA = c
e:
	hd = m.G1
	if hd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 28
	cr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	ct = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(r)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(r)+4))
	H = cs
	bf = cy
	I = ct
	x = cu
	ah = cv
	y = cw
	bg = cx
	goto u
a:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = p
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = J
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 28
	m.StepsLeft = b
	return 0
v:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	g = cF
	goto w
x:
	cH = m.G0
	aB = 16
	bh = cH - aB
	m.G0 = bh
	cI = m.G0
	aC = cI - aB
	m.G0 = aC
	m.StepsLeft = b - 1
	bi = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bi
	cJ = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	cK = Fn10846(m, cJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aC + aB
	ai = base.B2i32(cK != 0)
	J = bh
	goto y
z:
	if ai != 0 {
		c = H
		aK = ai
		goto D
	}
	cM = m.G0
	aD = cM - 16
	m.G0 = aD
	m.StepsLeft = b - 1
	bj = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bj
	cN = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	bk = Fn10870(m, cN)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto ag
	}
	bl = 0
ah:
	m.G0 = aD + 16
	m.StepsLeft = b - 1
	cQ = Fn10019(m, bl)
	a = m.M
	b = m.StepsLeft
	aj = cQ
	goto A
ag:
	cO = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+32)))
	bl = cP
	goto ah
B:
	K = 0
	cS = m.G1
	if cS == 2 {
		goto ai
	}
	ak = H
	aE = aj
	aF = K
	aG = K
	aH = K
	bn = K
aj:
	c3 = m.G1
	if c3 == 2 {
		goto ak
	}
	bo = K
al:
	da = m.G1
	if da == 0 {
		goto am
	}
	aI = bn
an:
	dc = m.G1
	bp = 0
	if base.B2i32(dc == bp)|base.B2i32(bo == bp) != 0 {
		goto ao
	}
	bq = ak
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dp = m.G1
	if dp == 1 {
		i = H
		j = aj
		k = I
		l = x
		n = ah
		o = y
		p = 0
		goto a
	}
	aJ = br
	goto C
ai:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 24
	cW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ak = cX
	aE = cY
	aF = cZ
	aG = c0
	aH = c1
	bn = c2
	goto aj
ar:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = 0
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aI
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 24
	br = 0
	goto j
ak:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bo = c9
	goto al
am:
	m.StepsLeft = b - 1
	db = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	aI = db
	goto an
ao:
	m.StepsLeft = b - 1
	dd = Fn4917(m, ak, aE, aF, aG, aH, aI)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto ar
	}
	bq = dd
	goto ap
aq:
	br = bq
	goto j
E:
	bs = 0
	ds = m.G1
	if ds == 2 {
		goto as
	}
	d = c
	bu = bs
at:
	dz = m.G1
	if dz == 2 {
		goto au
	}
	B = bs
av:
	dG = m.G1
	if dG != 0 {
		goto aw
	}
	L = base.B2i32(d == 0)
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	N = L
az:
	dI = m.G1
	if N != 0 {
		goto aA
	}
	bv = 1
aB:
	aM = 0
	dJ = m.G1
	if base.B2i32(dJ == aM)|base.B2i32(B == aM) != 0 {
		goto aC
	}
	bw = aM
aD:
	if bw != 0 {
		goto aE
	}
aF:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(B == 1) != 0 {
		goto aG
	}
	s = N
aH:
	dO = m.G1
	if dO == 0 {
		goto aI
	}
	O = s
f:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(B == 2) != 0 {
		goto aJ
	}
aK:
	dU = m.G1
	if dU == 0 {
		goto aL
	}
	aN = O
aM:
	dV = m.G1
	if dV == 0 {
		goto aN
	}
	al = d
aO:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(B == 3) != 0 {
		goto aP
	}
aQ:
	dZ = m.G1
	if dZ == 0 {
		goto aR
	}
	aO = al
	aP = aN
k:
	d0 = m.G1
	if d0 == 0 {
		goto aS
	}
	aQ = aO
aT:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(B == 4) != 0 {
		goto aU
	}
aV:
	d4 = m.G1
	if d4 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bB = 1
	ee = m.G1
	if ee == bB {
		i = c
		j = aK
		k = I
		l = x
		n = ah
		o = y
		p = bB
		goto a
	}
	S = bA
	goto F
as:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bt)))
	dy = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	d = dx
	bu = dy
	goto at
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = R
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = P
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = Q
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	bA = 0
	goto l
au:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	B = dF
	goto av
aw:
	L = bu
	goto ax
ay:
	if L != 0 {
		O = L
		goto f
	}
	if d&3 != 0 {
		O = L
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&2048 != 0 {
		O = aL
		goto f
	}
	N = base.B2i32(aL&16415 != 16389)
	goto az
aA:
	bv = dI
	goto aB
aC:
	bw = bv
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn9582(m, d)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		P = d
		Q = N
		R = 0
		goto b
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	dM = Fn5128(m, d, 25746428)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dN = m.G1
	if dN == bx {
		P = d
		Q = N
		R = bx
		goto b
	}
	s = dM
	goto aH
aI:
	if s == 0 {
		aN = s
		goto aM
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dP&1 == 0 {
		aO = d
		aP = s
		goto k
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+16)))
	dR = base.B2i32(by&1 == 0)
	if by&1 == 0 {
		aO = dR
		aP = s
		goto k
	}
	bA = s
	goto l
aJ:
	m.StepsLeft = b - 1
	Fn5227(m, d)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		P = d
		Q = O
		R = 2
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dW = *(*int32)(unsafe.Add(a, _consts[38]))
	al = dW
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5083(m, al, 25238680, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		P = al
		Q = aN
		R = 3
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	d1 = *(*int32)(unsafe.Add(a, _consts[38]))
	aQ = d1
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5083(m, aQ, 25252623, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		P = aQ
		Q = aP
		R = 4
		goto b
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	eg = *(*int32)(unsafe.Add(a, uint32(S)+4))
	am = eg
	goto H
I:
	if am != 0 {
		aq = S
		ar = I
		h = am
		goto i
	}
	bC = 0
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	bD = base.B2i32(an == 2)
	if an == 2 {
		aq = an
		ar = bD
		h = bC
		goto i
	}
	ao = an
	aR = bD
	aS = bC
	goto J
K:
	bE = 0
	ej = m.G1
	if ej == 2 {
		goto aX
	}
	ap = ao
	bG = bE
aY:
	eq = m.G1
	if eq != 0 {
		goto aZ
	}
	aT = 0
a0:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto a1
	}
	bH = bE
a2:
	if base.B2i32(er == 0)|base.B2i32(bH == 0) != 0 {
		goto a3
	}
	aU = ap
a4:
	eB = m.G1
	if eB == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eN = m.G1
	if eN == 1 {
		i = c
		j = ao
		k = aR
		l = x
		n = aS
		o = y
		p = 2
		goto a
	}
	bL = bK
	goto L
a6:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ap
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aT
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 8
	bK = 0
	goto m
aX:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bF)))
	ep = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ap = eo
	bG = ep
	goto aY
aZ:
	aT = bG
	goto a0
a1:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bH = ey
	goto a2
a3:
	m.StepsLeft = b - 1
	ez = Fn4608(m, ap)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a6
	}
	aU = ez
	goto a4
a5:
	if aU < 0 {
		aV = aT
		goto n
	}
	bI = aU & 16777215
	eC = *(*int32)(unsafe.Add(a, _consts[39]))
	if eC <= bI {
		aV = 0
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[40])))
	aV = eD
n:
	bK = aV
	goto m
M:
	bM = 0
	eP = m.G1
	if eP == 2 {
		goto a7
	}
	e = c
	bO = bM
a8:
	eW = m.G1
	if eW == 2 {
		goto a9
	}
	C = bM
ba:
	e3 = m.G1
	if e3 != 0 {
		goto bb
	}
	T = base.B2i32(e == 0)
bc:
	e4 = m.G1
	if e4 == 0 {
		goto bd
	}
	U = T
be:
	e5 = m.G1
	if U != 0 {
		goto bf
	}
	bP = 1
bg:
	aX = 0
	e6 = m.G1
	if base.B2i32(e6 == aX)|base.B2i32(C == aX) != 0 {
		goto bh
	}
	bQ = aX
bi:
	if bQ != 0 {
		goto bj
	}
bk:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(C == 1) != 0 {
		goto bl
	}
	t = U
bm:
	fb = m.G1
	if fb == 0 {
		goto bn
	}
	V = t
g:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(C == 2) != 0 {
		goto bo
	}
bp:
	fh = m.G1
	if fh == 0 {
		goto bq
	}
	aY = V
br:
	fi = m.G1
	if fi == 0 {
		goto bs
	}
	as = e
bt:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(C == 3) != 0 {
		goto bu
	}
bv:
	fm = m.G1
	if fm == 0 {
		goto bw
	}
	aZ = as
	a0 = aY
o:
	fn = m.G1
	if fn == 0 {
		goto bx
	}
	a1 = aZ
by:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(C == 4) != 0 {
		goto bz
	}
bA:
	fr = m.G1
	if fr == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fB = m.G1
	if fB == 1 {
		i = c
		j = aq
		k = ar
		l = x
		n = h
		o = y
		p = 3
		goto a
	}
	a2 = bU
	goto N
a7:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(bN)))
	eV = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	e = eU
	bO = eV
	goto a8
c:
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = Y
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 4
	fx = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = W
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = X
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 8
	bU = 0
	goto p
a9:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	C = e2
	goto ba
bb:
	T = bO
	goto bc
bd:
	if T != 0 {
		V = T
		goto g
	}
	if e&3 != 0 {
		V = T
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if aW&2048 != 0 {
		V = aW
		goto g
	}
	U = base.B2i32(aW&16415 != 16389)
	goto be
bf:
	bP = e5
	goto bg
bh:
	bQ = bP
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn9582(m, e)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		W = e
		X = U
		Y = 0
		goto c
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	e9 = Fn5128(m, e, 25746428)
	a = m.M
	b = m.StepsLeft
	bR = 1
	fa = m.G1
	if fa == bR {
		W = e
		X = U
		Y = bR
		goto c
	}
	t = e9
	goto bm
bn:
	if t == 0 {
		aY = t
		goto br
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fc&1 == 0 {
		aZ = e
		a0 = t
		goto o
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+16)))
	fe = base.B2i32(bS&1 == 0)
	if bS&1 == 0 {
		aZ = fe
		a0 = t
		goto o
	}
	bU = t
	goto p
bo:
	m.StepsLeft = b - 1
	Fn5227(m, e)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		W = e
		X = V
		Y = 2
		goto c
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	fj = *(*int32)(unsafe.Add(a, _consts[38]))
	as = fj
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5083(m, as, 25238680, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		W = as
		X = aY
		Y = 3
		goto c
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	fo = *(*int32)(unsafe.Add(a, _consts[38]))
	a1 = fo
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5083(m, a1, 25252623, 0)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		W = a1
		X = a0
		Y = 4
		goto c
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	fD = base.B2i32(a3 == 2)
	if a3 == 2 {
		aA = c
		goto e
	}
	bV = a3
	bW = fD
	goto P
R:
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if b0 <= bZ {
		aA = c
		goto e
	}
	b1 = Z + 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+1)))
	if fF&32 != 0 {
		goto bC
	}
	a4 = b1
bD:
	at = a4 + bZ
	E = b0 + a4
	au = J + 12
	goto S
bC:
	fG = *(*int32)(unsafe.Add(a, uint32(b1)))
	a4 = fG
	goto bD
T:
	m.StepsLeft = b - 1
	fI = Fn4654(m, at, E, au, h)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = c
		j = D
		k = at
		l = E
		n = h
		o = au
		p = 4
		goto a
	}
	u = fI
	goto U
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b2 + fL
	av = base.B2i32(1073741823 < uint32(u))
	aa = b2
	goto W
X:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 5) != 0 {
		goto bE
	}
	cc = av
bF:
	ay = cc
	goto Y
bE:
	b3 = 0
	fO = m.G1
	if fO == 2 {
		goto bG
	}
	aw = u
	b5 = b3
bH:
	fV = m.G1
	if fV == 2 {
		goto bI
	}
	b6 = b3
bJ:
	f2 = m.G1
	if f2 == 0 {
		goto bK
	}
	ax = b5
bL:
	f4 = m.G1
	b7 = 0
	if base.B2i32(f4 == b7)|base.B2i32(b6 == b7) != 0 {
		goto bM
	}
	F = ax
bN:
	f7 = m.G1
	if f7 == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gi = m.G1
	if gi == 1 {
		i = c
		j = av
		k = u
		l = E
		n = h
		o = aa
		p = 5
		goto a
	}
	cc = cb
	goto bF
bG:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 8
	fS = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fS)))
	fT = *(*int32)(unsafe.Add(a, uint32(b4)))
	fU = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	aw = fT
	b5 = fU
	goto bH
bP:
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = 0
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 4
	ge = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aw
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = ax
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 8
	cb = 0
	goto q
bI:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	b6 = f1
	goto bJ
bK:
	f3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = f3
	goto bL
bM:
	a5 = 1
	m.StepsLeft = b - 1
	f5 = Fn4221(m, ax, a5, a5)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == a5 {
		goto bP
	}
	F = f5
	goto bN
bO:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if b8&16384 != 0 {
		goto bQ
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = aw
	b9 = 1
bR:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = b9
	cb = F
	goto q
bQ:
	*(*int32)(unsafe.Add(a, uint32(F))) = b8&-16744449 | 32768
	b9 = aw
	goto bR
Z:
	m.StepsLeft = b - 1
	gk = Fn11098(m, ay)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		i = c
		j = ay
		k = u
		l = E
		n = h
		o = aa
		p = 6
		goto a
	}
	a6 = gk
	goto aa
ab:
	ce = 0
	gn = m.G1
	if gn == 2 {
		goto bS
	}
	f = c
	cg = ce
bT:
	gv = m.G1
	if gv == 2 {
		goto bU
	}
	G = ce
bV:
	gC = m.G1
	if gC != 0 {
		goto bW
	}
	ab = base.B2i32(f == 0)
bX:
	gD = m.G1
	if gD == 0 {
		goto bY
	}
	ac = ab
bZ:
	gE = m.G1
	if ac != 0 {
		goto b0
	}
	ch = 1
b1:
	a8 = 0
	gF = m.G1
	if base.B2i32(gF == a8)|base.B2i32(G == a8) != 0 {
		goto b2
	}
	ci = a8
b3:
	if ci != 0 {
		goto b4
	}
b5:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(G == 1) != 0 {
		goto b6
	}
	v = ac
b7:
	gK = m.G1
	if gK == 0 {
		goto b8
	}
	ad = v
h:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(G == 2) != 0 {
		goto b9
	}
ca:
	gQ = m.G1
	if gQ == 0 {
		goto cb
	}
	a9 = ad
cc:
	gR = m.G1
	if gR == 0 {
		goto cd
	}
	az = f
ce:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(G == 3) != 0 {
		goto cf
	}
cg:
	gV = m.G1
	if gV == 0 {
		goto ch
	}
	ba = az
	bb = a9
r:
	gW = m.G1
	if gW == 0 {
		goto ci
	}
	bc = ba
cj:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(G == 4) != 0 {
		goto ck
	}
cl:
	g0 = m.G1
	if g0 == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ha = m.G1
	if ha == 1 {
		i = c
		j = a6
		k = u
		l = E
		n = h
		o = aa
		p = 7
		goto a
	}
	bd = cm
	goto ac
bS:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 8
	gs = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(cf)))
	gu = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	f = gt
	cg = gu
	goto bT
d:
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = ag
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 4
	g6 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ae
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = af
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 8
	cm = 0
	goto s
bU:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	G = gB
	goto bV
bW:
	ab = cg
	goto bX
bY:
	if ab != 0 {
		ad = ab
		goto h
	}
	if f&3 != 0 {
		ad = ab
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7&2048 != 0 {
		ad = a7
		goto h
	}
	ac = base.B2i32(a7&16415 != 16389)
	goto bZ
b0:
	ch = gE
	goto b1
b2:
	ci = ch
	goto b3
b4:
	m.StepsLeft = b - 1
	Fn9582(m, f)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		ae = f
		af = ac
		ag = 0
		goto d
	}
	goto b5
b6:
	m.StepsLeft = b - 1
	gI = Fn5128(m, f, 25746428)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gJ = m.G1
	if gJ == cj {
		ae = f
		af = ac
		ag = cj
		goto d
	}
	v = gI
	goto b7
b8:
	if v == 0 {
		a9 = v
		goto cc
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if gL&1 == 0 {
		ba = f
		bb = v
		goto r
	}
	gM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+16)))
	gN = base.B2i32(ck&1 == 0)
	if ck&1 == 0 {
		ba = gN
		bb = v
		goto r
	}
	cm = v
	goto s
b9:
	m.StepsLeft = b - 1
	Fn5227(m, f)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		ae = f
		af = ad
		ag = 2
		goto d
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	gS = *(*int32)(unsafe.Add(a, _consts[38]))
	az = gS
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5083(m, az, 25238680, 0)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		ae = az
		af = a9
		ag = 3
		goto d
	}
	goto cg
ch:
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	gX = *(*int32)(unsafe.Add(a, _consts[38]))
	bc = gX
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn5083(m, bc, 25252623, 0)
	a = m.M
	b = m.StepsLeft
	gZ = m.G1
	if gZ == 1 {
		ae = bc
		af = bb
		ag = 4
		goto d
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	hc = base.B2i32(be != 2)
	if be != 2 {
		D = bd
		Z = be
		bX = hc
		bY = aa
		goto Q
	}
	goto ae
af:
	m.G0 = J + 16
	m.StepsLeft = b
	return aA
}
func Fn1784(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, b, R, S int32
	var T, U, V, az, aA, aB, aC, aD, aE, aF, h, aG, L, d, aH, aI int32
	var W, j, aJ, u, X, N, v, w, O, k, aK, aL, x, aM, Y, aN int32
	var aO, aP, aQ, Z, aa, y, l, aR, ab, z, A, aS, aT, B, aU, ac int32
	var aV, aW, aX, aY, ad, ae, C, n, aZ, af, D, E, a0, a1, F, a2 int32
	var a3, a4, a5, a6, ag, ah, G, o, a7, ai, H, I, a8, a9, J, ba int32
	var bb, bc, bd, be, aj, ak, P, Q, bf, bg, K, bh, bi, bj, al, am int32
	var an, e, bk, p, q, r, s, t, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, bt int32
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	b = l0
	R = f
	S = f
	T = f
	U = f
	V = f
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	h = f
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	L = R
	d = S
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	N = L
	v = d
	w = T
	O = U
	k = V
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	x = N
m:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(h == Y) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	Z = x
	aa = k
q:
	y = Z
	l = aa
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	z = v
	A = w
t:
	aS = m.G1
	if aS == 0 {
		goto u
	}
	B = y
v:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ad = B
	ae = l
z:
	C = ad
	n = ae
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	D = z
	E = A
C:
	a0 = m.G1
	if a0 == 0 {
		goto D
	}
	F = C
E:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	ag = F
	ah = n
I:
	G = ag
	o = ah
J:
	a7 = m.G1
	if a7 == 0 {
		goto K
	}
	H = D
	I = E
L:
	a8 = m.G1
	if a8 == 0 {
		goto M
	}
	J = G
N:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	aj = J
	ak = o
R:
	P = aj
	Q = ak
S:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	K = H
U:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto V
	}
W:
	bj = m.G1
	if bj == 0 {
		goto X
	}
	an = K
Y:
	e = an
a:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b = at
	R = au
	S = av
	T = aw
	U = ay
	V = ax
	goto e
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = t
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 24
	m.StepsLeft = c
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	h = aF
	goto g
h:
	L = base.B2i32(b == 0)
	d = -2
	goto i
j:
	if L != 0 {
		e = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aI == 0 {
		e = d
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if W == 0 {
		e = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if j == 0 {
		e = d
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aJ != b {
		e = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	switch u - 57 {
	case 0, 12, 16, 34, 46, 56:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		e = d
		goto a
	default:
	}
	if u == 666 {
		goto c
	}
	if u != 42 {
		e = d
		goto a
	}
c:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = j
	v = X
	w = base.B2i32(X == 0)
	O = u
	k = W
	goto k
l:
	if w != 0 {
		y = N
		l = k
		goto r
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = aL
	goto m
n:
	m.StepsLeft = c - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, x, v)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		p = x
		q = v
		r = w
		s = k
		t = 0
		goto b
	}
	goto o
p:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Z = aQ
	aa = aP
	goto q
s:
	ab = *(*int32)(unsafe.Add(a, uint32(y)+68))
	z = ab
	A = base.B2i32(ab == 0)
	goto t
u:
	if A != 0 {
		C = y
		n = l
		goto A
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = aT
	goto v
w:
	m.StepsLeft = c - 1
	m.T0[l].(func(*base.Module, int32, int32))(m, B, z)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aV = m.G1
	if aV == ac {
		p = B
		q = z
		r = A
		s = l
		t = ac
		goto b
	}
	goto x
y:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ad = aY
	ae = aX
	goto z
B:
	af = *(*int32)(unsafe.Add(a, uint32(C)+64))
	D = af
	E = base.B2i32(af == 0)
	goto C
D:
	if E != 0 {
		G = C
		o = n
		goto J
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = a1
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[n].(func(*base.Module, int32, int32))(m, F, D)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		p = F
		q = D
		r = E
		s = n
		t = 2
		goto b
	}
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ag = a6
	ah = a5
	goto I
K:
	ai = *(*int32)(unsafe.Add(a, uint32(G)+56))
	H = ai
	I = base.B2i32(ai == 0)
	goto L
M:
	if I != 0 {
		P = G
		Q = o
		goto S
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	J = a9
	goto N
O:
	m.StepsLeft = c - 1
	m.T0[o].(func(*base.Module, int32, int32))(m, J, H)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		p = J
		q = H
		r = I
		s = o
		t = 3
		goto b
	}
	goto P
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	be = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aj = be
	ak = bd
	goto R
T:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = bg
	goto U
V:
	m.StepsLeft = c - 1
	m.T0[Q].(func(*base.Module, int32, int32))(m, K, P)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		p = P
		q = K
		r = I
		s = Q
		t = 4
		goto b
	}
	goto W
X:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al
	if O == 113 {
		goto aa
	}
	am = al
ab:
	an = am
	goto Y
aa:
	am = -3
	goto ab
Z:
	m.StepsLeft = c
	return e
}
func Fn1809(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var ah, t, e, ai, aj, b, ak, G, H, al, am, an, u, v, I, J int32
	var K, L, N, k, w, x, O, P, y, z, Q, R, S, T, U, V int32
	var W, A, l, n, X, Y, Z, g, aa, o, ao, h, B, ab, p, q int32
	var C, ac, ad, ae, i, r, j, f, ap, af, aq, ag, ar, s, D, as int32
	var E, F, d int32
	ah = m.G0
	t = ah - 16
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if ai == 0 {
		d = e
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if aj == 0 {
		d = e
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		d = e
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)))
	if ak != l0 {
		d = e
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(G-16180) {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if H != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 8 <= uint32(al) {
		goto c
	}
	m.StepsLeft = c
	return -5
a:
	m.StepsLeft = c
	return d
c:
	if G == 16211 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16211
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = int32(uint32(an) >> (uint(u&7) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	if 8 <= uint32(u) {
		goto f
	}
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	o = aa
d:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = o
	B = ao
g:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = 0
	if B == p {
		j = h
		f = p
		goto b
	}
	if 3 < uint32(h) {
		j = h
		f = p
		goto b
	}
	q = h
	C = p
h:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(C+ab))))
	if ac != 0 {
		goto i
	}
	ad = 4 - q
j:
	if 2 <= uint32(q) {
		goto k
	}
	ae = 0
l:
	if ae == ac {
		goto m
	}
	i = ad
n:
	r = C + 1
	if uint32(B) <= uint32(r) {
		j = i
		f = r
		goto b
	}
	if uint32(i) < 4 {
		q = i
		C = r
		goto h
	}
	j = i
	f = r
b:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + ab
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	af = ap + f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aq - f
	if j != 4 {
		goto o
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if ag != -1 {
		goto p
	}
	s = 0
q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = D
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto r
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16191
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = -4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ag
	F = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = af
	d = E
	goto a
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	h = am
	B = H
	goto g
f:
	I = u - 8
	J = 3
	K = int32(uint32(I)>>(uint(J)%32)) + 1
	L = K & J
	if 24 <= uint32(I) {
		goto t
	}
	O = v
	P = 0
u:
	y = O
	z = P
	Q = L
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint8)(unsafe.Add(a, uint32(t+12+z))) = uint8(y)
	R = int32(uint32(y) >> 8)
	S = 1
	T = z + S
	U = Q - S
	if U != 0 {
		y = R
		z = T
		Q = U
		goto v
	}
	V = R
	W = T - 1
w:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	l = A
	n = A
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t+12+n))))
	if X != 0 {
		goto y
	}
	Y = 4 - l
z:
	if 2 <= uint32(l) {
		goto A
	}
	Z = 0
B:
	if Z == X {
		goto C
	}
	g = Y
D:
	if uint32(W) <= uint32(n) {
		o = g
		goto d
	}
	if uint32(g) < 4 {
		l = g
		n = n + 1
		goto x
	}
	o = g
	goto d
t:
	N = v
	k = -1
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(t+k+13))) = N
	w = 0
	x = k + 4
	if 0-K&1073741820+x != -1 {
		N = w
		k = x
		goto E
	}
	if L == 0 {
		V = w
		W = x
		goto w
	}
	O = w
	P = k + 5
	goto u
y:
	Y = 0
	goto z
A:
	Z = 255
	goto B
C:
	g = l + 1
	goto D
i:
	ad = 0
	goto j
k:
	ae = 255
	goto l
m:
	i = q + 1
	goto n
o:
	m.StepsLeft = c
	return -3
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = ar & -5
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = s & 1
	goto s
}
func Fn1929(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, br, bs, bt, bu, bv, h, bw, bx, by, bz, bA, bB, bC, c, l int32
	var g, aB, aC, y, z, bD, bE, bF, bG, bH, bI, bJ, i, bK, aD, N int32
	var n, bL, aE, bM, aF, A, bN, bO, bP, bQ, bR, B, bS, bT, bU, bV int32
	var bW, O, aG, aH, aI, aJ, bX, bY, bZ, b0, b1, b2, b3, P, b4, b5 int32
	var aK, aL, aM, ag, b6, b7, C, D, E, Q, b8, aN, R, b9, aO, ca int32
	var cb, F, cc, aP, o, aQ, cd, aR, S, ce, cf, aS, cg, p, ch, ah int32
	var ci, T, cj, ck, ai, cl, cm, aT, cn, aj, ak, al, am, co, cp, cq int32
	var cr, cs, ct, G, cu, cv, cw, aU, cx, H, cy, cz, cA, aV, cB, aW int32
	var cC, I, aX, cD, cE, aY, aZ, e, d, cF, U, cG, cH, cI, cJ, cK int32
	var an, cL, cM, cN, f, a0, a1, cO, cP, cQ, cR, cS, cT, cU, a2, cV int32
	var a3, V, ao, a4, cW, a5, a6, ap, W, cX, a7, aq, cY, a8, cZ, c0 int32
	var ar, c1, c2, c3, c4, a9, ba, q, as, c5, bb, c6, at, bc, c7, c8 int32
	var c9, da, db, dc, dd, de, df, au, dg, dh, di, J, dj, av, dk, bd int32
	var be, X, K, L, dl, bf, dm, dn, aw, j, bg, do, bh, dp, dq, dr int32
	var ds, dt, du, dv, Y, Z, bi, dw, dx, bj, bk, bl, bm, aa, ab, ac int32
	var dy, ax, ay, bn, dz, ad, bo, ae, af, az, dA, dB, dC, dD, aA, bp int32
	var dE, dF, bq, dG, r, s, t, u, v, w, dH, dI, dJ, dK, dL, dM int32
	var k, dN, dO, dP int32
	_ = dB
	x = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	c = l0
	l = l1
	g = l2
	aB = x
	aC = x
	y = x
	z = x
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	i = x
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	N = aB
	n = aC
n:
	bL = m.G1
	if n != 0 {
		goto o
	}
	aE = 1
p:
	if aE != 0 {
		goto q
	}
	e = l
	d = N
r:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 2) != 0 {
		goto s
	}
	av = n
t:
	dk = m.G1
	if dk == 0 {
		goto u
	}
	X = av
	K = y
	L = z
v:
	dl = m.G1
	if dl != 0 {
		goto w
	}
	if X != 0 {
		ax = e
		ay = d
		bn = X
		goto x
	}
	bf = d + 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dm&32 != 0 {
		goto y
	}
	aw = bf
z:
	j = aw
	bg = base.B2i32(uint32(e) < uint32(aw))
A:
	do = m.G1
	bh = 0
	if base.B2i32(bg|do == bh)&base.B2i32(uint32(e) < uint32(j+K)) == bh {
		goto B
	}
C:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(i == 4) != 0 {
		goto D
	}
E:
	dv = m.G1
	if dv == 0 {
		goto F
	}
	bk = e
	bl = d
	bm = j
G:
	aa = bk
	ab = bl
	ac = bm
e:
	dy = m.G1
	if dy == 0 {
		goto H
	}
	ax = aa
	ay = ab
	bn = ac
x:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	bo = bn
J:
	ae = ax
	af = ay
	az = bo
f:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
L:
	dD = m.G1
	if dD == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	by = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bw
	l = bC
	g = bx
	aB = by
	aC = bz
	y = bA
	z = bB
	goto j
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = w
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 28
	m.StepsLeft = b
	return
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	i = bJ
	goto l
m:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = aD
	n = base.B2i32(aD != 2)
	goto n
o:
	aE = bL
	goto p
q:
	bM = m.G1
	aF = 0
	if base.B2i32(bM == aF)|base.B2i32(i == aF) != 0 {
		goto O
	}
	H = N
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
R:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(i == 1) != 0 {
		goto S
	}
	aW = l
T:
	cC = m.G1
	if cC == 0 {
		goto U
	}
	e = aW
	d = H
	goto r
O:
	A = 0
	bN = m.G1
	if bN == 2 {
		goto V
	}
	O = g
	aG = A
	aH = A
	aI = A
	aJ = A
W:
	bX = m.G1
	if bX == 2 {
		goto X
	}
	P = A
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	C = aG
	D = aH
	E = aI
	Q = aJ
aa:
	b8 = m.G1
	if b8 == 0 {
		goto ab
	}
	R = O
ac:
	b9 = m.G1
	aO = 0
	if base.B2i32(b9 == aO)|base.B2i32(P == aO) != 0 {
		goto ad
	}
	F = C
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	o = R
	aQ = F
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
	S = aQ
ai:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(P == 1) != 0 {
		goto aj
	}
	p = S
ak:
	ch = m.G1
	if ch == 0 {
		goto al
	}
	ah = D
am:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(P == 2) != 0 {
		goto an
	}
	ai = o
ao:
	cl = m.G1
	if cl == 0 {
		goto ap
	}
aq:
	aT = p
ar:
	cn = m.G1
	if cn == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cx = m.G1
	if cx == 1 {
		r = l
		s = N
		t = n
		u = y
		v = z
		w = 0
		goto a
	}
	H = aU
	goto P
V:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	O = bS
	aG = bW
	aH = bT
	aI = bU
	aJ = bV
	goto W
d:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = am
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = Q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	aU = 0
	goto g
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	P = b3
	goto Y
Z:
	b5 = m.G0
	aK = b5 - 16
	m.G0 = aK
	aL = O + 17
	aM = 24
	if uint32(aM) < uint32(aL) {
		goto at
	}
	ag = aM
au:
	m.StepsLeft = b - 1
	b6 = Fn5802(m, ag)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[4]))
	C = base.B2i32(b6 == 0)
	D = ag
	E = aK
	Q = b7
	goto aa
at:
	ag = aL
	goto au
ab:
	if C != 0 {
		o = O
		aQ = C
		goto ag
	}
	m.StepsLeft = b - 1
	aN = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aN
	R = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	ca = Fn5648(m, R, Q, 5, D)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aj = R
		ak = C
		al = D
		am = 0
		goto d
	}
	F = ca
	goto ae
af:
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(F+16))) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(F+12))) = aP
	aT = F
	goto ar
ah:
	m.StepsLeft = b - 1
	aR = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aR
	S = aR
	goto ai
aj:
	m.StepsLeft = b - 1
	cf = Fn5648(m, S, Q, 8197, 24)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cg = m.G1
	if cg == aS {
		aj = o
		ak = S
		al = D
		am = aS
		goto d
	}
	p = cf
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	ah = p + 16
	goto am
an:
	T = 1
	m.StepsLeft = b - 1
	cj = Fn5850(m, T, o, T, T)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == T {
		aj = o
		ak = p
		al = ah
		am = 2
		goto d
	}
	ai = cj
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cm)
	goto aq
as:
	m.G0 = E + 16
	aU = aT
	goto g
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	goto R
S:
	m.StepsLeft = b - 1
	cA = Fn9583(m, H, l, g)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cB = m.G1
	if cB == aV {
		r = l
		s = H
		t = n
		u = y
		v = z
		w = aV
		goto a
	}
	aW = cA
	goto T
U:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = I + 16
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if cD&32 != 0 {
		goto av
	}
	aY = aX
aw:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aY
	if I == aZ {
		goto h
	}
	if I&3 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I+4))) = 0
h:
	m.StepsLeft = b
	return
av:
	cE = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cE
	goto aw
s:
	U = 0
	cG = m.G1
	if cG == 2 {
		goto ax
	}
	f = d
	a0 = U
	a1 = U
ay:
	cO = m.G1
	if cO == 2 {
		goto az
	}
	a2 = U
aA:
	cV = m.G1
	if cV == 0 {
		goto aB
	}
	V = a0
	ao = a1
	a4 = U
aC:
	cW = m.G1
	if cW == 0 {
		goto aD
	}
	ap = V
	W = ao
aE:
	cX = m.G1
	if W != 0 {
		goto aF
	}
	a7 = 1
aG:
	aq = 0
	cY = m.G1
	if base.B2i32(cY == aq)|base.B2i32(a2 == aq) != 0 {
		goto aH
	}
	a8 = aq
aI:
	if a8 != 0 {
		goto aJ
	}
	ar = ap
aK:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	a9 = ar
	ba = W
aM:
	q = a9
	as = ba
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dj = m.G1
	if dj == 1 {
		r = e
		s = d
		t = n
		u = y
		v = z
		w = 2
		goto a
	}
	av = J
	goto t
ax:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(an)))
	cM = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	f = cL
	a0 = cM
	a1 = cN
	goto ay
aP:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(au))) = f
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = W
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	J = 0
	goto b
az:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a2 = cU
	goto aA
aB:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	V = a3
	ao = -17
	a4 = base.B2i32(uint32(a3&532676608) < 12582912)
	goto aC
aD:
	if a4 != 0 {
		q = V
		as = ao
		goto aN
	}
	a5 = 127
	a6 = int32(uint32(V)>>22) & a5
	ap = a6
	W = base.B2i32(a6 != a5)
	goto aE
aF:
	a7 = cX
	goto aG
aH:
	a8 = a7
	goto aI
aJ:
	m.StepsLeft = b - 1
	cZ = Fn4608(m, f)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aP
	}
	ar = cZ
	goto aK
aL:
	m.StepsLeft = b - 1
	c2 = Fn4615(m, ar)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = c4
	ba = -16 - c3
	goto aM
aO:
	if q&8192 == 0 {
		goto aQ
	}
	if q&1073745920 != 0 {
		goto aR
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f+20)))
	J = c9
	goto b
aQ:
	if f == 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	if q&31 != 26 {
		goto c
	}
	if q&118810 == 53274 {
		goto c
	}
	if q&131072 != 0 {
		goto aS
	}
	bb = 1610612736
aT:
	at = bb
aU:
	bc = 66584576
	if at&bc != bc {
		goto aV
	}
	m.StepsLeft = b - 1
	c7 = Fn5644(m, f)
	a = m.M
	b = m.StepsLeft
	J = c7 + as
	goto b
c:
	c6 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	at = c6
	goto aU
aS:
	bb = 1879048193
	goto aT
aV:
	J = as + (int32(uint32(at)>>17)&508 + 12)
	goto b
aR:
	c8 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	J = c8
	goto b
u:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = bd + g
	X = base.B2i32(be <= av)
	K = bd
	L = be
	goto v
w:
	j = X
	bg = L
	goto A
y:
	dn = *(*int32)(unsafe.Add(a, uint32(bf)))
	aw = dn
	goto z
B:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(i == 3) != 0 {
		goto aW
	}
aX:
	dr = m.G1
	if dr == 0 {
		goto aY
	}
	goto C
aW:
	m.StepsLeft = b - 1
	Fn9637(m, d, g)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = e
		s = d
		t = j
		u = K
		v = L
		w = 3
		goto a
	}
	goto aX
aY:
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = e
	ab = ds
	ac = j
	goto e
D:
	m.StepsLeft = b - 1
	Fn9637(m, d, g)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = e
		s = d
		t = j
		u = K
		v = L
		w = 4
		goto a
	}
	goto E
F:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = e - j
	if Z < 0 {
		aa = e
		ab = Y
		ac = Z
		goto e
	}
	bi = Y + 16
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if dw&32 != 0 {
		goto aZ
	}
	bj = bi
a0:
	bk = bj + Z
	bl = Y
	bm = Z
	goto G
aZ:
	dx = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = dx
	goto a0
H:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	ae = aa
	af = ab
	az = ac
	goto f
I:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if !(uint32(g) <= uint32(ad)) {
		*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
		bo = ad
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ad - g
	ae = ax
	af = ay
	az = ad
	goto f
K:
	m.StepsLeft = b - 1
	dB = Fn9583(m, af, ae, g)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		r = ae
		s = af
		t = az
		u = K
		v = L
		w = 5
		goto a
	}
	goto L
M:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = aA + 16
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if dE&32 != 0 {
		goto a1
	}
	bq = bp
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bq + dG
	goto N
a1:
	dF = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dF
	goto a2
}
func Fn1972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, br, d int32
	var r, ae, aC, aD, aE, H, I, bs, bt, bu, bv, bw, bx, by, k, bz int32
	var bA, aF, bB, af, c, bC, J, ag, aG, aH, aI, aJ, K, L, N, O int32
	var bD, aK, bE, bF, aL, bG, bH, aM, P, Q, R, bI, aN, aO, bJ, bK int32
	var bL, bM, bN, l, bO, bP, bQ, bR, bS, bT, ah, ai, aj, ak, s, aP int32
	var bU, bV, bW, bX, bY, bZ, b0, aQ, b1, b2, al, am, b3, aR, b4, b5 int32
	var aS, b6, b7, b8, b9, ca, cb, cc, n, cd, ce, cf, aT, cg, S, ch int32
	var aU, an, aV, ci, cj, ao, T, ck, aW, i, e, U, g, cl, aX, cm int32
	var t, cn, co, cp, cq, cr, u, cs, ct, cu, cv, cw, V, aY, aZ, a0 int32
	var a1, cx, cy, cz, cA, cB, cC, cD, W, cE, cF, a2, a3, a4, ap, cG int32
	var cH, v, w, x, X, cI, a5, Y, cJ, a6, cK, cL, y, cM, a7, o int32
	var a8, cN, a9, Z, cO, cP, ba, cQ, p, cR, aq, cS, aa, cT, cU, ar int32
	var cV, cW, bb, cX, as, at, au, av, cY, cZ, c0, c1, c2, c3, z, c4 int32
	var c5, c6, bc, bd, c7, q, c8, c9, da, db, be, dc, ab, ac, A, dd int32
	var de, df, aw, dg, ax, ad, ay, az, dh, di, aA, dj, dk, dl, aB, dm int32
	var B, C, D, E, F, G, dn, do, dp, dq, dr, ds, h, dt, du, dv int32
	j = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	d = l0
	r = l1
	ae = l2
	aC = j
	aD = j
	aE = j
	H = j
	I = j
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	k = j
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	af = aC
	c = aD
n:
	bC = m.G1
	if bC|af == 0 {
		goto o
	}
	aI = af
	aJ = aE
p:
	K = aI
	L = aJ
	N = H
	O = I
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = m.G1
	if bD == 0 {
		goto q
	}
	P = K
	Q = L
	R = N
r:
	bI = m.G1
	aN = 0
	if base.B2i32(bI == aN)|base.B2i32(k == aN) != 0 {
		goto s
	}
	S = P
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	i = S
	e = Q
	U = R
	g = O
v:
	cl = m.G1
	aX = 0
	if g&base.B2i32(cl == aX) == aX {
		goto w
	}
	ac = i
	A = U
x:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(k == 3) != 0 {
		goto y
	}
	aw = ac
z:
	dg = m.G1
	if dg == 0 {
		K = aw
		L = e
		N = A
		O = g
		goto b
	}
	ax = aw
	ad = e
	ay = A
	az = g
d:
	dh = m.G1
	if dh == 0 {
		goto A
	}
	aA = d
B:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
D:
	dl = m.G1
	if dl == 0 {
		goto E
	}
	aB = ad
e:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 32
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bk
	r = br
	ae = bl
	aC = bm
	aD = bn
	aE = bo
	H = bp
	I = bq
	goto j
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = G
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = F
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 32
	m.StepsLeft = b
	return 0
k:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	k = by
	goto l
m:
	bA = m.G0
	aF = bA - 32
	m.G0 = aF
	bB = *(*int32)(unsafe.Add(a, uint32(d)+80))
	af = base.B2i32(bB != 10)
	c = aF
	goto n
o:
	J = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = base.B2i32(J == 2)
	if J == 2 {
		ax = J
		ad = ag
		ay = H
		az = I
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aH = base.B2i32(aG < r)
	if aG < r {
		ax = aH
		ad = ag
		ay = H
		az = I
		goto d
	}
	aI = aH
	aJ = ag
	goto p
q:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aK == 2 {
		goto G
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if !(bE < r) {
		aB = 1
		goto e
	}
G:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4097
	bF = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bF
	aL = 0
	bG = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	bH = *(*int32)(unsafe.Add(a, _consts[43]))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aL
	aM = c + 20
	P = aM
	Q = aL
	R = aM
	goto r
s:
	aO = 0
	bJ = m.G1
	if bJ == 2 {
		goto H
	}
	ah = 1236
	ai = P
	aj = 1237
	ak = R
	s = c
	aP = aO
I:
	bU = m.G1
	if bU == 2 {
		goto J
	}
	aQ = aO
K:
	b1 = m.G1
	if b1 == 0 {
		goto L
	}
	am = aP
M:
	b3 = m.G1
	aR = 0
	if base.B2i32(b3 == aR)|base.B2i32(aQ == aR) != 0 {
		goto N
	}
	aS = s
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cg = m.G1
	if cg == 1 {
		B = d
		C = P
		D = Q
		E = R
		F = O
		G = 0
		goto a
	}
	S = aT
	goto t
H:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 24
	bN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(l)))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	ah = bO
	ai = bP
	aj = bQ
	ak = bR
	s = bS
	aP = bT
	goto I
Q:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = am
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 24
	aT = 0
	goto f
J:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aQ = b0
	goto K
L:
	b2 = m.G0
	al = b2 - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = s
	am = al
	goto M
N:
	m.StepsLeft = b - 1
	b4 = Fn5297(m, ah, ai, aj, ak, s)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto Q
	}
	aS = b4
	goto O
P:
	m.G0 = am + 16
	aT = aS
	goto f
u:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	if S == 2 {
		aB = Q
		goto e
	}
	aU = 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + aU
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aV = an + aU
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if ci&32 != 0 {
		goto R
	}
	ao = aV
S:
	T = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ck = base.B2i32(T <= 0)
	if T <= 0 {
		K = T
		L = ao
		N = ck
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = T
	e = ao
	U = aW
	g = base.B2i32(aW != 2)
	goto v
R:
	cj = *(*int32)(unsafe.Add(a, uint32(aV)))
	ao = cj
	goto S
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto T
	}
	q = U
U:
	c8 = m.G1
	if c8 == 0 {
		goto V
	}
W:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
	be = i
Y:
	dc = m.G1
	if dc == 0 {
		goto Z
	}
	ac = be
	A = q
	goto x
T:
	t = 0
	cn = m.G1
	if cn == 2 {
		goto aa
	}
	V = i
	aY = t
	aZ = t
	a0 = t
	a1 = t
ab:
	cx = m.G1
	if cx == 2 {
		goto ac
	}
	W = t
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	v = aY
	w = aZ
	x = a0
	X = a1
af:
	cI = m.G1
	if cI == 0 {
		goto ag
	}
	Y = V
ah:
	cJ = m.G1
	a6 = 0
	if base.B2i32(cJ == a6)|base.B2i32(W == a6) != 0 {
		goto ai
	}
	y = v
aj:
	cM = m.G1
	if cM == 0 {
		goto ak
	}
	o = Y
	a8 = y
al:
	cN = m.G1
	if cN == 0 {
		goto am
	}
	Z = a8
an:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(W == 1) != 0 {
		goto ao
	}
	p = Z
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	aq = w
ar:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(W == 2) != 0 {
		goto as
	}
	ar = o
at:
	cV = m.G1
	if cV == 0 {
		goto au
	}
av:
	bb = p
aw:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = 1
	c7 = m.G1
	if c7 == bd {
		B = d
		C = i
		D = e
		E = U
		F = g
		G = bd
		goto a
	}
	q = bc
	goto U
aa:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	V = cs
	aY = cw
	aZ = ct
	a0 = cu
	a1 = cv
	goto ab
c:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = av
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = X
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	bc = 0
	goto g
ac:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	W = cD
	goto ad
ae:
	cF = m.G0
	a2 = cF - 16
	m.G0 = a2
	a3 = V + 17
	a4 = 24
	if uint32(a4) < uint32(a3) {
		goto ay
	}
	ap = a4
az:
	m.StepsLeft = b - 1
	cG = Fn5802(m, ap)
	a = m.M
	b = m.StepsLeft
	cH = *(*int32)(unsafe.Add(a, _consts[4]))
	v = base.B2i32(cG == 0)
	w = ap
	x = a2
	X = cH
	goto af
ay:
	ap = a3
	goto az
ag:
	if v != 0 {
		o = V
		a8 = v
		goto al
	}
	m.StepsLeft = b - 1
	a5 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = a5
	Y = a5
	goto ah
ai:
	m.StepsLeft = b - 1
	cK = Fn5648(m, Y, X, 5, w)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		as = Y
		at = v
		au = w
		av = 0
		goto c
	}
	y = cK
	goto aj
ak:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(y+16))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(y+12))) = a7
	bb = y
	goto aw
am:
	m.StepsLeft = b - 1
	a9 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a9
	Z = a9
	goto an
ao:
	m.StepsLeft = b - 1
	cP = Fn5648(m, Z, X, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cQ = m.G1
	if cQ == ba {
		as = o
		at = Z
		au = w
		av = ba
		goto c
	}
	p = cP
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = o
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	aq = p + 16
	goto ar
as:
	aa = 1
	m.StepsLeft = b - 1
	cT = Fn5850(m, aa, o, aa, aa)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == aa {
		as = o
		at = p
		au = aq
		av = 2
		goto c
	}
	ar = cT
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cW)
	goto av
ax:
	m.G0 = x + 16
	bc = bb
	goto g
V:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	goto W
X:
	m.StepsLeft = b - 1
	da = Fn9583(m, q, e, i)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		B = d
		C = i
		D = e
		E = q
		F = g
		G = 2
		goto a
	}
	be = da
	goto Y
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab == 0 {
		goto h
	}
	if ab&3 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = 0
h:
	K = ab
	L = e
	N = q
	O = g
	goto b
y:
	m.StepsLeft = b - 1
	de = Fn9583(m, A, e, ac)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		B = d
		C = ac
		D = e
		E = A
		F = g
		G = 3
		goto a
	}
	aw = de
	goto z
A:
	di = *(*int32)(unsafe.Add(a, _consts[44]))
	aA = di
	goto B
C:
	m.StepsLeft = b - 1
	Fn5083(m, aA, 25250503, 0)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		B = aA
		C = ax
		D = ad
		E = ay
		F = az
		G = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = c + 32
	m.StepsLeft = b
	return aB
}
func Fn2166(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ba, bb, bc, bd, be, r, bf, bg, bh, bi, bj, c, ar, o, B int32
	var l, bk, bl, bm, bn, bo, bp, bq, e, br, bs, bt, s, bu, bv, as int32
	var C, bw, bx, by, bz, bA, X, bB, bC, bD, D, Y, at, bE, bF, bG int32
	var bH, bI, bJ, bK, t, bL, bM, au, bN, av, Z, bO, bP, u, bQ, aw int32
	var ax, bR, bS, ay, bT, E, v, bU, bV, bW, az, bX, F, bY, bZ, G int32
	var b0, b1, b2, aa, b3, b4, b5, H, I, J, b6, b7, b8, b9, ca, cb int32
	var ab, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, w, d, cm, aA, cn int32
	var co, aB, cp, ac, cq, K, cr, cs, ct, cu, cv, cw, aC, cx, cy, L int32
	var ad, cz, cA, cB, cC, cD, cE, cF, cG, aD, cH, cI, aE, cJ, cK, cL int32
	var cM, cN, cO, cP, aF, cQ, cR, cS, aG, cT, x, cU, cV, y, cW, aH int32
	var cX, aI, cY, cZ, ae, c0, N, c1, aJ, c2, c3, z, c4, c5, O, c6 int32
	var af, c7, c8, c9, da, db, ag, dc, dd, de, P, ah, ai, df, dg, dh int32
	var di, dj, dk, dl, dm, aK, aL, dn, do, aM, dp, dq, dr, ds, dt, du int32
	var dv, aj, dw, dx, dy, aN, dz, n, dA, dB, p, dC, dD, dE, dF, dG int32
	var dH, ak, dI, dJ, dK, Q, al, R, dL, dM, dN, dO, dP, dQ, dR, am int32
	var dS, aO, dT, dU, dV, aP, dW, dX, aQ, dY, dZ, d0, d1, d2, d3, an int32
	var d4, d5, d6, aR, d7, aS, d8, d9, S, ea, eb, ec, ed, ee, ef, aT int32
	var eg, eh, T, ao, ei, ej, ek, el, em, en, eo, ep, aU, eq, er, aV int32
	var es, et, eu, ev, ew, ex, ey, aW, ez, eA, eB, aX, eC, U, eD, eE int32
	var eF, eG, aY, aZ, a0, ap, a1, a2, a3, eH, eI, V, eJ, eK, eL, eM int32
	var eN, eO, a4, eP, eQ, W, aq, eR, eS, eT, eU, eV, eW, eX, eY, a5 int32
	var eZ, e0, a6, e1, e2, e3, e4, e5, e6, e7, a7, e8, e9, fa, a8, fb int32
	var a9, fc, f, g, h, i, j, k, fd, fe, ff, fg, fh, fi, A, fj int32
	var fk, fl int32
	_, _ = dV, eE
	q = 0
	ba = m.G1
	if ba == 2 {
		goto i
	}
	c = l0
	ar = q
	o = q
	B = q
	l = q
j:
	bk = m.G1
	if bk == 2 {
		goto k
	}
	e = q
l:
	br = m.G1
	if br == 0 {
		goto m
	}
	s = ar
n:
	bu = m.G1
	if bu == 0 {
		goto o
	}
p:
	bv = m.G1
	as = 0
	if base.B2i32(bv == as)|base.B2i32(e == as) != 0 {
		goto q
	}
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	w = s
	d = B
v:
	cm = m.G1
	if w != 0 {
		goto w
	}
	aA = 1
x:
	if aA != 0 {
		goto y
	}
	K = w
z:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	x = o
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	y = K
D:
	cW = m.G1
	if y != 0 {
		goto E
	}
	aH = 1
F:
	if aH != 0 {
		goto G
	}
	N = y
H:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	z = x
J:
	c4 = m.G1
	if c4 == 0 {
		goto K
	}
	O = N
L:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	n = O
N:
	dA = m.G1
	if dA == 0 {
		goto O
	}
	p = l
P:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
	aS = z
R:
	d8 = m.G1
	if d8 == 0 {
		goto S
	}
	S = aS
T:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	U = S
V:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
X:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	aZ = c
Z:
	a0 = aZ
	ap = n
	a1 = U
	a2 = d
	a3 = p
aa:
	eH = m.G1
	if eH == 0 {
		goto ab
	}
	V = a0
ac:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
	a9 = V
ae:
	fc = m.G1
	if fc == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 20
	be = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bf
	ar = bj
	o = bi
	B = bg
	l = bh
	goto j
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = k
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = j
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 20
	m.StepsLeft = b
	return 0
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto l
m:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	s = bt
	goto n
o:
	switch s {
	case 0:
		goto t
	default:
		a0 = c
		ap = s
		a1 = o
		a2 = B
		a3 = l
		goto aa
	case 2:
	}
	goto p
q:
	C = 0
	bw = m.G1
	if bw == 2 {
		goto ag
	}
	D = 25280408
	Y = C
	at = C
ah:
	bE = m.G1
	if bE == 2 {
		goto ai
	}
	t = C
aj:
	bL = m.G1
	if bL == 0 {
		goto ak
	}
	av = C
	Z = at
al:
	bO = m.G1
	if bO == 0 {
		goto am
	}
	u = Y
an:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(t == aw) != 0 {
		goto ao
	}
	ay = D
ap:
	bT = m.G1
	if bT == 0 {
		goto aq
	}
	E = ay
	v = u
ar:
	bU = m.G1
	if bU == 0 {
		goto as
	}
at:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(t == 1) != 0 {
		goto au
	}
	F = v
av:
	bY = m.G1
	if bY == 0 {
		goto aw
	}
	G = E
ax:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(t == 2) != 0 {
		goto ay
	}
	aa = G
az:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 3) != 0 {
		goto aA
	}
aB:
	b5 = m.G1
	if b5 == 0 {
		goto aC
	}
aD:
	cf = m.G1
	if cf == 1 {
		f = c
		g = s
		h = o
		i = B
		j = l
		k = 0
		goto a
	}
	goto r
ag:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 12
	bA = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	bC = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	D = bB
	Y = bC
	at = bD
	goto ah
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = J
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	goto aD
ai:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	t = bK
	goto aj
ak:
	bM = m.G0
	au = bM - 16
	m.G0 = au
	m.StepsLeft = b - 1
	bN = Fn10231(m)
	a = m.M
	b = m.StepsLeft
	av = bN
	Z = au
	goto al
am:
	if av != 0 {
		E = D
		v = Y
		goto ar
	}
	bP = *(*int32)(unsafe.Add(a, _consts[46]))
	u = bP
	goto an
ao:
	ax = 1
	m.StepsLeft = b - 1
	bR = Fn12700(m, 25399278, 34, ax, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == ax {
		H = D
		I = u
		J = 0
		goto b
	}
	ay = bR
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn11497(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = v
	goto at
au:
	m.StepsLeft = b - 1
	bW = Fn9430(m, E, v)
	a = m.M
	b = m.StepsLeft
	az = 1
	bX = m.G1
	if bX == az {
		H = E
		I = v
		J = az
		goto b
	}
	F = bW
	goto av
aw:
	bZ = *(*int32)(unsafe.Add(a, _consts[47]))
	G = bZ
	goto ax
ay:
	m.StepsLeft = b - 1
	b1 = Fn5087(m, G, F)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		H = G
		I = F
		J = 2
		goto b
	}
	aa = b1
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5283(m, aa)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		H = aa
		I = F
		J = 3
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	cl = *(*int32)(unsafe.Add(a, _consts[45]))
	w = cl
	d = ck
	goto v
w:
	aA = cm
	goto x
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 1) != 0 {
		goto aE
	}
	ac = w
aF:
	cq = m.G1
	if cq == 0 {
		goto aG
	}
aH:
	K = ac
	goto z
aE:
	m.StepsLeft = b - 1
	co = Fn10011(m, 25192249, 14)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cp = m.G1
	if cp == aB {
		f = c
		g = w
		h = o
		i = d
		j = l
		k = aB
		goto a
	}
	ac = co
	goto aF
aG:
	*(*int32)(unsafe.Add(a, _consts[45])) = ac
	goto aH
A:
	cs = m.G1
	if cs == 2 {
		goto aI
	}
	L = d
	ad = K
aJ:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aK
	}
	aD = 0
aL:
	if base.B2i32(cz == 0)|base.B2i32(aD == 0) != 0 {
		goto aM
	}
	aE = L
aN:
	cJ = m.G1
	if cJ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cT = m.G1
	if cT == 1 {
		f = c
		g = K
		h = o
		i = d
		j = l
		k = 2
		goto a
	}
	x = aG
	goto B
aI:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aC)))
	cy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	L = cx
	ad = cy
	goto aJ
aP:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = L
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ad
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	aG = 0
	goto c
aK:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aD = cG
	goto aL
aM:
	m.StepsLeft = b - 1
	cH = Fn10707(m, L, ad, 2)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aP
	}
	aE = cH
	goto aN
aO:
	aG = aE
	goto c
C:
	cV = *(*int32)(unsafe.Add(a, _consts[48]))
	y = cV
	goto D
E:
	aH = cW
	goto F
G:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 3) != 0 {
		goto aQ
	}
	ae = y
aR:
	c0 = m.G1
	if c0 == 0 {
		goto aS
	}
aT:
	N = ae
	goto H
aQ:
	aI = 3
	m.StepsLeft = b - 1
	cY = Fn10011(m, 25172543, aI)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = c
		g = y
		h = x
		i = d
		j = l
		k = aI
		goto a
	}
	ae = cY
	goto aR
aS:
	*(*int32)(unsafe.Add(a, _consts[48])) = ae
	goto aT
I:
	aJ = 0
	m.StepsLeft = b - 1
	c2 = Fn10899(m, x, N, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = N
		h = x
		i = d
		j = l
		k = 4
		goto a
	}
	z = c2
	goto J
K:
	c5 = *(*int32)(unsafe.Add(a, _consts[49]))
	O = c5
	goto L
M:
	af = 0
	c7 = m.G1
	if c7 == 2 {
		goto aU
	}
	P = af
	ah = af
	ai = O
aV:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aW
	}
	aK = af
aX:
	if base.B2i32(df == 0)|base.B2i32(aK == 0) != 0 {
		goto aY
	}
	aM = P
aZ:
	dp = m.G1
	if dp == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dz = m.G1
	if dz == 1 {
		f = c
		g = O
		h = z
		i = d
		j = l
		k = 5
		goto a
	}
	n = aN
	goto N
aU:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ag)))
	dd = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	de = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	P = dc
	ah = dd
	ai = de
	goto aV
a1:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aL
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = P
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	aN = 0
	goto d
aW:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aK = dm
	goto aX
aY:
	aL = 0
	m.StepsLeft = b - 1
	dn = Fn7673(m, P, ah, ai, aL)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto a1
	}
	aM = dn
	goto aZ
a0:
	aN = aM
	goto d
O:
	dB = *(*int32)(unsafe.Add(a, _consts[50]))
	p = dB
	goto P
Q:
	dD = m.G1
	if dD == 2 {
		goto a2
	}
	Q = n
	al = p
	R = z
a3:
	dL = m.G1
	if dL == 2 {
		goto a4
	}
	am = 0
a5:
	dS = m.G1
	aO = 0
	if base.B2i32(dS == aO)|base.B2i32(am == aO) != 0 {
		goto a6
	}
a7:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(am == 1) != 0 {
		goto a8
	}
a9:
	dX = m.G1
	if dX == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d7 = m.G1
	if d7 == 1 {
		f = c
		g = n
		h = z
		i = d
		j = p
		k = 6
		goto a
	}
	aS = aR
	goto R
a2:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	Q = dI
	al = dJ
	R = dK
	goto a3
f:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aQ
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(an))) = Q
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = R
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 12
	aR = 0
	goto e
a4:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	am = dR
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn10723(m, Q)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		aQ = 0
		goto f
	}
	goto a7
a8:
	m.StepsLeft = b - 1
	dV = Fn10727(m, Q, al, R)
	a = m.M
	b = m.StepsLeft
	aP = 1
	dW = m.G1
	if dW == aP {
		aQ = aP
		goto f
	}
	goto a9
ba:
	aR = R
	goto e
S:
	d9 = *(*int32)(unsafe.Add(a, _consts[51]))
	S = d9
	goto T
U:
	eb = m.G1
	if eb == 2 {
		goto bb
	}
	T = d
	ao = S
bc:
	ei = m.G1
	ej = m.G1
	if ej == 2 {
		goto bd
	}
	aU = 0
be:
	if base.B2i32(ei == 0)|base.B2i32(aU == 0) != 0 {
		goto bf
	}
	aV = T
bg:
	es = m.G1
	if es == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eC = m.G1
	if eC == 1 {
		f = c
		g = n
		h = S
		i = d
		j = p
		k = 7
		goto a
	}
	U = aX
	goto V
bb:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(aT)))
	eh = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	T = eg
	ao = eh
	goto bc
bi:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = T
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ao
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	aX = 0
	goto g
bd:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aU = ep
	goto be
bf:
	m.StepsLeft = b - 1
	eq = Fn10707(m, T, ao, 2)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto bi
	}
	aV = eq
	goto bg
bh:
	aX = aV
	goto g
W:
	m.StepsLeft = b - 1
	eE = Fn4031(m, U, n)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		f = c
		g = n
		h = U
		i = d
		j = p
		k = 8
		goto a
	}
	goto X
Y:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aY))) = n
	aZ = aY
	goto Z
ab:
	eI = *(*int32)(unsafe.Add(a, _consts[50]))
	V = eI
	goto ac
ad:
	eK = m.G1
	if eK == 2 {
		goto bj
	}
	W = ap
	aq = V
bk:
	eR = m.G1
	eS = m.G1
	if eS == 2 {
		goto bl
	}
	a5 = 0
bm:
	if base.B2i32(eR == 0)|base.B2i32(a5 == 0) != 0 {
		goto bn
	}
	a6 = W
bo:
	e1 = m.G1
	if e1 == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fb = m.G1
	if fb == 1 {
		f = V
		g = ap
		h = a1
		i = a2
		j = a3
		k = 9
		goto a
	}
	a9 = a8
	goto ae
bj:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(a4)))
	eQ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	W = eP
	aq = eQ
	goto bk
bq:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = 0
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = W
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = aq
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	a8 = 0
	goto h
bl:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	a5 = eY
	goto bm
bn:
	m.StepsLeft = b - 1
	eZ = Fn10707(m, W, aq, 2)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bq
	}
	a6 = eZ
	goto bo
bp:
	a8 = a6
	goto h
af:
	m.StepsLeft = b
	return a9
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, l, o, ag, ah int32
	var ai, aZ, a0, a1, a2, a3, a4, a5, d, a6, a7, aj, w, e, x, a8 int32
	var a9, J, K, ak, al, r, y, L, c, ba, bb, am, bc, bd, an, z int32
	var be, ao, p, s, bf, N, bg, bh, bi, bj, bk, ap, bl, bm, A, aq int32
	var bn, bo, bp, bq, br, bs, bt, ar, bu, bv, as, n, at, bw, O, bx int32
	var au, P, by, av, bz, aw, bA, bB, bC, bD, bE, bF, bG, ax, bH, bI int32
	var bJ, ay, az, bK, Q, bL, aA, bM, bN, bO, bP, bQ, bR, bS, aB, bT int32
	var bU, bV, bW, bX, bY, bZ, aC, b0, b1, B, b2, aD, b3, b4, R, b5 int32
	var b6, b7, b8, b9, ca, aE, cb, cc, cd, ce, cf, aF, cg, f, ch, ci int32
	var t, cj, aG, ck, cl, cm, S, cn, T, co, cp, cq, aH, C, D, cr int32
	var cs, ct, U, cu, cv, u, cw, aI, cx, cy, cz, V, cA, W, cB, cC int32
	var cD, aJ, E, F, cE, cF, cG, cH, G, X, Y, Z, cI, aK, cJ, cK int32
	var cL, cM, cN, aa, cO, cP, cQ, H, ab, ac, cR, cS, cT, cU, cV, cW int32
	var cX, ad, cY, aL, cZ, c0, ae, c1, aM, c2, c3, aN, aO, c4, c5, c6 int32
	var c7, c8, c9, af, da, db, dc, dd, de, g, h, i, j, k, df, dg int32
	var dh, di, dj, dk, v, dl, dm, dn int32
	_ = cF
	I = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	l = l0
	o = l1
	ag = l2
	ah = I
	ai = I
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	d = I
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	w = ag
	e = ah
	x = ai
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	r = l
	y = o
	L = w
	c = x
m:
	ba = m.G1
	if ba|y == 0 {
		z = r >> 1
		goto n
	}
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(d == am) != 0 {
		goto o
	}
	an = r
p:
	z = an
n:
	be = m.G1
	if be == 0 {
		goto q
	}
	p = y
	s = L
r:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
	Q = z
t:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	f = Q
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	t = s
x:
	cj = m.G1
	if t != 0 {
		goto y
	}
	aG = 1
z:
	if aG != 0 {
		goto A
	}
	T = t
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	C = p
	D = T
D:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
	U = C
F:
	cu = m.G1
	if cu == 0 {
		goto G
	}
	u = D
H:
	cw = m.G1
	if u != 0 {
		goto I
	}
	aI = 1
J:
	if aI != 0 {
		goto K
	}
	W = u
L:
	cB = m.G1
	if cB == 0 {
		goto M
	}
	E = U
	F = W
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	G = f
	X = E
	Y = F
	Z = c
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 7) != 0 {
		goto R
	}
S:
	de = m.G1
	if de == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	l = aU
	o = aY
	ag = aV
	ah = aW
	ai = aX
	goto g
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = k
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = j
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	m.StepsLeft = b
	return 0
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d = a5
	goto i
j:
	a7 = m.G0
	aj = a7 - 16
	m.G0 = aj
	w = 1
	e = aj
	x = base.B2i32(l <= 0)
	goto k
l:
	if x != 0 {
		G = l
		X = o
		Y = w
		Z = x
		goto b
	}
	if l != 1 {
		goto U
	}
	J = 0
	K = w
V:
	ak = base.B2i32(K == 0)
	if K == 0 {
		G = l
		X = o
		Y = ak
		Z = J
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	r = al
	y = base.B2i32(al&1 == 0)
	L = ak
	c = J
	goto m
U:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	J = base.B2i32(a9&-3 != 0)
	K = base.B2i32(l == 2)
	goto V
o:
	m.StepsLeft = b - 1
	bc = Fn7468(m, r)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = r
		h = y
		i = L
		j = c
		k = 0
		goto a
	}
	an = bc
	goto p
q:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ao
	p = e + 12
	s = e + 8
	goto r
s:
	N = 0
	bg = m.G1
	if bg == 2 {
		goto W
	}
	A = z
	aq = N
X:
	bn = m.G1
	if bn == 2 {
		goto Y
	}
	ar = N
Z:
	bu = m.G1
	if bu == 0 {
		goto aa
	}
	n = aq
	at = N
ab:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
	P = A
ad:
	by = m.G1
	av = 0
	if base.B2i32(by == av)|base.B2i32(ar == av) != 0 {
		goto ae
	}
af:
	aw = P
ag:
	bA = m.G1
	if bA == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = 1
	bK = m.G1
	if bK == az {
		g = z
		h = p
		i = s
		j = c
		k = az
		goto a
	}
	Q = ay
	goto t
W:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ap)))
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	A = bl
	aq = bm
	goto X
ai:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = P
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = n
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	ay = 0
	goto c
Y:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ar = bt
	goto Z
aa:
	bv = m.G0
	as = bv - 16
	m.G0 = as
	n = as
	at = base.B2i32(9 < uint32(A))
	goto ab
ac:
	if at != 0 {
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25338160
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25656
		*(*int32)(unsafe.Add(a, uint32(n))) = 25261865
		P = 21
		goto ad
	}
	O = A << 2
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52])))
	au = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	if c != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	aw = 0
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[52]))) = au
	goto ak
ae:
	m.StepsLeft = b - 1
	Fn2269(m, 21, 25303698, n)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ai
	}
	goto af
ah:
	m.G0 = n + 16
	ay = aw
	goto c
u:
	aA = 0
	bM = m.G1
	if bM == 2 {
		goto al
	}
	aB = aA
am:
	bT = m.G1
	if bT == 2 {
		goto an
	}
	aC = aA
ao:
	b0 = m.G1
	if b0 == 0 {
		goto ap
	}
	B = aB
aq:
	b2 = m.G1
	aD = 0
	if base.B2i32(b2 == aD)|base.B2i32(aC == aD) != 0 {
		goto ar
	}
	R = B
as:
	b5 = m.G1
	if b5 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cg = m.G1
	if cg == 1 {
		g = Q
		h = p
		i = s
		j = c
		k = 2
		goto a
	}
	f = aF
	goto v
al:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aB = bS
	goto am
au:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aE
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = B
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aE
	aF = 0
	goto d
an:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aC = bZ
	goto ao
ap:
	b1 = *(*int32)(unsafe.Add(a, _consts[54]))
	B = b1
	goto aq
ar:
	m.StepsLeft = b - 1
	b3 = Fn5649(m, B, 8, 40)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto au
	}
	R = b3
	goto as
at:
	*(*int64)(unsafe.Add(a, uint32(R+12))) = 2
	aF = R
	goto d
w:
	ci = *(*int32)(unsafe.Add(a, _consts[55]))
	t = ci
	goto x
y:
	aG = cj
	goto z
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(d == 3) != 0 {
		goto av
	}
	S = t
aw:
	cn = m.G1
	if cn == 0 {
		goto ax
	}
ay:
	T = S
	goto B
av:
	m.StepsLeft = b - 1
	cl = Fn10011(m, 25178842, 7)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = f
		h = p
		i = t
		j = c
		k = 3
		goto a
	}
	S = cl
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[55])) = S
	goto ay
C:
	m.StepsLeft = b - 1
	cp = Fn10019(m, T)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = 1
	C = cp
	D = cq<<(uint(aH)%32) | aH
	goto D
E:
	m.StepsLeft = b - 1
	cs = Fn6051(m, f, C, D)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = f
		h = C
		i = D
		j = c
		k = 4
		goto a
	}
	U = cs
	goto F
G:
	cv = *(*int32)(unsafe.Add(a, _consts[56]))
	u = cv
	goto H
I:
	aI = cw
	goto J
K:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 5) != 0 {
		goto az
	}
	V = u
aA:
	cA = m.G1
	if cA == 0 {
		goto aB
	}
aC:
	W = V
	goto L
az:
	m.StepsLeft = b - 1
	cy = Fn10011(m, 25217504, 9)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = f
		h = U
		i = u
		j = c
		k = 5
		goto a
	}
	V = cy
	goto aA
aB:
	*(*int32)(unsafe.Add(a, _consts[56])) = V
	goto aC
M:
	m.StepsLeft = b - 1
	cC = Fn10019(m, W)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = 1
	E = cC
	F = cD<<(uint(aJ)%32) | aJ
	goto N
O:
	m.StepsLeft = b - 1
	cF = Fn6051(m, f, E, F)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		g = f
		h = E
		i = F
		j = c
		k = 6
		goto a
	}
	goto P
Q:
	m.G0 = e + 16
	m.StepsLeft = b
	return f
R:
	aK = 2
	cJ = m.G1
	if cJ == aK {
		goto aD
	}
	H = G
	ab = 1
	ac = aK
aE:
	cR = m.G1
	if cR == 2 {
		goto aF
	}
	ad = 0
aG:
	cY = m.G1
	aL = 0
	if base.B2i32(cY == aL)|base.B2i32(ad == aL) != 0 {
		goto aH
	}
	ae = H
aI:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ad == 1) != 0 {
		goto aJ
	}
aK:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
aM:
	dd = m.G1
	if dd == 1 {
		g = G
		h = X
		i = Y
		j = Z
		k = 7
		goto a
	}
	goto S
aD:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 12
	cN = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	H = cO
	ab = cP
	ac = cQ
	goto aE
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aO
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ac
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto aM
aF:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ad = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn10865(m, H, ab, ac)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		aN = H
		aO = 0
		goto e
	}
	ae = cZ
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5257(m, ae)
	a = m.M
	b = m.StepsLeft
	aM = 1
	c2 = m.G1
	if c2 == aM {
		aN = ae
		aO = aM
		goto e
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2307(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, O, P, Q, R, S, v, T, U, V, l, C, f, W, X, Y int32
	var Z, aa, ab, ac, e, ad, ae, g, af, D, ag, E, ah, ai, n, aj int32
	var ak, w, al, am, o, an, ao, p, ap, aq, F, ar, h, as, at, au int32
	var q, av, aw, ax, d, ay, az, r, aA, aB, aC, x, aD, aE, aF, y int32
	var aG, aH, aI, z, aJ, G, H, aK, aL, s, aM, aN, aO, t, aP, c int32
	var aQ, aR, I, A, i, j, k, aS, aT, aU, aV, aW, aX, B, aY, aZ int32
	var a0 int32
	var J, K, L, N int64
	_, _ = aE, aH
	u = 0
	O = m.G1
	if O == 2 {
		goto e
	}
	l = l0
	C = u
	f = u
f:
	W = m.G1
	if W == 2 {
		goto g
	}
	e = u
h:
	ad = m.G1
	if ad == 0 {
		goto i
	}
	g = C
j:
	af = m.G1
	if g != 0 {
		goto k
	}
	D = 1
l:
	if D == 0 {
		w = g
		goto d
	}
	ag = m.G1
	E = 0
	if base.B2i32(ag == E)|base.B2i32(e == E) != 0 {
		goto m
	}
	n = g
n:
	aj = m.G1
	if aj == 0 {
		goto o
	}
	w = n
d:
	al = m.G1
	if al == 0 {
		goto p
	}
	o = w
q:
	an = m.G1
	if an == 0 {
		goto r
	}
	p = o
s:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	h = p
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	q = f
w:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	d = h
y:
	ay = m.G1
	if ay == 0 {
		goto z
	}
	r = q
A:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	x = r
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	G = d
	H = x
E:
	aK = m.G1
	if aK == 0 {
		goto F
	}
	s = G
G:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	t = s
I:
	aP = m.G1
	if aP == 0 {
		goto J
	}
	c = t
b:
	aQ = m.G1
	if aQ == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 12
	S = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	U = *(*int32)(unsafe.Add(a, uint32(v)+8))
	V = *(*int32)(unsafe.Add(a, uint32(v)+4))
	l = T
	C = V
	f = U
	goto f
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = k
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	m.StepsLeft = b
	return 0
g:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto h
i:
	ae = *(*int32)(unsafe.Add(a, _consts[57]))
	g = ae
	goto j
k:
	D = af
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		i = g
		j = f
		k = 0
		goto a
	}
	n = ah
	goto n
o:
	ak = base.B2i32(n == 0)
	if n == 0 {
		w = ak
		goto d
	}
	m.StepsLeft = b
	return 27713316
p:
	am = *(*int32)(unsafe.Add(a, _consts[58]))
	o = base.B2i32(am == 0)
	goto q
r:
	if o != 0 {
		G = o
		H = f
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, _consts[60]))
	p = ao
	goto s
t:
	m.StepsLeft = b - 1
	aq = m.T0[p].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	F = 1
	ar = m.G1
	if ar == F {
		i = p
		j = f
		k = F
		goto a
	}
	h = aq
	goto u
v:
	at = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(at) <= 23 {
		goto L
	}
M:
	J = *(*int64)(unsafe.Add(a, _consts[62]))
	if J <= 0 {
		goto c
	}
	K = base.I64_extend_i32_s(h)
	L = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if J-K <= L {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
c:
	au = *(*int32)(unsafe.Add(a, _consts[59]))
	q = au
	goto w
L:
	*(*int32)(unsafe.Add(a, _consts[61])) = 24
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	N = *(*int64)(unsafe.Add(a, _consts[64]))
	if N == 0 {
		goto c
	}
	if L < N-K {
		goto c
	}
	m.StepsLeft = b
	return 27713316
x:
	m.StepsLeft = b - 1
	aw = m.T0[q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = h
		j = q
		k = 2
		goto a
	}
	d = aw
	goto y
z:
	if d != 0 {
		az = *(*int32)(unsafe.Add(a, _consts[65]))
		r = az
		goto A
	}
	m.StepsLeft = b
	return 27713316
B:
	m.StepsLeft = b - 1
	aB = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		i = d
		j = r
		k = 3
		goto a
	}
	x = aB
	goto C
D:
	aE = 28484984
	aF = *(*int32)(unsafe.Add(a, _consts[53]))
	y = aF + x
	*(*int32)(unsafe.Add(a, _consts[53])) = y
	aG = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(aG) < uint32(y) {
		goto O
	}
P:
	aH = 28485020
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	z = aI + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = z
	aJ = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(z) <= uint32(aJ) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = z
	c = d
	goto b
O:
	*(*int32)(unsafe.Add(a, _consts[52])) = y
	goto P
F:
	aL = *(*int32)(unsafe.Add(a, _consts[59]))
	s = aL
	goto G
H:
	m.StepsLeft = b - 1
	aN = m.T0[s].(func(*base.Module, int32) int32)(m, 24)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = s
		j = H
		k = 4
		goto a
	}
	t = aN
	goto I
J:
	if t != 0 {
		c = t
		goto b
	}
	m.StepsLeft = b
	return 27713316
K:
	if l != 0 {
		goto Q
	}
	I = 1000000000
R:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	m.StepsLeft = b
	return c
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(l)+128))
	I = aR
	goto R
}
func Fn2364(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, V, W, X, Y, Z, p, aa, ab, ac, ad, f, q, I, g, ae int32
	var af, ag, ah, ai, aj, ak, e, al, am, r, J, an, K, ao, ap, B int32
	var aq, s, ar, as, t, at, au, u, av, aw, L, ax, h, ay, az, aA int32
	var v, w, aB, aC, aD, d, aE, aF, aG, x, C, aH, aI, aJ, D, aK int32
	var aL, aM, E, aN, aO, aP, F, aQ, G, N, O, aR, aS, H, aT, aU int32
	var aV, P, y, aW, Q, z, aX, c, aY, aZ, i, j, k, l, a0, a1 int32
	var a2, a3, a4, a5, A, a6, a7, a8 int32
	var R, S, T, U, n int64
	_, _ = aL, aO
	o = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	f = l0
	q = o
	I = o
	g = o
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	e = o
h:
	al = m.G1
	am = m.G1
	if am != 0 {
		goto i
	}
	r = base.B2i32(f == 0)
j:
	if r != 0 {
		goto k
	}
	J = 1
l:
	if J != 0 {
		goto m
	}
	s = q
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	t = r
p:
	at = m.G1
	if at == 0 {
		goto q
	}
	u = t
r:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	h = u
t:
	ay = m.G1
	if ay == 0 {
		goto u
	}
	v = s
	w = g
v:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	d = h
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	x = v
	C = w
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto A
	}
	D = C
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	G = x
	N = d
	O = D
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	H = N
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	P = G
H:
	y = P
I:
	aW = m.G1
	if aW == 0 {
		goto J
	}
	Q = y
K:
	z = Q
c:
	aX = m.G1
	if aX == 0 {
		goto L
	}
	c = z
d:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 16
	Z = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	ab = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aa
	q = ad
	I = ab
	g = ac
	goto f
a:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = l
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	m.StepsLeft = b
	return 0
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto h
i:
	r = I
	goto j
k:
	J = al
	goto l
m:
	an = m.G1
	K = 0
	if base.B2i32(an == K)|base.B2i32(e == K) != 0 {
		goto N
	}
	B = q
O:
	aq = m.G1
	if aq == 0 {
		y = B
		goto I
	}
	s = B
	goto n
N:
	m.StepsLeft = b - 1
	ao = Fn2303(m, f, 40)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		i = q
		j = r
		k = g
		l = 0
		goto a
	}
	B = ao
	goto O
o:
	as = *(*int32)(unsafe.Add(a, _consts[58]))
	t = base.B2i32(as == 0)
	goto p
q:
	if t != 0 {
		G = s
		N = t
		O = g
		goto D
	}
	au = *(*int32)(unsafe.Add(a, _consts[60]))
	u = au
	goto r
s:
	m.StepsLeft = b - 1
	aw = m.T0[u].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	L = 1
	ax = m.G1
	if ax == L {
		i = s
		j = u
		k = g
		l = L
		goto a
	}
	h = aw
	goto t
u:
	az = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(az) <= 39 {
		goto P
	}
Q:
	R = *(*int64)(unsafe.Add(a, _consts[62]))
	if R <= 0 {
		goto b
	}
	S = base.I64_extend_i32_s(h)
	T = int64(*(*uint32)(unsafe.Add(a, _consts[53])))
	if R-S <= T {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = 0
b:
	aA = *(*int32)(unsafe.Add(a, _consts[59]))
	v = 0
	w = aA
	goto v
P:
	*(*int32)(unsafe.Add(a, _consts[61])) = 40
	goto Q
R:
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	U = *(*int64)(unsafe.Add(a, _consts[64]))
	if U == 0 {
		goto b
	}
	if T < U-S {
		goto b
	}
	z = 0
	goto c
w:
	m.StepsLeft = b - 1
	aC = m.T0[w].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = v
		j = h
		k = w
		l = 2
		goto a
	}
	d = aC
	goto x
y:
	aF = base.B2i32(d == 0)
	if d == 0 {
		z = v
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, _consts[65]))
	x = aG
	C = aF
	goto z
A:
	m.StepsLeft = b - 1
	aI = m.T0[x].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		i = x
		j = d
		k = C
		l = 3
		goto a
	}
	D = aI
	goto B
C:
	aL = 28484984
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
	E = D + aM
	*(*int32)(unsafe.Add(a, _consts[53])) = E
	aN = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(aN) < uint32(E) {
		goto S
	}
T:
	aO = 28485020
	aP = *(*int32)(unsafe.Add(a, _consts[66]))
	F = aP + 1
	*(*int32)(unsafe.Add(a, _consts[66])) = F
	aQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(aQ) < uint32(F) {
		goto U
	}
V:
	c = d
	goto d
S:
	*(*int32)(unsafe.Add(a, _consts[52])) = E
	goto T
U:
	*(*int32)(unsafe.Add(a, _consts[67])) = F
	goto V
E:
	aS = *(*int32)(unsafe.Add(a, _consts[59]))
	H = aS
	goto F
G:
	m.StepsLeft = b - 1
	aU = m.T0[H].(func(*base.Module, int32) int32)(m, 40)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		i = G
		j = H
		k = O
		l = 4
		goto a
	}
	P = aU
	goto H
J:
	if y != 0 {
		c = y
		goto d
	}
	Q = 0
	goto K
L:
	m.StepsLeft = b
	return z
M:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	aZ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(aZ)
	m.StepsLeft = b
	return c
}
func Fn2376(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aM, aN, aO, aP, aQ, j, aR, aS, aT, aU, aV, c, p, Y, C int32
	var Z, aW, aX, aY, aZ, a0, a1, a2, q, a3, g, a4, D, aa, r, E int32
	var ab, s, a5, a6, a7, ac, F, t, ad, ae, a8, af, a9, ag, u, G int32
	var ah, H, I, ai, aj, h, ak, ba, bb, al, v, k, w, am, an, ao int32
	var J, x, K, L, ap, bc, aq, ar, l, y, as, z, at, bd, be, au int32
	var e, N, bf, bg, bh, av, aw, bi, ax, bj, bk, bl, bm, bn, bo, i int32
	var bp, ay, A, bq, az, aA, aB, aC, O, P, br, aD, Q, bs, aE, bt int32
	var aF, R, B, bu, n, aG, bv, bw, f, bx, aH, by, bz, aI, aJ, S int32
	var bA, bB, bC, aK, aL, bD, bE, T, U, V, W, X, bF, bG, bH, bI int32
	var bJ, bK, o, bL, bM, bN int32
	d = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	c = l0
	p = d
	Y = d
	C = d
	Z = d
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	q = d
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	J = p
	x = Y
	K = C
	L = Z
	ap = d
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	aq = J
	ar = x
l:
	l = aq
	y = ar
	as = K
	z = L
	at = ap
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto n
	}
	e = as
	N = at
o:
	bf = m.G1
	bg = m.G1
	if bg != 0 {
		goto p
	}
	if N != 0 {
		i = z
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	av = bh
q:
	if av != 0 {
		goto r
	}
	aw = 1
s:
	if aw != 0 {
		goto t
	}
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
w:
	i = z
c:
	bp = m.G1
	if bp == 0 {
		goto x
	}
	az = l
	aA = y
y:
	aB = az
	aC = aA
	O = e
	P = i
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	R = aB
	B = aC
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
D:
	n = R
	aG = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto F
	}
	f = aG
G:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(q == 1) != 0 {
		goto H
	}
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	aI = n
K:
	aJ = aI
	S = f
L:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto M
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aK = bC
N:
	if aK != 0 {
		goto O
	}
	aL = 1
P:
	if aL != 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 20
	aQ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aR
	p = aV
	Y = aU
	C = aS
	Z = aT
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = X
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = W
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if a4 == 0 {
		goto S
	}
	am = p
	an = C
	ao = d
T:
	J = am
	x = base.B2i32(g <= 0)
	K = an
	L = g
	ap = ao
	goto j
S:
	D = 1
	if g <= 0 {
		v = p
		k = D
		w = d
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g != 1 {
		goto U
	}
	I = D
	ai = d
	aj = d
V:
	h = *(*int32)(unsafe.Add(a, uint32(aa+aj<<4)+4))
	if h == 0 {
		v = h
		k = I
		w = ai
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ba
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(h)+9)))
	if bb != 0 {
		goto W
	}
	al = I
X:
	v = h
	k = al
	w = ak
b:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(k)
	am = v
	an = k
	ao = w
	goto T
U:
	r = aa + 20
	E = D
	ab = d
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(r-16)))
	if s != 0 {
		goto Z
	}
	F = E
aa:
	t = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = 0
	ae = base.B2i32(t == ad)
	if ae == ad {
		goto ab
	}
	u = F
	G = ae
ac:
	ah = r + 32
	H = ab + 2
	if g&2147483646 != H {
		r = ah
		E = u
		ab = H
		goto Y
	}
	if g&1 == 0 {
		v = ah
		k = u
		w = G
		goto b
	}
	I = u
	ai = G
	aj = H
	goto V
Z:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+9)))
	if a7 != 0 {
		goto ad
	}
	ac = E
ae:
	F = ac
	goto aa
ad:
	ac = 0
	goto ae
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = af
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if a9 != 0 {
		goto af
	}
	ag = F
ag:
	u = ag
	G = af
	goto ac
af:
	ag = 0
	goto ag
W:
	al = 0
	goto X
k:
	if x != 0 {
		aB = J
		aC = x
		O = K
		P = L
		goto z
	}
	aq = 12
	ar = 0
	goto l
n:
	be = *(*int32)(unsafe.Add(a, uint32(c)+16))
	au = *(*int32)(unsafe.Add(a, uint32(be+l)))
	e = au
	N = base.B2i32(au == 0)
	goto o
p:
	av = N
	goto q
r:
	aw = bf
	goto s
t:
	bi = m.G1
	ax = 0
	if base.B2i32(bi == ax)|base.B2i32(q == ax) != 0 {
		goto ah
	}
ai:
	bk = m.G1
	if bk == 0 {
		goto aj
	}
	goto u
ah:
	m.StepsLeft = b - 1
	Fn2386(m, e)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		T = l
		U = y
		V = e
		W = z
		X = 0
		goto a
	}
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i = bl
	goto c
v:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(e)+78)))
	bo = bn | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+78)) = uint16(bo)
	goto w
x:
	ay = l + 16
	A = y + 1
	bq = base.B2i32(A < i)
	if A < i {
		l = ay
		y = A
		as = e
		z = i
		at = bq
		goto m
	}
	az = ay
	aA = A
	goto y
A:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aD != 0 {
		goto ak
	}
al:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bt & -18
	aF = *(*int32)(unsafe.Add(a, uint32(c)+436))
	R = aF
	B = base.B2i32(aF == 0)
	goto B
ak:
	Q = aD
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(Q)+152)) = uint8(bs)
	aE = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if aE != 0 {
		Q = aE
		goto am
	}
	goto al
C:
	if B != 0 {
		aJ = R
		S = B
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = 0
	goto D
F:
	bw = *(*int32)(unsafe.Add(a, uint32(n)+24))
	f = bw
	goto G
H:
	m.StepsLeft = b - 1
	Fn2387(m, n)
	a = m.M
	b = m.StepsLeft
	aH = 1
	by = m.G1
	if by == aH {
		T = n
		U = f
		V = O
		W = P
		X = aH
		goto a
	}
	goto I
J:
	if f != 0 {
		n = f
		aG = f
		goto E
	}
	aI = f
	goto K
M:
	aK = S
	goto N
O:
	aL = bA
	goto P
Q:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(q == 2) != 0 {
		goto an
	}
d:
	goto R
an:
	m.StepsLeft = b - 1
	Fn2388(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		T = aJ
		U = S
		V = O
		W = P
		X = 2
		goto a
	}
	goto d
	goto d
}
func Fn2436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, aF, aG, aH, aI, aJ, o, aK, aL, aM, aN, aO, e, g, H, p int32
	var f, aP, aQ, aR, aS, aT, aU, aV, h, aW, aX, c, Y, aY, aZ, Z int32
	var a0, a1, I, a2, J, a3, a4, aa, a5, K, a6, a7, ab, B, a8, a9 int32
	var ba, ac, u, q, bb, bc, C, bd, ad, be, bf, ae, bg, D, bh, af int32
	var bi, bj, bk, bl, bm, ag, bn, bo, r, L, bp, bq, br, bs, bt, bu int32
	var bv, N, bw, bx, ah, by, v, ai, aj, bz, ak, bA, bB, bC, bD, bE int32
	var O, bF, al, bG, d, P, bH, bI, bJ, bK, am, bL, an, Q, bM, ao int32
	var bN, bO, ap, aq, w, bP, ar, as, at, au, bQ, bR, bS, bT, bU, bV int32
	var av, bW, bX, bY, bZ, b0, s, b1, b2, aw, E, x, y, b3, F, ax int32
	var ay, R, G, b4, b5, b6, az, b7, b8, aA, S, z, T, b9, U, ca int32
	var V, cb, aB, cc, cd, ce, W, aC, cf, aD, cg, ch, i, j, k, l int32
	var n, ci, cj, ck, cl, cm, cn, t, co, cp, cq int32
	var cr, aE, A int64
	_ = cg
	X = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	e = l0
	g = l1
	H = l2
	p = l3
	f = l4
	aE = 0
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	h = X
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	c = H
	A = aE
	Y = X
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
n:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(h == Z) != 0 {
		goto o
	}
	I = p
p:
	a2 = m.G1
	if a2 == 0 {
		u = g
		q = I
		goto d
	}
	J = I
q:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	K = J
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	B = K
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
	ac = B
w:
	u = g
	q = ac
d:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	C = e
y:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 3) != 0 {
		goto z
	}
	ae = C
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	D = ae
C:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
E:
	b0 = m.G1
	if b0 == 0 {
		goto F
	}
	s = D
G:
	b1 = m.G1
	if b1 == 0 {
		goto H
	}
	E = u
	x = q
	y = f
I:
	b3 = m.G1
	if b3 == 0 {
		goto J
	}
	R = E
	G = y
K:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 5) != 0 {
		goto L
	}
	az = R
M:
	b7 = m.G1
	if b7 == 0 {
		goto N
	}
	aA = x
O:
	S = az
	z = aA
	T = G
e:
	b9 = m.G1
	if b9 != 0 {
		goto P
	}
	U = base.B2i32(z&18 == 0)
Q:
	ca = m.G1
	if ca == 0 {
		goto R
	}
	W = s
	aC = T
S:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
c:
	m.StepsLeft = b
	return
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	aL = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cr = *(*int64)(unsafe.Add(a, uint32(o)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aK
	g = aO
	H = aL
	p = aM
	f = aN
	aE = cr
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = n
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = A
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 28
	m.StepsLeft = b
	return
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	h = aV
	goto j
k:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	c = aX
	A = base.I64_extend_i32_s(H)
	Y = p - 1
	goto l
m:
	switch Y {
	case 0:
	default:
		B = p
		goto u
	case 15:
		J = p
		goto q
	}
	goto n
o:
	m.StepsLeft = b - 1
	a0 = Fn2437(m, c, g, A, f)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		i = e
		j = g
		k = p
		l = f
		n = 0
		goto a
	}
	I = a0
	goto p
r:
	m.StepsLeft = b - 1
	a4 = Fn2437(m, c, g, A, f)
	a = m.M
	b = m.StepsLeft
	aa = 1
	a5 = m.G1
	if a5 == aa {
		i = e
		j = g
		k = J
		l = f
		n = aa
		goto a
	}
	K = a4
	goto s
t:
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	ab = a7 | 512
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ab)
	u = ab
	q = K
	goto d
v:
	m.StepsLeft = b - 1
	a9 = Fn2351(m, c, g, A, B, f)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		i = e
		j = g
		k = B
		l = f
		n = 2
		goto a
	}
	ac = a9
	goto w
x:
	switch q {
	case 0:
		s = e
		goto G
	default:
		D = e
		goto C
	case 18:
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 18
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	C = bc
	goto y
z:
	ad = 1
	m.StepsLeft = b - 1
	be = Fn2351(m, C, 25253073, -1, ad, 0)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == ad {
		i = C
		j = u
		k = q
		l = f
		n = 3
		goto a
	}
	ae = be
	goto A
B:
	m.StepsLeft = b
	return
D:
	af = 0
	bi = m.G1
	if bi == 2 {
		goto U
	}
	r = D
	L = af
V:
	bp = m.G1
	if bp == 2 {
		goto W
	}
	N = af
X:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+17)))
	v = ah
	ai = base.B2i32(by&144 == 0)
Z:
	if ai != 0 {
		goto aa
	}
	aj = 1
ab:
	if aj != 0 {
		goto ac
	}
ad:
	bD = m.G1
	if bD == 0 {
		goto ae
	}
af:
	O = v
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	d = r
	P = O
ai:
	bH = m.G1
	if bH == 0 {
		goto aj
	}
	Q = P
ak:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(N == 1) != 0 {
		goto al
	}
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
b:
	bZ = m.G1
	if bZ == 1 {
		i = D
		j = u
		k = q
		l = f
		n = 4
		goto a
	}
	goto E
U:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(ag)))
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	r = bn
	L = bo
	goto V
f:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = au
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 8
	goto b
W:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	N = bv
	goto X
Y:
	v = L
	ai = L
	goto Z
aa:
	aj = bw
	goto ab
ac:
	bz = m.G1
	ak = 0
	if base.B2i32(bz == ak)|base.B2i32(N == ak) != 0 {
		goto ao
	}
ap:
	bB = m.G1
	if bB == 0 {
		goto aq
	}
	goto ad
ao:
	m.StepsLeft = b - 1
	Fn2352(m, v)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		as = r
		at = v
		au = 0
		goto f
	}
	goto ap
aq:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	O = bC
	goto ag
ae:
	bE = 1
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bE)
	goto af
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = 7
	al = *(*int32)(unsafe.Add(a, uint32(O)+20))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(al)+83)))
	d = al
	P = bG
	goto ai
aj:
	if P != 0 {
		goto b
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bI != 0 {
		goto b
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bK {
		goto ar
	}
as:
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(am)
	bL = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bL + 1
	an = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if an == am {
		goto b
	}
	Q = an
	goto ak
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto as
al:
	m.StepsLeft = b - 1
	Fn2347(m, Q, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bN = m.G1
	if bN == ao {
		as = d
		at = Q
		au = ao
		goto f
	}
	goto am
an:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 7
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+164))
	if aq == 0 {
		goto b
	}
	w = aq
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 7
	bP = *(*int32)(unsafe.Add(a, uint32(w)+40))
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = bP + 1
	ar = *(*int32)(unsafe.Add(a, uint32(w)+164))
	if ar != 0 {
		w = ar
		goto at
	}
	goto b
F:
	m.StepsLeft = b
	return
H:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+24)))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	E = aw & 2
	x = aw
	y = b2
	goto I
J:
	if E == 0 {
		goto au
	}
	F = y & 255
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+18)))
	ay = base.B2i32(F == ax)
	if F == ax {
		S = ay
		z = x
		T = F
		goto e
	}
	R = ay
	G = F
	goto K
au:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(y)
	S = E
	z = x
	T = y
	goto e
L:
	m.StepsLeft = b - 1
	b5 = Fn2439(m, c, G)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		i = s
		j = R
		k = x
		l = G
		n = 5
		goto a
	}
	az = b5
	goto M
N:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	aA = b8
	goto O
P:
	U = S
	goto Q
R:
	if U != 0 {
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if z&1024 != 0 {
		goto av
	}
	aB = V
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+128))
	if aB <= cd {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 18
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	W = ce
	aC = V
	goto S
av:
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = V + cb
	goto aw
T:
	aD = 1
	m.StepsLeft = b - 1
	cg = Fn2351(m, W, 25253073, -1, aD, 0)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aD {
		i = W
		j = U
		k = z
		l = aC
		n = 6
		goto a
	}
	goto c
	goto c
}
func Fn2561(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, ag, ah, ai, aj, ak, v, al, am, an, ao, c, b, P, Q, ap int32
	var aq, ar, as, at, au, av, j, aw, ax, l, D, ay, E, az, R, S int32
	var T, aA, aB, n, k, aC, U, aD, V, aE, aF, o, aG, W, aH, X int32
	var aI, Y, aJ, F, aK, Z, aL, aM, G, aN, aa, ab, H, aO, ac, aP int32
	var aQ, w, aR, ad, I, aS, aT, aU, ae, x, aV, f, e, aW, i, aX int32
	var g, aY, aZ, y, z, J, a0, K, L, p, a1, a2, a3, af, a4, a5 int32
	var a6, a7, N, O, A, a8, a9, ba, h, bb, q, r, s, t, u, bc int32
	var bd, be, bf, bg, bh, B, bi, bj, bk int32
	var bl int64
	C = 0
	ag = m.G1
	if ag == 2 {
		goto f
	}
	c = l0
	b = l1
	P = C
	Q = C
g:
	ap = m.G1
	if ap == 2 {
		goto h
	}
	j = C
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	l = P
	D = Q
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	n = l
	k = D
m:
	aC = m.G1
	if n != 0 {
		goto n
	}
	U = 1
o:
	if U != 0 {
		goto p
	}
	Z = n
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	G = Z
s:
	aN = m.G1
	if aN|G == 0 {
		goto t
	}
	H = G
u:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
	w = H
w:
	aR = m.G1
	if w != 0 {
		goto x
	}
	ad = 1
y:
	if ad == 0 {
		g = w
		goto c
	}
	I = w
z:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	ae = I
B:
	x = ae
C:
	aV = m.G1
	if aV == 0 {
		goto D
	}
	g = x
c:
	aY = m.G1
	if aY == 0 {
		goto E
	}
	y = c
	z = g
	J = k
d:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
G:
	K = y
	L = z
	p = J
e:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	N = K
	O = b
	A = L
I:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	h = A
a:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 16
	ak = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	am = *(*int32)(unsafe.Add(a, uint32(v)+8))
	an = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = al
	b = ao
	P = am
	Q = an
	goto g
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = u
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = d
	return 0
h:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	j = av
	goto i
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+44))
	l = 0
	D = ax
	goto k
l:
	if D != 0 {
		h = l
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	if E != 0 {
		goto N
	}
	S = E
O:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	aA = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = aA + 1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+232))
	n = base.B2i32(aB == T)
	k = S
	goto m
N:
	if E&3 != 0 {
		h = l
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	R = az & 8
	if R != 0 {
		h = l
		goto a
	}
	S = R
	goto O
n:
	U = aC
	goto o
p:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(j == V) != 0 {
		goto P
	}
	o = n
Q:
	aG = m.G1
	if o != 0 {
		goto R
	}
	W = 1
S:
	if W == 0 {
		g = o
		goto c
	}
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto T
	}
	F = o
U:
	aK = m.G1
	if aK == 0 {
		x = F
		goto C
	}
	Z = F
	goto q
P:
	m.StepsLeft = d - 1
	aE = Fn2378(m, b)
	a = m.M
	d = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		q = c
		r = b
		s = n
		t = k
		u = 0
		goto b
	}
	o = aE
	goto Q
R:
	W = aG
	goto S
T:
	X = 0
	m.StepsLeft = d - 1
	aI = Fn2391(m, c, b, X, X)
	a = m.M
	d = m.StepsLeft
	Y = 1
	aJ = m.G1
	if aJ == Y {
		q = c
		r = b
		s = o
		t = k
		u = Y
		goto b
	}
	F = aI
	goto U
r:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	G = aM & 8
	goto s
t:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+17)))
	ab = base.B2i32(aa != 3)
	if aa != 3 {
		I = ab
		goto z
	}
	H = ab
	goto u
v:
	ac = 1
	m.StepsLeft = d - 1
	aP = Fn2395(m, c, ac)
	a = m.M
	d = m.StepsLeft
	aQ = m.G1
	if aQ == ac {
		q = c
		r = b
		s = H
		t = k
		u = 2
		goto b
	}
	w = aP
	goto w
x:
	ad = aR
	goto y
A:
	m.StepsLeft = d - 1
	aT = Fn2396(m, c, b)
	a = m.M
	d = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		q = c
		r = b
		s = I
		t = k
		u = 3
		goto b
	}
	ae = aT
	goto B
D:
	if x != 0 {
		g = x
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b == aW {
		goto V
	}
W:
	i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if i == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = f
	if f != 0 {
		y = f
		z = i
		J = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	K = f
	L = i
	p = e
	goto e
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	goto W
Y:
	aX = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+41)) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	K = f
	L = i
	p = e
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	if f == 0 {
		goto Y
	}
	y = f
	z = i
	J = e
	goto d
E:
	switch g&255 - 10 {
	case 0, 3:
	default:
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = 1452
	aZ = 6
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	h = g
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(y)+40)) = z
	goto G
H:
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+28)))
	a3 = a2&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(a3)
	af = 0
	bl = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if bl != 0 {
		h = af
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if a4 == 0 {
		h = af
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)))
	a6 = *(*int32)(unsafe.Add(a, _consts[68]))
	a7 = *(*int32)(unsafe.Add(a, uint32(p)+52))
	N = a7
	O = a5
	A = a6
	goto I
J:
	m.StepsLeft = d - 1
	m.T0[A].(func(*base.Module, int32, int32, int32))(m, N, O, 0)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		q = N
		r = O
		s = A
		t = p
		u = 4
		goto b
	}
	goto K
L:
	m.StepsLeft = d
	return 0
M:
	m.StepsLeft = d
	return h
}
func Fn2568(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ao, ap, aq, ar, as, f, at, au, av, aw, ax, ay, az, aA, c int32
	var l, R, H, S, I, J, K, aB, aC, aD, aE, aF, aG, aH, j, aI int32
	var T, U, aJ, d, x, aK, V, W, X, L, k, n, Y, Z, aL, aa int32
	var ab, ac, h, i, aM, aN, N, y, aO, ad, aP, aQ, o, aR, aS, ae int32
	var aT, aU, af, z, ag, aV, ah, ai, A, p, B, C, D, aW, aX, O int32
	var aY, aZ, a0, a1, a2, a3, E, a4, aj, a5, a6, a7, a8, a9, F, ba int32
	var bb, G, bc, bd, be, P, bf, bg, bh, bi, bj, ak, al, am, an, bk int32
	var bl, Q, bm, bn, bo, q, r, s, t, u, v, w, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	_, _, _ = aP, bg, bi
	e = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	c = l0
	l = l1
	R = e
	H = e
	S = e
	I = e
	J = e
	K = e
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	j = e
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	d = R
	x = S
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	V = x
	W = I
l:
	X = e
	L = H
	k = V
	n = W
	Y = J
	Z = K
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = m.G1
	if aL == 0 {
		goto n
	}
	ac = X
	h = Y
	i = Z
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	y = L
q:
	aO = m.G1
	ad = 0
	if base.B2i32(aO == ad)|base.B2i32(j == ad) != 0 {
		goto r
	}
s:
	o = y
c:
	aR = m.G1
	if aR == 0 {
		goto t
	}
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	ah = k
	ai = n
y:
	A = o
	p = ah
	B = ai
	C = h
	D = i
z:
	aW = m.G1
	if aW == 0 {
		goto A
	}
	O = l
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
	E = O
D:
	a4 = m.G1
	if E != 0 {
		goto E
	}
	aj = 1
F:
	if aj != 0 {
		goto G
	}
H:
	a8 = m.G1
	if a8 == 0 {
		goto I
	}
	F = E
J:
	ba = m.G1
	if ba == 0 {
		goto K
	}
	G = F
L:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(j == 3) != 0 {
		goto M
	}
	P = p
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
	al = G
P:
	am = al
	an = P
Q:
	bk = m.G1
	if bk == 0 {
		goto R
	}
	Q = am
S:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(j == 4) != 0 {
		goto T
	}
b:
	bo = m.G1
	if bo == 0 {
		goto U
	}
d:
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 32
	as = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	az = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+28))
	c = at
	l = au
	R = av
	H = aA
	S = aw
	I = ax
	J = ay
	K = az
	goto f
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = w
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 32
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
	j = aH
	goto h
i:
	T = *(*int32)(unsafe.Add(a, uint32(c)+432))
	if T == 0 {
		goto d
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+432)) = U
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+408))
	d = T
	x = base.B2i32(aJ <= U)
	goto j
k:
	if x != 0 {
		A = H
		p = x
		B = I
		C = J
		D = K
		goto z
	}
	V = d
	W = 0
	goto l
n:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ac = base.B2i32(ab == 0)
	h = aa
	i = ab
	goto o
p:
	if ac != 0 {
		o = L
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	N = *(*int32)(unsafe.Add(a, uint32(aN+l)))
	if N == 0 {
		o = N
		goto c
	}
	y = N
	goto q
r:
	m.StepsLeft = b - 1
	aP = m.T0[y].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		q = l
		r = y
		s = k
		t = n
		u = h
		v = i
		w = 0
		goto a
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn2387(m, h)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aT = m.G1
	if aT == ae {
		q = l
		r = o
		s = k
		t = n
		u = h
		v = i
		w = ae
		goto a
	}
	goto w
x:
	af = k + 4
	z = n + 1
	ag = *(*int32)(unsafe.Add(a, uint32(c)+408))
	aV = base.B2i32(z < ag)
	if z < ag {
		X = aV
		L = o
		k = af
		n = z
		Y = h
		Z = i
		goto m
	}
	ah = af
	ai = z
	goto y
A:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+380))
	O = base.B2i32(uint32(aX) <= uint32(d))
	goto B
C:
	if O != 0 {
		goto V
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(aZ) <= uint32(d) {
		goto W
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(a1)) {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = a2
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		goto b
	}
V:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+552))
	E = base.B2i32(a3 == 0)
	goto D
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto b
E:
	aj = a4
	goto F
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 2) != 0 {
		goto X
	}
Y:
	a7 = m.G1
	if a7 == 0 {
		goto b
	}
	goto H
X:
	m.StepsLeft = b - 1
	Fn2275(m, c, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		q = E
		r = A
		s = p
		t = B
		u = C
		v = D
		w = 2
		goto a
	}
	goto Y
I:
	a9 = *(*int32)(unsafe.Add(a, _consts[58]))
	F = base.B2i32(a9 == 0)
	goto J
K:
	if F != 0 {
		am = F
		an = p
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, _consts[65]))
	G = bb
	goto L
M:
	m.StepsLeft = b - 1
	bd = m.T0[G].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		q = G
		r = A
		s = p
		t = B
		u = C
		v = D
		w = 3
		goto a
	}
	P = bd
	goto N
O:
	bg = 28484984
	bh = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = bh - P
	bi = 28485020
	bj = *(*int32)(unsafe.Add(a, _consts[66]))
	ak = bj - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = ak
	al = ak
	goto P
R:
	bl = *(*int32)(unsafe.Add(a, _consts[69]))
	Q = bl
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[Q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		q = Q
		r = A
		s = an
		t = B
		u = C
		v = D
		w = 4
		goto a
	}
	goto b
U:
	*(*int32)(unsafe.Add(a, uint32(c)+408)) = 0
	goto d
}
func Fn2756(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, K, L, N, O, P, i, Q, R, S, T, U, e, o, B, C int32
	var x, V, W, X, Y, Z, aa, ab, j, ac, ad, b, D, ae, af, ag int32
	var p, q, g, ah, E, ai, aj, ak, y, al, F, am, c, f, k, an int32
	var ao, ap, aq, ar, as, at, au, G, av, aw, ax, ay, r, az, aA, s int32
	var aB, aC, aD, z, aE, aF, aG, aH, aI, H, I, J, aJ, aK, A, aL int32
	var aM, aN, aO, t, u, v, w, aP, aQ, aR, aS, aT, aU, l, aV, aW int32
	var aX int32
	var h, aY, aZ, a0, a1, a2 int64
	_, _ = aF, aH
	n = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	e = l0
	o = l1
	B = n
	C = n
	x = n
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	j = n
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	p = o
	q = B
	g = C
i:
	ah = m.G1
	E = 0
	if base.B2i32(ah == E)|base.B2i32(j == E) != 0 {
		goto j
	}
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	y = p
m:
	al = m.G1
	if al == 0 {
		goto n
	}
	c = y
	f = q
	k = x
o:
	an = m.G1
	if an == 0 {
		goto p
	}
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
s:
	aw = m.G1
	if aw == 0 {
		goto a
	}
c:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	r = f
u:
	az = m.G1
	if az == 0 {
		goto v
	}
	s = r
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	z = s
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	I = z
A:
	J = I
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	A = J
D:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
a:
	aN = m.G1
	if aN == 0 {
		goto F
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = Q
	o = U
	B = R
	C = S
	x = T
	goto e
b:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = w
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = v
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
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
	j = ab
	goto g
h:
	ad = m.G0
	b = ad - 80
	m.G0 = b
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	D = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(D)+80)))
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 8
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	ag = *(*int32)(unsafe.Add(a, uint32(o)+20))
	p = ag
	q = b + 52
	g = b
	goto i
j:
	m.StepsLeft = d - 1
	m.T0[p].(func(*base.Module, int32))(m, q)
	a = m.M
	d = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		t = p
		u = q
		v = x
		w = 0
		goto b
	}
	goto k
l:
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	y = base.B2i32(ak <= 0)
	goto m
n:
	if y != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+32))
	c = am
	f = F
	k = base.B2i32(F == 0)
	goto o
p:
	if k != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f)+380))
	if uint32(ao) <= uint32(c) {
		goto G
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(ap) <= uint32(c) {
		goto H
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if !(uint32(c) < uint32(ar)) {
		as = *(*int32)(unsafe.Add(a, uint32(f)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = as
		*(*int32)(unsafe.Add(a, uint32(f)+360)) = c
		goto a
	}
G:
	at = *(*int32)(unsafe.Add(a, uint32(f)+552))
	if at == 0 {
		goto c
	}
	goto q
H:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+368)) = c
	goto a
r:
	m.StepsLeft = d - 1
	Fn2275(m, f, c)
	a = m.M
	d = m.StepsLeft
	G = 1
	av = m.G1
	if av == G {
		t = c
		u = f
		v = k
		w = G
		goto b
	}
	goto s
t:
	if c == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, _consts[58]))
	r = base.B2i32(ay == 0)
	goto u
v:
	if r != 0 {
		J = r
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, _consts[65]))
	s = aA
	goto w
x:
	m.StepsLeft = d - 1
	aC = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		t = c
		u = s
		v = k
		w = 2
		goto b
	}
	z = aC
	goto y
z:
	aF = 28484984
	aG = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aG - z
	aH = 28485020
	aI = *(*int32)(unsafe.Add(a, _consts[66]))
	H = aI - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = H
	I = H
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, _consts[69]))
	A = aK
	goto D
E:
	m.StepsLeft = d - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		t = c
		u = A
		v = k
		w = 3
		goto b
	}
	goto a
F:
	aY = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = a2
	aO = *(*int32)(unsafe.Add(a, uint32(g)+72))
	m.G0 = g + 80
	m.StepsLeft = d
	return aO
}
func Fn2786(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, b, K int32
	var p, Z, aa, ab, ac, aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, ad int32
	var L, aX, aY, ae, j, q, d, r, aZ, a0, af, a1, N, a2, s, t int32
	var a3, ag, a4, a5, u, a6, a7, a8, ah, ai, v, w, a9, aj, O, P int32
	var ba, ak, bb, al, f, g, x, bc, bd, am, be, n, an, ao, bf, bg int32
	var bh, bi, bj, bk, y, bl, bm, bn, h, Q, z, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, ap, bx, by, o, bz, aq, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, A, bJ, bK, bL, ar, bM, bN, bO, as, at, bP, au, av int32
	var R, S, bQ, aw, B, C, bR, bS, bT, ax, bU, bV, bW, bX, bY, D int32
	var bZ, b0, b1, b2, T, U, E, ay, b3, b4, b5, b6, b7, b8, b9, az int32
	var ca, cb, V, W, cc, aA, cd, ce, cf, cg, ch, ci, cj, ck, F, cl int32
	var cm, cn, co, cp, cq, X, cr, cs, ct, cu, cv, cw, G, H, I, J int32
	var cx, cy, cz, cA, cB, cC, i, cD, cE, cF int32
	var cG, aB, Y, cH int64
	k = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	b = l0
	K = l1
	p = l2
	Z = k
	aa = k
	ab = k
	ac = k
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	l = k
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	j = Z
	q = aa
	d = ab
	r = ac
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	s = j
	t = q
o:
	a3 = m.G1
	ag = 0
	if base.B2i32(a3 == ag)|base.B2i32(l == ag) != 0 {
		goto p
	}
	u = s
q:
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	ai = u
s:
	v = ai
	w = t
c:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	O = v
	P = w
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	f = p
	g = O
	x = P
w:
	bc = m.G1
	bd = m.G1
	if bd != 0 {
		goto x
	}
	if x != 0 {
		R = f
		S = x
		goto d
	}
	am = f + 1
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = am
	an = base.B2i32(uint32(am) < uint32(be))
y:
	if an != 0 {
		goto z
	}
	ao = 1
A:
	if ao != 0 {
		goto B
	}
C:
	bO = m.G1
	if bO == 0 {
		goto D
	}
	au = f
	av = n
E:
	R = au
	S = av
d:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	B = R
	C = S
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(l == 2) != 0 {
		goto J
	}
e:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	X = B
L:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
N:
	ct = m.G1
	if ct == 0 {
		goto O
	}
a:
	cw = m.G1
	if cw == 0 {
		goto P
	}
Q:
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aH
	K = aN
	p = aI
	Z = aJ
	aa = aK
	ab = aL
	ac = aM
	goto i
b:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = J
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 28
	m.StepsLeft = c
	return
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto k
l:
	aW = m.G0
	ad = aW - 16
	m.G0 = ad
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aX = *(*int32)(unsafe.Add(a, uint32(L)+320))
	if aX != 0 {
		goto R
	}
S:
	ae = *(*int32)(unsafe.Add(a, uint32(L)+396))
	j = L
	q = base.B2i32(ae == 0)
	d = ad
	r = ae
	goto m
R:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	aY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 1
	goto S
n:
	if q != 0 {
		v = j
		w = q
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = af
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+404))
	N = base.I32_rem_u_s(af, a1)
	if N != 0 {
		v = j
		w = N
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+400))
	s = a2
	t = N
	goto o
p:
	m.StepsLeft = c - 1
	a4 = m.T0[r].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	c = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		G = p
		H = s
		I = t
		J = 0
		goto b
	}
	u = a4
	goto q
r:
	a7 = base.B2i32(u == 0)
	if u == 0 {
		v = a7
		w = t
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ah = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	ai = ah
	goto s
t:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	O = aj
	P = base.B2i32(aj == 0)
	goto u
v:
	if P != 0 {
		goto a
	}
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O - ak
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb + ak
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	al = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = al
	g = b + 52
	x = base.B2i32(al == 0)
	goto w
x:
	n = x
	an = r
	goto y
z:
	ao = bc
	goto A
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto T
	}
U:
	bN = m.G1
	if bN == 0 {
		R = f
		S = n
		goto d
	}
	goto C
T:
	bg = m.G1
	if bg == 2 {
		goto V
	}
	h = g
	Q = 25404826
	z = 1
	aB = 0
W:
	bo = m.G1
	if bo != 0 {
		goto X
	}
	Y = base.I64_extend_i32_s(z)
Y:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto Z
	}
	ap = 0
aa:
	if base.B2i32(bp == 0)|base.B2i32(ap == 0) != 0 {
		goto ab
	}
	o = z
ac:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)&base.B2i32(aq < o) != 0 {
		goto ad
	}
f:
	ar = 1
	bM = m.G1
	if bM == ar {
		G = f
		H = g
		I = n
		J = ar
		goto b
	}
	goto U
V:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 20
	bk = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(y)))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cG = *(*int64)(unsafe.Add(a, uint32(y)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h = bl
	Q = bn
	z = bm
	aB = cG
	goto W
ae:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(A)+12)) = Y
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	goto f
X:
	Y = aB
	goto Y
Z:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = bw
	goto aa
ab:
	m.StepsLeft = c - 1
	bx = Fn2297(m, h, Y)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ae
	}
	o = bx
	goto ac
ad:
	if o != 0 {
		goto af
	}
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = o + bC
	goto f
af:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	base.MemoryCopy(m, bA+bB, Q, o)
	goto ag
D:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	as = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = as + f
	bP = 10
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(bP)
	au = at
	av = as
	goto E
F:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = aw
	C = base.B2i32(aw == 0)
	goto G
H:
	if C != 0 {
		goto e
	}
	cH = *(*int64)(unsafe.Add(a, uint32(b)+40))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bS
	*(*int64)(unsafe.Add(a, uint32(d))) = cH
	goto I
J:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	T = g
	U = B
	E = d
	ay = ax
ai:
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	az = ax
ak:
	ca = m.G1
	if ca == 0 {
		goto al
	}
	W = ay
am:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(az == aA) != 0 {
		goto an
	}
ao:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
g:
	co = m.G1
	if co == 1 {
		G = B
		H = g
		I = C
		J = 2
		goto b
	}
	goto e
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(D)))
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	T = bZ
	U = b0
	E = b1
	ay = b2
	goto ai
aq:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(F))) = T
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = W
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 16
	goto g
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	az = b9
	goto ak
al:
	cb = m.G0
	V = cb - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	W = V
	goto am
an:
	m.StepsLeft = c - 1
	Fn2292(m, T, U, E)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto aq
	}
	goto ao
ap:
	m.G0 = W + 16
	goto g
K:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = cq
	goto L
M:
	m.StepsLeft = c - 1
	Fn2292(m, g, K, X)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		G = X
		H = g
		I = C
		J = 3
		goto b
	}
	goto N
O:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if cu != 7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	cv = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cv != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	goto a
P:
	m.G0 = d + 16
	goto Q
}
func Fn2855(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, e, aP, aQ, aR, aS, aT, aU, d, u, f int32
	var af, ag, ah, aV, aW, aX, aY, aZ, a0, a1, g, a2, a3, ai, aj, a4 int32
	var J, b, h, K, a5, a6, a7, a8, ak, l, al, a9, ba, v, bb, am int32
	var an, bc, bd, be, bf, bg, w, bh, bi, bj, bk, L, N, n, ao, bl int32
	var bm, bn, bo, bp, bq, br, ap, bs, bt, O, P, bu, aq, bv, bw, ar int32
	var bx, by, bz, bA, bB, bC, bD, x, bE, bF, bG, as, bH, Q, bI, bJ int32
	var R, at, bK, bL, y, bM, z, A, bN, au, bO, bP, S, av, bQ, T int32
	var aw, B, U, bR, ax, bS, bT, bU, bV, bW, C, bX, bY, bZ, b0, V int32
	var W, o, ay, b1, b2, b3, b4, b5, b6, b7, az, b8, b9, X, Y, ca int32
	var aA, cb, cc, aB, cd, ce, cf, cg, ch, ci, cj, D, ck, cl, cm, aC int32
	var cn, i, co, p, cp, cq, E, cr, aD, cs, ct, cu, cv, cw, F, cx int32
	var cy, cz, cA, Z, aa, q, aE, cB, cC, cD, cE, cF, cG, cH, aF, cI int32
	var cJ, ab, ac, cK, aG, cL, cM, aH, cN, cO, cP, cQ, cR, cS, cT, G int32
	var cU, cV, cW, aI, cX, aJ, ad, H, cY, cZ, ae, c0, c1, I, c2, c3 int32
	var r, s, t, c4, c5, c6, c7, c8, c9, j, da, db, dc int32
	var dd int64
	k = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	d = l0
	u = l1
	f = l2
	af = k
	ag = k
	ah = k
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	g = k
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	J = af
	b = ag
	h = ah
	K = k
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	l = J
	al = K
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	v = u
q:
	bb = m.G1
	am = 0
	if base.B2i32(bb == am)|base.B2i32(g == am) != 0 {
		goto r
	}
	Q = l
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	R = v
	at = Q
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	y = at
w:
	bM = m.G1
	if bM == 0 {
		goto x
	}
	z = R
	A = y
y:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	bP = m.G1
	if bP == 0 {
		I = A
		goto b
	}
	S = z
	av = A
B:
	bQ = m.G1
	if bQ == 0 {
		goto C
	}
	B = S
	U = av
D:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	i = U
F:
	co = m.G1
	if co != 0 {
		goto G
	}
	p = base.B2i32(f == 0)
H:
	cp = m.G1
	if cp == 0 {
		goto I
	}
	E = p
J:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	aJ = i
L:
	ad = E
	H = aJ
c:
	cY = m.G1
	if cY == 0 {
		goto M
	}
	ae = H
N:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
P:
	I = ae
b:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
d:
	c3 = m.G1
	if c3 == 0 {
		goto R
	}
S:
	m.StepsLeft = c
	return
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aP
	u = aU
	f = aQ
	af = aR
	ag = aS
	ah = aT
	goto i
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = t
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = h
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 24
	m.StepsLeft = c
	return
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	g = a1
	goto k
l:
	a3 = m.G0
	ai = a3 - 80
	m.G0 = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+83)))
	J = 7
	b = ai
	h = aj
	K = a4
	goto m
n:
	if K != 0 {
		I = J
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = a8 & 7
	l = ak
	al = base.B2i32(ak == 0)
	goto o
p:
	if al != 0 {
		R = u
		at = l
		goto u
	}
	dd = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	ba = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	v = b - -64
	goto q
r:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto T
	}
	L = h
	N = 25205310
	n = v
	ao = an
U:
	bl = m.G1
	if bl == 2 {
		goto V
	}
	ap = an
W:
	bs = m.G1
	if bs == 0 {
		goto X
	}
	P = ao
Y:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(ap == aq) != 0 {
		goto Z
	}
	ar = n
aa:
	bx = m.G1
	if bx == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		r = v
		s = l
		t = 0
		goto a
	}
	Q = as
	goto s
T:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 16
	bg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(w)))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(w)+12))
	L = bh
	N = bi
	n = bj
	ao = bk
	goto U
ac:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(x))) = L
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	as = 0
	goto e
V:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ap = br
	goto W
X:
	bt = m.G0
	O = bt - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = n
	P = O
	goto Y
Z:
	m.StepsLeft = c - 1
	bv = Fn2365(m, L, N, n)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ac
	}
	ar = bv
	goto aa
ab:
	m.G0 = P + 16
	as = ar
	goto e
t:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Q
	I = 1
	goto b
v:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	y = base.B2i32(bL&1 == 0)
	goto w
x:
	if y != 0 {
		S = R
		av = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25338160
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 151644
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25228359
	z = b + 48
	A = 11
	goto y
z:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303698, z)
	a = m.M
	c = m.StepsLeft
	au = 1
	bO = m.G1
	if bO == au {
		r = z
		s = A
		t = au
		goto a
	}
	goto A
C:
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if T != 0 {
		goto ad
	}
	aw = 25331691
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	B = b + 32
	U = T
	goto D
ad:
	aw = T
	goto ae
E:
	ax = 0
	bS = m.G1
	if bS == 2 {
		goto af
	}
	V = h
	W = 25353867
	o = B
	ay = ax
ag:
	b1 = m.G1
	if b1 == 2 {
		goto ah
	}
	az = ax
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
	Y = ay
ak:
	ca = m.G1
	aA = 0
	if base.B2i32(ca == aA)|base.B2i32(az == aA) != 0 {
		goto al
	}
	aB = o
am:
	cd = m.G1
	if cd == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cn = m.G1
	if cn == 1 {
		r = B
		s = U
		t = 2
		goto a
	}
	i = aC
	goto F
af:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	V = bX
	W = bY
	o = bZ
	ay = b0
	goto ag
ao:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(D))) = V
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aC = 0
	goto f
ah:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	az = b7
	goto ai
aj:
	b9 = m.G0
	X = b9 - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = o
	Y = X
	goto ak
al:
	m.StepsLeft = c - 1
	cb = Fn2365(m, V, W, o)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ao
	}
	aB = cb
	goto am
an:
	m.G0 = Y + 16
	aC = aB
	goto f
G:
	p = B
	goto H
I:
	if p != 0 {
		ad = p
		H = i
		goto c
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if cq == 0 {
		ad = p
		H = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	E = b + 16
	goto J
K:
	aD = 0
	cs = m.G1
	if cs == 2 {
		goto ap
	}
	Z = h
	aa = 25208697
	q = E
	aE = aD
aq:
	cB = m.G1
	if cB == 2 {
		goto ar
	}
	aF = aD
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
	ac = aE
au:
	cK = m.G1
	aG = 0
	if base.B2i32(cK == aG)|base.B2i32(aF == aG) != 0 {
		goto av
	}
	aH = q
aw:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		r = E
		s = i
		t = 3
		goto a
	}
	aJ = aI
	goto L
ap:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 16
	cw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(F)))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Z = cx
	aa = cy
	q = cz
	aE = cA
	goto aq
ay:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ac
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	aI = 0
	goto g
ar:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aF = cH
	goto as
at:
	cJ = m.G0
	ab = cJ - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	ac = ab
	goto au
av:
	m.StepsLeft = c - 1
	cL = Fn2365(m, Z, aa, q)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ay
	}
	aH = cL
	goto aw
ax:
	m.G0 = ac + 16
	aI = aH
	goto g
M:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25338160
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 151651
	*(*int32)(unsafe.Add(a, uint32(b))) = 25228359
	ae = 11
	goto N
O:
	m.StepsLeft = c - 1
	Fn2269(m, 11, 25303698, b)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		r = ad
		s = ae
		t = 4
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	goto d
R:
	m.G0 = b + 80
	goto S
}
func Fn2924(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, X, Y, Z, aa, ab, q, ac, ad, ae, af, c, k, F, G, ag int32
	var ah, ai, aj, ak, al, am, d, an, ao, r, l, ap, H, aq, ar, z int32
	var as, A, at, au, n, av, aw, I, ax, e, ay, az, aA, aB, J, aC int32
	var K, L, s, j, aD, aE, t, aF, aG, u, aH, aI, aJ, B, aK, aL int32
	var aM, aN, aO, N, O, P, aP, aQ, v, aR, aS, Q, aT, R, S, C int32
	var o, aU, aV, w, aW, aX, x, aY, aZ, a0, D, a1, a2, a3, a4, a5 int32
	var T, U, V, a6, a7, E, a8, a9, ba, W, bb, f, g, h, i, bc int32
	var bd, be, bf, bg, bh, y, bi, bj, bk int32
	var bl int64
	_, _, _, _ = aL, aN, a2, a4
	p = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	c = l0
	k = p
	F = p
	G = p
d:
	ag = m.G1
	if ag == 2 {
		goto e
	}
	d = p
f:
	an = m.G1
	if an == 0 {
		goto g
	}
	r = F
	l = G
h:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(d == H) != 0 {
		goto i
	}
	z = r
j:
	as = m.G1
	if as != 0 {
		goto k
	}
	A = base.B2i32(z == 100)
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	n = A
n:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	e = l
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	J = n
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	s = k
	j = J
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	t = s
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	u = t
z:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	B = u
B:
	aK = m.G1
	if aK == 0 {
		goto C
	}
	O = B
D:
	P = O
E:
	aP = m.G1
	if aP == 0 {
		goto F
	}
	v = P
G:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	Q = v
J:
	aT = m.G1
	if aT == 0 {
		goto K
	}
	C = Q
	o = j
L:
	aU = m.G1
	if aU == 0 {
		goto M
	}
	w = C
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	x = w
P:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
	D = x
R:
	a1 = m.G1
	if a1 == 0 {
		goto S
	}
	U = D
T:
	V = U
U:
	a6 = m.G1
	if a6 == 0 {
		goto V
	}
	E = V
W:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 6) != 0 {
		goto X
	}
b:
	ba = m.G1
	if ba == 0 {
		goto Y
	}
Z:
	W = e
aa:
	bb = m.G1
	if bb == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 16
	ab = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	af = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ac
	k = af
	F = ad
	G = ae
	goto d
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = i
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = h
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	m.StepsLeft = b
	return 0
e:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 4
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	d = am
	goto f
g:
	bl = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bl + 1
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = ao
	l = 0
	goto h
i:
	m.StepsLeft = b - 1
	aq = Fn2335(m, r)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		f = k
		g = r
		h = l
		i = 0
		goto a
	}
	z = aq
	goto j
k:
	A = z
	goto l
m:
	if A != 0 {
		W = l
		goto aa
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = au
	goto n
o:
	m.StepsLeft = b - 1
	aw = Fn2341(m, n)
	a = m.M
	b = m.StepsLeft
	I = 1
	ax = m.G1
	if ax == I {
		f = k
		g = n
		h = l
		i = I
		goto a
	}
	e = aw
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto r
s:
	m.StepsLeft = b - 1
	aA = Fn2341(m, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		f = k
		g = n
		h = e
		i = 2
		goto a
	}
	J = aA
	goto t
u:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = base.B2i32(L == K)
	j = L
	goto v
w:
	if s != 0 {
		Q = s
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, _consts[58]))
	t = base.B2i32(aE == 0)
	goto x
y:
	if t != 0 {
		P = t
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[65]))
	u = aG
	goto z
A:
	m.StepsLeft = b - 1
	aI = m.T0[u].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		f = u
		g = j
		h = e
		i = 3
		goto a
	}
	B = aI
	goto B
C:
	aL = 28484984
	aM = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aM - B
	aN = 28485020
	aO = *(*int32)(unsafe.Add(a, _consts[66]))
	N = aO - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = N
	O = N
	goto D
F:
	aQ = *(*int32)(unsafe.Add(a, _consts[69]))
	v = aQ
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		f = v
		g = j
		h = e
		i = 4
		goto a
	}
	goto I
K:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	C = base.B2i32(S == R)
	o = S
	goto L
M:
	if C != 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, _consts[58]))
	w = base.B2i32(aV == 0)
	goto N
O:
	if w != 0 {
		V = w
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, _consts[65]))
	x = aX
	goto P
Q:
	m.StepsLeft = b - 1
	aZ = m.T0[x].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		f = x
		g = o
		h = e
		i = 5
		goto a
	}
	D = aZ
	goto R
S:
	a2 = 28484984
	a3 = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = a3 - D
	a4 = 28485020
	a5 = *(*int32)(unsafe.Add(a, _consts[66]))
	T = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = T
	U = T
	goto T
V:
	a7 = *(*int32)(unsafe.Add(a, _consts[69]))
	E = a7
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		f = E
		g = o
		h = e
		i = 6
		goto a
	}
	goto b
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	goto Z
ab:
	m.StepsLeft = b
	return W
}
func Fn3037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Q, R, S, T, U, o, V, W, X, Y, Z, aa, l, g, d int32
	var A, t, B, ab, ac, ad, ae, af, ag, ah, e, ai, aj, C, w, r int32
	var ak, al, h, am, D, an, E, ao, ap, aq, F, x, G, ar, y, z int32
	var as, at, H, au, I, av, f, J, aw, ax, u, ay, az, K, L, v int32
	var aA, aB, aC, aD, aE, n, aF, aG, aH, aI, N, O, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, c, aR, P, aS, aT, aU, aV, aW, aX, aY, i, j int32
	var k, aZ, a0, a1, a2, a3, a4, p, a5, a6, a7 int32
	var q int64
	s = 0
	Q = m.G1
	if Q == 2 {
		goto d
	}
	l = l0
	g = l1
	d = l2
	A = s
	t = s
	B = s
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	e = s
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	w = A
	r = B
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	h = w
k:
	am = m.G1
	if g != 0 {
		goto l
	}
	D = 1
m:
	if D != 0 {
		goto n
	}
o:
	aq = m.G1
	if aq != 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)+20))
	x = F
	G = base.B2i32(F == 0)
q:
	ar = m.G1
	if G|ar == 0 {
		goto r
	}
	z = x
s:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	I = l
u:
	av = m.G1
	if av == 0 {
		goto b
	}
	f = I
	J = z
v:
	aw = m.G1
	if aw == 0 {
		goto w
	}
	u = J
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	v = u
z:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aE = m.G1
	if aE == 0 {
		goto b
	}
	n = v
c:
	aF = m.G1
	aG = m.G1
	if aG != 0 {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+136))
	N = base.B2i32(aH <= aI)
F:
	if N != 0 {
		goto G
	}
	O = 1
H:
	if O != 0 {
		goto I
	}
J:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 6) != 0 {
		goto K
	}
	c = f
L:
	aR = m.G1
	if c != 0 {
		goto M
	}
	P = 1
N:
	if P != 0 {
		goto O
	}
P:
	aV = m.G1
	if aV == 0 {
		goto Q
	}
b:
	aY = m.G1
	if aY == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
d:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 24
	U = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = V
	g = aa
	d = W
	A = X
	t = Y
	B = Z
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = r
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 24
	m.StepsLeft = b
	return
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	e = ah
	goto g
h:
	aj = m.G0
	C = aj - 16
	m.G0 = C
	w = base.B2i32(d == 0)
	r = C
	goto i
j:
	if w != 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	h = al
	goto k
l:
	D = am
	goto m
n:
	an = m.G1
	E = 0
	if base.B2i32(an == E)|base.B2i32(e == E) != 0 {
		goto T
	}
U:
	ap = m.G1
	if ap == 0 {
		goto b
	}
	goto o
T:
	m.StepsLeft = b - 1
	Fn2524(m, h, d)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		i = l
		j = t
		k = 0
		goto a
	}
	goto U
p:
	x = t
	G = t
	goto q
r:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		f = l
		J = y
		goto v
	}
	z = y
	goto s
t:
	m.StepsLeft = b - 1
	at = Fn3135(m, l, 1490, d)
	a = m.M
	b = m.StepsLeft
	H = 1
	au = m.G1
	if au == H {
		i = l
		j = z
		k = H
		goto a
	}
	I = at
	goto u
w:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	u = base.B2i32(ax&1 == 0)
	goto x
y:
	if u != 0 {
		n = u
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)+44))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(az)+16)))
	L = base.B2i32(K == 167)
	if K == 167 {
		n = L
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	v = L
	goto z
A:
	m.StepsLeft = b - 1
	Fn2347(m, f, 25365665, r)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		i = f
		j = v
		k = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn2524(m, h, d)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = f
		j = v
		k = 3
		goto a
	}
	goto D
E:
	N = n
	goto F
G:
	O = aF
	goto H
I:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	aN = m.G1
	if aN == 0 {
		goto b
	}
	goto J
V:
	m.StepsLeft = b - 1
	Fn2347(m, f, 25262275, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = f
		j = n
		k = 4
		goto a
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn2524(m, h, d)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = f
		j = n
		k = 5
		goto a
	}
	goto Y
K:
	m.StepsLeft = b - 1
	aP = Fn2303(m, h, 52)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = f
		j = n
		k = 6
		goto a
	}
	c = aP
	goto L
M:
	P = aR
	goto N
O:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 7) != 0 {
		goto Z
	}
aa:
	aU = m.G1
	if aU == 0 {
		goto b
	}
	goto P
Z:
	m.StepsLeft = b - 1
	Fn2524(m, h, d)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		i = c
		j = n
		k = 7
		goto a
	}
	goto aa
Q:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	aW = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+34)) = uint16(aW)
	aX = 146
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 131072
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	goto b
R:
	m.G0 = r + 16
	goto S
}
func Fn3257(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, e, f, J, K int32
	var L, ai, aj, ak, al, am, an, ao, h, ap, aq, N, v, w, d, ar int32
	var as, o, x, at, O, au, av, D, i, c, aw, ax, ay, az, aA, aB int32
	var P, Q, y, aC, R, aD, aE, E, aF, aG, z, aH, aI, A, aJ, aK int32
	var aL, F, aM, aN, aO, aP, aQ, S, T, U, aR, aS, B, aT, aU, j int32
	var k, aV, V, G, aW, aX, aY, C, aZ, p, W, H, X, q, r, s int32
	var a0, a1, a2, a3, a4, a5, l, a6, a7, a8 int32
	var a9, n, I, t int64
	_, _ = aN, aP
	u = 0
	Y = m.G1
	if Y == 2 {
		goto e
	}
	e = l0
	f = l1
	J = u
	K = u
	L = u
	n = 0
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	h = u
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	v = J
	w = K
	d = L
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	o = v
	x = w
l:
	at = m.G1
	O = 0
	if base.B2i32(at == O)|base.B2i32(h == O) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
	i = o
	c = x
p:
	aw = m.G1
	if aw == 0 {
		goto q
	}
	y = i
r:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
t:
	aE = m.G1
	if aE == 0 {
		j = y
		k = c
		goto a
	}
	E = y
c:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	z = E
v:
	aH = m.G1
	if aH == 0 {
		goto w
	}
	A = z
x:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	F = A
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	T = F
B:
	U = T
C:
	aR = m.G1
	if aR == 0 {
		goto D
	}
	B = U
E:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	j = B
	k = c
a:
	aV = m.G1
	if aV == 0 {
		goto H
	}
	G = k
	I = n
I:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	C = G
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
e:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 28
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = ad
	f = ah
	J = ae
	K = af
	L = ag
	n = a9
	goto f
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = s
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l)+20)) = t
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 28
	m.StepsLeft = b
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+146)))
	v = base.B2i32(N == 0)
	w = N
	d = aq
	goto j
k:
	if v != 0 {
		j = v
		k = w
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+116))
	o = as
	x = w * 5
	goto l
m:
	m.StepsLeft = b - 1
	Fn2278(m, o, x)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		q = o
		r = x
		t = n
		s = 0
		goto b
	}
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(e)+116))
	if D == 0 {
		j = o
		k = D
		goto a
	}
	i = base.B2i32(d == 0)
	c = D
	goto p
q:
	if i != 0 {
		E = i
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ax) <= uint32(c) {
		goto N
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(ay) <= uint32(c) {
		goto O
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(aA)) {
		aB = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = aB
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		j = i
		k = c
		goto a
	}
N:
	P = *(*int32)(unsafe.Add(a, uint32(d)+552))
	Q = base.B2i32(P == 0)
	if P == 0 {
		E = Q
		goto c
	}
	y = Q
	goto r
O:
	az = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	j = i
	k = c
	goto a
s:
	m.StepsLeft = b - 1
	Fn2275(m, d, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aD = m.G1
	if aD == R {
		q = y
		r = c
		t = n
		s = R
		goto b
	}
	goto t
u:
	aG = *(*int32)(unsafe.Add(a, _consts[58]))
	z = base.B2i32(aG == 0)
	goto v
w:
	if z != 0 {
		U = z
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
	A = aI
	goto x
y:
	m.StepsLeft = b - 1
	aK = m.T0[A].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		q = A
		r = c
		t = n
		s = 2
		goto b
	}
	F = aK
	goto z
A:
	aN = 28484984
	aO = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = aO - F
	aP = 28485020
	aQ = *(*int32)(unsafe.Add(a, _consts[66]))
	S = aQ - 1
	*(*int32)(unsafe.Add(a, _consts[66])) = S
	T = S
	goto B
D:
	aS = *(*int32)(unsafe.Add(a, _consts[69]))
	B = aS
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		q = B
		r = c
		t = n
		s = 3
		goto b
	}
	goto G
H:
	*(*uint16)(unsafe.Add(a, uint32(e)+144)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(e)+146)) = uint16(f)
	V = f * 200
	G = V
	I = base.I64_extend_i32_u(V)
	goto I
J:
	m.StepsLeft = b - 1
	aX = Fn2303(m, d, I)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		q = j
		r = G
		t = I
		s = 4
		goto b
	}
	C = aX
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = C
	if f <= 0 {
		goto d
	}
	if C == 0 {
		goto d
	}
	p = C + 24
	W = f*5 + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p-4))) = d
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(p-8))) = uint16(H)
	X = W - H
	if uint32(H) < uint32(X) {
		p = p + 40
		W = X
		goto P
	}
d:
	goto M
}
func Fn3355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, X, f, y, c, g, z, h, p, A, B, C, Y, D, i, E int32
	var Z, aa, F, G, ab, d, H, I, j, q, J, K, L, ac, N, k int32
	var O, ad, ae, P, Q, af, r, s, t, R, ag, ah, S, l, u, T int32
	var ai, aj, n, v, U, ak, al, o, w, V, am, an, W, e int32
	x = 0
	X = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+9)))
	f = X & 3
	if f != 2 {
		goto l
	}
m:
	y = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	c = 1
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	g = c + y
	z = int32(*(*uint8)(unsafe.Add(b, uint32(g-1))))
	if z == 0 {
		goto f
	}
	if z == 46 {
		goto f
	}
	c = c + 1
	goto n
a:
	m.StepsLeft = a
	return e
l:
	if l4 == 0 {
		e = x
		goto a
	}
	if f != 3 {
		e = x
		goto a
	}
	goto m
o:
	if l3 == 0 {
		goto g
	}
	if c == 1 {
		goto c
	}
	h = l3
	p = y
	A = c
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	B = int32(*(*uint8)(unsafe.Add(b, uint32(p))))
	if B != 0 {
		goto q
	}
	Z = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[71]))))
	F = 0
	G = aa
r:
	if F == G {
		goto c
	}
	m.StepsLeft = a
	return 0
f:
	goto o
g:
	d = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(d+g))))
	if H == 0 {
		goto h
	}
	if H == 46 {
		goto h
	}
	d = d + 1
	goto s
c:
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(c+l3-1))))
	if ab == 0 {
		goto g
	}
	m.StepsLeft = a
	return 0
q:
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[71]))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[71]))))
	if C != D {
		F = C
		G = D
		goto r
	}
	i = 1
	E = A - i
	if uint32(i) < uint32(E) {
		h = h + i
		p = p + i
		A = E
		goto p
	}
	goto c
t:
	I = d + 1
	if l2 == 0 {
		goto i
	}
	if d == 0 {
		goto d
	}
	j = l2
	q = g
	J = I
u:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	K = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if K != 0 {
		goto v
	}
	ad = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[71]))))
	P = 0
	Q = ae
w:
	if P == Q {
		goto d
	}
	m.StepsLeft = a
	return 0
h:
	goto t
i:
	if l1 == 0 {
		goto b
	}
	switch f - 2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		e = 1
		goto a
	}
d:
	af = int32(*(*uint8)(unsafe.Add(b, uint32(d+l2))))
	if af == 0 {
		goto i
	}
	m.StepsLeft = a
	return 0
v:
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[71]))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[71]))))
	if L != N {
		P = L
		Q = N
		goto w
	}
	k = 1
	O = J - k
	if uint32(k) < uint32(O) {
		j = j + k
		q = q + k
		J = O
		goto u
	}
	goto d
b:
	W = 1
	if f != 3 {
		e = W
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l4))) = 1
	e = W
	goto a
y:
	l = 0
z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l+l1))))
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[72]))))
	if u == T {
		goto A
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[71]))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[71]))))
	if ai == aj {
		goto j
	}
	n = 0
B:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(n+l1))))
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[73]))))
	if v == U {
		goto C
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[71]))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[71]))))
	if ak == al {
		goto k
	}
	o = 0
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(o+l1))))
	V = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[74]))))
	if w == V {
		goto E
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[71]))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[71]))))
	if am == an {
		goto e
	}
	m.StepsLeft = a
	return 0
x:
	r = I + g
	s = l1
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	R = int32(*(*uint8)(unsafe.Add(b, uint32(s))))
	if t == R {
		goto G
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[71]))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[71]))))
	if ag != ah {
		m.StepsLeft = a
		return 0
	}
H:
	S = 1
	r = r + S
	s = s + S
	goto F
G:
	if t != 0 {
		goto H
	}
	m.StepsLeft = a
	return 1
j:
	l = l + 1
	goto z
A:
	if u == 0 {
		goto b
	}
	goto j
k:
	n = n + 1
	goto B
C:
	if v == 0 {
		goto b
	}
	goto k
e:
	o = o + 1
	goto D
E:
	if w == 0 {
		goto b
	}
	goto e
	goto e
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, w, e, g, ac, aR int32
	var aS, aT, aU, aV, aW, aX, l, aY, aZ, n, a0, ad, a1, ae, a2, a3 int32
	var x, a4, af, ag, a5, ah, G, a6, a7, ai, a8, f, a9, aj, H, c int32
	var h, I, J, ba, bb, ak, o, bc, bd, be, bf, i, p, K, bg, bh int32
	var q, al, am, bi, bj, bk, L, N, bl, bm, bn, bo, r, an, O, ao int32
	var ap, P, bp, Q, R, bq, br, bs, S, T, U, bt, aq, bu, bv, bw int32
	var bx, by, ar, bz, bA, j, V, bB, bC, bD, bE, bF, bG, bH, W, bI int32
	var bJ, as, bK, s, at, au, bL, av, bM, bN, bO, bP, bQ, X, bR, aw int32
	var bS, d, Y, bT, bU, bV, bW, ax, bX, ay, Z, bY, az, bZ, b0, aA int32
	var aB, t, b1, aC, aD, aE, aF, b2, b3, b4, b5, b6, b7, aG, b8, b9 int32
	var ca, cb, y, z, A, B, cc, cd, ce, cf, cg, ch, u, ci, cj, ck int32
	var cl, C, v, cm, cn, D, E, aa, F int64
	var aH float64
	_ = bf
	ab = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	w = l0
	e = l1
	g = l2
	ac = ab
	C = 0
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	l = ab
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	n = ac
n:
	a0 = m.G1
	if n != 0 {
		goto o
	}
	ad = 1
p:
	if ad != 0 {
		goto q
	}
	ag = n
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	G = ag
	v = C
t:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	f = G
v:
	a9 = m.G1
	if a9 == 0 {
		goto w
	}
	Q = e
	R = g
	E = v
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	S = Q
	T = R
	U = f
	aa = E
e:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cl = *(*int64)(unsafe.Add(a, uint32(k)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = aN
	e = aQ
	g = aO
	ac = aP
	C = cl
	goto j
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = B
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(u))) = w
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = F
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 24
	m.StepsLeft = b
	return
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	l = aX
	goto l
m:
	aZ = *(*int32)(unsafe.Add(a, _consts[57]))
	n = aZ
	goto n
o:
	ad = a0
	goto p
q:
	a1 = m.G1
	ae = 0
	if base.B2i32(a1 == ae)|base.B2i32(l == ae) != 0 {
		goto D
	}
	x = n
E:
	a4 = m.G1
	if x != 0 {
		goto F
	}
	af = 1
G:
	if af == 0 {
		S = e
		T = g
		U = x
		aa = C
		goto e
	}
	ag = x
	goto r
D:
	m.StepsLeft = b - 1
	a2 = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		y = e
		z = g
		A = n
		F = C
		B = 0
		goto b
	}
	x = a2
	goto E
F:
	af = a4
	goto G
s:
	ah = e<<2 | 1
	G = ah
	v = base.I64_extend_i32_s(ah)
	goto t
u:
	m.StepsLeft = b - 1
	a7 = Fn2287(m, v)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a8 = m.G1
	if a8 == ai {
		y = e
		z = g
		A = G
		F = v
		B = ai
		goto b
	}
	f = a7
	goto v
w:
	if f == 0 {
		S = e
		T = g
		U = f
		aa = v
		goto e
	}
	if 0 < e {
		goto H
	}
	ao = e
	ap = g
	P = f
I:
	bp = 0
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(bp)
	Q = ao
	R = ap
	E = base.I64_extend_i32_s(P - f)
	goto x
H:
	aj = e
	H = g
	c = f
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if I&36 != 0 {
		goto K
	}
	if I&8 != 0 {
		goto L
	}
	J = 0
	if I&18 == J {
		K = J
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ba == 0 {
		K = J
		goto f
	}
	bb = m.G0
	ak = 16
	o = bb - ak
	m.G0 = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	bf = Fn2496(m, bc, o+8, bd, be)
	a = m.M
	b = m.StepsLeft
	cn = *(*int64)(unsafe.Add(a, uint32(o)+8))
	m.G0 = o + ak
	D = cn
g:
	if 1114111 < uint64(D) {
		goto M
	}
	i = base.I32_wrap_i64(D)
	p = i & 2097151
	if 127 < uint32(p) {
		goto N
	}
	K = p
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(K)
	r = c + 1
c:
	an = H + 4
	O = aj - 1
	if O != 0 {
		aj = O
		H = an
		c = r
		goto J
	}
	ao = O
	ap = an
	P = r
	goto I
O:
	L = 63
	N = 128
	bl = i&L | N
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(bl)
	bm = int32(uint32(i)>>18) | 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	bn = int32(uint32(i)>>6)&L | N
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bn)
	bo = int32(uint32(i)>>12)&L | N
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bo)
	r = c + 4
	goto c
d:
	al = 63
	am = 128
	bi = q&al | am
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bi)
	bj = int32(uint32(q)>>12) | 224
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bj)
	bk = int32(uint32(q)>>6)&al | am
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bk)
	r = c + 3
	goto c
N:
	if uint32(p) <= 2047 {
		goto P
	}
	if 65535 < uint32(p) {
		goto O
	}
	q = p
	goto d
K:
	cm = *(*int64)(unsafe.Add(a, uint32(h)))
	D = cm
	goto g
L:
	aH = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_gt(base.F64_abs(aH), float64(9.223372036854775e+18)) == 0 {
		D = base.I64_trunc_sat_f64_s(aH)
		goto g
	}
	q = 65533
	goto d
M:
	q = 65533
	goto d
P:
	bg = i&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(bg)
	bh = int32(uint32(i)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bh)
	r = c + 2
	goto c
y:
	m.StepsLeft = b - 1
	Fn2445(m, w, f, E, 1444, 16)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		y = Q
		z = R
		A = f
		F = E
		B = 2
		goto b
	}
	goto z
A:
	m.StepsLeft = b
	return
B:
	aq = 0
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	j = w
	V = aq
R:
	bB = m.G1
	if bB == 2 {
		goto S
	}
	W = aq
T:
	bI = m.G1
	bJ = m.G1
	if bJ != 0 {
		goto U
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(as)+17)))
	s = as
	at = base.B2i32(bK&144 == 0)
V:
	if at != 0 {
		goto W
	}
	au = 1
X:
	if au != 0 {
		goto Y
	}
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
ab:
	X = s
ac:
	bR = m.G1
	if bR == 0 {
		goto ad
	}
	d = j
	Y = X
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	Z = Y
ag:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(W == 1) != 0 {
		goto ah
	}
ai:
	b0 = m.G1
	if b0 == 0 {
		goto aj
	}
a:
	cb = m.G1
	if cb == 1 {
		y = S
		z = T
		A = U
		F = aa
		B = 3
		goto b
	}
	goto C
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(ar)))
	bA = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	j = bz
	V = bA
	goto R
h:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aF
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto a
S:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	W = bH
	goto T
U:
	s = V
	at = V
	goto V
W:
	au = bI
	goto X
Y:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(W == av) != 0 {
		goto ak
	}
al:
	bN = m.G1
	if bN == 0 {
		goto am
	}
	goto Z
ak:
	m.StepsLeft = b - 1
	Fn2352(m, s)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aD = j
		aE = s
		aF = 0
		goto h
	}
	goto al
am:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	X = bO
	goto ac
aa:
	bQ = 1
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(bQ)
	goto ab
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 7
	aw = *(*int32)(unsafe.Add(a, uint32(X)+20))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+83)))
	d = aw
	Y = bS
	goto ae
af:
	if Y != 0 {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if bU != 0 {
		goto a
	}
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(bV)
	bW = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < bW {
		goto an
	}
ao:
	ax = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ax)
	bX = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bX + 1
	ay = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if ay == ax {
		goto a
	}
	Z = ay
	goto ag
an:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto ao
ah:
	m.StepsLeft = b - 1
	Fn2347(m, Z, 25167801, 0)
	a = m.M
	b = m.StepsLeft
	az = 1
	bZ = m.G1
	if bZ == az {
		aD = d
		aE = Z
		aF = az
		goto h
	}
	goto ai
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = 7
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+164))
	if aB == 0 {
		goto a
	}
	t = aB
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 7
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	*(*int32)(unsafe.Add(a, uint32(t)+40)) = b1 + 1
	aC = *(*int32)(unsafe.Add(a, uint32(t)+164))
	if aC != 0 {
		t = aC
		goto ap
	}
	goto a
	goto a
}
func Fn3819(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, h, E, F, G int32
	var H, aE, aF, aG, aH, aI, aJ, aK, I, aL, aM, aN, J, aO, j, t int32
	var aP, k, K, L, aQ, l, u, n, v, aR, aS, aT, N, aU, w, x int32
	var aV, O, aW, aX, o, aY, y, aZ, P, z, Q, R, f, a0, p, q int32
	var S, T, r, U, V, W, X, Y, Z, aa, ab, c, ac, ad, ae, af int32
	var ag, a1, a2, a3, a4, a5, a6, a7, e, a8, a9, ba int32
	var A, bb, bc, ah, ai, aj, ak, al, B, C, am, an, s, D, bd, be int64
	var ao, ap, aq, i, bf, bg, bh, bi, bj, ar, as, bk, bl, bm, bn, bo int64
	var bp, bq, at int64
	g = 0
	A = 0
	au = m.G1
	if au == 2 {
		goto b
	}
	h = l0
	E = g
	F = g
	G = g
	ah = A
	H = g
	ai = A
c:
	aE = m.G1
	if aE == 2 {
		goto d
	}
	I = g
e:
	aL = m.G1
	if aL == 0 {
		goto f
	}
	j = E
	t = F
g:
	aP = m.G1
	if aP == 0 {
		goto h
	}
	l = j
	u = t
	n = G
	B = ah
	v = H
	C = ai
	am = A
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	w = h
	x = l
	s = B
	D = C
k:
	aV = m.G1
	O = 0
	if base.B2i32(aV == O)|base.B2i32(I == O) != 0 {
		goto l
	}
	o = x
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	ao = s
	ap = D
o:
	y = o
	aq = ao
	i = ap
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
a:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 36
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bc = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = az
	E = aD
	F = aA
	G = aB
	ah = bb
	H = aC
	ai = bc
	goto c
s:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = D
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 36
	m.StepsLeft = b
	return 0
d:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	I = aK
	goto e
f:
	aM = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM)+4)))
	J = aN*104 + h
	aO = *(*int32)(unsafe.Add(a, uint32(J)+92))
	j = J
	t = base.B2i32(aO == 0)
	goto g
h:
	if t != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if k == 0 {
		goto a
	}
	K = j + 80
	aj = *(*int64)(unsafe.Add(a, uint32(K)+88))
	ak = int64(*(*int32)(unsafe.Add(a, uint32(k)+4)))
	al = base.I64_rem_u_s(aj, ak)
	L = k + base.I32_wrap_i64(al)<<2 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(L)))
	l = aQ
	u = L
	n = K
	B = ak
	v = k
	C = aj
	am = al
	goto i
j:
	if l != 0 {
		y = l
		aq = B
		i = C
		goto p
	}
	an = base.I64_extend32_s(am)
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = aT + 65536
	aU = *(*int32)(unsafe.Add(a, uint32(h)+28))
	w = aU
	x = N
	s = an + base.I64_extend_i32_u(N)<<37
	D = an
	goto k
l:
	m.StepsLeft = b - 1
	aW = Fn3822(m, w, s)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto s
	}
	o = aW
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	if o == 0 {
		goto a
	}
	bd = *(*int64)(unsafe.Add(a, uint32(n)+88))
	be = int64(*(*int32)(unsafe.Add(a, uint32(v)+4)))
	ao = be
	ap = bd
	goto o
q:
	bf = base.I64_div_u_s(i, aq)
	P = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if Q == 4 {
		goto t
	}
	R = 3
u:
	if P <= 16 {
		goto v
	}
	f = int32(uint32(P-8) >> (uint(R) % 32))
w:
	bg = base.I64_rem_u_s(bf, base.I64_extend_i32_u(f))
	if i == 0 {
		goto x
	}
	p = base.I32_wrap_i64(bg)
	q = z + 8
	if Q == 4 {
		goto y
	}
	ab = q + p<<3
	ar = *(*int64)(unsafe.Add(a, uint32(ab)))
	if ar == 0 {
		goto a
	}
	c = ab
	ac = p
	ad = f + 1
	as = ar
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int64(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bl = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bm = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bn = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bo = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bp = int64(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bq = int64(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if bk+(as<<56|bl<<48|bm<<40|bn<<32|bo<<24|bp<<16|bq<<8) == i {
		goto A
	}
	ae = ad - 1
	if ae == 0 {
		goto a
	}
	af = base.I32_rem_u_s(ac+1, f)
	ag = q + af<<3
	at = *(*int64)(unsafe.Add(a, uint32(ag)))
	if at != 0 {
		c = ag
		ac = af
		ad = ae
		as = at
		goto z
	}
	goto a
t:
	R = 2
	goto u
v:
	f = 1
	goto w
x:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	m.StepsLeft = b
	return a0
y:
	S = q + p<<2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if T == 0 {
		goto a
	}
	r = S
	U = p
	V = f + 1
	W = T
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	bj = int64(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if bh|(base.I64_extend_i32_u(W<<24)|bi<<16|bj<<8) == i {
		goto C
	}
	X = V - 1
	if X == 0 {
		goto a
	}
	Y = base.I32_rem_u_s(U+1, f)
	Z = q + Y<<2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		r = Z
		U = Y
		V = X
		W = aa
		goto B
	}
	goto a
C:
	m.StepsLeft = b
	return 1
A:
	m.StepsLeft = b
	return 1
r:
	m.StepsLeft = b
	return 0
}
func Fn3842(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ba, bb, bc, bd, be, h, bf, bg, bh, bi, bj, bk, l, x, c int32
	var ak, al, am, bl, bm, bn, bo, bp, bq, br, J, bs, bt, K, bu, an int32
	var ao, ap, aq, y, L, o, ar, as, bv, bw, at, bx, by, z, s, bz int32
	var au, bA, av, bB, bC, N, bD, aw, O, bE, bF, ax, bG, A, bH, bI int32
	var ay, az, aA, bJ, e, aB, bK, bL, bM, t, u, P, B, bN, Q, R int32
	var bO, bP, aC, aD, p, S, C, aE, bQ, aF, aG, bR, bS, bT, aH, D int32
	var aI, aJ, T, U, aK, bU, V, aL, W, i, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aM, X, b3, aN, b4, f, aO, q, b5, b6, b7, v, w, Y int32
	var E, b8, Z, aa, b9, ca, aP, aQ, r, ab, F, aR, cb, aS, aT, cc int32
	var cd, ce, aU, G, aV, aW, ac, ad, aX, cf, ae, aY, af, j, cg, ch int32
	var ci, cj, ck, cl, cm, cn, aZ, ag, co, a0, cp, cq, cr, a1, cs, a2 int32
	var a3, a4, ct, ah, cu, a5, a6, cv, cw, cx, cy, cz, cA, k, cB, cC int32
	var cD int32
	var cE, cF, d, a7, H, I, ai, a8, g, aj, a9 int64
	n = 0
	ba = m.G1
	if ba == 2 {
		goto e
	}
	l = l0
	d = l1
	x = l2
	c = l3
	ak = n
	al = n
	am = n
	a7 = 0
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	J = n
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	K = ak
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	y = K
	L = al
	o = am
	ar = n
	as = n
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	z = y
	s = L
	I = a7
n:
	bz = m.G1
	if s != 0 {
		goto o
	}
	au = 1
p:
	if au != 0 {
		goto q
	}
	O = s
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(J == 1) != 0 {
		goto s
	}
	A = z
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	ay = O
v:
	az = A
	aA = ay
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	a3 = l
y:
	a4 = a3
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	ah = a4
a:
	cu = m.G1
	if cu == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
e:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 40
	be = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cE = *(*int64)(unsafe.Add(a, uint32(h)+32))
	cF = *(*int64)(unsafe.Add(a, uint32(h)+4))
	l = bf
	d = cF
	x = bg
	c = bh
	ak = bi
	al = bj
	am = bk
	a7 = cE
	goto f
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = a6
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = a5
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = o
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = I
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 40
	m.StepsLeft = b
	return
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	J = br
	goto h
i:
	bt = *(*int32)(unsafe.Add(a, uint32(l)+44))
	K = bt
	goto j
k:
	if K != 0 {
		a4 = l
		goto z
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aq = ao + ap + 26
	y = an
	L = ao
	o = ap
	ar = base.B2i32(uint32(an) < uint32(aq))
	as = aq
	goto l
m:
	if ar == 0 {
		goto D
	}
	if y != 0 {
		goto E
	}
	at = 64
F:
	H = base.I64_extend_i32_s(at)
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(H) < uint64(base.I64_extend_i32_u(as)) {
		H = H << 1
		goto G
	}
	bx = *(*int32)(unsafe.Add(a, _consts[57]))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	z = by
	s = bx
	I = H
	goto n
D:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	az = bw
	aA = L
	goto w
E:
	at = y
	goto F
o:
	au = bz
	goto p
q:
	bA = m.G1
	av = 0
	if base.B2i32(bA == av)|base.B2i32(J == av) != 0 {
		goto H
	}
	N = s
I:
	bD = m.G1
	if N != 0 {
		goto J
	}
	aw = 1
K:
	if aw == 0 {
		ah = l
		goto a
	}
	O = N
	goto r
H:
	m.StepsLeft = b - 1
	bB = Fn2281(m)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		a5 = s
		a6 = 0
		goto b
	}
	N = bB
	goto I
J:
	aw = bD
	goto K
s:
	m.StepsLeft = b - 1
	bF = Fn2290(m, z, I)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bG = m.G1
	if bG == ax {
		a5 = O
		a6 = ax
		goto b
	}
	A = bF
	goto t
u:
	if A == 0 {
		ah = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(I)
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = bI
	goto v
x:
	e = az + aA
	if uint64(d) <= 127 {
		goto L
	}
	if uint64(d) <= 16383 {
		goto M
	}
	if uint64(d) <= 72057594037927935 {
		goto N
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(d)
	W = base.I32_wrap_i64(d)
	i = 128
	bV = int32(uint32(W)>>8) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+7)) = uint8(bV)
	bW = int32(uint32(W)>>15) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+6)) = uint8(bW)
	bX = int32(uint32(W)>>22) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(bX)
	bY = base.I32_wrap_i64(int64(uint64(d)>>29)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(bY)
	bZ = base.I32_wrap_i64(int64(uint64(d)>>36)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+3)) = uint8(bZ)
	b0 = base.I32_wrap_i64(int64(uint64(d)>>43)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(b0)
	b1 = base.I32_wrap_i64(int64(uint64(d)>>50)) | i
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(b1)
	b2 = base.I32_wrap_i64(int64(uint64(d)>>57)) | i
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(b2)
	aM = 9
O:
	X = aM
c:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aN = X + b3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	f = b4 + aN
	aO = 1
	q = o << (uint(aO) % 32)
	if uint32(q) <= 127 {
		goto P
	}
	if uint32(q) <= 16383 {
		goto Q
	}
	g = base.I64_extend_i32_s(q)
	if uint64(g) <= 72057594037927935 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(g)
	af = base.I32_wrap_i64(g)
	j = 128
	cg = int32(uint32(af)>>8) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+7)) = uint8(cg)
	ch = int32(uint32(af)>>15) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+6)) = uint8(ch)
	ci = int32(uint32(af)>>22) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+5)) = uint8(ci)
	cj = base.I32_wrap_i64(int64(uint64(g)>>29)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(cj)
	ck = base.I32_wrap_i64(int64(uint64(g)>>36)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+3)) = uint8(ck)
	cl = base.I32_wrap_i64(int64(uint64(g)>>43)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(cl)
	cm = base.I32_wrap_i64(int64(uint64(g)>>50)) | j
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(cm)
	cn = base.I32_wrap_i64(int64(uint64(g)>>57)) | j
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cn)
	aZ = 9
S:
	ag = aZ
d:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = ag + co
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a0
	if o != 0 {
		goto T
	}
U:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = o + cr
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a1
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = cs + a1
	*(*int64)(unsafe.Add(a, uint32(a2))) = 0
	a3 = a2
	goto y
L:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(d)
	X = 1
	goto c
M:
	aB = base.I32_wrap_i64(d)
	bK = aB & 127
	*(*uint8)(unsafe.Add(a, uint32(e)+1)) = uint8(bK)
	bL = int32(uint32(aB)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bL)
	X = 2
	goto c
N:
	bM = m.G0
	t = bM - 16
	ai = d
	u = 1
	P = t + 3
	B = 0
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = base.I32_wrap_i64(ai) | 128
	*(*uint8)(unsafe.Add(a, uint32(B+(t+6)))) = uint8(bN)
	Q = 1
	R = B + Q
	a8 = int64(uint64(ai) >> 7)
	if a8 != 0 {
		ai = a8
		u = u + Q
		P = P + Q
		B = R
		goto V
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	bP = bO & 127
	*(*uint8)(unsafe.Add(a, uint32(t)+6)) = uint8(bP)
	aC = u & 3
	aD = 0
	if 4 <= uint32(u) {
		goto W
	}
	aI = B
	aJ = aD
X:
	T = e + aJ
	U = t + 6 + aI
	aK = aC
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(bU)
	V = 1
	aL = aK - V
	if aL != 0 {
		T = T + V
		U = U - V
		aK = aL
		goto Y
	}
Z:
	aM = R
	goto O
W:
	p = P
	S = aD
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = e + S
	aE = 3
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p+aE))))
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(bQ)
	aF = 1
	aG = 2
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(p+aG))))
	*(*uint8)(unsafe.Add(a, uint32(C+aF))) = uint8(bR)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(p+aF))))
	*(*uint8)(unsafe.Add(a, uint32(C+aG))) = uint8(bS)
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(C+aE))) = uint8(bT)
	aH = 4
	D = S + aH
	if u&-4 != D {
		p = p - aH
		S = D
		goto aa
	}
	if aC == 0 {
		goto Z
	}
	aI = D ^ -1 + R
	aJ = D
	goto X
P:
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(q)
	ag = aO
	goto d
Q:
	b5 = q & 126
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(b5)
	b6 = int32(uint32(q)>>7) | 128
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(b6)
	ag = 2
	goto d
R:
	b7 = m.G0
	v = b7 - 16
	aj = g
	w = 1
	Y = v + 3
	E = 0
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = base.I32_wrap_i64(aj) | 128
	*(*uint8)(unsafe.Add(a, uint32(E+(v+6)))) = uint8(b8)
	Z = 1
	aa = E + Z
	a9 = int64(uint64(aj) >> 7)
	if a9 != 0 {
		aj = a9
		w = w + Z
		Y = Y + Z
		E = aa
		goto ab
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+6)))
	ca = b9 & 127
	*(*uint8)(unsafe.Add(a, uint32(v)+6)) = uint8(ca)
	aP = w & 3
	aQ = 0
	if 4 <= uint32(w) {
		goto ac
	}
	aV = E
	aW = aQ
ad:
	ac = f + aW
	ad = v + 6 + aV
	aX = aP
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(cf)
	ae = 1
	aY = aX - ae
	if aY != 0 {
		ac = ac + ae
		ad = ad - ae
		aX = aY
		goto ae
	}
af:
	aZ = aa
	goto S
ac:
	r = Y
	ab = aQ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = f + ab
	aR = 3
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(r+aR))))
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(cb)
	aS = 1
	aT = 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(r+aT))))
	*(*uint8)(unsafe.Add(a, uint32(F+aS))) = uint8(cc)
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(r+aS))))
	*(*uint8)(unsafe.Add(a, uint32(F+aT))) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(F+aR))) = uint8(ce)
	aU = 4
	G = ab + aU
	if w&-4 != G {
		r = r - aU
		ab = G
		goto ag
	}
	if aP == 0 {
		goto af
	}
	aV = G ^ -1 + aa
	aW = G
	goto ad
T:
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	cq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	base.MemoryCopy(m, cp+a0, cq, o)
	goto U
A:
	m.StepsLeft = b
	return
B:
	*(*int32)(unsafe.Add(a, uint32(ah)+44)) = 7
	goto C
}
func Fn4069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, a2, a3, k int32
	var h, r, S, n, ak, al, i, a4, a5, a6, a7, a8, a9, ba, o, bb int32
	var bc, l, G, c, d, bd, be, bf, am, e, s, bg, t, bh, an, bi int32
	var bj, T, bk, ao, ap, u, H, f, bl, aq, ar, v, I, bm, as, bn int32
	var bo, J, U, bp, p, bq, K, br, bs, bt, bu, bv, w, bw, bx, by int32
	var bz, bA, V, W, L, at, au, bB, bC, bD, bE, bF, bG, bH, av, bI int32
	var bJ, X, aw, bK, bL, bM, Y, Z, bN, ax, bO, bP, ay, bQ, bR, bS int32
	var bT, bU, bV, bW, x, bX, bY, bZ, az, b0, q, b1, aa, b2, b3, N int32
	var O, P, Q, b4, b5, b6, ab, ac, ad, ae, af, b7, aA, aB, aC, aD int32
	var aE, aF, b8, aG, aH, aI, ag, aJ, aK, b9, aL, ca, cb, cc, cd, ce int32
	var aM, cf, cg, ah, aN, ch, ci, cj, ck, cl, cm, cn, aO, co, cp, R int32
	var cq, ai, aj, cr, aP, cs, ct, cu, cv, cw, cx, cy, cz, aQ, cA, cB int32
	var cC, cD, cE, y, z, A, B, C, D, E, cF, cG, cH, cI, cJ, cK int32
	var j, cL, cM, cN int32
	F = 0
	aR = m.G1
	if aR == 2 {
		goto d
	}
	k = l0
	h = l1
	r = l2
	S = l3
	n = l4
	ak = F
	al = F
	i = F
e:
	a4 = m.G1
	if a4 == 2 {
		goto f
	}
	o = F
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	G = S
	c = ak
	d = al
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	e = k
	s = G
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	t = r
m:
	bh = m.G1
	an = 0
	if base.B2i32(bh == an)|base.B2i32(o == an) != 0 {
		goto n
	}
o:
	bj = m.G1
	if bj == 0 {
		ab = t
		ac = s
		ad = n
		ae = d
		af = i
		goto b
	}
	T = t
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	u = T
	H = s
	f = n
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	v = u
	I = H
t:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(o == 1) != 0 {
		goto u
	}
v:
	bo = m.G1
	if bo == 0 {
		ab = v
		ac = I
		ad = f
		ae = d
		af = i
		goto b
	}
	J = v
	U = I
w:
	bp = m.G1
	if bp != 0 {
		goto x
	}
	p = J + 4
y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	q = d
A:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	O = J
	P = U
	Q = f
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
E:
	b6 = m.G1
	if b6 == 0 {
		goto F
	}
G:
	ab = O
	ac = P
	ad = Q
	ae = q
	af = p
b:
	b7 = m.G1
	if b7 == 0 {
		goto H
	}
I:
	aA = e
	aB = ab
	aC = ac
	aD = ad
	aE = ae
	aF = af
J:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	aG = aA
	aH = aB
	aI = aC
	ag = aD
	aJ = aE
	aK = aF
L:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	cE = m.G1
	if cE == 0 {
		goto O
	}
	m.StepsLeft = b
	return
d:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k = aW
	h = a3
	r = aX
	S = aY
	n = aZ
	ak = a0
	al = a1
	i = a2
	goto e
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = E
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = D
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 32
	m.StepsLeft = b
	return
f:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	o = ba
	goto g
h:
	bc = m.G0
	l = bc - 32
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	G = base.B2i32(h < 2)
	c = l
	d = l
	goto i
j:
	if G != 0 {
		aA = k
		aB = r
		aC = G
		aD = n
		aE = d
		aF = i
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	be = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if be&32 != 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+20)))
	am = bf
Q:
	e = am
	s = base.B2i32(4 < uint32(h))
	goto k
P:
	am = k + 12
	goto Q
l:
	if s != 0 {
		T = r
		goto p
	}
	t = c + 16
	goto m
n:
	m.StepsLeft = b - 1
	Fn4070(m, t, e, h)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		y = e
		z = t
		A = s
		B = n
		C = d
		D = i
		E = 0
		goto a
	}
	goto o
q:
	ao = h * T
	ap = ao << 2
	u = ap
	H = base.B2i32(1024 < uint32(ap))
	f = ao
	goto r
s:
	if H != 0 {
		J = u
		U = H
		goto w
	}
	aq = base.B2i32(1073741824 <= uint32(f))
	if 1073741824 <= uint32(f) {
		aG = e
		aH = u
		aI = aq
		ag = f
		aJ = d
		aK = i
		goto L
	}
	ar = d - (u+15)&-16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	v = c + 16
	I = aq
	goto t
u:
	m.StepsLeft = b - 1
	Fn4070(m, v, e, h)
	a = m.M
	b = m.StepsLeft
	as = 1
	bn = m.G1
	if bn == as {
		y = e
		z = v
		A = I
		B = f
		C = d
		D = i
		E = as
		goto a
	}
	goto v
x:
	p = i
	goto y
z:
	K = 0
	br = m.G1
	if br == 2 {
		goto R
	}
	V = K
	W = p
	L = 27749908
	at = K
	au = K
S:
	bB = m.G1
	if bB == 2 {
		goto T
	}
	av = K
U:
	bI = m.G1
	if bI == 0 {
		goto V
	}
	Y = at
	Z = au
W:
	bN = m.G1
	ax = 0
	if base.B2i32(bN == ax)|base.B2i32(av == ax) != 0 {
		goto X
	}
	ay = L
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = m.G1
	if b0 == 1 {
		y = e
		z = J
		A = U
		B = f
		C = d
		D = p
		E = 2
		goto a
	}
	q = az
	goto A
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	V = bw
	W = bx
	L = by
	at = bA
	au = bz
	goto S
aa:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = V
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	az = 0
	goto c
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	av = bH
	goto U
V:
	bJ = m.G0
	X = bJ - 16
	m.G0 = X
	m.StepsLeft = b - 1
	aw = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aw
	bK = *(*int32)(unsafe.Add(a, uint32(aw+28)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+12)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL+328)))
	Y = bM
	Z = X
	goto W
X:
	m.StepsLeft = b - 1
	bO = Fn5660(m, Y, V, W, L)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto aa
	}
	ay = bO
	goto Y
Z:
	m.G0 = Z + 16
	az = ay
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	aa = q + 20
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if b2&1 == 0 {
		goto ab
	}
	N = aa
ac:
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N + 4
	O = N
	P = aa
	Q = c + 16
	goto C
ab:
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	N = b3
	goto ac
D:
	m.StepsLeft = b - 1
	Fn4070(m, Q, e, h)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		y = e
		z = O
		A = P
		B = Q
		C = q
		D = p
		E = 3
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	m.StepsLeft = b - 1
	Fn5847(m, O, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	goto I
K:
	m.G0 = c + 32
	m.StepsLeft = b
	return
M:
	aL = 0
	ca = m.G1
	if ca == 2 {
		goto ad
	}
	ah = 4
	aN = aL
ae:
	ch = m.G1
	if ch == 2 {
		goto af
	}
	aO = aL
ag:
	co = m.G1
	if co == 0 {
		goto ah
	}
	ai = ah
	aj = aN
ai:
	cr = m.G1
	aP = 0
	if base.B2i32(cr == aP)|base.B2i32(aO == aP) != 0 {
		goto aj
	}
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
am:
	cD = m.G1
	if cD == 1 {
		y = aG
		z = aH
		A = aI
		B = ag
		C = aJ
		D = aK
		E = 4
		goto a
	}
	goto N
ad:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	cg = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ah = cf
	aN = cg
	goto ae
an:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aj
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	goto am
af:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aO = cn
	goto ag
ah:
	cp = m.G0
	R = cp - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R))) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ag
	cq = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = cq
	aj = R
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5083(m, ai, 25350601, aj)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto an
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bb, bc, bd, be, bf, d, bg, bh, bi, bj, bk, bl, bm, bn, f int32
	var l, g, ax, z, A, q, r, bo, bp, bq, br, bs, bt, bu, s, bv int32
	var B, bw, bx, ay, Y, az, by, bz, C, bA, bB, Z, aA, bC, aB, bD int32
	var bE, D, aC, aD, aE, bF, aF, aG, aa, E, bG, aH, aI, bH, bI, bJ int32
	var bK, bL, n, bM, bN, bO, bP, bQ, bR, F, ab, ac, ad, ae, aJ, bS int32
	var bT, bU, bV, bW, bX, bY, aK, bZ, b0, af, b1, aL, b2, b3, aM, b4 int32
	var b5, b6, b7, b8, b9, ca, o, cb, cc, cd, aN, ce, ag, cf, G, ah int32
	var ai, cg, H, aj, ch, aO, t, ci, u, v, ak, cj, ck, cl, aP, cm int32
	var aQ, w, cn, co, I, J, K, cp, cq, h, aR, L, al, am, x, p int32
	var an, cr, aS, cs, aT, aU, aV, aW, aX, y, c, i, j, aY, ct, aZ int32
	var cu, cv, a0, cw, N, cx, cy, cz, ao, cA, cB, ap, aq, a1, a2, a3 int32
	var a4, a5, cC, a6, cD, cE, cF, cG, cH, ar, cI, cJ, cK, O, as, at int32
	var cL, cM, cN, cO, cP, cQ, cR, au, cS, a7, cT, cU, av, cV, a8, cW int32
	var cX, a9, ba, cY, cZ, c0, c1, c2, c3, aw, c4, c5, c6, c7, c8, P int32
	var c9, Q, R, S, T, U, V, W, X, da, db, dc, dd, de, df, e int32
	var dg, dh, di int32
	k = 0
	bb = m.G1
	if bb == 2 {
		goto g
	}
	f = l0
	l = l1
	g = l2
	ax = k
	z = k
	A = k
	q = k
	r = k
h:
	bo = m.G1
	if bo == 2 {
		goto i
	}
	s = k
j:
	bv = m.G1
	if bv != 0 {
		goto k
	}
	B = base.B2i32(2 <= uint32(f))
l:
	bw = m.G1
	if bw == 0 {
		goto m
	}
	C = B
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	aa = C
	E = z
p:
	bG = m.G1
	aH = 0
	if base.B2i32(bG == aH)|base.B2i32(s == aH) != 0 {
		goto q
	}
	ag = l
r:
	cf = m.G1
	if cf == 0 {
		P = ag
		goto b
	}
	G = ag
	ah = aa
	ai = E
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	H = f
	aj = A
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	u = H
	v = G
	ak = aj
w:
	cj = m.G1
	if cj|v == 0 {
		w = u >> 1
		goto x
	}
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(s == 1) != 0 {
		goto y
	}
	aQ = ak
z:
	w = aQ
x:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	I = u
	J = v
	K = w
c:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	h = ah
	aR = ai
	L = r
C:
	al = I
	am = J
	x = aR
	p = K
	an = q
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = m.G1
	if cr == 0 {
		goto D
	}
	aW = al
	aX = am
	y = p
E:
	c = aW
	i = aX
	j = x
	aY = an
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto G
	}
	N = aY
H:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(s == 2) != 0 {
		goto I
	}
	ao = N
J:
	cA = m.G1
	if cA == 0 {
		goto K
	}
	ap = c
	aq = i
	a1 = h
	a2 = j
	a3 = y
	a4 = ao
	a5 = L
L:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(s == 3) != 0 {
		goto M
	}
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	P = aq
b:
	c9 = m.G1
	if c9 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 32
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bg
	l = bn
	g = bh
	ax = bi
	z = bj
	A = bk
	q = bl
	r = bm
	goto h
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = X
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 32
	m.StepsLeft = b
	return 0
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	s = bu
	goto j
k:
	B = ax
	goto l
m:
	if B != 0 {
		ap = f
		aq = l
		a1 = B
		a2 = z
		a3 = A
		a4 = q
		a5 = r
		goto L
	}
	bx = m.G0
	ay = 16
	Y = bx - ay
	m.G0 = Y
	m.StepsLeft = b - 1
	az = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = az
	by = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	bz = Fn10846(m, by)
	a = m.M
	b = m.StepsLeft
	m.G0 = Y + ay
	C = base.B2i32(bz != 0)
	goto n
o:
	if C != 0 {
		G = l
		ah = C
		ai = z
		goto s
	}
	bB = m.G0
	Z = bB - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	aA = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aA
	bC = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	aB = Fn10870(m, bC)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto Q
	}
	D = 0
R:
	m.G0 = Z + 16
	aC = 0
	aD = base.B2i32(D&1 == aC)
	if aD == aC {
		goto S
	}
	m.StepsLeft = b - 1
	bF = Fn10019(m, D)
	a = m.M
	b = m.StepsLeft
	aF = aD
	aG = bF
T:
	aa = aF
	E = aG
	goto p
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+32)))
	D = bE
	goto R
S:
	aE = D << 8
	aF = aE
	aG = aE | 14
	goto T
q:
	aI = 0
	bH = m.G1
	if bH == 2 {
		goto U
	}
	F = g
	ab = E
	ac = f
	ad = l
	ae = 2058
	aJ = aI
V:
	bS = m.G1
	if bS == 2 {
		goto W
	}
	aK = aI
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	af = aJ
Z:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(aK == aL) != 0 {
		goto aa
	}
	aM = F
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ce = m.G1
	if ce == 1 {
		Q = f
		R = l
		S = aa
		T = E
		U = A
		V = q
		W = r
		X = 0
		goto a
	}
	ag = aN
	goto r
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	bN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	F = bM
	ab = bN
	ac = bO
	ad = bP
	ae = bQ
	aJ = bR
	goto V
ad:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 24
	aN = 0
	goto e
W:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aK = bY
	goto X
Y:
	m.StepsLeft = b - 1
	b0 = Fn5294(m)
	a = m.M
	b = m.StepsLeft
	af = b0
	goto Z
aa:
	m.StepsLeft = b - 1
	b2 = Fn4917(m, F, ab, ac, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ad
	}
	aM = b2
	goto ab
ac:
	aN = aM
	goto e
t:
	H = base.B2i32(f == 0)
	aj = -1
	goto u
v:
	if H != 0 {
		I = H
		J = G
		K = aj
		goto c
	}
	aO = -1
	t = *(*int32)(unsafe.Add(a, uint32(G)))
	ci = base.B2i32(t == 2)
	if t == 2 {
		I = t
		J = ci
		K = aO
		goto c
	}
	u = t
	v = base.B2i32(t&1 == 0)
	ak = aO
	goto w
y:
	m.StepsLeft = b - 1
	cl = Fn7468(m, u)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cm = m.G1
	if cm == aP {
		Q = u
		R = v
		S = ah
		T = ai
		U = ak
		V = q
		W = r
		X = aP
		goto a
	}
	aQ = cl
	goto z
A:
	co = base.B2i32(0 < w)
	if 0 < w {
		I = co
		J = v
		K = w
		goto c
	}
	m.StepsLeft = b
	return 2
B:
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	h = g + 12
	aR = cq
	L = g + 20
	goto C
D:
	aS = 2
	if x&8192 != 0 {
		goto ae
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = cs
af:
	if aT <= 0 {
		P = aS
		goto b
	}
	if p < 0 {
		goto ag
	}
	if p == 0 {
		P = aS
		goto b
	}
	aU = p - 1
ah:
	aV = 0
	aW = aV
	aX = aV
	y = aU
	goto E
ae:
	aT = int32(uint32(x)>>15) & 127
	goto af
ag:
	aU = -1
	goto ah
G:
	if j&8192 == 0 {
		goto ai
	}
	if uint32(int32(uint32(j)>>15)&127) <= uint32(c) {
		al = c
		am = i
		x = j
		p = y
		an = h
		goto d
	}
	a0 = h
aj:
	cw = *(*int32)(unsafe.Add(a, uint32(i+a0)))
	N = cw
	goto H
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	cu = base.B2i32(aZ <= c)
	if aZ <= c {
		al = c
		am = i
		x = j
		p = y
		an = cu
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = cv
	goto aj
I:
	m.StepsLeft = b - 1
	cy = Fn11098(m, N)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		Q = c
		R = i
		S = h
		T = j
		U = y
		V = N
		W = L
		X = 2
		goto a
	}
	ao = cy
	goto J
K:
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	c = c + 1
	i = i + 4
	j = cB
	aY = ao
	goto F
M:
	a6 = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	O = ap
	as = a6
	at = 1
al:
	cL = m.G1
	if cL == 2 {
		goto am
	}
	au = a6
an:
	cS = m.G1
	a7 = 0
	if base.B2i32(cS == a7)|base.B2i32(au == a7) != 0 {
		goto ao
	}
	av = O
ap:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(au == 1) != 0 {
		goto aq
	}
ar:
	cX = m.G1
	if cX == 0 {
		goto as
	}
at:
	c7 = m.G1
	if c7 == 1 {
		Q = ap
		R = aq
		S = a1
		T = a2
		U = a3
		V = a4
		W = a5
		X = 3
		goto a
	}
	goto N
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	O = cI
	as = cJ
	at = cK
	goto al
f:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ba
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = a9
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	goto at
am:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	au = cR
	goto an
ao:
	m.StepsLeft = b - 1
	cT = Fn10865(m, O, as, at)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		a9 = O
		ba = 0
		goto f
	}
	av = cT
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5257(m, av)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cW = m.G1
	if cW == a8 {
		a9 = av
		ba = a8
		goto f
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b
	return P
}
func Fn4281(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, af, ag, ah, ai, aj, s, ak, al, am, c, G, H, an, ao, ap int32
	var aq, ar, as, at, I, au, t, J, av, aw, K, u, v, w, L, N int32
	var e, ax, g, x, ay, az, O, y, aA, P, aB, aC, aD, Q, h, aE int32
	var aF, aG, o, i, R, aH, j, p, S, aI, q, f, z, T, A, aJ int32
	var U, r, k, B, V, W, C, X, aK, Y, D, aL, aM, aN, aO, aP int32
	var aQ, E, aR, aS, aT int32
	var Z, aa, ab, l, ac, F, ad, aU, n, ae float64
	_ = aI
	d = 0
	Z = float64(0)
	af = m.G1
	if af == 2 {
		goto e
	}
	c = l0
	G = d
	H = d
f:
	an = m.G1
	if an == 2 {
		goto g
	}
	I = d
h:
	au = m.G1
	if au == 0 {
		goto i
	}
	v = d
	w = G
	L = d
	N = d
	e = H
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	y = w
l:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(I == P) != 0 {
		goto m
	}
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	Q = e
p:
	h = Q
b:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	al = *(*int32)(unsafe.Add(a, uint32(s)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = ak
	G = am
	H = al
	goto f
r:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = 0
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 12
	m.StepsLeft = b
	return float64(0)
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	I = at
	goto h
i:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	J = t & 16384
	if J != 0 {
		goto s
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = av
	u = aw
t:
	v = u
	w = base.B2i32(u == 0)
	L = K
	N = J
	e = t
	goto j
s:
	K = c + 12
	u = int32(uint32(t)>>15) & 511
	goto t
k:
	if w != 0 {
		h = e
		goto b
	}
	g = v
	x = L + v<<2 - 4
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g != 1 {
		goto v
	}
w:
	if N == 0 {
		goto x
	}
	O = int32(uint32(e)>>15) & 511
y:
	if uint32(O) <= uint32(g) {
		h = e
		goto b
	}
	y = g
	goto l
v:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay == 0 {
		g = g - 1
		x = x - 4
		goto u
	}
	goto w
x:
	az = *(*int32)(unsafe.Add(a, uint32(c+12)))
	O = az
	goto y
m:
	m.StepsLeft = b - 1
	Fn4232(m, c, y)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto r
	}
	goto n
o:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aD
	goto p
q:
	if h&16384 != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = aF
	i = aG
A:
	if i == 0 {
		n = float64(0)
		goto a
	}
	R = o + i<<2 - 4
	aH = *(*int32)(unsafe.Add(a, uint32(R)))
	j = i<<5 - base.I32_clz(aH)
	if 1077 < j {
		n = math.Float64frombits(uint64(0x7ff0000000000000))
		goto a
	}
	p = 54
	S = j - p
	aI = base.B2i32(p < j)
	if p < j {
		goto B
	}
	q = 0
C:
	if p < j {
		goto D
	}
	f = 0
E:
	z = i - 1
	if f < z {
		goto F
	}
	r = z
	l = Z
G:
	k = *(*int32)(unsafe.Add(a, uint32(o+r<<2)))
	if q == 0 {
		D = k
		F = l
		goto c
	}
	B = int32(-1) << (uint(q) % 32)
	V = int32(1) << (uint(q) % 32)
	if k&V == 0 {
		goto d
	}
	if k&int32(int64(B)^int64(int32(-1))) == 0 {
		goto H
	}
I:
	Y = int32(int64(V) + int64(k&B))
	if Y != 0 {
		goto J
	}
	ac = base.F64_add(l, float64(1))
K:
	D = Y
	F = ac
c:
	ad = base.F64_add(base.F64_mul(F, float64(4.294967296e+09)), base.F64_convert_i32_u(D))
	if f == 0 {
		n = ad
		goto a
	}
	m.StepsLeft = b - 1
	aU = Fn12669(m, ad, f<<5)
	a = m.M
	b = m.StepsLeft
	n = aU
a:
	if h&8192 != 0 {
		goto L
	}
	ae = base.F64_neg(n)
M:
	m.StepsLeft = b
	return ae
z:
	o = c + 12
	i = int32(uint32(h)>>15) & 511
	goto A
B:
	q = S
	goto C
D:
	f = int32(uint32(S) >> 5)
	goto E
F:
	T = z
	A = R
	aa = Z
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	ab = base.F64_add(base.F64_mul(aa, float64(4.294967296e+09)), base.F64_convert_i32_u(aJ))
	U = T - 1
	if uint32(f) < uint32(U) {
		T = U
		A = A - 4
		aa = ab
		goto N
	}
	r = f
	l = ab
	goto G
d:
	D = k & B
	F = l
	goto c
H:
	W = r + 1
	C = o + r<<2 - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = W - 1
	if X <= 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(C)))
	if aK == 0 {
		W = X
		C = C - 4
		goto O
	}
	goto I
J:
	ac = l
	goto K
L:
	ae = n
	goto M
}
func Fn4301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bu, bv, bw, bx, by, v, bz, bA, bB, bC, bD, d, w, aQ, al int32
	var am, bE, bF, bG, bH, bI, bJ, bK, g, bL, S, bM, aR, aS, aT, bN int32
	var T, an, F, x, bO, aU, ao, bP, bQ, f, bR, ap, aV, bS, U, V int32
	var c, aW, k, l, bT, h, bU, bV, bW, aX, bX, bY, bZ, G, aY, b0 int32
	var H, b1, b2, b3, b4, b5, I, b6, b7, b8, b9, ca, J, y, aZ, a0 int32
	var aq, cb, cc, cd, ce, cf, cg, ch, W, ci, cj, a1, ck, cl, ar, i int32
	var cm, X, cn, a2, co, cp, Y, cq, cr, Z, cs, ct, a3, cu, as, cv int32
	var cw, cx, at, au, av, cy, a4, cz, cA, cB, aw, ax, ay, az, aA, cC int32
	var cD, cE, cF, cG, cH, K, cI, cJ, cK, cL, cM, a5, a6, a7, cN, a8 int32
	var aB, cO, aa, cP, cQ, cR, cS, cT, ab, cU, cV, cW, a9, ba, bb, cX int32
	var cY, cZ, c0, c1, c2, c3, aC, c4, c5, aD, bc, c6, ac, ad, aE, c7 int32
	var bd, c8, c9, j, da, aF, db, dc, dd, be, de, df, bf, bg, bh, dg int32
	var dh, di, dj, dk, dl, ae, dm, dn, do, bi, dp, aG, dq, z, dr, bj int32
	var ds, dt, du, dv, dw, af, dx, dy, dz, dA, aH, aI, aJ, bk, dB, dC int32
	var dD, dE, dF, dG, dH, aK, dI, dJ, A, ag, ah, n, dK, bl, bm, dL int32
	var dM, dN, dO, aL, dP, aM, dQ, dR, bn, dS, bo, bp, dT, dU, dV, dW int32
	var dX, dY, ai, dZ, d0, d1, bq, d2, aN, d3, B, C, L, N, O, d4 int32
	var d5, d6, aj, d7, d8, d9, br, ea, o, p, q, r, s, t, eb, ec int32
	var ed, ee, ef, eg, D, eh, ei, ej int32
	var ek, e, el, E, bs, bt, aO, em, ak, en, aP, P, Q, u float64
	_ = cz
	R = 0
	bu = m.G1
	if bu == 2 {
		goto l
	}
	d = l0
	w = l1
	aQ = R
	e = float64(0)
	al = R
	am = R
m:
	bE = m.G1
	if bE == 2 {
		goto n
	}
	g = R
o:
	bL = m.G1
	if bL != 0 {
		goto p
	}
	S = base.B2i32(w&1 == 0)
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	T = w
	an = S
	F = al
	x = am
s:
	bO = m.G1
	aU = 0
	if base.B2i32(bO == aU)|base.B2i32(g == aU) != 0 {
		goto t
	}
	f = T
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	c = f
	aW = an
	k = F
	l = x
w:
	bT = m.G1
	if bT != 0 {
		goto x
	}
	h = base.B2i32(c == 0)
y:
	bU = m.G1
	if bU == 0 {
		goto z
	}
A:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	E = e
C:
	bY = m.G1
	bZ = m.G1
	if bZ != 0 {
		goto D
	}
	G = base.F64_ne(base.F64_abs(E), math.Float64frombits(uint64(0x7ff0000000000000)))
E:
	if G != 0 {
		goto F
	}
	aY = 1
G:
	if aY != 0 {
		goto H
	}
	a7 = G
	aO = E
I:
	cN = m.G1
	if cN == 0 {
		goto J
	}
	aB = a7
	ak = aO
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	aG = aB
M:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	z = aG
	P = ak
c:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aN = z
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	B = aN
	C = c
	L = h
	Q = P
	N = k
	O = l
d:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
	aj = B
S:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 6) != 0 {
		goto T
	}
	br = aj
U:
	ea = m.G1
	if ea == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ek = *(*float64)(unsafe.Add(a, uint32(v)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d = bz
	w = bD
	aQ = bA
	e = ek
	al = bB
	am = bC
	goto m
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = t
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(D)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = s
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 28
	m.StepsLeft = b
	return 0
n:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto o
p:
	S = aQ
	goto q
r:
	if S != 0 {
		c = w
		aW = S
		k = al
		l = am
		goto w
	}
	aR = w >> 1
	aS = w >> 31
	aT = aR ^ aS
	bN = *(*int32)(unsafe.Add(a, _consts[1]))
	T = bN
	an = aT
	F = aT - aS
	x = aR
	goto s
t:
	ao = 1
	m.StepsLeft = b - 1
	bP = Fn4221(m, T, ao, ao)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == ao {
		o = d
		p = T
		q = an
		u = e
		r = F
		s = x
		t = 0
		goto a
	}
	f = bP
	goto u
v:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if ap&16384 != 0 {
		goto W
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = F
	U = ap
	V = 1
X:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = V
	if 0 <= x {
		B = d
		C = f
		L = U
		Q = e
		N = V
		O = x
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = U & -8193
	B = d
	C = f
	L = U
	Q = e
	N = V
	O = x
	goto d
W:
	aV = ap&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	U = aV
	V = F
	goto X
x:
	h = aW
	goto y
z:
	if h != 0 {
		z = d
		P = e
		goto c
	}
	if c&2 != 0 {
		z = d
		P = e
		goto c
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bV&31 - 4 {
	case 0:
	default:
		z = d
		P = e
		goto c
	case 6:
		B = d
		C = c
		L = h
		Q = e
		N = k
		O = l
		goto d
	}
	goto A
B:
	m.StepsLeft = b - 1
	el = Fn4281(m, d)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bX = m.G1
	if bX == aX {
		o = d
		p = c
		q = h
		u = e
		r = k
		s = l
		t = aX
		goto a
	}
	E = el
	goto C
D:
	G = d
	goto E
F:
	aY = bY
	goto G
H:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
Z:
	cM = m.G1
	if cM != 0 {
		goto aa
	}
	a5 = base.F64_lt(E, float64(0))
	if a5 != 0 {
		goto ab
	}
	bs = math.Float64frombits(uint64(0x7ff0000000000000))
ac:
	a6 = a5
	bt = bs
ad:
	a7 = a6
	aO = bt
	goto I
Y:
	H = 0
	b1 = m.G1
	if b1 == 2 {
		goto ae
	}
	J = 25273999
	y = H
	aZ = H
	a0 = H
	aq = H
af:
	cb = m.G1
	if cb == 2 {
		goto ag
	}
	W = H
ah:
	ci = m.G1
	if ci == 0 {
		goto ai
	}
	ar = aZ
	i = a0
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	X = ar
al:
	cn = m.G1
	a2 = 0
	if base.B2i32(cn == a2)|base.B2i32(W == a2) != 0 {
		goto am
	}
	Y = X
an:
	cq = m.G1
	if cq == 0 {
		goto ao
	}
	Z = aq
ap:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	as = y
ar:
	cv = m.G1
	if cv == 0 {
		goto as
	}
	at = J
	au = as
	av = Y
at:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(W == 2) != 0 {
		goto au
	}
f:
	cB = m.G1
	if cB == 0 {
		goto av
	}
g:
	cL = m.G1
	if cL == 1 {
		o = G
		p = c
		q = h
		u = E
		r = k
		s = l
		t = 2
		goto a
	}
	goto Z
ae:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(I)+4))
	J = b6
	y = ca
	aZ = b7
	a0 = b8
	aq = b9
	goto af
e:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aA
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = az
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	goto g
ag:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	W = ch
	goto ah
ai:
	cj = m.G0
	a1 = cj - 16
	m.G0 = a1
	m.StepsLeft = b - 1
	ck = Fn11041(m)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ar = base.B2i32(cl&-3 == 0)
	i = a1
	goto aj
ak:
	if ar != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	X = i + 8
	goto al
am:
	m.StepsLeft = b - 1
	co = Fn11163(m, X)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aw = J
		ax = y
		ay = X
		az = aq
		aA = 0
		goto e
	}
	Y = co
	goto an
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = cr
	goto ap
aq:
	m.StepsLeft = b - 1
	ct = Fn5091(m, 0, Y, Z, J, y)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cu = m.G1
	if cu == a3 {
		aw = J
		ax = y
		ay = Y
		az = Z
		aA = a3
		goto e
	}
	as = ct
	goto ar
as:
	cw = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = as
	cx = *(*int32)(unsafe.Add(a, _consts[76]))
	at = cw
	au = cx
	av = i + 12
	goto at
au:
	a4 = 1
	m.StepsLeft = b - 1
	cz = Fn11018(m, at, au, a4, av)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == a4 {
		aw = at
		ax = au
		ay = av
		az = Z
		aA = 2
		goto e
	}
	goto f
av:
	m.G0 = i + 16
	goto g
aa:
	a6 = G
	bt = E
	goto ad
ab:
	bs = math.Float64frombits(uint64(0xfff0000000000000))
	goto ac
J:
	a8 = c + 12
	em = *(*float64)(unsafe.Add(a, uint32(a8)))
	aB = a8
	ak = base.F64_mul(aO, em)
	goto K
L:
	aa = 0
	cP = m.G1
	if cP == 2 {
		goto aw
	}
	aP = ak
	a9 = aa
	ba = aa
	bb = aa
ax:
	cX = m.G1
	if cX == 2 {
		goto ay
	}
	aC = aa
az:
	c4 = m.G1
	if c4 == 0 {
		goto aA
	}
	ac = a9
	ad = ba
	aE = bb
aB:
	c7 = m.G1
	bd = 0
	if base.B2i32(c7 == bd)|base.B2i32(aC == bd) != 0 {
		goto aC
	}
	j = ac
aD:
	da = m.G1
	if da == 0 {
		goto aE
	}
	aF = ad
aF:
	db = m.G1
	if db == 0 {
		goto aG
	}
aH:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(aC == 1) != 0 {
		goto aI
	}
b:
	df = m.G1
	if df == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dp = m.G1
	if dp == 1 {
		o = aB
		p = c
		q = h
		u = ak
		r = k
		s = l
		t = 3
		goto a
	}
	aG = bi
	goto M
aw:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cT)))
	en = *(*float64)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	aP = en
	a9 = cW
	ba = cU
	bb = cV
	goto ax
i:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = bh
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = aP
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = bf
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aE
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	bi = 0
	goto h
ay:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aC = c3
	goto az
aA:
	c5 = m.G0
	aD = c5 - 16
	m.G0 = aD
	m.StepsLeft = b - 1
	bc = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bc
	c6 = *(*int32)(unsafe.Add(a, _consts[77]))
	ac = bc
	ad = c6
	aE = aD
	goto aB
aC:
	m.StepsLeft = b - 1
	c8 = Fn5648(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		bf = ac
		bg = ad
		bh = 0
		goto i
	}
	j = c8
	goto aD
aE:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = aP
	aF = base.B2i32(j == 0)
	goto aF
aG:
	if aF != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if dc&8 != 0 {
		goto b
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn10625(m, j)
	a = m.M
	b = m.StepsLeft
	be = 1
	de = m.G1
	if de == be {
		bf = j
		bg = aF
		bh = be
		goto i
	}
	goto b
aJ:
	m.G0 = aE + 16
	bi = j
	goto h
N:
	m.StepsLeft = b
	return aG
O:
	bj = 0
	ds = m.G1
	if ds == 2 {
		goto aK
	}
	aH = z
	aI = c
	aJ = 42
	bk = bj
aL:
	dB = m.G1
	if dB == 2 {
		goto aM
	}
	aK = bj
aN:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	ag = aH
	ah = aI
	n = bk
aP:
	dK = m.G1
	bl = 0
	if base.B2i32(dK == bl)|base.B2i32(aK == bl) != 0 {
		goto aQ
	}
aR:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	aL = ag
aT:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aK == 1) != 0 {
		goto aU
	}
	bn = ah
aV:
	dS = m.G1
	if dS == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d2 = m.G1
	if d2 == 1 {
		o = z
		p = c
		q = h
		u = P
		r = k
		s = l
		t = 4
		goto a
	}
	aN = bq
	goto P
aK:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(af)))
	dy = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aH = dx
	aI = dy
	aJ = dz
	bk = dA
	goto aL
k:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = bp
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bo
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	bq = 0
	goto j
aM:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aK = dH
	goto aN
aO:
	dJ = m.G0
	A = dJ - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aH
	ag = A + 12
	ah = A + 8
	n = A
	goto aP
aQ:
	bm = 1
	m.StepsLeft = b - 1
	Fn7447(m, ag, ah, bm)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bm {
		bo = ag
		bp = 0
		goto k
	}
	goto aR
aS:
	dN = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aL = dO
	goto aT
aU:
	aM = 1
	m.StepsLeft = b - 1
	dQ = Fn10899(m, aL, aJ, aM, n)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == aM {
		bo = aL
		bp = aM
		goto k
	}
	bn = dQ
	goto aV
aW:
	m.G0 = n + 16
	bq = bn
	goto j
Q:
	m.StepsLeft = b
	return aN
R:
	m.StepsLeft = b - 1
	d5 = Fn4302(m, B, C)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		o = B
		p = C
		q = L
		u = Q
		r = N
		s = O
		t = 5
		goto a
	}
	aj = d5
	goto S
T:
	m.StepsLeft = b - 1
	d8 = Fn4240(m, aj)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		o = aj
		p = C
		q = L
		u = Q
		r = N
		s = O
		t = 6
		goto a
	}
	br = d8
	goto U
V:
	m.StepsLeft = b
	return br
}
func Fn4352(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aI, aJ, aK, aL, aM, C, aN, aO, aP, c, ab, D, aQ, aR, aS int32
	var aT, aU, aV, aW, d, aX, aY, n, aZ, ac, a0, a1, a2, o, a3, ad int32
	var a4, a5, a6, p, a7, a8, a9, ba, q, bb, bc, bd, be, r, bf, bg int32
	var bh, bi, s, bj, bk, bl, bm, t, bn, bo, bp, bq, u, br, bs, bt int32
	var bu, v, bv, bw, bx, by, w, bz, bA, bB, bC, ae, x, af, ag, bD int32
	var E, bE, bF, bG, bH, bI, F, bJ, bK, bL, j, ah, ai, bM, bN, bO int32
	var bP, bQ, bR, bS, aj, bT, bU, ak, G, h, bV, bW, H, al, I, am int32
	var an, bX, k, ao, bY, J, K, bZ, b0, L, ap, aq, b1, ar, as, b2 int32
	var N, b3, at, b4, b5, b6, b7, b8, b9, ca, cb, cc, O, cd, ce, cf int32
	var cg, ch, ci, y, cj, ck, cl, cm, z, cn, co, cp, au, P, cq, Q int32
	var cr, cs, ct, cu, cv, R, cw, cx, cy, A, av, aw, cz, cA, cB, cC int32
	var cD, cE, cF, ax, cG, cH, ay, S, i, cI, T, az, U, aA, aB, cJ int32
	var l, aC, cK, V, W, cL, cM, X, aD, aE, cN, aF, aG, cO, Y, cP int32
	var aH, cQ, cR, cS, cT, cU, cV, cW, cX, cY, Z, cZ, c0, c1, c2, e int32
	var f, g, c3, c4, c5, c6, c7, c8, aa, c9, da, db int32
	_, _ = b4, cQ
	B = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	c = l0
	ab = B
	D = B
j:
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	d = B
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	n = ab
n:
	aZ = m.G1
	ac = 0
	if base.B2i32(aZ == ac)|base.B2i32(d == ac) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	o = n
r:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(d == 1) != 0 {
		goto s
	}
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	p = o
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(d == 2) != 0 {
		goto w
	}
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	q = p
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
B:
	bd = m.G1
	if bd == 0 {
		goto C
	}
	r = q
D:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	s = r
H:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(d == 5) != 0 {
		goto I
	}
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	t = s
L:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
	u = t
P:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(d == 7) != 0 {
		goto Q
	}
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
	v = u
T:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(d == 8) != 0 {
		goto U
	}
V:
	bx = m.G1
	if bx == 0 {
		goto W
	}
	w = v
X:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 9) != 0 {
		goto Y
	}
Z:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto aa
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+52)))
	x = ae
	af = base.B2i32(ae == 0)
ab:
	if af != 0 {
		goto ac
	}
	ag = 1
ad:
	if ag != 0 {
		goto ae
	}
af:
	ch = m.G1
	if ch == 0 {
		goto ag
	}
	y = x
ah:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 11) != 0 {
		goto ai
	}
aj:
	cl = m.G1
	if cl == 0 {
		goto ak
	}
	z = y
al:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 12) != 0 {
		goto am
	}
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	P = c
ap:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(d == 13) != 0 {
		goto aq
	}
b:
	m.StepsLeft = b
	return
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 12
	aM = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	aO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	c = aN
	ab = aO
	D = aP
	goto j
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = g
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = e
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	m.StepsLeft = b
	return
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = aW
	goto l
m:
	if c == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	n = aY
	goto n
o:
	m.StepsLeft = b - 1
	Fn5716(m, n)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		e = c
		f = n
		g = 0
		goto a
	}
	goto p
q:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = a2
	goto r
s:
	m.StepsLeft = b - 1
	Fn5716(m, o)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a4 = m.G1
	if a4 == ad {
		e = c
		f = o
		g = ad
		goto a
	}
	goto t
u:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	p = a6
	goto v
w:
	m.StepsLeft = b - 1
	Fn5716(m, p)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		e = c
		f = p
		g = 2
		goto a
	}
	goto x
y:
	ba = *(*int32)(unsafe.Add(a, uint32(c+24)))
	q = ba
	goto z
A:
	m.StepsLeft = b - 1
	Fn5716(m, q)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		e = c
		f = q
		g = 3
		goto a
	}
	goto B
C:
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = be
	goto D
E:
	m.StepsLeft = b - 1
	Fn5716(m, r)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		e = c
		f = r
		g = 4
		goto a
	}
	goto F
G:
	bi = *(*int32)(unsafe.Add(a, uint32(c+20)))
	s = bi
	goto H
I:
	m.StepsLeft = b - 1
	Fn5716(m, s)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		e = c
		f = s
		g = 5
		goto a
	}
	goto J
K:
	bm = *(*int32)(unsafe.Add(a, uint32(c+32)))
	t = bm
	goto L
M:
	m.StepsLeft = b - 1
	Fn5716(m, t)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		e = c
		f = t
		g = 6
		goto a
	}
	goto N
O:
	bq = *(*int32)(unsafe.Add(a, uint32(c+36)))
	u = bq
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5716(m, u)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		e = c
		f = u
		g = 7
		goto a
	}
	goto R
S:
	bu = *(*int32)(unsafe.Add(a, uint32(c+40)))
	v = bu
	goto T
U:
	m.StepsLeft = b - 1
	Fn5716(m, v)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		e = c
		f = v
		g = 8
		goto a
	}
	goto V
W:
	by = *(*int32)(unsafe.Add(a, uint32(c+44)))
	w = by
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5716(m, w)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		e = c
		f = w
		g = 9
		goto a
	}
	goto Z
aa:
	x = w
	af = D
	goto ab
ac:
	ag = bB
	goto ad
ae:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 10) != 0 {
		goto ar
	}
as:
	goto af
ar:
	E = 0
	bE = m.G1
	if bE == 2 {
		goto at
	}
	j = x
	ah = E
	ai = E
au:
	bM = m.G1
	if bM == 2 {
		goto av
	}
	aj = E
aw:
	bT = m.G1
	if bT == 0 {
		goto ax
	}
	G = ah
	h = ai
ay:
	bV = m.G1
	if bV == 0 {
		goto az
	}
	N = G
aA:
	b3 = m.G1
	at = 0
	if base.B2i32(b3 == at)|base.B2i32(aj == at) != 0 {
		goto aB
	}
c:
	b6 = m.G1
	if b6 == 0 {
		goto aC
	}
d:
	cg = m.G1
	if cg == 1 {
		e = c
		f = x
		g = 10
		goto a
	}
	goto as
at:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)))
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(F)+8))
	j = bJ
	ah = bL
	ai = bK
	goto au
aD:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(O))) = j
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	goto d
av:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aj = bS
	goto aw
ax:
	bU = m.G0
	ak = bU - 16
	m.G0 = ak
	G = base.B2i32(j == 0)
	h = ak
	goto ay
az:
	if G != 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bW == 0 {
		goto c
	}
	H = 0
	al = *(*int32)(unsafe.Add(a, _consts[34]))
	if al == H {
		goto aE
	}
	k = al
aF:
	ao = k + 156
	if k != 0 {
		goto aG
	}
aH:
	J = k
	K = ao
e:
	m.StepsLeft = b - 1
	bZ = Fn5629(m, J)
	a = m.M
	b = m.StepsLeft
	L = K
	ap = bZ
aI:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if aq != 0 {
		goto aJ
	}
	ar = 0
aK:
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+13)) = uint16(as)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(as)
	b2 = ar & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(b2)
	N = h + 4
	goto aA
aL:
	b0 = *(*int32)(unsafe.Add(a, uint32(k+328)))
	L = ao
	ap = b0
	goto aI
aE:
	m.StepsLeft = b - 1
	I = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	am = 156
	if I == 0 {
		J = H
		K = am
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if an == 0 {
		J = H
		K = am
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(an+12)))
	k = bX
	goto aF
aG:
	bY = *(*int32)(unsafe.Add(a, _consts[35]))
	if bY == 0 {
		goto aL
	}
	goto aH
aJ:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+8))))
	ar = b1
	goto aK
aB:
	m.StepsLeft = b - 1
	b4 = Fn9469(m, j, 2843, N)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto aD
	}
	goto c
aC:
	m.G0 = h + 16
	goto d
ag:
	ci = *(*int32)(unsafe.Add(a, uint32(c+60)))
	y = ci
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5716(m, y)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		e = c
		f = y
		g = 11
		goto a
	}
	goto aj
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	z = cm
	goto al
am:
	m.StepsLeft = b - 1
	Fn5716(m, z)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		e = c
		f = z
		g = 12
		goto a
	}
	goto an
ao:
	au = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if au == 0 {
		goto b
	}
	P = au
	goto ap
aq:
	Q = 0
	cr = m.G1
	if cr == 2 {
		goto aM
	}
	A = P
	av = Q
	aw = Q
aN:
	cz = m.G1
	if cz == 2 {
		goto aO
	}
	ax = Q
aP:
	cG = m.G1
	if cG == 0 {
		goto aQ
	}
	S = av
	i = aw
aR:
	cI = m.G1
	if cI == 0 {
		goto aS
	}
	Y = S
aT:
	cP = m.G1
	aH = 0
	if base.B2i32(cP == aH)|base.B2i32(ax == aH) != 0 {
		goto aU
	}
f:
	cS = m.G1
	if cS == 0 {
		goto aV
	}
g:
	c2 = m.G1
	if c2 == 1 {
		e = P
		f = z
		g = 13
		goto a
	}
	goto b
aM:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+8))
	A = cw
	av = cy
	aw = cx
	goto aN
aW:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	goto g
aO:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ax = cF
	goto aP
aQ:
	cH = m.G0
	ay = cH - 16
	m.G0 = ay
	S = base.B2i32(A == 0)
	i = ay
	goto aR
aS:
	if S != 0 {
		goto f
	}
	T = 0
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	if az == T {
		goto aX
	}
	l = az
aY:
	aC = l + 156
	if l != 0 {
		goto aZ
	}
a0:
	V = l
	W = aC
h:
	m.StepsLeft = b - 1
	cL = Fn5629(m, V)
	a = m.M
	b = m.StepsLeft
	X = W
	aD = cL
a1:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = X
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if aE != 0 {
		goto a2
	}
	aF = 0
a3:
	aG = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+13)) = uint16(aG)
	*(*uint8)(unsafe.Add(a, uint32(i)+15)) = uint8(aG)
	cO = aF & 1
	*(*uint8)(unsafe.Add(a, uint32(i)+12)) = uint8(cO)
	Y = i + 4
	goto aT
a4:
	cM = *(*int32)(unsafe.Add(a, uint32(l+328)))
	X = aC
	aD = cM
	goto a1
aX:
	m.StepsLeft = b - 1
	U = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	aA = 156
	if U == 0 {
		V = T
		W = aA
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(U+28)))
	if aB == 0 {
		V = T
		W = aA
		goto h
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	l = cJ
	goto aY
aZ:
	cK = *(*int32)(unsafe.Add(a, _consts[35]))
	if cK == 0 {
		goto a4
	}
	goto a0
a2:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	aF = cN
	goto a3
aU:
	m.StepsLeft = b - 1
	cQ = Fn9469(m, A, 2841, Y)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto aW
	}
	goto f
aV:
	m.G0 = i + 16
	goto g
}
func Fn4363(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, h, aY, aZ, a0, a1, a2, a3, c, e, aj int32
	var ak, al, u, a4, a5, a6, a7, a8, a9, ba, l, bb, bc, am, Y, d int32
	var bd, be, bf, Z, bg, an, v, aa, bh, w, bi, bj, x, n, o, bk int32
	var ao, bl, bm, y, bn, ap, ab, aq, ar, z, i, g, bo, bp, A, bq int32
	var B, br, p, bs, bt, bu, bv, bw, C, bx, by, bz, bA, D, as, at int32
	var au, bB, bC, bD, bE, bF, bG, bH, av, bI, bJ, ac, aw, ax, ay, az int32
	var aA, bK, E, bL, aB, F, aC, G, bM, aD, bN, aE, aF, aG, aH, aI int32
	var bO, ad, ae, bP, aJ, af, bQ, bR, bS, bT, bU, bV, bW, bX, H, bY int32
	var bZ, b0, aK, b1, aL, b2, b3, I, b4, J, b5, b6, K, q, r, b7 int32
	var b8, b9, L, ca, aM, ag, aN, aO, N, O, P, cb, ah, Q, cc, cd int32
	var ce, R, cf, cg, ch, s, aP, S, aQ, t, ci, cj, f, ck, aR, cl int32
	var cm, ai, cn, aS, co, T, cp, U, V, W, X, cq, cr, cs, ct, cu int32
	var cv, j, cw, cx, cy int32
	k = 0
	aT = m.G1
	if aT == 2 {
		goto l
	}
	c = l0
	e = l1
	aj = k
	ak = k
	al = k
	u = k
m:
	a4 = m.G1
	if a4 == 2 {
		goto n
	}
	l = k
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	Y = aj
	d = al
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	v = Y
	aa = ak
s:
	bh = m.G1
	if bh == 0 {
		goto t
	}
	x = v
	n = aa
	o = u
u:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(l == ao) != 0 {
		goto v
	}
	y = x
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	aq = y
	ar = n
y:
	z = aq
	i = ar
	g = o
b:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	A = z
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	B = A
C:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
E:
	aL = B
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
	I = aL
H:
	b4 = m.G1
	if b4 == 0 {
		goto I
	}
	K = I
	q = i
	r = g
J:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 2) != 0 {
		goto K
	}
	L = K
L:
	ca = m.G1
	if ca == 0 {
		goto M
	}
	aN = L
	aO = q
N:
	N = aN
	O = aO
	P = r
c:
	cb = m.G1
	if cb == 0 {
		goto O
	}
	ah = N
	Q = O
P:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
	R = Q
R:
	cf = m.G1
	if cf == 0 {
		goto S
	}
T:
	t = R
d:
	ci = m.G1
	if ci == 0 {
		goto U
	}
V:
	T = t
e:
	cp = m.G1
	if cp == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aY
	e = a3
	aj = aZ
	ak = a0
	al = a1
	u = a2
	goto m
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = X
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 24
	m.StepsLeft = b
	return 0
n:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	l = ba
	goto o
p:
	bc = m.G0
	am = bc - 16
	m.G0 = am
	Y = base.B2i32(e == 0)
	d = am
	goto q
r:
	if Y != 0 {
		goto f
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if be != 0 {
		goto f
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if bf == 0 {
		goto X
	}
f:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = base.B2i32(Z&16384 == 0)
	if Z&16384 == 0 {
		goto Y
	}
X:
	T = c + 16
	goto e
Y:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	v = base.B2i32(Z&65536 == an)
	aa = bg
	goto s
t:
	if v != 0 {
		z = v
		i = aa
		g = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bi = base.B2i32(w == 0)
	if w == 0 {
		z = w
		i = bi
		g = u
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	x = w
	n = bj
	o = d + 12
	goto u
v:
	m.StepsLeft = b - 1
	bl = Fn9448(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		U = x
		V = n
		W = o
		X = 0
		goto a
	}
	y = bl
	goto w
x:
	ap = base.B2i32(y == 0)
	if y == 0 {
		z = ap
		i = n
		g = o
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ab != 0 {
		T = ab
		goto e
	}
	aq = ap
	ar = ab
	goto y
z:
	bp = *(*int32)(unsafe.Add(a, _consts[34]))
	A = bp
	goto A
B:
	if A != 0 {
		aL = A
		goto F
	}
	B = d + 4
	goto C
D:
	p = 0
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	D = B
	as = p
	at = p
	au = p
aa:
	bB = m.G1
	if bB == 2 {
		goto ab
	}
	av = p
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	aB = p
	F = as
	aC = at
	G = au
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	ae = aC
ag:
	bP = m.G1
	aJ = 0
	if base.B2i32(bP == aJ)|base.B2i32(av == aJ) != 0 {
		goto ah
	}
g:
	bR = m.G1
	if bR == 0 {
		goto ai
	}
h:
	aK = 1
	b1 = m.G1
	if b1 == aK {
		U = B
		V = i
		W = g
		X = aK
		goto a
	}
	goto E
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 16
	bw = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	by = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bx
	as = bA
	at = by
	au = bz
	goto aa
aj:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = af
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	goto h
ab:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	av = bH
	goto ac
ad:
	bJ = m.G0
	ac = bJ - 16
	m.G0 = ac
	aw = *(*int32)(unsafe.Add(a, _consts[33]))
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	if ax != 0 {
		E = ax
		goto i
	}
	m.StepsLeft = b - 1
	ay = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		E = az
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	E = bK
i:
	bL = *(*int32)(unsafe.Add(a, uint32(aw+44)))
	aB = base.B2i32(E != bL)
	F = ac
	aC = E
	G = aw
	goto ae
af:
	if aB == 0 {
		goto ak
	}
	aF = *(*int32)(unsafe.Add(a, _consts[34]))
	if aF != 0 {
		ad = aF
		goto j
	}
	m.StepsLeft = b - 1
	aG = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aG
	aH = 0
	aI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if aI == aH {
		ad = aH
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	ad = bO
j:
	ae = ad
	goto ag
ak:
	aD = G + 48
	bN = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = bN + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = aE
	*(*int32)(unsafe.Add(a, uint32(D))) = aE
	goto g
ah:
	af = 0
	m.StepsLeft = b - 1
	Fn11502(m, ae, G, af, af, D)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto aj
	}
	goto g
ai:
	m.G0 = F + 16
	goto h
G:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(b3&1 == 0)
	goto H
I:
	if I != 0 {
		N = I
		O = i
		P = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	b5 = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = b5
		P = g
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	K = J
	q = b6
	r = d + 12
	goto J
K:
	m.StepsLeft = b - 1
	b8 = Fn9448(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		U = K
		V = q
		W = r
		X = 2
		goto a
	}
	L = b8
	goto L
M:
	aM = base.B2i32(L == 0)
	if L == 0 {
		N = aM
		O = q
		P = r
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ag != 0 {
		t = ag
		goto d
	}
	aN = aM
	aO = ag
	goto N
O:
	ah = c + 16
	Q = d + 8
	goto P
Q:
	m.StepsLeft = b - 1
	cd = Fn4394(m, ah, c, e, Q)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		U = ah
		V = Q
		W = P
		X = 3
		goto a
	}
	R = cd
	goto R
S:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cg == 0 {
		t = R
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	s = ch
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = s & -16385
	if aP == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto am
	}
	aQ = S
an:
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if s != S {
		s = S
		goto al
	}
	goto T
am:
	aQ = aP
	goto an
U:
	cj = *(*int32)(unsafe.Add(a, _consts[34]))
	if cj != 0 {
		T = t
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[33]))
	ck = *(*int32)(unsafe.Add(a, uint32(f+184)))
	aR = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if ck != aR {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f+188)))
	cm = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cl != cm {
		goto k
	}
	m.StepsLeft = b - 1
	Fn10117(m, f, aR)
	a = m.M
	b = m.StepsLeft
k:
	ai = f + 48
	cn = *(*int32)(unsafe.Add(a, uint32(ai)))
	aS = cn - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aS
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aS
	co = *(*int32)(unsafe.Add(a, uint32(ai)))
	if co == 0 {
		goto ao
	}
ap:
	goto V
ao:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto ap
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return T
}
func Fn4463(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aT, aU, aV, aW, aX, f, aY, aZ, a0, a1, a2, a3, a4, c, e int32
	var al, n, o, p, q, a5, a6, a7, a8, a9, ba, bb, r, bc, s, bd int32
	var W, am, X, an, be, v, bf, Y, bg, bh, w, x, bi, bj, bk, bl int32
	var bm, y, bn, bo, ao, bp, j, z, bq, ap, aq, br, ar, d, bs, t int32
	var bt, Z, as, aa, at, bu, A, bv, ab, bw, bx, B, C, by, bz, bA int32
	var bB, bC, D, bD, bE, au, bF, k, av, bG, l, ac, bH, aw, bI, bJ int32
	var E, bK, F, G, bL, ax, bM, ay, g, az, ad, bN, bO, aA, bP, aB int32
	var bQ, H, ae, bR, af, bS, bT, ag, bU, aC, u, I, bV, aD, bW, bX int32
	var bY, aE, aF, bZ, aG, b0, J, aH, b1, b2, aI, aJ, aK, aL, aM, aN int32
	var ah, ai, K, L, aO, aP, b3, aQ, aj, N, b4, aR, b5, b6, b7, b8 int32
	var aS, O, b9, ak, ca, P, Q, R, S, T, U, V, cb, cc, cd, ce int32
	var cf, cg, h, ch, ci, cj int32
	var ck, cl int64
	i = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	c = l0
	e = l1
	al = i
	n = i
	o = i
	p = i
	q = i
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	r = i
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	z = al
o:
	bq = m.G1
	if bq == 0 {
		goto p
	}
	l = z
	ac = n
q:
	bH = m.G1
	aw = 0
	if base.B2i32(bH == aw)|base.B2i32(r == aw) != 0 {
		goto r
	}
	E = ac
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	F = l
	G = E
e:
	bL = m.G1
	if bL == 0 {
		goto u
	}
	ay = F
v:
	g = c
	az = ay
	ad = G
w:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	H = az
	ae = ad
y:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
	ag = H
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	u = ag
	I = ae
C:
	bV = m.G1
	if I != 0 {
		goto D
	}
	aD = 1
E:
	if aD != 0 {
		goto F
	}
	aF = u
G:
	bZ = m.G1
	if bZ == 0 {
		goto H
	}
	aL = g
	aM = aF
	aN = I
	ah = p
I:
	ai = aL
	K = aM
	L = aN
	aO = o
	aP = q
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	aj = aO
	N = aP
L:
	b4 = m.G1
	aR = 0
	if N&base.B2i32(b4 == aR) == aR {
		goto M
	}
	O = L
N:
	b9 = m.G1
	if b9 == 0 {
		goto O
	}
a:
	m.StepsLeft = b
	return
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aY
	e = a4
	al = aZ
	n = a0
	o = a1
	p = a2
	q = a3
	goto k
d:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = V
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 28
	m.StepsLeft = b
	return
l:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	r = bb
	goto m
n:
	s = 0
	bd = m.G0
	W = bd - 16
	m.G0 = W
	if c == s {
		j = s
		goto b
	}
	if c&3 != 0 {
		j = s
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[34]))
	if am == 0 {
		goto P
	}
	v = am
Q:
	if v != 0 {
		goto R
	}
S:
	Y = v
f:
	m.StepsLeft = b - 1
	bg = Fn5629(m, Y)
	a = m.M
	b = m.StepsLeft
	w = bg
T:
	x = 0
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if bi == x {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+36)))
	if bk == w {
		goto g
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if bl&128 == 0 {
		j = x
		goto b
	}
g:
	bm = *(*int32)(unsafe.Add(a, uint32(w+1340)))
	if bm == 0 {
		j = x
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(y+28))))
	if bn&1 == 0 {
		j = x
		goto b
	}
	ck = *(*int64)(unsafe.Add(a, uint32(y+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(y+4)))
	ao = base.I32_wrap_i64(int64(uint64(ck*base.I64_extend_i32_u(c-bo)) >> 48))
	bp = *(*int32)(unsafe.Add(a, uint32(y+int32(uint32(ao)>>3)&8188+316)))
	j = int32(uint32(bp^-1)>>(uint(ao)%32)) & 1
b:
	m.G0 = W + 16
	if j != 0 {
		goto a
	}
	z = base.B2i32(c == 0)
	goto o
U:
	bh = *(*int32)(unsafe.Add(a, uint32(v+328)))
	w = bh
	goto T
P:
	m.StepsLeft = b - 1
	X = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = X
	if X == 0 {
		Y = s
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(X+28)))
	if an == 0 {
		Y = s
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(an+12)))
	v = be
	goto Q
R:
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	if bf == 0 {
		goto U
	}
	goto S
p:
	if z != 0 {
		F = z
		G = n
		goto e
	}
	ap = c & 3
	if ap != 0 {
		F = ap
		G = n
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	br = base.B2i32(aq&31 != 28)
	if aq&31 != 28 {
		F = br
		G = n
		goto e
	}
	ar = c
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(ar+68)))
	if d == 0 {
		goto a
	}
	if d&3 == 0 {
		goto W
	}
X:
	if d == 10 {
		goto a
	}
	t = 0
	bt = m.G0
	Z = bt - 16
	m.G0 = Z
	if d == t {
		k = t
		goto c
	}
	if d&3 != 0 {
		k = t
		goto c
	}
	as = *(*int32)(unsafe.Add(a, _consts[34]))
	if as == 0 {
		goto Y
	}
	A = as
Z:
	if A != 0 {
		goto aa
	}
ab:
	ab = A
h:
	m.StepsLeft = b - 1
	bw = Fn5629(m, ab)
	a = m.M
	b = m.StepsLeft
	B = bw
ac:
	C = 0
	by = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if by == C {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz+36)))
	if bA == B {
		goto i
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if bB&128 == 0 {
		k = C
		goto c
	}
i:
	bC = *(*int32)(unsafe.Add(a, uint32(B+1340)))
	if bC == 0 {
		k = C
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d&-65536)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(D+28))))
	if bD&1 == 0 {
		k = C
		goto c
	}
	cl = *(*int64)(unsafe.Add(a, uint32(D+8)))
	bE = *(*int32)(unsafe.Add(a, uint32(D+4)))
	au = base.I32_wrap_i64(int64(uint64(cl*base.I64_extend_i32_u(d-bE)) >> 48))
	bF = *(*int32)(unsafe.Add(a, uint32(D+int32(uint32(au)>>3)&8188+316)))
	k = int32(uint32(bF^-1)>>(uint(au)%32)) & 1
c:
	m.G0 = Z + 16
	if k != 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	bG = base.B2i32(av&8223 == 8194)
	if av&8223 == 8194 {
		goto a
	}
	l = d
	ac = bG
	goto q
W:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 == 28 {
		ar = d
		goto V
	}
	goto X
ad:
	bx = *(*int32)(unsafe.Add(a, uint32(A+328)))
	B = bx
	goto ac
Y:
	m.StepsLeft = b - 1
	aa = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	if aa == 0 {
		ab = t
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	if at == 0 {
		ab = t
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(at+12)))
	A = bu
	goto Z
aa:
	bv = *(*int32)(unsafe.Add(a, _consts[35]))
	if bv == 0 {
		goto ad
	}
	goto ab
r:
	m.StepsLeft = b - 1
	bI = Fn4464(m, c, l)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		P = c
		Q = l
		R = ac
		S = o
		T = p
		U = q
		V = 0
		goto d
	}
	E = bI
	goto s
t:
	if E != 0 {
		g = l
		az = l
		ad = E
		goto w
	}
	goto a
u:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = base.B2i32(ax&8223 == 8194)
	if ax&8223 == 8194 {
		goto a
	}
	ay = bM
	goto v
x:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if bO != 0 {
		goto ae
	}
	aB = ad
af:
	bQ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	H = bQ
	ae = aB
	goto y
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aA <= bP {
		goto a
	}
	aB = aA
	goto af
z:
	af = 1
	m.StepsLeft = b - 1
	bS = Fn9451(m, H, g, af)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == af {
		P = g
		Q = H
		R = ae
		S = o
		T = p
		U = q
		V = af
		goto d
	}
	ag = bS
	goto A
B:
	if ag != 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	u = aC
	I = base.B2i32(aC == 0)
	goto C
D:
	aD = bV
	goto E
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
	aE = u
ah:
	aF = aE
	goto G
ag:
	m.StepsLeft = b - 1
	bX = Fn4031(m, u, g)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		P = g
		Q = u
		R = I
		S = o
		T = p
		U = q
		V = 2
		goto d
	}
	aE = bX
	goto ah
H:
	aG = e + 4
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = b0 + 1
	J = *(*int32)(unsafe.Add(a, uint32(g+56)))
	switch J {
	case 0, 6:
		goto a
	default:
	}
	aH = J + 12
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if b1&4 != 0 {
		goto ai
	}
	aI = aH
aj:
	aJ = J + 4
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto a
	}
	aL = 0
	aM = aI
	aN = aK
	ah = aJ
	goto I
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = b2
	goto aj
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = aQ
	N = base.B2i32(aQ == 0)
	goto L
M:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 3) != 0 {
		goto ak
	}
al:
	b7 = m.G1
	if b7 != 0 {
		goto am
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aS = b8
an:
	O = aS
	goto N
ak:
	m.StepsLeft = b - 1
	Fn4463(m, aj, e)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		P = ai
		Q = K
		R = L
		S = aj
		T = ah
		U = N
		V = 3
		goto d
	}
	goto al
am:
	aS = L
	goto an
O:
	ak = ai + 1
	ca = base.B2i32(uint32(ak) < uint32(O))
	if uint32(ak) < uint32(O) {
		ai = ak
		K = K + 4
		L = O
		aO = ca
		aP = N
		goto J
	}
	goto a
	goto a
}
func Fn4536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bZ, b0, b1, b2, b3, g, b4, b5, b6, b7, b8, b9, ca, c, d int32
	var a0, a1, a2, ar, U, cb, cc, cd, ce, cf, cg, ch, C, ci, a3, i int32
	var as, l, cj, a4, ck, a5, a6, V, a7, a8, a9, ba, W, X, cl, bb int32
	var bc, cm, cn, co, cp, cq, at, cr, cs, e, bd, ct, cu, cv, cw, cx int32
	var cy, cz, r, cA, au, cB, cC, be, bf, av, cD, bg, cE, cF, bh, cG int32
	var cH, s, cI, cJ, bi, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bj, cT int32
	var cU, bk, cV, D, E, cW, cX, cY, cZ, c0, c1, aw, c2, c3, c4, c5 int32
	var c6, bl, c7, c8, c9, da, db, ax, dc, dd, f, bm, de, df, dg, dh int32
	var di, dj, dk, t, dl, ay, dm, dn, bn, bo, az, do, bp, dp, dq, bq int32
	var dr, ds, u, dt, du, br, dv, dw, dx, dy, dz, dA, dB, dC, dD, bs int32
	var dE, dF, bt, dG, F, G, dH, dI, dJ, dK, dL, dM, aA, dN, dO, dP int32
	var bu, dQ, dR, aB, v, dS, aC, Y, dT, dU, Z, dV, H, bv, bw, dW int32
	var w, j, I, dX, dY, bx, aD, by, dZ, aE, J, d0, d1, d2, aF, d3 int32
	var bz, d4, d5, aG, bA, d6, d7, aH, aI, aJ, bB, d8, d9, bC, aK, bD int32
	var bE, bF, bG, aL, ea, eb, K, x, L, ec, aa, ed, ee, ef, eg, eh int32
	var N, ei, ej, ek, el, em, y, ab, bH, bI, bJ, en, eo, ep, eq, er int32
	var es, et, aM, eu, ev, n, bK, O, ac, ad, ew, bL, ex, ey, P, ez int32
	var aN, eA, aO, ae, eB, eC, bM, af, bN, eD, aP, eE, eF, aQ, eG, bO int32
	var bP, bQ, eH, bR, bS, bT, eI, eJ, eK, eL, eM, eN, Q, eO, eP, eQ int32
	var bU, eR, bV, k, eS, ag, ah, ai, aj, ak, al, eT, eU, eV, eW, eX int32
	var eY, h, eZ, e0, e1 int32
	var bW, e2, e3, R, z, e4, o, e5, e6, aR, aS, e7, aT, aU, bX, e8 float64
	var S, A, am, e9, p, fa, fb, aV, aW, fc, aX, aY, bY, fd, T, B float64
	var aZ, an, ao, ap, aq float64
	q = 0
	bW = float64(0)
	bZ = m.G1
	if bZ == 2 {
		goto m
	}
	c = l0
	d = l1
	a0 = q
	a1 = q
	a2 = q
	ar = q
	R = bW
	z = bW
	U = q
n:
	cb = m.G1
	if cb == 2 {
		goto o
	}
	C = q
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	i = a0
	as = a1
	l = a2
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	W = as
	X = ar
t:
	cl = m.G1
	bb = 0
	if base.B2i32(cl == bb)|base.B2i32(C == bb) != 0 {
		goto u
	}
	am = R
v:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(C == 1) != 0 {
		goto w
	}
	aZ = z
x:
	dR = m.G1
	if dR == 0 {
		goto y
	}
	aB = W
	v = X
	an = am
	ao = aZ
i:
	dS = m.G1
	if dS == 0 {
		goto z
	}
	aC = aB
	Y = U
A:
	dT = m.G1
	if dT == 0 {
		goto B
	}
	Z = aC
C:
	dV = m.G1
	if dV == 0 {
		goto D
	}
	w = i
	j = Z
	I = l
E:
	dX = m.G1
	if dX == 0 {
		goto F
	}
	aE = w
	J = I
G:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(C == 2) != 0 {
		goto H
	}
	aF = aE
I:
	d3 = m.G1
	if d3 == 0 {
		goto J
	}
	bG = aF
	aL = J
K:
	ea = m.G1
	if ea == 0 {
		goto L
	}
M:
	K = bG
	x = j
	L = aL
f:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(C == 3) != 0 {
		goto N
	}
	bV = x
O:
	k = bV
a:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 44
	b3 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	e2 = *(*float64)(unsafe.Add(a, uint32(g)+24))
	e3 = *(*float64)(unsafe.Add(a, uint32(g)+32))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = b4
	d = ca
	a0 = b5
	a1 = b6
	a2 = b7
	ar = b8
	R = e2
	z = e3
	U = b9
	goto n
g:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = al
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aj
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = ap
	*(*float64)(unsafe.Add(a, uint32(h)+32)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ak
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 44
	m.StepsLeft = b
	return 0
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	C = ch
	goto p
q:
	a3 = c & 1
	if d&a3 == 0 {
		i = c & 3
		as = base.B2i32(c == 0)
		l = a3
		goto r
	}
	m.StepsLeft = b
	return base.B2i32(c == d)
s:
	if as != 0 {
		goto j
	}
	if i != 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = base.B2i32(a4&31 == 4)
	if a4&31 == 4 {
		a9 = ck
		ba = ar
		goto Q
	}
j:
	a5 = 0
	a6 = base.B2i32(d == a5)
	V = a6 | base.B2i32(d&3 != a5)
	if V != 0 {
		aB = a6
		v = V
		an = R
		ao = z
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	a8 = base.B2i32(a7&31 != 4)
	if a7&31 != 4 {
		aB = a8
		v = V
		an = R
		ao = z
		goto i
	}
	a9 = a8
	ba = V
Q:
	W = a9
	X = ba
	goto t
u:
	bc = 0
	cm = m.G1
	if cm == 2 {
		goto R
	}
	e = c
	bd = bc
	o = float64(0)
S:
	ct = m.G1
	if ct == 2 {
		goto T
	}
	r = bc
U:
	cA = m.G1
	if cA != 0 {
		goto V
	}
	au = base.B2i32(e == 0)
W:
	cB = m.G1
	if cB == 0 {
		goto X
	}
	av = au
Y:
	cD = m.G1
	bg = 0
	if base.B2i32(cD == bg)|base.B2i32(r == bg) != 0 {
		goto Z
	}
aa:
	cF = m.G1
	if cF == 0 {
		goto ab
	}
	bh = av
ac:
	cG = m.G1
	if cG == 0 {
		goto ad
	}
	s = bh
ae:
	cI = m.G1
	if cI == 0 {
		goto af
	}
ag:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(r == 1) != 0 {
		goto ah
	}
	aR = o
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	aS = aR
ak:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(r == 2) != 0 {
		goto al
	}
	aT = aS
am:
	cO = m.G1
	if cO == 0 {
		goto an
	}
	aU = aT
ao:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 3) != 0 {
		goto ap
	}
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	bX = aU
as:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(r == 4) != 0 {
		goto at
	}
	bk = e
au:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c5 = m.G1
	if c5 == 1 {
		ag = i
		ah = W
		ai = l
		aj = X
		ap = R
		aq = z
		ak = U
		al = 0
		goto g
	}
	am = A
	goto v
R:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(at)))
	e4 = *(*float64)(unsafe.Add(a, uint32(at)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(at)+4))
	e = cr
	bd = cs
	o = e4
	goto S
d:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = E
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = e
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = D
	*(*float64)(unsafe.Add(a, uint32(aw)+8)) = S
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 16
	A = float64(0)
	goto b
T:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	r = cz
	goto U
V:
	au = bd
	goto W
X:
	if au == 0 {
		goto aw
	}
ax:
	be = 0
	bf = base.B2i32(e&1 == be)
	if bf == be {
		goto ay
	}
	av = bf
	goto Y
aw:
	cC = base.B2i32(e&3 == 0)
	if e&3 == 0 {
		bh = cC
		goto ac
	}
	goto ax
ay:
	A = base.F64_convert_i32_s(e >> 1)
	goto b
Z:
	m.StepsLeft = b - 1
	Fn5145(m, e, 25187903)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		D = av
		S = o
		E = 0
		goto d
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	s = cH&31 - 4
	goto ae
af:
	switch s {
	case 0:
		goto az
	case 1:
		aU = o
		goto ao
	default:
		bX = o
		goto as
	case 6:
	case 11:
		aS = o
		goto ak
	}
	goto ag
az:
	e5 = *(*float64)(unsafe.Add(a, uint32(e+12)))
	A = e5
	goto b
ah:
	m.StepsLeft = b - 1
	e6 = Fn4280(m, e)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cK = m.G1
	if cK == bi {
		D = s
		S = o
		E = bi
		goto d
	}
	aR = e6
	goto ai
aj:
	A = aR
	goto b
al:
	m.StepsLeft = b - 1
	e7 = Fn7706(m, e)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		D = s
		S = aS
		E = 2
		goto d
	}
	aT = e7
	goto am
an:
	A = aT
	goto b
ap:
	m.StepsLeft = b - 1
	Fn5145(m, e, 25187903)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		D = s
		S = aU
		E = 3
		goto d
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	bj = 4
	m.StepsLeft = b - 1
	cT = Fn7683(m, e, bj, 25187903, 3505)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		D = s
		S = bX
		E = bj
		goto d
	}
	bk = cT
	goto au
av:
	e8 = *(*float64)(unsafe.Add(a, uint32(bk+12)))
	A = e8
	goto b
w:
	bl = 0
	c7 = m.G1
	if c7 == 2 {
		goto aA
	}
	f = d
	bm = bl
	p = float64(0)
aB:
	de = m.G1
	if de == 2 {
		goto aC
	}
	t = bl
aD:
	dl = m.G1
	if dl != 0 {
		goto aE
	}
	ay = base.B2i32(f == 0)
aF:
	dm = m.G1
	if dm == 0 {
		goto aG
	}
	az = ay
aH:
	do = m.G1
	bp = 0
	if base.B2i32(do == bp)|base.B2i32(t == bp) != 0 {
		goto aI
	}
aJ:
	dq = m.G1
	if dq == 0 {
		goto aK
	}
	bq = az
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	u = bq
aN:
	dt = m.G1
	if dt == 0 {
		goto aO
	}
aP:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(t == 1) != 0 {
		goto aQ
	}
	aV = p
aR:
	dw = m.G1
	if dw == 0 {
		goto aS
	}
	aW = aV
aT:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(t == 2) != 0 {
		goto aU
	}
	aX = aW
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	aY = aX
aX:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(t == 3) != 0 {
		goto aY
	}
aZ:
	dC = m.G1
	if dC == 0 {
		goto a0
	}
	bY = aY
a1:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(t == 4) != 0 {
		goto a2
	}
	bt = f
a3:
	dG = m.G1
	if dG == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bu = 1
	dQ = m.G1
	if dQ == bu {
		ag = i
		ah = W
		ai = l
		aj = X
		ap = am
		aq = z
		ak = U
		al = bu
		goto g
	}
	aZ = B
	goto x
aA:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(ax)))
	e9 = *(*float64)(unsafe.Add(a, uint32(ax)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	f = dc
	bm = dd
	p = e9
	goto aB
e:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = G
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = f
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(aA)+8)) = T
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	B = float64(0)
	goto c
aC:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	t = dk
	goto aD
aE:
	ay = bm
	goto aF
aG:
	if ay == 0 {
		goto a5
	}
a6:
	bn = 0
	bo = base.B2i32(f&1 == bn)
	if bo == bn {
		goto a7
	}
	az = bo
	goto aH
a5:
	dn = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		bq = dn
		goto aL
	}
	goto a6
a7:
	B = base.F64_convert_i32_s(f >> 1)
	goto c
aI:
	m.StepsLeft = b - 1
	Fn5145(m, f, 25187903)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		F = az
		T = p
		G = 0
		goto e
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	u = ds&31 - 4
	goto aN
aO:
	switch u {
	case 0:
		goto a8
	case 1:
		aY = p
		goto aX
	default:
		bY = p
		goto a1
	case 6:
	case 11:
		aW = p
		goto aT
	}
	goto aP
a8:
	fa = *(*float64)(unsafe.Add(a, uint32(f+12)))
	B = fa
	goto c
aQ:
	m.StepsLeft = b - 1
	fb = Fn4280(m, f)
	a = m.M
	b = m.StepsLeft
	br = 1
	dv = m.G1
	if dv == br {
		F = u
		T = p
		G = br
		goto e
	}
	aV = fb
	goto aR
aS:
	B = aV
	goto c
aU:
	m.StepsLeft = b - 1
	fc = Fn7706(m, f)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		F = u
		T = aW
		G = 2
		goto e
	}
	aX = fc
	goto aV
aW:
	B = aX
	goto c
aY:
	m.StepsLeft = b - 1
	Fn5145(m, f, 25187903)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		F = u
		T = aY
		G = 3
		goto e
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	bs = 4
	m.StepsLeft = b - 1
	dE = Fn7683(m, f, bs, 25187903, 3505)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = u
		T = bY
		G = bs
		goto e
	}
	bt = dE
	goto a3
a4:
	fd = *(*float64)(unsafe.Add(a, uint32(bt+12)))
	B = fd
	goto c
y:
	m.StepsLeft = b
	return base.F64_eq(am, aZ)
z:
	aC = 6
	Y = base.B2i32(c == d)
	goto A
B:
	if Y != 0 {
		k = aC
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	Z = dU & 32
	goto C
D:
	if Z != 0 {
		K = i
		x = Z
		L = l
		goto f
	}
	H = 0
	if c == H {
		k = H
		goto a
	}
	if i == 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(c+4)))
		dW = *(*int32)(unsafe.Add(a, _consts[4]))
		w = base.B2i32(bw != dW)
		j = H
		I = bw
		goto E
	}
	bv = 0
	if v|base.B2i32(l == bv) == bv {
		K = i
		x = H
		L = l
		goto f
	}
	k = H
	goto a
F:
	if w != 0 {
		bG = w
		aL = I
		goto K
	}
	if v != 0 {
		K = w
		x = j
		L = I
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if dY&31 != 5 {
		K = w
		x = j
		L = I
		goto f
	}
	bx = 12
	aD = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	by = *(*int32)(unsafe.Add(a, uint32(d+bx)))
	dZ = base.B2i32(aD != by)
	if aD != by {
		k = j
		goto a
	}
	aE = dZ
	J = aD
	goto G
H:
	m.StepsLeft = b - 1
	d1 = Fn9681(m, c, d)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		ag = aE
		ah = j
		ai = J
		aj = v
		ap = an
		aq = ao
		ak = Y
		al = 2
		goto g
	}
	aF = d1
	goto I
J:
	if aF == 0 {
		k = j
		goto a
	}
	bz = c + 16
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d4&32 != 0 {
		goto a9
	}
	aG = bz
ba:
	bA = d + 16
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if d6&32 != 0 {
		goto bb
	}
	aH = bA
bc:
	if aH == aG {
		k = 6
		goto a
	}
	if J != 0 {
		goto bd
	}
be:
	bE = 0
bf:
	if bE != 0 {
		goto bg
	}
	bF = 6
bh:
	m.StepsLeft = b
	return bF
a9:
	d5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	aG = d5
	goto ba
bb:
	d7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	aH = d7
	goto bc
bd:
	aI = aG
	aJ = aH
	bB = J
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	bC = d8 - d9
	if bC != 0 {
		bE = bC
		goto bf
	}
	aK = 1
	bD = bB - aK
	if bD != 0 {
		aI = aI + aK
		aJ = aJ + aK
		bB = bD
		goto bi
	}
	goto be
bg:
	bF = 0
	goto bh
L:
	eb = *(*int32)(unsafe.Add(a, _consts[79]))
	if aL == eb {
		k = j
		goto a
	}
	goto M
N:
	aa = 0
	ed = m.G1
	if ed == 2 {
		goto bj
	}
	y = c
	ab = d
	bH = aa
	bI = aa
	bJ = aa
bk:
	en = m.G1
	if en == 2 {
		goto bl
	}
	aM = aa
bm:
	eu = m.G1
	if eu == 0 {
		goto bn
	}
	O = bH
	ac = bI
	ad = bJ
bo:
	ew = m.G1
	bL = 0
	if base.B2i32(ew == bL)|base.B2i32(aM == bL) != 0 {
		goto bp
	}
	P = ac
bq:
	ez = m.G1
	if ez != 0 {
		goto br
	}
	aN = base.B2i32(P == 0)
bs:
	eA = m.G1
	if eA == 0 {
		goto bt
	}
	bN = P
bu:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aM == 1) != 0 {
		goto bv
	}
	aQ = y
bw:
	eG = m.G1
	if eG != 0 {
		goto bx
	}
	if aQ&-3 != 0 {
		goto by
	}
	bO = 0
bz:
	bP = bO
bA:
	bQ = bP
bB:
	eH = m.G1
	if eH == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eR = m.G1
	if eR == 1 {
		ag = K
		ah = x
		ai = L
		aj = v
		ap = an
		aq = ao
		ak = Y
		al = 3
		goto g
	}
	bV = bU
	goto O
bj:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	ej = *(*int32)(unsafe.Add(a, uint32(N)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(N)+12))
	el = *(*int32)(unsafe.Add(a, uint32(N)+16))
	em = *(*int32)(unsafe.Add(a, uint32(N)+4))
	y = ei
	ab = em
	bH = ej
	bI = ek
	bJ = el
	goto bk
l:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = bT
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bR
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = bS
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	bU = 0
	goto k
bl:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aM = et
	goto bm
bn:
	ev = m.G0
	n = ev - 32
	m.G0 = n
	bK = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bK
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 303130
	O = n
	ac = bK
	ad = n + 8
	goto bo
bp:
	m.StepsLeft = b - 1
	ex = Fn10898(m, ac, y, 140, ad)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		bR = ac
		bS = ad
		bT = 0
		goto l
	}
	P = ex
	goto bq
br:
	aN = ad
	goto bs
bt:
	if aN != 0 {
		af = P
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if aO == 0 {
		af = aO
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if eB&15 != 1 {
		af = ae
		goto h
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if eC != 3725 {
		af = ae
		goto h
	}
	if y == ab {
		goto bD
	}
	bM = 0
bE:
	bQ = bM
	goto bB
h:
	*(*int32)(unsafe.Add(a, uint32(O))) = ab
	bN = af
	goto bu
bD:
	bM = 6
	goto bE
bv:
	aP = 1
	m.StepsLeft = b - 1
	eE = Fn10899(m, y, 140, aP, O)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == aP {
		bR = bN
		bS = aN
		bT = aP
		goto l
	}
	aQ = eE
	goto bw
bx:
	bP = aQ
	goto bA
by:
	bO = 6
	goto bz
bC:
	m.G0 = O + 32
	bU = bQ
	goto k
P:
	m.StepsLeft = b
	return k
}
func Fn4702(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bG, bH, bI, bJ, bK, o, bL, bM, bN, bO, bP, bQ, d, c, g int32
	var aI, aJ, aK, bR, bS, bT, bU, bV, bW, bX, f, bY, bZ, aL, b0, ad int32
	var h, p, b1, w, b2, aM, b3, aN, q, b4, b5, b6, b7, b8, H, b9 int32
	var ca, cb, cc, ae, aO, aP, aQ, cd, ce, cf, cg, ch, ci, cj, af, ck int32
	var cl, aR, I, ag, cm, aS, aT, aU, r, s, aV, ah, J, aW, cn, aX int32
	var co, ai, aY, K, x, aj, ak, y, z, al, am, cp, aZ, a0, cq, cr int32
	var L, a1, cs, an, ct, N, O, cu, cv, a2, cw, a3, a4, a5, cx, cy int32
	var cz, cA, cB, cC, P, cD, cE, cF, a6, cG, ao, cH, Q, cI, a7, cJ int32
	var t, a8, cK, cL, a9, cM, ap, cN, aq, cO, e, cP, cQ, cR, cS, cT int32
	var A, cU, cV, cW, cX, cY, ar, as, ba, bb, bc, cZ, c0, c1, c2, c3 int32
	var c4, c5, at, c6, c7, bd, au, av, c8, be, bf, bg, bh, u, aw, ax int32
	var ay, bi, c9, bj, da, az, bk, R, aA, aB, B, aC, db, bl, bm, dc int32
	var dd, S, de, C, df, bn, dg, bo, dh, bp, bq, di, dj, dk, dl, dm int32
	var dn, D, do, dp, dq, br, dr, bs, T, E, ds, bt, dt, aD, U, du int32
	var bu, dv, dw, V, W, dx, dy, dz, X, dA, bv, aE, dB, bw, bx, by int32
	var F, bz, dC, bA, dD, bB, Y, Z, dE, dF, dG, aa, ab, dH, dI, dJ int32
	var bC, bD, aF, dK, dL, ac, dM, dN, dO, dP, aG, dQ, aH, dR, bE, bF int32
	var dS, dT, dU, i, j, k, l, n, dV, dW, dX, dY, dZ, d0, v, d1 int32
	var d2, d3 int32
	_ = dN
	G = 0
	bG = m.G1
	if bG == 2 {
		goto j
	}
	d = l0
	c = l1
	g = l2
	aI = G
	aJ = G
	aK = G
k:
	bR = m.G1
	if bR == 2 {
		goto l
	}
	f = G
m:
	bY = m.G1
	if bY == 0 {
		goto n
	}
	ad = aI
	h = aJ
	p = aK
o:
	b1 = m.G1
	if b1 == 0 {
		goto p
	}
	w = ad
q:
	b2 = m.G1
	if w != 0 {
		goto r
	}
	aM = 1
s:
	if aM != 0 {
		goto t
	}
	Q = w
u:
	cI = m.G1
	a7 = 1
	cJ = m.G1
	if cJ != 0 {
		goto v
	}
	t = base.B2i32(g != a7)
w:
	if t != 0 {
		goto x
	}
	a8 = a7
y:
	if a8 != 0 {
		goto z
	}
	aq = Q
A:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	bs = aq
C:
	T = t
	E = bs
e:
	ds = m.G1
	if ds == 0 {
		goto D
	}
	aD = T
	U = E
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	V = aD
	W = h
G:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	X = V
I:
	dA = m.G1
	if dA == 0 {
		goto J
	}
	bw = X
	bx = U
K:
	by = bw
	F = bx
	bz = W
L:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	Y = by
	Z = bz
N:
	dE = m.G1
	if dE == 0 {
		goto O
	}
	aa = Y
	ab = F
P:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	bC = aa
R:
	bD = bC
	aF = ab
S:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	ac = bD
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	dP = m.G1
	if dP == 0 {
		goto X
	}
	bE = d
	bF = ac
Y:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
b:
	dU = m.G1
	if dU == 0 {
		goto aa
	}
ab:
	m.StepsLeft = b
	return
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 24
	bK = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	bM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = bL
	c = bQ
	g = bM
	aI = bN
	aJ = bO
	aK = bP
	goto k
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = n
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 24
	m.StepsLeft = b
	return
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	f = bX
	goto m
n:
	bZ = m.G0
	aL = bZ - 16
	m.G0 = aL
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	ad = d
	h = base.B2i32(b0&2 == 0)
	p = aL
	goto o
p:
	if h != 0 {
		T = g
		E = ad
		goto e
	}
	w = base.B2i32(g < 2)
	goto q
r:
	aM = b2
	goto s
t:
	b3 = m.G1
	aN = 0
	if base.B2i32(b3 == aN)|base.B2i32(f == aN) != 0 {
		goto ac
	}
	ao = w
ad:
	cH = m.G1
	if cH == 0 {
		T = g
		E = ao
		goto e
	}
	Q = ao
	goto u
ac:
	q = 0
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	ae = d
	aO = q
	aP = q
	aQ = q
af:
	cd = m.G1
	if cd == 2 {
		goto ag
	}
	af = q
ah:
	ck = m.G1
	if ck == 0 {
		goto ai
	}
	r = ae
	s = aO
	aV = q
	ah = aP
	J = aQ
	aW = q
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
	al = r
	am = s
al:
	cp = m.G1
	aZ = 0
	if base.B2i32(cp == aZ)|base.B2i32(af == aZ) != 0 {
		goto am
	}
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	L = al
	a1 = am
ap:
	cs = m.G1
	if cs != 0 {
		goto aq
	}
	an = J + 12
ar:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(af == 1) != 0 {
		goto as
	}
	a2 = L
at:
	cw = m.G1
	if cw == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		i = d
		j = g
		k = w
		l = h
		n = 0
		goto a
	}
	ao = a6
	goto ad
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 16
	b8 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ae = b9
	aO = ca
	aP = cc
	aQ = cb
	goto af
g:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a5
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a3
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = ah
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	a6 = 0
	goto f
ag:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	af = cj
	goto ah
ai:
	cl = m.G0
	aR = 16
	I = cl - aR
	m.G0 = I
	ag = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ae
	cm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	aS = *(*int32)(unsafe.Add(a, uint32(cm+aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = aT & 2147418113
	r = aS
	s = aU
	aV = base.B2i32(aU == 858980353)
	ah = ag
	J = I
	aW = aT
	goto aj
ak:
	if aV != 0 {
		y = r
		z = s
		goto c
	}
	if s == 1145307137 {
		y = r
		z = s
		goto c
	}
	if aW&2 == 0 {
		goto av
	}
	K = r
	x = s
aw:
	if x == 858980353 {
		y = K
		z = x
		goto c
	}
	aj = base.B2i32(x == 1145307137)
	if x == 1145307137 {
		y = K
		z = aj
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(K-4)))
	if ak != 0 {
		L = ak
		a1 = aj
		goto ap
	}
	y = ak
	z = aj
c:
	al = y
	am = z
	goto al
av:
	aX = r
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	ai = co & -4
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aY&2 == 0 {
		aX = ai
		goto ax
	}
	K = ai
	x = aY & 2147418113
	goto aw
am:
	a0 = 0
	m.StepsLeft = b - 1
	Fn10886(m, 25235675, 2, a0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		a3 = al
		a4 = am
		a5 = a0
		goto g
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	an = a1
	goto ar
as:
	N = 1
	O = 0
	m.StepsLeft = b - 1
	cu = Fn11097(m, ah, L, N, an, O, O, O, O, N)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == N {
		a3 = L
		a4 = an
		a5 = N
		goto g
	}
	a2 = cu
	goto at
au:
	m.G0 = J + 16
	a6 = a2
	goto f
v:
	t = g
	goto w
x:
	a8 = cI
	goto y
z:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 1) != 0 {
		goto ay
	}
	ap = Q
az:
	cN = m.G1
	if cN == 0 {
		T = t
		E = ap
		goto e
	}
	aq = ap
	goto A
ay:
	m.StepsLeft = b - 1
	cL = Fn11098(m, d)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cM = m.G1
	if cM == a9 {
		i = d
		j = t
		k = Q
		l = h
		n = a9
		goto a
	}
	ap = cL
	goto az
B:
	e = 0
	cP = m.G1
	if cP == 2 {
		goto aA
	}
	ar = e
	as = e
	ba = e
	bb = e
	bc = e
aB:
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	at = e
aD:
	c6 = m.G1
	if c6 == 0 {
		goto aE
	}
	bh = e
	u = ba
	aw = bb
	ax = e
	ay = bc
	bi = e
aF:
	c9 = m.G1
	if c9 == 0 {
		goto aG
	}
	aC = u
aH:
	db = m.G1
	bl = 0
	if base.B2i32(db == bl)|base.B2i32(at == bl) != 0 {
		goto aI
	}
aJ:
	dd = m.G1
	if dd == 0 {
		goto aK
	}
	S = aC
aL:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(at == 1) != 0 {
		goto aM
	}
	bo = S
aN:
	dh = m.G1
	if dh == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		i = d
		j = t
		k = aq
		l = h
		n = 2
		goto a
	}
	bs = br
	goto C
aA:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ar = cU
	as = cV
	ba = cW
	bb = cY
	bc = cX
	goto aB
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bq
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ar
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aw
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	br = 0
	goto h
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	at = c5
	goto aD
aE:
	c7 = m.G0
	bd = 16
	au = c7 - bd
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	c8 = *(*int32)(unsafe.Add(a, uint32(av+8)))
	be = *(*int32)(unsafe.Add(a, uint32(c8+bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = bf & 2147418113
	bh = base.B2i32(bg == 858980353)
	u = be
	aw = av
	ax = bg
	ay = au
	bi = bf
	goto aF
aG:
	if bh != 0 {
		B = u
		goto d
	}
	if ax == 1145307137 {
		B = u
		goto d
	}
	if bi&2 == 0 {
		goto aP
	}
	R = u
	aA = ax
aQ:
	if aA == 858980353 {
		B = R
		goto d
	}
	if aA == 1145307137 {
		B = R
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(R-4)))
	if aB != 0 {
		S = aB
		goto aL
	}
	B = aB
d:
	aC = B
	goto aH
aP:
	bj = u
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = *(*int32)(unsafe.Add(a, uint32(bj-4)))
	az = da & -4
	bk = *(*int32)(unsafe.Add(a, uint32(az)))
	if bk&2 == 0 {
		bj = az
		goto aR
	}
	R = az
	aA = bk & 2147418113
	goto aQ
aI:
	bm = 0
	m.StepsLeft = b - 1
	Fn10886(m, 25235675, 2, bm)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bp = aC
		bq = bm
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	C = 0
	m.StepsLeft = b - 1
	df = Fn11097(m, aw, S, ar, as, C, C, C, C, C)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dg = m.G1
	if dg == bn {
		bp = S
		bq = bn
		goto i
	}
	bo = df
	goto aN
aO:
	m.G0 = ay + 16
	br = bo
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = E
	bt = c + 4
	dt = *(*int32)(unsafe.Add(a, uint32(bt)))
	aD = base.B2i32(dt != 10)
	U = bt
	goto E
F:
	if aD != 0 {
		dw = *(*int32)(unsafe.Add(a, uint32(c+24)))
		V = p + 12
		W = dw
		goto G
	}
	bu = c + 28
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	by = bu
	F = dv
	bz = h
	goto L
H:
	m.StepsLeft = b - 1
	dy = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, V, U, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		i = d
		j = V
		k = U
		l = W
		n = 3
		goto a
	}
	X = dy
	goto I
J:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c+28))))
	if bv&1 != 0 {
		goto aS
	}
	aE = X
aT:
	dB = base.B2i32(0 <= aE)
	if 0 <= aE {
		goto b
	}
	bw = dB
	bx = bv
	goto K
aS:
	aE = 0 - X
	goto aT
M:
	if F&4 != 0 {
		goto b
	}
	bA = c + 20
	dD = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dD + 1
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	Y = base.B2i32(F&2 == 0)
	Z = bB
	goto N
O:
	if Y != 0 {
		bD = Y
		aF = F
		goto S
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = dG
	ab = dF
	goto P
Q:
	m.StepsLeft = b - 1
	dI = Fn4031(m, aa, ab)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = d
		j = aa
		k = ab
		l = Z
		n = 4
		goto a
	}
	bC = dI
	goto R
T:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = dL
	goto U
V:
	m.StepsLeft = b - 1
	dN = Fn4031(m, ac, d)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = d
		j = ac
		k = aF
		l = Z
		n = 5
		goto a
	}
	goto W
X:
	aG = c + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = dQ + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	dR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if dR != aH {
		goto b
	}
	bE = aH
	bF = aG
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4704(m, c)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		i = bE
		j = bF
		k = aF
		l = Z
		n = 6
		goto a
	}
	goto b
aa:
	m.G0 = p + 16
	goto ab
}
func Fn4797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, a6, a7, a8, a9, x, ba, bb, bc, bd, ax, i, p, q, be, bf int32
	var bg, bh, bi, bj, bk, n, bl, ay, R, bm, S, az, T, aA, bn, y int32
	var bo, U, bp, bq, aB, br, aC, bs, aD, o, z, bt, bu, bv, aE, V int32
	var bw, bx, by, bz, bA, A, bB, bC, bD, bE, j, B, aF, W, bF, bG int32
	var bH, bI, bJ, bK, bL, X, bM, bN, C, bO, aG, bP, bQ, h, bR, Y int32
	var bS, bT, aH, bU, bV, aI, bW, aJ, aK, aL, bX, bY, bZ, b0, b1, b2 int32
	var D, b3, b4, b5, Z, b6, aM, d, b7, aN, c, aa, b8, ab, b9, ca int32
	var aO, E, cb, aP, cc, r, cd, k, ce, cf, aQ, cg, ch, ac, ad, ci int32
	var cj, aR, ck, ae, cl, g, aS, cm, cn, aT, aU, co, cp, af, ag, cq int32
	var ah, cr, cs, ct, cu, cv, F, cw, cx, cy, cz, s, G, ai, aj, cA int32
	var cB, cC, cD, cE, cF, cG, H, cH, aV, cI, cJ, l, cK, I, cL, aW int32
	var aX, ak, cM, cN, aY, cO, al, cP, am, cQ, cR, cS, an, ao, ap, aq int32
	var cT, cU, cV, cW, cX, cY, J, cZ, c0, c1, ar, c2, as, c3, e, f int32
	var c4, c5, c6, c7, c8, c9, K, da, db, dc, dd, L, at, au, av, de int32
	var df, dg, dh, di, dj, dk, dl, aZ, a0, dm, dn, a1, do, dp, dq, dr int32
	var ds, dt, du, N, dv, dw, dx, a2, dy, O, dz, dA, aw, dB, dC, dD int32
	var a3, P, dE, a4, dF, dG, t, u, v, w, dH, dI, dJ, dK, dL, dM int32
	var Q, dN, dO, dP int32
	a5 = m.G1
	if a5 == 2 {
		goto n
	}
	ax = l0
	i = l1
	p = l2
	q = l3
o:
	be = m.G1
	if be == 2 {
		goto p
	}
	n = 0
q:
	bl = m.G1
	if bl == 0 {
		goto r
	}
	o = ax
	z = i
s:
	bt = m.G1
	if bt == 0 {
		goto t
	}
u:
	bv = m.G1
	aE = 0
	if base.B2i32(bv == aE)|base.B2i32(n == aE) != 0 {
		goto v
	}
	aM = z
w:
	d = aM
i:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	c = p
	aa = q
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	ab = aa
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	E = ab
C:
	cb = m.G1
	if cb == 0 {
		goto D
	}
	r = E
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	ad = r
G:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	ae = c
I:
	cl = m.G1
	if cl == 0 {
		P = ae
		goto c
	}
	g = ae
	aS = ad
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	ag = aS
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(n == 2) != 0 {
		goto M
	}
	as = g
N:
	c3 = m.G1
	if c3 == 0 {
		P = as
		goto c
	}
	e = as
	f = ag
a:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	O = e
P:
	dz = m.G1
	if dz == 0 {
		goto Q
	}
	aw = f
R:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
	a3 = O
T:
	P = a3
c:
	dE = m.G1
	a4 = 0
	if base.B2i32(dE == a4)&base.B2i32(a4 <= P) != 0 {
		goto d
	}
U:
	dF = m.G1
	if dF == 0 {
		goto V
	}
d:
	dG = m.G1
	if dG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 16
	a9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ax = ba
	i = bb
	p = bc
	q = bd
	goto o
b:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = w
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = v
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	m.StepsLeft = b
	return 0
p:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	n = bk
	goto q
r:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay&2048 != 0 {
		goto X
	}
	R = 0
	bm = m.G0
	S = bm - 16
	m.G0 = S
	az = *(*int32)(unsafe.Add(a, _consts[34]))
	if az == R {
		goto Y
	}
	y = az
Z:
	if y != 0 {
		goto aa
	}
ab:
	U = y
j:
	m.StepsLeft = b - 1
	bp = Fn5629(m, U)
	a = m.M
	b = m.StepsLeft
	aB = bp
ac:
	m.StepsLeft = b - 1
	Fn5754(m, aB, i)
	a = m.M
	b = m.StepsLeft
	m.G0 = S + 16
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	aC = br
ad:
	if aC&8192 != 0 {
		goto ae
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aD = bs
af:
	o = aD
	z = 2
	goto s
X:
	aC = ay
	goto ad
ag:
	bq = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aB = bq
	goto ac
Y:
	m.StepsLeft = b - 1
	T = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	if T == 0 {
		U = R
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if aA == 0 {
		U = R
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	y = bn
	goto Z
aa:
	bo = *(*int32)(unsafe.Add(a, _consts[35]))
	if bo == 0 {
		goto ag
	}
	goto ab
ae:
	aD = i + 12
	goto af
t:
	switch p {
	case 0:
		d = z
		goto i
	case 1:
		goto ah
	default:
	}
	goto u
ah:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	d = bu
	goto i
v:
	V = 0
	bw = m.G1
	if bw == 2 {
		goto ai
	}
	j = p
	B = q
	aF = V
	W = V
aj:
	bF = m.G1
	if bF == 2 {
		goto ak
	}
	X = V
al:
	bM = m.G1
	if bM == 0 {
		goto am
	}
	C = aF
an:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(X == aG) != 0 {
		goto ao
	}
	h = C
ap:
	bR = m.G1
	if bR != 0 {
		goto aq
	}
	Y = base.B2i32(j <= 0)
ar:
	bS = m.G1
	if bS == 0 {
		goto as
	}
at:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(X == 1) != 0 {
		goto au
	}
av:
	bV = m.G1
	if bV == 0 {
		goto aw
	}
e:
	bW = m.G1
	if bW == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		t = z
		u = p
		v = q
		w = 0
		goto b
	}
	aM = Z
	goto w
ai:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	j = bB
	B = bE
	aF = bC
	W = bD
	goto aj
k:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aL
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aK
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	Z = 0
	goto f
ak:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	X = bL
	goto al
am:
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	C = bN
	goto an
ao:
	m.StepsLeft = b - 1
	bP = Fn4011(m, C, j)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		aJ = C
		aK = W
		aL = 0
		goto k
	}
	h = bP
	goto ap
aq:
	Y = W
	goto ar
as:
	if Y != 0 {
		goto e
	}
	if B == 0 {
		goto e
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4015(m, h, 0, j, B, h)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bU = m.G1
	if bU == aH {
		aJ = h
		aK = Y
		aL = aH
		goto k
	}
	goto av
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(h+12))) = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI&-4161537 | j<<15
	Z = h
	goto f
ax:
	Z = h
	goto f
x:
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	c = aN
	aa = base.B2i32(aN == 10)
	goto y
z:
	if aa != 0 {
		goto U
	}
	ab = base.B2i32(d&c&1 == 0)
	goto A
B:
	if ab != 0 {
		goto l
	}
	ca = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	if ca&1 != 0 {
		goto l
	}
	if c < d {
		goto d
	}
	if d < c {
		goto ay
	}
	aO = 0
az:
	P = aO
	goto c
l:
	E = base.B2i32(d == 0)
	goto C
ay:
	aO = -1
	goto az
D:
	if E != 0 {
		e = c
		f = E
		goto a
	}
	aP = d & 3
	if aP != 0 {
		e = c
		f = aP
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	r = cc&31 - 4
	goto E
F:
	switch r {
	case 0:
		g = c
		aS = r
		goto J
	case 1:
	default:
		e = c
		f = r
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	if k != ce {
		e = c
		f = k
		goto a
	}
	if c == 0 {
		e = c
		f = k
		goto a
	}
	if c&3 != 0 {
		e = c
		f = k
		goto a
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 5 {
		e = c
		f = k
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cg = base.B2i32(aQ != k)
	if aQ != k {
		e = c
		f = cg
		goto a
	}
	ch = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	ac = ch & 4
	if ac != 0 {
		e = c
		f = ac
		goto a
	}
	ad = ac
	goto G
H:
	m.StepsLeft = b - 1
	cj = Fn9682(m, d, c)
	a = m.M
	b = m.StepsLeft
	aR = 1
	ck = m.G1
	if ck == aR {
		t = d
		u = c
		v = ad
		w = aR
		goto b
	}
	ae = cj
	goto I
K:
	cn = base.B2i32(g == 0)
	if g == 0 {
		e = g
		f = cn
		goto a
	}
	aT = g & 3
	if aT != 0 {
		e = g
		f = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	co = base.B2i32(aU&31 != 4)
	if aU&31 != 4 {
		e = g
		f = co
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	af = cp & 2
	if af != 0 {
		e = g
		f = af
		goto a
	}
	ag = af
	goto L
M:
	ah = 0
	cr = m.G1
	if cr == 2 {
		goto aA
	}
	s = d
	G = g
	ai = ah
	aj = ah
aB:
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	H = ah
aD:
	cH = m.G1
	aV = 0
	if base.B2i32(cH == aV)|base.B2i32(H == aV) != 0 {
		goto aE
	}
	l = ai
aF:
	cK = m.G1
	if cK != 0 {
		goto aG
	}
	I = base.B2i32(l == 2)
aH:
	cL = m.G1
	if cL == 0 {
		goto aI
	}
	ak = s
aJ:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(H == 1) != 0 {
		goto aK
	}
	al = ak
aL:
	cP = m.G1
	if cP == 0 {
		goto aM
	}
	am = al
aN:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(H == 2) != 0 {
		goto aO
	}
aP:
	cS = m.G1
	if cS == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c2 = m.G1
	if c2 == 1 {
		t = d
		u = g
		v = ag
		w = 2
		goto b
	}
	as = ar
	goto N
aA:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 16
	cv = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(F)))
	cx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	s = cw
	G = cz
	ai = cx
	aj = cy
	goto aB
h:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = an
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ap
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	ar = 0
	goto g
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	H = cG
	goto aD
aE:
	m.StepsLeft = b - 1
	cI = Fn7467(m, s, G)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		an = s
		ao = ai
		ap = aj
		aq = 0
		goto h
	}
	l = cI
	goto aF
aG:
	I = aj
	goto aH
aI:
	if I != 0 {
		am = s
		goto aN
	}
	aW = 0
	aX = base.B2i32(l&1 == aW)
	if aX != aW {
		ak = aX
		goto aJ
	}
	ar = l >> 1
	goto g
aK:
	m.StepsLeft = b - 1
	cN = Fn7468(m, l)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cO = m.G1
	if cO == aY {
		an = ak
		ao = l
		ap = I
		aq = aY
		goto h
	}
	al = cN
	goto aL
aM:
	ar = al
	goto g
aO:
	m.StepsLeft = b - 1
	Fn4503(m, am, G, 25240455)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		an = am
		ao = l
		ap = I
		aq = 2
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	c5 = m.G1
	if c5 == 2 {
		goto aR
	}
	L = d
	at = 135
	au = 1
	av = o
aS:
	de = m.G1
	df = m.G1
	if df == 2 {
		goto aT
	}
	aZ = 0
aU:
	if base.B2i32(de == 0)|base.B2i32(aZ == 0) != 0 {
		goto aV
	}
	a1 = L
aW:
	do = m.G1
	if do == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dy = m.G1
	if dy == 1 {
		t = d
		u = e
		v = f
		w = 3
		goto b
	}
	O = a2
	goto P
aR:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 16
	c9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	db = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = da
	at = db
	au = dc
	av = dd
	goto aS
aY:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = av
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 16
	a2 = 0
	goto m
aT:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	aZ = dl
	goto aU
aV:
	a0 = 1
	m.StepsLeft = b - 1
	dm = Fn10932(m, L, at, au, av, a0)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == a0 {
		goto aY
	}
	a1 = dm
	goto aW
aX:
	a2 = a1
	goto m
Q:
	dA = *(*int32)(unsafe.Add(a, uint32(o)))
	aw = dA
	goto R
S:
	m.StepsLeft = b - 1
	dC = Fn4236(m, O, d, aw)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		t = d
		u = O
		v = aw
		w = 4
		goto b
	}
	a3 = dC
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	goto d
W:
	m.StepsLeft = b
	return 2
}
func Fn4824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bS, bT, bU, bV, bW, g, bX, bY, bZ, b0, b1, b2, b3, b4, i int32
	var z, aN, Y, aO, Z, A, E, b5, b6, b7, b8, b9, ca, cb, j, cc int32
	var aP, aQ, aa, l, cd, aR, ab, ce, cf, cg, ch, ci, ac, cj, ck, cl int32
	var d, ad, aS, cm, cn, co, cp, cq, cr, cs, aT, ct, cu, aU, n, cv int32
	var aV, aW, cw, cx, f, cy, cz, cA, ae, aX, af, aY, aZ, a0, a1, a2 int32
	var o, a3, a4, a5, a6, cB, cC, cD, cE, cF, cG, ag, cH, cI, cJ, a7 int32
	var cK, c, cL, a8, ah, cM, ai, a9, aj, ba, cN, F, cO, ak, cP, cQ int32
	var bb, cR, bc, cS, bd, cT, e, G, cU, cV, cW, cX, cY, cZ, be, c0 int32
	var c1, H, al, c2, c3, c4, c5, c6, c7, c8, c9, bf, da, db, bg, dc int32
	var dd, de, df, dg, dh, di, bh, dj, dk, dl, bi, bj, dm, p, dn, do int32
	var I, dp, dq, dr, ds, dt, du, bk, dv, dw, J, am, dx, dy, dz, dA int32
	var dB, dC, dD, dE, bl, dF, dG, bm, dH, dI, dJ, dK, dL, dM, dN, bn int32
	var dO, dP, dQ, bo, dR, K, dS, bp, L, N, dT, dU, O, dV, dW, dX int32
	var dY, dZ, d0, bq, d1, d2, P, an, d3, d4, d5, d6, d7, d8, d9, ea int32
	var br, eb, ec, bs, ed, ee, ef, eg, eh, ei, ej, bt, ek, el, em, bu int32
	var en, bv, ao, Q, eo, bw, ap, ep, R, eq, er, es, et, eu, q, ev int32
	var ew, ex, ey, ez, eA, aq, S, ar, B, as, bx, eB, eC, eD, eE, eF int32
	var eG, eH, at, eI, eJ, k, au, T, av, C, eK, by, aw, eL, bz, bA int32
	var eM, eN, ax, eO, bB, ay, az, eP, eQ, bC, eR, bD, eS, bE, bF, bG int32
	var bH, eT, eU, eV, eW, eX, eY, r, eZ, e0, e1, bI, e2, bJ, e3, bK int32
	var aA, e4, aB, bL, aC, bM, e5, U, e6, aD, e7, e8, bN, e9, bO, fa int32
	var aE, bP, fb, aF, aG, aH, fc, fd, aI, fe, ff, fg, fh, fi, fj, V int32
	var fk, fl, fm, fn, aJ, aK, aL, aM, fo, fp, fq, fr, fs, ft, fu, fv int32
	var bQ, bR, fw, fx, fy, fz, fA, fB, fC, fD, fE, W, fF, fG, fH, fI int32
	var fJ, s, t, u, v, w, x, y, fK, fL, fM, fN, fO, fP, h, fQ int32
	var fR, fS int32
	var X int64
	_ = fw
	D = 0
	bS = m.G1
	if bS == 2 {
		goto m
	}
	i = l0
	z = l1
	aN = l2
	Y = l3
	aO = l4
	Z = D
	A = D
	E = D
n:
	b5 = m.G1
	if b5 == 2 {
		goto o
	}
	j = D
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	aa = aN
	l = aO
r:
	cd = m.G1
	aR = 0
	if base.B2i32(cd == aR)|base.B2i32(j == aR) != 0 {
		goto s
	}
	c = aa
t:
	cL = m.G1
	if cL == 0 {
		goto u
	}
	e = Y
	G = Z
v:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	p = E
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	I = G
z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	K = I
B:
	dS = m.G1
	if dS == 0 {
		goto C
	}
	L = K
	N = A
D:
	dT = m.G1
	if dT == 0 {
		goto E
	}
	O = L
F:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 3) != 0 {
		goto G
	}
	bv = N
H:
	ao = O
	Q = bv
I:
	eo = m.G1
	if eo == 0 {
		goto J
	}
	ap = i
K:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	bJ = ap
M:
	e3 = m.G1
	if e3 == 0 {
		goto N
	}
	aF = bJ
	aG = c
	aH = e
O:
	fc = m.G1
	if fc == 0 {
		goto P
	}
	aI = aF
Q:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
b:
	fJ = m.G1
	if fJ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 32
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = bX
	z = b4
	aN = bY
	Y = bZ
	aO = b0
	Z = b1
	A = b2
	E = b3
	goto n
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = y
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = x
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 32
	m.StepsLeft = b
	return 0
o:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	j = cb
	goto p
q:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	aa = aP
	l = aQ
	goto r
s:
	ab = 0
	ce = m.G1
	if ce == 2 {
		goto T
	}
	d = 4
	ad = ab
	aS = ab
U:
	cm = m.G1
	if cm == 2 {
		goto V
	}
	aT = ab
W:
	ct = m.G1
	if ct == 0 {
		goto X
	}
	n = aS
Y:
	cv = m.G1
	aV = 0
	if base.B2i32(cv == aV)|base.B2i32(aT == aV) != 0 {
		goto Z
	}
	f = ad
aa:
	cy = m.G1
	if cy == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cK = m.G1
	if cK == 1 {
		s = i
		t = aa
		u = Y
		v = Z
		w = A
		x = E
		y = 0
		goto a
	}
	c = a7
	goto t
T:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d = cj
	ad = cl
	aS = ck
	goto U
ac:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aW
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = n
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 12
	a7 = 0
	goto c
V:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aT = cs
	goto W
X:
	cu = m.G0
	aU = cu - 16
	m.G0 = aU
	n = aU
	goto Y
Z:
	aW = 0
	m.StepsLeft = b - 1
	cw = Fn4011(m, aW, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ac
	}
	f = cw
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cz&32 != 0 {
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ae = cA
ae:
	if d == 0 {
		goto d
	}
	aX = d & 7
	if aX == 0 {
		goto af
	}
	af = ae
	aY = aX
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
	aZ = af + 4
	a0 = aY - 1
	if a0 != 0 {
		af = aZ
		aY = a0
		goto ag
	}
	a1 = aZ
	a2 = d & -8
ah:
	if uint32(d) < 8 {
		goto d
	}
	o = a1
	a3 = a2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 8589934594
	*(*int64)(unsafe.Add(a, uint32(o))) = X
	*(*int64)(unsafe.Add(a, uint32(o+24))) = X
	*(*int64)(unsafe.Add(a, uint32(o+16))) = X
	a4 = 8
	*(*int64)(unsafe.Add(a, uint32(o+a4))) = X
	a5 = a3 - a4
	if a5 != 0 {
		o = o + 32
		a3 = a5
		goto ai
	}
d:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a6&8192 != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = d
ak:
	m.G0 = n + 16
	a7 = f
	goto c
ad:
	ae = f + 12
	goto ae
af:
	a1 = ae
	a2 = d
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(f))) = a6&-4161537 | d<<15
	goto ak
u:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8&2048 != 0 {
		goto al
	}
	ah = 0
	cM = m.G0
	ai = cM - 16
	m.G0 = ai
	a9 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a9 == ah {
		goto am
	}
	F = a9
an:
	if F != 0 {
		goto ao
	}
ap:
	ak = F
e:
	m.StepsLeft = b - 1
	cP = Fn5629(m, ak)
	a = m.M
	b = m.StepsLeft
	bb = cP
aq:
	m.StepsLeft = b - 1
	Fn5754(m, bb, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = cR
ar:
	if bc&8192 != 0 {
		goto as
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bd = cS
at:
	cT = *(*int32)(unsafe.Add(a, _consts[82]))
	e = bd
	G = cT
	goto v
al:
	bc = a8
	goto ar
au:
	cQ = *(*int32)(unsafe.Add(a, uint32(F+328)))
	bb = cQ
	goto aq
am:
	m.StepsLeft = b - 1
	aj = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	if aj == 0 {
		ak = ah
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if ba == 0 {
		ak = ah
		goto e
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	F = cN
	goto an
ao:
	cO = *(*int32)(unsafe.Add(a, _consts[35]))
	if cO == 0 {
		goto au
	}
	goto ap
as:
	bd = c + 12
	goto at
w:
	cV = m.G1
	if cV == 2 {
		goto av
	}
	H = z
	al = G
aw:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto ax
	}
	bf = 0
ay:
	if base.B2i32(c2 == 0)|base.B2i32(bf == 0) != 0 {
		goto az
	}
	bg = H
aA:
	dc = m.G1
	if dc == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = 1
	dm = m.G1
	if dm == bj {
		s = i
		t = c
		u = e
		v = G
		w = A
		x = E
		y = bj
		goto a
	}
	p = bi
	goto x
av:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(be)))
	c1 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	H = c0
	al = c1
	goto aw
aC:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = H
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = al
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bi = 0
	goto f
ax:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bf = c9
	goto ay
az:
	m.StepsLeft = b - 1
	da = Fn10707(m, H, al, 2)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aC
	}
	bg = da
	goto aA
aB:
	bi = bg
	goto f
y:
	do = *(*int32)(unsafe.Add(a, _consts[83]))
	I = do
	goto z
A:
	dq = m.G1
	if dq == 2 {
		goto aD
	}
	J = z
	am = I
aE:
	dx = m.G1
	dy = m.G1
	if dy == 2 {
		goto aF
	}
	bl = 0
aG:
	if base.B2i32(dx == 0)|base.B2i32(bl == 0) != 0 {
		goto aH
	}
	bm = J
aI:
	dH = m.G1
	if dH == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dR = m.G1
	if dR == 1 {
		s = i
		t = c
		u = e
		v = I
		w = A
		x = p
		y = 2
		goto a
	}
	K = bo
	goto B
aD:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(bk)))
	dw = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	J = dv
	am = dw
	goto aE
aK:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = J
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = am
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	bo = 0
	goto g
aF:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bl = dE
	goto aG
aH:
	m.StepsLeft = b - 1
	dF = Fn10707(m, J, am, 2)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aK
	}
	bm = dF
	goto aI
aJ:
	bo = bm
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	bp = 2
	L = base.B2i32(K != bp)
	N = bp
	goto D
E:
	if L != 0 {
		ao = L
		Q = N
		goto I
	}
	dU = *(*int32)(unsafe.Add(a, _consts[84]))
	O = dU
	goto F
G:
	dW = m.G1
	if dW == 2 {
		goto aL
	}
	P = z
	an = O
aM:
	d3 = m.G1
	d4 = m.G1
	if d4 == 2 {
		goto aN
	}
	br = 0
aO:
	if base.B2i32(d3 == 0)|base.B2i32(br == 0) != 0 {
		goto aP
	}
	bs = P
aQ:
	ed = m.G1
	if ed == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	en = m.G1
	if en == 1 {
		s = i
		t = c
		u = e
		v = O
		w = N
		x = p
		y = 3
		goto a
	}
	bv = bu
	goto H
aL:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	P = d1
	an = d2
	goto aM
aS:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = P
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = an
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	bu = 0
	goto h
aN:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	br = ea
	goto aO
aP:
	m.StepsLeft = b - 1
	eb = Fn10707(m, P, an, 2)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aS
	}
	bs = eb
	goto aQ
aR:
	bu = bs
	goto h
J:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = i
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 2
	bw = e + 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = Q
	ap = bw
	goto K
L:
	R = 0
	eq = m.G1
	if eq == 2 {
		goto aT
	}
	aq = p
	S = 3169
	ar = R
	B = 2358
	as = c
	bx = R
aU:
	eB = m.G1
	if eB == 2 {
		goto aV
	}
	at = R
aW:
	eI = m.G1
	if eI == 0 {
		goto aX
	}
	T = aq
	av = ar
	C = bx
aY:
	eK = m.G1
	if T != 0 {
		goto aZ
	}
	by = 1
a0:
	aw = 0
	eL = m.G1
	if base.B2i32(eL == aw)|base.B2i32(at == aw) != 0 {
		goto a1
	}
	bz = aw
a2:
	if bz != 0 {
		goto a3
	}
	ax = av
a4:
	eO = m.G1
	if eO == 0 {
		goto a5
	}
	ay = T
	az = S
a6:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(at == 1) != 0 {
		goto a7
	}
	bD = B
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e2 = m.G1
	if e2 == 1 {
		s = ap
		t = c
		u = e
		v = ao
		w = Q
		x = p
		y = 4
		goto a
	}
	bJ = bI
	goto M
aT:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 24
	eu = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(q)))
	ew = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(q)+16))
	eA = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aq = ev
	S = ew
	ar = ex
	B = ey
	as = ez
	bx = eA
	goto aU
j:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = bH
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = C
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 24
	bI = 0
	goto i
aV:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	at = eH
	goto aW
aX:
	eJ = m.G0
	k = eJ - 32
	m.G0 = k
	au = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aq
	T = base.B2i32(B == au)
	av = au
	C = k
	goto aY
aZ:
	by = eK
	goto a0
a1:
	bz = by
	goto a2
a3:
	bA = 0
	m.StepsLeft = b - 1
	eM = Fn8111(m, B, as, bA, -1)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		bE = T
		bF = S
		bG = av
		bH = bA
		goto j
	}
	ax = eM
	goto a4
a5:
	bB = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bB
	ay = C + 8
	az = bB
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn11106(m, 5067, ay, ax, az)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eR = m.G1
	if eR == bC {
		bE = ay
		bF = az
		bG = ax
		bH = bC
		goto j
	}
	bD = eQ
	goto a8
a9:
	m.G0 = C + 32
	bI = bD
	goto i
N:
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if bK&2048 != 0 {
		goto ba
	}
	aA = 0
	e4 = m.G0
	aB = e4 - 16
	m.G0 = aB
	bL = *(*int32)(unsafe.Add(a, _consts[34]))
	if bL == aA {
		goto bb
	}
	U = bL
bc:
	if U != 0 {
		goto bd
	}
be:
	aD = U
k:
	m.StepsLeft = b - 1
	e7 = Fn5629(m, aD)
	a = m.M
	b = m.StepsLeft
	bN = e7
bf:
	m.StepsLeft = b - 1
	Fn5754(m, bN, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = aB + 16
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = e9
bg:
	if bO&8192 != 0 {
		goto bh
	}
	fa = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aE = fa
bi:
	bP = aE + 8
	fb = *(*int32)(unsafe.Add(a, uint32(bP)))
	aF = base.B2i32(fb == 2)
	aG = aE
	aH = bP
	goto O
ba:
	bO = bK
	goto bg
bj:
	e8 = *(*int32)(unsafe.Add(a, uint32(U+328)))
	bN = e8
	goto bf
bb:
	m.StepsLeft = b - 1
	aC = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = aC
	if aC == 0 {
		aD = aA
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	if bM == 0 {
		aD = aA
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	U = e5
	goto bc
bd:
	e6 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e6 == 0 {
		goto bj
	}
	goto be
bh:
	aE = c + 12
	goto bi
P:
	if aF != 0 {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	aI = fd
	goto Q
R:
	ff = m.G1
	if ff == 2 {
		goto bk
	}
	aJ = aI
	aK = 136
	aL = 1
	aM = aH
bl:
	fo = m.G1
	fp = m.G1
	if fp == 2 {
		goto bm
	}
	bQ = 0
bn:
	if base.B2i32(fo == 0)|base.B2i32(bQ == 0) != 0 {
		goto bo
	}
bp:
	fy = m.G1
	if fy == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fI = m.G1
	if fI == 1 {
		s = aI
		t = aG
		u = aH
		v = ao
		w = Q
		x = p
		y = 5
		goto a
	}
	goto b
bk:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 16
	fj = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(V)))
	fl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(V)+12))
	aJ = fk
	aK = fl
	aL = fm
	aM = fn
	goto bl
bq:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = 0
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aM
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 16
	goto l
bm:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	bQ = fv
	goto bn
bo:
	bR = 1
	m.StepsLeft = b - 1
	fw = Fn10932(m, aJ, aK, aL, aM, bR)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == bR {
		goto bq
	}
	goto bp
S:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 12
	m.G0 = l + 16
	m.StepsLeft = b
	return 2
}
func Fn4826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bL, bM, bN, bO, bP, i, bQ, bR, bS, bT, bU, bV, bW, j, d int32
	var aJ, G, aK, H, A, bX, bY, bZ, b0, b1, b2, b3, g, b4, aL, aM int32
	var Y, u, b5, aN, Z, b6, b7, b8, b9, ca, aa, cb, cc, cd, e, ab int32
	var aO, ce, cf, cg, ch, ci, cj, ck, aP, cl, cm, aQ, v, cn, aR, aS int32
	var co, cp, f, cq, cr, cs, ac, aT, ad, aU, aV, aW, aX, aY, w, aZ int32
	var a0, a1, a2, ct, cu, cv, cw, cx, cy, ae, cz, cA, cB, a3, cC, c int32
	var cD, cE, a4, cF, cG, a5, af, cH, ag, a6, ah, a7, cI, I, cJ, ai int32
	var cK, cL, a8, cM, a9, cN, ba, cO, h, J, cP, cQ, cR, cS, cT, cU int32
	var bb, cV, cW, K, aj, cX, cY, cZ, c0, c1, c2, c3, c4, bc, c5, c6 int32
	var bd, c7, c8, c9, da, db, dc, dd, be, de, df, dg, bf, dh, x, di int32
	var dj, L, dk, dl, dm, dn, do, dp, bg, dq, dr, N, ak, ds, dt, du int32
	var dv, dw, dx, dy, dz, bh, dA, dB, bi, dC, dD, dE, dF, dG, dH, dI int32
	var bj, dJ, dK, dL, bk, dM, B, dN, dO, C, D, dP, dQ, dR, dS, dT int32
	var dU, bl, dV, dW, O, al, dX, dY, dZ, d0, d1, d2, d3, d4, bm, d5 int32
	var d6, bn, d7, d8, d9, ea, eb, ec, ed, bo, ee, ef, eg, bp, eh, P int32
	var ei, ej, Q, ek, el, em, en, eo, y, ep, eq, er, es, et, eu, am int32
	var R, an, E, ao, bq, ev, ew, ex, ey, ez, eA, eB, ap, eC, eD, k int32
	var aq, S, ar, F, eE, br, as, eF, bs, bt, eG, eH, at, eI, bu, au int32
	var av, eJ, eK, bv, eL, bw, eM, bx, by, bz, bA, eN, eO, eP, eQ, eR int32
	var eS, z, eT, eU, eV, bB, eW, bC, eX, bD, aw, eY, ax, bE, ay, bF int32
	var eZ, T, e0, az, e1, e2, bG, e3, bH, e4, aA, bI, e5, aB, aC, aD int32
	var e6, e7, aE, e8, e9, fa, fb, fc, fd, U, fe, ff, fg, fh, aF, aG int32
	var aH, aI, fi, fj, fk, fl, fm, fn, fo, fp, bJ, bK, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, V, fz, fA, fB, fC, fD, l, n, o, p, q int32
	var r, s, fE, fF, fG, fH, fI, fJ, t, fK, fL, fM int32
	var W int64
	_ = fq
	X = 0
	bL = m.G1
	if bL == 2 {
		goto m
	}
	j = l0
	d = l1
	aJ = l2
	G = l3
	aK = l4
	H = X
	A = X
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	g = X
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	Y = aJ
	u = aK
r:
	b5 = m.G1
	aN = 0
	if base.B2i32(b5 == aN)|base.B2i32(g == aN) != 0 {
		goto s
	}
	c = Y
t:
	cD = m.G1
	if cD == 0 {
		goto u
	}
v:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
	h = G
	J = H
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	x = J
B:
	di = m.G1
	if di == 0 {
		goto C
	}
	L = A
D:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	B = L
F:
	dN = m.G1
	if dN == 0 {
		goto G
	}
	C = j
	D = h
H:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
	P = d
J:
	ei = m.G1
	if ei == 0 {
		goto K
	}
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	bC = C
N:
	eX = m.G1
	if eX == 0 {
		goto O
	}
	aB = bC
	aC = c
	aD = D
P:
	e6 = m.G1
	if e6 == 0 {
		goto Q
	}
	aE = aB
R:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
b:
	fD = m.G1
	if fD == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 28
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = bQ
	d = bW
	aJ = bR
	G = bS
	aK = bT
	H = bU
	A = bV
	goto n
a:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = s
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 28
	m.StepsLeft = b
	return 0
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto p
q:
	aL = m.G0
	aM = aL - 16
	m.G0 = aM
	Y = aL
	u = aM
	goto r
s:
	Z = 0
	b6 = m.G1
	if b6 == 2 {
		goto U
	}
	e = 5
	ab = Z
	aO = Z
V:
	ce = m.G1
	if ce == 2 {
		goto W
	}
	aP = Z
X:
	cl = m.G1
	if cl == 0 {
		goto Y
	}
	v = aO
Z:
	cn = m.G1
	aR = 0
	if base.B2i32(cn == aR)|base.B2i32(aP == aR) != 0 {
		goto aa
	}
	f = ab
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cC = m.G1
	if cC == 1 {
		l = j
		n = d
		o = Y
		p = G
		q = H
		r = A
		s = 0
		goto a
	}
	c = a3
	goto t
U:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	cc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e = cb
	ab = cd
	aO = cc
	goto V
ad:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aS
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = e
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = v
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	a3 = 0
	goto c
W:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aP = ck
	goto X
Y:
	cm = m.G0
	aQ = cm - 16
	m.G0 = aQ
	v = aQ
	goto Z
aa:
	aS = 0
	m.StepsLeft = b - 1
	co = Fn4011(m, aS, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto ad
	}
	f = co
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cr&32 != 0 {
		goto ae
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ac = cs
af:
	if e == 0 {
		goto d
	}
	aT = e & 7
	if aT == 0 {
		goto ag
	}
	ad = ac
	aU = aT
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = 2
	aV = ad + 4
	aW = aU - 1
	if aW != 0 {
		ad = aV
		aU = aW
		goto ah
	}
	aX = aV
	aY = e & -8
ai:
	if uint32(e) < 8 {
		goto d
	}
	w = aX
	aZ = aY
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(w))) = W
	*(*int64)(unsafe.Add(a, uint32(w+24))) = W
	*(*int64)(unsafe.Add(a, uint32(w+16))) = W
	a0 = 8
	*(*int64)(unsafe.Add(a, uint32(w+a0))) = W
	a1 = aZ - a0
	if a1 != 0 {
		w = w + 32
		aZ = a1
		goto aj
	}
d:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = v + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a2&8192 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f+12))) = e
al:
	m.G0 = v + 16
	a3 = f
	goto c
ae:
	ac = f + 12
	goto af
ag:
	aX = ac
	aY = e
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(f))) = a2&-4161537 | e<<15
	goto al
u:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	goto v
w:
	m.StepsLeft = b - 1
	Fn4049(m, c, 4)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cF = m.G1
	if cF == a4 {
		l = j
		n = d
		o = c
		p = G
		q = H
		r = A
		s = a4
		goto a
	}
	goto x
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a5&2048 != 0 {
		goto am
	}
	af = 0
	cH = m.G0
	ag = cH - 16
	m.G0 = ag
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
	if a6 == af {
		goto an
	}
	I = a6
ao:
	if I != 0 {
		goto ap
	}
aq:
	ai = I
e:
	m.StepsLeft = b - 1
	cK = Fn5629(m, ai)
	a = m.M
	b = m.StepsLeft
	a8 = cK
ar:
	m.StepsLeft = b - 1
	Fn5754(m, a8, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ag + 16
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	a9 = cM
as:
	if a9&8192 != 0 {
		goto at
	}
	cN = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ba = cN
au:
	cO = *(*int32)(unsafe.Add(a, _consts[85]))
	h = ba
	J = cO
	goto z
am:
	a9 = a5
	goto as
av:
	cL = *(*int32)(unsafe.Add(a, uint32(I+328)))
	a8 = cL
	goto ar
an:
	m.StepsLeft = b - 1
	ah = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	if ah == 0 {
		ai = af
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if a7 == 0 {
		ai = af
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	I = cI
	goto ao
ap:
	cJ = *(*int32)(unsafe.Add(a, _consts[35]))
	if cJ == 0 {
		goto av
	}
	goto aq
at:
	ba = c + 12
	goto au
A:
	cQ = m.G1
	if cQ == 2 {
		goto aw
	}
	K = d
	aj = J
ax:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto ay
	}
	bc = 0
az:
	if base.B2i32(cX == 0)|base.B2i32(bc == 0) != 0 {
		goto aA
	}
	bd = K
aB:
	c7 = m.G1
	if c7 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dh = m.G1
	if dh == 1 {
		l = j
		n = d
		o = c
		p = h
		q = J
		r = A
		s = 2
		goto a
	}
	x = bf
	goto B
aw:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(bb)))
	cW = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	K = cV
	aj = cW
	goto ax
aD:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = K
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aj
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	bf = 0
	goto f
ay:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bc = c4
	goto az
aA:
	m.StepsLeft = b - 1
	c5 = Fn10707(m, K, aj, 2)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aD
	}
	bd = c5
	goto aB
aC:
	bf = bd
	goto f
C:
	dj = *(*int32)(unsafe.Add(a, _consts[86]))
	L = dj
	goto D
E:
	dl = m.G1
	if dl == 2 {
		goto aE
	}
	N = d
	ak = L
aF:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	bh = 0
aH:
	if base.B2i32(ds == 0)|base.B2i32(bh == 0) != 0 {
		goto aI
	}
	bi = N
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
		l = j
		n = d
		o = c
		p = h
		q = x
		r = L
		s = 3
		goto a
	}
	B = bk
	goto F
aE:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	dr = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	N = dq
	ak = dr
	goto aF
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = N
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ak
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 8
	bk = 0
	goto g
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bh = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	dA = Fn10707(m, N, ak, 2)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bi = dA
	goto aJ
aK:
	bk = bi
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int64)(unsafe.Add(a, uint32(h+4))) = 8589934602
	dO = *(*int32)(unsafe.Add(a, _consts[87]))
	C = h + 16
	D = dO
	goto H
I:
	dQ = m.G1
	if dQ == 2 {
		goto aM
	}
	O = d
	al = D
aN:
	dX = m.G1
	dY = m.G1
	if dY == 2 {
		goto aO
	}
	bm = 0
aP:
	if base.B2i32(dX == 0)|base.B2i32(bm == 0) != 0 {
		goto aQ
	}
	bn = O
aR:
	d7 = m.G1
	if d7 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		l = C
		n = d
		o = c
		p = D
		q = x
		r = B
		s = 4
		goto a
	}
	P = bp
	goto J
aM:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(bl)))
	dW = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	O = dV
	al = dW
	goto aN
aT:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = O
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = al
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bp = 0
	goto h
aO:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bm = d4
	goto aP
aQ:
	m.StepsLeft = b - 1
	d5 = Fn10707(m, O, al, 2)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aT
	}
	bn = d5
	goto aR
aS:
	bp = bn
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(C))) = base.B2i32(P&-3 != 0)
	goto L
M:
	Q = 0
	ek = m.G1
	if ek == 2 {
		goto aU
	}
	am = x
	R = 3169
	an = Q
	E = 2360
	ao = c
	bq = Q
aV:
	ev = m.G1
	if ev == 2 {
		goto aW
	}
	ap = Q
aX:
	eC = m.G1
	if eC == 0 {
		goto aY
	}
	S = am
	ar = an
	F = bq
aZ:
	eE = m.G1
	if S != 0 {
		goto a0
	}
	br = 1
a1:
	as = 0
	eF = m.G1
	if base.B2i32(eF == as)|base.B2i32(ap == as) != 0 {
		goto a2
	}
	bs = as
a3:
	if bs != 0 {
		goto a4
	}
	at = ar
a5:
	eI = m.G1
	if eI == 0 {
		goto a6
	}
	au = S
	av = R
a7:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(ap == 1) != 0 {
		goto a8
	}
	bw = E
a9:
	eM = m.G1
	if eM == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eW = m.G1
	if eW == 1 {
		l = C
		n = P
		o = c
		p = D
		q = x
		r = B
		s = 5
		goto a
	}
	bC = bB
	goto N
aU:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 24
	eo = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	eq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(y)+8))
	es = *(*int32)(unsafe.Add(a, uint32(y)+12))
	et = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eu = *(*int32)(unsafe.Add(a, uint32(y)+20))
	am = ep
	R = eq
	an = er
	E = es
	ao = et
	bq = eu
	goto aV
j:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bA
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = F
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 24
	bB = 0
	goto i
aW:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	ap = eB
	goto aX
aY:
	eD = m.G0
	k = eD - 32
	m.G0 = k
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	S = base.B2i32(E == aq)
	ar = aq
	F = k
	goto aZ
a0:
	br = eE
	goto a1
a2:
	bs = br
	goto a3
a4:
	bt = 0
	m.StepsLeft = b - 1
	eG = Fn8111(m, E, ao, bt, -1)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bx = S
		by = R
		bz = ar
		bA = bt
		goto j
	}
	at = eG
	goto a5
a6:
	bu = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bu
	au = F + 8
	av = bu
	goto a7
a8:
	m.StepsLeft = b - 1
	eK = Fn11106(m, 5067, au, at, av)
	a = m.M
	b = m.StepsLeft
	bv = 1
	eL = m.G1
	if eL == bv {
		bx = au
		by = av
		bz = at
		bA = bv
		goto j
	}
	bw = eK
	goto a9
ba:
	m.G0 = F + 32
	bB = bw
	goto i
O:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&2048 != 0 {
		goto bb
	}
	aw = 0
	eY = m.G0
	ax = eY - 16
	m.G0 = ax
	bE = *(*int32)(unsafe.Add(a, _consts[34]))
	if bE == aw {
		goto bc
	}
	T = bE
bd:
	if T != 0 {
		goto be
	}
bf:
	az = T
k:
	m.StepsLeft = b - 1
	e1 = Fn5629(m, az)
	a = m.M
	b = m.StepsLeft
	bG = e1
bg:
	m.StepsLeft = b - 1
	Fn5754(m, bG, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + 16
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = e3
bh:
	if bH&8192 != 0 {
		goto bi
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = e4
bj:
	bI = aA + 8
	e5 = *(*int32)(unsafe.Add(a, uint32(bI)))
	aB = base.B2i32(e5 == 2)
	aC = aA
	aD = bI
	goto P
bb:
	bH = bD
	goto bh
bk:
	e2 = *(*int32)(unsafe.Add(a, uint32(T+328)))
	bG = e2
	goto bg
bc:
	m.StepsLeft = b - 1
	ay = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = ay
	if ay == 0 {
		az = aw
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if bF == 0 {
		az = aw
		goto k
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	T = eZ
	goto bd
be:
	e0 = *(*int32)(unsafe.Add(a, _consts[35]))
	if e0 == 0 {
		goto bk
	}
	goto bf
bi:
	aA = c + 12
	goto bj
Q:
	if aB != 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	aE = e7
	goto R
S:
	e9 = m.G1
	if e9 == 2 {
		goto bl
	}
	aF = aE
	aG = 136
	aH = 1
	aI = aD
bm:
	fi = m.G1
	fj = m.G1
	if fj == 2 {
		goto bn
	}
	bJ = 0
bo:
	if base.B2i32(fi == 0)|base.B2i32(bJ == 0) != 0 {
		goto bp
	}
bq:
	fs = m.G1
	if fs == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fC = m.G1
	if fC == 1 {
		l = aE
		n = P
		o = aC
		p = aD
		q = x
		r = B
		s = 6
		goto a
	}
	goto b
bl:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 16
	fd = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(U)))
	ff = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aF = fe
	aG = ff
	aH = fg
	aI = fh
	goto bm
br:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aI
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	goto l
bn:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bJ = fp
	goto bo
bp:
	bK = 1
	m.StepsLeft = b - 1
	fq = Fn10932(m, aF, aG, aH, aI, bK)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == bK {
		goto br
	}
	goto bq
T:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	m.G0 = u + 16
	m.StepsLeft = b
	return 2
}
func Fn5012(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, bi, bj, c int32
	var aw, T, U, G, H, V, I, bk, bl, bm, bn, bo, bp, bq, i, br int32
	var bs, J, bt, ax, W, bu, bv, bw, bx, by, w, bz, bA, bB, bC, bD int32
	var X, Y, K, ay, az, bE, bF, bG, bH, bI, bJ, bK, aA, bL, bM, Z int32
	var aB, bN, bO, bP, aa, ab, bQ, aC, bR, bS, aD, bT, bU, bV, bW, bX int32
	var bY, bZ, x, b0, b1, b2, aE, b3, j, b4, aF, b5, aG, b6, ac, ad int32
	var ae, f, b7, b8, aH, b9, g, ca, aI, aJ, aK, k, aL, y, L, aM int32
	var cb, aN, cc, cd, aO, ce, cf, N, z, A, B, cg, ch, ci, O, cj int32
	var aP, aQ, ck, cl, cm, aR, af, aS, cn, co, cp, P, C, D, cq, ag int32
	var cr, cs, ct, cu, cv, E, cw, cx, cy, cz, cA, ah, ai, Q, aT, aU int32
	var cB, cC, cD, cE, cF, cG, cH, aV, cI, cJ, aj, aW, cK, cL, cM, ak int32
	var al, cN, aX, cO, cP, aY, cQ, cR, cS, cT, cU, cV, cW, F, cX, cY int32
	var cZ, aZ, c0, l, c1, am, c2, a0, c3, a1, an, ao, c4, a2, c5, c6 int32
	var R, c7, c8, ap, c9, a3, da, db, dc, dd, de, aq, df, dg, dh, S int32
	var ar, as, di, dj, dk, dl, dm, dn, do, at, dp, a4, dq, dr, ds, a5 int32
	var dt, du, a6, dv, dw, dx, dy, dz, dA, au, dB, dC, dD, dE, av, dF int32
	var n, o, p, q, r, s, t, u, v, dG, dH, dI, dJ, dK, dL, h int32
	var dM, dN, dO int32
	_ = ds
	d = 0
	a7 = m.G1
	if a7 == 2 {
		goto g
	}
	c = l0
	aw = d
	T = d
	U = d
	G = d
	H = d
	V = d
	I = d
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	i = d
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	J = aw
l:
	bt = m.G1
	ax = 0
	if base.B2i32(bt == ax)|base.B2i32(i == ax) != 0 {
		goto m
	}
	j = T
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	ad = J
	ae = U
	f = V
p:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	g = G
r:
	ca = m.G1
	if ca == 0 {
		goto s
	}
	aJ = j
	aK = ae
	k = I
t:
	aL = ad
	y = aJ
	L = aK
	aM = H
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto v
	}
	N = aL
	z = y
	A = L
	B = aM
w:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	O = N
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	aQ = O
A:
	ck = m.G1
	if ck == 0 {
		goto B
	}
	P = c
	C = aQ
	D = B
C:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	l = z
E:
	c1 = m.G1
	if c1 == 0 {
		goto F
	}
	an = P
	ao = A
G:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	R = g
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ap = an
K:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	av = R
b:
	dF = m.G1
	if dF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 32
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bc
	aw = bj
	T = bd
	U = be
	G = bg
	H = bf
	V = bh
	I = bi
	goto h
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = v
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 32
	m.StepsLeft = b
	return 0
i:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	i = bq
	goto j
k:
	bs = *(*int32)(unsafe.Add(a, _consts[88]))
	J = bs
	goto l
m:
	W = 0
	bu = m.G1
	if bu == 2 {
		goto O
	}
	X = J
	Y = 8
	K = 27752276
	ay = W
	az = W
P:
	bE = m.G1
	if bE == 2 {
		goto Q
	}
	aA = W
R:
	bL = m.G1
	if bL == 0 {
		goto S
	}
	aa = ay
	ab = az
T:
	bQ = m.G1
	aC = 0
	if base.B2i32(bQ == aC)|base.B2i32(aA == aC) != 0 {
		goto U
	}
	aD = K
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b3 = m.G1
	if b3 == 1 {
		n = c
		o = J
		p = T
		q = U
		r = G
		s = H
		t = V
		u = I
		v = 0
		goto a
	}
	j = aE
	goto n
O:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+16))
	X = bz
	Y = bA
	K = bB
	ay = bD
	az = bC
	goto P
X:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aa
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aE = 0
	goto c
Q:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aA = bK
	goto R
S:
	bM = m.G0
	Z = bM - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	aB = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aB
	bN = *(*int32)(unsafe.Add(a, uint32(aB+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+328)))
	aa = bP
	ab = Z
	goto T
U:
	m.StepsLeft = b - 1
	bR = Fn5660(m, aa, X, Y, K)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto X
	}
	aD = bR
	goto V
W:
	m.G0 = ab + 16
	aE = aD
	goto c
o:
	aF = j + 20
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	aG = b5 & 1
	if aG == 0 {
		goto Y
	}
	ac = aF
Z:
	*(*int64)(unsafe.Add(a, uint32(ac))) = -4294967286
	ad = aG
	ae = ac
	f = c + 12
	goto p
Y:
	b6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ac = b6
	goto Z
q:
	m.StepsLeft = b - 1
	b8 = Fn4982(m, j, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b9 = m.G1
	if b9 == aH {
		n = c
		o = ad
		p = j
		q = ae
		r = G
		s = H
		t = f
		u = I
		v = aH
		goto a
	}
	g = b8
	goto r
s:
	aI = 0
	aJ = aI
	aK = aI
	k = c + 20
	goto t
v:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&8192 == 0 {
		goto aa
	}
	if uint32(int32(uint32(aN)>>15)&127) <= uint32(y) {
		av = g
		goto b
	}
	aO = f
ab:
	ce = *(*int32)(unsafe.Add(a, _consts[89]))
	cf = *(*int32)(unsafe.Add(a, uint32(aO+L)))
	N = cf
	z = y + 1
	A = L + 4
	B = ce
	goto w
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if cc <= y {
		av = g
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = cd
	goto ab
x:
	m.StepsLeft = b - 1
	ch = Fn7659(m, N, B)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		n = c
		o = N
		p = z
		q = A
		r = g
		s = B
		t = f
		u = k
		v = 2
		goto a
	}
	O = ch
	goto y
z:
	aP = base.B2i32(O&-3 == 0)
	if O&-3 == 0 {
		aL = aP
		y = z
		L = A
		aM = B
		goto u
	}
	aQ = aP
	goto A
B:
	cl = *(*int32)(unsafe.Add(a, _consts[90]))
	cm = m.G0
	aR = 16
	af = cm - aR
	m.G0 = af
	m.StepsLeft = b - 1
	aS = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aS
	cn = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	co = Fn10845(m, cn)
	a = m.M
	b = m.StepsLeft
	m.G0 = af + aR
	cp = *(*int32)(unsafe.Add(a, _consts[89]))
	P = cp
	C = cl
	D = co
	goto C
D:
	ag = 0
	cr = m.G1
	if cr == 2 {
		goto ac
	}
	ah = P
	ai = 48
	Q = 27751536
	aT = ag
	aU = ag
ad:
	cB = m.G1
	if cB == 2 {
		goto ae
	}
	aV = ag
af:
	cI = m.G1
	if cI == 0 {
		goto ag
	}
	ak = aT
	al = aU
ah:
	cN = m.G1
	aX = 0
	if base.B2i32(cN == aX)|base.B2i32(aV == aX) != 0 {
		goto ai
	}
	aY = Q
aj:
	cQ = m.G1
	if cQ == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c0 = m.G1
	if c0 == 1 {
		n = P
		o = C
		p = z
		q = A
		r = g
		s = D
		t = f
		u = k
		v = 3
		goto a
	}
	l = aZ
	goto E
ac:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(E)))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ah = cw
	ai = cx
	Q = cy
	aT = cA
	aU = cz
	goto ad
al:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ak
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	aZ = 0
	goto d
ae:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aV = cH
	goto af
ag:
	cJ = m.G0
	aj = cJ - 16
	m.G0 = aj
	m.StepsLeft = b - 1
	aW = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aW
	cK = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL+328)))
	ak = cM
	al = aj
	goto ah
ai:
	m.StepsLeft = b - 1
	cO = Fn5660(m, ak, ah, ai, Q)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto al
	}
	aY = cO
	goto aj
ak:
	m.G0 = al + 16
	aZ = aY
	goto d
F:
	am = l + 20
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	a0 = c2 & 1
	if a0 != 0 {
		goto am
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	a1 = c3
an:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 10
	an = a0
	ao = am
	goto G
am:
	a1 = am
	goto an
H:
	a2 = 0
	m.StepsLeft = b - 1
	c5 = Fn4919(m, l, g, C, a2, a2, 2478, 2, D)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		n = an
		o = C
		p = l
		q = ao
		r = g
		s = D
		t = f
		u = k
		v = 4
		goto a
	}
	R = c5
	goto I
J:
	c8 = *(*int32)(unsafe.Add(a, _consts[91]))
	ap = c8
	goto K
L:
	a3 = 0
	da = m.G1
	if da == 2 {
		goto ao
	}
	S = R
	ar = ap
	as = a3
ap:
	di = m.G1
	if di == 2 {
		goto aq
	}
	at = a3
ar:
	dp = m.G1
	a4 = 0
	if base.B2i32(dp == a4)|base.B2i32(at == a4) != 0 {
		goto as
	}
at:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(at == 1) != 0 {
		goto au
	}
av:
	du = m.G1
	if du == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dE = m.G1
	if dE == 1 {
		n = ap
		o = C
		p = l
		q = ao
		r = R
		s = D
		t = f
		u = k
		v = 5
		goto a
	}
	goto M
ao:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aq)))
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	S = df
	ar = dg
	as = dh
	goto ap
f:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a6
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(au))) = S
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = as
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto e
aq:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	at = do
	goto ar
as:
	m.StepsLeft = b - 1
	Fn10723(m, S)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a6 = 0
		goto f
	}
	goto at
au:
	m.StepsLeft = b - 1
	ds = Fn10727(m, S, ar, as)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dt = m.G1
	if dt == a5 {
		a6 = a5
		goto f
	}
	goto av
N:
	m.StepsLeft = b
	return av
}
func Fn5031(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, y, z, A, B, C, D, E, r, F, G, H, I, J, K, L int32
	var c, N, t, O, P, g, Q, R, S, u, T, h, U, V, W, X int32
	var i, Y, Z, aa, ab, j, ac, ad, ae, af, k, ag, ah, ai, aj, l int32
	var ak, al, v, am, an, n, ao, ap, aq, ar, o, as, at, au, av, p int32
	var aw, ax, ay, az, q, aA, aB, aC, aD, f, aE, aF, w, aG, aH, d int32
	var e, aI, aJ, aK, aL, aM, x, aN, aO, aP, aQ, aR int32
	s = 0
	y = m.G1
	if y == 2 {
		goto c
	}
	r = s
d:
	F = m.G1
	if F == 2 {
		goto e
	}
	c = s
f:
	N = m.G1
	t = 0
	if base.B2i32(N == t)|base.B2i32(c == t) != 0 {
		goto g
	}
	g = r
h:
	Q = m.G1
	if Q == 0 {
		goto i
	}
j:
	R = m.G1
	if base.B2i32(R == 0)|base.B2i32(c == 1) != 0 {
		goto k
	}
	h = g
l:
	U = m.G1
	if U == 0 {
		goto m
	}
n:
	V = m.G1
	if base.B2i32(V == 0)|base.B2i32(c == 2) != 0 {
		goto o
	}
	i = h
p:
	Y = m.G1
	if Y == 0 {
		goto q
	}
r:
	Z = m.G1
	if base.B2i32(Z == 0)|base.B2i32(c == 3) != 0 {
		goto s
	}
	j = i
t:
	ac = m.G1
	if ac == 0 {
		goto u
	}
v:
	ad = m.G1
	if base.B2i32(ad == 0)|base.B2i32(c == 4) != 0 {
		goto w
	}
	k = j
x:
	ag = m.G1
	if ag == 0 {
		goto y
	}
z:
	ah = m.G1
	if base.B2i32(ah == 0)|base.B2i32(c == 5) != 0 {
		goto A
	}
	l = k
B:
	ak = m.G1
	if ak == 0 {
		goto C
	}
D:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(c == 6) != 0 {
		goto E
	}
	n = l
F:
	ao = m.G1
	if ao == 0 {
		goto G
	}
H:
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(c == 7) != 0 {
		goto I
	}
	o = n
J:
	as = m.G1
	if as == 0 {
		goto K
	}
L:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(c == 8) != 0 {
		goto M
	}
	p = o
N:
	aw = m.G1
	if aw == 0 {
		goto O
	}
P:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(c == 9) != 0 {
		goto Q
	}
	q = p
R:
	aA = m.G1
	if aA == 0 {
		goto S
	}
T:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(c == 10) != 0 {
		goto U
	}
	f = q
V:
	aE = m.G1
	if aE == 0 {
		goto W
	}
X:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(c == 11) != 0 {
		goto Y
	}
b:
	m.StepsLeft = b
	return
c:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 4
	C = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	r = E
	goto d
a:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	x = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + x
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = d
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + x
	m.StepsLeft = b
	return
e:
	G = m.G2
	H = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(G))) = I - 4
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	c = L
	goto f
g:
	m.StepsLeft = b - 1
	O = Fn10011(m, 25283054, 6)
	a = m.M
	b = m.StepsLeft
	P = m.G1
	if P == 1 {
		d = r
		e = 0
		goto a
	}
	g = O
	goto h
i:
	*(*int32)(unsafe.Add(a, _consts[92])) = g
	goto j
k:
	m.StepsLeft = b - 1
	S = Fn10011(m, 25174390, 4)
	a = m.M
	b = m.StepsLeft
	u = 1
	T = m.G1
	if T == u {
		d = g
		e = u
		goto a
	}
	h = S
	goto l
m:
	*(*int32)(unsafe.Add(a, _consts[93])) = h
	goto n
o:
	m.StepsLeft = b - 1
	W = Fn10011(m, 25182816, 6)
	a = m.M
	b = m.StepsLeft
	X = m.G1
	if X == 1 {
		d = h
		e = 2
		goto a
	}
	i = W
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[94])) = i
	goto r
s:
	m.StepsLeft = b - 1
	aa = Fn10011(m, 25215329, 8)
	a = m.M
	b = m.StepsLeft
	ab = m.G1
	if ab == 1 {
		d = i
		e = 3
		goto a
	}
	j = aa
	goto t
u:
	*(*int32)(unsafe.Add(a, _consts[95])) = j
	goto v
w:
	m.StepsLeft = b - 1
	ae = Fn10011(m, 25190107, 9)
	a = m.M
	b = m.StepsLeft
	af = m.G1
	if af == 1 {
		d = j
		e = 4
		goto a
	}
	k = ae
	goto x
y:
	*(*int32)(unsafe.Add(a, _consts[96])) = k
	goto z
A:
	m.StepsLeft = b - 1
	ai = Fn10011(m, 25226949, 4)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		d = k
		e = 5
		goto a
	}
	l = ai
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[97])) = l
	goto D
E:
	v = 6
	m.StepsLeft = b - 1
	am = Fn10011(m, 25282705, v)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		d = l
		e = v
		goto a
	}
	n = am
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[91])) = n
	goto H
I:
	m.StepsLeft = b - 1
	aq = Fn10011(m, 25279292, 5)
	a = m.M
	b = m.StepsLeft
	ar = m.G1
	if ar == 1 {
		d = n
		e = 7
		goto a
	}
	o = aq
	goto J
K:
	*(*int32)(unsafe.Add(a, _consts[98])) = o
	goto L
M:
	m.StepsLeft = b - 1
	au = Fn10011(m, 25237391, 7)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		d = o
		e = 8
		goto a
	}
	p = au
	goto N
O:
	*(*int32)(unsafe.Add(a, _consts[99])) = p
	goto P
Q:
	m.StepsLeft = b - 1
	ay = Fn10011(m, 25166979, 10)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		d = p
		e = 9
		goto a
	}
	q = ay
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[90])) = 811278
	*(*int32)(unsafe.Add(a, _consts[100])) = q
	goto T
U:
	m.StepsLeft = b - 1
	aC = Fn10011(m, 25284181, 5)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		d = q
		e = 10
		goto a
	}
	f = aC
	goto V
W:
	if f&1 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	aF = Fn10019(m, f)
	a = m.M
	b = m.StepsLeft
	w = aF
aa:
	*(*int32)(unsafe.Add(a, _consts[101])) = w
	goto X
Z:
	w = f<<8 | 14
	goto aa
Y:
	m.StepsLeft = b - 1
	Fn4927(m)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		d = f
		e = 11
		goto a
	}
	goto b
	goto b
}
func Fn5042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, a7, a8, a9, ba, bb, d, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, l, aq, N, Y, ar, as, at, au, av, aw, ax, bn, bo, bp int32
	var bq, br, bs, bt, n, bu, u, Z, o, v, c, ay, az, j, k, bv int32
	var aA, aa, p, bw, aB, bx, by, aC, aD, aE, w, O, P, bz, aF, bA int32
	var bB, bC, bD, bE, Q, bF, bG, bH, bI, R, ab, ac, ad, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, aG, aH, bR, bS, aI, bT, bU, bV, bW, bX, bY int32
	var bZ, S, b0, b1, b2, aJ, b3, ae, b4, f, g, T, q, b5, h, b6 int32
	var aK, aL, r, af, U, s, b7, V, ag, ah, b8, aM, b9, ca, aN, cb int32
	var aO, aP, cc, aQ, cd, ce, x, W, cf, cg, ch, X, ci, aR, aS, ai int32
	var aj, ak, al, am, an, ao, cj, ck, cl, y, z, A, t, B, C, D int32
	var cm, cn, co, aT, aU, aV, aW, aX, aY, aZ, cp, a0, cq, cr, cs, ct int32
	var cu, cv, cw, a1, cx, cy, cz, cA, cB, cC, cD, a2, cE, cF, a3, a4 int32
	var ap, cG, a5, cH, cI, cJ, cK, cL, cM, cN, a6, cO, cP, cQ, cR, cS int32
	var cT, cU, E, F, G, H, I, J, K, L, cV, cW, cX, cY, cZ, c0 int32
	var e, c1, c2, c3 int32
	i = 0
	a7 = m.G1
	if a7 == 2 {
		goto e
	}
	l = l0
	aq = l1
	N = l2
	Y = l3
	ar = l4
	as = i
	at = i
	au = i
	av = i
	aw = i
	ax = i
f:
	bn = m.G1
	if bn == 2 {
		goto g
	}
	n = i
h:
	bu = m.G1
	if bu == 0 {
		goto i
	}
	u = au
	Z = aw
j:
	o = aq
	v = N
	c = ar
	ay = as
	az = at
	j = av
	k = ax
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = m.G1
	if bv == 0 {
		goto l
	}
	aa = ay
	p = az
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	w = v
	O = aa
	P = p
o:
	bz = m.G1
	aF = 0
	if base.B2i32(bz == aF)|base.B2i32(n == aF) != 0 {
		goto p
	}
	ae = o
q:
	b4 = m.G1
	if b4 == 0 {
		ai = ae
		aj = w
		ak = c
		al = O
		am = P
		an = j
		ao = k
		goto r
	}
	f = ae
	g = w
	T = O
	q = P
c:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	r = T
	af = q
	U = j
	s = k
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	ah = af
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	ca = m.G1
	if ca == 0 {
		goto y
	}
	aN = ah
z:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	x = aN
	W = U
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
	X = r
D:
	ci = m.G1
	if ci == 0 {
		goto E
	}
	aS = c
F:
	ai = f
	aj = g
	ak = aS
	al = X
	am = x
	an = W
	ao = s
r:
	cj = m.G1
	if cj == 0 {
		goto G
	}
	y = ai
	z = aj
	A = ak
	t = al
	B = am
	C = an
	D = ao
b:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	co = m.G1
	if co == 0 {
		goto J
	}
	aT = y
	aU = z
	aV = A
	aW = t
	aX = B
	aY = C
	aZ = D
K:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
M:
	cU = m.G1
	if cU == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 44
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = bc
	aq = bm
	N = bd
	Y = be
	ar = bf
	as = bg
	at = bh
	au = bi
	av = bj
	aw = bk
	ax = bl
	goto f
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = L
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = K
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 44
	m.StepsLeft = b
	return 0
g:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	n = bt
	goto h
i:
	u = N + 12
	Z = N + 20
	goto j
l:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = aA & 8192
	p = aA
	goto m
n:
	if aa == 0 {
		goto O
	}
	aC = base.B2i32(c < int32(uint32(p)>>15)&127)
	if c < int32(uint32(p)>>15)&127 {
		f = o
		g = v
		T = u
		q = aC
		goto c
	}
	aD = u
	aE = aC
P:
	w = l + 8
	O = aD
	P = aE
	goto o
O:
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = base.B2i32(aB <= c)
	if aB <= c {
		aD = bx
		aE = p
		goto P
	}
	by = *(*int32)(unsafe.Add(a, uint32(Z)))
	f = o
	g = v
	T = by
	q = p
	goto c
p:
	bA = m.G1
	if bA == 2 {
		goto Q
	}
	R = o
	ab = 136
	ac = 1
	ad = w
R:
	bJ = m.G1
	bK = m.G1
	if bK == 2 {
		goto S
	}
	aG = 0
T:
	if base.B2i32(bJ == 0)|base.B2i32(aG == 0) != 0 {
		goto U
	}
	aI = R
V:
	bT = m.G1
	if bT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G1
	if b3 == 1 {
		E = o
		F = w
		G = c
		H = O
		I = P
		J = j
		K = k
		L = 0
		goto a
	}
	ae = aJ
	goto q
Q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 16
	bE = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = bF
	ab = bG
	ac = bH
	ad = bI
	goto R
X:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ad
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aJ = 0
	goto d
S:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aG = bQ
	goto T
U:
	aH = 1
	m.StepsLeft = b - 1
	bR = Fn10932(m, R, ab, ac, ad, aH)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aH {
		goto X
	}
	aI = bR
	goto V
W:
	aJ = aI
	goto d
s:
	h = *(*int32)(unsafe.Add(a, uint32(T+c<<2)))
	if h == 0 {
		y = f
		z = g
		A = c
		t = h
		B = q
		C = j
		D = k
		goto b
	}
	if h&3 != 0 {
		y = f
		z = g
		A = c
		t = h
		B = q
		C = j
		D = k
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b6&31 != 12 {
		y = f
		z = g
		A = c
		t = h
		B = q
		C = j
		D = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h+16)))
	aL = aK & -2
	r = h
	af = aL
	U = aL
	s = aK
	goto t
u:
	V = af
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 27751832 {
		aN = V
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ag != 0 {
		V = ag
		goto Y
	}
	ah = ag
	goto v
w:
	m.StepsLeft = b - 1
	Fn5123(m, U, 27751832)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b9 = m.G1
	if b9 == aM {
		E = f
		F = g
		G = c
		H = r
		I = ah
		J = U
		K = s
		L = aM
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aO = r + 20
	aP = s & 1
	if aP != 0 {
		goto Z
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = cc
aa:
	cd = *(*int32)(unsafe.Add(a, uint32(aQ+16)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	x = ce
	W = aP
	goto B
Z:
	aQ = aO
	goto aa
C:
	m.StepsLeft = b - 1
	cg = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, l, Y, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		E = f
		F = g
		G = c
		H = r
		I = x
		J = W
		K = s
		L = 2
		goto a
	}
	X = cg
	goto D
E:
	aR = c + 1
	if X != 0 {
		o = f
		v = g
		c = aR
		ay = X
		az = x
		j = W
		k = s
		goto k
	}
	aS = aR
	goto F
G:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	if ck&1 != 0 {
		aT = ai
		aU = aj
		aV = ak
		aW = al
		aX = am
		aY = an
		aZ = ao
		goto K
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l+8)))
	m.StepsLeft = b
	return cl
H:
	m.StepsLeft = b - 1
	Fn5124(m, t, 25166990)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		E = y
		F = z
		G = A
		H = t
		I = B
		J = C
		K = D
		L = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a0 = 0
	cq = m.G1
	if cq == 2 {
		goto ab
	}
	a1 = a0
ac:
	cx = m.G1
	if cx == 2 {
		goto ad
	}
	a2 = a0
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	ap = a1
ag:
	cG = m.G1
	a5 = 0
	if base.B2i32(cG == a5)|base.B2i32(a2 == a5) != 0 {
		goto ah
	}
ai:
	cI = m.G1
	if cI == 0 {
		goto aj
	}
ak:
	cT = m.G1
	if cT == 1 {
		E = aT
		F = aU
		G = aV
		H = aW
		I = aX
		J = aY
		K = aZ
		L = 4
		goto a
	}
	goto M
ab:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a1 = cw
	goto ac
al:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + a6
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ap
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + a6
	goto ak
ad:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	a2 = cD
	goto ae
af:
	cF = m.G0
	a3 = cF - 16
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a4
	ap = a4
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn11200(m, ap, 2)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5227(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bO, bP, bQ, bR, bS, u, bT, bU, bV, bW, bX, c, aK, aL, ab int32
	var ac, bY, bZ, b0, b1, b2, b3, b4, e, b5, b6, v, b7, aM, w, C int32
	var b8, aN, ad, b9, aO, aP, D, f, ca, aQ, E, cb, cc, cd, ce, cf int32
	var x, cg, ch, ci, cj, ck, ae, F, aR, af, aS, cl, cm, cn, co, cp int32
	var cq, cr, ag, cs, aT, ah, ai, aj, ct, aU, cu, cv, q, cw, aV, cx int32
	var cy, aW, ak, cz, aX, cA, cB, aY, aZ, a0, cC, cD, cE, cF, cG, cH int32
	var y, cI, cJ, cK, a1, cL, d, cM, cN, cO, G, z, cP, al, cQ, cR int32
	var cS, cT, cU, a2, cV, cW, H, a3, cX, cY, cZ, c0, c1, c2, c3, a4 int32
	var c4, a5, n, a6, c5, c6, c7, a7, c8, c9, am, da, a8, db, dc, dd int32
	var de, df, dg, dh, a9, di, dj, dk, ba, bb, dl, bc, dm, I, dn, do int32
	var dp, dq, dr, ds, an, dt, du, dv, J, ao, ap, dw, dx, dy, dz, dA int32
	var dB, dC, dD, bd, be, dE, dF, bf, dG, dH, dI, dJ, dK, dL, dM, aq int32
	var dN, dO, dP, bg, dQ, g, dR, dS, K, dT, dU, dV, dW, dX, dY, ar int32
	var dZ, d0, d1, L, as, N, d2, d3, d4, d5, d6, d7, d8, at, d9, bh int32
	var ea, eb, ec, bi, ed, ee, bj, ef, eg, eh, ei, ej, ek, au, el, em int32
	var en, bk, eo, av, ep, bl, eq, er, es, et, eu, O, ev, ew, ex, ey int32
	var P, aw, ax, bm, ez, eA, eB, eC, eD, eE, eF, bn, eG, eH, ay, eI int32
	var bo, az, eJ, eK, bp, eL, eM, eN, eO, eP, eQ, eR, Q, eS, eT, eU int32
	var bq, eV, aA, eW, eX, eY, eZ, e0, e1, br, e2, e3, R, aB, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, bs, fc, fd, bt, fe, ff, fg, fh, fi, fj int32
	var fk, bu, fl, fm, fn, bv, fo, o, fp, S, fq, aC, bw, bx, A, T int32
	var fr, fs, ft, fu, by, r, fv, U, fw, aD, fx, fy, fz, fA, fB, bz int32
	var fC, fD, V, bA, fE, fF, fG, fH, fI, fJ, fK, bB, fL, bC, p, bD int32
	var fM, fN, fO, bE, fP, fQ, aE, fR, bF, fS, fT, fU, fV, fW, fX, fY int32
	var bG, fZ, f0, f1, bH, f2, s, f3, f4, bI, f5, f6, f7, f8, f9, W int32
	var ga, gb, gc, gd, aF, aG, X, bJ, ge, gf, gg, gh, gi, gj, gk, bK int32
	var gl, gm, aH, aI, gn, bL, gp, gq, gr, gs, gt, gu, gv, gw, gx, Y int32
	var gy, gz, gA, gB, Z, aa, gC, gD, gE, gF, gG, gH, gI, gJ, aJ, gK int32
	var gL, gM, gN, gO, gP, gQ, gR, bM, gS, gT, gU, gV, gW, gX, gY, bN int32
	var gZ, g0, g1, g2, g3, g4, g5, h, i, j, k, l, g6, g7, g8, g9 int32
	var ha, hb, B, hc, hd, he int32
	_, _ = ec, gp
	t = 0
	bO = m.G1
	if bO == 2 {
		goto q
	}
	c = l0
	aK = t
	aL = t
	ab = t
	ac = t
r:
	bY = m.G1
	if bY == 2 {
		goto s
	}
	e = t
t:
	b5 = m.G1
	if b5 == 0 {
		goto u
	}
	D = aK
	f = aL
v:
	ca = m.G1
	aQ = 0
	if base.B2i32(ca == aQ)|base.B2i32(e == aQ) != 0 {
		goto w
	}
	d = ac
x:
	cM = m.G1
	if cM == 0 {
		goto y
	}
	G = D
	z = ab
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	bc = G
B:
	dm = m.G1
	if dm != 0 {
		goto C
	}
	I = f + 24
D:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	g = z
F:
	dR = m.G1
	if dR == 0 {
		goto G
	}
	K = I
H:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	av = K
J:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	aA = av
L:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	o = c
N:
	fp = m.G1
	if fp != 0 {
		goto O
	}
	S = base.B2i32(o == 2)
P:
	fq = m.G1
	if fq == 0 {
		goto Q
	}
	A = o
	T = S
R:
	fr = m.G1
	if fr|T == 0 {
		r = A >> 1
		goto S
	}
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
	by = A
U:
	r = by
S:
	fv = m.G1
	if fv != 0 {
		goto V
	}
	U = f + 28
W:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(e == 7) != 0 {
		goto X
	}
	s = U
Y:
	f3 = m.G1
	if f3 == 0 {
		goto Z
	}
aa:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
ac:
	Z = r
	aa = s
c:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(e == 9) != 0 {
		goto ad
	}
ae:
	g5 = m.G1
	if g5 == 0 {
		goto af
	}
	m.StepsLeft = b
	return
q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bT
	aK = bX
	aL = bU
	ab = bV
	ac = bW
	goto r
a:
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = l
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha + 4
	hb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 20
	m.StepsLeft = b
	return
s:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	e = b4
	goto t
u:
	b6 = m.G0
	v = b6 - 32
	m.G0 = v
	b7 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = b7
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	w = c + 4
b:
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	if C == 0 {
		goto ag
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if b8&8220 != 0 {
		goto ah
	}
	aO = C
ai:
	aP = aO
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	D = v + 16
	f = v
	goto v
d:
	switch c {
	case 0:
		w = 28510868
		goto b
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	if c&1 != 0 {
		goto am
	}
	aM = 28512348
an:
	w = aM
	goto b
al:
	w = 28510864
	goto b
ak:
	w = 28510860
	goto b
am:
	aM = 28510796
	goto an
ag:
	aP = 0
	goto aj
ah:
	aN = C
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if b9&8220 != 0 {
		aN = ad
		goto ao
	}
	aO = ad
	goto ai
w:
	E = 0
	cb = m.G1
	if cb == 2 {
		goto ap
	}
	ae = 25384839
	F = D
	aR = E
	af = E
	aS = E
aq:
	cl = m.G1
	if cl == 2 {
		goto ar
	}
	ag = E
as:
	cs = m.G1
	if cs == 0 {
		goto at
	}
	ai = aR
	aj = aS
au:
	ct = m.G1
	aU = 0
	if base.B2i32(ct == aU)|base.B2i32(ag == aU) != 0 {
		goto av
	}
	q = ai
aw:
	cw = m.G1
	if cw == 0 {
		goto ax
	}
	ak = af
ay:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(ag == 1) != 0 {
		goto az
	}
aA:
	cB = m.G1
	if cB == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cL = m.G1
	if cL == 1 {
		h = c
		i = D
		j = ab
		k = ac
		l = 0
		goto a
	}
	d = a1
	goto x
ap:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	ch = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ae = cg
	F = ck
	aR = ch
	af = ci
	aS = cj
	goto aq
f:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = a0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ae
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aj
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	a1 = 0
	goto e
ar:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ag = cr
	goto as
at:
	aT = m.G0
	ah = aT - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = F
	ai = aT
	aj = ah
	goto au
av:
	m.StepsLeft = b - 1
	cu = Fn9576(m, 120)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		aY = ai
		aZ = af
		a0 = 0
		goto f
	}
	q = cu
	goto aw
ax:
	aV = q + 16
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if cx&32 != 0 {
		goto aC
	}
	aW = aV
aD:
	ak = aW
	goto ay
aC:
	cy = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = cy
	goto aD
az:
	m.StepsLeft = b - 1
	Fn9427(m, q, ak, ae, F)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cA = m.G1
	if cA == aX {
		aY = q
		aZ = ak
		a0 = aX
		goto f
	}
	goto aA
aB:
	m.G0 = aj + 16
	a1 = q
	goto e
y:
	cN = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	cO = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cO
	G = f + 24
	z = cN
	goto z
A:
	al = 0
	cQ = m.G1
	if cQ == 2 {
		goto aE
	}
	H = G
	a3 = al
aF:
	cX = m.G1
	if cX == 2 {
		goto aG
	}
	a4 = al
aH:
	c4 = m.G1
	if c4 == 0 {
		goto aI
	}
	n = a3
	a6 = al
aJ:
	c5 = m.G1
	if c5 == 0 {
		goto aK
	}
aL:
	c7 = m.G1
	a7 = 0
	if base.B2i32(c7 == a7)|base.B2i32(a4 == a7) != 0 {
		goto aM
	}
	am = n
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
aP:
	a8 = am
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = 1
	dl = m.G1
	if dl == bb {
		h = c
		i = G
		j = z
		k = d
		l = bb
		goto a
	}
	bc = ba
	goto B
aE:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a2)))
	cW = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	H = cV
	a3 = cW
	goto aF
aS:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = H
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = n
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	ba = 0
	goto g
aG:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a4 = c3
	goto aH
aI:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	n = a5
	a6 = base.B2i32(a5 == 0)
	goto aJ
aK:
	if a6 != 0 {
		goto h
	}
	if n&3 != 0 {
		goto h
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if c6&31 == 5 {
		a8 = n
		goto aQ
	}
h:
	goto aL
aM:
	m.StepsLeft = b - 1
	c8 = Fn7683(m, n, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aS
	}
	am = c8
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	goto aP
aR:
	ba = a8
	goto g
C:
	I = bc
	goto D
E:
	do = m.G1
	if do == 2 {
		goto aT
	}
	J = 1
	ao = I
	ap = z
aU:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aV
	}
	bd = 0
aW:
	if base.B2i32(dw == 0)|base.B2i32(bd == 0) != 0 {
		goto aX
	}
	bf = J
aY:
	dG = m.G1
	if dG == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dQ = m.G1
	if dQ == 1 {
		h = c
		i = I
		j = z
		k = d
		l = 2
		goto a
	}
	g = bg
	goto F
aT:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 12
	ds = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	du = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(an)+8))
	J = dt
	ao = du
	ap = dv
	goto aU
a0:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = be
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = J
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	bg = 0
	goto i
aV:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bd = dD
	goto aW
aX:
	be = 0
	m.StepsLeft = b - 1
	dE = Fn7673(m, J, ao, ap, be)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto a0
	}
	bf = dE
	goto aY
aZ:
	bg = bf
	goto i
G:
	dS = *(*int32)(unsafe.Add(a, _consts[103]))
	K = dS
	goto H
I:
	dU = m.G1
	if dU == 2 {
		goto a1
	}
	L = g
	as = K
	N = c
a2:
	d2 = m.G1
	if d2 == 2 {
		goto a3
	}
	at = 0
a4:
	d9 = m.G1
	bh = 0
	if base.B2i32(d9 == bh)|base.B2i32(at == bh) != 0 {
		goto a5
	}
a6:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(at == 1) != 0 {
		goto a7
	}
a8:
	ee = m.G1
	if ee == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eo = m.G1
	if eo == 1 {
		h = c
		i = K
		j = g
		k = d
		l = 3
		goto a
	}
	av = bk
	goto J
a1:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 12
	dY = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	d0 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	L = dZ
	as = d0
	N = d1
	goto a2
k:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bj
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(au))) = L
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = N
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	bk = 0
	goto j
a3:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	at = d8
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn10723(m, L)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bj = 0
		goto k
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	ec = Fn10727(m, L, as, N)
	a = m.M
	b = m.StepsLeft
	bi = 1
	ed = m.G1
	if ed == bi {
		bj = bi
		goto k
	}
	goto a8
a9:
	bk = N
	goto j
K:
	bl = 0
	eq = m.G1
	if eq == 2 {
		goto ba
	}
	P = 2588
	aw = c
	ax = d
	bm = bl
bb:
	ez = m.G1
	if ez == 2 {
		goto bc
	}
	bn = bl
bd:
	eG = m.G1
	if eG == 0 {
		goto be
	}
	ay = bm
bf:
	eI = m.G1
	bo = 0
	if base.B2i32(eI == bo)|base.B2i32(bn == bo) != 0 {
		goto bg
	}
	bp = P
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eV = m.G1
	if eV == 1 {
		h = c
		i = av
		j = g
		k = d
		l = 4
		goto a
	}
	aA = bq
	goto L
ba:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(O)))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = ev
	aw = ew
	ax = ex
	bm = ey
	goto bb
bj:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = az
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ay
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	bq = 0
	goto l
bc:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bn = eF
	goto bd
be:
	m.StepsLeft = b - 1
	eH = Fn5304(m)
	a = m.M
	b = m.StepsLeft
	ay = eH
	goto bf
bg:
	az = 0
	m.StepsLeft = b - 1
	eJ = Fn10271(m, P, aw, az, ax, az, ay)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto bj
	}
	bp = eJ
	goto bh
bi:
	bq = bp
	goto l
M:
	eX = m.G1
	if eX == 2 {
		goto bk
	}
	R = c
	aB = 174
bl:
	e4 = m.G1
	e5 = m.G1
	if e5 == 2 {
		goto bm
	}
	bs = 0
bn:
	if base.B2i32(e4 == 0)|base.B2i32(bs == 0) != 0 {
		goto bo
	}
	bt = R
bp:
	fe = m.G1
	if fe == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fo = m.G1
	if fo == 1 {
		h = c
		i = aA
		j = g
		k = d
		l = 5
		goto a
	}
	o = bv
	goto N
bk:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 8
	e1 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(br)))
	e3 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	R = e2
	aB = e3
	goto bl
br:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + 4
	fk = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = R
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = aB
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 8
	bv = 0
	goto m
bm:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bs = fb
	goto bn
bo:
	m.StepsLeft = b - 1
	fc = Fn10707(m, R, aB, 2)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto br
	}
	bt = fc
	goto bp
bq:
	bv = bt
	goto m
O:
	S = aA
	goto P
Q:
	if S != 0 {
		Z = o
		aa = S
		goto c
	}
	m.StepsLeft = b - 1
	aC = Fn4041(m, o, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aC
	if aC == 2 {
		Z = o
		aa = aC
		goto c
	}
	bw = 1
	m.StepsLeft = b - 1
	bx = Fn4041(m, o, bw)
	a = m.M
	b = m.StepsLeft
	A = bx
	T = base.B2i32(bx&bw == 0)
	goto R
T:
	m.StepsLeft = b - 1
	ft = Fn7468(m, A)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		h = A
		i = T
		j = g
		k = d
		l = 6
		goto a
	}
	by = ft
	goto U
V:
	U = T
	goto W
X:
	aD = 0
	fx = m.G1
	if fx == 2 {
		goto bs
	}
	V = U
	bA = aD
bt:
	fE = m.G1
	if fE == 2 {
		goto bu
	}
	bB = aD
bv:
	fL = m.G1
	if fL == 0 {
		goto bw
	}
	p = bA
	bD = aD
bx:
	fM = m.G1
	if fM == 0 {
		goto by
	}
bz:
	fO = m.G1
	bE = 0
	if base.B2i32(fO == bE)|base.B2i32(bB == bE) != 0 {
		goto bA
	}
	aE = p
bB:
	fR = m.G1
	if fR == 0 {
		goto bC
	}
bD:
	bF = aE
bE:
	fS = m.G1
	if fS == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f2 = m.G1
	if f2 == 1 {
		h = r
		i = U
		j = g
		k = d
		l = 7
		goto a
	}
	s = bH
	goto Y
bs:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 8
	fB = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(fB)))
	fC = *(*int32)(unsafe.Add(a, uint32(bz)))
	fD = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	V = fC
	bA = fD
	goto bt
bG:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = V
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = p
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 8
	bH = 0
	goto n
bu:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 4
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bB = fK
	goto bv
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	p = bC
	bD = base.B2i32(bC == 0)
	goto bx
by:
	if bD != 0 {
		goto o
	}
	if p&3 != 0 {
		goto o
	}
	fN = *(*int32)(unsafe.Add(a, uint32(p)))
	if fN&31 == 5 {
		bF = p
		goto bE
	}
o:
	goto bz
bA:
	m.StepsLeft = b - 1
	fP = Fn7683(m, p, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		goto bG
	}
	aE = fP
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	goto bD
bF:
	bH = bF
	goto n
Z:
	if s == 2 {
		Z = r
		aa = s
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	goto aa
ab:
	bI = 0
	f5 = m.G1
	if f5 == 2 {
		goto bH
	}
	aF = d
	aG = 25295373
	X = f
	bJ = bI
bI:
	ge = m.G1
	if ge == 2 {
		goto bJ
	}
	bK = bI
bK:
	gl = m.G1
	if gl == 0 {
		goto bL
	}
	aI = bJ
bM:
	gn = m.G1
	bL = 0
	if base.B2i32(gn == bL)|base.B2i32(bK == bL) != 0 {
		goto bN
	}
bO:
	gr = m.G1
	if gr == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gB = m.G1
	if gB == 1 {
		h = r
		i = s
		j = g
		k = d
		l = 8
		goto a
	}
	goto ac
bH:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 16
	f9 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	gb = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aF = ga
	aG = gb
	X = gc
	bJ = gd
	goto bI
bQ:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = 0
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aI
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 16
	goto p
bJ:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bK = gk
	goto bK
bL:
	gm = m.G0
	aH = gm - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = X
	aI = aH
	goto bM
bN:
	m.StepsLeft = b - 1
	gp = Fn9422(m, aF, aG, X)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		goto bQ
	}
	goto bO
bP:
	m.G0 = aI + 16
	goto p
ad:
	gD = m.G1
	if gD == 2 {
		goto bR
	}
	aJ = g
bS:
	gK = m.G1
	gL = m.G1
	if gL == 2 {
		goto bT
	}
	bM = 0
bU:
	if base.B2i32(gK == 0)|base.B2i32(bM == 0) != 0 {
		goto bV
	}
bW:
	gT = m.G1
	if gT == 0 {
		goto bX
	}
bY:
	g4 = m.G1
	if g4 == 1 {
		h = Z
		i = aa
		j = g
		k = d
		l = 9
		goto a
	}
	goto ae
bR:
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG - 4
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	aJ = gJ
	goto bS
bZ:
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = 0
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + bN
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = aJ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + bN
	goto bY
bT:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	bM = gR
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5281(m, aJ, 6, 10)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		goto bZ
	}
	goto bW
bX:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5399(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bV, bW, bX, bY, bZ, r, b0, b1, b2, b3, b4, c, J, aN, aO int32
	var e, b5, b6, b7, b8, b9, ca, cb, f, cc, aP, aQ, aq, s, cd, aR int32
	var K, ce, cf, cg, ch, ci, L, cj, ck, cl, cm, t, aS, aT, N, cn int32
	var co, cp, cq, cr, cs, ct, O, cu, cv, aU, P, u, cw, v, cx, aV int32
	var aW, cy, cz, ar, cA, Q, aX, cB, cC, R, S, cD, cE, aY, cF, aZ int32
	var w, a0, a1, cG, as, cH, cI, at, cJ, cK, cL, a2, a3, cM, au, av int32
	var aw, ax, cN, cO, cP, cQ, cR, cS, T, cT, cU, cV, a4, cW, U, cX int32
	var a5, cY, x, d, cZ, a6, c0, ay, c1, c2, c3, c4, c5, c6, c7, a7 int32
	var c8, c9, da, db, dc, dd, de, a8, df, a9, ba, y, bb, dg, dh, bc int32
	var di, dj, bd, az, dk, dl, dm, dn, do, dp, be, dq, dr, ds, dt, du int32
	var bf, bg, dv, z, dw, bh, dx, V, dy, dz, dA, W, dB, bi, bj, X int32
	var dC, Y, dD, dE, dF, dG, dH, Z, dI, dJ, dK, dL, A, bk, bl, aa int32
	var dM, dN, dO, dP, dQ, dR, dS, ab, dT, dU, bm, ac, B, dV, C, dW int32
	var bn, bo, dX, dY, aA, dZ, ad, bp, d0, d1, ae, af, d2, d3, bq, d4 int32
	var br, D, bs, bt, d5, aB, d6, d7, aC, d8, d9, ea, bu, bv, eb, aD int32
	var aE, aF, aG, ec, ed, ee, ef, eg, eh, ag, ei, ej, ek, bw, el, ah int32
	var em, en, eo, bx, by, aH, aI, E, ep, bz, ai, aj, g, eq, er, es int32
	var et, ak, eu, ev, al, bA, h, bB, bC, ew, F, ex, aJ, bD, aK, bE int32
	var bF, aL, am, an, ey, ez, eA, ao, eB, bG, bH, bI, bJ, eC, eD, bK int32
	var bL, G, o, p, eE, eF, eG, eH, eI, eJ, eK, eL, aM, eM, eN, eO int32
	var eP, eQ, eR, eS, bM, eT, eU, ap, eV, bN, eW, eX, bO, eY, eZ, e0 int32
	var e1, e2, e3, bP, e4, e5, e6, e7, e8, bQ, e9, bR, fa, fb, bS, bT int32
	var bU, H, fc, i, j, k, l, n, fd, fe, ff, fg, fh, fi, I, fj int32
	var fk, fl int32
	q = 0
	bV = m.G1
	if bV == 2 {
		goto m
	}
	c = l0
	J = q
	aN = q
	aO = q
	e = q
n:
	b5 = m.G1
	if b5 == 2 {
		goto o
	}
	f = q
p:
	cc = m.G1
	if cc == 0 {
		goto q
	}
	aq = aN
	s = aO
r:
	cd = m.G1
	aR = 0
	if base.B2i32(cd == aR)|base.B2i32(f == aR) != 0 {
		goto s
	}
	U = aq
t:
	cX = m.G1
	if cX == 0 {
		goto u
	}
	x = J
	d = U
v:
	cZ = m.G1
	if x != 0 {
		goto w
	}
	a6 = 1
x:
	if a6 != 0 {
		goto y
	}
	bh = x
z:
	dx = m.G1
	if dx != 0 {
		goto A
	}
	V = s + 12
B:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	W = V
D:
	dB = m.G1
	if dB == 0 {
		goto E
	}
	bj = W
F:
	X = bj
G:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	ah = d
I:
	em = m.G1
	if em == 0 {
		goto J
	}
	bx = c
	by = ah
K:
	aH = bx
	aI = X
	E = by
f:
	ep = m.G1
	if ep == 0 {
		goto L
	}
	ai = aH
	aj = aI
	g = E
g:
	eq = m.G1
	if eq == 0 {
		goto M
	}
N:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	ak = ai
P:
	eu = m.G1
	ev = m.G1
	if ev != 0 {
		goto Q
	}
	al = base.B2i32(ak == 0)
R:
	if al != 0 {
		goto S
	}
	bA = 1
T:
	if bA != 0 {
		goto U
	}
	bH = ak
	bI = al
	bJ = e
V:
	eC = m.G1
	if eC != 0 {
		goto W
	}
	eD = *(*int32)(unsafe.Add(a, _consts[104]))
	bK = eD
	bL = 6
X:
	G = bH
	o = bK
	p = bL
c:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 6) != 0 {
		goto Y
	}
	bR = G
Z:
	fa = m.G1
	if fa == 0 {
		goto aa
	}
	bU = p
ab:
	H = bU
b:
	fc = m.G1
	if fc == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 20
	bZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = b0
	J = b4
	aN = b1
	aO = b2
	e = b3
	goto n
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = n
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(I))) = i
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = l
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 20
	m.StepsLeft = b
	return 0
o:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	f = cb
	goto p
q:
	aP = m.G0
	aQ = aP - 16
	m.G0 = aQ
	aq = aP
	s = aQ
	goto r
s:
	K = 0
	ce = m.G1
	if ce == 2 {
		goto ad
	}
	t = c
	aS = K
	aT = K
	N = K
ae:
	cn = m.G1
	if cn == 2 {
		goto af
	}
	O = K
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	P = aS
	u = aT
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	v = P
ak:
	cx = m.G1
	aV = 0
	if base.B2i32(cx == aV)|base.B2i32(O == aV) != 0 {
		goto al
	}
	ar = t
am:
	cA = m.G1
	if cA == 0 {
		w = ar
		a0 = v
		a1 = N
		goto an
	}
	Q = ar
	aX = v
ao:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	R = aX
	S = N
aq:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(O == 1) != 0 {
		goto ar
	}
	aZ = Q
as:
	w = aZ
	a0 = R
	a1 = S
an:
	cG = m.G1
	if cG != 0 {
		goto at
	}
	as = base.B2i32(w != -1)
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
	at = as
aw:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(O == 2) != 0 {
		goto ax
	}
	a2 = w
ay:
	a3 = a2
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		i = c
		j = J
		k = aq
		l = e
		n = 0
		goto a
	}
	U = a4
	goto t
ad:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	ck = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	t = cj
	aS = cm
	aT = ck
	N = cl
	goto ae
d:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ax
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(T))) = au
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aw
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
	a4 = 0
	goto h
af:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	O = ct
	goto ag
ah:
	cv = m.G0
	aU = cv - 16
	m.G0 = aU
	P = 0
	u = aU
	goto ai
aj:
	if P != 0 {
		Q = t
		aX = P
		goto ao
	}
	v = u + 12
	goto ak
al:
	aW = 1
	m.StepsLeft = b - 1
	cy = Fn12567(m, t, v, 28749972, 28749976, aW)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == aW {
		au = t
		av = v
		aw = N
		ax = 0
		goto d
	}
	ar = cy
	goto am
ap:
	cC = *(*int32)(unsafe.Add(a, _consts[105]))
	R = u + 12
	S = cC
	goto aq
ar:
	m.StepsLeft = b - 1
	cE = Fn12594(m, Q, R, 28749972, S)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cF = m.G1
	if cF == aY {
		au = Q
		av = R
		aw = S
		ax = aY
		goto d
	}
	aZ = cE
	goto as
at:
	as = a0
	goto au
av:
	if as != 0 {
		cI = *(*int32)(unsafe.Add(a, _consts[106]))
		at = cI
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 44
	a3 = 0
	goto az
ax:
	m.StepsLeft = b - 1
	cK = Fn12552(m, w, at)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		au = w
		av = at
		aw = a1
		ax = 2
		goto d
	}
	a2 = cK
	goto ay
aA:
	m.G0 = u + 16
	a4 = a3
	goto h
u:
	if U != 0 {
		ai = c
		aj = J
		g = U
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, _consts[104]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a5
	cY = *(*int32)(unsafe.Add(a, _consts[107]))
	x = cY
	d = a5
	goto v
w:
	a6 = cZ
	goto x
y:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 1) != 0 {
		goto aB
	}
	z = x
aC:
	dw = m.G1
	if dw == 0 {
		goto aD
	}
	bh = z
	goto z
aB:
	ay = 0
	c1 = m.G1
	if c1 == 2 {
		goto aE
	}
	a7 = ay
aF:
	c8 = m.G1
	if c8 == 2 {
		goto aG
	}
	a8 = ay
aH:
	df = m.G1
	if df == 0 {
		goto aI
	}
	ba = d
	y = a7
	bb = ay
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
aL:
	dh = m.G1
	bc = 0
	if base.B2i32(dh == bc)|base.B2i32(a8 == bc) != 0 {
		goto aM
	}
aN:
	dj = m.G1
	if dj != 0 {
		goto aO
	}
	bd = 1
aP:
	az = bd
i:
	dk = m.G1
	if dk == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bg = 1
	dv = m.G1
	if dv == bg {
		i = c
		j = x
		k = d
		l = e
		n = bg
		goto a
	}
	z = bf
	goto aC
aE:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a7 = c7
	goto aF
aR:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + be
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = y
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + be
	bf = 0
	goto j
aG:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a8 = de
	goto aH
aI:
	a9 = d - 33
	ba = a9
	y = 0
	bb = base.B2i32(15 < uint32(a9))
	goto aJ
aK:
	if bb != 0 {
		az = y
		goto i
	}
	if int32(1)<<(uint(ba)%32)&33025 == 0 {
		az = y
		goto i
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5804(m)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aR
	}
	goto aN
aO:
	bd = y
	goto aP
aQ:
	bf = az
	goto j
aD:
	if z != 0 {
		X = z
		goto G
	}
	aH = c
	aI = z
	E = d
	goto f
A:
	V = bh
	goto B
C:
	m.StepsLeft = b - 1
	dz = Fn10230(m, 2679, V)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = c
		j = V
		k = d
		l = e
		n = 2
		goto a
	}
	W = dz
	goto D
E:
	bi = base.B2i32(W == 0)
	if W == 0 {
		aH = c
		aI = bi
		E = d
		goto f
	}
	bj = bi
	goto F
H:
	Y = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	A = c
	bk = Y
	bl = Y
	aa = Y
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	ab = Y
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
	ac = bk
	B = bl
aX:
	dV = m.G1
	if dV == 0 {
		goto aY
	}
	C = ac
aZ:
	dW = m.G1
	bn = 0
	if base.B2i32(dW == bn)|base.B2i32(ab == bn) != 0 {
		goto a0
	}
	aA = A
a1:
	dZ = m.G1
	if dZ == 0 {
		D = aA
		bs = C
		bt = aa
		goto a2
	}
	ad = aA
	bp = C
a3:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
	ae = bp
	af = aa
a5:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ab == 1) != 0 {
		goto a6
	}
	br = ad
a7:
	D = br
	bs = ae
	bt = af
a2:
	d5 = m.G1
	if d5 != 0 {
		goto a8
	}
	aB = base.B2i32(D != -1)
a9:
	d6 = m.G1
	if d6 == 0 {
		goto ba
	}
	aC = aB
bb:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(ab == 2) != 0 {
		goto bc
	}
	bu = D
bd:
	bv = bu
be:
	eb = m.G1
	if eb == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	el = m.G1
	if el == 1 {
		i = c
		j = X
		k = d
		l = e
		n = 3
		goto a
	}
	ah = bw
	goto I
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(Z)))
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	A = dI
	bk = dL
	bl = dJ
	aa = dK
	goto aT
e:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = aG
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aF
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 16
	bw = 0
	goto k
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ab = dS
	goto aV
aW:
	dU = m.G0
	bm = dU - 16
	m.G0 = bm
	ac = 0
	B = bm
	goto aX
aY:
	if ac != 0 {
		ad = A
		bp = ac
		goto a3
	}
	C = B + 12
	goto aZ
a0:
	bo = 1
	m.StepsLeft = b - 1
	dX = Fn12567(m, A, C, 28749972, 28749976, bo)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == bo {
		aD = A
		aE = C
		aF = aa
		aG = 0
		goto e
	}
	aA = dX
	goto a1
a4:
	d1 = *(*int32)(unsafe.Add(a, _consts[105]))
	ae = B + 12
	af = d1
	goto a5
a6:
	m.StepsLeft = b - 1
	d3 = Fn12594(m, ad, ae, 28749972, af)
	a = m.M
	b = m.StepsLeft
	bq = 1
	d4 = m.G1
	if d4 == bq {
		aD = ad
		aE = ae
		aF = af
		aG = bq
		goto e
	}
	br = d3
	goto a7
a8:
	aB = bs
	goto a9
ba:
	if aB != 0 {
		d7 = *(*int32)(unsafe.Add(a, _consts[106]))
		aC = d7
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 44
	bv = 0
	goto be
bc:
	m.StepsLeft = b - 1
	d9 = Fn12552(m, D, aC)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aD = D
		aE = aC
		aF = bt
		aG = 2
		goto e
	}
	bu = d9
	goto bd
bf:
	m.G0 = B + 16
	bw = bv
	goto k
J:
	if ah != 0 {
		ai = c
		aj = X
		g = ah
		goto g
	}
	en = 28749940
	eo = *(*int32)(unsafe.Add(a, _consts[104]))
	bx = en
	by = eo
	goto K
L:
	if E == 54 {
		H = 0
		goto b
	}
	bz = 1
	H = E<<(uint(bz)%32) | bz
	goto b
M:
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	goto N
O:
	m.StepsLeft = b - 1
	es = Fn12477(m, g)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		i = ai
		j = aj
		k = g
		l = e
		n = 4
		goto a
	}
	ak = es
	goto P
Q:
	al = aj
	goto R
S:
	bA = eu
	goto T
U:
	h = ak
	bB = al
	bC = e
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto bh
	}
	aL = h
	am = bB
	an = bC
bi:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 5) != 0 {
		goto bj
	}
	ao = aL
bk:
	eB = m.G1
	if ao != 0 {
		goto bl
	}
	bG = 1
bm:
	if bG == 0 {
		h = ao
		bB = am
		bC = an
		goto bg
	}
	bH = ao
	bI = am
	bJ = an
	goto V
bh:
	F = 0
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(h+9))))
	if ex != 46 {
		G = h
		o = F
		p = F
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(h+10))))
	if aJ != 0 {
		goto bn
	}
	bE = h
	bF = aJ
bo:
	*(*int32)(unsafe.Add(a, _consts[104])) = 0
	aL = bE
	am = bF
	an = F
	goto bi
bn:
	if aJ != 46 {
		G = h
		o = F
		p = 0
		goto c
	}
	bD = 0
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(h+11))))
	if aK != 0 {
		G = aK
		o = F
		p = bD
		goto c
	}
	bE = aK
	bF = bD
	goto bo
bj:
	m.StepsLeft = b - 1
	ez = Fn12477(m, g)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = aL
		j = am
		k = g
		l = an
		n = 5
		goto a
	}
	ao = ez
	goto bk
bl:
	bG = eB
	goto bm
W:
	bK = bJ
	bL = bI
	goto X
Y:
	eF = m.G1
	if eF == 2 {
		goto bp
	}
	aM = g
bq:
	eM = m.G1
	if eM == 2 {
		goto br
	}
	bM = 0
bs:
	eT = m.G1
	if eT == 0 {
		goto bt
	}
	ap = aM
bu:
	eV = m.G1
	bN = 0
	if base.B2i32(eV == bN)|base.B2i32(bM == bN) != 0 {
		goto bv
	}
	bO = ap
bw:
	eY = m.G1
	if eY == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e9 = m.G1
	if e9 == 1 {
		i = G
		j = p
		k = g
		l = o
		n = 6
		goto a
	}
	bR = bQ
	goto Z
bp:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aM = eL
	goto bq
by:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = 0
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + bP
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = ap
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bP
	bQ = 0
	goto l
br:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	bM = eS
	goto bs
bt:
	m.StepsLeft = b - 1
	eU = Fn12475(m, aM)
	a = m.M
	b = m.StepsLeft
	ap = eU
	goto bu
bv:
	m.StepsLeft = b - 1
	eW = Fn12510(m, ap)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto by
	}
	bO = eW
	goto bw
bx:
	bQ = bO
	goto l
aa:
	if bR < 0 {
		goto bz
	}
	if o == 0 {
		H = p
		goto b
	}
	bT = 1
	bU = o<<(uint(bT)%32) | bT
	goto ab
bz:
	fb = *(*int32)(unsafe.Add(a, _consts[104]))
	bS = 1
	H = fb<<(uint(bS)%32) | bS
	goto b
ac:
	m.G0 = s + 16
	m.StepsLeft = b
	return H
}
func Fn5410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, bo, bp, bq, br, bs, f, bt, bu, bv, bw, bx, by, bz, bA, av int32
	var Z, J, j, c, w, aa, B, bB, bC, bD, bE, bF, bG, bH, g, bI int32
	var bJ, aw, k, bK, ax, ay, bL, bM, bN, bO, bP, bQ, bR, h, bS, bT int32
	var bU, bV, bW, bX, bY, az, bZ, aA, b0, b1, b2, aB, b3, b4, aC, aD int32
	var b5, b6, b7, b8, b9, ca, aE, cb, cc, cd, ce, cf, aF, cg, e, ch int32
	var C, ci, cj, ck, aG, cl, aH, K, cm, ab, cn, co, cp, cq, cr, L int32
	var cs, ct, cu, cv, x, N, aI, aJ, cw, cx, cy, cz, cA, cB, cC, ac int32
	var cD, cE, aK, D, l, cF, cG, aL, cH, cI, aM, O, cJ, aN, cK, cL int32
	var ad, ae, cM, aO, cN, cO, aP, aQ, aR, aS, cP, cQ, cR, cS, cT, cU int32
	var P, cV, cW, cX, aT, cY, af, cZ, aU, aV, aW, ag, n, y, z, c0 int32
	var c1, aX, aY, c2, c3, ah, ai, Q, aj, c4, ak, c5, c6, c7, c8, c9 int32
	var al, da, db, dc, d, aZ, a0, dd, de, df, dg, dh, di, dj, E, dk int32
	var dl, a1, R, A, dm, dn, do, F, dp, a2, dq, a3, dr, ds, am, dt int32
	var G, du, a4, dv, a5, dw, an, dx, S, dy, dz, dA, a6, dB, dC, a7 int32
	var T, a8, dD, dE, dF, a9, dG, U, V, W, dH, dI, dJ, dK, dL, dM int32
	var ao, dN, dO, dP, ba, dQ, ap, dR, bb, bc, aq, dS, bd, be, bf, o int32
	var ar, dT, dU, H, bg, bh, dV, dW, dX, as, dY, X, dZ, d0, d1, bi int32
	var I, d2, d3, bj, at, bk, d4, d5, au, d6, bl, d7, d8, d9, ea, bm int32
	var bn, eb, p, q, r, s, t, u, v, ec, ed, ee, ef, eg, eh, i int32
	var ei, ej, ek int32
	_ = d8
	Y = 0
	bo = m.G1
	if bo == 2 {
		goto l
	}
	av = l0
	Z = l1
	J = l2
	j = l3
	c = l4
	w = l5
	aa = Y
	B = Y
m:
	bB = m.G1
	if bB == 2 {
		goto n
	}
	g = Y
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	k = av
q:
	bK = m.G1
	ax = 0
	if base.B2i32(bK == ax)|base.B2i32(g == ax) != 0 {
		goto r
	}
	e = Z
s:
	ch = m.G1
	if ch != 0 {
		goto t
	}
	C = base.B2i32(j&1 == 0)
u:
	ci = m.G1
	if C|ci != 0 {
		goto v
	}
	K = j >> 1
w:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	af = w
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	ag = K
	n = af
	y = C
	z = B
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	aj = ag
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ap = c
E:
	dR = m.G1
	if dR == 0 {
		goto F
	}
	be = aj
	bf = ap
G:
	o = be
	ar = bf
d:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto H
	}
	H = n | y
	bg = base.B2i32(e != 2)
I:
	if bg != 0 {
		goto J
	}
	bh = 1
K:
	if bh != 0 {
		goto L
	}
	X = H
M:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	bi = X
O:
	I = bi
P:
	d2 = m.G1
	if d2 == 0 {
		goto Q
	}
	au = e
R:
	d6 = m.G1
	if au != 0 {
		goto S
	}
	bl = 1
T:
	if bl != 0 {
		goto U
	}
	bn = I
V:
	eb = m.G1
	if eb == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	by = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = bt
	Z = bA
	J = bu
	j = bv
	c = bw
	w = bx
	aa = by
	B = bz
	goto m
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = v
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 32
	m.StepsLeft = b
	return 0
n:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	g = bH
	goto o
p:
	bJ = m.G0
	aw = bJ - 16
	m.G0 = aw
	k = aw
	goto q
r:
	ay = 0
	bL = m.G1
	if bL == 2 {
		goto X
	}
	h = J
Y:
	bS = m.G1
	if bS == 2 {
		goto Z
	}
	az = ay
aa:
	bZ = m.G1
	if bZ != 0 {
		goto ab
	}
	aA = base.B2i32(h == 0)
ac:
	b0 = m.G1
	if b0 == 0 {
		goto ad
	}
ae:
	b2 = m.G1
	aB = 0
	if base.B2i32(b2 == aB)|base.B2i32(az == aB) != 0 {
		goto af
	}
	aC = h
ag:
	aD = aC
ah:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cg = m.G1
	if cg == 1 {
		p = Z
		q = j
		r = c
		s = w
		t = aa
		u = B
		v = 0
		goto a
	}
	e = aF
	goto s
X:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	h = bR
	goto Y
aj:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aE
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = h
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + aE
	aF = 0
	goto e
Z:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	az = bY
	goto aa
ab:
	aA = ay
	goto ac
ad:
	if aA != 0 {
		goto f
	}
	if h&3 != 0 {
		goto f
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b1&31 == 7 {
		aD = h
		goto ah
	}
f:
	goto ae
af:
	m.StepsLeft = b - 1
	b3 = Fn7686(m, h, 7, 25170173, 3361)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aj
	}
	aC = b3
	goto ag
ai:
	aF = aD
	goto e
t:
	C = aa
	goto u
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 1) != 0 {
		goto ak
	}
	aH = j
al:
	K = aH
	goto w
ak:
	m.StepsLeft = b - 1
	ck = Fn7468(m, j)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cl = m.G1
	if cl == aG {
		p = e
		q = j
		r = c
		s = w
		t = C
		u = B
		v = aG
		goto a
	}
	aH = ck
	goto al
x:
	ab = 0
	cn = m.G1
	if cn == 2 {
		goto am
	}
	x = w
	N = 25176305
	aI = ab
	aJ = ab
an:
	cw = m.G1
	if cw == 2 {
		goto ao
	}
	ac = ab
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	D = aI
	l = aJ
ar:
	cF = m.G1
	if cF == 0 {
		goto as
	}
	cG = m.G1
	aL = 0
	if base.B2i32(cG == aL)|base.B2i32(ac == aL) != 0 {
		goto at
	}
au:
	cI = m.G1
	if cI != 0 {
		goto av
	}
	aM = base.B2i32(x != 2)
aw:
	O = aM
g:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	aN = O
ay:
	cK = m.G1
	if cK == 0 {
		goto az
	}
	ad = x
	ae = N
aA:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(ac == 1) != 0 {
		goto aB
	}
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cY = m.G1
	if cY == 1 {
		p = e
		q = K
		r = c
		s = w
		t = C
		u = B
		v = 2
		goto a
	}
	af = aT
	goto y
am:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	ct = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(L)+12))
	x = cs
	N = ct
	aI = cv
	aJ = cu
	goto an
i:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aS
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aR
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	aT = 0
	goto h
ao:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	ac = cC
	goto ap
aq:
	cE = m.G0
	aK = cE - 32
	m.G0 = aK
	D = 1
	l = aK
	goto ar
as:
	switch x {
	case 0:
		goto aE
	default:
	case 6:
		O = D
		goto g
	}
	aN = D
	goto ay
aE:
	O = 0
	goto g
at:
	m.StepsLeft = b - 1
	Fn5101(m, 27762944, l)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aP = x
		aQ = N
		aR = D
		aS = 0
		goto i
	}
	goto au
av:
	aM = D
	goto aw
ax:
	m.G0 = l + 32
	aT = O
	goto h
az:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	cL = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = cL
	ae = l + 16
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5083(m, ad, 27762944, ae)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cN = m.G1
	if cN == aO {
		aP = ad
		aQ = ae
		aR = aN
		aS = aO
		goto i
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if af != 0 {
		goto aF
	}
	aU = 64
aG:
	aV = -9
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	aW = 2
	ag = aW
	n = aU
	y = K & aV
	z = base.B2i32(c&aV == aW)
	goto A
aF:
	aU = 0
	goto aG
B:
	if z != 0 {
		o = ag
		ar = c
		goto d
	}
	c1 = base.B2i32(c == 0)
	if c == 0 {
		Q = c1
		goto c
	}
	aX = c & 3
	if aX != 0 {
		Q = aX
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	c2 = base.B2i32(aY&31 != 12)
	if aY&31 != 12 {
		Q = c2
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = c3 & -2
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 27753360 {
		goto aI
	}
	ai = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if ai != 0 {
		ah = ai
		goto aH
	}
	Q = ai
c:
	aj = Q
	goto C
aI:
	o = c
	ar = c
	goto d
D:
	ak = 0
	c5 = m.G1
	if c5 == 2 {
		goto aJ
	}
	d = c
	aZ = ak
	a0 = ak
aK:
	dd = m.G1
	if dd == 2 {
		goto aL
	}
	E = ak
aM:
	dk = m.G1
	if dk == 0 {
		goto aN
	}
	R = aZ
	A = a0
aO:
	dm = m.G1
	if dm == 0 {
		goto aP
	}
	F = R
aQ:
	dp = m.G1
	if F != 0 {
		goto aR
	}
	a2 = 1
aS:
	if a2 != 0 {
		goto aT
	}
	G = F
aU:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(E == 1) != 0 {
		goto aV
	}
	an = d
aW:
	dx = m.G1
	if dx == 0 {
		goto aX
	}
	S = an
aY:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(E == 2) != 0 {
		goto aZ
	}
	a6 = S
a0:
	dB = m.G1
	if dB == 0 {
		goto a1
	}
	a7 = a6
a2:
	T = a7
	a8 = G
a3:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(E == 3) != 0 {
		goto a4
	}
	a9 = T
a5:
	dG = m.G1
	if dG == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dQ = m.G1
	if dQ == 1 {
		p = e
		q = aj
		r = c
		s = n
		t = y
		u = z
		v = 3
		goto a
	}
	ap = ba
	goto E
aJ:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(al)))
	db = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	d = da
	aZ = dc
	a0 = db
	goto aK
b:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = W
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = U
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = A
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 12
	ba = 0
	goto j
aL:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	E = dj
	goto aM
aN:
	dl = m.G0
	a1 = dl - 16
	m.G0 = a1
	R = base.B2i32(d == 0)
	A = a1
	goto aO
aP:
	if R != 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	if dn&31 == 5 {
		T = d
		a8 = R
		goto a3
	}
k:
	do = *(*int32)(unsafe.Add(a, _consts[108]))
	F = do
	goto aQ
aR:
	a2 = dp
	goto aS
aT:
	dq = m.G1
	a3 = 0
	if base.B2i32(dq == a3)|base.B2i32(E == a3) != 0 {
		goto a7
	}
	am = F
a8:
	dt = m.G1
	if dt == 0 {
		goto a9
	}
ba:
	G = am
	goto aU
a7:
	m.StepsLeft = b - 1
	dr = Fn10011(m, 25246870, 7)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		U = d
		V = F
		W = 0
		goto b
	}
	am = dr
	goto a8
a9:
	*(*int32)(unsafe.Add(a, _consts[108])) = am
	goto ba
aV:
	a4 = 0
	m.StepsLeft = b - 1
	dv = Fn11080(m, d, G, a4, a4, d)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	dw = m.G1
	if dw == a5 {
		U = d
		V = G
		W = a5
		goto b
	}
	an = dv
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = an
	S = A + 12
	goto aY
aZ:
	m.StepsLeft = b - 1
	dz = Fn9633(m, S)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		U = S
		V = G
		W = 2
		goto b
	}
	a6 = dz
	goto a0
a1:
	dC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	a7 = dC
	goto a2
a4:
	m.StepsLeft = b - 1
	dE = Fn5444(m, T)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		U = T
		V = a8
		W = 3
		goto b
	}
	a9 = dE
	goto a5
a6:
	m.G0 = A + 16
	ba = a9
	goto j
F:
	bb = 12
	bc = k + bb
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(bc))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(aq+bb)))
	if dS != 0 {
		goto bb
	}
	bd = 2
bc:
	be = bd
	bf = aq
	goto G
bb:
	bd = aq
	goto bc
H:
	H = ar
	bg = n
	goto I
J:
	bh = dT
	goto K
L:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(g == 4) != 0 {
		goto bd
	}
	as = H
be:
	dY = m.G1
	if dY == 0 {
		I = as
		goto P
	}
	X = as
	goto M
bd:
	m.StepsLeft = b - 1
	dW = Fn5408(m, J, o, H)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		p = e
		q = o
		r = H
		s = n
		t = y
		u = z
		v = 4
		goto a
	}
	as = dW
	goto be
N:
	m.StepsLeft = b - 1
	d0 = Fn5409(m, e, o, X)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		p = e
		q = o
		r = X
		s = n
		t = y
		u = z
		v = 5
		goto a
	}
	bi = d0
	goto O
Q:
	d3 = m.G0
	bj = 16
	at = d3 - bj
	m.G0 = at
	m.StepsLeft = b - 1
	bk = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bk
	d4 = *(*int32)(unsafe.Add(a, uint32(bk+8)))
	m.StepsLeft = b - 1
	d5 = Fn10846(m, d4)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + bj
	au = base.B2i32(base.B2i32(d5 != 0) == 0)
	goto R
S:
	bl = d6
	goto T
U:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 6) != 0 {
		goto bf
	}
bg:
	ea = m.G1
	if ea != 0 {
		goto bh
	}
	bm = 2
bi:
	bn = bm
	goto V
bf:
	m.StepsLeft = b - 1
	d8 = Fn4057(m, I)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		p = au
		q = o
		r = I
		s = n
		t = y
		u = z
		v = 6
		goto a
	}
	goto bg
bh:
	bm = I
	goto bi
W:
	m.G0 = k + 16
	m.StepsLeft = b
	return bn
}
func Fn5516(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a2, bY, bZ, b0, b1, b2, ap, b3, b4, b5, a3, e, a4, b6, b7, b8 int32
	var b9, ca, cb, cc, g, cd, ce, aq, c, ar, cf, a5, cg, ch, u, ci int32
	var a6, cj, a7, ck, cl, as, cm, v, cn, at, co, cp, cq, cr, cs, w int32
	var ct, cu, cv, cw, cx, O, au, av, aw, ax, cy, cz, cA, cB, cC, cD int32
	var cE, cF, a8, a9, cG, cH, ba, cI, cJ, cK, cL, cM, cN, cO, x, cP int32
	var cQ, cR, bb, bc, cS, P, cT, cU, ay, cV, cW, cX, cY, cZ, bd, c0 int32
	var c1, Q, be, c2, c3, c4, c5, c6, c7, c8, bf, c9, bg, l, bh, da int32
	var db, dc, bi, dd, de, az, df, bj, dg, dh, di, dj, dk, dl, dm, bk int32
	var dn, do, dp, bl, dq, bm, dr, ds, bn, R, aA, dt, S, du, dv, dw int32
	var dx, dy, T, dz, dA, dB, dC, d, bo, bp, y, dD, dE, dF, dG, dH int32
	var dI, dJ, p, dK, dL, bq, br, U, aB, dM, bs, aC, dN, bt, dO, dP int32
	var f, dQ, V, dR, W, bu, bv, z, aD, dS, dT, bw, dU, A, dV, dW int32
	var dX, X, Y, dY, dZ, d0, bx, n, q, r, s, d1, d2, d3, Z, d4 int32
	var d5, d6, by, d7, B, C, D, E, F, d8, d9, ea, eb, ec, ed, aa int32
	var ee, ef, eg, bz, eh, aE, ei, ab, ac, t, ej, ad, ek, el, em, en int32
	var eo, aF, ep, eq, er, G, bA, bB, es, et, eu, ev, ew, ex, ey, H int32
	var ez, eA, bC, bD, o, bE, I, eB, eC, eD, bF, eE, eF, aG, eG, ae int32
	var eH, J, eI, eJ, bG, eK, af, eL, bH, eM, ag, eN, eO, eP, aH, eQ int32
	var aI, eR, eS, eT, ah, ai, aj, eU, eV, eW, eX, eY, eZ, aJ, e0, e1 int32
	var e2, bI, e3, aK, e4, ak, e5, e6, e7, aL, e8, al, e9, fa, am, fb int32
	var aM, fc, fd, fe, ff, fg, K, fh, fi, fj, fk, fl, aN, aO, an, bJ int32
	var bK, fm, fn, fo, fp, fq, fr, fs, bL, ft, fu, aP, bM, fv, fw, fx int32
	var aQ, aR, fy, bN, fz, fA, bO, fB, fC, fD, fE, fF, fG, fH, L, fI int32
	var fJ, fK, bP, fL, N, fM, bQ, fN, fO, aS, bR, fP, bS, bT, fQ, fR int32
	var fS, aT, aU, fT, fU, fV, fW, fX, fY, aV, fZ, f0, f1, ao, aW, aX int32
	var f2, f3, f4, f5, f6, f7, f8, aY, f9, bU, ga, gb, aZ, gc, bV, gd int32
	var ge, bW, bX, gf, gg, gh, gi, gj, gk, a0, gl, gm, gn, gp, gq, h int32
	var i, j, k, gr, gs, gt, gu, gv, gw, a1, gx, gy, gz int32
	a2 = 0
	bY = m.G1
	if bY == 2 {
		goto n
	}
	a3 = l0
	e = l1
	a4 = a2
o:
	b6 = m.G1
	if b6 == 2 {
		goto p
	}
	g = a2
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	c = a3
	ar = a4
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	u = ar
u:
	ci = m.G1
	if u != 0 {
		goto v
	}
	a6 = 1
w:
	if a6 != 0 {
		goto x
	}
	v = u
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	P = e
A:
	cT = m.G1
	if cT == 0 {
		goto B
	}
C:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	bm = P
E:
	dr = m.G1
	if dr == 0 {
		goto F
	}
	bn = bm
G:
	R = bn
	aA = v
H:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aE = R
J:
	ei = m.G1
	if ei == 0 {
		goto K
	}
	ac = aE
	t = aA
L:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	aK = ac
N:
	e4 = m.G1
	if e4 == 0 {
		goto O
	}
	ak = aK
P:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
	aL = ak
R:
	e8 = m.G1
	if e8 != 0 {
		goto S
	}
	al = base.B2i32(aL == -1)
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
	am = al
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	N = t
X:
	fM = m.G1
	if fM == 0 {
		goto Y
	}
	bS = am
	bT = N
Z:
	fQ = m.G1
	if fQ == 0 {
		goto aa
	}
	aT = c
	aU = bS
ab:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(g == 7) != 0 {
		goto ac
	}
ad:
	gq = m.G1
	if gq == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a3 = b3
	e = b5
	a4 = b4
	goto o
a:
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = k
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 4
	gw = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = h
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = j
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 12
	m.StepsLeft = b
	return 0
p:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	g = cc
	goto q
r:
	ce = m.G0
	aq = ce - 160
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+148)) = e
	c = aq
	ar = base.B2i32(e == 0)
	goto s
t:
	if ar != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	cg = base.B2i32(a5&31 == 5)
	if a5&31 == 5 {
		R = e
		aA = cg
		goto H
	}
e:
	ch = *(*int32)(unsafe.Add(a, _consts[108]))
	u = ch
	goto u
v:
	a6 = ci
	goto w
x:
	cj = m.G1
	a7 = 0
	if base.B2i32(cj == a7)|base.B2i32(g == a7) != 0 {
		goto af
	}
	as = u
ag:
	cm = m.G1
	if cm == 0 {
		goto ah
	}
ai:
	v = as
	goto y
af:
	m.StepsLeft = b - 1
	ck = Fn10011(m, 25246870, 7)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		h = c
		i = e
		j = u
		k = 0
		goto a
	}
	as = ck
	goto ag
ah:
	*(*int32)(unsafe.Add(a, _consts[108])) = as
	goto ai
z:
	at = 0
	co = m.G1
	if co == 2 {
		goto aj
	}
	O = e
	au = v
	av = at
	aw = at
	ax = e
ak:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto al
	}
	a8 = at
am:
	if base.B2i32(cy == 0)|base.B2i32(a8 == 0) != 0 {
		goto an
	}
	ba = O
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = 1
	cS = m.G1
	if cS == bc {
		h = c
		i = e
		j = v
		k = bc
		goto a
	}
	P = bb
	goto A
aj:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	cu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+16))
	O = ct
	au = cu
	av = cv
	aw = cw
	ax = cx
	goto ak
aq:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = a9
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(x))) = O
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ax
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	bb = 0
	goto f
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a8 = cF
	goto am
an:
	a9 = 0
	m.StepsLeft = b - 1
	cG = Fn10914(m, O, au, av, aw, ax, a9)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aq
	}
	ba = cG
	goto ao
ap:
	bb = ba
	goto f
B:
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	goto C
D:
	ay = 0
	cV = m.G1
	if cV == 2 {
		goto ar
	}
	Q = c
	be = ay
as:
	c2 = m.G1
	if c2 == 2 {
		goto at
	}
	bf = ay
au:
	c9 = m.G1
	if c9 == 0 {
		goto av
	}
	l = be
	bh = ay
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
ay:
	dc = m.G1
	bi = 0
	if base.B2i32(dc == bi)|base.B2i32(bf == bi) != 0 {
		goto az
	}
	az = l
aA:
	df = m.G1
	if df == 0 {
		goto aB
	}
aC:
	bj = az
aD:
	dg = m.G1
	if dg == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		h = c
		i = P
		j = v
		k = 2
		goto a
	}
	bm = bl
	goto E
ar:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 8
	cZ = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	Q = c0
	be = c1
	goto as
aF:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Q
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = l
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	bl = 0
	goto g
at:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bf = c8
	goto au
av:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	l = bg
	bh = base.B2i32(bg == 0)
	goto aw
ax:
	if bh != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if db&31 == 5 {
		bj = l
		goto aD
	}
h:
	goto ay
az:
	m.StepsLeft = b - 1
	dd = Fn7683(m, l, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		goto aF
	}
	az = dd
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	goto aC
aE:
	bl = bj
	goto g
F:
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = ds
	goto G
I:
	S = 0
	du = m.G1
	if du == 2 {
		goto aG
	}
	d = R
	bo = S
	bp = S
	y = S
aH:
	dD = m.G1
	if dD == 2 {
		goto aI
	}
	p = S
aJ:
	dK = m.G1
	if dK == 0 {
		goto aK
	}
	U = bo
	aB = bp
aL:
	dM = m.G1
	if U != 0 {
		goto aM
	}
	bs = 1
aN:
	aC = 0
	dN = m.G1
	if base.B2i32(dN == aC)|base.B2i32(p == aC) != 0 {
		goto aO
	}
	bt = aC
aP:
	if bt != 0 {
		goto aQ
	}
	f = aB
aR:
	dQ = m.G1
	if dQ != 0 {
		goto aS
	}
	V = base.B2i32(f&-3 == 0)
aT:
	dR = m.G1
	if dR == 0 {
		goto aU
	}
	z = V
	aD = y
aV:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(p == 1) != 0 {
		goto aW
	}
	A = aD
aX:
	dV = m.G1
	if dV == 0 {
		goto aY
	}
	X = z
	Y = f
aZ:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(p == 2) != 0 {
		goto a0
	}
	bx = d
a1:
	n = bx
	q = X
	r = Y
	s = A
c:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(p == 3) != 0 {
		goto a2
	}
	Z = n
a3:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(p == 4) != 0 {
		goto a4
	}
	by = Z
a5:
	d7 = m.G1
	if d7 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eh = m.G1
	if eh == 1 {
		h = c
		i = R
		j = aA
		k = 3
		goto a
	}
	aE = bz
	goto J
aG:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 16
	dy = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	dA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d = dz
	bo = dC
	bp = dB
	y = dA
	goto aH
b:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = F
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = E
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 16
	bz = 0
	goto i
aI:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	p = dJ
	goto aJ
aK:
	dL = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = 127
	br = int32(uint32(dL)>>22) & bq
	U = base.B2i32(br != bq)
	aB = br
	goto aL
aM:
	bs = dM
	goto aN
aO:
	bt = bs
	goto aP
aQ:
	m.StepsLeft = b - 1
	dO = Fn4608(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		B = d
		C = U
		D = aB
		E = y
		F = 0
		goto b
	}
	f = dO
	goto aR
aS:
	V = U
	goto aT
aU:
	if V != 0 {
		n = d
		q = V
		r = f
		s = y
		goto c
	}
	m.StepsLeft = b - 1
	W = Fn4664(m)
	a = m.M
	b = m.StepsLeft
	if W == f {
		n = d
		q = W
		r = f
		s = y
		goto c
	}
	m.StepsLeft = b - 1
	bu = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	bv = base.B2i32(bu == 0)
	if bu == 0 {
		n = d
		q = W
		r = f
		s = bv
		goto c
	}
	z = W
	aD = bv
	goto aV
aW:
	m.StepsLeft = b - 1
	dT = Fn9559(m, d)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dU = m.G1
	if dU == bw {
		B = d
		C = z
		D = f
		E = aD
		F = bw
		goto b
	}
	A = dT
	goto aX
aY:
	if A != 0 {
		n = d
		q = z
		r = f
		s = A
		goto c
	}
	m.StepsLeft = b - 1
	dW = Fn4615(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dX = Fn4615(m, z)
	a = m.M
	b = m.StepsLeft
	X = dX
	Y = dW
	goto aZ
a0:
	m.StepsLeft = b - 1
	dZ = Fn9584(m, d, Y, X)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		B = d
		C = X
		D = Y
		E = A
		F = 2
		goto b
	}
	bx = dZ
	goto a1
a2:
	m.StepsLeft = b - 1
	d2 = Fn5445(m, n)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		B = n
		C = q
		D = r
		E = s
		F = 3
		goto b
	}
	Z = d2
	goto a3
a4:
	m.StepsLeft = b - 1
	d5 = Fn9592(m, Z)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		B = Z
		C = q
		D = r
		E = s
		F = 4
		goto b
	}
	by = d5
	goto a5
a6:
	bz = by
	goto i
K:
	ab = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE
	ac = ab
	t = ab
	goto L
M:
	ad = 0
	ek = m.G1
	if ek == 2 {
		goto a7
	}
	G = ac
	bA = ad
	bB = ad
a8:
	es = m.G1
	if es == 2 {
		goto a9
	}
	H = ad
ba:
	ez = m.G1
	if ez == 0 {
		goto bb
	}
	o = bA
	bE = ad
	I = bB
bc:
	eB = m.G1
	if eB == 0 {
		goto bd
	}
be:
	eD = m.G1
	bF = 0
	if base.B2i32(eD == bF)|base.B2i32(H == bF) != 0 {
		goto bf
	}
	aG = o
bg:
	eG = m.G1
	if eG == 0 {
		goto bh
	}
bi:
	ae = aG
bj:
	eH = m.G1
	if eH != 0 {
		goto bk
	}
	J = I + 12
bl:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(H == 1) != 0 {
		goto bm
	}
	af = ae
bn:
	eL = m.G1
	if eL == 0 {
		goto bo
	}
	ag = af
bp:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(H == 2) != 0 {
		goto bq
	}
br:
	eP = m.G1
	if eP == 0 {
		goto bs
	}
	aH = ag
bt:
	eQ = m.G1
	if eQ == 0 {
		goto bu
	}
	aI = aH
bv:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(H == 3) != 0 {
		goto bw
	}
bx:
	eT = m.G1
	if eT == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e3 = m.G1
	if e3 == 1 {
		h = c
		i = ac
		j = t
		k = 4
		goto a
	}
	aK = bI
	goto N
a7:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	er = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	G = ep
	bA = eq
	bB = er
	goto a8
d:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aj
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ah
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = I
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	bI = 0
	goto j
a9:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	H = ey
	goto ba
bb:
	eA = m.G0
	bC = eA - 16
	m.G0 = bC
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	o = bD
	bE = base.B2i32(bD == 0)
	I = bC
	goto bc
bd:
	if bE != 0 {
		goto k
	}
	if o&3 != 0 {
		goto k
	}
	eC = *(*int32)(unsafe.Add(a, uint32(o)))
	if eC&31 == 5 {
		ae = o
		goto bj
	}
k:
	goto be
bf:
	m.StepsLeft = b - 1
	eE = Fn7683(m, o, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		ah = G
		ai = o
		aj = 0
		goto d
	}
	aG = eE
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(G))) = aG
	goto bi
bk:
	J = G
	goto bl
bm:
	m.StepsLeft = b - 1
	eJ = Fn9643(m, ae, J)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eK = m.G1
	if eK == bG {
		ah = J
		ai = ae
		aj = bG
		goto d
	}
	af = eJ
	goto bn
bo:
	if af != 0 {
		aH = af
		goto bt
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eM != 0 {
		aI = bH
		goto bv
	}
	ag = bH
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5083(m, ag, 25258371, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		ah = J
		ai = ag
		aj = 2
		goto d
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	m.G0 = I + 16
	bI = aH
	goto j
bw:
	m.StepsLeft = b - 1
	Fn5083(m, aI, 25221297, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		ah = J
		ai = aI
		aj = 3
		goto d
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	ak = c + 152
	goto P
Q:
	m.StepsLeft = b - 1
	e6 = Fn10216(m, 2811, ak, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		h = c
		i = ak
		j = t
		k = 5
		goto a
	}
	aL = e6
	goto R
S:
	al = aL
	goto T
U:
	if al != 0 {
		bS = al
		bT = t
		goto Z
	}
	fa = *(*int32)(unsafe.Add(a, _consts[109]))
	am = fa
	goto V
W:
	aM = 0
	fc = m.G1
	if fc == 2 {
		goto bz
	}
	aN = am
	aO = 152
	an = 27753448
	bJ = aM
	bK = aM
bA:
	fm = m.G1
	if fm == 2 {
		goto bB
	}
	bL = aM
bC:
	ft = m.G1
	if ft == 0 {
		goto bD
	}
	aQ = bJ
	aR = bK
bE:
	fy = m.G1
	bN = 0
	if base.B2i32(fy == bN)|base.B2i32(bL == bN) != 0 {
		goto bF
	}
	bO = an
bG:
	fB = m.G1
	if fB == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fL = m.G1
	if fL == 1 {
		h = c
		i = am
		j = t
		k = 6
		goto a
	}
	N = bP
	goto X
bz:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 20
	fg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	fi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	aN = fh
	aO = fi
	an = fj
	bJ = fl
	bK = fk
	goto bA
bI:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aQ
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 20
	bP = 0
	goto l
bB:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bL = fs
	goto bC
bD:
	fu = m.G0
	aP = fu - 16
	m.G0 = aP
	m.StepsLeft = b - 1
	bM = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bM
	fv = *(*int32)(unsafe.Add(a, uint32(bM+28)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv+12)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw+328)))
	aQ = fx
	aR = aP
	goto bE
bF:
	m.StepsLeft = b - 1
	fz = Fn5660(m, aQ, aN, aO, an)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bI
	}
	bO = fz
	goto bG
bH:
	m.G0 = aR + 16
	bP = bO
	goto l
Y:
	bQ = N + 20
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(N+16))))
	if fN&1 == 0 {
		goto bJ
	}
	aS = bQ
bK:
	bR = 144
	base.MemoryCopy(m, aS, c, bR)
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(aS+bR))) = uint8(fP)
	m.G0 = c + 160
	m.StepsLeft = b
	return N
bJ:
	fO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aS = fO
	goto bK
aa:
	fR = *(*int32)(unsafe.Add(a, _consts[104]))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+148))
	aT = fS
	aU = fR
	goto ab
ac:
	fU = m.G1
	if fU == 2 {
		goto bL
	}
	ao = 25187665
	aW = aU
	aX = aT
bM:
	f2 = m.G1
	if f2 == 2 {
		goto bN
	}
	aY = 0
bO:
	f9 = m.G1
	bU = 0
	if base.B2i32(f9 == bU)|base.B2i32(aY == bU) != 0 {
		goto bP
	}
	aZ = ao
bQ:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(aY == 1) != 0 {
		goto bR
	}
bS:
	ge = m.G1
	if ge == 0 {
		goto bT
	}
bU:
	gp = m.G1
	if gp == 1 {
		h = aT
		i = aU
		j = bT
		k = 7
		goto a
	}
	goto ad
bL:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 12
	fY = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ao = fZ
	aW = f0
	aX = f1
	goto bM
m:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = bX
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = bW
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = aX
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 12
	goto bU
bN:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	aY = f8
	goto bO
bP:
	m.StepsLeft = b - 1
	ga = Fn5219(m, ao, aW, aX)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		bW = ao
		bX = 0
		goto m
	}
	aZ = ga
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn5257(m, aZ)
	a = m.M
	b = m.StepsLeft
	bV = 1
	gd = m.G1
	if gd == bV {
		bW = aZ
		bX = bV
		goto m
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5647(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, at, au, av, aw, ax, g, ay, az, aA, aB, aC, h, F, G, H int32
	var I, aD, aE, aF, aG, aH, aI, aJ, J, aK, aL, e, r, aM, aN, l int32
	var n, K, L, N, O, aO, s, aP, P, Q, R, S, aQ, t, T, aR int32
	var U, aS, V, aT, aU, W, X, u, v, Y, aV, i, aW, aX, j, aY int32
	var aZ, Z, a0, a1, a2, a3, aa, a4, ab, ac, ad, ae, af, a5, a6, w int32
	var b, x, y, a7, o, z, a8, ag, a9, ba, ah, A, B, bb, ai, aj int32
	var bc, bd, C, ak, D, al, be, p, bf, q, bg, bh, am, bi, bj, bk int32
	var bl, an, bm, ao, bn, ap, aq, bo, bp, bq, d, br, ar, bs, bt, E int32
	var bu, as, bv, bw, bx, by, bz, bA, bB, k, bC, bD, bE int32
	f = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	h = l0
	F = f
	G = f
	H = f
	I = f
h:
	aD = m.G1
	if aD == 2 {
		goto i
	}
	J = f
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	w = F
	b = G
	x = H
	y = I
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	A = h
	B = x
n:
	bb = m.G1
	ai = 0
	if base.B2i32(bb == ai)|base.B2i32(J == ai) != 0 {
		goto o
	}
a:
	bd = m.G1
	if bd == 0 {
		goto p
	}
q:
	m.StepsLeft = c
	return
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = ay
	F = az
	G = aA
	H = aB
	I = aC
	goto h
r:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = aj
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 20
	m.StepsLeft = c
	return
i:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	J = aJ
	goto j
k:
	aL = m.G0
	e = aL - 48
	m.G0 = e
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	aM = *(*int32)(unsafe.Add(a, _consts[34]))
	if aM == r {
		goto s
	}
	V = r
t:
	aT = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(aT+16))))
	W = aU - 12
	if W != 0 {
		goto u
	}
v:
	X = *(*int32)(unsafe.Add(a, _consts[34]))
	if X == 0 {
		goto w
	}
	i = X
x:
	if i == 0 {
		j = i
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, _consts[35]))
	if aW != 0 {
		j = i
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i+328)))
	ac = aX
y:
	ad = ac + 16
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	af = 8
	a5 = ae | af
	*(*uint16)(unsafe.Add(a, uint32(ad))) = uint16(a5)
	a6 = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	w = ae & af
	b = e
	x = base.B2i32(a6&64 == 0)
	y = V
	goto l
s:
	aN = m.G0
	l = aN - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, _consts[33]))
	K = *(*int32)(unsafe.Add(a, _consts[34]))
	if K != 0 {
		s = K
		goto c
	}
	m.StepsLeft = c - 1
	L = Fn11158(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if O == N {
		s = N
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(O+12)))
	s = aO
c:
	aP = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if s != aP {
		goto z
	}
A:
	T = n + 48
	aR = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aR + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	*(*int32)(unsafe.Add(a, uint32(e+4))) = U
	m.G0 = l + 16
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = aS
	goto t
z:
	P = *(*int32)(unsafe.Add(a, _consts[34]))
	if P != 0 {
		t = P
		goto d
	}
	m.StepsLeft = c - 1
	Q = Fn11158(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	if S == R {
		t = R
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(S+12)))
	t = aQ
d:
	m.StepsLeft = c - 1
	Fn10098(m, n+40)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n+44))) = t
	goto A
u:
	base.MemoryFill(m, h+12, int32(0), W)
	goto v
b:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if aY == 1 {
		goto B
	}
C:
	if j == 0 {
		goto D
	}
	aa = j + 328
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a4
F:
	ac = ab
	goto y
w:
	u = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	v = 0
	if u == v {
		j = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u+28)))
	if Y == 0 {
		j = v
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	i = aV
	goto x
B:
	aZ = *(*int32)(unsafe.Add(a, _consts[33]))
	Z = aZ + 616
	a0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if a0 != 0 {
		aa = Z
		goto E
	}
	goto C
D:
	a1 = *(*int32)(unsafe.Add(a, _consts[33]))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+32)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+328)))
	ab = a3
	goto F
m:
	if x != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	z = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if z == 0 {
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(a8+16)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+526))))
	if a9&64 == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4194304
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	A = b + 4
	B = ag + 520
	goto n
o:
	aj = 0
	m.StepsLeft = c - 1
	Fn11523(m, A, B, aj)
	a = m.M
	c = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		goto r
	}
	goto a
p:
	if w == 0 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	bq = *(*int32)(unsafe.Add(a, _consts[34]))
	if bq == 0 {
		goto I
	}
J:
	m.G0 = b + 48
	goto q
G:
	C = 0
	ak = *(*int32)(unsafe.Add(a, _consts[34]))
	if ak == C {
		goto K
	}
	p = ak
L:
	if p != 0 {
		goto M
	}
N:
	q = p
e:
	bg = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if bg == 1 {
		goto O
	}
P:
	if q == 0 {
		goto Q
	}
	an = q + 328
R:
	bm = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bm
S:
	ap = ao
T:
	aq = ap + 16
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	bp = bo & 65527
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(bp)
	goto H
U:
	bn = *(*int32)(unsafe.Add(a, uint32(p+328)))
	ap = bn
	goto T
K:
	D = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if D == 0 {
		q = C
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(D+28)))
	if al == 0 {
		q = C
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(al+12)))
	p = be
	goto L
M:
	bf = *(*int32)(unsafe.Add(a, _consts[35]))
	if bf == 0 {
		goto U
	}
	goto N
O:
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	am = bh + 616
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if bi != 0 {
		an = am
		goto R
	}
	goto P
Q:
	bj = *(*int32)(unsafe.Add(a, _consts[33]))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+32)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	ao = bl
	goto S
I:
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	br = *(*int32)(unsafe.Add(a, uint32(d+184)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if br != ar {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+188)))
	bt = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if bs != bt {
		goto f
	}
	m.StepsLeft = c - 1
	Fn10117(m, d, ar)
	a = m.M
	c = m.StepsLeft
f:
	E = d + 48
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	as = bu - 1
	*(*int32)(unsafe.Add(a, uint32(E))) = as
	*(*int32)(unsafe.Add(a, uint32(b+4))) = as
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if bv == 0 {
		goto V
	}
W:
	goto J
V:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = c - 1
	Fn10099(m, d+40)
	a = m.M
	c = m.StepsLeft
	goto W
}
func Fn5788(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bd, be, bf, bg, bh, d, bi, bj, bk, bl, bm, bn, bo, bp, I int32
	var af, ag, J, ah, K, L, N, bq, br, bs, bt, bu, bv, bw, O, bx int32
	var by, ai, bz, bA, i, q, g, bB, r, bC, aj, j, bD, bE, bF, bG int32
	var bH, s, bI, bJ, bK, bL, t, ak, al, am, bM, bN, bO, bP, bQ, bR int32
	var bS, an, bT, bU, P, ao, ap, aq, ar, as, bV, u, bW, at, v, au int32
	var w, bX, av, bY, aw, ax, ay, az, aA, bZ, Q, R, b0, aB, S, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, x, b9, ca, cb, cc, aC, cd, aD, aE int32
	var aF, T, U, ce, aG, V, W, aH, aI, h, X, cf, cg, aJ, ch, k int32
	var y, ci, cj, ck, aK, aL, aM, Y, z, l, aN, cl, Z, aa, aO, cm int32
	var ab, ac, aP, A, ad, B, cn, n, C, co, cp, o, D, cq, cr, aQ int32
	var cs, ct, cu, cv, aR, cw, aS, aT, aU, E, F, aV, p, cx, aW, cy int32
	var cz, cA, cB, cC, aX, aY, aZ, cD, a0, G, a1, H, a2, cE, cF, cG int32
	var cH, e, cI, a3, cJ, cK, ae, cL, a4, cM, a5, a6, a7, a8, a9, ba int32
	var bb, bc, cN, cO, cP, cQ, cR, cS, f, cT, cU, cV int32
	var cW int64
	_, _ = cj, cA
	c = 0
	bd = m.G1
	if bd == 2 {
		goto j
	}
	I = c
	af = c
	ag = c
	J = c
	ah = c
	K = c
	L = c
	N = c
k:
	bq = m.G1
	if bq == 2 {
		goto l
	}
	O = c
m:
	bx = m.G1
	if bx == 0 {
		goto n
	}
	i = af
	q = ag
	g = ah
o:
	bB = m.G1
	if bB == 0 {
		goto p
	}
	r = q
q:
	bC = m.G1
	aj = 0
	if base.B2i32(bC == aj)|base.B2i32(O == aj) != 0 {
		goto r
	}
s:
	aC = r
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	aF = I
	T = aC
	U = L
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	aG = J
	V = N
x:
	W = aF
	aH = i
	aI = T
	h = aG
	X = K
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto z
	}
	k = aH
	y = aI
A:
	ci = m.G1
	if ci == 0 {
		goto B
	}
	E = W
	F = k
	aV = y
	p = X
C:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(O == 1) != 0 {
		goto D
	}
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	aX = E
	aY = F
	aZ = p
G:
	cD = m.G1
	if cD != 0 {
		goto H
	}
	a0 = h + 1
I:
	G = aX
	a1 = aY
	H = a0
	a2 = aZ
J:
	cE = m.G1
	if cE == 0 {
		goto K
	}
b:
	cG = m.G1
	if cG == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
j:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 32
	bh = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	I = bi
	af = bp
	ag = bj
	J = bk
	ah = bl
	K = bm
	L = bn
	N = bo
	goto k
c:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = bc
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bb
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 32
	m.StepsLeft = b
	return
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	O = bw
	goto m
n:
	by = m.G0
	ai = by - 16
	m.G0 = ai
	bz = *(*int32)(unsafe.Add(a, _consts[34]))
	bA = *(*int32)(unsafe.Add(a, _consts[33]))
	i = bA
	q = bz
	g = ai
	goto o
p:
	if q != 0 {
		aC = q
		goto t
	}
	r = g + 8
	goto q
r:
	j = 0
	bD = m.G1
	if bD == 2 {
		goto N
	}
	t = r
	ak = j
	al = j
	am = j
O:
	bM = m.G1
	if bM == 2 {
		goto P
	}
	an = j
Q:
	bT = m.G1
	if bT == 0 {
		goto R
	}
	at = j
	v = ak
	au = al
	w = am
S:
	bX = m.G1
	if bX == 0 {
		goto T
	}
	R = au
U:
	b0 = m.G1
	aB = 0
	if base.B2i32(b0 == aB)|base.B2i32(an == aB) != 0 {
		goto V
	}
d:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
e:
	cc = m.G1
	if cc == 1 {
		a5 = I
		a6 = i
		a7 = r
		a8 = J
		a9 = K
		ba = L
		bb = N
		bc = 0
		goto c
	}
	goto s
N:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = bI
	ak = bL
	al = bJ
	am = bK
	goto O
X:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = S
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = v
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	goto e
P:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	an = bS
	goto Q
R:
	bU = m.G0
	P = bU - 16
	m.G0 = P
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	ap = *(*int32)(unsafe.Add(a, _consts[34]))
	if ap != 0 {
		u = ap
		goto f
	}
	m.StepsLeft = b - 1
	aq = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aq
	ar = 0
	as = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if as == ar {
		u = ar
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(as+12)))
	u = bV
f:
	bW = *(*int32)(unsafe.Add(a, uint32(ao+44)))
	at = base.B2i32(u != bW)
	v = P
	au = u
	w = ao
	goto S
T:
	if at == 0 {
		goto Y
	}
	ax = *(*int32)(unsafe.Add(a, _consts[34]))
	if ax != 0 {
		Q = ax
		goto g
	}
	m.StepsLeft = b - 1
	ay = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ay
	az = 0
	aA = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	if aA == az {
		Q = az
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	Q = bZ
g:
	R = Q
	goto U
Y:
	av = w + 48
	bY = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bY + 1
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	goto d
V:
	S = 0
	m.StepsLeft = b - 1
	Fn11502(m, R, w, S, S, t)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto X
	}
	goto d
W:
	m.G0 = v + 16
	goto e
u:
	aD = i + 584
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = aE
	T = base.B2i32(aE == 0)
	U = aD
	goto v
w:
	if T != 0 {
		goto b
	}
	aG = 0
	V = i + 580
	goto x
z:
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	aJ = cg + h*12
	ch = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	k = aJ
	y = ch
	goto A
B:
	if y != 0 {
		aX = W
		aY = k
		aZ = X
		goto G
	}
	cj = 28506240
	ck = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = ck + 1
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	aL = *(*int32)(unsafe.Add(a, _consts[33]))
	aM = aL + 584
	Y = *(*int32)(unsafe.Add(a, uint32(aM)))
	if Y == 0 {
		ab = k
		ac = y
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(aL+580)))
	l = z
	aN = Y
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if cl != aK {
		goto aa
	}
	aa = Y - 1
	aO = aa*12 + z
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = cm
	cW = *(*int64)(unsafe.Add(a, uint32(aO)))
	*(*int64)(unsafe.Add(a, uint32(l))) = cW
	*(*int32)(unsafe.Add(a, uint32(aM))) = aa
	ab = aa
	ac = z
h:
	aP = *(*int32)(unsafe.Add(a, _consts[34]))
	if aP == 0 {
		goto ab
	}
	n = aP
	C = ab
ac:
	if n == 0 {
		o = n
		D = C
		goto a
	}
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	if co != 0 {
		o = n
		D = C
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n+328)))
	aT = C
	aU = cp
ad:
	E = aU
	F = aT
	aV = ac
	p = aK
	goto C
aa:
	Z = aN - 1
	if Z != 0 {
		l = l + 12
		aN = Z
		goto Z
	}
	ab = Z
	ac = z
	goto h
a:
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if cq == 1 {
		goto ae
	}
af:
	if o == 0 {
		goto ag
	}
	aR = o + 328
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cw
ai:
	aT = D
	aU = aS
	goto ad
ab:
	A = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	ad = 0
	if A == ad {
		o = ad
		D = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A+28)))
	if B == 0 {
		o = ad
		D = B
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B+12)))
	n = cn
	C = B
	goto ac
ae:
	cr = *(*int32)(unsafe.Add(a, _consts[33]))
	aQ = cr + 616
	cs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if cs != 0 {
		aR = aQ
		goto ah
	}
	goto af
ag:
	ct = *(*int32)(unsafe.Add(a, _consts[33]))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+32)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+328)))
	aS = cv
	goto ai
D:
	m.StepsLeft = b - 1
	Fn5785(m, E, p)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cy = m.G1
	if cy == aW {
		a5 = E
		a6 = F
		a7 = aV
		a8 = h
		a9 = p
		ba = U
		bb = V
		bc = aW
		goto c
	}
	goto E
F:
	cA = 28506240
	cB = *(*int32)(unsafe.Add(a, _consts[112]))
	*(*int32)(unsafe.Add(a, _consts[112])) = cB - 1
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	G = cC
	a1 = F
	H = h
	a2 = p
	goto J
H:
	a0 = h
	goto I
K:
	cF = base.B2i32(uint32(H) < uint32(G))
	if uint32(H) < uint32(G) {
		W = G
		aH = a1
		aI = cF
		h = H
		X = a2
		goto y
	}
	goto b
L:
	cH = *(*int32)(unsafe.Add(a, _consts[34]))
	if cH == 0 {
		goto aj
	}
ak:
	m.G0 = g + 16
	goto M
aj:
	e = *(*int32)(unsafe.Add(a, _consts[33]))
	cI = *(*int32)(unsafe.Add(a, uint32(e+184)))
	a3 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if cI != a3 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cK = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cJ != cK {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10117(m, e, a3)
	a = m.M
	b = m.StepsLeft
i:
	ae = e + 48
	cL = *(*int32)(unsafe.Add(a, uint32(ae)))
	a4 = cL - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4
	*(*int32)(unsafe.Add(a, uint32(g+8))) = a4
	cM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cM == 0 {
		goto al
	}
am:
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto am
}
func Fn5973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ar, as, at, au, av, g, aw, ax, ay, az, aA, aB, aC, c, i int32
	var e, ad, f, q, z, aD, aE, aF, aG, aH, aI, aJ, r, aK, A, aL int32
	var ae, af, aM, T, B, aN, U, d, aO, aP, ag, ah, aQ, C, V, aR int32
	var W, aS, aT, aU, j, aV, ai, X, Y, aj, ak, Z, aW, al, k, l int32
	var n, D, E, F, s, aX, am, aY, aZ, t, an, ao, o, a0, a1, a2 int32
	var G, H, a3, ap, a4, a5, u, v, w, I, a6, aa, a7, aq, a8, J int32
	var x, a9, ba, K, bb, bc, bd, y, be, bf, bg, ab, ac, bh, bi, bj int32
	var bk, L, N, O, P, Q, R, S, bl, bm, bn, bo, bp, bq, h, br int32
	var bs, bt int32
	var bu int64
	p = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	c = l0
	i = l1
	e = l2
	ad = p
	f = p
	q = p
	z = p
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	r = p
h:
	aK = m.G1
	if aK != 0 {
		goto i
	}
	A = base.B2i32(c == 0)
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	T = A
	B = z
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	D = T
	E = f
	F = q
	s = B
n:
	aX = m.G1
	am = 0
	if base.B2i32(aX == am)|base.B2i32(r == am) != 0 {
		goto o
	}
p:
	aZ = m.G1
	if aZ == 0 {
		u = D
		v = E
		w = F
		I = s
		goto c
	}
	t = D
	an = E
	ao = F
	o = s
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	G = an
	H = ao
s:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
w:
	u = t
	v = G
	w = H
	I = o
c:
	a6 = m.G1
	if a6 != 0 {
		goto x
	}
	aa = base.B2i32(i == 0)
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	J = aa
	x = I
A:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
	K = J
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
E:
	bd = m.G1
	if bd == 0 {
		goto F
	}
	y = K
G:
	be = m.G1
	if be == 0 {
		goto H
	}
	ab = e
	ac = u
I:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	bj = m.G1
	if bj == 0 {
		goto L
	}
d:
	bk = m.G1
	if bk == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c = aw
	i = ax
	e = ay
	ad = az
	f = aC
	q = aA
	z = aB
	goto f
b:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = P
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 28
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	r = aJ
	goto h
i:
	A = ad
	goto j
k:
	if A != 0 {
		u = A
		v = f
		w = q
		I = z
		goto c
	}
	ae = c & 3
	if ae != 0 {
		u = ae
		v = f
		w = q
		I = z
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(af)))
	T = af
	B = aM
	goto l
m:
	if B != 0 {
		t = T
		an = f
		ao = q
		o = B
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(U+16))))
	aO = base.B2i32(d&256 == 0)
	if d&256 == 0 {
		k = d
		l = f
		n = aO
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	ag = 0
	ah = base.B2i32(aP == ag)
	if ah == ag {
		goto N
	}
	aT = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = aT
		l = f
		n = ah
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	j = aU
O:
	bu = *(*int64)(unsafe.Add(a, uint32(j+8)))
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ai = base.I32_wrap_i64(int64(uint64(bu*base.I64_extend_i32_u(c-aV)) >> 48))
	X = int32(1) << (uint(ai) % 32)
	Y = j + int32(uint32(ai)>>3)&8188 + 1852
	aj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if X&aj != 0 {
		k = j
		l = X
		n = Y
		goto a
	}
	ak = int32(int64(X) | int64(aj))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ak
	Z = j + 24
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	al = aW + 1
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(al)
	k = Z
	l = ak
	n = al
a:
	D = k
	E = l
	F = n
	s = U
	goto n
N:
	aQ = base.B2i32(d&64 == 0)
	if d&64 == 0 {
		k = d
		l = f
		n = aQ
		goto a
	}
	C = 0
	V = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aR = *(*int32)(unsafe.Add(a, uint32(V+36)))
	W = base.B2i32(U != aR)
	aS = base.B2i32(base.B2i32(d&128 == C)&W == C)
	if base.B2i32(d&128 == C)&W == C {
		j = V
		goto O
	}
	k = V
	l = W
	n = aS
	goto a
o:
	m.StepsLeft = b - 1
	Fn5713(m, s, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		L = c
		N = e
		O = D
		P = E
		Q = F
		R = s
		S = 0
		goto b
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	G = a2
	H = a1
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32, int32))(m, c, H)
	a = m.M
	b = m.StepsLeft
	ap = 1
	a4 = m.G1
	if a4 == ap {
		L = c
		N = e
		O = t
		P = G
		Q = H
		R = o
		S = ap
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	goto w
x:
	aa = c
	goto y
z:
	if aa != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	J = a8
	x = aq
	goto A
B:
	if J != 0 {
		y = J
		goto G
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	K = ba
	goto C
D:
	m.StepsLeft = b - 1
	Fn5713(m, K, i)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		L = K
		N = e
		O = u
		P = v
		Q = w
		R = x
		S = 2
		goto b
	}
	goto E
F:
	m.StepsLeft = b
	return 0
H:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	bf = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	ab = bg
	ac = bf
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, int32))(m, i, ab)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		L = y
		N = ab
		O = ac
		P = v
		Q = w
		R = x
		S = 3
		goto b
	}
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	goto d
M:
	m.StepsLeft = b
	return 0
}
func Fn6328(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bO, bP, bQ, bR, bS, x, bT, bU, bV, bW, c, f, aI, h, bX int32
	var bY, bZ, b0, b1, b2, b3, g, b4, y, b5, b6, b7, z, b8, b9, aJ int32
	var ca, aK, cb, A, G, cc, aL, ab, cd, ce, cf, cg, ch, B, ci, cj int32
	var ck, cl, ac, ad, aM, aN, cm, cn, co, cp, cq, cr, cs, aO, ct, cu int32
	var ae, H, af, I, cv, aP, cw, cx, J, cy, aQ, cz, cA, cB, cC, cD int32
	var cE, C, cF, cG, cH, cI, cJ, cK, cL, ag, cM, aR, aS, aT, aU, aV int32
	var K, L, N, cN, aW, cO, i, cP, cQ, cR, cS, cT, j, cU, cV, cW int32
	var cX, cY, cZ, d, aX, ah, aY, aZ, a0, c0, c1, c2, c3, c4, c5, c6 int32
	var a1, c7, c8, c9, a2, a3, a4, da, ai, a5, aj, db, a6, a7, O, D int32
	var ak, a8, dc, dd, de, al, df, a9, dg, dh, di, ba, bb, dj, am, bc int32
	var dk, dl, dm, bd, dn, do, dp, dq, dr, ds, dt, du, k, dv, dw, dx int32
	var be, dy, dz, dA, bf, bg, dB, bh, bi, bj, P, Q, R, dC, bk, dD int32
	var l, dE, dF, dG, dH, dI, n, dJ, dK, dL, dM, dN, dO, e, bl, an int32
	var bm, bn, bo, dP, dQ, dR, dS, dT, dU, dV, bp, dW, dX, dY, bq, br int32
	var bs, dZ, ao, bt, ap, d0, bu, bv, S, E, aq, bw, d1, d2, d3, ar int32
	var d4, bx, d5, d6, d7, by, bz, d8, as, bA, d9, ea, eb, bB, ec, ed int32
	var ee, ef, eg, eh, ei, ej, o, ek, el, em, en, eo, ep, bC, bD, T int32
	var U, V, W, eq, bE, at, au, av, er, es, X, et, eu, ev, aw, ax int32
	var ay, az, ew, aA, ex, ey, ez, eA, eB, bF, eC, eD, bG, bH, eE, eF int32
	var eG, eH, eI, eJ, eK, bI, eL, eM, aB, bJ, aC, aD, eN, bK, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, bL, eW, eX, eY, eZ, e0, e1, aE, e2, e3 int32
	var e4, p, q, r, s, t, e5, e6, e7, e8, e9, fa, F, fb, fc, fd int32
	var fe, u, Y, ff, aF, fg, bM, bN, v, Z, aG, aH, w int64
	aa = 0
	bO = m.G1
	if bO == 2 {
		goto j
	}
	c = l0
	f = l1
	aI = aa
	h = aa
	u = 0
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	g = aa
m:
	b4 = m.G1
	if b4 != 0 {
		goto n
	}
	y = base.B2i32(c == 0)
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	z = y
q:
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	A = z
	G = h
	Y = u
s:
	cc = m.G1
	aL = 0
	if base.B2i32(cc == aL)|base.B2i32(g == aL) != 0 {
		goto t
	}
	v = Y
u:
	cJ = m.G1
	if cJ == 0 {
		goto v
	}
	K = f
	L = A
	N = G
w:
	cN = m.G1
	if N != 0 {
		goto x
	}
	aW = 1
y:
	if aW != 0 {
		goto z
	}
A:
	dA = m.G1
	if dA == 0 {
		goto B
	}
	P = K
	Q = L
	R = N
C:
	dC = m.G1
	if R != 0 {
		goto D
	}
	bk = 1
E:
	if bk != 0 {
		goto F
	}
G:
	ep = m.G1
	if ep == 0 {
		goto H
	}
	bD = c
I:
	T = bD
	U = P
	V = Q
	W = R
	Z = v
b:
	eq = m.G1
	if eq == 0 {
		goto J
	}
	bE = T
	at = U
	au = V
	av = W
	aG = Z
K:
	er = m.G1
	if er == 0 {
		goto L
	}
	X = bE
M:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	ev = m.G1
	if ev == 0 {
		goto P
	}
	aw = X
	ax = at
	ay = au
	az = av
	aH = aG
Q:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
S:
	e0 = m.G1
	if e0 == 0 {
		goto T
	}
	aE = aw
U:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	e4 = m.G1
	if e4 == 0 {
		goto X
	}
	m.StepsLeft = b
	return
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fe = *(*int64)(unsafe.Add(a, uint32(x)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bT
	f = bW
	aI = bU
	h = bV
	u = fe
	goto k
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = t
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = w
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 24
	m.StepsLeft = b
	return
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto m
n:
	y = aI
	goto o
p:
	if y != 0 {
		bE = c
		at = f
		au = y
		av = h
		aG = u
		goto K
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if b6 < 0 {
		aw = c
		ax = f
		ay = y
		az = h
		aH = u
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+56)))
	z = base.B2i32(b7 == 0)
	goto q
r:
	if z != 0 {
		T = c
		U = f
		V = z
		W = h
		Z = u
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	if b9&32 != 0 {
		T = c
		U = f
		V = z
		W = h
		Z = u
		goto b
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, _consts[104])) = aJ
	ca = *(*int32)(unsafe.Add(a, uint32(c+56)))
	aK = aJ - ca
	cb = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = cb
	G = aK
	Y = base.I64_extend_i32_s(aK)
	goto s
t:
	ab = 0
	cd = m.G1
	if cd == 2 {
		goto Y
	}
	ac = A
	aF = Y
	ad = 1
	aM = ab
	aN = ab
Z:
	cm = m.G1
	if cm == 2 {
		goto aa
	}
	aO = ab
ab:
	ct = m.G1
	if ct == 0 {
		goto ac
	}
	H = ad
	af = aM
	I = aN
ad:
	cv = m.G1
	aP = 0
	if base.B2i32(cv == aP)|base.B2i32(aO == aP) != 0 {
		goto ae
	}
	J = H
af:
	cy = m.G1
	if cy == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cI = m.G1
	if cI == 1 {
		p = c
		q = f
		r = A
		s = G
		w = Y
		t = 0
		goto a
	}
	v = bN
	goto u
Y:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	ff = *(*int64)(unsafe.Add(a, uint32(B)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+20))
	ac = ci
	aF = ff
	ad = cj
	aM = cl
	aN = ck
	goto Z
ah:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = af
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	bN = 0
	goto c
aa:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aO = cs
	goto ab
ac:
	cu = m.G0
	ae = cu - 16
	m.G0 = ae
	H = ad & 255
	af = ae + 8
	I = ae
	goto ad
ae:
	m.StepsLeft = b - 1
	cw = Fn12529(m, ac, aF, H, af)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ah
	}
	J = cw
	goto af
ag:
	if J != 0 {
		goto ai
	}
	fg = *(*int64)(unsafe.Add(a, uint32(I)+8))
	bM = fg
aj:
	m.G0 = I + 16
	bN = bM
	goto c
ai:
	if J == 76 {
		goto ak
	}
	aQ = J
al:
	*(*int32)(unsafe.Add(a, _consts[104])) = aQ
	bM = -1
	goto aj
ak:
	aQ = 70
	goto al
v:
	if 0 <= v {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, _consts[104]))
	if cK == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, _consts[104]))
	if cL == 70 {
		goto am
	}
	aS = A
	aT = G
an:
	if f == 0 {
		T = c
		U = f
		V = aS
		W = aT
		Z = v
		goto b
	}
d:
	*(*int64)(unsafe.Add(a, uint32(c+52))) = 0
	aU = c + 84
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	K = aU
	L = aV
	N = base.B2i32(aV == 0)
	goto w
am:
	ag = c + 12
	cM = *(*int32)(unsafe.Add(a, uint32(ag)))
	aR = cM | 32
	*(*int32)(unsafe.Add(a, uint32(ag))) = aR
	aS = ag
	aT = aR
	goto an
x:
	aW = cN
	goto y
z:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 1) != 0 {
		goto ao
	}
ap:
	dz = m.G1
	if dz == 0 {
		goto aq
	}
ar:
	goto A
ao:
	i = 0
	cP = m.G1
	if cP == 2 {
		goto as
	}
	d = L
	aX = i
	ah = i
	aY = i
	aZ = i
	a0 = i
at:
	c0 = m.G1
	if c0 == 2 {
		goto au
	}
	a1 = i
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	ai = aX
	a5 = ah
	aj = a0
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	a6 = ai
	a7 = a5
	O = aZ
az:
	D = a6
	ak = a7
	a8 = aY
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto aB
	}
	al = a8
aC:
	df = m.G1
	a9 = 0
	if base.B2i32(df == a9)|base.B2i32(a1 == a9) != 0 {
		goto aD
	}
aE:
	dh = m.G1
	if dh == 0 {
		goto aF
	}
e:
	dl = m.G1
	if dl == 0 {
		goto aG
	}
f:
	be = 1
	dy = m.G1
	if dy == be {
		p = c
		q = K
		r = L
		s = N
		w = v
		t = be
		goto a
	}
	goto ap
as:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	cV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = cU
	aX = cZ
	ah = cV
	aY = cW
	aZ = cX
	a0 = cY
	goto at
aH:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aj
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 24
	goto f
au:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a1 = c6
	goto av
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if c8 != 0 {
		goto aI
	}
	a3 = ah
aJ:
	a4 = d + 60
	da = *(*int32)(unsafe.Add(a, uint32(a4)))
	ai = base.B2i32(da <= 0)
	a5 = a3
	aj = a4
	goto ax
aI:
	c9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5847(m, c9, a2)
	a = m.M
	b = m.StepsLeft
	a3 = a2
	goto aJ
ay:
	if ai != 0 {
		goto e
	}
	a6 = 16
	a7 = 0
	O = d + 48
	goto az
aB:
	dd = *(*int32)(unsafe.Add(a, uint32(O)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+D-16)))
	al = de
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn10523(m, al)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto aH
	}
	goto aE
aF:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = di + D
	bb = *(*int32)(unsafe.Add(a, uint32(ba-12)))
	dj = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.StepsLeft = b - 1
	Fn5847(m, bb, dj-bb)
	a = m.M
	b = m.StepsLeft
	am = ak + 1
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	dk = base.B2i32(am < bc)
	if am < bc {
		D = D + 24
		ak = am
		a8 = dk
		goto aA
	}
	goto e
aG:
	dm = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bd = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5847(m, bd, dm-bd)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(d+48)))
	do = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5847(m, dn, do*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto ar
B:
	bf = c + 88
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg != 0 {
		goto aK
	}
aL:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c+100))) = bh
	*(*int64)(unsafe.Add(a, uint32(c+92))) = 0
	bi = c + 104
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	P = bi
	Q = bj
	R = base.B2i32(bj == bh)
	goto C
aK:
	dB = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn5847(m, bg, dB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	goto aL
D:
	bk = dC
	goto E
F:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 2) != 0 {
		goto aM
	}
aN:
	eo = m.G1
	if eo == 0 {
		goto aO
	}
aP:
	goto G
aM:
	l = 0
	dE = m.G1
	if dE == 2 {
		goto aQ
	}
	e = Q
	bl = l
	an = l
	bm = l
	bn = l
	bo = l
aR:
	dP = m.G1
	if dP == 2 {
		goto aS
	}
	bp = l
aT:
	dW = m.G1
	if dW == 0 {
		goto aU
	}
	ao = bl
	bt = an
	ap = bo
aV:
	d0 = m.G1
	if d0 == 0 {
		goto aW
	}
	bu = ao
	bv = bt
	S = bn
aX:
	E = bu
	aq = bv
	bw = bm
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto aZ
	}
	ar = bw
a0:
	d4 = m.G1
	bx = 0
	if base.B2i32(d4 == bx)|base.B2i32(bp == bx) != 0 {
		goto a1
	}
a2:
	d6 = m.G1
	if d6 == 0 {
		goto a3
	}
g:
	ea = m.G1
	if ea == 0 {
		goto a4
	}
h:
	en = m.G1
	if en == 1 {
		p = c
		q = P
		r = Q
		s = R
		w = v
		t = 2
		goto a
	}
	goto aN
aQ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 24
	dI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	dK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = dJ
	bl = dO
	an = dK
	bm = dL
	bn = dM
	bo = dN
	goto aR
a5:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ap
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 24
	goto h
aS:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bp = dV
	goto aT
aU:
	dX = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if dX != 0 {
		goto a6
	}
	br = an
a7:
	bs = e + 60
	dZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	ao = base.B2i32(dZ <= 0)
	bt = br
	ap = bs
	goto aV
a6:
	dY = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bq = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn5847(m, dY, bq)
	a = m.M
	b = m.StepsLeft
	br = bq
	goto a7
aW:
	if ao != 0 {
		goto g
	}
	bu = 16
	bv = 0
	S = e + 48
	goto aX
aZ:
	d2 = *(*int32)(unsafe.Add(a, uint32(S)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2+E-16)))
	ar = d3
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn10523(m, ar)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		goto a5
	}
	goto a2
a3:
	d7 = *(*int32)(unsafe.Add(a, uint32(S)))
	by = d7 + E
	bz = *(*int32)(unsafe.Add(a, uint32(by-12)))
	d8 = *(*int32)(unsafe.Add(a, uint32(by)))
	m.StepsLeft = b - 1
	Fn5847(m, bz, d8-bz)
	a = m.M
	b = m.StepsLeft
	as = aq + 1
	bA = *(*int32)(unsafe.Add(a, uint32(ap)))
	d9 = base.B2i32(as < bA)
	if as < bA {
		E = E + 24
		aq = as
		bw = d9
		goto aY
	}
	goto g
a4:
	eb = *(*int32)(unsafe.Add(a, uint32(e+44)))
	bB = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn5847(m, bB, eb-bB)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(e+48)))
	ed = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn5847(m, ec, ed*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5847(m, e, 108)
	a = m.M
	b = m.StepsLeft
	goto h
aO:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	goto aP
H:
	bC = c + 112
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = bC
	goto I
J:
	m.StepsLeft = b
	return
L:
	es = *(*int32)(unsafe.Add(a, _consts[38]))
	X = es
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, X, 25238680, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		p = X
		q = at
		r = au
		s = av
		w = aG
		t = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aA = 0
	ex = m.G1
	if ex == 2 {
		goto a8
	}
	bG = aA
	bH = aA
a9:
	eE = m.G1
	if eE == 2 {
		goto ba
	}
	bI = aA
bb:
	eL = m.G1
	if eL == 0 {
		goto bc
	}
	aC = bG
	aD = bH
bd:
	eN = m.G1
	bK = 0
	if base.B2i32(eN == bK)|base.B2i32(bI == bK) != 0 {
		goto be
	}
bf:
	eP = m.G1
	if eP == 0 {
		goto bg
	}
i:
	eZ = m.G1
	if eZ == 1 {
		p = aw
		q = ax
		r = ay
		s = az
		w = aH
		t = 4
		goto a
	}
	goto S
a8:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 8
	eB = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(bF)))
	eD = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = eD
	bH = eC
	goto a9
bh:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aD
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aC
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 8
	goto i
ba:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 4
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	bI = eK
	goto bb
bc:
	eM = m.G0
	aB = eM - 16
	m.G0 = aB
	m.StepsLeft = b - 1
	bJ = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bJ
	aC = bJ
	aD = aB
	goto bd
be:
	m.StepsLeft = b - 1
	Fn10210(m, aC)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bh
	}
	goto bf
bg:
	m.G0 = aD + 16
	goto i
T:
	e1 = *(*int32)(unsafe.Add(a, _consts[38]))
	aE = e1
	goto U
V:
	m.StepsLeft = b - 1
	Fn5083(m, aE, 27754832, 0)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		p = aE
		q = ax
		r = ay
		s = az
		w = aH
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aQ, aR, aS, aT, aU, j, aV, aW, aX, aY, aZ, a0, a1, w, Q int32
	var p, n, x, ao, q, a2, a3, a4, a5, a6, a7, a8, d, a9, ba, ap int32
	var e, bb, aq, bc, bd, c, be, y, bf, bg, bh, bi, bj, z, bk, bl int32
	var bm, bn, R, ar, as, at, bo, bp, bq, br, bs, bt, bu, S, bv, bw int32
	var T, U, bx, au, V, av, aw, ax, by, ay, r, W, s, A, X, B int32
	var bz, bA, az, bB, bC, bD, aA, aB, Y, C, Z, bE, D, aa, ab, bF int32
	var aC, bG, bH, aD, bI, aE, ac, bJ, ad, aF, bK, aG, E, bL, aH, aI int32
	var aJ, aK, bM, bN, bO, bP, bQ, bR, F, bS, bT, bU, t, aL, bV, G int32
	var bW, H, o, bX, bY, bZ, I, b0, J, b1, b2, b3, aM, b4, K, k int32
	var b5, b6, b7, L, b8, u, aN, b9, ca, ae, af, cb, cc, N, cd, ce int32
	var cf, aO, ag, ah, cg, ch, O, ci, cj, ck, aP, ai, aj, cl, cm, P int32
	var cn, co, cp, ak, al, am, cq, cr, an, cs, ct, cu, f, g, h, i int32
	var cv, cw, cx, cy, cz, cA, l, cB, cC, cD int32
	v = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	w = l0
	Q = l1
	p = l2
	n = l3
	x = v
	ao = v
	q = v
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	d = v
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	e = ao
l:
	bb = m.G1
	aq = 0
	if base.B2i32(bb == aq)|base.B2i32(d == aq) != 0 {
		goto m
	}
	c = w
n:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(d == 1) != 0 {
		goto o
	}
	G = x
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
	H = G
	o = q
r:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 2) != 0 {
		goto s
	}
	I = H
t:
	b0 = m.G1
	if b0 == 0 {
		goto u
	}
	J = I
v:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 3) != 0 {
		goto w
	}
	aM = J
x:
	b4 = m.G1
	if b4 == 0 {
		goto y
	}
	K = aM
	k = o
z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 4) != 0 {
		goto A
	}
	L = K
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	ae = L
	af = k
D:
	cb = m.G1
	if cb == 0 {
		goto E
	}
	N = c
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 5) != 0 {
		goto G
	}
H:
	cf = m.G1
	if cf == 0 {
		goto I
	}
	aO = N
	ag = ae
	ah = af
J:
	cg = m.G1
	if cg == 0 {
		goto K
	}
	O = aO
L:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(d == 6) != 0 {
		goto M
	}
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	aP = O
	ai = ag
	aj = ah
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	P = aP
R:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 7) != 0 {
		goto S
	}
T:
	cp = m.G1
	if cp == 0 {
		goto U
	}
	ak = P
	al = ai
	am = aj
d:
	cq = m.G1
	if cq == 0 {
		goto V
	}
	an = ak
W:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
Y:
	cu = m.G1
	if cu == 0 {
		goto Z
	}
	m.StepsLeft = b
	return
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(j)))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	w = aV
	Q = a1
	p = aW
	n = aX
	x = aY
	ao = aZ
	q = a0
	goto h
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = i
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = h
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 28
	m.StepsLeft = b
	return
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	d = a8
	goto j
k:
	ba = m.G0
	ap = ba - 16
	m.G0 = ap
	e = ap
	goto l
m:
	m.StepsLeft = b - 1
	bc = Fn6668(m, w)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		f = w
		g = x
		h = q
		i = 0
		goto a
	}
	c = bc
	goto n
o:
	y = 0
	bf = m.G1
	if bf == 2 {
		goto aa
	}
	R = c
	ar = y
	as = y
	at = y
ab:
	bo = m.G1
	if bo == 2 {
		goto ac
	}
	S = y
ad:
	bv = m.G1
	if bv == 0 {
		goto ae
	}
	T = ar
	U = at
af:
	bx = m.G1
	if U != 0 {
		goto ag
	}
	au = 1
ah:
	if au == 0 {
		E = T
		goto c
	}
	V = R
	av = T
	aw = as
	ax = U
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = m.G1
	if by == 0 {
		goto aj
	}
	s = V
	A = av
	X = aw
	B = ax
ak:
	bz = m.G1
	if bz == 0 {
		goto al
	}
am:
	bA = m.G1
	az = 0
	if base.B2i32(bA == az)|base.B2i32(S == az) != 0 {
		goto an
	}
ao:
	bC = m.G1
	if bC == 0 {
		goto ap
	}
aq:
	bD = m.G1
	if bD == 0 {
		goto ar
	}
	Y = A
	C = X
	Z = B
as:
	bE = m.G1
	if bE == 0 {
		goto at
	}
	ab = Y
au:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
aw:
	bH = m.G1
	if bH == 0 {
		goto ax
	}
	aD = ab
ay:
	bI = m.G1
	if bI == 0 {
		goto az
	}
	aG = aD
aA:
	E = aG
c:
	bL = m.G1
	if bL == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = 1
	bV = m.G1
	if bV == aL {
		f = c
		g = x
		h = q
		i = aL
		goto a
	}
	G = t
	goto p
aa:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 16
	bj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	bl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	R = bk
	ar = bl
	as = bn
	at = bm
	goto ab
e:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aK
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aI
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	t = 0
	goto b
ac:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = bu
	goto ad
ae:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	T = 1
	U = bw & 128
	goto af
ag:
	au = bx
	goto ah
aj:
	ay = 0
	r = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if r == 2 {
		E = ay
		goto c
	}
	if r == 0 {
		goto aC
	}
	if r&3 != 0 {
		goto aD
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W&2048 != 0 {
		goto aE
	}
	s = r
	A = ay
	X = W
	B = W&31 - 5
	goto ak
aC:
	t = 1
	goto b
aD:
	t = 1
	goto b
aE:
	t = 1
	goto b
al:
	switch B {
	case 0:
		E = A
		goto c
	default:
	case 7:
		goto aq
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5124(m, s, 25219213)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aH = A
		aI = X
		aJ = B
		aK = 0
		goto e
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	aA = *(*int32)(unsafe.Add(a, uint32(s+16)))
	aB = aA & -2
	Y = aB
	C = aA
	Z = aB
	goto as
at:
	D = Y
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27755056 {
		aD = D
		goto ay
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if aa != 0 {
		D = aa
		goto aF
	}
	ab = aa
	goto au
av:
	m.StepsLeft = b - 1
	Fn5123(m, Z, 27755056)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bG = m.G1
	if bG == aC {
		aH = ab
		aI = C
		aJ = Z
		aK = aC
		goto e
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	aE = s + 20
	ac = 1
	if C&ac == 0 {
		goto aG
	}
	ad = aE
aH:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ad+8))))
	bK = base.B2i32(aF&128 == 0)
	if aF&128 == 0 {
		V = ad
		av = ac
		aw = C
		ax = bK
		goto ai
	}
	aG = ac
	goto aA
aG:
	bJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	ad = bJ
	goto aH
aB:
	t = E
	goto b
q:
	if G != 0 {
		ae = G
		af = q
		goto D
	}
	H = e + 12
	o = e + 8
	goto r
s:
	m.StepsLeft = b - 1
	bY = Fn6658(m, c, H, o)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = c
		g = H
		h = o
		i = 2
		goto a
	}
	I = bY
	goto t
u:
	if I == 0 {
		aO = c
		ag = I
		ah = o
		goto J
	}
	J = e + 4
	goto v
w:
	m.StepsLeft = b - 1
	b2 = Fn6658(m, c, J, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		f = c
		g = J
		h = o
		i = 3
		goto a
	}
	aM = b2
	goto x
y:
	K = e + 12
	k = e + 8
	goto z
A:
	m.StepsLeft = b - 1
	b6 = Fn6658(m, c, K, k)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		f = c
		g = K
		h = k
		i = 4
		goto a
	}
	L = b6
	goto B
C:
	if L == 0 {
		aP = c
		ai = L
		aj = k
		goto P
	}
	u = p + n
	if uint32(u) < uint32(p) {
		ak = c
		al = u
		am = k
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+4)))
	b9 = base.B2i32(uint32(aN) < uint32(u))
	if uint32(aN) < uint32(u) {
		ak = b9
		al = u
		am = k
		goto d
	}
	if n == 0 {
		goto f
	}
	if n == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryFill(m, p+ca, Q, n)
f:
	m.G0 = e + 16
	m.StepsLeft = b
	return
E:
	cc = *(*int32)(unsafe.Add(a, _consts[113]))
	N = cc
	goto F
G:
	m.StepsLeft = b - 1
	Fn5083(m, N, 25377136, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = N
		g = ae
		h = af
		i = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ch = *(*int32)(unsafe.Add(a, _consts[114]))
	O = ch
	goto L
M:
	m.StepsLeft = b - 1
	Fn5083(m, O, 25377432, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		f = O
		g = ag
		h = ah
		i = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[114]))
	P = cm
	goto R
S:
	m.StepsLeft = b - 1
	Fn5083(m, P, 25377527, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		f = P
		g = ai
		h = aj
		i = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	an = cr
	goto W
X:
	m.StepsLeft = b - 1
	Fn5083(m, an, 25376610, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		f = an
		g = al
		h = am
		i = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aR, aS, aT, aU, aV, h, aW, aX, aY, aZ, a0, a1, a2, a3, r int32
	var c, i, x, y, v, ag, ah, a4, a5, a6, a7, a8, a9, ba, e, bb int32
	var ai, K, w, bc, bd, f, be, aj, bf, bg, bh, bi, bj, bk, bl, s int32
	var bm, bn, bo, bp, bq, br, bs, ak, bt, al, bu, L, bv, am, an, bw int32
	var bx, by, bz, bA, bB, bC, ao, bD, bE, bF, bG, bH, N, bI, d, bJ int32
	var ap, bK, bL, bM, bN, bO, bP, bQ, bR, bS, z, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, aq, ar, b1, b2, as, b3, b4, b5, b6, b7, b8, at, b9 int32
	var ca, cb, cc, cd, au, av, ce, aw, A, cf, t, cg, ax, ch, O, g int32
	var ci, cj, ck, cl, cm, cn, co, cp, u, cq, cr, cs, ct, cu, cv, cw int32
	var ay, cx, az, cy, P, cz, aA, aB, cA, cB, cC, cD, cE, cF, cG, aC int32
	var cH, cI, cJ, cK, cL, Q, cM, B, cN, aD, aE, R, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, C, cW, cX, cY, cZ, c0, c1, c2, c3, aF, aG, c4 int32
	var c5, aH, c6, c7, c8, c9, da, db, aI, dc, dd, de, df, dg, aJ, dh int32
	var S, di, T, D, dj, E, U, F, V, dk, G, dl, dm, dn, W, do int32
	var dp, aK, X, Y, Z, aa, dq, dr, H, ds, dt, du, aL, ab, ac, ad int32
	var ae, dv, dw, I, dx, dy, dz, aM, aN, aO, aP, aQ, dA, dB, af, dC int32
	var dD, dE, j, k, l, n, o, p, dF, dG, dH, dI, dJ, dK, q, dL int32
	var dM, dN int32
	J = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	r = l0
	c = l1
	i = l2
	x = l3
	y = l4
	v = l5
	ag = J
	ah = J
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	e = J
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	K = ag
	w = ah
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	f = K
o:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(e == aj) != 0 {
		goto p
	}
	d = w
q:
	bJ = m.G1
	if bJ != 0 {
		goto r
	}
	if d != 0 {
		aK = r
		X = c
		Y = i
		Z = f
		aa = d
		goto s
	}
	ap = base.B2i32(f&1 == 0)
t:
	bK = m.G1
	if ap|bK != 0 {
		goto u
	}
	A = f >> 1
v:
	cf = m.G1
	if cf == 0 {
		goto w
	}
	t = i
x:
	cg = m.G1
	if cg == 0 {
		goto y
	}
	O = r
	g = A
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	B = O
B:
	cN = m.G1
	if cN == 0 {
		goto C
	}
	R = B
D:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	S = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	T = S
	D = g
H:
	dj = m.G1
	if base.B2i32(dj == 0)&base.B2i32(uint32(c) < uint32(D)) != 0 {
		aM = T
		aN = c
		aO = t
		aP = D
		aQ = d
		goto I
	}
	E = T
	U = t
	F = D
	V = d
J:
	dk = m.G1
	if dk != 0 {
		goto K
	}
	G = c - F
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	W = E
N:
	do = m.G1
	if do == 0 {
		goto O
	}
	aK = W
	X = G
	Y = U
	Z = F
	aa = V
s:
	dq = m.G1
	if dq == 0 {
		goto P
	}
	H = aK
Q:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
S:
	du = m.G1
	if du == 0 {
		goto T
	}
	aL = H
	ab = X
	ac = Y
	ad = Z
	ae = aa
U:
	dv = m.G1
	if dv == 0 {
		goto V
	}
	I = aL
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	dz = m.G1
	if dz == 0 {
		goto Z
	}
	aM = I
	aN = ab
	aO = ac
	aP = ad
	aQ = ae
I:
	dA = m.G1
	if dA == 0 {
		goto aa
	}
	af = aM
ab:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 7) != 0 {
		goto ac
	}
ad:
	dE = m.G1
	if dE == 0 {
		goto ae
	}
	m.StepsLeft = b
	return
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 32
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = aW
	c = a3
	i = aX
	x = aY
	y = aZ
	v = a0
	ag = a1
	ah = a2
	goto i
a:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = p
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = o
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 32
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	e = ba
	goto k
l:
	ai = 0
	K = ai
	w = base.B2i32(ai < i)
	goto m
n:
	if w != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(x)))
		f = bd
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	E = r
	U = i
	F = K
	V = w
	goto J
p:
	bf = m.G1
	if bf == 2 {
		goto af
	}
	s = f
ag:
	bm = m.G1
	if bm == 2 {
		goto ah
	}
	ak = 0
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	L = s
ak:
	bv = m.G1
	am = 0
	if base.B2i32(bv == am)|base.B2i32(ak == am) != 0 {
		goto al
	}
am:
	bx = m.G1
	if bx == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		j = r
		k = c
		l = i
		n = f
		o = w
		p = 0
		goto a
	}
	d = N
	goto q
af:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	s = bl
	goto ag
ao:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = an
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + ao
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = L
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + ao
	N = 0
	goto b
ah:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ak = bs
	goto ai
aj:
	if s&1 != 0 {
		goto ap
	}
	if s == 0 {
		goto c
	}
	if s&2 != 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al&31 != 10 {
		goto c
	}
	N = base.B2i32(al&8192 == 0)
	goto b
ap:
	N = int32(uint32(s) >> 31)
	goto b
c:
	bu = *(*int32)(unsafe.Add(a, _consts[115]))
	L = bu
	goto ak
al:
	an = 0
	m.StepsLeft = b - 1
	Fn5083(m, L, 25219020, an)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto ao
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ap = d
	goto t
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto aq
	}
	aw = f
ar:
	A = aw
	goto v
aq:
	bM = m.G1
	if bM == 2 {
		goto as
	}
	z = f
at:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto au
	}
	aq = 0
av:
	if base.B2i32(bT == 0)|base.B2i32(aq == 0) != 0 {
		goto aw
	}
	as = z
ax:
	b3 = m.G1
	if b3 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	ce = m.G1
	if ce == av {
		j = r
		k = c
		l = i
		n = f
		o = d
		p = av
		goto a
	}
	aw = au
	goto ar
as:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	z = bS
	goto at
az:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + at
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = z
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + at
	au = 0
	goto f
au:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aq = b0
	goto av
aw:
	ar = 0
	m.StepsLeft = b - 1
	b1 = Fn7494(m, z, ar)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto az
	}
	as = b1
	goto ax
ay:
	au = as
	goto f
w:
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	t = base.B2i32(i == 1)
	goto x
y:
	if t != 0 {
		T = r
		D = A
		goto H
	}
	ax = x + 4
	ch = *(*int32)(unsafe.Add(a, uint32(ax)))
	O = ax
	g = ch
	goto z
A:
	cj = m.G1
	if cj == 2 {
		goto aA
	}
	u = g
aB:
	cq = m.G1
	if cq == 2 {
		goto aC
	}
	ay = 0
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	P = u
aF:
	cz = m.G1
	aA = 0
	if base.B2i32(cz == aA)|base.B2i32(ay == aA) != 0 {
		goto aG
	}
aH:
	cB = m.G1
	if cB == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cM = m.G1
	if cM == 1 {
		j = O
		k = c
		l = t
		n = g
		o = d
		p = 2
		goto a
	}
	B = Q
	goto B
aA:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	u = cp
	goto aB
aJ:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aB
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aC
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = P
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aC
	Q = 0
	goto d
aC:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ay = cw
	goto aD
aE:
	if u&1 != 0 {
		goto aK
	}
	if u == 0 {
		goto e
	}
	if u&2 != 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if az&31 != 10 {
		goto e
	}
	Q = base.B2i32(az&8192 == 0)
	goto d
aK:
	Q = int32(uint32(u) >> 31)
	goto d
e:
	cy = *(*int32)(unsafe.Add(a, _consts[115]))
	P = cy
	goto aF
aG:
	aB = 0
	m.StepsLeft = b - 1
	Fn5083(m, P, 25219020, aB)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aJ
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	if B != 0 {
		aL = B
		ab = c
		ac = t
		ad = g
		ae = d
		goto U
	}
	aD = 0
	aE = base.B2i32(g&1 == aD)
	if aE != aD {
		R = aE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = g >> 1
	m.StepsLeft = b
	return
E:
	cP = m.G1
	if cP == 2 {
		goto aL
	}
	C = g
aM:
	cW = m.G1
	cX = m.G1
	if cX == 2 {
		goto aN
	}
	aF = 0
aO:
	if base.B2i32(cW == 0)|base.B2i32(aF == 0) != 0 {
		goto aP
	}
	aH = C
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		j = R
		k = c
		l = t
		n = g
		o = d
		p = 3
		goto a
	}
	S = aJ
	goto F
aL:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	C = cV
	goto aM
aS:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = aG
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	aI = 4
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + aI
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = C
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aI
	aJ = 0
	goto g
aN:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	aF = c3
	goto aO
aP:
	aG = 0
	m.StepsLeft = b - 1
	c4 = Fn7494(m, C, aG)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aS
	}
	aH = c4
	goto aQ
aR:
	aJ = aH
	goto g
G:
	*(*int32)(unsafe.Add(a, uint32(v))) = S
	m.StepsLeft = b
	return
K:
	G = c
	goto L
M:
	m.StepsLeft = b - 1
	dm = Fn6740(m, E)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = E
		k = G
		l = U
		n = F
		o = V
		p = 4
		goto a
	}
	W = dm
	goto N
O:
	dp = base.I32_div_u_s(G, W)
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	m.StepsLeft = b
	return
P:
	dr = *(*int32)(unsafe.Add(a, _consts[0]))
	H = dr
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5083(m, H, 25376793, 0)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = H
		k = X
		l = Y
		n = Z
		o = aa
		p = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	dw = *(*int32)(unsafe.Add(a, _consts[0]))
	I = dw
	goto W
X:
	m.StepsLeft = b - 1
	Fn5083(m, I, 25376768, 0)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		j = I
		k = ab
		l = ac
		n = ad
		o = ae
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	af = dB
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5083(m, af, 25376561, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		j = af
		k = aN
		l = aO
		n = aP
		o = aQ
		p = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, f, z, g, A, i, j, e, U, V, W, X, aL, aM, aN int32
	var aO, aP, aQ, aR, l, aS, aT, Y, aU, aV, aW, aX, aY, aZ, o, p int32
	var h, k, B, C, a0, D, a1, I, q, a2, J, Z, a3, a4, K, aa int32
	var a5, a6, L, ab, a7, a8, ac, E, a9, N, ad, r, ba, ae, af, bb int32
	var bc, O, bd, ag, be, F, bf, ah, bg, ai, bh, bi, s, bj, aj, P int32
	var ak, al, am, an, Q, R, bk, G, bl, ao, bm, bn, t, bo, S, T int32
	var bp, ap, aq, ar, bq, as, br, bs, H, bt, at, au, u, v, w, x int32
	var y, bu, bv, bw, bx, by, bz, d, bA, bB, bC int32
	n = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	f = l0
	z = l1
	g = l2
	A = l3
	i = l4
	j = l5
	e = l6
	U = n
	V = n
	W = n
	X = n
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	l = n
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	o = z
	p = A
	h = U
	k = V
	B = W
	C = X
i:
	a0 = m.G1
	if a0 == 0 {
		goto j
	}
	r = B
k:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(l == ae) != 0 {
		goto l
	}
m:
	bc = m.G1
	if bc == 0 {
		F = r
		goto n
	}
	O = r
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	F = O
n:
	bf = m.G1
	if j != 0 {
		goto r
	}
	ah = 1
s:
	if ah != 0 {
		goto t
	}
	an = g
	Q = j
	R = e
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	G = an
w:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 3) != 0 {
		goto x
	}
	t = R
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	aq = G
	ar = Q
A:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 4) != 0 {
		goto B
	}
	H = f
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 44
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = aA
	z = aK
	g = aB
	A = aC
	i = aD
	j = aE
	e = aF
	U = aG
	V = aH
	W = aI
	X = aJ
	goto e
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = y
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = C
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 44
	m.StepsLeft = b
	return
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	l = aR
	goto g
h:
	aT = m.G0
	Y = aT - 32
	m.G0 = Y
	aU = *(*int32)(unsafe.Add(a, uint32(e+84)))
	aV = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aW = *(*int32)(unsafe.Add(a, uint32(aU+aV<<2-4)))
	aX = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aY
	p = aZ
	h = aW
	k = Y
	B = base.B2i32(g == 0)
	C = aX
	goto i
j:
	if B != 0 {
		O = B
		goto o
	}
	D = 0
	a1 = m.G0
	I = a1 - 16
	if 174 < uint32(h) {
		goto F
	}
	q = h
G:
	if q == 0 {
		N = D
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(a2) <= uint32(q) {
		N = D
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = J
	Z = J + 20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(J+16))))
	if a3&1 == 0 {
		goto H
	}
	K = Z
I:
	aa = int32(uint32(q) >> 9)
	a5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(a5) <= uint32(aa) {
		E = D
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = *(*int32)(unsafe.Add(a, uint32(a6+aa<<2)))
	if L == 0 {
		E = D
		goto c
	}
	ab = L + 20
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(L+16))))
	if a7&1 == 0 {
		goto J
	}
	ac = ab
K:
	E = ac + q&511<<3 + 8
c:
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = I + 12
	if E == 0 {
		goto L
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	N = a9
b:
	ad = N
M:
	r = ad
	goto k
F:
	q = int32(uint32(h) >> 4)
	goto G
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	K = a4
	goto I
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = a8
	goto K
L:
	ad = 0
	goto M
l:
	af = 1
	m.StepsLeft = b - 1
	Fn7085(m, f, C, g, r, i, e, af)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == af {
		u = g
		v = j
		w = e
		x = r
		y = 0
		goto a
	}
	goto m
p:
	m.StepsLeft = b - 1
	Fn6842(m, f, C, i, 0, e)
	a = m.M
	b = m.StepsLeft
	ag = 1
	be = m.G1
	if be == ag {
		u = g
		v = j
		w = e
		x = O
		y = ag
		goto a
	}
	goto q
r:
	ah = bf
	goto s
t:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(l == 2) != 0 {
		goto N
	}
	s = e
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	al = g
	am = j
Q:
	an = al
	Q = am
	R = s
	goto u
N:
	ai = 0
	m.StepsLeft = b - 1
	bh = Fn6794(m, f, p, o, 18, ai, ai)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		u = g
		v = j
		w = e
		x = F
		y = 2
		goto a
	}
	s = bh
	goto O
P:
	aj = i + 12
	P = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(s+8))) = P
	*(*int32)(unsafe.Add(a, uint32(aj))) = s
	ak = P + 4
	*(*int32)(unsafe.Add(a, uint32(ak))) = s
	al = ak
	am = P
	goto Q
v:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 7
	G = k + 16
	goto w
x:
	ao = 1
	m.StepsLeft = b - 1
	bm = Fn6797(m, f, p, o, 16, ao, G)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == ao {
		u = G
		v = Q
		w = R
		x = F
		y = 3
		goto a
	}
	t = bm
	goto y
z:
	S = i + 12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = T
	*(*int32)(unsafe.Add(a, uint32(S))) = t
	*(*int32)(unsafe.Add(a, uint32(T+4))) = t
	if h&1 != 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bp = Fn10019(m, h)
	a = m.M
	b = m.StepsLeft
	ap = bp
S:
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	aq = S
	ar = T
	goto A
R:
	ap = h<<8 | 14
	goto S
B:
	as = 1
	m.StepsLeft = b - 1
	br = Fn6797(m, f, p, o, 38, as, k)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == as {
		u = aq
		v = ar
		w = t
		x = F
		y = 4
		goto a
	}
	H = br
	goto C
D:
	at = i + 12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(H+8))) = au
	*(*int32)(unsafe.Add(a, uint32(at))) = H
	*(*int32)(unsafe.Add(a, uint32(au+4))) = H
	m.G0 = k + 32
	goto E
}
func Fn6939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ao, ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, aA, aB int32
	var q, i, P, k, Q, R, S, T, U, aC, aD, aE, aF, aG, aH, aI int32
	var l, aJ, r, G, H, c, j, V, I, aK, aL, s, aM, W, aN, X int32
	var aO, t, e, g, aP, aQ, Y, aR, aS, Z, u, aT, aa, J, aU, aV int32
	var n, aW, ab, ac, v, aX, aY, ad, aZ, K, a0, L, w, x, a1, a2 int32
	var y, a3, a4, ae, a5, a6, af, z, a7, ag, a8, a9, o, ba, ah, ai int32
	var N, bb, bc, bd, O, be, aj, ak, al, am, bf, A, B, p, bg, an int32
	var bh, C, D, E, F, bi, bj, bk, bl, bm, bn, f, bo, bp, bq int32
	h = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	q = l0
	i = l1
	P = l2
	k = l3
	Q = h
	R = h
	S = h
	T = h
	U = h
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	l = h
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	r = R
	G = T
	H = U
i:
	c = q
	j = P
	V = Q
	I = S
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = m.G1
	if aK == 0 {
		goto k
	}
	s = V
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	t = j
	e = s
	g = I
n:
	aP = m.G1
	if aP == 0 {
		goto o
	}
	u = t
p:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(l == aa) != 0 {
		goto q
	}
	n = u
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	v = n
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	K = v
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	L = K
	w = e
	x = g
x:
	a1 = m.G1
	if a1 == 0 {
		goto y
	}
	y = L
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	z = y
B:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	o = z
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	N = o
F:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	O = c
H:
	be = m.G1
	if O != 0 {
		goto I
	}
	aj = 1
J:
	if aj == 0 {
		goto a
	}
	ak = O
	al = w
	am = x
K:
	bf = m.G1
	if bf == 0 {
		goto L
	}
	A = ak
	B = al
	p = am
c:
	bg = m.G1
	if bg == 0 {
		goto M
	}
a:
	bh = m.G1
	if bh == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 36
	as = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = at
	i = aB
	P = au
	k = av
	Q = aw
	R = ax
	S = ay
	T = az
	U = aA
	goto e
b:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = F
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 36
	m.StepsLeft = b
	return 0
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	l = aI
	goto g
h:
	r = i + 12
	G = q + 8
	H = q + 4
	goto i
k:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	s = base.B2i32(aL&32512 != 256)
	goto l
m:
	if s != 0 {
		L = j
		w = s
		x = I
		goto x
	}
	W = j + 32
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	if aN != 0 {
		goto O
	}
	X = k
P:
	aO = *(*int32)(unsafe.Add(a, uint32(j+24)))
	t = aO
	e = X
	g = W
	goto n
O:
	X = 1
	goto P
o:
	if t != 0 {
		v = t
		goto t
	}
	if e != 0 {
		A = c
		B = e
		p = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(G)))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ - -64)))
	if Y != 0 {
		goto Q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR+36)))
	Z = aS
R:
	u = Z
	goto p
Q:
	Z = Y
	goto R
q:
	J = 0
	m.StepsLeft = b - 1
	aU = Fn6794(m, c, u, -1, 14, J, J)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		C = u
		D = e
		E = g
		F = J
		goto b
	}
	n = aU
	goto r
s:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(r))) = n
	ac = ab + 4
	*(*int32)(unsafe.Add(a, uint32(ac))) = n
	A = c
	B = ac
	p = g
	goto c
u:
	m.StepsLeft = b - 1
	aY = Fn6804(m, c, i, v, e)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aZ = m.G1
	if aZ == ad {
		C = v
		D = e
		E = g
		F = ad
		goto b
	}
	K = aY
	goto v
w:
	if K != 0 {
		A = c
		B = e
		p = g
		goto c
	}
	ak = c
	al = e
	am = g
	goto K
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(L+32)))
	y = a2
	goto z
A:
	if y != 0 {
		N = y
		goto F
	}
	if k != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(a4 - -64)))
	if ae != 0 {
		goto S
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+36)))
	af = a6
T:
	z = af
	goto B
S:
	af = ae
	goto T
C:
	ag = 0
	m.StepsLeft = b - 1
	a8 = Fn6794(m, c, z, -1, 14, ag, ag)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		C = z
		D = w
		E = x
		F = 2
		goto b
	}
	o = a8
	goto D
E:
	ah = i + 12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = o
	goto a
G:
	m.StepsLeft = b - 1
	bc = Fn6804(m, c, i, N, k)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		C = N
		D = w
		E = x
		F = 3
		goto b
	}
	O = bc
	goto H
I:
	aj = be
	goto J
L:
	m.StepsLeft = b
	return 0
M:
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if an != 0 {
		c = A
		j = an
		V = B
		I = p
		goto j
	}
	goto a
N:
	m.StepsLeft = b
	return 1
}
func Fn7254(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, d, aF, aG int32
	var aH, ag, e, bx, by, bz, bA, bB, bC, bD, f, bE, bF, aI, ah, ai int32
	var P, bG, bH, aJ, bI, bJ, aK, bK, bL, aL, Q, c, aj, bM, aM, R int32
	var k, y, bN, aN, aO, bO, bP, bQ, S, bR, T, bS, z, bT, bU, bV int32
	var bW, bX, U, bY, bZ, b0, b1, aP, aQ, V, aR, b2, b3, b4, b5, b6 int32
	var b7, b8, l, b9, aS, aT, ak, ca, W, n, al, cb, aU, cc, aV, cd int32
	var ce, A, cf, cg, aW, ch, am, ci, aX, cj, an, o, ck, aY, cl, cm int32
	var aZ, cn, ao, B, co, cp, cq, g, cr, cs, ct, cu, cv, cw, cx, ap int32
	var cy, C, D, E, cz, cA, cB, cC, cD, cE, X, cF, cG, cH, a0, a1 int32
	var cI, aq, cJ, a2, a3, cK, cL, a4, ar, as, cM, cN, Y, cO, a5, Z int32
	var aa, ab, cP, cQ, cR, F, a6, at, cS, a7, G, cT, H, cU, cV, cW int32
	var cX, cY, ac, cZ, c0, c1, c2, a8, a9, ad, ba, c3, c4, c5, c6, c7 int32
	var c8, c9, p, da, bb, bc, au, db, ae, q, av, dc, bd, dd, be, de int32
	var df, I, dg, dh, bf, di, aw, dj, bg, dk, ax, r, dl, bh, dm, dn int32
	var bi, do, ay, J, dp, dq, dr, h, ds, dt, du, dv, dw, dx, dy, az int32
	var dz, K, L, N, dA, dB, dC, dD, dE, dF, af, dG, dH, dI, bj, dJ int32
	var O, dK, dL, dM, aA, dN, bk, aB, aC, aD, aE, dO, dP, dQ, bl, s int32
	var t, u, v, w, dR, dS, dT, dU, dV, dW, x, dX, dY, dZ int32
	_, _, _, _ = cs, cv, dt, dw
	i = 0
	bm = m.G1
	if bm == 2 {
		goto l
	}
	d = l0
	aF = i
	aG = i
	aH = i
	ag = i
	e = i
m:
	bx = m.G1
	if bx == 2 {
		goto n
	}
	f = i
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	Q = aF
	c = aG
	aj = aH
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	R = Q
	k = aj
	y = ag
s:
	bN = m.G1
	aN = 0
	if base.B2i32(bN == aN)|base.B2i32(f == aN) != 0 {
		goto t
	}
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	S = R
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	T = S
y:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	aq = k
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
	a2 = T
	a3 = aq
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	a4 = a2
	ar = a3
	as = y
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	Y = a4
G:
	cO = m.G1
	if cO == 0 {
		goto H
	}
	Z = Y
	aa = ar
	ab = as
I:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
K:
	cR = m.G1
	if cR == 0 {
		goto a
	}
	F = Z
	a6 = aa
	at = ab
L:
	cS = m.G1
	if cS == 0 {
		goto M
	}
	G = a6
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	O = at
P:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	aA = F
R:
	dN = m.G1
	if dN == 0 {
		goto S
	}
	aB = aA
	aC = G
	aD = O
	aE = e
T:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
a:
	dQ = m.G1
	if dQ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d = br
	aF = bv
	aG = bw
	aH = bs
	ag = bt
	e = bu
	goto m
b:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = w
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(x))) = d
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	m.StepsLeft = b
	return 0
n:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	f = bD
	goto o
p:
	bF = m.G0
	aI = 16
	ah = bF - aI
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	P = *(*int32)(unsafe.Add(a, uint32(d+aI)))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if bG&12288 != 4096 {
		goto e
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if bH&12288 != 4096 {
		goto e
	}
	aJ = 16
	bI = *(*int32)(unsafe.Add(a, uint32(P+aJ)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ai+aJ)))
	if bI != bJ {
		goto e
	}
	aK = 12
	bK = *(*int32)(unsafe.Add(a, uint32(P+aK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ai+aK)))
	if bK == bL {
		aL = 6
		goto W
	}
e:
	aL = 0
W:
	Q = aL
	c = ah
	aj = P
	goto q
r:
	if Q != 0 {
		a4 = Q
		ar = aj
		as = ag
		goto E
	}
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aM
	R = c + 8
	k = c + 4
	y = c + 12
	goto s
t:
	aO = 0
	m.StepsLeft = b - 1
	Fn7303(m, d, aO, R, k, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		s = R
		t = k
		u = y
		v = e
		w = aO
		goto b
	}
	goto u
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = base.B2i32(bQ == 0)
	goto w
x:
	if S != 0 {
		a2 = S
		a3 = k
		goto C
	}
	T = d + 20
	goto y
z:
	z = 0
	bT = m.G1
	if bT == 2 {
		goto X
	}
	aP = z
	aQ = z
	V = z
	aR = z
Y:
	b2 = m.G1
	if b2 == 2 {
		goto Z
	}
	l = z
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
	W = aP
	n = aQ
	al = aR
ac:
	cb = m.G1
	if n != 0 {
		goto ad
	}
	aU = 1
ae:
	if aU != 0 {
		goto af
	}
	aX = W
ag:
	cj = m.G1
	if cj == 0 {
		goto ah
	}
	ao = aX
	B = V
ai:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 2) != 0 {
		goto aj
	}
	g = ao
ak:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto al
	}
am:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 4) != 0 {
		goto an
	}
ao:
	cx = m.G1
	if cx == 0 {
		goto ap
	}
aq:
	ap = g
f:
	cy = m.G1
	if cy == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a1 = 1
	cI = m.G1
	if cI == a1 {
		s = T
		t = k
		u = y
		v = e
		w = a1
		goto b
	}
	aq = a0
	goto A
X:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 16
	bX = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aP = bY
	aQ = b1
	V = bZ
	aR = b0
	goto Y
c:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = E
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = al
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	a0 = 0
	goto g
Z:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	l = b8
	goto aa
ab:
	aS = m.G0
	aT = 4096
	ak = aS - aT
	m.G0 = ak
	m.StepsLeft = b - 1
	ca = Fn12571(m, ak, aT)
	a = m.M
	b = m.StepsLeft
	W = aS
	n = ca
	al = ak
	goto ac
ad:
	aU = cb
	goto ae
af:
	cc = m.G1
	aV = 0
	if base.B2i32(cc == aV)|base.B2i32(l == aV) != 0 {
		goto as
	}
	A = W
at:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(l == 1) != 0 {
		goto au
	}
	am = A
av:
	ci = m.G1
	if ci == 0 {
		ap = am
		goto f
	}
	aX = am
	goto ag
as:
	m.StepsLeft = b - 1
	cd = Fn10600(m)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		C = W
		D = V
		E = 0
		goto c
	}
	A = cd
	goto at
au:
	m.StepsLeft = b - 1
	cg = Fn5301(m, 2628, A, 2629, A)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ch = m.G1
	if ch == aW {
		C = A
		D = V
		E = aW
		goto c
	}
	am = cg
	goto av
ah:
	m.StepsLeft = b - 1
	an = Fn12742(m, n)
	a = m.M
	b = m.StepsLeft
	o = *(*int32)(unsafe.Add(a, _consts[118]))
	if o == 0 {
		goto h
	}
	ck = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if an != ck {
		goto h
	}
	aY = o + 16
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	if cl&32 != 0 {
		goto aw
	}
	aZ = aY
ax:
	m.StepsLeft = b - 1
	cn = Fn12391(m, aZ, n, an)
	a = m.M
	b = m.StepsLeft
	if cn == 0 {
		ap = o
		goto f
	}
h:
	ao = o
	B = an
	goto ai
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = cm
	goto ax
aj:
	m.StepsLeft = b - 1
	cp = Fn9560(m, n, B)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		C = ao
		D = B
		E = 2
		goto c
	}
	g = cp
	goto ak
al:
	m.StepsLeft = b - 1
	cs = Fn9618(m, g)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		C = g
		D = B
		E = 3
		goto c
	}
	goto am
an:
	m.StepsLeft = b - 1
	cv = Fn8380(m, g)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		C = g
		D = B
		E = 4
		goto c
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, _consts[118])) = g
	goto aq
ar:
	m.G0 = al + 4096
	a0 = ap
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(T))) = aq
	goto a
D:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cL == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+20))) = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = 6
	goto a
F:
	cN = *(*int32)(unsafe.Add(a, uint32(d+20)))
	Y = cN
	goto G
H:
	switch Y {
	case 0:
		goto a
	default:
		F = Y
		a6 = ar
		at = as
		goto L
	case 6:
	}
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a5
	Z = c + 8
	aa = c + 4
	ab = c + 12
	goto I
J:
	m.StepsLeft = b - 1
	Fn7303(m, d, 3, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		s = Z
		t = aa
		u = ab
		v = e
		w = 2
		goto b
	}
	goto K
M:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	G = 2
	goto N
O:
	H = 0
	cU = m.G1
	if cU == 2 {
		goto ay
	}
	a8 = H
	a9 = H
	ad = H
	ba = H
az:
	c3 = m.G1
	if c3 == 2 {
		goto aA
	}
	p = H
aB:
	da = m.G1
	if da == 0 {
		goto aC
	}
	ae = a8
	q = a9
	av = ba
aD:
	dc = m.G1
	if q != 0 {
		goto aE
	}
	bd = 1
aF:
	if bd != 0 {
		goto aG
	}
	bg = ae
aH:
	dk = m.G1
	if dk == 0 {
		goto aI
	}
	ay = bg
	J = ad
aJ:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(p == 2) != 0 {
		goto aK
	}
	h = ay
aL:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 3) != 0 {
		goto aM
	}
aN:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(p == 4) != 0 {
		goto aO
	}
aP:
	dy = m.G1
	if dy == 0 {
		goto aQ
	}
aR:
	az = h
i:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dJ = m.G1
	if dJ == 1 {
		s = F
		t = G
		u = at
		v = e
		w = 3
		goto b
	}
	O = bj
	goto P
ay:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 16
	cY = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	a8 = cZ
	a9 = c2
	ad = c0
	ba = c1
	goto az
d:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = N
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(af))) = K
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = av
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 16
	bj = 0
	goto j
aA:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	p = c9
	goto aB
aC:
	bb = m.G0
	bc = 4096
	au = bb - bc
	m.G0 = au
	m.StepsLeft = b - 1
	db = Fn12571(m, au, bc)
	a = m.M
	b = m.StepsLeft
	ae = bb
	q = db
	av = au
	goto aD
aE:
	bd = dc
	goto aF
aG:
	dd = m.G1
	be = 0
	if base.B2i32(dd == be)|base.B2i32(p == be) != 0 {
		goto aT
	}
	I = ae
aU:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 1) != 0 {
		goto aV
	}
	aw = I
aW:
	dj = m.G1
	if dj == 0 {
		az = aw
		goto i
	}
	bg = aw
	goto aH
aT:
	m.StepsLeft = b - 1
	de = Fn10600(m)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		K = ae
		L = ad
		N = 0
		goto d
	}
	I = de
	goto aU
aV:
	m.StepsLeft = b - 1
	dh = Fn5301(m, 2628, I, 2629, I)
	a = m.M
	b = m.StepsLeft
	bf = 1
	di = m.G1
	if di == bf {
		K = I
		L = ad
		N = bf
		goto d
	}
	aw = dh
	goto aW
aI:
	m.StepsLeft = b - 1
	ax = Fn12742(m, q)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, _consts[118]))
	if r == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if ax != dl {
		goto k
	}
	bh = r + 16
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if dm&32 != 0 {
		goto aX
	}
	bi = bh
aY:
	m.StepsLeft = b - 1
	do = Fn12391(m, bi, q, ax)
	a = m.M
	b = m.StepsLeft
	if do == 0 {
		az = r
		goto i
	}
k:
	ay = r
	J = ax
	goto aJ
aX:
	dn = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = dn
	goto aY
aK:
	m.StepsLeft = b - 1
	dq = Fn9560(m, q, J)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		K = ay
		L = J
		N = 2
		goto d
	}
	h = dq
	goto aL
aM:
	m.StepsLeft = b - 1
	dt = Fn9618(m, h)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		K = h
		L = J
		N = 3
		goto d
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	dw = Fn8380(m, h)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		K = h
		L = J
		N = 4
		goto d
	}
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, _consts[118])) = h
	goto aR
aS:
	m.G0 = av + 4096
	bj = az
	goto j
Q:
	m.StepsLeft = b - 1
	dL = Fn9683(m, F, O)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		s = F
		t = G
		u = O
		v = e
		w = 4
		goto b
	}
	aA = dL
	goto R
S:
	if aA == 0 {
		goto aZ
	}
	bk = G
a0:
	aB = c + 8
	aC = bk
	aD = c + 4
	aE = c + 12
	goto T
aZ:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = O
	bk = 1
	goto a0
U:
	m.StepsLeft = b - 1
	Fn7303(m, d, aC, aB, aD, aE)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		s = aB
		t = aC
		u = aD
		v = aE
		w = 5
		goto b
	}
	goto a
V:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bl != 0 {
		goto a1
	}
a2:
	m.G0 = c + 16
	m.StepsLeft = b
	return 2
a1:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = bl
	goto a2
}
func Fn7779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aZ, a0, a1, a2, a3, z, a4, a5, a6, a7, d, e, am, an, a8 int32
	var a9, ba, bb, bc, bd, be, k, bf, bg, ao, ap, l, bh, aq, ar, q int32
	var bi, A, P, bj, Q, as, at, au, av, B, bk, bl, bm, bn, aw, ax int32
	var bo, ay, C, n, bp, bq, az, br, aA, bs, bt, aB, aC, bu, bv, bw int32
	var bx, by, aD, bz, bA, D, bB, R, r, bC, S, aE, bD, bE, T, aF int32
	var bF, bG, U, aG, bH, bI, aH, E, bJ, V, W, X, bK, aI, bL, bM int32
	var bN, bO, bP, F, bQ, bR, bS, bT, Y, Z, s, aJ, bU, bV, bW, bX int32
	var bY, bZ, b0, aK, b1, b2, aa, ab, b3, aL, b4, b5, aM, b6, b7, b8 int32
	var b9, ca, cb, cc, G, cd, ce, cf, aN, cg, ac, ch, ad, ci, cj, ck int32
	var cl, cm, ae, cn, co, cp, H, I, t, cq, cr, cs, ct, cu, cv, cw int32
	var f, cx, aO, af, cy, cz, J, cA, cB, aP, cC, c, cD, cE, u, cF int32
	var aQ, cG, cH, cI, aR, o, cJ, cK, ag, cL, aS, aT, K, cM, cN, cO int32
	var L, cP, v, ah, cQ, cR, cS, w, cT, cU, ai, cV, cW, cX, aj, cY int32
	var aU, aV, aW, cZ, c0, c1, aX, N, c2, g, h, i, j, c3, c4, c5 int32
	var c6, c7, c8, ak, c9, da, db, aY, dc, al, dd, de, df, dg, x, y int32
	var dh, di, dj, dk, dl, dm, O, dn, do, dp int32
	_, _, _ = bu, by, de
	p = 0
	aZ = m.G1
	if aZ == 2 {
		goto n
	}
	d = l0
	e = l1
	am = p
	an = p
o:
	a8 = m.G1
	if a8 == 2 {
		goto p
	}
	k = p
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	aq = p
	ar = p
	q = an
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	ay = l2
	C = aq
	n = am
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
w:
	bt = m.G1
	aB = 0
	if base.B2i32(bt == aB)|base.B2i32(k == aB) != 0 {
		goto x
	}
y:
	bw = m.G1
	if bw == 0 {
		goto g
	}
h:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
g:
	bA = m.G1
	if bA == 0 {
		goto A
	}
	X = d
B:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	ac = X
D:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
	al = ac
F:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(k == 4) != 0 {
		goto G
	}
c:
	dg = m.G1
	if dg == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d = a4
	e = a7
	am = a5
	an = a6
	goto o
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = y
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = q
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 16
	m.StepsLeft = b
	return 0
p:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	k = be
	goto q
r:
	bg = m.G0
	ao = bg - 16
	m.G0 = ao
	if e == 0 {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	l = e + 4
d:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	aq = l
	ar = base.B2i32(bh == 0)
	q = ao
	goto s
i:
	switch e {
	case 0:
		l = 28510868
		goto d
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if e&1 != 0 {
		goto K
	}
	ap = 28512348
L:
	l = ap
	goto d
J:
	l = 28510864
	goto d
I:
	l = 28510860
	goto d
K:
	ap = 28510796
	goto L
t:
	if ar != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	P = *(*int32)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d&14 == 2)&base.B2i32(174 < uint32(d)) == 0 {
		goto c
	}
	if A == 2 {
		goto e
	}
	if d&1 != 0 {
		goto M
	}
	m.StepsLeft = b - 1
	bj = Fn10019(m, d)
	a = m.M
	b = m.StepsLeft
	Q = bj
N:
	as = A + 12
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	au = 0
	av = au
	B = au
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at&8192 == 0 {
		goto P
	}
	bn = *(*int32)(unsafe.Add(a, uint32(B+as)))
	if Q == bn {
		goto e
	}
	aw = int32(uint32(at)>>15) & 127
Q:
	ax = av + 1
	if ax < aw {
		av = ax
		B = B + 4
		goto O
	}
	goto c
e:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	ay = bo & 32
	C = P + 16
	n = P
	goto u
M:
	Q = d<<8 | 14
	goto N
P:
	bk = *(*int32)(unsafe.Add(a, uint32(A+20)))
	bl = *(*int32)(unsafe.Add(a, uint32(B+bk)))
	if Q == bl {
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(as)))
	aw = bm
	goto Q
v:
	if ay == 0 {
		goto R
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if br != 45 {
		goto h
	}
	aA = az
S:
	bs = 35
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bs)
	goto w
R:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if bq == 45 {
		aA = C
		goto S
	}
	goto h
x:
	aC = 1
	m.StepsLeft = b - 1
	bu = Fn9583(m, n, 25385138, aC)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == aC {
		x = d
		y = 0
		goto b
	}
	goto y
z:
	m.StepsLeft = b - 1
	by = Fn9583(m, n, 25385095, 2)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bz = m.G1
	if bz == aD {
		x = d
		y = aD
		goto b
	}
	goto g
A:
	D = 0
	bB = m.G0
	R = bB - 16
	if 174 < uint32(d) {
		goto T
	}
	r = d
U:
	if r == 0 {
		V = D
		goto j
	}
	bC = *(*int32)(unsafe.Add(a, _consts[116]))
	if uint32(bC) <= uint32(r) {
		V = D
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	aE = S + 20
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(S+16))))
	if bD&1 == 0 {
		goto V
	}
	T = aE
W:
	aF = int32(uint32(r) >> 9)
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(bF) <= uint32(aF) {
		E = D
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = *(*int32)(unsafe.Add(a, uint32(bG+aF<<2)))
	if U == 0 {
		E = D
		goto k
	}
	aG = U + 20
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(U+16))))
	if bH&1 == 0 {
		goto X
	}
	aH = aG
Y:
	E = aH + r&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = R + 12
	if E == 0 {
		goto Z
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(E+4)))
	V = bJ
j:
	W = V
aa:
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	X = W
	goto B
T:
	r = int32(uint32(d) >> 4)
	goto U
V:
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	T = bE
	goto W
X:
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bI
	goto Y
Z:
	W = 0
	goto aa
C:
	aI = 0
	bL = m.G1
	if bL == 2 {
		goto ab
	}
	Y = n
	Z = 25333714
	s = q
	aJ = aI
ac:
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	aK = aI
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	ab = aJ
ag:
	b3 = m.G1
	aL = 0
	if base.B2i32(b3 == aL)|base.B2i32(aK == aL) != 0 {
		goto ah
	}
	aM = s
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cg = m.G1
	if cg == 1 {
		x = X
		y = 2
		goto b
	}
	ac = aN
	goto D
ab:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	bR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Y = bQ
	Z = bR
	s = bS
	aJ = bT
	goto ac
ak:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = Y
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aN = 0
	goto l
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aK = b0
	goto ae
af:
	b2 = m.G0
	aa = b2 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = s
	ab = aa
	goto ag
ah:
	m.StepsLeft = b - 1
	b4 = Fn9422(m, Y, Z, s)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ak
	}
	aM = b4
	goto ai
aj:
	m.G0 = ab + 16
	aN = aM
	goto l
E:
	ad = 0
	ci = m.G1
	if ci == 2 {
		goto al
	}
	H = e
	I = ad
	t = ad
am:
	cq = m.G1
	if cq == 2 {
		goto an
	}
	f = ad
ao:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(f == aO) != 0 {
		goto ap
	}
	J = H
aq:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto ar
	}
	c = J
as:
	cD = m.G1
	if cD == 0 {
		goto at
	}
	u = I
au:
	cF = m.G1
	if u != 0 {
		goto av
	}
	aQ = 1
aw:
	if aQ != 0 {
		goto ax
	}
	o = u
ay:
	cJ = m.G1
	if cJ == 0 {
		goto az
	}
	ag = t
aA:
	cL = m.G1
	if cL|ag == 0 {
		goto aB
	}
	K = ag
aC:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 3) != 0 {
		goto aD
	}
	L = o
aE:
	cP = m.G1
	if cP == 0 {
		goto aF
	}
	v = L
	ah = K
aG:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 4) != 0 {
		goto aH
	}
	w = ah
aI:
	cT = m.G1
	if cT == 0 {
		goto aJ
	}
	ai = v
aK:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 5) != 0 {
		goto aL
	}
	aj = ai
aM:
	cY = m.G1
	if aj != 0 {
		goto aN
	}
	aU = 1
aO:
	if aU == 0 {
		N = c
		goto f
	}
	aV = aj
	aW = w
aP:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 6) != 0 {
		goto aQ
	}
	aX = c
aR:
	N = aX
f:
	c2 = m.G1
	if c2 == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dc = m.G1
	if dc == 1 {
		x = ac
		y = 3
		goto b
	}
	al = aY
	goto F
al:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	H = cn
	I = cp
	t = co
	goto am
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = j
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = g
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = i
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	aY = 0
	goto m
an:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	f = cw
	goto ao
ap:
	af = 0
	m.StepsLeft = b - 1
	cy = Fn11018(m, H, 2865, af, af)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = H
		h = I
		i = t
		j = af
		goto a
	}
	J = cy
	goto aq
ar:
	m.StepsLeft = b - 1
	cB = Fn9611(m, J)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cC = m.G1
	if cC == aP {
		g = J
		h = I
		i = t
		j = aP
		goto a
	}
	c = cB
	goto as
at:
	m.StepsLeft = b - 1
	cE = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	u = cE
	goto au
av:
	aQ = cF
	goto aw
ax:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 2) != 0 {
		goto aT
	}
	aR = u
aU:
	o = aR
	goto ay
aT:
	m.StepsLeft = b - 1
	cH = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		g = c
		h = u
		i = t
		j = 2
		goto a
	}
	aR = cH
	goto aU
az:
	cK = *(*int32)(unsafe.Add(a, uint32(o+12)))
	ag = base.B2i32(cK != 1)
	goto aA
aB:
	m.StepsLeft = b - 1
	aS = Fn4605(m, o)
	a = m.M
	b = m.StepsLeft
	aT = base.B2i32(aS == 0)
	if aS == 0 {
		v = o
		ah = aT
		goto aG
	}
	K = aT
	goto aC
aD:
	m.StepsLeft = b - 1
	cN = Fn9559(m, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		g = c
		h = o
		i = K
		j = 3
		goto a
	}
	L = cN
	goto aE
aF:
	if L == 0 {
		aV = L
		aW = K
		goto aP
	}
	N = c
	goto f
aH:
	m.StepsLeft = b - 1
	cR = Fn4610(m, c)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = c
		h = v
		i = ah
		j = 4
		goto a
	}
	w = cR
	goto aI
aJ:
	cU = base.B2i32(v == w)
	if v == w {
		N = c
		goto f
	}
	ai = cU
	goto aK
aL:
	m.StepsLeft = b - 1
	cW = Fn9559(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		g = c
		h = ai
		i = w
		j = 5
		goto a
	}
	aj = cW
	goto aM
aN:
	aU = cY
	goto aO
aQ:
	m.StepsLeft = b - 1
	c0 = Fn9705(m, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		g = c
		h = aV
		i = aW
		j = 6
		goto a
	}
	aX = c0
	goto aR
aS:
	aY = N
	goto m
G:
	m.StepsLeft = b - 1
	de = Fn9672(m, n, al)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		x = al
		y = 4
		goto b
	}
	goto c
H:
	m.G0 = q + 16
	m.StepsLeft = b
	return 0
}
func Fn7802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bt, bu, bv, bw, bx, r, by, bz, bA, bB, bC, bD, bE, d, e int32
	var aC, aa, aD, p, s, bF, bG, bH, bI, bJ, bK, bL, f, bM, bN, aE int32
	var bO, E, q, bP, aF, bQ, bR, bS, bT, bU, aG, bV, bW, F, ab, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, aH, b5, b6, aI, b7, b8, b9, ca, cb int32
	var cc, cd, aJ, ce, cf, cg, aK, ch, c, ci, y, cj, aL, aM, ac, ck int32
	var cl, aN, cm, aO, cn, co, aP, cp, cq, aQ, t, z, cr, aR, cs, ct int32
	var cu, cv, cw, aS, cx, cy, G, aT, cz, ad, cA, cB, cC, cD, cE, cF int32
	var cG, cH, aU, cI, cJ, ae, cK, aV, cL, cM, af, cN, cO, cP, cQ, cR int32
	var cS, aW, cT, cU, cV, aX, cW, H, cX, cY, cZ, u, c0, c1, v, c2 int32
	var A, c3, aY, c4, c5, c6, c7, c8, ag, c9, da, db, I, ah, J, dc int32
	var dd, de, df, dg, dh, di, ai, dj, aZ, dk, dl, K, dm, a0, dn, do int32
	var a1, a2, dp, dq, dr, ds, dt, du, aj, dv, dw, dx, a3, dy, ak, dz int32
	var L, al, dA, a4, dB, dC, dD, dE, dF, a5, dG, dH, B, a6, dI, dJ int32
	var dK, dL, dM, dN, dO, a7, dP, dQ, am, dR, a8, dS, dT, a9, dU, dV int32
	var dW, dX, dY, dZ, d0, ba, d1, d2, d3, bb, d4, bc, C, N, d5, an int32
	var d6, d7, d8, d9, ea, ao, eb, ec, ed, ap, g, bd, ee, ef, eg, eh int32
	var ei, ej, ek, aq, el, em, ar, be, O, en, eo, ep, bf, eq, er, as int32
	var es, P, et, eu, bg, ev, bh, ew, bi, bj, ex, ey, ez, eA, eB, eC int32
	var at, eD, eE, eF, bk, eG, au, eH, bl, D, Q, eI, bm, av, eJ, bn int32
	var bo, R, S, eK, eL, eM, eN, eO, eP, aw, eQ, eR, eS, T, ax, ay int32
	var eT, eU, eV, eW, eX, eY, eZ, e0, bp, bq, e1, e2, br, e3, e4, e5 int32
	var e6, e7, e8, e9, az, fa, fb, fc, bs, fd, aA, fe, U, V, W, X int32
	var Y, Z, ff, fg, aB, fh, fi, fj, h, i, j, k, l, n, o, fk int32
	var fl, fm, fn, fo, fp, w, fq, fr, fs int32
	x = 0
	bt = m.G1
	if bt == 2 {
		goto o
	}
	d = l0
	e = l1
	aC = x
	aa = x
	aD = x
	p = x
	s = x
p:
	bF = m.G1
	if bF == 2 {
		goto q
	}
	f = x
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	E = aC
	q = aD
t:
	bP = m.G1
	aF = 0
	if base.B2i32(bP == aF)|base.B2i32(f == aF) != 0 {
		goto u
	}
	c = E
v:
	ci = m.G1
	if ci != 0 {
		goto w
	}
	y = base.B2i32(c == 0)
x:
	cj = m.G1
	if cj == 0 {
		goto y
	}
	ac = y
z:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
	aO = ac
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	t = aO
	z = s
D:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	H = p
F:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	u = z
H:
	c0 = m.G1
	if c0 == 0 {
		goto I
	}
	v = H
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	A = t
L:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	ak = c
N:
	dz = m.G1
	if dz == 0 {
		C = ak
		N = A
		goto O
	}
	L = ak
	al = A
P:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	bc = L
R:
	C = bc
	N = al
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
	au = e
T:
	eH = m.G1
	if eH == 0 {
		goto U
	}
	R = d
	S = au
V:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
	aA = C
X:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	U = R
	V = S
	W = aA
	X = N
	Y = v
	Z = u
c:
	ff = m.G1
	if ff == 0 {
		goto Z
	}
	aB = U
aa:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
ac:
	fj = m.G1
	if fj == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 28
	bx = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = by
	e = bE
	aC = bz
	aa = bA
	aD = bB
	p = bC
	s = bD
	goto p
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = o
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 28
	m.StepsLeft = b
	return 0
q:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto r
s:
	bN = m.G0
	aE = bN - 16
	m.G0 = aE
	bO = *(*int32)(unsafe.Add(a, _consts[119]))
	E = bO
	q = aE
	goto t
u:
	bQ = m.G1
	if bQ == 2 {
		goto ae
	}
	F = d
	ab = E
af:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto ag
	}
	aH = 0
ah:
	if base.B2i32(bX == 0)|base.B2i32(aH == 0) != 0 {
		goto ai
	}
	aI = F
aj:
	b7 = m.G1
	if b7 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		h = d
		i = e
		j = E
		k = aa
		l = p
		n = s
		o = 0
		goto a
	}
	c = aK
	goto v
ae:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	bW = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	F = bV
	ab = bW
	goto af
al:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = F
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ab
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aK = 0
	goto d
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aH = b4
	goto ah
ai:
	m.StepsLeft = b - 1
	b5 = Fn10707(m, F, ab, 2)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto al
	}
	aI = b5
	goto aj
ak:
	aK = aI
	goto d
w:
	y = aa
	goto x
y:
	if y != 0 {
		U = d
		V = e
		W = c
		X = y
		Y = p
		Z = s
		goto c
	}
	if c&3 != 0 {
		U = d
		V = e
		W = c
		X = y
		Y = p
		Z = s
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = base.B2i32(aL&31 != 5)
	if aL&31 != 5 {
		U = d
		V = e
		W = c
		X = aM
		Y = p
		Z = s
		goto c
	}
	ac = aM
	goto z
A:
	m.StepsLeft = b - 1
	cl = Fn5445(m, c)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cm = m.G1
	if cm == aN {
		h = d
		i = e
		j = c
		k = ac
		l = p
		n = s
		o = aN
		goto a
	}
	aO = cl
	goto B
C:
	co = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = co
	aP = c + 16
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cp&32 != 0 {
		goto am
	}
	aQ = aP
an:
	t = aQ
	z = q + 8
	goto D
am:
	cq = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cq
	goto an
E:
	aR = 0
	cs = m.G1
	if cs == 2 {
		goto ao
	}
	G = c
	aT = aR
ap:
	cz = m.G1
	if cz != 0 {
		goto aq
	}
	ad = 0
ar:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto as
	}
	aU = aR
at:
	if base.B2i32(cA == 0)|base.B2i32(aU == 0) != 0 {
		goto au
	}
	ae = G
av:
	cK = m.G1
	if cK == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cW = m.G1
	if cW == 1 {
		h = d
		i = e
		j = c
		k = t
		l = p
		n = z
		o = 2
		goto a
	}
	H = aX
	goto F
ax:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = G
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ad
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aX = 0
	goto e
ao:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aS)))
	cy = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	G = cx
	aT = cy
	goto ap
aq:
	ad = aT
	goto ar
as:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aU = cH
	goto at
au:
	m.StepsLeft = b - 1
	cI = Fn4608(m, G)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto ax
	}
	ae = cI
	goto av
aw:
	if ae < 0 {
		af = ad
		goto f
	}
	aV = ae & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[39]))
	if cL <= aV {
		af = 0
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aV<<4)+uint32(_consts[40])))
	af = cM
f:
	aX = af
	goto e
G:
	m.StepsLeft = b - 1
	cY = Fn5480(m, t, z, H)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = d
		i = e
		j = c
		k = t
		l = H
		n = z
		o = 3
		goto a
	}
	u = cY
	goto H
I:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	v = base.B2i32(c1 <= 0)
	goto J
K:
	if v != 0 {
		L = c
		al = t
		goto P
	}
	A = u - t
	goto L
M:
	aY = 0
	c4 = m.G1
	if c4 == 2 {
		goto ay
	}
	I = c
	ah = aY
	J = A
az:
	dc = m.G1
	if dc == 2 {
		goto aA
	}
	ai = aY
aB:
	dj = m.G1
	aZ = 0
	if base.B2i32(dj == aZ)|base.B2i32(ai == aZ) != 0 {
		goto aC
	}
	K = J
aD:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(ai == 1) != 0 {
		goto aE
	}
aF:
	do = m.G1
	if do == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dy = m.G1
	if dy == 1 {
		h = d
		i = e
		j = c
		k = A
		l = v
		n = u
		o = 4
		goto a
	}
	ak = a3
	goto N
ay:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	da = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	I = c9
	ah = da
	J = db
	goto az
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = a2
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = I
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = a1
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	a3 = 0
	goto g
aA:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ai = di
	goto aB
aC:
	m.StepsLeft = b - 1
	dk = Fn9656(m, I, ah, J)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		a1 = J
		a2 = 0
		goto h
	}
	K = dk
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn9636(m, K, I)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	dn = m.G1
	if dn == a0 {
		a1 = K
		a2 = a0
		goto h
	}
	goto aF
aG:
	a3 = K
	goto g
Q:
	a4 = 0
	dB = m.G1
	if dB == 2 {
		goto aH
	}
	B = L
	a6 = a4
aI:
	dI = m.G1
	if dI == 2 {
		goto aJ
	}
	a7 = a4
aK:
	dP = m.G1
	if dP == 0 {
		goto aL
	}
	am = a6
aM:
	dR = m.G1
	a8 = 0
	if base.B2i32(dR == a8)|base.B2i32(a7 == a8) != 0 {
		goto aN
	}
	a9 = B
aO:
	dU = m.G1
	if dU == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		h = d
		i = e
		j = L
		k = al
		l = v
		n = u
		o = 5
		goto a
	}
	bc = bb
	goto R
aH:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 8
	dF = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(a5)))
	dH = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	B = dG
	a6 = dH
	goto aI
aQ:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = am
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bb = 0
	goto i
aJ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	a7 = dO
	goto aK
aL:
	m.StepsLeft = b - 1
	dQ = Fn7640(m, B)
	a = m.M
	b = m.StepsLeft
	am = dQ
	goto aM
aN:
	m.StepsLeft = b - 1
	dS = Fn9575(m, am, B)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aQ
	}
	a9 = dS
	goto aO
aP:
	bb = a9
	goto i
S:
	an = 0
	d6 = m.G1
	if d6 == 2 {
		goto aR
	}
	ap = C
	g = e
	bd = an
aS:
	ee = m.G1
	if ee == 2 {
		goto aT
	}
	aq = an
aU:
	el = m.G1
	if el == 0 {
		goto aV
	}
	be = an
	O = bd
aW:
	en = m.G1
	if en == 0 {
		goto aX
	}
aY:
	ep = m.G1
	bf = 0
	if base.B2i32(ep == bf)|base.B2i32(aq == bf) != 0 {
		goto aZ
	}
	as = g
a0:
	es = m.G1
	if es == 0 {
		goto a1
	}
a2:
	P = as
a3:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(aq == 1) != 0 {
		goto a4
	}
	bh = P
a5:
	ew = m.G1
	if ew == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eG = m.G1
	if eG == 1 {
		h = d
		i = e
		j = C
		k = N
		l = v
		n = u
		o = 6
		goto a
	}
	au = bk
	goto T
aR:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 12
	ea = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ao)))
	ec = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	ap = eb
	g = ec
	bd = ed
	goto aS
k:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bj
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(at))) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = O
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	bk = 0
	goto j
aT:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	aq = ek
	goto aU
aV:
	em = m.G0
	ar = em - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = g
	be = base.B2i32(g == 0)
	O = ar
	goto aW
aX:
	if be != 0 {
		goto l
	}
	if g&3 != 0 {
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if eo&31 == 5 {
		P = g
		goto a3
	}
l:
	goto aY
aZ:
	m.StepsLeft = b - 1
	eq = Fn7683(m, g, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		bi = g
		bj = 0
		goto k
	}
	as = eq
	goto a0
a1:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	goto a2
a4:
	m.StepsLeft = b - 1
	eu = Fn9672(m, ap, P)
	a = m.M
	b = m.StepsLeft
	bg = 1
	ev = m.G1
	if ev == bg {
		bi = P
		bj = bg
		goto k
	}
	bh = eu
	goto a5
a6:
	m.G0 = O + 16
	bk = bh
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = au
	if d == 0 {
		goto m
	}
	if d&3 != 0 {
		goto m
	}
	D = d + 4
b:
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if Q == 0 {
		goto a7
	}
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if eI&8220 != 0 {
		goto a8
	}
	bn = Q
a9:
	bo = bn
ba:
	R = bo
	S = q + 12
	goto V
m:
	switch d {
	case 0:
		D = 28510868
		goto b
	default:
	case 2:
		goto bb
	case 6:
		goto bc
	}
	if d&1 != 0 {
		goto bd
	}
	bl = 28512348
be:
	D = bl
	goto b
bc:
	D = 28510864
	goto b
bb:
	D = 28510860
	goto b
bd:
	bl = 28510796
	goto be
a7:
	bo = 0
	goto ba
a8:
	bm = Q
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bm+20)))
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if eJ&8220 != 0 {
		bm = av
		goto bf
	}
	bn = av
	goto a9
W:
	eL = m.G1
	if eL == 2 {
		goto bg
	}
	T = 1
	ax = S
	ay = R
bh:
	eT = m.G1
	eU = m.G1
	if eU == 2 {
		goto bi
	}
	bp = 0
bj:
	if base.B2i32(eT == 0)|base.B2i32(bp == 0) != 0 {
		goto bk
	}
	br = T
bl:
	e3 = m.G1
	if e3 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fd = m.G1
	if fd == 1 {
		h = R
		i = S
		j = C
		k = N
		l = v
		n = u
		o = 7
		goto a
	}
	aA = bs
	goto X
bg:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 12
	eP = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	eR = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	T = eQ
	ax = eR
	ay = eS
	goto bh
bn:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = bq
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(az))) = T
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = ay
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	bs = 0
	goto n
bi:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bp = e0
	goto bj
bk:
	bq = 0
	m.StepsLeft = b - 1
	e1 = Fn7673(m, T, ax, ay, bq)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bn
	}
	br = e1
	goto bl
bm:
	bs = br
	goto n
Y:
	m.G0 = q + 16
	m.StepsLeft = b
	return aA
Z:
	fg = *(*int32)(unsafe.Add(a, _consts[115]))
	aB = fg
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5083(m, aB, 25246946, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = aB
		i = V
		j = W
		k = X
		l = Y
		n = Z
		o = 8
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, aF, c, H, I, J, K, L, N, O, P, Q, R, aG, aH, aI int32
	var aJ, aK, aL, aM, S, aN, T, U, V, W, l, o, v, w, x, i int32
	var n, y, g, p, aO, aP, q, aQ, aR, X, Y, Z, z, A, aS, aa int32
	var ab, aT, aU, B, aV, aW, ac, j, ad, aX, h, k, aY, C, aZ, ae int32
	var af, a0, a1, ag, ah, ai, D, a2, E, aj, F, r, s, a3, ak, G int32
	var al, a4, a5, a6, a7, am, a8, an, ao, t, u, a9, ap, ba, bb, bc int32
	var bd, be, bf, bg, e, bh, bi, bj int32
	f = 0
	aq = m.G1
	if aq == 2 {
		goto g
	}
	c = l0
	H = l1
	I = f
	J = f
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
	R = f
h:
	aG = m.G1
	if aG == 2 {
		goto i
	}
	S = f
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	V = I
	W = K
	l = N
	o = O
	v = P
	w = Q
	x = R
l:
	i = H
	n = V
	y = J
	g = W
	p = L
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = m.G1
	if aO == 0 {
		goto m
	}
	q = y
n:
	aQ = m.G1
	if aQ == 0 {
		goto o
	}
	A = q
p:
	aS = m.G1
	aa = 0
	if base.B2i32(aS == aa)|base.B2i32(S == aa) != 0 {
		goto q
	}
	B = n
r:
	aV = m.G1
	if aV == 0 {
		goto s
	}
	ac = B
t:
	j = ac
	ad = A
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	ah = j
	ai = ad
	D = p
w:
	a2 = m.G1
	if a2 == 0 {
		goto x
	}
	aj = ah
y:
	F = aj
	r = ai
	s = D
c:
	a3 = m.G1
	if a3 == 0 {
		goto z
	}
	an = F
	ao = l
A:
	t = an
	u = ao
a:
	a9 = m.G1
	if a9 == 0 {
		goto B
	}
C:
	ap = t
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 44
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = av
	H = aF
	I = aw
	J = ax
	K = ay
	L = az
	N = aA
	O = aB
	P = aC
	Q = aD
	R = aE
	goto h
F:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 44
	m.StepsLeft = b
	return 0
i:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	S = aM
	goto j
k:
	T = c + 40
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = U
	W = 0
	l = U
	o = T
	v = c + 44
	w = c + 240
	x = c + 32
	goto l
m:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	q = base.B2i32(uint32(aP) <= uint32(n))
	goto n
o:
	if q != 0 {
		z = q
		goto d
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	X = aR & 64
	if X != 0 {
		z = X
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = base.B2i32(uint32(Y) < 2)
	if uint32(Y) < 2 {
		j = n
		ad = Z
		goto u
	}
	z = Z
d:
	A = z
	goto p
q:
	ab = 1
	m.StepsLeft = b - 1
	aT = Fn8045(m, c, ab)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == ab {
		goto F
	}
	B = aT
	goto r
s:
	if B == 0 {
		aW = *(*int32)(unsafe.Add(a, uint32(o)))
		ac = aW
		goto t
	}
	m.StepsLeft = b
	return g
v:
	h = j + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if k == 13 {
		goto G
	}
	if i&2 == 0 {
		goto e
	}
	if k != 105 {
		goto e
	}
	i = 0
	n = h
	y = h
	g = g | 2
	p = k
	goto b
G:
	aY = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if uint32(aY) <= uint32(h) {
		F = j
		r = h
		s = 13
		goto c
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+1))))
	aZ = base.B2i32(C == 10)
	if C == 10 {
		goto H
	}
	ae = h
I:
	if C == 10 {
		goto J
	}
	af = 13
K:
	F = aZ
	r = ae
	s = af
	goto c
H:
	ae = j + 2
	goto I
J:
	af = 10
	goto K
e:
	a0 = base.B2i32(i&1 == 0)
	if i&1 == 0 {
		ag = a0
		goto f
	}
	a1 = base.B2i32(k != 114)
	if k != 114 {
		ag = a1
		goto f
	}
	i = i & -2
	n = h
	y = h
	g = g | 1
	p = k
	goto b
f:
	ah = ag
	ai = h
	D = k
	goto w
x:
	E = 0
	if D < E {
		t = E
		u = l
		goto a
	}
	aj = E
	goto y
z:
	ak = 0
	if s == 95 {
		t = ak
		u = l
		goto a
	}
	if uint32(s&95-65) < 26 {
		t = ak
		u = l
		goto a
	}
	G = r - 1
	*(*int32)(unsafe.Add(a, uint32(c+40))) = G
	al = c + 240
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	a5 = a4 & 65471
	*(*uint16)(unsafe.Add(a, uint32(al))) = uint16(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if uint32(G) <= uint32(a6) {
		goto L
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a7 != 10 {
		goto M
	}
	am = r - 2
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if a8 != 13 {
		ap = g
		goto D
	}
	an = g
	ao = am
	goto A
L:
	m.StepsLeft = b
	return g
M:
	m.StepsLeft = b
	return g
B:
	*(*int32)(unsafe.Add(a, uint32(c+40))) = u
	goto C
E:
	m.StepsLeft = b
	return ap
}
func Fn8205(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aH, aI, aJ, aK, aL, s, aM, aN, aO, aP, aQ, d, ai, t, u int32
	var v, aR, aS, aT, aU, aV, aW, aX, f, aY, o, aZ, a0, aj, ak, S int32
	var w, x, a1, y, al, T, U, V, a2, am, a3, a4, an, W, a5, ao int32
	var a6, ap, a7, G, e, a8, X, a9, ba, bb, bc, bd, z, be, bf, bg int32
	var bh, bi, Y, Z, H, aq, ar, bj, bk, bl, bm, bn, bo, bp, as, bq int32
	var br, aa, at, bs, bt, bu, ab, ac, bv, au, bw, bx, av, by, bz, bA int32
	var bB, bC, bD, bE, A, bF, bG, bH, aw, ax, bI, c, bJ, ay, bK, bL int32
	var I, az, ad, p, B, J, bM, ae, af, bN, bO, ag, bP, aA, ah, C int32
	var q, bQ, bR, bS, bT, aB, bU, K, D, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, L, b3, b4, b5, b6, b7, b8, b9, ca, aC, aD, cb, cc, aE, cd int32
	var ce, cf, cg, ch, ci, aF, cj, ck, cl, cm, cn, aG, co, g, cp, N int32
	var cq, cr, cs, ct, E, O, P, Q, R, cu, cv, cw, h, i, j, k int32
	var l, n, cx, cy, cz, cA, cB, cC, F, cD, cE, cF int32
	r = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	d = l0
	ai = r
	t = r
	u = r
	v = r
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	f = r
k:
	aY = m.G1
	if aY != 0 {
		goto l
	}
	o = base.B2i32(d == 0)
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	S = o
	w = t
	x = u
o:
	a1 = m.G1
	if a1 == 0 {
		goto p
	}
	U = S
	V = v
q:
	a2 = m.G1
	am = 0
	if base.B2i32(a2 == am)|base.B2i32(f == am) != 0 {
		goto r
	}
s:
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	an = U
	W = V
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	G = d
	e = an
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	c = x
y:
	bJ = m.G1
	if bJ == 0 {
		goto z
	}
	p = G
	B = w
	J = W
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	af = J
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	ag = af
e:
	bP = m.G1
	if bP == 0 {
		goto F
	}
	C = B
	q = ag
G:
	bQ = m.G1
	if bQ == 0 {
		goto H
	}
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
b:
	bT = m.G1
	if bT == 0 {
		goto K
	}
	K = p
	D = C
L:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	g = K
N:
	cp = m.G1
	if cp == 0 {
		goto O
	}
	N = e
P:
	cq = m.G1
	if cq == 0 {
		goto Q
	}
R:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
c:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	E = g
	O = N
	P = D
	Q = c
	R = q
d:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	cw = m.G1
	if cw == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = aM
	ai = aQ
	t = aN
	u = aP
	v = aO
	goto i
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = n
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 20
	m.StepsLeft = b
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	f = aX
	goto k
l:
	o = ai
	goto m
n:
	if o != 0 {
		E = d
		O = o
		P = t
		Q = u
		R = v
		goto d
	}
	if d&3 != 0 {
		E = d
		O = o
		P = t
		Q = u
		R = v
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		E = d
		O = o
		P = t
		Q = u
		R = v
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = aj & -2
	S = ak
	w = ak
	x = aj
	goto o
p:
	y = S
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = base.B2i32(y == 27860128)
	if y == 27860128 {
		an = y
		W = al
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if T != 0 {
		y = T
		goto X
	}
	U = T
	V = al
	goto q
r:
	m.StepsLeft = b - 1
	Fn5123(m, w, 27860128)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = d
		i = U
		j = w
		k = x
		l = V
		n = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ao = d + 20
	if x&1 == 0 {
		goto Y
	}
	ap = ao
Z:
	a7 = *(*int32)(unsafe.Add(a, _consts[120]))
	G = a7
	e = ap
	goto w
Y:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = a6
	goto Z
x:
	X = 0
	a9 = m.G1
	if a9 == 2 {
		goto aa
	}
	Y = G
	Z = 20
	H = 27860128
	aq = X
	ar = X
ab:
	bj = m.G1
	if bj == 2 {
		goto ac
	}
	as = X
ad:
	bq = m.G1
	if bq == 0 {
		goto ae
	}
	ab = aq
	ac = ar
af:
	bv = m.G1
	au = 0
	if base.B2i32(bv == au)|base.B2i32(as == au) != 0 {
		goto ag
	}
	av = H
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	bI = m.G1
	if bI == ax {
		h = G
		i = e
		j = w
		k = x
		l = W
		n = ax
		goto a
	}
	c = aw
	goto y
aa:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(z)+16))
	Y = be
	Z = bf
	H = bg
	aq = bi
	ar = bh
	goto ab
aj:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ab
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	aw = 0
	goto f
ac:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	as = bp
	goto ad
ae:
	br = m.G0
	aa = br - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	at = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = at
	bs = *(*int32)(unsafe.Add(a, uint32(at+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+12)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+328)))
	ab = bu
	ac = aa
	goto af
ag:
	m.StepsLeft = b - 1
	bw = Fn5660(m, ab, Y, Z, H)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto aj
	}
	av = bw
	goto ah
ai:
	m.G0 = ac + 16
	aw = av
	goto f
z:
	ay = c + 20
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bK&1 == 0 {
		goto ak
	}
	I = ay
al:
	*(*int64)(unsafe.Add(a, uint32(I))) = 42949672970
	az = 8
	ad = *(*int32)(unsafe.Add(a, uint32(e+az)))
	*(*int32)(unsafe.Add(a, uint32(I+az))) = ad
	p = I
	B = ad
	J = base.B2i32(ad == 0)
	goto A
ak:
	bL = *(*int32)(unsafe.Add(a, uint32(ay)))
	I = bL
	goto al
B:
	if J != 0 {
		ag = J
		goto e
	}
	ae = B & 3
	if ae != 0 {
		ag = ae
		goto e
	}
	af = ae
	goto C
D:
	m.StepsLeft = b - 1
	Fn5653(m, c, B)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = p
		i = e
		j = B
		k = c
		l = af
		n = 2
		goto a
	}
	goto E
F:
	aA = 12
	ah = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	*(*int32)(unsafe.Add(a, uint32(p+aA))) = ah
	C = ah
	q = base.B2i32(ah == 0)
	goto G
H:
	if q != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5653(m, c, C)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		h = p
		i = e
		j = C
		k = c
		l = q
		n = 3
		goto a
	}
	goto b
K:
	aB = 16
	bU = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	K = bU
	D = p + aB
	goto L
M:
	bW = m.G1
	if bW == 2 {
		goto am
	}
	L = K
an:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	aC = 0
ap:
	if base.B2i32(b3 == 0)|base.B2i32(aC == 0) != 0 {
		goto aq
	}
	aE = L
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	co = m.G1
	if co == 1 {
		h = K
		i = e
		j = D
		k = c
		l = q
		n = 4
		goto a
	}
	g = aG
	goto N
am:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	L = b2
	goto an
at:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aD
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aF = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aF
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = L
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aF
	aG = 0
	goto g
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aC = ca
	goto ap
aq:
	aD = 0
	m.StepsLeft = b - 1
	cb = Fn10963(m, L, aD)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto at
	}
	aE = cb
	goto ar
as:
	aG = aE
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	N = base.B2i32(g == 0)
	goto P
Q:
	if N != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5653(m, c, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		h = g
		i = N
		j = D
		k = c
		l = q
		n = 5
		goto a
	}
	goto c
T:
	m.StepsLeft = b
	return c
U:
	m.StepsLeft = b - 1
	Fn5124(m, E, 25282705)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		h = E
		i = O
		j = P
		k = Q
		l = R
		n = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8397(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aN, aO, aP, aQ, aR, i, aS, aT, aU, aV, c, j, S, k, aW int32
	var aX, aY, aZ, a0, a1, a2, l, a3, a4, n, a5, a6, a7, e, o, a8 int32
	var T, x, a9, U, g, ba, bb, bc, bd, be, p, bf, bg, bh, bi, V int32
	var W, X, Y, bj, bk, bl, bm, bn, bo, bp, Z, bq, br, y, aa, ab int32
	var ac, ad, ae, bs, z, A, B, C, D, bt, af, E, bu, bv, bw, bx int32
	var by, bz, bA, bB, q, bC, bD, bE, bF, bG, ag, ah, bH, bI, bJ, F int32
	var bK, bL, ai, aj, bM, r, f, bN, ak, bO, al, bP, bQ, s, bR, G int32
	var t, bS, bT, d, am, H, an, bU, bV, bW, I, ao, h, ap, aq, bX int32
	var ar, bY, bZ, b0, as, at, au, J, b1, b2, av, b3, K, b4, b5, b6 int32
	var aw, ax, ay, az, aA, aB, aC, b7, aD, aE, aF, aG, b8, aH, b9, ca int32
	var cb, cc, cd, aI, ce, cf, L, u, cg, ch, ci, cj, ck, cl, cm, aJ int32
	var cn, co, aK, cp, aL, cq, cr, cs, ct, cu, cv, cw, cx, aM, cy, cz int32
	var cA, cB, cC, N, O, P, Q, R, cD, cE, cF, cG, cH, cI, v, cJ int32
	var cK, cL int32
	w = 0
	aN = m.G1
	if aN == 2 {
		goto e
	}
	c = l0
	j = l1
	S = w
	k = w
f:
	aW = m.G1
	if aW == 2 {
		goto g
	}
	l = w
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	n = S
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	e = j
	o = n
l:
	a8 = m.G1
	if o != 0 {
		goto m
	}
	T = 1
n:
	x = 0
	a9 = m.G1
	if base.B2i32(a9 == x)|base.B2i32(l == x) != 0 {
		goto o
	}
	U = x
p:
	if U != 0 {
		goto q
	}
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	r = o
	f = k
t:
	bN = m.G1
	if r != 0 {
		goto u
	}
	ak = 1
v:
	if ak != 0 {
		goto w
	}
x:
	bQ = m.G1
	if bQ == 0 {
		goto y
	}
	h = e
	ap = r
	aq = f
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	aw = c
	ax = ap
	ay = aq
B:
	az = aw
	aA = h
	aB = ax
	aC = ay
C:
	b7 = m.G1
	if b7 == 0 {
		goto D
	}
	aD = az
	aE = aA
	aF = aB
	aG = aC
E:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
	m.StepsLeft = b
	return
e:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c = aS
	j = aT
	S = aU
	k = aV
	goto f
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = R
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = Q
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	m.StepsLeft = b
	return
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	l = a2
	goto h
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(c+168)))
	n = base.B2i32(a4 != 1)
	goto j
k:
	if n != 0 {
		h = j
		ap = n
		aq = k
		goto z
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[34]))
	a7 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	e = a7
	o = a6
	goto l
m:
	T = a8
	goto n
o:
	U = T
	goto p
q:
	g = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	V = g
	W = g
	X = g
	Y = g
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	Z = g
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	A = V
	B = W
	C = X
	D = Y
N:
	bt = m.G1
	af = 0
	if base.B2i32(bt == af)|base.B2i32(Z == af) != 0 {
		goto O
	}
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
b:
	bF = m.G1
	if bF == 1 {
		N = c
		O = e
		P = o
		Q = k
		R = 0
		goto a
	}
	goto r
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(p)+12))
	V = bi
	W = bf
	X = bg
	Y = bh
	goto J
R:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = E
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = A
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 16
	goto b
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	Z = bp
	goto L
M:
	br = m.G0
	y = br - 16
	m.G0 = y
	aa = *(*int32)(unsafe.Add(a, _consts[33]))
	ab = *(*int32)(unsafe.Add(a, _consts[34]))
	if ab != 0 {
		z = ab
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	if ae == ad {
		z = ad
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	z = bs
c:
	A = aa
	B = aa + 48
	C = y
	D = z
	goto N
O:
	E = 0
	m.StepsLeft = b - 1
	Fn11502(m, D, A, E, E, B)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto R
	}
	goto P
Q:
	m.G0 = C + 16
	goto b
s:
	ag = *(*int32)(unsafe.Add(a, uint32(c+272)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+268)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = ag
	bH = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if 2 < uint32(bH) {
		goto S
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e+56))))
	if bI == 1 {
	}
S:
	bJ = m.G0
	F = bJ - 16
	m.G0 = F
	bK = *(*int32)(unsafe.Add(a, _consts[34]))
	if bK == 0 {
		goto T
	}
U:
	m.G0 = F + 16
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c+324))) = ai
	aj = c + 328
	bM = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = base.B2i32(bM == ai)
	f = aj
	goto t
T:
	m.StepsLeft = b - 1
	bL = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bL
	goto U
u:
	ak = bN
	goto v
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 1) != 0 {
		goto V
	}
W:
	goto x
V:
	m.StepsLeft = b - 1
	Fn5776(m, f)
	a = m.M
	b = m.StepsLeft
	al = 1
	bP = m.G1
	if bP == al {
		N = c
		O = e
		P = r
		Q = f
		R = al
		goto a
	}
	goto W
y:
	s = e + 24
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	G = bR - 1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	t = c + 264
	bS = *(*int32)(unsafe.Add(a, uint32(t)))
	if bS == 3 {
		aD = t
		aE = s
		aF = G
		aG = f
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 3
	bT = *(*int32)(unsafe.Add(a, _consts[34]))
	if bT != 0 {
		az = t
		aA = s
		aB = G
		aC = f
		goto C
	}
	d = *(*int32)(unsafe.Add(a, _consts[33]))
	am = d + 48
	H = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(d+44)))
	bU = *(*int32)(unsafe.Add(a, uint32(d+184)))
	if an != bU {
		I = H
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d+188)))
	if bV != H {
		I = H
		goto d
	}
	m.StepsLeft = b - 1
	Fn10117(m, d, an)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(d+48)))
	I = bW
d:
	ao = I - 1
	*(*int32)(unsafe.Add(a, uint32(am))) = ao
	if ao == 0 {
		goto X
	}
Y:
	m.StepsLeft = b
	return
X:
	*(*int32)(unsafe.Add(a, uint32(d+44))) = 0
	m.StepsLeft = b - 1
	Fn10099(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto Y
A:
	ar = *(*int32)(unsafe.Add(a, _consts[80]))
	if ar != 0 {
		goto Z
	}
aa:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(h+at)))
	*(*int32)(unsafe.Add(a, uint32(as+at))) = au
	*(*int32)(unsafe.Add(a, uint32(au))) = as
	J = c + 168
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b1 - 1
	b2 = *(*int32)(unsafe.Add(a, uint32(h+24)))
	av = c + 228
	b3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if b2 == b3 {
		goto ab
	}
ac:
	K = *(*int32)(unsafe.Add(a, _consts[80]))
	if K != 0 {
		goto ad
	}
ae:
	aw = K
	ax = J
	ay = c - -64
	goto B
Z:
	bY = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	b0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bZ+320))) = uint8(b0)
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(av))) = 0
	goto ac
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(K+28)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+12)))
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(b5+320))) = uint8(b6)
	goto ae
D:
	m.StepsLeft = b
	return
F:
	aH = 0
	b9 = m.G1
	if b9 == 2 {
		goto af
	}
	L = 25273122
	u = aH
ag:
	cg = m.G1
	if cg == 2 {
		goto ah
	}
	aJ = aH
ai:
	cn = m.G1
	if cn == 0 {
		goto aj
	}
ak:
	cp = m.G1
	aL = 0
	if base.B2i32(cp == aL)|base.B2i32(aJ == aL) != 0 {
		goto al
	}
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
ao:
	cB = m.G1
	if cB == 1 {
		N = aD
		O = aE
		P = aF
		Q = aG
		R = 2
		goto a
	}
	goto G
af:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aI)))
	cf = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	L = ce
	u = cf
	goto ag
ap:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = L
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = u
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	goto ao
ah:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aJ = cm
	goto ai
aj:
	co = m.G0
	aK = co - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = u
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5111(m, L, u)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5114(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cr, cs, ct, cu, cv, at, cw, cx, cy, f, bj, L, cz, cA, cB, cC int32
	var cD, cE, cF, h, cG, N, cH, bk, cI, au, bl, cJ, bm, av, aw, ax int32
	var ay, az, O, cK, bn, P, cL, cM, cN, cO, cP, Q, cQ, cR, cS, cT int32
	var R, aA, aB, aC, cU, cV, cW, cX, cY, cZ, c0, aD, c1, c2, S, c3 int32
	var bo, bp, c4, c5, A, c6, c7, c8, c9, aE, aF, aG, da, db, bq, dc int32
	var br, dd, bs, bt, bu, bv, bw, de, df, dg, dh, di, dj, T, dk, dl int32
	var dm, bx, dn, aH, do, c, by, bz, dp, dq, aI, dr, aJ, bA, ds, bB int32
	var dt, du, U, dv, bC, dw, V, dx, W, X, dy, aK, dz, dA, dB, dC int32
	var dD, aL, dE, dF, dG, Y, Z, B, dH, dI, dJ, dK, dL, dM, dN, i int32
	var dO, bD, aM, dP, dQ, aa, dR, dS, bE, dT, d, dU, dV, C, dW, bF int32
	var dX, dY, dZ, bG, y, d0, d1, aN, d2, bH, bI, ab, d3, d4, d5, ac int32
	var d6, D, aO, d7, d8, d9, E, ea, eb, aP, ec, ed, ee, aQ, ef, bJ int32
	var bK, bL, eg, eh, ei, bM, ad, ej, k, l, n, o, ek, el, em, en int32
	var eo, ep, aR, eq, er, es, bN, bO, et, F, eu, bP, ev, ew, ex, ey int32
	var ez, bQ, eA, eB, G, bR, eC, eD, eE, eF, eG, eH, eI, bS, eJ, eK int32
	var aS, eL, bT, eM, eN, bU, eO, eP, eQ, eR, eS, eT, eU, bV, eV, eW int32
	var eX, bW, eY, aT, eZ, ae, af, e0, ag, e1, e2, e3, e4, e5, aU, e6 int32
	var e7, e8, ah, aV, bX, e9, fa, fb, fc, fd, fe, ff, bY, fg, fh, aW int32
	var fi, bZ, b0, fj, fk, b1, fl, fm, fn, fo, fp, fq, fr, aX, fs, ft int32
	var fu, b2, fv, b3, b4, p, fw, b5, fx, b6, aY, ai, fy, fz, fA, b7 int32
	var fB, fC, aZ, fD, b8, b9, fE, fF, fG, a0, fH, fI, aj, fJ, ak, a1 int32
	var fK, a2, fL, fM, fN, fO, fP, a3, fQ, fR, fS, al, am, H, fT, fU int32
	var fV, fW, fX, fY, fZ, j, f0, ca, a4, f1, f2, an, f3, f4, cb, f5 int32
	var e, f6, f7, I, f8, cc, f9, ga, gb, cd, z, gc, gd, a5, ge, ce int32
	var cf, ao, gf, gg, gh, ap, gi, J, a6, gj, gk, gl, K, gm, gn, a7 int32
	var gp, gq, gr, a8, gs, cg, ch, ci, gt, gu, gv, cj, aq, gw, q, r int32
	var s, t, gx, gy, gz, gA, gB, gC, a9, gD, gE, gF, ck, gG, ar, gH int32
	var gI, ba, gJ, gK, gL, gM, gN, bb, gO, gP, gQ, bc, g, cl, gR, gS int32
	var gT, gU, gV, gW, gX, bd, gY, gZ, be, cm, as, g0, g1, g2, cn, g3 int32
	var g4, bf, g5, bg, g6, g7, co, g8, g9, cp, cq, ha, hb, hc, hd, he int32
	var hf, bh, hg, hh, hi, hj, hk, u, v, w, x, hl, hm, hn, ho, hp int32
	var hq, bi, hr, hs, ht int32
	_ = g7
	cr = m.G1
	if cr == 2 {
		goto u
	}
	f = l0
	bj = l1
	L = l2
v:
	cz = m.G1
	if cz == 2 {
		goto w
	}
	h = 0
x:
	cG = m.G1
	if cG != 0 {
		goto y
	}
	N = base.B2i32(L == 0)
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	ay = f
	az = N
	O = L
B:
	cK = m.G1
	bn = 0
	if base.B2i32(cK == bn)|base.B2i32(h == bn) != 0 {
		goto C
	}
	aH = ay
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	c = aH
	by = az
	bz = O
F:
	dp = m.G1
	if dp == 0 {
		goto G
	}
	aI = by
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	W = aI
	X = bz
J:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 1) != 0 {
		goto K
	}
	F = W
L:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	aT = X
N:
	eZ = m.G1
	if eZ == 0 {
		b4 = F
		p = aT
		goto O
	}
	ae = F
	af = aT
g:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
	b3 = af
Q:
	b4 = ae
	p = b3
O:
	fw = m.G1
	if fw == 0 {
		goto R
	}
	ai = b4
S:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
	b7 = ai
U:
	fB = m.G1
	if fB == 0 {
		goto V
	}
	aZ = b7
W:
	fD = m.G1
	if fD == 0 {
		goto X
	}
	ak = c
	a1 = aZ
Y:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
	ar = ak
aa:
	gH = m.G1
	if base.B2i32(gH == 0)&base.B2i32(ar == 10) != 0 {
		goto d
	}
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
d:
	hk = m.G1
	if hk == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(at)))
	cx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(at)+8))
	f = cw
	bj = cx
	L = cy
	goto v
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = x
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = u
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = w
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 12
	m.StepsLeft = b
	return 0
w:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	h = cF
	goto x
y:
	N = bj
	goto z
A:
	if N != 0 {
		c = f
		by = N
		bz = L
		goto F
	}
	bk = 25363492
	cI = base.B2i32(f == 0)
	if f == 0 {
		av = f
		aw = cI
		ax = bk
		goto h
	}
	au = f & 3
	if au != 0 {
		av = f
		aw = au
		ax = bk
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	cJ = base.B2i32(0 <= bl)
	if 0 <= bl {
		goto ad
	}
	bm = 25363478
ae:
	av = cJ
	aw = au
	ax = bm
h:
	ay = av
	az = aw
	O = ax
	goto B
ad:
	bm = 25363492
	goto ae
C:
	P = 0
	cL = m.G1
	if cL == 2 {
		goto af
	}
	R = O
	aA = P
	aB = P
	aC = P
ag:
	cU = m.G1
	if cU == 2 {
		goto ah
	}
	aD = P
ai:
	c1 = m.G1
	if c1 == 0 {
		goto aj
	}
	S = R
ak:
	c3 = m.G1
	bo = 0
	if base.B2i32(c3 == bo)|base.B2i32(aD == bo) != 0 {
		goto al
	}
am:
	c5 = m.G1
	if c5 == 0 {
		goto an
	}
	A = S
ao:
	c6 = m.G1
	if c6 == 0 {
		goto ap
	}
	aE = aA
	aF = aB
	aG = aC
aq:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aD == 1) != 0 {
		goto ar
	}
	br = A
as:
	dd = m.G1
	if dd == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		u = ay
		v = az
		w = O
		x = 0
		goto a
	}
	aH = bx
	goto D
af:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	cR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cQ
	aA = cT
	aB = cR
	aC = cS
	goto ag
j:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bw
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bt
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	bx = 0
	goto i
ah:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aD = c0
	goto ai
aj:
	if R != 0 {
		A = R
		goto ao
	}
	c2 = *(*int32)(unsafe.Add(a, _consts[0]))
	S = c2
	goto ak
al:
	bp = 0
	m.StepsLeft = b - 1
	Fn5083(m, S, 25235598, bp)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bs = S
		bt = aA
		bu = aB
		bv = aC
		bw = bp
		goto j
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c7 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	c8 = Fn12742(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c9 = Fn4626(m)
	a = m.M
	b = m.StepsLeft
	aE = c8
	aF = c9
	aG = c7
	goto aq
ar:
	m.StepsLeft = b - 1
	db = Fn9538(m, aG, A, aE, aF)
	a = m.M
	b = m.StepsLeft
	bq = 1
	dc = m.G1
	if dc == bq {
		bs = A
		bt = aE
		bu = aF
		bv = aG
		bw = bq
		goto j
	}
	br = db
	goto as
at:
	bx = br
	goto i
E:
	m.StepsLeft = b
	return aH
G:
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	aI = dq & 4064
	goto H
I:
	if aI == 0 {
		goto au
	}
	U = c + 16
	dv = *(*int32)(unsafe.Add(a, uint32(U)))
	if dv != 2 {
		V = U
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dw = base.B2i32(bC != 2)
	if bC != 2 {
		ae = dw
		af = U
		goto g
	}
	V = U
k:
	dx = *(*int32)(unsafe.Add(a, uint32(V)))
	W = dx
	X = V
	goto J
au:
	aJ = c + 20
	bA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ds = *(*int32)(unsafe.Add(a, uint32(bA)))
	if ds == 2 {
		goto av
	}
aw:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)))
	V = du
	goto k
av:
	bB = *(*int32)(unsafe.Add(a, uint32(bA+4)))
	dt = base.B2i32(bB != 2)
	if bB != 2 {
		ae = dt
		af = aJ
		goto g
	}
	goto aw
K:
	aK = 0
	dz = m.G1
	if dz == 2 {
		goto ax
	}
	Y = W
	Z = aK
	B = aK
ay:
	dH = m.G1
	if dH == 2 {
		goto az
	}
	i = aK
aA:
	dO = m.G1
	bD = 0
	if base.B2i32(dO == bD)|base.B2i32(i == bD) != 0 {
		goto aB
	}
	aa = Y
aC:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 1) != 0 {
		goto aD
	}
	d = aa
aE:
	dU = m.G1
	if dU == 0 {
		goto aF
	}
	C = Z
aG:
	dW = m.G1
	if C != 0 {
		goto aH
	}
	bF = 1
aI:
	if bF != 0 {
		goto aJ
	}
	y = C
aK:
	d0 = m.G1
	if d0 == 0 {
		goto aL
	}
	aN = B
aM:
	d2 = m.G1
	if d2|aN == 0 {
		goto aN
	}
	ab = aN
aO:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(i == 3) != 0 {
		goto aP
	}
	ac = y
aQ:
	d6 = m.G1
	if d6 == 0 {
		goto aR
	}
	D = ac
	aO = ab
aS:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(i == 4) != 0 {
		goto aT
	}
	E = aO
aU:
	ea = m.G1
	if ea == 0 {
		goto aV
	}
	aP = D
aW:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 5) != 0 {
		goto aX
	}
	aQ = aP
aY:
	ef = m.G1
	if aQ != 0 {
		goto aZ
	}
	bJ = 1
a0:
	if bJ == 0 {
		ad = d
		goto e
	}
	bK = aQ
	bL = E
a1:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 6) != 0 {
		goto a2
	}
	bM = d
a3:
	ad = bM
e:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bO = 1
	et = m.G1
	if et == bO {
		u = c
		v = W
		w = X
		x = bO
		goto a
	}
	F = bN
	goto L
ax:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 12
	dD = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(aL)))
	dF = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Y = dE
	Z = dG
	B = dF
	goto ay
b:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = o
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = n
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bN = 0
	goto l
az:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	i = dN
	goto aA
aB:
	aM = 0
	m.StepsLeft = b - 1
	dP = Fn11018(m, Y, 2865, aM, aM)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		k = Y
		l = Z
		n = B
		o = aM
		goto b
	}
	aa = dP
	goto aC
aD:
	m.StepsLeft = b - 1
	dS = Fn9611(m, aa)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dT = m.G1
	if dT == bE {
		k = aa
		l = Z
		n = B
		o = bE
		goto b
	}
	d = dS
	goto aE
aF:
	m.StepsLeft = b - 1
	dV = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	C = dV
	goto aG
aH:
	bF = dW
	goto aI
aJ:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(i == 2) != 0 {
		goto a5
	}
	bG = C
a6:
	y = bG
	goto aK
a5:
	m.StepsLeft = b - 1
	dY = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = d
		l = C
		n = B
		o = 2
		goto b
	}
	bG = dY
	goto a6
aL:
	d1 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aN = base.B2i32(d1 != 1)
	goto aM
aN:
	m.StepsLeft = b - 1
	bH = Fn4605(m, y)
	a = m.M
	b = m.StepsLeft
	bI = base.B2i32(bH == 0)
	if bH == 0 {
		D = y
		aO = bI
		goto aS
	}
	ab = bI
	goto aO
aP:
	m.StepsLeft = b - 1
	d4 = Fn9559(m, d)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = d
		l = y
		n = ab
		o = 3
		goto b
	}
	ac = d4
	goto aQ
aR:
	if ac == 0 {
		bK = ac
		bL = ab
		goto a1
	}
	ad = d
	goto e
aT:
	m.StepsLeft = b - 1
	d8 = Fn4610(m, d)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		k = d
		l = D
		n = aO
		o = 4
		goto b
	}
	E = d8
	goto aU
aV:
	eb = base.B2i32(D == E)
	if D == E {
		ad = d
		goto e
	}
	aP = eb
	goto aW
aX:
	m.StepsLeft = b - 1
	ed = Fn9559(m, d)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		k = d
		l = aP
		n = E
		o = 5
		goto b
	}
	aQ = ed
	goto aY
aZ:
	bJ = ef
	goto a0
a2:
	m.StepsLeft = b - 1
	eh = Fn9705(m, d)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = d
		l = bK
		n = bL
		o = 6
		goto b
	}
	bM = eh
	goto a3
a4:
	bN = ad
	goto l
M:
	bP = 0
	ev = m.G1
	if ev == 2 {
		goto a7
	}
	G = F
	bR = bP
a8:
	eC = m.G1
	if eC == 2 {
		goto a9
	}
	bS = bP
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
	aS = bR
bc:
	eL = m.G1
	bT = 0
	if base.B2i32(eL == bT)|base.B2i32(bS == bT) != 0 {
		goto bd
	}
	bU = G
be:
	eO = m.G1
	if eO == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eY = m.G1
	if eY == 1 {
		u = c
		v = F
		w = X
		x = 2
		goto a
	}
	aT = bW
	goto N
a7:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 8
	ez = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eB = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	G = eA
	bR = eB
	goto a8
bg:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = G
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = aS
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 8
	bW = 0
	goto m
a9:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bS = eI
	goto ba
bb:
	m.StepsLeft = b - 1
	eK = Fn7640(m, G)
	a = m.M
	b = m.StepsLeft
	aS = eK
	goto bc
bd:
	m.StepsLeft = b - 1
	eM = Fn9575(m, aS, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto bg
	}
	bU = eM
	goto be
bf:
	bW = bU
	goto m
P:
	ag = 0
	e1 = m.G1
	if e1 == 2 {
		goto bh
	}
	ah = ag
	aV = ag
	bX = ag
bi:
	e9 = m.G1
	if e9 == 2 {
		goto bj
	}
	bY = ag
bk:
	fg = m.G1
	if fg == 0 {
		goto bl
	}
	aW = bX
bm:
	fi = m.G1
	bZ = 0
	if base.B2i32(fi == bZ)|base.B2i32(bY == bZ) != 0 {
		goto bn
	}
	b1 = ah
bo:
	fl = m.G1
	if fl == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fv = m.G1
	if fv == 1 {
		u = c
		v = ae
		w = af
		x = 3
		goto a
	}
	b3 = b2
	goto Q
bh:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 12
	e5 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	ah = e6
	aV = e7
	bX = e8
	goto bi
bq:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = b0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ah
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aW
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 12
	b2 = 0
	goto n
bj:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bY = ff
	goto bk
bl:
	fh = *(*int32)(unsafe.Add(a, _consts[4]))
	aW = fh
	goto bm
bn:
	b0 = 0
	m.StepsLeft = b - 1
	fj = Fn9569(m, aW, ah, aV, b0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		goto bq
	}
	b1 = fj
	goto bo
bp:
	b2 = b1
	goto n
R:
	b5 = 2
	if c == 0 {
		aY = b5
		goto o
	}
	if c&3 != 0 {
		aY = b5
		goto o
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= fx {
		goto br
	}
	b6 = 3
bs:
	aY = b6
o:
	ai = aY
	goto S
br:
	b6 = 2
	goto bs
T:
	m.StepsLeft = b - 1
	fz = Fn9583(m, p, 25348631, ai)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		u = c
		v = ai
		w = p
		x = 4
		goto a
	}
	b7 = fz
	goto U
V:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	aZ = fC & 4064
	goto W
X:
	if aZ == 0 {
		goto bt
	}
	a0 = c + 16
	fH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if fH == 2 {
		aj = a0
		goto p
	}
	fI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if fI == 2 {
		goto d
	}
	aj = a0
p:
	fJ = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = fJ
	a1 = aj
	goto Y
bt:
	b8 = c + 20
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	fE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if fE != 2 {
		goto bu
	}
bv:
	fG = *(*int32)(unsafe.Add(a, uint32(b8)))
	aj = fG
	goto p
bu:
	fF = *(*int32)(unsafe.Add(a, uint32(b9+4)))
	if fF == 2 {
		goto d
	}
	goto bv
Z:
	a2 = 0
	fL = m.G1
	if fL == 2 {
		goto bw
	}
	al = ak
	am = a2
	H = a2
bx:
	fT = m.G1
	if fT == 2 {
		goto by
	}
	j = a2
bz:
	f0 = m.G1
	ca = 0
	if base.B2i32(f0 == ca)|base.B2i32(j == ca) != 0 {
		goto bA
	}
	an = al
bB:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(j == 1) != 0 {
		goto bC
	}
	e = an
bD:
	f6 = m.G1
	if f6 == 0 {
		goto bE
	}
	I = am
bF:
	f8 = m.G1
	if I != 0 {
		goto bG
	}
	cc = 1
bH:
	if cc != 0 {
		goto bI
	}
	z = I
bJ:
	gc = m.G1
	if gc == 0 {
		goto bK
	}
	a5 = H
bL:
	ge = m.G1
	if ge|a5 == 0 {
		goto bM
	}
	ao = a5
bN:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 3) != 0 {
		goto bO
	}
	ap = z
bP:
	gi = m.G1
	if gi == 0 {
		goto bQ
	}
	J = ap
	a6 = ao
bR:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(j == 4) != 0 {
		goto bS
	}
	K = a6
bT:
	gm = m.G1
	if gm == 0 {
		goto bU
	}
	a7 = J
bV:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(j == 5) != 0 {
		goto bW
	}
	a8 = a7
bX:
	gs = m.G1
	if a8 != 0 {
		goto bY
	}
	cg = 1
bZ:
	if cg == 0 {
		aq = e
		goto f
	}
	ch = a8
	ci = K
b0:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(j == 6) != 0 {
		goto b1
	}
	cj = e
b2:
	aq = cj
f:
	gw = m.G1
	if gw == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gG = m.G1
	if gG == 1 {
		u = ak
		v = a1
		w = p
		x = 5
		goto a
	}
	ar = ck
	goto aa
bw:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 12
	fP = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fP)))
	fQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	fR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	al = fQ
	am = fS
	H = fR
	goto bx
c:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = t
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = q
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = s
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 12
	ck = 0
	goto q
by:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	j = fZ
	goto bz
bA:
	a4 = 0
	m.StepsLeft = b - 1
	f1 = Fn11018(m, al, 2865, a4, a4)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		q = al
		r = am
		s = H
		t = a4
		goto c
	}
	an = f1
	goto bB
bC:
	m.StepsLeft = b - 1
	f4 = Fn9611(m, an)
	a = m.M
	b = m.StepsLeft
	cb = 1
	f5 = m.G1
	if f5 == cb {
		q = an
		r = am
		s = H
		t = cb
		goto c
	}
	e = f4
	goto bD
bE:
	m.StepsLeft = b - 1
	f7 = Fn4670(m)
	a = m.M
	b = m.StepsLeft
	I = f7
	goto bF
bG:
	cc = f8
	goto bH
bI:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(j == 2) != 0 {
		goto b4
	}
	cd = I
b5:
	z = cd
	goto bJ
b4:
	m.StepsLeft = b - 1
	ga = Fn4666(m)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		q = e
		r = I
		s = H
		t = 2
		goto c
	}
	cd = ga
	goto b5
bK:
	gd = *(*int32)(unsafe.Add(a, uint32(z+12)))
	a5 = base.B2i32(gd != 1)
	goto bL
bM:
	m.StepsLeft = b - 1
	ce = Fn4605(m, z)
	a = m.M
	b = m.StepsLeft
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		J = z
		a6 = cf
		goto bR
	}
	ao = cf
	goto bN
bO:
	m.StepsLeft = b - 1
	gg = Fn9559(m, e)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		q = e
		r = z
		s = ao
		t = 3
		goto c
	}
	ap = gg
	goto bP
bQ:
	if ap == 0 {
		ch = ap
		ci = ao
		goto b0
	}
	aq = e
	goto f
bS:
	m.StepsLeft = b - 1
	gk = Fn4610(m, e)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		q = e
		r = J
		s = a6
		t = 4
		goto c
	}
	K = gk
	goto bT
bU:
	gn = base.B2i32(J == K)
	if J == K {
		aq = e
		goto f
	}
	a7 = gn
	goto bV
bW:
	m.StepsLeft = b - 1
	gq = Fn9559(m, e)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		q = e
		r = a7
		s = K
		t = 5
		goto c
	}
	a8 = gq
	goto bX
bY:
	cg = gs
	goto bZ
b1:
	m.StepsLeft = b - 1
	gu = Fn9705(m, e)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		q = e
		r = ch
		s = ci
		t = 6
		goto c
	}
	cj = gu
	goto b2
b3:
	ck = aq
	goto q
ab:
	ba = 0
	gJ = m.G1
	if gJ == 2 {
		goto b6
	}
	bc = p
	g = ar
	cl = ba
b7:
	gR = m.G1
	if gR == 2 {
		goto b8
	}
	bd = ba
b9:
	gY = m.G1
	if gY == 0 {
		goto ca
	}
	cm = ba
	as = cl
cb:
	g0 = m.G1
	if g0 == 0 {
		goto cc
	}
cd:
	g2 = m.G1
	cn = 0
	if base.B2i32(g2 == cn)|base.B2i32(bd == cn) != 0 {
		goto ce
	}
	bf = g
cf:
	g5 = m.G1
	if g5 == 0 {
		goto cg
	}
ch:
	bg = bf
ci:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(bd == 1) != 0 {
		goto cj
	}
ck:
	g9 = m.G1
	if g9 == 0 {
		goto cl
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hj = m.G1
	if hj == 1 {
		u = ar
		v = a1
		w = p
		x = 6
		goto a
	}
	goto d
b6:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bb)))
	gP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	bc = gO
	g = gP
	cl = gQ
	goto b7
s:
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = cq
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he + 4
	hf = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bc
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = as
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 12
	goto r
b8:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	bd = gX
	goto b9
ca:
	gZ = m.G0
	be = gZ - 16
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = g
	cm = base.B2i32(g == 0)
	as = be
	goto cb
cc:
	if cm != 0 {
		goto t
	}
	if g&3 != 0 {
		goto t
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if g1&31 == 5 {
		bg = g
		goto ci
	}
t:
	goto cd
ce:
	m.StepsLeft = b - 1
	g3 = Fn7683(m, g, 5, 25251004, 3377)
	a = m.M
	b = m.StepsLeft
	g4 = m.G1
	if g4 == 1 {
		cp = g
		cq = 0
		goto s
	}
	bf = g3
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bf
	goto ch
cj:
	m.StepsLeft = b - 1
	g7 = Fn9672(m, bc, bg)
	a = m.M
	b = m.StepsLeft
	co = 1
	g8 = m.G1
	if g8 == co {
		cp = bg
		cq = co
		goto s
	}
	goto ck
cl:
	m.G0 = as + 16
	goto r
ac:
	m.StepsLeft = b
	return p
}
func Fn8682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, bU, bV, bW, bX, bY, u, bZ, b0, b1, b2, b3, h, q, c, aI int32
	var aJ, b4, b5, b6, b7, b8, b9, ca, i, cb, cc, A, e, ab, cd, ac int32
	var aK, ce, ad, aL, v, cf, aM, aN, cg, ch, ci, cj, ck, aO, cl, cm int32
	var w, aP, cn, co, cp, cq, cr, cs, ct, ae, cu, B, cv, aQ, aR, aS int32
	var aT, aU, af, C, cw, aV, cx, cy, ag, cz, D, aW, cA, cB, aX, cC int32
	var aY, cD, aZ, a0, a1, cE, cF, cG, cH, cI, cJ, a2, cK, cL, cM, E int32
	var cN, F, cO, cP, a3, cQ, cR, cS, cT, cU, a4, cV, cW, x, a5, cX int32
	var cY, cZ, c0, c1, c2, c3, ah, c4, G, c5, a6, a7, a8, a9, ba, ai int32
	var H, c6, bb, c7, c8, aj, c9, I, bc, da, db, bd, dc, be, dd, bf int32
	var bg, bh, de, df, dg, dh, di, dj, bi, dk, dl, dm, J, bj, dn, K int32
	var do, bk, ak, dp, al, am, bl, dq, an, bm, bn, dr, bo, bp, bq, ao int32
	var ap, br, ds, bs, y, r, bt, aq, L, dt, N, O, du, dv, dw, dx int32
	var dy, bu, f, P, g, dz, ar, dA, dB, dC, dD, dE, s, dF, dG, dH int32
	var dI, dJ, dK, as, Q, R, S, bv, bw, dL, dM, dN, dO, dP, dQ, dR int32
	var at, dS, dT, au, bx, dU, dV, dW, T, U, av, dX, by, bz, dY, dZ int32
	var j, d0, d1, bA, V, W, aw, d2, bB, bC, bD, d3, bE, bF, bG, bH int32
	var d4, bI, d5, d6, bJ, bK, bL, bM, d7, d8, d9, ea, eb, ec, t, ed int32
	var ee, ef, bN, eg, d, eh, X, ei, ax, ay, ej, ek, az, el, Y, em int32
	var aA, aB, en, eo, aC, ep, Z, eq, er, es, et, eu, aD, aE, aF, aG int32
	var ev, bO, ew, ex, ey, ez, eA, eB, eC, bP, eD, eE, eF, eG, eH, eI int32
	var eJ, bQ, eK, eL, aH, eM, bR, bS, eN, eO, eP, eQ, eR, eS, eT, bT int32
	var eU, eV, eW, eX, eY, eZ, e0, k, l, n, o, p, e1, e2, e3, e4 int32
	var e5, e6, z, e7, e8, e9 int32
	aa = 0
	bU = m.G1
	if bU == 2 {
		goto r
	}
	h = l0
	q = l1
	c = l2
	aI = aa
	aJ = aa
s:
	b4 = m.G1
	if b4 == 2 {
		goto t
	}
	i = aa
u:
	cb = m.G1
	if cb == 0 {
		goto v
	}
	e = aI
	ab = aJ
w:
	cd = m.G1
	if cd == 0 {
		goto x
	}
	v = ab
y:
	cf = m.G1
	aM = 0
	if base.B2i32(cf == aM)|base.B2i32(i == aM) != 0 {
		goto z
	}
	F = q
A:
	cO = m.G1
	if cO == 0 {
		goto B
	}
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	K = F
E:
	do = m.G1
	if do == 0 {
		goto F
	}
	bk = K
	ak = v
G:
	dp = m.G1
	if dp == 0 {
		goto H
	}
	bt = bk
I:
	aq = bt
	L = ak
h:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	N = aq
	O = c
K:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
M:
	dw = m.G1
	if dw == 0 {
		goto N
	}
	f = N
	P = O
	g = L
O:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	d = P
Q:
	eh = m.G1
	if eh == 0 {
		goto R
	}
	X = h
S:
	ei = m.G1
	if ei == 0 {
		goto T
	}
	ay = X
U:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
W:
	az = ay
i:
	el = m.G1
	if el == 0 {
		goto X
	}
	Y = az
Y:
	em = m.G1
	if em == 0 {
		goto Z
	}
	aB = Y
aa:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(i == 5) != 0 {
		goto ab
	}
ac:
	aC = aB
j:
	ep = m.G1
	if ep != 0 {
		goto ad
	}
	Z = base.B2i32(d == 0)
ae:
	eq = m.G1
	if eq == 0 {
		goto af
	}
ag:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(i == 6) != 0 {
		goto ah
	}
c:
	eu = m.G1
	if eu == 0 {
		goto ai
	}
	aD = Z
	aE = f
	aF = d
	aG = g
k:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
ak:
	e0 = m.G1
	if e0 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h = bZ
	q = b3
	c = b0
	aI = b1
	aJ = b2
	goto s
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = p
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = o
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	m.StepsLeft = b
	return 0
t:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ca
	goto u
v:
	cc = m.G0
	A = cc - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = q
	e = A
	ab = base.B2i32(c&1 == 0)
	goto w
x:
	if ab == 0 {
		goto am
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ad = ce & 32
	if ad != 0 {
		bk = q
		ak = ad
		goto G
	}
	aL = ad
an:
	v = aL
	goto y
am:
	ac = base.B2i32(c < 0)
	if c < 0 {
		aL = ac
		goto an
	}
	aK = base.B2i32(c != 1)
	if c != 1 {
		aq = aK
		L = ac
		goto h
	}
	aD = h
	aE = aK
	aF = c
	aG = ac
	goto k
z:
	aN = 0
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	w = q
	aP = aN
ap:
	cn = m.G1
	if cn == 2 {
		goto aq
	}
	ae = aN
ar:
	cu = m.G1
	if cu != 0 {
		goto as
	}
	B = base.B2i32(w&1 == 0)
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	af = w
	C = B
av:
	cw = m.G1
	aV = 0
	if base.B2i32(cw == aV)|base.B2i32(ae == aV) != 0 {
		goto aw
	}
	ag = af
ax:
	cz = m.G1
	if cz == 0 {
		goto ay
	}
	D = ag
	aW = C
az:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ae == 1) != 0 {
		goto aA
	}
	aY = D
aB:
	cD = m.G1
	if cD == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cN = m.G1
	if cN == 1 {
		k = h
		l = q
		n = c
		o = v
		p = 0
		goto a
	}
	F = E
	goto A
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 8
	ck = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aO)))
	cm = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	w = cl
	aP = cm
	goto ap
l:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a1
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = a0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	E = 0
	goto d
aq:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ae = ct
	goto ar
as:
	B = aP
	goto at
au:
	if B != 0 {
		D = w
		aW = B
		goto az
	}
	aQ = 0
	aR = w >> 1
	aS = aQ - aR
	aT = base.B2i32(aR == -1073741824)
	if aT != aQ {
		af = aT
		C = aS
		goto av
	}
	aU = 1
	E = aS<<(uint(aU)%32) | aU
	goto d
aw:
	m.StepsLeft = b - 1
	cx = Fn4242(m, C)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aZ = af
		a0 = C
		a1 = 0
		goto l
	}
	ag = cx
	goto ax
ay:
	E = ag
	goto d
aA:
	m.StepsLeft = b - 1
	cB = Fn4293(m, D)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cC = m.G1
	if cC == aX {
		aZ = D
		a0 = aW
		a1 = aX
		goto l
	}
	aY = cB
	goto aB
aC:
	E = aY
	goto d
B:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	goto C
D:
	a3 = 0
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	x = c
	a5 = a3
aE:
	cX = m.G1
	if cX == 2 {
		goto aF
	}
	ah = a3
aG:
	c4 = m.G1
	if c4 != 0 {
		goto aH
	}
	G = base.B2i32(x&1 == 0)
aI:
	c5 = m.G1
	if c5 == 0 {
		goto aJ
	}
	ai = x
	H = G
aK:
	c6 = m.G1
	bb = 0
	if base.B2i32(c6 == bb)|base.B2i32(ah == bb) != 0 {
		goto aL
	}
	aj = ai
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
	I = aj
	bc = H
aO:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(ah == 1) != 0 {
		goto aP
	}
	be = I
aQ:
	dd = m.G1
	if dd == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bj = 1
	dn = m.G1
	if dn == bj {
		k = h
		l = F
		n = c
		o = v
		p = bj
		goto a
	}
	K = J
	goto E
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 8
	cU = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(a4)))
	cW = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	x = cV
	a5 = cW
	goto aE
m:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bh
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bg
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	J = 0
	goto e
aF:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ah = c3
	goto aG
aH:
	G = a5
	goto aI
aJ:
	if G != 0 {
		I = x
		bc = G
		goto aO
	}
	a6 = 0
	a7 = x >> 1
	a8 = a6 - a7
	a9 = base.B2i32(a7 == -1073741824)
	if a9 != a6 {
		ai = a9
		H = a8
		goto aK
	}
	ba = 1
	J = a8<<(uint(ba)%32) | ba
	goto e
aL:
	m.StepsLeft = b - 1
	c7 = Fn4242(m, H)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bf = ai
		bg = H
		bh = 0
		goto m
	}
	aj = c7
	goto aM
aN:
	J = aj
	goto e
aP:
	m.StepsLeft = b - 1
	db = Fn4293(m, I)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dc = m.G1
	if dc == bd {
		bf = I
		bg = bc
		bh = bd
		goto m
	}
	be = db
	goto aQ
aR:
	J = be
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	aq = K
	L = v
	goto h
H:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if al&16384 == 0 {
		goto aS
	}
	an = 1
	bm = al & 16744448
	if bm == 0 {
		y = an
		goto b
	}
	bn = c + 12
	dr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dr == 0 {
		goto aT
	}
	r = 0
f:
	if r != 0 {
		aD = h
		aE = r
		aF = c
		aG = ak
		goto k
	}
	bt = r
	goto I
b:
	r = y
	goto f
n:
	y = 1
	goto b
o:
	ap = ao<<2 + bq - 4
	br = ao
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ap)))
	if ds != 0 {
		goto aV
	}
	bs = br - 1
	if bs != 0 {
		ap = ap - 4
		br = bs
		goto aU
	}
	goto n
aT:
	if bm == 32768 {
		y = an
		goto b
	}
	bp = int32(uint32(al)>>15) & 511
	if bp == 0 {
		y = an
		goto b
	}
	bq = bn
	ao = bp
	goto o
aW:
	bo = 1
	if am != bo {
		bq = bl
		ao = am
		goto o
	}
	y = bo
	goto b
aS:
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if am == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if dq == 0 {
		goto aW
	}
	r = 0
	goto f
aV:
	r = 0
	goto f
J:
	N = e + 8
	O = e + 4
	goto K
L:
	m.StepsLeft = b - 1
	Fn8724(m, N, O)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = h
		l = N
		n = O
		o = L
		p = 2
		goto a
	}
	goto M
N:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bu
	f = dx
	P = bu
	g = dy
	goto O
P:
	ar = 0
	dA = m.G1
	if dA == 2 {
		goto aX
	}
	as = P
	Q = h
	R = 15
	S = 20
	bv = ar
	bw = ar
aY:
	dL = m.G1
	if dL == 2 {
		goto aZ
	}
	at = ar
a0:
	dS = m.G1
	if dS == 0 {
		goto a1
	}
	T = as
	U = bv
	av = bw
a2:
	dX = m.G1
	by = 0
	if base.B2i32(dX == by)|base.B2i32(at == by) != 0 {
		goto a3
	}
	j = T
a4:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto a5
	}
	bA = *(*int32)(unsafe.Add(a, uint32(U)+12))
	if j&3 != 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if V&31 != 26 {
		goto g
	}
	if V&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V & -131078
	bC = V
	bD = bA
a6:
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	bE = bC
	bF = bD
	bG = base.B2i32(d3&64 == 0)
a7:
	if bG != 0 {
		goto a8
	}
	bH = 1
a9:
	if bH != 0 {
		goto ba
	}
bb:
	d6 = m.G1
	if d6 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	eg = m.G1
	if eg == 1 {
		k = h
		l = f
		n = P
		o = g
		p = 3
		goto a
	}
	d = bN
	goto Q
aX:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 24
	dE = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	dG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	as = dF
	Q = dK
	R = dG
	S = dH
	bv = dI
	bw = dJ
	goto aY
q:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bM
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bJ
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = av
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 24
	bN = 0
	goto p
aZ:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	at = dR
	goto a0
a1:
	dT = m.G0
	au = dT - 16
	m.G0 = au
	bx = 12
	dU = *(*int32)(unsafe.Add(a, uint32(as+28)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU+bx)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV+328)))
	T = dW
	U = au
	av = au + bx
	goto a2
a3:
	bz = 1
	m.StepsLeft = b - 1
	dY = Fn5646(m, T, Q, R, bz, S, av)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == bz {
		bJ = T
		bK = R
		bL = S
		bM = 0
		goto q
	}
	j = dY
	goto a4
a5:
	bE = R
	bF = S
	bG = Q
	goto a7
g:
	W = int32(uint32(bA-12) >> 2)
	aw = 127
	d2 = base.B2i32(uint32(W) < uint32(aw))
	if uint32(W) < uint32(aw) {
		goto bd
	}
	bB = aw
be:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = bB<<19 | 1610612736
	bC = d2
	bD = W
	goto a6
bd:
	bB = W
	goto be
a8:
	bH = d0
	goto a9
ba:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(at == 1) != 0 {
		goto bf
	}
bg:
	goto bb
bf:
	m.StepsLeft = b - 1
	Fn5647(m, j)
	a = m.M
	b = m.StepsLeft
	bI = 1
	d5 = m.G1
	if d5 == bI {
		bJ = j
		bK = bE
		bL = bF
		bM = bI
		goto q
	}
	goto bg
bc:
	m.G0 = U + 16
	bN = j
	goto p
R:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = g
	X = base.B2i32(g == 0)
	goto S
T:
	if X != 0 {
		az = X
		goto i
	}
	ax = g & 3
	if ax != 0 {
		az = ax
		goto i
	}
	ay = ax
	goto U
V:
	m.StepsLeft = b - 1
	Fn5653(m, d, g)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		k = ay
		l = f
		n = d
		o = g
		p = 4
		goto a
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = f
	Y = base.B2i32(f == 0)
	goto Y
Z:
	if Y != 0 {
		aC = Y
		goto j
	}
	aA = f & 3
	if aA != 0 {
		aC = aA
		goto j
	}
	aB = aA
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5653(m, d, f)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		k = aB
		l = f
		n = d
		o = g
		p = 5
		goto a
	}
	goto ac
ad:
	Z = aC
	goto ae
af:
	if Z != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if er&8 != 0 {
		goto c
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn10625(m, d)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		k = Z
		l = f
		n = d
		o = g
		p = 6
		goto a
	}
	goto c
ai:
	m.G0 = e + 16
	m.StepsLeft = b
	return d
aj:
	bO = 0
	ew = m.G1
	if ew == 2 {
		goto bh
	}
	bP = bO
bi:
	eD = m.G1
	if eD == 2 {
		goto bj
	}
	bQ = bO
bk:
	eK = m.G1
	if eK == 0 {
		goto bl
	}
	aH = bP
bm:
	eM = m.G1
	bR = 0
	if base.B2i32(eM == bR)|base.B2i32(bQ == bR) != 0 {
		goto bn
	}
bo:
	eO = m.G1
	if eO == 0 {
		goto bp
	}
bq:
	eZ = m.G1
	if eZ == 1 {
		k = aD
		l = aE
		n = aF
		o = aG
		p = 7
		goto a
	}
	goto ak
bh:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bP = eC
	goto bi
br:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = bS
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + bT
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = aH
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + bT
	goto bq
bj:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bQ = eJ
	goto bk
bl:
	eL = *(*int32)(unsafe.Add(a, _consts[121]))
	aH = eL
	goto bm
bn:
	bS = 0
	m.StepsLeft = b - 1
	Fn5083(m, aH, 25342533, bS)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		goto br
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9114(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cV, eG, eH, eI, eJ, eK, eL, eM, f, eN, eO, eP, eQ, eR, eS, eT int32
	var c, eU, cW, am, eV, eW, eX, eY, eZ, x, e0, e1, e2, e3, e4, e5 int32
	var an, ao, ap, cX, bA, bB, e6, e7, e8, e9, fa, fb, fc, aq, fd, fe int32
	var bC, i, ff, cY, fg, fh, O, fi, ar, fj, bD, fk, fl, bE, fm, fn int32
	var fo, cZ, c0, fp, fq, fr, fs, as, c1, c2, c3, bF, bG, bH, ft, fu int32
	var fv, fw, fx, fy, y, fz, fA, fB, fC, fD, at, fE, fF, fG, fH, fI int32
	var z, fJ, fK, fL, fM, fN, fO, au, av, aw, c4, bI, bJ, fP, fQ, fR int32
	var fS, fT, fU, fV, ax, fW, fX, bK, j, fY, c5, fZ, f0, P, f1, ay int32
	var f2, bL, f3, f4, bM, f5, f6, f7, c6, c7, f8, f9, ga, gb, az, c8 int32
	var c9, da, bN, bO, bP, gc, gd, ge, gf, gg, gh, A, gi, gj, gk, db int32
	var gl, gm, aA, gn, gp, gq, gr, gs, B, gt, gu, gv, gw, gx, gy, aB int32
	var aC, aD, dc, bQ, bR, gz, gA, gB, gC, gD, gE, gF, aE, gG, gH, bS int32
	var k, gI, dd, gJ, gK, Q, gL, aF, gM, bT, gN, gO, bU, gP, gQ, gR int32
	var de, df, gS, gT, gU, gV, aG, dg, dh, di, bV, bW, bX, gW, gX, gY int32
	var gZ, g0, g1, C, g2, g3, g4, g5, g6, aH, g7, g8, g9, ha, hb, D int32
	var hc, hd, he, hf, hg, hh, aI, aJ, aK, dj, bY, bZ, hi, hj, hk, hl int32
	var hm, hn, ho, aL, hp, hq, b0, l, hr, dk, hs, ht, R, hu, aM, hv int32
	var b1, hw, hx, b2, hy, hz, hA, dl, dm, hB, hC, hD, hE, aN, dn, do int32
	var dp, b3, b4, b5, hF, hG, hH, hI, hJ, hK, E, hL, hM, hN, hO, hP int32
	var aO, hQ, hR, hS, hT, hU, F, hV, hW, hX, hY, hZ, h0, aP, aQ, aR int32
	var dq, b6, b7, h1, h2, h3, h4, h5, h6, h7, aS, h8, h9, b8, n, ia int32
	var dr, ib, ic, S, id, aT, ie, b9, ig, ih, ca, ii, ij, ik, ds, dt int32
	var il, im, in, io, aU, du, dv, dw, cb, cc, cd, ip, iq, ir, is, it int32
	var iu, G, iv, iw, ix, iy, iz, aV, iA, iB, iC, iD, iE, H, iF, iG int32
	var iH, iI, iJ, iK, aW, aX, aY, dx, ce, cf, iL, iM, iN, iO, iP, iQ int32
	var iR, aZ, iS, iT, cg, o, iU, dy, iV, iW, T, iX, a0, iY, ch, iZ int32
	var i0, ci, i1, i2, i3, dz, dA, i4, i5, i6, i7, a1, dB, dC, dD, cj int32
	var ck, cl, i8, i9, ja, jb, jc, jd, I, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, a2, jq, jr, js, jt, ju, jv, jw, cm, jx, dE int32
	var jy, jz, a3, jA, jB, dF, jC, dG, jD, jE, dH, dI, jF, jG, jH, jI int32
	var jJ, dJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX int32
	var a4, jY, jZ, j0, j1, j2, j3, j4, cn, j5, dK, j6, j7, a5, j8, j9 int32
	var dL, ka, dM, kb, kc, dN, dO, kd, ke, kf, kg, kh, dP, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, a6, kw, kx, ky, kz int32
	var kA, kB, kC, co, kD, dQ, kE, kF, a7, kG, kH, dR, kI, dS, kJ, kK int32
	var dT, dU, kL, kM, kN, kO, kP, dV, kQ, kR, kS, kT, kU, kV, kW, kX int32
	var kY, kZ, k0, k1, k2, k3, a8, k4, k5, k6, k7, k8, k9, la, cp, lb int32
	var dW, lc, ld, a9, le, lf, dX, lg, dY, lh, li, dZ, d0, lj, lk, ll int32
	var lm, ln, d1, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, ba, lC, lD, lE, lF, lG, lH, lI, cq, lJ, d2, lK, lL, bb, lM int32
	var lN, d3, lO, d4, lP, lQ, d5, d6, lR, lS, lT, lU, lV, d7, lW, lX int32
	var lY, lZ, l0, l1, l2, l3, l4, l5, l6, l7, l8, l9, bc, ma, mb, mc int32
	var md, me, mf, mg, cr, mh, d8, mi, mj, bd, mk, ml, d9, mm, ea, mn int32
	var mo, eb, ec, mp, mq, mr, ms, mt, ed, mu, mv, mw, mx, my, mz, mA int32
	var mB, be, mC, U, mD, mE, mF, mG, mH, p, mI, mJ, mK, mL, mM, mN int32
	var mO, bf, V, bg, bh, ee, ef, cs, mP, mQ, mR, mS, mT, mU, mV, bi int32
	var mW, mX, ct, mY, cu, q, cv, mZ, eg, m0, m1, W, m2, bj, m3, cw int32
	var m4, m5, cx, m6, m7, m8, eh, ei, m9, na, nb, nc, bk, ej, ek, el int32
	var cy, cz, cA, nd, ne, nf, ng, nh, ni, r, nj, nk, nl, nm, nn, no int32
	var bl, np, X, nq, nr, ns, nt, nu, s, nv, nw, nx, ny, nz, nA, nB int32
	var bm, Y, bn, bo, em, en, cB, nC, nD, nE, nF, nG, nH, nI, bp, nJ int32
	var nK, cC, nL, cD, t, cE, nM, eo, nN, nO, Z, nP, bq, nQ, cF, nR int32
	var nS, cG, nT, nU, nV, ep, eq, nW, nX, nY, nZ, br, er, es, et, cH int32
	var cI, cJ, n0, n1, n2, n3, n4, n5, u, n6, n7, n8, n9, oa, ob, bs int32
	var oc, cK, od, oe, of, og, oh, aa, oi, oj, ok, ol, om, v, g, bt int32
	var bu, cL, on, oo, op, oq, or, os, ot, J, ou, eu, ov, ow, K, ox int32
	var ev, oy, oz, oA, oB, bv, oC, oD, oE, cM, oF, ew, oG, ab, ac, ad int32
	var ae, oH, oI, oJ, oK, oL, oM, af, oN, oO, oP, oQ, oR, oS, bw, oT int32
	var ex, oU, oV, oW, oX, oY, ag, oZ, o0, o1, o2, o3, w, h, bx, by int32
	var cN, o4, o5, o6, o7, o8, o9, pa, L, pb, ey, pc, pd, N, pe, ez int32
	var pf, pg, ph, pi, bz, pj, pk, pl, cO, pm, eA, pn, ah, ai, aj, ak int32
	var po, pp, pq, pr, ps, pt, al, pu, pv, pw, px, py, pz, pA, pB, cP int32
	var pC, eB, pD, pE, pF, pG, pH, cQ, pI, pJ, pK, cR, cS, eC, pL, pM int32
	var pN, pO, pP, pQ, pR, eD, pS, pT, cT, pU, eE, pV, pW, pX, pY, pZ int32
	var p0, p1, cU, p2, p3, p4, p5, d, e, p6, p7, p8, p9, qa, eF, qb int32
	var qc, qd, qe, qf int32
	cV = 0
	eG = m.G1
	if eG == 2 {
		goto I
	}
	f = cV
J:
	eN = m.G1
	if eN == 2 {
		goto K
	}
	c = cV
L:
	eU = m.G1
	cW = 0
	if base.B2i32(eU == cW)|base.B2i32(c == cW) != 0 {
		goto M
	}
N:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(c == 1) != 0 {
		goto O
	}
P:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(c == 2) != 0 {
		goto Q
	}
R:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(c == 3) != 0 {
		goto S
	}
T:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(c == 4) != 0 {
		goto U
	}
V:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 5) != 0 {
		goto W
	}
X:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(c == 6) != 0 {
		goto Y
	}
Z:
	jQ = m.G1
	if base.B2i32(jQ == 0)|base.B2i32(c == 7) != 0 {
		goto aa
	}
ab:
	ko = m.G1
	if base.B2i32(ko == 0)|base.B2i32(c == 8) != 0 {
		goto ac
	}
ad:
	kW = m.G1
	if base.B2i32(kW == 0)|base.B2i32(c == 9) != 0 {
		goto ae
	}
af:
	lu = m.G1
	if base.B2i32(lu == 0)|base.B2i32(c == 10) != 0 {
		goto ag
	}
ah:
	l2 = m.G1
	if base.B2i32(l2 == 0)|base.B2i32(c == 11) != 0 {
		goto ai
	}
aj:
	mA = m.G1
	if mA == 0 {
		goto ak
	}
	be = f
al:
	mC = m.G1
	if base.B2i32(mC == 0)|base.B2i32(c == 12) != 0 {
		goto am
	}
an:
	nn = m.G1
	if nn == 0 {
		goto ao
	}
	bl = be
ap:
	np = m.G1
	if base.B2i32(np == 0)|base.B2i32(c == 13) != 0 {
		goto aq
	}
ar:
	oa = m.G1
	if oa == 0 {
		goto as
	}
	bs = bl
at:
	oc = m.G1
	if base.B2i32(oc == 0)|base.B2i32(c == 14) != 0 {
		goto au
	}
av:
	oR = m.G1
	if oR == 0 {
		goto aw
	}
	bw = bs
ax:
	oT = m.G1
	if base.B2i32(oT == 0)|base.B2i32(c == 15) != 0 {
		goto ay
	}
az:
	py = m.G1
	if py == 0 {
		goto aA
	}
	cP = bw
aB:
	pC = m.G1
	if base.B2i32(pC == 0)|base.B2i32(c == 16) != 0 {
		goto aC
	}
aD:
	m.StepsLeft = b
	return
I:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	f = eM
	goto J
a:
	p6 = m.G2
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)))
	*(*int32)(unsafe.Add(a, uint32(p7))) = e
	p8 = m.G2
	p9 = m.G2
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	eF = 4
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa + eF
	qb = m.G2
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	*(*int32)(unsafe.Add(a, uint32(qc))) = d
	qd = m.G2
	qe = m.G2
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	*(*int32)(unsafe.Add(a, uint32(qd))) = qf + eF
	m.StepsLeft = b
	return
K:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	c = eT
	goto L
M:
	am = 0
	eV = m.G1
	if eV == 2 {
		goto aE
	}
	an = 25320382
	ao = 4325
	ap = 4326
	cX = am
	bA = am
	bB = am
aF:
	e6 = m.G1
	if e6 == 2 {
		goto aG
	}
	aq = am
aH:
	fd = m.G1
	if fd == 0 {
		goto aI
	}
	i = cX
aJ:
	ff = m.G1
	cY = 0
	if base.B2i32(ff == cY)|base.B2i32(aq == cY) != 0 {
		goto aK
	}
	O = bA
aL:
	fi = m.G1
	if fi != 0 {
		goto aM
	}
	ar = i + 15
aN:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(aq == 1) != 0 {
		goto aO
	}
	bE = ar
aP:
	fm = m.G1
	fn = m.G1
	if fn != 0 {
		goto aQ
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(i)+15)))
	cZ = base.B2i32(fo != 1)
aR:
	if cZ != 0 {
		goto aS
	}
	c0 = 1
aT:
	if c0 != 0 {
		goto aU
	}
aV:
	fs = m.G1
	if fs == 0 {
		goto aW
	}
m:
	fC = m.G1
	if fC == 1 {
		d = f
		e = 0
		goto a
	}
	goto N
aE:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 24
	eZ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	an = e0
	ao = e5
	ap = e1
	cX = e2
	bA = e3
	bB = e4
	goto aF
d:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = bH
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bF
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = bG
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = bB
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 24
	goto m
aG:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	aq = fc
	goto aH
aI:
	fe = m.G0
	bC = fe - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = 2
	i = bC
	goto aJ
aK:
	m.StepsLeft = b - 1
	fg = Fn10664(m, an)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		bF = an
		bG = bA
		bH = 0
		goto d
	}
	O = fg
	goto aL
aM:
	ar = an
	goto aN
aO:
	bD = 1
	m.StepsLeft = b - 1
	fk = Fn10649(m, O, bD, ar)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == bD {
		bF = ar
		bG = O
		bH = bD
		goto d
	}
	bE = fk
	goto aP
aQ:
	cZ = bB
	goto aR
aS:
	c0 = fm
	goto aT
aU:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(aq == 2) != 0 {
		goto aX
	}
aY:
	fr = m.G1
	if fr == 0 {
		goto aZ
	}
	goto aV
aX:
	m.StepsLeft = b - 1
	Fn10643(m, O)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		bF = bE
		bG = O
		bH = 2
		goto d
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	as = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(as+20))) = 4981
	if ap != 0 {
		goto a0
	}
	c1 = 3299
a1:
	*(*int32)(unsafe.Add(a, uint32(as+16))) = c1
	if ao != 0 {
		goto a2
	}
	c2 = 4974
a3:
	*(*int32)(unsafe.Add(a, uint32(as+12))) = c2
	c3 = 8
	*(*int32)(unsafe.Add(a, uint32(as+c3))) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + c3
	m.G0 = i + 16
	goto m
a0:
	c1 = ap
	goto a1
a2:
	c2 = ao
	goto a3
O:
	at = 0
	fE = m.G1
	if fE == 2 {
		goto a4
	}
	au = 25172746
	av = 4325
	aw = 4326
	c4 = at
	bI = at
	bJ = at
a5:
	fP = m.G1
	if fP == 2 {
		goto a6
	}
	ax = at
a7:
	fW = m.G1
	if fW == 0 {
		goto a8
	}
	j = c4
a9:
	fY = m.G1
	c5 = 0
	if base.B2i32(fY == c5)|base.B2i32(ax == c5) != 0 {
		goto ba
	}
	P = bI
bb:
	f1 = m.G1
	if f1 != 0 {
		goto bc
	}
	ay = j + 15
bd:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(ax == 1) != 0 {
		goto be
	}
	bM = ay
bf:
	f5 = m.G1
	f6 = m.G1
	if f6 != 0 {
		goto bg
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+15)))
	c6 = base.B2i32(f7 != 1)
bh:
	if c6 != 0 {
		goto bi
	}
	c7 = 1
bj:
	if c7 != 0 {
		goto bk
	}
bl:
	gb = m.G1
	if gb == 0 {
		goto bm
	}
n:
	db = 1
	gl = m.G1
	if gl == db {
		d = f
		e = db
		goto a
	}
	goto P
a4:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 24
	fI = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = *(*int32)(unsafe.Add(a, uint32(z)))
	fK = *(*int32)(unsafe.Add(a, uint32(z)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(z)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(z)+20))
	fO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	au = fJ
	av = fO
	aw = fK
	c4 = fL
	bI = fM
	bJ = fN
	goto a5
e:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bP
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 4
	gh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = bN
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bJ
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 24
	goto n
a6:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	ax = fV
	goto a7
a8:
	fX = m.G0
	bK = fX - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = 2
	j = bK
	goto a9
ba:
	m.StepsLeft = b - 1
	fZ = Fn10664(m, au)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		bN = au
		bO = bI
		bP = 0
		goto e
	}
	P = fZ
	goto bb
bc:
	ay = au
	goto bd
be:
	bL = 1
	m.StepsLeft = b - 1
	f3 = Fn10649(m, P, bL, ay)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == bL {
		bN = ay
		bO = P
		bP = bL
		goto e
	}
	bM = f3
	goto bf
bg:
	c6 = bJ
	goto bh
bi:
	c7 = f5
	goto bj
bk:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(ax == 2) != 0 {
		goto bn
	}
bo:
	ga = m.G1
	if ga == 0 {
		goto bp
	}
	goto bl
bn:
	m.StepsLeft = b - 1
	Fn10643(m, P)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		bN = bM
		bO = P
		bP = 2
		goto e
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(az+20))) = 4981
	if aw != 0 {
		goto bq
	}
	c8 = 3299
br:
	*(*int32)(unsafe.Add(a, uint32(az+16))) = c8
	if av != 0 {
		goto bs
	}
	c9 = 4974
bt:
	*(*int32)(unsafe.Add(a, uint32(az+12))) = c9
	da = 8
	*(*int32)(unsafe.Add(a, uint32(az+da))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + da
	m.G0 = j + 16
	goto n
bq:
	c8 = aw
	goto br
bs:
	c9 = av
	goto bt
Q:
	aA = 0
	gn = m.G1
	if gn == 2 {
		goto bu
	}
	aB = 25172669
	aC = 4325
	aD = 4326
	dc = aA
	bQ = aA
	bR = aA
bv:
	gz = m.G1
	if gz == 2 {
		goto bw
	}
	aE = aA
bx:
	gG = m.G1
	if gG == 0 {
		goto by
	}
	k = dc
bz:
	gI = m.G1
	dd = 0
	if base.B2i32(gI == dd)|base.B2i32(aE == dd) != 0 {
		goto bA
	}
	Q = bQ
bB:
	gL = m.G1
	if gL != 0 {
		goto bC
	}
	aF = k + 15
bD:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(aE == 1) != 0 {
		goto bE
	}
	bU = aF
bF:
	gP = m.G1
	gQ = m.G1
	if gQ != 0 {
		goto bG
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	de = base.B2i32(gR != 1)
bH:
	if de != 0 {
		goto bI
	}
	df = 1
bJ:
	if df != 0 {
		goto bK
	}
bL:
	gV = m.G1
	if gV == 0 {
		goto bM
	}
o:
	g5 = m.G1
	if g5 == 1 {
		d = f
		e = 2
		goto a
	}
	goto R
bu:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 24
	gs = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(B)))
	gu = *(*int32)(unsafe.Add(a, uint32(B)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(B)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(B)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aB = gt
	aC = gy
	aD = gu
	dc = gv
	bQ = gw
	bR = gx
	goto bv
f:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = bX
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = bW
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bR
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 24
	goto o
bw:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	aE = gF
	goto bx
by:
	gH = m.G0
	bS = gH - 16
	m.G0 = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = 2
	k = bS
	goto bz
bA:
	m.StepsLeft = b - 1
	gJ = Fn10664(m, aB)
	a = m.M
	b = m.StepsLeft
	gK = m.G1
	if gK == 1 {
		bV = aB
		bW = bQ
		bX = 0
		goto f
	}
	Q = gJ
	goto bB
bC:
	aF = aB
	goto bD
bE:
	bT = 1
	m.StepsLeft = b - 1
	gN = Fn10649(m, Q, bT, aF)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == bT {
		bV = aF
		bW = Q
		bX = bT
		goto f
	}
	bU = gN
	goto bF
bG:
	de = bR
	goto bH
bI:
	df = gP
	goto bJ
bK:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(aE == 2) != 0 {
		goto bN
	}
bO:
	gU = m.G1
	if gU == 0 {
		goto bP
	}
	goto bL
bN:
	m.StepsLeft = b - 1
	Fn10643(m, Q)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		bV = bU
		bW = Q
		bX = 2
		goto f
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	aG = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(aG+20))) = 4981
	if aD != 0 {
		goto bQ
	}
	dg = 3299
bR:
	*(*int32)(unsafe.Add(a, uint32(aG+16))) = dg
	if aC != 0 {
		goto bS
	}
	dh = 4974
bT:
	*(*int32)(unsafe.Add(a, uint32(aG+12))) = dh
	di = 8
	*(*int32)(unsafe.Add(a, uint32(aG+di))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + di
	m.G0 = k + 16
	goto o
bQ:
	dg = aD
	goto bR
bS:
	dh = aC
	goto bT
S:
	aH = 0
	g7 = m.G1
	if g7 == 2 {
		goto bU
	}
	aI = 25306492
	aJ = 4327
	aK = 3299
	dj = aH
	bY = aH
	bZ = aH
bV:
	hi = m.G1
	if hi == 2 {
		goto bW
	}
	aL = aH
bX:
	hp = m.G1
	if hp == 0 {
		goto bY
	}
	l = dj
bZ:
	hr = m.G1
	dk = 0
	if base.B2i32(hr == dk)|base.B2i32(aL == dk) != 0 {
		goto b0
	}
	R = bY
b1:
	hu = m.G1
	if hu != 0 {
		goto b2
	}
	aM = l + 15
b3:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(aL == 1) != 0 {
		goto b4
	}
	b2 = aM
b5:
	hy = m.G1
	hz = m.G1
	if hz != 0 {
		goto b6
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	dl = base.B2i32(hA != 1)
b7:
	if dl != 0 {
		goto b8
	}
	dm = 1
b9:
	if dm != 0 {
		goto ca
	}
cb:
	hE = m.G1
	if hE == 0 {
		goto cc
	}
p:
	hO = m.G1
	if hO == 1 {
		d = f
		e = 3
		goto a
	}
	goto T
bU:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 24
	hb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(D)))
	hd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	he = *(*int32)(unsafe.Add(a, uint32(D)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(D)+16))
	hg = *(*int32)(unsafe.Add(a, uint32(D)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aI = hc
	aJ = hh
	aK = hd
	dj = he
	bY = hf
	bZ = hg
	goto bV
g:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = b5
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b4
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bZ
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 24
	goto p
bW:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 4
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	aL = ho
	goto bX
bY:
	hq = m.G0
	b0 = hq - 16
	m.G0 = b0
	*(*int32)(unsafe.Add(a, uint32(b0)+8)) = 2
	l = b0
	goto bZ
b0:
	m.StepsLeft = b - 1
	hs = Fn10664(m, aI)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		b3 = aI
		b4 = bY
		b5 = 0
		goto g
	}
	R = hs
	goto b1
b2:
	aM = aI
	goto b3
b4:
	b1 = 1
	m.StepsLeft = b - 1
	hw = Fn10649(m, R, b1, aM)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == b1 {
		b3 = aM
		b4 = R
		b5 = b1
		goto g
	}
	b2 = hw
	goto b5
b6:
	dl = bZ
	goto b7
b8:
	dm = hy
	goto b9
ca:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(aL == 2) != 0 {
		goto cd
	}
ce:
	hD = m.G1
	if hD == 0 {
		goto cf
	}
	goto cb
cd:
	m.StepsLeft = b - 1
	Fn10643(m, R)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		b3 = b2
		b4 = R
		b5 = 2
		goto g
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	aN = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aN+20))) = 4981
	if aK != 0 {
		goto cg
	}
	dn = 3299
ch:
	*(*int32)(unsafe.Add(a, uint32(aN+16))) = dn
	if aJ != 0 {
		goto ci
	}
	do = 4974
cj:
	*(*int32)(unsafe.Add(a, uint32(aN+12))) = do
	dp = 8
	*(*int32)(unsafe.Add(a, uint32(aN+dp))) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + dp
	m.G0 = l + 16
	goto p
cg:
	dn = aK
	goto ch
ci:
	do = aJ
	goto cj
U:
	aO = 0
	hQ = m.G1
	if hQ == 2 {
		goto ck
	}
	aP = 25318395
	aQ = 4328
	aR = 4329
	dq = aO
	b6 = aO
	b7 = aO
cl:
	h1 = m.G1
	if h1 == 2 {
		goto cm
	}
	aS = aO
cn:
	h8 = m.G1
	if h8 == 0 {
		goto co
	}
	n = dq
cp:
	ia = m.G1
	dr = 0
	if base.B2i32(ia == dr)|base.B2i32(aS == dr) != 0 {
		goto cq
	}
	S = b6
cr:
	id = m.G1
	if id != 0 {
		goto cs
	}
	aT = n + 15
ct:
	ie = m.G1
	if base.B2i32(ie == 0)|base.B2i32(aS == 1) != 0 {
		goto cu
	}
	ca = aT
cv:
	ii = m.G1
	ij = m.G1
	if ij != 0 {
		goto cw
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(n)+15)))
	ds = base.B2i32(ik != 1)
cx:
	if ds != 0 {
		goto cy
	}
	dt = 1
cz:
	if dt != 0 {
		goto cA
	}
cB:
	io = m.G1
	if io == 0 {
		goto cC
	}
q:
	iy = m.G1
	if iy == 1 {
		d = f
		e = 4
		goto a
	}
	goto V
ck:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 24
	hU = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = *(*int32)(unsafe.Add(a, uint32(F)))
	hW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	hZ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aP = hV
	aQ = h0
	aR = hW
	dq = hX
	b6 = hY
	b7 = hZ
	goto cl
h:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = cd
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(G))) = cb
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = cc
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = b7
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 24
	goto q
cm:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aS = h7
	goto cn
co:
	h9 = m.G0
	b8 = h9 - 16
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = 2
	n = b8
	goto cp
cq:
	m.StepsLeft = b - 1
	ib = Fn10664(m, aP)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		cb = aP
		cc = b6
		cd = 0
		goto h
	}
	S = ib
	goto cr
cs:
	aT = aP
	goto ct
cu:
	b9 = 1
	m.StepsLeft = b - 1
	ig = Fn10649(m, S, b9, aT)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == b9 {
		cb = aT
		cc = S
		cd = b9
		goto h
	}
	ca = ig
	goto cv
cw:
	ds = b7
	goto cx
cy:
	dt = ii
	goto cz
cA:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(aS == 2) != 0 {
		goto cD
	}
cE:
	in = m.G1
	if in == 0 {
		goto cF
	}
	goto cB
cD:
	m.StepsLeft = b - 1
	Fn10643(m, S)
	a = m.M
	b = m.StepsLeft
	im = m.G1
	if im == 1 {
		cb = ca
		cc = S
		cd = 2
		goto h
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	aU = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(aU+20))) = 4981
	if aR != 0 {
		goto cG
	}
	du = 3299
cH:
	*(*int32)(unsafe.Add(a, uint32(aU+16))) = du
	if aQ != 0 {
		goto cI
	}
	dv = 4974
cJ:
	*(*int32)(unsafe.Add(a, uint32(aU+12))) = dv
	dw = 8
	*(*int32)(unsafe.Add(a, uint32(aU+dw))) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + dw
	m.G0 = n + 16
	goto q
cG:
	du = aR
	goto cH
cI:
	dv = aQ
	goto cJ
W:
	aV = 0
	iA = m.G1
	if iA == 2 {
		goto cK
	}
	aW = 25294846
	aX = 4328
	aY = 4329
	dx = aV
	ce = aV
	cf = aV
cL:
	iL = m.G1
	if iL == 2 {
		goto cM
	}
	aZ = aV
cN:
	iS = m.G1
	if iS == 0 {
		goto cO
	}
	o = dx
cP:
	iU = m.G1
	dy = 0
	if base.B2i32(iU == dy)|base.B2i32(aZ == dy) != 0 {
		goto cQ
	}
	T = ce
cR:
	iX = m.G1
	if iX != 0 {
		goto cS
	}
	a0 = o + 15
cT:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(aZ == 1) != 0 {
		goto cU
	}
	ci = a0
cV:
	i1 = m.G1
	i2 = m.G1
	if i2 != 0 {
		goto cW
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	dz = base.B2i32(i3 != 1)
cX:
	if dz != 0 {
		goto cY
	}
	dA = 1
cZ:
	if dA != 0 {
		goto c0
	}
c1:
	i7 = m.G1
	if i7 == 0 {
		goto c2
	}
r:
	jh = m.G1
	if jh == 1 {
		d = f
		e = 5
		goto a
	}
	goto X
cK:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 24
	iE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(H)))
	iG = *(*int32)(unsafe.Add(a, uint32(H)+8))
	iH = *(*int32)(unsafe.Add(a, uint32(H)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(H)+16))
	iJ = *(*int32)(unsafe.Add(a, uint32(H)+20))
	iK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aW = iF
	aX = iK
	aY = iG
	dx = iH
	ce = iI
	cf = iJ
	goto cL
i:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = cl
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ck
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = cf
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 24
	goto r
cM:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 4
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	aZ = iR
	goto cN
cO:
	iT = m.G0
	cg = iT - 16
	m.G0 = cg
	*(*int32)(unsafe.Add(a, uint32(cg)+8)) = 2
	o = cg
	goto cP
cQ:
	m.StepsLeft = b - 1
	iV = Fn10664(m, aW)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		cj = aW
		ck = ce
		cl = 0
		goto i
	}
	T = iV
	goto cR
cS:
	a0 = aW
	goto cT
cU:
	ch = 1
	m.StepsLeft = b - 1
	iZ = Fn10649(m, T, ch, a0)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == ch {
		cj = a0
		ck = T
		cl = ch
		goto i
	}
	ci = iZ
	goto cV
cW:
	dz = cf
	goto cX
cY:
	dA = i1
	goto cZ
c0:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(aZ == 2) != 0 {
		goto c3
	}
c4:
	i6 = m.G1
	if i6 == 0 {
		goto c5
	}
	goto c1
c3:
	m.StepsLeft = b - 1
	Fn10643(m, T)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		cj = ci
		ck = T
		cl = 2
		goto i
	}
	goto c4
c5:
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	a1 = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(a1+20))) = 4981
	if aY != 0 {
		goto c6
	}
	dB = 3299
c7:
	*(*int32)(unsafe.Add(a, uint32(a1+16))) = dB
	if aX != 0 {
		goto c8
	}
	dC = 4974
c9:
	*(*int32)(unsafe.Add(a, uint32(a1+12))) = dC
	dD = 8
	*(*int32)(unsafe.Add(a, uint32(a1+dD))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + dD
	m.G0 = o + 16
	goto r
c6:
	dB = aY
	goto c7
c8:
	dC = aX
	goto c9
Y:
	jj = m.G1
	if jj == 2 {
		goto da
	}
	a2 = 25320382
db:
	jq = m.G1
	if jq == 2 {
		goto dc
	}
	cm = 0
dd:
	jx = m.G1
	dE = 0
	if base.B2i32(jx == dE)|base.B2i32(cm == dE) != 0 {
		goto de
	}
	a3 = a2
df:
	jA = m.G1
	if base.B2i32(jA == 0)|base.B2i32(cm == 1) != 0 {
		goto dg
	}
	dG = a3
dh:
	jD = m.G1
	if jD == 0 {
		goto di
	}
s:
	jP = m.G1
	if jP == 1 {
		d = f
		e = 6
		goto a
	}
	goto Z
da:
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm - 4
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	a2 = jp
	goto db
t:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = dI
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	dJ = 4
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + dJ
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = dH
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO + dJ
	goto s
dc:
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt - 4
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	cm = jw
	goto dd
de:
	m.StepsLeft = b - 1
	jy = Fn10012(m, a2)
	a = m.M
	b = m.StepsLeft
	jz = m.G1
	if jz == 1 {
		dH = a2
		dI = 0
		goto t
	}
	a3 = jy
	goto df
dg:
	m.StepsLeft = b - 1
	jB = Fn10642(m, a3)
	a = m.M
	b = m.StepsLeft
	dF = 1
	jC = m.G1
	if jC == dF {
		dH = a3
		dI = dF
		goto t
	}
	dG = jB
	goto dh
di:
	jE = 1
	*(*uint8)(unsafe.Add(a, uint32(dG+8))) = uint8(jE)
	goto s
aa:
	jR = m.G1
	if jR == 2 {
		goto dj
	}
	a4 = 25172746
dk:
	jY = m.G1
	if jY == 2 {
		goto dl
	}
	cn = 0
dm:
	j5 = m.G1
	dK = 0
	if base.B2i32(j5 == dK)|base.B2i32(cn == dK) != 0 {
		goto dn
	}
	a5 = a4
do:
	j8 = m.G1
	if base.B2i32(j8 == 0)|base.B2i32(cn == 1) != 0 {
		goto dp
	}
	dM = a5
dq:
	kb = m.G1
	if kb == 0 {
		goto dr
	}
u:
	kn = m.G1
	if kn == 1 {
		d = f
		e = 7
		goto a
	}
	goto ab
dj:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	a4 = jX
	goto dk
v:
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = dO
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	dP = 4
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + dP
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kj))) = dN
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km + dP
	goto u
dl:
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 - 4
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	cn = j4
	goto dm
dn:
	m.StepsLeft = b - 1
	j6 = Fn10012(m, a4)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == 1 {
		dN = a4
		dO = 0
		goto v
	}
	a5 = j6
	goto do
dp:
	m.StepsLeft = b - 1
	j9 = Fn10642(m, a5)
	a = m.M
	b = m.StepsLeft
	dL = 1
	ka = m.G1
	if ka == dL {
		dN = a5
		dO = dL
		goto v
	}
	dM = j9
	goto dq
dr:
	kc = 1
	*(*uint8)(unsafe.Add(a, uint32(dM+8))) = uint8(kc)
	goto u
ac:
	kp = m.G1
	if kp == 2 {
		goto ds
	}
	a6 = 25172669
dt:
	kw = m.G1
	if kw == 2 {
		goto du
	}
	co = 0
dv:
	kD = m.G1
	dQ = 0
	if base.B2i32(kD == dQ)|base.B2i32(co == dQ) != 0 {
		goto dw
	}
	a7 = a6
dx:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(co == 1) != 0 {
		goto dy
	}
	dS = a7
dz:
	kJ = m.G1
	if kJ == 0 {
		goto dA
	}
w:
	kV = m.G1
	if kV == 1 {
		d = f
		e = 8
		goto a
	}
	goto ad
ds:
	kq = m.G2
	kr = m.G2
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = ks - 4
	kt = m.G2
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	a6 = kv
	goto dt
x:
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kM))) = dU
	kN = m.G2
	kO = m.G2
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	dV = 4
	*(*int32)(unsafe.Add(a, uint32(kN))) = kP + dV
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = dT
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU + dV
	goto w
du:
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz - 4
	kA = m.G2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	co = kC
	goto dv
dw:
	m.StepsLeft = b - 1
	kE = Fn10012(m, a6)
	a = m.M
	b = m.StepsLeft
	kF = m.G1
	if kF == 1 {
		dT = a6
		dU = 0
		goto x
	}
	a7 = kE
	goto dx
dy:
	m.StepsLeft = b - 1
	kH = Fn10642(m, a7)
	a = m.M
	b = m.StepsLeft
	dR = 1
	kI = m.G1
	if kI == dR {
		dT = a7
		dU = dR
		goto x
	}
	dS = kH
	goto dz
dA:
	kK = 1
	*(*uint8)(unsafe.Add(a, uint32(dS+8))) = uint8(kK)
	goto w
ae:
	kX = m.G1
	if kX == 2 {
		goto dB
	}
	a8 = 25306492
dC:
	k4 = m.G1
	if k4 == 2 {
		goto dD
	}
	cp = 0
dE:
	lb = m.G1
	dW = 0
	if base.B2i32(lb == dW)|base.B2i32(cp == dW) != 0 {
		goto dF
	}
	a9 = a8
dG:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(cp == 1) != 0 {
		goto dH
	}
	dY = a9
dI:
	lh = m.G1
	if lh == 0 {
		goto dJ
	}
y:
	lt = m.G1
	if lt == 1 {
		d = f
		e = 9
		goto a
	}
	goto af
dB:
	kY = m.G2
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	*(*int32)(unsafe.Add(a, uint32(kY))) = k0 - 4
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	a8 = k3
	goto dC
z:
	lj = m.G2
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = d0
	ll = m.G2
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	d1 = 4
	*(*int32)(unsafe.Add(a, uint32(ll))) = ln + d1
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = dZ
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + d1
	goto y
dD:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	cp = la
	goto dE
dF:
	m.StepsLeft = b - 1
	lc = Fn10012(m, a8)
	a = m.M
	b = m.StepsLeft
	ld = m.G1
	if ld == 1 {
		dZ = a8
		d0 = 0
		goto z
	}
	a9 = lc
	goto dG
dH:
	m.StepsLeft = b - 1
	lf = Fn10642(m, a9)
	a = m.M
	b = m.StepsLeft
	dX = 1
	lg = m.G1
	if lg == dX {
		dZ = a9
		d0 = dX
		goto z
	}
	dY = lf
	goto dI
dJ:
	li = 1
	*(*uint8)(unsafe.Add(a, uint32(dY+8))) = uint8(li)
	goto y
ag:
	lv = m.G1
	if lv == 2 {
		goto dK
	}
	ba = 25318395
dL:
	lC = m.G1
	if lC == 2 {
		goto dM
	}
	cq = 0
dN:
	lJ = m.G1
	d2 = 0
	if base.B2i32(lJ == d2)|base.B2i32(cq == d2) != 0 {
		goto dO
	}
	bb = ba
dP:
	lM = m.G1
	if base.B2i32(lM == 0)|base.B2i32(cq == 1) != 0 {
		goto dQ
	}
	d4 = bb
dR:
	lP = m.G1
	if lP == 0 {
		goto dS
	}
A:
	l1 = m.G1
	if l1 == 1 {
		d = f
		e = 10
		goto a
	}
	goto ah
dK:
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly - 4
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	ba = lB
	goto dL
B:
	lR = m.G2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	*(*int32)(unsafe.Add(a, uint32(lS))) = d6
	lT = m.G2
	lU = m.G2
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	d7 = 4
	*(*int32)(unsafe.Add(a, uint32(lT))) = lV + d7
	lW = m.G2
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	*(*int32)(unsafe.Add(a, uint32(lX))) = d5
	lY = m.G2
	lZ = m.G2
	l0 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l0 + d7
	goto A
dM:
	lD = m.G2
	lE = m.G2
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(lD))) = lF - 4
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	cq = lI
	goto dN
dO:
	m.StepsLeft = b - 1
	lK = Fn10012(m, ba)
	a = m.M
	b = m.StepsLeft
	lL = m.G1
	if lL == 1 {
		d5 = ba
		d6 = 0
		goto B
	}
	bb = lK
	goto dP
dQ:
	m.StepsLeft = b - 1
	lN = Fn10642(m, bb)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	lO = m.G1
	if lO == d3 {
		d5 = bb
		d6 = d3
		goto B
	}
	d4 = lN
	goto dR
dS:
	lQ = 1
	*(*uint8)(unsafe.Add(a, uint32(d4+8))) = uint8(lQ)
	goto A
ai:
	l3 = m.G1
	if l3 == 2 {
		goto dT
	}
	bc = 25294846
dU:
	ma = m.G1
	if ma == 2 {
		goto dV
	}
	cr = 0
dW:
	mh = m.G1
	d8 = 0
	if base.B2i32(mh == d8)|base.B2i32(cr == d8) != 0 {
		goto dX
	}
	bd = bc
dY:
	mk = m.G1
	if base.B2i32(mk == 0)|base.B2i32(cr == 1) != 0 {
		goto dZ
	}
	ea = bd
d0:
	mn = m.G1
	if mn == 0 {
		goto d1
	}
C:
	mz = m.G1
	if mz == 1 {
		d = f
		e = 11
		goto a
	}
	goto aj
dT:
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 - 4
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	bc = l9
	goto dU
D:
	mp = m.G2
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	*(*int32)(unsafe.Add(a, uint32(mq))) = ec
	mr = m.G2
	ms = m.G2
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	ed = 4
	*(*int32)(unsafe.Add(a, uint32(mr))) = mt + ed
	mu = m.G2
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	*(*int32)(unsafe.Add(a, uint32(mv))) = eb
	mw = m.G2
	mx = m.G2
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	*(*int32)(unsafe.Add(a, uint32(mw))) = my + ed
	goto C
dV:
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md - 4
	me = m.G2
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	cr = mg
	goto dW
dX:
	m.StepsLeft = b - 1
	mi = Fn10012(m, bc)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		eb = bc
		ec = 0
		goto D
	}
	bd = mi
	goto dY
dZ:
	m.StepsLeft = b - 1
	ml = Fn10642(m, bd)
	a = m.M
	b = m.StepsLeft
	d9 = 1
	mm = m.G1
	if mm == d9 {
		eb = bd
		ec = d9
		goto D
	}
	ea = ml
	goto d0
d1:
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(ea+8))) = uint8(mo)
	goto C
ak:
	mB = *(*int32)(unsafe.Add(a, _consts[33]))
	be = mB + 556
	goto al
am:
	U = 0
	mD = m.G1
	if mD == 2 {
		goto d2
	}
	bf = 25342530
	V = be
	bg = U
	bh = 4330
	ee = U
	ef = U
	cs = U
d3:
	mP = m.G1
	if mP == 2 {
		goto d4
	}
	bi = U
d5:
	mW = m.G1
	if mW == 0 {
		goto d6
	}
	q = ee
	cv = ef
d7:
	mZ = m.G1
	eg = 0
	if base.B2i32(mZ == eg)|base.B2i32(bi == eg) != 0 {
		goto d8
	}
	W = cv
d9:
	m2 = m.G1
	if m2 != 0 {
		goto ea
	}
	bj = q + 15
eb:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(bi == 1) != 0 {
		goto ec
	}
	cx = bj
ed:
	m6 = m.G1
	m7 = m.G1
	if m7 != 0 {
		goto ee
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+15)))
	eh = base.B2i32(m8 != 1)
ef:
	if eh != 0 {
		goto eg
	}
	ei = 1
eh:
	if ei != 0 {
		goto ei
	}
ej:
	nc = m.G1
	if nc == 0 {
		goto ek
	}
E:
	nm = m.G1
	if nm == 1 {
		d = be
		e = 12
		goto a
	}
	goto an
d2:
	mE = m.G2
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mG - 28
	mH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = *(*int32)(unsafe.Add(a, uint32(p)))
	mJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	mK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	mL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mM = *(*int32)(unsafe.Add(a, uint32(p)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(p)+24))
	mO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bf = mI
	V = mO
	bg = mJ
	bh = mK
	ee = mL
	ef = mM
	cs = mN
	goto d3
j:
	nd = m.G2
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	*(*int32)(unsafe.Add(a, uint32(ne))) = cA
	nf = m.G2
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	*(*int32)(unsafe.Add(a, uint32(nf))) = nh + 4
	ni = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(r))) = cy
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = cz
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = cs
	nj = m.G2
	nk = m.G2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	*(*int32)(unsafe.Add(a, uint32(nj))) = nl + 28
	goto E
d4:
	mQ = m.G2
	mR = m.G2
	mS = *(*int32)(unsafe.Add(a, uint32(mR)))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mS - 4
	mT = m.G2
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	bi = mV
	goto d5
d6:
	mX = m.G0
	ct = mX - 16
	m.G0 = ct
	if V != 0 {
		goto el
	}
	cu = 2
em:
	*(*int32)(unsafe.Add(a, uint32(ct)+8)) = cu
	q = ct
	cv = cu
	goto d7
el:
	mY = *(*int32)(unsafe.Add(a, uint32(V)))
	cu = mY
	goto em
d8:
	m.StepsLeft = b - 1
	m0 = Fn10664(m, bf)
	a = m.M
	b = m.StepsLeft
	m1 = m.G1
	if m1 == 1 {
		cy = bf
		cz = cv
		cA = 0
		goto j
	}
	W = m0
	goto d9
ea:
	bj = bf
	goto eb
ec:
	cw = 1
	m.StepsLeft = b - 1
	m4 = Fn10649(m, W, cw, bj)
	a = m.M
	b = m.StepsLeft
	m5 = m.G1
	if m5 == cw {
		cy = bj
		cz = W
		cA = cw
		goto j
	}
	cx = m4
	goto ed
ee:
	eh = cs
	goto ef
eg:
	ei = m6
	goto eh
ei:
	m9 = m.G1
	if base.B2i32(m9 == 0)|base.B2i32(bi == 2) != 0 {
		goto en
	}
eo:
	nb = m.G1
	if nb == 0 {
		goto ep
	}
	goto ej
en:
	m.StepsLeft = b - 1
	Fn10643(m, W)
	a = m.M
	b = m.StepsLeft
	na = m.G1
	if na == 1 {
		cy = cx
		cz = W
		cA = 2
		goto j
	}
	goto eo
ep:
	base.Wasm_trap_unreachable()
	for {
	}
ek:
	bk = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(bk+20))) = 4981
	if bh != 0 {
		goto eq
	}
	ej = 4982
er:
	*(*int32)(unsafe.Add(a, uint32(bk+16))) = ej
	if bg != 0 {
		goto es
	}
	ek = 4983
et:
	*(*int32)(unsafe.Add(a, uint32(bk+12))) = ek
	el = 8
	*(*int32)(unsafe.Add(a, uint32(bk+el))) = V
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + el
	m.G0 = q + 16
	goto E
eq:
	ej = bh
	goto er
es:
	ek = bg
	goto et
ao:
	no = *(*int32)(unsafe.Add(a, _consts[33]))
	bl = no + 556
	goto ap
aq:
	X = 0
	nq = m.G1
	if nq == 2 {
		goto eu
	}
	bm = 25321190
	Y = bl
	bn = X
	bo = 4330
	em = X
	en = X
	cB = X
ev:
	nC = m.G1
	if nC == 2 {
		goto ew
	}
	bp = X
ex:
	nJ = m.G1
	if nJ == 0 {
		goto ey
	}
	t = em
	cE = en
ez:
	nM = m.G1
	eo = 0
	if base.B2i32(nM == eo)|base.B2i32(bp == eo) != 0 {
		goto eA
	}
	Z = cE
eB:
	nP = m.G1
	if nP != 0 {
		goto eC
	}
	bq = t + 15
eD:
	nQ = m.G1
	if base.B2i32(nQ == 0)|base.B2i32(bp == 1) != 0 {
		goto eE
	}
	cG = bq
eF:
	nT = m.G1
	nU = m.G1
	if nU != 0 {
		goto eG
	}
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+15)))
	ep = base.B2i32(nV != 1)
eH:
	if ep != 0 {
		goto eI
	}
	eq = 1
eJ:
	if eq != 0 {
		goto eK
	}
eL:
	nZ = m.G1
	if nZ == 0 {
		goto eM
	}
F:
	n9 = m.G1
	if n9 == 1 {
		d = bl
		e = 13
		goto a
	}
	goto ar
eu:
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt - 28
	nu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(nu)))
	nv = *(*int32)(unsafe.Add(a, uint32(s)))
	nw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	nx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ny = *(*int32)(unsafe.Add(a, uint32(s)+16))
	nz = *(*int32)(unsafe.Add(a, uint32(s)+20))
	nA = *(*int32)(unsafe.Add(a, uint32(s)+24))
	nB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bm = nv
	Y = nB
	bn = nw
	bo = nx
	em = ny
	en = nz
	cB = nA
	goto ev
k:
	n0 = m.G2
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	*(*int32)(unsafe.Add(a, uint32(n1))) = cJ
	n2 = m.G2
	n3 = m.G2
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	*(*int32)(unsafe.Add(a, uint32(n2))) = n4 + 4
	n5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(n5)))
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = cI
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = cB
	n6 = m.G2
	n7 = m.G2
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8 + 28
	goto F
ew:
	nD = m.G2
	nE = m.G2
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(nD))) = nF - 4
	nG = m.G2
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	bp = nI
	goto ex
ey:
	nK = m.G0
	cC = nK - 16
	m.G0 = cC
	if Y != 0 {
		goto eN
	}
	cD = 2
eO:
	*(*int32)(unsafe.Add(a, uint32(cC)+8)) = cD
	t = cC
	cE = cD
	goto ez
eN:
	nL = *(*int32)(unsafe.Add(a, uint32(Y)))
	cD = nL
	goto eO
eA:
	m.StepsLeft = b - 1
	nN = Fn10664(m, bm)
	a = m.M
	b = m.StepsLeft
	nO = m.G1
	if nO == 1 {
		cH = bm
		cI = cE
		cJ = 0
		goto k
	}
	Z = nN
	goto eB
eC:
	bq = bm
	goto eD
eE:
	cF = 1
	m.StepsLeft = b - 1
	nR = Fn10649(m, Z, cF, bq)
	a = m.M
	b = m.StepsLeft
	nS = m.G1
	if nS == cF {
		cH = bq
		cI = Z
		cJ = cF
		goto k
	}
	cG = nR
	goto eF
eG:
	ep = cB
	goto eH
eI:
	eq = nT
	goto eJ
eK:
	nW = m.G1
	if base.B2i32(nW == 0)|base.B2i32(bp == 2) != 0 {
		goto eP
	}
eQ:
	nY = m.G1
	if nY == 0 {
		goto eR
	}
	goto eL
eP:
	m.StepsLeft = b - 1
	Fn10643(m, Z)
	a = m.M
	b = m.StepsLeft
	nX = m.G1
	if nX == 1 {
		cH = cG
		cI = Z
		cJ = 2
		goto k
	}
	goto eQ
eR:
	base.Wasm_trap_unreachable()
	for {
	}
eM:
	br = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(br+20))) = 4981
	if bo != 0 {
		goto eS
	}
	er = 4982
eT:
	*(*int32)(unsafe.Add(a, uint32(br+16))) = er
	if bn != 0 {
		goto eU
	}
	es = 4983
eV:
	*(*int32)(unsafe.Add(a, uint32(br+12))) = es
	et = 8
	*(*int32)(unsafe.Add(a, uint32(br+et))) = Y
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + et
	m.G0 = t + 16
	goto F
eS:
	er = bo
	goto eT
eU:
	es = bn
	goto eV
as:
	ob = *(*int32)(unsafe.Add(a, _consts[122]))
	bs = ob
	goto at
au:
	cK = 0
	od = m.G1
	if od == 2 {
		goto eW
	}
	v = bs
	g = 25341220
	bt = 4331
	bu = cK
	cL = cK
eX:
	on = m.G1
	if on == 2 {
		goto eY
	}
	J = cK
eZ:
	ou = m.G1
	eu = 0
	if base.B2i32(ou == eu)|base.B2i32(J == eu) != 0 {
		goto e0
	}
	K = cL
e1:
	ox = m.G1
	if base.B2i32(ox == 0)|base.B2i32(J == 1) != 0 {
		goto e2
	}
e3:
	oz = m.G1
	if base.B2i32(oz == 0)|base.B2i32(J == 2) != 0 {
		goto e4
	}
	bv = v
e5:
	oC = m.G1
	if base.B2i32(oC == 0)|base.B2i32(J == 3) != 0 {
		goto e6
	}
	cM = g
e7:
	oF = m.G1
	if base.B2i32(oF == 0)|base.B2i32(J == 4) != 0 {
		goto e8
	}
G:
	oQ = m.G1
	if oQ == 1 {
		d = bs
		e = 14
		goto a
	}
	goto av
eW:
	oe = m.G2
	of = m.G2
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	*(*int32)(unsafe.Add(a, uint32(oe))) = og - 20
	oh = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(oh)))
	oi = *(*int32)(unsafe.Add(a, uint32(aa)))
	oj = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ol = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	om = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	v = oi
	g = om
	bt = oj
	bu = ok
	cL = ol
	goto eX
b:
	oH = m.G2
	oI = *(*int32)(unsafe.Add(a, uint32(oH)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = ae
	oJ = m.G2
	oK = m.G2
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oL + 4
	oM = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(oM)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ab
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = ad
	oN = m.G2
	oO = m.G2
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	*(*int32)(unsafe.Add(a, uint32(oN))) = oP + 20
	goto G
eY:
	oo = m.G2
	op = m.G2
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq - 4
	or = m.G2
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	J = ot
	goto eZ
e0:
	m.StepsLeft = b - 1
	ov = Fn10012(m, g)
	a = m.M
	b = m.StepsLeft
	ow = m.G1
	if ow == 1 {
		ab = v
		ac = g
		ad = cL
		ae = 0
		goto b
	}
	K = ov
	goto e1
e2:
	m.StepsLeft = b - 1
	Fn10979(m, v, K, bt, bu, 2)
	a = m.M
	b = m.StepsLeft
	ev = 1
	oy = m.G1
	if oy == ev {
		ab = v
		ac = g
		ad = K
		ae = ev
		goto b
	}
	goto e3
e4:
	m.StepsLeft = b - 1
	oA = Fn4449(m, v, 0, 10)
	a = m.M
	b = m.StepsLeft
	oB = m.G1
	if oB == 1 {
		ab = v
		ac = g
		ad = K
		ae = 2
		goto b
	}
	bv = oA
	goto e5
e6:
	m.StepsLeft = b - 1
	oD = Fn10012(m, g)
	a = m.M
	b = m.StepsLeft
	oE = m.G1
	if oE == 1 {
		ab = bv
		ac = g
		ad = K
		ae = 3
		goto b
	}
	cM = oD
	goto e7
e8:
	ew = 1
	m.StepsLeft = b - 1
	Fn10979(m, bv, cM, bt, bu, ew)
	a = m.M
	b = m.StepsLeft
	oG = m.G1
	if oG == ew {
		ab = bv
		ac = cM
		ad = K
		ae = 4
		goto b
	}
	goto G
aw:
	oS = *(*int32)(unsafe.Add(a, _consts[122]))
	bw = oS
	goto ax
ay:
	ex = 0
	oU = m.G1
	if oU == 2 {
		goto e9
	}
	w = bw
	h = 25269514
	bx = 4332
	by = 1
	cN = ex
fa:
	o4 = m.G1
	if o4 == 2 {
		goto fb
	}
	L = ex
fc:
	pb = m.G1
	ey = 0
	if base.B2i32(pb == ey)|base.B2i32(L == ey) != 0 {
		goto fd
	}
	N = cN
fe:
	pe = m.G1
	if base.B2i32(pe == 0)|base.B2i32(L == 1) != 0 {
		goto ff
	}
fg:
	pg = m.G1
	if base.B2i32(pg == 0)|base.B2i32(L == 2) != 0 {
		goto fh
	}
	bz = w
fi:
	pj = m.G1
	if base.B2i32(pj == 0)|base.B2i32(L == 3) != 0 {
		goto fj
	}
	cO = h
fk:
	pm = m.G1
	if base.B2i32(pm == 0)|base.B2i32(L == 4) != 0 {
		goto fl
	}
H:
	px = m.G1
	if px == 1 {
		d = bw
		e = 15
		goto a
	}
	goto az
e9:
	oV = m.G2
	oW = m.G2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	*(*int32)(unsafe.Add(a, uint32(oV))) = oX - 20
	oY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(oY)))
	oZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	o0 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	o1 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	o2 = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	o3 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = oZ
	h = o3
	bx = o0
	by = o1
	cN = o2
	goto fa
c:
	po = m.G2
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	*(*int32)(unsafe.Add(a, uint32(pp))) = ak
	pq = m.G2
	pr = m.G2
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	*(*int32)(unsafe.Add(a, uint32(pq))) = ps + 4
	pt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(pt)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ah
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = aj
	pu = m.G2
	pv = m.G2
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	*(*int32)(unsafe.Add(a, uint32(pu))) = pw + 20
	goto H
fb:
	o5 = m.G2
	o6 = m.G2
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)))
	*(*int32)(unsafe.Add(a, uint32(o5))) = o7 - 4
	o8 = m.G2
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	L = pa
	goto fc
fd:
	m.StepsLeft = b - 1
	pc = Fn10012(m, h)
	a = m.M
	b = m.StepsLeft
	pd = m.G1
	if pd == 1 {
		ah = w
		ai = h
		aj = cN
		ak = 0
		goto c
	}
	N = pc
	goto fe
ff:
	m.StepsLeft = b - 1
	Fn10979(m, w, N, bx, by, 2)
	a = m.M
	b = m.StepsLeft
	ez = 1
	pf = m.G1
	if pf == ez {
		ah = w
		ai = h
		aj = N
		ak = ez
		goto c
	}
	goto fg
fh:
	m.StepsLeft = b - 1
	ph = Fn4449(m, w, 0, 10)
	a = m.M
	b = m.StepsLeft
	pi = m.G1
	if pi == 1 {
		ah = w
		ai = h
		aj = N
		ak = 2
		goto c
	}
	bz = ph
	goto fi
fj:
	m.StepsLeft = b - 1
	pk = Fn10012(m, h)
	a = m.M
	b = m.StepsLeft
	pl = m.G1
	if pl == 1 {
		ah = bz
		ai = h
		aj = N
		ak = 3
		goto c
	}
	cO = pk
	goto fk
fl:
	eA = 1
	m.StepsLeft = b - 1
	Fn10979(m, bz, cO, bx, by, eA)
	a = m.M
	b = m.StepsLeft
	pn = m.G1
	if pn == eA {
		ah = bz
		ai = cO
		aj = N
		ak = 4
		goto c
	}
	goto H
aA:
	pz = *(*int32)(unsafe.Add(a, _consts[123]))
	pA = *(*int32)(unsafe.Add(a, uint32(pz+20)))
	pB = *(*int32)(unsafe.Add(a, uint32(pA+16)))
	cP = pB
	goto aB
aC:
	eB = 0
	pD = m.G1
	if pD == 2 {
		goto fm
	}
	cR = 25306583
	cS = cP
	eC = eB
fn:
	pL = m.G1
	if pL == 2 {
		goto fo
	}
	eD = eB
fp:
	pS = m.G1
	if pS == 0 {
		goto fq
	}
	cT = eC
fr:
	pU = m.G1
	eE = 0
	if base.B2i32(pU == eE)|base.B2i32(eD == eE) != 0 {
		goto fs
	}
l:
	p5 = m.G1
	if p5 == 1 {
		d = cP
		e = 16
		goto a
	}
	goto aD
fm:
	pE = m.G2
	pF = m.G2
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	*(*int32)(unsafe.Add(a, uint32(pE))) = pG - 12
	pH = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(pH)))
	pI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	pJ = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	pK = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	cR = pI
	cS = pJ
	eC = pK
	goto fn
ft:
	pW = m.G2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	*(*int32)(unsafe.Add(a, uint32(pX))) = 0
	pY = m.G2
	pZ = m.G2
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	*(*int32)(unsafe.Add(a, uint32(pY))) = p0 + 4
	p1 = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(p1)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cR
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(cU)+8)) = cT
	p2 = m.G2
	p3 = m.G2
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	*(*int32)(unsafe.Add(a, uint32(p2))) = p4 + 12
	goto l
fo:
	pM = m.G2
	pN = m.G2
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	*(*int32)(unsafe.Add(a, uint32(pM))) = pO - 4
	pP = m.G2
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)))
	eD = pR
	goto fp
fq:
	pT = *(*int32)(unsafe.Add(a, _consts[124]))
	cT = pT
	goto fr
fs:
	m.StepsLeft = b - 1
	Fn10801(m, cT, cR, cS)
	a = m.M
	b = m.StepsLeft
	pV = m.G1
	if pV == 1 {
		goto ft
	}
	goto l
	goto l
}
func Fn9203(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, h, aK, aL, aM, aN, aO, aP, aQ, d, w int32
	var an, x, y, e, f, aR, aS, aT, aU, aV, aW, aX, i, aY, l, aZ int32
	var a0, ao, ap, U, j, z, a1, A, aq, V, W, X, a2, ar, a3, a4 int32
	var J, B, a5, as, a6, c, a7, K, Y, a8, at, a9, ba, bb, bc, L int32
	var C, N, O, P, Q, R, bd, be, au, bf, Z, bg, bh, bi, av, bj int32
	var n, D, E, F, G, H, I, bk, bl, bm, aw, aa, ab, ac, ad, ae int32
	var af, bn, bo, S, bp, bq, br, ax, ag, ah, ai, aj, ak, al, bs, bt int32
	var T, bu, bv, bw, ay, az, aA, aB, aC, aD, aE, bx, by, am, bz, bA int32
	var bB, o, p, q, r, s, t, u, v, bC, bD, bE, bF, bG, bH, k int32
	var bI, bJ, bK int32
	g = 0
	aF = m.G1
	if aF == 2 {
		goto c
	}
	d = l0
	w = g
	an = g
	x = g
	y = g
	e = g
	f = g
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	i = g
f:
	aY = m.G1
	if aY != 0 {
		goto g
	}
	l = base.B2i32(d == 0)
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	U = w
	j = l
	z = x
j:
	a1 = m.G1
	if a1 == 0 {
		goto k
	}
	W = U
	X = y
l:
	a2 = m.G1
	ar = 0
	if base.B2i32(a2 == ar)|base.B2i32(i == ar) != 0 {
		goto m
	}
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	J = W
	B = X
p:
	a5 = m.G1
	if a5 == 0 {
		goto q
	}
	L = d
	C = J
	N = j
	O = z
	P = B
	Q = e
	R = f
r:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	Z = L
t:
	bg = m.G1
	if bg == 0 {
		goto u
	}
	n = Z
	D = C
	E = N
	F = O
	G = P
	H = Q
	I = R
b:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	aw = n
	aa = D
	ab = E
	ac = F
	ad = G
	ae = H
	af = I
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	S = aw
A:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	br = m.G1
	if br == 0 {
		goto D
	}
	ax = S
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
E:
	bs = m.G1
	if bs == 0 {
		goto F
	}
	T = ax
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bw = m.G1
	if bw == 0 {
		goto J
	}
	ay = T
	az = ag
	aA = ah
	aB = ai
	aC = aj
	aD = ak
	aE = al
K:
	bx = m.G1
	if bx == 0 {
		goto L
	}
	am = ay
M:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 5) != 0 {
		goto N
	}
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 28
	aJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	d = aK
	w = aP
	an = aQ
	x = aL
	y = aM
	e = aN
	f = aO
	goto d
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = v
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 28
	m.StepsLeft = b
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	i = aX
	goto f
g:
	l = an
	goto h
i:
	if l != 0 {
		n = d
		D = w
		E = l
		F = x
		G = y
		H = e
		I = f
		goto b
	}
	if d&3 != 0 {
		n = d
		D = w
		E = l
		F = x
		G = y
		H = e
		I = f
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0&31 != 12 {
		n = d
		D = w
		E = l
		F = x
		G = y
		H = e
		I = f
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ap = ao & -2
	U = ap
	j = ap
	z = ao
	goto j
k:
	A = U
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = base.B2i32(A == 27866620)
	if A == 27866620 {
		J = A
		B = aq
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if V != 0 {
		A = V
		goto Q
	}
	W = V
	X = aq
	goto l
m:
	m.StepsLeft = b - 1
	Fn5123(m, j, 27866620)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		o = d
		p = W
		q = j
		r = z
		s = X
		t = e
		u = f
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	as = d + 20
	if z&1 == 0 {
		goto R
	}
	c = as
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if a7 != 0 {
		aw = c
		aa = J
		ab = j
		ac = z
		ad = B
		ae = e
		af = f
		goto y
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if K == 0 {
		ax = c
		ag = J
		ah = j
		ai = K
		aj = B
		ak = e
		al = f
		goto E
	}
	Y = c + 20
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if a8 == 0 {
		ay = c
		az = Y
		aA = j
		aB = K
		aC = B
		aD = e
		aE = f
		goto K
	}
	at = c + 24
	*(*int32)(unsafe.Add(a, uint32(at))) = 1
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = bc
	C = Y
	N = at
	O = K
	P = bb
	Q = a9
	R = ba
	goto r
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	c = a6
	goto S
s:
	m.StepsLeft = b - 1
	be = Fn10216(m, O, Q, R, P, L)
	a = m.M
	b = m.StepsLeft
	au = 1
	bf = m.G1
	if bf == au {
		o = L
		p = C
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = au
		goto a
	}
	Z = be
	goto t
u:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Z
	bi = *(*int32)(unsafe.Add(a, _consts[104]))
	av = 2
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = bi
	m.StepsLeft = b
	return av
v:
	m.StepsLeft = b - 1
	Fn5124(m, n, 25232136)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = n
		p = D
		q = E
		r = F
		s = G
		t = H
		u = I
		v = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bo = *(*int32)(unsafe.Add(a, _consts[31]))
	S = bo
	goto A
B:
	m.StepsLeft = b - 1
	Fn5083(m, S, 25377481, 0)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		o = S
		p = aa
		q = ab
		r = ac
		s = ad
		t = ae
		u = af
		v = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bt = *(*int32)(unsafe.Add(a, _consts[31]))
	T = bt
	goto G
H:
	m.StepsLeft = b - 1
	Fn5083(m, T, 25376952, 0)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		o = T
		p = ag
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	by = *(*int32)(unsafe.Add(a, _consts[31]))
	am = by
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, am, 25375539, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		o = am
		p = az
		q = aA
		r = aB
		s = aC
		t = aD
		u = aE
		v = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aJ, aK, aL, aM, aN, i, aO, aP, aQ, aR, aS, aT, aU, aV, s int32
	var o, O, B, j, ab, C, D, aW, aX, aY, aZ, a0, a1, a2, c, a3 int32
	var E, a4, F, a5, ac, ad, t, ae, af, a6, a7, a8, p, G, k, a9 int32
	var ag, P, ba, bb, u, bc, bd, be, bf, bg, bh, ah, bi, bj, Q, H int32
	var bk, bl, bm, bn, bo, bp, bq, R, br, ai, bs, bt, S, bu, bv, aj int32
	var bw, ak, al, bx, by, bz, bA, bB, bC, am, bD, bE, bF, an, bG, bH int32
	var bI, bJ, ao, bK, T, I, ap, U, V, bL, W, aq, ar, as, bM, at int32
	var au, v, av, aw, bN, bO, bP, w, J, q, bQ, ax, bR, bS, x, bT int32
	var bU, bV, bW, bX, bY, ay, bZ, b0, X, K, b1, b2, b3, b4, b5, b6 int32
	var b7, Y, b8, az, b9, ca, Z, cb, cc, aA, cd, aB, aC, ce, cf, cg int32
	var ch, ci, cj, aD, ck, cl, cm, cn, co, cp, cq, cr, aa, L, aE, aF int32
	var aG, l, N, y, z, cs, ct, cu, r, cv, cw, cx, cy, aH, aI, cz int32
	var cA, cB, cC, cD, cE, cF, cG, d, e, f, g, h, cH, cI, cJ, cK int32
	var cL, cM, n, cN, cO, cP int32
	_, _, _, _, _ = bv, cc, cp, cA, cE
	A = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	s = l0
	o = l1
	O = l2
	B = l3
	j = l4
	ab = A
	C = A
	D = A
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	c = A
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	E = ab
l:
	a4 = m.G1
	if a4 == 0 {
		goto m
	}
	F = E
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	ac = F
p:
	ad = j
	t = ac
	ae = C
	af = D
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = m.G1
	if a6 == 0 {
		goto r
	}
	p = ad
	G = ae
	k = af
s:
	a9 = m.G1
	ag = 0
	if base.B2i32(a9 == ag)|base.B2i32(c == ag) != 0 {
		goto t
	}
	u = G
u:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(c == 1) != 0 {
		goto v
	}
w:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(c == 2) != 0 {
		goto x
	}
	ao = u
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	U = t
	V = ao
A:
	bL = m.G1
	if bL == 0 {
		l = p
		N = U
		y = V
		z = k
		goto b
	}
	W = p
	aq = U
	ar = V
	as = k
B:
	bM = m.G1
	if bM != 0 {
		goto C
	}
	at = W + 1
D:
	au = W
	v = at
	av = ar
	aw = as
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto F
	}
	w = au
	J = av
	q = aw
G:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(c == 3) != 0 {
		goto H
	}
	x = J
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(c == 4) != 0 {
		goto J
	}
K:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(c == 5) != 0 {
		goto L
	}
M:
	cr = m.G1
	if cr == 0 {
		goto N
	}
	aF = v
	aG = x
O:
	l = w
	N = aF
	y = aG
	z = q
b:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(c == 6) != 0 {
		goto P
	}
	r = N
Q:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(c == 7) != 0 {
		goto R
	}
S:
	cx = m.G1
	cy = m.G1
	if cy != 0 {
		goto T
	}
	aH = base.B2i32(s == 0)
U:
	if aH != 0 {
		goto V
	}
	aI = 1
W:
	if aI != 0 {
		goto X
	}
Y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(c == 9) != 0 {
		goto Z
	}
aa:
	cG = m.G1
	if cG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 32
	aN = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = aO
	o = aV
	O = aP
	B = aQ
	j = aR
	ab = aS
	C = aT
	D = aU
	goto h
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = h
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = g
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 32
	m.StepsLeft = b
	return 0
i:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	c = a2
	goto j
k:
	if B != 0 {
		goto ac
	}
	if !(j < 0) {
		m.StepsLeft = b
		return j + 1
	}
ac:
	E = base.B2i32(j <= 0)
	goto l
m:
	if E != 0 {
		l = j
		N = E
		y = C
		z = D
		goto b
	}
	F = base.B2i32(s == 0)
	goto n
o:
	if F != 0 {
		W = j
		aq = F
		ar = C
		as = D
		goto B
	}
	ac = j + 1
	goto p
r:
	a7 = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = *(*int32)(unsafe.Add(a, _consts[125]))
	p = 0
	G = a7
	k = a8
	goto s
t:
	P = 0
	m.StepsLeft = b - 1
	ba = Fn9538(m, G, P, P, k)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		d = p
		e = t
		f = G
		g = k
		h = P
		goto a
	}
	u = ba
	goto u
v:
	bd = m.G1
	if bd == 2 {
		goto ad
	}
	Q = u
	H = o
ae:
	bk = m.G1
	if bk == 2 {
		goto af
	}
	R = 0
ag:
	br = m.G1
	ai = 0
	if base.B2i32(br == ai)|base.B2i32(R == ai) != 0 {
		goto ah
	}
	S = H
ai:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(R == 1) != 0 {
		goto aj
	}
c:
	an = 1
	bG = m.G1
	if bG == an {
		d = p
		e = t
		f = u
		g = k
		h = an
		goto a
	}
	goto w
ad:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	Q = bi
	H = bj
	goto ae
d:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = al
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(am))) = Q
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 8
	goto c
af:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	R = bq
	goto ag
ah:
	m.StepsLeft = b - 1
	bs = Fn4608(m, H)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ak = H
		al = 0
		goto d
	}
	S = bs
	goto ai
aj:
	m.StepsLeft = b - 1
	bv = Fn4640(m, Q, S)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bw = m.G1
	if bw == aj {
		ak = S
		al = aj
		goto d
	}
	goto c
x:
	m.StepsLeft = b - 1
	bI = Fn4031(m, s, u)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		d = p
		e = t
		f = u
		g = k
		h = 2
		goto a
	}
	ao = bI
	goto y
z:
	T = 1
	I = t - T
	ap = base.B2i32(uint32(T) < uint32(I))
	if uint32(T) < uint32(I) {
		ad = p
		t = I
		ae = ap
		af = k
		goto q
	}
	U = I
	V = ap
	goto A
C:
	at = aq
	goto D
F:
	bO = *(*int32)(unsafe.Add(a, _consts[4]))
	bP = *(*int32)(unsafe.Add(a, _consts[125]))
	w = 0
	J = bO
	q = bP
	goto G
H:
	ax = 0
	m.StepsLeft = b - 1
	bR = Fn9538(m, J, ax, ax, q)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		d = w
		e = v
		f = J
		g = q
		h = 3
		goto a
	}
	x = bR
	goto I
J:
	bU = m.G1
	if bU == 2 {
		goto ak
	}
	X = x
	K = o
al:
	b1 = m.G1
	if b1 == 2 {
		goto am
	}
	Y = 0
an:
	b8 = m.G1
	az = 0
	if base.B2i32(b8 == az)|base.B2i32(Y == az) != 0 {
		goto ao
	}
	Z = K
ap:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(Y == 1) != 0 {
		goto aq
	}
e:
	cn = m.G1
	if cn == 1 {
		d = w
		e = v
		f = x
		g = q
		h = 4
		goto a
	}
	goto K
ak:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	X = bZ
	K = b0
	goto al
f:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aC
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = X
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	goto e
am:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	Y = b7
	goto an
ao:
	m.StepsLeft = b - 1
	b9 = Fn4608(m, K)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aB = K
		aC = 0
		goto f
	}
	Z = b9
	goto ap
aq:
	m.StepsLeft = b - 1
	cc = Fn4640(m, X, Z)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cd = m.G1
	if cd == aA {
		aB = Z
		aC = aA
		goto f
	}
	goto e
L:
	m.StepsLeft = b - 1
	cp = Fn11098(m, x)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		d = w
		e = v
		f = x
		g = q
		h = 5
		goto a
	}
	goto M
N:
	aa = 1
	L = v - aa
	aE = base.B2i32(uint32(aa) < uint32(L))
	if uint32(aa) < uint32(L) {
		au = w
		v = L
		av = aE
		aw = q
		goto E
	}
	aF = L
	aG = aE
	goto O
P:
	m.StepsLeft = b - 1
	ct = Fn9656(m, o, O, B)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		d = l
		e = N
		f = y
		g = z
		h = 6
		goto a
	}
	r = ct
	goto Q
R:
	m.StepsLeft = b - 1
	Fn9636(m, r, o)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		d = l
		e = r
		f = y
		g = z
		h = 7
		goto a
	}
	goto S
T:
	aH = o
	goto U
V:
	aI = cx
	goto W
X:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(c == 8) != 0 {
		goto ar
	}
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	goto Y
ar:
	m.StepsLeft = b - 1
	cA = Fn4031(m, s, r)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		d = l
		e = r
		f = y
		g = z
		h = 8
		goto a
	}
	goto as
at:
	m.StepsLeft = b
	return l
Z:
	m.StepsLeft = b - 1
	cE = Fn11098(m, r)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		d = l
		e = r
		f = y
		g = z
		h = 9
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return l
}
func Fn10142(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bS, bT, bU, bV, bW, e, bX, bY, bZ, b0, b1, w, aH, aI, aJ int32
	var aK, b2, b3, b4, b5, b6, b7, b8, g, b9, ca, aL, cb, cc, aa, aM int32
	var aN, cd, ce, ab, c, i, I, x, cf, aO, cg, aP, aQ, ch, ci, cj int32
	var ck, cl, ac, cm, cn, co, ad, ae, aR, cp, cq, cr, cs, ct, cu, cv int32
	var aS, cw, cx, af, cy, J, K, cz, aT, aU, cA, cB, aV, cC, cD, cE int32
	var cF, cG, cH, cI, ag, cJ, cK, cL, aW, cM, aX, cN, L, cO, N, cP int32
	var cQ, aY, ah, cR, cS, ai, y, z, A, B, cT, aZ, cU, a0, a1, cV int32
	var cW, cX, cY, cZ, aj, c0, c1, c2, ak, al, a2, c3, c4, c5, c6, c7 int32
	var c8, c9, a3, da, db, O, dc, P, Q, dd, a4, de, df, a5, dg, dh int32
	var di, dj, dk, dl, dm, am, dn, do, dp, a6, a7, dq, a8, dr, an, ds int32
	var a9, dt, du, ba, C, R, S, dv, T, dw, bb, dx, dy, dz, dA, dB int32
	var ao, dC, dD, dE, U, ap, bc, dF, dG, dH, dI, dJ, dK, dL, bd, dM int32
	var dN, be, j, dO, bf, bg, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var aq, dZ, d0, d1, d2, d3, bh, bi, d4, D, d5, ar, d6, d7, d8, d9 int32
	var ea, bj, eb, ec, bk, bl, ed, ee, ef, eg, eh, ei, ej, as, ek, el int32
	var at, V, d, em, bm, en, eo, au, ep, av, eq, aw, er, bn, es, et int32
	var bo, bp, eu, ev, ew, ex, ey, ez, bq, eA, eB, eC, eD, eE, eF, br int32
	var eG, eH, eI, ax, bs, eJ, bt, W, eK, k, l, n, o, p, eL, eM int32
	var eN, eO, eP, eQ, f, eR, eS, eT int32
	var ay, eU, eV, eW, q, r, h, eX, az, X, bu, E, bv, aA, bw, bx int64
	var by, bz, aB, Y, bA, F, bB, aC, bC, bD, bE, bF, eY, eZ, G, Z int64
	var e0, bG, e1, bH, e2, bI, bJ, bK, bL, bM, H, aD, bN, aE, aF, bO int64
	var e3, bP, e4, bQ, aG, bR, s, t, u int64
	v = 0
	ay = 0
	bS = m.G1
	if bS == 2 {
		goto i
	}
	w = l0
	aH = v
	aI = v
	q = ay
	aJ = v
	aK = v
	r = ay
	h = ay
j:
	b2 = m.G1
	if b2 == 2 {
		goto k
	}
	g = v
l:
	b9 = m.G1
	if b9 == 0 {
		goto m
	}
	c = aH
	i = aI
	I = aJ
	x = aK
n:
	cf = m.G1
	aO = 0
	if x&base.B2i32(cf == aO) == aO {
		goto o
	}
	L = w
p:
	cO = m.G1
	if cO != 0 {
		goto q
	}
	N = base.B2i32(i != 2)
r:
	cP = m.G1
	if cP == 0 {
		goto s
	}
	y = L
	z = i
	A = N
	B = x
t:
	cT = m.G1
	aZ = 0
	if B&base.B2i32(cT == aZ) == aZ {
		goto u
	}
	an = y
v:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	du = m.G1
	if du == 0 {
		W = 6
		goto b
	}
	ba = an
	C = z
	R = A
	S = B
y:
	dv = m.G1
	if dv != 0 {
		goto z
	}
	T = c + 40
A:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
C:
	d3 = m.G1
	if d3 == 0 {
		goto D
	}
	D = T
	G = q
	Z = r
E:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	H = h
G:
	eE = m.G1
	if eE == 0 {
		goto H
	}
	br = C
	aG = G
	bR = Z
I:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	ax = D
K:
	if ax != 0 {
		goto L
	}
	bs = 0
M:
	eJ = m.G1
	if eJ != 0 {
		goto N
	}
	bt = bs
O:
	W = bt
b:
	eK = m.G1
	if eK == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 44
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	eU = *(*int64)(unsafe.Add(a, uint32(e)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	eV = *(*int64)(unsafe.Add(a, uint32(e)+28))
	eW = *(*int64)(unsafe.Add(a, uint32(e)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = bX
	aH = b1
	aI = bY
	q = eU
	aJ = bZ
	aK = b0
	r = eV
	h = eW
	goto j
a:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = p
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = u
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 44
	m.StepsLeft = b
	return 0
k:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	g = b8
	goto l
m:
	ca = m.G0
	aL = ca + -64
	m.G0 = aL
	cb = *(*int32)(unsafe.Add(a, uint32(w+4)))
	cc = m.G0
	aa = cc - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	aM = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(aN+248)))
	if cd == 0 {
		goto Q
	}
	ab = 2
R:
	m.G0 = aa + 16
	c = aL
	i = cb
	I = ab
	x = base.B2i32(ab == 2)
	goto n
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(aN+244)))
	ab = ce
	goto R
o:
	cg = m.G1
	aP = 0
	if base.B2i32(cg == aP)|base.B2i32(g == aP) != 0 {
		goto S
	}
	aX = w
T:
	cN = m.G1
	if cN == 0 {
		W = 6
		goto b
	}
	L = aX
	goto p
S:
	aQ = 0
	ch = m.G1
	if ch == 2 {
		goto U
	}
	ad = I
	ae = i
	aR = aQ
V:
	cp = m.G1
	if cp == 2 {
		goto W
	}
	aS = aQ
X:
	cw = m.G1
	if cw == 0 {
		goto Y
	}
	J = ae
	K = aR
Z:
	cz = m.G1
	aT = 0
	if base.B2i32(cz == aT)|base.B2i32(aS == aT) != 0 {
		goto aa
	}
	aV = J
ab:
	cC = m.G1
	if cC == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cM = m.G1
	if cM == 1 {
		k = w
		l = i
		s = q
		n = I
		o = x
		t = r
		u = h
		p = 0
		goto a
	}
	aX = aW
	goto T
U:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	co = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ad = cm
	ae = cn
	aR = co
	goto V
ad:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = K
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	aW = 0
	goto c
W:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aS = cv
	goto X
Y:
	cx = m.G0
	af = cx - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	cy = *(*int32)(unsafe.Add(a, _consts[126]))
	J = cy
	K = af
	goto Z
aa:
	aU = 1
	m.StepsLeft = b - 1
	cA = Fn10899(m, ad, J, aU, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aU {
		goto ad
	}
	aV = cA
	goto ab
ac:
	m.G0 = K + 16
	aW = aV
	goto c
q:
	N = I
	goto r
s:
	if N != 0 {
		ba = L
		C = i
		R = N
		S = x
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	aY = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aY
	ah = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	cR = *(*int32)(unsafe.Add(a, uint32(ah+248)))
	if cR == 0 {
		goto ae
	}
	ai = 2
af:
	y = cQ
	z = ah
	A = ai
	B = base.B2i32(ai == 2)
	goto t
ae:
	cS = *(*int32)(unsafe.Add(a, uint32(ah+244)))
	ai = cS
	goto af
u:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
	a8 = y
ah:
	dr = m.G1
	if dr == 0 {
		W = 6
		goto b
	}
	an = a8
	goto v
ag:
	a0 = 2
	a1 = 0
	cV = m.G1
	if cV == a0 {
		goto ai
	}
	ak = A
	al = y
	a2 = a1
aj:
	c3 = m.G1
	if c3 == 2 {
		goto ak
	}
	a3 = a1
al:
	da = m.G1
	if da == 0 {
		goto am
	}
	P = al
	Q = a2
an:
	dd = m.G1
	a4 = 0
	if base.B2i32(dd == a4)|base.B2i32(a3 == a4) != 0 {
		goto ao
	}
	a5 = P
ap:
	dg = m.G1
	if dg == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a7 = 1
	dq = m.G1
	if dq == a7 {
		k = y
		l = z
		s = q
		n = A
		o = B
		t = r
		u = h
		p = a7
		goto a
	}
	a8 = a6
	goto ah
ai:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = c0
	al = c1
	a2 = c2
	goto aj
ar:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = Q
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 12
	a6 = 0
	goto d
ak:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	a3 = c9
	goto al
am:
	db = m.G0
	O = db - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O))) = al
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a0
	dc = *(*int32)(unsafe.Add(a, _consts[127]))
	P = dc
	Q = O
	goto an
ao:
	m.StepsLeft = b - 1
	de = Fn10899(m, ak, P, 2, Q)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto ar
	}
	a5 = de
	goto ap
aq:
	m.G0 = Q + 16
	a6 = a5
	goto d
w:
	a9 = 1
	m.StepsLeft = b - 1
	Fn10207(m, z, a9)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == a9 {
		k = an
		l = z
		s = q
		n = A
		o = B
		t = r
		u = h
		p = 2
		goto a
	}
	goto x
z:
	T = ba
	goto A
B:
	bb = 0
	dx = m.G1
	if dx == 2 {
		goto as
	}
	U = T
	ap = C
	bc = bb
at:
	dF = m.G1
	if dF == 2 {
		goto au
	}
	bd = bb
av:
	dM = m.G1
	if dM == 0 {
		goto aw
	}
	j = bc
ax:
	dO = m.G1
	bf = 0
	if base.B2i32(dO == bf)|base.B2i32(bd == bf) != 0 {
		goto ay
	}
az:
	dQ = m.G1
	if dQ == 0 {
		goto aA
	}
e:
	d2 = m.G1
	if d2 == 1 {
		k = T
		l = C
		s = q
		n = R
		o = S
		t = r
		u = h
		p = 3
		goto a
	}
	goto C
as:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(ao)))
	dD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	U = dC
	ap = dD
	bc = dE
	goto at
aB:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = U
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = j
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	goto e
au:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bd = dL
	goto av
aw:
	dN = m.G0
	be = dN - 16
	m.G0 = be
	j = be
	goto ax
ay:
	bg = 1
	m.StepsLeft = b - 1
	Fn10400(m, j, ap, bg)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bg {
		goto aB
	}
	goto az
aA:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eX = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(U))) = eX
	dS = base.I32_div_s(dR, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = base.I64_extend_i32_s(dS)
	m.G0 = j + 16
	goto e
D:
	bh = c + 16
	az = *(*int64)(unsafe.Add(a, uint32(c)+40))
	X = 0
	bu = 1000000000
	E = 32
	bv = int64(uint64(az) >> (uint(E) % 64))
	aA = 4294967295
	bw = az & aA
	bx = bu * bw
	by = int64(uint64(bx)>>(uint(E)%64)) + bu*bv
	bz = bw*X + by&aA
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = az*X + X + X*bv + int64(uint64(by)>>(uint(E)%64)) + int64(uint64(bz)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(bh))) = bx&aA | bz<<(uint(E)%64)
	aB = *(*int64)(unsafe.Add(a, uint32(c)+48))
	Y = 0
	bA = 1000
	F = 32
	bB = int64(uint64(aB) >> (uint(F) % 64))
	aC = 4294967295
	bC = aB & aC
	bD = bA * bC
	bE = int64(uint64(bD)>>(uint(F)%64)) + bA*bB
	bF = bC*Y + bE&aC
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aB*Y + Y + Y*bB + int64(uint64(bE)>>(uint(F)%64)) + int64(uint64(bF)>>(uint(F)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bD&aC | bF<<(uint(F)%64)
	bi = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bi
	eY = *(*int64)(unsafe.Add(a, uint32(c)))
	eZ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	D = d4
	G = eZ
	Z = eY
	goto E
F:
	ar = 0
	d6 = m.G1
	if d6 == 2 {
		goto aC
	}
	bk = ar
	bl = ar
aD:
	ed = m.G1
	if ed == 2 {
		goto aE
	}
	as = ar
aF:
	ek = m.G1
	if ek == 0 {
		goto aG
	}
	V = bk
	d = bl
aH:
	em = m.G1
	bm = 0
	if base.B2i32(em == bm)|base.B2i32(as == bm) != 0 {
		goto aI
	}
	au = V
aJ:
	ep = m.G1
	if ep != 0 {
		goto aK
	}
	av = base.B2i32(au == 0)
aL:
	eq = m.G1
	if eq == 0 {
		goto aM
	}
	aw = av
aN:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(as == 1) != 0 {
		goto aO
	}
f:
	et = m.G1
	if et == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eD = m.G1
	if eD == 1 {
		k = D
		l = C
		s = G
		n = R
		o = S
		t = Z
		u = h
		p = 4
		goto a
	}
	H = bM
	goto G
aC:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 8
	ea = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bj)))
	ec = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	bk = ec
	bl = eb
	goto aD
h:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bp
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 8
	bM = 0
	goto g
aE:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	as = ej
	goto aF
aG:
	el = m.G0
	at = el - 32
	m.G0 = at
	V = at + 16
	d = at
	goto aH
aI:
	m.StepsLeft = b - 1
	en = Fn12494(m, 28450304, V)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bo = V
		bp = 0
		goto h
	}
	au = en
	goto aJ
aK:
	av = au
	goto aL
aM:
	if av != 0 {
		goto f
	}
	aw = d + 16
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn10381(m, aw)
	a = m.M
	b = m.StepsLeft
	bn = 1
	es = m.G1
	if es == bn {
		bo = aw
		bp = bn
		goto h
	}
	goto f
aP:
	e0 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bG = 0
	m.StepsLeft = b - 1
	Fn12780(m, d, e0, bG, 1000000000, bG)
	a = m.M
	b = m.StepsLeft
	e1 = int64(*(*int32)(unsafe.Add(a, uint32(d)+24)))
	bH = *(*int64)(unsafe.Add(a, uint32(d)))
	e2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	m.G0 = d + 32
	bI = e1 + bH
	bJ = -1
	if uint64(bI) < uint64(bH) {
		goto aQ
	}
	bK = bI
aR:
	if e2 != 0 {
		goto aS
	}
	bL = bK
aT:
	bM = bL
	goto g
aQ:
	bK = bJ
	goto aR
aS:
	bL = bJ
	goto aT
H:
	aD = G + Z
	if uint64(aD) < uint64(G) {
		goto aU
	}
	bN = aD
aV:
	aE = H + bN
	eF = base.B2i32(uint64(aE) < uint64(H))
	aF = -1
	if uint64(aE) < uint64(H) {
		goto aW
	}
	bO = aE
aX:
	e3 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if e3 != 0 {
		goto aY
	}
	bP = bO
aZ:
	e4 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if e4 != 0 {
		goto a0
	}
	bQ = bP
a1:
	br = eF
	aG = bQ
	bR = aD
	goto I
aU:
	bN = -1
	goto aV
aW:
	bO = aF
	goto aX
aY:
	bP = aF
	goto aZ
a0:
	bQ = aF
	goto a1
J:
	m.StepsLeft = b - 1
	eH = Fn10209(m, D, aG, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		k = D
		l = br
		s = aG
		n = R
		o = S
		t = bR
		u = H
		p = 5
		goto a
	}
	ax = eH
	goto K
L:
	bs = 6
	goto M
N:
	bt = ax
	goto O
P:
	m.G0 = c - -64
	m.StepsLeft = b
	return W
}
func Fn10184(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aN, aO, aP, aQ, aR, k, aS, aT, aU, aV, aW, aX, c, d, aj int32
	var r, s, t, aY, aZ, a0, a1, a2, a3, a4, u, a5, F, a6, ak, al int32
	var a7, am, an, X, f, g, a8, v, ao, Y, Z, aa, a9, ap, ba, bb int32
	var aq, n, bc, ar, bd, ab, e, ac, be, bf, h, bg, as, at, G, ad int32
	var w, x, bh, H, ae, af, bi, au, bj, bk, av, bl, aw, ax, bm, i int32
	var ay, az, ag, aA, aB, aC, aD, aE, aF, aG, ah, bn, aH, aI, ai, aJ int32
	var aK, aL, bo, y, o, z, A, B, C, bp, bq, br, I, J, D, K int32
	var L, N, bs, bt, bu, O, P, Q, R, S, T, U, bv, bw, bx, by int32
	var bz, bA, l, bB, bC, bD int32
	var bE, p, aM, bF, j, bG, E, V, W int64
	q = 0
	aN = m.G1
	if aN == 2 {
		goto d
	}
	c = l0
	d = l1
	aj = q
	r = q
	s = q
	t = q
	p = 0
e:
	aY = m.G1
	if aY == 2 {
		goto f
	}
	u = q
g:
	a5 = m.G1
	if a5 != 0 {
		goto h
	}
	F = base.B2i32(d == 0)
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	X = F
	f = r
	g = s
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	Z = X
	aa = t
m:
	a9 = m.G1
	ap = 0
	if base.B2i32(a9 == ap)|base.B2i32(u == ap) != 0 {
		goto n
	}
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	aq = Z
	n = aa
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	e = d
	ac = aq
	j = p
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	G = ac
	ad = f
	w = g
	x = n
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
	af = ad
w:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(u == 1) != 0 {
		goto x
	}
y:
	bk = m.G1
	if bk == 0 {
		goto z
	}
	av = af
A:
	bl = m.G1
	if bl != 0 {
		goto B
	}
	aw = G + 20
	ax = 0
	if w&1 == ax {
		goto C
	}
	i = aw
D:
	bG = *(*int64)(unsafe.Add(a, uint32(i)))
	if bG != 0 {
		aI = c
		ai = ax
		aJ = i
		aK = w
		aL = x
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	ay = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ay
	az = ay + 208
	ag = *(*int32)(unsafe.Add(a, uint32(az)))
	if ag != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(e+8))) = j
	*(*int32)(unsafe.Add(a, uint32(az))) = i
	aA = ag
	aB = i
	aC = 1
H:
	aD = aA
	aE = aB
	aF = w
	aG = x
	ah = aC
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	aH = ah
K:
	aI = aD
	ai = aH
	aJ = aE
	aK = aF
	aL = aG
E:
	bo = m.G1
	if bo == 0 {
		goto L
	}
	y = aI
	o = e
	z = ai
	A = aJ
	B = aK
	C = aL
	E = j
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
	I = y
	J = o
	D = z
	K = A
	L = B
	N = C
	V = E
c:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(u == 3) != 0 {
		goto P
	}
Q:
	bu = m.G1
	if bu == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bE = *(*int64)(unsafe.Add(a, uint32(k)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aS
	d = aX
	aj = aT
	r = aU
	s = aV
	t = aW
	p = bE
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = U
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = W
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 32
	m.StepsLeft = b
	return 0
f:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	u = a4
	goto g
h:
	F = aj
	goto i
j:
	if F != 0 {
		y = c
		o = d
		z = F
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	ak = d & 3
	if ak != 0 {
		y = c
		o = d
		z = ak
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = base.B2i32(al&31 != 12)
	if al&31 != 12 {
		y = c
		o = d
		z = a7
		A = r
		B = s
		C = t
		E = p
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = am & -2
	X = an
	f = am
	g = an
	goto k
l:
	v = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = base.B2i32(v == 27870912)
	if v == 27870912 {
		aq = v
		n = ao
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if Y != 0 {
		v = Y
		goto S
	}
	Z = Y
	aa = ao
	goto m
n:
	m.StepsLeft = b - 1
	Fn5123(m, g, 27870912)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		O = c
		P = d
		Q = Z
		R = f
		S = g
		T = aa
		W = p
		U = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ar = d + 20
	if f&1 == 0 {
		goto T
	}
	ab = ar
U:
	aM = *(*int64)(unsafe.Add(a, uint32(c+32)))
	bF = *(*int64)(unsafe.Add(a, uint32(ab+8)))
	e = ab
	ac = base.B2i32(aM != bF)
	j = aM
	goto s
T:
	bd = *(*int32)(unsafe.Add(a, uint32(ar)))
	ab = bd
	goto U
t:
	if ac == 0 {
		goto V
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if h == 0 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	if h&3 != 0 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if bg&31 != 12 {
		I = c
		J = e
		D = h
		K = f
		L = g
		N = n
		V = j
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+16)))
	at = as & -2
	G = h
	ad = at
	w = as
	x = at
	goto u
V:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = c
	aE = f
	aF = g
	aG = n
	ah = bf + 1
	goto I
v:
	H = ad
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 27870016 {
		av = H
		goto A
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if ae != 0 {
		H = ae
		goto W
	}
	af = ae
	goto w
x:
	m.StepsLeft = b - 1
	Fn5123(m, x, 27870016)
	a = m.M
	b = m.StepsLeft
	au = 1
	bj = m.G1
	if bj == au {
		O = c
		P = e
		Q = G
		R = af
		S = w
		T = x
		W = j
		U = au
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	aA = c
	aB = av
	aC = G
	goto H
C:
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = bm
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ag
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	aH = 6
	goto K
L:
	m.StepsLeft = b
	return ai
M:
	m.StepsLeft = b - 1
	Fn5124(m, o, 25209982)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		O = y
		P = o
		Q = z
		R = A
		S = B
		T = C
		W = E
		U = 2
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5124(m, D, 25171299)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		O = I
		P = J
		Q = D
		R = K
		S = L
		T = N
		W = V
		U = 3
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10267(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bq, br, bs, bt, bu, s, bv, bw, bx, by, bz, bA, c, ai, t int32
	var aH, aI, u, bB, bC, bD, bE, bF, bG, bH, h, bI, aJ, aK, J, v int32
	var bJ, aL, K, bK, bL, bM, bN, bO, L, bP, bQ, bR, bS, i, w, z int32
	var aM, bT, bU, bV, bW, bX, bY, bZ, aj, b0, x, b1, b2, aN, aO, aP int32
	var N, O, b3, ak, aQ, b4, aR, b5, b6, b7, aS, b8, aT, P, Q, b9 int32
	var ca, al, cb, aU, cc, cd, aV, aW, aX, aY, ce, cf, cg, ch, ci, cj int32
	var R, ck, cl, cm, aZ, cn, d, co, a0, cp, a1, a2, am, f, g, cq int32
	var S, an, ao, cr, a3, cs, ct, a4, cu, ap, cv, a5, a6, T, aq, cw int32
	var A, cx, cy, cz, cA, cB, U, cC, cD, cE, cF, e, a7, B, C, cG int32
	var cH, cI, cJ, cK, cL, cM, V, cN, cO, ar, as, j, cP, cQ, a8, a9 int32
	var ba, D, E, cR, at, bb, cS, bc, cT, cU, cV, bd, cW, be, au, av int32
	var cX, aw, cY, cZ, bf, c0, F, W, X, c1, c2, c3, ax, ay, az, aA int32
	var c4, c5, c6, c7, c8, c9, Y, da, db, dc, dd, de, G, df, aB, dg int32
	var dh, di, dj, bg, dk, bh, bi, bj, Z, aa, ab, ac, H, dl, ad, I int32
	var ae, af, ag, dm, dn, do, bk, aC, aD, aE, aF, dp, dq, ah, dr, ds int32
	var dt, bl, bm, bn, bo, bp, du, dv, aG, dw, dx, dy, k, l, n, o int32
	var p, q, dz, dA, dB, dC, dD, dE, y, dF, dG, dH int32
	var dI, dJ int64
	_ = dh
	r = 0
	bq = m.G1
	if bq == 2 {
		goto j
	}
	c = l0
	ai = r
	t = r
	aH = r
	aI = r
	u = r
k:
	bB = m.G1
	if bB == 2 {
		goto l
	}
	h = r
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	J = aH
	v = aI
o:
	bJ = m.G1
	aL = 0
	if base.B2i32(bJ == aL)|base.B2i32(h == aL) != 0 {
		goto p
	}
	d = ai
q:
	co = m.G1
	if co == 0 {
		goto r
	}
	am = t
	f = v
	g = u
s:
	cq = m.G1
	if cq == 0 {
		goto t
	}
	ao = am
u:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	a4 = ao
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	aq = a4
A:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
C:
	de = m.G1
	if de == 0 {
		goto D
	}
	aB = aq
E:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	dj = m.G1
	if dj != 0 {
		goto H
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	dk = base.B2i32(uint32(bg) < 4096)
	if uint32(bg) < 4096 {
		goto I
	}
	bh = 2
J:
	bi = dk
	bj = bh
K:
	Z = bi
	aa = aB
	ab = f
	ac = g
	H = bj
b:
	dl = m.G1
	if dl == 0 {
		goto L
	}
	ad = Z
	I = H
	ae = aa
	af = ab
	ag = ac
f:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
N:
	do = m.G1
	if do == 0 {
		goto O
	}
	bk = ad
	aC = I
	aD = ae
	aE = af
	aF = ag
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	ah = bk
R:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	dt = m.G1
	if dt == 0 {
		goto U
	}
	bl = ah
	bm = aC
	bn = aD
	bo = aE
	bp = aF
V:
	du = m.G1
	if du == 0 {
		goto W
	}
	aG = bl
X:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 6) != 0 {
		goto Y
	}
Z:
	dy = m.G1
	if dy == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	by = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bv
	ai = bA
	t = bw
	aH = bx
	aI = by
	u = bz
	goto k
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = q
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 24
	m.StepsLeft = b
	return 0
l:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	h = bH
	goto m
n:
	aJ = m.G0
	aK = aJ - 16
	m.G0 = aK
	J = aK
	v = aJ
	goto o
p:
	K = 0
	bK = m.G1
	if bK == 2 {
		goto ab
	}
	i = c
	w = 27870656
	z = K
	aM = K
ac:
	bT = m.G1
	if bT == 2 {
		goto ad
	}
	aj = K
ae:
	b0 = m.G1
	if b0 != 0 {
		goto af
	}
	x = base.B2i32(i == 0)
ag:
	b1 = m.G1
	if b1 == 0 {
		goto ah
	}
	aP = K
	N = z
	O = x
ai:
	b3 = m.G1
	if b3 == 0 {
		goto aj
	}
ak:
	b4 = m.G1
	aR = 0
	if base.B2i32(b4 == aR)|base.B2i32(aj == aR) != 0 {
		goto al
	}
am:
	b6 = m.G1
	if b6 == 0 {
		goto an
	}
ao:
	b7 = m.G1
	if b7 == 0 {
		goto ap
	}
	P = N
	Q = O
c:
	b9 = m.G1
	if b9 == 0 {
		goto aq
	}
	al = w
ar:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(aj == 1) != 0 {
		goto as
	}
at:
	cd = m.G1
	if cd == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cn = m.G1
	if cn == 1 {
		k = c
		l = ai
		n = t
		o = v
		p = u
		q = 0
		goto a
	}
	d = aZ
	goto q
ab:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	bQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = bP
	w = bQ
	z = bS
	aM = bR
	goto ac
h:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aY
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aW
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aZ = 0
	goto g
ad:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aj = bZ
	goto ae
af:
	x = aM
	goto ag
ah:
	if x != 0 {
		P = z
		Q = x
		goto c
	}
	if i&3 != 0 {
		P = z
		Q = x
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b2&31 != 12 {
		P = z
		Q = x
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i+16)))
	aO = aN & -2
	aP = aO
	N = aN
	O = aO
	goto ai
aj:
	ak = aP
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == ak {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aQ != 0 {
		ak = aQ
		goto av
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5123(m, O, w)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		aV = w
		aW = N
		aX = O
		aY = 0
		goto h
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	aS = i + 20
	if N&1 != 0 {
		goto aw
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = b8
ax:
	aZ = aT
	goto g
aw:
	aT = aS
	goto ax
aq:
	ca = *(*int32)(unsafe.Add(a, uint32(w)))
	al = ca
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5124(m, i, al)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cc = m.G1
	if cc == aU {
		aV = al
		aW = P
		aX = Q
		aY = aU
		goto h
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	a0 = 0
	if d == a0 {
		Z = c
		aa = t
		ab = v
		ac = u
		H = a0
		goto b
	}
	if d&3 != 0 {
		ad = c
		I = d
		ae = t
		af = v
		ag = u
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)))
	if cp&31 != 12 {
		ad = c
		I = d
		ae = t
		af = v
		ag = u
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a2 = a1 & -2
	am = a2
	f = a2
	g = a1
	goto s
t:
	S = am
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 27870016 {
		a4 = S
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if an != 0 {
		S = an
		goto ay
	}
	ao = an
	goto u
v:
	m.StepsLeft = b - 1
	Fn5123(m, f, 27870016)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cs = m.G1
	if cs == a3 {
		k = c
		l = d
		n = ao
		o = f
		p = g
		q = a3
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ap = d + 20
	if g&1 != 0 {
		goto az
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ap)))
	a5 = cv
aA:
	dI = *(*int64)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a6
	dJ = *(*int64)(unsafe.Add(a, uint32(a6+32)))
	if dI == dJ {
		Z = c
		aa = ap
		ab = f
		ac = g
		H = 2
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 4294963200 <= uint32(T) {
		bk = c
		aC = d
		aD = T
		aE = f
		aF = g
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 4096
	aq = T
	goto A
az:
	a5 = ap
	goto aA
B:
	A = 0
	cx = m.G1
	if cx == 2 {
		goto aB
	}
	e = d
	a7 = A
	B = A
	C = A
aC:
	cG = m.G1
	if cG == 2 {
		goto aD
	}
	V = A
aE:
	cN = m.G1
	if cN == 0 {
		goto aF
	}
	as = A
	j = a7
aG:
	cP = m.G1
	if cP == 0 {
		goto aH
	}
	ba = as
	D = B
	E = C
aI:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
aK:
	cS = m.G1
	bc = 0
	if base.B2i32(cS == bc)|base.B2i32(V == bc) != 0 {
		goto aL
	}
aM:
	cU = m.G1
	if cU == 0 {
		goto aN
	}
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	av = e
aQ:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(V == 1) != 0 {
		goto aR
	}
	bf = av
aS:
	c0 = m.G1
	if c0 == 0 {
		goto aT
	}
	F = bf
	W = D
	X = E
d:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(V == 2) != 0 {
		goto aU
	}
aV:
	c3 = m.G1
	if c3 == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dd = m.G1
	if dd == 1 {
		k = c
		l = d
		n = aq
		o = f
		p = g
		q = 2
		goto a
	}
	goto C
aB:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	cD = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e = cC
	a7 = cD
	B = cF
	C = cE
	goto aC
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aA
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ay
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	goto i
aD:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	V = cM
	goto aE
aF:
	cO = m.G0
	ar = cO - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = e
	as = base.B2i32(e == 0)
	j = ar
	goto aG
aH:
	if as != 0 {
		F = e
		W = B
		X = C
		goto d
	}
	if e&3 != 0 {
		F = e
		W = B
		X = C
		goto d
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ&31 != 12 {
		F = e
		W = B
		X = C
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a9 = a8 & -2
	ba = a9
	D = a9
	E = a8
	goto aI
aJ:
	at = ba
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 27870016 {
		goto aO
	}
	bb = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if bb != 0 {
		at = bb
		goto aX
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5123(m, D, 27870016)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ax = e
		ay = D
		az = E
		aA = 0
		goto e
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bd = e + 20
	if E&1 != 0 {
		goto aY
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = cW
aZ:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = be
	m.StepsLeft = b - 1
	au = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = au
	av = au
	goto aQ
aY:
	be = bd
	goto aZ
aR:
	aw = 1
	m.StepsLeft = b - 1
	cY = Fn10130(m, j, aw)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == aw {
		ax = av
		ay = D
		az = E
		aA = aw
		goto e
	}
	bf = cY
	goto aS
aT:
	m.G0 = j + 16
	goto i
aU:
	m.StepsLeft = b - 1
	Fn5124(m, F, 25171299)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ax = F
		ay = W
		az = X
		aA = 2
		goto e
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(G) <= 4095 {
		bl = c
		bm = d
		bn = G
		bo = f
		bp = g
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G - 4096
	df = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if df != 0 {
		Z = c
		aa = G
		ab = f
		ac = g
		H = 6
		goto b
	}
	aB = G
	goto E
F:
	m.StepsLeft = b - 1
	dh = Fn10138(m, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		k = c
		l = d
		n = aB
		o = f
		p = g
		q = 3
		goto a
	}
	goto G
H:
	bi = c
	bj = d
	goto K
I:
	bh = 0
	goto J
L:
	m.G0 = J + 16
	m.StepsLeft = b
	return H
M:
	m.StepsLeft = b - 1
	Fn5124(m, I, 25171299)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		k = ad
		l = I
		n = ae
		o = af
		p = ag
		q = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	dq = *(*int32)(unsafe.Add(a, _consts[31]))
	ah = dq
	goto R
S:
	m.StepsLeft = b - 1
	Fn5083(m, ah, 25172025, 0)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		k = ah
		l = aC
		n = aD
		o = aE
		p = aF
		q = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dv = *(*int32)(unsafe.Add(a, _consts[31]))
	aG = dv
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5083(m, aG, 25172198, 0)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		k = aG
		l = bm
		n = bn
		o = bo
		p = bp
		q = 6
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cf, cg, ch, ci, cj, h, ck, cl, cm, cn, co, cp, cq, cr, e int32
	var d, L, am, bg, an, N, w, cs, ct, cu, cv, cw, cx, cy, i, cz int32
	var cA, bh, c, cB, bi, O, cC, cD, cE, cF, cG, P, cH, cI, cJ, cK int32
	var j, x, C, bj, cL, cM, cN, cO, cP, cQ, cR, ao, cS, y, cT, cU int32
	var bk, bl, bm, Q, R, cV, ap, bn, cW, bo, cX, cY, cZ, bp, c0, bq int32
	var S, T, c1, c2, aq, c3, br, c4, c5, bs, bt, bu, bv, c6, c7, c8 int32
	var c9, da, db, U, dc, dd, de, bw, df, k, dg, V, dh, di, dj, bx int32
	var ar, by, dk, dl, W, f, dm, bz, as, dn, D, do, dp, dq, dr, ds int32
	var E, dt, du, dv, dw, dx, F, z, bA, bB, at, dy, dz, dA, dB, dC int32
	var dD, dE, X, dF, dG, bC, dH, dI, au, l, dJ, Y, dK, bD, dL, dM int32
	var Z, dN, dO, aa, dP, dQ, bE, dR, av, dS, dT, dU, aw, ax, ay, dV int32
	var bF, dW, dX, dY, az, aA, aB, aC, aD, dZ, d0, d1, d2, d3, d4, G int32
	var d5, d6, d7, bG, d8, aE, d9, ab, ea, eb, ec, g, ed, H, ee, ef int32
	var eg, eh, ac, aF, aG, ad, bH, bI, bJ, bK, bL, aH, bM, bN, aI, bO int32
	var bP, aJ, bQ, bR, ei, aK, ej, A, ek, el, ae, em, en, eo, aL, ep int32
	var af, eq, er, es, bS, I, ag, et, ah, aM, aN, aO, aP, eu, bT, ev int32
	var ew, ex, ey, ez, aQ, eA, eB, eC, ai, aR, aS, eD, eE, eF, eG, eH int32
	var eI, eJ, aT, eK, bU, eL, eM, aU, eN, bV, eO, eP, bW, bX, eQ, eR int32
	var eS, eT, eU, eV, aV, eW, eX, eY, eZ, e0, bY, aW, aX, aY, aZ, e1 int32
	var bZ, a0, e2, aj, e3, e4, e5, e6, e7, J, e8, e9, fa, fb, fc, a1 int32
	var ak, b0, a2, b1, fd, fe, ff, fg, fh, fi, fj, a3, fk, b2, a4, a5 int32
	var a6, fl, b3, fm, fn, B, fo, b4, fp, fq, b5, a7, fr, b6, fs, ft int32
	var b7, b8, b9, fu, fv, fw, fx, fy, fz, K, fA, fB, fC, ca, fD, a8 int32
	var fE, fF, a9, fG, fH, fI, fJ, fK, fL, ba, fM, fN, fO, al, bb, bc int32
	var fP, fQ, fR, fS, fT, fU, fV, bd, fW, cb, fX, fY, be, fZ, cc, f0 int32
	var f1, cd, ce, f2, f3, f4, f5, f6, f7, bf, f8, f9, ga, gb, gc, o int32
	var p, q, r, s, t, u, gd, ge, gf, gg, gh, gi, n, gj, gk, gl int32
	_ = dW
	v = 0
	cf = m.G1
	if cf == 2 {
		goto p
	}
	e = l0
	d = l1
	L = l2
	am = v
	bg = v
	an = v
	N = v
	w = v
q:
	cs = m.G1
	if cs == 2 {
		goto r
	}
	i = v
s:
	cz = m.G1
	if cz == 0 {
		goto t
	}
	c = bg
u:
	cB = m.G1
	bi = 0
	if base.B2i32(cB == bi)|base.B2i32(i == bi) != 0 {
		goto v
	}
	k = an
w:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	V = base.B2i32(uint32(e-3) <= 4294967293)
y:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	W = V
	f = N
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	as = W
C:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
E:
	aE = as
e:
	d9 = m.G1
	if d9 != 0 {
		goto F
	}
	ab = c + 12
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	g = ab
I:
	ed = m.G1
	if ed != 0 {
		goto J
	}
	H = base.B2i32(g == 0)
K:
	ee = m.G1
	if ee == 0 {
		goto L
	}
	A = k
M:
	ek = m.G1
	if ek == 0 {
		goto N
	}
	ae = e
O:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 3) != 0 {
		goto P
	}
	aL = ae
Q:
	ep = m.G1
	if ep == 0 {
		I = aL
		ag = A
		goto b
	}
	af = aL
R:
	eq = m.G1
	if eq == 0 {
		goto S
	}
	bS = af
T:
	I = bS
	ag = A
b:
	et = m.G1
	if et == 0 {
		goto U
	}
	ah = I
	aM = g
	aN = ag
	aO = f
	aP = H
V:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(i == 4) != 0 {
		goto W
	}
X:
	e0 = m.G1
	if e0 == 0 {
		goto Y
	}
	bY = ah
	aW = aM
	aX = aN
	aY = aO
	aZ = aP
Z:
	e1 = m.G1
	if e1 == 0 {
		goto aa
	}
	a0 = bY
ab:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 5) != 0 {
		goto ac
	}
	a8 = a0
ad:
	fE = m.G1
	if fE == 0 {
		goto ae
	}
	a9 = d
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
ah:
	gc = m.G1
	if gc == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 32
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	co = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = ck
	d = cr
	L = cl
	am = cm
	bg = cn
	an = co
	N = cp
	w = cq
	goto q
a:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = u
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = t
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 32
	m.StepsLeft = b
	return 0
r:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	i = cy
	goto s
t:
	cA = m.G0
	bh = cA - 16
	m.G0 = bh
	c = bh
	goto u
v:
	O = 0
	cC = m.G1
	if cC == 2 {
		goto aj
	}
	j = L
	x = 27874832
	C = O
	bj = O
ak:
	cL = m.G1
	if cL == 2 {
		goto al
	}
	ao = O
am:
	cS = m.G1
	if cS != 0 {
		goto an
	}
	y = base.B2i32(j == 0)
ao:
	cT = m.G1
	if cT == 0 {
		goto ap
	}
	bm = O
	Q = C
	R = y
aq:
	cV = m.G1
	if cV == 0 {
		goto ar
	}
as:
	cW = m.G1
	bo = 0
	if base.B2i32(cW == bo)|base.B2i32(ao == bo) != 0 {
		goto at
	}
au:
	cY = m.G1
	if cY == 0 {
		goto av
	}
aw:
	cZ = m.G1
	if cZ == 0 {
		goto ax
	}
	S = Q
	T = R
c:
	c1 = m.G1
	if c1 == 0 {
		goto ay
	}
	aq = x
az:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(ao == 1) != 0 {
		goto aA
	}
aB:
	c5 = m.G1
	if c5 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	df = m.G1
	if df == 1 {
		o = e
		p = d
		q = am
		r = an
		s = N
		t = w
		u = 0
		goto a
	}
	k = bw
	goto w
aj:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	cI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j = cH
	x = cI
	C = cK
	bj = cJ
	goto ak
g:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = bv
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(U))) = j
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bu
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bt
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 16
	bw = 0
	goto f
al:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	ao = cR
	goto am
an:
	y = bj
	goto ao
ap:
	if y != 0 {
		S = C
		T = y
		goto c
	}
	if j&3 != 0 {
		S = C
		T = y
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(j)))
	if cU&31 != 12 {
		S = C
		T = y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+16)))
	bl = bk & -2
	bm = bl
	Q = bk
	R = bl
	goto aq
ar:
	ap = bm
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == ap {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if bn != 0 {
		ap = bn
		goto aD
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn5123(m, R, x)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		bs = x
		bt = Q
		bu = R
		bv = 0
		goto g
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	bp = j + 20
	if Q&1 != 0 {
		goto aE
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = c0
aF:
	bw = bq
	goto f
aE:
	bq = bp
	goto aF
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(x)))
	aq = c2
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5124(m, j, aq)
	a = m.M
	b = m.StepsLeft
	br = 1
	c4 = m.G1
	if c4 == br {
		bs = aq
		bt = S
		bu = T
		bv = br
		goto g
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	V = am
	goto y
z:
	if V != 0 {
		ah = e
		aM = V
		aN = k
		aO = N
		aP = w
		goto V
	}
	di = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = di
	dj = m.G0
	bx = 16
	ar = dj - bx
	m.G0 = ar
	m.StepsLeft = b - 1
	by = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = by
	dk = *(*int32)(unsafe.Add(a, uint32(by+8)))
	m.StepsLeft = b - 1
	dl = Fn10846(m, dk)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + bx
	W = base.B2i32(e != 2)
	f = base.B2i32(dl != 0)
	goto A
B:
	if W != 0 {
		aE = W
		goto e
	}
	bz = base.B2i32(f == 0)
	if f == 0 {
		aE = bz
		goto e
	}
	as = bz
	goto C
D:
	D = 0
	do = m.G1
	if do == 2 {
		goto aG
	}
	F = 25179682
	z = D
	bA = D
	bB = D
	at = D
aH:
	dy = m.G1
	if dy == 2 {
		goto aI
	}
	X = D
aJ:
	dF = m.G1
	if dF == 0 {
		goto aK
	}
	au = bA
	l = bB
aL:
	dJ = m.G1
	if dJ == 0 {
		goto aM
	}
	Y = au
aN:
	dK = m.G1
	bD = 0
	if base.B2i32(dK == bD)|base.B2i32(X == bD) != 0 {
		goto aO
	}
	Z = Y
aP:
	dN = m.G1
	if dN == 0 {
		goto aQ
	}
	aa = at
aR:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(X == 1) != 0 {
		goto aS
	}
	av = z
aT:
	dS = m.G1
	if dS == 0 {
		goto aU
	}
	aw = F
	ax = av
	ay = Z
aV:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(X == 2) != 0 {
		goto aW
	}
h:
	dY = m.G1
	if dY == 0 {
		goto aX
	}
i:
	bG = 1
	d8 = m.G1
	if d8 == bG {
		o = e
		p = d
		q = as
		r = k
		s = f
		t = w
		u = bG
		goto a
	}
	goto E
aG:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 20
	ds = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(E)))
	du = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = dt
	z = dx
	bA = du
	bB = dv
	at = dw
	goto aH
d:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = aD
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aC
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 20
	goto i
aI:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	X = dE
	goto aJ
aK:
	dG = m.G0
	bC = dG - 16
	m.G0 = bC
	m.StepsLeft = b - 1
	dH = Fn11041(m)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	au = base.B2i32(dI == 2)
	l = bC
	goto aL
aM:
	if au != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = z
	Y = l + 8
	goto aN
aO:
	m.StepsLeft = b - 1
	dL = Fn11163(m, Y)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		az = F
		aA = z
		aB = Y
		aC = at
		aD = 0
		goto d
	}
	Z = dL
	goto aP
aQ:
	dO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = dO
	goto aR
aS:
	m.StepsLeft = b - 1
	dQ = Fn5091(m, 0, Z, aa, F, z)
	a = m.M
	b = m.StepsLeft
	bE = 1
	dR = m.G1
	if dR == bE {
		az = F
		aA = z
		aB = Z
		aC = aa
		aD = bE
		goto d
	}
	av = dQ
	goto aT
aU:
	dT = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = av
	dU = *(*int32)(unsafe.Add(a, _consts[76]))
	aw = dT
	ax = dU
	ay = l + 12
	goto aV
aW:
	bF = 1
	m.StepsLeft = b - 1
	dW = Fn11018(m, aw, ax, bF, ay)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bF {
		az = aw
		aA = ax
		aB = ay
		aC = aa
		aD = 2
		goto d
	}
	goto h
aX:
	m.G0 = l + 16
	goto i
F:
	ab = aE
	goto G
H:
	m.StepsLeft = b - 1
	eb = Fn10034(m, ab)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		o = e
		p = d
		q = ab
		r = k
		s = f
		t = w
		u = 2
		goto a
	}
	g = eb
	goto I
J:
	H = w
	goto K
L:
	if H != 0 {
		goto j
	}
	if g == 3249 {
		goto aY
	}
	eh = *(*int32)(unsafe.Add(a, uint32(k+24)))
	ac = *(*int32)(unsafe.Add(a, uint32(eh+48)))
	if ac == 0 {
		goto j
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if aG <= aF {
		aK = aF
		goto k
	}
	if 174 < uint32(g) {
		goto aZ
	}
	ad = g
a0:
	bH = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	bI = 2
	bJ = bH + aG<<(uint(bI)%32)
	bK = 1
	bL = aG - bK
	aH = ad & bL
	bM = *(*int32)(unsafe.Add(a, uint32(bJ+aH<<(uint(bI)%32))))
	if ad != int32(uint32(bM)>>(uint(bK)%32)) {
		goto a1
	}
	bR = aH
a2:
	ei = *(*int32)(unsafe.Add(a, uint32(bH+bR<<2)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = ei
	aK = 1
k:
	if aK != 0 {
		ej = *(*int32)(unsafe.Add(a, uint32(c)+8))
		I = ej
		ag = ac
		goto b
	}
j:
	A = base.B2i32(f == 0)
	goto M
aY:
	ef = *(*int32)(unsafe.Add(a, uint32(k+24)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef+52)))
	I = eg
	ag = k
	goto b
aZ:
	ad = int32(uint32(g) >> 4)
	goto a0
a1:
	bN = aH
	aI = 1
	bO = bM
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bO&1 == 0 {
		aK = aF
		goto k
	}
	bP = 1
	aJ = (bN + aI) & bL
	bQ = *(*int32)(unsafe.Add(a, uint32(bJ+aJ<<2)))
	if ad != int32(uint32(bQ)>>(uint(bP)%32)) {
		bN = aJ
		aI = aI + bP
		bO = bQ
		goto a3
	}
	bR = aJ
	goto a2
N:
	if A != 0 {
		af = e
		goto R
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = el
	goto O
P:
	m.StepsLeft = b - 1
	en = Fn11098(m, ae)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		o = ae
		p = d
		q = g
		r = A
		s = f
		t = H
		u = 3
		goto a
	}
	aL = en
	goto Q
S:
	er = base.B2i32(af == 1)
	if af == 1 {
		bY = er
		aW = g
		aX = A
		aY = f
		aZ = H
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bS = es
	goto T
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return I
W:
	bT = 2
	ev = m.G1
	if ev == bT {
		goto a4
	}
	ai = ah
	aR = 1
	aS = bT
a5:
	eD = m.G1
	if eD == 2 {
		goto a6
	}
	aT = 0
a7:
	eK = m.G1
	bU = 0
	if base.B2i32(eK == bU)|base.B2i32(aT == bU) != 0 {
		goto a8
	}
	aU = ai
a9:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(aT == 1) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
bd:
	eZ = m.G1
	if eZ == 1 {
		o = ah
		p = d
		q = aM
		r = aN
		s = aO
		t = aP
		u = 4
		goto a
	}
	goto X
a4:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	ai = eA
	aR = eB
	aS = eC
	goto a5
l:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = bX
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aS
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 12
	goto bd
a6:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	aT = eJ
	goto a7
a8:
	m.StepsLeft = b - 1
	eL = Fn10865(m, ai, aR, aS)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		bW = ai
		bX = 0
		goto l
	}
	aU = eL
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5257(m, aU)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eO = m.G1
	if eO == bV {
		bW = aU
		bX = bV
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ
	a0 = bZ
	goto ab
ac:
	aj = 0
	e3 = m.G1
	if e3 == 2 {
		goto be
	}
	a1 = 25385557
	ak = c
	b0 = aj
	a2 = aj
	b1 = aj
bf:
	fd = m.G1
	if fd == 2 {
		goto bg
	}
	a3 = aj
bh:
	fk = m.G1
	if fk == 0 {
		goto bi
	}
	a5 = b0
	a6 = b1
bj:
	fl = m.G1
	b3 = 0
	if base.B2i32(fl == b3)|base.B2i32(a3 == b3) != 0 {
		goto bk
	}
	B = a5
bl:
	fo = m.G1
	if fo == 0 {
		goto bm
	}
	a7 = a2
bn:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(a3 == 1) != 0 {
		goto bo
	}
bp:
	ft = m.G1
	if ft == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		o = a0
		p = d
		q = aW
		r = aX
		s = aY
		t = aZ
		u = 5
		goto a
	}
	a8 = ca
	goto ad
be:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 20
	e7 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	e9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a1 = e8
	ak = fc
	b0 = e9
	a2 = fa
	b1 = fb
	goto bf
n:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = b9
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = a6
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 20
	ca = 0
	goto m
bg:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	a3 = fj
	goto bh
bi:
	b2 = m.G0
	a4 = b2 - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = ak
	a5 = b2
	a6 = a4
	goto bj
bk:
	m.StepsLeft = b - 1
	fm = Fn9576(m, 120)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		b7 = a5
		b8 = a2
		b9 = 0
		goto n
	}
	B = fm
	goto bl
bm:
	b4 = B + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	if fp&32 != 0 {
		goto br
	}
	b5 = b4
bs:
	a7 = b5
	goto bn
br:
	fq = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = fq
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn9427(m, B, a7, a1, ak)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	fs = m.G1
	if fs == b6 {
		b7 = B
		b8 = a7
		b9 = b6
		goto n
	}
	goto bp
bq:
	m.G0 = a6 + 16
	ca = B
	goto m
ae:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a9 = fF
	goto af
ag:
	fH = m.G1
	if fH == 2 {
		goto bt
	}
	al = a8
	bb = L
	bc = a9
bu:
	fP = m.G1
	if fP == 2 {
		goto bv
	}
	bd = 0
bw:
	fW = m.G1
	cb = 0
	if base.B2i32(fW == cb)|base.B2i32(bd == cb) != 0 {
		goto bx
	}
	be = al
by:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(bd == 1) != 0 {
		goto bz
	}
bA:
	f1 = m.G1
	if f1 == 0 {
		goto bB
	}
bC:
	gb = m.G1
	if gb == 1 {
		o = a8
		p = a9
		q = aW
		r = aX
		s = aY
		t = aZ
		u = 6
		goto a
	}
	goto ah
bt:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(ba)))
	fN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	al = fM
	bb = fN
	bc = fO
	goto bu
o:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = ce
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = cd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = bc
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	goto bC
bv:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bd = fV
	goto bw
bx:
	m.StepsLeft = b - 1
	fX = Fn5151(m, al, bb, bc)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		cd = al
		ce = 0
		goto o
	}
	be = fX
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5257(m, be)
	a = m.M
	b = m.StepsLeft
	cc = 1
	f0 = m.G1
	if f0 == cc {
		cd = be
		ce = cc
		goto o
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10401(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aM, aN, aO, aP, aQ, f, aR, aS, aT, aU, aV, aW, d, p, ad int32
	var ae, D, E, aX, aY, aZ, a0, a1, a2, a3, j, a4, af, S, F, c int32
	var a5, ag, a6, a7, G, a8, H, z, k, l, a9, ah, ba, bb, I, bc int32
	var ai, aj, T, bd, ak, be, bf, bg, bh, bi, U, bj, al, bk, bl, bm int32
	var bn, bo, bp, bq, am, br, an, bs, J, bt, ao, ap, bu, bv, e, bw int32
	var aq, ar, as, bx, at, by, bz, bA, bB, bC, bD, bE, V, bF, bG, bH int32
	var W, bI, X, bJ, au, bK, av, g, bL, K, bM, L, bN, bO, N, bP int32
	var aw, bQ, bR, bS, bT, ax, Y, bU, ay, az, aA, aB, bV, bW, Z, bX int32
	var bY, bZ, q, r, s, t, u, v, b0, b1, b2, b3, b4, b5, h, b6 int32
	var b7, b8 int32
	var aC, b9, ca, aD, A, aE, O, aa, aF, ab, cb, aG, n, P, Q, B int64
	var cc, cd, o, aH, aI, i, ac, C, ce, aJ, R, aK, aL, w, x int64
	y = 0
	aC = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	d = l0
	p = l1
	ad = y
	ae = y
	aD = aC
	A = aC
	D = y
	E = y
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	j = y
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	F = ad
	c = ae
	O = aD
i:
	a5 = m.G1
	ag = 0
	if base.B2i32(a5 == ag)|base.B2i32(j == ag) != 0 {
		goto j
	}
	G = F
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	H = p
	z = G
	ab = O
	k = D
	l = E
m:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(j == 1) != 0 {
		goto n
	}
o:
	bb = m.G1
	if bb == 0 {
		goto p
	}
	I = H
	n = ab
	P = A
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	T = I
	B = P
s:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(j == 2) != 0 {
		goto t
	}
	X = T
u:
	bJ = m.G1
	if bJ == 0 {
		g = X
		C = B
		goto c
	}
	au = X
	ac = B
v:
	bK = m.G1
	if bK != 0 {
		goto w
	}
	av = base.I32_wrap_i64(ac)
x:
	g = av
	C = ac
c:
	bL = m.G1
	if bL != 0 {
		goto y
	}
	K = base.B2i32(n&1 == 0)
z:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	L = K
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	aJ = n
D:
	N = L
	R = aJ
E:
	bP = m.G1
	if bP != 0 {
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	aw = base.B2i32(g&1 == 0)
G:
	bQ = m.G1
	if aw|bQ != 0 {
		goto H
	}
	Y = g >> 1
I:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	ay = Y
	az = N
	aK = R
	aL = C
	aA = k
	aB = l
K:
	bV = m.G1
	if bV == 0 {
		goto L
	}
	Z = d
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	m.StepsLeft = b
	return
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 40
	aQ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(f)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aR
	p = aW
	ad = aT
	ae = aS
	aD = b9
	A = ca
	D = aU
	E = aV
	goto e
a:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = v
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = u
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 40
	m.StepsLeft = b
	return
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	j = a3
	goto g
h:
	af = m.G0
	S = af + -64
	m.G0 = S
	aE = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(S)+24)) = aE
	F = af + -40
	c = S
	O = aE
	goto i
j:
	m.StepsLeft = b - 1
	a6 = Fn10402(m, F)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		q = d
		r = p
		s = F
		w = O
		x = A
		t = D
		u = E
		v = 0
		goto a
	}
	G = a6
	goto k
l:
	if G != 0 {
		ay = p
		az = G
		aK = O
		aL = A
		aA = D
		aB = E
		goto K
	}
	aa = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aa
	aF = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aF
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aF
	H = c + 16
	z = c + 8
	ab = aa
	k = c + 56
	l = c + 48
	goto m
n:
	m.StepsLeft = b - 1
	Fn10395(m, H, z, k, l)
	a = m.M
	b = m.StepsLeft
	ah = 1
	ba = m.G1
	if ba == ah {
		q = d
		r = H
		s = z
		w = ab
		x = A
		t = k
		u = l
		v = ah
		goto a
	}
	goto o
p:
	cb = *(*int64)(unsafe.Add(a, uint32(c)+56))
	aG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	I = base.B2i32(aG&1 == 0)
	n = cb
	P = aG
	goto q
r:
	if I != 0 {
		au = I
		ac = P
		goto v
	}
	Q = P >> 1
	ai = base.B2i32(2147483647 < uint64(Q+1073741824))
	if ai != 0 {
		T = ai
		B = Q
		goto s
	}
	aj = 1
	g = base.I32_wrap_i64(Q)<<(uint(aj)%32) | aj
	C = Q
	goto c
t:
	ak = 0
	be = m.G1
	if be == 2 {
		goto Q
	}
	o = B
	al = ak
	aH = 0
R:
	bk = m.G1
	if bk == 2 {
		goto S
	}
	am = ak
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	J = al
	i = aH
V:
	bt = m.G1
	ao = 0
	if base.B2i32(bt == ao)|base.B2i32(am == ao) != 0 {
		goto W
	}
	e = J
X:
	bw = m.G1
	if bw == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		q = d
		r = T
		s = z
		w = n
		x = B
		t = k
		u = l
		v = 2
		goto a
	}
	X = W
	goto u
Q:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bi)))
	cc = *(*int64)(unsafe.Add(a, uint32(U)))
	cd = *(*int64)(unsafe.Add(a, uint32(U)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	o = cc
	al = bj
	aH = cd
	goto R
Z:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(V))) = o
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(V)+12)) = i
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	W = 0
	goto b
S:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	am = bq
	goto T
U:
	if !(uint64(o+1073741824) <= 2147483647) {
		aI = o >> 63
		bs = *(*int32)(unsafe.Add(a, _consts[1]))
		J = bs
		i = aI ^ o - aI
		goto V
	}
	an = 1
	W = base.I32_wrap_i64(o)<<(uint(an)%32) | an
	goto b
W:
	ap = 1
	m.StepsLeft = b - 1
	bu = Fn4221(m, J, 2, ap)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == ap {
		goto Z
	}
	e = bu
	goto X
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if aq&16384 != 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(bx))) = i
	if 4294967296 <= uint64(i) {
		goto ab
	}
	at = base.B2i32(base.I32_wrap_i64(i) != 0)
ac:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = at
ad:
	if o < 0 {
		goto ae
	}
af:
	W = e
	goto b
aa:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto ag
	}
	ar = 0
ah:
	if 4294967296 <= uint64(i) {
		goto ai
	}
	as = ar
aj:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq&-16744449 | as
	goto ad
ag:
	ar = 32768
	goto ah
ai:
	as = 65536
	goto aj
ab:
	at = 2
	goto ac
ae:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = by & -8193
	goto af
w:
	av = au
	goto x
y:
	K = z
	goto z
A:
	if K == 0 {
		N = K
		R = n >> 1
		goto E
	}
	L = base.I32_wrap_i64(n)
	goto B
C:
	m.StepsLeft = b - 1
	ce = Fn7496(m, L)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		q = d
		r = g
		s = L
		w = n
		x = C
		t = k
		u = l
		v = 3
		goto a
	}
	aJ = ce
	goto D
F:
	aw = N
	goto G
H:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 4) != 0 {
		goto ak
	}
	ax = g
al:
	Y = ax
	goto I
ak:
	m.StepsLeft = b - 1
	bS = Fn7468(m, g)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = d
		r = g
		s = N
		w = R
		x = C
		t = k
		u = l
		v = 4
		goto a
	}
	ax = bS
	goto al
J:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Y
	m.G0 = c - -64
	m.StepsLeft = b
	return
L:
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn5083(m, Z, 25274365, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = Z
		r = ay
		s = az
		w = aK
		x = aL
		t = aA
		u = aB
		v = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bq, br, bs, bt, bu, l, bv, bw, bx, by, bz, bA, bB, w, h int32
	var x, S, aB, aC, aD, bC, bD, bE, bF, bG, bH, bI, t, bJ, bK, i int32
	var aE, bL, bM, T, bN, U, g, y, c, aF, bO, j, n, e, aG, aH int32
	var aI, bP, aJ, aK, bQ, aL, bR, bS, aM, z, f, bT, aN, V, A, W int32
	var bU, X, aO, B, bV, aP, Y, aQ, Z, bW, C, D, aa, bX, aR, bY int32
	var bZ, ab, b0, aS, aT, q, b1, k, b2, E, b3, F, b4, aU, G, b5 int32
	var ac, r, aV, aW, aX, aY, ad, aZ, a0, a1, ae, a2, a3, b6, u, af int32
	var ag, v, b7, ah, b8, b9, ca, cb, cc, a4, cd, ce, ai, a5, cf, aj int32
	var cg, ch, ci, cj, ck, cl, cm, cn, a6, co, cp, ak, cq, a7, cr, cs int32
	var al, ct, cu, cv, cw, cx, cy, a8, cz, cA, cB, a9, ba, cC, H, cD int32
	var cE, cF, am, cG, bb, bc, an, cH, bd, cI, cJ, cK, cL, cM, ao, cN int32
	var cO, cP, I, o, be, cQ, cR, cS, cT, cU, cV, cW, J, cX, cY, ap int32
	var d, cZ, bf, aq, c0, bg, c1, c2, K, c3, c4, c5, L, c6, c7, bh int32
	var c8, ar, c9, N, as, da, db, dc, bi, dd, at, au, av, de, df, dg int32
	var dh, di, dj, aw, dk, dl, dm, bj, dn, bk, ax, do, bl, ay, dp, O int32
	var P, Q, R, dq, dr, ds, dt, du, dv, p, dw, dx, dy int32
	var az, dz, dA, dB, dC, dD, dE, dF, bm, bn, bo, aA, dG, dH, dI, dJ int64
	var dK, dL, dM, bp, dN, dO, dP, dQ, dR, dS, dT, dU, dV int64
	s = 0
	bq = m.G1
	if bq == 2 {
		goto k
	}
	w = l0
	h = l1
	x = l2
	S = l3
	aB = s
	aC = s
	aD = s
l:
	bC = m.G1
	if bC == 2 {
		goto m
	}
	t = s
n:
	bJ = m.G1
	if bJ == 0 {
		goto o
	}
	g = aB
	y = aC
	c = aD
	aF = s
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	z = w
	f = y
r:
	bT = m.G1
	if bT == 0 {
		goto s
	}
	V = z
	A = x
	W = g
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	C = V
	D = A
	aa = W
v:
	bX = m.G1
	aR = 0
	if base.B2i32(bX == aR)|base.B2i32(t == aR) != 0 {
		goto w
	}
	ab = aa
x:
	b0 = m.G1
	if b0 == 0 {
		ax = ab
		goto e
	}
	aS = C
	aT = D
	q = ab
y:
	b1 = m.G1
	if b1 == 0 {
		goto z
	}
	ag = aS
	v = aT
A:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(t == 1) != 0 {
		goto B
	}
	H = ag
C:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
	am = q
E:
	cG = m.G1
	if cG == 0 {
		ax = am
		goto e
	}
	bb = H
	bc = v
	an = am
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(t == 3) != 0 {
		goto G
	}
	bk = an
H:
	ax = bk
e:
	do = m.G1
	if do == 0 {
		goto I
	}
	bl = f
J:
	ay = bl
f:
	dp = m.G1
	if dp == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	by = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+24))
	w = bv
	h = bw
	x = bx
	S = by
	aB = bz
	aC = bB
	aD = bA
	goto l
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = R
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = f
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 28
	m.StepsLeft = b
	return 0
m:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	t = bI
	goto n
o:
	bK = m.G0
	i = bK - 96
	m.G0 = i
	aE = 0
	bL = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if bL == aE {
		goto L
	}
M:
	az = *(*int64)(unsafe.Add(a, uint32(w)))
	if 18310926899920143615 <= uint64(az-67908586878892801) {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, _consts[104])) = 61
	U = 0
P:
	g = U
	y = aE
	c = i
	aF = base.B2i32(U == 0)
	goto p
L:
	bM = 1
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(bM)
	goto M
N:
	T = 0
	m.StepsLeft = b - 1
	Fn12613(m, az, T, i+32, i+36, T, i+40)
	a = m.M
	b = m.StepsLeft
	dz = int64(*(*int32)(unsafe.Add(a, uint32(i)+36)))
	m.StepsLeft = b - 1
	bN = Fn12612(m, az+dz, i)
	a = m.M
	b = m.StepsLeft
	if T <= bN {
		U = i
		goto P
	}
	goto O
q:
	if aF != 0 {
		ay = y
		goto f
	}
	dA = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = dB
	dC = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = dC
	dD = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dD
	dE = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = dF
	j = c + 48
	n = m.G0
	e = n + -64
	m.G0 = e
	m.StepsLeft = b - 1
	bm = Fn12619(m, j)
	a = m.M
	b = m.StepsLeft
	aG = n + -16
	aH = n + -12
	aI = n + -8
	m.StepsLeft = b - 1
	Fn12613(m, bm, 1, aG, aH, n+-52, aI)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+52))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if aK != bQ {
		goto Q
	}
	bn = 0
R:
	if 0 <= aK {
		goto S
	}
	bo = 0
T:
	aA = bm - (bo + base.I64_extend_i32_s(aJ))
	aL = 0
	m.StepsLeft = b - 1
	Fn12613(m, aA, aL, aG, aH, n+-52, aI)
	a = m.M
	b = m.StepsLeft
	dG = int64(*(*int32)(unsafe.Add(a, uint32(e)+52)))
	m.StepsLeft = b - 1
	bR = Fn12612(m, aA+dG, n+-48)
	a = m.M
	b = m.StepsLeft
	if aL <= bR {
		goto U
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = 61
	bp = -1
V:
	m.G0 = e - -64
	dN = int64(*(*int32)(unsafe.Add(a, uint32(c)+84)))
	dO = int64(*(*int32)(unsafe.Add(a, uint32(g+36))))
	dP = *(*int64)(unsafe.Add(a, uint32(w)))
	if bp+dN != dO+dP {
		ay = y
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	aM = *(*int32)(unsafe.Add(a, uint32(c)+40))
	z = base.B2i32(aM == 0)
	f = aM
	goto r
Q:
	bn = base.I64_extend_i32_s(bP - aJ)
	goto R
S:
	bo = bn
	goto T
U:
	dH = *(*int64)(unsafe.Add(a, uint32(e)+56))
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(j))) = dM
	bp = aA
	goto V
s:
	if z != 0 {
		bb = z
		bc = x
		an = g
		goto F
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	V = aN
	A = base.B2i32(aN == 0)
	W = f
	goto t
u:
	if A == 0 {
		goto W
	}
	Z = W
X:
	bW = *(*int32)(unsafe.Add(a, _consts[129]))
	C = bW
	D = Z - f
	aa = Z
	goto v
W:
	X = V
	aO = A
	B = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = base.B2i32(base.I32_extend8_s(X) < 0)
	if base.I32_extend8_s(X) < 0 {
		aS = bV
		aT = aO
		q = B
		goto y
	}
	aP = 1
	Y = B + aP
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+f+aP))))
	if aQ != 0 {
		X = aQ
		aO = Y
		B = Y
		goto Y
	}
	Z = Y + f
	goto X
w:
	m.StepsLeft = b - 1
	bY = Fn9729(m, f, D, C)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		O = C
		P = D
		Q = aa
		R = 0
		goto a
	}
	ab = bY
	goto x
z:
	k = q + f
	if k&3 == 0 {
		r = k
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if b2 == 0 {
		goto Z
	}
	E = k + 1
	if E&3 == 0 {
		r = E
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if b3 == 0 {
		u = E
		goto c
	}
	F = k + 2
	if F&3 == 0 {
		r = F
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4 == 0 {
		u = F
		goto c
	}
	aU = 3
	G = k + aU
	if G&aU == 0 {
		r = G
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if b5 == 0 {
		u = G
		goto c
	}
	ac = k + 4
	if ac&3 != 0 {
		u = ac
		goto c
	}
	r = ac
b:
	aV = r - 5
	aW = r - 4
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 4
	aY = aV + aX
	ad = aW + aX
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	a0 = -2139062144
	if (16843008-aZ|aZ)&a0 == a0 {
		aV = aY
		aW = ad
		goto aa
	}
	a1 = aY
	ae = ad
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 1
	a3 = a1 + a2
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if b6 != 0 {
		a1 = a3
		ae = ae + a2
		goto ab
	}
	u = a3
c:
	af = u - k
ac:
	ag = af
	v = q + af
	goto A
Z:
	af = 0
	goto ac
B:
	ah = 0
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	ai = ah
	a5 = ah
ae:
	cf = m.G1
	if cf != 0 {
		goto af
	}
	aj = 0
ag:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ah
	}
	a6 = ah
ai:
	if base.B2i32(cg == 0)|base.B2i32(a6 == 0) != 0 {
		goto aj
	}
	ak = ai
ak:
	cq = m.G1
	if cq == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = 1
	cC = m.G1
	if cC == ba {
		O = ag
		P = v
		Q = q
		R = ba
		goto a
	}
	H = a9
	goto C
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(a4)))
	ce = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ai = ce
	a5 = cd
	goto ae
am:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = aj
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = ai
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	a9 = 0
	goto g
af:
	aj = a5
	goto ag
ah:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	a6 = cn
	goto ai
aj:
	m.StepsLeft = b - 1
	co = Fn4662(m)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		goto am
	}
	ak = co
	goto ak
al:
	if ak < 0 {
		al = aj
		goto h
	}
	a7 = ak & 16777215
	cr = *(*int32)(unsafe.Add(a, _consts[39]))
	if cr <= a7 {
		al = 0
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a7<<4)+uint32(_consts[40])))
	al = cs
h:
	a9 = al
	goto g
D:
	m.StepsLeft = b - 1
	cE = Fn9729(m, f, v, H)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		O = H
		P = v
		Q = q
		R = 2
		goto a
	}
	am = cE
	goto E
G:
	bd = 0
	cI = m.G1
	if cI == 2 {
		goto an
	}
	I = 25361952
	o = 26
	be = bd
ao:
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	J = bd
aq:
	cX = m.G1
	if cX == 0 {
		goto ar
	}
	d = be
as:
	cZ = m.G1
	if cZ == 0 {
		goto at
	}
	aq = I
au:
	c0 = m.G1
	bg = 0
	if base.B2i32(c0 == bg)|base.B2i32(J == bg) != 0 {
		goto av
	}
aw:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
	K = aq
i:
	c3 = m.G1
	if c3 == 0 {
		goto ay
	}
	L = K
az:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(J == 1) != 0 {
		goto aA
	}
	ar = L
aB:
	c9 = m.G1
	if c9 == 0 {
		goto aC
	}
	N = ar
	as = o
aD:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(J == 2) != 0 {
		goto aE
	}
	bi = N
aF:
	dd = m.G1
	if dd == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dn = m.G1
	if dn == 1 {
		O = bb
		P = bc
		Q = an
		R = 3
		goto a
	}
	bk = bj
	goto H
an:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(ao)))
	cO = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	I = cN
	o = cP
	be = cO
	goto ao
d:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = av
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = d
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	bj = 0
	goto j
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	J = cW
	goto aq
ar:
	cY = m.G0
	ap = cY - 32
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 1610612736
	d = ap
	goto as
at:
	if I != 0 {
		K = I
		goto i
	}
	bf = 25404829
	if o == 0 {
		K = bf
		goto i
	}
	aq = bf
	goto au
av:
	m.StepsLeft = b - 1
	Fn5119(m, 25299541, 755, 25209676, 25343012)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		at = aq
		au = o
		av = 0
		goto d
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	c4 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c4
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(c5)
	L = d + 4
	goto az
aA:
	m.StepsLeft = b - 1
	c7 = Fn9542(m, L)
	a = m.M
	b = m.StepsLeft
	bh = 1
	c8 = m.G1
	if c8 == bh {
		at = L
		au = o
		av = bh
		goto d
	}
	ar = c7
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ar
	N = d + 4
	as = d + 30
	goto aD
aE:
	m.StepsLeft = b - 1
	db = Fn9516(m, 28512304, N, as)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		at = N
		au = as
		av = 2
		goto d
	}
	bi = db
	goto aF
aG:
	m.G0 = d + 32
	bj = bi
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(S))) = ax
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = dS
	dT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = dT
	dU = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(h))) = dV
	bl = h
	goto J
K:
	m.G0 = c + 96
	m.StepsLeft = b
	return ay
}
func Fn10682(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bu, bv, bw, bx, by, j, bz, bA, bB, bC, bD, bE, k, z, aJ int32
	var aK, aL, G, bF, bG, bH, bI, bJ, bK, bL, h, bM, bN, aM, bO, H int32
	var l, bP, aN, bQ, I, f, bR, aO, bS, aP, A, bT, bU, bV, bW, bX int32
	var n, bY, bZ, b0, b1, b2, b3, ae, J, af, aQ, aR, aS, b4, b5, b6 int32
	var b7, b8, b9, ca, aT, cb, cc, ag, cd, ce, aU, aV, K, ah, ai, aj int32
	var ak, cf, aW, aX, cg, ch, aY, ci, cj, ck, cl, cm, cn, co, o, cp int32
	var cq, cr, aZ, cs, al, ct, a0, cu, am, a1, cv, an, L, c, cw, cx int32
	var N, B, cy, ao, cz, cA, cB, cC, cD, p, cE, cF, cG, cH, cI, cJ int32
	var ap, O, P, Q, a2, a3, cK, cL, cM, cN, cO, cP, cQ, aq, cR, cS int32
	var ar, i, as, cT, a4, cU, cV, a5, cW, a6, a7, at, R, au, cX, av int32
	var cY, cZ, C, c0, a8, a9, ba, bb, c1, c2, c3, c4, c5, c6, q, c7 int32
	var c8, c9, bc, bd, da, d, db, be, dc, dd, de, df, dg, S, dh, di int32
	var dj, dk, aw, ax, T, bf, dl, dm, dn, do, dp, dq, dr, bg, ds, dt int32
	var D, ay, az, du, bh, aA, dv, dw, bi, dx, dy, dz, dA, dB, dC, dD int32
	var U, dE, dF, dG, bj, dH, V, dI, g, W, aB, X, dJ, Y, dK, dL int32
	var dM, dN, dO, r, dP, dQ, dR, dS, dT, dU, aC, Z, aD, bk, bl, bm int32
	var dV, dW, dX, dY, dZ, d0, d1, bn, d2, d3, aE, d4, d5, bo, bp, aa int32
	var aF, aG, aH, aI, d6, bq, br, d7, d8, bs, d9, ea, eb, ec, ed, ee int32
	var ef, s, eg, eh, ei, bt, ej, ab, ek, ac, el, em, en, e, E, F int32
	var eo, ep, eq, ad, er, t, u, v, w, es, et, eu, ev, ew, ex, x int32
	var ey, ez, eA int32
	var eB, eC, eD int64
	_ = em
	y = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	k = l0
	z = l1
	aJ = y
	aK = y
	aL = y
	G = y
l:
	bF = m.G1
	if bF == 2 {
		goto m
	}
	h = y
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	H = aJ
	l = aL
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	I = H
	f = aK
r:
	bR = m.G1
	if f != 0 {
		goto s
	}
	aO = 1
t:
	if aO != 0 {
		goto u
	}
	a0 = I
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
	L = a0
	c = G
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	N = L
	B = f
z:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	d = N
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	V = B
D:
	dI = m.G1
	if dI == 0 {
		goto E
	}
	aB = d
	X = V
F:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	ab = aB
H:
	ek = m.G1
	if ek == 0 {
		goto I
	}
	ac = X
J:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	e = ab
	E = ac
	F = c
b:
	eo = m.G1
	if eo == 0 {
		goto M
	}
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	ad = e
d:
	er = m.G1
	if er == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = bz
	z = bE
	aJ = bA
	aK = bB
	aL = bC
	G = bD
	goto l
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = w
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
	m.StepsLeft = b
	return 0
m:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	h = bL
	goto n
o:
	bN = m.G0
	aM = bN - 16
	m.G0 = aM
	bO = *(*int32)(unsafe.Add(a, uint32(z+12)))
	H = bO
	l = aM
	goto p
q:
	if H != 0 {
		ad = H
		goto d
	}
	aN = z + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	I = aN
	f = bQ
	goto r
s:
	aO = bR
	goto t
u:
	bS = m.G1
	aP = 0
	if base.B2i32(bS == aP)|base.B2i32(h == aP) != 0 {
		goto R
	}
	al = I
S:
	ct = m.G1
	if ct == 0 {
		e = al
		E = f
		F = G
		goto b
	}
	a0 = al
	goto v
R:
	A = 0
	bT = m.G1
	if bT == 2 {
		goto T
	}
	ae = k
	J = A
	af = 1
	aQ = A
	aR = A
	aS = A
U:
	b4 = m.G1
	if b4 == 2 {
		goto V
	}
	aT = A
W:
	cb = m.G1
	if cb == 0 {
		goto X
	}
	K = J
	ah = af
	ai = aQ
	aj = aR
	ak = aS
Y:
	cf = m.G1
	aW = 0
	if base.B2i32(cf == aW)|base.B2i32(aT == aW) != 0 {
		goto Z
	}
	aY = K
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cs = m.G1
	if cs == 1 {
		t = I
		u = f
		v = G
		w = 0
		goto a
	}
	al = aZ
	goto S
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 24
	bX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ae = bY
	J = bZ
	af = b0
	aQ = b3
	aR = b1
	aS = b2
	goto U
ac:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ai
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	aZ = 0
	goto f
V:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	aT = ca
	goto W
X:
	cc = m.G0
	ag = cc - 16
	m.G0 = ag
	cd = *(*int32)(unsafe.Add(a, _consts[130]))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(cd+J&524287*20+17))))
	m.StepsLeft = b - 1
	aU = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aU
	if af != 0 {
		goto ad
	}
	aV = 53274
ae:
	K = J & -1610612737
	ah = aV
	ai = aU
	aj = ag
	ak = ce<<2 + 12
	goto Y
ad:
	aV = 53530
	goto ae
Z:
	aX = 1
	m.StepsLeft = b - 1
	cg = Fn5645(m, ai, ae, ah, K, aX, ak)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aX {
		goto ac
	}
	aY = cg
	goto aa
ab:
	m.G0 = aj + 16
	aZ = aY
	goto f
w:
	if f&3 != 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if am&31 != 26 {
		goto e
	}
	if am&127002 == 53274 {
		goto e
	}
	if am&131072 != 0 {
		goto af
	}
	a1 = 1610612736
ag:
	an = a1
ah:
	L = base.B2i32(an&67108864 == 0)
	c = an
	goto x
e:
	cv = *(*int32)(unsafe.Add(a, uint32(f+8)))
	an = cv
	goto ah
af:
	a1 = 1879048193
	goto ag
y:
	if L != 0 {
		aB = L
		X = f
		goto F
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f+24)))
	N = cx
	B = f + 12
	goto z
A:
	ao = 0
	cz = m.G1
	if cz == 2 {
		goto ai
	}
	ap = k
	O = 67108864
	P = N
	Q = 1
	a2 = ao
	a3 = ao
aj:
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	aq = ao
al:
	cR = m.G1
	if cR == 0 {
		goto am
	}
	i = a2
	as = a3
an:
	cT = m.G1
	a4 = 0
	if base.B2i32(cT == a4)|base.B2i32(aq == a4) != 0 {
		goto ao
	}
	a5 = P
ap:
	cW = m.G1
	if cW == 0 {
		goto aq
	}
	at = O
	R = a5
	au = Q
ar:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aq == 1) != 0 {
		goto as
	}
	C = R
at:
	c0 = m.G1
	if c0 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = 1
	da = m.G1
	if da == bd {
		t = N
		u = B
		v = c
		w = bd
		goto a
	}
	d = bc
	goto B
ai:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 24
	cD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(p)))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = cE
	O = cJ
	P = cF
	Q = cG
	a2 = cH
	a3 = cI
	goto aj
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = bb
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = as
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 24
	bc = 0
	goto g
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aq = cQ
	goto al
am:
	cS = m.G0
	ar = cS - 32
	m.G0 = ar
	i = ar
	as = ar + 4
	goto an
ao:
	m.StepsLeft = b - 1
	cU = Fn9433(m, as, P)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		a8 = O
		a9 = P
		ba = Q
		bb = 0
		goto h
	}
	a5 = cU
	goto ap
aq:
	m.StepsLeft = b - 1
	a6 = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a6
	if Q != 0 {
		goto av
	}
	a7 = 53274
aw:
	at = O & -1610612737
	R = a6
	au = a7
	goto ar
av:
	a7 = 53530
	goto aw
as:
	av = 1
	m.StepsLeft = b - 1
	cY = Fn5645(m, R, ap, au, at, av, 36)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == av {
		a8 = at
		a9 = R
		ba = au
		bb = av
		goto h
	}
	C = cY
	goto at
au:
	eB = *(*int64)(unsafe.Add(a, uint32(i)+20))
	*(*int64)(unsafe.Add(a, uint32(C+28))) = eB
	eC = *(*int64)(unsafe.Add(a, uint32(i)+12))
	*(*int64)(unsafe.Add(a, uint32(C+20))) = eC
	eD = *(*int64)(unsafe.Add(a, uint32(i)+4))
	*(*int64)(unsafe.Add(a, uint32(C+12))) = eD
	m.G0 = i + 32
	bc = C
	goto g
C:
	be = 0
	dc = m.G1
	if dc == 2 {
		goto ax
	}
	aw = B
	ax = 4988
	T = d
	bf = be
ay:
	dl = m.G1
	if dl == 2 {
		goto az
	}
	bg = be
aA:
	ds = m.G1
	if ds == 0 {
		goto aB
	}
	ay = ax
	az = bf
aC:
	du = m.G1
	bh = 0
	if base.B2i32(du == bh)|base.B2i32(bg == bh) != 0 {
		goto aD
	}
	bi = T
aE:
	dx = m.G1
	if dx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dH = m.G1
	if dH == 1 {
		t = d
		u = B
		v = c
		w = 2
		goto a
	}
	V = bj
	goto D
ax:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(S)))
	di = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	aw = dh
	ax = di
	T = dj
	bf = dk
	goto ay
aG:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aA
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aw
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	bj = 0
	goto i
az:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bg = dr
	goto aA
aB:
	dt = m.G0
	D = dt - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ax
	ay = D + 8
	az = D
	goto aC
aD:
	aA = 0
	m.StepsLeft = b - 1
	dv = Fn9468(m, aw, 4478, aA, ay, aA)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aG
	}
	bi = dv
	goto aE
aF:
	m.G0 = az + 16
	bj = bi
	goto i
E:
	if d == 0 {
		W = V
		goto c
	}
	if d&3 != 0 {
		W = V
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g&31 != 26 {
		W = g
		goto c
	}
	if g&127002 == 53274 {
		W = g
		goto c
	}
	if c&268435456 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -131078
	e = d
	E = g
	F = c
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	e = d
	E = W
	F = c
	goto b
aH:
	*(*int32)(unsafe.Add(a, uint32(d))) = g | 131072
	e = d
	E = g
	F = c
	goto b
G:
	Y = 0
	dK = m.G1
	if dK == 2 {
		goto aI
	}
	aC = k
	Z = c
	aD = 1
	bk = Y
	bl = Y
	bm = Y
aJ:
	dV = m.G1
	if dV == 2 {
		goto aK
	}
	bn = Y
aL:
	d2 = m.G1
	if d2 == 0 {
		goto aM
	}
	aa = Z
	aF = aD
	aG = bk
	aH = bl
	aI = bm
aN:
	d6 = m.G1
	bq = 0
	if base.B2i32(d6 == bq)|base.B2i32(bn == bq) != 0 {
		goto aO
	}
	bs = aa
aP:
	d9 = m.G1
	if d9 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ej = m.G1
	if ej == 1 {
		t = aB
		u = X
		v = c
		w = 3
		goto a
	}
	ab = bt
	goto H
aI:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aC = dP
	Z = dQ
	aD = dR
	bk = dU
	bl = dS
	bm = dT
	goto aJ
aR:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = 0
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = aG
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 24
	bt = 0
	goto j
aK:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bn = d1
	goto aL
aM:
	d3 = m.G0
	aE = d3 - 16
	m.G0 = aE
	d4 = *(*int32)(unsafe.Add(a, _consts[130]))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+Z&524287*20+17))))
	m.StepsLeft = b - 1
	bo = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bo
	if aD != 0 {
		goto aS
	}
	bp = 53274
aT:
	aa = Z & -1610612737
	aF = bp
	aG = bo
	aH = aE
	aI = d5<<2 + 12
	goto aN
aS:
	bp = 53530
	goto aT
aO:
	br = 1
	m.StepsLeft = b - 1
	d7 = Fn5645(m, aG, aC, aF, aa, br, aI)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == br {
		goto aR
	}
	bs = d7
	goto aP
aQ:
	m.G0 = aH + 16
	bt = bs
	goto j
I:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X + 12
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	ac = l + 8
	goto J
K:
	m.StepsLeft = b - 1
	em = Fn9377(m, c, 4989, ac)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		t = ab
		u = ac
		v = c
		w = 4
		goto a
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = e
	if e == 0 {
		ad = e
		goto d
	}
	if e&3 != 0 {
		ad = e
		goto d
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn5653(m, k, e)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		t = e
		u = E
		v = F
		w = 5
		goto a
	}
	goto P
Q:
	m.G0 = l + 16
	m.StepsLeft = b
	return ad
}
func Fn11457(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aT, aU, aV, aW, aX, f, aY, aZ, a0, a1, a2, a3, a4, a5, c int32
	var aj, z, A, o, ak, j, g, a6, a7, a8, a9, ba, bb, bc, k, bd int32
	var be, W, p, B, bf, bg, al, am, F, X, q, bh, G, Y, Z, bi int32
	var an, bj, bk, H, bl, ao, bm, aa, bn, I, d, bo, ap, bp, bq, br int32
	var bs, bt, aq, bu, bv, J, ar, bw, bx, by, bz, bA, bB, bC, as, bD int32
	var bE, ab, bF, at, bG, bH, au, bI, bJ, bK, bL, bM, bN, bO, av, bP int32
	var bQ, bR, aw, ax, bS, l, bT, bU, K, bV, ay, az, n, aA, ac, r int32
	var bW, bX, L, bY, ad, bZ, b0, b1, b2, b3, C, b4, b5, b6, b7, b8 int32
	var ae, af, N, aB, aC, b9, ca, cb, cc, cd, ce, cf, aD, cg, ch, ag int32
	var aE, ci, cj, ck, ah, ai, cl, aF, cm, cn, aG, co, cp, cq, cr, cs int32
	var ct, cu, D, cv, cw, cx, aH, cy, h, cz, aI, cA, cB, O, E, cC int32
	var cD, cE, cF, cG, cH, aJ, P, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var cI, Q, R, S, T, U, V, cJ, cK, cL, s, t, u, v, w, x int32
	var y, cM, cN, cO, cP, cQ, cR, i, cS, cT, cU int32
	_ = cF
	e = 0
	aT = m.G1
	if aT == 2 {
		goto e
	}
	c = l0
	aj = e
	z = e
	A = e
	o = e
	ak = e
	j = e
	g = e
f:
	a6 = m.G1
	if a6 == 2 {
		goto g
	}
	k = e
h:
	bd = m.G1
	if bd == 0 {
		goto i
	}
	p = aj
	B = ak
j:
	bf = m.G1
	if bf == 0 {
		goto k
	}
	F = p
	X = z
	q = A
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	Z = X
n:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(k == an) != 0 {
		goto o
	}
p:
	bk = m.G1
	if bk == 0 {
		goto q
	}
	H = Z
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	I = F
	d = o
t:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	l = j
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	K = I
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	ay = K
	az = g
z:
	n = ay
	aA = H
	ac = q
	r = az
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = m.G1
	if bW == 0 {
		goto B
	}
	L = aA
C:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	h = L
E:
	cz = m.G1
	if cz == 0 {
		goto F
	}
	E = ac
G:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(k == 4) != 0 {
		goto J
	}
K:
	cH = m.G1
	if cH == 0 {
		goto L
	}
	aM = n
	aN = h
	aO = r
M:
	aP = aM
	aQ = aN
	aR = E
	aS = aO
N:
	cI = m.G1
	if cI == 0 {
		goto O
	}
	Q = aP
	R = aQ
	S = aR
	T = d
	U = l
	V = aS
b:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 5) != 0 {
		goto P
	}
Q:
	cL = m.G1
	if cL == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 32
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aY
	aj = a5
	z = a4
	A = aZ
	o = a0
	ak = a1
	j = a2
	g = a3
	goto f
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = y
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = x
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 32
	m.StepsLeft = b
	return 0
g:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	k = bc
	goto h
i:
	be = m.G0
	W = be - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = c
	p = base.B2i32(c == 0)
	B = W
	goto j
k:
	if p != 0 {
		Q = p
		R = z
		S = A
		T = o
		U = j
		V = g
		goto b
	}
	if c&3 != 0 {
		Q = p
		R = z
		S = A
		T = o
		U = j
		V = g
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&31 != 12 {
		Q = p
		R = z
		S = A
		T = o
		U = j
		V = g
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = al & -2
	F = am
	X = am
	q = al
	goto l
m:
	G = X
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 27876536 {
		H = G
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if Y != 0 {
		G = Y
		goto S
	}
	Z = Y
	goto n
o:
	m.StepsLeft = b - 1
	Fn5123(m, F, 27876536)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		s = F
		t = Z
		u = q
		v = o
		w = j
		x = g
		y = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = c + 20
	if q&1 == 0 {
		goto T
	}
	aa = ao
U:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	I = bn
	d = aa
	goto t
T:
	bm = *(*int32)(unsafe.Add(a, uint32(ao)))
	aa = bm
	goto U
u:
	ap = 0
	bp = m.G1
	if bp == 2 {
		goto V
	}
	J = I
	ar = ap
W:
	bw = m.G1
	if bw == 2 {
		goto X
	}
	as = ap
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
	ab = ar
aa:
	bF = m.G1
	at = 0
	if base.B2i32(bF == at)|base.B2i32(as == at) != 0 {
		goto ab
	}
	au = J
ac:
	bI = m.G1
	if bI == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ax = 1
	bS = m.G1
	if bS == ax {
		s = I
		t = H
		u = q
		v = d
		w = j
		x = g
		y = ax
		goto a
	}
	l = aw
	goto v
V:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	J = bu
	ar = bv
	goto W
ae:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(av))) = J
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ab
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	aw = 0
	goto c
X:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	as = bC
	goto Y
Z:
	bE = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = bE
	goto aa
ab:
	m.StepsLeft = b - 1
	bG = Fn4011(m, ab, J)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto ae
	}
	au = bG
	goto ac
ad:
	aw = au
	goto c
w:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	K = base.B2i32(bU <= 0)
	goto x
y:
	if K != 0 {
		aP = K
		aQ = H
		aR = q
		aS = g
		goto N
	}
	ay = d + 12
	az = 0
	goto z
B:
	bX = *(*int32)(unsafe.Add(a, _consts[131]))
	L = bX
	goto C
D:
	ad = 0
	bZ = m.G1
	if bZ == 2 {
		goto af
	}
	ae = L
	af = 8
	N = 27876472
	aB = ad
	aC = ad
ag:
	b9 = m.G1
	if b9 == 2 {
		goto ah
	}
	aD = ad
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
	ah = aB
	ai = aC
ak:
	cl = m.G1
	aF = 0
	if base.B2i32(cl == aF)|base.B2i32(aD == aF) != 0 {
		goto al
	}
	aG = N
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cy = m.G1
	if cy == 1 {
		s = n
		t = L
		u = ac
		v = d
		w = l
		x = r
		y = 2
		goto a
	}
	h = aH
	goto E
af:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(C)))
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ae = b4
	af = b5
	N = b6
	aB = b8
	aC = b7
	goto ag
ao:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ah
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 20
	aH = 0
	goto d
ah:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aD = cf
	goto ai
aj:
	ch = m.G0
	ag = ch - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	aE = Fn11158(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aE
	ci = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci+12)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj+328)))
	ah = ck
	ai = ag
	goto ak
al:
	m.StepsLeft = b - 1
	cm = Fn5660(m, ah, ae, af, N)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto ao
	}
	aG = cm
	goto am
an:
	m.G0 = ai + 16
	aH = aG
	goto d
F:
	aI = h + 20
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	if cA&1 == 0 {
		goto ap
	}
	O = aI
aq:
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	*(*int32)(unsafe.Add(a, uint32(O+4))) = c
	E = O
	goto G
ap:
	cB = *(*int32)(unsafe.Add(a, uint32(aI)))
	O = cB
	goto aq
H:
	m.StepsLeft = b - 1
	Fn5653(m, h, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		s = n
		t = h
		u = E
		v = d
		w = l
		x = r
		y = 3
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	cF = Fn4031(m, l, h)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		s = n
		t = h
		u = E
		v = d
		w = l
		x = r
		y = 4
		goto a
	}
	goto K
L:
	aJ = n + 12
	P = r + 1
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = base.B2i32(P < aK)
	if P < aK {
		n = aJ
		aA = aL
		ac = E
		r = P
		goto A
	}
	aM = aJ
	aN = aL
	aO = P
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	m.G0 = B + 16
	m.StepsLeft = b
	return l
P:
	m.StepsLeft = b - 1
	Fn5124(m, c, 25281058)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		s = Q
		t = R
		u = S
		v = T
		w = U
		x = V
		y = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12051(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aM, aN, aO, aP, aQ, k, aR, aS, aT, aU, aV, aW, b, ag, ah int32
	var ai, X, h, aX, aY, aZ, a0, a1, a2, a3, r, a4, aj, ak, d, A int32
	var f, a5, a6, B, l, a7, Y, al, a8, am, a9, e, C, ba, bb, s int32
	var D, g, bc, bd, be, bf, E, F, t, u, bg, an, bh, bi, bj, G int32
	var v, n, H, bk, i, I, w, x, y, bl, bm, J, K, bn, bo, ao int32
	var bp, L, bq, br, ap, aq, ar, N, O, P, Q, z, bs, as, at, au int32
	var av, aw, bt, Z, aa, ab, ac, ad, bu, ax, bv, bw, bx, by, bz, bA int32
	var bB, ay, bC, bD, bE, bF, bG, bH, bI, az, bJ, bK, o, ae, bL, aA int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, aB, bU, bV, bW, bX, bY, bZ, b0 int32
	var aC, aD, aE, aF, aG, b1, aH, b2, b3, b4, b5, b6, b7, b8, aI, b9 int32
	var ca, cb, cc, cd, ce, cf, aJ, cg, ch, p, af, ci, aK, cj, ck, cl int32
	var cm, cn, co, cp, cq, aL, cr, cs, ct, cu, cv, cw, cx, R, S, T int32
	var U, V, W, cy, cz, cA, cB, cC, cD, q, cE, cF, cG int32
	_, _ = bM, cj
	j = 0
	aM = m.G1
	if aM == 2 {
		goto d
	}
	b = l0
	ag = j
	ah = j
	ai = j
	X = j
	h = j
e:
	aX = m.G1
	if aX == 2 {
		goto f
	}
	r = j
g:
	a4 = m.G1
	if a4 == 0 {
		goto h
	}
	d = ag
	A = ah
	f = ai
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	B = A
	l = X
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	e = B
	C = l
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	E = d
	F = f
	t = C
	u = h
o:
	bg = m.G1
	an = 0
	if base.B2i32(bg == an)|base.B2i32(r == an) != 0 {
		goto p
	}
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	G = E
	v = F
	n = t
	H = u
s:
	bk = m.G1
	if bk == 0 {
		goto t
	}
	i = G
	I = e
	w = v
	x = n
	y = H
b:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	J = I
	K = w
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	L = i
x:
	bq = m.G1
	if bq != 0 {
		goto y
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+204)))
	ap = 1
	if uint32(L) <= uint32(ap) {
		goto z
	}
	aq = L
A:
	ar = br + aq
B:
	N = J
	O = K
	P = x
	Q = y
	z = ar
c:
	bs = m.G1
	if bs == 0 {
		goto C
	}
D:
	as = z
	at = N
	au = O
	av = P
	aw = Q
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	Z = as
	aa = at
	ab = au
	ac = av
	ad = aw
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	aC = Z
	aD = aa
	aE = ab
	aF = ac
	aG = ad
K:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(r == 3) != 0 {
		goto L
	}
M:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	m.StepsLeft = c
	return
d:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	aS = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = aR
	ag = aW
	ah = aS
	ai = aT
	X = aU
	h = aV
	goto e
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = W
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = V
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 24
	m.StepsLeft = c
	return
f:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	r = a3
	goto g
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b+176)))
	ak = *(*int32)(unsafe.Add(a, uint32(b+204)))
	d = ak
	A = base.B2i32(uint32(aj) <= uint32(ak))
	f = aj
	goto i
j:
	if A != 0 {
		as = d
		at = A
		au = f
		av = X
		aw = h
		goto E
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = 1
	l = a6 - 10
	goto k
l:
	switch l {
	case 0:
		am = B
	default:
		i = d
		I = B
		w = f
		x = l
		y = h
		goto b
	case 3:
		goto O
	}
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+212)))
	e = am
	C = a9
	goto m
O:
	Y = d + 1
	if uint32(f) <= uint32(Y) {
		i = d
		I = Y
		w = f
		x = l
		y = h
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	a8 = base.B2i32(al != 10)
	if al != 10 {
		i = d
		I = a8
		w = f
		x = l
		y = h
		goto b
	}
	am = 2
	goto P
n:
	if C != 0 {
		G = d
		v = f
		n = C
		H = h
		goto s
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+172)))
	s = e + (d - bb)
	D = b + 380
	g = *(*int32)(unsafe.Add(a, uint32(D)))
	if g != 0 {
		goto Q
	}
R:
	be = *(*int32)(unsafe.Add(a, uint32(b+384)))
	if uint32(g) < uint32(be) {
		goto S
	}
	E = b + 4
	F = g
	t = s
	u = D
	goto o
Q:
	bc = *(*int32)(unsafe.Add(a, uint32(b+388)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+g<<2-4)))
	if uint32(s) <= uint32(bd) {
		Z = d
		aa = e
		ab = g
		ac = s
		ad = D
		goto G
	}
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(b+380))) = g + 1
	bf = *(*int32)(unsafe.Add(a, uint32(b+388)))
	*(*int32)(unsafe.Add(a, uint32(bf+g<<2))) = s
	N = e
	O = g
	P = s
	Q = D
	z = d + e
	goto c
p:
	m.StepsLeft = c - 1
	Fn11725(m, E, u, t)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		R = E
		S = e
		T = F
		U = t
		V = u
		W = 0
		goto a
	}
	goto q
r:
	bj = *(*int32)(unsafe.Add(a, uint32(b+204)))
	N = e
	O = F
	P = t
	Q = u
	z = e + bj
	goto c
t:
	if uint32(v) < uint32(n) {
		aC = G
		aD = e
		aE = v
		aF = n
		aG = H
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b+212))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+208))) = n
	N = e
	O = v
	P = n
	Q = H
	z = G + e
	goto c
u:
	bm = *(*int32)(unsafe.Add(a, uint32(b+336)))
	J = bm
	K = w - i
	goto v
w:
	m.StepsLeft = c - 1
	bo = Fn11712(m, J, i, K)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bp = m.G1
	if bp == ao {
		R = i
		S = J
		T = K
		U = x
		V = y
		W = ao
		goto a
	}
	L = bo
	goto x
y:
	ar = L
	goto B
z:
	aq = ap
	goto A
C:
	*(*int32)(unsafe.Add(a, uint32(b+204))) = z
	goto D
F:
	m.StepsLeft = c
	return
H:
	ax = 0
	bv = m.G1
	if bv == 2 {
		goto T
	}
	ay = ax
U:
	bC = m.G1
	if bC == 2 {
		goto V
	}
	az = ax
W:
	bJ = m.G1
	if bJ == 0 {
		goto X
	}
	ae = ay
Y:
	bL = m.G1
	aA = 0
	if base.B2i32(bL == aA)|base.B2i32(az == aA) != 0 {
		goto Z
	}
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 1 {
		R = Z
		S = aa
		T = ab
		U = ac
		V = ad
		W = 2
		goto a
	}
	goto I
T:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ay = bB
	goto U
ad:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aB
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ae
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aB
	goto ac
V:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	az = bI
	goto W
X:
	bK = m.G0
	o = bK - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 35
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25283285
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25248464
	*(*int32)(unsafe.Add(a, uint32(o))) = 25303927
	ae = o
	goto Y
Z:
	m.StepsLeft = c - 1
	bM = Fn12694(m, 28479568, 25402852, ae)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn12547(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aH = 0
	b2 = m.G1
	if b2 == 2 {
		goto ae
	}
	aI = aH
af:
	b9 = m.G1
	if b9 == 2 {
		goto ag
	}
	aJ = aH
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	af = aI
aj:
	ci = m.G1
	aK = 0
	if base.B2i32(ci == aK)|base.B2i32(aJ == aK) != 0 {
		goto ak
	}
al:
	cl = m.G1
	if cl == 0 {
		goto am
	}
an:
	cw = m.G1
	if cw == 1 {
		R = aC
		S = aD
		T = aE
		U = aF
		V = aG
		W = 3
		goto a
	}
	goto M
ae:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aI = b8
	goto af
ao:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aL
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = af
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aL
	goto an
ag:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aJ = cf
	goto ah
ai:
	ch = m.G0
	p = ch - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 9156
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 25283581
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 25299469
	*(*int32)(unsafe.Add(a, uint32(p))) = 25283620
	af = p
	goto aj
ak:
	m.StepsLeft = c - 1
	cj = Fn12694(m, 28479568, 25402852, af)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ao
	}
	goto al
am:
	m.StepsLeft = c - 1
	Fn12547(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var h, aB, aC, aD, aE, aF, c, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, d, k, l, x, n, y, o, U, V, W, X, Y int32
	var z, aT, aU, aV, aW, aX, aY, aZ, A, a0, a1, f, Z, a2, aa, B int32
	var ab, C, D, E, F, a3, ac, a4, ad, ae, a5, a6, G, i, H, j int32
	var b, I, J, K, L, a7, a8, af, a9, p, q, r, s, ba, ag, bb int32
	var bc, bd, be, bf, t, bg, bh, bi, bj, u, N, O, P, bk, bl, bm int32
	var bn, bo, bp, bq, br, ah, ai, bs, bt, aj, bu, bv, bw, bx, by, bz int32
	var bA, v, bB, bC, bD, ak, bE, Q, bF, al, am, an, R, ao, ap, aq int32
	var bG, w, S, T, bH, bI, ar, bJ, as, bK, at, au, av, aw, ax, ay int32
	var az, aA, bL, bM, bN, bO, bP, bQ, e, bR, bS, bT int32
	var bU, bV, bW, bX, bY int64
	h = 0
	aB = m.G1
	if aB == 2 {
		goto c
	}
	d = l0
	k = l1
	l = l2
	x = l3
	n = l4
	y = l5
	o = l6
	U = h
	V = h
	W = h
	X = h
	Y = h
	z = h
d:
	aT = m.G1
	if aT == 2 {
		goto e
	}
	A = h
f:
	a0 = m.G1
	if a0 == 0 {
		goto g
	}
	G = k
	i = l
	H = n
	j = o
	b = U
	I = V
	J = W
	K = X
	L = Y
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	p = H
	q = J
	r = K
	s = z
j:
	ba = m.G1
	ag = 0
	if base.B2i32(ba == ag)|base.B2i32(A == ag) != 0 {
		goto k
	}
	Q = p
l:
	bF = m.G1
	if bF == 0 {
		goto m
	}
	am = d
n:
	an = am
	R = Q
	ao = q
	ap = r
	aq = s
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	w = an
	S = i
	T = j
q:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(A == 1) != 0 {
		goto r
	}
	as = w
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 52
	aF = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = aG
	k = aS
	l = aH
	x = aI
	n = aJ
	y = aK
	o = aL
	U = aM
	V = aN
	W = aO
	X = aP
	Y = aQ
	z = aR
	goto d
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aA
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = az
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 52
	m.StepsLeft = g
	return 0
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	A = aZ
	goto f
g:
	a1 = m.G0
	f = a1 + -64
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 0
	if k != 0 {
		goto u
	}
v:
	Z = d + 28
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = a2 + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	B = 8
	ab = *(*int32)(unsafe.Add(a, uint32(o+B)))
	C = 4
	D = *(*int32)(unsafe.Add(a, uint32(l+C)))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = ab - D
	E = *(*int32)(unsafe.Add(a, uint32(d+172)))
	F = D - E
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = F
	a3 = *(*int32)(unsafe.Add(a, uint32(l+B)))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = a3 - D
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(o+C)))
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ab - ac
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = ac - E
	a4 = *(*int32)(unsafe.Add(a, uint32(n+B)))
	ad = *(*int32)(unsafe.Add(a, uint32(n+C)))
	ae = d + 32
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	G = a6
	i = a4
	H = base.B2i32(ad != a5)
	j = ad
	b = f
	I = ae
	J = E
	K = F
	L = aa
	goto h
u:
	bU = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = bU
	goto v
i:
	if H != 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	if a8 == i {
		af = d + 40
		a9 = *(*int32)(unsafe.Add(a, uint32(af)))
		an = af
		R = a9
		ao = J
		ap = K
		aq = z
		goto o
	}
w:
	p = d + 4
	q = d + 40
	r = d + 364
	s = i - j
	goto j
k:
	bb = m.G1
	if bb == 2 {
		goto x
	}
	u = p
	N = r
	O = j
	P = s
y:
	bk = m.G1
	bl = m.G1
	if bl == 2 {
		goto z
	}
	ah = 0
A:
	if base.B2i32(bk == 0)|base.B2i32(ah == 0) != 0 {
		goto B
	}
	aj = u
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bE = m.G1
	if bE == 1 {
		at = d
		au = i
		av = p
		aw = j
		ax = q
		ay = r
		az = s
		aA = 0
		goto a
	}
	Q = ak
	goto l
x:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bg
	N = bh
	O = bi
	P = bj
	goto y
E:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	ak = 0
	goto b
z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ah = br
	goto A
B:
	ai = 0
	m.StepsLeft = g - 1
	bs = Fn11684(m, u, N, O, P, ai)
	a = m.M
	g = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto E
	}
	aj = bs
	goto C
D:
	ak = aj
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	al = d + 36
	*(*int32)(unsafe.Add(a, uint32(al))) = i
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	am = al
	goto n
p:
	bV = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = bY
	w = b + 24
	S = b + 16
	T = b + 8
	goto q
r:
	m.StepsLeft = g - 1
	bI = Fn11839(m, G, L, 0, w, S, T, x, y, b, R)
	a = m.M
	g = m.StepsLeft
	ar = 1
	bJ = m.G1
	if bJ == ar {
		at = w
		au = S
		av = R
		aw = T
		ax = ao
		ay = ap
		az = aq
		aA = ar
		goto a
	}
	as = bI
	goto s
t:
	m.G0 = b - -64
	m.StepsLeft = g
	return as
}
func Fn12242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, an, ao, ap, aq, ar, d, as, at, au, av, aw, ax, ay, az, aA int32
	var aB, f, L, N, z, v, T, U, V, W, X, aC, aD, aE, aF, aG int32
	var aH, aI, j, aJ, aK, g, Y, O, aL, A, aM, B, aN, Z, aO, aa int32
	var c, h, C, i, w, aP, ab, aQ, aR, D, aS, ac, aT, aU, aV, aW int32
	var aX, E, x, l, n, aY, aZ, a0, F, a1, a2, a3, G, H, a4, a5 int32
	var a6, P, I, ad, J, y, ae, Q, af, a7, ag, ah, K, ai, R, S int32
	var aj, ak, a8, a9, ba, bb, bc, o, p, q, r, s, t, u, bd, be int32
	var bf, bg, bh, bi, e, bj, bk, bl int32
	var bm, al, am, bn int64
	k = 0
	an = m.G1
	if an == 2 {
		goto b
	}
	f = l0
	L = l1
	N = l2
	z = l3
	v = l4
	T = k
	U = k
	V = k
	W = k
	X = k
c:
	aC = m.G1
	if aC == 2 {
		goto d
	}
	j = k
e:
	aJ = m.G1
	if aJ == 0 {
		goto f
	}
	c = T
	h = U
	C = V
	i = W
	w = X
g:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(j == ab) != 0 {
		goto h
	}
i:
	aR = m.G1
	if aR != 0 {
		goto j
	}
	D = c + 16
k:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto l
	}
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	E = f
	x = D
	l = v
	n = w
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 2) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 != 0 {
		goto r
	}
	F = c + 16
s:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 3) != 0 {
		goto t
	}
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	G = F
	H = x
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(j == 4) != 0 {
		goto x
	}
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	R = G
	S = H
	aj = h
	ak = i
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(j == 5) != 0 {
		goto B
	}
C:
	ba = m.G1
	if ba == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
b:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 40
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+24))
	az = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	f = as
	L = at
	N = au
	z = av
	v = aw
	T = ax
	U = ay
	V = aB
	W = az
	X = aA
	goto c
a:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = u
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = C
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 40
	m.StepsLeft = b
	return
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	j = aI
	goto e
f:
	aK = m.G0
	g = aK - 32
	m.G0 = g
	Y = 16
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f+Y))))
	if O&Y != 0 {
		goto F
	}
	A = 0
G:
	if O&4 != 0 {
		goto H
	}
	B = A
I:
	if O&8 != 0 {
		goto J
	}
	Z = B
K:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	c = g
	h = Z
	C = aO
	i = aa
	w = g + 16
	goto g
F:
	aL = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+29)) = uint8(aL)
	A = 1
	goto G
H:
	aM = 105
	*(*uint8)(unsafe.Add(a, uint32(A+(g+29)))) = uint8(aM)
	B = A + 1
	goto I
J:
	aN = 120
	*(*uint8)(unsafe.Add(a, uint32(B+(g+29)))) = uint8(aN)
	Z = B + 1
	goto K
h:
	m.StepsLeft = b - 1
	Fn11642(m, w, z, v)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		o = f
		p = z
		q = v
		r = h
		s = i
		t = w
		u = 0
		goto a
	}
	goto i
j:
	D = z
	goto k
l:
	m.StepsLeft = b - 1
	Fn11642(m, D, 25343887, 3)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		o = f
		p = D
		q = v
		r = h
		s = i
		t = w
		u = ac
		goto a
	}
	goto m
n:
	aV = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aX = *(*int32)(unsafe.Add(a, uint32(f+8)))
	E = aX
	x = c + 16
	l = aV
	n = aW
	goto o
p:
	m.StepsLeft = b - 1
	Fn12245(m, x, l, n, E)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = E
		p = x
		q = l
		r = h
		s = i
		t = n
		u = 2
		goto a
	}
	goto q
r:
	F = E
	goto s
t:
	m.StepsLeft = b - 1
	Fn11650(m, F, 47)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		o = F
		p = x
		q = l
		r = h
		s = i
		t = n
		u = 3
		goto a
	}
	goto u
v:
	G = c + 16
	H = c + 29
	goto w
x:
	m.StepsLeft = b - 1
	Fn11642(m, G, H, h)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		o = G
		p = H
		q = l
		r = h
		s = i
		t = n
		u = 4
		goto a
	}
	goto y
z:
	P = *(*int32)(unsafe.Add(a, uint32(c+24)))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I != 0 {
		goto L
	}
	K = i
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	if K != 0 {
		goto N
	}
	ai = I
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	bn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = bn
	R = C + 4
	S = C + 276
	aj = I
	ak = K
	goto A
L:
	ad = 0
	J = P
	y = I
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(y) < 8 {
		goto Q
	}
	ae = 8
	bm = *(*int64)(unsafe.Add(a, uint32(J)))
	al = bm ^ base.I64_extend_i32_u(ad)*72340172838076673
	am = -9187201950435737472
	if (72340172838076672-al|al)&am == am {
		J = J + ae
		y = y - ae
		goto P
	}
R:
	Q = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = Q + J
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 == ad {
		ah = af
		goto T
	}
	ag = Q + 1
	if y != ag {
		Q = ag
		goto S
	}
U:
	ah = 0
T:
	K = ah
	goto M
Q:
	if y == 0 {
		goto U
	}
	goto R
N:
	ai = K - P
	goto O
B:
	m.StepsLeft = b - 1
	Fn11702(m, R, S, L, N, 253, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		o = R
		p = S
		q = l
		r = aj
		s = ak
		t = n
		u = 5
		goto a
	}
	goto C
D:
	bb = *(*int32)(unsafe.Add(a, uint32(c+24)))
	bc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	m.StepsLeft = b - 1
	Fn5847(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	m.G0 = c + 32
	goto E
}
func Fn12317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aP, aQ, aR, aS, aT, e, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var f, p, C, O, c, h, af, ag, D, a3, a4, a5, a6, a7, a8, a9 int32
	var E, ba, bb, ah, ai, bc, aj, q, w, bd, i, ak, be, al, P, am int32
	var an, ao, bf, r, bg, bh, l, j, Q, ap, x, k, y, bi, aq, bj int32
	var ar, bk, bl, F, bm, as, bn, at, au, av, bo, aw, ax, ay, G, H int32
	var z, bp, bq, I, br, bs, az, bt, R, bu, aA, aB, aC, S, T, s int32
	var n, bv, aD, aE, d, aF, J, bw, aG, U, o, bx, V, by, bz, bA int32
	var K, bB, bC, aH, bD, aI, bE, aJ, L, bF, N, bG, W, bH, t, X int32
	var bI, aK, aL, aM, u, A, aN, bJ, aO, v, bK, Y, Z, aa, ab, ac int32
	var ad, ae, bL, bM, bN, bO, bP, bQ, g, bR, bS, bT int32
	B = 0
	aP = m.G1
	if aP == 2 {
		goto l
	}
	f = l0
	p = l1
	C = l2
	O = l3
	c = l4
	h = l5
	af = B
	ag = B
	D = B
m:
	a3 = m.G1
	if a3 == 2 {
		goto n
	}
	E = B
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	aj = O
	q = af
	w = ag
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	x = C
	k = aj
	y = c
s:
	bi = m.G1
	if y != 0 {
		goto t
	}
	aq = 1
u:
	if aq != 0 {
		goto v
	}
	as = h
w:
	bn = m.G1
	if bn == 0 {
		goto x
	}
	aw = k
	ax = y
	ay = as
y:
	G = aw
	H = ax
	z = ay
h:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	I = x
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(E == 1) != 0 {
		goto B
	}
	R = I
C:
	bu = m.G1
	if bu == 0 {
		goto D
	}
	S = f
	T = R
	s = H
	n = D
E:
	bv = m.G1
	if S != 0 {
		goto F
	}
	aD = 1
G:
	if aD == 0 {
		u = T
		A = n
		goto d
	}
	aE = S
	d = T
	aF = G
	J = z
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto I
	}
	U = aE
	o = aF
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	V = U
L:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(E == 2) != 0 {
		goto M
	}
	K = J
N:
	bB = m.G1
	if bB == 0 {
		goto O
	}
	aH = K
P:
	bD = m.G1
	if bD == 0 {
		goto Q
	}
	aJ = aH
R:
	L = aJ
i:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	W = d
T:
	bH = m.G1
	if bH == 0 {
		u = W
		A = n
		goto d
	}
	t = W
	X = o
j:
	bI = m.G1
	if bI == 0 {
		goto U
	}
	aL = t
	aM = n
V:
	u = aL
	A = aM
d:
	if u == s {
		goto W
	}
	aN = 0
X:
	bJ = m.G1
	if bJ != 0 {
		goto Y
	}
	aO = aN
Z:
	v = aO
c:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aU
	p = a2
	C = aV
	O = aW
	c = aX
	h = aY
	af = aZ
	ag = a0
	D = a1
	goto m
f:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ae
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ad
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
	m.StepsLeft = b
	return 0
n:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	E = a9
	goto o
p:
	bb = m.G0
	ah = bb - 16
	m.G0 = ah
	ai = C + O
	m.StepsLeft = b - 1
	bc = Fn11716(m, C, ai)
	a = m.M
	b = m.StepsLeft
	aj = ai
	q = bc
	w = ah
	goto q
r:
	if q == 0 {
		goto ab
	}
	i = 0
	ak = 4
	if c == i {
		l = ak
		goto b
	}
	if h == 3 {
		goto ac
	}
	if uint32(h) < 5 {
		j = i
		goto a
	}
	an = 4
	ao = h - an
	m.StepsLeft = b - 1
	bf = Fn11667(m, c+an, ao)
	a = m.M
	b = m.StepsLeft
	if bf != ao {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 775106098 {
		goto ad
	}
	if r == 775106099 {
		goto ae
	}
	if r == 775237171 {
		goto e
	}
	if r != 775171635 {
		goto g
	}
af:
	l = 2
b:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = l
	j = 1
a:
	if j == 0 {
		v = -2
		goto c
	}
	Q = 0
	if p == Q {
		v = Q
		goto c
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	x = Q
	k = ap
	y = base.B2i32(0 <= ap)
	goto s
ab:
	v = -1
	goto c
e:
	l = 3
	goto b
k:
	l = 4
	goto b
g:
	if h != 6 {
		j = i
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg != 1702125932 {
		j = i
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c+2)))
	if bh != 1953719668 {
		j = i
		goto a
	}
	goto k
ac:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch be - 11827 {
	case 0:
		goto ag
	case 1:
	default:
		j = i
		goto a
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(c+1))))
	if am == 12590 {
		l = ak
		goto b
	}
	if am != 12334 {
		j = i
		goto a
	}
	goto e
ag:
	al = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+al))))
	if P == 13102 {
		l = al
		goto b
	}
	if P == 13614 {
		goto e
	}
	if P == 13358 {
		goto af
	}
	j = i
	goto a
ad:
	if r == 774909492 {
		goto e
	}
	if r == 774975028 {
		goto k
	}
	goto g
ae:
	l = 1
	goto b
t:
	aq = bi
	goto u
v:
	bj = m.G1
	ar = 0
	if base.B2i32(bj == ar)|base.B2i32(E == ar) != 0 {
		goto ah
	}
	F = h
ai:
	bm = m.G1
	if bm == 0 {
		goto aj
	}
	as = F
	goto w
ah:
	m.StepsLeft = b - 1
	bk = Fn11712(m, q, f, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		Y = f
		Z = x
		aa = k
		ab = y
		ac = h
		ad = D
		ae = 0
		goto f
	}
	F = bk
	goto ai
aj:
	if F != 0 {
		G = k
		H = y
		z = F
		goto h
	}
	v = x
	goto c
x:
	at = 1
	au = base.B2i32(k == 95)
	if k == 95 {
		G = k
		H = au
		z = at
		goto h
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))))
	bo = base.B2i32(av&1 == 0)
	if av&1 == 0 {
		v = x
		goto c
	}
	aw = bo
	ax = au
	ay = at
	goto y
z:
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	I = bq
	goto A
B:
	m.StepsLeft = b - 1
	bs = Fn11715(m, q, f, p, I)
	a = m.M
	b = m.StepsLeft
	az = 1
	bt = m.G1
	if bt == az {
		Y = f
		Z = I
		aa = G
		ab = H
		ac = z
		ad = D
		ae = az
		goto f
	}
	R = bs
	goto C
D:
	if R != 0 {
		goto ak
	}
	aA = 1
al:
	aB = f + z
	aC = f + p
	S = base.B2i32(uint32(aC) <= uint32(aB))
	T = aB
	s = aC
	n = aA
	goto E
ak:
	aA = 2
	goto al
F:
	aD = bv
	goto G
I:
	aG = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	U = base.B2i32(0 <= aG)
	o = aG
	goto J
K:
	if U != 0 {
		aH = J
		goto P
	}
	V = s - d
	goto L
M:
	m.StepsLeft = b - 1
	bz = Fn11712(m, q, d, V)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		Y = V
		Z = d
		aa = o
		ab = s
		ac = J
		ad = n
		ae = 2
		goto f
	}
	K = bz
	goto N
O:
	if K != 0 {
		L = K
		goto i
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	t = d
	X = bC
	goto j
Q:
	aI = 1
	if o == 95 {
		L = aI
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[132]))))
	if bE&2 == 0 {
		t = d
		X = o
		goto j
	}
	aJ = aI
	goto R
S:
	N = d + L
	bG = base.B2i32(uint32(N) < uint32(s))
	if uint32(N) < uint32(s) {
		aE = bG
		d = N
		aF = o
		J = L
		goto H
	}
	W = N
	goto T
U:
	aK = X & 255
	switch aK - 61 {
	case 0, 2:
		goto am
	case 1:
		u = t
		A = n
		goto d
	default:
	}
	if aK != 33 {
		u = t
		A = n
		goto d
	}
am:
	aL = t + 1
	aM = 3
	goto V
W:
	aN = A
	goto X
Y:
	aO = u
	goto Z
aa:
	m.G0 = w + 16
	m.StepsLeft = b
	return v
}
func Fn12352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, h, e, v, n, O, P, ad, ae, w, af, Q, x, aV int32
	var aW, aX, aY, aZ, a0, a1, l, a2, a3, ag, ah, y, i, z, a4, R int32
	var a5, S, T, A, j, a6, ai, B, C, k, aj, a7, ak, al, a8, a9 int32
	var U, ba, bb, am, bc, D, bd, an, be, bf, E, ao, ap, aq, ar, as int32
	var F, G, bg, at, au, f, H, bh, av, bi, bj, bk, I, bl, bm, aw int32
	var J, bn, ax, bo, bp, bq, br, V, K, L, bs, bt, ay, W, bu, N int32
	var az, aA, aB, X, Y, Z, aa, ab, ac, bv, bw, aC, aD, bx, by, bz int32
	var bA, bB, bC, bD, o, p, q, r, s, t, u, bE, bF, bG, bH, bI int32
	var bJ, d, bK, bL, bM int32
	var bN int64
	_, _ = by, bB
	g = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	h = l0
	e = l1
	v = l2
	n = l3
	O = l4
	P = g
	ad = g
	ae = g
	w = g
	af = g
	Q = g
	x = g
d:
	aV = m.G1
	if aV == 2 {
		goto e
	}
	l = g
f:
	a2 = m.G1
	if a2 == 0 {
		goto g
	}
	y = ad
	i = ae
	z = af
h:
	a4 = m.G1
	if a4 == 0 {
		goto i
	}
	T = P
	A = y
	j = Q
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	ai = T
	B = w
	C = x
l:
	k = ai
	aj = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	D = aj
o:
	bd = m.G1
	an = 0
	if base.B2i32(bd == an)|base.B2i32(l == an) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	ap = k
	aq = D
s:
	ar = ap
	as = aq
	F = B
	G = C
t:
	bg = m.G1
	if bg != 0 {
		goto u
	}
	at = 0
v:
	au = e
	f = at
	H = as
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if bh == 0 {
		goto x
	}
	I = au
y:
	bl = m.G1
	if bl == 0 {
		goto z
	}
	J = I
A:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
C:
	bp = m.G1
	if bp == 0 {
		goto D
	}
	K = J
	L = H
E:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
G:
	ay = K
	W = L
H:
	bu = m.G1
	if bu == 0 {
		goto I
	}
	aA = ay
	aB = f
J:
	X = aA
	Y = aB
	Z = W
	aa = F
	ab = j
	ac = G
K:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto L
	}
	aC = base.B2i32(O == 0)
M:
	if aC != 0 {
		goto N
	}
	aD = 1
O:
	if aD != 0 {
		goto P
	}
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 48
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aJ
	e = aU
	v = aK
	n = aL
	O = aM
	P = aO
	ad = aN
	ae = aP
	w = aQ
	af = aR
	Q = aS
	x = aT
	goto d
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = u
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = t
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 48
	m.StepsLeft = b
	return
e:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	l = a1
	goto f
g:
	a3 = m.G0
	ag = a3 - 16
	m.G0 = ag
	ah = *(*int32)(unsafe.Add(a, uint32(h+240)))
	y = base.B2i32(ah == 0)
	i = ag
	z = ah
	goto h
i:
	if y != 0 {
		X = e
		Y = P
		Z = y
		aa = w
		ab = Q
		ac = x
		goto K
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R&8192 != 0 {
		goto T
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	S = a5
U:
	T = R
	A = base.B2i32(S <= 0)
	j = S
	goto j
T:
	S = int32(uint32(R)>>15) & 127
	goto U
k:
	if A != 0 {
		ar = T
		as = A
		F = w
		G = x
		goto t
	}
	ai = 0
	B = e + 12
	C = e + 20
	goto l
n:
	ak = -1
	al = *(*int32)(unsafe.Add(a, uint32(h+232)))
	if al == 0 {
		U = ak
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h+216)))
	if uint32(a8) <= uint32(k) {
		U = ak
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(al+k<<2)))
	U = a9
b:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ba&32 != 0 {
		goto V
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	am = bb
W:
	bc = *(*int32)(unsafe.Add(a, uint32(am+U<<2)))
	D = bc
	goto o
V:
	am = B
	goto W
p:
	m.StepsLeft = b - 1
	Fn4028(m, v, k, D)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		o = e
		p = k
		q = D
		r = B
		s = j
		t = C
		u = 0
		goto a
	}
	goto q
r:
	E = k + 1
	ao = base.B2i32(j != E)
	if j != E {
		k = E
		aj = ao
		goto m
	}
	ap = E
	aq = ao
	goto s
u:
	at = ar
	goto v
x:
	av = i + 8
	bi = *(*int32)(unsafe.Add(a, uint32(h+240)))
	if uint32(bi) <= uint32(f) {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+236)))
	bN = *(*int64)(unsafe.Add(a, uint32(bj+f<<3)))
	*(*int64)(unsafe.Add(a, uint32(av))) = bN
Y:
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = base.B2i32(bk == 0)
	goto y
X:
	*(*int64)(unsafe.Add(a, uint32(av))) = 0
	goto Y
z:
	if I != 0 {
		ay = I
		W = H
		goto H
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = 1
	J = bm<<(uint(aw)%32) | aw
	goto A
B:
	m.StepsLeft = b - 1
	Fn4028(m, n, f, J)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bo = m.G1
	if bo == ax {
		o = J
		p = f
		q = H
		r = F
		s = j
		t = G
		u = ax
		goto a
	}
	goto C
D:
	bq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = 1
	K = f + V
	L = (bq+br)<<(uint(V)%32) | V
	goto E
F:
	m.StepsLeft = b - 1
	Fn4028(m, n, K, L)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		o = K
		p = f
		q = L
		r = F
		s = j
		t = G
		u = 2
		goto a
	}
	goto G
I:
	N = f + 1
	az = base.B2i32(z != N)
	if z != N {
		au = az
		f = N
		H = W
		goto w
	}
	aA = az
	aB = N
	goto J
L:
	aC = h
	goto M
N:
	aD = bv
	goto O
P:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 3) != 0 {
		goto Z
	}
aa:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(l == 4) != 0 {
		goto ab
	}
ac:
	goto Q
Z:
	m.StepsLeft = b - 1
	by = Fn7663(m, v)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		t = ac
		u = 3
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	bB = Fn7663(m, n)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		o = X
		p = Y
		q = Z
		r = aa
		s = ab
		t = ac
		u = 4
		goto a
	}
	goto ac
R:
	m.G0 = i + 16
	goto S
}
func Fn12555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, D, E, d int32
	var F, R, S, aK, aL, aM, aN, aO, aP, aQ, T, aR, aS, U, b, aT int32
	var G, l, V, W, X, aU, h, Y, aV, q, H, I, k, aW, Z, aa int32
	var aX, i, ab, aY, ac, aZ, a0, a1, v, w, r, J, K, a2, ad, a3 int32
	var a4, x, a5, e, f, a6, ae, af, a7, a8, a9, ba, bb, bc, bd, j int32
	var be, bf, bg int32
	var ag, bh, bi, ah, ai, aj, y, s, n, ak, bj, al, bk, bl, am, an int64
	var L, ao, ap, aq, ar, as, t, o, p, at, bm, au, bn, bo, av, aw int64
	var z, N, ax, ay, O, A, B, C, P, Q int64
	u = 0
	ag = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	D = l0
	E = l1
	d = l2
	F = u
	R = u
	ah = ag
	S = u
	ai = ag
i:
	aK = m.G1
	if aK == 2 {
		goto j
	}
	T = u
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	b = R
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	r = d
	J = F
	P = ah
	K = S
	Q = ai
o:
	a2 = m.G1
	ad = 0
	if base.B2i32(a2 == ad)|base.B2i32(T == ad) != 0 {
		goto p
	}
	x = J
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	e = r
	f = x
a:
	a6 = m.G1
	if a6 != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = f
	ae = -1
t:
	af = ae
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 40
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int64)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bi = *(*int64)(unsafe.Add(a, uint32(g)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+36))
	D = aE
	E = aF
	d = aG
	F = aJ
	R = aH
	ah = bh
	S = aI
	ai = bi
	goto i
w:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = J
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 40
	m.StepsLeft = c
	return 0
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	T = aQ
	goto k
l:
	aS = m.G0
	U = aS + -64
	m.G0 = U
	b = U
	goto m
n:
	if d == 0 {
		goto x
	}
	y = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch G + 2 {
	case 0:
		t = y
		q = 0
		goto c
	case 1:
		goto y
	default:
	}
	l = 28
	if 999999999 < uint32(G) {
		e = d
		f = l
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	if s < 0 {
		e = d
		f = l
		goto a
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	W = b + 32
	n = 0
	ak = 1000000000
	X = b + 60
	aU = m.G0
	h = aU - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	if s|int64(-9223372036854775807-1) == n {
		goto d
	}
	if uint64(s) < 2 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn12782(m, h+16, -1, 9223372036854775807, ak, n)
	a = m.M
	c = m.StepsLeft
	bj = *(*int64)(unsafe.Add(a, uint32(h)+16))
	al = *(*int64)(unsafe.Add(a, uint32(h)+24))
	if al == n {
		goto z
	}
	Y = base.B2i32(uint64(al) < uint64(n))
A:
	if Y != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	Fn12780(m, h, ak, n, s, n)
	a = m.M
	c = m.StepsLeft
	bk = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(W))) = bl
	m.G0 = h + 48
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	am = 0
	an = *(*int64)(unsafe.Add(a, uint32(b)+40))
	L = am - an&1
	if aV|base.B2i32(L^an != am) != 0 {
		e = d
		f = l
		goto a
	}
	if L < 0 {
		e = d
		f = l
		goto a
	}
	ao = 0
	ap = *(*int64)(unsafe.Add(a, uint32(b)+32))
	aq = ap + base.I64_extend_i32_u(G)
	ar = base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(ap))) + L
	as = ao - ar&1
	if ar^as != ao {
		e = d
		f = l
		goto a
	}
	if as < 0 {
		e = d
		f = l
		goto a
	}
	t = aq
	q = 1
c:
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	I = H + 2
	switch I {
	case 0:
		v = I
		B = t
		w = q
		C = y
		goto b
	case 1:
		goto B
	default:
	}
	k = 28
	if 999999999 < uint32(H) {
		e = d
		f = k
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(d)+16))
	aW = base.B2i32(o < 0)
	if o < 0 {
		e = aW
		f = k
		goto a
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	p = 0
	at = 1000000000
	aa = b + 28
	aX = m.G0
	i = aX - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	if o|int64(-9223372036854775807-1) == p {
		goto f
	}
	if uint64(o) < 2 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn12782(m, i+16, -1, 9223372036854775807, at, p)
	a = m.M
	c = m.StepsLeft
	bm = *(*int64)(unsafe.Add(a, uint32(i)+16))
	au = *(*int64)(unsafe.Add(a, uint32(i)+24))
	if au == p {
		goto C
	}
	ab = base.B2i32(uint64(au) < uint64(p))
D:
	if ab != 0 {
		goto f
	}
g:
	m.StepsLeft = c - 1
	Fn12780(m, i, at, p, o, p)
	a = m.M
	c = m.StepsLeft
	bn = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	m.G0 = i + 48
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	av = 0
	aw = *(*int64)(unsafe.Add(a, uint32(b)+8))
	z = av - aw&1
	ac = base.B2i32(aY != 0) | base.B2i32(z^aw != av)
	if ac != 0 {
		e = ac
		f = k
		goto a
	}
	aZ = base.B2i32(z < 0)
	if z < 0 {
		e = aZ
		f = k
		goto a
	}
	N = 0
	ax = *(*int64)(unsafe.Add(a, uint32(b)))
	ay = ax + base.I64_extend_i32_u(H)
	O = base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(ax))) + z
	A = N - O&1
	a0 = base.B2i32(O^A != N)
	if O^A != N {
		e = a0
		f = k
		goto a
	}
	a1 = base.B2i32(A < 0)
	if A < 0 {
		e = a1
		f = k
		goto a
	}
	v = k
	B = t
	w = q | 4
	C = ay
b:
	r = (l3 ^ -1) & 1
	J = v
	P = B
	K = w
	Q = C
	goto o
x:
	aj = 0
	v = F
	B = aj
	w = 10
	C = aj
	goto b
y:
	t = y
	q = 2
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(X))) = 1
	goto e
z:
	Y = base.B2i32(uint64(bj) < uint64(s))
	goto A
B:
	v = I
	B = t
	w = q | 8
	C = y
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 1
	goto g
C:
	ab = base.B2i32(uint64(bm) < uint64(o))
	goto D
p:
	m.StepsLeft = c - 1
	a3 = Fn12535(m, D, r, E, P, Q, K)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		goto w
	}
	x = a3
	goto q
r:
	if x != 0 {
		e = r
		f = x
		goto a
	}
	af = 0
	goto u
s:
	ae = e
	goto t
v:
	m.G0 = b - -64
	m.StepsLeft = c
	return af
}
