package p80

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p70"
	"math"
	"unsafe"
)

func Fn222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bN, bO, bP, bQ, bR, l, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, e, D, bh, Z, aa, bi, ab, aI, f, g, b2, b3, b4, b5, b6 int32
	var b7, b8, p, b9, ca, bj, O, q, cb, cc, aJ, bk, cd, ce, cf, cg int32
	var k, ac, ad, h, c, i, ch, bl, ci, cj, aK, ck, ae, cl, cm, af int32
	var ag, cn, co, bm, cp, ah, cq, cr, ai, aj, cs, ct, cu, ak, cv, bn int32
	var al, am, H, cw, cx, cy, cz, bo, F, cA, bp, P, an, cB, cC, cD int32
	var cE, bq, I, cF, br, cG, cH, cI, cJ, cK, aL, cL, cM, d, bs, cN int32
	var cO, cP, cQ, cR, cS, cT, J, cU, aM, cV, cW, bt, bu, aN, cX, bv int32
	var cY, cZ, bw, c0, c1, K, c2, c3, bx, c4, c5, c6, c7, c8, c9, da int32
	var db, dc, by, dd, de, bz, df, Q, R, dg, dh, di, dj, dk, dl, aO int32
	var dm, dn, do, dp, dq, ao, dr, bA, bB, bC, aP, aQ, ds, S, dt, du int32
	var dv, dw, dx, T, dy, dz, dA, dB, dC, U, L, bD, bE, aR, dD, dE int32
	var dF, dG, dH, dI, dJ, ap, dK, dL, bF, dM, dN, aS, E, dO, aq, dP int32
	var bG, dQ, dR, ar, dS, dT, as, dU, dV, bH, dW, aT, dX, dY, dZ, aU int32
	var aV, aW, d0, bI, d1, d2, d3, aX, aY, aZ, a0, a1, d4, d5, d6, d7 int32
	var d8, d9, V, ea, eb, ec, ed, ee, a2, ef, at, au, av, aw, ax, ay int32
	var eg, eh, ei, a3, bJ, ej, bK, az, W, aA, aB, aC, aD, aE, aF, ek int32
	var aG, a4, a5, a6, a7, a8, a9, ba, bb, el, em, en, r, s, t, u int32
	var v, w, x, y, z, A, eo, ep, eq, er, es, et, n, eu, ev, ew int32
	var ex, j, ey, G, ez, eA, bc, bd, eB, be, bf, bL, eC, X, N, o float64
	var bM, Y, aH, bg, B float64
	_ = d1
	C = 0
	bN = m.G1
	if bN == 2 {
		goto k
	}
	e = l0
	D = l1
	bh = l2
	Z = C
	aa = C
	bi = C
	ab = C
	aI = C
	f = C
	g = C
	j = float64(0)
l:
	b2 = m.G1
	if b2 == 2 {
		goto m
	}
	p = C
n:
	b9 = m.G1
	if b9 == 0 {
		goto o
	}
	O = bh
	q = bi
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	k = D
	ac = O
	ad = Z
	h = aa
	c = ab
	i = aI
r:
	ch = m.G1
	bl = 0
	if base.B2i32(ch == bl)|base.B2i32(p == bl) != 0 {
		goto s
	}
	aK = ad
t:
	ck = m.G1
	if ck != 0 {
		goto u
	}
	ae = base.B2i32(aK&-3 == 0)
v:
	cl = m.G1
	if cl == 0 {
		goto w
	}
	af = ac
	ag = ae
x:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(p == 1) != 0 {
		goto y
	}
	ah = ag
z:
	cq = m.G1
	if cq == 0 {
		goto A
	}
	ai = af
	aj = ah
B:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	ak = aj
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	al = e
	am = ai
	H = ak
F:
	cw = m.G1
	if cw|am != 0 {
		goto G
	}
	F = h >> 1
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	P = al
	an = h
J:
	cB = m.G1
	if cB|an != 0 {
		goto K
	}
	I = c >> 1
L:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(p == 5) != 0 {
		goto M
	}
	o = j
N:
	dq = m.G1
	if dq != 0 {
		goto O
	}
	ao = base.F64_ne(o, o)
P:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	aQ = ao
R:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(p == 6) != 0 {
		goto S
	}
T:
	ee = m.G1
	if ee != 0 {
		goto U
	}
	bM = float64(0)
V:
	a2 = aQ
	Y = bM
f:
	ef = m.G1
	if ef == 0 {
		goto W
	}
	at = a2
	au = H
	av = c
	aw = i
	ax = f
	ay = g
X:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(p == 7) != 0 {
		goto Y
	}
	a3 = at
Z:
	if a3 != 0 {
		goto aa
	}
	bJ = 0
ab:
	ej = m.G1
	if ej != 0 {
		goto ac
	}
	bK = bJ
ad:
	az = a3
	W = bK
	aA = au
	aB = I
	aC = av
	aD = aw
	aE = ax
	aF = ay
	aH = Y
d:
	ek = m.G1
	if ek == 0 {
		goto ae
	}
	aG = az
	a4 = k
	a5 = W
	a6 = aA
	a7 = aB
	a8 = aC
	a9 = aD
	ba = aE
	bb = aF
	bg = aH
g:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(p == 8) != 0 {
		goto af
	}
ag:
	en = m.G1
	if en == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 48
	bR = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ex = *(*float64)(unsafe.Add(a, uint32(l)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(l)+36))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+44))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = bS
	D = b1
	bh = bT
	Z = bU
	aa = bV
	bi = bW
	ab = bX
	aI = bY
	f = bZ
	g = b0
	j = ex
	goto l
a:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = A
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(n)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = z
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 48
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
	p = b8
	goto n
o:
	ca = m.G0
	bj = ca - 32
	m.G0 = bj
	O = base.B2i32(e < 3)
	q = bj
	goto p
q:
	if O != 0 {
		aG = e
		a4 = D
		a5 = O
		a6 = Z
		a7 = aa
		a8 = ab
		a9 = aI
		ba = f
		bb = g
		bg = j
		goto g
	}
	if e == 3 {
		goto ai
	}
	cc = *(*int32)(unsafe.Add(a, uint32(D)+12))
	aJ = cc
	bk = base.B2i32(e == 4)
aj:
	if bk == 0 {
		aG = e
		a4 = D
		a5 = O
		a6 = Z
		a7 = aa
		a8 = ab
		a9 = aJ
		ba = f
		bb = g
		bg = j
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cf = *(*int32)(unsafe.Add(a, _consts[0]))
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	k = cg
	ac = 0
	ad = cf
	h = ce
	c = cd
	i = aJ
	goto r
ai:
	aJ = 2
	bk = 1
	goto aj
s:
	m.StepsLeft = b - 1
	ci = Fn4428(m, k, ad)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		r = e
		s = k
		t = ac
		u = ad
		v = h
		w = c
		x = i
		y = f
		z = g
		B = j
		A = 0
		goto a
	}
	aK = ci
	goto t
u:
	ae = aK
	goto v
w:
	if ae != 0 {
		az = e
		W = ac
		aA = ae
		aB = h
		aC = c
		aD = i
		aE = f
		aF = g
		aH = j
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, _consts[0]))
	af = 0
	ag = cm
	goto x
y:
	m.StepsLeft = b - 1
	co = Fn4428(m, h, ag)
	a = m.M
	b = m.StepsLeft
	bm = 1
	cp = m.G1
	if cp == bm {
		r = e
		s = k
		t = af
		u = ag
		v = h
		w = c
		x = i
		y = f
		z = g
		B = j
		A = bm
		goto a
	}
	ah = co
	goto z
A:
	if ah&-3 == 0 {
		az = e
		W = af
		aA = ah
		aB = h
		aC = c
		aD = i
		aE = f
		aF = g
		aH = j
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = 0
	aj = cr
	goto B
C:
	m.StepsLeft = b - 1
	ct = Fn4428(m, c, aj)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		r = e
		s = k
		t = ai
		u = aj
		v = h
		w = c
		x = i
		y = f
		z = g
		B = j
		A = 2
		goto a
	}
	ak = ct
	goto D
E:
	bn = base.B2i32(ak&-3 == 0)
	if ak&-3 == 0 {
		az = e
		W = ai
		aA = bn
		aB = h
		aC = c
		aD = i
		aE = f
		aF = g
		aH = j
		goto d
	}
	al = base.B2i32(e == 3)
	am = base.B2i32(h&1 == 0)
	H = bn
	goto F
G:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(p == 3) != 0 {
		goto ak
	}
	bo = am
al:
	F = bo
	goto H
ak:
	m.StepsLeft = b - 1
	cy = Fn4254(m, h)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = al
		s = k
		t = am
		u = H
		v = h
		w = c
		x = i
		y = f
		z = g
		B = j
		A = 3
		goto a
	}
	bo = cy
	goto al
I:
	if al != 0 {
		goto am
	}
	bp = i
an:
	P = bp
	an = base.B2i32(c&1 == 0)
	goto J
am:
	bp = 4598323
	goto an
K:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(p == 4) != 0 {
		goto ao
	}
	bq = an
ap:
	I = bq
	goto L
ao:
	m.StepsLeft = b - 1
	cD = Fn4254(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		r = P
		s = k
		t = F
		u = H
		v = an
		w = c
		x = i
		y = f
		z = g
		B = j
		A = 4
		goto a
	}
	bq = cD
	goto ap
M:
	br = 0
	cG = m.G1
	if cG == 2 {
		goto aq
	}
	d = P
	bs = br
	G = float64(0)
ar:
	cN = m.G1
	if cN == 2 {
		goto as
	}
	J = br
at:
	cU = m.G1
	if cU != 0 {
		goto au
	}
	aM = base.B2i32(d == 0)
av:
	cV = m.G1
	if cV == 0 {
		goto aw
	}
	aN = aM
ax:
	cX = m.G1
	bv = 0
	if base.B2i32(cX == bv)|base.B2i32(J == bv) != 0 {
		goto ay
	}
az:
	cZ = m.G1
	if cZ == 0 {
		goto aA
	}
	bw = aN
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
	K = bw
aD:
	c2 = m.G1
	if c2 == 0 {
		goto aE
	}
aF:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(J == 1) != 0 {
		goto aG
	}
	bc = G
aH:
	c5 = m.G1
	if c5 == 0 {
		goto aI
	}
	bd = bc
aJ:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(J == 2) != 0 {
		goto aK
	}
	be = bd
aL:
	c8 = m.G1
	if c8 == 0 {
		goto aM
	}
	bf = be
aN:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(J == 3) != 0 {
		goto aO
	}
aP:
	db = m.G1
	if db == 0 {
		goto aQ
	}
	bL = bf
aR:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(J == 4) != 0 {
		goto aS
	}
	bz = d
aT:
	df = m.G1
	if df == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dp = m.G1
	if dp == 1 {
		r = P
		s = k
		t = F
		u = H
		v = I
		w = c
		x = i
		y = f
		z = g
		B = j
		A = 5
		goto a
	}
	o = N
	goto N
aq:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 16
	cK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(aL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ey = *(*float64)(unsafe.Add(a, uint32(aL)+8))
	d = cL
	bs = cM
	G = ey
	goto ar
c:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = R
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = d
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = Q
	*(*float64)(unsafe.Add(a, uint32(aO)+8)) = X
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	N = float64(0)
	goto b
as:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	J = cT
	goto at
au:
	aM = bs
	goto av
aw:
	if aM == 0 {
		goto aV
	}
aW:
	bt = 0
	bu = base.B2i32(d&1 == bt)
	if bu == bt {
		goto aX
	}
	aN = bu
	goto ax
aV:
	cW = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		bw = cW
		goto aB
	}
	goto aW
aX:
	N = base.F64_convert_i32_s(d >> 1)
	goto b
ay:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		Q = aN
		X = G
		R = 0
		goto c
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	K = c1&31 - 4
	goto aD
aE:
	switch K {
	case 0:
		goto aY
	case 1:
		bf = G
		goto aN
	default:
		bL = G
		goto aR
	case 6:
	case 11:
		bd = G
		goto aJ
	}
	goto aF
aY:
	ez = *(*float64)(unsafe.Add(a, uint32(d+12)))
	N = ez
	goto b
aG:
	m.StepsLeft = b - 1
	eA = Fn1650(m, d)
	a = m.M
	b = m.StepsLeft
	bx = 1
	c4 = m.G1
	if c4 == bx {
		Q = K
		X = G
		R = bx
		goto c
	}
	bc = eA
	goto aH
aI:
	N = bc
	goto b
aK:
	m.StepsLeft = b - 1
	eB = Fn4468(m, d)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		Q = K
		X = bd
		R = 2
		goto c
	}
	be = eB
	goto aL
aM:
	N = be
	goto b
aO:
	m.StepsLeft = b - 1
	Fn2388(m, d, 16795689)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		Q = K
		X = bf
		R = 3
		goto c
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	by = 4
	m.StepsLeft = b - 1
	dd = Fn4447(m, d, by, 16795689, 3505)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		Q = K
		X = bL
		R = by
		goto c
	}
	bz = dd
	goto aT
aU:
	eC = *(*float64)(unsafe.Add(a, uint32(bz+12)))
	N = eC
	goto b
O:
	ao = P
	goto P
Q:
	if ao != 0 {
		aP = ao
		goto h
	}
	bA = base.F64_eq(base.F64_abs(o), math.Float64frombits(uint64(0x7ff0000000000000)))
	if bA != 0 {
		a2 = bA
		Y = o
		goto f
	}
	bB = base.F64_lt(o, float64(2.298874e+06))
	if bB != 0 {
		aP = bB
		goto h
	}
	bC = base.B2i32(base.F64_gt(o, float64(2.426355e+06)) == 0)
	if base.F64_gt(o, float64(2.426355e+06)) == 0 {
		a2 = bC
		Y = o
		goto f
	}
	aP = bC
h:
	aQ = aP
	goto R
S:
	S = 0
	dt = m.G1
	if dt == 2 {
		goto aZ
	}
	U = 16878822
	L = S
	bD = S
	bE = S
	aR = S
a0:
	dD = m.G1
	if dD == 2 {
		goto a1
	}
	ap = S
a2:
	dK = m.G1
	if dK == 0 {
		goto a3
	}
	aS = bD
	E = bE
a4:
	dO = m.G1
	if dO == 0 {
		goto a5
	}
	aq = aS
a6:
	dP = m.G1
	bG = 0
	if base.B2i32(dP == bG)|base.B2i32(ap == bG) != 0 {
		goto a7
	}
	ar = aq
a8:
	dS = m.G1
	if dS == 0 {
		goto a9
	}
	as = aR
ba:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(ap == 1) != 0 {
		goto bb
	}
	aT = L
bc:
	dX = m.G1
	if dX == 0 {
		goto bd
	}
	aU = U
	aV = aT
	aW = ar
be:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(ap == 2) != 0 {
		goto bf
	}
i:
	d3 = m.G1
	if d3 == 0 {
		goto bg
	}
j:
	ed = m.G1
	if ed == 1 {
		r = aQ
		s = k
		t = F
		u = H
		v = I
		w = c
		x = i
		y = f
		z = g
		B = o
		A = 6
		goto a
	}
	goto T
aZ:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 20
	dx = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(T)))
	dz = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(T)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(T)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = dy
	L = dC
	bD = dz
	bE = dA
	aR = dB
	goto a0
e:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = a1
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = a0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	goto j
a1:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	ap = dJ
	goto a2
a3:
	dL = m.G0
	bF = dL - 16
	m.G0 = bF
	m.StepsLeft = b - 1
	dM = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aS = base.B2i32(dN&-3 == 0)
	E = bF
	goto a4
a5:
	if aS != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = L
	aq = E + 8
	goto a6
a7:
	m.StepsLeft = b - 1
	dQ = Fn7181(m, aq)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aX = U
		aY = L
		aZ = aq
		a0 = aR
		a1 = 0
		goto e
	}
	ar = dQ
	goto a8
a9:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	as = dT
	goto ba
bb:
	m.StepsLeft = b - 1
	dV = Fn2352(m, 0, ar, as, U, L)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dW = m.G1
	if dW == bH {
		aX = U
		aY = L
		aZ = ar
		a0 = as
		a1 = bH
		goto e
	}
	aT = dV
	goto bc
bd:
	dY = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aT
	dZ = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = dY
	aV = dZ
	aW = E + 12
	goto be
bf:
	bI = 1
	m.StepsLeft = b - 1
	d1 = Fn7065(m, aU, aV, bI, aW)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == bI {
		aX = aU
		aY = aV
		aZ = aW
		a0 = as
		a1 = 2
		goto e
	}
	goto i
bg:
	m.G0 = E + 16
	goto j
U:
	bM = o
	goto V
W:
	at = q + 28
	au = q + 16
	av = q + 24
	aw = q + 20
	ax = q + 12
	ay = q + 8
	goto X
Y:
	m.StepsLeft = b - 1
	eh = Fn346(m, k, F, I, Y, at, av, aw, au, ax, ay)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		r = at
		s = k
		t = F
		u = au
		v = I
		w = av
		x = aw
		y = ax
		z = ay
		B = Y
		A = 7
		goto a
	}
	a3 = eh
	goto Z
aa:
	bJ = 6
	goto ab
ac:
	bK = F
	goto ad
ae:
	m.G0 = q + 32
	m.StepsLeft = b
	return W
af:
	m.StepsLeft = b - 1
	Fn6954(m, aG, 3, 4)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		r = aG
		s = a4
		t = a5
		u = a6
		v = a7
		w = a8
		x = a9
		y = ba
		z = bb
		B = bg
		A = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var N, bi, bj, bk, bl, bm, p, bn, bo, bp, bq, br, b, e, d, az int32
	var t, bs, bt, bu, bv, bw, bx, by, f, bz, u, bA, v, bB, aA, O int32
	var aB, bC, bD, P, bE, aC, bF, w, Q, R, aD, bG, S, aE, T, aF int32
	var U, bH, bI, q, bJ, bK, aG, bL, bM, V, bN, W, X, Y, bO, aH int32
	var aI, Z, bP, aJ, aa, bQ, aK, bR, bS, aL, aM, aN, aO, aP, ab, l int32
	var bT, ac, aQ, ad, x, bU, aR, aS, ae, n, bV, af, bW, aT, bX, y int32
	var bY, bZ, ag, b0, b1, b2, z, b3, b4, aU, A, ah, b5, B, b6, ai int32
	var b7, b8, aj, b9, ca, aV, cb, ak, aW, al, cc, C, cd, am, ce, cf int32
	var D, cg, ch, aX, E, aY, aZ, an, ci, cj, ao, ck, F, a0, a1, ap int32
	var G, cl, cm, cn, H, co, cp, a2, a3, a4, cq, a5, cr, aq, I, cs int32
	var J, ar, as, a6, ct, at, a7, au, a8, av, cu, cv, r, cw, cx, a9 int32
	var cy, cz, K, ba, cA, L, bb, bc, aw, cB, ax, bd, cC, cD, ay, cE int32
	var be, bf, cF, bg, cG, bh, o, cH, g, h, i, j, k, cI, cJ, cK int32
	var cL, cM, cN, s, cO, cP, cQ int32
	N = 0
	bi = m.G1
	if bi == 2 {
		goto f
	}
	b = l0
	e = l1
	d = l2
	az = N
	t = N
g:
	bs = m.G1
	if bs == 2 {
		goto h
	}
	f = N
i:
	bz = m.G1
	if bz != 0 {
		goto j
	}
	u = base.B2i32(d == 0)
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	v = u
m:
	bB = m.G1
	aA = 0
	if base.B2i32(bB == aA)|base.B2i32(f == aA) != 0 {
		goto n
	}
	P = t
o:
	bE = m.G1
	if bE == 0 {
		goto p
	}
	aJ = v
	aa = P
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	aM = e
	aN = aJ
	aO = aa
s:
	aP = aM
	ab = aN
	l = aO
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	ad = aP
	x = ab
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	ae = ad
	n = x
x:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	y = ae
z:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	ag = y
B:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	z = ag
D:
	b3 = m.G1
	if b3 == 0 {
		goto E
	}
	aU = z
F:
	A = aU
	ah = n
c:
	b5 = m.G1
	if b5 != 0 {
		goto G
	}
	B = 0
H:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	aj = A
J:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	ak = aj
	aW = B
	al = l
L:
	cc = m.G1
	if cc != 0 {
		goto M
	}
	C = 0
N:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto O
	}
	D = d
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	aX = D
R:
	E = ak
	aY = aX
	aZ = C
	an = al
S:
	ci = m.G1
	if ci == 0 {
		goto T
	}
	ao = aY
U:
	ck = m.G1
	if ck|ao == 0 {
		goto V
	}
	ap = ao
	G = aZ
W:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
	H = ap
Y:
	co = m.G1
	if co == 0 {
		goto Z
	}
	a2 = H
aa:
	a3 = a2
	a4 = G
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	aq = a3
	I = a4
ad:
	cs = m.G1
	if cs == 0 {
		goto ae
	}
	bc = aq
	aw = I
af:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 6) != 0 {
		goto ag
	}
	ay = b
ah:
	cE = m.G1
	if cE == 0 {
		goto ai
	}
	be = ay
	bf = aw
aj:
	cF = m.G1
	if cF == 0 {
		goto ak
	}
al:
	bg = bf
am:
	cG = m.G1
	if cG != 0 {
		goto an
	}
	bh = 0
ao:
	o = bh
b:
	cH = m.G1
	if cH == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b = bn
	e = br
	d = bo
	az = bp
	t = bq
	goto g
a:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = k
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = j
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 20
	m.StepsLeft = c
	return 0
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto i
j:
	u = az
	goto k
l:
	if u != 0 {
		aJ = u
		aa = t
		goto q
	}
	v = 0
	goto m
n:
	O = 1
	aB = 0
	m.StepsLeft = c - 1
	bC = Fn586(m, b, 16890544, O, O, aB)
	a = m.M
	c = m.StepsLeft
	bD = m.G1
	if bD == O {
		g = e
		h = d
		i = v
		j = t
		k = aB
		goto a
	}
	P = bC
	goto o
p:
	if P == 0 {
		o = v
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == bF {
		goto aq
	}
	W = aC
ar:
	X = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	Y = W + 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	bO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aH = 0
	if aH < X {
		goto as
	}
	aI = aH
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO + aI
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z + 1
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP == 8 {
		aP = e
		ab = Y
		l = Z
		goto t
	}
	E = e
	aY = d
	aZ = Y
	an = Z
	goto S
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	m.StepsLeft = c
	return 0
aq:
	w = b + 116
	Q = b + 124
	R = b + 120
	aD = 0
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = bG - S
	if 1073741822 < aE {
		V = aD
		goto d
	}
	T = 1
	aF = aE << (uint(T) % 32)
	if uint32(aF) <= uint32(T) {
		goto av
	}
	U = aF
aw:
	if S != 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	bI = Fn8209(m, U)
	a = m.M
	c = m.StepsLeft
	q = bI
ay:
	if q == 0 {
		V = aD
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q + (bJ - bK)
	aG = 1
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(R))) = q + (bL-bM)<<(uint(aG)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	V = aG
d:
	if V == 0 {
		goto au
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	W = bN
	goto ar
av:
	U = T
	goto aw
ax:
	m.StepsLeft = c - 1
	bH = Fn8212(m, S, U)
	a = m.M
	c = m.StepsLeft
	q = bH
	goto ay
as:
	aI = X
	goto at
r:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = base.B2i32(aK != 8)
	if aK != 8 {
		ak = e
		aW = bR
		al = aa
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aM = aL
	aN = bS
	aO = aL - 1
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	ac = ab - 4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	ad = aQ
	x = ac
	goto v
w:
	if d != 0 {
		A = ad
		ah = x
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aS = base.B2i32(aR == 0)
	if aR == 0 {
		A = aS
		ah = x
		goto c
	}
	ae = aS
	n = 0
	goto x
y:
	af = 0
	m.StepsLeft = c - 1
	bW = Fn586(m, b, 16928943, af, af, af)
	a = m.M
	c = m.StepsLeft
	aT = 1
	bX = m.G1
	if bX == aT {
		g = ae
		h = d
		i = n
		j = l
		k = aT
		goto a
	}
	y = bW
	goto z
A:
	bZ = base.B2i32(y == 0)
	if y == 0 {
		o = n
		goto b
	}
	ag = bZ
	goto B
C:
	m.StepsLeft = c - 1
	b1 = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = ag
		h = d
		i = n
		j = l
		k = 2
		goto a
	}
	z = b1
	goto D
E:
	b4 = base.B2i32(z == 0)
	if z == 0 {
		o = n
		goto b
	}
	aU = b4
	goto F
G:
	B = ah
	goto H
I:
	ai = 0
	m.StepsLeft = c - 1
	b7 = Fn586(m, b, 16890504, ai, ai, ai)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = A
		h = d
		i = B
		j = l
		k = 3
		goto a
	}
	aj = b7
	goto J
K:
	if aj == 0 {
		o = B
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aV = ca - 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	m.StepsLeft = c
	return 1
M:
	C = aW
	goto N
O:
	am = 0
	m.StepsLeft = c - 1
	ce = Fn586(m, b, 16928943, am, am, am)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		g = ak
		h = d
		i = C
		j = al
		k = 4
		goto a
	}
	D = ce
	goto P
Q:
	ch = base.B2i32(D == 0)
	if D == 0 {
		o = C
		goto b
	}
	aX = ch
	goto R
T:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ao = cj
	goto U
V:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	a1 = base.B2i32(a0 <= F)
	if a0 <= F {
		a3 = a1
		a4 = F
		goto ab
	}
	ap = a1
	G = F
	goto W
X:
	m.StepsLeft = c - 1
	cm = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = E
		h = ap
		i = G
		j = an
		k = 5
		goto a
	}
	H = cm
	goto Y
Z:
	cp = base.B2i32(H == 0)
	if H == 0 {
		bg = G
		goto am
	}
	a2 = cp
	goto aa
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = a5
	I = base.B2i32(a5 != cr)
	goto ad
ae:
	if I == 0 {
		goto az
	}
	L = aq
	bb = I
aA:
	*(*int32)(unsafe.Add(a, uint32(L))) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L + 4
	bc = L
	aw = bb
	goto af
az:
	J = b + 84
	ar = b + 92
	as = b + 88
	a6 = 0
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = ct - at
	if 1073741822 < a7 {
		K = a6
		goto e
	}
	au = 1
	a8 = a7 << (uint(au) % 32)
	if uint32(a8) <= uint32(au) {
		goto aB
	}
	av = a8
aC:
	if at != 0 {
		goto aD
	}
	m.StepsLeft = c - 1
	cv = Fn8209(m, av)
	a = m.M
	c = m.StepsLeft
	r = cv
aE:
	if r == 0 {
		K = a6
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ar)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = r + (cw - cx)
	a9 = 1
	cy = *(*int32)(unsafe.Add(a, uint32(as)))
	cz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(as))) = r + (cy-cz)<<(uint(a9)%32)
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	K = a9
e:
	ba = base.B2i32(K == 0)
	if K == 0 {
		be = b
		bf = ba
		goto aj
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	L = cA
	bb = ba
	goto aA
aB:
	av = au
	goto aC
aD:
	m.StepsLeft = c - 1
	cu = Fn8212(m, at, av)
	a = m.M
	c = m.StepsLeft
	r = cu
	goto aE
ag:
	ax = 0
	bd = 1
	m.StepsLeft = c - 1
	cC = Fn584(m, b, E, ax, bd, ax, ax)
	a = m.M
	c = m.StepsLeft
	cD = m.G1
	if cD == bd {
		g = E
		h = bc
		i = aw
		j = an
		k = 6
		goto a
	}
	ay = cC
	goto ah
ai:
	m.StepsLeft = c
	return ay
ak:
	*(*int32)(unsafe.Add(a, uint32(be))) = 1
	goto al
an:
	bh = bg
	goto ao
ap:
	m.StepsLeft = c
	return o
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var L, bm, bn, bo, bp, bq, k, br, bs, bt, bu, bv, b, l, N, O int32
	var P, bw, bx, by, bz, bA, bB, bC, n, bD, Q, bE, aC, bF, w, R int32
	var S, aD, bG, T, aE, U, aF, V, bH, bI, o, bJ, bK, aG, bL, bM int32
	var W, bN, X, p, Y, bO, bP, aH, aI, aJ, bQ, bR, aK, aL, bS, bT int32
	var aM, bU, x, Z, e, bV, aN, bW, bX, aa, bY, ab, bZ, aO, b0, f int32
	var j, b1, b2, aP, aQ, b3, b4, b5, aR, aS, aT, b6, aU, b7, b8, aV int32
	var aW, aX, b9, aY, ca, cb, y, q, cc, aZ, cd, ac, z, ce, A, B int32
	var r, a0, cf, ad, a1, ae, a2, af, cg, ch, s, ci, cj, a3, ck, cl int32
	var C, a4, cm, ag, a5, a6, a7, ah, ai, aj, cn, a8, D, co, cp, ak int32
	var cq, al, a9, ba, bb, cr, d, i, g, h, cs, t, ct, am, cu, cv int32
	var an, cw, bc, cx, ao, ap, cy, E, aq, ar, bd, cz, as, be, at, bf int32
	var au, cA, cB, u, cC, cD, bg, cE, cF, av, cG, F, bh, aw, bi, cH int32
	var ax, bj, cI, cJ, ay, cK, az, bk, cL, aA, aB, cM, bl, cN, G, H int32
	var I, J, K, cO, cP, cQ, cR, cS, cT, v, cU, cV, cW int32
	L = 0
	bm = m.G1
	if bm == 2 {
		goto h
	}
	b = l0
	l = l1
	N = l2
	O = L
	P = L
i:
	bw = m.G1
	if bw == 2 {
		goto j
	}
	n = L
k:
	bD = m.G1
	if bD != 0 {
		goto l
	}
	Q = base.B2i32(N == 0)
m:
	bE = m.G1
	if bE == 0 {
		goto n
	}
	x = Q
	Z = O
	e = P
o:
	bV = m.G1
	aN = 0
	if base.B2i32(bV == aN)|base.B2i32(n == aN) != 0 {
		goto p
	}
	aa = Z
q:
	bY = m.G1
	if bY != 0 {
		goto r
	}
	ab = base.B2i32(aa == 0)
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	f = x
	j = ab
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	ac = f
	z = j
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	ah = ac
	ai = z
	aj = e
y:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	ak = b
A:
	cq = m.G1
	if cq == 0 {
		goto B
	}
	al = ak
	a9 = ah
	ba = ai
	bb = aj
C:
	cr = m.G1
	if cr == 0 {
		goto D
	}
	d = al
	i = a9
	g = ba
	h = bb
a:
	cs = m.G1
	if cs != 0 {
		goto E
	}
	t = 0
F:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(n == 2) != 0 {
		goto G
	}
	an = g
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	ao = an
	ap = h
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	aw = t
	bi = ao
L:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto M
	}
	ay = d
N:
	cK = m.G1
	if cK == 0 {
		goto O
	}
	az = ay
	bk = aw
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
R:
	aA = az
	aB = bk
d:
	cM = m.G1
	if cM == 0 {
		goto S
	}
	bl = aA
T:
	cN = m.G1
	if cN == 0 {
		goto U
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
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b = br
	l = bv
	N = bs
	O = bt
	P = bu
	goto i
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = K
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = J
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
	m.StepsLeft = c
	return 0
j:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = bC
	goto k
l:
	Q = N
	goto m
n:
	if Q == 0 {
		goto V
	}
	aI = O
	aJ = P
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bQ == 10 {
		goto X
	}
	x = 0
	Z = aI
	e = aJ
	goto o
V:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aC == bF {
		goto Y
	}
	X = aC
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X + 4
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(X))) = p
	Y = 0
	bO = base.B2i32(p < Y)
	if p < Y {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aH = p + bP
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aH
	aI = p
	aJ = bO
	goto W
Y:
	w = b + 116
	R = b + 124
	S = b + 120
	aD = 0
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(w)))
	aE = bG - T
	if 1073741822 < aE {
		W = aD
		goto e
	}
	U = 1
	aF = aE << (uint(U) % 32)
	if uint32(aF) <= uint32(U) {
		goto ac
	}
	V = aF
ad:
	if T != 0 {
		goto ae
	}
	m.StepsLeft = c - 1
	bI = Fn8209(m, V)
	a = m.M
	c = m.StepsLeft
	o = bI
af:
	if o == 0 {
		W = aD
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(R)))
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o + (bJ - bK)
	aG = 1
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(S))) = o + (bL-bM)<<(uint(aG)%32)
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	W = aG
e:
	if W == 0 {
		bl = b
		goto T
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	X = bN
	goto Z
ac:
	V = U
	goto ad
ae:
	m.StepsLeft = c - 1
	bH = Fn8212(m, T, V)
	a = m.M
	c = m.StepsLeft
	o = bH
	goto af
aa:
	aH = Y
	goto ab
X:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aK = 4
	aL = bR - aK
	bS = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	bT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aM = bT - aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bU
	m.StepsLeft = c
	return 1
p:
	m.StepsLeft = c - 1
	bW = Fn585(m, b)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		G = b
		H = x
		I = Z
		J = e
		K = 0
		goto b
	}
	aa = bW
	goto q
r:
	ab = aa
	goto s
t:
	if ab != 0 {
		aA = b
		aB = x
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	f = aO
	j = b0 - 5
	goto u
v:
	switch j {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		d = b
		i = f
		g = j
		h = e
		goto a
	case 4:
		goto aj
	}
c:
	cc = base.B2i32(128 < uint32(q))
	if 128 < uint32(q) {
		d = b
		i = cc
		g = y
		h = e
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = aZ
	z = base.B2i32(aZ != cd)
	goto w
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aW = base.B2i32(aV-f < 112)
	if aV-f < 112 {
		d = b
		i = f
		g = aW
		h = e
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+56))
	b9 = base.B2i32(aX != 10)
	if aX != 10 {
		d = b
		i = b9
		g = aW
		h = e
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aY
	q = aY + (ca + cb)
	goto c
ai:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aS = base.B2i32(aR-f < 112)
	if aR-f < 112 {
		d = b
		i = f
		g = aS
		h = e
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)+56))
	b6 = base.B2i32(aT != 8)
	if aT != 8 {
		d = b
		i = b6
		g = aS
		h = e
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aU
	q = aU + (b7 + b8)
	goto c
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if aP != 0 {
		d = b
		i = aP
		g = j
		h = e
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+216))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = aQ
	q = aQ + (b3 + (b4 + b5))
	goto c
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	y = j
	q = b2
	goto c
x:
	if z == 0 {
		goto ak
	}
	ag = ac
	a5 = z
	a6 = e
al:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 15
	a7 = ag + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a7
	ah = a7
	ai = a5
	aj = a6
	goto y
ak:
	A = b + 84
	B = b + 92
	r = b + 88
	a0 = 0
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = cf - ad
	if 1073741822 < a1 {
		C = a0
		goto f
	}
	ae = 1
	a2 = a1 << (uint(ae) % 32)
	if uint32(a2) <= uint32(ae) {
		goto am
	}
	af = a2
an:
	if ad != 0 {
		goto ao
	}
	m.StepsLeft = c - 1
	ch = Fn8209(m, af)
	a = m.M
	c = m.StepsLeft
	s = ch
ap:
	if s == 0 {
		C = a0
		goto f
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	cj = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = s + (ci - cj)
	a3 = 1
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	cl = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + (ck-cl)<<(uint(a3)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = s
	C = a3
f:
	a4 = base.B2i32(C == 0)
	if C == 0 {
		al = b
		a9 = B
		ba = a4
		bb = r
		goto C
	}
	cm = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = cm
	a5 = a4
	a6 = r
	goto al
am:
	af = ae
	goto an
ao:
	m.StepsLeft = c - 1
	cg = Fn8212(m, ad, af)
	a = m.M
	c = m.StepsLeft
	s = cg
	goto ap
z:
	a8 = 0
	D = 1
	m.StepsLeft = c - 1
	co = Fn584(m, b, l, a8, a8, D, D)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == D {
		G = b
		H = ah
		I = ai
		J = aj
		K = D
		goto b
	}
	ak = co
	goto A
B:
	m.StepsLeft = c
	return ak
D:
	*(*int32)(unsafe.Add(a, uint32(al))) = 1
	m.StepsLeft = c
	return 0
E:
	t = i
	goto F
G:
	am = 1
	m.StepsLeft = c - 1
	cu = Fn586(m, d, 16913581, am, 0, am)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == am {
		G = d
		H = t
		I = g
		J = h
		K = 2
		goto b
	}
	an = cu
	goto H
I:
	if an == 0 {
		aA = d
		aB = t
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+92))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+88))
	ao = bc
	ap = base.B2i32(bc != cx)
	goto J
K:
	if ap == 0 {
		goto aq
	}
	F = ao
ar:
	*(*int32)(unsafe.Add(a, uint32(F))) = 16
	bh = F + 4
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = bh
	aw = bh
	bi = F
	goto L
aq:
	E = d + 84
	aq = d + 92
	ar = d + 88
	bd = 0
	cz = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(E)))
	be = cz - as
	if 1073741822 < be {
		av = bd
		goto g
	}
	at = 1
	bf = be << (uint(at) % 32)
	if uint32(bf) <= uint32(at) {
		goto as
	}
	au = bf
at:
	if as != 0 {
		goto au
	}
	m.StepsLeft = c - 1
	cB = Fn8209(m, au)
	a = m.M
	c = m.StepsLeft
	u = cB
av:
	if u == 0 {
		av = bd
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aq)))
	cD = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = u + (cC - cD)
	bg = 1
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = u + (cE-cF)<<(uint(bg)%32)
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	av = bg
g:
	if av == 0 {
		az = d
		bk = t
		goto P
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aq)))
	F = cG
	goto ar
as:
	au = at
	goto at
au:
	m.StepsLeft = c - 1
	cA = Fn8212(m, as, au)
	a = m.M
	c = m.StepsLeft
	u = cA
	goto av
M:
	ax = 0
	bj = 1
	m.StepsLeft = c - 1
	cI = Fn584(m, d, l, ax, ax, bj, ax)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == bj {
		G = d
		H = aw
		I = bi
		J = ap
		K = 3
		goto b
	}
	ay = cI
	goto N
O:
	m.StepsLeft = c
	return ay
Q:
	*(*int32)(unsafe.Add(a, uint32(az))) = 1
	goto R
S:
	m.StepsLeft = c
	return aB
U:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 1
	m.StepsLeft = c
	return 0
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ao, ap, aq, ar, as, g, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, e, k, f, o, p, l, H, I, U, V, aD, aE, aF, aG, aH int32
	var aI, aJ, w, aK, aL, aM, h, r, aN, W, aO, aP, X, Y, Z, x int32
	var i, aQ, aa, aR, aS, J, aT, y, z, aU, A, B, aV, ab, ac, ad int32
	var t, C, u, D, aW, aX, ae, aY, d, aZ, af, a0, ag, a1, ah, a2 int32
	var a3, K, E, n, q, F, a4, a5, L, a6, a7, a8, c, a9, ai, ba int32
	var aj, bb, ak, bc, bd, al, be, bf, G, N, bg, v, O, P, Q, R int32
	var S, T, bh, bi, bj, bk, bl, bm, j, bn, bo, bp int32
	var am, bq, br, bs, bt, bu, an, bv, bw, bx, by int64
	s = 0
	ao = m.G1
	if ao == 2 {
		goto h
	}
	e = l0
	k = l1
	f = l2
	o = l3
	p = l4
	l = l5
	H = s
	I = s
	U = s
	V = s
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	w = s
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	h = U
	r = V
m:
	aN = m.G1
	W = 0
	if base.B2i32(aN == W)|base.B2i32(w == W) != 0 {
		goto n
	}
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	x = H
	i = I
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	t = k
	C = x
	u = h
	D = r
s:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(w == 1) != 0 {
		goto t
	}
	d = i
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	K = t
	E = C
	n = d
	q = u
	F = D
f:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	L = K
x:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	c = E
z:
	a9 = m.G1
	if a9 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 40
	as = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	av = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+24))
	az = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = at
	k = aC
	f = au
	o = av
	p = aw
	l = ax
	H = ay
	I = az
	U = aA
	V = aB
	goto i
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = T
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = S
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 40
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	w = aJ
	goto k
l:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+80))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+84))
	h = aM
	r = aL
	goto m
n:
	m.StepsLeft = b - 1
	Fn797(m, e, f)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		O = k
		P = H
		Q = I
		R = h
		S = r
		T = 0
		goto b
	}
	goto o
p:
	X = 22
	if k == 148 {
		goto B
	}
	Y = 23
C:
	if k == 3665 {
		goto D
	}
	Z = Y
E:
	x = base.B2i32(f == 0)
	i = Z
	goto q
B:
	Y = X
	goto C
D:
	Z = X
	goto E
r:
	if x != 0 {
		K = k
		E = x
		n = i
		q = h
		F = r
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = base.B2i32(i != int32(uint32(aa)>>8)&127)
	if i != int32(uint32(aa)>>8)&127 {
		K = k
		E = aR
		n = i
		q = h
		F = r
		goto f
	}
	if f != r {
		goto c
	}
	if h == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != int32(uint32(aS)>>8)&127 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if J == 0 {
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(J)))
	if int32(uint32(aT)>>8)&127 != i {
		A = J
		B = h
		goto d
	}
c:
	y = f
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if z == 0 {
		goto H
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if int32(uint32(aU)>>8)&127 == i {
		y = z
		goto G
	}
	A = z
	B = y
d:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+204))
	ab = 22
	if k == 148 {
		goto I
	}
	ac = 23
J:
	if k == 3665 {
		goto K
	}
	ad = ac
L:
	t = ad
	C = A
	u = B
	D = aV
	goto s
F:
	A = 0
	B = h
	goto d
H:
	A = 0
	B = y
	goto d
I:
	ac = ab
	goto J
K:
	ad = ab
	goto L
t:
	m.StepsLeft = b - 1
	aX = Fn4221(m, D, t, 48)
	a = m.M
	b = m.StepsLeft
	ae = 1
	aY = m.G1
	if aY == ae {
		O = t
		P = C
		Q = i
		R = u
		S = D
		T = ae
		goto b
	}
	d = aX
	goto u
v:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = am
	*(*int64)(unsafe.Add(a, uint32(d+12))) = am
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t << 8 & 32512
	bq = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = br
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = C
	af = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = af + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a0 & 32767
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	ah = 15
	*(*int32)(unsafe.Add(a, uint32(d))) = ag | a1<<(uint(ah)%32)
	bs = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag | a2<<(uint(ah)%32)
	bu = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = a3
	m.StepsLeft = b
	return f
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+204))
	L = a5
	goto x
y:
	m.StepsLeft = b - 1
	a7 = Fn4221(m, L, n, 48)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		O = L
		P = E
		Q = n
		R = q
		S = F
		T = 2
		goto b
	}
	c = a7
	goto z
A:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = an
	*(*int64)(unsafe.Add(a, uint32(c+12))) = an
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n << 8 & 32512
	bv = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ai = *(*int32)(unsafe.Add(a, uint32(e)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+208)) = ai + 1
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = ba & 32767
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	ak = 15
	*(*int32)(unsafe.Add(a, uint32(c))) = aj | bb<<(uint(ak)%32)
	bx = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = by
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aj | bc<<(uint(ak)%32)
	if o != F {
		goto e
	}
	if q == 0 {
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	if n != int32(uint32(bd)>>8)&127 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(q)+28))
	if al == 0 {
		v = q
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(al)))
	if n != int32(uint32(be)>>8)&127 {
		v = q
		goto a
	}
e:
	if o == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if n != int32(uint32(bf)>>8)&127 {
		goto g
	}
	G = o
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+28))
	if N == 0 {
		v = G
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if n == int32(uint32(bg)>>8)&127 {
		G = N
		goto M
	}
	v = G
a:
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = v
	m.StepsLeft = b
	return c
g:
	v = c
	goto a
}
func Fn890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var F, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, j, c, b, h int32
	var I, aq, ar, as, at, au, av, aw, s, ax, ay, p, az, aA, J, v int32
	var K, L, aB, N, aC, aD, G, aE, q, aF, aG, w, aH, aI, O, aJ int32
	var f, aK, P, Q, aL, aM, n, R, aN, S, aO, aP, aQ, o, x, aR int32
	var aS, aT, d, aU, T, H, aV, aW, aX, U, aY, V, aZ, y, z, W int32
	var a0, X, a1, i, a2, Y, a3, Z, a4, a5, a6, aa, a7, ab, k, l int32
	var t, a8, a9, A, ba, bb, bc, g, bd, ac, be, bf, B, C, D, E int32
	var bg, bh, bi, bj, bk, bl, u, bm, bn, bo int32
	var ad, bp, bq, ae, br, bs, bt, bu, bv, bw, af, bx, by int64
	F = 0
	ag = m.G1
	if ag == 2 {
		goto e
	}
	j = l0
	c = l1
	b = l2
	h = l3
	I = F
f:
	aq = m.G1
	if aq == 2 {
		goto g
	}
	s = F
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	p = I
j:
	az = m.G1
	aA = m.G1
	if aA != 0 {
		goto k
	}
	switch p {
	case 0:
		y = j
		z = h
		W = p
		goto c
	case 1:
		n = j
		R = p
		goto d
	default:
		k = j
		l = h
		t = p
	case 3:
		goto l
	}
a:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	A = t
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 3) != 0 {
		goto o
	}
	g = A
p:
	bd = m.G1
	if bd == 0 {
		goto q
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
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j = al
	c = am
	b = an
	h = ao
	I = ap
	goto f
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = E
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = D
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = e
	return 0
g:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	s = aw
	goto h
i:
	if b != 0 {
		ay = *(*int32)(unsafe.Add(a, uint32(c)))
		p = int32(uint32(ay)>>8)&127 - 76
		goto j
	}
	m.StepsLeft = e
	return c
c:
	a0 = m.G1
	if a0 == 0 {
		goto r
	}
	k = y
	l = z
	t = W
	goto a
d:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	o = h
	x = R
t:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	d = x
v:
	aU = m.G1
	if aU == 0 {
		goto w
	}
	y = n
	z = o
	W = d
	goto c
k:
	v = p
	K = F
x:
	if K != 0 {
		goto y
	}
	L = 1
z:
	if L != 0 {
		goto A
	}
	q = j
B:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	w = v
D:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(s == 1) != 0 {
		goto E
	}
	f = w
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
	n = q
	R = f
	goto d
l:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	v = J
	K = base.B2i32(J == 0)
	goto x
y:
	L = az
	goto z
A:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(s == N) != 0 {
		goto H
	}
	G = j
I:
	aE = m.G1
	if aE == 0 {
		goto J
	}
	q = G
	goto B
H:
	m.StepsLeft = e - 1
	aC = Fn890(m, j, v, b, h)
	a = m.M
	e = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		B = j
		C = h
		D = v
		E = 0
		goto b
	}
	G = aC
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = G
	m.StepsLeft = e
	return c
C:
	aG = *(*int32)(unsafe.Add(a, uint32(q)+204))
	w = aG
	goto D
E:
	m.StepsLeft = e - 1
	aI = Fn4221(m, w, 43, 36)
	a = m.M
	e = m.StepsLeft
	O = 1
	aJ = m.G1
	if aJ == O {
		B = q
		C = h
		D = w
		E = O
		goto b
	}
	f = aI
	goto F
G:
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(f+4))) = ad
	*(*int64)(unsafe.Add(a, uint32(f+12))) = ad
	*(*int32)(unsafe.Add(a, uint32(f+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = 11008
	bp = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = bq
	P = *(*int32)(unsafe.Add(a, uint32(q)+208))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(q)+208)) = P + Q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = P
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aL&32767 | aM<<15
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	m.StepsLeft = e
	return c
s:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	aO = base.B2i32(S&32512 != 11008)
	if S&32512 != 11008 {
		k = n
		l = h
		t = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)+204))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = aQ
	x = aP
	goto t
u:
	m.StepsLeft = e - 1
	aS = Fn4221(m, x, 43, 36)
	a = m.M
	e = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		B = n
		C = o
		D = x
		E = 2
		goto b
	}
	d = aS
	goto v
w:
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = ae
	*(*int64)(unsafe.Add(a, uint32(d+12))) = ae
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	br = *(*int64)(unsafe.Add(a, uint32(o)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(o)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = bs
	T = *(*int32)(unsafe.Add(a, uint32(n)+208))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = T + H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = T
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = aV&32767 | aW<<15
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = H
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aX + H
	U = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if U != 0 {
		goto K
	}
	V = b
L:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
	bt = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	bu = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bu
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ&-32513 | 19456
	m.StepsLeft = e
	return c
K:
	aY = *(*int32)(unsafe.Add(a, uint32(U)+28))
	V = aY
	goto L
r:
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = base.B2i32(X&32512 != 11008)
	if X&32512 != 11008 {
		k = y
		l = z
		t = a1
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a2&32512 != 11008 {
		k = y
		l = z
		t = i
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if Y != 0 {
		goto M
	}
	Z = i
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a4 + a5
	*(*int32)(unsafe.Add(a, uint32(Z)+32)) = b
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aa != 0 {
		goto O
	}
	ab = b
P:
	*(*int32)(unsafe.Add(a, uint32(a6)+28)) = ab
	bv = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	bw = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = bw
	m.StepsLeft = e
	return c
M:
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	Z = a3
	goto N
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	ab = a7
	goto P
m:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	A = a9
	goto n
o:
	m.StepsLeft = e - 1
	bb = Fn4221(m, A, 76, 32)
	a = m.M
	e = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		B = k
		C = l
		D = A
		E = 3
		goto b
	}
	g = bb
	goto p
q:
	af = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = af
	*(*int64)(unsafe.Add(a, uint32(g+12))) = af
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 19456
	bx = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = c
	ac = *(*int32)(unsafe.Add(a, uint32(k)+208))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = ac + 1
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g))) = be&32767 | bf<<15
	m.StepsLeft = e
	return g
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bm, bn, bo, bp, bq, g, br, bs, bt, bu, bv, bw, bx, by, bz int32
	var bA, e, c, d, aR, aS, aT, aU, al, i, j, bB, bC, bD, bE, bF int32
	var bG, bH, k, bI, bJ, aV, am, f, l, bK, aW, J, X, bL, s, Y int32
	var bM, aX, bN, bO, P, K, L, bP, aY, bQ, aZ, bR, bS, an, bT, ao int32
	var bU, bV, a0, bW, t, bX, bY, bZ, n, b0, N, b1, a1, a2, a3, a4 int32
	var Z, H, I, b2, b3, a5, b4, a6, Q, ap, b5, aq, b6, b7, b8, b9 int32
	var ca, R, cb, cc, cd, ce, cf, S, aa, T, a7, ar, cg, ch, ci, cj int32
	var ck, cl, cm, ab, cn, co, as, U, cp, a8, cq, cr, ac, cs, ct, cu int32
	var V, ad, cv, a9, cw, cx, ba, cy, at, cz, au, cA, cB, bb, cC, cD int32
	var cE, cF, cG, av, aw, ax, ay, cH, cI, cJ, cK, cL, cM, W, cN, cO int32
	var cP, cQ, cR, bc, az, u, cS, bd, be, cT, cU, ae, af, cV, aA, cW int32
	var cX, aB, cY, aC, aD, cZ, bf, bg, bh, bi, ag, c0, bj, aE, O, c1 int32
	var bk, bl, aF, c2, ah, ai, aG, c3, aH, c4, c5, aI, c6, aJ, aK, aL int32
	var c7, aM, c8, o, p, v, w, q, x, c9, da, db, aj, dc, dd, de int32
	var df, aN, aO, aP, aQ, dg, dh, di, dj, ak, dk, y, z, A, B, C int32
	var D, E, F, G, dl, dm, dn, do, dp, dq, h, dr, ds, dt int32
	_ = cC
	r = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	e = l0
	c = l1
	d = l2
	aR = r
	aS = r
	aT = r
	aU = r
	al = r
	i = r
	j = r
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	k = r
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	am = aR
	f = aT
	l = aU
n:
	bK = m.G1
	if bK == 0 {
		goto o
	}
	J = am
	X = aS
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	P = J
	K = X
	L = al
r:
	bP = m.G1
	if P != 0 {
		goto s
	}
	aY = 1
t:
	if aY != 0 {
		goto u
	}
	ao = P
v:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	t = ao
x:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
	n = K
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	a3 = t
	a4 = L
B:
	Z = a3
	H = n
	I = a4
c:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	Q = Z
	ap = f
D:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	cR = m.G1
	if cR == 0 {
		goto G
	}
	az = e
	u = ap
H:
	cS = m.G1
	if cS == 0 {
		goto I
	}
	ae = az
	af = u
J:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
	aB = ae
L:
	cY = m.G1
	if cY == 0 {
		goto M
	}
N:
	aC = aB
	aD = af
f:
	cZ = m.G1
	if cZ == 0 {
		goto O
	}
	bh = aC
P:
	bi = bh
	ag = aD
Q:
	c0 = m.G1
	if c0 == 0 {
		goto R
	}
	aE = bi
	O = c
S:
	c1 = m.G1
	if c1 == 0 {
		goto T
	}
	ah = aE
	ai = O
	aG = ag
U:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 5) != 0 {
		goto V
	}
	aI = ah
W:
	c6 = m.G1
	if c6 == 0 {
		goto X
	}
Y:
	aJ = aI
	aK = ai
	aL = aG
g:
	c7 = m.G1
	if c7 == 0 {
		goto Z
	}
	o = aJ
	p = aK
	v = Q
	w = H
	q = aL
	x = I
b:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(k == 6) != 0 {
		goto aa
	}
	aj = v
ab:
	dc = m.G1
	if dc == 0 {
		goto ac
	}
	aN = w
	aO = x
	aP = i
	aQ = j
ad:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 7) != 0 {
		goto ae
	}
af:
	di = m.G1
	if di == 0 {
		goto ag
	}
ah:
	ak = q
d:
	dk = m.G1
	if dk == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 40
	bq = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	by = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = br
	c = bA
	d = bs
	aR = bt
	aS = bv
	aT = bu
	aU = bw
	al = bx
	i = by
	j = bz
	goto j
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = G
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = F
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 40
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	k = bH
	goto l
m:
	bJ = m.G0
	aV = bJ - 16
	m.G0 = aV
	am = base.B2i32(d == 0)
	f = 1
	l = aV
	goto n
o:
	if am != 0 {
		ak = f
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = aW
	X = base.B2i32(aW == 0)
	goto p
q:
	if X != 0 {
		Z = J
		H = X
		I = al
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = base.B2i32(s == 0)
	if s == 0 {
		Z = J
		H = s
		I = Y
		goto c
	}
	bM = base.B2i32(J == s)
	if J == s {
		o = e
		p = c
		v = bM
		w = s
		q = f
		x = Y
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = base.B2i32(aX == 0)
	if aX == 0 {
		o = e
		p = c
		v = bN
		w = s
		q = f
		x = Y
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = bO
	K = s
	L = Y
	goto r
s:
	aY = bP
	goto t
u:
	bQ = m.G1
	aZ = 0
	if base.B2i32(bQ == aZ)|base.B2i32(k == aZ) != 0 {
		goto aj
	}
	an = P
ak:
	bT = m.G1
	if bT == 0 {
		o = e
		p = c
		v = an
		w = K
		q = f
		x = L
		goto b
	}
	ao = an
	goto v
aj:
	m.StepsLeft = b - 1
	bR = Fn902(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		y = e
		z = c
		A = P
		B = K
		C = f
		D = L
		E = i
		F = j
		G = 0
		goto a
	}
	an = bR
	goto ak
w:
	m.StepsLeft = b - 1
	bV = Fn902(m, c)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bW = m.G1
	if bW == a0 {
		y = e
		z = c
		A = ao
		B = K
		C = f
		D = L
		E = i
		F = j
		G = a0
		goto a
	}
	t = bV
	goto x
y:
	m.StepsLeft = b - 1
	bY = Fn902(m, d)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		y = e
		z = c
		A = t
		B = K
		C = f
		D = L
		E = i
		F = j
		G = 2
		goto a
	}
	n = bY
	goto z
A:
	N = base.B2i32(t == n)
	if N == 0 {
		goto al
	}
	a2 = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		v = a2
		w = n
		q = f
		x = N
		goto b
	}
	a3 = a2
	a4 = N
	goto B
al:
	b1 = base.B2i32(t == 1)
	if t == 1 {
		o = e
		p = c
		v = b1
		w = n
		q = f
		x = N
		goto b
	}
	a1 = base.B2i32(n != 1)
	if n != 1 {
		Z = a1
		H = n
		I = N
		goto c
	}
	o = e
	p = c
	v = a1
	w = n
	q = f
	x = N
	goto b
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	Q = a6
	ap = a5
	goto D
E:
	aq = 0
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	S = e
	aa = 16933113
	T = l
	a7 = aq
	ar = aq
an:
	cg = m.G1
	if cg == 2 {
		goto ao
	}
	ab = aq
ap:
	cn = m.G1
	if cn == 0 {
		goto aq
	}
	U = a7
ar:
	cp = m.G1
	a8 = 0
	if base.B2i32(cp == a8)|base.B2i32(ab == a8) != 0 {
		goto as
	}
	ac = aa
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	V = T
	ad = ar
av:
	cv = m.G1
	if V != 0 {
		goto aw
	}
	a9 = 1
ax:
	if a9 != 0 {
		goto ay
	}
	au = V
az:
	cA = m.G1
	if cA == 0 {
		goto aA
	}
aB:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(ab == 2) != 0 {
		goto aC
	}
aD:
	cE = m.G1
	if cE == 0 {
		goto aE
	}
h:
	cQ = m.G1
	if cQ == 1 {
		y = e
		z = c
		A = Q
		B = H
		C = ap
		D = I
		E = i
		F = j
		G = 3
		goto a
	}
	goto F
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 20
	ca = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	cc = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(R)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = cb
	aa = cf
	T = cc
	a7 = cd
	ar = ce
	goto an
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = ay
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = ax
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
	goto h
ao:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ab = cm
	goto ap
aq:
	co = m.G0
	as = co - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = T
	U = as
	goto ar
as:
	m.StepsLeft = b - 1
	cq = Fn5802(m, aa, T)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		av = aa
		aw = T
		ax = ar
		ay = 0
		goto e
	}
	ac = cq
	goto at
au:
	ct = *(*int32)(unsafe.Add(a, uint32(S)+256))
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	V = cu
	ad = ct
	goto av
aw:
	a9 = cv
	goto ax
ay:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ab == 1) != 0 {
		goto aF
	}
	at = V
aG:
	cz = m.G1
	if cz == 0 {
		goto aH
	}
aI:
	au = at
	goto az
aF:
	m.StepsLeft = b - 1
	cx = Fn6292(m, 16814462, 13)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cy = m.G1
	if cy == ba {
		av = ac
		aw = V
		ax = ad
		ay = ba
		goto e
	}
	at = cx
	goto aG
aH:
	*(*int32)(unsafe.Add(a, _consts[3])) = at
	goto aI
aA:
	*(*int32)(unsafe.Add(a, uint32(U))) = ac
	goto aB
aC:
	bb = 1
	m.StepsLeft = b - 1
	cC = Fn6978(m, ad, au, bb, U)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == bb {
		av = ac
		aw = au
		ax = ad
		ay = 2
		goto e
	}
	goto aD
aE:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(S)+240)))
	cG = cF | 4096
	*(*uint16)(unsafe.Add(a, uint32(S)+240)) = uint16(cG)
	m.G0 = U + 16
	goto h
G:
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = base.B2i32(bc <= 0)
	u = bc
	goto H
I:
	if az == 0 {
		goto aJ
	}
	cT = base.B2i32(0 <= u)
	if 0 <= u {
		bi = cT
		ag = u
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = cU
	af = u + 1
	goto J
aJ:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = base.B2i32(bd == 1)
	if bd == 1 {
		aC = be
		aD = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aC = be
	aD = u
	goto f
K:
	aA = 1
	m.StepsLeft = b - 1
	cW = Fn2965(m, ae, aA, aA, af)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == aA {
		y = ae
		z = c
		A = Q
		B = H
		C = af
		D = I
		E = i
		F = j
		G = 4
		goto a
	}
	aB = cW
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aB
	goto N
O:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(bg))) = uint8(bf)
	bh = bg
	goto P
R:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = base.B2i32(bj <= 0)
	O = bj
	goto S
T:
	if aE == 0 {
		goto aK
	}
	aF = 0
	if aF <= O {
		ak = aF
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = c2
	ai = O + 1
	aG = aF
	goto U
aK:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	bl = base.B2i32(bk == 1)
	if bk == 1 {
		aJ = bl
		aK = O
		aL = ag
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aJ = bl
	aK = O
	aL = ag
	goto g
V:
	aH = 1
	m.StepsLeft = b - 1
	c4 = Fn2965(m, ah, aH, aH, ai)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aH {
		y = ah
		z = ai
		A = Q
		B = H
		C = aG
		D = I
		E = i
		F = j
		G = 5
		goto a
	}
	aI = c4
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aI
	goto Y
Z:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aM
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(aM)
	ak = aM
	goto d
aa:
	m.StepsLeft = b - 1
	da = Fn902(m, d)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		y = o
		z = p
		A = v
		B = w
		C = q
		D = x
		E = i
		F = j
		G = 6
		goto a
	}
	aj = da
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aj
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = df
	aO = dd
	aP = de
	aQ = l + 12
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn903(m, o, p, aN, aO, aP, aj, aQ)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		y = o
		z = p
		A = aj
		B = aN
		C = q
		D = aO
		E = aP
		F = aQ
		G = 7
		goto a
	}
	goto af
ag:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = dj
	goto ah
ai:
	m.G0 = l + 16
	m.StepsLeft = b
	return ak
}
func Fn934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, dl, dm, dn, do, dp, h, dq, dr, ds, dt, du, dv, dw, dx, C int32
	var c, aB, f, bB, bC, bD, bE, dy, dz, dA, dB, dC, dD, dE, i, dF int32
	var dG, bF, bG, bH, aC, g, X, aD, dH, bI, l, D, E, bJ, F, dI int32
	var dJ, n, dK, dL, w, dM, bK, bL, dN, dO, dP, dQ, dR, aE, dS, dT int32
	var dU, Y, aF, bM, dV, dW, dX, dY, dZ, d0, d1, bN, d2, d3, aG, d4 int32
	var bO, d5, d6, bP, d7, d8, d9, ea, eb, ec, ed, aH, ee, ef, eg, bQ int32
	var eh, G, ei, ej, Z, ek, aa, el, bR, ab, em, aI, x, bS, bT, bU int32
	var bV, aJ, bW, bX, bY, aK, bZ, b0, en, H, b1, eo, ac, I, ep, b2 int32
	var eq, er, es, et, eu, ad, ev, ew, ex, ey, ae, aL, aM, b3, ez, eA int32
	var eB, eC, eD, eE, eF, b4, eG, eH, aN, eI, b5, eJ, eK, b6, eL, eM int32
	var eN, eO, eP, eQ, eR, af, eS, eT, eU, b7, b8, eV, aO, eW, eX, ag int32
	var eY, b9, eZ, e0, ca, e1, aP, aQ, aR, J, e2, ah, cb, cc, cd, e int32
	var d, aS, ai, aj, e3, e4, e5, aT, aU, ce, K, L, cf, cg, ch, aV int32
	var aW, aX, ci, cj, ck, aY, e6, e7, e8, aZ, a0, cl, N, O, cm, cn int32
	var co, a1, a2, a3, cp, cq, cr, a4, e9, fa, cs, a5, a6, ct, P, Q int32
	var cu, cv, cw, a7, a8, a9, cx, cy, cz, ba, fb, fc, bb, bc, cA, R int32
	var S, cB, cC, cD, bd, be, bf, cE, cF, cG, bg, fd, fe, j, ff, bh int32
	var y, fg, cH, fh, fi, fj, fk, fl, bi, fm, fn, fo, ak, bj, cI, fp int32
	var fq, fr, fs, ft, fu, fv, cJ, fw, fx, bk, fy, cK, fz, fA, cL, fB int32
	var fC, fD, fE, fF, fG, fH, bl, fI, fJ, fK, cM, fL, T, fM, fN, al int32
	var fO, am, fP, cN, an, fQ, bm, z, cO, cP, cQ, cR, bn, cS, cT, cU int32
	var bo, cV, cW, fR, U, cX, fS, ao, V, fT, cY, fU, fV, fW, fX, fY int32
	var ap, fZ, f0, f1, f2, aq, bp, bq, cZ, f3, f4, f5, f6, f7, f8, f9 int32
	var c0, ga, gb, br, gc, c1, gd, ge, c2, gf, gg, gh, gi, gj, gk, gl int32
	var ar, gm, gn, gp, c3, gq, as, gr, gs, at, gt, au, gu, c4, av, gv int32
	var bs, A, c5, c6, c7, c8, bt, c9, da, db, bu, dc, dd, gw, W, de int32
	var gx, aw, ax, gy, df, gz, gA, gB, gC, gD, ay, gE, gF, gG, gH, az int32
	var bv, bw, dg, gI, gJ, gK, gL, gM, gN, gO, dh, gP, gQ, bx, gR, di int32
	var gS, gT, dj, gU, gV, gW, gX, gY, gZ, g0, aA, g1, g2, g3, dk, g4 int32
	var by, g5, g6, bz, bA, g7, g8, g9, ha, o, p, q, r, s, t, u int32
	var v, hb, hc, hd, he, hf, hg, k, hh, hi, hj int32
	_ = g8
	B = 0
	dl = m.G1
	if dl == 2 {
		goto p
	}
	C = l0
	c = l1
	aB = l2
	f = l3
	bB = B
	bC = B
	bD = B
	bE = B
q:
	dy = m.G1
	if dy == 2 {
		goto r
	}
	i = B
s:
	dF = m.G1
	if dF == 0 {
		goto t
	}
	aC = bB
	g = bC
	X = bD
	aD = bE
u:
	dH = m.G1
	if X != 0 {
		goto v
	}
	bI = 1
w:
	if bI == 0 {
		e = C
		d = aB
		aS = aC
		ai = X
		aj = aD
		goto j
	}
	l = C
	D = aB
	E = aC
	bJ = X
	F = aD
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = m.G1
	if dI == 0 {
		goto y
	}
	n = bJ
z:
	dK = m.G1
	if dK == 0 {
		goto A
	}
	w = E
B:
	dM = m.G1
	bK = 0
	if base.B2i32(dM == bK)|base.B2i32(i == bK) != 0 {
		goto C
	}
	G = F
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	ac = l
	I = D
F:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(i == 1) != 0 {
		goto G
	}
	aO = ac
H:
	eW = m.G1
	if eW == 0 {
		goto I
	}
	ag = aO
J:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(i == 2) != 0 {
		goto K
	}
	ca = ag
L:
	e1 = m.G1
	if e1 == 0 {
		goto c
	}
	aP = ca
	aQ = I
	aR = w
	J = G
M:
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	cc = aR
	cd = n
O:
	e = aP
	d = aQ
	aS = cc
	ai = cd
	aj = J
j:
	e3 = m.G1
	if e3 == 0 {
		goto P
	}
	bh = f
	y = aS
Q:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(i == 3) != 0 {
		goto R
	}
	T = aj
S:
	fM = m.G1
	if fM == 0 {
		goto T
	}
	ao = bh
	V = ai
U:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(i == 4) != 0 {
		goto V
	}
	as = c
W:
	gr = m.G1
	if gr == 0 {
		goto X
	}
	aw = e
	ax = ao
Y:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(i == 5) != 0 {
		goto Z
	}
	by = aw
aa:
	g5 = m.G1
	if g5 == 0 {
		goto ab
	}
	bz = by
	bA = as
ac:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(i == 6) != 0 {
		goto ad
	}
c:
	ha = m.G1
	if ha == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
p:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 32
	dp = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	dr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(h)+16))
	du = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	C = dq
	c = dx
	aB = dr
	f = ds
	bB = dt
	bC = du
	bD = dv
	bE = dw
	goto q
a:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = v
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = u
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 32
	m.StepsLeft = b
	return
r:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	i = dE
	goto s
t:
	dG = m.G0
	bF = dG - 32
	m.G0 = bF
	bG = *(*int32)(unsafe.Add(a, uint32(C)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+40))
	aC = bG
	g = bF
	X = base.B2i32(uint32(bH) <= uint32(bG))
	aD = bH
	goto u
v:
	bI = dH
	goto w
y:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	n = dJ - 9
	goto z
A:
	switch n {
	case 0, 23:
		aP = l
		aQ = D
		aR = E
		J = F
		goto M
	default:
	case 26:
		e = l
		d = D
		aS = E
		ai = n
		aj = F
		goto j
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l)+256))
	w = dL
	goto B
C:
	bL = 0
	dN = m.G1
	if dN == 2 {
		goto ag
	}
	Y = 16859005
	aF = 43
	bM = bL
ah:
	dV = m.G1
	if dV == 2 {
		goto ai
	}
	bN = bL
aj:
	d2 = m.G1
	if d2 == 0 {
		goto ak
	}
	aG = bM
al:
	d4 = m.G1
	bO = 0
	if base.B2i32(d4 == bO)|base.B2i32(bN == bO) != 0 {
		goto am
	}
	bP = Y
an:
	d7 = m.G1
	if d7 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eh = m.G1
	if eh == 1 {
		o = l
		p = c
		q = D
		r = f
		s = w
		t = n
		u = F
		v = 0
		goto a
	}
	G = bQ
	goto D
ag:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	dT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	Y = dS
	aF = dT
	bM = dU
	goto ah
ap:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = Y
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aG
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	bQ = 0
	goto k
ai:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bN = d1
	goto aj
ak:
	d3 = *(*int32)(unsafe.Add(a, _consts[4]))
	aG = d3
	goto al
am:
	m.StepsLeft = b - 1
	d5 = Fn5906(m, aG, Y, aF, 2)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto ap
	}
	bP = d5
	goto an
ao:
	bQ = bP
	goto k
E:
	if c&3 == 0 {
		x = c
		goto d
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ej == 0 {
		goto aq
	}
	Z = c + 1
	if Z&3 == 0 {
		x = Z
		goto d
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ek == 0 {
		H = Z
		goto e
	}
	aa = c + 2
	if aa&3 == 0 {
		x = aa
		goto d
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if el == 0 {
		H = aa
		goto e
	}
	bR = 3
	ab = c + bR
	if ab&bR == 0 {
		x = ab
		goto d
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if em == 0 {
		H = ab
		goto e
	}
	aI = c + 4
	if aI&3 != 0 {
		H = aI
		goto e
	}
	x = aI
d:
	bS = x - 5
	bT = x - 4
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 4
	bV = bS + bU
	aJ = bT + bU
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bX = -2139062144
	if (16843008-bW|bW)&bX == bX {
		bS = bV
		bT = aJ
		goto ar
	}
	bY = bV
	aK = aJ
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = 1
	b0 = bY + bZ
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if en != 0 {
		bY = b0
		aK = aK + bZ
		goto as
	}
	H = b0
e:
	b1 = H - c
at:
	eo = *(*int32)(unsafe.Add(a, uint32(l)+156))
	ac = eo
	I = b1
	goto F
aq:
	b1 = 0
	goto at
G:
	b2 = 0
	eq = m.G1
	if eq == 2 {
		goto au
	}
	ae = c
	aL = I
	aM = ac
	b3 = b2
av:
	ez = m.G1
	if ez == 2 {
		goto aw
	}
	b4 = b2
ax:
	eG = m.G1
	if eG == 0 {
		goto ay
	}
	aN = b3
az:
	eI = m.G1
	b5 = 0
	if base.B2i32(eI == b5)|base.B2i32(b4 == b5) != 0 {
		goto aA
	}
	b6 = ae
aB:
	eL = m.G1
	if eL == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b8 = 1
	eV = m.G1
	if eV == b8 {
		o = ac
		p = c
		q = I
		r = f
		s = w
		t = n
		u = G
		v = b8
		goto a
	}
	aO = b7
	goto H
au:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 16
	eu = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(ad)))
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = ev
	aL = ew
	aM = ex
	b3 = ey
	goto av
aD:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aN
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 16
	b7 = 0
	goto l
aw:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b4 = eF
	goto ax
ay:
	eH = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = eH
	goto az
aA:
	m.StepsLeft = b - 1
	eJ = Fn5881(m, aN, ae, aL, aM)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		goto aD
	}
	b6 = eJ
	goto aB
aC:
	b7 = b6
	goto l
I:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	eX = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = eX
	goto J
K:
	b9 = 2
	m.StepsLeft = b - 1
	eZ = Fn6978(m, w, ag, b9, g)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		o = ag
		p = c
		q = I
		r = f
		s = w
		t = n
		u = G
		v = b9
		goto a
	}
	ca = eZ
	goto L
N:
	ah = aR + 1
	cb = base.B2i32(J != ah)
	if J != ah {
		l = aP
		D = aQ
		E = ah
		bJ = cb
		F = J
		goto x
	}
	cc = ah
	cd = cb
	goto O
P:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch e4 - 69 {
	case 0, 32:
		goto aE
	default:
		j = f
	case 7, 39:
		goto aF
	case 9, 41:
		goto aG
	}
b:
	ff = *(*int32)(unsafe.Add(a, uint32(e)+256))
	bh = j
	y = ff
	goto Q
aE:
	cs = f - 17
	switch cs {
	case 0:
		goto aH
	default:
		j = cs
		goto b
	case 6:
		goto aI
	}
aF:
	e8 = base.B2i32(f != 7)
	if f != 7 {
		j = e8
		goto b
	}
	aZ = d
	a0 = 16837396
	cl = 7
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if O != 0 {
		goto aK
	}
	cm = 0
aL:
	if cm == 0 {
		goto aM
	}
	if uint32((N-65)&255) < 26 {
		goto aN
	}
	a1 = N
aO:
	if uint32((O-65)&255) < 26 {
		goto aP
	}
	a2 = O
aQ:
	if a1 == a2&255 {
		goto aR
	}
	if base.I32_extend8_s(a2) < base.I32_extend8_s(a1) {
		goto aS
	}
	cq = -1
aT:
	cr = cq
aU:
	a4 = cr
aV:
	if a4 != 0 {
		j = a4
		goto b
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	fa = e9&65507 | 4
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(fa)
	goto c
aG:
	e5 = base.B2i32(f != 4)
	if f != 4 {
		j = e5
		goto b
	}
	aT = d
	aU = 16858666
	ce = 4
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if L != 0 {
		goto aX
	}
	cf = 0
aY:
	if cf == 0 {
		goto aZ
	}
	if uint32((K-65)&255) < 26 {
		goto a0
	}
	aV = K
a1:
	if uint32((L-65)&255) < 26 {
		goto a2
	}
	aW = L
a3:
	if aV == aW&255 {
		goto a4
	}
	if base.I32_extend8_s(aW) < base.I32_extend8_s(aV) {
		goto a5
	}
	cj = -1
a6:
	ck = cj
a7:
	aY = ck
a8:
	if aY != 0 {
		j = aY
		goto b
	}
	e6 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	e7 = e6 & 65507
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(e7)
	goto c
aX:
	cf = K
	goto aY
aZ:
	if L&255 != 0 {
		goto a9
	}
	cg = 0
ba:
	if K != 0 {
		goto bb
	}
	ch = cg
bc:
	aY = ch
	goto a8
a9:
	cg = -1
	goto ba
bb:
	ch = 1
	goto bc
a0:
	aV = K | 32
	goto a1
a2:
	aW = L | 32
	goto a3
a4:
	aX = 1
	ci = ce - aX
	if ci == 0 {
		ck = 0
		goto a7
	}
	aT = aT + aX
	aU = aU + aX
	ce = ci
	goto aW
a5:
	cj = 1
	goto a6
aK:
	cm = N
	goto aL
aM:
	if O&255 != 0 {
		goto bd
	}
	cn = 0
be:
	if N != 0 {
		goto bf
	}
	co = cn
bg:
	a4 = co
	goto aV
bd:
	cn = -1
	goto be
bf:
	co = 1
	goto bg
aN:
	a1 = N | 32
	goto aO
aP:
	a2 = O | 32
	goto aQ
aR:
	a3 = 1
	cp = cl - a3
	if cp == 0 {
		cr = 0
		goto aU
	}
	aZ = aZ + a3
	a0 = a0 + a3
	cl = cp
	goto aJ
aS:
	cq = 1
	goto aT
aI:
	bb = d
	bc = 16846139
	cA = 23
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if S != 0 {
		goto bi
	}
	cB = 0
bj:
	if cB == 0 {
		goto bk
	}
	if uint32((R-65)&255) < 26 {
		goto bl
	}
	bd = R
bm:
	if uint32((S-65)&255) < 26 {
		goto bn
	}
	be = S
bo:
	if bd == be&255 {
		goto bp
	}
	if base.I32_extend8_s(be) < base.I32_extend8_s(bd) {
		goto bq
	}
	cF = -1
br:
	cG = cF
bs:
	bg = cG
bt:
	if bg != 0 {
		j = bg
		goto b
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	fe = fd&65507 | 12
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(fe)
	goto c
aH:
	a5 = d
	a6 = 16779279
	ct = 17
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if Q != 0 {
		goto bv
	}
	cu = 0
bw:
	if cu == 0 {
		goto bx
	}
	if uint32((P-65)&255) < 26 {
		goto by
	}
	a7 = P
bz:
	if uint32((Q-65)&255) < 26 {
		goto bA
	}
	a8 = Q
bB:
	if a7 == a8&255 {
		goto bC
	}
	if base.I32_extend8_s(a8) < base.I32_extend8_s(a7) {
		goto bD
	}
	cy = -1
bE:
	cz = cy
bF:
	ba = cz
bG:
	if ba != 0 {
		j = ba
		goto b
	}
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(e)+240)))
	fc = fb&65507 | 8
	*(*uint16)(unsafe.Add(a, uint32(e)+240)) = uint16(fc)
	goto c
bv:
	cu = P
	goto bw
bx:
	if Q&255 != 0 {
		goto bH
	}
	cv = 0
bI:
	if P != 0 {
		goto bJ
	}
	cw = cv
bK:
	ba = cw
	goto bG
bH:
	cv = -1
	goto bI
bJ:
	cw = 1
	goto bK
by:
	a7 = P | 32
	goto bz
bA:
	a8 = Q | 32
	goto bB
bC:
	a9 = 1
	cx = ct - a9
	if cx == 0 {
		cz = 0
		goto bF
	}
	a5 = a5 + a9
	a6 = a6 + a9
	ct = cx
	goto bu
bD:
	cy = 1
	goto bE
bi:
	cB = R
	goto bj
bk:
	if S&255 != 0 {
		goto bL
	}
	cC = 0
bM:
	if R != 0 {
		goto bN
	}
	cD = cC
bO:
	bg = cD
	goto bt
bL:
	cC = -1
	goto bM
bN:
	cD = 1
	goto bO
bl:
	bd = R | 32
	goto bm
bn:
	be = S | 32
	goto bo
bp:
	bf = 1
	cE = cA - bf
	if cE == 0 {
		cG = 0
		goto bs
	}
	bb = bb + bf
	bc = bc + bf
	cA = cE
	goto bh
bq:
	cF = 1
	goto br
R:
	cH = 0
	fh = m.G1
	if fh == 2 {
		goto bP
	}
	ak = 16807773
	bj = 24
	cI = cH
bQ:
	fp = m.G1
	if fp == 2 {
		goto bR
	}
	cJ = cH
bS:
	fw = m.G1
	if fw == 0 {
		goto bT
	}
	bk = cI
bU:
	fy = m.G1
	cK = 0
	if base.B2i32(fy == cK)|base.B2i32(cJ == cK) != 0 {
		goto bV
	}
	cL = ak
bW:
	fB = m.G1
	if fB == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fL = m.G1
	if fL == 1 {
		o = e
		p = c
		q = d
		r = bh
		s = y
		t = ai
		u = aj
		v = 3
		goto a
	}
	T = cM
	goto S
bP:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(bi)))
	fn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ak = fm
	bj = fn
	cI = fo
	goto bQ
bY:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ak
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	cM = 0
	goto m
bR:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cJ = fv
	goto bS
bT:
	fx = *(*int32)(unsafe.Add(a, _consts[4]))
	bk = fx
	goto bU
bV:
	m.StepsLeft = b - 1
	fz = Fn5906(m, bk, ak, bj, 2)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == 1 {
		goto bY
	}
	cL = fz
	goto bW
bX:
	cM = cL
	goto m
T:
	if c&3 == 0 {
		z = c
		goto f
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if fN == 0 {
		goto bZ
	}
	al = c + 1
	if al&3 == 0 {
		z = al
		goto f
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if fO == 0 {
		U = al
		goto g
	}
	am = c + 2
	if am&3 == 0 {
		z = am
		goto f
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if fP == 0 {
		U = am
		goto g
	}
	cN = 3
	an = c + cN
	if an&cN == 0 {
		z = an
		goto f
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if fQ == 0 {
		U = an
		goto g
	}
	bm = c + 4
	if bm&3 != 0 {
		U = bm
		goto g
	}
	z = bm
f:
	cO = z - 5
	cP = z - 4
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = 4
	cR = cO + cQ
	bn = cP + cQ
	cS = *(*int32)(unsafe.Add(a, uint32(bn)))
	cT = -2139062144
	if (16843008-cS|cS)&cT == cT {
		cO = cR
		cP = bn
		goto b0
	}
	cU = cR
	bo = bn
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = 1
	cW = cU + cV
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if fR != 0 {
		cU = cW
		bo = bo + cV
		goto b1
	}
	U = cW
g:
	cX = U - c
b2:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+156))
	ao = cX
	V = fS
	goto U
bZ:
	cX = 0
	goto b2
V:
	cY = 0
	fU = m.G1
	if fU == 2 {
		goto b3
	}
	aq = c
	bp = ao
	bq = V
	cZ = cY
b4:
	f3 = m.G1
	if f3 == 2 {
		goto b5
	}
	c0 = cY
b6:
	ga = m.G1
	if ga == 0 {
		goto b7
	}
	br = cZ
b8:
	gc = m.G1
	c1 = 0
	if base.B2i32(gc == c1)|base.B2i32(c0 == c1) != 0 {
		goto b9
	}
	c2 = aq
ca:
	gf = m.G1
	if gf == 0 {
		goto cb
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gq = m.G1
	if gq == 1 {
		o = e
		p = c
		q = d
		r = ao
		s = y
		t = V
		u = T
		v = 4
		goto a
	}
	as = c3
	goto W
b3:
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX - 16
	fY = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fY)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	aq = fZ
	bp = f0
	bq = f1
	cZ = f2
	goto b4
cc:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = br
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	c3 = 0
	goto n
b5:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	c0 = f9
	goto b6
b7:
	gb = *(*int32)(unsafe.Add(a, _consts[4]))
	br = gb
	goto b8
b9:
	m.StepsLeft = b - 1
	gd = Fn5881(m, br, aq, bp, bq)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto cc
	}
	c2 = gd
	goto ca
cb:
	c3 = c2
	goto n
X:
	if d&3 == 0 {
		A = d
		goto h
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gs == 0 {
		goto cd
	}
	at = d + 1
	if at&3 == 0 {
		A = at
		goto h
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if gt == 0 {
		W = at
		goto i
	}
	au = d + 2
	if au&3 == 0 {
		A = au
		goto h
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gu == 0 {
		W = au
		goto i
	}
	c4 = 3
	av = d + c4
	if av&c4 == 0 {
		A = av
		goto h
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if gv == 0 {
		W = av
		goto i
	}
	bs = d + 4
	if bs&3 != 0 {
		W = bs
		goto i
	}
	A = bs
h:
	c5 = A - 5
	c6 = A - 4
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = 4
	c8 = c5 + c7
	bt = c6 + c7
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	da = -2139062144
	if (16843008-c9|c9)&da == da {
		c5 = c8
		c6 = bt
		goto ce
	}
	db = c8
	bu = bt
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = 1
	dd = db + dc
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gw != 0 {
		db = dd
		bu = bu + dc
		goto cf
	}
	W = dd
i:
	de = W - d
cg:
	gx = *(*int32)(unsafe.Add(a, uint32(e)+156))
	aw = gx
	ax = de
	goto Y
cd:
	de = 0
	goto cg
Z:
	df = 0
	gz = m.G1
	if gz == 2 {
		goto ch
	}
	az = d
	bv = ax
	bw = aw
	dg = df
ci:
	gI = m.G1
	if gI == 2 {
		goto cj
	}
	dh = df
ck:
	gP = m.G1
	if gP == 0 {
		goto cl
	}
	bx = dg
cm:
	gR = m.G1
	di = 0
	if base.B2i32(gR == di)|base.B2i32(dh == di) != 0 {
		goto cn
	}
	dj = az
co:
	gU = m.G1
	if gU == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g4 = m.G1
	if g4 == 1 {
		o = aw
		p = as
		q = d
		r = ax
		s = y
		t = V
		u = T
		v = 5
		goto a
	}
	by = dk
	goto aa
ch:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 16
	gD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	gF = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	az = gE
	bv = gF
	bw = gG
	dg = gH
	goto ci
cq:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bx
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	dk = 0
	goto o
cj:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	dh = gO
	goto ck
cl:
	gQ = *(*int32)(unsafe.Add(a, _consts[4]))
	bx = gQ
	goto cm
cn:
	m.StepsLeft = b - 1
	gS = Fn5881(m, bx, az, bv, bw)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		goto cq
	}
	dj = gS
	goto co
cp:
	dk = dj
	goto o
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = T
	g6 = *(*int32)(unsafe.Add(a, _consts[5]))
	bz = g6
	bA = g + 16
	goto ac
ad:
	m.StepsLeft = b - 1
	g8 = Fn6978(m, y, bz, 3, bA)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		o = bz
		p = bA
		q = d
		r = ax
		s = y
		t = V
		u = T
		v = 6
		goto a
	}
	goto c
ae:
	m.G0 = g + 32
	goto af
}
func Fn969(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aF, b, aG, aH, o, h, s, d, Z, aa, ab, ac, aI, E, u, p int32
	var aJ, F, ad, G, aK, aL, i, aM, aN, aO, aP, aQ, aR, aS, aT, j int32
	var v, H, I, ae, aU, aV, aW, af, ag, ah, aX, ai, aY, e, aZ, a0 int32
	var aj, ak, J, al, a1, a2, am, a3, a4, K, t, L, w, N, an, x int32
	var ao, y, O, P, ap, Q, aq, z, ar, R, S, as, T, at, A, a5 int32
	var a6, f, au, a7, k, q, B, U, C, r, a8, V, av, W, a9, ba int32
	var l, bb, bc, bd, be, bf, bg, bh, bi, n, D, X, Y, aw, bj, bk int32
	var bl, ax, ay, az, bm, aA, bn, g, bo, aB int32
	var aC, aD, bp, bq, br, bs, bt, bu, bv, aE, bw, bx, by, bz, bA, bB int64
	aF = m.G0
	b = aF - 80
	m.G0 = b
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if aG != 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if aH < 0 {
		goto d
	}
	o = l0 + 144
	h = l0 + 136
	s = l0 + 140
	d = l0 + 148
	Z = l0 + 112
	aa = b + 52
i:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(aa))) = aD
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == aI {
		goto j
	}
	e = ac
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+148)) = e + 40
	bp = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = bs
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(e))) = 9
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	aj = a0 - 4
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = ak
	if 0 <= ak {
		goto i
	}
d:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+188))
	al = J - 24
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J-20)))
	if a2 == 0 {
		goto e
	}
	am = J - 12
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	bt = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780133
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16944918
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = bu
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = a4
f:
	aB = 0
l:
	m.G0 = b + 80
	m.StepsLeft = c
	return aB
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
j:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != aJ {
		j = E
		v = p
		H = u
		goto g
	}
	if E != u {
		j = E
		v = p
		H = u
		goto g
	}
	F = 1
	ad = (u - p) << (uint(F) % 32)
	if uint32(ad) <= uint32(F) {
		goto n
	}
	G = ad
o:
	if p != 0 {
		goto p
	}
	m.StepsLeft = c - 1
	aL = Fn8209(m, G)
	a = m.M
	c = m.StepsLeft
	i = aL
q:
	if i == 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i + (aM - aN)
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i + (aO - aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i + (aQ-aR)<<1
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	j = aS
	v = i
	H = aT
g:
	if j == H {
		goto s
	}
t:
	ai = 1
u:
	if ai == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	e = aY
	goto k
n:
	G = F
	goto o
p:
	m.StepsLeft = c - 1
	aK = Fn8212(m, p, G)
	a = m.M
	c = m.StepsLeft
	i = aK
	goto q
r:
	ai = 0
	goto u
s:
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if j == I {
		goto v
	}
	ae = j - I
	if ae != 0 {
		goto w
	}
x:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	af = aV
	ag = aU
	ah = aW
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = ah - af + ag
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	goto t
v:
	af = j
	ag = v
	ah = j
	goto y
w:
	base.MemoryCopy(m, v, I, ae)
	goto x
e:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = K
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = K
	t = 1
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + t
	w = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + t
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
	an = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if K <= base.I32_extend8_s(x) {
		y = t
		goto a
	}
	if x&224 == 192 {
		y = 2
		goto a
	}
	if x&240 == 224 {
		y = 3
		goto a
	}
	if x&248 == 240 {
		goto z
	}
	ao = 0
A:
	y = ao
a:
	O = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + O
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + O
	P = an + y
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - O
	ap = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	if 0 <= ap {
		z = t
		goto b
	}
	Q = ap & 255
	if Q&224 == 192 {
		z = 2
		goto b
	}
	if Q&240 == 224 {
		z = 3
		goto b
	}
	if Q&248 == 240 {
		goto B
	}
	aq = 0
C:
	z = aq
b:
	ar = l0 + 112
	R = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = w + R
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = L + R
	S = P + z
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = N - R
	as = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	if 0 <= as {
		A = 1
		goto c
	}
	T = as & 255
	if T&224 == 192 {
		A = 2
		goto c
	}
	if T&240 == 224 {
		A = 3
		goto c
	}
	if T&248 == 240 {
		goto D
	}
	at = 0
E:
	A = at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = A + S
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	bw = *(*int64)(unsafe.Add(a, uint32(ar)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bw
	a6 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	bx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = bx
	f = l0 + 148
	au = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if au == a7 {
		goto F
	}
	g = au
G:
	*(*int32)(unsafe.Add(a, uint32(f))) = g + 40
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	by = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = bB
	bo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bo
	aB = 1
	goto l
z:
	ao = 4
	goto A
B:
	aq = 4
	goto C
D:
	at = 4
	goto E
H:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto f
F:
	k = l0 + 136
	q = l0 + 144
	B = l0 + 140
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if r != a8 {
		n = U
		D = r
		X = C
		goto h
	}
	if U != C {
		n = U
		D = r
		X = C
		goto h
	}
	V = 1
	av = (C - r) << (uint(V) % 32)
	if uint32(av) <= uint32(V) {
		goto I
	}
	W = av
J:
	if r != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	ba = Fn8209(m, W)
	a = m.M
	c = m.StepsLeft
	l = ba
L:
	if l == 0 {
		goto M
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = l + (bb - bc)
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l + (bd - be)
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(B))) = l + (bf-bg)<<1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	n = bh
	D = l
	X = bi
h:
	if n == X {
		goto N
	}
O:
	aA = 1
P:
	if aA == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	g = bn
	goto G
I:
	W = V
	goto J
K:
	m.StepsLeft = c - 1
	a9 = Fn8212(m, r, W)
	a = m.M
	c = m.StepsLeft
	l = a9
	goto L
M:
	aA = 0
	goto P
N:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if n == Y {
		goto Q
	}
	aw = n - Y
	if aw != 0 {
		goto R
	}
S:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = bk
	ay = bj
	az = bl
T:
	*(*int32)(unsafe.Add(a, uint32(f))) = az - ax + ay
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	goto O
Q:
	ax = n
	ay = D
	az = n
	goto T
R:
	base.MemoryCopy(m, D, Y, aw)
	goto S
}
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var e, f, Q, bB, q, r, R, S, T, s, U, V, W, X, Y, t int32
	var d, bC, Z, bD, aa, bE, ab, bF, ac, bG, ad, bH, ae, bI, af, bJ int32
	var ag, bK, ah, bL, ai, bM, aj, bN, ak, bO, al, bP, am, bQ, an, bR int32
	var u, ao, ap, aq, l, n, ar, v, g, as, at, au, av, c, aw, ax int32
	var ay, bS, az, bT, aA, bU, aB, bV, aC, bW, aD, bX, aE, bY, aF, bZ int32
	var aG, b0, aH, b1, aI, b2, aJ, b3, aK, b4, aL, b5, aM, b6, aN, aO int32
	var b7, o, w, aP, aQ, p, x, j, y, z, aR, aS, aT, A, aU, aV int32
	var aW, B, aX, aY, b8, C, aZ, a0, a1, a2, D, E, a3, h, a4, a5 int32
	var b9, a6, ca, a7, cb, a8, cc, F, a9, ba, bb, k, G, bc, cd, bd int32
	var be, H, bf, bg, bh, I, bi, bj, ce, J, bk, bl, bm, bn, K, L int32
	var bo, i, bp, bq, cf, br, cg, bs, ch, bt, ci, N, bu, bv, bw, O int32
	var P, bx, cj, ck, by, bz, bA int32
	e = l0 & 65535
	f = int32(uint32(l0) >> 16)
	Q = 1
	if l2 == Q {
		goto e
	}
	if l1 != 0 {
		goto f
	}
	bA = Q
g:
	m.StepsLeft = b
	return bA
e:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	q = e + bB
	if 65520 < uint32(q) {
		goto h
	}
	r = q
i:
	R = r + f
	S = R << 16
	if 65520 < uint32(R) {
		goto j
	}
	T = S
k:
	m.StepsLeft = b
	return T | r
h:
	r = q - 65521
	goto i
j:
	T = S + 983040
	goto k
f:
	if 16 <= uint32(l2) {
		goto l
	}
	if l2 == 0 {
		k = e
		G = f
		goto b
	}
	aS = l2 & 3
	if aS == 0 {
		goto m
	}
	aT = l2
	A = l1
	aU = e
	aV = f
	aW = aS
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = 1
	aX = A + B
	aY = aT - B
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = aU + b8
	aZ = C + aV
	a0 = aW - B
	if a0 != 0 {
		aT = aY
		A = aX
		aU = C
		aV = aZ
		aW = a0
		goto n
	}
	a1 = aY
	a2 = aX
	D = C
	E = aZ
o:
	if uint32(l2) < 4 {
		k = D
		G = E
		goto b
	}
	a3 = a1
	h = a2
	a4 = D
	a5 = E
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	a6 = a4 + b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	a7 = a6 + ca
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	a8 = a7 + cb
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	F = a8 + cc
	a9 = F + (a8 + (a7 + (a5 + a6)))
	ba = 4
	bb = a3 - ba
	if bb != 0 {
		a3 = bb
		h = h + ba
		a4 = F
		a5 = a9
		goto p
	}
	k = F
	G = a9
b:
	bc = 65521
	cd = base.I32_rem_u_s(G, bc)
	if 65520 < uint32(k) {
		goto q
	}
	bd = k
r:
	m.StepsLeft = b
	return cd<<16 | bd
c:
	bA = bz<<16 | by
	goto g
a:
	bx = 65521
	cj = base.I32_rem_u_s(P, bx)
	ck = base.I32_rem_u_s(O, bx)
	by = ck
	bz = cj
	goto c
d:
	if uint32(j) < 4 {
		O = K
		P = L
		goto a
	}
	bo = bm
	i = bn
	bp = K
	bq = L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	br = bp + cf
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i+1))))
	bs = br + cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	bt = bs + ch
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	N = bt + ci
	bu = N + (bt + (bs + (bq + br)))
	bv = 4
	bw = bo - bv
	if bw != 0 {
		bo = bw
		i = i + bv
		bp = N
		bq = bu
		goto s
	}
	O = N
	P = bu
	goto a
t:
	be = j
	H = x
	bf = y
	bg = z
	bh = aR
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	bi = H + I
	bj = be - I
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	J = bf + ce
	bk = J + bg
	bl = bh - I
	if bl != 0 {
		be = bj
		H = bi
		bf = J
		bg = bk
		bh = bl
		goto u
	}
	bm = bj
	bn = bi
	K = J
	L = bk
	goto d
l:
	if 5552 <= uint32(l2) {
		goto v
	}
	as = l1
	at = l2
	au = e
	av = f
w:
	c = as
	aw = at
	ax = au
	ay = av
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = ax + bS
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aA = az + bT
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	aB = aA + bU
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	aC = aB + bV
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	aD = aC + bW
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	aE = aD + bX
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	aF = aE + bY
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	aG = aF + bZ
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	aH = aG + b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(c+9))))
	aI = aH + b1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	aJ = aI + b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aK = aJ + b3
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	aL = aK + b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c+13))))
	aM = aL + b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aN = aM + b6
	aO = 15
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c+aO))))
	o = aN + b7
	w = az + ay + aA + aB + aC + aD + aE + aF + aG + aH + aI + aJ + aK + aL + aM + aN + o
	aP = 16
	aQ = c + aP
	p = aw - aP
	if uint32(aO) < uint32(p) {
		c = aQ
		aw = p
		ax = o
		ay = w
		goto x
	}
	if p == 0 {
		O = o
		P = w
		goto a
	}
	x = aQ
	j = p
	y = o
	z = w
y:
	aR = j & 3
	if aR != 0 {
		goto t
	}
	bm = j
	bn = x
	K = y
	L = z
	goto d
v:
	s = l1
	U = l2
	V = e
	W = f
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = V
	Y = W
	t = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = s + t
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	Z = X + bC
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(d+1))))
	aa = Z + bD
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	ab = aa + bE
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	ac = ab + bF
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	ad = ac + bG
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	ae = ad + bH
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	af = ae + bI
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(d+7))))
	ag = af + bJ
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	ah = ag + bK
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(d+9))))
	ai = ah + bL
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(d+10))))
	aj = ai + bM
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	ak = aj + bN
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(d+12))))
	al = ak + bO
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(d+13))))
	am = al + bP
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+14))))
	an = am + bQ
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	u = an + bR
	ao = Z + Y + aa + ab + ac + ad + ae + af + ag + ah + ai + aj + ak + al + am + an + u
	ap = t + 16
	if ap != 5552 {
		X = u
		Y = ao
		t = ap
		goto A
	}
	aq = 65521
	l = base.I32_rem_u_s(ao, aq)
	n = base.I32_rem_u_s(u, aq)
	ar = 5552
	v = s + ar
	g = U - ar
	if 5551 < uint32(g) {
		s = v
		U = g
		V = n
		W = l
		goto z
	}
	if g == 0 {
		by = n
		bz = l
		goto c
	}
	if uint32(g) < 16 {
		x = v
		j = g
		y = n
		z = l
		goto y
	}
	as = v
	at = g
	au = n
	av = l
	goto w
m:
	a1 = l2
	a2 = l1
	D = e
	E = f
	goto o
q:
	bd = k - bc
	goto r
}
func Fn1440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, aY, aZ, a0, a1, a2, f, a3, a4, a5, a6, a7, a8, a9, ba, i int32
	var r, p, j, af, L, N, ag, bb, bc, bd, be, bf, bg, bh, q, bi int32
	var bj, O, ah, s, P, bk, ai, Q, bl, bm, bn, bo, bp, k, bq, br int32
	var bs, bt, bu, bv, R, t, u, v, aj, ak, bw, bx, by, bz, bA, bB int32
	var bC, S, bD, bE, T, al, bF, bG, bH, w, x, U, bI, am, an, bJ int32
	var bK, g, bL, bM, ao, y, z, V, bN, ap, aq, ar, bO, as, at, au int32
	var av, bP, aw, bQ, bR, ax, ay, az, aA, bS, bT, bU, bV, bW, bX, l int32
	var bY, bZ, b0, aB, b1, b, b2, aC, aD, W, aE, b3, X, aF, aG, b4 int32
	var b5, aH, A, B, n, b6, b7, aI, b8, b9, aJ, aK, C, Y, Z, ca int32
	var aL, cb, cc, cd, d, D, aa, ce, cf, cg, e, ch, aM, ab, ci, cj int32
	var ck, aN, ac, aO, aP, aQ, cl, aR, cm, aS, aT, cn, aU, co, cp, ad int32
	var ae, aV, cq, cr, cs, ct, aW, cu, aX, cv, E, F, G, H, I, J int32
	var K, cw, cx, cy, cz, cA, cB, h, cC, cD, cE int32
	o = 0
	aY = m.G1
	if aY == 2 {
		goto j
	}
	i = l0
	r = l1
	p = l2
	j = l3
	af = o
	L = o
	N = o
	ag = o
k:
	bb = m.G1
	if bb == 2 {
		goto l
	}
	q = o
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	s = af
	P = ag
o:
	bk = m.G1
	ai = 0
	if base.B2i32(bk == ai)|base.B2i32(q == ai) != 0 {
		goto p
	}
	b = r
q:
	b2 = m.G1
	if b2 == 0 {
		goto r
	}
	A = s
	B = L
	n = N
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	C = i
	Y = p
	Z = A
u:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	d = C
	D = Y
	aa = Z
y:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	e = aa
A:
	ch = m.G1
	if ch == 0 {
		goto B
	}
	ad = d
	ae = B
	aV = n
C:
	cq = m.G1
	if cq == 0 {
		goto D
	}
E:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
c:
	ct = m.G1
	if ct == 0 {
		goto G
	}
d:
	cv = m.G1
	if cv == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = a3
	r = ba
	p = a4
	j = a5
	af = a6
	L = a7
	N = a8
	ag = a9
	goto k
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = K
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = P
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 32
	m.StepsLeft = c
	return 0
l:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	q = bh
	goto m
n:
	bj = m.G0
	O = bj - 16
	m.G0 = O
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ah
	s = ah
	P = O
	goto o
p:
	Q = 0
	bl = m.G1
	if bl == 2 {
		goto I
	}
	R = s
	t = r
	u = 7
	v = 24
	aj = Q
	ak = Q
J:
	bw = m.G1
	if bw == 2 {
		goto K
	}
	S = Q
L:
	bD = m.G1
	if bD == 0 {
		goto M
	}
	w = R
	x = aj
	U = ak
N:
	bI = m.G1
	am = 0
	if base.B2i32(bI == am)|base.B2i32(S == am) != 0 {
		goto O
	}
	g = w
P:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto Q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if g&3 != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y&31 != 26 {
		goto e
	}
	if y&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y & -131078
	aq = y
	ar = ao
R:
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	as = aq
	at = ar
	au = base.B2i32(bO&64 == 0)
S:
	if au != 0 {
		goto T
	}
	av = 1
U:
	if av != 0 {
		goto V
	}
W:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b1 = m.G1
	if b1 == 1 {
		E = i
		F = r
		G = p
		H = s
		I = L
		J = N
		K = 0
		goto a
	}
	b = aB
	goto q
I:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 24
	bp = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	R = bq
	t = bv
	u = br
	v = bs
	aj = bt
	ak = bu
	goto J
h:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aA
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = U
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 24
	aB = 0
	goto g
K:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	S = bC
	goto L
M:
	bE = m.G0
	T = bE - 16
	m.G0 = T
	al = 12
	bF = *(*int32)(unsafe.Add(a, uint32(R+28)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+al)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+328)))
	w = bH
	x = T
	U = T + al
	goto N
O:
	an = 1
	m.StepsLeft = c - 1
	bJ = Fn2812(m, w, t, u, an, v, U)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == an {
		ax = w
		ay = u
		az = v
		aA = 0
		goto h
	}
	g = bJ
	goto P
Q:
	as = u
	at = v
	au = t
	goto S
e:
	z = int32(uint32(ao-12) >> 2)
	V = 127
	bN = base.B2i32(uint32(z) < uint32(V))
	if uint32(z) < uint32(V) {
		goto Y
	}
	ap = V
Z:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = ap<<19 | 1610612736
	aq = bN
	ar = z
	goto R
Y:
	ap = z
	goto Z
T:
	av = bL
	goto U
V:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(S == 1) != 0 {
		goto aa
	}
ab:
	goto W
aa:
	m.StepsLeft = c - 1
	Fn2813(m, g)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bQ = m.G1
	if bQ == aw {
		ax = g
		ay = as
		az = at
		aA = aw
		goto h
	}
	goto ab
X:
	m.G0 = x + 16
	aB = g
	goto g
r:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aC
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 0
	aD = b & 3
	if b == aC {
		goto b
	}
	if aD != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 26 {
		goto b
	}
	if W&127002 == 53274 {
		goto b
	}
	if W&131072 != 0 {
		goto ac
	}
	aE = 1610612736
ad:
	X = aE
ae:
	aF = 66584576
	aG = base.B2i32(X&aF == aF)
	if aG == 0 {
		goto af
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b4+16))))
	aH = b5 - 12
ag:
	A = base.B2i32(uint32(int32(uint32(aH)>>2)) < uint32(j))
	B = aG
	n = aD
	goto s
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = b3
	goto ae
ac:
	aE = 1879048193
	goto ad
af:
	aH = int32(uint32(X)>>17) & 508
	goto ag
t:
	if A != 0 {
		d = i
		D = p
		aa = A
		goto y
	}
	if b == 0 {
		goto i
	}
	if n != 0 {
		goto i
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7 | 8192
i:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	b8 = base.B2i32(aI&32 == 0)
	if aI&32 == 0 {
		goto ah
	}
	aJ = i + 12
ai:
	aK = p << 2
	C = aJ + aK
	Y = aK
	Z = b8
	goto u
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aJ = b9
	goto ai
v:
	m.StepsLeft = c - 1
	Fn1418(m, b, 0, j, C, b)
	a = m.M
	c = m.StepsLeft
	aL = 1
	cb = m.G1
	if cb == aL {
		E = C
		F = b
		G = Y
		H = Z
		I = B
		J = n
		K = aL
		goto a
	}
	goto w
x:
	cd = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cd&-4161537 | j<<15
	goto d
z:
	m.StepsLeft = c - 1
	cf = Fn1434(m, d)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		E = d
		F = b
		G = D
		H = aa
		I = B
		J = n
		K = 2
		goto a
	}
	e = cf
	goto A
B:
	aM = 0
	ab = base.B2i32(n == aM) & base.B2i32(b != aM)
	if ab != 0 {
		goto aj
	}
ak:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if cj&32 != 0 {
		goto al
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aN = ck
am:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aN
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	aO = 8192
	aP = ac & aO
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ&aO != 0 {
		goto an
	}
	if aP != 0 {
		goto ao
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aS = cm
ap:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aS
aq:
	aT = e & 3
	if e == 0 {
		goto f
	}
	if aT != 0 {
		goto f
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if cn&8 != 0 {
		goto f
	}
	aU = e + 16
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = co + 1
f:
	if ab != 0 {
		goto ar
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	ad = aT
	ae = base.B2i32(e == 0)
	aV = ab
	goto C
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = ci & -4169729
	goto ak
al:
	aN = d + 12
	goto am
an:
	if aP != 0 {
		goto at
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aR = cl
au:
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ&-4161537 | aR<<15
	goto aq
at:
	aR = int32(uint32(ac)>>15) & 127
	goto au
ao:
	aS = int32(uint32(ac)>>15) & 127
	goto ap
ar:
	cp = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cp | 4096
	goto as
D:
	if ae != 0 {
		goto c
	}
	if ad != 0 {
		goto c
	}
	goto E
F:
	m.StepsLeft = c - 1
	Fn2819(m, b, e)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		E = ad
		F = b
		G = D
		H = e
		I = ae
		J = aV
		K = 3
		goto a
	}
	goto c
G:
	aW = b + 20
	cu = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cu + D<<2
	aX = *(*int32)(unsafe.Add(a, uint32(b)))
	if aX&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aX&-4161537 | j<<15
	goto d
H:
	m.G0 = P + 16
	m.StepsLeft = c
	return b
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aN, aO, aP, aQ, aR, r, aS, aT, aU, aV, aW, aX, aY, n, c int32
	var d, au, z, av, e, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, aw int32
	var u, s, a8, aj, ak, O, al, a9, ax, am, ba, ay, bb, bc, az, P int32
	var v, A, bd, Q, be, bf, bg, aA, bh, aB, w, bi, aC, B, x, bj int32
	var bk, bl, bm, aD, C, bn, bo, R, bp, bq, br, an, bs, aE, S, o int32
	var D, bt, T, bu, bv, E, F, bw, bx, by, aF, G, bz, aG, bA, aH int32
	var U, p, q, bB, aI, bC, bD, ao, bE, V, bF, bG, bH, bI, H, W int32
	var I, bJ, bK, bL, ap, bM, aJ, J, K, bN, aK, L, aL, bO, bP, bQ int32
	var bR, aM, X, bS, bT, Y, bU, bV, Z, N, aa, ab, ac, bW, ad, aq int32
	var ar, as, at, bX, bY, bZ, ae, af, ag, ah, ai, b0, b1, b2, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, t, b9, ca, cb int32
	y = 0
	aN = m.G1
	if aN == 2 {
		goto d
	}
	n = l0
	c = l1
	d = l2
	au = y
	z = y
	av = y
	e = y
e:
	aZ = m.G1
	if aZ == 2 {
		goto f
	}
	f = y
g:
	a6 = m.G1
	if a6 == 0 {
		goto h
	}
	u = au
	s = av
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	O = u
	al = z
k:
	a9 = m.G1
	if O != 0 {
		goto l
	}
	ax = 1
m:
	am = 0
	ba = m.G1
	if base.B2i32(ba == am)|base.B2i32(f == am) != 0 {
		goto n
	}
	ay = am
o:
	if ay != 0 {
		goto p
	}
q:
	bc = m.G1
	if bc == 0 {
		goto r
	}
	P = n
	v = O
	A = al
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	Q = P
u:
	be = m.G1
	if be|Q != 0 {
		goto v
	}
	w = v >> 1
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	B = v
	x = A
y:
	bj = m.G1
	if bj|x == 0 {
		C = B >> 1
		goto z
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	aD = B
B:
	C = aD
z:
	bn = m.G1
	if bn == 0 {
		goto C
	}
	R = c
D:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	an = R
F:
	bs = m.G1
	if bs == 0 {
		Z = w
		N = an
		aa = C
		ab = x
		ac = e
		goto b
	}
	aE = w
	S = an
	o = C
	D = x
G:
	bt = m.G1
	if bt != 0 {
		goto H
	}
	T = base.B2i32(D == 0)
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	E = T
	F = S
K:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	by = m.G1
	if by == 0 {
		Z = E
		N = F
		aa = o
		ab = D
		ac = e
		goto b
	}
	aF = E
	G = F
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	U = aF
	p = D
	q = e
P:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	ao = U
R:
	bE = m.G1
	if bE != 0 {
		goto S
	}
	V = base.B2i32(ao == 0)
T:
	bF = m.G1
	if bF == 0 {
		goto U
	}
	H = V
	W = G
	I = o
V:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
	ap = W
X:
	bM = m.G1
	if bM == 0 {
		Z = H
		N = ap
		aa = I
		ab = p
		ac = q
		goto b
	}
	aJ = H
	J = ap
	K = I
Y:
	bN = m.G1
	if bN != 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(J)))
	L = aK
	aL = base.B2i32(aK&1 == 0)
aa:
	bO = m.G1
	if aL|bO == 0 {
		goto ab
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(f == 7) != 0 {
		goto ac
	}
	aM = L
ad:
	X = aM
ae:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	Y = J
ag:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 8) != 0 {
		goto ah
	}
ai:
	Z = X
	N = Y
	aa = K
	ab = p
	ac = q
b:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	ad = Z
	aq = N
	ar = aa
	as = ab
	at = ac
ak:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	ae = ad
	af = aq
	ag = ar
	ah = as
	ai = at
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	n = aS
	c = aY
	d = aT
	au = aU
	z = aV
	av = aW
	e = aX
	goto e
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = l
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto g
h:
	a7 = m.G0
	aw = a7 - 16
	m.G0 = aw
	u = base.B2i32(uint32(n-4) <= 4294967293)
	s = aw
	goto i
j:
	if u != 0 {
		ad = n
		aq = c
		ar = u
		as = z
		at = e
		goto ak
	}
	if d == 0 {
		ae = n
		af = c
		ag = u
		ah = z
		ai = e
		goto c
	}
	if d&3 != 0 {
		ae = n
		af = c
		ag = u
		ah = z
		ai = e
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = aj & 2048
	if ak != 0 {
		ae = n
		af = c
		ag = aj
		ah = ak
		ai = e
		goto c
	}
	O = base.B2i32(aj&16415 != 16389)
	al = ak
	goto k
l:
	ax = a9
	goto m
n:
	ay = ax
	goto o
p:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		g = n
		h = c
		i = O
		j = al
		k = e
		l = 0
		goto a
	}
	goto q
r:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	P = base.B2i32(n != 3)
	v = az
	A = az & 1
	goto s
t:
	if P != 0 {
		aE = P
		S = c
		o = v
		D = A
		goto G
	}
	Q = base.B2i32(A == 0)
	goto u
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(f == 1) != 0 {
		goto ar
	}
	aB = Q
as:
	w = aB
	goto w
ar:
	m.StepsLeft = b - 1
	bg = Fn4254(m, v)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bh = m.G1
	if bh == aA {
		g = Q
		h = c
		i = v
		j = A
		k = e
		l = aA
		goto a
	}
	aB = bg
	goto as
x:
	aC = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = aC
	x = base.B2i32(aC&1 == 0)
	goto y
A:
	m.StepsLeft = b - 1
	bl = Fn4254(m, B)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		g = w
		h = c
		i = B
		j = x
		k = e
		l = 2
		goto a
	}
	aD = bl
	goto B
C:
	bo = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = bo
	goto D
E:
	m.StepsLeft = b - 1
	bq = Fn1571(m, d, w, C, R)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		g = w
		h = R
		i = C
		j = x
		k = e
		l = 3
		goto a
	}
	an = bq
	goto F
H:
	T = aE
	goto I
J:
	if T != 0 {
		aF = T
		G = S
		goto N
	}
	bv = *(*int32)(unsafe.Add(a, uint32(S+4)))
	E = o >> 1
	F = bv
	goto K
L:
	m.StepsLeft = b - 1
	Fn1426(m, d, E, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		g = E
		h = F
		i = o
		j = D
		k = e
		l = 4
		goto a
	}
	goto M
O:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if aG&8192 != 0 {
		goto at
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aH = bA
au:
	U = aH
	p = s + 12
	q = s + 8
	goto P
at:
	aH = int32(uint32(aG)>>15) & 127
	goto au
Q:
	aI = 1
	m.StepsLeft = b - 1
	bC = Fn5173(m, o, p, q, U, aI)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == aI {
		g = U
		h = G
		i = o
		j = p
		k = q
		l = 5
		goto a
	}
	ao = bC
	goto R
S:
	V = ao
	goto T
U:
	if V != 0 {
		aJ = V
		J = G
		K = o
		goto Y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(G+4)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	H = bI
	W = bH
	I = bG
	goto V
W:
	m.StepsLeft = b - 1
	bK = Fn1571(m, d, H, I, W)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		g = H
		h = W
		i = I
		j = p
		k = q
		l = 6
		goto a
	}
	ap = bK
	goto X
Z:
	L = aJ
	aL = K
	goto aa
ab:
	X = L >> 1
	goto ae
ac:
	m.StepsLeft = b - 1
	bQ = Fn4254(m, L)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		g = L
		h = J
		i = K
		j = p
		k = q
		l = 7
		goto a
	}
	aM = bQ
	goto ad
af:
	bT = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Y = bT
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1426(m, d, X, Y)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = X
		h = Y
		i = K
		j = p
		k = q
		l = 8
		goto a
	}
	goto ai
aj:
	m.G0 = s + 16
	m.StepsLeft = b
	return N
al:
	m.StepsLeft = b - 1
	Fn6954(m, ad, 2, 3)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = ad
		h = aq
		i = ar
		j = as
		k = at
		l = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = ae
		h = af
		i = ag
		j = ah
		k = ai
		l = 10
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cm, cn, co, cp, cq, v, cr, cs, ct, cu, cv, cw, f, C, aA int32
	var bp, bq, aB, cx, cy, cz, cA, cB, cC, cD, d, cE, cF, br, ab, K int32
	var cG, bs, bt, cH, ac, L, w, cI, bu, aC, cJ, cK, q, cL, aD, bv int32
	var cM, bw, ad, cN, bx, c, x, g, cO, e, cP, cQ, y, cR, by, cS int32
	var bz, cT, cU, cV, N, bA, cW, O, cX, cY, cZ, c0, c1, P, c2, c3 int32
	var c4, c5, c6, Q, D, bB, bC, aE, c7, c8, c9, da, db, dc, dd, ae int32
	var de, df, bD, dg, dh, aF, r, di, af, dj, bE, dk, dl, ag, dm, dn int32
	var ah, do, dp, bF, dq, aG, dr, ds, dt, aH, aI, aJ, du, bG, dv, dw int32
	var dx, aK, aL, aM, aN, aO, dy, dz, dA, dB, dC, dD, R, dE, dF, dG int32
	var dH, dI, bH, bI, aP, dJ, ai, dK, dL, dM, dN, dO, aj, dP, dQ, dR int32
	var bJ, bK, bL, dS, dT, dU, dV, dW, dX, dY, aQ, dZ, d0, aR, bM, d1 int32
	var ak, al, aS, d2, bN, d3, d4, s, d5, aT, d6, d7, d8, bO, d9, ea int32
	var bP, bQ, bR, eb, ec, ed, ee, ef, eg, am, eh, ei, ej, bS, ek, an int32
	var el, bT, em, en, eo, ep, eq, ao, er, es, et, aU, aV, bU, eu, ev int32
	var ew, ex, ey, ez, eA, aW, eB, eC, aX, bV, bW, eD, ap, aq, aY, eE int32
	var bX, eF, eG, t, eH, aZ, eI, eJ, eK, bY, eL, eM, bZ, b0, b1, eN int32
	var eO, eP, eQ, eR, eS, ar, eT, eU, eV, b2, eW, a0, eX, S, u, eY int32
	var a1, T, eZ, e0, e1, a2, e2, b3, a3, e3, e4, e5, as, e6, e7, e8 int32
	var a4, e9, E, F, G, fa, b4, fb, fc, fd, fe, ff, at, fg, fh, fi int32
	var fj, a5, a6, a7, b5, fk, fl, fm, fn, fo, fp, fq, a8, fr, fs, H int32
	var au, av, z, ft, b6, fu, fv, fw, fx, a9, fy, ba, fz, fA, b7, fB int32
	var b8, b9, fC, fD, fE, fF, fG, fH, aw, fI, fJ, fK, ca, fL, bb, fM int32
	var bc, bd, be, fN, cb, fO, fP, fQ, fR, fS, fT, fU, cc, fV, fW, fX int32
	var fY, fZ, f0, f1, cd, f2, f3, bf, f4, ce, cf, f5, f6, f7, f8, f9 int32
	var ga, gb, cg, gc, gd, ge, gf, gg, gh, gi, I, A, ax, U, V, gj int32
	var ay, gk, gl, gm, gn, bg, gp, gq, gr, ch, az, gs, h, i, j, k int32
	var l, n, gt, gu, gv, gw, gx, gy, B, gz, gA, gB int32
	var gC, p, gD, J, ci, cj, W, gE, bh, gF, ck, bi, bj, bk, bl, cl float64
	var bm, bn, gG, X, Y, bo, Z, o float64
	_ = dv
	aa = 0
	cm = m.G1
	if cm == 2 {
		goto q
	}
	f = l0
	C = l1
	aA = l2
	bp = aa
	bq = aa
	aB = aa
	p = float64(0)
r:
	cx = m.G1
	if cx == 2 {
		goto s
	}
	d = aa
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	ab = bp
	K = bq
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	ac = C
	L = aA
	w = aB
x:
	cI = m.G1
	bu = 0
	if base.B2i32(cI == bu)|base.B2i32(d == bu) != 0 {
		goto y
	}
	q = ac
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	c = q
	x = L
	g = w
B:
	cO = m.G1
	if cO != 0 {
		goto C
	}
	e = base.B2i32(c == 0)
D:
	cP = m.G1
	if cP == 0 {
		goto E
	}
	y = x
F:
	cR = m.G1
	if y != 0 {
		goto G
	}
	by = 1
H:
	if by != 0 {
		goto I
	}
	S = f
	u = c
	cl = p
J:
	eY = m.G1
	if eY == 0 {
		goto K
	}
	T = y
	bn = cl
L:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
	a2 = S
N:
	e2 = m.G1
	if e2 == 0 {
		goto O
	}
	a3 = a2
	X = bn
P:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(d == 6) != 0 {
		goto Q
	}
	as = a3
R:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(d == 7) != 0 {
		goto S
	}
	a4 = u
T:
	e9 = m.G1
	if e9 == 0 {
		az = a4
		goto d
	}
	E = as
	F = a4
	G = T
	Y = X
e:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 8) != 0 {
		goto U
	}
	bb = F
V:
	fM = m.G1
	if fM == 0 {
		az = bb
		goto d
	}
	bc = E
	bd = bb
	be = G
	bo = Y
W:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(d == 9) != 0 {
		goto X
	}
Y:
	gi = m.G1
	if gi == 0 {
		goto Z
	}
	I = bc
	A = bd
	ax = be
	U = e
	V = g
	Z = bo
f:
	gj = m.G1
	if gj != 0 {
		goto aa
	}
	ay = K + 12
ab:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 10) != 0 {
		goto ac
	}
ad:
	gm = m.G1
	if gm == 0 {
		goto ae
	}
	bg = I
af:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 11) != 0 {
		goto ag
	}
	ch = A
ah:
	az = ch
d:
	gs = m.G1
	if gs == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 32
	cq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	cs = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gC = *(*float64)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+24))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+28))
	cw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = cr
	C = cw
	aA = cs
	bp = ct
	bq = cu
	aB = cv
	p = gC
	goto r
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = n
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*float64)(unsafe.Add(a, uint32(B)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = l
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 32
	m.StepsLeft = b
	return 0
s:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	d = cD
	goto t
u:
	cF = m.G0
	br = cF - 16
	m.G0 = br
	ab = base.B2i32(C&1 == 0)
	K = br
	goto v
w:
	if ab != 0 {
		c = C
		x = aA
		g = aB
		goto B
	}
	bs = C >> 1
	bt = C >> 31
	cH = *(*int32)(unsafe.Add(a, _consts[9]))
	ac = cH
	L = bs ^ bt - bt
	w = bs
	goto x
y:
	aC = 1
	m.StepsLeft = b - 1
	cJ = Fn1604(m, ac, aC, aC)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == aC {
		h = f
		i = ac
		j = L
		k = ab
		l = w
		o = p
		n = 0
		goto a
	}
	q = cJ
	goto z
A:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if aD&16384 != 0 {
		goto aj
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = L
	bw = 1
	ad = aD
ak:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bw
	cN = base.B2i32(0 <= w)
	if 0 <= w {
		I = f
		A = q
		ax = cN
		U = ad
		V = w
		Z = p
		goto f
	}
	bx = ad & -8193
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	I = f
	A = q
	ax = bx
	U = ad
	V = w
	Z = p
	goto f
aj:
	bv = aD&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	bw = L
	ad = bv
	goto ak
C:
	e = ab
	goto D
E:
	if e != 0 {
		E = f
		F = c
		G = x
		Y = p
		goto e
	}
	if c&2 != 0 {
		E = f
		F = c
		G = x
		Y = p
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	switch cQ&31 - 4 {
	case 0:
	default:
		E = f
		F = c
		G = x
		Y = p
		goto e
	case 6:
		I = f
		A = c
		ax = x
		U = e
		V = g
		Z = p
		goto f
	}
	y = base.B2i32(x != 47)
	goto F
G:
	by = cR
	goto H
I:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(d == 1) != 0 {
		goto al
	}
	J = p
am:
	cU = m.G1
	cV = m.G1
	if cV != 0 {
		goto an
	}
	N = base.F64_ne(base.F64_abs(J), math.Float64frombits(uint64(0x7ff0000000000000)))
ao:
	if N != 0 {
		goto ap
	}
	bA = 1
aq:
	if bA != 0 {
		goto ar
	}
	aP = N
	W = J
as:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(d == 3) != 0 {
		goto at
	}
	an = aP
au:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 4) != 0 {
		goto av
	}
	a0 = c
aw:
	eX = m.G1
	if eX == 0 {
		az = a0
		goto d
	}
	S = an
	u = a0
	cl = W
	goto J
al:
	m.StepsLeft = b - 1
	gD = Fn1651(m, f)
	a = m.M
	b = m.StepsLeft
	bz = 1
	cT = m.G1
	if cT == bz {
		h = f
		i = c
		j = y
		k = e
		l = g
		o = p
		n = bz
		goto a
	}
	J = gD
	goto am
an:
	N = f
	goto ao
ap:
	bA = cU
	goto aq
ar:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(d == 2) != 0 {
		goto ax
	}
ay:
	dI = m.G1
	if dI != 0 {
		goto az
	}
	bH = base.F64_lt(J, float64(0))
	if bH != 0 {
		goto aA
	}
	ci = math.Float64frombits(uint64(0x7ff0000000000000))
aB:
	bI = bH
	cj = ci
aC:
	aP = bI
	W = cj
	goto as
ax:
	O = 0
	cX = m.G1
	if cX == 2 {
		goto aD
	}
	Q = 16864882
	D = O
	bB = O
	bC = O
	aE = O
aE:
	c7 = m.G1
	if c7 == 2 {
		goto aF
	}
	ae = O
aG:
	de = m.G1
	if de == 0 {
		goto aH
	}
	aF = bB
	r = bC
aI:
	di = m.G1
	if di == 0 {
		goto aJ
	}
	af = aF
aK:
	dj = m.G1
	bE = 0
	if base.B2i32(dj == bE)|base.B2i32(ae == bE) != 0 {
		goto aL
	}
	ag = af
aM:
	dm = m.G1
	if dm == 0 {
		goto aN
	}
	ah = aE
aO:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(ae == 1) != 0 {
		goto aP
	}
	aG = D
aQ:
	dr = m.G1
	if dr == 0 {
		goto aR
	}
	aH = Q
	aI = aG
	aJ = ag
aS:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ae == 2) != 0 {
		goto aT
	}
h:
	dx = m.G1
	if dx == 0 {
		goto aU
	}
i:
	dH = m.G1
	if dH == 1 {
		h = N
		i = c
		j = y
		k = e
		l = g
		o = J
		n = 2
		goto a
	}
	goto ay
aD:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 20
	c1 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(P)))
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	Q = c2
	D = c6
	bB = c3
	bC = c4
	aE = c5
	goto aE
g:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aO
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aK
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aN
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 20
	goto i
aF:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ae = dd
	goto aG
aH:
	df = m.G0
	bD = df - 16
	m.G0 = bD
	m.StepsLeft = b - 1
	dg = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aF = base.B2i32(dh&-3 == 0)
	r = bD
	goto aI
aJ:
	if aF != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = D
	af = r + 8
	goto aK
aL:
	m.StepsLeft = b - 1
	dk = Fn7181(m, af)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		aK = Q
		aL = D
		aM = af
		aN = aE
		aO = 0
		goto g
	}
	ag = dk
	goto aM
aN:
	dn = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ah = dn
	goto aO
aP:
	m.StepsLeft = b - 1
	dp = Fn2352(m, 0, ag, ah, Q, D)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dq = m.G1
	if dq == bF {
		aK = Q
		aL = D
		aM = ag
		aN = ah
		aO = bF
		goto g
	}
	aG = dp
	goto aQ
aR:
	ds = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aG
	dt = *(*int32)(unsafe.Add(a, _consts[2]))
	aH = ds
	aI = dt
	aJ = r + 12
	goto aS
aT:
	bG = 1
	m.StepsLeft = b - 1
	dv = Fn7065(m, aH, aI, bG, aJ)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == bG {
		aK = aH
		aL = aI
		aM = aJ
		aN = ah
		aO = 2
		goto g
	}
	goto h
aU:
	m.G0 = r + 16
	goto i
az:
	bI = N
	cj = J
	goto aC
aA:
	ci = math.Float64frombits(uint64(0xfff0000000000000))
	goto aB
at:
	ai = 0
	dK = m.G1
	if dK == 2 {
		goto aV
	}
	bh = W
	bJ = ai
	bK = ai
	bL = ai
aW:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	aQ = ai
aY:
	dZ = m.G1
	if dZ == 0 {
		goto aZ
	}
	ak = bJ
	al = bK
	aS = bL
a0:
	d2 = m.G1
	bN = 0
	if base.B2i32(d2 == bN)|base.B2i32(aQ == bN) != 0 {
		goto a1
	}
	s = ak
a2:
	d5 = m.G1
	if d5 == 0 {
		goto a3
	}
	aT = al
a4:
	d6 = m.G1
	if d6 == 0 {
		goto a5
	}
a6:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(aQ == 1) != 0 {
		goto a7
	}
b:
	ea = m.G1
	if ea == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ek = m.G1
	if ek == 1 {
		h = aP
		i = c
		j = y
		k = e
		l = g
		o = W
		n = 3
		goto a
	}
	an = bS
	goto au
aV:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 20
	dO = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dO)))
	gE = *(*float64)(unsafe.Add(a, uint32(aj)))
	dP = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bh = gE
	bJ = dR
	bK = dP
	bL = dQ
	goto aW
k:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bR
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*float64)(unsafe.Add(a, uint32(am))) = bh
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aS
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	bS = 0
	goto j
aX:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	aQ = dY
	goto aY
aZ:
	d0 = m.G0
	aR = d0 - 16
	m.G0 = aR
	bM = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = bM
	d1 = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = bM
	al = d1
	aS = aR
	goto a0
a1:
	m.StepsLeft = b - 1
	d3 = Fn2814(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bP = ak
		bQ = al
		bR = 0
		goto k
	}
	s = d3
	goto a2
a3:
	*(*float64)(unsafe.Add(a, uint32(s+12))) = bh
	aT = base.B2i32(s == 0)
	goto a4
a5:
	if aT != 0 {
		goto b
	}
	if s&3 != 0 {
		goto b
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if d7&8 != 0 {
		goto b
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn6784(m, s)
	a = m.M
	b = m.StepsLeft
	bO = 1
	d9 = m.G1
	if d9 == bO {
		bP = s
		bQ = aT
		bR = bO
		goto k
	}
	goto b
a8:
	m.G0 = aS + 16
	bS = s
	goto j
av:
	bT = 0
	em = m.G1
	if em == 2 {
		goto a9
	}
	aU = an
	aV = c
	bU = bT
	ck = float64(0)
ba:
	eu = m.G1
	if eu == 2 {
		goto bb
	}
	aW = bT
bc:
	eB = m.G1
	if eB == 0 {
		goto bd
	}
	ap = aU
	aq = aV
	aY = bU
	bl = ck
be:
	eE = m.G1
	bX = 0
	if base.B2i32(eE == bX)|base.B2i32(aW == bX) != 0 {
		goto bf
	}
	t = aq
bg:
	eH = m.G1
	if eH == 0 {
		goto bh
	}
	aZ = ap
bi:
	eI = m.G1
	if eI == 0 {
		goto bj
	}
bk:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(aW == 1) != 0 {
		goto bl
	}
c:
	eM = m.G1
	if eM == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eW = m.G1
	if eW == 1 {
		h = an
		i = c
		j = y
		k = e
		l = g
		o = W
		n = 4
		goto a
	}
	a0 = b2
	goto aw
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 20
	eq = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(ao)))
	gF = *(*float64)(unsafe.Add(a, uint32(ao)+8))
	es = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	et = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	aU = er
	aV = et
	bU = es
	ck = gF
	goto ba
m:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = b1
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bZ
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = b0
	*(*float64)(unsafe.Add(a, uint32(ar)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = aY
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 20
	b2 = 0
	goto l
bb:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aW = eA
	goto bc
bd:
	eC = m.G0
	aX = eC - 16
	m.G0 = aX
	bV = 12
	bi = *(*float64)(unsafe.Add(a, uint32(aU+bV)))
	bj = *(*float64)(unsafe.Add(a, uint32(aV+bV)))
	if base.F64_ne(bj, float64(0)) != 0 {
		goto bn
	}
	if base.F64_eq(bi, float64(0)) != 0 {
		bk = math.Float64frombits(uint64(0x7ff8000000000000))
		goto n
	}
	bk = base.F64_mul(base.F64_mul(bi, base.F64_copysign(float64(1), bj)), math.Float64frombits(uint64(0x7ff0000000000000)))
n:
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = bW
	eD = *(*int32)(unsafe.Add(a, _consts[10]))
	ap = bW
	aq = eD
	aY = aX
	bl = bk
	goto be
bn:
	bk = base.F64_div(bi, bj)
	goto n
bf:
	m.StepsLeft = b - 1
	eF = Fn2814(m, ap, aq, 4, 20)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		bZ = ap
		b0 = aq
		b1 = 0
		goto m
	}
	t = eF
	goto bg
bh:
	*(*float64)(unsafe.Add(a, uint32(t+12))) = bl
	aZ = base.B2i32(t == 0)
	goto bi
bj:
	if aZ != 0 {
		goto c
	}
	if t&3 != 0 {
		goto c
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if eJ&8 != 0 {
		goto c
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn6784(m, t)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eL = m.G1
	if eL == bY {
		bZ = aZ
		b0 = t
		b1 = bY
		goto m
	}
	goto c
bm:
	m.G0 = aY + 16
	b2 = t
	goto l
K:
	bm = *(*float64)(unsafe.Add(a, uint32(u+12)))
	a1 = base.F64_eq(bm, float64(0))
	if a1 != 0 {
		bc = S
		bd = u
		be = a1
		bo = bm
		goto W
	}
	T = a1
	bn = bm
	goto L
M:
	m.StepsLeft = b - 1
	e0 = Fn1669(m, S, u, 47)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		h = S
		i = u
		j = T
		k = e
		l = g
		o = bn
		n = 5
		goto a
	}
	a2 = e0
	goto N
O:
	b3 = a2 + 12
	gG = *(*float64)(unsafe.Add(a, uint32(b3)))
	a3 = b3
	X = gG
	goto P
Q:
	m.StepsLeft = b - 1
	e4 = Fn1649(m, X)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		h = a3
		i = u
		j = T
		k = e
		l = g
		o = X
		n = 6
		goto a
	}
	as = e4
	goto R
S:
	m.StepsLeft = b - 1
	e7 = Fn1619(m, as)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		h = as
		i = u
		j = T
		k = e
		l = g
		o = X
		n = 7
		goto a
	}
	a4 = e7
	goto T
U:
	b4 = 0
	fb = m.G1
	if fb == 2 {
		goto bo
	}
	a5 = E
	a6 = F
	a7 = G
	b5 = b4
bp:
	fk = m.G1
	if fk == 2 {
		goto bq
	}
	a8 = b4
br:
	fr = m.G1
	if fr == 0 {
		goto bs
	}
	au = a5
	av = a6
	z = b5
bt:
	ft = m.G1
	b6 = 0
	if base.B2i32(ft == b6)|base.B2i32(a8 == b6) != 0 {
		goto bu
	}
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
	a9 = au
bx:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(a8 == 1) != 0 {
		goto by
	}
	b7 = av
bz:
	fB = m.G1
	if fB == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fL = m.G1
	if fL == 1 {
		h = E
		i = F
		j = G
		k = e
		l = g
		o = Y
		n = 8
		goto a
	}
	bb = ca
	goto V
bo:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 16
	ff = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(at)))
	fh = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a5 = fg
	a6 = fh
	a7 = fi
	b5 = fj
	goto bp
p:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = b9
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b8
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = z
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	ca = 0
	goto o
bq:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	a8 = fq
	goto br
bs:
	fs = m.G0
	H = fs - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a5
	au = H + 12
	av = H + 8
	z = H
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn4236(m, au, av)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		b8 = au
		b9 = 0
		goto p
	}
	goto bv
bw:
	fw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(z))) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	a9 = fx
	goto bx
by:
	ba = 1
	m.StepsLeft = b - 1
	fz = Fn6978(m, a9, a7, ba, z)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == ba {
		b8 = a9
		b9 = ba
		goto p
	}
	b7 = fz
	goto bz
bA:
	m.G0 = z + 16
	ca = b7
	goto o
X:
	cb = 0
	fO = m.G1
	if fO == 2 {
		goto bB
	}
	cc = cb
bC:
	fV = m.G1
	if fV == 2 {
		goto bD
	}
	cd = cb
bE:
	f2 = m.G1
	if f2 == 0 {
		goto bF
	}
	bf = cc
bG:
	f4 = m.G1
	ce = 0
	if base.B2i32(f4 == ce)|base.B2i32(cd == ce) != 0 {
		goto bH
	}
bI:
	f6 = m.G1
	if f6 == 0 {
		goto bJ
	}
bK:
	gh = m.G1
	if gh == 1 {
		h = bc
		i = bd
		j = be
		k = e
		l = g
		o = bo
		n = 9
		goto a
	}
	goto Y
bB:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	cc = fU
	goto bC
bL:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = cf
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cg
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = bf
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + cg
	goto bK
bD:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	cd = f1
	goto bE
bF:
	f3 = *(*int32)(unsafe.Add(a, _consts[8]))
	bf = f3
	goto bG
bH:
	cf = 0
	m.StepsLeft = b - 1
	Fn2345(m, bf, 16921984, cf)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		goto bL
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ay = ax
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn1670(m, I, A, ay, 0)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		h = I
		i = A
		j = ay
		k = U
		l = V
		o = Z
		n = 10
		goto a
	}
	goto ad
ae:
	gn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	bg = gn
	goto af
ag:
	m.StepsLeft = b - 1
	gq = Fn1619(m, bg)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		h = bg
		i = A
		j = ay
		k = U
		l = V
		o = Z
		n = 11
		goto a
	}
	ch = gq
	goto ah
ai:
	m.G0 = K + 16
	m.StepsLeft = b
	return az
}
func Fn1710(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, Y, Z, aa, ab, ac, k, ad, ae, af, ag, f, F, G, d, ah int32
	var ai, aj, ak, al, am, an, h, ao, H, I, J, ap, i, l, aq, K int32
	var ar, L, as, at, A, au, e, av, aw, ax, ay, az, aA, N, aB, aC int32
	var n, B, aD, aE, aF, aG, aH, aI, aJ, aK, O, aL, aM, P, aN, aO int32
	var aP, aQ, aR, aS, aT, Q, aU, aV, aW, R, S, aX, c, aY, g, aZ int32
	var a0, T, U, C, o, p, a1, q, D, E, a2, a3, a4, V, a5, W int32
	var a6, X, r, s, t, a7, a8, a9, u, v, w, x, y, ba, bb, bc int32
	var bd, be, bf, z, bg, bh, bi int32
	j = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	f = l0
	F = j
	G = j
	d = j
e:
	ah = m.G1
	if ah == 2 {
		goto f
	}
	h = j
g:
	ao = m.G1
	if ao == 0 {
		goto h
	}
	i = F
	l = G
i:
	aq = m.G1
	if i != 0 {
		goto j
	}
	K = 1
k:
	if K != 0 {
		goto l
	}
	e = i
m:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(h == 1) != 0 {
		goto n
	}
	c = f
o:
	aY = m.G1
	if aY != 0 {
		goto p
	}
	g = base.B2i32(c == 0)
q:
	aZ = m.G1
	if aZ == 0 {
		goto r
	}
	C = e
	o = g
	p = d
s:
	a1 = m.G1
	if a1 == 0 {
		goto t
	}
	E = C
u:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto v
	}
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	V = E
y:
	a5 = m.G1
	if a5 == 0 {
		goto z
	}
	r = V
	s = o
	t = p
b:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 16
	ac = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = *(*int32)(unsafe.Add(a, uint32(k)+8))
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = ad
	F = ag
	G = ae
	d = af
	goto e
a:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = y
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(z))) = u
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 16
	m.StepsLeft = b
	return 0
f:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 4
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	h = an
	goto g
h:
	H = base.B2i32(f != 2)
	if H != 0 {
		ap = *(*int32)(unsafe.Add(a, _consts[11]))
		i = ap
		l = H
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	if I != 0 {
		goto D
	}
	J = 18637072
E:
	m.StepsLeft = b
	return J
D:
	J = I
	goto E
j:
	K = aq
	goto k
l:
	ar = m.G1
	L = 0
	if base.B2i32(ar == L)|base.B2i32(h == L) != 0 {
		goto F
	}
	A = i
G:
	au = m.G1
	if au == 0 {
		goto H
	}
I:
	e = A
	goto m
F:
	m.StepsLeft = b - 1
	as = Fn6292(m, 16889793, 13)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		u = f
		v = i
		w = l
		x = d
		y = 0
		goto a
	}
	A = as
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[11])) = A
	goto I
n:
	aw = m.G1
	if aw == 2 {
		goto J
	}
	n = f
	B = e
K:
	aD = m.G1
	aE = m.G1
	if aE == 2 {
		goto L
	}
	O = 0
M:
	if base.B2i32(aD == 0)|base.B2i32(O == 0) != 0 {
		goto N
	}
	P = n
O:
	aN = m.G1
	if aN == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = 1
	aX = m.G1
	if aX == S {
		u = f
		v = e
		w = l
		x = d
		y = S
		goto a
	}
	c = R
	goto o
J:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 8
	aA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	aC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	n = aB
	B = aC
	goto K
Q:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = n
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = B
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 8
	R = 0
	goto c
L:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	O = aK
	goto M
N:
	m.StepsLeft = b - 1
	aL = Fn6838(m, n, B, 2)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		goto Q
	}
	P = aL
	goto O
P:
	R = P
	goto c
p:
	g = l
	goto q
r:
	if g != 0 {
		r = e
		s = g
		t = d
		goto b
	}
	if c&3 != 0 {
		r = e
		s = g
		t = d
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a0&31 != 12 {
		r = e
		s = g
		t = d
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	C = U
	o = U
	p = T
	goto s
t:
	q = C
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == 17888572 {
		V = q
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(q+52)))
	if D != 0 {
		q = D
		goto R
	}
	E = D
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, o, 17888572)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		u = c
		v = E
		w = o
		x = p
		y = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	W = c + 20
	if p&1 != 0 {
		goto S
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(W)))
	X = a6
T:
	m.StepsLeft = b
	return X
S:
	X = W
	goto T
A:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16778359)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		u = c
		v = r
		w = s
		x = t
		y = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1899(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, ce, cf, cg, ch, ci, U, cj, ck, cl, cm, e, a5, a6, a7, cn int32
	var co, cp, cq, cr, cs, ct, s, cu, cv, a8, a9, ba, b, aw, z, cw int32
	var cx, ax, V, cy, n, bb, cz, cA, bc, bd, cB, W, cC, X, cD, be int32
	var bf, ay, A, cE, bg, Y, cF, cG, cH, cI, cJ, B, cK, cL, cM, cN int32
	var cO, t, Z, bh, bi, bj, cP, cQ, cR, cS, cT, cU, cV, az, cW, cX int32
	var p, bk, C, aa, ab, cY, bl, cZ, c0, D, c1, aA, c2, aB, ac, c3 int32
	var c4, bm, ad, bn, c5, aC, c6, c7, aD, c8, bo, bp, bq, c9, br, bs int32
	var bt, da, db, dc, dd, de, df, E, dg, dh, di, bu, dj, ae, dk, dl int32
	var F, bv, dm, aE, u, aF, dn, bw, bx, f, q, do, af, dp, by, bz int32
	var bA, aG, aH, dq, aI, dr, ds, dt, du, dv, v, dw, dx, dy, dz, dA int32
	var dB, ag, ah, aJ, ai, aK, bB, dC, G, dD, dE, dF, dG, dH, dI, dJ int32
	var aL, dK, bC, aM, dL, dM, i, dN, dO, bD, H, dP, aN, aO, bE, dQ int32
	var aP, bF, dR, bG, dS, dT, bH, bI, bJ, bK, dU, dV, dW, dX, dY, dZ int32
	var w, d0, d1, d2, bL, bM, d3, bN, d, bO, d4, I, d5, d6, aj, d7 int32
	var o, d8, aQ, bP, bQ, bR, d9, bS, J, ea, eb, aR, K, ec, ak, ed int32
	var ee, ef, eg, eh, L, ei, ej, ek, el, em, x, al, bT, bU, bV, en int32
	var eo, ep, eq, er, es, et, aS, eu, ev, r, bW, N, am, an, ew, bX int32
	var ex, ey, O, ez, aT, eA, aU, ao, eB, eC, bY, ap, bZ, eD, aV, eE int32
	var eF, aW, eG, b0, b1, b2, eH, b3, b4, b5, eI, eJ, eK, eL, eM, eN int32
	var P, eO, eP, eQ, b6, eR, aq, eS, b7, aX, aY, eT, aZ, b8, k, l int32
	var eU, eV, ar, eW, eX, eY, g, h, j, eZ, e0, a0, e1, a1, e2, e3 int32
	var e4, e5, e6, as, e7, e8, e9, fa, at, a2, a3, a4, fb, fc, fd, fe int32
	var ff, fg, fh, fi, b9, ca, fj, fk, cb, fl, fm, fn, fo, fp, fq, fr int32
	var au, fs, ft, fu, cc, fv, cd, fw, Q, R, S, T, fx, fy, fz, fA int32
	var fB, fC, av, fD, fE, fF int32
	var fG, fH, fI float64
	y = 0
	ce = m.G1
	if ce == 2 {
		goto y
	}
	e = l0
	a5 = y
	a6 = y
	a7 = y
z:
	cn = m.G1
	if cn == 2 {
		goto A
	}
	s = y
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	b = a5
	aw = a6
	z = a7
D:
	cw = m.G1
	if cw == 0 {
		goto E
	}
	V = aw
F:
	cy = m.G1
	if cy == 0 {
		goto G
	}
	n = V
	bb = y
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	A = n
J:
	cE = m.G1
	bg = 0
	if base.B2i32(cE == bg)|base.B2i32(s == bg) != 0 {
		goto K
	}
	ae = b
L:
	dk = m.G1
	if dk == 0 {
		goto M
	}
	F = ae
	bv = A
N:
	dm = m.G1
	if dm == 0 {
		goto O
	}
	u = F
	aF = bv
h:
	dn = m.G1
	if dn == 0 {
		goto P
	}
	bx = aF
Q:
	f = u
	q = bx
c:
	do = m.G1
	if do != 0 {
		goto R
	}
	af = base.B2i32(f == 0)
S:
	dp = m.G1
	if dp == 0 {
		goto T
	}
	aH = af
U:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(s == 1) != 0 {
		goto V
	}
	bN = f
W:
	d = bN
	bO = aH
X:
	d4 = m.G1
	if d4 != 0 {
		goto Y
	}
	I = base.B2i32(d == 2)
Z:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	aj = I
ab:
	d7 = m.G1
	if d7 == 0 {
		goto ac
	}
	K = aj
ad:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(s == 2) != 0 {
		goto ae
	}
	aq = d
af:
	eS = m.G1
	if eS == 0 {
		goto ag
	}
	aX = aq
	aY = K
ah:
	eT = m.G1
	if eT == 0 {
		goto ai
	}
	b8 = aX
aj:
	k = b8
	l = aY
b:
	eU = m.G1
	if eU == 0 {
		goto ak
	}
	ar = e
al:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(s == 3) != 0 {
		goto am
	}
an:
	eY = m.G1
	if eY == 0 {
		goto ao
	}
	g = ar
	h = k
	j = l
a:
	eZ = m.G1
	if eZ == 0 {
		goto ap
	}
	a0 = g
aq:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(s == 4) != 0 {
		goto ar
	}
	cd = h
as:
	fw = m.G1
	if fw == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(U)+12))
	e = cj
	a5 = ck
	a6 = cl
	a7 = cm
	goto z
d:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = T
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(av))) = Q
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = z
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 16
	m.StepsLeft = c
	return 0
A:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	s = ct
	goto B
C:
	cv = m.G0
	a8 = 16
	a9 = cv - a8
	m.G0 = a9
	ba = *(*int32)(unsafe.Add(a, uint32(e+a8)))
	b = ba
	aw = base.B2i32(ba == 0)
	z = a9
	goto D
E:
	if aw != 0 {
		goto g
	}
	if b&3 != 0 {
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)))
	if cx&31 != 4 {
		goto g
	}
	fG = *(*float64)(unsafe.Add(a, uint32(b+12)))
	ax = base.F64_ne(fG, float64(0))
	if ax != 0 {
		f = b
		q = ax
		goto c
	}
	g = e
	h = b
	j = ax
	goto a
g:
	V = b & 1
	goto F
G:
	if V != 0 {
		u = b
		aF = V
		goto h
	}
	n = b & 2
	bb = base.B2i32(b == 0)
	goto H
I:
	if bb != 0 {
		goto i
	}
	if n != 0 {
		goto i
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)))
	switch cA&31 - 4 {
	case 0:
		F = b
		bv = n
		goto N
	default:
	case 6:
		u = b
		aF = n
		goto h
	case 11:
		goto au
	}
i:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if cB&32 != 0 {
		ay = n
		goto j
	}
	W = 0
	cC = base.B2i32(base.B2i32(n == W) == base.B2i32(b == W))
	if base.B2i32(n == W) == base.B2i32(b == W) {
		f = b
		q = cC
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	cD = *(*int32)(unsafe.Add(a, _consts[4]))
	if X == cD {
		ay = X
		goto j
	}
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	bf = base.B2i32(be == X)
	if be == X {
		f = b
		q = bf
		goto c
	}
	ay = bf
j:
	A = ay
	goto J
au:
	bc = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bd = base.B2i32(bc != 1)
	if bc != 1 {
		f = b
		q = bd
		goto c
	}
	g = e
	h = b
	j = bd
	goto a
K:
	Y = 0
	cF = m.G1
	if cF == 2 {
		goto av
	}
	t = b
	Z = 1
	bh = Y
	bi = Y
	bj = Y
aw:
	cP = m.G1
	if cP == 2 {
		goto ax
	}
	az = Y
ay:
	cW = m.G1
	if cW == 0 {
		goto az
	}
	C = bh
	aa = bi
	ab = bj
aA:
	cY = m.G1
	bl = 0
	if base.B2i32(cY == bl)|base.B2i32(az == bl) != 0 {
		goto aB
	}
	D = aa
aC:
	c1 = m.G1
	if c1 != 0 {
		goto aD
	}
	aA = base.B2i32(D == 0)
aE:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	bn = D
aG:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(az == 1) != 0 {
		goto aH
	}
	aD = t
aI:
	c8 = m.G1
	if c8 != 0 {
		goto aJ
	}
	if aD&-3 != 0 {
		goto aK
	}
	bo = 0
aL:
	bp = bo
aM:
	bq = bp
aN:
	c9 = m.G1
	if c9 == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dj = m.G1
	if dj == 1 {
		Q = e
		R = b
		S = A
		T = 0
		goto d
	}
	ae = bu
	goto L
av:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	cL = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	t = cK
	Z = cO
	bh = cL
	bi = cM
	bj = cN
	goto aw
l:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = bt
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bs
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 20
	bu = 0
	goto k
ax:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	az = cV
	goto ay
az:
	cX = m.G0
	p = cX - 32
	m.G0 = p
	bk = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bk
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 303130
	C = p
	aa = bk
	ab = p + 8
	goto aA
aB:
	m.StepsLeft = c - 1
	cZ = Fn6977(m, aa, t, 140, ab)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		br = aa
		bs = ab
		bt = 0
		goto l
	}
	D = cZ
	goto aC
aD:
	aA = ab
	goto aE
aF:
	if aA != 0 {
		ad = D
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if aB == 0 {
		ad = aB
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c3&15 != 1 {
		ad = ac
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if c4 != 2718 {
		ad = ac
		goto e
	}
	if t == Z {
		goto aP
	}
	bm = 0
aQ:
	bq = bm
	goto aN
e:
	*(*int32)(unsafe.Add(a, uint32(C))) = Z
	bn = ad
	goto aG
aP:
	bm = 6
	goto aQ
aH:
	aC = 1
	m.StepsLeft = c - 1
	c6 = Fn6978(m, t, 140, aC, C)
	a = m.M
	c = m.StepsLeft
	c7 = m.G1
	if c7 == aC {
		br = bn
		bs = aA
		bt = aC
		goto l
	}
	aD = c6
	goto aI
aJ:
	bp = aD
	goto aM
aK:
	bo = 6
	goto aL
aO:
	m.G0 = C + 32
	bu = bq
	goto k
M:
	if ae != 0 {
		g = e
		h = ae
		j = A
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = dl
	q = A
	goto c
O:
	fH = *(*float64)(unsafe.Add(a, uint32(F+12)))
	aE = base.F64_eq(fH, float64(0))
	if aE != 0 {
		g = e
		h = F
		j = aE
		goto a
	}
	f = F
	q = aE
	goto c
P:
	bw = base.B2i32(u == 1)
	if u == 1 {
		g = e
		h = u
		j = bw
		goto a
	}
	bx = bw
	goto Q
R:
	af = q
	goto S
T:
	if af != 0 {
		aG = af
		goto m
	}
	by = f & 3
	if by != 0 {
		aG = by
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = base.B2i32(bz&31 == 15)
	if bz&31 == 15 {
		d = f
		bO = bA
		goto X
	}
	aG = bA
m:
	aH = aG
	goto U
V:
	aI = 0
	dr = m.G1
	if dr == 2 {
		goto aR
	}
	ag = f
	ah = 15
	aJ = 16837676
	ai = 3521
	aK = aI
	bB = aI
aS:
	dC = m.G1
	if dC != 0 {
		goto aT
	}
	G = 2
aU:
	dD = m.G1
	if dD == 2 {
		goto aV
	}
	aL = aI
aW:
	dK = m.G1
	bC = 0
	if base.B2i32(dK == bC)|base.B2i32(aL == bC) != 0 {
		goto aX
	}
	i = aK
aY:
	dN = m.G1
	if dN == 0 {
		goto aZ
	}
	aP = ah
	bF = G
a0:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aL == 1) != 0 {
		goto a1
	}
a2:
	dT = m.G1
	if dT == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bM = 1
	d3 = m.G1
	if d3 == bM {
		Q = e
		R = f
		S = aH
		T = bM
		goto d
	}
	bN = bL
	goto W
o:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bK
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bI
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 24
	bL = 0
	goto n
aR:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 24
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	dx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ag = dw
	ah = dx
	aJ = dy
	ai = dz
	aK = dA
	bB = dB
	goto aS
aT:
	G = bB
	goto aU
aV:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	aL = dJ
	goto aW
aX:
	aM = 0
	m.StepsLeft = c - 1
	dL = Fn7115(m, ag, ai, aM, aM)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bH = ah
		bI = G
		bJ = aK
		bK = aM
		goto o
	}
	i = dL
	goto aY
aZ:
	switch i - 2 {
	case 0, 8:
		bE = G
		goto a4
	default:
	}
	if i == 0 {
		goto p
	}
	if i&3 != 0 {
		goto p
	}
	dO = *(*int32)(unsafe.Add(a, uint32(i)))
	aN = G
	aO = dO & 31
q:
	if aO != ah {
		goto a5
	}
	bE = i
a4:
	bL = bE
	goto n
a5:
	m.StepsLeft = c - 1
	dQ = Fn6300(m, ai)
	a = m.M
	c = m.StepsLeft
	aP = dQ
	bF = aN
	goto a0
p:
	bD = 1
	H = base.I32_rotl(i, int32(31))
	if base.B2i32(uint32(H) <= 5)&(int32(base.Ui32(int32(43))>>(uint(H)%32))&bD) == 0 {
		aN = H
		aO = i&bD | 20
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(H<<2)+uint32(_consts[15])))
	aN = H
	aO = dP
	goto q
a1:
	m.StepsLeft = c - 1
	Fn2392(m, ag, aJ, aP, i)
	a = m.M
	c = m.StepsLeft
	bG = 1
	dS = m.G1
	if dS == bG {
		bH = aP
		bI = bF
		bJ = i
		bK = bG
		goto o
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	I = bO
	goto Z
aa:
	if I != 0 {
		k = d
		l = I
		goto b
	}
	if d == 0 {
		goto r
	}
	if d&3 != 0 {
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if d6&31 == 4 {
		k = d
		l = I
		goto b
	}
r:
	aj = d & 1
	goto ab
ac:
	if aj != 0 {
		aQ = aj
		goto s
	}
	o = d & 2
	if d == 0 {
		goto t
	}
	if o != 0 {
		goto t
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	switch d8&31 - 4 {
	case 0:
		aX = d
		aY = o
		goto ah
	default:
	case 6:
		aQ = o
		goto s
	case 11:
		goto a6
	}
t:
	d9 = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if d9&32 != 0 {
		aR = o
		goto u
	}
	bS = 0
	if base.B2i32(o == bS) == base.B2i32(d == bS) {
		k = d
		l = o
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ea = *(*int32)(unsafe.Add(a, _consts[4]))
	if J == ea {
		aR = J
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, _consts[14]))
	if eb == J {
		k = d
		l = J
		goto b
	}
	aR = J
u:
	K = aR
	goto ad
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bR = base.B2i32(bQ != 1)
	if bQ != 1 {
		k = bR
		l = o
		goto b
	}
	g = e
	h = bR
	j = o
	goto a
s:
	bP = base.B2i32(d != 1)
	if d != 1 {
		k = bP
		l = aQ
		goto b
	}
	g = e
	h = bP
	j = aQ
	goto a
ae:
	ak = 0
	ed = m.G1
	if ed == 2 {
		goto a7
	}
	x = d
	al = 1
	bT = ak
	bU = ak
	bV = ak
a8:
	en = m.G1
	if en == 2 {
		goto a9
	}
	aS = ak
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	N = bT
	am = bU
	an = bV
bc:
	ew = m.G1
	bX = 0
	if base.B2i32(ew == bX)|base.B2i32(aS == bX) != 0 {
		goto bd
	}
	O = am
be:
	ez = m.G1
	if ez != 0 {
		goto bf
	}
	aT = base.B2i32(O == 0)
bg:
	eA = m.G1
	if eA == 0 {
		goto bh
	}
	bZ = O
bi:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(aS == 1) != 0 {
		goto bj
	}
	aW = x
bk:
	eG = m.G1
	if eG != 0 {
		goto bl
	}
	if aW&-3 != 0 {
		goto bm
	}
	b0 = 0
bn:
	b1 = b0
bo:
	b2 = b1
bp:
	eH = m.G1
	if eH == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eR = m.G1
	if eR == 1 {
		Q = e
		R = d
		S = K
		T = 2
		goto d
	}
	aq = b6
	goto af
a7:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 20
	eh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(L)))
	ej = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(L)+12))
	el = *(*int32)(unsafe.Add(a, uint32(L)+16))
	em = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = ei
	al = em
	bT = ej
	bU = ek
	bV = el
	goto a8
w:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = b5
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b3
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = b4
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 20
	b6 = 0
	goto v
a9:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	aS = et
	goto ba
bb:
	ev = m.G0
	r = ev - 32
	m.G0 = r
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = bW
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 303130
	N = r
	am = bW
	an = r + 8
	goto bc
bd:
	m.StepsLeft = c - 1
	ex = Fn6977(m, am, x, 140, an)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		b3 = am
		b4 = an
		b5 = 0
		goto w
	}
	O = ex
	goto be
bf:
	aT = an
	goto bg
bh:
	if aT != 0 {
		ap = O
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if aU == 0 {
		ap = aU
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if eB&15 != 1 {
		ap = ao
		goto f
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	if eC != 2718 {
		ap = ao
		goto f
	}
	if x == al {
		goto br
	}
	bY = 0
bs:
	b2 = bY
	goto bp
f:
	*(*int32)(unsafe.Add(a, uint32(N))) = al
	bZ = ap
	goto bi
br:
	bY = 6
	goto bs
bj:
	aV = 1
	m.StepsLeft = c - 1
	eE = Fn6978(m, x, 140, aV, N)
	a = m.M
	c = m.StepsLeft
	eF = m.G1
	if eF == aV {
		b3 = bZ
		b4 = aT
		b5 = aV
		goto w
	}
	aW = eE
	goto bk
bl:
	b1 = aW
	goto bo
bm:
	b0 = 6
	goto bn
bq:
	m.G0 = N + 32
	b6 = b2
	goto v
ag:
	b7 = base.B2i32(aq == 0)
	if aq == 0 {
		k = b7
		l = K
		goto b
	}
	g = e
	h = b7
	j = K
	goto a
ai:
	fI = *(*float64)(unsafe.Add(a, uint32(aX+12)))
	aZ = base.F64_eq(fI, float64(0))
	if aZ != 0 {
		g = e
		h = aZ
		j = aY
		goto a
	}
	b8 = aZ
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	eV = *(*int32)(unsafe.Add(a, _consts[16]))
	ar = eV
	goto al
am:
	m.StepsLeft = c - 1
	Fn2345(m, ar, 16837652, z)
	a = m.M
	c = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		Q = ar
		R = k
		S = l
		T = 3
		goto d
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	e0 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	a0 = e0
	goto aq
ar:
	a1 = 0
	e2 = m.G1
	if e2 == 2 {
		goto bt
	}
	at = a0
	a2 = 3521
	a3 = a1
	a4 = a1
bu:
	fb = m.G1
	fc = m.G1
	if fc == 2 {
		goto bv
	}
	b9 = a1
bw:
	if base.B2i32(fb == 0)|base.B2i32(b9 == 0) != 0 {
		goto bx
	}
	cb = at
by:
	fl = m.G1
	if fl == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	fv = m.G1
	if fv == 1 {
		Q = a0
		R = h
		S = j
		T = 4
		goto d
	}
	cd = cc
	goto as
bt:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 16
	e6 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(as)))
	e8 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(as)+12))
	at = e7
	a2 = e8
	a3 = e9
	a4 = fa
	goto bu
bA:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = 0
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(au))) = at
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = a4
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 16
	cc = 0
	goto x
bv:
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff - 4
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	b9 = fi
	goto bw
bx:
	ca = 1
	m.StepsLeft = c - 1
	fj = Fn7002(m, at, a2, a3, a4, ca)
	a = m.M
	c = m.StepsLeft
	fk = m.G1
	if fk == ca {
		goto bA
	}
	cb = fj
	goto by
bz:
	cc = cb
	goto x
at:
	m.G0 = z + 16
	m.StepsLeft = c
	return cd
}
func Fn1951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aP, aQ, aR, aS, aT, q, aU, aV, aW, aX, aY, aZ, d, c, ae int32
	var af, v, ag, a0, a1, a2, a3, a4, a5, a6, e, a7, a8, ah, a9, ai int32
	var aj, D, S, r, ba, bb, w, x, bc, ak, bd, al, be, bf, T, bg int32
	var E, bh, bi, bj, bk, bl, bm, am, bn, bo, F, U, bp, bq, br, bs int32
	var bt, bu, bv, bw, an, bx, by, ao, bz, bA, bB, bC, bD, bE, bF, ap int32
	var bG, bH, bI, aq, ar, bJ, f, bK, V, as, at, W, X, bL, bM, bN int32
	var au, G, n, H, bO, bP, av, aw, Y, I, bQ, bR, y, z, bS, ax int32
	var bT, bU, bV, Z, bW, J, bX, bY, bZ, b0, b1, b2, ay, b3, b4, K int32
	var aa, b5, b6, b7, b8, b9, ca, cb, cc, az, cd, ce, aA, cf, cg, ch int32
	var ci, cj, ck, cl, aB, cm, cn, co, aC, cp, o, cq, aD, aE, ab, cr int32
	var cs, ct, aF, p, A, cu, cv, cw, L, cx, cy, N, B, cz, cA, cB int32
	var O, cC, aG, cD, cE, C, cF, cG, aH, P, Q, ac, cH, cI, cJ, R int32
	var cK, aI, cL, cM, s, aJ, aK, cN, cO, aL, aM, aN, ad, cP, cQ, cR int32
	var aO, cS, g, h, i, j, k, l, cT, cU, cV, cW, cX, cY, t, cZ int32
	var c0, c1 int32
	u = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	d = l0
	c = l1
	ae = u
	af = u
	v = u
	ag = u
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	e = u
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	D = ae
	S = af
	r = ag
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	w = D
	x = S
o:
	bc = m.G1
	if w != 0 {
		goto p
	}
	ak = 1
q:
	if ak != 0 {
		goto r
	}
	E = w
s:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	f = E
u:
	bK = m.G1
	if bK == 0 {
		goto v
	}
	W = x
	X = v
w:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
	au = W
y:
	G = f
	n = au
	H = X
b:
	bO = m.G1
	if bO == 0 {
		goto z
	}
	Y = G
	I = H
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	y = Y
	z = I
C:
	bS = m.G1
	if z != 0 {
		goto D
	}
	ax = 1
E:
	if ax != 0 {
		goto F
	}
	J = z
G:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	o = J
I:
	cq = m.G1
	if cq == 0 {
		goto J
	}
	ab = y
K:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aF = ab
M:
	p = aF
	A = o
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 6) != 0 {
		goto N
	}
	L = n
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	N = L
	B = A
Q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 7) != 0 {
		goto R
	}
	O = d
S:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	P = O
	Q = p
	ac = N
U:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 8) != 0 {
		goto V
	}
	R = c
W:
	cK = m.G1
	if cK == 0 {
		goto X
	}
	aM = P
	aN = R
	ad = ac
Y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 9) != 0 {
		goto Z
	}
aa:
	cR = m.G1
	if cR == 0 {
		goto ab
	}
	aO = ad
ac:
	cS = m.G1
	if cS == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = aU
	c = aZ
	ae = aV
	af = aW
	v = aX
	ag = aY
	goto i
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = l
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 24
	m.StepsLeft = b
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	e = a6
	goto k
l:
	a8 = m.G0
	ah = a8 - 16
	m.G0 = ah
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = 127
	aj = int32(uint32(a9)>>22) & ai
	D = base.B2i32(aj != ai)
	S = aj
	r = ah
	goto m
n:
	if D != 0 {
		G = D
		n = S
		H = v
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, _consts[18]))
	w = bb
	x = 0
	goto o
p:
	ak = bc
	goto q
r:
	bd = m.G1
	al = 0
	if base.B2i32(bd == al)|base.B2i32(e == al) != 0 {
		goto ae
	}
	T = w
af:
	bg = m.G1
	if bg == 0 {
		goto ag
	}
ah:
	E = T
	goto s
ae:
	m.StepsLeft = b - 1
	be = Fn6292(m, 16847122, 8)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		g = d
		h = c
		i = w
		j = x
		k = v
		l = 0
		goto a
	}
	T = be
	goto af
ag:
	*(*int32)(unsafe.Add(a, _consts[18])) = T
	goto ah
t:
	bi = m.G1
	if bi == 2 {
		goto ai
	}
	F = d
	U = E
aj:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto ak
	}
	an = 0
al:
	if base.B2i32(bp == 0)|base.B2i32(an == 0) != 0 {
		goto am
	}
	ao = F
an:
	bz = m.G1
	if bz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = 1
	bJ = m.G1
	if bJ == ar {
		g = d
		h = c
		i = E
		j = x
		k = v
		l = ar
		goto a
	}
	f = aq
	goto u
ai:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 8
	bm = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	bo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	F = bn
	U = bo
	goto aj
ap:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = F
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = U
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	aq = 0
	goto d
ak:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	an = bw
	goto al
am:
	m.StepsLeft = b - 1
	bx = Fn6838(m, F, U, 2)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ap
	}
	ao = bx
	goto an
ao:
	aq = ao
	goto d
v:
	V = base.B2i32(f == 2)
	if f == 2 {
		G = f
		n = x
		H = V
		goto b
	}
	as = 0
	at = base.B2i32(f&1 == as)
	if at != as {
		W = at
		X = V
		goto w
	}
	G = f
	n = f >> 1
	H = V
	goto b
x:
	m.StepsLeft = b - 1
	bM = Fn4254(m, f)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = d
		h = c
		i = f
		j = W
		k = X
		l = 2
		goto a
	}
	au = bM
	goto y
z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	av = 127
	aw = int32(uint32(bP)>>22) & av
	Y = aw
	I = base.B2i32(aw != av)
	goto A
B:
	if I != 0 {
		p = Y
		A = I
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[18]))
	y = 0
	z = bR
	goto C
D:
	ax = bS
	goto E
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 3) != 0 {
		goto aq
	}
	Z = z
ar:
	bW = m.G1
	if bW == 0 {
		goto as
	}
at:
	J = Z
	goto G
aq:
	m.StepsLeft = b - 1
	bU = Fn6292(m, 16847122, 8)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = d
		h = c
		i = y
		j = n
		k = z
		l = 3
		goto a
	}
	Z = bU
	goto ar
as:
	*(*int32)(unsafe.Add(a, _consts[18])) = Z
	goto at
H:
	bY = m.G1
	if bY == 2 {
		goto au
	}
	K = c
	aa = J
av:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto aw
	}
	az = 0
ax:
	if base.B2i32(b5 == 0)|base.B2i32(az == 0) != 0 {
		goto ay
	}
	aA = K
az:
	cf = m.G1
	if cf == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cp = m.G1
	if cp == 1 {
		g = d
		h = c
		i = y
		j = n
		k = J
		l = 4
		goto a
	}
	o = aC
	goto I
au:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	K = b3
	aa = b4
	goto av
aB:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = K
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aa
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 8
	aC = 0
	goto e
aw:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	az = cc
	goto ax
ay:
	m.StepsLeft = b - 1
	cd = Fn6838(m, K, aa, 2)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto aB
	}
	aA = cd
	goto az
aA:
	aC = aA
	goto e
J:
	if o == 2 {
		p = y
		A = o
		goto c
	}
	aD = 0
	aE = base.B2i32(o&1 == aD)
	if aE != aD {
		ab = aE
		goto K
	}
	p = o >> 1
	A = o
	goto c
L:
	m.StepsLeft = b - 1
	cs = Fn4254(m, o)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		g = d
		h = c
		i = ab
		j = n
		k = o
		l = 5
		goto a
	}
	aF = cs
	goto M
N:
	m.StepsLeft = b - 1
	cv = Fn1952(m, d, c, n, p)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		g = d
		h = c
		i = p
		j = n
		k = A
		l = 6
		goto a
	}
	L = cv
	goto O
P:
	if L != 0 {
		aO = L
		goto ac
	}
	cy = *(*int32)(unsafe.Add(a, _consts[17]))
	N = 0
	B = cy
	goto Q
R:
	m.StepsLeft = b - 1
	cA = Fn1919(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = d
		h = c
		i = p
		j = N
		k = B
		l = 7
		goto a
	}
	O = cA
	goto S
T:
	if O < 0 {
		C = N
		goto f
	}
	aG = O & 16777215
	cD = *(*int32)(unsafe.Add(a, _consts[19]))
	if cD <= aG {
		C = 0
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[20])))
	C = cE
f:
	cF = *(*int32)(unsafe.Add(a, _consts[21]))
	if cF != C {
		goto aC
	}
	aH = 16939730
aD:
	P = 0
	Q = aH
	ac = C
	goto U
aC:
	cG = *(*int32)(unsafe.Add(a, uint32(C+4)))
	aH = cG
	goto aD
V:
	m.StepsLeft = b - 1
	cI = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = P
		h = c
		i = Q
		j = ac
		k = B
		l = 8
		goto a
	}
	R = cI
	goto W
X:
	if R < 0 {
		s = P
		goto g
	}
	aI = R & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	if cL <= aI {
		s = 0
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[20])))
	s = cM
g:
	aJ = 16939730
	aK = *(*int32)(unsafe.Add(a, _consts[21]))
	cN = base.B2i32(aK == s)
	if aK == s {
		goto aE
	}
	cO = *(*int32)(unsafe.Add(a, uint32(s+4)))
	aL = cO
aF:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	aM = s
	aN = aJ
	ad = cN
	goto Y
aE:
	aL = aJ
	goto aF
Z:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16807212, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = aM
		h = aN
		i = Q
		j = ad
		k = B
		l = 9
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.G0 = r + 16
	m.StepsLeft = b
	return aO
}
func Fn2467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, bk, bl, bm, bn, bo, p, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, O, v, d, x, e, y, z, aD, aE, A, r, bA, bB, bC int32
	var bD, bE, bF, bG, f, bH, bI, aF, bJ, P, w, bK, aG, bL, bM, bN int32
	var bO, bP, aH, bQ, bR, Q, ah, bS, bT, bU, bV, bW, bX, bY, bZ, aI int32
	var b0, b1, aJ, b2, b3, b4, b5, b6, b7, b8, aK, b9, ca, cb, aL, cc int32
	var c, cd, ai, ce, cf, R, cg, ch, aM, ci, aj, cj, ck, I, cl, aN int32
	var cm, ak, cn, co, cp, cq, cr, aO, cs, ct, aP, al, cu, cv, cw, cx int32
	var cy, cz, cA, am, cB, cC, S, cD, aQ, cE, cF, s, cG, cH, an, cI int32
	var cJ, aR, cK, cL, cM, aS, aT, aU, cN, cO, cP, cQ, cR, cS, aV, cT int32
	var cU, cV, aW, cW, B, cX, C, cY, cZ, c0, c1, c2, c3, aX, c4, c5 int32
	var T, ao, c6, c7, c8, c9, da, db, dc, dd, aY, aZ, de, df, a0, dg int32
	var a1, dh, di, dj, dk, dl, dm, a2, dn, do, dp, a3, dq, D, dr, a4 int32
	var ds, dt, du, a5, dv, a6, U, a7, ap, dw, dx, dy, o, dz, aq, dA int32
	var dB, dC, dD, dE, V, dF, dG, dH, dI, E, W, a8, a9, dJ, dK, dL int32
	var dM, dN, dO, dP, X, dQ, dR, ar, dS, J, F, Y, dT, ba, dU, bb int32
	var as, dV, dW, at, dX, bc, dY, Z, dZ, aa, d0, d1, bd, t, d2, au int32
	var av, d3, d4, be, bf, d5, aw, ax, d6, d7, d8, bg, ay, d9, az, aA int32
	var aB, aC, ea, eb, ec, ed, ee, ef, ab, eg, eh, ei, bh, ej, u, ek int32
	var el, G, bi, em, en, eo, ep, ac, eq, bj, er, es, et, ad, ae, eu int32
	var ev, ew, K, L, ex, ey, af, N, ez, eA, eB, eC, ag, eD, eE, eF int32
	var eG, eH, g, h, i, j, k, l, n, eI, eJ, eK, eL, eM, eN, q int32
	var eO, eP, eQ int32
	_ = cJ
	H = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	O = l0
	v = l1
	d = l2
	x = l3
	e = l4
	y = l5
	z = l6
	aD = H
	aE = H
	A = H
	r = H
o:
	bA = m.G1
	if bA == 2 {
		goto p
	}
	f = H
q:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	P = aD
	w = aE
s:
	bK = m.G1
	aG = 0
	if base.B2i32(bK == aG)|base.B2i32(f == aG) != 0 {
		goto t
	}
	c = O
u:
	cd = m.G1
	if cd != 0 {
		goto v
	}
	ai = base.B2i32(c == 2)
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	R = ai
y:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	aj = R
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	I = aj
C:
	cl = m.G1
	if I != 0 {
		goto D
	}
	aN = 1
E:
	if aN != 0 {
		goto F
	}
	C = I
G:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	D = A
I:
	dr = m.G1
	if D != 0 {
		goto J
	}
	a4 = 1
K:
	if a4 == 0 {
		goto b
	}
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	a5 = C
M:
	dv = m.G1
	if dv == 0 {
		goto N
	}
	ap = a5
O:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	o = ap
Q:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
	u = D
S:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto T
	}
	G = base.B2i32(e == 0)
U:
	if G != 0 {
		goto V
	}
	bi = 1
W:
	if bi != 0 {
		goto X
	}
	K = c
	L = d
Y:
	ex = m.G1
	if ex == 0 {
		goto Z
	}
	af = e
	N = G
aa:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 10) != 0 {
		goto ab
	}
ac:
	eB = m.G1
	if eB == 0 {
		goto ad
	}
	ag = af
ae:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 11) != 0 {
		goto af
	}
ag:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 12) != 0 {
		goto ah
	}
b:
	eH = m.G1
	if eH == 0 {
		goto ai
	}
aj:
	m.StepsLeft = b
	return
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 44
	bo = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+24))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+32))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+36))
	by = *(*int32)(unsafe.Add(a, uint32(p)+40))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+4))
	O = bp
	v = bz
	d = bq
	x = br
	e = bs
	y = bt
	z = bu
	aD = bv
	aE = bw
	A = bx
	r = by
	goto o
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = n
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = l
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 44
	m.StepsLeft = b
	return
p:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	f = bG
	goto q
r:
	bI = m.G0
	aF = bI - 16
	m.G0 = aF
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	P = bJ
	w = aF
	goto s
t:
	bL = m.G1
	if bL == 2 {
		goto ak
	}
	Q = O
	ah = P
al:
	bS = m.G1
	bT = m.G1
	if bT == 2 {
		goto am
	}
	aI = 0
an:
	if base.B2i32(bS == 0)|base.B2i32(aI == 0) != 0 {
		goto ao
	}
	aJ = Q
ap:
	b2 = m.G1
	if b2 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cc = m.G1
	if cc == 1 {
		g = O
		h = d
		i = e
		j = P
		k = A
		l = r
		n = 0
		goto a
	}
	c = aL
	goto u
ak:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 8
	bP = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Q = bQ
	ah = bR
	goto al
ar:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = Q
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = ah
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aL = 0
	goto f
am:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aI = bZ
	goto an
ao:
	m.StepsLeft = b - 1
	b0 = Fn6838(m, Q, ah, 2)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ar
	}
	aJ = b0
	goto ap
aq:
	aL = aJ
	goto f
v:
	ai = P
	goto w
x:
	if ai != 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, _consts[23]))
	R = cf
	goto y
z:
	m.StepsLeft = b - 1
	ch = Fn4428(m, c, R)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		g = c
		h = d
		i = e
		j = R
		k = A
		l = r
		n = aM
		goto a
	}
	aj = ch
	goto A
B:
	if aj == 0 {
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	I = ck
	goto C
D:
	aN = cl
	goto E
F:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 2) != 0 {
		goto as
	}
	B = I
at:
	cX = m.G1
	if cX == 0 {
		goto au
	}
av:
	C = B
	goto G
as:
	ak = 0
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	aP = ak
	al = ak
ax:
	cu = m.G1
	if cu == 2 {
		goto ay
	}
	am = ak
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
	S = aP
aB:
	cD = m.G1
	aQ = 0
	if base.B2i32(cD == aQ)|base.B2i32(am == aQ) != 0 {
		goto aC
	}
	s = S
aD:
	cG = m.G1
	if cG == 0 {
		goto aE
	}
	an = al
aF:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(am == 1) != 0 {
		goto aG
	}
aH:
	cL = m.G1
	if cL == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cW = m.G1
	if cW == 1 {
		g = c
		h = d
		i = e
		j = I
		k = A
		l = r
		n = 2
		goto a
	}
	B = aW
	goto at
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 8
	cr = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(aO)))
	ct = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	aP = cs
	al = ct
	goto ax
h:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aU
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aT
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aW = 0
	goto g
ay:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	am = cA
	goto az
aA:
	cC = *(*int32)(unsafe.Add(a, _consts[24]))
	S = cC
	goto aB
aC:
	m.StepsLeft = b - 1
	cE = Fn2815(m, S, 8, 40)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aS = S
		aT = al
		aU = 0
		goto h
	}
	s = cE
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(s+12))) = 2
	cH = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cH | 16777216
	an = s + 16
	goto aF
aG:
	m.StepsLeft = b - 1
	cJ = Fn5804(m, an, 17891568, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cK = m.G1
	if cK == aR {
		aS = s
		aT = an
		aU = aR
		goto h
	}
	goto aH
aI:
	cM = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cM | 32768
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	aW = s
	goto g
au:
	if B == 0 {
		goto i
	}
	if B&3 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B+4))) = 0
i:
	*(*int32)(unsafe.Add(a, uint32(z))) = B
	goto av
H:
	cZ = m.G1
	if cZ == 2 {
		goto aJ
	}
	T = C
	ao = c
aK:
	c6 = m.G1
	c7 = m.G1
	if c7 == 2 {
		goto aL
	}
	aY = 0
aM:
	if base.B2i32(c6 == 0)|base.B2i32(aY == 0) != 0 {
		goto aN
	}
	a0 = T
aO:
	dg = m.G1
	if dg == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dq = m.G1
	if dq == 1 {
		g = c
		h = d
		i = e
		j = C
		k = A
		l = r
		n = 3
		goto a
	}
	D = a3
	goto I
aJ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	c5 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	T = c4
	ao = c5
	goto aK
aQ:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aZ
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = T
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ao
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 8
	a3 = 0
	goto j
aL:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aY = dd
	goto aM
aN:
	aZ = 0
	m.StepsLeft = b - 1
	de = Fn3111(m, T, ao, aZ)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aQ
	}
	a0 = de
	goto aO
aP:
	if a0 != 0 {
		goto aR
	}
	a1 = 0
aS:
	a3 = a1
	goto j
aR:
	a1 = 6
	goto aS
J:
	a4 = dr
	goto K
L:
	m.StepsLeft = b - 1
	dt = Fn3127(m, C, c, 6)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		g = c
		h = d
		i = e
		j = C
		k = D
		l = r
		n = 4
		goto a
	}
	a5 = dt
	goto M
N:
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	U = c + 4
c:
	a7 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = a7
	ap = a7
	goto O
k:
	switch c {
	case 0:
		U = 18652948
		goto c
	default:
	case 6:
		goto aT
	}
	if c&1 != 0 {
		goto aU
	}
	a6 = 18654428
aV:
	U = a6
	goto c
aT:
	U = 18652944
	goto c
aU:
	a6 = 18652876
	goto aV
P:
	m.StepsLeft = b - 1
	dx = Fn2378(m, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = c
		h = d
		i = e
		j = ap
		k = D
		l = r
		n = 5
		goto a
	}
	o = dx
	goto Q
R:
	aq = 0
	dA = m.G1
	if dA == 2 {
		goto aW
	}
	E = c
	W = d
	a8 = aq
	a9 = aq
aX:
	dJ = m.G1
	if dJ == 2 {
		goto aY
	}
	X = aq
aZ:
	dQ = m.G1
	if dQ == 0 {
		goto a0
	}
	J = W
	F = a8
	Y = a9
a1:
	dT = m.G1
	if J != 0 {
		goto a2
	}
	ba = 1
a3:
	if ba != 0 {
		goto a4
	}
	bc = J
a5:
	dY = m.G1
	if dY != 0 {
		goto a6
	}
	Z = Y + 12
a7:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(X == 1) != 0 {
		goto a8
	}
	bd = Z
a9:
	t = bd
ba:
	d2 = m.G1
	if d2 == 0 {
		goto bb
	}
	au = E
	av = F
bc:
	d3 = m.G1
	if d3 == 0 {
		goto bd
	}
	ax = au
be:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(X == 2) != 0 {
		goto bf
	}
	bg = ax
bg:
	ay = bg
l:
	d9 = m.G1
	if d9 == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ej = m.G1
	if ej == 1 {
		g = c
		h = d
		i = e
		j = o
		k = D
		l = r
		n = 6
		goto a
	}
	u = bh
	goto S
aW:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 16
	dE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(V)))
	dG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	E = dF
	W = dI
	a8 = dG
	a9 = dH
	goto aX
d:
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = aC
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 4
	ef = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = az
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Y
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 16
	bh = 0
	goto m
aY:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	X = dP
	goto aZ
a0:
	dR = m.G0
	ar = dR - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = W
	dS = *(*int32)(unsafe.Add(a, _consts[25]))
	J = base.B2i32(W != 2)
	F = dS
	Y = ar
	goto a1
a2:
	ba = dT
	goto a3
a4:
	dU = m.G1
	bb = 0
	if base.B2i32(dU == bb)|base.B2i32(X == bb) != 0 {
		goto bi
	}
	at = J
bj:
	dX = m.G1
	if dX == 0 {
		t = at
		goto ba
	}
	bc = at
	goto a5
bi:
	as = 0
	m.StepsLeft = b - 1
	dV = Fn7115(m, E, F, as, as)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		az = E
		aA = J
		aB = F
		aC = as
		goto d
	}
	at = dV
	goto bj
a6:
	Z = bc
	goto a7
a8:
	aa = 1
	m.StepsLeft = b - 1
	d0 = Fn7112(m, E, F, aa, Z, aa)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == aa {
		az = E
		aA = Z
		aB = F
		aC = aa
		goto d
	}
	bd = d0
	goto a9
bb:
	au = 2
	av = base.B2i32(t == 10)
	goto bc
bd:
	if av != 0 {
		ay = au
		goto l
	}
	d4 = base.B2i32(t == 0)
	if t == 0 {
		aw = d4
		goto e
	}
	be = t & 3
	if be != 0 {
		aw = be
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	d5 = base.B2i32(bf&31 != 5)
	if bf&31 != 5 {
		aw = d5
		goto e
	}
	ay = t
	goto l
e:
	ax = aw
	goto be
bf:
	m.StepsLeft = b - 1
	d7 = Fn5972(m, t)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		az = ax
		aA = t
		aB = av
		aC = 2
		goto d
	}
	bg = d7
	goto bg
bh:
	m.G0 = Y + 16
	bh = ay
	goto m
T:
	G = r
	goto U
V:
	bi = ek
	goto W
X:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 7) != 0 {
		goto bk
	}
bl:
	eo = m.G1
	if eo == 0 {
		goto bm
	}
	ac = c
bn:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 8) != 0 {
		goto bo
	}
bp:
	es = m.G1
	if es == 0 {
		goto bq
	}
	ad = ac
	ae = d
br:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(f == 9) != 0 {
		goto bs
	}
bt:
	ew = m.G1
	if ew == 0 {
		goto b
	}
	K = ad
	L = ae
	goto Y
bk:
	m.StepsLeft = b - 1
	Fn2467(m, c, v, d, x, e, y, z)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		g = c
		h = d
		i = e
		j = o
		k = u
		l = G
		n = 7
		goto a
	}
	goto bl
bm:
	ep = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ac = ep
	goto bn
bo:
	bj = 1
	m.StepsLeft = b - 1
	Fn2468(m, ac, o, v, bj, y)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == bj {
		g = ac
		h = d
		i = e
		j = o
		k = u
		l = G
		n = 8
		goto a
	}
	goto bp
bq:
	et = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ad = et
	ae = base.B2i32(x&-3 != 0)
	goto br
bs:
	m.StepsLeft = b - 1
	Fn2469(m, ad, o, u, v, ae)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		g = ad
		h = ae
		i = e
		j = o
		k = u
		l = G
		n = 9
		goto a
	}
	goto bt
Z:
	ey = *(*int32)(unsafe.Add(a, uint32(w)+12))
	af = ey
	N = base.B2i32(x&-3 != 0)
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2469(m, af, o, u, v, N)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = K
		h = L
		i = af
		j = o
		k = u
		l = N
		n = 10
		goto a
	}
	goto ac
ad:
	eC = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ag = eC
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2468(m, ag, o, v, 0, y)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		g = K
		h = L
		i = ag
		j = o
		k = u
		l = N
		n = 11
		goto a
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2467(m, K, v, L, x, 0, y, z)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = K
		h = L
		i = ag
		j = o
		k = u
		l = N
		n = 12
		goto a
	}
	goto b
ai:
	m.G0 = w + 16
	goto aj
}
func Fn2569(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bN, bO, bP, bQ, bR, w, bS, bT, bU, bV, bW, bX, c, aY, r int32
	var P, aZ, s, bY, bZ, b0, b1, b2, b3, b4, g, b5, b6, a0, Q, d int32
	var b7, a1, R, a2, B, S, b8, a3, am, b9, a4, ca, cb, T, cc, cd int32
	var ce, cf, cg, U, ch, ci, cj, ck, t, x, C, a5, cl, cm, cn, co int32
	var cp, cq, cr, an, cs, y, ct, cu, a6, a7, a8, V, W, cv, ao, a9 int32
	var cw, ba, cx, cy, cz, bb, cA, bc, X, Y, cB, cC, ap, cD, bd, cE int32
	var cF, be, bf, bg, bh, cG, cH, cI, cJ, cK, cL, Z, cM, cN, cO, bi int32
	var bj, cP, h, cQ, bk, cR, cS, bl, aq, bm, cT, bn, ar, as, bo, e int32
	var f, at, cU, cV, au, aa, cW, cX, cY, bp, cZ, av, bq, aw, br, ab int32
	var ax, ac, ay, c0, c1, c2, z, D, E, F, G, c3, c4, c5, az, aA int32
	var aB, aC, aD, c6, bs, c7, c8, c9, da, db, dc, dd, bt, de, df, dg int32
	var dh, di, dj, dk, bu, dl, dm, aE, dn, bv, bw, do, dp, dq, dr, ds int32
	var dt, du, bx, dv, dw, dx, dy, dz, dA, dB, aF, H, ad, ae, aG, dC int32
	var af, dD, aH, I, dE, aI, by, dF, dG, aJ, bz, dH, dI, aK, bA, dJ int32
	var dK, bB, ag, dL, aL, aM, ah, aN, dM, dN, dO, j, u, J, i, K int32
	var dP, bC, bD, dQ, aO, bE, dR, bF, dS, dT, bG, ai, bH, dU, bI, aP int32
	var bJ, dV, bK, bL, L, dW, bM, aj, N, O, dX, ak, dY, aQ, aR, dZ int32
	var d0, aS, d1, aT, d2, d3, al, d4, d5, d6, aU, aV, d7, d8, aW, aX int32
	var d9, ea, eb, k, l, n, o, p, q, ec, ed, ee, ef, eg, eh, A int32
	var ei, ej, ek int32
	v = 0
	bN = m.G1
	if bN == 2 {
		goto j
	}
	c = l0
	aY = v
	r = v
	P = v
	aZ = v
	s = v
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	g = v
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	Q = aY
	d = aZ
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	B = Q
	S = P
q:
	b8 = m.G1
	if B != 0 {
		goto r
	}
	a3 = 1
s:
	am = 0
	b9 = m.G1
	if base.B2i32(b9 == am)|base.B2i32(g == am) != 0 {
		goto t
	}
	a4 = am
u:
	if a4 != 0 {
		goto v
	}
w:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	h = B
y:
	cQ = m.G1
	if cQ == 0 {
		goto z
	}
	e = r
	f = S
	at = s
A:
	cU = m.G1
	if cU == 0 {
		goto B
	}
	aa = at
C:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
E:
	cY = m.G1
	if cY == 0 {
		j = c
		u = h
		J = e
		i = f
		K = aa
		goto b
	}
	bp = aa
F:
	cZ = m.G1
	if cZ == 0 {
		goto G
	}
	ab = c
	ax = h
	ac = e
	ay = bp
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	z = ab
	D = ax
	E = ac
	F = f
	G = ay
c:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	az = z
	aA = D
	aB = E
	aC = F
	aD = G
O:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	dB = m.G1
	if dB == 0 {
		goto R
	}
	aF = az
	H = aA
	ad = aB
	ae = aC
	aG = aD
S:
	dC = m.G1
	if dC == 0 {
		goto T
	}
	ah = aF
	aN = H
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	j = ah
	u = aN
	J = ad
	i = ae
	K = aG
b:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	aj = u
	N = J
	O = K
Z:
	dX = m.G1
	if dX == 0 {
		goto aa
	}
	ak = aj
ab:
	dY = m.G1
	if dY == 0 {
		goto ac
	}
	aR = ak
ad:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(g == 7) != 0 {
		goto ae
	}
af:
	aS = aR
e:
	d1 = m.G1
	if d1 == 0 {
		goto ag
	}
	aT = aS
ah:
	d2 = m.G1
	if d2 == 0 {
		goto ai
	}
	al = j
aj:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(g == 8) != 0 {
		goto ak
	}
al:
	d6 = m.G1
	if d6 == 0 {
		goto am
	}
	aU = al
	aV = aT
an:
	d7 = m.G1
	if d7 == 0 {
		goto ao
	}
	aW = aU
	aX = aV
ap:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(g == 9) != 0 {
		goto aq
	}
ar:
	eb = m.G1
	if eb == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(w)))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bS
	aY = bX
	r = bT
	P = bU
	aZ = bV
	s = bW
	goto k
a:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = q
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = p
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 24
	m.StepsLeft = b
	return 0
l:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	g = b4
	goto m
n:
	b6 = m.G0
	a0 = b6 + -64
	m.G0 = a0
	Q = base.B2i32(c == 0)
	d = a0
	goto o
p:
	if Q != 0 {
		z = c
		D = Q
		E = r
		F = P
		G = s
		goto c
	}
	a1 = c & 3
	if a1 != 0 {
		z = c
		D = a1
		E = r
		F = P
		G = s
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = R & 2048
	if a2 != 0 {
		z = c
		D = a2
		E = r
		F = R
		G = s
		goto c
	}
	B = base.B2i32(R&16415 != 16389)
	S = R
	goto q
r:
	a3 = b8
	goto s
t:
	a4 = a3
	goto u
v:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		k = c
		l = B
		n = r
		o = S
		p = s
		q = 0
		goto a
	}
	goto w
x:
	T = 0
	cc = m.G1
	if cc == 2 {
		goto at
	}
	t = c
	x = 17890832
	C = T
	a5 = T
au:
	cl = m.G1
	if cl == 2 {
		goto av
	}
	an = T
aw:
	cs = m.G1
	if cs != 0 {
		goto ax
	}
	y = base.B2i32(t == 0)
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	a8 = T
	V = C
	W = y
aA:
	cv = m.G1
	if cv == 0 {
		goto aB
	}
aC:
	cw = m.G1
	ba = 0
	if base.B2i32(cw == ba)|base.B2i32(an == ba) != 0 {
		goto aD
	}
aE:
	cy = m.G1
	if cy == 0 {
		goto aF
	}
aG:
	cz = m.G1
	if cz == 0 {
		goto aH
	}
	X = V
	Y = W
d:
	cB = m.G1
	if cB == 0 {
		goto aI
	}
	ap = x
aJ:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(an == 1) != 0 {
		goto aK
	}
aL:
	cF = m.G1
	if cF == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bj = 1
	cP = m.G1
	if cP == bj {
		k = c
		l = B
		n = r
		o = S
		p = s
		q = bj
		goto a
	}
	h = bi
	goto y
at:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 16
	cg = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(U)))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(U)+12))
	t = ch
	x = ci
	C = ck
	a5 = cj
	goto au
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = bh
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = t
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bf
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	bi = 0
	goto f
av:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	an = cr
	goto aw
ax:
	y = a5
	goto ay
az:
	if y != 0 {
		X = C
		Y = y
		goto d
	}
	if t&3 != 0 {
		X = C
		Y = y
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if cu&31 != 12 {
		X = C
		Y = y
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t+16)))
	a7 = a6 & -2
	a8 = a7
	V = a6
	W = a7
	goto aA
aB:
	ao = a8
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == ao {
		goto aG
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(ao+52)))
	if a9 != 0 {
		ao = a9
		goto aN
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2371(m, W, x)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		be = x
		bf = V
		bg = W
		bh = 0
		goto g
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bb = t + 20
	if V&1 != 0 {
		goto aO
	}
	cA = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cA
aP:
	bi = bc
	goto f
aO:
	bc = bb
	goto aP
aI:
	cC = *(*int32)(unsafe.Add(a, uint32(x)))
	ap = cC
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2372(m, t, ap)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cE = m.G1
	if cE == bd {
		be = ap
		bf = X
		bg = Y
		bh = bd
		goto g
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	cR = base.B2i32(bk == 0)
	if bk == 0 {
		az = c
		aA = h
		aB = r
		aC = cR
		aD = s
		goto O
	}
	cS = m.G0
	bl = 16
	aq = cS - bl
	m.G0 = aq
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bm
	cT = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	bn = *(*int32)(unsafe.Add(a, uint32(cT+8)))
	m.G0 = aq + bl
	ar = h + 8
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto aQ
	}
	bo = bn
aR:
	*(*int32)(unsafe.Add(a, uint32(ar))) = bo
	e = bn
	f = as
	at = ar
	goto A
aQ:
	bo = as
	goto aR
B:
	if f != 0 {
		bp = at
		goto F
	}
	cV = base.B2i32(e == 0)
	if e == 0 {
		j = c
		u = h
		J = e
		i = f
		K = cV
		goto b
	}
	au = e & 3
	if au != 0 {
		j = c
		u = h
		J = e
		i = f
		K = au
		goto b
	}
	aa = au
	goto C
D:
	m.StepsLeft = b - 1
	Fn2819(m, c, e)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		k = c
		l = h
		n = e
		o = f
		p = aa
		q = 2
		goto a
	}
	goto E
G:
	av = base.B2i32(e == f)
	if e == f {
		j = c
		u = h
		J = e
		i = f
		K = av
		goto b
	}
	bq = h + 16
	aw = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = *(*int32)(unsafe.Add(a, _consts[26]))
	if aw != 0 {
		aF = c
		H = aw
		ad = br
		ae = f
		aG = av
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	ab = d + 32
	ax = aw
	ac = br
	ay = av
	goto H
I:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16957885, ab)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		k = ab
		l = ax
		n = ac
		o = f
		p = ay
		q = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn2455(m, z)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		k = z
		l = D
		n = E
		o = F
		p = G
		q = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bs = 0
	c7 = m.G1
	if c7 == 2 {
		goto aS
	}
	bt = bs
aT:
	de = m.G1
	if de == 2 {
		goto aU
	}
	bu = bs
aV:
	dl = m.G1
	if dl == 0 {
		goto aW
	}
	aE = bt
aX:
	dn = m.G1
	bv = 0
	if base.B2i32(dn == bv)|base.B2i32(bu == bv) != 0 {
		goto aY
	}
aZ:
	dp = m.G1
	if dp == 0 {
		goto a0
	}
a1:
	dA = m.G1
	if dA == 1 {
		k = az
		l = aA
		n = aB
		o = aC
		p = aD
		q = 5
		goto a
	}
	goto Q
aS:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bt = dd
	goto aT
a2:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bw
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + bx
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aE
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + bx
	goto a1
aU:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	bu = dk
	goto aV
aW:
	dm = *(*int32)(unsafe.Add(a, _consts[26]))
	aE = dm
	goto aX
aY:
	bw = 0
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16778464, bw)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto a2
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	af = 0
	dD = m.G0
	aH = dD - 16
	if 174 < uint32(H) {
		goto a3
	}
	I = H
a4:
	if I == 0 {
		aL = af
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, _consts[27]))
	if uint32(dE) <= uint32(I) {
		aL = af
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = aI
	by = aI + 20
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(aI+16))))
	if dF&1 == 0 {
		goto a5
	}
	aJ = by
a6:
	bz = int32(uint32(I) >> 9)
	dH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if uint32(dH) <= uint32(bz) {
		ag = af
		goto i
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aJ+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(dI+bz<<2)))
	if aK == 0 {
		ag = af
		goto i
	}
	bA = aK + 20
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aK+16))))
	if dJ&1 != 0 {
		goto a7
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = dK
a8:
	ag = bB + I&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aH + 12
	if ag == 0 {
		goto a9
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	aL = dL
h:
	aM = aL
ba:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	ah = d + 48
	aN = aM
	goto U
a3:
	I = int32(uint32(H) >> 4)
	goto a4
a5:
	dG = *(*int32)(unsafe.Add(a, uint32(by)))
	aJ = dG
	goto a6
a7:
	bB = bA
	goto a8
a9:
	aM = 0
	goto ba
V:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16958033, ah)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = ah
		l = aN
		n = ad
		o = ae
		p = aG
		q = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bC = 16
	bD = u + bC
	dQ = m.G0
	aO = dQ - bC
	m.G0 = aO
	bE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bE
	dR = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	m.StepsLeft = b - 1
	bF = Fn6958(m, dR)
	a = m.M
	b = m.StepsLeft
	if bF != 0 {
		goto bb
	}
	bG = 0
bc:
	m.G0 = aO + 16
	*(*int32)(unsafe.Add(a, uint32(bD))) = bG
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = bH
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = bH
	dU = m.G0
	bI = 16
	aP = dU - bI
	m.G0 = aP
	bJ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bJ
	dV = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	bK = *(*int32)(unsafe.Add(a, uint32(dV+8)))
	m.G0 = aP + bI
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bL = u + 8
	L = *(*int32)(unsafe.Add(a, uint32(bL)))
	dW = base.B2i32(bK == L)
	if bK == L {
		goto bd
	}
	bM = L
be:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	aj = L
	N = dW
	O = base.B2i32(L == 0)
	goto Z
bb:
	dS = *(*int32)(unsafe.Add(a, uint32(bF+8)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS+32)))
	bG = dT
	goto bc
bd:
	bM = i
	goto be
aa:
	if O != 0 {
		aT = aj
		goto ah
	}
	if N == 0 {
		aU = j
		aV = aj
		goto an
	}
	ak = base.B2i32(i == 0)
	goto ab
ac:
	if ak != 0 {
		aS = ak
		goto e
	}
	aQ = i & 3
	if aQ != 0 {
		aS = aQ
		goto e
	}
	aR = aQ
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn2819(m, j, i)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		k = j
		l = aR
		n = N
		o = i
		p = O
		q = 7
		goto a
	}
	goto af
ag:
	m.G0 = d - -64
	m.StepsLeft = b
	return j
ai:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	d3 = *(*int32)(unsafe.Add(a, _consts[26]))
	al = d3
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, al, 16855784, d)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		k = al
		l = aT
		n = N
		o = i
		p = O
		q = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aV
	d8 = *(*int32)(unsafe.Add(a, _consts[26]))
	aW = d8
	aX = d + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn2345(m, aW, 16957917, aX)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		k = aW
		l = aX
		n = N
		o = i
		p = O
		q = 9
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2711(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bO, da, db, dc, dd, de, a5, df, dg, dh, bP, l, ak, di, dj, dk int32
	var dl, dm, dn, do, d, dp, dq, al, c, bQ, dr, ds, dt, E, du, bR int32
	var dv, bS, dw, dx, a6, dy, F, dz, a7, dA, dB, dC, dD, dE, G, dF int32
	var dG, dH, dI, dJ, am, a8, a9, ba, bb, dK, dL, dM, dN, dO, dP, dQ int32
	var dR, bT, bU, dS, dT, bV, dU, dV, dW, dX, dY, dZ, d0, H, d1, d2 int32
	var d3, bW, bX, d4, bc, d5, an, d6, bd, d7, d8, d9, ea, eb, bY, ec int32
	var ed, ao, bZ, ee, ef, eg, eh, ei, ej, ek, b0, el, b1, p, b2, em int32
	var en, eo, b3, ep, eq, be, er, b4, es, et, eu, ev, ew, ex, ey, b5 int32
	var ez, eA, eB, b6, eC, b7, eD, eE, eF, b8, b9, ap, g, eG, aq, eH int32
	var eI, eJ, eK, eL, ar, eM, eN, eO, eP, e, ca, cb, I, eQ, eR, eS int32
	var eT, eU, eV, eW, v, eX, eY, cc, cd, as, bf, eZ, ce, bg, e0, cf int32
	var e1, e2, n, e3, at, e4, au, cg, ch, J, bh, e5, e6, ci, e7, K int32
	var e8, e9, fa, av, aw, fb, fc, fd, cj, q, w, x, y, fe, ff, fg int32
	var ax, fh, fi, fj, ck, fk, L, N, O, P, Q, fl, fm, fn, fo, fp int32
	var fq, ay, fr, fs, ft, cl, fu, bi, fv, cm, bj, fw, cn, fx, fy, R int32
	var fz, co, fA, fB, fC, bk, fD, az, fE, bl, fF, fG, fH, fI, fJ, S int32
	var fK, fL, fM, fN, fO, aA, bm, bn, bo, bp, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, cp, cq, fX, fY, cr, fZ, f0, f1, f2, f3, f4, f5, T, f6 int32
	var f7, f8, cs, f9, bq, ga, aB, gb, br, gc, gd, ge, gf, gg, ct, gh int32
	var gi, aC, cu, gj, gk, gl, gm, gn, gp, gq, cv, gr, cw, r, cx, gs int32
	var gt, gu, cy, gv, gw, bs, gx, cz, gy, gz, gA, gB, gC, gD, gE, cA int32
	var gF, gG, gH, cB, gI, cC, gJ, gK, cD, bt, aD, gL, aE, gM, gN, gO int32
	var gP, gQ, aF, gR, gS, gT, gU, f, cE, cF, U, gV, gW, gX, gY, gZ int32
	var g0, g1, z, g2, g3, cG, cH, aG, bu, g4, cI, bv, g5, cJ, g6, g7 int32
	var o, g8, aH, g9, aI, cK, cL, V, bw, ha, hb, cM, hc, W, hd, he int32
	var hf, aJ, aK, hg, hh, hi, cN, s, A, B, C, hj, hk, hl, aL, hm int32
	var hn, ho, cO, hp, X, Y, Z, aa, ab, hq, hr, hs, ht, hu, hv, aM int32
	var hw, hx, hy, cP, hz, D, hA, cQ, hB, hC, aN, hD, aO, hE, hF, hG int32
	var hH, hI, bx, hJ, hK, hL, ac, cR, cS, hM, hN, hO, hP, hQ, hR, hS int32
	var ad, hT, hU, cT, cU, t, cV, ae, hV, hW, hX, cW, hY, hZ, by, h0 int32
	var aP, h1, af, h2, h3, cX, h4, aQ, h5, cY, h6, aR, h7, h8, h9, bz int32
	var ia, bA, ib, ic, id, aS, aT, aU, ie, ig, ih, ii, ij, ik, bB, il int32
	var im, in, cZ, io, bC, ip, aV, iq, aW, ir, is, it, iu, iv, bD, iw int32
	var ix, iy, ag, c0, c1, iz, iA, iB, iC, iD, iE, iF, ah, iG, iH, c2 int32
	var c3, u, c4, ai, iI, iJ, iK, c5, iL, iM, bE, iN, aX, iO, aj, iP int32
	var iQ, c6, iR, aY, iS, c7, iT, aZ, iU, iV, iW, bF, iX, bG, iY, iZ int32
	var i0, a0, a1, a2, i1, i2, i3, i4, i5, i6, bH, i7, i8, i9, c8, ja int32
	var bI, jb, a3, jc, jd, je, bJ, jf, bK, jg, jh, ji, jj, a4, bL, bM int32
	var jk, jl, jm, c9, jn, h, i, j, k, jo, jp, jq, jr, js, jt, bN int32
	var ju, jv, jw int32
	bO = 0
	da = m.G1
	if da == 2 {
		goto v
	}
	bP = l0
	l = l1
	ak = l2
w:
	di = m.G1
	if di == 2 {
		goto x
	}
	d = bO
y:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	c = bP
	bQ = bO
A:
	dr = m.G1
	if dr == 0 {
		goto B
	}
	E = ak
C:
	du = m.G1
	if E != 0 {
		goto D
	}
	bR = 1
E:
	if bR != 0 {
		goto F
	}
	F = E
G:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	bc = l
I:
	d5 = m.G1
	if d5 == 0 {
		goto J
	}
	an = bc
K:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 2) != 0 {
		goto L
	}
	b7 = an
M:
	eD = m.G1
	if eD == 0 {
		goto N
	}
	b8 = b7
	b9 = F
O:
	ap = b8
	g = b9
P:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(d == 3) != 0 {
		goto Q
	}
	bi = ap
R:
	fv = m.G1
	if fv == 0 {
		goto S
	}
	bj = bi
T:
	fw = m.G1
	if fw == 0 {
		goto U
	}
	R = bj
V:
	fz = m.G1
	if R != 0 {
		goto W
	}
	co = 1
X:
	if co != 0 {
		goto Y
	}
	az = R
Z:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(d == 5) != 0 {
		goto aa
	}
	bq = az
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	aB = bq
ad:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 6) != 0 {
		goto ae
	}
	cC = aB
af:
	gJ = m.G1
	if gJ == 0 {
		goto ag
	}
	cD = g
ah:
	bt = cC
	aD = cD
ai:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
	D = aD
ak:
	hA = m.G1
	if hA == 0 {
		goto al
	}
	aN = bt
am:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	bC = aN
ao:
	ip = m.G1
	if ip == 0 {
		goto ap
	}
	aV = bC
aq:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(d == 9) != 0 {
		goto ar
	}
	bI = aV
as:
	jb = m.G1
	if jb == 0 {
		goto at
	}
	a3 = bI
au:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	bJ = a3
aw:
	jf = m.G1
	if jf != 0 {
		goto ax
	}
	bK = base.B2i32(0 <= bJ)
ay:
	jg = m.G1
	if jg == 0 {
		goto az
	}
	a4 = c
	bL = bK
	bM = D
aA:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(d == 11) != 0 {
		goto aB
	}
aC:
	jm = m.G1
	if jm == 0 {
		goto aD
	}
	c9 = a4
aE:
	jn = m.G1
	if jn == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(a5)))
	dg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	bP = df
	l = dg
	ak = dh
	goto w
a:
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = k
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + 4
	jt = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = h
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = j
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 12
	m.StepsLeft = b
	return 0
x:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	d = do
	goto y
z:
	dq = m.G0
	al = dq - 32
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = l
	c = al
	bQ = base.B2i32(l == 0)
	goto A
B:
	if bQ != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if ds&31 == 5 {
		ap = l
		g = ak
		goto P
	}
h:
	dt = *(*int32)(unsafe.Add(a, _consts[29]))
	E = dt
	goto C
D:
	bR = du
	goto E
F:
	dv = m.G1
	bS = 0
	if base.B2i32(dv == bS)|base.B2i32(d == bS) != 0 {
		goto aG
	}
	a6 = E
aH:
	dy = m.G1
	if dy == 0 {
		goto aI
	}
aJ:
	F = a6
	goto G
aG:
	m.StepsLeft = b - 1
	dw = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		h = c
		i = l
		j = E
		k = 0
		goto a
	}
	a6 = dw
	goto aH
aI:
	*(*int32)(unsafe.Add(a, _consts[29])) = a6
	goto aJ
H:
	a7 = 0
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	am = l
	a8 = F
	a9 = a7
	ba = a7
	bb = l
aL:
	dK = m.G1
	dL = m.G1
	if dL == 2 {
		goto aM
	}
	bT = a7
aN:
	if base.B2i32(dK == 0)|base.B2i32(bT == 0) != 0 {
		goto aO
	}
	bV = am
aP:
	dU = m.G1
	if dU == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bX = 1
	d4 = m.G1
	if d4 == bX {
		h = c
		i = l
		j = F
		k = bX
		goto a
	}
	bc = bW
	goto I
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(G)))
	dG = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(G)+16))
	am = dF
	a8 = dG
	a9 = dH
	ba = dI
	bb = dJ
	goto aL
aR:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bU
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ba
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = bb
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	bW = 0
	goto i
aM:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bT = dR
	goto aN
aO:
	bU = 0
	m.StepsLeft = b - 1
	dS = Fn6990(m, am, a8, a9, ba, bb, bU)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto aR
	}
	bV = dS
	goto aP
aQ:
	bW = bV
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	an = c + 16
	goto K
L:
	bd = 0
	d7 = m.G1
	if d7 == 2 {
		goto aS
	}
	ao = an
	bZ = bd
aT:
	ee = m.G1
	if ee == 2 {
		goto aU
	}
	b0 = bd
aV:
	el = m.G1
	if el == 0 {
		goto aW
	}
	p = bZ
	b2 = bd
aX:
	em = m.G1
	if em == 0 {
		goto aY
	}
aZ:
	eo = m.G1
	b3 = 0
	if base.B2i32(eo == b3)|base.B2i32(b0 == b3) != 0 {
		goto a0
	}
	be = p
a1:
	er = m.G1
	if er == 0 {
		goto a2
	}
a3:
	b4 = be
a4:
	es = m.G1
	if es == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = m.G1
	if eC == 1 {
		h = c
		i = an
		j = F
		k = 2
		goto a
	}
	b7 = b6
	goto M
aS:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 8
	eb = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(bY)))
	ed = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	ao = ec
	bZ = ed
	goto aT
a6:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ao
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = p
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 8
	b6 = 0
	goto j
aU:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	b0 = ek
	goto aV
aW:
	b1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	p = b1
	b2 = base.B2i32(b1 == 0)
	goto aX
aY:
	if b2 != 0 {
		goto k
	}
	if p&3 != 0 {
		goto k
	}
	en = *(*int32)(unsafe.Add(a, uint32(p)))
	if en&31 == 5 {
		b4 = p
		goto a4
	}
k:
	goto aZ
a0:
	m.StepsLeft = b - 1
	ep = Fn4447(m, p, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto a6
	}
	be = ep
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(ao))) = be
	goto a3
a5:
	b6 = b4
	goto j
N:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b8 = eF
	b9 = eE
	goto O
Q:
	aq = 0
	eH = m.G1
	if eH == 2 {
		goto a7
	}
	e = ap
	ca = aq
	cb = aq
	I = aq
a8:
	eQ = m.G1
	if eQ == 2 {
		goto a9
	}
	v = aq
ba:
	eX = m.G1
	if eX == 0 {
		goto bb
	}
	as = ca
	bf = cb
bc:
	eZ = m.G1
	if as != 0 {
		goto bd
	}
	ce = 1
be:
	bg = 0
	e0 = m.G1
	if base.B2i32(e0 == bg)|base.B2i32(v == bg) != 0 {
		goto bf
	}
	cf = bg
bg:
	if cf != 0 {
		goto bh
	}
	n = bf
bi:
	e3 = m.G1
	if e3 != 0 {
		goto bj
	}
	at = base.B2i32(n&-3 == 0)
bk:
	e4 = m.G1
	if e4 == 0 {
		goto bl
	}
	J = at
	bh = I
bm:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(v == 1) != 0 {
		goto bn
	}
	K = bh
bo:
	e8 = m.G1
	if e8 == 0 {
		goto bp
	}
	av = J
	aw = n
bq:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(v == 2) != 0 {
		goto br
	}
	cj = e
bs:
	q = cj
	w = av
	x = aw
	y = K
d:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(v == 3) != 0 {
		goto bt
	}
	ax = q
bu:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(v == 4) != 0 {
		goto bv
	}
	ck = ax
bw:
	fk = m.G1
	if fk == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fu = m.G1
	if fu == 1 {
		h = c
		i = ap
		j = g
		k = 3
		goto a
	}
	bi = cl
	goto R
a7:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 16
	eL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	eN = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	e = eM
	ca = eN
	cb = eP
	I = eO
	goto a8
b:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = Q
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = L
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = P
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cl = 0
	goto l
a9:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	v = eW
	goto ba
bb:
	eY = *(*int32)(unsafe.Add(a, uint32(e)))
	cc = 127
	cd = int32(uint32(eY)>>22) & cc
	as = base.B2i32(cd != cc)
	bf = cd
	goto bc
bd:
	ce = eZ
	goto be
bf:
	cf = ce
	goto bg
bh:
	m.StepsLeft = b - 1
	e1 = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		L = e
		N = as
		O = bf
		P = I
		Q = 0
		goto b
	}
	n = e1
	goto bi
bj:
	at = as
	goto bk
bl:
	if at != 0 {
		q = e
		w = at
		x = n
		y = I
		goto d
	}
	au = *(*int32)(unsafe.Add(a, _consts[30]))
	if au == n {
		q = e
		w = au
		x = n
		y = I
		goto d
	}
	m.StepsLeft = b - 1
	cg = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	ch = base.B2i32(cg == 0)
	if cg == 0 {
		q = e
		w = au
		x = n
		y = ch
		goto d
	}
	J = au
	bh = ch
	goto bm
bn:
	m.StepsLeft = b - 1
	e6 = Fn5896(m, e)
	a = m.M
	b = m.StepsLeft
	ci = 1
	e7 = m.G1
	if e7 == ci {
		L = e
		N = J
		O = n
		P = bh
		Q = ci
		goto b
	}
	K = e6
	goto bo
bp:
	if K != 0 {
		q = e
		w = J
		x = n
		y = K
		goto d
	}
	m.StepsLeft = b - 1
	e9 = Fn1926(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fa = Fn1926(m, J)
	a = m.M
	b = m.StepsLeft
	av = fa
	aw = e9
	goto bq
br:
	m.StepsLeft = b - 1
	fc = Fn5920(m, e, aw, av)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		L = e
		N = av
		O = aw
		P = K
		Q = 2
		goto b
	}
	cj = fc
	goto bs
bt:
	m.StepsLeft = b - 1
	ff = Fn2636(m, q)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		L = q
		N = w
		O = x
		P = y
		Q = 3
		goto b
	}
	ax = ff
	goto bu
bv:
	m.StepsLeft = b - 1
	fi = Fn5926(m, ax)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		L = ax
		N = w
		O = x
		P = y
		Q = 4
		goto b
	}
	ck = fi
	goto bw
bx:
	cl = ck
	goto l
S:
	cm = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cm
	*(*int32)(unsafe.Add(a, uint32(cm))) = bi
	bj = base.B2i32(g == 0)
	goto T
U:
	if bj != 0 {
		goto m
	}
	if g&3 != 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	fx = base.B2i32(cn&31 == 5)
	if cn&31 == 5 {
		bt = fx
		aD = g
		goto ai
	}
m:
	fy = *(*int32)(unsafe.Add(a, _consts[29]))
	R = fy
	goto V
W:
	co = fz
	goto X
Y:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(d == 4) != 0 {
		goto by
	}
	bk = R
bz:
	fD = m.G1
	if fD == 0 {
		goto bA
	}
bB:
	az = bk
	goto Z
by:
	m.StepsLeft = b - 1
	fB = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		h = c
		i = R
		j = g
		k = 4
		goto a
	}
	bk = fB
	goto bz
bA:
	*(*int32)(unsafe.Add(a, _consts[29])) = bk
	goto bB
aa:
	bl = 0
	fF = m.G1
	if fF == 2 {
		goto bC
	}
	aA = g
	bm = az
	bn = bl
	bo = bl
	bp = g
bD:
	fP = m.G1
	fQ = m.G1
	if fQ == 2 {
		goto bE
	}
	cp = bl
bF:
	if base.B2i32(fP == 0)|base.B2i32(cp == 0) != 0 {
		goto bG
	}
	cr = aA
bH:
	fZ = m.G1
	if fZ == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	f9 = m.G1
	if f9 == 1 {
		h = c
		i = az
		j = g
		k = 5
		goto a
	}
	bq = cs
	goto ab
bC:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 20
	fJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(S)))
	fL = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(S)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aA = fK
	bm = fL
	bn = fM
	bo = fN
	bp = fO
	goto bD
bJ:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cq
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bp
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 20
	cs = 0
	goto n
bE:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cp = fW
	goto bF
bG:
	cq = 0
	m.StepsLeft = b - 1
	fX = Fn6990(m, aA, bm, bn, bo, bp, cq)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto bJ
	}
	cr = fX
	goto bH
bI:
	cs = cr
	goto n
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	aB = c + 16
	goto ad
ae:
	br = 0
	gc = m.G1
	if gc == 2 {
		goto bK
	}
	aC = aB
	cu = br
bL:
	gj = m.G1
	if gj == 2 {
		goto bM
	}
	cv = br
bN:
	gr = m.G1
	if gr == 0 {
		goto bO
	}
	r = cu
	cx = br
bP:
	gs = m.G1
	if gs == 0 {
		goto bQ
	}
bR:
	gu = m.G1
	cy = 0
	if base.B2i32(gu == cy)|base.B2i32(cv == cy) != 0 {
		goto bS
	}
	bs = r
bT:
	gx = m.G1
	if gx == 0 {
		goto bU
	}
bV:
	cz = bs
bW:
	gy = m.G1
	if gy == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gI = m.G1
	if gI == 1 {
		h = c
		i = aB
		j = g
		k = 6
		goto a
	}
	cC = cB
	goto af
bK:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 8
	gg = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ct)))
	gi = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aC = gh
	cu = gi
	goto bL
bY:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aC
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = r
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cB = 0
	goto o
bM:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 4
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	cv = gq
	goto bN
bO:
	cw = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = cw
	cx = base.B2i32(cw == 0)
	goto bP
bQ:
	if cx != 0 {
		goto p
	}
	if r&3 != 0 {
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if gt&31 == 5 {
		cz = r
		goto bW
	}
p:
	goto bR
bS:
	m.StepsLeft = b - 1
	gv = Fn4447(m, r, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		goto bY
	}
	bs = gv
	goto bT
bU:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bs
	goto bV
bX:
	cB = cz
	goto o
ag:
	gK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cD = gK
	goto ah
aj:
	aE = 0
	gM = m.G1
	if gM == 2 {
		goto bZ
	}
	f = aD
	cE = aE
	cF = aE
	U = aE
b0:
	gV = m.G1
	if gV == 2 {
		goto b1
	}
	z = aE
b2:
	g2 = m.G1
	if g2 == 0 {
		goto b3
	}
	aG = cE
	bu = cF
b4:
	g4 = m.G1
	if aG != 0 {
		goto b5
	}
	cI = 1
b6:
	bv = 0
	g5 = m.G1
	if base.B2i32(g5 == bv)|base.B2i32(z == bv) != 0 {
		goto b7
	}
	cJ = bv
b8:
	if cJ != 0 {
		goto b9
	}
	o = bu
ca:
	g8 = m.G1
	if g8 != 0 {
		goto cb
	}
	aH = base.B2i32(o&-3 == 0)
cc:
	g9 = m.G1
	if g9 == 0 {
		goto cd
	}
	V = aH
	bw = U
ce:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(z == 1) != 0 {
		goto cf
	}
	W = bw
cg:
	hd = m.G1
	if hd == 0 {
		goto ch
	}
	aJ = V
	aK = o
ci:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(z == 2) != 0 {
		goto cj
	}
	cN = f
ck:
	s = cN
	A = aJ
	B = aK
	C = W
e:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(z == 3) != 0 {
		goto cl
	}
	aL = s
cm:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(z == 4) != 0 {
		goto cn
	}
	cO = aL
co:
	hp = m.G1
	if hp == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hz = m.G1
	if hz == 1 {
		h = c
		i = bt
		j = aD
		k = 7
		goto a
	}
	D = cP
	goto ak
bZ:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 16
	gQ = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(aF)))
	gS = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	gU = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	f = gR
	cE = gS
	cF = gU
	U = gT
	goto b0
c:
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ab
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 4
	hv = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = X
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aa
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 16
	cP = 0
	goto q
b1:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	z = g1
	goto b2
b3:
	g3 = *(*int32)(unsafe.Add(a, uint32(f)))
	cG = 127
	cH = int32(uint32(g3)>>22) & cG
	aG = base.B2i32(cH != cG)
	bu = cH
	goto b4
b5:
	cI = g4
	goto b6
b7:
	cJ = cI
	goto b8
b9:
	m.StepsLeft = b - 1
	g6 = Fn1919(m, f)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		X = f
		Y = aG
		Z = bu
		aa = U
		ab = 0
		goto c
	}
	o = g6
	goto ca
cb:
	aH = aG
	goto cc
cd:
	if aH != 0 {
		s = f
		A = aH
		B = o
		C = U
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, _consts[30]))
	if aI == o {
		s = f
		A = aI
		B = o
		C = U
		goto e
	}
	m.StepsLeft = b - 1
	cK = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	cL = base.B2i32(cK == 0)
	if cK == 0 {
		s = f
		A = aI
		B = o
		C = cL
		goto e
	}
	V = aI
	bw = cL
	goto ce
cf:
	m.StepsLeft = b - 1
	hb = Fn5896(m, f)
	a = m.M
	b = m.StepsLeft
	cM = 1
	hc = m.G1
	if hc == cM {
		X = f
		Y = V
		Z = o
		aa = bw
		ab = cM
		goto c
	}
	W = hb
	goto cg
ch:
	if W != 0 {
		s = f
		A = V
		B = o
		C = W
		goto e
	}
	m.StepsLeft = b - 1
	he = Fn1926(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hf = Fn1926(m, V)
	a = m.M
	b = m.StepsLeft
	aJ = hf
	aK = he
	goto ci
cj:
	m.StepsLeft = b - 1
	hh = Fn5920(m, f, aK, aJ)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		X = f
		Y = aJ
		Z = aK
		aa = W
		ab = 2
		goto c
	}
	cN = hh
	goto ck
cl:
	m.StepsLeft = b - 1
	hk = Fn2636(m, s)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		X = s
		Y = A
		Z = B
		aa = C
		ab = 3
		goto c
	}
	aL = hk
	goto cm
cn:
	m.StepsLeft = b - 1
	hn = Fn5926(m, aL)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		X = aL
		Y = A
		Z = B
		aa = C
		ab = 4
		goto c
	}
	cO = hn
	goto co
cp:
	cP = cO
	goto q
al:
	cQ = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint32(cQ))) = D
	hB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hC
	aN = c + 12
	goto am
an:
	aO = 0
	hE = m.G1
	if hE == 2 {
		goto cq
	}
	ac = aN
	cR = aO
	cS = aO
cr:
	hM = m.G1
	if hM == 2 {
		goto cs
	}
	ad = aO
ct:
	hT = m.G1
	if hT == 0 {
		goto cu
	}
	t = cR
	cV = aO
	ae = cS
cv:
	hV = m.G1
	if hV == 0 {
		goto cw
	}
cx:
	hX = m.G1
	cW = 0
	if base.B2i32(hX == cW)|base.B2i32(ad == cW) != 0 {
		goto cy
	}
	by = t
cz:
	h0 = m.G1
	if h0 == 0 {
		goto cA
	}
cB:
	aP = by
cC:
	h1 = m.G1
	if h1 != 0 {
		goto cD
	}
	af = ae + 12
cE:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(ad == 1) != 0 {
		goto cF
	}
	aQ = aP
cG:
	h5 = m.G1
	if h5 == 0 {
		goto cH
	}
	aR = aQ
cI:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(ad == 2) != 0 {
		goto cJ
	}
cK:
	h9 = m.G1
	if h9 == 0 {
		goto cL
	}
	bz = aR
cM:
	ia = m.G1
	if ia == 0 {
		goto cN
	}
	bA = bz
cO:
	ib = m.G1
	if base.B2i32(ib == 0)|base.B2i32(ad == 3) != 0 {
		goto cP
	}
cQ:
	id = m.G1
	if id == 0 {
		goto cR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	io = m.G1
	if io == 1 {
		h = c
		i = aN
		j = D
		k = 8
		goto a
	}
	bC = cZ
	goto ao
cq:
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH - 12
	hI = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(hI)))
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)))
	hK = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ac = hJ
	cR = hK
	cS = hL
	goto cr
f:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = aU
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = aS
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = ae
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 12
	cZ = 0
	goto r
cs:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ad = hS
	goto ct
cu:
	hU = m.G0
	cT = hU - 16
	m.G0 = cT
	cU = *(*int32)(unsafe.Add(a, uint32(ac)))
	t = cU
	cV = base.B2i32(cU == 0)
	ae = cT
	goto cv
cw:
	if cV != 0 {
		goto s
	}
	if t&3 != 0 {
		goto s
	}
	hW = *(*int32)(unsafe.Add(a, uint32(t)))
	if hW&31 == 5 {
		aP = t
		goto cC
	}
s:
	goto cx
cy:
	m.StepsLeft = b - 1
	hY = Fn4447(m, t, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		aS = ac
		aT = t
		aU = 0
		goto f
	}
	by = hY
	goto cz
cA:
	*(*int32)(unsafe.Add(a, uint32(ac))) = by
	goto cB
cD:
	af = ac
	goto cE
cF:
	m.StepsLeft = b - 1
	h3 = Fn5968(m, aP, af)
	a = m.M
	b = m.StepsLeft
	cX = 1
	h4 = m.G1
	if h4 == cX {
		aS = af
		aT = aP
		aU = cX
		goto f
	}
	aQ = h3
	goto cG
cH:
	if aQ != 0 {
		bz = aQ
		goto cM
	}
	cY = *(*int32)(unsafe.Add(a, _consts[31]))
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if h6 != 0 {
		bA = cY
		goto cO
	}
	aR = cY
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn2345(m, aR, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	h8 = m.G1
	if h8 == 1 {
		aS = af
		aT = aR
		aU = 2
		goto f
	}
	goto cK
cL:
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.G0 = ae + 16
	cZ = bz
	goto r
cP:
	m.StepsLeft = b - 1
	Fn2345(m, bA, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		aS = af
		aT = bA
		aU = 3
		goto f
	}
	goto cQ
cR:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	aV = c + 8
	goto aq
ar:
	aW = 0
	ir = m.G1
	if ir == 2 {
		goto cS
	}
	ag = aV
	c0 = aW
	c1 = aW
cT:
	iz = m.G1
	if iz == 2 {
		goto cU
	}
	ah = aW
cV:
	iG = m.G1
	if iG == 0 {
		goto cW
	}
	u = c0
	c4 = aW
	ai = c1
cX:
	iI = m.G1
	if iI == 0 {
		goto cY
	}
cZ:
	iK = m.G1
	c5 = 0
	if base.B2i32(iK == c5)|base.B2i32(ah == c5) != 0 {
		goto c0
	}
	bE = u
c1:
	iN = m.G1
	if iN == 0 {
		goto c2
	}
c3:
	aX = bE
c4:
	iO = m.G1
	if iO != 0 {
		goto c5
	}
	aj = ai + 12
c6:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(ah == 1) != 0 {
		goto c7
	}
	aY = aX
c8:
	iS = m.G1
	if iS == 0 {
		goto c9
	}
	aZ = aY
da:
	iU = m.G1
	if base.B2i32(iU == 0)|base.B2i32(ah == 2) != 0 {
		goto db
	}
dc:
	iW = m.G1
	if iW == 0 {
		goto dd
	}
	bF = aZ
de:
	iX = m.G1
	if iX == 0 {
		goto df
	}
	bG = bF
dg:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(ah == 3) != 0 {
		goto dh
	}
di:
	i0 = m.G1
	if i0 == 0 {
		goto dj
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ja = m.G1
	if ja == 1 {
		h = c
		i = aV
		j = D
		k = 9
		goto a
	}
	bI = c8
	goto as
cS:
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu - 12
	iv = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = *(*int32)(unsafe.Add(a, uint32(bD)))
	ix = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ag = iw
	c0 = ix
	c1 = iy
	goto cT
g:
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = a2
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 4
	i6 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(i6)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = a0
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = ai
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 12
	c8 = 0
	goto t
cU:
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC - 4
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	ah = iF
	goto cV
cW:
	iH = m.G0
	c2 = iH - 16
	m.G0 = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	u = c3
	c4 = base.B2i32(c3 == 0)
	ai = c2
	goto cX
cY:
	if c4 != 0 {
		goto u
	}
	if u&3 != 0 {
		goto u
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if iJ&31 == 5 {
		aX = u
		goto c4
	}
u:
	goto cZ
c0:
	m.StepsLeft = b - 1
	iL = Fn4447(m, u, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		a0 = ag
		a1 = u
		a2 = 0
		goto g
	}
	bE = iL
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(ag))) = bE
	goto c3
c5:
	aj = ag
	goto c6
c7:
	m.StepsLeft = b - 1
	iQ = Fn5968(m, aX, aj)
	a = m.M
	b = m.StepsLeft
	c6 = 1
	iR = m.G1
	if iR == c6 {
		a0 = aj
		a1 = aX
		a2 = c6
		goto g
	}
	aY = iQ
	goto c8
c9:
	if aY != 0 {
		bF = aY
		goto de
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[31]))
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iT != 0 {
		bG = c7
		goto dg
	}
	aZ = c7
	goto da
db:
	m.StepsLeft = b - 1
	Fn2345(m, aZ, 16852035, 0)
	a = m.M
	b = m.StepsLeft
	iV = m.G1
	if iV == 1 {
		a0 = aj
		a1 = aZ
		a2 = 2
		goto g
	}
	goto dc
dd:
	base.Wasm_trap_unreachable()
	for {
	}
df:
	m.G0 = ai + 16
	c8 = bF
	goto t
dh:
	m.StepsLeft = b - 1
	Fn2345(m, bG, 16821241, 0)
	a = m.M
	b = m.StepsLeft
	iZ = m.G1
	if iZ == 1 {
		a0 = aj
		a1 = bG
		a2 = 3
		goto g
	}
	goto di
dj:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bI
	a3 = c + 16
	goto au
av:
	m.StepsLeft = b - 1
	jd = Fn6445(m, 1822, a3, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	je = m.G1
	if je == 1 {
		h = c
		i = a3
		j = D
		k = 10
		goto a
	}
	bJ = jd
	goto aw
ax:
	bK = bJ
	goto ay
az:
	if bK != 0 {
		c9 = c
		goto aE
	}
	jh = *(*int32)(unsafe.Add(a, _consts[32]))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = jj
	bL = jh
	bM = ji
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2781(m, 16859785, bL, bM, a4)
	a = m.M
	b = m.StepsLeft
	jl = m.G1
	if jl == 1 {
		h = a4
		i = bL
		j = bM
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.G0 = c9 + 32
	m.StepsLeft = b
	return 1
}
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, aT, aU, aV, aW, aX, n, aY, aZ, a0, a1, A, j, B, X, a2 int32
	var a3, a4, a5, a6, a7, a8, C, a9, ba, D, Y, c, Z, aa, bb, ab int32
	var ac, f, bc, bd, ad, o, be, bf, bg, bh, bi, p, bj, bk, bl, bm int32
	var e, ae, af, E, bn, bo, bp, bq, br, bs, bt, F, bu, bv, ag, ah int32
	var q, G, bw, ai, H, bx, aj, by, bz, I, bA, ak, bB, bC, bD, bE int32
	var al, r, J, K, bF, bG, am, bH, an, bI, bJ, ao, ap, aq, ar, bK int32
	var bL, bM, bN, bO, bP, s, bQ, bR, bS, bT, bU, bV, t, bW, bX, bY int32
	var bZ, b0, L, b1, b2, b3, d, as, at, b4, b5, b6, b7, b8, b9, ca int32
	var N, cb, au, av, g, O, u, cc, aw, ax, k, ay, l, cd, ce, az int32
	var cf, cg, P, v, aA, ch, Q, aB, R, aC, ci, aD, cj, aE, aF, aG int32
	var ck, cl, cm, cn, co, cp, S, cq, cr, cs, aH, ct, cu, cv, w, cw int32
	var x, T, cx, aI, aJ, aK, cy, aL, cz, aM, aN, aO, cA, h, U, cB int32
	var y, aP, aQ, cC, aR, i, cD, V, cE, cF, aS, cG, cH, cI, cJ, cK int32
	var cL, z, cM, cN, cO int32
	var cP int64
	W = 0
	aT = m.G1
	if aT == 2 {
		goto i
	}
	A = l0
	j = l1
	B = l2
	X = W
j:
	a2 = m.G1
	if a2 == 2 {
		goto k
	}
	C = W
l:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto m
	}
	D = base.B2i32(A == j)
n:
	if D != 0 {
		goto o
	}
	Y = 1
p:
	if Y != 0 {
		goto q
	}
r:
	cF = m.G1
	if cF == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	A = aY
	j = aZ
	B = a0
	X = a1
	goto j
e:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aS
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	m.StepsLeft = b
	return 0
k:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	C = a8
	goto l
m:
	D = l3
	goto n
o:
	Y = a9
	goto p
q:
	c = A
	Z = D
	aa = X
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = m.G1
	if bb == 0 {
		goto u
	}
	ac = Z
	f = aa
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
x:
	bd = m.G1
	ad = 0
	if base.B2i32(bd == ad)|base.B2i32(C == ad) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto c
	}
A:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(C == 1) != 0 {
		goto B
	}
c:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	aR = f
D:
	i = aR
b:
	cD = m.G1
	if cD == 0 {
		goto E
	}
F:
	goto r
u:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = ab
	f = ab & 31
	goto v
w:
	switch f {
	case 0, 29:
		i = f
		goto b
	default:
		goto c
	case 5:
	case 26:
		goto A
	}
	if ac&3145728 != 0 {
		goto c
	}
	goto x
y:
	o = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	e = c
	ae = o
	af = o
	E = o
H:
	bn = m.G1
	if bn == 2 {
		goto I
	}
	F = o
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	q = ae
	G = af
L:
	bw = m.G1
	if q != 0 {
		goto M
	}
	ai = 1
N:
	H = 0
	bx = m.G1
	if base.B2i32(bx == H)|base.B2i32(F == H) != 0 {
		goto O
	}
	aj = H
P:
	if aj != 0 {
		goto Q
	}
	I = G
R:
	bA = m.G1
	if bA == 0 {
		goto S
	}
	r = q
	J = I
	K = E
T:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(F == 1) != 0 {
		goto U
	}
	an = r
V:
	bI = m.G1
	if bI == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bT = m.G1
	if bT == 1 {
		aS = 0
		goto e
	}
	goto z
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	e = bj
	ae = bm
	af = bk
	E = bl
	goto H
g:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ar
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aq
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto f
I:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	F = bt
	goto J
K:
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = 127
	ah = int32(uint32(bv)>>22) & ag
	q = base.B2i32(ah != ag)
	G = ah
	goto L
M:
	ai = bw
	goto N
O:
	aj = ai
	goto P
Q:
	m.StepsLeft = b - 1
	by = Fn1919(m, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		ao = q
		ap = G
		aq = E
		ar = 0
		goto g
	}
	I = by
	goto R
S:
	ak = e + 16
	m.StepsLeft = b - 1
	bB = Fn1926(m, I)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bD&32 != 0 {
		goto X
	}
	al = ak
Y:
	r = al
	J = bB
	K = bC
	goto T
X:
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = bE
	goto Y
U:
	m.StepsLeft = b - 1
	bG = Fn5894(m, r, K, J)
	a = m.M
	b = m.StepsLeft
	am = 1
	bH = m.G1
	if bH == am {
		ao = r
		ap = J
		aq = K
		ar = am
		goto g
	}
	an = bG
	goto V
W:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ&-3145729 | an
	goto f
B:
	t = 0
	bW = m.G1
	if bW == 2 {
		goto Z
	}
	d = c
	as = t
	at = t
aa:
	b4 = m.G1
	if b4 == 2 {
		goto ab
	}
	N = t
ac:
	cb = m.G1
	if cb == 0 {
		goto ad
	}
	g = as
	O = t
	u = at
ae:
	cc = m.G1
	if cc == 0 {
		goto af
	}
	k = g
	ay = O
	l = u
ag:
	cd = m.G1
	if cd == 0 {
		goto ah
	}
ai:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(N == az) != 0 {
		goto aj
	}
d:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
	v = k
	aA = l
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	aB = v
an:
	R = aB
	aC = aA
ao:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(N == 1) != 0 {
		goto ap
	}
a:
	aH = 1
	ct = m.G1
	if ct == aH {
		aS = aH
		goto e
	}
	goto c
Z:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d = b1
	as = b2
	at = b3
	goto aa
h:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aG
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aF
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 12
	goto a
ab:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	N = ca
	goto ac
ad:
	if d == 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = au & 127007
	g = au
	O = base.B2i32(av == 26)
	u = av
	goto ae
af:
	if O != 0 {
		v = g
		aA = u
		goto al
	}
	if u != 28698 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -33652742
	if g&512 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g & -33653254
	aw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+108)))
	k = ax
	ay = base.B2i32(ax == 0)
	l = aw
	goto ag
ah:
	if ay != 0 {
		goto d
	}
	if k&3 != 0 {
		goto d
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2819(m, d, k)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aE = k
		aF = l
		aG = 0
		goto h
	}
	goto d
ak:
	P = *(*int32)(unsafe.Add(a, uint32(l+104)))
	if P == 0 {
		goto a
	}
	if P&3 == 0 {
		R = P
		aC = l
		goto ao
	}
	goto a
am:
	if v&512 == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v & -127494
	Q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if Q == 0 {
		goto a
	}
	if Q&3 != 0 {
		goto a
	}
	aB = Q
	goto an
ap:
	m.StepsLeft = b - 1
	Fn2819(m, d, R)
	a = m.M
	b = m.StepsLeft
	aD = 1
	cj = m.G1
	if cj == aD {
		aE = R
		aF = aC
		aG = aD
		goto h
	}
	goto a
C:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cv&32 != 0 {
		i = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	cP = *(*int64)(unsafe.Add(a, uint32(w+8)))
	cw = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = base.I32_wrap_i64(int64(uint64(cP*base.I64_extend_i32_u(c-cw)) >> 48))
	T = int32(1) << (uint(x) % 32)
	cx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(x)>>3)&8188+w+60)))
	if T&cx != 0 {
		i = x
		goto b
	}
	aI = w + 2108
	aJ = int32(uint32(x) >> 2)
	aK = aI + aJ&16376
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy & int32(int64(T)^int64(int32(-1)))
	aL = (aJ|4)&16380 + aI
	cz = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = int32(int64(T) | int64(cz))
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	aN = 0
	aO = base.B2i32(aM&256 == aN)
	if aO != aN {
		*(*int32)(unsafe.Add(a, uint32(c))) = aM & -289
		aR = aO
		goto D
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	h = cA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = h & -33
	cB = base.B2i32(U == h)
	if U == h {
		i = cB
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	aP = base.B2i32(y == h)
	if y == h {
		goto ar
	}
	aQ = y
as:
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	cC = base.B2i32(aP == 0)
	if aP == 0 {
		h = y
		goto aq
	}
	i = cC
	goto b
ar:
	aQ = U
	goto as
E:
	V = c + B
	cE = base.B2i32(j != V)
	if j != V {
		c = V
		Z = cE
		aa = i
		goto t
	}
	goto F
s:
	m.StepsLeft = b
	return 0
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, cv, cw, cx, cy, cz, d, cA, cB, cC, cD, cE, cF, cG, cH, cI int32
	var cJ, cK, cL, E, Q, be, bf, R, k, l, n, o, p, q, r, cM int32
	var cN, cO, cP, cQ, cR, cS, j, cT, cU, bg, e, S, cV, bh, bi, aw int32
	var bj, J, cW, T, bk, cX, K, ax, bl, cY, ay, U, az, cZ, c0, bm int32
	var c1, c2, c3, c4, bn, c5, bo, c6, bp, bq, br, c7, c8, aA, bs, bt int32
	var bu, c9, bv, da, bw, bx, by, h, bz, c, db, dc, aB, dd, bA, de int32
	var V, i, df, W, dg, dh, di, dj, dk, L, dl, dm, dn, do, dp, aC int32
	var X, bB, aD, bC, dq, dr, ds, dt, du, dv, dw, aE, dx, bD, aF, aG int32
	var aH, dy, bE, dz, dA, F, dB, bF, dC, dD, bG, aI, dE, bH, dF, dG int32
	var bI, bJ, bK, dH, dI, dJ, dK, dL, dM, N, dN, dO, dP, bL, bM, dQ int32
	var Y, dR, aJ, dS, dT, dU, dV, dW, Z, dX, dY, dZ, d0, aK, aL, bN int32
	var bO, d1, d2, d3, d4, d5, d6, d7, bP, d8, d9, aa, ea, ab, aM, aN int32
	var eb, bQ, bR, ec, ed, bS, ee, ef, eg, eh, ei, ej, ek, ac, el, em int32
	var en, bT, eo, aO, ep, bU, eq, er, es, et, eu, aP, ev, ew, ex, ad int32
	var aQ, bV, ey, ez, eA, eB, eC, eD, eE, bW, eF, eG, aR, eH, bX, bY int32
	var eI, eJ, bZ, eK, eL, eM, eN, eO, eP, eQ, aS, eR, eS, eT, b0, eU int32
	var ae, eV, aT, eW, eX, eY, eZ, e0, af, e1, e2, e3, e4, aU, aV, b1 int32
	var b2, e5, e6, e7, e8, e9, fa, fb, b3, fc, fd, ag, fe, ah, aW, aX int32
	var ff, b4, b5, fg, fh, b6, fi, fj, fk, fl, fm, fn, fo, ai, fp, fq int32
	var fr, b7, fs, b8, ft, b9, aj, ak, al, am, an, ao, ap, G, ca, fu int32
	var fv, fw, cb, fx, fy, fz, aY, aq, cc, fA, cd, ce, H, aZ, fB, ar int32
	var fC, fD, fE, fF, fG, O, fH, fI, fJ, fK, fL, a0, as, cf, a1, cg int32
	var fM, fN, fO, fP, fQ, fR, fS, a2, fT, ch, a3, a4, a5, fU, ci, fV int32
	var fW, I, fX, cj, fY, fZ, ck, a6, f0, cl, f1, f2, cm, cn, co, f3 int32
	var f4, f5, f6, f7, f8, P, f9, ga, gb, cp, gc, a7, gd, a8, ge, gf int32
	var gg, gh, gi, at, gj, gk, gl, gm, a9, ba, cq, cr, gn, gp, gq, gr int32
	var gs, gt, gu, cs, gv, gw, au, gx, bb, bc, bd, gy, ct, cu, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, av, gI, gJ, gK, gL, gM, gN, gO, s int32
	var t, u, v, w, x, y, z, A, B, C, D, gP, gQ, gR, gS, gT int32
	var gU, f, gV, gW, gX int32
	var gY, gZ float64
	var g0 int64
	_ = gz
	g = 0
	cv = m.G1
	if cv == 2 {
		goto m
	}
	E = l0
	Q = l1
	be = l2
	bf = g
	R = g
	k = g
	l = g
	n = g
	o = g
	p = g
	q = g
	r = g
n:
	cM = m.G1
	if cM == 2 {
		goto o
	}
	j = g
p:
	cT = m.G1
	if cT == 0 {
		goto q
	}
	e = be
	S = bf
r:
	cV = m.G1
	if cV|S == 0 {
		goto s
	}
	c6 = m.G1
	bp = 0
	if base.B2i32(c6 == bp)|base.B2i32(j == bp) != 0 {
		goto t
	}
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	aA = E
	bs = Q
	bt = S
	bu = R
w:
	c9 = m.G1
	if c9 != 0 {
		goto x
	}
	bv = aA + 328
	da = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = bv
	bx = da
y:
	by = bw
	h = bt
	bz = bu
	c = bx
z:
	db = m.G1
	if db == 0 {
		goto A
	}
	aB = by
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	V = aB
	i = bz
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	Y = V
F:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	aO = Y
H:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
	ae = aO
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
	b8 = ae
L:
	ft = m.G1
	if ft == 0 {
		goto M
	}
	b9 = b8
	aj = k
	ak = l
	al = n
	am = o
	an = p
	ao = q
	ap = r
N:
	G = b9
	ca = c
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fu = m.G1
	if fu == 0 {
		goto P
	}
	H = G
	aZ = ca
Q:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 5) != 0 {
		goto R
	}
	a7 = aZ
S:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	gM = m.G1
	if gM == 0 {
		goto V
	}
b:
	gO = m.G1
	if gO == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 48
	cz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	cL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E = cA
	Q = cL
	be = cB
	bf = cC
	R = cD
	k = cE
	l = cF
	n = cG
	o = cH
	p = cI
	q = cJ
	r = cK
	goto n
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = D
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 48
	m.StepsLeft = b
	return 0
o:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	j = cS
	goto p
q:
	cU = m.G0
	bg = cU + -64
	m.G0 = bg
	e = bg
	S = base.B2i32(2 <= uint32(E))
	goto r
s:
	if E != 0 {
		goto X
	}
	bh = 18649488
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aw = 0
	bj = *(*int32)(unsafe.Add(a, _consts[33]))
	if bj == aw {
		goto Z
	}
	K = bj
	ax = R
aa:
	if K != 0 {
		goto ab
	}
ac:
	ay = K
	U = K
	az = ax
c:
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	if cZ == 1 {
		goto ad
	}
ae:
	if U == 0 {
		goto af
	}
	bn = U + 328
ag:
	c5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = c5
ah:
	by = ay
	h = bi
	bz = az
	c = bo
	goto z
X:
	bh = Q
	goto Y
Z:
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = J
	cW = base.B2i32(J == 0)
	if J == 0 {
		ay = J
		U = aw
		az = cW
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(J+28)))
	bk = base.B2i32(T == 0)
	if T == 0 {
		ay = T
		U = aw
		az = bk
		goto c
	}
	cX = *(*int32)(unsafe.Add(a, uint32(T+12)))
	K = cX
	ax = bk
	goto aa
ab:
	bl = *(*int32)(unsafe.Add(a, _consts[35]))
	cY = base.B2i32(bl == 0)
	if bl == 0 {
		aA = K
		bs = cY
		bt = bi
		bu = ax
		goto w
	}
	goto ac
ad:
	c0 = *(*int32)(unsafe.Add(a, _consts[36]))
	bm = c0 + 616
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if c1 != 0 {
		bn = bm
		goto ag
	}
	goto ae
af:
	c2 = *(*int32)(unsafe.Add(a, _consts[36]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+328)))
	bo = c4
	goto ah
t:
	bq = 0
	br = 1
	m.StepsLeft = b - 1
	Fn6954(m, E, bq, br)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == br {
		s = E
		t = Q
		u = S
		v = R
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bq
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bw = aA
	bx = bs
	goto y
A:
	dc = *(*int32)(unsafe.Add(a, uint32(c+560)))
	aB = base.B2i32(dc == 0)
	goto B
C:
	if aB != 0 {
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+584)))
	if bA == 0 {
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+712)))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = de
	V = e + 48
	i = bA
	goto D
E:
	W = 0
	dg = m.G1
	if dg == 2 {
		goto ai
	}
	aC = 16971965
	X = V
	bB = W
	aD = W
	bC = W
aj:
	dq = m.G1
	if dq == 2 {
		goto ak
	}
	aE = W
al:
	dx = m.G1
	if dx == 0 {
		goto am
	}
	aG = bB
	aH = bC
an:
	dy = m.G1
	bE = 0
	if base.B2i32(dy == bE)|base.B2i32(aE == bE) != 0 {
		goto ao
	}
	F = aG
ap:
	dB = m.G1
	if dB == 0 {
		goto aq
	}
	aI = aD
ar:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aE == 1) != 0 {
		goto as
	}
at:
	dG = m.G1
	if dG == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = 1
	dQ = m.G1
	if dQ == bM {
		s = V
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = bM
		goto a
	}
	Y = bL
	goto F
ai:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 20
	dk = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+12))
	do = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aC = dl
	X = dp
	bB = dm
	aD = dn
	bC = do
	goto aj
e:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = bK
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aH
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 20
	bL = 0
	goto d
ak:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aE = dw
	goto al
am:
	bD = m.G0
	aF = bD - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = X
	aG = bD
	aH = aF
	goto an
ao:
	m.StepsLeft = b - 1
	dz = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		bI = aG
		bJ = aD
		bK = 0
		goto e
	}
	F = dz
	goto ap
aq:
	bF = F + 16
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if dC&32 != 0 {
		goto av
	}
	bG = bF
aw:
	aI = bG
	goto ar
av:
	dD = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = dD
	goto aw
as:
	m.StepsLeft = b - 1
	Fn5799(m, F, aI, aC, X)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dF = m.G1
	if dF == bH {
		bI = F
		bJ = aI
		bK = bH
		goto e
	}
	goto at
au:
	m.G0 = aH + 16
	bL = F
	goto d
G:
	aJ = 0
	dS = m.G1
	if dS == 2 {
		goto ax
	}
	aK = h
	aL = Y
	bN = aJ
	bO = aJ
ay:
	d1 = m.G1
	if d1 == 2 {
		goto az
	}
	bP = aJ
aA:
	d8 = m.G1
	if d8 == 0 {
		goto aB
	}
	ab = aL
	aM = bN
	aN = bO
aC:
	eb = m.G1
	bQ = 0
	if base.B2i32(eb == bQ)|base.B2i32(bP == bQ) != 0 {
		goto aD
	}
	bS = ab
aE:
	ee = m.G1
	if ee == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eo = m.G1
	if eo == 1 {
		s = Y
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 2
		goto a
	}
	aO = bT
	goto H
ax:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 16
	dW = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(Z)))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aK = dX
	aL = dY
	bN = d0
	bO = dZ
	goto ay
aG:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aM
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	bT = 0
	goto f
az:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bP = d7
	goto aA
aB:
	d9 = m.G0
	aa = d9 - 16
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aL
	ea = *(*int32)(unsafe.Add(a, _consts[37]))
	ab = ea
	aM = aa + 12
	aN = aa
	goto aC
aD:
	bR = 1
	m.StepsLeft = b - 1
	ec = Fn7065(m, aK, ab, bR, aM)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == bR {
		goto aG
	}
	bS = ec
	goto aE
aF:
	m.G0 = aN + 16
	bT = bS
	goto f
I:
	bU = 0
	eq = m.G1
	if eq == 2 {
		goto aH
	}
	ad = 16973456
	aQ = 120
	bV = bU
aI:
	ey = m.G1
	if ey == 2 {
		goto aJ
	}
	bW = bU
aK:
	eF = m.G1
	if eF == 0 {
		goto aL
	}
	aR = bV
aM:
	eH = m.G1
	bX = 0
	if base.B2i32(eH == bX)|base.B2i32(bW == bX) != 0 {
		goto aN
	}
	bZ = ad
aO:
	eK = m.G1
	if eK == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eU = m.G1
	if eU == 1 {
		s = aO
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 3
		goto a
	}
	ae = b0
	goto J
aH:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 12
	eu = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aP)))
	ew = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ad = ev
	aQ = ew
	bV = ex
	goto aI
aQ:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = bY
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ad
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 12
	b0 = 0
	goto g
aJ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bW = eE
	goto aK
aL:
	eG = *(*int32)(unsafe.Add(a, _consts[4]))
	aR = eG
	goto aM
aN:
	bY = 0
	m.StepsLeft = b - 1
	eI = Fn5906(m, aR, ad, aQ, bY)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto aQ
	}
	bZ = eI
	goto aO
aP:
	b0 = bZ
	goto g
K:
	aT = 0
	eW = m.G1
	if eW == 2 {
		goto aR
	}
	aU = h
	aV = ae
	b1 = aT
	b2 = aT
aS:
	e5 = m.G1
	if e5 == 2 {
		goto aT
	}
	b3 = aT
aU:
	fc = m.G1
	if fc == 0 {
		goto aV
	}
	ah = aV
	aW = b1
	aX = b2
aW:
	ff = m.G1
	b4 = 0
	if base.B2i32(ff == b4)|base.B2i32(b3 == b4) != 0 {
		goto aX
	}
	b6 = ah
aY:
	fi = m.G1
	if fi == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fs = m.G1
	if fs == 1 {
		s = ae
		t = c
		u = h
		v = i
		w = k
		x = l
		y = n
		z = o
		A = p
		B = q
		C = r
		D = 4
		goto a
	}
	b8 = b7
	goto L
aR:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 16
	e0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = *(*int32)(unsafe.Add(a, uint32(af)))
	e2 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aU = e1
	aV = e2
	b1 = e4
	b2 = e3
	goto aS
a0:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aU
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aW
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	b7 = 0
	goto h
aT:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	b3 = fb
	goto aU
aV:
	fd = m.G0
	ag = fd - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aV
	fe = *(*int32)(unsafe.Add(a, _consts[37]))
	ah = fe
	aW = ag + 12
	aX = ag
	goto aW
aX:
	b5 = 1
	m.StepsLeft = b - 1
	fg = Fn7065(m, aU, ah, b5, aW)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b5 {
		goto a0
	}
	b6 = fg
	goto aY
aZ:
	m.G0 = aX + 16
	b7 = b6
	goto h
M:
	b9 = 0
	aj = c + 568
	ak = c + 588
	al = e + 24
	am = e + 32
	an = c + 580
	ao = c + 584
	ap = c + 576
	goto N
P:
	fv = *(*int32)(unsafe.Add(a, uint32(aj)))
	fw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if fw == 0 {
		aY = G
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ao)))
	fx = *(*int32)(unsafe.Add(a, uint32(an)))
	if cb != fx {
		aY = G
		goto i
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ap)))
	fz = base.I32_rem_u_s(fy+G, cb)
	aY = fz
i:
	aq = fv + aY*104
	cc = 16
	gY = *(*float64)(unsafe.Add(a, uint32(aq+cc)))
	gZ = *(*float64)(unsafe.Add(a, uint32(aq+8)))
	g0 = *(*int64)(unsafe.Add(a, uint32(aq+92)))
	fA = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	cd = e + cc
	*(*int64)(unsafe.Add(a, uint32(cd))) = g0
	*(*float64)(unsafe.Add(a, uint32(am))) = base.F64_mul(gZ, float64(1000))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = gY
	ce = G + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ce
	H = ce
	aZ = cd
	goto Q
R:
	ar = 0
	fC = m.G1
	if fC == 2 {
		goto a1
	}
	a0 = 16965967
	as = e
	cf = ar
	a1 = ar
	cg = ar
a2:
	fM = m.G1
	if fM == 2 {
		goto a3
	}
	a2 = ar
a4:
	fT = m.G1
	if fT == 0 {
		goto a5
	}
	a4 = cf
	a5 = cg
a6:
	fU = m.G1
	ci = 0
	if base.B2i32(fU == ci)|base.B2i32(a2 == ci) != 0 {
		goto a7
	}
	I = a4
a8:
	fX = m.G1
	if fX == 0 {
		goto a9
	}
	a6 = a1
ba:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(a2 == 1) != 0 {
		goto bb
	}
bc:
	f2 = m.G1
	if f2 == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gc = m.G1
	if gc == 1 {
		s = H
		t = aZ
		u = h
		v = i
		w = aj
		x = ak
		y = al
		z = am
		A = an
		B = ao
		C = ap
		D = 5
		goto a
	}
	a7 = cp
	goto S
a1:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 20
	fG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(O)))
	fI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fK = *(*int32)(unsafe.Add(a, uint32(O)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(O)+4))
	a0 = fH
	as = fL
	cf = fI
	a1 = fJ
	cg = fK
	goto a2
k:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = co
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a0
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cm
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = a5
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 20
	cp = 0
	goto j
a3:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	a2 = fS
	goto a4
a5:
	ch = m.G0
	a3 = ch - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = as
	a4 = ch
	a5 = a3
	goto a6
a7:
	m.StepsLeft = b - 1
	fV = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		cm = a4
		cn = a1
		co = 0
		goto k
	}
	I = fV
	goto a8
a9:
	cj = I + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if fY&32 != 0 {
		goto be
	}
	ck = cj
bf:
	a6 = ck
	goto ba
be:
	fZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = fZ
	goto bf
bb:
	m.StepsLeft = b - 1
	Fn5799(m, I, a6, a0, as)
	a = m.M
	b = m.StepsLeft
	cl = 1
	f1 = m.G1
	if f1 == cl {
		cm = I
		cn = a6
		co = cl
		goto k
	}
	goto bc
bd:
	m.G0 = a5 + 16
	cp = I
	goto j
T:
	a8 = 0
	ge = m.G1
	if ge == 2 {
		goto bg
	}
	a9 = h
	ba = a7
	cq = a8
	cr = a8
bh:
	gn = m.G1
	if gn == 2 {
		goto bi
	}
	cs = a8
bj:
	gv = m.G1
	if gv == 0 {
		goto bk
	}
	bb = ba
	bc = cq
	bd = cr
bl:
	gy = m.G1
	ct = 0
	if base.B2i32(gy == ct)|base.B2i32(cs == ct) != 0 {
		goto bm
	}
bn:
	gB = m.G1
	if gB == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gL = m.G1
	if gL == 1 {
		s = H
		t = a7
		u = h
		v = i
		w = aj
		x = ak
		y = al
		z = am
		A = an
		B = ao
		C = ap
		D = 6
		goto a
	}
	goto U
bg:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(at)))
	gk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a9 = gj
	ba = gk
	cq = gm
	cr = gl
	goto bh
bp:
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = 0
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 4
	gH = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a9
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bc
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 16
	goto l
bi:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	cs = gu
	goto bj
bk:
	gw = m.G0
	au = gw - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = ba
	gx = *(*int32)(unsafe.Add(a, _consts[37]))
	bb = gx
	bc = au + 12
	bd = au
	goto bl
bm:
	cu = 1
	m.StepsLeft = b - 1
	gz = Fn7065(m, a9, bb, cu, bc)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cu {
		goto bp
	}
	goto bn
bo:
	m.G0 = bd + 16
	goto l
V:
	gN = base.B2i32(H != i)
	if H != i {
		G = H
		ca = gN
		goto O
	}
	goto b
W:
	m.G0 = e - -64
	m.StepsLeft = b
	return 2
}
func Fn3035(m *base.Module, l0 int32, l1 int32) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var i, bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, c, b, ad, ae, af, ag, ah, ai, aj, ak, al, bT, bU, bV int32
	var bW, bX, bY, bZ, am, b0, an, F, ao, w, ap, aq, b1, ar, b2, as int32
	var G, at, j, k, H, r, I, J, x, K, b3, au, y, av, aw, b4 int32
	var ax, ay, L, d, az, b5, b6, z, aA, aB, A, aC, aD, aE, aF, aG int32
	var l, aH, s, N, b7, O, b8, b9, aI, aJ, ca, aK, P, aL, aM, aN int32
	var aO, aP, cb, aQ, cc, aR, cd, ce, aS, Q, t, R, cf, aT, cg, B int32
	var S, T, U, V, ch, aU, ci, cj, ck, cl, aV, n, cm, aW, aX, cn int32
	var aY, aZ, W, e, a0, co, cp, C, a1, a2, D, a3, a4, a5, a6, a7 int32
	var o, a8, u, X, cq, Y, cr, cs, a9, ba, ct, bb, Z, bc, bd, be int32
	var bf, bg, cu, bh, cv, bi, cw, cx, bj, aa, q, cy, cz, cA, bk, E int32
	var p, cB, bl, cC, cD, v, bm, cE, bn, bo, ab, bp, bq, cF, cG, br int32
	var cH, bs, bt, cI, cJ, cK, cL, cM, cN, cO, h, cP, cQ, cR int32
	var cS, bu, bv, bw, bx, by, cT, bz, bA, bB, ac, bC float64
	var cU, cV int64
	_ = ci
	i = 0
	bD = m.G1
	if bD == 2 {
		goto f
	}
	c = l0
	b = l1
	ad = i
	ae = i
	af = i
	ag = i
	ah = i
	ai = i
	aj = i
	ak = i
	al = i
g:
	bT = m.G1
	if bT == 2 {
		goto h
	}
	am = i
i:
	b0 = m.G1
	if b0 == 0 {
		goto j
	}
	j = ad
	k = af
	H = ag
	r = ah
	I = ai
	J = aj
	x = ak
	K = al
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	B = j
	S = ae
	T = H
	U = I
	V = J
m:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(am == aU) != 0 {
		goto n
	}
o:
	ck = m.G1
	if ck == 0 {
		goto p
	}
	aV = B
q:
	n = aV
b:
	cm = m.G1
	if cm == 0 {
		goto r
	}
a:
	m.StepsLeft = f
	return
f:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 44
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+36))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+40))
	c = bI
	b = bJ
	ad = bK
	ae = bS
	af = bM
	ag = bL
	ah = bN
	ai = bO
	aj = bP
	ak = bQ
	al = bR
	goto g
s:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = 0
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = S
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 44
	m.StepsLeft = f
	return
h:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	am = bZ
	goto i
j:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(c+16))))
	if an&8192 != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ao = 0
	w = *(*int32)(unsafe.Add(a, uint32(b+84)))
	ap = *(*int32)(unsafe.Add(a, uint32(b+28)))
	aq = *(*int32)(unsafe.Add(a, _consts[38]))
	b1 = base.B2i32(aq == c)
	if aq == c {
		goto t
	}
	ar = 18620052
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	G = base.I32_div_u_s(b2, as)
	cS = *(*float64)(unsafe.Add(a, _consts[39]))
	if uint32(G) < uint32(w) {
		goto v
	}
	at = G
w:
	j = F + ap
	k = base.I32_trunc_sat_f64_u(base.F64_mul(cS, base.F64_convert_i32_u(at)))
	H = an & 128
	r = w
	I = as
	J = b1
	x = base.B2i32(F == ao)&base.B2i32(w != ao) | base.B2i32(uint32(F) < uint32(ap))
	K = G
	goto k
t:
	ar = 18620048
	goto u
v:
	at = w
	goto w
l:
	if H != 0 {
		n = j
		goto b
	}
	if J != 0 {
		n = j
		goto b
	}
	if x == 0 {
		n = j
		goto b
	}
	if uint32(j) < uint32(r) {
		goto x
	}
	bu = float64(0)
y:
	bv = *(*float64)(unsafe.Add(a, _consts[40]))
	bw = base.F64_mul(bu, bv)
	bx = base.F64_sub(float64(1), bv)
	au = base.I32_div_s(int32(524288), I)
	if base.F64_lt(bw, base.F64_mul(bx, base.F64_convert_i32_u(au))) != 0 {
		goto z
	}
	y = au
A:
	if uint32(y) <= uint32(j) {
		t = j
		goto c
	}
	av = c + 468
	aw = c + 464
	b4 = base.I32_div_s(b-c-24, int32(11))
	ax = b + 80
	ay = b + 84
	L = j
B:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	d = *(*int32)(unsafe.Add(a, uint32(av)))
	if d == 0 {
		t = L
		goto c
	}
	az = d + 40
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(av))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = b6 - 1
	z = d + 28
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aB = aA & 231
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d+32))) = b
	cU = *(*int64)(unsafe.Add(a, uint32(b4)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(d+8))) = cU
	A = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(d+16))) = uint16(A)
	aC = 4
	aD = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aE = aD + aC
	aF = base.I32_rem_u_s(aE, A)
	if aF != 0 {
		goto C
	}
	aG = 0
D:
	l = aG + aE
	*(*int32)(unsafe.Add(a, uint32(d+aC))) = l
	aH = d + 18
	s = base.I32_div_u_s(aD-l+65536, A)
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(s)
	N = 0
	base.MemoryFill(m, d+60, N, int32(256))
	base.MemoryFill(m, d+2108, N, int32(512))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	O = s * b7
	if aA&32 == N {
		goto E
	}
	aI = s
	aJ = aB
F:
	ca = aJ & 223
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ca)
	aK = 52
	P = d + aK
	*(*int32)(unsafe.Add(a, uint32(P))) = b + 56
	aL = b + 60
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(d+56))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*uint16)(unsafe.Add(a, uint32(d+20))) = uint16(s)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l+8))) = aN
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(l+aO))) = l + O
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	aP = b + aK
	cb = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = d
	*(*int32)(unsafe.Add(a, uint32(az))) = cb
	aQ = b + aO
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cc + aR
	*(*int32)(unsafe.Add(a, uint32(aL))) = P
	cd = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = cd + aR
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	aS = 65535
	*(*int32)(unsafe.Add(a, uint32(ay))) = ce + aI&aS
	Q = s&aS + L
	if uint32(Q) < uint32(y) {
		L = Q
		goto B
	}
	t = Q
c:
	if uint32(y) <= uint32(t) {
		n = t
		goto b
	}
	R = c + 548
	cf = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = 65536
	aT = b + 84
	cg = *(*int32)(unsafe.Add(a, uint32(aT)))
	B = t
	S = cg
	T = R
	U = aT
	V = cf
	goto m
x:
	bu = base.F64_convert_i32_u(r - j)
	goto y
z:
	y = base.I32_trunc_sat_f64_u(base.F64_div(bw, bx))
	goto A
C:
	aG = A - aF
	goto D
E:
	if O != 0 {
		goto G
	}
H:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	aI = b9
	aJ = b8
	goto F
G:
	base.MemoryFill(m, l, int32(0), O)
	goto H
n:
	m.StepsLeft = f - 1
	ci = Fn3017(m, c, b)
	a = m.M
	f = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto s
	}
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(T))) = V
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	aV = cl + (B - S)
	goto q
r:
	if x&base.B2i32(uint32(n) < uint32(k)) == 0 {
		goto a
	}
	if uint32(k) <= uint32(n) {
		q = n
		goto d
	}
	aW = c + 468
	aX = c + 464
	cn = base.I32_div_s(b-c-24, int32(11))
	aY = b + 80
	aZ = b + 84
	W = n
I:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	e = *(*int32)(unsafe.Add(a, uint32(aW)))
	if e == 0 {
		q = W
		goto d
	}
	a0 = e + 40
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = cp - 1
	C = e + 28
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a2 = a1 & 231
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(a2)
	*(*int32)(unsafe.Add(a, uint32(e+32))) = b
	cV = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = cV
	D = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(e+16))) = uint16(D)
	a3 = 4
	a4 = *(*int32)(unsafe.Add(a, uint32(e+44)))
	a5 = a4 + a3
	a6 = base.I32_rem_u_s(a5, D)
	if a6 != 0 {
		goto J
	}
	a7 = 0
K:
	o = a7 + a5
	*(*int32)(unsafe.Add(a, uint32(e+a3))) = o
	a8 = e + 18
	u = base.I32_div_u_s(a4-o+65536, D)
	*(*uint16)(unsafe.Add(a, uint32(a8))) = uint16(u)
	X = 0
	base.MemoryFill(m, e+60, X, int32(256))
	base.MemoryFill(m, e+2108, X, int32(512))
	cq = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	Y = u * cq
	if a1&32 == X {
		goto L
	}
	a9 = u
	ba = a2
M:
	ct = ba & 223
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(ct)
	bb = 52
	Z = e + bb
	*(*int32)(unsafe.Add(a, uint32(Z))) = b + 56
	bc = b + 60
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(e+56))) = bd
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*uint16)(unsafe.Add(a, uint32(e+20))) = uint16(u)
	be = 0
	*(*int32)(unsafe.Add(a, uint32(o+8))) = be
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(o+bf))) = o + Y
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	bg = b + bb
	cu = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = e
	*(*int32)(unsafe.Add(a, uint32(a0))) = cu
	bh = b + bf
	cv = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cv + bi
	*(*int32)(unsafe.Add(a, uint32(bc))) = Z
	cw = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cw + bi
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	bj = 65535
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + a9&bj
	aa = u&bj + W
	if uint32(aa) < uint32(k) {
		W = aa
		goto I
	}
	q = aa
d:
	if uint32(k) <= uint32(q) {
		goto a
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c+17))))
	if cy&8 != 0 {
		goto N
	}
O:
	bk = *(*int32)(unsafe.Add(a, uint32(c+548)))
	E = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if uint32(E*k) <= uint32(bk) {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+84)))
	by = *(*float64)(unsafe.Add(a, _consts[40]))
	if base.F64_eq(by, float64(0)) != 0 {
		goto P
	}
	if p == 0 {
		goto Q
	}
	bz = *(*float64)(unsafe.Add(a, _consts[42]))
	bA = base.F64_convert_i32_u(p)
	bB = base.F64_div(base.F64_convert_i32_u(p-q), base.F64_mul(base.F64_sub(float64(1), by), bA))
	if base.F64_lt(bz, bB) != 0 {
		goto R
	}
	ac = bB
S:
	if base.F64_lt(ac, float64(1)) != 0 {
		goto T
	}
	bC = ac
U:
	v = base.I32_trunc_sat_f64_u(base.F64_mul(bC, bA))
e:
	bm = *(*int32)(unsafe.Add(a, _consts[43]))
	if bm != 0 {
		goto V
	}
	ab = v
W:
	if p == ab {
		goto X
	}
	bp = ab - p
Y:
	*(*int32)(unsafe.Add(a, uint32(c+548))) = bk + E*bp
	m.StepsLeft = f
	return
J:
	a7 = D - a6
	goto K
L:
	if Y != 0 {
		goto Z
	}
aa:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	a9 = cs
	ba = cr
	goto M
Z:
	base.MemoryFill(m, o, int32(0), Y)
	goto aa
ab:
	if uint32(r) < uint32(K) {
		goto a
	}
	bq = int32(uint32(k*7) >> 3)
	if uint32(bq) <= uint32(q) {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+548)))
	cG = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if uint32(cG*(bq-q)) <= uint32(cF) {
		goto a
	}
	br = c + 784
	cH = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(br))) = cH | bs
	bt = b + 8
	cI = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = cI + bs
	goto a
N:
	cz = *(*int32)(unsafe.Add(a, uint32(c+712)))
	cA = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if 2 < uint32(cz-cA) {
		goto ab
	}
	goto O
P:
	cT = *(*float64)(unsafe.Add(a, _consts[42]))
	v = base.I32_trunc_sat_f64_u(base.F64_mul(cT, base.F64_convert_i32_u(p)))
	goto e
Q:
	cB = *(*int32)(unsafe.Add(a, _consts[38]))
	if cB == c {
		goto ac
	}
	bl = 18620052
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(bl)))
	cD = base.I32_div_u_s(cC, E)
	v = cD
	goto e
ac:
	bl = 18620048
	goto ad
R:
	ac = bz
	goto S
T:
	bC = float64(1.1)
	goto U
V:
	cE = base.I32_div_u_s(bm, E)
	bn = cE + p
	if uint32(v) < uint32(bn) {
		goto ae
	}
	bo = bn
af:
	ab = bo
	goto W
ae:
	bo = v
	goto af
X:
	bp = 1
	goto Y
}
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, a6, a7, a8, a9, ba, w, bb, bc, bd, be, j, c, ap, aq, bf int32
	var bg, bh, bi, bj, bk, bl, e, bm, bn, Q, r, k, bo, R, s, bp int32
	var ar, S, bq, as, br, bs, t, at, au, d, x, bt, av, bu, bv, bw int32
	var T, bx, by, U, aw, y, V, bz, bA, bB, n, ax, bC, o, bD, bE int32
	var bF, bG, ay, W, bH, z, bI, X, bJ, bK, bL, bM, bN, A, bO, bP int32
	var bQ, bR, B, Y, az, aA, bS, bT, bU, bV, bW, bX, bY, aB, bZ, b0 int32
	var b1, Z, aa, b2, aC, b3, b4, aD, b5, b6, b7, b8, b9, ca, cb, C int32
	var cc, cd, ce, aE, cf, D, cg, ab, E, ch, F, ci, ac, cj, ck, cl int32
	var cm, cn, aF, co, cp, G, aG, cq, cr, cs, ct, cu, cv, cw, aH, cx int32
	var aI, l, aJ, cy, cz, cA, aK, cB, cC, ad, cD, aL, cE, cF, cG, cH int32
	var cI, cJ, cK, aM, cL, cM, cN, aN, cO, aO, cP, cQ, aP, p, aQ, cR int32
	var aR, cS, cT, aS, cU, H, I, cV, cW, cX, aT, cY, aU, ae, af, ag int32
	var cZ, q, u, v, c0, c1, c2, aV, ah, ai, c3, c4, J, c5, c6, c7 int32
	var aj, K, L, c8, ak, c9, da, db, dc, dd, aW, de, df, aX, aY, dg int32
	var dh, di, dj, dk, dl, dm, aZ, dn, do, al, a0, am, an, dp, a1, dq int32
	var dr, ds, dt, du, dv, dw, dx, a2, dy, dz, dA, dB, dC, dD, N, dE int32
	var dF, dG, a3, a4, a5, dH, dI, ao, dJ, dK, dL, f, g, h, i, dM int32
	var dN, dO, dP, dQ, dR, O, dS, dT, dU int32
	P = 0
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	j = l0
	c = l1
	ap = P
	aq = P
k:
	bf = m.G1
	if bf == 2 {
		goto l
	}
	e = P
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	r = ap
	k = aq
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	s = r
q:
	bp = m.G1
	if s != 0 {
		goto r
	}
	ar = 1
s:
	S = 0
	bq = m.G1
	if base.B2i32(bq == S)|base.B2i32(e == S) != 0 {
		goto t
	}
	as = S
u:
	if as != 0 {
		goto v
	}
w:
	bs = m.G1
	if bs == 0 {
		goto x
	}
	d = j
	x = s
y:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 1) != 0 {
		goto z
	}
A:
	bv = m.G1
	if bv == 0 {
		goto B
	}
	T = x
C:
	bx = m.G1
	if bx == 0 {
		goto D
	}
	V = T
E:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	n = c
G:
	ax = 1
	bC = m.G1
	if bC != 0 {
		goto H
	}
	o = base.B2i32(n&ax == 0)
I:
	bD = m.G1
	if o|bD == 0 {
		W = n >> (uint(ax) % 32)
		goto J
	}
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
	ay = n
L:
	W = ay
J:
	bH = m.G1
	if bH == 0 {
		goto M
	}
	z = W
N:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
	D = z
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	ab = D
	E = o
c:
	ch = m.G1
	if ch != 0 {
		goto R
	}
	F = k + 4
S:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aO = F
U:
	cP = m.G1
	if cP == 0 {
		goto V
	}
	aP = aO
W:
	p = aP
	aQ = E
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	H = p
	I = aQ
Z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	aU = d
ad:
	ae = aU
	af = H
	ag = I
d:
	cZ = m.G1
	if cZ == 0 {
		goto ae
	}
	q = ae
	u = af
	v = ag
b:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	c2 = m.G1
	if c2 == 0 {
		goto ah
	}
	aV = q
	ah = u
	ai = v
ai:
	c3 = m.G1
	if c3 == 0 {
		goto aj
	}
	J = aV
ak:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
am:
	c7 = m.G1
	if c7 == 0 {
		goto an
	}
	aj = J
	K = ah
	L = ai
ao:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 9) != 0 {
		goto ap
	}
aq:
	dC = m.G1
	if dC == 0 {
		goto ar
	}
	N = aj
as:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	dG = m.G1
	if dG == 0 {
		goto av
	}
	a3 = N
	a4 = K
	a5 = L
aw:
	dH = m.G1
	if dH == 0 {
		goto ax
	}
	ao = a3
ay:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(e == 11) != 0 {
		goto az
	}
aA:
	dL = m.G1
	if dL == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(w)+12))
	be = *(*int32)(unsafe.Add(a, uint32(w)+4))
	j = bb
	c = be
	ap = bc
	aq = bd
	goto k
a:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = i
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(O))) = f
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = k
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	m.StepsLeft = b
	return 0
l:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	e = bl
	goto m
n:
	bn = m.G0
	Q = bn - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	r = base.B2i32(j == 0)
	k = Q
	goto o
p:
	if r != 0 {
		q = j
		u = c
		v = r
		goto b
	}
	if j&3 != 0 {
		q = j
		u = c
		v = r
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R&2048 != 0 {
		q = j
		u = c
		v = R
		goto b
	}
	s = base.B2i32(R&16415 != 16389)
	goto q
r:
	ar = bp
	goto s
t:
	as = ar
	goto u
v:
	m.StepsLeft = b - 1
	Fn5918(m, j)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		f = j
		g = c
		h = s
		i = 0
		goto a
	}
	goto w
x:
	t = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if t == 0 {
		aV = t
		ah = c
		ai = s
		goto ai
	}
	at = *(*int32)(unsafe.Add(a, uint32(t+8)))
	au = base.B2i32(at < 0)
	if at < 0 {
		aj = t
		K = c
		L = au
		goto ao
	}
	d = t
	x = au
	goto y
z:
	m.StepsLeft = b - 1
	Fn3368(m, d)
	a = m.M
	b = m.StepsLeft
	av = 1
	bu = m.G1
	if bu == av {
		f = d
		g = c
		h = x
		i = av
		goto a
	}
	goto A
B:
	bw = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if bw != 0 {
		a3 = d
		a4 = c
		a5 = x
		goto aw
	}
	T = base.B2i32(c == 0)
	goto C
D:
	if T != 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = by & 31
aC:
	y = aw - 10
	switch y {
	case 0, 11:
	default:
		ab = c
		E = y
		goto c
	case 7:
		ae = d
		af = c
		ag = y
		goto d
	}
	V = y
	goto E
e:
	U = base.I32_rotl(c, int32(31))
	switch U {
	case 0, 3, 5:
		ab = c
		E = U
		goto c
	case 1:
		ae = d
		af = c
		ag = U
		goto d
	default:
	}
	aw = c&1 | 20
	goto aC
F:
	m.StepsLeft = b - 1
	bA = Fn4269(m, c, 513)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		f = d
		g = c
		h = V
		i = 2
		goto a
	}
	n = bA
	goto G
H:
	o = V
	goto I
K:
	m.StepsLeft = b - 1
	bF = Fn4254(m, n)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = n
		h = o
		i = 3
		goto a
	}
	ay = bF
	goto L
M:
	*(*uint8)(unsafe.Add(a, uint32(k)+3)) = uint8(W)
	z = k + 3
	goto N
O:
	X = 0
	bJ = m.G1
	if bJ == 2 {
		goto aD
	}
	B = z
	Y = 1
	az = X
	aA = X
aE:
	bS = m.G1
	if bS == 2 {
		goto aF
	}
	aB = X
aG:
	bZ = m.G1
	if bZ == 0 {
		goto aH
	}
	Z = az
	aa = aA
aI:
	b2 = m.G1
	aC = 0
	if base.B2i32(b2 == aC)|base.B2i32(aB == aC) != 0 {
		goto aJ
	}
	aD = B
aK:
	b5 = m.G1
	if b5 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		f = d
		g = z
		h = o
		i = 4
		goto a
	}
	D = aE
	goto P
aD:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 16
	bN = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	bP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bO
	Y = bP
	az = bR
	aA = bQ
	goto aE
aM:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aE = 0
	goto f
aF:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aB = bY
	goto aG
aH:
	b0 = *(*int32)(unsafe.Add(a, _consts[21]))
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = b1
	aa = b0
	goto aI
aJ:
	m.StepsLeft = b - 1
	b3 = Fn5881(m, Z, B, Y, aa)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto aM
	}
	aD = b3
	goto aK
aL:
	aE = aD
	goto f
Q:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	p = D
	aQ = o
	goto X
R:
	F = ab
	goto S
T:
	ac = 0
	cj = m.G1
	if cj == 2 {
		goto aN
	}
	G = F
	aG = ac
aO:
	cq = m.G1
	if cq == 2 {
		goto aP
	}
	aH = ac
aQ:
	cx = m.G1
	if cx == 0 {
		goto aR
	}
	l = aG
	aJ = ac
aS:
	cy = m.G1
	if cy == 0 {
		goto aT
	}
aU:
	cA = m.G1
	aK = 0
	if base.B2i32(cA == aK)|base.B2i32(aH == aK) != 0 {
		goto aV
	}
	ad = l
aW:
	cD = m.G1
	if cD == 0 {
		goto aX
	}
aY:
	aL = ad
aZ:
	cE = m.G1
	if cE == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cO = m.G1
	if cO == 1 {
		f = d
		g = F
		h = E
		i = 5
		goto a
	}
	aO = aN
	goto U
aN:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 8
	cn = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aF)))
	cp = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	G = co
	aG = cp
	goto aO
a1:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = G
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = l
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	aN = 0
	goto g
aP:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aH = cw
	goto aQ
aR:
	aI = *(*int32)(unsafe.Add(a, uint32(G)))
	l = aI
	aJ = base.B2i32(aI == 0)
	goto aS
aT:
	if aJ != 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l)))
	if cz&31 == 5 {
		aL = l
		goto aZ
	}
h:
	goto aU
aV:
	m.StepsLeft = b - 1
	cB = Fn4447(m, l, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto a1
	}
	ad = cB
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(G))) = ad
	goto aY
a0:
	aN = aL
	goto g
V:
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aP = cQ
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	aR = p + 16
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if cS&32 != 0 {
		goto a2
	}
	aS = aR
a3:
	cU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	H = cU
	I = aS
	goto Z
a2:
	cT = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = cT
	goto a3
aa:
	m.StepsLeft = b - 1
	Fn3403(m, I, H, d)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		f = d
		g = H
		h = I
		i = 6
		goto a
	}
	goto ab
ac:
	aT = k + 12
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aT
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cY
	goto ad
ae:
	m.G0 = k + 16
	m.StepsLeft = b
	return 2
af:
	m.StepsLeft = b - 1
	Fn2455(m, q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = q
		g = u
		h = v
		i = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c4 = *(*int32)(unsafe.Add(a, _consts[26]))
	J = c4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, J, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = J
		g = ah
		h = ai
		i = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ak = 0
	c9 = m.G1
	if c9 == 2 {
		goto a4
	}
	aX = ak
	aY = ak
a5:
	dg = m.G1
	if dg == 2 {
		goto a6
	}
	aZ = ak
a7:
	dn = m.G1
	if dn == 0 {
		goto a8
	}
	am = aX
	an = aY
a9:
	dp = m.G1
	a1 = 0
	if base.B2i32(dp == a1)|base.B2i32(aZ == a1) != 0 {
		goto ba
	}
bb:
	dr = m.G1
	if dr == 0 {
		goto bc
	}
i:
	dB = m.G1
	if dB == 1 {
		f = aj
		g = K
		h = L
		i = 9
		goto a
	}
	goto aq
a4:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(aW)))
	df = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	aX = df
	aY = de
	goto a5
bd:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = an
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = am
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	goto i
a6:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aZ = dm
	goto a7
a8:
	do = m.G0
	al = do - 16
	m.G0 = al
	a0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = a0
	am = a0
	an = al
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn6440(m, am)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto bd
	}
	goto bb
bc:
	m.G0 = an + 16
	goto i
ar:
	dD = *(*int32)(unsafe.Add(a, _consts[26]))
	N = dD
	goto as
at:
	m.StepsLeft = b - 1
	Fn2345(m, N, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		f = N
		g = K
		h = L
		i = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	dI = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = dI
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16898411, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		f = ao
		g = a4
		h = a5
		i = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bM, bN, bO, bP, bQ, e, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var f, c, w, ag, aN, aO, aP, aQ, O, b0, b1, b2, b3, b4, b5, b6 int32
	var g, b7, b8, aR, ah, ai, h, b9, aj, aS, ca, aT, ak, aU, cb, cc int32
	var F, aV, aW, al, am, an, P, cd, aX, ao, ce, cf, cg, ch, ci, aY int32
	var cj, ck, B, aZ, cl, cm, cn, co, cp, cq, cr, ap, cs, a0, Q, a1 int32
	var ct, R, cu, a2, cv, cw, aq, cx, G, a3, cy, cz, ar, cA, cB, a4 int32
	var cC, a5, cD, a6, a7, a8, cE, cF, cG, cH, cI, cJ, a9, cK, cL, cM int32
	var as, cN, ba, i, l, S, T, cO, cP, bb, U, at, au, av, aw, cQ int32
	var bc, cR, cS, bd, H, be, j, x, cT, ax, V, y, cU, ay, az, aA int32
	var W, cV, bf, cW, cX, cY, cZ, c0, c1, c2, n, c3, c4, c5, c6, c7 int32
	var c8, c9, bg, da, bh, db, dc, dd, bi, de, df, bj, bk, dg, dh, di int32
	var dj, dk, dl, bl, dm, dn, do, dp, dq, bm, dr, I, ds, bn, dt, bo int32
	var bp, du, X, aB, bq, aC, Y, aD, aE, dv, aF, dw, dx, dy, dz, dA int32
	var br, dB, dC, Z, bs, dD, dE, dF, dG, dH, dI, dJ, bt, dK, bu, C int32
	var bv, dL, dM, dN, bw, dO, dP, bx, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var by, dY, dZ, d0, d1, d2, d3, bz, d, z, aG, o, d4, bA, aH, d5 int32
	var d6, d7, aI, d8, J, aa, ab, ac, d9, bB, ad, D, K, E, ea, ae int32
	var L, eb, ec, N, ed, bC, ee, bD, ef, eg, aJ, eh, bE, ei, af, ej int32
	var ek, el, bF, em, bG, bH, bI, bJ, bK, aK, en, aL, eo, ep, aM, bL int32
	var eq, er, es, p, q, r, s, t, u, v, et, eu, ev, ew, ex, ey int32
	var k, ez, eA, eB int32
	A = 0
	bM = m.G1
	if bM == 2 {
		goto m
	}
	f = l0
	c = l1
	w = l2
	ag = l3
	aN = A
	aO = A
	aP = A
	aQ = A
	O = A
n:
	b0 = m.G1
	if b0 == 2 {
		goto o
	}
	g = A
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	ah = aN
	ai = aO
	h = aP
r:
	b9 = m.G1
	if b9 == 0 {
		goto s
	}
	al = ah
	am = ai
	an = aQ
	P = O
t:
	cd = m.G1
	aX = 0
	if base.B2i32(cd == aX)|base.B2i32(g == aX) != 0 {
		goto u
	}
	ba = an
v:
	i = al
	l = am
	S = ba
	T = P
e:
	cO = m.G1
	if cO == 0 {
		goto w
	}
	bb = f
x:
	U = bb
	at = i
	au = l
	av = S
	aw = T
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	bd = U
	H = at
	be = au
	j = av
	x = aw
C:
	cT = m.G1
	if cT == 0 {
		goto D
	}
	V = bd
	y = be
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	aA = V
	W = H
G:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	I = aA
I:
	ds = m.G1
	if ds == 0 {
		goto J
	}
	bo = I
	bp = W
K:
	du = m.G1
	if du == 0 {
		goto L
	}
	aC = bo
	Y = c
	aD = bp
	aE = y
M:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	d2 = m.G1
	if d2 == 0 {
		goto P
	}
	bz = aE
Q:
	d = aC
	z = Y
	aG = aD
	o = bz
f:
	d4 = m.G1
	if d4 == 0 {
		goto R
	}
	aH = aG
S:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 4) != 0 {
		goto T
	}
	aI = aH
U:
	d8 = m.G1
	if d8 == 0 {
		ad = d
		D = z
		K = aI
		E = o
		goto b
	}
	J = d
	aa = z
	ab = aI
	ac = o
c:
	d9 = m.G1
	if d9 == 0 {
		goto V
	}
	bB = ab
W:
	ad = J
	D = aa
	K = bB
	E = ac
b:
	ea = m.G1
	if ea == 0 {
		goto X
	}
	ae = ad
	L = K
Y:
	eb = m.G1
	if eb == 0 {
		goto Z
	}
	N = ae
aa:
	ed = m.G1
	if N != 0 {
		goto ab
	}
	bC = 1
ac:
	if bC != 0 {
		goto ad
	}
	bE = N
ae:
	ei = m.G1
	if ei != 0 {
		goto af
	}
	af = h + 12
ag:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	bF = af
ai:
	em = m.G1
	if em == 0 {
		goto aj
	}
	bI = bF
	bJ = L
ak:
	bK = bI
	aK = bJ
al:
	en = m.G1
	if en == 0 {
		goto am
	}
	aM = bK
	bL = E
an:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 7) != 0 {
		goto ao
	}
ap:
	es = m.G1
	if es == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
m:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 36
	bQ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = bR
	c = bZ
	w = bS
	ag = bT
	aN = bU
	aO = bV
	aP = bW
	aQ = bX
	O = bY
	goto n
a:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = v
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 36
	m.StepsLeft = b
	return
o:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	g = b6
	goto p
q:
	b8 = m.G0
	aR = b8 - 16
	m.G0 = aR
	ah = base.B2i32(f <= 0)
	ai = 1
	h = aR
	goto r
s:
	if ah == 0 {
		goto as
	}
	F = 0
	aV = 2
	if F <= f {
		i = F
		l = F
		S = aV
		T = O
		goto e
	}
	U = f
	at = F
	au = F
	av = aV
	aw = O
	goto y
at:
	aW = f - 1
	al = aW
	am = base.B2i32(aW != 0)
	an = aj
	P = aS
	goto t
as:
	aj = 2
	aS = *(*int32)(unsafe.Add(a, uint32(f<<(uint(aj)%32)+c-4)))
	ca = m.G0
	aT = 16
	ak = ca - aT
	m.G0 = ak
	aU = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aU
	cb = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	m.StepsLeft = b - 1
	cc = Fn6940(m, cb)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aT
	if cc != 0 {
		goto at
	}
	i = f
	l = ai
	S = aj
	T = aS
	goto e
u:
	ao = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	B = P
	aZ = ao
av:
	cl = m.G1
	if cl == 2 {
		goto aw
	}
	ap = ao
ax:
	cs = m.G1
	if cs == 0 {
		goto ay
	}
	Q = aZ
	a1 = ao
az:
	ct = m.G1
	if ct == 0 {
		goto aA
	}
	R = Q
aB:
	cu = m.G1
	a2 = 0
	if base.B2i32(cu == a2)|base.B2i32(ap == a2) != 0 {
		goto aC
	}
	aq = B
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	G = aq
	a3 = R
aF:
	cy = m.G1
	if cy == 0 {
		goto aG
	}
	ar = a3
aH:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ap == 1) != 0 {
		goto aI
	}
	a5 = G
aJ:
	cD = m.G1
	if cD == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cN = m.G1
	if cN == 1 {
		p = f
		q = c
		r = al
		s = am
		t = an
		u = P
		v = 0
		goto a
	}
	ba = as
	goto v
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 8
	ci = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	B = cj
	aZ = ck
	goto av
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a8
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a6
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	as = 0
	goto d
aw:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ap = cr
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	Q = a0
	a1 = a0 & 32768
	goto az
aA:
	if a1 != 0 {
		G = B
		a3 = Q
		goto aF
	}
	R = int32(uint32(Q)>>16) & 15
	goto aB
aC:
	m.StepsLeft = b - 1
	cv = Fn3097(m, B, R)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		a6 = B
		a7 = R
		a8 = 0
		goto g
	}
	aq = cv
	goto aD
aE:
	as = aq
	goto d
aG:
	cz = *(*int32)(unsafe.Add(a, uint32(G+28)))
	ar = cz
	goto aH
aI:
	m.StepsLeft = b - 1
	cB = Fn3097(m, G, ar)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cC = m.G1
	if cC == a4 {
		a6 = G
		a7 = ar
		a8 = a4
		goto g
	}
	a5 = cB
	goto aJ
aK:
	as = a5
	goto d
w:
	cP = base.B2i32(i == l+base.B2i32(uint32(l) < uint32(i)))
	if i == l+base.B2i32(uint32(l) < uint32(i)) {
		bd = cP
		H = i
		be = l
		j = S
		x = T
		goto C
	}
	bb = i
	goto x
z:
	m.StepsLeft = b - 1
	Fn6954(m, U, 0, 2)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cR = m.G1
	if cR == bc {
		p = U
		q = c
		r = at
		s = au
		t = av
		u = aw
		v = bc
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ax = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ax
	V = ax
	y = ax
	goto E
F:
	switch H {
	case 0:
		J = V
		aa = c
		ab = H
		ac = y
		goto c
	case 1:
	default:
		bo = V
		bp = H
		goto K
	}
	ay = 2
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az == ay {
		J = ay
		aa = c
		ab = az
		ac = y
		goto c
	}
	aA = ay
	W = az
	goto G
H:
	bf = 0
	cW = m.G1
	if cW == 2 {
		goto aL
	}
	n = W
aM:
	c3 = m.G1
	if c3 == 2 {
		goto aN
	}
	bg = bf
aO:
	da = m.G1
	if da != 0 {
		goto aP
	}
	bh = base.B2i32(n == 0)
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
aS:
	dd = m.G1
	bi = 0
	if base.B2i32(dd == bi)|base.B2i32(bg == bi) != 0 {
		goto aT
	}
	bj = n
aU:
	bk = bj
aV:
	dg = m.G1
	if dg == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dr = m.G1
	if dr == 1 {
		p = aA
		q = c
		r = W
		s = y
		t = j
		u = x
		v = 2
		goto a
	}
	I = bm
	goto I
aL:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	n = c2
	goto aM
aX:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bl
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = n
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bl
	bm = 0
	goto h
aN:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	bg = c9
	goto aO
aP:
	bh = bf
	goto aQ
aR:
	if bh != 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if dc&31 == 5 {
		bk = n
		goto aV
	}
i:
	goto aS
aT:
	m.StepsLeft = b - 1
	de = Fn4449(m, n, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aX
	}
	bj = de
	goto aU
aW:
	bm = bk
	goto h
J:
	bn = base.B2i32(I != 2)
	if I != 2 {
		J = I
		aa = c
		ab = bn
		ac = y
		goto c
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	d = dt
	z = c
	aG = bn
	o = y
	goto f
L:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = X
	aB = 2
	bq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if X == aB {
		d = bq
		z = c
		aG = X
		o = aB
		goto f
	}
	aC = bq
	Y = h + 8
	aD = X
	aE = aB
	goto M
N:
	aF = 0
	dw = m.G1
	if dw == 2 {
		goto aY
	}
	Z = Y
	bs = aF
aZ:
	dD = m.G1
	if dD == 2 {
		goto a0
	}
	bt = aF
a1:
	dK = m.G1
	if dK == 0 {
		goto a2
	}
	C = bs
	bv = aF
a3:
	dL = m.G1
	if dL == 0 {
		goto a4
	}
a5:
	dN = m.G1
	bw = 0
	if base.B2i32(dN == bw)|base.B2i32(bt == bw) != 0 {
		goto a6
	}
	bx = C
a7:
	dQ = m.G1
	if dQ == 0 {
		goto a8
	}
j:
	dR = m.G1
	if dR == 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d1 = m.G1
	if d1 == 1 {
		p = aC
		q = Y
		r = aD
		s = aE
		t = j
		u = x
		v = 3
		goto a
	}
	goto O
aY:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 8
	dA = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(br)))
	dC = *(*int32)(unsafe.Add(a, uint32(br)+4))
	Z = dB
	bs = dC
	goto aZ
a9:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(by))) = Z
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = C
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	goto k
a0:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bt = dJ
	goto a1
a2:
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	C = bu
	bv = base.B2i32(bu == 0)
	goto a3
a4:
	if bv != 0 {
		goto l
	}
	if C&3 != 0 {
		goto l
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if dM&31 == 5 {
		goto j
	}
l:
	goto a5
a6:
	m.StepsLeft = b - 1
	dO = Fn4447(m, C, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto a9
	}
	bx = dO
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(Z))) = bx
	goto j
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bz = d3
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = o
	bA = -1
	if d == 2 {
		ad = d
		D = z
		K = bA
		E = o
		goto b
	}
	if d&1 == 0 {
		aH = bA
		goto S
	}
	ad = d
	D = z
	K = d >> 1
	E = o
	goto b
T:
	m.StepsLeft = b - 1
	d6 = Fn4254(m, d)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		p = d
		q = z
		r = aH
		s = o
		t = j
		u = x
		v = 4
		goto a
	}
	aI = d6
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(w+4))) = J
	bB = -1
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = K
	ae = base.B2i32(j == 2)
	L = 0
	goto Y
Z:
	if ae != 0 {
		bK = ae
		aK = L
		goto al
	}
	ec = *(*int32)(unsafe.Add(a, _consts[45]))
	N = ec
	goto aa
ab:
	bC = ed
	goto ac
ad:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 5) != 0 {
		goto ba
	}
	aJ = N
bb:
	eh = m.G1
	if eh == 0 {
		goto bc
	}
bd:
	bE = aJ
	goto ae
ba:
	bD = 5
	m.StepsLeft = b - 1
	ef = Fn6292(m, 16822804, bD)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		p = N
		q = D
		r = L
		s = E
		t = j
		u = x
		v = bD
		goto a
	}
	aJ = ef
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[45])) = aJ
	goto bd
af:
	af = bE
	goto ag
ah:
	m.StepsLeft = b - 1
	ek = Fn1828(m, j, 18649632, -2, af)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		p = af
		q = D
		r = L
		s = E
		t = j
		u = x
		v = 6
		goto a
	}
	bF = ek
	goto ai
aj:
	bG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bH = base.B2i32(bG != 10)
	bI = bH
	bJ = bH & base.B2i32(bG&-3 != 0)
	goto ak
am:
	aL = w + 12
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	ep = aK | eo&254
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(ep)
	aM = w + 4
	bL = aL
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3596(m, aM, ag)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		p = aM
		q = D
		r = aK
		s = bL
		t = j
		u = x
		v = 7
		goto a
	}
	goto ap
aq:
	m.G0 = h + 16
	goto ar
}
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, cA, cB, cC, cD, cE, w, cF, cG, cH, cI, cJ, cK, x, D, at int32
	var bn, bo, bp, cL, cM, cN, cO, cP, cQ, cR, e, cS, cT, bq, br, W int32
	var r, E, cU, cV, F, cW, bs, au, cX, cY, cZ, c0, c1, av, c2, c3 int32
	var c4, p, bt, aw, c5, c6, c7, c8, c9, da, db, ax, dc, dd, bu, bv int32
	var de, ay, az, df, bw, aA, dg, dh, s, di, aB, dj, dk, dl, dm, bx int32
	var dn, by, bz, do, bA, bB, bC, dp, dq, dr, ds, dt, du, aC, dv, dw int32
	var dx, aD, dy, G, dz, aE, l, X, dA, bD, bE, bF, aF, aG, aH, aI int32
	var dB, aJ, dC, dD, dE, dF, dG, y, dH, dI, dJ, dK, dL, dM, Y, Z int32
	var aK, aa, aL, bG, dN, H, dO, dP, dQ, dR, dS, dT, dU, aM, dV, bH int32
	var aN, dW, dX, n, dY, dZ, bI, I, d0, aO, aP, bJ, d1, aQ, bK, d2 int32
	var bL, d3, d4, bM, bN, bO, bP, d5, d6, d7, d8, d9, ea, z, eb, ec int32
	var ed, bQ, bR, ee, bS, bT, c, ef, f, eg, eh, J, ei, bU, ej, ek int32
	var aR, el, bV, d, em, en, eo, bW, aS, ab, ep, bX, eq, er, es, K int32
	var bY, bZ, t, ac, et, b0, eu, ev, ew, ex, ey, ez, eA, o, eB, eC int32
	var eD, eE, eF, eG, eH, A, eI, aT, eJ, eK, eL, eM, eN, b1, b2, aU int32
	var eO, b3, b4, eP, eQ, eR, eS, ad, eT, b5, eU, eV, aV, eW, eX, eY int32
	var eZ, ae, e0, e1, e2, b6, e3, e4, aW, e5, e6, e7, L, N, e8, e9 int32
	var fa, fb, fc, b7, fd, fe, ff, fg, fh, fi, fj, fk, fl, q, fm, b8 int32
	var b9, aX, fn, aY, fo, fp, fq, fr, fs, aZ, ft, fu, fv, O, ca, cb int32
	var fw, fx, fy, fz, fA, fB, fC, cc, fD, cd, fE, af, ag, fF, ce, a0 int32
	var fG, fH, u, fI, a1, cf, fJ, cg, ch, fK, fL, fM, fN, fO, fP, a2 int32
	var fQ, fR, fS, ci, fT, cj, P, ah, ai, fU, ck, a3, a4, a5, fV, fW int32
	var aj, fX, fY, fZ, Q, R, B, S, f0, f1, f2, cl, a6, a7, a8, f3 int32
	var f4, ak, f5, f6, f7, a9, al, am, an, f8, ba, f9, ga, gb, gc, gd int32
	var cm, ge, gf, cn, co, gg, gh, gi, gj, gk, gl, gm, cp, gn, gp, bb int32
	var cq, bc, bd, gq, cr, gr, gs, gt, gu, gv, gw, gx, gy, cs, gz, gA int32
	var gB, gC, gD, gE, ao, gF, gG, gH, be, ct, cu, cv, gI, bf, gJ, gK int32
	var gL, gM, gN, bg, gO, gP, gQ, v, cw, cx, gR, gS, gT, gU, gV, gW int32
	var gX, ap, gY, gZ, g0, aq, T, g1, cy, g2, g3, U, g4, ar, g5, g6 int32
	var g7, as, g8, g9, cz, ha, bh, hb, hc, hd, bi, bj, bk, bl, he, hf int32
	var hg, hh, hi, hj, bm, hk, hl, hm, hn, ho, g, h, i, j, k, hp int32
	var hq, hr, hs, ht, hu, C, hv, hw, hx int32
	_ = g9
	V = 0
	cA = m.G1
	if cA == 2 {
		goto s
	}
	x = l0
	D = l1
	at = l2
	bn = V
	bo = V
	bp = V
t:
	cL = m.G1
	if cL == 2 {
		goto u
	}
	e = V
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	W = bn
	r = bo
	E = bp
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	F = W
z:
	cW = m.G1
	bs = 0
	if base.B2i32(cW == bs)|base.B2i32(e == bs) != 0 {
		goto A
	}
	G = D
B:
	dz = m.G1
	if dz == 0 {
		goto C
	}
	l = x
	X = F
D:
	dA = m.G1
	if dA == 0 {
		goto E
	}
	aH = X
	aI = r
F:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	bS = aH
H:
	bT = aI
	c = bS
I:
	ef = m.G1
	if ef != 0 {
		goto J
	}
	f = base.B2i32(c != 2)
K:
	eg = m.G1
	if eg == 0 {
		goto L
	}
	J = G
M:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
	aR = l
O:
	el = m.G1
	if el == 0 {
		P = aR
		ah = J
		ai = c
		goto c
	}
	bV = aR
	d = J
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
	ab = bV
R:
	ep = m.G1
	if ab != 0 {
		goto S
	}
	bX = 1
T:
	if bX != 0 {
		goto U
	}
V:
	es = m.G1
	if es == 0 {
		goto W
	}
	t = ab
	ac = c
X:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
Z:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	q = ac
ab:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	aX = t
ad:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(e == 6) != 0 {
		goto ae
	}
	cj = aX
af:
	P = cj
	ah = d
	ai = q
c:
	fU = m.G1
	if fU == 0 {
		goto ag
	}
	ck = P
	a3 = ah
	a4 = ai
	a5 = f
ah:
	fV = m.G1
	if fV == 0 {
		goto ai
	}
	aj = ck
aj:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
al:
	fZ = m.G1
	if fZ == 0 {
		goto am
	}
	Q = aj
	R = a3
	B = a4
	S = a5
d:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
ao:
	f2 = m.G1
	if f2 == 0 {
		goto ap
	}
	cl = Q
	a6 = R
	a7 = B
	a8 = S
aq:
	f3 = m.G1
	if f3 == 0 {
		goto ar
	}
	ak = cl
as:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(e == 9) != 0 {
		goto at
	}
au:
	f7 = m.G1
	if f7 == 0 {
		goto av
	}
	a9 = ak
	al = a6
	am = a7
	an = a8
aw:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
ay:
	gD = m.G1
	if gD == 0 {
		goto az
	}
	ao = a9
aA:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
aC:
	gH = m.G1
	if gH == 0 {
		goto aD
	}
	be = ao
	ct = al
	cu = am
	cv = an
aE:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(e == 12) != 0 {
		goto aF
	}
aG:
	ho = m.G1
	if ho == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(w)))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	x = cF
	D = cK
	at = cG
	bn = cH
	bo = cI
	bp = cJ
	goto t
a:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = k
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	hu = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(C))) = g
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = E
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 24
	m.StepsLeft = b
	return 0
u:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	e = cR
	goto v
w:
	cT = m.G0
	bq = cT - 16
	m.G0 = bq
	br = *(*int32)(unsafe.Add(a, uint32(x+12)))
	W = br
	r = base.B2i32(br == 0)
	E = bq
	goto x
y:
	if r != 0 {
		ck = x
		a3 = D
		a4 = W
		a5 = r
		goto ah
	}
	cV = *(*int32)(unsafe.Add(a, uint32(W - -64)))
	F = cV
	goto z
A:
	au = 0
	cX = m.G1
	if cX == 2 {
		goto aI
	}
	p = D
	bt = au
	aw = au
aJ:
	c5 = m.G1
	if c5 == 2 {
		goto aK
	}
	ax = au
aL:
	dc = m.G1
	if dc == 0 {
		goto aM
	}
	az = bt
aN:
	df = m.G1
	bw = 0
	if base.B2i32(df == bw)|base.B2i32(ax == bw) != 0 {
		goto aO
	}
	s = az
aP:
	di = m.G1
	if di != 0 {
		goto aQ
	}
	aB = base.B2i32(s == 0)
aR:
	dj = m.G1
	if dj == 0 {
		goto aS
	}
aT:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ax == 1) != 0 {
		goto aU
	}
	by = s
aV:
	bz = by
aW:
	do = m.G1
	if do == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dy = m.G1
	if dy == 1 {
		g = x
		h = D
		i = F
		j = r
		k = 0
		goto a
	}
	G = aD
	goto B
aI:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 12
	c1 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	c3 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	p = c2
	bt = c4
	aw = c3
	goto aJ
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bC
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = p
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = bB
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 12
	aD = 0
	goto e
aK:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	ax = db
	goto aL
aM:
	dd = base.B2i32(p == 0)
	if p == 0 {
		ay = dd
		goto f
	}
	bu = p & 3
	if bu != 0 {
		ay = bu
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	de = base.B2i32(bv&31 != 5)
	if bv&31 != 5 {
		ay = de
		goto f
	}
	aD = p
	goto e
f:
	az = ay
	goto aN
aO:
	aA = 0
	m.StepsLeft = b - 1
	dg = Fn6978(m, p, 3473, aA, aA)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bA = az
		bB = aw
		bC = aA
		goto h
	}
	s = dg
	goto aP
aQ:
	aB = aw
	goto aR
aS:
	if aB != 0 {
		goto i
	}
	if s&3 != 0 {
		goto i
	}
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if dk&31 == 5 {
		bz = s
		goto aW
	}
i:
	goto aT
aU:
	m.StepsLeft = b - 1
	dm = Fn4425(m, p)
	a = m.M
	b = m.StepsLeft
	bx = 1
	dn = m.G1
	if dn == bx {
		bA = s
		bB = aB
		bC = bx
		goto h
	}
	by = dm
	goto aV
aX:
	aD = bz
	goto e
C:
	if F != 0 {
		goto aY
	}
	aE = x
aZ:
	l = aE
	X = base.B2i32(aE == 0)
	goto D
aY:
	aE = F
	goto aZ
E:
	if X != 0 {
		aF = X
		aG = r
		goto j
	}
	bD = l & 3
	if bD != 0 {
		aF = bD
		aG = r
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	bF = base.B2i32(bE&31 == 11)
	if bE&31 == 11 {
		bT = bF
		c = l
		goto I
	}
	aF = l
	aG = bF
j:
	aH = aF
	aI = aG
	goto F
G:
	aJ = 0
	dC = m.G1
	if dC == 2 {
		goto a0
	}
	Y = l
	Z = 11
	aK = 16898453
	aa = 3441
	aL = aJ
	bG = aJ
a1:
	dN = m.G1
	if dN != 0 {
		goto a2
	}
	H = 2
a3:
	dO = m.G1
	if dO == 2 {
		goto a4
	}
	aM = aJ
a5:
	dV = m.G1
	bH = 0
	if base.B2i32(dV == bH)|base.B2i32(aM == bH) != 0 {
		goto a6
	}
	n = aL
a7:
	dY = m.G1
	if dY == 0 {
		goto a8
	}
	aQ = Z
	bK = H
a9:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(aM == 1) != 0 {
		goto ba
	}
bb:
	d4 = m.G1
	if d4 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bR = 1
	ee = m.G1
	if ee == bR {
		g = l
		h = G
		i = aH
		j = aI
		k = bR
		goto a
	}
	bS = bQ
	goto H
l:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bP
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(z))) = Y
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = bN
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	bQ = 0
	goto k
a0:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 24
	dG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	dI = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(y)+20))
	Y = dH
	Z = dI
	aK = dJ
	aa = dK
	aL = dL
	bG = dM
	goto a1
a2:
	H = bG
	goto a3
a4:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aM = dU
	goto a5
a6:
	aN = 0
	m.StepsLeft = b - 1
	dW = Fn7115(m, Y, aa, aN, aN)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bM = Z
		bN = H
		bO = aL
		bP = aN
		goto l
	}
	n = dW
	goto a7
a8:
	switch n - 2 {
	case 0, 8:
		bJ = H
		goto bd
	default:
	}
	if n == 0 {
		goto m
	}
	if n&3 != 0 {
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(n)))
	aO = H
	aP = dZ & 31
n:
	if aP != Z {
		goto be
	}
	bJ = n
bd:
	bQ = bJ
	goto k
be:
	m.StepsLeft = b - 1
	d1 = Fn6300(m, aa)
	a = m.M
	b = m.StepsLeft
	aQ = d1
	bK = aO
	goto a9
m:
	bI = 1
	I = base.I32_rotl(n, int32(31))
	if base.B2i32(uint32(I) <= 5)&(int32(base.Ui32(int32(43))>>(uint(I)%32))&bI) == 0 {
		aO = I
		aP = n&bI | 20
		goto n
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I<<2)+uint32(_consts[15])))
	aO = I
	aP = d0
	goto n
ba:
	m.StepsLeft = b - 1
	Fn2392(m, Y, aK, aQ, n)
	a = m.M
	b = m.StepsLeft
	bL = 1
	d3 = m.G1
	if d3 == bL {
		bM = aQ
		bN = bK
		bO = n
		bP = bL
		goto l
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	f = bT
	goto K
L:
	if f != 0 {
		bV = l
		d = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = G
	eh = *(*int32)(unsafe.Add(a, _consts[37]))
	J = eh
	goto M
N:
	bU = 1
	m.StepsLeft = b - 1
	ej = Fn6978(m, l, J, bU, E)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == bU {
		g = l
		h = J
		i = c
		j = f
		k = 2
		goto a
	}
	aR = ej
	goto O
Q:
	en = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if en == 0 {
		goto bf
	}
	eo = base.B2i32(c == 0)
	if c == 0 {
		Q = eo
		R = d
		B = c
		S = f
		goto d
	}
	bW = c & 3
	if bW != 0 {
		Q = bW
		R = d
		B = c
		S = f
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if aS&2048 != 0 {
		Q = aS
		R = d
		B = c
		S = f
		goto d
	}
	ab = base.B2i32(aS&16415 != 16389)
	goto R
bf:
	P = 1
	ah = d
	ai = c
	goto c
S:
	bX = ep
	goto T
U:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 3) != 0 {
		goto bg
	}
bh:
	goto V
bg:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		g = ab
		h = d
		i = c
		j = f
		k = 3
		goto a
	}
	goto bh
W:
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if K == 0 {
		cl = K
		a6 = d
		a7 = c
		a8 = f
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bZ = base.B2i32(bY < 0)
	if bY < 0 {
		a9 = K
		al = d
		am = bZ
		an = f
		goto aw
	}
	t = K
	ac = bZ
	goto X
Y:
	b0 = 0
	eu = m.G1
	if eu == 2 {
		goto bi
	}
	o = t
bj:
	eB = m.G1
	if eB == 2 {
		goto bk
	}
	A = b0
bl:
	eI = m.G1
	if eI != 0 {
		goto bm
	}
	aT = base.B2i32(o == 0)
bn:
	eJ = m.G1
	eK = m.G1
	if eK != 0 {
		goto bo
	}
	if aT != 0 {
		goto bp
	}
	eL = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if eL < 0 {
		aV = o
		goto bq
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	if eM&2 == 0 {
		b6 = o
		goto br
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o+56)))
	b1 = base.B2i32(eN == 0)
bs:
	if b1 != 0 {
		goto bt
	}
	b2 = 1
bu:
	aU = 0
	eO = m.G1
	if base.B2i32(eO == aU)|base.B2i32(A == aU) != 0 {
		goto bv
	}
	b3 = aU
bw:
	if b3 != 0 {
		goto bx
	}
by:
	eQ = m.G1
	if eQ == 0 {
		goto o
	}
bp:
	eR = m.G1
	if eR == 0 {
		goto bz
	}
	ad = o
bA:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(A == 1) != 0 {
		goto bB
	}
bC:
	eV = m.G1
	if eV == 0 {
		goto bD
	}
	aV = ad
bq:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(A == 2) != 0 {
		goto bE
	}
bF:
	eY = m.G1
	if eY == 0 {
		goto bG
	}
	ae = aV
bH:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(A == 3) != 0 {
		goto bI
	}
bJ:
	e2 = m.G1
	if e2 == 0 {
		goto bK
	}
	b6 = ae
br:
	e3 = m.G1
	if e3 == 0 {
		goto bL
	}
	aW = b6
bM:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(A == 4) != 0 {
		goto bN
	}
bO:
	e7 = m.G1
	if e7 == 0 {
		goto bP
	}
o:
	fi = m.G1
	if fi == 1 {
		g = t
		h = d
		i = ac
		j = f
		k = 4
		goto a
	}
	goto Z
bi:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	o = eA
	goto bj
b:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = N
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	b7 = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + b7
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = L
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + b7
	goto o
bk:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	A = eH
	goto bl
bm:
	aT = b0
	goto bn
bo:
	b1 = aT
	goto bs
bt:
	b2 = eJ
	goto bu
bv:
	b3 = b2
	goto bw
bx:
	b4 = 1
	m.StepsLeft = b - 1
	Fn3374(m, o, b4)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == b4 {
		L = o
		N = 0
		goto b
	}
	goto by
bz:
	eS = *(*int32)(unsafe.Add(a, _consts[26]))
	ad = eS
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn2345(m, ad, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eU = m.G1
	if eU == b5 {
		L = ad
		N = b5
		goto b
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		L = aV
		N = 2
		goto b
	}
	goto bF
bG:
	eZ = *(*int32)(unsafe.Add(a, _consts[26]))
	ae = eZ
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		L = ae
		N = 3
		goto b
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	e4 = *(*int32)(unsafe.Add(a, _consts[26]))
	aW = e4
	goto bM
bN:
	m.StepsLeft = b - 1
	Fn2345(m, aW, 16844360, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		L = aW
		N = 4
		goto b
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	fk = Fn3643(m, d, t, at)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		g = t
		h = d
		i = ac
		j = f
		k = 5
		goto a
	}
	q = fk
	goto ab
ac:
	if q < 0 {
		be = t
		ct = d
		cu = q
		cv = f
		goto aE
	}
	b8 = base.B2i32(1073741823 < uint32(q))
	if b8 != 0 {
		aX = b8
		goto ad
	}
	b9 = 1
	P = q<<(uint(b9)%32) | b9
	ah = d
	ai = q
	goto c
ae:
	aY = 0
	fo = m.G1
	if fo == 2 {
		goto bQ
	}
	O = q
	ca = aY
	cb = aY
bR:
	fw = m.G1
	if fw == 2 {
		goto bS
	}
	cc = aY
bT:
	fD = m.G1
	if fD == 0 {
		goto bU
	}
	af = ca
	ag = cb
bV:
	fF = m.G1
	ce = 0
	if base.B2i32(fF == ce)|base.B2i32(cc == ce) != 0 {
		goto bW
	}
	u = af
bX:
	fI = m.G1
	if fI == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fT = m.G1
	if fT == 1 {
		g = aX
		h = d
		i = q
		j = f
		k = 6
		goto a
	}
	cj = ci
	goto af
bQ:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 12
	fs = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(aZ)))
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	O = ft
	ca = fu
	cb = fv
	goto bR
bZ:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = O
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = ag
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	ci = 0
	goto p
bS:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cc = fC
	goto bT
bU:
	cd = O >> 31
	fE = *(*int32)(unsafe.Add(a, _consts[9]))
	af = fE
	ag = cd ^ O - cd
	goto bV
bW:
	a0 = 1
	m.StepsLeft = b - 1
	fG = Fn1604(m, af, a0, a0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == a0 {
		goto bZ
	}
	u = fG
	goto bX
bY:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if a1&16384 != 0 {
		goto b0
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(u+16)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ag
	cg = a1
	ch = 1
b1:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = ch
	if O < 0 {
		goto b2
	}
b3:
	ci = u
	goto p
b0:
	cf = a1&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	cg = cf
	ch = ag
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(u))) = cg & -8193
	goto b3
ag:
	m.G0 = E + 16
	m.StepsLeft = b
	return P
ai:
	fW = *(*int32)(unsafe.Add(a, _consts[26]))
	aj = fW
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		g = aj
		h = a3
		i = a4
		j = a5
		k = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn2455(m, B)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		g = Q
		h = R
		i = B
		j = S
		k = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	f4 = *(*int32)(unsafe.Add(a, _consts[26]))
	ak = f4
	goto as
at:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		g = ak
		h = a6
		i = a7
		j = a8
		k = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	ba = 0
	f9 = m.G1
	if f9 == 2 {
		goto b4
	}
	cn = ba
	co = ba
b5:
	gg = m.G1
	if gg == 2 {
		goto b6
	}
	cp = ba
b7:
	gn = m.G1
	if gn == 0 {
		goto b8
	}
	bc = cn
	bd = co
b9:
	gq = m.G1
	cr = 0
	if base.B2i32(gq == cr)|base.B2i32(cp == cr) != 0 {
		goto ca
	}
cb:
	gs = m.G1
	if gs == 0 {
		goto cc
	}
q:
	gC = m.G1
	if gC == 1 {
		g = a9
		h = al
		i = am
		j = an
		k = 10
		goto a
	}
	goto ay
b4:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(cm)))
	gf = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	cn = gf
	co = ge
	goto b5
cd:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = 0
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = bd
	*(*int32)(unsafe.Add(a, uint32(cs)+4)) = bc
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 8
	goto q
b6:
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj - 4
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	cp = gm
	goto b7
b8:
	gp = m.G0
	bb = gp - 16
	m.G0 = bb
	cq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cq
	bc = cq
	bd = bb
	goto b9
ca:
	m.StepsLeft = b - 1
	Fn6440(m, bc)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto cd
	}
	goto cb
cc:
	m.G0 = bd + 16
	goto q
az:
	gE = *(*int32)(unsafe.Add(a, _consts[26]))
	ao = gE
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		g = ao
		h = al
		i = am
		j = an
		k = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	bf = 0
	gJ = m.G1
	if gJ == 2 {
		goto ce
	}
	v = be
	cw = bf
	cx = bf
cf:
	gR = m.G1
	if gR == 2 {
		goto cg
	}
	ap = bf
ch:
	gY = m.G1
	if gY == 0 {
		goto ci
	}
	aq = cw
	T = cx
cj:
	g1 = m.G1
	cy = 0
	if base.B2i32(g1 == cy)|base.B2i32(ap == cy) != 0 {
		goto ck
	}
	U = aq
cl:
	g4 = m.G1
	if g4 != 0 {
		goto cm
	}
	ar = base.B2i32(T != 64)
cn:
	g5 = m.G1
	if g5 == 0 {
		goto co
	}
	as = v
cp:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(ap == 1) != 0 {
		goto cq
	}
cr:
	bh = as
r:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(ap == 2) != 0 {
		goto cs
	}
ct:
	hd = m.G1
	if hd == 0 {
		goto cu
	}
cv:
	hn = m.G1
	if hn == 1 {
		g = be
		h = ct
		i = cu
		j = cv
		k = 12
		goto a
	}
	goto aG
ce:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bg)))
	gP = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	v = gO
	cw = gQ
	cx = gP
	goto cf
g:
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = bl
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi + 4
	hj = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bj
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 12
	goto cv
cg:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	ap = gX
	goto ch
ci:
	gZ = *(*int32)(unsafe.Add(a, _consts[32]))
	g0 = *(*int32)(unsafe.Add(a, uint32(v+24)))
	aq = g0
	T = gZ
	goto cj
ck:
	m.StepsLeft = b - 1
	g2 = Fn2451(m, 16852249, T, aq)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		bi = v
		bj = aq
		bk = T
		bl = 0
		goto g
	}
	U = g2
	goto cl
cm:
	ar = T
	goto cn
co:
	if ar != 0 {
		bh = v
		goto r
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if g6&131072 == 0 {
		bh = v
		goto r
	}
	g7 = *(*int32)(unsafe.Add(a, _consts[46]))
	as = g7
	goto cp
cq:
	m.StepsLeft = b - 1
	g9 = Fn6853(m, U, as, 27)
	a = m.M
	b = m.StepsLeft
	cz = 1
	ha = m.G1
	if ha == cz {
		bi = as
		bj = U
		bk = ar
		bl = cz
		goto g
	}
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn2474(m, U)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		bi = bh
		bj = U
		bk = ar
		bl = 2
		goto g
	}
	goto ct
cu:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3637(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cs, ct, cu, cv, cw, e, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, c, bC, bD, Z, bE, aa, ab, bF, ac, ad, bG, p, cJ int32
	var cK, cL, cM, cN, cO, cP, q, cQ, cR, cS, cT, bH, bI, cU, ae, aO int32
	var g, r, af, cV, ag, aP, cW, bJ, s, t, bK, i, j, bL, bM, cX int32
	var k, bN, ah, cY, bO, bP, aQ, cZ, bQ, c0, c1, l, c2, c3, bR, N int32
	var c4, aR, c5, c6, c7, c8, c9, aS, da, db, dc, u, bS, bT, dd, de int32
	var df, dg, dh, di, dj, J, dk, dl, dm, ai, aj, dn, bU, do, dp, h int32
	var dq, K, dr, ds, ak, dt, bV, du, dv, aT, dw, dx, dy, bW, aU, al int32
	var dz, bX, bY, bZ, dA, aV, O, dB, b0, dC, aW, dD, dE, dF, dG, aX int32
	var dH, dI, dJ, aY, dK, P, Q, R, S, dL, dM, dN, dO, dP, dQ, aZ int32
	var dR, dS, dT, b1, b2, dU, am, dV, b3, dW, an, a0, dX, a1, ao, b4 int32
	var b5, b6, b7, a2, T, ap, aq, ar, as, at, dY, a3, b8, b9, a4, a5 int32
	var a6, a7, dZ, a8, au, d0, n, o, ca, v, w, x, U, L, V, d1 int32
	var y, d2, d3, a9, d4, d5, av, d6, ba, bb, cb, cc, bc, W, X, d7 int32
	var d8, d9, aw, ea, eb, ec, ax, Y, ay, az, aA, aB, aC, aD, ed, cd int32
	var bd, be, bf, bg, bh, bi, bj, aE, ee, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, ef, bk, eg, eh, ei, ej, ek, ce, el, em, cf, cg, en, eo, ep int32
	var eq, er, es, et, ch, eu, ev, bl, ci, bm, bn, ew, cj, ex, ey, ez int32
	var eA, eB, eC, eD, eE, ck, eF, eG, eH, eI, eJ, eK, aN, eL, eM, eN int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, eO, bx, eP, eQ, eR, eS, eT int32
	var cl, eU, eV, cm, cn, eW, eX, eY, eZ, e0, e1, e2, co, e3, e4, by int32
	var cp, bz, bA, e5, cq, e6, e7, e8, e9, fa, fb, fc, fd, cr, fe, ff int32
	var fg, fh, fi, fj, bB, fk, fl, fm, z, A, B, C, D, E, F, G int32
	var H, I, fn, fo, fp, fq, fr, fs, f, ft, fu, fv int32
	d = 0
	cs = m.G1
	if cs == 2 {
		goto j
	}
	c = l0
	bC = d
	bD = d
	Z = d
	bE = d
	aa = d
	ab = d
	bF = d
	ac = d
	ad = d
	bG = d
	p = d
k:
	cJ = m.G1
	if cJ == 2 {
		goto l
	}
	q = d
m:
	cQ = m.G1
	if cQ == 0 {
		goto n
	}
	ae = bC
	aO = bD
	g = bE
	r = bF
	af = bG
o:
	cV = m.G1
	if cV == 0 {
		goto p
	}
	ag = ae
	aP = aO
q:
	cW = m.G1
	if cW == 0 {
		goto r
	}
	bJ = Z
	s = ab
	t = ac
s:
	bK = ag
	i = aP
	j = bJ
	bL = aa
	bM = ad
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX != 0 {
		goto u
	}
	k = j + af
v:
	bN = bK
	ah = bM
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto x
	}
	aQ = bN
y:
	cZ = m.G1
	bQ = 0
	if base.B2i32(cZ == bQ)|base.B2i32(q == bQ) != 0 {
		goto z
	}
	l = aQ
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	N = ah
C:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
	am = l
E:
	dV = m.G1
	if am != 0 {
		goto F
	}
	b3 = 1
G:
	if b3 == 0 {
		bN = am
		ah = N
		goto w
	}
	dW = m.G1
	if dW == 0 {
		bd = i
		be = j
		bf = k
		bg = s
		bh = t
		bi = N
		bj = p
		aE = -1
		goto d
	}
	an = am
	a0 = N
H:
	dX = m.G1
	if dX == 0 {
		goto I
	}
	b5 = an
	b6 = i
	b7 = j
J:
	a2 = b5
	T = b6
	ap = b7
	aq = k
	ar = s
	as = t
	at = a0
e:
	dY = m.G1
	if dY == 0 {
		bd = T
		be = ap
		bf = aq
		bg = ar
		bh = as
		bi = at
		bj = p
		aE = r - T
		goto d
	}
	a3 = a2
	b8 = T
	b9 = ap
	a4 = aq
	a5 = ar
	a6 = as
	a7 = at
K:
	dZ = m.G1
	if dZ == 0 {
		goto L
	}
	a8 = b8
	au = b9
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	n = au
	o = a4
	ca = a5
	v = a6
	w = a7
	x = p
O:
	U = a3
	L = a8
	V = ca
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto Q
	}
	bc = U
	W = L
	X = V
R:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(q == 2) != 0 {
		goto S
	}
	aw = bc
T:
	ea = m.G1
	if ea == 0 {
		goto U
	}
	ax = aw
	Y = W
	ay = n
	az = o
	aA = X
	aB = v
	aC = w
	aD = x
c:
	ed = m.G1
	if ed != 0 {
		goto V
	}
	cd = r - Y
W:
	bd = Y
	be = ay
	bf = az
	bg = aA
	bh = aB
	bi = aC
	bj = aD
	aE = cd
d:
	ee = m.G1
	if ee == 0 {
		goto X
	}
	aF = aE
	aG = bd
	aH = be
	aI = bf
	aJ = bg
	aK = bh
	aL = bi
	aM = bj
Y:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(q == 3) != 0 {
		goto Z
	}
aa:
	eJ = m.G1
	if eJ == 0 {
		goto ab
	}
	aN = c
ac:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(q == 4) != 0 {
		goto ad
	}
ae:
	eN = m.G1
	if eN == 0 {
		goto af
	}
	bo = aN
	bp = aF
	bq = aG
	br = aH
	bs = aI
	bt = aJ
	bu = aK
	bv = aL
	bw = aM
ag:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(q == 5) != 0 {
		goto ah
	}
ai:
	fi = m.G1
	if fi == 0 {
		goto aj
	}
	bB = bo
ak:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(q == 6) != 0 {
		goto al
	}
am:
	fm = m.G1
	if fm == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 48
	cw = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cx
	bC = cI
	bD = cz
	Z = cy
	bE = cA
	aa = cB
	ab = cD
	bF = cC
	ac = cE
	ad = cF
	bG = cG
	p = cH
	goto k
a:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = I
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = H
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 48
	m.StepsLeft = b
	return 0
l:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	q = cP
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	cS = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cT = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bI = bH + 56
	cU = *(*int32)(unsafe.Add(a, uint32(bI)))
	ae = cU
	aO = bI
	g = bH
	r = cT
	af = cR + cS
	goto o
p:
	if ae != 0 {
		a3 = ae
		b8 = aO
		b9 = Z
		a4 = aa
		a5 = ab
		a6 = ac
		a7 = ad
		goto K
	}
	ag = base.B2i32(r <= 0)
	aP = r
	goto q
r:
	if ag != 0 {
		a2 = ag
		T = aP
		ap = Z
		aq = aa
		ar = ab
		as = ac
		at = ad
		goto e
	}
	bJ = 0
	s = g + 8
	t = c + 12
	goto s
u:
	k = bL
	goto v
x:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	bP = base.B2i32(bO < 0)
	if bO < 0 {
		aF = bP
		aG = i
		aH = j
		aI = k
		aJ = s
		aK = t
		aL = ah
		aM = p
		goto Y
	}
	aQ = bP
	goto y
z:
	m.StepsLeft = b - 1
	c0 = Fn3388(m, g, k, i)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		z = c
		A = aQ
		B = i
		C = j
		D = k
		E = s
		F = t
		G = ah
		H = p
		I = 0
		goto a
	}
	l = c0
	goto A
B:
	c3 = base.B2i32(l == 0)
	if l == 0 {
		a2 = l
		T = i
		ap = j
		aq = k
		ar = s
		as = t
		at = c3
		goto e
	}
	bR = base.B2i32(0 <= l)
	if 0 <= l {
		an = l
		a0 = bR
		goto H
	}
	N = bR
	goto C
D:
	aR = 0
	c5 = m.G1
	if c5 == 2 {
		goto ao
	}
	u = g
	bS = aR
	bT = aR
ap:
	dd = m.G1
	if dd == 2 {
		goto aq
	}
	J = aR
ar:
	dk = m.G1
	if dk == 0 {
		goto as
	}
	ai = bS
	aj = bT
at:
	dn = m.G1
	bU = 0
	if base.B2i32(dn == bU)|base.B2i32(J == bU) != 0 {
		goto au
	}
	h = ai
av:
	dq = m.G1
	if dq != 0 {
		goto aw
	}
	K = base.B2i32(h&-3 == 0)
ax:
	dr = m.G1
	if dr == 0 {
		goto ay
	}
	ak = u
az:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(J == 1) != 0 {
		goto aA
	}
aB:
	dv = m.G1
	if dv == 0 {
		goto aC
	}
	aT = ak
aD:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(J == 2) != 0 {
		goto aE
	}
	bW = h
aF:
	aU = aT
	al = bW
aG:
	dz = m.G1
	if al != 0 {
		goto aH
	}
	bX = 1
aI:
	if bX == 0 {
		aV = aU
		O = al
		goto aJ
	}
	bY = aU
	bZ = al
aK:
	dA = m.G1
	if dA == 0 {
		goto aL
	}
	aV = bY
	O = bZ
aJ:
	dB = m.G1
	if dB == 0 {
		goto aM
	}
	aW = aV
aN:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(J == 3) != 0 {
		goto aO
	}
aP:
	dF = m.G1
	if dF == 0 {
		goto aQ
	}
	aX = aW
aR:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(J == 4) != 0 {
		goto aS
	}
aT:
	dJ = m.G1
	if dJ == 0 {
		goto aU
	}
	aY = O
f:
	dK = m.G1
	if dK == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b2 = 1
	dU = m.G1
	if dU == b2 {
		z = c
		A = l
		B = i
		C = j
		D = k
		E = s
		F = t
		G = N
		H = p
		I = b2
		goto a
	}
	am = b1
	goto E
ao:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(aS)))
	db = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	u = da
	bS = dc
	bT = db
	goto ap
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = S
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = P
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = R
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	b1 = 0
	goto g
aq:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	J = dj
	goto ar
as:
	dl = *(*int32)(unsafe.Add(a, uint32(u)))
	dm = *(*int32)(unsafe.Add(a, _consts[32]))
	ai = dm
	aj = dl
	goto at
au:
	m.StepsLeft = b - 1
	do = Fn3372(m, ai, aj, 3)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		P = u
		Q = ai
		R = aj
		S = 0
		goto b
	}
	h = do
	goto av
aw:
	K = aj
	goto ax
ay:
	if K == 0 {
		goto aW
	}
	if h != 0 {
		bY = u
		bZ = h
		goto aK
	}
	ds = *(*int32)(unsafe.Add(a, _consts[47]))
	ak = ds
	goto az
aW:
	if h&1 == 0 {
		aT = u
		goto aD
	}
	aU = u
	al = h >> 1
	goto aG
aA:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16949961, 0)
	a = m.M
	b = m.StepsLeft
	bV = 1
	du = m.G1
	if du == bV {
		P = ak
		Q = h
		R = K
		S = bV
		goto b
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	dx = Fn4254(m, h)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		P = aT
		Q = h
		R = K
		S = 2
		goto b
	}
	bW = dx
	goto aF
aH:
	bX = dz
	goto aI
aL:
	aY = 0
	goto f
aM:
	b0 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	dC = base.B2i32(0 <= b0)
	if 0 <= b0 {
		aY = O
		goto f
	}
	aW = dC
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn6441(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		P = aW
		Q = O
		R = K
		S = 3
		goto b
	}
	goto aP
aQ:
	dG = *(*int32)(unsafe.Add(a, _consts[26]))
	aX = dG
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2345(m, aX, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		P = aX
		Q = O
		R = K
		S = 4
		goto b
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	b1 = aY
	goto g
F:
	b3 = dV
	goto G
I:
	a1 = an + j
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	ao = i - an
	b4 = base.B2i32(0 < ao)
	if 0 < ao {
		bK = b4
		i = ao
		j = a1
		bL = k
		bM = a0
		goto t
	}
	b5 = b4
	b6 = ao
	b7 = a1
	goto J
L:
	a8 = r
	au = base.B2i32(r <= 0)
	goto M
N:
	if au != 0 {
		ax = a3
		Y = a8
		ay = au
		az = a4
		aA = a5
		aB = a6
		aC = a7
		aD = p
		goto c
	}
	n = g + 52
	o = g + 56
	ca = 0
	v = g + 8
	w = g + 48
	x = c + 12
	goto O
Q:
	if 0 < U {
		goto aX
	}
	ba = L
	bb = V
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(v)))
	cc = base.B2i32(cb < 0)
	if cb < 0 {
		bo = c
		bp = cc
		bq = ba
		br = n
		bs = o
		bt = bb
		bu = v
		bv = w
		bw = x
		goto ag
	}
	bc = cc
	W = ba
	X = bb
	goto R
aX:
	if U < L {
		goto aZ
	}
	y = L
a0:
	if y != 0 {
		goto a1
	}
a2:
	a9 = y + V
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	d4 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d4 + y
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d5 - y
	av = L - y
	d6 = base.B2i32(av <= 0)
	if av <= 0 {
		ax = d6
		Y = av
		ay = n
		az = o
		aA = a9
		aB = v
		aC = w
		aD = x
		goto c
	}
	ba = av
	bb = a9
	goto aY
aZ:
	y = U
	goto a0
a1:
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	base.MemoryCopy(m, V+af, d2+d3, y)
	goto a2
S:
	m.StepsLeft = b - 1
	d8 = Fn3386(m, g)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		z = c
		A = bc
		B = W
		C = n
		D = o
		E = X
		F = v
		G = w
		H = x
		I = 2
		goto a
	}
	aw = d8
	goto T
U:
	eb = base.B2i32(aw < 0)
	if aw < 0 {
		ax = eb
		Y = W
		ay = n
		az = o
		aA = X
		aB = v
		aC = w
		aD = x
		goto c
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	U = ec
	L = W
	V = X
	goto P
V:
	cd = ax
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = aE
	m.StepsLeft = b
	return 10
Z:
	bk = 0
	eg = m.G1
	if eg == 2 {
		goto a3
	}
	cf = bk
	cg = bk
a4:
	en = m.G1
	if en == 2 {
		goto a5
	}
	ch = bk
a6:
	eu = m.G1
	if eu == 0 {
		goto a7
	}
	bm = cf
	bn = cg
a8:
	ew = m.G1
	cj = 0
	if base.B2i32(ew == cj)|base.B2i32(ch == cj) != 0 {
		goto a9
	}
ba:
	ey = m.G1
	if ey == 0 {
		goto bb
	}
h:
	eI = m.G1
	if eI == 1 {
		z = c
		A = aF
		B = aG
		C = aH
		D = aI
		E = aJ
		F = aK
		G = aL
		H = aM
		I = 3
		goto a
	}
	goto aa
a3:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ce)))
	em = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	cf = em
	cg = el
	goto a4
bc:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = bn
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = bm
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 8
	goto h
a5:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	ch = et
	goto a6
a7:
	ev = m.G0
	bl = ev - 16
	m.G0 = bl
	ci = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ci
	bm = ci
	bn = bl
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn6440(m, bm)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bc
	}
	goto ba
bb:
	m.G0 = bn + 16
	goto h
ab:
	eK = *(*int32)(unsafe.Add(a, _consts[26]))
	aN = eK
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, aN, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		z = aN
		A = aF
		B = aG
		C = aH
		D = aI
		E = aJ
		F = aK
		G = aL
		H = aM
		I = 4
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bx = 0
	eP = m.G1
	if eP == 2 {
		goto bd
	}
	cm = bx
	cn = bx
be:
	eW = m.G1
	if eW == 2 {
		goto bf
	}
	co = bx
bg:
	e3 = m.G1
	if e3 == 0 {
		goto bh
	}
	bz = cm
	bA = cn
bi:
	e5 = m.G1
	cq = 0
	if base.B2i32(e5 == cq)|base.B2i32(co == cq) != 0 {
		goto bj
	}
bk:
	e7 = m.G1
	if e7 == 0 {
		goto bl
	}
i:
	fh = m.G1
	if fh == 1 {
		z = bo
		A = bp
		B = bq
		C = br
		D = bs
		E = bt
		F = bu
		G = bv
		H = bw
		I = 5
		goto a
	}
	goto ai
bd:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cl)))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	cm = eV
	cn = eU
	goto be
bm:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = bA
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = bz
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	goto i
bf:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	co = e2
	goto bg
bh:
	e4 = m.G0
	by = e4 - 16
	m.G0 = by
	cp = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cp
	bz = cp
	bA = by
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn6440(m, bz)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bm
	}
	goto bk
bl:
	m.G0 = bA + 16
	goto i
aj:
	fj = *(*int32)(unsafe.Add(a, _consts[26]))
	bB = fj
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, bB, 17892304, 0)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		z = bB
		A = bp
		B = bq
		C = br
		D = bs
		E = bt
		F = bu
		G = bv
		H = bw
		I = 6
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3687(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, bp, bq, br, bs, bt, u, bu, bv, bw, bx, by, p, aB, aC, aD int32
	var aE, bz, bA, bB, bC, bD, bE, bF, aa, bG, bH, H, bI, I, J, K int32
	var L, bJ, aF, bK, bL, bM, bN, bO, h, bP, bQ, bR, bS, bT, bU, bV int32
	var c, aG, aH, v, w, ab, ac, bW, bX, bY, bZ, b0, b1, b2, g, b3 int32
	var b4, aI, q, x, b5, b6, aJ, aK, ad, r, f, b7, N, ae, af, b8 int32
	var aL, b9, ca, aM, cb, aN, aO, cc, aP, e, ag, cd, O, ce, cf, cg int32
	var ch, ci, P, cj, ck, cl, cm, ah, aQ, aR, aS, cn, co, cp, cq, cr int32
	var cs, ct, ai, cu, cv, aj, ak, cw, aT, al, aU, aV, aW, cx, aX, y int32
	var am, z, Q, an, R, cy, cz, aY, cA, cB, cC, aZ, a0, ao, S, ap int32
	var cD, T, aq, ar, cE, a1, cF, cG, a2, cH, a3, as, cI, at, a4, cJ int32
	var a5, U, cK, a6, a7, a8, a9, cL, cM, cN, cO, cP, cQ, V, cR, cS int32
	var cT, A, ba, cU, W, cV, X, s, cW, cX, cY, B, cZ, c0, c1, c2 int32
	var bb, c3, t, C, D, E, c4, c5, c6, bc, au, av, aw, c7, c8, Y int32
	var c9, da, db, bd, be, bf, bg, dc, dd, ax, de, df, dg, i, j, k int32
	var l, n, dh, di, dj, dk, dl, dm, o, dn, do, dp, dq, F, dr, ds int32
	var dt, du, dv, Z, ay, az, aA, dw, dx, bh, dy, bi, dz, bj, bk, bl int32
	var bm, bn, bo, dA, dB, dC, dD, dE, dF, G, dG, dH, dI int32
	d = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	p = l0
	aB = d
	aC = d
	aD = d
	aE = d
i:
	bz = m.G1
	if bz == 2 {
		goto j
	}
	aa = d
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	I = aB
	J = aC
	K = aD
	L = aE
m:
	bJ = m.G1
	aF = 0
	if base.B2i32(bJ == aF)|base.B2i32(aa == aF) != 0 {
		goto n
	}
	F = J
o:
	dr = m.G1
	if dr == 0 {
		goto p
	}
	Z = p
	ay = I
	az = K
	aA = L
q:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(aa == 1) != 0 {
		goto r
	}
	bi = Z
s:
	dz = m.G1
	if dz == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	by = *(*int32)(unsafe.Add(a, uint32(u)+16))
	p = bu
	aB = by
	aC = bv
	aD = bx
	aE = bw
	goto i
e:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bo
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + 4
	dF = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bk
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 20
	m.StepsLeft = b
	return 0
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	aa = bF
	goto k
l:
	bH = m.G0
	H = bH - 16
	m.G0 = H
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	I = H + 12
	J = H
	K = bI
	L = H + 8
	goto m
n:
	bK = m.G1
	if bK == 2 {
		goto u
	}
	c = K
	aG = d
	aH = d
	v = d
	w = d
	ab = I
	ac = L
v:
	bW = m.G1
	if bW == 2 {
		goto w
	}
	g = d
x:
	b3 = m.G1
	if b3 == 0 {
		goto y
	}
	q = aG
	x = aH
z:
	b5 = m.G1
	if b5 == 0 {
		goto A
	}
	ad = q
	r = v
	f = w
B:
	b7 = m.G1
	if b7 == 0 {
		goto C
	}
	af = ad
D:
	b8 = m.G1
	aL = 0
	if base.B2i32(b8 == aL)|base.B2i32(g == aL) != 0 {
		goto E
	}
F:
	ca = m.G1
	if ca == 0 {
		goto G
	}
	aM = af
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	e = c
	ag = aM
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	W = ag
L:
	cV = m.G1
	if cV == 0 {
		goto M
	}
	X = W
	s = r
N:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 2) != 0 {
		goto O
	}
	B = X
P:
	cZ = m.G1
	if cZ|B == 0 {
		bd = e
		be = B
		bf = s
		bg = f
		goto Q
	}
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	bb = e
S:
	c3 = m.G1
	if c3 == 0 {
		goto T
	}
	t = bb
	C = B
	D = s
	E = f
c:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	c6 = m.G1
	if c6 == 0 {
		goto W
	}
	bc = t
	au = C
	av = D
	aw = E
X:
	c7 = m.G1
	if c7 == 0 {
		goto Y
	}
	Y = bc
Z:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(g == 5) != 0 {
		goto aa
	}
ab:
	db = m.G1
	if db == 0 {
		goto ac
	}
	bd = Y
	be = au
	bf = av
	bg = aw
Q:
	dc = m.G1
	if dc == 0 {
		goto ad
	}
	ax = bd
ae:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 6) != 0 {
		goto af
	}
ag:
	dg = m.G1
	if dg == 0 {
		goto ah
	}
f:
	dq = m.G1
	if dq == 1 {
		bj = p
		bk = I
		bl = J
		bm = K
		bn = L
		bo = 0
		goto e
	}
	F = J
	goto o
u:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 28
	bO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = bP
	aG = bV
	aH = bR
	v = bS
	w = bT
	ab = bU
	ac = bQ
	goto v
a:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = n
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(o))) = i
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = l
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 28
	goto f
w:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	g = b2
	goto x
y:
	b4 = m.G0
	aI = b4 - 16
	m.G0 = aI
	q = base.B2i32(c == 0)
	x = aI
	goto z
A:
	if q != 0 {
		t = c
		C = q
		D = v
		E = w
		goto c
	}
	if c&3 != 0 {
		t = c
		C = q
		D = v
		E = w
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b6&31 != 12 {
		t = c
		C = q
		D = v
		E = w
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aK = aJ & -2
	ad = aK
	r = aK
	f = aJ
	goto B
C:
	N = ad
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == 17892528 {
		aM = N
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N+52)))
	if ae != 0 {
		N = ae
		goto ai
	}
	af = ae
	goto D
E:
	m.StepsLeft = b - 1
	Fn2371(m, r, 17892528)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		i = c
		j = af
		k = r
		l = f
		n = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aN = c + 20
	aO = f & 1
	if aO != 0 {
		goto aj
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = cc
ak:
	e = aP
	ag = aO
	goto J
aj:
	aP = aN
	goto ak
K:
	O = 0
	ce = m.G1
	if ce == 2 {
		goto al
	}
	ah = e
	aQ = O
	aR = O
	aS = O
am:
	cn = m.G1
	if cn == 2 {
		goto an
	}
	ai = O
ao:
	cu = m.G1
	if cu == 0 {
		goto ap
	}
	aj = aQ
	ak = aS
aq:
	cw = m.G1
	if ak != 0 {
		goto ar
	}
	aT = 1
as:
	if aT == 0 {
		U = aj
		goto d
	}
	al = ah
	aU = aj
	aV = aR
	aW = ak
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto au
	}
	z = al
	Q = aU
	an = aV
	R = aW
av:
	cy = m.G1
	if cy == 0 {
		goto aw
	}
ax:
	cz = m.G1
	aY = 0
	if base.B2i32(cz == aY)|base.B2i32(ai == aY) != 0 {
		goto ay
	}
az:
	cB = m.G1
	if cB == 0 {
		goto aA
	}
aB:
	cC = m.G1
	if cC == 0 {
		goto aC
	}
	ao = Q
	S = an
	ap = R
aD:
	cD = m.G1
	if cD == 0 {
		goto aE
	}
	ar = ao
aF:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ai == 1) != 0 {
		goto aG
	}
aH:
	cG = m.G1
	if cG == 0 {
		goto aI
	}
	a2 = ar
aJ:
	cH = m.G1
	if cH == 0 {
		goto aK
	}
	a5 = a2
aL:
	U = a5
d:
	cK = m.G1
	if cK == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ba = 1
	cU = m.G1
	if cU == ba {
		i = e
		j = ag
		k = r
		l = f
		n = ba
		goto a
	}
	W = A
	goto L
al:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(P)))
	ck = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ah = cj
	aQ = ck
	aR = cm
	aS = cl
	goto am
g:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = a9
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a7
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
	A = 0
	goto b
an:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	ai = ct
	goto ao
ap:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(ah+8))))
	aj = 1
	ak = cv & 128
	goto aq
ar:
	aT = cw
	goto as
au:
	aX = 0
	y = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if y == 2 {
		U = aX
		goto d
	}
	if y == 0 {
		goto aN
	}
	if y&3 != 0 {
		goto aO
	}
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if am&2048 != 0 {
		goto aP
	}
	z = y
	Q = aX
	an = am
	R = am&31 - 5
	goto av
aN:
	A = 1
	goto b
aO:
	A = 1
	goto b
aP:
	A = 1
	goto b
aw:
	switch R {
	case 0:
		U = Q
		goto d
	default:
	case 7:
		goto aB
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2372(m, z, 16819401)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		a6 = Q
		a7 = an
		a8 = R
		a9 = 0
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	aZ = *(*int32)(unsafe.Add(a, uint32(z+16)))
	a0 = aZ & -2
	ao = a0
	S = aZ
	ap = a0
	goto aD
aE:
	T = ao
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 17892528 {
		a2 = T
		goto aJ
	}
	aq = *(*int32)(unsafe.Add(a, uint32(T+52)))
	if aq != 0 {
		T = aq
		goto aQ
	}
	ar = aq
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2371(m, ap, 17892528)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cF = m.G1
	if cF == a1 {
		a6 = ar
		a7 = S
		a8 = ap
		a9 = a1
		goto g
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	a3 = z + 20
	as = 1
	if S&as == 0 {
		goto aR
	}
	at = a3
aS:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	cJ = base.B2i32(a4&128 == 0)
	if a4&128 == 0 {
		al = at
		aU = as
		aV = S
		aW = cJ
		goto at
	}
	a5 = as
	goto aL
aR:
	cI = *(*int32)(unsafe.Add(a, uint32(a3)))
	at = cI
	goto aS
aM:
	A = U
	goto b
M:
	if W != 0 {
		bc = e
		au = W
		av = r
		aw = f
		goto X
	}
	X = x + 12
	s = x + 8
	goto N
O:
	m.StepsLeft = b - 1
	cX = Fn3677(m, e, X, s)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = e
		j = X
		k = s
		l = f
		n = 2
		goto a
	}
	B = cX
	goto P
R:
	m.StepsLeft = b - 1
	c1 = Fn3677(m, e, ab, ac)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		i = e
		j = B
		k = s
		l = f
		n = 3
		goto a
	}
	bb = c1
	goto S
T:
	m.G0 = x + 16
	goto f
U:
	m.StepsLeft = b - 1
	Fn2372(m, t, 16819401)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = t
		j = C
		k = D
		l = E
		n = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	c8 = *(*int32)(unsafe.Add(a, _consts[48]))
	Y = c8
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16949865, 0)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = Y
		j = au
		k = av
		l = aw
		n = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	dd = *(*int32)(unsafe.Add(a, _consts[49]))
	ax = dd
	goto ae
af:
	m.StepsLeft = b - 1
	Fn2345(m, ax, 16950161, 0)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = ax
		j = be
		k = bf
		l = bg
		n = 6
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ds = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	du = *(*int32)(unsafe.Add(a, uint32(p+8)))
	dv = *(*int32)(unsafe.Add(a, uint32(p+4)))
	Z = dv
	ay = dt
	az = ds
	aA = du
	goto q
r:
	m.StepsLeft = b - 1
	dx = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, az, ay, aA)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dy = m.G1
	if dy == bh {
		bj = Z
		bk = ay
		bl = F
		bm = az
		bn = aA
		bo = bh
		goto e
	}
	bi = dx
	goto s
t:
	m.G0 = F + 16
	m.StepsLeft = b
	return bi
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bt, bu, bv, bw, bx, l, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var P, c, d, i, aA, f, g, ak, e, bH, bI, bJ, bK, bL, bM, bN int32
	var j, bO, bP, aB, y, bQ, aC, bR, bS, k, bT, Q, bU, aD, aE, aF int32
	var al, bV, bW, bX, bY, bZ, b0, b1, b2, v, b3, b4, b5, b6, b7, b8 int32
	var b9, aG, ca, aH, cb, am, cc, aI, aJ, cd, ce, cf, cg, ch, ci, cj int32
	var aK, ck, cl, cm, cn, co, an, aL, cp, R, cq, S, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, T, cA, cB, cC, cD, cE, cF, cG, cH, aM, aN int32
	var cI, cJ, aO, cK, cL, cM, cN, cO, cP, aP, cQ, cR, cS, cT, cU, aQ int32
	var cV, aR, A, cW, cX, aS, w, cY, U, cZ, ao, aT, c0, aU, aV, aW int32
	var aX, B, C, V, aY, ap, c1, c2, c3, aZ, W, aq, c4, a0, X, D int32
	var c5, a1, a2, c6, a3, c7, c8, c9, da, db, a4, dc, dd, Y, a5, de int32
	var df, dg, dh, di, dj, dk, a6, dl, dm, Z, dn, a7, ar, do, dp, z int32
	var dq, a8, dr, a9, ds, dt, du, dv, dw, dx, ba, dy, dz, dA, bb, dB int32
	var bc, bd, as, dC, be, h, dD, bf, dE, dF, bg, aa, at, bh, bi, dG int32
	var ab, bj, dH, dI, bk, ac, au, bl, bm, dJ, ad, ae, E, F, dK, dL int32
	var dM, dN, af, G, H, I, J, dO, dP, ag, dQ, dR, dS, bn, av, aw int32
	var ax, ay, dT, dU, ah, dV, dW, dX, ai, K, L, N, O, dY, dZ, aj int32
	var d0, d1, d2, bo, bp, bq, br, bs, d3, d4, az, d5, d6, d7, n, o int32
	var p, q, r, s, t, d8, d9, ea, eb, ec, ed, u, ee, ef, eg int32
	x = 0
	bt = m.G1
	if bt == 2 {
		goto j
	}
	P = l0
	c = l1
	d = l2
	i = l3
	aA = x
	f = x
	g = x
	ak = x
	e = x
k:
	bH = m.G1
	if bH == 2 {
		goto l
	}
	j = x
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	y = aA
o:
	bQ = m.G1
	aC = 0
	if base.B2i32(bQ == aC)|base.B2i32(j == aC) != 0 {
		goto p
	}
	k = ak
q:
	bT = m.G1
	if bT != 0 {
		goto r
	}
	Q = base.B2i32(c == 0)
s:
	bU = m.G1
	if bU == 0 {
		goto t
	}
	al = Q
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	R = al
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	S = R
y:
	cr = m.G1
	if cr|S != 0 {
		goto z
	}
	A = d >> 1
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	aV = S
	aW = A
	aX = f
	B = g
C:
	C = aV
	V = aW
	aY = aX
	ap = e
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	W = C
	aq = aY
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	X = W
	D = V
H:
	c5 = m.G1
	if c5|X == 0 {
		goto I
	}
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(j == 3) != 0 {
		goto J
	}
	bc = D
K:
	bd = X
	as = bc
L:
	dC = m.G1
	if dC == 0 {
		goto M
	}
	be = bd
	h = as
N:
	dD = m.G1
	if dD == 0 {
		goto O
	}
	ae = be
	E = aq
	F = ap
P:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(j == 4) != 0 {
		goto Q
	}
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	af = ae
	G = h
	H = E
	I = B
	J = F
b:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	ag = af
U:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	dS = m.G1
	if dS == 0 {
		goto X
	}
	bn = ag
	av = G
	aw = H
	ax = I
	ay = J
Y:
	dT = m.G1
	if dT == 0 {
		goto Z
	}
	ah = bn
aa:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(j == 6) != 0 {
		goto ab
	}
ac:
	dX = m.G1
	if dX == 0 {
		goto ad
	}
	ai = ah
	K = av
	L = aw
	N = ax
	O = ay
c:
	dY = m.G1
	if dY == 0 {
		goto ae
	}
	aj = ai
af:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(j == 7) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if d2 == 0 {
		goto ai
	}
	bo = aj
	bp = K
	bq = L
	br = N
	bs = O
aj:
	d3 = m.G1
	if d3 == 0 {
		goto ak
	}
	az = bo
al:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(j == 8) != 0 {
		goto am
	}
an:
	d7 = m.G1
	if d7 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 36
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	bz = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	P = by
	c = bG
	d = bz
	i = bA
	aA = bB
	f = bC
	g = bD
	ak = bE
	e = bF
	goto k
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = t
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = s
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 36
	m.StepsLeft = b
	return 0
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	j = bN
	goto m
n:
	bP = m.G0
	aB = bP - 16
	m.G0 = aB
	y = aB
	goto o
p:
	m.StepsLeft = b - 1
	bR = Fn3686(m, P)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		n = P
		o = d
		p = f
		q = g
		r = ak
		s = e
		t = 0
		goto a
	}
	k = bR
	goto q
r:
	Q = P
	goto s
t:
	if Q != 0 {
		af = Q
		G = d
		H = f
		I = g
		J = e
		goto b
	}
	aD = c & 3
	if aD != 0 {
		af = aD
		G = d
		H = f
		I = g
		J = e
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = base.B2i32(aE&31 != 7)
	if aE&31 != 7 {
		af = aF
		G = d
		H = f
		I = g
		J = e
		goto b
	}
	al = aF
	goto u
v:
	bW = m.G1
	if bW == 2 {
		goto ap
	}
	v = d
aq:
	b3 = m.G1
	if b3 == 2 {
		goto ar
	}
	aG = 0
as:
	ca = m.G1
	if ca == 0 {
		goto at
	}
	am = v
au:
	cc = m.G1
	aI = 0
	if base.B2i32(cc == aI)|base.B2i32(aG == aI) != 0 {
		goto av
	}
aw:
	ce = m.G1
	if ce == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aL = 1
	cp = m.G1
	if cp == aL {
		n = al
		o = d
		p = f
		q = g
		r = k
		s = e
		t = aL
		goto a
	}
	R = an
	goto w
ap:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	v = b2
	goto aq
ay:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aJ
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aK = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aK
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = am
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aK
	an = 0
	goto d
ar:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aG = b9
	goto as
at:
	if v&1 != 0 {
		goto az
	}
	if v == 0 {
		goto e
	}
	if v&2 != 0 {
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if aH&31 != 10 {
		goto e
	}
	an = base.B2i32(aH&8192 == 0)
	goto d
az:
	an = int32(uint32(v) >> 31)
	goto d
e:
	cb = *(*int32)(unsafe.Add(a, _consts[50]))
	am = cb
	goto au
av:
	aJ = 0
	m.StepsLeft = b - 1
	Fn2345(m, am, 16819254, aJ)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ay
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if R != 0 {
		bn = R
		av = d
		aw = f
		ax = g
		ay = e
		goto Y
	}
	S = base.B2i32(d&1 == 0)
	goto y
z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 2) != 0 {
		goto aA
	}
	aR = d
aB:
	A = aR
	goto A
aA:
	ct = m.G1
	if ct == 2 {
		goto aC
	}
	T = d
aD:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto aE
	}
	aM = 0
aF:
	if base.B2i32(cA == 0)|base.B2i32(aM == 0) != 0 {
		goto aG
	}
	aO = T
aH:
	cK = m.G1
	if cK == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cV = m.G1
	if cV == 1 {
		n = S
		o = d
		p = f
		q = g
		r = k
		s = e
		t = 2
		goto a
	}
	aR = aQ
	goto aB
aC:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	T = cz
	goto aD
aJ:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aN
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aP = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + aP
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = T
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aP
	aQ = 0
	goto h
aE:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aM = cH
	goto aF
aG:
	aN = 0
	m.StepsLeft = b - 1
	cI = Fn4279(m, T, aN)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto aJ
	}
	aO = cI
	goto aH
aI:
	aQ = aO
	goto h
B:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = A
	cX = base.B2i32(i == 0)
	if i == 0 {
		ai = cX
		K = A
		L = f
		N = g
		O = e
		goto c
	}
	aS = i & 3
	if aS != 0 {
		ai = aS
		K = A
		L = f
		N = g
		O = e
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	cY = base.B2i32(w&31 != 7)
	if w&31 != 7 {
		ai = cY
		K = w
		L = f
		N = g
		O = e
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if U&8192 != 0 {
		goto aK
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ao = cZ
aL:
	aT = base.B2i32(w&8192 == 0)
	if w&8192 == 0 {
		goto aM
	}
	aU = int32(uint32(w)>>15) & 127
aN:
	if aU != ao {
		bo = U
		bp = w
		bq = aT
		br = ao
		bs = e
		goto aj
	}
	aV = U
	aW = 0
	aX = aT
	B = c + 12
	goto C
aK:
	ao = int32(uint32(U)>>15) & 127
	goto aL
aM:
	c0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	aU = c0
	goto aN
E:
	c2 = base.B2i32(C&8192 == 0)
	if C&8192 == 0 {
		goto aO
	}
	aZ = int32(uint32(C)>>15) & 127
aP:
	W = base.B2i32(V < aZ)
	aq = c2
	goto F
aO:
	c3 = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = c3
	goto aP
G:
	if W != 0 {
		be = W
		h = V
		goto N
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	X = base.B2i32(1073741823 < uint32(a0))
	D = a0
	goto H
I:
	a1 = 1
	a2 = D << (uint(a1) % 32)
	bd = a2
	as = a2 | a1
	goto L
J:
	a3 = 0
	c7 = m.G1
	if c7 == 2 {
		goto aQ
	}
	Y = D
	a5 = a3
aR:
	de = m.G1
	if de == 2 {
		goto aS
	}
	a6 = a3
aT:
	dl = m.G1
	if dl == 0 {
		goto aU
	}
	Z = a5
aV:
	dn = m.G1
	a7 = 0
	if base.B2i32(dn == a7)|base.B2i32(a6 == a7) != 0 {
		goto aW
	}
	z = Z
aX:
	dq = m.G1
	if dq == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dB = m.G1
	if dB == 1 {
		n = X
		o = D
		p = aq
		q = B
		r = k
		s = ap
		t = 3
		goto a
	}
	bc = bb
	goto K
aQ:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(a4)))
	dd = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Y = dc
	a5 = dd
	goto aR
aZ:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = Y
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = Z
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	bb = 0
	goto i
aS:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	a6 = dk
	goto aT
aU:
	dm = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = dm
	goto aV
aW:
	ar = 1
	m.StepsLeft = b - 1
	do = Fn1604(m, Z, ar, ar)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == ar {
		goto aZ
	}
	z = do
	goto aX
aY:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if a8&16384 != 0 {
		goto a0
	}
	dr = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = Y
	a9 = 1
a1:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = a9
	bb = z
	goto i
a0:
	*(*int32)(unsafe.Add(a, uint32(z))) = a8&-16744449 | 32768
	a9 = Y
	goto a1
M:
	m.G0 = y + 16
	m.StepsLeft = b
	return as
O:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&8192 != 0 {
		goto a2
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c+20)))
	dF = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bg = dE
	aa = dF
a3:
	at = 2
	if aa == 0 {
		ab = at
		goto f
	}
	if h < 0 {
		goto a4
	}
	if aa <= h {
		ab = at
		goto f
	}
	bi = h
a5:
	dG = *(*int32)(unsafe.Add(a, uint32(bg+bi<<2)))
	ab = dG
f:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if bj&8192 != 0 {
		goto a6
	}
	dH = *(*int32)(unsafe.Add(a, uint32(i+20)))
	dI = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bk = dH
	ac = dI
a7:
	au = 2
	if ac == 0 {
		ad = au
		goto g
	}
	if h < 0 {
		goto a8
	}
	if ac <= h {
		ad = au
		goto g
	}
	bm = h
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(bk+bm<<2)))
	ad = dJ
g:
	ae = ab
	E = y + 12
	F = ad
	goto P
a2:
	bg = c + 12
	aa = int32(uint32(bf)>>15) & 127
	goto a3
a4:
	bh = aa + h
	if 0 <= bh {
		bi = bh
		goto a5
	}
	ab = at
	goto f
a6:
	bk = i + 12
	ac = int32(uint32(bj)>>15) & 127
	goto a7
a8:
	bl = ac + h
	if 0 <= bl {
		bm = bl
		goto a9
	}
	ad = au
	goto g
Q:
	m.StepsLeft = b - 1
	Fn3755(m, k, ae, E, F)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		n = ae
		o = h
		p = E
		q = B
		r = k
		s = F
		t = 4
		goto a
	}
	goto R
S:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	C = dN
	V = h + 1
	aY = E
	ap = F
	goto D
T:
	dP = *(*int32)(unsafe.Add(a, _consts[31]))
	ag = dP
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16947975, 0)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		n = ag
		o = G
		p = H
		q = I
		r = k
		s = J
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	dU = *(*int32)(unsafe.Add(a, _consts[31]))
	ah = dU
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16949522, 0)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		n = ah
		o = av
		p = aw
		q = ax
		r = k
		s = ay
		t = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dZ = *(*int32)(unsafe.Add(a, _consts[31]))
	aj = dZ
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16947939, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		n = aj
		o = K
		p = L
		q = N
		r = k
		s = O
		t = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d4 = *(*int32)(unsafe.Add(a, _consts[31]))
	az = d4
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, az, 16949074, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		n = az
		o = bp
		p = bq
		q = br
		r = k
		s = bs
		t = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cA, cB, cC, cD, cE, h, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var c, e, d, bv, G, H, bw, I, i, cO, cP, cQ, cR, cS, cT, cU int32
	var k, cV, cW, bx, y, l, cX, cY, by, bz, ab, aP, ac, cZ, J, bA int32
	var aQ, aR, aS, c0, bB, c1, c2, bC, bD, c3, bE, c4, bF, aT, ad, f int32
	var z, p, c5, c6, bG, c7, aU, c8, ae, c9, aV, bH, A, K, n, da int32
	var bI, db, af, dc, dd, de, df, dg, ag, dh, di, dj, dk, aW, bJ, bK int32
	var bL, dl, dm, dn, do, dp, dq, dr, aX, ds, dt, aY, aZ, du, bM, a0 int32
	var bN, bO, bP, dv, bQ, L, a1, N, ah, a2, ai, dw, dx, bR, dy, dz int32
	var dA, bS, bT, a3, aj, a4, dB, ak, a5, a6, dC, bU, dD, dE, bV, dF int32
	var bW, a7, dG, a8, bX, dH, bY, al, dI, bZ, b0, b1, b2, dJ, dK, dL int32
	var dM, dN, dO, am, dP, dQ, dR, O, dS, an, dT, b3, P, dU, b4, b5 int32
	var ao, Q, dV, b6, b7, b8, ap, R, aq, dW, dX, dY, B, dZ, d0, a9 int32
	var b9, ca, ba, ar, as, d1, at, d2, d3, d4, d5, d6, au, d7, d8, d9 int32
	var ea, av, bb, cb, bc, eb, ec, ed, ee, ef, eg, eh, aw, ei, ej, ax int32
	var ek, cc, bd, C, D, E, el, g, em, cd, ce, ay, S, az, be, en int32
	var aA, bf, bg, eo, cf, ep, eq, bh, er, cg, es, aB, et, bi, ch, ci int32
	var bj, cj, ck, cl, eu, cm, bk, bl, bm, ev, ew, aC, ex, cn, ey, ez int32
	var T, aD, aE, aF, eA, eB, eC, bn, bo, bp, bq, br, eD, eE, eF, eG int32
	var eH, eI, aG, eJ, eK, eL, co, eM, bs, eN, aH, aI, cp, cq, cr, cs int32
	var aJ, aK, aL, aM, aN, U, aO, eO, F, V, W, X, Y, Z, aa, eP int32
	var eQ, eR, ct, cu, cv, cw, cx, cy, cz, eS, eT, bt, eU, eV, eW, q int32
	var r, s, t, u, v, w, x, eX, eY, eZ, e0, e1, e2, j, e3, e4 int32
	var e5 int32
	var bu int64
	o = 0
	cA = m.G1
	if cA == 2 {
		goto j
	}
	c = l0
	e = l1
	d = l2
	bv = o
	G = o
	H = o
	bw = o
	I = o
	i = o
k:
	cO = m.G1
	if cO == 2 {
		goto l
	}
	k = o
m:
	cV = m.G1
	if cV == 0 {
		goto n
	}
	y = bv
	l = bw
o:
	cX = m.G1
	if cX == 0 {
		goto p
	}
	ab = y
	aP = G
	ac = I
q:
	cZ = m.G1
	if cZ == 0 {
		goto r
	}
	aR = aP
	aS = H
s:
	c0 = m.G1
	bB = 0
	if base.B2i32(c0 == bB)|base.B2i32(k == bB) != 0 {
		goto t
	}
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	bC = aR
	bD = aS
w:
	c3 = m.G1
	if c3 == 0 {
		goto x
	}
	ad = ab
	f = bC
	z = bD
	p = ac
y:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
	aU = ad
A:
	c8 = m.G1
	if c8 != 0 {
		goto B
	}
	ae = base.B2i32(aU == 0)
C:
	c9 = m.G1
	if c9 == 0 {
		goto D
	}
	A = ae
	K = z
	n = i
E:
	da = m.G1
	if K != 0 {
		goto F
	}
	bI = 1
G:
	if bI != 0 {
		goto H
	}
	P = K
I:
	dU = m.G1
	if dU == 0 {
		goto J
	}
	ao = c
	Q = p
K:
	dV = m.G1
	if dV == 0 {
		goto L
	}
	ap = ao
	R = d
	aq = A
M:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(k == 3) != 0 {
		goto N
	}
	B = ap
O:
	dZ = m.G1
	if dZ == 0 {
		goto P
	}
	ca = R
Q:
	ba = B
	ar = ca
	as = aq
R:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(k == 4) != 0 {
		goto S
	}
	bs = ba
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	cq = bs
	cr = f
	cs = Q
V:
	aJ = cq
	aK = ar
	aL = as
	aM = cr
	aN = P
	U = cs
	aO = n
c:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	F = aJ
	V = aK
	W = aL
	X = aM
	Y = aN
	Z = U
	aa = aO
d:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(k == 5) != 0 {
		goto X
	}
Y:
	eR = m.G1
	if eR == 0 {
		goto Z
	}
	ct = F
	cu = V
	cv = W
	cw = X
	cx = Y
	cy = Z
	cz = aa
aa:
	eS = m.G1
	if eS == 0 {
		goto ab
	}
	bt = ct
ac:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(k == 6) != 0 {
		goto ad
	}
ae:
	eW = m.G1
	if eW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 36
	cE = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(h)))
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = cF
	e = cN
	d = cG
	bv = cH
	G = cI
	H = cL
	bw = cJ
	I = cK
	i = cM
	goto k
a:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = x
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = w
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 36
	m.StepsLeft = b
	return 0
l:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	k = cU
	goto m
n:
	cW = m.G0
	bx = cW - 16
	m.G0 = bx
	y = base.B2i32(c == 0)
	l = bx
	goto o
p:
	if y != 0 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	if c&3 != 0 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY&31 != 12 {
		F = c
		V = d
		W = y
		X = G
		Y = H
		Z = I
		aa = i
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bz = by & -2
	ab = bz
	aP = bz
	ac = by
	goto q
r:
	J = aP
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = base.B2i32(J == 17892528)
	if J == 17892528 {
		bC = J
		bD = bA
		goto w
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if aQ != 0 {
		J = aQ
		goto ag
	}
	aR = aQ
	aS = bA
	goto s
t:
	m.StepsLeft = b - 1
	Fn2371(m, ab, 17892528)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		q = c
		r = d
		s = ab
		t = aR
		u = aS
		v = ac
		w = i
		x = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	bE = c + 20
	if ac&1 == 0 {
		goto ah
	}
	bF = bE
ai:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aT
	ad = l + 8
	f = bF
	z = l + 12
	p = aT
	goto y
ah:
	c4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = c4
	goto ai
z:
	m.StepsLeft = b - 1
	c6 = Fn3677(m, f, z, ad)
	a = m.M
	b = m.StepsLeft
	bG = 1
	c7 = m.G1
	if c7 == bG {
		q = c
		r = d
		s = ad
		t = f
		u = z
		v = p
		w = i
		x = bG
		goto a
	}
	aU = c6
	goto A
B:
	ae = aU
	goto C
D:
	if ae != 0 {
		aJ = c
		aK = d
		aL = ae
		aM = f
		aN = z
		U = p
		aO = i
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if aV == 0 {
		aJ = c
		aK = d
		aL = aV
		aM = f
		aN = z
		U = p
		aO = i
		goto c
	}
	bH = d & 1
	A = aV
	K = base.B2i32(bH == 0)
	n = bH
	goto E
F:
	bI = da
	goto G
H:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(k == 2) != 0 {
		goto aj
	}
	an = K
ak:
	dT = m.G1
	if an != 0 {
		goto al
	}
	b3 = 1
am:
	if b3 == 0 {
		aJ = c
		aK = d
		aL = A
		aM = f
		aN = an
		U = p
		aO = n
		goto c
	}
	P = an
	goto I
aj:
	af = 0
	dc = m.G1
	if dc == 2 {
		goto an
	}
	aW = f
	bJ = af
	bK = af
	bL = af
ao:
	dl = m.G1
	if dl == 2 {
		goto ap
	}
	aX = af
aq:
	ds = m.G1
	if ds == 0 {
		goto ar
	}
	aY = bJ
	aZ = bL
as:
	du = m.G1
	if aZ != 0 {
		goto at
	}
	bM = 1
au:
	if bM == 0 {
		al = aY
		goto e
	}
	a0 = aW
	bN = aY
	bO = bK
	bP = aZ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = m.G1
	if dv == 0 {
		goto aw
	}
	N = a0
	ah = bN
	a2 = bO
	ai = bP
ax:
	dw = m.G1
	if dw == 0 {
		goto ay
	}
az:
	dx = m.G1
	bR = 0
	if base.B2i32(dx == bR)|base.B2i32(aX == bR) != 0 {
		goto aA
	}
aB:
	dz = m.G1
	if dz == 0 {
		goto aC
	}
aD:
	dA = m.G1
	if dA == 0 {
		goto aE
	}
	a3 = ah
	aj = a2
	a4 = ai
aF:
	dB = m.G1
	if dB == 0 {
		goto aG
	}
	a6 = a3
aH:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(aX == 1) != 0 {
		goto aI
	}
aJ:
	dE = m.G1
	if dE == 0 {
		goto aK
	}
	bV = a6
aL:
	dF = m.G1
	if dF == 0 {
		goto aM
	}
	bY = bV
aN:
	al = bY
e:
	dI = m.G1
	if dI == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dS = m.G1
	if dS == 1 {
		q = c
		r = d
		s = A
		t = f
		u = K
		v = p
		w = n
		x = 2
		goto a
	}
	an = O
	goto ak
an:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 16
	dg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	aW = dh
	bJ = di
	bK = dk
	bL = dj
	goto ao
h:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = b2
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(am))) = N
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = b1
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	O = 0
	goto b
ap:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aX = dr
	goto aq
ar:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	aY = 1
	aZ = dt & 128
	goto as
at:
	bM = du
	goto au
aw:
	bQ = 0
	L = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	if L == 2 {
		al = bQ
		goto e
	}
	if L == 0 {
		goto aP
	}
	if L&3 != 0 {
		goto aQ
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a1&2048 != 0 {
		goto aR
	}
	N = L
	ah = bQ
	a2 = a1
	ai = a1&31 - 5
	goto ax
aP:
	O = 1
	goto b
aQ:
	O = 1
	goto b
aR:
	O = 1
	goto b
ay:
	switch ai {
	case 0:
		al = ah
		goto e
	default:
	case 7:
		goto aD
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2372(m, N, 16819401)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		bZ = ah
		b0 = a2
		b1 = ai
		b2 = 0
		goto h
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bS = *(*int32)(unsafe.Add(a, uint32(N+16)))
	bT = bS & -2
	a3 = bT
	aj = bS
	a4 = bT
	goto aF
aG:
	ak = a3
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 17892528 {
		bV = ak
		goto aL
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if a5 != 0 {
		ak = a5
		goto aS
	}
	a6 = a5
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2371(m, a4, 17892528)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dD = m.G1
	if dD == bU {
		bZ = a6
		b0 = aj
		b1 = a4
		b2 = bU
		goto h
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	bW = N + 20
	a7 = 1
	if aj&a7 == 0 {
		goto aT
	}
	a8 = bW
aU:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	dH = base.B2i32(bX&128 == 0)
	if bX&128 == 0 {
		a0 = a8
		bN = a7
		bO = aj
		bP = dH
		goto av
	}
	bY = a7
	goto aN
aT:
	dG = *(*int32)(unsafe.Add(a, uint32(bW)))
	a8 = dG
	goto aU
aO:
	O = al
	goto b
al:
	b3 = dT
	goto am
J:
	b4 = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(f+b4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(e+36))) = bu
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 1
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bu
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 4294967296
	*(*uint8)(unsafe.Add(a, uint32(e+12))) = uint8(base.B2i32(n == 0))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b5
	*(*int32)(unsafe.Add(a, uint32(e+b4))) = A
	*(*int64)(unsafe.Add(a, uint32(e+44))) = bu
	if d&2 != 0 {
		goto aV
	}
aW:
	ao = base.B2i32(d&4 == 0)
	Q = b5
	goto K
aV:
	*(*int32)(unsafe.Add(a, uint32(e+16))) = 16911135
	goto aW
L:
	if ao != 0 {
		ba = ao
		ar = d
		as = A
		goto R
	}
	b6 = 12
	b7 = d & b6
	if b7 == b6 {
		goto aX
	}
	b8 = 1
aY:
	ap = b8
	R = b7
	aq = e + 36
	goto M
aX:
	b8 = 2
	goto aY
N:
	m.StepsLeft = b - 1
	dX = Fn2889(m, ap, 4)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		q = ap
		r = R
		s = aq
		t = f
		u = P
		v = Q
		w = n
		x = 3
		goto a
	}
	B = dX
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(aq))) = B
	d0 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if R == 12 {
		goto aZ
	}
	b9 = R
a0:
	*(*int32)(unsafe.Add(a, uint32(e+48))) = B
	ca = b9
	goto Q
aZ:
	a9 = B + 4
	*(*int32)(unsafe.Add(a, uint32(e+40))) = a9
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	b9 = a9
	goto a0
S:
	at = 0
	d2 = m.G1
	if d2 == 2 {
		goto a1
	}
	av = f
	bb = at
	cb = at
	bc = at
a2:
	eb = m.G1
	if eb == 2 {
		goto a3
	}
	aw = at
a4:
	ei = m.G1
	if ei == 0 {
		goto a5
	}
	ax = cb
a6:
	ek = m.G1
	if ax != 0 {
		goto a7
	}
	cc = 1
a8:
	if cc != 0 {
		goto a9
	}
	bj = av
	cj = bb
	ck = ax
	cl = bc
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	cm = bj
	bk = cj
	bl = ck
	bm = cl
bc:
	ev = m.G1
	if ev == 0 {
		goto bd
	}
	aC = cm
be:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aw == 1) != 0 {
		goto bf
	}
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	T = aC
	aD = bk
	aE = bl
	aF = bm
f:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aw == 2) != 0 {
		goto bi
	}
bj:
	eC = m.G1
	if eC == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		q = ba
		r = ar
		s = as
		t = f
		u = P
		v = Q
		w = n
		x = 4
		goto a
	}
	bs = co
	goto T
a1:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 16
	d6 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(au)))
	d8 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = d7
	bb = ea
	cb = d8
	bc = d9
	goto a2
g:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = br
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bn
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bo
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 16
	co = 0
	goto i
a3:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	aw = eh
	goto a4
a5:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(av+9))))
	ax = base.B2i32(ej&2 == 0)
	goto a6
a7:
	cc = ek
	goto a8
a9:
	bd = av
	C = bb
	D = ax
	E = bc
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = m.G1
	if el == 0 {
		goto bm
	}
	ay = bd
	S = C
	az = D
	be = E
bn:
	en = m.G1
	if en == 0 {
		goto bo
	}
	bg = be
bp:
	eo = m.G1
	cf = 0
	if base.B2i32(eo == cf)|base.B2i32(aw == cf) != 0 {
		goto bq
	}
br:
	eq = m.G1
	if eq == 0 {
		goto bs
	}
	bh = bg
bt:
	er = m.G1
	if er == 0 {
		goto bu
	}
	ch = ay
	ci = az
bv:
	bj = ch
	cj = S
	ck = ci
	cl = bh
	goto ba
bm:
	g = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	if g == 2 {
		cm = g
		bk = C
		bl = D
		bm = E
		goto bc
	}
	if g == 0 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	if g&3 != 0 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	if em&31 != 12 {
		T = g
		aD = C
		aE = D
		aF = E
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g+16)))
	ce = cd & -2
	ay = g
	S = cd
	az = ce
	be = ce
	goto bn
bo:
	aA = be
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == 17892528 {
		bh = aA
		goto bt
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aA+52)))
	if bf != 0 {
		aA = bf
		goto bw
	}
	bg = bf
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn2371(m, az, 17892528)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bn = ay
		bo = S
		bp = az
		bq = bg
		br = 0
		goto g
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cg = ay + 20
	if S&1 == 0 {
		goto bx
	}
	aB = cg
by:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aB+9))))
	bi = et & 2
	if bi != 0 {
		bd = aB
		C = S
		D = bi
		E = bh
		goto bl
	}
	ch = aB
	ci = bi
	goto bv
bx:
	es = *(*int32)(unsafe.Add(a, uint32(cg)))
	aB = es
	goto by
bb:
	co = bj
	goto i
bd:
	ew = *(*int32)(unsafe.Add(a, _consts[49]))
	aC = ew
	goto be
bf:
	m.StepsLeft = b - 1
	Fn2345(m, aC, 16950067, 0)
	a = m.M
	b = m.StepsLeft
	cn = 1
	ey = m.G1
	if ey == cn {
		bn = aC
		bo = bk
		bp = bl
		bq = bm
		br = cn
		goto g
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn2372(m, T, 16819401)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bn = T
		bo = aD
		bp = aE
		bq = aF
		br = 2
		goto g
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aH = bs + 16
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI == -1 {
		ct = aH
		cu = ar
		cv = as
		cw = aI
		cx = P
		cy = Q
		cz = n
		goto aa
	}
	cp = 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI + cp
	cq = aH
	cr = aI
	cs = cp
	goto V
W:
	m.G0 = l + 16
	m.StepsLeft = b
	return U
X:
	m.StepsLeft = b - 1
	Fn2372(m, F, 16819401)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		q = F
		r = V
		s = W
		t = X
		u = Y
		v = Z
		w = aa
		x = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eT = *(*int32)(unsafe.Add(a, _consts[51]))
	bt = eT
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, bt, 16948975, 0)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		q = bt
		r = cu
		s = cv
		t = cw
		u = cx
		v = cy
		w = cz
		x = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bW, bX, bY, bZ, b0, g, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, v, w, D, ag, G, aM, aN, aO, H, I, cb, cc, cd, ce, cf int32
	var cg, ch, h, ci, cj, E, aP, aQ, c, ah, z, ck, aR, aS, cl, cm int32
	var cn, co, cp, cq, cr, ai, cs, ct, cu, cv, cw, cx, cy, cz, aT, aU int32
	var cA, cB, aV, cC, cD, cE, cF, cG, cH, aW, cI, cJ, cK, cL, cM, aX int32
	var cN, J, cO, cP, aY, cQ, cR, cS, cT, cU, cV, cW, aj, cX, cY, cZ int32
	var c0, c1, c2, c3, c4, aZ, a0, c5, c6, K, c7, c8, c9, da, db, dc int32
	var a1, dd, de, df, dg, dh, a2, a3, di, x, dj, dk, a4, j, k, dl int32
	var dm, dn, do, dp, a5, ak, dq, a6, y, dr, u, ds, dt, du, A, dv int32
	var a7, al, B, dw, am, L, a8, a9, ba, bb, dx, dy, dz, N, F, dA int32
	var dB, dC, bc, dD, an, O, P, dE, ao, dF, dG, dH, dI, dJ, ap, dK int32
	var dL, dM, d, bd, be, dN, dO, dP, dQ, dR, dS, dT, aq, dU, dV, dW int32
	var dX, dY, dZ, d0, bf, d1, bg, d2, bh, Q, R, d3, d4, S, d5, bi int32
	var d6, bj, d7, bk, ar, as, d8, d9, at, ea, bl, eb, bm, bn, bo, bp int32
	var ec, ed, ee, ef, eg, eh, au, ei, ej, ek, el, em, bq, T, U, en int32
	var V, eo, av, ep, eq, er, es, et, aw, eu, ev, ew, e, br, bs, ex int32
	var ey, ez, eA, eB, eC, eD, ax, eE, eF, eG, eH, eI, eJ, eK, bt, eL int32
	var bu, eM, bv, W, X, eN, eO, Y, eP, bw, eQ, bx, eR, by, ay, az int32
	var eS, eT, aA, eU, bz, eV, bA, bB, bC, bD, eW, eX, eY, eZ, e0, e1 int32
	var aB, e2, e3, e4, e5, e6, e7, Z, e8, e9, fa, bE, aC, aa, fb, ab int32
	var fc, aD, fd, fe, ff, fg, fh, aE, fi, fj, fk, f, bF, bG, fl, fm int32
	var fn, fo, fp, fq, fr, aF, fs, ft, fu, fv, fw, fx, fy, bH, fz, bI int32
	var fA, bJ, ac, ad, fB, fC, ae, fD, bK, fE, bL, fF, bM, aG, aH, fG int32
	var fH, aI, fI, bN, fJ, bO, bP, bQ, bR, fK, fL, fM, fN, fO, fP, aJ int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aK, f2, f3, f4 int32
	var f5, f6, f7, f8, f9, bS, ga, gb, gc, gd, ge, gf, gg, bT, gh, gi int32
	var gj, gk, gl, gm, gn, l, n, o, p, q, r, s, t, gp, gq, gr int32
	var gs, gt, gu, i, gv, gw, gx int32
	var gy, af, bU, bV, aL, gz, gA int64
	_, _, _ = dY, eI, fw
	C = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	v = l0
	w = l1
	D = l2
	ag = l3
	af = l4
	G = l5
	aM = C
	aN = C
	aO = C
	H = C
	I = C
n:
	cb = m.G1
	if cb == 2 {
		goto o
	}
	h = C
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	c = aM
	ah = aN
	z = aO
r:
	ck = m.G1
	aR = 0
	if base.B2i32(ck == aR)|base.B2i32(h == aR) != 0 {
		goto s
	}
	J = ah
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
v:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 1) != 0 {
		goto w
	}
	x = J
x:
	dj = m.G1
	if dj == 0 {
		goto y
	}
	j = H
	k = I
z:
	dl = m.G1
	if dl == 0 {
		goto A
	}
B:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
D:
	do = m.G1
	if do == 0 {
		goto E
	}
F:
	dp = m.G1
	if dp != 0 {
		goto G
	}
	a5 = 1
H:
	ak = a5
I:
	dq = m.G1
	if dq == 0 {
		goto J
	}
K:
	y = ak
L:
	dr = m.G1
	if dr == 0 {
		goto M
	}
	u = D
N:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	A = x
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	al = v
	B = w
R:
	dw = m.G1
	if dw == 0 {
		goto S
	}
	N = al
	F = B
T:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
	bc = N
V:
	dD = m.G1
	if dD == 0 {
		goto W
	}
	O = bc
	P = A
X:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(h == 5) != 0 {
		goto Y
	}
Z:
	em = m.G1
	if em == 0 {
		goto aa
	}
	bq = O
	T = F
	U = P
ab:
	en = m.G1
	if en != 0 {
		goto ac
	}
	V = c + 40
ad:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	e6 = m.G1
	if e6 == 0 {
		goto ag
	}
	Z = V
ah:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(h == 7) != 0 {
		goto ai
	}
aj:
	fa = m.G1
	if fa == 0 {
		goto ak
	}
	bE = Z
	aC = T
	aa = U
al:
	fb = m.G1
	if fb != 0 {
		goto am
	}
	ab = c + 40
an:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(h == 8) != 0 {
		goto ao
	}
ap:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 9) != 0 {
		goto aq
	}
ar:
	gn = m.G1
	if gn == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 48
	b0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gy = *(*int64)(unsafe.Add(a, uint32(g)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = b1
	w = ca
	D = b2
	ag = b3
	af = gy
	G = b4
	aM = b5
	aN = b6
	aO = b7
	H = b8
	I = b9
	goto n
a:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = t
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ag
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = s
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 48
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
	h = ch
	goto p
q:
	cj = m.G0
	E = cj - 208
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(E)+204)) = v
	aP = E + 40
	aQ = 0
	base.MemoryFill(m, aP, aQ, int32(160))
	c = E
	ah = aP
	z = aQ
	goto r
s:
	aS = 0
	cl = m.G1
	if cl == 2 {
		goto at
	}
	ai = aS
au:
	cs = m.G1
	ct = m.G1
	if ct == 2 {
		goto av
	}
	aT = aS
aw:
	if base.B2i32(cs == 0)|base.B2i32(aT == 0) != 0 {
		goto ax
	}
	aV = ai
ay:
	cC = m.G1
	if cC == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		l = v
		n = w
		o = D
		p = ah
		q = z
		r = H
		s = I
		t = 0
		goto a
	}
	J = aX
	goto t
at:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	ai = cr
	goto au
aA:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + aW
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ai
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + aW
	aX = 0
	goto e
av:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aT = cz
	goto aw
ax:
	aU = 1
	m.StepsLeft = b - 1
	cA = Fn2827(m, aU, 12)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aU {
		goto aA
	}
	aV = cA
	goto ay
az:
	aX = aV
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	goto v
w:
	aY = 0
	cQ = m.G1
	if cQ == 2 {
		goto aB
	}
	aj = aY
aC:
	cX = m.G1
	cY = m.G1
	if cY == 2 {
		goto aD
	}
	aZ = aY
aE:
	if base.B2i32(cX == 0)|base.B2i32(aZ == 0) != 0 {
		goto aF
	}
	K = aj
aG:
	c7 = m.G1
	if c7 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = 1
	di = m.G1
	if di == a3 {
		l = v
		n = w
		o = D
		p = J
		q = z
		r = H
		s = I
		t = a3
		goto a
	}
	x = a2
	goto x
aB:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aj = cW
	goto aC
aI:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	a1 = 4
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + a1
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = aj
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + a1
	a2 = 0
	goto f
aD:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aZ = c4
	goto aE
aF:
	a0 = 1
	m.StepsLeft = b - 1
	c5 = Fn2827(m, a0, 52)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == a0 {
		goto aI
	}
	K = c5
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = -1
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 1
	a2 = K
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = x
	dk = int32(*(*uint16)(unsafe.Add(a, _consts[52])))
	a4 = base.I32_extend16_s(dk<<8) >> 14
	j = a4 + 1
	k = a4
	goto z
A:
	switch j {
	case 0:
		y = z
		goto L
	case 1:
		ak = z
		goto I
	case 2:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	goto B
C:
	m.StepsLeft = b - 1
	Fn2365(m, 16882950, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		l = v
		n = w
		o = D
		p = x
		q = z
		r = j
		s = k
		t = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	a5 = z
	goto H
J:
	if ak != 0 {
		goto aJ
	}
	a6 = -1
aK:
	*(*uint8)(unsafe.Add(a, uint32(x+45))) = uint8(a6)
	goto K
aJ:
	a6 = 1
	goto aK
M:
	*(*int32)(unsafe.Add(a, uint32(x+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(x+16))) = D
	u = c + 40
	goto N
O:
	m.StepsLeft = b - 1
	dt = Fn3846(m, u, v, w, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		l = v
		n = w
		o = u
		p = x
		q = y
		r = j
		s = k
		t = 3
		goto a
	}
	A = dt
	goto P
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	al = base.B2i32(a7 == 0)
	B = a7
	goto R
S:
	if al == 0 {
		goto aL
	}
aM:
	dy = base.B2i32(A != 2)
	if A != 2 {
		bE = dy
		aC = B
		aa = A
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ag
	dz = *(*int32)(unsafe.Add(a, uint32(c)+92))
	N = dz
	F = c + 32
	goto T
aL:
	am = *(*int32)(unsafe.Add(a, uint32(B+180)))
	L = *(*int32)(unsafe.Add(a, uint32(B+176)))
	if am != L {
		goto aN
	}
	ba = L
aO:
	bb = *(*int32)(unsafe.Add(a, uint32(B+172)))
	m.StepsLeft = b - 1
	bU = Fn7943(m, bb, ba-bb)
	a = m.M
	b = m.StepsLeft
	bV = 1
	if uint64(bV) < uint64(bU) {
		goto aP
	}
	aL = bV
aQ:
	dx = base.B2i32(aL != af)
	if aL != af {
		bq = dx
		T = B
		U = A
		goto ab
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	a8 = Fn7673(m, am, 10, L-am)
	a = m.M
	b = m.StepsLeft
	if a8 != 0 {
		goto aR
	}
	a9 = L
aS:
	ba = a9
	goto aO
aR:
	a9 = a8 + 1
	goto aS
aP:
	aL = bU
	goto aQ
U:
	m.StepsLeft = b - 1
	dB = Fn7610(m, N, 2437, F)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		l = N
		n = F
		o = u
		p = A
		q = y
		r = j
		s = k
		t = 4
		goto a
	}
	bc = dB
	goto V
W:
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if an != 0 {
		goto aT
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 204
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 200
	O = c + 40
	P = an
	goto X
aT:
	m.StepsLeft = b - 1
	Fn3849(m, c+16, c+72, an)
	a = m.M
	b = m.StepsLeft
	gz = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(G))) = gA
	goto aU
Y:
	ao = 0
	dF = m.G1
	if dF == 2 {
		goto aV
	}
	d = O
	bd = ao
	be = ao
aW:
	dN = m.G1
	if dN == 2 {
		goto aX
	}
	aq = ao
aY:
	dU = m.G1
	if dU == 0 {
		goto aZ
	}
	Q = bd
	R = be
a0:
	d3 = m.G1
	if d3 == 0 {
		goto a1
	}
	S = R
a2:
	d5 = m.G1
	bi = 0
	if base.B2i32(d5 == bi)|base.B2i32(aq == bi) != 0 {
		goto a3
	}
a4:
	bj = S
a5:
	d7 = m.G1
	if d7 == 0 {
		goto a6
	}
	ar = Q
	as = bj
a7:
	d8 = m.G1
	if d8 == 0 {
		goto a8
	}
	at = d
a9:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(aq == 1) != 0 {
		goto ba
	}
b:
	el = m.G1
	if el == 1 {
		l = O
		n = F
		o = u
		p = P
		q = y
		r = j
		s = k
		t = 5
		goto a
	}
	goto Z
aV:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 12
	dJ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ap)))
	dL = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	d = dK
	bd = dM
	be = dL
	goto aW
g:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bp
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bm
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bn
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 12
	goto b
aX:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	aq = dT
	goto aY
aZ:
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(d+152))))
	if dV != 1 {
		goto h
	}
	dW = *(*int32)(unsafe.Add(a, uint32(d+116)))
	dX = *(*int32)(unsafe.Add(a, uint32(d+72)))
	m.StepsLeft = b - 1
	dY = Fn7691(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, dW)
	a = m.M
	b = m.StepsLeft
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if dZ != 1 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d+120)))
	m.StepsLeft = b - 1
	Fn2893(m, d0)
	a = m.M
	b = m.StepsLeft
h:
	bf = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bf != 0 {
		goto bb
	}
bc:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn7536(m, d1)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bg != 0 {
		goto bd
	}
be:
	d2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn7651(m, d2)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = bh
	R = base.B2i32(bh == 0)
	goto a0
bb:
	m.StepsLeft = b - 1
	Fn7720(m, bf)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn7930(m, bg)
	a = m.M
	b = m.StepsLeft
	goto be
a1:
	if R != 0 {
		bj = R
		goto a5
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	S = d4
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5932(m, S, Q)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bm = d
		bn = Q
		bo = S
		bp = 0
		goto g
	}
	goto a4
a6:
	bk = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ar = bk
	as = base.B2i32(bk == 0)
	goto a7
a8:
	if as != 0 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	at = d9
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5932(m, at, ar)
	a = m.M
	b = m.StepsLeft
	bl = 1
	eb = m.G1
	if eb == bl {
		bm = at
		bn = ar
		bo = as
		bp = bl
		goto g
	}
	goto b
aa:
	m.G0 = c + 208
	m.StepsLeft = b
	return base.B2i32(P != 0)
ac:
	V = bq
	goto ad
ae:
	av = 0
	ep = m.G1
	if ep == 2 {
		goto bf
	}
	e = V
	br = av
	bs = av
bg:
	ex = m.G1
	if ex == 2 {
		goto bh
	}
	ax = av
bi:
	eE = m.G1
	if eE == 0 {
		goto bj
	}
	W = br
	X = bs
bk:
	eN = m.G1
	if eN == 0 {
		goto bl
	}
	Y = X
bm:
	eP = m.G1
	bw = 0
	if base.B2i32(eP == bw)|base.B2i32(ax == bw) != 0 {
		goto bn
	}
bo:
	bx = Y
bp:
	eR = m.G1
	if eR == 0 {
		goto bq
	}
	ay = W
	az = bx
br:
	eS = m.G1
	if eS == 0 {
		goto bs
	}
	aA = e
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(ax == 1) != 0 {
		goto bu
	}
c:
	e5 = m.G1
	if e5 == 1 {
		l = V
		n = T
		o = u
		p = U
		q = y
		r = j
		s = k
		t = 6
		goto a
	}
	goto af
bf:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aw)))
	ev = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	e = eu
	br = ew
	bs = ev
	goto bg
i:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = bD
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bA
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bB
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	goto c
bh:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ax = eD
	goto bi
bj:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(e+152))))
	if eF != 1 {
		goto j
	}
	eG = *(*int32)(unsafe.Add(a, uint32(e+116)))
	eH = *(*int32)(unsafe.Add(a, uint32(e+72)))
	m.StepsLeft = b - 1
	eI = Fn7691(m, eH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, eG)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+128))))
	if eJ != 1 {
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e+120)))
	m.StepsLeft = b - 1
	Fn2893(m, eK)
	a = m.M
	b = m.StepsLeft
j:
	bt = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bt != 0 {
		goto bv
	}
bw:
	eL = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = b - 1
	Fn7536(m, eL)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bu != 0 {
		goto bx
	}
by:
	eM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn7651(m, eM)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(e+28)))
	W = bv
	X = base.B2i32(bv == 0)
	goto bk
bv:
	m.StepsLeft = b - 1
	Fn7720(m, bt)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn7930(m, bu)
	a = m.M
	b = m.StepsLeft
	goto by
bl:
	if X != 0 {
		bx = X
		goto bp
	}
	eO = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Y = eO
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5932(m, Y, W)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		bA = e
		bB = W
		bC = Y
		bD = 0
		goto i
	}
	goto bo
bq:
	by = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ay = by
	az = base.B2i32(by == 0)
	goto br
bs:
	if az != 0 {
		goto c
	}
	eT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aA = eT
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn5932(m, aA, ay)
	a = m.M
	b = m.StepsLeft
	bz = 1
	eV = m.G1
	if eV == bz {
		bA = aA
		bB = ay
		bC = az
		bD = bz
		goto i
	}
	goto c
ag:
	e7 = *(*int32)(unsafe.Add(a, _consts[53]))
	Z = e7
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16880778, 0)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		l = Z
		n = T
		o = u
		p = U
		q = y
		r = j
		s = k
		t = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ab = bE
	goto an
ao:
	aD = 0
	fd = m.G1
	if fd == 2 {
		goto bz
	}
	f = ab
	bF = aD
	bG = aD
bA:
	fl = m.G1
	if fl == 2 {
		goto bB
	}
	aF = aD
bC:
	fs = m.G1
	if fs == 0 {
		goto bD
	}
	ac = bF
	ad = bG
bE:
	fB = m.G1
	if fB == 0 {
		goto bF
	}
	ae = ad
bG:
	fD = m.G1
	bK = 0
	if base.B2i32(fD == bK)|base.B2i32(aF == bK) != 0 {
		goto bH
	}
bI:
	bL = ae
bJ:
	fF = m.G1
	if fF == 0 {
		goto bK
	}
	aG = ac
	aH = bL
bL:
	fG = m.G1
	if fG == 0 {
		goto bM
	}
	aI = f
bN:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(aF == 1) != 0 {
		goto bO
	}
d:
	fT = m.G1
	if fT == 1 {
		l = ab
		n = aC
		o = u
		p = aa
		q = y
		r = j
		s = k
		t = 8
		goto a
	}
	goto ap
bz:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 12
	fh = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(aE)))
	fj = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	f = fi
	bF = fk
	bG = fj
	goto bA
k:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bR
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bO
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bP
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 12
	goto d
bB:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	aF = fr
	goto bC
bD:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(f+152))))
	if ft != 1 {
		goto l
	}
	fu = *(*int32)(unsafe.Add(a, uint32(f+116)))
	fv = *(*int32)(unsafe.Add(a, uint32(f+72)))
	m.StepsLeft = b - 1
	fw = Fn7691(m, fv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, fu)
	a = m.M
	b = m.StepsLeft
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if fx != 1 {
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn2893(m, fy)
	a = m.M
	b = m.StepsLeft
l:
	bH = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bH != 0 {
		goto bP
	}
bQ:
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	Fn7536(m, fz)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bI != 0 {
		goto bR
	}
bS:
	fA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn7651(m, fA)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ac = bJ
	ad = base.B2i32(bJ == 0)
	goto bE
bP:
	m.StepsLeft = b - 1
	Fn7720(m, bH)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn7930(m, bI)
	a = m.M
	b = m.StepsLeft
	goto bS
bF:
	if ad != 0 {
		bL = ad
		goto bJ
	}
	fC = *(*int32)(unsafe.Add(a, uint32(f+24)))
	ae = fC
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn5932(m, ae, ac)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		bO = f
		bP = ac
		bQ = ae
		bR = 0
		goto k
	}
	goto bI
bK:
	bM = *(*int32)(unsafe.Add(a, uint32(f+20)))
	aG = bM
	aH = base.B2i32(bM == 0)
	goto bL
bM:
	if aH != 0 {
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aI = fH
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn5932(m, aI, aG)
	a = m.M
	b = m.StepsLeft
	bN = 1
	fJ = m.G1
	if fJ == bN {
		bO = aI
		bP = aG
		bQ = aH
		bR = bN
		goto k
	}
	goto d
aq:
	fV = m.G1
	if fV == 2 {
		goto bT
	}
	aK = aa
bU:
	f2 = m.G1
	f3 = m.G1
	if f3 == 2 {
		goto bV
	}
	bS = 0
bW:
	if base.B2i32(f2 == 0)|base.B2i32(bS == 0) != 0 {
		goto bX
	}
bY:
	gb = m.G1
	if gb == 0 {
		goto bZ
	}
b0:
	gm = m.G1
	if gm == 1 {
		l = ab
		n = aC
		o = u
		p = aa
		q = y
		r = j
		s = k
		t = 9
		goto a
	}
	goto ar
bT:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	aK = f1
	goto bU
b1:
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = 0
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	bT = 4
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + bT
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = aK
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + bT
	goto b0
bV:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bS = f9
	goto bW
bX:
	m.StepsLeft = b - 1
	Fn2486(m, aK, 6, 10)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		goto b1
	}
	goto bY
bZ:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4196(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var af, ag, ah, ai, aj, u, ak, al, v, w, am, an, ao, ap, aq, ar int32
	var as, i, at, K, au, av, j, aw, ax, k, ay, L, az, aA, x, aB int32
	var l, aC, n, aD, aE, aF, aG, aH, o, aI, aJ, aK, N, O, P, aL int32
	var aM, aN, aO, aP, aQ, aR, y, aS, aT, z, Q, aU, p, q, A, aV int32
	var R, aW, aX, g, aY, B, aZ, a0, a1, S, a2, a3, T, U, V, a4 int32
	var a5, a6, a7, a8, a9, r, ba, bb, bc, W, bd, X, be, C, D, bf int32
	var bg, bh, bi, bj, bk, E, bl, bm, bn int32
	var bo, F, bp, b, Y, f, Z, e, aa, ab, ac, d, G, s, ad, ae float64
	var h, H, bq, I, J float64
	var t int64
	af = m.G1
	if af == 2 {
		goto f
	}
	v = l0
	w = l1
	F = float64(0)
g:
	am = m.G1
	if am == 2 {
		goto h
	}
	i = 0
i:
	at = m.G1
	K = 0
	if base.B2i32(at == K)|base.B2i32(i == K) != 0 {
		goto j
	}
	b = F
k:
	av = m.G1
	if av != 0 {
		goto l
	}
	j = base.B2i32(base.F64_gt(base.F64_abs(b), float64(1)) == 0)
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	k = j
o:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
q:
	aA = m.G1
	if aA == 0 {
		goto r
	}
	x = k
s:
	aB = m.G1
	if aB == 0 {
		goto t
	}
	H = b
u:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 2) != 0 {
		goto v
	}
	X = x
w:
	be = m.G1
	if be == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*float64)(unsafe.Add(a, uint32(u)+8))
	al = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = ak
	w = al
	F = bo
	goto g
c:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = D
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(E))) = C
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(E)+8)) = J
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 16
	m.StepsLeft = c
	return 0
h:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	i = as
	goto i
j:
	m.StepsLeft = c - 1
	bp = Fn4470(m, w)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		C = v
		J = F
		D = 0
		goto c
	}
	b = bp
	goto k
l:
	j = v
	goto m
n:
	if j != 0 {
		x = j
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, _consts[54]))
	k = ax
	goto o
p:
	m.StepsLeft = c - 1
	Fn2345(m, k, 16800858, 0)
	a = m.M
	c = m.StepsLeft
	L = 1
	az = m.G1
	if az == L {
		C = k
		J = b
		D = L
		goto c
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	t = base.I64_reinterpret_f64(b)
	l = base.I32_wrap_i64(int64(uint64(t)>>32)) & 2147483647
	if 1072693248 <= uint32(l) {
		goto y
	}
	if uint32(l) <= 1071644671 {
		goto z
	}
	if t < 0 {
		goto A
	}
	ac = float64(1)
	d = base.F64_mul(base.F64_sub(ac, b), float64(0.5))
	G = base.F64_sqrt(d)
	s = base.F64_reinterpret_i64(base.I64_reinterpret_f64(G) & -4294967296)
	ad = base.F64_add(base.F64_add(base.F64_mul(base.F64_div(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), ac)), G), base.F64_div(base.F64_sub(d, base.F64_mul(s, s)), base.F64_add(G, s))), s)
	ae = base.F64_add(ad, ad)
B:
	h = ae
a:
	H = h
	goto u
y:
	if 0 <= t {
		goto C
	}
	Y = float64(3.141592653589793)
D:
	if base.I32_wrap_i64(t)|(l-1072693248) == 0 {
		h = Y
		goto a
	}
	h = base.F64_div(float64(0), base.F64_sub(b, b))
	goto a
C:
	Y = float64(0)
	goto D
z:
	if uint32(l) < 1012924417 {
		ae = float64(1.5707963267948966)
		goto B
	}
	f = base.F64_mul(b, b)
	h = base.F64_add(base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_mul(b, base.F64_div(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1))))), b), float64(1.5707963267948966))
	goto a
A:
	Z = float64(1)
	e = base.F64_mul(base.F64_add(b, Z), float64(0.5))
	aa = base.F64_sqrt(e)
	ab = base.F64_sub(float64(1.5707963267948966), base.F64_add(aa, base.F64_add(base.F64_mul(aa, base.F64_div(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), Z))), float64(-6.123233995736766e-17))))
	h = base.F64_add(ab, ab)
	goto a
v:
	n = 0
	aD = m.G1
	if aD == 2 {
		goto E
	}
	I = H
	N = n
	O = n
	P = n
F:
	aL = m.G1
	if aL == 2 {
		goto G
	}
	y = n
H:
	aS = m.G1
	if aS == 0 {
		goto I
	}
	p = N
	q = O
	A = P
J:
	aV = m.G1
	R = 0
	if base.B2i32(aV == R)|base.B2i32(y == R) != 0 {
		goto K
	}
	g = p
L:
	aY = m.G1
	if aY == 0 {
		goto M
	}
	B = q
N:
	aZ = m.G1
	if aZ == 0 {
		goto O
	}
P:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(y == 1) != 0 {
		goto Q
	}
b:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bd = m.G1
	if bd == 1 {
		C = x
		J = H
		D = 2
		goto c
	}
	X = W
	goto w
E:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aH)))
	bq = *(*float64)(unsafe.Add(a, uint32(o)))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	I = bq
	N = aK
	O = aI
	P = aJ
	goto F
e:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = V
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*float64)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = A
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	W = 0
	goto d
G:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	y = aR
	goto H
I:
	aT = m.G0
	z = aT - 16
	m.G0 = z
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Q
	aU = *(*int32)(unsafe.Add(a, _consts[10]))
	p = Q
	q = aU
	A = z
	goto J
K:
	m.StepsLeft = c - 1
	aW = Fn2814(m, p, q, 4, 20)
	a = m.M
	c = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		T = p
		U = q
		V = 0
		goto e
	}
	g = aW
	goto L
M:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = I
	B = base.B2i32(g == 0)
	goto N
O:
	if B != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if a0&8 != 0 {
		goto b
	}
	goto P
Q:
	m.StepsLeft = c - 1
	Fn6784(m, g)
	a = m.M
	c = m.StepsLeft
	S = 1
	a2 = m.G1
	if a2 == S {
		T = g
		U = B
		V = S
		goto e
	}
	goto b
R:
	m.G0 = A + 16
	W = g
	goto d
x:
	m.StepsLeft = c
	return X
}
func Fn4358(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var O, ax, ay, az, aA, aB, P, aC, aD, y, Q, aE, aF, aG, aH, aI int32
	var aJ, aK, R, aL, aM, S, g, aN, h, T, i, aO, aP, U, f, z int32
	var aQ, aR, d, e, b, V, aS, W, A, X, Y, Z, aT, aa, aU, ab int32
	var ac, ad, aV, ae, aW, j, af, B, C, aX, n, aY, ag, D, aZ, k int32
	var ah, E, a0, F, ai, aj, a1, a2, ak, al, G, o, H, a3, a4, p int32
	var q, r, s, a5, am, I, a6, a7, a8, a9, ba, t, bb, bc, bd, be int32
	var u, J, an, ao, bf, bg, bh, bi, bj, bk, bl, ap, bm, bn, bo, K int32
	var L, bp, aq, bq, br, ar, bs, bt, bu, bv, bw, bx, by, v, bz, bA int32
	var bB, as, bC, at, bD, bE, bF, bG, bH, bI, bJ, au, bK, bL, bM int32
	var l float64
	var av, w, aw, N, x int64
	O = 0
	ax = m.G1
	if ax == 2 {
		goto h
	}
	y = l0
	Q = O
i:
	aE = m.G1
	if aE == 2 {
		goto j
	}
	R = O
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	r = y
	s = Q
m:
	a5 = m.G1
	am = 0
	if base.B2i32(a5 == am)|base.B2i32(R == am) != 0 {
		goto n
	}
	at = r
o:
	bD = m.G1
	if bD == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 8
	aB = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	aD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	y = aC
	Q = aD
	goto i
q:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(au))) = r
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = s
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 8
	m.StepsLeft = c
	return 0
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	R = aK
	goto k
l:
	aM = m.G0
	S = 32
	g = aM - S
	m.G0 = g
	l = *(*float64)(unsafe.Add(a, uint32(y+12)))
	aN = m.G0
	h = aN - S
	m.G0 = h
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto r
	}
	if base.F64_ne(l, l) != 0 {
		goto s
	}
	U = 0
	m.StepsLeft = c - 1
	f = Fn6774(m, l, U, U, h+20, h+24, h+28)
	a = m.M
	c = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(h)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if aQ != 0 {
		goto t
	}
	d = g
u:
	e = z - f
	b = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if b <= 0 {
		goto c
	}
	if e <= b {
		goto c
	}
	if b != 0 {
		goto v
	}
w:
	V = b + d
	aS = 46
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(aS)
	W = V + 1
	A = e - b
	if A != 0 {
		goto x
	}
y:
	p = W + A
a:
	m.StepsLeft = c - 1
	Fn8210(m, f)
	a = m.M
	c = m.StepsLeft
	q = p - g
b:
	m.G0 = h + 32
	r = q
	s = g
	goto m
r:
	T = base.F64_gt(l, float64(0))
	if T != 0 {
		goto z
	}
	i = 9
A:
	if i == 0 {
		q = i
		goto b
	}
	base.MemoryCopy(m, g, T+16777903, i)
	q = i
	goto b
z:
	i = 8
	goto A
s:
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(aO)
	aP = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(aP)
	q = 3
	goto b
t:
	aR = 45
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(aR)
	d = g + 1
	goto u
c:
	X = b - 1
	if uint32(X) <= 14 {
		goto B
	}
	aa = 3
	if uint32(b+aa) <= uint32(aa) {
		goto C
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ae = 1
	aW = 46
	*(*uint8)(unsafe.Add(a, uint32(d+ae))) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aV)
	if 0 < b {
		goto D
	}
	j = ae - b
E:
	af = 2
	B = d + af
	if af <= e {
		goto F
	}
	aX = 48
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(aX)
	n = d + 3
G:
	aY = 101
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aY)
	if 0 < b {
		goto H
	}
	ag = 45
I:
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ag)
	D = n + 2
	if 100 <= uint32(j) {
		goto J
	}
	H = D
K:
	a3 = base.I32_rem_u_s(j, int32(100))
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(a3<<1)+uint32(_consts[57]))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(a4)
	p = H + 2
	goto a
v:
	base.MemoryCopy(m, d, f, b)
	goto w
x:
	base.MemoryCopy(m, W, b+f, A)
	goto y
B:
	if f == z {
		goto d
	}
	if e == 0 {
		goto d
	}
	base.MemoryCopy(m, d, f, e)
d:
	Y = b - e
	if Y != 0 {
		goto L
	}
M:
	Z = b + d
	aT = 12334
	*(*uint16)(unsafe.Add(a, uint32(Z))) = uint16(aT)
	p = Z + 2
	goto a
L:
	base.MemoryFill(m, d+e, int32(48), Y)
	goto M
C:
	aU = 11824
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aU)
	ab = d + 2
	ac = 0 - b
	if ac != 0 {
		goto N
	}
O:
	ad = ab - b
	if f == z {
		goto e
	}
	if e == 0 {
		goto e
	}
	base.MemoryCopy(m, ad, f, e)
e:
	p = ad + e
	goto a
N:
	base.MemoryFill(m, ab, int32(48), ac)
	goto O
D:
	j = X
	goto E
F:
	C = e - 1
	if C != 0 {
		goto P
	}
Q:
	n = C + B
	goto G
P:
	base.MemoryCopy(m, B, f+1, C)
	goto Q
H:
	ag = 43
	goto I
J:
	aZ = base.I32_div_u_s(j, int32(100))
	av = base.I64_extend_i32_u(aZ)
	k = h + 20
	if uint32(j) < 10000 {
		goto R
	}
	ah = k
	w = av
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	E = ah - 2
	aw = 100
	N = base.I64_div_u_s(w, aw)
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(w-N*aw)<<1)+uint32(_consts[57]))))
	*(*uint16)(unsafe.Add(a, uint32(E))) = uint16(a0)
	if 9999 < uint64(w) {
		ah = E
		w = N
		goto S
	}
	F = E
	x = N
T:
	if 10 <= uint64(x) {
		goto U
	}
	ak = base.I32_wrap_i64(x) | 48
	al = -1
V:
	G = F + al
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ak)
	o = k - G
	if k == G {
		goto f
	}
	if o == 0 {
		goto f
	}
	base.MemoryCopy(m, D, k-o, o)
f:
	H = o + D
	goto K
R:
	F = k
	x = av
	goto T
U:
	ai = 1
	aj = base.I32_wrap_i64(x) << (uint(ai) % 32)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[58]))))
	*(*uint8)(unsafe.Add(a, uint32(F-ai))) = uint8(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[57]))))
	ak = a2
	al = -2
	goto V
n:
	I = 0
	a6 = m.G1
	if a6 == 2 {
		goto W
	}
	u = s
	J = r
	an = I
	ao = I
X:
	bf = m.G1
	if bf == 2 {
		goto Y
	}
	ap = I
Z:
	bm = m.G1
	if bm == 0 {
		goto aa
	}
	K = an
	L = ao
ab:
	bp = m.G1
	aq = 0
	if base.B2i32(bp == aq)|base.B2i32(ap == aq) != 0 {
		goto ac
	}
	ar = u
ad:
	bs = m.G1
	if bs == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bC = m.G1
	if bC == 1 {
		goto q
	}
	at = as
	goto o
W:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+8))
	be = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bb
	J = bc
	an = be
	ao = bd
	goto X
af:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 16
	as = 0
	goto g
Y:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ap = bl
	goto Z
aa:
	bn = *(*int32)(unsafe.Add(a, _consts[59]))
	bo = *(*int32)(unsafe.Add(a, _consts[4]))
	K = bo
	L = bn
	goto ab
ac:
	m.StepsLeft = c - 1
	bq = Fn5881(m, K, u, J, L)
	a = m.M
	c = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto af
	}
	ar = bq
	goto ad
ae:
	as = ar
	goto g
p:
	m.G0 = s + 32
	m.StepsLeft = c
	return at
}
func Fn4560(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var b, K, h, aj, L, ak, N, O, P, ba, bb, bc, bd, be, bf, bg int32
	var n, bh, bi, al, bj, B, d, bk, am, an, ao, bl, ap, bm, Q, aq int32
	var C, R, S, T, U, bn, ar, bo, as, at, D, au, E, bp, bq, br int32
	var bs, f, V, e, bt, bu, F, bv, av, G, aw, W, ax, bw, H, y int32
	var I, bx, X, ay, by, Y, i, o, bz, Z, bA, bB, j, bC, J, bD int32
	var az, bE, bF, p, bG, aA, aB, aa, bH, bI, bJ, bK, aC, ab, aD, aE int32
	var aF, bL, aG, aH, aI, aJ, aK, aL, aM, bM, z, A, aN, ac, ad, bN int32
	var aO, aP, bO, aQ, ae, af, ag, bP, bQ, bR, aR, aS, aT, ah, aU, aV int32
	var bS, ai, bT, bU, bV, q, r, s, t, u, v, w, x, bW, bX, bY int32
	var bZ, b0, b1, k, b2, b3, b4 int32
	l = 0
	aW = m.G1
	if aW == 2 {
		goto c
	}
	b = l0
	K = l1
	h = l2
	aj = l
	L = l
	ak = l
	N = l
	O = l
	P = l
d:
	ba = m.G1
	if ba == 2 {
		goto e
	}
	n = l
f:
	bh = m.G1
	if bh == 0 {
		goto g
	}
	B = aj
	d = ak
h:
	bk = m.G1
	if bk == 0 {
		goto i
	}
	C = B
	R = L
	S = N
	T = O
	U = P
j:
	bn = m.G1
	ar = 0
	if base.B2i32(bn == ar)|base.B2i32(n == ar) != 0 {
		goto k
	}
l:
	as = C
	at = R
	D = S
	au = T
	E = U
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	f = as
	V = at
	e = au
o:
	bt = m.G1
	if bt == 0 {
		goto p
	}
	F = V
q:
	bv = m.G1
	if bv == 0 {
		goto r
	}
	H = F
	y = D
	I = E
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	Y = f
	i = H
	o = I
u:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
	j = Y
w:
	bC = m.G1
	if bC != 0 {
		goto x
	}
	J = i + 1
y:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	p = J
A:
	bG = m.G1
	if bG == 0 {
		goto B
	}
	aa = i
C:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(n == 3) != 0 {
		goto D
	}
E:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	aC = j
G:
	ab = aC
	aD = aa
	aE = p
	aF = o
H:
	bL = m.G1
	if bL == 0 {
		goto I
	}
	aH = b
J:
	aI = aH
	aJ = ab
	aK = aD
	aL = aE
	aM = aF
K:
	bM = m.G1
	if bM == 0 {
		goto L
	}
	z = aI
	A = aJ
	aN = aK
	ac = aL
	ad = aM
M:
	bN = m.G1
	if bN == 0 {
		goto N
	}
	ae = z
	af = h
	ag = aN
O:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	bR = m.G1
	if bR == 0 {
		goto R
	}
	aR = ae
	aS = af
	aT = A
	ah = ag
	aU = ac
	aV = ad
S:
	bS = m.G1
	if bS == 0 {
		goto T
	}
	ai = aR
U:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 5) != 0 {
		goto V
	}
W:
	bV = m.G1
	if bV == 0 {
		goto X
	}
	m.StepsLeft = c
	return
c:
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
	b = a1
	K = a9
	h = a2
	aj = a3
	L = a4
	ak = a5
	N = a6
	O = a7
	P = a8
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = x
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
	m.StepsLeft = c
	return
e:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	n = bg
	goto f
g:
	bi = m.G0
	al = bi + -64
	m.G0 = al
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b+241))))
	B = base.B2i32(bj&1 == 0)
	d = al
	goto h
i:
	if B != 0 {
		as = B
		at = L
		D = N
		au = O
		E = P
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+36)))
	an = 48
	ao = *(*int32)(unsafe.Add(a, uint32(b+an)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+144)))
	ap = d + an
	bm = *(*int32)(unsafe.Add(a, uint32(b+44)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+40)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm - Q
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	aq = Q - ao
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao - am
	C = d + 32
	R = aq
	S = Q
	T = am
	U = ap
	goto j
k:
	m.StepsLeft = c - 1
	Fn4557(m, b, 16974441, C)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		q = b
		r = h
		s = C
		t = R
		u = S
		v = T
		w = U
		x = 0
		goto a
	}
	goto l
n:
	bq = *(*int32)(unsafe.Add(a, uint32(b+48)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	bs = *(*int32)(unsafe.Add(a, uint32(b+40)))
	f = bs
	V = base.B2i32(br&32 == 0)
	e = bq
	goto o
p:
	if V == 0 {
		goto Y
	}
Z:
	F = base.B2i32(uint32(f) <= uint32(e))
	goto q
Y:
	bu = base.B2i32(uint32(f) < uint32(e))
	if uint32(f) < uint32(e) {
		z = b
		A = f
		aN = bu
		ac = D
		ad = E
		goto M
	}
	goto Z
r:
	if F != 0 {
		aI = b
		aJ = f
		aK = F
		aL = D
		aM = E
		goto K
	}
	av = 4
	G = *(*int32)(unsafe.Add(a, uint32(b+av)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+144)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	W = *(*int32)(unsafe.Add(a, uint32(b+36)))
	*(*int32)(unsafe.Add(a, uint32(G+12))) = f - W
	*(*int32)(unsafe.Add(a, uint32(G+8))) = aw
	ax = e - W
	*(*int32)(unsafe.Add(a, uint32(G+av))) = ax
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(b+256))))
	H = base.B2i32(bw&32 == 0)
	y = ax
	I = W
	goto s
t:
	if H != 0 {
		ab = f
		aD = H
		aE = y
		aF = I
		goto H
	}
	X = f - e
	if X < 0 {
		aR = b
		aS = h
		aT = f
		ah = X
		aU = y
		aV = I
		goto S
	}
	ay = b + 156
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	Y = ay
	i = X
	o = by
	goto u
v:
	Z = 1
	m.StepsLeft = c - 1
	bA = Fn2827(m, Z, 16)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == Z {
		q = b
		r = h
		s = Y
		t = i
		u = y
		v = e
		w = o
		x = Z
		goto a
	}
	j = bA
	goto w
x:
	J = y
	goto y
z:
	az = 1
	m.StepsLeft = c - 1
	bE = Fn2827(m, J, az)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == az {
		q = b
		r = h
		s = j
		t = i
		u = J
		v = e
		w = o
		x = 2
		goto a
	}
	p = bE
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = p
	if e == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryCopy(m, p, e, i)
b:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	aB = i + p
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(aA)
	aa = aB
	goto C
D:
	m.StepsLeft = c - 1
	Fn4722(m, b, j, K, h)
	a = m.M
	c = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		q = b
		r = h
		s = j
		t = aa
		u = p
		v = e
		w = o
		x = 3
		goto a
	}
	goto E
F:
	bK = *(*int32)(unsafe.Add(a, uint32(b+40)))
	aC = bK
	goto G
I:
	aG = b + 48
	*(*int32)(unsafe.Add(a, uint32(aG))) = ab
	aH = aG
	goto J
L:
	m.G0 = d - -64
	m.StepsLeft = c
	return
N:
	aO = *(*int32)(unsafe.Add(a, uint32(z+36)))
	aP = *(*int32)(unsafe.Add(a, uint32(z+44)))
	bO = *(*int32)(unsafe.Add(a, uint32(z+144)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A - e
	*(*int32)(unsafe.Add(a, uint32(d))) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP - A
	aQ = e - aO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aQ
	ae = aQ
	af = aP
	ag = aO
	goto O
P:
	m.StepsLeft = c - 1
	Fn2365(m, 16872091, d)
	a = m.M
	c = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		q = ae
		r = af
		s = A
		t = ag
		u = ac
		v = e
		w = ad
		x = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = d + 16
	goto U
V:
	m.StepsLeft = c - 1
	Fn2365(m, 16875160, ai)
	a = m.M
	c = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		q = ai
		r = aS
		s = aT
		t = ah
		u = aU
		v = e
		w = aV
		x = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aW, aX, aY, aZ, a0, d, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, w, c, ah, ai, aj, ak, al, am, an, ao, ap, aq, bd int32
	var be, bf, bg, bh, bi, bj, L, bk, bl, ar, as, N, n, x, bm, bn int32
	var at, au, av, aw, ax, ay, az, y, j, aA, q, o, k, z, bo, bp int32
	var bq, A, e, br, O, B, bs, aB, P, aC, l, Q, aD, aE, bt, aF int32
	var R, C, bu, D, h, E, aG, bv, aH, bw, F, r, bx, S, G, by int32
	var aI, bz, bA, T, bB, bC, aJ, H, bD, bE, s, t, U, bF, bG, aK int32
	var bH, bI, V, W, X, Y, Z, bJ, I, u, p, aa, ab, v, ac, ad int32
	var aL, ae, aM, af, aN, aO, J, bK, K, aP, bL, aQ, ag, aR, i, bM int32
	var aS, aT, aU, aV, bN, bO, bP, bQ, bR, bS, f, bT, bU, bV int32
	g = 0
	aW = m.G1
	if aW == 2 {
		goto k
	}
	w = l0
	c = l1
	ah = g
	ai = g
	aj = g
	ak = g
	al = g
	am = g
	an = g
	ao = g
	ap = g
	aq = g
l:
	bd = m.G1
	if bd == 2 {
		goto m
	}
	L = g
n:
	bk = m.G1
	if bk == 0 {
		goto o
	}
	N = aj
	n = ao
	x = ap
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	av = N
	aw = al
	ax = am
	ay = an
r:
	az = ah
	y = ai
	j = av
	aA = ak
	q = aw
	o = ax
	k = ay
	z = aq
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo == 0 {
		goto t
	}
	A = az
	e = aA
u:
	br = m.G1
	if br == 0 {
		goto v
	}
	S = A
	G = y
w:
	by = m.G1
	aI = 0
	if base.B2i32(by == aI)|base.B2i32(L == aI) != 0 {
		goto x
	}
	T = e
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	s = S
	t = G
	U = T
d:
	bF = m.G1
	if bF == 0 {
		goto A
	}
B:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(L == 1) != 0 {
		goto C
	}
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	V = s
	W = t
	X = j
	Y = o
	Z = z
e:
	bJ = m.G1
	if bJ == 0 {
		goto F
	}
	i = c
a:
	bM = m.G1
	if bM == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 48
	a0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = a1
	c = bc
	ah = a2
	ai = a3
	aj = a4
	ak = a5
	al = a6
	am = a9
	an = a7
	ao = a8
	ap = ba
	aq = bb
	goto l
f:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aV
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = z
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 48
	m.StepsLeft = b
	return 0
m:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	L = bj
	goto n
o:
	bl = m.G0
	ar = bl - 16
	m.G0 = ar
	as = *(*int32)(unsafe.Add(a, uint32(w+116)))
	N = base.B2i32(as <= 0)
	n = ar
	x = as
	goto p
q:
	if N != 0 {
		i = c
		goto a
	}
	if c == 0 {
		goto H
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&32512 == 11008 {
		goto I
	}
	au = c
J:
	av = c
	aw = au
	ax = 0
	ay = c
	goto r
H:
	i = 0
	goto a
I:
	at = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if at == 0 {
		i = c
		goto a
	}
	au = at
	goto J
t:
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bq = *(*int32)(unsafe.Add(a, uint32(q+24)))
	A = base.B2i32(bp&128 == 0)
	e = bq
	goto u
v:
	if A != 0 {
		F = A
		r = y
		goto b
	}
	O = e + 8
	B = *(*int32)(unsafe.Add(a, uint32(O)))
	bs = base.B2i32(B <= 0)
	if B <= 0 {
		F = bs
		r = y
		goto b
	}
	aB = e + 12
	P = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = 0
	l = aC
	Q = aC
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l+P))))
	if aD != 9 {
		goto L
	}
	aE = 8
	bt = base.I32_div_s(Q, aE)
	aF = bt<<3 + aE
	if x < aF {
		goto g
	}
	R = aF
M:
	C = l + 1
	if B <= C {
		D = C
		goto h
	}
	if R < x {
		l = C
		Q = R
		goto K
	}
	D = C
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	h = B - D
	if h != 0 {
		goto N
	}
O:
	E = *(*int32)(unsafe.Add(a, uint32(O)))
	if h < 0 {
		s = E
		t = h
		U = e
		goto d
	}
	if E < h {
		s = E
		t = h
		U = e
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG == 0 {
		goto c
	}
	if E <= h {
		goto c
	}
	if aG == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(O))) = h
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	aH = h + bv
	bw = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(bw)
	F = aH
	r = h
b:
	if o == 0 {
		goto P
	}
	S = F
	G = r
	goto w
g:
	bu = base.B2i32(l == 0)
	if l == 0 {
		F = l
		r = bu
		goto b
	}
	D = l
	goto h
L:
	if aD != 32 {
		goto g
	}
	R = Q + 1
	goto M
N:
	base.MemoryCopy(m, P, D+P, h)
	goto O
P:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	V = 0
	W = r
	X = j
	Y = e
	Z = bx
	goto e
x:
	m.StepsLeft = b - 1
	bz = Fn4703(m, w, o, e)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		aS = S
		aT = G
		aU = e
		aV = 0
		goto f
	}
	T = bz
	goto y
z:
	if T == 0 {
		goto Q
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aJ = 32
	H = *(*int32)(unsafe.Add(a, uint32(j+aJ)))
	*(*int32)(unsafe.Add(a, uint32(k+aJ))) = H
	if H == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H+28))) = bC
	V = 1
	W = G
	X = H
	Y = o
	Z = z
	goto e
Q:
	i = 0
	goto a
R:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if bD&32512 != 16384 {
		i = c
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bE&-32513 | 16128
	i = c
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	goto B
C:
	m.StepsLeft = b - 1
	Fn2365(m, 16874817, n)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bH = m.G1
	if bH == aK {
		aS = s
		aT = t
		aU = U
		aV = aK
		goto f
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	u = V
	aa = X
	v = q
	ad = Y
	ae = k
	af = Z
	I = u
	p = aa
	ab = v
	ac = ad
	aL = ae
	aM = af
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 0 {
		goto S
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	bK = base.B2i32(J&32512 != 11008)
	if J&32512 != 11008 {
		aQ = bK
		ag = ab
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(p+24)))
	if K == 0 {
		aR = ac
		goto T
	}
	aP = *(*int32)(unsafe.Add(a, uint32(K)))
	bL = base.B2i32(uint32(int32(uint32(aP)>>8)&127-63) <= 1)
	if uint32(int32(uint32(aP)>>8)&127-63) <= 1 {
		aQ = bL
		ag = K
		goto j
	}
	aR = 0
T:
	u = 0
	v = K
	ad = aR
	af = J
	I = u
	ab = v
	ac = ad
	aM = af
	goto i
U:
	u = 1
	aa = aO
	v = 0
	ae = p
	I = u
	p = aa
	ab = v
	aL = ae
	goto i
S:
	aN = int32(uint32(aM)>>8) & 127
	if base.B2i32(aN != 64)&base.B2i32(aN != 43) != 0 {
		i = c
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p+32)))
	if aO != 0 {
		goto U
	}
	i = c
	goto a
j:
	if ag != 0 {
		az = I
		y = W
		j = p
		aA = aQ
		q = ag
		o = ac
		k = aL
		z = J
		goto s
	}
	i = c
	goto a
G:
	m.G0 = n + 16
	m.StepsLeft = b
	return i
}
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bG, bH, bI, bJ, bK, v, bL, bM, bN, bO, bP, bQ, bR, bS, c int32
	var ao, k, a3, ap, a4, i, aq, bT, bU, bV, bW, bX, bY, bZ, j, b0 int32
	var a5, S, T, ar, e, b1, a6, b2, b3, U, b4, b5, as, V, a7, a8 int32
	var E, F, b6, b7, W, d, g, b8, b9, X, ca, at, cb, cc, cd, ce int32
	var cf, au, cg, ch, ci, av, a9, aw, cj, ck, cl, cm, cn, co, cp, Y int32
	var cq, cr, G, Z, ax, cs, ba, bb, ct, cu, H, cv, aa, cw, ay, az int32
	var cx, bc, cy, cz, y, cA, cB, cC, cD, cE, aA, cF, aB, aC, aD, cG int32
	var cH, cI, cJ, cK, cL, aE, cM, cN, cO, bd, be, cP, h, cQ, I, cR int32
	var bf, cS, bg, cT, cU, cV, cW, cX, aF, cY, cZ, c0, J, aG, bh, c1 int32
	var c2, c3, c4, c5, c6, c7, bi, c8, K, c9, bj, bk, da, db, ab, dc int32
	var bl, dd, de, ac, df, dg, dh, di, dj, dk, aH, dl, dm, dn, aI, do int32
	var w, dp, aJ, aK, dq, dr, ds, ad, dt, bm, ae, du, dv, dw, af, dx int32
	var dy, dz, ag, dA, bn, ah, L, N, O, dB, dC, ai, dD, aL, dE, dF int32
	var dG, dH, dI, aM, dJ, dK, dL, f, aN, bo, dM, dN, dO, dP, dQ, dR int32
	var dS, aj, dT, bp, B, bq, dU, aO, dV, br, bs, aP, dW, bt, dX, dY int32
	var ak, dZ, C, D, d0, d1, bu, d2, bv, aQ, aR, d3, d4, d5, aS, aT int32
	var aU, d6, d7, d8, d9, ea, eb, aV, ec, ed, ee, ef, eg, P, Q, al int32
	var bw, eh, am, ei, ej, ek, el, em, en, aW, eo, ep, eq, an, aX, aY int32
	var er, es, et, eu, ev, ew, ex, ey, bx, by, ez, eA, bz, eB, eC, eD int32
	var eE, eF, eG, eH, aZ, eI, eJ, eK, bA, eL, R, eM, z, a0, eN, eO int32
	var a1, bB, bC, l, a2, eP, bD, eQ, eR, bE, bF, eS, n, o, p, q int32
	var r, s, t, u, eT, eU, eV, eW, eX, eY, x, eZ, e0, e1 int32
	A = 0
	bG = m.G1
	if bG == 2 {
		goto o
	}
	c = l0
	ao = l1
	k = l2
	a3 = A
	ap = A
	a4 = A
	i = A
	aq = A
p:
	bT = m.G1
	if bT == 2 {
		goto q
	}
	j = A
r:
	b0 = m.G1
	if b0 == 0 {
		goto s
	}
	T = ao
	ar = a3
	e = a4
t:
	b1 = m.G1
	a6 = 0
	if base.B2i32(b1 == a6)|base.B2i32(j == a6) != 0 {
		goto u
	}
	U = T
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	W = ar
	d = ap
	g = aq
x:
	b8 = m.G1
	if b8 == 0 {
		goto y
	}
	X = U
z:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(j == 1) != 0 {
		goto A
	}
	h = X
B:
	cQ = m.G1
	if cQ == 0 {
		goto C
	}
	I = W
D:
	cR = m.G1
	if I != 0 {
		goto E
	}
	bf = 1
F:
	if bf == 0 {
		ah = c
		L = h
		N = k
		O = I
		goto e
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	w = I
H:
	dp = m.G1
	if dp == 0 {
		goto I
	}
	aK = k
J:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
	ad = aK
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
	ae = ad
N:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 4) != 0 {
		goto O
	}
	af = h
P:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(j == 5) != 0 {
		goto Q
	}
	ag = c
R:
	dA = m.G1
	if ag != 0 {
		goto S
	}
	bn = 1
T:
	if bn == 0 {
		bF = ag
		goto U
	}
	ah = ag
	L = af
	N = ae
	O = w
e:
	dB = m.G1
	if dB == 0 {
		goto V
	}
	ai = ah
W:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(j == 6) != 0 {
		goto X
	}
Y:
	eg = m.G1
	if eg == 0 {
		goto Z
	}
	P = ai
	Q = L
	al = N
	bw = O
aa:
	eh = m.G1
	if eh == 0 {
		goto ab
	}
	am = bw
ac:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(j == 7) != 0 {
		goto ad
	}
	R = i
ae:
	eM = m.G1
	if eM == 0 {
		goto af
	}
	a2 = am
ag:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(j == 8) != 0 {
		goto ah
	}
	bE = P
ai:
	bF = bE
U:
	eS = m.G1
	if eS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 32
	bK = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(v)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bL
	ao = bS
	k = bM
	a3 = bN
	ap = bO
	a4 = bP
	i = bQ
	aq = bR
	goto p
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = u
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = t
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 32
	m.StepsLeft = b
	return 0
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = bZ
	goto r
s:
	a5 = m.G0
	S = a5 - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ao
	T = S + 8
	ar = a5
	e = S
	goto t
u:
	m.StepsLeft = b - 1
	b2 = Fn6310(m, T)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = c
		o = T
		p = k
		q = ar
		r = ap
		s = i
		t = aq
		u = 0
		goto a
	}
	U = b2
	goto v
w:
	b5 = base.B2i32(c == 0)
	if c == 0 {
		V = b5
		goto j
	}
	as = c & 3
	if as != 0 {
		V = as
		goto j
	}
	E = as
	F = c + 4
c:
	b6 = *(*int32)(unsafe.Add(a, _consts[60]))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	W = E
	d = b7
	g = b6
	goto x
j:
	switch c {
	case 0:
		E = V
		F = 18652948
		goto c
	default:
	case 2:
		goto ak
	case 6:
		goto al
	}
	a7 = c & 1
	if a7 != 0 {
		goto am
	}
	a8 = 18654428
an:
	E = a7
	F = a8
	goto c
al:
	E = V
	F = 18652944
	goto c
ak:
	E = V
	F = 18652940
	goto c
am:
	a8 = 18652876
	goto an
y:
	if U != 0 {
		P = c
		Q = U
		al = k
		bw = W
		goto aa
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = b9
	goto z
A:
	at = 0
	cb = m.G1
	if cb == 2 {
		goto ao
	}
	av = X
	a9 = at
	aw = at
ap:
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	Y = at
ar:
	cq = m.G1
	if cq == 0 {
		goto as
	}
	Z = av
	ax = a9
at:
	cs = m.G1
	ba = 0
	if base.B2i32(cs == ba)|base.B2i32(Y == ba) != 0 {
		goto au
	}
	H = Z
av:
	cv = m.G1
	if cv != 0 {
		goto aw
	}
	aa = base.B2i32(H&1 == 0)
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	az = H
az:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(Y == 1) != 0 {
		goto aA
	}
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
	y = az
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
aF:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(Y == 2) != 0 {
		goto aG
	}
aH:
	cE = m.G1
	if cE == 0 {
		goto aI
	}
	aA = y
k:
	cF = m.G1
	if cF == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	be = 1
	cP = m.G1
	if cP == be {
		n = c
		o = X
		p = k
		q = W
		r = d
		s = i
		t = g
		u = be
		goto a
	}
	h = bd
	goto B
ao:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	ch = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(au)+4))
	av = cg
	a9 = ci
	aw = ch
	goto ap
f:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aD
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aC
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 12
	bd = 0
	goto l
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	Y = cp
	goto ar
as:
	cr = m.G0
	G = cr - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 0
	Z = G + 8 | 1
	ax = G
	goto at
au:
	bb = 1
	m.StepsLeft = b - 1
	ct = Fn5867(m, 18620560, Z, bb)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == bb {
		aB = Z
		aC = aw
		aD = 0
		goto f
	}
	H = ct
	goto av
aw:
	aa = aw
	goto ax
ay:
	if aa != 0 {
		y = H
		goto aD
	}
	ay = *(*int32)(unsafe.Add(a, uint32(H&-2)))
	if ay&255 == 14 {
		aA = ay
		goto k
	}
	az = ay
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cy = m.G1
	if cy == bc {
		aB = az
		aC = aa
		aD = bc
		goto f
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	if y == 0 {
		goto m
	}
	if y&2 != 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(y)))
	if cB&31 == 20 {
		aA = y
		goto k
	}
m:
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		aB = y
		aC = aa
		aD = 2
		goto f
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	m.G0 = ax + 16
	bd = aA
	goto l
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	I = base.B2i32(c == 10)
	goto D
E:
	bf = cR
	goto F
G:
	bg = 0
	cT = m.G1
	if cT == 2 {
		goto aK
	}
	J = d
	aG = 158
	bh = bg
aL:
	c1 = m.G1
	if c1 == 2 {
		goto aM
	}
	bi = bg
aN:
	c8 = m.G1
	if c8 == 0 {
		goto aO
	}
	K = bh
aP:
	c9 = m.G1
	bj = 0
	if base.B2i32(c9 == bj)|base.B2i32(bi == bj) != 0 {
		goto aQ
	}
	ab = J
aR:
	dc = m.G1
	if dc == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		n = c
		o = h
		p = k
		q = I
		r = d
		s = i
		t = g
		u = 2
		goto a
	}
	w = aI
	goto H
aK:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aF)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	J = cY
	aG = cZ
	bh = c0
	goto aL
aT:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bk
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = J
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = K
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	aI = 0
	goto g
aM:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bi = c7
	goto aN
aO:
	if J != 0 {
		K = 0
		goto aP
	}
	aI = 1
	goto g
aQ:
	bk = 0
	m.StepsLeft = b - 1
	da = Fn6971(m, J, aG, bk)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto aT
	}
	ab = da
	goto aR
aS:
	if ab == 0 {
		ac = K
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if bl == 0 {
		ac = K
		goto h
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if dd&15 == 7 {
		ac = K
		goto h
	}
	de = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = int32(uint32(de)>>20) & 1
h:
	aI = ac
	goto g
I:
	if w != 0 {
		ah = c
		L = h
		N = k
		O = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if k != 0 {
		goto aU
	}
	aJ = 6
aV:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aJ
	aK = aJ
	goto J
aU:
	aJ = 0
	goto aV
K:
	m.StepsLeft = b - 1
	dr = Fn6978(m, c, 158, 2, e)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		n = c
		o = h
		p = aK
		q = w
		r = d
		s = i
		t = g
		u = 3
		goto a
	}
	ad = dr
	goto L
M:
	bm = base.B2i32(ad&-3 == 0)
	if ad&-3 == 0 {
		ah = c
		L = h
		N = bm
		O = w
		goto e
	}
	ae = bm
	goto N
O:
	m.StepsLeft = b - 1
	dv = Fn6285(m, h)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		n = c
		o = h
		p = ae
		q = w
		r = d
		s = i
		t = g
		u = 4
		goto a
	}
	af = dv
	goto P
Q:
	m.StepsLeft = b - 1
	dy = Fn4794(m, d, c, af, g)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		n = c
		o = af
		p = ae
		q = w
		r = d
		s = i
		t = g
		u = 5
		goto a
	}
	ag = dy
	goto R
S:
	bn = dA
	goto T
V:
	dC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = dC
	goto W
X:
	aL = 0
	dE = m.G1
	if dE == 2 {
		goto aW
	}
	f = d
	aN = ai
	bo = aL
aX:
	dM = m.G1
	if dM == 2 {
		goto aY
	}
	aj = aL
aZ:
	dT = m.G1
	if dT == 0 {
		goto a0
	}
	B = bo
	bq = aL
a1:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	aP = B
a3:
	dW = m.G1
	bt = 0
	if base.B2i32(dW == bt)|base.B2i32(aj == bt) != 0 {
		goto a4
	}
	ak = aP
a5:
	dZ = m.G1
	if base.B2i32(dZ == 0)&base.B2i32(ak != 10) != 0 {
		aQ = f
		aR = ak
		goto a6
	}
	C = f
	D = ak
d:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(aj == 1) != 0 {
		goto a7
	}
	bv = D
a8:
	aQ = C
	aR = bv
a6:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aj == 2) != 0 {
		goto a9
	}
ba:
	d5 = m.G1
	if d5 == 0 {
		goto bb
	}
bc:
	ef = m.G1
	if ef == 1 {
		n = ai
		o = L
		p = N
		q = O
		r = d
		s = i
		t = g
		u = 6
		goto a
	}
	goto Y
aW:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	dK = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	f = dJ
	aN = dL
	bo = dK
	goto aX
i:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aU
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aS
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aT
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	goto bc
aY:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aj = dS
	goto aZ
a0:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	B = bp
	bq = base.B2i32(bp&8223 != 8194)
	goto a1
a2:
	if bq == 0 {
		goto bd
	}
	if f == 0 {
		C = f
		D = B
		goto d
	}
	if f&3 != 0 {
		C = f
		D = B
		goto d
	}
	bs = base.B2i32(B&31 != 3)
	if B&31 != 3 {
		C = f
		D = bs
		goto d
	}
	aP = bs
	goto a3
bd:
	aO = *(*int32)(unsafe.Add(a, uint32(f+68)))
	dV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dV&30 == 2 {
		goto be
	}
	br = f
bf:
	C = br
	D = aO
	goto d
be:
	br = aO
	goto bf
a4:
	m.StepsLeft = b - 1
	dX = Fn5890(m, 16943992, 41)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		aS = f
		aT = aP
		aU = 0
		goto i
	}
	ak = dX
	goto a5
a7:
	m.StepsLeft = b - 1
	d1 = Fn5890(m, 16943804, 40)
	a = m.M
	b = m.StepsLeft
	bu = 1
	d2 = m.G1
	if d2 == bu {
		aS = C
		aT = D
		aU = bu
		goto i
	}
	bv = d1
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2473(m, aR, aQ, aN)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		aS = aQ
		aT = aR
		aU = 2
		goto i
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 2
	am = e + 12
	goto ac
ad:
	ej = m.G1
	if ej == 2 {
		goto bg
	}
	an = d
	aX = Q
	aY = am
bh:
	er = m.G1
	es = m.G1
	if es == 2 {
		goto bi
	}
	bx = 0
bj:
	if base.B2i32(er == 0)|base.B2i32(bx == 0) != 0 {
		goto bk
	}
	bz = an
bl:
	eB = m.G1
	if eB == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eL = m.G1
	if eL == 1 {
		n = P
		o = Q
		p = al
		q = am
		r = d
		s = i
		t = g
		u = 7
		goto a
	}
	R = bA
	goto ae
bg:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 12
	en = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(aW)))
	ep = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	an = eo
	aX = ep
	aY = eq
	goto bh
bn:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = an
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = aY
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	bA = 0
	goto n
bi:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bx = ey
	goto bj
bk:
	by = 1
	m.StepsLeft = b - 1
	ez = Fn6989(m, an, aX, aY, by)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == by {
		goto bn
	}
	bz = ez
	goto bl
bm:
	bA = bz
	goto n
af:
	z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if R == 0 {
		goto bo
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R+16)))
	if a0 == 0 {
		goto bp
	}
	if a0&3 != 0 {
		goto bq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eN&8223 != 8195 {
		goto br
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if eO&31 != 28 {
		l = d
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if a1 == 0 {
		l = d
		goto b
	}
	if a1&3 != 0 {
		l = d
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if bB&31 != 3 {
		l = d
		goto b
	}
	if bB&8192 != 0 {
		goto bs
	}
	bC = d
bt:
	l = bC
b:
	a2 = l
	goto ag
bo:
	l = z
	goto b
bp:
	l = z
	goto b
bq:
	l = z
	goto b
br:
	l = z
	goto b
bs:
	bC = z
	goto bt
ah:
	bD = 1
	m.StepsLeft = b - 1
	eQ = Fn4795(m, R, d, a2, P, Q, g, al, bD)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == bD {
		n = P
		o = Q
		p = al
		q = a2
		r = d
		s = R
		t = g
		u = 8
		goto a
	}
	bE = eQ
	goto ai
aj:
	m.G0 = e + 16
	m.StepsLeft = b
	return bF
}
func Fn4913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dY, dZ, d0, d1, d2, s, d3, d4, d5, d6, d7, d8, d9, ea, o int32
	var e, c, d, b4, b5, bl, E, eb, ec, ed, ee, ef, eg, eh, f, ei int32
	var b6, F, ap, ej, b7, ek, b8, el, em, en, eo, ep, eq, er, aq, es int32
	var et, eu, ev, ew, ex, ey, ez, b9, ca, eA, eB, eC, eD, eE, bm, eF int32
	var eG, eH, ar, as, cb, eI, eJ, eK, eL, eM, eN, eO, bn, eP, at, cc int32
	var bo, eQ, cd, eR, eS, bp, eT, eU, ce, eV, eW, cf, cg, eX, eY, eZ int32
	var e0, e1, e2, bq, e3, e4, e5, br, e6, ch, e7, e8, e9, fa, fb, fc int32
	var ci, fd, fe, ff, fg, fh, cj, fi, t, fj, ck, fk, cl, L, N, cm int32
	var bs, au, cn, co, bt, av, cp, cq, cr, y, u, z, aw, fl, ax, ay int32
	var bu, bv, cs, bw, ct, cu, bx, O, P, Q, R, S, T, az, aA, cv int32
	var cw, by, cx, cy, cz, aB, aC, fm, cA, fn, bz, fo, aD, fp, fq, fr int32
	var fs, ft, aE, fu, fv, fw, fx, p, cB, bA, cC, fy, fz, fA, fB, fC int32
	var fD, fE, bB, fF, fG, cD, aF, U, fH, aG, cE, bC, V, fI, cF, cG int32
	var fJ, fK, aH, fL, fM, cH, fN, G, cI, cJ, cK, bD, bE, fO, cL, cM int32
	var fP, fQ, cN, fR, fS, cO, cP, cQ, fT, fU, fV, fW, fX, fY, aI, fZ int32
	var f0, f1, cR, f2, f3, cS, f4, W, aJ, f5, cT, f6, H, f7, f8, f9 int32
	var ga, gb, X, gc, gd, ge, gf, gg, cU, cV, cW, bF, aK, gh, gi, gj int32
	var gk, gl, gm, gn, aL, gp, gq, cX, gr, gs, Y, aM, aN, gt, cY, gu int32
	var cZ, gv, gw, bG, gx, aO, gy, c0, aP, gz, gA, c1, gB, Z, gC, c2 int32
	var c3, bH, bI, gD, gE, gF, c4, gG, c5, gH, bJ, bK, bL, bM, gI, gJ int32
	var gK, gL, gM, gN, aa, gO, gP, gQ, c6, gR, aQ, gS, c7, c8, A, bN int32
	var gT, I, gU, c9, gV, gW, q, gX, ab, ac, da, bO, aR, db, dc, bP int32
	var aS, dd, de, df, B, v, C, aT, gY, aU, aV, bQ, bR, dg, bS, dh int32
	var di, bT, ad, ae, af, ag, ah, ai, aW, aX, dj, dk, bU, dl, dm, dn int32
	var aY, aZ, gZ, do, g0, a0, a1, a2, r, w, g1, dp, g2, g3, g4, g5 int32
	var g6, dq, g7, g8, a3, dr, g9, ha, hb, hc, hd, he, hf, ds, hg, hh int32
	var a4, a5, hi, dt, hj, hk, du, hl, hm, hn, ho, hp, hq, hr, dv, hs int32
	var ht, hu, dw, hv, D, hw, hx, dx, hy, hz, hA, hB, hC, hD, a6, hE int32
	var dy, hF, aj, a7, hG, dz, hH, J, hI, hJ, hK, hL, hM, ak, hN, hO int32
	var hP, hQ, hR, dA, dB, dC, bV, a8, hS, hT, hU, hV, hW, hX, hY, a9 int32
	var hZ, h0, dD, h1, h2, al, ba, bb, h3, dE, h4, dF, h5, h6, bW, h7 int32
	var bc, h8, dG, bd, h9, ia, dH, ib, am, ic, dI, dJ, bX, bY, id, ie int32
	var ig, dK, ih, dL, ii, bZ, b0, b1, b2, ij, ik, il, im, in, io, an int32
	var ip, iq, ir, dM, is, be, it, dN, dO, b3, bf, iu, bg, iv, dP, dQ int32
	var iw, ix, iy, iz, iA, dR, iB, iC, bh, dS, iD, iE, iF, iG, iH, iI int32
	var iJ, dT, iK, iL, bi, bj, iM, dU, iN, iO, dV, iP, iQ, iR, iS, iT int32
	var iU, iV, dW, iW, iX, iY, dX, iZ, bk, i0, i1, i2, i3, ao, i4, g int32
	var h, i, j, k, l, n, i5, i6, i7, i8, i9, ja, x, jb, jc, jd int32
	_, _, _, _, _, _ = eU, fn, fN, g0, hz, i2
	K = 0
	dY = m.G1
	if dY == 2 {
		goto x
	}
	o = l0
	e = l1
	c = l2
	d = l3
	b4 = K
	b5 = K
	bl = K
	E = K
y:
	eb = m.G1
	if eb == 2 {
		goto z
	}
	f = K
A:
	ei = m.G1
	if ei == 0 {
		goto B
	}
	F = b4
	ap = b5
C:
	ej = m.G1
	if ap != 0 {
		goto D
	}
	b7 = 1
E:
	if b7 == 0 {
		ao = F
		goto b
	}
	ek = m.G1
	b8 = 0
	if base.B2i32(ek == b8)|base.B2i32(f == b8) != 0 {
		goto F
	}
	t = ap
G:
	fj = m.G1
	if fj == 0 {
		goto H
	}
	bz = bl
I:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(f == 1) != 0 {
		goto J
	}
K:
	f3 = m.G1
	if f3 == 0 {
		goto L
	}
	W = F
	aJ = bz
M:
	f5 = m.G1
	if W != 0 {
		goto N
	}
	cT = 1
O:
	if cT != 0 {
		goto P
	}
	A = W
	bN = E
Q:
	gT = m.G1
	if gT != 0 {
		goto R
	}
	I = 0
S:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 3) != 0 {
		goto T
	}
	q = bN
U:
	gX = m.G1
	if gX == 0 {
		goto V
	}
	a2 = o
	r = t
	w = I
W:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	D = a2
Y:
	hw = m.G1
	if hw == 0 {
		goto Z
	}
aa:
	hx = m.G1
	if w != 0 {
		goto ab
	}
	dx = 1
ac:
	if dx != 0 {
		goto ad
	}
ae:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	a6 = D
ag:
	hE = m.G1
	if hE == 0 {
		goto ah
	}
	aj = e
	a7 = A
ai:
	hG = m.G1
	if aj != 0 {
		goto aj
	}
	dz = 1
ak:
	if dz != 0 {
		goto al
	}
	b3 = a6
	bf = aj
am:
	iu = m.G1
	if iu != 0 {
		goto an
	}
	bg = 0
ao:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
	bk = b3
aq:
	i0 = m.G1
	if i0 == 0 {
		goto ar
	}
as:
	i1 = m.G1
	if base.B2i32(i1 == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	ao = bg
b:
	i4 = m.G1
	if i4 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 32
	d2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d2)))
	d3 = *(*int32)(unsafe.Add(a, uint32(s)))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = d3
	e = ea
	c = d4
	d = d5
	b4 = d6
	b5 = d7
	bl = d8
	E = d9
	goto y
a:
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = n
	i7 = m.G2
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i7))) = i9 + 4
	ja = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(x))) = g
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = l
	jb = m.G2
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jd + 32
	m.StepsLeft = b
	return 0
z:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	f = eh
	goto A
B:
	b6 = 0
	F = b6
	ap = base.B2i32(e == b6)
	goto C
D:
	b7 = ej
	goto E
F:
	el = m.G1
	if el == 2 {
		goto aw
	}
	aq = o
ax:
	es = m.G1
	et = m.G1
	if et == 2 {
		goto ay
	}
	b9 = 0
az:
	if base.B2i32(es == 0)|base.B2i32(b9 == 0) != 0 {
		goto aA
	}
	ch = aq
aB:
	e7 = m.G1
	if e7 == 0 {
		cj = ch
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fi = m.G1
	if fi == 1 {
		g = o
		h = e
		i = F
		j = ap
		k = bl
		l = E
		n = 0
		goto a
	}
	t = cj
	goto G
aw:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aq = er
	goto ax
aC:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + ci
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = aq
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + ci
	cj = 0
	goto o
ay:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b9 = ez
	goto az
aA:
	ca = 0
	eA = m.G1
	if eA == 2 {
		goto aD
	}
	ar = aq
	as = 3
	cb = ca
aE:
	eI = m.G1
	if eI == 2 {
		goto aF
	}
	bn = ca
aG:
	eP = m.G1
	if eP == 0 {
		goto aH
	}
	bo = cb
aI:
	eQ = m.G1
	cd = 0
	if base.B2i32(eQ == cd)|base.B2i32(bn == cd) != 0 {
		goto aJ
	}
	bp = ar
aK:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(bn == 1) != 0 {
		goto aL
	}
aM:
	eW = m.G1
	if eW == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e6 = m.G1
	if e6 == 1 {
		goto aC
	}
	ch = br
	goto aB
aD:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 12
	eE = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	eG = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ar = eF
	as = eH
	cb = eG
	goto aE
p:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = cg
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = cf
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bo
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	br = 0
	goto e
aF:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bn = eO
	goto aG
aH:
	m.StepsLeft = b - 1
	at = Fn8009(m)
	a = m.M
	b = m.StepsLeft
	cc = 0
	if base.B2i32(cc <= at)&base.B2i32(at < as) != cc {
		bo = at
		goto aI
	}
	br = at
	goto e
aJ:
	m.StepsLeft = b - 1
	eR = Fn3358(m, ar, as)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		cf = ar
		cg = 0
		goto p
	}
	bp = eR
	goto aK
aL:
	m.StepsLeft = b - 1
	eU = Fn8058(m, bo)
	a = m.M
	b = m.StepsLeft
	ce = 1
	eV = m.G1
	if eV == ce {
		cf = bp
		cg = ce
		goto p
	}
	goto aM
aN:
	br = bp
	goto e
H:
	ck = base.B2i32(t != -1)
	if ck != 0 {
		bz = ck
		goto I
	}
	fk = *(*int32)(unsafe.Add(a, _consts[32]))
	if fk == 8 {
		ao = F
		goto b
	}
	cl = -1
	if c == 0 {
		ao = cl
		goto b
	}
	if d == 0 {
		ao = cl
		goto b
	}
	L = 16822069
	if d == 0 {
		goto aO
	}
	N = d - 1
	if (c^L)&3 != 0 {
		goto aP
	}
	if N == 0 {
		goto aQ
	}
	cm = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cm)
	if cm == 0 {
		goto aR
	}
	bs = c + 1
	au = d - 2
	cn = 16822070
	if au == 0 {
		y = bs
		u = cn
		z = au
		aw = base.B2i32(au != 0)
		goto f
	}
	co = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(co)
	if co == 0 {
		R = bs
		S = cn
		T = au
		goto c
	}
	bt = c + 2
	av = d - 3
	cp = 16822071
	if av == 0 {
		y = bt
		u = cp
		z = av
		aw = base.B2i32(av != 0)
		goto f
	}
	cq = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint8)(unsafe.Add(a, uint32(bt))) = uint8(cq)
	if cq == 0 {
		R = bt
		S = cp
		T = av
		goto c
	}
	cr = d - 4
	y = c + 3
	u = 16822072
	z = cr
	aw = base.B2i32(cr != 0)
f:
	if aw == 0 {
		aB = y
		aC = u
		goto g
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if fl == 0 {
		O = y
		P = u
		Q = z
		goto h
	}
	if uint32(z) < 4 {
		O = y
		P = u
		Q = z
		goto h
	}
	ax = y
	ay = u
	bu = z
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	cs = -2139062144
	if (16843008-bv|bv)&cs != cs {
		R = ax
		S = ay
		T = bu
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bv
	bw = 4
	ct = ax + bw
	cu = ay + bw
	bx = bu - bw
	if 3 < uint32(bx) {
		ax = ct
		ay = cu
		bu = bx
		goto aS
	}
	O = ct
	P = cu
	Q = bx
h:
	if Q == 0 {
		aB = O
		aC = P
		goto g
	}
	R = O
	S = P
	T = Q
c:
	az = R
	aA = S
	cv = T
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(cw)
	if cw == 0 {
		aB = az
		aC = aA
		goto g
	}
	by = 1
	cx = az + by
	cy = aA + by
	cz = cv - by
	if cz != 0 {
		az = cx
		aA = cy
		cv = cz
		goto aT
	}
	aB = cx
	aC = cy
g:
	fm = 0
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(fm)
	cA = aC
aU:
	m.StepsLeft = b - 1
	fn = Fn8202(m, cA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return -1
aO:
	cA = L
	goto aU
aP:
	O = c
	P = L
	Q = N
	goto h
aQ:
	y = c
	u = L
	z = N
	aw = base.B2i32(N != 0)
	goto f
aR:
	R = c
	S = L
	T = N
	goto c
J:
	aD = 0
	fp = m.G1
	if fp == 2 {
		goto aV
	}
	p = t
	cB = aD
	bA = aD
	cC = aD
aW:
	fy = m.G1
	if fy == 2 {
		goto aX
	}
	bB = aD
aY:
	fF = m.G1
	if fF == 0 {
		goto aZ
	}
	aF = cB
	U = cC
a0:
	fH = m.G1
	if fH == 0 {
		goto a1
	}
	bC = aF
	V = bA
a2:
	fI = m.G1
	cF = 0
	if base.B2i32(fI == cF)|base.B2i32(bB == cF) != 0 {
		goto a3
	}
	aH = bC
a4:
	fL = m.G1
	if fL == 0 {
		goto a5
	}
	cJ = aH
	cK = V
a6:
	bD = cJ
	bE = cK
q:
	fO = m.G1
	if fO == 0 {
		goto a7
	}
	cL = bD
	cM = bE
a8:
	fP = m.G1
	if fP == 0 {
		goto a9
	}
ba:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(bB == 1) != 0 {
		goto bb
	}
bc:
	fS = m.G1
	if fS == 0 {
		goto bd
	}
r:
	cR = 1
	f2 = m.G1
	if f2 == cR {
		g = o
		h = e
		i = F
		j = t
		k = bz
		l = E
		n = cR
		goto a
	}
	goto K
aV:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 16
	ft = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = *(*int32)(unsafe.Add(a, uint32(aE)))
	fv = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	p = fu
	cB = fx
	bA = fv
	cC = fw
	goto aW
s:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cQ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = p
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = cO
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = U
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 16
	goto r
aX:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	bB = fE
	goto aY
aZ:
	fG = m.G0
	cD = fG - 16
	m.G0 = cD
	aF = base.B2i32(p < 0)
	U = cD
	goto a0
a1:
	if aF != 0 {
		bD = aF
		bE = bA
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, _consts[64]))
	cE = base.B2i32(uint32(p) <= uint32(aG))
	if uint32(p) <= uint32(aG) {
		bD = cE
		bE = aG
		goto q
	}
	bC = cE
	V = aG
	goto a2
a3:
	cG = 0
	m.StepsLeft = b - 1
	fJ = Fn8038(m, p, 3, cG)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		cO = bC
		cP = V
		cQ = cG
		goto s
	}
	aH = fJ
	goto a4
a5:
	if aH == -1 {
		goto be
	}
bf:
	cH = V
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fN = 18620160
	G = *(*int32)(unsafe.Add(a, _consts[64]))
	if cH == G {
		goto bh
	}
	cI = G
bi:
	*(*int32)(unsafe.Add(a, _consts[64])) = cI
	if uint32(G) < uint32(p) {
		cH = G
		goto bg
	}
	cJ = G
	cK = G
	goto a6
be:
	fM = *(*int32)(unsafe.Add(a, _consts[32]))
	if fM == 8 {
		cL = aH
		cM = V
		goto a8
	}
	goto bf
bh:
	cI = p
	goto bi
a7:
	m.G0 = U + 16
	goto r
a9:
	*(*int32)(unsafe.Add(a, uint32(U))) = p
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn2365(m, 16925237, U)
	a = m.M
	b = m.StepsLeft
	cN = 1
	fR = m.G1
	if fR == cN {
		cO = cL
		cP = cM
		cQ = cN
		goto s
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	cS = e + 68
	f4 = *(*int32)(unsafe.Add(a, uint32(cS)))
	W = f4
	aJ = cS
	goto M
N:
	cT = f5
	goto O
P:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 2) != 0 {
		goto bj
	}
	aQ = W
bk:
	gS = m.G1
	if gS == 0 {
		goto bl
	}
	c8 = E
bm:
	A = aQ
	bN = c8
	goto Q
bj:
	H = 0
	f7 = m.G1
	if f7 == 2 {
		goto bn
	}
	cU = H
	cV = H
	cW = H
	bF = H
	aK = H
bo:
	gh = m.G1
	if gh == 2 {
		goto bp
	}
	aL = H
bq:
	gp = m.G1
	if gp == 0 {
		goto br
	}
	Y = cU
	aM = cV
	aN = cW
bs:
	gt = m.G1
	if aM != 0 {
		goto bt
	}
	cY = 1
bu:
	if cY != 0 {
		goto bv
	}
	aO = Y
bw:
	gy = m.G1
	if gy == 0 {
		goto bx
	}
	aP = aM
by:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(aL == 1) != 0 {
		goto bz
	}
	Z = aO
bA:
	gC = m.G1
	if gC == 0 {
		goto bB
	}
	bH = aP
	bI = aK
bC:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(aL == 2) != 0 {
		goto bD
	}
	c4 = bF
bE:
	gG = m.G1
	if gG == 0 {
		goto bF
	}
bG:
	c5 = Z
bH:
	gH = m.G1
	if gH == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gR = m.G1
	if gR == 1 {
		g = o
		h = e
		i = W
		j = t
		k = aJ
		l = E
		n = 2
		goto a
	}
	aQ = c6
	goto bk
bn:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 20
	gb = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = *(*int32)(unsafe.Add(a, uint32(X)))
	gd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(X)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	gg = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cU = gc
	cV = gd
	cW = ge
	bF = gg
	aK = gf
	goto bo
i:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = bM
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bL
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = bF
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 20
	c6 = 0
	goto t
bp:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	aL = gn
	goto bq
br:
	gq = m.G0
	cX = gq - 16
	m.G0 = cX
	gr = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	gs = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	Y = gr
	aM = base.B2i32(gs == 0)
	aN = cX
	goto bs
bt:
	cY = gt
	goto bu
bv:
	gu = m.G1
	cZ = 0
	if base.B2i32(gu == cZ)|base.B2i32(aL == cZ) != 0 {
		goto bJ
	}
	bG = Y
bK:
	gx = m.G1
	if gx == 0 {
		c5 = bG
		goto bH
	}
	aO = bG
	goto bw
bJ:
	m.StepsLeft = b - 1
	gv = Fn2815(m, Y, 8199, 24)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		bJ = Y
		bK = aM
		bL = aK
		bM = 0
		goto i
	}
	bG = gv
	goto bK
bx:
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = c0
	aP = c0
	goto by
bz:
	m.StepsLeft = b - 1
	gA = Fn2814(m, aP, aO, 7, 24)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gB = m.G1
	if gB == c1 {
		bJ = aO
		bK = aP
		bL = aK
		bM = c1
		goto i
	}
	Z = gA
	goto bA
bB:
	c2 = Z + 20
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = Z + 12
	*(*int64)(unsafe.Add(a, uint32(c3))) = 0
	bH = c2
	bI = c3
	goto bC
bD:
	m.StepsLeft = b - 1
	gE = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		bJ = Z
		bK = bH
		bL = bI
		bM = 2
		goto i
	}
	c4 = gE
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	*(*int32)(unsafe.Add(a, uint32(bH))) = c4
	goto bG
bI:
	m.G0 = aN + 16
	c6 = c5
	goto t
bl:
	c7 = aQ + 4
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aQ
	c8 = c7
	goto bm
R:
	I = aJ
	goto S
T:
	c9 = 1
	m.StepsLeft = b - 1
	gV = Fn8038(m, o, c9, 0)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == c9 {
		g = o
		h = e
		i = A
		j = t
		k = I
		l = bN
		n = 3
		goto a
	}
	q = gV
	goto U
V:
	if q == -1 {
		goto bL
	}
	a0 = base.B2i32(q&1 == 0)
j:
	a1 = 1
	a2 = o<<(uint(a1)%32) | a1
	r = t<<(uint(a1)%32) | a1
	w = a0
	goto W
bL:
	if c == 0 {
		a0 = I
		goto j
	}
	if d == 0 {
		a0 = I
		goto j
	}
	ab = 16939929
	if d == 0 {
		goto bM
	}
	ac = d - 1
	if (c^ab)&3 != 0 {
		goto bN
	}
	if ac == 0 {
		goto bO
	}
	da = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(da)
	if da == 0 {
		goto bP
	}
	bO = c + 1
	aR = d - 2
	db = 16939930
	if aR == 0 {
		B = bO
		v = db
		C = aR
		aT = base.B2i32(aR != 0)
		goto k
	}
	dc = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint8)(unsafe.Add(a, uint32(bO))) = uint8(dc)
	if dc == 0 {
		ag = bO
		ah = db
		ai = aR
		goto d
	}
	bP = c + 2
	aS = d - 3
	dd = 16939931
	if aS == 0 {
		B = bP
		v = dd
		C = aS
		aT = base.B2i32(aS != 0)
		goto k
	}
	de = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint8)(unsafe.Add(a, uint32(bP))) = uint8(de)
	if de == 0 {
		ag = bP
		ah = dd
		ai = aS
		goto d
	}
	df = d - 4
	B = c + 3
	v = 16939932
	C = df
	aT = base.B2i32(df != 0)
k:
	if aT == 0 {
		aY = B
		aZ = v
		goto l
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if gY == 0 {
		ad = B
		ae = v
		af = C
		goto m
	}
	if uint32(C) < 4 {
		ad = B
		ae = v
		af = C
		goto m
	}
	aU = B
	aV = v
	bQ = C
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aV)))
	dg = -2139062144
	if (16843008-bR|bR)&dg != dg {
		ag = aU
		ah = aV
		ai = bQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bR
	bS = 4
	dh = aU + bS
	di = aV + bS
	bT = bQ - bS
	if 3 < uint32(bT) {
		aU = dh
		aV = di
		bQ = bT
		goto bQ
	}
	ad = dh
	ae = di
	af = bT
m:
	if af == 0 {
		aY = ad
		aZ = ae
		goto l
	}
	ag = ad
	ah = ae
	ai = af
d:
	aW = ag
	aX = ah
	dj = ai
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	*(*uint8)(unsafe.Add(a, uint32(aW))) = uint8(dk)
	if dk == 0 {
		aY = aW
		aZ = aX
		goto l
	}
	bU = 1
	dl = aW + bU
	dm = aX + bU
	dn = dj - bU
	if dn != 0 {
		aW = dl
		aX = dm
		dj = dn
		goto bR
	}
	aY = dl
	aZ = dm
l:
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(gZ)
	do = aZ
bS:
	m.StepsLeft = b - 1
	g0 = Fn8202(m, do)
	a = m.M
	b = m.StepsLeft
	a0 = I
	goto j
bM:
	do = ab
	goto bS
bN:
	ad = c
	ae = ab
	af = ac
	goto m
bO:
	B = c
	v = ab
	C = ac
	aT = base.B2i32(ac != 0)
	goto k
bP:
	ag = c
	ah = ab
	ai = ac
	goto d
X:
	dp = 0
	g2 = m.G1
	if g2 == 2 {
		goto bT
	}
	a3 = r
	dr = dp
bU:
	g9 = m.G1
	if g9 == 2 {
		goto bV
	}
	ds = dp
bW:
	hg = m.G1
	if hg == 0 {
		goto bX
	}
	a5 = dr
bY:
	hi = m.G1
	dt = 0
	if base.B2i32(hi == dt)|base.B2i32(ds == dt) != 0 {
		goto bZ
	}
	du = a3
b0:
	hl = m.G1
	if hl == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hv = m.G1
	if hv == 1 {
		g = a2
		h = e
		i = A
		j = r
		k = w
		l = q
		n = 4
		goto a
	}
	D = dw
	goto Y
bT:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 8
	g6 = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(dq)))
	g8 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	a3 = g7
	dr = g8
	goto bU
b2:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = 0
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = a3
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = a5
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 8
	dw = 0
	goto u
bV:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	ds = hf
	goto bW
bX:
	hh = m.G0
	a4 = hh - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	a5 = a4
	goto bY
bZ:
	m.StepsLeft = b - 1
	hj = Fn1416(m, 2, a5)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto b2
	}
	du = hj
	goto b0
b1:
	m.G0 = a5 + 16
	dw = du
	goto u
Z:
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 0
	goto aa
ab:
	dx = hx
	goto ac
ad:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(f == 5) != 0 {
		goto b3
	}
b4:
	goto ae
b3:
	m.StepsLeft = b - 1
	hz = Fn1428(m, D, 6)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		g = D
		h = e
		i = A
		j = r
		k = w
		l = q
		n = 5
		goto a
	}
	goto b4
af:
	m.StepsLeft = b - 1
	hC = Fn1428(m, A, D)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		g = D
		h = e
		i = A
		j = r
		k = w
		l = q
		n = 6
		goto a
	}
	a6 = hC
	goto ag
ah:
	dy = e + 72
	hF = *(*int32)(unsafe.Add(a, uint32(dy)))
	aj = hF
	a7 = dy
	goto ai
aj:
	dz = hG
	goto ak
al:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(f == 7) != 0 {
		goto b5
	}
	be = aj
b6:
	it = m.G1
	if it == 0 {
		goto b7
	}
	dO = a6
b8:
	b3 = dO
	bf = be
	goto am
b5:
	J = 0
	hI = m.G1
	if hI == 2 {
		goto b9
	}
	dA = J
	dB = J
	dC = J
	bV = J
	a8 = J
ca:
	hS = m.G1
	if hS == 2 {
		goto cb
	}
	a9 = J
cc:
	hZ = m.G1
	if hZ == 0 {
		goto cd
	}
	al = dA
	ba = dB
	bb = dC
ce:
	h3 = m.G1
	if ba != 0 {
		goto cf
	}
	dE = 1
cg:
	if dE != 0 {
		goto ch
	}
	bc = al
ci:
	h8 = m.G1
	if h8 == 0 {
		goto cj
	}
	bd = ba
ck:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(a9 == 1) != 0 {
		goto cl
	}
	am = bc
cm:
	ic = m.G1
	if ic == 0 {
		goto cn
	}
	bX = bd
	bY = a8
co:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(a9 == 2) != 0 {
		goto cp
	}
	dK = bV
cq:
	ih = m.G1
	if ih == 0 {
		goto cr
	}
cs:
	dL = am
ct:
	ii = m.G1
	if ii == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	is = m.G1
	if is == 1 {
		g = a6
		h = aj
		i = a7
		j = r
		k = w
		l = q
		n = 7
		goto a
	}
	be = dM
	goto b6
b9:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 20
	hM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hM)))
	hN = *(*int32)(unsafe.Add(a, uint32(ak)))
	hO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	dA = hN
	dB = hO
	dC = hP
	bV = hR
	a8 = hQ
	goto ca
n:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = b2
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bZ
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bV
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 20
	dM = 0
	goto v
cb:
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV - 4
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	a9 = hY
	goto cc
cd:
	h0 = m.G0
	dD = h0 - 16
	m.G0 = dD
	h1 = *(*int32)(unsafe.Add(a, _consts[65]))
	m.StepsLeft = b - 1
	h2 = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	al = h1
	ba = base.B2i32(h2 == 0)
	bb = dD
	goto ce
cf:
	dE = h3
	goto cg
ch:
	h4 = m.G1
	dF = 0
	if base.B2i32(h4 == dF)|base.B2i32(a9 == dF) != 0 {
		goto cv
	}
	bW = al
cw:
	h7 = m.G1
	if h7 == 0 {
		dL = bW
		goto ct
	}
	bc = bW
	goto ci
cv:
	m.StepsLeft = b - 1
	h5 = Fn2815(m, al, 8199, 24)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		bZ = al
		b0 = ba
		b1 = a8
		b2 = 0
		goto n
	}
	bW = h5
	goto cw
cj:
	dG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = dG
	bd = dG
	goto ck
cl:
	m.StepsLeft = b - 1
	ia = Fn2814(m, bd, bc, 7, 24)
	a = m.M
	b = m.StepsLeft
	dH = 1
	ib = m.G1
	if ib == dH {
		bZ = bc
		b0 = bd
		b1 = a8
		b2 = dH
		goto n
	}
	am = ia
	goto cm
cn:
	dI = am + 20
	*(*int32)(unsafe.Add(a, uint32(dI))) = 0
	dJ = am + 12
	*(*int64)(unsafe.Add(a, uint32(dJ))) = 0
	bX = dI
	bY = dJ
	goto co
cp:
	m.StepsLeft = b - 1
	ie = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		bZ = am
		b0 = bX
		b1 = bY
		b2 = 2
		goto n
	}
	dK = ie
	goto cq
cr:
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	*(*int32)(unsafe.Add(a, uint32(bX))) = dK
	goto cs
cu:
	m.G0 = bb + 16
	dM = dL
	goto v
b7:
	dN = be + 4
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	*(*int32)(unsafe.Add(a, uint32(a7))) = be
	dO = dN
	goto b8
an:
	bg = a7
	goto ao
ap:
	dP = 2
	dQ = 0
	iw = m.G1
	if iw == dP {
		goto cx
	}
	bh = dP
	dS = dQ
cy:
	iD = m.G1
	if iD == 2 {
		goto cz
	}
	dT = dQ
cA:
	iK = m.G1
	if iK == 0 {
		goto cB
	}
	bj = dS
cC:
	iM = m.G1
	dU = 0
	if base.B2i32(iM == dU)|base.B2i32(dT == dU) != 0 {
		goto cD
	}
	dV = bh
cE:
	iP = m.G1
	if iP == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iZ = m.G1
	if iZ == 1 {
		g = b3
		h = bf
		i = bg
		j = r
		k = w
		l = q
		n = 8
		goto a
	}
	bk = dX
	goto aq
cx:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 8
	iA = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(dR)))
	iC = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	bh = iB
	dS = iC
	goto cy
cG:
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = 0
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 4
	iV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = bh
	*(*int32)(unsafe.Add(a, uint32(dW)+4)) = bj
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY + 8
	dX = 0
	goto w
cz:
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG - 4
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	dT = iJ
	goto cA
cB:
	iL = m.G0
	bi = iL - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	bj = bi
	goto cC
cD:
	m.StepsLeft = b - 1
	iN = Fn1416(m, 2, bj)
	a = m.M
	b = m.StepsLeft
	iO = m.G1
	if iO == 1 {
		goto cG
	}
	dV = iN
	goto cE
cF:
	m.G0 = bj + 16
	dX = dV
	goto w
ar:
	*(*int32)(unsafe.Add(a, uint32(bk+4))) = 0
	goto as
at:
	m.StepsLeft = b - 1
	i2 = Fn1428(m, bf, bk)
	a = m.M
	b = m.StepsLeft
	i3 = m.G1
	if i3 == 1 {
		g = bk
		h = bf
		i = bg
		j = r
		k = w
		l = q
		n = 9
		goto a
	}
	goto au
av:
	m.StepsLeft = b
	return ao
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bJ, bK, bL, bM, bN, r, bO, bP, bQ, bR, bS, bT, bU, v, H int32
	var d, I, aK, aL, aM, bV, bW, bX, bY, bZ, b0, b1, h, b2, b3, aN int32
	var b4, ah, y, q, b5, J, b6, aO, b7, b8, ai, b9, aP, w, ca, aQ int32
	var aR, cb, aS, cc, z, aj, aT, K, aU, aV, L, ak, al, cd, am, ce int32
	var cf, cg, ch, ci, N, cj, ck, cl, cm, x, O, aW, aX, cn, co, cp int32
	var cq, cr, cs, ct, D, cu, cv, aY, cw, P, s, cx, aZ, cy, a0, cz int32
	var cA, a1, cB, cC, a2, Q, cD, cE, a3, cF, R, cG, cH, cI, cJ, A int32
	var cK, cL, cM, cN, S, T, cO, cP, cQ, cR, cS, cT, U, cU, cV, cW int32
	var a4, a5, cX, a6, c, e, f, cY, cZ, c0, B, c1, c2, V, c3, c4 int32
	var c5, an, c6, c7, c8, a7, c9, a8, E, F, da, a9, db, ba, dc, dd int32
	var de, bb, df, W, G, dg, dh, di, ao, dj, dk, X, dl, dm, dn, bc int32
	var bd, ap, aq, do, be, bf, ar, as, at, dp, Y, dq, dr, ds, dt, du int32
	var Z, dv, dw, dx, bg, bh, bi, dy, dz, dA, dB, dC, dD, dE, au, dF int32
	var dG, av, bj, dH, aa, ab, aw, dI, bk, dJ, dK, t, dL, ax, dM, dN int32
	var dO, bl, dP, dQ, bm, bn, bo, dR, dS, dT, dU, dV, dW, ac, dX, dY int32
	var dZ, bp, d0, bq, ay, br, bs, d1, bt, az, aA, aB, ad, d2, d3, d4 int32
	var ae, d5, d6, d7, bu, bv, bw, bx, by, d8, d9, aC, ea, bz, eb, ec int32
	var ed, ee, ef, bA, eg, eh, aD, bB, ei, ej, ek, el, em, en, eo, bC int32
	var ep, eq, aE, er, aF, aG, es, bD, et, eu, ev, ew, ex, ey, ez, eA int32
	var bE, eB, eC, eD, eE, eF, i, j, k, l, n, o, eG, eH, eI, eJ int32
	var eK, eL, u, eM, eN, eO int32
	var eP, g, eQ, aH, af, bF, bG, ag, eR, aI, bH, aJ, bI, p float64
	C = 0
	bJ = m.G1
	if bJ == 2 {
		goto i
	}
	v = l0
	H = l1
	d = l2
	I = C
	aK = C
	aL = C
	aM = C
	g = float64(0)
j:
	bV = m.G1
	if bV == 2 {
		goto k
	}
	h = C
l:
	b2 = m.G1
	if b2 == 0 {
		goto m
	}
	ah = aK
	y = aL
	q = aM
n:
	b5 = m.G1
	if b5 == 0 {
		goto o
	}
	J = ah
p:
	b6 = m.G1
	aO = 0
	if base.B2i32(b6 == aO)|base.B2i32(h == aO) != 0 {
		goto q
	}
	ai = I
r:
	b9 = m.G1
	if b9 == 0 {
		c = ai
		e = J
		f = y
		goto b
	}
	aP = ai
	w = J
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	L = aP
	ak = w
	al = y
u:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	a6 = L
w:
	c = a6
	e = ak
	f = al
b:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 2) != 0 {
		goto x
	}
	B = v
y:
	c1 = m.G1
	if c1 == 0 {
		goto z
	}
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	V = B
C:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
	an = V
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	a7 = an
G:
	c9 = m.G1
	if c9 == 0 {
		goto H
	}
	E = a7
	F = d
I:
	da = m.G1
	if E != 0 {
		goto J
	}
	a9 = 1
K:
	if a9 != 0 {
		goto L
	}
	af = g
M:
	de = m.G1
	if de == 0 {
		goto N
	}
	W = E
	G = F
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(h == 5) != 0 {
		goto P
	}
	ao = e
Q:
	dj = m.G1
	if dj == 0 {
		goto R
	}
	X = W
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(h == 6) != 0 {
		goto T
	}
	bc = G
U:
	bd = X
	ap = ao
	bF = af
	aq = bc
V:
	do = m.G1
	if do == 0 {
		goto W
	}
	bf = bd
	bG = bF
X:
	ar = bf
	as = aq
	at = ap
	ag = bG
Y:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(h == 7) != 0 {
		goto Z
	}
	bq = ar
aa:
	ay = bq
	br = as
	bs = at
	bH = ag
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
	bt = ay
	az = br
	aA = c
	aB = bs
	ad = f
	aJ = bH
ad:
	d2 = m.G1
	if d2 == 0 {
		goto ae
	}
	ae = bt
af:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	d7 = m.G1
	if d7 == 0 {
		goto ai
	}
	bu = ae
	bv = az
	bw = aA
	bx = aB
	by = ad
	bI = aJ
aj:
	d8 = m.G1
	if d8 == 0 {
		goto ak
	}
	aC = bu
al:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(h == 9) != 0 {
		goto am
	}
an:
	eF = m.G1
	if eF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 36
	bN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	bP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+24))
	eP = *(*float64)(unsafe.Add(a, uint32(r)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	v = bO
	H = bU
	d = bP
	I = bQ
	aK = bR
	aL = bS
	aM = bT
	g = eP
	goto j
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = o
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = q
	*(*float64)(unsafe.Add(a, uint32(u)+28)) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 36
	m.StepsLeft = b
	return 0
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	h = b1
	goto l
m:
	b3 = m.G0
	aN = b3 - 16
	m.G0 = aN
	b4 = *(*int32)(unsafe.Add(a, _consts[69]))
	ah = 0
	y = base.B2i32(b4 != d)
	q = aN
	goto n
o:
	if y != 0 {
		aP = I
		w = ah
		goto s
	}
	J = 17999076
	goto p
q:
	m.StepsLeft = b - 1
	b7 = Fn5127(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		i = v
		j = d
		k = I
		l = J
		n = y
		p = g
		o = 0
		goto a
	}
	ai = b7
	goto r
t:
	if d == 0 {
		goto ap
	}
	aQ = 0
	aR = base.B2i32(d&3 == aQ)
	if aR == aQ {
		goto aq
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = base.B2i32(cb&31 == 12)
	if aS == 0 {
		goto ar
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+16)))
	z = cc & -2
	aj = z
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj == 17999012 {
		goto at
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aT != 0 {
		aj = aT
		goto as
	}
	c = 0
	e = w
	f = z
	goto b
ap:
	c = 0
	e = w
	f = y
	goto b
aq:
	c = 0
	e = w
	f = aR
	goto b
ar:
	c = 0
	e = w
	f = aS
	goto b
at:
	K = *(*int32)(unsafe.Add(a, uint32(d+20)))
	if K == 0 {
		bt = v
		az = d
		aA = K
		aB = w
		ad = z
		aJ = g
		goto ad
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z+56)))
	aV = base.B2i32(z != 17999112)
	if z != 17999112 {
		c = K
		e = aU
		f = aV
		goto b
	}
	L = K
	ak = aU
	al = aV
	goto u
v:
	am = 0
	ce = m.G1
	if ce == 2 {
		goto au
	}
	x = L
	O = d
	aW = am
	aX = am
av:
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	D = am
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
	P = aW
	s = aX
az:
	cx = m.G1
	if P != 0 {
		goto aA
	}
	aZ = 1
aB:
	if aZ == 0 {
		goto c
	}
	cy = m.G1
	a0 = 0
	if base.B2i32(cy == a0)|base.B2i32(D == a0) != 0 {
		goto aC
	}
	a1 = P
aD:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
	Q = a1
aF:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(D == 1) != 0 {
		goto aG
	}
	R = Q
aH:
	cG = m.G1
	if cG == 0 {
		goto aI
	}
aJ:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(D == 2) != 0 {
		goto aK
	}
	A = R
aL:
	cK = m.G1
	if cK == 0 {
		goto aM
	}
aN:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(D == 3) != 0 {
		goto aO
	}
c:
	cN = m.G1
	if cN == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a5 = 1
	cX = m.G1
	if cX == a5 {
		i = v
		j = d
		k = L
		l = ak
		n = al
		p = g
		o = a5
		goto a
	}
	a6 = a4
	goto w
au:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 16
	ci = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(N)))
	ck = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(N)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(N)+4))
	x = cj
	O = cm
	aW = ck
	aX = cl
	goto av
d:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = T
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(U))) = x
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = s
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a4 = 0
	goto f
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	D = ct
	goto ax
ay:
	cv = m.G0
	aY = cv - 32
	m.G0 = aY
	cw = *(*int32)(unsafe.Add(a, uint32(x+2500)))
	P = cw
	s = aY
	goto az
aA:
	aZ = cx
	goto aB
aC:
	m.StepsLeft = b - 1
	cz = Fn5129(m, s, 16, x)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		S = P
		T = 0
		goto d
	}
	a1 = cz
	goto aD
aE:
	cC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(cC) <= 1 {
		goto aQ
	}
	a2 = 4
aR:
	Q = a2
	goto aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	a2 = 5
	goto aR
aG:
	m.StepsLeft = b - 1
	cE = Fn1626(m, s, Q, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cF = m.G1
	if cF == a3 {
		S = Q
		T = a3
		goto d
	}
	R = cE
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn8191(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cI = Fn5130(m, 17999076, x, R)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		S = R
		T = 2
		goto d
	}
	A = cI
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(x))) = A
	if O == 0 {
		goto c
	}
	if A == 0 {
		goto c
	}
	if A&3 != 0 {
		goto c
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2819(m, O, A)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		S = A
		T = 3
		goto d
	}
	goto c
aP:
	m.G0 = s + 32
	a4 = x
	goto f
x:
	m.StepsLeft = b - 1
	cZ = Fn5160(m, v, H, d, e, c)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = v
		j = d
		k = c
		l = e
		n = f
		p = g
		o = 2
		goto a
	}
	B = cZ
	goto y
z:
	switch B {
	case 0:
		bu = B
		bv = d
		bw = c
		bx = e
		by = f
		bI = g
		goto aj
	default:
		ay = B
		br = d
		bs = e
		bH = g
		goto ab
	case 2:
	}
	goto A
B:
	if c != 0 {
		a7 = B
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	V = q + 8
	goto C
D:
	m.StepsLeft = b - 1
	c4 = Fn5131(m, d, V, 8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = V
		j = d
		k = c
		l = e
		n = f
		p = g
		o = 3
		goto a
	}
	an = c4
	goto E
F:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bd = an
	ap = c7
	bF = g
	aq = c8
	goto V
H:
	a8 = *(*int32)(unsafe.Add(a, uint32(e+24)))
	E = base.B2i32(a8 == 0)
	F = a8
	goto I
J:
	a9 = da
	goto K
L:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 4) != 0 {
		goto aS
	}
	aH = g
aT:
	dd = m.G1
	if dd == 0 {
		ar = E
		as = F
		at = e
		ag = aH
		goto Y
	}
	af = aH
	goto M
aS:
	ba = 1
	m.StepsLeft = b - 1
	eQ = m.T0[F].(func(*base.Module, int32, int32) float64)(m, c, ba)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == ba {
		i = E
		j = F
		k = c
		l = e
		n = f
		p = g
		o = 4
		goto a
	}
	aH = eQ
	goto aT
N:
	bb = e + 16
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	W = df
	G = bb
	goto O
P:
	m.StepsLeft = b - 1
	dh = m.T0[W].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		i = W
		j = G
		k = c
		l = e
		n = f
		p = af
		o = 5
		goto a
	}
	ao = dh
	goto Q
R:
	dk = *(*int32)(unsafe.Add(a, uint32(G)))
	X = dk
	goto S
T:
	m.StepsLeft = b - 1
	dm = m.T0[X].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = X
		j = G
		k = c
		l = ao
		n = f
		p = af
		o = 6
		goto a
	}
	bc = dm
	goto U
W:
	be = int32(uint32(aq) >> 6)
	bf = be
	bG = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(int32(uint32(ap)>>5)), float64(6.7108864e+07)), base.F64_convert_i32_u(be)), float64(1.1102230246251565e-16))
	goto X
Z:
	Y = 0
	dq = m.G1
	if dq == 2 {
		goto aU
	}
	aI = ag
	bg = Y
	bh = Y
	bi = Y
aV:
	dy = m.G1
	if dy == 2 {
		goto aW
	}
	au = Y
aX:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	aa = bg
	ab = bh
	aw = bi
aZ:
	dI = m.G1
	bk = 0
	if base.B2i32(dI == bk)|base.B2i32(au == bk) != 0 {
		goto a0
	}
	t = aa
a1:
	dL = m.G1
	if dL == 0 {
		goto a2
	}
	ax = ab
a3:
	dM = m.G1
	if dM == 0 {
		goto a4
	}
a5:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(au == 1) != 0 {
		goto a6
	}
e:
	dQ = m.G1
	if dQ == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d0 = m.G1
	if d0 == 1 {
		i = ar
		j = as
		k = c
		l = at
		n = f
		p = ag
		o = 7
		goto a
	}
	bq = bp
	goto aa
aU:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(du)))
	eR = *(*float64)(unsafe.Add(a, uint32(Z)))
	dv = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aI = eR
	bg = dx
	bh = dv
	bi = dw
	goto aV
h:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = bo
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*float64)(unsafe.Add(a, uint32(ac))) = aI
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = aw
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 20
	bp = 0
	goto g
aW:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	au = dE
	goto aX
aY:
	dG = m.G0
	av = dG - 16
	m.G0 = av
	bj = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dH = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = bj
	ab = dH
	aw = av
	goto aZ
a0:
	m.StepsLeft = b - 1
	dJ = Fn2814(m, aa, ab, 4, 20)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		bm = aa
		bn = ab
		bo = 0
		goto h
	}
	t = dJ
	goto a1
a2:
	*(*float64)(unsafe.Add(a, uint32(t+12))) = aI
	ax = base.B2i32(t == 0)
	goto a3
a4:
	if ax != 0 {
		goto e
	}
	if t&3 != 0 {
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if dN&8 != 0 {
		goto e
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn6784(m, t)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dP = m.G1
	if dP == bl {
		bm = t
		bn = ax
		bo = bl
		goto h
	}
	goto e
a7:
	m.G0 = aw + 16
	bp = t
	goto g
ac:
	m.G0 = q + 16
	m.StepsLeft = b
	return ay
ae:
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	d4 = *(*int32)(unsafe.Add(a, _consts[31]))
	ae = d4
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16808172, q)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = ae
		j = az
		k = aA
		l = aB
		n = ad
		p = aJ
		o = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	d9 = *(*int32)(unsafe.Add(a, uint32(H)))
	aC = d9
	goto al
am:
	bz = 0
	eb = m.G1
	if eb == 2 {
		goto a8
	}
	aD = aC
	bB = bz
a9:
	ei = m.G1
	if ei == 2 {
		goto ba
	}
	bC = bz
bb:
	ep = m.G1
	if ep == 0 {
		goto bc
	}
	aF = aD
	aG = bB
bd:
	es = m.G1
	bD = 0
	if base.B2i32(es == bD)|base.B2i32(bC == bD) != 0 {
		goto be
	}
bf:
	eu = m.G1
	if eu == 0 {
		goto bg
	}
bh:
	eE = m.G1
	if eE == 1 {
		i = aC
		j = bv
		k = bw
		l = bx
		n = by
		p = bI
		o = 9
		goto a
	}
	goto an
a8:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bA)))
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	aD = eg
	bB = eh
	goto a9
bi:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aF
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = aG
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	goto bh
ba:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bC = eo
	goto bb
bc:
	eq = m.G0
	aE = eq - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	er = *(*int32)(unsafe.Add(a, _consts[31]))
	aF = er
	aG = aE
	goto bd
be:
	m.StepsLeft = b - 1
	Fn2345(m, aF, 16960341, aG)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5309(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cr, cs, ct, cu, cv, t, cw, cx, cy, cz, cA, cB, cC, c, a7 int32
	var a8, q, x, y, ar, cD, cE, cF, cG, cH, cI, cJ, f, cK, a9, ba int32
	var P, g, cL, bb, bc, cM, cN, cO, cP, cQ, bd, cR, cS, Q, be, cT int32
	var as, cU, cV, cW, cX, cY, cZ, c0, c1, bf, c2, c3, at, c4, bg, c5 int32
	var c6, au, c7, c8, c9, da, db, dc, bh, dd, de, df, bi, dg, e, dh int32
	var z, di, dj, dk, dl, dm, A, dn, do, dp, dq, dr, R, bj, bk, bl int32
	var bm, ds, dt, du, dv, dw, dx, dy, S, dz, dA, bn, bo, bp, av, dB int32
	var dC, B, C, D, T, dD, bq, U, dE, br, dF, dG, E, dH, bs, v int32
	var bt, dI, bu, V, dJ, dK, bv, dL, w, dM, aw, dN, bw, dO, dP, ax int32
	var dQ, dR, bx, dS, ay, az, aA, aB, dT, dU, dV, dW, dX, dY, F, dZ int32
	var d0, d1, by, bz, d2, G, d3, bA, d4, d5, d, d6, aC, bB, bC, d7 int32
	var d8, aD, aE, H, d9, bD, ea, aF, eb, ec, ed, ee, ef, bE, eg, eh int32
	var bF, bG, ei, ej, ek, el, em, en, eo, bH, ep, eq, W, er, aG, bI int32
	var es, et, aH, aI, X, eu, bJ, ev, ew, aJ, ex, bK, ey, ez, bL, Y int32
	var eA, eB, eC, eD, eE, eF, eG, bM, eH, eI, eJ, aK, eK, bN, p, eL int32
	var Z, eM, bO, eN, eO, aL, aa, eP, eQ, eR, eS, eT, eU, bP, eV, eW int32
	var aM, ab, eX, eY, eZ, e0, e1, e2, e3, aN, e4, bQ, e5, e6, aO, e7 int32
	var e8, bR, e9, bS, bT, fa, fb, fc, fd, fe, ff, bU, fg, fh, fi, fj int32
	var fk, ac, fl, fm, ad, fn, fo, fp, fq, fr, fs, bV, ft, fu, I, J int32
	var fv, fw, fx, fy, fz, fA, fB, aP, fC, bW, fD, bX, bY, fE, fF, aQ int32
	var fG, ae, fH, fI, aR, fJ, fK, bZ, fL, b0, fM, b1, b2, b3, fN, fO int32
	var fP, fQ, fR, fS, b4, fT, fU, fV, aS, fW, b5, b6, fX, af, b7, fY int32
	var fZ, b8, f0, ag, r, f1, f2, f3, b9, f4, aT, f5, ca, f6, f7, cb int32
	var f8, K, f9, ga, L, aU, gb, gc, cc, cd, ah, gd, ai, ge, aj, gf int32
	var ce, cf, gg, ak, N, gh, al, gi, cg, gj, gk, gl, gm, gn, aV, gp int32
	var gq, gr, aW, O, aX, gs, gt, gu, gv, gw, gx, gy, aY, gz, gA, am int32
	var gB, ch, ci, gC, gD, aZ, gE, gF, a0, gG, gH, cj, gI, gJ, ck, cl int32
	var cm, gK, gL, gM, gN, gO, gP, a1, gQ, gR, gS, gT, an, gU, cn, co int32
	var a2, gV, cp, gW, gX, cq, a3, a4, a5, gY, ao, ap, aq, gZ, g0, a6 int32
	var g1, g2, g3, h, i, j, k, l, n, o, g4, g5, g6, g7, g8, g9 int32
	var u, ha, hb, hc int32
	_, _ = e8, gH
	s = 0
	cr = m.G1
	if cr == 2 {
		goto r
	}
	c = l0
	a7 = s
	a8 = s
	q = s
	x = s
	y = s
	ar = s
s:
	cD = m.G1
	if cD == 2 {
		goto t
	}
	f = s
u:
	cK = m.G1
	if cK == 0 {
		goto v
	}
	P = a7
	g = a8
w:
	cL = m.G1
	bb = 0
	if base.B2i32(cL == bb)|base.B2i32(f == bb) != 0 {
		goto x
	}
	e = ar
y:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	G = P
A:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	d = x
C:
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	H = y
E:
	d9 = m.G1
	if H != 0 {
		goto F
	}
	bD = 1
G:
	if bD != 0 {
		goto H
	}
	p = H
I:
	eL = m.G1
	if eL != 0 {
		goto J
	}
	Z = base.B2i32(c == 0)
K:
	eM = m.G1
	if eM == 0 {
		goto L
	}
	aa = Z
M:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
O:
	fk = m.G1
	if fk == 0 {
		b6 = aa
		goto P
	}
	ac = aa
b:
	fl = m.G1
	if fl == 0 {
		goto Q
	}
	ad = ac
R:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 5) != 0 {
		goto S
	}
	b5 = ad
T:
	b6 = b5
P:
	fX = m.G1
	if fX == 0 {
		goto U
	}
	ag = b6
	r = q
V:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	f3 = m.G1
	if f3 == 0 {
		goto Y
	}
	aT = ag
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
	cb = aT
ab:
	f8 = m.G1
	if f8 != 0 {
		goto ac
	}
	K = base.B2i32(c == 0)
ad:
	f9 = m.G1
	if f9 == 0 {
		goto ae
	}
	ak = K
	N = r
af:
	gh = m.G1
	if gh == 0 {
		goto ag
	}
	al = ak
ah:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(f == 8) != 0 {
		goto ai
	}
aj:
	an = al
ak:
	gU = m.G1
	if gU == 0 {
		goto al
	}
	a2 = c
am:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
	cq = a2
ao:
	a3 = cq
	a4 = an
	a5 = N
h:
	gY = m.G1
	if gY == 0 {
		goto ap
	}
	ao = a3
	ap = a4
	aq = a5
c:
	gZ = m.G1
	if gZ == 0 {
		goto aq
	}
	a6 = ao
ar:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 10) != 0 {
		goto as
	}
at:
	g3 = m.G1
	if g3 == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 28
	cv = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(t)))
	cx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cw
	a7 = cC
	a8 = cx
	q = cy
	x = cz
	y = cA
	ar = cB
	goto s
a:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = o
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = n
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 28
	m.StepsLeft = b
	return 0
t:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	f = cJ
	goto u
v:
	a9 = m.G0
	ba = a9 - 16
	m.G0 = ba
	P = a9
	g = ba
	goto w
x:
	bc = 0
	cM = m.G1
	if cM == 2 {
		goto av
	}
	Q = c
	be = bc
aw:
	cT = m.G1
	if cT != 0 {
		goto ax
	}
	as = 0
ay:
	cU = m.G1
	cV = m.G1
	if cV == 2 {
		goto az
	}
	bf = bc
aA:
	if base.B2i32(cU == 0)|base.B2i32(bf == 0) != 0 {
		goto aB
	}
	at = Q
aC:
	c4 = m.G1
	if c4 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dg = m.G1
	if dg == 1 {
		h = c
		i = P
		j = q
		k = x
		l = y
		n = ar
		o = 0
		goto a
	}
	e = bi
	goto y
aE:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = Q
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = as
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 8
	bi = 0
	goto i
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(bd)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	Q = cR
	be = cS
	goto aw
ax:
	as = be
	goto ay
az:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	bf = c1
	goto aA
aB:
	m.StepsLeft = b - 1
	c2 = Fn1919(m, Q)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aE
	}
	at = c2
	goto aC
aD:
	if at < 0 {
		au = as
		goto j
	}
	bg = at & 16777215
	c5 = *(*int32)(unsafe.Add(a, _consts[19]))
	if c5 <= bg {
		au = 0
		goto j
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bg<<4)+uint32(_consts[20])))
	au = c6
j:
	bi = au
	goto i
z:
	z = 0
	di = m.G1
	if di == 2 {
		goto aF
	}
	R = 1
	bj = z
	bk = z
	bl = z
	bm = z
aG:
	ds = m.G1
	if ds == 2 {
		goto aH
	}
	S = z
aI:
	dz = m.G1
	if dz == 0 {
		goto aJ
	}
	B = bj
	C = bk
	D = bl
	T = bm
aK:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	U = R
aM:
	dE = m.G1
	br = 0
	if base.B2i32(dE == br)|base.B2i32(S == br) != 0 {
		goto aN
	}
	E = B
aO:
	dH = m.G1
	if dH == 0 {
		goto aP
	}
	v = U
	bt = E
aQ:
	dI = m.G1
	if dI == 0 {
		goto aR
	}
	V = bt
aS:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(S == 1) != 0 {
		goto aT
	}
	w = V
aU:
	dM = m.G1
	if dM == 0 {
		goto aV
	}
	aw = C
aW:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(S == 2) != 0 {
		goto aX
	}
	ax = v
aY:
	dQ = m.G1
	if dQ == 0 {
		goto aZ
	}
a0:
	bx = w
a1:
	dS = m.G1
	if dS == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bz = 1
	d2 = m.G1
	if d2 == bz {
		h = c
		i = P
		j = q
		k = x
		l = y
		n = e
		o = bz
		goto a
	}
	G = by
	goto A
aF:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	do = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	R = dn
	bj = dr
	bk = do
	bl = dp
	bm = dq
	goto aG
d:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ay
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = T
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 20
	by = 0
	goto k
aH:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	S = dy
	goto aI
aJ:
	dA = m.G0
	bn = dA - 16
	m.G0 = bn
	bo = R + 17
	bp = 24
	if uint32(bp) < uint32(bo) {
		goto a3
	}
	av = bp
a4:
	m.StepsLeft = b - 1
	dB = Fn2931(m, av)
	a = m.M
	b = m.StepsLeft
	dC = *(*int32)(unsafe.Add(a, _consts[4]))
	B = base.B2i32(dB == 0)
	C = av
	D = bn
	T = dC
	goto aK
a3:
	av = bo
	goto a4
aL:
	if B != 0 {
		v = R
		bt = B
		goto aQ
	}
	bq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = bq
	U = bq
	goto aM
aN:
	m.StepsLeft = b - 1
	dF = Fn2814(m, U, T, 5, C)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		ay = U
		az = B
		aA = C
		aB = 0
		goto d
	}
	E = dF
	goto aO
aP:
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(E+16))) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(E+12))) = bs
	bx = E
	goto a1
aR:
	bu = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bu
	V = bu
	goto aS
aT:
	m.StepsLeft = b - 1
	dK = Fn2814(m, V, T, 8197, 24)
	a = m.M
	b = m.StepsLeft
	bv = 1
	dL = m.G1
	if dL == bv {
		ay = v
		az = V
		aA = C
		aB = bv
		goto d
	}
	w = dK
	goto aU
aV:
	*(*int32)(unsafe.Add(a, uint32(w+20))) = v
	*(*int64)(unsafe.Add(a, uint32(w+12))) = 0
	aw = w + 16
	goto aW
aX:
	bw = 1
	m.StepsLeft = b - 1
	dO = Fn2969(m, v, bw)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == bw {
		ay = v
		az = w
		aA = aw
		aB = 2
		goto d
	}
	ax = dO
	goto aY
aZ:
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	dR = 0
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(dR)
	goto a0
a2:
	m.G0 = D + 16
	by = bx
	goto k
B:
	bA = 1
	m.StepsLeft = b - 1
	d4 = Fn5919(m, G, 16923300, bA)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == bA {
		h = c
		i = G
		j = q
		k = x
		l = y
		n = e
		o = 2
		goto a
	}
	d = d4
	goto C
D:
	aC = *(*int32)(unsafe.Add(a, _consts[70]))
	if aC != 0 {
		aE = aC
		goto l
	}
	bB = *(*int32)(unsafe.Add(a, _consts[71]))
	if bB < 0 {
		aE = aC
		goto l
	}
	bC = bB & 16777215
	d7 = *(*int32)(unsafe.Add(a, _consts[19]))
	if bC < d7 {
		goto a5
	}
	aD = 0
a6:
	*(*int32)(unsafe.Add(a, _consts[70])) = aD
	aE = aD
l:
	H = aE
	goto E
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[20])))
	aD = d8
	goto a6
F:
	bD = d9
	goto G
H:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 3) != 0 {
		goto a7
	}
	bN = H
a8:
	p = bN
	goto I
a7:
	aF = 0
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	bF = aF
	bG = aF
ba:
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	bH = aF
bc:
	ep = m.G1
	if ep == 0 {
		goto bd
	}
	W = bG
be:
	er = m.G1
	if er == 0 {
		goto bf
	}
	aI = bF
	X = W
bg:
	eu = m.G1
	bJ = 0
	if base.B2i32(eu == bJ)|base.B2i32(bH == bJ) != 0 {
		goto bh
	}
	aJ = aI
bi:
	ex = m.G1
	if ex == 0 {
		goto bj
	}
	bL = X
bk:
	Y = bL
e:
	eA = m.G1
	if eA == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eK = m.G1
	if eK == 1 {
		h = c
		i = G
		j = q
		k = d
		l = H
		n = e
		o = 3
		goto a
	}
	bN = aK
	goto a8
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bE)))
	eh = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	bF = eh
	bG = eg
	goto ba
bm:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = X
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aI
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	aK = 0
	goto f
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bH = eo
	goto bc
bd:
	eq = *(*int32)(unsafe.Add(a, _consts[72]))
	W = eq
	goto be
bf:
	if W != 0 {
		Y = W
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, _consts[73]))
	if !(0 <= aG) {
		aI = aG
		X = 0
		goto bg
	}
	bI = aG & 16777215
	es = *(*int32)(unsafe.Add(a, _consts[19]))
	if bI < es {
		goto bn
	}
	aH = 0
bo:
	*(*int32)(unsafe.Add(a, _consts[72])) = aH
	aK = aH
	goto f
bn:
	et = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[20])))
	aH = et
	goto bo
bh:
	m.StepsLeft = b - 1
	ev = Fn1965(m)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bm
	}
	aJ = ev
	goto bi
bj:
	if aJ < 0 {
		Y = X
		goto e
	}
	bK = aJ & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[19]))
	if ey <= bK {
		Y = 0
		goto e
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[20])))
	bL = ez
	goto bk
bl:
	aK = Y
	goto f
J:
	Z = G
	goto K
L:
	if Z != 0 {
		ac = Z
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e+12)))
	eN = base.B2i32(bO != 1)
	if bO != 1 {
		ac = eN
		goto b
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	aL = eO & 1
	if aL != 0 {
		ac = aL
		goto b
	}
	aa = aL
	goto M
N:
	eQ = m.G1
	if eQ == 2 {
		goto bp
	}
	aM = d
	ab = c
bq:
	eX = m.G1
	if eX == 2 {
		goto br
	}
	aN = 0
bs:
	e4 = m.G1
	bQ = 0
	if base.B2i32(e4 == bQ)|base.B2i32(aN == bQ) != 0 {
		goto bt
	}
	aO = ab
bu:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(aN == 1) != 0 {
		goto bv
	}
m:
	fj = m.G1
	if fj == 1 {
		h = c
		i = aa
		j = q
		k = d
		l = p
		n = e
		o = 4
		goto a
	}
	goto O
bp:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 8
	eU = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(bP)))
	eW = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	aM = eV
	ab = eW
	goto bq
n:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = bT
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aM
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = bS
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 8
	goto m
br:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	aN = e3
	goto bs
bt:
	m.StepsLeft = b - 1
	e5 = Fn1919(m, ab)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		bS = ab
		bT = 0
		goto n
	}
	aO = e5
	goto bu
bv:
	m.StepsLeft = b - 1
	e8 = Fn1948(m, aM, aO)
	a = m.M
	b = m.StepsLeft
	bR = 1
	e9 = m.G1
	if e9 == bR {
		bS = aO
		bT = bR
		goto n
	}
	goto m
Q:
	fm = *(*int32)(unsafe.Add(a, _consts[59]))
	ad = fm
	goto R
S:
	fo = m.G1
	if fo == 2 {
		goto bw
	}
	I = d
	J = ad
bx:
	fv = m.G1
	if fv == 2 {
		goto by
	}
	aP = 0
bz:
	fC = m.G1
	if J != 0 {
		goto bA
	}
	bW = 1
bB:
	if bW != 0 {
		goto bC
	}
	ae = I
bD:
	fH = m.G1
	if fH == 0 {
		goto bE
	}
	aR = J
bF:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(aP == 1) != 0 {
		goto bG
	}
	b0 = ae
bH:
	fM = m.G1
	if fM == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fW = m.G1
	if fW == 1 {
		h = c
		i = ad
		j = q
		k = d
		l = p
		n = e
		o = 5
		goto a
	}
	b5 = aS
	goto T
bw:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 8
	fs = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(fs)))
	ft = *(*int32)(unsafe.Add(a, uint32(bV)))
	fu = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	I = ft
	J = fu
	goto bx
o:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = b3
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b1
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b2
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 8
	aS = 0
	goto g
by:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	aP = fB
	goto bz
bA:
	bW = fC
	goto bB
bC:
	fD = m.G1
	bX = 0
	if base.B2i32(fD == bX)|base.B2i32(aP == bX) != 0 {
		goto bJ
	}
	aQ = I
bK:
	fG = m.G1
	if fG == 0 {
		goto bL
	}
	ae = aQ
	goto bD
bJ:
	bY = 0
	m.StepsLeft = b - 1
	fE = Fn1948(m, I, bY)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		b1 = I
		b2 = J
		b3 = bY
		goto o
	}
	aQ = fE
	goto bK
bL:
	aS = aQ
	goto g
bE:
	fI = *(*int32)(unsafe.Add(a, uint32(J+68)))
	aR = fI & 16777215
	goto bF
bG:
	m.StepsLeft = b - 1
	fK = Fn1948(m, ae, aR)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	fL = m.G1
	if fL == bZ {
		b1 = ae
		b2 = aR
		b3 = bZ
		goto o
	}
	b0 = fK
	goto bH
bI:
	aS = b0
	goto g
U:
	af = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = af
	b7 = af + 16
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if fY&32 != 0 {
		goto bM
	}
	b8 = b7
bN:
	f0 = *(*int32)(unsafe.Add(a, uint32(af+12)))
	ag = f0
	r = b8
	goto V
bM:
	fZ = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = fZ
	goto bN
W:
	m.StepsLeft = b - 1
	Fn5408(m, d, r, ag, e, p, 47)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		h = c
		i = ag
		j = r
		k = d
		l = p
		n = e
		o = 6
		goto a
	}
	goto X
Y:
	b9 = g + 12
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b9
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	aT = f4
	goto Z
aa:
	ca = 1
	m.StepsLeft = b - 1
	f6 = Fn5919(m, d, 16923300, ca)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == ca {
		h = c
		i = aT
		j = r
		k = d
		l = p
		n = e
		o = 7
		goto a
	}
	cb = f6
	goto ab
ac:
	K = cb
	goto ad
ae:
	if K != 0 {
		a3 = c
		a4 = K
		a5 = r
		goto h
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ga&2 == 0 {
		ao = c
		ap = K
		aq = r
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if L == 0 {
		ao = c
		ap = L
		aq = r
		goto c
	}
	aU = L + 16
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(L)+1)))
	if gb&32 != 0 {
		goto bO
	}
	cc = aU
bP:
	if cc == 0 {
		ao = c
		ap = L
		aq = aU
		goto c
	}
	cd = 4
	ah = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if ah&cd != 0 {
		goto bQ
	}
	ai = g + cd
bR:
	if ah&1 != 0 {
		goto bS
	}
	aj = ai
bT:
	if ah&2 != 0 {
		goto bU
	}
	ce = aj
bV:
	cf = 0
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cf)
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ak = base.B2i32(gg == cf)
	N = ah
	goto af
bO:
	gc = *(*int32)(unsafe.Add(a, uint32(aU)))
	cc = gc
	goto bP
bQ:
	gd = 109
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(gd)
	ai = g + 5
	goto bR
bS:
	ge = 105
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ge)
	aj = ai + 1
	goto bT
bU:
	gf = 120
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(gf)
	ce = aj + 1
	goto bV
ag:
	if ak != 0 {
		an = ak
		goto ak
	}
	al = g + 4
	goto ah
ai:
	cg = 0
	gj = m.G1
	if gj == 2 {
		goto bW
	}
	aW = d
	O = al
	aX = cg
bX:
	gs = m.G1
	if gs == 2 {
		goto bY
	}
	aY = cg
bZ:
	gz = m.G1
	if gz == 0 {
		goto b0
	}
	am = aW
b1:
	gB = m.G1
	ch = 0
	if base.B2i32(gB == ch)|base.B2i32(aY == ch) != 0 {
		goto b2
	}
b3:
	gD = m.G1
	if gD == 0 {
		goto b4
	}
	aZ = am
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
	a0 = aX
b7:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(aY == 1) != 0 {
		goto b8
	}
b9:
	gJ = m.G1
	if gJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gT = m.G1
	if gT == 1 {
		h = c
		i = al
		j = N
		k = d
		l = p
		n = e
		o = 8
		goto a
	}
	goto aj
bW:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(aV)))
	gq = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = gp
	O = gq
	aX = gr
	goto bX
q:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cm
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = ck
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = cl
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 12
	goto p
bY:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	aY = gy
	goto bZ
b0:
	if O != 0 {
		aZ = aW
		goto b5
	}
	gA = *(*int32)(unsafe.Add(a, _consts[31]))
	am = gA
	goto b1
b2:
	ci = 0
	m.StepsLeft = b - 1
	Fn2345(m, am, 16831967, ci)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		ck = am
		cl = aX
		cm = ci
		goto q
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.StepsLeft = b - 1
	gF = Fn8202(m, O)
	a = m.M
	b = m.StepsLeft
	a0 = gF
	goto b7
b8:
	m.StepsLeft = b - 1
	gH = Fn5919(m, aZ, O, a0)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gI = m.G1
	if gI == cj {
		ck = aZ
		cl = a0
		cm = cj
		goto q
	}
	goto b9
al:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	co = base.B2i32(cn&4 == 0)
	if cn&4 == 0 {
		a3 = co
		a4 = an
		a5 = N
		goto h
	}
	a2 = co
	goto am
an:
	cp = 1
	m.StepsLeft = b - 1
	gW = Fn5919(m, d, 16833425, cp)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == cp {
		h = a2
		i = an
		j = N
		k = d
		l = p
		n = e
		o = 9
		goto a
	}
	cq = gW
	goto ao
ap:
	m.G0 = g + 16
	m.StepsLeft = b
	return d
aq:
	g0 = *(*int32)(unsafe.Add(a, _consts[50]))
	a6 = g0
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, a6, 16821794, 0)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		h = a6
		i = ap
		j = aq
		k = d
		l = p
		n = e
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, aI, aJ, aK, aL, aM, d, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, b, e, u, O, P, Q, R, S, T, U, V int32
	var W, X, Y, a1, a2, a3, a4, a5, a6, a7, Z, a8, a9, aa, ba, ab int32
	var bb, o, v, ac, bc, ad, ae, bd, be, bf, af, ag, ah, ai, aj, p int32
	var w, x, y, z, A, ak, B, h, al, am, an, bg, bh, bi, ao, bj int32
	var C, ap, bk, q, r, n, l, j, bl, aq, bm, ar, bn, bo, as, at int32
	var i, bp, au, s, bq, br, D, bs, av, aw, ax, E, F, G, H, bt int32
	var t, I, bu, ay, k, bv, bw, bx, by, az, J, aA, aB, aC, aD, bz int32
	var aE, bA, aF, bB, K, bC, aG, bD, aH, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, f, bM, bN, bO int32
	var L, N int64
	g = 0
	aI = m.G1
	if aI == 2 {
		goto e
	}
	b = l0
	e = l1
	u = l2
	O = g
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
	V = g
	W = g
	X = g
	Y = g
f:
	a1 = m.G1
	if a1 == 2 {
		goto g
	}
	Z = g
h:
	a8 = m.G1
	if a8 == 0 {
		goto i
	}
	o = O
	v = Q
	ac = R
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	ah = P
	ai = v
	aj = ac
	p = T
	w = U
	x = V
	y = W
	z = X
	A = Y
l:
	ak = u
	B = o
	h = ah
	al = ai
	am = aj
	an = S
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bg = m.G1
	if bg == 0 {
		goto n
	}
	q = ak
	r = B
	n = al
	l = am
	j = an
o:
	bl = m.G1
	if bl|l == 0 {
		goto p
	}
	bm = m.G1
	ar = 0
	if base.B2i32(bm == ar)|base.B2i32(Z == ar) != 0 {
		goto q
	}
	as = n
r:
	at = r
	i = as
s:
	bp = m.G1
	if bp == 0 {
		goto t
	}
	av = at
	aw = l
	ax = j
u:
	E = av
	F = i
	G = aw
	H = ax
b:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	ay = h
w:
	k = ay
a:
	bv = m.G1
	if bv == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
e:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 56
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
	aV = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b = aN
	e = a0
	u = aO
	O = aP
	P = aQ
	Q = aR
	R = aS
	S = aT
	T = aU
	U = aV
	V = aW
	W = aX
	X = aY
	Y = aZ
	goto f
z:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = 0
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = A
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 56
	m.StepsLeft = c
	return
g:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	Z = a7
	goto h
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if a9 != 0 {
		goto A
	}
B:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	m.StepsLeft = c
	return
C:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	o = aa
	v = base.B2i32(ab != bb)
	ac = ab
	goto j
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aa != 0 {
		goto C
	}
	goto B
k:
	if v != 0 {
		goto c
	}
	ad = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b+ad)))
	bd = *(*int32)(unsafe.Add(a, uint32(e+ad)))
	if ae != bd {
		goto c
	}
	be = base.B2i32(0 < o)
	if !(0 < o) {
		k = 0
		goto a
	}
	af = 33
	ag = 32
	ah = 0
	ai = be
	aj = ae
	p = b + ag
	w = u + 8
	x = b + af
	y = e + af
	z = e + ag
	A = e + 28
	goto l
c:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	m.StepsLeft = c
	return
n:
	bh = *(*int32)(unsafe.Add(a, uint32(A)))
	if bh <= h {
		k = h
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(h+z))))
	ao = h + p
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if bi != bj {
		k = h
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bk = *(*int32)(unsafe.Add(a, uint32(C+12)))
	q = ao
	r = C
	n = ap
	l = base.B2i32(ap != bk)
	j = B + p
	goto o
p:
	aq = 0
	if uint32(q) < uint32(j) {
		at = aq
		i = n
		goto s
	}
	E = aq
	F = n
	G = l
	H = j
	goto b
q:
	m.StepsLeft = c - 1
	bn = Fn5456(m, q, j, r)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto z
	}
	as = bn
	goto r
t:
	if i < 2 {
		goto D
	}
	au = h + x
	s = 0
E:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(h+y+s))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(s+au))))
	if bq != br {
		k = h
		goto a
	}
	D = s + 1
	bs = base.B2i32(i-1 != D)
	if i-1 != D {
		s = D
		goto E
	}
	av = i
	aw = bs
	ax = au
	goto u
D:
	E = i
	F = i
	G = l
	H = j
	goto b
v:
	t = E + h
	I = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bu = base.B2i32(t < I)
	if t < I {
		ak = bu
		B = I
		h = t
		al = F
		am = G
		an = H
		goto m
	}
	ay = t
	goto w
x:
	bw = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if bw == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if k < bx {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if by <= k {
		goto F
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = k
	az = 24
	J = *(*int32)(unsafe.Add(a, uint32(e+az)))
	aA = b + az
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 0 <= aB {
		goto G
	}
	aC = J
H:
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC
I:
	aD = 8
	bz = *(*int32)(unsafe.Add(a, uint32(e+aD)))
	aE = b + aD
	bA = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz & bA
	aF = 12
	bB = *(*int32)(unsafe.Add(a, uint32(e+aF)))
	K = b + aF
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = bB & bC
	aG = 16
	bD = *(*int32)(unsafe.Add(a, uint32(e+aG)))
	aH = b + aG
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bD | bE
	bF = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if bF == 0 {
		goto J
	}
K:
	goto y
G:
	if J < 0 {
		goto I
	}
	aC = aB | J
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	goto K
}
func Fn5677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bC, bD, bE, bF, bG, y, bH, bI, bJ, bK, bL, bM, ab, d, az int32
	var q, r, p, bN, bO, bP, bQ, bR, bS, bT, f, bU, aR, bV, bW, c int32
	var bX, bY, ac, bZ, b0, aS, b1, aA, b2, b3, G, aT, b4, b5, b6, b7 int32
	var aU, H, ad, b8, aV, aB, b9, aW, aX, ae, ca, aC, cb, cc, cd, ce int32
	var cf, I, cg, ch, ci, cj, ck, aD, aE, af, aY, aZ, cl, cm, cn, co int32
	var cp, cq, cr, a0, cs, ct, aF, a1, cu, cv, cw, aG, aH, cx, a2, cy int32
	var cz, a3, cA, cB, cC, cD, cE, cF, cG, J, cH, cI, cJ, a4, cK, e int32
	var cL, a5, cM, a6, cN, a7, ag, z, cO, cP, cQ, K, cR, cS, a8, a9 int32
	var aI, s, t, cT, ah, aJ, aK, cU, cV, cW, ba, cX, bb, cY, bc, cZ int32
	var L, c0, bd, c1, N, c2, c3, c4, c5, c6, ai, c7, c8, c9, da, g int32
	var be, O, aj, db, dc, dd, de, df, dg, dh, P, di, A, dj, aL, bf int32
	var bg, bh, ak, B, C, dk, aM, bi, dl, bj, dm, dn, do, bk, dp, bl int32
	var dq, Q, dr, ds, dt, bm, du, dv, R, S, T, dw, dx, dy, bn, bo int32
	var bp, dz, dA, aN, dB, dC, dD, al, am, an, ao, ap, dE, dF, dG, dH int32
	var dI, dJ, aq, dK, dL, dM, bq, dN, br, ar, dO, dP, dQ, dR, bs, D int32
	var u, v, dS, bt, w, x, dT, bu, bv, aO, U, V, dU, as, aP, aQ int32
	var dV, dW, dX, bw, dY, bx, dZ, by, at, d0, d1, bz, bA, bB, d2, W int32
	var X, Y, Z, aa, d3, d4, d5, au, av, aw, ax, ay, d6, d7, d8, h int32
	var i, j, k, l, n, o, d9, ea, eb, ec, ed, ee, E, ef, eg, eh int32
	_ = dt
	F = 0
	bC = m.G1
	if bC == 2 {
		goto k
	}
	ab = l0
	d = l1
	az = F
	q = F
	r = F
	p = F
l:
	bN = m.G1
	if bN == 2 {
		goto m
	}
	f = F
n:
	bU = m.G1
	aR = 0
	if base.B2i32(bU == aR)|base.B2i32(f == aR) != 0 {
		goto o
	}
	c = ab
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	ac = az
r:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	aA = ac
t:
	b2 = m.G1
	b3 = m.G1
	if b3 != 0 {
		goto u
	}
	G = base.B2i32(aA == 0)
v:
	if G != 0 {
		goto w
	}
	aT = 1
x:
	if aT != 0 {
		goto y
	}
z:
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	ae = G
B:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	e = q
D:
	cL = m.G1
	if cL == 0 {
		goto E
	}
	ag = ae
	z = r
F:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	K = ag
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	aI = K
	s = z
	t = p
J:
	cT = m.G1
	if cT == 0 {
		goto K
	}
	aK = aI
L:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cW = m.G1
	if cW == 0 {
		goto O
	}
	ba = aK
P:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	L = ba
R:
	c0 = m.G1
	if L != 0 {
		goto S
	}
	bd = 1
T:
	if bd != 0 {
		goto U
	}
	ar = L
V:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 7) != 0 {
		goto W
	}
X:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 8) != 0 {
		goto Y
	}
Z:
	bs = ar
	D = e
	u = s
	v = t
aa:
	dS = m.G1
	if dS == 0 {
		goto ab
	}
	w = d
	x = bs
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	aO = w
	U = x
	V = D
ae:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	aQ = aO
ag:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 9) != 0 {
		goto ah
	}
ai:
	dX = m.G1
	if dX == 0 {
		goto aj
	}
	bw = aQ
ak:
	dY = m.G1
	if dY == 0 {
		goto al
	}
	at = bw
am:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 10) != 0 {
		goto an
	}
ao:
	bz = at
	bA = U
	bB = V
ap:
	d2 = m.G1
	if d2 == 0 {
		goto aq
	}
	W = bz
	X = bA
	Y = bB
	Z = u
	aa = v
d:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 11) != 0 {
		goto ar
	}
as:
	d5 = m.G1
	if d5 == 0 {
		goto at
	}
	au = W
	av = X
	aw = Y
	ax = Z
	ay = aa
e:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 12) != 0 {
		goto au
	}
av:
	d8 = m.G1
	if d8 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ab = bH
	d = bM
	az = bI
	q = bJ
	r = bK
	p = bL
	goto l
a:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = o
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(E))) = h
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = n
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 24
	m.StepsLeft = b
	return 0
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	f = bT
	goto n
o:
	m.StepsLeft = b - 1
	bV = Fn4420(m, ab)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		h = ab
		i = d
		j = az
		k = q
		l = r
		n = p
		o = 0
		goto a
	}
	c = bV
	goto p
q:
	bY = *(*int32)(unsafe.Add(a, _consts[74]))
	ac = bY
	goto r
s:
	m.StepsLeft = b - 1
	b0 = Fn4428(m, d, ac)
	a = m.M
	b = m.StepsLeft
	aS = 1
	b1 = m.G1
	if b1 == aS {
		h = c
		i = d
		j = ac
		k = q
		l = r
		n = p
		o = aS
		goto a
	}
	aA = b0
	goto t
u:
	G = aA
	goto v
w:
	aT = b2
	goto x
y:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 2) != 0 {
		goto ax
	}
ay:
	b6 = m.G1
	if b6 == 0 {
		bs = G
		D = q
		u = r
		v = p
		goto aa
	}
	goto z
ax:
	m.StepsLeft = b - 1
	Fn5658(m, d, 3420, c)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = c
		i = d
		j = G
		k = q
		l = r
		n = p
		o = 2
		goto a
	}
	goto ay
A:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	H = c + 4
b:
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad == 0 {
		goto az
	}
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if b8&8220 != 0 {
		goto aA
	}
	aW = ad
aB:
	aX = aW
aC:
	ae = aX
	goto B
g:
	switch c {
	case 0:
		H = 18652948
		goto b
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if c&1 != 0 {
		goto aF
	}
	aU = 18654428
aG:
	H = aU
	goto b
aE:
	H = 18652944
	goto b
aD:
	H = 18652940
	goto b
aF:
	aU = 18652876
	goto aG
az:
	aX = 0
	goto aC
aA:
	aV = ad
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if b9&8220 != 0 {
		aV = aB
		goto aH
	}
	aW = aB
	goto aB
C:
	aC = 0
	cb = m.G1
	if cb == 2 {
		goto aI
	}
	aD = ae
	aE = 24
	af = 18004156
	aY = aC
	aZ = aC
aJ:
	cl = m.G1
	if cl == 2 {
		goto aK
	}
	a0 = aC
aL:
	cs = m.G1
	if cs == 0 {
		goto aM
	}
	aG = aY
	aH = aZ
aN:
	cx = m.G1
	a2 = 0
	if base.B2i32(cx == a2)|base.B2i32(a0 == a2) != 0 {
		goto aO
	}
	a3 = af
aP:
	cA = m.G1
	if cA == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cK = m.G1
	if cK == 1 {
		h = c
		i = d
		j = ae
		k = q
		l = r
		n = p
		o = 3
		goto a
	}
	e = a4
	goto D
aI:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 20
	cf = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(I)))
	ch = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aD = cg
	aE = ch
	af = ci
	aY = ck
	aZ = cj
	goto aJ
aR:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = 0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aD
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aG
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	a4 = 0
	goto h
aK:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a0 = cr
	goto aL
aM:
	ct = m.G0
	aF = ct - 16
	m.G0 = aF
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = a1
	cu = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	aG = cw
	aH = aF
	goto aN
aO:
	m.StepsLeft = b - 1
	cy = Fn2826(m, aG, aD, aE, af)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		goto aR
	}
	a3 = cy
	goto aP
aQ:
	m.G0 = aH + 16
	a4 = a3
	goto h
E:
	a5 = e + 20
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	a6 = cM & 1
	if a6 != 0 {
		goto aS
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = cN
aT:
	ag = a7
	z = a6
	goto F
aS:
	a7 = a5
	goto aT
G:
	m.StepsLeft = b - 1
	cP = Fn5846(m, ag, 18004228, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		h = c
		i = d
		j = ag
		k = e
		l = z
		n = p
		o = 4
		goto a
	}
	K = cP
	goto H
I:
	if c == 0 {
		W = d
		X = K
		Y = e
		Z = z
		aa = p
		goto d
	}
	if c&3 != 0 {
		W = d
		X = K
		Y = e
		Z = z
		aa = p
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if cS&31 != 12 {
		W = d
		X = K
		Y = e
		Z = z
		aa = p
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a9 = a8 & -2
	aI = a9
	s = a9
	t = a8
	goto J
K:
	ah = aI
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 18004156 {
		ba = ah
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aJ != 0 {
		ah = aJ
		goto aU
	}
	aK = aJ
	goto L
M:
	m.StepsLeft = b - 1
	Fn2371(m, s, 18004156)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		h = c
		i = d
		j = aK
		k = e
		l = s
		n = t
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bb = c + 20
	if t&1 != 0 {
		goto aV
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = cY
aW:
	cZ = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	L = base.B2i32(cZ != 18004220)
	goto R
aV:
	bc = bb
	goto aW
S:
	bd = c0
	goto T
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 6) != 0 {
		goto aX
	}
	br = L
aY:
	ar = br
	goto V
aX:
	N = 0
	c2 = m.G1
	if c2 == 2 {
		goto aZ
	}
	g = e
	be = N
	O = N
	aj = N
a0:
	db = m.G1
	if db == 2 {
		goto a1
	}
	P = N
a2:
	di = m.G1
	if di != 0 {
		goto a3
	}
	A = base.B2i32(g == 0)
a4:
	dj = m.G1
	if dj == 0 {
		goto a5
	}
	bh = N
	ak = A
	B = O
	C = aj
a6:
	dk = m.G1
	if dk == 0 {
		goto a7
	}
a8:
	dl = m.G1
	bj = 0
	if base.B2i32(dl == bj)|base.B2i32(P == bj) != 0 {
		goto a9
	}
ba:
	dn = m.G1
	if dn == 0 {
		goto bb
	}
bc:
	do = m.G1
	if do == 0 {
		goto bd
	}
	Q = ak
be:
	dr = m.G1
	if dr == 0 {
		goto bf
	}
bg:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(P == 1) != 0 {
		goto bh
	}
i:
	dv = m.G1
	if dv == 0 {
		goto bi
	}
	R = Q
	S = B
	T = C
f:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(P == 2) != 0 {
		goto bj
	}
bk:
	dy = m.G1
	if dy == 0 {
		goto bl
	}
	bn = R
	bo = S
	bp = T
bm:
	dz = m.G1
	if dz == 0 {
		goto bn
	}
	aN = g
bo:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(P == 3) != 0 {
		goto bp
	}
bq:
	dD = m.G1
	if dD == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		h = c
		i = d
		j = L
		k = e
		l = s
		n = t
		o = 6
		goto a
	}
	br = bq
	goto aY
aZ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	g = c7
	be = c8
	O = da
	aj = c9
	goto a0
c:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = ap
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = al
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = an
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 16
	bq = 0
	goto j
a1:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	P = dh
	goto a2
a3:
	A = be
	goto a4
a5:
	if A != 0 {
		R = A
		S = O
		T = aj
		goto f
	}
	if g&3 != 0 {
		R = A
		S = O
		T = aj
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if aL&31 != 12 {
		R = A
		S = O
		T = aL
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+16)))
	bg = bf & -2
	bh = bg
	ak = bg
	B = bf
	C = aL
	goto a6
a7:
	aM = bh
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == 18004156 {
		goto bc
	}
	bi = *(*int32)(unsafe.Add(a, uint32(aM+52)))
	if bi != 0 {
		aM = bi
		goto bs
	}
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2371(m, ak, 18004156)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		al = g
		am = ak
		an = B
		ao = C
		ap = 0
		goto c
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	bk = g + 20
	if B&1 != 0 {
		goto bt
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = dp
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	Q = base.B2i32(dq == 18004220)
	goto be
bt:
	bl = bk
	goto bu
bf:
	if Q != 0 {
		goto i
	}
	if 33554432 <= uint32(C) {
		bn = Q
		bo = B
		bp = C
		goto bm
	}
	goto bg
bh:
	m.StepsLeft = b - 1
	dt = Fn5727(m, g, 18004220)
	a = m.M
	b = m.StepsLeft
	bm = 1
	du = m.G1
	if du == bm {
		al = g
		am = Q
		an = B
		ao = C
		ap = bm
		goto c
	}
	goto i
bi:
	bq = g
	goto j
bj:
	m.StepsLeft = b - 1
	Fn2372(m, g, 16793575)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		al = g
		am = R
		an = S
		ao = T
		ap = 2
		goto c
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	dA = *(*int32)(unsafe.Add(a, _consts[53]))
	aN = dA
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16828621, 0)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		al = aN
		am = bn
		an = bo
		ao = bp
		ap = 3
		goto c
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn5721(m, e, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		h = c
		i = d
		j = ar
		k = e
		l = s
		n = t
		o = 7
		goto a
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5658(m, e, 3420, c)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		h = c
		i = d
		j = ar
		k = e
		l = s
		n = t
		o = 8
		goto a
	}
	goto Z
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	w = bt
	x = base.B2i32(33554431 < uint32(bt))
	goto ac
ad:
	if x != 0 {
		bz = w
		bA = x
		bB = D
		goto ap
	}
	if c == 0 {
		au = w
		av = x
		aw = D
		ax = u
		ay = v
		goto e
	}
	if c&3 != 0 {
		au = w
		av = x
		aw = D
		ax = u
		ay = v
		goto e
	}
	if w&31 != 12 {
		au = w
		av = x
		aw = D
		ax = u
		ay = v
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bv = bu & -2
	aO = bv
	U = bv
	V = bu
	goto ae
af:
	as = aO
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 18004156 {
		bw = as
		goto ak
	}
	aP = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if aP != 0 {
		as = aP
		goto bv
	}
	aQ = aP
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2371(m, U, 18004156)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		h = c
		i = aQ
		j = U
		k = V
		l = u
		n = v
		o = 9
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	bx = c + 20
	if V&1 != 0 {
		goto bw
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dZ
bx:
	at = by
	goto am
bw:
	by = bx
	goto bx
an:
	m.StepsLeft = b - 1
	Fn5861(m, at)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		h = c
		i = at
		j = U
		k = V
		l = u
		n = v
		o = 10
		goto a
	}
	goto ao
aq:
	m.StepsLeft = b
	return c
ar:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		h = c
		i = W
		j = X
		k = Y
		l = Z
		n = aa
		o = 11
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	Fn2372(m, c, 16793575)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = c
		i = au
		j = av
		k = aw
		l = ax
		n = ay
		o = 12
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, cb, cc, cd, ce, cf, o, cg, ch, ci, cj, ck, cl, cm, cn, c int32
	var T, d, p, ay, aX, s, t, co, cp, cq, cr, cs, ct, cu, e, cv int32
	var cw, U, aY, cx, aZ, az, cy, a0, a1, cz, cA, cB, cC, cD, a2, cE int32
	var cF, V, a3, cG, aA, cH, cI, cJ, cK, cL, cM, cN, cO, a4, cP, cQ int32
	var aB, cR, a5, cS, cT, aC, cU, cV, cW, cX, cY, cZ, a6, c0, c1, c2 int32
	var a7, c3, f, c4, c5, W, c6, c7, a8, c8, a9, X, c9, da, ba, db int32
	var u, dc, dd, Y, v, de, bb, bc, bd, Z, aa, df, be, dg, dh, di int32
	var bf, ab, dj, bg, bh, bi, dk, dl, aD, dm, dn, do, bj, ac, ad, z int32
	var dp, dq, dr, ae, ds, dt, bk, bl, aE, aF, du, bm, dv, bn, dw, af int32
	var ag, dx, dy, dz, bo, A, ah, ai, dA, bp, bq, aG, aj, ak, dB, br int32
	var bs, bt, B, C, D, dC, dD, bu, bv, al, w, dE, bw, dF, dG, dH int32
	var bx, am, dI, by, bz, dJ, dK, aH, bA, E, an, dL, bB, aI, dM, bC int32
	var bD, F, dN, dO, dP, G, dQ, dR, dS, dT, dU, dV, bE, dW, dX, H int32
	var I, dY, dZ, d0, d1, d2, d3, d4, aJ, d5, bF, d6, bG, bH, d7, d8 int32
	var aK, d9, ao, ea, eb, aL, ec, ed, bI, ee, bJ, ef, bK, bL, bM, eg int32
	var eh, ei, ej, ek, el, bN, em, en, eo, aM, ep, bO, eq, q, ap, aq int32
	var bP, bQ, aN, er, bR, es, et, bS, eu, J, ar, ev, K, ew, ex, ey int32
	var ez, eA, L, eB, eC, eD, eE, eF, as, bT, bU, bV, bW, eG, eH, eI int32
	var eJ, eK, eL, eM, at, eN, eO, bX, bY, bZ, aO, eP, eQ, N, O, P int32
	var au, eR, b0, av, eS, b1, eT, eU, Q, eV, b2, x, b3, eW, b4, aw int32
	var eX, eY, b5, eZ, y, e0, aP, e1, b6, e2, e3, aQ, e4, e5, b7, e6 int32
	var aR, aS, aT, aU, e7, e8, e9, fa, fb, fc, R, fd, fe, ff, b8, fg int32
	var aV, fh, fi, fj, aW, b9, fk, ca, ax, fl, g, h, i, j, k, l int32
	var n, fm, fn, fo, fp, fq, fr, r, fs, ft, fu int32
	S = 0
	cb = m.G1
	if cb == 2 {
		goto o
	}
	c = l0
	T = l1
	d = l2
	p = l3
	ay = l4
	aX = S
	s = S
	t = S
p:
	co = m.G1
	if co == 2 {
		goto q
	}
	e = S
r:
	cv = m.G1
	cw = m.G1
	if cw != 0 {
		goto s
	}
	U = base.B2i32(d == 0)
t:
	if U != 0 {
		goto u
	}
	aY = 1
v:
	if aY == 0 {
		ax = c
		goto c
	}
	cx = m.G1
	if T != 0 {
		goto w
	}
	aZ = 1
x:
	az = 0
	cy = m.G1
	if base.B2i32(cy == az)|base.B2i32(e == az) != 0 {
		goto y
	}
	a0 = az
z:
	if a0 != 0 {
		goto A
	}
	f = T
B:
	c4 = m.G1
	if c4 == 0 {
		goto C
	}
	W = U
D:
	c6 = m.G1
	if c6 == 0 {
		goto E
	}
	X = W
F:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
	u = t
H:
	dc = m.G1
	if dc == 0 {
		goto I
	}
	Y = X
	v = s
J:
	de = m.G1
	if de == 0 {
		goto K
	}
	Z = Y
	aa = v
L:
	df = m.G1
	if aa != 0 {
		goto M
	}
	be = 1
N:
	if be != 0 {
		goto O
	}
	ab = Z
P:
	dj = m.G1
	if dj == 0 {
		goto Q
	}
	ac = ab
	ad = aa
	z = u
R:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
	ae = ac
T:
	ds = m.G1
	if ds == 0 {
		goto U
	}
	bl = ae
	aE = ad
	aF = z
V:
	du = m.G1
	if du == 0 {
		goto W
	}
	af = bl
	ag = aE
X:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	bo = af
Z:
	A = bo
	ah = ag
	ai = aF
f:
	dA = m.G1
	if dA == 0 {
		goto aa
	}
	bq = A
ab:
	aG = bq
	aj = ah
	ak = ai
g:
	dB = m.G1
	if dB == 0 {
		goto ac
	}
	bt = aG
ad:
	B = bt
	C = aj
	D = ak
ae:
	dC = m.G1
	if dC == 0 {
		goto af
	}
	al = f
	w = p
ag:
	dE = m.G1
	if w != 0 {
		goto ah
	}
	bw = 1
ai:
	if bw != 0 {
		goto aj
	}
	am = al
ak:
	dI = m.G1
	if dI == 0 {
		goto al
	}
	F = am
am:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto an
	}
	G = c
ao:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto ap
	}
	bO = F
aq:
	eq = m.G1
	if eq == 0 {
		goto ar
	}
	q = G
	ap = bO
	aq = w
	bP = B
	bQ = C
	aN = D
as:
	er = m.G1
	if er == 0 {
		goto at
	}
	J = bP
	ar = bQ
au:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	aV = aN
aw:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 9) != 0 {
		goto ax
	}
	aW = d
ay:
	if aW == 2 {
		goto az
	}
	b9 = aW
aA:
	fk = m.G1
	if fk != 0 {
		goto aB
	}
	ca = b9
aC:
	ax = ca
c:
	fl = m.G1
	if fl == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cl = *(*int32)(unsafe.Add(a, uint32(o)+24))
	cm = *(*int32)(unsafe.Add(a, uint32(o)+28))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = cg
	T = cn
	d = ch
	p = ci
	ay = cj
	aX = ck
	s = cl
	t = cm
	goto p
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = n
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 32
	m.StepsLeft = b
	return 0
q:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	e = cu
	goto r
s:
	U = aX
	goto t
u:
	aY = cv
	goto v
w:
	aZ = cx
	goto x
y:
	a0 = aZ
	goto z
A:
	a1 = 0
	cz = m.G1
	if cz == 2 {
		goto aE
	}
	V = c
	a3 = a1
aF:
	cG = m.G1
	if cG != 0 {
		goto aG
	}
	aA = 0
aH:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto aI
	}
	a4 = a1
aJ:
	if base.B2i32(cH == 0)|base.B2i32(a4 == 0) != 0 {
		goto aK
	}
	aB = V
aL:
	cR = m.G1
	if cR == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c3 = m.G1
	if c3 == 1 {
		g = c
		h = T
		i = p
		j = U
		k = s
		l = t
		n = 0
		goto a
	}
	f = a7
	goto B
aN:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = V
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = aA
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	a7 = 0
	goto h
aE:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(a2)))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	V = cE
	a3 = cF
	goto aF
aG:
	aA = a3
	goto aH
aI:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	a4 = cO
	goto aJ
aK:
	m.StepsLeft = b - 1
	cP = Fn1919(m, V)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aN
	}
	aB = cP
	goto aL
aM:
	if aB < 0 {
		aC = aA
		goto i
	}
	a5 = aB & 16777215
	cS = *(*int32)(unsafe.Add(a, _consts[19]))
	if cS <= a5 {
		aC = 0
		goto i
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a5<<4)+uint32(_consts[20])))
	aC = cT
i:
	a7 = aC
	goto h
C:
	if f == d {
		ax = c
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	W = base.B2i32(c5 != 1)
	goto D
E:
	if W != 0 {
		aG = W
		aj = s
		ak = t
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	a8 = c7 & 1
	if a8 != 0 {
		aG = a8
		aj = s
		ak = t
		goto g
	}
	if f == 0 {
		goto aO
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f+68)))
	a9 = c8 & 16777215
aP:
	X = a9
	goto F
aO:
	a9 = 0
	goto aP
G:
	m.StepsLeft = b - 1
	da = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	ba = 1
	db = m.G1
	if db == ba {
		g = c
		h = f
		i = p
		j = X
		k = s
		l = t
		n = ba
		goto a
	}
	u = da
	goto H
I:
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = base.B2i32(X != u)
	v = dd
	goto J
K:
	if Y != 0 {
		bl = Y
		aE = v
		aF = u
		goto V
	}
	bb = v & 3145728
	if bb != 0 {
		A = bb
		ah = v
		ai = u
		goto f
	}
	bc = 127
	bd = int32(uint32(v)>>22) & bc
	Z = bd
	aa = base.B2i32(bd != bc)
	goto L
M:
	be = df
	goto N
O:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 2) != 0 {
		goto aQ
	}
	bf = Z
aR:
	ab = bf
	goto P
aQ:
	m.StepsLeft = b - 1
	dh = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		g = c
		h = f
		i = p
		j = Z
		k = aa
		l = u
		n = 2
		goto a
	}
	bf = dh
	goto aR
Q:
	bg = c + 16
	bh = 0
	if ab < bh {
		aD = bh
		goto j
	}
	bi = ab & 16777215
	dk = *(*int32)(unsafe.Add(a, _consts[19]))
	if dk <= bi {
		aD = 0
		goto j
	}
	dl = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[20])))
	aD = dl
j:
	dm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dn&32 != 0 {
		goto aS
	}
	bj = bg
aT:
	ac = aD
	ad = bj
	z = dm
	goto R
aS:
	do = *(*int32)(unsafe.Add(a, uint32(bg)))
	bj = do
	goto aT
S:
	m.StepsLeft = b - 1
	dq = Fn5894(m, ad, z, ac)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		g = c
		h = f
		i = p
		j = ac
		k = ad
		l = z
		n = 3
		goto a
	}
	ae = dq
	goto T
U:
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = dt&-3145729 | ae
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	A = ae
	ah = bk
	ai = z
	goto f
W:
	bm = c + 16
	if aE&8192 != 0 {
		goto aU
	}
	bn = bm
aV:
	dw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = bn
	ag = dw
	goto X
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = dv
	goto aV
Y:
	m.StepsLeft = b - 1
	dy = Fn5894(m, af, ag, f)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		g = c
		h = f
		i = p
		j = af
		k = ag
		l = aF
		n = 4
		goto a
	}
	bo = dy
	goto Z
aa:
	bp = base.B2i32(A == 1048576)
	if A == 1048576 {
		B = bp
		C = ah
		D = ai
		goto ae
	}
	bq = bp
	goto ab
ac:
	br = *(*int32)(unsafe.Add(a, _consts[21]))
	bs = base.B2i32(d != br)
	if d != br {
		q = c
		ap = f
		aq = p
		bP = bs
		bQ = aj
		aN = ak
		goto as
	}
	bt = bs
	goto ad
af:
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = 127
	bv = int32(uint32(dD)>>22) & bu
	al = bv
	w = base.B2i32(bv != bu)
	goto ag
ah:
	bw = dE
	goto ai
aj:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 5) != 0 {
		goto aW
	}
	bx = al
aX:
	am = bx
	goto ak
aW:
	m.StepsLeft = b - 1
	dG = Fn1919(m, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = c
		h = al
		i = w
		j = B
		k = C
		l = D
		n = 5
		goto a
	}
	bx = dG
	goto aX
al:
	by = 0
	if am < by {
		aH = by
		goto k
	}
	bz = am & 16777215
	dJ = *(*int32)(unsafe.Add(a, _consts[19]))
	if dJ <= bz {
		aH = 0
		goto k
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[20])))
	aH = dK
k:
	if aH == d {
		ax = c
		goto c
	}
	if c == 0 {
		goto l
	}
	if c&3 != 0 {
		goto l
	}
	E = c + 4
b:
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if an == 0 {
		goto aY
	}
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if dL&8220 != 0 {
		goto aZ
	}
	bC = an
a0:
	bD = bC
a1:
	F = bD
	goto am
l:
	switch c {
	case 0:
		E = 18652948
		goto b
	default:
	case 2:
		goto a2
	case 6:
		goto a3
	}
	if c&1 != 0 {
		goto a4
	}
	bA = 18654428
a5:
	E = bA
	goto b
a3:
	E = 18652944
	goto b
a2:
	E = 18652940
	goto b
a4:
	bA = 18652876
	goto a5
aY:
	bD = 0
	goto a1
aZ:
	bB = an
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	if dM&8220 != 0 {
		bB = aI
		goto a6
	}
	bC = aI
	goto a0
an:
	m.StepsLeft = b - 1
	dO = Fn5911(m, F, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = c
		h = F
		i = w
		j = B
		k = C
		l = D
		n = 6
		goto a
	}
	G = dO
	goto ao
ap:
	dR = m.G1
	if dR == 2 {
		goto a7
	}
	H = G
	I = d
a8:
	dY = m.G1
	if dY == 2 {
		goto a9
	}
	aJ = 0
ba:
	d5 = m.G1
	if I != 0 {
		goto bb
	}
	bF = 1
bc:
	if bF != 0 {
		goto bd
	}
	ao = H
be:
	ea = m.G1
	if ea == 0 {
		goto bf
	}
	aL = I
bg:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aJ == 1) != 0 {
		goto bh
	}
	bJ = ao
bi:
	ef = m.G1
	if ef == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ep = m.G1
	if ep == 1 {
		g = G
		h = F
		i = w
		j = B
		k = C
		l = D
		n = 7
		goto a
	}
	bO = aM
	goto aq
a7:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bE)))
	dX = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	H = dW
	I = dX
	goto a8
m:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bM
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bK
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	aM = 0
	goto d
a9:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	aJ = d4
	goto ba
bb:
	bF = d5
	goto bc
bd:
	d6 = m.G1
	bG = 0
	if base.B2i32(d6 == bG)|base.B2i32(aJ == bG) != 0 {
		goto bk
	}
	aK = H
bl:
	d9 = m.G1
	if d9 == 0 {
		goto bm
	}
	ao = aK
	goto be
bk:
	bH = 0
	m.StepsLeft = b - 1
	d7 = Fn1948(m, H, bH)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		bK = H
		bL = I
		bM = bH
		goto m
	}
	aK = d7
	goto bl
bm:
	aM = aK
	goto d
bf:
	eb = *(*int32)(unsafe.Add(a, uint32(I+68)))
	aL = eb & 16777215
	goto bg
bh:
	m.StepsLeft = b - 1
	ed = Fn1948(m, ao, aL)
	a = m.M
	b = m.StepsLeft
	bI = 1
	ee = m.G1
	if ee == bI {
		bK = ao
		bL = aL
		bM = bI
		goto m
	}
	bJ = ed
	goto bi
bj:
	aM = bJ
	goto d
ar:
	m.StepsLeft = b
	return G
at:
	bR = q + 16
	es = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if es&32 != 0 {
		goto bn
	}
	bS = bR
bo:
	eu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	J = eu
	ar = bS
	goto au
bn:
	et = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = et
	goto bo
av:
	K = 0
	ew = m.G1
	if ew == 2 {
		goto bp
	}
	as = J
	bT = K
	bU = K
	bV = K
	bW = K
bq:
	eG = m.G1
	if eG == 2 {
		goto br
	}
	at = K
bs:
	eN = m.G1
	if eN == 0 {
		goto bt
	}
	N = bT
	O = bU
	P = bV
	au = bW
bu:
	eR = m.G1
	if eR == 0 {
		goto bv
	}
	av = as
bw:
	eS = m.G1
	b1 = 0
	if base.B2i32(eS == b1)|base.B2i32(at == b1) != 0 {
		goto bx
	}
	Q = N
by:
	eV = m.G1
	if eV == 0 {
		goto bz
	}
	x = av
	b3 = Q
bA:
	eW = m.G1
	if eW == 0 {
		goto bB
	}
	aw = b3
bC:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(at == 1) != 0 {
		goto bD
	}
	y = aw
bE:
	e0 = m.G1
	if e0 == 0 {
		goto bF
	}
	aP = O
bG:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(at == 2) != 0 {
		goto bH
	}
	aQ = x
bI:
	e4 = m.G1
	if e4 == 0 {
		goto bJ
	}
bK:
	b7 = y
bL:
	e6 = m.G1
	if e6 == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fg = m.G1
	if fg == 1 {
		g = q
		h = ap
		i = aq
		j = J
		k = ar
		l = aN
		n = 8
		goto a
	}
	aV = b8
	goto aw
bp:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 20
	eA = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(eA)))
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	eC = *(*int32)(unsafe.Add(a, uint32(L)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(L)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	as = eB
	bT = eF
	bU = eC
	bV = eD
	bW = eE
	goto bq
e:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = aU
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aR
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = au
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 20
	b8 = 0
	goto n
br:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	at = eM
	goto bs
bt:
	eO = m.G0
	bX = eO - 16
	m.G0 = bX
	bY = as + 17
	bZ = 24
	if uint32(bZ) < uint32(bY) {
		goto bN
	}
	aO = bZ
bO:
	m.StepsLeft = b - 1
	eP = Fn2931(m, aO)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, _consts[4]))
	N = base.B2i32(eP == 0)
	O = aO
	P = bX
	au = eQ
	goto bu
bN:
	aO = bY
	goto bO
bv:
	if N != 0 {
		x = as
		b3 = N
		goto bA
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = b0
	av = b0
	goto bw
bx:
	m.StepsLeft = b - 1
	eT = Fn2814(m, av, au, 5, O)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		aR = av
		aS = N
		aT = O
		aU = 0
		goto e
	}
	Q = eT
	goto by
bz:
	b2 = 0
	*(*uint8)(unsafe.Add(a, uint32(Q+16))) = uint8(b2)
	*(*int32)(unsafe.Add(a, uint32(Q+12))) = b2
	b7 = Q
	goto bL
bB:
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b4
	aw = b4
	goto bC
bD:
	m.StepsLeft = b - 1
	eY = Fn2814(m, aw, au, 8197, 24)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eZ = m.G1
	if eZ == b5 {
		aR = x
		aS = aw
		aT = O
		aU = b5
		goto e
	}
	y = eY
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(y+20))) = x
	*(*int64)(unsafe.Add(a, uint32(y+12))) = 0
	aP = y + 16
	goto bG
bH:
	b6 = 1
	m.StepsLeft = b - 1
	e2 = Fn2969(m, x, b6)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == b6 {
		aR = x
		aS = y
		aT = aP
		aU = 2
		goto e
	}
	aQ = e2
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	e5 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(e5)
	goto bK
bM:
	m.G0 = P + 16
	b8 = b7
	goto n
ax:
	m.StepsLeft = b - 1
	fi = Fn5913(m, aV, 0, ar, J, ap, d, aq, ay)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		g = q
		h = ap
		i = aq
		j = J
		k = ar
		l = aV
		n = 9
		goto a
	}
	aW = fi
	goto ay
az:
	b9 = q
	goto aA
aB:
	ca = q
	goto aC
aD:
	m.StepsLeft = b
	return ax
}
func Fn6071(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, d, e, aC int32
	var aa, aD, j, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, ab, K, f int32
	var bP, aE, aF, aG, ac, ad, bQ, aH, bR, bS, ae, bT, af, aI, bU, bV int32
	var aJ, aK, aL, L, c, aM, aN, bW, q, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, b4, b5, b6, N, aO, aP, aQ, aR, b7, b8, b9, ca, cb, cc, cd int32
	var O, ce, cf, aS, aT, aU, ag, cg, ch, s, t, u, P, ci, aV, Q int32
	var cj, aW, ck, cl, v, cm, aX, l, aY, cn, aZ, R, co, cp, a0, cq int32
	var n, cr, ah, cs, a1, ct, cu, ai, cv, cw, a2, cx, aj, ak, al, am int32
	var cy, cz, cA, cB, cC, cD, w, cE, cF, cG, a3, a4, cH, S, cI, cJ int32
	var cK, g, cL, cM, T, cN, cO, cP, cQ, cR, cS, a5, cT, cU, x, y int32
	var cV, cW, cX, cY, cZ, c0, c1, an, c2, a6, c3, a7, a8, c4, c5, ao int32
	var c6, U, c7, c8, ap, c9, da, a9, db, ba, dc, bb, bc, bd, dd, de int32
	var df, dg, dh, di, be, dj, dk, dl, aq, dm, bf, dn, bg, bh, do, z int32
	var bi, dp, dq, A, bj, bk, dr, ds, B, bl, C, V, ar, W, as, at int32
	var X, au, Y, bm, D, av, h, bn, bo, dt, du, dv, E, aw, bp, ax int32
	var ay, bq, br, dw, bs, dx, dy, az, dz, dA, dB, Z, bt, aA, bu, dC int32
	var dD, aB, dE, dF, dG, F, G, H, I, J, dH, dI, dJ, dK, dL, dM int32
	var o, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	p = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	d = l0
	e = l1
	aC = p
	aa = p
	aD = p
	j = p
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	k = p
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aC
	f = aD
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	ad = K
o:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(k == aH) != 0 {
		goto p
	}
	ae = e
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
s:
	af = ae
	aI = ad
t:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(af+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	L = aK
	c = aL
	aM = base.B2i32(aK != aL)
v:
	if aM != 0 {
		goto w
	}
	aN = 1
x:
	if aN != 0 {
		goto y
	}
	aA = L
	bu = j
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	aB = d
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bA
	e = bF
	aC = bB
	aa = bC
	aD = bD
	j = bE
	goto i
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = J
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 24
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto k
l:
	bO = m.G0
	ab = bO - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e
	K = base.B2i32(e == 0)
	f = ab
	goto m
n:
	if K != 0 {
		ac = K
		goto d
	}
	aE = e & 3
	if aE != 0 {
		ac = aE
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(aF&31 == 5)
	if aF&31 == 5 {
		af = e
		aI = aG
		goto t
	}
	ac = aG
d:
	ad = ac
	goto o
p:
	m.StepsLeft = b - 1
	bR = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = d
		G = e
		H = ad
		I = j
		J = 0
		goto a
	}
	ae = bR
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	goto s
u:
	L = af
	c = aI
	aM = aa
	goto v
w:
	aN = bU
	goto x
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	S = L
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	g = j
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	T = S
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bf = T
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aA = bf
	bu = g
	goto z
F:
	q = 0
	bX = m.G1
	if bX == 2 {
		goto O
	}
	N = c
	aO = q
	aP = q
	aQ = q
	aR = q
P:
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	O = q
R:
	ce = m.G1
	if ce == 0 {
		goto S
	}
	s = aO
	t = aP
	u = aQ
	P = aR
T:
	ci = m.G1
	if ci == 0 {
		goto U
	}
	Q = N
V:
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(O == aW) != 0 {
		goto W
	}
	v = s
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	l = Q
	aY = v
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	R = aY
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
	n = R
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	ah = t
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(O == 2) != 0 {
		goto ag
	}
	ai = l
ah:
	cv = m.G1
	if cv == 0 {
		goto ai
	}
aj:
	a2 = n
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		F = d
		G = L
		H = c
		I = j
		J = a4
		goto a
	}
	S = a3
	goto G
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = b2
	aO = b6
	aP = b3
	aQ = b4
	aR = b5
	goto P
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = am
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto e
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto R
S:
	cf = m.G0
	aS = cf - 16
	m.G0 = aS
	aT = N + 17
	aU = 24
	if uint32(aU) < uint32(aT) {
		goto am
	}
	ag = aU
an:
	m.StepsLeft = b - 1
	cg = Fn2931(m, ag)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.B2i32(cg == 0)
	t = ag
	u = aS
	P = ch
	goto T
am:
	ag = aT
	goto an
U:
	if s != 0 {
		l = N
		aY = s
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aV
	Q = aV
	goto V
W:
	m.StepsLeft = b - 1
	ck = Fn2814(m, Q, P, 5, t)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aj = Q
		ak = s
		al = t
		am = 0
		goto b
	}
	v = ck
	goto X
Y:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aX
	a2 = v
	goto ak
aa:
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ
	R = aZ
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = Fn2814(m, R, P, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cq = m.G1
	if cq == a0 {
		aj = l
		ak = R
		al = t
		am = a0
		goto b
	}
	n = cp
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ah = n + 16
	goto af
ag:
	a1 = 1
	m.StepsLeft = b - 1
	ct = Fn2969(m, l, a1)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a1 {
		aj = l
		ak = n
		al = ah
		am = 2
		goto b
	}
	ai = ct
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cw)
	goto aj
al:
	m.G0 = u + 16
	a3 = a2
	goto e
H:
	m.StepsLeft = b - 1
	cJ = Fn5882(m, S, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		F = d
		G = S
		H = c
		I = j
		J = 2
		goto a
	}
	g = cJ
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, _consts[21]))
	T = cM
	goto K
L:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	x = g
	y = T
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	an = 0
ar:
	c2 = m.G1
	if y != 0 {
		goto as
	}
	a6 = 1
at:
	if a6 != 0 {
		goto au
	}
	U = x
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	ap = y
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	ba = U
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dm = m.G1
	if dm == 1 {
		F = d
		G = T
		H = c
		I = g
		J = 3
		goto a
	}
	bf = aq
	goto M
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	x = cT
	y = cU
	goto ap
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bd
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aq = 0
	goto c
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	an = c1
	goto ar
as:
	a6 = c2
	goto at
au:
	c3 = m.G1
	a7 = 0
	if base.B2i32(c3 == a7)|base.B2i32(an == a7) != 0 {
		goto aB
	}
	ao = x
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	U = ao
	goto av
aB:
	a8 = 0
	m.StepsLeft = b - 1
	c4 = Fn1948(m, x, a8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bb = x
		bc = y
		bd = a8
		goto f
	}
	ao = c4
	goto aC
aD:
	aq = ao
	goto c
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	ap = c8 & 16777215
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn1948(m, U, ap)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	db = m.G1
	if db == a9 {
		bb = U
		bc = ap
		bd = a9
		goto f
	}
	ba = da
	goto az
aA:
	aq = ba
	goto c
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bg & -3145729
	bh = g + 16
	if bg&8192 != 0 {
		goto aE
	}
	z = bh
aF:
	bi = d + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dp&32 != 0 {
		goto aG
	}
	A = bi
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = bj + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if dr&32 != 0 {
		goto aI
	}
	B = bk
aJ:
	bl = 0
	if 32 <= c {
		goto aK
	}
	Y = bl
aL:
	bm = c & -8
	if Y < bm {
		goto aM
	}
	h = Y
aN:
	if c <= h {
		goto g
	}
	bn = 1
	bo = h + bn
	if (c-h)&bn != 0 {
		goto aO
	}
	E = h
aP:
	if bo == c {
		goto g
	}
	aw = A
	bp = c
	ax = B
	ay = z
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = E + ay
	br = E + ax
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = E + aw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dy = dw & dx
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dy)
	az = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(br+az))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bs+az))))
	dB = dz & dA
	*(*uint8)(unsafe.Add(a, uint32(bq+az))) = uint8(dB)
	Z = 2
	bt = bp - Z
	if bt != E {
		aw = aw + Z
		bp = bt
		ax = ax + Z
		ay = ay + Z
		goto aQ
	}
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
aE:
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	z = do
	goto aF
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = ds
	goto aJ
aK:
	C = bl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = C + B
	ar = 8
	dQ = *(*int64)(unsafe.Add(a, uint32(V+ar)))
	W = C + A
	dR = *(*int64)(unsafe.Add(a, uint32(W+ar)))
	as = 16
	dS = *(*int64)(unsafe.Add(a, uint32(V+as)))
	dT = *(*int64)(unsafe.Add(a, uint32(W+as)))
	at = 24
	dU = *(*int64)(unsafe.Add(a, uint32(V+at)))
	dV = *(*int64)(unsafe.Add(a, uint32(W+at)))
	X = C + z
	dW = *(*int64)(unsafe.Add(a, uint32(V)))
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dW & dX
	*(*int64)(unsafe.Add(a, uint32(X+at))) = dU & dV
	*(*int64)(unsafe.Add(a, uint32(X+as))) = dS & dT
	*(*int64)(unsafe.Add(a, uint32(X+ar))) = dQ & dR
	au = C + 32
	if au < c&-32 {
		C = au
		goto aR
	}
	Y = au
	goto aL
aM:
	D = Y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int64)(unsafe.Add(a, uint32(D+B)))
	dZ = *(*int64)(unsafe.Add(a, uint32(D+A)))
	*(*int64)(unsafe.Add(a, uint32(D+z))) = dY & dZ
	av = D + 8
	if av < bm {
		D = av
		goto aS
	}
	h = av
	goto aN
aO:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	dv = dt & du
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(dv)
	E = bo
	goto aP
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	dD = *(*int32)(unsafe.Add(a, _consts[31]))
	aB = dD
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, aB, 16938068, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = aB
		G = aA
		H = c
		I = bu
		J = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6073(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, d, e, aC int32
	var aa, aD, j, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, ab, K, f int32
	var bP, aE, aF, aG, ac, ad, bQ, aH, bR, bS, ae, bT, af, aI, bU, bV int32
	var aJ, aK, aL, L, c, aM, aN, bW, q, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, b4, b5, b6, N, aO, aP, aQ, aR, b7, b8, b9, ca, cb, cc, cd int32
	var O, ce, cf, aS, aT, aU, ag, cg, ch, s, t, u, P, ci, aV, Q int32
	var cj, aW, ck, cl, v, cm, aX, l, aY, cn, aZ, R, co, cp, a0, cq int32
	var n, cr, ah, cs, a1, ct, cu, ai, cv, cw, a2, cx, aj, ak, al, am int32
	var cy, cz, cA, cB, cC, cD, w, cE, cF, cG, a3, a4, cH, S, cI, cJ int32
	var cK, g, cL, cM, T, cN, cO, cP, cQ, cR, cS, a5, cT, cU, x, y int32
	var cV, cW, cX, cY, cZ, c0, c1, an, c2, a6, c3, a7, a8, c4, c5, ao int32
	var c6, U, c7, c8, ap, c9, da, a9, db, ba, dc, bb, bc, bd, dd, de int32
	var df, dg, dh, di, be, dj, dk, dl, aq, dm, bf, dn, bg, bh, do, z int32
	var bi, dp, dq, A, bj, bk, dr, ds, B, bl, C, V, ar, W, as, at int32
	var X, au, Y, bm, D, av, h, bn, bo, dt, du, dv, E, aw, bp, ax int32
	var ay, bq, br, dw, bs, dx, dy, az, dz, dA, dB, Z, bt, aA, bu, dC int32
	var dD, aB, dE, dF, dG, F, G, H, I, J, dH, dI, dJ, dK, dL, dM int32
	var o, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	p = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	d = l0
	e = l1
	aC = p
	aa = p
	aD = p
	j = p
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	k = p
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aC
	f = aD
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	ad = K
o:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(k == aH) != 0 {
		goto p
	}
	ae = e
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
s:
	af = ae
	aI = ad
t:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(af+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	L = aK
	c = aL
	aM = base.B2i32(aK != aL)
v:
	if aM != 0 {
		goto w
	}
	aN = 1
x:
	if aN != 0 {
		goto y
	}
	aA = L
	bu = j
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	aB = d
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bA
	e = bF
	aC = bB
	aa = bC
	aD = bD
	j = bE
	goto i
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = J
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 24
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto k
l:
	bO = m.G0
	ab = bO - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e
	K = base.B2i32(e == 0)
	f = ab
	goto m
n:
	if K != 0 {
		ac = K
		goto d
	}
	aE = e & 3
	if aE != 0 {
		ac = aE
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(aF&31 == 5)
	if aF&31 == 5 {
		af = e
		aI = aG
		goto t
	}
	ac = aG
d:
	ad = ac
	goto o
p:
	m.StepsLeft = b - 1
	bR = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = d
		G = e
		H = ad
		I = j
		J = 0
		goto a
	}
	ae = bR
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	goto s
u:
	L = af
	c = aI
	aM = aa
	goto v
w:
	aN = bU
	goto x
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	S = L
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	g = j
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	T = S
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bf = T
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aA = bf
	bu = g
	goto z
F:
	q = 0
	bX = m.G1
	if bX == 2 {
		goto O
	}
	N = c
	aO = q
	aP = q
	aQ = q
	aR = q
P:
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	O = q
R:
	ce = m.G1
	if ce == 0 {
		goto S
	}
	s = aO
	t = aP
	u = aQ
	P = aR
T:
	ci = m.G1
	if ci == 0 {
		goto U
	}
	Q = N
V:
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(O == aW) != 0 {
		goto W
	}
	v = s
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	l = Q
	aY = v
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	R = aY
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
	n = R
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	ah = t
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(O == 2) != 0 {
		goto ag
	}
	ai = l
ah:
	cv = m.G1
	if cv == 0 {
		goto ai
	}
aj:
	a2 = n
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		F = d
		G = L
		H = c
		I = j
		J = a4
		goto a
	}
	S = a3
	goto G
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = b2
	aO = b6
	aP = b3
	aQ = b4
	aR = b5
	goto P
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = am
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto e
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto R
S:
	cf = m.G0
	aS = cf - 16
	m.G0 = aS
	aT = N + 17
	aU = 24
	if uint32(aU) < uint32(aT) {
		goto am
	}
	ag = aU
an:
	m.StepsLeft = b - 1
	cg = Fn2931(m, ag)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.B2i32(cg == 0)
	t = ag
	u = aS
	P = ch
	goto T
am:
	ag = aT
	goto an
U:
	if s != 0 {
		l = N
		aY = s
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aV
	Q = aV
	goto V
W:
	m.StepsLeft = b - 1
	ck = Fn2814(m, Q, P, 5, t)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aj = Q
		ak = s
		al = t
		am = 0
		goto b
	}
	v = ck
	goto X
Y:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aX
	a2 = v
	goto ak
aa:
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ
	R = aZ
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = Fn2814(m, R, P, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cq = m.G1
	if cq == a0 {
		aj = l
		ak = R
		al = t
		am = a0
		goto b
	}
	n = cp
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ah = n + 16
	goto af
ag:
	a1 = 1
	m.StepsLeft = b - 1
	ct = Fn2969(m, l, a1)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a1 {
		aj = l
		ak = n
		al = ah
		am = 2
		goto b
	}
	ai = ct
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cw)
	goto aj
al:
	m.G0 = u + 16
	a3 = a2
	goto e
H:
	m.StepsLeft = b - 1
	cJ = Fn5882(m, S, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		F = d
		G = S
		H = c
		I = j
		J = 2
		goto a
	}
	g = cJ
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, _consts[21]))
	T = cM
	goto K
L:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	x = g
	y = T
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	an = 0
ar:
	c2 = m.G1
	if y != 0 {
		goto as
	}
	a6 = 1
at:
	if a6 != 0 {
		goto au
	}
	U = x
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	ap = y
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	ba = U
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dm = m.G1
	if dm == 1 {
		F = d
		G = T
		H = c
		I = g
		J = 3
		goto a
	}
	bf = aq
	goto M
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	x = cT
	y = cU
	goto ap
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bd
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aq = 0
	goto c
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	an = c1
	goto ar
as:
	a6 = c2
	goto at
au:
	c3 = m.G1
	a7 = 0
	if base.B2i32(c3 == a7)|base.B2i32(an == a7) != 0 {
		goto aB
	}
	ao = x
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	U = ao
	goto av
aB:
	a8 = 0
	m.StepsLeft = b - 1
	c4 = Fn1948(m, x, a8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bb = x
		bc = y
		bd = a8
		goto f
	}
	ao = c4
	goto aC
aD:
	aq = ao
	goto c
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	ap = c8 & 16777215
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn1948(m, U, ap)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	db = m.G1
	if db == a9 {
		bb = U
		bc = ap
		bd = a9
		goto f
	}
	ba = da
	goto az
aA:
	aq = ba
	goto c
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bg & -3145729
	bh = g + 16
	if bg&8192 != 0 {
		goto aE
	}
	z = bh
aF:
	bi = d + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dp&32 != 0 {
		goto aG
	}
	A = bi
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = bj + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if dr&32 != 0 {
		goto aI
	}
	B = bk
aJ:
	bl = 0
	if 32 <= c {
		goto aK
	}
	Y = bl
aL:
	bm = c & -8
	if Y < bm {
		goto aM
	}
	h = Y
aN:
	if c <= h {
		goto g
	}
	bn = 1
	bo = h + bn
	if (c-h)&bn != 0 {
		goto aO
	}
	E = h
aP:
	if bo == c {
		goto g
	}
	aw = A
	bp = c
	ax = B
	ay = z
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = E + ay
	br = E + ax
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = E + aw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dy = dw | dx
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dy)
	az = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(br+az))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bs+az))))
	dB = dz | dA
	*(*uint8)(unsafe.Add(a, uint32(bq+az))) = uint8(dB)
	Z = 2
	bt = bp - Z
	if bt != E {
		aw = aw + Z
		bp = bt
		ax = ax + Z
		ay = ay + Z
		goto aQ
	}
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
aE:
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	z = do
	goto aF
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = ds
	goto aJ
aK:
	C = bl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = C + B
	ar = 8
	dQ = *(*int64)(unsafe.Add(a, uint32(V+ar)))
	W = C + A
	dR = *(*int64)(unsafe.Add(a, uint32(W+ar)))
	as = 16
	dS = *(*int64)(unsafe.Add(a, uint32(V+as)))
	dT = *(*int64)(unsafe.Add(a, uint32(W+as)))
	at = 24
	dU = *(*int64)(unsafe.Add(a, uint32(V+at)))
	dV = *(*int64)(unsafe.Add(a, uint32(W+at)))
	X = C + z
	dW = *(*int64)(unsafe.Add(a, uint32(V)))
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dW | dX
	*(*int64)(unsafe.Add(a, uint32(X+at))) = dU | dV
	*(*int64)(unsafe.Add(a, uint32(X+as))) = dS | dT
	*(*int64)(unsafe.Add(a, uint32(X+ar))) = dQ | dR
	au = C + 32
	if au < c&-32 {
		C = au
		goto aR
	}
	Y = au
	goto aL
aM:
	D = Y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int64)(unsafe.Add(a, uint32(D+B)))
	dZ = *(*int64)(unsafe.Add(a, uint32(D+A)))
	*(*int64)(unsafe.Add(a, uint32(D+z))) = dY | dZ
	av = D + 8
	if av < bm {
		D = av
		goto aS
	}
	h = av
	goto aN
aO:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	dv = dt | du
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(dv)
	E = bo
	goto aP
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	dD = *(*int32)(unsafe.Add(a, _consts[31]))
	aB = dD
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, aB, 16938068, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = aB
		G = aA
		H = c
		I = bu
		J = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6075(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, d, e, aC int32
	var aa, aD, j, bG, bH, bI, bJ, bK, bL, bM, k, bN, bO, ab, K, f int32
	var bP, aE, aF, aG, ac, ad, bQ, aH, bR, bS, ae, bT, af, aI, bU, bV int32
	var aJ, aK, aL, L, c, aM, aN, bW, q, bX, bY, bZ, b0, b1, r, b2 int32
	var b3, b4, b5, b6, N, aO, aP, aQ, aR, b7, b8, b9, ca, cb, cc, cd int32
	var O, ce, cf, aS, aT, aU, ag, cg, ch, s, t, u, P, ci, aV, Q int32
	var cj, aW, ck, cl, v, cm, aX, l, aY, cn, aZ, R, co, cp, a0, cq int32
	var n, cr, ah, cs, a1, ct, cu, ai, cv, cw, a2, cx, aj, ak, al, am int32
	var cy, cz, cA, cB, cC, cD, w, cE, cF, cG, a3, a4, cH, S, cI, cJ int32
	var cK, g, cL, cM, T, cN, cO, cP, cQ, cR, cS, a5, cT, cU, x, y int32
	var cV, cW, cX, cY, cZ, c0, c1, an, c2, a6, c3, a7, a8, c4, c5, ao int32
	var c6, U, c7, c8, ap, c9, da, a9, db, ba, dc, bb, bc, bd, dd, de int32
	var df, dg, dh, di, be, dj, dk, dl, aq, dm, bf, dn, bg, bh, do, z int32
	var bi, dp, dq, A, bj, bk, dr, ds, B, bl, C, V, ar, W, as, at int32
	var X, au, Y, bm, D, av, h, bn, bo, dt, du, dv, E, aw, bp, ax int32
	var ay, bq, br, dw, bs, dx, dy, az, dz, dA, dB, Z, bt, aA, bu, dC int32
	var dD, aB, dE, dF, dG, F, G, H, I, J, dH, dI, dJ, dK, dL, dM int32
	var o, dN, dO, dP int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int64
	p = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	d = l0
	e = l1
	aC = p
	aa = p
	aD = p
	j = p
i:
	bG = m.G1
	if bG == 2 {
		goto j
	}
	k = p
k:
	bN = m.G1
	if bN == 0 {
		goto l
	}
	K = aC
	f = aD
m:
	bP = m.G1
	if bP == 0 {
		goto n
	}
	ad = K
o:
	bQ = m.G1
	aH = 0
	if base.B2i32(bQ == aH)|base.B2i32(k == aH) != 0 {
		goto p
	}
	ae = e
q:
	bT = m.G1
	if bT == 0 {
		goto r
	}
s:
	af = ae
	aI = ad
t:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto u
	}
	aJ = 12
	aK = *(*int32)(unsafe.Add(a, uint32(af+aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(d+aJ)))
	L = aK
	c = aL
	aM = base.B2i32(aK != aL)
v:
	if aM != 0 {
		goto w
	}
	aN = 1
x:
	if aN != 0 {
		goto y
	}
	aA = L
	bu = j
z:
	dC = m.G1
	if dC == 0 {
		goto A
	}
	aB = d
B:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(k == 4) != 0 {
		goto C
	}
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 24
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = bA
	e = bF
	aC = bB
	aa = bC
	aD = bD
	j = bE
	goto i
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = J
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = I
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 24
	m.StepsLeft = b
	return 0
j:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	k = bM
	goto k
l:
	bO = m.G0
	ab = bO - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = e
	K = base.B2i32(e == 0)
	f = ab
	goto m
n:
	if K != 0 {
		ac = K
		goto d
	}
	aE = e & 3
	if aE != 0 {
		ac = aE
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	aG = base.B2i32(aF&31 == 5)
	if aF&31 == 5 {
		af = e
		aI = aG
		goto t
	}
	ac = aG
d:
	ad = ac
	goto o
p:
	m.StepsLeft = b - 1
	bR = Fn4447(m, e, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = d
		G = e
		H = ad
		I = j
		J = 0
		goto a
	}
	ae = bR
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ae
	goto s
u:
	L = af
	c = aI
	aM = aa
	goto v
w:
	aN = bU
	goto x
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto F
	}
	S = L
G:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(k == 2) != 0 {
		goto H
	}
	g = j
I:
	cL = m.G1
	if cL == 0 {
		goto J
	}
	T = S
K:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto L
	}
	bf = T
M:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	aA = bf
	bu = g
	goto z
F:
	q = 0
	bX = m.G1
	if bX == 2 {
		goto O
	}
	N = c
	aO = q
	aP = q
	aQ = q
	aR = q
P:
	b7 = m.G1
	if b7 == 2 {
		goto Q
	}
	O = q
R:
	ce = m.G1
	if ce == 0 {
		goto S
	}
	s = aO
	t = aP
	u = aQ
	P = aR
T:
	ci = m.G1
	if ci == 0 {
		goto U
	}
	Q = N
V:
	cj = m.G1
	aW = 0
	if base.B2i32(cj == aW)|base.B2i32(O == aW) != 0 {
		goto W
	}
	v = s
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	l = Q
	aY = v
Z:
	cn = m.G1
	if cn == 0 {
		goto aa
	}
	R = aY
ab:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(O == 1) != 0 {
		goto ac
	}
	n = R
ad:
	cr = m.G1
	if cr == 0 {
		goto ae
	}
	ah = t
af:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(O == 2) != 0 {
		goto ag
	}
	ai = l
ah:
	cv = m.G1
	if cv == 0 {
		goto ai
	}
aj:
	a2 = n
ak:
	cx = m.G1
	if cx == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a4 = 1
	cH = m.G1
	if cH == a4 {
		F = d
		G = L
		H = c
		I = j
		J = a4
		goto a
	}
	S = a3
	goto G
O:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 20
	b1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = b2
	aO = b6
	aP = b3
	aQ = b4
	aR = b5
	goto P
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = am
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aj
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = P
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	a3 = 0
	goto e
Q:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	O = cd
	goto R
S:
	cf = m.G0
	aS = cf - 16
	m.G0 = aS
	aT = N + 17
	aU = 24
	if uint32(aU) < uint32(aT) {
		goto am
	}
	ag = aU
an:
	m.StepsLeft = b - 1
	cg = Fn2931(m, ag)
	a = m.M
	b = m.StepsLeft
	ch = *(*int32)(unsafe.Add(a, _consts[4]))
	s = base.B2i32(cg == 0)
	t = ag
	u = aS
	P = ch
	goto T
am:
	ag = aT
	goto an
U:
	if s != 0 {
		l = N
		aY = s
		goto Z
	}
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aV
	Q = aV
	goto V
W:
	m.StepsLeft = b - 1
	ck = Fn2814(m, Q, P, 5, t)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aj = Q
		ak = s
		al = t
		am = 0
		goto b
	}
	v = ck
	goto X
Y:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(aX)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = aX
	a2 = v
	goto ak
aa:
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aZ
	R = aZ
	goto ab
ac:
	m.StepsLeft = b - 1
	cp = Fn2814(m, R, P, 8197, 24)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cq = m.G1
	if cq == a0 {
		aj = l
		ak = R
		al = t
		am = a0
		goto b
	}
	n = cp
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(n+20))) = l
	*(*int64)(unsafe.Add(a, uint32(n+12))) = 0
	ah = n + 16
	goto af
ag:
	a1 = 1
	m.StepsLeft = b - 1
	ct = Fn2969(m, l, a1)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == a1 {
		aj = l
		ak = n
		al = ah
		am = 2
		goto b
	}
	ai = ct
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	cw = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(cw)
	goto aj
al:
	m.G0 = u + 16
	a3 = a2
	goto e
H:
	m.StepsLeft = b - 1
	cJ = Fn5882(m, S, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		F = d
		G = S
		H = c
		I = j
		J = 2
		goto a
	}
	g = cJ
	goto I
J:
	cM = *(*int32)(unsafe.Add(a, _consts[21]))
	T = cM
	goto K
L:
	cO = m.G1
	if cO == 2 {
		goto ao
	}
	x = g
	y = T
ap:
	cV = m.G1
	if cV == 2 {
		goto aq
	}
	an = 0
ar:
	c2 = m.G1
	if y != 0 {
		goto as
	}
	a6 = 1
at:
	if a6 != 0 {
		goto au
	}
	U = x
av:
	c7 = m.G1
	if c7 == 0 {
		goto aw
	}
	ap = y
ax:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(an == 1) != 0 {
		goto ay
	}
	ba = U
az:
	dc = m.G1
	if dc == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dm = m.G1
	if dm == 1 {
		F = d
		G = T
		H = c
		I = g
		J = 3
		goto a
	}
	bf = aq
	goto M
ao:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 8
	cS = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(a5)))
	cU = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	x = cT
	y = cU
	goto ap
f:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = bd
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bb
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = bc
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	aq = 0
	goto c
aq:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	an = c1
	goto ar
as:
	a6 = c2
	goto at
au:
	c3 = m.G1
	a7 = 0
	if base.B2i32(c3 == a7)|base.B2i32(an == a7) != 0 {
		goto aB
	}
	ao = x
aC:
	c6 = m.G1
	if c6 == 0 {
		goto aD
	}
	U = ao
	goto av
aB:
	a8 = 0
	m.StepsLeft = b - 1
	c4 = Fn1948(m, x, a8)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		bb = x
		bc = y
		bd = a8
		goto f
	}
	ao = c4
	goto aC
aD:
	aq = ao
	goto c
aw:
	c8 = *(*int32)(unsafe.Add(a, uint32(y+68)))
	ap = c8 & 16777215
	goto ax
ay:
	m.StepsLeft = b - 1
	da = Fn1948(m, U, ap)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	db = m.G1
	if db == a9 {
		bb = U
		bc = ap
		bd = a9
		goto f
	}
	ba = da
	goto az
aA:
	aq = ba
	goto c
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bg & -3145729
	bh = g + 16
	if bg&8192 != 0 {
		goto aE
	}
	z = bh
aF:
	bi = d + 16
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dp&32 != 0 {
		goto aG
	}
	A = bi
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = bj + 16
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1)))
	if dr&32 != 0 {
		goto aI
	}
	B = bk
aJ:
	bl = 0
	if 32 <= c {
		goto aK
	}
	Y = bl
aL:
	bm = c & -8
	if Y < bm {
		goto aM
	}
	h = Y
aN:
	if c <= h {
		goto g
	}
	bn = 1
	bo = h + bn
	if (c-h)&bn != 0 {
		goto aO
	}
	E = h
aP:
	if bo == c {
		goto g
	}
	aw = A
	bp = c
	ax = B
	ay = z
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = E + ay
	br = E + ax
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	bs = E + aw
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	dy = dw ^ dx
	*(*uint8)(unsafe.Add(a, uint32(bq))) = uint8(dy)
	az = 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(br+az))))
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bs+az))))
	dB = dz ^ dA
	*(*uint8)(unsafe.Add(a, uint32(bq+az))) = uint8(dB)
	Z = 2
	bt = bp - Z
	if bt != E {
		aw = aw + Z
		bp = bt
		ax = ax + Z
		ay = ay + Z
		goto aQ
	}
g:
	m.G0 = f + 16
	m.StepsLeft = b
	return g
aE:
	do = *(*int32)(unsafe.Add(a, uint32(bh)))
	z = do
	goto aF
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = dq
	goto aH
aI:
	ds = *(*int32)(unsafe.Add(a, uint32(bk)))
	B = ds
	goto aJ
aK:
	C = bl
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = C + B
	ar = 8
	dQ = *(*int64)(unsafe.Add(a, uint32(V+ar)))
	W = C + A
	dR = *(*int64)(unsafe.Add(a, uint32(W+ar)))
	as = 16
	dS = *(*int64)(unsafe.Add(a, uint32(V+as)))
	dT = *(*int64)(unsafe.Add(a, uint32(W+as)))
	at = 24
	dU = *(*int64)(unsafe.Add(a, uint32(V+at)))
	dV = *(*int64)(unsafe.Add(a, uint32(W+at)))
	X = C + z
	dW = *(*int64)(unsafe.Add(a, uint32(V)))
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = dW ^ dX
	*(*int64)(unsafe.Add(a, uint32(X+at))) = dU ^ dV
	*(*int64)(unsafe.Add(a, uint32(X+as))) = dS ^ dT
	*(*int64)(unsafe.Add(a, uint32(X+ar))) = dQ ^ dR
	au = C + 32
	if au < c&-32 {
		C = au
		goto aR
	}
	Y = au
	goto aL
aM:
	D = Y
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int64)(unsafe.Add(a, uint32(D+B)))
	dZ = *(*int64)(unsafe.Add(a, uint32(D+A)))
	*(*int64)(unsafe.Add(a, uint32(D+z))) = dY ^ dZ
	av = D + 8
	if av < bm {
		D = av
		goto aS
	}
	h = av
	goto aN
aO:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(h+A))))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(h+B))))
	dv = dt ^ du
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(dv)
	E = bo
	goto aP
A:
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	dD = *(*int32)(unsafe.Add(a, _consts[31]))
	aB = dD
	goto B
C:
	m.StepsLeft = b - 1
	Fn2345(m, aB, 16938068, f)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		F = aB
		G = aA
		H = c
		I = bu
		J = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bV, bW, bX, bY, bZ, v, b0, b1, b2, b3, b4, b5, q, aU, aV int32
	var aW, p, e, b6, b7, b8, b9, ca, cb, cc, f, cd, ce, aX, cf, aY int32
	var aZ, R, c, am, cg, a0, an, ch, a1, ci, cj, S, ck, a2, a3, cl int32
	var cm, T, cn, D, d, co, a4, cp, cq, a5, cr, w, cs, a6, a7, a8 int32
	var ao, ct, ap, cu, cv, cw, cx, cy, aq, cz, cA, cB, E, a9, ba, cC int32
	var cD, cE, cF, cG, cH, cI, bb, cJ, bc, cK, U, V, cL, bd, ar, cM int32
	var cN, r, cO, as, be, cP, bf, bg, cQ, cR, cS, cT, cU, cV, at, cW int32
	var cX, cY, bh, cZ, au, c0, g, bi, c1, c2, W, c3, bj, F, X, c4 int32
	var bk, av, c5, bl, bm, Y, c6, bn, c7, c8, bo, Z, aw, c9, da, bp int32
	var x, db, dc, G, dd, bq, de, df, dg, s, dh, di, aa, ab, ax, ay int32
	var dj, dk, dl, dm, dn, do, dp, dq, H, dr, ds, dt, du, dv, dw, dx int32
	var br, dy, dz, bs, dA, dB, dC, dD, dE, dF, dG, bt, dH, dI, dJ, dK int32
	var dL, dM, az, h, I, dN, aA, dO, aB, bu, dP, dQ, J, dR, aC, bv int32
	var t, bw, u, K, aD, dS, dT, dU, L, dV, bx, ac, by, bz, bA, bB int32
	var aE, ad, aF, dW, ae, af, y, N, O, dX, dY, dZ, P, d0, ag, d1 int32
	var aG, d2, d3, d4, d5, d6, z, d7, d8, d9, ea, eb, ec, aH, aI, aJ int32
	var ah, bC, bD, ed, ee, ef, eg, eh, ei, ej, bE, ek, el, aK, bF, aL int32
	var aM, em, bG, en, eo, bH, ep, eq, er, es, et, eu, ev, A, ew, ex int32
	var ey, bI, ez, bJ, aN, aO, aP, aQ, aR, eA, aS, bK, ai, eB, bL, eC int32
	var eD, eE, eF, eG, bM, eH, eI, aj, bN, eJ, eK, eL, eM, eN, eO, eP int32
	var bO, eQ, eR, ak, eS, bP, aT, eT, eU, B, eV, bQ, eW, bR, eX, eY int32
	var eZ, e0, e1, e2, bS, e3, e4, e5, bT, e6, bU, al, e7, i, j, k int32
	var l, n, o, e8, e9, fa, fb, fc, fd, C, fe, ff, fg int32
	_ = di
	Q = 0
	bV = m.G1
	if bV == 2 {
		goto m
	}
	q = l0
	aU = l1
	aV = l2
	aW = Q
	p = Q
	e = Q
n:
	b6 = m.G1
	if b6 == 2 {
		goto o
	}
	f = Q
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	R = aU
	c = aV
	am = aW
r:
	cg = m.G1
	if R != 0 {
		goto s
	}
	a0 = 1
t:
	an = 0
	ch = m.G1
	if base.B2i32(ch == an)|base.B2i32(f == an) != 0 {
		goto u
	}
	a1 = an
v:
	if a1 != 0 {
		goto w
	}
	S = am
x:
	ck = m.G1
	if ck == 0 {
		goto y
	}
	D = R
	d = S
z:
	co = m.G1
	if D != 0 {
		goto A
	}
	a4 = 1
B:
	if a4 != 0 {
		goto C
	}
	g = q
	bi = D
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	W = bi
F:
	c3 = m.G1
	if c3 == 0 {
		goto G
	}
	Y = W
H:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 3) != 0 {
		goto I
	}
	bo = g
J:
	Z = bo
	aw = Y
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	x = Z
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	G = aw
O:
	dd = m.G1
	if G != 0 {
		goto P
	}
	bq = 1
Q:
	if bq == 0 {
		az = x
		h = G
		I = p
		goto d
	}
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	s = x
S:
	dh = m.G1
	if dh == 0 {
		goto T
	}
	ax = G
	ay = p
U:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 5) != 0 {
		goto V
	}
W:
	az = s
	h = ax
	I = ay
d:
	dN = m.G1
	if dN == 0 {
		goto X
	}
	bv = az
	t = d
	bw = I
Y:
	u = bv
	K = bw
	aD = e
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
	L = aD
ab:
	dV = m.G1
	if dV == 0 {
		goto ac
	}
	bz = u
	bA = K
	bB = L
ad:
	aE = bz
	ad = bA
	aF = bB
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	ae = aE
	af = h
	y = t
	N = ad
	O = aF
e:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	P = ae
ah:
	d0 = m.G1
	if d0 == 0 {
		goto ai
	}
	ag = af
aj:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	bJ = P
al:
	aN = bJ
	aO = ag
	aP = y
	aQ = N
	aR = O
f:
	eA = m.G1
	if eA == 0 {
		goto am
	}
	ai = aN
an:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 9) != 0 {
		goto ao
	}
	bU = ai
ap:
	al = bU
c:
	e7 = m.G1
	if e7 == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	q = b0
	aU = b5
	aV = b1
	aW = b2
	p = b3
	e = b4
	goto n
a:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = o
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 24
	m.StepsLeft = b
	return 0
o:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	f = cc
	goto p
q:
	ce = m.G0
	aX = ce - 32
	m.G0 = aX
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	aY = 127
	aZ = int32(uint32(cf)>>22) & aY
	R = base.B2i32(aZ != aY)
	c = aX
	am = aZ
	goto r
s:
	a0 = cg
	goto t
u:
	a1 = a0
	goto v
w:
	m.StepsLeft = b - 1
	ci = Fn1919(m, q)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		i = q
		j = R
		k = am
		l = p
		n = e
		o = 0
		goto a
	}
	S = ci
	goto x
y:
	a2 = 0
	if S < a2 {
		T = a2
		goto g
	}
	a3 = S & 16777215
	cl = *(*int32)(unsafe.Add(a, _consts[19]))
	if cl <= a3 {
		T = 0
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a3<<4)+uint32(_consts[20])))
	T = cm
g:
	cn = *(*int32)(unsafe.Add(a, uint32(T+72)))
	D = cn & 1
	d = T
	goto z
A:
	a4 = co
	goto B
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 1) != 0 {
		goto ar
	}
	w = q
as:
	cs = m.G1
	if cs == 0 {
		goto at
	}
	ao = D
au:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 2) != 0 {
		goto av
	}
	au = w
aw:
	c0 = m.G1
	if c0 == 0 {
		al = au
		goto c
	}
	g = au
	bi = ao
	goto D
ar:
	m.StepsLeft = b - 1
	cq = Fn5955(m, q, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cr = m.G1
	if cr == a5 {
		i = q
		j = D
		k = d
		l = p
		n = e
		o = a5
		goto a
	}
	w = cq
	goto as
at:
	a6 = 0
	a7 = base.B2i32(w+1073741824 < a6)
	if a7 != a6 {
		ao = a7
		goto au
	}
	a8 = 1
	al = w<<(uint(a8)%32) | a8
	goto c
av:
	ap = 0
	cu = m.G1
	if cu == 2 {
		goto ax
	}
	E = w
	a9 = ap
	ba = ap
ay:
	cC = m.G1
	if cC == 2 {
		goto az
	}
	bb = ap
aA:
	cJ = m.G1
	if cJ == 0 {
		goto aB
	}
	U = a9
	V = ba
aC:
	cL = m.G1
	bd = 0
	if base.B2i32(cL == bd)|base.B2i32(bb == bd) != 0 {
		goto aD
	}
	r = U
aE:
	cO = m.G1
	if cO == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cZ = m.G1
	if cZ == 1 {
		i = w
		j = ao
		k = d
		l = p
		n = e
		o = 2
		goto a
	}
	au = bh
	goto aw
ax:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aq)))
	cA = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	E = cz
	a9 = cA
	ba = cB
	goto ay
aG:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(at))) = E
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = V
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	bh = 0
	goto h
az:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bb = cI
	goto aA
aB:
	bc = E >> 31
	cK = *(*int32)(unsafe.Add(a, _consts[9]))
	U = cK
	V = bc ^ E - bc
	goto aC
aD:
	ar = 1
	m.StepsLeft = b - 1
	cM = Fn1604(m, U, ar, ar)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == ar {
		goto aG
	}
	r = cM
	goto aE
aF:
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if as&16384 != 0 {
		goto aH
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = V
	bf = as
	bg = 1
aI:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = bg
	if E < 0 {
		goto aJ
	}
aK:
	bh = r
	goto h
aH:
	be = as&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	bf = be
	bg = V
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, uint32(r))) = bf & -8193
	goto aK
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)))
	W = base.B2i32(c2&18432 == 2048)
	goto F
G:
	if W != 0 {
		Z = g
		aw = W
		goto K
	}
	if g == 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	F = g + 4
b:
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if X == 0 {
		goto aL
	}
	c4 = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if c4&8220 != 0 {
		goto aM
	}
	bl = X
aN:
	bm = bl
aO:
	Y = bm
	goto H
i:
	switch g {
	case 0:
		F = 18652948
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if g&1 != 0 {
		goto aR
	}
	bj = 18654428
aS:
	F = bj
	goto b
aQ:
	F = 18652944
	goto b
aP:
	F = 18652940
	goto b
aR:
	bj = 18652876
	goto aS
aL:
	bm = 0
	goto aO
aM:
	bk = X
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bk+20)))
	c5 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if c5&8220 != 0 {
		bk = av
		goto aT
	}
	bl = av
	goto aN
I:
	bn = 1
	m.StepsLeft = b - 1
	c7 = Fn5886(m, Y, g, bn)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == bn {
		i = g
		j = Y
		k = d
		l = p
		n = e
		o = 3
		goto a
	}
	bo = c7
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Z
	if d == 0 {
		goto aU
	}
	da = *(*int32)(unsafe.Add(a, uint32(d+68)))
	bp = da & 16777215
aV:
	x = base.B2i32(bp == 1)
	goto M
aU:
	bp = 0
	goto aV
N:
	if x != 0 {
		dc = *(*int32)(unsafe.Add(a, _consts[75]))
		G = dc
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	ae = x
	af = aw
	y = d
	N = p
	O = e
	goto e
P:
	bq = dd
	goto Q
R:
	m.StepsLeft = b - 1
	df = Fn6218(m, d)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		i = x
		j = G
		k = d
		l = p
		n = e
		o = 4
		goto a
	}
	s = df
	goto S
T:
	di = 18654448
	aa = *(*int32)(unsafe.Add(a, _consts[75]))
	if aa != 0 {
		goto aW
	}
	ab = s
aX:
	*(*int32)(unsafe.Add(a, _consts[75])) = ab
	if aa == 0 {
		goto aY
	}
	ax = aa
	ay = ab
	goto U
aW:
	ab = aa
	goto aX
aY:
	az = s
	h = s
	I = ab
	goto d
V:
	dk = m.G1
	if dk == 2 {
		goto aZ
	}
	H = s
a0:
	dr = m.G1
	if dr == 2 {
		goto a1
	}
	br = 0
a2:
	dy = m.G1
	if dy|H != 0 {
		goto a3
	}
j:
	dM = m.G1
	if dM == 1 {
		i = s
		j = ax
		k = d
		l = ay
		n = e
		o = 5
		goto a
	}
	goto W
aZ:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	H = dq
	goto a0
a4:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bt
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = H
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + bt
	goto j
a1:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	br = dx
	goto a2
a3:
	dz = m.G1
	bs = 0
	if base.B2i32(dz == bs)|base.B2i32(br == bs) != 0 {
		goto a5
	}
a6:
	dB = m.G1
	if dB == 0 {
		goto a7
	}
a8:
	goto j
a5:
	m.StepsLeft = b - 1
	Fn5413(m, H)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto a4
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn8210(m, H)
	a = m.M
	b = m.StepsLeft
	goto a8
X:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	dO = base.B2i32(h == aA)
	if h == aA {
		ae = dO
		af = h
		y = d
		N = I
		O = e
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bu = aB + 16
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+1)))
	if dP&32 != 0 {
		goto a9
	}
	J = bu
ba:
	dR = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	aC = dR + J
	if uint32(aC) <= uint32(J) {
		aN = J
		aO = h
		aP = aC
		aQ = I
		aR = e
		goto f
	}
	bv = J
	t = aC
	bw = 0
	goto Y
a9:
	dQ = *(*int32)(unsafe.Add(a, uint32(bu)))
	J = dQ
	goto ba
aa:
	m.StepsLeft = b - 1
	dT = Fn5489(m, h, u, t, u, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		i = u
		j = h
		k = t
		l = K
		n = aD
		o = 6
		goto a
	}
	L = dT
	goto ab
ac:
	if L <= 0 {
		aE = u
		ad = K
		aF = L
		goto ae
	}
	bx = K + 1
	ac = u + L
	by = base.B2i32(uint32(ac) < uint32(t))
	if uint32(ac) < uint32(t) {
		u = ac
		K = bx
		aD = by
		goto Z
	}
	bz = ac
	bA = bx
	bB = by
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ad
	aN = aE
	aO = h
	aP = t
	aQ = ad
	aR = aF
	goto f
ag:
	m.StepsLeft = b - 1
	dY = Fn6218(m, y)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = ae
		j = af
		k = y
		l = N
		n = O
		o = 7
		goto a
	}
	P = dY
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	ag = c + 16
	goto aj
ak:
	aG = 0
	d2 = m.G1
	if d2 == 2 {
		goto bb
	}
	aH = 3646
	aI = ag
	aJ = 3644
	ah = P
	bC = aG
	bD = aG
bc:
	ed = m.G1
	if ed == 2 {
		goto bd
	}
	bE = aG
be:
	ek = m.G1
	if ek == 0 {
		goto bf
	}
	aL = bC
	aM = bD
bg:
	em = m.G1
	bG = 0
	if base.B2i32(em == bG)|base.B2i32(bE == bG) != 0 {
		goto bh
	}
	bH = ah
bi:
	ep = m.G1
	if ep == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ez = m.G1
	if ez == 1 {
		i = P
		j = ag
		k = y
		l = N
		n = O
		o = 8
		goto a
	}
	bJ = bI
	goto al
bb:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 24
	d6 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(z)+20))
	aH = d7
	aI = d8
	aJ = d9
	ah = ea
	bC = ec
	bD = eb
	goto bc
bk:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aL
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 24
	bI = 0
	goto k
bd:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bE = ej
	goto be
bf:
	el = m.G0
	aK = el - 16
	m.G0 = aK
	bF = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bF
	aL = bF
	aM = aK
	goto bg
bh:
	m.StepsLeft = b - 1
	en = Fn2501(m, aL, aH, aI, aJ, ah)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bk
	}
	bH = en
	goto bi
bj:
	m.G0 = aM + 16
	bI = bH
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 28
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if !(uint32(aS) <= 1073741823) {
		ai = aS
		goto an
	}
	bK = 1
	al = aS<<(uint(bK)%32) | bK
	goto c
ao:
	bL = 0
	eC = m.G1
	if eC == 2 {
		goto bl
	}
	aj = ai
	bN = bL
bm:
	eJ = m.G1
	if eJ == 2 {
		goto bn
	}
	bO = bL
bo:
	eQ = m.G1
	if eQ == 0 {
		goto bp
	}
	ak = bN
bq:
	eS = m.G1
	bP = 0
	if base.B2i32(eS == bP)|base.B2i32(bO == bP) != 0 {
		goto br
	}
	B = ak
bs:
	eV = m.G1
	if eV == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e6 = m.G1
	if e6 == 1 {
		i = ai
		j = aO
		k = aP
		l = aQ
		n = aR
		o = 9
		goto a
	}
	bU = bT
	goto ap
bl:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 8
	eG = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(bM)))
	eI = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	aj = eH
	bN = eI
	goto bm
bu:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aj
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = ak
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	bT = 0
	goto l
bn:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bO = eP
	goto bo
bp:
	eR = *(*int32)(unsafe.Add(a, _consts[9]))
	ak = eR
	goto bq
br:
	aT = 1
	m.StepsLeft = b - 1
	eT = Fn1604(m, ak, aT, aT)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == aT {
		goto bu
	}
	B = eT
	goto bs
bt:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if bQ&16384 != 0 {
		goto bv
	}
	eW = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = aj
	bR = 1
bw:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = bR
	bT = B
	goto l
bv:
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ&-16744449 | 32768
	bR = aj
	goto bw
aq:
	m.G0 = c + 32
	m.StepsLeft = b
	return al
}
func Fn6259(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, cn, co, cp, cq, cr, j, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var E, as, aU, O, o, aV, P, F, p, cB, cC, cD, cE, cF, cG, cH int32
	var n, cI, cJ, aW, cK, aX, at, aY, cL, cM, Q, k, cN, cO, au, aZ int32
	var cP, a0, cQ, cR, R, a1, a2, a3, cS, a4, a5, S, av, cT, a6, T int32
	var cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, c4, U, aw, ax, ay int32
	var az, a7, c5, c6, c7, c8, c9, da, db, a8, dc, dd, aA, de, a9, df int32
	var dg, ba, dh, di, dj, dk, dl, dm, dn, A, do, dp, dq, bb, dr, aB int32
	var ds, c, aC, bc, dt, bd, G, V, du, be, aD, dv, bf, bg, W, dw int32
	var bh, dx, dy, dz, dA, dB, dC, dD, g, dE, dF, dG, dH, dI, dJ, dK int32
	var aE, dL, bi, dM, bj, dN, X, dO, Y, dP, dQ, bk, bl, bm, Z, dR int32
	var bn, dS, dT, aa, aF, dU, bo, dV, dW, H, dX, dY, aG, dZ, bp, d0 int32
	var d1, bq, br, d2, d3, d4, d5, d6, bs, d7, d8, d9, ea, eb, bt, bu int32
	var ec, d, ed, bv, ee, aH, bw, ef, aI, I, J, K, eg, h, eh, ei int32
	var ej, aJ, ek, ab, el, bx, by, bz, ac, f, bA, L, bB, em, bC, en int32
	var bD, eo, ep, bE, ad, aK, bF, bG, eq, ae, er, bH, es, et, bI, af int32
	var aL, bJ, bK, eu, ag, aM, bL, bM, aN, ah, ev, ew, ex, aO, ey, bN int32
	var bO, bP, bQ, bR, ez, bS, bT, bU, N, e, bV, B, bW, eA, bX, eB int32
	var bY, eC, eD, bZ, ai, aP, b0, b1, eE, aj, eF, b2, eG, eH, b3, ak int32
	var aQ, b4, b5, eI, al, b6, b7, eJ, am, C, eK, b8, eL, eM, eN, eO int32
	var eP, b9, eQ, eR, an, ca, eS, eT, eU, eV, eW, eX, eY, cb, eZ, e0 int32
	var ao, ap, e1, cc, e2, e3, cd, e4, e5, e6, e7, e8, e9, fa, ce, fb int32
	var fc, fd, cf, fe, aq, ff, fg, fh, aR, fi, aS, cg, ch, ci, cj, ck int32
	var fj, fk, cl, fl, cm, ar, aT, fm, fn, fo, D, fp, q, r, s, t int32
	var u, v, w, x, y, fq, fr, fs, ft, fu, fv, l, fw, fx, fy int32
	i = 0
	cn = m.G1
	if cn == 2 {
		goto o
	}
	E = l0
	as = i
	aU = i
	O = i
	o = i
	aV = i
	P = i
	F = i
	p = i
p:
	cB = m.G1
	if cB == 2 {
		goto q
	}
	n = i
r:
	cI = m.G1
	if cI == 0 {
		goto s
	}
	Q = aU
	k = aV
t:
	cN = m.G1
	if cN == 0 {
		goto u
	}
	S = as
	av = Q
v:
	cT = m.G1
	a6 = 0
	if base.B2i32(cT == a6)|base.B2i32(n == a6) != 0 {
		goto w
	}
	aB = E
x:
	ds = m.G1
	if ds == 0 {
		D = aB
		goto b
	}
	c = aB
	aC = S
	bc = av
y:
	dt = m.G1
	if dt == 0 {
		goto z
	}
	W = bc
A:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	d = P
C:
	ed = m.G1
	if ed == 0 {
		goto D
	}
	I = aC
	J = W
	K = O
E:
	eg = m.G1
	if eg == 0 {
		goto F
	}
	h = F
G:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	aJ = J
I:
	ek = m.G1
	if ek != 0 {
		goto J
	}
	ab = base.B2i32(aJ == 0)
K:
	el = m.G1
	if el == 0 {
		goto L
	}
	by = I
	bz = K
	ac = p
M:
	f = by
	bA = ab
	L = bz
	bB = o
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = m.G1
	if em == 0 {
		goto O
	}
	aN = bA
	ah = bB
P:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
	aO = aN
R:
	ey = m.G1
	if ey == 0 {
		goto S
	}
	bN = f
	bO = aO
	bP = L
	bQ = ah
	bR = ac
T:
	ez = m.G1
	if ez == 0 {
		goto U
	}
	bT = bN
	bU = bP
	N = bR
V:
	e = bT
	bV = bO
	B = bU
	bW = bQ
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = m.G1
	if eA == 0 {
		goto X
	}
	am = bV
	C = bW
Y:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(n == 4) != 0 {
		goto Z
	}
	aq = am
aa:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 5) != 0 {
		goto ab
	}
	aR = aq
ac:
	fi = m.G1
	if fi == 0 {
		goto ad
	}
	aS = e
	cg = aR
	ch = B
	ci = C
	cj = h
	ck = N
ae:
	fj = m.G1
	if fj == 0 {
		goto af
	}
	ar = c
	aT = ch
ag:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(n == 6) != 0 {
		goto ah
	}
ai:
	fo = m.G1
	if fo == 0 {
		goto aj
	}
	D = ar
b:
	fp = m.G1
	if fp == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 36
	cr = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	E = cs
	as = ct
	aU = cA
	O = cu
	o = cv
	aV = cw
	P = cx
	F = cy
	p = cz
	goto p
a:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = y
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = x
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 36
	m.StepsLeft = b
	return 0
q:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	n = cH
	goto r
s:
	cJ = m.G0
	aW = cJ - 32
	m.G0 = aW
	cK = m.G0
	aX = 16
	at = cK - aX
	m.G0 = at
	aY = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aY
	cL = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	cM = Fn6941(m, cL)
	a = m.M
	b = m.StepsLeft
	m.G0 = at + aX
	Q = base.B2i32(cM != 0)
	k = aW
	goto t
u:
	if Q != 0 {
		c = E
		aC = as
		bc = Q
		goto y
	}
	cO = m.G0
	au = cO - 16
	m.G0 = au
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = aZ
	cP = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	a0 = Fn6958(m, cP)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto al
	}
	R = 0
am:
	m.G0 = au + 16
	a1 = 0
	a2 = base.B2i32(R&1 == a1)
	if a2 == a1 {
		goto an
	}
	m.StepsLeft = b - 1
	cS = Fn6298(m, R)
	a = m.M
	b = m.StepsLeft
	a4 = a2
	a5 = cS
ao:
	S = a5
	av = a4
	goto v
al:
	cQ = *(*int32)(unsafe.Add(a, uint32(a0+8)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ+32)))
	R = cR
	goto am
an:
	a3 = R << 8
	a4 = a3
	a5 = a3 | 14
	goto ao
w:
	T = 0
	cU = m.G1
	if cU == 2 {
		goto ap
	}
	U = E
	aw = S
	ax = T
	ay = T
	az = 3688
	a7 = T
aq:
	c5 = m.G1
	if c5 == 2 {
		goto ar
	}
	a8 = T
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	aA = a7
au:
	de = m.G1
	a9 = 0
	if base.B2i32(de == a9)|base.B2i32(a8 == a9) != 0 {
		goto av
	}
	ba = U
aw:
	dh = m.G1
	if dh == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dr = m.G1
	if dr == 1 {
		q = E
		r = S
		s = av
		t = O
		u = o
		v = P
		w = F
		x = p
		y = 0
		goto a
	}
	aB = bb
	goto x
ap:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 24
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	U = cZ
	aw = c0
	ax = c1
	ay = c2
	az = c3
	a7 = c4
	goto aq
ay:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = aA
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	bb = 0
	goto j
ar:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	a8 = db
	goto as
at:
	m.StepsLeft = b - 1
	dd = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	aA = dd
	goto au
av:
	m.StepsLeft = b - 1
	df = Fn2194(m, U, aw, ax, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		goto ay
	}
	ba = df
	goto aw
ax:
	bb = ba
	goto j
z:
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	G = c + 4
c:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if V == 0 {
		goto az
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if du&8220 != 0 {
		goto aA
	}
	bf = V
aB:
	bg = bf
aC:
	W = bg
	goto A
k:
	switch c {
	case 0:
		G = 18652948
		goto c
	default:
	case 2:
		goto aD
	case 6:
		goto aE
	}
	if c&1 != 0 {
		goto aF
	}
	bd = 18654428
aG:
	G = bd
	goto c
aE:
	G = 18652944
	goto c
aD:
	G = 18652940
	goto c
aF:
	bd = 18652876
	goto aG
az:
	bg = 0
	goto aC
aA:
	be = V
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(be+20)))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if dv&8220 != 0 {
		be = aD
		goto aH
	}
	bf = aD
	goto aB
B:
	bh = 0
	dx = m.G1
	if dx == 2 {
		goto aI
	}
	g = W
aJ:
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	aE = bh
aL:
	dL = m.G1
	if dL != 0 {
		goto aM
	}
	bi = base.B2i32(g == 0)
aN:
	dM = m.G1
	if dM == 0 {
		goto aO
	}
aP:
	dU = m.G1
	bo = 0
	if base.B2i32(dU == bo)|base.B2i32(aE == bo) != 0 {
		goto aQ
	}
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	H = g
d:
	dX = m.G1
	if dX == 0 {
		goto aT
	}
	aG = H
aU:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aE == 1) != 0 {
		goto aV
	}
aW:
	d1 = m.G1
	if d1 == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bu = 1
	ec = m.G1
	if ec == bu {
		q = c
		r = aC
		s = W
		t = O
		u = o
		v = P
		w = F
		x = p
		y = bu
		goto a
	}
	d = bt
	goto C
aI:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	g = dD
	goto aJ
m:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = br
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + bs
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bq
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + bs
	bt = 0
	goto l
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	aE = dK
	goto aL
aM:
	bi = bh
	goto aN
aO:
	if bi != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if bj&31 != 2 {
		goto e
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(g+94))))
	if dN&32 == 0 {
		goto aY
	}
	bk = g
	bl = bj
aZ:
	if bl&65536 != 0 {
		goto a0
	}
	bm = 96
a1:
	Z = *(*int32)(unsafe.Add(a, uint32(bm+bk)))
	dR = base.B2i32(Z == 2)
	if Z == 2 {
		H = dR
		goto d
	}
	bn = Z + 20
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if dS&1 == 0 {
		goto a2
	}
	aa = bn
a3:
	if aa == 0 {
		H = aa
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aF == 2 {
		H = aF
		goto d
	}
	bt = aF
	goto l
e:
	goto aP
aY:
	X = g
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(X)))
	if dO&8223 != 8194 {
		H = X
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn4409(m, X)
	a = m.M
	b = m.StepsLeft
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(Y+94))))
	if dP&32 == 0 {
		X = Y
		goto a4
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	bk = Y
	bl = dQ
	goto aZ
a0:
	bm = 104
	goto a1
a2:
	dT = *(*int32)(unsafe.Add(a, uint32(bn)))
	aa = dT
	goto a3
aQ:
	m.StepsLeft = b - 1
	Fn2348(m, g, 2)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bq = g
		br = 0
		goto m
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	dY = *(*int32)(unsafe.Add(a, _consts[50]))
	aG = dY
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn2345(m, aG, 16794200, 0)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d0 = m.G1
	if d0 == bp {
		bq = aG
		br = bp
		goto m
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&1040384 != 0 {
		goto a5
	}
	ee = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = ee
a6:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&8192 != 0 {
		goto a7
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aI = ef
a8:
	I = aI
	J = base.B2i32(aH != aI)
	K = aH
	goto E
a5:
	aH = int32(uint32(bv)>>13) & 127
	goto a6
a7:
	aI = int32(uint32(bw)>>15) & 127
	goto a8
F:
	if J != 0 {
		aS = I
		cg = J
		ch = K
		ci = o
		cj = F
		ck = p
		goto ae
	}
	h = c + 16
	goto G
H:
	m.StepsLeft = b - 1
	ei = Fn4780(m)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		q = c
		r = I
		s = J
		t = K
		u = o
		v = d
		w = h
		x = p
		y = 2
		goto a
	}
	aJ = ei
	goto I
J:
	ab = aJ
	goto K
L:
	if ab != 0 {
		bN = I
		bO = ab
		bP = K
		bQ = o
		bR = p
		goto T
	}
	bx = 0
	by = bx
	bz = bx
	ac = c + 20
	goto M
O:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&1040384 == 0 {
		goto a9
	}
	if uint32(int32(uint32(bC)>>13)&127) <= uint32(f) {
		D = c
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH&8192 != 0 {
		goto ba
	}
	es = *(*int32)(unsafe.Add(a, uint32(d+20)))
	et = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bI = es
	af = et
bb:
	aL = 2
	if af == 0 {
		ag = aL
		goto f
	}
	if f < 0 {
		goto bc
	}
	if af <= f {
		ag = aL
		goto f
	}
	bK = f
bd:
	eu = *(*int32)(unsafe.Add(a, uint32(bI+bK<<2)))
	ag = eu
f:
	aM = ag
	bL = h
be:
	bM = *(*int32)(unsafe.Add(a, uint32(bL+L)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	aN = bM
	ah = aM
	goto P
a9:
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	if en <= f {
		D = c
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&8192 != 0 {
		goto bf
	}
	eo = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ep = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bE = eo
	ad = ep
bg:
	aK = 2
	if ad == 0 {
		ae = aK
		goto g
	}
	if f < 0 {
		goto bh
	}
	if ad <= f {
		ae = aK
		goto g
	}
	bG = f
bi:
	eq = *(*int32)(unsafe.Add(a, uint32(bE+bG<<2)))
	ae = eq
g:
	er = *(*int32)(unsafe.Add(a, uint32(ac)))
	aM = ae
	bL = er
	goto be
bf:
	bE = d + 12
	ad = int32(uint32(bD)>>15) & 127
	goto bg
bh:
	bF = ad + f
	if 0 <= bF {
		bG = bF
		goto bi
	}
	ae = aK
	goto g
ba:
	bI = d + 12
	af = int32(uint32(bH)>>15) & 127
	goto bb
bc:
	bJ = af + f
	if 0 <= bJ {
		bK = bJ
		goto bd
	}
	ag = aL
	goto f
Q:
	m.StepsLeft = b - 1
	ew = Fn7131(m, 2, k)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		q = c
		r = f
		s = aN
		t = L
		u = ah
		v = d
		w = h
		x = ac
		y = 3
		goto a
	}
	aO = ew
	goto R
S:
	f = f + 1
	bA = aO
	L = L + 4
	bB = ah
	goto N
U:
	bS = 0
	bT = bS
	bU = bS
	N = c + 20
	goto V
X:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if bX&1040384 == 0 {
		goto bj
	}
	if uint32(int32(uint32(bX)>>13)&127) <= uint32(e) {
		D = c
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2&8192 != 0 {
		goto bk
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d+20)))
	eH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	b3 = eG
	ak = eH
bl:
	aQ = 2
	if ak == 0 {
		al = aQ
		goto h
	}
	if e < 0 {
		goto bm
	}
	if ak <= e {
		al = aQ
		goto h
	}
	b5 = e
bn:
	eI = *(*int32)(unsafe.Add(a, uint32(b3+b5<<2)))
	al = eI
h:
	b6 = al
	b7 = h
bo:
	eJ = *(*int32)(unsafe.Add(a, uint32(b7+B)))
	am = eJ
	C = b6
	goto Y
bj:
	eB = *(*int32)(unsafe.Add(a, uint32(h)))
	if eB <= e {
		D = c
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if bY&8192 != 0 {
		goto bp
	}
	eC = *(*int32)(unsafe.Add(a, uint32(d+20)))
	eD = *(*int32)(unsafe.Add(a, uint32(d+12)))
	bZ = eC
	ai = eD
bq:
	aP = 2
	if ai == 0 {
		aj = aP
		goto i
	}
	if e < 0 {
		goto br
	}
	if ai <= e {
		aj = aP
		goto i
	}
	b1 = e
bs:
	eE = *(*int32)(unsafe.Add(a, uint32(bZ+b1<<2)))
	aj = eE
i:
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	b6 = aj
	b7 = eF
	goto bo
bp:
	bZ = d + 12
	ai = int32(uint32(bY)>>15) & 127
	goto bq
br:
	b0 = ai + e
	if 0 <= b0 {
		b1 = b0
		goto bs
	}
	aj = aP
	goto i
bk:
	b3 = d + 12
	ak = int32(uint32(b2)>>15) & 127
	goto bl
bm:
	b4 = ak + e
	if 0 <= b4 {
		b5 = b4
		goto bn
	}
	al = aQ
	goto h
Z:
	b8 = 0
	eL = m.G1
	if eL == 2 {
		goto bt
	}
	an = am
	ca = b8
bu:
	eS = m.G1
	if eS == 2 {
		goto bv
	}
	cb = b8
bw:
	eZ = m.G1
	if eZ == 0 {
		goto bx
	}
	ap = ca
by:
	e1 = m.G1
	cc = 0
	if base.B2i32(e1 == cc)|base.B2i32(cb == cc) != 0 {
		goto bz
	}
	cd = an
bA:
	e4 = m.G1
	if e4 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		q = c
		r = e
		s = am
		t = B
		u = C
		v = d
		w = h
		x = N
		y = 4
		goto a
	}
	aq = cf
	goto aa
bt:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 8
	eP = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	eR = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	an = eQ
	ca = eR
	goto bu
bC:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = 0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = ap
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 8
	cf = 0
	goto n
bv:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	cb = eY
	goto bw
bx:
	e0 = m.G0
	ao = e0 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ao))) = C
	ap = ao
	goto by
bz:
	m.StepsLeft = b - 1
	e2 = Fn1416(m, 2, ap)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		goto bC
	}
	cd = e2
	goto bA
bB:
	m.G0 = ap + 16
	cf = cd
	goto n
ab:
	m.StepsLeft = b - 1
	fg = Fn7129(m, aq)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		q = c
		r = e
		s = aq
		t = B
		u = C
		v = d
		w = h
		x = N
		y = 5
		goto a
	}
	aR = fg
	goto ac
ad:
	e = e + 1
	bV = aR
	B = B + 4
	bW = C
	goto W
af:
	fk = *(*int32)(unsafe.Add(a, _consts[50]))
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl&1040384 != 0 {
		goto bD
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cm = fl
bE:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = cm
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aS
	ar = k + 16
	aT = fk
	goto ag
bD:
	cm = int32(uint32(cl)>>13) & 127
	goto bE
ah:
	m.StepsLeft = b - 1
	Fn2345(m, aT, 16934784, ar)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		q = ar
		r = aS
		s = cg
		t = aT
		u = ci
		v = d
		w = cj
		x = ck
		y = 6
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.G0 = k + 32
	m.StepsLeft = b
	return D
}
func Fn6604(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, a4, a5, a6, a7, a8, v, a9, ba, bb, bc, bd, be, c, ax, ay int32
	var ab, r, ac, bf, bg, bh, bi, bj, bk, bl, f, bm, az, aA, ad, e int32
	var bn, aB, C, bo, bp, bq, br, bs, D, bt, bu, bv, bw, bx, n, E int32
	var F, aC, aD, by, bz, bA, bB, bC, bD, bE, Q, bF, bG, aE, w, G int32
	var bH, bI, aF, aG, ae, H, I, bJ, R, af, ag, bK, aH, bL, bM, aI int32
	var bN, aJ, bO, S, bP, J, K, L, bQ, aK, bR, bS, aL, aM, aN, bT int32
	var bU, bV, ah, bW, bX, bY, ai, aj, ak, al, bZ, b0, b1, b2, b3, b4 int32
	var N, b5, b6, b7, aO, b8, d, b9, aP, T, x, ca, y, cb, cc, cd int32
	var aQ, ce, am, cf, an, cg, ch, ci, ao, cj, ap, ck, cl, cm, aR, U int32
	var cn, aS, co, V, s, cp, aT, W, o, cq, aU, cr, aV, aW, aq, cs int32
	var ct, cu, X, cv, aX, Y, cw, aY, ar, cx, z, t, cy, cz, cA, cB int32
	var as, cC, at, cD, cE, cF, au, cG, av, cH, cI, cJ, aZ, O, P, cK int32
	var cL, cM, cN, Z, p, A, aa, cO, cP, cQ, aw, cR, a0, q, a1, a2 int32
	var cS, cT, cU, a3, cV, g, h, i, j, k, l, cW, cX, cY, cZ, c0 int32
	var c1, B, c2, c3, c4 int32
	u = 0
	a4 = m.G1
	if a4 == 2 {
		goto h
	}
	c = l0
	ax = u
	ay = u
	ab = u
	r = u
	ac = u
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	f = u
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	ad = ax
	e = ay
m:
	bn = m.G1
	aB = 0
	if base.B2i32(bn == aB)|base.B2i32(f == aB) != 0 {
		goto n
	}
	d = ac
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	T = ad
	x = ab
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	y = T
s:
	cb = m.G1
	if cb == 0 {
		goto t
	}
u:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	am = y
w:
	cf = m.G1
	if cf == 0 {
		U = am
		goto c
	}
	an = am
x:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	ao = an
z:
	cj = m.G1
	if cj == 0 {
		U = ao
		goto c
	}
	ap = ao
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	aR = ap
C:
	U = aR
c:
	cn = m.G1
	if cn == 0 {
		goto D
	}
	V = U
	s = x
E:
	cp = m.G1
	if cp == 0 {
		goto F
	}
	W = V
	o = r
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	aq = W
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	X = aq
K:
	cv = m.G1
	if X != 0 {
		goto L
	}
	aX = 1
M:
	if aX == 0 {
		O = X
		P = o
		goto b
	}
	Y = X
d:
	cw = m.G1
	if cw == 0 {
		goto N
	}
	z = Y
	t = o
O:
	cy = m.G1
	if cy == 0 {
		goto P
	}
Q:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	as = z
S:
	cC = m.G1
	if cC == 0 {
		O = as
		P = t
		goto b
	}
	at = as
T:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	au = at
V:
	cG = m.G1
	if cG == 0 {
		O = au
		P = t
		goto b
	}
	av = au
W:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	aZ = av
Y:
	O = aZ
	P = t
b:
	cK = m.G1
	if cK == 0 {
		goto Z
	}
	Z = O
	p = s
	A = P
	aa = d
aa:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	aw = c
ac:
	cR = m.G1
	if cR == 0 {
		goto ad
	}
ae:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 9) != 0 {
		goto af
	}
	a3 = p
ag:
	cV = m.G1
	if cV == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	be = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = a9
	ax = be
	ay = ba
	ab = bb
	r = bc
	ac = bd
	goto i
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = l
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = k
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	f = bl
	goto k
l:
	az = m.G0
	aA = az - 48
	m.G0 = aA
	ad = az
	e = aA
	goto m
n:
	C = 0
	bo = m.G1
	if bo == 2 {
		goto ai
	}
	n = c
	E = C
	F = C
	aC = C
	aD = C
aj:
	by = m.G1
	if by == 2 {
		goto ak
	}
	Q = C
al:
	bF = m.G1
	if bF == 0 {
		goto am
	}
	w = aC
	G = aD
an:
	bH = m.G1
	if bH == 0 {
		goto ao
	}
	ae = E
	H = F
	I = w
ap:
	bJ = m.G1
	if bJ == 0 {
		goto aq
	}
	ag = ae
ar:
	bK = m.G1
	aH = 0
	if base.B2i32(bK == aH)|base.B2i32(Q == aH) != 0 {
		goto as
	}
at:
	bM = m.G1
	if bM == 0 {
		goto au
	}
	aI = ag
av:
	bN = m.G1
	if bN == 0 {
		goto aw
	}
	J = aI
	K = H
	L = I
e:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(Q == 1) != 0 {
		goto ax
	}
ay:
	bS = m.G1
	if bS == 0 {
		goto az
	}
	aL = J
	aM = K
	aN = L
aA:
	bT = m.G1
	if bT == 0 {
		goto aB
	}
	ah = aL
aC:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(Q == 2) != 0 {
		goto aD
	}
aE:
	bY = m.G1
	if bY == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b8 = m.G1
	if b8 == 1 {
		g = c
		h = ad
		i = ab
		j = r
		k = ac
		l = 0
		goto a
	}
	d = aO
	goto o
ai:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	bu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(D)+16))
	n = bt
	E = bu
	F = bx
	aC = bv
	aD = bw
	goto aj
f:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = al
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aj
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aO = 0
	goto g
ak:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	Q = bE
	goto al
am:
	bG = m.G0
	aE = bG - 16
	m.G0 = aE
	w = base.B2i32(n == 0)
	G = aE
	goto an
ao:
	if w != 0 {
		J = E
		K = F
		L = w
		goto e
	}
	if n&3 != 0 {
		J = E
		K = F
		L = w
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if bI&31 != 12 {
		J = E
		K = F
		L = w
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n+16)))
	aG = aF & -2
	ae = aG
	H = aF
	I = aG
	goto ap
aq:
	R = ae
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 18008752 {
		aI = R
		goto av
	}
	af = *(*int32)(unsafe.Add(a, uint32(R+52)))
	if af != 0 {
		R = af
		goto aG
	}
	ag = af
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2371(m, I, 18008752)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		ai = ag
		aj = H
		ak = I
		al = 0
		goto f
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	aJ = n + 20
	if H&1 == 0 {
		goto aH
	}
	S = aJ
aI:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(S+28))))
	if bP&14336 == 6144 {
		aL = S
		aM = H
		aN = I
		goto aA
	}
	m.G0 = G + 16
	aO = S
	goto g
aH:
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	S = bO
	goto aI
ax:
	m.StepsLeft = b - 1
	Fn2372(m, n, 16859712)
	a = m.M
	b = m.StepsLeft
	aK = 1
	bR = m.G1
	if bR == aK {
		ai = J
		aj = K
		ak = L
		al = aK
		goto f
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bU = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	bV = Fn4410(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	ah = bU
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16958983, G)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ai = ah
		aj = aM
		ak = aN
		al = 2
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	T = aP & 16384
	x = aP
	goto q
r:
	if T != 0 {
		U = T
		goto c
	}
	y = int32(uint32(x)>>11)&7 - 1
	goto s
t:
	switch y {
	case 0:
	case 1:
		an = y
		goto x
	default:
		ap = y
		goto A
	}
	goto u
v:
	m.StepsLeft = b - 1
	cd = Fn6568(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	ce = m.G1
	if ce == aQ {
		g = c
		h = y
		i = x
		j = r
		k = d
		l = aQ
		goto a
	}
	am = cd
	goto w
y:
	m.StepsLeft = b - 1
	ch = Fn6585(m, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = c
		h = an
		i = x
		j = r
		k = d
		l = 2
		goto a
	}
	ao = ch
	goto z
B:
	m.StepsLeft = b - 1
	cl = Fn6586(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = c
		h = ap
		i = x
		j = r
		k = d
		l = 3
		goto a
	}
	aR = cl
	goto C
D:
	aS = d + 24
	co = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	V = co & 511
	s = aS
	goto E
F:
	if V != 0 {
		O = V
		P = r
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	W = base.B2i32(aT == 2)
	o = aT
	goto G
H:
	if W != 0 {
		Y = W
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, _consts[76]))
	cr = base.B2i32(o == aU)
	if o == aU {
		Y = cr
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[77]))
	aW = base.B2i32(o == aV)
	if o == aV {
		Y = aW
		goto d
	}
	aq = aW
	goto I
J:
	m.StepsLeft = b - 1
	ct = Fn6647(m, o, c)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		g = c
		h = aq
		i = s
		j = o
		k = d
		l = 4
		goto a
	}
	X = ct
	goto K
L:
	aX = cv
	goto M
N:
	aY = d + 28
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	cx = ar & 49151
	*(*uint16)(unsafe.Add(a, uint32(aY))) = uint16(cx)
	z = int32(uint32(ar)>>11)&7 - 1
	t = ar
	goto O
P:
	switch z {
	case 0:
	case 1:
		at = z
		goto T
	default:
		av = z
		goto W
	}
	goto Q
R:
	m.StepsLeft = b - 1
	cA = Fn6568(m, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = c
		h = z
		i = s
		j = t
		k = d
		l = 5
		goto a
	}
	as = cA
	goto S
U:
	m.StepsLeft = b - 1
	cE = Fn6585(m, c)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = c
		h = at
		i = s
		j = t
		k = d
		l = 6
		goto a
	}
	au = cE
	goto V
X:
	m.StepsLeft = b - 1
	cI = Fn6586(m, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = c
		h = av
		i = s
		j = t
		k = d
		l = 7
		goto a
	}
	aZ = cI
	goto Y
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(s)))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	cN = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Z = e + 36
	p = cL
	A = cM
	aa = cN
	goto aa
ab:
	m.StepsLeft = b - 1
	cP = Fn6620(m, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		g = c
		h = Z
		i = p
		j = A
		k = aa
		l = 8
		goto a
	}
	aw = cP
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw
	*(*int32)(unsafe.Add(a, uint32(e+20))) = aa
	if A&1536 != 0 {
		goto aJ
	}
	a0 = 0
aK:
	*(*int32)(unsafe.Add(a, uint32(e+32))) = a0
	q = 1
	*(*int32)(unsafe.Add(a, uint32(e+28))) = p<<(uint(q)%32)&1022 | q
	*(*int32)(unsafe.Add(a, uint32(e+24))) = int32(uint32(A)>>5)&14 | q
	*(*int32)(unsafe.Add(a, uint32(e+16))) = int32(uint32(p)>>8)&30 | q
	a1 = 62
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = int32(uint32(p)>>12)&a1 | q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = int32(uint32(p)>>17)&a1 | q
	a2 = 126
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(p)>>22)&a2 | q
	*(*int32)(unsafe.Add(a, uint32(e))) = A<<(uint(q)%32)&a2 | q
	goto ae
aJ:
	a0 = 6
	goto aK
af:
	m.StepsLeft = b - 1
	cT = Fn1416(m, 10, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		g = aw
		h = Z
		i = p
		j = A
		k = aa
		l = 9
		goto a
	}
	a3 = cT
	goto ag
ah:
	m.G0 = e + 48
	m.StepsLeft = b
	return a3
}
func Fn6643(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, es, et, eu, ev, ew, Z, ex, ey, ez, eA, eB, bD, aj, O, al int32
	var P, eC, eD, eE, eF, eG, eH, eI, h, eJ, aA, eK, am, eL, eM, cz int32
	var aB, eN, eO, eP, eQ, eR, aC, eS, eT, eU, cA, cB, cC, eV, eW, eX int32
	var eY, eZ, e0, e1, bE, e2, e3, bF, cD, e4, aD, aE, bG, e5, cE, e6 int32
	var e7, Q, e8, bH, e9, fa, fb, cF, fc, fd, cG, cH, cI, fe, ff, fg int32
	var fh, fi, fj, aF, fk, fl, fm, cJ, fn, bI, fo, aG, fp, fq, aH, fr int32
	var fs, ft, fu, fv, aI, fw, fx, fy, cK, cL, cM, fz, fA, fB, fC, fD int32
	var fE, fF, bJ, fG, fH, bK, cN, fI, aJ, aK, bL, fJ, cO, fK, fL, R int32
	var fM, bM, fN, fO, fP, cP, fQ, fR, cQ, cR, cS, fS, fT, fU, fV, fW int32
	var fX, aL, fY, fZ, f0, cT, cU, f1, c, f2, aM, f3, f4, f5, f6, f7 int32
	var aN, f8, f9, ga, cV, cW, cX, gb, gc, gd, ge, gf, gg, gh, bN, gi int32
	var gj, bO, cY, gk, aO, aP, bP, gl, cZ, gm, gn, S, gp, bQ, gq, gr int32
	var gs, c0, gt, gu, c1, c2, c3, gv, gw, gx, gy, gz, gA, aQ, gB, gC int32
	var gD, c4, gE, E, gF, aR, gG, bR, c5, T, an, F, gH, gI, bS, gJ int32
	var gK, gL, gM, gN, bT, gO, gP, gQ, ao, c6, c7, gR, gS, gT, gU, gV int32
	var gW, gX, c8, gY, c9, gZ, aS, aT, g0, da, bU, g1, g2, aa, g3, bV int32
	var db, g4, dc, dd, g5, g6, g7, g8, g9, ha, bW, hb, hc, hd, de, he int32
	var bX, hf, aU, hg, ap, df, dg, aq, aV, aW, aX, hh, bY, hi, hj, hk int32
	var hl, hm, aY, hn, ho, hp, hq, i, U, dh, di, hr, hs, ht, hu, hv int32
	var hw, hx, ar, hy, hz, bZ, aZ, a0, hA, dj, dk, dl, b0, hB, dm, hC int32
	var hD, b1, hE, o, a1, hF, as, hG, hH, a2, hI, b2, hJ, hK, b3, hL int32
	var ab, hM, hN, hO, b4, hP, hQ, hR, dn, b5, hS, a3, a4, a5, a6, hT int32
	var hU, hV, hW, hX, hY, a7, hZ, h0, h1, do, h2, dp, e, ac, ad, ae int32
	var h3, h4, h5, h6, dq, dr, p, q, r, h7, ds, G, a8, h8, dt, du int32
	var dv, b6, h9, b7, ia, ib, ic, id, ie, a9, ig, ih, ii, ij, j, V int32
	var dw, dx, ik, il, im, in, io, ip, iq, at, ir, is, b8, ba, bb, it int32
	var dy, dz, dA, b9, iu, dB, iv, iw, ca, ix, s, bc, iy, au, iz, iA int32
	var bd, iB, cb, iC, iD, cc, iE, af, iF, iG, iH, cd, iI, iJ, iK, dC int32
	var ce, iL, be, bf, bg, bh, iM, iN, iO, iP, iQ, iR, bi, iS, iT, iU int32
	var dD, iV, f, iW, iX, dE, dF, iY, dG, dH, iZ, av, aw, bj, cf, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, bk, i8, i9, ja, jb, jc, jd, je, jf int32
	var dI, dJ, jg, jh, dK, ji, jj, jk, jl, jm, jn, dL, jo, jp, jq, jr int32
	var js, dM, jt, cg, ju, ag, ax, jv, bl, jw, jx, jy, jz, jA, bm, jB int32
	var jC, jD, dN, dO, dP, jE, jF, jG, jH, jI, jJ, jK, ch, jL, jM, ci int32
	var dQ, jN, bn, bo, cj, jO, dR, jP, jQ, W, jR, ck, jS, jT, jU, dS int32
	var jV, jW, dT, dU, dV, jX, jY, jZ, j0, j1, j2, bp, j3, j4, j5, dW int32
	var j6, X, j7, cl, j8, j9, ka, kb, kc, bq, kd, ke, kf, kg, k, Y int32
	var dX, dY, kh, ki, kj, kk, kl, km, kn, ay, ko, kp, cm, br, bs, kq int32
	var dZ, d0, d1, cn, kr, d2, ks, kt, co, ku, t, bt, kv, az, kw, kx int32
	var bu, ky, cp, kz, kA, cq, kB, ah, kC, kD, kE, cr, kF, kG, kH, d3 int32
	var cs, kI, bv, bw, bx, by, kJ, kK, kL, kM, kN, kO, bz, kP, kQ, kR int32
	var d4, kS, l, kT, kU, kV, kW, d5, u, H, I, J, K, kX, d6, d7 int32
	var d8, d9, ea, kY, eb, kZ, k0, k1, k2, k3, k4, k5, ec, k6, k7, k8 int32
	var k9, la, lb, lc, ed, ld, le, ct, lf, ee, ef, lg, lh, li, lj, lk int32
	var ll, lm, eg, ln, lo, lp, lq, lr, ls, lt, v, w, x, y, z, A int32
	var lu, lv, lw, lx, ly, lz, ai, lA, lB, lC int32
	var eh, lD, ei, ej, ek, bA, el, cu, em, en, d, eo, n, L, ep, B int64
	var lE, bB, bC, lF, cv, eq, g, lG, cw, lH, cx, C, lI, cy, N, er float64
	var D float64
	ak = 0
	eh = 0
	es = m.G1
	if es == 2 {
		goto K
	}
	bD = l0
	aj = ak
	O = ak
	al = ak
	P = ak
	ei = eh
	bB = float64(0)
L:
	eC = m.G1
	if eC == 2 {
		goto M
	}
	h = ak
N:
	eJ = m.G1
	if eJ == 0 {
		goto O
	}
	aA = bD
	bA = ei
	el = eh
P:
	eK = m.G1
	if eK == 0 {
		goto Q
	}
	am = aA
	d = bA
	eo = el
R:
	eL = m.G1
	if eL == 0 {
		goto S
	}
	bC = bB
T:
	eM = m.G1
	cz = 0
	if base.B2i32(eM == cz)|base.B2i32(h == cz) != 0 {
		goto U
	}
	bI = am
V:
	fo = m.G1
	if fo == 0 {
		goto W
	}
	aG = bI
	eq = bC
X:
	fp = m.G1
	if fp != 0 {
		goto Y
	}
	g = base.F64_convert_i64_s(d)
Z:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(h == 1) != 0 {
		goto aa
	}
	c = al
ab:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(h == 2) != 0 {
		goto ac
	}
	E = aG
ad:
	gF = m.G1
	if gF != 0 {
		goto ae
	}
	aR = base.B2i32(E&c&1 == 0)
af:
	gG = m.G1
	if gG == 0 {
		goto ag
	}
	T = aR
	an = O
	F = P
ah:
	gH = m.G1
	if gH == 0 {
		goto ai
	}
aj:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
	bX = E
al:
	hf = m.G1
	if hf == 0 {
		e = bX
		ac = T
		ad = an
		ae = F
		goto r
	}
	aU = bX
s:
	hg = m.G1
	if hg == 0 {
		goto am
	}
	aq = aU
	aV = T
	aW = an
	aX = F
t:
	hh = m.G1
	if base.B2i32(hh == 0)|base.B2i32(h == 4) != 0 {
		goto an
	}
	dp = aq
ao:
	e = dp
	ac = aV
	ad = aW
	ae = aX
r:
	h3 = m.G1
	if h3 == 0 {
		goto ap
	}
	dq = e
	dr = ac
	p = ad
	q = c
	r = ae
	n = d
	C = g
aq:
	h7 = m.G1
	if h7 == 0 {
		goto ar
	}
	G = dq
	a8 = dr
as:
	h8 = m.G1
	if h8 == 0 {
		goto at
	}
	b6 = a8
au:
	h9 = m.G1
	if base.B2i32(h9 == 0)|base.B2i32(h == 5) != 0 {
		goto av
	}
	f = G
aw:
	iW = m.G1
	if iW == 0 {
		goto ax
	}
	bj = f
	cf = b6
ay:
	i0 = m.G1
	if base.B2i32(i0 == 0)|base.B2i32(h == 6) != 0 {
		goto az
	}
	cg = bj
aA:
	ju = m.G1
	if ju == 0 {
		goto aB
	}
	ag = cg
	ax = cf
k:
	jv = m.G1
	if base.B2i32(jv == 0)|base.B2i32(h == 7) != 0 {
		goto aC
	}
	X = ax
aD:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(h == 8) != 0 {
		goto aE
	}
	l = ag
aF:
	kT = m.G1
	if kT == 0 {
		goto aG
	}
	d5 = l
aH:
	u = d5
	H = X
	I = p
	J = q
	K = r
	L = n
	N = C
b:
	kX = m.G1
	if kX == 0 {
		goto aI
	}
	d6 = u
	d7 = H
	d8 = I
	d9 = J
	ea = K
	ep = L
	er = N
aJ:
	kY = m.G1
	if base.B2i32(kY == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
aL:
	lt = m.G1
	if lt == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
K:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 36
	ew = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(Z)))
	lD = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	lE = *(*float64)(unsafe.Add(a, uint32(Z)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	eB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bD = ex
	aj = eB
	O = ey
	al = ez
	P = eA
	ei = lD
	bB = lE
	goto L
a:
	lu = m.G2
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = A
	lw = m.G2
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lw))) = ly + 4
	lz = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(ai)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(ai)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(ai)+32)) = z
	lA = m.G2
	lB = m.G2
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = lC + 36
	m.StepsLeft = b
	return 0
M:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	h = eI
	goto N
O:
	ej = *(*int64)(unsafe.Add(a, uint32(bD)))
	ek = ej & 1
	aA = base.B2i32(ek == 0)
	bA = ej
	el = ek
	goto P
Q:
	if aA != 0 {
		dq = aA
		dr = aj
		p = O
		q = al
		r = P
		n = bA
		C = bB
		goto aq
	}
	cu = bA >> 1
	em = 1000000000
	en = base.I64_div_s(cu, em)
	am = base.B2i32(en*em != cu)
	d = cu
	eo = en
	goto R
S:
	if am != 0 {
		aG = am
		eq = bB
		goto X
	}
	bC = base.F64_convert_i64_s(eo)
	goto T
U:
	aB = 0
	eN = m.G1
	if eN == 2 {
		goto aN
	}
	cv = bC
	cA = aB
	cB = aB
	cC = aB
aO:
	eV = m.G1
	if eV == 2 {
		goto aP
	}
	bE = aB
aQ:
	e2 = m.G1
	if e2 == 0 {
		goto aR
	}
	aD = cA
	aE = cB
	bG = cC
aS:
	e5 = m.G1
	cE = 0
	if base.B2i32(e5 == cE)|base.B2i32(bE == cE) != 0 {
		goto aT
	}
	Q = aD
aU:
	e8 = m.G1
	if e8 == 0 {
		goto aV
	}
	bH = aE
aW:
	e9 = m.G1
	if e9 == 0 {
		goto aX
	}
aY:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(bE == 1) != 0 {
		goto aZ
	}
c:
	fd = m.G1
	if fd == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	fn = m.G1
	if fn == 1 {
		v = am
		w = aj
		x = O
		y = al
		z = P
		B = d
		D = bC
		A = 0
		goto a
	}
	bI = cJ
	goto V
aN:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 20
	eR = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eR)))
	lF = *(*float64)(unsafe.Add(a, uint32(aC)))
	eS = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	cv = lF
	cA = eU
	cB = eS
	cC = eT
	goto aO
v:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = cI
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*float64)(unsafe.Add(a, uint32(aF))) = cv
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = bG
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 20
	cJ = 0
	goto u
aP:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	bE = e1
	goto aQ
aR:
	e3 = m.G0
	bF = e3 - 16
	m.G0 = bF
	cD = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cD
	e4 = *(*int32)(unsafe.Add(a, _consts[10]))
	aD = cD
	aE = e4
	bG = bF
	goto aS
aT:
	m.StepsLeft = b - 1
	e6 = Fn2814(m, aD, aE, 4, 20)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		cG = aD
		cH = aE
		cI = 0
		goto v
	}
	Q = e6
	goto aU
aV:
	*(*float64)(unsafe.Add(a, uint32(Q+12))) = cv
	bH = base.B2i32(Q == 0)
	goto aW
aX:
	if bH != 0 {
		goto c
	}
	if Q&3 != 0 {
		goto c
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if fa&8 != 0 {
		goto c
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn6784(m, Q)
	a = m.M
	b = m.StepsLeft
	cF = 1
	fc = m.G1
	if fc == cF {
		cG = Q
		cH = bH
		cI = cF
		goto v
	}
	goto c
a0:
	m.G0 = bG + 16
	cJ = Q
	goto u
W:
	m.StepsLeft = b
	return bI
Y:
	g = eq
	goto Z
aa:
	aH = 0
	fr = m.G1
	if fr == 2 {
		goto a1
	}
	cw = g
	cK = aH
	cL = aH
	cM = aH
a2:
	fz = m.G1
	if fz == 2 {
		goto a3
	}
	bJ = aH
a4:
	fG = m.G1
	if fG == 0 {
		goto a5
	}
	aJ = cK
	aK = cL
	bL = cM
a6:
	fJ = m.G1
	cO = 0
	if base.B2i32(fJ == cO)|base.B2i32(bJ == cO) != 0 {
		goto a7
	}
	R = aJ
a8:
	fM = m.G1
	if fM == 0 {
		goto a9
	}
	bM = aK
ba:
	fN = m.G1
	if fN == 0 {
		goto bb
	}
bc:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bJ == 1) != 0 {
		goto bd
	}
d:
	fR = m.G1
	if fR == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	cU = 1
	f1 = m.G1
	if f1 == cU {
		v = aG
		w = aj
		x = O
		y = al
		z = P
		B = d
		D = g
		A = cU
		goto a
	}
	c = cT
	goto ab
a1:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 20
	fv = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fv)))
	lG = *(*float64)(unsafe.Add(a, uint32(aI)))
	fw = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cw = lG
	cK = fy
	cL = fw
	cM = fx
	goto a2
x:
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = cS
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 4
	fX = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = cw
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cQ
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cR
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bL
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 20
	cT = 0
	goto w
a3:
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC - 4
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	bJ = fF
	goto a4
a5:
	fH = m.G0
	bK = fH - 16
	m.G0 = bK
	cN = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = cN
	fI = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = cN
	aK = fI
	bL = bK
	goto a6
a7:
	m.StepsLeft = b - 1
	fK = Fn2814(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		cQ = aJ
		cR = aK
		cS = 0
		goto x
	}
	R = fK
	goto a8
a9:
	*(*float64)(unsafe.Add(a, uint32(R+12))) = cw
	bM = base.B2i32(R == 0)
	goto ba
bb:
	if bM != 0 {
		goto d
	}
	if R&3 != 0 {
		goto d
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	if fO&8 != 0 {
		goto d
	}
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn6784(m, R)
	a = m.M
	b = m.StepsLeft
	cP = 1
	fQ = m.G1
	if fQ == cP {
		cQ = R
		cR = bM
		cS = cP
		goto x
	}
	goto d
be:
	m.G0 = bL + 16
	cT = R
	goto w
ac:
	aM = 0
	f3 = m.G1
	if f3 == 2 {
		goto bf
	}
	cx = float64(1e+09)
	cV = aM
	cW = aM
	cX = aM
bg:
	gb = m.G1
	if gb == 2 {
		goto bh
	}
	bN = aM
bi:
	gi = m.G1
	if gi == 0 {
		goto bj
	}
	aO = cV
	aP = cW
	bP = cX
bk:
	gl = m.G1
	cZ = 0
	if base.B2i32(gl == cZ)|base.B2i32(bN == cZ) != 0 {
		goto bl
	}
	S = aO
bm:
	gp = m.G1
	if gp == 0 {
		goto bn
	}
	bQ = aP
bo:
	gq = m.G1
	if gq == 0 {
		goto bp
	}
bq:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(bN == 1) != 0 {
		goto br
	}
e:
	gu = m.G1
	if gu == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	gE = m.G1
	if gE == 1 {
		v = aG
		w = aj
		x = O
		y = c
		z = P
		B = d
		D = g
		A = 2
		goto a
	}
	E = c4
	goto ad
bf:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 20
	f7 = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(f7)))
	lH = *(*float64)(unsafe.Add(a, uint32(aN)))
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(aN)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	cx = lH
	cV = ga
	cW = f8
	cX = f9
	goto bg
z:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = c3
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*float64)(unsafe.Add(a, uint32(aQ))) = cx
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = c1
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = c2
	*(*int32)(unsafe.Add(a, uint32(aQ)+16)) = bP
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 20
	c4 = 0
	goto y
bh:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 4
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	bN = gh
	goto bi
bj:
	gj = m.G0
	bO = gj - 16
	m.G0 = bO
	cY = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = cY
	gk = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = cY
	aP = gk
	bP = bO
	goto bk
bl:
	m.StepsLeft = b - 1
	gm = Fn2814(m, aO, aP, 4, 20)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		c1 = aO
		c2 = aP
		c3 = 0
		goto z
	}
	S = gm
	goto bm
bn:
	*(*float64)(unsafe.Add(a, uint32(S+12))) = cx
	bQ = base.B2i32(S == 0)
	goto bo
bp:
	if bQ != 0 {
		goto e
	}
	if S&3 != 0 {
		goto e
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if gr&8 != 0 {
		goto e
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn6784(m, S)
	a = m.M
	b = m.StepsLeft
	c0 = 1
	gt = m.G1
	if gt == c0 {
		c1 = S
		c2 = bQ
		c3 = c0
		goto z
	}
	goto e
bs:
	m.G0 = bP + 16
	c4 = S
	goto y
ae:
	aR = aj
	goto af
ag:
	if aR != 0 {
		aq = E
		aV = aR
		aW = O
		aX = P
		goto t
	}
	bR = E >> 1
	if bR == 0 {
		d6 = E
		d7 = bR
		d8 = O
		d9 = c
		ea = P
		ep = d
		er = g
		goto aJ
	}
	c5 = c >> 1
	T = bR
	an = base.B2i32(c5 != -1073741824)
	F = c5
	goto ah
ai:
	if an != 0 {
		aU = E
		goto s
	}
	if T != -1 {
		aU = E
		goto s
	}
	goto aj
ak:
	bS = 0
	gJ = m.G1
	if gJ == 2 {
		goto bt
	}
	ao = 1073741824
	c6 = bS
	c7 = bS
bu:
	gR = m.G1
	if gR == 2 {
		goto bv
	}
	c8 = bS
bw:
	gY = m.G1
	if gY == 0 {
		goto bx
	}
	aS = c6
	aT = c7
by:
	g0 = m.G1
	da = 0
	if base.B2i32(g0 == da)|base.B2i32(c8 == da) != 0 {
		goto bz
	}
	aa = aS
bA:
	g3 = m.G1
	if g3 == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	he = m.G1
	if he == 1 {
		v = E
		w = T
		x = an
		y = c
		z = F
		B = d
		D = g
		A = 3
		goto a
	}
	bX = de
	goto al
bt:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 12
	gN = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(bT)))
	gP = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ao = gO
	c6 = gP
	c7 = gQ
	goto bu
bC:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = 0
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ao
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = aT
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 12
	de = 0
	goto A
bv:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 4
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	c8 = gX
	goto bw
bx:
	c9 = ao >> 31
	gZ = *(*int32)(unsafe.Add(a, _consts[9]))
	aS = gZ
	aT = c9 ^ ao - c9
	goto by
bz:
	bU = 1
	m.StepsLeft = b - 1
	g1 = Fn1604(m, aS, bU, bU)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == bU {
		goto bC
	}
	aa = g1
	goto bA
bB:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV&16384 != 0 {
		goto bD
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aa+16)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = aT
	dc = bV
	dd = 1
bE:
	*(*int32)(unsafe.Add(a, uint32(aa+12))) = dd
	if ao < 0 {
		goto bF
	}
bG:
	de = aa
	goto A
bD:
	db = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(aa))) = db
	dc = db
	dd = aT
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(aa))) = dc & -8193
	goto bG
am:
	ap = base.I32_div_s(F, T)
	df = base.B2i32(F != ap*T)
	if F != ap*T {
		aq = aU
		aV = df
		aW = ap
		aX = F
		goto t
	}
	dg = 1
	e = ap<<(uint(dg)%32) | dg
	ac = df
	ad = ap
	ae = F
	goto r
an:
	bY = 0
	hi = m.G1
	if hi == 2 {
		goto bH
	}
	i = c
	U = aq
	dh = bY
	di = bY
bI:
	hr = m.G1
	if hr == 2 {
		goto bJ
	}
	ar = bY
bK:
	hy = m.G1
	if hy == 0 {
		goto bL
	}
	aZ = dh
	a0 = di
bM:
	hA = m.G1
	if hA == 0 {
		goto bN
	}
	b0 = aZ
bO:
	hB = m.G1
	dm = 0
	if base.B2i32(hB == dm)|base.B2i32(ar == dm) != 0 {
		goto bP
	}
	b1 = U
bQ:
	hE = m.G1
	if hE == 0 {
		b5 = b1
		goto B
	}
	o = b1
	a1 = b0
l:
	hF = m.G1
	if hF != 0 {
		goto bR
	}
	as = base.B2i32(o == 0)
bS:
	hG = m.G1
	if hG == 0 {
		goto bT
	}
	a2 = o
bU:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(ar == 1) != 0 {
		goto bV
	}
	b3 = a2
bW:
	hL = m.G1
	if hL == 0 {
		b5 = b3
		goto B
	}
	ab = b3
m:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(ar == 2) != 0 {
		goto bX
	}
	b4 = i
bY:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(ar == 3) != 0 {
		goto bZ
	}
	dn = ab
b0:
	b5 = dn
B:
	hS = m.G1
	if hS == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	h2 = m.G1
	if h2 == 1 {
		v = aq
		w = aV
		x = aW
		y = c
		z = aX
		B = d
		D = g
		A = 4
		goto a
	}
	dp = do
	goto ao
bH:
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl - 16
	hm = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(aY)))
	ho = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	hp = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	i = hn
	U = hq
	dh = ho
	di = hp
	goto bI
f:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = a6
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a3
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = a0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	do = 0
	goto C
bJ:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	ar = hx
	goto bK
bL:
	hz = m.G0
	bZ = hz - 16
	m.G0 = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = U
	aZ = base.B2i32(i == 0)
	a0 = bZ
	goto bM
bN:
	if aZ != 0 {
		o = U
		a1 = aZ
		goto l
	}
	dj = i & 3
	if dj != 0 {
		o = U
		a1 = dj
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	dl = base.B2i32(dk&31 != 14)
	if dk&31 != 14 {
		o = U
		a1 = dl
		goto l
	}
	b0 = dl
	goto bO
bP:
	m.StepsLeft = b - 1
	hC = Fn1856(m, i, U)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		a3 = i
		a4 = U
		a5 = b0
		a6 = 0
		goto f
	}
	b1 = hC
	goto bQ
bR:
	as = a1
	goto bS
bT:
	if as != 0 {
		ab = o
		goto m
	}
	if o&3 != 0 {
		ab = o
		goto m
	}
	hH = *(*int32)(unsafe.Add(a, uint32(o)))
	if hH&31 != 4 {
		ab = o
		goto m
	}
	a2 = a0 + 12
	goto bU
bV:
	b2 = 1
	m.StepsLeft = b - 1
	hJ = Fn7065(m, i, 3729, b2, a2)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == b2 {
		a3 = i
		a4 = a2
		a5 = as
		a6 = b2
		goto f
	}
	b3 = hJ
	goto bW
bX:
	m.StepsLeft = b - 1
	hN = Fn4445(m, i, 15, 16837676, 16821339)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		a3 = i
		a4 = ab
		a5 = as
		a6 = 2
		goto f
	}
	b4 = hN
	goto bY
bZ:
	m.StepsLeft = b - 1
	hQ = Fn5233(m, b4, ab)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == 1 {
		a3 = b4
		a4 = ab
		a5 = as
		a6 = 3
		goto f
	}
	dn = hQ
	goto b0
b1:
	m.G0 = a0 + 16
	do = b5
	goto C
ap:
	if e == 0 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	if e&3 != 0 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if h4&31 != 15 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if h5 != 3 {
		u = e
		H = ac
		I = ad
		J = c
		K = ae
		L = d
		N = g
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	m.StepsLeft = b
	return h6
ar:
	ds = base.I32_wrap_i64(n)
	G = ds
	a8 = base.B2i32(ds == 0)
	goto as
at:
	if a8 != 0 {
		ag = G
		ax = a8
		goto k
	}
	dt = G & 2
	if dt != 0 {
		ag = G
		ax = dt
		goto k
	}
	du = *(*int32)(unsafe.Add(a, uint32(G)))
	dv = base.B2i32(du&31 != 15)
	if du&31 != 15 {
		ag = G
		ax = dv
		goto k
	}
	b6 = dv
	goto au
av:
	b7 = 0
	ia = m.G1
	if ia == 2 {
		goto b2
	}
	j = G
	V = 2000000001
	dw = b7
	dx = b7
b3:
	ik = m.G1
	if ik == 2 {
		goto b4
	}
	at = b7
b5:
	ir = m.G1
	if ir == 0 {
		goto b6
	}
	ba = dw
	bb = dx
b7:
	it = m.G1
	if it == 0 {
		goto b8
	}
	b9 = ba
b9:
	iu = m.G1
	dB = 0
	if base.B2i32(iu == dB)|base.B2i32(at == dB) != 0 {
		goto ca
	}
	ca = V
cb:
	ix = m.G1
	if ix == 0 {
		ce = ca
		goto D
	}
	s = ca
	bc = b9
n:
	iy = m.G1
	if iy != 0 {
		goto cc
	}
	au = base.B2i32(s == 0)
cd:
	iz = m.G1
	if iz == 0 {
		goto ce
	}
	bd = s
cf:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(at == 1) != 0 {
		goto cg
	}
	cc = bd
ch:
	iE = m.G1
	if iE == 0 {
		ce = cc
		goto D
	}
	af = cc
o:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(at == 2) != 0 {
		goto ci
	}
	cd = j
cj:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(at == 3) != 0 {
		goto ck
	}
	dC = af
cl:
	ce = dC
D:
	iL = m.G1
	if iL == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
E:
	iV = m.G1
	if iV == 1 {
		v = G
		w = b6
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 5
		goto a
	}
	f = dD
	goto aw
b2:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 16
	ie = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = *(*int32)(unsafe.Add(a, uint32(a9)))
	ih = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ij = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	j = ig
	V = ij
	dw = ih
	dx = ii
	goto b3
g:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bh
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = be
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = bb
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 16
	dD = 0
	goto E
b4:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	at = iq
	goto b5
b6:
	is = m.G0
	b8 = is - 16
	m.G0 = b8
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = V
	ba = base.B2i32(j == 0)
	bb = b8
	goto b7
b8:
	if ba != 0 {
		s = V
		bc = ba
		goto n
	}
	dy = j & 3
	if dy != 0 {
		s = V
		bc = dy
		goto n
	}
	dz = *(*int32)(unsafe.Add(a, uint32(j)))
	dA = base.B2i32(dz&31 != 14)
	if dz&31 != 14 {
		s = V
		bc = dA
		goto n
	}
	b9 = dA
	goto b9
ca:
	m.StepsLeft = b - 1
	iv = Fn1856(m, j, V)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		be = j
		bf = V
		bg = b9
		bh = 0
		goto g
	}
	ca = iv
	goto cb
cc:
	au = bc
	goto cd
ce:
	if au != 0 {
		af = s
		goto o
	}
	if s&3 != 0 {
		af = s
		goto o
	}
	iA = *(*int32)(unsafe.Add(a, uint32(s)))
	if iA&31 != 4 {
		af = s
		goto o
	}
	bd = bb + 12
	goto cf
cg:
	cb = 1
	m.StepsLeft = b - 1
	iC = Fn7065(m, j, 3729, cb, bd)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == cb {
		be = j
		bf = bd
		bg = au
		bh = cb
		goto g
	}
	cc = iC
	goto ch
ci:
	m.StepsLeft = b - 1
	iG = Fn4445(m, j, 15, 16837676, 16821339)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		be = j
		bf = af
		bg = au
		bh = 2
		goto g
	}
	cd = iG
	goto cj
ck:
	m.StepsLeft = b - 1
	iJ = Fn5233(m, cd, af)
	a = m.M
	b = m.StepsLeft
	iK = m.G1
	if iK == 1 {
		be = cd
		bf = af
		bg = au
		bh = 3
		goto g
	}
	dC = iJ
	goto cl
cm:
	m.G0 = bb + 16
	dD = ce
	goto E
ax:
	iX = base.B2i32(f == 0)
	if f == 0 {
		av = f
		aw = iX
		goto h
	}
	dE = f & 3
	if dE != 0 {
		av = f
		aw = dE
		goto h
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	iY = base.B2i32(dF&31 != 15)
	if dF&31 != 15 {
		av = f
		aw = iY
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f+16)))
	dH = base.B2i32(dG != 3)
	if dG != 3 {
		av = f
		aw = dH
		goto h
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	av = iZ
	aw = dH
h:
	bj = av
	cf = aw
	goto ay
az:
	i1 = m.G1
	if i1 == 2 {
		goto cn
	}
	bk = bj
co:
	i8 = m.G1
	i9 = m.G1
	if i9 == 2 {
		goto cp
	}
	dI = 0
cq:
	if base.B2i32(i8 == 0)|base.B2i32(dI == 0) != 0 {
		goto cr
	}
	dK = bk
cs:
	ji = m.G1
	if ji == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	jt = m.G1
	if jt == 1 {
		v = bj
		w = cf
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 6
		goto a
	}
	cg = dM
	goto aA
cn:
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 - 4
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	bk = i7
	goto co
cu:
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = 0
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	dL = 4
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn + dL
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = bk
	jq = m.G2
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = js + dL
	dM = 0
	goto F
cp:
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc - 4
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	dI = jf
	goto cq
cr:
	dJ = 1
	m.StepsLeft = b - 1
	jg = Fn4464(m, bk, dJ)
	a = m.M
	b = m.StepsLeft
	jh = m.G1
	if jh == dJ {
		goto cu
	}
	dK = jg
	goto cs
ct:
	dM = dK
	goto F
aB:
	m.StepsLeft = b
	return cg
aC:
	bl = 0
	jw = m.G1
	if jw == 2 {
		goto cv
	}
	cy = float64(1e+09)
	dN = bl
	dO = bl
	dP = bl
cw:
	jE = m.G1
	if jE == 2 {
		goto cx
	}
	ch = bl
cy:
	jL = m.G1
	if jL == 0 {
		goto cz
	}
	bn = dN
	bo = dO
	cj = dP
cA:
	jO = m.G1
	dR = 0
	if base.B2i32(jO == dR)|base.B2i32(ch == dR) != 0 {
		goto cB
	}
	W = bn
cC:
	jR = m.G1
	if jR == 0 {
		goto cD
	}
	ck = bo
cE:
	jS = m.G1
	if jS == 0 {
		goto cF
	}
cG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(ch == 1) != 0 {
		goto cH
	}
i:
	jW = m.G1
	if jW == 0 {
		goto cI
	}
	base.Wasm_trap_unreachable()
	for {
	}
G:
	j6 = m.G1
	if j6 == 1 {
		v = ag
		w = ax
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 7
		goto a
	}
	X = dW
	goto aD
cv:
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz - 20
	jA = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(jA)))
	lI = *(*float64)(unsafe.Add(a, uint32(bm)))
	jB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(bm)+16))
	jD = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	cy = lI
	dN = jD
	dO = jB
	dP = jC
	goto cw
H:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = dV
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + 4
	j2 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*float64)(unsafe.Add(a, uint32(bp))) = cy
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = dT
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = dU
	*(*int32)(unsafe.Add(a, uint32(bp)+16)) = cj
	j3 = m.G2
	j4 = m.G2
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j5 + 20
	dW = 0
	goto G
cx:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 4
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)))
	ch = jK
	goto cy
cz:
	jM = m.G0
	ci = jM - 16
	m.G0 = ci
	dQ = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = dQ
	jN = *(*int32)(unsafe.Add(a, _consts[10]))
	bn = dQ
	bo = jN
	cj = ci
	goto cA
cB:
	m.StepsLeft = b - 1
	jP = Fn2814(m, bn, bo, 4, 20)
	a = m.M
	b = m.StepsLeft
	jQ = m.G1
	if jQ == 1 {
		dT = bn
		dU = bo
		dV = 0
		goto H
	}
	W = jP
	goto cC
cD:
	*(*float64)(unsafe.Add(a, uint32(W+12))) = cy
	ck = base.B2i32(W == 0)
	goto cE
cF:
	if ck != 0 {
		goto i
	}
	if W&3 != 0 {
		goto i
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(W)+1)))
	if jT&8 != 0 {
		goto i
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn6784(m, W)
	a = m.M
	b = m.StepsLeft
	dS = 1
	jV = m.G1
	if jV == dS {
		dT = W
		dU = ck
		dV = dS
		goto H
	}
	goto i
cI:
	m.G0 = cj + 16
	dW = W
	goto G
aE:
	cl = 0
	j8 = m.G1
	if j8 == 2 {
		goto cJ
	}
	k = ag
	Y = X
	dX = cl
	dY = cl
cK:
	kh = m.G1
	if kh == 2 {
		goto cL
	}
	ay = cl
cM:
	ko = m.G1
	if ko == 0 {
		goto cN
	}
	br = dX
	bs = dY
cO:
	kq = m.G1
	if kq == 0 {
		goto cP
	}
	cn = br
cQ:
	kr = m.G1
	d2 = 0
	if base.B2i32(kr == d2)|base.B2i32(ay == d2) != 0 {
		goto cR
	}
	co = Y
cS:
	ku = m.G1
	if ku == 0 {
		cs = co
		goto I
	}
	t = co
	bt = cn
p:
	kv = m.G1
	if kv != 0 {
		goto cT
	}
	az = base.B2i32(t == 0)
cU:
	kw = m.G1
	if kw == 0 {
		goto cV
	}
	bu = t
cW:
	ky = m.G1
	if base.B2i32(ky == 0)|base.B2i32(ay == 1) != 0 {
		goto cX
	}
	cq = bu
cY:
	kB = m.G1
	if kB == 0 {
		cs = cq
		goto I
	}
	ah = cq
q:
	kC = m.G1
	if base.B2i32(kC == 0)|base.B2i32(ay == 2) != 0 {
		goto cZ
	}
	cr = k
c0:
	kF = m.G1
	if base.B2i32(kF == 0)|base.B2i32(ay == 3) != 0 {
		goto c1
	}
	d3 = ah
c2:
	cs = d3
I:
	kI = m.G1
	if kI == 0 {
		goto c3
	}
	base.Wasm_trap_unreachable()
	for {
	}
J:
	kS = m.G1
	if kS == 1 {
		v = ag
		w = X
		x = p
		y = q
		z = r
		B = n
		D = C
		A = 8
		goto a
	}
	l = d4
	goto aF
cJ:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 16
	kc = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(bq)))
	ke = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	k = kd
	Y = kg
	dX = ke
	dY = kf
	goto cK
j:
	kJ = m.G2
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = by
	kL = m.G2
	kM = m.G2
	kN = *(*int32)(unsafe.Add(a, uint32(kM)))
	*(*int32)(unsafe.Add(a, uint32(kL))) = kN + 4
	kO = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(kO)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = bs
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR + 16
	d4 = 0
	goto J
cL:
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk - 4
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ay = kn
	goto cM
cN:
	kp = m.G0
	cm = kp - 16
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = Y
	br = base.B2i32(k == 0)
	bs = cm
	goto cO
cP:
	if br != 0 {
		t = Y
		bt = br
		goto p
	}
	dZ = k & 3
	if dZ != 0 {
		t = Y
		bt = dZ
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(k)))
	d1 = base.B2i32(d0&31 != 14)
	if d0&31 != 14 {
		t = Y
		bt = d1
		goto p
	}
	cn = d1
	goto cQ
cR:
	m.StepsLeft = b - 1
	ks = Fn1856(m, k, Y)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bv = k
		bw = Y
		bx = cn
		by = 0
		goto j
	}
	co = ks
	goto cS
cT:
	az = bt
	goto cU
cV:
	if az != 0 {
		ah = t
		goto q
	}
	if t&3 != 0 {
		ah = t
		goto q
	}
	kx = *(*int32)(unsafe.Add(a, uint32(t)))
	if kx&31 != 4 {
		ah = t
		goto q
	}
	bu = bs + 12
	goto cW
cX:
	cp = 1
	m.StepsLeft = b - 1
	kz = Fn7065(m, k, 3729, cp, bu)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == cp {
		bv = k
		bw = bu
		bx = az
		by = cp
		goto j
	}
	cq = kz
	goto cY
cZ:
	m.StepsLeft = b - 1
	kD = Fn4445(m, k, 15, 16837676, 16821339)
	a = m.M
	b = m.StepsLeft
	kE = m.G1
	if kE == 1 {
		bv = k
		bw = ah
		bx = az
		by = 2
		goto j
	}
	cr = kD
	goto c0
c1:
	m.StepsLeft = b - 1
	kG = Fn5233(m, cr, ah)
	a = m.M
	b = m.StepsLeft
	kH = m.G1
	if kH == 1 {
		bv = cr
		bw = ah
		bx = az
		by = 3
		goto j
	}
	d3 = kG
	goto c2
c3:
	m.G0 = bs + 16
	d4 = cs
	goto J
aG:
	if l == 0 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	if l&3 != 0 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l)))
	if kU&31 != 15 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	kV = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if kV != 3 {
		u = l
		H = X
		I = p
		J = q
		K = r
		L = n
		N = C
		goto b
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	d5 = kW
	goto aH
aI:
	m.StepsLeft = b
	return u
aK:
	eb = 0
	kZ = m.G1
	if kZ == 2 {
		goto c4
	}
	ec = eb
c5:
	k6 = m.G1
	if k6 == 2 {
		goto c6
	}
	ed = eb
c7:
	ld = m.G1
	if ld == 0 {
		goto c8
	}
	ct = ec
c9:
	lf = m.G1
	ee = 0
	if base.B2i32(lf == ee)|base.B2i32(ed == ee) != 0 {
		goto da
	}
db:
	lh = m.G1
	if lh == 0 {
		goto dc
	}
dd:
	ls = m.G1
	if ls == 1 {
		v = d6
		w = d7
		x = d8
		y = d9
		z = ea
		B = ep
		D = er
		A = 9
		goto a
	}
	goto aL
c4:
	k0 = m.G2
	k1 = m.G2
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	*(*int32)(unsafe.Add(a, uint32(k0))) = k2 - 4
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	ec = k5
	goto c5
de:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ef
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	eg = 4
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + eg
	ln = m.G2
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = ct
	lp = m.G2
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = lr + eg
	goto dd
c6:
	k7 = m.G2
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = k9 - 4
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ed = lc
	goto c7
c8:
	le = *(*int32)(unsafe.Add(a, _consts[8]))
	ct = le
	goto c9
da:
	ef = 0
	m.StepsLeft = b - 1
	Fn2345(m, ct, 16921984, ef)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		goto de
	}
	goto db
dc:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6670(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var r, aw, b, ax, ay, J, az, d, f, K, s, aA, L, g, t, N int32
	var aB, u, O, aC, h, P, Q, i, v, w, aD, j, R, S, k, x int32
	var aE, l, n, y, T, z, U, o, V, W, X, Y, Z, aa, ab, p int32
	var ac, ad, ae, A, af, aF, ag, ah, aG, ai, e, B, aj, q, ak, al int32
	var am, an, ao, C, D, E, F, ap, aq, ar, aH, G, as, H, at, au int32
	var aI, aJ, I int32
	var av, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int64
	r = 0
	aw = m.G0
	b = aw - 48
	m.G0 = b
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if ax == r {
		goto i
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(av-67908586878892801) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[32])) = 61
	d = 0
m:
	if d == 0 {
		I = r
		goto b
	}
	aL = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aQ
	m.StepsLeft = c - 1
	aR = Fn8107(m, b)
	a = m.M
	c = m.StepsLeft
	aS = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(d+36)))
	aT = int64(*(*int32)(unsafe.Add(a, uint32(b)+36)))
	if aS+base.I64_extend_i32_s(f) != aR+aT {
		I = r
		goto b
	}
	K = f >> 31
	s = f ^ K - K
	aA = base.I32_div_s(s, int32(3600))
	L = -1
	if 0 <= f {
		goto n
	}
	g = 1
o:
	t = 60
	N = base.I32_div_s(s, t)
	aB = base.I32_rem_s(N, t)
	u = g * aB
	O = s - N*t
	if O == 0 {
		i = u
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = aC + O*g
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if 0 <= h {
		goto p
	}
	P = L
	Q = 60
q:
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q + h
	i = u + P
c:
	v = g * aA
	if i == 0 {
		k = v
		goto d
	}
	w = l1 + 4
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	j = aD + i
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	if j < 0 {
		goto r
	}
	if uint32(j) < 60 {
		k = v
		goto d
	}
	R = -60
	S = 1
s:
	*(*int32)(unsafe.Add(a, uint32(w))) = j + R
	k = v + S
d:
	if k == 0 {
		goto e
	}
	x = l1 + 8
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	l = aE + k
	if l < 0 {
		goto t
	}
	n = l
u:
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	if n <= 23 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = n - 24
	B = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	aj = B + 1900
	if aj < 0 {
		goto w
	}
	q = aj
x:
	if q&3 != 0 {
		goto y
	}
	ak = 100
	al = base.I32_div_u_s(q, ak)
	if al*ak != q {
		goto z
	}
	am = al & 3
	if am != 0 {
		goto A
	}
	an = 18010488
B:
	if am != 0 {
		goto C
	}
	ao = 365
D:
	C = an
	D = ao
f:
	E = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if D == E {
		goto E
	}
	F = l1 + 12
	ap = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = l1 + 16
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	aH = int32(*(*int8)(unsafe.Add(a, uint32(C+ar))))
	if ap == aH {
		goto F
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = ap + as
	H = E + as
g:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = H
	at = 1
G:
	au = l1 + 24
	aI = *(*int32)(unsafe.Add(a, uint32(au)))
	aJ = base.I32_rem_s(aI+at, int32(7))
	*(*int32)(unsafe.Add(a, uint32(au))) = aJ
e:
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = 16910486
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 0
	I = l1
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return I
i:
	ay = 1
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(ay)
	goto j
k:
	J = 0
	m.StepsLeft = c - 1
	Fn8105(m, l1+32, l1+36, J, l1+40)
	a = m.M
	c = m.StepsLeft
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	m.StepsLeft = c - 1
	az = Fn8104(m, av+aK, l1)
	a = m.M
	c = m.StepsLeft
	if J <= az {
		d = l1
		goto m
	}
	goto l
n:
	g = L
	goto o
p:
	if uint32(h) < 60 {
		i = u
		goto c
	}
	P = 1
	Q = -60
	goto q
r:
	R = 60
	S = -1
	goto s
t:
	n = l + 24
	goto u
v:
	if 0 <= l {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if y == 0 {
		goto H
	}
	Y = l1 + 12
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if Z == 1 {
		goto I
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = Z - ai
	e = y - ai
a:
	*(*int32)(unsafe.Add(a, uint32(l1+28))) = e
	at = 6
	goto G
H:
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = 47244640287
	T = l1 + 20
	z = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = z - 1
	U = z + 1899
	if U < 0 {
		goto J
	}
	o = U
K:
	if o&3 == 0 {
		goto L
	}
M:
	e = 364
	goto a
J:
	o = -1899 - z
	goto K
L:
	V = 365
	W = 100
	X = base.I32_div_u_s(o, W)
	if o != X*W {
		e = V
		goto a
	}
	if X&3 == 0 {
		e = V
		goto a
	}
	goto M
I:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ab = aa + 1900
	if ab < 0 {
		goto N
	}
	p = ab
O:
	if p&3 == 0 {
		goto P
	}
Q:
	A = 18010500
h:
	af = l1 + 16
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1
	ah = aF - ag
	*(*int32)(unsafe.Add(a, uint32(af))) = ah
	aG = int32(*(*int8)(unsafe.Add(a, uint32(ah+A))))
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = aG
	e = y - ag
	goto a
N:
	p = -1900 - aa
	goto O
P:
	ac = 18010488
	ad = 100
	ae = base.I32_div_u_s(p, ad)
	if p != ae*ad {
		A = ac
		goto h
	}
	if ae&3 == 0 {
		A = ac
		goto h
	}
	goto Q
w:
	q = -1900 - B
	goto x
y:
	C = 18010500
	D = 364
	goto f
z:
	C = 18010488
	D = 365
	goto f
A:
	an = 18010500
	goto B
C:
	ao = 364
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = B + 1
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = 1
	H = 0
	goto g
F:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar + G
	H = E + G
	goto g
}
func Fn6973(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aZ, a0, a1, a2, a3, h, a4, a5, a6, a7, a8, a9, ba, bb, e int32
	var ap, aq, C, D, w, ar, x, bc, bd, be, bf, bg, bh, bi, f, bj int32
	var bk, E, bl, F, G, H, bm, as, bn, bo, at, bp, au, I, T, bq int32
	var br, av, bs, bt, J, u, bu, U, bv, bw, c, bx, by, aw, bz, ax int32
	var ay, V, W, bA, X, bB, bC, bD, bE, bF, az, bG, bH, aA, aB, bI int32
	var bJ, bK, bL, bM, bN, bO, aC, bP, bQ, aD, bR, K, L, bS, bT, aE int32
	var N, bU, aF, bV, bW, aG, Y, bX, bY, bZ, b0, b1, b2, b3, aH, b4 int32
	var b5, b6, aI, b7, Z, b8, aJ, b9, ca, cb, aK, aL, cc, aM, aN, aa int32
	var O, P, r, cd, ce, cf, cg, ch, ci, ab, cj, ck, cl, ac, ad, ae int32
	var cm, cn, co, cp, cq, cr, cs, aO, ct, Q, cu, aP, cv, cw, aQ, cx int32
	var cy, cz, cA, cB, cC, cD, af, cE, cF, cG, aR, cH, d, cI, cJ, ag int32
	var cK, cL, aS, aT, ah, s, y, R, cM, ai, aj, cN, cO, cP, aU, cQ int32
	var aV, aW, ak, t, al, cR, cS, cT, cU, am, v, z, cV, cW, cX, cY int32
	var cZ, aX, A, c0, c1, an, B, S, c2, c3, c4, c5, c6, ao, c7, c8 int32
	var c9, da, db, dc, aY, dd, i, j, k, l, n, o, p, de, df, dg int32
	var dh, di, dj, q, dk, dl, dm int32
	_, _ = by, c8
	g = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	e = l0
	ap = g
	aq = g
	C = g
	D = g
	w = g
	ar = g
	x = g
i:
	bc = m.G1
	if bc == 2 {
		goto j
	}
	f = g
k:
	bj = m.G1
	if bj == 0 {
		goto l
	}
	F = ap
	G = aq
	H = ar
m:
	bm = m.G1
	as = 0
	if base.B2i32(bm == as)|base.B2i32(f == as) != 0 {
		goto n
	}
	at = F
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	I = at
	T = G
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	J = I
	u = T
s:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	c = C
u:
	bx = m.G1
	if bx == 0 {
		goto v
	}
	V = J
	W = D
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	Z = V
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	aa = Z
	O = W
	P = w
	r = x
A:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	d = aa
C:
	cI = m.G1
	if cI == 0 {
		goto D
	}
	s = u
	y = O
	R = P
E:
	cM = m.G1
	if cM == 0 {
		goto F
	}
	aj = R
G:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	cP = m.G1
	if cP == 0 {
		goto J
	}
	aV = s
	aW = y
K:
	ak = aV
	t = aW
	al = aj
c:
	cR = m.G1
	if cR == 0 {
		goto L
	}
	v = ak
	z = al
M:
	cV = m.G1
	if cV == 0 {
		goto N
	}
O:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	cY = m.G1
	if cY == 0 {
		goto R
	}
	aX = t
S:
	A = aX
d:
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	B = v
	S = c
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
W:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
b:
	c5 = m.G1
	if c5 == 0 {
		goto Y
	}
	ao = B
Z:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 7) != 0 {
		goto aa
	}
ab:
	da = m.G1
	if da == 0 {
		goto ac
	}
ad:
	aY = d
ae:
	dd = m.G1
	if dd == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 32
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = a4
	ap = bb
	aq = a5
	C = a6
	D = a7
	w = a8
	ar = a9
	x = ba
	goto i
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = p
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = o
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 32
	m.StepsLeft = b
	return 0
j:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	f = bi
	goto k
l:
	bk = m.G0
	E = bk - 16
	m.G0 = E
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 0
	bl = *(*int32)(unsafe.Add(a, _consts[36]))
	F = bl + 668
	G = E + 12
	H = E
	goto m
n:
	m.StepsLeft = b - 1
	bn = Fn5831(m, F, e, 4008, G)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		i = F
		j = G
		k = C
		l = D
		n = w
		o = x
		p = 0
		goto a
	}
	at = bn
	goto o
p:
	au = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = au
	T = base.B2i32(au == 0)
	goto q
r:
	if T == 0 {
		goto ag
	}
ah:
	av = e + 8
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+32)))
	J = bt
	u = av
	goto s
ag:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if br&128 == 0 {
		aY = I
		goto ae
	}
	goto ah
t:
	U = 1
	m.StepsLeft = b - 1
	bv = Fn2827(m, U, 48)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == U {
		i = J
		j = u
		k = C
		l = D
		n = w
		o = x
		p = U
		goto a
	}
	c = bv
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = J
	by = 18620580
	aw = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aw
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ax = bz & 240
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ax)
	ay = aw + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = ay
	V = ay
	W = ax
	goto w
x:
	X = 0
	bB = m.G1
	if bB == 2 {
		goto ai
	}
	aA = X
	aB = X
aj:
	bI = m.G1
	if bI == 2 {
		goto ak
	}
	aC = X
al:
	bP = m.G1
	if bP == 0 {
		goto am
	}
	K = aA
	L = aB
an:
	bS = m.G1
	if bS == 0 {
		goto ao
	}
	N = K
ap:
	bU = m.G1
	aF = 0
	if base.B2i32(bU == aF)|base.B2i32(aC == aF) != 0 {
		goto aq
	}
	aG = N
ar:
	Y = aG
e:
	bX = m.G1
	if bX == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b7 = m.G1
	if b7 == 1 {
		i = V
		j = u
		k = c
		l = W
		n = w
		o = x
		p = 2
		goto a
	}
	Z = aI
	goto y
ai:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(az)))
	bH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = bG
	aB = bH
	goto aj
at:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = N
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	aI = 0
	goto f
ak:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto al
am:
	bQ = m.G0
	aD = bQ - 16
	m.G0 = aD
	bR = *(*int32)(unsafe.Add(a, _consts[12]))
	K = bR
	L = aD
	goto an
ao:
	if K == 0 {
		goto au
	}
	bT = *(*int32)(unsafe.Add(a, _consts[80]))
	if bT == 0 {
		Y = K
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aE
	N = aE
	goto ap
au:
	Y = 18637072
	goto e
aq:
	m.StepsLeft = b - 1
	bV = Fn7216(m, N)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto at
	}
	aG = bV
	goto ar
as:
	m.G0 = L + 16
	aI = Y
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aJ + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ca = *(*int32)(unsafe.Add(a, uint32(e+16)))
	cb = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aK = 0
	aL = base.B2i32(aJ == aK)
	if aL == aK {
		goto av
	}
	aN = aL
aw:
	aa = aN
	O = b9
	P = ca
	r = cb
	goto A
av:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aM = cc | 64
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aM)
	aN = aM
	goto aw
B:
	ce = m.G1
	if ce == 2 {
		goto ax
	}
	ac = 6
	ad = O
	ae = 20
ay:
	cm = m.G1
	if cm == 2 {
		goto az
	}
	aO = 0
aA:
	ct = m.G1
	if ct == 0 {
		goto aB
	}
	Q = ac
aC:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(aO == aP) != 0 {
		goto aD
	}
	aQ = Q
aE:
	cx = m.G1
	if cx == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
		i = aa
		j = u
		k = c
		l = O
		n = P
		o = r
		p = 3
		goto a
	}
	d = aR
	goto C
ax:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = cj
	ad = ck
	ae = cl
	goto ay
aG:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(af))) = Q
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 12
	aR = 0
	goto g
az:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aO = cs
	goto aA
aB:
	Q = ac<<12 | 256 | 26
	goto aC
aD:
	m.StepsLeft = b - 1
	cv = Fn2815(m, ad, Q, ae)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto aG
	}
	aQ = cv
	goto aE
aF:
	aR = aQ
	goto g
D:
	cJ = m.G0
	ag = cJ - 16
	m.G0 = ag
	cK = *(*int32)(unsafe.Add(a, _consts[33]))
	if cK == 0 {
		goto aH
	}
aI:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	*(*int32)(unsafe.Add(a, uint32(d+16))) = P
	aS = 12
	*(*int32)(unsafe.Add(a, uint32(d+aS))) = r
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	ah = *(*int32)(unsafe.Add(a, uint32(aT+aS)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	s = ah
	y = aT
	R = base.B2i32(ah == 0)
	goto E
aH:
	cL = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cL
	goto aI
F:
	if R != 0 {
		ak = s
		t = y
		al = R
		goto c
	}
	ai = s & 3
	if ai != 0 {
		ak = s
		t = y
		al = ai
		goto c
	}
	aj = ai
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, d, s)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = d
		j = s
		k = c
		l = y
		n = aj
		o = r
		p = 4
		goto a
	}
	goto I
J:
	aU = e + 8
	cQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = aU
	aW = cQ
	goto K
L:
	cS = *(*int32)(unsafe.Add(a, uint32(t+8)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS+4)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT+80)))
	am = *(*int32)(unsafe.Add(a, uint32(cU+20)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = am
	v = am
	z = base.B2i32(am == 0)
	goto M
N:
	if z != 0 {
		A = t
		goto d
	}
	if v&3 != 0 {
		A = t
		goto d
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn2819(m, d, v)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = d
		j = v
		k = c
		l = t
		n = z
		o = r
		p = 5
		goto a
	}
	goto Q
R:
	cZ = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aX = cZ
	goto S
T:
	c1 = *(*int32)(unsafe.Add(a, uint32(v+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c1
	an = *(*int32)(unsafe.Add(a, uint32(A+36)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	B = an
	S = base.B2i32(an == 0)
	goto U
V:
	if S != 0 {
		goto b
	}
	if B&3 != 0 {
		goto b
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn2819(m, d, B)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		i = d
		j = B
		k = S
		l = A
		n = z
		o = r
		p = 6
		goto a
	}
	goto b
Y:
	c6 = *(*int32)(unsafe.Add(a, _consts[36]))
	ao = c6 + 668
	goto Z
aa:
	m.StepsLeft = b - 1
	c8 = Fn5821(m, ao, e, d)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		i = d
		j = ao
		k = S
		l = A
		n = z
		o = r
		p = 7
		goto a
	}
	goto ab
ac:
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = db&786432 | dc&-786433
	goto ad
af:
	m.G0 = H + 16
	m.StepsLeft = b
	return aY
}
func Fn7023(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bn, bo, bp, bq, br, g, bs, bt, bu, bv, bw, bx, by, bz, d int32
	var r, aA, aB, aC, aD, aE, aF, bA, bB, bC, bD, bE, bF, bG, p, bH int32
	var aG, s, bI, W, bJ, bK, bL, aH, E, aI, bM, aJ, X, Y, Z, F int32
	var G, aa, k, H, bN, aK, bO, bP, bQ, bR, bS, ab, bT, bU, bV, ac int32
	var ad, ae, bW, bX, bY, bZ, b0, b1, b2, aL, b3, I, b4, aM, b5, b6 int32
	var aN, b7, b8, b9, ca, cb, cc, cd, af, ce, cf, cg, aO, ch, c, ci int32
	var cj, ag, ck, cl, cm, cn, aP, l, ah, q, aQ, co, aR, aS, aT, ai int32
	var aU, aV, cp, cq, n, t, cr, aj, cs, ct, cu, aW, aX, cv, cw, u int32
	var J, K, ak, L, N, cx, cy, cz, cA, cB, cC, al, cD, cE, cF, am int32
	var an, ao, cG, cH, cI, cJ, cK, cL, cM, aY, cN, O, cO, aZ, cP, cQ int32
	var a0, cR, cS, cT, cU, cV, cW, cX, ap, cY, cZ, c0, a1, a2, c1, e int32
	var c2, c3, aq, c4, c5, c6, c7, a3, a4, h, ar, o, a5, a6, c8, a7 int32
	var a8, a9, ba, c9, as, P, at, Q, R, S, da, bb, db, dc, f, dd int32
	var de, au, df, bc, av, aw, dg, ax, dh, di, dj, dk, dl, bd, dm, dn int32
	var be, bf, do, dp, dq, dr, ds, dt, du, bg, dv, dw, bh, dx, T, U int32
	var dy, dz, bi, V, dA, bj, dB, dC, bk, ay, dD, dE, dF, dG, dH, dI int32
	var dJ, bl, dK, dL, dM, bm, dN, az, dO, dP, dQ, dR, v, w, x, y int32
	var z, A, B, C, D, dS, dT, dU, dV, dW, dX, i, dY, dZ, d0 int32
	_ = de
	j = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	d = l0
	r = l1
	aA = j
	aB = j
	aC = j
	aD = j
	aE = j
	aF = j
j:
	bA = m.G1
	if bA == 2 {
		goto k
	}
	p = j
l:
	bH = m.G1
	if bH == 0 {
		goto m
	}
	Z = aA
	F = aB
	G = aC
	aa = aD
	k = aE
	H = aF
n:
	bN = m.G1
	aK = 0
	if base.B2i32(bN == aK)|base.B2i32(p == aK) != 0 {
		goto o
	}
	c = aa
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	aT = Z
	ai = F
	aU = G
	aV = H
r:
	cp = m.G1
	if cp == 0 {
		goto s
	}
	u = r
	J = aT
	K = ai
	ak = aU
	L = k
	N = aV
t:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	e = ak
v:
	c2 = m.G1
	if c2 == 0 {
		goto w
	}
	as = d
	P = u
	at = J
	Q = K
	R = L
	S = N
x:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(p == 2) != 0 {
		goto y
	}
	f = at
z:
	dd = m.G1
	if dd == 0 {
		goto A
	}
	av = as
	aw = Q
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	az = av
D:
	dO = m.G1
	if dO == 0 {
		goto E
	}
F:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(p == 4) != 0 {
		goto G
	}
b:
	dR = m.G1
	if dR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 32
	br = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	by = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bs
	r = bz
	aA = bt
	aB = bu
	aC = bv
	aD = bw
	aE = bx
	aF = by
	goto j
a:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = D
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = C
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 32
	m.StepsLeft = b
	return 0
k:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	p = bG
	goto l
m:
	aG = d + 16
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r == 0 {
		goto I
	}
	W = 1
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(aG)))
	bL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if s == 0 {
		X = W
		Y = aG
		goto c
	}
	aH = s + 4
	E = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = E + 1
	aI = base.B2i32(E == 0) | W
	if aI != 0 {
		X = aI
		Y = E
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aJ = bM | 64
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aJ)
	X = aJ
	Y = E
c:
	Z = X
	F = bJ
	G = bL
	aa = Y
	k = s
	H = bK
	goto n
I:
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	W = int32(uint32(bI&32) >> 5)
	goto J
o:
	bO = m.G1
	if bO == 2 {
		goto K
	}
	ac = 6
	ad = F
	ae = 20
L:
	bW = m.G1
	if bW == 2 {
		goto M
	}
	aL = 0
N:
	b3 = m.G1
	if b3 == 0 {
		goto O
	}
	I = ac
P:
	b4 = m.G1
	aM = 0
	if base.B2i32(b4 == aM)|base.B2i32(aL == aM) != 0 {
		goto Q
	}
	aN = I
R:
	b7 = m.G1
	if b7 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ch = m.G1
	if ch == 1 {
		v = d
		w = r
		x = Z
		y = F
		z = G
		A = aa
		B = k
		C = H
		D = 0
		goto a
	}
	c = aO
	goto p
K:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 12
	bS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(ab)))
	bU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ac = bT
	ad = bU
	ae = bV
	goto L
T:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(af))) = I
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 12
	aO = 0
	goto d
M:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aL = b2
	goto N
O:
	I = ac<<12 | 256 | 26
	goto P
Q:
	m.StepsLeft = b - 1
	b5 = Fn2815(m, ad, I, ae)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto T
	}
	aN = b5
	goto R
S:
	aO = aN
	goto d
q:
	cj = m.G0
	ag = cj - 16
	m.G0 = ag
	ck = *(*int32)(unsafe.Add(a, _consts[33]))
	if ck == 0 {
		goto U
	}
V:
	m.G0 = ag + 16
	*(*int32)(unsafe.Add(a, uint32(c+16))) = H
	*(*int32)(unsafe.Add(a, uint32(c+12))) = G
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = cn & 3932160
	l = cm
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = aP | l&-3932161
	if l != ah {
		goto X
	}
	aR = l
	aS = ah
Y:
	aT = aR
	ai = base.B2i32(k == 0)
	aU = aS
	aV = aP
	goto r
U:
	cl = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = cl
	goto V
X:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if l == q {
		goto Z
	}
	aQ = q
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	co = base.B2i32(l != q)
	if l != q {
		l = q
		goto W
	}
	aR = q
	aS = co
	goto Y
Z:
	aQ = ah
	goto aa
s:
	if ai != 0 {
		goto b
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if cq&15 != 11 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if n == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if r == 0 {
		goto ab
	}
	aj = 1
ac:
	cs = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ct = *(*int32)(unsafe.Add(a, uint32(n+16)))
	cu = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if t == 0 {
		goto e
	}
	aW = t + 4
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + 1
	if aj|base.B2i32(aX == 0) != 0 {
		goto e
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cw = cv | 64
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(cw)
e:
	u = cu
	J = t
	K = n
	ak = aj
	L = ct
	N = cs
	goto t
ab:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	aj = int32(uint32(cr&32) >> 5)
	goto ac
u:
	cy = m.G1
	if cy == 2 {
		goto ad
	}
	am = 6
	an = N
	ao = 20
ae:
	cG = m.G1
	if cG == 2 {
		goto af
	}
	aY = 0
ag:
	cN = m.G1
	if cN == 0 {
		goto ah
	}
	O = am
ai:
	cO = m.G1
	aZ = 0
	if base.B2i32(cO == aZ)|base.B2i32(aY == aZ) != 0 {
		goto aj
	}
	a0 = O
ak:
	cR = m.G1
	if cR == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a2 = 1
	c1 = m.G1
	if c1 == a2 {
		v = d
		w = u
		x = J
		y = K
		z = ak
		A = c
		B = L
		C = N
		D = a2
		goto a
	}
	e = a1
	goto v
ad:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 12
	cC = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	cE = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = cD
	an = cE
	ao = cF
	goto ae
am:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = O
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	a1 = 0
	goto f
af:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aY = cM
	goto ag
ah:
	O = am<<12 | 256 | 26
	goto ai
aj:
	m.StepsLeft = b - 1
	cP = Fn2815(m, an, O, ao)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto am
	}
	a0 = cP
	goto ak
al:
	a1 = a0
	goto f
w:
	c3 = m.G0
	aq = c3 - 16
	m.G0 = aq
	c4 = *(*int32)(unsafe.Add(a, _consts[33]))
	if c4 == 0 {
		goto an
	}
ao:
	m.G0 = aq + 16
	*(*int32)(unsafe.Add(a, uint32(e+16))) = L
	*(*int32)(unsafe.Add(a, uint32(e+12))) = u
	*(*int32)(unsafe.Add(a, uint32(e+8))) = J
	c6 = *(*int32)(unsafe.Add(a, uint32(e)))
	c7 = *(*int32)(unsafe.Add(a, uint32(K)))
	a3 = c7 & 3932160
	a4 = u
	h = c6
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = a3 | h&-3932161
	if h != ar {
		goto aq
	}
	a7 = a4
	a8 = h
	a9 = ar
ar:
	ba = d + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(ba)))
	as = ba
	P = a7
	at = a8
	Q = c9
	R = a3
	S = a9
	goto x
an:
	c5 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = c5
	goto ao
aq:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	a5 = base.B2i32(h == o)
	if h == o {
		goto as
	}
	a6 = o
at:
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	c8 = base.B2i32(h != o)
	if h != o {
		a4 = a5
		h = o
		goto ap
	}
	a7 = a5
	a8 = o
	a9 = c8
	goto ar
as:
	a6 = ar
	goto at
y:
	bb = 1
	m.StepsLeft = b - 1
	db = Fn2827(m, bb, 48)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bb {
		v = as
		w = P
		x = at
		y = Q
		z = e
		A = c
		B = R
		C = S
		D = 2
		goto a
	}
	f = db
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	de = 18620580
	au = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = au
	*(*int32)(unsafe.Add(a, _consts[79])) = au + 1
	df = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bc = df&240 | 11
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(bc)
	av = bc
	aw = au
	goto B
C:
	ax = 0
	dh = m.G1
	if dh == 2 {
		goto au
	}
	be = ax
	bf = ax
av:
	do = m.G1
	if do == 2 {
		goto aw
	}
	bg = ax
ax:
	dv = m.G1
	if dv == 0 {
		goto ay
	}
	T = be
	U = bf
az:
	dy = m.G1
	if dy == 0 {
		goto aA
	}
	V = T
aB:
	dA = m.G1
	bj = 0
	if base.B2i32(dA == bj)|base.B2i32(bg == bj) != 0 {
		goto aC
	}
	bk = V
aD:
	ay = bk
g:
	dD = m.G1
	if dD == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dN = m.G1
	if dN == 1 {
		v = av
		w = P
		x = f
		y = aw
		z = e
		A = c
		B = R
		C = S
		D = 3
		goto a
	}
	az = bm
	goto D
au:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 8
	dl = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(bd)))
	dn = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	be = dm
	bf = dn
	goto av
aF:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = V
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = U
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 8
	bm = 0
	goto h
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bg = du
	goto ax
ay:
	dw = m.G0
	bh = dw - 16
	m.G0 = bh
	dx = *(*int32)(unsafe.Add(a, _consts[12]))
	T = dx
	U = bh
	goto az
aA:
	if T == 0 {
		goto aG
	}
	dz = *(*int32)(unsafe.Add(a, _consts[80]))
	if dz == 0 {
		ay = T
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bi
	V = bi
	goto aB
aG:
	ay = 18637072
	goto g
aC:
	m.StepsLeft = b - 1
	dB = Fn7216(m, V)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto aF
	}
	bk = dB
	goto aD
aE:
	m.G0 = U + 16
	bm = ay
	goto h
E:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = az
	goto F
G:
	m.StepsLeft = b - 1
	Fn6983(m, c, f, e)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		v = az
		w = P
		x = f
		y = aw
		z = e
		A = c
		B = R
		C = S
		D = 4
		goto a
	}
	goto b
H:
	m.StepsLeft = b
	return c
}
func Fn7059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cv, cw, cx, cy, cz, j, cA, cB, cC, cD, cE, cF, cG, cH, c int32
	var e, A, B, g, bn, bo, aG, cI, cJ, cK, cL, cM, cN, cO, h, cP int32
	var cQ, S, cR, cS, T, d, cT, cU, cV, bp, U, aH, cW, bq, aI, cX int32
	var cY, cZ, c0, c1, c2, c3, f, c4, c5, c6, c7, c8, c9, da, V, db int32
	var aJ, dc, br, bs, bt, dd, de, bu, W, df, bv, dg, dh, X, di, bw int32
	var dj, dk, Y, dl, bx, dm, dn, aK, aL, do, dp, dq, dr, ds, by, dt int32
	var du, dv, dw, dx, dy, bz, aM, dz, dA, Z, dB, aa, dC, F, dD, dE int32
	var dF, dG, dH, ab, dI, dJ, dK, dL, ac, bA, bB, bC, dM, dN, dO, dP int32
	var dQ, dR, dS, bD, dT, dU, aN, bE, bF, bG, bH, bI, dV, ad, dW, bJ int32
	var ae, bK, af, dX, bL, dY, bM, bN, bO, bP, bQ, dZ, aO, aP, d0, bR int32
	var d1, d2, d3, d4, d5, d6, d7, d8, ag, d9, ea, eb, bS, ec, bT, ed int32
	var bU, ee, ah, ai, y, ef, bV, eg, eh, i, ei, ej, bW, aj, ek, el int32
	var aQ, em, bX, en, bY, ak, al, eo, am, ep, an, eq, er, es, et, eu int32
	var G, ev, ew, ex, ey, ez, H, C, bZ, b0, aR, eA, eB, eC, eD, eE int32
	var eF, eG, ao, eH, eI, b1, eJ, eK, aS, k, eL, ap, eM, b2, eN, eO int32
	var aq, eP, eQ, ar, eR, eS, b3, eT, aT, eU, eV, eW, aU, aV, aW, eX int32
	var b4, eY, eZ, e0, aX, aY, aZ, a0, a1, e1, e2, e3, e4, e5, e6, I int32
	var e7, e8, e9, fa, b5, fb, b6, as, at, fc, fd, au, fe, ff, fg, fh int32
	var fi, J, fj, fk, fl, fm, fn, K, D, b7, b8, a2, fo, fp, fq, fr int32
	var fs, ft, fu, av, fv, fw, b9, fx, fy, a3, l, fz, aw, fA, ca, fB int32
	var fC, ax, fD, fE, ay, fF, fG, cb, fH, a4, fI, fJ, fK, a5, a6, a7 int32
	var fL, cc, fM, fN, fO, a8, a9, ba, bb, bc, fP, fQ, fR, fS, fT, fU int32
	var L, fV, fW, fX, fY, fZ, cd, bd, az, f0, ce, cf, cg, n, z, o int32
	var ch, f1, N, f2, f3, ci, f4, aA, aB, f5, be, f6, f7, f8, f9, ga int32
	var bf, gb, gc, gd, aC, cj, ck, ge, gf, gg, gh, gi, gj, gk, bg, gl int32
	var gm, cl, cm, gn, aD, E, gp, cn, gq, gr, bh, gs, gt, gu, gv, co int32
	var gw, gx, cp, cq, gy, gz, gA, gB, gC, gD, bi, gE, gF, gG, gH, gI int32
	var gJ, aE, O, P, Q, gK, gL, gM, bj, gN, aF, gO, cr, gP, gQ, gR int32
	var gS, cs, gT, gU, ct, cu, bk, bl, bm, gV, gW, gX, gY, p, q, r int32
	var s, t, u, v, w, gZ, g0, g1, g2, g3, g4, x, g5, g6, g7 int32
	_, _, _ = eY, fM, gW
	R = 0
	cv = m.G1
	if cv == 2 {
		goto t
	}
	c = l0
	e = l1
	A = l2
	B = l3
	g = l4
	bn = R
	bo = R
	aG = R
u:
	cI = m.G1
	if cI == 2 {
		goto v
	}
	h = R
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	T = bn
	d = bo
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
	U = T
	aH = aG
A:
	cW = m.G1
	bq = 0
	if base.B2i32(cW == bq)|base.B2i32(h == bq) != 0 {
		goto B
	}
C:
	bz = U
	aM = aH
D:
	dz = m.G1
	if dz == 0 {
		goto E
	}
	Z = bz
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	aa = Z
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(h == 1) != 0 {
		goto I
	}
J:
	bT = aa
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ah = A
	ai = bT
	y = aM
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	i = ai
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	ak = ah
	al = B
Q:
	eo = m.G1
	if eo == 0 {
		goto R
	}
	am = ak
S:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
U:
	b5 = am
V:
	fb = m.G1
	if fb == 0 {
		goto W
	}
	as = b5
	at = al
X:
	fc = m.G1
	if fc == 0 {
		goto Y
	}
Z:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 4) != 0 {
		goto aa
	}
f:
	fZ = m.G1
	if fZ == 0 {
		goto ab
	}
	bd = as
	az = at
ac:
	f0 = m.G1
	if f0 == 0 {
		goto ad
	}
	cf = az
	cg = g
ae:
	n = bd
	z = cf
	o = cg
	ch = y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f1 = m.G1
	if f1 == 0 {
		goto ag
	}
	aA = n
	aB = ch
ah:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
aj:
	gI = m.G1
	if gI == 0 {
		goto ak
	}
	aE = aA
	O = z
	P = o
	Q = aB
b:
	gK = m.G1
	if gK == 0 {
		goto al
	}
	bj = aE
am:
	gN = m.G1
	if gN == 0 {
		goto an
	}
	aF = bj
ao:
	gO = m.G1
	if aF != 0 {
		goto ap
	}
	cr = 1
aq:
	if cr != 0 {
		goto ar
	}
as:
	gR = m.G1
	if gR == 0 {
		goto at
	}
	bk = c
	bl = e
	bm = aF
au:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 7) != 0 {
		goto av
	}
g:
	gY = m.G1
	if gY == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 32
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cA
	e = cH
	A = cB
	B = cC
	g = cD
	bn = cE
	bo = cF
	aG = cG
	goto u
a:
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = w
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 4
	g4 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = v
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 32
	m.StepsLeft = b
	return 0
v:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	h = cO
	goto w
x:
	cQ = m.G0
	S = cQ - 48
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(S)+32)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(A+8)))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	T = base.B2i32(cS&15 == 11)
	d = S
	goto y
z:
	if T != 0 {
		bz = T
		aM = aG
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, _consts[81]))
	cV = base.B2i32(c == 2)
	if c == 2 {
		goto ax
	}
	bp = c
ay:
	U = bp
	aH = cV
	goto A
ax:
	bp = cU
	goto ay
B:
	aI = 0
	cX = m.G1
	if cX == 2 {
		goto az
	}
	f = U
aA:
	c4 = m.G1
	if c4 == 2 {
		goto aB
	}
	V = aI
aC:
	db = m.G1
	if db != 0 {
		goto aD
	}
	aJ = base.B2i32(f == 0)
aE:
	dc = m.G1
	if dc == 0 {
		goto aF
	}
	bs = aJ
	bt = aI
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	W = f
aI:
	df = m.G1
	bv = 0
	if base.B2i32(df == bv)|base.B2i32(V == bv) != 0 {
		goto aJ
	}
aK:
	dh = m.G1
	if dh == 0 {
		goto aL
	}
	X = W
aM:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(V == 1) != 0 {
		goto aN
	}
aO:
	dk = m.G1
	if dk == 0 {
		goto h
	}
	Y = X
i:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(V == 2) != 0 {
		goto aP
	}
aQ:
	dn = m.G1
	if dn == 0 {
		goto aR
	}
h:
	dy = m.G1
	if dy == 1 {
		p = c
		q = e
		r = A
		s = B
		t = g
		u = U
		v = aH
		w = 0
		goto a
	}
	goto C
az:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	f = c3
	goto aA
c:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = aL
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + by
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aK
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + by
	goto h
aB:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	V = da
	goto aC
aD:
	aJ = aI
	goto aE
aF:
	if aJ != 0 {
		Y = f
		goto i
	}
	if f&3 != 0 {
		Y = f
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	bs = br
	bt = base.B2i32(br&2048 == 0)
	goto aG
aH:
	if bt != 0 {
		X = f
		goto aM
	}
	if bs&8223 == 8194 {
		goto aS
	}
	bu = f
aT:
	W = bu
	goto aI
aS:
	de = *(*int32)(unsafe.Add(a, uint32(f+68)))
	bu = de
	goto aT
aJ:
	m.StepsLeft = b - 1
	Fn2455(m, W)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		aK = W
		aL = 0
		goto c
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn1752(m, X)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dj = m.G1
	if dj == bw {
		aK = X
		aL = bw
		goto c
	}
	goto aO
aP:
	bx = 2
	m.StepsLeft = b - 1
	Fn2348(m, Y, bx)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aK = Y
		aL = bx
		goto c
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	dA = *(*int32)(unsafe.Add(a, _consts[33]))
	Z = dA
	goto F
G:
	if Z != 0 {
		bT = Z
		goto K
	}
	aa = d + 44
	goto H
I:
	F = 0
	dD = m.G1
	if dD == 2 {
		goto aU
	}
	ac = aa
	bA = F
	bB = F
	bC = F
aV:
	dM = m.G1
	if dM == 2 {
		goto aW
	}
	bD = F
aX:
	dT = m.G1
	if dT == 0 {
		goto aY
	}
	bJ = F
	ae = bA
	bK = bB
	af = bC
aZ:
	dX = m.G1
	if dX == 0 {
		goto a0
	}
	aP = bK
a1:
	d0 = m.G1
	bR = 0
	if base.B2i32(d0 == bR)|base.B2i32(bD == bR) != 0 {
		goto a2
	}
j:
	d2 = m.G1
	if d2 == 0 {
		goto a3
	}
k:
	bS = 1
	ec = m.G1
	if ec == bS {
		p = c
		q = e
		r = A
		s = B
		t = g
		u = aa
		v = aM
		w = bS
		goto a
	}
	goto J
aU:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = dI
	bA = dL
	bB = dJ
	bC = dK
	goto aV
a4:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ae
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	goto k
aW:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bD = dS
	goto aX
aY:
	dU = m.G0
	aN = dU - 16
	m.G0 = aN
	bE = *(*int32)(unsafe.Add(a, _consts[36]))
	bF = *(*int32)(unsafe.Add(a, _consts[33]))
	if bF != 0 {
		ad = bF
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bG
	bH = 0
	bI = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if bI == bH {
		ad = bH
		goto l
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	ad = dV
l:
	dW = *(*int32)(unsafe.Add(a, uint32(bE+44)))
	bJ = base.B2i32(ad != dW)
	ae = aN
	bK = ad
	af = bE
	goto aZ
a0:
	if bJ == 0 {
		goto a5
	}
	bN = *(*int32)(unsafe.Add(a, _consts[33]))
	if bN != 0 {
		aO = bN
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bO
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(bO+28)))
	if bQ == bP {
		aO = bP
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ+12)))
	aO = dZ
m:
	aP = aO
	goto a1
a5:
	bL = af + 48
	dY = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = dY + 1
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	*(*int32)(unsafe.Add(a, uint32(ac))) = bM
	goto j
a2:
	m.StepsLeft = b - 1
	Fn7437(m, aP, af, ac)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto a4
	}
	goto j
a3:
	m.G0 = ae + 16
	goto k
L:
	bU = *(*int32)(unsafe.Add(a, uint32(A+8)))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	ah = bU
	ai = ee & 15
	y = d + 32
	goto M
N:
	bV = 0
	m.StepsLeft = b - 1
	eg = Fn7037(m, c, e, g, B, ai, ah, bV, bV, y)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		p = c
		q = e
		r = ah
		s = B
		t = g
		u = ai
		v = y
		w = 2
		goto a
	}
	i = eg
	goto O
P:
	ej = *(*int32)(unsafe.Add(a, _consts[33]))
	if ej == 0 {
		goto a6
	}
a7:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ak = bY
	al = base.B2i32(bY == 0)
	goto Q
a6:
	bW = 44
	aj = *(*int32)(unsafe.Add(a, _consts[36]))
	ek = *(*int32)(unsafe.Add(a, uint32(aj+184)))
	el = *(*int32)(unsafe.Add(a, uint32(aj+bW)))
	if ek == el {
	}
	aQ = aj + 48
	em = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bX = em - 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bX
	*(*int32)(unsafe.Add(a, uint32(d+bW))) = bX
	en = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if en == 0 {
		goto a8
	}
a9:
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(aj+44))) = 0
	goto a9
R:
	if al != 0 {
		b5 = ak
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ak
	am = d + 16
	goto S
T:
	an = 0
	eq = m.G1
	if eq == 2 {
		goto ba
	}
	H = 16960550
	C = am
	bZ = an
	b0 = an
	aR = an
bb:
	eA = m.G1
	if eA == 2 {
		goto bc
	}
	ao = an
bd:
	eH = m.G1
	if eH == 0 {
		goto be
	}
	aS = bZ
	k = b0
bf:
	eL = m.G1
	if eL == 0 {
		goto bg
	}
	ap = aS
bh:
	eM = m.G1
	b2 = 0
	if base.B2i32(eM == b2)|base.B2i32(ao == b2) != 0 {
		goto bi
	}
	aq = ap
bj:
	eP = m.G1
	if eP == 0 {
		goto bk
	}
	ar = aR
bl:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(ao == 1) != 0 {
		goto bm
	}
	aT = C
bn:
	eU = m.G1
	if eU == 0 {
		goto bo
	}
	aU = H
	aV = aT
	aW = aq
bp:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(ao == 2) != 0 {
		goto bq
	}
n:
	e0 = m.G1
	if e0 == 0 {
		goto br
	}
o:
	fa = m.G1
	if fa == 1 {
		p = c
		q = e
		r = am
		s = al
		t = g
		u = i
		v = y
		w = 3
		goto a
	}
	goto U
ba:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 20
	eu = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(G)))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = ev
	C = ez
	bZ = ew
	b0 = ex
	aR = ey
	goto bb
d:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = a1
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = a0
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 20
	goto o
bc:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	ao = eG
	goto bd
be:
	eI = m.G0
	b1 = eI - 16
	m.G0 = b1
	m.StepsLeft = b - 1
	eJ = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	aS = base.B2i32(eK&-3 == 0)
	k = b1
	goto bf
bg:
	if aS != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	ap = k + 8
	goto bh
bi:
	m.StepsLeft = b - 1
	eN = Fn7181(m, ap)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aX = H
		aY = C
		aZ = ap
		a0 = aR
		a1 = 0
		goto d
	}
	aq = eN
	goto bj
bk:
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ar = eQ
	goto bl
bm:
	m.StepsLeft = b - 1
	eS = Fn2352(m, 0, aq, ar, H, C)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	eT = m.G1
	if eT == b3 {
		aX = H
		aY = C
		aZ = aq
		a0 = ar
		a1 = b3
		goto d
	}
	aT = eS
	goto bn
bo:
	eV = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aT
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	aU = eV
	aV = eW
	aW = k + 12
	goto bp
bq:
	b4 = 1
	m.StepsLeft = b - 1
	eY = Fn7065(m, aU, aV, b4, aW)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == b4 {
		aX = aU
		aY = aV
		aZ = aW
		a0 = ar
		a1 = 2
		goto d
	}
	goto n
br:
	m.G0 = k + 16
	goto o
W:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	as = b6
	at = base.B2i32(b6 == 0)
	goto X
Y:
	if at != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	goto Z
aa:
	au = 0
	fe = m.G1
	if fe == 2 {
		goto bs
	}
	K = 16960550
	D = d
	b7 = au
	b8 = au
	a2 = au
bt:
	fo = m.G1
	if fo == 2 {
		goto bu
	}
	av = au
bv:
	fv = m.G1
	if fv == 0 {
		goto bw
	}
	a3 = b7
	l = b8
bx:
	fz = m.G1
	if fz == 0 {
		goto by
	}
	aw = a3
bz:
	fA = m.G1
	ca = 0
	if base.B2i32(fA == ca)|base.B2i32(av == ca) != 0 {
		goto bA
	}
	ax = aw
bB:
	fD = m.G1
	if fD == 0 {
		goto bC
	}
	ay = a2
bD:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(av == 1) != 0 {
		goto bE
	}
	a4 = D
bF:
	fI = m.G1
	if fI == 0 {
		goto bG
	}
	a5 = K
	a6 = a4
	a7 = ax
bH:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(av == 2) != 0 {
		goto bI
	}
p:
	fO = m.G1
	if fO == 0 {
		goto bJ
	}
q:
	fY = m.G1
	if fY == 1 {
		p = c
		q = e
		r = as
		s = at
		t = g
		u = i
		v = y
		w = 4
		goto a
	}
	goto f
bs:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 20
	fi = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(J)))
	fk = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = fj
	D = fn
	b7 = fk
	b8 = fl
	a2 = fm
	goto bt
e:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bc
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = bb
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 20
	goto q
bu:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	av = fu
	goto bv
bw:
	fw = m.G0
	b9 = fw - 16
	m.G0 = b9
	m.StepsLeft = b - 1
	fx = Fn7081(m)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	a3 = base.B2i32(fy == 2)
	l = b9
	goto bx
by:
	if a3 != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = D
	aw = l + 8
	goto bz
bA:
	m.StepsLeft = b - 1
	fB = Fn7181(m, aw)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		a8 = K
		a9 = D
		ba = aw
		bb = a2
		bc = 0
		goto e
	}
	ax = fB
	goto bB
bC:
	fE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ay = fE
	goto bD
bE:
	m.StepsLeft = b - 1
	fG = Fn2352(m, 0, ax, ay, K, D)
	a = m.M
	b = m.StepsLeft
	cb = 1
	fH = m.G1
	if fH == cb {
		a8 = K
		a9 = D
		ba = ax
		bb = ay
		bc = cb
		goto e
	}
	a4 = fG
	goto bF
bG:
	fJ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a4
	fK = *(*int32)(unsafe.Add(a, _consts[2]))
	a5 = fJ
	a6 = fK
	a7 = l + 12
	goto bH
bI:
	cc = 1
	m.StepsLeft = b - 1
	fM = Fn7065(m, a5, a6, cc, a7)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == cc {
		a8 = a5
		a9 = a6
		ba = a7
		bb = ay
		bc = 2
		goto e
	}
	goto p
bJ:
	m.G0 = l + 16
	goto q
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bd = cd
	az = base.B2i32(cd == 0)
	goto ac
ad:
	if az != 0 {
		aE = bd
		O = az
		P = g
		Q = y
		goto b
	}
	ce = 0
	cf = ce
	cg = ce
	goto ae
ag:
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N&8192 == 0 {
		goto bK
	}
	if uint32(int32(uint32(N)>>15)&127) <= uint32(o) {
		aE = n
		O = z
		P = o
		Q = N
		goto b
	}
	ci = n + 12
bL:
	f4 = *(*int32)(unsafe.Add(a, uint32(ci+z)))
	aA = f4
	aB = N
	goto ah
bK:
	f2 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if f2 <= o {
		aE = n
		O = z
		P = o
		Q = N
		goto b
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(n+20)))
	ci = f3
	goto bL
ai:
	be = 0
	f6 = m.G1
	if f6 == 2 {
		goto bM
	}
	aC = aA
	cj = be
	ck = be
bN:
	ge = m.G1
	if ge == 2 {
		goto bO
	}
	bg = be
bP:
	gl = m.G1
	if gl == 0 {
		goto bQ
	}
	aD = cj
	E = ck
bR:
	gp = m.G1
	cn = 0
	if base.B2i32(gp == cn)|base.B2i32(bg == cn) != 0 {
		goto bS
	}
	bh = aD
bT:
	gs = m.G1
	if gs == 0 {
		goto bU
	}
bV:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(bg == 1) != 0 {
		goto bW
	}
bX:
	gx = m.G1
	if gx == 0 {
		goto bY
	}
r:
	gH = m.G1
	if gH == 1 {
		p = c
		q = e
		r = aA
		s = z
		t = o
		u = i
		v = aB
		w = 5
		goto a
	}
	goto aj
bM:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 12
	ga = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(bf)))
	gc = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	aC = gb
	cj = gd
	ck = gc
	goto bN
s:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = cq
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = aC
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cp
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 12
	goto r
bO:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 4
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	bg = gk
	goto bP
bQ:
	gm = m.G0
	cl = 16
	cm = gm - cl
	m.G0 = cm
	gn = *(*int32)(unsafe.Add(a, uint32(aC+cl)))
	aD = gn
	E = cm
	goto bR
bS:
	m.StepsLeft = b - 1
	gq = Fn6792(m, aD)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		cp = aD
		cq = 0
		goto s
	}
	bh = gq
	goto bT
bU:
	gt = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	m.StepsLeft = b - 1
	gu = Fn6300(m, gt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn2356(m, 3, 16801043, E)
	a = m.M
	b = m.StepsLeft
	co = 1
	gw = m.G1
	if gw == co {
		cp = bh
		cq = co
		goto s
	}
	goto bX
bY:
	m.G0 = E + 16
	goto r
ak:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	n = gJ
	z = z + 4
	o = o + 1
	ch = aB
	goto af
al:
	gL = *(*int32)(unsafe.Add(a, _consts[36]))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL+200))))
	bj = base.B2i32(gM&1 == 0)
	goto am
an:
	if bj != 0 {
		goto g
	}
	aF = base.B2i32(i == 0)
	goto ao
ap:
	cr = gO
	goto aq
ar:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(h == 6) != 0 {
		goto bZ
	}
b0:
	goto as
bZ:
	m.StepsLeft = b - 1
	Fn6544(m, i)
	a = m.M
	b = m.StepsLeft
	gQ = m.G1
	if gQ == 1 {
		p = c
		q = e
		r = aF
		s = O
		t = P
		u = i
		v = Q
		w = 6
		goto a
	}
	goto b0
at:
	if e&1 != 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	gS = Fn6298(m, e)
	a = m.M
	b = m.StepsLeft
	cs = gS
b2:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cs
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if gT&8223 == 8194 {
		goto b3
	}
	ct = 2977
	cu = c
b4:
	bk = cu
	bl = d + 44
	bm = ct
	goto au
b1:
	cs = e<<8 | 14
	goto b2
b3:
	gU = *(*int32)(unsafe.Add(a, uint32(c+68)))
	ct = 2993
	cu = gU
	goto b4
av:
	m.StepsLeft = b - 1
	gW = Fn7039(m, bk, bm, bl)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		p = bk
		q = bl
		r = bm
		s = O
		t = P
		u = i
		v = Q
		w = 7
		goto a
	}
	goto g
aw:
	m.G0 = d + 48
	m.StepsLeft = b
	return i
}
func Fn7155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bn, bo, bp, bq, br, f, bs, bt, bu, bv, bw, bx, by, bz, bA int32
	var bB, g, k, l, ae, e, aw, ax, ay, az, aA, bC, bD, bE, bF, bG int32
	var bH, bI, n, bJ, bK, h, bL, af, aB, aC, aD, ag, aE, bM, aF, bN int32
	var ah, ai, c, L, t, u, G, bO, aG, bP, bQ, o, bR, bS, bT, bU int32
	var bV, bW, bX, aH, bY, bZ, d, aI, b0, b1, aj, b2, b3, b4, b5, b6 int32
	var b7, b8, b9, aJ, ca, aK, cb, ak, cc, aL, cd, ce, cf, cg, ch, ci int32
	var cj, aM, ck, cl, cm, aN, aO, cn, N, co, O, P, cp, aP, aQ, cq int32
	var cr, al, cs, ct, cu, p, am, aR, cv, cw, j, H, cx, I, cy, cz int32
	var cA, cB, cC, Q, cD, cE, cF, cG, R, aS, aT, aU, cH, cI, cJ, cK int32
	var cL, cM, cN, aV, cO, cP, aW, aX, aY, aZ, cQ, a0, a1, a2, cR, cS int32
	var cT, an, a3, ao, ap, aq, a4, a5, ar, cU, a6, cV, cW, cX, cY, cZ int32
	var c0, c1, c2, S, c3, c4, c5, a7, c6, T, c7, c8, c9, da, a8, a9 int32
	var ba, bb, bc, as, J, q, v, db, U, w, bd, dc, dd, de, V, df int32
	var dg, dh, W, di, dj, X, dk, dl, dm, be, dn, bf, bg, do, dp, dq int32
	var dr, bh, Y, ds, dt, du, bi, dv, dw, bj, bk, r, Z, aa, ab, ac int32
	var dx, dy, at, dz, bl, au, av, bm, dA, K, dB, dC, ad, dD, dE, dF int32
	var x, y, z, A, B, C, D, E, F, dG, dH, dI, dJ, dK, dL, i int32
	var dM, dN, dO int32
	_ = dl
	s = 0
	bn = m.G1
	if bn == 2 {
		goto i
	}
	g = l0
	k = l1
	l = l2
	ae = l3
	e = l4
	aw = s
	ax = s
	ay = s
	az = s
	aA = s
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	n = s
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	ai = ae
	c = aw
	L = ax
	t = ay
	u = az
	G = aA
n:
	bO = m.G1
	aG = 0
	if base.B2i32(bO == aG)|base.B2i32(n == aG) != 0 {
		goto o
	}
	o = ai
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(n == 1) != 0 {
		goto s
	}
	N = L
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	O = o
	P = N
v:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
	al = t
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	p = O
	am = P
	aR = al
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	j = e
	H = aR
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(n == 3) != 0 {
		goto C
	}
	T = am
D:
	c7 = m.G1
	if c7 == 0 {
		goto E
	}
	bc = g
	as = k
	J = l
	q = T
	v = H
F:
	db = m.G1
	if db == 0 {
		goto G
	}
	U = u
H:
	w = bc
	bd = as
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = m.G1
	if dc == 0 {
		goto J
	}
	V = bd
K:
	df = m.G1
	if df == 0 {
		goto L
	}
	W = V
M:
	di = m.G1
	if di == 0 {
		goto N
	}
	X = W
O:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(n == 4) != 0 {
		goto P
	}
Q:
	be = X
R:
	dn = m.G1
	if dn == 0 {
		goto S
	}
	bg = be
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(n == 5) != 0 {
		goto U
	}
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	bh = w
X:
	Y = bh
Y:
	ds = m.G1
	if ds == 0 {
		goto Z
	}
f:
	du = m.G1
	if du == 0 {
		goto aa
	}
	bj = q
	bk = v
ab:
	r = p
	Z = j
	aa = bj
	ab = bk
	ac = G
c:
	dx = m.G1
	if dx == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 40
	br = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+24))
	by = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = bs
	k = bB
	l = bt
	ae = bu
	e = bv
	aw = bw
	ax = bx
	ay = by
	az = bz
	aA = bA
	goto j
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = F
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = G
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 40
	m.StepsLeft = b
	return 0
k:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	n = bI
	goto l
m:
	bK = m.G0
	h = bK - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = g
	bL = *(*int32)(unsafe.Add(a, uint32(e+8)))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = e
	af = 0
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = af
	aB = 12
	aC = *(*int32)(unsafe.Add(a, uint32(e+aB)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(e+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD+aB)))
	aF = base.B2i32(aE != bM)
	if aF == af {
		goto ad
	}
	ah = af
ae:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ah
	ai = ah
	c = h
	L = ag
	t = aF
	u = aE
	G = aC
	goto n
ad:
	bN = *(*int32)(unsafe.Add(a, uint32(ag+48)))
	ah = bN
	goto ae
o:
	m.StepsLeft = b - 1
	bP = Fn2944(m, 24600)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		x = g
		y = k
		z = l
		A = ai
		B = e
		C = L
		D = t
		E = u
		F = 0
		goto a
	}
	o = bP
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	goto r
s:
	bT = m.G1
	if bT == 2 {
		goto af
	}
	d = o
	aI = 0
ag:
	b0 = m.G0
	b1 = m.G1
	if b1 != 0 {
		goto ah
	}
	aj = b0
ai:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto aj
	}
	aJ = 0
ak:
	if base.B2i32(b2 == 0)|base.B2i32(aJ == 0) != 0 {
		goto al
	}
	aL = d
am:
	cd = m.G1
	if cd == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = 1
	cn = m.G1
	if cn == aO {
		x = g
		y = k
		z = l
		A = o
		B = e
		C = L
		D = t
		E = u
		F = aO
		goto a
	}
	N = aN
	goto t
ao:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = d
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aj
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	aN = 0
	goto g
af:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 8
	bX = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aH)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	d = bY
	aI = bZ
	goto ag
ah:
	aj = aI
	goto ai
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	aJ = b9
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	switch ca {
	case 0:
		goto ap
	case 1:
		goto aq
	default:
	case 3:
		goto ar
	}
	m.StepsLeft = b - 1
	Fn8100(m, 16946646, 16886370, 108, 16837513)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		goto ao
	}
	aL = ak
	goto am
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[86])) = d
	m.StepsLeft = b - 1
	Fn8223(m, d)
	a = m.M
	b = m.StepsLeft
	ak = -1
	goto d
ar:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = 2
	*(*int32)(unsafe.Add(a, _consts[84])) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	ak = cb
	goto d
aq:
	m.StepsLeft = b - 1
	Fn8224(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = 2
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[84])) = aK
	ak = aK
	goto d
an:
	m.G0 = aj
	aN = aL
	goto g
u:
	if N != 0 {
		p = o
		am = N
		aR = t
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c + 4
	O = c + 44
	P = 0
	goto v
w:
	aP = 1
	aQ = 2
	m.StepsLeft = b - 1
	cq = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, g, l, aP, O, aQ)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == aP {
		x = g
		y = k
		z = l
		A = O
		B = e
		C = P
		D = t
		E = u
		F = aQ
		goto a
	}
	al = cq
	goto x
y:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = ct
	Z = e
	aa = P
	ab = al
	ac = cu
	goto c
A:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j = cw
	H = 2
	goto B
C:
	I = 0
	cy = m.G1
	if cy == 2 {
		goto as
	}
	R = j
	aS = I
	aT = I
	aU = I
at:
	cH = m.G1
	if cH == 2 {
		goto au
	}
	aV = I
av:
	cO = m.G1
	cP = m.G1
	if cP != 0 {
		goto aw
	}
	aW = 12
	aX = *(*int32)(unsafe.Add(a, uint32(R+aW)))
	aY = 16
	aZ = aX + aY
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(R+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+aY)))
	cR = *(*int32)(unsafe.Add(a, uint32(a2+44)))
	cS = *(*int32)(unsafe.Add(a, uint32(a1+aW)))
	if cR == cS {
		goto ax
	}
	an = a0
ay:
	a3 = *(*int32)(unsafe.Add(a, uint32(aX+20)))
	ao = cQ
	ap = a3
	aq = an
	a4 = base.B2i32(an == a3)
az:
	if a4 != 0 {
		goto aA
	}
	a5 = 1
aB:
	ar = 0
	cU = m.G1
	if base.B2i32(cU == ar)|base.B2i32(aV == ar) != 0 {
		goto aC
	}
	a6 = ar
aD:
	if a6 != 0 {
		goto aE
	}
aF:
	cW = m.G1
	if cW == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c6 = m.G1
	if c6 == 1 {
		x = g
		y = k
		z = l
		A = p
		B = j
		C = am
		D = H
		E = u
		F = 3
		goto a
	}
	T = a7
	goto D
as:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(Q)))
	cE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cD
	aS = cG
	aT = cE
	aU = cF
	goto at
aH:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = 0
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	a7 = 0
	goto h
au:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	aV = cN
	goto av
aw:
	ao = aS
	ap = aT
	aq = aU
	a4 = I
	goto az
ax:
	cT = *(*int32)(unsafe.Add(a, uint32(a2+48)))
	an = cT
	goto ay
aA:
	a5 = cO
	goto aB
aC:
	a6 = a5
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn7443(m, ap, aq)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto aH
	}
	goto aF
aG:
	a7 = ao
	goto h
E:
	if T != 7 {
		r = p
		Z = j
		aa = T
		ab = H
		ac = G
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+76)))
	da = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	if g == da {
		a8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		a9 = a8 + 8
		ba = *(*int32)(unsafe.Add(a, uint32(a9)))
		bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
		bc = ba
		as = base.B2i32(ba == bb)
		J = a9
		q = a8
		v = bb
		goto F
	}
	r = p
	Z = j
	aa = 7
	ab = H
	ac = G
	goto c
G:
	if as != 0 {
		goto f
	}
	U = q + 20
	goto H
J:
	dd = *(*int32)(unsafe.Add(a, uint32(w+16)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	V = base.B2i32(de&2147418113 == 1431633921)
	goto K
L:
	if V != 0 {
		bg = V
		goto T
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q+16)))
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	W = base.B2i32(dg&(dh^-1) == 0)
	goto M
N:
	if W != 0 {
		be = W
		goto R
	}
	dj = *(*int32)(unsafe.Add(a, uint32(q+28)))
	X = dj
	goto O
P:
	m.StepsLeft = b - 1
	dl = Fn6366(m, X, 0)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		x = w
		y = X
		z = J
		A = p
		B = j
		C = q
		D = v
		E = U
		F = 4
		goto a
	}
	goto Q
S:
	bf = w + 28
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	Y = bf
	goto Y
U:
	m.StepsLeft = b - 1
	Fn7139(m)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		x = w
		y = bg
		z = J
		A = p
		B = j
		C = q
		D = v
		E = U
		F = 5
		goto a
	}
	goto V
W:
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	bh = dr
	goto X
Z:
	dt = base.B2i32(Y != v)
	if Y != v {
		w = Y
		bd = dt
		goto I
	}
	goto f
aa:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(bi+76))) = 2
	dv = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+4)))
	bj = 0
	bk = dw
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(Z+12))) = ac
	dy = m.G0
	at = dy - 16
	m.G0 = at
	if r == 0 {
		goto e
	}
	dz = *(*int32)(unsafe.Add(a, _consts[36]))
	if dz != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn8210(m, r)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = at + 16
	dE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if dE != 0 {
		goto aJ
	}
aK:
	m.G0 = c + 48
	m.StepsLeft = b
	return ab
aI:
	bl = *(*int32)(unsafe.Add(a, _consts[33]))
	if bl == 0 {
		goto aL
	}
	K = bl
aM:
	if K == 0 {
		ad = K
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, _consts[35]))
	if dB != 0 {
		ad = K
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(K+328)))
	m.StepsLeft = b - 1
	Fn2890(m, dC, r)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	dD = Fn2800(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2890(m, dD, r)
	a = m.M
	b = m.StepsLeft
	goto e
aL:
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	av = 0
	if au == av {
		ad = av
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if bm == 0 {
		ad = av
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	K = dA
	goto aM
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(dF))) = aa
	goto aK
}
func Fn7212(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, a5, a6, a7, a8, a9, f, ba, bb, bc, bd, be, bf, bg, bh, d int32
	var H, I, al, z, am, an, J, bi, bj, bk, bl, bm, bn, bo, j, bp int32
	var bq, K, ao, br, bs, A, k, L, bt, bu, ap, bv, bw, g, N, h int32
	var bx, aq, ar, by, bz, bA, bB, bC, O, bD, bE, bF, P, Q, R, bG int32
	var bH, bI, bJ, bK, bL, bM, as, bN, B, bO, at, bP, bQ, au, bR, bS int32
	var bT, bU, bV, bW, bX, S, bY, bZ, b0, av, b1, c, b2, C, b3, T int32
	var D, b4, aw, b5, b6, ax, b7, ay, az, v, b8, b9, ca, aA, cb, aB int32
	var E, aC, aD, cc, aE, U, cd, ce, aF, w, cf, aG, l, aH, V, W int32
	var x, X, n, aI, y, cg, ch, aJ, o, aK, aL, Y, aM, Z, aN, aO int32
	var aa, ab, aP, aQ, ac, ad, ae, ci, cj, ck, af, cl, aR, ag, ah, ai int32
	var aj, cm, cn, F, co, cp, cq, aS, aT, aU, aV, aW, cr, aX, cs, ct int32
	var cu, cv, cw, cx, cy, aY, cz, cA, cB, cC, cD, cE, cF, aZ, cG, cH int32
	var a0, a1, ak, cI, a2, a3, cJ, cK, cL, cM, cN, cO, cP, a4, cQ, cR int32
	var cS, cT, cU, cV, cW, p, q, r, s, t, u, cX, cY, cZ, c0, c1 int32
	var c2, i, c3, c4, c5 int32
	var G int64
	e = 0
	a5 = m.G1
	if a5 == 2 {
		goto e
	}
	d = l0
	H = l1
	I = e
	al = e
	z = e
	am = e
	an = e
	J = e
f:
	bi = m.G1
	if bi == 2 {
		goto g
	}
	j = e
h:
	bp = m.G1
	if bp == 0 {
		goto i
	}
	A = al
	k = am
	L = an
j:
	bt = m.G1
	if bt == 0 {
		goto k
	}
	g = I
	N = A
	h = J
l:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(j == aq) != 0 {
		goto m
	}
	c = z
n:
	b2 = m.G1
	if b2 != 0 {
		goto o
	}
	C = base.B2i32(g == 0)
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	D = C
r:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
t:
	b6 = m.G1
	if b6 == 0 {
		v = D
		goto b
	}
	ax = D
u:
	b7 = m.G1
	if b7 == 0 {
		goto v
	}
	az = ax
w:
	v = az
b:
	b8 = m.G1
	b9 = m.G1
	if b9 != 0 {
		goto x
	}
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(c+16))) = uint8(ca)
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aA
	cb = *(*int32)(unsafe.Add(a, uint32(k+28)))
	aB = *(*int32)(unsafe.Add(a, uint32(cb+156)))
	E = aB
	aC = base.B2i32(aB == aA)
y:
	if aC != 0 {
		goto z
	}
	aD = 1
A:
	if aD != 0 {
		goto B
	}
	w = c
C:
	cf = m.G1
	if cf == 0 {
		goto D
	}
	ac = d
	ad = E
	ae = v
E:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	af = ad
G:
	cl = m.G1
	if cl == 0 {
		goto H
	}
	aR = ac
	ag = af
	ah = ae
	ai = w
	aj = h
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	F = aR
K:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
M:
	cq = m.G1
	if cq == 0 {
		goto N
	}
	aS = F
	aT = ag
	aU = ah
	aV = ai
	aW = aj
O:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	cW = m.G1
	if cW == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	be = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ba
	H = bh
	I = bb
	al = bc
	z = bd
	am = be
	an = bf
	J = bg
	goto f
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = u
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 32
	m.StepsLeft = b
	return 0
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	j = bo
	goto h
i:
	bq = m.G0
	K = bq - 16
	m.G0 = K
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ao
	br = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br+84))))
	A = bs & 31
	k = ao
	L = K
	goto j
k:
	if A != 0 {
		aR = d
		ag = I
		ah = A
		ai = z
		aj = J
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+28)))
	ap = bu + 152
	bv = *(*int32)(unsafe.Add(a, uint32(ap)))
	bw = *(*int32)(unsafe.Add(a, _consts[81]))
	g = bw
	N = ap
	h = bv
	goto l
m:
	ar = 2
	by = m.G1
	if by == ar {
		goto S
	}
	P = 1
	Q = ar
	R = 20
T:
	bG = m.G1
	if bG == 2 {
		goto U
	}
	as = 0
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	B = P
X:
	bO = m.G1
	at = 0
	if base.B2i32(bO == at)|base.B2i32(as == at) != 0 {
		goto Y
	}
	au = B
Z:
	bR = m.G1
	if bR == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b1 = m.G1
	if b1 == 1 {
		p = d
		q = g
		r = N
		s = z
		t = h
		u = 0
		goto a
	}
	c = av
	goto n
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 12
	bC = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	bE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(O)+8))
	P = bD
	Q = bE
	R = bF
	goto T
ab:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(S))) = B
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = R
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	av = 0
	goto c
U:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	as = bM
	goto V
W:
	B = P<<12 | 0 | 26
	goto X
Y:
	m.StepsLeft = b - 1
	bP = Fn2815(m, Q, B, R)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ab
	}
	au = bP
	goto Z
aa:
	av = au
	goto c
o:
	C = N
	goto p
q:
	if C != 0 {
		ax = C
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	T = g & 3
	if T != 0 {
		v = T
		goto b
	}
	D = T
	goto r
s:
	m.StepsLeft = b - 1
	Fn2819(m, c, g)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b5 = m.G1
	if b5 == aw {
		p = d
		q = g
		r = D
		s = c
		t = h
		u = aw
		goto a
	}
	goto t
v:
	ay = c + 8
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	az = ay
	goto w
x:
	E = g
	aC = v
	goto y
z:
	aD = b8
	goto A
B:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(j == 2) != 0 {
		goto ac
	}
	aF = c
ad:
	w = aF
	goto C
ac:
	aE = 2
	U = 0
	m.StepsLeft = b - 1
	cd = Fn6943(m, E, aE, U, c, U, U)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		p = d
		q = E
		r = v
		s = c
		t = h
		u = aE
		goto a
	}
	aF = cd
	goto ad
D:
	aG = 8
	l = *(*int32)(unsafe.Add(a, uint32(k+aG)))
	aH = 28
	V = l - aH
	W = 4
	x = *(*int32)(unsafe.Add(a, uint32(l+W)))
	X = *(*int32)(unsafe.Add(a, uint32(d+W)))
	n = *(*int32)(unsafe.Add(a, uint32(X+aG)))
	aI = 2
	y = x + n<<(uint(aI)%32)
	cg = *(*int32)(unsafe.Add(a, uint32(X+W)))
	if uint32(V) <= uint32(y+cg<<(uint(aI)%32)+aH) {
		aS = d
		aT = n
		aU = x
		aV = w
		aW = h
		goto O
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if n <= 0 {
		goto d
	}
	aJ = n & 7
	if 8 <= uint32(n) {
		goto ae
	}
	aM = e
af:
	Z = aM<<2 + x
	aN = aJ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 2
	aO = aN - 1
	if aO != 0 {
		Z = Z + 4
		aN = aO
		goto ag
	}
d:
	*(*int32)(unsafe.Add(a, uint32(y))) = w
	aa = 8
	ab = y + aa
	*(*int32)(unsafe.Add(a, uint32(ab))) = 1145307171
	*(*int32)(unsafe.Add(a, uint32(y+4))) = H | 1
	*(*int64)(unsafe.Add(a, uint32(l-aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(V))) = ch
	aP = 12
	*(*int32)(unsafe.Add(a, uint32(l-aP))) = ab
	*(*int32)(unsafe.Add(a, uint32(l-20))) = d
	*(*int32)(unsafe.Add(a, uint32(l-24))) = y + aP
	*(*int32)(unsafe.Add(a, uint32(l-16))) = h
	aQ = k + aa
	*(*int32)(unsafe.Add(a, uint32(aQ))) = V
	ac = aQ
	ad = ab
	ae = x
	goto E
ae:
	o = x
	aK = e
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 8589934594
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	*(*int64)(unsafe.Add(a, uint32(o+24))) = G
	*(*int64)(unsafe.Add(a, uint32(o+16))) = G
	aL = 8
	*(*int64)(unsafe.Add(a, uint32(o+aL))) = G
	Y = aK + aL
	if n&2147483640 != Y {
		o = o + 32
		aK = Y
		goto ah
	}
	if aJ == 0 {
		goto d
	}
	aM = Y
	goto af
F:
	m.StepsLeft = b - 1
	cj = Fn6994(m, k)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		p = ac
		q = ad
		r = ae
		s = w
		t = h
		u = 3
		goto a
	}
	af = cj
	goto G
H:
	m.G0 = L + 16
	m.StepsLeft = b
	return af
J:
	cn = *(*int32)(unsafe.Add(a, _consts[50]))
	F = cn
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, F, 16870544, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		p = F
		q = ag
		r = ah
		s = ai
		t = aj
		u = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aX = 0
	cs = m.G1
	if cs == 2 {
		goto ai
	}
	aY = aX
aj:
	cz = m.G1
	if cz == 2 {
		goto ak
	}
	aZ = aX
al:
	cG = m.G1
	if cG == 0 {
		goto am
	}
	ak = aY
an:
	cI = m.G1
	a2 = 0
	if base.B2i32(cI == a2)|base.B2i32(aZ == a2) != 0 {
		goto ao
	}
ap:
	cK = m.G1
	if cK == 0 {
		goto aq
	}
ar:
	cV = m.G1
	if cV == 1 {
		p = aS
		q = aT
		r = aU
		s = aV
		t = aW
		u = 5
		goto a
	}
	goto Q
ai:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aY = cy
	goto aj
as:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	a4 = 4
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + a4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = ak
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + a4
	goto ar
ak:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aZ = cF
	goto al
am:
	cH = m.G0
	a0 = cH - 16
	m.G0 = a0
	a1 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	ak = a1
	goto an
ao:
	a3 = 1
	m.StepsLeft = b - 1
	Fn6950(m, ak, a3)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a3 {
		goto as
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, az, aA, aB, aC, aD, k, aE, aF, aG, aH, b, d, l, E, aI int32
	var aJ, aK, aL, aM, aN, aO, s, aP, aQ, n, aR, F, t, G, H, aS int32
	var I, u, aT, J, aU, K, aV, L, aW, N, v, aX, O, aY, P, aZ int32
	var Q, a0, w, f, a1, a2, a3, a4, a5, R, a6, a7, a8, a9, S, ba int32
	var bb, bc, bd, T, g, be, bf, bg, bh, U, bi, bj, bk, bl, V, bm int32
	var bn, h, W, bo, bp, X, Y, bq, br, Z, aa, bs, bt, bu, bv, bw int32
	var bx, by, ab, bz, bA, bB, bC, bD, bE, bF, ac, bG, bH, i, x, bI int32
	var ad, bJ, bK, bL, bM, bN, bO, bP, bQ, ae, bR, bS, bT, bU, bV, bW int32
	var bX, bY, y, bZ, b0, b1, b2, b3, af, b4, b5, z, o, b6, b7, b8 int32
	var b9, ca, cb, cc, ag, cd, ah, ce, ai, aj, ak, A, B, al, am, C int32
	var an, p, ao, ap, aq, cf, ar, cg, ch, j, ci, as, cj, ck, at, au int32
	var cl, cm, cn, co, cp, cq, av, cr, cs, ct, q, aw, cu, ax, e, cv int32
	var ay, cw, cx, cy, cz, cA, cB, r, cC, cD, cE int32
	_, _, _ = aT, aX, bJ
	D = 0
	az = m.G1
	if az == 2 {
		goto q
	}
	b = l1
	d = l2
	l = l3
	E = D
r:
	aI = m.G1
	if aI == 2 {
		goto s
	}
	s = D
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	n = E
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
x:
	br = m.G1
	Z = 0
	if base.B2i32(br == Z)|base.B2i32(s == Z) != 0 {
		goto y
	}
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
B:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(s == 1) != 0 {
		goto C
	}
	ax = n
D:
	e = ax
b:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b = aE
	d = aF
	l = aG
	E = aH
	goto r
j:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ay
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(r))) = b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = n
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	m.StepsLeft = c
	return 0
s:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	s = aO
	goto t
u:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	n = aQ
	goto v
w:
	switch n {
	case 0, 1:
		goto F
	case 2:
		goto B
	case 3:
		goto G
	case 4:
		goto H
	case 5, 7, 8, 9, 10, 11, 12:
		goto I
	case 6:
		goto J
	default:
	}
	goto x
I:
	if d <= 0 {
		goto K
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	m.StepsLeft = c
	return base.B2i32(uint32((bq-65)&255) < 26)
J:
	w = 0
	if d <= w {
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= f {
		T = 1
		goto k
	}
	if d == 1 {
		goto g
	}
	if 29 < uint32((f+62)&255) {
		goto g
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -64 <= a1 {
		goto g
	}
	g = 2
c:
	switch g {
	case 0:
		e = w
		goto b
	case 1:
		goto L
	case 2:
		goto M
	case 3:
		goto N
	default:
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	V = bk&15<<16 | bl&63<<10 + 65536
	if 130047 < uint32(V) {
		e = w
		goto b
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	h = bm&63 | bn&15<<6 | V
h:
	W = 3
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8))+uint32(_consts[87]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(W)%32))&31|bo<<5)+uint32(_consts[88]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|bp<<(uint(W)%32))+uint32(_consts[89]))))
	Y = 4
	m.StepsLeft = c
	return base.B2i32(uint32(int32(uint32(X&240)>>(uint(Y)%32))) <= uint32(l)) & int32(uint32(X&Y)>>2)
H:
	if d <= 0 {
		goto O
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	v = base.I32_extend8_s(N)
	if 0 <= v {
		goto P
	}
	aX = base.B2i32(d == 1)
	if d == 1 {
		goto l
	}
	if v != -126 {
		goto l
	}
	O = 1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b+O))))
	if 26 <= uint32((aY-96)&255) {
		goto d
	}
	e = O
	goto b
G:
	if d <= 0 {
		goto Q
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.I32_extend8_s(I)
	if 0 <= u {
		goto R
	}
	aT = base.B2i32(d == 1)
	if d == 1 {
		goto m
	}
	if u != -93 {
		goto m
	}
	J = 1
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b+J))))
	if 26 <= uint32((aU+63)&255) {
		goto e
	}
	e = J
	goto b
F:
	if d <= 0 {
		goto S
	}
	F = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	G = base.I32_extend8_s(t)
	if F <= G {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 0 {
		e = F
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t-128)>>3)+H))))
	m.StepsLeft = c
	return int32(uint32(aS)>>(uint(t&7)%32)) & 1
S:
	m.StepsLeft = c
	return 0
T:
	m.StepsLeft = c
	return base.B2i32(uint32((G-65)&255) < 26)
Q:
	m.StepsLeft = c
	return 0
R:
	m.StepsLeft = c
	return base.B2i32(uint32((u-65)&255) < 26)
e:
	m.StepsLeft = c
	return 0
m:
	if d == 1 {
		goto e
	}
	switch I - 166 {
	case 0:
		goto U
	case 1:
	default:
		goto e
	}
	L = 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(b+L))))
	if uint32((aW+95)&255) < 33 {
		e = L
		goto b
	}
	goto e
U:
	K = 1
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b+K))))
	if 24 <= uint32((aV+95)&255) {
		goto e
	}
	e = K
	goto b
O:
	m.StepsLeft = c
	return 0
P:
	m.StepsLeft = c
	return base.B2i32(uint32((v-65)&255) < 26)
d:
	m.StepsLeft = c
	return 0
l:
	if d == 1 {
		goto d
	}
	switch N - 131 {
	case 0:
		goto V
	case 1:
	default:
		goto d
	}
	Q = 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b+Q))))
	if uint32((a0+-64)&255) < 33 {
		e = Q
		goto b
	}
	goto d
V:
	P = 1
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b+P))))
	if 24 <= uint32((aZ+97)&255) {
		goto d
	}
	e = P
	goto b
N:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	U = 63
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = bh&U | (bi&U<<6 | bj&15<<12)
	goto h
M:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = bf&63 | bg&31<<6
	goto h
L:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	h = be
	goto h
k:
	g = T
	goto c
a:
	T = 0
	goto k
g:
	if uint32(d) < 3 {
		goto a
	}
	if f == -32 {
		goto W
	}
	if uint32((f+31)&255) <= 11 {
		goto X
	}
	if f != -19 {
		goto i
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -97 < R {
		goto n
	}
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a6 {
		goto n
	}
	g = 3
	goto c
W:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if a2&224 != 160 {
		goto a
	}
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a3 {
		goto a
	}
	g = 3
	goto c
o:
	if S&240 != 160 {
		goto a
	}
	ba = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -65 < ba {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if bb != 237 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if bc&240 != 176 {
		goto a
	}
	bd = int32(*(*int8)(unsafe.Add(a, uint32(b+5))))
	if -64 <= bd {
		goto a
	}
	g = 6
	goto c
n:
	if uint32(d) < 6 {
		goto a
	}
	S = R
	goto o
i:
	if f&-2 == -18 {
		goto Y
	}
	if uint32(d) < 6 {
		goto a
	}
	if f != -19 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	S = a9
	goto o
X:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a4 {
		goto i
	}
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a5 {
		goto i
	}
	g = 3
	goto c
Y:
	a7 = int32(*(*int8)(unsafe.Add(a, uint32(b+1))))
	if -65 < a7 {
		goto a
	}
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(b+2))))
	if -64 <= a8 {
		goto a
	}
	g = 3
	goto c
K:
	m.StepsLeft = c
	return 0
y:
	aa = 0
	bs = m.G1
	if bs == 2 {
		goto Z
	}
	ab = aa
aa:
	bz = m.G1
	if bz == 2 {
		goto ab
	}
	ac = aa
ac:
	bG = m.G1
	if bG == 0 {
		goto ad
	}
	x = ab
ae:
	bI = m.G1
	ad = 0
	if base.B2i32(bI == ad)|base.B2i32(ac == ad) != 0 {
		goto af
	}
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
ai:
	bW = m.G1
	if bW == 1 {
		ay = 0
		goto j
	}
	goto z
Z:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ab = by
	goto aa
aj:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	ae = 4
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + ae
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = x
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ae
	goto ai
ab:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	ac = bF
	goto ac
ad:
	bH = m.G0
	i = bH - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 1038
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16821183
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16886485
	*(*int32)(unsafe.Add(a, uint32(i))) = 16946753
	x = i
	goto ae
af:
	m.StepsLeft = c - 1
	bJ = Fn8169(m, 18622928, 16974679, x)
	a = m.M
	c = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto aj
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	y = 0
	bZ = m.G1
	if bZ == 2 {
		goto ak
	}
	z = l
	o = y
al:
	b6 = m.G1
	if b6 == 2 {
		goto am
	}
	ag = y
an:
	cd = m.G1
	if cd != 0 {
		goto ao
	}
	ah = base.B2i32(d == 0)
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
ar:
	cf = m.G1
	ar = 0
	if base.B2i32(cf == ar)|base.B2i32(ag == ar) != 0 {
		goto as
	}
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	j = o
p:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aw = 1
	cu = m.G1
	if cu == aw {
		ay = aw
		goto j
	}
	ax = q
	goto D
ak:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	z = b4
	o = b5
	goto al
aw:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(av))) = z
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = o
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	q = 0
	goto f
am:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ag = cc
	goto an
ao:
	ah = y
	goto ap
aq:
	if ah == 0 {
		goto ax
	}
ay:
	q = 0
	goto f
ax:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if 0 <= ai {
		goto az
	}
	if d < 0 {
		goto ar
	}
	aj = 4
	if uint32(aj) <= uint32(d) {
		goto aA
	}
	ak = d
aB:
	A = b
	B = 0
	al = o
	am = ak
aC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[90]))))
	if B != 0 {
		goto aD
	}
	p = C & int32(base.Ui32(int32(255))>>(uint(an)%32))
aE:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+B<<4)+uint32(_consts[91]))))
	if ao == 0 {
		goto aF
	}
	ap = 1
	aq = am - ap
	if aq != 0 {
		A = A + ap
		B = ao
		al = p
		am = aq
		goto aC
	}
	j = 0
	goto p
az:
	q = base.B2i32(uint32((ai-65)&255) < 26)
	goto f
aA:
	ak = aj
	goto aB
aF:
	if uint32(p) <= 130047 {
		j = p
		goto p
	}
	goto ay
aD:
	p = C&63 | al<<6
	goto aE
as:
	m.StepsLeft = c - 1
	Fn8100(m, 16922293, 16886485, 335, 16787169)
	a = m.M
	c = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto aw
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	as = 3
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>8))+uint32(_consts[87]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(as)%32))&31|cj<<5)+uint32(_consts[88]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j&7|ck<<(uint(as)%32))+uint32(_consts[89]))))
	au = 4
	q = base.B2i32(uint32(int32(uint32(at&240)>>(uint(au)%32))) <= uint32(z)) & int32(uint32(at&au)>>2)
	goto f
E:
	m.StepsLeft = c
	return e
}
func Fn7777(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, c, j, ap, aq, J, K, L, N, t, O, u, bk, bl, bm int32
	var bn, bo, bp, bq, v, br, bs, ar, bt, w, g, bu, as, bv, at, au int32
	var x, av, bw, aw, bx, by, k, l, y, z, q, r, s, bz, bA, ax int32
	var bB, A, B, C, bC, ay, bD, bE, bF, bG, bH, D, bI, bJ, bK, bL int32
	var E, P, Q, R, bM, bN, bO, bP, bQ, bR, bS, bT, az, aA, bU, bV int32
	var aB, bW, bX, bY, bZ, b0, b1, b2, F, b3, b4, b5, aC, b6, S, b7 int32
	var aD, aE, T, G, U, V, W, b8, b9, ca, cb, cc, cd, ce, n, cf int32
	var cg, ch, ci, cj, ck, X, aF, H, Y, Z, aa, cl, cm, cn, co, cp int32
	var cq, cr, aG, cs, aH, h, aI, ct, cu, ab, aJ, aK, I, cv, aL, cw int32
	var cx, aM, i, cy, cz, cA, cB, cC, cD, cE, cF, o, cG, cH, cI, aN int32
	var aO, cJ, ac, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cL, aZ int32
	var cM, cN, cO, cP, cQ, cR, cS, a0, cT, cU, cV, cW, cX, cY, cZ, a1 int32
	var c0, c1, p, ad, c2, a2, c3, c4, c5, c6, c7, c8, c9, da, a3, db int32
	var dc, dd, de, df, dg, dh, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	var dr, ds int64
	_ = c3
	b = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	c = l0
	j = l1
	ap = b
	aq = b
	J = b
	K = b
	L = b
	N = b
	t = b
	O = b
	u = b
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	v = b
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	w = ap
	g = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	k = j
	l = w
	y = J
	z = K
	q = L
	r = N
	s = O
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(v == ay) != 0 {
		goto o
	}
	S = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	aE = c
r:
	T = aE
	G = S
	U = A
	V = B
	W = C
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ac = T
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aP = ac
	aQ = k
	aR = l
	aS = G
	aT = U
	aU = q
	aV = r
	aW = V
	aX = s
	aY = W
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a9
	j = bj
	ap = ba
	aq = bb
	J = bc
	K = bd
	L = be
	N = bf
	t = bi
	O = bg
	u = bh
	goto f
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ao
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 44
	m.StepsLeft = f
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto h
i:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bt != 41)
	g = ar
	goto j
k:
	if w != 0 {
		aP = c
		aQ = j
		aR = w
		aS = J
		aT = K
		aU = L
		aV = N
		aW = t
		aX = O
		aY = u
		goto y
	}
	as = c + 28
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bv + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = au - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bw
	aw = c + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x
	l = au
	y = av
	z = base.B2i32(bx != x)
	q = at
	r = by
	s = aw
	goto l
m:
	if z != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bA == l {
		ax = c + 40
		bB = *(*int32)(unsafe.Add(a, uint32(ax)))
		T = ax
		G = bB
		U = z
		V = t
		W = u
		goto s
	}
C:
	A = c + 40
	B = c + 364
	C = c + 4
	goto n
o:
	bD = m.G1
	if bD == 2 {
		goto D
	}
	E = C
	P = B
	Q = k
	R = y
E:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto F
	}
	az = 0
G:
	if base.B2i32(bM == 0)|base.B2i32(az == 0) != 0 {
		goto H
	}
	aB = E
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b6 = m.G1
	if b6 == 1 {
		ae = c
		af = k
		ag = l
		ah = y
		ai = A
		aj = q
		ak = r
		al = B
		am = s
		an = C
		ao = 0
		goto a
	}
	S = aC
	goto p
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bI
	P = bJ
	Q = bK
	R = bL
	goto E
K:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aC = 0
	goto b
F:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = bT
	goto G
H:
	aA = 0
	m.StepsLeft = f - 1
	bU = Fn7572(m, E, P, Q, R, aA)
	a = m.M
	f = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto K
	}
	aB = bU
	goto I
J:
	aC = aB
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	aD = c + 36
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aE = aD
	goto r
t:
	dr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = dr
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto L
	}
	X = G
	aF = b
	H = r
	Y = q
	Z = g
	aa = b
M:
	cl = m.G1
	if cl == 2 {
		goto N
	}
	aG = b
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	h = aF
	aI = b
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
S:
	cv = m.G1
	aL = 0
	if base.B2i32(cv == aL)|base.B2i32(aG == aL) != 0 {
		goto T
	}
	aM = h
U:
	i = aM
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cJ = m.G1
	if cJ == aO {
		ae = T
		af = k
		ag = l
		ah = G
		ai = U
		aj = q
		ak = r
		al = V
		am = s
		an = W
		ao = aO
		goto a
	}
	ac = aN
	goto w
L:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	X = ck
	aF = ci
	H = cf
	Y = cj
	Z = ch
	aa = cg
	goto M
X:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aN = 0
	goto c
N:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = cr
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aH
	aI = base.B2i32(aH == 0)
	goto Q
R:
	if aI != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cu - ab
	aK = h + ab
	I = (-12 - aK) & 3
	if uint32(aJ) < uint32(I) {
		goto d
	}
	if !(uint32(aJ-I) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = I + ab + 20
		i = I + (aK + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = f - 1
	cw = Fn7533(m, H, 20, 4)
	a = m.M
	f = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto X
	}
	aM = cw
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	cz = 30
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cz)
	ds = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ds
	aN = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = f
	return ac
z:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto Y
	}
	a0 = aZ
Z:
	cT = m.G1
	if cT == 2 {
		goto aa
	}
	a1 = aZ
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ad = a0
ad:
	c2 = m.G1
	a2 = 0
	if base.B2i32(c2 == a2)|base.B2i32(a1 == a2) != 0 {
		goto ae
	}
af:
	c5 = m.G1
	if c5 == 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 1 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = 2
		goto a
	}
	goto A
Y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a0 = cS
	goto Z
ai:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a3
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a3
	goto ah
aa:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto ab
ac:
	c1 = m.G0
	p = c1 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 3717
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16854687
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(p))) = 16904596
	ad = p
	goto ad
ae:
	m.StepsLeft = f - 1
	c3 = Fn8169(m, 18622928, 16974679, ad)
	a = m.M
	f = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7781(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, c, j, ap, aq, J, K, L, N, t, O, u, bk, bl, bm int32
	var bn, bo, bp, bq, v, br, bs, ar, bt, w, g, bu, as, bv, at, au int32
	var x, av, bw, aw, bx, by, k, l, y, z, q, r, s, bz, bA, ax int32
	var bB, A, B, C, bC, ay, bD, bE, bF, bG, bH, D, bI, bJ, bK, bL int32
	var E, P, Q, R, bM, bN, bO, bP, bQ, bR, bS, bT, az, aA, bU, bV int32
	var aB, bW, bX, bY, bZ, b0, b1, b2, F, b3, b4, b5, aC, b6, S, b7 int32
	var aD, aE, T, G, U, V, W, b8, b9, ca, cb, cc, cd, ce, n, cf int32
	var cg, ch, ci, cj, ck, X, aF, H, Y, Z, aa, cl, cm, cn, co, cp int32
	var cq, cr, aG, cs, aH, h, aI, ct, cu, ab, aJ, aK, I, cv, aL, cw int32
	var cx, aM, i, cy, cz, cA, cB, cC, cD, cE, cF, o, cG, cH, cI, aN int32
	var aO, cJ, ac, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cL, aZ int32
	var cM, cN, cO, cP, cQ, cR, cS, a0, cT, cU, cV, cW, cX, cY, cZ, a1 int32
	var c0, c1, p, ad, c2, a2, c3, c4, c5, c6, c7, c8, c9, da, a3, db int32
	var dc, dd, de, df, dg, dh, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	var dr, ds int64
	_ = c3
	b = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	c = l0
	j = l1
	ap = b
	aq = b
	J = b
	K = b
	L = b
	N = b
	t = b
	O = b
	u = b
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	v = b
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	w = ap
	g = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	k = j
	l = w
	y = J
	z = K
	q = L
	r = N
	s = O
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(v == ay) != 0 {
		goto o
	}
	S = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	aE = c
r:
	T = aE
	G = S
	U = A
	V = B
	W = C
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ac = T
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aP = ac
	aQ = k
	aR = l
	aS = G
	aT = U
	aU = q
	aV = r
	aW = V
	aX = s
	aY = W
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a9
	j = bj
	ap = ba
	aq = bb
	J = bc
	K = bd
	L = be
	N = bf
	t = bi
	O = bg
	u = bh
	goto f
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ao
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 44
	m.StepsLeft = f
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto h
i:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bt != 26)
	g = ar
	goto j
k:
	if w != 0 {
		aP = c
		aQ = j
		aR = w
		aS = J
		aT = K
		aU = L
		aV = N
		aW = t
		aX = O
		aY = u
		goto y
	}
	as = c + 28
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bv + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = au - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bw
	aw = c + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x
	l = au
	y = av
	z = base.B2i32(bx != x)
	q = at
	r = by
	s = aw
	goto l
m:
	if z != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bA == l {
		ax = c + 40
		bB = *(*int32)(unsafe.Add(a, uint32(ax)))
		T = ax
		G = bB
		U = z
		V = t
		W = u
		goto s
	}
C:
	A = c + 40
	B = c + 364
	C = c + 4
	goto n
o:
	bD = m.G1
	if bD == 2 {
		goto D
	}
	E = C
	P = B
	Q = k
	R = y
E:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto F
	}
	az = 0
G:
	if base.B2i32(bM == 0)|base.B2i32(az == 0) != 0 {
		goto H
	}
	aB = E
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b6 = m.G1
	if b6 == 1 {
		ae = c
		af = k
		ag = l
		ah = y
		ai = A
		aj = q
		ak = r
		al = B
		am = s
		an = C
		ao = 0
		goto a
	}
	S = aC
	goto p
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bI
	P = bJ
	Q = bK
	R = bL
	goto E
K:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aC = 0
	goto b
F:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = bT
	goto G
H:
	aA = 0
	m.StepsLeft = f - 1
	bU = Fn7572(m, E, P, Q, R, aA)
	a = m.M
	f = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto K
	}
	aB = bU
	goto I
J:
	aC = aB
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	aD = c + 36
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aE = aD
	goto r
t:
	dr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = dr
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto L
	}
	X = G
	aF = b
	H = r
	Y = q
	Z = g
	aa = b
M:
	cl = m.G1
	if cl == 2 {
		goto N
	}
	aG = b
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	h = aF
	aI = b
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
S:
	cv = m.G1
	aL = 0
	if base.B2i32(cv == aL)|base.B2i32(aG == aL) != 0 {
		goto T
	}
	aM = h
U:
	i = aM
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cJ = m.G1
	if cJ == aO {
		ae = T
		af = k
		ag = l
		ah = G
		ai = U
		aj = q
		ak = r
		al = V
		am = s
		an = W
		ao = aO
		goto a
	}
	ac = aN
	goto w
L:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	X = ck
	aF = ci
	H = cf
	Y = cj
	Z = ch
	aa = cg
	goto M
X:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aN = 0
	goto c
N:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = cr
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aH
	aI = base.B2i32(aH == 0)
	goto Q
R:
	if aI != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cu - ab
	aK = h + ab
	I = (-12 - aK) & 3
	if uint32(aJ) < uint32(I) {
		goto d
	}
	if !(uint32(aJ-I) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = I + ab + 20
		i = I + (aK + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = f - 1
	cw = Fn7533(m, H, 20, 4)
	a = m.M
	f = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto X
	}
	aM = cw
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	cz = 10
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cz)
	ds = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ds
	aN = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = f
	return ac
z:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto Y
	}
	a0 = aZ
Z:
	cT = m.G1
	if cT == 2 {
		goto aa
	}
	a1 = aZ
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ad = a0
ad:
	c2 = m.G1
	a2 = 0
	if base.B2i32(c2 == a2)|base.B2i32(a1 == a2) != 0 {
		goto ae
	}
af:
	c5 = m.G1
	if c5 == 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 1 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = 2
		goto a
	}
	goto A
Y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a0 = cS
	goto Z
ai:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a3
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a3
	goto ah
aa:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto ab
ac:
	c1 = m.G0
	p = c1 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 2769
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16854760
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(p))) = 16908994
	ad = p
	goto ad
ae:
	m.StepsLeft = f - 1
	c3 = Fn8169(m, 18622928, 16974679, ad)
	a = m.M
	f = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7782(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var b, a4, a5, a6, a7, a8, d, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, c, j, ap, aq, J, K, L, N, t, O, u, bk, bl, bm int32
	var bn, bo, bp, bq, v, br, bs, ar, bt, w, g, bu, as, bv, at, au int32
	var x, av, bw, aw, bx, by, k, l, y, z, q, r, s, bz, bA, ax int32
	var bB, A, B, C, bC, ay, bD, bE, bF, bG, bH, D, bI, bJ, bK, bL int32
	var E, P, Q, R, bM, bN, bO, bP, bQ, bR, bS, bT, az, aA, bU, bV int32
	var aB, bW, bX, bY, bZ, b0, b1, b2, F, b3, b4, b5, aC, b6, S, b7 int32
	var aD, aE, T, G, U, V, W, b8, b9, ca, cb, cc, cd, ce, n, cf int32
	var cg, ch, ci, cj, ck, X, aF, H, Y, Z, aa, cl, cm, cn, co, cp int32
	var cq, cr, aG, cs, aH, h, aI, ct, cu, ab, aJ, aK, I, cv, aL, cw int32
	var cx, aM, i, cy, cz, cA, cB, cC, cD, cE, cF, o, cG, cH, cI, aN int32
	var aO, cJ, ac, cK, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, cL, aZ int32
	var cM, cN, cO, cP, cQ, cR, cS, a0, cT, cU, cV, cW, cX, cY, cZ, a1 int32
	var c0, c1, p, ad, c2, a2, c3, c4, c5, c6, c7, c8, c9, da, a3, db int32
	var dc, dd, de, df, dg, dh, ae, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, di, dj, dk, dl, dm, dn, e, do, dp, dq int32
	var dr, ds int64
	_ = c3
	b = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	c = l0
	j = l1
	ap = b
	aq = b
	J = b
	K = b
	L = b
	N = b
	t = b
	O = b
	u = b
f:
	bk = m.G1
	if bk == 2 {
		goto g
	}
	v = b
h:
	br = m.G1
	if br == 0 {
		goto i
	}
	w = ap
	g = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	k = j
	l = w
	y = J
	z = K
	q = L
	r = N
	s = O
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	A = z
	B = t
	C = u
n:
	bC = m.G1
	ay = 0
	if base.B2i32(bC == ay)|base.B2i32(v == ay) != 0 {
		goto o
	}
	S = y
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	aE = c
r:
	T = aE
	G = S
	U = A
	V = B
	W = C
s:
	b8 = m.G1
	if b8 == 0 {
		goto t
	}
u:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(v == 1) != 0 {
		goto v
	}
	ac = T
w:
	cK = m.G1
	if cK == 0 {
		goto x
	}
	aP = ac
	aQ = k
	aR = l
	aS = G
	aT = U
	aU = q
	aV = r
	aW = V
	aX = s
	aY = W
y:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
A:
	dh = m.G1
	if dh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 44
	a8 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	be = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a9
	j = bj
	ap = ba
	aq = bb
	J = bc
	K = bd
	L = be
	N = bf
	t = bi
	O = bg
	u = bh
	goto f
a:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = ao
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = al
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 44
	m.StepsLeft = f
	return 0
g:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	v = bq
	goto h
i:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(bt != 71)
	g = ar
	goto j
k:
	if w != 0 {
		aP = c
		aQ = j
		aR = w
		aS = J
		aT = K
		aU = L
		aV = N
		aW = t
		aX = O
		aY = u
		goto y
	}
	as = c + 28
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	at = bv + 1
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j+8)))
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	av = au - x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = av
	bw = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x - bw
	aw = c + 32
	bx = *(*int32)(unsafe.Add(a, uint32(aw)))
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	k = x
	l = au
	y = av
	z = base.B2i32(bx != x)
	q = at
	r = by
	s = aw
	goto l
m:
	if z != 0 {
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if bA == l {
		ax = c + 40
		bB = *(*int32)(unsafe.Add(a, uint32(ax)))
		T = ax
		G = bB
		U = z
		V = t
		W = u
		goto s
	}
C:
	A = c + 40
	B = c + 364
	C = c + 4
	goto n
o:
	bD = m.G1
	if bD == 2 {
		goto D
	}
	E = C
	P = B
	Q = k
	R = y
E:
	bM = m.G1
	bN = m.G1
	if bN == 2 {
		goto F
	}
	az = 0
G:
	if base.B2i32(bM == 0)|base.B2i32(az == 0) != 0 {
		goto H
	}
	aB = E
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b6 = m.G1
	if b6 == 1 {
		ae = c
		af = k
		ag = l
		ah = y
		ai = A
		aj = q
		ak = r
		al = B
		am = s
		an = C
		ao = 0
		goto a
	}
	S = aC
	goto p
D:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 16
	bH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	E = bI
	P = bJ
	Q = bK
	R = bL
	goto E
K:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aA
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = R
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aC = 0
	goto b
F:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	az = bT
	goto G
H:
	aA = 0
	m.StepsLeft = f - 1
	bU = Fn7572(m, E, P, Q, R, aA)
	a = m.M
	f = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto K
	}
	aB = bU
	goto I
J:
	aC = aB
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = S
	aD = c + 36
	*(*int32)(unsafe.Add(a, uint32(aD))) = l
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	aE = aD
	goto r
t:
	dr = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = dr
	goto u
v:
	ca = m.G1
	if ca == 2 {
		goto L
	}
	X = G
	aF = b
	H = r
	Y = q
	Z = g
	aa = b
M:
	cl = m.G1
	if cl == 2 {
		goto N
	}
	aG = b
O:
	cs = m.G1
	if cs == 0 {
		goto P
	}
	h = aF
	aI = b
Q:
	ct = m.G1
	if ct == 0 {
		goto R
	}
S:
	cv = m.G1
	aL = 0
	if base.B2i32(cv == aL)|base.B2i32(aG == aL) != 0 {
		goto T
	}
	aM = h
U:
	i = aM
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aO = 1
	cJ = m.G1
	if cJ == aO {
		ae = T
		af = k
		ag = l
		ah = G
		ai = U
		aj = q
		ak = r
		al = V
		am = s
		an = W
		ao = aO
		goto a
	}
	ac = aN
	goto w
L:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 24
	ce = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+16))
	X = ck
	aF = ci
	H = cf
	Y = cj
	Z = ch
	aa = cg
	goto M
X:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 24
	aN = 0
	goto c
N:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = cr
	goto O
P:
	aH = *(*int32)(unsafe.Add(a, uint32(H)))
	h = aH
	aI = base.B2i32(aH == 0)
	goto Q
R:
	if aI != 0 {
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aJ = cu - ab
	aK = h + ab
	I = (-12 - aK) & 3
	if uint32(aJ) < uint32(I) {
		goto d
	}
	if !(uint32(aJ-I) < 20) {
		*(*int32)(unsafe.Add(a, uint32(h+8))) = I + ab + 20
		i = I + (aK + 12)
		goto V
	}
d:
	goto S
T:
	m.StepsLeft = f - 1
	cw = Fn7533(m, H, 20, 4)
	a = m.M
	f = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto X
	}
	aM = cw
	goto U
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(aa)
	cz = 80
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cz)
	ds = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ds
	aN = i
	goto c
x:
	m.G0 = g + 16
	m.StepsLeft = f
	return ac
z:
	aZ = 0
	cM = m.G1
	if cM == 2 {
		goto Y
	}
	a0 = aZ
Z:
	cT = m.G1
	if cT == 2 {
		goto aa
	}
	a1 = aZ
ab:
	c0 = m.G1
	if c0 == 0 {
		goto ac
	}
	ad = a0
ad:
	c2 = m.G1
	a2 = 0
	if base.B2i32(c2 == a2)|base.B2i32(a1 == a2) != 0 {
		goto ae
	}
af:
	c5 = m.G1
	if c5 == 0 {
		goto ag
	}
ah:
	dg = m.G1
	if dg == 1 {
		ae = aP
		af = aQ
		ag = aR
		ah = aS
		ai = aT
		aj = aU
		ak = aV
		al = aW
		am = aX
		an = aY
		ao = 2
		goto a
	}
	goto A
Y:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a0 = cS
	goto Z
ai:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = 0
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + a3
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = ad
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + a3
	goto ah
aa:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	a1 = cZ
	goto ab
ac:
	c1 = m.G0
	p = c1 - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 4964
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16854722
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(p))) = 16904651
	ad = p
	goto ad
ae:
	m.StepsLeft = f - 1
	c3 = Fn8169(m, 18622928, 16974679, ad)
	a = m.M
	f = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		goto ai
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var e, o, l, p, W, X, C, q, r, aJ, aK, aL, aM, aN, aO, aP int32
	var s, aQ, Y, Z, b, D, aR, aa, ab, aS, aT, n, aU, t, aV, aW int32
	var aX, u, v, w, x, aY, ac, aZ, ad, ae, af, ag, a0, E, a1, ah int32
	var y, a2, ai, a3, aj, a4, a5, a6, z, F, G, ak, a7, a8, a9, ba int32
	var bb, bc, i, bd, be, bf, bg, bh, bi, bj, bk, H, al, I, A, J int32
	var K, L, N, bl, bm, bn, bo, bp, bq, br, am, bs, an, k, ao, bt int32
	var bu, O, ap, aq, B, bv, ar, bw, bx, as, g, by, bz, bA, bB, bC int32
	var bD, bE, bF, j, bG, bH, bI, at, bJ, au, bK, P, Q, R, S, T int32
	var U, V, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT int32
	var bU, bV, bW, bX int64
	d = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	e = l0
	o = l1
	l = l2
	p = l3
	W = d
	X = d
	C = d
	q = d
	r = d
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	s = d
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	b = W
	D = X
i:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(s == aa) != 0 {
		goto j
	}
	n = D
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ad = u
	ae = v
	af = w
	ag = x
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	z = e
	F = l
	G = ad
	ak = ae
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	au = z
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aA
	o = aI
	l = aB
	p = aC
	W = aD
	X = aE
	C = aF
	q = aG
	r = aH
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = U
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
	m.StepsLeft = c
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto g
h:
	Y = m.G0
	Z = Y - 32
	m.G0 = Z
	b = Z
	D = Y
	goto i
j:
	ab = 1
	m.StepsLeft = c - 1
	aS = Fn7813(m, e, o, ab)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == ab {
		P = e
		Q = l
		R = D
		S = C
		T = q
		U = r
		V = 0
		goto a
	}
	n = aS
	goto k
l:
	t = C
	goto m
n:
	if t != 0 {
		ad = n
		ae = t
		af = q
		ag = r
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aX
	v = e + 4
	w = e + 276
	x = aW
	goto o
p:
	m.StepsLeft = c - 1
	Fn7578(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aZ = m.G1
	if aZ == ac {
		P = e
		Q = l
		R = u
		S = v
		T = w
		U = x
		V = ac
		goto a
	}
	goto q
s:
	E = e + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	y = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 - ai
	a3 = *(*int32)(unsafe.Add(a, uint32(e+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai - a3
	aj = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	a4 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4 + (a5 - aj)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	z = a6
	F = b + y
	G = ah
	ak = E
	goto t
u:
	a8 = m.G1
	if a8 == 2 {
		goto x
	}
	H = b
	al = d
	I = p
	A = z
	J = G
	K = F
	L = o
	N = d
y:
	bl = m.G1
	if bl == 2 {
		goto z
	}
	am = d
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	k = al
	ao = d
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
E:
	bv = m.G1
	ar = 0
	if base.B2i32(bv == ar)|base.B2i32(am == ar) != 0 {
		goto F
	}
	as = k
G:
	g = as
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bJ = m.G1
	if bJ == 1 {
		P = z
		Q = F
		R = G
		S = ak
		T = af
		U = ag
		V = 2
		goto a
	}
	au = at
	goto v
x:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	H = bk
	al = bi
	I = bh
	A = bd
	J = bj
	K = bf
	L = bg
	N = be
	goto y
J:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 32
	at = 0
	goto b
z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = br
	goto A
B:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	k = an
	ao = base.B2i32(an == 0)
	goto C
D:
	if ao != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+4)))
	O = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ap = bu - O
	aq = k + O
	B = (-12 - aq) & 3
	if uint32(ap) < uint32(B) {
		goto c
	}
	if !(uint32(ap-B) < 32) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = B + O + 32
		g = B + (aq + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bw = Fn7533(m, A, 32, 4)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto J
	}
	as = bw
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(N)
	bz = 4
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bz)
	bW = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	at = g
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return au
}
func Fn7820(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var e, o, l, p, W, X, C, q, r, aJ, aK, aL, aM, aN, aO, aP int32
	var s, aQ, Y, Z, b, D, aR, aa, ab, aS, aT, n, aU, t, aV, aW int32
	var aX, u, v, w, x, aY, ac, aZ, ad, ae, af, ag, a0, E, a1, ah int32
	var y, a2, ai, a3, aj, a4, a5, a6, z, F, G, ak, a7, a8, a9, ba int32
	var bb, bc, i, bd, be, bf, bg, bh, bi, bj, bk, H, al, I, A, J int32
	var K, L, N, bl, bm, bn, bo, bp, bq, br, am, bs, an, k, ao, bt int32
	var bu, O, ap, aq, B, bv, ar, bw, bx, as, g, by, bz, bA, bB, bC int32
	var bD, bE, bF, j, bG, bH, bI, at, bJ, au, bK, P, Q, R, S, T int32
	var U, V, bL, bM, bN, bO, bP, bQ, h, bR, bS, bT int32
	var bU, bV, bW, bX int64
	d = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	e = l0
	o = l1
	l = l2
	p = l3
	W = d
	X = d
	C = d
	q = d
	r = d
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	s = d
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	b = W
	D = X
i:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(s == aa) != 0 {
		goto j
	}
	n = D
k:
	aU = m.G1
	if aU != 0 {
		goto l
	}
	t = base.B2i32(n == 0)
m:
	aV = m.G1
	if aV == 0 {
		goto n
	}
	u = n
	v = t
	w = q
	x = r
o:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
q:
	ad = u
	ae = v
	af = w
	ag = x
r:
	a0 = m.G1
	if a0 == 0 {
		goto s
	}
	z = e
	F = l
	G = ad
	ak = ae
t:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(s == 2) != 0 {
		goto u
	}
	au = z
v:
	bK = m.G1
	if bK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 36
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aA
	o = aI
	l = aB
	p = aC
	W = aD
	X = aE
	C = aF
	q = aG
	r = aH
	goto e
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = V
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = U
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 36
	m.StepsLeft = c
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	s = aP
	goto g
h:
	Y = m.G0
	Z = Y - 32
	m.G0 = Z
	b = Z
	D = Y
	goto i
j:
	ab = 1
	m.StepsLeft = c - 1
	aS = Fn7813(m, e, o, ab)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == ab {
		P = e
		Q = l
		R = D
		S = C
		T = q
		U = r
		V = 0
		goto a
	}
	n = aS
	goto k
l:
	t = C
	goto m
n:
	if t != 0 {
		ad = n
		ae = t
		af = q
		ag = r
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aX = *(*int32)(unsafe.Add(a, uint32(n+12)))
	u = aX
	v = e + 4
	w = e + 276
	x = aW
	goto o
p:
	m.StepsLeft = c - 1
	Fn7578(m, v, w, x, u, 295)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aZ = m.G1
	if aZ == ac {
		P = e
		Q = l
		R = u
		S = v
		T = w
		U = x
		V = ac
		goto a
	}
	goto q
s:
	E = e + 28
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	ah = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
	y = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(l+y)))
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a2 - ai
	a3 = *(*int32)(unsafe.Add(a, uint32(e+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai - a3
	aj = *(*int32)(unsafe.Add(a, uint32(o+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aj
	a4 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	a5 = *(*int32)(unsafe.Add(a, uint32(p+y)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a4 + (a5 - aj)
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	bU = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	z = a6
	F = b + y
	G = ah
	ak = E
	goto t
u:
	a8 = m.G1
	if a8 == 2 {
		goto x
	}
	H = b
	al = d
	I = p
	A = z
	J = G
	K = F
	L = o
	N = d
y:
	bl = m.G1
	if bl == 2 {
		goto z
	}
	am = d
A:
	bs = m.G1
	if bs == 0 {
		goto B
	}
	k = al
	ao = d
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
E:
	bv = m.G1
	ar = 0
	if base.B2i32(bv == ar)|base.B2i32(am == ar) != 0 {
		goto F
	}
	as = k
G:
	g = as
H:
	by = m.G1
	if by == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bJ = m.G1
	if bJ == 1 {
		P = z
		Q = F
		R = G
		S = ak
		T = af
		U = ag
		V = 2
		goto a
	}
	au = at
	goto v
x:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 32
	bc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+24))
	H = bk
	al = bi
	I = bh
	A = bd
	J = bj
	K = bf
	L = bg
	N = be
	goto y
J:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = k
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 32
	at = 0
	goto b
z:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = br
	goto A
B:
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	k = an
	ao = base.B2i32(an == 0)
	goto C
D:
	if ao != 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+4)))
	O = *(*int32)(unsafe.Add(a, uint32(k+8)))
	ap = bu - O
	aq = k + O
	B = (-12 - aq) & 3
	if uint32(ap) < uint32(B) {
		goto c
	}
	if !(uint32(ap-B) < 32) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = B + O + 32
		g = B + (aq + 12)
		goto H
	}
c:
	goto E
F:
	m.StepsLeft = c - 1
	bw = Fn7533(m, A, 32, 4)
	a = m.M
	c = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto J
	}
	as = bw
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(N)
	bz = 115
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bz)
	bW = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = bX
	at = g
	goto b
w:
	m.G0 = b + 32
	m.StepsLeft = c
	return au
}
func Fn7823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, g, q, A, P, Q, ai, aj, r, o, p, a5, a6, a7, a8, a9 int32
	var ba, bb, B, bc, bd, ak, C, d, be, al, am, bf, bg, bh, bi, bj int32
	var an, bk, bl, D, s, bm, bn, bo, bp, bq, br, bs, ao, bt, bu, ap int32
	var bv, bw, aq, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, ar, bH, bI int32
	var bJ, as, bK, t, bL, bM, j, bN, h, bO, E, at, au, av, F, u int32
	var aw, R, ax, bP, ay, S, az, G, H, I, J, K, bQ, aA, bR, v int32
	var w, x, y, z, bS, T, bT, aB, bU, L, U, aC, bV, bW, bX, bY int32
	var bZ, b0, k, b1, b2, b3, b4, b5, b6, b7, N, aD, V, W, X, Y int32
	var Z, b8, b9, ca, cb, cc, cd, ce, aE, cf, aF, l, aG, cg, ch, aa int32
	var aH, aI, O, ci, aJ, cj, ck, aK, i, cl, cm, cn, co, cp, cq, cr int32
	var cs, n, ct, cu, cv, aL, cw, aM, cx, ab, ac, ad, ae, af, ag, ah int32
	var cy, cz, cA, cB, cC, cD, f, cE, cF, cG int32
	var cH, aN, aO, cI, aP, cJ int64
	c = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	g = l0
	q = l1
	A = l2
	P = l3
	Q = c
	ai = c
	aj = c
	r = c
	o = c
	p = c
g:
	a5 = m.G1
	if a5 == 2 {
		goto h
	}
	B = c
i:
	bc = m.G1
	if bc == 0 {
		goto j
	}
	C = ai
	d = aj
k:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(B == al) != 0 {
		goto l
	}
	t = Q
m:
	bL = m.G1
	if bL == 0 {
		goto n
	}
	j = C
o:
	bN = m.G1
	if bN == 0 {
		goto p
	}
	G = t
	H = j
	I = r
	J = o
	K = p
q:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(B == 1) != 0 {
		goto r
	}
s:
	v = G
	w = H
	x = I
	y = J
	z = K
a:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	L = g
	U = v
	aC = w
u:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(B == 2) != 0 {
		goto v
	}
	aM = L
w:
	cx = m.G1
	if cx == 0 {
		goto x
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
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = aV
	q = a4
	A = aW
	P = aX
	Q = aY
	ai = aZ
	aj = a0
	r = a1
	o = a2
	p = a3
	goto g
b:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = ah
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ag
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 40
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
	B = bb
	goto i
j:
	bd = m.G0
	ak = bd - 32
	m.G0 = ak
	C = g + 364
	d = ak
	goto k
l:
	am = 0
	bf = m.G1
	if bf == 2 {
		goto y
	}
	D = C
	s = A
z:
	bm = m.G1
	if bm == 2 {
		goto A
	}
	ao = am
B:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto C
	}
	ap = base.B2i32(s == 0)
D:
	if bt|ap == 0 {
		goto E
	}
F:
	bw = m.G1
	aq = 0
	if base.B2i32(bw == aq)|base.B2i32(ao == aq) != 0 {
		goto G
	}
H:
	by = m.G1
	if by == 0 {
		goto I
	}
J:
	bz = m.G1
	if bz == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		ab = g
		ac = Q
		ad = C
		ae = r
		af = o
		ag = p
		ah = 0
		goto b
	}
	t = as
	goto m
y:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 8
	bj = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(an)))
	bl = *(*int32)(unsafe.Add(a, uint32(an)+4))
	D = bk
	s = bl
	goto z
L:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = D
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = s
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 8
	as = 0
	goto c
A:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ao = bs
	goto B
C:
	ap = am
	goto D
E:
	bv = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if uint32(s) <= uint32(bv) {
		goto J
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn8100(m, 16848877, 16886418, 310, 16791026)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto L
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bA = *(*int32)(unsafe.Add(a, uint32(D+4)))
	as = bA + s<<3 - 8
	goto c
n:
	bM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	j = base.B2i32(bM != 2)
	goto o
p:
	if j != 0 {
		v = t
		w = j
		x = r
		y = o
		z = p
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bO != 95 {
		v = h
		w = j
		x = r
		y = o
		z = p
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if E == 48 {
		v = h
		w = j
		x = E
		y = o
		z = p
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(uint32((E-48)&255) < 10) == 0 {
		v = h
		w = j
		x = E
		y = at
		z = au
		goto a
	}
	av = 0
	F = h
	u = 2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) < 8 {
		goto N
	}
	aw = 8
	cH = *(*int64)(unsafe.Add(a, uint32(F)))
	aN = cH ^ base.I64_extend_i32_u(av)*72340172838076673
	aO = -9187201950435737472
	if (72340172838076672-aN|aN)&aO == aO {
		F = F + aw
		u = u - aw
		goto M
	}
O:
	R = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = R + F
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if bP == av {
		S = ax
		goto Q
	}
	ay = R + 1
	if u != ay {
		R = ay
		goto P
	}
R:
	S = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = h
	if S != 0 {
		goto S
	}
	az = 2
T:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az
	cI = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cI
	G = g + 276
	H = d + 8
	I = g + 4
	J = at
	K = au
	goto q
N:
	if u == 0 {
		goto R
	}
	goto O
S:
	az = S - h
	goto T
r:
	m.StepsLeft = b - 1
	Fn7582(m, I, G, K, J, 213, H)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bR = m.G1
	if bR == aA {
		ab = g
		ac = G
		ad = H
		ae = I
		af = J
		ag = K
		ah = aA
		goto b
	}
	goto s
t:
	T = g + 28
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	aB = bT + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aB
	aP = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aP
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	L = bU
	U = aB
	aC = T
	goto u
v:
	bW = m.G1
	if bW == 2 {
		goto U
	}
	N = L
	aD = c
	V = U
	W = d
	X = A
	Y = P
	Z = c
V:
	b8 = m.G1
	if b8 == 2 {
		goto W
	}
	aE = c
X:
	cf = m.G1
	if cf == 0 {
		goto Y
	}
	l = aD
	aG = c
Z:
	cg = m.G1
	if cg == 0 {
		goto aa
	}
ab:
	ci = m.G1
	aJ = 0
	if base.B2i32(ci == aJ)|base.B2i32(aE == aJ) != 0 {
		goto ac
	}
	aK = l
ad:
	i = aK
ae:
	cl = m.G1
	if cl == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cw = m.G1
	if cw == 1 {
		ab = L
		ac = U
		ad = aC
		ae = x
		af = y
		ag = z
		ah = 2
		goto b
	}
	aM = aL
	goto w
U:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 28
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	N = b1
	aD = b6
	V = b7
	W = b3
	X = b4
	Y = b5
	Z = b2
	goto V
ag:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
	aL = 0
	goto d
W:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aE = ce
	goto X
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	l = aF
	aG = base.B2i32(aF == 0)
	goto Z
aa:
	if aG != 0 {
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aH = ch - aa
	aI = l + aa
	O = (-12 - aI) & 3
	if uint32(aH) < uint32(O) {
		goto e
	}
	if !(uint32(aH-O) < 24) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = O + aa + 24
		i = O + (aI + 12)
		goto ae
	}
e:
	goto ab
ac:
	m.StepsLeft = b - 1
	cj = Fn7533(m, N, 24, 4)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ag
	}
	aK = cj
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = V
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(Z)
	cm = 98
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cm)
	cJ = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cJ
	aL = i
	goto d
x:
	m.G0 = d + 32
	m.StepsLeft = b
	return aM
}
func Fn7876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, az, aA, aB, aC, aD, l, aE, aF, aG, aH, aI, aJ, f, g, h int32
	var Q, R, r, aK, aL, aM, aN, aO, aP, aQ, s, aR, aS, S, aT, b int32
	var n, aU, aV, T, U, aW, aX, aY, aZ, a0, a1, a2, V, a3, a4, a5 int32
	var a6, a7, a8, a9, W, ba, bb, o, x, bc, X, bd, be, bf, bg, bh int32
	var bi, bj, bk, Y, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, Z, aa int32
	var bv, ab, bw, bx, by, bz, bA, bB, bC, ac, bD, bE, bF, bG, bH, bI int32
	var bJ, ad, bK, bL, p, y, bM, ae, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var af, bV, bW, bX, bY, bZ, ag, b0, b1, b2, ah, b3, ai, z, aj, ak int32
	var t, al, am, b4, an, b5, A, u, B, ao, C, b6, b7, b8, b9, ca int32
	var cb, i, cc, cd, ce, cf, cg, ch, ci, v, ap, D, E, F, G, H int32
	var cj, ck, cl, cm, cn, co, cp, aq, cq, ar, j, as, cr, cs, I, at int32
	var au, w, ct, av, cu, cv, aw, e, cw, cx, cy, cz, cA, cB, cC, cD int32
	var k, cE, cF, cG, ax, cH, ay, cI, J, K, L, N, O, P, cJ, cK int32
	var cL, cM, cN, cO, q, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX int64
	_, _ = bd, bN
	d = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	f = l0
	g = l1
	h = l2
	Q = d
	R = d
	r = d
e:
	aK = m.G1
	if aK == 2 {
		goto f
	}
	s = d
g:
	aR = m.G1
	if aR == 0 {
		goto h
	}
	b = Q
	n = R
i:
	aU = m.G1
	if aU == 0 {
		goto j
	}
k:
	aV = m.G1
	T = 0
	if base.B2i32(aV == T)|base.B2i32(s == T) != 0 {
		goto l
	}
m:
	br = m.G1
	if br == 0 {
		goto n
	}
o:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto p
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = base.B2i32(bu == 95)
q:
	if Z != 0 {
		goto r
	}
	aa = 1
s:
	if aa != 0 {
		goto t
	}
u:
	b2 = m.G1
	if b2 == 0 {
		goto v
	}
	A = f
	u = g
	B = h
	ao = n
	C = r
w:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
	ay = u
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	aF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = aE
	g = aJ
	h = aF
	Q = aG
	R = aH
	r = aI
	goto e
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = P
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = O
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
	m.StepsLeft = c
	return 0
f:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	s = aQ
	goto g
h:
	aS = m.G0
	S = aS - 48
	m.G0 = S
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	b = S
	n = aT - 151
	goto i
j:
	switch n {
	case 0, 15:
		goto o
	default:
	}
	goto k
l:
	U = 0
	aW = m.G1
	if aW == 2 {
		goto A
	}
	V = U
B:
	a3 = m.G1
	if a3 == 2 {
		goto C
	}
	W = U
D:
	ba = m.G1
	if ba == 0 {
		goto E
	}
	x = V
F:
	bc = m.G1
	X = 0
	if base.B2i32(bc == X)|base.B2i32(W == X) != 0 {
		goto G
	}
H:
	bf = m.G1
	if bf == 0 {
		goto I
	}
J:
	bq = m.G1
	if bq == 1 {
		J = f
		K = g
		L = h
		N = n
		O = r
		P = 0
		goto a
	}
	goto m
A:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	V = a2
	goto B
K:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + Y
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = x
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + Y
	goto J
C:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	W = a9
	goto D
E:
	bb = m.G0
	o = bb - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 5816
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 16853431
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(o))) = 16897335
	x = o
	goto F
G:
	m.StepsLeft = c - 1
	bd = Fn8169(m, 18622928, 16974679, x)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		goto K
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Z = n
	goto q
r:
	aa = bs
	goto s
t:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	b1 = m.G1
	if b1 == 0 {
		goto N
	}
	goto u
L:
	ab = 0
	bw = m.G1
	if bw == 2 {
		goto O
	}
	ac = ab
P:
	bD = m.G1
	if bD == 2 {
		goto Q
	}
	ad = ab
R:
	bK = m.G1
	if bK == 0 {
		goto S
	}
	y = ac
T:
	bM = m.G1
	ae = 0
	if base.B2i32(bM == ae)|base.B2i32(ad == ae) != 0 {
		goto U
	}
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
X:
	ag = 1
	b0 = m.G1
	if b0 == ag {
		J = f
		K = g
		L = h
		N = n
		O = r
		P = ag
		goto a
	}
	goto M
O:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	ac = bC
	goto P
Y:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = 0
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	af = 4
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + af
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = y
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + af
	goto X
Q:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ad = bJ
	goto R
S:
	bL = m.G0
	p = bL - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 5817
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 16853431
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(p))) = 16900379
	y = p
	goto T
U:
	m.StepsLeft = c - 1
	bN = Fn8169(m, 18622928, 16974679, y)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto Y
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ah = f + 28
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	z = 8
	aj = *(*int32)(unsafe.Add(a, uint32(h+z)))
	ak = 4
	t = *(*int32)(unsafe.Add(a, uint32(g+ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj - t
	al = *(*int32)(unsafe.Add(a, uint32(f+172)))
	am = t - al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	b4 = *(*int32)(unsafe.Add(a, uint32(g+z)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4 - t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h+ak)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj - an
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an - al
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	cS = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = cU
	A = b + 16
	u = b5
	B = b + z
	ao = t
	C = ai
	goto w
x:
	b7 = m.G1
	if b7 == 2 {
		goto Z
	}
	v = u
	ap = d
	D = C
	E = A
	F = B
	G = b
	H = d
aa:
	cj = m.G1
	if cj == 2 {
		goto ab
	}
	aq = d
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	j = ap
	as = d
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
ag:
	ct = m.G1
	av = 0
	if base.B2i32(ct == av)|base.B2i32(aq == av) != 0 {
		goto ah
	}
	aw = j
ai:
	e = aw
aj:
	cw = m.G1
	if cw == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cH = m.G1
	if cH == 1 {
		J = A
		K = u
		L = B
		N = ao
		O = C
		P = 2
		goto a
	}
	ay = ax
	goto y
Z:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 28
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = cc
	ap = ch
	D = ci
	E = ce
	F = cf
	G = cg
	H = cd
	goto aa
al:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = j
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 28
	ax = 0
	goto b
ab:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aq = cp
	goto ac
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	j = ar
	as = base.B2i32(ar == 0)
	goto ae
af:
	if as != 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = *(*int32)(unsafe.Add(a, uint32(j+8)))
	at = cs - I
	au = j + I
	w = (-12 - au) & 3
	if uint32(at) < uint32(w) {
		goto c
	}
	if !(uint32(at-w) < 32) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = w + I + 32
		e = w + (au + 12)
		goto aj
	}
c:
	goto ag
ah:
	m.StepsLeft = c - 1
	cu = Fn7533(m, v, 32, 4)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto al
	}
	aw = cu
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(H)
	cx = 110
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cx)
	cV = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cX
	ax = e
	goto b
z:
	m.G0 = b + 48
	m.StepsLeft = c
	return ay
}
func Fn7929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a8, a9, ba, bb, bc, d, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, g, o, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, bs, bt, bu, bv, bw, bx, by, D, bz, bA, aE int32
	var Q, bB, c, aF, aG, n, E, R, S, T, U, V, aH, aI, aJ, j int32
	var u, bC, aK, bD, bE, v, F, G, bF, aL, bG, bH, W, bI, k, H int32
	var bJ, bK, bL, aM, bM, X, Y, Z, aa, p, I, ab, bN, aN, bO, bP int32
	var aO, aP, q, bQ, bR, bS, r, J, bT, bU, bV, aQ, bW, ac, bX, bY int32
	var h, bZ, l, w, ad, b0, b1, b2, aR, b3, ae, aS, af, K, ag, b4 int32
	var b5, aT, aU, ah, aV, aW, aX, aY, x, b6, aZ, y, ai, a0, z, b7 int32
	var aj, b8, b9, L, ak, A, s, a1, ca, cb, i, N, al, cc, a2, a3 int32
	var a4, a5, B, t, O, P, cd, ce, C, cf, a6, am, cg, ch, ci, an int32
	var ao, ap, aq, cj, ck, cl, cm, cn, co, e, cp, cq, cr int32
	var a7 int64
	f = 0
	a8 = m.G1
	if a8 == 2 {
		goto o
	}
	g = l0
	o = l1
	ar = f
	as = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
p:
	bs = m.G1
	if bs == 2 {
		goto q
	}
	D = f
r:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	c = au
	aF = av
	aG = aw
	n = ax
	E = ay
	R = az
	S = aA
	T = aB
	U = aC
	V = aD
t:
	aH = ar
	aI = as
	aJ = at
	j = aF
	u = aG
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = m.G1
	if bC == 0 {
		goto v
	}
	v = aH
	F = aI
	G = aJ
w:
	bF = m.G1
	aL = 0
	if base.B2i32(bF == aL)|base.B2i32(D == aL) != 0 {
		goto x
	}
	W = F
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	p = v
	I = W
	ab = G
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(D == 1) != 0 {
		goto B
	}
C:
	bP = m.G1
	if bP == 0 {
		goto D
	}
	aP = I
	q = ab
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	r = p
	J = aP
G:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(D == 2) != 0 {
		goto H
	}
	aQ = J
I:
	bW = m.G1
	if bW == 0 {
		goto J
	}
	ac = r
i:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	a2 = ac
	a3 = q
	a4 = j
	a5 = u
L:
	B = a2
	t = a3
	O = a4
	P = a5
d:
	cd = m.G1
	if cd == 0 {
		goto M
	}
N:
	C = B
b:
	cf = m.G1
	if cf != 0 {
		goto O
	}
	a6 = 1
P:
	am = a6
Q:
	cg = m.G1
	if cg == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 60
	bc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+56))
	br = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = bd
	o = br
	ar = be
	as = bf
	at = bg
	au = bh
	av = bi
	aw = bk
	ax = bj
	ay = bl
	az = bm
	aA = bn
	aB = bo
	aC = bp
	aD = bq
	goto p
e:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aq
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = V
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 60
	m.StepsLeft = b
	return 0
q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	D = by
	goto r
s:
	bA = m.G0
	aE = bA - 4112
	m.G0 = aE
	Q = *(*int32)(unsafe.Add(a, uint32(g+12)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	c = aE
	aF = bB
	aG = 0
	n = Q
	E = g + 16
	R = g + 24
	S = g + 20
	T = Q + 8
	U = o + 44
	V = o + 48
	goto t
v:
	aK = c + 16
	base.MemoryFill(m, aK, int32(255), int32(4096))
	bD = *(*int32)(unsafe.Add(a, uint32(E)))
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	v = bD
	F = aK
	G = bE
	goto w
x:
	m.StepsLeft = b - 1
	bG = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, F, 4096, v)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		an = v
		ao = F
		ap = G
		aq = 0
		goto e
	}
	W = bG
	goto y
z:
	if W == 0 {
		C = v
		goto b
	}
	k = 4092
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = k + (c + 16)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(H+3))))
	if bJ == 0 {
		goto T
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(H+2))))
	if bK == 0 {
		goto U
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H+1))))
	if bL == 0 {
		goto V
	}
	aM = 0
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if bM == aM {
		Z = k
		aa = base.B2i32(k == aM)
		goto j
	}
	X = k - 4
	if X != -4 {
		k = X
		goto S
	}
	C = X
	goto b
j:
	if aa != 0 {
		C = Z
		goto b
	}
	p = Z
	I = c + 16
	ab = aa
	goto A
f:
	Z = Y
	aa = 0
	goto j
V:
	Y = k + 1
	goto f
U:
	Y = k + 2
	goto f
T:
	Y = k + 3
	goto f
B:
	m.StepsLeft = b - 1
	Fn7543(m, n, I, p)
	a = m.M
	b = m.StepsLeft
	aN = 1
	bO = m.G1
	if bO == aN {
		an = p
		ao = I
		ap = ab
		aq = aN
		goto e
	}
	goto C
D:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(p+c+15))))
	aP = aO
	q = base.B2i32(aO == 10)
	goto E
F:
	if q != 0 {
		ac = p
		goto i
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	r = bR
	J = bS
	goto G
H:
	m.StepsLeft = b - 1
	bU = m.T0[r].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		an = r
		ao = J
		ap = q
		aq = 2
		goto e
	}
	aQ = bU
	goto I
J:
	if aQ != 0 {
		ac = r
		goto i
	}
	B = r
	t = 2
	O = j
	P = u
	goto d
K:
	bY = *(*int32)(unsafe.Add(a, uint32(T)))
	h = j + bY
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	l = bZ - j
	w = 0
	a7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = a7
	*(*int64)(unsafe.Add(a, uint32(c))) = a7
	if l == w {
		L = w
		goto g
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h+l-1))))
	if base.B2i32(j == w) == 0 {
		goto c
	}
	if uint32(l) < 3 {
		goto c
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if b0 != 48111 {
		goto c
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(h+1))))
	if b1 != 49083 {
		goto c
	}
	b2 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(b2)
	aR = 3
	y = h + aR
	ai = l - aR
k:
	a0 = 10
	z = ai - base.B2i32(ad == a0)
	if ad != a0 {
		aj = z
		goto l
	}
	if z == 0 {
		aj = z
		goto l
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(y+z-1))))
	aj = z - base.B2i32(b7 == 13)
l:
	if aj != 7 {
		L = w
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if b8 != 1313169247 {
		L = w
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(y+3)))
	L = base.B2i32(b9 == 1600078926)
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(L)
m:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j == 0 {
		goto W
	}
	i = u & base.B2i32(A != 2)
a:
	N = 0
	if q != 0 {
		goto X
	}
	al = 3
Y:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+13)))
	if cc != 1 {
		goto Z
	}
	if i == 0 {
		am = N
		goto Q
	}
	a2 = N
	a3 = al
	a4 = ak
	a5 = i
	goto L
c:
	if uint32(l) < 3 {
		y = h
		ai = l
		goto k
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if b3 != 8483 {
		y = h
		ai = l
		goto k
	}
	ae = l - base.B2i32(ad == 10)
	if uint32(ae) < 4 {
		goto n
	}
	m.StepsLeft = b - 1
	aS = Fn7673(m, h, 114, ae-3)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto n
	}
	af = h + ae
	K = aS
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = K + 1
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if b4 == 25205 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	aT = Fn7673(m, ag, 114, af-3-ag)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		K = aT
		goto aa
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	goto m
ad:
	aU = 2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	ah = K + 4
	aV = af - ah
	if uint32(aV) < uint32(aU) {
		goto h
	}
	aW = aV - 1
	m.StepsLeft = b - 1
	aX = Fn7673(m, ah, 32, aW)
	a = m.M
	b = m.StepsLeft
	if aX == 0 {
		goto h
	}
	aY = aX
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = aY + 1
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if b6 != 45 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af - x
h:
	goto m
ab:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(K+2))))
	if b5 == 31074 {
		goto ad
	}
	goto ac
af:
	m.StepsLeft = b - 1
	aZ = Fn7673(m, x, 32, ah+aW-x)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		aY = aZ
		goto ae
	}
	goto h
W:
	s = 0
	if o == s {
		i = s
		goto a
	}
	if A == 2 {
		i = s
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if a1&2 != 0 {
		i = s
		goto a
	}
	if a1&32 != 0 {
		goto ag
	}
	if A != 1 {
		i = s
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ca != 1 {
		i = s
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(o+32)))
	i = base.B2i32(cb == 0)
	goto a
ag:
	if q == 0 {
		C = A
		goto b
	}
	B = A
	t = 0
	O = ak
	P = 1
	goto d
X:
	al = N
	goto Y
Z:
	B = N
	t = al
	O = ak
	P = i
	goto d
M:
	ce = base.B2i32(t != 3)
	if t != 3 {
		aH = B
		aI = ce
		aJ = t
		j = O
		u = P
		goto u
	}
	goto N
O:
	a6 = C
	goto P
R:
	*(*uint8)(unsafe.Add(a, uint32(g+28))) = uint8(am)
	ch = *(*int32)(unsafe.Add(a, uint32(n+8)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(g+4))) = ci
	m.G0 = c + 4112
	m.StepsLeft = b
	return am
}
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bE, bF, bG, bH, bI, h, bJ, bK, bL, bM, bN, bO, R, S, d int32
	var T, aq, ar, bP, bQ, bR, bS, bT, bU, bV, as, bW, bX, at, c, bY int32
	var U, p, au, av, aw, bZ, i, b0, ax, y, b1, ay, V, az, b2, t int32
	var W, X, l, b3, aA, aB, b4, j, b5, aC, z, b6, aD, Y, aE, b7 int32
	var aF, b8, b9, ca, A, B, u, Z, aa, cb, aG, cc, cd, ce, cf, cg int32
	var n, ch, ci, cj, ck, cl, C, aH, g, ab, ac, cm, cn, co, cp, cq int32
	var cr, cs, aI, ct, cu, D, cv, E, cw, aJ, F, cx, ad, q, aK, aL int32
	var aM, aN, ae, aO, aP, aQ, af, aR, aS, cy, v, aT, ag, cz, aU, cA int32
	var cB, aV, cC, cD, cE, cF, cG, cH, cI, o, cJ, cK, cL, aW, cM, G int32
	var cN, e, f, cO, aX, aY, cP, cQ, cR, cS, cT, cU, cV, k, cW, cX int32
	var cY int32
	var aZ, cZ, c0, a0, a1, a2, H, w, a3, I, a4, a5, ah, a6, a7, a8 int64
	var J, a9, ba, bb, bc, bd, be, c1, c2, bf, c3, c4, bg, bh, ai, bi int64
	var bj, bk, bl, bm, x, r, bn, K, bo, bp, aj, bq, br, bs, L, bt int64
	var bu, bv, bw, bx, by, c5, c6, bz, c7, c8, bA, bB, N, ak, bC, bD int64
	var al, O, P, Q, am, an, c9, da, ao, ap int64
	s = 0
	aZ = 0
	bE = m.G1
	if bE == 2 {
		goto k
	}
	R = l0
	S = l1
	d = l2
	T = s
	aq = s
	ar = s
	a0 = aZ
	a1 = aZ
l:
	bP = m.G1
	if bP == 2 {
		goto m
	}
	as = s
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	c = aq
p:
	bY = m.G1
	if bY == 0 {
		goto q
	}
	u = d
	Z = T
	aa = ar
	am = a0
	an = a1
r:
	cb = m.G1
	aG = 0
	if base.B2i32(cb == aG)|base.B2i32(as == aG) != 0 {
		goto s
	}
	G = Z
t:
	cN = m.G1
	if cN == 0 {
		goto u
	}
	e = u
	f = G
a:
	cO = m.G1
	if cO != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	aX = -1
w:
	aY = aX
x:
	cP = m.G1
	if cP == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 40
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cZ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c0 = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+36))
	R = bJ
	S = bK
	d = bL
	T = bO
	aq = bM
	ar = bN
	a0 = cZ
	a1 = c0
	goto l
z:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = Z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 40
	m.StepsLeft = b
	return 0
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	as = bV
	goto n
o:
	bX = m.G0
	at = bX + -64
	m.G0 = at
	c = at
	goto p
q:
	if d == 0 {
		goto A
	}
	H = 0
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch U + 2 {
	case 0:
		t = 0
		x = H
		goto e
	case 1:
		goto B
	default:
	}
	p = 28
	if 999999999 < uint32(U) {
		e = d
		f = p
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(d)))
	if w < 0 {
		e = d
		f = p
		goto a
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = au
	av = c + 32
	aw = c + 60
	bZ = m.G0
	i = bZ - 48
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(aw))) = au
	if w|int64(-9223372036854775807-1) == 0 {
		goto f
	}
	if uint64(w) < 2 {
		goto g
	}
	b0 = m.G0
	ax = 16
	y = b0 - ax
	m.G0 = y
	b1 = m.G0
	ay = b1 - ax
	m.G0 = ay
	a3 = 3087900671
	I = 3671234140
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(I) {
		goto D
	}
	ah = I
E:
	a6 = -4 - ah*-1266874889709551616
	a7 = 4000000000
	a8 = base.I64_div_u_s(a6, a7)
	J = a8
	a9 = a6 - a8*a7
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(J) {
		goto G
	}
	bc = J
H:
	bd = bc + ah<<32
	*(*int64)(unsafe.Add(a, uint32(y))) = bd
	be = 9223372036
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = be
	V = 16
	m.G0 = ay + V
	az = i + V
	*(*int64)(unsafe.Add(a, uint32(az))) = bd
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = be
	m.G0 = y + V
	c1 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	c2 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if base.B2i32(c1 == 0)&base.B2i32(uint64(c2) < uint64(w)) != 0 {
		goto f
	}
g:
	bf = 0
	m.StepsLeft = b - 1
	Fn8222(m, i, 1000000000, bf, w, bf)
	a = m.M
	b = m.StepsLeft
	c3 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(av))) = c4
	m.G0 = i + 48
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bg = 0
	bh = *(*int64)(unsafe.Add(a, uint32(c)+40))
	ai = bg - bh&1
	if b2|base.B2i32(ai^bh != bg) != 0 {
		e = d
		f = p
		goto a
	}
	if ai < 0 {
		e = d
		f = p
		goto a
	}
	bi = 0
	bj = *(*int64)(unsafe.Add(a, uint32(c)+32))
	bk = bj + base.I64_extend_i32_u(U)
	bl = base.I64_extend_i32_u(base.B2i32(uint64(bk) < uint64(bj))) + ai
	bm = bi - bl&1
	if bl^bm != bi {
		e = d
		f = p
		goto a
	}
	if bm < 0 {
		e = d
		f = p
		goto a
	}
	t = 1
	x = bk
e:
	W = *(*int32)(unsafe.Add(a, uint32(d)+24))
	X = W + 2
	switch X {
	case 0:
		A = X
		B = t
		P = x
		Q = H
		goto d
	case 1:
		goto I
	default:
	}
	l = 28
	if 999999999 < uint32(W) {
		e = d
		f = l
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+16))
	b3 = base.B2i32(r < 0)
	if r < 0 {
		e = b3
		f = l
		goto a
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	aB = c + 28
	b4 = m.G0
	j = b4 - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA
	if r|int64(-9223372036854775807-1) == 0 {
		goto h
	}
	if uint64(r) < 2 {
		goto i
	}
	b5 = m.G0
	aC = 16
	z = b5 - aC
	m.G0 = z
	b6 = m.G0
	aD = b6 - aC
	m.G0 = aD
	bn = 3087900671
	K = 3671234140
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(K) {
		goto K
	}
	aj = K
L:
	bq = -4 - aj*-1266874889709551616
	br = 4000000000
	bs = base.I64_div_u_s(bq, br)
	L = bs
	bt = bq - bs*br
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 4294967295 < uint64(L) {
		goto N
	}
	bw = L
O:
	bx = bw + aj<<32
	*(*int64)(unsafe.Add(a, uint32(z))) = bx
	by = 9223372036
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = by
	Y = 16
	m.G0 = aD + Y
	aE = j + Y
	*(*int64)(unsafe.Add(a, uint32(aE))) = bx
	*(*int64)(unsafe.Add(a, uint32(aE)+8)) = by
	m.G0 = z + Y
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+24))
	c6 = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if base.B2i32(c5 == 0)&base.B2i32(uint64(c6) < uint64(r)) != 0 {
		goto h
	}
i:
	bz = 0
	m.StepsLeft = b - 1
	Fn8222(m, j, 1000000000, bz, r, bz)
	a = m.M
	b = m.StepsLeft
	c7 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = c8
	m.G0 = j + 48
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bA = 0
	bB = *(*int64)(unsafe.Add(a, uint32(c)+8))
	N = bA - bB&1
	aF = base.B2i32(b7 != 0) | base.B2i32(N^bB != bA)
	if aF != 0 {
		e = aF
		f = l
		goto a
	}
	b8 = base.B2i32(N < 0)
	if N < 0 {
		e = b8
		f = l
		goto a
	}
	ak = 0
	bC = *(*int64)(unsafe.Add(a, uint32(c)))
	bD = bC + base.I64_extend_i32_u(W)
	al = base.I64_extend_i32_u(base.B2i32(uint64(bD) < uint64(bC))) + N
	O = ak - al&1
	b9 = base.B2i32(al^O != ak)
	if al^O != ak {
		e = b9
		f = l
		goto a
	}
	ca = base.B2i32(O < 0)
	if O < 0 {
		e = ca
		f = l
		goto a
	}
	A = l
	B = t | 4
	P = x
	Q = bD
d:
	u = (l3 ^ -1) & 1
	Z = A
	aa = B
	am = P
	an = Q
	goto r
A:
	a2 = 0
	A = T
	B = 10
	P = a2
	Q = a2
	goto d
B:
	t = 2
	x = H
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(aw))) = 1
	goto g
D:
	a4 = I - 1
	a5 = a3 + 4000000000
	if uint64(a5) < 4294967296 {
		a3 = a5
		I = a4
		goto C
	}
	ah = a4
	goto E
G:
	ba = J - 1
	bb = a9 + 4000000000
	if uint64(bb) < 4294967296 {
		J = ba
		a9 = bb
		goto F
	}
	bc = ba
	goto H
I:
	A = X
	B = t | 8
	P = x
	Q = H
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(aB))) = 1
	goto i
K:
	bo = K - 1
	bp = bn + 4000000000
	if uint64(bp) < 4294967296 {
		bn = bp
		K = bo
		goto J
	}
	aj = bo
	goto L
N:
	bu = L - 1
	bv = bt + 4000000000
	if uint64(bv) < 4294967296 {
		L = bu
		bt = bv
		goto M
	}
	bw = bu
	goto O
s:
	cc = m.G1
	if cc == 2 {
		goto P
	}
	C = R
	aH = s
	g = S
	ab = u
	ac = aa
	ao = am
	ap = an
Q:
	cm = m.G1
	if cm == 2 {
		goto R
	}
	aI = 0
S:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	ag = aH
U:
	cz = m.G1
	aU = 0
	if base.B2i32(cz == aU)|base.B2i32(aI == aU) != 0 {
		goto V
	}
	aV = C
W:
	cC = m.G1
	if cC == 0 {
		aW = aV & 65535
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cM = m.G1
	if cM == 1 {
		goto z
	}
	G = aW
	goto t
P:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 36
	cg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(n)))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(n)+12))
	da = *(*int64)(unsafe.Add(a, uint32(n)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+32))
	C = ch
	aH = cl
	g = cj
	ab = ci
	ac = ck
	ao = c9
	ap = da
	goto Q
X:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(o)+12)) = ao
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = ag
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 36
	aW = 0
	goto j
R:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aI = cs
	goto S
T:
	if g&3 == 0 {
		q = g
		goto b
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if cu == 0 {
		goto Y
	}
	D = g + 1
	if D&3 == 0 {
		q = D
		goto b
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cv == 0 {
		v = D
		goto c
	}
	E = g + 2
	if E&3 == 0 {
		q = E
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if cw == 0 {
		v = E
		goto c
	}
	aJ = 3
	F = g + aJ
	if F&aJ == 0 {
		q = F
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cx == 0 {
		v = F
		goto c
	}
	ad = g + 4
	if ad&3 != 0 {
		v = ad
		goto c
	}
	q = ad
b:
	aK = q - 5
	aL = q - 4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 4
	aN = aK + aM
	ae = aL + aM
	aO = *(*int32)(unsafe.Add(a, uint32(ae)))
	aP = -2139062144
	if (16843008-aO|aO)&aP == aP {
		aK = aN
		aL = ae
		goto Z
	}
	aQ = aN
	af = ae
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = 1
	aS = aQ + aR
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if cy != 0 {
		aQ = aS
		af = af + aR
		goto aa
	}
	v = aS
c:
	aT = v - g
ab:
	ag = aT
	goto U
Y:
	aT = 0
	goto ab
V:
	m.StepsLeft = b - 1
	cA = m.Wasi_snapshot_preview1.Path_filestat_set_times(m, C, ab, g, ag, ao, ap, ac)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto X
	}
	aV = cA
	goto W
u:
	if G != 0 {
		e = u
		f = G
		goto a
	}
	aY = 0
	goto x
v:
	aX = e
	goto w
y:
	m.G0 = c - -64
	m.StepsLeft = b
	return aY
}
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a7, a8, a9, ba, bb, e, bc, bd, be, bf, bg, bh, l, N, O int32
	var ao, ap, s, bi, bj, bk, bl, bm, bn, bo, t, bp, bq, aq, u, n int32
	var br, o, bs, ar, as, bt, bu, P, bv, v, at, bw, bx, w, x, by int32
	var au, bz, bA, bB, bC, bD, p, bE, bF, bG, bH, bI, y, z, A, Q int32
	var av, bJ, bK, bL, bM, bN, bO, bP, R, bQ, bR, S, B, C, bS, D int32
	var bT, aw, ax, bU, bV, T, bW, U, bX, bY, ay, bZ, az, aA, b0, aB int32
	var aC, b1, b2, b3, b4, b5, b6, q, b7, b8, b9, aD, aE, ca, aF, E int32
	var aG, aH, cb, aI, V, W, cc, cd, F, ce, cf, cg, ch, ci, cj, f int32
	var ck, cl, cm, cn, co, cp, G, aJ, X, aK, Y, Z, cq, cr, cs, ct int32
	var cu, cv, cw, aL, cx, cy, aa, ab, H, cz, aM, cA, cB, cC, cD, cE int32
	var g, cF, cG, cH, cI, cJ, cK, I, aN, c, ac, ad, ae, cL, cM, cN int32
	var cO, cP, cQ, cR, aO, cS, cT, J, cU, K, cV, aP, L, cW, af, h int32
	var aQ, aR, aS, aT, ag, aU, aV, aW, ah, aX, aY, cX, r, aZ, ai, cY int32
	var a0, cZ, c0, a1, c1, c2, c3, c4, c5, c6, c7, i, c8, c9, da, a2 int32
	var db, aj, dc, dd, a3, de, df, dg, dh, di, dj, j, dk, dl, dm, a4 int32
	var dn, a5, a6, do, ak, al, am, an, dp, dq, dr, ds, dt, du, k, dv int32
	var dw, dx int32
	d = 0
	a7 = m.G1
	if a7 == 2 {
		goto h
	}
	l = l0
	N = l1
	O = l2
	ao = d
	ap = d
	s = d
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	t = d
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	u = ao
	n = ap
m:
	br = m.G1
	if br == 0 {
		goto n
	}
	o = u
o:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(t == ar) != 0 {
		goto p
	}
	P = l
q:
	bv = m.G1
	if bv == 0 {
		E = P
		aG = o
		aH = s
		goto r
	}
	v = P
	at = o
s:
	bw = m.G1
	if bw == 0 {
		goto t
	}
	w = at
	x = s
u:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(t == 1) != 0 {
		goto v
	}
	aF = v
w:
	E = aF
	aG = w
	aH = x
r:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	V = aG
	W = aH
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	F = V
A:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(t == 2) != 0 {
		goto B
	}
	a5 = F
C:
	a6 = a5
D:
	do = m.G1
	if do == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 24
	bb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = bc
	N = bh
	O = bd
	ao = be
	ap = bf
	s = bg
	goto i
c:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = an
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ak
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = am
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 24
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
	t = bo
	goto k
l:
	bq = m.G0
	aq = bq - 16
	m.G0 = aq
	u = 0
	n = aq
	goto m
n:
	if u != 0 {
		v = l
		at = u
		goto s
	}
	o = n + 12
	goto o
p:
	as = 1
	m.StepsLeft = b - 1
	bt = Fn8078(m, l, o, 18818324, 18818328, as)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == as {
		ak = l
		al = o
		am = s
		an = 0
		goto c
	}
	P = bt
	goto q
t:
	bx = *(*int32)(unsafe.Add(a, _consts[92]))
	w = n + 12
	x = bx
	goto u
v:
	au = 0
	bz = m.G1
	if bz == 2 {
		goto F
	}
	y = v
	z = w
	A = 18818324
	Q = x
	av = au
G:
	bJ = m.G1
	if bJ == 2 {
		goto H
	}
	R = au
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	B = Q
	C = av
K:
	bS = m.G1
	if bS == 0 {
		goto L
	}
	D = B
M:
	bT = m.G1
	aw = 0
	if base.B2i32(bT == aw)|base.B2i32(R == aw) != 0 {
		goto N
	}
	T = D
O:
	bW = m.G1
	if bW == 0 {
		aA = T
		goto P
	}
	U = T
Q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(R == 1) != 0 {
		goto R
	}
	az = U
S:
	aA = az
P:
	b0 = m.G1
	if b0 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	ca = m.G1
	if ca == aE {
		ak = v
		al = w
		am = x
		an = aE
		goto c
	}
	aF = aD
	goto w
F:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y = bE
	z = bI
	A = bF
	Q = bG
	av = bH
	goto G
e:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aC
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(q))) = y
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = C
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 20
	aD = 0
	goto d
H:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	R = bP
	goto I
J:
	bR = m.G0
	S = bR - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = Q
	B = 0
	C = S
	goto K
L:
	if B != 0 {
		U = B
		goto Q
	}
	D = C + 12
	goto M
N:
	ax = 0
	m.StepsLeft = b - 1
	bU = Fn8078(m, y, z, A, D, ax)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		aB = D
		aC = ax
		goto e
	}
	T = bU
	goto O
R:
	m.StepsLeft = b - 1
	bY = Fn8096(m, y, z, A)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bZ = m.G1
	if bZ == ay {
		aB = U
		aC = ay
		goto e
	}
	az = bY
	goto S
T:
	m.G0 = C + 16
	aD = aA
	goto d
x:
	aI = -1
	V = aI
	W = base.B2i32(E != aI)
	goto y
z:
	if W != 0 {
		cd = *(*int32)(unsafe.Add(a, _consts[93]))
		F = cd
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 44
	a6 = V
	goto D
B:
	cf = m.G1
	if cf == 2 {
		goto U
	}
	G = O
	aJ = d
	X = N
	aK = d
	Y = E
	Z = F
V:
	cq = m.G1
	if cq == 2 {
		goto W
	}
	aL = d
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	ab = aJ
	H = aK
Z:
	cz = m.G1
	aM = 0
	if base.B2i32(cz == aM)|base.B2i32(aL == aM) != 0 {
		goto aa
	}
	aj = G
ab:
	dc = m.G1
	if dc == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dn = m.G1
	if dn == 1 {
		ak = E
		al = F
		am = W
		an = 2
		goto c
	}
	a5 = a4
	goto C
U:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+12))
	co = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+20))
	G = cn
	aJ = cp
	X = cm
	aK = co
	Y = ck
	Z = cl
	goto V
ad:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ab
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	a4 = 0
	goto f
W:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aL = cw
	goto X
Y:
	cy = m.G0
	aa = cy - 16
	m.G0 = aa
	ab = aa + 12
	H = aa
	goto Z
aa:
	cA = m.G1
	if cA == 2 {
		goto ae
	}
	I = Y
	aN = d
	c = Z
	ac = X
	ad = G
	ae = ab
af:
	cL = m.G1
	if cL == 2 {
		goto ag
	}
	aO = d
ah:
	cS = m.G1
	if cS == 0 {
		goto ai
	}
	ai = aN
aj:
	cY = m.G1
	a0 = 0
	if base.B2i32(cY == a0)|base.B2i32(aO == a0) != 0 {
		goto ak
	}
	a1 = I
al:
	c1 = m.G1
	if c1 == 0 {
		a2 = a1 & 65535
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	db = m.G1
	if db == 1 {
		goto ad
	}
	aj = a2
	goto ab
ae:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 24
	cE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(g)+20))
	I = cF
	aN = cK
	c = cG
	ac = cH
	ad = cI
	ae = cJ
	goto af
am:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ai
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 24
	a2 = 0
	goto g
ag:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = cR
	goto ah
ai:
	if c&3 == 0 {
		h = c
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cT == 0 {
		goto an
	}
	J = c + 1
	if J&3 == 0 {
		h = J
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if cU == 0 {
		r = J
		goto b
	}
	K = c + 2
	if K&3 == 0 {
		h = K
		goto a
	}
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if cV == 0 {
		r = K
		goto b
	}
	aP = 3
	L = c + aP
	if L&aP == 0 {
		h = L
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cW == 0 {
		r = L
		goto b
	}
	af = c + 4
	if af&3 != 0 {
		r = af
		goto b
	}
	h = af
a:
	aQ = h - 5
	aR = h - 4
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = 4
	aT = aQ + aS
	ag = aR + aS
	aU = *(*int32)(unsafe.Add(a, uint32(ag)))
	aV = -2139062144
	if (16843008-aU|aU)&aV == aV {
		aQ = aT
		aR = ag
		goto ao
	}
	aW = aT
	ah = ag
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = 1
	aY = aW + aX
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if cX != 0 {
		aW = aY
		ah = ah + aX
		goto ap
	}
	r = aY
b:
	aZ = r - c
aq:
	ai = aZ
	goto aj
an:
	aZ = 0
	goto aq
ak:
	m.StepsLeft = b - 1
	cZ = m.Wasi_snapshot_preview1.Path_readlink(m, I, c, ai, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto am
	}
	a1 = cZ
	goto al
ac:
	if aj != 0 {
		goto ar
	}
	dd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	a3 = dd
as:
	m.G0 = H + 16
	a4 = a3
	goto f
ar:
	*(*int32)(unsafe.Add(a, _consts[32])) = aj
	a3 = -1
	goto as
E:
	m.G0 = n + 16
	m.StepsLeft = b
	return a6
}
