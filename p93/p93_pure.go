package p93

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p83"
	"math"
	"unsafe"
)

func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 float64, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var t, ag, ah, ai, aj, ak, b, al, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, o, e, u, v, d, w, x, y, z, A int32
	var B, C, D, E, F, aA, aB, aC, aD, aE, aF, aG, p, aH, W, G int32
	var aI, aJ, aK, aL, aM, k, aN, aO, aP, aQ, aR, H, I, q, X, Y int32
	var aS, aT, aU, aV, aW, aX, aY, Z, aZ, a0, J, aa, a1, a2, a3, K int32
	var L, a4, ab, a5, a6, ac, a7, a8, a9, ba, bb, bc, bd, l, be, bf int32
	var bg, ad, bh, h, bi, ae, bj, bk, N, bl, bm, bn, i, f, n, r int32
	var bo, bp, af, bq, br, bs, bt, bu, j, O, s, bv, bw, bx, by, P int32
	var Q, R, S, T, U, bz, bA, bB, bC, bD, bE, c, bF, bG, bH int32
	var bI, V float64
	t = 0
	ag = m.G1
	if ag == 2 {
		goto g
	}
	o = l0
	e = l1
	u = l2
	v = l3
	d = l4
	w = l5
	V = l6
	x = l7
	y = l8
	z = l9
	A = l10
	B = l11
	C = l12
	D = l13
	E = t
	F = t
h:
	aA = m.G1
	if aA == 2 {
		goto i
	}
	p = t
j:
	aH = m.G1
	W = 0
	if base.B2i32(aH == W)|base.B2i32(p == W) != 0 {
		goto k
	}
	h = E
l:
	bi = m.G1
	if bi == 0 {
		goto m
	}
	f = o
	n = e
	r = F
n:
	bo = m.G1
	if bo == 0 {
		goto o
	}
p:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
c:
	br = m.G1
	if br == 0 {
		goto r
	}
	O = n
	s = d
s:
	bv = m.G1
	if bv == 0 {
		goto t
	}
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
d:
	by = m.G1
	if by == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 68
	ak = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bI = *(*float64)(unsafe.Add(a, uint32(b)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+36))
	as = *(*int32)(unsafe.Add(a, uint32(b)+40))
	at = *(*int32)(unsafe.Add(a, uint32(b)+44))
	au = *(*int32)(unsafe.Add(a, uint32(b)+48))
	av = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = al
	e = az
	u = am
	v = an
	d = ao
	w = ap
	V = bI
	x = aq
	y = ar
	z = as
	A = at
	B = au
	C = av
	D = aw
	E = ax
	F = ay
	goto h
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = U
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = T
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 68
	m.StepsLeft = g
	return 0
i:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	p = aG
	goto j
k:
	G = 0
	aI = m.G1
	if aI == 2 {
		goto x
	}
	H = o
	I = 36
	q = 17163796
	X = G
	Y = G
y:
	aS = m.G1
	if aS == 2 {
		goto z
	}
	Z = G
A:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
	K = X
	L = Y
C:
	a4 = m.G1
	ab = 0
	if base.B2i32(a4 == ab)|base.B2i32(Z == ab) != 0 {
		goto D
	}
	ac = q
E:
	a7 = m.G1
	if a7 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = m.G1
	if bh == 1 {
		P = o
		Q = e
		R = d
		S = E
		T = F
		U = 0
		goto e
	}
	h = ad
	goto l
x:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	H = aN
	I = aO
	q = aP
	X = aR
	Y = aQ
	goto y
G:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = K
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 20
	ad = 0
	goto f
z:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	Z = aY
	goto A
B:
	a0 = m.G0
	J = a0 - 16
	m.G0 = J
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aa
	a1 = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+328)))
	K = a3
	L = J
	goto C
D:
	m.StepsLeft = g - 1
	a5 = Fn2826(m, K, H, I, q)
	a = m.M
	g = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		goto G
	}
	ac = a5
	goto E
F:
	m.G0 = L + 16
	ad = ac
	goto f
m:
	ae = h + 20
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if bj&1 == 0 {
		goto H
	}
	N = ae
I:
	if e == 0 {
		i = e
		goto a
	}
	if e&3 != 0 {
		i = e
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if bl&31 != 15 {
		i = e
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if bm != 3 {
		i = e
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	i = bn
a:
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	f = N
	n = i
	r = base.B2i32(i == 0)
	goto n
H:
	bk = *(*int32)(unsafe.Add(a, uint32(ae)))
	N = bk
	goto I
o:
	if r != 0 {
		goto c
	}
	if n&3 != 0 {
		goto c
	}
	goto p
q:
	m.StepsLeft = g - 1
	Fn2819(m, h, n)
	a = m.M
	g = m.StepsLeft
	af = 1
	bq = m.G1
	if bq == af {
		P = f
		Q = n
		R = d
		S = h
		T = r
		U = af
		goto e
	}
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = u
	if d == 0 {
		j = d
		goto b
	}
	if d&3 != 0 {
		j = d
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if bs&31 != 15 {
		j = d
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bt != 3 {
		j = d
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	j = bu
b:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	O = base.B2i32(j == 0)
	s = j
	goto s
t:
	if O != 0 {
		goto d
	}
	if s&3 != 0 {
		goto d
	}
	goto u
v:
	m.StepsLeft = g - 1
	Fn2819(m, h, s)
	a = m.M
	g = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		P = f
		Q = O
		R = s
		S = h
		T = r
		U = 2
		goto e
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*float32)(unsafe.Add(a, uint32(f)+12)) = base.F32_demote_f64(V)
	*(*int32)(unsafe.Add(a, uint32(f))) = D | 128
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C | (z<<17 | y<<22 | A<<12 | B<<6)
	m.StepsLeft = g
	return h
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bp, bq, br, bs, bt, p, bu, bv, bw, bx, by, R, c, f, ax int32
	var ay, bz, bA, bB, bC, bD, bE, bF, g, bG, bH, i, az, bI, aA, w int32
	var d, S, bJ, aB, aC, bK, bL, bM, bN, bO, x, bP, bQ, bR, bS, T int32
	var U, q, aD, bT, bU, bV, bW, bX, bY, bZ, aE, b0, b1, V, W, b2 int32
	var aF, b3, b4, aG, b5, b6, b7, b8, b9, ca, cb, y, cc, cd, ce, aH int32
	var cf, aI, cg, aJ, z, h, ch, A, ci, aK, cj, ck, cl, cm, cn, B int32
	var co, cp, cq, cr, X, Y, r, aL, cs, ct, cu, cv, cw, cx, cy, aM int32
	var cz, cA, Z, aa, cB, aN, cC, cD, aO, cE, cF, cG, cH, cI, cJ, cK int32
	var C, cL, cM, cN, aP, aQ, cO, ab, cP, aR, cQ, cR, D, cS, aS, cT int32
	var cU, cV, cW, cX, E, cY, cZ, c0, c1, ac, ad, s, aT, c2, c3, c4 int32
	var c5, c6, c7, c8, aU, c9, da, ae, af, db, aV, dc, dd, aW, de, df int32
	var dg, dh, di, dj, dk, F, dl, dm, dn, aX, do, aY, aZ, dp, a0, dq int32
	var a1, G, dr, a2, ds, dt, du, dv, dw, H, dx, dy, dz, dA, ag, ah int32
	var t, a3, dB, dC, dD, dE, dF, dG, dH, a4, dI, dJ, ai, aj, dK, a5 int32
	var dL, dM, a6, dN, dO, dP, dQ, dR, dS, dT, I, dU, dV, dW, a7, dX int32
	var a8, dY, a9, J, e, dZ, u, d0, ak, d1, d2, ba, K, d3, al, bb int32
	var d4, d5, am, bc, d6, d7, an, bd, d8, d9, be, L, ea, ao, j, ap int32
	var bf, eb, ec, bg, aq, ar, as, ed, bh, ee, ef, eg, eh, ei, N, ej int32
	var ek, el, em, at, au, O, bi, en, eo, ep, eq, er, es, et, bj, eu int32
	var ev, av, aw, ew, bk, ex, ey, ez, eA, eB, eC, eD, eE, eF, P, eG int32
	var eH, eI, eJ, bl, bm, bn, eK, bo, eL, eM, eN, k, l, n, o, eO int32
	var eP, eQ, eR, eS, eT, v, eU, eV, eW int32
	_, _ = ex, eL
	Q = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	R = l0
	c = l1
	f = l2
	ax = Q
	ay = Q
l:
	bz = m.G1
	if bz == 2 {
		goto m
	}
	g = Q
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	w = R
	d = ax
	S = ay
p:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(g == aB) != 0 {
		goto q
	}
	aI = w
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	z = aI
	h = S
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	A = z
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ab = A
x:
	cP = m.G1
	if cP == 0 {
		aZ = ab
		goto y
	}
	aR = ab
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	D = aR
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aY = D
D:
	aZ = aY
y:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	G = aZ
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	a8 = G
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	J = a8
	e = c
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	aq = J
	ar = e
	as = h
L:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	bl = aq
	bm = ar
	bn = as
O:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = bu
	c = by
	f = bv
	ax = bw
	ay = bx
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = o
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	m.StepsLeft = b
	return 0
m:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	g = bF
	goto n
o:
	bH = m.G0
	i = bH - 80
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = R
	if az != 0 {
		goto S
	}
	aA = 16882844
T:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aA
	w = i - -64
	d = i
	S = az
	goto p
S:
	aA = 16850425
	goto T
q:
	aC = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	T = f
	U = 16956972
	q = w
	aD = aC
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	aE = aC
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	W = aD
Z:
	b2 = m.G1
	aF = 0
	if base.B2i32(b2 == aF)|base.B2i32(aE == aF) != 0 {
		goto aa
	}
	aG = q
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		k = w
		l = c
		n = S
		o = 0
		goto a
	}
	aI = aH
	goto r
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	T = bP
	U = bQ
	q = bR
	aD = bS
	goto V
ad:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aH = 0
	goto c
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aE = bZ
	goto X
Y:
	b1 = m.G0
	V = b1 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	W = V
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn8028(m, T, U, q)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ad
	}
	aG = b3
	goto ab
ac:
	m.G0 = W + 16
	aH = aG
	goto c
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = aJ
	h = base.B2i32(aJ == 0)
	goto t
u:
	if h != 0 {
		aR = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	A = d + 48
	goto v
w:
	aK = 0
	cj = m.G1
	if cj == 2 {
		goto ae
	}
	X = f
	Y = 16809519
	r = A
	aL = aK
af:
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aM = aK
ah:
	cz = m.G1
	if cz == 0 {
		goto ai
	}
	aa = aL
aj:
	cB = m.G1
	aN = 0
	if base.B2i32(cB == aN)|base.B2i32(aM == aN) != 0 {
		goto ak
	}
	aO = r
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cO = m.G1
	if cO == aQ {
		k = A
		l = c
		n = h
		o = aQ
		goto a
	}
	ab = aP
	goto x
ae:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = co
	Y = cp
	r = cq
	aL = cr
	goto af
an:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	aP = 0
	goto d
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aM = cy
	goto ah
ai:
	cA = m.G0
	Z = cA - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = r
	aa = Z
	goto aj
ak:
	m.StepsLeft = b - 1
	cC = Fn8028(m, X, Y, r)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto an
	}
	aO = cC
	goto al
am:
	m.G0 = aa + 16
	aP = aO
	goto d
A:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cR
	D = d + 32
	goto B
C:
	aS = 0
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	ac = f
	ad = 16824157
	s = D
	aT = aS
ap:
	c2 = m.G1
	if c2 == 2 {
		goto aq
	}
	aU = aS
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	af = aT
at:
	db = m.G1
	aV = 0
	if base.B2i32(db == aV)|base.B2i32(aU == aV) != 0 {
		goto au
	}
	aW = s
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		k = D
		l = c
		n = h
		o = 2
		goto a
	}
	aY = aX
	goto D
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ac = cY
	ad = cZ
	s = c0
	aT = c1
	goto ap
ax:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = af
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	aX = 0
	goto e
aq:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aU = c8
	goto ar
as:
	da = m.G0
	ae = da - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = s
	af = ae
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn8028(m, ac, ad, s)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto ax
	}
	aW = dc
	goto av
aw:
	m.G0 = af + 16
	aX = aW
	goto e
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dq
	if a0 != 0 {
		goto ay
	}
	a1 = 16976656
az:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a1
	G = d + 16
	goto F
ay:
	a1 = a0
	goto az
G:
	a2 = 0
	ds = m.G1
	if ds == 2 {
		goto aA
	}
	ag = f
	ah = 16783471
	t = G
	a3 = a2
aB:
	dB = m.G1
	if dB == 2 {
		goto aC
	}
	a4 = a2
aD:
	dI = m.G1
	if dI == 0 {
		goto aE
	}
	aj = a3
aF:
	dK = m.G1
	a5 = 0
	if base.B2i32(dK == a5)|base.B2i32(a4 == a5) != 0 {
		goto aG
	}
	a6 = t
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dX = m.G1
	if dX == 1 {
		k = G
		l = c
		n = h
		o = 3
		goto a
	}
	a8 = a7
	goto H
aA:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ag = dx
	ah = dy
	t = dz
	a3 = dA
	goto aB
aJ:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	a7 = 0
	goto f
aC:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a4 = dH
	goto aD
aE:
	dJ = m.G0
	ai = dJ - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = t
	aj = ai
	goto aF
aG:
	m.StepsLeft = b - 1
	dL = Fn8028(m, ag, ah, t)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aJ
	}
	a6 = dL
	goto aH
aI:
	m.G0 = aj + 16
	a7 = a6
	goto f
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = base.B2i32(a9 == 2)
	e = a9
	goto J
K:
	if J != 0 {
		bl = J
		bm = e
		bn = h
		goto O
	}
	u = 0
	d0 = m.G0
	ak = d0 - 16
	if e == u {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d1&31 != 20 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	j = d2
g:
	ap = j + 16
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if eb&32 != 0 {
		goto aK
	}
	bg = ap
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	aq = ap
	ar = j
	as = bf
	goto L
b:
	if 44799 < uint32(e) {
		goto aM
	}
	ba = 8
aN:
	K = int32(uint32(e) >> (uint(ba) % 32))
	if K == 0 {
		ao = u
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(d3) <= uint32(K) {
		ao = u
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	bb = al + 20
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if d4&1 == 0 {
		goto aO
	}
	am = bb
aP:
	bc = int32(uint32(K) >> 9)
	d6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(d6) <= uint32(bc) {
		L = u
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d7+bc<<2)))
	if an == 0 {
		L = u
		goto i
	}
	bd = an + 20
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if d8&1 != 0 {
		goto aQ
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = d9
aR:
	L = be + K&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	if L == 0 {
		goto aS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ao = ea
h:
	j = ao
	goto g
aM:
	ba = 12
	goto aN
aO:
	d5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	am = d5
	goto aP
aQ:
	be = bd
	goto aR
aS:
	j = 0
	goto g
aK:
	ec = *(*int32)(unsafe.Add(a, uint32(ap)))
	bg = ec
	goto aL
M:
	bh = 0
	ee = m.G1
	if ee == 2 {
		goto aT
	}
	at = f
	au = 16932325
	O = d
	bi = bh
aU:
	en = m.G1
	if en == 2 {
		goto aV
	}
	bj = bh
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	aw = bi
aY:
	ew = m.G1
	bk = 0
	if base.B2i32(ew == bk)|base.B2i32(bj == bk) != 0 {
		goto aZ
	}
a0:
	ez = m.G1
	if ez == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eJ = m.G1
	if eJ == 1 {
		k = aq
		l = ar
		n = as
		o = 4
		goto a
	}
	goto N
aT:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	ek = *(*int32)(unsafe.Add(a, uint32(N)+4))
	el = *(*int32)(unsafe.Add(a, uint32(N)+8))
	em = *(*int32)(unsafe.Add(a, uint32(N)+12))
	at = ej
	au = ek
	O = el
	bi = em
	goto aU
a2:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 16
	goto j
aV:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bj = et
	goto aW
aX:
	ev = m.G0
	av = ev - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = O
	aw = av
	goto aY
aZ:
	m.StepsLeft = b - 1
	ex = Fn8028(m, at, au, O)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto a2
	}
	goto a0
a1:
	m.G0 = aw + 16
	goto j
P:
	bo = 1
	m.StepsLeft = b - 1
	eL = Fn8174(m, 16975893, 2, bo, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bo {
		k = bl
		l = bm
		n = bn
		o = 5
		goto a
	}
	goto Q
R:
	m.G0 = d + 80
	m.StepsLeft = b
	return 0
}
func Fn857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, bZ, b0, b1, b2, b3, h, b4, b5, b6, b7, b8, b9, ca, d, c int32
	var e, l, bb, bc, bd, cb, cc, cd, ce, cf, cg, ch, i, ci, cj, be int32
	var ck, g, f, n, cl, cm, bf, W, cn, co, cp, cq, cr, t, cs, ct int32
	var cu, cv, cw, u, X, v, bg, aw, cx, cy, cz, cA, cB, cC, cD, Y int32
	var cE, cF, ax, w, cG, bh, cH, cI, Z, cJ, cK, cL, x, aa, cM, bi int32
	var cN, cO, bj, cP, ay, cQ, az, cR, cS, bk, cT, cU, cV, cW, cX, aA int32
	var aB, aC, aD, cY, cZ, c0, c1, c2, c3, y, c4, c5, c6, c7, c8, c9 int32
	var ab, da, db, dc, dd, de, z, df, dg, dh, di, dj, A, ac, B, bl int32
	var aE, dk, dl, dm, dn, do, dp, dq, ad, dr, ds, aF, C, dt, bm, du int32
	var dv, ae, dw, dx, dy, D, af, dz, bn, dA, dB, bo, dC, aG, dD, aH int32
	var dE, dF, bp, dG, dH, dI, dJ, dK, aI, aJ, aK, aL, dL, dM, dN, dO int32
	var dP, dQ, E, dR, dS, dT, bq, dU, dV, dW, ag, dX, dY, dZ, d0, d1 int32
	var F, d2, d3, d4, d5, d6, G, ah, H, br, aM, d7, d8, d9, ea, eb int32
	var ec, ed, ai, ee, ef, aN, I, eg, bs, eh, ei, aj, ej, ek, el, J int32
	var ak, em, bt, en, eo, bu, ep, aO, eq, aP, er, es, bv, et, eu, ev int32
	var ew, ex, aQ, aR, aS, aT, ey, ez, eA, eB, eC, eD, K, eE, eF, eG int32
	var eH, eI, eJ, o, eK, eL, eM, eN, eO, L, eP, eQ, eR, eS, eT, aU int32
	var bw, bx, by, bz, eU, eV, eW, eX, eY, eZ, e0, aV, e1, e2, bA, e3 int32
	var bB, aW, al, am, N, bC, e4, e5, e6, e7, e8, e9, bD, fa, fb, bE int32
	var an, fc, fd, bF, fe, p, ff, bG, bH, fg, fh, fi, fj, fk, fl, O int32
	var fm, fn, fo, bI, fp, j, fq, ao, fr, aX, bJ, bK, aY, aZ, fs, ap int32
	var ft, fu, fv, fw, fx, P, fy, fz, fA, fB, fC, Q, aq, R, bL, a0 int32
	var fD, fE, fF, fG, fH, fI, fJ, ar, fK, fL, a1, S, fM, bM, fN, fO int32
	var as, fP, fQ, fR, T, at, fS, bN, fT, fU, bO, fV, a2, fW, a3, fX int32
	var fY, bP, fZ, f0, f1, f2, f3, a4, a5, a6, a7, f4, f5, f6, f7, f8 int32
	var f9, U, ga, gb, gc, gd, au, av, ge, bQ, bR, gf, bS, a8, bT, gg int32
	var bU, bV, a9, ba, gh, gi, gj, bW, gk, gl, bX, bY, gm, q, r, s int32
	var gn, gp, gq, gr, gs, gt, k, gu, gv, gw int32
	var gx, gy, gz, gA, gB int64
	_, _, _, _ = cT, dG, et, fZ
	V = 0
	bZ = m.G1
	if bZ == 2 {
		goto p
	}
	d = l0
	c = l1
	e = l2
	l = l3
	bb = V
	bc = V
	bd = V
q:
	cb = m.G1
	if cb == 2 {
		goto r
	}
	i = V
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	g = bb
	f = bc
	n = bd
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
w:
	cm = m.G1
	bf = 0
	if base.B2i32(cm == bf)|base.B2i32(i == bf) != 0 {
		goto x
	}
y:
	c8 = m.G1
	if c8 == 0 {
		goto c
	}
z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	dV = m.G1
	if dV == 0 {
		goto c
	}
C:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
E:
	eI = m.G1
	if eI == 0 {
		goto c
	}
F:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	j = g
H:
	fq = m.G1
	if fq != 0 {
		goto I
	}
	ao = base.B2i32(e == 0)
J:
	fr = m.G1
	if fr == 0 {
		goto K
	}
	aY = j
	aZ = ao
L:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	au = aY
	av = aZ
d:
	ge = m.G1
	if ge == 0 {
		goto O
	}
	bQ = au
	bR = av
P:
	gf = m.G1
	if gf != 0 {
		goto Q
	}
	bS = 28
R:
	a8 = bS
	bT = bR
S:
	gg = m.G1
	if gg == 0 {
		goto T
	}
	a9 = a8
	ba = bT
U:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
	bW = d
W:
	gk = m.G1
	if gk == 0 {
		goto X
	}
c:
	gl = m.G1
	if gl != 0 {
		goto Y
	}
	bX = c
Z:
	bY = bX
aa:
	gm = m.G1
	if gm == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 28
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = b4
	c = ca
	e = b5
	l = b6
	bb = b7
	bc = b8
	bd = b9
	goto q
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = s
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 28
	m.StepsLeft = b
	return 0
r:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	i = ch
	goto s
t:
	cj = m.G0
	be = cj - 16
	m.G0 = be
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	g = 24
	f = int32(uint32(ck)>>8)&127 - 14
	n = be
	goto u
v:
	switch f {
	case 0, 1:
		bQ = g
		bR = f
		goto P
	case 2:
		goto z
	case 3:
		goto C
	default:
		goto F
	case 32:
		a8 = g
		bT = f
		goto S
	case 33:
	}
	goto w
x:
	W = 0
	cn = m.G1
	if cn == 2 {
		goto ac
	}
	u = d
	X = 16874191
	v = W
	bg = W
	aw = W
ad:
	cx = m.G1
	if cx == 2 {
		goto ae
	}
	Y = W
af:
	cE = m.G1
	if cE == 0 {
		goto ag
	}
	w = bg
ah:
	cG = m.G1
	bh = 0
	if base.B2i32(cG == bh)|base.B2i32(Y == bh) != 0 {
		goto ai
	}
	Z = X
aj:
	cJ = m.G1
	if cJ == 0 {
		goto ak
	}
	x = v
	aa = aw
al:
	cM = m.G1
	if x != 0 {
		goto am
	}
	bi = 1
an:
	if bi != 0 {
		goto ao
	}
	az = x
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
ar:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(Y == 2) != 0 {
		goto as
	}
at:
	cV = m.G1
	if cV == 0 {
		goto au
	}
i:
	c7 = m.G1
	if c7 == 1 {
		q = g
		r = f
		s = 0
		goto a
	}
	goto y
ac:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(t)))
	ct = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = cs
	X = cw
	v = ct
	bg = cu
	aw = cv
	goto ad
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aD
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aC
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	goto i
ae:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	Y = cD
	goto af
ag:
	cF = m.G0
	ax = cF - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = v
	w = ax
	goto ah
ai:
	m.StepsLeft = b - 1
	cH = Fn5802(m, X, v)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aA = X
		aB = v
		aC = aw
		aD = 0
		goto e
	}
	Z = cH
	goto aj
ak:
	cK = *(*int32)(unsafe.Add(a, uint32(u)+256))
	cL = *(*int32)(unsafe.Add(a, _consts[3]))
	x = cL
	aa = cK
	goto al
am:
	bi = cM
	goto an
ao:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Y == 1) != 0 {
		goto av
	}
	ay = x
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
ay:
	az = ay
	goto ap
av:
	m.StepsLeft = b - 1
	cO = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	bj = 1
	cP = m.G1
	if cP == bj {
		aA = Z
		aB = x
		aC = aa
		aD = bj
		goto e
	}
	ay = cO
	goto aw
ax:
	*(*int32)(unsafe.Add(a, _consts[3])) = ay
	goto ay
aq:
	*(*int32)(unsafe.Add(a, uint32(w))) = Z
	goto ar
as:
	bk = 1
	m.StepsLeft = b - 1
	cT = Fn6978(m, aa, az, bk, w)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == bk {
		aA = Z
		aB = az
		aC = aa
		aD = 2
		goto e
	}
	goto at
au:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(u)+240)))
	cX = cW | 4096
	*(*uint16)(unsafe.Add(a, uint32(u)+240)) = uint16(cX)
	m.G0 = w + 16
	goto i
A:
	ab = 0
	da = m.G1
	if da == 2 {
		goto az
	}
	A = d
	ac = 16898507
	B = ab
	bl = ab
	aE = ab
aA:
	dk = m.G1
	if dk == 2 {
		goto aB
	}
	ad = ab
aC:
	dr = m.G1
	if dr == 0 {
		goto aD
	}
	C = bl
aE:
	dt = m.G1
	bm = 0
	if base.B2i32(dt == bm)|base.B2i32(ad == bm) != 0 {
		goto aF
	}
	ae = ac
aG:
	dw = m.G1
	if dw == 0 {
		goto aH
	}
	D = B
	af = aE
aI:
	dz = m.G1
	if D != 0 {
		goto aJ
	}
	bn = 1
aK:
	if bn != 0 {
		goto aL
	}
	aH = D
aM:
	dE = m.G1
	if dE == 0 {
		goto aN
	}
aO:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(ad == 2) != 0 {
		goto aP
	}
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
j:
	bq = 1
	dU = m.G1
	if dU == bq {
		q = g
		r = f
		s = bq
		goto a
	}
	goto B
az:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+12))
	di = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = df
	ac = dj
	B = dg
	bl = dh
	aE = di
	goto aA
f:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aL
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = A
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aK
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	goto j
aB:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	ad = dq
	goto aC
aD:
	ds = m.G0
	aF = ds - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = B
	C = aF
	goto aE
aF:
	m.StepsLeft = b - 1
	du = Fn5802(m, ac, B)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		aI = ac
		aJ = B
		aK = aE
		aL = 0
		goto f
	}
	ae = du
	goto aG
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(A)+256))
	dy = *(*int32)(unsafe.Add(a, _consts[3]))
	D = dy
	af = dx
	goto aI
aJ:
	bn = dz
	goto aK
aL:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(ad == 1) != 0 {
		goto aS
	}
	aG = D
aT:
	dD = m.G1
	if dD == 0 {
		goto aU
	}
aV:
	aH = aG
	goto aM
aS:
	m.StepsLeft = b - 1
	dB = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dC = m.G1
	if dC == bo {
		aI = ae
		aJ = D
		aK = af
		aL = bo
		goto f
	}
	aG = dB
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[3])) = aG
	goto aV
aN:
	*(*int32)(unsafe.Add(a, uint32(C))) = ae
	goto aO
aP:
	bp = 1
	m.StepsLeft = b - 1
	dG = Fn6978(m, af, aH, bp, C)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bp {
		aI = ae
		aJ = aH
		aK = af
		aL = 2
		goto f
	}
	goto aQ
aR:
	dJ = int32(*(*uint16)(unsafe.Add(a, uint32(A)+240)))
	dK = dJ | 4096
	*(*uint16)(unsafe.Add(a, uint32(A)+240)) = uint16(dK)
	m.G0 = C + 16
	goto j
D:
	ag = 0
	dX = m.G1
	if dX == 2 {
		goto aW
	}
	G = d
	ah = 16890622
	H = ag
	br = ag
	aM = ag
aX:
	d7 = m.G1
	if d7 == 2 {
		goto aY
	}
	ai = ag
aZ:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	I = br
a1:
	eg = m.G1
	bs = 0
	if base.B2i32(eg == bs)|base.B2i32(ai == bs) != 0 {
		goto a2
	}
	aj = ah
a3:
	ej = m.G1
	if ej == 0 {
		goto a4
	}
	J = H
	ak = aM
a5:
	em = m.G1
	if J != 0 {
		goto a6
	}
	bt = 1
a7:
	if bt != 0 {
		goto a8
	}
	aP = J
a9:
	er = m.G1
	if er == 0 {
		goto ba
	}
bb:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(ai == 2) != 0 {
		goto bc
	}
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
k:
	eH = m.G1
	if eH == 1 {
		q = g
		r = f
		s = 2
		goto a
	}
	goto E
aW:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 20
	d1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = d2
	ah = d6
	H = d3
	br = d4
	aM = d5
	goto aX
g:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = aT
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aS
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 20
	goto k
aY:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ai = ed
	goto aZ
a0:
	ef = m.G0
	aN = ef - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = H
	I = aN
	goto a1
a2:
	m.StepsLeft = b - 1
	eh = Fn5802(m, ah, H)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aQ = ah
		aR = H
		aS = aM
		aT = 0
		goto g
	}
	aj = eh
	goto a3
a4:
	ek = *(*int32)(unsafe.Add(a, uint32(G)+256))
	el = *(*int32)(unsafe.Add(a, _consts[3]))
	J = el
	ak = ek
	goto a5
a6:
	bt = em
	goto a7
a8:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(ai == 1) != 0 {
		goto bf
	}
	aO = J
bg:
	eq = m.G1
	if eq == 0 {
		goto bh
	}
bi:
	aP = aO
	goto a9
bf:
	m.StepsLeft = b - 1
	eo = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	bu = 1
	ep = m.G1
	if ep == bu {
		aQ = aj
		aR = J
		aS = ak
		aT = bu
		goto g
	}
	aO = eo
	goto bg
bh:
	*(*int32)(unsafe.Add(a, _consts[3])) = aO
	goto bi
ba:
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	goto bb
bc:
	bv = 1
	m.StepsLeft = b - 1
	et = Fn6978(m, ak, aP, bv, I)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == bv {
		aQ = aj
		aR = aP
		aS = ak
		aT = 2
		goto g
	}
	goto bd
be:
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(G)+240)))
	ex = ew | 4096
	*(*uint16)(unsafe.Add(a, uint32(G)+240)) = uint16(ex)
	m.G0 = I + 16
	goto k
G:
	o = 0
	eK = m.G1
	if eK == 2 {
		goto bj
	}
	aU = d
	bw = o
	bx = o
	by = o
	bz = o
bk:
	eU = m.G1
	if eU == 2 {
		goto bl
	}
	aV = o
bm:
	e1 = m.G1
	if e1 == 0 {
		goto bn
	}
	aW = bw
	al = bx
	am = by
	N = bz
	bC = o
bo:
	e4 = m.G1
	if e4 == 0 {
		goto bp
	}
bq:
	e9 = m.G1
	bD = 0
	if base.B2i32(e9 == bD)|base.B2i32(aV == bD) != 0 {
		goto br
	}
	bE = am
bs:
	an = bE
l:
	fc = m.G1
	if fc == 0 {
		goto bt
	}
bu:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(aV == 1) != 0 {
		goto bv
	}
bw:
	p = al
b:
	ff = m.G1
	if ff == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fp = m.G1
	if fp == 1 {
		q = g
		r = f
		s = 3
		goto a
	}
	j = bI
	goto H
bj:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 20
	eO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(L)))
	eQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(L)+16))
	aU = eP
	bw = eT
	bx = eQ
	by = eS
	bz = eR
	goto bk
n:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = bH
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aU
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bG
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aW
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	bI = 0
	goto m
bl:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aV = e0
	goto bm
bn:
	e2 = m.G0
	bA = e2 - 16
	m.G0 = bA
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = int32(uint32(e3)>>8) & 127
	aW = bB
	al = 0
	am = 16897772
	N = bA
	bC = bB - 14
	goto bo
bp:
	switch bC {
	case 0, 1, 25, 28, 32, 33:
		p = al
		goto b
	default:
	case 22, 23:
		goto by
	case 24:
		goto bz
	case 26:
		goto bA
	case 27:
		goto bB
	case 99:
		an = am
		goto l
	case 100:
		goto bC
	}
	goto bq
bC:
	an = 16894198
	goto l
bB:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = e8
	goto b
bA:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = e7
	goto b
bz:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	p = e6
	goto b
by:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = e5
	goto b
br:
	m.StepsLeft = b - 1
	fa = Fn4220(m, aW)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		bG = am
		bH = 0
		goto n
	}
	bE = fa
	goto bs
bt:
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn940(m, aU, 16809059, N)
	a = m.M
	b = m.StepsLeft
	bF = 1
	fe = m.G1
	if fe == bF {
		bG = an
		bH = bF
		goto n
	}
	goto bw
bx:
	m.G0 = N + 16
	bI = p
	goto m
I:
	ao = f
	goto J
K:
	if ao != 0 {
		au = j
		av = ao
		goto d
	}
	aX = base.B2i32(j == 0)
	if j == 0 {
		au = j
		av = aX
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	bK = base.B2i32(bJ&32512 != 20224)
	if bJ&32512 != 20224 {
		au = bK
		av = aX
		goto d
	}
	aY = bK
	aZ = aX
	goto L
M:
	ap = 0
	ft = m.G1
	if ft == 2 {
		goto bD
	}
	Q = d
	aq = 16832042
	R = ap
	bL = ap
	a0 = ap
bE:
	fD = m.G1
	if fD == 2 {
		goto bF
	}
	ar = ap
bG:
	fK = m.G1
	if fK == 0 {
		goto bH
	}
	S = bL
bI:
	fM = m.G1
	bM = 0
	if base.B2i32(fM == bM)|base.B2i32(ar == bM) != 0 {
		goto bJ
	}
	as = aq
bK:
	fP = m.G1
	if fP == 0 {
		goto bL
	}
	T = R
	at = a0
bM:
	fS = m.G1
	if T != 0 {
		goto bN
	}
	bN = 1
bO:
	if bN != 0 {
		goto bP
	}
	a3 = T
bQ:
	fX = m.G1
	if fX == 0 {
		goto bR
	}
bS:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(ar == 2) != 0 {
		goto bT
	}
bU:
	f1 = m.G1
	if f1 == 0 {
		goto bV
	}
o:
	gd = m.G1
	if gd == 1 {
		q = aY
		r = aZ
		s = 4
		goto a
	}
	goto N
bD:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 20
	fx = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	fz = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(P)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(P)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = fy
	aq = fC
	R = fz
	bL = fA
	a0 = fB
	goto bE
h:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = a7
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(U))) = Q
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a6
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	goto o
bF:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	ar = fJ
	goto bG
bH:
	fL = m.G0
	a1 = fL - 16
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = R
	S = a1
	goto bI
bJ:
	m.StepsLeft = b - 1
	fN = Fn5802(m, aq, R)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		a4 = aq
		a5 = R
		a6 = a0
		a7 = 0
		goto h
	}
	as = fN
	goto bK
bL:
	fQ = *(*int32)(unsafe.Add(a, uint32(Q)+256))
	fR = *(*int32)(unsafe.Add(a, _consts[3]))
	T = fR
	at = fQ
	goto bM
bN:
	bN = fS
	goto bO
bP:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(ar == 1) != 0 {
		goto bW
	}
	a2 = T
bX:
	fW = m.G1
	if fW == 0 {
		goto bY
	}
bZ:
	a3 = a2
	goto bQ
bW:
	m.StepsLeft = b - 1
	fU = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	bO = 1
	fV = m.G1
	if fV == bO {
		a4 = as
		a5 = T
		a6 = at
		a7 = bO
		goto h
	}
	a2 = fU
	goto bX
bY:
	*(*int32)(unsafe.Add(a, _consts[3])) = a2
	goto bZ
bR:
	*(*int32)(unsafe.Add(a, uint32(S))) = as
	goto bS
bT:
	bP = 1
	m.StepsLeft = b - 1
	fZ = Fn6978(m, at, a3, bP, S)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == bP {
		a4 = as
		a5 = a3
		a6 = at
		a7 = 2
		goto h
	}
	goto bU
bV:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+240)))
	f3 = f2 | 4096
	*(*uint16)(unsafe.Add(a, uint32(Q)+240)) = uint16(f3)
	m.G0 = S + 16
	goto o
O:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = c
	gx = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = gy
	bY = e
	goto aa
Q:
	bS = bQ
	goto R
T:
	gz = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = gz
	bU = c + a8
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	gA = *(*int64)(unsafe.Add(a, uint32(bV)+4))
	*(*int64)(unsafe.Add(a, uint32(n))) = gA
	a9 = bU
	ba = bV
	goto U
V:
	m.StepsLeft = b - 1
	gi = Fn857(m, d, ba, e, n)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		q = a9
		r = ba
		s = 5
		goto a
	}
	bW = gi
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW
	gB = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = gB
	goto c
Y:
	bX = e
	goto Z
ab:
	m.G0 = n + 16
	m.StepsLeft = b
	return bY
}
func Fn874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, at, au, av, aw, ax, c, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, p, d, J, K, L, N, O, P, Q, R, aI, aJ, aK, aL, aM int32
	var aN, aO, u, aP, S, v, w, aQ, aR, T, U, V, W, X, Y, Z int32
	var g, k, h, l, aa, x, aS, aT, aU, i, q, aV, ab, y, aW, ac int32
	var aX, aY, z, aZ, a0, a1, a2, ad, a3, A, a4, a5, r, a6, a7, ae int32
	var af, ag, ah, ai, aj, a8, B, n, j, C, D, o, ak, E, F, G int32
	var al, H, am, an, s, a9, t, ao, ba, ap, I, aq, bb, ar, as, bc int32
	var bd, be, bf, bg, bh, e, bi, bj, bk int32
	f = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	p = l0
	d = l1
	J = f
	K = f
	L = f
	N = f
	O = f
	P = f
	Q = f
	R = f
f:
	aI = m.G1
	if aI == 2 {
		goto g
	}
	u = f
h:
	aP = m.G1
	if aP == 0 {
		goto i
	}
	v = K
	w = R
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	V = v
	W = L
	X = N
	Y = O
l:
	Z = J
	g = V
	k = W
	h = X
	l = Y
	aa = P
	x = Q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS == 0 {
		goto n
	}
	i = Z
	q = aa
o:
	aV = m.G1
	if q != 0 {
		goto p
	}
	ab = 1
q:
	y = 0
	aW = m.G1
	if base.B2i32(aW == y)|base.B2i32(u == y) != 0 {
		goto r
	}
	ac = y
s:
	if ac != 0 {
		goto t
	}
	z = q
u:
	aZ = m.G1
	if aZ|l == 0 {
		goto v
	}
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(u == 1) != 0 {
		goto w
	}
	A = i
x:
	a4 = m.G1
	if a4 != 0 {
		goto y
	}
	if A == 0 {
		goto z
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	r = *(*int32)(unsafe.Add(a, uint32(g)+32))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	if r == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = a5
	ae = r
	af = 1
B:
	ag = ae
	ah = l
	ai = x
	aj = af
C:
	a8 = m.G1
	if a8 == 0 {
		goto D
	}
a:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 40
	ax = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = ay
	d = aH
	J = aA
	K = az
	L = aB
	N = aC
	O = aD
	P = aE
	Q = aF
	R = aG
	goto f
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = as
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 40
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
	u = aO
	goto h
i:
	S = *(*int32)(unsafe.Add(a, uint32(p)+116))
	v = base.B2i32(S <= 0)
	w = S
	goto j
k:
	if v != 0 {
		goto a
	}
	if d == 0 {
		goto F
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&32512 == 11008 {
		goto G
	}
	U = d
H:
	V = d
	W = U
	X = d
	Y = 0
	goto l
F:
	m.StepsLeft = b
	return 0
G:
	T = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if T == 0 {
		goto a
	}
	U = T
	goto H
n:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+24))
	i = aU
	q = base.B2i32(aT&128 == 0)
	goto o
p:
	ab = aV
	goto q
r:
	ac = ab
	goto s
t:
	m.StepsLeft = b - 1
	aX = Fn896(m, i, w)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		ar = q
		as = 0
		goto b
	}
	z = aX
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = g
	ah = i
	ai = a0
	aj = 0
	goto C
w:
	m.StepsLeft = b - 1
	a2 = Fn895(m, p, l, i)
	a = m.M
	b = m.StepsLeft
	ad = 1
	a3 = m.G1
	if a3 == ad {
		ar = z
		as = ad
		goto b
	}
	A = a2
	goto x
y:
	ae = g
	af = A
	goto B
z:
	m.StepsLeft = b
	return 0
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a6&32512 != 16384 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a7&-32513 | 16128
	m.StepsLeft = b
	return d
D:
	n = aj
	C = ag
	o = k
	E = h
	G = ah
	H = ai
	B = n
	j = C
	D = o
	ak = E
	F = G
	al = H
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 0 {
		goto I
	}
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = base.B2i32(s&32512 != 11008)
	if s&32512 != 11008 {
		ap = a9
		I = D
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if t == 0 {
		aq = F
		goto J
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = base.B2i32(uint32(int32(uint32(ao)>>8)&127-63) <= 1)
	if uint32(int32(uint32(ao)>>8)&127-63) <= 1 {
		ap = ba
		I = t
		goto d
	}
	aq = 0
J:
	n = 0
	o = t
	G = aq
	H = s
	B = n
	D = o
	F = G
	al = H
	goto c
K:
	n = 1
	C = an
	o = 0
	E = j
	B = n
	j = C
	D = o
	ak = E
	goto c
I:
	am = int32(uint32(al)>>8) & 127
	if base.B2i32(am != 64)&base.B2i32(am != 43) != 0 {
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if an != 0 {
		goto K
	}
	goto a
d:
	if I != 0 {
		Z = ap
		g = j
		k = I
		h = ak
		l = F
		aa = z
		x = s
		goto m
	}
	goto a
E:
	m.StepsLeft = b
	return d
}
func Fn1101(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, bJ, bK, bL, bM, bN, j, bO, bP, bQ, bR, bS, s, ab, ac, t int32
	var aA, bT, f, bU, bV, bW, bX, bY, bZ, b0, k, b1, aB, u, b2, b3 int32
	var b4, b5, b6, v, b7, b8, b9, ca, d, g, l, aC, cb, cc, cd, ce int32
	var cf, cg, ch, ad, ci, h, cj, ck, aD, aE, aF, w, x, cl, ae, aG int32
	var cm, aH, cn, co, cp, aI, cq, aJ, y, z, cr, cs, af, ct, aK, cu int32
	var cv, aL, aM, aN, aO, cw, cx, cy, cz, cA, cB, A, cC, cD, cE, aP int32
	var cF, b, cG, aQ, B, C, cH, aR, aS, cI, D, n, E, cJ, aT, ag int32
	var ah, F, aU, aV, aW, G, aX, H, e, I, ai, aY, aZ, aj, a0, a1 int32
	var ak, al, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cK, bc, bd, be int32
	var cL, bf, bg, cM, cN, bh, cO, bi, cP, cQ, bj, cR, cS, cT, cU, bk int32
	var cV, cW, bl, cX, cY, cZ, c0, bm, bn, c1, c2, o, J, p, am, an int32
	var bo, c3, c4, bp, q, K, L, N, c5, ao, c6, c7, c8, c9, da, O int32
	var db, dc, dd, de, P, ap, bq, br, df, dg, dh, di, dj, dk, dl, bs int32
	var dm, dn, do, aq, ar, dp, bt, dq, dr, bu, ds, dt, du, dv, dw, dx int32
	var dy, Q, dz, dA, dB, bv, bw, dC, R, dD, dE, S, dF, dG, dH, dI int32
	var dJ, dK, bx, dL, dM, as, T, dN, dO, dP, dQ, dR, dS, dT, at, dU int32
	var by, dV, dW, au, dX, dY, bz, dZ, bA, bB, d0, d1, d2, d3, d4, d5 int32
	var bC, d6, d7, d8, d9, av, aw, ax, U, ay, ea, bD, bE, bF, bG, bH int32
	var eb, ec, az, ed, ee, ef, V, W, X, Y, Z, aa, eg, eh, ei, ej int32
	var ek, el, r, em, en, eo int32
	var bI int64
	_ = dY
	i = 0
	bJ = m.G1
	if bJ == 2 {
		goto l
	}
	s = l0
	ab = i
	ac = i
	t = i
	aA = i
m:
	bT = m.G1
	if bT != 0 {
		goto n
	}
	f = 2
o:
	bU = m.G1
	if bU == 2 {
		goto p
	}
	k = i
q:
	b1 = m.G1
	aB = 0
	if base.B2i32(b1 == aB)|base.B2i32(k == aB) != 0 {
		goto r
	}
	b = s
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	B = ab
	C = ac
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
	D = B
	n = C
	E = t
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	q = D
	K = n
	L = f
	N = E
y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	R = L
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
	S = b
C:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
E:
	av = S
	aw = q
	ax = K
	U = R
	ay = N
d:
	ea = m.G1
	if ea == 0 {
		goto F
	}
	bD = av
	bE = aw
	bF = ax
	bG = U
	bH = ay
G:
	eb = m.G1
	if eb == 0 {
		goto H
	}
	az = bD
I:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	ef = m.G1
	if ef == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = aa
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 20
	m.StepsLeft = c
	return 0
l:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 20
	bN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	s = bO
	ab = bP
	ac = bQ
	t = bR
	aA = bS
	goto m
n:
	f = aA
	goto o
p:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	k = b0
	goto q
r:
	u = 0
	b2 = m.G1
	if b2 == 2 {
		goto M
	}
	d = s
	g = 17280060
	l = u
	aC = u
N:
	cb = m.G1
	if cb == 2 {
		goto O
	}
	ad = u
P:
	ci = m.G1
	if ci != 0 {
		goto Q
	}
	h = base.B2i32(d == 0)
R:
	cj = m.G1
	if cj == 0 {
		goto S
	}
	aF = u
	w = l
	x = h
T:
	cl = m.G1
	if cl == 0 {
		goto U
	}
V:
	cm = m.G1
	aH = 0
	if base.B2i32(cm == aH)|base.B2i32(ad == aH) != 0 {
		goto W
	}
X:
	co = m.G1
	if co == 0 {
		goto Y
	}
Z:
	cp = m.G1
	if cp == 0 {
		goto aa
	}
	y = w
	z = x
c:
	cr = m.G1
	if cr == 0 {
		goto ab
	}
	af = g
ac:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ad == 1) != 0 {
		goto ad
	}
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		V = s
		W = ab
		X = ac
		Y = f
		Z = t
		aa = 0
		goto a
	}
	b = aP
	goto s
M:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 16
	b6 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = b7
	g = b8
	l = ca
	aC = b9
	goto N
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = aO
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aM
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	aP = 0
	goto e
O:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ad = ch
	goto P
Q:
	h = aC
	goto R
S:
	if h != 0 {
		y = l
		z = h
		goto c
	}
	if d&3 != 0 {
		y = l
		z = h
		goto c
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if ck&31 != 12 {
		y = l
		z = h
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aE = aD & -2
	aF = aE
	w = aD
	x = aE
	goto T
U:
	ae = aF
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if g == ae {
		goto Z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aG != 0 {
		ae = aG
		goto ag
	}
	goto V
W:
	m.StepsLeft = c - 1
	Fn2371(m, x, g)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aL = g
		aM = w
		aN = x
		aO = 0
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aI = d + 20
	if w&1 != 0 {
		goto ah
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cq
ai:
	aP = aJ
	goto e
ah:
	aJ = aI
	goto ai
ab:
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	af = cs
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn2372(m, d, af)
	a = m.M
	c = m.StepsLeft
	aK = 1
	cu = m.G1
	if cu == aK {
		aL = af
		aM = y
		aN = z
		aO = aK
		goto f
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = aQ
	C = base.B2i32(aQ == 2)
	goto u
v:
	if C != 0 {
		bD = b
		bE = B
		bF = C
		bG = f
		bH = t
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	aR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR & -2
	aS = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = base.B2i32(cI <= aS)
	n = aS
	E = aR
	goto w
x:
	if D != 0 {
		av = b
		aw = D
		ax = n
		U = f
		ay = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	aT = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + aT
	*(*int32)(unsafe.Add(a, uint32(b))) = E | aT
	ag = b + 16
	ah = 0
	F = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if F <= ah {
		goto g
	}
	aU = F & 3
	aV = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aW = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if 4 <= uint32(F) {
		goto aj
	}
	a0 = ah
ak:
	a1 = a0 << 2
	ak = aW + a1
	al = a1 + aV
	a2 = aU
al:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a3 = -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3
	*(*int32)(unsafe.Add(a, uint32(al))) = a3
	a4 = 4
	a5 = a2 - 1
	if a5 != 0 {
		ak = ak + a4
		al = al + a4
		a2 = a5
		goto al
	}
g:
	a6 = 4
	a7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if a7 == 0 {
		goto am
	}
	if a6 <= a7 {
		goto an
	}
	bb = b + 24
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = 16
	m.StepsLeft = c - 1
	bd = Fn8212(m, cK, bc)
	a = m.M
	c = m.StepsLeft
	if bd == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd
	be = b + 28
	cL = *(*int32)(unsafe.Add(a, uint32(be)))
	m.StepsLeft = c - 1
	bf = Fn8212(m, cL, bc)
	a = m.M
	c = m.StepsLeft
	if bf == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
ao:
	*(*int32)(unsafe.Add(a, uint32(ag))) = a6
an:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 1
	bh = 0
ap:
	if bh != 0 {
		goto aq
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cQ != 1 {
		goto ar
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = cU
as:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	o = bk
	J = cW
at:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	am = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if am < o {
		av = b
		aw = o
		ax = J
		U = f
		ay = p
		goto d
	}
	if J < am {
		goto au
	}
	an = am
av:
	bo = p + 16
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if c3&32 != 0 {
		goto aw
	}
	bp = bo
ax:
	q = an - o
	K = an
	L = bp + o
	N = p
	goto y
aj:
	G = 0
	aX = ah
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	H = G + aW
	e = -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	I = G + aV
	*(*int32)(unsafe.Add(a, uint32(I))) = e
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(H+ai))) = e
	*(*int32)(unsafe.Add(a, uint32(I+ai))) = e
	aY = 8
	*(*int32)(unsafe.Add(a, uint32(H+aY))) = e
	*(*int32)(unsafe.Add(a, uint32(I+aY))) = e
	aZ = 12
	*(*int32)(unsafe.Add(a, uint32(H+aZ))) = e
	*(*int32)(unsafe.Add(a, uint32(I+aZ))) = e
	aj = aX + ai
	if F&2147483644 != aj {
		G = G + 16
		aX = aj
		goto ay
	}
	if aU == 0 {
		goto g
	}
	a0 = aj
	goto ak
h:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	o = bn + bm
	J = c2 + bn
	goto at
ar:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY - cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = c0
	goto h
b:
	bg = b + 24
	cM = *(*int32)(unsafe.Add(a, uint32(bg)))
	m.StepsLeft = c - 1
	Fn8210(m, cM)
	a = m.M
	c = m.StepsLeft
	cN = *(*int32)(unsafe.Add(a, uint32(b+28)))
	m.StepsLeft = c - 1
	Fn8210(m, cN)
	a = m.M
	c = m.StepsLeft
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(bg))) = bI
	*(*int64)(unsafe.Add(a, uint32(ag))) = bI
	bh = -5
	goto ap
am:
	a8 = 16
	m.StepsLeft = c - 1
	a9 = Fn8209(m, a8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+24))) = a9
	m.StepsLeft = c - 1
	ba = Fn8209(m, a8)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b+28))) = ba
	if a9 == 0 {
		goto b
	}
	if ba != 0 {
		goto ao
	}
	goto b
aq:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if cP != 0 {
		bk = bi
		goto as
	}
	bm = bi
	goto h
au:
	an = J
	goto av
aw:
	c4 = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = c4
	goto ax
z:
	ao = 0
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	P = L
	ap = q
	bq = ao
	br = ao
aA:
	df = m.G1
	if df == 2 {
		goto aB
	}
	bs = ao
aC:
	dm = m.G1
	if dm == 0 {
		goto aD
	}
	aq = bq
	ar = br
aE:
	dp = m.G1
	bt = 0
	if base.B2i32(dp == bt)|base.B2i32(bs == bt) != 0 {
		goto aF
	}
	bu = P
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bw = 1
	dC = m.G1
	if dC == bw {
		V = b
		W = q
		X = K
		Y = L
		Z = N
		aa = bw
		goto a
	}
	R = bv
	goto A
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	dc = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	de = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = db
	ap = dc
	bq = de
	br = dd
	goto aA
aI:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aq
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	bv = 0
	goto i
aB:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bs = dl
	goto aC
aD:
	dn = *(*int32)(unsafe.Add(a, _consts[4]))
	do = *(*int32)(unsafe.Add(a, _consts[5]))
	aq = do
	ar = dn
	goto aE
aF:
	m.StepsLeft = c - 1
	dq = Fn5881(m, aq, P, ap, ar)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aI
	}
	bu = dq
	goto aG
aH:
	bv = bu
	goto i
B:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	S = dE
	goto C
D:
	dG = m.G1
	if dG == 2 {
		goto aJ
	}
	as = R
	T = S
aK:
	dN = m.G1
	if dN == 2 {
		goto aL
	}
	at = 0
aM:
	dU = m.G1
	by = 0
	if base.B2i32(dU == by)|base.B2i32(at == by) != 0 {
		goto aN
	}
	au = T
aO:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(at == 1) != 0 {
		goto aP
	}
j:
	d9 = m.G1
	if d9 == 1 {
		V = S
		W = q
		X = K
		Y = R
		Z = N
		aa = 2
		goto a
	}
	goto E
aJ:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bx)))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	as = dL
	T = dM
	goto aK
k:
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = bB
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 4
	d5 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = as
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = bA
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 8
	goto j
aL:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	at = dT
	goto aM
aN:
	m.StepsLeft = c - 1
	dV = Fn1919(m, T)
	a = m.M
	c = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bA = T
		bB = 0
		goto k
	}
	au = dV
	goto aO
aP:
	m.StepsLeft = c - 1
	dY = Fn1948(m, as, au)
	a = m.M
	c = m.StepsLeft
	bz = 1
	dZ = m.G1
	if dZ == bz {
		bA = au
		bB = bz
		goto k
	}
	goto j
F:
	m.StepsLeft = c
	return U
H:
	ec = *(*int32)(unsafe.Add(a, _consts[6]))
	az = ec
	goto I
J:
	m.StepsLeft = c - 1
	Fn2345(m, az, 16794769, 0)
	a = m.M
	c = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		V = az
		W = bE
		X = bF
		Y = bG
		Z = bH
		aa = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var N, ab, O, b, ac, ad, ae, af, p, aW, aX, aY, aZ, a0, a1, a2 int32
	var q, a3, P, ag, ah, ai, a4, aj, u, i, e, v, j, a5, ak, al int32
	var w, r, a6, am, a7, an, a8, a9, ao, ba, bb, ap, x, g, bc, aq int32
	var bd, ar, be, bf, as, bg, s, y, k, t, bh, at, bi, bj, bk, bl int32
	var bm, au, bn, bo, z, av, bp, Q, bq, br, bs, bt, bu, bv, bw, bx int32
	var aw, by, bz, R, bA, ax, bB, bC, S, bD, bE, bF, bG, bH, bI, ay int32
	var bJ, bK, bL, az, aA, bM, A, bN, B, bO, bP, bQ, T, bR, bS, aB int32
	var U, l, V, W, X, Y, bT, n, bU, aC, bV, aD, bW, aE, bX, o int32
	var C, bY, bZ, D, Z, aa, aF, b0, b1, b2, aG, aH, b3, E, F, G int32
	var H, I, J, K, L, b4, b5, b6, b7, b8, b9, f, ca, cb, cc int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	N = l0
	ab = l1
	O = l2
	b = l3
	ac = h
	ad = h
	ae = h
	af = h
	p = h
g:
	aW = m.G1
	if aW == 2 {
		goto h
	}
	q = h
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	u = ab
	i = ac
	e = ad
	v = ae
	j = af
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	w = u
	r = v
m:
	a6 = m.G1
	if r != 0 {
		goto n
	}
	am = 1
o:
	if am != 0 {
		goto p
	}
	x = w
	g = i
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	s = x
	y = r
	k = j
	t = p
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	A = g
u:
	bN = m.G1
	if bN != 0 {
		goto v
	}
	B = y + t
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 2) != 0 {
		goto x
	}
	T = e
y:
	bR = m.G1
	if bR == 0 {
		goto z
	}
	aB = A
A:
	U = s
	l = aB
	V = T
	W = B
	X = k
	Y = t
c:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	D = U
	Z = b
	aa = l
	aF = V
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
	aG = D
E:
	aH = aG
F:
	b3 = m.G1
	if b3 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 36
	aM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = aN
	ab = aV
	O = aO
	b = aP
	ac = aQ
	ad = aR
	ae = aS
	af = aT
	p = aU
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = L
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = K
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 36
	m.StepsLeft = c
	return 0
h:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	q = a2
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ag = P + 16
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if ai&8192 != 0 {
		goto H
	}
	aj = ag
I:
	u = ai
	i = P
	e = aj
	v = base.B2i32(ah == 0)
	j = ah
	goto k
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	aj = a4
	goto I
l:
	if v != 0 {
		U = u
		l = i
		V = e
		W = v
		X = j
		Y = p
		goto c
	}
	ak = 127
	al = int32(uint32(u)>>22) & ak
	w = al
	r = base.B2i32(al != ak)
	goto m
n:
	am = a6
	goto o
p:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(q == an) != 0 {
		goto J
	}
	ao = w
K:
	ba = m.G1
	if ba != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = bb
M:
	x = ao
	g = ap
	goto q
J:
	m.StepsLeft = c - 1
	a8 = Fn1919(m, i)
	a = m.M
	c = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		E = w
		F = b
		G = i
		H = e
		I = r
		J = j
		K = p
		L = 0
		goto a
	}
	ao = a8
	goto K
L:
	ap = i
	goto M
r:
	aq = *(*int32)(unsafe.Add(a, _consts[7]))
	bd = base.B2i32(aq == x)
	if aq == x {
		U = bd
		l = g
		V = e
		W = r
		X = j
		Y = p
		goto c
	}
	ar = g + 16
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if be&32 != 0 {
		goto N
	}
	as = ar
O:
	bg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = -1
	y = as
	k = e + j
	t = bg
	goto s
N:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bf
	goto O
t:
	at = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	z = g
	av = at
Q:
	bp = m.G1
	if bp != 0 {
		goto R
	}
	Q = 0
S:
	bq = m.G1
	br = m.G1
	if br == 2 {
		goto T
	}
	aw = at
U:
	if base.B2i32(bq == 0)|base.B2i32(aw == 0) != 0 {
		goto V
	}
	R = z
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = 1
	bM = m.G1
	if bM == aA {
		E = s
		F = b
		G = g
		H = e
		I = y
		J = k
		K = t
		L = aA
		goto a
	}
	A = az
	goto u
Y:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Q
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	az = 0
	goto d
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	bo = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z = bn
	av = bo
	goto Q
R:
	Q = av
	goto S
T:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aw = bx
	goto U
V:
	m.StepsLeft = c - 1
	by = Fn1919(m, z)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Y
	}
	R = by
	goto W
X:
	if R < 0 {
		S = Q
		goto e
	}
	ax = R & 16777215
	bB = *(*int32)(unsafe.Add(a, _consts[8]))
	if bB <= ax {
		S = 0
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[9])))
	S = bC
e:
	az = S
	goto d
v:
	B = y
	goto w
x:
	m.StepsLeft = c - 1
	bP = Fn5463(m, A, e, k, B)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		E = s
		F = b
		G = A
		H = e
		I = B
		J = k
		K = t
		L = 2
		goto a
	}
	T = bP
	goto y
z:
	if T != k {
		aH = s
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = bS
	goto A
B:
	n = l + 16
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	aC = bU & 8192
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if bV == 1 {
		goto Z
	}
	if aC == 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = aE
	C = aE + bX
b:
	bY = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = C
	Z = o + bZ
	aa = bY + o
	aF = o
	goto C
Z:
	if aC == 0 {
		o = n
		C = n
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	o = aD
	C = aD
	goto b
aa:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = n
	C = n + bW
	goto b
D:
	m.StepsLeft = c - 1
	b1 = Fn5489(m, N, D, aa, Z, O)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		E = D
		F = Z
		G = aa
		H = aF
		I = W
		J = X
		K = Y
		L = 3
		goto a
	}
	aG = b1
	goto E
G:
	m.StepsLeft = c
	return aH
}
func Fn1149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var y, n, z, o, p, A, B, C, c, q, D, i, E, r, F, G int32
	var H, s, I, J, b, j, K, d, t, L, N, O, P, g, Q, R int32
	var S, T, U, u, V, k, v, W, X, Y, Z, aa, h, e, l, ab int32
	var ac, w, x, ad, ae, f, af, ag, ah, ai int32
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y != 3 {
		b = l3
		goto b
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if n == 0 {
		b = l3
		goto b
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(z)
	o = n & 127
	p = o << 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if A != 2 {
		goto f
	}
	c = l3
g:
	q = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
	i = p + 17282400 - 65
	if l2 != q {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 142 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r == 222 {
		goto h
	}
	if r != 223 {
		goto a
	}
	if 4 < uint32((o-74)&255) {
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	s = 2
	I = H + s
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(I)
	return c + s - l3
b:
	j = 1
	switch l2 - j {
	case 0:
		h = l1
		e = 0
		l = j
		goto c
	case 1:
		goto i
	default:
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aa != 142 {
		goto d
	}
	h = l1 + 1
	e = 3
	l = j
c:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ab != e {
		goto j
	}
	f = b
k:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ag = af & 127
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(ag)
	if l != 0 {
		goto l
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	ai = ah & 127
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(ai)
	return f + 2 - l3
f:
	B = 66
	*(*uint8)(unsafe.Add(a, uint32(l3)+2)) = uint8(B)
	C = 9243
	*(*uint16)(unsafe.Add(a, uint32(l3))) = uint16(C)
	c = l3 + 3
	goto g
a:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(J)
	b = c + 2
	goto b
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	G = F + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(G)
	return c + 2 - l3
d:
	h = l1
	e = 2
	l = 0
	goto c
i:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 142 {
		goto d
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if uint32((d+49)&255) < 17 {
		goto e
	}
	if uint32((d+95)&255) < 21 {
		goto e
	}
	if 4 < uint32((d+59)&255) {
		goto m
	}
e:
	t = d << 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L != 2 {
		goto n
	}
	g = b
o:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Q)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t+17282400-321))))
	*(*uint8)(unsafe.Add(a, uint32(g)+1)) = uint8(R)
	return g + 2 - l3
m:
	if 224 <= uint32(d) {
		goto p
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(d)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Z = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	return b - l3
n:
	N = 66
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(N)
	O = 9243
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(O)
	P = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(P)
	g = b + 3
	goto o
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S != 3 {
		goto q
	}
	k = b
	v = d
r:
	W = v & 127
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(W)
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+2)) = uint8(X)
	return k + 1 - l3
q:
	T = 73
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(T)
	U = 10267
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(U)
	u = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	k = b + u
	v = V
	goto r
j:
	ac = 27
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ac)
	w = 3
	x = e << (uint(w) % 32)
	ad = int32(base.Ui32(int32(1229062210)) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ad)
	ae = int32(base.Ui32(int32(673447976)) >> (uint(x) % 32))
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
	f = b + w
	goto k
l:
	return f + 1 - l3
}
func Fn1235(m *base.Module, l0 int32, l1 int32) int32 {
	k := m.StepsLeft
	if k < 0 {
		k = base.StepsOut(m, k)
	}
	a := m.M
	var j, R, S, T, U, V, g, W, X, Y, Z, aa, ab, ac, ad, d int32
	var f, x, y, z, A, B, C, ae, af, ag, ah, ai, aj, ak, D, al int32
	var r, c, am, an, E, l, ao, ap, F, G, H, o, I, J, K, s int32
	var h, t, u, n, p, aq, ar, as, v, at, L, au, av, N, aw, ax int32
	var ay, b, az, aA, q, O, w, P, e, aB, aC, aD, aE, aF, aG, aH int32
	var i, aI, aJ, aK int32
	var Q int64
	j = 0
	R = m.G1
	if R == 2 {
		goto c
	}
	d = l0
	f = l1
	x = j
	y = j
	z = j
	A = j
	B = j
	C = j
d:
	ae = m.G1
	if ae == 2 {
		goto e
	}
	D = j
f:
	al = m.G1
	if al == 0 {
		goto g
	}
	r = x
	c = C
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	s = f
	h = r
	t = y
	u = z
	n = A
	p = B
j:
	aq = m.G1
	if aq == 0 {
		goto k
	}
	v = u
l:
	at = m.G1
	L = 0
	if base.B2i32(at == L)|base.B2i32(D == L) != 0 {
		goto m
	}
n:
	av = m.G1
	if av == 0 {
		goto o
	}
b:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	P = c
q:
	e = P
a:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 32
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+28))
	d = W
	f = X
	x = Y
	y = ad
	z = Z
	A = aa
	B = ab
	C = ac
	goto d
s:
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG + 4
	aH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 32
	m.StepsLeft = k
	return 0
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	D = ak
	goto f
g:
	r = base.B2i32(d == 0)
	c = -2
	goto h
i:
	if r != 0 {
		e = c
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if an == 0 {
		e = c
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if E == 0 {
		e = c
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l == 0 {
		e = c
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao != d {
		e = c
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 31 < uint32(ap-16180) {
		e = c
		goto a
	}
	if f < 0 {
		goto t
	}
	if uint32(f) < 48 {
		goto u
	}
	G = f
v:
	H = int32(uint32(f)>>4) + 5
	o = G
w:
	I = 8
	if o != 0 {
		goto x
	}
	J = 0
y:
	if J != 0 {
		e = c
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+56))
	s = K
	h = l
	t = E
	u = base.B2i32(K == 0)
	n = o
	p = H
	goto j
t:
	if uint32(f) < 4294967281 {
		e = c
		goto a
	}
	F = 0
	H = F
	o = F - f
	goto w
u:
	G = f & 15
	goto v
x:
	J = base.B2i32(uint32(I) <= uint32(o-I))
	goto y
k:
	if u == 0 {
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	goto b
B:
	as = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = as
	goto l
z:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+40))
	if ar != n {
		goto B
	}
	goto A
m:
	m.StepsLeft = k - 1
	m.T0[t].(func(*base.Module, int32, int32))(m, v, s)
	a = m.M
	k = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto s
	}
	goto n
o:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	aw = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aw == N {
		e = c
		goto a
	}
	goto b
p:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if ay == 0 {
		e = c
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if b == 0 {
		e = c
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az != d {
		e = c
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if 31 < uint32(aA-16180) {
		e = c
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if O != 0 {
		goto C
	}
D:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 32768
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 16180
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[12]))) = -4294967295
	w = b + 1332
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	P = q
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = O & 1
	goto D
r:
	m.StepsLeft = k
	return e
}
func Fn1397(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, am, an, ao, ap, aq, l, ar, as, at, au, b, L, N, O, av int32
	var aw, ax, ay, az, aA, aB, e, aC, aD, P, aE, C, aF, Q, aG, s int32
	var t, d, aH, aI, R, u, aJ, aK, aL, aM, aN, D, aO, aP, aQ, v int32
	var S, T, aR, aS, aT, aU, aV, aW, aX, U, aY, aZ, w, E, x, a0 int32
	var V, W, a1, a2, a3, a4, a5, a6, a7, a8, a9, F, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, X, G, Y, y, H, bj, Z, bk, bl, aa, g int32
	var z, bm, ab, bn, bo, ac, bp, n, o, bq, br, bs, ad, bt, ae, af int32
	var bu, ag, p, I, bv, ah, bw, bx, ai, by, A, B, bz, bA, bB, aj int32
	var bC, bD, bE, h, i, j, bF, bG, bH, bI, bJ, bK, q, bL, bM, bN int32
	var bO, J, bP, bQ, ak, al, K, f, k int64
	_ = a1
	r = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	b = l0
	L = r
	N = r
	O = r
	J = 0
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	e = r
g:
	aC = m.G1
	if aC == 0 {
		goto h
	}
	s = L
	t = N
	d = O
i:
	aH = m.G1
	if aH|t == 0 {
		goto j
	}
	aI = m.G1
	R = 0
	if base.B2i32(aI == R)|base.B2i32(e == R) != 0 {
		goto k
	}
	K = J
l:
	be = m.G1
	if be == 0 {
		goto m
	}
n:
	f = K
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	y = s
	H = t
q:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	g = y
	z = H
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	n = g
	o = z
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
A:
	ae = n
	af = o
B:
	bu = m.G1
	if bu == 0 {
		goto C
	}
	p = ae
	I = af
D:
	bv = m.G1
	if bv == 0 {
		goto E
	}
	A = p
	B = I
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
b:
	bD = m.G1
	if bD == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 24
	aq = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	as = *(*int32)(unsafe.Add(a, uint32(l)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l)+8))
	au = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bO = *(*int64)(unsafe.Add(a, uint32(l)+16))
	b = ar
	L = as
	N = at
	O = au
	J = bO
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = j
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = k
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	m.StepsLeft = c
	return
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aB
	goto g
h:
	aD = m.G0
	P = aD - 16
	m.G0 = P
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 2 {
		goto L
	}
	C = 0
M:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aF == 2 {
		goto N
	}
	Q = C | 16
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	s = Q
	t = base.B2i32(aG&4 == 0)
	d = P
	goto i
L:
	C = 8
	goto M
N:
	Q = C
	goto O
j:
	bP = *(*int64)(unsafe.Add(a, uint32(b)+96))
	f = bP
	goto o
k:
	u = 0
	aJ = m.G1
	if aJ == 2 {
		goto P
	}
	v = u
	S = u
	T = u
Q:
	aR = m.G1
	if aR == 2 {
		goto R
	}
	U = u
S:
	aY = m.G1
	if aY == 0 {
		goto T
	}
	E = S
	x = T
U:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(U == V) != 0 {
		goto V
	}
W:
	a3 = m.G1
	if a3 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bd = m.G1
	if bd == 1 {
		h = s
		i = t
		k = J
		j = 0
		goto a
	}
	K = al
	goto l
P:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 12
	aN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(D)))
	aP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	v = aO
	S = aQ
	T = aP
	goto Q
Y:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = W
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(F))) = v
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
	al = 0
	goto c
R:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	U = aX
	goto S
T:
	aZ = m.G0
	w = aZ - 16
	m.G0 = w
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	E = w + 8
	x = w
	goto U
V:
	W = 0
	m.StepsLeft = c - 1
	a1 = Fn8059(m, W, 1000000000, E)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto Y
	}
	goto W
X:
	bQ = *(*int64)(unsafe.Add(a, uint32(x)+8))
	ak = base.I64_div_u_s(bQ, int64(1000000000))
	if v != 0 {
		goto Z
	}
aa:
	m.G0 = x + 16
	al = ak
	goto c
Z:
	*(*int64)(unsafe.Add(a, uint32(v))) = ak
	goto aa
m:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	goto n
p:
	*(*uint32)(unsafe.Add(a, uint32(d)+10)) = uint32(f)
	*(*uint8)(unsafe.Add(a, uint32(d)+9)) = uint8(s)
	bg = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(bg)
	bh = 35615
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(bi)
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 9 {
		goto ab
	}
	G = 0
ac:
	if X == 1 {
		goto ad
	}
	Y = G
ae:
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(Y)
	y = d + 6
	H = G
	goto q
ab:
	G = 2
	goto ac
ad:
	Y = 4
	goto ae
r:
	m.StepsLeft = c - 1
	Fn1356(m, b, y, 10)
	a = m.M
	c = m.StepsLeft
	Z = 1
	bk = m.G1
	if bk == Z {
		h = y
		i = H
		k = f
		j = Z
		goto a
	}
	goto s
t:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	g = aa
	z = base.B2i32(aa == 2)
	goto u
v:
	if z != 0 {
		ae = g
		af = z
		goto B
	}
	ab = g + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bn&32 != 0 {
		goto af
	}
	ac = ab
ag:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = bp
	o = ac
	goto w
af:
	bo = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bo
	goto ag
x:
	m.StepsLeft = c - 1
	Fn1356(m, b, o, n)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		h = n
		i = o
		k = f
		j = 2
		goto a
	}
	goto y
z:
	ad = 1
	m.StepsLeft = c - 1
	Fn1356(m, b, 17887376, ad)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == ad {
		h = n
		i = o
		k = f
		j = 3
		goto a
	}
	goto A
C:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = ag
	I = base.B2i32(ag == 2)
	goto D
E:
	if I != 0 {
		goto b
	}
	ah = p + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if bw&32 != 0 {
		goto ah
	}
	ai = ah
ai:
	by = *(*int32)(unsafe.Add(a, uint32(p)+12))
	A = by
	B = ai
	goto F
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bx
	goto ai
G:
	m.StepsLeft = c - 1
	Fn1356(m, b, B, A)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		h = A
		i = B
		k = f
		j = 4
		goto a
	}
	goto H
I:
	aj = 1
	m.StepsLeft = c - 1
	Fn1356(m, b, 17887376, aj)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == aj {
		h = A
		i = B
		k = f
		j = 5
		goto a
	}
	goto b
J:
	bE = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bE | 256
	m.G0 = d + 16
	goto K
}
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, at, au, av, aw, ax, b, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, f, g, w, F, G, H, I, J, K, L, N, aJ, aK, aL int32
	var aM, aN, aO, aP, O, aQ, P, Q, x, R, h, aR, S, aS, l, T int32
	var aT, n, aU, y, U, V, W, X, Y, o, p, q, z, i, Z, aa int32
	var j, aV, ab, ac, aW, ad, aX, ae, aY, af, ag, ah, aZ, ai, a0, aj int32
	var a1, ak, r, A, a2, al, a3, a4, a5, a6, a7, s, a8, a9, ba, bb int32
	var t, B, C, D, bc, bd, be, bf, bg, bh, bi, bj, am, an, bk, bl int32
	var ao, bm, bn, bo, bp, bq, br, bs, u, bt, bu, bv, ap, bw, k, bx int32
	var by, E, aq, ar, bz, as, v, bA, bB, bC, bD, bE, bF, bG, c, bH int32
	var bI, bJ int32
	e = 0
	at = m.G1
	if at == 2 {
		goto c
	}
	f = l0
	g = l1
	w = l2
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
	N = e
d:
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	O = e
f:
	aQ = m.G1
	if aQ == 0 {
		goto g
	}
	x = w
	R = F
	h = I
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	W = x
	X = R
	Y = H
	o = J
	p = K
	q = L
	z = N
j:
	i = W
	Z = X
	aa = G
	j = Y
k:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aV = m.G1
	if aV == 0 {
		goto l
	}
	r = Z
	A = aa
m:
	a2 = m.G1
	al = 0
	if base.B2i32(a2 == al)|base.B2i32(O == al) != 0 {
		goto n
	}
	k = r
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	ar = k
q:
	bz = m.G1
	if bz != 0 {
		goto r
	}
	as = 10
s:
	v = as
a:
	bA = m.G1
	if bA == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 44
	ax = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(b)))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = ay
	g = aI
	w = az
	F = aA
	G = aB
	H = aC
	I = aD
	J = aE
	K = aF
	L = aG
	N = aH
	goto d
u:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = z
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 44
	m.StepsLeft = d
	return 0
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	O = aP
	goto f
g:
	P = m.G0
	Q = P - 16
	m.G0 = Q
	x = base.B2i32(w == 0)
	R = P
	h = Q
	goto h
i:
	if x == 0 {
		goto v
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if S&8192 != 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f+12)))
	l = aS
x:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T&8192 != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g+12)))
	n = aT
z:
	aU = base.B2i32(l < n)
	if l < n {
		goto A
	}
	y = n
B:
	if y <= 0 {
		goto C
	}
	U = 12
	V = 0
	W = V
	X = aU
	Y = V
	o = g + U
	p = f + U
	q = y
	z = f + 20
	goto j
v:
	v = 10
	goto a
w:
	l = int32(uint32(S)>>15) & 127
	goto x
y:
	n = int32(uint32(T)>>15) & 127
	goto z
A:
	y = l
	goto B
C:
	v = 10
	goto a
l:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = ab & 8192
	if ac != 0 {
		goto D
	}
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	ad = aW
E:
	if i < ad {
		goto F
	}
	af = 2
G:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = ag & 8192
	if ah != 0 {
		goto H
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	ai = aZ
I:
	if i < ai {
		goto J
	}
	ak = 2
K:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ak
	r = af
	A = h + 12
	goto m
D:
	ad = int32(uint32(ab)>>15) & 127
	goto E
F:
	if ac != 0 {
		goto L
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	ae = aX
M:
	aY = *(*int32)(unsafe.Add(a, uint32(ae+j)))
	af = aY
	goto G
L:
	ae = p
	goto M
H:
	ai = int32(uint32(ag)>>15) & 127
	goto I
J:
	if ah != 0 {
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aj = a0
O:
	a1 = *(*int32)(unsafe.Add(a, uint32(aj+j)))
	ak = a1
	goto K
N:
	aj = o
	goto O
n:
	a3 = m.G1
	if a3 == 2 {
		goto P
	}
	t = r
	B = 135
	C = 1
	D = A
Q:
	bc = m.G1
	bd = m.G1
	if bd == 2 {
		goto R
	}
	am = 0
S:
	if base.B2i32(bc == 0)|base.B2i32(am == 0) != 0 {
		goto T
	}
	ao = t
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		goto u
	}
	k = ap
	goto o
P:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+12))
	t = a8
	B = a9
	C = ba
	D = bb
	goto Q
W:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = D
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	ap = 0
	goto b
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	am = bj
	goto S
T:
	an = 1
	m.StepsLeft = d - 1
	bk = Fn7002(m, t, B, C, D, an)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == an {
		goto W
	}
	ao = bk
	goto U
V:
	ap = ao
	goto b
p:
	by = base.B2i32(k != 1)
	if k != 1 {
		v = k
		goto a
	}
	E = i + 1
	aq = base.B2i32(q != E)
	if q != E {
		i = E
		Z = aq
		aa = by
		j = j + 4
		goto k
	}
	ar = aq
	goto q
r:
	as = ar
	goto s
t:
	m.G0 = h + 16
	m.StepsLeft = d
	return v
}
func Fn1522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, h, n, d int32
	var N, o, i, av, aw, ax, ay, az, aA, aB, j, aC, aD, p, O, aE int32
	var A, P, F, B, G, aF, Q, aG, aH, R, H, I, f, aI, S, aJ int32
	var T, aK, C, e, aL, aM, U, aN, c, aO, D, aP, V, aQ, aR, E int32
	var aS, aT, J, k, q, r, s, aU, aV, aW, aX, W, X, Y, Z, aY int32
	var K, aa, ab, ac, aZ, ad, a0, ae, L, af, ag, ah, ai, a1, aj, a2 int32
	var a3, t, u, v, w, x, y, a4, a5, a6, a7, a8, a9, l, ba, bb int32
	var bc int32
	z = 0
	ak = m.G1
	if ak == 2 {
		goto c
	}
	h = l0
	n = l1
	d = l2
	N = z
	o = z
	i = z
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	j = z
f:
	aC = m.G1
	aD = m.G1
	if aD != 0 {
		goto g
	}
	p = base.B2i32(2 <= uint32(h))
h:
	if p != 0 {
		goto i
	}
	O = 1
j:
	if O != 0 {
		goto k
	}
	L = h
	af = n
	ag = p
	ah = o
	ai = i
l:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 4) != 0 {
		goto m
	}
n:
	a3 = m.G1
	if a3 == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+12))
	as = *(*int32)(unsafe.Add(a, uint32(g)+16))
	at = *(*int32)(unsafe.Add(a, uint32(g)+20))
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = ap
	n = au
	d = aq
	N = ar
	o = as
	i = at
	goto d
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 24
	m.StepsLeft = b
	return 0
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	j = aB
	goto f
g:
	p = N
	goto h
i:
	O = aC
	goto j
k:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	B = h
	G = n
q:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(j == Q) != 0 {
		goto r
	}
	R = p
s:
	H = B
	I = G
	f = R
b:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	C = H
	e = I
u:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	c = C
w:
	aO = m.G1
	if aO != 0 {
		goto x
	}
	D = base.B2i32(e <= 0)
y:
	aP = m.G1
	if aP == 0 {
		goto z
	}
	k = e
	q = f
	r = D
	s = i
A:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	W = k
	X = q
	Y = r
	Z = s
F:
	aY = m.G1
	if aY == 0 {
		goto G
	}
	L = c
	af = W
	ag = X
	ah = Y
	ai = Z
	goto l
p:
	if h == 0 {
		H = h
		I = n
		f = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	P = 0
	F = base.B2i32(A&1 == P)
	if F != P {
		B = A
		G = F
		goto q
	}
	H = A
	I = F
	f = A >> 1
	goto b
r:
	m.StepsLeft = b - 1
	aG = Fn4254(m, B)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		t = B
		u = G
		v = p
		w = o
		x = i
		y = 0
		goto a
	}
	R = aG
	goto s
t:
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S&8192 != 0 {
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	T = aJ
I:
	aK = *(*int32)(unsafe.Add(a, _consts[13]))
	C = aK
	e = T
	goto u
H:
	T = int32(uint32(S)>>15) & 127
	goto I
v:
	m.StepsLeft = b - 1
	aM = Fn1414(m, C, e)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		t = C
		u = e
		v = f
		w = o
		x = i
		y = U
		goto a
	}
	c = aM
	goto w
x:
	D = o
	goto y
z:
	if D != 0 {
		W = e
		X = f
		Y = D
		Z = i
		goto F
	}
	if f < 0 {
		goto J
	}
	aR = base.I32_rem_u_s(f, e)
	E = aR
K:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aS&32 != 0 {
		goto L
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	J = aT
M:
	k = e - E
	q = E
	r = J
	s = J + E<<2
	goto A
J:
	V = -1
	aQ = base.I32_rem_u_s(f^V, e)
	E = aQ ^ V + e
	goto K
L:
	J = d + 12
	goto M
B:
	m.StepsLeft = b - 1
	Fn1418(m, c, 0, k, s, c)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		t = c
		u = k
		v = q
		w = r
		x = s
		y = 2
		goto a
	}
	goto C
D:
	m.StepsLeft = b - 1
	Fn1418(m, c, k, q, r, c)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		t = c
		u = k
		v = q
		w = r
		x = s
		y = 3
		goto a
	}
	goto E
G:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = 8192
	ab = K & aa
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&aa != 0 {
		goto N
	}
	if ab != 0 {
		goto O
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ae = a0
P:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ae
	m.StepsLeft = b
	return c
N:
	if ab != 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ad = aZ
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = ac&-4161537 | ad<<15
	m.StepsLeft = b
	return c
Q:
	ad = int32(uint32(K)>>15) & 127
	goto R
O:
	ae = int32(uint32(K)>>15) & 127
	goto P
m:
	aj = 1
	m.StepsLeft = b - 1
	Fn6954(m, L, 0, aj)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == aj {
		t = L
		u = af
		v = ag
		w = ah
		x = ai
		y = 4
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1646(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, ap, aq, ar, as, at, h, au, av, aw, ax, ay, b, g, I, J int32
	var K, az, aA, aB, aC, aD, aE, aF, t, aG, aH, L, N, n, i, e int32
	var aI, O, P, u, v, w, aJ, x, Q, R, y, z, aK, S, aL, aM int32
	var d, aN, T, U, aO, aP, A, V, o, B, f, C, W, X, aQ, aR int32
	var p, q, aS, Y, r, j, aT, Z, aU, aa, aV, ab, ac, aW, ad, ae int32
	var af, D, E, F, s, aX, ag, G, ah, ai, aY, aZ, H, a0, aj, a1 int32
	var a2, ak, al, am, an, ao, a3, a4, a5, a6, a7, a8, k, a9, ba, bb int32
	l = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	b = l0
	g = l1
	I = l
	J = l
	K = l
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	t = l
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	n = I
	i = J
	e = K
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	y = n
	z = i
m:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(t == S) != 0 {
		goto n
	}
	d = y
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	p = d
	q = z
a:
	aS = m.G1
	if aS != 0 {
		goto q
	}
	Y = p - int32(uint32(base.I32_clz(q))>>3)
r:
	r = q
	j = Y
b:
	aT = m.G1
	if aT != 0 {
		goto s
	}
	if 5 <= uint32(j) {
		ag = b
		G = g
		ah = j
		ai = r
		goto t
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aU = base.B2i32(Z&64 == 0)
	if Z&64 == 0 {
		goto u
	}
	ab = b
	ac = b + 12
v:
	aW = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = ab
	ae = aU
	af = aW
w:
	D = ad
	E = ae
	F = r
	s = af
c:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	ag = D
	G = E
	ah = s
	ai = F
t:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	H = ag
z:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
B:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = au
	g = ay
	I = av
	J = aw
	K = ax
	goto g
d:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = ao
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	m.StepsLeft = c
	return 0
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	t = aF
	goto i
j:
	aH = m.G0
	L = aH - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	n = N
	i = N & 16384
	e = L
	goto k
l:
	if i == 0 {
		goto D
	}
	P = 0
	if n&16744448 == P {
		D = b
		E = g
		F = i
		s = P
		goto c
	}
	u = int32(uint32(n)>>13) & 2044
	v = *(*int32)(unsafe.Add(a, uint32(u+b+8)))
	if v == 0 {
		Q = u
		R = v
		goto e
	}
	p = u
	q = v
	goto a
e:
	y = Q
	z = R
	goto m
E:
	w = O << 2
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	x = *(*int32)(unsafe.Add(a, uint32(w+aJ-4)))
	if x != 0 {
		p = w
		q = x
		goto a
	}
	Q = w
	R = x
	goto e
D:
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if O != 0 {
		goto E
	}
	D = b
	E = g
	F = i
	s = 0
	goto c
n:
	m.StepsLeft = c - 1
	aL = Fn4451(m, b)
	a = m.M
	c = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		ak = b
		al = g
		am = y
		an = z
		ao = 0
		goto d
	}
	d = aL
	goto o
p:
	if d&1 != 0 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U&16384 == 0 {
		goto G
	}
	A = d + 12
	V = int32(uint32(U)>>15) & 511
H:
	o = A
	B = V<<2 + A
I:
	f = B
	C = o - B
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(f) <= uint32(o) {
		goto K
	}
	W = 4
	X = f - W
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if aQ == 0 {
		f = X
		C = C + W
		goto J
	}
K:
	if f == o {
		r = f
		j = 0
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f-4)))
	r = f
	j = 0 - (C + int32(uint32(base.I32_clz(aR))>>3))
	goto b
F:
	T = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d>>1 ^ T - T
	o = e + 12
	B = e + 16
	goto I
G:
	aO = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aP = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = aO
	V = aP
	goto H
q:
	Y = p
	goto r
s:
	ad = b
	ae = g
	af = j
	goto w
u:
	aa = b + 16
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = aa
	ac = aV
	goto v
x:
	m.G0 = e + 16
	m.StepsLeft = c
	return s
y:
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	aZ = *(*int32)(unsafe.Add(a, _consts[14]))
	H = aZ
	goto z
A:
	m.StepsLeft = c - 1
	Fn2345(m, H, 16943575, e)
	a = m.M
	c = m.StepsLeft
	aj = 1
	a1 = m.G1
	if a1 == aj {
		ak = H
		al = G
		am = ah
		an = ai
		ao = aj
		goto d
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, aE, aF, aG, aH, aI, r, aJ, aK, aL, aM, aN, g, s, h, ab int32
	var ac, aO, aP, aQ, aR, aS, aT, aU, d, aV, aW, ad, w, x, aX, N int32
	var ae, O, aY, af, ag, aZ, a0, y, a1, z, a2, a3, ah, a4, P, a5 int32
	var t, A, a6, a7, u, a8, a9, ba, Q, bb, bc, bd, ai, aj, e, f int32
	var be, ak, B, bf, R, bg, bh, bi, bj, bk, p, bl, bm, bn, bo, bp int32
	var bq, S, C, D, E, al, am, br, bs, bt, bu, bv, bw, bx, T, by int32
	var bz, U, an, bA, bB, bC, F, G, V, bD, ao, ap, bE, bF, i, bG int32
	var bH, aq, H, I, W, bI, ar, as, at, bJ, au, av, aw, ax, bK, ay int32
	var bL, bM, az, aA, aB, aC, bN, bO, bP, bQ, bR, bS, q, bT, bU, bV int32
	var aD, bW, c, bX, J, bY, X, Y, bZ, b0, Z, b1, K, b2, b3, b4 int32
	var b5, aa, b6, b7, b8, b9, ca, j, k, l, n, o, cb, cc, cd, ce int32
	var cf, cg, v, ch, ci, cj int32
	L = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	g = l0
	s = l1
	h = l2
	ab = L
	ac = L
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	d = L
k:
	aV = m.G1
	if aV == 0 {
		goto l
	}
	w = ab
	x = ac
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	O = w
o:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(d == af) != 0 {
		goto p
	}
q:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	y = O
s:
	a1 = m.G1
	if a1 != 0 {
		goto t
	}
	z = 1
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	P = y
w:
	a5 = m.G1
	if a5 == 0 {
		aj = g
		e = z
		f = P
		goto x
	}
	t = z
	A = P
y:
	a6 = m.G1
	if a6 == 0 {
		goto z
	}
	u = g
A:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	Q = A
C:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 3) != 0 {
		goto D
	}
	ai = t
E:
	aj = u
	e = ai
	f = Q
x:
	be = m.G1
	if be == 0 {
		goto F
	}
	B = aj
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	c = B
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
	J = h
K:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	Y = J
M:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	Z = Y
e:
	b1 = m.G1
	if b1 == 0 {
		goto P
	}
	K = Z
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
S:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
c:
	b5 = m.G1
	if b5 != 0 {
		goto U
	}
	aa = base.B2i32(c == 0)
V:
	b6 = m.G1
	if b6 == 0 {
		goto W
	}
X:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 7) != 0 {
		goto Y
	}
b:
	ca = m.G1
	if ca == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aJ
	s = aN
	h = aK
	ab = aL
	ac = aM
	goto i
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = o
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	m.StepsLeft = b
	return 0
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	d = aU
	goto k
l:
	aW = m.G0
	ad = aW - 16
	m.G0 = ad
	w = base.B2i32(g <= 0)
	x = ad
	goto m
n:
	if w != 0 {
		ae = w
		goto aa
	}
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	switch g - 1 {
	case 0:
		y = N
		goto s
	case 1:
		t = s
		A = N
		goto y
	default:
		ae = N
	}
aa:
	O = ae
	goto o
p:
	ag = 1
	m.StepsLeft = b - 1
	Fn6954(m, g, ag, 2)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == ag {
		j = g
		k = s
		l = h
		n = O
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = s
	goto u
v:
	m.StepsLeft = b - 1
	a3 = Fn1863(m, y)
	a = m.M
	b = m.StepsLeft
	ah = 1
	a4 = m.G1
	if a4 == ah {
		j = g
		k = z
		l = h
		n = y
		o = ah
		goto a
	}
	P = a3
	goto w
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = a7
	goto A
B:
	m.StepsLeft = b - 1
	a9 = Fn1863(m, A)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = u
		k = t
		l = h
		n = A
		o = 2
		goto a
	}
	Q = a9
	goto C
D:
	m.StepsLeft = b - 1
	bc = Fn1863(m, u)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		j = u
		k = t
		l = h
		n = Q
		o = 3
		goto a
	}
	ai = bc
	goto E
F:
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ak
	B = ak
	goto G
H:
	R = 0
	bg = m.G1
	if bg == 2 {
		goto ab
	}
	S = B
	C = h
	D = 14
	E = 20
	al = R
	am = R
ac:
	br = m.G1
	if br == 2 {
		goto ad
	}
	T = R
ae:
	by = m.G1
	if by == 0 {
		goto af
	}
	F = S
	G = al
	V = am
ag:
	bD = m.G1
	ao = 0
	if base.B2i32(bD == ao)|base.B2i32(T == ao) != 0 {
		goto ah
	}
	i = F
ai:
	bG = m.G1
	bH = m.G1
	if bH != 0 {
		goto aj
	}
	aq = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if i&3 != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H&31 != 26 {
		goto d
	}
	if H&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H & -131078
	as = H
	at = aq
ak:
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	au = as
	av = at
	aw = base.B2i32(bJ&64 == 0)
al:
	if aw != 0 {
		goto am
	}
	ax = 1
an:
	if ax != 0 {
		goto ao
	}
ap:
	bM = m.G1
	if bM == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bW = m.G1
	if bW == 1 {
		j = B
		k = e
		l = h
		n = f
		o = 4
		goto a
	}
	c = aD
	goto I
ab:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	S = bl
	C = bq
	D = bm
	E = bn
	al = bo
	am = bp
	goto ac
g:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aC
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = V
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	aD = 0
	goto f
ad:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	T = bx
	goto ae
af:
	bz = m.G0
	U = bz - 16
	m.G0 = U
	an = 12
	bA = *(*int32)(unsafe.Add(a, uint32(S+28)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA+an)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB+328)))
	F = bC
	G = U
	V = U + an
	goto ag
ah:
	ap = 1
	m.StepsLeft = b - 1
	bE = Fn2812(m, F, C, D, ap, E, V)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == ap {
		az = F
		aA = D
		aB = E
		aC = 0
		goto g
	}
	i = bE
	goto ai
aj:
	au = D
	av = E
	aw = C
	goto al
d:
	I = int32(uint32(aq-12) >> 2)
	W = 127
	bI = base.B2i32(uint32(I) < uint32(W))
	if uint32(I) < uint32(W) {
		goto ar
	}
	ar = W
as:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = ar<<19 | 1610612736
	as = bI
	at = I
	goto ak
ar:
	ar = I
	goto as
am:
	ax = bG
	goto an
ao:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(T == 1) != 0 {
		goto at
	}
au:
	goto ap
at:
	m.StepsLeft = b - 1
	Fn2813(m, i)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bL = m.G1
	if bL == ay {
		az = i
		aA = au
		aB = av
		aC = ay
		goto g
	}
	goto au
aq:
	m.G0 = G + 16
	aD = i
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	J = base.B2i32(f == 0)
	goto K
L:
	if J != 0 {
		Z = J
		goto e
	}
	X = f & 3
	if X != 0 {
		Z = X
		goto e
	}
	Y = X
	goto M
N:
	m.StepsLeft = b - 1
	Fn2819(m, c, f)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = c
		k = e
		l = Y
		n = f
		o = 5
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	K = base.B2i32(e == 0)
	goto Q
R:
	if K != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn2819(m, c, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = c
		k = e
		l = K
		n = f
		o = 6
		goto a
	}
	goto c
U:
	aa = e
	goto V
W:
	if aa != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b7&8 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		j = c
		k = aa
		l = K
		n = f
		o = 7
		goto a
	}
	goto b
Z:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn1912(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bz, bA, bB, bC, bD, R, bE, bF, h, az, bG, bH, bI, bJ, bK int32
	var bL, bM, k, bN, aA, aB, bO, aC, u, bP, aD, bQ, aE, bR, bS, bT int32
	var bU, bV, S, bW, bX, bY, c, v, aF, bZ, b0, b1, b2, b3, b4, b5 int32
	var T, b6, b7, w, b8, x, b9, aG, y, ca, U, i, aH, aI, aJ, aK int32
	var V, aL, aM, aN, W, aO, aP, cb, l, aQ, X, cc, aR, aS, cd, ce int32
	var e, cf, Y, cg, ch, ci, z, cj, aT, ck, cl, n, cm, aU, aV, aW int32
	var cn, co, cp, cq, cr, cs, Z, ct, cu, cv, aX, cw, aa, cx, d, cy int32
	var cz, cA, f, ab, cB, cC, ac, ad, aY, cD, aZ, a0, a1, ae, af, cE int32
	var ag, a2, A, a3, cF, a4, o, cG, a5, cH, a6, cI, cJ, cK, cL, cM int32
	var ah, cN, cO, ai, aj, cP, cQ, cR, cS, cT, cU, cV, cW, a7, ak, a8 int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, al, c5, c6, c7, a9, c8, c9, B int32
	var da, db, dc, dd, de, C, df, dg, dh, ba, bb, bc, di, dj, dk, dl int32
	var dm, dn, do, am, dp, dq, an, bd, dr, D, E, ao, ds, be, dt, du int32
	var g, dv, ap, dw, dx, dy, bf, dz, dA, bg, bh, bi, dB, dC, dD, dE int32
	var dF, dG, F, dH, dI, dJ, bj, dK, aq, dL, G, dM, H, dN, dO, dP int32
	var dQ, dR, p, dS, dT, dU, dV, dW, I, J, q, bk, bl, dX, dY, dZ int32
	var d0, d1, d2, d3, ar, d4, d5, as, bm, at, au, d6, bn, bo, d7, d8 int32
	var r, d9, av, ea, eb, bp, ec, ed, ee, bq, br, bs, bt, ef, eg, eh int32
	var ei, ej, ek, s, el, em, en, bu, eo, bv, ep, K, L, N, eq, er int32
	var es, et, eu, ev, aw, ew, ex, ey int32
	var ez, t, eA, eB, ax, eC, bw, bx, O, eD, ay, by, P float64
	var Q int64
	_ = cz
	j = 0
	bz = m.G1
	if bz == 2 {
		goto o
	}
	h = l0
	az = j
	t = float64(0)
p:
	bG = m.G1
	if bG == 2 {
		goto q
	}
	k = j
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	u = az
t:
	bP = m.G1
	aD = 0
	if u&base.B2i32(bP == aD) == aD {
		goto u
	}
	d = h
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
	o = u
x:
	cG = m.G1
	a5 = 0
	if o&base.B2i32(cG == a5) == a5 {
		goto y
	}
	G = d
	by = t
z:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
	bv = G
B:
	ep = m.G1
	if ep == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	bF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ez = *(*float64)(unsafe.Add(a, uint32(R)+8))
	h = bE
	az = bF
	t = ez
	goto p
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = N
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = K
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = L
	*(*float64)(unsafe.Add(a, uint32(aw)+8)) = P
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	m.StepsLeft = b
	return 0
q:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto r
s:
	aA = 47
	m.StepsLeft = b - 1
	aB = Fn8196(m, h, aA)
	a = m.M
	b = m.StepsLeft
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if bO == aA {
		goto D
	}
	aC = 0
E:
	u = base.B2i32(aC == 0)
	goto t
D:
	aC = aB
	goto E
u:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(k == aE) != 0 {
		goto F
	}
	aa = h
G:
	cx = m.G1
	if cx == 0 {
		goto H
	}
	d = aa
	goto v
F:
	bR = m.G1
	if bR == 2 {
		goto I
	}
	c = h
	v = j
	aF = j
J:
	bZ = m.G1
	if bZ == 2 {
		goto K
	}
	T = j
L:
	b6 = m.G1
	if b6 == 0 {
		goto M
	}
	X = aF
N:
	cc = m.G1
	aR = 0
	if base.B2i32(cc == aR)|base.B2i32(T == aR) != 0 {
		goto O
	}
	e = c
P:
	cf = m.G1
	if cf != 0 {
		goto Q
	}
	Y = base.B2i32(e == 0)
R:
	cg = m.G1
	if cg == 0 {
		goto S
	}
	z = e
T:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(T == 1) != 0 {
		goto U
	}
V:
	cl = m.G1
	if cl == 0 {
		goto W
	}
	n = z
b:
	cm = m.G1
	if cm == 0 {
		aX = n
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cw = m.G1
	if cw == 1 {
		K = h
		L = u
		P = t
		N = 0
		goto a
	}
	aa = aX
	goto G
I:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	bX = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(S)+4))
	c = bW
	v = bY
	aF = bX
	goto J
h:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aW
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 12
	aX = 0
	goto g
K:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	T = b5
	goto L
M:
	if c&3 == 0 {
		i = c
		goto c
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b7 == 0 {
		goto X
	}
	w = c + 1
	if w&3 == 0 {
		i = w
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if b8 == 0 {
		l = w
		goto d
	}
	x = c + 2
	if x&3 == 0 {
		i = x
		goto c
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b9 == 0 {
		l = x
		goto d
	}
	aG = 3
	y = c + aG
	if y&aG == 0 {
		i = y
		goto c
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ca == 0 {
		l = y
		goto d
	}
	U = c + 4
	if U&3 != 0 {
		l = U
		goto d
	}
	i = U
c:
	aH = i - 5
	aI = i - 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = 4
	aK = aH + aJ
	V = aI + aJ
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	aM = -2139062144
	if (16843008-aL|aL)&aM == aM {
		aH = aK
		aI = V
		goto Y
	}
	aN = aK
	W = V
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = 1
	aP = aN + aO
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cb != 0 {
		aN = aP
		W = W + aO
		goto Z
	}
	l = aP
d:
	aQ = l - c
aa:
	X = aQ + c
	goto N
X:
	aQ = 0
	goto aa
O:
	aS = 1
	m.StepsLeft = b - 1
	cd = Fn5266(m, c, X, v, aS)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aS {
		aU = c
		aV = v
		aW = 0
		goto h
	}
	e = cd
	goto P
Q:
	Y = v
	goto R
S:
	if Y != 0 {
		n = e
		goto b
	}
	if e&3 != 0 {
		n = e
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if ch&31 != 4 {
		n = e
		goto b
	}
	eA = *(*float64)(unsafe.Add(a, uint32(e+12)))
	if base.F64_eq(eA, float64(0)) != 0 {
		n = e
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, _consts[16]))
	z = ci
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16777914, 0)
	a = m.M
	b = m.StepsLeft
	aT = 1
	ck = m.G1
	if ck == aT {
		aU = z
		aV = Y
		aW = aT
		goto h
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b
	return aa
w:
	cz = 16902942
	cA = m.G0
	f = cA - 32
	m.G0 = f
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if ab != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	cC = Fn8196(m, d, base.I32_extend8_s(ab))
	a = m.M
	b = m.StepsLeft
	A = cC
f:
	m.G0 = f + 32
	a3 = A - d + d
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if cF != 0 {
		goto ad
	}
	a4 = 0
ae:
	o = base.B2i32(a4 == 0)
	goto x
af:
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(f))) = Q
	ac = 16902943
	ad = ab
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = f + int32(uint32(ad)>>3)&28
	cD = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(aY))) = int32(int64(cD) | int64(aZ<<(uint(ad)%32)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if a0 != 0 {
		ac = ac + aZ
		ad = a0
		goto ag
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		A = d
		goto f
	}
	ae = d
	af = a1
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f+int32(uint32(af)>>3)&28)))
	if int32(uint32(cE)>>(uint(af)%32))&1 != 0 {
		A = ae
		goto f
	}
	ag = ae + 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if a2 != 0 {
		ae = ag
		af = a2
		goto ah
	}
	A = ag
	goto f
ab:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if cB != 0 {
		goto af
	}
	goto ac
ad:
	a4 = a3
	goto ae
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 1) != 0 {
		goto ai
	}
	O = t
aj:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 2) != 0 {
		goto ak
	}
	aq = d
al:
	dL = m.G1
	if dL == 0 {
		goto am
	}
	G = aq
	by = O
	goto z
ai:
	a6 = 0
	cI = m.G1
	if cI == 2 {
		goto an
	}
	ai = d
	aj = a6
	ax = float64(0)
ao:
	cP = m.G1
	cQ = m.G1
	if cQ == 2 {
		goto ap
	}
	a7 = a6
aq:
	if base.B2i32(cP == 0)|base.B2i32(a7 == 0) != 0 {
		goto ar
	}
	bw = ax
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a9 = 1
	c8 = m.G1
	if c8 == a9 {
		K = d
		L = o
		P = t
		N = a9
		goto a
	}
	O = bx
	goto aj
an:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)))
	eB = *(*float64)(unsafe.Add(a, uint32(ah)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = cN
	aj = cO
	ax = eB
	goto ao
au:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = ak
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(al))) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*float64)(unsafe.Add(a, uint32(al)+8)) = ax
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	bx = float64(0)
	goto i
ap:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	a7 = cW
	goto aq
ar:
	ak = 0
	a8 = 1
	m.StepsLeft = b - 1
	eC = Fn4460(m, ai, ak, aj, a8, ak)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a8 {
		goto au
	}
	bw = eC
	goto as
at:
	bx = bw
	goto i
ak:
	B = 0
	da = m.G1
	if da == 2 {
		goto av
	}
	ay = O
	ba = B
	bb = B
	bc = B
aw:
	di = m.G1
	if di == 2 {
		goto ax
	}
	am = B
ay:
	dp = m.G1
	if dp == 0 {
		goto az
	}
	D = ba
	E = bb
	ao = bc
aA:
	ds = m.G1
	be = 0
	if base.B2i32(ds == be)|base.B2i32(am == be) != 0 {
		goto aB
	}
	g = D
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	ap = E
aE:
	dw = m.G1
	if dw == 0 {
		goto aF
	}
aG:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(am == 1) != 0 {
		goto aH
	}
e:
	dA = m.G1
	if dA == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dK = m.G1
	if dK == 1 {
		K = d
		L = o
		P = O
		N = 2
		goto a
	}
	aq = bj
	goto al
av:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 20
	de = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(de)))
	eD = *(*float64)(unsafe.Add(a, uint32(C)))
	df = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ay = eD
	ba = dh
	bb = df
	bc = dg
	goto aw
k:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = bi
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*float64)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ao
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 20
	bj = 0
	goto j
ax:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	am = do
	goto ay
az:
	dq = m.G0
	an = dq - 16
	m.G0 = an
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = bd
	dr = *(*int32)(unsafe.Add(a, _consts[19]))
	D = bd
	E = dr
	ao = an
	goto aA
aB:
	m.StepsLeft = b - 1
	dt = Fn2814(m, D, E, 4, 20)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bg = D
		bh = E
		bi = 0
		goto k
	}
	g = dt
	goto aC
aD:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = ay
	ap = base.B2i32(g == 0)
	goto aE
aF:
	if ap != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dx&8 != 0 {
		goto e
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6784(m, g)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dz = m.G1
	if dz == bf {
		bg = g
		bh = ap
		bi = bf
		goto k
	}
	goto e
aI:
	m.G0 = ao + 16
	bj = g
	goto j
am:
	m.StepsLeft = b
	return aq
A:
	H = 0
	dN = m.G1
	if dN == 2 {
		goto aJ
	}
	I = G
	J = 10
	q = H
	bk = H
	bl = H
aK:
	dX = m.G1
	if dX == 2 {
		goto aL
	}
	ar = H
aM:
	d4 = m.G1
	if d4 == 0 {
		goto aN
	}
	at = bk
	au = bl
aO:
	d6 = m.G1
	bn = 0
	if base.B2i32(d6 == bn)|base.B2i32(ar == bn) != 0 {
		goto aP
	}
	r = J
aQ:
	d9 = m.G1
	if d9 != 0 {
		goto aR
	}
	av = base.B2i32(q == 0)
aS:
	ea = m.G1
	if ea == 0 {
		goto aT
	}
aU:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(ar == 1) != 0 {
		goto aV
	}
aW:
	ed = m.G1
	if ed == 0 {
		goto aX
	}
l:
	ee = m.G1
	if ee == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eo = m.G1
	if eo == 1 {
		K = G
		L = o
		P = by
		N = 3
		goto a
	}
	bv = bu
	goto B
aJ:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 20
	dR = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	dT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	I = dS
	J = dW
	q = dT
	bk = dU
	bl = dV
	goto aK
n:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = bt
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = au
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	bu = 0
	goto m
aL:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ar = d3
	goto aM
aN:
	d5 = m.G0
	as = d5 - 16
	m.G0 = as
	if q != 0 {
		goto aZ
	}
	bm = as + 12
a0:
	at = as
	au = bm
	goto aO
aZ:
	bm = 0
	goto a0
aP:
	bo = 0
	m.StepsLeft = b - 1
	d7 = Fn1633(m, I, -1, au, bo, J, 7)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		br = J
		bs = q
		bt = bo
		goto n
	}
	r = d7
	goto aQ
aR:
	av = q
	goto aS
aT:
	if av != 0 {
		goto l
	}
	if r != 2 {
		goto l
	}
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2393(m, I)
	a = m.M
	b = m.StepsLeft
	bp = 1
	ec = m.G1
	if ec == bp {
		br = r
		bs = av
		bt = bp
		goto n
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	m.G0 = at + 16
	if r == 2 {
		goto a1
	}
	bq = r
a2:
	bu = bq
	goto m
a1:
	bq = 1
	goto a2
C:
	m.StepsLeft = b
	return bv
}
func Fn1965(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, j, aH, aI, aJ, aK, E, F, P, k, aL int32
	var aM, aN, aO, aP, aQ, aR, f, aS, aT, Q, c, aU, R, aV, aW, aX int32
	var aY, aZ, a0, a1, S, a2, a3, a4, a5, a6, a7, a8, T, a9, U, V int32
	var W, ba, X, l, bb, Y, bc, bd, Z, be, bf, bg, bh, bi, bj, aa int32
	var bk, bl, bm, bn, bo, ab, bp, n, bq, ac, br, G, e, bs, bt, o int32
	var bu, p, bv, g, bw, bx, by, bz, bA, q, bB, bC, bD, bE, r, ad int32
	var ae, af, bF, bG, bH, bI, bJ, bK, bL, ag, bM, bN, H, ah, ai, aj int32
	var ak, al, bO, s, bP, am, t, an, u, bQ, ao, bR, ap, aq, ar, as int32
	var at, bS, I, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, b1, v, b2 int32
	var b3, b4, av, b5, aw, b6, ax, ay, h, w, b7, i, b8, b9, ca, x int32
	var cb, cc, az, cd, aA, K, L, ce, cf, N, cg, ch, ci, cj, ck, y int32
	var cl, cm, O, cn, aB, co, cp, z, A, B, C, cq, cr, cs, ct, cu int32
	var cv, D, cw, cx, cy int32
	_ = ch
	d = 0
	aC = m.G1
	if aC == 2 {
		goto j
	}
	E = d
	F = d
	P = d
	k = d
k:
	aL = m.G1
	if aL == 2 {
		goto l
	}
	f = d
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	c = P
o:
	aU = m.G1
	R = 0
	if base.B2i32(aU == R)|base.B2i32(f == R) != 0 {
		goto p
	}
	n = F
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	G = E
	e = n
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	o = G
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	p = o
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	aw = p
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	h = aw
	w = k
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	i = w
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	x = h
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	aA = x
H:
	K = aA
	L = i
c:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	N = K
J:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
d:
	cj = m.G1
	if cj == 0 {
		goto L
	}
b:
	cp = m.G1
	if cp == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = aH
	F = aK
	P = aI
	k = aJ
	goto k
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = C
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 16
	m.StepsLeft = b
	return 0
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto m
n:
	aT = m.G0
	Q = aT - 16
	m.G0 = Q
	c = Q
	goto o
p:
	aV = m.G1
	if aV == 2 {
		goto N
	}
	S = 0
O:
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	T = d
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	l = S
S:
	bb = m.G1
	Y = 0
	if base.B2i32(bb == Y)|base.B2i32(T == Y) != 0 {
		goto T
	}
	Z = l
U:
	be = m.G1
	if be == 0 {
		ab = Z
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G1
	if bp == 1 {
		z = E
		A = F
		B = k
		C = 0
		goto a
	}
	n = ab
	goto q
N:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	S = a1
	goto O
V:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + aa
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = l
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + aa
	ab = 0
	goto e
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	T = a8
	goto Q
R:
	U = *(*int32)(unsafe.Add(a, _consts[20]))
	if U != 0 {
		goto W
	}
	V = 18818372
	*(*int32)(unsafe.Add(a, _consts[20])) = V
	W = V
X:
	ba = *(*int32)(unsafe.Add(a, uint32(W)))
	if ba != 0 {
		goto Y
	}
	X = 16901462
Z:
	l = X
	goto S
W:
	W = U
	goto X
Y:
	X = 16918903
	goto Z
T:
	m.StepsLeft = b - 1
	bc = Fn1920(m, l)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto V
	}
	Z = bc
	goto U
r:
	if n < 0 {
		goto aa
	}
	ac = n
ab:
	br = *(*int32)(unsafe.Add(a, _consts[21]))
	G = br
	e = ac
	goto s
aa:
	ac = 1
	goto ab
t:
	if G != 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, _consts[22]))
	o = bt
	goto u
v:
	if o != 0 {
		aw = o
		goto z
	}
	p = c + 8
	goto w
x:
	g = 0
	bw = m.G1
	if bw == 2 {
		goto ac
	}
	r = p
	ad = g
	ae = g
	af = g
ad:
	bF = m.G1
	if bF == 2 {
		goto ae
	}
	ag = g
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	am = g
	t = ad
	an = ae
	u = af
ah:
	bQ = m.G1
	if bQ == 0 {
		goto ai
	}
	J = an
aj:
	bT = m.G1
	au = 0
	if base.B2i32(bT == au)|base.B2i32(ag == au) != 0 {
		goto ak
	}
f:
	bV = m.G1
	if bV == 0 {
		goto al
	}
g:
	av = 1
	b5 = m.G1
	if b5 == av {
		z = p
		A = e
		B = k
		C = av
		goto a
	}
	goto y
ac:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+12))
	r = bB
	ad = bE
	ae = bC
	af = bD
	goto ad
am:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = t
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	goto g
ae:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ag = bL
	goto af
ag:
	bN = m.G0
	H = bN - 16
	m.G0 = H
	ah = *(*int32)(unsafe.Add(a, _consts[24]))
	ai = *(*int32)(unsafe.Add(a, _consts[22]))
	if ai != 0 {
		s = ai
		goto h
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	ak = 0
	al = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if al == ak {
		s = ak
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al+12)))
	s = bO
h:
	bP = *(*int32)(unsafe.Add(a, uint32(ah+44)))
	am = base.B2i32(s != bP)
	t = H
	an = s
	u = ah
	goto ah
ai:
	if am == 0 {
		goto an
	}
	aq = *(*int32)(unsafe.Add(a, _consts[22]))
	if aq != 0 {
		I = aq
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ar
	as = 0
	at = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	if at == as {
		I = as
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(at+12)))
	I = bS
i:
	J = I
	goto aj
an:
	ao = u + 48
	bR = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bR + 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	goto f
ak:
	m.StepsLeft = b - 1
	Fn7437(m, J, u, r)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto am
	}
	goto f
al:
	m.G0 = t + 16
	goto g
A:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ax
	ay = *(*int32)(unsafe.Add(a, _consts[23]))
	h = ay
	w = base.B2i32(ay == ax)
	goto B
C:
	if w != 0 {
		K = h
		L = w
		goto c
	}
	i = c + 12
	goto D
E:
	m.StepsLeft = b - 1
	b9 = Fn5818(m, h, 16864505, i)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		z = h
		A = e
		B = i
		C = 2
		goto a
	}
	x = b9
	goto F
G:
	cc = base.B2i32(x == 0)
	if x == 0 {
		K = cc
		L = i
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cd = base.B2i32(0 <= az)
	if 0 <= az {
		goto d
	}
	aA = cd
	goto H
I:
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	N = cf
	goto J
K:
	m.StepsLeft = b - 1
	ch = Fn5826(m, N, 16864505, e)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		z = N
		A = e
		B = L
		C = 3
		goto a
	}
	goto d
L:
	*(*int32)(unsafe.Add(a, _consts[21])) = 1
	ck = *(*int32)(unsafe.Add(a, _consts[22]))
	if ck != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[24]))
	cl = *(*int32)(unsafe.Add(a, uint32(y+184)))
	cm = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if cl == cm {
	}
	O = y + 48
	cn = *(*int32)(unsafe.Add(a, uint32(O)))
	aB = cn - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = aB
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aB
	co = *(*int32)(unsafe.Add(a, uint32(O)))
	if co == 0 {
		goto ao
	}
ap:
	goto b
ao:
	*(*int32)(unsafe.Add(a, uint32(y+44))) = 0
	goto ap
M:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bS, bT, bU, bV, bW, g, bX, bY, bZ, b0, b1, b2, b3, l, h int32
	var aL, Y, aM, Z, F, b4, b5, b6, b7, b8, b9, ca, i, cb, aN, aO int32
	var aa, n, cc, aP, ab, cd, ce, cf, cg, ch, ac, ci, cj, ck, d, ad int32
	var aQ, cl, cm, cn, co, cp, cq, cr, aR, cs, ct, aS, o, cu, aT, aU int32
	var cv, cw, e, cx, cy, cz, ae, aV, af, aW, aX, aY, aZ, a0, p, a1 int32
	var a2, a3, a4, cA, cB, cC, cD, cE, cF, ag, cG, cH, cI, a5, cJ, c int32
	var cK, a6, ah, cL, ai, a7, aj, a8, cM, G, cN, ak, cO, cP, a9, cQ int32
	var ba, cR, bb, cS, f, H, cT, cU, cV, cW, cX, cY, bc, cZ, c0, I int32
	var al, c1, c2, c3, c4, c5, c6, c7, c8, bd, c9, da, be, db, dc, dd int32
	var de, df, dg, dh, bf, di, dj, dk, bg, bh, dl, q, dm, dn, r, do int32
	var dp, dq, dr, ds, dt, bi, du, dv, J, am, dw, dx, dy, dz, dA, dB int32
	var dC, dD, bj, dE, dF, bk, dG, dH, dI, dJ, dK, dL, dM, bl, dN, dO int32
	var dP, bm, dQ, B, dR, bn, an, dS, K, dT, dU, dV, dW, dX, s, dY int32
	var dZ, d0, d1, d2, d3, ao, L, ap, C, aq, bo, d4, d5, d6, d7, d8 int32
	var d9, ea, ar, eb, ec, j, as, N, at, D, ed, bp, au, ee, bq, br int32
	var ef, eg, av, eh, bs, aw, ax, ei, ej, bt, ek, bu, el, bv, bw, bx int32
	var by, em, en, eo, ep, eq, er, t, es, et, eu, bz, ev, bA, ew, bB int32
	var ay, ex, az, bC, aA, bD, ey, O, ez, aB, eA, eB, bE, eC, bF, eD int32
	var aC, bG, aD, E, P, eE, eF, Q, eG, bH, eH, eI, eJ, eK, eL, bI int32
	var eM, eN, R, bJ, eO, eP, eQ, eR, eS, eT, eU, bK, eV, eW, S, T int32
	var eX, bL, eY, eZ, bM, e0, e1, e2, e3, e4, e5, e6, bN, e7, e8, e9 int32
	var bO, fa, aE, fb, bP, fc, aF, aG, fd, fe, ff, fg, fh, fi, U, fj int32
	var fk, fl, fm, aH, aI, aJ, aK, fn, fo, fp, fq, fr, fs, ft, fu, bQ int32
	var bR, fv, fw, fx, fy, fz, fA, fB, fC, fD, V, fE, fF, fG, fH, fI int32
	var u, v, w, x, y, z, A, fJ, fK, fL, fM, fN, fO, k, fP, fQ int32
	var fR int32
	var W int64
	_ = fv
	X = 0
	bS = m.G1
	if bS == 2 {
		goto m
	}
	l = l0
	h = l1
	aL = l2
	Y = l3
	aM = l4
	Z = X
	F = X
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	i = X
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	aa = aL
	n = aM
r:
	cc = m.G1
	aP = 0
	if base.B2i32(cc == aP)|base.B2i32(i == aP) != 0 {
		goto s
	}
	c = aa
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	f = Y
	H = Z
v:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	q = H
x:
	dm = m.G1
	if dm == 0 {
		goto y
	}
	r = F
z:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	B = h
B:
	dR = m.G1
	if dR == 0 {
		goto C
	}
	an = l
D:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	bA = an
F:
	ew = m.G1
	if ew == 0 {
		goto G
	}
	aD = bA
	E = c
	P = f
H:
	eE = m.G1
	if eE == 0 {
		goto I
	}
	Q = aD
J:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aE = Q
L:
	fb = m.G1
	if fb == 0 {
		goto M
	}
	aF = aE
	aG = B
N:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
b:
	fI = m.G1
	if fI == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 28
	bW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bX
	h = b3
	aL = bY
	Y = bZ
	aM = b0
	Z = b1
	F = b2
	goto n
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = A
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = z
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 28
	m.StepsLeft = b
	return 0
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	i = ca
	goto p
q:
	aN = m.G0
	aO = aN - 16
	m.G0 = aO
	aa = aN
	n = aO
	goto r
s:
	ab = 0
	cd = m.G1
	if cd == 2 {
		goto Q
	}
	d = 4
	ad = ab
	aQ = ab
R:
	cl = m.G1
	if cl == 2 {
		goto S
	}
	aR = ab
T:
	cs = m.G1
	if cs == 0 {
		goto U
	}
	o = aQ
V:
	cu = m.G1
	aT = 0
	if base.B2i32(cu == aT)|base.B2i32(aR == aT) != 0 {
		goto W
	}
	e = ad
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cJ = m.G1
	if cJ == 1 {
		u = l
		v = h
		w = aa
		x = Y
		y = Z
		z = F
		A = 0
		goto a
	}
	c = a5
	goto t
Q:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	cj = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	d = ci
	ad = ck
	aQ = cj
	goto R
Z:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aU
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = o
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	a5 = 0
	goto c
S:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aR = cr
	goto T
U:
	ct = m.G0
	aS = ct - 16
	m.G0 = aS
	o = aS
	goto V
W:
	aU = 0
	m.StepsLeft = b - 1
	cv = Fn1414(m, aU, d)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto Z
	}
	e = cv
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cy&32 != 0 {
		goto aa
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ae = cz
ab:
	if d == 0 {
		goto d
	}
	aV = d & 7
	if aV == 0 {
		goto ac
	}
	af = ae
	aW = aV
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = 2
	aX = af + 4
	aY = aW - 1
	if aY != 0 {
		af = aX
		aW = aY
		goto ad
	}
	aZ = aX
	a0 = d & -8
ae:
	if uint32(d) < 8 {
		goto d
	}
	p = aZ
	a1 = a0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(p))) = W
	*(*int64)(unsafe.Add(a, uint32(p+24))) = W
	*(*int64)(unsafe.Add(a, uint32(p+16))) = W
	a2 = 8
	*(*int64)(unsafe.Add(a, uint32(p+a2))) = W
	a3 = a1 - a2
	if a3 != 0 {
		p = p + 32
		a1 = a3
		goto af
	}
d:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a4&8192 != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = d
ah:
	m.G0 = o + 16
	a5 = e
	goto c
aa:
	ae = e + 12
	goto ab
ac:
	aZ = ae
	a0 = d
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(e))) = a4&-4161537 | d<<15
	goto ah
u:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a6&2048 != 0 {
		goto ai
	}
	ah = 0
	cL = m.G0
	ai = cL - 16
	m.G0 = ai
	a7 = *(*int32)(unsafe.Add(a, _consts[22]))
	if a7 == ah {
		goto aj
	}
	G = a7
ak:
	if G != 0 {
		goto al
	}
am:
	ak = G
e:
	m.StepsLeft = b - 1
	cO = Fn2800(m, ak)
	a = m.M
	b = m.StepsLeft
	a9 = cO
an:
	m.StepsLeft = b - 1
	Fn2895(m, a9, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + 16
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	ba = cQ
ao:
	if ba&8192 != 0 {
		goto ap
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bb = cR
aq:
	cS = *(*int32)(unsafe.Add(a, _consts[25]))
	f = bb
	H = cS
	goto v
ai:
	ba = a6
	goto ao
ar:
	cP = *(*int32)(unsafe.Add(a, uint32(G+328)))
	a9 = cP
	goto an
aj:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aj
	if aj == 0 {
		ak = ah
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	if a8 == 0 {
		ak = ah
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(a8+12)))
	G = cM
	goto ak
al:
	cN = *(*int32)(unsafe.Add(a, _consts[26]))
	if cN == 0 {
		goto ar
	}
	goto am
ap:
	bb = c + 12
	goto aq
w:
	cU = m.G1
	if cU == 2 {
		goto as
	}
	I = h
	al = H
at:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	bd = 0
av:
	if base.B2i32(c1 == 0)|base.B2i32(bd == 0) != 0 {
		goto aw
	}
	be = I
ax:
	db = m.G1
	if db == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bh = 1
	dl = m.G1
	if dl == bh {
		u = l
		v = h
		w = c
		x = f
		y = H
		z = F
		A = bh
		goto a
	}
	q = bg
	goto x
as:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 8
	cY = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	I = cZ
	al = c0
	goto at
az:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = I
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = al
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	bg = 0
	goto f
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bd = c8
	goto av
aw:
	m.StepsLeft = b - 1
	c9 = Fn6838(m, I, al, 2)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto az
	}
	be = c9
	goto ax
ay:
	bg = be
	goto f
y:
	dn = *(*int32)(unsafe.Add(a, _consts[27]))
	r = dn
	goto z
A:
	dp = m.G1
	if dp == 2 {
		goto aA
	}
	J = h
	am = r
aB:
	dw = m.G1
	dx = m.G1
	if dx == 2 {
		goto aC
	}
	bj = 0
aD:
	if base.B2i32(dw == 0)|base.B2i32(bj == 0) != 0 {
		goto aE
	}
	bk = J
aF:
	dG = m.G1
	if dG == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dQ = m.G1
	if dQ == 1 {
		u = l
		v = h
		w = c
		x = f
		y = q
		z = r
		A = 2
		goto a
	}
	B = bm
	goto B
aA:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 8
	dt = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(bi)))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	J = du
	am = dv
	goto aB
aH:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = J
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = am
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 8
	bm = 0
	goto g
aC:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bj = dD
	goto aD
aE:
	m.StepsLeft = b - 1
	dE = Fn6838(m, J, am, 2)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		goto aH
	}
	bk = dE
	goto aF
aG:
	bm = bk
	goto g
C:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = l
	bn = f + 4
	*(*int64)(unsafe.Add(a, uint32(bn))) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	an = bn
	goto D
E:
	K = 0
	dT = m.G1
	if dT == 2 {
		goto aI
	}
	ao = q
	L = 3169
	ap = K
	C = 1362
	aq = c
	bo = K
aJ:
	d4 = m.G1
	if d4 == 2 {
		goto aK
	}
	ar = K
aL:
	eb = m.G1
	if eb == 0 {
		goto aM
	}
	N = ao
	at = ap
	D = bo
aN:
	ed = m.G1
	if N != 0 {
		goto aO
	}
	bp = 1
aP:
	au = 0
	ee = m.G1
	if base.B2i32(ee == au)|base.B2i32(ar == au) != 0 {
		goto aQ
	}
	bq = au
aR:
	if bq != 0 {
		goto aS
	}
	av = at
aT:
	eh = m.G1
	if eh == 0 {
		goto aU
	}
	aw = N
	ax = L
aV:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(ar == 1) != 0 {
		goto aW
	}
	bu = C
aX:
	el = m.G1
	if el == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ev = m.G1
	if ev == 1 {
		u = an
		v = B
		w = c
		x = f
		y = q
		z = r
		A = 3
		goto a
	}
	bA = bz
	goto F
aI:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 24
	dX = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(s)))
	dZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ao = dY
	L = dZ
	ap = d0
	C = d1
	aq = d2
	bo = d3
	goto aJ
i:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = by
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = D
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 24
	bz = 0
	goto h
aK:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	ar = ea
	goto aL
aM:
	ec = m.G0
	j = ec - 32
	m.G0 = j
	as = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = as
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ao
	N = base.B2i32(C == as)
	at = as
	D = j
	goto aN
aO:
	bp = ed
	goto aP
aQ:
	bq = bp
	goto aR
aS:
	br = 0
	m.StepsLeft = b - 1
	ef = Fn4766(m, C, aq, br, -1)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		bv = N
		bw = L
		bx = at
		by = br
		goto i
	}
	av = ef
	goto aT
aU:
	bs = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = bs
	aw = D + 8
	ax = bs
	goto aV
aW:
	m.StepsLeft = b - 1
	ej = Fn7136(m, 4055, aw, av, ax)
	a = m.M
	b = m.StepsLeft
	bt = 1
	ek = m.G1
	if ek == bt {
		bv = aw
		bw = ax
		bx = av
		by = bt
		goto i
	}
	bu = ej
	goto aX
aY:
	m.G0 = D + 32
	bz = bu
	goto h
G:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if bB&2048 != 0 {
		goto aZ
	}
	ay = 0
	ex = m.G0
	az = ex - 16
	m.G0 = az
	bC = *(*int32)(unsafe.Add(a, _consts[22]))
	if bC == ay {
		goto a0
	}
	O = bC
a1:
	if O != 0 {
		goto a2
	}
a3:
	aB = O
j:
	m.StepsLeft = b - 1
	eA = Fn2800(m, aB)
	a = m.M
	b = m.StepsLeft
	bE = eA
a4:
	m.StepsLeft = b - 1
	Fn2895(m, bE, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = az + 16
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	bF = eC
a5:
	if bF&8192 != 0 {
		goto a6
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = eD
a7:
	bG = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	aD = base.B2i32(bG == 2)
	E = aC
	P = bG
	goto H
aZ:
	bF = bB
	goto a5
a8:
	eB = *(*int32)(unsafe.Add(a, uint32(O+328)))
	bE = eB
	goto a4
a0:
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	if aA == 0 {
		aB = ay
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bD == 0 {
		aB = ay
		goto j
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	O = ey
	goto a1
a2:
	ez = *(*int32)(unsafe.Add(a, _consts[26]))
	if ez == 0 {
		goto a8
	}
	goto a3
a6:
	aC = c + 12
	goto a7
I:
	if aD != 0 {
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(E+4)))
	Q = eF
	goto J
K:
	bH = 0
	eH = m.G1
	if eH == 2 {
		goto a9
	}
	R = P
	bJ = bH
ba:
	eO = m.G1
	if eO == 2 {
		goto bb
	}
	bK = bH
bc:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
	T = bJ
be:
	eX = m.G1
	bL = 0
	if base.B2i32(eX == bL)|base.B2i32(bK == bL) != 0 {
		goto bf
	}
	bM = R
bg:
	e0 = m.G1
	if e0 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fa = m.G1
	if fa == 1 {
		u = Q
		v = B
		w = E
		x = P
		y = q
		z = r
		A = 4
		goto a
	}
	aE = bO
	goto L
a9:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 8
	eL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bI)))
	eN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	R = eM
	bJ = eN
	goto ba
bi:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = 0
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = R
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = T
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 8
	bO = 0
	goto k
bb:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bK = eU
	goto bc
bd:
	eW = m.G0
	S = eW - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = Q
	T = S
	goto be
bf:
	m.StepsLeft = b - 1
	eY = Fn1416(m, 2, T)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bi
	}
	bM = eY
	goto bg
bh:
	m.G0 = T + 16
	bO = bM
	goto k
M:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aE
	bP = 12
	fc = *(*int32)(unsafe.Add(a, uint32(E+bP)))
	aF = fc
	aG = n + bP
	goto N
O:
	fe = m.G1
	if fe == 2 {
		goto bj
	}
	aH = aF
	aI = 136
	aJ = 1
	aK = aG
bk:
	fn = m.G1
	fo = m.G1
	if fo == 2 {
		goto bl
	}
	bQ = 0
bm:
	if base.B2i32(fn == 0)|base.B2i32(bQ == 0) != 0 {
		goto bn
	}
bo:
	fx = m.G1
	if fx == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fH = m.G1
	if fH == 1 {
		u = aF
		v = aG
		w = E
		x = P
		y = q
		z = r
		A = 5
		goto a
	}
	goto b
bj:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	fk = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aH = fj
	aI = fk
	aJ = fl
	aK = fm
	goto bk
bp:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aK
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 16
	goto l
bl:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bQ = fu
	goto bm
bn:
	bR = 1
	m.StepsLeft = b - 1
	fv = Fn7002(m, aH, aI, aJ, aK, bR)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == bR {
		goto bp
	}
	goto bo
P:
	m.G0 = n + 16
	m.StepsLeft = b
	return 2
}
func Fn2278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, c int32
	var S, T, q, ar, as, r, s, a3, a4, a5, a6, a7, a8, a9, t, ba int32
	var bb, at, i, j, bc, bd, au, av, U, k, u, be, v, aw, V, W int32
	var X, bf, ax, bg, bh, C, D, bi, ay, bj, e, Y, bk, l, az, aA int32
	var bl, bm, Z, aa, bn, E, F, G, H, I, bo, aB, bp, bq, br, bs int32
	var bt, n, bu, bv, bw, bx, by, bz, ab, J, w, ac, ad, aC, bA, bB int32
	var bC, bD, bE, bF, bG, ae, bH, bI, g, aD, K, af, x, bJ, aE, ag int32
	var bK, aF, aG, bL, bM, ah, bN, aH, ai, aj, bO, bP, aI, bQ, aJ, bR int32
	var aK, aL, aM, aN, bS, bT, bU, bV, bW, bX, o, bY, bZ, b0, aO, aP int32
	var b1, ak, b2, p, y, z, A, B, b3, b4, b5, al, am, an, ao, ap int32
	var b6, b7, aq, b8, b9, ca, L, N, O, P, Q, R, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	h = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	c = l0
	S = l1
	T = l2
	q = h
	ar = h
	as = h
	r = h
	s = h
h:
	a3 = m.G1
	if a3 == 2 {
		goto i
	}
	t = h
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	i = ar
	j = as
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	U = q
	k = i
	u = s
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	W = U
	X = r
p:
	bf = m.G1
	ax = 0
	if base.B2i32(bf == ax)|base.B2i32(t == ax) != 0 {
		goto q
	}
r:
	bh = m.G1
	if bh == 0 {
		goto s
	}
	C = W
	D = X
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	E = c
	F = C
	G = k
	H = D
	I = u
v:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
	ak = E
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	p = ak
	y = F
	z = G
	A = H
	B = I
b:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(t == 2) != 0 {
		goto z
	}
A:
	b5 = m.G1
	if b5 == 0 {
		goto B
	}
	al = p
	am = y
	an = z
	ao = A
	ap = B
c:
	b6 = m.G1
	if b6 == 0 {
		goto C
	}
	aq = al
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(t == 3) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 32
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aV
	S = a2
	T = aW
	q = aX
	ar = aY
	as = aZ
	r = a0
	s = a1
	goto h
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = R
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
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
	t = a9
	goto j
k:
	bb = m.G0
	at = bb - 16
	m.G0 = at
	i = base.B2i32(c == 0)
	j = at
	goto l
m:
	if i != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	if c&3 != 0 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		p = c
		y = q
		z = i
		A = r
		B = s
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	U = av
	k = av
	u = au
	goto n
o:
	v = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = base.B2i32(v == 17889008)
	if v == 17889008 {
		C = v
		D = aw
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if V != 0 {
		v = V
		goto H
	}
	W = V
	X = aw
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, k, 17889008)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		L = c
		N = W
		O = k
		P = X
		Q = u
		R = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ay = c + 20
	if u&1 == 0 {
		goto I
	}
	e = ay
J:
	if e == 0 {
		al = e
		am = C
		an = k
		ao = D
		ap = u
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if Y == 10 {
		al = e
		am = C
		an = k
		ao = D
		ap = Y
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e+4)))
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	if l == 0 {
		goto K
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if aA&8192 != 0 {
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bm = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Z = bl
	aa = bm
d:
	bn = *(*int32)(unsafe.Add(a, uint32(e+44)))
	E = bn
	F = aa
	G = bk
	H = Z
	I = Y
	goto v
I:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	e = bj
	goto J
K:
	az = 0
	Z = az
	aa = az
	goto d
L:
	Z = l + 12
	aa = int32(uint32(aA)>>15) & 127
	goto d
w:
	aB = 0
	bp = m.G1
	if bp == 2 {
		goto M
	}
	ab = I
	J = G
	w = S
	ac = T
	ad = E
	aC = aB
N:
	bA = m.G1
	if bA == 2 {
		goto O
	}
	ae = aB
P:
	bH = m.G1
	if bH == 0 {
		goto Q
	}
	K = ab
	af = ad
	x = aC
R:
	bJ = m.G1
	if K != 0 {
		goto S
	}
	aE = 1
T:
	ag = 0
	bK = m.G1
	if base.B2i32(bK == ag)|base.B2i32(ae == ag) != 0 {
		goto U
	}
	aF = ag
V:
	if aF != 0 {
		goto W
	}
	ah = af
X:
	bN = m.G1
	if bN == 0 {
		goto Y
	}
	ai = K
	aj = J
Z:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(ae == 1) != 0 {
		goto aa
	}
	aJ = w
ab:
	bR = m.G1
	if bR == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aP = 1
	b1 = m.G1
	if b1 == aP {
		L = E
		N = F
		O = G
		P = H
		Q = I
		R = aP
		goto a
	}
	ak = aO
	goto x
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 24
	bt = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ab = bu
	J = bv
	w = bw
	ac = bx
	ad = by
	aC = bz
	goto N
f:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aN
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aK
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aO = 0
	goto e
O:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto P
Q:
	bI = m.G0
	g = bI - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	aD = 0
	K = base.B2i32(w == aD)
	af = aD
	x = g
	goto R
S:
	aE = bJ
	goto T
U:
	aF = aE
	goto V
W:
	aG = 0
	m.StepsLeft = b - 1
	bL = Fn4766(m, w, ac, aG, -1)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aK = K
		aL = J
		aM = af
		aN = aG
		goto f
	}
	ah = bL
	goto X
Y:
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = aH
	ai = x + 8
	aj = aH
	goto Z
aa:
	m.StepsLeft = b - 1
	bP = Fn7136(m, 4055, ai, ah, aj)
	a = m.M
	b = m.StepsLeft
	aI = 1
	bQ = m.G1
	if bQ == aI {
		aK = ai
		aL = aj
		aM = ah
		aN = aI
		goto f
	}
	aJ = bP
	goto ab
ac:
	m.G0 = x + 32
	aO = aJ
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	m.StepsLeft = b
	return ak
z:
	m.StepsLeft = b - 1
	Fn2372(m, p, 16813977)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		L = p
		N = y
		O = z
		P = A
		Q = B
		R = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	b7 = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = b7
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16813940, 0)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		L = aq
		N = am
		O = an
		P = ao
		Q = ap
		R = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bm, bn, bo, bp, bq, o, br, bs, bt, bu, bv, bw, d, c, r int32
	var ay, az, V, bx, by, bz, bA, bB, bC, bD, h, bE, bF, aA, e, y int32
	var bG, W, aB, bH, aC, X, aD, bI, bJ, s, Y, bK, aE, Z, bL, bM int32
	var bN, bO, bP, aF, bQ, bR, p, aG, bS, bT, bU, bV, bW, bX, bY, aa int32
	var bZ, aH, z, aI, b0, A, b1, aJ, b2, b3, ab, b4, t, aK, b5, b6 int32
	var ac, b7, b8, aL, b9, aM, ca, aN, aO, aP, cb, cc, cd, ce, cf, cg int32
	var aQ, ch, ci, cj, ad, ck, B, cl, ae, aR, u, cm, aS, C, cn, co int32
	var cp, cq, cr, cs, aT, ct, cu, D, af, cv, cw, cx, cy, cz, cA, cB int32
	var cC, aU, aV, cD, cE, aW, cF, cG, cH, cI, cJ, cK, cL, aX, cM, cN int32
	var cO, aY, aZ, cP, ag, cQ, v, ah, E, cR, ai, a0, aj, g, f, cS int32
	var cT, cU, cV, cW, cX, a1, cY, cZ, F, ak, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a2, a3, c8, c9, a4, da, db, dc, dd, de, df, dg, a5, dh int32
	var di, dj, a6, dk, a7, dl, dm, dn, do, G, dp, dq, dr, a8, ds, a9 int32
	var w, H, dt, du, I, dv, dw, dx, dy, dz, dA, al, dB, dC, dD, J int32
	var am, K, dE, dF, dG, dH, dI, dJ, dK, an, dL, ba, dM, dN, dO, bb int32
	var dP, dQ, bc, dR, dS, dT, dU, dV, dW, ao, dX, dY, dZ, bd, d0, be int32
	var bf, ap, d1, aq, d2, L, N, d3, d4, d5, d6, d7, d8, ar, d9, ea int32
	var eb, O, as, P, ec, ed, ee, ef, eg, eh, ei, at, ej, bg, ek, el int32
	var em, bh, en, eo, bi, ep, eq, er, es, et, eu, au, ev, ew, ex, bj int32
	var ey, bk, Q, R, S, T, ez, U, av, aw, ax, eA, bl, eB, eC, i int32
	var j, k, l, n, eD, eE, eF, eG, eH, eI, q, eJ, eK, eL int32
	_, _ = dO, em
	x = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	c = l1
	r = l2
	ay = x
	az = x
	V = x
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	h = x
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	e = ay
	y = az
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	s = y
	Y = V
t:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(h == aE) != 0 {
		goto u
	}
	B = Y
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	aR = s
	u = B
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	C = aR
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ag = d
B:
	cQ = m.G1
	if cQ == 0 {
		Q = ag
		R = c
		S = C
		T = u
		goto b
	}
	v = ag
	ah = C
	E = u
d:
	cR = m.G1
	if cR == 0 {
		goto C
	}
	a0 = ah
D:
	aj = v
	g = a0
	f = E
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	a7 = aj
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	G = a7
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	a8 = G
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	w = a8
	H = c
M:
	dt = m.G1
	if dt == 0 {
		goto N
	}
	I = H
O:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	be = w
Q:
	bf = be
	ap = I
R:
	d1 = m.G1
	if d1 == 0 {
		goto S
	}
	L = bf
	N = ap
T:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	bk = L
V:
	Q = bk
	R = N
	S = g
	T = f
b:
	ez = m.G1
	if ez == 0 {
		goto W
	}
	U = Q
	av = R
	aw = S
	ax = T
e:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	eC = m.G1
	if eC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = br
	c = bw
	r = bs
	ay = bt
	az = bu
	V = bv
	goto n
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = n
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto p
q:
	bF = m.G0
	aA = bF - 16
	m.G0 = aA
	e = aA
	y = base.B2i32(d <= 0)
	goto r
s:
	if y != 0 {
		aR = y
		u = V
		goto x
	}
	W = 2
	aB = *(*int32)(unsafe.Add(a, uint32(d<<(uint(W)%32)+c-4)))
	bH = m.G0
	aC = 16
	X = bH - aC
	m.G0 = X
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	bI = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bJ = Fn6940(m, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aC
	if bJ == 0 {
		v = d
		ah = aB
		E = W
		goto d
	}
	s = aB
	Y = W
	goto t
u:
	Z = 0
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	p = s
	aG = Z
ab:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aa = Z
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	z = aG
	aI = Z
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	A = z
ah:
	b1 = m.G1
	aJ = 0
	if base.B2i32(b1 == aJ)|base.B2i32(aa == aJ) != 0 {
		goto ai
	}
	ab = p
aj:
	b4 = m.G1
	if b4 == 0 {
		goto ak
	}
	t = ab
	aK = A
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	ac = aK
an:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(aa == 1) != 0 {
		goto ao
	}
	aM = t
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		i = d
		j = c
		k = s
		l = Y
		n = 0
		goto a
	}
	B = ad
	goto v
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	bR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p = bQ
	aG = bR
	goto ab
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aP
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	ad = 0
	goto c
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aa = bY
	goto ad
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aH
	aI = aH & 32768
	goto af
ag:
	if aI != 0 {
		t = p
		aK = z
		goto al
	}
	A = int32(uint32(z)>>16) & 15
	goto ah
ai:
	m.StepsLeft = b - 1
	b2 = Fn3097(m, p, A)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aN = p
		aO = A
		aP = 0
		goto f
	}
	ab = b2
	goto aj
ak:
	ad = ab
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ac = b6
	goto an
ao:
	m.StepsLeft = b - 1
	b8 = Fn3097(m, t, ac)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		aN = t
		aO = ac
		aP = aL
		goto f
	}
	aM = b8
	goto ap
aq:
	ad = aM
	goto c
w:
	ae = d - 1
	if ae != 0 {
		v = ae
		ah = s
		E = B
		goto d
	}
	aj = ae
	g = 0
	f = B
	goto E
y:
	aS = base.B2i32(d < 0)
	if d < 0 {
		U = d
		av = c
		aw = aS
		ax = u
		goto e
	}
	C = aS
	goto z
A:
	co = m.G1
	if co == 2 {
		goto ar
	}
	D = d
	af = c
as:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto at
	}
	aU = 0
au:
	if base.B2i32(cv == 0)|base.B2i32(aU == 0) != 0 {
		goto av
	}
	aW = D
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		i = d
		j = c
		k = C
		l = u
		n = aZ
		goto a
	}
	ag = aY
	goto B
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	D = ct
	af = cu
	goto as
ay:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aV
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = af
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aY = 0
	goto g
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aU = cC
	goto au
av:
	aV = 0
	m.StepsLeft = b - 1
	cD = Fn7050(m, D, af, aV)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ay
	}
	aW = cD
	goto aw
ax:
	aY = aW
	goto g
C:
	ai = 1
	if v != ai {
		U = v
		av = c
		aw = ai
		ax = E
		goto e
	}
	a0 = ai
	goto D
F:
	cT = m.G1
	if cT == 2 {
		goto az
	}
	F = g
	ak = c
aA:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	a2 = 0
aC:
	if base.B2i32(c0 == 0)|base.B2i32(a2 == 0) != 0 {
		goto aD
	}
	a4 = F
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		i = aj
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	a7 = a6
	goto G
az:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(a1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	F = cY
	ak = cZ
	goto aA
aG:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a3
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = F
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ak
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	a6 = 0
	goto h
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a2 = c7
	goto aC
aD:
	a3 = 0
	m.StepsLeft = b - 1
	c8 = Fn7050(m, F, ak, a3)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aG
	}
	a4 = c8
	goto aE
aF:
	a6 = a4
	goto h
H:
	dm = base.B2i32(f == 2)
	if f == 2 {
		Q = dm
		R = c
		S = g
		T = f
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dn
	do = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	G = e + 8
	goto I
J:
	m.StepsLeft = b - 1
	dq = Fn1828(m, f, G, 2, e)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	a8 = dq
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a9
	H = base.B2i32(a9 == 10)
	goto M
N:
	if H != 0 {
		bf = w
		ap = H
		goto R
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = du
	goto O
P:
	dw = m.G1
	if dw == 2 {
		goto aH
	}
	J = r
	am = I
	K = w
aI:
	dE = m.G1
	if dE == 2 {
		goto aJ
	}
	an = 0
aK:
	dL = m.G1
	ba = 0
	if base.B2i32(dL == ba)|base.B2i32(an == ba) != 0 {
		goto aL
	}
aM:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
aO:
	dQ = m.G1
	if dQ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	be = bd
	goto Q
aH:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	J = dB
	am = dC
	K = dD
	goto aI
j:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bc
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = K
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bd = 0
	goto i
aJ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	an = dK
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6851(m, J)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bc = 0
		goto j
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	dO = Fn6854(m, J, am, K)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dP = m.G1
	if dP == bb {
		bc = bb
		goto j
	}
	goto aO
aP:
	bd = K
	goto i
S:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq == 10 {
		Q = aq
		R = ap
		S = g
		T = f
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aq
	N = d2
	goto T
U:
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	O = r
	as = N
	P = L
aR:
	ec = m.G1
	if ec == 2 {
		goto aS
	}
	at = 0
aT:
	ej = m.G1
	bg = 0
	if base.B2i32(ej == bg)|base.B2i32(at == bg) != 0 {
		goto aU
	}
aV:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(at == 1) != 0 {
		goto aW
	}
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	bk = bj
	goto V
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ea = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	O = d9
	as = ea
	P = eb
	goto aR
l:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bi
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = P
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bj = 0
	goto k
aS:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6851(m, O)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bi = 0
		goto l
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	em = Fn6854(m, O, as, P)
	a = m.M
	b = m.StepsLeft
	bh = 1
	en = m.G1
	if en == bh {
		bi = bh
		goto l
	}
	goto aX
aY:
	bj = P
	goto k
W:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
X:
	bl = 1
	m.StepsLeft = b - 1
	Fn6954(m, U, 0, bl)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bl {
		i = U
		j = av
		k = aw
		l = ax
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bm, bn, bo, bp, bq, o, br, bs, bt, bu, bv, bw, d, c, r int32
	var ay, az, V, bx, by, bz, bA, bB, bC, bD, h, bE, bF, aA, e, y int32
	var bG, W, aB, bH, aC, X, aD, bI, bJ, s, Y, bK, aE, Z, bL, bM int32
	var bN, bO, bP, aF, bQ, bR, p, aG, bS, bT, bU, bV, bW, bX, bY, aa int32
	var bZ, aH, z, aI, b0, A, b1, aJ, b2, b3, ab, b4, t, aK, b5, b6 int32
	var ac, b7, b8, aL, b9, aM, ca, aN, aO, aP, cb, cc, cd, ce, cf, cg int32
	var aQ, ch, ci, cj, ad, ck, B, cl, ae, aR, u, cm, aS, C, cn, co int32
	var cp, cq, cr, cs, aT, ct, cu, D, af, cv, cw, cx, cy, cz, cA, cB int32
	var cC, aU, aV, cD, cE, aW, cF, cG, cH, cI, cJ, cK, cL, aX, cM, cN int32
	var cO, aY, aZ, cP, ag, cQ, v, ah, E, cR, ai, a0, aj, g, f, cS int32
	var cT, cU, cV, cW, cX, a1, cY, cZ, F, ak, c0, c1, c2, c3, c4, c5 int32
	var c6, c7, a2, a3, c8, c9, a4, da, db, dc, dd, de, df, dg, a5, dh int32
	var di, dj, a6, dk, a7, dl, dm, dn, do, G, dp, dq, dr, a8, ds, a9 int32
	var w, H, dt, du, I, dv, dw, dx, dy, dz, dA, al, dB, dC, dD, J int32
	var am, K, dE, dF, dG, dH, dI, dJ, dK, an, dL, ba, dM, dN, dO, bb int32
	var dP, dQ, bc, dR, dS, dT, dU, dV, dW, ao, dX, dY, dZ, bd, d0, be int32
	var bf, ap, d1, aq, d2, L, N, d3, d4, d5, d6, d7, d8, ar, d9, ea int32
	var eb, O, as, P, ec, ed, ee, ef, eg, eh, ei, at, ej, bg, ek, el int32
	var em, bh, en, eo, bi, ep, eq, er, es, et, eu, au, ev, ew, ex, bj int32
	var ey, bk, Q, R, S, T, ez, U, av, aw, ax, eA, bl, eB, eC, i int32
	var j, k, l, n, eD, eE, eF, eG, eH, eI, q, eJ, eK, eL int32
	_, _ = dO, em
	x = 0
	bm = m.G1
	if bm == 2 {
		goto m
	}
	d = l0
	c = l1
	r = l2
	ay = x
	az = x
	V = x
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	h = x
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	e = ay
	y = az
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	s = y
	Y = V
t:
	bK = m.G1
	aE = 0
	if base.B2i32(bK == aE)|base.B2i32(h == aE) != 0 {
		goto u
	}
	B = Y
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	aR = s
	u = B
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	C = aR
z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	ag = d
B:
	cQ = m.G1
	if cQ == 0 {
		Q = ag
		R = c
		S = C
		T = u
		goto b
	}
	v = ag
	ah = C
	E = u
d:
	cR = m.G1
	if cR == 0 {
		goto C
	}
	a0 = ah
D:
	aj = v
	g = a0
	f = E
E:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	a7 = aj
G:
	dl = m.G1
	if dl == 0 {
		goto H
	}
	G = a7
I:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	a8 = G
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	w = a8
	H = c
M:
	dt = m.G1
	if dt == 0 {
		goto N
	}
	I = H
O:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
	be = w
Q:
	bf = be
	ap = I
R:
	d1 = m.G1
	if d1 == 0 {
		goto S
	}
	L = bf
	N = ap
T:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	bk = L
V:
	Q = bk
	R = N
	S = g
	T = f
b:
	ez = m.G1
	if ez == 0 {
		goto W
	}
	U = Q
	av = R
	aw = S
	ax = T
e:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	eC = m.G1
	if eC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(o)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = br
	c = bw
	r = bs
	ay = bt
	az = bu
	V = bv
	goto n
a:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = n
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	h = bD
	goto p
q:
	bF = m.G0
	aA = bF - 16
	m.G0 = aA
	e = aA
	y = base.B2i32(d <= 0)
	goto r
s:
	if y != 0 {
		aR = y
		u = V
		goto x
	}
	W = 2
	aB = *(*int32)(unsafe.Add(a, uint32(d<<(uint(W)%32)+c-4)))
	bH = m.G0
	aC = 16
	X = bH - aC
	m.G0 = X
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aD
	bI = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bJ = Fn6940(m, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + aC
	if bJ == 0 {
		v = d
		ah = aB
		E = W
		goto d
	}
	s = aB
	Y = W
	goto t
u:
	Z = 0
	bL = m.G1
	if bL == 2 {
		goto aa
	}
	p = s
	aG = Z
ab:
	bS = m.G1
	if bS == 2 {
		goto ac
	}
	aa = Z
ad:
	bZ = m.G1
	if bZ == 0 {
		goto ae
	}
	z = aG
	aI = Z
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	A = z
ah:
	b1 = m.G1
	aJ = 0
	if base.B2i32(b1 == aJ)|base.B2i32(aa == aJ) != 0 {
		goto ai
	}
	ab = p
aj:
	b4 = m.G1
	if b4 == 0 {
		goto ak
	}
	t = ab
	aK = A
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	ac = aK
an:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(aa == 1) != 0 {
		goto ao
	}
	aM = t
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ck = m.G1
	if ck == 1 {
		i = d
		j = c
		k = s
		l = Y
		n = 0
		goto a
	}
	B = ad
	goto v
aa:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	bR = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p = bQ
	aG = bR
	goto ab
f:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aP
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	ad = 0
	goto c
ac:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aa = bY
	goto ad
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	z = aH
	aI = aH & 32768
	goto af
ag:
	if aI != 0 {
		t = p
		aK = z
		goto al
	}
	A = int32(uint32(z)>>16) & 15
	goto ah
ai:
	m.StepsLeft = b - 1
	b2 = Fn3097(m, p, A)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aN = p
		aO = A
		aP = 0
		goto f
	}
	ab = b2
	goto aj
ak:
	ad = ab
	goto c
am:
	b6 = *(*int32)(unsafe.Add(a, uint32(t+28)))
	ac = b6
	goto an
ao:
	m.StepsLeft = b - 1
	b8 = Fn3097(m, t, ac)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		aN = t
		aO = ac
		aP = aL
		goto f
	}
	aM = b8
	goto ap
aq:
	ad = aM
	goto c
w:
	ae = d - 1
	if ae != 0 {
		v = ae
		ah = s
		E = B
		goto d
	}
	aj = ae
	g = 0
	f = B
	goto E
y:
	aS = base.B2i32(d < 0)
	if d < 0 {
		U = d
		av = c
		aw = aS
		ax = u
		goto e
	}
	C = aS
	goto z
A:
	co = m.G1
	if co == 2 {
		goto ar
	}
	D = d
	af = c
as:
	cv = m.G1
	cw = m.G1
	if cw == 2 {
		goto at
	}
	aU = 0
au:
	if base.B2i32(cv == 0)|base.B2i32(aU == 0) != 0 {
		goto av
	}
	aW = D
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		i = d
		j = c
		k = C
		l = u
		n = aZ
		goto a
	}
	ag = aY
	goto B
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 8
	cs = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	cu = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	D = ct
	af = cu
	goto as
ay:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aV
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = D
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = af
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 8
	aY = 0
	goto g
at:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aU = cC
	goto au
av:
	aV = 0
	m.StepsLeft = b - 1
	cD = Fn7050(m, D, af, aV)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ay
	}
	aW = cD
	goto aw
ax:
	aY = aW
	goto g
C:
	ai = 1
	if v != ai {
		U = v
		av = c
		aw = ai
		ax = E
		goto e
	}
	a0 = ai
	goto D
F:
	cT = m.G1
	if cT == 2 {
		goto az
	}
	F = g
	ak = c
aA:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto aB
	}
	a2 = 0
aC:
	if base.B2i32(c0 == 0)|base.B2i32(a2 == 0) != 0 {
		goto aD
	}
	a4 = F
aE:
	da = m.G1
	if da == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dk = m.G1
	if dk == 1 {
		i = aj
		j = c
		k = g
		l = f
		n = 2
		goto a
	}
	a7 = a6
	goto G
az:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(a1)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	F = cY
	ak = cZ
	goto aA
aG:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = a3
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = F
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ak
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	a6 = 0
	goto h
aB:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a2 = c7
	goto aC
aD:
	a3 = 0
	m.StepsLeft = b - 1
	c8 = Fn7050(m, F, ak, a3)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aG
	}
	a4 = c8
	goto aE
aF:
	a6 = a4
	goto h
H:
	dm = base.B2i32(f == 2)
	if f == 2 {
		Q = dm
		R = c
		S = g
		T = f
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, _consts[30]))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dn
	do = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = do
	G = e + 8
	goto I
J:
	m.StepsLeft = b - 1
	dq = Fn1828(m, f, G, 2, e)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		i = G
		j = c
		k = g
		l = f
		n = 3
		goto a
	}
	a8 = dq
	goto K
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	w = a9
	H = base.B2i32(a9 == 10)
	goto M
N:
	if H != 0 {
		bf = w
		ap = H
		goto R
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = du
	goto O
P:
	dw = m.G1
	if dw == 2 {
		goto aH
	}
	J = r
	am = I
	K = w
aI:
	dE = m.G1
	if dE == 2 {
		goto aJ
	}
	an = 0
aK:
	dL = m.G1
	ba = 0
	if base.B2i32(dL == ba)|base.B2i32(an == ba) != 0 {
		goto aL
	}
aM:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
aO:
	dQ = m.G1
	if dQ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d0 = m.G1
	if d0 == 1 {
		i = w
		j = I
		k = g
		l = f
		n = 4
		goto a
	}
	be = bd
	goto Q
aH:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 12
	dA = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(al)+8))
	J = dB
	am = dC
	K = dD
	goto aI
j:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bc
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = J
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = K
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	bd = 0
	goto i
aJ:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	an = dK
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6851(m, J)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bc = 0
		goto j
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	dO = Fn6854(m, J, am, K)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dP = m.G1
	if dP == bb {
		bc = bb
		goto j
	}
	goto aO
aP:
	bd = K
	goto i
S:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aq == 10 {
		Q = aq
		R = ap
		S = g
		T = f
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = aq
	N = d2
	goto T
U:
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	O = r
	as = N
	P = L
aR:
	ec = m.G1
	if ec == 2 {
		goto aS
	}
	at = 0
aT:
	ej = m.G1
	bg = 0
	if base.B2i32(ej == bg)|base.B2i32(at == bg) != 0 {
		goto aU
	}
aV:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(at == 1) != 0 {
		goto aW
	}
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		i = L
		j = N
		k = g
		l = f
		n = 5
		goto a
	}
	bk = bj
	goto V
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	ea = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	O = d9
	as = ea
	P = eb
	goto aR
l:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = bi
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(au))) = O
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = P
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bj = 0
	goto k
aS:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	at = ei
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6851(m, O)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		bi = 0
		goto l
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	em = Fn6854(m, O, as, P)
	a = m.M
	b = m.StepsLeft
	bh = 1
	en = m.G1
	if en == bh {
		bi = bh
		goto l
	}
	goto aX
aY:
	bj = P
	goto k
W:
	m.G0 = e + 16
	m.StepsLeft = b
	return r
X:
	bl = 1
	m.StepsLeft = b - 1
	Fn6954(m, U, 0, bl)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == bl {
		i = U
		j = av
		k = aw
		l = ax
		n = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, W, X int32
	var F, Y, Z, aa, ab, aU, aV, aW, aX, aY, aZ, a0, s, a1, ac, ad int32
	var ae, l, af, c, ag, ah, g, a2, ai, n, aj, ak, h, t, G, a3 int32
	var al, a4, o, u, a5, am, a6, a7, an, a8, a9, H, ba, I, ao, ap int32
	var J, i, bb, K, bc, bd, be, bf, bg, aq, bh, bi, ar, as, bj, bk int32
	var bl, bm, bn, bo, bp, at, bq, br, au, bs, v, w, bt, bu, av, x int32
	var bv, aw, bw, bx, ax, L, by, bz, bA, bB, bC, bD, bE, ay, bF, bG int32
	var bH, az, aA, bI, d, bJ, bK, bL, bM, aB, j, y, bN, z, bO, bP int32
	var A, p, q, bQ, bR, bS, B, bT, aC, bU, aD, aE, r, C, D, E int32
	var aF, bV, aG, N, O, P, Q, bW, aH, bX, bY, R, S, T, U, V int32
	var bZ, b0, b1, b2, b3, b4, f, b5, b6, b7 int32
	k = 0
	aI = m.G1
	if aI == 2 {
		goto j
	}
	W = l0
	X = l1
	F = l2
	Y = k
	Z = k
	aa = k
	ab = k
k:
	aU = m.G1
	if aU == 2 {
		goto l
	}
	s = k
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
	ae = W
	l = ab
o:
	af = ae
	c = X
	ag = Y
	ah = Z
	g = aa
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	h = af
	t = ag
	G = ah
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	o = t
	u = G
t:
	a5 = m.G1
	am = 0
	if base.B2i32(a5 == am)|base.B2i32(s == am) != 0 {
		goto u
	}
	an = h
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	H = an
x:
	ba = m.G1
	if ba == 0 {
		goto y
	}
	J = H
	i = u
z:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(s == 1) != 0 {
		goto A
	}
	d = o
B:
	bJ = m.G1
	if bJ == 0 {
		goto C
	}
	j = J
	y = g
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	A = d
	p = i
	q = y
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(s == 2) != 0 {
		goto G
	}
	B = A
H:
	bT = m.G1
	if bT == 0 {
		goto I
	}
	aD = j
	aE = B
J:
	r = aD
	C = aE
	D = p
	E = q
c:
	if r != 0 {
		goto K
	}
	aF = c + 16
L:
	bV = m.G1
	if bV != 0 {
		goto M
	}
	aG = aF
N:
	N = C
	O = D
	P = E
	Q = aG
e:
	bW = m.G1
	if bW == 0 {
		goto O
	}
a:
	bY = m.G1
	if bY == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = aN
	X = aT
	F = aO
	Y = aP
	Z = aQ
	aa = aR
	ab = aS
	goto k
d:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = V
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(f))) = R
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 28
	m.StepsLeft = b
	return 0
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	s = a0
	goto m
n:
	ac = m.G0
	ad = ac - 16
	m.G0 = ad
	ae = ac
	l = ad
	goto o
q:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	n = c + 4
b:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	h = aj
	t = ak
	G = base.B2i32(ak&31 != 3)
	goto r
f:
	switch c {
	case 0:
		n = 18652948
		goto b
	default:
	case 2:
		goto Q
	case 6:
		goto R
	}
	if c&1 != 0 {
		goto S
	}
	ai = 18654428
T:
	n = ai
	goto b
R:
	n = 18652944
	goto b
Q:
	n = 18652940
	goto b
S:
	ai = 18652876
	goto T
s:
	if G != 0 {
		goto a
	}
	if h == 0 {
		goto a
	}
	al = h & 3
	if al != 0 {
		goto a
	}
	a4 = base.B2i32(t&8192 == 0)
	if t&8192 == 0 {
		goto a
	}
	o = a4
	u = al
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn1428(m, F, h)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		R = h
		S = o
		T = u
		U = g
		V = 0
		goto d
	}
	an = a6
	goto v
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(a9&1 == 0)
	goto x
y:
	if H == 0 {
		goto U
	}
	ap = u
V:
	N = o
	O = ap
	P = g
	Q = c + 16
	goto e
W:
	J = ao
	i = I
	goto z
U:
	I = c + 96
	ao = *(*int32)(unsafe.Add(a, uint32(I)))
	if ao != 0 {
		goto W
	}
	ap = I
	goto V
A:
	K = 0
	bc = m.G1
	if bc == 2 {
		goto X
	}
	ar = K
	as = K
Y:
	bj = m.G1
	if bj == 2 {
		goto Z
	}
	at = K
aa:
	bq = m.G1
	if bq == 0 {
		goto ab
	}
	v = ar
	w = as
ac:
	bt = m.G1
	if bt == 0 {
		goto ad
	}
	x = v
ae:
	bv = m.G1
	aw = 0
	if base.B2i32(bv == aw)|base.B2i32(at == aw) != 0 {
		goto af
	}
	ax = x
ag:
	L = ax
g:
	by = m.G1
	if by == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aA = 1
	bI = m.G1
	if bI == aA {
		R = J
		S = o
		T = i
		U = g
		V = aA
		goto d
	}
	d = az
	goto B
X:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(aq)))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bh
	as = bi
	goto Y
ai:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = x
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	az = 0
	goto h
Z:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	at = bp
	goto aa
ab:
	br = m.G0
	au = br - 16
	m.G0 = au
	bs = *(*int32)(unsafe.Add(a, _consts[31]))
	v = bs
	w = au
	goto ac
ad:
	if v == 0 {
		goto aj
	}
	bu = *(*int32)(unsafe.Add(a, _consts[32]))
	if bu == 0 {
		L = v
		goto g
	}
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = av
	x = av
	goto ae
aj:
	L = 18637072
	goto g
af:
	m.StepsLeft = b - 1
	bw = Fn7216(m, x)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto ai
	}
	ax = bw
	goto ag
ah:
	m.G0 = w + 16
	az = L
	goto h
C:
	if d == 0 {
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bK != 0 {
		goto i
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bL == 0 {
		N = d
		O = i
		P = g
		Q = c + 16
		goto e
	}
i:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aB = 0
	j = aB
	y = base.B2i32(bM&1 == aB)
	goto D
E:
	if y != 0 {
		r = j
		C = d
		D = i
		E = y
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = base.B2i32(z == 0)
	if z == 0 {
		r = j
		C = d
		D = z
		E = bO
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	A = bP
	p = z
	q = l + 12
	goto F
G:
	m.StepsLeft = b - 1
	bR = Fn5818(m, p, A, q)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		R = j
		S = A
		T = p
		U = q
		V = 2
		goto d
	}
	B = bR
	goto H
I:
	aC = base.B2i32(B == 0)
	if B == 0 {
		r = j
		C = aC
		D = p
		E = q
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aD = bU
	aE = aC
	goto J
K:
	aF = r
	goto L
M:
	aG = c
	goto N
O:
	aH = Q + 4
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	af = aH
	c = bX
	ag = N
	ah = O
	g = P
	goto p
P:
	m.G0 = l + 16
	m.StepsLeft = b
	return 0
}
func Fn2563(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bw, bx, by, bz, bA, u, bB, bC, bD, bE, c, q, aE, r, bF int32
	var bG, bH, bI, bJ, bK, bL, f, bM, p, bN, bO, aF, aG, W, d, v int32
	var bP, w, X, Y, bQ, aH, bR, bS, aI, bT, bU, aJ, bV, Z, aK, bW int32
	var x, g, aL, aM, bX, aN, aO, bY, bZ, b0, b1, b2, aa, b3, b4, b5 int32
	var y, ab, aP, b6, b7, b8, b9, ca, cb, cc, aQ, cd, ce, ac, cf, aR int32
	var aS, cg, ch, aT, ci, cj, ck, cl, cm, cn, co, ad, cp, cq, cr, aU int32
	var aV, cs, e, ct, cu, z, cv, A, cw, cx, cy, cz, cA, B, cB, cC int32
	var cD, cE, ae, aW, aX, aY, cF, cG, cH, cI, cJ, cK, cL, af, cM, cN int32
	var ag, cO, C, D, ah, E, cP, aZ, cQ, cR, F, cS, cT, a0, a1, cU int32
	var cV, a2, cW, a3, a4, cX, a5, a6, cY, cZ, c0, c1, c2, c3, G, c4 int32
	var c5, c6, a7, c7, H, c8, ai, c9, da, db, dc, dd, aj, de, df, dg int32
	var ak, h, a8, dh, di, dj, dk, dl, dm, dn, al, do, dp, am, a9, I int32
	var dq, dr, ds, ba, dt, du, an, dv, J, dw, dx, bb, dy, bc, dz, bd int32
	var be, dA, dB, dC, dD, dE, dF, ao, dG, dH, dI, bf, dJ, ap, dK, bg int32
	var dL, dM, bh, dN, dO, K, dP, aq, dQ, dR, dS, dT, dU, ar, dV, dW int32
	var dX, as, i, bi, dY, dZ, d0, d1, d2, d3, d4, at, d5, d6, au, bj int32
	var L, d7, d8, d9, bk, ea, eb, av, ec, N, ed, ee, bl, ef, bm, eg int32
	var bn, bo, eh, ei, ej, ek, el, em, aw, en, eo, ep, bp, eq, ax, er int32
	var bq, es, et, br, eu, O, ay, ev, az, ew, ex, ey, ez, eA, P, eB int32
	var eC, eD, eE, Q, aA, aB, aC, eF, eG, eH, eI, eJ, eK, eL, eM, bs int32
	var bt, eN, eO, bu, eP, eQ, eR, eS, eT, eU, eV, R, eW, eX, eY, bv int32
	var eZ, aD, e0, s, S, T, U, e1, e2, e3, j, k, l, n, o, e4 int32
	var e5, e6, e7, e8, e9, V, fa, fb, fc int32
	t = 0
	bw = m.G1
	if bw == 2 {
		goto m
	}
	c = l0
	q = t
	aE = t
	r = t
n:
	bF = m.G1
	if bF == 2 {
		goto o
	}
	f = t
p:
	bM = m.G1
	if bM != 0 {
		goto q
	}
	p = base.B2i32(c == 0)
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	W = q
	d = p
	v = r
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	Y = W
v:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(f == aH) != 0 {
		goto w
	}
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	aI = Y
z:
	bT = m.G1
	bU = m.G1
	if bU != 0 {
		goto A
	}
	aJ = c + 20
	if v&1 == 0 {
		goto B
	}
	Z = aJ
C:
	aK = Z + 4
	bW = *(*int32)(unsafe.Add(a, uint32(aK)))
	x = Z
	g = aK
	aL = base.B2i32(bW == 2)
D:
	if aL != 0 {
		goto E
	}
	aM = 1
F:
	if aM != 0 {
		goto G
	}
	O = c
	ay = x
H:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(f == 7) != 0 {
		goto I
	}
	aD = O
J:
	e0 = m.G1
	if e0 == 0 {
		goto K
	}
	s = aD
	S = ay
	T = d
	U = g
b:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 8) != 0 {
		goto L
	}
M:
	e3 = m.G1
	if e3 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 16
	bA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = bB
	q = bE
	aE = bC
	r = bD
	goto n
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = o
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = j
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = n
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 16
	m.StepsLeft = b
	return 0
o:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	f = bL
	goto p
q:
	p = aE
	goto r
s:
	if p != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	if c&3 != 0 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO&31 != 12 {
		s = c
		S = q
		T = p
		U = r
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aG = aF & -2
	W = aG
	d = aG
	v = aF
	goto t
u:
	w = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 17890832 {
		aI = w
		goto z
	}
	X = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if X != 0 {
		w = X
		goto O
	}
	Y = X
	goto v
w:
	m.StepsLeft = b - 1
	Fn2371(m, d, 17890832)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = c
		k = Y
		l = d
		n = v
		o = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	x = aI
	g = v
	aL = d
	goto D
B:
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Z = bV
	goto C
E:
	aM = bT
	goto F
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 1) != 0 {
		goto P
	}
	e = x
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
	z = c
S:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 2) != 0 {
		goto T
	}
	H = z
U:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	ap = H
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	bh = ap
Y:
	dN = m.G1
	if dN == 0 {
		goto Z
	}
	K = bh
aa:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	ax = K
ac:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	br = ax
ae:
	eu = m.G1
	if eu == 0 {
		goto af
	}
	O = br
	ay = e
	goto H
P:
	aN = 2
	aO = 0
	bY = m.G1
	if bY == aN {
		goto ag
	}
	y = 16915547
	ab = aN
	aP = aO
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	aQ = aO
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	ac = aP
al:
	cf = m.G1
	aR = 0
	if base.B2i32(cf == aR)|base.B2i32(aQ == aR) != 0 {
		goto am
	}
	aT = y
an:
	ci = m.G1
	if ci == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	cs = m.G1
	if cs == aV {
		j = c
		k = x
		l = d
		n = g
		o = aV
		goto a
	}
	e = aU
	goto Q
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	y = b3
	ab = b4
	aP = b5
	goto ah
ap:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aS
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	aU = 0
	goto c
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aQ = cc
	goto aj
ak:
	ce = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = ce
	goto al
am:
	aS = 0
	m.StepsLeft = b - 1
	cg = Fn5906(m, ac, y, ab, aS)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ap
	}
	aT = cg
	goto an
ao:
	aU = aT
	goto c
R:
	cu = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = cu
	goto S
T:
	A = 0
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	ae = z
	aW = A
	aX = A
	aY = A
ar:
	cF = m.G1
	if cF == 2 {
		goto as
	}
	af = A
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	C = ae
	D = aW
	ah = aX
	E = aY
av:
	cP = m.G1
	aZ = 0
	if base.B2i32(cP == aZ)|base.B2i32(af == aZ) != 0 {
		goto aw
	}
	F = C
ax:
	cS = m.G1
	cT = m.G1
	if cT != 0 {
		goto ay
	}
	a0 = base.B2i32(F == 2)
az:
	if a0 != 0 {
		goto aA
	}
	a1 = 1
aB:
	if a1 != 0 {
		goto aC
	}
	a4 = D
aD:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c7 = m.G1
	if c7 == 1 {
		j = z
		k = e
		l = d
		n = g
		o = 2
		goto a
	}
	H = a7
	goto U
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ae = cB
	aW = cE
	aX = cC
	aY = cD
	goto ar
e:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a6
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	a7 = 0
	goto d
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	af = cL
	goto at
au:
	cN = m.G0
	ag = cN - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	cO = Fn4409(m, ae)
	a = m.M
	b = m.StepsLeft
	C = cO
	D = 2
	ah = ag
	E = ag + 15
	goto av
aw:
	m.StepsLeft = b - 1
	cQ = Fn6783(m, C, E, 3956)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		a5 = C
		a6 = 0
		goto e
	}
	F = cQ
	goto ax
ay:
	a0 = E
	goto az
aA:
	a1 = cS
	goto aB
aC:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(af == 1) != 0 {
		goto aF
	}
	a3 = D
aG:
	a4 = a3
	goto aD
aF:
	m.StepsLeft = b - 1
	cV = Fn5914(m, F)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cW = m.G1
	if cW == a2 {
		a5 = F
		a6 = a2
		goto e
	}
	a3 = cV
	goto aG
aE:
	m.G0 = ah + 16
	a7 = a4
	goto d
V:
	ai = 0
	c9 = m.G1
	if c9 == 2 {
		goto aH
	}
	ak = e
	h = H
	a8 = ai
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	al = ai
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
	a9 = ai
	I = a8
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
aO:
	ds = m.G1
	ba = 0
	if base.B2i32(ds == ba)|base.B2i32(al == ba) != 0 {
		goto aP
	}
	an = h
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
aS:
	J = an
aT:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(al == 1) != 0 {
		goto aU
	}
	bc = J
aV:
	dz = m.G1
	if dz == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dJ = m.G1
	if dJ == 1 {
		j = H
		k = e
		l = d
		n = g
		o = 3
		goto a
	}
	ap = bf
	goto W
aH:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aj)))
	df = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ak = de
	h = df
	a8 = dg
	goto aI
g:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = be
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ak
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = I
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 12
	bf = 0
	goto f
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	al = dn
	goto aK
aL:
	dp = m.G0
	am = dp - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = h
	a9 = base.B2i32(h == 0)
	I = am
	goto aM
aN:
	if a9 != 0 {
		goto h
	}
	if h&3 != 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(h)))
	if dr&31 == 5 {
		J = h
		goto aT
	}
h:
	goto aO
aP:
	m.StepsLeft = b - 1
	dt = Fn4447(m, h, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bd = h
		be = 0
		goto g
	}
	an = dt
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = an
	goto aS
aU:
	m.StepsLeft = b - 1
	dx = Fn5987(m, ak, J)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dy = m.G1
	if dy == bb {
		bd = J
		be = bb
		goto g
	}
	bc = dx
	goto aV
aW:
	m.G0 = I + 16
	bf = bc
	goto f
X:
	bg = 1
	m.StepsLeft = b - 1
	dL = Fn5919(m, e, 16918071, bg)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bg {
		j = ap
		k = e
		l = d
		n = g
		o = 4
		goto a
	}
	bh = dL
	goto Y
Z:
	dO = *(*int32)(unsafe.Add(a, uint32(g)))
	K = dO
	goto aa
ab:
	aq = 0
	dQ = m.G1
	if dQ == 2 {
		goto aX
	}
	as = e
	i = K
	bi = aq
aY:
	dY = m.G1
	if dY == 2 {
		goto aZ
	}
	at = aq
a0:
	d5 = m.G1
	if d5 == 0 {
		goto a1
	}
	bj = aq
	L = bi
a2:
	d7 = m.G1
	if d7 == 0 {
		goto a3
	}
a4:
	d9 = m.G1
	bk = 0
	if base.B2i32(d9 == bk)|base.B2i32(at == bk) != 0 {
		goto a5
	}
	av = i
a6:
	ec = m.G1
	if ec == 0 {
		goto a7
	}
a8:
	N = av
a9:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(at == 1) != 0 {
		goto ba
	}
	bm = N
bb:
	eg = m.G1
	if eg == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		j = K
		k = e
		l = d
		n = g
		o = 5
		goto a
	}
	ax = bp
	goto ac
aX:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 12
	dU = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	as = dV
	i = dW
	bi = dX
	goto aY
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bo
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = L
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	bp = 0
	goto i
aZ:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	at = d4
	goto a0
a1:
	d6 = m.G0
	au = d6 - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = i
	bj = base.B2i32(i == 0)
	L = au
	goto a2
a3:
	if bj != 0 {
		goto k
	}
	if i&3 != 0 {
		goto k
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d8&31 == 5 {
		N = i
		goto a9
	}
k:
	goto a4
a5:
	m.StepsLeft = b - 1
	ea = Fn4447(m, i, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		bn = i
		bo = 0
		goto j
	}
	av = ea
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = av
	goto a8
ba:
	m.StepsLeft = b - 1
	ee = Fn5987(m, as, N)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ef = m.G1
	if ef == bl {
		bn = N
		bo = bl
		goto j
	}
	bm = ee
	goto bb
bc:
	m.G0 = L + 16
	bp = bm
	goto i
ad:
	bq = 1
	m.StepsLeft = b - 1
	es = Fn5919(m, e, 16914741, bq)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == bq {
		j = ax
		k = e
		l = d
		n = g
		o = 6
		goto a
	}
	br = es
	goto ae
af:
	m.StepsLeft = b
	return e
I:
	az = 0
	ew = m.G1
	if ew == 2 {
		goto bd
	}
	Q = O
	aA = 3473
	aB = az
	aC = az
be:
	eF = m.G1
	eG = m.G1
	if eG == 2 {
		goto bf
	}
	bs = az
bg:
	if base.B2i32(eF == 0)|base.B2i32(bs == 0) != 0 {
		goto bh
	}
	bu = Q
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eZ = m.G1
	if eZ == 1 {
		j = O
		k = ay
		l = d
		n = g
		o = 7
		goto a
	}
	aD = bv
	goto J
bd:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 16
	eA = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(P)))
	eC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = eB
	aA = eC
	aB = eD
	aC = eE
	goto be
bk:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aC
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	bv = 0
	goto l
bf:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bs = eM
	goto bg
bh:
	bt = 1
	m.StepsLeft = b - 1
	eN = Fn7002(m, Q, aA, aB, aC, bt)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == bt {
		goto bk
	}
	bu = eN
	goto bi
bj:
	bv = bu
	goto l
K:
	m.StepsLeft = b
	return aD
L:
	m.StepsLeft = b - 1
	Fn2372(m, s, 16815930)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		j = s
		k = S
		l = T
		n = U
		o = 8
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, g, c, d, aP int32
	var aQ, b1, b2, b3, b4, b5, b6, b7, e, b8, b9, ad, H, p, ca, aR int32
	var aS, aT, ae, af, cb, aU, ag, cc, cd, ce, cf, cg, ah, ch, ci, cj int32
	var f, aV, aW, ck, cl, cm, cn, co, cp, cq, u, cr, cs, aX, I, q int32
	var ct, cu, cv, v, cw, aY, cx, aZ, cy, cz, ai, cA, w, cB, a0, cC int32
	var a1, cD, aj, cE, J, cF, cG, cH, a2, cI, cJ, a3, K, a4, cK, cL int32
	var cM, a5, cN, L, N, O, cO, cP, cQ, cR, cS, cT, ak, cU, cV, cW int32
	var a6, cX, P, cY, al, n, am, cZ, an, c0, c1, c2, c3, c4, ao, c5 int32
	var c6, c7, Q, a7, a8, c8, c9, da, db, dc, dd, de, a9, df, dg, ap int32
	var aq, ar, dh, ba, di, dj, bb, dk, dl, dm, dn, do, dp, dq, as, dr int32
	var ds, dt, bc, bd, du, R, dv, dw, S, dx, be, dy, dz, dA, dB, dC int32
	var bf, dD, dE, T, bg, dF, dG, dH, dI, dJ, dK, dL, bh, dM, dN, bi int32
	var x, dO, dP, at, bj, dQ, au, bk, av, dR, bl, dS, dT, aw, dU, dV int32
	var dW, dX, dY, dZ, d0, bm, d1, d2, d3, bn, d4, U, d5, d6, d7, bo int32
	var ax, ay, d8, r, d9, ea, eb, ec, ed, y, ee, ef, eg, eh, ei, bp int32
	var bq, br, az, V, ej, ek, el, em, en, eo, ep, W, eq, er, bs, es int32
	var et, z, X, Y, eu, bt, ev, bu, ew, ex, aA, ey, Z, ez, bv, aa int32
	var eA, eB, bw, eC, A, eD, bx, by, aB, aC, eE, eF, eG, bz, eH, bA int32
	var eI, aD, aE, aF, aG, eJ, eK, eL, eM, eN, eO, B, eP, eQ, eR, bB int32
	var eS, C, eT, eU, s, eV, eW, eX, o, eY, D, eZ, bC, aH, e0, aI int32
	var e1, e2, e3, e4, e5, bD, e6, e7, E, bE, e8, e9, fa, fb, fc, fd int32
	var fe, aJ, ff, fg, bF, F, bG, fh, fi, bH, fj, fk, fl, fm, aK, fn int32
	var bI, fo, fp, bJ, bK, fq, fr, fs, ft, fu, fv, bL, fw, fx, fy, fz int32
	var fA, aL, fB, bM, aM, aN, aO, fC, fD, ab, fE, fF, fG, bN, bO, bP int32
	var bQ, fH, fI, fJ, h, i, j, k, l, fK, fL, fM, fN, fO, fP, G int32
	var fQ, fR, fS int32
	ac = 0
	bR = m.G1
	if bR == 2 {
		goto l
	}
	g = l0
	c = l1
	d = l2
	aP = ac
	aQ = ac
m:
	b1 = m.G1
	if b1 == 2 {
		goto n
	}
	e = ac
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	H = aP
	p = aQ
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	af = H
s:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(e == aU) != 0 {
		goto t
	}
	P = g
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	n = P
	am = af
w:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	R = am
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	S = R
A:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	U = S
C:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	bo = n
E:
	ax = bo
	ay = U
F:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	C = ax
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	s = ay
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	o = d
L:
	eY = m.G1
	if eY != 0 {
		goto M
	}
	D = base.B2i32(o == 0)
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aH = C
P:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	aL = aH
T:
	fB = m.G1
	if fB == 0 {
		goto U
	}
	bM = aL
	aM = D
	aN = o
	aO = s
V:
	fC = m.G1
	if fC == 0 {
		goto W
	}
	ab = bM
X:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	fG = m.G1
	if fG == 0 {
		goto aa
	}
	bN = ab
	bO = aM
	bP = aN
	bQ = aO
ab:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	fJ = m.G1
	if fJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = bW
	c = b0
	d = bX
	aP = bY
	aQ = bZ
	goto m
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = l
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	m.StepsLeft = b
	return 0
n:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto o
p:
	b9 = m.G0
	ad = b9 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = g
	H = base.B2i32(g == 0)
	p = ad
	goto q
r:
	if H != 0 {
		ae = H
		goto d
	}
	aR = g & 3
	if aR != 0 {
		ae = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = base.B2i32(aS&31 == 5)
	if aS&31 == 5 {
		n = g
		am = aT
		goto w
	}
	ae = aT
d:
	af = ae
	goto s
t:
	ag = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	f = g
	aV = ag
	aW = ag
ag:
	ck = m.G1
	if ck == 2 {
		goto ah
	}
	u = ag
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	I = aV
	q = aW
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	v = I
am:
	cw = m.G1
	if v != 0 {
		goto an
	}
	aY = 1
ao:
	if aY != 0 {
		goto ap
	}
	w = v
aq:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(u == 1) != 0 {
		goto ar
	}
	aj = f
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	J = aj
au:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 2) != 0 {
		goto av
	}
	a2 = J
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	a3 = a2
ay:
	K = a3
	a4 = w
az:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 3) != 0 {
		goto aA
	}
	a5 = K
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		h = g
		i = c
		j = d
		k = af
		l = 0
		goto a
	}
	P = a6
	goto u
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = ch
	aV = cj
	aW = ci
	goto ag
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = O
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	a6 = 0
	goto e
ah:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto ai
aj:
	cs = m.G0
	aX = cs - 16
	m.G0 = aX
	I = base.B2i32(f == 0)
	q = aX
	goto ak
al:
	if I != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu&31 == 5 {
		K = f
		a4 = I
		goto az
	}
f:
	cv = *(*int32)(unsafe.Add(a, _consts[33]))
	v = cv
	goto am
an:
	aY = cw
	goto ao
ap:
	cx = m.G1
	aZ = 0
	if base.B2i32(cx == aZ)|base.B2i32(u == aZ) != 0 {
		goto aD
	}
	ai = v
aE:
	cA = m.G1
	if cA == 0 {
		goto aF
	}
aG:
	w = ai
	goto aq
aD:
	m.StepsLeft = b - 1
	cy = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		L = f
		N = v
		O = 0
		goto b
	}
	ai = cy
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[33])) = ai
	goto aG
ar:
	a0 = 0
	m.StepsLeft = b - 1
	cC = Fn7116(m, f, w, a0, a0, f)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		L = f
		N = w
		O = a1
		goto b
	}
	aj = cC
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aj
	J = q + 12
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn5960(m, J)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		L = J
		N = w
		O = 2
		goto b
	}
	a2 = cG
	goto aw
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a3 = cJ
	goto ay
aA:
	m.StepsLeft = b - 1
	cL = Fn2635(m, K)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		L = K
		N = a4
		O = 3
		goto b
	}
	a5 = cL
	goto aB
aC:
	m.G0 = q + 16
	a6 = a5
	goto e
v:
	al = p + 12
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = P
	ax = P
	ay = al
	goto F
x:
	an = 0
	c0 = m.G1
	if c0 == 2 {
		goto aH
	}
	Q = n
	a7 = an
	a8 = an
aI:
	c8 = m.G1
	if c8 == 2 {
		goto aJ
	}
	a9 = an
aK:
	df = m.G1
	if df == 0 {
		goto aL
	}
	aq = a7
	ar = a8
aM:
	dh = m.G1
	ba = 0
	if base.B2i32(dh == ba)|base.B2i32(a9 == ba) != 0 {
		goto aN
	}
	bb = Q
aO:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = 1
	du = m.G1
	if du == bd {
		h = n
		i = c
		j = d
		k = am
		l = bd
		goto a
	}
	R = bc
	goto y
aH:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Q = c5
	a7 = c7
	a8 = c6
	goto aI
aQ:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bc = 0
	goto g
aJ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a9 = de
	goto aK
aL:
	dg = m.G0
	ap = dg - 16
	m.G0 = ap
	aq = ap + 12
	ar = ap
	goto aM
aN:
	m.StepsLeft = b - 1
	di = Fn5968(m, Q, aq)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aQ
	}
	bb = di
	goto aO
aP:
	m.G0 = ar + 16
	bc = bb
	goto g
z:
	if R == 0 {
		bM = n
		aM = c
		aN = d
		aO = R
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, _consts[34]))
	S = dw
	goto A
B:
	be = 0
	dy = m.G1
	if dy == 2 {
		goto aR
	}
	T = S
	bg = be
aS:
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	bh = be
aU:
	dM = m.G1
	if dM == 0 {
		goto aV
	}
	x = bg
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	av = T
aY:
	dR = m.G1
	bl = 0
	if base.B2i32(dR == bl)|base.B2i32(bh == bl) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	aw = av
h:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		h = n
		i = c
		j = d
		k = S
		l = 2
		goto a
	}
	U = bn
	goto C
aR:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)))
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	T = dD
	bg = dE
	goto aS
a3:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = x
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bn = 0
	goto i
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bh = dL
	goto aU
aV:
	dN = m.G0
	bi = dN - 16
	m.G0 = bi
	x = bi
	goto aW
aX:
	if T == 0 {
		goto a4
	}
	dP = *(*int32)(unsafe.Add(a, uint32(T+68)))
	at = dP & 16777215
	bj = base.B2i32(255 < uint32(at))
	if bj == 0 {
		goto a5
	}
	bk = bj
a6:
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	av = bk
	goto aY
a4:
	aw = 2
	goto h
a5:
	dQ = *(*int32)(unsafe.Add(a, _consts[35]))
	m.StepsLeft = b - 1
	au = Fn1438(m, dQ, at)
	a = m.M
	b = m.StepsLeft
	if au != 2 {
		aw = au
		goto h
	}
	bk = au
	goto a6
aZ:
	m.StepsLeft = b - 1
	Fn2365(m, 16792454, x)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.G0 = x + 16
	bn = aw
	goto i
D:
	m.StepsLeft = b - 1
	d6 = Fn1953(m, n, U)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = n
		i = c
		j = d
		k = U
		l = 3
		goto a
	}
	bo = d6
	goto E
G:
	r = 0
	d9 = m.G1
	if d9 == 2 {
		goto a7
	}
	bp = r
	bq = r
	br = r
	az = r
	V = r
a8:
	ej = m.G1
	if ej == 2 {
		goto a9
	}
	W = r
ba:
	eq = m.G1
	if eq == 0 {
		goto bb
	}
	z = bp
	X = bq
	Y = br
bc:
	eu = m.G1
	if X != 0 {
		goto bd
	}
	bt = 1
be:
	if bt != 0 {
		goto bf
	}
	Z = z
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	aa = X
bi:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(W == 1) != 0 {
		goto bj
	}
	A = Z
bk:
	eD = m.G1
	if eD == 0 {
		goto bl
	}
	aB = aa
	aC = V
bm:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(W == 2) != 0 {
		goto bn
	}
	bz = az
bo:
	eH = m.G1
	if eH == 0 {
		goto bp
	}
bq:
	bA = A
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eS = m.G1
	if eS == 1 {
		h = ax
		i = c
		j = d
		k = ay
		l = 4
		goto a
	}
	C = bB
	goto H
a7:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bp = ee
	bq = ef
	br = eg
	az = ei
	V = eh
	goto a8
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aG
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = az
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	bB = 0
	goto j
a9:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	W = ep
	goto ba
bb:
	er = m.G0
	bs = er - 16
	m.G0 = bs
	es = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	et = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	z = es
	X = base.B2i32(et == 0)
	Y = bs
	goto bc
bd:
	bt = eu
	goto be
bf:
	ev = m.G1
	bu = 0
	if base.B2i32(ev == bu)|base.B2i32(W == bu) != 0 {
		goto bt
	}
	aA = z
bu:
	ey = m.G1
	if ey == 0 {
		bA = aA
		goto br
	}
	Z = aA
	goto bg
bt:
	m.StepsLeft = b - 1
	ew = Fn2815(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aD = z
		aE = X
		aF = V
		aG = 0
		goto c
	}
	aA = ew
	goto bu
bh:
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bv
	aa = bv
	goto bi
bj:
	m.StepsLeft = b - 1
	eB = Fn2814(m, aa, Z, 7, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eC = m.G1
	if eC == bw {
		aD = Z
		aE = aa
		aF = V
		aG = bw
		goto c
	}
	A = eB
	goto bk
bl:
	bx = A + 20
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = A + 12
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	aB = bx
	aC = by
	goto bm
bn:
	m.StepsLeft = b - 1
	eF = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aD = A
		aE = aB
		aF = aC
		aG = 2
		goto c
	}
	bz = eF
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	goto bq
bs:
	m.G0 = Y + 16
	bB = bA
	goto j
I:
	eU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	s = eU
	goto J
K:
	m.StepsLeft = b - 1
	eW = Fn2632(m, C, s, c, d)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		h = C
		i = c
		j = d
		k = s
		l = 5
		goto a
	}
	o = eW
	goto L
M:
	D = c
	goto N
O:
	if D != 0 {
		aL = C
		goto T
	}
	bC = base.B2i32(o == -1)
	if o == -1 {
		bN = bC
		bO = D
		bP = o
		bQ = s
		goto ab
	}
	aH = bC
	goto P
Q:
	aI = 0
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	E = o
	bE = aI
bw:
	e8 = m.G1
	if e8 == 2 {
		goto bx
	}
	aJ = aI
by:
	ff = m.G1
	if ff == 0 {
		goto bz
	}
	F = bE
	bG = aI
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
bC:
	fi = m.G1
	bH = 0
	if base.B2i32(fi == bH)|base.B2i32(aJ == bH) != 0 {
		goto bD
	}
bE:
	fk = m.G1
	if fk == 0 {
		goto bF
	}
bG:
	fl = m.G1
	if fl == 0 {
		goto bH
	}
	aK = F
bI:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aJ == 1) != 0 {
		goto bJ
	}
bK:
	fp = m.G1
	if fp == 0 {
		goto bL
	}
bM:
	fz = m.G1
	if fz == 1 {
		h = aH
		i = D
		j = o
		k = s
		l = 6
		goto a
	}
	goto R
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	E = e6
	bE = e7
	goto bw
k:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = E
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 8
	goto bM
bx:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aJ = fe
	goto by
bz:
	fg = m.G0
	bF = fg - 16
	m.G0 = bF
	F = bF
	bG = base.B2i32(4294967287 < uint32(E-9))
	goto bA
bB:
	if bG != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, F)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		bJ = F
		bK = 0
		goto k
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	fm = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	aK = fm
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn2494(m, aK, E)
	a = m.M
	b = m.StepsLeft
	bI = 1
	fo = m.G1
	if fo == bI {
		bJ = aK
		bK = bI
		goto k
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = p + 16
	m.StepsLeft = b
	return aL
W:
	fD = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = fD
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16878314, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = ab
		i = aM
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = bN
		i = bO
		j = bP
		k = bQ
		l = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2612(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bL, bM, bN, bO, bP, q, bQ, bR, bS, bT, bU, c, aG, aH, D int32
	var aI, bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, aJ, b4, b5, E, F int32
	var r, b6, aK, b7, b8, b9, ca, cb, ai, cc, cd, ce, s, t, G, cf int32
	var cg, ch, ci, cj, ck, cl, aj, cm, cn, aL, co, cp, aM, aN, cq, cr int32
	var ak, cs, H, ct, cu, aO, cv, aP, cw, aQ, aR, cx, cy, cz, cA, cB int32
	var cC, al, cD, cE, cF, am, cG, f, cH, cI, u, aS, cJ, I, cK, cL int32
	var cM, cN, cO, J, cP, cQ, cR, cS, K, aT, aU, aV, cT, cU, cV, cW int32
	var cX, cY, cZ, aW, c0, aX, aY, an, d, ao, c1, ap, L, aq, c2, aZ int32
	var c3, c4, N, c5, c6, a0, a1, c7, c8, c9, da, db, dc, dd, O, de int32
	var df, dg, P, a2, dh, Q, di, a3, a4, dj, a5, dk, v, g, dl, a6 int32
	var dm, ar, dn, do, dp, dq, dr, ds, dt, a7, du, dv, dw, dx, dy, dz int32
	var dA, a8, dB, a9, ba, w, bb, dC, dD, bc, dE, dF, bd, as, dG, dH int32
	var dI, dJ, dK, dL, be, dM, dN, dO, dP, dQ, bf, dR, x, dS, bg, dT int32
	var R, dU, dV, dW, S, dX, bh, bi, bj, dY, o, dZ, d0, d1, T, U int32
	var d2, d3, d4, d5, d6, d7, at, d8, d9, ea, y, z, V, eb, ec, ed int32
	var ee, ef, eg, eh, au, ei, ej, bk, ek, el, bl, bm, em, en, av, eo int32
	var W, ep, eq, bn, er, bo, es, bp, bq, et, eu, ev, ew, ex, ey, aw int32
	var ez, eA, eB, ax, eC, A, eD, br, bs, ay, X, eE, Y, eF, eG, eH int32
	var eI, eJ, Z, eK, eL, eM, eN, aa, bt, bu, bv, eO, eP, eQ, eR, eS int32
	var eT, eU, bw, eV, bx, by, az, e, aA, eW, aB, ab, aC, eX, bz, eY int32
	var eZ, ac, e0, e1, bA, bB, e2, e3, e4, e5, e6, e7, e8, ad, e9, fa int32
	var fb, ae, fc, af, fd, bC, bD, bE, bF, fe, ff, fg, bG, bH, ag, aD int32
	var B, ah, fh, fi, bI, aE, bJ, bK, fj, fk, fl, fm, aF, fn, i, j int32
	var k, l, n, fo, fp, fq, fr, fs, ft, C, fu, fv, fw int32
	_ = fk
	p = 0
	bL = m.G1
	if bL == 2 {
		goto l
	}
	c = l0
	aG = p
	aH = p
	D = p
	aI = p
m:
	bV = m.G1
	if bV == 2 {
		goto n
	}
	h = p
o:
	b2 = m.G1
	if b2 == 0 {
		goto p
	}
	E = aG
	F = aH
	r = aI
q:
	b6 = m.G1
	aK = 0
	if base.B2i32(b6 == aK)|base.B2i32(h == aK) != 0 {
		goto r
	}
	f = F
s:
	cH = m.G1
	cI = m.G1
	if cI != 0 {
		goto t
	}
	u = base.B2i32(f < 0)
u:
	if u != 0 {
		goto v
	}
	aS = 1
w:
	if aS != 0 {
		goto x
	}
	a4 = u
y:
	dj = m.G1
	if dj == 0 {
		goto z
	}
	v = a4
	g = D
A:
	dl = m.G1
	if v != 0 {
		goto B
	}
	a6 = 1
C:
	if a6 != 0 {
		goto D
	}
	bg = v
E:
	dT = m.G1
	if dT != 0 {
		goto F
	}
	R = r + 12
G:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	S = R
I:
	dX = m.G1
	if dX == 0 {
		goto J
	}
	bi = S
K:
	bj = bi
L:
	dY = m.G1
	if dY != 0 {
		goto M
	}
	o = base.B2i32(0 <= f)
N:
	dZ = m.G1
	if dZ == 0 {
		goto O
	}
	T = c
	U = f
P:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	A = U
R:
	eD = m.G1
	if eD == 0 {
		goto S
	}
	bs = T
T:
	ay = bs
	X = A
U:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	af = o
W:
	fd = m.G1
	if af != 0 {
		goto X
	}
	bC = 1
Y:
	if bC == 0 {
		aF = af
		goto f
	}
	bD = ay
	bE = af
	bF = X
Z:
	fe = m.G1
	if fe == 0 {
		goto aa
	}
	bG = bD
	bH = g
ab:
	ag = bG
	aD = bE
	B = bF
	ah = bH
g:
	fh = m.G1
	fi = m.G1
	if fi != 0 {
		goto ac
	}
	bI = 0
	aE = bI
	bJ = base.B2i32(B < bI)
ad:
	if bJ != 0 {
		goto ae
	}
	bK = 1
af:
	if bK != 0 {
		goto ag
	}
ah:
	fm = m.G1
	if fm == 0 {
		goto ai
	}
aj:
	aF = aE
f:
	fn = m.G1
	if fn == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bQ
	aG = bU
	aH = bR
	D = bS
	aI = bT
	goto m
a:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = n
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = r
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 20
	m.StepsLeft = b
	return 0
n:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto o
p:
	b3 = m.G0
	aJ = b3 - 16
	m.G0 = aJ
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	b5 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = b5
	F = b4
	r = aJ
	goto q
r:
	b7 = m.G1
	if b7 == 2 {
		goto al
	}
	s = F
	t = E
	G = 67117056
am:
	cf = m.G1
	if cf == 2 {
		goto an
	}
	aj = 0
ao:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto ap
	}
	aL = base.B2i32(s == -2)
aq:
	if cm|aL == 0 {
		goto ar
	}
as:
	cp = m.G1
	aM = 0
	if base.B2i32(cp == aM)|base.B2i32(aj == aM) != 0 {
		goto at
	}
	ak = s
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	H = ak
aw:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(aj == 1) != 0 {
		goto ax
	}
	aP = H
ay:
	cw = m.G1
	if cw == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cG = m.G1
	if cG == 1 {
		i = c
		j = E
		k = F
		l = D
		n = 0
		goto a
	}
	f = am
	goto s
al:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 12
	cb = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	s = cc
	t = cd
	G = ce
	goto am
h:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aR
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(al))) = aQ
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = G
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	am = 0
	goto d
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aj = cl
	goto ao
ap:
	aL = 0
	goto aq
ar:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if co != 47 {
		H = s
		goto aw
	}
	goto as
at:
	aN = 0
	m.StepsLeft = b - 1
	cq = Fn8083(m, t, G, aN)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aQ = s
		aR = aN
		goto h
	}
	ak = cq
	goto au
av:
	am = ak
	goto d
ax:
	m.StepsLeft = b - 1
	cu = Fn8068(m, H, t, G)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cv = m.G1
	if cv == aO {
		aQ = H
		aR = aO
		goto h
	}
	aP = cu
	goto ay
az:
	am = aP
	goto d
t:
	u = E
	goto u
v:
	aS = cH
	goto w
x:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto aA
	}
	Q = u
aB:
	di = m.G1
	if Q != 0 {
		goto aC
	}
	a3 = 1
aD:
	if a3 == 0 {
		aF = Q
		goto f
	}
	a4 = Q
	goto y
aA:
	I = 0
	cK = m.G1
	if cK == 2 {
		goto aE
	}
	K = f
	aT = I
	aU = I
	aV = I
aF:
	cT = m.G1
	if cT == 2 {
		goto aG
	}
	aW = I
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
	an = aT
	d = aU
	ao = aV
aJ:
	c1 = m.G1
	if c1 == 0 {
		goto aK
	}
	L = an
	aq = ao
aL:
	c2 = m.G1
	aZ = 0
	if base.B2i32(c2 == aZ)|base.B2i32(aW == aZ) != 0 {
		goto aM
	}
	N = L
aN:
	c5 = m.G1
	if c5 == 0 {
		goto aO
	}
	a0 = N
aP:
	a1 = a0
aQ:
	c7 = m.G1
	if c7 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a2 = 1
	dh = m.G1
	if dh == a2 {
		i = c
		j = u
		k = f
		l = D
		n = a2
		goto a
	}
	Q = P
	goto aB
aE:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 16
	cO = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	cQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cP
	aT = cR
	aU = cQ
	aV = cS
	goto aF
aS:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aq
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 16
	P = 0
	goto b
aG:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aW = cZ
	goto aH
aI:
	m.StepsLeft = b - 1
	aX = Fn8209(m, 40)
	a = m.M
	b = m.StepsLeft
	aY = 0
	an = aY
	d = aX
	ao = base.B2i32(aX == aY)
	goto aJ
aK:
	if ao != 0 {
		a1 = an
		goto aQ
	}
	m.StepsLeft = b - 1
	ap = Fn8209(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if ap != 0 {
		L = ap
		aq = d + 28
		goto aL
	}
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	P = 0
	goto b
aM:
	m.StepsLeft = b - 1
	c3 = Fn8063(m, K, L, 4096, 0, aq)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto aS
	}
	N = c3
	goto aN
aO:
	if N == 0 {
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(d)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = K
		a0 = d
		goto aP
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	Fn8210(m, c6)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = N
	P = 0
	goto b
aR:
	P = a1
	goto b
aC:
	a3 = di
	goto aD
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a5
	dk = *(*int32)(unsafe.Add(a, _consts[37]))
	v = dk
	g = a5
	goto A
B:
	a6 = dl
	goto C
D:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 2) != 0 {
		goto aT
	}
	x = v
aU:
	dS = m.G1
	if dS == 0 {
		goto aV
	}
	bg = x
	goto E
aT:
	ar = 0
	dn = m.G1
	if dn == 2 {
		goto aW
	}
	a7 = ar
aX:
	du = m.G1
	if du == 2 {
		goto aY
	}
	a8 = ar
aZ:
	dB = m.G1
	if dB == 0 {
		goto a0
	}
	ba = g
	w = a7
	bb = ar
a1:
	dC = m.G1
	if dC == 0 {
		goto a2
	}
a3:
	dD = m.G1
	bc = 0
	if base.B2i32(dD == bc)|base.B2i32(a8 == bc) != 0 {
		goto a4
	}
a5:
	dF = m.G1
	if dF != 0 {
		goto a6
	}
	bd = 1
a7:
	as = bd
i:
	dG = m.G1
	if dG == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dR = m.G1
	if dR == 1 {
		i = c
		j = v
		k = f
		l = g
		n = 2
		goto a
	}
	x = bf
	goto aU
aW:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a7 = dt
	goto aX
a9:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + be
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = w
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + be
	bf = 0
	goto j
aY:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	a8 = dA
	goto aZ
a0:
	a9 = g - 33
	ba = a9
	w = 0
	bb = base.B2i32(15 < uint32(a9))
	goto a1
a2:
	if bb != 0 {
		as = w
		goto i
	}
	if int32(1)<<(uint(ba)%32)&33025 == 0 {
		as = w
		goto i
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn2932(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto a9
	}
	goto a5
a6:
	bd = w
	goto a7
a8:
	bf = as
	goto j
aV:
	if x != 0 {
		bj = x
		goto L
	}
	ag = c
	aD = x
	B = f
	ah = g
	goto g
F:
	R = bg
	goto G
H:
	m.StepsLeft = b - 1
	dV = Fn6458(m, 1684, R)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		i = c
		j = R
		k = f
		l = g
		n = 3
		goto a
	}
	S = dV
	goto I
J:
	bh = base.B2i32(S == 0)
	if S == 0 {
		ag = c
		aD = bh
		B = f
		ah = g
		goto g
	}
	bi = bh
	goto K
M:
	o = bj
	goto N
O:
	if o != 0 {
		ay = c
		X = f
		goto U
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = d1
	U = d0
	goto P
Q:
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	y = U
	z = T
	V = 67117056
bb:
	eb = m.G1
	if eb == 2 {
		goto bc
	}
	au = 0
bd:
	ei = m.G1
	ej = m.G1
	if ej != 0 {
		goto be
	}
	bk = base.B2i32(y == -2)
bf:
	if ei|bk == 0 {
		goto bg
	}
bh:
	el = m.G1
	bl = 0
	if base.B2i32(el == bl)|base.B2i32(au == bl) != 0 {
		goto bi
	}
	av = y
bj:
	eo = m.G1
	if eo == 0 {
		goto bk
	}
	W = av
bl:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(au == 1) != 0 {
		goto bm
	}
	bo = W
bn:
	es = m.G1
	if es == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eC = m.G1
	if eC == 1 {
		i = T
		j = o
		k = U
		l = g
		n = 4
		goto a
	}
	A = ax
	goto R
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(at)))
	d9 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(at)+8))
	y = d8
	z = d9
	V = ea
	goto bb
k:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = bq
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = V
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 12
	ax = 0
	goto e
bc:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	au = eh
	goto bd
be:
	bk = 0
	goto bf
bg:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ek != 47 {
		W = y
		goto bl
	}
	goto bh
bi:
	bm = 0
	m.StepsLeft = b - 1
	em = Fn8083(m, z, V, bm)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		bp = y
		bq = bm
		goto k
	}
	av = em
	goto bj
bk:
	ax = av
	goto e
bm:
	m.StepsLeft = b - 1
	eq = Fn8068(m, W, z, V)
	a = m.M
	b = m.StepsLeft
	bn = 1
	er = m.G1
	if er == bn {
		bp = W
		bq = bn
		goto k
	}
	bo = eq
	goto bn
bo:
	ax = bo
	goto e
S:
	br = base.B2i32(A < 0)
	if A < 0 {
		bD = br
		bE = o
		bF = A
		goto Z
	}
	bs = br
	goto T
V:
	Y = 0
	eF = m.G1
	if eF == 2 {
		goto bp
	}
	aa = X
	bt = Y
	bu = Y
	bv = Y
bq:
	eO = m.G1
	if eO == 2 {
		goto br
	}
	bw = Y
bs:
	eV = m.G1
	if eV == 0 {
		goto bt
	}
	az = bt
	e = bu
	aA = bv
bu:
	eW = m.G1
	if eW == 0 {
		goto bv
	}
	ab = az
	aC = aA
bw:
	eX = m.G1
	bz = 0
	if base.B2i32(eX == bz)|base.B2i32(bw == bz) != 0 {
		goto bx
	}
	ac = ab
by:
	e0 = m.G1
	if e0 == 0 {
		goto bz
	}
	bA = ac
bA:
	bB = bA
bB:
	e2 = m.G1
	if e2 == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fc = m.G1
	if fc == 1 {
		i = ay
		j = o
		k = X
		l = g
		n = 5
		goto a
	}
	af = ae
	goto W
bp:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = eK
	bt = eM
	bu = eL
	bv = eN
	goto bq
bD:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aC
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 16
	ae = 0
	goto c
br:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bw = eU
	goto bs
bt:
	m.StepsLeft = b - 1
	bx = Fn8209(m, 40)
	a = m.M
	b = m.StepsLeft
	by = 0
	az = by
	e = bx
	aA = base.B2i32(bx == by)
	goto bu
bv:
	if aA != 0 {
		bB = az
		goto bB
	}
	m.StepsLeft = b - 1
	aB = Fn8209(m, 4096)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aB
	if aB != 0 {
		ab = aB
		aC = e + 28
		goto bw
	}
	m.StepsLeft = b - 1
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
	ae = 0
	goto c
bx:
	m.StepsLeft = b - 1
	eY = Fn8063(m, aa, ab, 4096, 0, aC)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bD
	}
	ac = eY
	goto by
bz:
	if ac == 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = 4294967296
		*(*int64)(unsafe.Add(a, uint32(e)+20)) = 17592186044416
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = aa
		bA = e
		goto bA
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	m.StepsLeft = b - 1
	Fn8210(m, e1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[36])) = ac
	ae = 0
	goto c
bC:
	ae = bB
	goto c
X:
	bC = fd
	goto Y
aa:
	ff = 18818292
	fg = *(*int32)(unsafe.Add(a, _consts[36]))
	bG = ff
	bH = fg
	goto ab
ac:
	aE = aD
	bJ = ag
	goto ad
ae:
	bK = fh
	goto af
ag:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(h == 6) != 0 {
		goto bE
	}
bF:
	goto ah
bE:
	m.StepsLeft = b - 1
	fk = Fn8058(m, B)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		i = ag
		j = aE
		k = B
		l = ah
		n = 6
		goto a
	}
	goto bF
ai:
	*(*int32)(unsafe.Add(a, _consts[36])) = ah
	goto aj
ak:
	m.G0 = r + 16
	m.StepsLeft = b
	return aF
}
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, be, bf, bg, bh, bi, o, bj, bk, bl, bm, bn, r, s, l, t int32
	var av, bo, bp, bq, br, bs, bt, bu, d, bv, bw, n, aw, bx, ax, by int32
	var bz, u, bA, bB, bC, bD, bE, bF, F, bG, bH, bI, v, G, H, bJ int32
	var bK, bL, bM, bN, bO, bP, I, bQ, ay, bR, bS, J, bT, az, bU, bV int32
	var aA, aB, bW, bX, bY, bZ, b0, b1, K, b2, b3, b4, aC, b5, b6, e int32
	var b7, b8, b9, ca, cb, cc, cd, ce, L, cf, cg, ch, ci, cj, ck, cl int32
	var cm, aD, aE, cn, co, cp, cq, cr, N, cs, ct, cu, w, O, aF, cv int32
	var cw, cx, cy, cz, cA, cB, aG, cC, cD, P, cE, aH, aI, cF, cG, aJ int32
	var cH, cI, cJ, cK, cL, cM, cN, Q, cO, cP, cQ, aK, cR, aL, cS, cT int32
	var cU, cV, cW, cX, aM, cY, cZ, c0, c1, c2, aN, c3, c, c4, c5, c6 int32
	var x, c7, R, c8, c9, da, db, dc, S, dd, de, df, T, j, aO, dg int32
	var dh, di, dj, dk, dl, dm, U, dn, do, V, aP, y, dp, dq, dr, aQ int32
	var ds, dt, W, du, z, dv, dw, aR, dx, aS, dy, aT, aU, dz, dA, dB int32
	var dC, dD, dE, X, dF, dG, dH, aV, dI, A, dJ, aW, dK, dL, dM, dN int32
	var dO, Y, dP, dQ, dR, Z, B, aX, dS, dT, dU, dV, dW, dX, dY, aY int32
	var dZ, d0, aa, d1, aZ, d2, d3, d4, d5, d6, d7, d8, d9, ab, ea, eb int32
	var ec, ed, ee, ef, eg, p, eh, ac, ei, ej, ek, el, em, ad, en, eo int32
	var ep, ae, k, a0, eq, er, es, et, eu, ev, ew, af, ex, ey, ag, a1 int32
	var C, ez, eA, eB, a2, eC, eD, ah, eE, ai, eF, eG, a3, eH, eI, a4 int32
	var a5, eJ, eK, eL, eM, eN, eO, aj, eP, eQ, eR, eS, eT, a6, eU, eV int32
	var eW, eX, eY, ak, eZ, e0, e1, al, D, a7, e2, e3, e4, e5, e6, e7 int32
	var e8, a8, e9, fa, am, fb, a9, fc, fd, fe, ff, fg, fh, fi, fj, an int32
	var fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, ao, fu, fv, fw, E, ap int32
	var aq, fx, fy, fz, fA, fB, fC, fD, ar, fE, ba, fF, fG, as, fH, bb int32
	var fI, fJ, bc, bd, fK, fL, fM, fN, fO, fP, at, fQ, fR, fS, fT, fU int32
	var f, g, h, i, fV, fW, fX, fY, fZ, f0, q, f1, f2, f3 int32
	_, _, _ = d2, eG, fc
	au = 0
	be = m.G1
	if be == 2 {
		goto n
	}
	r = l0
	s = l1
	l = l2
	t = l3
	av = au
o:
	bo = m.G1
	if bo == 2 {
		goto p
	}
	d = au
q:
	bv = m.G1
	bw = m.G1
	if bw != 0 {
		goto r
	}
	n = base.B2i32(s != 20)
s:
	if n != 0 {
		goto t
	}
	aw = 1
u:
	if aw != 0 {
		goto v
	}
	e = r
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 2) != 0 {
		goto x
	}
	c = n
y:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 3) != 0 {
		goto z
	}
	x = l
A:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(d == 4) != 0 {
		goto B
	}
	A = x
C:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 5) != 0 {
		goto D
	}
E:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 6) != 0 {
		goto F
	}
	p = A
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 7) != 0 {
		goto H
	}
I:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 8) != 0 {
		goto J
	}
K:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(d == 9) != 0 {
		goto L
	}
M:
	fU = m.G1
	if fU == 0 {
		goto N
	}
	m.StepsLeft = b
	return
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r = bj
	s = bn
	l = bk
	t = bl
	av = bm
	goto o
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = i
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 20
	m.StepsLeft = b
	return
p:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	d = bu
	goto q
r:
	n = av
	goto s
t:
	aw = bv
	goto u
v:
	bx = m.G1
	ax = 0
	if base.B2i32(bx == ax)|base.B2i32(d == ax) != 0 {
		goto O
	}
	u = r
P:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(d == 1) != 0 {
		goto Q
	}
R:
	b6 = m.G1
	if b6 == 0 {
		goto S
	}
	e = u
	goto w
O:
	m.StepsLeft = b - 1
	by = Fn6022(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		f = r
		g = l
		h = n
		i = 0
		goto a
	}
	u = by
	goto P
Q:
	bB = m.G1
	if bB == 2 {
		goto T
	}
	v = 16831629
	G = 20
	H = u
U:
	bJ = m.G1
	if bJ == 2 {
		goto V
	}
	I = 0
W:
	bQ = m.G1
	ay = 0
	if base.B2i32(bQ == ay)|base.B2i32(I == ay) != 0 {
		goto X
	}
	J = v
Y:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(I == 1) != 0 {
		goto Z
	}
aa:
	bV = m.G1
	if bV == 0 {
		goto ab
	}
ac:
	aC = 1
	b5 = m.G1
	if b5 == aC {
		f = u
		g = l
		h = n
		i = aC
		goto a
	}
	goto R
T:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 12
	bF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(F)))
	bH = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(F)+8))
	v = bG
	G = bH
	H = bI
	goto U
b:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aA
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = H
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto ac
V:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	I = bP
	goto W
X:
	m.StepsLeft = b - 1
	bR = Fn2451(m, v, G, H)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aA = v
		aB = 0
		goto b
	}
	J = bR
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2474(m, J)
	a = m.M
	b = m.StepsLeft
	az = 1
	bU = m.G1
	if bU == az {
		aA = J
		aB = az
		goto b
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	b8 = m.G1
	if b8 == 2 {
		goto ad
	}
	L = 0
ae:
	cf = m.G1
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aD = 0
ag:
	if base.B2i32(cf == 0)|base.B2i32(aD == 0) != 0 {
		goto ah
	}
	aL = L
ai:
	cS = m.G1
	if cS == 0 {
		aN = aL
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c3 = m.G1
	if c3 == 1 {
		f = e
		g = l
		h = n
		i = 2
		goto a
	}
	c = aN
	goto y
ad:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	L = ce
	goto ae
aj:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + aM
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = L
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aM
	aN = 0
	goto c
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = cm
	goto ag
ah:
	aE = 0
	cn = m.G1
	if cn == 2 {
		goto ak
	}
	w = 16943073
	O = 1
	aF = aE
al:
	cv = m.G1
	if cv == 2 {
		goto am
	}
	aG = aE
an:
	cC = m.G1
	if cC == 0 {
		goto ao
	}
	P = aF
ap:
	cE = m.G1
	aH = 0
	if base.B2i32(cE == aH)|base.B2i32(aG == aH) != 0 {
		goto aq
	}
	aJ = w
ar:
	cH = m.G1
	if cH == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cR = m.G1
	if cR == 1 {
		goto aj
	}
	aL = aK
	goto ai
ak:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	ct = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	w = cs
	O = ct
	aF = cu
	goto al
at:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 12
	aK = 0
	goto d
am:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aG = cB
	goto an
ao:
	cD = *(*int32)(unsafe.Add(a, _consts[5]))
	P = cD
	goto ap
aq:
	aI = 0
	m.StepsLeft = b - 1
	cF = Fn5906(m, P, w, O, aI)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto at
	}
	aJ = cF
	goto ar
as:
	aK = aJ
	goto d
z:
	m.StepsLeft = b - 1
	c5 = Fn6022(m, l, 4096)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = e
		g = l
		h = c
		i = 3
		goto a
	}
	x = c5
	goto A
B:
	R = 0
	c8 = m.G1
	if c8 == 2 {
		goto au
	}
	T = c
	j = x
	aO = R
av:
	dg = m.G1
	if dg == 2 {
		goto aw
	}
	U = R
ax:
	dn = m.G1
	if dn == 0 {
		goto ay
	}
	aP = R
	y = aO
az:
	dp = m.G1
	if dp == 0 {
		goto aA
	}
aB:
	dr = m.G1
	aQ = 0
	if base.B2i32(dr == aQ)|base.B2i32(U == aQ) != 0 {
		goto aC
	}
	W = j
aD:
	du = m.G1
	if du == 0 {
		goto aE
	}
aF:
	z = W
aG:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(U == 1) != 0 {
		goto aH
	}
	aS = z
aI:
	dy = m.G1
	if dy == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dI = m.G1
	if dI == 1 {
		f = e
		g = x
		h = c
		i = 4
		goto a
	}
	A = aV
	goto C
au:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(S)))
	de = *(*int32)(unsafe.Add(a, uint32(S)+4))
	df = *(*int32)(unsafe.Add(a, uint32(S)+8))
	T = dd
	j = de
	aO = df
	goto av
f:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = aU
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = y
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	aV = 0
	goto e
aw:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	U = dm
	goto ax
ay:
	do = m.G0
	V = do - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = j
	aP = base.B2i32(j == 0)
	y = V
	goto az
aA:
	if aP != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	dq = *(*int32)(unsafe.Add(a, uint32(j)))
	if dq&31 == 5 {
		z = j
		goto aG
	}
g:
	goto aB
aC:
	m.StepsLeft = b - 1
	ds = Fn4447(m, j, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aT = j
		aU = 0
		goto f
	}
	W = ds
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	goto aF
aH:
	m.StepsLeft = b - 1
	dw = Fn5987(m, T, z)
	a = m.M
	b = m.StepsLeft
	aR = 1
	dx = m.G1
	if dx == aR {
		aT = z
		aU = aR
		goto f
	}
	aS = dw
	goto aI
aJ:
	m.G0 = y + 16
	aV = aS
	goto e
D:
	aW = 0
	dK = m.G1
	if dK == 2 {
		goto aK
	}
	Z = c
	B = 16957001
	aX = aW
aL:
	dS = m.G1
	if dS == 2 {
		goto aM
	}
	aY = aW
aN:
	dZ = m.G1
	if dZ == 0 {
		goto aO
	}
	aa = aX
aP:
	d1 = m.G1
	aZ = 0
	if base.B2i32(d1 == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aQ
	}
h:
	ed = m.G1
	if ed == 1 {
		f = e
		g = A
		h = c
		i = 5
		goto a
	}
	goto E
aK:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(Y)))
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	Z = dP
	B = dQ
	aX = dR
	goto aL
aR:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aa
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto h
aM:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aY = dY
	goto aN
aO:
	m.StepsLeft = b - 1
	d0 = Fn8202(m, B)
	a = m.M
	b = m.StepsLeft
	aa = d0
	goto aP
aQ:
	m.StepsLeft = b - 1
	d2 = Fn5919(m, Z, B, aa)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aR
	}
	goto h
F:
	m.StepsLeft = b - 1
	ef = Fn6022(m, t, 4096)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = e
		g = A
		h = c
		i = 6
		goto a
	}
	p = ef
	goto G
H:
	ac = 0
	ei = m.G1
	if ei == 2 {
		goto aS
	}
	ae = c
	k = p
	a0 = ac
aT:
	eq = m.G1
	if eq == 2 {
		goto aU
	}
	af = ac
aV:
	ex = m.G1
	if ex == 0 {
		goto aW
	}
	a1 = ac
	C = a0
aX:
	ez = m.G1
	if ez == 0 {
		goto aY
	}
aZ:
	eB = m.G1
	a2 = 0
	if base.B2i32(eB == a2)|base.B2i32(af == a2) != 0 {
		goto a0
	}
	ah = k
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
a3:
	ai = ah
a4:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(af == 1) != 0 {
		goto a5
	}
a6:
	eI = m.G1
	if eI == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		f = e
		g = p
		h = c
		i = 7
		goto a
	}
	goto I
aS:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 12
	em = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(em)))
	en = *(*int32)(unsafe.Add(a, uint32(ad)))
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = en
	k = eo
	a0 = ep
	goto aT
j:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = a5
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ae
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = C
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	goto i
aU:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	af = ew
	goto aV
aW:
	ey = m.G0
	ag = ey - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = k
	a1 = base.B2i32(k == 0)
	C = ag
	goto aX
aY:
	if a1 != 0 {
		goto k
	}
	if k&3 != 0 {
		goto k
	}
	eA = *(*int32)(unsafe.Add(a, uint32(k)))
	if eA&31 == 5 {
		ai = k
		goto a4
	}
k:
	goto aZ
a0:
	m.StepsLeft = b - 1
	eC = Fn4447(m, k, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a4 = k
		a5 = 0
		goto j
	}
	ah = eC
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ah
	goto a3
a5:
	m.StepsLeft = b - 1
	eG = Fn5987(m, ae, ai)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eH = m.G1
	if eH == a3 {
		a4 = ai
		a5 = a3
		goto j
	}
	goto a6
a7:
	m.G0 = C + 16
	goto i
J:
	a6 = 0
	eU = m.G1
	if eU == 2 {
		goto a8
	}
	al = c
	D = 16943024
	a7 = a6
a9:
	e2 = m.G1
	if e2 == 2 {
		goto ba
	}
	a8 = a6
bb:
	e9 = m.G1
	if e9 == 0 {
		goto bc
	}
	am = a7
bd:
	fb = m.G1
	a9 = 0
	if base.B2i32(fb == a9)|base.B2i32(a8 == a9) != 0 {
		goto be
	}
l:
	fn = m.G1
	if fn == 1 {
		f = e
		g = p
		h = c
		i = 8
		goto a
	}
	goto K
a8:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	al = eZ
	D = e0
	a7 = e1
	goto a9
bf:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(an))) = al
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto l
ba:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	a8 = e8
	goto bb
bc:
	m.StepsLeft = b - 1
	fa = Fn8202(m, D)
	a = m.M
	b = m.StepsLeft
	am = fa
	goto bd
be:
	m.StepsLeft = b - 1
	fc = Fn5919(m, al, D, am)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto bf
	}
	goto l
L:
	fp = m.G1
	if fp == 2 {
		goto bg
	}
	E = e
	ap = s
	aq = c
bh:
	fx = m.G1
	if fx == 2 {
		goto bi
	}
	ar = 0
bj:
	fE = m.G1
	ba = 0
	if base.B2i32(fE == ba)|base.B2i32(ar == ba) != 0 {
		goto bk
	}
	as = E
bl:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(ar == 1) != 0 {
		goto bm
	}
bn:
	fJ = m.G1
	if fJ == 0 {
		goto bo
	}
bp:
	fT = m.G1
	if fT == 1 {
		f = e
		g = p
		h = c
		i = 9
		goto a
	}
	goto M
bg:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 12
	ft = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	fv = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	E = fu
	ap = fv
	aq = fw
	goto bh
m:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bd
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(at))) = bc
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aq
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	goto bp
bi:
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA - 4
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	ar = fD
	goto bj
bk:
	m.StepsLeft = b - 1
	fF = Fn2451(m, E, ap, aq)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		bc = E
		bd = 0
		goto m
	}
	as = fF
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn2474(m, as)
	a = m.M
	b = m.StepsLeft
	bb = 1
	fI = m.G1
	if fI == bb {
		bc = as
		bd = bb
		goto m
	}
	goto bn
bo:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2866(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, at, au, av, aw, ax, h, ay, az, aA, aB, aC, aD, c, P, Q int32
	var x, R, S, aE, aF, aG, aH, aI, aJ, aK, y, aL, aM, T, z, q int32
	var aN, A, U, r, V, aO, B, W, aP, o, C, X, aQ, s, D, E int32
	var aR, aS, Y, aT, aU, aV, aW, Z, aX, aa, aY, ab, F, ac, aZ, t int32
	var e, G, f, a0, b, a1, a2, ad, ae, a3, u, H, af, a4, a5, a6 int32
	var i, a7, ag, ah, v, ai, aj, I, a8, ak, j, k, l, J, K, L int32
	var a9, al, ba, bb, p, am, w, bc, bd, be, N, O, bf, an, bg, bh int32
	var bi, ao, ap, aq, ar, as, bj, bk, bl, bm, bn, bo, n, bp, bq, br int32
	var bs int64
	g = 0
	at = m.G1
	if at == 2 {
		goto e
	}
	c = l0
	P = g
	Q = g
	x = g
	R = g
	S = g
f:
	aE = m.G1
	if aE == 2 {
		goto g
	}
	y = g
h:
	aL = m.G1
	if aL == 0 {
		goto i
	}
	z = Q
	q = S
j:
	aN = m.G1
	if aN == 0 {
		goto k
	}
	t = P
	e = z
	G = x
	f = R
l:
	a0 = m.G1
	if a0 == 0 {
		goto m
	}
	J = t
	K = G
	L = f
n:
	a9 = m.G1
	al = 0
	if base.B2i32(a9 == al)|base.B2i32(y == al) != 0 {
		goto o
	}
p:
	bb = m.G1
	if bb == 0 {
		goto b
	}
	p = J
	am = K
	w = L
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	N = e
	O = am
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(y == 1) != 0 {
		goto t
	}
u:
	bh = m.G1
	if bh == 0 {
		goto v
	}
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
x:
	m.StepsLeft = d
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	az = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c = ay
	P = az
	Q = aD
	x = aA
	R = aB
	S = aC
	goto f
c:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = as
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = q
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 24
	m.StepsLeft = d
	return
g:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	y = aK
	goto h
i:
	aM = m.G0
	T = aM - 16
	m.G0 = T
	z = base.B2i32(c == 0)
	q = T
	goto j
k:
	if z != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	if U == A {
		goto y
	}
	o = U
	C = x
z:
	X = o + 156
	if o != 0 {
		goto A
	}
B:
	s = o
	D = C
	E = X
d:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if aR == 1 {
		goto C
	}
D:
	if s == 0 {
		goto E
	}
	Z = s + 328
F:
	aX = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aX
G:
	ab = D
	F = E
	ac = aa
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(F)))
	t = aZ
	e = ac
	G = ab
	f = F
	goto l
I:
	aY = *(*int32)(unsafe.Add(a, uint32(o+328)))
	ab = C
	F = X
	ac = aY
	goto H
y:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = r
	V = 156
	aO = base.B2i32(r == 0)
	if r == 0 {
		s = A
		D = aO
		E = V
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(r+28)))
	W = base.B2i32(B == 0)
	if B == 0 {
		s = A
		D = W
		E = V
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(B+12)))
	o = aP
	C = W
	goto z
A:
	aQ = *(*int32)(unsafe.Add(a, _consts[26]))
	if aQ == 0 {
		goto I
	}
	goto B
C:
	aS = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if aT != 0 {
		Z = Y
		goto F
	}
	goto D
E:
	aU = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	aa = aW
	goto G
m:
	if t != 0 {
		p = t
		am = G
		w = f
		goto q
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(e+16))))
	a1 = base.B2i32(b&256 == 0)
	if b&256 == 0 {
		j = b
		k = a1
		l = f
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	ad = 0
	ae = base.B2i32(a2 == ad)
	if ae == ad {
		goto J
	}
	a5 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = a5
		k = ae
		l = f
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	i = a6
K:
	bs = *(*int64)(unsafe.Add(a, uint32(i+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ag = base.I32_wrap_i64(int64(uint64(bs*base.I64_extend_i32_u(c-a7)) >> 48))
	ah = int32(1) << (uint(ag) % 32)
	v = i + int32(uint32(ag)>>3)&8188 + 1852
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	aj = ah & ai
	if aj != 0 {
		j = i
		k = aj
		l = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = int32(int64(ah) | int64(ai))
	I = i + 24
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	ak = a8 + 1
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(ak)
	j = I
	k = ak
	l = v
a:
	J = j
	K = k
	L = l
	goto n
J:
	a3 = base.B2i32(b&64 == 0)
	if b&64 == 0 {
		j = b
		k = a3
		l = f
		goto a
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	af = *(*int32)(unsafe.Add(a, uint32(H+36)))
	a4 = base.B2i32(base.B2i32(b&128 == u)&base.B2i32(e != af) == u)
	if base.B2i32(b&128 == u)&base.B2i32(e != af) == u {
		i = H
		goto K
	}
	j = H
	k = a4
	l = f
	goto a
o:
	m.StepsLeft = d - 1
	Fn2864(m, e, c)
	a = m.M
	d = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		ao = J
		ap = e
		aq = K
		ar = L
		as = 0
		goto c
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	be = *(*int32)(unsafe.Add(a, uint32(p+4)))
	N = be
	O = bd
	goto s
t:
	m.StepsLeft = d - 1
	m.T0[N].(func(*base.Module, int32, int32))(m, c, O)
	a = m.M
	d = m.StepsLeft
	an = 1
	bg = m.G1
	if bg == an {
		ao = p
		ap = N
		aq = O
		ar = w
		as = an
		goto c
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	goto b
w:
	m.G0 = q + 16
	goto x
}
func Fn3419(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, T, U, V, W, X, v, Y, Z, aa, c, j, E, ab, ac, ad int32
	var ae, af, ag, ah, d, ai, l, aj, ak, n, al, F, am, an, k, ao int32
	var w, ap, o, aq, ar, G, as, e, at, f, H, p, q, I, J, K int32
	var L, au, N, x, av, aw, r, ax, ay, az, O, y, aA, aB, s, aC int32
	var aD, aE, P, z, aF, aG, t, aH, aI, aJ, Q, A, aK, aL, u, aM int32
	var aN, aO, R, S, aP, aQ, B, aR, aS, aT, g, h, i, aU, aV, aW int32
	var aX, aY, aZ, C, a0, a1, a2 int32
	D = 0
	T = m.G1
	if T == 2 {
		goto d
	}
	c = l0
	j = l1
	E = D
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	d = D
g:
	ai = m.G1
	if ai != 0 {
		goto h
	}
	l = base.B2i32(c == 2)
i:
	aj = m.G1
	if aj == 0 {
		goto j
	}
	n = l
k:
	al = m.G1
	F = 0
	if base.B2i32(al == F)|base.B2i32(d == F) != 0 {
		goto l
	}
	k = n
m:
	ao = m.G1
	if ao == 0 {
		goto n
	}
	o = k
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
	e = o
q:
	at = m.G1
	if at == 0 {
		goto r
	}
	J = c
s:
	K = J
	L = e
t:
	au = m.G1
	if au == 0 {
		goto u
	}
	N = K
	x = L
v:
	av = m.G1
	if av == 0 {
		goto w
	}
	r = N
x:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(d == 2) != 0 {
		goto y
	}
z:
	az = m.G1
	if az == 0 {
		goto A
	}
	O = r
	y = x
B:
	aA = m.G1
	if aA == 0 {
		goto C
	}
	s = O
D:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	P = s
	z = y
H:
	aF = m.G1
	if aF == 0 {
		goto I
	}
	t = P
J:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	aJ = m.G1
	if aJ == 0 {
		goto M
	}
	Q = t
	A = z
N:
	aK = m.G1
	if aK == 0 {
		goto O
	}
	u = Q
P:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	aO = m.G1
	if aO == 0 {
		goto S
	}
	R = u
	S = A
T:
	aP = m.G1
	if aP == 0 {
		goto U
	}
	B = R
V:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	aT = m.G1
	if aT == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 12
	X = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(v)))
	Z = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = Y
	j = aa
	E = Z
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = i
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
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
	d = ah
	goto g
h:
	l = E
	goto i
j:
	if l != 0 {
		K = c
		L = l
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, _consts[40]))
	n = ak
	goto k
l:
	m.StepsLeft = b - 1
	am = Fn3112(m, c, n)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		g = c
		h = n
		i = 0
		goto a
	}
	k = am
	goto m
n:
	if k == 2 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if w&4096 != 0 {
		N = c
		x = k
		goto v
	}
	if w&4 != 0 {
		O = c
		y = k
		goto B
	}
	if k&-3 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w | 4096
b:
	ap = *(*int32)(unsafe.Add(a, _consts[41]))
	o = ap
	goto o
p:
	m.StepsLeft = b - 1
	ar = Fn3112(m, c, o)
	a = m.M
	b = m.StepsLeft
	G = 1
	as = m.G1
	if as == G {
		g = c
		h = o
		i = G
		goto a
	}
	e = ar
	goto q
r:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 2 {
		p = f
		goto c
	}
	if f&4 != 0 {
		P = f
		z = e
		goto H
	}
	if f&4096 != 0 {
		Q = f
		A = e
		goto N
	}
	if e&-3 == 0 {
		p = f
		goto c
	}
	H = f | 4
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	p = H
c:
	q = 4100
	I = base.B2i32(p&q == q)
	if p&q == q {
		R = I
		S = e
		goto T
	}
	J = I
	goto s
u:
	m.StepsLeft = b
	return
w:
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	r = aw
	goto x
y:
	m.StepsLeft = b - 1
	Fn2345(m, r, 16871281, 0)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		g = r
		h = x
		i = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	s = aB
	goto D
E:
	m.StepsLeft = b - 1
	Fn2345(m, s, 16881255, 0)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = s
		h = y
		i = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	t = aG
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, t, 16871306, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = t
		h = z
		i = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	u = aL
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16881255, 0)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		g = u
		h = A
		i = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	B = aQ
	goto V
W:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16881255, 0)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		g = B
		h = S
		i = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3427(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, an, ao, ap, aq, ar, t, as, at, au, d, L, N, av, aw, ax int32
	var ay, az, aA, aB, O, aC, P, aD, Q, aE, u, v, aF, R, aG, aH int32
	var aI, aJ, aK, g, aL, aM, aN, aO, aP, w, S, x, T, y, aQ, aR int32
	var aS, aT, aU, aV, aW, z, aX, aY, U, aZ, n, o, a0, V, A, a1 int32
	var a2, a3, a4, a5, h, a6, a7, a8, a9, ba, B, C, p, W, X, bb int32
	var bc, bd, be, bf, bg, bh, Y, bi, bj, D, Z, bk, bl, bm, E, F int32
	var bn, aa, bo, bp, ab, bq, br, bs, bt, bu, bv, bw, i, bx, by, bz int32
	var ac, bA, e, bB, ad, bC, bD, j, ae, bE, bF, af, bG, bH, ag, bI int32
	var ah, ai, aj, bJ, bK, bL, bM, bN, bO, k, bP, bQ, bR, bS, bT, q int32
	var bU, G, r, bV, f, ak, bW, bX, H, bY, al, I, J, am, bZ, l int32
	var b0, b1, s, b2, b3, b4, b5, b6, b7, b8, K, b9, ca, cb int32
	_ = bF
	c = 0
	an = m.G1
	if an == 2 {
		goto g
	}
	d = l0
	L = l1
	N = c
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	O = c
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	u = L
	v = N
l:
	aF = m.G1
	R = 0
	if base.B2i32(aF == R)|base.B2i32(O == R) != 0 {
		goto m
	}
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
g:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 12
	ar = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(t)+4))
	au = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = as
	L = at
	N = au
	goto h
q:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = v
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	m.StepsLeft = b
	return
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	O = aB
	goto j
k:
	P = d + 4
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if aD != 0 {
		goto r
	}
	Q = 0
s:
	*(*int64)(unsafe.Add(a, uint32(P))) = -4294967296
	aE = *(*int32)(unsafe.Add(a, uint32(d+16)))
	u = Q
	v = aE
	goto l
r:
	*(*int32)(unsafe.Add(a, _consts[36])) = 58
	Q = -1
	goto s
m:
	aG = m.G1
	if aG == 2 {
		goto t
	}
	w = v
	S = c
	x = c
	T = c
	y = u
u:
	aQ = m.G1
	if aQ == 2 {
		goto v
	}
	z = c
w:
	aX = m.G1
	if aX == 0 {
		goto x
	}
	n = S
	o = T
y:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(z == V) != 0 {
		goto z
	}
	e = x
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	ae = n
C:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(z == 1) != 0 {
		goto D
	}
E:
	bH = m.G1
	if bH == 0 {
		goto F
	}
c:
	bS = m.G1
	if bS == 1 {
		goto q
	}
	goto n
t:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 20
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	w = aO
	S = aM
	x = aP
	T = aN
	y = aL
	goto u
d:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	goto c
v:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	z = aW
	goto w
x:
	aY = m.G0
	U = aY - 16
	m.G0 = U
	aZ = *(*int32)(unsafe.Add(a, _consts[42]))
	n = aZ
	o = U
	goto y
z:
	A = 0
	a1 = m.G1
	if a1 == 2 {
		goto G
	}
	B = n
	C = 12
	p = 17997804
	W = A
	X = A
H:
	bb = m.G1
	if bb == 2 {
		goto I
	}
	Y = A
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
	E = W
	F = X
L:
	bn = m.G1
	aa = 0
	if base.B2i32(bn == aa)|base.B2i32(Y == aa) != 0 {
		goto M
	}
	ab = p
N:
	bq = m.G1
	if bq == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		ah = n
		ai = x
		aj = 0
		goto d
	}
	e = ac
	goto A
G:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+16))
	B = a6
	C = a7
	p = a8
	W = ba
	X = a9
	goto H
P:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = E
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	ac = 0
	goto e
I:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	Y = bh
	goto J
K:
	bj = m.G0
	D = bj - 16
	m.G0 = D
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	bk = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl+328)))
	E = bm
	F = D
	goto L
M:
	m.StepsLeft = b - 1
	bo = Fn2826(m, E, B, C, p)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto P
	}
	ab = bo
	goto N
O:
	m.G0 = F + 16
	ac = ab
	goto e
B:
	ad = e + 20
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bC&1 == 0 {
		goto Q
	}
	j = ad
R:
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(j+4))) = y
	ae = j
	goto C
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	j = bD
	goto R
D:
	m.StepsLeft = b - 1
	bF = Fn4430(m, e)
	a = m.M
	b = m.StepsLeft
	af = 1
	bG = m.G1
	if bG == af {
		ah = ae
		ai = e
		aj = af
		goto d
	}
	goto E
F:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ag
	bI = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	*(*int32)(unsafe.Add(a, uint32(bI+144))) = e
	m.G0 = o + 16
	goto c
o:
	q = *(*int32)(unsafe.Add(a, _consts[43]))
	if q == 0 {
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == bU {
		goto S
	}
	G = q
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if r == 0 {
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if bV != d {
		G = r
		goto T
	}
	f = r
	ak = G + 4
U:
	bW = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bW
	bX = m.G0
	H = bX - 16
	m.G0 = H
	if f == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, _consts[24]))
	if bY != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn8210(m, f)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = H + 16
f:
	goto p
S:
	f = q
	ak = 18649600
	goto U
V:
	al = *(*int32)(unsafe.Add(a, _consts[22]))
	if al == 0 {
		goto W
	}
	l = al
X:
	if l == 0 {
		s = l
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if b0 != 0 {
		s = l
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l+328)))
	m.StepsLeft = b - 1
	Fn2890(m, b1, f)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	b2 = Fn2800(m, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, b2, f)
	a = m.M
	b = m.StepsLeft
	goto b
W:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	J = 0
	if I == J {
		s = J
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if am == 0 {
		s = J
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(am+12)))
	l = bZ
	goto X
}
func Fn3458(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bm, bn, bo, bp, bq, q, br, bs, bt, bu, bv, d, c, Y, aK int32
	var Z, bw, bx, by, bz, bA, bB, bC, e, bD, bE, aa, f, bF, aL, bG int32
	var bH, w, bI, i, bJ, x, bK, aM, aN, aO, ab, bL, y, bM, bN, bO int32
	var bP, bQ, r, bR, bS, bT, bU, bV, j, z, ac, aP, ad, bW, bX, bY int32
	var bZ, b0, b1, b2, A, b3, b4, B, C, D, b5, aQ, b6, b7, E, b8 int32
	var aR, b9, ca, cb, ae, F, af, G, cc, cd, aS, ce, H, cf, cg, aT int32
	var ch, ag, ah, ai, aj, ci, cj, ck, cl, cm, cn, s, co, cp, cq, aU int32
	var aV, cr, ak, cs, I, ct, J, cu, cv, cw, cx, aW, al, cy, K, cz int32
	var am, cA, cB, cC, cD, cE, L, cF, cG, cH, cI, N, an, aX, aY, cJ int32
	var cK, cL, cM, cN, cO, cP, aZ, cQ, cR, cS, ao, ap, cT, a0, cU, cV int32
	var a1, cW, cX, cY, cZ, c0, c1, c2, O, c3, c4, c5, a2, c6, a3, aq int32
	var c7, c8, P, Q, c9, da, db, dc, dd, de, R, df, dg, dh, di, S int32
	var ar, as, at, dj, dk, dl, dm, dn, do, dp, dq, a4, a5, dr, ds, a6 int32
	var dt, du, dv, dw, dx, dy, dz, T, dA, dB, dC, a7, dD, a8, dE, au int32
	var U, av, dF, dG, t, dH, a9, dI, dJ, dK, aw, dL, V, dM, dN, ba int32
	var ax, bb, dO, dP, ay, az, dQ, W, dR, dS, dT, dU, dV, g, dW, dX int32
	var dY, dZ, d0, d1, d2, d3, aA, aB, aC, aD, aE, bc, bd, be, d4, d5 int32
	var d6, d7, d8, d9, ea, bf, eb, ec, aF, aG, ed, ee, bg, X, aH, aI int32
	var aJ, ef, bh, eg, eh, bi, ei, ej, ek, el, em, en, eo, h, ep, eq int32
	var er, bj, es, bk, bl, et, k, l, n, o, p, eu, ev, ew, ex, ey int32
	var ez, u, eA, eB, eC int32
	v = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	d = l0
	c = l1
	Y = v
	aK = v
	Z = v
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	e = v
k:
	bD = m.G1
	if bD == 0 {
		goto l
	}
	f = aK
m:
	bF = m.G1
	aL = 0
	if base.B2i32(bF == aL)|base.B2i32(e == aL) != 0 {
		goto n
	}
	w = Y
o:
	bI = m.G1
	if bI != 0 {
		goto p
	}
	i = base.B2i32(d != w)
q:
	bJ = m.G1
	if bJ == 0 {
		goto r
	}
	x = w
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	ab = x
u:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	ak = ab
w:
	cs = m.G1
	if cs == 0 {
		aq = ak
		goto x
	}
	I = ak
b:
	ct = m.G1
	if ct != 0 {
		goto y
	}
	J = base.B2i32(c&1 == 0)
z:
	cu = m.G1
	if J|cu != 0 {
		goto A
	}
	al = c >> 1
B:
	cy = m.G1
	if cy == 0 {
		goto C
	}
	K = al
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	a3 = K
F:
	aq = a3
x:
	c7 = m.G1
	if c7 == 0 {
		goto G
	}
	P = aq
	Q = i
H:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	a8 = d
J:
	dE = m.G1
	if dE == 0 {
		bl = c
		goto K
	}
	au = a8
	U = P
	av = Q
L:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	t = c
N:
	dH = m.G1
	if t != 0 {
		goto O
	}
	a9 = 1
P:
	if a9 != 0 {
		goto Q
	}
	V = t
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	ay = au
	az = av
T:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	bk = V
V:
	bl = bk
K:
	et = m.G1
	if et == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 20
	bq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = br
	c = bv
	Y = bs
	aK = bt
	Z = bu
	goto i
a:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = p
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 20
	m.StepsLeft = b
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	e = bC
	goto k
l:
	bE = m.G0
	aa = bE - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = c
	f = aa
	goto m
n:
	m.StepsLeft = b - 1
	bG = Fn5001(m)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = d
		l = c
		n = Y
		o = Z
		p = 0
		goto a
	}
	w = bG
	goto o
p:
	i = Z
	goto q
r:
	if i != 0 {
		au = d
		U = w
		av = i
		goto L
	}
	x = base.B2i32(c == 0)
	goto s
t:
	if x != 0 {
		I = x
		goto b
	}
	aM = c & 3
	if aM != 0 {
		I = aM
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = base.B2i32(aN&31 != 5)
	if aN&31 != 5 {
		I = aO
		goto b
	}
	ab = aO
	goto u
v:
	y = 0
	bM = m.G1
	if bM == 2 {
		goto X
	}
	j = c
	z = y
	ac = 1
	aP = y
	ad = y
Y:
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	A = y
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	C = ac
	D = aP
ac:
	b5 = m.G1
	aQ = 0
	if base.B2i32(b5 == aQ)|base.B2i32(A == aQ) != 0 {
		goto ad
	}
	E = z
ae:
	b8 = m.G1
	if b8 == 0 {
		goto af
	}
	F = E
	af = C
	G = ad
ag:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(A == 1) != 0 {
		goto ah
	}
	H = af
ai:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(A == 2) != 0 {
		goto aj
	}
ak:
	aT = H
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aV = 1
	cr = m.G1
	if cr == aV {
		k = d
		l = c
		n = ab
		o = i
		p = aV
		goto a
	}
	ak = aU
	goto w
X:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 20
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j = bR
	z = bV
	ac = bS
	aP = bT
	ad = bU
	goto Y
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aj
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ai
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aU = 0
	goto d
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	A = b2
	goto aa
ab:
	b4 = m.G0
	B = b4 - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ac
	C = B + 12
	D = B
	goto ac
ad:
	m.StepsLeft = b - 1
	b6 = Fn5977(m, j, z, C)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ag = z
		ah = C
		ai = ad
		aj = 0
		goto c
	}
	E = b6
	goto ae
af:
	if E == 0 {
		goto an
	}
	aR = j + 16
	b9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if ca&32 != 0 {
		goto ao
	}
	ae = aR
ap:
	F = E - ae
	af = ae
	G = b9
	goto ag
an:
	aT = 2
	goto al
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	ae = cb
	goto ap
ah:
	m.StepsLeft = b - 1
	cd = Fn5976(m, j, F, G)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ce = m.G1
	if ce == aS {
		ag = F
		ah = af
		ai = G
		aj = aS
		goto c
	}
	H = cd
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5962(m, H, j)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		ag = F
		ah = H
		ai = G
		aj = 2
		goto c
	}
	goto ak
am:
	m.G0 = D + 16
	aU = aT
	goto d
y:
	J = I
	goto z
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(e == 2) != 0 {
		goto aq
	}
	aW = J
ar:
	al = aW
	goto B
aq:
	m.StepsLeft = b - 1
	cw = Fn4254(m, c)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = d
		l = c
		n = J
		o = i
		p = 2
		goto a
	}
	aW = cw
	goto ar
C:
	*(*uint8)(unsafe.Add(a, uint32(f)+11)) = uint8(al)
	K = f + 11
	goto D
E:
	am = 0
	cA = m.G1
	if cA == 2 {
		goto as
	}
	N = K
	an = 1
	aX = am
	aY = am
at:
	cJ = m.G1
	if cJ == 2 {
		goto au
	}
	aZ = am
av:
	cQ = m.G1
	if cQ == 0 {
		goto aw
	}
	ao = aX
	ap = aY
ax:
	cT = m.G1
	a0 = 0
	if base.B2i32(cT == a0)|base.B2i32(aZ == a0) != 0 {
		goto ay
	}
	a1 = N
az:
	cW = m.G1
	if cW == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c6 = m.G1
	if c6 == 1 {
		k = d
		l = c
		n = K
		o = i
		p = 3
		goto a
	}
	a3 = a2
	goto F
as:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 16
	cE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(L)))
	cG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cF
	an = cG
	aX = cI
	aY = cH
	goto at
aB:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a2 = 0
	goto e
au:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aZ = cP
	goto av
aw:
	cR = *(*int32)(unsafe.Add(a, _consts[4]))
	cS = *(*int32)(unsafe.Add(a, _consts[5]))
	ao = cS
	ap = cR
	goto ax
ay:
	m.StepsLeft = b - 1
	cU = Fn5881(m, ao, N, an, ap)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aB
	}
	a1 = cU
	goto az
aA:
	a2 = a1
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aq
	c8 = *(*int32)(unsafe.Add(a, _consts[45]))
	P = c8
	Q = f + 12
	goto H
I:
	da = m.G1
	if da == 2 {
		goto aC
	}
	S = d
	ar = P
	as = 1
	at = Q
aD:
	dj = m.G1
	dk = m.G1
	if dk == 2 {
		goto aE
	}
	a4 = 0
aF:
	if base.B2i32(dj == 0)|base.B2i32(a4 == 0) != 0 {
		goto aG
	}
	a6 = S
aH:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		k = d
		l = c
		n = P
		o = Q
		p = 4
		goto a
	}
	a8 = a7
	goto J
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 16
	de = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	dg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(R)+8))
	di = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = df
	ar = dg
	as = dh
	at = di
	goto aD
aJ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = at
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	a7 = 0
	goto f
aE:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	a4 = dq
	goto aF
aG:
	a5 = 1
	m.StepsLeft = b - 1
	dr = Fn7002(m, S, ar, as, at, a5)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == a5 {
		goto aJ
	}
	a6 = dr
	goto aH
aI:
	a7 = a6
	goto f
M:
	dG = *(*int32)(unsafe.Add(a, _consts[44]))
	t = dG
	goto N
O:
	a9 = dH
	goto P
Q:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(e == 5) != 0 {
		goto aK
	}
	aw = t
aL:
	dL = m.G1
	if dL == 0 {
		goto aM
	}
aN:
	V = aw
	goto R
aK:
	m.StepsLeft = b - 1
	dJ = Fn6292(m, 16884879, 4)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = au
		l = t
		n = U
		o = av
		p = 5
		goto a
	}
	aw = dJ
	goto aL
aM:
	*(*int32)(unsafe.Add(a, _consts[44])) = aw
	goto aN
S:
	dN = m.G0
	ba = 16
	ax = dN - ba
	m.G0 = ax
	bb = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bb
	dO = *(*int32)(unsafe.Add(a, uint32(bb+8)))
	m.StepsLeft = b - 1
	dP = Fn6940(m, dO)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + ba
	ay = f + 4
	az = base.B2i32(dP != 0)
	goto T
U:
	W = 0
	dR = m.G1
	if dR == 2 {
		goto aO
	}
	aA = U
	aB = V
	aC = 1
	aD = ay
	aE = az
	bc = W
	bd = W
	be = W
aP:
	d4 = m.G1
	if d4 == 2 {
		goto aQ
	}
	bf = W
aR:
	eb = m.G1
	if eb == 0 {
		goto aS
	}
	X = aE
	aH = bc
	aI = bd
	aJ = be
aT:
	ef = m.G1
	bh = 0
	if base.B2i32(ef == bh)|base.B2i32(bf == bh) != 0 {
		goto aU
	}
	bi = X
aV:
	ei = m.G1
	if ei == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	es = m.G1
	if es == 1 {
		k = ay
		l = V
		n = U
		o = az
		p = 6
		goto a
	}
	bk = bj
	goto V
aO:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 32
	dV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aA = dW
	aB = dX
	aC = dY
	aD = dZ
	aE = d0
	bc = d3
	bd = d1
	be = d2
	goto aP
aX:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aH
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 32
	bj = 0
	goto g
aQ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	bf = ea
	goto aR
aS:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	ed = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed+12)))
	if aE != 0 {
		goto aY
	}
	bg = 1
aZ:
	X = bg
	aH = ee
	aI = aF
	aJ = aG
	goto aT
aY:
	bg = 4
	goto aZ
aU:
	m.StepsLeft = b - 1
	eg = Fn7121(m, aJ, aA, aB, aC, aD, X, aH)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		goto aX
	}
	bi = eg
	goto aV
aW:
	m.G0 = aI + 16
	bj = bi
	goto g
W:
	m.G0 = f + 16
	m.StepsLeft = b
	return bl
}
func Fn3506(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aE, aF, aG, aH, aI, X, aJ, aK, d, Y, aL, aM, aN, aO, aP int32
	var aQ, aR, e, aS, k, aT, w, l, aU, Z, x, aV, aa, aW, aX, n int32
	var ab, ac, c, y, aY, ad, aZ, a0, a1, p, a2, z, A, a3, B, a4 int32
	var a5, a6, a7, a8, ae, a9, ba, af, ag, bb, bc, bd, be, bf, bg, bh int32
	var ah, bi, bj, q, bk, C, ai, bl, bm, D, E, r, bn, aj, bo, bp int32
	var F, bq, ak, br, bs, al, s, bt, bu, bv, bw, bx, by, bz, am, bA int32
	var bB, bC, G, bD, an, i, bE, bF, bG, bH, bI, bJ, H, bK, j, o int32
	var bL, bM, bN, ao, I, bO, bP, t, bQ, bR, bS, J, u, bT, K, bU int32
	var bV, bW, bX, bY, ap, bZ, b0, aq, ar, b1, b2, b3, b4, b5, b6, b7 int32
	var as, b8, b9, L, at, N, O, ca, au, cb, cc, cd, ce, cf, cg, ch int32
	var ci, av, cj, ck, cl, cm, cn, co, v, cp, cq, cr, P, Q, cs, R int32
	var ct, cu, cv, cw, cx, aw, cy, cz, ax, ay, cA, cB, cC, cD, cE, cF int32
	var cG, az, cH, cI, S, aA, T, U, cJ, aB, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aC, cS, cT, cU, cV, cW, cX, V, cY, cZ, c0, f, g, h int32
	var c1, c2, c3, c4, c5, c6, aD, c7, c8, c9 int32
	W = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	d = l0
	Y = W
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	e = W
k:
	aS = m.G1
	if aS != 0 {
		goto l
	}
	k = base.B2i32(d == 0)
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	l = k
o:
	aU = m.G1
	if l != 0 {
		goto p
	}
	Z = 1
q:
	x = 0
	aV = m.G1
	if base.B2i32(aV == x)|base.B2i32(e == x) != 0 {
		goto r
	}
	aa = x
s:
	if aa != 0 {
		goto t
	}
u:
	aX = m.G1
	if aX == 0 {
		goto v
	}
	c = d
	y = l
w:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	a0 = m.G1
	if a0 == 0 {
		goto z
	}
	p = y
A:
	a2 = m.G1
	if a2 == 0 {
		goto B
	}
	A = p
C:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	an = A
E:
	i = an
e:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	H = c
I:
	bK = m.G1
	if bK == 0 {
		goto J
	}
	j = H
	o = i
b:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bN = m.G1
	if bN == 0 {
		goto M
	}
	ao = j
	I = o
N:
	bO = m.G1
	if bO == 0 {
		goto O
	}
	t = ao
P:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	bS = m.G1
	if bS == 0 {
		goto S
	}
	J = t
	u = I
T:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
V:
	cn = m.G1
	if cn == 0 {
		goto W
	}
	v = J
X:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	P = v
	Q = u
ab:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	cW = m.G1
	if cW == 0 {
		goto ae
	}
	V = P
af:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 9) != 0 {
		goto ag
	}
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 8
	aI = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	aK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d = aJ
	Y = aK
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = h
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = f
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = g
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 8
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
	e = aR
	goto k
l:
	k = Y
	goto m
n:
	if k != 0 {
		j = d
		o = k
		goto b
	}
	if d&3 != 0 {
		j = d
		o = k
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if w&2048 != 0 {
		j = d
		o = w
		goto b
	}
	l = base.B2i32(w&16415 != 16389)
	goto o
p:
	Z = aU
	goto q
r:
	aa = Z
	goto s
t:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		f = d
		g = l
		h = 0
		goto a
	}
	goto u
v:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if n == 0 {
		ao = n
		I = l
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ac = base.B2i32(ab < 0)
	if ab < 0 {
		J = n
		u = ac
		goto T
	}
	c = n
	y = ac
	goto w
x:
	m.StepsLeft = b - 1
	Fn3368(m, c)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aZ = m.G1
	if aZ == ad {
		f = c
		g = y
		h = ad
		goto a
	}
	goto y
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+72)))
	p = a1
	goto A
B:
	if p != 0 {
		i = p
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if z != 0 {
		i = z
		goto e
	}
	A = z
	goto C
D:
	B = 0
	a4 = m.G1
	if a4 == 2 {
		goto aj
	}
	af = B
	ag = B
ak:
	bb = m.G1
	if bb == 2 {
		goto al
	}
	ah = B
am:
	bi = m.G1
	if bi == 0 {
		goto an
	}
	q = ag
ao:
	bk = m.G1
	if bk == 0 {
		goto ap
	}
	E = af
	r = q
aq:
	bn = m.G1
	aj = 0
	if base.B2i32(bn == aj)|base.B2i32(ah == aj) != 0 {
		goto ar
	}
	F = E
as:
	bq = m.G1
	if bq == 0 {
		goto at
	}
	al = r
au:
	s = al
c:
	bt = m.G1
	if bt == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		f = c
		g = A
		h = 2
		goto a
	}
	an = G
	goto E
aj:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = ba
	ag = a9
	goto ak
aw:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(am))) = r
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = E
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	G = 0
	goto d
al:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ah = bh
	goto am
an:
	bj = *(*int32)(unsafe.Add(a, _consts[47]))
	q = bj
	goto ao
ap:
	if q != 0 {
		s = q
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[48]))
	if !(0 <= C) {
		E = C
		r = 0
		goto aq
	}
	ai = C & 16777215
	bl = *(*int32)(unsafe.Add(a, _consts[8]))
	if ai < bl {
		goto ax
	}
	D = 0
ay:
	*(*int32)(unsafe.Add(a, _consts[47])) = D
	G = D
	goto d
ax:
	bm = *(*int32)(unsafe.Add(a, uint32(ai<<4)+uint32(_consts[9])))
	D = bm
	goto ay
ar:
	m.StepsLeft = b - 1
	bo = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto aw
	}
	F = bo
	goto as
at:
	if F < 0 {
		s = r
		goto c
	}
	ak = F & 16777215
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	if br <= ak {
		s = 0
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ak<<4)+uint32(_consts[9])))
	al = bs
	goto au
av:
	G = s
	goto d
F:
	bF = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if bF == 0 {
		goto az
	}
aA:
	goto G
az:
	bG = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if bG < 0 {
		P = c
		Q = i
		goto ab
	}
	goto aA
H:
	m.StepsLeft = b - 1
	bI = Fn3609(m, c, i)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = i
		h = 3
		goto a
	}
	H = bI
	goto I
J:
	m.StepsLeft = b
	return H
K:
	m.StepsLeft = b - 1
	Fn2455(m, j)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		f = j
		g = o
		h = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bP = *(*int32)(unsafe.Add(a, _consts[46]))
	t = bP
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, t, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		f = t
		g = I
		h = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	K = 0
	bU = m.G1
	if bU == 2 {
		goto aB
	}
	aq = K
	ar = K
aC:
	b1 = m.G1
	if b1 == 2 {
		goto aD
	}
	as = K
aE:
	b8 = m.G1
	if b8 == 0 {
		goto aF
	}
	N = aq
	O = ar
aG:
	ca = m.G1
	au = 0
	if base.B2i32(ca == au)|base.B2i32(as == au) != 0 {
		goto aH
	}
aI:
	cc = m.G1
	if cc == 0 {
		goto aJ
	}
f:
	cm = m.G1
	if cm == 1 {
		f = J
		g = u
		h = 6
		goto a
	}
	goto V
aB:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 8
	bY = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = b0
	ar = bZ
	goto aC
aK:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = N
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 8
	goto f
aD:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	as = b7
	goto aE
aF:
	b9 = m.G0
	L = b9 - 16
	m.G0 = L
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = at
	N = at
	O = L
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn6440(m, N)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aK
	}
	goto aI
aJ:
	m.G0 = O + 16
	goto f
W:
	co = *(*int32)(unsafe.Add(a, _consts[46]))
	v = co
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2345(m, v, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		f = v
		g = u
		h = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	R = 0
	ct = m.G1
	if ct == 2 {
		goto aL
	}
	ax = R
	ay = R
aM:
	cA = m.G1
	if cA == 2 {
		goto aN
	}
	az = R
aO:
	cH = m.G1
	if cH == 0 {
		goto aP
	}
	T = ax
	U = ay
aQ:
	cJ = m.G1
	aB = 0
	if base.B2i32(cJ == aB)|base.B2i32(az == aB) != 0 {
		goto aR
	}
aS:
	cL = m.G1
	if cL == 0 {
		goto aT
	}
g:
	cV = m.G1
	if cV == 1 {
		f = P
		g = Q
		h = 8
		goto a
	}
	goto ad
aL:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aw)))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = cz
	ay = cy
	goto aM
aU:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = U
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = T
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto g
aN:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	az = cG
	goto aO
aP:
	cI = m.G0
	S = cI - 16
	m.G0 = S
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aA
	T = aA
	U = S
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn6440(m, T)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto aU
	}
	goto aS
aT:
	m.G0 = U + 16
	goto g
ae:
	cX = *(*int32)(unsafe.Add(a, _consts[46]))
	V = cX
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, V, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		f = V
		g = Q
		h = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3511(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aP, aQ, aR, aS, aT, x, aU, aV, aW, aX, c, ab, y, E, aY int32
	var aZ, a0, a1, a2, a3, a4, f, a5, p, a6, F, G, z, A, a7, ac int32
	var H, a8, ad, a9, ba, q, ae, af, d, I, bb, ag, bc, bd, be, bf int32
	var ah, bg, ai, bh, bi, aj, ak, al, r, s, am, an, bj, k, bk, bl int32
	var bm, bn, bo, l, bp, bq, br, bs, bt, bu, e, ao, J, ap, aq, ar int32
	var bv, bw, bx, by, bz, bA, bB, as, bC, bD, bE, bF, at, au, bG, K int32
	var av, L, bH, aw, ax, B, t, N, ay, bI, bJ, bK, O, bL, az, bM int32
	var bN, bO, bP, P, aA, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, n int32
	var b0, b1, b2, b3, b4, aB, Q, aC, aD, aE, aF, aG, b5, o, u, v int32
	var b6, b7, b8, aH, R, S, b9, ca, C, cb, cc, cd, T, U, V, ce int32
	var W, cf, cg, ch, ci, cj, aI, ck, cl, aJ, aK, cm, cn, co, cp, cq int32
	var cr, cs, aL, ct, cu, X, aM, Y, Z, cv, aN, cw, cx, cy, cz, cA int32
	var cB, cC, cD, aO, cE, cF, cG, cH, cI, cJ, aa, cK, cL, cM, g, h int32
	var i, j, cN, cO, cP, cQ, cR, cS, D, cT, cU, cV int32
	var cW int64
	_ = cW
	w = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	c = l0
	ab = w
	y = w
	E = w
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	f = w
i:
	a5 = m.G1
	if a5 != 0 {
		goto j
	}
	p = base.B2i32(c == 0)
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	z = p
	A = y
m:
	a7 = m.G1
	if z != 0 {
		goto n
	}
	ac = 1
o:
	H = 0
	a8 = m.G1
	if base.B2i32(a8 == H)|base.B2i32(f == H) != 0 {
		goto p
	}
	ad = H
q:
	if ad != 0 {
		goto r
	}
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	d = z
	I = A
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	bd = m.G1
	be = m.G1
	if be != 0 {
		goto x
	}
	bf = *(*int32)(unsafe.Add(a, _consts[49]))
	ah = *(*int32)(unsafe.Add(a, uint32(bf+20)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if c == bg {
		goto y
	}
z:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aj
	ak = d + 84
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	r = ak
	s = al
	am = base.B2i32(al == aj)
A:
	if am != 0 {
		goto B
	}
	an = 1
C:
	if an != 0 {
		goto D
	}
	aF = r
	aG = s
E:
	b5 = m.G1
	if b5 == 0 {
		goto F
	}
	o = aF
	u = d
	v = aG
b:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
H:
	b8 = m.G1
	if b8 == 0 {
		goto I
	}
	aH = o
	R = u
	S = v
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	C = aH
L:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cd = m.G1
	if cd == 0 {
		goto O
	}
	T = C
	U = R
	V = S
P:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	cI = m.G1
	if cI == 0 {
		goto S
	}
	aa = T
T:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
V:
	cM = m.G1
	if cM == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = aU
	ab = aV
	y = aW
	E = aX
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = j
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 16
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
	f = a4
	goto i
j:
	p = ab
	goto k
l:
	if p != 0 {
		o = c
		u = p
		v = y
		goto b
	}
	if c&3 != 0 {
		o = c
		u = p
		v = y
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F & 2048
	if G != 0 {
		o = c
		u = F
		v = G
		goto b
	}
	z = base.B2i32(F&16415 != 16389)
	A = G
	goto m
n:
	ac = a7
	goto o
p:
	ad = ac
	goto q
r:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = c
		h = z
		i = A
		j = 0
		goto a
	}
	goto s
t:
	q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if q == 0 {
		aH = c
		R = q
		S = A
		goto J
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q+8)))
	af = base.B2i32(ae < 0)
	if ae < 0 {
		T = c
		U = q
		V = af
		goto P
	}
	d = q
	I = af
	goto u
v:
	m.StepsLeft = b - 1
	cW = Fn3621(m, d, 0, 0)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bc = m.G1
	if bc == ag {
		g = c
		h = d
		i = I
		j = ag
		goto a
	}
	goto w
x:
	r = c
	s = I
	am = E
	goto A
y:
	ai = ah + 12
	bh = *(*int32)(unsafe.Add(a, uint32(ai)))
	bi = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bh - bi
	goto z
B:
	an = bd
	goto C
D:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(f == 2) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	aD = r
	aE = s
aa:
	aF = aD
	aG = aE
	goto E
X:
	k = 0
	bk = m.G1
	if bk == 2 {
		goto ab
	}
	e = s
	ao = k
	J = k
	ap = k
	aq = k
	ar = k
ac:
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	as = k
ae:
	bC = m.G1
	if bC == 0 {
		goto af
	}
	K = ao
	av = J
	L = ar
ag:
	bH = m.G1
	if bH == 0 {
		goto ah
	}
	aw = K
	ax = av
	B = aq
ai:
	t = aw
	N = ax
	ay = ap
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = m.G1
	if bI == 0 {
		goto ak
	}
	O = ay
al:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(as == az) != 0 {
		goto am
	}
an:
	bN = m.G1
	if bN == 0 {
		goto ao
	}
c:
	bR = m.G1
	if bR == 0 {
		goto ap
	}
d:
	b3 = m.G1
	if b3 == 1 {
		g = r
		h = d
		i = s
		j = 2
		goto a
	}
	goto Y
ab:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	bq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	br = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bp
	ao = bu
	J = bq
	ap = br
	aq = bs
	ar = bt
	goto ac
aq:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = L
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	goto d
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto ae
af:
	bD = *(*int32)(unsafe.Add(a, uint32(e+52)))
	if bD != 0 {
		goto ar
	}
	at = J
as:
	au = e + 60
	bG = *(*int32)(unsafe.Add(a, uint32(au)))
	K = base.B2i32(bG <= 0)
	av = at
	L = au
	goto ag
ar:
	bE = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bF = *(*int32)(unsafe.Add(a, uint32(e+24)))
	m.StepsLeft = b - 1
	Fn2967(m, bE)
	a = m.M
	b = m.StepsLeft
	at = bF
	goto as
ah:
	if K != 0 {
		goto c
	}
	aw = 16
	ax = 0
	B = e + 48
	goto ai
ak:
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+t-16)))
	O = bK
	goto al
am:
	m.StepsLeft = b - 1
	Fn6694(m, O)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto aq
	}
	goto an
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(B)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+t-12)))
	m.StepsLeft = b - 1
	Fn2967(m, bP)
	a = m.M
	b = m.StepsLeft
	P = N + 1
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	bQ = base.B2i32(P < aA)
	if P < aA {
		t = t + 24
		N = P
		ay = bQ
		goto aj
	}
	goto c
ap:
	bS = *(*int32)(unsafe.Add(a, uint32(e+32)))
	m.StepsLeft = b - 1
	Fn2967(m, bS)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(e+48)))
	m.StepsLeft = b - 1
	Fn2967(m, bT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, e)
	a = m.M
	b = m.StepsLeft
	goto d
Z:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	aB = d + 88
	Q = *(*int32)(unsafe.Add(a, uint32(aB)))
	if Q != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(d+100))) = 0
	aC = d + 92
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	aD = aC
	aE = Q
	goto aa
at:
	m.StepsLeft = b - 1
	Fn2967(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	goto au
F:
	m.StepsLeft = b
	return 1
G:
	m.StepsLeft = b - 1
	Fn2455(m, o)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		g = o
		h = u
		i = v
		j = 3
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ca = *(*int32)(unsafe.Add(a, _consts[46]))
	C = ca
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, C, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		g = C
		h = R
		i = S
		j = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	W = 0
	cf = m.G1
	if cf == 2 {
		goto av
	}
	aJ = W
	aK = W
aw:
	cm = m.G1
	if cm == 2 {
		goto ax
	}
	aL = W
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	Y = aJ
	Z = aK
aA:
	cv = m.G1
	aN = 0
	if base.B2i32(cv == aN)|base.B2i32(aL == aN) != 0 {
		goto aB
	}
aC:
	cx = m.G1
	if cx == 0 {
		goto aD
	}
e:
	cH = m.G1
	if cH == 1 {
		g = T
		h = U
		i = V
		j = 5
		goto a
	}
	goto R
av:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(aI)))
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = cl
	aK = ck
	goto aw
aE:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Z
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = Y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	goto e
ax:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aL = cs
	goto ay
az:
	cu = m.G0
	X = cu - 16
	m.G0 = X
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aM
	Y = aM
	Z = X
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn6440(m, Y)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aE
	}
	goto aC
aD:
	m.G0 = Z + 16
	goto e
S:
	cJ = *(*int32)(unsafe.Add(a, _consts[46]))
	aa = cJ
	goto T
U:
	m.StepsLeft = b - 1
	Fn2345(m, aa, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = aa
		h = U
		i = V
		j = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, au, av, aw, ax, ay, t, az, aA, aB, aC, c, u, d, V, aD int32
	var aE, aF, aG, aH, aI, aJ, e, aK, l, aL, D, v, aM, W, E, aN int32
	var X, aO, aP, n, aQ, w, aR, Y, aS, aT, aU, aV, aW, aX, aY, f int32
	var aZ, a0, a1, a2, a3, a4, a5, k, a6, F, a7, a8, a9, ba, bb, Z int32
	var aa, G, bc, ab, ac, bd, be, bf, bg, x, bh, ad, bi, bj, H, bk int32
	var bl, bm, bn, y, bo, bp, bq, ae, br, bs, I, bt, bu, bv, o, p int32
	var bw, bx, by, bz, bA, af, bB, bC, bD, bE, bF, ag, bG, bH, J, bI int32
	var bJ, ah, K, q, bK, bL, bM, j, bN, ai, bO, bP, bQ, bR, aj, L int32
	var bS, r, s, bT, bU, bV, ak, N, bW, bX, z, bY, bZ, b0, O, A int32
	var b1, P, b2, b3, b4, b5, b6, al, b7, b8, am, an, b9, ca, cb, cc int32
	var cd, ce, cf, ao, cg, ch, Q, ap, R, S, ci, aq, cj, ck, cl, cm int32
	var cn, co, cp, cq, ar, cr, cs, ct, cu, cv, cw, B, cx, cy, cz, T int32
	var as, cA, at, cB, cC, g, h, i, cD, cE, cF, cG, cH, cI, C, cJ int32
	var cK, cL int32
	U = 0
	au = m.G1
	if au == 2 {
		goto f
	}
	c = l0
	u = l1
	d = l2
	V = U
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	e = U
i:
	aK = m.G1
	if aK != 0 {
		goto j
	}
	l = base.B2i32(d == 0)
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	v = l
m:
	aM = m.G1
	if v != 0 {
		goto n
	}
	W = 1
o:
	E = 0
	aN = m.G1
	if base.B2i32(aN == E)|base.B2i32(e == E) != 0 {
		goto p
	}
	X = E
q:
	if X != 0 {
		goto r
	}
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	w = v
u:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	K = c
	q = w
y:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	j = K
A:
	bN = m.G1
	if bN != 0 {
		goto B
	}
	if j&-3 == 0 {
		goto C
	}
	ai = base.B2i32(j&1 == 0)
D:
	bO = m.G1
	if ai|bO != 0 {
		goto E
	}
	L = j >> 1
F:
	bS = m.G1
	if bS == 0 {
		goto G
	}
	r = L
	s = q
c:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	ak = r
	N = s
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	z = ak
M:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	b0 = m.G1
	if b0 == 0 {
		goto P
	}
	O = z
	A = N
Q:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	B = O
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 7) != 0 {
		goto V
	}
W:
	cz = m.G1
	if cz == 0 {
		goto X
	}
	T = B
	as = A
Y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 8) != 0 {
		goto Z
	}
aa:
	cC = m.G1
	if cC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	aA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = az
	u = aC
	d = aA
	V = aB
	goto g
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = i
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = h
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 16
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	e = aJ
	goto i
j:
	l = V
	goto k
l:
	if l != 0 {
		r = c
		s = l
		goto c
	}
	if d&3 != 0 {
		r = c
		s = l
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		r = c
		s = D
		goto c
	}
	v = base.B2i32(D&16415 != 16389)
	goto m
n:
	W = aM
	goto o
p:
	X = W
	goto q
r:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		g = c
		h = v
		i = 0
		goto a
	}
	goto s
t:
	n = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if n == 0 {
		ak = c
		N = n
		goto K
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if aQ < 0 {
		O = c
		A = n
		goto Q
	}
	w = n
	goto u
v:
	Y = 0
	aS = m.G1
	if aS == 2 {
		goto ac
	}
	f = w
ad:
	aZ = m.G1
	if aZ == 2 {
		goto ae
	}
	k = Y
af:
	a6 = m.G1
	if a6 != 0 {
		goto ag
	}
	F = base.B2i32(f == 0)
ah:
	a7 = m.G1
	a8 = m.G1
	if a8 != 0 {
		goto ai
	}
	if F != 0 {
		goto aj
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if a9 < 0 {
		H = f
		goto ak
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if ba&2 == 0 {
		ae = f
		goto al
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f+56)))
	Z = base.B2i32(bb == 0)
am:
	if Z != 0 {
		goto an
	}
	aa = 1
ao:
	G = 0
	bc = m.G1
	if base.B2i32(bc == G)|base.B2i32(k == G) != 0 {
		goto ap
	}
	ab = G
aq:
	if ab != 0 {
		goto ar
	}
as:
	be = m.G1
	if be == 0 {
		goto d
	}
aj:
	bf = m.G1
	if bf == 0 {
		goto at
	}
	x = f
au:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 1) != 0 {
		goto av
	}
aw:
	bj = m.G1
	if bj == 0 {
		goto ax
	}
	H = x
ak:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(k == 2) != 0 {
		goto ay
	}
az:
	bm = m.G1
	if bm == 0 {
		goto aA
	}
	y = H
aB:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(k == 3) != 0 {
		goto aC
	}
aD:
	bq = m.G1
	if bq == 0 {
		goto aE
	}
	ae = y
al:
	br = m.G1
	if br == 0 {
		goto aF
	}
	I = ae
aG:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(k == 4) != 0 {
		goto aH
	}
aI:
	bv = m.G1
	if bv == 0 {
		goto aJ
	}
d:
	ag = 1
	bG = m.G1
	if bG == ag {
		g = c
		h = w
		i = ag
		goto a
	}
	goto w
ac:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto ad
b:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = p
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + af
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = o
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + af
	goto d
ae:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto af
ag:
	F = Y
	goto ah
ai:
	Z = F
	goto am
an:
	aa = a7
	goto ao
ap:
	ab = aa
	goto aq
ar:
	ac = 1
	m.StepsLeft = b - 1
	Fn3374(m, f, ac)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == ac {
		o = f
		p = 0
		goto b
	}
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, _consts[46]))
	x = bg
	goto au
av:
	m.StepsLeft = b - 1
	Fn2345(m, x, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bi = m.G1
	if bi == ad {
		o = x
		p = ad
		goto b
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = H
		p = 2
		goto b
	}
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, _consts[46]))
	y = bn
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2345(m, y, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		o = y
		p = 3
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bs = *(*int32)(unsafe.Add(a, _consts[46]))
	I = bs
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn2345(m, I, 16844360, 0)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		o = I
		p = 4
		goto b
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	J = 2
	if uint32(J) <= uint32(c) {
		T = c
		as = J
		goto Y
	}
	bI = base.B2i32(c != 1)
	if c != 1 {
		goto aK
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = bJ
aL:
	K = bI
	q = ah
	goto y
aK:
	ah = J
	goto aL
z:
	m.StepsLeft = b - 1
	bL = Fn3375(m, d, 5, q)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		g = K
		h = q
		i = 2
		goto a
	}
	j = bL
	goto A
B:
	ai = u
	goto D
C:
	m.StepsLeft = b
	return 2
E:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 3) != 0 {
		goto aM
	}
	aj = j
aN:
	L = aj
	goto F
aM:
	m.StepsLeft = b - 1
	bQ = Fn4254(m, j)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = j
		h = q
		i = 3
		goto a
	}
	aj = bQ
	goto aN
G:
	m.StepsLeft = b
	return d & (L << 30 >> 31)
H:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		g = r
		h = s
		i = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	bX = *(*int32)(unsafe.Add(a, _consts[46]))
	z = bX
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		g = z
		h = N
		i = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	P = 0
	b2 = m.G1
	if b2 == 2 {
		goto aO
	}
	am = P
	an = P
aP:
	b9 = m.G1
	if b9 == 2 {
		goto aQ
	}
	ao = P
aR:
	cg = m.G1
	if cg == 0 {
		goto aS
	}
	R = am
	S = an
aT:
	ci = m.G1
	aq = 0
	if base.B2i32(ci == aq)|base.B2i32(ao == aq) != 0 {
		goto aU
	}
aV:
	ck = m.G1
	if ck == 0 {
		goto aW
	}
e:
	cu = m.G1
	if cu == 1 {
		g = O
		h = A
		i = 6
		goto a
	}
	goto S
aO:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	b8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = b8
	an = b7
	goto aP
aX:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = S
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = R
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	goto e
aQ:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	ao = cf
	goto aR
aS:
	ch = m.G0
	Q = ch - 16
	m.G0 = Q
	ap = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ap
	R = ap
	S = Q
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn6440(m, R)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto aX
	}
	goto aV
aW:
	m.G0 = S + 16
	goto e
T:
	cw = *(*int32)(unsafe.Add(a, _consts[46]))
	B = cw
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, B, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = B
		h = A
		i = 7
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	at = 1
	m.StepsLeft = b - 1
	Fn6954(m, T, 0, at)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == at {
		g = T
		h = as
		i = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, h, d, K, i, q, L, aj, ak, al, am, a5, a6, a7, a8, a9 int32
	var ba, bb, k, bc, bd, N, an, O, be, P, f, ao, l, bf, ap, aq int32
	var ar, r, n, s, as, at, bg, Q, t, bh, au, av, bi, bj, bk, bl int32
	var bm, u, bn, bo, bp, bq, R, S, o, aw, br, bs, bt, bu, bv, bw int32
	var bx, ax, by, bz, T, U, bA, ay, bB, bC, az, bD, bE, bF, bG, bH int32
	var bI, bJ, v, bK, bL, bM, aA, bN, aB, aC, g, V, bO, w, bP, W int32
	var X, p, x, bQ, aD, bR, bS, bT, bU, bV, y, bW, bX, bY, bZ, Y int32
	var Z, z, aE, b0, b1, b2, b3, b4, b5, b6, aF, b7, b8, aa, ab, b9 int32
	var aG, ca, cb, cc, cd, ce, cf, cg, ch, ci, A, cj, ck, cl, aH, cm int32
	var cn, ac, ad, co, cp, cq, aI, B, cr, C, aJ, aK, aL, cs, ct, aM int32
	var cu, cv, cw, cx, cy, D, cz, cA, cB, cC, ae, af, E, aN, cD, cE int32
	var cF, cG, cH, cI, cJ, aO, cK, cL, ag, ah, cM, aP, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, F, cW, cX, cY, cZ, c0, ai, c1, c2, G, H int32
	var I, J, c3, c4, c5, c6, c7, c8, e, c9, da, db int32
	_, _, _ = ca, cp, cN
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	h = l0
	d = l1
	K = l2
	i = l3
	q = l4
	L = l5
	aj = j
	ak = j
	al = j
	am = j
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	k = j
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	P = aj
	f = ak
	ao = al
	l = am
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	aq = K
	ar = L
m:
	r = aq
	n = q
	s = ar
	as = P
	at = ao
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto o
	}
	Q = as
	t = at
p:
	bh = m.G1
	au = 0
	if base.B2i32(bh == au)|base.B2i32(k == au) != 0 {
		goto q
	}
	aB = s
r:
	aC = aB
	g = Q
	V = t
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO != 0 {
		goto t
	}
	w = base.B2i32(uint32(i) <= uint32(n+g))
u:
	bP = m.G1
	if bP == 0 {
		goto v
	}
	p = w
	x = V
w:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	cn = m.G1
	if cn == 0 {
		aI = p
		B = x
		goto z
	}
	ac = p
	ad = x
A:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 2) != 0 {
		goto B
	}
C:
	aI = ac
	B = ad
z:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	aK = aI
	aL = g
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
G:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
I:
	c0 = m.G1
	if c0 == 0 {
		goto J
	}
b:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 40
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = aV
	d = a4
	K = aW
	i = aX
	q = aY
	L = aZ
	aj = a0
	ak = a1
	al = a2
	am = a3
	goto g
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = J
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = l
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 40
	m.StepsLeft = b
	return 0
h:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto i
j:
	bd = m.G0
	N = bd - 48
	m.G0 = N
	an = (d + 16) & -16
	O = N - an
	m.G0 = O
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(d+O))) = uint8(be)
	P = base.B2i32(uint32(i) <= uint32(q))
	f = N
	ao = an
	l = O
	goto k
l:
	if P != 0 {
		goto b
	}
	if L != 0 {
		goto L
	}
	ap = 16950696
M:
	aq = K + q
	ar = ap
	goto m
L:
	ap = 16950697
	goto M
o:
	if d != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	Q = 0
	t = f + 32
	goto p
N:
	base.MemoryFill(m, l, int32(0), d)
	goto O
q:
	av = 0
	bi = m.G1
	if bi == 2 {
		goto P
	}
	R = h
	S = s
	o = t
	aw = av
Q:
	br = m.G1
	if br == 2 {
		goto R
	}
	ax = av
S:
	by = m.G1
	if by == 0 {
		goto T
	}
	U = aw
U:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(ax == ay) != 0 {
		goto V
	}
	az = o
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		G = s
		H = Q
		I = t
		J = 0
		goto a
	}
	aB = aA
	goto r
P:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	R = bn
	S = bo
	o = bp
	aw = bq
	goto Q
Y:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 16
	aA = 0
	goto c
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ax = bx
	goto S
T:
	bz = m.G0
	T = bz - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = o
	U = T
	goto U
V:
	m.StepsLeft = b - 1
	bB = Fn5794(m, R, S, o)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		goto Y
	}
	az = bB
	goto W
X:
	m.G0 = U + 16
	aA = az
	goto c
t:
	w = aC
	goto u
v:
	if w != 0 {
		ac = w
		ad = V
		goto A
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r+g))))
	if uint32((W-32)&255) < 95 {
		goto Z
	}
	X = 46
aa:
	*(*uint8)(unsafe.Add(a, uint32(g+l))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	p = f + 16
	x = X
	goto w
Z:
	X = W
	goto aa
x:
	aD = 0
	bR = m.G1
	if bR == 2 {
		goto ab
	}
	Y = h
	Z = 16782372
	z = p
	aE = aD
ac:
	b0 = m.G1
	if b0 == 2 {
		goto ad
	}
	aF = aD
ae:
	b7 = m.G1
	if b7 == 0 {
		goto af
	}
	ab = aE
ag:
	b9 = m.G1
	aG = 0
	if base.B2i32(b9 == aG)|base.B2i32(aF == aG) != 0 {
		goto ah
	}
ai:
	cc = m.G1
	if cc == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	cm = m.G1
	if cm == aH {
		G = p
		H = g
		I = x
		J = aH
		goto a
	}
	goto y
ab:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	bX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	Y = bW
	Z = bX
	z = bY
	aE = bZ
	goto ac
ak:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ab
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	goto d
ad:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aF = b6
	goto ae
af:
	b8 = m.G0
	aa = b8 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = z
	ab = aa
	goto ag
ah:
	m.StepsLeft = b - 1
	ca = Fn5794(m, Y, Z, z)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ak
	}
	goto ai
aj:
	m.G0 = ab + 16
	goto d
B:
	m.StepsLeft = b - 1
	cp = Fn5919(m, h, 16957031, 3)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		G = ac
		H = g
		I = ad
		J = 2
		goto a
	}
	goto C
D:
	C = g + 1
	aJ = base.B2i32(C != d)
	if C != d {
		aC = aJ
		g = C
		V = B
		goto s
	}
	aK = aJ
	aL = C
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	goto G
H:
	aM = 0
	cu = m.G1
	if cu == 2 {
		goto al
	}
	ae = h
	af = 16810094
	E = f
	aN = aM
am:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	aO = aM
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	ah = aN
aq:
	cM = m.G1
	aP = 0
	if base.B2i32(cM == aP)|base.B2i32(aO == aP) != 0 {
		goto ar
	}
as:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		G = aK
		H = aL
		I = B
		J = 3
		goto a
	}
	goto I
al:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ae = cz
	af = cA
	E = cB
	aN = cC
	goto am
au:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ah
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	goto e
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aO = cJ
	goto ao
ap:
	cL = m.G0
	ag = cL - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = E
	ah = ag
	goto aq
ar:
	m.StepsLeft = b - 1
	cN = Fn5794(m, ae, af, E)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto au
	}
	goto as
at:
	m.G0 = ah + 16
	goto e
J:
	ai = d + n
	c1 = base.B2i32(uint32(ai) < uint32(i))
	if uint32(ai) < uint32(i) {
		r = d + r
		n = ai
		s = 16950696
		as = c1
		at = B
		goto n
	}
	goto b
K:
	m.G0 = f + 48
	m.StepsLeft = b
	return h
}
func Fn3688(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bw, bx, by, bz, bA, q, bB, bC, bD, bE, bF, bG, c, aS, z int32
	var aT, A, B, bH, bI, bJ, bK, bL, bM, bN, e, bO, bP, aU, r, C int32
	var bQ, bR, aV, aW, L, ah, g, bS, D, aX, ai, aj, ak, bT, aY, bU int32
	var bV, aZ, a0, bW, a1, bX, a2, N, h, f, bY, bZ, a3, b0, O, b1 int32
	var a4, al, b2, P, b3, b4, b5, b6, b7, Q, b8, b9, ca, cb, R, am int32
	var a5, an, cc, cd, ce, cf, cg, ch, ci, S, cj, ck, T, cl, a6, ao int32
	var s, t, u, cm, d, cn, a7, a8, U, E, V, ap, co, W, aq, ar int32
	var cp, a9, cq, cr, as, cs, ba, ct, X, cu, at, bb, bc, au, bd, be int32
	var bf, cv, bg, av, aw, ax, cw, cx, Y, cy, bh, cz, cA, F, Z, aa int32
	var ab, cB, cC, cD, ay, az, aA, aB, aC, cE, cF, cG, cH, cI, cJ, ac int32
	var cK, cL, cM, bi, cN, G, cO, ad, ae, aD, aE, cP, aF, cQ, cR, cS int32
	var cT, cU, v, cV, cW, cX, cY, cZ, c0, aG, aH, aI, af, bj, bk, c1 int32
	var c2, c3, c4, c5, c6, c7, bl, c8, c9, aJ, bm, aK, aL, da, bn, db int32
	var dc, bo, dd, de, df, dg, dh, di, dj, w, dk, dl, dm, bp, dn, aM int32
	var do, x, H, I, J, K, dp, dq, dr, bq, aN, aO, aP, aQ, ds, dt int32
	var ag, du, dv, dw, br, bs, bt, bu, bv, dx, dy, aR, dz, dA, dB, i int32
	var j, k, l, n, o, dC, dD, dE, dF, dG, dH, y, dI, dJ, dK int32
	p = 0
	bw = m.G1
	if bw == 2 {
		goto g
	}
	c = l0
	aS = p
	z = p
	aT = p
	A = p
	B = p
h:
	bH = m.G1
	if bH == 2 {
		goto i
	}
	e = p
j:
	bO = m.G1
	if bO == 0 {
		goto k
	}
	r = aS
	C = aT
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	L = r
	ah = z
	g = A
n:
	bS = m.G1
	if bS == 0 {
		goto o
	}
	aj = ah
	ak = B
p:
	bT = m.G1
	aY = 0
	if base.B2i32(bT == aY)|base.B2i32(e == aY) != 0 {
		goto q
	}
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	aZ = aj
	a0 = ak
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	N = L
	h = aZ
	f = a0
v:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	O = N
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	al = O
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	G = al
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	aD = h
	aE = g
D:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aM = c
F:
	do = m.G1
	if do == 0 {
		goto G
	}
	x = aM
	H = G
	I = aD
	J = aE
	K = f
b:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	dr = m.G1
	if dr == 0 {
		goto J
	}
	bq = x
	aN = H
	aO = I
	aP = J
	aQ = K
K:
	ds = m.G1
	if ds == 0 {
		goto L
	}
	ag = bq
M:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	dw = m.G1
	if dw == 0 {
		goto P
	}
	br = ag
	bs = aN
	bt = aO
	bu = aP
	bv = aQ
Q:
	dx = m.G1
	if dx == 0 {
		goto R
	}
	aR = br
S:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 24
	bA = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(q)))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bB
	aS = bG
	z = bC
	aT = bD
	A = bE
	B = bF
	goto h
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = o
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 24
	m.StepsLeft = b
	return 0
i:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	e = bN
	goto j
k:
	bP = m.G0
	aU = bP - 16
	m.G0 = aU
	r = base.B2i32(c == 0)
	C = aU
	goto l
m:
	if r != 0 {
		x = c
		H = r
		I = z
		J = A
		K = B
		goto b
	}
	if c&3 != 0 {
		x = c
		H = r
		I = z
		J = A
		K = B
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR&31 != 12 {
		x = c
		H = r
		I = z
		J = A
		K = B
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aW = aV & -2
	L = aW
	ah = aW
	g = aV
	goto n
o:
	D = ah
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = base.B2i32(D == 17892528)
	if D == 17892528 {
		aZ = D
		a0 = aX
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if ai != 0 {
		D = ai
		goto W
	}
	aj = ai
	ak = aX
	goto p
q:
	m.StepsLeft = b - 1
	Fn2371(m, L, 17892528)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		i = c
		j = L
		k = aj
		l = g
		n = ak
		o = 0
		goto a
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	a1 = c + 20
	if g&1 == 0 {
		goto X
	}
	a2 = a1
Y:
	N = C + 8
	h = a2
	f = C + 12
	goto v
X:
	bX = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = bX
	goto Y
w:
	m.StepsLeft = b - 1
	bZ = Fn3677(m, h, f, N)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	b0 = m.G1
	if b0 == a3 {
		i = c
		j = N
		k = h
		l = g
		n = f
		o = a3
		goto a
	}
	O = bZ
	goto x
y:
	a4 = base.B2i32(O == 0)
	if O == 0 {
		bq = c
		aN = a4
		aO = h
		aP = g
		aQ = f
		goto K
	}
	al = a4
	goto z
A:
	P = 0
	b3 = m.G1
	if b3 == 2 {
		goto Z
	}
	R = h
	am = P
	a5 = P
	an = P
aa:
	cc = m.G1
	if cc == 2 {
		goto ab
	}
	S = P
ac:
	cj = m.G1
	if cj == 0 {
		goto ad
	}
	T = a5
ae:
	cl = m.G1
	if T != 0 {
		goto af
	}
	a6 = 1
ag:
	if a6 != 0 {
		goto ah
	}
	au = R
	bd = am
	be = T
	bf = an
ai:
	cv = m.G1
	if cv == 0 {
		goto aj
	}
	bg = au
	av = bd
	aw = be
	ax = bf
ak:
	cw = m.G1
	if cw == 0 {
		goto al
	}
	Y = bg
am:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(S == 1) != 0 {
		goto an
	}
ao:
	cA = m.G1
	if cA == 0 {
		goto ap
	}
	F = Y
	Z = av
	aa = aw
	ab = ax
c:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(S == 2) != 0 {
		goto aq
	}
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		i = c
		j = al
		k = h
		l = g
		n = f
		o = 2
		goto a
	}
	G = bi
	goto B
Z:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = b8
	am = cb
	a5 = b9
	an = ca
	goto aa
d:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aC
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = az
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	bi = 0
	goto e
ab:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	S = ci
	goto ac
ad:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(R+9))))
	T = base.B2i32(ck&2 == 0)
	goto ae
af:
	a6 = cl
	goto ag
ah:
	ao = R
	s = am
	t = T
	u = an
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto au
	}
	U = ao
	E = s
	V = t
	ap = u
av:
	co = m.G1
	if co == 0 {
		goto aw
	}
	ar = ap
ax:
	cp = m.G1
	a9 = 0
	if base.B2i32(cp == a9)|base.B2i32(S == a9) != 0 {
		goto ay
	}
az:
	cr = m.G1
	if cr == 0 {
		goto aA
	}
	as = ar
aB:
	cs = m.G1
	if cs == 0 {
		goto aC
	}
	bb = U
	bc = V
aD:
	au = bb
	bd = E
	be = bc
	bf = as
	goto ai
au:
	d = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	if d == 2 {
		bg = d
		av = s
		aw = t
		ax = u
		goto ak
	}
	if d == 0 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	if d&3 != 0 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn&31 != 12 {
		F = d
		Z = s
		aa = t
		ab = u
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a8 = a7 & -2
	U = d
	E = a7
	V = a8
	ap = a8
	goto av
aw:
	W = ap
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 17892528 {
		as = W
		goto aB
	}
	aq = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if aq != 0 {
		W = aq
		goto aE
	}
	ar = aq
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2371(m, V, 17892528)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		ay = U
		az = E
		aA = V
		aB = ar
		aC = 0
		goto d
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ba = U + 20
	if E&1 == 0 {
		goto aF
	}
	X = ba
aG:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(X+9))))
	at = cu & 2
	if at != 0 {
		ao = X
		s = E
		t = at
		u = as
		goto at
	}
	bb = X
	bc = at
	goto aD
aF:
	ct = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = ct
	goto aG
aj:
	bi = au
	goto e
al:
	cx = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = cx
	goto am
an:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16950067, 0)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cz = m.G1
	if cz == bh {
		ay = Y
		az = av
		aA = aw
		aB = ax
		aC = bh
		goto d
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	m.StepsLeft = b - 1
	Fn2372(m, F, 16819401)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ay = F
		az = Z
		aA = aa
		aB = ab
		aC = 2
		goto d
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ad = G + 16
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == -1 {
		br = c
		bs = G
		bt = ad
		bu = ae
		bv = f
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae + 1
	aD = ad
	aE = ae
	goto D
E:
	aF = 0
	cQ = m.G1
	if cQ == 2 {
		goto aH
	}
	aG = 369
	aH = c
	aI = 2347
	af = c
	bj = aF
	bk = aF
aI:
	c1 = m.G1
	if c1 == 2 {
		goto aJ
	}
	bl = aF
aK:
	c8 = m.G1
	if c8 == 0 {
		goto aL
	}
	aK = bj
	aL = bk
aM:
	da = m.G1
	bn = 0
	if base.B2i32(da == bn)|base.B2i32(bl == bn) != 0 {
		goto aN
	}
	bo = af
aO:
	dd = m.G1
	if dd == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		i = c
		j = G
		k = aD
		l = aE
		n = f
		o = 3
		goto a
	}
	aM = bp
	goto F
aH:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 24
	cU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aG = cV
	aH = cW
	aI = cX
	af = cY
	bj = c0
	bk = cZ
	goto aI
aQ:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aG
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aK
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	bp = 0
	goto f
aJ:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bl = c7
	goto aK
aL:
	c9 = m.G0
	aJ = c9 - 16
	m.G0 = aJ
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bm
	aK = bm
	aL = aJ
	goto aM
aN:
	m.StepsLeft = b - 1
	db = Fn2501(m, aK, aG, aH, aI, af)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aQ
	}
	bo = db
	goto aO
aP:
	m.G0 = aL + 16
	bp = bo
	goto f
G:
	m.G0 = C + 16
	m.StepsLeft = b
	return aM
H:
	m.StepsLeft = b - 1
	Fn2372(m, x, 16819401)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		i = x
		j = H
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dt = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = dt
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16950256, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		i = ag
		j = aN
		k = aO
		l = aP
		n = aQ
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dy = *(*int32)(unsafe.Add(a, _consts[51]))
	aR = dy
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, aR, 16948975, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		i = aR
		j = bs
		k = bt
		l = bu
		n = bv
		o = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3690(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bA, bB, bC, bD, bE, u, bF, bG, bH, bI, bJ, d, v, aI, w int32
	var aJ, bK, bL, bM, bN, bO, bP, bQ, g, bR, bS, aK, i, x, bT, bU int32
	var aL, aM, af, y, z, bV, J, ag, ah, bW, aN, bX, bY, aO, bZ, aP int32
	var b0, j, b1, K, aQ, e, ai, L, b2, N, b3, b4, b5, b6, b7, O int32
	var b8, b9, ca, cb, P, aj, aR, ak, cc, cd, ce, cf, cg, ch, ci, Q int32
	var cj, ck, R, cl, aS, al, k, l, n, cm, f, cn, aT, aU, S, A int32
	var T, am, co, U, an, ao, cp, aV, cq, cr, ap, cs, aW, ct, V, cu int32
	var aq, aX, aY, ar, aZ, a0, a1, cv, a2, as, at, au, cw, cx, W, cy int32
	var a3, cz, cA, B, X, Y, Z, cB, cC, cD, av, aw, ax, ay, az, cE int32
	var cF, cG, cH, cI, cJ, aa, cK, cL, cM, a4, a5, cN, ab, cO, ac, cP int32
	var cQ, cR, cS, cT, a6, cU, cV, c, a7, cW, cX, cY, cZ, c0, c1, c2 int32
	var aA, c3, a8, a9, aB, C, ba, c4, bb, bc, c5, h, c6, bd, be, bf int32
	var c7, bg, c8, c9, bh, aC, ad, da, bi, db, dc, bj, D, E, dd, bk int32
	var bl, de, df, aD, dg, bm, dh, di, bn, bo, bp, dj, dk, dl, dm, dn int32
	var do, bq, dp, dq, dr, ds, dt, br, bs, bt, du, bu, bv, dv, dw, bw int32
	var F, G, H, dx, dy, dz, aE, aF, aG, dA, dB, ae, dC, dD, dE, bx int32
	var by, bz, aH, dF, dG, dH, dI, o, p, q, r, s, dJ, dK, dL, dM int32
	var dN, dO, I, dP, dQ, dR int32
	t = 0
	bA = m.G1
	if bA == 2 {
		goto k
	}
	d = l0
	v = t
	aI = t
	w = t
	aJ = t
l:
	bK = m.G1
	if bK == 2 {
		goto m
	}
	g = t
n:
	bR = m.G1
	if bR == 0 {
		goto o
	}
	i = aI
	x = aJ
p:
	bT = m.G1
	if bT == 0 {
		goto q
	}
	af = v
	y = i
	z = w
r:
	bV = m.G1
	if bV == 0 {
		goto s
	}
	ah = af
t:
	bW = m.G1
	aN = 0
	if base.B2i32(bW == aN)|base.B2i32(g == aN) != 0 {
		goto u
	}
v:
	bY = m.G1
	if bY == 0 {
		goto w
	}
	aO = ah
x:
	bZ = m.G1
	if bZ == 0 {
		goto y
	}
	e = aO
	ai = y
	L = z
z:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ab = ai
B:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
D:
	dt = m.G1
	if dt == 0 {
		goto E
	}
	F = e
	G = ab
	H = L
c:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	aE = F
	aF = G
	aG = H
I:
	dA = m.G1
	if dA == 0 {
		goto J
	}
	ae = d
K:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	dE = m.G1
	if dE == 0 {
		goto N
	}
	bx = ae
	by = aE
	bz = aF
	aH = aG
O:
	dF = m.G1
	if dF == 0 {
		goto P
	}
Q:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	dI = m.G1
	if dI == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d = bF
	v = bG
	aI = bJ
	w = bH
	aJ = bI
	goto l
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = s
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(I))) = o
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = x
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 20
	m.StepsLeft = b
	return 0
m:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	g = bQ
	goto n
o:
	bS = m.G0
	aK = bS - 16
	m.G0 = aK
	i = base.B2i32(d == 0)
	x = aK
	goto p
q:
	if i != 0 {
		F = v
		G = i
		H = w
		goto c
	}
	if d&3 != 0 {
		F = v
		G = i
		H = w
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if bU&31 != 12 {
		F = v
		G = i
		H = w
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aM = aL & -2
	af = aM
	y = aM
	z = aL
	goto r
s:
	J = af
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17892528 {
		aO = J
		goto x
	}
	ag = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ag != 0 {
		J = ag
		goto U
	}
	ah = ag
	goto t
u:
	m.StepsLeft = b - 1
	Fn2371(m, y, 17892528)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		o = d
		p = ah
		q = y
		r = z
		s = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aP = d + 20
	if z&1 == 0 {
		goto V
	}
	j = aP
W:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(j+9))))
	if b1&2 != 0 {
		aE = j
		aF = y
		aG = z
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aQ = base.B2i32(K != 1)
	if K != 1 {
		bx = d
		by = j
		bz = aQ
		aH = K
		goto O
	}
	e = j
	ai = aQ
	L = K
	goto z
V:
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)))
	j = b0
	goto W
A:
	N = 0
	b3 = m.G1
	if b3 == 2 {
		goto X
	}
	P = e
	aj = N
	aR = N
	ak = N
Y:
	cc = m.G1
	if cc == 2 {
		goto Z
	}
	Q = N
aa:
	cj = m.G1
	if cj == 0 {
		goto ab
	}
	R = aR
ac:
	cl = m.G1
	if R != 0 {
		goto ad
	}
	aS = 1
ae:
	if aS != 0 {
		goto af
	}
	ar = P
	aZ = aj
	a0 = R
	a1 = ak
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	a2 = ar
	as = aZ
	at = a0
	au = a1
ai:
	cw = m.G1
	if cw == 0 {
		goto aj
	}
	W = a2
ak:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(Q == 1) != 0 {
		goto al
	}
am:
	cA = m.G1
	if cA == 0 {
		goto an
	}
	B = W
	X = as
	Y = at
	Z = au
d:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(Q == 2) != 0 {
		goto ao
	}
ap:
	cD = m.G1
	if cD == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a5 = 1
	cN = m.G1
	if cN == a5 {
		o = d
		p = e
		q = ai
		r = L
		s = a5
		goto a
	}
	ab = a4
	goto B
X:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	b9 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = b8
	aj = cb
	aR = b9
	ak = ca
	goto Y
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = az
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = av
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 16
	a4 = 0
	goto g
Z:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	Q = ci
	goto aa
ab:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(P+9))))
	R = base.B2i32(ck&2 == 0)
	goto ac
ad:
	aS = cl
	goto ae
af:
	al = P
	k = aj
	l = R
	n = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto as
	}
	S = al
	A = k
	T = l
	am = n
at:
	co = m.G1
	if co == 0 {
		goto au
	}
	ao = am
av:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(Q == aV) != 0 {
		goto aw
	}
ax:
	cr = m.G1
	if cr == 0 {
		goto ay
	}
	ap = ao
az:
	cs = m.G1
	if cs == 0 {
		goto aA
	}
	aX = S
	aY = T
aB:
	ar = aX
	aZ = A
	a0 = aY
	a1 = ap
	goto ag
as:
	f = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if f == 2 {
		a2 = f
		as = k
		at = l
		au = n
		goto ai
	}
	if f == 0 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	if f&3 != 0 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if cn&31 != 12 {
		B = f
		X = k
		Y = l
		Z = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aU = aT & -2
	S = f
	A = aT
	T = aU
	am = aU
	goto at
au:
	U = am
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U == 17892528 {
		ap = U
		goto az
	}
	an = *(*int32)(unsafe.Add(a, uint32(U+52)))
	if an != 0 {
		U = an
		goto aC
	}
	ao = an
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2371(m, T, 17892528)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		av = S
		aw = A
		ax = T
		ay = ao
		az = 0
		goto e
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	aW = S + 20
	if A&1 == 0 {
		goto aD
	}
	V = aW
aE:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(V+9))))
	aq = cu & 2
	if aq != 0 {
		al = V
		k = A
		l = aq
		n = ap
		goto ar
	}
	aX = V
	aY = aq
	goto aB
aD:
	ct = *(*int32)(unsafe.Add(a, uint32(aW)))
	V = ct
	goto aE
ah:
	a4 = ar
	goto g
aj:
	cx = *(*int32)(unsafe.Add(a, _consts[50]))
	W = cx
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, W, 16950067, 0)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cz = m.G1
	if cz == a3 {
		av = W
		aw = as
		ax = at
		ay = au
		az = a3
		goto e
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn2372(m, B, 16819401)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		av = B
		aw = X
		ax = Y
		ay = Z
		az = 2
		goto e
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = 0
	cP = m.G1
	if cP == 2 {
		goto aF
	}
	c = ab
	a7 = ac
aG:
	cW = m.G1
	if cW == 2 {
		goto aH
	}
	aA = ac
aI:
	c3 = m.G1
	if c3 == 0 {
		goto aJ
	}
	aB = ac
	C = a7
	ba = ac
aK:
	c4 = m.G1
	if c4 == 0 {
		goto aL
	}
	bc = aB
aM:
	c5 = m.G1
	if c5 == 0 {
		goto aN
	}
	aC = c
	ad = C
aO:
	da = m.G1
	bi = 0
	if base.B2i32(da == bi)|base.B2i32(aA == bi) != 0 {
		goto aP
	}
	bj = aC
aQ:
	D = bj
	E = ad
b:
	dd = m.G1
	if dd == 0 {
		goto h
	}
	bk = D
	bl = E
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	aD = bk
aT:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aA == 1) != 0 {
		goto aU
	}
aV:
	di = m.G1
	if di == 0 {
		goto aW
	}
h:
	ds = m.G1
	if ds == 1 {
		o = d
		p = e
		q = ab
		r = L
		s = 2
		goto a
	}
	goto D
aF:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 8
	cT = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(a6)))
	cV = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	c = cU
	a7 = cV
	goto aG
i:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bp
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bn
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	goto h
aH:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aA = c2
	goto aI
aJ:
	a8 = c + 16
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	aB = a9
	C = a8
	ba = base.B2i32(a9 == 0)
	goto aK
aL:
	if ba != 0 {
		bk = c
		bl = C
		goto aR
	}
	bb = aB - 1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	bc = bb
	goto aM
aN:
	if bc != 0 {
		D = c
		E = C
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if h == 0 {
		D = c
		E = h
		goto b
	}
	if h&3 != 0 {
		D = c
		E = h
		goto b
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c6&2079 != 5 {
		D = c
		E = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd == 0 {
		goto j
	}
	be = c + 8
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	if bf&2 != 0 {
		goto aX
	}
	bg = bf
aY:
	if bg&4 == 0 {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn8018(m, c8, c9)
	a = m.M
	b = m.StepsLeft
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 0
	bh = c + 8
	*(*int64)(unsafe.Add(a, uint32(bh))) = 8589934592
	aC = bh
	ad = h
	goto aO
aX:
	m.StepsLeft = b - 1
	Fn8210(m, bd)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = c7
	goto aY
aP:
	m.StepsLeft = b - 1
	db = Fn5980(m, ad)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		bn = aC
		bo = ad
		bp = 0
		goto i
	}
	bj = db
	goto aQ
aS:
	df = *(*int32)(unsafe.Add(a, _consts[51]))
	aD = df
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn2345(m, aD, 16950285, 0)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dh = m.G1
	if dh == bm {
		bn = aD
		bo = bl
		bp = bm
		goto i
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if br == 0 {
		goto f
	}
	bs = e + 8
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if bt&2 != 0 {
		goto aZ
	}
	bu = bt
a0:
	if bu&4 == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	dv = *(*int32)(unsafe.Add(a, uint32(e+4)))
	dw = *(*int32)(unsafe.Add(a, uint32(bv-8)))
	if dv != dw {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn8210(m, bv-24)
	a = m.M
	b = m.StepsLeft
f:
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	bw = 16
	*(*int32)(unsafe.Add(a, uint32(e+bw))) = 0
	*(*int64)(unsafe.Add(a, uint32(e+8))) = 8589934592
	m.G0 = x + bw
	m.StepsLeft = b
	return d
aZ:
	m.StepsLeft = b - 1
	Fn8210(m, br)
	a = m.M
	b = m.StepsLeft
	du = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = du
	goto a0
a1:
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	goto f
F:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16819401)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = d
		p = F
		q = G
		r = H
		s = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	dB = *(*int32)(unsafe.Add(a, _consts[52]))
	ae = dB
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16949004, 0)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		o = ae
		p = aE
		q = aF
		r = aG
		s = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2365(m, 16783129, x)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = bx
		p = by
		q = bz
		r = aH
		s = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3742(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aU, aV, aW, aX, aY, n, aZ, a0, a1, a2, a3, c, ah, v, o int32
	var ai, a4, a5, a6, a7, a8, a9, ba, f, bb, aj, ak, O, d, bc, al int32
	var bd, be, e, bf, w, bg, bh, bi, bj, bk, x, bl, bm, bn, bo, P int32
	var am, an, ao, bp, bq, br, bs, bt, bu, bv, Q, bw, bx, R, S, by int32
	var ap, T, aq, ar, as, bz, at, p, U, q, y, V, z, bA, bB, au int32
	var bC, bD, bE, av, aw, W, A, X, bF, B, Y, Z, bG, ax, bH, bI int32
	var ay, bJ, az, aa, bK, ab, aA, bL, aB, C, bM, aC, aD, aE, aF, bN int32
	var bO, bP, bQ, bR, bS, D, bT, bU, bV, r, aG, bW, E, bX, F, s int32
	var bY, bZ, b0, G, b1, H, I, b2, b3, b4, b5, J, aH, aI, aJ, ac int32
	var t, b6, K, b7, aK, b8, b9, aL, ca, cb, aM, cc, cd, ad, aN, L int32
	var aO, ce, cf, aP, aQ, ae, af, cg, ch, N, ci, cj, ck, aR, aS, aT int32
	var cl, cm, ag, cn, co, cp, g, h, i, j, k, cq, cr, cs, ct, cu int32
	var cv, u, cw, cx, cy int32
	_ = b3
	l = 0
	aU = m.G1
	if aU == 2 {
		goto f
	}
	c = l0
	ah = l
	v = l
	o = l
	ai = l
g:
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	f = l
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	O = ah
	d = ai
k:
	bc = m.G1
	al = 0
	if base.B2i32(bc == al)|base.B2i32(f == al) != 0 {
		goto l
	}
	e = O
m:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto n
	}
	E = v
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	F = E
	s = o
q:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 2) != 0 {
		goto r
	}
	G = F
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	H = G
	I = s
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto v
	}
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	ae = H
	af = I
y:
	cg = m.G1
	if cg == 0 {
		goto z
	}
	N = c
A:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	ck = m.G1
	if ck == 0 {
		goto D
	}
	aR = N
	aS = ae
	aT = af
E:
	cl = m.G1
	if cl == 0 {
		goto F
	}
	ag = aR
G:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c = aZ
	ah = a0
	v = a3
	o = a1
	ai = a2
	goto g
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = k
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	m.StepsLeft = b
	return 0
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto i
j:
	aj = m.G0
	ak = aj - 16
	m.G0 = ak
	O = aj
	d = ak
	goto k
l:
	m.StepsLeft = b - 1
	bd = Fn3686(m, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		g = c
		h = O
		i = v
		j = o
		k = 0
		goto a
	}
	e = bd
	goto m
n:
	w = 0
	bg = m.G1
	if bg == 2 {
		goto K
	}
	P = e
	am = w
	an = w
	ao = w
L:
	bp = m.G1
	if bp == 2 {
		goto M
	}
	Q = w
N:
	bw = m.G1
	if bw == 0 {
		goto O
	}
	R = am
	S = ao
P:
	by = m.G1
	if S != 0 {
		goto Q
	}
	ap = 1
R:
	if ap == 0 {
		C = R
		goto c
	}
	T = P
	aq = R
	ar = an
	as = S
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = m.G1
	if bz == 0 {
		goto T
	}
	q = T
	y = aq
	V = ar
	z = as
U:
	bA = m.G1
	if bA == 0 {
		goto V
	}
W:
	bB = m.G1
	au = 0
	if base.B2i32(bB == au)|base.B2i32(Q == au) != 0 {
		goto X
	}
Y:
	bD = m.G1
	if bD == 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 0 {
		goto ab
	}
	W = y
	A = V
	X = z
ac:
	bF = m.G1
	if bF == 0 {
		goto ad
	}
	Z = W
ae:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(Q == 1) != 0 {
		goto af
	}
ag:
	bI = m.G1
	if bI == 0 {
		goto ah
	}
	ay = Z
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	aB = ay
ak:
	C = aB
c:
	bM = m.G1
	if bM == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aG = 1
	bW = m.G1
	if bW == aG {
		g = c
		h = e
		i = v
		j = o
		k = aG
		goto a
	}
	E = r
	goto o
K:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(x)+12))
	P = bl
	am = bm
	an = bo
	ao = bn
	goto L
d:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aF
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aD
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 16
	r = 0
	goto b
M:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	Q = bv
	goto N
O:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(P+8))))
	R = 1
	S = bx & 128
	goto P
Q:
	ap = by
	goto R
T:
	at = 0
	p = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if p == 2 {
		C = at
		goto c
	}
	if p == 0 {
		goto am
	}
	if p&3 != 0 {
		goto an
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)))
	if U&2048 != 0 {
		goto ao
	}
	q = p
	y = at
	V = U
	z = U&31 - 5
	goto U
am:
	r = 1
	goto b
an:
	r = 1
	goto b
ao:
	r = 1
	goto b
V:
	switch z {
	case 0:
		C = y
		goto c
	default:
	case 7:
		goto aa
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn2372(m, q, 16819401)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		aC = y
		aD = V
		aE = z
		aF = 0
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	av = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aw = av & -2
	W = aw
	A = av
	X = aw
	goto ac
ad:
	B = W
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17892528 {
		ay = B
		goto ai
	}
	Y = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if Y != 0 {
		B = Y
		goto ap
	}
	Z = Y
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2371(m, X, 17892528)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bH = m.G1
	if bH == ax {
		aC = Z
		aD = A
		aE = X
		aF = ax
		goto d
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	az = q + 20
	aa = 1
	if A&aa == 0 {
		goto aq
	}
	ab = az
ar:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(ab+8))))
	bL = base.B2i32(aA&128 == 0)
	if aA&128 == 0 {
		T = ab
		aq = aa
		ar = A
		as = bL
		goto S
	}
	aB = aa
	goto ak
aq:
	bK = *(*int32)(unsafe.Add(a, uint32(az)))
	ab = bK
	goto ar
al:
	r = C
	goto b
p:
	if E != 0 {
		ae = E
		af = o
		goto y
	}
	F = d + 12
	s = d + 8
	goto q
r:
	m.StepsLeft = b - 1
	bZ = Fn3677(m, e, F, s)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		g = c
		h = e
		i = F
		j = s
		k = 2
		goto a
	}
	G = bZ
	goto s
t:
	if G == 0 {
		aR = c
		aS = G
		aT = s
		goto E
	}
	H = d + 12
	I = d + 8
	goto u
v:
	m.StepsLeft = b - 1
	b3 = Fn3677(m, e, H, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = c
		h = e
		i = H
		j = I
		k = 3
		goto a
	}
	goto w
x:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if J == 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = J & 3
	aJ = 0
	if 4 <= uint32(J) {
		goto as
	}
	aN = aJ
at:
	L = aN + aH
	aO = aI
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	cf = ce ^ -1
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cf)
	aP = 1
	aQ = aO - aP
	if aQ != 0 {
		L = L + aP
		aO = aQ
		goto au
	}
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
as:
	ac = aJ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = ac + aH
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	K = -1
	b7 = b6 ^ K
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(b7)
	aK = t + 1
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	b9 = b8 ^ K
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(b9)
	aL = t + 2
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	cb = ca ^ K
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(cb)
	aM = t + 3
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	cd = cc ^ K
	*(*uint8)(unsafe.Add(a, uint32(aM))) = uint8(cd)
	ad = ac + 4
	if J&-4 != ad {
		ac = ad
		goto av
	}
	if aI == 0 {
		goto e
	}
	aN = ad
	goto at
z:
	ch = *(*int32)(unsafe.Add(a, _consts[52]))
	N = ch
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, N, 16949865, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		g = N
		h = e
		i = ae
		j = af
		k = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	cm = *(*int32)(unsafe.Add(a, _consts[50]))
	ag = cm
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16950161, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		g = ag
		h = e
		i = aS
		j = aT
		k = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aH, aI, aJ, aK, aL, c, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var n, h, i, f, F, aa, ab, G, t, aV, aW, aX, aY, aZ, a0, a1 int32
	var u, a2, a3, H, a4, v, w, d, a5, ac, ad, I, a6, a7, a8, a9 int32
	var ba, J, bb, bc, K, ae, bd, be, bf, bg, bh, bi, bj, L, bk, bl int32
	var af, g, ag, bm, bn, bo, ah, bp, bq, br, bs, ai, bt, bu, aj, bv int32
	var bw, bx, by, bz, bA, N, bB, bC, bD, ak, bE, x, bF, al, bG, bH int32
	var am, y, O, bI, bJ, an, bK, j, bL, ao, P, bM, ap, bN, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, Q, aA, z, A, aB, aC, bO, aD int32
	var aE, o, B, C, bP, bQ, bR, k, bS, R, p, D, bT, bU, bV, E int32
	var q, bW, r, s, bX, S, T, U, V, W, X, Y, bY, bZ, b0, b1 int32
	var b2, b3, e, b4, b5, b6 int32
	var b7, aF, aG, Z int64
	l = 0
	aH = m.G1
	if aH == 2 {
		goto f
	}
	n = l0
	h = l1
	i = l2
	f = l3
	F = l4
	aa = l
	ab = l
	G = l
	t = l
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	u = l
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	v = F
	w = aa
	d = ab
k:
	a5 = m.G1
	ac = 0
	if base.B2i32(a5 == ac)|base.B2i32(u == ac) != 0 {
		goto l
	}
	x = w
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	y = v
	O = G
o:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(u == 1) != 0 {
		goto p
	}
	j = y
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	aw = i
	ax = f
	ay = j
	az = x
	Q = O
s:
	aA = aw
	z = ax
	A = ay
	aB = az
	aC = t
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if bO == 0 {
		goto u
	}
	o = aA
	B = aB
	C = aC
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	p = o
	D = B
x:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(u == 2) != 0 {
		goto y
	}
z:
	bV = m.G1
	if bV == 0 {
		r = p
		s = D
		goto a
	}
	E = p
	q = D
c:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	r = E
	s = q
a:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 36
	aL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = aM
	h = aU
	i = aN
	f = aO
	F = aP
	aa = aQ
	ab = aR
	G = aS
	t = aT
	goto g
b:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = Y
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 36
	m.StepsLeft = b
	return 0
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	u = a1
	goto i
j:
	a3 = m.G0
	H = a3 - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	a4 = *(*int32)(unsafe.Add(a, _consts[53]))
	v = 0
	w = a4
	d = H
	goto k
l:
	ad = 4
	I = 0
	a6 = m.G1
	if a6 == 2 {
		goto C
	}
	K = w
	ae = I
	aF = 0
D:
	bd = m.G1
	if bd == 2 {
		goto E
	}
	L = I
F:
	bk = m.G1
	if bk == 0 {
		goto G
	}
	g = ae
	ag = I
	Z = aF
H:
	bm = m.G1
	if bm == 0 {
		goto I
	}
J:
	bo = m.G1
	ah = 0
	if base.B2i32(bo == ah)|base.B2i32(L == ah) != 0 {
		goto K
	}
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
P:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(L == 1) != 0 {
		goto Q
	}
R:
	bu = m.G1
	if bu == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		S = i
		T = f
		U = v
		V = w
		W = G
		X = t
		Y = 0
		goto b
	}
	x = ak
	goto m
C:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int64)(unsafe.Add(a, uint32(J)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = bb
	ae = bc
	aF = b7
	goto D
e:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(N))) = K
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = Z
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 16
	ak = 0
	goto d
E:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	L = bj
	goto F
G:
	bl = m.G0
	af = bl - 16
	m.G0 = af
	aG = base.I64_extend_i32_u(ad) * base.I64_extend_i32_u(f)
	g = af
	ag = base.B2i32(int64(uint64(aG)>>32) == 0)
	Z = aG
	goto H
I:
	if ag != 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bn = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if bn != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	goto J
K:
	m.StepsLeft = b - 1
	Fn2803(m, K, 16783268, g)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		aj = 0
		goto e
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.G0 = g + 16
	ak = base.I32_wrap_i64(Z)
	goto d
Q:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bt = m.G1
	if bt == ai {
		aj = ai
		goto e
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	bG = base.B2i32(al&16 == 0)
	if al&16 == 0 {
		goto T
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+8)))
	am = bH
U:
	y = am + 44
	O = bG
	goto o
T:
	am = v
	goto U
p:
	m.StepsLeft = b - 1
	bJ = Fn3771(m, y, x)
	a = m.M
	b = m.StepsLeft
	an = 1
	bK = m.G1
	if bK == an {
		S = i
		T = f
		U = y
		V = x
		W = O
		X = t
		Y = an
		goto b
	}
	j = bJ
	goto q
r:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao + P
	bM = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bM
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + P
	bN = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(j+P))) = bN
	aq = base.B2i32(f == 2)
	if aq == 0 {
		goto V
	}
	at = aq
W:
	au = h + 24
	*(*int32)(unsafe.Add(a, uint32(au))) = j
	*(*int32)(unsafe.Add(a, uint32(h+16))) = f
	*(*int32)(unsafe.Add(a, uint32(h+12))) = i
	av = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[54]))))
	aw = av
	ax = 0
	ay = av + 17897504
	az = at
	Q = au
	goto s
V:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar + 4
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = as
	at = as
	goto W
u:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aE = aD - 67
	o = aE
	B = aD
	C = base.B2i32(19 < uint32(aE))
	goto v
w:
	if C != 0 {
		E = o
		q = B
		goto c
	}
	bQ = base.B2i32(int32(1)<<(uint(o)%32)&589857 == 0)
	if int32(1)<<(uint(o)%32)&589857 == 0 {
		E = bQ
		q = B
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(Q)))
	k = *(*int32)(unsafe.Add(a, uint32(z+bR)))
	bS = base.B2i32(k == 0)
	if k == 0 {
		r = k
		s = bS
		goto a
	}
	R = k & 3
	if R != 0 {
		r = k
		s = R
		goto a
	}
	p = k
	D = R
	goto x
y:
	m.StepsLeft = b - 1
	Fn2819(m, n, p)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		S = p
		T = z
		U = A
		V = D
		W = Q
		X = C
		Y = 2
		goto b
	}
	goto z
A:
	if q != 0 {
		r = E
		s = q
		goto a
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return h
B:
	aA = r
	z = z + 4
	A = A + 1
	aB = s
	aC = C
	goto t
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, af, ag, ah, ai, aj, c, ak, al, am, an, ao, ap, aq, ar, as int32
	var o, p, i, f, q, N, O, P, Q, at, au, av, aw, ax, ay, az int32
	var j, aA, aB, E, aC, R, S, aD, r, s, t, F, aE, T, U, aF int32
	var aG, e, aH, u, V, W, X, Y, aI, aJ, aK, aL, k, l, n, v int32
	var aM, G, H, aN, aO, Z, aP, w, aQ, aa, aR, I, J, aS, aT, aU int32
	var K, aV, g, aW, L, aX, ab, ac, aY, aZ, x, a0, ad, ae, y, z int32
	var A, B, C, D, a1, a2, a3, a4, a5, a6, d, a7, a8, a9 int32
	h = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	o = l0
	p = l1
	i = l2
	f = l3
	q = l4
	N = h
	O = h
	P = h
	Q = h
d:
	at = m.G1
	if at == 2 {
		goto e
	}
	j = h
f:
	aA = m.G1
	if aA == 0 {
		goto g
	}
	r = N
	s = O
	t = P
	F = Q
h:
	aE = m.G1
	T = 0
	if base.B2i32(aE == T)|base.B2i32(j == T) != 0 {
		goto i
	}
	e = r
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	k = i
	l = f
	n = q
	v = s
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	H = e
n:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	w = H
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	aa = w
r:
	aR = m.G1
	if aR == 0 {
		goto s
	}
	J = aa
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	K = J
v:
	aV = m.G1
	if aV == 0 {
		goto w
	}
x:
	g = K
b:
	aW = m.G1
	if aW != 0 {
		goto y
	}
	L = l >> 15
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
	x = g
B:
	a0 = m.G1
	if a0 == 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 36
	aj = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+32))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ak
	p = as
	i = al
	f = am
	q = an
	N = ao
	O = ap
	P = aq
	Q = ar
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = D
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = F
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 36
	m.StepsLeft = b
	return
e:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	j = az
	goto f
g:
	aB = m.G0
	E = aB - 16
	m.G0 = E
	if f != 0 {
		goto E
	}
	R = -1
F:
	S = f + 20
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 3
	r = R
	s = aD
	t = E
	F = S
	goto h
E:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	R = aC >> 15
	goto F
i:
	U = 1
	m.StepsLeft = b - 1
	aF = Fn3770(m, o, r, s, 16, U, t)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == U {
		y = i
		z = f
		A = q
		B = r
		C = s
		D = 0
		goto a
	}
	e = aF
	goto j
k:
	u = p + 12
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	W = 4
	*(*int32)(unsafe.Add(a, uint32(V+W))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = V
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	X = i + W
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != 0 {
		goto G
	}
H:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	k = aL
	l = aK
	n = base.B2i32(q == 0)
	v = u
	goto l
G:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = Y
	aI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(aJ+8))) = e
	goto H
m:
	if n != 0 {
		aa = e
		goto r
	}
	G = *(*int32)(unsafe.Add(a, _consts[56]))
	if G != 0 {
		g = G
		goto b
	}
	H = G
	goto n
o:
	m.StepsLeft = b - 1
	aO = Fn6292(m, 16779313, 19)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aP = m.G1
	if aP == Z {
		y = k
		z = l
		A = n
		B = H
		C = v
		D = Z
		goto a
	}
	w = aO
	goto p
q:
	*(*int32)(unsafe.Add(a, _consts[56])) = w
	g = w
	goto b
s:
	I = *(*int32)(unsafe.Add(a, _consts[55]))
	if I != 0 {
		g = I
		goto b
	}
	J = I
	goto t
u:
	m.StepsLeft = b - 1
	aT = Fn6292(m, 16864277, 14)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		y = k
		z = l
		A = n
		B = J
		C = v
		D = 2
		goto a
	}
	K = aT
	goto v
w:
	*(*int32)(unsafe.Add(a, _consts[55])) = K
	goto x
y:
	L = l
	goto z
A:
	ab = 3
	ac = 0
	m.StepsLeft = b - 1
	aY = Fn3808(m, o, L, k, g, ab, ac, 33, ac)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		y = k
		z = L
		A = n
		B = g
		C = v
		D = ab
		goto a
	}
	x = aY
	goto B
C:
	ad = p + 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(x+8))) = ae
	*(*int32)(unsafe.Add(a, uint32(ad))) = x
	*(*int32)(unsafe.Add(a, uint32(ae+4))) = x
	m.G0 = t + 16
	goto D
}
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bE, bF, bG, bH, bI, k, bJ, bK, bL, bM, bN, bO, W, c, aM int32
	var p, aN, aO, bP, bQ, bR, bS, bT, bU, bV, q, bW, bX, X, r, B int32
	var s, bY, bZ, t, C, b0, aP, u, b1, b2, b3, b4, b5, f, b6, b7 int32
	var b8, b9, ca, cb, cc, Y, v, Z, aQ, aR, D, E, cd, ce, cf, cg int32
	var ch, ci, cj, F, ck, cl, aS, G, H, cm, cn, I, co, aT, aU, cp int32
	var cq, w, cr, aV, J, cs, aW, ct, aX, cu, l, cv, aY, cw, aZ, aa int32
	var ab, cx, cy, cz, ac, cA, ad, ae, af, ag, ah, cB, cC, cD, cE, cF int32
	var cG, g, cH, cI, cJ, a0, cK, ai, cL, aj, a1, cM, x, ak, a2, a3 int32
	var a4, a5, a6, a7, y, cN, h, al, am, cO, an, ao, ap, aq, cP, a8 int32
	var a9, ar, as, cQ, at, au, av, cR, ba, cS, cT, cU, cV, cW, bb, cX int32
	var cY, aw, bc, cZ, c0, c1, c2, c3, c4, c5, bd, c6, c7, K, c8, ax int32
	var ay, c9, be, da, db, dc, dd, de, df, dg, dh, bf, di, dj, dk, bg int32
	var dl, dm, L, d, z, dn, bh, A, do, dp, dq, dr, ds, N, dt, du int32
	var dv, dw, i, bi, bj, az, dx, dy, dz, dA, dB, dC, dD, O, dE, dF int32
	var bk, dG, aA, e, bl, dH, bm, aB, aC, dI, aD, dJ, bn, dK, dL, P int32
	var dM, dN, bo, dO, aE, dP, bp, bq, dQ, dR, dS, aF, aG, aH, dT, dU int32
	var dV, dW, dX, dY, Q, dZ, d0, d1, br, d2, n, d3, bs, aI, d4, bt int32
	var bu, bv, d5, d6, bw, d7, d8, d9, ea, eb, bx, ec, ed, aJ, by, ee int32
	var ef, eg, eh, ei, ej, ek, bz, el, em, R, en, aK, aL, eo, bA, ep int32
	var eq, er, es, et, eu, ev, ew, bB, ex, ey, ez, eA, eB, S, T, U int32
	var V, eC, eD, eE, eF, eG, eH, o, eI, eJ, eK int32
	var bC, bD int64
	j = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	W = l0
	c = l1
	aM = j
	p = j
	aN = j
	aO = j
k:
	bP = m.G1
	if bP == 2 {
		goto l
	}
	q = j
m:
	bW = m.G1
	if bW == 0 {
		goto n
	}
	r = aM
	B = aN
	s = aO
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	t = r
	C = B
q:
	b0 = m.G1
	aP = 0
	if base.B2i32(b0 == aP)|base.B2i32(q == aP) != 0 {
		goto r
	}
	ai = C
s:
	cL = m.G1
	if cL == 0 {
		a6 = t
		a7 = p
		y = ai
		goto t
	}
	aj = t
	a1 = ai
u:
	cM = m.G1
	if cM == 0 {
		goto v
	}
	a3 = aj
	a4 = p
	a5 = a1
w:
	a6 = a3
	a7 = a4
	y = a5
t:
	cN = m.G1
	if cN == 0 {
		goto x
	}
	at = a6
	au = a7
	av = y
y:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
A:
	dm = m.G1
	if dm == 0 {
		goto B
	}
	L = at
	d = au
	z = av
d:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	n = L
D:
	d3 = m.G1
	if d3 == 0 {
		goto E
	}
F:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
H:
	eB = m.G1
	if eB == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	W = bJ
	c = bO
	aM = bK
	p = bL
	aN = bM
	aO = bN
	goto k
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = V
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 24
	m.StepsLeft = b
	return 0
l:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	q = bV
	goto m
n:
	bX = m.G0
	X = bX - 16
	m.G0 = X
	r = X
	B = base.B2i32(uint32(c) < 256)
	s = X
	goto o
p:
	if B != 0 {
		aj = r
		a1 = B
		goto u
	}
	bZ = base.B2i32(1073741824 <= uint32(c))
	if 1073741824 <= uint32(c) {
		at = r
		au = p
		av = bZ
		goto y
	}
	t = r + 12
	C = c << 2
	goto q
r:
	u = 0
	b1 = m.G1
	if b1 == 2 {
		goto J
	}
	Y = t
	v = C
	Z = 1
	aQ = u
	aR = u
	D = u
	E = u
K:
	cd = m.G1
	if cd == 2 {
		goto L
	}
	F = u
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	G = aQ
	H = aR
O:
	cm = m.G1
	if cm == 0 {
		goto P
	}
	I = Y
Q:
	co = m.G1
	aT = 0
	if base.B2i32(co == aT)|base.B2i32(F == aT) != 0 {
		goto R
	}
S:
	cq = m.G1
	if cq == 0 {
		goto T
	}
	w = I
U:
	cr = m.G1
	if cr == 0 {
		goto V
	}
	J = G
W:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(F == 1) != 0 {
		goto X
	}
	l = J
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	aa = D
	ab = E
aa:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(F == 2) != 0 {
		goto ab
	}
	ac = w
ac:
	cA = m.G1
	if cA == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cK = m.G1
	if cK == 1 {
		S = t
		T = p
		U = C
		V = 0
		goto a
	}
	ai = a0
	goto s
J:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 28
	b5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cb = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Y = b6
	v = cc
	Z = b7
	aQ = b8
	aR = b9
	D = ca
	E = cb
	goto K
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = ah
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ag
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	a0 = 0
	goto e
L:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	F = cj
	goto M
N:
	cl = m.G0
	aS = cl - 16
	m.G0 = aS
	G = base.B2i32(0 <= v)
	H = aS
	goto O
P:
	if G != 0 {
		w = Y
		goto U
	}
	cn = *(*int32)(unsafe.Add(a, _consts[6]))
	I = cn
	goto Q
R:
	aU = 0
	m.StepsLeft = b - 1
	Fn2345(m, I, 16936162, aU)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		ad = I
		ae = G
		af = D
		ag = E
		ah = aU
		goto b
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aV = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aV
	J = aV
	goto W
X:
	aW = 0
	m.StepsLeft = b - 1
	ct = Fn2811(m, J, aW, 32794, 1610612736, aW, 16)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cu = m.G1
	if cu == aX {
		ad = w
		ae = J
		af = D
		ag = E
		ah = aX
		goto b
	}
	l = ct
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	aY = l + 12
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(cw)
	aZ = l + 4
	*(*int64)(unsafe.Add(a, uint32(aZ))) = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	aa = aY
	ab = aZ
	goto aa
ab:
	m.StepsLeft = b - 1
	cy = Fn2944(m, v)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ad = w
		ae = l
		af = aa
		ag = ab
		ah = 2
		goto b
	}
	ac = cy
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = v
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	m.G0 = H + 16
	a0 = ac
	goto e
v:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = x
	ak = aj - (c<<2+15)&-16
	m.G0 = ak
	a2 = base.B2i32(c == x)
	if c == x {
		L = a2
		d = x
		z = ak
		goto d
	}
	a3 = a2
	a4 = x
	a5 = ak
	goto w
x:
	h = 0
	al = j
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(al<<2+W)))
	if am&1 != 0 {
		goto af
	}
	m.StepsLeft = b - 1
	cO = Fn6298(m, am)
	a = m.M
	b = m.StepsLeft
	an = cO
ag:
	ao = 0
	if h <= ao {
		a9 = ao
		goto f
	}
	ap = y
	aq = ao
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if an == cP {
		a9 = aq
		goto f
	}
	a8 = aq + 1
	if a8 != h {
		ap = ap + 4
		aq = a8
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(y+h<<2))) = an
	ar = h + 1
aj:
	as = al + 1
	cQ = base.B2i32(as != c)
	if as != c {
		h = ar
		al = as
		goto ae
	}
	L = cQ
	d = ar
	z = y
	goto d
af:
	an = am<<8 | 14
	goto ag
f:
	if h != a9 {
		ar = h
		goto aj
	}
	goto ai
z:
	ba = 0
	cS = m.G1
	if cS == 2 {
		goto ak
	}
	aw = c
	bc = ba
al:
	cZ = m.G1
	if cZ == 2 {
		goto am
	}
	bd = ba
an:
	c6 = m.G1
	if c6 == 0 {
		goto ao
	}
	ax = aw
	ay = bc
ap:
	c9 = m.G1
	be = 0
	if base.B2i32(c9 == be)|base.B2i32(bd == be) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
at:
	bg = 1
	dl = m.G1
	if dl == bg {
		S = at
		T = au
		U = av
		V = bg
		goto a
	}
	goto A
ak:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(bb)))
	cY = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aw = cX
	bc = cY
	goto al
au:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = ax
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = ay
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	goto at
am:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bd = c5
	goto an
ao:
	c7 = m.G0
	K = c7 - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K))) = aw
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 4
	c8 = *(*int32)(unsafe.Add(a, _consts[6]))
	ax = c8
	ay = K
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16929902, ay)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto au
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bh = 8
	A = 0
	do = m.G1
	if do == 2 {
		goto av
	}
	i = 4
	bi = A
	bj = A
	az = A
aw:
	dx = m.G1
	if dx == 2 {
		goto ax
	}
	O = A
ay:
	dE = m.G1
	if dE == 0 {
		goto az
	}
	aA = bi
	e = bj
	bl = A
	bD = 0
aA:
	dH = m.G1
	if dH == 0 {
		goto aB
	}
	aD = az
aC:
	dJ = m.G1
	bn = 0
	if base.B2i32(dJ == bn)|base.B2i32(O == bn) != 0 {
		goto aD
	}
aE:
	dL = m.G1
	if dL == 0 {
		goto aF
	}
	P = aD
aG:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(O == 1) != 0 {
		goto aH
	}
	aE = i
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
	bp = aE
	bq = P
aK:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(O == 2) != 0 {
		goto aL
	}
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		S = L
		T = d
		U = z
		V = 2
		goto a
	}
	n = br
	goto D
av:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 16
	ds = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(N)))
	du = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(N)+12))
	i = dt
	bi = dw
	bj = du
	az = dv
	goto aw
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aH
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	br = 0
	goto g
ax:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	O = dD
	goto ay
az:
	dF = m.G0
	bk = dF - 16
	m.G0 = bk
	bC = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(i)
	dG = *(*int32)(unsafe.Add(a, _consts[6]))
	aA = dG
	e = bk
	bl = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	bD = bC
	goto aA
aB:
	if bl == 0 {
		goto aO
	}
	aC = az
aP:
	m.StepsLeft = b - 1
	dI = Fn2802(m)
	a = m.M
	b = m.StepsLeft
	if dI != 0 {
		bp = i
		bq = aC
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	aD = aC
	goto aC
aO:
	bm = base.I32_wrap_i64(bD)
	aB = bm + bh
	if uint32(bm) <= uint32(aB) {
		P = aB
		goto aG
	}
	aC = aB
	goto aP
aD:
	m.StepsLeft = b - 1
	Fn2803(m, aA, 16783228, e)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		aF = i
		aG = aD
		aH = 0
		goto c
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	dN = Fn2944(m, P)
	a = m.M
	b = m.StepsLeft
	bo = 1
	dO = m.G1
	if dO == bo {
		aF = i
		aG = P
		aH = bo
		goto c
	}
	aE = dN
	goto aI
aJ:
	m.G0 = e + 16
	br = aE
	goto g
aL:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aF = bp
		aG = bq
		aH = 2
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 0
	if !(uint32(d) < 1073741824) {
		goto F
	}
	if d == 0 {
		goto h
	}
	bs = d << 2
	if bs == 0 {
		goto h
	}
	base.MemoryCopy(m, n+8, z, bs)
h:
	aI = s + 12
	d4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if d4 == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aI)))
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(aI))) = bu
	if bt == bu {
		goto i
	}
	bv = bt + 4
	d5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(bv))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, d5)
	a = m.M
	b = m.StepsLeft
i:
	m.G0 = s + 16
	m.StepsLeft = b
	return n
G:
	bw = 0
	d7 = m.G1
	if d7 == 2 {
		goto aQ
	}
	aJ = 4
	by = bw
aR:
	ee = m.G1
	if ee == 2 {
		goto aS
	}
	bz = bw
aT:
	el = m.G1
	if el == 0 {
		goto aU
	}
	aK = aJ
	aL = by
aV:
	eo = m.G1
	bA = 0
	if base.B2i32(eo == bA)|base.B2i32(bz == bA) != 0 {
		goto aW
	}
aX:
	eq = m.G1
	if eq == 0 {
		goto aY
	}
aZ:
	eA = m.G1
	if eA == 1 {
		S = n
		T = d
		U = z
		V = 3
		goto a
	}
	goto H
aQ:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bx)))
	ed = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	aJ = ec
	by = ed
	goto aR
a0:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aK
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aL
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 8
	goto aZ
aS:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bz = ek
	goto aT
aU:
	em = m.G0
	R = em - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = d
	en = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = en
	aL = R
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16929902, aL)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto a0
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3922(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, as, at, au, av, aw, i, ax, ay, az, aA, aB, aC, h, n, P int32
	var Q, R, E, aD, aE, aF, aG, aH, aI, aJ, j, aK, aL, S, T, aM int32
	var F, c, e, aN, U, G, aO, aP, aQ, aR, aS, V, aT, aU, o, W int32
	var aV, aW, aX, aY, aZ, a0, a1, X, a2, Y, Z, x, a3, H, aa, a4 int32
	var a5, ab, a6, y, a7, ac, ad, a8, a9, ae, ba, bb, bc, bd, be, bf int32
	var bg, bh, af, bi, bj, bk, ag, bl, p, bm, bn, ah, bo, z, f, bp int32
	var bq, ai, br, I, bs, J, bt, aj, bu, A, bv, bw, bx, ak, d, al int32
	var by, am, bz, bA, B, C, D, bB, an, bC, bD, ao, bE, ap, aq, ar int32
	var q, g, K, bF, bG, bH, L, N, O, bI, bJ, bK, bL, r, s, t int32
	var u, v, w, bM, bN, bO, bP, bQ, bR, k, bS, bT, bU int32
	_ = bJ
	l = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	h = l0
	n = l1
	P = l
	Q = l
	R = l
	E = l
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	j = l
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	F = P
	c = Q
	e = R
j:
	aN = m.G1
	U = 0
	if base.B2i32(aN == U)|base.B2i32(j == U) != 0 {
		goto k
	}
	p = F
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	z = n
	f = E
n:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	I = z
p:
	bs = m.G1
	if bs != 0 {
		goto q
	}
	J = base.B2i32(I == 0)
r:
	bt = m.G1
	if bt == 0 {
		goto s
	}
	A = J
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(j == 2) != 0 {
		goto u
	}
	ak = e
v:
	d = A
	al = ak
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	B = h
	C = p
	D = al
y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(j == 3) != 0 {
		goto z
	}
	ao = B
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	L = ao
	N = d
	O = C
C:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
G:
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	az = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = ax
	n = aC
	P = ay
	Q = az
	R = aA
	E = aB
	goto f
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = w
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = v
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 24
	m.StepsLeft = b
	return
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	j = aJ
	goto h
i:
	aL = m.G0
	S = aL - 16
	m.G0 = S
	T = n + 12
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	F = T
	c = S
	e = aM
	goto j
k:
	G = 0
	aO = m.G1
	if aO == 2 {
		goto H
	}
	o = n
	W = G
I:
	aV = m.G1
	if aV == 2 {
		goto J
	}
	X = G
K:
	a2 = m.G1
	if a2 == 0 {
		goto L
	}
	Z = G
	x = W
M:
	a3 = m.G1
	if a3 == 0 {
		goto N
	}
	y = o
O:
	a7 = m.G1
	ac = 0
	if base.B2i32(a7 == ac)|base.B2i32(X == ac) != 0 {
		goto P
	}
Q:
	a9 = m.G1
	if a9 == 0 {
		goto R
	}
	ae = y
S:
	ba = m.G1
	if ba == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bl = m.G1
	if bl == 1 {
		r = h
		s = n
		t = F
		u = e
		v = E
		w = 0
		goto a
	}
	p = ag
	goto l
H:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 8
	aS = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	aU = *(*int32)(unsafe.Add(a, uint32(V)+4))
	o = aT
	W = aU
	goto I
U:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = ad
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(af))) = y
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = x
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	ag = 0
	goto c
J:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	X = a1
	goto K
L:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	Z = base.B2i32(Y&131072 == 0)
	x = Y
	goto M
N:
	if Z != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if H == 0 {
		goto d
	}
	aa = H + 16
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if a4&32 != 0 {
		goto V
	}
	ab = aa
W:
	if ab != 0 {
		ae = o
		goto S
	}
d:
	a6 = *(*int32)(unsafe.Add(a, _consts[57]))
	y = a6
	goto O
V:
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a5
	goto W
P:
	ad = 0
	m.StepsLeft = b - 1
	Fn2345(m, y, 16821794, ad)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto U
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	bb = *(*int32)(unsafe.Add(a, uint32(ae+72)))
	ag = bb&7 | (int32(uint32(x)>>13)&32 | int32(uint32(x)>>12)&16)
	goto c
m:
	bn = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ah = 4
	bo = *(*int32)(unsafe.Add(a, uint32(bn+ah)))
	z = c + ah
	f = bo
	goto n
o:
	m.StepsLeft = b - 1
	bq = Fn5818(m, f, e, z)
	a = m.M
	b = m.StepsLeft
	ai = 1
	br = m.G1
	if br == ai {
		r = h
		s = z
		t = p
		u = e
		v = f
		w = ai
		goto a
	}
	I = bq
	goto p
q:
	J = I
	goto r
s:
	if J == 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	A = bu
	goto t
X:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 0 <= aj {
		d = aj
		al = e
		goto w
	}
	goto Y
u:
	m.StepsLeft = b - 1
	bw = Fn5821(m, f, e, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		r = h
		s = A
		t = p
		u = e
		v = f
		w = 2
		goto a
	}
	ak = bw
	goto v
x:
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(p)
	am = h + 12
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	B = bA
	C = c + 10
	D = am
	goto y
z:
	an = 1
	m.StepsLeft = b - 1
	bC = Fn5919(m, B, C, an)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == an {
		r = B
		s = d
		t = C
		u = D
		v = f
		w = 3
		goto a
	}
	ao = bC
	goto A
B:
	if uint32(d) < 128 {
		q = d
		g = 0
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	ap = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		goto Z
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(ap)
	aq = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(aq)
	ar = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		goto ab
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ar)
	q = 0
	g = 4
b:
	K = 1
	bF = (q<<(uint(K)%32) | K) << (uint(g) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-g+15))) = uint8(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	L = g + K
	N = bH
	O = c + (g ^ -1) + 16
	goto C
Z:
	q = ap
	g = 1
	goto b
aa:
	q = aq
	g = 2
	goto b
ab:
	q = ar
	g = 3
	goto b
D:
	m.StepsLeft = b - 1
	bJ = Fn5919(m, N, O, L)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		r = L
		s = N
		t = O
		u = D
		v = f
		w = 4
		goto a
	}
	goto E
F:
	m.G0 = c + 16
	goto G
}
func Fn3929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, c, i, L int32
	var N, O, P, at, au, av, aw, ax, ay, az, g, aA, aB, C, Q, aC int32
	var R, aD, aE, t, e, d, u, aF, S, aG, aH, D, aI, E, aJ, T int32
	var aK, v, aL, aM, U, aN, V, F, W, aO, X, aP, aQ, aR, w, f int32
	var j, aS, aT, aU, G, aV, H, aW, Y, aX, x, aY, aZ, a0, Z, I int32
	var aa, a1, ab, ac, a2, ad, a3, ae, s, y, z, A, a4, B, a5, a6 int32
	var a7, af, a8, a9, ba, ag, J, ah, bb, K, bc, bd, be, bf, k, l int32
	var n, o, p, bg, bh, bi, bj, bk, bl, q, bm, bn, bo int32
	_ = bd
	r = 0
	ai = m.G1
	if ai == 2 {
		goto b
	}
	c = l0
	i = l1
	L = r
	N = r
	O = r
	P = r
c:
	at = m.G1
	if at == 2 {
		goto d
	}
	g = r
e:
	aA = m.G1
	if aA == 0 {
		goto f
	}
	t = L
	e = N
	d = O
	u = P
g:
	aF = m.G1
	S = 0
	if base.B2i32(aF == S)|base.B2i32(g == S) != 0 {
		goto h
	}
	D = t
i:
	aI = m.G1
	if aI != 0 {
		goto j
	}
	E = base.B2i32(D == 0)
k:
	aJ = m.G1
	if aJ == 0 {
		goto l
	}
	v = E
m:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(g == 1) != 0 {
		goto n
	}
	V = e
o:
	F = v
	W = V
p:
	aO = m.G1
	if aO == 0 {
		goto q
	}
	w = i
	f = F
	j = W
r:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(g == 2) != 0 {
		goto s
	}
	G = w
t:
	aV = m.G1
	if aV != 0 {
		goto u
	}
	H = base.B2i32(G == 0)
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	x = H
x:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	Z = f
z:
	I = x
	aa = Z
A:
	a1 = m.G1
	if a1 == 0 {
		goto B
	}
	s = c
	y = I
	z = aa
	A = j
C:
	a4 = m.G1
	if a4 == 0 {
		goto D
	}
	B = z
E:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	af = s
G:
	a8 = m.G1
	if a8 == 0 {
		goto H
	}
	ag = af
I:
	J = ag
	ah = B
J:
	bb = m.G1
	if bb != 0 {
		goto K
	}
	K = d + 4
L:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
N:
	bf = m.G1
	if bf == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
b:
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
	i = as
	L = ao
	N = ap
	O = aq
	P = ar
	goto c
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = p
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = u
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	m.StepsLeft = b
	return
d:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 4
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	g = az
	goto e
f:
	aB = m.G0
	C = aB - 16
	m.G0 = C
	Q = 12
	aC = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	R = 4
	aD = *(*int32)(unsafe.Add(a, uint32(aC+R)))
	aE = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	t = C + R
	e = aD
	d = C
	u = aE
	goto g
h:
	m.StepsLeft = b - 1
	aG = Fn5818(m, e, u, t)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		k = c
		l = i
		n = t
		o = e
		p = 0
		goto a
	}
	D = aG
	goto i
j:
	E = D
	goto k
l:
	if E == 0 {
		goto Q
	}
R:
	aK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	v = aK
	goto m
Q:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 0 <= T {
		F = T
		W = e
		goto p
	}
	goto R
n:
	m.StepsLeft = b - 1
	aM = Fn5821(m, e, u, v)
	a = m.M
	b = m.StepsLeft
	U = 1
	aN = m.G1
	if aN == U {
		k = c
		l = i
		n = v
		o = e
		p = U
		goto a
	}
	V = aM
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	X = 12
	aP = *(*int32)(unsafe.Add(a, uint32(c+X)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = d + X
	f = aQ
	j = aR
	goto r
s:
	m.StepsLeft = b - 1
	aT = Fn5818(m, f, j, w)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		k = c
		l = w
		n = f
		o = j
		p = 2
		goto a
	}
	G = aT
	goto t
u:
	H = G
	goto v
w:
	if H == 0 {
		goto S
	}
T:
	aX = *(*int32)(unsafe.Add(a, uint32(f+12)))
	x = aX
	goto x
S:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 <= Y {
		I = Y
		aa = f
		goto A
	}
	goto T
y:
	m.StepsLeft = b - 1
	aZ = Fn5821(m, f, j, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = x
		n = f
		o = j
		p = 3
		goto a
	}
	Z = aZ
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	ab = 12
	ac = c + ab
	a2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = a3 & 3
	s = ad
	y = ac
	z = ae
	A = base.B2i32(ae == 0)
	goto C
D:
	if A != 0 {
		J = s
		ah = z
		goto J
	}
	B = 4 - z
	goto E
F:
	m.StepsLeft = b - 1
	a6 = Fn5919(m, s, 17892983, B)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = s
		l = y
		n = B
		o = A
		p = 4
		goto a
	}
	af = a6
	goto G
H:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ag = ba
	goto I
K:
	K = y
	goto L
M:
	m.StepsLeft = b - 1
	bd = Fn5919(m, J, K, 8)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		k = J
		l = K
		n = ah
		o = A
		p = 5
		goto a
	}
	goto N
O:
	m.G0 = d + 16
	goto P
}
func Fn3938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, j, aB, aC, aD, aE, aF, f, c, g, O int32
	var P, aG, aH, aI, aJ, aK, aL, aM, q, aN, Q, R, S, T, U, h int32
	var d, V, r, W, X, aO, k, v, aP, Y, aQ, Z, aa, ab, w, x int32
	var ac, ad, ae, af, ag, ah, y, ai, aR, aj, ak, al, i, z, am, s int32
	var t, l, aS, n, aT, an, aU, aV, o, aW, ao, ap, aX, aY, aq, A int32
	var u, aZ, a0, ar, a1, B, a2, as, at, au, av, a3, C, D, E, F int32
	var a4, a5, G, a6, a7, a8, H, I, J, K, L, N, a9, ba, bb, bc int32
	var bd, be, p, bf, bg, bh int32
	e = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	f = l0
	c = l1
	g = l2
	O = e
	P = e
e:
	aG = m.G1
	if aG == 2 {
		goto f
	}
	q = e
g:
	aN = m.G1
	if aN == 0 {
		goto h
	}
	h = O
	d = P
	V = e
	r = e
	W = e
	X = e
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	s = g
	t = h
	l = d
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	n = s
m:
	aT = m.G1
	an = 0
	if base.B2i32(aT == an)|base.B2i32(q == an) != 0 {
		goto n
	}
	o = t
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	A = c
	u = l
q:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	B = A
s:
	a2 = m.G1
	if a2 == 0 {
		goto t
	}
u:
	as = B
	at = n
	au = o
	av = u
v:
	a3 = m.G1
	if a3 == 0 {
		goto w
	}
	C = as
	D = at
	E = au
	F = av
b:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	G = f
y:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	a8 = m.G1
	if a8 == 0 {
		goto B
	}
	m.StepsLeft = b
	return
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 20
	aA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+16))
	f = aB
	c = aC
	g = aD
	O = aF
	P = aE
	goto e
a:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = N
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 20
	m.StepsLeft = b
	return
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	q = aM
	goto g
h:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	R = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = Q + S
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	h = R
	d = U
	V = U & 1
	r = Q
	W = S
	X = T
	goto i
j:
	if V == 0 {
		goto C
	}
	Y = r + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aQ) < uint32(Y) {
		C = c
		D = g
		E = h
		F = d
		goto b
	}
	i = int32(uint32(d) >> 1)
	z = Y
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	am = int32(uint32(i) >> 2)
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i << 20 & 3145728
	s = base.B2i32(uint32(i) < 52)
	t = i
	l = am
	goto k
D:
	Z = k - 1
	aa = 3
	ab = Z & aa
	if uint32(k-2) < uint32(aa) {
		goto E
	}
	w = 0
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = w + 4
	if x != Z&-4 {
		w = x
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(x+X-3)))
	ad = 16711935
	ae = base.I32_rotr(ac&ad, int32(8)) | base.I32_rotr(ac, int32(24))&ad
	if ab == 0 {
		i = ae
		z = v
		goto c
	}
	af = ae
	ag = w + 5
G:
	ah = af
	y = W + (ag + r)
	ai = ab
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aj = aR | ah<<8
	ak = 1
	al = ai - ak
	if al != 0 {
		ah = aj
		y = y + ak
		ai = al
		goto H
	}
	i = aj
	z = v
	goto c
C:
	if d != 0 {
		goto I
	}
	k = 9
J:
	v = r + k
	aP = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(v) <= uint32(aP) {
		goto D
	}
	C = c
	D = g
	E = h
	F = d
	goto b
I:
	k = base.I32_ctz(d) + 1
	goto J
E:
	af = int32(uint32(d) >> (uint(k) % 32))
	ag = 1
	goto G
l:
	if s != 0 {
		as = c
		at = s
		au = t
		av = l
		goto v
	}
	n = l - 12
	goto m
n:
	m.StepsLeft = b - 1
	aU = Fn3788(m, c, n)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		H = f
		I = c
		J = n
		K = t
		L = l
		N = 0
		goto a
	}
	o = aU
	goto o
p:
	ao = o + 16
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	aX = base.B2i32(ap&32 == 0)
	if ap&32 == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = aY
L:
	A = aX
	u = aq
	goto q
K:
	aq = ao
	goto L
r:
	m.StepsLeft = b - 1
	a0 = Fn1920(m, u)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a1 = m.G1
	if a1 == ar {
		H = f
		I = A
		J = n
		K = o
		L = u
		N = ar
		goto a
	}
	B = a0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	goto u
w:
	m.StepsLeft = b
	return
x:
	a5 = *(*int32)(unsafe.Add(a, _consts[53]))
	G = a5
	goto y
z:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16870244, 0)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		H = G
		I = C
		J = D
		K = E
		L = F
		N = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3946(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ax, ay, az, aA, aB, d, aC, aD, aE, aF, aG, aH, aI, k, W int32
	var y, z, X, A, B, aJ, aK, aL, aM, aN, aO, aP, p, aQ, aR, l int32
	var g, q, r, aS, Y, aT, aU, Z, aa, ab, ac, ad, c, h, s, e int32
	var n, t, aV, i, C, aW, ae, aX, af, ag, ah, D, E, ai, aj, ak int32
	var al, am, F, an, ao, aY, ap, aq, ar, G, H, as, at, au, aZ, a0 int32
	var I, a1, u, v, w, x, a2, a3, av, a4, o, a5, a6, aw, J, K int32
	var L, N, a7, a8, O, a9, ba, bb, P, Q, R, S, T, U, V, bc int32
	var bd, be, bf, bg, bh, f, bi, bj, bk int32
	j = 0
	ax = m.G1
	if ax == 2 {
		goto e
	}
	k = l0
	W = l1
	y = l2
	z = j
	X = j
	A = j
	B = j
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	p = j
h:
	aQ = m.G1
	if aQ == 0 {
		goto i
	}
	g = W
	q = y
	r = X
j:
	aS = m.G1
	Y = 0
	if base.B2i32(aS == Y)|base.B2i32(p == Y) != 0 {
		goto k
	}
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	c = k
	h = q
	s = z
	e = r
	n = A
	t = B
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	u = c
	v = h
	w = s
	x = e
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(p == 1) != 0 {
		goto q
	}
	o = u
r:
	a5 = m.G1
	if a5 == 0 {
		goto s
	}
	J = o
	K = v
	L = w
	N = x
b:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	O = J
u:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
w:
	bb = m.G1
	if bb == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 28
	aB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = aC
	W = aI
	y = aD
	z = aE
	X = aF
	A = aG
	B = aH
	goto f
a:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = V
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = U
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	m.StepsLeft = b
	return 0
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	p = aP
	goto h
i:
	aR = m.G0
	l = aR - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	g = l
	q = l + 4
	r = l + 12
	goto j
k:
	m.StepsLeft = b - 1
	Fn3938(m, q, k, r)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		P = k
		Q = q
		R = z
		S = r
		T = A
		U = B
		V = 0
		goto a
	}
	goto l
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k - -64)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = Z + ab
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	c = ad
	h = aa
	s = ad & 1
	e = Z
	n = ab
	t = ac
	goto n
o:
	if s == 0 {
		goto y
	}
	ae = e + 1
	aX = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(aX) < uint32(ae) {
		J = c
		K = h
		L = s
		N = e
		goto b
	}
	G = int32(uint32(c) >> 1)
	H = ae
c:
	as = *(*int32)(unsafe.Add(a, uint32(g)+4))
	at = 0
	if as < at {
		I = at
		goto d
	}
	au = as & 16777215
	aZ = *(*int32)(unsafe.Add(a, _consts[8]))
	if aZ <= au {
		I = 0
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(au<<4)+uint32(_consts[9])))
	I = a0
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	u = n + H
	v = G
	w = a1
	x = I
	goto p
z:
	af = i - 1
	ag = 3
	ah = af & ag
	if uint32(i-2) < uint32(ag) {
		goto A
	}
	D = 0
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = D + 4
	if af&-4 != E {
		D = E
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(E+t-3)))
	aj = 16711935
	ak = base.I32_rotr(ai&aj, int32(8)) | base.I32_rotr(ai, int32(24))&aj
	if ah == 0 {
		G = ak
		H = C
		goto c
	}
	al = ak
	am = D + 5
C:
	F = n + (am + e)
	an = al
	ao = ah
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	ap = aY | an<<8
	aq = 1
	ar = ao - aq
	if ar != 0 {
		F = F + aq
		an = ap
		ao = ar
		goto D
	}
	G = ap
	H = C
	goto c
y:
	if c != 0 {
		goto E
	}
	i = 9
F:
	C = e + i
	aW = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if uint32(C) <= uint32(aW) {
		goto z
	}
	J = c
	K = h
	L = i
	N = e
	goto b
E:
	i = base.I32_ctz(c) + 1
	goto F
A:
	al = int32(uint32(c) >> (uint(i) % 32))
	am = 1
	goto C
q:
	m.StepsLeft = b - 1
	a3 = Fn6291(m, u, v, x, w)
	a = m.M
	b = m.StepsLeft
	av = 1
	a4 = m.G1
	if a4 == av {
		P = u
		Q = v
		R = w
		S = x
		T = n
		U = t
		V = av
		goto a
	}
	o = a3
	goto r
s:
	if o&1 != 0 {
		goto G
	}
	m.StepsLeft = b - 1
	a6 = Fn6298(m, o)
	a = m.M
	b = m.StepsLeft
	aw = a6
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return aw
G:
	aw = o<<8 | 14
	goto H
t:
	a8 = *(*int32)(unsafe.Add(a, _consts[53]))
	O = a8
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, O, 16870244, 0)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		P = O
		Q = K
		R = L
		S = N
		T = n
		U = t
		V = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4151(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aL, aM, aN, aO, aP, g, aQ, aR, aS, aT, aU, aV, aW, c, ae int32
	var P, af, Q, R, A, aX, aY, aZ, a0, a1, a2, a3, h, a4, a5, ag int32
	var e, x, a6, ah, B, a7, a8, a9, ba, bb, C, bc, bd, be, bf, D int32
	var ai, aj, ak, bg, bh, bi, bj, bk, bl, bm, S, bn, bo, T, E, F int32
	var U, bp, al, bq, br, G, bs, bt, am, an, bu, bv, ao, bw, ap, aq int32
	var bx, ar, as, by, bz, bA, bB, bC, bD, H, bE, bF, bG, at, bH, d int32
	var bI, bJ, au, V, av, aw, bK, bL, ax, i, j, W, bM, ay, bN, bO int32
	var bP, bQ, bR, az, bS, bT, I, aA, bU, X, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aB, b3, b4, Y, b5, aC, b6, b7, Z, b8, b9, ca, cb, cc int32
	var cd, aD, ce, cf, cg, aE, aF, ch, k, ci, cj, n, ck, cl, cm, cn int32
	var co, cp, y, cq, cr, aG, aa, cs, aH, ab, ct, z, cu, cv, J, K int32
	var cw, cx, cy, aI, o, L, cz, cA, N, cB, cC, cD, aJ, O, aK, cE int32
	var cF, ac, ad, cG, cH, cI, p, q, r, s, t, u, v, w, cJ, cK int32
	var cL, cM, cN, cO, l, cP, cQ, cR int32
	f = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	c = l0
	ae = f
	P = f
	af = f
	Q = f
	R = f
	A = f
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	h = f
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	e = ae
	x = af
m:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(h == ah) != 0 {
		goto n
	}
	d = P
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	i = x
	j = Q
	W = R
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	k = W
s:
	ci = m.G1
	if ci == 0 {
		goto t
	}
	n = A
u:
	ck = m.G1
	if ck == 0 {
		goto v
	}
w:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	y = i
y:
	cq = m.G1
	if cq == 0 {
		goto z
	}
	z = y
b:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	J = c
	K = e
B:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
D:
	cy = m.G1
	if cy == 0 {
		goto E
	}
	aI = J
	o = K
	L = z
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	N = aI
H:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 4) != 0 {
		goto I
	}
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	aJ = N
	O = o
	aK = L
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	ac = aJ
	ad = O
N:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
P:
	cI = m.G1
	if cI == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 28
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	c = aQ
	ae = aR
	P = aW
	af = aS
	Q = aT
	R = aU
	A = aV
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = w
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 28
	m.StepsLeft = b
	return 0
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	h = a3
	goto k
l:
	a5 = m.G0
	ag = a5 - 48
	m.G0 = ag
	e = ag
	x = 16861399
	goto m
n:
	B = 0
	a7 = m.G1
	if a7 == 2 {
		goto R
	}
	D = c
	ai = B
	aj = B
	ak = B
S:
	bg = m.G1
	if bg == 2 {
		goto T
	}
	S = B
U:
	bn = m.G1
	if bn == 0 {
		goto V
	}
	E = ai
	F = aj
	U = ak
W:
	bp = m.G1
	al = 0
	if base.B2i32(bp == al)|base.B2i32(S == al) != 0 {
		goto X
	}
	G = D
Y:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto Z
	}
	am = base.B2i32(G == 2)
aa:
	if am != 0 {
		goto ab
	}
	an = 1
ac:
	if an != 0 {
		goto ad
	}
	aq = E
ae:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		p = c
		q = e
		r = P
		s = x
		t = Q
		u = R
		v = A
		w = 0
		goto a
	}
	d = at
	goto o
R:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 16
	bb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	bd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	be = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bc
	ai = bf
	aj = bd
	ak = be
	goto S
d:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = as
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ar
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = E
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 16
	at = 0
	goto c
T:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	S = bm
	goto U
V:
	bo = m.G0
	T = bo - 16
	m.G0 = T
	E = 2
	F = T + 15
	U = T
	goto W
X:
	m.StepsLeft = b - 1
	bq = Fn6783(m, D, F, 3956)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		ar = D
		as = 0
		goto d
	}
	G = bq
	goto Y
Z:
	am = F
	goto aa
ab:
	an = bs
	goto ac
ad:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
	ap = E
ah:
	aq = ap
	goto ae
ag:
	m.StepsLeft = b - 1
	bv = Fn5914(m, G)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bw = m.G1
	if bw == ao {
		ar = G
		as = ao
		goto d
	}
	ap = bv
	goto ah
af:
	m.G0 = U + 16
	at = aq
	goto c
p:
	if c == 0 {
		V = x
		goto e
	}
	if c&3 != 0 {
		V = x
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bJ&31 == 2 {
		goto ai
	}
	au = 16861399
aj:
	V = au
e:
	av = d + 16
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bK = base.B2i32(aw&32 == 0)
	if aw&32 == 0 {
		goto ak
	}
	bL = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = bL
al:
	i = V
	j = ax
	W = bK
	goto q
ai:
	au = 16799624
	goto aj
ak:
	ax = av
	goto al
r:
	ay = 0
	bN = m.G1
	if bN == 2 {
		goto am
	}
	I = d
	aA = ay
an:
	bU = m.G1
	if bU != 0 {
		goto ao
	}
	X = 0
ap:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto aq
	}
	aB = ay
ar:
	if base.B2i32(bV == 0)|base.B2i32(aB == 0) != 0 {
		goto as
	}
	Y = I
at:
	b5 = m.G1
	if b5 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = 1
	ch = m.G1
	if ch == aF {
		p = c
		q = e
		r = d
		s = i
		t = j
		u = W
		v = A
		w = aF
		goto a
	}
	k = aE
	goto s
av:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = I
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = X
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	aE = 0
	goto f
am:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	bT = *(*int32)(unsafe.Add(a, uint32(az)+4))
	I = bS
	aA = bT
	goto an
ao:
	X = aA
	goto ap
aq:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aB = b2
	goto ar
as:
	m.StepsLeft = b - 1
	b3 = Fn1919(m, I)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto av
	}
	Y = b3
	goto at
au:
	if Y < 0 {
		Z = X
		goto g
	}
	aC = Y & 16777215
	b6 = *(*int32)(unsafe.Add(a, _consts[8]))
	if b6 <= aC {
		Z = 0
		goto g
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aC<<4)+uint32(_consts[9])))
	Z = b7
g:
	aE = Z
	goto f
t:
	cj = *(*int32)(unsafe.Add(a, uint32(k+12)))
	n = base.B2i32(cj != 1)
	goto u
v:
	if n != 0 {
		z = i
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	if cl&1 != 0 {
		z = i
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if cm == 35 {
		aI = c
		o = e
		L = i
		goto F
	}
	goto w
x:
	m.StepsLeft = b - 1
	co = Fn6788(m, d)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = c
		q = e
		r = d
		s = i
		t = j
		u = k
		v = n
		w = 2
		goto a
	}
	y = co
	goto y
z:
	if c == 0 {
		goto aw
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if cr&8220 != 0 {
		goto ax
	}
	aH = c
ay:
	ab = aH
az:
	ct = base.B2i32(ab != y)
	if ab != y {
		aJ = ct
		O = e
		aK = y
		goto L
	}
	m.G0 = e + 48
	m.StepsLeft = b
	return d
aw:
	ab = 0
	goto az
ax:
	aG = c
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if cs&8220 != 0 {
		aG = aa
		goto aA
	}
	aH = aa
	goto ay
A:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = d
	cv = *(*int32)(unsafe.Add(a, _consts[57]))
	J = cv
	K = e + 32
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16960670, K)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		p = J
		q = K
		r = d
		s = z
		t = j
		u = k
		v = n
		w = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = d
	cA = *(*int32)(unsafe.Add(a, _consts[57]))
	N = cA
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, N, 16960555, o)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		p = N
		q = o
		r = d
		s = L
		t = j
		u = k
		v = n
		w = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = d
	cF = *(*int32)(unsafe.Add(a, _consts[57]))
	ac = cF
	ad = O + 16
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16824272, ad)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		p = ac
		q = ad
		r = d
		s = aK
		t = j
		u = k
		v = n
		w = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4247(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aT, aU, aV, aW, aX, h, aY, aZ, a0, o, c, af, a1, a2, a3 int32
	var a4, a5, a6, a7, i, a8, a9, ag, P, d, ba, ah, ai, bb, bc, aj int32
	var z, p, bd, ak, be, bf, bg, bh, A, bi, Q, bj, bk, R, bl, S int32
	var B, bm, bn, bo, bp, bq, br, al, bs, C, bt, bu, bv, bw, bx, by int32
	var bz, T, bA, am, bB, bC, bD, an, ao, bE, ap, bF, bG, bH, aq, bI int32
	var bJ, bK, bL, bM, bN, ar, bO, bP, bQ, bR, U, V, bS, as, bT, D int32
	var E, bU, W, bV, bW, bX, bY, bZ, j, b0, b1, b2, b3, b4, b5, X int32
	var F, G, H, at, au, b6, b7, b8, b9, ca, cb, cc, Y, cd, ce, Z int32
	var av, cf, cg, ch, I, J, aa, ci, aw, ax, cj, ck, f, cl, cm, ay int32
	var K, L, ab, cn, az, aA, aB, co, aC, aD, aE, aF, cp, aG, cq, cr int32
	var aH, aI, aJ, aK, cs, ct, cu, cv, cw, cx, k, cy, cz, cA, aL, cB int32
	var e, cC, cD, cE, cF, q, cG, r, s, t, cH, cI, cJ, cK, cL, cM int32
	var l, cN, cO, cP int32
	var ac, cQ, cR, cS, u, aM, v, cT, w, cU, cV, ad, cW, n, aN, aO float64
	var aP, aQ, aR, aS, g, ae, N, x, y float64
	O = 0
	ac = float64(0)
	aT = m.G1
	if aT == 2 {
		goto k
	}
	o = l0
	c = l1
	af = O
	u = ac
	aM = ac
	v = ac
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	i = O
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	P = O
	d = af
	w = aM
p:
	ba = m.G1
	if ba == 0 {
		goto q
	}
	ai = P
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	z = o
	p = c
t:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(i == ak) != 0 {
		goto u
	}
v:
	bf = m.G1
	if bf == 0 {
		goto w
	}
	A = z
x:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	R = p
z:
	bl = m.G1
	if bl == 0 {
		q = R
		goto b
	}
	S = A
	B = R
A:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	aS = u
C:
	U = S
	V = B
	g = aS
d:
	bS = m.G1
	if bS == 0 {
		goto D
	}
	D = U
	E = V
	N = v
E:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	e = E
G:
	cC = m.G1
	if cC == 0 {
		goto H
	}
I:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	q = e
b:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 36
	aX = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cQ = *(*float64)(unsafe.Add(a, uint32(h)+12))
	cR = *(*float64)(unsafe.Add(a, uint32(h)+20))
	cS = *(*float64)(unsafe.Add(a, uint32(h)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o = aY
	c = a0
	af = aZ
	u = cQ
	aM = cR
	v = cS
	goto l
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = t
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l)+12)) = x
	*(*float64)(unsafe.Add(a, uint32(l)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(l)+28)) = y
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 36
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto n
o:
	a9 = m.G0
	ag = a9 - 16
	m.G0 = ag
	cT = *(*float64)(unsafe.Add(a, uint32(o+12)))
	P = base.B2i32(c&1 == 0)
	d = ag
	w = cT
	goto p
q:
	if P != 0 {
		ai = base.B2i32(c == 0)
		goto r
	}
	ah = c >> 1
	U = ah
	V = c
	g = base.F64_convert_i32_s(ah)
	goto d
s:
	if ai != 0 {
		goto e
	}
	if c&2 != 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bc&31 - 4 {
	case 0:
		goto M
	default:
	case 6:
		S = o
		B = c
		goto A
	}
e:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	z = d + 12
	p = d + 8
	goto t
M:
	aj = c + 12
	cU = *(*float64)(unsafe.Add(a, uint32(aj)))
	U = aj
	V = c
	g = cU
	goto d
u:
	m.StepsLeft = b - 1
	Fn4236(m, z, p)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		r = z
		s = p
		x = u
		y = v
		t = 0
		goto a
	}
	goto v
w:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = bh
	goto x
y:
	Q = 1
	m.StepsLeft = b - 1
	bj = Fn6978(m, A, 47, Q, d)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == Q {
		r = A
		s = p
		x = u
		y = v
		t = Q
		goto a
	}
	R = bj
	goto z
B:
	bn = m.G1
	if bn == 2 {
		goto N
	}
	C = B
	ad = float64(0)
O:
	bt = m.G1
	if bt == 2 {
		goto P
	}
	T = 0
Q:
	bA = m.G1
	am = 0
	if base.B2i32(bA == am)|base.B2i32(T == am) != 0 {
		goto R
	}
	n = ad
S:
	bC = m.G1
	bD = m.G1
	if bD != 0 {
		goto T
	}
	an = base.F64_ne(base.F64_abs(n), math.Float64frombits(uint64(0x7ff0000000000000)))
U:
	if an != 0 {
		goto V
	}
	ao = 1
W:
	if ao != 0 {
		goto X
	}
	aP = n
Y:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bR = m.G1
	if bR == 1 {
		r = S
		s = B
		x = u
		y = v
		t = 2
		goto a
	}
	aS = aR
	goto C
N:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 12
	br = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(al)))
	cV = *(*float64)(unsafe.Add(a, uint32(al)+4))
	C = bs
	ad = cV
	goto O
g:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aq
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*float64)(unsafe.Add(a, uint32(ar)+4)) = aQ
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	aR = float64(0)
	goto f
P:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	T = bz
	goto Q
R:
	m.StepsLeft = b - 1
	cW = Fn1651(m, C)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aQ = ad
		aq = 0
		goto g
	}
	n = cW
	goto S
T:
	an = C
	goto U
V:
	ao = bC
	goto W
X:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(T == 1) != 0 {
		goto aa
	}
ab:
	bG = m.G1
	if bG != 0 {
		goto ac
	}
	if base.F64_lt(n, float64(0)) != 0 {
		goto ad
	}
	aN = math.Float64frombits(uint64(0x7ff0000000000000))
ae:
	aO = aN
af:
	aP = aO
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn2358(m, 16864882, 0)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bF = m.G1
	if bF == ap {
		aQ = n
		aq = ap
		goto g
	}
	goto ab
ac:
	aO = n
	goto af
ad:
	aN = math.Float64frombits(uint64(0xfff0000000000000))
	goto ae
Z:
	aR = aP
	goto f
D:
	if base.F64_ne(g, float64(0)) != 0 {
		ae = base.F64_div(w, g)
		goto h
	}
	if base.F64_eq(w, float64(0)) != 0 {
		ae = math.Float64frombits(uint64(0x7ff8000000000000))
		goto h
	}
	ae = base.F64_mul(base.F64_mul(w, base.F64_copysign(float64(1), g)), math.Float64frombits(uint64(0x7ff0000000000000)))
h:
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = as
	bT = *(*int32)(unsafe.Add(a, _consts[19]))
	D = as
	E = bT
	N = ae
	goto E
F:
	W = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	X = D
	F = E
	G = 4
	H = 20
	at = W
	au = W
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	Y = W
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
	I = X
	J = at
	aa = au
al:
	ci = m.G1
	aw = 0
	if base.B2i32(ci == aw)|base.B2i32(Y == aw) != 0 {
		goto am
	}
	f = I
an:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto ao
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if f&3 != 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if K&31 != 26 {
		goto c
	}
	if K&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K & -131078
	aA = K
	aB = ay
ap:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	aC = aA
	aD = aB
	aE = base.B2i32(co&64 == 0)
aq:
	if aE != 0 {
		goto ar
	}
	aF = 1
as:
	if aF != 0 {
		goto at
	}
au:
	cr = m.G1
	if cr == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cB = m.G1
	if cB == 1 {
		r = D
		s = E
		x = g
		y = N
		t = 3
		goto a
	}
	e = aL
	goto G
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	X = b0
	F = b5
	G = b1
	H = b2
	at = b3
	au = b4
	goto ah
j:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aK
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aJ
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aa
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aL = 0
	goto i
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	Y = cc
	goto aj
ak:
	ce = m.G0
	Z = ce - 16
	m.G0 = Z
	av = 12
	cf = *(*int32)(unsafe.Add(a, uint32(X+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+av)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	I = ch
	J = Z
	aa = Z + av
	goto al
am:
	ax = 1
	m.StepsLeft = b - 1
	cj = Fn2812(m, I, F, G, ax, H, aa)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == ax {
		aH = I
		aI = G
		aJ = H
		aK = 0
		goto j
	}
	f = cj
	goto an
ao:
	aC = G
	aD = H
	aE = F
	goto aq
c:
	L = int32(uint32(ay-12) >> 2)
	ab = 127
	cn = base.B2i32(uint32(L) < uint32(ab))
	if uint32(L) < uint32(ab) {
		goto aw
	}
	az = ab
ax:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = az<<19 | 1610612736
	aA = cn
	aB = L
	goto ap
aw:
	az = L
	goto ax
ar:
	aF = cl
	goto as
at:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(Y == 1) != 0 {
		goto ay
	}
az:
	goto au
ay:
	m.StepsLeft = b - 1
	Fn2813(m, f)
	a = m.M
	b = m.StepsLeft
	aG = 1
	cq = m.G1
	if cq == aG {
		aH = f
		aI = aC
		aJ = aD
		aK = aG
		goto j
	}
	goto az
av:
	m.G0 = J + 16
	aL = f
	goto i
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = N
	if e == 0 {
		q = e
		goto b
	}
	if e&3 != 0 {
		q = e
		goto b
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cD&8 != 0 {
		q = e
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = D
		s = e
		x = g
		y = N
		t = 4
		goto a
	}
	goto K
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return q
}
func Fn4308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, W, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, X, Y, v, aW, Z, aX int32
	var f, aY, aZ, aa, a0, a1, J, a2, ab, w, a3, ac, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, K, ad, bc, bd, be, bf, bg, bh, bi, x int32
	var bj, bk, ae, L, p, bl, af, ag, ah, ai, aj, ak, N, bm, al, bn int32
	var bo, y, bp, bq, am, br, z, bs, bt, bu, q, bv, an, ao, g, bw int32
	var O, P, bx, by, bz, bA, bB, bC, r, bD, bE, bF, ap, aq, bG, Q int32
	var bH, ar, h, s, bI, bJ, bK, R, bL, i, as, bM, j, S, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, A, T, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, au, av, b5, b6, aw, b7, b8, b9, ca, cb, cc, cd, ax int32
	var ce, cf, cg, ay, ch, az, B, ci, C, D, E, F, cj, ck, cl, cm int32
	var cn, co, G, cp, cq, cr int32
	var aA, cs, ct, aB, aC, U, e, cu, aD, cv, V, H float64
	I = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = I
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = J
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	i = R
	as = s
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	j = as
	S = k
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	B = az
d:
	ci = m.G1
	if ci == 0 {
		goto K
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
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	W = aK
	k = aL
	goto i
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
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
	l = aT
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if d>>(uint(X)%32) < c>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn1653(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = a0
	goto u
v:
	if J == -1 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	K = d
	ad = ac
	aB = aA
	aC = aA
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = ac
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = K
	p = ad
	e = aB
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	V = e
	H = aC
W:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bG = m.G1
	if bG == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	K = bb
	ad = ba
	aB = cs
	aC = ct
	goto Q
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	ap = 0
	goto f
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	x = bi
	goto S
T:
	bk = m.G0
	ae = bk - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	p = ae
	e = U
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn8148(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cv
	H = cu
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aD = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aD) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bn = Fn1649(m, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		O = N
		P = 0
		goto e
	}
	y = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn1619(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		O = y
		P = am
		goto e
	}
	z = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	bt = Fn1653(m, o, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		O = z
		P = 2
		goto e
	}
	q = bt
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q == 3 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bJ = Fn4239(m, h, d, 62)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bJ
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	A = i
	T = d
au:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bX == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	aw = A
ay:
	b7 = m.G1
	if b7 == 0 {
		ay = aw
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	az = ay
	goto J
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bV
	T = bW
	goto au
az:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = av
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ay = 0
	goto g
av:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = b4
	goto aw
ax:
	av = 0
	m.StepsLeft = b - 1
	b5 = Fn1656(m, A, T, av)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto az
	}
	aw = b5
	goto ay
K:
	m.StepsLeft = b
	return B
}
func Fn4309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, aE, aF, aG, aH, aI, t, aJ, aK, aL, aM, c, d, W, k, aN int32
	var aO, aP, aQ, aR, aS, aT, l, aU, u, aV, X, Y, v, aW, Z, aX int32
	var f, aY, aZ, aa, a0, a1, J, a2, ab, w, a3, ac, a4, a5, a6, a7 int32
	var a8, n, a9, ba, bb, o, K, ad, bc, bd, be, bf, bg, bh, bi, x int32
	var bj, bk, ae, L, p, bl, af, ag, ah, ai, aj, ak, N, bm, al, bn int32
	var bo, y, bp, bq, am, br, z, bs, bt, bu, q, bv, an, ao, g, bw int32
	var O, P, bx, by, bz, bA, bB, bC, r, bD, bE, bF, ap, aq, bG, Q int32
	var bH, ar, h, s, bI, bJ, bK, R, bL, i, as, bM, j, S, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, at, bV, bW, A, T, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, au, av, b5, b6, aw, b7, b8, b9, ca, cb, cc, cd, ax int32
	var ce, cf, cg, ay, ch, az, B, ci, C, D, E, F, cj, ck, cl, cm int32
	var cn, co, G, cp, cq, cr int32
	var aA, cs, ct, aB, aC, U, e, cu, aD, cv, V, H float64
	I = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	c = l0
	d = l1
	W = I
	k = I
i:
	aN = m.G1
	if aN == 2 {
		goto j
	}
	l = I
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = u
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	f = v
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	J = c
u:
	a2 = m.G1
	if a2 == 0 {
		goto v
	}
	w = J
w:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	Q = w
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	h = Q
	s = f
c:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	i = R
	as = s
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	j = as
	S = k
F:
	bN = m.G1
	if bN == 0 {
		goto G
	}
H:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	az = j
J:
	B = az
d:
	ci = m.G1
	if ci == 0 {
		goto K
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
	t = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aJ
	d = aM
	W = aK
	k = aL
	goto i
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = F
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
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
	l = aT
	goto k
l:
	u = W
	goto m
n:
	if u != 0 {
		i = c
		as = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if d>>(uint(X)%32) <= c>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aX&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a0 = Fn1653(m, d, c)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		C = c
		D = f
		E = k
		F = 0
		goto b
	}
	J = a0
	goto u
v:
	if J != 3 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aA = float64(0)
	a4 = m.G1
	if a4 == 2 {
		goto P
	}
	o = w
	K = d
	ad = ac
	aB = aA
	aC = aA
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	x = ac
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	L = K
	p = ad
	e = aB
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
	N = L
	V = e
	H = aC
W:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = N
Y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bv = m.G1
	if bv == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bw = m.G1
	if bw == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bG = m.G1
	if bG == aq {
		C = w
		D = f
		E = k
		F = aq
		goto b
	}
	Q = ap
	goto y
P:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	cs = *(*float64)(unsafe.Add(a, uint32(n)+8))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = a9
	K = bb
	ad = ba
	aB = cs
	aC = ct
	goto Q
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = P
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = O
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	ap = 0
	goto f
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	x = bi
	goto S
T:
	bk = m.G0
	ae = bk - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(K+12)))
	L = base.F64_eq(U, U)
	p = ae
	e = U
	goto U
V:
	if L == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cu = Fn8148(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cv = *(*float64)(unsafe.Add(a, uint32(p)+8))
	N = ah
	V = cv
	H = cu
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aD = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aD, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aD) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bn = Fn1649(m, V)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		O = N
		P = 0
		goto e
	}
	y = bn
	goto Y
Z:
	m.StepsLeft = b - 1
	bq = Fn1619(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	br = m.G1
	if br == am {
		O = y
		P = am
		goto e
	}
	z = bq
	goto aa
ab:
	m.StepsLeft = b - 1
	bt = Fn1653(m, o, z)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		O = z
		P = 2
		goto e
	}
	q = bt
	goto ac
ad:
	if base.F64_eq(H, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(H, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	if Q&-3 == 1 {
		goto ar
	}
	ar = 0
as:
	m.StepsLeft = b
	return ar
ar:
	ar = 6
	goto as
A:
	m.StepsLeft = b - 1
	bJ = Fn4239(m, h, d, 139)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		C = h
		D = s
		E = k
		F = 2
		goto b
	}
	R = bJ
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		B = j
		goto d
	}
	if i&2 != 0 {
		B = j
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if bO&31 != 10 {
		B = j
		goto d
	}
	goto H
I:
	bQ = m.G1
	if bQ == 2 {
		goto at
	}
	A = i
	T = d
au:
	bX = m.G1
	bY = m.G1
	if bY == 2 {
		goto av
	}
	au = 0
aw:
	if base.B2i32(bX == 0)|base.B2i32(au == 0) != 0 {
		goto ax
	}
	aw = A
ay:
	b7 = m.G1
	if b7 == 0 {
		ay = aw
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ch = m.G1
	if ch == 1 {
		C = i
		D = j
		E = S
		F = 3
		goto b
	}
	az = ay
	goto J
at:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(at)))
	bW = *(*int32)(unsafe.Add(a, uint32(at)+4))
	A = bV
	T = bW
	goto au
az:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = A
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = T
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 8
	ay = 0
	goto g
av:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	au = b4
	goto aw
ax:
	av = 1
	m.StepsLeft = b - 1
	b5 = Fn1656(m, A, T, av)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == av {
		goto az
	}
	aw = b5
	goto ay
K:
	m.StepsLeft = b
	return B
}
func Fn4354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aF, aG, aH, aI, aJ, t, aK, aL, aM, aN, c, d, W, k, aO int32
	var aP, aQ, aR, aS, aT, aU, l, aV, u, aW, X, Y, v, aX, Z, aY int32
	var f, aZ, a0, aa, a1, a2, K, a3, ab, w, a4, ac, a5, a6, a7, a8 int32
	var a9, n, ba, bb, bc, o, L, ad, bd, be, bf, bg, bh, bi, bj, x int32
	var bk, bl, ae, N, p, bm, af, ag, ah, ai, aj, ak, O, bn, al, bo int32
	var bp, y, bq, br, am, bs, z, bt, bu, bv, q, bw, an, ao, g, bx int32
	var P, Q, by, bz, bA, bB, bC, bD, r, bE, bF, bG, ap, aq, bH, A int32
	var bI, ar, as, at, h, s, bJ, bK, bL, R, bM, i, au, bN, j, S int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, av, bW, bX, B, T, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, aw, b6, b7, ax, b8, b9, ca, cb, cc, cd, ce int32
	var ay, cf, cg, ch, az, ci, aA, C, cj, D, E, F, G, ck, cl, cm int32
	var cn, co, cp, H, cq, cr, cs int32
	var aB, ct, cu, aC, aD, U, e, cv, aE, cw, V, I float64
	J = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	c = l0
	d = l1
	W = J
	k = J
i:
	aO = m.G1
	if aO == 2 {
		goto j
	}
	l = J
k:
	aV = m.G1
	if aV != 0 {
		goto l
	}
	u = base.B2i32(c&1 == 0)
m:
	aW = m.G1
	if aW == 0 {
		goto n
	}
	v = u
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	f = v
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
s:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(l == aa) != 0 {
		goto t
	}
	K = c
u:
	a3 = m.G1
	if a3 == 0 {
		goto v
	}
	w = K
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	A = w
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	h = A
	s = f
c:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto A
	}
	R = h
B:
	bM = m.G1
	if bM == 0 {
		goto C
	}
	i = R
	au = s
D:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	j = au
	S = k
F:
	bO = m.G1
	if bO == 0 {
		goto G
	}
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 3) != 0 {
		goto I
	}
	aA = j
J:
	C = aA
d:
	cj = m.G1
	if cj == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = aK
	d = aN
	W = aL
	k = aM
	goto i
b:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = G
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 16
	m.StepsLeft = b
	return 0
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
	u = W
	goto m
n:
	if u != 0 {
		i = c
		au = u
		goto D
	}
	if d&1 == 0 {
		v = base.B2i32(d == 0)
		goto o
	}
	X = 1
	if c>>(uint(X)%32) <= d>>(uint(X)%32) {
		goto L
	}
	Y = 0
M:
	m.StepsLeft = b
	return Y
L:
	Y = 6
	goto M
p:
	if v != 0 {
		h = c
		s = v
		goto c
	}
	Z = d & 2
	if Z != 0 {
		h = c
		s = Z
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	f = aY&31 - 4
	goto q
r:
	switch f {
	case 0:
		w = c
		goto w
	default:
		h = c
		s = f
		goto c
	case 6:
	}
	goto s
t:
	m.StepsLeft = b - 1
	a1 = Fn1653(m, d, c)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		D = c
		E = f
		F = k
		G = 0
		goto b
	}
	K = a1
	goto u
v:
	if K != -1 {
		goto N
	}
	ab = 0
O:
	m.StepsLeft = b
	return ab
N:
	ab = 6
	goto O
x:
	ac = 0
	aB = float64(0)
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	o = w
	L = d
	ad = ac
	aC = aB
	aD = aB
Q:
	bd = m.G1
	if bd == 2 {
		goto R
	}
	x = ac
S:
	bk = m.G1
	if bk == 0 {
		goto T
	}
	N = L
	p = ad
	e = aC
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	O = N
	V = e
	I = aD
W:
	bn = m.G1
	al = 0
	if base.B2i32(bn == al)|base.B2i32(x == al) != 0 {
		goto X
	}
	y = O
Y:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(x == 1) != 0 {
		goto Z
	}
	z = y
aa:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(x == 2) != 0 {
		goto ab
	}
	q = z
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
	ao = q
ae:
	g = ao
a:
	bx = m.G1
	if bx == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = 1
	bH = m.G1
	if bH == aq {
		D = w
		E = f
		F = k
		G = aq
		goto b
	}
	A = ap
	goto y
P:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 28
	a9 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	ct = *(*float64)(unsafe.Add(a, uint32(n)+8))
	cu = *(*float64)(unsafe.Add(a, uint32(n)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = ba
	L = bc
	ad = bb
	aC = ct
	aD = cu
	goto Q
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = Q
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = o
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = P
	*(*float64)(unsafe.Add(a, uint32(r)+8)) = V
	*(*float64)(unsafe.Add(a, uint32(r)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = p
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 28
	ap = 0
	goto f
R:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	x = bj
	goto S
T:
	bl = m.G0
	ae = bl - 16
	m.G0 = ae
	U = *(*float64)(unsafe.Add(a, uint32(L+12)))
	N = base.F64_eq(U, U)
	p = ae
	e = U
	goto U
V:
	if N == 0 {
		goto ag
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	cv = Fn8148(m, e, p+8)
	a = m.M
	b = m.StepsLeft
	ag = 0
	ah = base.B2i32(o&1 == ag)
	if ah == ag {
		goto ai
	}
	cw = *(*float64)(unsafe.Add(a, uint32(p)+8))
	O = ah
	V = cw
	I = cv
	goto W
ag:
	g = 2
	goto a
ah:
	if base.F64_gt(e, float64(0)) != 0 {
		goto aj
	}
	af = 3
ak:
	g = af
	goto a
aj:
	af = -1
	goto ak
ai:
	ai = 1
	aE = base.F64_convert_i32_s(o >> (uint(ai) % 32))
	if base.F64_gt(aE, e) != 0 {
		goto al
	}
	aj = ai
am:
	if base.F64_gt(e, aE) != 0 {
		goto an
	}
	ak = aj
ao:
	g = ak
	goto a
al:
	aj = 3
	goto am
an:
	ak = -1
	goto ao
X:
	m.StepsLeft = b - 1
	bo = Fn1649(m, V)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		P = O
		Q = 0
		goto e
	}
	y = bo
	goto Y
Z:
	m.StepsLeft = b - 1
	br = Fn1619(m, y)
	a = m.M
	b = m.StepsLeft
	am = 1
	bs = m.G1
	if bs == am {
		P = y
		Q = am
		goto e
	}
	z = br
	goto aa
ab:
	m.StepsLeft = b - 1
	bu = Fn1653(m, o, z)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		P = z
		Q = 2
		goto e
	}
	q = bu
	goto ac
ad:
	if base.F64_eq(I, float64(0)) != 0 {
		g = q
		goto a
	}
	if q != 1 {
		g = q
		goto a
	}
	if base.F64_lt(I, float64(0)) != 0 {
		goto ap
	}
	an = -1
aq:
	ao = an
	goto ae
ap:
	an = 3
	goto aq
af:
	m.G0 = p + 16
	ap = g
	goto f
z:
	ar = 6
	if A == 1 {
		goto ar
	}
	as = 0
as:
	if A == -1 {
		goto at
	}
	at = as
au:
	m.StepsLeft = b
	return at
ar:
	as = ar
	goto as
at:
	at = ar
	goto au
A:
	m.StepsLeft = b - 1
	bK = Fn4239(m, h, d, 138)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		D = h
		E = s
		F = k
		G = 2
		goto b
	}
	R = bK
	goto B
C:
	m.StepsLeft = b
	return R
E:
	j = 2
	S = base.B2i32(i == 0)
	goto F
G:
	if S != 0 {
		C = j
		goto d
	}
	if i&2 != 0 {
		C = j
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	if bP&31 != 10 {
		C = j
		goto d
	}
	goto H
I:
	bR = m.G1
	if bR == 2 {
		goto av
	}
	B = i
	T = d
aw:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto ax
	}
	aw = 0
ay:
	if base.B2i32(bY == 0)|base.B2i32(aw == 0) != 0 {
		goto az
	}
	ax = B
aA:
	b8 = m.G1
	if b8 == 0 {
		az = ax
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ci = m.G1
	if ci == 1 {
		D = i
		E = j
		F = S
		G = 3
		goto b
	}
	aA = az
	goto J
av:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 8
	bV = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	bX = *(*int32)(unsafe.Add(a, uint32(av)+4))
	B = bW
	T = bX
	goto aw
aB:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = B
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = T
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	az = 0
	goto g
ax:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aw = b5
	goto ay
az:
	m.StepsLeft = b - 1
	b6 = Fn1656(m, B, T, 3)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto aB
	}
	ax = b6
	goto aA
K:
	m.StepsLeft = b
	return C
}
func Fn4370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, W, X, Y, Z, aa, x, ab, ac, ad, h, j, g, ae, af, ag int32
	var ah, ai, aj, ak, c, al, I, am, an, J, ao, K, L, ap, aq, y int32
	var ar, N, as, O, o, k, at, p, au, av, P, aw, z, ax, q, ay int32
	var az, aA, r, aB, aC, aD, A, aE, i, n, aF, aG, Q, aH, aI, aJ int32
	var B, aK, R, aL, S, s, l, aM, t, aN, aO, aP, C, aQ, u, aR int32
	var aS, aT, v, aU, aV, aW, D, aX, w, E, aY, T, aZ, a0, F, U int32
	var a1, V, a2, a3, d, e, f, a4, a5, a6, a7, a8, a9, G, ba, bb int32
	var bc int32
	var bd int64
	H = 0
	W = m.G1
	if W == 2 {
		goto b
	}
	h = l0
	j = l1
	g = l2
c:
	ae = m.G1
	if ae == 2 {
		goto d
	}
	c = H
e:
	al = m.G1
	if al == 0 {
		goto f
	}
	I = H
g:
	am = m.G1
	if am == 0 {
		goto h
	}
i:
	an = m.G1
	if h != 0 {
		goto j
	}
	J = 1
k:
	if J != 0 {
		goto l
	}
	N = h
m:
	as = m.G1
	if as == 0 {
		goto n
	}
	o = N
	k = j
o:
	at = m.G1
	if at == 0 {
		goto p
	}
	p = o
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(c == 1) != 0 {
		goto r
	}
	z = p
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	q = z
u:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	r = q
w:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(c == 3) != 0 {
		goto x
	}
	A = r
y:
	aE = m.G1
	if aE == 0 {
		goto z
	}
	i = A
	n = k
A:
	aF = m.G1
	if base.B2i32(aF == 0)&base.B2i32(2 <= uint32(i)) != 0 {
		F = i
		U = n
		goto B
	}
	aG = m.G1
	if i != 0 {
		goto C
	}
	Q = 1
D:
	if Q != 0 {
		goto E
	}
	R = i
F:
	aL = m.G1
	if aL == 0 {
		goto G
	}
	s = R
	l = n
H:
	aM = m.G1
	if aM == 0 {
		goto I
	}
	t = s
J:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(c == 5) != 0 {
		goto K
	}
	C = t
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	u = C
N:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(c == 6) != 0 {
		goto O
	}
	v = u
P:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(c == 7) != 0 {
		goto Q
	}
	D = v
R:
	aX = m.G1
	if aX == 0 {
		goto S
	}
	w = D
	E = l
T:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(c == 8) != 0 {
		goto U
	}
V:
	a0 = m.G1
	if a0 == 0 {
		goto W
	}
	F = w
	U = E
B:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(c == 9) != 0 {
		goto X
	}
Y:
	a3 = m.G1
	if a3 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	ac = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(x)+8))
	h = ab
	j = ac
	g = ad
	goto c
a:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = f
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(G))) = d
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = g
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 12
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
	c = ak
	goto e
f:
	bd = *(*int64)(unsafe.Add(a, uint32(g+12)))
	I = base.B2i32(0 <= bd)
	goto g
h:
	if I != 0 {
		i = h
		n = j
		goto A
	}
	if 2 <= uint32(h) {
		w = h
		E = j
		goto T
	}
	goto i
j:
	J = an
	goto k
l:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(c == K) != 0 {
		goto aa
	}
	y = h
ab:
	ar = m.G1
	if ar == 0 {
		goto ac
	}
	N = y
	goto m
aa:
	L = 0
	m.StepsLeft = b - 1
	ap = Fn4267(m, g, L)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		d = h
		e = j
		f = L
		goto a
	}
	y = ap
	goto ab
ac:
	m.StepsLeft = b
	return y
n:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	o = O
	k = base.B2i32(O&1 == 0)
	goto o
p:
	if k != 0 {
		q = o
		goto u
	}
	p = o >> 1
	goto q
r:
	m.StepsLeft = b - 1
	av = Fn4267(m, g, p)
	a = m.M
	b = m.StepsLeft
	P = 1
	aw = m.G1
	if aw == P {
		d = p
		e = k
		f = P
		goto a
	}
	z = av
	goto s
t:
	m.StepsLeft = b
	return z
v:
	m.StepsLeft = b - 1
	az = Fn4254(m, q)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		d = q
		e = k
		f = 2
		goto a
	}
	r = az
	goto w
x:
	m.StepsLeft = b - 1
	aC = Fn4267(m, g, r)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		d = r
		e = k
		f = 3
		goto a
	}
	A = aC
	goto y
z:
	m.StepsLeft = b
	return A
C:
	Q = aG
	goto D
E:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(c == 4) != 0 {
		goto ad
	}
	B = i
ae:
	aK = m.G1
	if aK == 0 {
		goto af
	}
	R = B
	goto F
ad:
	m.StepsLeft = b - 1
	aI = Fn4260(m, g, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		d = i
		e = n
		f = 4
		goto a
	}
	B = aI
	goto ae
af:
	m.StepsLeft = b
	return B
G:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	s = S
	l = base.B2i32(S&1 == 0)
	goto H
I:
	if l != 0 {
		u = s
		goto N
	}
	t = s >> 1
	goto J
K:
	m.StepsLeft = b - 1
	aO = Fn4260(m, g, t)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		d = t
		e = l
		f = 5
		goto a
	}
	C = aO
	goto L
M:
	m.StepsLeft = b
	return C
O:
	m.StepsLeft = b - 1
	aS = Fn4254(m, u)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		d = u
		e = l
		f = 6
		goto a
	}
	v = aS
	goto P
Q:
	m.StepsLeft = b - 1
	aV = Fn4260(m, g, v)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		d = v
		e = l
		f = 7
		goto a
	}
	D = aV
	goto R
S:
	m.StepsLeft = b
	return D
U:
	T = 1
	m.StepsLeft = b - 1
	Fn6954(m, w, 0, T)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == T {
		d = w
		e = E
		f = 8
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	V = 1
	m.StepsLeft = b - 1
	Fn6954(m, F, 0, V)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == V {
		d = F
		e = U
		f = 9
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a3, a4, a5, a6, a7, l, a8, a9, ba, bb, bc, bd, c, w, t int32
	var i, aw, Q, be, bf, bg, bh, bi, bj, bk, k, bl, bm, R, ax, S int32
	var ay, bn, T, U, x, V, bo, j, az, aA, bp, W, d, y, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, g, e, z, f, bC, bD int32
	var A, bE, aB, X, bF, bG, bH, bI, bJ, B, bK, bL, bM, bN, C, Y int32
	var Z, aa, bO, bP, bQ, bR, bS, bT, bU, bV, aC, aD, bW, bX, aE, bY int32
	var bZ, b0, b1, b2, b3, b4, D, b5, b6, b7, aF, b8, n, b9, ab, ca int32
	var ac, cb, cc, cd, ce, cf, ad, cg, ch, ci, u, aG, aH, cj, ck, cl int32
	var cm, cn, co, cp, aI, cq, cr, cs, ae, af, ct, aJ, aK, cu, cv, aL int32
	var cw, cx, cy, cz, cA, cB, cC, ag, cD, cE, cF, aM, aN, cG, E, cH int32
	var ah, cI, cJ, cK, cL, cM, F, cN, cO, cP, cQ, G, ai, aj, ak, cR int32
	var cS, cT, cU, cV, cW, cX, cY, aO, aP, cZ, c0, aQ, c1, c2, c3, c4 int32
	var c5, c6, c7, H, c8, c9, da, aR, db, I, dc, h, dd, de, aS, v int32
	var df, J, al, aT, aU, am, aV, aW, dg, K, an, ao, dh, di, dj, dk int32
	var dl, dm, aX, dn, do, ap, aq, dp, dq, dr, ds, dt, du, dv, dw, aY int32
	var dx, dy, dz, dA, dB, dC, dD, dE, aZ, dF, dG, dH, dI, dJ, L, N int32
	var ar, dK, dL, dM, O, as, at, dN, dO, dP, dQ, dR, dS, a0, dT, dU int32
	var au, av, dV, dW, dX, dY, dZ, d0, d1, d2, a1, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, a2, eb, ec, ed, ee, ef, o, p, q, r, eg, eh, ei int32
	var ej, ek, el, s, em, en, eo int32
	P = 0
	a3 = m.G1
	if a3 == 2 {
		goto p
	}
	c = l0
	w = l1
	t = l2
	i = l3
	aw = P
	Q = P
q:
	be = m.G1
	if be == 2 {
		goto r
	}
	k = P
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	x = aw
	V = Q
u:
	bo = m.G1
	if bo == 0 {
		goto v
	}
	z = x
	f = V
w:
	bC = m.G1
	if bC == 0 {
		goto x
	}
	A = z
y:
	bE = m.G1
	aB = 0
	if base.B2i32(bE == aB)|base.B2i32(k == aB) != 0 {
		goto z
	}
	n = A
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	ab = n
C:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 1) != 0 {
		goto D
	}
	E = ab
E:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(k == 2) != 0 {
		goto F
	}
	I = E
G:
	dc = m.G1
	if base.B2i32(dc == 0)&base.B2i32(I == 10) != 0 {
		O = c
		as = I
		at = f
		goto e
	}
	h = I
H:
	dd = m.G1
	if dd == 0 {
		goto I
	}
	aT = c
	aU = f
J:
	am = aT
	aV = h
	aW = aU
K:
	dg = m.G1
	if dg == 0 {
		goto L
	}
	K = am
	an = aV
	ao = aW
M:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
O:
	dJ = m.G1
	if dJ == 0 {
		goto P
	}
	L = K
	N = an
	ar = ao
Q:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(k == 4) != 0 {
		goto R
	}
S:
	dM = m.G1
	if dM == 0 {
		goto T
	}
	O = L
	as = N
	at = ar
e:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(k == 5) != 0 {
		goto U
	}
V:
	ef = m.G1
	if ef == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = a8
	w = bd
	t = a9
	i = ba
	aw = bb
	Q = bc
	goto q
c:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = r
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = q
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	m.StepsLeft = b
	return 0
r:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	k = bk
	goto s
t:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	T = Q
	U = bm & 31
g:
	x = base.B2i32(U == w)
	V = T
	goto u
f:
	R = base.I32_rotl(c, int32(31))
	ax = base.B2i32(5 < uint32(R))
	if ax == 0 {
		goto X
	}
	ay = ax
Y:
	T = ay
	U = c&1 | 20
	goto g
Z:
	bn = *(*int32)(unsafe.Add(a, uint32(R<<2)+uint32(_consts[58])))
	T = S
	U = bn
	goto g
X:
	S = int32(base.Ui32(int32(43))>>(uint(R)%32)) & 1
	if S != 0 {
		goto Z
	}
	ay = S
	goto Y
v:
	if x != 0 {
		am = c
		aV = x
		aW = V
		goto K
	}
	j = 12
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if az != 116 {
		goto aa
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if aA != 111 {
		goto ab
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	W = 95 - bp
h:
	if W != 0 {
		g = j
		goto b
	}
	d = i + 3
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if y == 105 {
		goto ac
	}
	switch y - 97 {
	case 0:
		goto ad
	default:
		g = j
	case 5:
		goto i
	case 7:
		goto ae
	case 15:
		goto af
	case 17:
		goto j
	case 18:
		goto ag
	}
b:
	e = g
a:
	z = base.B2i32(11 < uint32(e))
	f = e
	goto w
aa:
	W = 116 - az
	goto h
ab:
	W = 111 - aA
	goto h
j:
	m.StepsLeft = b - 1
	bB = Fn8197(m, 17900808, d)
	a = m.M
	b = m.StepsLeft
	if bB != 0 {
		g = j
		goto b
	}
	g = 11
	goto b
i:
	m.StepsLeft = b - 1
	bA = Fn8197(m, 17900800, d)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		g = j
		goto b
	}
	e = 10
	goto a
d:
	if y == 105 {
		goto ah
	}
	switch y - 102 {
	case 0:
		goto i
	default:
		g = j
		goto b
	case 12:
		goto j
	}
ai:
	m.StepsLeft = b - 1
	by = Fn8197(m, 17900784, d)
	a = m.M
	b = m.StepsLeft
	if by != 0 {
		goto d
	}
	e = 8
	goto a
aj:
	m.StepsLeft = b - 1
	bx = Fn8197(m, 17900776, d)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto d
	}
	e = 7
	goto a
ak:
	m.StepsLeft = b - 1
	bw = Fn8197(m, 17900768, d)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto d
	}
	e = 6
	goto a
ac:
	m.StepsLeft = b - 1
	bq = Fn8197(m, 17900720, d)
	a = m.M
	b = m.StepsLeft
	if bq != 0 {
		goto ak
	}
	e = 0
	goto a
af:
	m.StepsLeft = b - 1
	bv = Fn8197(m, 17900760, d)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		g = j
		goto b
	}
	e = 5
	goto a
ae:
	m.StepsLeft = b - 1
	bu = Fn8197(m, 17900752, d)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		g = j
		goto b
	}
	e = 4
	goto a
ag:
	m.StepsLeft = b - 1
	bs = Fn8197(m, 17900736, d)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto al
	}
	m.StepsLeft = b - 1
	bt = Fn8197(m, 17900744, d)
	a = m.M
	b = m.StepsLeft
	if bt != 0 {
		goto ai
	}
	e = 3
	goto a
ad:
	m.StepsLeft = b - 1
	br = Fn8197(m, 17900728, d)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto aj
	}
	e = 1
	goto a
al:
	e = 2
	goto a
ah:
	m.StepsLeft = b - 1
	bz = Fn8197(m, 17900792, d)
	a = m.M
	b = m.StepsLeft
	if bz != 0 {
		g = j
		goto b
	}
	e = 9
	goto a
x:
	if z != 0 {
		ab = z
		goto C
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(f<<3)+uint32(_consts[59]))))
	A = bD
	goto y
z:
	X = 0
	bF = m.G1
	if bF == 2 {
		goto am
	}
	C = c
	Y = A
	Z = X
	aa = X
an:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto ao
	}
	aC = X
ap:
	if base.B2i32(bO == 0)|base.B2i32(aC == 0) != 0 {
		goto aq
	}
	aE = C
ar:
	bY = m.G1
	if bY == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b8 = m.G1
	if b8 == 1 {
		o = c
		p = A
		q = f
		r = 0
		goto c
	}
	n = aF
	goto A
am:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bK
	Y = bL
	Z = bM
	aa = bN
	goto an
at:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aa
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	aF = 0
	goto k
ao:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aC = bV
	goto ap
aq:
	aD = 0
	m.StepsLeft = b - 1
	bW = Fn6990(m, C, Y, Z, aa, 10, aD)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto at
	}
	aE = bW
	goto ar
as:
	aF = aE
	goto k
B:
	if n != 10 {
		h = n
		goto H
	}
	if uint32(f) <= 6 {
		K = c
		an = n
		ao = f
		goto M
	}
	O = c
	as = n
	at = f
	goto e
D:
	ac = 0
	cb = m.G1
	if cb == 2 {
		goto au
	}
	u = i
	aG = ac
	aH = ac
av:
	cj = m.G1
	if cj == 2 {
		goto aw
	}
	aI = ac
ax:
	cq = m.G1
	if cq == 0 {
		goto ay
	}
	ae = aG
	af = aH
az:
	ct = m.G1
	aJ = 0
	if base.B2i32(ct == aJ)|base.B2i32(aI == aJ) != 0 {
		goto aA
	}
	aL = u
aB:
	cw = m.G1
	if cw == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aN = 1
	cG = m.G1
	if cG == aN {
		o = c
		p = ab
		q = f
		r = aN
		goto c
	}
	E = aM
	goto E
au:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	ch = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	u = cg
	aG = ci
	aH = ch
	goto av
aD:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aK
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = u
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ae
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 12
	aM = 0
	goto l
aw:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aI = cp
	goto ax
ay:
	m.StepsLeft = b - 1
	cr = Fn8202(m, u)
	a = m.M
	b = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, _consts[34]))
	ae = cr
	af = cs
	goto az
aA:
	aK = 0
	m.StepsLeft = b - 1
	cu = Fn6291(m, u, ae, af, aK)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aD
	}
	aL = cu
	goto aB
aC:
	aM = aL
	goto l
F:
	ah = 0
	cI = m.G1
	if cI == 2 {
		goto aE
	}
	G = c
	ai = E
	aj = ah
	ak = ah
aF:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto aG
	}
	aO = ah
aH:
	if base.B2i32(cR == 0)|base.B2i32(aO == 0) != 0 {
		goto aI
	}
	aQ = G
aJ:
	c1 = m.G1
	if c1 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	db = m.G1
	if db == 1 {
		o = c
		p = E
		q = f
		r = 2
		goto c
	}
	I = aR
	goto G
aE:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(F)))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cN
	ai = cO
	aj = cP
	ak = cQ
	goto aF
aL:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = aP
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ak
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	aR = 0
	goto m
aG:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aO = cY
	goto aH
aI:
	aP = 0
	m.StepsLeft = b - 1
	cZ = Fn6990(m, G, ai, aj, ak, 10, aP)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aL
	}
	aQ = cZ
	goto aJ
aK:
	aR = aQ
	goto m
I:
	if h == 0 {
		goto n
	}
	if h&3 != 0 {
		goto n
	}
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	J = f
	al = de & 31
o:
	if al != w {
		L = c
		N = h
		ar = J
		goto Q
	}
	aT = h
	aU = J
	goto J
n:
	aS = 1
	v = base.I32_rotl(h, int32(31))
	if base.B2i32(uint32(v) <= 5)&(int32(base.Ui32(int32(43))>>(uint(v)%32))&aS) == 0 {
		J = v
		al = h&aS | 20
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[58])))
	J = v
	al = df
	goto o
L:
	m.StepsLeft = b
	return am
N:
	di = m.G1
	if di == 2 {
		goto aM
	}
	ap = K
	aq = t
aN:
	dp = m.G1
	dq = m.G1
	if dq == 2 {
		goto aO
	}
	aY = 0
aP:
	if base.B2i32(dp == 0)|base.B2i32(aY == 0) != 0 {
		goto aQ
	}
aR:
	dy = m.G1
	if dy == 0 {
		goto aS
	}
aT:
	dI = m.G1
	if dI == 1 {
		o = K
		p = an
		q = ao
		r = 3
		goto c
	}
	goto O
aM:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(aX)))
	do = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ap = dn
	aq = do
	goto aN
aU:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ap
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aq
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	goto aT
aO:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aY = dw
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn2389(m, ap, aq, 16848005)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aU
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	Fn2392(m, L, t, i, N)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		o = L
		p = N
		q = ar
		r = 4
		goto c
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dO = m.G1
	if dO == 2 {
		goto aV
	}
	au = O
	av = t
aW:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto aX
	}
	a1 = 0
aY:
	if base.B2i32(dV == 0)|base.B2i32(a1 == 0) != 0 {
		goto aZ
	}
a0:
	d4 = m.G1
	if d4 == 0 {
		goto a1
	}
a2:
	ee = m.G1
	if ee == 1 {
		o = O
		p = as
		q = at
		r = 5
		goto c
	}
	goto V
aV:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 8
	dS = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(a0)))
	dU = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	au = dT
	av = dU
	goto aW
a3:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = au
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = av
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 8
	goto a2
aX:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	a1 = d2
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2389(m, au, av, 16786236)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, a9, ba, bb, bc, bd, i, be, bf, bg, bh, bi, bj, bk, c, e int32
	var Z, s, aE, aF, aa, bl, bm, bn, bo, bp, bq, br, n, bs, bt, ab int32
	var f, D, bu, o, E, j, aG, aH, p, F, aI, aJ, aK, G, ac, bv int32
	var aL, H, I, g, aM, bw, ad, ae, af, aN, aO, aP, ag, aQ, ah, ai int32
	var bx, aj, ak, J, K, aR, aS, L, by, aT, bz, bA, N, bB, aU, aV int32
	var bC, bD, al, h, aW, bE, O, k, bF, bG, aX, bH, t, bI, bJ, q int32
	var bK, aY, am, aZ, a0, a1, bL, an, P, Q, R, bM, bN, S, bO, bP int32
	var bQ, a2, ao, ap, aq, bR, bS, T, bT, bU, bV, ar, as, U, at, bW int32
	var bX, au, bY, bZ, b0, b1, b2, u, b3, b4, b5, b6, b7, v, r, av int32
	var a3, a4, b8, b9, ca, cb, cc, cd, ce, V, cf, cg, a5, d, W, ch int32
	var ci, X, Y, cj, a6, ck, cl, a7, aw, ax, cm, cn, a8, co, ay, cp int32
	var cq, az, cr, cs, ct, aA, aB, aC, aD, cu, cv, cw, cx, cy, cz, w int32
	var cA, cB, cC, cD, cE, x, y, z, A, B, cF, cG, cH, cI, cJ, cK int32
	var l, cL, cM, cN int32
	C = 0
	a9 = m.G1
	if a9 == 2 {
		goto g
	}
	c = l0
	e = l1
	Z = l2
	s = l3
	aE = C
	aF = C
	aa = C
h:
	bl = m.G1
	if bl == 2 {
		goto i
	}
	n = C
j:
	bs = m.G1
	if bs == 0 {
		goto k
	}
	f = aE
	D = aF
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	N = c
n:
	bB = m.G1
	aU = 0
	if base.B2i32(bB == aU)|base.B2i32(n == aU) != 0 {
		goto o
	}
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	al = N
	h = D
	aW = aa
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	O = al
	k = aW
t:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
	t = O
v:
	bI = m.G1
	if bI == 0 {
		goto w
	}
	aY = e
x:
	am = t
	aZ = aY
	a0 = h
	a1 = k
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	an = am
	P = aZ
	Q = a0
	R = a1
d:
	bM = m.G1
	if bM == 0 {
		goto A
	}
	S = an
B:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	bQ = m.G1
	if bQ == 0 {
		goto E
	}
	a2 = S
	ao = P
	ap = Q
	aq = R
F:
	bR = m.G1
	if bR == 0 {
		goto G
	}
	T = a2
H:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 3) != 0 {
		goto I
	}
J:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	ar = T
	as = ao
	U = ap
	at = aq
e:
	bW = m.G1
	if bW == 0 {
		goto L
	}
M:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(n == 4) != 0 {
		goto N
	}
O:
	cE = m.G1
	if cE == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = be
	e = bk
	Z = bf
	s = bg
	aE = bh
	aF = bi
	aa = bj
	goto h
a:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = B
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = A
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 28
	m.StepsLeft = b
	return 0
i:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	n = br
	goto j
k:
	bt = m.G0
	ab = bt - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = c
	f = ab
	D = base.B2i32(uint32(e) <= uint32(c))
	goto l
m:
	if D != 0 {
		bA = *(*int32)(unsafe.Add(a, _consts[6]))
		N = bA
		goto n
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	E = base.B2i32(uint32(o-58) < 4294967286)
	if uint32(o-58) < 4294967286 {
		al = c
		h = o
		aW = E
		goto r
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[36])) = j
	aG = f + 8
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aH == j {
		H = c
		I = j
		g = c
		goto b
	}
	p = c + 1
	F = aH
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F&255 != 32 {
		goto R
	}
S:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aJ = p + 1
	if aI != 0 {
		p = aJ
		F = aI
		goto Q
	}
	H = c
	I = j
	g = aJ - 1
b:
	aM = 1
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	ad = int32(*(*int8)(unsafe.Add(a, uint32(bw)+uint32(_consts[60]))))
	if ad == -1 {
		goto T
	}
	if 10 <= ad {
		ak = aM
		J = g
		K = j
		goto f
	}
	ae = 0
	af = ad
	aN = g
	aO = j
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = 1
	ag = af + ae*10
	if uint32(ag) < uint32(af) {
		goto V
	}
	aQ = aO
W:
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(ae)*10)>>32)) != 0 {
		goto X
	}
	ah = aQ
Y:
	ai = aN + 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = int32(*(*int8)(unsafe.Add(a, uint32(bx)+uint32(_consts[60]))))
	if aj == -1 {
		goto Z
	}
	if aj < 10 {
		ae = ag
		af = aj
		aN = ai
		aO = ah
		goto U
	}
Z:
	ak = base.B2i32(ah == 0)
	J = ai
	K = ag
f:
	if aG != 0 {
		goto aa
	}
ab:
	if ak == 0 {
		goto ac
	}
	if I != 0 {
		goto ad
	}
	aS = K
ae:
	L = aS
af:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	by = base.B2i32(L == 0)
	if L == 0 {
		an = by
		P = e
		Q = o
		R = E
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, _consts[36]))
	if aT != 0 {
		an = aT
		P = e
		Q = o
		R = E
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = bz
	aZ = e
	a0 = o
	a1 = E
	goto y
ag:
	switch F&255 - 43 {
	case 0:
		aK = p
		goto ah
	default:
	case 2:
		goto ai
	}
	aK = p - 1
ah:
	G = aK
	ac = 0
aj:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if bv != 48 {
		H = c
		I = ac
		g = G
		goto b
	}
	aL = G + 1
	H = aL
	I = ac
	g = aL
	goto b
R:
	if uint32(base.I32_extend8_s(F)-14) < 4294967291 {
		goto ag
	}
	goto S
ai:
	G = p
	ac = 1
	goto aj
T:
	ak = aM
	J = g
	K = j
	goto f
V:
	aQ = aP
	goto W
X:
	ah = aP
	goto Y
aa:
	if J == g {
		goto ak
	}
	aR = J
al:
	*(*int32)(unsafe.Add(a, uint32(aG))) = aR
	goto ab
ak:
	aR = H
	goto al
ac:
	*(*int32)(unsafe.Add(a, _consts[36])) = 68
	L = -1
	goto af
ad:
	aS = 0 - K
	goto ae
o:
	aV = 0
	m.StepsLeft = b - 1
	Fn2345(m, N, 16789393, aV)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		x = N
		y = e
		z = D
		A = aa
		B = aV
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	O = al + 1
	k = f + 12
	goto t
u:
	m.StepsLeft = b - 1
	bG = Fn4532(m, O, e, h, k)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bH = m.G1
	if bH == aX {
		x = O
		y = e
		z = h
		A = k
		B = aX
		goto a
	}
	t = bG
	goto v
w:
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bJ != 0 {
		a2 = t
		ao = e
		ap = h
		aq = k
		goto F
	}
	q = h - 67
	if 52 <= uint32(q&255) {
		ar = t
		as = q
		U = h
		at = k
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(2650780801264351))>>(uint(base.I64_extend_i32_u(q))%64)))&1 == 0 {
		ar = t
		as = q
		U = h
		at = k
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	aY = q
	goto x
z:
	m.G0 = f + 16
	m.StepsLeft = b
	return am
A:
	bN = *(*int32)(unsafe.Add(a, _consts[14]))
	S = bN
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, S, 16789411, 0)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		x = S
		y = P
		z = Q
		A = R
		B = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	bS = *(*int32)(unsafe.Add(a, _consts[6]))
	T = bS
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, T, 16789348, 0)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		x = T
		y = ao
		z = ap
		A = aq
		B = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	goto M
N:
	au = 0
	bY = m.G1
	if bY == 2 {
		goto am
	}
	v = 16789419
	r = U
	av = Z
	a3 = au
	a4 = au
an:
	b8 = m.G1
	if b8 == 2 {
		goto ao
	}
	V = au
ap:
	cf = m.G1
	if cf == 0 {
		goto aq
	}
	d = a3
	W = a4
ar:
	ch = m.G1
	if ch == 0 {
		goto as
	}
	X = r
	Y = W
at:
	cj = m.G1
	a6 = 0
	if base.B2i32(cj == a6)|base.B2i32(V == a6) != 0 {
		goto au
	}
	a7 = X
av:
	aw = a7
	ax = Y
aw:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(V == 1) != 0 {
		goto ax
	}
	ay = aw
ay:
	cp = m.G1
	if cp == 0 {
		goto az
	}
	az = v
aA:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(V == 2) != 0 {
		goto aB
	}
aC:
	ct = m.G1
	if ct == 0 {
		goto aD
	}
aE:
	cD = m.G1
	if cD == 1 {
		x = ar
		y = as
		z = U
		A = at
		B = 4
		goto a
	}
	goto O
am:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = b3
	r = b7
	av = b4
	a3 = b5
	a4 = b6
	goto an
c:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = aD
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aC
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	goto aE
ao:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	V = ce
	goto ap
aq:
	cg = m.G0
	a5 = cg - 32
	m.G0 = a5
	d = a5
	W = base.B2i32(uint32(r-127) < 4294967201)
	goto ar
as:
	if W != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = r & 255
		X = d + 27
		Y = d + 16
		goto at
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(d)+27)) = uint8(r)
	aw = r
	ax = W
	goto aw
au:
	m.StepsLeft = b - 1
	ck = Fn5798(m, X, 5, 16782378, Y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aA = v
		aB = X
		aC = Y
		aD = 0
		goto c
	}
	a7 = ck
	goto av
ax:
	m.StepsLeft = b - 1
	cn = Fn6027(m, av)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	co = m.G1
	if co == a8 {
		aA = v
		aB = aw
		aC = ax
		aD = a8
		goto c
	}
	ay = cn
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 27
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	az = cq
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16945412, d)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		aA = az
		aB = ay
		aC = ax
		aD = 2
		goto c
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4550(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bP, bQ, bR, bS, bT, n, bU, bV, bW, bX, bY, bZ, b0, aW, c int32
	var aX, y, i, j, k, b1, b2, b3, b4, b5, b6, b7, l, b8, b9, aD int32
	var e, C, ca, aY, aZ, aE, cb, a0, U, cc, cd, ce, cf, cg, V, ch int32
	var ci, cj, ck, d, a1, a2, W, cl, cm, cn, co, cp, cq, cr, z, cs int32
	var ct, a3, cu, D, A, cv, a4, cw, a5, cx, cy, B, cz, a6, cA, aF int32
	var a7, aG, X, cB, cC, a8, cD, Y, cE, Z, aH, cF, cG, cH, E, F int32
	var cI, cJ, cK, aa, cL, cM, cN, cO, a9, ba, bb, cP, cQ, aI, cR, cS int32
	var cT, G, H, I, J, cU, cV, cW, cX, cY, cZ, ab, c0, c1, c2, bc int32
	var c3, bd, c4, be, ac, h, c5, K, c6, bf, c7, c8, c9, da, db, bg int32
	var dc, dd, ad, bh, de, aJ, df, dg, dh, di, dj, dk, dl, dm, bi, dn int32
	var do, aK, dp, bj, dq, dr, aL, ds, dt, du, dv, dw, dx, bk, dy, dz int32
	var dA, bl, bm, dB, f, dC, dD, dE, bn, o, ae, af, dF, bo, dG, dH int32
	var dI, dJ, dK, L, dL, dM, dN, dO, dP, ag, aM, aN, ah, bp, dQ, dR int32
	var dS, dT, dU, dV, dW, bq, dX, dY, aO, dZ, br, d0, d1, bs, d2, d3 int32
	var d4, d5, d6, d7, d8, N, d9, ea, eb, bt, ec, g, ed, O, ee, ai int32
	var P, ef, bu, eg, eh, ei, ej, ek, aP, el, em, en, aj, aQ, ak, eo int32
	var ep, eq, er, es, et, eu, aR, ev, bv, ew, ex, al, ey, bw, ez, eA int32
	var bx, by, eB, eC, eD, eE, eF, eG, aS, eH, eI, eJ, bz, eK, Q, eL int32
	var eM, R, eN, bA, eO, eP, eQ, eR, eS, am, eT, eU, eV, eW, an, aT int32
	var aU, bB, eX, eY, eZ, e0, e1, e2, e3, bC, e4, e5, aV, e6, bD, e7 int32
	var e8, bE, e9, fa, fb, fc, fd, fe, ff, ao, fg, fh, fi, bF, fj, ap int32
	var fk, fl, bG, fm, fn, fo, fp, fq, bH, fr, fs, aq, bI, ft, fu, fv int32
	var fw, fx, fy, fz, bJ, fA, fB, ar, as, fC, bK, fD, fE, bL, fF, fG int32
	var fH, fI, fJ, fK, fL, bM, fM, fN, fO, bN, fP, bO, at, au, S, av int32
	var aw, ax, fQ, T, ay, az, aA, aB, aC, fR, fS, fT, p, q, r, s int32
	var t, u, v, fU, fV, fW, fX, fY, fZ, w, f0, f1, f2 int32
	x = 0
	bP = m.G1
	if bP == 2 {
		goto n
	}
	aW = l0
	c = l1
	aX = x
	y = x
	i = x
	j = x
	k = x
o:
	b1 = m.G1
	if b1 == 2 {
		goto p
	}
	l = x
q:
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	e = aW
	C = aX
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	aE = C
u:
	cb = m.G1
	a0 = 0
	if base.B2i32(cb == a0)|base.B2i32(l == a0) != 0 {
		goto v
	}
	bd = aE
w:
	c4 = m.G1
	if c4 == 0 {
		goto x
	}
	ac = bd
	h = y
y:
	c5 = m.G1
	if c5 == 0 {
		goto z
	}
	K = ac
A:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(l == 1) != 0 {
		goto B
	}
	f = k
C:
	dC = m.G1
	if dC == 0 {
		goto D
	}
	o = K
	ae = i
	af = j
E:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(l == 2) != 0 {
		goto F
	}
	g = ae
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	ai = o
	P = af
I:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
	Q = c
K:
	eL = m.G1
	if eL == 0 {
		goto L
	}
	R = ai
M:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	ap = h
O:
	fk = m.G1
	if fk == 0 {
		goto P
	}
Q:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(l == 5) != 0 {
		goto R
	}
	bO = ap
S:
	at = Q
	au = R
	S = bO
	av = g
	aw = P
	ax = f
c:
	fQ = m.G1
	if fQ == 0 {
		goto T
	}
	T = at
	ay = au
	az = S
	aA = av
	aB = aw
	aC = ax
d:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(l == 6) != 0 {
		goto U
	}
V:
	fT = m.G1
	if fT == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = bU
	c = b0
	aX = bV
	y = bX
	i = bW
	j = bY
	k = bZ
	goto o
a:
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = v
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 4
	fZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = e
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 + 28
	m.StepsLeft = b
	return 0
p:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	l = b7
	goto q
r:
	b9 = m.G0
	aD = b9 - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c
	e = aD
	C = base.B2i32(c == 0)
	goto s
t:
	if C != 0 {
		T = c
		ay = C
		az = y
		aA = i
		aB = j
		aC = k
		goto d
	}
	if c&3 != 0 {
		T = c
		ay = C
		az = y
		aA = i
		aB = j
		aC = k
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	aZ = base.B2i32(aY&31 != 5)
	if aY&31 != 5 {
		T = c
		ay = aZ
		az = y
		aA = i
		aB = j
		aC = k
		goto d
	}
	aE = aZ
	goto u
v:
	U = 0
	cc = m.G1
	if cc == 2 {
		goto X
	}
	d = c
	a1 = U
	a2 = U
	W = U
Y:
	cl = m.G1
	if cl == 2 {
		goto Z
	}
	z = U
aa:
	cs = m.G1
	if cs == 0 {
		goto ab
	}
	D = a1
	A = a2
ac:
	cv = m.G1
	if D != 0 {
		goto ad
	}
	a4 = 1
ae:
	if a4 != 0 {
		goto af
	}
	aG = D
	X = W
ag:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(z == 1) != 0 {
		goto ah
	}
	Y = aG
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	Z = Y
	aH = X
e:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
	E = Z
	F = aH
al:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(z == 2) != 0 {
		goto am
	}
	aa = d
an:
	cL = m.G1
	if cL == 0 {
		goto ao
	}
ap:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(z == 3) != 0 {
		goto aq
	}
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	a9 = aa
	ba = E
	bb = F
at:
	cP = m.G1
	if cP == 0 {
		goto au
	}
	aI = a9
av:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(z == 4) != 0 {
		goto aw
	}
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c3 = m.G1
	if c3 == 1 {
		p = c
		q = aE
		r = y
		s = i
		t = j
		u = k
		v = 0
		goto a
	}
	bd = bc
	goto w
X:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	ci = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(V)+4))
	d = ch
	a1 = ck
	a2 = ci
	W = cj
	goto Y
b:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = J
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = G
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = I
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	bc = 0
	goto f
Z:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	z = cr
	goto aa
ab:
	ct = m.G0
	a3 = ct - 16
	m.G0 = a3
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	D = base.B2i32(uint32(cu&532676608) < 12582912)
	A = a3
	goto ac
ad:
	a4 = cv
	goto ae
af:
	cw = m.G1
	a5 = 0
	if base.B2i32(cw == a5)|base.B2i32(z == a5) != 0 {
		goto az
	}
	B = D
aA:
	cz = m.G1
	if cz == 0 {
		goto aB
	}
	a7 = W
aC:
	aG = B
	X = a7
	goto ag
az:
	m.StepsLeft = b - 1
	cx = Fn2637(m, d)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		G = d
		H = D
		I = W
		J = 0
		goto b
	}
	B = cx
	goto aA
aB:
	a6 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	cA = base.B2i32(a6 != 1)
	if a6 != 1 {
		Z = B
		aH = cA
		goto e
	}
	m.StepsLeft = b - 1
	aF = Fn1916(m, B)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		Z = B
		aH = aF
		goto e
	}
	a7 = aF
	goto aC
ah:
	m.StepsLeft = b - 1
	cC = Fn5969(m, d)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cD = m.G1
	if cD == a8 {
		G = d
		H = aG
		I = X
		J = a8
		goto b
	}
	Y = cC
	goto ai
aj:
	if Y == 0 {
		a9 = d
		ba = Y
		bb = X
		goto at
	}
	m.G0 = A + 16
	bc = d
	goto f
ak:
	cG = *(*int32)(unsafe.Add(a, _consts[62]))
	cH = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	E = cH
	F = cG
	goto al
am:
	m.StepsLeft = b - 1
	cJ = Fn6014(m, d)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		G = d
		H = E
		I = F
		J = 2
		goto b
	}
	aa = cJ
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(A))) = E
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16960164, A)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		G = aa
		H = E
		I = F
		J = 3
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aI = cQ
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2345(m, aI, 16852061, 0)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		G = aI
		H = ba
		I = bb
		J = 4
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	be = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = be
	ac = base.B2i32(be <= 0)
	h = 2
	goto y
z:
	if ac != 0 {
		at = c
		au = ac
		S = h
		av = i
		aw = j
		ax = k
		goto c
	}
	K = c + 16
	goto A
B:
	bf = 0
	c7 = m.G1
	if c7 == 2 {
		goto aD
	}
	ad = c
	bh = bf
aE:
	de = m.G1
	if de != 0 {
		goto aF
	}
	aJ = 0
aG:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aH
	}
	bi = bf
aI:
	if base.B2i32(df == 0)|base.B2i32(bi == 0) != 0 {
		goto aJ
	}
	aK = ad
aK:
	dp = m.G1
	if dp == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bm = 1
	dB = m.G1
	if dB == bm {
		p = c
		q = K
		r = h
		s = i
		t = j
		u = k
		v = bm
		goto a
	}
	f = bl
	goto C
aM:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ad
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aJ
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	bl = 0
	goto g
aD:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bg)))
	dd = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ad = dc
	bh = dd
	goto aE
aF:
	aJ = bh
	goto aG
aH:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bi = dm
	goto aI
aJ:
	m.StepsLeft = b - 1
	dn = Fn1919(m, ad)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aM
	}
	aK = dn
	goto aK
aL:
	if aK < 0 {
		aL = aJ
		goto h
	}
	bj = aK & 16777215
	dq = *(*int32)(unsafe.Add(a, _consts[8]))
	if dq <= bj {
		aL = 0
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bj<<4)+uint32(_consts[9])))
	aL = dr
h:
	bl = aL
	goto g
D:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dD&32 != 0 {
		goto aN
	}
	bn = K
aO:
	o = bn
	ae = e + 8
	af = e + 4
	goto E
aN:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	bn = dE
	goto aO
F:
	bo = 0
	dG = m.G1
	if dG == 2 {
		goto aP
	}
	ag = o
	aM = ae
	aN = af
	ah = f
	bp = bo
aQ:
	dQ = m.G1
	if dQ == 2 {
		goto aR
	}
	bq = bo
aS:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	aO = bp
aU:
	dZ = m.G1
	br = 0
	if base.B2i32(dZ == br)|base.B2i32(bq == br) != 0 {
		goto aV
	}
	bs = ag
aW:
	d2 = m.G1
	if d2 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = m.G1
	if ec == 1 {
		p = c
		q = o
		r = h
		s = ae
		t = af
		u = f
		v = 2
		goto a
	}
	g = bt
	goto G
aP:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(L)))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ag = dL
	aM = dM
	aN = dN
	ah = dO
	bp = dP
	goto aQ
aY:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aO
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	bt = 0
	goto i
aR:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bq = dW
	goto aS
aT:
	m.StepsLeft = b - 1
	dY = Fn1915(m, ah)
	a = m.M
	b = m.StepsLeft
	aO = base.B2i32(2 < uint32(dY))
	goto aU
aV:
	m.StepsLeft = b - 1
	d0 = Fn2664(m, ag, aM, aN, aO, ah)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aY
	}
	bs = d0
	goto aW
aX:
	bt = bs
	goto i
H:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if O <= 0 {
		at = c
		au = o
		S = h
		av = g
		aw = O
		ax = f
		goto c
	}
	if O == 1 {
		goto aZ
	}
a0:
	ai = g - o
	P = O
	goto I
aZ:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ee == 47 {
		at = c
		au = o
		S = h
		av = g
		aw = O
		ax = f
		goto c
	}
	goto a0
J:
	bu = 0
	eg = m.G1
	if eg == 2 {
		goto a1
	}
	aj = c
	aQ = bu
	ak = ai
a2:
	eo = m.G1
	if eo == 2 {
		goto a3
	}
	aR = bu
a4:
	ev = m.G1
	bv = 0
	if base.B2i32(ev == bv)|base.B2i32(aR == bv) != 0 {
		goto a5
	}
	al = ak
a6:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aR == 1) != 0 {
		goto a7
	}
a8:
	eA = m.G1
	if eA == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eK = m.G1
	if eK == 1 {
		p = c
		q = ai
		r = h
		s = g
		t = P
		u = f
		v = 3
		goto a
	}
	Q = bz
	goto K
a1:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aP)))
	em = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	aj = el
	aQ = em
	ak = en
	goto a2
k:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = by
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aj
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = bx
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	bz = 0
	goto j
a3:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aR = eu
	goto a4
a5:
	m.StepsLeft = b - 1
	ew = Fn5976(m, aj, aQ, ak)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bx = ak
		by = 0
		goto k
	}
	al = ew
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5962(m, al, aj)
	a = m.M
	b = m.StepsLeft
	bw = 1
	ez = m.G1
	if ez == bw {
		bx = al
		by = bw
		goto k
	}
	goto a8
a9:
	bz = al
	goto j
L:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = eM
	goto M
N:
	bA = 0
	eO = m.G1
	if eO == 2 {
		goto ba
	}
	an = g
	aT = R
	aU = f
	bB = bA
bb:
	eX = m.G1
	if eX == 2 {
		goto bc
	}
	bC = bA
bd:
	e4 = m.G1
	if e4 == 0 {
		goto be
	}
	aV = bB
bf:
	e6 = m.G1
	bD = 0
	if base.B2i32(e6 == bD)|base.B2i32(bC == bD) != 0 {
		goto bg
	}
	bE = an
bh:
	e9 = m.G1
	if e9 == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fj = m.G1
	if fj == 1 {
		p = Q
		q = R
		r = h
		s = g
		t = P
		u = f
		v = 4
		goto a
	}
	ap = bF
	goto O
ba:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 16
	eS = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(am)))
	eU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(am)+12))
	an = eT
	aT = eU
	aU = eV
	bB = eW
	goto bb
bj:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aV
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 16
	bF = 0
	goto l
bc:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bC = e3
	goto bd
be:
	e5 = *(*int32)(unsafe.Add(a, _consts[5]))
	aV = e5
	goto bf
bg:
	m.StepsLeft = b - 1
	e7 = Fn5881(m, aV, an, aT, aU)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		goto bj
	}
	bE = e7
	goto bh
bi:
	bF = bE
	goto l
P:
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 12
	goto Q
R:
	bG = 0
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	aq = ap
	bI = bG
bl:
	ft = m.G1
	if ft == 2 {
		goto bm
	}
	bJ = bG
bn:
	fA = m.G1
	if fA == 0 {
		goto bo
	}
	as = bI
bp:
	fC = m.G1
	bK = 0
	if base.B2i32(fC == bK)|base.B2i32(bJ == bK) != 0 {
		goto bq
	}
	bL = aq
br:
	fF = m.G1
	if fF == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fP = m.G1
	if fP == 1 {
		p = Q
		q = R
		r = ap
		s = g
		t = P
		u = f
		v = 5
		goto a
	}
	bO = bN
	goto S
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bH)))
	fs = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aq = fr
	bI = fs
	goto bl
bt:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = 0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aq
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = as
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 8
	bN = 0
	goto m
bm:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bJ = fz
	goto bn
bo:
	fB = m.G0
	ar = fB - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar))) = Q
	as = ar
	goto bp
bq:
	m.StepsLeft = b - 1
	fD = Fn1416(m, 2, as)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bt
	}
	bL = fD
	goto br
bs:
	m.G0 = as + 16
	bN = bL
	goto m
T:
	m.G0 = e + 16
	m.StepsLeft = b
	return S
U:
	m.StepsLeft = b - 1
	Fn2348(m, T, 5)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		p = T
		q = ay
		r = az
		s = aA
		t = aB
		u = aC
		v = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var u, Z, aa, ab, ac, ad, d, ae, af, ag, ah, ai, aj, ak, i, j int32
	var g, h, n, k, z, al, am, an, ao, ap, aq, ar, v, as, o, A int32
	var at, B, au, p, av, C, aw, ax, b, ay, D, w, E, az, aA, F int32
	var G, H, I, J, q, aB, aC, r, aD, aE, K, aF, c, aG, L, N int32
	var aH, aI, l, aJ, aK, aL, O, P, Q, R, aM, aN, aO, aP, aQ, aR int32
	var e, aS, aT, aU int32
	var S, aV, aW, x, y, aX, aY, s, t, T, U, V, W, aZ, a0, X int64
	var Y int64
	u = 0
	S = 0
	Z = m.G1
	if Z == 2 {
		goto c
	}
	i = l0
	j = l1
	g = l2
	h = l3
	n = l4
	k = l5
	z = u
	x = S
	y = S
d:
	al = m.G1
	if al == 2 {
		goto e
	}
	v = u
f:
	as = m.G1
	if as == 0 {
		goto g
	}
	o = z
	A = u
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	p = o
	s = x
	t = y
j:
	av = m.G1
	C = 0
	if base.B2i32(av == C)|base.B2i32(v == C) != 0 {
		goto k
	}
	b = p
l:
	ay = m.G1
	if ay == 0 {
		goto m
	}
	G = g
	H = h
n:
	I = G
	J = H
	q = b
	U = s
	V = t
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	r = I
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(v == 1) != 0 {
		goto r
	}
	c = r
s:
	aG = m.G1
	if aG == 0 {
		goto t
	}
u:
	l = c
v:
	aJ = m.G1
	if aJ == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 44
	ad = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aV = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aW = *(*int64)(unsafe.Add(a, uint32(d)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = ae
	j = ak
	g = af
	h = ag
	n = ah
	k = ai
	z = aj
	x = aV
	y = aW
	goto d
a:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = R
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = Y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 44
	m.StepsLeft = f
	return 0
e:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto f
g:
	o = j
	A = base.B2i32(g == 0)
	goto h
i:
	if A != 0 {
		I = g
		J = h
		q = o
		U = x
		V = y
		goto o
	}
	aX = *(*int64)(unsafe.Add(a, uint32(o+4)))
	if h != 0 {
		goto x
	}
	B = g
y:
	aY = *(*int64)(unsafe.Add(a, uint32(B+12)))
	au = *(*int32)(unsafe.Add(a, uint32(i+204)))
	p = au
	s = aX
	t = aY
	goto j
x:
	B = h
	goto y
k:
	m.StepsLeft = f - 1
	aw = Fn4221(m, p, 19, 36)
	a = m.M
	f = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		O = g
		P = h
		Q = p
		X = s
		Y = t
		R = 0
		goto a
	}
	b = aw
	goto l
m:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = T
	*(*int64)(unsafe.Add(a, uint32(b+12))) = T
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 4864
	*(*int64)(unsafe.Add(a, uint32(b+12))) = t
	D = 4
	*(*int64)(unsafe.Add(a, uint32(b+D))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = h
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	w = i + 208
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = E
	*(*int32)(unsafe.Add(a, uint32(w))) = E + 1
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(g+D)))
	F = az&32767 | aA<<15
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	G = F
	H = w
	goto n
p:
	if n != 0 {
		aC = *(*int32)(unsafe.Add(a, uint32(i+204)))
		r = aC
		goto q
	}
	l = q
	goto v
r:
	m.StepsLeft = f - 1
	aE = Fn4221(m, r, 21, 32)
	a = m.M
	f = m.StepsLeft
	K = 1
	aF = m.G1
	if aF == K {
		O = r
		P = J
		Q = q
		X = U
		Y = V
		R = K
		goto a
	}
	c = aE
	goto s
t:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = W
	*(*int64)(unsafe.Add(a, uint32(c+12))) = W
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 5376
	aZ = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(c+4))) = a0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = n
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	L = i + 208
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = N
	*(*int32)(unsafe.Add(a, uint32(L))) = N + 1
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aH&32767 | aI<<15
	goto u
w:
	if j == 0 {
		goto b
	}
	if l == 0 {
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aK&32767 | aL&-32768
b:
	m.StepsLeft = f
	return l
}
func Fn4612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bk, bl, bm, bn, bo, p, bp, bq, br, bs, bt, bu, f, n, T int32
	var aq, ar, A, bv, bw, bx, by, bz, bA, bB, t, bC, as, at, U, u int32
	var bD, au, bE, av, k, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, bS, c, v, V, B, W, aw, ax, ay, X, bT, bU, bV int32
	var bW, bX, bY, bZ, Y, b0, b1, az, b2, b3, b4, aA, aB, b5, b6, C int32
	var D, Z, aa, b7, aC, b8, b9, aD, ca, aE, cb, cc, aF, cd, ce, cf int32
	var E, ab, ac, ad, cg, ch, aG, ci, aH, cj, aI, aJ, aK, aL, aM, ck int32
	var cl, cm, cn, co, cp, h, cq, cr, cs, ct, cu, cv, cw, aN, l, F int32
	var cx, G, w, cy, cz, ae, cA, cB, cC, cD, cE, aO, cF, cG, aP, aQ int32
	var cH, cI, cJ, cK, cL, cM, cN, aR, cO, cP, aS, cQ, aT, H, x, cR int32
	var cS, aU, cT, cU, cV, cW, cX, cY, cZ, c0, c1, aV, c2, c3, c4, aW int32
	var aX, c5, aY, y, c6, c7, o, c8, c9, da, db, dc, i, dd, de, df int32
	var dg, dh, di, dj, dk, dl, d, z, af, I, ag, aZ, a0, a1, ah, dm int32
	var dn, do, dp, dq, dr, ds, ai, dt, du, a2, dv, dw, dx, a3, a4, dy int32
	var dz, J, K, aj, ak, dA, a5, dB, dC, a6, dD, a7, dE, dF, a8, dG int32
	var dH, dI, L, al, am, an, dJ, dK, a9, dL, ba, dM, bb, bc, bd, be int32
	var bf, dN, dO, dP, dQ, dR, dS, j, dT, dU, dV, dW, dX, bg, bh, dY int32
	var dZ, ao, d0, ap, q, d1, d2, d3, d4, N, d5, d6, d7, e, d8, O int32
	var d9, ea, bi, eb, ec, P, Q, R, S, ed, ee, ef, eg, eh, ei, r int32
	var ej, ek, el int32
	var bj int64
	s = 0
	bk = m.G1
	if bk == 2 {
		goto j
	}
	f = l0
	n = l1
	T = s
	aq = s
	ar = s
	A = s
k:
	bv = m.G1
	if bv == 2 {
		goto l
	}
	t = s
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	U = aq
	u = ar
o:
	bD = m.G1
	if n != 0 {
		goto p
	}
	au = 1
q:
	if au != 0 {
		goto r
	}
s:
	cv = m.G1
	if cv == 0 {
		goto t
	}
	l = T
	F = U
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	G = F
	w = A
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	aY = G
A:
	y = aY
c:
	c6 = m.G1
	if c6 == 0 {
		goto B
	}
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(t == 2) != 0 {
		goto D
	}
E:
	dX = m.G1
	if dX == 0 {
		goto a
	}
	bg = y
	bh = w
F:
	dY = m.G1
	if dY == 0 {
		goto G
	}
	ap = l
	q = bg
H:
	d1 = m.G1
	if d1 == 0 {
		goto I
	}
	N = ap
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(t == 3) != 0 {
		goto K
	}
	e = N
L:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
N:
	O = e
d:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
a:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 24
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = bp
	n = bu
	T = bq
	aq = br
	ar = bs
	A = bt
	goto k
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = S
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = R
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	m.StepsLeft = b
	return 0
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	t = bB
	goto m
n:
	as = m.G0
	at = as - 16
	m.G0 = at
	U = as
	u = at
	goto o
p:
	au = bD
	goto q
r:
	bE = m.G1
	av = 0
	if base.B2i32(bE == av)|base.B2i32(t == av) != 0 {
		goto Q
	}
R:
	cu = m.G1
	if cu == 0 {
		goto a
	}
	goto s
Q:
	k = 0
	bF = m.G1
	if bF == 2 {
		goto S
	}
	c = f
	v = k
	V = 16866448
	B = k
	W = k
	aw = k
	ax = k
	ay = k
	X = k
T:
	bT = m.G1
	if bT == 2 {
		goto U
	}
	Y = k
V:
	b0 = m.G1
	if b0 == 0 {
		goto W
	}
	C = v
	D = aw
	Z = ax
	aa = ay
X:
	b7 = m.G1
	aC = 0
	if base.B2i32(b7 == aC)|base.B2i32(Y == aC) != 0 {
		goto Y
	}
	aD = C
Z:
	ca = m.G1
	if ca == 0 {
		goto aa
	}
	E = c
	ab = aD
	ac = W
	ad = X
ab:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(Y == 1) != 0 {
		goto ac
	}
	aH = E
ad:
	cj = m.G1
	if cj == 0 {
		goto ae
	}
e:
	ct = m.G1
	if ct == 1 {
		P = T
		Q = U
		R = A
		S = 0
		goto b
	}
	goto R
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 36
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bK
	v = bS
	V = bL
	B = bM
	W = bN
	aw = bO
	ax = bP
	ay = bQ
	X = bR
	goto T
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aM
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aL
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 36
	goto e
U:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	Y = bZ
	goto V
W:
	b1 = m.G0
	az = b1 - 16
	m.G0 = az
	if v != 0 {
		goto af
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aA = b3 - b4
	aB = c + 144
ag:
	b5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	b6 = *(*int32)(unsafe.Add(a, uint32(c+180)))
	C = b6
	D = az
	Z = aA
	aa = b5
	goto X
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = b2
	aB = v + 8
	goto ag
Y:
	m.StepsLeft = b - 1
	b8 = Fn3384(m, C)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		aI = c
		aJ = C
		aK = W
		aL = X
		aM = 0
		goto f
	}
	aD = b8
	goto Z
aa:
	aE = c + 240
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	cc = cb | 4096
	*(*uint16)(unsafe.Add(a, uint32(aE))) = uint16(cc)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	aF = c + 260
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	ce = *(*int32)(unsafe.Add(a, uint32(c+152)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+156)))
	E = cf
	ab = aF
	ac = cd
	ad = ce
	goto ab
ac:
	m.StepsLeft = b - 1
	ch = Fn2344(m, ac, ad, aa, Z, E, V, B)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ci = m.G1
	if ci == aG {
		aI = E
		aJ = ab
		aK = ac
		aL = ad
		aM = aG
		goto f
	}
	aH = ch
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH
	m.G0 = D + 16
	goto e
t:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = int32(uint32(cw)>>8) & 127
	l = aN
	F = base.B2i32(uint32(aN-14) < 3)
	goto u
v:
	if F != 0 {
		bg = F
		bh = A
		goto F
	}
	G = 16897772
	w = l - 113
	goto w
x:
	switch w {
	case 0:
		y = G
		goto c
	case 1:
		goto ah
	default:
	}
	goto y
ah:
	y = 16894198
	goto c
z:
	ae = 0
	cA = m.G1
	if cA == 2 {
		goto ai
	}
	aP = ae
	aQ = ae
aj:
	cH = m.G1
	if cH == 2 {
		goto ak
	}
	aR = ae
al:
	cO = m.G1
	if cO == 0 {
		goto am
	}
	H = aP
	x = aQ
an:
	cR = m.G1
	if cR == 0 {
		goto ao
	}
ap:
	cS = m.G1
	aU = 0
	if base.B2i32(cS == aU)|base.B2i32(aR == aU) != 0 {
		goto aq
	}
ar:
	cU = m.G1
	if cU == 0 {
		goto as
	}
at:
	cV = m.G1
	if cV == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = 1
	c5 = m.G1
	if c5 == aX {
		P = l
		Q = G
		R = w
		S = aX
		goto b
	}
	aY = aW
	goto A
ai:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(aO)))
	cG = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = cG
	aQ = cF
	goto aj
av:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = x
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = H
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 8
	aW = 0
	goto g
ak:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aR = cN
	goto al
am:
	cP = m.G0
	aS = cP - 16
	m.G0 = aS
	if uint32(l) <= 111 {
		goto aw
	}
	aT = 0
ax:
	H = aT
	x = aS
	goto an
aw:
	cQ = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[63])))
	aT = cQ
	goto ax
ao:
	if H != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2365(m, 16884778, x)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto av
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.G0 = x + 16
	aW = H
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(u))) = y
	goto C
D:
	o = 0
	c8 = m.G1
	if c8 == 2 {
		goto ay
	}
	d = f
	z = o
	af = 16809023
	I = u
	ag = o
	aZ = o
	a0 = o
	a1 = o
	ah = o
az:
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	ai = o
aB:
	dt = m.G1
	if dt == 0 {
		goto aC
	}
	J = z
	K = aZ
	aj = a0
	ak = a1
aD:
	dA = m.G1
	a5 = 0
	if base.B2i32(dA == a5)|base.B2i32(ai == a5) != 0 {
		goto aE
	}
	a6 = J
aF:
	dD = m.G1
	if dD == 0 {
		goto aG
	}
	L = d
	al = a6
	am = ag
	an = ah
aH:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ai == 1) != 0 {
		goto aI
	}
	ba = L
aJ:
	dM = m.G1
	if dM == 0 {
		goto aK
	}
h:
	dW = m.G1
	if dW == 1 {
		P = l
		Q = y
		R = w
		S = 2
		goto b
	}
	goto E
ay:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 36
	dc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	de = *(*int32)(unsafe.Add(a, uint32(i)+8))
	df = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	di = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = dd
	z = dl
	af = de
	I = df
	ag = dg
	aZ = dh
	a0 = di
	a1 = dj
	ah = dk
	goto az
i:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = bf
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = be
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 36
	goto h
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	ai = ds
	goto aB
aC:
	du = m.G0
	a2 = du - 16
	m.G0 = a2
	if z != 0 {
		goto aL
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d+40)))
	dx = *(*int32)(unsafe.Add(a, uint32(d+36)))
	a3 = dw - dx
	a4 = d + 144
aM:
	dy = *(*int32)(unsafe.Add(a, uint32(a4)))
	dz = *(*int32)(unsafe.Add(a, uint32(d+180)))
	J = dz
	K = a2
	aj = a3
	ak = dy
	goto aD
aL:
	dv = *(*int32)(unsafe.Add(a, uint32(z+12)))
	a3 = dv
	a4 = z + 8
	goto aM
aE:
	m.StepsLeft = b - 1
	dB = Fn3384(m, J)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		bb = d
		bc = J
		bd = ag
		be = ah
		bf = 0
		goto i
	}
	a6 = dB
	goto aF
aG:
	a7 = d + 240
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	dF = dE | 4096
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(dF)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	a8 = d + 260
	dG = *(*int32)(unsafe.Add(a, uint32(a8)))
	dH = *(*int32)(unsafe.Add(a, uint32(d+152)))
	dI = *(*int32)(unsafe.Add(a, uint32(d+156)))
	L = dI
	al = a8
	am = dG
	an = dH
	goto aH
aI:
	m.StepsLeft = b - 1
	dK = Fn2344(m, am, an, ak, aj, L, af, I)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dL = m.G1
	if dL == a9 {
		bb = L
		bc = al
		bd = am
		be = an
		bf = a9
		goto i
	}
	ba = dK
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(al))) = ba
	m.G0 = K + 16
	goto h
G:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(f+224))))
	if dZ&1 != 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(f+168)))
	if ao == 0 {
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	ap = d0
	q = ao
	goto H
I:
	if ap == 0 {
		goto aN
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(f+172)))
	d3 = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if d2 <= d3 {
		goto aO
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(f+204)))
	N = d4
	goto J
aN:
	O = q
	goto d
aO:
	O = q
	goto d
K:
	m.StepsLeft = b - 1
	d6 = Fn4221(m, N, 114, 56)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		P = N
		Q = q
		R = bh
		S = 3
		goto b
	}
	e = d6
	goto L
M:
	bj = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = bj
	*(*int64)(unsafe.Add(a, uint32(e+12))) = bj
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 29184
	*(*int32)(unsafe.Add(a, uint32(e+48))) = q
	*(*int32)(unsafe.Add(a, uint32(e+28))) = e
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+168))) = e
	goto N
O:
	ea = *(*int32)(unsafe.Add(a, uint32(f+172)))
	*(*int32)(unsafe.Add(a, uint32(O+52))) = ea
	bi = O + 28
	eb = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = n
	*(*int32)(unsafe.Add(a, uint32(eb+24))) = n
	goto a
P:
	m.G0 = u + 16
	m.StepsLeft = b
	return n
}
func Fn4772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aQ, aR, aS, aT, aU, c, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var i, d, F, ad, ae, af, ag, ah, ai, a4, a5, a6, a7, a8, a9, ba int32
	var r, bb, bc, n, s, bd, aj, G, be, H, ak, I, al, bf, t, bg int32
	var J, bh, bi, am, bj, an, bk, ao, u, ap, bl, bm, aq, ar, bn, bo int32
	var K, bp, as, k, at, L, j, N, O, P, Q, bq, br, bs, o, bt int32
	var au, R, bu, av, bv, bw, bx, v, by, bz, bA, bB, bC, bD, aw, bE int32
	var bF, w, S, bG, bH, bI, bJ, bK, bL, bM, bN, ax, bO, bP, ay, bQ int32
	var bR, bS, bT, bU, bV, bW, az, bX, bY, bZ, aA, aB, b0, p, b1, b2 int32
	var b3, T, b4, aC, aD, U, V, b5, x, b6, b7, b8, b9, ca, g, cb int32
	var cc, cd, ce, cf, cg, ch, ci, q, l, y, z, A, B, W, aE, cj int32
	var ck, cl, cm, cn, co, cp, X, cq, cr, C, aF, cs, ct, cu, aG, cv int32
	var D, aH, aI, cw, aJ, aK, cx, cy, Y, cz, E, cA, cB, aL, cC, aM int32
	var cD, aN, aO, cE, cF, cG, cH, cI, cJ, h, cK, cL, cM, Z, cN, aP int32
	var cO, aa, ab, ac, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	i = l0
	d = l1
	F = l2
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
h:
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	r = f
j:
	bb = m.G1
	if bb == 0 {
		goto k
	}
	k = d
	at = f
	L = ad
	j = ae
	N = af
	O = ag
	P = ah
	Q = ai
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	o = N
n:
	bt = m.G1
	if o != 0 {
		goto o
	}
	au = 1
p:
	R = 0
	bu = m.G1
	if base.B2i32(bu == R)|base.B2i32(r == R) != 0 {
		goto q
	}
	av = R
r:
	if av != 0 {
		goto s
	}
t:
	bw = m.G1
	if bw == 0 {
		goto u
	}
	v = k
v:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	p = v
x:
	b1 = m.G1
	if b1 == 0 {
		goto y
	}
	aC = p
	aD = o
z:
	U = aC
	V = aD
A:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
	aP = U
C:
	cO = m.G1
	if cO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	i = aV
	d = aW
	F = aX
	ad = a3
	ae = aY
	af = aZ
	ag = a0
	ah = a1
	ai = a2
	goto h
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ac
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = L
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 36
	m.StepsLeft = b
	return 0
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	r = ba
	goto j
k:
	bc = m.G0
	n = bc - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = i
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s&8192 != 0 {
		goto E
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = bd
F:
	if s&2048 != 0 {
		goto G
	}
	G = 0
	be = m.G0
	H = be - 16
	m.G0 = H
	ak = *(*int32)(unsafe.Add(a, _consts[22]))
	if ak == G {
		goto H
	}
	t = ak
I:
	if t != 0 {
		goto J
	}
K:
	J = t
c:
	m.StepsLeft = b - 1
	bh = Fn2800(m, J)
	a = m.M
	b = m.StepsLeft
	am = bh
L:
	m.StepsLeft = b - 1
	Fn2895(m, am, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = H + 16
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	an = bj
M:
	if an&8192 != 0 {
		goto N
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ao = bk
O:
	u = i + 20
	ap = i + 16
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bl&1 == 0 {
		goto P
	}
	aq = u
Q:
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bn&1 == 0 {
		goto R
	}
	K = u
S:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	as = 0
	k = K
	at = base.B2i32(bp&8 == as)
	L = ar
	j = n
	N = as
	O = aq
	P = aj
	Q = ao
	goto l
E:
	aj = int32(uint32(s)>>15) & 127
	goto F
G:
	an = s
	goto M
T:
	bi = *(*int32)(unsafe.Add(a, uint32(t+328)))
	am = bi
	goto L
H:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = I
	if I == 0 {
		J = G
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+28)))
	if al == 0 {
		J = G
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(al+12)))
	t = bf
	goto I
J:
	bg = *(*int32)(unsafe.Add(a, _consts[26]))
	if bg == 0 {
		goto T
	}
	goto K
N:
	ao = d + 12
	goto O
P:
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	aq = bm
	goto Q
R:
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	K = bo
	goto S
m:
	if at != 0 {
		U = k
		V = N
		goto A
	}
	br = *(*int32)(unsafe.Add(a, uint32(k+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	o = bs & 64
	goto n
o:
	au = bt
	goto p
q:
	av = au
	goto r
s:
	m.StepsLeft = b - 1
	Fn4760(m, i, k)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		aa = k
		ab = o
		ac = 0
		goto a
	}
	goto t
u:
	bx = *(*int32)(unsafe.Add(a, _consts[64]))
	v = bx
	goto v
w:
	bz = m.G1
	if bz == 2 {
		goto U
	}
	w = i
	S = v
V:
	bG = m.G1
	bH = m.G1
	if bH == 2 {
		goto W
	}
	ax = 0
X:
	if base.B2i32(bG == 0)|base.B2i32(ax == 0) != 0 {
		goto Y
	}
	ay = w
Z:
	bQ = m.G1
	if bQ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = 1
	b0 = m.G1
	if b0 == aB {
		aa = v
		ab = o
		ac = aB
		goto a
	}
	p = aA
	goto x
U:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(aw)))
	bF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	w = bE
	S = bF
	goto V
ab:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(az))) = w
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = S
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aA = 0
	goto d
W:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ax = bN
	goto X
Y:
	m.StepsLeft = b - 1
	bO = Fn6838(m, w, S, 2)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto ab
	}
	ay = bO
	goto Z
aa:
	aA = ay
	goto d
y:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if b2&32 != 0 {
		goto ac
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p+20)))
	T = b3
ad:
	b4 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	aC = T
	aD = b4
	goto z
ac:
	T = p + 12
	goto ad
B:
	x = 0
	b6 = m.G1
	if b6 == 2 {
		goto ae
	}
	q = L
	l = O
	y = P
	z = Q
	A = F
	B = x
	W = V
	aE = x
af:
	cj = m.G1
	if cj == 2 {
		goto ag
	}
	X = x
ah:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto ai
	}
	C = l
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if aF != 3 {
		goto ak
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C+4)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+20)))
	C = cu
	goto aj
b:
	cN = m.G1
	if cN == 1 {
		aa = U
		ab = V
		ac = 2
		goto a
	}
	aP = Z
	goto C
ae:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 32
	ca = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(g)))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+28))
	q = cb
	l = cc
	y = cd
	z = ce
	A = cf
	B = cg
	W = ch
	aE = ci
	goto af
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aO
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 32
	Z = 0
	goto b
ag:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	X = cp
	goto ah
ai:
	D = aE
	aH = x
al:
	if aH != 0 {
		goto am
	}
	aI = 1
an:
	if aI != 0 {
		goto ao
	}
	E = q
ap:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
	aM = E
ar:
	cD = m.G1
	if cD == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	D = aG
	aH = base.B2i32(cv&1 == 0)
	goto al
at:
	aG = 10
	goto f
ak:
	if aF == 2 {
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aG = cs
	goto f
am:
	aI = cq
	goto an
ao:
	cw = m.G1
	aJ = 0
	if base.B2i32(cw == aJ)|base.B2i32(X == aJ) != 0 {
		goto au
	}
	Y = q
av:
	cz = m.G1
	if cz == 0 {
		goto aw
	}
	E = Y
	goto ap
au:
	aK = 0
	m.StepsLeft = b - 1
	cx = Fn7192(m, q, l, D, y, z, A, B, aK)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aN = q
		aO = aK
		goto e
	}
	Y = cx
	goto av
aw:
	Z = Y
	goto b
aq:
	m.StepsLeft = b - 1
	cB = Fn7193(m, E, l, D, y, z, A, B, W)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cC = m.G1
	if cC == aL {
		aN = E
		aO = aL
		goto e
	}
	aM = cB
	goto ar
as:
	Z = aM
	goto b
D:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = j + 4
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
}
func Fn4783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aB, aC, aD, aE, aF, d, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, g, O, c, e, P, q, ah, ai, aj, r, aQ, aR, aS, aT, aU int32
	var aV, aW, n, aX, aY, Q, ak, o, R, D, aZ, a0, al, am, S, h int32
	var i, a1, E, T, U, a2, an, a3, a4, ao, a5, ap, a6, F, G, aq int32
	var H, a7, a8, I, J, K, a9, ba, bb, bc, bd, be, j, bf, bg, bh int32
	var bi, bj, bk, bl, L, V, W, X, Y, Z, aa, bm, bn, bo, bp, bq int32
	var br, bs, bt, ar, bu, bv, as, bw, bx, by, bz, bA, bB, bC, k, bD int32
	var bE, bF, at, au, bG, ab, bH, p, s, t, u, v, bI, bJ, bK, ac int32
	var ad, ae, af, ag, bL, bM, N, bN, bO, bP, av, aw, ax, ay, az, aA int32
	var bQ, bR, bS, w, x, y, z, A, B, C, bT, bU, bV, bW, bX, bY int32
	var f, bZ, b0, b1 int32
	l = 0
	aB = m.G1
	if aB == 2 {
		goto d
	}
	g = l0
	O = l1
	c = l2
	e = l3
	P = l4
	q = l
	ah = l
	ai = l
	aj = l
	r = l
e:
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	n = l
g:
	aX = m.G1
	if aX == 0 {
		goto h
	}
	o = ah
	R = ai
	D = aj
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	S = q
	h = o
	i = r
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	U = S
m:
	a2 = m.G1
	an = 0
	if base.B2i32(a2 == an)|base.B2i32(n == an) != 0 {
		goto n
	}
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	ao = U
q:
	a5 = m.G1
	if a5 == 0 {
		goto r
	}
	I = c
	J = e
	K = ao
s:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(n == 1) != 0 {
		goto t
	}
	ab = I
u:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	p = ab
	s = J
	t = K
	u = h
	v = i
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	bK = m.G1
	if bK == 0 {
		goto y
	}
	ac = p
	ad = s
	ae = t
	af = u
	ag = v
z:
	bL = m.G1
	if bL == 0 {
		goto A
	}
	N = g
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
D:
	bP = m.G1
	if bP == 0 {
		goto E
	}
	av = N
	aw = ac
	ax = ad
	ay = ae
	az = af
	aA = ag
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(n == 4) != 0 {
		goto G
	}
H:
	bS = m.G1
	if bS == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 40
	aF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = aG
	O = aP
	c = aH
	e = aI
	P = aJ
	q = aK
	ah = aL
	ai = aM
	aj = aN
	r = aO
	goto e
a:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = C
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 40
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
	n = aW
	goto g
h:
	aY = m.G0
	Q = aY - 16
	m.G0 = Q
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ak
	o = base.B2i32(c == 0)
	R = Q
	D = ak
	goto i
j:
	if o != 0 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	if c&3 != 0 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 12 {
		p = c
		s = e
		t = q
		u = o
		v = r
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c+16)))
	am = al & -2
	S = am
	h = am
	i = al
	goto k
l:
	E = S
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 17997600 {
		ao = E
		goto q
	}
	T = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if T != 0 {
		E = T
		goto J
	}
	U = T
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, h, 17997600)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		w = g
		x = c
		y = e
		z = U
		A = h
		B = i
		C = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ap = c + 20
	if i&1 == 0 {
		goto K
	}
	F = ap
L:
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 10 {
		ac = F
		ad = e
		ae = G
		af = h
		ag = i
		goto z
	}
	if e != 2 {
		goto M
	}
	aq = 0
N:
	*(*int32)(unsafe.Add(a, uint32(D+80))) = aq
	H = *(*int32)(unsafe.Add(a, uint32(F+16)))
	a7 = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if a7 == 0 {
		av = g
		aw = H
		ax = e
		ay = G
		az = h
		aA = i
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H+12)))
	I = H
	J = a8
	K = G
	goto s
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	F = a6
	goto L
M:
	aq = e
	goto N
t:
	ba = m.G1
	if ba == 2 {
		goto O
	}
	L = D
	V = K
	W = J
	X = g
	Y = O
	Z = I
	aa = P
P:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto Q
	}
	ar = 0
R:
	if base.B2i32(bm == 0)|base.B2i32(ar == 0) != 0 {
		goto S
	}
	as = L
T:
	bw = m.G1
	if bw == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	au = 1
	bG = m.G1
	if bG == au {
		w = g
		x = I
		y = J
		z = K
		A = h
		B = i
		C = au
		goto a
	}
	ab = at
	goto u
O:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	bg = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+24))
	L = bf
	V = bg
	W = bh
	X = bi
	Y = bj
	Z = bk
	aa = bl
	goto P
V:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aa
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 28
	at = 0
	goto c
Q:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ar = bt
	goto R
S:
	m.StepsLeft = b - 1
	bu = Fn6996(m, L, V, W, X, Y, Z, aa)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto V
	}
	as = bu
	goto T
U:
	at = as
	goto c
v:
	m.G0 = R + 16
	m.StepsLeft = b
	return ab
w:
	m.StepsLeft = b - 1
	Fn2372(m, p, 16872902)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		w = g
		x = p
		y = s
		z = t
		A = u
		B = v
		C = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bM = *(*int32)(unsafe.Add(a, _consts[57]))
	N = bM
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, N, 16784762, 0)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		w = N
		x = ac
		y = ad
		z = ae
		A = af
		B = ag
		C = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	m.StepsLeft = b - 1
	Fn2365(m, 16926046, 0)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		w = av
		x = aw
		y = ax
		z = ay
		A = az
		B = aA
		C = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, aY, al, l int32
	var j, x, y, am, an, aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, ao int32
	var a8, a9, P, ba, ap, d, c, Q, h, bb, bc, bd, z, aq, be, ar int32
	var R, as, bf, bg, n, bh, at, S, bi, bj, bk, bl, bm, e, bn, bo int32
	var bp, bq, br, bs, bt, bu, T, U, V, W, A, X, au, av, bv, bw int32
	var bx, by, bz, bA, bB, aw, bC, bD, B, o, bE, bF, ax, C, Y, Z int32
	var aa, bG, ay, bH, bI, az, bJ, bK, bL, bM, bN, bO, bP, f, bQ, bR int32
	var bS, aA, bT, ab, bU, D, aB, bV, bW, aC, ac, aD, bX, bY, E, bZ int32
	var b0, aE, b1, aF, F, p, b2, q, b3, b4, b5, G, ad, H, I, ae int32
	var b6, b7, b8, b9, ca, cb, J, cc, cd, ce, cf, K, af, ag, ah, cg int32
	var ch, ci, cj, ck, cl, cm, cn, aG, aH, co, cp, aI, cq, cr, cs, ct int32
	var cu, cv, cw, L, cx, cy, cz, aJ, cA, ai, cB, N, r, aj, cC, cD int32
	var aK, cE, cF, ak, cG, cH, cI, aL, aM, cJ, s, t, u, v, w, cK int32
	var cL, cM, cN, cO, cP, i, cQ, cR, cS int32
	O = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	al = l0
	l = l1
	j = l2
	x = l3
	y = l4
	am = O
	an = O
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = O
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	d = al
	c = l
	Q = am
	h = an
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	n = Q
m:
	bh = m.G1
	at = 0
	if base.B2i32(bh == at)|base.B2i32(k == at) != 0 {
		goto n
	}
	ab = d
o:
	bU = m.G1
	if bU == 0 {
		F = ab
		p = n
		goto p
	}
	D = ab
	aB = n
q:
	bV = m.G1
	if bV == 0 {
		goto r
	}
	E = aB
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 1) != 0 {
		goto t
	}
	aF = D
u:
	F = aF
	p = E
p:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	q = j
w:
	b3 = m.G1
	if b3 == 0 {
		goto x
	}
	I = F
	ae = p
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	ai = c
A:
	cB = m.G1
	if cB == 0 {
		aM = ai
		goto B
	}
	N = I
	r = ai
	aj = ae
C:
	cC = m.G1
	if cC == 0 {
		goto D
	}
E:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(k == 3) != 0 {
		goto F
	}
	ak = N
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(k == 4) != 0 {
		goto H
	}
	aL = r
I:
	aM = aL
B:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	al = aS
	l = aY
	j = aT
	x = aU
	y = aV
	am = aW
	an = aX
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = w
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = h
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 28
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
	k = a5
	goto i
j:
	a7 = m.G0
	ao = a7 - 16
	m.G0 = ao
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if a8&32 != 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l+20)))
	P = a9
L:
	ba = *(*int32)(unsafe.Add(a, uint32(P)))
	ap = *(*int32)(unsafe.Add(a, uint32(P+4)))
	d = ap
	c = ba
	Q = base.B2i32(ap == 0)
	h = ao
	goto k
K:
	P = l + 12
	goto L
l:
	if Q != 0 {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&31 != 12 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = bd & -2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17997472 {
		D = d
		aB = z
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if aq != 0 {
		z = aq
		goto M
	}
b:
	be = m.G0
	ar = 16
	R = be - ar
	m.G0 = R
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = as
	bf = *(*int32)(unsafe.Add(a, uint32(as+8)))
	m.StepsLeft = b - 1
	bg = Fn6940(m, bf)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + ar
	n = base.B2i32(bg != 0)
	goto m
n:
	S = 0
	bi = m.G1
	if bi == 2 {
		goto N
	}
	T = d
	U = 3569
	V = j
	W = x
	A = y
	X = n
	au = S
	av = S
O:
	bv = m.G1
	if bv == 2 {
		goto P
	}
	aw = S
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
	C = A
	Y = X
	Z = au
	aa = av
S:
	bG = m.G1
	ay = 0
	if base.B2i32(bG == ay)|base.B2i32(aw == ay) != 0 {
		goto T
	}
	az = C
U:
	bJ = m.G1
	if bJ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bT = m.G1
	if bT == 1 {
		s = d
		t = c
		u = j
		v = n
		w = 0
		goto a
	}
	ab = aA
	goto o
N:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 32
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	br = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = bn
	U = bo
	V = bp
	W = bq
	A = br
	X = bs
	au = bu
	av = bt
	goto O
W:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Z
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 32
	aA = 0
	goto d
P:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aw = bB
	goto Q
R:
	bD = m.G0
	B = bD - 16
	m.G0 = B
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if A != 2 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = o
	bE = *(*int32)(unsafe.Add(a, uint32(o+8)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	if X != 0 {
		goto Z
	}
	ax = 0
aa:
	C = o
	Y = ax
	Z = bF
	aa = B
	goto S
X:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(o+80))) = A
	goto Y
Z:
	ax = 3
	goto aa
T:
	m.StepsLeft = b - 1
	bH = Fn7121(m, C, T, U, V, W, Y, Z)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto W
	}
	az = bH
	goto U
V:
	m.G0 = aa + 16
	aA = az
	goto d
r:
	bW = m.G0
	aC = 16
	ac = bW - aC
	m.G0 = ac
	aD = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aD
	bX = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	bY = Fn6940(m, bX)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aC
	E = base.B2i32(bY != 0)
	goto s
t:
	m.StepsLeft = b - 1
	b0 = Fn4774(m, D, j, x, y, E)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b1 = m.G1
	if b1 == aE {
		s = D
		t = c
		u = j
		v = E
		w = aE
		goto a
	}
	aF = b0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	q = base.B2i32(c == 0)
	goto w
x:
	if q != 0 {
		H = p
		goto c
	}
	if c&3 != 0 {
		H = p
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b4&31 != 12 {
		H = p
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	G = b5 & -2
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 17997472 {
		N = F
		r = c
		aj = G
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if ad != 0 {
		G = ad
		goto ab
	}
	H = ad
c:
	I = h + 12
	ae = H
	goto y
z:
	b7 = m.G1
	if b7 == 2 {
		goto ac
	}
	K = c
	af = 3569
	ag = 1
	ah = I
ad:
	cg = m.G1
	ch = m.G1
	if ch == 2 {
		goto ae
	}
	aG = 0
af:
	if base.B2i32(cg == 0)|base.B2i32(aG == 0) != 0 {
		goto ag
	}
	aI = K
ah:
	cq = m.G1
	if cq == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cA = m.G1
	if cA == 1 {
		s = I
		t = c
		u = q
		v = ae
		w = 2
		goto a
	}
	ai = aJ
	goto A
ac:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(J)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cc
	af = cd
	ag = ce
	ah = cf
	goto ad
aj:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ah
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	aJ = 0
	goto e
ae:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aG = cn
	goto af
ag:
	aH = 1
	m.StepsLeft = b - 1
	co = Fn7002(m, K, af, ag, ah, aH)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aH {
		goto aj
	}
	aI = co
	goto ah
ai:
	aJ = aI
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	goto E
F:
	aK = 1
	m.StepsLeft = b - 1
	cE = Fn1416(m, aK, h)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == aK {
		s = N
		t = r
		u = q
		v = aj
		w = 3
		goto a
	}
	ak = cE
	goto G
H:
	m.StepsLeft = b - 1
	cH = Fn4772(m, r, ak, 0)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		s = ak
		t = r
		u = q
		v = aj
		w = 4
		goto a
	}
	aL = cH
	goto I
J:
	m.G0 = h + 16
	m.StepsLeft = b
	return aM
}
func Fn4870(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bq, br, bs, bt, bu, bv, bw, v, bx, by, bz, bA, bB, bC, bD int32
	var ay, bE, az, bF, bG, w, bH, aA, bI, Z, bJ, aB, bK, bL, x, bM int32
	var aC, bN, bO, bP, bQ, bR, l, bS, bT, bU, bV, bW, aa, ab, aD, ac int32
	var ad, bX, bY, bZ, b0, b1, b2, b3, n, b4, b5, aE, o, b6, aF, ae int32
	var b7, b8, b9, ca, cb, aG, cc, cd, aH, af, ce, cf, cg, ch, ci, cj int32
	var ck, ag, cl, cm, y, cn, aI, co, cp, d, cq, cr, ah, cs, ct, aJ int32
	var cu, cv, cw, aK, aL, aM, cx, cy, cz, cA, cB, cC, aN, cD, cE, cF int32
	var aO, cG, e, cH, aP, aQ, p, aR, ai, cI, aj, cJ, cK, cL, z, A int32
	var h, cM, q, cN, cO, cP, cQ, cR, i, cS, cT, cU, cV, cW, cX, B int32
	var ak, aS, aT, aU, aV, cY, cZ, c0, c1, c2, c3, c4, aW, c5, aX, aY int32
	var c6, aZ, a0, a1, al, a2, C, am, a3, an, c7, c8, a4, f, ao, c9 int32
	var da, db, dc, dd, a5, ap, aq, de, a6, a7, df, dg, dh, ar, a8, a9 int32
	var di, dj, dk, dl, dm, dn, do, dp, j, dq, dr, ds, D, ba, dt, bb int32
	var du, as, dv, E, bc, dw, at, bd, be, F, G, H, dx, dy, dz, au int32
	var dA, av, dB, dC, dD, dE, dF, aw, dG, dH, dI, c, bf, r, dJ, dK int32
	var dL, dM, dN, dO, dP, s, dQ, t, dR, I, J, K, dS, bg, dT, bh int32
	var dU, dV, dW, bi, k, dX, dY, L, bj, dZ, bk, d0, d1, d2, bl, d3 int32
	var N, O, d4, bm, d5, d6, d7, P, Q, d8, d9, ea, R, S, T, eb int32
	var ec, ed, ee, ef, eg, ax, eh, ei, ej, ek, el, U, V, W, X, Y int32
	var em, en, eo, ep, eq, er, u, es, et, eu, bn, ev, bo, ew, ex, ey int32
	var ez, eA, eB, bp, eC, eD, eE, eF, eG int32
	_, _ = ct, df
	g = 0
	bq = m.G1
	if bq == 2 {
		goto k
	}
	v = l0
l:
	bx = m.G1
	if bx == 2 {
		goto m
	}
	ay = g
n:
	bE = m.G1
	if bE == 0 {
		goto o
	}
	x = v
p:
	bM = m.G1
	aC = 0
	if base.B2i32(bM == aC)|base.B2i32(ay == aC) != 0 {
		goto q
	}
	bo = x
r:
	ew = m.G1
	if ew == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	v = bw
	goto l
t:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + bp
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + bp
	m.StepsLeft = b
	return 0
m:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ay = bD
	goto n
o:
	az = v + 20
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if bF&1 == 0 {
		goto u
	}
	w = az
v:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bH == 3 {
		goto w
	}
	aB = w
x:
	bK = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	x = bL
	goto p
u:
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	w = bG
	goto v
w:
	aA = w
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(bI+20)))
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if bJ == 3 {
		aA = Z
		goto y
	}
	aB = Z
	goto x
q:
	bN = m.G1
	if bN == 2 {
		goto z
	}
	aa = x
	ab = g
	aD = g
	ac = g
	ad = g
A:
	bX = m.G1
	if bX == 2 {
		goto B
	}
	n = g
C:
	b4 = m.G1
	if b4 == 0 {
		goto D
	}
	o = aD
E:
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(n == aF) != 0 {
		goto F
	}
	e = ab
G:
	cH = m.G1
	if cH == 0 {
		goto H
	}
	aQ = ac
I:
	p = aa
	aR = aQ
	ai = ad
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cI = m.G1
	if cI == 0 {
		goto K
	}
	z = p
	A = aR
	h = ai
L:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(n == 1) != 0 {
		goto M
	}
	bb = z
N:
	du = m.G1
	if du == 0 {
		goto O
	}
	bd = bb
	be = A
P:
	F = bd
	G = be
	H = h
g:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(n == 2) != 0 {
		goto Q
	}
	au = F
R:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(n == 3) != 0 {
		goto S
	}
T:
	el = m.G1
	if el == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ev = m.G1
	if ev == 1 {
		goto t
	}
	bo = bn
	goto r
z:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aa = bS
	ab = bW
	aD = bT
	ac = bU
	ad = bV
	goto A
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = Y
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(u))) = U
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = X
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	bn = 0
	goto h
B:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	n = b3
	goto C
D:
	b5 = m.G0
	aE = b5 - 16
	m.G0 = aE
	o = aE
	goto E
F:
	ae = 0
	b7 = m.G1
	if b7 == 2 {
		goto V
	}
	aH = ae
	af = ae
W:
	ce = m.G1
	if ce == 2 {
		goto X
	}
	ag = ae
Y:
	cl = m.G1
	if cl == 0 {
		goto Z
	}
	y = aH
aa:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(ag == aI) != 0 {
		goto ab
	}
	d = y
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	ah = af
ae:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ag == 1) != 0 {
		goto af
	}
ag:
	cv = m.G1
	if cv == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		U = aa
		V = ab
		W = ac
		X = ad
		Y = 0
		goto a
	}
	e = aO
	goto G
V:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 8
	cb = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(aG)))
	cd = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aH = cc
	af = cd
	goto W
j:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aM
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aL
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	aO = 0
	goto i
X:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	ag = ck
	goto Y
Z:
	cm = *(*int32)(unsafe.Add(a, _consts[65]))
	y = cm
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn2815(m, y, 8, 40)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		aK = y
		aL = af
		aM = 0
		goto j
	}
	d = co
	goto ac
ad:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cr | 16777216
	ah = d + 16
	goto ae
af:
	m.StepsLeft = b - 1
	ct = Fn5804(m, ah, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cu = m.G1
	if cu == aJ {
		aK = d
		aL = ah
		aM = aJ
		goto j
	}
	goto ag
ah:
	cw = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cw | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	aO = d
	goto i
H:
	aP = e + 4
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = e
	aQ = aP
	goto I
K:
	aj = p + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	if cK&16 != 0 {
		F = p
		G = aj
		H = ai
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(p+4)))
	z = cL
	A = aj
	h = o + 12
	goto L
M:
	q = 0
	cN = m.G1
	if cN == 2 {
		goto ai
	}
	B = z
	ak = h
	aS = q
	aT = q
	aU = q
	aV = q
aj:
	cY = m.G1
	if cY == 2 {
		goto ak
	}
	aW = q
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
	a0 = B
	a1 = aS
	al = aT
	a2 = aV
an:
	C = a0
	am = a1
	a3 = aU
	an = a2
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = m.G1
	if c7 == 0 {
		goto ap
	}
	f = am
	ao = a3
aq:
	c9 = m.G1
	if c9 == 0 {
		goto ar
	}
	ap = f
	aq = ao
as:
	de = m.G1
	a6 = 0
	if base.B2i32(de == a6)|base.B2i32(aW == a6) != 0 {
		goto at
	}
b:
	dh = m.G1
	if dh == 0 {
		goto au
	}
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = 1
	dt = m.G1
	if dt == ba {
		U = z
		V = e
		W = A
		X = h
		Y = ba
		goto a
	}
	bb = D
	goto N
ai:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	B = cS
	ak = cT
	aS = cU
	aT = cX
	aU = cV
	aV = cW
	goto aj
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = a7
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = al
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	D = 0
	goto c
ak:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aW = c4
	goto al
am:
	if B == 0 {
		goto ay
	}
	aX = B + 4
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	if c6 == 0 {
		goto az
	}
	aZ = 0
	a0 = aZ
	a1 = aY
	al = aX
	a2 = aZ
	goto an
ay:
	D = 0
	goto c
az:
	D = 1
	goto c
ap:
	c8 = *(*int32)(unsafe.Add(a, uint32(am+24)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c8+C)))
	f = a4
	ao = base.B2i32(a4 == 0)
	goto aq
ar:
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	da = Fn6307(m, f)
	a = m.M
	b = m.StepsLeft
	if da == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	db = Fn4765(m, f)
	a = m.M
	b = m.StepsLeft
	if db != 0 {
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if f&1 != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	dd = Fn6298(m, f)
	a = m.M
	b = m.StepsLeft
	a5 = dd
aB:
	ap = a5
	aq = dc
	goto as
aA:
	a5 = f<<8 | 14
	goto aB
at:
	a7 = 0
	m.StepsLeft = b - 1
	df = Fn3101(m, aq, ap, 4073, a7)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ax
	}
	goto b
au:
	ar = an + 1
	a8 = *(*int32)(unsafe.Add(a, uint32(al)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+8)))
	di = base.B2i32(uint32(ar) < uint32(a9))
	if uint32(ar) < uint32(a9) {
		C = C + 4
		am = a8
		a3 = di
		an = ar
		goto ao
	}
	goto av
aw:
	D = 1
	goto c
O:
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	E = dv & 2
	if E != 0 {
		F = as
		G = E
		H = h
		goto g
	}
	bc = 4
	dw = *(*int32)(unsafe.Add(a, uint32(as-bc)))
	at = *(*int32)(unsafe.Add(a, uint32(dw&-4+bc)))
	if at != 0 {
		p = at
		aR = E
		ai = h
		goto J
	}
	bd = at
	be = E
	goto P
Q:
	m.StepsLeft = b - 1
	dy = Fn3137(m, e)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		U = F
		V = e
		W = G
		X = H
		Y = 2
		goto a
	}
	au = dy
	goto R
S:
	av = 0
	dB = m.G1
	if dB == 2 {
		goto aC
	}
	c = e
	bf = av
	r = av
aD:
	dJ = m.G1
	if dJ == 2 {
		goto aE
	}
	s = av
aF:
	dQ = m.G1
	if dQ != 0 {
		goto aG
	}
	t = base.B2i32(c == 0)
aH:
	dR = m.G1
	if dR == 0 {
		goto aI
	}
	J = t
	K = r
aJ:
	dS = m.G1
	if K != 0 {
		goto aK
	}
	bg = 1
aL:
	if bg != 0 {
		goto aM
	}
	k = J
aN:
	dX = m.G1
	dY = m.G1
	if dY != 0 {
		goto aO
	}
	L = base.B2i32(uint32(k) < 33554432)
aP:
	if L != 0 {
		goto aQ
	}
	bj = 1
aR:
	if bj != 0 {
		goto aS
	}
aT:
	d2 = m.G1
	if d2 == 0 {
		goto aU
	}
	N = k
	O = L
aV:
	d4 = m.G1
	if O != 0 {
		goto aW
	}
	bm = 1
aX:
	if bm != 0 {
		goto aY
	}
aZ:
	d7 = m.G1
	if d7 == 0 {
		goto d
	}
	P = N
	Q = O
f:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(s == 3) != 0 {
		goto a0
	}
a1:
	ea = m.G1
	if ea == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ek = m.G1
	if ek == 1 {
		U = au
		V = e
		W = G
		X = H
		Y = 3
		goto a
	}
	goto T
aC:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 12
	dF = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(aw)))
	dH = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	c = dG
	bf = dH
	r = dI
	goto aD
e:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = T
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = c
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = S
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	goto d
aE:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	s = dP
	goto aF
aG:
	t = bf
	goto aH
aI:
	if t != 0 {
		P = t
		Q = r
		goto f
	}
	if c&3 != 0 {
		P = t
		Q = r
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&2048 != 0 {
		P = I
		Q = r
		goto f
	}
	J = I
	K = base.B2i32(I&16415 != 16389)
	goto aJ
aK:
	bg = dS
	goto aL
aM:
	dT = m.G1
	bh = 0
	if base.B2i32(dT == bh)|base.B2i32(s == bh) != 0 {
		goto a3
	}
a4:
	dV = m.G1
	if dV != 0 {
		goto a5
	}
	dW = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = dW
a6:
	k = bi
	goto aN
a3:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		R = J
		S = K
		T = 0
		goto e
	}
	goto a4
a5:
	bi = J
	goto a6
aO:
	L = K
	goto aP
aQ:
	bj = dX
	goto aR
aS:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(s == 1) != 0 {
		goto a7
	}
a8:
	d1 = m.G1
	if d1 == 0 {
		goto d
	}
	goto aT
a7:
	m.StepsLeft = b - 1
	Fn3086(m, c, 1936, 0)
	a = m.M
	b = m.StepsLeft
	bk = 1
	d0 = m.G1
	if d0 == bk {
		R = k
		S = L
		T = bk
		goto e
	}
	goto a8
aU:
	if k&32768 != 0 {
		bl = c + 16
		m.StepsLeft = b - 1
		Fn5813(m, bl)
		a = m.M
		b = m.StepsLeft
		d3 = *(*int32)(unsafe.Add(a, uint32(c)))
		N = bl
		O = base.B2i32(d3&-33521664 != 32768)
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k & 16809983
	goto d
aW:
	bm = d4
	goto aX
aY:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(s == 2) != 0 {
		goto a9
	}
ba:
	goto aZ
a9:
	m.StepsLeft = b - 1
	Fn5845(m, N)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		R = N
		S = O
		T = 2
		goto e
	}
	goto ba
a0:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		R = P
		S = Q
		T = 3
		goto e
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = o + 16
	bn = au
	goto h
s:
	m.StepsLeft = b
	return bo
}
func Fn4894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bd, be, bf, bg, bh, e, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var J, c, R, v, w, K, S, x, y, br, bs, bt, bu, bv, bw, bx int32
	var h, by, aw, bz, ax, z, bA, bB, bC, bD, bE, L, bF, bG, bH, bI int32
	var bJ, ay, az, aA, ak, T, bK, bL, bM, bN, bO, bP, bQ, U, bR, bS int32
	var aB, bT, bU, N, V, W, bV, aC, bW, aD, bX, bY, al, bZ, X, b0 int32
	var aE, Y, b1, b2, aF, b3, O, b4, aG, aH, am, an, b5, b6, b7, aI int32
	var b8, aJ, b9, ao, ap, aq, ar, ca, cb, cc, cd, ce, cf, P, cg, ch int32
	var ci, aK, cj, as, ck, aL, aM, d, aN, cl, A, cm, at, aO, aP, aQ int32
	var j, aR, B, aS, f, C, k, cn, co, cp, cq, aT, aU, cr, Z, aa int32
	var cs, ct, aV, cu, ab, cv, aW, cw, cx, cy, cz, cA, aX, cB, cC, ac int32
	var aY, cD, cE, cF, cG, cH, cI, cJ, aZ, cK, cL, ad, ae, cM, a0, cN int32
	var cO, a1, cP, cQ, cR, cS, cT, cU, cV, a2, cW, cX, cY, a3, cZ, Q int32
	var c0, a4, au, c1, c2, c3, av, c4, c5, D, E, F, G, H, I, c6 int32
	var c7, c8, af, c9, a5, da, db, dc, dd, de, a6, df, dg, ag, a7, dh int32
	var di, dj, dk, dl, dm, dn, a8, do, dp, ah, ai, dq, a9, dr, ds, ba int32
	var dt, du, dv, dw, dx, dy, dz, bb, dA, dB, dC, bc, dD, aj, dE, dF int32
	var dG, dH, dI, l, n, o, p, q, r, s, t, u, dJ, dK, dL, dM int32
	var dN, dO, g, dP, dQ, dR int32
	_ = dG
	i = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	J = l0
	c = l1
	R = l2
	v = i
	w = i
	K = i
	S = i
	x = i
	y = i
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	h = i
k:
	by = m.G1
	if J != 0 {
		goto l
	}
	aw = 1
m:
	if aw != 0 {
		goto n
	}
	d = J
	aN = S
o:
	cl = m.G1
	if cl != 0 {
		goto p
	}
	A = base.B2i32(c == 0)
q:
	cm = m.G1
	if cm == 0 {
		goto r
	}
	aP = w
	aQ = K
	j = A
	aR = x
	B = y
s:
	aS = v
	f = aP
	C = aQ
	k = aR
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = m.G1
	if cn == 0 {
		goto u
	}
	Z = aS
	aa = C
v:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	ab = Z
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	Q = aa
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	au = ab
B:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	av = au
D:
	c4 = m.G1
	if c4 == 0 {
		goto E
	}
	D = av
	E = f
	F = Q
	G = j
	H = k
	I = B
b:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 4) != 0 {
		goto F
	}
	af = c
G:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
	aj = E
I:
	dE = m.G1
	if dE == 0 {
		goto J
	}
K:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(h == 6) != 0 {
		goto L
	}
c:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	J = bi
	c = bq
	R = bj
	v = bk
	w = bn
	K = bm
	S = bl
	x = bo
	y = bp
	goto i
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = u
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = t
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 36
	m.StepsLeft = b
	return 0
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	h = bx
	goto k
l:
	aw = by
	goto m
n:
	bz = m.G1
	ax = 0
	if base.B2i32(bz == ax)|base.B2i32(h == ax) != 0 {
		goto N
	}
	as = J
O:
	ck = m.G1
	if ck == 0 {
		goto P
	}
	aM = S
Q:
	d = as
	aN = aM
	goto o
N:
	z = 0
	bA = m.G1
	if bA == 2 {
		goto R
	}
	ay = z
	az = z
	aA = z
	ak = z
	T = z
S:
	bK = m.G1
	if bK == 2 {
		goto T
	}
	U = z
U:
	bR = m.G1
	if bR == 0 {
		goto V
	}
	N = ay
	V = az
	W = aA
W:
	bV = m.G1
	if V != 0 {
		goto X
	}
	aC = 1
Y:
	if aC != 0 {
		goto Z
	}
	X = N
aa:
	b0 = m.G1
	if b0 == 0 {
		goto ab
	}
	Y = V
ac:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(U == 1) != 0 {
		goto ad
	}
	O = X
ae:
	b4 = m.G1
	if b4 == 0 {
		goto af
	}
	am = Y
	an = T
ag:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(U == 2) != 0 {
		goto ah
	}
	aI = ak
ai:
	b8 = m.G1
	if b8 == 0 {
		goto aj
	}
ak:
	aJ = O
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cj = m.G1
	if cj == 1 {
		l = J
		n = c
		o = v
		p = w
		q = K
		r = S
		s = x
		t = y
		u = 0
		goto a
	}
	as = aK
	goto O
R:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 20
	bE = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	ay = bF
	az = bG
	aA = bH
	ak = bJ
	T = bI
	goto S
d:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = ar
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ao
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ak
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 20
	aK = 0
	goto e
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	U = bQ
	goto U
V:
	bS = m.G0
	aB = bS - 16
	m.G0 = aB
	bT = *(*int32)(unsafe.Add(a, _consts[13]))
	m.StepsLeft = b - 1
	bU = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	N = bT
	V = base.B2i32(bU == 0)
	W = aB
	goto W
X:
	aC = bV
	goto Y
Z:
	bW = m.G1
	aD = 0
	if base.B2i32(bW == aD)|base.B2i32(U == aD) != 0 {
		goto an
	}
	al = N
ao:
	bZ = m.G1
	if bZ == 0 {
		aJ = al
		goto al
	}
	X = al
	goto aa
an:
	m.StepsLeft = b - 1
	bX = Fn2815(m, N, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ao = N
		ap = V
		aq = T
		ar = 0
		goto d
	}
	al = bX
	goto ao
ab:
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aE
	Y = aE
	goto ac
ad:
	m.StepsLeft = b - 1
	b2 = Fn2814(m, Y, X, 7, 24)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b3 = m.G1
	if b3 == aF {
		ao = X
		ap = Y
		aq = T
		ar = aF
		goto d
	}
	O = b2
	goto ae
af:
	aG = O + 20
	*(*int32)(unsafe.Add(a, uint32(aG))) = 0
	aH = O + 12
	*(*int64)(unsafe.Add(a, uint32(aH))) = 0
	am = aG
	an = aH
	goto ag
ah:
	m.StepsLeft = b - 1
	b6 = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ao = O
		ap = am
		aq = an
		ar = 2
		goto d
	}
	aI = b6
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = aI
	goto ak
am:
	m.G0 = W + 16
	aK = aJ
	goto e
P:
	aL = as + 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = aL
	goto Q
p:
	A = aN
	goto q
r:
	if A != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	if c&3 != 0 {
		D = v
		E = w
		F = K
		G = A
		H = x
		I = y
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&31 != 7 {
		D = v
		E = w
		F = at
		G = A
		H = x
		I = y
		goto b
	}
	aO = 0
	aP = aO
	aQ = at
	j = c + 12
	aR = aO
	B = c + 20
	goto s
u:
	if C&8192 == 0 {
		goto ap
	}
	cq = base.B2i32(uint32(int32(uint32(C)>>15)&127) <= uint32(f))
	if uint32(int32(uint32(C)>>15)&127) <= uint32(f) {
		goto c
	}
	aT = j
	aU = cq
aq:
	cr = *(*int32)(unsafe.Add(a, uint32(aT+k)))
	Z = cr
	aa = aU
	goto v
ap:
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if co <= f {
		goto c
	}
	cp = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = cp
	aU = C
	goto aq
w:
	m.StepsLeft = b - 1
	ct = Fn4895(m, Z)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cu = m.G1
	if cu == aV {
		l = d
		n = c
		o = Z
		p = f
		q = aa
		r = j
		s = k
		t = B
		u = aV
		goto a
	}
	ab = ct
	goto x
y:
	aW = 0
	cw = m.G1
	if cw == 2 {
		goto ar
	}
	ac = R
	aY = aW
as:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	aZ = aW
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	ae = aY
aw:
	cM = m.G1
	a0 = 0
	if base.B2i32(cM == a0)|base.B2i32(aZ == a0) != 0 {
		goto ax
	}
	a1 = ac
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		l = d
		n = c
		o = ab
		p = f
		q = aa
		r = j
		s = k
		t = B
		u = 2
		goto a
	}
	Q = a3
	goto z
ar:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	cC = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ac = cB
	aY = cC
	goto as
aA:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ac
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ae
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	a3 = 0
	goto f
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aZ = cJ
	goto au
av:
	cL = m.G0
	ad = cL - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	ae = ad
	goto aw
ax:
	m.StepsLeft = b - 1
	cN = Fn1416(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto aA
	}
	a1 = cN
	goto ay
az:
	m.G0 = ae + 16
	a3 = a1
	goto f
A:
	a4 = Q + 4
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	au = a4
	goto B
C:
	m.StepsLeft = b - 1
	c2 = Fn1428(m, d, Q)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = d
		n = c
		o = au
		p = f
		q = Q
		r = j
		s = k
		t = B
		u = 3
		goto a
	}
	av = c2
	goto D
E:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = av
	f = f + 1
	C = c5
	k = k + 4
	goto t
F:
	m.StepsLeft = b - 1
	c7 = Fn4895(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = d
		n = c
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 4
		goto a
	}
	af = c7
	goto G
H:
	a5 = 0
	da = m.G1
	if da == 2 {
		goto aB
	}
	ag = R
	a7 = a5
aC:
	dh = m.G1
	if dh == 2 {
		goto aD
	}
	a8 = a5
aE:
	do = m.G1
	if do == 0 {
		goto aF
	}
	ai = a7
aG:
	dq = m.G1
	a9 = 0
	if base.B2i32(dq == a9)|base.B2i32(a8 == a9) != 0 {
		goto aH
	}
	ba = ag
aI:
	dt = m.G1
	if dt == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dD = m.G1
	if dD == 1 {
		l = d
		n = af
		o = D
		p = E
		q = F
		r = G
		s = H
		t = I
		u = 5
		goto a
	}
	aj = bc
	goto I
aB:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a6)))
	dg = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	ag = df
	a7 = dg
	goto aC
aK:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ag
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = ai
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 8
	bc = 0
	goto g
aD:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a8 = dn
	goto aE
aF:
	dp = m.G0
	ah = dp - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	ai = ah
	goto aG
aH:
	m.StepsLeft = b - 1
	dr = Fn1416(m, 2, ai)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aK
	}
	ba = dr
	goto aI
aJ:
	m.G0 = ai + 16
	bc = ba
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = 0
	goto K
L:
	m.StepsLeft = b - 1
	dG = Fn1428(m, d, aj)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		l = d
		n = af
		o = D
		p = aj
		q = F
		r = G
		s = H
		t = I
		u = 6
		goto a
	}
	goto c
M:
	m.StepsLeft = b
	return d
}
func Fn4916(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, f int32
	var i, I, J, K, L, s, N, az, aA, aB, aC, aD, aE, aF, O, aG int32
	var t, aH, aI, aJ, P, Q, u, v, w, x, R, S, aK, T, aL, aM int32
	var U, aN, j, k, y, z, A, l, aO, V, B, aP, aQ, aR, aS, aT int32
	var n, aU, aV, aW, aX, o, C, W, X, aY, aZ, a0, a1, a2, a3, a4 int32
	var Y, a5, a6, a7, D, E, a8, Z, a9, ba, aa, bb, bc, bd, be, bf int32
	var bg, bh, p, bi, bj, bk, ab, bl, q, bm, ac, bn, bo, F, h, ad int32
	var G, g, bp, r, bq, ae, br, bs, af, ag, ah, H, bt, bu, ai, bv int32
	var aj, ak, bw, bx, al, by, bz, bA, bB, bC, bD, d, bE, bF, bG int32
	e = 0
	am = m.G1
	if am == 2 {
		goto d
	}
	f = l0
	i = l1
	I = e
	J = e
	K = e
	L = e
	s = e
	N = e
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	O = e
g:
	aG = m.G1
	if aG != 0 {
		goto h
	}
	t = base.B2i32(f == 0)
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	j = f
	k = I
	y = t
	z = K
	A = L
	l = N
k:
	aO = m.G1
	V = 0
	if base.B2i32(aO == V)|base.B2i32(O == V) != 0 {
		goto l
	}
	q = s
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
a:
	bv = m.G1
	if bv == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 32
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	f = ar
	i = as
	I = at
	J = au
	K = av
	L = ay
	s = aw
	N = ax
	goto e
p:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = A
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 32
	m.StepsLeft = b
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	O = aF
	goto g
h:
	t = J
	goto i
j:
	if t != 0 {
		goto a
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(f+32))))
	if aI&1 != 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f+8)))
	P = 4
	Q = *(*int32)(unsafe.Add(a, uint32(aJ+P)))
	u = *(*int32)(unsafe.Add(a, uint32(f+12)))
	v = -3
	w = Q + P
	x = 3
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = 1
	S = v + R
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if aK != 0 {
		v = S
		w = w + 4
		x = x + R
		goto q
	}
	T = u + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if aL&32 != 0 {
		goto r
	}
	U = T
s:
	aN = *(*int32)(unsafe.Add(a, uint32(u+12)))
	j = S
	k = U
	y = v + 3
	z = aN
	A = x
	l = Q
	goto k
r:
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aM
	goto s
l:
	B = 0
	aP = m.G1
	if aP == 2 {
		goto t
	}
	o = k
	C = z
	W = B
	X = B
u:
	aY = m.G1
	if aY == 2 {
		goto v
	}
	Y = B
w:
	a5 = m.G1
	if a5 == 0 {
		goto x
	}
	D = W
	E = X
y:
	a8 = m.G1
	Z = 0
	if base.B2i32(a8 == Z)|base.B2i32(Y == Z) != 0 {
		goto z
	}
	aa = o
A:
	bb = m.G1
	if bb == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bl = m.G1
	if bl == 1 {
		goto p
	}
	q = ab
	goto m
t:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = aU
	C = aV
	W = aX
	X = aW
	goto u
C:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = D
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 16
	ab = 0
	goto b
v:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	Y = a4
	goto w
x:
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	a7 = *(*int32)(unsafe.Add(a, _consts[5]))
	D = a7
	E = a6
	goto y
z:
	m.StepsLeft = b - 1
	a9 = Fn5881(m, D, o, C, E)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto C
	}
	aa = a9
	goto A
B:
	ab = aa
	goto b
n:
	ac = q + 16
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if bn&32 != 0 {
		goto D
	}
	F = ac
E:
	if y < 2 {
		goto c
	}
	h = F + (k ^ -1)
	if 3 <= uint32(j) {
		goto F
	}
	ag = 1
G:
	ah = A & 3
	H = l + ag<<2 + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	bu = 32
	*(*uint8)(unsafe.Add(a, uint32(bt+h))) = uint8(bu)
	ai = ah - 1
	if ai != 0 {
		ah = ai
		H = H + 4
		goto H
	}
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	m.StepsLeft = b
	return F
D:
	bo = *(*int32)(unsafe.Add(a, uint32(ac)))
	F = bo
	goto E
F:
	ad = j + 1
	G = 0
	g = l + 20
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g-12)))
	r = 32
	*(*uint8)(unsafe.Add(a, uint32(bp+h))) = uint8(r)
	bq = *(*int32)(unsafe.Add(a, uint32(g-8)))
	*(*uint8)(unsafe.Add(a, uint32(bq+h))) = uint8(r)
	ae = 4
	br = *(*int32)(unsafe.Add(a, uint32(g-ae)))
	*(*uint8)(unsafe.Add(a, uint32(br+h))) = uint8(r)
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(bs+h))) = uint8(r)
	af = G + ae
	if ad&-4 != af {
		G = af
		g = g + 16
		goto I
	}
	if ad&3 == 0 {
		goto c
	}
	ag = G + 5
	goto G
o:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = aj + 16
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if bw&32 != 0 {
		goto J
	}
	al = ak
K:
	m.StepsLeft = b
	return al
J:
	bx = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bx
	goto K
}
func Fn5123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, ae, af, ag, ah, ai, o, aj, ak, al, am, an, s, t, e, C int32
	var O, ao, ap, aq, ar, as, at, au, f, av, aw, u, ax, P, ay, D int32
	var az, Q, aA, R, aB, S, E, c, d, aC, T, aD, aE, p, U, aF int32
	var aG, v, aH, aI, V, aJ, w, aK, aL, F, aM, aN, aO, x, aP, W int32
	var X, aQ, G, y, q, Y, aR, H, Z, aS, I, aT, aa, aU, ab, aV int32
	var ac, J, g, h, aW, aX, aY, z, ad, aZ, a0, A, a1, a2, a3, B int32
	var a4, a5, K, a6, a7, a8, L, a9, ba, i, j, k, l, n, bb, bc int32
	var bd, be, bf, bg, r, bh, bi, bj int32
	N = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	s = l0
	t = l1
	e = l2
	C = l3
	O = N
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	f = N
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	u = O
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	E = s
	c = t
	d = u
j:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto k
	}
l:
	aE = m.G1
	if aE != 0 {
		goto m
	}
	p = c + 4
n:
	U = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto p
	}
	v = U
q:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	w = v
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	F = w
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	x = F
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	X = x
y:
	aQ = m.G1
	if aQ == 0 {
		goto a
	}
	G = X
	y = c
	q = p
	Y = d
z:
	aR = m.G1
	if aR == 0 {
		goto A
	}
	J = G
	g = y
	h = Y
B:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	aY = m.G1
	if aY != 0 {
		goto E
	}
	z = g + 4
F:
	ad = J
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if aZ == 0 {
		goto H
	}
	A = ad
I:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	B = A
K:
	a4 = m.G1
	if a4 == 0 {
		goto L
	}
	K = B
M:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	L = K
O:
	a9 = m.G1
	if a9 == 0 {
		goto P
	}
a:
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	am = *(*int32)(unsafe.Add(a, uint32(o)+16))
	an = *(*int32)(unsafe.Add(a, uint32(o)+4))
	s = aj
	t = an
	e = ak
	C = al
	O = am
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = n
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 20
	m.StepsLeft = b
	return
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	f = au
	goto f
g:
	aw = *(*int32)(unsafe.Add(a, uint32(t+92)))
	u = base.B2i32(aw == e)
	goto h
i:
	if u != 0 {
		G = s
		y = t
		q = e
		Y = u
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+28)))
	if P != 0 {
		goto Q
	}
	D = 0
R:
	az = *(*int32)(unsafe.Add(a, uint32(D+84)))
	if az == 0 {
		goto a
	}
	Q = e + 20
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	R = aA & 1
	if R != 0 {
		goto S
	}
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = aB
T:
	E = R
	c = S
	d = D
	goto j
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(P+12)))
	D = ay
	goto R
S:
	S = Q
	goto T
k:
	m.StepsLeft = b - 1
	Fn5100(m, d, c)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		i = E
		j = c
		k = e
		l = d
		n = 0
		goto b
	}
	goto l
m:
	p = e
	goto n
p:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	v = aG
	goto q
r:
	m.StepsLeft = b - 1
	aI = Fn5115(m, d, v)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		i = v
		j = c
		k = p
		l = d
		n = V
		goto b
	}
	w = aI
	goto s
t:
	aL = base.B2i32(w == 0)
	if w == 0 {
		goto a
	}
	F = aL
	goto u
v:
	m.StepsLeft = b - 1
	aN = Fn4989(m, d, c)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = F
		j = c
		k = p
		l = d
		n = 2
		goto b
	}
	x = aN
	goto w
x:
	W = base.B2i32(x != 10)
	if x != 10 {
		U = W
		goto o
	}
	X = W
	goto y
A:
	H = 0
	*(*uint8)(unsafe.Add(a, uint32(y+96))) = uint8(H)
	if C == H {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(y+92))) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(G+28)))
	if Z != 0 {
		goto U
	}
	I = H
V:
	aT = *(*int32)(unsafe.Add(a, uint32(I+84)))
	if aT == 0 {
		goto a
	}
	aa = q + 20
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	ab = aU & 1
	if ab != 0 {
		goto W
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = aV
X:
	J = ab
	g = ac
	h = I
	goto B
U:
	aS = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	I = aS
	goto V
W:
	ac = aa
	goto X
C:
	m.StepsLeft = b - 1
	Fn5100(m, h, g)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = J
		j = g
		k = q
		l = h
		n = 3
		goto b
	}
	goto D
E:
	z = q
	goto F
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = a0
	goto I
J:
	m.StepsLeft = b - 1
	a2 = Fn5115(m, h, A)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = A
		j = g
		k = z
		l = h
		n = 4
		goto b
	}
	B = a2
	goto K
L:
	a5 = base.B2i32(B == 0)
	if B == 0 {
		goto a
	}
	K = a5
	goto M
N:
	m.StepsLeft = b - 1
	a7 = Fn4989(m, h, g)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		i = K
		j = g
		k = z
		l = h
		n = 5
		goto b
	}
	L = a7
	goto O
P:
	ba = base.B2i32(L != 10)
	if L != 10 {
		ad = ba
		goto G
	}
	goto a
	goto a
}
func Fn5176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aI, aJ, aK, aL, aM, w, aN, aO, aP, aQ, aR, d, c, ad, f int32
	var e, aS, aT, aU, aV, aW, aX, aY, g, aZ, h, a0, a1, a2, a3, F int32
	var G, p, a4, ae, a5, af, a6, a7, a8, ag, H, a9, ba, I, bb, bc int32
	var bd, be, bf, bg, ah, bh, bi, J, S, bj, bk, bl, bm, bn, bo, bp int32
	var bq, ai, br, bs, aj, bt, bu, bv, bw, bx, by, bz, ak, bA, bB, bC int32
	var al, am, bD, q, bE, bF, K, bG, bH, bI, bJ, bK, bL, an, bM, bN int32
	var L, T, bO, bP, bQ, bR, bS, bT, bU, bV, ao, bW, bX, ap, bY, bZ int32
	var b0, b1, b2, b3, b4, aq, b5, b6, b7, ar, b8, x, b9, ca, N, cb int32
	var cc, cd, ce, cf, cg, as, ch, ci, O, U, cj, ck, cl, cm, cn, co int32
	var cp, cq, at, cr, cs, au, ct, cu, cv, cw, cx, cy, cz, av, cA, cB int32
	var cC, aw, cD, y, cE, P, cF, ax, Q, cG, cH, ay, cI, r, s, t int32
	var u, cJ, cK, R, cL, cM, cN, v, z, A, B, C, cO, cP, cQ, V int32
	var az, aA, aB, aC, cR, aD, cS, cT, cU, cV, cW, W, cX, cY, cZ, X int32
	var Y, Z, c0, c1, c2, c3, c4, c5, c6, aa, c7, aE, c8, c9, ab, da int32
	var aF, db, dc, aG, aH, dd, de, df, dg, dh, di, ac, dj, dk, dl, dm int32
	var dn, i, j, k, l, n, o, do, dp, dq, dr, ds, dt, D, du, dv int32
	var dw int32
	E = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	d = l0
	c = l1
	ad = E
	f = E
	e = E
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	g = E
k:
	aZ = m.G1
	if aZ != 0 {
		goto l
	}
	h = base.B2i32(c == 0)
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	G = h
	p = f
o:
	a4 = m.G1
	if p != 0 {
		goto p
	}
	ae = 1
q:
	if ae != 0 {
		goto r
	}
	H = G
s:
	a9 = m.G1
	if a9 == 0 {
		goto t
	}
	I = H
u:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	q = I
w:
	bE = m.G1
	if bE == 0 {
		goto x
	}
	K = p
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	x = K
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	N = e
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	y = c
E:
	cE = m.G1
	if cE != 0 {
		goto F
	}
	P = base.B2i32(y == 2)
G:
	cF = m.G1
	if cF == 0 {
		goto H
	}
	Q = y
I:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	ay = Q
L:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	r = ay
	s = q
	t = x
	u = P
b:
	cJ = m.G1
	if cJ == 0 {
		goto N
	}
	R = d
O:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	cN = m.G1
	if cN == 0 {
		goto R
	}
	v = R
	z = r
	A = s
	B = t
	C = u
c:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 6) != 0 {
		goto S
	}
T:
	cQ = m.G1
	if cQ == 0 {
		goto U
	}
	V = v
	az = z
	aA = A
	aB = B
	aC = C
V:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 7) != 0 {
		goto W
	}
X:
	dn = m.G1
	if dn == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = aN
	c = aR
	ad = aO
	f = aP
	e = aQ
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = o
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 20
	m.StepsLeft = b
	return 0
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	g = aY
	goto k
l:
	h = ad
	goto m
n:
	if h != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if c&3 != 0 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 1 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c+4)))
	a3 = *(*int32)(unsafe.Add(a, _consts[66]))
	if a2 != a3 {
		r = c
		s = h
		t = f
		u = e
		goto b
	}
	if d == 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	if d&3 != 0 {
		v = d
		z = c
		A = h
		B = f
		C = e
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&2048 != 0 {
		v = d
		z = c
		A = F
		B = f
		C = e
		goto c
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto o
p:
	ae = a4
	goto q
r:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(g == af) != 0 {
		goto Z
	}
aa:
	a7 = m.G1
	if a7 != 0 {
		goto ab
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a8
ac:
	H = ag
	goto s
Z:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		i = d
		j = c
		k = G
		l = p
		n = e
		o = 0
		goto a
	}
	goto aa
ab:
	ag = G
	goto ac
t:
	if H&1073741824 != 0 {
		V = d
		az = c
		aA = H
		aB = p
		aC = e
		goto V
	}
	ba = *(*int32)(unsafe.Add(a, _consts[67]))
	I = ba
	goto u
v:
	bc = m.G1
	if bc == 2 {
		goto ad
	}
	J = c
	S = I
ae:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto af
	}
	ai = 0
ag:
	if base.B2i32(bj == 0)|base.B2i32(ai == 0) != 0 {
		goto ah
	}
	aj = J
ai:
	bt = m.G1
	if bt == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	am = 1
	bD = m.G1
	if bD == am {
		i = d
		j = c
		k = I
		l = p
		n = e
		o = am
		goto a
	}
	q = al
	goto w
ad:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	J = bh
	S = bi
	goto ae
ak:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = J
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = S
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	al = 0
	goto d
af:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = bq
	goto ag
ah:
	m.StepsLeft = b - 1
	br = Fn6838(m, J, S, 2)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ak
	}
	aj = br
	goto ai
aj:
	al = aj
	goto d
x:
	bF = *(*int32)(unsafe.Add(a, _consts[68]))
	K = bF
	goto y
z:
	bH = m.G1
	if bH == 2 {
		goto al
	}
	L = c
	T = K
am:
	bO = m.G1
	bP = m.G1
	if bP == 2 {
		goto an
	}
	ao = 0
ao:
	if base.B2i32(bO == 0)|base.B2i32(ao == 0) != 0 {
		goto ap
	}
	ap = L
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b8 = m.G1
	if b8 == 1 {
		i = d
		j = c
		k = q
		l = K
		n = e
		o = 2
		goto a
	}
	x = ar
	goto A
al:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(an)))
	bN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	L = bM
	T = bN
	goto am
as:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = L
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = T
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	ar = 0
	goto e
an:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ao = bV
	goto ao
ap:
	m.StepsLeft = b - 1
	bW = Fn6838(m, L, T, 2)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto as
	}
	ap = bW
	goto aq
ar:
	ar = ap
	goto e
B:
	ca = *(*int32)(unsafe.Add(a, _consts[69]))
	N = ca
	goto C
D:
	cc = m.G1
	if cc == 2 {
		goto at
	}
	O = c
	U = N
au:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto av
	}
	at = 0
aw:
	if base.B2i32(cj == 0)|base.B2i32(at == 0) != 0 {
		goto ax
	}
	au = O
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cD = m.G1
	if cD == 1 {
		i = d
		j = c
		k = q
		l = x
		n = N
		o = 3
		goto a
	}
	y = aw
	goto E
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(as)))
	ci = *(*int32)(unsafe.Add(a, uint32(as)+4))
	O = ch
	U = ci
	goto au
aA:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = U
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	aw = 0
	goto f
av:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	at = cq
	goto aw
ax:
	m.StepsLeft = b - 1
	cr = Fn6838(m, O, U, 2)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto aA
	}
	au = cr
	goto ay
az:
	aw = au
	goto f
F:
	P = N
	goto G
H:
	if P != 0 {
		ay = y
		goto L
	}
	if y&-3 != 0 {
		goto aB
	}
	ax = 0
aC:
	Q = ax
	goto I
aB:
	ax = 6
	goto aC
J:
	m.StepsLeft = b - 1
	Fn5170(m, d, q, x, Q)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		i = d
		j = Q
		k = q
		l = x
		n = P
		o = 4
		goto a
	}
	goto K
M:
	m.StepsLeft = b
	return d
N:
	cK = *(*int32)(unsafe.Add(a, _consts[57]))
	R = cK
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16795034, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = R
		j = r
		k = s
		l = t
		n = u
		o = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn2455(m, v)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		i = v
		j = z
		k = A
		l = B
		n = C
		o = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aD = 0
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	X = V
	Y = aD
	Z = 839950
aE:
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	aa = aD
aG:
	c7 = m.G1
	aE = 0
	if base.B2i32(c7 == aE)|base.B2i32(aa == aE) != 0 {
		goto aH
	}
	ab = Y
aI:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(aa == 1) != 0 {
		goto aJ
	}
aK:
	dc = m.G1
	if dc == 0 {
		goto aL
	}
aM:
	dm = m.G1
	if dm == 1 {
		i = V
		j = az
		k = aA
		l = aB
		n = aC
		o = 7
		goto a
	}
	goto X
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(W)))
	cY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	X = cX
	Y = cZ
	Z = cY
	goto aE
g:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aH
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = X
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aG
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 12
	goto aM
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aa = c6
	goto aG
aH:
	m.StepsLeft = b - 1
	c8 = Fn5892(m, 16871043)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		aG = Y
		aH = 0
		goto g
	}
	ab = c8
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2473(m, ab, X, Z)
	a = m.M
	b = m.StepsLeft
	aF = 1
	db = m.G1
	if db == aF {
		aG = ab
		aH = aF
		goto g
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a7, a8, a9, ba, bb, k, bc, bd, be, bf, bg, i, l, j, ag int32
	var I, bh, bi, bj, bk, bl, bm, bn, d, bo, bp, n, ah, bq, ai, br int32
	var bs, bt, bu, bv, aj, bw, bx, t, J, by, bz, bA, bB, bC, bD, bE int32
	var bF, ak, al, bG, bH, am, bI, bJ, bK, bL, bM, bN, bO, an, bP, bQ int32
	var bR, ao, bS, K, bT, ap, bU, bV, aq, L, ar, bW, bX, o, bY, as int32
	var bZ, at, b0, b1, b2, b3, b4, au, b5, b6, u, N, b7, b8, b9, ca int32
	var cb, cc, cd, ce, av, aw, cf, cg, ax, ch, ci, cj, ck, cl, cm, cn int32
	var ay, co, cp, cq, az, aA, cr, O, cs, aB, ct, cu, cv, P, aC, Q int32
	var c, aD, cw, aE, aF, R, cx, v, cy, cz, cA, cB, cC, w, cD, cE int32
	var cF, aG, aH, aI, cG, cH, cI, cJ, cK, cL, cM, S, cN, cO, T, aJ int32
	var cP, x, y, U, cQ, aK, cR, cS, e, cT, V, cU, cV, cW, aL, cX int32
	var cY, aM, aN, aO, cZ, c0, c1, c2, c3, c4, z, c5, c6, c7, aP, c8 int32
	var W, c9, aQ, da, A, db, aR, dc, dd, p, de, aS, df, dg, dh, X int32
	var di, B, dj, Y, dk, dl, dm, dn, do, C, dp, dq, dr, ds, D, Z int32
	var aa, ab, dt, du, dv, dw, dx, dy, dz, dA, aT, aU, dB, dC, aV, dD int32
	var dE, dF, dG, dH, dI, dJ, E, dK, dL, dM, aW, dN, q, dO, ac, aX int32
	var r, dP, dQ, dR, F, dS, ad, dT, aY, dU, dV, dW, dX, dY, aZ, dZ int32
	var d0, G, ae, d1, d2, d3, d4, d5, d6, d7, d8, a0, a1, d9, ea, a2 int32
	var eb, ec, ed, ee, ef, eg, eh, a3, ei, ej, ek, a4, el, a5, a6, em int32
	var f, g, h, en, eo, ep, eq, er, es, s, et, eu, ev int32
	var ew, af float64
	H = 0
	a7 = m.G1
	if a7 == 2 {
		goto k
	}
	i = l0
	l = l1
	j = l2
	ag = H
	I = H
l:
	bh = m.G1
	if bh == 2 {
		goto m
	}
	d = H
n:
	bo = m.G1
	bp = m.G1
	if bp != 0 {
		goto o
	}
	n = base.B2i32(i == 0)
p:
	if n != 0 {
		goto q
	}
	ah = 1
r:
	if ah != 0 {
		goto s
	}
	ap = i
t:
	bU = m.G1
	if bU == 0 {
		goto u
	}
	o = ap
v:
	bY = m.G1
	if o != 0 {
		goto w
	}
	as = 1
x:
	if as != 0 {
		goto y
	}
	aB = o
z:
	ct = m.G1
	if ct != 0 {
		goto A
	}
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if cu&4064 != 0 {
		goto B
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j+20)))
	P = cv
C:
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = P
	c = aC
	aD = base.B2i32(aC == 2)
D:
	cw = m.G1
	if aD|cw == 0 {
		goto E
	}
	R = Q
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 2) != 0 {
		goto G
	}
	W = R
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	aQ = W
J:
	da = m.G1
	if da != 0 {
		goto K
	}
	A = c & 1
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	p = A
N:
	de = m.G1
	if p != 0 {
		goto O
	}
	aS = 1
P:
	if aS != 0 {
		goto Q
	}
	B = p
R:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	q = B
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	aX = q
V:
	r = aX
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
	F = r
X:
	dS = m.G1
	if base.B2i32(dS == 0)&base.B2i32(F != 2) != 0 {
		a6 = F
		goto Y
	}
	ad = F
Z:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(d == 6) != 0 {
		goto aa
	}
	a5 = ad
ab:
	a6 = a5
Y:
	em = m.G1
	if em == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	be = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i = bc
	l = bg
	j = bd
	ag = be
	I = bf
	goto l
a:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = h
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = I
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 20
	m.StepsLeft = b
	return 0
m:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = bn
	goto n
o:
	n = ag
	goto p
q:
	ah = bo
	goto r
s:
	bq = m.G1
	ai = 0
	if base.B2i32(bq == ai)|base.B2i32(d == ai) != 0 {
		goto ad
	}
	K = i
ae:
	bT = m.G1
	if bT == 0 {
		goto af
	}
	ap = K
	goto t
ad:
	br = m.G1
	if br == 2 {
		goto ag
	}
	t = i
	J = l
ah:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto ai
	}
	ak = 0
aj:
	if base.B2i32(by == 0)|base.B2i32(ak == 0) != 0 {
		goto ak
	}
	am = t
al:
	bI = m.G1
	if bI == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bS = m.G1
	if bS == 1 {
		f = i
		g = n
		h = 0
		goto a
	}
	K = ao
	goto ae
ag:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(aj)))
	bx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	t = bw
	J = bx
	goto ah
an:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = al
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(an))) = t
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = J
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 8
	ao = 0
	goto d
ai:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ak = bF
	goto aj
ak:
	al = 0
	m.StepsLeft = b - 1
	bG = Fn7050(m, t, J, al)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto an
	}
	am = bG
	goto al
am:
	ao = am
	goto d
af:
	m.StepsLeft = b
	return K
u:
	bV = m.G0
	aq = 16
	L = bV - aq
	m.G0 = L
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ar
	bW = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	bX = Fn6941(m, bW)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + aq
	o = base.B2i32(base.B2i32(bX != 0) == 0)
	goto v
w:
	as = bY
	goto x
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 1) != 0 {
		goto ao
	}
	O = o
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	aB = O
	goto z
ao:
	at = 0
	b0 = m.G1
	if b0 == 2 {
		goto ar
	}
	u = at
	N = l
as:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto at
	}
	av = at
au:
	if base.B2i32(b7 == 0)|base.B2i32(av == 0) != 0 {
		goto av
	}
	ax = u
aw:
	ch = m.G1
	if ch == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = 1
	cr = m.G1
	if cr == aA {
		f = o
		g = n
		h = aA
		goto a
	}
	O = az
	goto ap
ar:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(au)))
	b6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	u = b5
	N = b6
	goto as
ay:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aw
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = u
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = N
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 8
	az = 0
	goto e
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	av = ce
	goto au
av:
	aw = 0
	m.StepsLeft = b - 1
	cf = Fn7050(m, u, N, aw)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto ay
	}
	ax = cf
	goto aw
ax:
	az = ax
	goto e
aq:
	m.StepsLeft = b
	return O
A:
	Q = aB
	c = n
	aD = I
	goto D
B:
	P = j + 16
	goto C
E:
	aE = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aF = base.B2i32(aE != 2)
	if aE != 2 {
		aQ = aF
		goto J
	}
	R = aF
	goto F
G:
	v = 0
	cy = m.G1
	if cy == 2 {
		goto az
	}
	af = math.Float64frombits(uint64(0x7ff0000000000000))
	aG = v
	aH = v
	aI = v
aA:
	cG = m.G1
	if cG == 2 {
		goto aB
	}
	S = v
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	x = aG
	y = aH
	U = aI
aE:
	cQ = m.G1
	aK = 0
	if base.B2i32(cQ == aK)|base.B2i32(S == aK) != 0 {
		goto aF
	}
	e = x
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	V = y
aI:
	cU = m.G1
	if cU == 0 {
		goto aJ
	}
aK:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(S == 1) != 0 {
		goto aL
	}
b:
	cY = m.G1
	if cY == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c8 = m.G1
	if c8 == 1 {
		f = R
		g = c
		h = 2
		goto a
	}
	W = aP
	goto H
az:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 20
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	ew = *(*float64)(unsafe.Add(a, uint32(w)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+8))
	af = ew
	aG = cF
	aH = cD
	aI = cE
	goto aA
g:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = aO
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*float64)(unsafe.Add(a, uint32(z))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = U
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 20
	aP = 0
	goto f
aB:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	S = cM
	goto aC
aD:
	cO = m.G0
	T = cO - 16
	m.G0 = T
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aJ
	cP = *(*int32)(unsafe.Add(a, _consts[19]))
	x = aJ
	y = cP
	U = T
	goto aE
aF:
	m.StepsLeft = b - 1
	cR = Fn2814(m, x, y, 4, 20)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aM = x
		aN = y
		aO = 0
		goto g
	}
	e = cR
	goto aG
aH:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = af
	V = base.B2i32(e == 0)
	goto aI
aJ:
	if V != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cV&8 != 0 {
		goto b
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6784(m, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cX = m.G1
	if cX == aL {
		aM = e
		aN = V
		aO = aL
		goto g
	}
	goto b
aM:
	m.G0 = U + 16
	aP = e
	goto f
I:
	m.StepsLeft = b
	return W
K:
	A = aQ
	goto L
M:
	if A != 0 {
		r = A
		goto c
	}
	if c == 0 {
		goto h
	}
	if c&2 != 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = base.B2i32(aR&31 == 10)
	if aR&31 == 10 {
		r = dc
		goto c
	}
h:
	dd = *(*int32)(unsafe.Add(a, _consts[70]))
	p = dd
	goto N
O:
	aS = de
	goto P
Q:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 3) != 0 {
		goto aN
	}
	X = p
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
aQ:
	B = X
	goto R
aN:
	m.StepsLeft = b - 1
	dg = Fn6292(m, 16912029, 8)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		f = p
		g = c
		h = 3
		goto a
	}
	X = dg
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[70])) = X
	goto aQ
S:
	Y = 0
	dk = m.G1
	if dk == 2 {
		goto aR
	}
	D = c
	Z = B
	aa = Y
	ab = Y
aS:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aT
	}
	aT = Y
aU:
	if base.B2i32(dt == 0)|base.B2i32(aT == 0) != 0 {
		goto aV
	}
	aV = D
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dN = m.G1
	if dN == 1 {
		f = B
		g = c
		h = 4
		goto a
	}
	q = aW
	goto T
aR:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = dp
	Z = dq
	aa = dr
	ab = ds
	goto aS
aY:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aU
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ab
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	aW = 0
	goto i
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aT = dA
	goto aU
aV:
	aU = 0
	m.StepsLeft = b - 1
	dB = Fn6990(m, D, Z, aa, ab, 10, aU)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aY
	}
	aV = dB
	goto aW
aX:
	aW = aV
	goto i
U:
	if 10 < uint32(q) {
		r = q
		goto c
	}
	ac = int32(1) << (uint(q) % 32) & 1029
	if ac != 0 {
		ad = ac
		goto Z
	}
	aX = ac
	goto V
W:
	m.StepsLeft = b - 1
	dQ = Fn5193(m, j)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		f = r
		g = c
		h = 5
		goto a
	}
	F = dQ
	goto X
aa:
	aY = 0
	dU = m.G1
	if dU == 2 {
		goto aZ
	}
	G = aY
	ae = l
a0:
	d1 = m.G1
	d2 = m.G1
	if d2 == 2 {
		goto a1
	}
	a0 = aY
a2:
	if base.B2i32(d1 == 0)|base.B2i32(a0 == 0) != 0 {
		goto a3
	}
	a2 = G
a4:
	eb = m.G1
	if eb == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	el = m.G1
	if el == 1 {
		f = ad
		g = c
		h = 6
		goto a
	}
	a5 = a4
	goto ab
aZ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	G = dZ
	ae = d0
	goto a0
a6:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = a1
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = G
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ae
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	a4 = 0
	goto j
a1:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	a0 = d8
	goto a2
a3:
	a1 = 0
	m.StepsLeft = b - 1
	d9 = Fn7050(m, G, ae, a1)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto a6
	}
	a2 = d9
	goto a4
a5:
	a4 = a2
	goto j
ac:
	m.StepsLeft = b
	return a6
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aF, aG, aH, aI, aJ, n, aK, aL, aM, aN, aO, aP, c, x, y int32
	var ab, ac, z, aQ, aR, aS, aT, aU, aV, aW, d, aX, K, A, aY, L int32
	var ad, aZ, ae, N, af, a0, ag, ah, ai, O, a1, aj, ak, a2, a3, P int32
	var al, B, a4, am, Q, R, a5, S, a6, a7, a8, a9, ba, an, bb, bc int32
	var o, ao, bd, be, bf, bg, bh, bi, bj, T, bk, ap, C, aq, bl, D int32
	var bm, ar, bn, bo, U, bp, s, as, bq, br, V, bs, bt, at, bu, au int32
	var bv, av, aw, ax, bw, bx, by, bz, bA, bB, ay, bC, bD, bE, W, az int32
	var bF, aA, p, t, e, E, bG, bH, bI, u, bJ, q, bK, aB, aC, v int32
	var F, bL, aD, bM, bN, bO, X, bP, g, bQ, f, bR, G, bS, bT, bU int32
	var Y, bV, H, Z, bW, aE, bX, bY, I, J, bZ, b0, aa, b1, b2, b3 int32
	var h, i, j, k, l, b4, b5, b6, b7, b8, b9, r, ca, cb, cc int32
	w = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	c = l0
	x = l1
	y = l2
	ab = w
	ac = w
	z = w
g:
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	d = w
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	K = ab
	A = ac
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	O = K
m:
	a1 = m.G1
	aj = 0
	if base.B2i32(a1 == aj)|base.B2i32(d == aj) != 0 {
		goto n
	}
o:
	a3 = m.G1
	if a3 == 0 {
		goto p
	}
	P = O
	al = A
	B = z
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	Q = c
	R = al
s:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 1) != 0 {
		goto t
	}
	aA = P
u:
	p = Q
	t = aA
	e = R
	E = B
d:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
	u = t
w:
	bJ = m.G1
	if bJ != 0 {
		goto x
	}
	q = base.B2i32(2 <= uint32(p))
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	v = p
	F = u
A:
	bL = m.G1
	if F != 0 {
		goto B
	}
	aD = 1
C:
	if aD != 0 {
		goto D
	}
	g = v
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	G = F
G:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	Y = g
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	H = Y
	Z = G
K:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
M:
	bY = m.G1
	if bY == 0 {
		goto N
	}
	I = H
	J = Z
b:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	aa = I
P:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+4))
	c = aK
	x = aP
	y = aL
	ab = aM
	ac = aN
	z = aO
	goto g
a:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = l
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = k
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 24
	m.StepsLeft = b
	return 0
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	d = aW
	goto i
j:
	K = base.B2i32(c <= 0)
	A = 1
	goto k
l:
	if K == 0 {
		goto T
	}
	ah = 0
	ai = base.B2i32(c < ah)
	if ai == ah {
		goto U
	}
	O = ai
	goto m
T:
	L = 2
	ad = *(*int32)(unsafe.Add(a, uint32(c<<(uint(L)%32)+x-4)))
	aZ = m.G0
	ae = 16
	N = aZ - ae
	m.G0 = N
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	ag = Fn6940(m, a0)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ae
	if ag != 0 {
		P = L
		al = ag
		B = ad
		goto q
	}
	p = c
	t = L
	e = 0
	E = ad
	goto d
U:
	p = 0
	t = 2
	e = A
	E = z
	goto d
n:
	ak = 0
	m.StepsLeft = b - 1
	Fn6954(m, c, ak, -1)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = c
		i = O
		j = A
		k = z
		l = ak
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = c - 1
	Q = am
	R = base.B2i32(am == 0)
	goto s
t:
	S = 0
	a6 = m.G1
	if a6 == 2 {
		goto V
	}
	o = B
	ao = S
W:
	bd = m.G1
	if bd == 2 {
		goto X
	}
	T = S
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	C = ao
	aq = S
aa:
	bl = m.G1
	if bl == 0 {
		goto ab
	}
	D = C
ac:
	bm = m.G1
	ar = 0
	if base.B2i32(bm == ar)|base.B2i32(T == ar) != 0 {
		goto ad
	}
	U = o
ae:
	bp = m.G1
	if bp == 0 {
		goto af
	}
	s = U
	as = D
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	V = as
ai:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(T == 1) != 0 {
		goto aj
	}
	au = s
ak:
	bv = m.G1
	if bv == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	az = 1
	bF = m.G1
	if bF == az {
		h = Q
		i = P
		j = R
		k = B
		l = az
		goto a
	}
	aA = W
	goto u
V:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(an)))
	bc = *(*int32)(unsafe.Add(a, uint32(an)+4))
	o = bb
	ao = bc
	goto W
e:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = ax
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = av
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 8
	W = 0
	goto c
X:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = bj
	goto Y
Z:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	C = ap
	aq = ap & 32768
	goto aa
ab:
	if aq != 0 {
		s = o
		as = C
		goto ag
	}
	D = int32(uint32(C)>>16) & 15
	goto ac
ad:
	m.StepsLeft = b - 1
	bn = Fn3097(m, o, D)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		av = o
		aw = D
		ax = 0
		goto e
	}
	U = bn
	goto ae
af:
	W = U
	goto c
ah:
	br = *(*int32)(unsafe.Add(a, uint32(s+28)))
	V = br
	goto ai
aj:
	m.StepsLeft = b - 1
	bt = Fn3097(m, s, V)
	a = m.M
	b = m.StepsLeft
	at = 1
	bu = m.G1
	if bu == at {
		av = s
		aw = V
		ax = at
		goto e
	}
	au = bt
	goto ak
al:
	W = au
	goto c
v:
	m.StepsLeft = b - 1
	bH = Fn4230(m, t)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		h = p
		i = t
		j = e
		k = E
		l = 2
		goto a
	}
	u = bH
	goto w
x:
	q = E
	goto y
z:
	if q != 0 {
		H = p
		Z = u
		goto K
	}
	if u != 0 {
		goto am
	}
	aB = 3182
an:
	if u == 1 {
		goto ao
	}
	aC = aB
ap:
	v = aC
	F = base.B2i32(e == 0)
	goto A
am:
	aB = 3181
	goto an
ao:
	aC = 3180
	goto ap
B:
	aD = bL
	goto C
D:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 3) != 0 {
		goto aq
	}
	X = v
ar:
	bP = m.G1
	if bP == 0 {
		goto as
	}
	g = X
	goto E
aq:
	m.StepsLeft = b - 1
	bN = m.T0[v].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = v
		i = F
		j = e
		k = q
		l = 3
		goto a
	}
	X = bN
	goto ar
as:
	m.StepsLeft = b
	return X
F:
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f&1 == 0 {
		goto at
	}
au:
	G = f
	goto G
at:
	if f == 0 {
		I = g
		J = f
		goto b
	}
	if f&2 != 0 {
		I = g
		J = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if bR&31 != 10 {
		I = g
		J = f
		goto b
	}
	goto au
H:
	m.StepsLeft = b - 1
	bT = Fn5241(m, y, G, g)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = g
		i = G
		j = e
		k = q
		l = 4
		goto a
	}
	Y = bT
	goto I
J:
	m.StepsLeft = b
	return Y
L:
	aE = 1
	m.StepsLeft = b - 1
	Fn6954(m, H, 0, aE)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == aE {
		h = H
		i = Z
		j = e
		k = q
		l = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	b0 = *(*int32)(unsafe.Add(a, _consts[57]))
	aa = b0
	goto P
Q:
	m.StepsLeft = b - 1
	Fn2345(m, aa, 16819083, 0)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		h = aa
		i = J
		j = e
		k = q
		l = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aI, aJ, aK, aL, aM, h, aN, aO, aP, aQ, aR, E, F, d, ag int32
	var ah, aS, aT, aU, aV, aW, aX, aY, f, aZ, a0, P, e, t, a1, ai int32
	var a2, a3, G, a4, H, a5, a6, a7, a8, I, u, v, a9, ba, aj, bb int32
	var Q, bc, R, J, S, bd, be, bf, ak, al, am, K, bg, an, w, x int32
	var bh, ao, bi, ap, bj, bk, bl, bm, bn, T, bo, bp, c, aq, bq, br int32
	var bs, bt, bu, bv, bw, i, bx, U, by, bz, ar, as, V, bA, at, bB int32
	var bC, au, bD, bE, j, bF, bG, av, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var bP, aw, bQ, bR, ax, bS, y, z, bT, bU, bV, bW, bX, bY, W, bZ int32
	var b0, b1, b2, b3, ay, az, aA, b4, aB, b5, L, X, b6, b7, aC, b8 int32
	var Y, Z, b9, ca, A, cb, aD, aa, cc, cd, ab, ce, cf, cg, k, l int32
	var n, o, ch, ci, cj, ck, cl, cm, p, cn, co, cp int32
	var cq, B, N, cr, g, cs, ct, ac, ad, cu, ae, af, aE, cv, C, q float64
	var D, r, aF, s float64
	var aG, aH int64
	O = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	E = l0
	F = l1
	d = l2
	ag = O
	ah = O
	B = float64(0)
f:
	aS = m.G1
	if aS == 2 {
		goto g
	}
	f = O
h:
	aZ = m.G1
	if aZ == 0 {
		goto i
	}
	e = ag
	t = ah
j:
	a1 = m.G1
	ai = 0
	if base.B2i32(a1 == ai)|base.B2i32(f == ai) != 0 {
		goto k
	}
	G = F
l:
	a4 = m.G1
	if a4 != 0 {
		goto m
	}
	H = base.B2i32(G != 2)
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	I = H
	u = G
	v = t
p:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
	Q = I
r:
	bc = m.G1
	if bc == 0 {
		al = Q
		am = u
		K = v
		goto s
	}
	R = Q
	J = u
	S = v
t:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto u
	}
	ak = R
v:
	al = ak
	am = J
	K = S
s:
	bg = m.G1
	if bg == 0 {
		goto w
	}
	w = al
	x = am
	N = B
x:
	bh = m.G1
	if w != 0 {
		goto y
	}
	ao = 1
z:
	if ao != 0 {
		goto A
	}
	aA = w
	r = N
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	L = aA
	X = x
D:
	b6 = m.G1
	if b6 == 0 {
		goto E
	}
	Z = L
F:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	A = Z
d:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	aD = A
	aa = X
	aF = r
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	ab = aD
L:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 28
	aM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cq = *(*float64)(unsafe.Add(a, uint32(h)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	E = aN
	F = aR
	d = aO
	ag = aP
	ah = aQ
	B = cq
	goto f
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*float64)(unsafe.Add(a, uint32(p)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 28
	m.StepsLeft = b
	return 0
g:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = aY
	goto h
i:
	a0 = m.G0
	P = a0 - 32
	m.G0 = P
	e = P
	t = P + 16
	goto j
k:
	m.StepsLeft = b - 1
	a2 = Fn5396(m, E, F, t)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		k = E
		l = F
		n = t
		s = B
		o = 0
		goto a
	}
	G = a2
	goto l
m:
	H = E
	goto n
o:
	if H != 0 {
		R = H
		J = G
		S = t
		goto t
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	I = a8
	u = a6
	v = a7
	goto p
q:
	m.StepsLeft = b - 1
	ba = Fn5397(m, d, I, u, v)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bb = m.G1
	if bb == aj {
		k = I
		l = u
		n = v
		s = B
		o = aj
		goto a
	}
	Q = ba
	goto r
u:
	m.StepsLeft = b - 1
	be = Fn5339(m, d, J)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = R
		l = J
		n = S
		s = B
		o = 2
		goto a
	}
	ak = be
	goto v
w:
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = base.B2i32(an == 2)
	x = an
	N = float64(0)
	goto x
y:
	ao = bh
	goto z
A:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	D = N
Q:
	b3 = m.G1
	if b3 == 0 {
		goto R
	}
	az = w
S:
	aA = az
	r = D
	goto B
P:
	ap = 0
	bj = m.G1
	if bj == 2 {
		goto T
	}
	c = x
	aq = ap
	g = float64(0)
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	i = ap
W:
	bx = m.G1
	if bx != 0 {
		goto X
	}
	U = base.B2i32(c == 0)
Y:
	by = m.G1
	if by == 0 {
		goto Z
	}
	V = U
aa:
	bA = m.G1
	at = 0
	if base.B2i32(bA == at)|base.B2i32(i == at) != 0 {
		goto ab
	}
ac:
	bC = m.G1
	if bC == 0 {
		goto ad
	}
	au = V
ae:
	bD = m.G1
	if bD == 0 {
		goto af
	}
	j = au
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
ai:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(i == 1) != 0 {
		goto aj
	}
	ac = g
ak:
	bI = m.G1
	if bI == 0 {
		goto al
	}
	ad = ac
am:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 2) != 0 {
		goto an
	}
	ae = ad
ao:
	bL = m.G1
	if bL == 0 {
		goto ap
	}
	af = ae
aq:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 3) != 0 {
		goto ar
	}
as:
	bO = m.G1
	if bO == 0 {
		goto at
	}
	aE = af
au:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto av
	}
	ax = c
aw:
	bS = m.G1
	if bS == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b2 = m.G1
	if b2 == 1 {
		k = w
		l = x
		n = K
		s = N
		o = 3
		goto a
	}
	D = q
	goto Q
T:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(T)))
	bp = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cr = *(*float64)(unsafe.Add(a, uint32(T)+8))
	c = bo
	aq = bp
	g = cr
	goto U
c:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = z
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(W))) = c
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = y
	*(*float64)(unsafe.Add(a, uint32(W)+8)) = C
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	q = float64(0)
	goto b
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	i = bw
	goto W
X:
	U = aq
	goto Y
Z:
	if U == 0 {
		goto ay
	}
az:
	ar = 0
	as = base.B2i32(c&1 == ar)
	if as == ar {
		goto aA
	}
	V = as
	goto aa
ay:
	bz = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		au = bz
		goto ae
	}
	goto az
aA:
	q = base.F64_convert_i32_s(c >> 1)
	goto b
ab:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		y = V
		C = g
		z = 0
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	j = bE&31 - 4
	goto ag
ah:
	switch j {
	case 0:
		goto aB
	case 1:
		af = g
		goto aq
	default:
		aE = g
		goto au
	case 6:
	case 11:
		ad = g
		goto am
	}
	goto ai
aB:
	cs = *(*float64)(unsafe.Add(a, uint32(c+12)))
	q = cs
	goto b
aj:
	m.StepsLeft = b - 1
	ct = Fn1650(m, c)
	a = m.M
	b = m.StepsLeft
	av = 1
	bH = m.G1
	if bH == av {
		y = j
		C = g
		z = av
		goto c
	}
	ac = ct
	goto ak
al:
	q = ac
	goto b
an:
	m.StepsLeft = b - 1
	cu = Fn4468(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		y = j
		C = ad
		z = 2
		goto c
	}
	ae = cu
	goto ao
ap:
	q = ae
	goto b
ar:
	m.StepsLeft = b - 1
	Fn2388(m, c, 16795689)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		y = j
		C = af
		z = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	aw = 4
	m.StepsLeft = b - 1
	bQ = Fn4447(m, c, aw, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		y = j
		C = aE
		z = aw
		goto c
	}
	ax = bQ
	goto aw
ax:
	cv = *(*float64)(unsafe.Add(a, uint32(ax+12)))
	q = cv
	goto b
R:
	ay = base.B2i32(base.F64_gt(D, float64(0)) == 0)
	if base.F64_gt(D, float64(0)) == 0 {
		aD = ay
		aa = x
		aF = D
		goto J
	}
	az = ay
	goto S
C:
	if base.F64_le(r, float64(0)) != 0 {
		goto aC
	}
	aG = base.I64_trunc_sat_f64_u(base.F64_mul(r, float64(1e+09)))
aD:
	if base.F64_ge(r, float64(9.223372036854776e+18)) != 0 {
		goto aE
	}
	aH = aG
aF:
	*(*int64)(unsafe.Add(a, uint32(d+404))) = aH
	aB = *(*int32)(unsafe.Add(a, _consts[71]))
	b5 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	L = base.B2i32(aB != b5)
	X = aB
	goto D
aC:
	aG = 0
	goto aD
aE:
	aH = -1
	goto aF
E:
	if L != 0 {
		A = L
		goto d
	}
	b7 = base.B2i32(d == 0)
	if d == 0 {
		A = b7
		goto d
	}
	aC = d & 3
	if aC != 0 {
		A = aC
		goto d
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	Y = b8 & 8
	if Y != 0 {
		A = Y
		goto d
	}
	Z = Y
	goto F
G:
	m.StepsLeft = b - 1
	Fn6784(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = Z
		l = X
		n = K
		s = r
		o = 4
		goto a
	}
	goto H
I:
	m.G0 = e + 32
	m.StepsLeft = b
	return d
K:
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	cd = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16959223, e)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = ab
		l = aa
		n = K
		s = aF
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ay, az, aA, aB, aC, f, aD, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var j, k, c, r, N, O, P, Q, z, aM, aN, aO, aP, aQ, aR, aS int32
	var A, aT, aU, e, o, aV, aW, s, aX, t, aY, R, u, aZ, B, l int32
	var S, T, U, V, C, W, X, Y, D, Z, aa, a0, p, ab, a1, a2 int32
	var v, w, a3, ac, a4, a5, n, a6, E, a7, ad, x, a8, ae, a9, af int32
	var ba, y, bb, ag, ah, F, bc, ai, d, aj, bd, G, be, ak, H, bf int32
	var bg, bh, bi, bj, al, am, an, bk, ao, ap, I, J, g, bl, aq, ar int32
	var K, L, bm, as, bn, at, au, av, aw, bo, bp, bq, br, bs, bt, h int32
	var bu, bv, bw int32
	var q, ax int64
	i = 0
	ay = m.G1
	if ay == 2 {
		goto h
	}
	j = l0
	k = l1
	c = l2
	r = l3
	N = i
	O = i
	P = i
	Q = i
	z = i
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	A = i
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	e = N
	o = P
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	v = O
	w = Q
o:
	a3 = m.G1
	ac = 0
	if base.B2i32(a3 == ac)|base.B2i32(A == ac) != 0 {
		goto p
	}
	n = v
q:
	a6 = m.G1
	if a6 != 0 {
		goto r
	}
	E = base.B2i32(0 <= n)
s:
	a7 = m.G1
	if a7 == 0 {
		goto t
	}
	x = c
u:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(A == 1) != 0 {
		goto v
	}
	y = n
w:
	bb = m.G1
	if bb|y == 0 {
		al = x
		am = r
		an = y
		goto x
	}
	ag = x
	ah = r
	F = y
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	al = ag
	am = ah
	an = F
x:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	aq = an
	ar = o
B:
	K = aq
	L = ar
d:
	bm = m.G1
	if bm == 0 {
		goto C
	}
D:
	as = K
E:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 36
	aC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = aD
	k = aL
	c = aE
	r = aF
	N = aG
	O = aH
	P = aI
	Q = aJ
	z = aK
	goto i
e:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aw
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = au
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = av
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
	m.StepsLeft = b
	return 0
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	A = aS
	goto k
l:
	m.StepsLeft = b - 1
	aU = Fn8209(m, 44)
	a = m.M
	b = m.StepsLeft
	e = aU
	o = 0
	goto m
n:
	if e == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	q = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = q
	*(*int64)(unsafe.Add(a, uint32(e+12))) = q
	*(*int64)(unsafe.Add(a, uint32(e+20))) = q
	*(*int64)(unsafe.Add(a, uint32(e+28))) = q
	*(*int64)(unsafe.Add(a, uint32(e+36))) = q
	if c&3 == 0 {
		l = c
		goto b
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aW == 0 {
		goto H
	}
	s = c + 1
	if s&3 == 0 {
		l = s
		goto b
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aX == 0 {
		p = s
		goto c
	}
	t = c + 2
	if t&3 == 0 {
		l = t
		goto b
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aY == 0 {
		p = t
		goto c
	}
	R = 3
	u = c + R
	if u&R == 0 {
		l = u
		goto b
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aZ == 0 {
		p = u
		goto c
	}
	B = c + 4
	if B&3 != 0 {
		p = B
		goto c
	}
	l = B
b:
	S = l - 5
	T = l - 4
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 4
	V = S + U
	C = T + U
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = C
		goto I
	}
	Y = V
	D = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = 1
	aa = Y + Z
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a0 != 0 {
		Y = aa
		D = D + Z
		goto J
	}
	p = aa
c:
	ab = p - c
K:
	a1 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+44)))
	v = a2
	w = ab + c
	goto o
G:
	K = -5
	L = o
	goto d
H:
	ab = 0
	goto K
p:
	m.StepsLeft = b - 1
	a4 = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, 18031824, c, w)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		at = c
		au = v
		av = z
		aw = 0
		goto e
	}
	n = a4
	goto q
r:
	E = z
	goto s
t:
	if E != 0 {
		x = 0
		goto u
	}
	ad = k + 44
	*(*int32)(unsafe.Add(a, uint32(ad))) = w
	*(*int32)(unsafe.Add(a, uint32(k+40))) = c
	ag = c
	ah = ad
	F = n
	goto y
v:
	ae = 0
	m.StepsLeft = b - 1
	a9 = Fn5539(m, e, n, ae, ae, k)
	a = m.M
	b = m.StepsLeft
	af = 1
	ba = m.G1
	if ba == af {
		at = x
		au = n
		av = E
		aw = af
		goto e
	}
	y = a9
	goto w
z:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if ai == 0 {
		goto f
	}
	d = ai
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 2 <= uint32(aj-8) {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(d+4)))
	m.StepsLeft = b - 1
	Fn5512(m, be)
	a = m.M
	b = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		d = ak
		goto L
	}
f:
	K = F
	L = o
	goto d
a:
	m.StepsLeft = b - 1
	Fn8210(m, d)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	bj = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, bj)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	bi = *(*int32)(unsafe.Add(a, uint32(d+36)))
	m.StepsLeft = b - 1
	Fn8210(m, bi)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	bh = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5512(m, bh)
	a = m.M
	b = m.StepsLeft
	goto a
Q:
	bg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn5512(m, bg)
	a = m.M
	b = m.StepsLeft
	goto a
R:
	H = *(*int32)(unsafe.Add(a, uint32(d+40)))
	if H == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	Fn8210(m, bf)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8210(m, H)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	switch aj {
	case 0:
	case 1:
		goto R
	default:
		goto a
	case 4:
		goto O
	case 5:
		goto Q
	case 6:
		goto P
	case 7:
		goto N
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if bd == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if G == 0 {
		goto a
	}
	if G == d+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn8210(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
A:
	ao = -1
	switch am - 42 {
	case 0:
		I = al
		J = ao
	case 1:
		goto S
	default:
		as = -11
		goto E
	case 8:
		goto T
	}
g:
	m.StepsLeft = b - 1
	g = Fn8209(m, 44)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(g))) = 5
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(g+24))) = ax
	*(*int32)(unsafe.Add(a, uint32(g+20))) = 1
	*(*int32)(unsafe.Add(a, uint32(g+16))) = J
	*(*int32)(unsafe.Add(a, uint32(g+12))) = I
	*(*int64)(unsafe.Add(a, uint32(g+32))) = ax
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g+8))) = bl
	aq = 0
	ar = g
	goto B
T:
	ap = 2
	I = ap
	J = ap
	goto g
S:
	I = 1
	J = ao
	goto g
U:
	m.StepsLeft = b
	return -5
C:
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	goto D
F:
	m.StepsLeft = b
	return as
}
func Fn5692(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bg, bh, bi, bj, bk, r, bl, bm, bn, bo, bp, bq, c, ax, ad int32
	var ae, ay, g, br, bs, bt, bu, bv, bw, bx, f, by, bz, az, aA, x int32
	var J, bA, aB, af, bB, aC, aD, K, h, bC, aE, ag, bD, bE, bF, bG int32
	var bH, y, bI, bJ, bK, bL, bM, ah, ai, L, aF, aG, bN, bO, bP, bQ int32
	var bR, bS, bT, aH, bU, bV, aj, aI, bW, bX, bY, ak, al, bZ, aJ, b0 int32
	var b1, aK, b2, b3, b4, b5, b6, b7, b8, z, b9, ca, cb, aL, cc, e int32
	var cd, aM, ce, aN, cf, aO, am, i, cg, ch, aP, ci, aQ, cj, s, ck int32
	var cl, aR, aS, N, an, j, cm, O, ao, ap, cn, co, cp, aT, cq, aq int32
	var cr, aU, cs, A, B, ct, aV, cu, C, cv, cw, cx, cy, cz, P, cA int32
	var cB, cC, cD, d, aW, D, Q, cE, cF, cG, cH, cI, cJ, cK, E, cL int32
	var t, cM, ar, aX, aY, aZ, R, u, v, cN, as, a0, cO, a1, cP, cQ int32
	var cR, a2, cS, a3, cT, F, cU, cV, cW, a4, cX, cY, G, H, I, cZ int32
	var c0, c1, a5, a6, a7, c2, c3, at, c4, c5, c6, S, T, U, V, W int32
	var c7, c8, c9, da, db, dc, X, dd, de, df, a8, dg, a9, au, dh, ba int32
	var di, dj, dk, dl, dm, dn, do, bb, dp, dq, dr, ds, dt, du, dv, bc int32
	var dw, dx, Y, dy, bd, dz, dA, av, dB, dC, dD, dE, dF, dG, be, dH int32
	var dI, dJ, dK, dL, bf, dM, aw, dN, Z, dO, dP, dQ, aa, ab, ac, dR int32
	var dS, dT, k, l, n, o, p, dU, dV, dW, dX, dY, dZ, w, d0, d1 int32
	var d2 int32
	_ = cW
	q = 0
	bg = m.G1
	if bg == 2 {
		goto k
	}
	c = l0
	ax = q
	ad = q
	ae = q
	ay = q
	g = q
l:
	br = m.G1
	if br == 2 {
		goto m
	}
	f = q
n:
	by = m.G1
	if by == 0 {
		goto o
	}
	K = ax
	h = ay
p:
	bC = m.G1
	aE = 0
	if base.B2i32(bC == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	e = ae
r:
	cd = m.G1
	if cd == 0 {
		goto s
	}
	am = K
	i = ad
t:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	aQ = am
v:
	cj = m.G1
	if cj != 0 {
		goto w
	}
	s = base.B2i32(c == 0)
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	N = s
	an = i
	j = g
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	ap = an
B:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	aT = ap
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	A = N
	B = aT
H:
	ct = m.G1
	if A != 0 {
		goto I
	}
	aV = 1
J:
	if aV != 0 {
		goto K
	}
	au = A
L:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
	aw = au
N:
	dN = m.G1
	if dN == 0 {
		goto O
	}
	Z = aw
P:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
R:
	dQ = m.G1
	if dQ == 0 {
		goto S
	}
	aa = Z
	ab = B
	ac = j
d:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
U:
	dT = m.G1
	if dT == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(r)))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bl
	ax = bq
	ad = bm
	ae = bo
	ay = bn
	g = bp
	goto l
a:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = p
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = c
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = o
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	m.StepsLeft = b
	return 0
m:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	f = bx
	goto n
o:
	bz = m.G0
	az = bz - 16
	m.G0 = az
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	x = c + 4
b:
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if J == 0 {
		goto W
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	if bA&8220 != 0 {
		goto X
	}
	aC = J
Y:
	aD = aC
Z:
	K = aD
	h = az
	goto p
f:
	switch c {
	case 0:
		x = 18652948
		goto b
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if c&1 != 0 {
		goto ac
	}
	aA = 18654428
ad:
	x = aA
	goto b
ab:
	x = 18652944
	goto b
aa:
	x = 18652940
	goto b
ac:
	aA = 18652876
	goto ad
W:
	aD = 0
	goto Z
X:
	aB = J
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aB+20)))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bB&8220 != 0 {
		aB = af
		goto ae
	}
	aC = af
	goto Y
q:
	ag = 0
	bD = m.G1
	if bD == 2 {
		goto af
	}
	ah = K
	ai = 24
	L = 18004156
	aF = ag
	aG = ag
ag:
	bN = m.G1
	if bN == 2 {
		goto ah
	}
	aH = ag
ai:
	bU = m.G1
	if bU == 0 {
		goto aj
	}
	ak = aF
	al = aG
ak:
	bZ = m.G1
	aJ = 0
	if base.B2i32(bZ == aJ)|base.B2i32(aH == aJ) != 0 {
		goto al
	}
	aK = L
am:
	b2 = m.G1
	if b2 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cc = m.G1
	if cc == 1 {
		k = K
		l = ad
		n = ae
		o = g
		p = 0
		goto a
	}
	e = aL
	goto r
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ah = bI
	ai = bJ
	L = bK
	aF = bM
	aG = bL
	goto ag
ao:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ak
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	aL = 0
	goto g
ah:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	aH = bT
	goto ai
aj:
	bV = m.G0
	aj = bV - 16
	m.G0 = aj
	aI = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aI
	bW = *(*int32)(unsafe.Add(a, uint32(aI+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	ak = bY
	al = aj
	goto ak
al:
	m.StepsLeft = b - 1
	b0 = Fn2826(m, ak, ah, ai, L)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ao
	}
	aK = b0
	goto am
an:
	m.G0 = al + 16
	aL = aK
	goto g
s:
	aM = e + 20
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	aN = ce & 1
	if aN != 0 {
		goto ap
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = cf
aq:
	am = aN
	i = aO
	goto t
ap:
	aO = aM
	goto aq
u:
	m.StepsLeft = b - 1
	ch = Fn5846(m, i, 18004228, 0)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ci = m.G1
	if ci == aP {
		k = am
		l = i
		n = e
		o = g
		p = aP
		goto a
	}
	aQ = ch
	goto v
w:
	s = aQ
	goto x
y:
	if s != 0 {
		aa = s
		ab = i
		ac = g
		goto d
	}
	if c&3 != 0 {
		aa = s
		ab = i
		ac = g
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&31 != 12 {
		aa = s
		ab = i
		ac = g
		goto d
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aS = aR & -2
	N = aS
	an = aS
	j = aR
	goto z
A:
	O = an
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 18004156 {
		aT = O
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if ao != 0 {
		O = ao
		goto ar
	}
	ap = ao
	goto B
C:
	m.StepsLeft = b - 1
	Fn2371(m, N, 18004156)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		k = N
		l = ap
		n = e
		o = j
		p = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	aq = c + 20
	if j&1 != 0 {
		goto as
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	aU = cr
at:
	cs = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	A = base.B2i32(cs != 18004220)
	B = aq
	goto H
as:
	aU = aq
	goto at
I:
	aV = ct
	goto J
K:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 3) != 0 {
		goto au
	}
	a9 = A
av:
	au = a9
	goto L
au:
	C = 0
	cv = m.G1
	if cv == 2 {
		goto aw
	}
	d = e
	aW = C
	D = C
	Q = C
ax:
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	E = C
az:
	cL = m.G1
	if cL != 0 {
		goto aA
	}
	t = base.B2i32(d == 0)
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	aZ = C
	R = t
	u = D
	v = Q
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
aF:
	cO = m.G1
	a1 = 0
	if base.B2i32(cO == a1)|base.B2i32(E == a1) != 0 {
		goto aG
	}
aH:
	cQ = m.G1
	if cQ == 0 {
		goto aI
	}
aJ:
	cR = m.G1
	if cR == 0 {
		goto aK
	}
	F = R
aL:
	cU = m.G1
	if cU == 0 {
		goto aM
	}
aN:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(E == 1) != 0 {
		goto aO
	}
h:
	cY = m.G1
	if cY == 0 {
		goto aP
	}
	G = F
	H = u
	I = v
e:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(E == 2) != 0 {
		goto aQ
	}
aR:
	c1 = m.G1
	if c1 == 0 {
		goto aS
	}
	a5 = G
	a6 = H
	a7 = I
aT:
	c2 = m.G1
	if c2 == 0 {
		goto aU
	}
	at = d
aV:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(E == 3) != 0 {
		goto aW
	}
aX:
	c6 = m.G1
	if c6 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		k = A
		l = B
		n = e
		o = j
		p = 3
		goto a
	}
	a9 = a8
	goto av
aw:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 16
	cz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(P)))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	d = cA
	aW = cB
	D = cD
	Q = cC
	goto ax
c:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = W
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = U
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	a8 = 0
	goto i
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	E = cK
	goto az
aA:
	t = aW
	goto aB
aC:
	if t != 0 {
		G = t
		H = D
		I = Q
		goto e
	}
	if d&3 != 0 {
		G = t
		H = D
		I = Q
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar&31 != 12 {
		G = t
		H = D
		I = ar
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aY = aX & -2
	aZ = aY
	R = aY
	u = aX
	v = ar
	goto aD
aE:
	as = aZ
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 18004156 {
		goto aJ
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if a0 != 0 {
		as = a0
		goto aZ
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2371(m, R, 18004156)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		S = d
		T = R
		U = u
		V = v
		W = 0
		goto c
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	a2 = d + 20
	if u&1 != 0 {
		goto a0
	}
	cS = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cS
a1:
	cT = *(*int32)(unsafe.Add(a, uint32(a3+8)))
	F = base.B2i32(cT == 18004220)
	goto aL
a0:
	a3 = a2
	goto a1
aM:
	if F != 0 {
		goto h
	}
	if 33554432 <= uint32(v) {
		a5 = F
		a6 = u
		a7 = v
		goto aT
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	cW = Fn5727(m, d, 18004220)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cX = m.G1
	if cX == a4 {
		S = d
		T = F
		U = u
		V = v
		W = a4
		goto c
	}
	goto h
aP:
	a8 = d
	goto i
aQ:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16793575)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		S = d
		T = G
		U = H
		V = I
		W = 2
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	c3 = *(*int32)(unsafe.Add(a, _consts[53]))
	at = c3
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16828621, 0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		S = at
		T = a5
		U = a6
		V = a7
		W = 3
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	ba = 0
	di = m.G1
	if di == 2 {
		goto a2
	}
	bb = ba
a3:
	dp = m.G1
	if dp == 2 {
		goto a4
	}
	bc = ba
a5:
	dw = m.G1
	if dw == 0 {
		goto a6
	}
	Y = bb
a7:
	dy = m.G1
	bd = 0
	if base.B2i32(dy == bd)|base.B2i32(bc == bd) != 0 {
		goto a8
	}
	av = Y
a9:
	dB = m.G1
	if dB == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dM = m.G1
	if dM == 1 {
		k = au
		l = B
		n = e
		o = j
		p = 4
		goto a
	}
	aw = bf
	goto N
a2:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	bb = do
	goto a3
bb:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + be
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = Y
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + be
	bf = 0
	goto j
a4:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bc = dv
	goto a5
a6:
	dx = *(*int32)(unsafe.Add(a, _consts[65]))
	Y = dx
	goto a7
a8:
	m.StepsLeft = b - 1
	dz = Fn2815(m, Y, 8, 40)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto bb
	}
	av = dz
	goto a9
ba:
	*(*int64)(unsafe.Add(a, uint32(av+12))) = 2
	bf = av
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	Z = h + 4
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5658(m, c, 3428, Z)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		k = Z
		l = B
		n = e
		o = j
		p = 5
		goto a
	}
	goto R
S:
	m.G0 = h + 16
	m.StepsLeft = b
	return e
T:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		k = aa
		l = ab
		n = e
		o = ac
		p = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5935(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, av, aw, ax, ay, az, A, aA, aB, aC, c, B, P, aD, aE, aF int32
	var aG, aH, aI, aJ, C, aK, aL, p, aM, q, aN, Q, r, aO, D, d int32
	var R, S, T, U, E, V, W, X, F, Y, Z, aP, g, aa, s, aQ int32
	var ab, h, aR, aS, aT, aU, aV, i, aW, aX, aY, aZ, a0, t, ac, ad int32
	var ae, af, a1, a2, a3, a4, a5, a6, a7, u, a8, a9, ag, ah, ai, G int32
	var ba, bb, j, k, l, v, bc, aj, w, bd, ak, be, bf, n, bg, al int32
	var e, am, bh, an, x, bi, bj, ao, bk, f, bl, H, bm, ap, bn, bo int32
	var I, bp, bq, aq, br, J, K, L, N, bs, bt, bu, bv, bw, bx, o int32
	var by, bz, bA, ar, bB, y, bC, bD, as, bE, bF, at, au, bG, bH, bI int32
	var bJ, bK, bL, O, bM, bN, bO int32
	_ = bD
	z = 0
	av = m.G1
	if av == 2 {
		goto f
	}
	c = l0
	B = z
	P = z
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	C = z
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	s = P
k:
	aQ = m.G1
	ab = 0
	if base.B2i32(aQ == ab)|base.B2i32(C == ab) != 0 {
		goto l
	}
	y = B
m:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(C == 1) != 0 {
		goto n
	}
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 12
	az = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	aB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	c = aA
	B = aC
	P = aB
	goto g
d:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = au
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = c
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = at
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 12
	m.StepsLeft = b
	return 0
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	C = aJ
	goto i
j:
	if c&3 == 0 {
		d = c
		goto a
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aL == 0 {
		goto q
	}
	p = c + 1
	if p&3 == 0 {
		d = p
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aM == 0 {
		g = p
		goto b
	}
	q = c + 2
	if q&3 == 0 {
		d = q
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aN == 0 {
		g = q
		goto b
	}
	Q = 3
	r = c + Q
	if r&Q == 0 {
		d = r
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aO == 0 {
		g = r
		goto b
	}
	D = c + 4
	if D&3 != 0 {
		g = D
		goto b
	}
	d = D
a:
	R = d - 5
	S = d - 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 4
	U = R + T
	E = S + T
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	W = -2139062144
	if (16843008-V|V)&W == W {
		R = U
		S = E
		goto r
	}
	X = U
	F = E
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = 1
	Z = X + Y
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aP != 0 {
		X = Z
		F = F + Y
		goto s
	}
	g = Z
b:
	aa = g - c
t:
	s = aa
	goto k
q:
	aa = 0
	goto t
l:
	h = 0
	aR = m.G1
	if aR == 2 {
		goto u
	}
	t = s
	ac = h
	ad = h
	ae = h
	af = h
v:
	a1 = m.G1
	if a1 == 2 {
		goto w
	}
	u = h
x:
	a8 = m.G1
	if a8 == 0 {
		goto y
	}
	j = ac
	k = ad
	l = ae
	v = af
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	w = t
B:
	bd = m.G1
	ak = 0
	if base.B2i32(bd == ak)|base.B2i32(u == ak) != 0 {
		goto C
	}
	n = j
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	e = w
	am = n
F:
	bh = m.G1
	if bh == 0 {
		goto G
	}
	x = am
H:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(u == 1) != 0 {
		goto I
	}
	f = x
J:
	bl = m.G1
	if bl == 0 {
		goto K
	}
	H = k
L:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(u == 2) != 0 {
		goto M
	}
	I = e
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
P:
	aq = f
Q:
	br = m.G1
	if br == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bB = m.G1
	if bB == 1 {
		at = B
		au = 0
		goto d
	}
	y = ar
	goto m
u:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = aW
	ac = a0
	ad = aX
	ae = aY
	af = aZ
	goto v
c:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = N
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 20
	ar = 0
	goto e
w:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	u = a7
	goto x
y:
	a9 = m.G0
	ag = a9 - 16
	m.G0 = ag
	ah = t + 17
	ai = 24
	if uint32(ai) < uint32(ah) {
		goto S
	}
	G = ai
T:
	m.StepsLeft = b - 1
	ba = Fn2931(m, G)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, _consts[5]))
	j = base.B2i32(ba == 0)
	k = G
	l = ag
	v = bb
	goto z
S:
	G = ah
	goto T
A:
	if j != 0 {
		e = t
		am = j
		goto F
	}
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aj
	w = aj
	goto B
C:
	m.StepsLeft = b - 1
	be = Fn2814(m, w, v, 5, k)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		J = w
		K = j
		L = k
		N = 0
		goto c
	}
	n = be
	goto D
E:
	al = 0
	*(*uint8)(unsafe.Add(a, uint32(n+16))) = uint8(al)
	*(*int32)(unsafe.Add(a, uint32(n+12))) = al
	aq = n
	goto Q
G:
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = an
	x = an
	goto H
I:
	m.StepsLeft = b - 1
	bj = Fn2814(m, x, v, 8197, 24)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bk = m.G1
	if bk == ao {
		J = e
		K = x
		L = k
		N = ao
		goto c
	}
	f = bj
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = e
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	H = f + 16
	goto L
M:
	ap = 1
	m.StepsLeft = b - 1
	bn = Fn2969(m, e, ap)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == ap {
		J = e
		K = f
		L = H
		N = 2
		goto c
	}
	I = bn
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(bq)
	goto P
R:
	m.G0 = l + 16
	ar = aq
	goto e
n:
	m.StepsLeft = b - 1
	bD = Fn5919(m, y, c, s)
	a = m.M
	b = m.StepsLeft
	as = 1
	bE = m.G1
	if bE == as {
		at = y
		au = as
		goto d
	}
	goto o
p:
	m.StepsLeft = b
	return y
}
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, G, ab, j, ac, ad, ae, af, ag, ah, ai, aj, ak, a1 int32
	var a2, a3, a4, a5, a6, a7, p, a8, a9, al, am, H, n, q, ba, r int32
	var I, s, an, ao, o, t, u, k, bb, J, v, i, bc, ap, aq, ar int32
	var K, L, bd, as, be, bf, N, bg, O, e, bh, bi, at, bj, w, bk int32
	var au, x, h, bl, y, bm, bn, bo, P, av, z, g, l, bp, bq, br int32
	var A, bs, bt, aw, ax, ay, bu, az, Q, R, aA, bv, bw, aB, S, aC int32
	var B, aD, aE, aF, aG, aH, aI, bx, C, D, E, F, by, aJ, T, bz int32
	var U, V, W, X, Y, Z, aa, bA, bB, bC, bD, bE, bF, d, bG, bH int32
	var bI int32
	f = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	G = l0
	ab = l1
	j = l2
	ac = f
	ad = f
	ae = f
	af = f
	ag = f
	ah = f
	ai = f
	aj = f
	ak = f
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	p = f
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	H = ac
	n = af
	q = ah
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	r = ai
l:
	I = G
	s = ab
	an = H
	ao = ad
	o = ae
	t = ag
	u = aj
	k = ak
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto n
	}
	v = an
	i = ao
o:
	bc = m.G1
	if bc == 0 {
		goto p
	}
	L = v
q:
	bd = m.G1
	as = 0
	if base.B2i32(bd == as)|base.B2i32(p == as) != 0 {
		goto r
	}
	N = i
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
u:
	O = L
	e = N
v:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	w = u
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	x = O
	h = t
z:
	bl = m.G1
	if bl == 0 {
		goto A
	}
	z = x
	g = o
	l = k
B:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	A = z
D:
	bs = m.G1
	if bs == 0 {
		goto E
	}
	aD = A
	aE = e
F:
	aF = aD
	aG = aE
	aH = g
	aI = l
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	C = aF
	D = aG
	E = aH
	F = aI
a:
	by = m.G1
	if by == 0 {
		goto I
	}
J:
	T = q
c:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 48
	aO = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	G = aP
	ab = a0
	j = aQ
	ac = aR
	ad = aS
	ae = aT
	af = aU
	ag = aV
	ah = aW
	ai = aX
	aj = aY
	ak = aZ
	goto f
b:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aa
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = Z
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 48
	m.StepsLeft = b
	return 0
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	p = a7
	goto h
i:
	a9 = m.G0
	al = a9 - 16
	m.G0 = al
	am = 0
	H = base.B2i32(G <= am)
	n = al
	q = am
	goto j
k:
	if H != 0 {
		T = q
		goto c
	}
	r = j + 16
	goto l
n:
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	v = base.B2i32(J == 0)
	i = J
	goto o
p:
	if v != 0 {
		K = v
		goto d
	}
	ap = i & 3
	if ap != 0 {
		K = ap
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	ar = base.B2i32(aq&31 == 5)
	if aq&31 == 5 {
		O = ar
		e = i
		goto v
	}
	K = ar
d:
	L = K
	goto q
r:
	m.StepsLeft = b - 1
	be = Fn4447(m, i, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		U = L
		V = i
		W = o
		X = t
		Y = u
		Z = k
		aa = 0
		goto b
	}
	N = be
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	goto u
w:
	m.StepsLeft = b - 1
	bi = Fn1953(m, j, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bj = m.G1
	if bj == at {
		U = O
		V = e
		W = o
		X = t
		Y = u
		Z = k
		aa = at
		goto b
	}
	w = bi
	goto x
y:
	au = *(*int32)(unsafe.Add(a, uint32(e+12)))
	x = base.B2i32(au == 0)
	h = au
	goto z
A:
	if x != 0 {
		aF = x
		aG = e
		aH = o
		aI = k
		goto G
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+12)))
	bm = base.B2i32(y < h)
	if y < h {
		C = bm
		D = e
		E = y
		F = k
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bn&32 != 0 {
		goto L
	}
	P = r
M:
	av = P + y
	z = P
	g = av - h
	l = av
	goto B
L:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	P = bo
	goto M
C:
	m.StepsLeft = b - 1
	bq = Fn5463(m, w, z, g, l)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		U = z
		V = e
		W = g
		X = h
		Y = w
		Z = l
		aa = 2
		goto b
	}
	A = bq
	goto D
E:
	bt = base.B2i32(A != g)
	if A != g {
		C = bt
		D = e
		E = g
		F = l
		goto a
	}
	aw = e + 16
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ay = base.B2i32(ax&32 == 0)
	if ax&32 == 0 {
		goto N
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aw)))
	az = bu
O:
	if h != 0 {
		goto P
	}
Q:
	B = 0
R:
	if B != 0 {
		C = B
		D = ay
		E = g
		F = l
		goto a
	}
	aD = B
	aE = ay
	goto F
N:
	az = aw
	goto O
P:
	Q = g
	R = az
	aA = h
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	aB = bv - bw
	if aB != 0 {
		B = aB
		goto R
	}
	S = 1
	aC = aA - S
	if aC != 0 {
		Q = Q + S
		R = R + S
		aA = aC
		goto S
	}
	goto Q
H:
	T = 6
	goto c
I:
	aJ = I - 1
	if aJ != 0 {
		I = aJ
		s = s + 4
		an = C
		ao = D
		o = E
		t = h
		u = w
		k = F
		goto m
	}
	goto J
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return T
}
func Fn6157(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aC, aD, aE, aF, aG, f, aH, aI, aJ, aK, aL, aM, aN, d, o int32
	var ac, p, ad, j, k, aO, aP, aQ, aR, aS, aT, aU, l, aV, ae, af int32
	var ag, q, aW, O, aX, aY, ah, D, aZ, P, ai, a0, a1, Q, aj, a2 int32
	var a3, R, ak, a4, a5, al, E, a6, S, T, g, U, n, a7, am, a8 int32
	var a9, r, ba, an, bb, bc, ao, bd, h, be, ap, s, F, t, bf, bg int32
	var bh, G, bi, bj, bk, u, c, aq, ar, V, bl, bm, as, at, H, I int32
	var bn, au, bo, bp, bq, av, J, br, aw, ax, bs, bt, W, ay, bu, K int32
	var v, L, X, Y, bv, bw, bx, N, by, bz, bA, az, aA, bB, bC, Z int32
	var aB, aa, ab, bD, bE, w, x, y, z, A, B, C, bF, bG, bH, bI int32
	var bJ, bK, i, bL, bM, bN int32
	e = 0
	aC = m.G1
	if aC == 2 {
		goto i
	}
	d = l0
	o = e
	ac = e
	p = e
	ad = e
	j = e
	k = e
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	l = e
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	g = d
	U = ac
	n = ad
n:
	a7 = m.G1
	am = 0
	if base.B2i32(a7 == am)|base.B2i32(l == am) != 0 {
		goto o
	}
	r = U
p:
	ba = m.G1
	if r != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
	c = g
	aq = o
	ar = r
	V = p
t:
	bl = m.G1
	if bl == 0 {
		goto u
	}
	H = aq
	I = ar
v:
	bn = m.G1
	if I != 0 {
		goto w
	}
	au = 1
x:
	if au != 0 {
		goto y
	}
	J = H
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	K = J
	v = I
	L = V
	X = j
	Y = k
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 4) != 0 {
		goto C
	}
	N = K
D:
	by = m.G1
	if by == 0 {
		goto E
	}
	aB = c
F:
	aa = aB
	ab = N
c:
	bD = m.G1
	if bD == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = aH
	o = aN
	ac = aI
	p = aJ
	ad = aK
	j = aL
	k = aM
	goto j
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = C
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = b
	return 0
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto l
m:
	ae = m.G0
	af = 16
	ag = ae - af
	m.G0 = ag
	q = 0
	aW = m.G0
	O = aW - af
	if d == q {
		goto b
	}
	if d&3 != 0 {
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&31 != 20 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	T = aY
d:
	g = T
	U = ae
	n = ag
	goto n
b:
	if 44799 < uint32(d) {
		goto H
	}
	ah = 8
I:
	D = int32(uint32(d) >> (uint(ah) % 32))
	if D == 0 {
		S = q
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(aZ) <= uint32(D) {
		S = q
		goto e
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = P
	ai = P + 20
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if a0&1 == 0 {
		goto J
	}
	Q = ai
K:
	aj = int32(uint32(D) >> 9)
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(a2) <= uint32(aj) {
		E = q
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = *(*int32)(unsafe.Add(a, uint32(a3+aj<<2)))
	if R == 0 {
		E = q
		goto f
	}
	ak = R + 20
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(R+16))))
	if a4&1 != 0 {
		goto L
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = a5
M:
	E = al + D&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = O + 12
	if E == 0 {
		goto N
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	S = a6
e:
	T = S
	goto d
H:
	ah = 12
	goto I
J:
	a1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	Q = a1
	goto K
L:
	al = ak
	goto M
N:
	T = 0
	goto d
o:
	m.StepsLeft = b - 1
	a8 = Fn6026(m, g)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		w = g
		x = o
		y = U
		z = p
		A = j
		B = k
		C = 0
		goto a
	}
	r = a8
	goto p
q:
	an = ba
	goto r
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(l == 1) != 0 {
		goto O
	}
	h = r
P:
	be = m.G1
	if be == 0 {
		goto Q
	}
	s = g
	F = o
	t = p
R:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 2) != 0 {
		goto S
	}
	G = F
T:
	bi = m.G1
	if bi == 0 {
		goto U
	}
	c = s
	aq = G
	ar = h
	V = t
	goto t
O:
	m.StepsLeft = b - 1
	bc = Fn6014(m, g)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bd = m.G1
	if bd == ao {
		w = g
		x = o
		y = r
		z = p
		A = j
		B = k
		C = ao
		goto a
	}
	h = bc
	goto P
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(h+12)))
	s = h + 16
	F = ap + 1
	t = ap
	goto R
S:
	m.StepsLeft = b - 1
	bg = Fn5882(m, h, F)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		w = s
		x = F
		y = h
		z = t
		A = j
		B = k
		C = 2
		goto a
	}
	G = bg
	goto T
U:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bj&32 != 0 {
		goto V
	}
	u = s
W:
	if t == 0 {
		aa = u
		ab = G
		goto c
	}
	base.MemoryCopy(m, u+1, u, t)
	aa = u
	ab = G
	goto c
V:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	u = bk
	goto W
u:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	as = 127
	at = int32(uint32(bm)>>22) & as
	H = at
	I = base.B2i32(at != as)
	goto v
w:
	au = bn
	goto x
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 3) != 0 {
		goto X
	}
	av = H
Y:
	J = av
	goto z
X:
	m.StepsLeft = b - 1
	bp = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		w = c
		x = H
		y = I
		z = V
		A = j
		B = k
		C = 3
		goto a
	}
	av = bp
	goto Y
A:
	aw = 0
	if J < aw {
		W = aw
		goto g
	}
	ax = J & 16777215
	bs = *(*int32)(unsafe.Add(a, _consts[8]))
	if bs <= ax {
		W = 0
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ax<<4)+uint32(_consts[9])))
	W = bt
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	K = W
	v = ay
	L = c + 16
	X = bu
	Y = ay + 1
	goto B
C:
	m.StepsLeft = b - 1
	bw = Fn5881(m, X, 0, Y, K)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		w = c
		x = K
		y = v
		z = L
		A = X
		B = Y
		C = 4
		goto a
	}
	N = bw
	goto D
E:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bz&32 != 0 {
		goto Z
	}
	az = L
aa:
	aA = N + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	if bB&32 != 0 {
		goto ab
	}
	Z = aA
ac:
	if v == 0 {
		goto h
	}
	if v == 0 {
		goto h
	}
	base.MemoryCopy(m, Z+1, az, v)
h:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	aB = Z
	goto F
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(L)))
	az = bA
	goto aa
ab:
	bC = *(*int32)(unsafe.Add(a, uint32(aA)))
	Z = bC
	goto ac
G:
	bE = 58
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(bE)
	m.G0 = n + 16
	m.StepsLeft = b
	return ab
}
func Fn6179(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, ai, aj, ak, al, am, p, an, ao, ap, aq, w, B, O, f, ar int32
	var as, at, au, av, aw, ax, e, ay, az, P, q, aA, Q, aB, aC, c int32
	var aD, n, aE, x, aF, aG, aH, aI, aJ, aK, aL, aM, l, aN, aO, aP int32
	var aQ, aR, aS, aT, R, aU, S, aV, C, aW, T, U, aX, aY, aZ, a0 int32
	var a1, a2, a3, V, a4, a5, a6, a7, a8, D, W, a9, r, ba, X, bb int32
	var bc, bd, y, be, bf, bg, s, bh, bi, bj, o, bk, bl, bm, t, bn int32
	var Y, bo, bp, Z, aa, ab, bq, E, F, G, br, bs, z, bt, bu, bv int32
	var ac, H, I, bw, bx, A, by, bz, bA, ad, ae, af, bB, bC, J, bD int32
	var bE, bF, g, h, i, j, bG, bH, bI, bJ, bK, bL, u, bM, bN, bO int32
	var bP, d, bQ, ag, K, L, N, ah, k int64
	v = 0
	ai = m.G1
	if ai == 2 {
		goto d
	}
	w = l0
	B = v
	O = v
	f = v
	d = 0
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	e = v
g:
	ay = m.G1
	if ay == 0 {
		goto h
	}
	q = O
i:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(e == Q) != 0 {
		goto j
	}
	c = w
k:
	aD = m.G1
	if aD != 0 {
		goto l
	}
	n = base.B2i32(c&1 == 0)
m:
	aE = m.G1
	if n|aE == 0 {
		goto n
	}
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 1) != 0 {
		goto o
	}
	r = n
p:
	ba = m.G1
	if r != 0 {
		goto q
	}
	X = 1
r:
	if X == 0 {
		ac = c
		H = r
		I = f
		N = d
		goto s
	}
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto t
	}
	y = r
u:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(e == 3) != 0 {
		goto v
	}
	s = y
w:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto x
	}
	o = f
y:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 5) != 0 {
		goto z
	}
	t = s
A:
	bn = m.G1
	Y = 0
	if base.B2i32(bn == Y)&base.B2i32(Y < t) != 0 {
		ad = c
		ae = t
		af = o
		ah = d
		goto B
	}
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
	ag = d
D:
	Z = c
	aa = t
	ab = o
	K = ag
E:
	bq = m.G1
	if bq == 0 {
		goto F
	}
	E = Z
	F = aa
	G = ab
	L = K
G:
	br = m.G1
	if br == 0 {
		goto H
	}
	z = E
I:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 7) != 0 {
		goto J
	}
K:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	ac = z
	H = F
	I = G
	N = L
s:
	bw = m.G1
	if bw == 0 {
		goto M
	}
	A = ac
N:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 8) != 0 {
		goto O
	}
P:
	bA = m.G1
	if bA == 0 {
		goto Q
	}
	ad = A
	ae = H
	af = I
	ah = N
B:
	bB = m.G1
	if bB == 0 {
		goto R
	}
	J = ad
S:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(e == 9) != 0 {
		goto T
	}
U:
	bF = m.G1
	if bF == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 24
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bP = *(*int64)(unsafe.Add(a, uint32(p)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	w = an
	B = aq
	O = ao
	f = ap
	d = bP
	goto e
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = j
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = i
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	e = ax
	goto g
h:
	az = m.G0
	P = az - 16
	m.G0 = P
	q = P
	goto i
j:
	m.StepsLeft = b - 1
	aB = Fn4451(m, w)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		g = w
		h = B
		i = f
		k = d
		j = 0
		goto a
	}
	c = aB
	goto k
l:
	n = B
	goto m
n:
	x = c >> 1
	if x < 0 {
		E = x
		F = n
		G = f
		L = d
		goto G
	}
	Z = x
	aa = n
	ab = f
	K = base.I64_extend_i32_u(x)
	goto E
o:
	aG = m.G1
	if aG == 2 {
		goto W
	}
	l = c
X:
	aN = m.G1
	if aN == 2 {
		goto Y
	}
	R = 0
Z:
	aU = m.G1
	if aU == 0 {
		goto aa
	}
	C = l
ab:
	aW = m.G1
	T = 0
	if base.B2i32(aW == T)|base.B2i32(R == T) != 0 {
		goto ac
	}
ad:
	aY = m.G1
	if aY == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	W = 1
	a9 = m.G1
	if a9 == W {
		g = c
		h = n
		i = f
		k = d
		j = W
		goto a
	}
	r = D
	goto p
W:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	l = aM
	goto X
af:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = U
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	V = 4
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + V
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = C
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + V
	D = 0
	goto b
Y:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	R = aT
	goto Z
aa:
	if l&1 != 0 {
		goto ag
	}
	if l == 0 {
		goto c
	}
	if l&2 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S&31 != 10 {
		goto c
	}
	D = base.B2i32(S&8192 == 0)
	goto b
ag:
	D = int32(uint32(l) >> 31)
	goto b
c:
	aV = *(*int32)(unsafe.Add(a, _consts[57]))
	C = aV
	goto ab
ac:
	U = 0
	m.StepsLeft = b - 1
	Fn2345(m, C, 16819254, U)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		goto af
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = ba
	goto r
t:
	m.StepsLeft = b - 1
	bc = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		g = c
		h = r
		i = f
		k = d
		j = 2
		goto a
	}
	y = bc
	goto u
v:
	m.StepsLeft = b - 1
	bf = Fn4307(m, c, y)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		g = c
		h = y
		i = f
		k = d
		j = 3
		goto a
	}
	s = bf
	goto w
x:
	m.StepsLeft = b - 1
	bi = Fn1640(m, -1)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		g = c
		h = s
		i = f
		k = d
		j = 4
		goto a
	}
	o = bi
	goto y
z:
	m.StepsLeft = b - 1
	bl = Fn1615(m, s, c, o)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = c
		h = s
		i = o
		k = d
		j = 5
		goto a
	}
	t = bl
	goto A
C:
	m.StepsLeft = b - 1
	bQ = Fn4282(m, c)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		g = c
		h = t
		i = o
		k = d
		j = 6
		goto a
	}
	ag = bQ
	goto D
F:
	m.G0 = q + 16
	m.StepsLeft = b
	return K
H:
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	bs = *(*int32)(unsafe.Add(a, _consts[6]))
	z = bs
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, z, 16874907, q)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		g = z
		h = F
		i = G
		k = L
		j = 7
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	A = bx
	goto N
O:
	m.StepsLeft = b - 1
	Fn2345(m, A, 16841707, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		g = A
		h = H
		i = I
		k = N
		j = 8
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = *(*int32)(unsafe.Add(a, _consts[6]))
	J = bC
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16865741, 0)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = J
		h = ae
		i = af
		k = ah
		j = 9
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ad, ae, af, ag, ah, f, ai, aj, ak, al, am, an, I, d, g int32
	var h, J, K, ao, ap, aq, ar, as, at, au, i, av, aw, L, N, w int32
	var l, n, ax, ay, O, az, P, Q, C, e, x, aA, y, D, E, aB int32
	var R, aC, aD, S, aE, T, aF, c, aG, F, z, U, G, aH, o, A int32
	var aI, V, aJ, aK, B, aL, aM, W, X, Y, aN, p, q, r, aO, aP int32
	var aQ, Z, aa, ab, aR, aS, H, aT, aU, aV, s, t, u, v, aW, aX int32
	var aY, aZ, a0, a1, j, a2, a3, a4 int32
	var ac, a5 int64
	k = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	I = l0
	d = l1
	g = k
	h = k
	J = k
	K = k
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	i = k
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	w = I
	l = J
	n = K
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	C = w
	e = g
	x = h
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	E = C
l:
	aB = m.G1
	R = 0
	if base.B2i32(aB == R)|base.B2i32(i == R) != 0 {
		goto m
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
	S = E
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	o = S
	A = x
r:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
t:
	aK = m.G1
	if aK != 0 {
		goto u
	}
	B = o + 44
v:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	W = B
	X = e
	Y = A
y:
	aN = m.G1
	if aN == 0 {
		goto z
	}
	p = W
	q = X
	r = Y
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	Z = p
	aa = q
	ab = r
D:
	aR = m.G1
	if aR == 0 {
		goto E
	}
	H = Z
F:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = *(*int32)(unsafe.Add(a, uint32(f)+16))
	an = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = ai
	d = aj
	g = an
	h = ak
	J = al
	K = am
	goto d
a:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = v
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = t
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	i = au
	goto f
g:
	aw = m.G0
	L = aw - 16
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	w = N & 131072
	l = L
	n = N
	goto h
i:
	if w != 0 {
		W = w
		X = g
		Y = h
		goto y
	}
	ay = base.B2i32(d == 0)
	if d == 0 {
		p = ay
		q = g
		r = h
		goto b
	}
	O = d & 3
	if O != 0 {
		p = O
		q = g
		r = h
		goto b
	}
	az = base.B2i32(n&31 != 12)
	if n&31 != 12 {
		p = az
		q = g
		r = h
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Q = P & -2
	C = Q
	e = Q
	x = P
	goto j
k:
	y = C
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 18008256 {
		S = y
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(y+52)))
	if D != 0 {
		y = D
		goto J
	}
	E = D
	goto l
m:
	m.StepsLeft = b - 1
	Fn2371(m, e, 18008256)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		s = E
		t = e
		u = x
		v = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = d + 20
	if x&1 == 0 {
		goto K
	}
	c = T
L:
	aG = *(*int32)(unsafe.Add(a, _consts[24]))
	ac = *(*int64)(unsafe.Add(a, uint32(aG+192)))
	F = c + 8
	a5 = *(*int64)(unsafe.Add(a, uint32(F)))
	if ac != a5 {
		goto M
	}
	G = F
N:
	aH = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aH == 0 {
		Z = c
		aa = e
		ab = G
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n | 131072
	o = c
	A = G
	goto r
K:
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	c = aF
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(F))) = ac
	z = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = z
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = U
	*(*int32)(unsafe.Add(a, uint32(c+40))) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(z))) = z
	G = z
	goto N
s:
	m.StepsLeft = b - 1
	Fn6397(m, o, 2147483647)
	a = m.M
	b = m.StepsLeft
	V = 1
	aJ = m.G1
	if aJ == V {
		s = o
		t = e
		u = A
		v = V
		goto a
	}
	goto t
u:
	B = o
	goto v
w:
	m.StepsLeft = b - 1
	Fn6397(m, B, 2147483647)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = B
		t = e
		u = A
		v = 2
		goto a
	}
	goto x
z:
	m.G0 = l + 16
	m.StepsLeft = b
	return d
A:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16851752)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = p
		t = q
		u = r
		v = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	aS = *(*int32)(unsafe.Add(a, _consts[57]))
	H = aS
	goto F
G:
	m.StepsLeft = b - 1
	Fn2345(m, H, 16876178, l)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		s = H
		t = aa
		u = ab
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6451(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aa, ab, ac, ad, ae, s, af, ag, ah, e, D, E, ai, aj, ak int32
	var al, am, an, ao, h, ap, aq, ar, i, j, as, F, at, au, k, av int32
	var aw, ax, G, l, H, I, ay, az, aA, aB, aC, aD, t, aE, aF, aG int32
	var c, g, J, aH, aI, aJ, aK, aL, aM, aN, u, aO, f, aP, aQ, K int32
	var L, N, n, o, aR, v, O, aS, P, aT, aU, aV, Q, aW, w, aX int32
	var aY, R, p, q, aZ, S, a0, a1, T, U, V, a2, a3, a4, a5, a6 int32
	var a7, x, a8, a9, ba, W, X, bb, r, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, y, bl, bm, bn, bo, bp, bq, br, bs, Y, bt, bu, bv, bw int32
	var bx, by, bz, Z, bA, bB, bC, bD, bE, bF, bG, bH, z, A, B, bI int32
	var bJ, bK, bL, bM, bN, C, bO, bP, bQ int32
	d = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	e = l0
	D = d
	E = d
g:
	ai = m.G1
	if ai == 2 {
		goto h
	}
	h = d
i:
	ap = m.G1
	if ap == 0 {
		goto j
	}
	i = D
	j = E
k:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(h == F) != 0 {
		goto l
	}
	k = i
m:
	av = m.G1
	aw = m.G1
	if aw != 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e+8)))
	G = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	l = G
	H = base.B2i32(G == 2)
o:
	if H != 0 {
		goto p
	}
	I = 1
q:
	if I == 0 {
		goto c
	}
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	r = l
s:
	bc = m.G1
	if base.B2i32(bc == 0)&base.B2i32(r == 2) != 0 {
		goto c
	}
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
u:
	bG = m.G1
	if bG == 0 {
		goto v
	}
c:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 12
	ae = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = af
	D = ah
	E = ag
	goto g
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = B
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(C))) = z
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = j
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	m.StepsLeft = b
	return 0
h:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto i
j:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = *(*int32)(unsafe.Add(a, uint32(e+4)))
	i = ar
	j = aq
	goto k
l:
	m.StepsLeft = b - 1
	at = m.T0[j].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		z = e
		A = i
		B = 0
		goto a
	}
	k = at
	goto m
n:
	l = e
	H = j
	goto o
p:
	I = av
	goto q
r:
	az = m.G1
	if az == 2 {
		goto x
	}
	c = l
	g = d
	J = d
y:
	aH = m.G1
	if aH == 2 {
		goto z
	}
	u = d
A:
	aO = m.G1
	if aO != 0 {
		goto B
	}
	f = base.B2i32(c == 0)
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	N = d
	n = g
	o = f
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
G:
	aS = m.G1
	P = 0
	if base.B2i32(aS == P)|base.B2i32(u == P) != 0 {
		goto H
	}
I:
	aU = m.G1
	if aU == 0 {
		goto J
	}
K:
	aV = m.G1
	if aV == 0 {
		goto L
	}
	p = n
	q = o
b:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(u == 1) != 0 {
		goto M
	}
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	X = 1
	bb = m.G1
	if bb == X {
		z = l
		A = k
		B = X
		goto a
	}
	r = W
	goto s
x:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 12
	aD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c = aE
	g = aG
	J = aF
	goto y
e:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = V
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = T
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 12
	W = 0
	goto d
z:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	u = aN
	goto A
B:
	f = J
	goto C
D:
	if f != 0 {
		p = g
		q = f
		goto b
	}
	if c&3 != 0 {
		p = g
		q = f
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		p = g
		q = f
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+16)))
	L = K & -2
	N = L
	n = K
	o = L
	goto E
F:
	v = N
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == 18004028 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+52)))
	if O != 0 {
		v = O
		goto P
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2371(m, o, 18004028)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		T = n
		U = o
		V = 0
		goto e
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Q = c + 20
	if n&1 == 0 {
		goto Q
	}
	w = Q
R:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w+8))))
	if aX == 1 {
		goto S
	}
	R = 2
T:
	W = R
	goto d
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(Q)))
	w = aW
	goto R
S:
	aY = *(*int32)(unsafe.Add(a, uint32(w+4)))
	R = aY
	goto T
M:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793804)
	a = m.M
	b = m.StepsLeft
	S = 1
	a0 = m.G1
	if a0 == S {
		T = p
		U = q
		V = S
		goto e
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	be = m.G1
	if be == 2 {
		goto U
	}
	y = r
V:
	bl = m.G1
	bm = m.G1
	if bm == 2 {
		goto W
	}
	Y = 0
X:
	if base.B2i32(bl == 0)|base.B2i32(Y == 0) != 0 {
		goto Y
	}
Z:
	bu = m.G1
	if bu == 0 {
		goto aa
	}
ab:
	bF = m.G1
	if bF == 1 {
		z = r
		A = k
		B = 2
		goto a
	}
	goto u
U:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	y = bk
	goto V
ac:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + Z
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = y
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + Z
	goto ab
W:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	Y = bs
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2486(m, y, 6, 10)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto ac
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.StepsLeft = b
	return k
}
func Fn6501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, bh, c, e int32
	var E, ai, aj, aw, h, bi, k, bj, bk, bl, bm, bn, bo, bp, l, bq int32
	var ax, F, br, bs, bt, bu, bv, G, bw, bx, by, bz, f, n, s, ay int32
	var bA, bB, bC, bD, bE, bF, bG, ak, bH, o, bI, bJ, az, aA, aB, H int32
	var I, bK, al, aC, bL, aD, bM, bN, bO, aE, bP, aF, J, K, bQ, bR int32
	var am, bS, aG, bT, bU, aH, aI, aJ, aK, bV, bW, bX, bY, bZ, b0, L int32
	var b1, b2, b3, aL, b4, d, b5, aM, p, N, b6, q, b7, aN, an, aO int32
	var b8, b9, ca, O, P, Q, R, t, i, cb, cc, aP, cd, S, ce, aQ int32
	var aR, aS, T, U, aT, u, aU, cf, V, ao, cg, ch, aV, ci, W, X int32
	var Y, Z, cj, ck, cl, aa, cm, aW, aX, ab, ac, ad, ae, af, v, ag int32
	var cn, ah, ap, aq, ar, as, at, au, co, aY, cp, cq, aZ, a0, a1, a2 int32
	var a3, a4, a5, cr, cs, av, ct, cu, cv, w, x, y, z, A, B, C int32
	var D, cw, cx, cy, cz, cA, cB, j, cC, cD, cE int32
	r = 0
	a6 = m.G1
	if a6 == 2 {
		goto f
	}
	c = l0
	e = l1
	E = l2
	ai = r
	aj = r
	aw = r
	h = r
g:
	bi = m.G1
	if bi != 0 {
		goto h
	}
	k = 0
i:
	bj = m.G1
	if bj == 2 {
		goto j
	}
	l = r
k:
	bq = m.G1
	ax = 0
	if base.B2i32(bq == ax)|base.B2i32(l == ax) != 0 {
		goto l
	}
	d = aj
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	p = E
	N = ai
o:
	b6 = m.G1
	if b6 == 0 {
		goto p
	}
	O = c
	P = e
	Q = p
	R = N
	t = k
	i = h
q:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	S = P
s:
	ce = m.G1
	if ce == 0 {
		goto t
	}
	aR = S
	aS = Q
	T = R
u:
	U = O
	aT = aR
	u = aS
	aU = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = m.G1
	if cf == 0 {
		goto w
	}
	W = U
	X = aT
	Y = u
	Z = aU
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	aa = X
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	aX = aa
B:
	ab = W
	ac = aX
	ad = Y
	ae = T
	af = Z
	v = t
	ag = i
b:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	ah = ab
	ap = ac
	aq = ad
	ar = ae
	as = af
	at = v
	au = ag
D:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	cq = m.G1
	if cq == 0 {
		goto G
	}
	aZ = ah
	a0 = ap
	a1 = aq
	a2 = ar
	a3 = as
	a4 = at
	a5 = au
H:
	cr = m.G1
	if cr == 0 {
		goto I
	}
	av = aZ
J:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
L:
	cv = m.G1
	if cv == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bb
	e = bh
	E = bc
	ai = bd
	aj = be
	aw = bf
	h = bg
	goto g
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = D
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = C
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 28
	m.StepsLeft = b
	return 0
h:
	k = aw
	goto i
j:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	l = bp
	goto k
l:
	F = 0
	br = m.G1
	if br == 2 {
		goto N
	}
	f = E
	n = 18012304
	s = F
	ay = F
O:
	bA = m.G1
	if bA == 2 {
		goto P
	}
	ak = F
Q:
	bH = m.G1
	if bH != 0 {
		goto R
	}
	o = base.B2i32(f == 0)
S:
	bI = m.G1
	if bI == 0 {
		goto T
	}
	aB = F
	H = s
	I = o
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
W:
	bL = m.G1
	aD = 0
	if base.B2i32(bL == aD)|base.B2i32(ak == aD) != 0 {
		goto X
	}
Y:
	bN = m.G1
	if bN == 0 {
		goto Z
	}
aa:
	bO = m.G1
	if bO == 0 {
		goto ab
	}
	J = H
	K = I
c:
	bQ = m.G1
	if bQ == 0 {
		goto ac
	}
	am = n
ad:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(ak == 1) != 0 {
		goto ae
	}
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		w = c
		x = e
		y = E
		z = ai
		A = aj
		B = k
		C = h
		D = 0
		goto a
	}
	d = aL
	goto m
N:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 16
	bv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(G)))
	bx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	by = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	f = bw
	n = bx
	s = bz
	ay = by
	goto O
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aK
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aI
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 16
	aL = 0
	goto d
P:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = bG
	goto Q
R:
	o = ay
	goto S
T:
	if o != 0 {
		J = s
		K = o
		goto c
	}
	if f&3 != 0 {
		J = s
		K = o
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bJ&31 != 12 {
		J = s
		K = o
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aA = az & -2
	aB = aA
	H = az
	I = aA
	goto U
V:
	al = aB
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == al {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aC != 0 {
		al = aC
		goto ah
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn2371(m, I, n)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		aH = n
		aI = H
		aJ = I
		aK = 0
		goto e
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aE = f + 20
	if H&1 != 0 {
		goto ai
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = bP
aj:
	aL = aF
	goto d
ai:
	aF = aE
	goto aj
ac:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	am = bR
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2372(m, f, am)
	a = m.M
	b = m.StepsLeft
	aG = 1
	bT = m.G1
	if bT == aG {
		aH = am
		aI = J
		aJ = K
		aK = aG
		goto e
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aM = *(*int32)(unsafe.Add(a, uint32(d+180)))
	p = aM
	N = base.B2i32(aM == 0)
	goto o
p:
	if N != 0 {
		ab = c
		ac = e
		ad = p
		ae = N
		af = d
		v = k
		ag = h
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if q&8192 != 0 {
		goto ak
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	aN = b7
al:
	if aN == 0 {
		ab = c
		ac = e
		ad = p
		ae = q
		af = d
		v = k
		ag = h
		goto b
	}
	an = base.B2i32(2 <= uint32(c))
	if 2 <= uint32(c) {
		ah = c
		ap = e
		aq = an
		ar = q
		as = d
		at = k
		au = h
		goto D
	}
	aO = 6
	b8 = base.B2i32(c == 0)
	if c == 0 {
		ab = b8
		ac = e
		ad = an
		ae = q
		af = d
		v = aO
		ag = h
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ca = *(*int32)(unsafe.Add(a, _consts[72]))
	O = 0
	P = ca
	Q = an
	R = q
	t = aO
	i = b9
	goto q
ak:
	aN = int32(uint32(q)>>15) & 127
	goto al
r:
	m.StepsLeft = b - 1
	cc = Fn4428(m, i, P)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cd = m.G1
	if cd == aP {
		w = O
		x = P
		y = Q
		z = R
		A = d
		B = t
		C = i
		D = aP
		goto a
	}
	S = cc
	goto s
t:
	aQ = base.B2i32(S == 0)
	if S == 0 {
		aZ = O
		a0 = aQ
		a1 = Q
		a2 = R
		a3 = d
		a4 = t
		a5 = i
		goto H
	}
	aR = aQ
	aS = 0
	T = d + 180
	goto u
w:
	V = *(*int32)(unsafe.Add(a, uint32(T)))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if ao&8192 == 0 {
		goto am
	}
	if uint32(int32(uint32(ao)>>15)&127) <= uint32(u) {
		goto an
	}
	aV = V + 12
ao:
	ci = *(*int32)(unsafe.Add(a, uint32(U+aV)))
	W = U + 4
	X = ci
	Y = u + 1
	Z = ao
	goto x
ap:
	ch = *(*int32)(unsafe.Add(a, uint32(V+20)))
	aV = ch
	goto ao
am:
	cg = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if u < cg {
		goto ap
	}
	m.StepsLeft = b
	return 0
an:
	m.StepsLeft = b
	return 0
y:
	m.StepsLeft = b - 1
	ck = Fn4428(m, X, i)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		w = W
		x = X
		y = Y
		z = T
		A = Z
		B = t
		C = i
		D = 2
		goto a
	}
	aa = ck
	goto z
A:
	aW = base.B2i32(aa == 0)
	if aa == 0 {
		U = W
		aT = aW
		u = Y
		aU = Z
		goto v
	}
	aX = aW
	goto B
C:
	m.StepsLeft = b
	return v
E:
	aY = 1
	m.StepsLeft = b - 1
	Fn6954(m, ah, 0, aY)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aY {
		w = ah
		x = ap
		y = aq
		z = ar
		A = as
		B = at
		C = au
		D = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	cs = *(*int32)(unsafe.Add(a, _consts[57]))
	av = cs
	goto J
K:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16855400, 0)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		w = av
		x = a0
		y = a1
		z = a2
		A = a3
		B = a4
		C = a5
		D = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6572(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, t, ae, af, ag, ah, b, H, p, I, ai int32
	var aj, ak, al, am, an, ao, e, ap, aq, J, k, f, ar, K, d, C int32
	var as, at, u, au, L, N, av, aw, v, ax, ay, O, az, l, aA, P int32
	var w, aB, aC, aD, x, aE, Q, R, S, q, aF, T, U, D, aG, aH int32
	var aI, E, aJ, y, r, aK, aL, V, aM, aN, z, aO, aP, aQ, W, X int32
	var F, aR, Y, n, o, aS, aT, A, aU, aV, aW, G, aX, g, h, i int32
	var j, aY, aZ, a0, a1, a2, a3, B, a4, a5, a6 int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto e
	}
	b = l0
	H = s
	p = s
	I = s
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	e = s
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	k = H
	f = I
j:
	ar = m.G1
	if ar == 0 {
		goto k
	}
	d = k
	C = p
l:
	as = m.G1
	if as == 0 {
		goto m
	}
	u = C
n:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(e == L) != 0 {
		goto o
	}
	v = u
p:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	l = v
r:
	aA = m.G1
	if aA == 0 {
		goto s
	}
	w = l
t:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
	x = d
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	R = x
x:
	S = R
	q = w
y:
	aF = m.G1
	if aF == 0 {
		goto z
	}
	D = S
A:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	E = D
C:
	aJ = m.G1
	if aJ == 0 {
		X = q
		F = E >> 1
		goto D
	}
	y = E
	r = q
c:
	aK = m.G1
	if aK == 0 {
		goto E
	}
F:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	z = y
H:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
	W = z
J:
	X = r
	F = W
D:
	aR = m.G1
	Y = 0
	if base.B2i32(aR == Y)&base.B2i32(F < Y) != 0 {
		G = b
		goto d
	}
	n = F
	o = X
b:
	aS = m.G1
	if aS == 0 {
		goto K
	}
	A = b
L:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	aW = m.G1
	if aW == 0 {
		goto O
	}
	G = A
d:
	aX = m.G1
	if aX == 0 {
		goto P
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
	t = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	af = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = ae
	H = ah
	p = af
	I = ag
	goto f
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 16
	m.StepsLeft = c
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
	J = aq - 32
	m.G0 = J
	k = base.B2i32(b&1 == 0)
	f = J
	goto j
k:
	if k != 0 {
		K = int32(uint32(b&2) >> 1)
		d = K | base.B2i32(b == 0)
		C = K
		goto l
	}
	if b < -172799 {
		n = k
		o = p
		goto b
	}
	if b == -172799 {
		n = k
		o = p
		goto b
	}
	if 172801 <= b {
		n = k
		o = p
		goto b
	}
	G = b
	goto d
m:
	if d == 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = -172799
	u = f + 16
	goto n
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if at&31 == 10 {
		w = C
		goto t
	}
	goto R
o:
	N = 1
	m.StepsLeft = c - 1
	av = Fn6978(m, b, 135, N, u)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == N {
		g = b
		h = d
		i = u
		j = 0
		goto a
	}
	v = av
	goto p
q:
	m.StepsLeft = c - 1
	ay = Fn1615(m, v, b, -172799)
	a = m.M
	c = m.StepsLeft
	O = 1
	az = m.G1
	if az == O {
		g = b
		h = d
		i = v
		j = O
		goto a
	}
	l = ay
	goto r
s:
	if l <= 0 {
		n = d
		o = l
		goto b
	}
	P = base.B2i32(d == 0)
	if d == 0 {
		S = P
		q = l
		goto y
	}
	y = P
	r = l
	goto c
u:
	m.StepsLeft = c - 1
	aC = Fn1653(m, b, -172799)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		g = b
		h = d
		i = w
		j = 2
		goto a
	}
	x = aC
	goto v
w:
	Q = base.B2i32(x < 2)
	if x < 2 {
		n = Q
		o = w
		goto b
	}
	R = Q
	goto x
z:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		y = U
		r = q
		goto c
	}
	D = U
	goto A
B:
	m.StepsLeft = c - 1
	aH = Fn1653(m, b, 172801)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		g = b
		h = D
		i = q
		j = 3
		goto a
	}
	E = aH
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = 172801
	goto F
G:
	V = 1
	m.StepsLeft = c - 1
	aM = Fn6978(m, b, 135, V, f)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == V {
		g = b
		h = y
		i = r
		j = 4
		goto a
	}
	z = aM
	goto H
I:
	m.StepsLeft = c - 1
	aP = Fn1615(m, z, b, 172801)
	a = m.M
	c = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = b
		h = z
		i = r
		j = 5
		goto a
	}
	W = aP
	goto J
K:
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	A = aT
	goto L
M:
	m.StepsLeft = c - 1
	Fn2345(m, A, 16865363, 0)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		g = A
		h = n
		i = o
		j = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.G0 = f + 32
	m.StepsLeft = c
	return G
}
func Fn6579(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var L, a5, a6, a7, a8, a9, N, ba, bb, bc, b, am, y, bd, be, bf int32
	var bg, bh, bi, bj, o, bk, O, bl, bm, P, an, p, ao, ap, Q, R int32
	var bn, aq, S, bo, bp, bq, br, bs, z, bt, bu, bv, bw, A, T, U int32
	var V, bx, by, bz, bA, bB, bC, bD, bE, ar, as, bF, bG, at, bH, bI int32
	var bJ, bK, bL, bM, bN, B, bO, bP, bQ, au, bR, c, bS, av, W, bT int32
	var X, bU, bV, bW, bX, bY, C, bZ, b0, b1, b2, Y, D, aw, ax, b3 int32
	var b4, b5, b6, b7, b8, b9, ay, ca, cb, Z, az, aa, ab, cc, aA, aB int32
	var cd, ce, aC, cf, cg, ch, ci, cj, ck, cl, E, cm, cn, co, aD, aE int32
	var cp, g, cq, cr, q, F, cs, ac, ct, cu, cv, cw, cx, aF, cy, cz int32
	var d, aG, cA, cB, cC, cD, cE, cF, cG, aH, cH, ad, cI, cJ, aI, f int32
	var aJ, cK, aK, cL, cM, cN, cO, aL, aM, cP, cQ, cR, aN, cS, cT, aO int32
	var cU, cV, cW, aP, h, cX, cY, cZ, c0, c1, c2, c3, aQ, c4, c5, c6 int32
	var aR, c7, ae, c8, r, af, G, c9, aS, da, db, dc, dd, de, aT, df int32
	var dg, i, aU, dh, di, dj, dk, dl, dm, dn, aV, do, dp, ag, dq, aW int32
	var ah, dr, ds, k, dt, aX, du, aY, H, dv, dw, dx, dy, dz, dA, aZ int32
	var dB, dC, dD, s, dE, I, dF, J, t, K, dG, j, l, n, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, ai, dP, dQ, dR, dS, dT, dU, dV, dW, a0 int32
	var dX, dY, dZ, d0, d1, a1, d2, d3, aj, ak, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, a2, ec, ed, ee, ef, eg, eh, ei, ej, a3, ek, el, em, en int32
	var eo, ep, eq, er, es, et, a4, eu, ev, ew, ex, ey, ez, eA, u, v int32
	var w, x, eB, eC, eD, eE, eF, eG, al, eH, eI, eJ int32
	L = 0
	a5 = m.G1
	if a5 == 2 {
		goto q
	}
	b = l0
	am = L
	y = L
r:
	bd = m.G1
	if bd == 2 {
		goto s
	}
	o = L
t:
	bk = m.G1
	if bk != 0 {
		goto u
	}
	O = base.B2i32(b == 0)
v:
	bl = m.G1
	if bl == 0 {
		goto w
	}
	Q = O
	R = y
x:
	bn = m.G1
	aq = 0
	if base.B2i32(bn == aq)|base.B2i32(o == aq) != 0 {
		goto y
	}
	c = Q
z:
	bS = m.G1
	if bS == 0 {
		goto A
	}
	W = R
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(o == 1) != 0 {
		goto C
	}
	g = W
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	q = c
	F = g
h:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	ae = b
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	r = ae
	af = q
	G = F
I:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(o == 3) != 0 {
		goto J
	}
	I = af
K:
	dF = m.G1
	if base.B2i32(dF == 0)&base.B2i32(I == 2) != 0 {
		j = r
		l = I
		n = G
		goto b
	}
	J = r
	t = I
	K = G
e:
	dG = m.G1
	if dG == 0 {
		goto L
	}
	j = J
	l = t
	n = K
b:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	eA = m.G1
	if eA == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 12
	a9 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	bb = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	b = ba
	am = bc
	y = bb
	goto r
c:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = x
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(al))) = u
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = w
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	m.StepsLeft = e
	return 0
s:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	o = bj
	goto t
u:
	O = am
	goto v
w:
	if O != 0 {
		goto i
	}
	if b&3 != 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b)))
	an = bm & 31
P:
	p = an - 5
	switch p {
	case 0, 12:
		j = b
		l = b
		n = p
		goto b
	default:
		ao = b
		ap = p
	case 5, 16:
		J = b
		t = b
		K = p
		goto e
	case 10:
		q = b
		F = p
		goto h
	}
Q:
	Q = ao
	R = ap
	goto x
i:
	P = base.I32_rotl(b, int32(31))
	switch P {
	case 0, 3, 5:
		ao = P
		ap = y
		goto Q
	case 1:
		j = b
		l = P
		n = y
		goto b
	default:
	}
	an = b&1 | 20
	goto P
y:
	S = 0
	bo = m.G1
	if bo == 2 {
		goto R
	}
	A = b
	T = 3521
	U = S
	V = S
S:
	bx = m.G1
	by = m.G1
	if by == 2 {
		goto T
	}
	ar = S
U:
	if base.B2i32(bx == 0)|base.B2i32(ar == 0) != 0 {
		goto V
	}
	at = A
W:
	bH = m.G1
	if bH == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bR = m.G1
	if bR == 1 {
		u = b
		v = Q
		w = R
		x = 0
		goto c
	}
	c = au
	goto z
R:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 16
	bs = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	bu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(z)+12))
	A = bt
	T = bu
	U = bv
	V = bw
	goto S
Y:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = as
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 16
	au = 0
	goto j
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ar = bE
	goto U
V:
	as = 0
	m.StepsLeft = e - 1
	bF = Fn6990(m, A, T, U, V, 10, as)
	a = m.M
	e = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		goto Y
	}
	at = bF
	goto W
X:
	au = at
	goto j
A:
	av = base.B2i32(c == 10)
	if c == 10 {
		r = b
		af = c
		G = av
		goto I
	}
	W = av
	goto B
C:
	X = 0
	bU = m.G1
	if bU == 2 {
		goto Z
	}
	Y = b
	D = 3345
	aw = X
	ax = X
aa:
	b3 = m.G1
	if b3 == 2 {
		goto ab
	}
	ay = X
ac:
	ca = m.G1
	if ca == 0 {
		goto ad
	}
	aa = aw
	ab = ax
ae:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(ay == aA) != 0 {
		goto af
	}
	aC = D
ag:
	cf = m.G1
	if cf == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aE = 1
	cp = m.G1
	if cp == aE {
		u = b
		v = c
		w = W
		x = aE
		goto c
	}
	g = aD
	goto D
Z:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(C)))
	b0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Y = bZ
	D = b0
	aw = b2
	ax = b1
	goto aa
ai:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aB
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(E))) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 16
	aD = 0
	goto k
ab:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ay = b9
	goto ac
ad:
	cb = m.G0
	Z = cb - 16
	m.G0 = Z
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = az
	aa = az
	ab = Z
	goto ae
af:
	aB = 0
	m.StepsLeft = e - 1
	cd = Fn6988(m, aa, Y, D, aB)
	a = m.M
	e = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto ai
	}
	aC = cd
	goto ag
ah:
	m.G0 = ab + 16
	aD = aC
	goto k
E:
	if g == 0 {
		j = b
		l = c
		n = g
		goto b
	}
	if c&1 != 0 {
		J = b
		t = c
		K = g
		goto e
	}
	if c == 0 {
		j = b
		l = c
		n = g
		goto b
	}
	if c&2 != 0 {
		j = b
		l = c
		n = g
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cr&31 - 10 {
	case 0:
		J = b
		t = c
		K = g
		goto e
	default:
		j = b
		l = c
		n = g
		goto b
	case 5:
		q = c
		F = g
		goto h
	}
F:
	ac = 0
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	d = q
	aG = ac
ak:
	cA = m.G1
	if cA == 2 {
		goto al
	}
	aH = ac
am:
	cH = m.G1
	if cH != 0 {
		goto an
	}
	ad = base.B2i32(d == 0)
ao:
	cI = m.G1
	if cI == 0 {
		goto ap
	}
	f = ad
	aJ = ac
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
as:
	cR = m.G1
	aN = 0
	if base.B2i32(cR == aN)|base.B2i32(aH == aN) != 0 {
		goto at
	}
	aO = f
au:
	cU = m.G1
	if aO|cU == 0 {
		h = d
		goto a
	}
l:
	cV = m.G1
	if cV == 0 {
		goto av
	}
	aP = d
aw:
	h = aP
a:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	c7 = m.G1
	if c7 == 1 {
		u = b
		v = q
		w = F
		x = 2
		goto c
	}
	ae = aR
	goto G
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 8
	cx = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aF)))
	cz = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	d = cy
	aG = cz
	goto ak
ay:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = d
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = f
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 8
	aR = 0
	goto m
al:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto am
an:
	ad = aG
	goto ao
ap:
	if ad != 0 {
		h = d
		goto a
	}
	if d&3 != 0 {
		h = d
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if cJ&31 != 15 {
		h = d
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d+16)))
	f = aI
	aJ = aI & 1
	goto aq
ar:
	if aJ != 0 {
		goto n
	}
	aK = f & 2
	if f == 0 {
		goto o
	}
	if aK != 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(f)))
	switch cL&31 - 10 {
	case 0:
		goto n
	default:
	case 5:
		goto az
	}
o:
	cO = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if cO&32 != 0 {
		goto p
	}
	aL = 0
	if base.B2i32(aK == aL) == base.B2i32(f == aL) {
		h = d
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f+4)))
	cP = *(*int32)(unsafe.Add(a, _consts[5]))
	if aM == cP {
		goto p
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[74]))
	if cQ == aM {
		h = d
		goto a
	}
p:
	goto as
az:
	cM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if cM != 3 {
		h = d
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if cN == 3 {
		goto l
	}
	h = d
	goto a
n:
	if f == 3 {
		goto l
	}
	h = d
	goto a
at:
	m.StepsLeft = e - 1
	cS = Fn6976(m, f, 3)
	a = m.M
	e = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto ay
	}
	aO = cS
	goto au
av:
	cW = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aP = cW
	goto aw
ax:
	aR = h
	goto m
H:
	m.StepsLeft = e
	return ae
J:
	aS = 0
	da = m.G1
	if da == 2 {
		goto aA
	}
	i = r
	aU = aS
aB:
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	aV = aS
aD:
	do = m.G1
	if do == 0 {
		goto aE
	}
	ag = aU
aF:
	dq = m.G1
	aW = 0
	if base.B2i32(dq == aW)|base.B2i32(aV == aW) != 0 {
		goto aG
	}
	k = i
aH:
	dt = m.G1
	if dt == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dE = m.G1
	if dE == 1 {
		u = r
		v = af
		w = G
		x = 3
		goto c
	}
	I = s
	goto K
aA:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aT)))
	dg = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	i = df
	aU = dg
	goto aB
aJ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = ah
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ag
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	s = 0
	goto d
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aV = dn
	goto aD
aE:
	if i&1 != 0 {
		goto aK
	}
	if i == 0 {
		goto f
	}
	if i&2 != 0 {
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if dp&31 != 10 {
		goto f
	}
	s = i
	goto d
aK:
	s = i
	goto d
f:
	ag = 2
	goto aF
aG:
	ah = 0
	m.StepsLeft = e - 1
	dr = Fn7115(m, i, 3345, ah, ah)
	a = m.M
	e = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aJ
	}
	k = dr
	goto aH
aI:
	if k == 10 {
		H = ag
		goto g
	}
	if k&1 != 0 {
		goto aL
	}
	aX = 2
	if k == 0 {
		H = aX
		goto g
	}
	if k&2 != 0 {
		H = aX
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(k)))
	if du&31 != 10 {
		goto aM
	}
	aY = k
aN:
	H = aY
g:
	s = H
	goto d
aL:
	s = k
	goto d
aM:
	aY = 2
	goto aN
L:
	m.StepsLeft = e
	return t
M:
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	ai = j
aP:
	dP = m.G1
	dQ = m.G1
	if dQ == 2 {
		goto aQ
	}
	a0 = 0
aR:
	if base.B2i32(dP == 0)|base.B2i32(a0 == 0) != 0 {
		goto aS
	}
aT:
	eo = m.G1
	if eo == 0 {
		goto aU
	}
aV:
	ez = m.G1
	if ez == 1 {
		u = j
		v = l
		w = n
		x = 4
		goto c
	}
	goto N
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	ai = dO
	goto aP
aW:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(er))) = et + a4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ai
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + a4
	goto aV
aQ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a0 = dW
	goto aR
aS:
	dX = m.G1
	if dX == 2 {
		goto aX
	}
	aj = ai
	ak = 16819887
aY:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto aZ
	}
	a2 = 0
a0:
	if base.B2i32(d4 == 0)|base.B2i32(a2 == 0) != 0 {
		goto a1
	}
a2:
	ed = m.G1
	if ed == 0 {
		goto a3
	}
a4:
	en = m.G1
	if en == 1 {
		goto aW
	}
	goto aT
aX:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 8
	d1 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	aj = d2
	ak = d3
	goto aY
a5:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = aj
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ak
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 8
	goto a4
aZ:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	a2 = eb
	goto a0
a1:
	m.StepsLeft = e - 1
	Fn2389(m, aj, ak, 16786236)
	a = m.M
	e = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a5
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6597(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, bk, bl, bm, bn, bo, t, bp, bq, br, bs, bt, d, h, aH, u int32
	var v, bu, bv, bw, bx, by, bz, bA, e, bB, bC, Y, aI, bD, aJ, bE int32
	var bF, ai, bG, w, bH, bI, bJ, bK, bL, x, bM, bN, bO, bP, bQ, f int32
	var y, z, aK, aL, bR, bS, bT, bU, bV, bW, bX, Z, bY, bZ, aM, q int32
	var A, b0, b1, aN, aO, aj, B, C, b2, aa, ak, al, b3, aP, b4, b5 int32
	var aQ, b6, aR, b7, ab, b8, D, E, F, b9, aS, ca, cb, aT, aU, aV int32
	var cc, cd, ce, am, cf, cg, ch, an, ao, ap, aq, ci, cj, ck, cl, cm int32
	var cn, G, co, cp, cq, aW, aX, cr, i, cs, H, ct, cu, cv, cw, cx int32
	var I, cy, cz, cA, cB, cC, g, J, K, aY, aZ, cD, cE, cF, cG, cH int32
	var cI, cJ, ac, cK, cL, a0, r, L, cM, cN, a1, a2, ar, N, O, cO int32
	var ad, as, at, cP, a3, cQ, cR, a4, cS, a5, cT, ae, cU, P, Q, R int32
	var cV, a6, cW, cX, a7, a8, a9, cY, cZ, c0, au, c1, c2, c3, av, aw int32
	var ax, ay, c4, c5, c6, c7, c8, c9, S, da, db, dc, ba, dd, c, de int32
	var bb, s, p, df, dg, dh, di, bc, bd, be, bf, T, af, dj, az, aA int32
	var dk, dl, aB, dm, bg, U, ag, dn, aC, aD, do, dp, aE, dq, bh, V int32
	var ah, dr, ds, dt, du, aF, aG, dv, dw, dx, j, k, l, n, o, dy int32
	var dz, dA, dB, dC, dD, W, dE, dF, dG int32
	var bi, bj, dH, dI int64
	X = 0
	bk = m.G1
	if bk == 2 {
		goto m
	}
	d = l0
	h = l1
	aH = X
	u = X
	v = X
n:
	bu = m.G1
	if bu == 2 {
		goto o
	}
	e = X
p:
	bB = m.G1
	bC = m.G1
	if bC != 0 {
		goto q
	}
	Y = base.B2i32(d == h)
r:
	if Y != 0 {
		goto s
	}
	aI = 1
t:
	if aI == 0 {
		goto b
	}
	bD = m.G1
	aJ = 0
	if base.B2i32(bD == aJ)|base.B2i32(e == aJ) != 0 {
		goto u
	}
	ai = Y
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	i = ai
x:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
	c = h
z:
	de = m.G1
	if de == 0 {
		goto A
	}
	s = u
	p = v
B:
	df = m.G1
	if df == 0 {
		goto C
	}
D:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
c:
	di = m.G1
	if di == 0 {
		goto F
	}
	T = i
	af = s
G:
	dj = m.G1
	if dj == 0 {
		goto H
	}
	aA = af
I:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	aB = aA
i:
	dm = m.G1
	if dm == 0 {
		goto L
	}
	U = T
	ag = aB
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aD = ag
O:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	aE = aD
j:
	dq = m.G1
	if dq == 0 {
		goto R
	}
	V = U
	ah = aE
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
U:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
d:
	du = m.G1
	if du == 0 {
		goto W
	}
	aG = c
X:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
b:
	dx = m.G1
	if dx == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bp
	h = bt
	aH = bq
	u = br
	v = bs
	goto n
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = o
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(W))) = d
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = n
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	m.StepsLeft = b
	return 0
o:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto p
q:
	Y = aH
	goto r
s:
	aI = bB
	goto t
u:
	m.StepsLeft = b - 1
	bE = Fn4423(m, d, h)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = h
		k = Y
		l = u
		n = v
		o = 0
		goto a
	}
	ai = bE
	goto v
w:
	w = 0
	bH = m.G1
	if bH == 2 {
		goto aa
	}
	f = h
	y = w
	z = w
	aK = w
	aL = w
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	Z = w
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	q = aK
	A = aL
af:
	b0 = m.G1
	if b0 == 0 {
		goto ag
	}
	aj = y
	B = z
	C = q
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	al = aj
aj:
	b3 = m.G1
	aP = 0
	if base.B2i32(b3 == aP)|base.B2i32(Z == aP) != 0 {
		goto ak
	}
al:
	b5 = m.G1
	if b5 == 0 {
		goto am
	}
	aQ = al
an:
	b6 = m.G1
	if b6 == 0 {
		goto ao
	}
	D = aQ
	E = B
	F = C
e:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Z == 1) != 0 {
		goto ap
	}
aq:
	cb = m.G1
	if cb == 0 {
		goto ar
	}
	aT = D
	aU = E
	aV = F
as:
	cc = m.G1
	if cc == 0 {
		goto at
	}
	am = aT
au:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(Z == 2) != 0 {
		goto av
	}
aw:
	ch = m.G1
	if ch == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = 1
	cr = m.G1
	if cr == aX {
		j = h
		k = ai
		l = u
		n = v
		o = aX
		goto a
	}
	i = aW
	goto x
aa:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	f = bM
	y = bN
	z = bQ
	aK = bO
	aL = bP
	goto ab
f:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aq
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ao
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	aW = 0
	goto k
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	Z = bX
	goto ad
ae:
	bZ = m.G0
	aM = bZ - 16
	m.G0 = aM
	q = base.B2i32(f == 0)
	A = aM
	goto af
ag:
	if q != 0 {
		D = y
		E = z
		F = q
		goto e
	}
	if f&3 != 0 {
		D = y
		E = z
		F = q
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1&31 != 12 {
		D = y
		E = z
		F = q
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aO = aN & -2
	aj = aO
	B = aN
	C = aO
	goto ah
ai:
	aa = aj
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aa == 18008752 {
		aQ = aa
		goto an
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aa+52)))
	if ak != 0 {
		aa = ak
		goto ay
	}
	al = ak
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2371(m, C, 18008752)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		an = al
		ao = B
		ap = C
		aq = 0
		goto f
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	aR = f + 20
	if B&1 == 0 {
		goto az
	}
	ab = aR
aA:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(ab+28))))
	if b8&14336 == 6144 {
		aT = ab
		aU = B
		aV = C
		goto as
	}
	m.G0 = A + 16
	aW = ab
	goto k
az:
	b7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	ab = b7
	goto aA
ap:
	m.StepsLeft = b - 1
	Fn2372(m, f, 16859712)
	a = m.M
	b = m.StepsLeft
	aS = 1
	ca = m.G1
	if ca == aS {
		an = D
		ao = E
		ap = F
		aq = aS
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	cd = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	ce = Fn4410(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A))) = ce
	am = cd
	goto au
av:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16958983, A)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		an = am
		ao = aU
		ap = aV
		aq = 2
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	H = 0
	ct = m.G1
	if ct == 2 {
		goto aB
	}
	g = d
	J = H
	K = H
	aY = H
	aZ = H
aC:
	cD = m.G1
	if cD == 2 {
		goto aD
	}
	ac = H
aE:
	cK = m.G1
	if cK == 0 {
		goto aF
	}
	r = aY
	L = aZ
aG:
	cM = m.G1
	if cM == 0 {
		goto aH
	}
	ar = J
	N = K
	O = r
aI:
	cO = m.G1
	if cO == 0 {
		goto aJ
	}
	at = ar
aK:
	cP = m.G1
	a3 = 0
	if base.B2i32(cP == a3)|base.B2i32(ac == a3) != 0 {
		goto aL
	}
aM:
	cR = m.G1
	if cR == 0 {
		goto aN
	}
	a4 = at
aO:
	cS = m.G1
	if cS == 0 {
		goto aP
	}
	P = a4
	Q = N
	R = O
g:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ac == 1) != 0 {
		goto aQ
	}
aR:
	cX = m.G1
	if cX == 0 {
		goto aS
	}
	a7 = P
	a8 = Q
	a9 = R
aT:
	cY = m.G1
	if cY == 0 {
		goto aU
	}
	au = a7
aV:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(ac == 2) != 0 {
		goto aW
	}
aX:
	c3 = m.G1
	if c3 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dd = m.G1
	if dd == 1 {
		j = h
		k = i
		l = u
		n = v
		o = 2
		goto a
	}
	c = ba
	goto z
aB:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 20
	cx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(I)))
	cz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	g = cy
	J = cz
	K = cC
	aY = cA
	aZ = cB
	goto aC
h:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = ay
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(S))) = g
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aw
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 20
	ba = 0
	goto l
aD:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ac = cJ
	goto aE
aF:
	cL = m.G0
	a0 = cL - 16
	m.G0 = a0
	r = base.B2i32(g == 0)
	L = a0
	goto aG
aH:
	if r != 0 {
		P = J
		Q = K
		R = r
		goto g
	}
	if g&3 != 0 {
		P = J
		Q = K
		R = r
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(g)))
	if cN&31 != 12 {
		P = J
		Q = K
		R = r
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a2 = a1 & -2
	ar = a2
	N = a1
	O = a2
	goto aI
aJ:
	ad = ar
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 18008752 {
		a4 = ad
		goto aO
	}
	as = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if as != 0 {
		ad = as
		goto aZ
	}
	at = as
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2371(m, O, 18008752)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		av = at
		aw = N
		ax = O
		ay = 0
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	a5 = g + 20
	if N&1 == 0 {
		goto a0
	}
	ae = a5
a1:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(ae+28))))
	if cU&14336 != 6144 {
		a7 = ae
		a8 = N
		a9 = O
		goto aT
	}
	m.G0 = L + 16
	ba = ae
	goto l
a0:
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	ae = cT
	goto a1
aQ:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16859712)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cW = m.G1
	if cW == a6 {
		av = P
		aw = Q
		ax = R
		ay = a6
		goto h
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cZ = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	c0 = Fn4410(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c0
	au = cZ
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16959002, L)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		av = au
		aw = a8
		ax = a9
		ay = 2
		goto h
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	bi = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bi
	bb = base.I32_wrap_i64(bi)
	s = bb
	p = bb & 1
	goto B
C:
	if p != 0 {
		goto c
	}
	if s == 0 {
		goto c
	}
	if s&2 != 0 {
		goto c
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn2819(m, d, s)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = c
		k = i
		l = s
		n = p
		o = 3
		goto a
	}
	goto c
F:
	bc = 8
	bj = *(*int64)(unsafe.Add(a, uint32(i+bc)))
	bd = 16
	dH = *(*int64)(unsafe.Add(a, uint32(i+bd)))
	be = 24
	dI = *(*int64)(unsafe.Add(a, uint32(i+be)))
	*(*int64)(unsafe.Add(a, uint32(c+be))) = dI
	*(*int64)(unsafe.Add(a, uint32(c+bd))) = dH
	*(*int64)(unsafe.Add(a, uint32(c+bc))) = bj
	bf = base.I32_wrap_i64(bj)
	T = bf
	af = base.B2i32(bf == 0)
	goto G
H:
	if af != 0 {
		aB = af
		goto i
	}
	az = T & 3
	if az != 0 {
		aB = az
		goto i
	}
	aA = az
	goto I
J:
	m.StepsLeft = b - 1
	Fn2819(m, d, T)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		j = c
		k = T
		l = aA
		n = p
		o = 4
		goto a
	}
	goto K
L:
	bg = *(*int32)(unsafe.Add(a, uint32(c+12)))
	U = bg
	ag = base.B2i32(bg == 0)
	goto M
N:
	if ag != 0 {
		aE = ag
		goto j
	}
	aC = U & 3
	if aC != 0 {
		aE = aC
		goto j
	}
	aD = aC
	goto O
P:
	m.StepsLeft = b - 1
	Fn2819(m, d, U)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		j = c
		k = U
		l = aD
		n = p
		o = 5
		goto a
	}
	goto Q
R:
	bh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = bh
	ah = base.B2i32(bh == 0)
	goto S
T:
	if ah != 0 {
		goto d
	}
	if V&3 != 0 {
		goto d
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn2819(m, d, V)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		j = c
		k = V
		l = ah
		n = p
		o = 6
		goto a
	}
	goto d
W:
	aF = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aF == 0 {
		goto b
	}
	if aF&3 != 0 {
		goto b
	}
	aG = aF
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2819(m, d, aG)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		j = aG
		k = V
		l = ah
		n = p
		o = 7
		goto a
	}
	goto b
Z:
	m.StepsLeft = b
	return d
}
func Fn6629(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ba, bb, bc, bd, be, i, bf, bg, bh, bi, bj, K, aw, aa, ab int32
	var t, bk, bl, bm, bn, bo, bp, bq, g, br, bs, ax, c, bt, ay, u int32
	var bu, bv, bw, bx, by, v, bz, bA, bB, bC, bD, d, w, x, az, aA int32
	var bE, bF, bG, bH, bI, bJ, bK, L, bL, bM, aB, j, y, bN, bO, aC int32
	var aD, ac, z, A, bP, N, ad, ae, bQ, aE, bR, bS, aF, bT, aG, bU int32
	var O, bV, B, C, D, bW, aH, bX, bY, aI, aJ, aK, bZ, b0, b1, af int32
	var b2, b3, b4, ag, ah, ai, aj, b5, b6, b7, b8, b9, ca, E, cb, cc int32
	var cd, aL, ce, ak, cf, P, Q, R, cg, aM, ch, ci, S, T, U, cj int32
	var ck, cl, V, F, G, H, cm, cn, co, W, cp, aN, aO, al, cq, aP int32
	var cr, cs, ct, cu, cv, am, cw, aQ, cx, cy, cz, cA, cB, cC, cD, aR int32
	var cE, aS, cF, X, cG, aT, aU, cH, cI, e, cJ, aV, aW, aX, cK, aY int32
	var cL, cM, cN, cO, cP, cQ, cR, an, cS, cT, cU, ao, cV, ap, cW, aZ int32
	var cX, a0, I, cY, cZ, c0, a1, c1, k, l, n, o, p, c2, c3, c4 int32
	var c5, c6, c7, q, c8, c9, da int32
	var db, aq, a2, a3, ar, a4, a5, as, dc, a6, at, a7, Y, Z, J, dd int64
	var de, h, a8, a9, f, au, av, r int64
	s = 0
	ba = m.G1
	if ba == 2 {
		goto g
	}
	K = l0
	aw = s
	aa = s
	ab = s
	t = s
	aq = 0
h:
	bk = m.G1
	if bk == 2 {
		goto i
	}
	g = s
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	c = aw
l:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(g == ay) != 0 {
		goto m
	}
	ak = K
n:
	cf = m.G1
	if cf == 0 {
		goto o
	}
	P = ak
	Q = aa
	R = ab
	ar = aq
p:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
r:
	ci = m.G1
	if ci == 0 {
		goto s
	}
	S = P
	T = Q
	U = R
	as = ar
t:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	V = S
	F = T
	G = U
	H = t
	at = as
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	co = m.G1
	if co == 0 {
		goto A
	}
	W = V
	Y = at
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	al = W
	J = Y
D:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
	ap = al
F:
	cW = m.G1
	if cW == 0 {
		I = ap
		av = J
		goto e
	}
	aZ = ap
	au = J
G:
	cX = m.G1
	if cX != 0 {
		goto H
	}
	a0 = base.I32_wrap_i64(au)
I:
	I = a0
	av = au
e:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	a1 = I
K:
	c1 = m.G1
	if c1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	db = *(*int64)(unsafe.Add(a, uint32(i)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	K = bf
	aw = bj
	aa = bg
	ab = bh
	t = bi
	aq = db
	goto h
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = p
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = o
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 28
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
	g = bq
	goto j
k:
	bs = m.G0
	ax = bs - 112
	m.G0 = ax
	c = ax
	goto l
m:
	u = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	d = K
	w = u
	x = u
	az = u
	aA = u
N:
	bE = m.G1
	if bE == 2 {
		goto O
	}
	L = u
P:
	bL = m.G1
	if bL == 0 {
		goto Q
	}
	j = az
	y = aA
R:
	bN = m.G1
	if bN == 0 {
		goto S
	}
	ac = w
	z = x
	A = j
T:
	bP = m.G1
	if bP == 0 {
		goto U
	}
	ae = ac
V:
	bQ = m.G1
	aE = 0
	if base.B2i32(bQ == aE)|base.B2i32(L == aE) != 0 {
		goto W
	}
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	aF = ae
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	B = aF
	C = z
	D = A
b:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	aI = B
	aJ = C
	aK = D
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	af = aI
ag:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(L == 2) != 0 {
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
f:
	ce = m.G1
	if ce == 1 {
		k = K
		l = aa
		n = ab
		o = t
		r = aq
		p = 0
		goto a
	}
	ak = aL
	goto n
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	d = bz
	w = bA
	x = bD
	az = bB
	aA = bC
	goto N
c:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = aj
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(E))) = d
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ah
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	aL = 0
	goto f
O:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	L = bK
	goto P
Q:
	bM = m.G0
	aB = bM - 16
	m.G0 = aB
	j = base.B2i32(d == 0)
	y = aB
	goto R
S:
	if j != 0 {
		B = w
		C = x
		D = j
		goto b
	}
	if d&3 != 0 {
		B = w
		C = x
		D = j
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO&31 != 12 {
		B = w
		C = x
		D = j
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = aC & -2
	ac = aD
	z = aC
	A = aD
	goto T
U:
	N = ac
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 18008752 {
		aF = N
		goto Z
	}
	ad = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ad != 0 {
		N = ad
		goto ak
	}
	ae = ad
	goto V
W:
	m.StepsLeft = b - 1
	Fn2371(m, A, 18008752)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ag = ae
		ah = z
		ai = A
		aj = 0
		goto c
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aG = d + 20
	if z&1 == 0 {
		goto al
	}
	O = aG
am:
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(O+28))))
	if bV&14336 == 6144 {
		aI = O
		aJ = z
		aK = A
		goto ae
	}
	m.G0 = y + 16
	aL = O
	goto f
al:
	bU = *(*int32)(unsafe.Add(a, uint32(aG)))
	O = bU
	goto am
ab:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16859712)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bX = m.G1
	if bX == aH {
		ag = B
		ah = C
		ai = D
		aj = aH
		goto c
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	b0 = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	b1 = Fn4410(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = b1
	af = b0
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2345(m, af, 16958983, y)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		ag = af
		ah = aJ
		ai = aK
		aj = 2
		goto c
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a2 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a2
	P = c + 80
	Q = c + 48
	R = c + 40
	ar = a3
	goto p
q:
	m.StepsLeft = b - 1
	Fn6649(m, P, Q, R)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ch = m.G1
	if ch == aM {
		k = P
		l = Q
		n = R
		o = t
		r = ar
		p = aM
		goto a
	}
	goto r
s:
	a4 = 2000001
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a4
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 2000000001
	S = c + 104
	T = c + 32
	U = c + 24
	as = a5
	goto t
u:
	m.StepsLeft = b - 1
	Fn6564(m, S, T, U)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = S
		l = T
		n = U
		o = t
		r = as
		p = 2
		goto a
	}
	goto v
w:
	dc = *(*int64)(unsafe.Add(a, uint32(c)+104))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = dc
	a6 = *(*int64)(unsafe.Add(a, uint32(c)+96))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a6
	V = c + 16
	F = c + 8
	G = c + 72
	H = c - -64
	at = a6
	goto x
y:
	m.StepsLeft = b - 1
	Fn6576(m, V, F, G, H)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		k = V
		l = F
		n = G
		o = H
		r = at
		p = 3
		goto a
	}
	goto z
A:
	a7 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	W = base.B2i32(a7&1 == 0)
	Y = a7
	goto B
C:
	if W != 0 {
		aZ = W
		au = Y
		goto G
	}
	Z = Y >> 1
	aN = base.B2i32(2147483647 < uint64(Z+1073741824))
	if aN != 0 {
		al = aN
		J = Z
		goto D
	}
	aO = 1
	I = base.I32_wrap_i64(Z)<<(uint(aO)%32) | aO
	av = Z
	goto e
E:
	aP = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	h = J
	aQ = aP
	a8 = 0
ao:
	cx = m.G1
	if cx == 2 {
		goto ap
	}
	aR = aP
aq:
	cE = m.G1
	if cE == 0 {
		goto ar
	}
	X = aQ
	f = a8
as:
	cG = m.G1
	aT = 0
	if base.B2i32(cG == aT)|base.B2i32(aR == aT) != 0 {
		goto at
	}
	e = X
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cV = m.G1
	if cV == 1 {
		k = al
		l = F
		n = G
		o = H
		r = J
		p = 4
		goto a
	}
	ap = ao
	goto F
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 20
	cv = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(cv)))
	dd = *(*int64)(unsafe.Add(a, uint32(am)))
	de = *(*int64)(unsafe.Add(a, uint32(am)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(am)+8))
	h = dd
	aQ = cw
	a8 = de
	goto ao
aw:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int64)(unsafe.Add(a, uint32(an))) = h
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(an)+12)) = f
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	ao = 0
	goto d
ap:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aR = cD
	goto aq
ar:
	if !(uint64(h+1073741824) <= 2147483647) {
		a9 = h >> 63
		cF = *(*int32)(unsafe.Add(a, _consts[75]))
		X = cF
		f = a9 ^ h - a9
		goto as
	}
	aS = 1
	ao = base.I32_wrap_i64(h)<<(uint(aS)%32) | aS
	goto d
at:
	aU = 1
	m.StepsLeft = b - 1
	cH = Fn1604(m, X, 2, aU)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aU {
		goto aw
	}
	e = cH
	goto au
av:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV&16384 != 0 {
		goto ax
	}
	cK = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = f
	if 4294967296 <= uint64(f) {
		goto ay
	}
	aY = base.B2i32(base.I32_wrap_i64(f) != 0)
az:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aY
aA:
	if h < 0 {
		goto aB
	}
aC:
	ao = e
	goto d
ax:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = f
	if base.I32_wrap_i64(f) != 0 {
		goto aD
	}
	aW = 0
aE:
	if 4294967296 <= uint64(f) {
		goto aF
	}
	aX = aW
aG:
	*(*int32)(unsafe.Add(a, uint32(e))) = aV&-16744449 | aX
	goto aA
aD:
	aW = 32768
	goto aE
aF:
	aX = 65536
	goto aG
ay:
	aY = 2
	goto az
aB:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cL & -8193
	goto aC
H:
	a0 = aZ
	goto I
J:
	m.StepsLeft = b - 1
	cZ = Fn4451(m, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		k = I
		l = F
		n = G
		o = H
		r = av
		p = 5
		goto a
	}
	a1 = cZ
	goto K
L:
	m.G0 = c + 112
	m.StepsLeft = b
	return a1
}
func Fn6680(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, l, am, an, ao, ap, e, F, G, H, aq int32
	var ar, as, at, au, av, aw, n, ax, ay, I, J, K, L, v, o, w int32
	var h, az, N, aA, O, b, x, aB, P, Q, y, R, p, aC, S, T int32
	var U, q, aD, V, aE, aF, z, aG, f, i, aH, aI, A, aJ, aK, W int32
	var d, r, aL, aM, X, aN, aO, aP, Y, j, aQ, Z, s, aa, ab, ac int32
	var t, B, ad, k, aR, ae, af, ag, aS, aT, C, D, E, aU, aV, aW int32
	var aX, aY, aZ, u, a0, a1, a2 int32
	g = 0
	ah = m.G1
	if ah == 2 {
		goto f
	}
	e = l0
	F = g
	G = g
	H = g
g:
	aq = m.G1
	if aq == 2 {
		goto h
	}
	n = g
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	v = F
	o = G
	w = g
	h = H
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	N = w
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
	b = v
	x = o
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	p = x
q:
	aC = m.G1
	if aC == 0 {
		goto r
	}
	q = p
s:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(n == V) != 0 {
		goto t
	}
	z = b
u:
	aG = m.G1
	if aG == 0 {
		d = z
		r = q
		goto d
	}
	f = z
	i = q
b:
	aH = m.G1
	if aH == 0 {
		goto v
	}
w:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(n == 1) != 0 {
		goto x
	}
	W = f
y:
	d = W
	r = i
d:
	aL = m.G1
	aM = m.G1
	if aM != 0 {
		goto z
	}
	X = base.B2i32(d&1 == 0)
A:
	if aL|X != 0 {
		goto B
	}
	j = d >> 1
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	k = j
E:
	aR = m.G1
	if aR != 0 {
		goto F
	}
	ae = 253952
	if k&ae != ae {
		goto a
	}
	af = (k+512)&7680 | k&-253441
G:
	ag = af
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
a:
	aT = m.G1
	if aT == 0 {
		goto J
	}
K:
	m.StepsLeft = c
	return
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = am
	F = ap
	G = an
	H = ao
	goto g
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = E
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = c
	return
h:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	n = aw
	goto i
j:
	ay = m.G0
	I = 16
	J = ay - I
	m.G0 = J
	K = *(*int32)(unsafe.Add(a, uint32(e+I)))
	L = int32(uint32(K)>>9) & 15
	v = K
	o = L
	w = base.B2i32(11 < uint32(L))
	h = J
	goto k
l:
	if w != 0 {
		goto a
	}
	N = int32(1) << (uint(o) % 32) & 2640
	goto m
n:
	if N != 0 {
		k = v
		goto E
	}
	if o != 2 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	b = O
	x = base.B2i32(O&1 == 0)
	goto o
p:
	if x != 0 {
		p = base.B2i32(b == 0)
		goto q
	}
	P = 1
	Q = base.I32_rem_s(b>>(uint(P)%32), int32(400))
	y = Q << (uint(P) % 32)
	if Q < 0 {
		goto L
	}
	R = y
M:
	d = R | 1
	r = y
	goto d
L:
	R = y + 800
	goto M
r:
	if p != 0 {
		f = b
		i = p
		goto b
	}
	S = b & 2
	if S != 0 {
		f = b
		i = S
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	U = base.B2i32(T&31 != 10)
	if T&31 != 10 {
		f = b
		i = U
		goto b
	}
	q = U
	goto s
t:
	m.StepsLeft = c - 1
	aE = Fn1672(m, b, 801)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		C = b
		D = q
		E = 0
		goto c
	}
	z = aE
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = 801
	goto w
x:
	A = 1
	m.StepsLeft = c - 1
	aJ = Fn6978(m, f, 37, A, h)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == A {
		C = f
		D = i
		E = A
		goto c
	}
	W = aJ
	goto y
z:
	X = r
	goto A
B:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(n == 2) != 0 {
		goto N
	}
	Y = d
O:
	j = Y
	goto C
N:
	m.StepsLeft = c - 1
	aO = Fn4254(m, d)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		C = d
		D = r
		E = 2
		goto c
	}
	Y = aO
	goto O
D:
	Z = 0
	if j < Z {
		goto P
	}
	s = j
Q:
	if s&3 == 0 {
		goto R
	}
S:
	t = 28
e:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ad = int32(uint32(B)>>13) & 31
	if uint32(ad) <= uint32(t) {
		goto a
	}
	ag = (B+512)&7680 | (B&-261633 | (ad-t)<<13)
	goto H
P:
	s = Z - j
	goto Q
R:
	aa = 29
	ab = 100
	ac = base.I32_div_u_s(s, ab)
	if ac*ab != s {
		t = aa
		goto e
	}
	if ac&3 == 0 {
		t = aa
		goto e
	}
	goto S
F:
	af = k
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = ag
	goto a
J:
	m.G0 = h + 16
	goto K
}
func Fn6731(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bl, bm, bn, bo, bp, q, bq, br, bs, bt, bu, bv, c, r, aA int32
	var aB, s, aa, bw, bx, by, bz, bA, bB, bC, f, bD, aC, aD, ab, g int32
	var bE, aE, I, bF, bG, bH, bI, bJ, J, bK, bL, bM, bN, h, aF, aG int32
	var aH, bO, bP, bQ, bR, bS, bT, bU, aI, bV, bW, ac, aJ, B, bX, bY int32
	var ad, K, ae, af, bZ, aK, b0, b1, L, b2, aL, b3, b4, ag, b5, b6 int32
	var b7, b8, b9, ca, N, cb, cc, cd, aM, ce, d, cf, t, cg, ch, aN int32
	var aO, ah, O, u, ci, P, ai, aj, cj, aP, ck, cl, Q, cm, aQ, aR int32
	var cn, aS, e, R, co, cp, S, cq, cr, cs, ct, cu, C, cv, cw, cx int32
	var cy, cz, ak, T, aT, al, aU, cA, cB, cC, cD, cE, cF, cG, am, cH int32
	var aV, an, ao, ap, cI, aW, cJ, cK, v, cL, aX, cM, cN, aY, aq, cO int32
	var aZ, cP, cQ, a0, a1, a2, cR, cS, cT, cU, cV, cW, D, cX, cY, cZ int32
	var a3, c0, ar, c1, a4, c2, c3, c4, U, w, x, c5, V, c6, c7, c8 int32
	var c9, da, E, db, dc, dd, de, df, as, W, a5, at, a6, dg, dh, di int32
	var dj, dk, dl, dm, au, dn, a7, av, aw, ax, do, a8, dp, dq, y, dr int32
	var a9, ds, dt, ba, ay, du, bb, dv, dw, bc, bd, be, dx, dy, dz, dA int32
	var dB, dC, F, dD, dE, dF, bf, dG, z, dH, dI, G, dJ, dK, dL, bg int32
	var dM, dN, bh, bi, az, bj, bk, dO, H, X, Y, Z, dP, dQ, dR, i int32
	var j, k, l, n, o, dS, dT, dU, dV, dW, dX, A, dY, dZ, d0 int32
	p = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	c = l0
	r = p
	aA = p
	aB = p
	s = p
	aa = p
l:
	bw = m.G1
	if bw == 2 {
		goto m
	}
	f = p
n:
	bD = m.G1
	if bD == 0 {
		goto o
	}
	ab = aA
	g = aB
p:
	bE = m.G1
	aE = 0
	if base.B2i32(bE == aE)|base.B2i32(f == aE) != 0 {
		goto q
	}
	d = aa
r:
	cf = m.G1
	if cf != 0 {
		goto s
	}
	t = base.B2i32(c == 0)
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	ah = r
	O = t
	u = s
v:
	ci = m.G1
	if ci == 0 {
		goto w
	}
	aj = ah
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	cl = m.G1
	if cl == 0 {
		goto A
	}
	Q = aj
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	e = c
	R = O
D:
	co = m.G1
	if co == 0 {
		goto E
	}
F:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	ar = Q
H:
	c1 = m.G1
	if c1 == 0 {
		bi = e
		az = ar
		bj = R
		bk = u
		goto I
	}
	a4 = ar
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	U = a4
	w = R
	x = u
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	z = U
N:
	dH = m.G1
	if dH == 0 {
		goto O
	}
	G = e
P:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	bh = G
T:
	bi = bh
	az = z
	bj = w
	bk = x
I:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	H = bi
	X = az
	Y = bj
	Z = bk
c:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	dR = m.G1
	if dR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = bq
	r = bv
	aA = br
	aB = bs
	s = bt
	aa = bu
	goto l
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = o
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 24
	m.StepsLeft = b
	return 0
m:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	f = bC
	goto n
o:
	aC = m.G0
	aD = aC - 32
	m.G0 = aD
	ab = aC
	g = aD
	goto p
q:
	I = 0
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	h = c
	aF = I
	aG = I
	aH = I
Z:
	bO = m.G1
	if bO == 2 {
		goto aa
	}
	aI = I
ab:
	bV = m.G1
	if bV == 0 {
		goto ac
	}
	ad = h
	K = aF
	ae = aG
	af = aH
ad:
	bZ = m.G1
	aK = 0
	if base.B2i32(bZ == aK)|base.B2i32(aI == aK) != 0 {
		goto ae
	}
	L = K
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ce = m.G1
	if ce == 1 {
		i = c
		j = r
		k = ab
		l = s
		n = aa
		o = 0
		goto a
	}
	d = aM
	goto r
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	bL = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(J)+12))
	h = bK
	aF = bL
	aG = bN
	aH = bM
	goto Z
ah:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ad
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ae
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 16
	aM = 0
	goto d
aa:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aI = bU
	goto ab
ac:
	bW = m.G0
	ac = bW - 16
	m.G0 = ac
	if h == 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	B = h + 4
b:
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	bY = Fn4409(m, bX)
	a = m.M
	b = m.StepsLeft
	ad = 0
	K = bY
	ae = ac + 15
	af = ac
	goto ad
e:
	switch h {
	case 0:
		B = 18652948
		goto b
	default:
	case 2:
		goto ai
	case 6:
		goto aj
	}
	if h&1 != 0 {
		goto ak
	}
	aJ = 18654428
al:
	B = aJ
	goto b
aj:
	B = 18652944
	goto b
ai:
	B = 18652940
	goto b
ak:
	aJ = 18652876
	goto al
ae:
	m.StepsLeft = b - 1
	b0 = Fn6783(m, K, ae, 3956)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ah
	}
	L = b0
	goto af
ag:
	if L == 2 {
		ag = ad
		goto f
	}
	aL = L + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if b3&32 == 0 {
		ag = aL
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	ag = b4
f:
	m.G0 = af + 16
	aM = ag
	goto d
s:
	t = ab
	goto t
u:
	if t != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	if c&3 != 0 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if ch&31 != 12 {
		H = c
		X = r
		Y = t
		Z = s
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aO = aN & -2
	ah = aO
	O = aO
	u = aN
	goto v
w:
	P = ah
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 18010928 {
		Q = P
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ai != 0 {
		P = ai
		goto am
	}
	aj = ai
	goto x
y:
	m.StepsLeft = b - 1
	Fn2371(m, O, 18010928)
	a = m.M
	b = m.StepsLeft
	aP = 1
	ck = m.G1
	if ck == aP {
		i = c
		j = aj
		k = O
		l = u
		n = d
		o = aP
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = c + 20
	aR = u & 1
	if aR != 0 {
		goto an
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = cn
ao:
	e = aS
	R = aR
	goto D
an:
	aS = aQ
	goto ao
E:
	if e != 0 {
		a4 = Q
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	goto F
G:
	S = 0
	cq = m.G1
	if cq == 2 {
		goto ap
	}
	ak = 16913994
	T = g
	aT = S
	al = S
	aU = S
aq:
	cA = m.G1
	if cA == 2 {
		goto ar
	}
	am = S
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
	ao = aT
	ap = aU
au:
	cI = m.G1
	aW = 0
	if base.B2i32(cI == aW)|base.B2i32(am == aW) != 0 {
		goto av
	}
	v = ao
aw:
	cL = m.G1
	if cL == 0 {
		goto ax
	}
	aq = al
ay:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(am == 1) != 0 {
		goto az
	}
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c0 = m.G1
	if c0 == 1 {
		i = e
		j = Q
		k = R
		l = u
		n = d
		o = 2
		goto a
	}
	ar = a3
	goto H
ap:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 20
	cu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(C)))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(C)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ak = cv
	T = cz
	aT = cw
	al = cx
	aU = cy
	goto aq
h:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = a2
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = ap
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 20
	a3 = 0
	goto g
ar:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	am = cG
	goto as
at:
	aV = m.G0
	an = aV - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = T
	ao = aV
	ap = an
	goto au
av:
	m.StepsLeft = b - 1
	cJ = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a0 = ao
		a1 = al
		a2 = 0
		goto h
	}
	v = cJ
	goto aw
ax:
	aX = v + 16
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cM&32 != 0 {
		goto aC
	}
	aY = aX
aD:
	aq = aY
	goto ay
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = cN
	goto aD
az:
	m.StepsLeft = b - 1
	Fn5799(m, v, aq, ak, T)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cP = m.G1
	if cP == aZ {
		a0 = v
		a1 = aq
		a2 = aZ
		goto h
	}
	goto aA
aB:
	m.G0 = ap + 16
	a3 = v
	goto g
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c4 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	U = g + 16
	w = c4
	x = c3
	goto L
M:
	V = 0
	c6 = m.G1
	if c6 == 2 {
		goto aE
	}
	as = 16951718
	W = U
	a5 = V
	at = V
	a6 = V
aF:
	dg = m.G1
	if dg == 2 {
		goto aG
	}
	au = V
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
	aw = a5
	ax = a6
aJ:
	do = m.G1
	a8 = 0
	if base.B2i32(do == a8)|base.B2i32(au == a8) != 0 {
		goto aK
	}
	y = aw
aL:
	dr = m.G1
	if dr == 0 {
		goto aM
	}
	ay = at
aN:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(au == 1) != 0 {
		goto aO
	}
aP:
	dw = m.G1
	if dw == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dG = m.G1
	if dG == 1 {
		i = e
		j = U
		k = w
		l = x
		n = d
		o = 3
		goto a
	}
	z = bf
	goto N
aE:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 20
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(E)))
	dc = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = db
	W = df
	a5 = dc
	at = dd
	a6 = de
	goto aF
j:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = be
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = ax
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 20
	bf = 0
	goto i
aG:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	au = dm
	goto aH
aI:
	a7 = m.G0
	av = a7 - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = W
	aw = a7
	ax = av
	goto aJ
aK:
	m.StepsLeft = b - 1
	dp = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		bc = aw
		bd = at
		be = 0
		goto j
	}
	y = dp
	goto aL
aM:
	a9 = y + 16
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if ds&32 != 0 {
		goto aR
	}
	ba = a9
aS:
	ay = ba
	goto aN
aR:
	dt = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = dt
	goto aS
aO:
	m.StepsLeft = b - 1
	Fn5799(m, y, ay, as, W)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dv = m.G1
	if dv == bb {
		bc = y
		bd = ay
		be = bb
		goto j
	}
	goto aP
aQ:
	m.G0 = ax + 16
	bf = y
	goto i
O:
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	G = dI
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6709(m, w, x, G, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 4
		goto a
	}
	goto R
S:
	bg = 1
	m.StepsLeft = b - 1
	dM = Fn5919(m, z, 16914741, bg)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bg {
		i = G
		j = z
		k = w
		l = x
		n = d
		o = 5
		goto a
	}
	bh = dM
	goto T
U:
	m.G0 = g + 32
	m.StepsLeft = b
	return az
V:
	m.StepsLeft = b - 1
	Fn2372(m, H, 16783022)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		i = H
		j = X
		k = Y
		l = Z
		n = d
		o = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6924(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aM, aN, aO, aP, aQ, e, aR, aS, aT, aU, aV, aW, aX, f, z int32
	var ah, T, A, B, ai, aY, aZ, a0, a1, a2, a3, a4, i, a5, a6, aj int32
	var C, o, a7, p, a8, ak, al, a9, ba, U, bb, am, an, V, bc, bd int32
	var ao, be, D, bf, bg, ap, c, W, E, q, j, bh, bi, bj, X, bk int32
	var bl, F, bm, Y, Z, aq, ar, aa, k, bn, ab, bo, bp, bq, br, bs int32
	var as, bt, bu, at, au, bv, bw, bx, by, bz, bA, bB, av, bC, bD, aw int32
	var bE, G, H, bF, bG, ax, I, bH, ay, bI, bJ, az, ac, bK, bL, bM int32
	var bN, bO, bP, bQ, aA, bR, bS, bT, aB, bU, d, bV, bW, aC, bX, aD int32
	var l, J, bY, K, bZ, b0, L, r, s, b1, b2, b3, N, b4, aE, b5 int32
	var aF, aG, n, O, P, Q, aH, b6, aI, R, ad, ae, af, ag, b7, aJ int32
	var aK, b8, aL, S, b9, t, u, v, w, x, y, ca, cb, cc, cd, ce int32
	var cf, g, cg, ch, ci int32
	h = 0
	aM = m.G1
	if aM == 2 {
		goto h
	}
	f = l0
	z = l1
	ah = h
	T = h
	A = h
	B = h
	ai = h
i:
	aY = m.G1
	if aY == 2 {
		goto j
	}
	i = h
k:
	a5 = m.G1
	if a5 == 0 {
		goto l
	}
	C = ah
	o = ai
m:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	p = C
o:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(i == ak) != 0 {
		goto p
	}
	U = T
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	V = U
s:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	D = f
u:
	bf = m.G1
	if bf == 0 {
		goto v
	}
	ap = V
w:
	c = D
	W = p
	E = ap
	q = A
	j = B
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	X = W
z:
	bk = m.G1
	if bk == 0 {
		goto A
	}
	F = X
B:
	bm = m.G1
	if bm == 0 {
		goto C
	}
	aa = F
	k = E
D:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	d = q
F:
	bV = m.G1
	if bV == 0 {
		goto G
	}
	l = aa
	J = j
H:
	bY = m.G1
	if bY == 0 {
		goto I
	}
	L = k
	r = d
	s = J
J:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	N = L
L:
	b4 = m.G1
	if b4 == 0 {
		goto M
	}
	aF = l
	aG = N
N:
	n = aF
	O = aG
	P = r
	Q = s
b:
	if n != 0 {
		goto O
	}
	aH = c + 16
P:
	b6 = m.G1
	if b6 != 0 {
		goto Q
	}
	aI = aH
R:
	R = n
	ad = O
	ae = P
	af = Q
	ag = aI
d:
	b7 = m.G1
	if b7 == 0 {
		goto S
	}
T:
	aK = R
U:
	b8 = m.G1
	if b8 != 0 {
		goto V
	}
	aL = 0
W:
	S = aL
c:
	b9 = m.G1
	if b9 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 28
	aQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = aR
	z = aX
	ah = aS
	T = aT
	A = aU
	B = aV
	ai = aW
	goto i
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = y
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 28
	m.StepsLeft = b
	return 0
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	i = a4
	goto k
l:
	a6 = m.G0
	aj = a6 - 16
	m.G0 = aj
	C = base.B2i32(f == 0)
	o = aj
	goto m
n:
	if C != 0 {
		aK = C
		goto U
	}
	p = 0
	goto o
p:
	al = 0
	m.StepsLeft = b - 1
	a9 = Fn6919(m, f, z, al)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		t = f
		u = p
		v = T
		w = A
		x = B
		y = al
		goto a
	}
	U = a9
	goto q
r:
	am = 0
	an = base.B2i32(U == am)
	if an != am {
		V = an
		goto s
	}
	S = 6
	goto c
t:
	m.StepsLeft = b - 1
	bd = Fn6920(m, f)
	a = m.M
	b = m.StepsLeft
	ao = 1
	be = m.G1
	if be == ao {
		t = f
		u = p
		v = V
		w = A
		x = B
		y = ao
		goto a
	}
	D = bd
	goto u
v:
	bg = base.B2i32(D == 0)
	if D == 0 {
		S = p
		goto c
	}
	ap = bg
	goto w
y:
	m.StepsLeft = b - 1
	bi = Fn6919(m, c, z, 0)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		t = c
		u = W
		v = E
		w = q
		x = j
		y = 2
		goto a
	}
	X = bi
	goto z
A:
	if X == 0 {
		bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
		F = base.B2i32(bl&1 == 0)
		goto B
	}
	S = 6
	goto c
C:
	if F == 0 {
		goto Y
	}
	aq = F
	ar = E
Z:
	R = aq
	ad = ar
	ae = q
	af = j
	ag = c + 16
	goto d
aa:
	aa = Z
	k = Y
	goto D
Y:
	Y = c + 96
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z != 0 {
		goto aa
	}
	aq = Z
	ar = Y
	goto Z
E:
	ab = 0
	bo = m.G1
	if bo == 2 {
		goto ab
	}
	at = ab
	au = ab
ac:
	bv = m.G1
	if bv == 2 {
		goto ad
	}
	av = ab
ae:
	bC = m.G1
	if bC == 0 {
		goto af
	}
	G = at
	H = au
ag:
	bF = m.G1
	if bF == 0 {
		goto ah
	}
	I = G
ai:
	bH = m.G1
	ay = 0
	if base.B2i32(bH == ay)|base.B2i32(av == ay) != 0 {
		goto aj
	}
	az = I
ak:
	ac = az
e:
	bK = m.G1
	if bK == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bU = m.G1
	if bU == 1 {
		t = c
		u = aa
		v = k
		w = q
		x = j
		y = 3
		goto a
	}
	d = aB
	goto F
ab:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 8
	bs = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(as)))
	bu = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = bt
	au = bu
	goto ac
am:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = I
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = H
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	aB = 0
	goto f
ad:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	av = bB
	goto ae
af:
	bD = m.G0
	aw = bD - 16
	m.G0 = aw
	bE = *(*int32)(unsafe.Add(a, _consts[31]))
	G = bE
	H = aw
	goto ag
ah:
	if G == 0 {
		goto an
	}
	bG = *(*int32)(unsafe.Add(a, _consts[32]))
	if bG == 0 {
		ac = G
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	I = ax
	goto ai
an:
	ac = 18637072
	goto e
aj:
	m.StepsLeft = b - 1
	bI = Fn7216(m, I)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto am
	}
	az = bI
	goto ak
al:
	m.G0 = H + 16
	aB = ac
	goto f
G:
	if d == 0 {
		goto g
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bW != 0 {
		goto g
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if aC == 0 {
		R = aC
		ad = k
		ae = d
		af = j
		ag = c + 16
		goto d
	}
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	aD = 0
	l = aD
	J = base.B2i32(bX&1 == aD)
	goto H
I:
	if J != 0 {
		n = l
		O = k
		P = d
		Q = J
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	bZ = base.B2i32(K == 0)
	if K == 0 {
		n = l
		O = K
		P = d
		Q = bZ
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	L = K
	r = b0
	s = o + 12
	goto J
K:
	m.StepsLeft = b - 1
	b2 = Fn5818(m, L, r, s)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		t = c
		u = l
		v = L
		w = r
		x = s
		y = 4
		goto a
	}
	N = b2
	goto L
M:
	aE = base.B2i32(N == 0)
	if N == 0 {
		n = l
		O = aE
		P = r
		Q = s
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aF = b5
	aG = aE
	goto N
O:
	aH = n
	goto P
Q:
	aI = c
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if aJ != 0 {
		c = aJ
		W = R
		E = ad
		q = ae
		j = af
		goto x
	}
	goto T
V:
	aL = aK
	goto W
X:
	m.G0 = o + 16
	m.StepsLeft = b
	return S
}
func Fn6954(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aX, aY, aZ, a0, a1, G, a2, a3, a4, s, H, I, a5, a6, a7 int32
	var a8, a9, ba, bb, J, bc, ak, bd, be, bf, bg, bh, t, bi, bj, bk int32
	var bl, f, K, al, g, bm, bn, bo, bp, bq, br, bs, d, bt, bu, h int32
	var u, i, bv, am, v, bw, bx, by, bz, bA, j, bB, bC, bD, bE, bF int32
	var L, w, an, N, ao, bG, bH, bI, bJ, bK, bL, bM, O, bN, ap, P int32
	var Q, R, bO, aq, bP, bQ, e, bR, ar, bS, bT, as, S, bU, at, bV int32
	var bW, au, av, aw, bX, bY, bZ, b0, b1, b2, k, b3, b4, b5, ax, b6 int32
	var c, b7, x, b8, l, b9, ay, ca, T, cb, cc, U, cd, V, ce, cf int32
	var az, cg, ch, ci, cj, ck, y, cl, cm, cn, co, W, X, n, aA, cp int32
	var cq, cr, cs, ct, cu, cv, aB, cw, cx, Y, Z, cy, aC, cz, cA, aD int32
	var cB, cC, cD, cE, cF, cG, cH, z, cI, cJ, cK, aE, cL, aF, A, cM int32
	var aG, cN, cO, aH, cP, cQ, aa, cR, aI, cS, cT, cU, cV, cW, ab, cX int32
	var cY, cZ, ac, ad, aJ, c0, c1, c2, c3, c4, c5, c6, ae, c7, c8, o int32
	var c9, B, C, da, aK, db, dc, aL, dd, D, de, af, df, dg, aM, dh int32
	var aN, aO, di, dj, dk, dl, dm, dn, ag, do, dp, dq, aP, dr, aQ, ds int32
	var p, q, r, dt, du, dv, dw, dx, dy, E, dz, dA, dB, aR, dC, ah int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, ai, dL, dM, dN, dO, dP, dQ, dR int32
	var dS, aS, dT, dU, dV, dW, dX, dY, dZ, aT, d0, d1, d2, d3, d4, aU int32
	var d5, d6, aV, aW, d7, d8, d9, ea, eb, ec, aj, ed, ee, ef int32
	F = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	s = l0
	H = l1
	I = l2
k:
	a5 = m.G1
	if a5 == 2 {
		goto l
	}
	J = F
m:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(J == ak) != 0 {
		goto n
	}
	ah = s
o:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(J == 1) != 0 {
		goto p
	}
q:
	d6 = m.G1
	if d6 == 0 {
		goto r
	}
	m.StepsLeft = b
	return
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 12
	a1 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	s = a2
	H = a3
	I = a4
	goto k
b:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aW
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = I
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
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
	J = bb
	goto m
n:
	bd = m.G1
	if bd == 2 {
		goto s
	}
	f = H
	K = s
	al = F
	g = I
t:
	bm = m.G1
	if bm == 2 {
		goto u
	}
	d = F
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	u = K
	i = al
x:
	bv = m.G1
	am = 0
	if base.B2i32(bv == am)|base.B2i32(d == am) != 0 {
		goto y
	}
	c = u
z:
	b7 = m.G1
	if b7 != 0 {
		goto A
	}
	x = base.B2i32(f == g)
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	l = x
D:
	b9 = m.G1
	if l != 0 {
		goto E
	}
	ay = 1
F:
	if ay != 0 {
		goto G
	}
	V = l
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
J:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(d == 2) != 0 {
		goto K
	}
	aF = V
L:
	A = aF
c:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
	aH = A
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	aa = aH
P:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 4) != 0 {
		goto Q
	}
	aQ = c
R:
	ds = m.G1
	if ds == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dC = m.G1
	if dC == 1 {
		aV = s
		aW = 0
		goto b
	}
	ah = aR
	goto o
s:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f = bl
	K = bi
	al = bk
	g = bj
	goto t
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = r
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(E))) = q
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 16
	aR = 0
	goto d
u:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	d = bs
	goto v
w:
	bu = m.G0
	h = bu - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = f
	u = h + 16
	i = h
	goto x
y:
	v = 0
	bw = m.G1
	if bw == 2 {
		goto T
	}
	L = 16883872
	w = u
	an = v
	N = v
	ao = v
U:
	bG = m.G1
	if bG == 2 {
		goto V
	}
	O = v
W:
	bN = m.G1
	if bN == 0 {
		goto X
	}
	Q = an
	R = ao
Y:
	bO = m.G1
	aq = 0
	if base.B2i32(bO == aq)|base.B2i32(O == aq) != 0 {
		goto Z
	}
	e = Q
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	S = N
ac:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(O == 1) != 0 {
		goto ad
	}
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		p = f
		q = u
		r = 0
		goto a
	}
	c = ax
	goto z
T:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 20
	bA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	L = bB
	w = bF
	an = bC
	N = bD
	ao = bE
	goto U
f:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aw
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	ax = 0
	goto e
V:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	O = bM
	goto W
X:
	ap = m.G0
	P = ap - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = w
	Q = ap
	R = P
	goto Y
Z:
	m.StepsLeft = b - 1
	bP = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		au = Q
		av = N
		aw = 0
		goto f
	}
	e = bP
	goto aa
ab:
	ar = e + 16
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bS&32 != 0 {
		goto ag
	}
	as = ar
ah:
	S = as
	goto ac
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bT
	goto ah
ad:
	m.StepsLeft = b - 1
	Fn5799(m, e, S, L, w)
	a = m.M
	b = m.StepsLeft
	at = 1
	bV = m.G1
	if bV == at {
		au = e
		av = S
		aw = at
		goto f
	}
	goto ae
af:
	m.G0 = R + 16
	ax = e
	goto e
A:
	x = f
	goto B
C:
	if x != 0 {
		A = x
		goto c
	}
	l = base.B2i32(g != -1)
	goto D
E:
	ay = b9
	goto F
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(d == 1) != 0 {
		goto ai
	}
	U = l
aj:
	cd = m.G1
	if cd == 0 {
		A = U
		goto c
	}
	V = U
	goto H
ai:
	T = 1
	m.StepsLeft = b - 1
	cb = Fn5919(m, c, 16928979, T)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == T {
		p = l
		q = c
		r = T
		goto a
	}
	U = cb
	goto aj
I:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto J
K:
	az = 0
	cg = m.G1
	if cg == 2 {
		goto ak
	}
	W = c
	X = 16883325
	n = i
	aA = az
al:
	cp = m.G1
	if cp == 2 {
		goto am
	}
	aB = az
an:
	cw = m.G1
	if cw == 0 {
		goto ao
	}
	Z = aA
ap:
	cy = m.G1
	aC = 0
	if base.B2i32(cy == aC)|base.B2i32(aB == aC) != 0 {
		goto aq
	}
	aD = n
ar:
	cB = m.G1
	if cB == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cL = m.G1
	if cL == 1 {
		p = V
		q = c
		r = 2
		goto a
	}
	aF = aE
	goto L
ak:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 16
	ck = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	co = *(*int32)(unsafe.Add(a, uint32(y)+12))
	W = cl
	X = cm
	n = cn
	aA = co
	goto al
at:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = W
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Z
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 16
	aE = 0
	goto g
am:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aB = cv
	goto an
ao:
	cx = m.G0
	Y = cx - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	Z = Y
	goto ap
aq:
	m.StepsLeft = b - 1
	cz = Fn5794(m, W, X, n)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto at
	}
	aD = cz
	goto ar
as:
	m.G0 = Z + 16
	aE = aD
	goto g
M:
	aG = 1
	m.StepsLeft = b - 1
	cN = Fn5919(m, c, 16943024, aG)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == aG {
		p = A
		q = c
		r = 3
		goto a
	}
	aH = cN
	goto N
O:
	cQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = cQ
	goto P
Q:
	aI = 0
	cS = m.G1
	if cS == 2 {
		goto au
	}
	ac = aa
	ad = c
	aJ = aI
av:
	c0 = m.G1
	if c0 == 2 {
		goto aw
	}
	ae = aI
ax:
	c7 = m.G1
	if c7 == 0 {
		goto ay
	}
	B = ad
	C = aJ
az:
	da = m.G1
	aK = 0
	if base.B2i32(da == aK)|base.B2i32(ae == aK) != 0 {
		goto aA
	}
	aL = B
aB:
	dd = m.G1
	if dd != 0 {
		goto aC
	}
	D = C + 8
aD:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ae == 1) != 0 {
		goto aE
	}
	aM = D
aF:
	dh = m.G1
	if dh == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		p = aa
		q = c
		r = 4
		goto a
	}
	aQ = aP
	goto R
au:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 12
	cW = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(ab)))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ac = cX
	ad = cZ
	aJ = cY
	goto av
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = aO
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = C
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	aP = 0
	goto h
aw:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	ae = c6
	goto ax
ay:
	c8 = m.G0
	o = c8 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ad
	c9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c9
	B = o + 8
	C = o
	goto az
aA:
	m.StepsLeft = b - 1
	db = Fn5960(m, B)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		aN = B
		aO = 0
		goto i
	}
	aL = db
	goto aB
aC:
	D = aL
	goto aD
aE:
	af = 1
	m.StepsLeft = b - 1
	df = Fn4440(m, af, D, ac)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == af {
		aN = D
		aO = af
		goto i
	}
	aM = df
	goto aF
aG:
	m.G0 = C + 16
	aP = aM
	goto h
S:
	m.G0 = i + 32
	aR = aQ
	goto d
p:
	dE = m.G1
	if dE == 2 {
		goto aH
	}
	ai = ah
aI:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aJ
	}
	aS = 0
aK:
	if base.B2i32(dL == 0)|base.B2i32(aS == 0) != 0 {
		goto aL
	}
aM:
	dU = m.G1
	if dU == 0 {
		goto aN
	}
aO:
	aU = 1
	d5 = m.G1
	if d5 == aU {
		aV = ah
		aW = aU
		goto b
	}
	goto q
aH:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	ai = dK
	goto aI
aP:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + aT
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = ai
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + aT
	goto aO
aJ:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aS = dS
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn2486(m, ai, 6, 10)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var n, I, J, K, L, N, h, O, P, Q, R, S, b, d, i, t int32
	var u, T, U, V, W, X, Y, Z, v, aa, ab, r, f, ac, ad, g int32
	var w, ae, x, y, z, af, A, B, ag, s, o, C, j, c, ah, ai int32
	var D, aj, ak, E, p, F, al, q, G, am, H, k, an, ao, ap, aq int32
	var ar, as, at, l, au, av, aw int32
	n = 0
	I = m.G1
	if I == 2 {
		goto g
	}
	b = l0
	d = l1
	i = l2
	t = n
	u = n
h:
	T = m.G1
	if T == 2 {
		goto i
	}
	v = n
j:
	aa = m.G1
	if aa == 0 {
		goto k
	}
	r = n
	f = u
l:
	ac = m.G1
	if ac == 0 {
		goto m
	}
	o = i
	C = r
	j = t
	c = f
n:
	ah = m.G1
	if ah == 0 {
		goto o
	}
p:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(v == D) != 0 {
		goto q
	}
d:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	H = c
s:
	k = H
a:
	an = m.G1
	if an == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 20
	N = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = O
	d = P
	i = Q
	t = S
	u = R
	goto h
u:
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as + 4
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw + 20
	m.StepsLeft = e
	return 0
i:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = Z
	goto j
k:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	r = base.B2i32(ab&31 != 1)
	f = 10
	goto l
m:
	if r != 0 {
		k = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ad != g&-1945632769 {
		k = f
		goto a
	}
	w = int32(uint32(g)>>19) & 127
	ae = *(*int32)(unsafe.Add(a, _consts[76]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ae+g&524287*20+17))))
	if uint32(x) < uint32(w) {
		goto v
	}
	y = x
w:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(y) <= uint32(z) {
		k = f
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = 524287
	B = af&A | g&2146959360
	if B == A {
		k = f
		goto a
	}
	if g&1610612736 != 0 {
		goto x
	}
	s = b
y:
	*(*int32)(unsafe.Add(a, uint32(s+z<<2+12))) = d
	o = B
	C = base.B2i32(d == 0)
	j = g
	c = s
	goto n
v:
	y = w
	goto w
x:
	ag = *(*int32)(unsafe.Add(a, uint32(b+12)))
	s = ag
	goto y
o:
	if C != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	goto p
q:
	m.StepsLeft = e - 1
	Fn2819(m, c, d)
	a = m.M
	e = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		goto u
	}
	goto d
r:
	if o == j {
		goto b
	}
	E = o & 470286335
	if base.B2i32(b == 0)|b&3 != 0 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p&31 != 26 {
		goto e
	}
	if p&127002 == 53274 {
		goto e
	}
	if j&268435456 != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p & -131078
f:
	if b == c {
		goto b
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&31 != 26 {
		goto c
	}
	if q&127002 == 53274 {
		goto c
	}
	if j&268435456 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q & -131078
b:
	H = d
	goto s
e:
	F = b + 8
	al = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = al&1677197312 | E
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(b))) = p | 131072
	goto f
c:
	G = c + 8
	am = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = am&1677197312 | E
	goto b
A:
	*(*int32)(unsafe.Add(a, uint32(c))) = q | 131072
	goto b
t:
	m.StepsLeft = e
	return k
}
func Fn7130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW, v, x, ak int32
	var al, am, an, aX, aY, aZ, a0, a1, a2, a3, w, a4, a5, ao, Q, a6 int32
	var ap, aq, c, e, d, y, z, a7, ar, a8, R, as, A, f, B, at int32
	var C, D, E, a9, au, g, ba, bb, S, bc, h, p, i, bd, av, be int32
	var T, aw, F, j, U, G, H, V, bf, W, I, bg, bh, ax, ay, X int32
	var az, bi, k, l, n, bj, aA, aB, bk, bl, bm, bn, bo, Y, bp, bq int32
	var br, J, Z, aa, bs, bt, bu, bv, bw, bx, by, ab, bz, aC, bA, bB int32
	var ac, bC, aD, bD, bE, aE, aF, bF, bG, bH, bI, bJ, bK, ad, bL, bM int32
	var bN, bO, bP, q, r, s, bQ, aG, aH, bR, bS, bT, bU, bV, ae, bW int32
	var bX, bY, K, af, ag, bZ, b0, b1, b2, b3, b4, b5, ah, b6, aI, b7 int32
	var b8, ai, b9, aJ, ca, cb, aK, aL, cc, cd, ce, cf, cg, ch, aj, ci int32
	var cj, ck, cl, cm, L, N, O, P, cn, co, cp, cq, cr, cs, t, ct int32
	var cu, cv int32
	u = 0
	aM = m.G1
	if aM == 2 {
		goto f
	}
	v = l0
	x = l1
	ak = u
	al = u
	am = u
	an = u
g:
	aX = m.G1
	if aX == 2 {
		goto h
	}
	w = u
i:
	a4 = m.G1
	if a4 == 0 {
		goto j
	}
	c = x
	e = ak
	d = al
	y = am
	z = an
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	C = c
	D = e
	E = d
m:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(w == au) != 0 {
		goto n
	}
	S = D
o:
	bc = m.G1
	if bc == 0 {
		ay = C
		X = S
		az = E
		goto p
	}
	h = C
	p = S
	i = E
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	G = h
	H = p
	V = i
s:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	ax = H
u:
	ay = G
	X = ax
	az = V
p:
	bi = m.G1
	if bi == 0 {
		goto v
	}
	k = ay
	l = X
	n = az
a:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(w == 2) != 0 {
		goto w
	}
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	q = k
	r = l
	s = n
b:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 3) != 0 {
		goto z
	}
A:
	cm = m.G1
	if cm == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = aR
	x = aW
	ak = aS
	al = aT
	am = aU
	an = aV
	goto g
c:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = z
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 24
	m.StepsLeft = b
	return 0
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	w = a3
	goto i
j:
	a5 = m.G0
	ao = 16
	Q = a5 - ao
	m.G0 = Q
	a6 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(a6+ao)))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	c = base.B2i32(x != 10)
	e = ap
	d = aq & 2147418113
	y = Q
	z = aq
	goto k
l:
	if c != 0 {
		h = c
		p = e
		i = d
		goto q
	}
	if d == 858980353 {
		k = c
		l = e
		n = d
		goto a
	}
	if d == 1145307137 {
		k = c
		l = e
		n = d
		goto a
	}
	if z&2 == 0 {
		goto C
	}
	A = e
	f = d
D:
	if f == 858980353 {
		k = c
		l = A
		n = f
		goto a
	}
	if f == 1145307137 {
		k = c
		l = A
		n = f
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(A-4)))
	at = base.B2i32(B == 0)
	if B == 0 {
		k = at
		l = B
		n = f
		goto a
	}
	C = at
	D = B
	E = f
	goto m
C:
	ar = e
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	R = a8 & -4
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if as&2 == 0 {
		ar = R
		goto E
	}
	A = R
	f = as & 2147418113
	goto D
n:
	g = 0
	m.StepsLeft = b - 1
	ba = Fn7128(m, v, D, g, g, g, g, g, g)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		L = C
		N = D
		O = E
		P = g
		goto c
	}
	S = ba
	goto o
r:
	if i == 858980353 {
		q = h
		r = p
		s = i
		goto b
	}
	if i == 1145307137 {
		q = h
		r = p
		s = i
		goto b
	}
	if z&2 == 0 {
		goto F
	}
	F = p
	j = i
G:
	if j == 858980353 {
		q = h
		r = F
		s = j
		goto b
	}
	if j == 1145307137 {
		q = h
		r = F
		s = j
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(F-4)))
	if U == 0 {
		q = h
		r = U
		s = j
		goto b
	}
	G = y + 12
	H = U
	V = j
	goto s
F:
	av = p
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = *(*int32)(unsafe.Add(a, uint32(av-4)))
	T = be & -4
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if aw&2 == 0 {
		av = T
		goto H
	}
	F = T
	j = aw & 2147418113
	goto G
t:
	W = 1
	I = 0
	m.StepsLeft = b - 1
	bg = Fn7128(m, v, H, W, G, I, I, I, I)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == W {
		L = G
		N = H
		O = V
		P = W
		goto c
	}
	ax = bg
	goto u
v:
	m.G0 = y + 16
	m.StepsLeft = b
	return X
w:
	aA = 2
	aB = 0
	bk = m.G1
	if bk == aA {
		goto I
	}
	J = 16832027
	Z = aA
	aa = aB
J:
	bs = m.G1
	if bs == 2 {
		goto K
	}
	ab = aB
L:
	bz = m.G1
	aC = 0
	if base.B2i32(bz == aC)|base.B2i32(ab == aC) != 0 {
		goto M
	}
	ac = J
N:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(ab == 1) != 0 {
		goto O
	}
P:
	bE = m.G1
	if bE == 0 {
		goto Q
	}
R:
	bO = m.G1
	if bO == 1 {
		L = k
		N = l
		O = n
		P = 2
		goto c
	}
	goto x
I:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 12
	bo = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	br = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	J = bp
	Z = bq
	aa = br
	goto J
d:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aF
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aE
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aa
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	goto R
K:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto L
M:
	m.StepsLeft = b - 1
	bA = Fn7205(m, J, Z, aa)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aE = J
		aF = 0
		goto d
	}
	ac = bA
	goto N
O:
	m.StepsLeft = b - 1
	Fn2474(m, ac)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bD = m.G1
	if bD == aD {
		aE = ac
		aF = aD
		goto d
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aG = 2
	aH = 0
	bR = m.G1
	if bR == aG {
		goto S
	}
	K = 16832027
	af = aG
	ag = aH
T:
	bZ = m.G1
	if bZ == 2 {
		goto U
	}
	ah = aH
V:
	b6 = m.G1
	aI = 0
	if base.B2i32(b6 == aI)|base.B2i32(ah == aI) != 0 {
		goto W
	}
	ai = K
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(ah == 1) != 0 {
		goto Y
	}
Z:
	cb = m.G1
	if cb == 0 {
		goto aa
	}
ab:
	cl = m.G1
	if cl == 1 {
		L = q
		N = r
		O = s
		P = 3
		goto c
	}
	goto A
S:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	K = bW
	af = bX
	ag = bY
	goto T
e:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aL
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ag
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	goto ab
U:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ah = b5
	goto V
W:
	m.StepsLeft = b - 1
	b7 = Fn7205(m, K, af, ag)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aK = K
		aL = 0
		goto e
	}
	ai = b7
	goto X
Y:
	m.StepsLeft = b - 1
	Fn2474(m, ai)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	ca = m.G1
	if ca == aJ {
		aK = ai
		aL = aJ
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, aC, e, i int32
	var A, B, C, k, R, aD, aE, aF, aG, aH, aI, aJ, l, aK, aL, D int32
	var p, d, aM, w, x, aN, S, aO, aP, T, y, g, aQ, aR, E, U int32
	var V, j, F, G, aS, aT, W, aU, X, H, c, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, Y, a4, Z, aa, a5, a6, a7, ab, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, I, J, K, bh, ac, bi, bj, bk, bl, bm, bn int32
	var bo, ad, bp, bq, br, bs, bt, bu, bv, ae, bw, bx, n, L, by, af int32
	var bz, bA, bB, bC, bD, bE, bF, bG, ag, bH, bI, bJ, bK, bL, bM, bN int32
	var ah, ai, aj, bO, ak, bP, bQ, bR, bS, bT, bU, bV, al, bW, bX, bY int32
	var bZ, b0, b1, b2, am, b3, b4, o, N, b5, an, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ao, ce, cf, cg, ch, ci, cj, ck, q, r, s, t, cl int32
	var cm, cn, co, cp, cq, h, cr, cs, ct int32
	var cu, z, ap, O, cv, u, P, aq, v int64
	_, _ = bz, b6
	Q = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	e = l0
	i = l1
	A = l2
	B = l3
	C = l4
	k = 247
	R = Q
	z = 0
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	l = Q
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	p = C
	d = R
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	w = p
	x = k
	O = z
k:
	aN = m.G1
	S = 0
	if base.B2i32(aN == S)|base.B2i32(l == S) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	y = w
	g = x
	u = O
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	G = y
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	X = e
s:
	H = G
	c = X
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	I = c
	J = H
	K = g
	P = u
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	ah = I
	ai = J
	aj = K
	aq = P
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 4) != 0 {
		goto E
	}
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cu = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aw
	i = aC
	A = ax
	B = ay
	C = aA
	k = az
	R = aB
	z = cu
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 36
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto g
h:
	aL = m.G0
	D = aL - 48
	m.G0 = D
	*(*uint8)(unsafe.Add(a, uint32(D)+47)) = uint8(C)
	p = base.B2i32(331 <= uint32(k))
	d = D
	goto i
j:
	if p != 0 {
		I = e
		J = p
		K = k
		P = z
		goto z
	}
	if k != 247 {
		ah = e
		ai = p
		aj = k
		aq = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 47
	w = d + 16
	x = d + 8
	O = ap
	goto k
l:
	m.StepsLeft = b - 1
	Fn7580(m, x, e, 18018244, w, 2)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		q = e
		r = w
		s = x
		v = O
		t = 0
		goto a
	}
	goto m
n:
	cv = *(*int64)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	y = base.B2i32(T == 0)
	g = T
	u = cv
	goto o
p:
	if y != 0 {
		F = y
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	E = *(*int32)(unsafe.Add(a, uint32(g+8)))
	U = aR - E
	V = E + g
	j = (-12 - V) & 3
	if uint32(U) < uint32(j) {
		F = j
		goto b
	}
	if uint32(U-j) < 24 {
		F = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = j + E + 24
	H = j
	c = j + (V + 12)
	goto t
b:
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	aT = Fn7533(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	W = 1
	aU = m.G1
	if aU == W {
		q = e
		r = G
		s = g
		v = u
		t = W
		goto a
	}
	X = aT
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 247
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	Y = 0
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
K:
	a7 = m.G1
	ab = 0
	if base.B2i32(a7 == ab)|base.B2i32(Y == ab) != 0 {
		goto L
	}
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
c:
	bf = m.G1
	if bf == 1 {
		q = c
		r = H
		s = g
		v = u
		t = 2
		goto a
	}
	goto x
O:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	goto c
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Y = a3
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == -1 {
		goto K
	}
	aa = i + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a5 == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn7532(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = d + 48
	m.StepsLeft = b
	return
A:
	ac = 0
	bi = m.G1
	if bi == 2 {
		goto R
	}
	ad = ac
S:
	bp = m.G1
	if bp == 2 {
		goto T
	}
	ae = ac
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	L = ad
W:
	by = m.G1
	af = 0
	if base.B2i32(by == af)|base.B2i32(ae == af) != 0 {
		goto X
	}
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	bM = m.G1
	if bM == 1 {
		q = I
		r = J
		s = K
		v = P
		t = 3
		goto a
	}
	goto B
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ad = bo
	goto S
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ag
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ag
	goto aa
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ae = bv
	goto U
V:
	bx = m.G0
	n = bx - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(n))) = 16921212
	L = n
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn8169(m, 18622928, 16974679, L)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	ak = 0
	bP = m.G1
	if bP == 2 {
		goto ac
	}
	al = ak
ad:
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	am = ak
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	N = al
ah:
	b5 = m.G1
	an = 0
	if base.B2i32(b5 == an)|base.B2i32(am == an) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 1 {
		q = ah
		r = ai
		s = aj
		v = aq
		t = 4
		goto a
	}
	goto F
ac:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = bV
	goto ad
am:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + ao
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ao
	goto al
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	am = b2
	goto af
ag:
	b4 = m.G0
	o = b4 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(o))) = 16856721
	N = o
	goto ah
ai:
	m.StepsLeft = b - 1
	b6 = Fn8169(m, 18622928, 16974679, N)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, au, av, aw, ax, ay, d, az, aA, aB, aC, aD, aE, aF, aG, e int32
	var h, C, D, o, p, R, S, aH, aI, aJ, aK, aL, aM, aN, k, aO int32
	var aP, T, w, i, aQ, E, aR, x, y, aS, U, V, aT, aU, W, g int32
	var z, aV, aW, F, X, Y, j, G, H, aX, aY, Z, aZ, aa, I, c int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, ab, a9, ac, ad, ba, bb, bc int32
	var ae, bd, be, bf, bg, bh, bi, bj, bk, bl, J, K, L, bm, af, bn int32
	var bo, bp, bq, br, bs, bt, ag, bu, bv, bw, bx, by, bz, bA, ah, bB int32
	var bC, l, N, bD, ai, bE, bF, bG, bH, bI, bJ, bK, bL, aj, bM, bN int32
	var bO, bP, bQ, bR, bS, ak, al, am, bT, an, bU, bV, bW, bX, bY, bZ int32
	var b0, ao, b1, b2, b3, b4, b5, b6, b7, ap, b8, b9, n, O, ca, aq int32
	var cb, cc, cd, ce, cf, cg, ch, ci, ar, cj, ck, cl, cm, cn, co, cp int32
	var q, r, s, t, cq, cr, cs, ct, cu, cv, f, cw, cx, cy int32
	var cz, A, as, P, cA, u, Q, at, v int64
	_, _ = bE, cb
	B = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	e = l0
	h = l1
	C = l2
	D = l3
	o = l4
	p = l5
	R = B
	S = B
	A = 0
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	k = B
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	w = R
	i = S
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	x = p
	y = w
	P = A
k:
	aS = m.G1
	U = 0
	if base.B2i32(aS == U)|base.B2i32(k == U) != 0 {
		goto l
	}
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	g = x
	z = y
	u = P
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	H = z
q:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	aa = e
s:
	I = H
	c = aa
t:
	a0 = m.G1
	if a0 == 0 {
		goto u
	}
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	J = c
	K = g
	L = I
	Q = u
z:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
	ak = J
	al = K
	am = L
	at = Q
D:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 40
	ay = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int64)(unsafe.Add(a, uint32(d)+32))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = az
	h = aG
	C = aA
	D = aB
	o = aC
	p = aD
	R = aE
	S = aF
	A = cz
	goto e
a:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = t
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = i
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = v
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 40
	m.StepsLeft = b
	return
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto g
h:
	aP = m.G0
	T = aP - 16
	m.G0 = T
	w = base.B2i32(331 <= uint32(o))
	i = T
	goto i
j:
	if w != 0 {
		J = e
		K = p
		L = w
		Q = A
		goto z
	}
	E = o * 12
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[77]))))
	if aR != 4 {
		ak = e
		al = p
		am = E
		at = A
		goto D
	}
	as = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = as
	x = E + 18015280
	y = i + 8
	P = as
	goto k
l:
	V = 1
	m.StepsLeft = b - 1
	Fn7580(m, i, e, x, y, V)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == V {
		q = e
		r = x
		s = y
		v = P
		t = 0
		goto a
	}
	goto m
n:
	cA = *(*int64)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	g = W
	z = base.B2i32(W == 0)
	u = cA
	goto o
p:
	if z != 0 {
		G = z
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+4)))
	F = *(*int32)(unsafe.Add(a, uint32(g+8)))
	X = aW - F
	Y = g + F
	j = (-12 - Y) & 3
	if uint32(X) < uint32(j) {
		G = j
		goto b
	}
	if uint32(X-j) < 24 {
		G = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = F + j + 24
	I = j
	c = j + (Y + 12)
	goto t
b:
	H = G
	goto q
r:
	m.StepsLeft = b - 1
	aY = Fn7533(m, e, 24, 4)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aZ = m.G1
	if aZ == Z {
		q = e
		r = g
		s = H
		v = u
		t = Z
		goto a
	}
	aa = aY
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	ab = 0
I:
	a9 = m.G1
	if a9 == 0 {
		goto J
	}
K:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(ab == ae) != 0 {
		goto L
	}
M:
	be = m.G1
	if be == 0 {
		goto N
	}
c:
	bk = m.G1
	if bk == 1 {
		q = c
		r = g
		s = I
		v = u
		t = 2
		goto a
	}
	goto x
O:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	goto c
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = a8
	goto I
J:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if ac == -1 {
		goto K
	}
	ad = h + 4
	ba = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ba == 0 {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(h))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(h+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(ad))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn7532(m)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = i + 16
	m.StepsLeft = b
	return
A:
	af = 0
	bn = m.G1
	if bn == 2 {
		goto R
	}
	ag = af
S:
	bu = m.G1
	if bu == 2 {
		goto T
	}
	ah = af
U:
	bB = m.G1
	if bB == 0 {
		goto V
	}
	N = ag
W:
	bD = m.G1
	ai = 0
	if base.B2i32(bD == ai)|base.B2i32(ah == ai) != 0 {
		goto X
	}
Y:
	bG = m.G1
	if bG == 0 {
		goto Z
	}
aa:
	bR = m.G1
	if bR == 1 {
		q = J
		r = K
		s = L
		v = Q
		t = 3
		goto a
	}
	goto B
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ag = bt
	goto S
ab:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + aj
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = N
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + aj
	goto aa
T:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	ah = bA
	goto U
V:
	bC = m.G0
	l = bC - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(l))) = 16921212
	N = l
	goto W
X:
	m.StepsLeft = b - 1
	bE = Fn8169(m, 18622928, 16974679, N)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	an = 0
	bU = m.G1
	if bU == 2 {
		goto ac
	}
	ao = an
ad:
	b1 = m.G1
	if b1 == 2 {
		goto ae
	}
	ap = an
af:
	b8 = m.G1
	if b8 == 0 {
		goto ag
	}
	O = ao
ah:
	ca = m.G1
	aq = 0
	if base.B2i32(ca == aq)|base.B2i32(ap == aq) != 0 {
		goto ai
	}
aj:
	cd = m.G1
	if cd == 0 {
		goto ak
	}
al:
	co = m.G1
	if co == 1 {
		q = ak
		r = al
		s = am
		v = at
		t = 4
		goto a
	}
	goto F
ac:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ao = b0
	goto ad
am:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ar = 4
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ar
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = O
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + ar
	goto al
ae:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ap = b7
	goto af
ag:
	b9 = m.G0
	n = b9 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 16827254
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 16886540
	*(*int32)(unsafe.Add(a, uint32(n))) = 16856721
	O = n
	goto ah
ai:
	m.StepsLeft = b - 1
	cb = Fn8169(m, 18622928, 16974679, O)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var e, i, d, av, aw, T, U, V, W, ba, bb, bc, bd, be, bf, bg int32
	var v, bh, bi, ax, bj, b, w, bk, ay, bl, az, bm, aA, bn, bo, x int32
	var r, s, k, l, bp, aB, X, bq, br, bs, bt, bu, n, bv, bw, bx int32
	var by, bz, bA, bB, y, Y, Z, aa, z, A, aC, bC, bD, bE, bF, bG int32
	var bH, bI, aD, bJ, aE, o, aF, bK, bL, ab, aG, aH, B, bM, aI, bN int32
	var bO, aJ, f, bP, bQ, bR, bS, bT, bU, bV, bW, p, bX, bY, bZ, aK int32
	var b0, q, b1, ac, b2, b3, b4, b5, C, D, E, F, G, b6, aL, b7 int32
	var b8, ad, ae, af, ag, ah, ai, aj, ak, b9, aM, ca, cb, cc, cd, ce int32
	var cf, cg, aN, ch, ci, cj, ck, cl, cm, cn, aO, co, cp, t, al, cq int32
	var aP, cr, cs, ct, cu, cv, cw, cx, cy, aQ, cz, cA, cB, cC, cD, cE int32
	var cF, am, an, ao, ap, aq, ar, as, at, cG, aR, cH, cI, cJ, cK, cL int32
	var cM, cN, aS, cO, cP, cQ, cR, cS, cT, cU, aT, cV, cW, u, au, cX int32
	var aU, cY, cZ, c0, c1, c2, c3, c4, c5, aV, c6, c7, c8, c9, da, db int32
	var dc, H, I, J, K, L, N, O, P, Q, dd, de, df, dg, dh, di int32
	var h, dj, dk, dl int32
	var R, S, dm, dn, do, dp, dq, dr int64
	_, _ = cr, cY
	j = 0
	aW = m.G1
	if aW == 2 {
		goto e
	}
	e = l0
	i = l1
	d = l2
	av = j
	aw = j
	T = j
	U = j
	V = j
	W = j
f:
	ba = m.G1
	if ba == 2 {
		goto g
	}
	v = j
h:
	bh = m.G1
	if bh == 0 {
		goto i
	}
	b = av
	w = aw
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	x = w
	r = T
	s = U
	k = V
	l = W
l:
	bp = m.G1
	aB = 0
	if base.B2i32(bp == aB)|base.B2i32(v == aB) != 0 {
		goto m
	}
	q = x
n:
	b1 = m.G1
	if b1 == 0 {
		goto o
	}
	C = e
	D = i
	E = d
	F = r
	G = s
p:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 1) != 0 {
		goto q
	}
r:
	b8 = m.G1
	if b8 == 0 {
		goto s
	}
	ad = C
	ae = D
	af = E
	ag = q
	ah = F
	ai = G
	aj = k
	ak = l
t:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 2) != 0 {
		goto u
	}
v:
	cF = m.G1
	if cF == 0 {
		goto w
	}
	am = ad
	an = ae
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(v == 3) != 0 {
		goto x
	}
y:
	dc = m.G1
	if dc == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = a1
	i = a9
	d = a2
	av = a3
	aw = a4
	T = a5
	U = a6
	V = a8
	W = a7
	goto f
a:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = Q
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = O
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 36
	m.StepsLeft = c
	return 0
g:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	v = bg
	goto h
i:
	bi = m.G0
	ax = bi - 80
	m.G0 = ax
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	b = ax
	w = base.B2i32(bj != 74)
	goto j
k:
	if w != 0 {
		ad = e
		ae = i
		af = d
		ag = w
		ah = T
		ai = U
		aj = V
		ak = W
		goto t
	}
	ay = e + 28
	bl = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bl + 1
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	bm = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bm - aA
	bn = *(*int32)(unsafe.Add(a, uint32(e+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA - bn
	R = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	dm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dm
	x = az
	r = bo
	s = i | 2
	k = b + 16
	l = b + 32
	goto l
m:
	X = 0
	bq = m.G1
	if bq == 2 {
		goto A
	}
	y = r
	Y = x
	Z = s
	aa = l
	z = k
	A = b
	aC = X
B:
	bC = m.G1
	if bC == 2 {
		goto C
	}
	aD = X
D:
	bJ = m.G1
	if bJ == 0 {
		goto E
	}
	o = aC
	aF = X
F:
	bK = m.G1
	if bK == 0 {
		goto G
	}
H:
	bM = m.G1
	aI = 0
	if base.B2i32(bM == aI)|base.B2i32(aD == aI) != 0 {
		goto I
	}
	aJ = o
J:
	f = aJ
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = m.G1
	if b0 == 1 {
		H = e
		I = i
		J = d
		K = x
		L = r
		N = s
		O = k
		P = l
		Q = 0
		goto a
	}
	q = aK
	goto n
A:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	bw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = bv
	Y = bB
	Z = bw
	aa = bx
	z = by
	A = bz
	aC = bA
	goto B
M:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = o
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 28
	aK = 0
	goto c
C:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	aD = bI
	goto D
E:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	o = aE
	aF = base.B2i32(aE == 0)
	goto F
G:
	if aF != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aG = bL - ab
	aH = o + ab
	B = (-12 - aH) & 3
	if uint32(aG) < uint32(B) {
		goto d
	}
	if !(uint32(aG-B) < 48) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = B + ab + 48
		f = B + (aH + 12)
		goto K
	}
d:
	goto H
I:
	m.StepsLeft = c - 1
	bN = Fn7533(m, y, 48, 4)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto M
	}
	aJ = bN
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Z)
	bQ = 124
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bQ)
	dn = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = dr
	aK = f
	goto c
o:
	if base.I32_popcnt(i) != 1 {
		am = e
		an = i
		ao = d
		ap = q
		aq = r
		ar = s
		as = k
		at = l
		goto b
	}
	ac = base.I32_ctz(i) - 2
	if 4 <= uint32(ac) {
		am = e
		an = ac
		ao = d
		ap = q
		aq = r
		ar = s
		as = k
		at = l
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ac<<2)+uint32(_consts[78])))
	b3 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	C = b5
	D = b2
	E = b4 - 1
	F = q + 16
	G = b3
	goto p
q:
	m.StepsLeft = c - 1
	Fn7700(m, C, F, D, G, E)
	a = m.M
	c = m.StepsLeft
	aL = 1
	b7 = m.G1
	if b7 == aL {
		H = C
		I = D
		J = E
		K = q
		L = F
		N = G
		O = k
		P = l
		Q = aL
		goto a
	}
	goto r
s:
	m.G0 = b + 80
	m.StepsLeft = c
	return q
u:
	aM = 0
	ca = m.G1
	if ca == 2 {
		goto N
	}
	aN = aM
O:
	ch = m.G1
	if ch == 2 {
		goto P
	}
	aO = aM
Q:
	co = m.G1
	if co == 0 {
		goto R
	}
	al = aN
S:
	cq = m.G1
	aP = 0
	if base.B2i32(cq == aP)|base.B2i32(aO == aP) != 0 {
		goto T
	}
U:
	ct = m.G1
	if ct == 0 {
		goto V
	}
W:
	cE = m.G1
	if cE == 1 {
		H = ad
		I = ae
		J = af
		K = ag
		L = ah
		N = ai
		O = aj
		P = ak
		Q = 2
		goto a
	}
	goto v
N:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aN = cg
	goto O
X:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + aQ
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = al
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + aQ
	goto W
P:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aO = cn
	goto Q
R:
	cp = m.G0
	t = cp - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 4829
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16853101
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(t))) = 16900977
	al = t
	goto S
T:
	m.StepsLeft = c - 1
	cr = Fn8169(m, 18622928, 16974679, al)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto X
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aR = 0
	cH = m.G1
	if cH == 2 {
		goto Y
	}
	aS = aR
Z:
	cO = m.G1
	if cO == 2 {
		goto aa
	}
	aT = aR
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	au = aS
ad:
	cX = m.G1
	aU = 0
	if base.B2i32(cX == aU)|base.B2i32(aT == aU) != 0 {
		goto ae
	}
af:
	c0 = m.G1
	if c0 == 0 {
		goto ag
	}
ah:
	db = m.G1
	if db == 1 {
		H = am
		I = an
		J = ao
		K = ap
		L = aq
		N = ar
		O = as
		P = at
		Q = 3
		goto a
	}
	goto y
Y:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aS = cN
	goto Z
ai:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aV
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = au
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aV
	goto ah
aa:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aT = cU
	goto ab
ac:
	cW = m.G0
	u = cW - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 4846
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 16853101
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(u))) = 16946753
	au = u
	goto ad
ae:
	m.StepsLeft = c - 1
	cY = Fn8169(m, 18622928, 16974679, au)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Q, R, S, T, U, i, V, W, X, Y, j, k, B, C, Z int32
	var aa, ab, ac, ad, ae, af, l, ag, ah, r, c, s, ai, D, aj, ak int32
	var d, al, E, am, F, an, ao, ap, G, t, aq, g, e, ar, H, as int32
	var at, I, u, au, n, J, av, aw, K, ax, ay, f, v, o, h, az int32
	var aA, aB, p, aC, L, aD, aE, N, aF, aG, w, aH, aI, aJ, aK, O int32
	var P, aL, x, y, z, aM, aN, aO, aP, aQ, aR, q, aS, aT, aU int32
	var aV, aW, aX, aY int64
	A = 0
	Q = m.G1
	if Q == 2 {
		goto f
	}
	j = l0
	k = l1
	B = l2
	C = A
g:
	Z = m.G1
	if Z == 2 {
		goto h
	}
	l = A
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	c = B
	s = C
k:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(l == D) != 0 {
		goto l
	}
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	o = j
	h = k
o:
	az = m.G1
	if az == 0 {
		goto p
	}
	p = o
q:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
s:
	aE = m.G1
	if aE == 0 {
		goto t
	}
	N = p
u:
	aF = m.G1
	if aF == 0 {
		goto v
	}
	w = N
w:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
A:
	aK = m.G1
	if aK != 0 {
		goto B
	}
	O = 0
C:
	P = O
D:
	aL = m.G1
	if aL == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 16
	U = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	j = V
	k = W
	B = X
	C = Y
	goto g
b:
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = z
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 4
	aR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 16
	m.StepsLeft = b
	return 0
h:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	l = af
	goto i
j:
	ah = m.G0
	r = ah - 32
	m.G0 = r
	c = r
	s = r + 4
	goto k
l:
	m.StepsLeft = b - 1
	Fn7983(m, j, k, s)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		x = j
		y = k
		z = 0
		goto b
	}
	goto m
n:
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+20))
	am = *(*int32)(unsafe.Add(a, uint32(c)+24))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m.StepsLeft = b - 1
	ao = Fn7592(m, F, an+F)
	a = m.M
	b = m.StepsLeft
	if ao == 0 {
		v = -1
		goto c
	}
	if E == 0 {
		goto d
	}
	ap = m.G0
	G = 16
	t = ap - G
	m.G0 = t
	m.StepsLeft = b - 1
	aq = Fn7659(m, E, am, t+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + G
	if aq != 0 {
		goto d
	}
	v = -2
c:
	o = v + 2
	h = 6
	goto o
d:
	g = 0
	e = al + d - d
	if uint32(e-13) < 4294967285 {
		f = g
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	H = 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d+int32(uint32(e)>>(uint(H)%32))))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e+d-H))))
	I = ar | as<<8 | at<<16 | e<<24
	u = int32(uint32(I*1979160285)>>26) * 20
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	if au != I {
		f = g
		goto a
	}
	if uint32(e) < 4 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	if 8 <= uint32(e) {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if av != aw {
		f = g
		goto a
	}
	K = e - 4
	ax = *(*int32)(unsafe.Add(a, uint32(d+K)))
	ay = *(*int32)(unsafe.Add(a, uint32(K+n)))
	if ax != ay {
		f = g
		goto a
	}
e:
	f = base.B2i32(u+18026816 != 0)
a:
	v = f
	goto c
F:
	aV = *(*int64)(unsafe.Add(a, uint32(d)))
	aW = *(*int64)(unsafe.Add(a, uint32(n)))
	if aV != aW {
		f = g
		goto a
	}
	J = e - 8
	aX = *(*int64)(unsafe.Add(a, uint32(d+J)))
	aY = *(*int64)(unsafe.Add(a, uint32(J+n)))
	if aX == aY {
		goto e
	}
	f = g
	goto a
p:
	switch o {
	case 0:
	case 1:
		N = o
		goto u
	default:
		goto A
	case 3:
		P = h
		goto D
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	p = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16959663, c)
	a = m.M
	b = m.StepsLeft
	L = 1
	aD = m.G1
	if aD == L {
		x = p
		y = h
		z = L
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	w = aG
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, w, 16846971, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		x = w
		y = h
		z = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	O = h
	goto C
E:
	m.G0 = c + 32
	m.StepsLeft = b
	return P
}
func Fn8043(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var p, G, H, I, J, K, j, L, N, O, h, b, q, P, Q, R int32
	var S, T, U, V, r, W, X, s, c, Y, t, Z, aa, ab, ac, ad int32
	var u, ae, af, i, k, ag, ah, ai, aj, ak, al, am, an, v, ao, ap int32
	var w, aq, ar, as, at, au, av, aw, x, ax, ay, az, y, aA, l, aB int32
	var g, aC, z, aD, n, aE, aF, aG, aH, aI, aJ, o, aK, aL, aM int32
	var d, aN, aO, aP, aQ, A, f, B, C, D, E, F, aR, aS, aT int64
	p = 0
	G = m.G1
	if G == 2 {
		goto c
	}
	h = l0
	b = l1
	q = p
d:
	P = m.G1
	if P == 2 {
		goto e
	}
	r = p
f:
	W = m.G1
	if W == 0 {
		goto g
	}
	c = q
h:
	Y = m.G1
	t = 0
	if base.B2i32(Y == t)|base.B2i32(r == t) != 0 {
		goto i
	}
	l = h
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(H))) = J - 12
	K = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, uint32(j)+8))
	h = L
	b = N
	q = O
	goto d
l:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	m.StepsLeft = e
	return 0
e:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 4
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	r = V
	goto f
g:
	X = m.G0
	s = X + -64
	m.G0 = s
	c = s
	goto h
i:
	Z = m.G1
	if Z == 2 {
		goto m
	}
	i = h
	k = c
n:
	ag = m.G1
	ah = m.G1
	if ah == 2 {
		goto o
	}
	v = 0
p:
	if base.B2i32(ag == 0)|base.B2i32(v == 0) != 0 {
		goto q
	}
	w = i
r:
	aq = m.G1
	if aq == 0 {
		y = w & 65535
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	aA = m.G1
	if aA == 1 {
		goto l
	}
	l = y
	goto j
m:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 8
	ad = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	af = *(*int32)(unsafe.Add(a, uint32(u)+4))
	i = ae
	k = af
	goto n
s:
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(as))) = 0
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av + 4
	aw = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 8
	y = 0
	goto a
o:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	v = an
	goto p
q:
	m.StepsLeft = e - 1
	ao = m.Wasi_snapshot_preview1.Fd_filestat_get(m, i, k)
	a = m.M
	e = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		goto s
	}
	w = ao
	goto r
k:
	if l != 0 {
		goto t
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	aN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	A = *(*int64)(unsafe.Add(a, uint32(c)+56))
	f = 1000000000
	B = base.I64_div_u_s(A, f)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+48))
	D = base.I64_div_u_s(C, f)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+40))
	F = base.I64_div_u_s(E, f)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	aR = E - F*f
	*(*uint32)(unsafe.Add(a, uint32(b)+80)) = uint32(aR)
	aS = C - D*f
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(aS)
	aT = A - B*f
	*(*uint32)(unsafe.Add(a, uint32(b)+112)) = uint32(aT)
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = d
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	z = (aC - 2) & 255
	if 5 < uint32(z) {
		n = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aD
	n = g
b:
	m.G0 = c - -64
	m.StepsLeft = e
	return n
t:
	*(*int32)(unsafe.Add(a, _consts[36])) = l
	n = -1
	goto b
}
func Fn8051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, W, X, Y, Z, aa, e, ab, ac, ad, ae, d, r, s, E, af int32
	var ag, ah, ai, aj, ak, al, t, am, an, F, G, b, ao, j, k, ap int32
	var H, aq, ar, as, at, au, f, av, aw, ax, ay, l, u, v, w, az int32
	var aA, aB, aC, aD, aE, aF, aG, I, aH, aI, J, aJ, aK, aL, aM, aN int32
	var aO, aP, g, aQ, aR, aS, K, aT, h, aU, x, aV, y, aW, z, n int32
	var aX, aY, L, aZ, o, a0, a1, N, O, P, Q, A, B, a2, R, a3 int32
	var a4, S, C, a5, T, U, V, a6, a7, a8, a9, ba, bb, i, bc, bd int32
	var be int32
	var bf, p, bg, D int64
	q = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	p = l3
	E = q
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = q
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	G = q
	b = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	j = r
	k = s
l:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(t == H) != 0 {
		goto m
	}
	h = k
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	x = base.B2i32(h == 0)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = x
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	z = y
	n = h
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	o = d
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	P = o
	Q = n
x:
	A = P
	B = Q
a:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	R = A
z:
	a3 = m.G1
	if a3 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = a4
B:
	C = S
b:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = ab
	r = ac
	s = ad
	p = bf
	E = ae
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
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
	t = al
	goto h
i:
	an = m.G0
	F = an - 48
	m.G0 = F
	G = base.B2i32(0 <= p)
	b = F
	goto j
k:
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
		j = b + 40
		k = b + 36
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	C = -1
	goto b
m:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	l = d
	u = k
	v = j
	w = 1
	D = p
E:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto F
	}
	I = 0
G:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto H
	}
	J = l
I:
	aJ = m.G1
	if aJ == 0 {
		K = J & 65535
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = m.G1
	if aT == 1 {
		T = j
		U = k
		V = 0
		goto c
	}
	h = K
	goto n
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = av
	u = ay
	v = aw
	w = ax
	D = bg
	goto E
J:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	K = 0
	goto d
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto G
H:
	m.StepsLeft = c - 1
	aH = m.Wasi_snapshot_preview1.Fd_pread(m, l, v, w, D, u)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto J
	}
	J = aH
	goto I
o:
	x = j
	goto p
q:
	if x != 0 {
		R = d
		goto z
	}
	y = base.B2i32(h != 76)
	goto r
s:
	if y != 0 {
		A = d
		B = h
		goto a
	}
	z = b + 8
	n = 76
	goto t
u:
	m.StepsLeft = c - 1
	aY = Fn8060(m, d, z)
	a = m.M
	c = m.StepsLeft
	L = 1
	aZ = m.G1
	if aZ == L {
		T = z
		U = n
		V = L
		goto c
	}
	o = aY
	goto v
w:
	if o != 0 {
		A = o
		B = n
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	N = a1 & 2
	if N != 0 {
		goto K
	}
	O = 8
L:
	P = N
	Q = O
	goto x
K:
	O = 70
	goto L
y:
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	C = -1
	goto b
A:
	S = R
	goto B
C:
	m.G0 = b + 48
	m.StepsLeft = c
	return C
}
func Fn8052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, W, X, Y, Z, aa, e, ab, ac, ad, ae, d, r, s, E, af int32
	var ag, ah, ai, aj, ak, al, t, am, an, F, G, b, ao, j, k, ap int32
	var H, aq, ar, as, at, au, f, av, aw, ax, ay, l, u, v, w, az int32
	var aA, aB, aC, aD, aE, aF, aG, I, aH, aI, J, aJ, aK, aL, aM, aN int32
	var aO, aP, g, aQ, aR, aS, K, aT, h, aU, x, aV, y, aW, z, n int32
	var aX, aY, L, aZ, o, a0, a1, N, O, P, Q, A, B, a2, R, a3 int32
	var a4, S, C, a5, T, U, V, a6, a7, a8, a9, ba, bb, i, bc, bd int32
	var be int32
	var bf, p, bg, D int64
	q = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	d = l0
	r = l1
	s = l2
	p = l3
	E = q
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = q
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	G = q
	b = E
j:
	ao = m.G1
	if ao == 0 {
		goto k
	}
	j = r
	k = s
l:
	ap = m.G1
	H = 0
	if base.B2i32(ap == H)|base.B2i32(t == H) != 0 {
		goto m
	}
	h = k
n:
	aU = m.G1
	if aU != 0 {
		goto o
	}
	x = base.B2i32(h == 0)
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	y = x
r:
	aW = m.G1
	if aW == 0 {
		goto s
	}
	z = y
	n = h
t:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(t == 1) != 0 {
		goto u
	}
	o = d
v:
	a0 = m.G1
	if a0 == 0 {
		goto w
	}
	P = o
	Q = n
x:
	A = P
	B = Q
a:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	R = A
z:
	a3 = m.G1
	if a3 != 0 {
		goto A
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = a4
B:
	C = S
b:
	a5 = m.G1
	if a5 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 24
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d = ab
	r = ac
	s = ad
	p = bf
	E = ae
	goto f
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = V
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = b
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 24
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
	t = al
	goto h
i:
	an = m.G0
	F = an - 48
	m.G0 = F
	G = base.B2i32(0 <= p)
	b = F
	goto j
k:
	if G != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
		j = b + 40
		k = b + 36
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 28
	C = -1
	goto b
m:
	aq = m.G1
	if aq == 2 {
		goto D
	}
	l = d
	u = k
	v = j
	w = 1
	D = p
E:
	az = m.G1
	aA = m.G1
	if aA == 2 {
		goto F
	}
	I = 0
G:
	if base.B2i32(az == 0)|base.B2i32(I == 0) != 0 {
		goto H
	}
	J = l
I:
	aJ = m.G1
	if aJ == 0 {
		K = J & 65535
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aT = m.G1
	if aT == 1 {
		T = j
		U = k
		V = 0
		goto c
	}
	h = K
	goto n
D:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int64)(unsafe.Add(a, uint32(f)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+20))
	l = av
	u = ay
	v = aw
	w = ax
	D = bg
	goto E
J:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 24
	K = 0
	goto d
F:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	I = aG
	goto G
H:
	m.StepsLeft = c - 1
	aH = m.Wasi_snapshot_preview1.Fd_pwrite(m, l, v, w, D, u)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		goto J
	}
	J = aH
	goto I
o:
	x = j
	goto p
q:
	if x != 0 {
		R = d
		goto z
	}
	y = base.B2i32(h != 76)
	goto r
s:
	if y != 0 {
		A = d
		B = h
		goto a
	}
	z = b + 8
	n = 76
	goto t
u:
	m.StepsLeft = c - 1
	aY = Fn8060(m, d, z)
	a = m.M
	c = m.StepsLeft
	L = 1
	aZ = m.G1
	if aZ == L {
		T = z
		U = n
		V = L
		goto c
	}
	o = aY
	goto v
w:
	if o != 0 {
		A = o
		B = n
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	N = a1 & 64
	if N != 0 {
		goto K
	}
	O = 8
L:
	P = N
	Q = O
	goto x
K:
	O = 70
	goto L
y:
	*(*int32)(unsafe.Add(a, _consts[36])) = B
	C = -1
	goto b
A:
	S = R
	goto B
C:
	m.G0 = b + 48
	m.StepsLeft = c
	return C
}
func Fn8078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c9, da, db, dc, dd, l, de, df, dg, dh, di, dj, dk, j, am int32
	var B, L, an, bd, be, dl, dm, dn, do, dp, dq, dr, bf, ds, dt, bg int32
	var bh, bi, ao, r, du, bj, dv, bk, ap, c, bl, g, dw, N, dx, O int32
	var dy, bm, P, dz, aq, s, bn, bo, bp, bq, ar, br, bs, bt, as, bu int32
	var bv, dA, C, D, dB, Q, dC, R, dD, bw, S, dE, at, t, bx, by int32
	var bz, bA, au, bB, bC, bD, av, bE, bF, dF, E, bG, bH, bI, bJ, aw int32
	var dG, ax, dH, d, e, dI, bK, bL, bM, ay, bN, bO, bP, az, bQ, aA int32
	var bR, aB, bS, bT, n, u, T, bU, bV, bW, aC, bX, bY, aD, U, bZ int32
	var aE, V, W, aF, b0, b1, b2, b3, dJ, k, dK, b4, b5, b6, aG, b7 int32
	var b8, b9, aH, ca, aI, cb, aJ, cc, cd, o, v, X, ce, cf, cg, aK int32
	var ch, ci, aL, Y, cj, aM, Z, aa, aN, ck, cl, cm, cn, aO, ab, aP int32
	var dL, co, cp, dM, dN, dO, dP, dQ, aQ, dR, dS, dT, aR, aS, aT, dU int32
	var aU, dV, dW, dX, dY, dZ, d0, d1, d2, cq, d3, d4, cr, w, d5, cs int32
	var d6, aV, F, G, ct, ac, x, cu, d7, ad, d8, cv, cw, d9, cx, cy int32
	var ea, y, H, cz, cA, aW, cB, cC, eb, ec, ed, ee, ef, eg, aX, eh int32
	var ei, ej, aY, ek, ae, el, aZ, em, cD, en, eo, h, ep, af, eq, ag int32
	var er, cE, ah, es, a0, z, cF, cG, cH, cI, a1, cJ, cK, cL, a2, cM int32
	var cN, et, I, cO, a3, eu, ev, a4, ew, f, i, ex, cP, cQ, cR, a5 int32
	var cS, cT, cU, a6, cV, a7, cW, a8, cX, cY, p, A, ai, cZ, c0, c1 int32
	var a9, c2, c3, ba, aj, c4, bb, ak, al, bc, c5, c6, c7, c8, J, ey int32
	var ez, eA, eB, eC, eD, eE, q, eF, eG, eH int32
	K = 0
	c9 = m.G1
	if c9 == 2 {
		goto x
	}
	j = l0
	am = l1
	B = l2
	L = l3
	an = l4
	bd = K
	be = K
y:
	dl = m.G1
	if dl == 2 {
		goto z
	}
	bf = K
A:
	ds = m.G1
	if ds == 0 {
		goto B
	}
	bi = K
	ao = bd
	r = be
C:
	du = m.G1
	if du == 0 {
		goto D
	}
	ab = j
	aP = ao
E:
	dL = m.G1
	co = 0
	if base.B2i32(dL == co)|base.B2i32(bf == co) != 0 {
		goto F
	}
	ae = ab
G:
	el = m.G1
	if el == 0 {
		goto H
	}
	aZ = ae
q:
	em = m.G1
	if em == 0 {
		goto I
	}
	cD = aZ
J:
	en = m.G1
	if en == 0 {
		goto K
	}
L:
	J = cD
d:
	ey = m.G1
	if ey == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 28
	dd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	df = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	di = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(l)+24))
	j = de
	am = df
	B = dg
	L = dh
	an = di
	bd = dj
	be = dk
	goto y
N:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = r
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 28
	m.StepsLeft = b
	return 0
z:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	bf = dr
	goto A
B:
	dt = m.G0
	bg = dt - 16
	m.G0 = bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bi = bh
	ao = bh - 46
	r = bg
	goto C
D:
	switch ao {
	case 0:
		goto O
	case 1:
		aO = j
		goto n
	default:
	}
	if bi != 0 {
		c = j
		goto r
	}
s:
	ap = *(*int32)(unsafe.Add(a, _consts[82]))
	if ap != 0 {
		aO = ap
		goto n
	}
	aZ = ap
	goto q
n:
	ab = aO
	aP = r + 12
	goto E
r:
	bl = *(*int32)(unsafe.Add(a, _consts[83]))
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	if g&3 == 0 {
		s = g
		goto e
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dw == 0 {
		goto P
	}
	N = g + 1
	if N&3 == 0 {
		s = N
		goto e
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if dx == 0 {
		C = N
		goto f
	}
	O = g + 2
	if O&3 == 0 {
		s = O
		goto e
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dy == 0 {
		C = O
		goto f
	}
	bm = 3
	P = g + bm
	if P&bm == 0 {
		s = P
		goto e
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dz == 0 {
		C = P
		goto f
	}
	aq = g + 4
	if aq&3 != 0 {
		C = aq
		goto f
	}
	s = aq
e:
	bn = s - 5
	bo = s - 4
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = 4
	bq = bn + bp
	ar = bo + bp
	br = *(*int32)(unsafe.Add(a, uint32(ar)))
	bs = -2139062144
	if (16843008-br|br)&bs == bs {
		bn = bq
		bo = ar
		goto Q
	}
	bt = bq
	as = ar
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = 1
	bv = bt + bu
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if dA != 0 {
		bt = bv
		as = as + bu
		goto R
	}
	C = bv
f:
	D = C - g
S:
	if c&3 == 0 {
		t = c
		goto g
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dB == 0 {
		goto T
	}
	Q = c + 1
	if Q&3 == 0 {
		t = Q
		goto g
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dC == 0 {
		E = Q
		goto h
	}
	R = c + 2
	if R&3 == 0 {
		t = R
		goto g
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dD == 0 {
		E = R
		goto h
	}
	bw = 3
	S = c + bw
	if S&bw == 0 {
		t = S
		goto g
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dE == 0 {
		E = S
		goto h
	}
	at = c + 4
	if at&3 != 0 {
		E = at
		goto h
	}
	t = at
g:
	bx = t - 5
	by = t - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 4
	bA = bx + bz
	au = by + bz
	bB = *(*int32)(unsafe.Add(a, uint32(au)))
	bC = -2139062144
	if (16843008-bB|bB)&bC == bC {
		bx = bA
		by = au
		goto U
	}
	bD = bA
	av = au
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	bF = bD + bE
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if dF != 0 {
		bD = bF
		av = av + bE
		goto V
	}
	E = bF
h:
	bG = E - c
W:
	bH = 1
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(D+g-bH))))
	bJ = base.B2i32(bI != 47)
	aw = D + bG + bJ + bH
	dG = *(*int32)(unsafe.Add(a, _consts[84]))
	if uint32(dG) < uint32(aw) {
		goto X
	}
	d = bl
	e = g
Y:
	if (e^d)&3 != 0 {
		goto Z
	}
	if e&3 == 0 {
		n = e
		u = d
		goto i
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(bK)
	if bK == 0 {
		goto a
	}
	bL = 1
	bM = d + bL
	ay = e + bL
	if ay&3 == 0 {
		goto aa
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(bN)
	if bN == 0 {
		goto a
	}
	bO = 2
	bP = d + bO
	az = e + bO
	if az&3 == 0 {
		goto ab
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(bQ)
	if bQ == 0 {
		goto a
	}
	aA = 3
	bR = d + aA
	aB = e + aA
	if aB&aA == 0 {
		goto ac
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(bS)
	if bS == 0 {
		goto a
	}
	bT = 4
	n = e + bT
	u = d + bT
i:
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	bU = -2139062144
	if (16843008-T|T)&bU != bU {
		aE = n
		V = T
		W = u
		goto t
	}
	bV = n
	bW = T
	aC = u
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bW
	bX = 4
	bY = aC + bX
	aD = bV + bX
	U = *(*int32)(unsafe.Add(a, uint32(aD)))
	bZ = -2139062144
	if (16843008-U|U)&bZ == bZ {
		bV = aD
		bW = U
		aC = bY
		goto ad
	}
	aE = aD
	V = U
	W = bY
t:
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(V)
	if V&255 == 0 {
		goto a
	}
	aF = aE + 1
	b0 = W
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = 1
	b2 = b0 + b1
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	*(*uint8)(unsafe.Add(a, uint32(b2))) = uint8(b3)
	if b3 != 0 {
		aF = aF + b1
		b0 = b2
		goto ae
	}
a:
	if bI != 47 {
		goto af
	}
ag:
	k = bJ + (D + d)
	if (c^k)&3 != 0 {
		goto ah
	}
	if c&3 == 0 {
		o = c
		v = k
		goto j
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(b4)
	if b4 == 0 {
		goto b
	}
	b5 = 1
	b6 = k + b5
	aG = c + b5
	if aG&3 == 0 {
		goto ai
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(b7)
	if b7 == 0 {
		goto b
	}
	b8 = 2
	b9 = k + b8
	aH = c + b8
	if aH&3 == 0 {
		goto aj
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(ca)
	if ca == 0 {
		goto b
	}
	aI = 3
	cb = k + aI
	aJ = c + aI
	if aJ&aI == 0 {
		goto ak
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	*(*uint8)(unsafe.Add(a, uint32(cb))) = uint8(cc)
	if cc == 0 {
		goto b
	}
	cd = 4
	o = c + cd
	v = k + cd
j:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = -2139062144
	if (16843008-X|X)&ce != ce {
		aM = o
		Z = X
		aa = v
		goto u
	}
	cf = o
	cg = X
	aK = v
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cg
	ch = 4
	ci = aK + ch
	aL = cf + ch
	Y = *(*int32)(unsafe.Add(a, uint32(aL)))
	cj = -2139062144
	if (16843008-Y|Y)&cj == cj {
		cf = aL
		cg = Y
		aK = ci
		goto al
	}
	aM = aL
	Z = Y
	aa = ci
u:
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(Z)
	if Z&255 == 0 {
		goto b
	}
	aN = aM + 1
	ck = aa
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = 1
	cm = ck + cl
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*uint8)(unsafe.Add(a, uint32(cm))) = uint8(cn)
	if cn != 0 {
		aN = aN + cl
		ck = cm
		goto am
	}
b:
	aO = d
	goto n
O:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if bj == 0 {
		goto s
	}
	if bj != 47 {
		goto an
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if dv == 0 {
		goto s
	}
	bk = 2
ao:
	c = bk + j
	goto r
an:
	bk = 0
	goto ao
P:
	D = 0
	goto S
T:
	bG = 0
	goto W
X:
	m.StepsLeft = b - 1
	ax = Fn8212(m, bl, aw)
	a = m.M
	b = m.StepsLeft
	if ax == 0 {
		aZ = c
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[84])) = aw
	*(*int32)(unsafe.Add(a, _consts[83])) = ax
	dH = *(*int32)(unsafe.Add(a, _consts[82]))
	d = ax
	e = dH
	goto Y
Z:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aE = e
	V = dI
	W = d
	goto t
aa:
	n = ay
	u = bM
	goto i
ab:
	n = az
	u = bP
	goto i
ac:
	n = aB
	u = bR
	goto i
af:
	dJ = 47
	*(*uint16)(unsafe.Add(a, uint32(D+d))) = uint16(dJ)
	goto ag
ah:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = c
	Z = dK
	aa = k
	goto u
ai:
	o = aG
	v = b6
	goto j
aj:
	o = aH
	v = b9
	goto j
ak:
	o = aJ
	v = cb
	goto j
F:
	cp = 0
	dM = m.G1
	if dM == 2 {
		goto ap
	}
	aR = ab
	aS = am
	aT = aP
aq:
	dU = m.G1
	if dU != 0 {
		goto ar
	}
	aU = aR - 1
as:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto at
	}
	cq = cp
au:
	if base.B2i32(dV == 0)|base.B2i32(cq == 0) != 0 {
		goto av
	}
aw:
	d4 = m.G1
	if d4 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ek = m.G1
	if ek == 1 {
		goto N
	}
	ae = aY
	goto G
ap:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 12
	dQ = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aR = dR
	aS = dS
	aT = dT
	goto aq
ay:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aU
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = aT
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	aY = 0
	goto o
ar:
	aU = aR
	goto as
at:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	cq = d2
	goto au
av:
	m.StepsLeft = b - 1
	Fn8094(m)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto ay
	}
	goto aw
ax:
	cr = aU
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = cr + 1
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if d5 == 47 {
		cr = w
		goto az
	}
	cs = *(*int32)(unsafe.Add(a, _consts[85]))
	if cs != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, _consts[36])) = 44
	aY = -1
	goto o
aC:
	cA = w + H - 1
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = cA + 1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if cB == 47 {
		cA = aW
		goto aD
	}
	if cB != 0 {
		goto aE
	}
	cC = 16928794
aF:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cC
	aY = y
	goto o
aA:
	d6 = *(*int32)(unsafe.Add(a, _consts[86]))
	aV = cs
	F = -1
	G = cp
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = d6 + aV<<3
	ac = *(*int32)(unsafe.Add(a, uint32(ct-8)))
	m.StepsLeft = b - 1
	x = Fn8202(m, ac)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(F != -1)&base.B2i32(uint32(x) <= uint32(G)) != 0 {
		y = F
		H = G
		goto p
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if base.B2i32(x == 0)&base.B2i32(cu != 47) != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	d7 = Fn8008(m, w, ac, x)
	a = m.M
	b = m.StepsLeft
	if d7 != 0 {
		y = F
		H = G
		goto p
	}
	if x != 0 {
		goto aH
	}
	cx = cu
aI:
	cy = cx & 255
	if cy == 47 {
		goto v
	}
	if cy != 0 {
		y = F
		H = G
		goto p
	}
v:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ac
	ea = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	y = ea
	H = x
p:
	cz = aV - 1
	if cz != 0 {
		aV = cz
		F = y
		G = H
		goto aG
	}
	if y != -1 {
		goto aC
	}
	goto aB
aH:
	ad = x
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(ac-1)))))
	if d8 != 47 {
		cw = ad
		goto aK
	}
	cv = ad - 1
	if cv != 0 {
		ad = cv
		goto aJ
	}
	cw = 0
aK:
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(w+cw))))
	cx = d9
	goto aI
aE:
	cC = aW
	goto aF
H:
	if ae != -1 {
		cD = ae
		goto J
	}
	J = -1
	goto d
I:
	*(*int32)(unsafe.Add(a, _consts[36])) = 48
	J = -1
	goto d
K:
	eo = *(*int32)(unsafe.Add(a, uint32(L)))
	h = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if h&3 == 0 {
		z = h
		goto k
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ep == 0 {
		goto aL
	}
	af = h + 1
	if af&3 == 0 {
		z = af
		goto k
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if eq == 0 {
		I = af
		goto l
	}
	ag = h + 2
	if ag&3 == 0 {
		z = ag
		goto k
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if er == 0 {
		I = ag
		goto l
	}
	cE = 3
	ah = h + cE
	if ah&cE == 0 {
		z = ah
		goto k
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if es == 0 {
		I = ah
		goto l
	}
	a0 = h + 4
	if a0&3 != 0 {
		I = a0
		goto l
	}
	z = a0
k:
	cF = z - 5
	cG = z - 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = 4
	cI = cF + cH
	a1 = cG + cH
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)))
	cK = -2139062144
	if (16843008-cJ|cJ)&cK == cK {
		cF = cI
		cG = a1
		goto aM
	}
	cL = cI
	a2 = a1
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = 1
	cN = cL + cM
	et = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if et != 0 {
		cL = cN
		a2 = a2 + cM
		goto aN
	}
	I = cN
l:
	cO = I - h
aO:
	a3 = cO + 1
	if uint32(a3) <= uint32(eo) {
		goto aP
	}
	if an == 0 {
		goto aQ
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	a4 = Fn8212(m, ev, a3)
	a = m.M
	b = m.StepsLeft
	if a4 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	ew = *(*int32)(unsafe.Add(a, uint32(r)+12))
	f = ew
	i = a4
aS:
	if (f^i)&3 != 0 {
		goto aT
	}
	if f&3 == 0 {
		p = f
		A = i
		goto m
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cP)
	if cP == 0 {
		goto c
	}
	cQ = 1
	cR = i + cQ
	a5 = f + cQ
	if a5&3 == 0 {
		goto aU
	}
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(cR))) = uint8(cS)
	if cS == 0 {
		goto c
	}
	cT = 2
	cU = i + cT
	a6 = f + cT
	if a6&3 == 0 {
		goto aV
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	*(*uint8)(unsafe.Add(a, uint32(cU))) = uint8(cV)
	if cV == 0 {
		goto c
	}
	a7 = 3
	cW = i + a7
	a8 = f + a7
	if a8&a7 == 0 {
		goto aW
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(cX)
	if cX == 0 {
		goto c
	}
	cY = 4
	p = f + cY
	A = i + cY
m:
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	cZ = -2139062144
	if (16843008-ai|ai)&cZ != cZ {
		bb = p
		ak = ai
		al = A
		goto w
	}
	c0 = p
	c1 = ai
	a9 = A
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c1
	c2 = 4
	c3 = a9 + c2
	ba = c0 + c2
	aj = *(*int32)(unsafe.Add(a, uint32(ba)))
	c4 = -2139062144
	if (16843008-aj|aj)&c4 == c4 {
		c0 = ba
		c1 = aj
		a9 = c3
		goto aX
	}
	bb = ba
	ak = aj
	al = c3
w:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ak)
	if ak&255 == 0 {
		goto c
	}
	bc = bb + 1
	c5 = al
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = 1
	c7 = c5 + c6
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	if c8 != 0 {
		bc = bc + c6
		c5 = c7
		goto aY
	}
c:
	goto L
aL:
	cO = 0
	goto aO
aP:
	eu = *(*int32)(unsafe.Add(a, uint32(B)))
	f = h
	i = eu
	goto aS
aQ:
	*(*int32)(unsafe.Add(a, _consts[36])) = 68
	J = -1
	goto d
aR:
	*(*int32)(unsafe.Add(a, _consts[36])) = 48
	J = -1
	goto d
aT:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bb = f
	ak = ex
	al = i
	goto w
aU:
	p = a5
	A = cR
	goto m
aV:
	p = a6
	A = cU
	goto m
aW:
	p = a8
	A = cW
	goto m
M:
	m.G0 = r + 16
	m.StepsLeft = b
	return J
}
func Fn8107(m *base.Module, l0 int32) int64 {
	j := m.StepsLeft
	a := m.M
	var y, e, b, a1, k, X, f, l, z, Y, n, Z, A, B, C, aa int32
	var ab, ac, D, ad, c, a2, ae, h, i, E, F, af, ag, ah, G, ai int32
	var aj, H, I, J, K, a3, ak, al, a4, o, p, am, q, a5, an, ao int32
	var a6, ap, d, aq, ar, r, as, a7, s, L, at, a8, t, N, au, a9 int32
	var u, av, g, aw, O, ax, ay, az, P, aA, v, aB, ba, Q, aC, aD int32
	var aE, aF, aG, w, bb, aH, aI, bc, aJ, R int32
	var aK, x, S, aL, aM, T, aN, bd, be, bf, aO, aP, aQ, bg, aR, aS int64
	var aT, aU, U, aV, V, aW, aX, W, aY, aZ, bh, bi, bj, bk, bl, bm int64
	var a0 int64
	y = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	a1 = m.G0
	k = a1 - 16
	m.G0 = k
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l0)+20)))
	X = 12
	f = k + X
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(X) <= uint32(l) {
		goto f
	}
	A = l
	x = aK
g:
	if uint64(x-2) <= 136 {
		goto h
	}
	S = x - 100
	aL = 400
	aM = base.I64_div_s(S, aL)
	T = S - aM*aL
	ad = base.I32_wrap_i64(T)
	if T < 0 {
		goto i
	}
	c = ad
j:
	if c != 0 {
		goto k
	}
	E = y
	F = 1
l:
	if f != 0 {
		G = F
		ai = E
		aj = y
		goto a
	}
	H = F
	I = E
	J = y
b:
	aN = S*31536000 + base.I64_extend_i32_s(J+(I*24+(base.I32_wrap_i64(T>>63)+base.I32_wrap_i64(aM))*97)-H)*86400 + 946771200
m:
	K = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[87])))
	a3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a3 != 0 {
		goto n
	}
	ak = K
o:
	if 1 < A {
		goto p
	}
	al = K
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bd = int64(*(*int32)(unsafe.Add(a, uint32(l0)+8)))
	be = int64(*(*int32)(unsafe.Add(a, uint32(l0)+4)))
	bf = int64(*(*int32)(unsafe.Add(a, uint32(l0))))
	m.G0 = k + 16
	o = e + -16
	p = e + -12
	am = e + -52
	q = e + -8
	if o != 0 {
		goto r
	}
s:
	if p != 0 {
		goto t
	}
u:
	if am != 0 {
		goto v
	}
w:
	if q != 0 {
		goto x
	}
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ao != a6 {
		goto z
	}
	aO = 0
A:
	if 0 <= ao {
		goto B
	}
	aP = 0
C:
	aQ = bf + (aN + base.I64_extend_i32_s(al) + base.I64_extend_i32_s(a4-1)*86400 + bd*3600 + be*60) - (aP + base.I64_extend_i32_s(an))
	ap = e + -52
	if o != 0 {
		goto D
	}
E:
	if p != 0 {
		goto F
	}
G:
	if ap != 0 {
		goto H
	}
I:
	if q != 0 {
		goto J
	}
K:
	bg = int64(*(*int32)(unsafe.Add(a, uint32(b)+52)))
	aR = aQ + bg
	d = e + -48
	aq = -1
	if uint64(aR-67908586878892801) < 18310926899920143615 {
		R = aq
		goto c
	}
	aS = aR - 951868800
	aT = 86400
	aU = base.I64_div_s(aS, aT)
	U = aS - aU*aT
	aV = 63
	V = U>>(uint(aV)%64) + aU
	aW = 146097
	aX = base.I64_div_s(V, aW)
	W = V - aX*aW
	ar = base.I32_wrap_i64(W)
	if W < 0 {
		goto L
	}
	r = ar
M:
	as = 36524
	a7 = base.I32_div_u_s(r, as)
	if uint32(r-146096) < uint32(as) {
		goto N
	}
	s = a7
O:
	L = s*-36524 + r
	at = 1461
	a8 = base.I32_div_s(L, at)
	if uint32(L-36525) < uint32(at) {
		goto P
	}
	t = a8
Q:
	N = t*-1461 + L
	au = 365
	a9 = base.I32_div_s(N, au)
	if uint32(N-1460) < uint32(au) {
		goto R
	}
	u = a9
S:
	av = 31
	aY = base.I64_rem_s(V+3, int64(7))
	g = u*-365 + N
	aw = 0
	if av <= g {
		goto T
	}
	v = aw
	aB = g
U:
	ba = base.B2i32(9 < uint32(v))
	aZ = (W>>(uint(aV)%64)+aX)*400 + base.I64_extend_i32_s(t<<2+s*100+u) + base.I64_extend_i32_u(ba)
	if uint64(aZ-2147483548) < 18446744069414584320 {
		R = aq
		goto c
	}
	Q = 0
	aC = 306
	if g < aC {
		goto V
	}
	aD = g - aC
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aD
	aE = base.I32_wrap_i64(aY)
	if aY < 0 {
		goto X
	}
	aF = aE
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aB + 1
	aG = base.I32_wrap_i64(U)
	if U < 0 {
		goto Z
	}
	w = aG
aa:
	bb = base.I32_div_u_s(w, int32(3600))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = base.I32_wrap_i64(aZ) + 100
	aH = 60
	aI = base.I32_div_u_s(w, aH)
	bc = base.I32_rem_u_s(aI, aH)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bc
	if 9 < uint32(v) {
		goto ab
	}
	aJ = 2
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ + v
	*(*int32)(unsafe.Add(a, uint32(d))) = w - aI*60
	R = 0
c:
	if 0 <= R {
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[36])) = 61
	a0 = -1
ae:
	m.G0 = b - -64
	m.StepsLeft = j
	return a0
f:
	z = 12
	Y = base.I32_div_s(l, z)
	n = l - Y*z
	if n < 0 {
		goto af
	}
	Z = n
ag:
	A = Z
	x = base.I64_extend_i32_s(Y+n>>31) + aK
	goto g
af:
	Z = n + z
	goto ag
h:
	B = base.I32_wrap_i64(x)
	C = (B - 68) >> 2
	if B&3 == 0 {
		goto ah
	}
	if f == 0 {
		D = C
		goto d
	}
	ab = C
	ac = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	D = ab
d:
	aN = base.I64_extend_i32_s(B*31536000 + D*86400 + 2087447296)
	goto m
ah:
	aa = C - 1
	if f == 0 {
		D = aa
		goto d
	}
	ab = aa
	ac = 1
	goto ai
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = G
	I = ai
	J = aj
	goto b
aj:
	af = int32(uint32(i) >> 2)
	ag = 0
	ah = base.B2i32(i&3 == ag)
	if f == ag {
		H = ah
		I = h
		J = af
		goto b
	}
	G = ah
	ai = h
	aj = af
	goto a
i:
	c = ad + 400
	goto j
k:
	if 200 <= c {
		goto ak
	}
	a2 = base.B2i32(99 < c)
	if 99 < c {
		goto al
	}
	ae = c
am:
	h = a2
	i = ae
e:
	if i != 0 {
		goto aj
	}
	E = h
	F = 0
	goto l
ak:
	if !(300 <= uint32(c)) {
		h = 2
		i = c - 200
		goto e
	}
	h = 3
	i = c - 300
	goto e
al:
	ae = c - 100
	goto am
n:
	ak = K + 86400
	goto o
p:
	al = ak
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(am))) = 0
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(q))) = 18589574
	goto y
z:
	aO = base.I64_extend_i32_s(a5 - an)
	goto A
B:
	aP = aO
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(ap))) = 0
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(q))) = 18589574
	goto K
L:
	r = ar + 146097
	goto M
N:
	s = 3
	goto O
P:
	t = 24
	goto Q
R:
	u = 3
	goto S
T:
	O = aw
	ax = g
	ay = av
an:
	j--
	if j < 0 {
		j = base.StepsOut(m, j)
	}
	az = O + 1
	P = ax - ay
	aA = int32(*(*int8)(unsafe.Add(a, uint32(O)+uint32(_consts[88]))))
	if aA <= P {
		O = az
		ax = P
		ay = aA
		goto an
	}
	v = az
	aB = P
	goto U
V:
	aD = g + base.B2i32(u == Q)&(base.B2i32(s == Q)|base.B2i32(t != Q)) + 59
	goto W
X:
	aF = aE + 7
	goto Y
Z:
	w = aG + 86400
	goto aa
ab:
	aJ = -10
	goto ac
ad:
	bh = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = bh
	bi = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bi
	bj = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bm
	a0 = aQ
	goto ae
}
func Fn8133(m *base.Module, l0 int32, l1 float64) float64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b := m.M
	var g, d, a, D, E, o, p, ae, af, ag, F, G, H, ah, ai, h float64
	var r, aj, ak, al, am, an, s, I, t, J, i, K, L, N, O, P float64
	var e, q, ao, ap, aq, Q, R, S, ar, as, j, u, at, au, av, aw float64
	var ax, v, T, w, U, k, V, W, X, Y, Z, f float64
	var x, y, ay, z, A, B, az, C int64
	var l, aa, ab, n, ac, ad int32
	g = base.F64_abs(l1)
	if uint32(l0) <= 1072955391 {
		goto e
	}
	a = base.F64_div(float64(1), base.F64_mul(l1, l1))
	if uint32(l0) <= 1074191212 {
		goto f
	}
	D = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-483.5191916086514)), float64(-1025.0951316110772))), float64(-637.5664433683896))), float64(-160.63638485582192))), float64(-17.757954917754752))), float64(-0.799283237680523))), float64(-0.0098649429247001))
	E = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-22.44095244658582)), float64(474.52854120695537))), float64(2553.0504064331644))), float64(3199.8582195085955))), float64(1536.729586084437))), float64(325.7925129965739))), float64(30.33806074348246))
g:
	o = base.F64_reinterpret_i64(base.I64_reinterpret_f64(g) & 9223372032559808512)
	p = base.F64_add(base.F64_mul(base.F64_sub(o, g), base.F64_add(g, o)), base.F64_div(D, base.F64_add(base.F64_mul(a, E), float64(1))))
	x = base.I64_reinterpret_f64(p)
	l = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if uint32(l-969) < 63 {
		goto h
	}
	if uint32(l) < 969 {
		goto i
	}
	if uint32(l) < 1033 {
		aa = 0
		goto c
	}
	if x == -4503599627370496 {
		goto j
	}
	if l == 2047 {
		goto k
	}
	if x < 0 {
		goto l
	}
	m.StepsLeft = c - 1
	af = Fn8136(m, 0)
	b = m.M
	c = m.StepsLeft
	e = af
a:
	q = base.F64_sub(float64(-0.5625), base.F64_mul(o, o))
	A = base.I64_reinterpret_f64(q)
	n = base.I32_wrap_i64(int64(uint64(A)>>52)) & 2047
	if uint32(n-969) < 63 {
		goto m
	}
	if uint32(n) < 969 {
		goto n
	}
	if uint32(n) < 1033 {
		ac = 0
		goto d
	}
	if A == -4503599627370496 {
		goto o
	}
	if n == 2047 {
		goto p
	}
	if A < 0 {
		goto q
	}
	m.StepsLeft = c - 1
	ap = Fn8136(m, 0)
	b = m.M
	c = m.StepsLeft
	f = ap
b:
	m.StepsLeft = c
	return base.F64_div(base.F64_mul(e, f), g)
e:
	d = base.F64_add(g, float64(-1))
	m.StepsLeft = c
	return base.F64_sub(float64(0.15493708848953247), base.F64_div(base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.002166375594868791)), float64(0.035478304325618236))), float64(-0.11089469428239668))), float64(0.31834661990116175))), float64(-0.3722078760357013))), float64(0.41485611868374833))), float64(-0.0023621185607526594)), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.011984499846799107)), float64(0.01363708391202905))), float64(0.12617121980876164))), float64(0.07182865441419627))), float64(0.540397917702171))), float64(0.10642088040084423))), float64(1))))
f:
	D = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-9.814329344169145)), float64(-81.2874355063066))), float64(-184.60509290671104))), float64(-162.39666946257347))), float64(-62.375332450326006))), float64(-10.558626225323291))), float64(-0.6938585727071818))), float64(-0.009864944034847148))
	E = base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-0.0604244152148581)), float64(6.570249770319282))), float64(108.63500554177944))), float64(429.00814002756783))), float64(645.3872717332679))), float64(434.56587747522923))), float64(137.65775414351904))), float64(19.651271667439257))
	goto g
c:
	ag = *(*float64)(unsafe.Add(b, _consts[89]))
	F = *(*float64)(unsafe.Add(b, _consts[90]))
	G = base.F64_add(base.F64_mul(p, ag), F)
	H = base.F64_sub(G, F)
	ah = *(*float64)(unsafe.Add(b, _consts[91]))
	ai = *(*float64)(unsafe.Add(b, _consts[92]))
	h = base.F64_add(base.F64_mul(H, ah), base.F64_add(base.F64_mul(H, ai), p))
	r = base.F64_mul(h, h)
	aj = *(*float64)(unsafe.Add(b, _consts[93]))
	ak = *(*float64)(unsafe.Add(b, _consts[94]))
	al = *(*float64)(unsafe.Add(b, _consts[95]))
	am = *(*float64)(unsafe.Add(b, _consts[96]))
	y = base.I64_reinterpret_f64(G)
	ab = base.I32_wrap_i64(y) << 4 & 2032
	an = *(*float64)(unsafe.Add(b, uint32(ab)+uint32(_consts[97])))
	s = base.F64_add(base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(h, aj), ak)), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(h, al), am)), base.F64_add(an, h)))
	ay = *(*int64)(unsafe.Add(b, uint32(ab)+uint32(_consts[98])))
	z = ay + y<<45
	if aa == 0 {
		goto r
	}
	P = base.F64_reinterpret_i64(z)
	e = base.F64_add(base.F64_mul(P, s), P)
	goto a
h:
	aa = l
	goto c
i:
	e = float64(1)
	goto a
j:
	e = float64(0)
	goto a
k:
	e = base.F64_add(p, float64(1))
	goto a
l:
	m.StepsLeft = c - 1
	ae = Fn8135(m, 0)
	b = m.M
	c = m.StepsLeft
	e = ae
	goto a
r:
	if y&2147483648 == 0 {
		goto s
	}
	t = base.F64_reinterpret_i64(z + 4602678819172646912)
	J = base.F64_mul(t, s)
	i = base.F64_add(J, t)
	if base.F64_lt(i, float64(1)) != 0 {
		goto t
	}
	N = i
u:
	O = base.F64_mul(N, float64(2.2250738585072014e-308))
v:
	e = O
	goto a
s:
	I = base.F64_reinterpret_i64(z - 4544132024016830464)
	O = base.F64_mul(base.F64_add(base.F64_mul(I, s), I), float64(5.486124068793689e+303))
	goto v
t:
	K = float64(1)
	L = base.F64_add(i, K)
	N = base.F64_add(base.F64_add(L, base.F64_add(base.F64_add(J, base.F64_sub(t, i)), base.F64_add(i, base.F64_sub(K, L)))), float64(-1))
	goto u
d:
	aq = *(*float64)(unsafe.Add(b, _consts[89]))
	Q = *(*float64)(unsafe.Add(b, _consts[90]))
	R = base.F64_add(base.F64_mul(q, aq), Q)
	S = base.F64_sub(R, Q)
	ar = *(*float64)(unsafe.Add(b, _consts[91]))
	as = *(*float64)(unsafe.Add(b, _consts[92]))
	j = base.F64_add(base.F64_mul(S, ar), base.F64_add(base.F64_mul(S, as), q))
	u = base.F64_mul(j, j)
	at = *(*float64)(unsafe.Add(b, _consts[93]))
	au = *(*float64)(unsafe.Add(b, _consts[94]))
	av = *(*float64)(unsafe.Add(b, _consts[95]))
	aw = *(*float64)(unsafe.Add(b, _consts[96]))
	B = base.I64_reinterpret_f64(R)
	ad = base.I32_wrap_i64(B) << 4 & 2032
	ax = *(*float64)(unsafe.Add(b, uint32(ad)+uint32(_consts[97])))
	v = base.F64_add(base.F64_mul(base.F64_mul(u, u), base.F64_add(base.F64_mul(j, at), au)), base.F64_add(base.F64_mul(u, base.F64_add(base.F64_mul(j, av), aw)), base.F64_add(ax, j)))
	az = *(*int64)(unsafe.Add(b, uint32(ad)+uint32(_consts[98])))
	C = az + B<<45
	if ac == 0 {
		goto w
	}
	Z = base.F64_reinterpret_i64(C)
	f = base.F64_add(base.F64_mul(Z, v), Z)
	goto b
m:
	ac = n
	goto d
n:
	f = float64(1)
	goto b
o:
	f = float64(0)
	goto b
p:
	f = base.F64_add(q, float64(1))
	goto b
q:
	m.StepsLeft = c - 1
	ao = Fn8135(m, 0)
	b = m.M
	c = m.StepsLeft
	f = ao
	goto b
w:
	if B&2147483648 == 0 {
		goto x
	}
	w = base.F64_reinterpret_i64(C + 4602678819172646912)
	U = base.F64_mul(w, v)
	k = base.F64_add(U, w)
	if base.F64_lt(k, float64(1)) != 0 {
		goto y
	}
	X = k
z:
	Y = base.F64_mul(X, float64(2.2250738585072014e-308))
A:
	f = Y
	goto b
x:
	T = base.F64_reinterpret_i64(C - 4544132024016830464)
	Y = base.F64_mul(base.F64_add(base.F64_mul(T, v), T), float64(5.486124068793689e+303))
	goto A
y:
	V = float64(1)
	W = base.F64_add(k, V)
	X = base.F64_add(base.F64_add(W, base.F64_add(base.F64_add(U, base.F64_sub(w, k)), base.F64_add(k, base.F64_sub(V, W)))), float64(-1))
	goto z
}
func Fn8138(m *base.Module, l0 float64) float64 {
	var h int64
	var e, n, i, b int32
	var o, f, g, p, a, j, q, c, r, s, t, d, u, v, k, w float64
	var x, y, l float64
	h = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if 1078159482 <= uint32(e) {
		goto d
	}
	if uint32(e) < 1071001155 {
		goto e
	}
	if 1072734897 < uint32(e) {
		goto a
	}
	if 0 <= h {
		goto f
	}
	f = float64(-1.9082149292705877e-10)
	i = -1
	g = base.F64_add(l0, float64(0.6931471803691238))
b:
	p = base.F64_sub(g, f)
	a = p
	j = base.F64_sub(base.F64_sub(g, p), f)
	b = i
g:
	q = base.F64_mul(a, float64(0.5))
	c = base.F64_mul(a, q)
	r = base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	s = base.F64_sub(float64(3), base.F64_mul(r, q))
	t = base.F64_mul(c, base.F64_div(base.F64_sub(r, s), base.F64_sub(float64(6), base.F64_mul(a, s))))
	if b == 0 {
		goto h
	}
	d = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(t, j)), j), c)
	switch b + 1 {
	case 0:
		goto i
	default:
	case 2:
		goto j
	}
	v = base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023) << 52)
	if 57 <= uint32(b) {
		goto k
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-b) << 52)
	if uint32(b) <= 19 {
		goto l
	}
	y = base.F64_add(base.F64_sub(a, base.F64_add(d, x)), float64(1))
m:
	l = base.F64_mul(y, v)
c:
	return l
e:
	if uint32(e) < 1016070144 {
		l = l0
		goto c
	}
	a = l0
	j = float64(0)
	b = 0
	goto g
a:
	n = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), l0)))
	o = base.F64_convert_i32_s(n)
	f = base.F64_mul(o, float64(1.9082149292705877e-10))
	i = n
	g = base.F64_add(l0, base.F64_mul(o, float64(-0.6931471803691238)))
	goto b
d:
	if base.F64_ne(l0, l0) != 0 {
		l = l0
		goto c
	}
	if h < 0 {
		goto n
	}
	if base.F64_gt(l0, float64(709.782712893384)) == 0 {
		goto a
	}
	return base.F64_mul(l0, float64(8.98846567431158e+307))
n:
	return float64(-1)
f:
	f = float64(1.9082149292705877e-10)
	i = 1
	g = base.F64_add(l0, float64(-0.6931471803691238))
	goto b
h:
	return base.F64_sub(a, base.F64_sub(base.F64_mul(a, t), c))
j:
	if base.F64_lt(a, float64(-0.25)) != 0 {
		goto o
	}
	u = base.F64_sub(a, d)
	return base.F64_add(base.F64_add(u, u), float64(1))
i:
	return base.F64_add(base.F64_mul(base.F64_sub(a, d), float64(0.5)), float64(-0.5))
o:
	return base.F64_mul(base.F64_sub(d, base.F64_add(a, float64(0.5))), float64(-2))
k:
	k = base.F64_add(base.F64_sub(a, d), float64(1))
	if b == 1024 {
		goto p
	}
	w = base.F64_mul(k, v)
q:
	return base.F64_add(w, float64(-1))
p:
	w = base.F64_mul(base.F64_add(k, k), float64(8.98846567431158e+307))
	goto q
l:
	y = base.F64_add(base.F64_sub(float64(1), x), base.F64_sub(a, d))
	goto m
}
