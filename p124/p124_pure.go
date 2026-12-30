package p124

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p114"
	"math"
	"unsafe"
)

func Fn237(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Q, R, S, T, U, i, V, W, X, Y, d, y, z, p, Z int32
	var aa, ab, ac, ad, ae, af, q, ag, ah, A, ai, j, e, aj, B, r int32
	var ak, al, c, am, s, an, ao, C, f, k, ap, D, t, aq, E, l int32
	var ar, F, g, n, as, G, u, at, H, v, I, w, x, au, J, av int32
	var aw, K, ax, L, N, O, P, ay, az, aA, aB, aC, aD, o, aE, aF int32
	var aG int32
	h = 0
	Q = m.G1
	if Q == 2 {
		goto g
	}
	d = l0
	y = h
	z = h
	p = h
h:
	Z = m.G1
	if Z == 2 {
		goto i
	}
	q = h
j:
	ag = m.G1
	if ag == 0 {
		goto k
	}
	j = y
	e = z
l:
	aj = m.G1
	B = 0
	if base.B2i32(aj == B)|base.B2i32(q == B) != 0 {
		goto m
	}
	c = j
n:
	am = m.G1
	if am != 0 {
		goto o
	}
	s = base.B2i32(c == 0)
p:
	an = m.G1
	if an == 0 {
		goto q
	}
	I = d
	w = c
	x = s
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(q == 1) != 0 {
		goto s
	}
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	K = w
v:
	ax = m.G1
	if ax == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = V
	y = Y
	z = W
	p = X
	goto h
c:
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(az))) = P
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC + 4
	aD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 16
	m.StepsLeft = b
	return 0
i:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	q = af
	goto j
k:
	ah = m.G0
	A = ah - 32
	m.G0 = A
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ai
	e = A
	goto l
m:
	r = 0
	m.StepsLeft = b - 1
	ak = Fn10834(m, d, j, r, r)
	a = m.M
	b = m.StepsLeft
	al = m.G1
	if al == 1 {
		L = d
		N = j
		O = p
		P = r
		goto c
	}
	c = ak
	goto n
o:
	s = p
	goto p
q:
	if s != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao&31 == 5 {
		K = c
		goto v
	}
d:
	if d == 0 {
		goto e
	}
	if d&3 != 0 {
		goto e
	}
	f = d + 4
a:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 0 {
		goto x
	}
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ap&8220 != 0 {
		goto y
	}
	E = k
z:
	l = E
A:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	g = c + 4
b:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if n == 0 {
		goto B
	}
	as = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if as&8220 != 0 {
		goto C
	}
	H = n
D:
	v = H
E:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = v
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 25200090
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25250441
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	I = l
	w = v
	x = ar
	goto r
e:
	switch d {
	case 0:
		f = 28506244
		goto a
	default:
	case 2:
		goto F
	case 6:
		goto G
	}
	if d&1 != 0 {
		goto H
	}
	C = 28507740
I:
	f = C
	goto a
G:
	f = 28506240
	goto a
F:
	f = 28506236
	goto a
H:
	C = 28506172
	goto I
x:
	l = 0
	goto A
y:
	D = k
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(D+20)))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if aq&8220 != 0 {
		D = t
		goto J
	}
	E = t
	goto z
f:
	switch c {
	case 0:
		g = 28506244
		goto b
	default:
	case 2:
		goto K
	case 6:
		goto L
	}
	if c&1 != 0 {
		goto M
	}
	F = 28507740
N:
	g = F
	goto b
L:
	g = 28506240
	goto b
K:
	g = 28506236
	goto b
M:
	F = 28506172
	goto N
B:
	v = 0
	goto E
C:
	G = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(G+20)))
	at = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if at&8220 != 0 {
		G = u
		goto O
	}
	H = u
	goto D
s:
	m.StepsLeft = b - 1
	Fn5036(m, x, 25366381, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	av = m.G1
	if av == J {
		L = I
		N = w
		O = x
		P = J
		goto c
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = e + 32
	m.StepsLeft = b
	return K
}
func Fn265(m *base.Module, l0 int32) int32 {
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
	e = Fn12690(m, 16384)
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
	d = Fn12690(m, 32770)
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
	f = Fn12690(m, 64)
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
	g = Fn12690(m, 896)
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
	q = Fn12690(m, 64)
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
	r = Fn12690(m, 128)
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25254915
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25298794
	*(*int32)(unsafe.Add(a, uint32(h))) = 25215004
	x = h
	goto z
A:
	m.StepsLeft = c - 1
	aI = Fn12631(m, 28475104, 25402088, x)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		goto E
	}
	goto B
C:
	m.StepsLeft = c - 1
	Fn12484(m)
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
	Fn12693(m, t)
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
	Fn12693(m, C)
	a = m.M
	c = m.StepsLeft
	goto b
F:
	m.StepsLeft = c - 1
	Fn12693(m, l)
	a = m.M
	c = m.StepsLeft
	goto G
H:
	m.StepsLeft = c - 1
	Fn12693(m, k)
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
	Fn12693(m, R)
	a = m.M
	c = m.StepsLeft
	goto K
L:
	m.StepsLeft = c - 1
	Fn12693(m, S)
	a = m.M
	c = m.StepsLeft
	goto d
	goto d
}
func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cD = *(*int32)(unsafe.Add(a, _consts[2]))
	I = cD
	J = bg ^ q - bg
	goto ac
ad:
	ap = 1
	m.StepsLeft = b - 1
	cF = Fn4174(m, I, ap, ap)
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
	dj = *(*int32)(unsafe.Add(a, _consts[3]))
	U = dj
	goto as
at:
	bu = 0
	m.StepsLeft = b - 1
	Fn5036(m, U, 25356664, bu)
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
	bv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bv
	V = bv
	goto ay
az:
	bw = 0
	m.StepsLeft = b - 1
	dp = Fn5598(m, V, bw, 32794, 1610612736, bw, 16)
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
	Fn5608(m, g)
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
	du = Fn5775(m, s)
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
	d4 = Fn4208(m, X, -1, aH, bJ, Y, 7)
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
	Fn5103(m, X, 25364580)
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
	Fn5800(m, ep, eo)
	a = m.M
	b = m.StepsLeft
j:
	goto K
L:
	m.G0 = k + 16
	m.StepsLeft = b
	return Z
}
func Fn718(m *base.Module, l0 int32) int32 {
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
	aC = Fn9936(m, d)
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
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	if aF == c {
		goto I
	}
	aH = *(*int32)(unsafe.Add(a, _consts[5]))
	if aH == c {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	if aJ == c {
		goto K
	}
	aL = *(*int32)(unsafe.Add(a, _consts[7]))
	if aL == c {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, _consts[8]))
	if aN == c {
		goto M
	}
	aP = *(*int32)(unsafe.Add(a, _consts[9]))
	if aP == c {
		goto N
	}
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	if aR == c {
		goto O
	}
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
	if aT == c {
		goto P
	}
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if aV == c {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	if aX == c {
		goto R
	}
	aa = *(*int32)(unsafe.Add(a, _consts[14]))
	aZ = base.B2i32(c != aa)
	if c != aa {
		O = aZ
		goto w
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	e = a0
	goto a
I:
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	e = aG
	goto a
J:
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	e = aI
	goto a
K:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	e = aK
	goto a
L:
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	e = aM
	goto a
M:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	e = aO
	goto a
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	e = aQ
	goto a
O:
	aS = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	e = aS
	goto a
P:
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	e = aU
	goto a
Q:
	aW = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	e = aW
	goto a
R:
	aY = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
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
	bk = Fn7433(m, n, p)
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
	bp = *(*int32)(unsafe.Add(a, _consts[26]))
	r = bp
	s = f + 16
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5036(m, r, 25367425, s)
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
	bu = *(*int32)(unsafe.Add(a, _consts[26]))
	t = bu
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5036(m, t, 25367478, i)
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
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	v = bM
	goto y
z:
	m.StepsLeft = b - 1
	Fn5036(m, v, 25366306, g)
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
	bR = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = bR
	R = g + 16
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, Q, 25366306, R)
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
func Fn808(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var f, ah, ai, aj, ak, al, g, am, an, ao, ap, aq, b, B, r, s int32
	var t, ar, as, at, au, av, aw, ax, u, ay, az, v, aA, aB, C, l int32
	var h, aC, D, E, w, aD, aE, x, aF, F, y, z, aG, G, H, n int32
	var I, c, J, aH, aI, aJ, o, aK, K, aL, aM, L, aN, N, aO, aP int32
	var p, e, O, aQ, P, Q, aR, R, aS, S, A, aT, T, aU, U, aV int32
	var i, q, V, j, W, aW, aX, X, Y, aY, Z, aZ, aa, ab, a0, ac int32
	var ad, ae, af, ag, a1, a2, a3, a4, a5, a6, k, a7, a8, a9 int32
	f = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	b = l0
	B = f
	r = f
	s = f
	t = f
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	u = f
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	v = B
i:
	aA = m.G1
	if aA == 0 {
		goto j
	}
	l = v
	h = r
k:
	aC = m.G1
	D = 0
	if base.B2i32(aC == D)|base.B2i32(u == D) != 0 {
		goto l
	}
	x = l
m:
	aF = m.G1
	if aF == 0 {
		goto n
	}
	y = x
	z = s
o:
	aG = m.G1
	if aG == 0 {
		goto p
	}
	H = h
	n = t
q:
	I = y
	c = H
	J = z
r:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aH = m.G1
	if aH == 0 {
		goto s
	}
	o = I
t:
	aK = m.G1
	if o != 0 {
		goto u
	}
	K = 1
v:
	if K == 0 {
		goto b
	}
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	N = o
x:
	aO = m.G1
	if aO == 0 {
		goto y
	}
b:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	X = c
A:
	Y = X
B:
	aY = m.G1
	if aY == 0 {
		goto C
	}
D:
	Z = Y
E:
	aZ = m.G1
	if aZ != 0 {
		goto F
	}
	aa = 1
G:
	ab = aa
H:
	a0 = m.G1
	if a0 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = am
	B = aq
	r = an
	s = ao
	t = ap
	goto e
c:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = af
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 20
	m.StepsLeft = d
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	u = ax
	goto g
h:
	az = *(*int32)(unsafe.Add(a, uint32(b)+184))
	v = base.B2i32(az == 0)
	goto i
j:
	if v != 0 {
		Z = r
		goto E
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aB != 0 {
		goto J
	}
	C = 25370988
K:
	l = C
	h = 0
	goto k
J:
	C = 25348935
	goto K
l:
	E = 1
	w = 0
	m.StepsLeft = d - 1
	aD = Fn800(m, b, l, E, w, w)
	a = m.M
	d = m.StepsLeft
	aE = m.G1
	if aE == E {
		ac = l
		ad = h
		ae = s
		af = t
		ag = w
		goto c
	}
	x = aD
	goto m
n:
	if x == 0 {
		ab = h
		goto H
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = base.B2i32(F == 0)
	z = F
	goto o
p:
	if y != 0 {
		Y = h
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+184))
	H = G
	n = z + G
	goto q
s:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	o = base.B2i32(uint32(aJ+5) < uint32(aI))
	goto t
u:
	K = aK
	goto v
w:
	m.StepsLeft = d - 1
	aM = Fn1741(m, b)
	a = m.M
	d = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		ac = o
		ad = c
		ae = J
		af = n
		ag = L
		goto c
	}
	N = aM
	goto x
y:
	if N != 0 {
		goto b
	}
	m.StepsLeft = d
	return 0
z:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	e = base.I32_extend8_s(p)
	if 0 <= e {
		i = e
		q = c + 1
		goto a
	}
	if p&224 == 192 {
		goto L
	}
	if p&240 == 224 {
		goto M
	}
	if p&248 != 240 {
		j = c
		W = e
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+36))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + A
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(e)
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	T = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + A
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + A
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(aU)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	i = aV
	q = c + 4
a:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 1
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(i)
	j = q
	W = i
N:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW + 1
	aX = base.B2i32(j != n)
	if j != n {
		I = aX
		c = j
		J = W
		goto r
	}
	X = j
	goto A
L:
	O = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 1
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(e)
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	i = aQ
	q = c + 2
	goto a
M:
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + Q
	*(*uint8)(unsafe.Add(a, uint32(P))) = uint8(e)
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + Q
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(aR)
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	i = aS
	q = c + 3
	goto a
C:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 0
	goto D
F:
	aa = Z
	goto G
I:
	m.StepsLeft = d
	return ab
}
func Fn1236(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aI = Fn5775(m, 40)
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
func Fn1505(m *base.Module, l0 int32) int32 {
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
	bi = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bi
	cJ = *(*int32)(unsafe.Add(a, uint32(bi+8)))
	m.StepsLeft = b - 1
	cK = Fn10781(m, cJ)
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
	bj = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bj
	cN = *(*int32)(unsafe.Add(a, uint32(bj+8)))
	m.StepsLeft = b - 1
	bk = Fn10805(m, cN)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto ag
	}
	bl = 0
ah:
	m.G0 = aD + 16
	m.StepsLeft = b - 1
	cQ = Fn9954(m, bl)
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
	db = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	aI = db
	goto an
ao:
	m.StepsLeft = b - 1
	dd = Fn4870(m, ak, aE, aF, aG, aH, aI)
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
	Fn9517(m, d)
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
	dM = Fn5081(m, d, 25743500)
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
	Fn5180(m, d)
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
	dW = *(*int32)(unsafe.Add(a, _consts[27]))
	al = dW
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5036(m, al, 25238149, 0)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[27]))
	aQ = d1
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5036(m, aQ, 25252060, 0)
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
	ez = Fn4561(m, ap)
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
	eC = *(*int32)(unsafe.Add(a, _consts[28]))
	if eC <= bI {
		aV = 0
		goto n
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[29])))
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
	Fn9517(m, e)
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
	e9 = Fn5081(m, e, 25743500)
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
	Fn5180(m, e)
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
	fj = *(*int32)(unsafe.Add(a, _consts[27]))
	as = fj
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25238149, 0)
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
	fo = *(*int32)(unsafe.Add(a, _consts[27]))
	a1 = fo
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5036(m, a1, 25252060, 0)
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
	fI = Fn4607(m, at, E, au, h)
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
	f3 = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = f3
	goto bL
bM:
	a5 = 1
	m.StepsLeft = b - 1
	f5 = Fn4174(m, ax, a5, a5)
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
	gk = Fn11033(m, ay)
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
	Fn9517(m, f)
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
	gI = Fn5081(m, f, 25743500)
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
	Fn5180(m, f)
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
	gS = *(*int32)(unsafe.Add(a, _consts[27]))
	az = gS
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn5036(m, az, 25238149, 0)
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
	gX = *(*int32)(unsafe.Add(a, _consts[27]))
	bc = gX
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn5036(m, bc, 25252060, 0)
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
func Fn1515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bF, bG, bH, bI, bJ, r, bK, bL, bM, bN, bO, bP, bQ, c, g int32
	var aW, aX, x, y, z, bR, bS, bT, bU, bV, bW, bX, h, bY, bZ, aY int32
	var U, e, b0, aZ, a0, a1, V, b1, a2, W, b2, b3, b4, b5, b6, H int32
	var b7, b8, b9, ca, cb, s, X, as, a3, at, cc, cd, ce, cf, cg, ch int32
	var ci, Y, cj, ck, Z, aa, ab, cl, a4, cm, cn, ac, co, a5, cp, cq int32
	var cr, au, ad, av, ae, cs, ct, a6, cu, af, cv, cw, a7, cx, aw, ax int32
	var ay, az, cy, cz, cA, cB, cC, cD, I, cE, cF, cG, a8, cH, aA, cI int32
	var ag, A, cJ, ah, cK, cL, cM, a9, cN, ba, aB, cO, ai, cP, aC, cQ int32
	var cR, cS, cT, cU, aj, cV, cW, cX, cY, ak, aD, bb, bc, cZ, c0, c1 int32
	var c2, c3, c4, c5, bd, c6, c7, c8, aE, aF, c9, be, da, db, bf, dc int32
	var dd, de, df, dg, dh, di, al, dj, dk, dl, bg, dm, bh, aG, t, dn int32
	var bi, do, dp, dq, dr, ds, bj, dt, du, d, bk, dv, dw, dx, dy, dz int32
	var dA, dB, B, dC, J, dD, aH, K, dE, bl, aI, dF, bm, dG, dH, dI int32
	var bn, dJ, u, dK, dL, dM, bo, dN, L, dO, dP, dQ, aJ, dR, dS, am int32
	var dT, dU, dV, aK, aL, dW, dX, aM, dY, dZ, d0, N, O, P, d1, d2 int32
	var d3, d4, d5, d6, bp, d7, d8, d9, bq, ea, j, eb, br, i, an, ec int32
	var ao, ed, ee, C, ef, eg, eh, ei, D, ej, bs, ek, el, em, en, eo int32
	var aN, ep, eq, er, f, Q, R, es, et, eu, ev, ew, ex, ey, E, ez int32
	var aO, eA, eB, bt, bu, bv, aP, eC, bw, eD, eE, eF, bx, eG, F, eH int32
	var eI, ap, eJ, eK, by, bz, eL, G, eM, eN, eO, bA, eP, eQ, aq, eR int32
	var eS, eT, ar, eU, eV, aQ, eW, eX, eY, S, T, eZ, e0, e1, e2, e3 int32
	var e4, aR, e5, e6, e7, e8, e9, fa, fb, fc, fd, bB, aS, aT, aU, fe int32
	var bC, bD, bE, ff, fg, aV, fh, fi, fj, k, l, n, o, p, q, fk int32
	var fl, fm, fn, fo, fp, v, fq, fr, fs int32
	var ft int64
	w = 0
	bF = m.G1
	if bF == 2 {
		goto p
	}
	c = l0
	g = l1
	aW = w
	aX = w
	x = w
	y = w
	z = w
q:
	bR = m.G1
	if bR == 2 {
		goto r
	}
	h = w
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	U = aW
	e = aX
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	V = U
w:
	b1 = m.G1
	a2 = 0
	if base.B2i32(b1 == a2)|base.B2i32(h == a2) != 0 {
		goto x
	}
	aA = z
y:
	cI = m.G1
	if cI == 0 {
		aG = V
		t = aA
		goto z
	}
	ag = V
	A = aA
d:
	cJ = m.G1
	if cJ != 0 {
		goto A
	}
	ah = base.B2i32(g&1 == 0)
B:
	cK = m.G1
	if ah|cK != 0 {
		goto C
	}
	aB = g >> 1
D:
	cO = m.G1
	if cO == 0 {
		goto E
	}
	ai = aB
F:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	bh = A
H:
	aG = ai
	t = bh
z:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	j = y
J:
	eb = m.G1
	if eb == 0 {
		goto K
	}
	i = aG
	an = x
L:
	ec = m.G1
	if ec == 0 {
		goto M
	}
	C = an
N:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	D = i
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 6) != 0 {
		goto W
	}
	bB = c
X:
	aS = bB
	aT = D
	aU = C
i:
	fe = m.G1
	if fe == 0 {
		goto Y
	}
	bC = aS
	bD = aT
	bE = aU
Z:
	ff = m.G1
	if ff == 0 {
		goto aa
	}
	aV = bC
ab:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
ad:
	fj = m.G1
	if fj == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 28
	bJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(r)))
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bK
	g = bQ
	aW = bL
	aX = bM
	x = bN
	y = bO
	z = bP
	goto q
a:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = q
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 28
	m.StepsLeft = b
	return 0
r:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = bX
	goto s
t:
	bZ = m.G0
	aY = bZ - 32
	m.G0 = aY
	U = base.B2i32(g == 0)
	e = aY
	goto u
v:
	if U != 0 {
		ag = U
		A = z
		goto d
	}
	aZ = g & 3
	if aZ != 0 {
		ag = aZ
		A = z
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	a1 = base.B2i32(a0&31 != 5)
	if a0&31 != 5 {
		ag = a1
		A = z
		goto d
	}
	V = a1
	goto w
x:
	W = 0
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	s = g
	X = W
	as = 1
	a3 = W
	at = W
ag:
	cc = m.G1
	if cc == 2 {
		goto ah
	}
	Y = W
ai:
	cj = m.G1
	if cj == 0 {
		goto aj
	}
	aa = as
	ab = a3
ak:
	cl = m.G1
	a4 = 0
	if base.B2i32(cl == a4)|base.B2i32(Y == a4) != 0 {
		goto al
	}
	ac = X
am:
	co = m.G1
	if co == 0 {
		goto an
	}
	ad = ac
	av = aa
	ae = at
ao:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(Y == 1) != 0 {
		goto ap
	}
	af = av
aq:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(Y == 2) != 0 {
		goto ar
	}
as:
	a7 = af
at:
	cx = m.G1
	if cx == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cH = m.G1
	if cH == 1 {
		k = c
		l = V
		n = x
		o = y
		p = z
		q = 0
		goto a
	}
	aA = a8
	goto y
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 20
	b6 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	b8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(H)+4))
	s = b7
	X = cb
	as = b8
	a3 = b9
	at = ca
	goto ag
e:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = az
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = ay
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a8 = 0
	goto j
ah:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	Y = ci
	goto ai
aj:
	ck = m.G0
	Z = ck - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = as
	aa = Z + 12
	ab = Z
	goto ak
al:
	m.StepsLeft = b - 1
	cm = Fn9592(m, s, X, aa)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aw = X
		ax = aa
		ay = at
		az = 0
		goto e
	}
	ac = cm
	goto am
an:
	if ac == 0 {
		goto av
	}
	a5 = s + 16
	cp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cq&32 != 0 {
		goto aw
	}
	au = a5
ax:
	ad = ac - au
	av = au
	ae = cp
	goto ao
av:
	a7 = 2
	goto at
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	au = cr
	goto ax
ap:
	m.StepsLeft = b - 1
	ct = Fn9591(m, s, ad, ae)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cu = m.G1
	if cu == a6 {
		aw = ad
		ax = av
		ay = ae
		az = a6
		goto e
	}
	af = ct
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn9571(m, af, s)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aw = ad
		ax = af
		ay = ae
		az = 2
		goto e
	}
	goto as
au:
	m.G0 = ab + 16
	a8 = a7
	goto j
A:
	ah = ag
	goto B
C:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 1) != 0 {
		goto ay
	}
	ba = ah
az:
	aB = ba
	goto D
ay:
	m.StepsLeft = b - 1
	cM = Fn7407(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	cN = m.G1
	if cN == a9 {
		k = c
		l = ah
		n = x
		o = y
		p = A
		q = a9
		goto a
	}
	ba = cM
	goto az
E:
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(aB)
	ai = e + 20
	goto F
G:
	aC = 0
	cQ = m.G1
	if cQ == 2 {
		goto aA
	}
	ak = ai
	aD = 1
	bb = aC
	bc = aC
aB:
	cZ = m.G1
	if cZ == 2 {
		goto aC
	}
	bd = aC
aD:
	c6 = m.G1
	if c6 == 0 {
		goto aE
	}
	aE = bb
	aF = bc
aF:
	c9 = m.G1
	be = 0
	if base.B2i32(c9 == be)|base.B2i32(bd == be) != 0 {
		goto aG
	}
	bf = ak
aH:
	dc = m.G1
	if dc == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dm = m.G1
	if dm == 1 {
		k = c
		l = ai
		n = x
		o = y
		p = A
		q = 2
		goto a
	}
	bh = bg
	goto H
aA:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aj)))
	cW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ak = cV
	aD = cW
	bb = cY
	bc = cX
	goto aB
aJ:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aE
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 16
	bg = 0
	goto k
aC:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto aD
aE:
	c7 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	c8 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aE = c7
	aF = c8
	goto aF
aG:
	m.StepsLeft = b - 1
	da = Fn9473(m, aE, ak, aD, aF)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aJ
	}
	bf = da
	goto aH
aI:
	bg = bf
	goto k
I:
	bi = 0
	do = m.G1
	if do == 2 {
		goto aK
	}
	d = c
	bk = bi
aL:
	dv = m.G1
	if dv == 2 {
		goto aM
	}
	B = bi
aN:
	dC = m.G1
	if dC != 0 {
		goto aO
	}
	J = base.B2i32(d == 0)
aP:
	dD = m.G1
	if dD == 0 {
		goto aQ
	}
	K = J
aR:
	dE = m.G1
	if K != 0 {
		goto aS
	}
	bl = 1
aT:
	aI = 0
	dF = m.G1
	if base.B2i32(dF == aI)|base.B2i32(B == aI) != 0 {
		goto aU
	}
	bm = aI
aV:
	if bm != 0 {
		goto aW
	}
aX:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(B == 1) != 0 {
		goto aY
	}
	u = K
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
	L = u
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(B == 2) != 0 {
		goto a1
	}
a2:
	dQ = m.G1
	if dQ == 0 {
		goto a3
	}
	aJ = L
a4:
	dR = m.G1
	if dR == 0 {
		goto a5
	}
	am = d
a6:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(B == 3) != 0 {
		goto a7
	}
a8:
	dV = m.G1
	if dV == 0 {
		goto a9
	}
	aK = am
	aL = aJ
l:
	dW = m.G1
	if dW == 0 {
		goto ba
	}
	aM = aK
bb:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(B == 4) != 0 {
		goto bc
	}
bd:
	d0 = m.G1
	if d0 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ea = m.G1
	if ea == 1 {
		k = c
		l = aG
		n = x
		o = y
		p = t
		q = 3
		goto a
	}
	j = bq
	goto J
aK:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bj)))
	du = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	d = dt
	bk = du
	goto aL
b:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = P
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = N
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = O
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bq = 0
	goto m
aM:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	B = dB
	goto aN
aO:
	J = bk
	goto aP
aQ:
	if J != 0 {
		L = J
		goto f
	}
	if d&3 != 0 {
		L = J
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if aH&2048 != 0 {
		L = aH
		goto f
	}
	K = base.B2i32(aH&16415 != 16389)
	goto aR
aS:
	bl = dE
	goto aT
aU:
	bm = bl
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn9517(m, d)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		N = d
		O = K
		P = 0
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	dI = Fn5081(m, d, 25743500)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dJ = m.G1
	if dJ == bn {
		N = d
		O = K
		P = bn
		goto b
	}
	u = dI
	goto aZ
a0:
	if u == 0 {
		aJ = u
		goto a4
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dL&2 == 0 {
		aK = d
		aL = u
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+16)))
	dN = base.B2i32(bo&2 == 0)
	if bo&2 == 0 {
		aK = dN
		aL = u
		goto l
	}
	bq = u
	goto m
a1:
	m.StepsLeft = b - 1
	Fn5180(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		N = d
		O = L
		P = 2
		goto b
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	dS = *(*int32)(unsafe.Add(a, _consts[27]))
	am = dS
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		N = am
		O = aJ
		P = 3
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	dX = *(*int32)(unsafe.Add(a, _consts[27]))
	aM = dX
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5036(m, aM, 25248881, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		N = aM
		O = aL
		P = 4
		goto b
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	i = br
	an = base.B2i32(br == 2)
	goto L
M:
	if an != 0 {
		aS = c
		aT = i
		aU = an
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if ao&2048 != 0 {
		bC = c
		bD = i
		bE = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	ed = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ed
	ee = int32(uint32(ao)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(ee)
	C = ao
	goto N
O:
	m.StepsLeft = b - 1
	Fn9517(m, i)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		k = c
		l = i
		n = C
		o = j
		p = t
		q = 4
		goto a
	}
	goto P
Q:
	ei = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ei
	ft = *(*int64)(unsafe.Add(a, uint32(e)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ft
	D = e + 8
	goto R
S:
	bs = 0
	ek = m.G1
	if ek == 2 {
		goto bf
	}
	f = c
	Q = j
	R = D
bg:
	es = m.G1
	if es == 2 {
		goto bh
	}
	E = bs
bi:
	ez = m.G1
	if ez != 0 {
		goto bj
	}
	aO = base.B2i32(f == 0)
bk:
	eA = m.G1
	eB = m.G1
	if eB != 0 {
		goto bl
	}
	if aO != 0 {
		G = f
		goto g
	}
	if f&3 != 0 {
		G = f
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if bt&2048 != 0 {
		G = f
		goto g
	}
	bu = base.B2i32(bt&16415 != 16389)
bm:
	if bu != 0 {
		goto bn
	}
	bv = 1
bo:
	aP = 0
	eC = m.G1
	if base.B2i32(eC == aP)|base.B2i32(E == aP) != 0 {
		goto bp
	}
	bw = aP
bq:
	if bw != 0 {
		goto br
	}
bs:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(E == 1) != 0 {
		goto bt
	}
	F = f
bu:
	eH = m.G1
	if eH == 0 {
		goto bv
	}
	G = F
g:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(E == 2) != 0 {
		goto bw
	}
bx:
	eO = m.G1
	if eO == 0 {
		goto by
	}
	bA = G
bz:
	eP = m.G1
	if eP == 0 {
		goto bA
	}
	aq = bA
bB:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(E == 3) != 0 {
		goto bC
	}
bD:
	eT = m.G1
	if eT == 0 {
		goto bE
	}
	ar = aq
h:
	eU = m.G1
	if eU == 0 {
		goto bF
	}
	aQ = ar
bG:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(E == 4) != 0 {
		goto bH
	}
bI:
	eY = m.G1
	if eY == 0 {
		goto bJ
	}
n:
	e8 = m.G1
	if e8 == 1 {
		k = c
		l = D
		n = C
		o = j
		p = t
		q = 5
		goto a
	}
	goto T
bf:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(aN)))
	eq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	er = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	f = ep
	Q = eq
	R = er
	goto bg
c:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = T
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = S
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = R
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto n
bh:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	E = ey
	goto bi
bj:
	aO = bs
	goto bk
bl:
	bu = aO
	goto bm
bn:
	bv = eA
	goto bo
bp:
	bw = bv
	goto bq
br:
	m.StepsLeft = b - 1
	Fn9517(m, f)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		S = f
		T = 0
		goto c
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	eF = Fn5081(m, f, 25743500)
	a = m.M
	b = m.StepsLeft
	bx = 1
	eG = m.G1
	if eG == bx {
		S = f
		T = bx
		goto c
	}
	F = eF
	goto bu
bv:
	if F == 0 {
		bA = F
		goto bz
	}
	eI = base.B2i32(F != Q)
	if F != Q {
		ar = eI
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if ap == 2 {
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eJ != ap {
		ar = ap
		goto h
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(R)+8)))
	if eK != 1 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eL = base.B2i32(by != bz)
	if by != bz {
		ar = eL
		goto h
	}
o:
	goto n
bw:
	m.StepsLeft = b - 1
	Fn5180(m, G)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		S = G
		T = 2
		goto c
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	eQ = *(*int32)(unsafe.Add(a, _consts[27]))
	aq = eQ
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		S = aq
		T = 3
		goto c
	}
	goto bD
bE:
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	eV = *(*int32)(unsafe.Add(a, _consts[27]))
	aQ = eV
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn5036(m, aQ, 25291678, 0)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		S = aQ
		T = 4
		goto c
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	fa = *(*int32)(unsafe.Add(a, uint32(j)))
	if fa == 2 {
		aS = c
		aT = D
		aU = C
		goto i
	}
	goto V
W:
	m.StepsLeft = b - 1
	fc = Fn1540(m, c, t)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		k = c
		l = D
		n = C
		o = j
		p = t
		q = 6
		goto a
	}
	bB = fc
	goto X
Y:
	m.G0 = e + 32
	m.StepsLeft = b
	return g
aa:
	fg = *(*int32)(unsafe.Add(a, _consts[27]))
	aV = fg
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5036(m, aV, 25249965, 0)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		k = aV
		l = bD
		n = bE
		o = j
		p = t
		q = 7
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1776(m *base.Module, l0 int32) int32 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = -4294967295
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
func Fn1896(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	b6 = Fn5755(m, ag)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, _consts[30]))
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
	aN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aN
	R = aN
	goto ac
ad:
	m.StepsLeft = b - 1
	ca = Fn5601(m, R, Q, 5, D)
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
	aR = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aR
	S = aR
	goto ai
aj:
	m.StepsLeft = b - 1
	cf = Fn5601(m, S, Q, 8197, 24)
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
	cj = Fn5803(m, T, o, T, T)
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
	cA = Fn9518(m, H, l, g)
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
	cZ = Fn4561(m, f)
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
	c2 = Fn4568(m, ar)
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
	c7 = Fn5597(m, f)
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
	Fn9572(m, d, g)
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
	Fn9572(m, d, g)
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
	dB = Fn9518(m, af, ae, g)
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
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bc = Fn7407(m, r)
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
		*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25337390
		*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25656
		*(*int32)(unsafe.Add(a, uint32(n))) = 25261302
		P = 21
		goto ad
	}
	O = A << 2
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	au = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	if c != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	aw = 0
	goto ag
aj:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32]))) = au
	goto ak
ae:
	m.StepsLeft = b - 1
	Fn2236(m, 21, 25302969, n)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[34]))
	B = b1
	goto aq
ar:
	m.StepsLeft = b - 1
	b3 = Fn5602(m, B, 8, 40)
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
	ci = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cl = Fn9946(m, 25178744, 7)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = S
	goto ay
C:
	m.StepsLeft = b - 1
	cp = Fn9954(m, T)
	a = m.M
	b = m.StepsLeft
	cq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = 1
	C = cp
	D = cq<<(uint(aH)%32) | aH
	goto D
E:
	m.StepsLeft = b - 1
	cs = Fn5990(m, f, C, D)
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
	cv = *(*int32)(unsafe.Add(a, _consts[36]))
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
	cy = Fn9946(m, 25217084, 9)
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
	*(*int32)(unsafe.Add(a, _consts[36])) = V
	goto aC
M:
	m.StepsLeft = b - 1
	cC = Fn9954(m, W)
	a = m.M
	b = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = 1
	E = cC
	F = cD<<(uint(aJ)%32) | aJ
	goto N
O:
	m.StepsLeft = b - 1
	cF = Fn5990(m, f, E, F)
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
	cZ = Fn10800(m, H, ab, ac)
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
	Fn5210(m, ae)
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
func Fn2271(m *base.Module, l0 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[37]))
	g = ae
	goto j
k:
	D = af
	goto l
m:
	m.StepsLeft = b - 1
	ah = Fn2247(m)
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
	return 27708852
p:
	am = *(*int32)(unsafe.Add(a, _consts[38]))
	o = base.B2i32(am == 0)
	goto q
r:
	if o != 0 {
		G = o
		H = f
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, _consts[40]))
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
	at = *(*int32)(unsafe.Add(a, _consts[41]))
	if uint32(at) <= 23 {
		goto L
	}
M:
	J = *(*int64)(unsafe.Add(a, _consts[42]))
	if J <= 0 {
		goto c
	}
	K = base.I64_extend_i32_s(h)
	L = int64(*(*uint32)(unsafe.Add(a, _consts[33])))
	if J-K <= L {
		goto N
	}
	*(*int32)(unsafe.Add(a, _consts[43])) = 0
c:
	au = *(*int32)(unsafe.Add(a, _consts[39]))
	q = au
	goto w
L:
	*(*int32)(unsafe.Add(a, _consts[41])) = 24
	goto M
N:
	*(*int32)(unsafe.Add(a, _consts[43])) = 1
	N = *(*int64)(unsafe.Add(a, _consts[44]))
	if N == 0 {
		goto c
	}
	if L < N-K {
		goto c
	}
	m.StepsLeft = b
	return 27708852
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
		az = *(*int32)(unsafe.Add(a, _consts[45]))
		r = az
		goto A
	}
	m.StepsLeft = b
	return 27708852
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
	aE = 28480488
	aF = *(*int32)(unsafe.Add(a, _consts[33]))
	y = aF + x
	*(*int32)(unsafe.Add(a, _consts[33])) = y
	aG = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(aG) < uint32(y) {
		goto O
	}
P:
	aH = 28480524
	aI = *(*int32)(unsafe.Add(a, _consts[46]))
	z = aI + 1
	*(*int32)(unsafe.Add(a, _consts[46])) = z
	aJ = *(*int32)(unsafe.Add(a, _consts[47]))
	if uint32(z) <= uint32(aJ) {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = z
	c = d
	goto b
O:
	*(*int32)(unsafe.Add(a, _consts[32])) = y
	goto P
F:
	aL = *(*int32)(unsafe.Add(a, _consts[39]))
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
	return 27708852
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
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, ad, ae, af, ag, ah, o, ai, aj, ak, al, am, O, d, D, f int32
	var E, an, ao, ap, aq, ar, as, at, e, au, av, g, aw, b, s, ax int32
	var ay, t, h, az, P, aA, aB, u, aC, v, p, aD, Q, aE, aF, R int32
	var w, S, T, U, V, aG, aH, aI, x, F, G, aJ, aK, aL, H, W int32
	var I, X, aM, y, z, aN, aO, A, Y, q, J, aP, B, aQ, aR, aS int32
	var Z, aT, K, aU, aV, C, aW, aX, aY, aa, aZ, a0, ab, ac, L, a1 int32
	var i, j, k, l, n, a2, a3, a4, a5, a6, a7, r, a8, a9, ba int32
	N = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	O = l0
	d = l1
	D = l2
	f = l3
	E = N
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	e = N
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	b = O
	s = D
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	t = s
	h = E
j:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(e == P) != 0 {
		goto k
	}
	u = t
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	v = u
	p = f
n:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	x = d
	F = v
	G = h
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto s
	}
t:
	aL = m.G1
	if aL == 0 {
		L = p
		goto b
	}
	H = x
	W = F
	I = p
	X = G
u:
	aM = m.G1
	if aM == 0 {
		goto v
	}
	y = W
	z = X
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
y:
	A = H
	Y = y
	q = I
	J = z
z:
	aP = m.G1
	if aP != 0 {
		goto A
	}
	B = b + 4172
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 4) != 0 {
		goto C
	}
D:
	aS = m.G1
	if aS == 0 {
		goto E
	}
	K = A
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	C = q
H:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	aY = m.G1
	if aY == 0 {
		L = C
		goto b
	}
	aa = C
K:
	aZ = m.G1
	if aZ == 0 {
		goto L
	}
	ac = aa
M:
	L = ac
b:
	a1 = m.G1
	if a1 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	al = *(*int32)(unsafe.Add(a, uint32(o)+16))
	am = *(*int32)(unsafe.Add(a, uint32(o)+4))
	O = ai
	d = am
	D = aj
	f = ak
	E = al
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = n
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	m.StepsLeft = c
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	e = at
	goto f
g:
	av = m.G0
	g = av - 4192
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))) = D
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = f
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	b = g
	s = base.B2i32(aw == 47)
	goto h
i:
	if s != 0 {
		A = d
		Y = s
		q = f
		J = E
		goto z
	}
	ay = *(*int32)(unsafe.Add(a, _consts[53]))
	t = b - -64
	h = ay
	goto j
k:
	m.StepsLeft = c - 1
	aA = m.T0[h].(func(*base.Module, int32, int32) int32)(m, t, 4096)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		i = d
		j = t
		k = f
		l = h
		n = 0
		goto a
	}
	u = aA
	goto l
m:
	if u != 0 {
		H = d
		W = u
		I = f
		X = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 48959
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 25269242
	v = b + 48
	p = 14
	goto n
o:
	m.StepsLeft = c - 1
	Fn2236(m, 14, 25302969, v)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aE = m.G1
	if aE == Q {
		i = d
		j = v
		k = p
		l = h
		n = Q
		goto a
	}
	goto p
q:
	R = b + 32
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	S = *(*int32)(unsafe.Add(a, _consts[55]))
	if S == 0 {
		goto O
	}
	U = S
P:
	if uint32(w) <= 76 {
		goto Q
	}
	V = 0
R:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(V<<1)+uint32(_consts[56]))))
	aH = *(*int32)(unsafe.Add(a, uint32(U)+20))
	m.StepsLeft = c - 1
	aI = Fn12560(m, aG+28445920, aH)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25281192
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 48959
	x = b + 16
	F = w
	G = R
	goto r
O:
	T = 28745412
	*(*int32)(unsafe.Add(a, _consts[55])) = T
	U = T
	goto P
Q:
	V = w
	goto R
s:
	m.StepsLeft = c - 1
	Fn2236(m, 14, 25208382, x)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = x
		j = F
		k = p
		l = G
		n = 2
		goto a
	}
	goto t
v:
	y = b + 4172
	z = b - -64
	goto w
x:
	m.StepsLeft = c - 1
	Fn2287(m, y, z)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = H
		j = y
		k = I
		l = z
		n = 3
		goto a
	}
	goto y
A:
	B = Y
	goto B
C:
	m.StepsLeft = c - 1
	Fn2287(m, B, A)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		i = A
		j = B
		k = q
		l = J
		n = 4
		goto a
	}
	goto D
E:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(q+Z))) = uint8(aT)
	K = base.B2i32(Z < 2)
	goto F
G:
	if K == 0 {
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 48965
	*(*int32)(unsafe.Add(a, uint32(b))) = 25269242
	C = 14
	goto H
S:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
	if aV == 0 {
		aa = q
		goto K
	}
	goto T
I:
	m.StepsLeft = c - 1
	Fn2236(m, 14, 25302969, b)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = K
		j = B
		k = C
		l = J
		n = 5
		goto a
	}
	goto J
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if a0 != 0 {
		goto U
	}
	ab = 0
V:
	ac = ab
	goto M
U:
	ab = 512
	goto V
N:
	m.G0 = b + 4192
	m.StepsLeft = c
	return L
}
func Fn2370(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ag, ah, ai, aj, ak, j, al, am, an, ao, ap, aq, c, L, N int32
	var O, P, Q, ar, as, at, au, av, aw, ax, g, ay, r, B, az, aA int32
	var R, aB, aC, aD, C, D, aE, aF, S, T, s, t, u, e, E, aG int32
	var U, aH, V, F, aI, aJ, aK, W, f, aL, X, Y, v, d, aM, aN int32
	var Z, aa, w, aO, ab, aP, aQ, aR, ac, aS, x, h, aT, aU, aV, aW int32
	var aX, y, aY, aZ, z, a0, a1, a2, G, a3, a4, a5, a6, a7, ad, ae int32
	var af, H, a8, a9, A, ba, bb, I, J, K, bc, bd, be, k, l, n int32
	var o, p, bf, bg, bh, bi, bj, bk, q, bl, bm, bn int32
	_, _ = a4, a6
	i = 0
	ag = m.G1
	if ag == 2 {
		goto c
	}
	c = l0
	L = i
	N = i
	O = i
	P = i
	Q = i
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	g = i
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	s = L
	t = N
	u = O
	e = P
	E = Q
h:
	aG = m.G1
	if s != 0 {
		goto i
	}
	U = 1
j:
	if U != 0 {
		goto k
	}
	f = u
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	v = s
	d = t
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
p:
	aN = m.G1
	if aN|d == 0 {
		goto q
	}
	w = v
r:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	ac = w
v:
	aS = m.G1
	if aS == 0 {
		goto w
	}
x:
	x = ac
	h = f
y:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	y = x
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	z = y
E:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	G = e
G:
	a3 = m.G1
	if a3 == 0 {
		goto H
	}
	ae = z
I:
	af = ae
	H = G
J:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	A = af
L:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	I = A
	J = h
	K = H
b:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 24
	ak = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	am = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = al
	L = ap
	N = aq
	O = am
	P = an
	Q = ao
	goto d
a:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = p
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = E
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 24
	m.StepsLeft = b
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	g = ax
	goto f
g:
	if c == 0 {
		goto R
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+28))
	B = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R != 0 {
		goto S
	}
T:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if aC != 0 {
		goto U
	}
	S = B
V:
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = base.B2i32(T == 0)
	t = T
	u = R
	e = S
	E = aA
	goto h
R:
	m.StepsLeft = b
	return 0
S:
	aB = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aB - 1
	goto T
U:
	aD = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aD + 96
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	aE = base.B2i32(c != D)
	if c != D {
		C = D + 48
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	S = aE
	goto V
i:
	U = aG
	goto j
k:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(g == V) != 0 {
		goto X
	}
Y:
	aJ = m.G1
	if aJ != 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	W = aK
aa:
	f = W
	goto l
X:
	F = 0
	m.StepsLeft = b - 1
	Fn2371(m, t, F, F)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		k = s
		l = t
		n = u
		o = e
		p = F
		goto a
	}
	goto Y
Z:
	W = u
	goto aa
m:
	X = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if X == 101 {
		goto ab
	}
	Y = X
ac:
	v = base.B2i32(f == 0)
	d = Y
	goto n
ab:
	Y = 0
	goto ac
o:
	if v != 0 {
		I = v
		J = f
		K = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = d
	goto p
q:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+312))
	aa = base.B2i32(Z == 0)
	if Z == 0 {
		ac = aa
		goto v
	}
	w = aa
	goto r
s:
	m.StepsLeft = b - 1
	Fn2319(m, f, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aP = m.G1
	if aP == ab {
		k = w
		l = d
		n = f
		o = e
		p = ab
		goto a
	}
	goto t
u:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	x = w
	h = aR
	goto y
w:
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = -1
	goto x
z:
	m.StepsLeft = b - 1
	Fn2323(m, h)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		k = x
		l = d
		n = h
		o = e
		p = 2
		goto a
	}
	goto A
B:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW == 0 {
		I = x
		J = h
		K = e
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, _consts[38]))
	y = base.B2i32(aX == 0)
	goto C
D:
	if y != 0 {
		af = y
		H = e
		goto J
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[45]))
	z = aZ
	goto E
F:
	m.StepsLeft = b - 1
	a1 = m.T0[z].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		k = z
		l = d
		n = h
		o = e
		p = 3
		goto a
	}
	G = a1
	goto G
H:
	a4 = 28480488
	a5 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = a5 - G
	a6 = 28480524
	a7 = *(*int32)(unsafe.Add(a, _consts[46]))
	ad = a7 - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = ad
	ae = ad
	goto I
K:
	a9 = *(*int32)(unsafe.Add(a, _consts[57]))
	A = a9
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[A].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		k = A
		l = d
		n = h
		o = H
		p = 4
		goto a
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn2323(m, E)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		k = I
		l = d
		n = J
		o = K
		p = 5
		goto a
	}
	goto P
Q:
	m.StepsLeft = b
	return d
}
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bi, bj, bk, bl, bm, d, bn, bo, bp, bq, br, bs, bt, bu, e int32
	var t, h, u, aw, V, v, W, bv, bw, bx, by, bz, bA, bB, w, bC int32
	var bD, x, bE, ax, y, bF, bG, bH, bI, bJ, l, bK, bL, bM, bN, X int32
	var Y, ay, az, bO, bP, bQ, bR, bS, bT, bU, aA, bV, bW, Z, z, aa int32
	var A, bX, aB, bY, bZ, B, b0, aC, b1, b2, b3, b4, b5, b6, n, b7 int32
	var b8, b9, ca, cb, C, cc, aD, aE, aF, aG, c, k, i, aH, cd, ce int32
	var cf, D, E, cg, ch, aI, ci, f, cj, aJ, aK, ab, aL, aM, aN, aO int32
	var ck, F, G, ac, H, ad, cl, I, cm, cn, co, cp, cq, o, cr, cs int32
	var ct, cu, ae, af, aP, aQ, cv, cw, cx, cy, cz, cA, cB, aR, cC, cD int32
	var ag, J, ah, K, cE, aS, cF, cG, L, cH, aT, cI, cJ, cK, cL, cM int32
	var cN, p, cO, cP, cQ, cR, cS, aU, aV, aW, aX, aY, cT, aZ, a0, cU int32
	var q, N, O, cV, P, a1, cW, a2, a3, a4, Q, a5, cX, a6, a7, ai int32
	var a8, cY, a9, ba, r, cZ, aj, ak, al, am, an, ao, c0, c1, c2, c3 int32
	var c4, c5, g, c6, c7, c8 int32
	var c9, da, R, ap, db, aq, dc, bb, bc, ar, s, S, bd, be, bf, T int64
	var as, dd, at, de, bg, bh, U, au, av int64
	j = 0
	bi = m.G1
	if bi == 2 {
		goto f
	}
	e = l0
	t = l1
	h = l2
	R = l3
	u = j
	aw = j
	V = j
	ap = 0
	v = j
	W = j
g:
	bv = m.G1
	if bv == 2 {
		goto h
	}
	w = j
i:
	bC = m.G1
	if bC == 0 {
		goto j
	}
	x = aw
k:
	bE = m.G1
	ax = 0
	if base.B2i32(bE == ax)|base.B2i32(w == ax) != 0 {
		goto l
	}
	ar = ap
m:
	cb = m.G1
	if cb != 0 {
		goto n
	}
	C = base.B2i32(ar < 0)
o:
	cc = m.G1
	if cc == 0 {
		goto p
	}
	aD = C
	aE = V
	aF = v
q:
	s = R
	aG = u
	c = aD
	k = aE
	S = ar
	i = aF
	aH = W
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto s
	}
	D = aG
	E = aH
t:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	f = D
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	T = s
	F = f
	G = c
	ac = k
	as = S
	H = i
	ad = E
x:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	U = as
z:
	cS = m.G1
	if cS == 0 {
		goto A
	}
	aV = F
B:
	aW = aV
	aX = G
	aY = H
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	q = aW
	N = aX
	O = aY
b:
	cV = m.G1
	if cV == 0 {
		goto E
	}
	a2 = q
	a3 = N
F:
	a4 = e
	Q = a2
	a5 = a3
G:
	cX = m.G1
	if cX == 0 {
		goto H
	}
	a7 = a4
	ai = Q
	a8 = a5
I:
	cY = m.G1
	if cY == 0 {
		goto J
	}
	ba = a8
K:
	r = ba
a:
	cZ = m.G1
	if cZ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 48
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	br = *(*int32)(unsafe.Add(a, uint32(d)+24))
	da = *(*int64)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e = bn
	t = bo
	h = bp
	R = c9
	u = bq
	aw = br
	V = bu
	ap = da
	v = bs
	W = bt
	goto g
c:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = ao
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = al
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 48
	m.StepsLeft = b
	return 0
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	w = bB
	goto i
j:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = bD
	goto k
l:
	y = 0
	bF = m.G1
	if bF == 2 {
		goto M
	}
	X = x
	aq = R
	Y = y
	ay = y
	az = y
N:
	bO = m.G1
	if bO == 2 {
		goto O
	}
	aA = y
P:
	bV = m.G1
	if bV == 0 {
		goto Q
	}
	z = Y
	aa = ay
	A = az
R:
	bX = m.G1
	aB = 0
	if base.B2i32(bX == aB)|base.B2i32(aA == aB) != 0 {
		goto S
	}
	B = z
T:
	b0 = m.G1
	if b0 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ca = m.G1
	if ca == 1 {
		au = R
		aj = u
		ak = x
		al = V
		av = ap
		am = v
		an = W
		ao = 0
		goto c
	}
	ar = bc
	goto m
M:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	db = *(*int64)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	X = bK
	aq = db
	Y = bL
	ay = bN
	az = bM
	goto N
V:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aa
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 24
	bc = 0
	goto d
O:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aA = bU
	goto P
Q:
	bW = m.G0
	Z = bW - 16
	m.G0 = Z
	z = Y & 255
	aa = Z + 8
	A = Z
	goto R
S:
	m.StepsLeft = b - 1
	bY = Fn12466(m, X, aq, z, aa)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto V
	}
	B = bY
	goto T
U:
	if B != 0 {
		goto W
	}
	dc = *(*int64)(unsafe.Add(a, uint32(A)+8))
	bb = dc
X:
	m.G0 = A + 16
	bc = bb
	goto d
W:
	if B == 76 {
		goto Y
	}
	aC = B
Z:
	*(*int32)(unsafe.Add(a, _consts[54])) = aC
	bb = -1
	goto X
Y:
	aC = 70
	goto Z
n:
	C = x
	goto o
p:
	if C != 0 {
		aW = u
		aX = C
		aY = v
		goto C
	}
	aD = h
	aE = t
	aF = 0
	goto q
s:
	ce = *(*int32)(unsafe.Add(a, _consts[58]))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = cf
	E = ce
	goto t
u:
	m.StepsLeft = b - 1
	ch = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, D, k, c)
	a = m.M
	b = m.StepsLeft
	aI = 1
	ci = m.G1
	if ci == aI {
		au = s
		aj = D
		ak = c
		al = k
		av = S
		am = i
		an = E
		ao = aI
		goto c
	}
	f = ch
	goto v
w:
	if f == c {
		goto aa
	}
	aJ = 0
	aK = base.B2i32(aJ <= f)
	if aK == aJ {
		goto ab
	}
	if f == 0 {
		goto ac
	}
	bd = base.I64_extend_i32_u(f)
	be = bd + s
	aL = c - f
	aM = f + k
	bf = bd
	aN = f + i
	aO = aK
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = be
	F = ck
	G = aL
	ac = aM
	as = bf
	H = aN
	ad = aO
	goto x
aa:
	q = c
	N = c
	O = i
	goto b
ab:
	ab = *(*int32)(unsafe.Add(a, _consts[54]))
	if ab == 27 {
		be = s
		aL = c
		aM = k
		bf = S
		aN = i
		aO = ab
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ab
	q = f
	N = c
	O = 0
	goto b
ac:
	q = 0
	N = c
	O = i
	goto b
y:
	I = 0
	cm = m.G1
	if cm == 2 {
		goto ae
	}
	ae = F
	at = T
	af = I
	aP = I
	aQ = I
af:
	cv = m.G1
	if cv == 2 {
		goto ag
	}
	aR = I
ah:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
	J = af
	ah = aP
	K = aQ
aj:
	cE = m.G1
	aS = 0
	if base.B2i32(cE == aS)|base.B2i32(aR == aS) != 0 {
		goto ak
	}
	L = J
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
		au = T
		aj = F
		ak = G
		al = ac
		av = as
		am = H
		an = ad
		ao = 2
		goto c
	}
	U = bh
	goto z
ae:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 24
	cq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(o)))
	dd = *(*int64)(unsafe.Add(a, uint32(o)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ae = cr
	at = dd
	af = cs
	aP = cu
	aQ = ct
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
	p = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ah
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	bh = 0
	goto e
ag:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aR = cB
	goto ah
ai:
	cD = m.G0
	ag = cD - 16
	m.G0 = ag
	J = af & 255
	ah = ag + 8
	K = ag
	goto aj
ak:
	m.StepsLeft = b - 1
	cF = Fn12466(m, ae, at, J, ah)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto an
	}
	L = cF
	goto al
am:
	if L != 0 {
		goto ao
	}
	de = *(*int64)(unsafe.Add(a, uint32(K)+8))
	bg = de
ap:
	m.G0 = K + 16
	bh = bg
	goto e
ao:
	if L == 76 {
		goto aq
	}
	aT = L
ar:
	*(*int32)(unsafe.Add(a, _consts[54])) = aT
	bg = -1
	goto ap
aq:
	aT = 70
	goto ar
A:
	aU = base.B2i32(0 <= U)
	if 0 <= U {
		s = T
		aG = aU
		c = G
		k = ac
		S = U
		i = H
		aH = ad
		goto r
	}
	aV = aU
	goto B
D:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = a0
	cU = base.B2i32(h == -1)
	if h == -1 {
		r = aZ
		goto a
	}
	a4 = cU
	Q = a0
	a5 = aZ
	goto G
E:
	P = q + O
	if P == h {
		r = 0
		goto a
	}
	a1 = base.B2i32(0 <= P)
	if 0 <= P {
		a7 = e
		ai = P
		a8 = a1
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a2 = cW
	a3 = a1
	goto F
H:
	a6 = 8458
	switch Q - 60 {
	case 0, 8:
		r = a6
		goto a
	case 1, 2, 3, 4, 5, 6, 7:
		goto as
	default:
	}
	if Q == 29 {
		r = a6
		goto a
	}
as:
	m.StepsLeft = b
	return 266
J:
	*(*int32)(unsafe.Add(a, uint32(a7)+20)) = 0
	a9 = h - ai
	if a9 != 0 {
		goto at
	}
au:
	ba = 522
	goto K
at:
	base.MemoryFill(m, t+ai, int32(0), a9)
	goto au
L:
	m.StepsLeft = b
	return r
}
func Fn2591(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, az, aA, aB, aC, aD, g, aE, aF, aG, aH, aI, aJ, e, V, t int32
	var W, u, v, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS, X, aT, c int32
	var w, aU, Y, aV, aW, aX, aY, aZ, a0, a1, x, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, Z, ba, bb, y, bc, aa, bd, be, bf, bg, bh, ab, bi int32
	var bj, bk, bl, bm, K, bn, L, bo, z, bp, A, ac, ad, ae, af, ag int32
	var ah, bq, br, ai, aj, B, N, C, O, bs, ak, bt, bu, d, al, am int32
	var an, bv, P, bw, bx, by, D, h, s, i, bz, bA, bB, Q, bC, bD int32
	var E, bE, bF, bG, bH, bI, bJ, bK, bL, F, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, ao, bU, bV, G, bW, ap, bX, bY, bZ, b0, b1, aq, b2, b3 int32
	var b4, b5, b6, R, b7, ar, b8, b9, ca, H, I, cb, cc, cd, S, ce int32
	var T, J, as, at, au, av, cf, cg, ch, aw, ax, ay, ci, cj, ck, cl int32
	var cm, U, cn, j, k, l, n, o, p, co, cp, cq, cr, cs, ct, q int32
	var cu, cv, cw int32
	r = 0
	az = m.G1
	if az == 2 {
		goto f
	}
	e = l0
	V = l1
	t = r
	W = r
	u = r
	v = r
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	f = r
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	c = V
	w = W
k:
	aU = m.G1
	Y = 0
	if base.B2i32(aU == Y)|base.B2i32(f == Y) != 0 {
		goto l
	}
	L = w
m:
	bo = m.G1
	if bo != 0 {
		goto n
	}
	z = base.B2i32(L == 0)
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	B = e
	N = t
	C = z
	O = u
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		U = C
		goto e
	}
	d = B
	al = N
	am = C
	an = O
t:
	bv = m.G1
	if bv == 0 {
		goto u
	}
	D = al
	h = am
	s = an
	i = v
v:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	Q = D
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	E = Q
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	ar = E
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	H = ar
	I = s
D:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	S = H
F:
	ce = m.G1
	if ce == 0 {
		goto G
	}
	ax = S
	ay = I
H:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
b:
	ck = m.G1
	if ck == 0 {
		goto J
	}
K:
	U = h
e:
	cn = m.G1
	if cn == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aE
	V = aJ
	t = aF
	W = aG
	u = aH
	v = aI
	goto g
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = p
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(q))) = j
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
	m.StepsLeft = b
	return 0
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	f = aQ
	goto i
j:
	aS = m.G0
	X = aS + -64
	m.G0 = X
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = X
	w = aT
	goto k
l:
	aV = m.G1
	if aV == 2 {
		goto M
	}
	x = w
N:
	a2 = m.G1
	a3 = m.G1
	if a3 == 2 {
		goto O
	}
	Z = 0
P:
	if base.B2i32(a2 == 0)|base.B2i32(Z == 0) != 0 {
		goto Q
	}
	y = x
R:
	bc = m.G1
	if bc == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bn = m.G1
	if bn == 1 {
		j = e
		k = t
		l = w
		n = u
		o = v
		p = 0
		goto a
	}
	L = K
	goto m
M:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	x = a1
	goto N
T:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + ab
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + ab
	K = 0
	goto c
O:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	Z = a9
	goto P
Q:
	m.StepsLeft = b - 1
	ba = Fn12467(m, x)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto T
	}
	y = ba
	goto R
S:
	if y == 0 {
		goto U
	}
	if y == 76 {
		goto V
	}
	aa = y
W:
	*(*int32)(unsafe.Add(a, _consts[54])) = aa
	K = -1
	goto c
U:
	K = 0
	goto c
V:
	aa = 28
	goto W
n:
	z = L
	goto o
p:
	if z != 0 {
		d = e
		al = t
		am = z
		an = u
		goto t
	}
	A = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	ac = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ad = c + 48
	ae = *(*int32)(unsafe.Add(a, _consts[55]))
	if ae == 0 {
		goto X
	}
	ag = ae
Y:
	if uint32(A) <= 76 {
		goto Z
	}
	ah = 0
aa:
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(ah<<1)+uint32(_consts[56]))))
	br = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	m.StepsLeft = b - 1
	ai = Fn12560(m, bq+28445920, br)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad))) = ai
	if ac != 0 {
		goto ab
	}
	aj = 25404065
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aj
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25297826
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 45852
	B = c + 32
	N = ad
	C = 1034
	O = ai
	goto q
X:
	af = 28745412
	*(*int32)(unsafe.Add(a, _consts[55])) = af
	ag = af
	goto Y
Z:
	ah = A
	goto aa
ab:
	aj = ac
	goto ac
r:
	m.StepsLeft = b - 1
	Fn2236(m, 1034, 25208382, B)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bt = m.G1
	if bt == ak {
		j = B
		k = N
		l = C
		n = O
		o = v
		p = ak
		goto a
	}
	goto s
u:
	P = 0
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if bw&8 == P {
		U = P
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, _consts[59]))
	by = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = by
	h = P
	s = c + 60
	i = bx
	goto v
w:
	m.StepsLeft = b - 1
	bA = m.T0[i].(func(*base.Module, int32, int32) int32)(m, D, s)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		j = d
		k = D
		l = h
		n = s
		o = i
		p = 2
		goto a
	}
	Q = bA
	goto x
y:
	if Q != 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+60))
	E = bD
	goto z
A:
	bF = m.G1
	if bF == 2 {
		goto ad
	}
	F = E
ae:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto af
	}
	ao = 0
ag:
	if base.B2i32(bM == 0)|base.B2i32(ao == 0) != 0 {
		goto ah
	}
	G = F
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		j = d
		k = E
		l = h
		n = s
		o = i
		p = 3
		goto a
	}
	ar = R
	goto B
ad:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	F = bL
	goto ae
ak:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + aq
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = F
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aq
	R = 0
	goto d
af:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ao = bT
	goto ag
ah:
	m.StepsLeft = b - 1
	bU = Fn12467(m, F)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ak
	}
	G = bU
	goto ai
aj:
	if G == 0 {
		goto al
	}
	if G == 76 {
		goto am
	}
	ap = G
an:
	*(*int32)(unsafe.Add(a, _consts[54])) = ap
	R = -1
	goto d
al:
	R = 0
	goto d
am:
	ap = 28
	goto an
C:
	b9 = *(*int32)(unsafe.Add(a, _consts[60]))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+60))
	H = ca
	I = b9
	goto D
E:
	m.StepsLeft = b - 1
	cc = m.T0[I].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = d
		k = H
		l = h
		n = I
		o = i
		p = 4
		goto a
	}
	S = cc
	goto F
G:
	if S == 0 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+32))
	J = *(*int32)(unsafe.Add(a, _consts[54]))
	as = *(*int32)(unsafe.Add(a, _consts[55]))
	if as == 0 {
		goto ao
	}
	au = as
ap:
	if uint32(J) <= 76 {
		goto aq
	}
	av = 0
ar:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(av<<1)+uint32(_consts[56]))))
	cg = *(*int32)(unsafe.Add(a, uint32(au)+20))
	m.StepsLeft = b - 1
	ch = Fn12560(m, cf+28445920, cg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ch
	if T != 0 {
		goto as
	}
	aw = 25404065
at:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25262278
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = 45866
	ax = T
	ay = J
	goto H
ao:
	at = 28745412
	*(*int32)(unsafe.Add(a, _consts[55])) = at
	au = at
	goto ap
aq:
	av = J
	goto ar
as:
	aw = T
	goto at
I:
	m.StepsLeft = b - 1
	Fn2236(m, 4106, 25208382, c)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = d
		k = ax
		l = h
		n = ay
		o = i
		p = 5
		goto a
	}
	goto b
J:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(d)+18)))
	cm = cl & 65527
	*(*uint16)(unsafe.Add(a, uint32(d)+18)) = uint16(cm)
	goto K
L:
	m.G0 = c - -64
	m.StepsLeft = b
	return U
}
func Fn2720(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2242(m, f, c)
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
	ay = *(*int32)(unsafe.Add(a, _consts[38]))
	r = base.B2i32(ay == 0)
	goto u
v:
	if r != 0 {
		J = r
		goto B
	}
	aA = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aF = 28480488
	aG = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aG - z
	aH = 28480524
	aI = *(*int32)(unsafe.Add(a, _consts[46]))
	H = aI - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = H
	I = H
	goto A
C:
	aK = *(*int32)(unsafe.Add(a, _consts[57]))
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
func Fn2796(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, al, am, b, j int32
	var I, J, K, B, C, an, ao, ap, aq, ar, as, at, k, au, av, L int32
	var N, D, d, q, aw, r, ax, O, ay, az, l, aA, P, Q, aB, aC int32
	var aD, aE, R, aF, aG, aH, s, i, n, o, aI, aJ, S, aK, t, aL int32
	var E, aM, aN, aO, T, aP, u, f, aQ, p, U, aR, V, aS, aT, W int32
	var X, Y, aU, F, G, aV, aW, Z, aX, aY, aa, aZ, H, a0, v, w int32
	var x, y, z, A, a1, a2, a3, a4, a5, a6, g, a7, a8, a9 int32
	h = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	b = l0
	j = l1
	I = h
	J = h
	K = h
	B = h
	C = h
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	k = h
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	D = I
	d = J
	q = K
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	r = D
j:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(k == O) != 0 {
		goto k
	}
l:
	az = m.G1
	if az == 0 {
		H = r
		goto b
	}
	l = r
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	s = l
	i = q
	n = B
	o = C
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	t = s
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	u = j
	f = t
s:
	aQ = m.G1
	if aQ|u == 0 {
		goto t
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	W = u
	X = f
	Y = i
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	F = W
	G = X
y:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	Z = G
B:
	aX = m.G1
	if aX == 0 {
		goto C
	}
D:
	H = Z
b:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+20))
	al = *(*int32)(unsafe.Add(a, uint32(e)+24))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ag
	j = am
	I = ah
	J = ai
	K = aj
	B = ak
	C = al
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = A
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 28
	m.StepsLeft = c
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	k = at
	goto f
g:
	av = m.G0
	L = av - 32
	m.G0 = L
	N = int32(*(*int8)(unsafe.Add(a, uint32(b)+68)))
	D = N
	d = L
	q = base.B2i32(N < 19)
	goto h
i:
	if q != 0 {
		l = D
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 79632
	*(*int32)(unsafe.Add(a, uint32(d))) = 25227828
	r = 11
	goto j
k:
	m.StepsLeft = c - 1
	Fn2236(m, 11, 25302969, d)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		v = j
		w = r
		x = q
		y = B
		z = C
		A = 0
		goto a
	}
	goto l
n:
	P = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+50)) = uint16(P)
	Q = 1
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(b)+70)))
	*(*uint16)(unsafe.Add(a, uint32(l<<(uint(Q)%32)+b+72))) = uint16(aB)
	aC = l + Q
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aC)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aE = aD & 249
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(aE)
	R = b + 120
	aF = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(R+l<<2))) = aF
	*(*uint16)(unsafe.Add(a, uint32(b)+70)) = uint16(P)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = aH
	i = b + 116
	n = R
	o = aG
	goto o
p:
	m.StepsLeft = c - 1
	aJ = Fn2804(m, s, j, i, o)
	a = m.M
	c = m.StepsLeft
	S = 1
	aK = m.G1
	if aK == S {
		v = j
		w = s
		x = i
		y = n
		z = o
		A = S
		goto a
	}
	t = aJ
	goto q
r:
	if t != 0 {
		Z = t
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(E)+24)))
	if aM != 0 {
		goto F
	}
G:
	T = *(*int32)(unsafe.Add(a, uint32(E)+72))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(T)+28)))
	u = base.B2i32(aP&32 == 0)
	f = T
	goto s
F:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(E)+1)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+69)))
	if aN == aO {
		H = 0
		goto b
	}
	goto G
t:
	p = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = *(*int32)(unsafe.Add(a, uint32(p)+144))
	*(*int32)(unsafe.Add(a, uint32(p)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	aR = *(*int32)(unsafe.Add(a, uint32(p)+128))
	V = aR - 1
	*(*int32)(unsafe.Add(a, uint32(p)+128)) = V
	W = p
	X = V
	Y = U
	goto w
u:
	m.StepsLeft = c - 1
	Fn2304(m, f)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		v = u
		w = f
		x = i
		y = n
		z = o
		A = 2
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25337390
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 79646
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25227828
	F = d + 16
	G = 11
	goto y
z:
	m.StepsLeft = c - 1
	Fn2236(m, 11, 25302969, F)
	a = m.M
	c = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		v = F
		w = G
		x = Y
		y = n
		z = o
		A = 3
		goto a
	}
	goto A
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	aa = aY - 1
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aa)
	aZ = *(*int32)(unsafe.Add(a, uint32(n+base.I32_extend8_s(aa)<<2)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aZ
	goto D
E:
	m.G0 = d + 32
	m.StepsLeft = c
	return H
}
func Fn2850(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, al, am, an, ao, ap, f, aq, ar, as, at, au, av, y, d, Q int32
	var R, S, w, aw, ax, ay, az, aA, aB, aC, g, aD, aE, T, U, z int32
	var x, e, aF, A, aG, V, aH, aI, H, aJ, W, X, I, aK, Y, Z int32
	var l, n, aL, aM, aa, aN, c, aO, aP, B, h, aQ, aR, aS, i, aT int32
	var aU, aV, C, aW, aX, D, aY, aZ, a0, J, a1, a2, a3, a4, a5, ab int32
	var ac, ad, a6, a7, E, a8, a9, ae, K, af, ba, ag, ah, ai, bb, F int32
	var L, bc, N, aj, O, bd, be, bf, bg, bh, ak, G, bi, o, p, q int32
	var r, s, t, bj, bk, bl, bm, bn, bo, j, bp, bq, br int32
	var bs, P, k, u int64
	_, _, _ = a2, a4, be
	v = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	y = l0
	d = l1
	Q = v
	R = v
	S = v
	P = 0
	w = v
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	g = v
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	z = Q
	x = R
	e = S
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	A = z
j:
	aG = m.G1
	V = 0
	if base.B2i32(aG == V)|base.B2i32(g == V) != 0 {
		goto k
	}
	H = x
l:
	aJ = m.G1
	if H != 0 {
		goto m
	}
	W = 1
n:
	if W == 0 {
		G = A
		goto b
	}
	X = A
	I = H
o:
	aK = m.G1
	if aK == 0 {
		goto p
	}
	l = y
	n = X
	k = P
q:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	c = I
s:
	aO = m.G1
	if aO == 0 {
		goto t
	}
	B = l
	h = w
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	i = n
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	C = B
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	D = C
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	J = D
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
	ac = J
E:
	ad = ac
F:
	a6 = m.G1
	if a6 == 0 {
		goto G
	}
	E = ad
H:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	ae = E
	K = i
	af = h
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	ag = ae
	ah = K
	ai = af
M:
	bb = m.G1
	if bb == 0 {
		goto N
	}
	N = ag
	aj = d
	O = ah
O:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	bg = m.G1
	if bg == 0 {
		goto R
	}
	ak = O
S:
	G = ak
b:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 32
	ap = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+8))
	as = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bs = *(*int64)(unsafe.Add(a, uint32(f)+20))
	au = *(*int32)(unsafe.Add(a, uint32(f)+28))
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = aq
	d = av
	Q = ar
	R = as
	S = at
	P = bs
	w = au
	goto d
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = s
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 32
	m.StepsLeft = b
	return 0
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	g = aC
	goto f
g:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[61]))
	z = base.B2i32(U == 0)
	x = U
	e = T
	goto h
i:
	if z != 0 {
		X = z
		I = x
		goto o
	}
	A = 3338
	goto j
k:
	m.StepsLeft = b - 1
	aH = m.T0[x].(func(*base.Module, int32) int32)(m, 202)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		o = y
		p = d
		q = A
		r = x
		u = P
		s = w
		t = 0
		goto a
	}
	H = aH
	goto l
m:
	W = aJ
	goto n
p:
	Y = *(*int32)(unsafe.Add(a, uint32(y)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	l = Z
	n = Y
	k = base.I64_extend_i32_s(Z)
	goto q
r:
	m.StepsLeft = b - 1
	aM = Fn2251(m, k)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aN = m.G1
	if aN == aa {
		o = l
		p = d
		q = n
		r = I
		u = k
		s = w
		t = aa
		goto a
	}
	c = aM
	goto s
t:
	if c == 0 {
		goto U
	}
	if l != 0 {
		goto V
	}
W:
	aP = *(*int32)(unsafe.Add(a, uint32(n)+24))
	B = e + 12
	h = aP
	goto u
U:
	ae = l
	K = 7
	af = w
	goto K
V:
	base.MemoryFill(m, c, int32(0), l)
	goto W
v:
	m.StepsLeft = b - 1
	aR = m.T0[h].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, n, 0, c, 4126, B)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		o = B
		p = d
		q = n
		r = c
		u = k
		s = h
		t = 2
		goto a
	}
	i = aR
	goto w
x:
	aU = base.B2i32(i == 0)
	if i == 0 {
		ag = aU
		ah = i
		ai = h
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	C = base.B2i32(aV == 0)
	goto y
z:
	if C != 0 {
		ad = C
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	D = aX
	goto A
B:
	m.StepsLeft = b - 1
	aZ = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		o = D
		p = d
		q = i
		r = c
		u = k
		s = h
		t = 3
		goto a
	}
	J = aZ
	goto C
D:
	a2 = 28480488
	a3 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = a3 - J
	a4 = 28480524
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
	ab = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = ab
	ac = ab
	goto E
G:
	a7 = *(*int32)(unsafe.Add(a, _consts[57]))
	E = a7
	goto H
I:
	m.StepsLeft = b - 1
	m.T0[E].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		o = E
		p = d
		q = i
		r = c
		u = k
		s = h
		t = 4
		goto a
	}
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	G = K
	goto b
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L == F {
		G = F
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)+40))
	N = bc
	aj = L
	O = F
	goto O
P:
	m.StepsLeft = b - 1
	be = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, c, 18, e)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		o = N
		p = aj
		q = O
		r = c
		u = k
		s = ai
		t = 5
		goto a
	}
	goto Q
R:
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = bh
	goto S
T:
	m.G0 = e + 16
	m.StepsLeft = b
	return G
}
func Fn2888(m *base.Module, l0 int32) int32 {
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
	aq = Fn2299(m, r)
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
	aw = Fn2305(m, n)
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
	aA = Fn2305(m, 0)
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
	aE = *(*int32)(unsafe.Add(a, _consts[38]))
	t = base.B2i32(aE == 0)
	goto x
y:
	if t != 0 {
		P = t
		goto E
	}
	aG = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aL = 28480488
	aM = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aM - B
	aN = 28480524
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	N = aO - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = N
	O = N
	goto D
F:
	aQ = *(*int32)(unsafe.Add(a, _consts[57]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[38]))
	w = base.B2i32(aV == 0)
	goto N
O:
	if w != 0 {
		V = w
		goto U
	}
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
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
	a2 = 28480488
	a3 = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = a3 - D
	a4 = 28480524
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
	T = a5 - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = T
	U = T
	goto T
V:
	a7 = *(*int32)(unsafe.Add(a, _consts[57]))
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
func Fn3001(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2488(m, h, d)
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
	at = Fn3099(m, l, 1464, d)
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
	Fn2311(m, f, 25364901, r)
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
	Fn2488(m, h, d)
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
	Fn2311(m, f, 25261712, 0)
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
	Fn2488(m, h, d)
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
	aP = Fn2267(m, h, 52)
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
	Fn2488(m, h, d)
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
func Fn3221(m *base.Module, l0 int32, l1 int32) {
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
	Fn2245(m, o, x)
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
	Fn2242(m, d, c)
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
	aG = *(*int32)(unsafe.Add(a, _consts[38]))
	z = base.B2i32(aG == 0)
	goto v
w:
	if z != 0 {
		U = z
		goto C
	}
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aN = 28480488
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aO - F
	aP = 28480524
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	S = aQ - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = S
	T = S
	goto B
D:
	aS = *(*int32)(unsafe.Add(a, _consts[57]))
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
	aX = Fn2267(m, d, I)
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
func Fn3252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, al, am, an, ao, ap, j, aq, ar, as, at, au, d, s, O, E int32
	var P, av, aw, ax, ay, az, aA, aB, k, aC, Q, t, F, g, aD, R int32
	var S, aE, aF, aG, aH, aI, u, aJ, aK, aL, aM, G, H, l, T, aN int32
	var aO, aP, aQ, aR, aS, aT, U, aU, aV, I, J, aW, V, aX, aY, W int32
	var aZ, a0, a1, a2, a3, a4, a5, v, a6, a7, a8, X, a9, c, ba, Y int32
	var h, e, Z, n, aa, bb, ab, ac, bc, bd, ad, i, w, f, be, bf int32
	var bg, bh, bi, bj, ae, af, K, bk, ag, bl, bm, o, bn, bo, x, bp int32
	var bq, y, br, bs, bt, L, bu, bv, bw, bx, by, ah, ai, aj, ak, bz int32
	var bA, N, bB, bC, p, bD, z, A, B, C, D, bE, bF, bG, bH, bI int32
	var bJ, q, bK, bL, bM int32
	var bN int64
	_, _ = bv, bx
	r = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	d = l0
	s = l1
	O = r
	E = r
	P = r
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	k = r
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	F = O
	g = P
l:
	aD = m.G1
	R = 0
	if base.B2i32(aD == R)|base.B2i32(k == R) != 0 {
		goto m
	}
	c = F
n:
	ba = m.G1
	if ba == 0 {
		goto o
	}
	w = s
	f = E
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	K = w
r:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 1) != 0 {
		goto s
	}
t:
	bm = m.G1
	if bm == 0 {
		p = f
		goto b
	}
	o = K
d:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	x = d
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	y = x
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	L = o
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	ai = y
B:
	aj = ai
	ak = L
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	N = aj
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
G:
	p = f
b:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 20
	ap = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	au = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d = aq
	s = ar
	O = as
	E = au
	P = at
	goto h
c:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = D
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	m.StepsLeft = b
	return 0
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	k = aB
	goto j
k:
	Q = m.G0
	t = Q - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = l2
	F = Q
	g = t
	goto l
m:
	S = 0
	aE = m.G1
	if aE == 2 {
		goto I
	}
	G = d
	H = 25200559
	l = g
	T = S
J:
	aN = m.G1
	if aN == 2 {
		goto K
	}
	U = S
L:
	aU = m.G1
	if aU == 0 {
		goto M
	}
	J = T
N:
	aW = m.G1
	V = 0
	if base.B2i32(aW == V)|base.B2i32(U == V) != 0 {
		goto O
	}
	W = l
P:
	aZ = m.G1
	if aZ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a9 = m.G1
	if a9 == 1 {
		z = d
		A = s
		B = F
		C = E
		D = 0
		goto c
	}
	c = X
	goto n
I:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	aK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	G = aJ
	H = aK
	l = aL
	T = aM
	goto J
R:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 16
	X = 0
	goto e
K:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	U = aT
	goto L
M:
	aV = m.G0
	I = aV - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	J = I
	goto N
O:
	m.StepsLeft = b - 1
	aX = Fn2329(m, G, H, l)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto R
	}
	W = aX
	goto P
Q:
	m.G0 = J + 16
	X = W
	goto e
o:
	if c == 0 {
		goto S
	}
	Y = 0
	h = Y
	e = Y
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	Z = h + c
	m.StepsLeft = b - 1
	bN = Fn2455(m, Z, g+12)
	a = m.M
	b = m.StepsLeft
	n = base.I32_wrap_i64(bN)
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch aa - 184 {
	case 0:
		i = e
		goto a
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	if aa == 1 {
		i = e
		goto a
	}
	i = h + n
a:
	h = h + n
	e = i
	goto f
S:
	p = 0
	goto b
U:
	w = base.B2i32(d == 0)
	f = e
	goto p
T:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bb != 47 {
		i = e
		goto a
	}
	if n < 4 {
		i = e
		goto a
	}
	ab = h + n
	ac = ab + c
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(ac-2))))
	if bc != 42 {
		i = e
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(ac-1))))
	if bd == 47 {
		goto V
	}
	ad = e
W:
	h = h + n
	e = ad
	goto f
V:
	ad = ab
	goto W
q:
	if w != 0 {
		o = w
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bf) <= uint32(c) {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bg) <= uint32(c) {
		goto Y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(c) < uint32(bi)) {
		bj = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(c))) = bj
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
		p = f
		goto b
	}
X:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+552))
	af = base.B2i32(ae == 0)
	if ae == 0 {
		o = af
		goto d
	}
	K = af
	goto r
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	p = f
	goto b
s:
	m.StepsLeft = b - 1
	Fn2242(m, d, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bl = m.G1
	if bl == ag {
		z = d
		A = K
		B = c
		C = f
		D = ag
		goto c
	}
	goto t
u:
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	x = base.B2i32(bo == 0)
	goto v
w:
	if x != 0 {
		aj = x
		ak = o
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, _consts[45]))
	y = bq
	goto x
y:
	m.StepsLeft = b - 1
	bs = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		z = y
		A = o
		B = c
		C = f
		D = 2
		goto c
	}
	L = bs
	goto z
A:
	bv = 28480488
	bw = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = bw - L
	bx = 28480524
	by = *(*int32)(unsafe.Add(a, _consts[46]))
	ah = by - 1
	*(*int32)(unsafe.Add(a, _consts[46])) = ah
	ai = ah
	goto B
D:
	bA = *(*int32)(unsafe.Add(a, _consts[57]))
	N = bA
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = N
		A = ak
		B = c
		C = f
		D = 3
		goto c
	}
	goto G
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return p
}
func Fn3319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	aa = int32(*(*uint8)(unsafe.Add(b, uint32(Z)+uint32(_consts[62]))))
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
	C = int32(*(*uint8)(unsafe.Add(b, uint32(B)+uint32(_consts[62]))))
	Y = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	D = int32(*(*uint8)(unsafe.Add(b, uint32(Y)+uint32(_consts[62]))))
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
	ae = int32(*(*uint8)(unsafe.Add(b, uint32(ad)+uint32(_consts[62]))))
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
	L = int32(*(*uint8)(unsafe.Add(b, uint32(K)+uint32(_consts[62]))))
	ac = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	N = int32(*(*uint8)(unsafe.Add(b, uint32(ac)+uint32(_consts[62]))))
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
	T = int32(*(*uint8)(unsafe.Add(b, uint32(l)+uint32(_consts[63]))))
	if u == T {
		goto A
	}
	ai = int32(*(*uint8)(unsafe.Add(b, uint32(u)+uint32(_consts[62]))))
	aj = int32(*(*uint8)(unsafe.Add(b, uint32(T)+uint32(_consts[62]))))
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
	U = int32(*(*uint8)(unsafe.Add(b, uint32(n)+uint32(_consts[64]))))
	if v == U {
		goto C
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(v)+uint32(_consts[62]))))
	al = int32(*(*uint8)(unsafe.Add(b, uint32(U)+uint32(_consts[62]))))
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
	V = int32(*(*uint8)(unsafe.Add(b, uint32(o)+uint32(_consts[65]))))
	if w == V {
		goto E
	}
	am = int32(*(*uint8)(unsafe.Add(b, uint32(w)+uint32(_consts[62]))))
	an = int32(*(*uint8)(unsafe.Add(b, uint32(V)+uint32(_consts[62]))))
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
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(t)+uint32(_consts[62]))))
	ah = int32(*(*uint8)(unsafe.Add(b, uint32(R)+uint32(_consts[62]))))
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
func Fn3459(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aP, aQ, aR, aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var k, H, T, I, U, t, V, u, v, a3, a4, a5, a6, a7, a8, a9 int32
	var J, ba, bb, W, X, Y, g, w, c, p, bc, l, K, bd, be, Z int32
	var aa, ab, ac, n, ad, ae, af, x, bf, L, ag, ah, N, ai, bg, aj int32
	var bh, bi, y, z, o, bj, ak, al, bk, bl, q, bm, am, A, an, ao int32
	var ap, aq, ar, bn, B, h, C, D, E, bo, bp, O, bq, as, P, Q int32
	var br, at, au, av, aw, i, F, ax, bs, ay, r, s, bt, az, bu, bv int32
	var aA, bw, R, bx, by, aB, bz, bA, aC, aD, bB, bC, aE, bD, aF, G int32
	var bE, aG, j, bF, aH, aI, aJ, aK, aL, aM, aN, aO, bG, bH, bI, bJ int32
	var bK, bL, e, bM, bN, bO int32
	var S int64
	f = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	k = l0
	H = l1
	T = f
	I = f
	U = f
	t = f
	V = f
	u = f
	v = f
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	J = f
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	g = H
	w = T
	c = U
	p = V
k:
	bc = m.G1
	if bc == 0 {
		goto l
	}
	aa = w
	ab = I
	ac = v
m:
	n = aa
	ad = ab
	ae = t
	af = u
	x = ac
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto o
	}
	y = ad
	z = ae
	o = af
p:
	bj = m.G1
	ak = 0
	if base.B2i32(bj == ak)|base.B2i32(J == ak) != 0 {
		goto q
	}
	q = z
r:
	bm = m.G1
	if bm == 0 {
		goto s
	}
	ap = y
	aq = q
	ar = o
t:
	bn = m.G1
	if bn == 0 {
		goto u
	}
	B = n
	h = ap
	C = aq
	D = ar
	E = x
b:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	O = g
w:
	bq = m.G1
	if bq == 0 {
		goto x
	}
	at = k
	au = O
	av = B
y:
	aw = at
	i = au
	F = av
	ax = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = m.G1
	if bs == 0 {
		goto A
	}
	r = aw
	s = ax
B:
	bt = m.G1
	if r != 0 {
		goto C
	}
	az = 1
D:
	if az != 0 {
		goto E
	}
	aB = r
F:
	bz = m.G1
	if bz == 0 {
		goto G
	}
	aC = aB
H:
	aD = aC
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
c:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	aF = s
L:
	G = aF
d:
	bE = m.G1
	if bE != 0 {
		goto M
	}
	aG = 1
N:
	j = aG
a:
	bF = m.G1
	if bF == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aU
	H = a2
	T = aV
	I = aW
	U = aX
	t = aY
	V = aZ
	u = a0
	v = a1
	goto g
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aO
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aN
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 36
	m.StepsLeft = b
	return 0
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	J = a9
	goto i
j:
	bb = m.G0
	W = bb - 32
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(H)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+16))
	g = X
	w = base.B2i32(X|Y == 0)
	c = W
	p = Y
	goto k
l:
	if w != 0 {
		B = w
		h = I
		C = t
		D = u
		E = v
		goto b
	}
	l = 0
	if g == l {
		j = l
		goto a
	}
	if p == 0 {
		j = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if K != bd {
		j = l
		goto a
	}
	be = base.B2i32(K <= 0)
	if K <= 0 {
		B = be
		h = l
		C = t
		D = u
		E = v
		goto b
	}
	Z = 0
	aa = Z
	ab = l
	ac = Z
	goto m
o:
	L = g + n
	ag = 16
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(L+ag))))
	N = n + p
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(N+ag))))
	bg = base.B2i32(ah != ai)
	if ah != ai {
		ap = bg
		aq = L
		ar = N
		goto t
	}
	aj = 8
	bh = *(*int32)(unsafe.Add(a, uint32(N+aj)))
	bi = *(*int32)(unsafe.Add(a, uint32(L+aj)))
	y = 0
	z = bi
	o = bh
	goto p
q:
	al = 0
	m.StepsLeft = b - 1
	bk = Fn3283(m, al, z, o, -1)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		aH = k
		aI = g
		aJ = n
		aK = y
		aL = z
		aM = o
		aN = x
		aO = al
		goto e
	}
	q = bk
	goto r
s:
	if q != 0 {
		j = y
		goto a
	}
	am = n + 16
	A = x + 1
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = base.B2i32(an <= A)
	if an <= A {
		B = am
		h = ao
		C = q
		D = o
		E = A
		goto b
	}
	n = am
	ad = ao
	ae = q
	af = o
	x = A
	goto n
u:
	j = 0
	goto a
v:
	bp = int32(*(*int16)(unsafe.Add(a, uint32(k)+32)))
	O = base.B2i32(0 <= bp)
	goto w
x:
	if O != 0 {
		G = h
		goto d
	}
	S = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	as = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 1519
	P = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if P == as {
		G = h
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	br = base.B2i32(Q <= 0)
	if Q <= 0 {
		G = h
		goto d
	}
	at = br
	au = Q
	av = P + 8
	goto y
A:
	ay = *(*int32)(unsafe.Add(a, uint32(F)))
	r = base.B2i32(ay == 0)
	s = ay
	goto B
C:
	az = bt
	goto D
E:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(J == 1) != 0 {
		goto P
	}
	R = r
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	aB = R
	goto F
P:
	m.StepsLeft = b - 1
	bv = Fn2466(m, c, s)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bw = m.G1
	if bw == aA {
		aH = r
		aI = i
		aJ = F
		aK = s
		aL = C
		aM = D
		aN = E
		aO = aA
		goto e
	}
	R = bv
	goto Q
R:
	if R != 0 {
		goto c
	}
	by = base.B2i32(1 < i)
	if 1 < i {
		aD = by
		goto I
	}
	goto c
G:
	bA = base.B2i32(i < 2)
	if i < 2 {
		goto c
	}
	aC = bA
	goto H
J:
	aw = aD
	i = i - 1
	F = F + 16
	ax = s
	goto z
K:
	aE = 0
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if bD != 0 {
		j = aE
		goto a
	}
	aF = aE
	goto L
M:
	aG = G
	goto N
O:
	m.G0 = c + 32
	m.StepsLeft = b
	return j
}
func Fn3783(m *base.Module, l0 int32) int32 {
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
	aW = Fn3786(m, w, s)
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
func Fn3806(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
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
	bx = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bB = Fn2247(m)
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
	bF = Fn2254(m, z, I)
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
func Fn4022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn4023(m, t, e, h)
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
	Fn4023(m, v, e, h)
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
	L = 27745444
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
	aw = Fn11093(m)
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
	bO = Fn5613(m, Y, V, W, L)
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
	Fn4023(m, Q, e, h)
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
	Fn5800(m, O, p)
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
	cq = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = cq
	aj = R
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25349837, aj)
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
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bz, bA, bB, bC, bD, o, bE, bF, bG, bH, bI, bJ, h, d, c int32
	var aK, I, aL, bK, bL, bM, bN, bO, bP, bQ, i, bR, bS, aM, C, p int32
	var bT, ae, af, J, j, bU, aN, ag, bV, aO, bW, bX, D, bY, bZ, K int32
	var b0, E, b1, b2, b3, b4, b5, q, b6, b7, b8, b9, ca, cb, k, L int32
	var aP, aQ, ah, ai, cc, cd, ce, cf, cg, ch, ci, aj, cj, aR, aS, ak int32
	var r, ck, aT, cl, cm, f, cn, al, aU, co, aV, am, an, ao, cp, aW int32
	var cq, aX, cr, cs, aY, aZ, ap, aq, ar, as, ct, a0, cu, cv, cw, a1 int32
	var a2, a3, a4, a5, cx, cy, cz, cA, cB, cC, s, cD, cE, cF, a6, a7 int32
	var cG, at, cH, l, cI, a8, au, cJ, cK, cL, N, O, F, a9, cM, cN int32
	var P, cO, G, cP, cQ, cR, cS, cT, t, cU, cV, cW, cX, cY, cZ, n int32
	var Q, ba, bb, av, aw, c0, c1, c2, c3, c4, c5, c6, ax, c7, bc, bd int32
	var ay, u, c8, be, c9, da, g, db, az, bf, dc, bg, aA, aB, aC, dd int32
	var bh, de, bi, df, dg, bj, bk, aD, aE, aF, aG, dh, bl, di, dj, dk int32
	var bm, bn, bo, bp, bq, dl, dm, dn, do, dp, dq, v, dr, ds, dt, br int32
	var du, e, dv, bs, aH, bt, aI, dw, R, aJ, dx, bu, bv, dy, bw, dz int32
	var dA, bx, by, S, T, U, V, dB, dC, dD, W, X, Y, Z, dE, aa int32
	var ab, ac, ad, dF, dG, dH, w, x, y, z, A, dI, dJ, dK, dL, dM int32
	var dN, B, dO, dP, dQ int32
	H = 0
	bz = m.G1
	if bz == 2 {
		goto j
	}
	h = l0
	d = l1
	c = l2
	aK = H
	I = H
	aL = H
k:
	bK = m.G1
	if bK == 2 {
		goto l
	}
	i = H
m:
	bR = m.G1
	if bR == 0 {
		goto n
	}
	C = aK
	p = aL
o:
	bT = m.G1
	if bT == 0 {
		goto p
	}
	J = C
	j = I
q:
	bU = m.G1
	if J != 0 {
		goto r
	}
	aN = 1
s:
	ag = 0
	bV = m.G1
	if base.B2i32(bV == ag)|base.B2i32(i == ag) != 0 {
		goto t
	}
	aO = ag
u:
	if aO != 0 {
		goto v
	}
w:
	bX = m.G1
	if bX != 0 {
		goto x
	}
	D = base.B2i32(h != 1)
y:
	bY = m.G1
	if bY == 0 {
		goto z
	}
	K = h
A:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	at = K
C:
	cH = m.G1
	if cH == 0 {
		W = at
		X = d
		Y = D
		Z = j
		goto b
	}
	l = at
D:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	au = D
F:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	N = j
H:
	O = l
	F = d
	a9 = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = m.G1
	if cM == 0 {
		goto J
	}
	P = a9
K:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 3) != 0 {
		goto L
	}
	e = P
M:
	dv = m.G1
	if dv == 0 {
		goto N
	}
	bt = O
	aI = F
O:
	dw = m.G1
	if dw == 0 {
		goto P
	}
	S = bt
	T = aI
	U = e
	V = N
Q:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(i == 4) != 0 {
		goto R
	}
S:
	dD = m.G1
	if dD == 0 {
		goto T
	}
U:
	W = S
	X = T
	Y = U
	Z = V
b:
	dE = m.G1
	if dE == 0 {
		goto V
	}
	aa = W
	ab = X
	ac = Y
	ad = Z
c:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
X:
	dH = m.G1
	if dH == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 24
	bD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = bE
	d = bJ
	c = bF
	aK = bG
	I = bH
	aL = bI
	goto k
a:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = A
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 24
	m.StepsLeft = b
	return 0
l:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	i = bQ
	goto m
n:
	bS = m.G0
	aM = bS - 16
	m.G0 = aM
	C = base.B2i32(c == 0)
	p = aM
	goto o
p:
	if C != 0 {
		aa = h
		ab = d
		ac = C
		ad = I
		goto c
	}
	if c&3 != 0 {
		aa = h
		ab = d
		ac = C
		ad = I
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	af = ae & 2048
	if af != 0 {
		aa = h
		ab = d
		ac = ae
		ad = af
		goto c
	}
	J = base.B2i32(ae&16415 != 16389)
	j = af
	goto q
r:
	aN = bU
	goto s
t:
	aO = aN
	goto u
v:
	m.StepsLeft = b - 1
	Fn9517(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		w = h
		x = d
		y = J
		z = j
		A = 0
		goto a
	}
	goto w
x:
	D = J
	goto y
z:
	if D != 0 {
		l = h
		goto D
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	K = bZ
	goto A
B:
	E = 0
	b1 = m.G1
	if b1 == 2 {
		goto Z
	}
	k = c
	L = K
	aP = E
	aQ = E
	ah = E
	ai = E
aa:
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	aj = E
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	ak = aP
	r = aQ
ae:
	ck = m.G1
	aT = 0
	if base.B2i32(ck == aT)|base.B2i32(aj == aT) != 0 {
		goto af
	}
	f = L
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	am = ak
	an = ah
	ao = ai
ai:
	cp = m.G1
	if cp == 0 {
		goto aj
	}
	ap = f
	aq = am
	ar = an
	as = ao
ak:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(aj == 1) != 0 {
		goto al
	}
am:
	cv = m.G1
	if cv == 0 {
		goto an
	}
d:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a7 = 1
	cG = m.G1
	if cG == a7 {
		w = K
		x = d
		y = D
		z = j
		A = a7
		goto a
	}
	at = a6
	goto C
Z:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 24
	b5 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = b6
	L = cb
	aP = b7
	aQ = b8
	ah = b9
	ai = ca
	goto aa
f:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a5
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a4
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	a6 = 0
	goto e
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aj = ci
	goto ac
ad:
	aR = m.G0
	aS = aR - 16
	m.G0 = aS
	ak = aR
	r = aS
	goto ae
af:
	m.StepsLeft = b - 1
	cl = Fn7622(m, L, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		a1 = L
		a2 = ak
		a3 = ah
		a4 = ai
		a5 = 0
		goto f
	}
	f = cl
	goto ag
ah:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = al & 8192
	if aU != 0 {
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aV = co
aq:
	am = base.B2i32(aV <= 0)
	an = al
	ao = aU
	goto ai
ap:
	aV = int32(uint32(al)>>15) & 127
	goto aq
aj:
	if am != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW&8192 != 0 {
		goto ar
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k+12)))
	aX = cq
as:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = f
	if ao != 0 {
		goto at
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f+20)))
	cs = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aY = cr
	aZ = cs
au:
	ap = base.B2i32(k == f)
	aq = aX
	ar = aZ
	as = aY
	goto ak
ar:
	aX = int32(uint32(aW)>>15) & 127
	goto as
at:
	aY = f + 12
	aZ = int32(uint32(an)>>15) & 127
	goto au
al:
	m.StepsLeft = b - 1
	Fn4037(m, k, aq, 0, as, ar, ap)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cu = m.G1
	if cu == a0 {
		a1 = ap
		a2 = aq
		a3 = ar
		a4 = as
		a5 = a0
		goto f
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 12
	goto d
ao:
	m.G0 = r + 16
	a6 = k
	goto e
E:
	a8 = base.B2i32(l < 2)
	if l < 2 {
		W = l
		X = d
		Y = a8
		Z = j
		goto b
	}
	au = a8
	goto F
G:
	m.StepsLeft = b - 1
	cK = Fn3964(m, 0, l)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		w = l
		x = d
		y = au
		z = j
		A = 2
		goto a
	}
	N = cK
	goto H
J:
	cN = *(*int32)(unsafe.Add(a, uint32(F)))
	P = cN
	goto K
L:
	G = 0
	cP = m.G1
	if cP == 2 {
		goto av
	}
	n = N
	Q = P
	ba = G
	bb = G
	av = G
	aw = G
aw:
	c0 = m.G1
	if c0 == 2 {
		goto ax
	}
	ax = G
ay:
	c7 = m.G1
	if c7 == 0 {
		goto az
	}
	ay = ba
	u = bb
aA:
	c8 = m.G1
	be = 0
	if base.B2i32(c8 == be)|base.B2i32(ax == be) != 0 {
		goto aB
	}
	g = Q
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	aA = ay
	aB = av
	aC = aw
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	aD = g
	aE = aA
	aF = aB
	aG = aC
aG:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(ax == 1) != 0 {
		goto aH
	}
aI:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
g:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	du = m.G1
	if du == 1 {
		w = O
		x = F
		y = P
		z = N
		A = 3
		goto a
	}
	e = br
	goto M
av:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(t)))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	n = cU
	Q = cZ
	ba = cV
	bb = cW
	av = cX
	aw = cY
	goto aw
i:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = bq
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = bo
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = bp
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 24
	br = 0
	goto h
ax:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ax = c6
	goto ay
az:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	ay = bc
	u = bd
	goto aA
aB:
	m.StepsLeft = b - 1
	c9 = Fn7622(m, Q, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bm = Q
		bn = ay
		bo = av
		bp = aw
		bq = 0
		goto i
	}
	g = c9
	goto aC
aD:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = az & 8192
	if bf != 0 {
		goto aL
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bg = dc
aM:
	aA = base.B2i32(bg <= 0)
	aB = az
	aC = bf
	goto aE
aL:
	bg = int32(uint32(az)>>15) & 127
	goto aM
aF:
	if aA != 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if bh&8192 != 0 {
		goto aN
	}
	de = *(*int32)(unsafe.Add(a, uint32(n+12)))
	bi = de
aO:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = g
	if aC != 0 {
		goto aP
	}
	df = *(*int32)(unsafe.Add(a, uint32(g+20)))
	dg = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bj = df
	bk = dg
aQ:
	aD = base.B2i32(n == g)
	aE = bi
	aF = bk
	aG = bj
	goto aG
aN:
	bi = int32(uint32(bh)>>15) & 127
	goto aO
aP:
	bj = g + 12
	bk = int32(uint32(aB)>>15) & 127
	goto aQ
aH:
	m.StepsLeft = b - 1
	Fn4037(m, n, aE, 0, aG, aF, aD)
	a = m.M
	b = m.StepsLeft
	bl = 1
	di = m.G1
	if di == bl {
		bm = aD
		bn = aE
		bo = aF
		bp = aG
		bq = bl
		goto i
	}
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	goto g
aK:
	m.G0 = u + 16
	br = n
	goto h
N:
	bs = F + 4
	aH = O - 1
	if aH != 0 {
		O = aH
		F = bs
		a9 = e
		goto I
	}
	bt = aH
	aI = bs
	goto O
P:
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	aJ = R & 8192
	if aJ != 0 {
		goto aR
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bu = dx
aS:
	if bu <= 0 {
		W = R
		X = aI
		Y = e
		Z = aJ
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&8192 != 0 {
		goto aT
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bw = dy
aU:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	if aJ != 0 {
		goto aV
	}
	dz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	dA = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bx = dz
	by = dA
aW:
	S = by
	T = bw
	U = base.B2i32(c == e)
	V = bx
	goto Q
aR:
	bu = int32(uint32(R)>>15) & 127
	goto aS
aT:
	bw = int32(uint32(bv)>>15) & 127
	goto aU
aV:
	bx = e + 12
	by = int32(uint32(R)>>15) & 127
	goto aW
R:
	m.StepsLeft = b - 1
	Fn4037(m, c, T, 0, V, S, U)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		w = S
		x = T
		y = U
		z = V
		A = 4
		goto a
	}
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	goto U
V:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
W:
	m.StepsLeft = b - 1
	Fn5180(m, c)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		w = aa
		x = ab
		y = ac
		z = ad
		A = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	az = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = az
	by = *(*int32)(unsafe.Add(a, uint32(az+8)))
	m.StepsLeft = b - 1
	bz = Fn10781(m, by)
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
	aA = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aA
	bC = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	m.StepsLeft = b - 1
	aB = Fn10805(m, bC)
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
	bF = Fn9954(m, D)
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
	ae = 2022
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
	b0 = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	af = b0
	goto Z
aa:
	m.StepsLeft = b - 1
	b2 = Fn4870(m, F, ab, ac, ad, ae, af)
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
	cl = Fn7407(m, u)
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
	cy = Fn11033(m, N)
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
	cT = Fn10800(m, O, as, at)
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
	Fn5210(m, av)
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
func Fn4254(m *base.Module, l0 int32, l1 int32) int32 {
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
	bN = *(*int32)(unsafe.Add(a, _consts[2]))
	T = bN
	an = aT
	F = aT - aS
	x = aR
	goto s
t:
	ao = 1
	m.StepsLeft = b - 1
	bP = Fn4174(m, T, ao, ao)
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
	el = Fn4234(m, d)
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
	J = 25273388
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
	ck = Fn10976(m)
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
	co = Fn11098(m, X)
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
	ct = Fn5044(m, 0, Y, Z, J, y)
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
	cw = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = as
	cx = *(*int32)(unsafe.Add(a, _consts[67]))
	at = cw
	au = cx
	av = i + 12
	goto at
au:
	a4 = 1
	m.StepsLeft = b - 1
	cz = Fn10953(m, at, au, a4, av)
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
	bc = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bc
	c6 = *(*int32)(unsafe.Add(a, _consts[68]))
	ac = bc
	ad = c6
	aE = aD
	goto aB
aC:
	m.StepsLeft = b - 1
	c8 = Fn5601(m, ac, ad, 4, 20)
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
	Fn10560(m, j)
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
	Fn7386(m, ag, ah, bm)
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
	dQ = Fn10834(m, aL, aJ, aM, n)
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
	d5 = Fn4255(m, B, C)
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
	d8 = Fn4193(m, aj)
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
func Fn4305(m *base.Module, l0 int32) {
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
	Fn5669(m, n)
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
	Fn5669(m, o)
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
	Fn5669(m, p)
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
	Fn5669(m, q)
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
	Fn5669(m, r)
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
	Fn5669(m, s)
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
	Fn5669(m, t)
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
	Fn5669(m, u)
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
	Fn5669(m, v)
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
	Fn5669(m, w)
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
	al = *(*int32)(unsafe.Add(a, _consts[69]))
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
	bZ = Fn5582(m, J)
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
	I = Fn11093(m)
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
	bY = *(*int32)(unsafe.Add(a, _consts[70]))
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
	b4 = Fn9404(m, j, 2807, N)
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
	Fn5669(m, y)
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
	Fn5669(m, z)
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
	az = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cL = Fn5582(m, V)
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
	U = Fn11093(m)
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
	cK = *(*int32)(unsafe.Add(a, _consts[70]))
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
	cQ = Fn9404(m, A, 2805, Y)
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
func Fn4316(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = Fn9383(m, x, n, o)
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
	bp = *(*int32)(unsafe.Add(a, _consts[69]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[71]))
	ax = *(*int32)(unsafe.Add(a, _consts[69]))
	if ax != 0 {
		E = ax
		goto i
	}
	m.StepsLeft = b - 1
	ay = Fn11093(m)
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
	aF = *(*int32)(unsafe.Add(a, _consts[69]))
	if aF != 0 {
		ad = aF
		goto j
	}
	m.StepsLeft = b - 1
	aG = Fn11093(m)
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
	Fn11437(m, ae, G, af, af, D)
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
	b8 = Fn9383(m, K, q, r)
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
	cd = Fn4347(m, ah, c, e, Q)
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
	cj = *(*int32)(unsafe.Add(a, _consts[69]))
	if cj != 0 {
		T = t
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn10052(m, f, aR)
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
	Fn10034(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto ap
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return T
}
func Fn4416(m *base.Module, l0 int32, l1 int32) {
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
	am = *(*int32)(unsafe.Add(a, _consts[69]))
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
	bg = Fn5582(m, Y)
	a = m.M
	b = m.StepsLeft
	w = bg
T:
	x = 0
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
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
	X = Fn11093(m)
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
	bf = *(*int32)(unsafe.Add(a, _consts[70]))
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
	as = *(*int32)(unsafe.Add(a, _consts[69]))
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
	bw = Fn5582(m, ab)
	a = m.M
	b = m.StepsLeft
	B = bw
ac:
	C = 0
	by = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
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
	aa = Fn11093(m)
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
	bv = *(*int32)(unsafe.Add(a, _consts[70]))
	if bv == 0 {
		goto ad
	}
	goto ab
r:
	m.StepsLeft = b - 1
	bI = Fn4417(m, c, l)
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
	bS = Fn9386(m, H, g, af)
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
	bX = Fn3984(m, u, g)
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
	Fn4416(m, aj, e)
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
func Fn4562(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bl, bm, bn, bo, bp, q, bq, br, bs, bt, bu, d, aC, aa, aD int32
	var B, bv, bw, bx, by, bz, bA, bB, h, bC, bD, aE, bE, C, c, bF int32
	var D, bG, aF, r, bH, bI, bJ, bK, bL, E, bM, bN, bO, bP, F, aG int32
	var aH, aI, bQ, bR, bS, bT, bU, bV, bW, aJ, bX, bY, ab, aK, aL, aM int32
	var aN, aO, bZ, G, b0, aP, H, aQ, I, b1, aR, b2, aS, aT, aU, aV int32
	var aW, b3, ac, ad, b4, aX, ae, b5, b6, b7, b8, b9, ca, cb, cc, J int32
	var cd, ce, cf, cg, aY, ch, aZ, K, L, ci, N, a0, O, P, af, cj int32
	var ck, a1, cl, ag, cm, a2, a3, a4, a5, ah, e, Q, cn, co, f, cp int32
	var a6, cq, cr, ai, cs, a7, ct, s, cu, a8, cv, cw, cx, aj, cy, a9 int32
	var cz, ba, cA, ak, R, cB, bb, al, bc, S, cC, cD, T, am, an, ao int32
	var cE, cF, cG, U, bd, t, u, cH, cI, cJ, v, cK, cL, cM, ap, cN int32
	var aq, cO, V, cP, cQ, cR, cS, cT, w, cU, cV, cW, cX, cY, x, i int32
	var be, bf, ar, cZ, c0, c1, c2, c3, c4, c5, W, c6, c7, bg, c8, c9 int32
	var as, g, da, X, db, bh, dc, dd, Y, de, df, Z, dg, dh, bi, di int32
	var at, dj, dk, dl, au, av, aw, dm, bj, dn, do, dp, ax, ay, az, aA int32
	var aB, dq, dr, ds, dt, du, dv, y, dw, dx, dy, dz, dA, bk, z, dB int32
	var j, k, l, n, o, dC, dD, dE, dF, dG, dH, A, dI, dJ, dK int32
	_ = dn
	p = 0
	bl = m.G1
	if bl == 2 {
		goto l
	}
	d = l0
	aC = p
	aa = p
	aD = p
	B = p
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	h = p
o:
	bC = m.G1
	if bC == 0 {
		goto p
	}
	C = aC
	c = aD
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	D = C
s:
	bG = m.G1
	aF = 0
	if base.B2i32(bG == aF)|base.B2i32(h == aF) != 0 {
		goto t
	}
u:
	aY = D
v:
	ch = m.G1
	if ch == 0 {
		goto w
	}
	K = aY
	L = aa
x:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	O = K
	P = L
	af = B
z:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ag = P
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	a4 = O
	a5 = ag
D:
	ah = a4
	e = a5
	Q = af
d:
	cn = m.G1
	if cn == 0 {
		goto E
	}
	s = ah
F:
	cu = m.G1
	if s != 0 {
		goto G
	}
	a8 = 1
H:
	if a8 != 0 {
		goto I
	}
	a9 = s
J:
	cz = m.G1
	if cz == 0 {
		goto K
	}
	ak = a9
	R = Q
L:
	cB = m.G1
	if cB == 0 {
		goto M
	}
	T = d
	am = ak
	an = e
	ao = R
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
	U = T
	bd = am
	t = an
	u = ao
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
	v = bd
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	ap = t
V:
	cN = m.G1
	if cN == 0 {
		goto W
	}
	aq = U
X:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	dA = m.G1
	if dA != 0 {
		goto aa
	}
	bk = 0
ab:
	z = bk
b:
	dB = m.G1
	if dB == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = bq
	aC = bu
	aa = bt
	aD = br
	B = bs
	goto m
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = o
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
	m.StepsLeft = b
	return 0
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	h = bB
	goto o
p:
	bD = m.G0
	aE = bD - 32
	m.G0 = aE
	bE = *(*int32)(unsafe.Add(a, _consts[69]))
	C = bE
	c = aE
	goto q
r:
	if C != 0 {
		aY = C
		goto v
	}
	D = c + 24
	goto s
t:
	r = 0
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	F = D
	aG = r
	aH = r
	aI = r
ae:
	bQ = m.G1
	if bQ == 2 {
		goto af
	}
	aJ = r
ag:
	bX = m.G1
	if bX == 0 {
		goto ah
	}
	aP = r
	H = aG
	aQ = aH
	I = aI
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	ad = aQ
ak:
	b4 = m.G1
	aX = 0
	if base.B2i32(b4 == aX)|base.B2i32(aJ == aX) != 0 {
		goto al
	}
e:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
f:
	cg = m.G1
	if cg == 1 {
		j = d
		k = D
		l = aa
		n = B
		o = 0
		goto a
	}
	goto u
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 16
	bL = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bM
	aG = bP
	aH = bN
	aI = bO
	goto ae
an:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ae
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = F
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = H
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	goto f
af:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aJ = bW
	goto ag
ah:
	bY = m.G0
	ab = bY - 16
	m.G0 = ab
	aK = *(*int32)(unsafe.Add(a, _consts[71]))
	aL = *(*int32)(unsafe.Add(a, _consts[69]))
	if aL != 0 {
		G = aL
		goto g
	}
	m.StepsLeft = b - 1
	aM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aM
	aN = 0
	aO = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	if aO == aN {
		G = aN
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	G = bZ
g:
	b0 = *(*int32)(unsafe.Add(a, uint32(aK+44)))
	aP = base.B2i32(G != b0)
	H = ab
	aQ = G
	I = aK
	goto ai
aj:
	if aP == 0 {
		goto ao
	}
	aT = *(*int32)(unsafe.Add(a, _consts[69]))
	if aT != 0 {
		ac = aT
		goto h
	}
	m.StepsLeft = b - 1
	aU = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aU
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(aU+28)))
	if aW == aV {
		ac = aV
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	ac = b3
h:
	ad = ac
	goto ak
ao:
	aR = I + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	goto e
al:
	ae = 0
	m.StepsLeft = b - 1
	Fn11437(m, ad, I, ae, ae, F)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto an
	}
	goto e
am:
	m.G0 = H + 16
	goto f
w:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	K = base.B2i32(d == aZ)
	L = -1
	goto x
y:
	if K != 0 {
		ah = K
		e = L
		Q = B
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[74]))
	a0 = base.B2i32(N == 0)
	if N == 0 {
		ah = N
		e = L
		Q = a0
		goto d
	}
	O = N
	P = c + 28
	af = a0
	goto z
A:
	m.StepsLeft = b - 1
	ck = Fn9383(m, O, d, P)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cl = m.G1
	if cl == a1 {
		j = d
		k = O
		l = P
		n = af
		o = a1
		goto a
	}
	ag = ck
	goto B
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ag != 0 {
		goto ap
	}
	a3 = -1
aq:
	a4 = a2
	a5 = a3
	goto D
ap:
	a3 = a2
	goto aq
E:
	co = *(*int32)(unsafe.Add(a, _consts[69]))
	if co == 0 {
		goto ar
	}
as:
	s = base.B2i32(0 <= e)
	goto F
ar:
	f = *(*int32)(unsafe.Add(a, _consts[71]))
	cp = *(*int32)(unsafe.Add(a, uint32(f+184)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if cp != a6 {
		goto i
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f+188)))
	cr = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cq != cr {
		goto i
	}
	m.StepsLeft = b - 1
	Fn10052(m, f, a6)
	a = m.M
	b = m.StepsLeft
i:
	ai = f + 48
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	a7 = cs - 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7
	*(*int32)(unsafe.Add(a, uint32(c+24))) = a7
	ct = *(*int32)(unsafe.Add(a, uint32(ai)))
	if ct == 0 {
		goto at
	}
au:
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10034(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto au
G:
	a8 = cu
	goto H
I:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto av
	}
	aj = s
aw:
	cy = m.G1
	if cy == 0 {
		z = aj
		goto b
	}
	a9 = aj
	goto J
av:
	m.StepsLeft = b - 1
	cw = Fn4564(m, d)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		j = d
		k = s
		l = e
		n = Q
		o = 2
		goto a
	}
	aj = cw
	goto aw
K:
	ba = e & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[28]))
	ak = ba
	R = base.B2i32(cA <= ba)
	goto L
M:
	if R == 0 {
		goto ax
	}
	bc = R
ay:
	S = 2147483647
	cC = base.B2i32(e == S)
	if e == S {
		z = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	cD = *(*int32)(unsafe.Add(a, _consts[3]))
	T = cD
	am = S
	an = cC
	ao = bc
	goto N
ax:
	bb = ak << 4
	al = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[29])))
	if al != 0 {
		U = d
		bd = bb + 28494660
		t = e
		u = al
		goto R
	}
	bc = al
	goto ay
O:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25289609, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = T
		k = am
		l = an
		n = ao
		o = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cI = *(*int32)(unsafe.Add(a, uint32(u+68)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI&16777215<<4)+uint32(_consts[73])))
	if cJ == 0 {
		v = t
		goto T
	}
	z = t
	goto b
U:
	m.StepsLeft = b - 1
	cL = Fn4560(m, u)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		j = U
		k = v
		l = t
		n = u
		o = 4
		goto a
	}
	ap = cL
	goto V
W:
	if 0 <= ap {
		z = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	aq = c + 16
	goto X
Y:
	V = 0
	cP = m.G1
	if cP == 2 {
		goto az
	}
	x = 25293223
	i = aq
	be = V
	bf = V
	ar = V
aA:
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	W = V
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	as = be
	g = bf
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	X = as
aG:
	db = m.G1
	bh = 0
	if base.B2i32(db == bh)|base.B2i32(W == bh) != 0 {
		goto aH
	}
	Y = X
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	Z = ar
aK:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(W == 1) != 0 {
		goto aL
	}
	at = i
aM:
	dj = m.G1
	if dj == 0 {
		goto aN
	}
	au = x
	av = at
	aw = Y
aO:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(W == 2) != 0 {
		goto aP
	}
j:
	dp = m.G1
	if dp == 0 {
		goto aQ
	}
k:
	dz = m.G1
	if dz == 1 {
		j = aq
		k = v
		l = ap
		n = u
		o = 5
		goto a
	}
	goto Z
az:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 20
	cT = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(w)))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = cU
	i = cY
	be = cV
	bf = cW
	ar = cX
	goto aA
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aB
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aA
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	goto k
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	W = c5
	goto aC
aD:
	c7 = m.G0
	bg = c7 - 16
	m.G0 = bg
	m.StepsLeft = b - 1
	c8 = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	as = base.B2i32(c9 == 2)
	g = bg
	goto aE
aF:
	if as != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	X = g + 8
	goto aG
aH:
	m.StepsLeft = b - 1
	dc = Fn11098(m, X)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ax = x
		ay = i
		az = X
		aA = ar
		aB = 0
		goto c
	}
	Y = dc
	goto aI
aJ:
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = df
	goto aK
aL:
	m.StepsLeft = b - 1
	dh = Fn5044(m, 0, Y, Z, x, i)
	a = m.M
	b = m.StepsLeft
	bi = 1
	di = m.G1
	if di == bi {
		ax = x
		ay = i
		az = Y
		aA = Z
		aB = bi
		goto c
	}
	at = dh
	goto aM
aN:
	dk = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = at
	dl = *(*int32)(unsafe.Add(a, _consts[67]))
	au = dk
	av = dl
	aw = g + 12
	goto aO
aP:
	bj = 1
	m.StepsLeft = b - 1
	dn = Fn10953(m, au, av, bj, aw)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == bj {
		ax = au
		ay = av
		az = aw
		aA = Z
		aB = 2
		goto c
	}
	goto j
aQ:
	m.G0 = g + 16
	goto k
aa:
	bk = v
	goto ab
ac:
	m.G0 = c + 32
	m.StepsLeft = b
	return z
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ag = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn10821(m, 25235144, 2, a0)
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
	cu = Fn11032(m, ah, L, N, an, O, O, O, O, N)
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
	cL = Fn11033(m, d)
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
	av = *(*int32)(unsafe.Add(a, _consts[75]))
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
	Fn10821(m, 25235144, 2, bm)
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
	df = Fn11032(m, aw, S, ar, as, C, C, C, C, C)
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
	dI = Fn3984(m, aa, ab)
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
	dN = Fn3984(m, ac, d)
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
	Fn4657(m, c)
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
func Fn4777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cw = Fn3964(m, aW, d)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cP = Fn5582(m, ak)
	a = m.M
	b = m.StepsLeft
	bb = cP
aq:
	m.StepsLeft = b - 1
	Fn5707(m, bb, c)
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
	cT = *(*int32)(unsafe.Add(a, _consts[76]))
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
	aj = Fn11093(m)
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
	cO = *(*int32)(unsafe.Add(a, _consts[70]))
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
	da = Fn10642(m, H, al, 2)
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
	do = *(*int32)(unsafe.Add(a, _consts[77]))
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
	dF = Fn10642(m, J, am, 2)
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
	dU = *(*int32)(unsafe.Add(a, _consts[78]))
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
	eb = Fn10642(m, P, an, 2)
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
	B = 2322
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
	eM = Fn8050(m, B, as, bA, -1)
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
	bB = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bB
	ay = C + 8
	az = bB
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn11041(m, 5019, ay, ax, az)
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
	bL = *(*int32)(unsafe.Add(a, _consts[69]))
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
	e7 = Fn5582(m, aD)
	a = m.M
	b = m.StepsLeft
	bN = e7
bf:
	m.StepsLeft = b - 1
	Fn5707(m, bN, c)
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
	aC = Fn11093(m)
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
	e6 = *(*int32)(unsafe.Add(a, _consts[70]))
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
	fw = Fn10867(m, aJ, aK, aL, aM, bR)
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
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	co = Fn3964(m, aS, e)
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
	Fn4002(m, c, 4)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[69]))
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
	cK = Fn5582(m, ai)
	a = m.M
	b = m.StepsLeft
	a8 = cK
ar:
	m.StepsLeft = b - 1
	Fn5707(m, a8, c)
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
	cO = *(*int32)(unsafe.Add(a, _consts[79]))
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
	ah = Fn11093(m)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[70]))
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
	c5 = Fn10642(m, K, aj, 2)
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
	dj = *(*int32)(unsafe.Add(a, _consts[80]))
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
	dA = Fn10642(m, N, ak, 2)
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
	dO = *(*int32)(unsafe.Add(a, _consts[81]))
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
	d5 = Fn10642(m, O, al, 2)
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
	E = 2324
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
	eG = Fn8050(m, E, ao, bt, -1)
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
	bu = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = bu
	au = F + 8
	av = bu
	goto a7
a8:
	m.StepsLeft = b - 1
	eK = Fn11041(m, 5019, au, at, av)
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
	bE = *(*int32)(unsafe.Add(a, _consts[69]))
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
	e1 = Fn5582(m, az)
	a = m.M
	b = m.StepsLeft
	bG = e1
bg:
	m.StepsLeft = b - 1
	Fn5707(m, bG, c)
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
	ay = Fn11093(m)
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
	e0 = *(*int32)(unsafe.Add(a, _consts[70]))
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
	fq = Fn10867(m, aF, aG, aH, aI, bK)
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
func Fn4939(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a0, a1, a2, a3, a4, f, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var c, aF, t, g, u, h, v, l, j, be, bf, bg, bh, bi, bj, bk int32
	var w, bl, p, bm, bn, aG, aH, C, at, n, bo, x, aI, au, av, aw int32
	var bp, aJ, bq, br, aK, y, bs, aL, bt, ax, z, q, bu, ay, aM, aN int32
	var D, E, r, F, bv, s, aO, k, az, d, o, aP, bw, G, bx, by int32
	var aQ, bz, bA, H, I, bB, aA, bC, bD, bE, bF, bG, J, bH, bI, bJ int32
	var bK, aB, aC, aD, aE, bL, bM, bN, bO, bP, bQ, bR, bS, aR, aS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, K, b2, b3, b4, aT, b5, b6, A int32
	var aU, aV, aW, aX, aY, aZ, L, N, O, P, Q, R, b7, S, T, U int32
	var V, W, X, Y, Z, b8, b9, aa, ca, cb, cc, B, ab, ac, ad, ae int32
	var af, ag, ah, ai, cd, ce, cf, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, cg, ch, ci, cj, ck, cl, i, cm, cn, co int32
	_ = bT
	e = 0
	a0 = m.G1
	if a0 == 2 {
		goto f
	}
	c = l0
	aF = e
	t = e
	g = e
	u = e
	h = e
	v = e
	l = e
	j = e
g:
	be = m.G1
	if be == 2 {
		goto h
	}
	w = e
i:
	bl = m.G1
	if bl != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	C = p
	at = t
	n = u
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	av = at
	aw = v
o:
	bp = m.G1
	aJ = 0
	if base.B2i32(bp == aJ)|base.B2i32(w == aJ) != 0 {
		goto p
	}
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	aK = av
	y = aw
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	z = C
	q = aK
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	D = z
	E = q
	r = l
	F = j
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	s = g
	aO = n
	k = y
y:
	az = D
	d = E
	o = aO
	aP = h
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = m.G1
	if bw == 0 {
		goto A
	}
	H = az
	I = aP
B:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(w == 1) != 0 {
		goto C
	}
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	aW = H
	aX = d
	aY = o
	aZ = I
F:
	L = aW
	N = aX
	O = s
	P = aY
	Q = aZ
	R = k
b:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	S = L
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = r
	Z = F
d:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	aa = c
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(w == 2) != 0 {
		goto J
	}
K:
	cc = m.G1
	if cc == 0 {
		goto L
	}
	B = aa
	ab = S
	ac = T
	ad = U
	ae = V
	af = W
	ag = X
	ah = Y
	ai = Z
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(w == 3) != 0 {
		goto M
	}
N:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 36
	a4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+32))
	c = a5
	aF = a6
	t = a7
	g = bd
	u = a8
	h = a9
	v = ba
	l = bb
	j = bc
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = as
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = am
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 36
	m.StepsLeft = b
	return 0
h:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	w = bk
	goto i
j:
	p = aF
	goto k
l:
	if p != 0 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	if c&3 != 0 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 != 12 {
		B = c
		ab = p
		ac = t
		ad = g
		ae = u
		af = h
		ag = v
		ah = l
		ai = j
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	C = aH
	at = aH
	n = aG
	goto m
n:
	x = at
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = base.B2i32(x == 27747812)
	if x == 27747812 {
		aK = x
		y = aI
		goto s
	}
	au = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if au != 0 {
		x = au
		goto P
	}
	av = au
	aw = aI
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, C, 27747812)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		aj = c
		ak = C
		al = av
		am = g
		an = n
		ao = h
		ap = aw
		aq = l
		ar = j
		as = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aL = c + 20
	if n&1 == 0 {
		goto Q
	}
	ax = aL
R:
	z = base.B2i32(ax == 0)
	q = ax
	goto u
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(aL)))
	ax = bt
	goto R
v:
	if z != 0 {
		S = z
		T = q
		U = g
		V = n
		W = h
		X = y
		Y = l
		Z = j
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay == 10 {
		S = z
		T = q
		U = g
		V = n
		W = h
		X = y
		Y = ay
		Z = j
		goto d
	}
	aM = q + 4
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	D = base.B2i32(aN < 0)
	E = aN
	r = ay
	F = aM
	goto w
x:
	if D != 0 {
		L = D
		N = E
		O = g
		P = n
		Q = h
		R = y
		goto b
	}
	s = r + 20
	aO = E << 2
	k = r + 12
	goto y
A:
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G&8192 == 0 {
		goto S
	}
	if uint32(int32(uint32(G)>>15)&127) <= uint32(d) {
		L = k
		N = d
		O = s
		P = o
		Q = G
		R = k
		goto b
	}
	aQ = k
T:
	bz = *(*int32)(unsafe.Add(a, _consts[82]))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ+o)))
	H = bA
	I = bz
	goto B
S:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if bx <= d {
		L = az
		N = d
		O = s
		P = o
		Q = G
		R = k
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = by
	goto T
C:
	aA = 0
	bC = m.G1
	if bC == 2 {
		goto U
	}
	aB = H
	aC = I
	aD = aA
	aE = aA
V:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto W
	}
	aR = aA
X:
	if base.B2i32(bL == 0)|base.B2i32(aR == 0) != 0 {
		goto Y
	}
Z:
	bV = m.G1
	if bV == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aT = 1
	b5 = m.G1
	if b5 == aT {
		aj = c
		ak = H
		al = d
		am = s
		an = o
		ao = I
		ap = k
		aq = r
		ar = F
		as = aT
		goto a
	}
	goto D
U:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 16
	bG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	bI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aB = bH
	aC = bI
	aD = bJ
	aE = bK
	goto V
aa:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aS
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aB
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aE
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	goto e
W:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	aR = bS
	goto X
Y:
	aS = 0
	m.StepsLeft = b - 1
	bT = Fn10849(m, aB, aC, aD, aE, 10, aS)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	goto Z
E:
	A = d - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = A
	aU = o - 4
	aV = base.B2i32(0 < d)
	if 0 < d {
		az = A
		d = A
		o = aU
		aP = aV
		goto z
	}
	aW = A
	aX = A
	aY = aU
	aZ = aV
	goto F
G:
	m.StepsLeft = b
	return c
H:
	b9 = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = b9
	goto I
J:
	m.StepsLeft = b - 1
	Fn5036(m, aa, 25234601, 0)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aj = aa
		ak = S
		al = T
		am = U
		an = V
		ao = W
		ap = X
		aq = Y
		ar = Z
		as = 2
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn5077(m, B, 25234633)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		aj = B
		ak = ab
		al = ac
		am = ad
		an = ae
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4979(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bf, bg, bh, bi, bj, k, bk, bl, bm, bn, bo, bp, bq, c, T int32
	var D, at, E, au, g, br, bs, bt, bu, bv, bw, bx, l, by, bz, av int32
	var p, q, bA, bB, aw, ax, U, F, j, bC, P, V, W, bD, ay, bE int32
	var bF, az, bG, aA, bH, G, H, aB, bI, aC, I, r, bJ, X, bK, bL int32
	var bM, bN, bO, Y, bP, bQ, bR, d, Z, aD, bS, bT, bU, bV, bW, bX int32
	var bY, aE, bZ, b0, aF, s, b1, aG, aH, b2, b3, h, b4, b5, b6, aa int32
	var aI, ab, aJ, aK, aL, aM, aN, t, aO, aP, aQ, aR, b7, b8, b9, ca int32
	var cb, cc, ac, cd, ce, cf, aS, aT, cg, J, ch, ad, ci, cj, ck, cl int32
	var cm, ae, cn, co, cp, e, af, aU, cq, cr, cs, ct, cu, cv, cw, aV int32
	var cx, cy, aW, u, cz, aX, aY, cA, cB, i, cC, cD, cE, ag, aZ, ah int32
	var a0, a1, a2, a3, a4, v, a5, a6, a7, a8, cF, cG, cH, cI, cJ, cK int32
	var ai, cL, cM, cN, a9, cO, f, cP, ba, aj, cQ, ak, bb, al, bc, cR int32
	var Q, cS, am, cT, cU, bd, cV, be, cW, w, an, cX, cY, cZ, K, L int32
	var N, O, c0, c1, c2, ao, ap, aq, ar, c3, c4, as, c5, c6, c7, x int32
	var y, z, A, B, C, c8, c9, da, db, dc, dd, n, de, df, dg int32
	var R, S int64
	o = 0
	bf = m.G1
	if bf == 2 {
		goto i
	}
	c = l0
	T = l1
	D = o
	at = o
	E = o
	au = o
	g = o
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	l = o
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	p = at
	q = au
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	U = D
	F = p
	j = E
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	W = U
r:
	bD = m.G1
	ay = 0
	if base.B2i32(bD == ay)|base.B2i32(l == ay) != 0 {
		goto s
	}
t:
	bF = m.G1
	if bF == 0 {
		goto u
	}
	az = W
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	I = az
	r = F
x:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	J = g
z:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	f = I
B:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	an = j
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	K = f
	L = r
	N = an
	O = J
b:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(l == 4) != 0 {
		goto H
	}
I:
	c2 = m.G1
	if c2 == 0 {
		goto J
	}
	ao = K
	ap = L
	aq = N
	ar = O
c:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	as = c
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(l == 5) != 0 {
		goto M
	}
N:
	c7 = m.G1
	if c7 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 28
	bj = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bk
	T = bq
	D = bl
	at = bm
	E = bn
	au = bo
	g = bp
	goto j
a:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = C
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = x
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = B
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 28
	m.StepsLeft = b
	return 0
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	l = bx
	goto l
m:
	bz = m.G0
	av = bz - 16
	m.G0 = av
	p = base.B2i32(c == 0)
	q = av
	goto n
o:
	if p != 0 {
		K = D
		L = p
		N = E
		O = g
		goto b
	}
	if c&3 != 0 {
		K = D
		L = p
		N = E
		O = g
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&31 != 12 {
		K = D
		L = p
		N = E
		O = g
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ax = aw & -2
	U = ax
	F = ax
	j = aw
	goto p
q:
	P = U
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 27747876 {
		az = P
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if V != 0 {
		P = V
		goto P
	}
	W = V
	goto r
s:
	m.StepsLeft = b - 1
	Fn5076(m, F, 27747876)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		x = c
		y = W
		z = F
		A = j
		B = g
		C = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aA = c + 20
	if j&1 == 0 {
		goto Q
	}
	G = aA
R:
	if G == 0 {
		ao = G
		ap = F
		aq = j
		ar = g
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == 10 {
		ao = G
		ap = H
		aq = j
		ar = g
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if aB&8192 != 0 {
		goto S
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H+12)))
	aC = bI
T:
	I = aC
	r = H
	goto x
Q:
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	G = bH
	goto R
S:
	aC = int32(uint32(aB)>>15) & 127
	goto T
y:
	X = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	d = I
	Z = X
	aD = X
V:
	bS = m.G1
	if bS == 2 {
		goto W
	}
	aE = X
X:
	bZ = m.G1
	if bZ == 0 {
		goto Y
	}
	s = aD
Z:
	b1 = m.G1
	aG = 0
	if base.B2i32(b1 == aG)|base.B2i32(aE == aG) != 0 {
		goto aa
	}
	h = Z
ab:
	b4 = m.G1
	if b4 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = 1
	cg = m.G1
	if cg == aT {
		x = c
		y = I
		z = r
		A = j
		B = g
		C = aT
		goto a
	}
	J = aS
	goto z
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Y)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	d = bP
	Z = bR
	aD = bQ
	goto V
ad:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aH
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = d
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aS = 0
	goto d
W:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aE = bY
	goto X
Y:
	b0 = m.G0
	aF = b0 - 16
	m.G0 = aF
	s = aF
	goto Z
aa:
	aH = 0
	m.StepsLeft = b - 1
	b2 = Fn3964(m, aH, d)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ad
	}
	h = b2
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if b5&32 != 0 {
		goto ae
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	aa = b6
af:
	if d == 0 {
		goto e
	}
	aI = d & 7
	if aI == 0 {
		goto ag
	}
	ab = aa
	aJ = aI
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = 2
	aK = ab + 4
	aL = aJ - 1
	if aL != 0 {
		ab = aK
		aJ = aL
		goto ah
	}
	aM = aK
	aN = d & -8
ai:
	if uint32(d) < 8 {
		goto e
	}
	t = aM
	aO = aN
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 8589934594
	*(*int64)(unsafe.Add(a, uint32(t))) = R
	*(*int64)(unsafe.Add(a, uint32(t+24))) = R
	*(*int64)(unsafe.Add(a, uint32(t+16))) = R
	aP = 8
	*(*int64)(unsafe.Add(a, uint32(t+aP))) = R
	aQ = aO - aP
	if aQ != 0 {
		t = t + 32
		aO = aQ
		goto aj
	}
e:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 12
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if aR&8192 != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(h+12))) = d
al:
	m.G0 = s + 16
	aS = h
	goto d
ae:
	aa = h + 12
	goto af
ag:
	aM = aa
	aN = d
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(h))) = aR&-4161537 | d<<15
	goto al
A:
	ad = 0
	ci = m.G1
	if ci == 2 {
		goto am
	}
	e = 4
	af = ad
	aU = ad
an:
	cq = m.G1
	if cq == 2 {
		goto ao
	}
	aV = ad
ap:
	cx = m.G1
	if cx == 0 {
		goto aq
	}
	u = aU
ar:
	cz = m.G1
	aX = 0
	if base.B2i32(cz == aX)|base.B2i32(aV == aX) != 0 {
		goto as
	}
	i = af
at:
	cC = m.G1
	if cC == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		x = c
		y = I
		z = r
		A = j
		B = J
		C = 2
		goto a
	}
	f = a9
	goto B
am:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	co = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e = cn
	af = cp
	aU = co
	goto an
av:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = aY
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = e
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = u
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	a9 = 0
	goto f
ao:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aV = cw
	goto ap
aq:
	cy = m.G0
	aW = cy - 16
	m.G0 = aW
	u = aW
	goto ar
as:
	aY = 0
	m.StepsLeft = b - 1
	cA = Fn3964(m, aY, e)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto av
	}
	i = cA
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if cD&32 != 0 {
		goto aw
	}
	cE = *(*int32)(unsafe.Add(a, uint32(i+20)))
	ag = cE
ax:
	if e == 0 {
		goto g
	}
	aZ = e & 7
	if aZ == 0 {
		goto ay
	}
	ah = ag
	a0 = aZ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 2
	a1 = ah + 4
	a2 = a0 - 1
	if a2 != 0 {
		ah = a1
		a0 = a2
		goto az
	}
	a3 = a1
	a4 = e & -8
aA:
	if uint32(e) < 8 {
		goto g
	}
	v = a3
	a5 = a4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 8589934594
	*(*int64)(unsafe.Add(a, uint32(v))) = S
	*(*int64)(unsafe.Add(a, uint32(v+24))) = S
	*(*int64)(unsafe.Add(a, uint32(v+16))) = S
	a6 = 8
	*(*int64)(unsafe.Add(a, uint32(v+a6))) = S
	a7 = a5 - a6
	if a7 != 0 {
		v = v + 32
		a5 = a7
		goto aB
	}
g:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = u + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8&8192 != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(i+12))) = e
aD:
	m.G0 = u + 16
	a9 = i
	goto f
aw:
	ag = i + 12
	goto ax
ay:
	a3 = ag
	a4 = e
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(i))) = a8&-4161537 | e<<15
	goto aD
C:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if ba&2048 != 0 {
		goto aE
	}
	aj = 0
	cQ = m.G0
	ak = cQ - 16
	m.G0 = ak
	bb = *(*int32)(unsafe.Add(a, _consts[69]))
	if bb == aj {
		goto aF
	}
	Q = bb
aG:
	if Q != 0 {
		goto aH
	}
aI:
	am = Q
h:
	m.StepsLeft = b - 1
	cT = Fn5582(m, am)
	a = m.M
	b = m.StepsLeft
	bd = cT
aJ:
	m.StepsLeft = b - 1
	Fn5707(m, bd, f)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + 16
	cV = *(*int32)(unsafe.Add(a, uint32(f)))
	be = cV
aK:
	if be&8192 != 0 {
		goto aL
	}
	cW = *(*int32)(unsafe.Add(a, uint32(f+20)))
	w = cW
aM:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	an = w
	goto D
aE:
	be = ba
	goto aK
aN:
	cU = *(*int32)(unsafe.Add(a, uint32(Q+328)))
	bd = cU
	goto aJ
aF:
	m.StepsLeft = b - 1
	al = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	if al == 0 {
		am = aj
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if bc == 0 {
		am = aj
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	Q = cR
	goto aG
aH:
	cS = *(*int32)(unsafe.Add(a, _consts[70]))
	if cS == 0 {
		goto aN
	}
	goto aI
aL:
	w = f + 12
	goto aM
E:
	m.StepsLeft = b - 1
	Fn5033(m, f, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		x = c
		y = f
		z = r
		A = an
		B = J
		C = 3
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	m.G0 = q + 16
	m.StepsLeft = b
	return c
H:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25185982)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		x = c
		y = K
		z = L
		A = N
		B = O
		C = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	c4 = *(*int32)(unsafe.Add(a, _consts[3]))
	as = c4
	goto L
M:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25185948, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		x = as
		y = ao
		z = ap
		A = aq
		B = ar
		C = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4984(m *base.Module) {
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
	O = Fn9946(m, 25282416, 6)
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
	*(*int32)(unsafe.Add(a, _consts[82])) = g
	goto j
k:
	m.StepsLeft = b - 1
	S = Fn9946(m, 25174315, 4)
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
	*(*int32)(unsafe.Add(a, _consts[83])) = h
	goto n
o:
	m.StepsLeft = b - 1
	W = Fn9946(m, 25182674, 6)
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
	*(*int32)(unsafe.Add(a, _consts[84])) = i
	goto r
s:
	m.StepsLeft = b - 1
	aa = Fn9946(m, 25214909, 8)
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
	*(*int32)(unsafe.Add(a, _consts[85])) = j
	goto v
w:
	m.StepsLeft = b - 1
	ae = Fn9946(m, 25189773, 9)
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
	*(*int32)(unsafe.Add(a, _consts[86])) = k
	goto z
A:
	m.StepsLeft = b - 1
	ai = Fn9946(m, 25226429, 4)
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
	*(*int32)(unsafe.Add(a, _consts[87])) = l
	goto D
E:
	v = 6
	m.StepsLeft = b - 1
	am = Fn9946(m, 25282067, v)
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
	*(*int32)(unsafe.Add(a, _consts[88])) = n
	goto H
I:
	m.StepsLeft = b - 1
	aq = Fn9946(m, 25278674, 5)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = o
	goto L
M:
	m.StepsLeft = b - 1
	au = Fn9946(m, 25236860, 7)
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
	*(*int32)(unsafe.Add(a, _consts[90])) = p
	goto P
Q:
	m.StepsLeft = b - 1
	ay = Fn9946(m, 25166904, 10)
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
	*(*int32)(unsafe.Add(a, _consts[91])) = 811278
	*(*int32)(unsafe.Add(a, _consts[92])) = q
	goto T
U:
	m.StepsLeft = b - 1
	aC = Fn9946(m, 25283543, 5)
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
	aF = Fn9954(m, f)
	a = m.M
	b = m.StepsLeft
	w = aF
aa:
	*(*int32)(unsafe.Add(a, _consts[93])) = w
	goto X
Z:
	w = f<<8 | 14
	goto aa
Y:
	m.StepsLeft = b - 1
	Fn4880(m)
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
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bR = Fn10867(m, R, ab, ac, ad, aH)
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
	if V == 27747368 {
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
	Fn5076(m, U, 27747368)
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
	Fn5077(m, t, 25166915)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a4
	ap = a4
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn11135(m, ap, 2)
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
func Fn5352(m *base.Module, l0 int32) int32 {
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
	eD = *(*int32)(unsafe.Add(a, _consts[54]))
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
	cy = Fn12504(m, t, v, 28745364, 28745368, aW)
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
	cC = *(*int32)(unsafe.Add(a, _consts[94]))
	R = u + 12
	S = cC
	goto aq
ar:
	m.StepsLeft = b - 1
	cE = Fn12531(m, Q, R, 28745364, S)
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
		cI = *(*int32)(unsafe.Add(a, _consts[95]))
		at = cI
		goto aw
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	a3 = 0
	goto az
ax:
	m.StepsLeft = b - 1
	cK = Fn12489(m, w, at)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a5
	cY = *(*int32)(unsafe.Add(a, _consts[96]))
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
	Fn5757(m)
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
	dz = Fn10165(m, 2643, V)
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
	dX = Fn12504(m, A, C, 28745364, 28745368, bo)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[94]))
	ae = B + 12
	af = d1
	goto a5
a6:
	m.StepsLeft = b - 1
	d3 = Fn12531(m, ad, ae, 28745364, af)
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
		d7 = *(*int32)(unsafe.Add(a, _consts[95]))
		aC = d7
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = 44
	bv = 0
	goto be
bc:
	m.StepsLeft = b - 1
	d9 = Fn12489(m, D, aC)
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
	en = 28745332
	eo = *(*int32)(unsafe.Add(a, _consts[54]))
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
	goto N
O:
	m.StepsLeft = b - 1
	es = Fn12414(m, g)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = 0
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
	ez = Fn12414(m, g)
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
	eU = Fn12412(m, aM)
	a = m.M
	b = m.StepsLeft
	ap = eU
	goto bu
bv:
	m.StepsLeft = b - 1
	eW = Fn12447(m, ap)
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
	fb = *(*int32)(unsafe.Add(a, _consts[54]))
	bS = 1
	H = fb<<(uint(bS)%32) | bS
	goto b
ac:
	m.G0 = s + 16
	m.StepsLeft = b
	return H
}
func Fn5468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, bB, bC, bD, bE, bF, ab, bG, bH, bI, aJ, e, aK, bJ, bK, bL int32
	var bM, bN, bO, bP, g, bQ, bR, ac, c, ad, bS, aL, bT, bU, s, bV int32
	var aM, bW, aN, bX, bY, ae, bZ, t, b0, af, b1, b2, b3, b4, b5, u int32
	var b6, b7, b8, b9, ca, I, ag, ah, ai, aj, cb, cc, cd, ce, cf, cg int32
	var ch, ci, aO, aP, cj, ck, aQ, cl, cm, cn, co, cp, cq, cr, v, cs int32
	var ct, cu, aR, aS, cv, J, cw, cx, ak, cy, cz, cA, cB, cC, aT, cD int32
	var cE, K, aU, cF, cG, cH, cI, cJ, cK, cL, aV, cM, aW, h, aX, cN int32
	var cO, cP, aY, cQ, cR, al, cS, aZ, cT, cU, cV, cW, cX, cY, cZ, a0 int32
	var c0, c1, c2, a1, c3, a2, c4, c5, a3, L, am, c6, N, c7, c8, c9 int32
	var da, db, O, dc, dd, de, df, d, a4, a5, w, dg, dh, di, dj, dk int32
	var dl, dm, o, dn, do, a6, a7, P, an, dp, a8, ao, dq, a9, dr, ds int32
	var f, dt, Q, du, R, ba, bb, x, ap, dv, dw, bc, dx, y, dy, dz int32
	var dA, S, T, dB, dC, dD, bd, i, p, q, r, dE, dF, dG, U, dH int32
	var dI, dJ, be, dK, z, A, B, C, D, dL, dM, dN, dO, dP, dQ, V int32
	var dR, dS, dT, bf, dU, aq, dV, bg, bh, bi, bj, dW, dX, bk, W, E int32
	var dY, bl, dZ, d0, ar, d1, X, d2, d3, Y, d4, as, d5, d6, d7, d8 int32
	var d9, F, ea, eb, ec, ed, ee, at, au, Z, bm, bn, ef, eg, eh, ei int32
	var ej, ek, el, bo, em, en, av, bp, eo, ep, eq, aw, ax, er, bq, es int32
	var et, br, eu, ev, ew, ex, ey, ez, eA, G, eB, eC, eD, bs, eE, H int32
	var eF, bt, eG, eH, ay, bu, eI, bv, bw, eJ, eK, eL, az, aA, eM, eN int32
	var eO, eP, eQ, eR, aB, eS, eT, eU, aa, aC, aD, eV, eW, eX, eY, eZ int32
	var e0, e1, aE, e2, bx, e3, e4, aF, e5, by, e6, e7, bz, bA, e8, e9 int32
	var fa, fb, fc, fd, aG, fe, ff, fg, fh, fi, j, k, l, n, fj, fk int32
	var fl, fm, fn, fo, aH, fp, fq, fr int32
	aI = 0
	bB = m.G1
	if bB == 2 {
		goto k
	}
	aJ = l0
	e = l1
	aK = aI
l:
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	g = aI
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	c = aJ
	ad = aK
p:
	bS = m.G1
	if bS == 0 {
		goto q
	}
	s = ad
r:
	bV = m.G1
	if s != 0 {
		goto s
	}
	aM = 1
t:
	if aM != 0 {
		goto u
	}
	t = s
v:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	J = e
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	a2 = J
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	a3 = a2
D:
	L = a3
	am = t
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	aq = L
G:
	dV = m.G1
	if dV == 0 {
		goto H
	}
	W = aq
	E = am
I:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	ar = W
K:
	d1 = m.G1
	if d1 != 0 {
		goto L
	}
	X = base.B2i32(ar < 0)
M:
	d2 = m.G1
	if d2 == 0 {
		goto N
	}
	Y = X
O:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	H = E
Q:
	eF = m.G1
	if eF == 0 {
		goto R
	}
	bv = Y
	bw = H
S:
	eJ = m.G1
	if eJ == 0 {
		goto T
	}
	az = c
	aA = bv
U:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	fi = m.G1
	if fi == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)))
	bH = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aJ = bG
	e = bI
	aK = bH
	goto l
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = n
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = j
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = l
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 12
	m.StepsLeft = b
	return 0
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	g = bP
	goto n
o:
	bR = m.G0
	ac = bR - 160
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+148)) = e
	c = ac
	ad = base.B2i32(e == 0)
	goto p
q:
	if ad != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = base.B2i32(aL&31 == 5)
	if aL&31 == 5 {
		L = e
		am = bT
		goto E
	}
d:
	bU = *(*int32)(unsafe.Add(a, _consts[97]))
	s = bU
	goto r
s:
	aM = bV
	goto t
u:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(g == aN) != 0 {
		goto Y
	}
	ae = s
Z:
	bZ = m.G1
	if bZ == 0 {
		goto aa
	}
ab:
	t = ae
	goto v
Y:
	m.StepsLeft = b - 1
	bX = Fn9946(m, 25246307, 7)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = c
		k = e
		l = s
		n = 0
		goto a
	}
	ae = bX
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[97])) = ae
	goto ab
w:
	af = 0
	b1 = m.G1
	if b1 == 2 {
		goto ac
	}
	I = e
	ag = t
	ah = af
	ai = af
	aj = e
ad:
	cb = m.G1
	cc = m.G1
	if cc == 2 {
		goto ae
	}
	aO = af
af:
	if base.B2i32(cb == 0)|base.B2i32(aO == 0) != 0 {
		goto ag
	}
	aQ = I
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cv = m.G1
	if cv == aS {
		j = c
		k = e
		l = t
		n = aS
		goto a
	}
	J = aR
	goto x
ac:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 20
	b5 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+16))
	I = b6
	ag = b7
	ah = b8
	ai = b9
	aj = ca
	goto ad
aj:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = aP
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aj
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aR = 0
	goto e
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aO = ci
	goto af
ag:
	aP = 0
	m.StepsLeft = b - 1
	cj = Fn10849(m, I, ag, ah, ai, aj, aP)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aj
	}
	aQ = cj
	goto ah
ai:
	aR = aQ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	goto z
A:
	ak = 0
	cy = m.G1
	if cy == 2 {
		goto ak
	}
	K = c
	aU = ak
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	aV = ak
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	h = aU
	aX = ak
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
ar:
	cP = m.G1
	aY = 0
	if base.B2i32(cP == aY)|base.B2i32(aV == aY) != 0 {
		goto as
	}
	al = h
at:
	cS = m.G1
	if cS == 0 {
		goto au
	}
av:
	aZ = al
aw:
	cT = m.G1
	if cT == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		j = c
		k = J
		l = t
		n = 2
		goto a
	}
	a2 = a1
	goto B
ak:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aT)))
	cE = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	K = cD
	aU = cE
	goto al
ay:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = K
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = h
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	a1 = 0
	goto f
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aV = cL
	goto an
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	h = aW
	aX = base.B2i32(aW == 0)
	goto ap
aq:
	if aX != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if cO&31 == 5 {
		aZ = h
		goto aw
	}
g:
	goto ar
as:
	m.StepsLeft = b - 1
	cQ = Fn7622(m, h, 5, 25250441, 3377)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ay
	}
	al = cQ
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(K))) = al
	goto av
ax:
	a1 = aZ
	goto f
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = c5
	goto D
F:
	N = 0
	c7 = m.G1
	if c7 == 2 {
		goto az
	}
	d = L
	a4 = N
	a5 = N
	w = N
aA:
	dg = m.G1
	if dg == 2 {
		goto aB
	}
	o = N
aC:
	dn = m.G1
	if dn == 0 {
		goto aD
	}
	P = a4
	an = a5
aE:
	dp = m.G1
	if P != 0 {
		goto aF
	}
	a8 = 1
aG:
	ao = 0
	dq = m.G1
	if base.B2i32(dq == ao)|base.B2i32(o == ao) != 0 {
		goto aH
	}
	a9 = ao
aI:
	if a9 != 0 {
		goto aJ
	}
	f = an
aK:
	dt = m.G1
	if dt != 0 {
		goto aL
	}
	Q = base.B2i32(f&-3 == 0)
aM:
	du = m.G1
	if du == 0 {
		goto aN
	}
	x = Q
	ap = w
aO:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(o == 1) != 0 {
		goto aP
	}
	y = ap
aQ:
	dy = m.G1
	if dy == 0 {
		goto aR
	}
	S = x
	T = f
aS:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(o == 2) != 0 {
		goto aT
	}
	bd = d
aU:
	i = bd
	p = S
	q = T
	r = y
c:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(o == 3) != 0 {
		goto aV
	}
	U = i
aW:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto aX
	}
	be = U
aY:
	dK = m.G1
	if dK == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dU = m.G1
	if dU == 1 {
		j = c
		k = L
		l = am
		n = 3
		goto a
	}
	aq = bf
	goto G
az:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(O)))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+12))
	de = *(*int32)(unsafe.Add(a, uint32(O)+8))
	df = *(*int32)(unsafe.Add(a, uint32(O)+4))
	d = dc
	a4 = df
	a5 = de
	w = dd
	goto aA
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = D
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = C
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bf = 0
	goto h
aB:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	o = dm
	goto aC
aD:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = 127
	a7 = int32(uint32(do)>>22) & a6
	P = base.B2i32(a7 != a6)
	an = a7
	goto aE
aF:
	a8 = dp
	goto aG
aH:
	a9 = a8
	goto aI
aJ:
	m.StepsLeft = b - 1
	dr = Fn4561(m, d)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		z = d
		A = P
		B = an
		C = w
		D = 0
		goto b
	}
	f = dr
	goto aK
aL:
	Q = P
	goto aM
aN:
	if Q != 0 {
		i = d
		p = Q
		q = f
		r = w
		goto c
	}
	m.StepsLeft = b - 1
	R = Fn4617(m)
	a = m.M
	b = m.StepsLeft
	if R == f {
		i = d
		p = R
		q = f
		r = w
		goto c
	}
	m.StepsLeft = b - 1
	ba = Fn4623(m)
	a = m.M
	b = m.StepsLeft
	bb = base.B2i32(ba == 0)
	if ba == 0 {
		i = d
		p = R
		q = f
		r = bb
		goto c
	}
	x = R
	ap = bb
	goto aO
aP:
	m.StepsLeft = b - 1
	dw = Fn9494(m, d)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dx = m.G1
	if dx == bc {
		z = d
		A = x
		B = f
		C = ap
		D = bc
		goto b
	}
	y = dw
	goto aQ
aR:
	if y != 0 {
		i = d
		p = x
		q = f
		r = y
		goto c
	}
	m.StepsLeft = b - 1
	dz = Fn4568(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dA = Fn4568(m, x)
	a = m.M
	b = m.StepsLeft
	S = dA
	T = dz
	goto aS
aT:
	m.StepsLeft = b - 1
	dC = Fn9519(m, d, T, S)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		z = d
		A = S
		B = T
		C = y
		D = 2
		goto b
	}
	bd = dC
	goto aU
aV:
	m.StepsLeft = b - 1
	dF = Fn5398(m, i)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		z = i
		A = p
		B = q
		C = r
		D = 3
		goto b
	}
	U = dF
	goto aW
aX:
	m.StepsLeft = b - 1
	dI = Fn9527(m, U)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		z = U
		A = p
		B = q
		C = r
		D = 4
		goto b
	}
	be = dI
	goto aY
aZ:
	bf = be
	goto h
H:
	bg = c + 148
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	*(*int32)(unsafe.Add(a, uint32(bg))) = aq
	bh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	bi = bh + 16
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1)))
	dW = base.B2i32(bj&32 == 0)
	if bj&32 == 0 {
		goto a0
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = dX
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c
	W = c + 152
	E = dW
	goto I
a0:
	bk = bi
	goto a1
J:
	bl = 4
	m.StepsLeft = b - 1
	dZ = Fn10151(m, 2664, W, -1, 0, bl)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = c
		k = W
		l = E
		n = bl
		goto a
	}
	ar = dZ
	goto K
L:
	X = ar
	goto M
N:
	if X != 0 {
		bv = X
		bw = E
		goto S
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[98]))
	Y = d3
	goto O
P:
	as = 0
	d5 = m.G1
	if d5 == 2 {
		goto a2
	}
	at = Y
	au = 152
	Z = 27748984
	bm = as
	bn = as
a3:
	ef = m.G1
	if ef == 2 {
		goto a4
	}
	bo = as
a5:
	em = m.G1
	if em == 0 {
		goto a6
	}
	aw = bm
	ax = bn
a7:
	er = m.G1
	bq = 0
	if base.B2i32(er == bq)|base.B2i32(bo == bq) != 0 {
		goto a8
	}
	br = Z
a9:
	eu = m.G1
	if eu == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eE = m.G1
	if eE == 1 {
		j = c
		k = Y
		l = E
		n = 5
		goto a
	}
	H = bs
	goto Q
a2:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	eb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(F)+16))
	at = ea
	au = eb
	Z = ec
	bm = ee
	bn = ed
	goto a3
bb:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(G))) = at
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aw
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 20
	bs = 0
	goto i
a4:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bo = el
	goto a5
a6:
	en = m.G0
	av = en - 16
	m.G0 = av
	m.StepsLeft = b - 1
	bp = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bp
	eo = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+12)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+328)))
	aw = eq
	ax = av
	goto a7
a8:
	m.StepsLeft = b - 1
	es = Fn5613(m, aw, at, au, Z)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bb
	}
	br = es
	goto a9
ba:
	m.G0 = ax + 16
	bs = br
	goto i
R:
	bt = H + 20
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if eG&1 == 0 {
		goto bc
	}
	ay = bt
bd:
	bu = 144
	base.MemoryCopy(m, ay, c, bu)
	eI = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+bu))) = uint8(eI)
	m.G0 = c + 160
	m.StepsLeft = b
	return H
bc:
	eH = *(*int32)(unsafe.Add(a, uint32(bt)))
	ay = eH
	goto bd
T:
	eK = *(*int32)(unsafe.Add(a, _consts[54]))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+148))
	az = eL
	aA = eK
	goto U
V:
	eN = m.G1
	if eN == 2 {
		goto be
	}
	aa = 25187508
	aC = aA
	aD = az
bf:
	eV = m.G1
	if eV == 2 {
		goto bg
	}
	aE = 0
bh:
	e2 = m.G1
	bx = 0
	if base.B2i32(e2 == bx)|base.B2i32(aE == bx) != 0 {
		goto bi
	}
	aF = aa
bj:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(aE == 1) != 0 {
		goto bk
	}
bl:
	e7 = m.G1
	if e7 == 0 {
		goto bm
	}
bn:
	fh = m.G1
	if fh == 1 {
		j = az
		k = aA
		l = bw
		n = 6
		goto a
	}
	goto W
be:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aa = eS
	aC = eT
	aD = eU
	goto bf
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bA
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bz
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = aD
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	goto bn
bg:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aE = e1
	goto bh
bi:
	m.StepsLeft = b - 1
	e3 = Fn5172(m, aa, aC, aD)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		bz = aa
		bA = 0
		goto j
	}
	aF = e3
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5210(m, aF)
	a = m.M
	b = m.StepsLeft
	by = 1
	e6 = m.G1
	if e6 == by {
		bz = aF
		bA = by
		goto j
	}
	goto bl
bm:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bO, bP, bQ, bR, bS, r, bT, bU, bV, bW, bX, bY, bZ, g, e int32
	var I, aa, aU, aV, ab, b0, b1, b2, b3, b4, b5, b6, f, b7, b8, aW int32
	var J, s, b9, ca, cb, aX, ac, aY, cc, cd, K, c, d, ce, aZ, ad int32
	var cf, a0, z, cg, ch, ci, cj, ck, A, cl, cm, cn, co, cp, B, v int32
	var a1, a2, ae, cq, cr, cs, ct, cu, cv, cw, L, cx, cy, a3, cz, cA int32
	var af, q, cB, N, cC, a4, cD, cE, O, cF, cG, P, cH, cI, a5, cJ int32
	var ag, cK, cL, cM, ah, ai, aj, cN, a6, cO, cP, cQ, ak, al, am, an int32
	var ao, cR, cS, cT, cU, cV, cW, C, cX, cY, cZ, c0, ap, c1, Q, c2 int32
	var c3, a7, c4, aq, c5, h, c6, c7, c8, a8, a9, c9, da, db, ar, dc int32
	var as, dd, ba, de, D, bb, df, dg, dh, E, di, dj, t, bc, dk, at int32
	var dl, dm, dn, do, dp, au, dq, dr, ds, i, bd, be, dt, du, dv, dw int32
	var dx, dy, dz, av, dA, dB, bf, bg, F, dC, R, w, dD, bh, dE, dF int32
	var aw, dG, dH, dI, bi, dJ, bj, dK, bk, bl, dL, dM, dN, dO, dP, dQ int32
	var ax, dR, dS, dT, bm, dU, bn, S, dV, dW, dX, T, dY, dZ, U, d0 int32
	var d1, d2, d3, d4, G, d5, d6, d7, d8, d9, ay, V, bo, az, bp, ea int32
	var eb, ec, ed, ee, ef, eg, aA, eh, bq, aB, aC, aD, ei, br, ej, ek int32
	var x, el, bs, em, en, bt, aE, eo, bu, ep, eq, bv, bw, bx, er, es int32
	var et, eu, ev, ew, H, ex, ey, ez, by, eA, W, eB, eC, eD, eE, eF int32
	var eG, aF, eH, eI, eJ, X, aG, aH, eK, eL, eM, eN, eO, eP, eQ, aI int32
	var eR, bz, eS, eT, aJ, eU, bA, eV, eW, bB, bC, eX, eY, eZ, e0, e1 int32
	var e2, aK, e3, e4, e5, e6, e7, bD, aL, e8, e9, bE, Y, aM, fa, aN int32
	var bF, bG, bH, bI, fb, bJ, fc, fd, fe, ff, fg, aO, fh, fi, fj, Z int32
	var aP, aQ, fk, fl, fm, fn, fo, fp, fq, aR, fr, bK, fs, ft, aS, fu int32
	var bL, fv, fw, bM, bN, fx, fy, fz, fA, fB, fC, aT, fD, fE, fF, fG int32
	var fH, j, k, l, n, o, p, fI, fJ, fK, fL, fM, fN, u, fO, fP int32
	var fQ int32
	_ = cO
	y = 0
	bO = m.G1
	if bO == 2 {
		goto o
	}
	g = l0
	e = l1
	I = l2
	aa = y
	aU = y
	aV = y
	ab = y
p:
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	f = y
r:
	b7 = m.G1
	if b7 == 0 {
		goto s
	}
	J = aU
	s = aV
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	K = aa
	c = J
	d = ab
v:
	ce = m.G1
	if ce == 0 {
		goto w
	}
	ad = K
x:
	cf = m.G1
	a0 = 0
	if base.B2i32(cf == a0)|base.B2i32(f == a0) != 0 {
		goto y
	}
z:
	ap = ad
d:
	c1 = m.G1
	if c1 != 0 {
		goto A
	}
	Q = s + 12
B:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	aq = Q
D:
	c5 = m.G1
	if c5 != 0 {
		goto E
	}
	h = base.B2i32(aq == 0)
F:
	c6 = m.G1
	c7 = m.G1
	if c7 != 0 {
		goto G
	}
	if h == 0 {
		goto H
	}
	a8 = base.B2i32(d == 0)
I:
	if a8 != 0 {
		goto J
	}
	a9 = 1
K:
	if a9 != 0 {
		goto L
	}
	as = g
M:
	dd = m.G1
	ba = 1
	de = m.G1
	if de != 0 {
		goto N
	}
	D = base.B2i32(as != ba)
O:
	if D != 0 {
		goto P
	}
	bb = ba
Q:
	if bb != 0 {
		goto R
	}
	bD = D
	aL = e
S:
	e8 = m.G1
	if e8 == 0 {
		goto T
	}
	bE = bD
U:
	Y = bE
	aM = aL
e:
	fa = m.G1
	if fa == 0 {
		goto V
	}
	aN = Y
	bF = aM
	bG = h
	bH = c
	bI = d
W:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	fH = m.G1
	if fH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 28
	bS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(r)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = bT
	e = bZ
	I = bU
	aa = bV
	aU = bW
	aV = bX
	ab = bY
	goto p
a:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = p
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 28
	m.StepsLeft = b
	return 0
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	f = b6
	goto r
s:
	b8 = m.G0
	aW = b8 - 16
	m.G0 = aW
	J = base.B2i32(uint32(g-3) <= 4294967293)
	s = aW
	goto t
u:
	if J != 0 {
		aN = g
		bF = e
		bG = aa
		bH = J
		bI = ab
		goto W
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	cb = m.G0
	aX = 16
	ac = cb - aX
	m.G0 = ac
	m.StepsLeft = b - 1
	aY = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aY
	cc = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	cd = Fn10781(m, cc)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aX
	K = base.B2i32(g != 2)
	c = ca
	d = base.B2i32(cd != 0)
	goto v
w:
	if K != 0 {
		ap = K
		goto d
	}
	aZ = base.B2i32(d == 0)
	if d == 0 {
		ap = aZ
		goto d
	}
	ad = aZ
	goto x
y:
	z = 0
	cg = m.G1
	if cg == 2 {
		goto aa
	}
	B = 25179540
	v = z
	a1 = z
	a2 = z
	ae = z
ab:
	cq = m.G1
	if cq == 2 {
		goto ac
	}
	L = z
ad:
	cx = m.G1
	if cx == 0 {
		goto ae
	}
	af = a1
	q = a2
af:
	cB = m.G1
	if cB == 0 {
		goto ag
	}
	N = af
ah:
	cC = m.G1
	a4 = 0
	if base.B2i32(cC == a4)|base.B2i32(L == a4) != 0 {
		goto ai
	}
	O = N
aj:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
	P = ae
al:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(L == 1) != 0 {
		goto am
	}
	ag = v
an:
	cK = m.G1
	if cK == 0 {
		goto ao
	}
	ah = B
	ai = ag
	aj = O
ap:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(L == 2) != 0 {
		goto aq
	}
f:
	cQ = m.G1
	if cQ == 0 {
		goto ar
	}
g:
	c0 = m.G1
	if c0 == 1 {
		j = g
		k = e
		l = ad
		n = c
		o = d
		p = 0
		goto a
	}
	goto z
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 20
	ck = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	cm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	co = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	B = cl
	v = cp
	a1 = cm
	a2 = cn
	ae = co
	goto ab
c:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = ao
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ak
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = an
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	goto g
ac:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	L = cw
	goto ad
ae:
	cy = m.G0
	a3 = cy - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	cz = Fn10976(m)
	a = m.M
	b = m.StepsLeft
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	af = base.B2i32(cA == 2)
	q = a3
	goto af
ag:
	if af != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	N = q + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	cD = Fn11098(m, N)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ak = B
		al = v
		am = N
		an = ae
		ao = 0
		goto c
	}
	O = cD
	goto aj
ak:
	cG = *(*int32)(unsafe.Add(a, uint32(q)+8))
	P = cG
	goto al
am:
	m.StepsLeft = b - 1
	cI = Fn5044(m, 0, O, P, B, v)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cJ = m.G1
	if cJ == a5 {
		ak = B
		al = v
		am = O
		an = P
		ao = a5
		goto c
	}
	ag = cI
	goto an
ao:
	cL = *(*int32)(unsafe.Add(a, _consts[66]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ag
	cM = *(*int32)(unsafe.Add(a, _consts[67]))
	ah = cL
	ai = cM
	aj = q + 12
	goto ap
aq:
	a6 = 1
	m.StepsLeft = b - 1
	cO = Fn10953(m, ah, ai, a6, aj)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == a6 {
		ak = ah
		al = ai
		am = aj
		an = P
		ao = 2
		goto c
	}
	goto f
ar:
	m.G0 = q + 16
	goto g
A:
	Q = ap
	goto B
C:
	m.StepsLeft = b - 1
	c3 = Fn5973(m, I, c, Q)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c4 = m.G1
	if c4 == a7 {
		j = g
		k = e
		l = Q
		n = c
		o = d
		p = a7
		goto a
	}
	aq = c3
	goto D
E:
	h = aq
	goto F
G:
	a8 = d
	goto I
H:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	Y = c8
	aM = e
	goto e
J:
	a9 = c6
	goto K
L:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 2) != 0 {
		goto as
	}
	ar = g
at:
	dc = m.G1
	if dc == 0 {
		Y = ar
		aM = e
		goto e
	}
	as = ar
	goto M
as:
	m.StepsLeft = b - 1
	da = Fn11033(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = g
		k = e
		l = h
		n = c
		o = d
		p = 2
		goto a
	}
	ar = da
	goto at
N:
	D = as
	goto O
P:
	bb = dd
	goto Q
R:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 3) != 0 {
		goto au
	}
	E = D
av:
	di = m.G1
	dj = m.G1
	if dj != 0 {
		goto aw
	}
	t = base.B2i32(E != 2)
ax:
	if t != 0 {
		goto ay
	}
	bc = 1
az:
	if bc != 0 {
		goto aA
	}
	S = E
aB:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 5) != 0 {
		goto aC
	}
	T = S
aD:
	dY = m.G1
	if dY == 0 {
		goto aE
	}
aF:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 6) != 0 {
		goto aG
	}
	W = T
aH:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 7) != 0 {
		goto aI
	}
aJ:
	e7 = m.G1
	if e7 == 0 {
		goto aK
	}
	bD = W
	aL = t
	goto S
au:
	m.StepsLeft = b - 1
	dg = Fn5252(m, 2167, c, 0)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = D
		k = e
		l = h
		n = c
		o = d
		p = 3
		goto a
	}
	E = dg
	goto av
aw:
	t = e
	goto ax
ay:
	bc = di
	goto az
aA:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 4) != 0 {
		goto aL
	}
	bn = E
aM:
	S = bn
	goto aB
aL:
	at = 0
	dl = m.G1
	if dl == 2 {
		goto aN
	}
	i = c
	bd = at
	be = at
aO:
	dt = m.G1
	if dt == 2 {
		goto aP
	}
	av = at
aQ:
	dA = m.G1
	if dA == 0 {
		goto aR
	}
	R = bd
	w = be
aS:
	dD = m.G1
	bh = 0
	if base.B2i32(dD == bh)|base.B2i32(av == bh) != 0 {
		goto aT
	}
	aw = R
aU:
	dG = m.G1
	if dG == 0 {
		goto aV
	}
aW:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(av == 1) != 0 {
		goto aX
	}
	bj = i
aY:
	dK = m.G1
	if dK == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dU = m.G1
	if dU == 1 {
		j = E
		k = t
		l = h
		n = c
		o = d
		p = 4
		goto a
	}
	bn = bm
	goto aM
aN:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	dr = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(au)+4))
	i = dq
	bd = ds
	be = dr
	goto aO
i:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bl
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = i
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = w
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bm = 0
	goto h
aP:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	av = dz
	goto aQ
aR:
	dB = m.G0
	bf = dB - 16
	m.G0 = bf
	if i == 0 {
		goto j
	}
	if i&3 != 0 {
		goto j
	}
	F = i + 4
b:
	dC = *(*int32)(unsafe.Add(a, uint32(F)))
	R = dC
	w = bf
	goto aS
j:
	switch i {
	case 0:
		F = 28506244
		goto b
	default:
	case 2:
		goto a0
	case 6:
		goto a1
	}
	if i&1 != 0 {
		goto a2
	}
	bg = 28507740
a3:
	F = bg
	goto b
a1:
	F = 28506240
	goto b
a0:
	F = 28506236
	goto b
a2:
	bg = 28506172
	goto a3
aT:
	m.StepsLeft = b - 1
	dE = Fn10570(m, R)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bk = R
		bl = 0
		goto i
	}
	aw = dE
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	goto aW
aX:
	m.StepsLeft = b - 1
	dI = Fn9366(m, 25331172, w)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dJ = m.G1
	if dJ == bi {
		bk = aw
		bl = bi
		goto i
	}
	bj = dI
	goto aY
aZ:
	m.G0 = w + 16
	bm = bj
	goto h
aC:
	m.StepsLeft = b - 1
	dW = Fn9650(m, S, 65)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		j = S
		k = t
		l = h
		n = c
		o = d
		p = 5
		goto a
	}
	T = dW
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	goto aF
aG:
	U = 0
	d0 = m.G1
	if d0 == 2 {
		goto a4
	}
	ay = 25387481
	V = s
	bo = U
	az = U
	bp = U
a5:
	ea = m.G1
	if ea == 2 {
		goto a6
	}
	aA = U
a7:
	eh = m.G1
	if eh == 0 {
		goto a8
	}
	aC = bo
	aD = bp
a9:
	ei = m.G1
	br = 0
	if base.B2i32(ei == br)|base.B2i32(aA == br) != 0 {
		goto ba
	}
	x = aC
bb:
	el = m.G1
	if el == 0 {
		goto bc
	}
	aE = az
bd:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(aA == 1) != 0 {
		goto be
	}
bf:
	eq = m.G1
	if eq == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eA = m.G1
	if eA == 1 {
		j = T
		k = t
		l = h
		n = c
		o = d
		p = 6
		goto a
	}
	W = by
	goto aH
a4:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 20
	d4 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(G)))
	d6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ay = d5
	V = d9
	bo = d6
	az = d7
	bp = d8
	goto a5
l:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = bx
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aD
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 20
	by = 0
	goto k
a6:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aA = eg
	goto a7
a8:
	bq = m.G0
	aB = bq - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = V
	aC = bq
	aD = aB
	goto a9
ba:
	m.StepsLeft = b - 1
	ej = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bv = aC
		bw = az
		bx = 0
		goto l
	}
	x = ej
	goto bb
bc:
	bs = x + 16
	em = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if em&32 != 0 {
		goto bh
	}
	bt = bs
bi:
	aE = bt
	goto bd
bh:
	en = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = en
	goto bi
be:
	m.StepsLeft = b - 1
	Fn9362(m, x, aE, ay, V)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ep = m.G1
	if ep == bu {
		bv = x
		bw = aE
		bx = bu
		goto l
	}
	goto bf
bg:
	m.G0 = aD + 16
	by = x
	goto k
aI:
	eC = m.G1
	if eC == 2 {
		goto bj
	}
	X = W
	aG = I
	aH = c
bk:
	eK = m.G1
	if eK == 2 {
		goto bl
	}
	aI = 0
bm:
	eR = m.G1
	bz = 0
	if base.B2i32(eR == bz)|base.B2i32(aI == bz) != 0 {
		goto bn
	}
	aJ = X
bo:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aI == 1) != 0 {
		goto bp
	}
bq:
	eW = m.G1
	if eW == 0 {
		goto br
	}
bs:
	e6 = m.G1
	if e6 == 1 {
		j = W
		k = t
		l = h
		n = c
		o = d
		p = 7
		goto a
	}
	goto aJ
bj:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 12
	eG = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(aF)))
	eI = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	X = eH
	aG = eI
	aH = eJ
	goto bk
m:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bC
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = bB
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	goto bs
bl:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	aI = eQ
	goto bm
bn:
	m.StepsLeft = b - 1
	eS = Fn5104(m, X, aG, aH)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		bB = X
		bC = 0
		goto m
	}
	aJ = eS
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5210(m, aJ)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eV = m.G1
	if eV == bA {
		bB = aJ
		bC = bA
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	e9 = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	bE = e9
	goto U
V:
	m.G0 = s + 16
	m.StepsLeft = b
	return Y
X:
	bJ = 2
	fc = m.G1
	if fc == bJ {
		goto bt
	}
	Z = aN
	aP = 1
	aQ = bJ
bu:
	fk = m.G1
	if fk == 2 {
		goto bv
	}
	aR = 0
bw:
	fr = m.G1
	bK = 0
	if base.B2i32(fr == bK)|base.B2i32(aR == bK) != 0 {
		goto bx
	}
	aS = Z
by:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(aR == 1) != 0 {
		goto bz
	}
bA:
	fw = m.G1
	if fw == 0 {
		goto bB
	}
bC:
	fG = m.G1
	if fG == 1 {
		j = aN
		k = bF
		l = bG
		n = bH
		o = bI
		p = 8
		goto a
	}
	goto Y
bt:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 12
	fg = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = *(*int32)(unsafe.Add(a, uint32(aO)))
	fi = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	Z = fh
	aP = fi
	aQ = fj
	goto bu
n:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bN
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = bM
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = aQ
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	goto bC
bv:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aR = fq
	goto bw
bx:
	m.StepsLeft = b - 1
	fs = Fn10800(m, Z, aP, aQ)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		bM = Z
		bN = 0
		goto n
	}
	aS = fs
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5210(m, aS)
	a = m.M
	b = m.StepsLeft
	bL = 1
	fv = m.G1
	if fv == bL {
		bM = aS
		bN = bL
		goto n
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6267(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aJ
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
	cw = Fn12466(m, ac, aF, H, af)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = aQ
	bM = -1
	goto aj
ak:
	aQ = 70
	goto al
v:
	if 0 <= v {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, _consts[54]))
	if cK == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn5800(m, c9, a2)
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
	Fn10458(m, al)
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
	Fn5800(m, bb, dj-bb)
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
	Fn5800(m, bd, dm-bd)
	a = m.M
	b = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(d+48)))
	do = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5800(m, dn, do*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, d, 108)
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
	Fn5800(m, bg, dB)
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
	Fn5800(m, dY, bq)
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
	Fn10458(m, ar)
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
	Fn5800(m, bz, d8-bz)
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
	Fn5800(m, bB, eb-bB)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(e+48)))
	ed = *(*int32)(unsafe.Add(a, uint32(e+56)))
	m.StepsLeft = b - 1
	Fn5800(m, ec, ed*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, e, 108)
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
	es = *(*int32)(unsafe.Add(a, _consts[27]))
	X = es
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, X, 25238149, 0)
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
	bJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bJ
	aC = bJ
	aD = aB
	goto bd
be:
	m.StepsLeft = b - 1
	Fn10145(m, aC)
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
	e1 = *(*int32)(unsafe.Add(a, _consts[27]))
	aE = e1
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, aE, 27750368, 0)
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
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bg, bh, bi, bj, bk, j, bl, bm, bn, bo, bp, h, c, aw, ax int32
	var S, bq, br, bs, bt, bu, bv, bw, o, bx, by, T, ay, az, d, E int32
	var bz, U, bA, r, F, bB, V, aA, bC, bD, G, f, e, bE, aB, aC int32
	var aD, W, bF, aE, bG, X, bH, H, bI, aF, aG, aH, Y, bJ, aI, bK int32
	var Z, bL, aJ, I, s, bM, aa, bN, bO, bP, bQ, bR, p, bS, bT, bU int32
	var bV, bW, bX, ab, ac, ad, J, aK, aL, bY, bZ, b0, b1, b2, b3, b4 int32
	var aM, b5, b6, ae, aN, af, ag, b7, aO, b8, b9, aP, ca, cb, cc, cd int32
	var ce, cf, cg, q, ch, ci, cj, aQ, ck, aR, cl, K, aS, cm, cn, aT int32
	var co, cp, cq, cr, cs, ah, ct, aU, cu, cv, cw, cx, cy, cz, cA, aV int32
	var cB, aW, cC, L, cD, aX, aY, cE, cF, g, cG, aZ, a0, a1, cH, a2 int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, cP, cQ, cR, aj, cS, a3, ak, cT int32
	var N, al, am, an, cU, a4, cV, cW, cX, cY, cZ, ao, c0, c1, c2, O int32
	var ap, aq, c3, c4, c5, c6, c7, c8, c9, ar, da, a5, db, dc, as, dd int32
	var a6, de, df, a7, a8, dg, dh, di, dj, dk, dl, at, dm, dn, do, dp int32
	var dq, t, u, v, w, x, dr, ds, dt, du, dv, dw, k, dx, dy, dz int32
	var a9, dA, dB, P, Q, ba, y, R, dC, bb, l, dD, bc, z, bd, A int64
	var dE, dF, n, be, bf, i, au, av, B, C int64
	D = 0
	a9 = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	h = l0
	c = l1
	aw = D
	P = a9
	ax = D
	S = D
	Q = a9
i:
	bq = m.G1
	if bq == 2 {
		goto j
	}
	o = D
k:
	bx = m.G1
	if bx == 0 {
		goto l
	}
	az = l2
	d = aw
	E = ax
m:
	bz = m.G1
	if bz == 0 {
		goto n
	}
	G = h
	y = P
	f = E
	e = S
	R = Q
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	W = G
q:
	bF = m.G1
	aE = 0
	if base.B2i32(bF == aE)|base.B2i32(o == aE) != 0 {
		goto r
	}
	bb = R
s:
	X = W
	l = bb
c:
	bH = m.G1
	if bH == 0 {
		goto t
	}
	H = X
u:
	bI = m.G1
	if bI == 0 {
		goto v
	}
	Y = H
w:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	bc = y
y:
	Z = Y
	z = bc
d:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	I = Z
	s = c
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 2) != 0 {
		goto B
	}
	aR = I
C:
	cl = m.G1
	if cl == 0 {
		goto D
	}
	K = aR
	A = z
E:
	aS = 1
	cm = m.G1
	if cm|K == 0 {
		ak = base.I32_wrap_i64(A)<<(uint(aS)%32) | aS
		goto F
	}
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
	a3 = K
H:
	ak = a3
F:
	cT = m.G1
	if cT == 0 {
		goto I
	}
	N = ak
	al = s
	au = A
	am = f
	an = e
	av = l
e:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(o == 4) != 0 {
		goto J
	}
K:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 36
	bk = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dA = *(*int64)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dB = *(*int64)(unsafe.Add(a, uint32(j)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = bl
	c = bp
	aw = bm
	P = dA
	ax = bn
	S = bo
	Q = dB
	goto i
a:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = x
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(k)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = C
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 36
	m.StepsLeft = b
	return 0
j:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	o = bw
	goto k
l:
	by = m.G0
	T = by - 368
	m.G0 = T
	base.MemoryFill(m, T+16, int32(0), int32(352))
	ay = 2
	az = base.B2i32(h < ay)
	d = T
	E = ay
	goto m
n:
	if az != 0 {
		N = h
		al = c
		au = P
		am = E
		an = S
		av = Q
		goto e
	}
	U = 2
	if h != U {
		goto M
	}
	r = U
	F = E
N:
	if uint32(h) <= uint32(r) {
		V = U
		aA = r
		goto O
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r<<2+c)))
	V = bB
	aA = r + 1
O:
	if aA != h {
		N = h
		al = c
		au = P
		am = F
		an = V
		av = Q
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bD
	ba = -1
	G = base.B2i32(F == 2)
	y = ba
	f = F
	e = V
	R = ba
	goto o
M:
	bA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	r = 3
	F = bA
	goto N
p:
	if G != 0 {
		X = G
		l = R
		goto c
	}
	aB = 0
	aC = base.B2i32(f&1 == aB)
	if aC != aB {
		W = aC
		goto q
	}
	aD = f >> 1
	X = aD
	l = base.I64_extend_i32_s(aD)
	goto c
r:
	m.StepsLeft = b - 1
	dC = Fn7435(m, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		t = W
		u = c
		B = y
		v = f
		w = e
		C = R
		x = 0
		goto a
	}
	bb = dC
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = l
	H = base.B2i32(e == 2)
	goto u
v:
	if H != 0 {
		Z = H
		z = y
		goto d
	}
	aF = 0
	aG = base.B2i32(e&1 == aF)
	if aG != aF {
		Y = aG
		goto w
	}
	aH = e >> 1
	Z = aH
	z = base.I64_extend_i32_s(aH)
	goto d
x:
	m.StepsLeft = b - 1
	dD = Fn7435(m, e)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bK = m.G1
	if bK == aI {
		t = Y
		u = c
		B = y
		v = f
		w = e
		C = l
		x = aI
		goto a
	}
	bc = dD
	goto y
z:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = z
	aJ = d + 8
	I = aJ
	s = aJ
	goto A
B:
	aa = 0
	bN = m.G1
	if bN == 2 {
		goto P
	}
	ab = 3270
	ac = I
	ad = 3271
	J = s
	aK = aa
	aL = aa
Q:
	bY = m.G1
	if bY == 2 {
		goto R
	}
	aM = aa
S:
	b5 = m.G1
	if b5 == 0 {
		goto T
	}
	af = aK
	ag = aL
U:
	b7 = m.G1
	aO = 0
	if base.B2i32(b7 == aO)|base.B2i32(aM == aO) != 0 {
		goto V
	}
	aP = J
W:
	ca = m.G1
	if ca == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G1
	if ck == 1 {
		t = I
		u = s
		B = z
		v = f
		w = e
		C = l
		x = 2
		goto a
	}
	aR = aQ
	goto C
P:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ab = bS
	ac = bT
	ad = bU
	J = bV
	aK = bX
	aL = bW
	goto Q
Y:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = af
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	aQ = 0
	goto f
R:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aM = b4
	goto S
T:
	b6 = m.G0
	ae = b6 - 16
	m.G0 = ae
	m.StepsLeft = b - 1
	aN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aN
	af = aN
	ag = ae
	goto U
V:
	m.StepsLeft = b - 1
	b8 = Fn5253(m, af, ab, ac, ad, J)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto Y
	}
	aP = b8
	goto W
X:
	m.G0 = ag + 16
	aQ = aP
	goto f
D:
	bd = *(*int64)(unsafe.Add(a, uint32(d)+56))
	K = base.B2i32(2147483647 < uint64(bd+1073741824))
	A = bd
	goto E
G:
	aT = 0
	co = m.G1
	if co == 2 {
		goto Z
	}
	n = A
	aU = aT
	be = 0
aa:
	cu = m.G1
	if cu == 2 {
		goto ab
	}
	aV = aT
ac:
	cB = m.G1
	if cB == 0 {
		goto ad
	}
	L = aU
	i = be
ae:
	cD = m.G1
	aX = 0
	if base.B2i32(cD == aX)|base.B2i32(aV == aX) != 0 {
		goto af
	}
	g = L
ag:
	cG = m.G1
	if cG == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cS = m.G1
	if cS == 1 {
		t = K
		u = s
		B = A
		v = f
		w = e
		C = l
		x = 3
		goto a
	}
	a3 = aj
	goto H
Z:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 20
	cs = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cs)))
	dE = *(*int64)(unsafe.Add(a, uint32(ah)))
	dF = *(*int64)(unsafe.Add(a, uint32(ah)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	n = dE
	aU = ct
	be = dF
	goto aa
ai:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = n
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(ai)+12)) = i
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	aj = 0
	goto b
ab:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aV = cA
	goto ac
ad:
	if !(uint64(n+1073741824) <= 2147483647) {
		bf = n >> 63
		cC = *(*int32)(unsafe.Add(a, _consts[2]))
		L = cC
		i = bf ^ n - bf
		goto ae
	}
	aW = 1
	aj = base.I32_wrap_i64(n)<<(uint(aW)%32) | aW
	goto b
af:
	aY = 1
	m.StepsLeft = b - 1
	cE = Fn4174(m, L, 2, aY)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aY {
		goto ai
	}
	g = cE
	goto ag
ah:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ&16384 != 0 {
		goto aj
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(cH))) = i
	if 4294967296 <= uint64(i) {
		goto ak
	}
	a2 = base.B2i32(base.I32_wrap_i64(i) != 0)
al:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = a2
am:
	if n < 0 {
		goto an
	}
ao:
	aj = g
	goto b
aj:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto ap
	}
	a0 = 0
aq:
	if 4294967296 <= uint64(i) {
		goto ar
	}
	a1 = a0
as:
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ&-16744449 | a1
	goto am
ap:
	a0 = 32768
	goto aq
ar:
	a1 = 65536
	goto as
ak:
	a2 = 2
	goto al
an:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cI & -8193
	goto ao
I:
	m.G0 = d + 368
	m.StepsLeft = b
	return ak
J:
	a4 = 2
	cV = m.G1
	if cV == a4 {
		goto at
	}
	O = N
	ap = a4
	aq = 4
au:
	c3 = m.G1
	if c3 == 2 {
		goto av
	}
	ar = 0
aw:
	da = m.G1
	a5 = 0
	if base.B2i32(da == a5)|base.B2i32(ar == a5) != 0 {
		goto ax
	}
	as = O
ay:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(ar == 1) != 0 {
		goto az
	}
aA:
	df = m.G1
	if df == 0 {
		goto aB
	}
aC:
	dp = m.G1
	if dp == 1 {
		t = N
		u = al
		B = au
		v = am
		w = an
		C = av
		x = 4
		goto a
	}
	goto K
at:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 12
	cZ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	O = c0
	ap = c1
	aq = c2
	goto au
g:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = a8
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a7
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 12
	goto aC
av:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	ar = c9
	goto aw
ax:
	m.StepsLeft = b - 1
	db = Fn10800(m, O, ap, aq)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		a7 = O
		a8 = 0
		goto g
	}
	as = db
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5210(m, as)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	de = m.G1
	if de == a6 {
		a7 = as
		a8 = a6
		goto g
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6613(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, al, am, an, ao, ap, g, aq, ar, as, at, au, av, c, h, t int32
	var U, V, u, aw, ax, ay, az, aA, aB, aC, e, aD, aE, W, i, v int32
	var aF, aG, X, Y, G, w, f, aH, B, H, I, aI, Z, aJ, aK, aa int32
	var aL, ab, aM, C, J, ac, d, j, D, aN, aO, ad, aP, x, aQ, K int32
	var L, aR, ae, k, y, z, A, aS, aT, aU, af, N, O, P, aV, aW int32
	var E, aX, aY, aZ, ag, Q, R, S, a0, a1, F, a2, a3, a4, ah, ai int32
	var aj, ak, a5, a6, T, a7, a8, a9, l, n, o, p, q, ba, bb, bc int32
	var bd, be, bf, r, bg, bh, bi int32
	s = 0
	al = m.G1
	if al == 2 {
		goto c
	}
	c = l0
	h = l1
	t = s
	U = s
	V = s
	u = s
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	e = s
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	i = U
	v = V
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	G = t
	w = i
	f = u
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	I = G
l:
	aI = m.G1
	Z = 0
	if base.B2i32(aI == Z)|base.B2i32(e == Z) != 0 {
		goto m
	}
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	aa = I
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
	d = c
	j = aa
	D = w
r:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
	x = D
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	k = d
	y = j
	z = x
	A = f
b:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
	af = k
	N = y
	O = z
	P = A
y:
	aV = m.G1
	if aV == 0 {
		goto z
	}
	E = af
A:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
C:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
	ag = E
	Q = N
	R = O
	S = P
E:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	F = ag
G:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
	ah = F
	ai = Q
	aj = R
	ak = S
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	T = ah
M:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
	m.StepsLeft = b
	return
c:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aq
	h = av
	t = ar
	U = as
	V = at
	u = au
	goto d
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = q
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	e = aC
	goto f
g:
	aE = m.G0
	W = aE - 16
	m.G0 = W
	i = base.B2i32(c == 0)
	v = W
	goto h
i:
	if i != 0 {
		k = c
		y = t
		z = i
		A = u
		goto b
	}
	if c&3 != 0 {
		k = c
		y = t
		z = i
		A = u
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&31 != 12 {
		k = c
		y = t
		z = i
		A = u
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	G = Y
	w = Y
	f = X
	goto j
k:
	B = G
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27750592 {
		aa = B
		goto p
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if H != 0 {
		B = H
		goto Q
	}
	I = H
	goto l
m:
	m.StepsLeft = b - 1
	Fn5076(m, w, 27750592)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = c
		n = I
		o = w
		p = f
		q = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ab = c + 20
	if f&1 == 0 {
		goto R
	}
	C = ab
S:
	J = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if J&6 != 0 {
		goto T
	}
	ac = 1
U:
	if ac == 0 {
		af = C
		N = J
		O = w
		P = f
		goto y
	}
	d = C
	j = v + 12
	D = v + 8
	goto r
R:
	aM = *(*int32)(unsafe.Add(a, uint32(ab)))
	C = aM
	goto S
T:
	ac = J & 512
	goto U
s:
	m.StepsLeft = b - 1
	aO = Fn6597(m, d, j, D)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aP = m.G1
	if aP == ad {
		l = d
		n = j
		o = D
		p = f
		q = ad
		goto a
	}
	x = aO
	goto t
u:
	if x == 0 {
		ag = d
		Q = j
		R = x
		S = f
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(K) < uint32(h) {
		ah = d
		ai = j
		aj = x
		ak = K
		goto K
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aR != 2 {
		goto V
	}
	if L == 0 {
		goto W
	}
	ae = h + L
X:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
W:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = K - h
	m.G0 = v + 16
	m.StepsLeft = b
	return
V:
	ae = h + L
	goto X
v:
	m.StepsLeft = b - 1
	Fn5077(m, k, 25218793)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = k
		n = y
		o = z
		p = A
		q = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aW = *(*int32)(unsafe.Add(a, _consts[99]))
	E = aW
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, E, 25375014, 0)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = E
		n = N
		o = O
		p = P
		q = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a1 = *(*int32)(unsafe.Add(a, _consts[100]))
	F = a1
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25376763, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		l = F
		n = Q
		o = R
		p = S
		q = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	a6 = *(*int32)(unsafe.Add(a, _consts[3]))
	T = a6
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25375706, 0)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		l = T
		n = ai
		o = aj
		p = ak
		q = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	a2 = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(a2) <= uint32(q) {
		N = D
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Fn7024(m, f, C, g, r, i, e, af)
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
	Fn6781(m, f, C, i, 0, e)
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
	bh = Fn6733(m, f, p, o, 18, ai, ai)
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
	bm = Fn6736(m, f, p, o, 16, ao, G)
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
	bp = Fn9954(m, h)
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
	br = Fn6736(m, f, p, o, 38, as, k)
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
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bM, bN, bO, bP, bQ, c, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, A, f, d, aj, aR, H, aS, I, aT, J, K, b2, b3, b4 int32
	var b5, b6, b7, b8, k, b9, ca, aU, aV, cb, cc, L, w, N, cd, aW int32
	var ce, cf, g, cg, ch, O, ci, aX, aY, i, aZ, P, l, ak, cj, ck int32
	var cl, Q, cm, cn, a0, co, n, cp, cq, cr, x, cs, al, ct, cu, cv int32
	var cw, cx, R, cy, cz, cA, cB, B, S, am, T, cC, cD, cE, cF, cG int32
	var cH, cI, U, cJ, a1, cK, cL, V, cM, cN, a2, cO, an, cP, cQ, cR int32
	var a3, cS, ao, ap, aq, cT, cU, cV, cW, cX, cY, W, cZ, c0, c1, a4 int32
	var c2, X, c3, a5, Y, c4, c5, c6, a6, c7, a7, Z, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, c8, bi, C, aa, ab, D, c9, da, ac, y int32
	var bj, z, ar, as, j, bk, db, at, au, dc, bl, av, aw, E, bm, bn int32
	var bo, bp, bq, ax, ay, az, dd, br, F, G, de, bs, df, dg, dh, di int32
	var dj, bt, dk, dl, ad, bu, dm, aA, dn, do, dp, dq, dr, ds, dt, du int32
	var bv, dv, dw, aB, dx, bw, dy, dz, aC, dA, dB, dC, dD, dE, dF, bx int32
	var dG, dH, dI, by, dJ, aD, dK, bz, dL, aE, ae, dM, bA, dN, dO, dP int32
	var dQ, dR, bB, dS, dT, af, bC, dU, aF, dV, dW, dX, dY, dZ, d0, d1 int32
	var d2, bD, d3, d4, aG, d5, bE, d6, d7, aH, d8, d9, ea, eb, ec, ed int32
	var bF, ee, ef, eg, bG, eh, aI, ei, ej, ek, el, em, en, eo, ep, ag int32
	var eq, er, es, et, aJ, aK, aL, aM, eu, ev, ew, ex, ey, ez, eA, aN int32
	var eB, eC, aO, eD, eE, ah, aP, eF, bH, bI, eG, eH, aQ, eI, bJ, eJ int32
	var eK, bK, bL, eL, eM, eN, eO, eP, eQ, ai, eR, eS, eT, eU, eV, o int32
	var p, q, r, s, t, u, v, eW, eX, eY, eZ, e0, e1, e, e2, e3 int32
	var e4 int32
	h = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	A = l0
	f = l1
	d = l2
	aj = h
	aR = h
	H = h
	aS = h
	I = h
	aT = h
	J = h
	K = h
l:
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	k = h
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	L = aR
	w = aS
	N = aT
p:
	cd = m.G1
	aW = 0
	if base.B2i32(cd == aW)|base.B2i32(k == aW) != 0 {
		goto q
	}
	g = L
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	O = aj
t:
	ci = m.G1
	if ci == 0 {
		goto u
	}
	aX = O
	aY = J
v:
	i = aX
	aZ = H
	P = I
	l = aY
	ak = K
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto x
	}
	Q = aZ
y:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	n = Q
A:
	cp = m.G1
	if cp == 0 {
		goto B
	}
	x = ak
C:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	X = P
E:
	c3 = m.G1
	if c3 == 0 {
		goto F
	}
	Y = X
G:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	a6 = n
I:
	c7 = m.G1
	if c7 == 0 {
		goto J
	}
	ba = i
	bb = a6
	bc = l
K:
	bd = ba
	be = bb
	bf = Y
	bg = bc
	bh = x
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	bi = bd
	C = be
	aa = bf
	ab = bg
	D = bh
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	G = bi
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(k == 4) != 0 {
		goto Q
	}
	aD = f
R:
	dK = m.G1
	if dK == 0 {
		goto S
	}
	aE = aD
	ae = g
T:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
	aI = aE
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
X:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(k == 6) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 44
	bQ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = bR
	f = b1
	d = bS
	aj = bT
	aR = bU
	H = bV
	aS = bW
	I = b0
	aT = bX
	J = bY
	K = bZ
	goto l
a:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = v
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 44
	m.StepsLeft = b
	return 0
m:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	k = b8
	goto n
o:
	ca = m.G0
	aU = ca - 16
	m.G0 = aU
	aV = f + 4
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	w = aU
	N = aV
	goto p
q:
	m.StepsLeft = b - 1
	ce = Fn7032(m, A, L, d)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		o = f
		p = aj
		q = L
		r = H
		s = I
		t = J
		u = K
		v = 0
		goto a
	}
	g = ce
	goto r
s:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	O = base.B2i32(uint32(ch) < 2)
	goto t
u:
	if O != 0 {
		bd = O
		be = H
		bf = I
		bg = J
		bh = K
		goto L
	}
	aX = 4
	aY = 1
	goto v
x:
	ck = *(*int32)(unsafe.Add(a, uint32(N)))
	cl = *(*int32)(unsafe.Add(a, uint32(i+ck)))
	Q = cl
	goto y
z:
	m.StepsLeft = b - 1
	cn = Fn7032(m, A, Q, d)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	co = m.G1
	if co == a0 {
		o = f
		p = i
		q = g
		r = Q
		s = P
		t = l
		u = ak
		v = a0
		goto a
	}
	n = cn
	goto A
B:
	cq = *(*int32)(unsafe.Add(a, uint32(N)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+i)))
	x = cr
	goto C
D:
	al = 0
	ct = m.G1
	if ct == 2 {
		goto ab
	}
	B = g
	S = n
	am = al
	T = al
ac:
	cC = m.G1
	if cC == 2 {
		goto ad
	}
	U = al
ae:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(U == a1) != 0 {
		goto af
	}
	V = am
ag:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(U == 1) != 0 {
		goto ah
	}
	an = T
ai:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(U == 2) != 0 {
		goto aj
	}
	a3 = B
ak:
	cS = m.G1
	if cS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		o = f
		p = i
		q = g
		r = n
		s = P
		t = l
		u = x
		v = 2
		goto a
	}
	X = a4
	goto E
ab:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(R)))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	B = cy
	S = cB
	am = cz
	T = cA
	goto ac
c:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aq
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = B
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ap
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	a4 = 0
	goto e
ad:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	U = cI
	goto ae
af:
	m.StepsLeft = b - 1
	cK = Fn4561(m, B)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		ao = am
		ap = T
		aq = 0
		goto c
	}
	V = cK
	goto ag
ah:
	m.StepsLeft = b - 1
	cN = Fn4561(m, S)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cO = m.G1
	if cO == a2 {
		ao = V
		ap = T
		aq = a2
		goto c
	}
	an = cN
	goto ai
aj:
	m.StepsLeft = b - 1
	cQ = Fn4597(m, B, S, V, an)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ao = V
		ap = an
		aq = 2
		goto c
	}
	a3 = cQ
	goto ak
al:
	a4 = a3
	goto e
F:
	a5 = base.B2i32(X == 0)
	if X == 0 {
		bi = i
		C = n
		aa = a5
		ab = l
		D = x
		goto N
	}
	Y = a5
	goto G
H:
	m.StepsLeft = b - 1
	c5 = Fn9607(m, g, n)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		o = f
		p = i
		q = g
		r = n
		s = Y
		t = l
		u = x
		v = 3
		goto a
	}
	a6 = c5
	goto I
J:
	a7 = i + 4
	Z = l + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	a9 = base.B2i32(uint32(Z) < uint32(a8))
	if uint32(Z) < uint32(a8) {
		i = a7
		aZ = a9
		P = Y
		l = Z
		ak = x
		goto w
	}
	ba = a7
	bb = a9
	bc = Z
	goto K
M:
	m.G0 = w + 16
	m.StepsLeft = b
	return g
O:
	da = m.G0
	ac = da - 16
	m.G0 = ac
	y = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	bj = 8
	z = *(*int32)(unsafe.Add(a, uint32(D+bj)))
	ar = *(*int32)(unsafe.Add(a, uint32(d+60)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+bj)))
	j = *(*int32)(unsafe.Add(a, uint32(d+112)))
	bk = as + j<<2
	db = *(*int32)(unsafe.Add(a, uint32(bk)))
	if uint32(db) <= uint32(z) {
		goto am
	}
	bp = j - 8
	if uint32(bp) <= uint32(j) {
		goto an
	}
	bq = 0
ao:
	ax = bk - 4
	ay = j
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ay) <= uint32(bq) {
		goto d
	}
	az = ay - 1
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if uint32(z) < uint32(dd) {
		ax = ax - 4
		ay = az
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d+112))) = az
	F = az + y
b:
	m.G0 = ac + 16
	G = F
	goto P
d:
	m.StepsLeft = b - 1
	Fn11662(m, ac+8, ar, z, y)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(d+112))) = br - y
	F = br
	goto b
am:
	at = j + 1
	au = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(at) < uint32(au) {
		goto aq
	}
ar:
	F = j + y
	goto b
as:
	bl = j + 9
	if uint32(bl) < uint32(au) {
		goto at
	}
	av = au
au:
	if uint32(av) <= uint32(at) {
		goto d
	}
	aw = j<<2 + as + 4
	E = j
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(z) < uint32(bm) {
		goto aw
	}
	if bm == z {
		goto ax
	}
	bo = E + 1
	if av-1 != bo {
		aw = aw + 4
		E = bo
		goto av
	}
	goto d
aq:
	dc = *(*int32)(unsafe.Add(a, uint32(as+at<<2)))
	if uint32(dc) <= uint32(z) {
		goto as
	}
	goto ar
at:
	av = bl
	goto au
aw:
	*(*int32)(unsafe.Add(a, uint32(d+112))) = E
	F = E + y
	goto b
ax:
	bn = E + 1
	*(*int32)(unsafe.Add(a, uint32(d+112))) = bn
	F = bn + y
	goto b
an:
	bq = bp
	goto ao
Q:
	bs = 0
	df = m.G1
	if df == 2 {
		goto ay
	}
	ad = g
	bu = bs
az:
	dm = m.G1
	if dm != 0 {
		goto aA
	}
	aA = 0
aB:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aC
	}
	bv = bs
aD:
	if base.B2i32(dn == 0)|base.B2i32(bv == 0) != 0 {
		goto aE
	}
	aB = ad
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		o = f
		p = G
		q = g
		r = C
		s = aa
		t = ab
		u = D
		v = 4
		goto a
	}
	aD = by
	goto R
aH:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ad
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aA
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 8
	by = 0
	goto f
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(bt)))
	dl = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ad = dk
	bu = dl
	goto az
aA:
	aA = bu
	goto aB
aC:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bv = du
	goto aD
aE:
	m.StepsLeft = b - 1
	dv = Fn4561(m, ad)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aH
	}
	aB = dv
	goto aF
aG:
	if aB < 0 {
		aC = aA
		goto g
	}
	bw = aB & 16777215
	dy = *(*int32)(unsafe.Add(a, _consts[28]))
	if dy <= bw {
		aC = 0
		goto g
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bw<<4)+uint32(_consts[29])))
	aC = dz
g:
	by = aC
	goto f
S:
	bz = aD + 4
	dL = *(*int32)(unsafe.Add(a, uint32(bz)))
	aE = bz
	ae = dL
	goto T
U:
	bA = 0
	dN = m.G1
	if dN == 2 {
		goto aI
	}
	af = C
	bC = bA
aJ:
	dU = m.G1
	if dU != 0 {
		goto aK
	}
	aF = 0
aL:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aM
	}
	bD = bA
aN:
	if base.B2i32(dV == 0)|base.B2i32(bD == 0) != 0 {
		goto aO
	}
	aG = af
aP:
	d5 = m.G1
	if d5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eh = m.G1
	if eh == 1 {
		o = aE
		p = G
		q = ae
		r = C
		s = aa
		t = ab
		u = D
		v = 5
		goto a
	}
	aI = bG
	goto V
aR:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = af
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = aF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bG = 0
	goto h
aI:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(bB)))
	dT = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	af = dS
	bC = dT
	goto aJ
aK:
	aF = bC
	goto aL
aM:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bD = d2
	goto aN
aO:
	m.StepsLeft = b - 1
	d3 = Fn4561(m, af)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto aR
	}
	aG = d3
	goto aP
aQ:
	if aG < 0 {
		aH = aF
		goto i
	}
	bE = aG & 16777215
	d6 = *(*int32)(unsafe.Add(a, _consts[28]))
	if d6 <= bE {
		aH = 0
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bE<<4)+uint32(_consts[29])))
	aH = d7
i:
	bG = aH
	goto h
W:
	ej = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(w))) = ae
	goto X
Y:
	el = m.G1
	if el == 2 {
		goto aS
	}
	aJ = A
	aK = G
	aL = 25353464
	aM = w
aT:
	eu = m.G1
	if eu == 2 {
		goto aU
	}
	aN = 0
aV:
	eB = m.G1
	if eB == 0 {
		goto aW
	}
	ah = aJ
	aP = aM
aX:
	eF = m.G1
	bH = 0
	if base.B2i32(eF == bH)|base.B2i32(aN == bH) != 0 {
		goto aY
	}
	aQ = ah
aZ:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aN == 1) != 0 {
		goto a0
	}
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
a3:
	eU = m.G1
	if eU == 1 {
		o = aI
		p = G
		q = ae
		r = C
		s = aa
		t = ab
		u = D
		v = 6
		goto a
	}
	goto Z
aS:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	er = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aJ = eq
	aK = er
	aL = es
	aM = et
	goto aT
j:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bL
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bK
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aP
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 16
	goto a3
aU:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aN = eA
	goto aV
aW:
	eC = m.G0
	aO = eC - 16
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = aM
	m.StepsLeft = b - 1
	eD = Fn7109(m, aJ)
	a = m.M
	b = m.StepsLeft
	eE = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ah = eD
	aP = eE
	goto aX
aY:
	bI = 0
	m.StepsLeft = b - 1
	eG = Fn5035(m, 2, ah, aK, -1, bI, aL, aP)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		bK = ah
		bL = bI
		goto j
	}
	aQ = eG
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn5210(m, aQ)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	eJ = m.G1
	if eJ == bJ {
		bK = aQ
		bL = bJ
		goto j
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = Fn6733(m, c, u, -1, 14, J, J)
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
	aY = Fn6743(m, c, i, v, e)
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
	a8 = Fn6733(m, c, z, -1, 14, ag, ag)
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
	bc = Fn6743(m, c, i, N, k)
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
func Fn7247(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bG, bH, bI, bJ, bK, k, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var c, aG, ah, aH, x, aI, N, B, f, bU, bV, bW, bX, bY, bZ, b0 int32
	var g, b1, b2, aJ, aK, b3, ai, v, C, b4, aL, O, b5, b6, b7, b8 int32
	var b9, D, ca, cb, cc, cd, ce, P, Q, aj, ak, al, cf, cg, ch, ci int32
	var cj, ck, cl, am, cm, aM, aN, cn, co, E, cp, cq, aO, aP, cr, cs int32
	var aQ, ct, aR, aS, cu, aT, aU, cv, cw, cx, cy, cz, cA, F, cB, cC int32
	var cD, aV, cE, y, cF, G, cG, aW, e, cH, aX, cI, cJ, cK, cL, cM int32
	var an, cN, cO, cP, R, w, aY, cQ, cR, cS, cT, cU, cV, cW, S, cX int32
	var cY, ao, d, cZ, aZ, ap, c0, a0, c1, c2, T, c3, c4, c5, U, c6 int32
	var c7, a1, c8, aq, c9, V, ar, da, db, dc, a2, dd, as, at, au, de int32
	var df, dg, dh, di, dj, av, dk, dl, dm, a3, a4, dn, h, do, a5, dp int32
	var aw, i, dq, dr, ds, H, dt, du, z, a6, dv, a7, a8, dw, dx, dy int32
	var dz, dA, W, dB, dC, dD, dE, X, Y, Z, ax, dF, dG, dH, dI, dJ int32
	var dK, dL, ay, dM, a9, dN, dO, az, ba, dP, aA, dQ, dR, bb, dS, bc int32
	var dT, bd, be, bf, dU, dV, dW, dX, dY, dZ, aa, d0, d1, d2, bg, d3 int32
	var A, d4, d5, d6, I, d7, d8, d9, ab, ea, eb, ec, bh, ac, bi, ad int32
	var ae, ed, af, J, ee, ef, eg, ag, eh, aB, bj, bk, bl, bm, bn, bo int32
	var bp, bq, ei, aC, br, bs, bt, bu, bv, bw, ej, aD, ek, el, em, en int32
	var eo, bx, ep, eq, K, by, er, es, et, eu, ev, ew, ex, aE, ey, ez int32
	var bz, L, bA, eA, eB, bB, eC, eD, eE, eF, aF, eG, bC, eH, eI, bD int32
	var bE, eJ, eK, eL, eM, eN, eO, bF, eP, eQ, eR, eS, eT, l, n, o int32
	var p, q, r, s, t, eU, eV, eW, eX, eY, eZ, u, e0, e1, e2 int32
	j = 0
	bG = m.G1
	if bG == 2 {
		goto j
	}
	c = l0
	aG = j
	ah = j
	aH = j
	x = j
	aI = j
	N = j
	B = j
	f = j
k:
	bU = m.G1
	if bU == 2 {
		goto l
	}
	g = j
m:
	b1 = m.G1
	if b1 == 0 {
		goto n
	}
	ai = aG
	v = aH
	C = aI
o:
	b4 = m.G1
	aL = 0
	if base.B2i32(b4 == aL)|base.B2i32(g == aL) != 0 {
		goto p
	}
	y = ai
q:
	cF = m.G1
	if cF != 0 {
		goto r
	}
	G = base.B2i32(y == 2)
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	e = N
u:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	h = B
w:
	do = m.G1
	if do == 0 {
		goto x
	}
	aw = y
	i = G
y:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	H = aw
A:
	dt = m.G1
	du = m.G1
	if du != 0 {
		goto B
	}
	z = H & -3
C:
	if z != 0 {
		goto D
	}
	a6 = 1
E:
	if a6 != 0 {
		goto F
	}
	ac = H
	bi = i
	ad = z
	ae = f
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	af = c
	J = bi
I:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 7) != 0 {
		goto J
	}
	ag = ac
K:
	eh = m.G1
	if eh == 0 {
		goto L
	}
	bj = af
M:
	bk = bj
	bl = ag
	bm = J
	bn = ad
	bo = e
	bp = h
	bq = ae
N:
	ei = m.G1
	if ei == 0 {
		goto O
	}
	aC = bk
	br = bl
	bs = bm
	bt = bn
	bu = bo
	bv = bp
	bw = bq
P:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 8) != 0 {
		goto Q
	}
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 36
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = bL
	aG = bT
	ah = bM
	aH = bN
	x = bP
	aI = bO
	N = bQ
	B = bR
	f = bS
	goto k
a:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = t
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 36
	m.StepsLeft = b
	return 0
l:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	g = b0
	goto m
n:
	b2 = m.G0
	aJ = b2 - 16
	m.G0 = aJ
	aK = c + 160
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	ai = aK
	v = b3
	C = aJ
	goto o
p:
	O = 0
	b5 = m.G1
	if b5 == 2 {
		goto T
	}
	P = c
	Q = v
	aj = O
	ak = O
	al = O
U:
	cf = m.G1
	if cf == 2 {
		goto V
	}
	am = O
W:
	cm = m.G1
	aM = 0
	if base.B2i32(cm == aM)|base.B2i32(am == aM) != 0 {
		goto X
	}
	E = ak
Y:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto Z
	}
	aO = base.B2i32(E != 2)
aa:
	if aO != 0 {
		goto ab
	}
	aP = 1
ac:
	if aP != 0 {
		goto ad
	}
	aS = E
ae:
	cu = m.G1
	if cu == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cE = m.G1
	if cE == 1 {
		l = c
		n = ai
		o = ah
		p = x
		q = N
		r = B
		s = f
		t = 0
		goto a
	}
	y = aV
	goto q
T:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 20
	b9 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	cb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	P = ca
	Q = ce
	aj = cb
	ak = cc
	al = cd
	goto U
d:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aU
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(F))) = P
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = al
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	aV = 0
	goto c
V:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	am = cl
	goto W
X:
	aN = 0
	m.StepsLeft = b - 1
	cn = Fn6849(m, P, Q, aN)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aT = ak
		aU = aN
		goto d
	}
	E = cn
	goto Y
Z:
	aO = al
	goto aa
ab:
	aP = cp
	goto ac
ad:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(am == 1) != 0 {
		goto ag
	}
	aR = E
ah:
	aS = aR
	goto ae
ag:
	m.StepsLeft = b - 1
	cs = Fn6852(m, P, Q, aj)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ct = m.G1
	if ct == aQ {
		aT = E
		aU = aQ
		goto d
	}
	aR = cs
	goto ah
af:
	aV = aS
	goto c
r:
	G = ah
	goto s
t:
	if G != 0 {
		e = c + 32
		goto u
	}
	aW = c + 172
	*(*int32)(unsafe.Add(a, uint32(aW))) = y
	bk = aW
	bl = y
	bm = G
	bn = x
	bo = N
	bp = B
	bq = f
	goto N
v:
	aX = 0
	cI = m.G1
	if cI == 2 {
		goto ai
	}
	R = 25331769
	w = 16
	aY = aX
aj:
	cQ = m.G1
	if cQ == 2 {
		goto ak
	}
	S = aX
al:
	cX = m.G1
	if cX == 0 {
		goto am
	}
	d = aY
an:
	cZ = m.G1
	if cZ == 0 {
		goto ao
	}
	ap = R
ap:
	c0 = m.G1
	a0 = 0
	if base.B2i32(c0 == a0)|base.B2i32(S == a0) != 0 {
		goto aq
	}
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
	T = ap
e:
	c3 = m.G1
	if c3 == 0 {
		goto at
	}
	U = T
au:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(S == 1) != 0 {
		goto av
	}
	aq = U
aw:
	c9 = m.G1
	if c9 == 0 {
		goto ax
	}
	V = aq
	ar = w
ay:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(S == 2) != 0 {
		goto az
	}
	a2 = V
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a4 = 1
	dn = m.G1
	if dn == a4 {
		l = c
		n = y
		o = G
		p = x
		q = e
		r = B
		s = f
		t = a4
		goto a
	}
	h = a3
	goto w
ai:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	cO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	R = cN
	w = cP
	aY = cO
	goto aj
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = d
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 12
	a3 = 0
	goto f
ak:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	S = cW
	goto al
am:
	cY = m.G0
	ao = cY - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = 1610612736
	d = ao
	goto an
ao:
	if R != 0 {
		T = R
		goto e
	}
	aZ = 25404065
	if w == 0 {
		T = aZ
		goto e
	}
	ap = aZ
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5072(m, 25298818, 755, 25209256, 25342255)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		as = ap
		at = w
		au = 0
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	c4 = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c4
	c5 = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+30)) = uint16(c5)
	U = d + 4
	goto au
av:
	m.StepsLeft = b - 1
	c7 = Fn9477(m, U)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c8 = m.G1
	if c8 == a1 {
		as = U
		at = w
		au = a1
		goto b
	}
	aq = c7
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	V = d + 4
	ar = d + 30
	goto ay
az:
	m.StepsLeft = b - 1
	db = Fn9451(m, 28507696, V, ar)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		as = V
		at = ar
		au = 2
		goto b
	}
	a2 = db
	goto aA
aB:
	m.G0 = d + 32
	a3 = a2
	goto f
x:
	a5 = c + 164
	dp = *(*int32)(unsafe.Add(a, uint32(a5)))
	aw = a5
	i = dp
	goto y
z:
	m.StepsLeft = b - 1
	dr = Fn5974(m, i, v)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		l = c
		n = aw
		o = i
		p = x
		q = e
		r = h
		s = f
		t = 2
		goto a
	}
	H = dr
	goto A
B:
	z = x
	goto C
D:
	a6 = dt
	goto E
F:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto aC
	}
	A = H
aD:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 4) != 0 {
		goto aE
	}
	I = z
aF:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 5) != 0 {
		goto aG
	}
	ab = f
aH:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 6) != 0 {
		goto aI
	}
	bh = i
aJ:
	ac = A
	bi = bh
	ad = I
	ae = ab
	goto G
aC:
	a7 = 2
	a8 = 0
	dw = m.G1
	if dw == a7 {
		goto aK
	}
	X = a7
	Y = v
	Z = 1
	ax = a8
aL:
	dF = m.G1
	if dF == 2 {
		goto aM
	}
	ay = a8
aN:
	dM = m.G1
	a9 = 0
	if base.B2i32(dM == a9)|base.B2i32(ay == a9) != 0 {
		goto aO
	}
	az = ax
aP:
	if Z != 0 {
		goto aQ
	}
	ba = 1
aR:
	dP = m.G1
	if dP != 0 {
		goto aS
	}
	aA = ba
aT:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(ay == 1) != 0 {
		goto aU
	}
	bc = X
aV:
	dT = m.G1
	if dT == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d3 = m.G1
	if d3 == 1 {
		l = c
		n = H
		o = i
		p = z
		q = e
		r = h
		s = f
		t = 3
		goto a
	}
	A = bg
	goto aD
aK:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X = dB
	Y = dE
	Z = dC
	ax = dD
	goto aL
h:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bf
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = be
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 16
	bg = 0
	goto g
aM:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ay = dL
	goto aN
aO:
	m.StepsLeft = b - 1
	dN = Fn4563(m, Y)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		bd = Z
		be = ax
		bf = 0
		goto h
	}
	az = dN
	goto aP
aQ:
	ba = 2
	goto aR
aS:
	aA = Z
	goto aT
aU:
	m.StepsLeft = b - 1
	dR = Fn5425(m, X, Y, az, aA)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dS = m.G1
	if dS == bb {
		bd = aA
		be = az
		bf = bb
		goto h
	}
	bc = dR
	goto aV
aW:
	bg = bc
	goto g
aE:
	m.StepsLeft = b - 1
	d5 = Fn9472(m, v)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		l = c
		n = A
		o = i
		p = z
		q = e
		r = h
		s = f
		t = 4
		goto a
	}
	I = d5
	goto aF
aG:
	m.StepsLeft = b - 1
	d8 = Fn9472(m, A)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		l = c
		n = A
		o = i
		p = I
		q = e
		r = h
		s = f
		t = 5
		goto a
	}
	ab = d8
	goto aH
aI:
	m.StepsLeft = b - 1
	eb = Fn5990(m, i, I, ab)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		l = c
		n = A
		o = i
		p = I
		q = e
		r = h
		s = ab
		t = 6
		goto a
	}
	bh = eb
	goto aJ
H:
	af = c + 168
	J = C + 12
	goto I
J:
	m.StepsLeft = b - 1
	ef = Fn7094(m, e, h, v, ac, 0, J)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		l = af
		n = ac
		o = J
		p = ad
		q = e
		r = h
		s = ae
		t = 7
		goto a
	}
	ag = ef
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if aB != 0 {
		aC = aB
		br = ag
		bs = J
		bt = ad
		bu = e
		bv = h
		bw = ae
		goto P
	}
	bj = aB
	goto M
O:
	m.G0 = C + 16
	m.StepsLeft = b
	return 2
Q:
	aD = 0
	ek = m.G1
	if ek == 2 {
		goto aX
	}
	K = aC
	by = aD
aY:
	er = m.G1
	if er == 2 {
		goto aZ
	}
	aE = aD
a0:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	L = by
	bA = aD
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
a4:
	eB = m.G1
	bB = 0
	if base.B2i32(eB == bB)|base.B2i32(aE == bB) != 0 {
		goto a5
	}
a6:
	eD = m.G1
	if eD == 0 {
		goto a7
	}
a8:
	eE = m.G1
	if eE == 0 {
		goto a9
	}
	aF = L
ba:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(aE == 1) != 0 {
		goto bb
	}
bc:
	eI = m.G1
	if eI == 0 {
		goto bd
	}
be:
	eS = m.G1
	if eS == 1 {
		l = aC
		n = br
		o = bs
		p = bt
		q = bu
		r = bv
		s = bw
		t = 8
		goto a
	}
	goto R
aX:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 8
	eo = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bx)))
	eq = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	K = ep
	by = eq
	goto aY
i:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bE
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = K
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bD
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	goto be
aZ:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aE = ex
	goto a0
a1:
	ez = m.G0
	bz = ez - 16
	m.G0 = bz
	L = bz
	bA = base.B2i32(4294967287 < uint32(K-9))
	goto a2
a3:
	if bA != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5066(m, 25295284, L)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		bD = L
		bE = 0
		goto i
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.StepsLeft = b - 1
	eF = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	aF = eF
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn5245(m, aF, K)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eH = m.G1
	if eH == bC {
		bD = aF
		bE = bC
		goto i
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, a9, ba, bb, bc, bd, u, be, bf, bg, bh, v, w, au, av, bi int32
	var bj, bk, bl, bm, bn, bo, h, bp, bq, aw, H, c, br, ax, ay, I int32
	var J, Z, aa, bs, az, ab, bt, bu, bv, bw, bx, ac, by, bz, bA, x int32
	var aA, aB, bB, bC, bD, bE, bF, bG, bH, aC, bI, aD, bJ, K, L, bK int32
	var aE, ad, bL, bM, k, bN, ae, aF, bO, aG, aH, bP, bQ, bR, bS, bT int32
	var bU, af, bV, bW, bX, aI, bY, ag, bZ, f, d, aJ, b0, y, b1, b2 int32
	var r, b3, b4, b5, aK, b6, ah, b7, ai, b8, aL, b9, N, z, ca, aj int32
	var cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, cl, ak, O, P, Q int32
	var aM, aN, cm, cn, co, cp, cq, cr, cs, al, ct, cu, am, aO, cv, cw int32
	var cx, R, S, an, cy, aP, aQ, cz, cA, i, cB, cC, aR, T, U, ao int32
	var cD, aS, aT, aU, cE, aV, aW, aX, aY, cF, aZ, cG, cH, a0, a1, a2 int32
	var a3, cI, cJ, cK, cL, cM, cN, t, cO, cP, cQ, a4, cR, e, cS, cT int32
	var a5, ap, cU, cV, cW, V, W, aq, cX, cY, cZ, ar, c0, A, B, C int32
	var c1, X, D, c2, a6, c3, c4, c5, c6, as, c7, a7, c8, c9, a8, g int32
	var da, l, n, o, p, db, dc, dd, de, df, dg, E, dh, di, dj int32
	var dk, j, dl, F, at, G, q float64
	Y = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	v = l0
	w = l1
	au = Y
	av = Y
	j = float64(0)
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	h = Y
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	H = au
	c = av
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	J = v
	Z = w
	aa = H
o:
	bs = m.G1
	az = 0
	if base.B2i32(bs == az)|base.B2i32(h == az) != 0 {
		goto p
	}
	ag = Z
q:
	bZ = m.G1
	if bZ == 0 {
		g = ag
		goto a
	}
	f = J
	d = ag
	aJ = aa
r:
	b0 = m.G1
	if b0 != 0 {
		goto s
	}
	y = base.B2i32(d == 0)
t:
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	r = y
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
x:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	ah = d
z:
	b7 = m.G1
	if b7 == 0 {
		g = ah
		goto a
	}
	ai = ah
A:
	b8 = m.G1
	if b8 == 0 {
		goto B
	}
	N = ai
	z = r
	F = j
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
	e = N
E:
	cS = m.G1
	if cS == 0 {
		goto F
	}
	ap = f
G:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	cW = m.G1
	if cW == 0 {
		g = e
		goto a
	}
	V = ap
	W = e
	aq = z
	at = F
J:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	ar = W
L:
	c0 = m.G1
	if c0 == 0 {
		g = ar
		goto a
	}
	A = V
	B = ar
	C = aq
	G = at
c:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	X = A
	D = B
N:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	c4 = m.G1
	if c4 == 0 {
		goto Q
	}
	as = X
R:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 6) != 0 {
		goto S
	}
	a8 = D
T:
	g = a8
a:
	da = m.G1
	if da == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dk = *(*float64)(unsafe.Add(a, uint32(u)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = be
	w = bh
	au = bf
	av = bg
	j = dk
	goto i
b:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = p
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = c
	*(*float64)(unsafe.Add(a, uint32(E)+16)) = q
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 24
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
	h = bo
	goto k
l:
	bq = m.G0
	aw = bq - 16
	m.G0 = aw
	H = base.B2i32(w&1 == 0)
	c = aw
	goto m
n:
	if H != 0 {
		f = v
		d = w
		aJ = H
		goto r
	}
	ax = w - 1
	ay = base.B2i32(ax < 0)
	I = v + ax
	if ay == base.B2i32(I < v) {
		g = I
		goto a
	}
	J = I>>1 ^ -2147483648
	Z = I
	aa = ay
	goto o
p:
	ab = 0
	bt = m.G1
	if bt == 2 {
		goto V
	}
	x = J
	aA = ab
	aB = ab
W:
	bB = m.G1
	if bB == 2 {
		goto X
	}
	aC = ab
Y:
	bI = m.G1
	if bI == 0 {
		goto Z
	}
	K = aA
	L = aB
aa:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(aC == aE) != 0 {
		goto ab
	}
	k = K
ac:
	bN = m.G1
	if bN == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bY = m.G1
	if bY == 1 {
		l = J
		n = Z
		o = aa
		q = j
		p = 0
		goto b
	}
	ag = aI
	goto q
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 12
	bx = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	bz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	x = by
	aA = bz
	aB = bA
	goto W
ae:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(af))) = x
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = L
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	aI = 0
	goto e
X:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aC = bH
	goto Y
Z:
	aD = x >> 31
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
	K = bJ
	L = aD ^ x - aD
	goto aa
ab:
	ad = 1
	m.StepsLeft = b - 1
	bL = Fn4174(m, K, ad, ad)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ad {
		goto ae
	}
	k = bL
	goto ac
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae&16384 != 0 {
		goto af
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = L
	aG = ae
	aH = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = aH
	if x < 0 {
		goto ah
	}
ai:
	aI = k
	goto e
af:
	aF = ae&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	aG = aF
	aH = L
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(k))) = aG & -8193
	goto ai
s:
	y = aJ
	goto t
u:
	if y != 0 {
		A = f
		B = d
		C = y
		G = j
		goto c
	}
	if d&2 != 0 {
		A = f
		B = d
		C = y
		G = j
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	r = b2&31 - 4
	goto v
w:
	switch r {
	case 0:
		ai = d
		goto A
	default:
		A = f
		B = d
		C = r
		G = j
		goto c
	case 6:
	case 10:
		V = f
		W = d
		aq = r
		at = j
		goto J
	}
	goto x
y:
	m.StepsLeft = b - 1
	b5 = Fn4248(m, d, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b6 = m.G1
	if b6 == aK {
		l = f
		n = d
		o = r
		q = j
		p = aK
		goto b
	}
	ah = b5
	goto z
B:
	dl = *(*float64)(unsafe.Add(a, uint32(ai+12)))
	aL = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	b9 = *(*int32)(unsafe.Add(a, _consts[68]))
	N = aL
	z = b9
	F = dl
	goto C
D:
	aj = 0
	cb = m.G1
	if cb == 2 {
		goto aj
	}
	ak = N
	O = z
	P = 4
	Q = 20
	aM = aj
	aN = aj
ak:
	cm = m.G1
	if cm == 2 {
		goto al
	}
	al = aj
am:
	ct = m.G1
	if ct == 0 {
		goto an
	}
	R = ak
	S = aM
	an = aN
ao:
	cy = m.G1
	aP = 0
	if base.B2i32(cy == aP)|base.B2i32(al == aP) != 0 {
		goto ap
	}
	i = R
aq:
	cB = m.G1
	cC = m.G1
	if cC != 0 {
		goto ar
	}
	aR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if i&3 != 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T&31 != 26 {
		goto d
	}
	if T&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T & -131078
	aT = T
	aU = aR
as:
	cE = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	aV = aT
	aW = aU
	aX = base.B2i32(cE&64 == 0)
at:
	if aX != 0 {
		goto au
	}
	aY = 1
av:
	if aY != 0 {
		goto aw
	}
ax:
	cH = m.G1
	if cH == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		l = f
		n = N
		o = z
		q = F
		p = 2
		goto b
	}
	e = a4
	goto E
aj:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 24
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ak = cg
	O = cl
	P = ch
	Q = ci
	aM = cj
	aN = ck
	goto ak
g:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a3
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a2
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = an
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	a4 = 0
	goto f
al:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	al = cs
	goto am
an:
	cu = m.G0
	am = cu - 16
	m.G0 = am
	aO = 12
	cv = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+aO)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw+328)))
	R = cx
	S = am
	an = am + aO
	goto ao
ap:
	aQ = 1
	m.StepsLeft = b - 1
	cz = Fn5599(m, R, O, P, aQ, Q, an)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == aQ {
		a0 = R
		a1 = P
		a2 = Q
		a3 = 0
		goto g
	}
	i = cz
	goto aq
ar:
	aV = P
	aW = Q
	aX = O
	goto at
d:
	U = int32(uint32(aR-12) >> 2)
	ao = 127
	cD = base.B2i32(uint32(U) < uint32(ao))
	if uint32(U) < uint32(ao) {
		goto az
	}
	aS = ao
aA:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aS<<19 | 1610612736
	aT = cD
	aU = U
	goto as
az:
	aS = U
	goto aA
au:
	aY = cB
	goto av
aw:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(al == 1) != 0 {
		goto aB
	}
aC:
	goto ax
aB:
	m.StepsLeft = b - 1
	Fn5600(m, i)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cG = m.G1
	if cG == aZ {
		a0 = i
		a1 = aV
		a2 = aW
		a3 = aZ
		goto g
	}
	goto aC
ay:
	m.G0 = S + 16
	a4 = i
	goto f
F:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = base.F64_add(F, base.F64_convert_i32_s(f>>1))
	if e == 0 {
		g = e
		goto a
	}
	if e&3 != 0 {
		g = e
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	a5 = cT & 8
	if a5 != 0 {
		g = e
		goto a
	}
	ap = a5
	goto G
H:
	m.StepsLeft = b - 1
	Fn10560(m, e)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		l = ap
		n = e
		o = z
		q = F
		p = 3
		goto b
	}
	goto I
K:
	m.StepsLeft = b - 1
	cY = Fn4477(m, W, V)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		l = V
		n = W
		o = aq
		q = at
		p = 4
		goto b
	}
	ar = cY
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	X = c + 12
	D = c + 8
	goto N
O:
	a6 = 1
	m.StepsLeft = b - 1
	Fn7386(m, X, D, a6)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a6 {
		l = X
		n = D
		o = C
		q = G
		p = 5
		goto b
	}
	goto P
Q:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = c6
	goto R
S:
	a7 = 1
	m.StepsLeft = b - 1
	c8 = Fn10834(m, as, 43, a7, c)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == a7 {
		l = as
		n = D
		o = C
		q = G
		p = 6
		goto b
	}
	a8 = c8
	goto T
U:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
}
func Fn7598(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bf, bg, bh, bi, bj, K, bk, bl, bm, h, c, ap, bn, bo, bp int32
	var bq, br, bs, bt, i, bu, aq, v, ar, d, L, g, bv, N, bw, bx int32
	var as, O, at, by, j, bz, au, av, bA, bB, bC, bD, aw, k, bE, bF int32
	var bG, bH, bI, l, bJ, bK, bL, bM, bN, bO, e, ax, P, ay, Q, R int32
	var bP, bQ, bR, bS, bT, bU, bV, S, bW, bX, az, bY, T, w, bZ, aA int32
	var U, b0, aB, b1, b2, n, b3, b4, b5, b6, aC, o, V, b7, aD, b8 int32
	var E, W, X, b9, ca, aE, cb, aF, cc, cd, aG, x, aH, ce, aI, Y int32
	var cf, aJ, aK, aL, aM, aN, cg, ch, ci, cj, ck, cl, p, cm, cn, co int32
	var aO, cp, Z, cq, cr, F, cs, ct, aP, cu, aa, cv, aQ, aR, cw, aS int32
	var aT, cx, cy, cz, aU, G, cA, cB, H, cC, cD, cE, ab, cF, q, cG int32
	var cH, cI, cJ, cK, r, cL, cM, cN, cO, cP, cQ, f, aV, ac, aW, ad int32
	var ae, cR, cS, cT, cU, cV, cW, cX, af, cY, cZ, aX, c0, ag, y, c1 int32
	var aY, ah, c2, aZ, c3, c4, s, c5, c6, c7, c8, a0, t, ai, c9, a1 int32
	var da, I, aj, ak, db, dc, a2, dd, a3, de, df, a4, z, a5, dg, a6 int32
	var al, dh, a7, a8, a9, ba, bb, di, dj, dk, dl, dm, dn, u, do, dp int32
	var dq, bc, dr, am, ds, dt, J, du, dv, dw, an, bd, dx, be, A, dy int32
	var B, C, dz, dA, dB, dC, dD, dE, ao, dF, dG, dH int32
	D = 0
	bf = m.G1
	if bf == 2 {
		goto q
	}
	h = l0
	c = l1
	ap = D
r:
	bn = m.G1
	if bn == 2 {
		goto s
	}
	i = D
t:
	bu = m.G1
	if bu == 0 {
		goto u
	}
	d = h
	L = D
	g = ap
v:
	bv = m.G1
	if bv == 0 {
		goto w
	}
	N = L
x:
	bw = m.G1
	if bw == 0 {
		goto y
	}
	O = N
	at = D
z:
	by = m.G1
	if by == 0 {
		goto A
	}
B:
	bD = m.G1
	aw = 0
	if base.B2i32(bD == aw)|base.B2i32(i == aw) != 0 {
		goto C
	}
	Z = d
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	F = Z
F:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	aa = F
H:
	cv = m.G1
	if cv == 0 {
		goto I
	}
	aR = aa
J:
	cw = m.G1
	if cw == 0 {
		goto K
	}
	G = aR
e:
	cA = m.G1
	if cA == 0 {
		goto L
	}
	H = G
M:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	cE = m.G1
	if cE == 0 {
		goto P
	}
	ab = H
Q:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	am = ab
S:
	ds = m.G1
	if ds == 0 {
		goto T
	}
	J = am
U:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	an = J
W:
	if an != 0 {
		goto X
	}
	bd = 0
Y:
	dx = m.G1
	if dx != 0 {
		goto Z
	}
	be = bd
aa:
	A = be
b:
	dy = m.G1
	if dy == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 12
	bj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	bl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	h = bk
	c = bl
	ap = bm
	goto r
a:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = C
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = B
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = g
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	m.StepsLeft = b
	return 0
s:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	i = bt
	goto t
u:
	if h == 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	v = h + 4
c:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	d = 6
	L = base.B2i32(ar == c)
	g = ar
	goto v
h:
	switch h {
	case 0:
		v = 28506244
		goto c
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if h&1 != 0 {
		goto ae
	}
	aq = 28507740
af:
	v = aq
	goto c
ad:
	v = 28506240
	goto c
ac:
	v = 28506236
	goto c
ae:
	aq = 28506172
	goto af
w:
	if L != 0 {
		A = d
		goto b
	}
	N = base.B2i32(c == 0)
	goto x
y:
	if N != 0 {
		G = d
		goto e
	}
	if c&3 != 0 {
		G = d
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bx & 31
	O = as
	at = base.B2i32(as == 2)
	goto z
A:
	if at != 0 {
		aR = d
		goto J
	}
	if O == 3 {
		ab = d
		goto Q
	}
	if O != 28 {
		G = d
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if g == j {
		A = d
		goto b
	}
	if j == 0 {
		goto d
	}
	if j&3 != 0 {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if bz&31 != 2 {
		goto d
	}
	au = 88
	av = int32(*(*uint16)(unsafe.Add(a, uint32(j+au))))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(g+au))))
	if uint32(bA) <= uint32(av) {
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g+52)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+av<<2)))
	if j == bC {
		A = d
		goto b
	}
d:
	goto B
C:
	k = 0
	bE = m.G1
	if bE == 2 {
		goto ag
	}
	e = c
	ax = k
	P = k
	ay = k
	Q = k
	R = k
ah:
	bP = m.G1
	if bP == 2 {
		goto ai
	}
	S = k
aj:
	bW = m.G1
	if bW == 0 {
		goto ak
	}
	T = ax
	w = ay
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
	U = T
an:
	b0 = m.G1
	aB = 0
	if base.B2i32(b0 == aB)|base.B2i32(S == aB) != 0 {
		goto ao
	}
	n = U
ap:
	b3 = m.G1
	if b3 == 0 {
		goto aq
	}
	o = P
	V = Q
ar:
	b7 = m.G1
	if b7 == 0 {
		goto as
	}
	E = n
	W = V
	X = R
at:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(S == 1) != 0 {
		goto au
	}
	aF = E
av:
	cc = m.G1
	if cc == 0 {
		goto aw
	}
	aG = o
ax:
	x = aG
f:
	if x != 0 {
		goto ay
	}
	aH = e + 16
az:
	ce = m.G1
	if ce != 0 {
		goto aA
	}
	aI = aH
aB:
	Y = aI
i:
	cf = m.G1
	if cf == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cp = m.G1
	if cp == 1 {
		B = d
		C = 0
		goto a
	}
	Z = aO
	goto D
ag:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	bK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bJ
	ax = bO
	P = bK
	ay = bL
	Q = bM
	R = bN
	goto ah
k:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aN
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aM
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	aO = 0
	goto j
ai:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	S = bV
	goto aj
ak:
	bX = m.G0
	az = bX - 16
	m.G0 = az
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	T = base.B2i32(bY&1 == 0)
	w = az
	goto al
am:
	if T == 0 {
		goto aD
	}
aE:
	Y = e + 16
	goto i
aF:
	U = aA
	goto an
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if aA != 0 {
		goto aF
	}
	goto aE
ao:
	m.StepsLeft = b - 1
	b1 = Fn4301(m)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aJ = U
		aK = P
		aL = Q
		aM = R
		aN = 0
		goto k
	}
	n = b1
	goto ap
aq:
	if n == 0 {
		goto l
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(n+72))))
	if b4 != 0 {
		goto l
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(n+73))))
	if b5 == 0 {
		Y = e + 16
		goto i
	}
l:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aC = 0
	o = aC
	V = base.B2i32(b6&1 == aC)
	goto ar
as:
	if V != 0 {
		x = o
		goto f
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+96)))
	if aD == 0 {
		x = o
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	E = b8
	W = aD
	X = w + 12
	goto at
au:
	m.StepsLeft = b - 1
	ca = Fn9383(m, W, E, X)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cb = m.G1
	if cb == aE {
		aJ = E
		aK = o
		aL = W
		aM = X
		aN = aE
		goto k
	}
	aF = ca
	goto av
aw:
	if aF == 0 {
		x = o
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aG = cd
	goto ax
ay:
	aH = x
	goto az
aA:
	aI = e
	goto aB
aC:
	m.G0 = w + 16
	aO = Y
	goto j
E:
	cr = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	F = cr
	goto F
G:
	m.StepsLeft = b - 1
	ct = Fn7600(m, g, F)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cu = m.G1
	if cu == aP {
		B = F
		C = aP
		goto a
	}
	aa = ct
	goto H
I:
	if aa != 0 {
		goto aG
	}
	aQ = 0
aH:
	m.StepsLeft = b
	return aQ
aG:
	aQ = 6
	goto aH
K:
	aS = 88
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(c+aS))))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(g+aS))))
	if uint32(cx) <= uint32(aT) {
		A = 0
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g+52)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+aT<<2)))
	if c == cz {
		goto aI
	}
	aU = 0
aJ:
	m.StepsLeft = b
	return aU
aI:
	aU = 6
	goto aJ
L:
	cB = *(*int32)(unsafe.Add(a, _consts[1]))
	H = cB
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, H, 25289497, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		B = H
		C = 2
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	q = 0
	cG = m.G1
	if cG == 2 {
		goto aK
	}
	f = c
	aV = q
	ac = q
	aW = q
	ad = q
	ae = q
aL:
	cR = m.G1
	if cR == 2 {
		goto aM
	}
	af = q
aN:
	cY = m.G1
	if cY == 0 {
		goto aO
	}
	ag = aV
	y = aW
aP:
	c1 = m.G1
	if c1 == 0 {
		goto aQ
	}
	ah = ag
aR:
	c2 = m.G1
	aZ = 0
	if base.B2i32(c2 == aZ)|base.B2i32(af == aZ) != 0 {
		goto aS
	}
	s = ah
aT:
	c5 = m.G1
	if c5 == 0 {
		goto aU
	}
	t = ac
	ai = ad
aV:
	c9 = m.G1
	if c9 == 0 {
		goto aW
	}
	I = s
	aj = ai
	ak = ae
aX:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(af == 1) != 0 {
		goto aY
	}
	a3 = I
aZ:
	de = m.G1
	if de == 0 {
		goto a0
	}
	a4 = t
a1:
	z = a4
g:
	if z != 0 {
		goto a2
	}
	a5 = f + 16
a3:
	dg = m.G1
	if dg != 0 {
		goto a4
	}
	a6 = a5
a5:
	al = a6
m:
	dh = m.G1
	if dh == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dr = m.G1
	if dr == 1 {
		B = ab
		C = 3
		goto a
	}
	am = bc
	goto S
aK:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 24
	cK = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(r)))
	cM = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f = cL
	aV = cQ
	ac = cM
	aW = cN
	ad = cO
	ae = cP
	goto aL
o:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bb
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ba
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	bc = 0
	goto n
aM:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	af = cX
	goto aN
aO:
	cZ = m.G0
	aX = cZ - 16
	m.G0 = aX
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	ag = base.B2i32(c0&1 == 0)
	y = aX
	goto aP
aQ:
	if ag == 0 {
		goto a7
	}
a8:
	al = f + 16
	goto m
a9:
	ah = aY
	goto aR
a7:
	aY = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if aY != 0 {
		goto a9
	}
	goto a8
aS:
	m.StepsLeft = b - 1
	c3 = Fn4301(m)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a7 = ah
		a8 = ac
		a9 = ad
		ba = ae
		bb = 0
		goto o
	}
	s = c3
	goto aT
aU:
	if s == 0 {
		goto p
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+72))))
	if c6 != 0 {
		goto p
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+73))))
	if c7 == 0 {
		al = f + 16
		goto m
	}
p:
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	a0 = 0
	t = a0
	ai = base.B2i32(c8&1 == a0)
	goto aV
aW:
	if ai != 0 {
		z = t
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f+96)))
	if a1 == 0 {
		z = t
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	I = da
	aj = a1
	ak = y + 12
	goto aX
aY:
	m.StepsLeft = b - 1
	dc = Fn9383(m, aj, I, ak)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dd = m.G1
	if dd == a2 {
		a7 = I
		a8 = t
		a9 = aj
		ba = ak
		bb = a2
		goto o
	}
	a3 = dc
	goto aZ
a0:
	if a3 == 0 {
		z = t
		goto g
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)+12))
	a4 = df
	goto a1
a2:
	a5 = z
	goto a3
a4:
	a6 = f
	goto a5
a6:
	m.G0 = y + 16
	bc = al
	goto n
T:
	dt = *(*int32)(unsafe.Add(a, uint32(am+44)))
	J = dt
	goto U
V:
	m.StepsLeft = b - 1
	dv = Fn7600(m, g, J)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		B = J
		C = 4
		goto a
	}
	an = dv
	goto W
X:
	bd = 6
	goto Y
Z:
	be = an
	goto aa
ab:
	m.StepsLeft = b
	return A
}
func Fn7601(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aO, aP, aQ, aR, aS, g, aT, aU, aV, aW, aX, aY, aZ, e, b int32
	var aq, h, i, ar, d, a0, a1, a2, a3, a4, a5, a6, l, a7, a8, as int32
	var p, q, a9, ba, r, at, ai, H, au, aj, av, aw, I, J, s, bb int32
	var ak, ax, K, bc, ay, al, bd, be, bf, bg, bh, az, bi, bj, aA, aB int32
	var bk, bl, bm, bn, bo, bp, bq, aC, br, bs, aD, bt, L, N, bu, bv int32
	var aE, O, bw, aF, bx, by, aG, am, bz, bA, bB, bC, bD, bE, bF, aH int32
	var bG, bH, bI, aI, bJ, f, bK, bL, bM, bN, aJ, n, P, bO, an, bP int32
	var Q, t, u, bQ, bR, aK, bS, R, bT, bU, aL, o, S, T, U, aM int32
	var bV, aN, V, W, X, Y, Z, bW, bX, aa, bY, bZ, b0, ao, b1, v int32
	var w, x, y, z, b2, b3, ab, b4, b5, b6, ac, ad, ae, af, ag, ah int32
	var b7, b8, ap, b9, ca, cb, A, B, C, D, E, F, G, cc, cd, ce int32
	var cf, cg, ch, j, ci, cj, ck int32
	k = 0
	aO = m.G1
	if aO == 2 {
		goto i
	}
	e = l0
	b = l1
	aq = k
	h = k
	i = k
	ar = k
	d = k
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	l = k
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	p = aq
	q = ar
n:
	a9 = m.G1
	if a9 == 0 {
		goto o
	}
	I = p
	J = h
	s = i
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	K = I
r:
	bc = m.G1
	ay = 0
	if base.B2i32(bc == ay)|base.B2i32(l == ay) != 0 {
		goto s
	}
	f = J
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	n = K
	P = s
v:
	bO = m.G1
	if bO == 0 {
		goto w
	}
	Q = f
	t = P
	u = d
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	R = Q
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	aL = n
B:
	o = aL
	S = R
	T = t
	U = u
b:
	if o != 0 {
		goto C
	}
	aM = b + 16
D:
	bV = m.G1
	if bV != 0 {
		goto E
	}
	aN = aM
F:
	V = o
	W = S
	X = T
	Y = U
	Z = aN
e:
	bW = m.G1
	if bW == 0 {
		goto G
	}
	aa = Z
H:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	ao = aa
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	v = ao
	w = V
	x = W
	y = X
	z = Y
c:
	b2 = m.G1
	if b2 == 0 {
		goto L
	}
	ab = e
M:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
O:
	b6 = m.G1
	if b6 == 0 {
		goto P
	}
	ac = ab
	ad = v
	ae = w
	af = x
	ag = y
	ah = z
d:
	b7 = m.G1
	if b7 == 0 {
		goto Q
	}
	ap = ac
R:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 4) != 0 {
		goto S
	}
T:
	cb = m.G1
	if cb == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = aT
	b = aZ
	aq = aU
	h = aV
	i = aW
	ar = aX
	d = aY
	goto j
a:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = G
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = F
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 28
	m.StepsLeft = c
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	l = a6
	goto l
m:
	a8 = m.G0
	as = a8 - 16
	m.G0 = as
	p = base.B2i32(e == 0)
	q = as
	goto n
o:
	if p != 0 {
		v = b
		w = p
		x = h
		y = i
		z = d
		goto c
	}
	if e&3 != 0 {
		v = b
		w = p
		x = h
		y = i
		z = d
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	r = ba & 31
	at = 2
	if base.B2i32(uint32(at) <= uint32(r-at))&base.B2i32(r != 28) != 0 {
		v = b
		w = r
		x = h
		y = i
		z = d
		goto c
	}
	if b == 0 {
		ac = e
		ad = b
		ae = r
		af = h
		ag = i
		ah = d
		goto d
	}
	if b&3 != 0 {
		ac = e
		ad = b
		ae = r
		af = h
		ag = i
		ah = d
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	H = ai & 31
	au = 2
	aj = base.B2i32(uint32(H-au) < uint32(au))
	if aj == 0 {
		goto V
	}
	aw = H
W:
	I = base.B2i32(ai&65536 == 0)
	J = aw
	s = aj
	goto p
V:
	av = base.B2i32(H != 28)
	if H != 28 {
		ac = e
		ad = b
		ae = ai
		af = av
		ag = aj
		ah = d
		goto d
	}
	aw = av
	goto W
q:
	if I == 0 {
		goto X
	}
	ax = I
Y:
	V = ax
	W = J
	X = s
	Y = d
	Z = b + 16
	goto e
Z:
	K = ak
	goto r
X:
	ak = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if ak != 0 {
		goto Z
	}
	ax = ak
	goto Y
s:
	al = 0
	bd = m.G1
	if bd == 2 {
		goto aa
	}
	aA = al
	aB = al
ab:
	bk = m.G1
	if bk == 2 {
		goto ac
	}
	aC = al
ad:
	br = m.G1
	if br == 0 {
		goto ae
	}
	L = aA
	N = aB
af:
	bu = m.G1
	if bu == 0 {
		goto ag
	}
	O = L
ah:
	bw = m.G1
	aF = 0
	if base.B2i32(bw == aF)|base.B2i32(aC == aF) != 0 {
		goto ai
	}
	aG = O
aj:
	am = aG
f:
	bz = m.G1
	if bz == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bJ = m.G1
	if bJ == 1 {
		A = e
		B = b
		C = K
		D = J
		E = s
		F = d
		G = 0
		goto a
	}
	f = aI
	goto t
aa:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(az)))
	bj = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bi
	aB = bj
	goto ab
al:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = O
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	aI = 0
	goto g
ac:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aC = bq
	goto ad
ae:
	bs = m.G0
	aD = bs - 16
	m.G0 = aD
	bt = *(*int32)(unsafe.Add(a, _consts[104]))
	L = bt
	N = aD
	goto af
ag:
	if L == 0 {
		goto am
	}
	bv = *(*int32)(unsafe.Add(a, _consts[105]))
	if bv == 0 {
		am = L
		goto f
	}
	m.StepsLeft = c - 1
	aE = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aE
	O = aE
	goto ah
am:
	am = 28490368
	goto f
ai:
	m.StepsLeft = c - 1
	bx = Fn11147(m, O)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto al
	}
	aG = bx
	goto aj
ak:
	m.G0 = N + 16
	aI = am
	goto g
u:
	if f == 0 {
		goto h
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f+72))))
	if bL != 0 {
		goto h
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f+73))))
	if bM == 0 {
		V = K
		W = f
		X = s
		Y = d
		Z = b + 16
		goto e
	}
h:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aJ = 0
	n = aJ
	P = base.B2i32(bN&1 == aJ)
	goto v
w:
	if P != 0 {
		o = n
		S = f
		T = P
		U = d
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+96)))
	if an == 0 {
		o = n
		S = f
		T = an
		U = d
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = bP
	t = an
	u = q + 12
	goto x
y:
	m.StepsLeft = c - 1
	bR = Fn9383(m, t, Q, u)
	a = m.M
	c = m.StepsLeft
	aK = 1
	bS = m.G1
	if bS == aK {
		A = e
		B = b
		C = n
		D = Q
		E = t
		F = u
		G = aK
		goto a
	}
	R = bR
	goto z
A:
	if R == 0 {
		o = n
		S = R
		T = t
		U = u
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aL = bU
	goto B
C:
	aM = o
	goto D
E:
	aN = b
	goto F
G:
	bX = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	aa = bX
	goto H
I:
	m.StepsLeft = c - 1
	bZ = Fn7600(m, e, aa)
	a = m.M
	c = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		A = e
		B = aa
		C = V
		D = W
		E = X
		F = Y
		G = 2
		goto a
	}
	ao = bZ
	goto J
K:
	m.G0 = q + 16
	m.StepsLeft = c
	return ao
L:
	b3 = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = b3
	goto M
N:
	m.StepsLeft = c - 1
	Fn5036(m, ab, 25289497, 0)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		A = ab
		B = v
		C = w
		D = x
		E = y
		F = z
		G = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	b8 = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = b8
	goto R
S:
	m.StepsLeft = c - 1
	Fn5036(m, ap, 25289497, 0)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		A = ap
		B = ad
		C = ae
		D = af
		E = ag
		F = ah
		G = 4
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7647(m *base.Module, l0 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, a8, a9, ba, bb, bc, L, bd, be, c, ap, bf, bg, bh, bi, bj int32
	var bk, bl, d, bm, N, bn, bo, w, bp, bq, x, br, aq, ar, bs, bt int32
	var bu, bv, bw, O, bx, by, bz, l, P, as, bA, bB, bC, bD, bE, bF int32
	var bG, at, bH, n, bI, au, av, bJ, bK, y, bL, aw, bM, bN, z, bO int32
	var bP, bQ, bR, bS, bT, Q, bU, bV, bW, R, bX, A, bY, bZ, S, b0 int32
	var b1, b2, b3, b4, b5, ax, b6, b7, T, U, b8, b9, ca, cb, cc, cd int32
	var ce, cf, ay, cg, ch, ci, cj, ck, cl, cm, cn, az, co, cp, cq, aA int32
	var cr, cs, aB, ct, cu, o, cv, cw, B, cx, aC, cy, cz, cA, cB, cC int32
	var V, cD, cE, cF, p, W, aD, cG, cH, cI, cJ, cK, cL, cM, aE, cN int32
	var q, cO, aF, aG, cP, cQ, C, cR, aH, cS, cT, D, cU, cV, cW, cX int32
	var cY, cZ, X, c0, c1, c2, Y, c3, E, c4, aI, Z, c5, c6, c7, c8 int32
	var c9, da, aJ, db, F, dc, dd, de, df, dg, dh, di, aa, dj, aK, dk int32
	var dl, dm, aL, aM, dn, aN, do, dp, dq, aO, dr, ds, dt, du, dv, dw int32
	var aP, dx, dy, dz, dA, dB, aQ, dC, dD, G, dE, aR, dF, dG, dH, dI int32
	var dJ, ab, dK, dL, dM, r, ac, aS, dN, dO, dP, dQ, dR, dS, dT, aT int32
	var dU, s, dV, aU, aV, dW, dX, H, dY, aW, dZ, d0, I, d1, d2, d3 int32
	var d4, d5, d6, ad, d7, d8, d9, ae, ea, J, eb, aX, af, ec, ed, ee int32
	var t, ef, eg, K, eh, ei, ej, u, ek, el, aY, aZ, em, en, eo, ag int32
	var ep, ah, eq, er, es, et, eu, ev, a0, ew, ex, ai, aj, ey, ez, eA int32
	var eB, eC, eD, eE, eF, a1, eG, eH, eI, eJ, eK, eL, eM, eN, a2, eO int32
	var eP, eQ, eR, eS, f, g, h, eT, eU, eV, eW, eX, eY, ak, eZ, e0 int32
	var e1 int32
	var e2, e, e3, e4, al, e5, k, a3, a4, a5, a6, a7, am, v, e6, an float64
	var j, e7, i float64
	ao = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	c = l0
	ap = ao
	e = float64(0)
l:
	bf = m.G1
	if bf == 2 {
		goto m
	}
	d = ao
n:
	bm = m.G1
	if bm != 0 {
		goto o
	}
	N = base.B2i32(c == 0)
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	w = N
r:
	bp = m.G1
	if bp == 0 {
		goto s
	}
	x = w
t:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(d == aq) != 0 {
		goto u
	}
	A = x
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	S = A
x:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	aB = S
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	o = aB
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	B = o
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	E = B
H:
	c4 = m.G1
	if c4 == 0 {
		goto I
	}
	Z = E
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	am = e
L:
	dB = m.G1
	if dB == 0 {
		goto M
	}
	aQ = Z
	v = am
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
	G = aQ
P:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	J = G
R:
	eb = m.G1
	if eb == 0 {
		goto S
	}
	af = J
T:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	an = v
V:
	ee = m.G1
	if ee == 0 {
		goto W
	}
	t = af
	j = an
b:
	ef = m.G1
	if ef == 0 {
		goto X
	}
	K = t
Y:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 6) != 0 {
		goto Z
	}
	u = K
aa:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto ab
	}
	aY = base.B2i32(u == 0)
ac:
	if aY != 0 {
		goto ad
	}
	aZ = 1
ae:
	if aZ != 0 {
		goto af
	}
	ah = c
ag:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(d == 8) != 0 {
		goto ah
	}
ai:
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	e2 = *(*float64)(unsafe.Add(a, uint32(L)+8))
	be = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c = bd
	ap = be
	e = e2
	goto l
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = h
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = f
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = g
	*(*float64)(unsafe.Add(a, uint32(ak)+8)) = i
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	m.StepsLeft = b
	return float64(0)
m:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = bl
	goto n
o:
	N = ap
	goto p
q:
	if N == 0 {
		goto ak
	}
al:
	w = base.B2i32(c&1 == 0)
	goto r
ak:
	bo = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		aB = bo
		goto B
	}
	goto al
s:
	if w != 0 {
		S = w
		goto x
	}
	bq = *(*int32)(unsafe.Add(a, _consts[2]))
	x = bq
	goto t
u:
	ar = 0
	bs = m.G1
	if bs == 2 {
		goto am
	}
	l = x
	P = 3505
	as = ar
an:
	bA = m.G1
	if bA == 2 {
		goto ao
	}
	at = ar
ap:
	bH = m.G1
	if bH == 0 {
		goto aq
	}
	n = as
ar:
	bI = m.G1
	au = 0
	if base.B2i32(bI == au)|base.B2i32(at == au) != 0 {
		goto as
	}
	y = l
at:
	bL = m.G1
	if bL == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		f = c
		g = x
		i = e
		h = 0
		goto a
	}
	A = R
	goto v
am:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 12
	bw = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	by = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	l = bx
	P = by
	as = bz
	goto an
av:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = av
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 12
	R = 0
	goto c
ao:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	at = bG
	goto ap
aq:
	if l != 0 {
		n = 0
		goto ar
	}
	R = 1
	goto c
as:
	av = 0
	m.StepsLeft = b - 1
	bJ = Fn10825(m, l, P, av)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto av
	}
	y = bJ
	goto at
au:
	if y == 0 {
		z = n
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aw == 0 {
		z = n
		goto d
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bM&15 == 7 {
		z = n
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(y)))
	z = int32(uint32(bN)>>20) & 1
d:
	R = z
	goto c
w:
	bZ = base.B2i32(A == 0)
	if A == 0 {
		t = bZ
		j = e
		goto b
	}
	m.StepsLeft = b
	return base.F64_convert_i32_s(c >> 1)
y:
	b1 = m.G1
	if b1 == 2 {
		goto aw
	}
	T = c
	U = 25187701
ax:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ay
	}
	ay = 0
az:
	if base.B2i32(b8 == 0)|base.B2i32(ay == 0) != 0 {
		goto aA
	}
aB:
	ch = m.G1
	if ch == 0 {
		goto aC
	}
aD:
	aA = 1
	cr = m.G1
	if cr == aA {
		f = c
		g = S
		i = e
		h = aA
		goto a
	}
	goto z
aw:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b7 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	T = b6
	U = b7
	goto ax
aE:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(az))) = T
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = U
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	goto aD
ay:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ay = cf
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5099(m, T, U, 25176511)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	o = cu&31 - 4
	goto D
E:
	switch o {
	case 0:
		goto aF
	default:
		t = o
		j = e
		goto b
	case 6:
	case 11:
		aQ = o
		v = e
		goto N
	}
	cw = *(*int32)(unsafe.Add(a, _consts[2]))
	B = cw
	goto F
aF:
	e3 = *(*float64)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b
	return e3
G:
	aC = 0
	cy = m.G1
	if cy == 2 {
		goto aG
	}
	p = B
	W = 3505
	aD = aC
aH:
	cG = m.G1
	if cG == 2 {
		goto aI
	}
	aE = aC
aJ:
	cN = m.G1
	if cN == 0 {
		goto aK
	}
	q = aD
aL:
	cO = m.G1
	aF = 0
	if base.B2i32(cO == aF)|base.B2i32(aE == aF) != 0 {
		goto aM
	}
	C = p
aN:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		f = c
		g = B
		i = e
		h = 2
		goto a
	}
	E = Y
	goto H
aG:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(V)))
	cE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	p = cD
	W = cE
	aD = cF
	goto aH
aP:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aG
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = q
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	Y = 0
	goto e
aI:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aE = cM
	goto aJ
aK:
	if p != 0 {
		q = 0
		goto aL
	}
	Y = 1
	goto e
aM:
	aG = 0
	m.StepsLeft = b - 1
	cP = Fn10825(m, p, W, aG)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aP
	}
	C = cP
	goto aN
aO:
	if C == 0 {
		D = q
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aH == 0 {
		D = q
		goto f
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cS&15 == 7 {
		D = q
		goto f
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	D = int32(uint32(cT)>>20) & 1
f:
	Y = D
	goto e
I:
	aI = base.B2i32(E == 0)
	if E == 0 {
		t = aI
		j = e
		goto b
	}
	Z = aI
	goto J
K:
	c6 = m.G1
	if c6 == 2 {
		goto aQ
	}
	F = c
	al = float64(0)
aR:
	dc = m.G1
	if dc == 2 {
		goto aS
	}
	aa = 0
aT:
	dj = m.G1
	aK = 0
	if base.B2i32(dj == aK)|base.B2i32(aa == aK) != 0 {
		goto aU
	}
	k = al
aV:
	dl = m.G1
	dm = m.G1
	if dm != 0 {
		goto aW
	}
	aL = base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000)))
aX:
	if aL != 0 {
		goto aY
	}
	aM = 1
aZ:
	if aM != 0 {
		goto a0
	}
	a5 = k
a1:
	dq = m.G1
	if dq == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dA = m.G1
	if dA == 1 {
		f = c
		g = Z
		i = e
		h = 3
		goto a
	}
	am = a7
	goto L
aQ:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aJ)))
	e4 = *(*float64)(unsafe.Add(a, uint32(aJ)+4))
	F = db
	al = e4
	goto aR
j:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aO
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = F
	*(*float64)(unsafe.Add(a, uint32(aP)+4)) = a6
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	a7 = float64(0)
	goto i
aS:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aa = di
	goto aT
aU:
	m.StepsLeft = b - 1
	e5 = Fn4234(m, F)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		a6 = al
		aO = 0
		goto j
	}
	k = e5
	goto aV
aW:
	aL = F
	goto aX
aY:
	aM = dl
	goto aZ
a0:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(aa == 1) != 0 {
		goto a3
	}
a4:
	dp = m.G1
	if dp != 0 {
		goto a5
	}
	if base.F64_lt(k, float64(0)) != 0 {
		goto a6
	}
	a3 = math.Float64frombits(uint64(0x7ff0000000000000))
a7:
	a4 = a3
a8:
	a5 = a4
	goto a1
a3:
	m.StepsLeft = b - 1
	Fn5054(m, 25273388, 0)
	a = m.M
	b = m.StepsLeft
	aN = 1
	do = m.G1
	if do == aN {
		a6 = k
		aO = aN
		goto j
	}
	goto a4
a5:
	a4 = k
	goto a8
a6:
	a3 = math.Float64frombits(uint64(0xfff0000000000000))
	goto a7
a2:
	a7 = a5
	goto i
M:
	m.StepsLeft = b
	return am
O:
	dD = *(*int32)(unsafe.Add(a, _consts[107]))
	G = dD
	goto P
Q:
	aR = 0
	dF = m.G1
	if dF == 2 {
		goto a9
	}
	r = G
	ac = 3505
	aS = aR
ba:
	dN = m.G1
	if dN == 2 {
		goto bb
	}
	aT = aR
bc:
	dU = m.G1
	if dU == 0 {
		goto bd
	}
	s = aS
be:
	dV = m.G1
	aU = 0
	if base.B2i32(dV == aU)|base.B2i32(aT == aU) != 0 {
		goto bf
	}
	H = r
bg:
	dY = m.G1
	if dY == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ea = m.G1
	if ea == 1 {
		f = c
		g = G
		i = v
		h = 4
		goto a
	}
	J = ae
	goto R
a9:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	r = dK
	ac = dL
	aS = dM
	goto ba
bi:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aV
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = r
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = s
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	ae = 0
	goto g
bb:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aT = dT
	goto bc
bd:
	if r != 0 {
		s = 0
		goto be
	}
	ae = 1
	goto g
bf:
	aV = 0
	m.StepsLeft = b - 1
	dW = Fn10825(m, r, ac, aV)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto bi
	}
	H = dW
	goto bg
bh:
	if H == 0 {
		I = s
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aW == 0 {
		I = s
		goto h
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dZ&15 == 7 {
		I = s
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(H)))
	I = int32(uint32(d0)>>20) & 1
h:
	ae = I
	goto g
S:
	aX = base.B2i32(J == 0)
	if J == 0 {
		t = aX
		j = v
		goto b
	}
	af = aX
	goto T
U:
	m.StepsLeft = b - 1
	e6 = Fn7645(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		f = c
		g = af
		i = v
		h = 5
		goto a
	}
	an = e6
	goto V
W:
	m.StepsLeft = b
	return an
X:
	eg = *(*int32)(unsafe.Add(a, _consts[106]))
	K = eg
	goto Y
Z:
	m.StepsLeft = b - 1
	ei = Fn7598(m, c, K)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		f = c
		g = K
		i = j
		h = 6
		goto a
	}
	u = ei
	goto aa
ab:
	aY = u
	goto ac
ad:
	aZ = ek
	goto ae
af:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(d == 7) != 0 {
		goto bj
	}
	ag = c
bk:
	ep = m.G1
	if ep == 0 {
		goto bl
	}
	ah = ag
	goto ag
bj:
	m.StepsLeft = b - 1
	en = Fn7622(m, c, 4, 25187701, 3505)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		f = c
		g = u
		i = j
		h = 7
		goto a
	}
	ag = en
	goto bk
bl:
	e7 = *(*float64)(unsafe.Add(a, uint32(ag+12)))
	m.StepsLeft = b
	return e7
ah:
	er = m.G1
	if er == 2 {
		goto bm
	}
	ai = ah
	aj = 25187701
bn:
	ey = m.G1
	ez = m.G1
	if ez == 2 {
		goto bo
	}
	a1 = 0
bp:
	if base.B2i32(ey == 0)|base.B2i32(a1 == 0) != 0 {
		goto bq
	}
br:
	eH = m.G1
	if eH == 0 {
		goto bs
	}
bt:
	eR = m.G1
	if eR == 1 {
		f = ah
		g = u
		i = j
		h = 8
		goto a
	}
	goto ai
bm:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(a0)))
	ex = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ai = ew
	aj = ex
	goto bn
bu:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ai
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = aj
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 8
	goto bt
bo:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	a1 = eF
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn5099(m, ai, aj, 25176511)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto bu
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		l = 28506244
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
	ap = 28507740
L:
	l = ap
	goto d
J:
	l = 28506240
	goto d
I:
	l = 28506236
	goto d
K:
	ap = 28506172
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
	bj = Fn9954(m, d)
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
	bu = Fn9518(m, n, 25384374, aC)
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
	by = Fn9518(m, n, 25384331, 2)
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
	bC = *(*int32)(unsafe.Add(a, _consts[101]))
	if uint32(bC) <= uint32(r) {
		V = D
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[102]))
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
	Z = 25332944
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
	b4 = Fn9357(m, Y, Z, s)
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
	cy = Fn10953(m, H, 2865, af, af)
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
	cB = Fn9546(m, J)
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
	cE = Fn4623(m)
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
	cH = Fn4619(m)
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
	aS = Fn4558(m, o)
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
	cN = Fn9494(m, c)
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
	cR = Fn4563(m, c)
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
	cW = Fn9494(m, c)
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
	c0 = Fn9640(m, c)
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
	de = Fn9607(m, n, al)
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
func Fn7741(m *base.Module, l0 int32, l1 int32) int32 {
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
	bO = *(*int32)(unsafe.Add(a, _consts[108]))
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
	b5 = Fn10642(m, F, ab, 2)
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
	cl = Fn5398(m, c)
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
	cI = Fn4561(m, G)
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
	cL = *(*int32)(unsafe.Add(a, _consts[28]))
	if cL <= aV {
		af = 0
		goto f
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aV<<4)+uint32(_consts[29])))
	af = cM
f:
	aX = af
	goto e
G:
	m.StepsLeft = b - 1
	cY = Fn5433(m, t, z, H)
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
	dk = Fn9591(m, I, ah, J)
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
	Fn9571(m, K, I)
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
	dQ = Fn7579(m, B)
	a = m.M
	b = m.StepsLeft
	am = dQ
	goto aM
aN:
	m.StepsLeft = b - 1
	dS = Fn9510(m, am, B)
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
	eq = Fn7622(m, g, 5, 25250441, 3377)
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
	eu = Fn9607(m, ap, P)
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
		D = 28506244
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
	bl = 28507740
be:
	D = bl
	goto b
bc:
	D = 28506240
	goto b
bb:
	D = 28506236
	goto b
bd:
	bl = 28506172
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
	e1 = Fn7612(m, T, ax, ay, bq)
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
	fg = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = fg
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5036(m, aB, 25246383, 0)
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
func Fn8017(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aE, aF, aG, aH, aI, e, aJ, aK, aL, aM, aN, aO, aP, b, y int32
	var ac, ad, ae, af, K, aQ, aR, aS, aT, aU, aV, aW, h, aX, aY, z int32
	var ag, ah, L, N, ai, O, i, j, aZ, P, aj, A, Q, ak, B, R int32
	var a0, C, l, S, d, T, a1, a2, al, am, D, k, E, a3, an, ao int32
	var ap, n, o, p, F, a4, a5, G, a6, aq, U, a7, a8, a9, ar, ba int32
	var bb, as, at, au, V, W, X, bc, av, bd, be, aw, ax, Y, Z, H int32
	var q, I, bf, bg, bh, ay, bi, az, aA, aa, bj, r, J, bk, bl, bm int32
	var bn, bo, aB, ab, aC, bp, bq, aD, br, s, t, u, v, w, x, bs int32
	var bt, bu, bv, bw, bx, f, by, bz, bA int32
	g = 0
	aE = m.G1
	if aE == 2 {
		goto d
	}
	b = l0
	y = l1
	ac = g
	ad = g
	ae = g
	af = g
	K = g
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = g
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	C = y
	l = ac
	S = ad
	d = ae
	T = af
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	D = C
	k = l
	E = T
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	n = D
	o = S
	p = E
	F = K
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	G = F
o:
	a6 = m.G1
	aq = 0
	if base.B2i32(a6 == aq)|base.B2i32(h == aq) != 0 {
		goto p
	}
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	at = n
	au = k
s:
	V = at
	W = au
	X = G
t:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	be = m.G1
	if be == 0 {
		goto w
	}
	ax = V
x:
	Y = ax
	Z = W
	H = o
	q = p
	I = X
y:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	bh = m.G1
	if bh == 0 {
		goto B
	}
	r = Y
	J = Z
C:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
G:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	aB = r
	ab = J
	aC = q
I:
	bp = m.G1
	if bp == 0 {
		goto J
	}
K:
	aD = aC
L:
	br = m.G1
	if br == 0 {
		goto M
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
	b = aJ
	y = aK
	ac = aL
	ad = aP
	ae = aM
	af = aN
	K = aO
	goto e
a:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = x
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 28
	m.StepsLeft = c
	return 0
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	h = aW
	goto g
h:
	aY = m.G0
	z = aY - 32
	m.G0 = z
	ag = b + 40
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	L = 16
	N = z + 12
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = ai
	O = 2
	i = ah
	j = ai
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	P = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+uint32(_consts[109]))))
	if P == -1 {
		goto N
	}
	if L <= P {
		goto O
	}
	aj = L * j
	A = aj + P
	if base.B2i32(int64(uint64(base.I64_extend_i32_u(L)*base.I64_extend_i32_u(j))>>32) == 0)&base.B2i32(uint32(aj) <= uint32(A)) == 0 {
		goto P
	}
Q:
	Q = i + 1
	if O < 0 {
		i = Q
		j = A
		goto b
	}
	ak = O - 1
	if ak != 0 {
		O = ak
		i = Q
		j = A
		goto b
	}
	B = A
	R = Q
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = R - ah
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = B
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	C = a0
	l = ag
	S = N
	d = z
	T = B
	goto i
N:
	B = j
	R = i
	goto c
O:
	B = j
	R = i
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(N))) = 1
	goto Q
j:
	if C != 0 {
		aB = C
		ab = l
		aC = T
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	al = a2 - 2
	*(*int32)(unsafe.Add(a, uint32(l))) = al
	am = *(*int32)(unsafe.Add(a, uint32(b+184)))
	D = al
	k = am
	E = base.B2i32(am == 0)
	goto k
l:
	if E != 0 {
		Y = D
		Z = k
		H = S
		q = E
		I = K
		goto y
	}
	an = b + 48
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = D - ao
	n = ap
	o = ao
	p = an
	F = base.B2i32(ap <= 0)
	goto m
n:
	if F != 0 {
		V = n
		W = k
		X = F
		goto t
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b+156)))
	G = a5
	goto o
p:
	U = 0
	m.StepsLeft = c - 1
	Fn7991(m, b, k, o, n, G, U, U)
	a = m.M
	c = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		s = n
		t = k
		u = o
		v = p
		w = G
		x = U
		goto a
	}
	goto q
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(b+196))) = a9
	ar = b + 200
	ba = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+36)))
	as = ba - bb
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = ar
	au = as
	goto s
u:
	m.StepsLeft = c - 1
	Fn7759(m, b, 321, 8863)
	a = m.M
	c = m.StepsLeft
	av = 1
	bd = m.G1
	if bd == av {
		s = V
		t = W
		u = o
		v = p
		w = X
		x = av
		goto a
	}
	goto v
w:
	aw = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	ax = aw
	goto x
z:
	m.StepsLeft = c - 1
	Fn7760(m, b, 321, 8866)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		s = Y
		t = Z
		u = H
		v = q
		w = I
		x = 2
		goto a
	}
	goto A
B:
	ay = b + 40
	bi = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bi + 2
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	aa = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az - aa
	bj = *(*int32)(unsafe.Add(a, uint32(b+48)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bj - aa
	r = d + 16
	J = aa
	goto C
D:
	m.StepsLeft = c - 1
	Fn7774(m, b, r, 25265415)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		s = r
		t = J
		u = H
		v = q
		w = I
		x = 3
		goto a
	}
	goto E
F:
	m.StepsLeft = c - 1
	Fn7760(m, b, 321, 8126)
	a = m.M
	c = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		s = r
		t = J
		u = H
		v = q
		w = I
		x = 4
		goto a
	}
	goto G
H:
	aD = 0
	goto L
J:
	bq = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + bq
	goto K
M:
	m.G0 = d + 32
	m.StepsLeft = c
	return aD
}
func Fn8130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, a4, a5, c, e int32
	var aa, ab, E, ac, F, a6, a7, a8, a9, ba, bb, bc, G, bd, ad, H int32
	var d, be, bf, bg, I, ae, af, p, J, ag, bh, K, L, bi, ah, r int32
	var bj, bk, bl, bm, bn, s, bo, bp, bq, br, g, n, q, ai, bs, bt int32
	var bu, bv, bw, bx, by, N, bz, o, bA, bB, aj, ak, al, t, u, bC int32
	var O, am, bD, an, bE, bF, bG, ao, bH, ap, v, w, bI, bJ, P, bK int32
	var aq, bL, bM, ar, as, at, au, bN, bO, bP, bQ, bR, bS, x, bT, bU int32
	var bV, av, bW, aw, bX, ax, bY, bZ, Q, ay, b0, b1, R, S, az, b2 int32
	var h, T, aA, b3, i, b4, b5, y, b6, b7, z, U, V, A, B, C int32
	var W, b8, b9, ca, cb, cc, cd, aB, ce, cf, X, Y, cg, ch, ci, cj int32
	var ck, cl, cm, aC, cn, aD, co, cp, D, Z, cq, aE, cr, cs, aF, ct int32
	var cu, cv, cw, cx, cy, cz, aG, cA, cB, cC, aH, aI, cD, aJ, cE, aK int32
	var cF, cG, cH, cI, aL, aM, f, cJ, aN, aO, aP, aQ, aR, aS, aT, cK int32
	var cL, cM, cN, cO, cP, k, cQ, cR, cS int32
	l = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	c = l0
	e = l1
	aa = l
	ab = l
	E = l
	ac = l
	F = l
l:
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	G = l
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	H = aa
	d = ac
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	K = H
	L = ab
r:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(G == ah) != 0 {
		goto s
	}
	aw = K
t:
	bX = m.G1
	if bX == 0 {
		goto u
	}
	U = c
	V = e
	A = aw
	B = L
	C = E
	W = F
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(G == 1) != 0 {
		goto w
	}
	aJ = C
x:
	cE = m.G1
	if cE == 0 {
		goto y
	}
	aM = d
z:
	f = aM
a:
	cJ = m.G1
	if cJ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aZ
	e = a5
	aa = a0
	ab = a1
	E = a2
	ac = a3
	F = a4
	goto l
f:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aT
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aS
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
	m.StepsLeft = b
	return 0
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	G = bc
	goto n
o:
	ad = 0
	H = base.B2i32(e == ad)
	d = ad
	goto p
q:
	if H != 0 {
		f = d
		goto a
	}
	if e&3 != 0 {
		f = d
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&31 != 12 {
		f = d
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e+16)))
	I = bg & -2
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 27855664 {
		goto C
	}
	ae = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ae != 0 {
		I = ae
		goto B
	}
	f = d
	goto a
C:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	p = c + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	bh = base.B2i32(J != ag)
	if J != ag {
		f = d
		goto a
	}
	K = bh
	L = J
	goto r
g:
	switch c {
	case 0:
		p = 28506244
		goto b
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if c&1 != 0 {
		goto F
	}
	af = 28507740
G:
	p = af
	goto b
E:
	p = 28506240
	goto b
D:
	p = 28506236
	goto b
F:
	af = 28506172
	goto G
s:
	r = 0
	bj = m.G1
	if bj == 2 {
		goto H
	}
	g = c
	n = 27855664
	q = r
	ai = r
I:
	bs = m.G1
	if bs == 2 {
		goto J
	}
	N = r
K:
	bz = m.G1
	if bz != 0 {
		goto L
	}
	o = base.B2i32(g == 0)
M:
	bA = m.G1
	if bA == 0 {
		goto N
	}
	al = r
	t = q
	u = o
O:
	bC = m.G1
	if bC == 0 {
		goto P
	}
Q:
	bD = m.G1
	an = 0
	if base.B2i32(bD == an)|base.B2i32(N == an) != 0 {
		goto R
	}
S:
	bF = m.G1
	if bF == 0 {
		goto T
	}
U:
	bG = m.G1
	if bG == 0 {
		goto V
	}
	v = t
	w = u
c:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	P = n
X:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(N == 1) != 0 {
		goto Y
	}
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bW = m.G1
	if bW == 1 {
		aN = c
		aO = e
		aP = K
		aQ = L
		aR = E
		aS = F
		aT = 0
		goto f
	}
	aw = av
	goto t
H:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(s)+12))
	g = bo
	n = bp
	q = br
	ai = bq
	goto I
i:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = au
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = as
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	av = 0
	goto h
J:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	N = by
	goto K
L:
	o = ai
	goto M
N:
	if o != 0 {
		v = q
		w = o
		goto c
	}
	if g&3 != 0 {
		v = q
		w = o
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if bB&31 != 12 {
		v = q
		w = o
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ak = aj & -2
	al = ak
	t = aj
	u = ak
	goto O
P:
	O = al
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == O {
		goto U
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if am != 0 {
		O = am
		goto ab
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5076(m, u, n)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		ar = n
		as = t
		at = u
		au = 0
		goto i
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ao = g + 20
	if t&1 != 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bH
ad:
	av = ap
	goto h
ac:
	ap = ao
	goto ad
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	P = bJ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5077(m, g, P)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bL = m.G1
	if bL == aq {
		ar = P
		as = v
		at = w
		au = aq
		goto i
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ax = c + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bY&1 == 0 {
		goto ae
	}
	Q = ax
af:
	ay = e + 20
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if b0&1 == 0 {
		goto ag
	}
	R = ay
ah:
	S = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	az = *(*int32)(unsafe.Add(a, uint32(S+4)))
	if az == 0 {
		goto ai
	}
	h = az
aj:
	T = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aA = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aA == 0 {
		goto ak
	}
	i = aA
al:
	if h == 0 {
		y = h
		goto d
	}
	if h&3 != 0 {
		y = h
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if b4&31 != 28 {
		y = h
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	y = b5
d:
	if i == 0 {
		z = i
		goto e
	}
	if i&3 != 0 {
		z = i
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b6&31 != 28 {
		z = i
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	z = b7
e:
	U = z
	V = y
	A = Q
	B = R
	C = S
	W = T
	goto v
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	Q = bZ
	goto af
ag:
	b1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	R = b1
	goto ah
ai:
	b2 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	h = b2
	goto aj
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(T+16)))
	i = b3
	goto al
w:
	b9 = m.G1
	if b9 == 2 {
		goto am
	}
	X = C
	Y = W
an:
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	aC = 0
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	D = X
	Z = Y
ar:
	cq = m.G1
	aE = 0
	if base.B2i32(cq == aE)|base.B2i32(aC == aE) != 0 {
		goto as
	}
	aF = D
at:
	ct = m.G1
	if ct == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aI = 1
	cD = m.G1
	if cD == aI {
		aN = U
		aO = V
		aP = A
		aQ = B
		aR = C
		aS = W
		aT = aI
		goto f
	}
	aJ = aH
	goto x
am:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aB)))
	cf = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	X = ce
	Y = cf
	goto an
av:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = D
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = Z
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aH = 0
	goto j
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aC = cm
	goto ap
aq:
	aD = 8
	co = *(*int32)(unsafe.Add(a, uint32(Y+aD)))
	cp = *(*int32)(unsafe.Add(a, uint32(X+aD)))
	D = cp
	Z = co
	goto ar
as:
	m.StepsLeft = b - 1
	cr = Fn10942(m, D, Z)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto av
	}
	aF = cr
	goto at
au:
	aH = aF
	goto j
y:
	if aJ == 0 {
		f = d
		goto a
	}
	if U != V {
		f = d
		goto a
	}
	aK = 4
	cF = *(*int32)(unsafe.Add(a, uint32(A+aK)))
	cG = *(*int32)(unsafe.Add(a, uint32(B+aK)))
	if cF != cG {
		f = d
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A)))
	cI = *(*int32)(unsafe.Add(a, uint32(B)))
	if cH == cI {
		goto aw
	}
	aL = 0
ax:
	aM = aL
	goto z
aw:
	aL = 6
	goto ax
A:
	m.StepsLeft = b
	return f
}
func Fn8144(m *base.Module, l0 int32) int32 {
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
	al = base.B2i32(y == 27855664)
	if y == 27855664 {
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
	Fn5076(m, w, 27855664)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[110]))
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
	H = 27855664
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
	at = Fn11093(m)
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
	bw = Fn5613(m, ab, Y, Z, H)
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
	Fn5606(m, c, B)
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
	Fn5606(m, c, C)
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
	cb = Fn10898(m, L, aD)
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
	Fn5606(m, c, g)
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
	Fn5077(m, E, 25282067)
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
func Fn8333(m *base.Module, l0 int32, l1 int32) {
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
	a6 = *(*int32)(unsafe.Add(a, _consts[69]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[71]))
	ab = *(*int32)(unsafe.Add(a, _consts[69]))
	if ab != 0 {
		z = ab
		goto c
	}
	m.StepsLeft = b - 1
	ac = Fn11093(m)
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
	Fn11437(m, D, A, E, E, B)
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
	bK = *(*int32)(unsafe.Add(a, _consts[69]))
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
	bL = Fn11093(m)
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
	Fn5729(m, f)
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
	bT = *(*int32)(unsafe.Add(a, _consts[69]))
	if bT != 0 {
		az = t
		aA = s
		aB = G
		aC = f
		goto C
	}
	d = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn10052(m, d, an)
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
	Fn10034(m, d+40)
	a = m.M
	b = m.StepsLeft
	goto Y
A:
	ar = *(*int32)(unsafe.Add(a, _consts[75]))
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
	K = *(*int32)(unsafe.Add(a, _consts[75]))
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
	L = 25272528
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
	Fn5064(m, L, u)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ap
	}
	goto am
an:
	m.StepsLeft = b - 1
	Fn5067(m)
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
func Fn8523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, at, au, av, aw, ax, l, ay, az, aA, aB, aC, aD, d, c, ad int32
	var f, g, h, aE, aF, aG, aH, aI, aJ, aK, i, aL, aM, x, ae, aN int32
	var af, aO, aP, y, aQ, aR, ag, ah, R, j, k, aS, z, ai, S, T int32
	var U, aT, aj, aU, aV, ak, A, aW, al, aX, B, aY, am, an, e, V int32
	var n, o, aZ, L, W, X, a0, a1, a2, ao, a3, ap, a4, aq, ar, C int32
	var D, a5, a6, a7, a8, E, a9, ba, as, Y, Z, aa, ab, ac, bb, F int32
	var G, H, I, J, bc, bd, be, K, N, O, P, Q, bf, bg, bh, p int32
	var q, r, s, t, u, bi, bj, bk, bl, bm, bn, v, bo, bp, bq int32
	w = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	d = l0
	c = l1
	ad = w
	f = w
	g = w
	h = w
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	i = w
i:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto j
	}
	x = base.B2i32(d == c)
k:
	if x != 0 {
		goto l
	}
	ae = 1
m:
	if ae == 0 {
		Y = c
		Z = x
		aa = f
		ab = g
		ac = h
		goto e
	}
	aN = m.G1
	af = 0
	if base.B2i32(aN == af)|base.B2i32(i == af) != 0 {
		goto n
	}
	y = x
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	R = y
	j = f
	k = g
q:
	aS = m.G1
	if aS == 0 {
		goto r
	}
	T = R
	U = h
s:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	ak = T
	A = U
w:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	e = ak
	V = j
	n = k
	o = A
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	X = V
A:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	a2 = m.G1
	if a2 == 0 {
		goto D
	}
	ao = X
E:
	a3 = m.G1
	if a3 == 0 {
		goto F
	}
	C = c
	D = ao
G:
	a5 = m.G1
	if a5 == 0 {
		goto H
	}
I:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
b:
	a8 = m.G1
	if a8 == 0 {
		goto K
	}
	as = C
L:
	Y = as
	Z = e
	aa = D
	ab = n
	ac = o
e:
	bb = m.G1
	if bb == 0 {
		goto M
	}
	F = Y
	G = Z
	H = aa
	I = ab
	J = ac
c:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
O:
	be = m.G1
	if be == 0 {
		goto P
	}
	K = F
	N = G
	O = H
	P = I
	Q = J
d:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 5) != 0 {
		goto Q
	}
R:
	bh = m.G1
	if bh == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	az = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = ay
	c = aD
	ad = az
	f = aA
	g = aB
	h = aC
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = u
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = aK
	goto i
j:
	x = ad
	goto k
l:
	ae = aL
	goto m
n:
	m.StepsLeft = b - 1
	aO = Fn7593(m, d, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		p = c
		q = x
		r = f
		s = g
		t = h
		u = 0
		goto a
	}
	y = aO
	goto o
p:
	if d == 0 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	if d&3 != 0 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&31 != 12 {
		F = c
		G = y
		H = f
		I = g
		J = h
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ah = ag & -2
	R = ah
	j = ag
	k = ah
	goto q
r:
	z = R
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = base.B2i32(z == 27857176)
	if z == 27857176 {
		ak = z
		A = ai
		goto w
	}
	S = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if S != 0 {
		z = S
		goto T
	}
	T = S
	U = ai
	goto s
t:
	m.StepsLeft = b - 1
	Fn5076(m, k, 27857176)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aU = m.G1
	if aU == aj {
		p = c
		q = T
		r = j
		s = k
		t = U
		u = aj
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	al = d + 20
	if j&1 == 0 {
		goto U
	}
	B = al
V:
	if c == 0 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	if c&3 != 0 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		K = c
		N = B
		O = j
		P = k
		Q = A
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = am & -2
	e = B
	V = an
	n = am
	o = an
	goto y
U:
	aX = *(*int32)(unsafe.Add(a, uint32(al)))
	B = aX
	goto V
z:
	L = V
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27857176 {
		ao = L
		goto E
	}
	W = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if W != 0 {
		L = W
		goto W
	}
	X = W
	goto A
B:
	m.StepsLeft = b - 1
	Fn5076(m, o, 27857176)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		p = c
		q = e
		r = X
		s = n
		t = o
		u = 2
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ap = c + 20
	if n&1 != 0 {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = a4
Y:
	base.MemoryCopy(m, e, aq, int32(2508))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	C = ar
	D = base.B2i32(ar == 0)
	goto G
X:
	aq = ap
	goto Y
H:
	if D != 0 {
		goto b
	}
	if C&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5606(m, d, C)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		p = C
		q = e
		r = D
		s = n
		t = o
		u = 3
		goto a
	}
	goto b
K:
	E = e + 2500
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a9 == 0 {
		Y = E
		Z = e
		aa = D
		ab = n
		ac = o
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e+2504)))
	*(*int32)(unsafe.Add(a, uint32(E))) = E - ba<<2 + 4
	as = E
	goto L
M:
	m.StepsLeft = b
	return d
N:
	m.StepsLeft = b - 1
	Fn5077(m, d, 25306899)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		p = F
		q = G
		r = H
		s = I
		t = J
		u = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn5077(m, K, 25306899)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = K
		q = N
		r = O
		s = P
		t = Q
		u = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bk = 25362728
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
	bm = 25362714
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
	bm = 25362728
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
	c2 = *(*int32)(unsafe.Add(a, _consts[3]))
	S = c2
	goto ak
al:
	bp = 0
	m.StepsLeft = b - 1
	Fn5036(m, S, 25235067, bp)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[30]))
	m.StepsLeft = b - 1
	c8 = Fn12676(m, A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c9 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aE = c8
	aF = c9
	aG = c7
	goto aq
ar:
	m.StepsLeft = b - 1
	db = Fn9473(m, aG, A, aE, aF)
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
	dP = Fn10953(m, Y, 2865, aM, aM)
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
	dS = Fn9546(m, aa)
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
	dV = Fn4623(m)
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
	dY = Fn4619(m)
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
	bH = Fn4558(m, y)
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
	d4 = Fn9494(m, d)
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
	d8 = Fn4563(m, d)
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
	ed = Fn9494(m, d)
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
	eh = Fn9640(m, d)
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
	eK = Fn7579(m, G)
	a = m.M
	b = m.StepsLeft
	aS = eK
	goto bc
bd:
	m.StepsLeft = b - 1
	eM = Fn9510(m, aS, G)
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
	fh = *(*int32)(unsafe.Add(a, _consts[30]))
	aW = fh
	goto bm
bn:
	b0 = 0
	m.StepsLeft = b - 1
	fj = Fn9504(m, aW, ah, aV, b0)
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
	fz = Fn9518(m, p, 25347867, ai)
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
	f1 = Fn10953(m, al, 2865, a4, a4)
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
	f4 = Fn9546(m, an)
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
	f7 = Fn4623(m)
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
	ga = Fn4619(m)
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
	ce = Fn4558(m, z)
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
	gg = Fn9494(m, e)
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
	gk = Fn4563(m, e)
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
	gq = Fn9494(m, e)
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
	gu = Fn9640(m, e)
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
	g3 = Fn7622(m, g, 5, 25250441, 3377)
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
	g7 = Fn9607(m, bc, bg)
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
func Fn8617(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cx = Fn4195(m, C)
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
	cB = Fn4246(m, D)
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
	c7 = Fn4195(m, H)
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
	db = Fn4246(m, I)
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
	Fn8659(m, N, O)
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
	bu = *(*int32)(unsafe.Add(a, _consts[75]))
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
	d3 = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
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
	dY = Fn5599(m, T, Q, R, bz, S, av)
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
	Fn5600(m, j)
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
	Fn5606(m, d, g)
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
	Fn5606(m, d, f)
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
	Fn10560(m, d)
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
	eL = *(*int32)(unsafe.Add(a, _consts[111]))
	aH = eL
	goto bm
bn:
	bS = 0
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25341776, bS)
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
func Fn8837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, bu, r, c int32
	var e, j, av, aw, x, bv, bw, bx, by, bz, bA, bB, h, bC, bD, ax int32
	var y, s, bE, ay, bF, az, aA, bG, bH, bI, bJ, bK, aB, bL, bM, H int32
	var aC, bN, aa, bO, bP, bQ, bR, bS, bT, bU, bV, aD, bW, bX, ab, bY int32
	var aE, bZ, b0, ac, b1, b2, b3, b4, b5, b6, aF, b7, b8, b9, aG, ca int32
	var I, cb, aH, cc, cd, ce, aI, J, d, cf, aJ, cg, aK, ch, f, ci int32
	var aL, cj, aM, ck, cl, cm, cn, co, aN, cp, cq, K, aO, cr, ad, cs int32
	var ct, cu, cv, cw, cx, cy, cz, aP, cA, cB, ae, cC, aQ, cD, cE, af int32
	var cF, cG, cH, cI, cJ, cK, aR, cL, cM, cN, aS, cO, g, cP, cQ, z int32
	var aT, cR, aU, cS, cT, cU, cV, cW, aV, cX, cY, A, aW, cZ, c0, c1 int32
	var c2, c3, c4, c5, aX, c6, c7, ag, c8, aY, c9, da, aZ, db, dc, dd int32
	var de, df, dg, dh, a0, di, dj, dk, a1, dl, L, dm, dn, do, dp, dq int32
	var dr, a2, ds, dt, B, C, du, dv, dw, dx, dy, dz, dA, ah, dB, a3 int32
	var dC, a4, a5, dD, dE, ai, dF, N, dG, dH, aj, dI, dJ, a6, dK, a7 int32
	var dL, a8, a9, ba, dM, dN, dO, dP, dQ, dR, bb, dS, dT, dU, ak, dV int32
	var bc, O, dW, D, dX, dY, dZ, i, d0, al, P, d1, d2, d3, v, Q int32
	var w, E, F, d4, d5, bd, d6, d7, R, d8, be, S, T, U, V, W int32
	var d9, X, am, Y, an, ao, ea, eb, ec, ed, ee, ef, ap, eg, eh, ei int32
	var Z, aq, ar, ej, ek, el, em, en, eo, ep, as, eq, bf, er, es, at int32
	var et, bg, eu, ev, bh, bi, ew, ex, ey, ez, eA, eB, au, eC, eD, eE int32
	var eF, eG, k, l, n, o, p, q, eH, eI, eJ, eK, eL, eM, u, eN int32
	var eO, eP int32
	G = 0
	bj = m.G1
	if bj == 2 {
		goto m
	}
	r = l0
	c = l1
	e = l2
	j = l3
	av = G
	aw = G
	x = G
n:
	bv = m.G1
	if bv == 2 {
		goto o
	}
	h = G
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	y = av
	s = aw
r:
	bE = m.G1
	if y != 0 {
		goto s
	}
	ay = 1
t:
	if ay == 0 {
		v = c
		Q = e
		w = j
		E = y
		F = x
		goto d
	}
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(h == az) != 0 {
		goto u
	}
	I = y
v:
	cb = m.G1
	if cb == 0 {
		goto w
	}
	J = I
	d = x
x:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	f = J
z:
	ci = m.G1
	if f != 0 {
		goto A
	}
	aL = 1
B:
	if aL == 0 {
		X = c
		am = e
		Y = j
		an = f
		ao = d
		goto e
	}
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	g = j
D:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto E
	}
	z = base.B2i32(e == g)
F:
	if z != 0 {
		goto G
	}
	aT = 1
H:
	if aT != 0 {
		goto I
	}
	O = c
J:
	dW = m.G1
	if dW != 0 {
		goto K
	}
	D = r + 12
L:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(h == 5) != 0 {
		goto M
	}
	i = O
N:
	d0 = m.G1
	if d0 == 0 {
		goto O
	}
	P = D
P:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(h == 6) != 0 {
		goto Q
	}
R:
	d3 = m.G1
	if d3 == 0 {
		S = i
		T = P
		U = g
		V = f
		W = d
		goto b
	}
	v = i
	Q = P
	w = g
	E = f
	F = d
d:
	d4 = m.G1
	if d4 == 0 {
		goto S
	}
T:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 7) != 0 {
		goto U
	}
	R = Q
V:
	d8 = m.G1
	if R != 0 {
		goto W
	}
	be = 1
X:
	if be == 0 {
		X = v
		am = R
		Y = w
		an = E
		ao = F
		goto e
	}
	S = v
	T = R
	U = w
	V = E
	W = F
b:
	d9 = m.G1
	if d9 == 0 {
		goto Y
	}
	X = S
	am = T
	Y = U
	an = V
	ao = W
e:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 8) != 0 {
		goto Z
	}
aa:
	eG = m.G1
	if eG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+4))
	r = bo
	c = bu
	e = bp
	j = bq
	av = br
	aw = bs
	x = bt
	goto n
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = q
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(u))) = r
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 28
	m.StepsLeft = b
	return 0
o:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	h = bB
	goto p
q:
	bD = m.G0
	ax = bD - 96
	m.G0 = ax
	y = base.B2i32(e == 0)
	s = ax
	goto r
s:
	ay = bE
	goto t
u:
	aA = 0
	bG = m.G1
	if bG == 2 {
		goto ac
	}
	H = c
	aC = aA
ad:
	bN = m.G1
	if bN != 0 {
		goto ae
	}
	aa = 0
af:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto ag
	}
	aD = aA
ah:
	if base.B2i32(bO == 0)|base.B2i32(aD == 0) != 0 {
		goto ai
	}
	ab = H
aj:
	bY = m.G1
	if bY == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		k = c
		l = e
		n = j
		o = y
		p = x
		q = 0
		goto a
	}
	I = aG
	goto v
al:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = H
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aa
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 8
	aG = 0
	goto f
ac:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 8
	bK = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(aB)))
	bM = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	H = bL
	aC = bM
	goto ad
ae:
	aa = aC
	goto af
ag:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aD = bV
	goto ah
ai:
	m.StepsLeft = b - 1
	bW = Fn4561(m, H)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto al
	}
	ab = bW
	goto aj
ak:
	if ab < 0 {
		ac = aa
		goto g
	}
	aE = ab & 16777215
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	if bZ <= aE {
		ac = 0
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aE<<4)+uint32(_consts[29])))
	ac = b0
g:
	aG = ac
	goto f
w:
	if e == I {
		v = c
		Q = e
		w = j
		E = I
		F = x
		goto d
	}
	base.MemoryFill(m, s, int32(0), int32(90))
	aH = c + 16
	cc = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cd&32 != 0 {
		goto am
	}
	aI = aH
an:
	J = aI
	d = cc
	goto x
am:
	ce = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = ce
	goto an
y:
	aJ = 0
	m.StepsLeft = b - 1
	cg = Fn8761(m, r, J, d, e, j, s, aJ, aJ)
	a = m.M
	b = m.StepsLeft
	aK = 1
	ch = m.G1
	if ch == aK {
		k = c
		l = e
		n = j
		o = J
		p = d
		q = aK
		goto a
	}
	f = cg
	goto z
A:
	aL = ci
	goto B
C:
	aM = 0
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	K = r
	aO = aM
ap:
	cr = m.G1
	if cr != 0 {
		goto aq
	}
	ad = 0
ar:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto as
	}
	aP = aM
at:
	if base.B2i32(cs == 0)|base.B2i32(aP == 0) != 0 {
		goto au
	}
	ae = K
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cO = m.G1
	if cO == 1 {
		k = c
		l = e
		n = j
		o = f
		p = d
		q = 2
		goto a
	}
	g = aS
	goto D
ax:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ad
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aS = 0
	goto h
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 8
	co = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(aN)))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	K = cp
	aO = cq
	goto ap
aq:
	ad = aO
	goto ar
as:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aP = cz
	goto at
au:
	m.StepsLeft = b - 1
	cA = Fn4561(m, K)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto ax
	}
	ae = cA
	goto av
aw:
	if ae < 0 {
		af = ad
		goto i
	}
	aQ = ae & 16777215
	cD = *(*int32)(unsafe.Add(a, _consts[28]))
	if cD <= aQ {
		af = 0
		goto i
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aQ<<4)+uint32(_consts[29])))
	af = cE
i:
	aS = af
	goto h
E:
	z = e
	goto F
G:
	aT = cP
	goto H
I:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 3) != 0 {
		goto ay
	}
	L = c
az:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 4) != 0 {
		goto aA
	}
	bc = L
aB:
	O = bc
	goto J
ay:
	aU = 0
	cS = m.G1
	if cS == 2 {
		goto aC
	}
	A = c
	aW = aU
aD:
	cZ = m.G1
	if cZ == 2 {
		goto aE
	}
	aX = aU
aF:
	c6 = m.G1
	if c6 == 0 {
		goto aG
	}
	ag = aW
aH:
	c8 = m.G1
	aY = 0
	if base.B2i32(c8 == aY)|base.B2i32(aX == aY) != 0 {
		goto aI
	}
	aZ = A
aJ:
	db = m.G1
	if db == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		k = c
		l = z
		n = g
		o = f
		p = d
		q = 3
		goto a
	}
	L = a1
	goto az
aC:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aV)))
	cY = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	A = cX
	aW = cY
	goto aD
aL:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = A
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ag
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	a1 = 0
	goto j
aE:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aX = c5
	goto aF
aG:
	m.StepsLeft = b - 1
	c7 = Fn7579(m, A)
	a = m.M
	b = m.StepsLeft
	ag = c7
	goto aH
aI:
	m.StepsLeft = b - 1
	c9 = Fn9510(m, ag, A)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aL
	}
	aZ = c9
	goto aJ
aK:
	a1 = aZ
	goto j
aA:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	B = L
	C = g
aN:
	du = m.G1
	if du == 2 {
		goto aO
	}
	ah = 0
aP:
	dB = m.G1
	if C != 0 {
		goto aQ
	}
	a3 = 1
aR:
	if a3 != 0 {
		goto aS
	}
	N = B
aT:
	dG = m.G1
	if dG == 0 {
		goto aU
	}
	aj = C
aV:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(ah == 1) != 0 {
		goto aW
	}
	a7 = N
aX:
	dL = m.G1
	if dL == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dV = m.G1
	if dV == 1 {
		k = L
		l = z
		n = g
		o = f
		p = d
		q = 4
		goto a
	}
	bc = ak
	goto aB
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 8
	dr = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(a2)))
	dt = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	B = ds
	C = dt
	goto aN
k:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = ba
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = a8
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = a9
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	ak = 0
	goto c
aO:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ah = dA
	goto aP
aQ:
	a3 = dB
	goto aR
aS:
	dC = m.G1
	a4 = 0
	if base.B2i32(dC == a4)|base.B2i32(ah == a4) != 0 {
		goto aZ
	}
	ai = B
a0:
	dF = m.G1
	if dF == 0 {
		goto a1
	}
	N = ai
	goto aT
aZ:
	a5 = 0
	m.StepsLeft = b - 1
	dD = Fn4593(m, B, a5)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		a8 = B
		a9 = C
		ba = a5
		goto k
	}
	ai = dD
	goto a0
a1:
	ak = ai
	goto c
aU:
	dH = *(*int32)(unsafe.Add(a, uint32(C+68)))
	aj = dH & 16777215
	goto aV
aW:
	m.StepsLeft = b - 1
	dJ = Fn4593(m, N, aj)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	dK = m.G1
	if dK == a6 {
		a8 = N
		a9 = aj
		ba = a6
		goto k
	}
	a7 = dJ
	goto aX
aY:
	ak = a7
	goto c
K:
	D = z
	goto L
M:
	m.StepsLeft = b - 1
	dY = Fn9472(m, O)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		k = O
		l = D
		n = g
		o = f
		p = d
		q = 5
		goto a
	}
	i = dY
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	if i == 0 {
		S = i
		T = D
		U = g
		V = f
		W = d
		goto b
	}
	al = i & 3
	if al != 0 {
		S = i
		T = al
		U = g
		V = f
		W = d
		goto b
	}
	P = al
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5606(m, r, i)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		k = i
		l = P
		n = g
		o = f
		p = d
		q = 6
		goto a
	}
	goto R
S:
	base.MemoryFill(m, s, int32(0), int32(90))
	goto T
U:
	bd = 0
	m.StepsLeft = b - 1
	d6 = Fn8758(m, r, v, w, s, bd, bd)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		k = v
		l = Q
		n = w
		o = E
		p = F
		q = 7
		goto a
	}
	R = d6
	goto V
W:
	be = d8
	goto X
Y:
	m.G0 = s + 96
	m.StepsLeft = b
	return r
Z:
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	Z = X
	aq = Y
	ar = s
a3:
	ej = m.G1
	if ej == 2 {
		goto a4
	}
	as = 0
a5:
	eq = m.G1
	bf = 0
	if base.B2i32(eq == bf)|base.B2i32(as == bf) != 0 {
		goto a6
	}
	at = Z
a7:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(as == 1) != 0 {
		goto a8
	}
a9:
	ev = m.G1
	if ev == 0 {
		goto ba
	}
bb:
	eF = m.G1
	if eF == 1 {
		k = X
		l = am
		n = Y
		o = an
		p = ao
		q = 8
		goto a
	}
	goto aa
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 12
	ef = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ap)))
	eh = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	Z = eg
	aq = eh
	ar = ei
	goto a3
l:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = bi
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bh
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = ar
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 12
	goto bb
a4:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	as = ep
	goto a5
a6:
	m.StepsLeft = b - 1
	er = Fn8756(m, Z, aq, ar)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bh = Z
		bi = 0
		goto l
	}
	at = er
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5210(m, at)
	a = m.M
	b = m.StepsLeft
	bg = 1
	eu = m.G1
	if eu == bg {
		bh = at
		bi = bg
		goto l
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9138(m *base.Module, l0 int32) int32 {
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
	aq = base.B2i32(A == 27862156)
	if A == 27862156 {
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
	Fn5076(m, j, 27862156)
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
	be = Fn10151(m, O, Q, R, P, L)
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
	bi = *(*int32)(unsafe.Add(a, _consts[54]))
	av = 2
	*(*int32)(unsafe.Add(a, uint32(N))) = av
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(bj+4))) = bi
	m.StepsLeft = b
	return av
v:
	m.StepsLeft = b - 1
	Fn5077(m, n, 25231605)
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
	bo = *(*int32)(unsafe.Add(a, _consts[112]))
	S = bo
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, S, 25376717, 0)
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
	bt = *(*int32)(unsafe.Add(a, _consts[112]))
	T = bt
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25376188, 0)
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
	by = *(*int32)(unsafe.Add(a, _consts[112]))
	am = by
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, am, 25374775, 0)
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
func Fn9285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aI, aJ, aK, aL, aM, n, aN, aO, aP, aQ, aR, aS, e, c, j int32
	var ae, o, p, aT, aU, aV, aW, aX, aY, aZ, k, a0, V, a1, h, a2 int32
	var af, ag, W, P, Q, i, a3, R, X, Y, a4, ah, a5, a6, ai, a7 int32
	var aj, a8, ak, a9, ba, S, d, l, bb, bc, al, bd, f, be, g, bf int32
	var am, an, bg, ao, ap, Z, T, A, B, bh, U, aa, ab, bi, bj, bk int32
	var aq, bl, ar, bm, C, as, at, au, av, aw, ax, ay, az, ac, aA, aB int32
	var bn, D, E, F, q, G, H, bo, bp, bq, I, r, J, K, L, N int32
	var br, bs, bt, aC, aD, aE, aF, aG, aH, bu, bv, ad, bw, bx, by, s int32
	var t, u, v, w, x, y, bz, bA, bB, bC, bD, bE, z, bF, bG, bH int32
	O = 0
	aI = m.G1
	if aI == 2 {
		goto d
	}
	e = l0
	c = l1
	j = l2
	ae = O
	o = O
	p = O
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	k = O
g:
	a0 = m.G1
	if a0 != 0 {
		goto h
	}
	V = 1
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	W = j
	P = V
	Q = o
	i = p
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	Y = W
m:
	a4 = m.G1
	ah = 0
	if base.B2i32(a4 == ah)|base.B2i32(k == ah) != 0 {
		goto n
	}
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	ai = Y
q:
	a7 = m.G1
	if a7 == 0 {
		goto r
	}
	S = ai
	d = P
	l = Q
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	f = S
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	Z = e
	T = c
	A = l
	B = i
w:
	bh = m.G1
	if bh == 0 {
		goto x
	}
	ab = Z
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
A:
	bk = m.G1
	if bk == 0 {
		goto B
	}
	aq = ab
C:
	bl = m.G1
	if bl == 0 {
		goto D
	}
	au = aq
	av = T
	aw = d
E:
	ax = au
	ay = av
	az = f
	ac = aw
	aA = A
	aB = B
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	D = ax
	E = ay
	F = az
	q = ac
	G = aA
	H = aB
b:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	bq = m.G1
	if bq == 0 {
		goto J
	}
	I = D
	r = E
	J = F
	K = q
	L = G
	N = H
c:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	bt = m.G1
	if bt == 0 {
		goto M
	}
	aC = I
	aD = r
	aE = J
	aF = K
	aG = L
	aH = N
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	ad = aC
P:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e = aN
	c = aS
	j = aO
	ae = aP
	o = aQ
	p = aR
	goto e
a:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = y
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 24
	m.StepsLeft = b
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	k = aZ
	goto g
h:
	V = ae
	goto i
j:
	if j != 0 {
		ax = e
		ay = c
		az = j
		ac = V
		aA = o
		aB = p
		goto F
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if h == 0 {
		D = e
		E = c
		F = j
		q = h
		G = o
		H = p
		goto b
	}
	if h&3 != 0 {
		D = e
		E = c
		F = j
		q = h
		G = o
		H = p
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a2&31 != 12 {
		D = e
		E = c
		F = j
		q = h
		G = o
		H = p
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(h+16)))
	ag = af & -2
	W = ag
	P = h
	Q = ag
	i = af
	goto k
l:
	R = W
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 27862220 {
		ai = R
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if X != 0 {
		R = X
		goto T
	}
	Y = X
	goto m
n:
	m.StepsLeft = b - 1
	Fn5076(m, Q, 27862220)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		s = e
		t = c
		u = Y
		v = P
		w = Q
		x = i
		y = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aj = P + 20
	if i&1 == 0 {
		goto U
	}
	ak = aj
V:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(c+8)))
	S = ba
	d = ak
	l = a9
	goto s
U:
	a8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = a8
	goto V
t:
	m.StepsLeft = b - 1
	bc = m.T0[l].(func(*base.Module, int32, int32) int32)(m, e, S)
	a = m.M
	b = m.StepsLeft
	al = 1
	bd = m.G1
	if bd == al {
		s = e
		t = c
		u = S
		v = d
		w = l
		x = i
		y = al
		goto a
	}
	f = bc
	goto u
v:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = base.B2i32(g == 0)
	if g == 0 {
		I = bf
		r = g
		J = f
		K = d
		L = l
		N = i
		goto c
	}
	am = g & 3
	if am != 0 {
		I = am
		r = g
		J = f
		K = d
		L = l
		N = i
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	bg = base.B2i32(an&31 != 12)
	if an&31 != 12 {
		I = bg
		r = g
		J = f
		K = d
		L = l
		N = i
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ap = ao & -2
	Z = ap
	T = g
	A = ap
	B = ao
	goto w
x:
	U = Z
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 27862220 {
		aq = U
		goto C
	}
	aa = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if aa != 0 {
		U = aa
		goto W
	}
	ab = aa
	goto y
z:
	m.StepsLeft = b - 1
	Fn5076(m, A, 27862220)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		s = ab
		t = T
		u = f
		v = d
		w = A
		x = B
		y = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ar = T + 20
	if B&1 == 0 {
		goto X
	}
	C = ar
Y:
	as = base.B2i32(C != d)
	if C != d {
		aC = as
		aD = C
		aE = f
		aF = d
		aG = A
		aH = B
		goto N
	}
	if f != 0 {
		goto Z
	}
	at = 3
aa:
	au = as
	av = C
	aw = at
	goto E
X:
	bm = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = bm
	goto Y
Z:
	at = f
	goto aa
G:
	m.StepsLeft = b
	return ac
H:
	m.StepsLeft = b - 1
	Fn5077(m, q, 25185210)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		s = D
		t = E
		u = F
		v = q
		w = G
		x = H
		y = 3
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn5077(m, r, 25185210)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		s = I
		t = r
		u = J
		v = K
		w = L
		x = N
		y = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bv = *(*int32)(unsafe.Add(a, _consts[112]))
	ad = bv
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, ad, 25231413, 0)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		s = ad
		t = aD
		u = aE
		v = aF
		w = aG
		x = aH
		y = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ai, aj, ak, al, am, f, an, ao, ap, aq, ar, as, at, b, j int32
	var d, N, O, P, v, au, av, aw, ax, ay, az, aA, w, aB, k, Q int32
	var aC, z, R, aD, aE, S, aF, aG, A, T, U, l, B, n, aH, aI int32
	var V, aJ, C, D, E, aK, W, X, aL, aM, e, aN, Y, o, x, aO int32
	var p, aP, Z, F, aQ, aa, aR, aS, y, aT, h, q, aU, ab, aV, ac int32
	var r, aW, ad, s, t, u, aX, ae, af, ag, ah, aY, aZ, G, a0, a1 int32
	var a2, H, I, J, K, L, a3, a4, a5, a6, a7, a8, g, a9, ba, bb int32
	i = 0
	ai = m.G1
	if ai == 2 {
		goto g
	}
	b = l0
	j = l1
	d = l2
	N = i
	O = i
	P = i
	v = i
h:
	au = m.G1
	if au == 2 {
		goto i
	}
	w = i
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	l = N
	B = O
	n = P
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	E = j
n:
	aK = m.G1
	W = 0
	if base.B2i32(aK == W)|base.B2i32(w == W) != 0 {
		goto o
	}
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	e = E
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	o = n
	x = v
t:
	aO = m.G1
	if aO == 0 {
		goto u
	}
	p = x
v:
	aP = m.G1
	if aP == 0 {
		goto w
	}
	F = e
x:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(w == 1) != 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 0 {
		goto A
	}
	y = F
c:
	aT = m.G1
	if aT == 0 {
		goto B
	}
C:
	h = y
	q = p
D:
	aU = m.G1
	if aU == 0 {
		goto E
	}
	ad = b
F:
	s = ad
	t = h
	u = q
a:
	aX = m.G1
	if aX == 0 {
		goto G
	}
	ae = s
	af = t
	ag = o
	ah = u
H:
	aY = m.G1
	if aY == 0 {
		goto I
	}
	G = ae
J:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(w == 2) != 0 {
		goto K
	}
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	m.StepsLeft = c
	return
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 28
	am = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	ao = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+16))
	as = *(*int32)(unsafe.Add(a, uint32(f)+20))
	at = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = an
	j = ao
	d = ap
	N = aq
	O = at
	P = ar
	v = as
	goto h
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = B
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 28
	m.StepsLeft = c
	return
i:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	w = aA
	goto j
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&8192 == 0 {
		goto N
	}
	if k&1073745920 != 0 {
		goto O
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	A = aG
e:
	T = A + j
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	l = U
	B = T
	n = base.B2i32(d <= T-U)
	goto l
N:
	if b == 0 {
		goto b
	}
	if b&3 != 0 {
		goto b
	}
	if k&31 != 26 {
		goto b
	}
	if k&118810 == 53274 {
		goto b
	}
	if k&131072 != 0 {
		goto P
	}
	Q = 1610612736
Q:
	z = Q
R:
	R = 66584576
	if z&R != R {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(aD+16))))
	S = aE
T:
	A = S - j - 16
	goto e
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	z = aC
	goto R
P:
	Q = 1879048193
	goto Q
S:
	S = int32(uint32(z)>>17)&508 + 12
	goto T
O:
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	A = aF
	goto e
m:
	if n != 0 {
		e = j
		goto r
	}
	aI = base.B2i32(b == 0)
	if b == 0 {
		D = aI
		goto f
	}
	V = b & 3
	if V != 0 {
		D = V
		goto f
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	C = aJ & 8
	if C != 0 {
		ae = b
		af = C
		ag = n
		ah = v
		goto H
	}
	D = C
f:
	E = D
	goto n
o:
	X = 0
	m.StepsLeft = c - 1
	Fn9463(m, b, l, X, d)
	a = m.M
	c = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		H = b
		I = E
		J = n
		K = v
		L = X
		goto d
	}
	goto p
q:
	m.StepsLeft = c
	return
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	o = Y
	x = base.B2i32(Y&8192 == 0)
	goto t
u:
	if x != 0 {
		h = e
		q = x
		goto D
	}
	p = base.B2i32(b == 0)
	goto v
w:
	if p != 0 {
		y = e
		goto c
	}
	if b&3 != 0 {
		y = e
		goto c
	}
	if o&1073745920 == 0 {
		y = e
		goto c
	}
	Z = base.B2i32(d <= e)
	if d <= e {
		s = b
		t = Z
		u = p
		goto a
	}
	F = Z
	goto x
y:
	m.StepsLeft = c - 1
	Fn9463(m, b, l, 0, d)
	a = m.M
	c = m.StepsLeft
	aa = 1
	aR = m.G1
	if aR == aa {
		H = b
		I = F
		J = o
		K = p
		L = aa
		goto d
	}
	goto z
A:
	m.StepsLeft = c
	return
B:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B - d
	goto C
E:
	if d <= h {
		s = b
		t = h
		u = q
		goto a
	}
	ab = b + 16
	if o&8192 != 0 {
		goto U
	}
	ac = ab
V:
	r = ac + l
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(aW)
	if d < 2 {
		s = r
		t = h
		u = q
		goto a
	}
	if d == 0 {
		s = r
		t = h
		u = q
		goto a
	}
	base.MemoryFill(m, r, int32(0), d)
	ad = r
	goto F
U:
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = aV
	goto V
G:
	m.StepsLeft = c
	return
I:
	aZ = *(*int32)(unsafe.Add(a, _consts[112]))
	G = aZ
	goto J
K:
	m.StepsLeft = c - 1
	Fn5036(m, G, 25291298, 0)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		H = G
		I = af
		J = ag
		K = ah
		L = 2
		goto d
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	a7 = *(*int32)(unsafe.Add(a, _consts[30]))
	a8 = *(*int32)(unsafe.Add(a, _consts[113]))
	p = 0
	G = a7
	k = a8
	goto s
t:
	P = 0
	m.StepsLeft = b - 1
	ba = Fn9473(m, G, P, P, k)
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
	bs = Fn4561(m, H)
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
	bv = Fn4593(m, Q, S)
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
	bI = Fn3984(m, s, u)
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
	bO = *(*int32)(unsafe.Add(a, _consts[30]))
	bP = *(*int32)(unsafe.Add(a, _consts[113]))
	w = 0
	J = bO
	q = bP
	goto G
H:
	ax = 0
	m.StepsLeft = b - 1
	bR = Fn9473(m, J, ax, ax, q)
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
	b9 = Fn4561(m, K)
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
	cc = Fn4593(m, X, Z)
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
	cp = Fn11033(m, x)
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
	ct = Fn9591(m, o, O, B)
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
	Fn9571(m, r, o)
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
	cA = Fn3984(m, s, r)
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
	cE = Fn11033(m, r)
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
func Fn10077(m *base.Module, l0 int32) int32 {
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
	aM = Fn11093(m)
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
	cy = *(*int32)(unsafe.Add(a, _consts[114]))
	J = cy
	K = af
	goto Z
aa:
	aU = 1
	m.StepsLeft = b - 1
	cA = Fn10834(m, ad, J, aU, K)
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
	aY = *(*int32)(unsafe.Add(a, _consts[75]))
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
	dc = *(*int32)(unsafe.Add(a, _consts[115]))
	P = dc
	Q = O
	goto an
ao:
	m.StepsLeft = b - 1
	de = Fn10834(m, ak, P, 2, Q)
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
	Fn10142(m, z, a9)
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
	Fn10335(m, j, ap, bg)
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
	bi = *(*int32)(unsafe.Add(a, _consts[75]))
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
	en = Fn12431(m, 28445840, V)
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
	Fn10316(m, aw)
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
	Fn12714(m, d, e0, bG, 1000000000, bG)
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
	eH = Fn10144(m, D, aG, 0)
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
func Fn10258(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, cn, co, cp, cq, cr, s, cs, ct, cu, cv, cw, cx, d, a8, av int32
	var a9, aw, J, cy, cz, cA, cB, cC, cD, cE, g, cF, cG, ba, bb, z int32
	var K, cH, bc, ax, cI, bd, be, A, c, cJ, bf, L, cK, cL, cM, cN int32
	var cO, N, cP, cQ, cR, cS, O, bg, bh, bi, cT, cU, cV, cW, cX, cY int32
	var cZ, ay, c0, c1, az, P, Q, aA, c2, bj, c3, c4, R, c5, c6, bk int32
	var bl, c7, c8, bm, c9, bn, bo, da, bp, bq, db, dc, dd, de, df, dg int32
	var S, dh, di, dj, br, dk, B, dl, T, dm, U, dn, do, dp, dq, dr int32
	var V, ds, dt, du, dv, h, t, C, bs, dw, dx, dy, dz, dA, dB, dC int32
	var aB, dD, u, dE, dF, bt, bu, bv, W, X, dG, aC, bw, dH, bx, dI int32
	var dJ, dK, by, dL, bz, Y, Z, dM, dN, aD, dO, bA, dP, dQ, bB, bC int32
	var bD, bE, dR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, bF, bG, d0, e int32
	var d1, aE, bH, ab, ac, i, aF, d2, ad, d3, d4, d5, d6, d7, D, d8 int32
	var d9, ea, eb, ec, aG, ae, bI, aH, bJ, ed, ee, ef, eg, eh, ei, ej int32
	var aI, ek, bK, aJ, aK, aL, el, bL, em, en, v, eo, bM, ep, eq, bN int32
	var aM, er, bO, es, et, bP, bQ, bR, eu, ev, ew, ex, ey, ez, E, eA int32
	var eB, eC, bS, eD, f, eE, bT, af, w, eF, ag, eG, bU, eH, eI, eJ int32
	var eK, eL, ah, eM, eN, eO, eP, aN, aO, F, bV, eQ, eR, eS, eT, eU int32
	var eV, eW, bW, eX, eY, aP, aQ, eZ, bX, e0, e1, bY, e2, e3, e4, e5 int32
	var e6, e7, e8, ai, e9, fa, fb, bZ, fc, b0, b1, fd, fe, G, ff, fg int32
	var aj, fh, aR, fi, fj, fk, fl, fm, aS, fn, fo, fp, ak, b2, aT, fq int32
	var fr, fs, ft, fu, fv, fw, al, fx, fy, b3, x, fz, b4, b5, fA, fB int32
	var H, fC, fD, fE, b6, I, am, b7, fF, fG, fH, b8, fI, b9, aU, fJ int32
	var an, fK, ca, fL, fM, cb, cc, fN, aV, aW, aX, fO, fP, fQ, fR, fS int32
	var fT, aY, fU, fV, fW, cd, fX, j, fY, fZ, f0, ce, ao, f1, cf, f2 int32
	var f3, f4, f5, f6, ap, f7, f8, f9, ga, aZ, a0, aq, cg, gb, gc, gd int32
	var ge, gf, gg, gh, ch, gi, gj, a1, a2, gk, ci, gl, gm, gn, gp, gq int32
	var gr, gs, gt, gu, ar, gv, gw, gx, gy, a3, gz, gA, cj, gB, gC, gD int32
	var gE, gF, as, gG, gH, gI, gJ, a4, a5, at, ck, gK, gL, gM, gN, gO int32
	var gP, gQ, cl, gR, gS, a6, a7, gT, cm, gU, gV, gW, gX, gY, gZ, g0 int32
	var g1, g2, au, g3, g4, g5, g6, g7, k, l, n, o, p, q, g8, g9 int32
	var ha, hb, hc, hd, y, he, hf, hg int32
	var hh int64
	_, _ = gl, gU
	r = 0
	cn = m.G1
	if cn == 2 {
		goto r
	}
	d = l0
	a8 = r
	av = r
	a9 = r
	aw = r
	J = r
s:
	cy = m.G1
	if cy == 2 {
		goto t
	}
	g = r
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	A = a8
	c = a9
w:
	cJ = m.G1
	bf = 0
	if base.B2i32(cJ == bf)|base.B2i32(g == bf) != 0 {
		goto x
	}
	B = av
y:
	dl = m.G1
	if dl != 0 {
		goto z
	}
	T = 25294007
A:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	e = A
C:
	d1 = m.G1
	if d1 == 0 {
		goto D
	}
	ac = d
	i = T
	aF = J
E:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	f = ac
G:
	eE = m.G1
	if eE == 0 {
		goto H
	}
	af = B
	w = aF
I:
	eF = m.G1
	if eF == 0 {
		goto J
	}
	ag = af
K:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
	b0 = ag
M:
	b1 = b0
N:
	fd = m.G1
	if fd == 0 {
		goto O
	}
	G = b1
P:
	ff = m.G1
	if ff == 0 {
		goto Q
	}
	aj = e
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	j = aj
T:
	fY = m.G1
	if fY == 0 {
		goto U
	}
	ao = j
V:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 5) != 0 {
		goto W
	}
X:
	a3 = ao
f:
	gz = m.G1
	if gz == 0 {
		goto Y
	}
Z:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
ab:
	g7 = m.G1
	if g7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	ct = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cs
	a8 = cx
	av = cu
	a9 = ct
	aw = cv
	J = cw
	goto s
a:
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = q
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 4
	hd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = p
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 24
	m.StepsLeft = b
	return 0
t:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	g = cE
	goto u
v:
	cG = m.G0
	ba = cG + -64
	m.G0 = ba
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	z = d + 4
b:
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if K == 0 {
		goto ad
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if cH&8220 != 0 {
		goto ae
	}
	bd = K
af:
	be = bd
ag:
	A = be
	c = ba
	goto w
g:
	switch d {
	case 0:
		z = 28506244
		goto b
	default:
	case 2:
		goto ah
	case 6:
		goto ai
	}
	if d&1 != 0 {
		goto aj
	}
	bb = 28507740
ak:
	z = bb
	goto b
ai:
	z = 28506240
	goto b
ah:
	z = 28506236
	goto b
aj:
	bb = 28506172
	goto ak
ad:
	be = 0
	goto ag
ae:
	bc = K
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bc+20)))
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	if cI&8220 != 0 {
		bc = ax
		goto al
	}
	bd = ax
	goto af
x:
	L = 0
	cK = m.G1
	if cK == 2 {
		goto am
	}
	O = A
	bg = L
	bh = L
	bi = L
an:
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	ay = L
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	P = bg
	Q = bh
	aA = bi
ar:
	c2 = m.G1
	bj = 0
	if base.B2i32(c2 == bj)|base.B2i32(ay == bj) != 0 {
		goto as
	}
	R = O
at:
	c5 = m.G1
	c6 = m.G1
	if c6 != 0 {
		goto au
	}
	bk = base.B2i32(R == 2)
av:
	if bk != 0 {
		goto aw
	}
	bl = 1
ax:
	if bl != 0 {
		goto ay
	}
	bo = P
az:
	da = m.G1
	if da == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		k = d
		l = A
		n = av
		o = aw
		p = J
		q = 0
		goto a
	}
	B = br
	goto y
am:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	cQ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = cP
	bg = cR
	bh = cS
	bi = cQ
	goto an
i:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bq
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = P
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	br = 0
	goto h
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	ay = cZ
	goto ap
aq:
	c1 = m.G0
	az = c1 - 16
	m.G0 = az
	P = 2
	Q = az + 15
	aA = az
	goto ar
as:
	m.StepsLeft = b - 1
	c3 = Fn10559(m, O, Q, 4920)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		bp = O
		bq = 0
		goto i
	}
	R = c3
	goto at
au:
	bk = Q
	goto av
aw:
	bl = c5
	goto ax
ay:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(ay == 1) != 0 {
		goto aB
	}
	bn = P
aC:
	bo = bn
	goto az
aB:
	m.StepsLeft = b - 1
	c8 = Fn9513(m, R)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c9 = m.G1
	if c9 == bm {
		bp = R
		bq = bm
		goto i
	}
	bn = c8
	goto aC
aA:
	m.G0 = aA + 16
	br = bo
	goto h
z:
	T = aw
	goto A
B:
	U = 0
	dn = m.G1
	if dn == 2 {
		goto aD
	}
	h = d
	t = 27870368
	C = U
	bs = U
aE:
	dw = m.G1
	if dw == 2 {
		goto aF
	}
	aB = U
aG:
	dD = m.G1
	if dD != 0 {
		goto aH
	}
	u = base.B2i32(h == 0)
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	bv = U
	W = C
	X = u
aK:
	dG = m.G1
	if dG == 0 {
		goto aL
	}
aM:
	dH = m.G1
	bx = 0
	if base.B2i32(dH == bx)|base.B2i32(aB == bx) != 0 {
		goto aN
	}
aO:
	dJ = m.G1
	if dJ == 0 {
		goto aP
	}
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
	Y = W
	Z = X
c:
	dM = m.G1
	if dM == 0 {
		goto aS
	}
	aD = t
aT:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(aB == 1) != 0 {
		goto aU
	}
aV:
	dQ = m.G1
	if dQ == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = 1
	d0 = m.G1
	if d0 == bG {
		k = d
		l = A
		n = B
		o = T
		p = J
		q = bG
		goto a
	}
	e = bF
	goto C
aD:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	dt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	du = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+12))
	h = ds
	t = dt
	C = dv
	bs = du
	goto aE
k:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bE
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = h
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bC
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 16
	bF = 0
	goto j
aF:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	aB = dC
	goto aG
aH:
	u = bs
	goto aI
aJ:
	if u != 0 {
		Y = C
		Z = u
		goto c
	}
	if h&3 != 0 {
		Y = C
		Z = u
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if dF&31 != 12 {
		Y = C
		Z = u
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bu = bt & -2
	bv = bu
	W = bt
	X = bu
	goto aK
aL:
	aC = bv
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == aC {
		goto aQ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aC+52)))
	if bw != 0 {
		aC = bw
		goto aX
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5076(m, X, t)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bB = t
		bC = W
		bD = X
		bE = 0
		goto k
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	by = h + 20
	if W&1 != 0 {
		goto aY
	}
	dL = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = dL
aZ:
	bF = bz
	goto j
aY:
	bz = by
	goto aZ
aS:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	aD = dN
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5077(m, h, aD)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dP = m.G1
	if dP == bA {
		bB = aD
		bC = Y
		bD = Z
		bE = bA
		goto k
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(e+160))))
	switch aE&3 - 1 {
	case 0:
		goto a0
	case 1:
		goto a1
	case 2:
		ab = T
		goto d
	default:
	}
	if aE&16 != 0 {
		goto a2
	}
	bH = 25226887
a3:
	ab = bH
d:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	ac = c + 48
	i = ab
	aF = aE
	goto E
a0:
	ab = 25222967
	goto d
a1:
	ab = 25214918
	goto d
a2:
	bH = 25248763
	goto a3
F:
	ad = 0
	d3 = m.G1
	if d3 == 2 {
		goto a4
	}
	aG = 25224056
	ae = ac
	bI = ad
	aH = ad
	bJ = ad
a5:
	ed = m.G1
	if ed == 2 {
		goto a6
	}
	aI = ad
a7:
	ek = m.G1
	if ek == 0 {
		goto a8
	}
	aK = bI
	aL = bJ
a9:
	el = m.G1
	bL = 0
	if base.B2i32(el == bL)|base.B2i32(aI == bL) != 0 {
		goto ba
	}
	v = aK
bb:
	eo = m.G1
	if eo == 0 {
		goto bc
	}
	aM = aH
bd:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aI == 1) != 0 {
		goto be
	}
bf:
	et = m.G1
	if et == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eD = m.G1
	if eD == 1 {
		k = ac
		l = e
		n = B
		o = i
		p = aF
		q = 2
		goto a
	}
	f = bS
	goto G
a4:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 20
	d7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aG = d8
	ae = ec
	bI = d9
	aH = ea
	bJ = eb
	goto a5
m:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bR
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aG
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aL
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	bS = 0
	goto l
a6:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	aI = ej
	goto a7
a8:
	bK = m.G0
	aJ = bK - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ae
	aK = bK
	aL = aJ
	goto a9
ba:
	m.StepsLeft = b - 1
	em = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bP = aK
		bQ = aH
		bR = 0
		goto m
	}
	v = em
	goto bb
bc:
	bM = v + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ep&32 != 0 {
		goto bh
	}
	bN = bM
bi:
	aM = bN
	goto bd
bh:
	eq = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = eq
	goto bi
be:
	m.StepsLeft = b - 1
	Fn9362(m, v, aM, aG, ae)
	a = m.M
	b = m.StepsLeft
	bO = 1
	es = m.G1
	if es == bO {
		bP = v
		bQ = aM
		bR = bO
		goto m
	}
	goto bf
bg:
	m.G0 = aL + 16
	bS = v
	goto l
H:
	bT = *(*int32)(unsafe.Add(a, uint32(e+252)))
	af = bT
	w = base.B2i32(bT == 2)
	goto I
J:
	if w != 0 {
		b1 = af
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	ag = c + 32
	goto K
L:
	bU = 0
	eH = m.G1
	if eH == 2 {
		goto bj
	}
	aN = f
	aO = 25384938
	F = ag
	bV = bU
bk:
	eQ = m.G1
	if eQ == 2 {
		goto bl
	}
	bW = bU
bm:
	eX = m.G1
	if eX == 0 {
		goto bn
	}
	aQ = bV
bo:
	eZ = m.G1
	bX = 0
	if base.B2i32(eZ == bX)|base.B2i32(bW == bX) != 0 {
		goto bp
	}
	bY = F
bq:
	e2 = m.G1
	if e2 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fc = m.G1
	if fc == 1 {
		k = f
		l = e
		n = ag
		o = i
		p = w
		q = 3
		goto a
	}
	b0 = bZ
	goto M
bj:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ah)))
	eN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aN = eM
	aO = eN
	F = eO
	bV = eP
	goto bk
bs:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aN
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aQ
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	bZ = 0
	goto n
bl:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	bW = eW
	goto bm
bn:
	eY = m.G0
	aP = eY - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = F
	aQ = aP
	goto bo
bp:
	m.StepsLeft = b - 1
	e0 = Fn9357(m, aN, aO, F)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bs
	}
	bY = e0
	goto bq
br:
	m.G0 = aQ + 16
	bZ = bY
	goto n
O:
	fe = *(*int32)(unsafe.Add(a, uint32(e+236)))
	G = base.B2i32(fe != 1)
	goto P
Q:
	if G != 0 {
		a3 = e
		goto f
	}
	fg = *(*int32)(unsafe.Add(a, uint32(e+224)))
	aj = fg
	goto R
S:
	aR = 0
	fi = m.G1
	if fi == 2 {
		goto bt
	}
	ak = aj
	b2 = aR
	aT = aR
bu:
	fq = m.G1
	if fq == 2 {
		goto bv
	}
	al = aR
bw:
	fx = m.G1
	if fx == 0 {
		goto bx
	}
	x = b2
by:
	fz = m.G1
	b4 = 0
	if base.B2i32(fz == b4)|base.B2i32(al == b4) != 0 {
		goto bz
	}
	H = ak
bA:
	fC = m.G1
	if fC == 0 {
		goto bB
	}
	I = H
	am = aT
bC:
	b7 = 1
	fF = m.G1
	if fF|am == 0 {
		aU = I<<(uint(b7)%32) | b7
		goto bD
	}
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(al == 1) != 0 {
		goto bE
	}
	b9 = I
bF:
	aU = b9
bD:
	fJ = m.G1
	if fJ == 0 {
		goto bG
	}
	an = aU
bH:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(al == 2) != 0 {
		goto bI
	}
	cb = an
bJ:
	cc = cb
bK:
	fN = m.G1
	if fN == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fX = m.G1
	if fX == 1 {
		k = f
		l = aj
		n = G
		o = i
		p = w
		q = 4
		goto a
	}
	j = cd
	goto T
bt:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 12
	fm = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(aS)))
	fo = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ak = fn
	b2 = fp
	aT = fo
	goto bu
e:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aX
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aV
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aW
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cd = 0
	goto o
bv:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	al = fw
	goto bw
bx:
	fy = m.G0
	b3 = fy - 16
	m.G0 = b3
	x = b3
	goto by
bz:
	b5 = 0
	m.StepsLeft = b - 1
	fA = Fn8067(m, ak, b5)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		aV = ak
		aW = aT
		aX = b5
		goto e
	}
	H = fA
	goto bA
bB:
	if H == 0 {
		cc = 2
		goto bK
	}
	m.StepsLeft = b - 1
	fD = Fn7109(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(H+4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(fE+36)))
	I = b6
	am = base.B2i32(b6+1073741824 < 0)
	goto bC
bE:
	m.StepsLeft = b - 1
	fH = Fn4195(m, I)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fI = m.G1
	if fI == b8 {
		aV = I
		aW = am
		aX = b8
		goto e
	}
	b9 = fH
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aU
	an = x + 8
	goto bH
bI:
	ca = 2
	m.StepsLeft = b - 1
	fL = Fn3969(m, ca, an)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aV = an
		aW = am
		aX = ca
		goto e
	}
	cb = fL
	goto bJ
bL:
	m.G0 = x + 16
	cd = cc
	goto o
U:
	if j == 2 {
		a3 = j
		goto f
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if fZ&32 != 0 {
		goto bM
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ce = f0
bN:
	hh = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = hh
	ao = c + 16
	goto V
bM:
	ce = j + 12
	goto bN
W:
	cf = 0
	f2 = m.G1
	if f2 == 2 {
		goto bO
	}
	aZ = f
	a0 = 25385012
	aq = ao
	cg = cf
bP:
	gb = m.G1
	if gb == 2 {
		goto bQ
	}
	ch = cf
bR:
	gi = m.G1
	if gi == 0 {
		goto bS
	}
	a2 = cg
bT:
	gk = m.G1
	ci = 0
	if base.B2i32(gk == ci)|base.B2i32(ch == ci) != 0 {
		goto bU
	}
bV:
	gn = m.G1
	if gn == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		k = f
		l = ao
		n = G
		o = i
		p = w
		q = 5
		goto a
	}
	goto X
bO:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 16
	f6 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	f8 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aZ = f7
	a0 = f8
	aq = f9
	cg = ga
	goto bP
bX:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = 0
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aZ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = a2
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 16
	goto p
bQ:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	ch = gh
	goto bR
bS:
	gj = m.G0
	a1 = gj - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aq
	a2 = a1
	goto bT
bU:
	m.StepsLeft = b - 1
	gl = Fn9357(m, aZ, a0, aq)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		goto bX
	}
	goto bV
bW:
	m.G0 = a2 + 16
	goto p
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	goto Z
aa:
	cj = 0
	gB = m.G1
	if gB == 2 {
		goto bY
	}
	a4 = f
	a5 = 25331080
	at = c
	ck = cj
bZ:
	gK = m.G1
	if gK == 2 {
		goto b0
	}
	cl = cj
b1:
	gR = m.G1
	if gR == 0 {
		goto b2
	}
	a7 = ck
b3:
	gT = m.G1
	cm = 0
	if base.B2i32(gT == cm)|base.B2i32(cl == cm) != 0 {
		goto b4
	}
b5:
	gW = m.G1
	if gW == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	g6 = m.G1
	if g6 == 1 {
		k = f
		l = a3
		n = G
		o = i
		p = w
		q = 6
		goto a
	}
	goto ab
bY:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 16
	gF = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gF)))
	gG = *(*int32)(unsafe.Add(a, uint32(as)))
	gH = *(*int32)(unsafe.Add(a, uint32(as)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	a4 = gG
	a5 = gH
	at = gI
	ck = gJ
	goto bZ
b7:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = 0
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a7
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 16
	goto q
b0:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 4
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	cl = gQ
	goto b1
b2:
	gS = m.G0
	a6 = gS - 16
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = at
	a7 = a6
	goto b3
b4:
	m.StepsLeft = b - 1
	gU = Fn9357(m, a4, a5, at)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		goto b7
	}
	goto b5
b6:
	m.G0 = a7 + 16
	goto q
ac:
	m.G0 = c - -64
	m.StepsLeft = b
	return f
}
func Fn10268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, d, f int32
	var i, U, G, x, n, aN, aO, aP, aQ, aR, aS, aT, j, aU, aV, y int32
	var aW, aX, aY, H, aZ, c, z, a0, k, a1, V, W, I, a2, X, J int32
	var a3, a4, a5, a6, a7, Y, a8, a9, Z, K, ba, bb, bc, bd, be, bf int32
	var bg, L, bh, bi, A, bj, aa, bk, bl, e, bm, bn, N, bo, bp, ab int32
	var bq, br, bs, ac, ad, ae, bt, bu, bv, bw, bx, by, af, bz, bA, bB int32
	var ag, bC, g, bD, o, bE, B, bF, ah, bG, bH, ai, bI, aj, bJ, w int32
	var bK, ak, al, O, bL, bM, bN, am, bO, C, P, bP, bQ, D, bR, bS int32
	var bT, an, bU, bV, ao, E, F, Q, R, S, bW, bX, bY, ap, bZ, aq int32
	var ar, as, at, au, b0, av, aw, ax, ay, az, aA, b1, b2, T, b3, b4 int32
	var b5, p, q, r, s, t, u, b6, b7, b8, b9, ca, cb, l, cc, cd int32
	var ce int32
	_ = bp
	v = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	d = l0
	f = l1
	i = l2
	U = v
	G = v
	x = v
	n = v
g:
	aN = m.G1
	if aN == 2 {
		goto h
	}
	j = v
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
	y = U
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	c = y
	z = G
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	k = x
o:
	a1 = m.G1
	if a1|k == 0 {
		goto p
	}
	I = z
q:
	a2 = m.G1
	X = 0
	if base.B2i32(a2 == X)|base.B2i32(j == X) != 0 {
		goto r
	}
	g = I
s:
	bD = m.G1
	if bD == 0 {
		goto t
	}
	o = n
u:
	bE = m.G1
	if bE == 0 {
		goto v
	}
	B = k
w:
	bF = m.G1
	if B != 0 {
		goto x
	}
	ah = 1
y:
	if ah != 0 {
		goto z
	}
	w = d
A:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	O = B
C:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 2) != 0 {
		goto D
	}
	am = w
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	C = am
	P = O
b:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	D = P
H:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	an = c
J:
	bU = m.G1
	if bU == 0 {
		goto K
	}
	ao = an
L:
	E = C
	F = ao
	Q = g
	R = D
	S = o
M:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
	ap = E
O:
	bZ = m.G1
	if bZ == 0 {
		goto P
	}
	aq = ap
	ar = F
	as = Q
	at = R
	au = S
Q:
	b0 = m.G1
	if b0 == 0 {
		goto R
	}
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
S:
	b1 = m.G1
	if b1 == 0 {
		goto T
	}
	T = aw
U:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	b5 = m.G1
	if b5 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 28
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aG
	f = aM
	i = aH
	U = aI
	G = aJ
	x = aK
	n = aL
	goto g
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = u
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = t
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 28
	m.StepsLeft = b
	return 0
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	j = aT
	goto i
j:
	aV = *(*int32)(unsafe.Add(a, _consts[116]))
	y = base.B2i32(aV == f)
	goto k
l:
	if y != 0 {
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[118]))
	if aX == f {
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, _consts[119]))
	if aY != f {
		aw = d
		ax = y
		ay = G
		az = x
		aA = n
		goto S
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = *(*int32)(unsafe.Add(a, _consts[117]))
	if aZ != d {
		goto Y
	}
	switch H - 2 {
	case 0, 8:
		goto Z
	default:
	}
Y:
	c = H
	z = base.B2i32(H&-3 == 0)
	goto m
Z:
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	m.StepsLeft = b
	return 0
n:
	if z != 0 {
		aq = d
		ar = c
		as = z
		at = x
		au = n
		goto Q
	}
	k = c & 3
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = base.B2i32(V&31 == 8)
	if V&31 == 8 {
		E = d
		F = c
		Q = W
		R = k
		S = n
		goto M
	}
	I = W
	goto q
r:
	J = 0
	a3 = m.G1
	if a3 == 2 {
		goto aa
	}
	Z = J
	K = J
ab:
	ba = m.G1
	if ba == 2 {
		goto ac
	}
	L = J
ad:
	bh = m.G1
	if bh == 0 {
		goto ae
	}
	A = Z
af:
	bj = m.G1
	aa = 0
	if base.B2i32(bj == aa)|base.B2i32(L == aa) != 0 {
		goto ag
	}
	e = A
ah:
	bm = m.G1
	if bm == 0 {
		goto ai
	}
	N = K
aj:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(L == 1) != 0 {
		goto ak
	}
al:
	br = m.G1
	if br == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bC = m.G1
	if bC == 1 {
		p = d
		q = c
		r = I
		s = k
		t = n
		u = 0
		goto a
	}
	g = ag
	goto s
aa:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	Z = a8
	K = a9
	goto ab
e:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ae
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	ag = 0
	goto d
ac:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	L = bg
	goto ad
ae:
	bi = *(*int32)(unsafe.Add(a, _consts[34]))
	A = bi
	goto af
ag:
	m.StepsLeft = b - 1
	bk = Fn5602(m, A, 8, 40)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		ac = A
		ad = K
		ae = 0
		goto e
	}
	e = bk
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bn | 16777216
	N = e + 16
	goto aj
ak:
	m.StepsLeft = b - 1
	bp = Fn9367(m, N, 27749632, 0)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bq = m.G1
	if bq == ab {
		ac = e
		ad = N
		ae = ab
		goto e
	}
	goto al
am:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bs | 32768
	m.StepsLeft = b - 1
	Fn5608(m, e)
	a = m.M
	b = m.StepsLeft
	ag = e
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	o = base.B2i32(c&255 == 14)
	goto u
v:
	if o != 0 {
		C = d
		P = k
		goto b
	}
	B = base.B2i32(k == 0)
	goto w
x:
	ah = bF
	goto y
z:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(j == 1) != 0 {
		goto an
	}
	aj = d
ao:
	bJ = m.G1
	if bJ == 0 {
		goto ap
	}
	w = aj
	goto A
an:
	m.StepsLeft = b - 1
	bH = Fn5990(m, g, d, f)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bI = m.G1
	if bI == ai {
		p = d
		q = c
		r = g
		s = B
		t = o
		u = ai
		goto a
	}
	aj = bH
	goto ao
ap:
	m.StepsLeft = b
	return 0
B:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = base.B2i32(ak&31 == 20)
	if ak&31 == 20 {
		C = w
		P = al
		goto b
	}
	O = al
	goto C
D:
	m.StepsLeft = b - 1
	bM = Fn5990(m, g, w, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = w
		q = c
		r = g
		s = O
		t = o
		u = 2
		goto a
	}
	am = bM
	goto E
F:
	m.StepsLeft = b
	return 0
G:
	bQ = *(*int32)(unsafe.Add(a, _consts[117]))
	D = bQ
	goto H
I:
	m.StepsLeft = b - 1
	bS = Fn5990(m, g, D, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		p = C
		q = c
		r = g
		s = D
		t = o
		u = 3
		goto a
	}
	an = bS
	goto J
K:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	ao = bV
	goto L
N:
	m.StepsLeft = b - 1
	bX = Fn5990(m, F, E, f)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		p = E
		q = F
		r = Q
		s = R
		t = S
		u = 4
		goto a
	}
	ap = bX
	goto O
P:
	m.StepsLeft = b
	return 0
R:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	m.StepsLeft = b
	return av
T:
	b2 = *(*int32)(unsafe.Add(a, _consts[3]))
	T = b2
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, T, 25263753, 0)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		p = T
		q = ax
		r = ay
		s = az
		t = aA
		u = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10281(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a9, ba, bb, bc, bd, l, be, bf, bg, bh, bi, bj, an, x, ao int32
	var ap, aq, ar, bk, bl, bm, bn, bo, bp, bq, e, br, bs, O, as, at int32
	var au, bt, bu, av, bv, P, f, y, Q, R, bw, aw, ax, bx, ay, S int32
	var by, d, T, U, bz, az, n, bA, bB, bC, bD, bE, V, bF, bG, bH int32
	var aA, aB, aC, bI, bJ, bK, bL, bM, bN, bO, aD, bP, bQ, W, D, bR int32
	var bS, aE, aF, aG, z, X, Y, aH, bT, E, bU, bV, aI, Z, bW, aJ int32
	var bX, bY, aK, aa, bZ, b0, b1, b2, b3, b4, b5, ab, b6, b7, b8, aL int32
	var b9, c, ca, cb, cc, g, cd, ce, cf, F, h, cg, aM, ch, ci, G int32
	var cj, aN, H, ck, cl, cm, aO, cn, A, ac, co, ad, cp, cq, cr, cs int32
	var ct, ae, cu, cv, cw, B, aP, aQ, cx, cy, cz, cA, cB, cC, cD, aR int32
	var cE, aS, cF, I, J, cG, aT, af, cH, cI, i, cJ, ag, aU, cK, aV int32
	var aW, cL, cM, cN, cO, cP, cQ, ah, cR, cS, cT, aX, cU, K, cV, cW int32
	var cX, aY, cY, j, aZ, a0, cZ, L, a1, c0, c1, a2, ai, N, aj, c2 int32
	var a3, c3, c4, c5, c6, c7, ak, c8, c9, da, k, o, a4, db, dc, dd int32
	var de, df, dg, dh, a5, di, dj, al, dk, dl, a6, a7, C, dm, dn, a8 int32
	var do, dp, dq, dr, ds, dt, du, dv, am, dw, dx, dy, dz, dA, p, q int32
	var r, s, t, u, dB, dC, dD, dE, dF, dG, v, dH, dI, dJ int32
	w = 0
	a9 = m.G1
	if a9 == 2 {
		goto h
	}
	an = l0
	x = l1
	ao = w
	ap = w
	aq = w
	ar = w
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	e = w
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	f = an
	y = ao
	Q = ap
	R = aq
m:
	bw = m.G1
	if bw == 0 {
		goto n
	}
	d = f
	T = Q
	U = ar
o:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(e == az) != 0 {
		goto p
	}
	c = T
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	g = U
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	F = x
	h = y
u:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	ci = m.G1
	if ci != 0 {
		goto x
	}
	G = base.B2i32(c+1073741824 < 0)
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	H = G
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	aO = d
C:
	cn = m.G1
	if cn == 0 {
		goto a
	}
	A = aO
	ac = H
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	K = ac
F:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	aY = A
H:
	cY = m.G1
	if cY == 0 {
		goto a
	}
	j = aY
	aZ = K
	a0 = h
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	N = aZ
	aj = a0
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
a:
	dA = m.G1
	if dA == 0 {
		goto M
	}
N:
	m.StepsLeft = b
	return
h:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = be
	x = bj
	ao = bf
	ap = bg
	aq = bh
	ar = bi
	goto i
b:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = u
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = t
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	m.StepsLeft = b
	return
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto k
l:
	bs = m.G0
	O = bs - 16
	m.G0 = O
	as = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = as
	at = 8
	au = *(*int32)(unsafe.Add(a, uint32(as+at)))
	bt = *(*int32)(unsafe.Add(a, uint32(au+at)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	av = *(*int32)(unsafe.Add(a, uint32(bu+80)))
	if av == 0 {
		goto O
	}
	bv = *(*int32)(unsafe.Add(a, uint32(av+8)))
	P = bv
P:
	f = P
	y = au
	Q = base.B2i32(P == 0)
	R = O
	goto m
O:
	P = 0
	goto P
n:
	if Q != 0 {
		goto a
	}
	if f&3 != 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if aw&31 != 7 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if ax != 0 {
		goto a
	}
	if aw&8192 != 0 {
		goto Q
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ay = bx
R:
	S = *(*int32)(unsafe.Add(a, uint32(ay)))
	by = base.B2i32(S == 0)
	if S == 0 {
		goto a
	}
	d = S
	T = by
	U = ax
	goto o
Q:
	ay = f + 12
	goto R
p:
	n = 0
	bA = m.G1
	if bA == 2 {
		goto S
	}
	aA = n
	aB = n
	aC = n
T:
	bI = m.G1
	if bI == 2 {
		goto U
	}
	aD = n
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	aG = n
	z = aA
	X = aB
	Y = aC
	aH = n
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
	Z = X
Z:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(aD == aJ) != 0 {
		goto aa
	}
	aK = z
ab:
	aa = aK
d:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b9 = m.G1
	if b9 == 1 {
		p = d
		q = x
		r = y
		s = T
		t = U
		u = 0
		goto b
	}
	c = aL
	goto q
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	aA = bH
	aB = bF
	aC = bG
	goto T
ad:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = z
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 12
	aL = 0
	goto e
U:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aD = bO
	goto V
W:
	bQ = m.G0
	W = bQ - 16
	m.G0 = W
	D = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = D
	bR = *(*int32)(unsafe.Add(a, uint32(D)))
	bS = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aE = bR + bS<<2
	aF = *(*int32)(unsafe.Add(a, uint32(D+8)))
	aG = aE
	z = 0
	X = aF
	Y = W
	aH = base.B2i32(uint32(aE) <= uint32(aF))
	goto X
Y:
	if aH != 0 {
		aa = z
		goto d
	}
	E = X
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(E+16)))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if bV&128 == 0 {
		goto af
	}
	aI = E + 28
	if uint32(aI) < uint32(aG) {
		E = aI
		goto ae
	}
	aa = z
	goto d
af:
	Z = E
	goto Z
aa:
	m.StepsLeft = b - 1
	bX = Fn11376(m, Z)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ad
	}
	aK = bX
	goto ab
ac:
	m.G0 = Y + 16
	aL = aa
	goto e
r:
	cb = *(*int32)(unsafe.Add(a, _consts[71]))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb+572))))
	g = base.B2i32(cc&8 == 0)
	goto s
t:
	if g != 0 {
		j = d
		aZ = x
		a0 = y
		goto I
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(x+28)))
	F = cf >> 1
	h = ce
	goto u
v:
	m.StepsLeft = b - 1
	Fn7127(m, h, F, 1024)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		p = d
		q = F
		r = h
		s = c
		t = g
		u = aM
		goto b
	}
	goto w
x:
	G = F
	goto y
z:
	if G != 0 {
		A = d
		ac = G
		goto D
	}
	aN = 1
	H = c<<(uint(aN)%32) | aN
	goto A
B:
	m.StepsLeft = b - 1
	cl = Fn3984(m, d, H)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		p = d
		q = H
		r = h
		s = c
		t = g
		u = 2
		goto b
	}
	aO = cl
	goto C
E:
	ad = 0
	cp = m.G1
	if cp == 2 {
		goto ag
	}
	B = c
	aP = ad
	aQ = ad
ah:
	cx = m.G1
	if cx == 2 {
		goto ai
	}
	aR = ad
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
	I = aP
	J = aQ
al:
	cG = m.G1
	aT = 0
	if base.B2i32(cG == aT)|base.B2i32(aR == aT) != 0 {
		goto am
	}
	i = I
an:
	cJ = m.G1
	if cJ == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		p = A
		q = ac
		r = h
		s = c
		t = g
		u = 3
		goto b
	}
	K = aX
	goto F
ag:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	cv = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	B = cu
	aP = cv
	aQ = cw
	goto ah
ap:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = B
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = J
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	aX = 0
	goto f
ai:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aR = cD
	goto aj
ak:
	aS = B >> 31
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	I = cF
	J = aS ^ B - aS
	goto al
am:
	af = 1
	m.StepsLeft = b - 1
	cH = Fn4174(m, I, af, af)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == af {
		goto ap
	}
	i = cH
	goto an
ao:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag&16384 != 0 {
		goto aq
	}
	cK = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = J
	aV = ag
	aW = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = aW
	if B < 0 {
		goto as
	}
at:
	aX = i
	goto f
aq:
	aU = ag&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	aV = aU
	aW = J
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(i))) = aV & -8193
	goto at
G:
	m.StepsLeft = b - 1
	cW = Fn3984(m, A, K)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		p = A
		q = K
		r = h
		s = c
		t = g
		u = 4
		goto b
	}
	aY = cW
	goto H
J:
	L = c - 1
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1&8192 == 0 {
		goto au
	}
	if int32(uint32(a1)>>15)&127 <= L {
		goto a
	}
	a2 = j + 12
av:
	ai = *(*int32)(unsafe.Add(a, uint32(a2+L<<2)))
	if 2147483645 < ai {
		goto a
	}
	if ai&1 == 0 {
		goto a
	}
	N = L
	aj = ai + 2
	goto K
au:
	c0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if c0 <= L {
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	a2 = c1
	goto av
L:
	a3 = 0
	c3 = m.G1
	if c3 == 2 {
		goto aw
	}
	k = j
	o = aj
	a4 = a3
ax:
	db = m.G1
	if db == 2 {
		goto ay
	}
	a5 = a3
az:
	di = m.G1
	if di == 0 {
		goto aA
	}
	a7 = N
	C = a4
aB:
	dm = m.G1
	if dm == 0 {
		goto aC
	}
aD:
	dn = m.G1
	a8 = 0
	if base.B2i32(dn == a8)|base.B2i32(a5 == a8) != 0 {
		goto aE
	}
c:
	dp = m.G1
	if dp == 0 {
		goto aF
	}
g:
	dz = m.G1
	if dz == 1 {
		p = j
		q = N
		r = aj
		s = c
		t = g
		u = 5
		goto b
	}
	goto a
aw:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	k = c8
	o = c9
	a4 = da
	goto ax
aG:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(am))) = k
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = C
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	goto g
ay:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a5 = dh
	goto az
aA:
	dj = m.G0
	al = dj - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = k
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dk&32 != 0 {
		goto aH
	}
	dl = *(*int32)(unsafe.Add(a, uint32(k+20)))
	a6 = dl
aI:
	*(*int32)(unsafe.Add(a, uint32(a6+N<<2))) = o
	a7 = base.B2i32(o == 0)
	C = al
	goto aB
aH:
	a6 = k + 12
	goto aI
aC:
	if a7 != 0 {
		goto c
	}
	if o&3 != 0 {
		goto c
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5606(m, k, o)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aG
	}
	goto c
aF:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = C + 12
	m.G0 = C + 16
	goto g
M:
	m.G0 = R + 16
	goto N
}
func Fn10336(m *base.Module, l0 int32, l1 int32) {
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
	a6 = Fn10337(m, F)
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
	Fn10330(m, H, z, k, l)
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
		bs = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bu = Fn4174(m, J, 2, ap)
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
	ce = Fn7435(m, L)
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
	bS = Fn7407(m, g)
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
	bW = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = bW
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25273754, 0)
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
func Fn10613(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bZ, b0, b1, b2, b3, u, b4, b5, b6, b7, b8, b9, r, aj, a1 int32
	var ak, al, v, ca, cb, cc, cd, ce, cf, cg, g, ch, ci, a2, d, cj int32
	var a3, w, ck, cl, cm, cn, co, C, cp, cq, cr, cs, ct, a4, a5, a6 int32
	var am, O, cu, cv, cw, cx, cy, cz, cA, P, cB, cC, a7, cD, cE, D int32
	var Q, R, cF, a8, cG, a9, cH, cI, an, cJ, S, cK, ba, T, cL, cM int32
	var bb, cN, E, cO, bc, bd, ao, ap, cP, cQ, cR, be, cS, bf, cT, aq int32
	var ar, as, at, cU, cV, cW, cX, cY, cZ, F, c0, c1, c2, bg, c3, f int32
	var c4, c5, x, c6, s, c7, c8, c9, da, bh, db, dc, au, dd, bi, de int32
	var av, df, dg, bj, y, dh, di, bk, dj, dk, bl, bm, aw, dl, dm, ax int32
	var dn, U, c, do, dp, ay, az, bn, bo, dq, dr, ds, dt, V, du, bp int32
	var dv, dw, G, dx, dy, W, dz, bq, h, aA, e, dA, dB, dC, dD, dE int32
	var dF, dG, dH, z, dI, dJ, dK, dL, dM, dN, dO, br, dP, X, dQ, bs int32
	var bt, bu, dR, dS, bv, dT, bw, Y, dU, aB, dV, bx, by, dW, dX, dY int32
	var dZ, d0, d1, d2, bz, d3, d4, d5, d6, d7, bA, d8, aC, d9, Z, ea int32
	var aa, eb, ec, ab, ed, ee, ef, H, eg, eh, aD, ei, ej, ac, ek, el int32
	var em, en, eo, I, ep, eq, er, es, et, aE, ad, bB, aF, bC, eu, ev int32
	var ew, ex, ey, ez, eA, aG, eB, bD, aH, aI, aJ, eC, bE, eD, eE, A int32
	var eF, bF, eG, eH, bG, aK, eI, bH, eJ, eK, bI, bJ, bK, eL, eM, eN int32
	var eO, eP, eQ, J, eR, eS, eT, bL, eU, ae, eV, aL, eW, eX, eY, eZ int32
	var e0, aM, e1, e2, e3, aN, bM, aO, e4, e5, e6, e7, e8, e9, fa, af int32
	var fb, fc, K, ag, aP, fd, bN, bO, fe, ff, L, fg, ah, fh, aQ, aR int32
	var fi, bP, fj, fk, t, fl, fm, fn, fo, fp, aS, fq, aT, aU, aV, fr int32
	var fs, ft, fu, fv, fw, aW, fx, fy, fz, bQ, fA, bR, N, fB, fC, fD int32
	var bS, fE, ai, bT, bU, bV, aX, aY, aZ, fF, bW, bX, bY, fG, fH, a0 int32
	var fI, fJ, fK, i, j, k, l, n, o, p, fL, fM, fN, fO, fP, fQ int32
	var B, fR, fS, fT int32
	_ = fC
	q = 0
	bZ = m.G1
	if bZ == 2 {
		goto r
	}
	r = q
	aj = q
	a1 = q
	ak = q
	al = q
	v = q
s:
	ca = m.G1
	if ca == 2 {
		goto t
	}
	g = q
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	d = a1
w:
	cj = m.G1
	a3 = 0
	if base.B2i32(cj == a3)|base.B2i32(g == a3) != 0 {
		goto x
	}
	f = ak
y:
	c4 = m.G1
	if c4 == 0 {
		goto z
	}
	U = aj
	c = al
A:
	do = m.G1
	if do == 0 {
		goto B
	}
	V = U
C:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	dw = m.G1
	if dw != 0 {
		goto F
	}
	G = base.B2i32(c == 2)
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	bq = G
	h = v
I:
	aA = r
	e = bq
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	aC = aA
L:
	d9 = m.G1
	if d9 != 0 {
		goto M
	}
	Z = base.B2i32(aC&-3 == 0)
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	aa = Z
P:
	eb = m.G1
	if eb == 0 {
		goto Q
	}
	ab = aa
R:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	H = ab
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	aD = H
V:
	ei = m.G1
	if ei == 0 {
		goto W
	}
X:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto Y
	}
	ae = aD
Z:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
	bR = ae
ab:
	N = bR
g:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(g == 6) != 0 {
		goto ac
	}
ad:
	bS = N
ae:
	fE = m.G1
	if fE == 0 {
		goto af
	}
	bU = bS
	bV = e
ag:
	aX = bU
	aY = bV
	aZ = h
h:
	fF = m.G1
	if fF == 0 {
		goto ah
	}
	bW = aX
	bX = aY
	bY = aZ
ai:
	fG = m.G1
	if fG == 0 {
		goto aj
	}
	a0 = d
ak:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	fK = m.G1
	if fK == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	r = b4
	aj = b9
	a1 = b5
	ak = b8
	al = b6
	v = b7
	goto s
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = p
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 24
	m.StepsLeft = b
	return 0
t:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	g = cg
	goto u
v:
	ci = m.G0
	a2 = ci - 16
	m.G0 = a2
	d = a2
	goto w
x:
	w = 0
	ck = m.G1
	if ck == 2 {
		goto ao
	}
	a4 = w
	a5 = w
	a6 = w
	am = w
	O = w
ap:
	cu = m.G1
	if cu == 2 {
		goto aq
	}
	P = w
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	D = a4
	Q = a5
	R = a6
at:
	cF = m.G1
	if Q != 0 {
		goto au
	}
	a8 = 1
av:
	if a8 != 0 {
		goto aw
	}
	S = D
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	T = Q
az:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(P == 1) != 0 {
		goto aA
	}
	E = S
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	ao = T
	ap = O
aD:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(P == 2) != 0 {
		goto aE
	}
	be = am
aF:
	cS = m.G1
	if cS == 0 {
		goto aG
	}
aH:
	bf = E
aI:
	cT = m.G1
	if cT == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c3 = m.G1
	if c3 == 1 {
		i = r
		j = aj
		k = d
		l = ak
		n = al
		o = v
		p = 0
		goto a
	}
	f = bg
	goto y
ao:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(C)))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a4 = cp
	a5 = ct
	a6 = cq
	am = cs
	O = cr
	goto ap
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = at
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aq
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = am
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 20
	bg = 0
	goto i
aq:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	P = cA
	goto ar
as:
	cC = m.G0
	a7 = cC - 16
	m.G0 = a7
	cD = *(*int32)(unsafe.Add(a, _consts[120]))
	m.StepsLeft = b - 1
	cE = Fn5755(m, 24)
	a = m.M
	b = m.StepsLeft
	D = cD
	Q = base.B2i32(cE == 0)
	R = a7
	goto at
au:
	a8 = cF
	goto av
aw:
	cG = m.G1
	a9 = 0
	if base.B2i32(cG == a9)|base.B2i32(P == a9) != 0 {
		goto aK
	}
	an = D
aL:
	cJ = m.G1
	if cJ == 0 {
		bf = an
		goto aI
	}
	S = an
	goto ax
aK:
	m.StepsLeft = b - 1
	cH = Fn5602(m, D, 8199, 24)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aq = D
		ar = Q
		as = O
		at = 0
		goto b
	}
	an = cH
	goto aL
ay:
	m.StepsLeft = b - 1
	ba = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ba
	T = ba
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn5601(m, T, S, 7, 24)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cN = m.G1
	if cN == bb {
		aq = S
		ar = T
		as = O
		at = bb
		goto b
	}
	E = cM
	goto aB
aC:
	bc = E + 20
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = E + 12
	*(*int64)(unsafe.Add(a, uint32(bd))) = 0
	ao = bc
	ap = bd
	goto aD
aE:
	m.StepsLeft = b - 1
	cQ = Fn5699(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aq = E
		ar = ao
		as = ap
		at = 2
		goto b
	}
	be = cQ
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = be
	goto aH
aJ:
	m.G0 = R + 16
	bg = bf
	goto i
z:
	c5 = m.G0
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c5-16)+12)) = x
	c6 = *(*int32)(unsafe.Add(a, uint32(x+8)))
	s = c6
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c7 != 0 {
		goto aN
	}
aO:
	c9 = *(*int32)(unsafe.Add(a, uint32(s+16)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	if da&2147418113 == 1717960705 {
		goto aP
	}
	bh = s + 28
	db = *(*int32)(unsafe.Add(a, uint32(x)))
	dc = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if uint32(bh) < uint32(db+dc<<2) {
		s = bh
		goto aM
	}
c:
	bl = x + 68
aQ:
	bm = 2
	aw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if aw == 0 {
		ax = bm
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dl&126976 != 8192 {
		ax = bm
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	ax = dm
j:
	dn = *(*int32)(unsafe.Add(a, _consts[69]))
	U = dn
	c = ax
	goto A
k:
	bl = y - 8
	goto aQ
d:
	dh = *(*int32)(unsafe.Add(a, uint32(x - -64)))
	if dh == y {
		goto c
	}
	di = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = 5
	if di&bk != bk {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y+4)))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj)+1)))
	if dk&1 == 0 {
		goto k
	}
	goto c
aP:
	dg = *(*int32)(unsafe.Add(a, uint32(s+8)))
	bj = *(*int32)(unsafe.Add(a, uint32(dg+4)))
	if bj == 0 {
		goto c
	}
	y = bj
	goto d
aR:
	au = *(*int32)(unsafe.Add(a, uint32(s+16)))
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if dd&2 != 0 {
		y = au
		goto d
	}
	bi = au
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(bi-4)))
	av = de & -4
	df = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if df&2 == 0 {
		bi = av
		goto aS
	}
	y = av
	goto d
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if c8 != 0 {
		goto aR
	}
	goto aO
B:
	if U == 0 {
		goto aT
	}
aU:
	dt = *(*int32)(unsafe.Add(a, _consts[121]))
	V = dt
	goto C
aT:
	dp = m.G0
	ay = 16
	az = dp - ay
	m.G0 = az
	m.StepsLeft = b - 1
	bn = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	dr = *(*int32)(unsafe.Add(a, uint32(bo+ay)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+32)))
	m.G0 = az + ay
	if base.B2i32(ds == dq) == 0 {
		bW = r
		bX = U
		bY = v
		goto ai
	}
	goto aU
D:
	m.StepsLeft = b - 1
	Fn9992(m, V, 4939, f)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dv = m.G1
	if dv == bp {
		i = r
		j = V
		k = d
		l = f
		n = c
		o = v
		p = bp
		goto a
	}
	goto E
F:
	G = V
	goto G
H:
	if G != 0 {
		aX = r
		aY = G
		aZ = v
		goto h
	}
	if c != 2 {
		goto aV
	}
	W = -1
aW:
	dz = 36
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(dz)
	if W <= 0 {
		aX = r
		aY = G
		aZ = W
		goto h
	}
	bq = 1
	h = W
	goto I
aV:
	dy = *(*int32)(unsafe.Add(a, uint32(c+28)))
	W = dy
	goto aW
K:
	dB = m.G1
	if dB == 2 {
		goto aX
	}
	z = e
aY:
	dI = m.G1
	if dI == 2 {
		goto aZ
	}
	br = 0
a0:
	dP = m.G1
	if dP == 0 {
		goto a1
	}
	aB = z
a2:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(br == bx) != 0 {
		goto a3
	}
a4:
	dX = m.G1
	if dX == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d8 = m.G1
	if d8 == 1 {
		i = aA
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 2
		goto a
	}
	aC = bA
	goto L
aX:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	z = dH
	goto aY
a6:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = by
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bz
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = aB
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bz
	bA = 0
	goto l
aZ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	br = dO
	goto a0
a1:
	X = 2
	if c == X {
		Y = X
		goto e
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dQ == 0 {
		goto a7
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if bs <= z {
		Y = X
		goto e
	}
	if z < 0 {
		goto a8
	}
	bu = z
a9:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dR&32 != 0 {
		goto ba
	}
	bv = c + 36
bb:
	dT = *(*int32)(unsafe.Add(a, uint32(bv+bu<<2)))
	if dT != -1 {
		goto bc
	}
	bw = 0
bd:
	Y = bw
e:
	bA = Y
	goto l
a7:
	dU = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dU
	goto a2
a8:
	bt = z + bs
	if bt <= 0 {
		Y = X
		goto e
	}
	bu = bt
	goto a9
ba:
	dS = *(*int32)(unsafe.Add(a, uint32(c+44)))
	bv = dS
	goto bb
bc:
	bw = 6
	goto bd
a3:
	by = 0
	m.StepsLeft = b - 1
	Fn5036(m, aB, 25299985, by)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a6
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Z = aC
	goto N
O:
	if Z != 0 {
		bS = Z
		goto ae
	}
	aa = base.B2i32(9 < e)
	goto P
Q:
	if aa != 0 {
		aD = aa
		goto V
	}
	ec = e + 48
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ec)
	ab = d + 14
	goto R
S:
	m.StepsLeft = b - 1
	ee = Fn9946(m, ab, 2)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = ab
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 3
		goto a
	}
	H = ee
	goto T
U:
	if H&1 != 0 {
		N = H<<8 | 14
		goto g
	}
	m.StepsLeft = b - 1
	eh = Fn9954(m, H)
	a = m.M
	b = m.StepsLeft
	N = eh
	goto g
W:
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	goto X
Y:
	ac = 0
	ek = m.G1
	if ek == 2 {
		goto be
	}
	aE = 25294786
	ad = d
	bB = ac
	aF = ac
	bC = ac
bf:
	eu = m.G1
	if eu == 2 {
		goto bg
	}
	aG = ac
bh:
	eB = m.G1
	if eB == 0 {
		goto bi
	}
	aI = bB
	aJ = bC
bj:
	eC = m.G1
	bE = 0
	if base.B2i32(eC == bE)|base.B2i32(aG == bE) != 0 {
		goto bk
	}
	A = aI
bl:
	eF = m.G1
	if eF == 0 {
		goto bm
	}
	aK = aF
bn:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(aG == 1) != 0 {
		goto bo
	}
bp:
	eK = m.G1
	if eK == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eU = m.G1
	if eU == 1 {
		i = aD
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 4
		goto a
	}
	ae = bL
	goto Z
be:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 20
	eo = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+8))
	er = *(*int32)(unsafe.Add(a, uint32(I)+12))
	es = *(*int32)(unsafe.Add(a, uint32(I)+16))
	et = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aE = ep
	ad = et
	bB = eq
	aF = er
	bC = es
	goto bf
n:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bK
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aE
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aJ
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 20
	bL = 0
	goto m
bg:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aG = eA
	goto bh
bi:
	bD = m.G0
	aH = bD - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = ad
	aI = bD
	aJ = aH
	goto bj
bk:
	m.StepsLeft = b - 1
	eD = Fn9511(m, 120)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		bI = aI
		bJ = aF
		bK = 0
		goto n
	}
	A = eD
	goto bl
bm:
	bF = A + 16
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if eG&32 != 0 {
		goto br
	}
	bG = bF
bs:
	aK = bG
	goto bn
br:
	eH = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = eH
	goto bs
bo:
	m.StepsLeft = b - 1
	Fn9362(m, A, aK, aE, ad)
	a = m.M
	b = m.StepsLeft
	bH = 1
	eJ = m.G1
	if eJ == bH {
		bI = A
		bJ = aK
		bK = bH
		goto n
	}
	goto bp
bq:
	m.G0 = aJ + 16
	bL = A
	goto m
aa:
	aL = 0
	eW = m.G1
	if eW == 2 {
		goto bt
	}
	aN = ae
	bM = aL
	aO = aL
bu:
	e4 = m.G1
	if e4 == 2 {
		goto bv
	}
	af = aL
bw:
	fb = m.G1
	if fb == 0 {
		goto bx
	}
	ag = aN
	aP = bM
by:
	fd = m.G1
	bN = 0
	if base.B2i32(fd == bN)|base.B2i32(af == bN) != 0 {
		goto bz
	}
	L = ag
bA:
	fg = m.G1
	if fg != 0 {
		goto bB
	}
	ah = base.B2i32(L&1 == 0)
bC:
	fh = m.G1
	if fh == 0 {
		goto bD
	}
	aR = L
bE:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(af == 1) != 0 {
		goto bF
	}
bG:
	fk = m.G1
	if fk == 0 {
		goto bH
	}
	t = aR
bI:
	fl = m.G1
	if fl == 0 {
		goto bJ
	}
bK:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(af == 2) != 0 {
		goto bL
	}
bM:
	fp = m.G1
	if fp == 0 {
		goto bN
	}
	aS = t
o:
	fq = m.G1
	if fq == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fA = m.G1
	if fA == 1 {
		i = ae
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 5
		goto a
	}
	bR = bQ
	goto ab
bt:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 12
	e0 = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	aN = e1
	bM = e3
	aO = e2
	goto bu
f:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = aV
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aU
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	bQ = 0
	goto p
bv:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 4
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	af = fa
	goto bw
bx:
	fc = m.G0
	K = fc - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 0
	ag = K + 8 | 1
	aP = K
	goto by
bz:
	bO = 1
	m.StepsLeft = b - 1
	fe = Fn9451(m, 28472744, ag, bO)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == bO {
		aT = ag
		aU = aO
		aV = 0
		goto f
	}
	L = fe
	goto bA
bB:
	ah = aO
	goto bC
bD:
	if ah != 0 {
		t = L
		goto bI
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(L&-2)))
	if aQ&255 == 14 {
		aS = aQ
		goto o
	}
	aR = aQ
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fj = m.G1
	if fj == bP {
		aT = aR
		aU = ah
		aV = bP
		goto f
	}
	goto bG
bH:
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	if t == 0 {
		goto q
	}
	if t&2 != 0 {
		goto q
	}
	fm = *(*int32)(unsafe.Add(a, uint32(t)))
	if fm&31 == 20 {
		aS = t
		goto o
	}
q:
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5066(m, 25236760, 0)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		aT = t
		aU = ah
		aV = 2
		goto f
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	m.G0 = aP + 16
	bQ = aS
	goto p
ac:
	m.StepsLeft = b - 1
	fC = Fn3984(m, f, N)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		i = N
		j = e
		k = d
		l = f
		n = c
		o = h
		p = 6
		goto a
	}
	goto ad
af:
	ai = e + 1
	bT = base.B2i32(ai <= h)
	if ai <= h {
		aA = bT
		e = ai
		goto J
	}
	bU = bT
	bV = ai
	goto ag
ah:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
aj:
	fH = *(*int32)(unsafe.Add(a, _consts[122]))
	a0 = fH
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5036(m, a0, 25193033, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		i = bW
		j = bX
		k = a0
		l = f
		n = c
		o = bY
		p = 7
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bs, bt, bu, bv, bw, p, bx, by, bz, bA, bB, bC, d, c, q int32
	var az, aA, aB, bD, bE, bF, bG, bH, bI, bJ, g, bK, bL, aC, aD, aE int32
	var C, aF, e, D, bM, af, x, E, bN, aG, r, F, G, H, aH, bO int32
	var aI, aJ, y, aK, aL, aM, bP, aN, aO, aP, ag, aQ, bQ, aR, aS, aT int32
	var aU, bR, h, I, J, bS, bT, K, bU, aV, bV, bW, ah, bX, L, ai int32
	var bY, bZ, aW, b0, aX, N, O, aj, b1, b2, b3, ak, b4, s, al, P int32
	var b5, am, b6, b7, b8, b9, ca, Q, cb, cc, cd, ce, i, z, aY, aZ int32
	var cf, cg, ch, ci, cj, ck, cl, R, cm, cn, a0, an, t, co, a1, a2 int32
	var a3, ao, ap, cp, a4, cq, S, cr, a5, cs, ct, cu, T, U, cv, cw int32
	var a6, cx, aq, cy, cz, cA, cB, ar, as, at, au, cC, cD, cE, cF, cG int32
	var cH, V, cI, cJ, cK, cL, cM, W, cN, cO, cP, av, cQ, f, aw, X int32
	var cR, a7, cS, Y, A, Z, cT, u, aa, ab, ac, a8, cU, a9, ba, B int32
	var bb, bc, bd, cV, be, bf, bg, ax, bh, cW, bi, bj, bk, bl, cX, j int32
	var bm, bn, cY, ay, cZ, c0, c1, bo, ad, c2, c3, c4, bp, ae, c5, k int32
	var l, n, o, c6, c7, c8, c9, da, db, v, dc, dd, de int32
	var bq, br int64
	w = 0
	bs = m.G1
	if bs == 2 {
		goto n
	}
	d = l0
	c = l1
	q = l2
	az = w
	aA = w
	aB = w
o:
	bD = m.G1
	if bD == 2 {
		goto p
	}
	g = w
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	C = az
	aF = w
	e = aA
	D = aB
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	x = C
	E = D
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	I = x
	J = E
w:
	bS = m.G1
	if bS == 0 {
		goto x
	}
	K = I
y:
	bU = m.G1
	aV = 0
	if base.B2i32(bU == aV)|base.B2i32(g == aV) != 0 {
		goto z
	}
	ah = d
A:
	bX = m.G1
	if bX == 0 {
		ae = ah
		goto e
	}
	L = ah
	ai = K
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	aX = ai
D:
	N = L
	O = aX
	aj = J
E:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	ak = N
G:
	b4 = m.G1
	if b4 == 0 {
		ae = ak
		goto e
	}
	s = ak
	al = O
	P = aj
H:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	cM = m.G1
	if cM != 0 {
		goto K
	}
	W = e + 7
L:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
	av = s
N:
	cQ = m.G1
	if cQ == 0 {
		ae = av
		goto e
	}
	f = av
	aw = W
	X = P
O:
	cR = m.G1
	if cR == 0 {
		goto P
	}
	A = aw
	Z = X
Q:
	cT = m.G1
	if cT == 0 {
		goto R
	}
	ay = A
S:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 5) != 0 {
		goto T
	}
	bo = ay
U:
	ad = bo
h:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	bp = f
W:
	ae = bp
e:
	c5 = m.G1
	if c5 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(p)+20))
	d = bx
	c = by
	q = bz
	az = bA
	aA = bC
	aB = bB
	goto o
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = e
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return 0
p:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	g = bJ
	goto q
r:
	bL = m.G0
	aC = bL - 16
	m.G0 = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = aD & 31
	C = aE
	aF = aE - 1
	e = aC
	D = aD
	goto s
t:
	switch aF {
	case 0:
	case 1, 2:
		s = d
		al = C
		P = D
		goto H
	default:
		f = d
		aw = C
		X = D
		goto O
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	x = af
	E = af & 67108864
	goto u
v:
	if E != 0 {
		N = d
		O = x
		aj = E
		goto E
	}
	aG = e + 8
	r = 0
	if 174 < uint32(c) {
		goto Y
	}
	F = c
Z:
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	H = G + x&524287*20
	aH = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if aH == 0 {
		goto i
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(H+16))))
	if uint32(bO) < 10 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, _consts[124]))
	aJ = aI + aH<<4 - 16
	if aJ == 0 {
		h = r
		goto b
	}
	y = aJ
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if F != aK {
		goto ab
	}
	bP = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aU = G + bP&524287*20
ac:
	bR = base.I32_div_s(aU-G, int32(20))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bR | x&2146959360
	h = 1
b:
	I = base.B2i32(h == 0)
	J = aG
	goto w
Y:
	F = int32(uint32(c) >> 4)
	goto Z
i:
	aP = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if aP == 524287 {
		h = r
		goto b
	}
	ag = H
	aQ = aP
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if bQ == F {
		aU = ag
		goto ac
	}
	aR = 524287
	aS = G + aQ&aR*20
	aT = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	if aT != aR {
		ag = aS
		aQ = aT
		goto ad
	}
	h = r
	goto b
ae:
	h = r
	goto b
j:
	aO = aI + aN<<4 - 16
	if aO != 0 {
		y = aO
		goto aa
	}
	goto ae
ab:
	if uint32(F) < uint32(aK) {
		goto af
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if aM != 0 {
		aN = aM
		goto j
	}
	h = r
	goto b
af:
	aL = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if aL == 0 {
		h = r
		goto b
	}
	aN = aL
	goto j
x:
	if I != 0 {
		L = d
		ai = I
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = bT
	goto y
z:
	m.StepsLeft = b - 1
	bV = Fn10660(m, d, K, c, q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		k = d
		l = K
		n = J
		o = 0
		goto a
	}
	ah = bV
	goto A
C:
	m.StepsLeft = b - 1
	bZ = Fn9303(m, L, c)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b0 = m.G1
	if b0 == aW {
		k = L
		l = ai
		n = J
		o = aW
		goto a
	}
	aX = bZ
	goto D
F:
	m.StepsLeft = b - 1
	b2 = Fn10660(m, N, O, c, q)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = N
		l = O
		n = aj
		o = 2
		goto a
	}
	ak = b2
	goto G
I:
	am = 0
	b6 = m.G1
	if b6 == 2 {
		goto ag
	}
	i = s
	z = c
	aY = am
	aZ = am
ah:
	cf = m.G1
	if cf == 2 {
		goto ai
	}
	R = am
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
	an = aY
	t = aZ
	br = 0
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	ap = an
an:
	cp = m.G1
	a4 = 0
	if base.B2i32(cp == a4)|base.B2i32(R == a4) != 0 {
		goto ao
	}
ap:
	S = ap
f:
	cr = m.G1
	if cr == 0 {
		goto aq
	}
	a5 = S
ar:
	cs = m.G1
	if cs == 0 {
		goto as
	}
	T = z
	U = a5
at:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(R == 1) != 0 {
		goto au
	}
	aq = i
av:
	cy = m.G1
	if cy == 0 {
		goto aw
	}
ax:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(R == 2) != 0 {
		goto ay
	}
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
k:
	cL = m.G1
	if cL == 1 {
		k = s
		l = al
		n = P
		o = 3
		goto a
	}
	goto J
ag:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	i = cb
	z = ce
	aY = cc
	aZ = cd
	goto ah
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = au
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ar
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	goto k
ai:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	R = cl
	goto aj
ak:
	cn = m.G0
	a0 = cn - 16
	m.G0 = a0
	bq = *(*int64)(unsafe.Add(a, uint32(i+80)))
	an = base.B2i32(bq != 0)
	t = a0
	br = bq
	goto al
am:
	if an == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	a3 = Fn4361(m, br)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		S = a3
		goto f
	}
aC:
	m.StepsLeft = b - 1
	ao = Fn9964(m, z)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		a5 = ao
		goto ar
	}
	ap = ao
	goto an
aB:
	a1 = *(*int32)(unsafe.Add(a, _consts[69]))
	if a1 != 0 {
		S = a1
		goto f
	}
	m.StepsLeft = b - 1
	a2 = Fn8329(m)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		S = a2
		goto f
	}
	goto aC
ao:
	m.StepsLeft = b - 1
	Fn4363(m, i)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ar = i
		as = z
		at = ap
		au = 0
		goto g
	}
	goto ap
aq:
	m.G0 = t + 16
	goto k
as:
	ct = *(*int32)(unsafe.Add(a, _consts[122]))
	m.StepsLeft = b - 1
	cu = Fn9933(m, z)
	a = m.M
	b = m.StepsLeft
	T = cu
	U = ct
	goto at
au:
	m.StepsLeft = b - 1
	cw = Fn10557(m, i)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cx = m.G1
	if cx == a6 {
		ar = i
		as = T
		at = U
		au = a6
		goto g
	}
	aq = cw
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5036(m, U, 25366497, t)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		ar = aq
		as = T
		at = U
		au = 2
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	W = al
	goto L
M:
	m.StepsLeft = b - 1
	cO = Fn10663(m, s, c, q, W)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		k = s
		l = W
		n = P
		o = 4
		goto a
	}
	av = cO
	goto N
P:
	if f == 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	if aw != 26 {
		goto d
	}
	if X&127002 == 53274 {
		goto d
	}
	if X&131072 != 0 {
		goto aD
	}
	a7 = 1610612736
aE:
	Y = a7
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Y
	A = Y
	Z = Y & 67108864
	goto Q
d:
	cS = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Y = cS
	goto aF
aD:
	a7 = 1879048193
	goto aE
R:
	if Z != 0 {
		ad = A
		goto h
	}
	u = 0
	if 174 < uint32(c) {
		goto aG
	}
	aa = c
aH:
	ab = *(*int32)(unsafe.Add(a, _consts[123]))
	ac = ab + A&524287*20
	a8 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if a8 == 0 {
		goto l
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(ac+16))))
	if uint32(cU) < 10 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[124]))
	ba = a9 + a8<<4 - 16
	if ba == 0 {
		j = u
		goto c
	}
	B = ba
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa != bb {
		goto aJ
	}
	cV = *(*int32)(unsafe.Add(a, uint32(B+4)))
	bl = ab + cV&524287*20
aK:
	cX = base.I32_div_s(bl-ab, int32(20))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = cX | A&2146959360
	j = 1
c:
	bm = 0
	bn = base.B2i32(j == bm)
	if bn == bm {
		goto aL
	}
	ay = bn
	goto S
aG:
	aa = int32(uint32(c) >> 4)
	goto aH
l:
	bg = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if bg == 524287 {
		j = u
		goto c
	}
	ax = ac
	bh = bg
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if cW == aa {
		bl = ax
		goto aK
	}
	bi = 524287
	bj = ab + bh&bi*20
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	if bk != bi {
		ax = bj
		bh = bk
		goto aM
	}
	j = u
	goto c
aN:
	j = u
	goto c
m:
	bf = a9 + be<<4 - 16
	if bf != 0 {
		B = bf
		goto aI
	}
	goto aN
aJ:
	if uint32(aa) < uint32(bb) {
		goto aO
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if bd != 0 {
		be = bd
		goto m
	}
	j = u
	goto c
aO:
	bc = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if bc == 0 {
		j = u
		goto c
	}
	be = bc
	goto m
aL:
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = cY
	goto h
T:
	m.StepsLeft = b - 1
	c0 = Fn9303(m, f, c)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = f
		l = ay
		n = Z
		o = 5
		goto a
	}
	bo = c0
	goto U
V:
	m.StepsLeft = b - 1
	c3 = Fn10664(m, f, ad, c, q)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		k = f
		l = ad
		n = Z
		o = 6
		goto a
	}
	bp = c3
	goto W
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return ae
}
func Fn11049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var T, U, d, V, W, ar, as, at, au, bt, bu, bv, bw, bx, by, bz int32
	var j, bA, bB, X, x, bC, bD, av, aw, ax, y, D, e, E, bE, F int32
	var bF, bG, Y, ay, bH, G, Z, bI, az, aA, bJ, bK, H, I, bL, bM int32
	var aB, aC, aa, k, bN, bO, aD, bP, g, bQ, bR, z, aE, bS, bT, ab int32
	var bU, ac, J, bV, aF, bW, aG, bX, ad, bY, aH, l, A, bZ, aI, b0 int32
	var b1, K, b2, aJ, b3, b4, h, n, aK, ae, L, b5, b6, b7, aL, B int32
	var u, C, b8, b9, ca, N, cb, cc, cd, ce, cf, O, cg, ch, ci, cj int32
	var v, aM, aN, aO, ck, cl, cm, cn, co, cp, cq, af, cr, cs, w, aP int32
	var aQ, aR, ct, aS, aT, cu, cv, cw, ag, c, ah, P, cx, aU, cy, cz int32
	var ai, cA, aV, aW, cB, aj, ak, cC, aX, cD, cE, cF, cG, cH, aY, aZ int32
	var a0, cI, cJ, cK, cL, cM, cN, Q, cO, cP, cQ, a1, cR, al, cS, a2 int32
	var am, an, ao, cT, cU, R, cV, cW, cX, cY, cZ, c0, c1, c2, ap, c3 int32
	var c4, c5, c6, c7, c8, c9, da, a3, db, dc, dd, de, df, dg, dh, a4 int32
	var di, dj, dk, dl, dm, dn, do, a5, a6, a7, a8, dp, a9, dq, dr, ds int32
	var dt, du, ba, dv, dw, aq, S, dx, dy, dz, dA, dB, dC, dD, bb, dE int32
	var dF, bc, dG, bd, dH, dI, dJ, dK, dL, dM, dN, dO, be, dP, dQ, dR int32
	var dS, dT, o, p, q, r, s, dU, dV, dW, dX, dY, dZ, i, d0, d1 int32
	var d2 int32
	var d3 int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto h
	}
	T = l0
	U = l1
	d = l2
	V = l3
	W = l4
	ar = t
	as = t
	at = t
	au = t
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	j = t
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	ax = t
	y = ar
	D = as
	e = at
	E = au
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	G = T
	Z = D
o:
	bI = m.G1
	az = 0
	if base.B2i32(bI == az)|base.B2i32(j == az) != 0 {
		goto p
	}
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	H = G
	I = Z
s:
	bL = m.G1
	if bL == 0 {
		goto t
	}
	aa = I
	k = E
u:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	g = aa
w:
	bQ = m.G1
	bR = m.G1
	if bR != 0 {
		goto x
	}
	z = base.B2i32(g == 0)
y:
	if z != 0 {
		goto z
	}
	aE = 1
A:
	if aE != 0 {
		goto B
	}
	a2 = z
	am = d
	an = g
	ao = k
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	R = a2
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(j == 5) != 0 {
		goto F
	}
G:
	do = m.G1
	if do == 0 {
		goto H
	}
	a5 = R
	a6 = am
	a7 = an
	a8 = ao
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 6) != 0 {
		goto J
	}
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 36
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+24))
	br = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+32))
	T = bk
	U = bl
	d = bm
	V = bn
	W = bo
	ar = bs
	as = bp
	at = bq
	au = br
	goto i
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = s
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 36
	m.StepsLeft = b
	return 0
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	j = bz
	goto k
l:
	bB = m.G0
	X = bB - 16
	m.G0 = X
	x = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(X))) = x
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	bD = *(*int32)(unsafe.Add(a, uint32(x+4)))
	av = bC + bD<<2
	aw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	ax = base.B2i32(uint32(av) <= uint32(aw))
	y = x
	D = aw
	e = X
	E = av
	goto m
n:
	if ax == 0 {
		goto M
	}
	ay = D
N:
	bH = *(*int32)(unsafe.Add(a, _consts[112]))
	G = bH
	Z = ay
	goto o
M:
	F = D
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F+16)))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG&128 == 0 {
		H = T
		I = F
		goto s
	}
	Y = F + 28
	if uint32(Y) < uint32(E) {
		F = Y
		goto O
	}
	ay = Y
	goto N
p:
	aA = 0
	m.StepsLeft = b - 1
	Fn5036(m, G, 25293776, aA)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		o = G
		p = d
		q = Z
		r = E
		s = aA
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	d3 = *(*int64)(unsafe.Add(a, uint32(I+12)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = d3
	bM = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(bM)
	aB = I + 8
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	aa = aB
	k = aC
	goto u
v:
	m.StepsLeft = b - 1
	bO = Fn11050(m, U, V, W, e)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bP = m.G1
	if bP == aD {
		o = H
		p = d
		q = aa
		r = k
		s = aD
		goto b
	}
	g = bO
	goto w
x:
	z = H
	goto y
z:
	aE = bQ
	goto A
B:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	ae = z
	L = k
Q:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 2) != 0 {
		goto R
	}
	aL = d
S:
	B = ae
	u = aL
	C = L
e:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
U:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 4) != 0 {
		goto V
	}
	al = g
W:
	cS = m.G1
	if cS == 0 {
		goto X
	}
	a2 = B
	am = u
	an = al
	ao = C
	goto C
P:
	if d != 0 {
		B = z
		u = d
		C = k
		goto e
	}
	bT = base.B2i32(k == 0)
	if k == 0 {
		B = bT
		u = d
		C = k
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if bU&2 == 0 {
		goto Y
	}
	aH = ab
Z:
	l = 0
	A = *(*int32)(unsafe.Add(a, uint32(aH-8)))
	if A == l {
		h = l
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(A)))
	switch int32(uint32(bZ)>>12)&31 - 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
		h = l
	case 5:
		goto ac
	}
a:
	n = h
c:
	aK = base.B2i32(n == 0)
	if n == 0 {
		a5 = aK
		a6 = d
		a7 = g
		a8 = n
		goto I
	}
	ae = aK
	L = n
	goto Q
Y:
	ac = ab
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(ac-8)))
	if J == 0 {
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	switch int32(uint32(bV)>>12)&31 - 1 {
	case 0:
		h = J
		goto a
	default:
	case 5:
		goto ae
	}
d:
	bX = *(*int32)(unsafe.Add(a, uint32(ac-4)))
	ad = bX & -4
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if bY&2 == 0 {
		ac = ad
		goto ad
	}
	aH = ad
	goto Z
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(J+8)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bW&15 != 0 {
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if aG != 0 {
		h = aG
		goto a
	}
	goto d
ab:
	K = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if K == 0 {
		h = l
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	switch int32(uint32(b2)>>12)&31 - 1 {
	case 0:
		goto af
	default:
		h = l
		goto a
	case 5:
		goto ag
	}
aa:
	n = A
	goto c
ac:
	aI = *(*int32)(unsafe.Add(a, uint32(A+8)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if b0&15 != 0 {
		h = l
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	n = b1
	goto c
af:
	h = K
	goto a
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(K+8)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if b3&15 != 0 {
		h = l
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	n = b4
	goto c
R:
	m.StepsLeft = b - 1
	b6 = Fn10782(m, L)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		o = ae
		p = d
		q = g
		r = L
		s = 2
		goto b
	}
	aL = b6
	goto S
T:
	m.StepsLeft = b - 1
	Fn11051(m, y, g, u, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		o = B
		p = u
		q = g
		r = C
		s = 3
		goto b
	}
	goto U
V:
	N = 0
	cb = m.G1
	if cb == 2 {
		goto ah
	}
	v = y
	aM = N
	aN = N
	aO = N
ai:
	ck = m.G1
	if ck == 2 {
		goto aj
	}
	af = N
ak:
	cr = m.G1
	if cr == 0 {
		goto al
	}
	c = aM
	ah = aN
	P = aO
am:
	cx = m.G1
	aU = 0
	if base.B2i32(cx == aU)|base.B2i32(af == aU) != 0 {
		goto an
	}
	ai = ah
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	aj = v
	ak = ai
aq:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(af == 1) != 0 {
		goto ar
	}
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cR = m.G1
	if cR == 1 {
		o = B
		p = u
		q = g
		r = C
		s = 4
		goto b
	}
	al = a1
	goto W
ah:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 16
	cf = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	v = cg
	aM = cj
	aN = ci
	aO = ch
	goto ai
g:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = a0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aY
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = P
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	a1 = 0
	goto f
aj:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	af = cq
	goto ak
al:
	cs = m.G0
	w = cs + -64
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = 10
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(w)+56)) = aP
	aQ = 12
	aR = v + aQ
	ct = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = ct
	aS = *(*int32)(unsafe.Add(a, uint32(v+28)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(aT+44)))
	cv = *(*int32)(unsafe.Add(a, uint32(aS+aQ)))
	if cu == cv {
		goto au
	}
	ag = aP
av:
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = ag
	c = w
	ah = ag
	P = aR
	goto am
au:
	cw = *(*int32)(unsafe.Add(a, uint32(aT+48)))
	ag = cw
	goto av
an:
	m.StepsLeft = b - 1
	cy = Fn5775(m, 98328)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aY = v
		aZ = ah
		a0 = 0
		goto g
	}
	ai = cy
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	aV = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(P))) = aV
	aW = c + 8
	m.StepsLeft = b - 1
	Fn12362(m, aW, 4978, 4979, c+28)
	a = m.M
	b = m.StepsLeft
	cB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aj = aW
	ak = cB
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn12363(m, aj, ak)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cD = m.G1
	if cD == aX {
		aY = aj
		aZ = ak
		a0 = aX
		goto g
	}
	goto as
at:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(P))) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+48))
	m.StepsLeft = b - 1
	Fn5703(m, cH)
	a = m.M
	b = m.StepsLeft
	m.G0 = c - -64
	a1 = cG
	goto f
X:
	m.G0 = e + 16
	m.StepsLeft = b
	return al
D:
	cU = *(*int32)(unsafe.Add(a, uint32(y+76)))
	R = cU
	goto E
F:
	cW = m.G1
	if cW == 2 {
		goto aw
	}
	ap = R
ax:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto ay
	}
	a3 = 0
az:
	if base.B2i32(c3 == 0)|base.B2i32(a3 == 0) != 0 {
		goto aA
	}
aB:
	dc = m.G1
	if dc == 0 {
		goto aC
	}
aD:
	dn = m.G1
	if dn == 1 {
		o = R
		p = am
		q = an
		r = ao
		s = 5
		goto b
	}
	goto G
aw:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	ap = c2
	goto ax
aE:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + a4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ap
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + a4
	goto aD
ay:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = da
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5234(m, ap, 6, 10)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a9 = 0
	dq = m.G1
	if dq == 2 {
		goto aF
	}
	aq = 25272373
	S = a9
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	bb = a9
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
aK:
	dG = m.G1
	bd = 0
	if base.B2i32(dG == bd)|base.B2i32(bb == bd) != 0 {
		goto aL
	}
aM:
	dI = m.G1
	if dI == 0 {
		goto aN
	}
aO:
	dS = m.G1
	if dS == 1 {
		o = a5
		p = a6
		q = a7
		r = a8
		s = 6
		goto b
	}
	goto K
aF:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 8
	du = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(ba)))
	dw = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	aq = dv
	S = dw
	goto aG
aP:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aq
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = S
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 8
	goto aO
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bb = dD
	goto aI
aJ:
	dF = m.G0
	bc = dF - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = S
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5064(m, aq, S)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		goto aP
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5067(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11384(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, a4, a5, a6, a7, a8, g, a9, ba, bb, bc, bd, be, bf, f, d int32
	var ap, aq, V, ar, p, bg, bh, bi, bj, bk, bl, bm, h, bn, as, at int32
	var bo, i, e, L, bp, au, W, bq, br, bs, bt, bu, A, bv, bw, bx int32
	var by, bz, X, Y, N, av, aw, bA, bB, bC, bD, bE, bF, bG, ax, bH int32
	var bI, Z, ay, bJ, bK, bL, aa, ab, bM, az, bN, bO, aA, bP, bQ, bR int32
	var bS, bT, bU, bV, B, bW, bX, bY, aB, bZ, c, b0, q, b1, b2, aC int32
	var aD, ac, j, k, b3, O, ad, ae, b4, aE, b5, b6, aF, b7, aG, b8 int32
	var C, P, Q, b9, aH, aI, D, l, aJ, ca, aK, R, E, cb, af, ag int32
	var cc, cd, ah, ce, aL, S, r, cf, ai, aj, cg, ch, T, ci, aM, ak int32
	var aN, aO, aP, aQ, aR, aS, cj, F, G, H, I, J, K, ck, cl, cm int32
	var aT, al, aU, aV, aW, aX, cn, aY, co, cp, cq, cr, cs, aZ, ct, cu int32
	var am, a0, cv, cw, cx, cy, cz, cA, cB, a1, cC, cD, U, cE, an, ao int32
	var cF, a2, cG, cH, cI, cJ, cK, cL, cM, cN, a3, cO, cP, cQ, cR, cS int32
	var s, t, u, v, w, x, y, z, cT, cU, cV, cW, cX, cY, n, cZ int32
	var c0, c1 int32
	o = 0
	a4 = m.G1
	if a4 == 2 {
		goto g
	}
	f = l0
	d = l1
	ap = o
	aq = o
	V = o
	ar = o
	p = o
h:
	bg = m.G1
	if bg == 2 {
		goto i
	}
	h = o
j:
	bn = m.G1
	if bn == 0 {
		goto k
	}
	i = ap
	e = aq
	L = ar
l:
	bp = m.G1
	au = 0
	if base.B2i32(bp == au)|base.B2i32(h == au) != 0 {
		goto m
	}
	c = V
n:
	b0 = m.G1
	if b0 != 0 {
		goto o
	}
	q = base.B2i32(c == 0)
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	ac = i
	j = q
	k = p
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	ae = ac
t:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
v:
	b6 = m.G1
	if b6 == 0 {
		goto w
	}
	aF = ae
x:
	b7 = m.G1
	if b7 == 0 {
		goto y
	}
	P = f
	Q = aF
z:
	b9 = m.G1
	if b9 == 0 {
		goto A
	}
	aH = Q
B:
	aI = P
	D = d
	l = aH
	aJ = e
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto D
	}
	R = aI
	E = aJ
E:
	cb = m.G1
	if cb == 0 {
		goto F
	}
	ag = R
G:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(h == 2) != 0 {
		goto H
	}
I:
	ah = ag
c:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	S = ah
	r = E
K:
	cf = m.G1
	if cf == 0 {
		goto L
	}
	aj = S
M:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 3) != 0 {
		goto N
	}
O:
	T = aj
d:
	ci = m.G1
	if ci == 0 {
		goto P
	}
	aN = D
	aO = l
Q:
	aP = T
	aQ = aN
	aR = aO
	aS = r
R:
	cj = m.G1
	if cj == 0 {
		goto S
	}
	F = aP
	G = aQ
	H = aR
	I = aS
	J = j
	K = k
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	cm = m.G1
	if cm == 0 {
		goto V
	}
	aT = F
	al = G
	aU = H
	aV = I
	aW = J
	aX = K
W:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 5) != 0 {
		goto X
	}
Y:
	cS = m.G1
	if cS == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+20))
	be = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = a9
	d = bf
	ap = ba
	aq = bb
	V = bc
	ar = bd
	p = be
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = z
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = y
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 28
	m.StepsLeft = b
	return 0
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	h = bm
	goto j
k:
	as = 12
	at = d * as
	bo = *(*int32)(unsafe.Add(a, _consts[125]))
	i = bo
	e = at
	L = at + as
	goto l
m:
	W = 0
	bq = m.G1
	if bq == 2 {
		goto aa
	}
	X = i
	Y = L
	N = 27872072
	av = W
	aw = W
ab:
	bA = m.G1
	if bA == 2 {
		goto ac
	}
	ax = W
ad:
	bH = m.G1
	if bH == 0 {
		goto ae
	}
	aa = av
	ab = aw
af:
	bM = m.G1
	az = 0
	if base.B2i32(bM == az)|base.B2i32(ax == az) != 0 {
		goto ag
	}
	aA = N
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bZ = m.G1
	if bZ == 1 {
		s = f
		t = d
		u = i
		v = e
		w = V
		x = L
		y = p
		z = 0
		goto a
	}
	c = aB
	goto n
aa:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 20
	bu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(A)+16))
	X = bv
	Y = bw
	N = bx
	av = bz
	aw = by
	goto ab
aj:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = X
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aa
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 20
	aB = 0
	goto e
ac:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ax = bG
	goto ad
ae:
	bI = m.G0
	Z = bI - 16
	m.G0 = Z
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ay
	bJ = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+328)))
	aa = bL
	ab = Z
	goto af
ag:
	m.StepsLeft = b - 1
	bN = Fn5613(m, aa, X, Y, N)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto aj
	}
	aA = bN
	goto ah
ai:
	m.G0 = ab + 16
	aB = aA
	goto e
o:
	q = L
	goto p
q:
	if q != 0 {
		F = f
		G = d
		H = i
		I = e
		J = q
		K = p
		goto b
	}
	if c&3 != 0 {
		F = f
		G = d
		H = i
		I = e
		J = q
		K = p
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2&31 != 12 {
		F = f
		G = d
		H = i
		I = e
		J = q
		K = p
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aD = aC & -2
	ac = aD
	j = aD
	k = aC
	goto r
s:
	O = ac
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27872072 {
		aF = O
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ad != 0 {
		O = ad
		goto ak
	}
	ae = ad
	goto t
u:
	m.StepsLeft = b - 1
	Fn5076(m, j, 27872072)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b5 = m.G1
	if b5 == aE {
		s = f
		t = d
		u = ae
		v = e
		w = c
		x = j
		y = k
		z = aE
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = c + 20
	if k&1 == 0 {
		goto al
	}
	C = aG
am:
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	if 357913942 <= uint32(d) {
		aT = f
		al = d
		aU = C
		aV = e
		aW = j
		aX = k
		goto W
	}
	if e == 0 {
		goto f
	}
	if e == 0 {
		goto f
	}
	base.MemoryCopy(m, C+12, f, e)
f:
	P = base.B2i32(d == 0)
	Q = C
	goto z
al:
	b8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	C = b8
	goto am
A:
	if P != 0 {
		aP = P
		aQ = d
		aR = Q
		aS = e
		goto R
	}
	aH = Q + 16
	goto B
D:
	aK = *(*int32)(unsafe.Add(a, uint32(l-4)))
	R = base.B2i32(aK == 0)
	E = aK
	goto E
F:
	if R != 0 {
		ah = R
		goto c
	}
	af = E & 3
	if af != 0 {
		ah = af
		goto c
	}
	ag = af
	goto G
H:
	m.StepsLeft = b - 1
	Fn5606(m, c, E)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		s = ag
		t = D
		u = l
		v = E
		w = c
		x = j
		y = k
		z = 2
		goto a
	}
	goto I
J:
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	S = base.B2i32(aL == 0)
	r = aL
	goto K
L:
	if S != 0 {
		T = S
		goto d
	}
	ai = r & 3
	if ai != 0 {
		T = ai
		goto d
	}
	aj = ai
	goto M
N:
	m.StepsLeft = b - 1
	Fn5606(m, c, r)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		s = aj
		t = D
		u = l
		v = r
		w = c
		x = j
		y = k
		z = 3
		goto a
	}
	goto O
P:
	aM = l + 12
	ak = D - 1
	if ak != 0 {
		aI = T
		D = ak
		l = aM
		aJ = r
		goto C
	}
	aN = ak
	aO = aM
	goto Q
S:
	m.StepsLeft = b
	return c
T:
	m.StepsLeft = b - 1
	Fn5077(m, c, 25280440)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		s = F
		t = G
		u = H
		v = I
		w = c
		x = J
		y = K
		z = 4
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aY = 0
	co = m.G1
	if co == 2 {
		goto an
	}
	am = 12
	a0 = aY
ao:
	cv = m.G1
	if cv == 2 {
		goto ap
	}
	a1 = aY
aq:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
	an = am
	ao = a0
as:
	cF = m.G1
	a2 = 0
	if base.B2i32(cF == a2)|base.B2i32(a1 == a2) != 0 {
		goto at
	}
au:
	cH = m.G1
	if cH == 0 {
		goto av
	}
aw:
	cR = m.G1
	if cR == 1 {
		s = aT
		t = al
		u = aU
		v = aV
		w = c
		x = aW
		y = aX
		z = 5
		goto a
	}
	goto Y
an:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	am = ct
	a0 = cu
	goto ao
ax:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ao
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 8
	goto aw
ap:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a1 = cB
	goto aq
ar:
	cD = m.G0
	U = cD - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U))) = am
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = al
	cE = *(*int32)(unsafe.Add(a, _consts[3]))
	an = cE
	ao = U
	goto as
at:
	m.StepsLeft = b - 1
	Fn5036(m, an, 25349837, ao)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto ax
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11392(m *base.Module, l0 int32) int32 {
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
	if G == 27872072 {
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
	Fn5076(m, F, 27872072)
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
	bE = *(*int32)(unsafe.Add(a, _consts[120]))
	ab = bE
	goto aa
ab:
	m.StepsLeft = b - 1
	bG = Fn3964(m, ab, J)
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
	bX = *(*int32)(unsafe.Add(a, _consts[126]))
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
	N = 27872008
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
	aE = Fn11093(m)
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
	cm = Fn5613(m, ah, ae, af, N)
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
	Fn5606(m, h, c)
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
	cF = Fn3984(m, l, h)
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
	Fn5077(m, c, 25280440)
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
func Fn11977(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var g, c, d, W, X, Y, x, y, z, a2, a3, a4, a5, a6, a7, a8 int32
	var n, a9, ba, j, bb, Z, aa, ab, ac, A, ad, bc, ae, af, B, bd int32
	var ag, C, D, ah, ai, be, bf, aj, ak, o, E, i, F, G, bg, al int32
	var am, bh, bi, bj, p, q, r, s, bk, an, bl, bm, bn, ao, H, ap int32
	var k, I, J, bo, aq, ar, as, at, t, au, K, L, bp, av, aw, l int32
	var u, v, bq, w, br, ax, bs, ay, bt, bu, az, bv, bw, aA, bx, by int32
	var aB, aC, aD, aE, aF, aG, aH, bz, aI, bA, bB, bC, bD, bE, bF, bG int32
	var aJ, bH, bI, bJ, bK, bL, bM, bN, aK, bO, bP, N, bQ, aL, aM, bR int32
	var bS, bT, bU, bV, bW, bX, bY, aN, bZ, b0, b1, b2, b3, b4, b5, O int32
	var P, Q, R, S, T, U, V, b6, b7, b8, b9, ca, cb, f, cc, cd int32
	var ce int32
	var cf int64
	_ = bR
	h = 0
	aO = m.G1
	if aO == 2 {
		goto b
	}
	g = l0
	c = l1
	d = l2
	W = h
	X = h
	Y = h
	x = h
	y = h
	z = h
c:
	a2 = m.G1
	if a2 == 2 {
		goto d
	}
	n = h
e:
	a9 = m.G1
	if a9 == 0 {
		goto f
	}
	j = Y
g:
	bb = m.G1
	if bb == 0 {
		goto h
	}
	o = W
	E = X
	i = x
	F = y
	G = z
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	p = o
	q = E
	r = F
	s = G
k:
	bk = m.G1
	an = 0
	if base.B2i32(bk == an)|base.B2i32(n == an) != 0 {
		goto l
	}
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ao = j
o:
	H = p
	ap = q
	k = ao
	I = r
	J = s
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	ar = ap
r:
	as = H
	at = ar
	t = k
	au = i
	K = I
	L = J
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	l = as
	u = at
	v = au
u:
	bq = m.G1
	if bq == 0 {
		goto v
	}
	w = g
w:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
y:
	ay = w
z:
	bt = m.G1
	if bt == 0 {
		goto A
	}
	aB = ay
	aC = l
	aD = u
	aE = t
	aF = v
	aG = K
	aH = L
B:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	b5 = m.G1
	if b5 == 0 {
		goto E
	}
	m.StepsLeft = b
	return
b:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aT
	c = a1
	d = aU
	W = aW
	X = aV
	Y = aX
	x = aY
	y = aZ
	z = a0
	goto c
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = V
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = U
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 36
	m.StepsLeft = b
	return
d:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	n = a8
	goto e
f:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	j = ba
	goto g
h:
	if j == 0 {
		goto F
	}
	ac = 8
	A = *(*int32)(unsafe.Add(a, uint32(d+ac)))
	ad = 12
	bc = *(*int32)(unsafe.Add(a, uint32(d+ad)))
	ae = A + bc
	af = c + ac
	B = *(*int32)(unsafe.Add(a, uint32(af)))
	bd = *(*int32)(unsafe.Add(a, uint32(c+ad)))
	ag = B + bd
	if uint32(ae) < uint32(ag) {
		goto G
	}
	C = ae
H:
	if uint32(B) < uint32(A) {
		goto I
	}
	D = A
J:
	ah = C - D
	*(*int64)(unsafe.Add(a, uint32(af))) = base.I64_extend_i32_u(ah)<<32 | base.I64_extend_i32_u(D)
	ai = 4
	be = *(*int32)(unsafe.Add(a, uint32(c+ai)))
	bf = *(*int32)(unsafe.Add(a, uint32(be-ai)))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	ak = aj - 107
	o = ak
	E = base.B2i32(26 < uint32(ak))
	i = aj
	F = C
	G = ah
	goto i
F:
	Z = 8
	aa = c + Z
	ab = d + Z
	cf = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = cf
	as = aa
	at = ab
	t = 0
	au = x
	K = y
	L = z
	goto s
G:
	C = ag
	goto H
I:
	D = B
	goto J
j:
	al = 1
	if al<<(uint(o)%32)&100925441 != 0 {
		goto K
	}
	am = al
L:
	if am != 0 {
		goto M
	}
N:
	bi = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	p = bj
	q = bi
	r = g + 4
	s = g + 264
	goto k
K:
	am = E
	goto L
M:
	bh = base.B2i32(i != 17)
	if i != 17 {
		H = o
		ap = bh
		k = j
		I = F
		J = G
		goto p
	}
	goto N
l:
	m.StepsLeft = b - 1
	Fn11631(m, r, s, p, q, 328)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		O = g
		P = p
		Q = q
		R = j
		S = i
		T = r
		U = s
		V = 0
		goto a
	}
	goto m
n:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	ao = bn
	goto o
q:
	aq = base.B2i32(k == -1)
	if k == -1 {
		aB = g
		aC = H
		aD = aq
		aE = k
		aF = i
		aG = I
		aH = J
		goto B
	}
	ar = aq
	goto r
t:
	av = c + 4
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	l = aw
	u = base.B2i32(aw&31 == 0)
	v = av
	goto u
v:
	if u != 0 {
		w = g + 156
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(v))) = l + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	ay = g
	goto z
x:
	m.StepsLeft = b - 1
	Fn11673(m, w, c, d)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bs = m.G1
	if bs == ax {
		O = w
		P = l
		Q = u
		R = t
		S = v
		T = K
		U = L
		V = ax
		goto a
	}
	goto y
A:
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if bu == 121 {
		goto O
	}
P:
	aA = d + 2
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	by = bx | 1
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(by)
	m.StepsLeft = b
	return
O:
	az = c + 16
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	bw = bv | 4
	*(*uint16)(unsafe.Add(a, uint32(az))) = uint16(bw)
	goto P
C:
	aI = 0
	bA = m.G1
	if bA == 2 {
		goto Q
	}
	aJ = aI
R:
	bH = m.G1
	if bH == 2 {
		goto S
	}
	aK = aI
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	N = aJ
V:
	bQ = m.G1
	aL = 0
	if base.B2i32(bQ == aL)|base.B2i32(aK == aL) != 0 {
		goto W
	}
X:
	bT = m.G1
	if bT == 0 {
		goto Y
	}
Z:
	b4 = m.G1
	if b4 == 1 {
		O = aB
		P = aC
		Q = aD
		R = aE
		S = aF
		T = aG
		U = aH
		V = 2
		goto a
	}
	goto D
Q:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	aJ = bG
	goto R
aa:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aN
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = N
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + aN
	goto Z
S:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aK = bN
	goto T
U:
	bP = *(*int32)(unsafe.Add(a, _consts[127]))
	N = bP
	goto V
W:
	aM = 1
	m.StepsLeft = b - 1
	bR = Fn12637(m, 25393209, 33, aM, N)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aM {
		goto aa
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a5, a6, a7, a8, a9, g, ba, bb, bc, bd, be, bf, bg, bh, bi int32
	var c, h, e, av, aw, S, T, U, V, bj, bk, bl, bm, bn, bo, bp int32
	var v, bq, br, ax, bs, w, d, bt, ay, bu, az, bv, aA, aB, bw, bx int32
	var x, y, z, l, n, by, aC, W, bz, bA, bB, bC, bD, p, bE, bF int32
	var bG, bH, bI, bJ, A, X, Y, Z, B, aD, bK, bL, bM, bN, bO, bP int32
	var bQ, aE, bR, aF, o, aG, bS, bT, aa, aH, aI, C, bU, aJ, bV, bW int32
	var aK, j, bX, bY, bZ, b0, b1, b2, b3, b4, q, b5, b6, b7, aL, b8 int32
	var f, b9, aM, ca, r, s, cb, aN, aO, aP, ab, cc, cd, ce, D, E int32
	var F, G, cf, aQ, cg, aR, aS, aT, aU, ch, ac, ad, ae, af, ag, ah int32
	var ai, aj, ci, aV, cj, ck, cl, cm, cn, co, cp, aW, cq, cr, cs, ct int32
	var cu, cv, cw, aX, cx, cy, t, ak, cz, aY, cA, cB, cC, cD, cE, cF int32
	var cG, cH, aZ, cI, cJ, cK, cL, cM, cN, cO, al, am, an, ao, ap, aq int32
	var ar, as, cP, a0, cQ, cR, cS, cT, cU, cV, cW, a1, cX, cY, cZ, c0 int32
	var c1, c2, c3, a2, c4, c5, u, at, c6, a3, c7, c8, c9, da, db, dc int32
	var dd, de, a4, df, dg, dh, di, dj, dk, dl, H, I, J, K, L, N int32
	var O, P, Q, dm, dn, do, dp, dq, dr, i, ds, dt, du int32
	var R, dv, dw, dx, dy, au int64
	_, _ = cA, c7
	k = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	c = l0
	h = l1
	e = l2
	av = k
	aw = k
	S = k
	T = k
	U = k
	V = k
f:
	bj = m.G1
	if bj == 2 {
		goto g
	}
	v = k
h:
	bq = m.G1
	if bq == 0 {
		goto i
	}
	w = av
	d = aw
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	x = w
	y = S
	z = T
	l = U
	n = V
l:
	by = m.G1
	aC = 0
	if base.B2i32(by == aC)|base.B2i32(v == aC) != 0 {
		goto m
	}
	f = x
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	r = y
	s = z
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	D = c
	E = h
	F = e
	G = r
r:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(v == 1) != 0 {
		goto s
	}
t:
	aR = D
	aS = E
	aT = F
	aU = G
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	ac = aR
	ad = aS
	ae = aT
	af = f
	ag = aU
	ah = s
	ai = l
	aj = n
w:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(v == 2) != 0 {
		goto x
	}
y:
	cO = m.G1
	if cO == 0 {
		goto z
	}
	al = ac
	am = ad
	an = ae
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
b:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(v == 3) != 0 {
		goto A
	}
B:
	dl = m.G1
	if dl == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 36
	a9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = ba
	h = bi
	e = bb
	av = bc
	aw = bd
	S = be
	T = bf
	U = bg
	V = bh
	goto f
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = Q
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = P
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 36
	m.StepsLeft = b
	return 0
g:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	v = bp
	goto h
i:
	br = m.G0
	ax = br - 48
	m.G0 = ax
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	w = base.B2i32(bs != 72)
	d = ax
	goto j
k:
	if w != 0 {
		ac = c
		ad = h
		ae = e
		af = w
		ag = S
		ah = T
		ai = U
		aj = V
		goto w
	}
	ay = c + 28
	bu = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bu + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	bv = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aA = e + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bv - aB
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aB - bw
	R = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = R
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = R
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = R
	dv = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dv
	x = az
	y = bx
	z = aA
	l = h | 2
	n = d + 16
	goto l
m:
	W = 0
	bz = m.G1
	if bz == 2 {
		goto D
	}
	A = y
	X = x
	Y = l
	Z = n
	B = d
	aD = W
E:
	bK = m.G1
	if bK == 2 {
		goto F
	}
	aE = W
G:
	bR = m.G1
	if bR == 0 {
		goto H
	}
	o = aD
	aG = W
I:
	bS = m.G1
	if bS == 0 {
		goto J
	}
K:
	bU = m.G1
	aJ = 0
	if base.B2i32(bU == aJ)|base.B2i32(aE == aJ) != 0 {
		goto L
	}
	aK = o
M:
	j = aK
N:
	bX = m.G1
	if bX == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b8 = m.G1
	if b8 == 1 {
		H = c
		I = h
		J = e
		K = x
		L = y
		N = z
		O = l
		P = n
		Q = 0
		goto a
	}
	f = aL
	goto n
D:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 24
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = bE
	X = bJ
	Y = bF
	Z = bG
	B = bH
	aD = bI
	goto E
P:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = o
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 24
	aL = 0
	goto c
F:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	aE = bQ
	goto G
H:
	aF = *(*int32)(unsafe.Add(a, uint32(A)))
	o = aF
	aG = base.B2i32(aF == 0)
	goto I
J:
	if aG != 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aH = bT - aa
	aI = o + aa
	C = (-12 - aI) & 3
	if uint32(aH) < uint32(C) {
		goto d
	}
	if !(uint32(aH-C) < 32) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = C + aa + 32
		j = C + (aI + 12)
		goto N
	}
d:
	goto K
L:
	m.StepsLeft = b - 1
	bV = Fn11565(m, A, 32, 4)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto P
	}
	aK = bV
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = X
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(Y)
	bY = 83
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(bY)
	dw = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dy
	aL = j
	goto c
o:
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	ca = *(*int32)(unsafe.Add(a, uint32(c+408)))
	r = base.B2i32(aM != ca)
	s = aM
	goto p
q:
	if r == 0 {
		goto Q
	}
	if base.I32_popcnt(h) != 1 {
		al = c
		am = h
		an = e
		ao = f
		ap = r
		aq = s
		ar = l
		as = n
		goto b
	}
	ab = base.I32_ctz(h) - 2
	if 4 <= uint32(ab) {
		al = c
		am = ab
		an = e
		ao = f
		ap = r
		aq = s
		ar = l
		as = n
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[128])))
	cd = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ce
	E = cc
	F = cd
	G = f + 16
	goto r
Q:
	au = *(*int64)(unsafe.Add(a, uint32(c+400)))
	*(*int64)(unsafe.Add(a, uint32(f+24))) = au
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(f+20))) = aN
	if uint64(au) < 4294967296 {
		goto R
	}
	aO = 2
S:
	if au == 0 {
		goto T
	}
	aP = aO
U:
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aP
	aR = c
	aS = h
	aT = e
	aU = r
	goto u
R:
	aO = 1
	goto S
T:
	aP = aN
	goto U
s:
	m.StepsLeft = b - 1
	Fn11905(m, D, G, E, s, F)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cg = m.G1
	if cg == aQ {
		H = D
		I = E
		J = F
		K = f
		L = G
		N = s
		O = l
		P = n
		Q = aQ
		goto a
	}
	goto t
v:
	m.G0 = d + 48
	m.StepsLeft = b
	return f
x:
	aV = 0
	cj = m.G1
	if cj == 2 {
		goto V
	}
	aW = aV
W:
	cq = m.G1
	if cq == 2 {
		goto X
	}
	aX = aV
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	ak = aW
aa:
	cz = m.G1
	aY = 0
	if base.B2i32(cz == aY)|base.B2i32(aX == aY) != 0 {
		goto ab
	}
ac:
	cC = m.G1
	if cC == 0 {
		goto ad
	}
ae:
	cN = m.G1
	if cN == 1 {
		H = ac
		I = ad
		J = ae
		K = af
		L = ag
		N = ah
		O = ai
		P = aj
		Q = 2
		goto a
	}
	goto y
V:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aW = cp
	goto W
af:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + aZ
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ak
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aZ
	goto ae
X:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aX = cw
	goto Y
Z:
	cy = m.G0
	t = cy - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4773
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 25259535
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(t))) = 25311534
	ak = t
	goto aa
ab:
	m.StepsLeft = b - 1
	cA = Fn12631(m, 28475104, 25402088, ak)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto af
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a0 = 0
	cQ = m.G1
	if cQ == 2 {
		goto ag
	}
	a1 = a0
ah:
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	a2 = a0
aj:
	c4 = m.G1
	if c4 == 0 {
		goto ak
	}
	at = a1
al:
	c6 = m.G1
	a3 = 0
	if base.B2i32(c6 == a3)|base.B2i32(a2 == a3) != 0 {
		goto am
	}
an:
	c9 = m.G1
	if c9 == 0 {
		goto ao
	}
ap:
	dk = m.G1
	if dk == 1 {
		H = al
		I = am
		J = an
		K = ao
		L = ap
		N = aq
		O = ar
		P = as
		Q = 3
		goto a
	}
	goto B
ag:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a1 = cW
	goto ah
aq:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + a4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = at
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + a4
	goto ap
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	a2 = c3
	goto aj
ak:
	c5 = m.G0
	u = c5 - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 4793
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 25259535
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(u))) = 25373191
	at = u
	goto al
am:
	m.StepsLeft = b - 1
	c7 = Fn12631(m, 28475104, 25402088, at)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aq
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, c int32
	var d, f, ac, ad, l, L, ae, a0, a1, a2, a3, a4, a5, a6, n, a7 int32
	var a8, af, ag, j, N, g, a9, ba, O, P, ah, ai, v, Q, R, bb int32
	var bc, bd, o, p, q, r, be, aj, bf, bg, ak, al, am, an, bh, ao int32
	var k, S, bi, ap, w, s, aq, T, ar, bj, as, at, U, au, x, y int32
	var z, A, bk, av, bl, V, W, X, Y, bm, bn, aw, t, ax, Z, aa int32
	var bo, B, bp, ay, az, u, C, D, bq, E, br, bs, aA, bt, aB, aC int32
	var aD, aE, bu, aF, bv, bw, bx, by, bz, bA, bB, aG, bC, bD, bE, bF int32
	var bG, bH, bI, aH, bJ, bK, ab, bL, aI, aJ, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, aK, bU, bV, bW, bX, bY, bZ, b0, F, G, H, I, J, K int32
	var b1, b2, b3, b4, b5, b6, h, b7, b8, b9 int32
	var ca, aL, aM, cb int64
	_ = bM
	i = 0
	aN = m.G1
	if aN == 2 {
		goto c
	}
	c = l0
	d = l1
	f = l2
	ac = i
	ad = i
	l = i
	L = i
	ae = i
d:
	a0 = m.G1
	if a0 == 2 {
		goto e
	}
	n = i
f:
	a7 = m.G1
	if a7 == 0 {
		goto g
	}
	j = ac
	N = ad
	g = ae
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	v = j
	Q = N
	R = L
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	o = v
	p = Q
	q = l
	r = R
l:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(n == aj) != 0 {
		goto m
	}
n:
	bg = m.G1
	if bg == 0 {
		V = o
		W = p
		X = q
		Y = r
		goto b
	}
	ak = o
	al = p
	am = q
	an = r
o:
	bh = m.G1
	if bh == 0 {
		goto p
	}
	x = ak
	y = al
	z = am
	A = an
q:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	V = x
	W = y
	X = z
	Y = A
b:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	aw = V
u:
	t = aw
	ax = W
	Z = X
	aa = Y
v:
	bo = m.G1
	if bo != 0 {
		goto w
	}
	B = base.B2i32(t == -1)
x:
	bp = m.G1
	if bp == 0 {
		goto y
	}
	u = B
	C = Z
	D = aa
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	E = c
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	aA = E
E:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	aB = aA
	aC = u
	aD = C
	aE = D
G:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
I:
	b0 = m.G1
	if b0 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
c:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	c = aS
	d = aT
	f = aU
	ac = aV
	ad = aW
	l = aZ
	L = aX
	ae = aY
	goto d
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = K
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = I
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 32
	m.StepsLeft = b
	return
e:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	n = a6
	goto f
g:
	a8 = m.G0
	af = a8 - 16
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	j = ag
	N = base.B2i32(ag == 140)
	g = af
	goto h
i:
	if N == 0 {
		goto K
	}
L:
	O = d + 8
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == 0 {
		goto M
	}
	v = base.B2i32(j != 140)
	Q = O
	R = P
	goto j
K:
	ba = base.B2i32(j != 71)
	if j != 71 {
		V = j
		W = ba
		X = l
		Y = L
		goto b
	}
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	ah = d + 12
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	t = ai
	ax = ah
	Z = l
	aa = P
	goto v
k:
	if v != 0 {
		ak = v
		al = Q
		am = l
		an = R
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f+8)))
	bd = *(*int32)(unsafe.Add(a, uint32(f+12)))
	o = c + 4
	p = c + 276
	q = bd
	r = bc
	goto l
m:
	m.StepsLeft = b - 1
	Fn11631(m, o, p, r, q, 191)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		F = c
		G = o
		H = p
		I = q
		J = r
		K = 0
		goto a
	}
	goto n
p:
	ao = *(*int32)(unsafe.Add(a, uint32(c+204)))
	k = *(*int32)(unsafe.Add(a, uint32(c+200)))
	S = ao - k
	bi = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if k == ao {
		goto N
	}
	ap = 0
	w = k
	s = S
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(s) < 8 {
		goto P
	}
	aq = 8
	ca = *(*int64)(unsafe.Add(a, uint32(w)))
	aL = ca ^ base.I64_extend_i32_u(ap)*72340172838076673
	aM = -9187201950435737472
	if (72340172838076672-aL|aL)&aM == aM {
		w = w + aq
		s = s - aq
		goto O
	}
Q:
	T = 0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = T + w
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bj == ap {
		at = ar
		goto S
	}
	as = T + 1
	if s != as {
		T = as
		goto R
	}
T:
	at = 0
S:
	U = at
U:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	if U != 0 {
		goto V
	}
	au = S
W:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = au
	cb = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = cb
	x = c + 4
	y = S
	z = k - bi
	A = c + 276
	goto q
N:
	U = 0
	goto U
P:
	if s == 0 {
		goto T
	}
	goto Q
V:
	au = U - k
	goto W
r:
	m.StepsLeft = b - 1
	Fn11637(m, x, A, z, y, 192, g)
	a = m.M
	b = m.StepsLeft
	av = 1
	bl = m.G1
	if bl == av {
		F = c
		G = x
		H = y
		I = z
		J = A
		K = av
		goto a
	}
	goto s
t:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = bn
	goto u
w:
	B = ax
	goto x
y:
	if B != 0 {
		aB = c
		aC = B
		aD = Z
		aE = aa
		goto G
	}
	ay = d + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	u = az
	C = base.B2i32(az&31 == 0)
	D = ay
	goto z
A:
	if C != 0 {
		E = c + 156
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = f
	*(*int32)(unsafe.Add(a, uint32(D))) = u + 4
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
	aA = c
	goto E
C:
	m.StepsLeft = b - 1
	Fn11673(m, E, d, f)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		F = E
		G = t
		H = u
		I = C
		J = D
		K = 2
		goto a
	}
	goto D
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return
H:
	aF = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	aG = aF
Y:
	bC = m.G1
	if bC == 2 {
		goto Z
	}
	aH = aF
aa:
	bJ = m.G1
	if bJ == 0 {
		goto ab
	}
	ab = aG
ac:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(aH == aI) != 0 {
		goto ad
	}
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
ag:
	bZ = m.G1
	if bZ == 1 {
		F = aB
		G = t
		H = aC
		I = aD
		J = aE
		K = 3
		goto a
	}
	goto I
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = bB
	goto Y
ah:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + aK
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ab
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + aK
	goto ag
Z:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aH = bI
	goto aa
ab:
	bK = *(*int32)(unsafe.Add(a, _consts[127]))
	ab = bK
	goto ac
ad:
	aJ = 1
	m.StepsLeft = b - 1
	bM = Fn12637(m, 25393209, 33, aJ, ab)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == aJ {
		goto ah
	}
	goto ae
af:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bc = Fn11651(m, C, ai)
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
	bf = Fn11602(m, c+an, ao)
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
	bk = Fn11647(m, q, f, p)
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
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[129]))))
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
	bs = Fn11650(m, q, f, p, I)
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
	bz = Fn11647(m, q, d, V)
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
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))))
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
func Fn12287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn3981(m, v, k, D)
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
	Fn3981(m, n, f, J)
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
	Fn3981(m, n, K, L)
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
	by = Fn7602(m, v)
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
	bB = Fn7602(m, n)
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
func Fn12492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[54])) = f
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
	Fn12716(m, h+16, -1, 9223372036854775807, ak, n)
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
	Fn12714(m, h, ak, n, s, n)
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
	Fn12716(m, i+16, -1, 9223372036854775807, at, p)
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
	Fn12714(m, i, at, p, o, p)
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
	a3 = Fn12472(m, D, r, E, P, Q, K)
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
