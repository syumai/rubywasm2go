package p108

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p98"
	"math"
	"unsafe"
)

func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ci = Fn6075(m, k, ad)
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
	co = Fn6075(m, h, ag)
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
	ct = Fn6075(m, c, aj)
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
	cy = Fn5901(m, h)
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
	cD = Fn5901(m, c)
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
	Fn4036(m, d, 16798879)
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
	eA = Fn3300(m, d)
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
	eB = Fn6115(m, d)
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
	Fn4036(m, d, 16798879)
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
	dd = Fn6094(m, d, by, 16798879, 3505)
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
	U = 16899092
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
	dM = Fn8728(m)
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
	dQ = Fn8830(m, aq)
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
	dV = Fn4000(m, 0, ar, as, U, L)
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
	d1 = Fn8712(m, aU, aV, bI, aW)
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
	eh = Fn352(m, k, F, I, Y, at, av, aw, au, ax, ay)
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
	Fn8601(m, aG, 3, 4)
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
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, aH, aI, aJ, aK, aL, d, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, i, q, D, j, k, E, l, F, r, ah, ai, aX, aY, aZ int32
	var a0, a1, a2, a3, n, a4, a5, aj, G, f, a6, H, a7, I, a8, ak int32
	var al, a9, ba, Z, bb, aa, am, bc, s, an, J, bd, ao, ap, g, be int32
	var bf, bg, aq, K, bh, ar, bi, bj, as, ab, c, bk, bl, ac, at, o int32
	var ad, au, bm, av, bn, L, N, bo, aw, bp, bq, O, br, bs, ax, ay int32
	var bt, bu, az, P, t, bv, bw, Q, R, bx, by, bz, ae, S, af, ag int32
	var bA, bB, bC, bD, bE, aA, aB, bF, T, U, bG, aC, V, bH, u, v int32
	var w, x, y, bI, bJ, bK, bL, bM, bN, e, bO, bP, bQ int32
	var bR, bS, h, aD, z, bT, bU, bV, aE, p, A, aF, W, aG, X, B float64
	var C float64
	Y = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	i = l0
	q = l1
	D = l2
	h = l3
	j = l4
	k = l5
	E = l6
	l = l7
	F = l8
	r = l9
	ah = Y
	ai = Y
	aD = float64(0)
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	n = Y
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	G = ah
	f = ai
	z = aD
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	H = G
n:
	a7 = m.G1
	if a7 == 0 {
		goto o
	}
	I = H
p:
	a8 = m.G1
	ak = 0
	if base.B2i32(a8 == ak)|base.B2i32(n == ak) != 0 {
		goto q
	}
	Z = I
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	am = Z
t:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	an = am
	aE = z
v:
	J = an
	p = aE
b:
	bd = m.G1
	if bd == 0 {
		goto w
	}
	ap = J
x:
	g = ap
	A = p
y:
	be = m.G1
	if be == 0 {
		goto z
	}
	K = q
A:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
C:
	bj = m.G1
	if bj == 0 {
		goto D
	}
	ab = K
	c = j
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	L = ab
	N = l
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(n == 2) != 0 {
		goto H
	}
	O = L
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	ax = O
	ay = N
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
	az = ax
M:
	P = az
	t = ay
c:
	bv = m.G1
	if bv == 0 {
		goto N
	}
	Q = P
	W = h
	R = c
O:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	bz = m.G1
	if bz == 0 {
		V = R
		goto d
	}
	ae = Q
	aG = W
	S = R
	af = t
	ag = g
	X = A
R:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 4) != 0 {
		goto S
	}
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	aA = S
	aB = ag
V:
	bF = m.G1
	if bF == 0 {
		goto W
	}
	T = aA
	U = aB
e:
	bG = m.G1
	if bG == 0 {
		goto X
	}
	aC = T
Y:
	V = aC
d:
	bH = m.G1
	if bH == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 60
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bS = *(*float64)(unsafe.Add(a, uint32(d)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aM
	q = aW
	D = aN
	h = bR
	j = aO
	k = aP
	E = aQ
	l = aR
	F = aS
	r = aT
	ah = aU
	ai = aV
	aD = bS
	goto h
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = y
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	*(*float64)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = f
	*(*float64)(unsafe.Add(a, uint32(e)+52)) = C
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 60
	m.StepsLeft = b
	return 0
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	n = a3
	goto j
k:
	a5 = m.G0
	aj = a5 - 32
	m.G0 = aj
	G = base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000)))
	f = aj
	z = h
	goto l
m:
	if G != 0 {
		J = G
		p = z
		goto b
	}
	H = i & 1
	goto n
o:
	if H != 0 {
		am = H
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	I = f + 16
	goto p
q:
	al = 1
	m.StepsLeft = b - 1
	a9 = Fn8625(m, i, 60, al, I)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == al {
		u = q
		B = h
		v = j
		w = l
		x = I
		C = z
		y = 0
		goto a
	}
	Z = a9
	goto r
s:
	if Z != 0 {
		goto aa
	}
	aa = 18695088
ab:
	bT = *(*float64)(unsafe.Add(a, uint32(aa)))
	J = aa
	p = bT
	goto b
aa:
	aa = 18695080
	goto ab
u:
	s = i >> 1
	if s <= 1581 {
		goto ac
	}
	if uint32(s) < 1931 {
		g = s
		A = z
		goto y
	}
	bV = *(*float64)(unsafe.Add(a, _consts[3]))
	an = s
	aE = bV
	goto v
ac:
	bU = *(*float64)(unsafe.Add(a, _consts[4]))
	J = s
	p = bU
	goto b
w:
	ao = base.F64_ne(p, float64(0))
	if ao != 0 {
		ae = q
		aG = h
		S = j
		af = l
		ag = ao
		X = p
		goto R
	}
	ap = i >> 1
	goto x
z:
	m.StepsLeft = b - 1
	bf = Fn390(m, g, q, D, h, E, l, f+28, r)
	a = m.M
	b = m.StepsLeft
	if bf == 0 {
		aA = j
		aB = g
		goto V
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aq = 1
	K = bg<<(uint(aq)%32) | aq
	goto A
B:
	m.StepsLeft = b - 1
	Fn354(m, K, j, F)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bi = m.G1
	if bi == ar {
		u = K
		B = h
		v = j
		w = l
		x = g
		C = A
		y = ar
		goto a
	}
	goto C
D:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = base.B2i32(as == 0)
	c = as
	goto E
F:
	if ab != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	o = bl & 31
ad:
	ad = o - 10
	switch ad {
	case 0:
		P = ad
		t = o
		goto c
	default:
		av = o
	case 5:
		goto ae
	case 11:
		ax = ad
		ay = o
		goto K
	}
af:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	bn = *(*int32)(unsafe.Add(a, _consts[5]))
	L = bn
	N = av
	goto G
ae:
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bm = base.B2i32(au == 1)
	if au == 1 {
		T = c
		U = g
		goto e
	}
	P = bm
	t = o
	goto c
f:
	ac = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(ac)%32)&43 != 0 {
		goto ag
	}
	at = 0
ah:
	if at != 0 {
		av = ac
		goto af
	}
	o = c&1 | 20
	goto ad
ag:
	at = base.B2i32(uint32(ac) <= 5)
	goto ah
H:
	aw = 1
	m.StepsLeft = b - 1
	bp = Fn8625(m, c, L, aw, f)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == aw {
		u = L
		B = h
		v = c
		w = N
		x = g
		C = A
		y = 2
		goto a
	}
	O = bp
	goto I
J:
	bs = base.B2i32(O == 0)
	if O == 0 {
		P = bs
		t = N
		goto c
	}
	T = c
	U = g
	goto e
L:
	bu = base.B2i32(uint32(c) < 2)
	if uint32(c) < 2 {
		T = c
		U = g
		goto e
	}
	az = bu
	goto M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if bw != 0 {
		goto ai
	}
	aF = float64(1)
aj:
	Q = f + 24
	W = aF
	R = 1
	goto O
ai:
	aF = float64(-1)
	goto aj
P:
	m.StepsLeft = b - 1
	Fn350(m, i, W, Q, k)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		u = Q
		B = W
		v = R
		w = t
		x = g
		C = A
		y = 3
		goto a
	}
	goto Q
S:
	m.StepsLeft = b - 1
	Fn350(m, i, X, S, k)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		u = ae
		B = aG
		v = S
		w = af
		x = ag
		C = X
		y = 4
		goto a
	}
	goto T
U:
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	m.StepsLeft = b - 1
	bE = Fn390(m, bD, ae, D, X, E, af, F, r)
	a = m.M
	b = m.StepsLeft
	V = bE
	goto d
W:
	V = 0
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(k))) = U
	aC = 1
	goto Y
Z:
	m.G0 = f + 32
	m.StepsLeft = b
	return V
}
func Fn596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bI = Fn9848(m, V)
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
	bH = Fn9851(m, T, V)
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
	bW = Fn591(m, b)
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
	ch = Fn9848(m, af)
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
	cg = Fn9851(m, ad, af)
	a = m.M
	c = m.StepsLeft
	s = cg
	goto ap
z:
	a8 = 0
	D = 1
	m.StepsLeft = c - 1
	co = Fn590(m, b, l, a8, a8, D, D)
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
	cu = Fn592(m, d, 16940841, am, 0, am)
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
	cB = Fn9848(m, au)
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
	cA = Fn9851(m, as, au)
	a = m.M
	c = m.StepsLeft
	u = cA
	goto av
M:
	ax = 0
	bj = 1
	m.StepsLeft = c - 1
	cI = Fn590(m, d, l, ax, ax, bj, ax)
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
func Fn975(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780539
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16979411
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
	aL = Fn9848(m, G)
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
	aK = Fn9851(m, p, G)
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
	ba = Fn9848(m, W)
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
	a9 = Fn9851(m, r, W)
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
func Fn1350(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, dI, dJ, dK, dL, dM, aA, dN, dO, dP, h, G, bO, dQ, dR, dS int32
	var dT, dU, dV, dW, d, dX, dY, bP, bQ, dZ, bR, c, bS, j, d0, d1 int32
	var H, d2, bT, aB, d3, d4, d5, d6, d7, I, d8, d9, ea, eb, aC, k int32
	var bU, bV, ec, ed, ee, ef, eg, eh, ei, aD, ej, ek, bW, el, l, aE int32
	var em, bX, en, eo, aF, ep, J, eq, aG, er, es, bY, et, bZ, b0, eu int32
	var ev, ew, ex, ey, ez, K, eA, eB, eC, b1, eD, L, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, aH, eM, eN, eO, eP, eQ, eR, eS, eT, b2, eU, eV int32
	var eW, eX, eY, eZ, e0, b3, e1, e2, e3, e4, e5, b4, e6, e7, b5, e8 int32
	var e9, N, fa, aI, fb, fc, fd, fe, ff, O, fg, fh, fi, fj, aJ, n int32
	var b6, b7, fk, fl, fm, fn, fo, fp, fq, aK, fr, fs, b8, ft, o, aL int32
	var fu, b9, fv, fw, aM, fx, P, fy, aN, fz, fA, ca, fB, cb, cc, fC int32
	var fD, fE, fF, fG, fH, Q, fI, fJ, fK, cd, fL, R, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, aO, fU, fV, fW, fX, fY, fZ, f0, f1, ce, f2, f3 int32
	var f4, f5, f6, f7, f8, cf, f9, ga, gb, gc, gd, ge, gf, cg, gg, gh int32
	var S, gi, aP, gj, gk, gl, gm, gn, T, gp, gq, gr, gs, aQ, p, ch int32
	var ci, gt, gu, gv, gw, gx, gy, gz, aR, gA, gB, cj, gC, q, aS, gD int32
	var ck, gE, gF, aT, gG, U, gH, aU, gI, gJ, cl, gK, cm, cn, gL, gM int32
	var gN, gO, gP, gQ, V, gR, gS, gT, co, gU, W, gV, gW, gX, gY, gZ int32
	var g0, g1, g2, aV, g3, g4, g5, g6, g7, g8, g9, ha, cp, hb, hc, hd int32
	var he, hf, hg, hh, cq, hi, hj, hk, hl, hm, hn, ho, cr, hp, hq, X int32
	var hr, aW, hs, ht, hu, hv, hw, Y, hx, hy, hz, hA, aX, r, cs, ct int32
	var hB, hC, hD, hE, hF, hG, hH, aY, hI, hJ, cu, hK, s, aZ, hL, cv int32
	var hM, hN, a0, hO, Z, hP, a1, hQ, hR, cw, hS, cx, cy, hT, hU, hV int32
	var hW, hX, hY, aa, hZ, h0, h1, cz, h2, ab, h3, h4, h5, h6, h7, h8 int32
	var h9, ia, a2, ib, ic, id, ie, ig, ih, ii, ij, cA, ik, il, im, in int32
	var io, ip, iq, cB, ir, is, it, iu, iv, iw, ix, cC, iy, iz, ac, iA int32
	var a3, iB, iC, iD, iE, iF, ad, iG, iH, iI, iJ, a4, t, cD, cE, iK int32
	var iL, iM, iN, iO, iP, iQ, a5, iR, iS, cF, iT, u, a6, iU, cG, iV int32
	var iW, a7, iX, ae, iY, a8, iZ, i0, cH, i1, cI, cJ, i2, i3, i4, i5 int32
	var i6, i7, af, i8, i9, ja, cK, jb, ag, jc, jd, je, jf, jg, jh, ji int32
	var jj, a9, jk, jl, jm, jn, jo, jp, jq, jr, cL, js, jt, ju, jv, jw int32
	var jx, jy, cM, jz, jA, jB, jC, jD, jE, jF, cN, jG, jH, ah, jI, ba int32
	var jJ, jK, jL, jM, jN, ai, jO, jP, jQ, jR, bb, v, cO, cP, jS, jT int32
	var jU, jV, jW, jX, jY, bc, jZ, j0, cQ, j1, w, bd, j2, cR, j3, j4 int32
	var be, j5, aj, j6, bf, j7, j8, cS, j9, cT, cU, ka, kb, kc, kd, ke int32
	var kf, ak, kg, kh, ki, cV, kj, al, kk, kl, km, kn, ko, kp, kq, kr int32
	var bg, ks, kt, ku, kv, kw, kx, ky, kz, cW, kA, kB, kC, kD, kE, kF int32
	var kG, cX, kH, kI, kJ, kK, kL, kM, kN, cY, kO, kP, am, kQ, bh, kR int32
	var kS, kT, kU, kV, an, kW, kX, kY, kZ, bi, x, cZ, c0, k0, k1, k2 int32
	var k3, k4, k5, k6, bj, k7, k8, c1, k9, y, bk, la, c2, lb, lc, bl int32
	var ld, ao, le, bm, lf, lg, c3, lh, c4, c5, li, lj, lk, ll, lm, ln int32
	var ap, lo, lp, lq, c6, lr, aq, ls, lt, lu, lv, lw, lx, ly, lz, bn int32
	var lA, lB, lC, lD, lE, lF, lG, lH, c7, lI, lJ, lK, lL, lM, lN, lO int32
	var c8, lP, lQ, lR, lS, lT, lU, lV, bo, lW, ar, lX, lY, lZ, l2, l3 int32
	var l4, l5, as, l6, l7, l8, l9, ma, mb, mc, bp, md, c9, me, mf, mg int32
	var mh, mi, bq, mj, mk, ml, z, da, db, mm, mn, mo, mp, mq, mr, ms int32
	var br, mt, mu, dc, mv, mw, A, B, mx, bs, bt, my, dd, mz, mA, bu int32
	var mB, mC, de, mD, df, mE, dg, dh, mF, mG, mH, mI, mJ, mK, bv, mL int32
	var mM, mN, di, mO, bw, mP, dj, mQ, mR, dk, dl, mS, mT, mU, mV, mW int32
	var dm, mX, mY, mZ, m0, m1, m2, m3, bx, m4, m5, C, m6, at, m7, m8 int32
	var m9, na, nb, D, nc, nd, ne, nf, ng, by, au, dn, bz, do, nh, ni int32
	var nj, nk, nl, nm, nn, bA, no, dp, bB, bC, bD, np, dq, nq, nr, i int32
	var ns, dr, nt, nu, ds, bE, nv, dt, nw, nx, du, dv, dw, ny, nz, nA int32
	var nB, nC, nD, E, nE, nF, nG, dx, nH, av, nI, dy, nJ, nK, nL, nM int32
	var nN, bF, nO, nP, nQ, bG, bH, dz, nR, nS, nT, nU, nV, nW, nX, bI int32
	var nY, nZ, F, n0, aw, ax, n1, dA, n2, n3, dB, n4, ay, n5, bJ, n6 int32
	var n7, dC, n8, dD, dE, n9, oa, ob, oc, od, oe, bK, of, og, oh, dF int32
	var oi, bL, oj, ok, ol, om, on, oo, op, oq, bM, or, os, ot, ou, ov int32
	var ow, ox, oy, dG, oz, oA, oB, oC, oD, oE, oF, dH, oG, oH, oI, oJ int32
	var oK, oL, oM, e, f, g, oN, oO, oP, oQ, oR, oS, bN, oT, oU, oV int32
	_ = mv
	az = 0
	dI = m.G1
	if dI == 2 {
		goto w
	}
	h = l0
	G = l1
	bO = az
x:
	dQ = m.G1
	if dQ == 2 {
		goto y
	}
	d = az
z:
	dX = m.G1
	if dX == 0 {
		goto A
	}
	c = G
	bS = az
	j = bO
B:
	d0 = m.G1
	if d0 == 0 {
		goto C
	}
	H = h
D:
	d2 = m.G1
	bT = 0
	if base.B2i32(d2 == bT)|base.B2i32(d == bT) != 0 {
		goto E
	}
	L = H
F:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 1) != 0 {
		goto G
	}
H:
	e7 = m.G1
	if e7 == 0 {
		goto I
	}
	b5 = L
J:
	e8 = m.G1
	if e8 == 0 {
		goto K
	}
	N = b5
L:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 2) != 0 {
		goto M
	}
	R = N
N:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
P:
	gf = m.G1
	if gf == 0 {
		goto Q
	}
	cg = R
R:
	gg = m.G1
	if gg == 0 {
		goto S
	}
	S = cg
T:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
	W = S
V:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(d == 5) != 0 {
		goto W
	}
X:
	ho = m.G1
	if ho == 0 {
		goto Y
	}
	cr = W
Z:
	hp = m.G1
	if hp == 0 {
		goto aa
	}
	X = cr
ab:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(d == 6) != 0 {
		goto ac
	}
	ab = X
ad:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(d == 7) != 0 {
		goto ae
	}
af:
	ix = m.G1
	if ix == 0 {
		goto ag
	}
	cC = ab
ah:
	iy = m.G1
	if iy == 0 {
		goto ai
	}
	ac = cC
aj:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
	ag = ac
al:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
an:
	jF = m.G1
	if jF == 0 {
		goto ao
	}
	cN = ag
ap:
	jG = m.G1
	if jG == 0 {
		goto aq
	}
	ah = cN
ar:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	al = ah
at:
	kk = m.G1
	if base.B2i32(kk == 0)|base.B2i32(d == 11) != 0 {
		goto au
	}
av:
	kN = m.G1
	if kN == 0 {
		goto aw
	}
	cY = al
ax:
	kO = m.G1
	if kO == 0 {
		goto ay
	}
	am = cY
az:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(d == 12) != 0 {
		goto aA
	}
	aq = am
aB:
	ls = m.G1
	if base.B2i32(ls == 0)|base.B2i32(d == 13) != 0 {
		goto aC
	}
aD:
	lV = m.G1
	if lV == 0 {
		goto aE
	}
	bo = aq
aF:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(d == 14) != 0 {
		goto aG
	}
aH:
	m3 = m.G1
	if m3 == 0 {
		goto aI
	}
	bx = bo
aJ:
	m4 = m.G1
	if m4 == 0 {
		goto aK
	}
	C = bx
aL:
	m6 = m.G1
	if base.B2i32(m6 == 0)|base.B2i32(d == 15) != 0 {
		goto aM
	}
	av = c
aN:
	nI = m.G1
	if base.B2i32(nI == 0)|base.B2i32(d == 16) != 0 {
		goto aO
	}
	bL = C
aP:
	oj = m.G1
	if base.B2i32(oj == 0)|base.B2i32(d == 17) != 0 {
		goto aQ
	}
aR:
	oM = m.G1
	if oM == 0 {
		goto aS
	}
	m.StepsLeft = b
	return
w:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aA)))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	h = dN
	G = dO
	bO = dP
	goto x
a:
	oN = m.G2
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	*(*int32)(unsafe.Add(a, uint32(oO))) = g
	oP = m.G2
	oQ = m.G2
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	*(*int32)(unsafe.Add(a, uint32(oP))) = oR + 4
	oS = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(oS)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = e
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = j
	oT = m.G2
	oU = m.G2
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oV + 12
	m.StepsLeft = b
	return
y:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	d = dW
	goto z
A:
	dY = m.G0
	bP = dY - 16
	m.G0 = bP
	if G != 0 {
		goto aT
	}
	if uint32(h-3) < 4294967287 {
		goto aU
	}
	bQ = 2 - h
aV:
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[6])))
	bR = dZ
aW:
	c = bR
	bS = h + 6
	j = bP
	goto B
aT:
	bR = G
	goto aW
aU:
	bQ = 9
	goto aV
C:
	switch bS {
	case 0:
		cN = h
		goto ap
	case 1:
		cC = h
		goto ah
	case 2:
		cY = h
		goto ax
	case 3:
		cr = h
		goto Z
	case 4:
		cg = h
		goto R
	case 5:
		bo = h
		goto aF
	default:
		bx = h
		goto aJ
	case 7:
	case 8:
		b5 = h
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[8]))
	H = d1
	goto D
E:
	aB = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	aC = H
	k = c
	bU = aB
	bV = aB
aY:
	ec = m.G1
	if ec == 2 {
		goto aZ
	}
	aD = aB
a0:
	ej = m.G1
	if ej == 0 {
		goto a1
	}
	l = bU
	aE = bV
a2:
	em = m.G1
	bX = 0
	if base.B2i32(em == bX)|base.B2i32(aD == bX) != 0 {
		goto a3
	}
	aF = k
a4:
	ep = m.G1
	if ep == 0 {
		goto a5
	}
	J = aF
a6:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(aD == 1) != 0 {
		goto a7
	}
	bY = J
a8:
	et = m.G1
	if et == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	eD = m.G1
	if eD == 1 {
		e = H
		f = c
		g = 0
		goto a
	}
	L = b1
	goto F
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 16
	d7 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(I)))
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aC = d8
	k = eb
	bU = d9
	bV = ea
	goto aY
c:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = b0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aE
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 16
	b1 = 0
	goto b
aZ:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	aD = ei
	goto a0
a1:
	ek = m.G0
	bW = ek - 16
	m.G0 = bW
	m.StepsLeft = b - 1
	el = Fn9840(m, k)
	a = m.M
	b = m.StepsLeft
	l = bW
	aE = el
	goto a2
a3:
	m.StepsLeft = b - 1
	en = Fn7543(m, k, aE)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		bZ = k
		b0 = 0
		goto c
	}
	aF = en
	goto a4
a5:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aF
	J = l + 12
	goto a6
a7:
	aG = 1
	m.StepsLeft = b - 1
	er = Fn6087(m, aG, J, aC)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == aG {
		bZ = J
		b0 = aG
		goto c
	}
	bY = er
	goto a8
a9:
	m.G0 = l + 16
	b1 = bY
	goto b
G:
	eF = m.G1
	if eF == 2 {
		goto ba
	}
	aH = L
bb:
	eM = m.G1
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	b2 = 0
bd:
	if base.B2i32(eM == 0)|base.B2i32(b2 == 0) != 0 {
		goto be
	}
bf:
	eV = m.G1
	if eV == 0 {
		goto bg
	}
bh:
	b4 = 1
	e6 = m.G1
	if e6 == b4 {
		e = L
		f = c
		g = b4
		goto a
	}
	goto H
ba:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aH = eL
	goto bb
bi:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	b3 = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + b3
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aH
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + b3
	goto bh
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	b2 = eT
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4134(m, aH, 6, 10)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bi
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	e9 = *(*int32)(unsafe.Add(a, _consts[9]))
	N = e9
	goto L
M:
	aI = 0
	fb = m.G1
	if fb == 2 {
		goto bj
	}
	aJ = N
	n = c
	b6 = aI
	b7 = aI
bk:
	fk = m.G1
	if fk == 2 {
		goto bl
	}
	aK = aI
bm:
	fr = m.G1
	if fr == 0 {
		goto bn
	}
	o = b6
	aL = b7
bo:
	fu = m.G1
	b9 = 0
	if base.B2i32(fu == b9)|base.B2i32(aK == b9) != 0 {
		goto bp
	}
	aM = n
bq:
	fx = m.G1
	if fx == 0 {
		goto br
	}
	P = aM
bs:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aK == 1) != 0 {
		goto bt
	}
	ca = P
bu:
	fB = m.G1
	if fB == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fL = m.G1
	if fL == 1 {
		e = N
		f = c
		g = 2
		goto a
	}
	R = cd
	goto N
bj:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 16
	ff = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(O)))
	fh = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aJ = fg
	n = fj
	b6 = fh
	b7 = fi
	goto bk
e:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = cc
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cb
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aL
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 16
	cd = 0
	goto d
bl:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aK = fq
	goto bm
bn:
	fs = m.G0
	b8 = fs - 16
	m.G0 = b8
	m.StepsLeft = b - 1
	ft = Fn9840(m, n)
	a = m.M
	b = m.StepsLeft
	o = b8
	aL = ft
	goto bo
bp:
	m.StepsLeft = b - 1
	fv = Fn7543(m, n, aL)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		cb = n
		cc = 0
		goto e
	}
	aM = fv
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aM
	P = o + 12
	goto bs
bt:
	aN = 1
	m.StepsLeft = b - 1
	fz = Fn6087(m, aN, P, aJ)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == aN {
		cb = P
		cc = aN
		goto e
	}
	ca = fz
	goto bu
bv:
	m.G0 = o + 16
	cd = ca
	goto d
O:
	fN = m.G1
	if fN == 2 {
		goto bw
	}
	aO = R
bx:
	fU = m.G1
	fV = m.G1
	if fV == 2 {
		goto by
	}
	ce = 0
bz:
	if base.B2i32(fU == 0)|base.B2i32(ce == 0) != 0 {
		goto bA
	}
bB:
	f3 = m.G1
	if f3 == 0 {
		goto bC
	}
bD:
	ge = m.G1
	if ge == 1 {
		e = R
		f = c
		g = 3
		goto a
	}
	goto P
bw:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	aO = fT
	goto bx
bE:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + cf
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = aO
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + cf
	goto bD
by:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ce = f1
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn4134(m, aO, 6, 10)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto bE
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	gh = *(*int32)(unsafe.Add(a, _consts[10]))
	S = gh
	goto T
U:
	aP = 0
	gj = m.G1
	if gj == 2 {
		goto bF
	}
	aQ = S
	p = c
	ch = aP
	ci = aP
bG:
	gt = m.G1
	if gt == 2 {
		goto bH
	}
	aR = aP
bI:
	gA = m.G1
	if gA == 0 {
		goto bJ
	}
	q = ch
	aS = ci
bK:
	gD = m.G1
	ck = 0
	if base.B2i32(gD == ck)|base.B2i32(aR == ck) != 0 {
		goto bL
	}
	aT = p
bM:
	gG = m.G1
	if gG == 0 {
		goto bN
	}
	U = aT
bO:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aR == 1) != 0 {
		goto bP
	}
	cl = U
bQ:
	gK = m.G1
	if gK == 0 {
		goto bR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gU = m.G1
	if gU == 1 {
		e = S
		f = c
		g = 4
		goto a
	}
	W = co
	goto V
bF:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 16
	gn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(T)))
	gq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aQ = gp
	p = gs
	ch = gq
	ci = gr
	goto bG
g:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = cn
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aQ
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aS
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 16
	co = 0
	goto f
bH:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	aR = gz
	goto bI
bJ:
	gB = m.G0
	cj = gB - 16
	m.G0 = cj
	m.StepsLeft = b - 1
	gC = Fn9840(m, p)
	a = m.M
	b = m.StepsLeft
	q = cj
	aS = gC
	goto bK
bL:
	m.StepsLeft = b - 1
	gE = Fn7543(m, p, aS)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == 1 {
		cm = p
		cn = 0
		goto g
	}
	aT = gE
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aT
	U = q + 12
	goto bO
bP:
	aU = 1
	m.StepsLeft = b - 1
	gI = Fn6087(m, aU, U, aQ)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == aU {
		cm = U
		cn = aU
		goto g
	}
	cl = gI
	goto bQ
bR:
	m.G0 = q + 16
	co = cl
	goto f
W:
	gW = m.G1
	if gW == 2 {
		goto bS
	}
	aV = W
bT:
	g3 = m.G1
	g4 = m.G1
	if g4 == 2 {
		goto bU
	}
	cp = 0
bV:
	if base.B2i32(g3 == 0)|base.B2i32(cp == 0) != 0 {
		goto bW
	}
bX:
	hc = m.G1
	if hc == 0 {
		goto bY
	}
bZ:
	hn = m.G1
	if hn == 1 {
		e = W
		f = c
		g = 5
		goto a
	}
	goto X
bS:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 4
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	aV = g2
	goto bT
b0:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = 0
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	cq = 4
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + cq
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = aV
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + cq
	goto bZ
bU:
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 - 4
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	cp = ha
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn4134(m, aV, 6, 10)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		goto b0
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hq = *(*int32)(unsafe.Add(a, _consts[11]))
	X = hq
	goto ab
ac:
	aW = 0
	hs = m.G1
	if hs == 2 {
		goto b1
	}
	aX = X
	r = c
	cs = aW
	ct = aW
b2:
	hB = m.G1
	if hB == 2 {
		goto b3
	}
	aY = aW
b4:
	hI = m.G1
	if hI == 0 {
		goto b5
	}
	s = cs
	aZ = ct
b6:
	hL = m.G1
	cv = 0
	if base.B2i32(hL == cv)|base.B2i32(aY == cv) != 0 {
		goto b7
	}
	a0 = r
b8:
	hO = m.G1
	if hO == 0 {
		goto b9
	}
	Z = a0
ca:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(aY == 1) != 0 {
		goto cb
	}
	cw = Z
cc:
	hS = m.G1
	if hS == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h2 = m.G1
	if h2 == 1 {
		e = X
		f = c
		g = 6
		goto a
	}
	ab = cz
	goto ad
b1:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 16
	hw = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(Y)))
	hy = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aX = hx
	r = hA
	cs = hy
	ct = hz
	goto b2
i:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = cy
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = cx
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aZ
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	cz = 0
	goto h
b3:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	aY = hH
	goto b4
b5:
	hJ = m.G0
	cu = hJ - 16
	m.G0 = cu
	m.StepsLeft = b - 1
	hK = Fn9840(m, r)
	a = m.M
	b = m.StepsLeft
	s = cu
	aZ = hK
	goto b6
b7:
	m.StepsLeft = b - 1
	hM = Fn7543(m, r, aZ)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		cx = r
		cy = 0
		goto i
	}
	a0 = hM
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = a0
	Z = s + 12
	goto ca
cb:
	a1 = 1
	m.StepsLeft = b - 1
	hQ = Fn6087(m, a1, Z, aX)
	a = m.M
	b = m.StepsLeft
	hR = m.G1
	if hR == a1 {
		cx = Z
		cy = a1
		goto i
	}
	cw = hQ
	goto cc
cd:
	m.G0 = s + 16
	cz = cw
	goto h
ae:
	h4 = m.G1
	if h4 == 2 {
		goto ce
	}
	a2 = ab
cf:
	ib = m.G1
	ic = m.G1
	if ic == 2 {
		goto cg
	}
	cA = 0
ch:
	if base.B2i32(ib == 0)|base.B2i32(cA == 0) != 0 {
		goto ci
	}
cj:
	il = m.G1
	if il == 0 {
		goto ck
	}
cl:
	iw = m.G1
	if iw == 1 {
		e = ab
		f = c
		g = 7
		goto a
	}
	goto af
ce:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	a2 = ia
	goto cf
cm:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	cB = 4
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + cB
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = a2
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + cB
	goto cl
cg:
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig - 4
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	cA = ij
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn4134(m, a2, 6, 10)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cm
	}
	goto cj
ck:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	iz = *(*int32)(unsafe.Add(a, _consts[12]))
	ac = iz
	goto aj
ak:
	a3 = 0
	iB = m.G1
	if iB == 2 {
		goto cn
	}
	a4 = ac
	t = c
	cD = a3
	cE = a3
co:
	iK = m.G1
	if iK == 2 {
		goto cp
	}
	a5 = a3
cq:
	iR = m.G1
	if iR == 0 {
		goto cr
	}
	u = cD
	a6 = cE
cs:
	iU = m.G1
	cG = 0
	if base.B2i32(iU == cG)|base.B2i32(a5 == cG) != 0 {
		goto ct
	}
	a7 = t
cu:
	iX = m.G1
	if iX == 0 {
		goto cv
	}
	ae = a7
cw:
	iY = m.G1
	if base.B2i32(iY == 0)|base.B2i32(a5 == 1) != 0 {
		goto cx
	}
	cH = ae
cy:
	i1 = m.G1
	if i1 == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	jb = m.G1
	if jb == 1 {
		e = ac
		f = c
		g = 8
		goto a
	}
	ag = cK
	goto al
cn:
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE - 16
	iF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iF)))
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	iH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	a4 = iG
	t = iJ
	cD = iH
	cE = iI
	goto co
k:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = cJ
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(af))) = a4
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = a6
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 16
	cK = 0
	goto j
cp:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 4
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	a5 = iQ
	goto cq
cr:
	iS = m.G0
	cF = iS - 16
	m.G0 = cF
	m.StepsLeft = b - 1
	iT = Fn9840(m, t)
	a = m.M
	b = m.StepsLeft
	u = cF
	a6 = iT
	goto cs
ct:
	m.StepsLeft = b - 1
	iV = Fn7543(m, t, a6)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		cI = t
		cJ = 0
		goto k
	}
	a7 = iV
	goto cu
cv:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a7
	ae = u + 12
	goto cw
cx:
	a8 = 1
	m.StepsLeft = b - 1
	iZ = Fn6087(m, a8, ae, a4)
	a = m.M
	b = m.StepsLeft
	i0 = m.G1
	if i0 == a8 {
		cI = ae
		cJ = a8
		goto k
	}
	cH = iZ
	goto cy
cz:
	m.G0 = u + 16
	cK = cH
	goto j
am:
	jd = m.G1
	if jd == 2 {
		goto cA
	}
	a9 = ag
cB:
	jk = m.G1
	jl = m.G1
	if jl == 2 {
		goto cC
	}
	cL = 0
cD:
	if base.B2i32(jk == 0)|base.B2i32(cL == 0) != 0 {
		goto cE
	}
cF:
	jt = m.G1
	if jt == 0 {
		goto cG
	}
cH:
	jE = m.G1
	if jE == 1 {
		e = ag
		f = c
		g = 9
		goto a
	}
	goto an
cA:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	a9 = jj
	goto cB
cI:
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jv))) = 0
	jw = m.G2
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(jw))) = jy + cM
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = a9
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + cM
	goto cH
cC:
	jm = m.G2
	jn = m.G2
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jo - 4
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	cL = jr
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn4134(m, a9, 6, 10)
	a = m.M
	b = m.StepsLeft
	js = m.G1
	if js == 1 {
		goto cI
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	jH = *(*int32)(unsafe.Add(a, _consts[7]))
	ah = jH
	goto ar
as:
	ba = 0
	jJ = m.G1
	if jJ == 2 {
		goto cJ
	}
	bb = ah
	v = c
	cO = ba
	cP = ba
cK:
	jS = m.G1
	if jS == 2 {
		goto cL
	}
	bc = ba
cM:
	jZ = m.G1
	if jZ == 0 {
		goto cN
	}
	w = cO
	bd = cP
cO:
	j2 = m.G1
	cR = 0
	if base.B2i32(j2 == cR)|base.B2i32(bc == cR) != 0 {
		goto cP
	}
	be = v
cQ:
	j5 = m.G1
	if j5 == 0 {
		goto cR
	}
	aj = be
cS:
	j6 = m.G1
	if base.B2i32(j6 == 0)|base.B2i32(bc == 1) != 0 {
		goto cT
	}
	cS = aj
cU:
	j9 = m.G1
	if j9 == 0 {
		goto cV
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kj = m.G1
	if kj == 1 {
		e = ah
		f = c
		g = 10
		goto a
	}
	al = cV
	goto at
cJ:
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 16
	jN = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(ai)))
	jP = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	jR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bb = jO
	v = jR
	cO = jP
	cP = jQ
	goto cK
m:
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = cU
	kc = m.G2
	kd = m.G2
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = ke + 4
	kf = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bb
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bd
	kg = m.G2
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = ki + 16
	cV = 0
	goto l
cL:
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV - 4
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	bc = jY
	goto cM
cN:
	j0 = m.G0
	cQ = j0 - 16
	m.G0 = cQ
	m.StepsLeft = b - 1
	j1 = Fn9840(m, v)
	a = m.M
	b = m.StepsLeft
	w = cQ
	bd = j1
	goto cO
cP:
	m.StepsLeft = b - 1
	j3 = Fn7543(m, v, bd)
	a = m.M
	b = m.StepsLeft
	j4 = m.G1
	if j4 == 1 {
		cT = v
		cU = 0
		goto m
	}
	be = j3
	goto cQ
cR:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = be
	aj = w + 12
	goto cS
cT:
	bf = 1
	m.StepsLeft = b - 1
	j7 = Fn6087(m, bf, aj, bb)
	a = m.M
	b = m.StepsLeft
	j8 = m.G1
	if j8 == bf {
		cT = aj
		cU = bf
		goto m
	}
	cS = j7
	goto cU
cV:
	m.G0 = w + 16
	cV = cS
	goto l
au:
	kl = m.G1
	if kl == 2 {
		goto cW
	}
	bg = al
cX:
	ks = m.G1
	kt = m.G1
	if kt == 2 {
		goto cY
	}
	cW = 0
cZ:
	if base.B2i32(ks == 0)|base.B2i32(cW == 0) != 0 {
		goto c0
	}
c1:
	kB = m.G1
	if kB == 0 {
		goto c2
	}
c3:
	kM = m.G1
	if kM == 1 {
		e = al
		f = c
		g = 11
		goto a
	}
	goto av
cW:
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko - 4
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	bg = kr
	goto cX
c4:
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = 0
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	cX = 4
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + cX
	kH = m.G2
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	*(*int32)(unsafe.Add(a, uint32(kI))) = bg
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL + cX
	goto c3
cY:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 4
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	cW = kz
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn4134(m, bg, 6, 10)
	a = m.M
	b = m.StepsLeft
	kA = m.G1
	if kA == 1 {
		goto c4
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	kP = *(*int32)(unsafe.Add(a, _consts[13]))
	am = kP
	goto az
aA:
	bh = 0
	kR = m.G1
	if kR == 2 {
		goto c5
	}
	bi = am
	x = c
	cZ = bh
	c0 = bh
c6:
	k0 = m.G1
	if k0 == 2 {
		goto c7
	}
	bj = bh
c8:
	k7 = m.G1
	if k7 == 0 {
		goto c9
	}
	y = cZ
	bk = c0
da:
	la = m.G1
	c2 = 0
	if base.B2i32(la == c2)|base.B2i32(bj == c2) != 0 {
		goto db
	}
	bl = x
dc:
	ld = m.G1
	if ld == 0 {
		goto dd
	}
	ao = bl
de:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(bj == 1) != 0 {
		goto df
	}
	c3 = ao
dg:
	lh = m.G1
	if lh == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	lr = m.G1
	if lr == 1 {
		e = am
		f = c
		g = 12
		goto a
	}
	aq = c6
	goto aB
c5:
	kS = m.G2
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kU - 16
	kV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = *(*int32)(unsafe.Add(a, uint32(an)))
	kX = *(*int32)(unsafe.Add(a, uint32(an)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(an)+12))
	kZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bi = kW
	x = kZ
	cZ = kX
	c0 = kY
	goto c6
o:
	li = m.G2
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = c5
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 4
	ln = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bi
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bk
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 16
	c6 = 0
	goto n
c7:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	bj = k6
	goto c8
c9:
	k8 = m.G0
	c1 = k8 - 16
	m.G0 = c1
	m.StepsLeft = b - 1
	k9 = Fn9840(m, x)
	a = m.M
	b = m.StepsLeft
	y = c1
	bk = k9
	goto da
db:
	m.StepsLeft = b - 1
	lb = Fn7543(m, x, bk)
	a = m.M
	b = m.StepsLeft
	lc = m.G1
	if lc == 1 {
		c4 = x
		c5 = 0
		goto o
	}
	bl = lb
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bl
	ao = y + 12
	goto de
df:
	bm = 1
	m.StepsLeft = b - 1
	lf = Fn6087(m, bm, ao, bi)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == bm {
		c4 = ao
		c5 = bm
		goto o
	}
	c3 = lf
	goto dg
dh:
	m.G0 = y + 16
	c6 = c3
	goto n
aC:
	lt = m.G1
	if lt == 2 {
		goto di
	}
	bn = aq
dj:
	lA = m.G1
	lB = m.G1
	if lB == 2 {
		goto dk
	}
	c7 = 0
dl:
	if base.B2i32(lA == 0)|base.B2i32(c7 == 0) != 0 {
		goto dm
	}
dn:
	lJ = m.G1
	if lJ == 0 {
		goto do
	}
dp:
	lU = m.G1
	if lU == 1 {
		e = aq
		f = c
		g = 13
		goto a
	}
	goto aD
di:
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw - 4
	lx = m.G2
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	bn = lz
	goto dj
dq:
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lL))) = 0
	lM = m.G2
	lN = m.G2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	c8 = 4
	*(*int32)(unsafe.Add(a, uint32(lM))) = lO + c8
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lQ))) = bn
	lR = m.G2
	lS = m.G2
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lT + c8
	goto dp
dk:
	lC = m.G2
	lD = m.G2
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	*(*int32)(unsafe.Add(a, uint32(lC))) = lE - 4
	lF = m.G2
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	c7 = lH
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn4134(m, bn, 6, 10)
	a = m.M
	b = m.StepsLeft
	lI = m.G1
	if lI == 1 {
		goto dq
	}
	goto dn
do:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	ar = 0
	lX = m.G1
	if lX == 2 {
		goto dr
	}
	as = c
ds:
	l6 = m.G1
	if l6 == 2 {
		goto dt
	}
	bp = ar
du:
	md = m.G1
	c9 = 0
	if base.B2i32(md == c9)|base.B2i32(bp == c9) != 0 {
		goto dv
	}
	bw = as
dw:
	mP = m.G1
	if base.B2i32(mP == 0)|base.B2i32(bp == 1) != 0 {
		goto dx
	}
dy:
	mR = m.G1
	if mR == 0 {
		goto dz
	}
dA:
	m2 = m.G1
	if m2 == 1 {
		e = bo
		f = c
		g = 14
		goto a
	}
	goto aH
dr:
	lY = m.G2
	lZ = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l2 - 4
	l3 = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	as = l5
	goto ds
p:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = dl
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + dm
	mX = m.G2
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = dk
	mZ = m.G2
	m0 = m.G2
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	*(*int32)(unsafe.Add(a, uint32(mZ))) = m1 + dm
	goto dA
dt:
	l7 = m.G2
	l8 = m.G2
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l9 - 4
	ma = m.G2
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	bp = mc
	goto du
dv:
	me = m.G1
	if me == 2 {
		goto dB
	}
	z = as
	da = ar
	db = ar
dC:
	mm = m.G1
	if mm == 2 {
		goto dD
	}
	br = ar
dE:
	mt = m.G1
	if mt == 0 {
		goto dF
	}
	A = da
	B = db
dG:
	mx = m.G1
	if mx == 0 {
		goto dH
	}
	bt = z
dI:
	my = m.G1
	dd = 0
	if base.B2i32(my == dd)|base.B2i32(br == dd) != 0 {
		goto dJ
	}
dK:
	mA = m.G1
	if mA == 0 {
		goto dL
	}
	bu = bt
dM:
	mB = m.G1
	if base.B2i32(mB == 0)|base.B2i32(br == 1) != 0 {
		goto dN
	}
	df = B
dO:
	mE = m.G1
	if mE == 0 {
		goto dP
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	mO = m.G1
	if mO == 1 {
		dk = as
		dl = 0
		goto p
	}
	bw = di
	goto dw
dB:
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh - 12
	mi = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(mi)))
	mj = *(*int32)(unsafe.Add(a, uint32(bq)))
	mk = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ml = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	z = mj
	da = ml
	db = mk
	goto dC
r:
	mF = m.G2
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = dh
	mH = m.G2
	mI = m.G2
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	*(*int32)(unsafe.Add(a, uint32(mH))) = mJ + 4
	mK = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(mK)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = dg
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = A
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN + 12
	di = 0
	goto q
dD:
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp - 4
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr)))
	br = ms
	goto dE
dF:
	mu = m.G0
	dc = mu - 16
	m.G0 = dc
	mv = 18890484
	mw = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, _consts[14])) = 0
	A = dc
	B = mw
	goto dG
dH:
	if B != 0 {
		bu = z
		goto dM
	}
	if z != 0 {
		goto dQ
	}
	bs = 17013876
dR:
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	bt = bs
	goto dI
dQ:
	bs = z
	goto dR
dJ:
	m.StepsLeft = b - 1
	Fn4013(m, 16952056, A)
	a = m.M
	b = m.StepsLeft
	mz = m.G1
	if mz == 1 {
		dg = bt
		dh = 0
		goto r
	}
	goto dK
dL:
	base.Wasm_trap_unreachable()
	for {
	}
dN:
	m.StepsLeft = b - 1
	mC = Fn4092(m, B, bu)
	a = m.M
	b = m.StepsLeft
	de = 1
	mD = m.G1
	if mD == de {
		dg = bu
		dh = de
		goto r
	}
	df = mC
	goto dO
dP:
	m.G0 = A + 16
	di = df
	goto q
dx:
	m.StepsLeft = b - 1
	Fn4122(m, bw)
	a = m.M
	b = m.StepsLeft
	dj = 1
	mQ = m.G1
	if mQ == dj {
		dk = bw
		dl = dj
		goto p
	}
	goto dy
dz:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(j))) = bx
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	m5 = *(*int32)(unsafe.Add(a, _consts[15]))
	C = m5
	goto aL
aM:
	at = 0
	m7 = m.G1
	if m7 == 2 {
		goto dS
	}
	by = 16818917
	au = j
	dn = at
	bz = at
	do = at
dT:
	nh = m.G1
	if nh == 2 {
		goto dU
	}
	bA = at
dV:
	no = m.G1
	if no == 0 {
		goto dW
	}
	bC = dn
	bD = do
dX:
	np = m.G1
	dq = 0
	if base.B2i32(np == dq)|base.B2i32(bA == dq) != 0 {
		goto dY
	}
	i = bC
dZ:
	ns = m.G1
	if ns == 0 {
		goto d0
	}
	bE = bz
d1:
	nv = m.G1
	if base.B2i32(nv == 0)|base.B2i32(bA == 1) != 0 {
		goto d2
	}
d3:
	nx = m.G1
	if nx == 0 {
		goto d4
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	nH = m.G1
	if nH == 1 {
		e = C
		f = c
		g = 15
		goto a
	}
	av = dx
	goto aN
dS:
	m8 = m.G2
	m9 = m.G2
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	*(*int32)(unsafe.Add(a, uint32(m8))) = na - 20
	nb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(nb)))
	nc = *(*int32)(unsafe.Add(a, uint32(D)))
	nd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(D)+12))
	nf = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ng = *(*int32)(unsafe.Add(a, uint32(D)+4))
	by = nc
	au = ng
	dn = nd
	bz = ne
	do = nf
	goto dT
t:
	ny = m.G2
	nz = *(*int32)(unsafe.Add(a, uint32(ny)))
	*(*int32)(unsafe.Add(a, uint32(nz))) = dw
	nA = m.G2
	nB = m.G2
	nC = *(*int32)(unsafe.Add(a, uint32(nB)))
	*(*int32)(unsafe.Add(a, uint32(nA))) = nC + 4
	nD = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = du
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = bD
	nE = m.G2
	nF = m.G2
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(nE))) = nG + 20
	dx = 0
	goto s
dU:
	ni = m.G2
	nj = m.G2
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = nk - 4
	nl = m.G2
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	bA = nn
	goto dV
dW:
	dp = m.G0
	bB = dp - 16
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = au
	bC = dp
	bD = bB
	goto dX
dY:
	m.StepsLeft = b - 1
	nq = Fn7558(m, 120)
	a = m.M
	b = m.StepsLeft
	nr = m.G1
	if nr == 1 {
		du = bC
		dv = bz
		dw = 0
		goto t
	}
	i = nq
	goto dZ
d0:
	dr = i + 16
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if nt&32 != 0 {
		goto d5
	}
	ds = dr
d6:
	bE = ds
	goto d1
d5:
	nu = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = nu
	goto d6
d2:
	m.StepsLeft = b - 1
	Fn7445(m, i, bE, by, au)
	a = m.M
	b = m.StepsLeft
	dt = 1
	nw = m.G1
	if nw == dt {
		du = i
		dv = bE
		dw = dt
		goto t
	}
	goto d3
d4:
	m.G0 = bD + 16
	dx = i
	goto s
aO:
	dy = 0
	nJ = m.G1
	if nJ == 2 {
		goto d7
	}
	bG = C
	bH = av
	dz = dy
d8:
	nR = m.G1
	if nR == 2 {
		goto d9
	}
	bI = dy
ea:
	nY = m.G1
	if nY == 0 {
		goto eb
	}
	aw = bH
	ax = dz
ec:
	n1 = m.G1
	dA = 0
	if base.B2i32(n1 == dA)|base.B2i32(bI == dA) != 0 {
		goto ed
	}
	dB = aw
ee:
	n4 = m.G1
	if n4 != 0 {
		goto ef
	}
	ay = ax + 8
eg:
	n5 = m.G1
	if base.B2i32(n5 == 0)|base.B2i32(bI == 1) != 0 {
		goto eh
	}
	dC = ay
ei:
	n8 = m.G1
	if n8 == 0 {
		goto ej
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	oi = m.G1
	if oi == 1 {
		e = C
		f = av
		g = 16
		goto a
	}
	bL = dF
	goto aP
d7:
	nK = m.G2
	nL = m.G2
	nM = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nK))) = nM - 12
	nN = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(nN)))
	nO = *(*int32)(unsafe.Add(a, uint32(bF)))
	nP = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	nQ = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = nO
	bH = nQ
	dz = nP
	goto d8
v:
	n9 = m.G2
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	*(*int32)(unsafe.Add(a, uint32(oa))) = dE
	ob = m.G2
	oc = m.G2
	od = *(*int32)(unsafe.Add(a, uint32(oc)))
	*(*int32)(unsafe.Add(a, uint32(ob))) = od + 4
	oe = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(oe)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bG
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dD
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = ax
	of = m.G2
	og = m.G2
	oh = *(*int32)(unsafe.Add(a, uint32(og)))
	*(*int32)(unsafe.Add(a, uint32(of))) = oh + 12
	dF = 0
	goto u
d9:
	nS = m.G2
	nT = m.G2
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	*(*int32)(unsafe.Add(a, uint32(nS))) = nU - 4
	nV = m.G2
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	bI = nX
	goto ea
eb:
	nZ = m.G0
	F = nZ - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = bH
	n0 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n0
	aw = F + 8
	ax = F
	goto ec
ed:
	m.StepsLeft = b - 1
	n2 = Fn7606(m, aw)
	a = m.M
	b = m.StepsLeft
	n3 = m.G1
	if n3 == 1 {
		dD = aw
		dE = 0
		goto v
	}
	dB = n2
	goto ee
ef:
	ay = dB
	goto eg
eh:
	bJ = 1
	m.StepsLeft = b - 1
	n6 = Fn6087(m, bJ, ay, bG)
	a = m.M
	b = m.StepsLeft
	n7 = m.G1
	if n7 == bJ {
		dD = ay
		dE = bJ
		goto v
	}
	dC = n6
	goto ei
ej:
	m.G0 = ax + 16
	dF = dC
	goto u
aQ:
	ok = m.G1
	if ok == 2 {
		goto ek
	}
	bM = bL
el:
	or = m.G1
	os = m.G1
	if os == 2 {
		goto em
	}
	dG = 0
en:
	if base.B2i32(or == 0)|base.B2i32(dG == 0) != 0 {
		goto eo
	}
ep:
	oA = m.G1
	if oA == 0 {
		goto eq
	}
er:
	oL = m.G1
	if oL == 1 {
		e = bL
		f = av
		g = 17
		goto a
	}
	goto aR
ek:
	ol = m.G2
	om = m.G2
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	*(*int32)(unsafe.Add(a, uint32(ol))) = on - 4
	oo = m.G2
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	bM = oq
	goto el
es:
	oB = m.G2
	oC = *(*int32)(unsafe.Add(a, uint32(oB)))
	*(*int32)(unsafe.Add(a, uint32(oC))) = 0
	oD = m.G2
	oE = m.G2
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	dH = 4
	*(*int32)(unsafe.Add(a, uint32(oD))) = oF + dH
	oG = m.G2
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	*(*int32)(unsafe.Add(a, uint32(oH))) = bM
	oI = m.G2
	oJ = m.G2
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	*(*int32)(unsafe.Add(a, uint32(oI))) = oK + dH
	goto er
em:
	ot = m.G2
	ou = m.G2
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	*(*int32)(unsafe.Add(a, uint32(ot))) = ov - 4
	ow = m.G2
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	dG = oy
	goto en
eo:
	m.StepsLeft = b - 1
	Fn4134(m, bM, 6, 10)
	a = m.M
	b = m.StepsLeft
	oz = m.G1
	if oz == 1 {
		goto es
	}
	goto ep
eq:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1782(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, c, i, aK, aL, j, O, ah, ai, k, z, bM, bN, bO, bP, bQ int32
	var bR, bS, h, bT, aM, P, Q, bU, aN, aj, bV, aO, bW, bX, bY, ak int32
	var R, A, aP, al, S, am, aQ, T, bZ, b0, b1, aR, an, U, aS, aT int32
	var aU, b2, b3, aV, ao, V, ap, aq, ar, aW, as, W, b4, b5, b6, aX int32
	var X, B, Y, Z, aY, aZ, a0, a1, a2, a3, a4, b7, b8, a5, aa, at int32
	var au, av, aw, g, ax, ay, b9, az, a6, a7, a8, ab, C, a9, ba, ac int32
	var aA, D, ca, cb, bb, l, E, cc, cd, F, ce, bc, cf, cg, ch, bd int32
	var ci, be, bf, bg, bh, G, ad, cj, bi, ae, bj, bk, bl, bm, ck, bn int32
	var aB, n, H, I, J, K, L, cl, cm, cn, bo, af, N, co, bp, cp int32
	var cq, cr, ag, cs, aC, bq, br, aD, ct, aE, bs, aF, aG, cu, cv, bt int32
	var bu, cw, bv, aH, aI, cx, cy, cz, aJ, cA, cB, o, p, q, r, s int32
	var t, u, v, w, x, y, cC, cD, cE, cF, cG, cH, e, cI, cJ, cK int32
	var bw, cL int64
	f = 0
	bx = m.G1
	if bx == 2 {
		goto d
	}
	c = l0
	i = l1
	aK = f
	aL = f
	j = f
	O = f
	ah = f
	ai = f
	k = f
	z = f
e:
	bM = m.G1
	if bM == 2 {
		goto f
	}
	h = f
g:
	bT = m.G1
	if bT == 0 {
		goto h
	}
	P = aK
	Q = aL
i:
	bU = m.G1
	if Q != 0 {
		goto j
	}
	aN = 1
k:
	aj = 0
	bV = m.G1
	if base.B2i32(bV == aj)|base.B2i32(h == aj) != 0 {
		goto l
	}
	aO = aj
m:
	if aO != 0 {
		goto n
	}
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	aa = P
	at = Q
	au = j
	av = O
	aw = ah
	g = ai
	ax = k
	ay = z
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	a6 = aa
	a7 = av
	a8 = ax
	ab = ay
s:
	C = a6
	a9 = at
	ba = au
	ac = a7
	aA = aw
	D = a8
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = m.G1
	if ca == 0 {
		goto u
	}
	l = a9
	E = ba
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	F = aA
x:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
z:
	cg = m.G1
	if cg == 0 {
		goto A
	}
	be = l
	bf = F
	bg = D
B:
	bh = be
	G = bf
	ad = bg
C:
	cj = m.G1
	if cj == 0 {
		goto D
	}
	bk = C
	bl = bh
	bm = ac
E:
	ck = m.G1
	if ck != 0 {
		goto F
	}
	bn = base.B2i32(ad == 0)
G:
	aB = bk
	n = bn
	H = E
	I = bm
	J = G
	K = ad
	L = ab
H:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
J:
	cn = m.G1
	if cn == 0 {
		goto K
	}
	af = i
	N = aB
L:
	co = m.G1
	if af != 0 {
		goto M
	}
	bp = 1
N:
	if bp != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr != 0 {
		goto Q
	}
	ag = base.B2i32(g == 0)
R:
	cs = m.G1
	if cs == 0 {
		goto S
	}
	aF = ag
	aG = N
T:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 4) != 0 {
		goto U
	}
V:
	bt = aF
	bu = aG
W:
	cw = m.G1
	if cw == 0 {
		goto X
	}
	aH = bt
	aI = bu
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	aJ = c
aa:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
b:
	m.StepsLeft = b
	return
d:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c = bC
	i = bD
	aK = bE
	aL = bF
	j = bL
	O = bG
	ah = bH
	ai = bI
	k = bJ
	z = bK
	goto e
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = y
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 40
	m.StepsLeft = b
	return
f:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	h = bS
	goto g
h:
	aM = *(*int32)(unsafe.Add(a, _consts[17]))
	P = aM
	Q = base.B2i32(aM == 0)
	goto i
j:
	aN = bU
	goto k
l:
	aO = aN
	goto m
n:
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = c
		p = i
		q = P
		r = Q
		s = j
		t = O
		u = ah
		v = ai
		w = k
		x = z
		y = 0
		goto a
	}
	goto o
p:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if bY == 0 {
		goto ac
	}
	aY = j
	aZ = O
	a0 = k
	a1 = z
ad:
	a2 = 1
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if b7&a2 != 0 {
		goto ae
	}
	a5 = a3
af:
	aa = base.B2i32(a4 <= a3)
	at = a2
	au = aY
	av = aZ
	aw = a4
	g = a5
	ax = a0
	ay = a1
	goto q
ac:
	ak = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if R <= 0 {
		X = j
		B = ak
		Y = k
		Z = z
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aP = 0
	if R != 1 {
		goto ag
	}
	aq = j
	ar = ak
	aW = aP
	as = k
ah:
	W = *(*int32)(unsafe.Add(a, uint32(A+aW<<4)+4))
	if W == 0 {
		X = aq
		B = ar
		Y = as
		Z = A
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = b5
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+9)))
	if b6 != 0 {
		goto ai
	}
	aX = ar
aj:
	X = aq
	B = aX
	Y = as
	Z = A
c:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(B)
	aY = X
	aZ = B
	a0 = Y
	a1 = Z
	goto ad
ag:
	al = R & 2147483646
	S = A + 20
	am = ak
	aQ = aP
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(S-16)))
	if T != 0 {
		goto al
	}
	an = am
am:
	U = *(*int32)(unsafe.Add(a, uint32(S)))
	aS = 0
	aT = base.B2i32(U == aS)
	if aT == aS {
		goto an
	}
	ao = aT
	V = an
ao:
	ap = aQ + 2
	if al != ap {
		S = S + 32
		am = V
		aQ = ap
		goto ak
	}
	if R&1 == 0 {
		X = ao
		B = V
		Y = al
		Z = A
		goto c
	}
	aq = ao
	ar = V
	aW = ap
	as = al
	goto ah
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = b0
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+9)))
	if b1 != 0 {
		goto ap
	}
	aR = am
aq:
	an = aR
	goto am
ap:
	aR = 0
	goto aq
an:
	aU = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = b2
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+9)))
	if b3 != 0 {
		goto ar
	}
	aV = an
as:
	ao = aU
	V = aV
	goto ao
ar:
	aV = 0
	goto as
ai:
	aX = 0
	goto aj
ae:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+201)))
	a5 = base.B2i32(b8 == 0)
	goto af
r:
	if aa != 0 {
		aB = aa
		n = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		goto H
	}
	az = 0
	a6 = 4
	a7 = az
	a8 = az
	ab = base.B2i32(g == az)
	goto s
u:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(cb+C)))
	l = bb
	E = base.B2i32(bb == 0)
	goto v
w:
	if E != 0 {
		bh = l
		G = aA
		ad = D
		goto C
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	F = cd
	goto x
y:
	m.StepsLeft = b - 1
	Fn1779(m, l, i, ab)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cf = m.G1
	if cf == bc {
		o = c
		p = i
		q = C
		r = l
		s = E
		t = ac
		u = F
		v = g
		w = D
		x = ab
		y = bc
		goto a
	}
	goto z
A:
	ch = base.B2i32(F == 2)
	if F == 2 {
		goto at
	}
	bd = D
au:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+20))
	be = ch
	bf = ci
	bg = bd
	goto B
at:
	bd = 1
	goto au
D:
	bi = C + 16
	ae = ac + 1
	bj = base.B2i32(ae < G)
	if ae < G {
		C = bi
		a9 = bj
		ba = E
		ac = ae
		aA = G
		D = ad
		goto t
	}
	bk = bi
	bl = bj
	bm = ae
	goto E
F:
	bn = bl
	goto G
I:
	m.StepsLeft = b - 1
	Fn1890(m, c, 68)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		o = c
		p = i
		q = aB
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 2
		goto a
	}
	goto J
K:
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	af = base.B2i32(bo == 0)
	N = bo
	goto L
M:
	bp = co
	goto N
O:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 3) != 0 {
		goto av
	}
aw:
	goto P
av:
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module))(m)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		o = c
		p = af
		q = N
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 3
		goto a
	}
	goto aw
Q:
	ag = af
	goto R
S:
	if ag != 0 {
		bt = ag
		bu = N
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = 0
	br = base.B2i32(aC == bq)
	if br == bq {
		goto ax
	}
	bs = aC
ay:
	aF = br
	aG = bs
	goto T
ax:
	aD = aC
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = 1
	*(*uint8)(unsafe.Add(a, uint32(aD)+152)) = uint8(ct)
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if aE != 0 {
		aD = aE
		goto az
	}
	bs = aE
	goto ay
U:
	m.StepsLeft = b - 1
	Fn1751(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		o = c
		p = aF
		q = aG
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 4
		goto a
	}
	goto V
X:
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = bw
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = bw
	cL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cL & -8590458881
	bv = *(*int32)(unsafe.Add(a, uint32(c)+264))
	aH = base.B2i32(bv == 0)
	aI = bv
	goto Y
Z:
	if aH != 0 {
		goto b
	}
	if n != 0 {
		goto aA
	}
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+260))
	aJ = cz
	goto aa
aA:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+81)))
	if cy != 0 {
		goto b
	}
	goto aB
ab:
	m.StepsLeft = b - 1
	m.T0[aI].(func(*base.Module, int32))(m, aJ)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		o = aJ
		p = aH
		q = aI
		r = n
		s = H
		t = I
		u = J
		v = g
		w = K
		x = L
		y = 5
		goto a
	}
	goto b
	goto b
}
func Fn1834(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	a := m.M
	var h, l, ap, aq, ar, d, A, n, B, as, C, D, q, at, E, F int32
	var r, au, G, s, av, H, I, t, aw, J, K, u, ax, L, v, ay int32
	var N, O, P, w, az, Q, e, f, aA, aB, j, aC, x, o, R, y int32
	var S, c, z, T, U, V, W, X, Y, Z, aa, ab, aD, ac, i, ad int32
	var k, p, ae, af, ag, ah, ai, aj, ak, al, am, an, b, ao int64
	h = 0
	k = 0
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 45 {
		goto e
	}
	switch l - 43 {
	case 0:
		goto f
	default:
		x = l0
		o = l
		ae = k
	case 5:
		goto g
	}
h:
	if uint32((o-58)&255) < 246 {
		i = h
		goto c
	}
	if o&255 == 48 {
		goto i
	}
	c = x
	z = o
j:
	if 10 <= uint32((z-48)&255) {
		b = k
		goto a
	}
	af = base.I64_extend_i32_u(z) & 15
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if 9 < uint32((T-48)&255) {
		b = af
		goto a
	}
	ag = af*10 + base.I64_extend_i32_u(T)&15
	U = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if 9 < uint32((U-48)&255) {
		b = ag
		goto a
	}
	ah = ag*10 + base.I64_extend_i32_u(U)&15
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if 9 < uint32((V-48)&255) {
		b = ah
		goto a
	}
	ai = ah*10 + base.I64_extend_i32_u(V)&15
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if 9 < uint32((W-48)&255) {
		b = ai
		goto a
	}
	aj = ai*10 + base.I64_extend_i32_u(W)&15
	X = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if 9 < uint32((X-48)&255) {
		b = aj
		goto a
	}
	ak = aj*10 + base.I64_extend_i32_u(X)&15
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if 9 < uint32((Y-48)&255) {
		b = ak
		goto a
	}
	al = ak*10 + base.I64_extend_i32_u(Y)&15
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if 9 < uint32((Z-48)&255) {
		b = al
		goto a
	}
	am = al*10 + base.I64_extend_i32_u(Z)&15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if 9 < uint32((aa-48)&255) {
		b = am
		goto a
	}
	an = am*10 + base.I64_extend_i32_u(aa)&15
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if 9 < uint32((ab-48)&255) {
		b = an
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	if uint32((aD-48)&255) < 10 {
		i = h
		goto c
	}
	b = an*10 + base.I64_extend_i32_u(ab)&15
a:
	if 2147483647 < b+ae {
		i = h
		goto c
	}
	if l == 45 {
		goto k
	}
	ao = b
l:
	ac = base.I32_wrap_i64(ao)
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	i = 1
c:
	m.StepsLeft = g
	return i
d:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	x = j
	o = aC
	ae = p
	goto h
e:
	j = l0 + 1
	p = -1
	goto d
f:
	j = l0 + 1
	p = k
	goto d
g:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap|32 != 120 {
		j = l0
		p = k
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[19]))))
	if ar&8 == 0 {
		j = l0
		p = k
		goto d
	}
	d = l0
n:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	A = d + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if n == 48 {
		d = A
		goto n
	}
	B = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))))
	if as&8 == B {
		e = B
		f = h
		goto b
	}
	C = 1
	D = (int32(uint32(base.I32_extend8_s(n<<(uint(C)%32)))>>7)&9 + n) & 15
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[19]))))
	if at&8 == 0 {
		e = D
		f = C
		goto b
	}
	E = 4
	F = (int32(uint32(base.I32_extend8_s(q<<1))>>7)&9+q)&15 | D<<(uint(E)%32)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[19]))))
	if au&8 == 0 {
		goto o
	}
	G = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | F<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[19]))))
	if av&8 == 0 {
		e = G
		f = 3
		goto b
	}
	H = 4
	I = (int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15 | G<<(uint(H)%32)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[19]))))
	if aw&8 == 0 {
		e = I
		f = H
		goto b
	}
	J = 7
	K = (int32(uint32(base.I32_extend8_s(t<<1))>>(uint(J)%32))&9+t)&15 | I<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))))
	if ax&8 == 0 {
		goto p
	}
	L = (int32(uint32(base.I32_extend8_s(u<<1))>>7)&9+u)&15 | K<<4
	ad = 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+ad))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[19]))))
	if ay&ad == 0 {
		e = L
		f = 6
		goto b
	}
	N = 7
	O = 9
	P = (int32(uint32(base.I32_extend8_s(v<<1))>>(uint(N)%32))&O+v)&15 | L<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[19]))))
	if az&8 == 0 {
		e = P
		f = N
		goto b
	}
	Q = P << 4
	if Q < 0 {
		i = h
		goto c
	}
	e = Q | (int32(uint32(base.I32_extend8_s(w<<1))>>7)&9+w)&15
	f = 8
b:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A+f+1))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[19]))))
	if aB&8 == 0 {
		ac = e
		goto m
	}
	i = h
	goto c
o:
	e = F
	f = 2
	goto b
p:
	e = K
	f = 5
	goto b
i:
	R = x
q:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	y = R + 1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if S == 48 {
		R = y
		goto q
	}
	c = y
	z = S
	goto j
k:
	ao = 0 - b
	goto l
}
func Fn2205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var H, c, d, g, x, e, I, J, ao, K, L, ap, aq, n, ar, N int32
	var i, O, f, h, j, as, P, Q, R, y, z, A, S, T, o, B int32
	var U, C, V, k, l, D, W, X, Y, Z, aa, ab, at, ac, ad, p int32
	var ae, q, r, s, E, af, ag, ah, F, au, av, ai, t, aj, u, v int32
	var w, G, ak, al, am, an int32
	H = 0
	if 2 <= uint32(l1) {
		goto h
	}
	Q = l1
	R = H
i:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return Q + R
j:
	if uint32(d) <= 5 {
		goto k
	}
	p = c + 2
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	q = 1
	r = 7
	s = 9
	E = 15
	af = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	F = (int32(uint32(base.I32_extend8_s(ae<<(uint(q)%32)))>>(uint(r)%32))&s+ae)&E<<8 | (int32(uint32(base.I32_extend8_s(af<<(uint(q)%32)))>>(uint(r)%32))&s+af)&E<<12 | (int32(uint32(base.I32_extend8_s(ag<<(uint(q)%32)))>>(uint(r)%32))&s+ag)<<4&240 | (int32(uint32(base.I32_extend8_s(ah<<(uint(q)%32)))>>(uint(r)%32))&s+ah)&E
	if uint32(d) < 12 {
		goto c
	}
	if F&64512 != 55296 {
		goto c
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	if au != 92 {
		goto c
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if av != 117 {
		goto c
	}
	ai = 8
	t = c + ai
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	u = 1
	v = 7
	w = 9
	G = 15
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	an = (int32(uint32(base.I32_extend8_s(aj<<(uint(u)%32)))>>(uint(v)%32))&w+aj)&G<<(uint(ai)%32) | (int32(uint32(base.I32_extend8_s(ak<<(uint(u)%32)))>>(uint(v)%32))&w+ak)&G<<12 | (int32(uint32(base.I32_extend8_s(al<<(uint(u)%32)))>>(uint(v)%32))&w+al)<<4&240 | (int32(uint32(base.I32_extend8_s(am<<(uint(u)%32)))>>(uint(v)%32))&w+am)&G
	if an&64512 != 56320 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = F<<10&1047552 | an&1023 + 65536
	m.StepsLeft = b
	return g + 12
a:
	m.StepsLeft = b
	return g + 2
l:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 8
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 10
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 13
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 9
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	goto a
r:
	if d != 2 {
		goto s
	}
	ad = 0
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ad
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	goto a
v:
	if uint32(d) <= 3 {
		goto w
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	X = 1
	Y = 7
	Z = 9
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(l2))) = ((int32(uint32(base.I32_extend8_s(W<<(uint(X)%32)))>>(uint(Y)%32))&Z+W)&15 | (int32(uint32(base.I32_extend8_s(aa<<(uint(X)%32)))>>(uint(Y)%32))&Z+aa)<<(uint(ab)%32)) & 255
	m.StepsLeft = b
	return g + ab
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	goto a
x:
	y = 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if uint32(z) < 192 {
		k = z
		l = y
		goto d
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[20]))))
	if h < 2 {
		k = A
		l = y
		goto d
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if S&192 != 128 {
		k = A
		l = y
		goto d
	}
	T = 4
	if T <= h {
		goto y
	}
	o = h
z:
	B = S&63 | A<<6
	if h == 2 {
		k = B
		l = o
		goto d
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if U&192 != 128 {
		goto A
	}
	C = U&63 | B<<6
	if h == 3 {
		k = C
		l = o
		goto d
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j)+3)))
	if V&192 != 128 {
		goto B
	}
	k = V&63 | C<<6
	l = o
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	D = l
g:
	m.StepsLeft = b
	return g + (D + f)
h:
	c = l0
	d = l1
	g = H
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch x - 10 {
	case 0, 3:
		goto D
	case 1, 2, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 83, 84, 85, 86, 87, 89, 90, 91, 93, 94, 95, 96, 97, 98, 99, 101, 102, 103, 105, 109:
		goto f
	case 24, 29, 37, 82:
		goto u
	case 38:
		goto r
	case 88:
		goto l
	case 92:
		goto m
	case 100:
		goto n
	case 104:
		goto o
	case 106:
		goto p
	case 107:
		goto j
	case 108:
		goto q
	case 110:
		goto v
	default:
	}
	if x != 226 {
		goto f
	}
D:
	e = 0
	I = 1
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = c + e
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if ao != 92 {
		f = e
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c+I))))
	switch K - 10 {
	case 0:
		goto F
	case 1, 2:
		f = e
		goto b
	case 3:
		goto G
	default:
	}
	if K != 226 {
		f = e
		goto b
	}
	L = e + 3
	if uint32(d) <= uint32(L) {
		f = e
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J+2))))
	if ap != 128 {
		f = e
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	if aq&254 != 168 {
		f = e
		goto b
	}
	i = e + 4
e:
	O = i + 1
	if uint32(O) < uint32(d) {
		e = i
		I = O
		goto E
	}
	f = i
b:
	if f == 0 {
		goto H
	}
	if d == f {
		goto I
	}
	h = d - f
	j = c + f
	as = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if as != 92 {
		goto x
	}
	P = f + g
	if 2 <= uint32(h) {
		c = j
		d = h
		g = P
		goto C
	}
	Q = h
	R = P
	goto i
G:
	n = e + 2
	if uint32(d) <= uint32(n) {
		goto J
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c+n))))
	if ar == 10 {
		goto K
	}
	N = n
L:
	i = N
	goto e
F:
	i = e + 2
	goto e
J:
	i = n
	goto e
K:
	N = e + 3
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return d + g
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b
	return d + g
y:
	o = T
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(l2))) = B
	D = 2
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(l2))) = C
	D = 3
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return d + g
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((at-48)&255) < 10 {
		goto M
	}
	ac = 0
N:
	ad = ac
	goto t
M:
	ac = 629145
	goto N
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 629145
	m.StepsLeft = b
	return d + g
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	m.StepsLeft = b
	return g + 6
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bR, bS, bT, bU, bV, g, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, aM, w, x, K, aN, aO, aP, aQ, aR, aS, aT, aU, b8 int32
	var b9, ca, cb, cc, cd, ce, B, cf, ae, cg, ch, af, aV, ci, aW, aX int32
	var aY, ag, ah, y, n, aZ, a0, a1, L, a2, a3, cj, ck, a4, a5, a6 int32
	var r, C, D, N, O, cl, a7, cm, a8, ai, cn, co, t, cp, a9, ba int32
	var cq, aj, ak, cr, bb, cs, ct, al, am, bc, cu, bd, o, P, k, cv int32
	var be, c, an, bf, bg, cw, bh, cx, bi, bj, ao, z, cy, cz, bk, u int32
	var cA, bl, bm, ap, cB, bn, bo, bp, e, i, j, d, cC, cD, Q, cE int32
	var bq, cF, cG, cH, cI, cJ, aq, cK, cL, cM, R, E, ar, cN, cO, cP int32
	var cQ, cR, cS, cT, as, cU, br, cV, cW, p, cX, cY, bs, cZ, c0, c1 int32
	var c2, bt, bu, c3, c4, c5, c6, c7, c8, at, c9, da, db, au, dc, av int32
	var dd, v, de, aw, bv, bw, df, S, ax, dg, ay, dh, di, dj, dk, dl int32
	var F, dm, dn, do, dp, q, f, G, bx, dq, dr, ds, dt, du, dv, dw int32
	var T, dx, by, dy, s, bz, dz, dA, dB, dC, dD, bA, dE, dF, A, dG int32
	var bB, dH, bC, dI, dJ, dK, U, bD, dL, dM, dN, az, aA, dO, bE, H int32
	var dP, bF, aB, aC, aD, aE, dQ, dR, dS, dT, dU, dV, I, dW, dX, dY int32
	var aF, dZ, bG, V, bH, W, d0, X, aG, bI, d1, aH, bJ, bK, aI, bL int32
	var d2, bM, bN, aJ, bO, d3, aK, bP, d4, J, d5, Y, Z, aa, ab, ac int32
	var ad, d6, d7, d8, d9, ea, eb, h, ec, ed, ee int32
	var ef, bQ, aL int64
	l = 0
	bR = m.G1
	if bR == 2 {
		goto n
	}
	aM = l0
	w = l1
	x = l2
	K = l3
	aN = l
	aO = l
	aP = l
	aQ = l
	aR = l
	aS = l
	aT = l
	aU = l
o:
	b8 = m.G1
	if b8 == 2 {
		goto p
	}
	B = l
q:
	cf = m.G1
	if cf != 0 {
		goto r
	}
	ae = base.B2i32(x == 0)
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	aW = ae
	aX = aO
	aY = aQ
	ag = aR
	ah = aS
u:
	y = aM
	n = w
	aZ = aW
	a0 = aX
	a1 = aP
	L = aY
	a2 = aT
	a3 = aU
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = m.G1
	if cj == 0 {
		goto w
	}
	r = aZ
	C = a0
	D = a1
	N = a2
	O = a3
x:
	cl = m.G1
	if D != 0 {
		goto y
	}
	a7 = 1
z:
	if a7 != 0 {
		goto A
	}
	al = y
	am = C
	bc = D
B:
	cu = m.G1
	if cu == 0 {
		goto C
	}
	o = al
	P = am
	k = bc
D:
	cv = m.G1
	if cv == 0 {
		goto E
	}
	bo = r
	bp = P
F:
	e = o
	i = bo
	j = bp
	d = k
a:
	cC = m.G1
	if cC == 0 {
		goto G
	}
	Q = n
H:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(B == 2) != 0 {
		goto I
	}
	av = Q
J:
	dd = m.G1
	if dd == 0 {
		V = av
		bH = i
		W = j
		goto K
	}
	v = av
L:
	de = m.G1
	if de == 0 {
		goto M
	}
	S = i
	ax = j
N:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(B == 3) != 0 {
		goto O
	}
	bG = v
P:
	V = bG
	bH = S
	W = ax
K:
	d0 = m.G1
	if d0 == 0 {
		goto Q
	}
	X = V
	aG = bH
	bI = W
R:
	d1 = m.G1
	if d1 == 0 {
		goto S
	}
	bK = bI
T:
	aI = X
	bL = bK
U:
	d2 = m.G1
	if d2 == 0 {
		goto V
	}
	bN = bL
W:
	aJ = aI
	bO = bN
X:
	d3 = m.G1
	if d3 == 0 {
		goto Y
	}
Z:
	J = aJ
b:
	d5 = m.G1
	if d5 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 48
	bV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aM = bW
	w = b7
	x = bX
	K = bY
	aN = bZ
	aO = b0
	aP = b1
	aQ = b2
	aR = b4
	aS = b3
	aT = b5
	aU = b6
	goto o
c:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = ad
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = O
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 48
	m.StepsLeft = b
	return 0
p:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	B = ce
	goto q
r:
	ae = aN
	goto s
t:
	if ae != 0 {
		J = w
		goto b
	}
	if w != 0 {
		goto ab
	}
	af = 0
ac:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	ci = base.B2i32(aV <= 0)
	if aV <= 0 {
		J = w
		goto b
	}
	aW = af
	aX = ci
	aY = 0
	ag = af << 4
	ah = x + 8
	goto u
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	af = ch
	goto ac
w:
	ck = *(*int32)(unsafe.Add(a, uint32(y)))
	a4 = L << 4
	a5 = ah + a4
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	r = ck
	C = a6
	D = base.B2i32(a6 == 0)
	N = a4
	O = a5
	goto x
y:
	a7 = cl
	goto z
A:
	cm = m.G1
	a8 = 0
	if base.B2i32(cm == a8)|base.B2i32(B == a8) != 0 {
		goto ad
	}
	t = D
ae:
	cp = m.G1
	if cp == 0 {
		goto af
	}
	aj = y
	ak = C
ag:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(B == 1) != 0 {
		goto ah
	}
ai:
	ct = m.G1
	if ct == 0 {
		goto aj
	}
	al = aj
	am = ak
	bc = t
	goto B
ad:
	ai = 0
	m.StepsLeft = b - 1
	cn = Fn2311(m, r, C, ai, ai)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		Y = y
		Z = n
		aa = r
		ab = C
		ac = D
		ad = ai
		goto c
	}
	t = cn
	goto ae
af:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	ba = base.B2i32(a9 == 0)
	if a9 == 0 {
		o = y
		P = ba
		k = t
		goto D
	}
	cq = base.B2i32(t == 0)
	if t == 0 {
		J = n
		goto b
	}
	aj = cq
	ak = ba
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn1664(m, r, t)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cs = m.G1
	if cs == bb {
		Y = aj
		Z = n
		aa = r
		ab = ak
		ac = t
		ad = bb
		goto c
	}
	goto ai
aj:
	m.StepsLeft = b
	return n
C:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if bd != 0 {
		J = n
		goto b
	}
	e = al
	i = bd
	j = am
	d = 0
	goto a
E:
	be = base.B2i32(K == 0)
	if K == 0 {
		e = o
		i = be
		j = P
		d = k
		goto a
	}
	if k == 0 {
		goto ak
	}
	c = k
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if an&532480 == 0 {
		goto h
	}
	bf = 0
	bg = base.B2i32(an&524288 == bf)
	if bg == bf {
		goto am
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cx = base.B2i32(bh != 114)
	if bh != 114 {
		goto h
	}
	bi = cx
	bj = c + 12
an:
	ao = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ao != 0 {
		c = ao
		goto al
	}
	e = o
	i = ao
	j = bi
	d = k
	goto a
ak:
	e = o
	i = be
	j = P
	d = 0
	goto a
h:
	z = c
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	if cy&8 != 0 {
		goto i
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	switch cz - 173 {
	case 0:
		goto ap
	case 1:
		bm = z
		goto j
	default:
		e = o
		i = c
		j = z
		d = k
		goto a
	}
am:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = bg
	bj = cw + 8
	goto an
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	cB = 122
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cB)
	bn = an & -805308417
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bn
	bo = c
	bp = bn
	goto F
aq:
	e = o
	i = c
	j = ap
	d = k
	goto a
j:
	ap = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	if ap != 0 {
		z = ap
		goto ao
	}
	goto aq
ap:
	bk = z
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	if u == 0 {
		e = o
		i = c
		j = u
		d = k
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+5)))
	if cA&8 != 0 {
		goto i
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bl == 173 {
		bk = u
		goto ar
	}
	if bl != 174 {
		e = o
		i = c
		j = u
		d = k
		goto a
	}
	bm = u
	goto j
G:
	if n != 0 {
		v = n
		goto L
	}
	cD = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = cD
	goto H
I:
	bq = 0
	cF = m.G1
	if cF == 2 {
		goto as
	}
	R = Q
	E = d
	ar = bq
at:
	cN = m.G1
	if cN == 2 {
		goto au
	}
	as = bq
av:
	cU = m.G1
	br = 0
	if base.B2i32(cU == br)|base.B2i32(as == br) != 0 {
		goto aw
	}
	p = ar
ax:
	cX = m.G1
	if cX == 0 {
		goto ay
	}
az:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(as == 1) != 0 {
		goto aA
	}
aB:
	c0 = m.G1
	if c0 == 0 {
		goto aC
	}
aD:
	c1 = m.G1
	if c1 == 0 {
		goto aE
	}
k:
	c2 = m.G1
	if c2 == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dc = m.G1
	if dc == 1 {
		Y = e
		Z = Q
		aa = i
		ab = j
		ac = d
		ad = 2
		goto c
	}
	av = au
	goto J
as:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 12
	cJ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aq)))
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	R = cK
	E = cM
	ar = cL
	goto at
l:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bu
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bt
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	au = 0
	goto d
au:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	as = cT
	goto av
aw:
	m.StepsLeft = b - 1
	cV = Fn1684(m, R, 72)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		bt = ar
		bu = 0
		goto l
	}
	p = cV
	goto ax
ay:
	if p != 0 {
		goto aD
	}
	if E == 0 {
		goto k
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1664(m, R, E)
	a = m.M
	b = m.StepsLeft
	bs = 1
	cZ = m.G1
	if cZ == bs {
		bt = p
		bu = bs
		goto l
	}
	goto aB
aC:
	au = p
	goto d
aE:
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = E
	goto k
aF:
	au = p
	goto d
M:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bw = base.B2i32(aw < bv)
	if aw < bv {
		X = v
		aG = aw
		bI = bw
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(e)))
	S = df
	ax = bw
	goto N
O:
	ay = 0
	dh = m.G1
	if dh == 2 {
		goto aG
	}
	q = S
	f = v
	G = d
	bx = ay
	bQ = 0
aH:
	dq = m.G1
	if dq == 2 {
		goto aI
	}
	T = ay
aJ:
	dx = m.G1
	if dx == 0 {
		goto aK
	}
	s = bx
	bz = ay
aL:
	dz = m.G1
	if dz == 0 {
		goto aM
	}
	aL = bQ
aN:
	dD = m.G1
	bA = 0
	if base.B2i32(dD == bA)|base.B2i32(T == bA) != 0 {
		goto aO
	}
	A = s
aP:
	dG = m.G1
	if A != 0 {
		goto aQ
	}
	bB = 1
aR:
	if bB == 0 {
		H = A
		goto aS
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(T == 1) != 0 {
		goto aT
	}
aU:
	dJ = m.G1
	dK = m.G1
	if dK != 0 {
		goto aV
	}
	U = base.B2i32(G == 0)
aW:
	if U != 0 {
		goto aX
	}
	bD = 1
aY:
	if bD != 0 {
		goto aZ
	}
a0:
	dN = m.G1
	if dN == 0 {
		goto a1
	}
	az = U
	aA = A
m:
	dO = m.G1
	if dO != 0 {
		goto a2
	}
	bE = az
a3:
	H = bE
aS:
	dP = m.G1
	if dP == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dZ = m.G1
	if dZ == 1 {
		Y = e
		Z = v
		aa = S
		ab = ax
		ac = d
		ad = 3
		goto c
	}
	bG = aF
	goto P
aG:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 24
	dl = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(F)))
	dn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	do = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ef = *(*int64)(unsafe.Add(a, uint32(F)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	q = dm
	f = dp
	G = dn
	bx = do
	bQ = ef
	goto aH
f:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aE
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aD
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = aL
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 24
	aF = 0
	goto e
aI:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	T = dw
	goto aJ
aK:
	by = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = by << 1
	dy = *(*int32)(unsafe.Add(a, uint32(q)+380))
	s = by<<5 | 8
	bz = base.B2i32(uint32(dy) <= uint32(f))
	goto aL
aM:
	if bz != 0 {
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)+372))
	if uint32(dA) <= uint32(f) {
		goto a5
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)+376))
	if uint32(f) < uint32(dB) {
		goto g
	}
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(q)+334)))
	if uint32(s) <= uint32(dC) {
		az = f
		aA = s
		goto m
	}
g:
	aL = base.I64_extend_i32_u(s)
	goto aN
a5:
	if 129 <= uint32(s) {
		goto g
	}
	az = f
	aA = s
	goto m
aO:
	m.StepsLeft = b - 1
	dE = Fn1685(m, q, f, aL)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aC = f
		aD = s
		aE = 0
		goto f
	}
	A = dE
	goto aP
aQ:
	bB = dG
	goto aR
aT:
	m.StepsLeft = b - 1
	Fn1864(m, q, f)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dI = m.G1
	if dI == bC {
		aC = f
		aD = A
		aE = bC
		goto f
	}
	goto aU
aV:
	U = f
	goto aW
aX:
	bD = dJ
	goto aY
aZ:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(T == 2) != 0 {
		goto a6
	}
a7:
	goto a0
a6:
	m.StepsLeft = b - 1
	Fn1664(m, q, G)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		aC = U
		aD = A
		aE = 2
		goto f
	}
	goto a7
a1:
	aF = 0
	goto e
a2:
	bE = aA
	goto a3
a4:
	bF = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = bF + 1
	aB = H + bF<<4
	*(*int32)(unsafe.Add(a, uint32(aB+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(aB+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB+8))) = G
	aF = H
	goto e
Q:
	if V != 0 {
		aI = V
		bL = W
		goto U
	}
	aJ = 0
	bO = W
	goto X
S:
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
	aH = aG<<4 + X
	*(*int32)(unsafe.Add(a, uint32(aH+20))) = 0
	bJ = aH + 12
	*(*int64)(unsafe.Add(a, uint32(bJ))) = 0
	*(*int32)(unsafe.Add(a, uint32(aH+8))) = d
	bK = bJ
	goto T
V:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	*(*uint8)(unsafe.Add(a, uint32(N+(aI+ag)+16))) = uint8(bM)
	bN = bM
	goto W
Y:
	aK = L + 1
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	d4 = base.B2i32(aK < bP)
	if aK < bP {
		y = e
		n = aJ
		aZ = d4
		a0 = bO
		a1 = d
		L = aK
		a2 = N
		a3 = O
		goto v
	}
	goto Z
aa:
	m.StepsLeft = b
	return J
}
func Fn2706(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, bT, bU, bV, bW, bX, n, bY, bZ, b0, b1, b2, b3, f, aU, c int32
	var aV, az, g, b4, b5, b6, b7, b8, b9, ca, r, cb, aW, cc, ai, aj int32
	var cd, aX, ce, aY, aA, cf, cg, ch, ci, cj, ak, ck, cl, cm, cn, al int32
	var s, aZ, a0, co, cp, cq, cr, cs, ct, cu, aB, cv, cw, am, d, cx int32
	var cy, an, cz, a1, cA, a2, cB, cC, cD, cE, cF, a3, aC, cG, cH, S int32
	var cI, a4, cJ, cK, a5, cL, a6, cM, cN, a7, cO, a8, a9, aD, cP, cQ int32
	var cR, cS, ba, bb, bc, cT, cU, cV, cW, cX, cY, ao, cZ, c0, c1, ap int32
	var c2, aE, c3, aF, c4, c5, bd, j, c6, aG, c7, be, T, U, c8, c9 int32
	var bf, da, db, dc, bg, aH, dd, de, aq, df, h, k, aI, dg, dh, bh int32
	var V, di, dj, dk, dl, bi, bj, t, C, W, dm, dn, do, dp, bk, bl int32
	var bm, aJ, dq, aK, dr, aL, bn, ar, X, Y, ds, bo, bp, bq, as, at int32
	var dt, du, Z, dv, dw, dx, aa, dy, dz, br, dA, dB, dC, dD, dE, bs int32
	var dF, dG, D, aM, dH, dI, dJ, dK, dL, dM, dN, aN, dO, dP, bt, dQ int32
	var ab, bu, bv, dR, bw, dS, dT, dU, dV, dW, aO, dX, bx, dY, i, aP int32
	var dZ, d0, d1, d2, by, d3, bz, aQ, d4, bA, d5, d6, bB, bC, ac, d7 int32
	var bD, bE, bF, bG, d8, d9, ea, eb, ec, ed, bH, ee, ef, eg, eh, ei int32
	var u, v, w, x, ej, ek, aR, el, bI, em, en, E, F, G, H, I int32
	var J, K, eo, ep, eq, er, es, et, o, eu, ev, ew int32
	var bJ, ex, ey, l, e, L, ez, eA, bK, p, au, bL, N, ad, ae, af float64
	var av, aw, y, z, O, P float64
	var eB, aS, bM, ax, bN, q, eC, eD, bO, Q, aT, bP, bQ, ay, bR, A int64
	var ag, eE, bS, B, R int64
	_, _ = dl, em
	ah = 0
	bJ = float64(0)
	bT = m.G1
	if bT == 2 {
		goto m
	}
	f = l0
	aU = l1
	c = l2
	aV = ah
	az = ah
	g = ah
	l = bJ
	e = bJ
	aS = 0
n:
	b4 = m.G1
	if b4 == 2 {
		goto o
	}
	r = ah
p:
	cb = m.G1
	if cb == 0 {
		goto q
	}
	ai = aU
	aj = aV
r:
	cd = m.G1
	if ai != 0 {
		goto s
	}
	aX = 1
t:
	if aX != 0 {
		goto u
	}
	aF = aj
v:
	c4 = m.G1
	if c4 == 0 {
		goto w
	}
	bd = aF
x:
	j = bd
y:
	c6 = m.G1
	if c6 != 0 {
		goto z
	}
	aG = base.B2i32(j == 0)
A:
	c7 = m.G1
	if c7 == 0 {
		goto B
	}
	T = aG
	U = az
	ax = aS
C:
	c8 = m.G1
	if c8|U == 0 {
		goto D
	}
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
F:
	db = m.G1
	if db != 0 {
		goto G
	}
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(T)+16)))
	bg = dc & 63
H:
	q = ax
	aH = bg
I:
	dd = m.G1
	if dd == 0 {
		goto J
	}
	aq = aH
K:
	df = m.G1
	if df == 0 {
		goto L
	}
	t = aq
	C = U
	W = g
M:
	dm = m.G1
	if dm == 0 {
		goto N
	}
O:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(r == 2) != 0 {
		goto P
	}
	bK = l
Q:
	Q = q
	p = bK
g:
	dp = m.G1
	if dp == 0 {
		goto R
	}
	aJ = t
	au = p
	aT = Q
h:
	dq = m.G1
	if dq != 0 {
		goto S
	}
	bP = base.I64_trunc_sat_f64_s(au)
	bQ = bP
	bL = base.F64_convert_i64_s(bP)
T:
	aK = aJ
	N = au
	ay = bQ
	ad = bL
i:
	dr = m.G1
	if dr != 0 {
		goto U
	}
	aL = base.F64_ne(N, ad)
	if aL != 0 {
		u = aL
		v = c
		w = C
		x = W
		y = N
		z = ad
		B = ay
		goto a
	}
	bn = aL
	bR = base.I64_trunc_sat_f64_s(N)
V:
	ar = bn
	X = C
	Y = W
	ae = N
	af = ad
	A = bR
f:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	bp = ar
X:
	bq = bp
	as = X
	at = Y
	av = ae
	aw = af
	ag = A
Y:
	dt = m.G1
	if dt == 0 {
		goto Z
	}
	Z = bq
aa:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(r == 3) != 0 {
		goto ab
	}
	aa = c
ac:
	dy = m.G1
	if dy == 0 {
		goto ad
	}
ae:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(r == 4) != 0 {
		goto af
	}
ag:
	ei = m.G1
	if ei == 0 {
		goto ah
	}
	u = Z
	v = aa
	w = as
	x = at
	y = av
	z = aw
	B = ag
a:
	ej = m.G1
	if ej == 0 {
		goto ai
	}
	aR = f
aj:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(r == 5) != 0 {
		goto ak
	}
d:
	m.StepsLeft = b
	return
m:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 48
	bX = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ex = *(*float64)(unsafe.Add(a, uint32(n)+12))
	eB = *(*int64)(unsafe.Add(a, uint32(n)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(n)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	ey = *(*float64)(unsafe.Add(a, uint32(n)+40))
	b3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = bY
	aU = b3
	c = bZ
	aV = b0
	az = b1
	g = b2
	l = ex
	e = ey
	aS = eB
	goto n
b:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = K
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = G
	*(*float64)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(o)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = J
	*(*float64)(unsafe.Add(a, uint32(o)+40)) = P
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 48
	m.StepsLeft = b
	return
o:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	r = ca
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = int32(*(*int16)(unsafe.Add(a, uint32(aW)+16)))
	ai = base.B2i32(cc < 0)
	aj = aW
	goto r
s:
	aX = cd
	goto t
u:
	ce = m.G1
	aY = 0
	if base.B2i32(ce == aY)|base.B2i32(r == aY) != 0 {
		goto al
	}
	aE = aj
am:
	c3 = m.G1
	if c3 == 0 {
		j = aE
		goto y
	}
	aF = aE
	goto v
al:
	aA = 0
	cf = m.G1
	if cf == 2 {
		goto an
	}
	al = f
	s = 16
	aZ = aA
	a0 = aA
ao:
	co = m.G1
	if co == 2 {
		goto ap
	}
	aB = aA
aq:
	cv = m.G1
	if cv == 0 {
		goto ar
	}
	am = aZ
	d = a0
as:
	cx = m.G1
	if cx == 0 {
		goto at
	}
	an = al
au:
	cz = m.G1
	if an != 0 {
		goto av
	}
	a1 = 1
aw:
	if a1 != 0 {
		goto ax
	}
ay:
	cD = m.G1
	if cD == 0 {
		goto az
	}
j:
	cF = m.G1
	if cF == 0 {
		goto aA
	}
	aC = an
aB:
	cG = m.G1
	if cG == 0 {
		goto aC
	}
	S = am
aD:
	cI = m.G1
	if S != 0 {
		goto aE
	}
	a4 = 1
aF:
	if a4 != 0 {
		goto aG
	}
	a7 = S
aH:
	cO = m.G1
	if cO == 0 {
		goto aI
	}
	a9 = a7
aJ:
	aD = a9
aK:
	cP = m.G1
	if cP == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c2 = m.G1
	if c2 == 1 {
		E = f
		F = ai
		G = c
		H = aj
		I = az
		J = g
		O = l
		P = e
		R = aS
		K = 0
		goto b
	}
	aE = ap
	goto am
an:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(ak)))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = ck
	s = cl
	aZ = cn
	a0 = cm
	goto ao
k:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = bc
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = ba
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bb
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 16
	ap = 0
	goto e
ap:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aB = cu
	goto aq
ar:
	cw = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = base.B2i32(0 < s)
	d = cw
	goto as
at:
	if am != 0 {
		aC = al
		goto aB
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	an = base.B2i32(cy&144 == 0)
	goto au
av:
	a1 = cz
	goto aw
ax:
	cA = m.G1
	a2 = 0
	if base.B2i32(cA == a2)|base.B2i32(aB == a2) != 0 {
		goto aM
	}
aN:
	cC = m.G1
	if cC == 0 {
		goto j
	}
	goto ay
aM:
	m.StepsLeft = b - 1
	Fn1730(m, d)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		ba = an
		bb = am
		bc = 0
		goto k
	}
	goto aN
az:
	cE = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cE)
	goto j
aA:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	ap = a3
	goto e
aC:
	cH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = base.B2i32(s <= cH)
	goto aD
aE:
	a4 = cI
	goto aF
aG:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(aB == 1) != 0 {
		goto aO
	}
	a6 = S
aP:
	cM = m.G1
	if cM == 0 {
		goto aQ
	}
	a7 = a6
	goto aH
aO:
	m.StepsLeft = b - 1
	cK = Fn1726(m, d, s, 0)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cL = m.G1
	if cL == a5 {
		ba = aC
		bb = S
		bc = a5
		goto k
	}
	a6 = cK
	goto aP
aQ:
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = cN
	goto aK
aI:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	a9 = a8
	goto aJ
aL:
	cQ = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cQ)
	cR = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	if aD == 0 {
		goto aR
	}
	if s != 0 {
		goto aS
	}
aT:
	cS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = cS
	goto e
aR:
	ap = 0
	goto e
aS:
	base.MemoryFill(m, aD, int32(0), s)
	goto aT
w:
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	bd = c5
	goto x
z:
	aG = ai
	goto A
B:
	if aG != 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = int64(*(*uint16)(unsafe.Add(a, uint32(be)+16)))
	T = be
	U = base.B2i32(int64(1)<<(uint(bM)%64)&1125899907104772 != 0)
	ax = bM
	goto C
D:
	bN = ax & 63
	q = bN
	aH = base.I32_wrap_i64(bN)
	goto I
E:
	m.StepsLeft = b - 1
	Fn1836(m, T, 0)
	a = m.M
	b = m.StepsLeft
	bf = 1
	da = m.G1
	if da == bf {
		E = f
		F = T
		G = c
		H = j
		I = U
		J = g
		O = l
		P = e
		R = ax
		K = bf
		goto b
	}
	goto F
G:
	bg = T
	goto H
J:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[21]))))
	aq = de - 1
	goto K
L:
	switch aq {
	case 0:
		goto aU
	case 1:
	default:
		u = aq
		v = c
		w = U
		x = g
		y = l
		z = e
		B = q
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(bi)+16)))
	t = bi
	C = bj
	W = base.B2i32(bj&8 == 0)
	goto M
aU:
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	if k&36 != 0 {
		goto aV
	}
	if k&8 != 0 {
		goto aW
	}
	if k&18 == 0 {
		u = h
		v = c
		w = k
		x = g
		y = l
		z = e
		B = q
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dg == 0 {
		u = h
		v = c
		w = k
		x = g
		y = l
		z = e
		B = q
		goto a
	}
	dh = m.G0
	bh = 16
	V = dh - bh
	m.G0 = V
	*(*int64)(unsafe.Add(a, uint32(V)+8)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	m.StepsLeft = b - 1
	dl = Fn1838(m, di, V+8, dj, dk)
	a = m.M
	b = m.StepsLeft
	eD = *(*int64)(unsafe.Add(a, uint32(V)+8))
	m.G0 = V + bh
	ar = h
	X = k
	Y = g
	ae = l
	af = e
	A = eD
	goto f
aV:
	eC = *(*int64)(unsafe.Add(a, uint32(h)))
	ar = h
	X = k
	Y = g
	ae = l
	af = e
	A = eC
	goto f
aW:
	L = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(L, float64(-9.223372036854775e+18)) != 0 {
		u = h
		v = c
		w = k
		x = g
		y = L
		z = e
		B = q
		goto a
	}
	aI = base.F64_gt(L, float64(9.223372036854775e+18))
	if aI != 0 {
		bq = aI
		as = k
		at = g
		av = L
		aw = e
		ag = 9223372036854775807
		goto Y
	}
	ar = aI
	X = k
	Y = g
	ae = L
	af = e
	A = base.I64_trunc_sat_f64_s(L)
	goto f
N:
	if W == 0 {
		goto aX
	}
	if C&36 != 0 {
		goto aY
	}
	if C&18 == 0 {
		goto aZ
	}
	goto O
aX:
	ez = *(*float64)(unsafe.Add(a, uint32(t)))
	Q = q
	p = ez
	goto g
aY:
	bO = *(*int64)(unsafe.Add(a, uint32(t)))
	Q = bO
	p = base.F64_convert_i64_s(bO)
	goto g
aZ:
	aJ = t
	au = float64(0)
	aT = q
	goto h
P:
	m.StepsLeft = b - 1
	eA = Fn1676(m, t)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		E = f
		F = t
		G = c
		H = j
		I = C
		J = W
		O = l
		P = e
		R = q
		K = 2
		goto b
	}
	bK = eA
	goto Q
R:
	bk = 0
	bl = base.B2i32(base.F64_lt(p, float64(-9.223372036854775e+18)) == bk)
	if bl == bk {
		aK = bl
		N = p
		ay = Q
		ad = float64(-9.223372036854776e+18)
		goto i
	}
	bm = base.B2i32(base.F64_gt(p, float64(9.223372036854775e+18)) == 0)
	if base.F64_gt(p, float64(9.223372036854775e+18)) == 0 {
		aJ = bm
		au = p
		aT = Q
		goto h
	}
	aK = bm
	N = p
	ay = Q
	ad = float64(9.223372036854776e+18)
	goto i
S:
	bQ = aT
	bL = e
	goto T
U:
	bn = aK
	bR = ay
	goto V
W:
	bo = base.B2i32(A <= 0)
	if A <= 0 {
		u = bo
		v = c
		w = X
		x = Y
		y = ae
		z = af
		B = A
		goto a
	}
	bp = bo
	goto X
Z:
	eE = *(*int64)(unsafe.Add(a, uint32(j)))
	bS = eE + 1
	*(*int64)(unsafe.Add(a, uint32(j))) = bS
	if ag != bS {
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	Z = du
	goto aa
ab:
	m.StepsLeft = b - 1
	dw = Fn1797(m, Z)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		E = f
		F = Z
		G = c
		H = j
		I = as
		J = at
		O = av
		P = aw
		R = ag
		K = 3
		goto b
	}
	aa = dw
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	if aa != 0 {
		goto d
	}
	goto ae
af:
	br = 0
	dA = m.G1
	if dA == 2 {
		goto a0
	}
	D = f
	aM = br
a1:
	dH = m.G1
	if dH == 2 {
		goto a2
	}
	aN = br
a3:
	dO = m.G1
	dP = m.G1
	if dP != 0 {
		goto a4
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+17)))
	ab = bt
	bu = base.B2i32(dQ&144 == 0)
a5:
	if bu != 0 {
		goto a6
	}
	bv = 1
a7:
	if bv != 0 {
		goto a8
	}
a9:
	dV = m.G1
	if dV == 0 {
		goto ba
	}
bb:
	aO = ab
bc:
	dX = m.G1
	if dX == 0 {
		goto bd
	}
	i = D
	aP = aO
be:
	dZ = m.G1
	if dZ == 0 {
		goto bf
	}
	aQ = aP
bg:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aN == 1) != 0 {
		goto bh
	}
bi:
	d6 = m.G1
	if d6 == 0 {
		goto bj
	}
c:
	eh = m.G1
	if eh == 1 {
		E = f
		F = Z
		G = aa
		H = j
		I = as
		J = at
		O = av
		P = aw
		R = ag
		K = 4
		goto b
	}
	goto ag
a0:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bs)))
	dG = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	D = dF
	aM = dG
	goto a1
l:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bG
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bE
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = bF
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	goto c
a2:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aN = dN
	goto a3
a4:
	ab = aM
	bu = aM
	goto a5
a6:
	bv = dO
	goto a7
a8:
	dR = m.G1
	bw = 0
	if base.B2i32(dR == bw)|base.B2i32(aN == bw) != 0 {
		goto bk
	}
bl:
	dT = m.G1
	if dT == 0 {
		goto bm
	}
	goto a9
bk:
	m.StepsLeft = b - 1
	Fn1730(m, ab)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bE = D
		bF = ab
		bG = 0
		goto l
	}
	goto bl
bm:
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	aO = dU
	goto bc
ba:
	dW = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+16)) = uint16(dW)
	goto bb
bd:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = 7
	bx = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+83)))
	i = bx
	aP = dY
	goto be
bf:
	if aP != 0 {
		goto c
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if d0 != 0 {
		goto c
	}
	d1 = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(d1)
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < d2 {
		goto bn
	}
bo:
	by = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(by)
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = d3 + 1
	bz = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if bz == by {
		goto c
	}
	aQ = bz
	goto bg
bn:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto bo
bh:
	m.StepsLeft = b - 1
	Fn1725(m, aQ, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	d5 = m.G1
	if d5 == bA {
		bE = i
		bF = aQ
		bG = bA
		goto l
	}
	goto bi
bj:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = 7
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+164))
	if bC == 0 {
		goto c
	}
	ac = bC
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 7
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+40))
	*(*int32)(unsafe.Add(a, uint32(ac)+40)) = d7 + 1
	bD = *(*int32)(unsafe.Add(a, uint32(ac)+164))
	if bD != 0 {
		ac = bD
		goto bp
	}
	goto c
ah:
	m.StepsLeft = b
	return
ai:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	ek = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = ek
	goto aj
ak:
	bI = 1
	m.StepsLeft = b - 1
	em = Fn1729(m, aR, 16829422, -1, bI, -1)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bI {
		E = aR
		F = u
		G = v
		H = j
		I = w
		J = x
		O = y
		P = z
		R = B
		K = 5
		goto b
	}
	goto d
	goto d
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, a6, a7, a8, a9, ba, z, bb, bc, bd, be, bf, bg, bh, c, R int32
	var D, at, au, av, af, bi, bj, bk, bl, bm, bn, bo, f, bp, bq, aw int32
	var br, H, S, I, bs, ax, ay, bt, bu, d, bv, g, bw, J, bx, T int32
	var az, aA, U, A, V, by, aB, aC, bz, ag, ah, ai, aj, bA, ak, bB int32
	var bC, aD, al, h, x, bD, bE, E, bF, bG, bH, bI, e, bJ, B, bK int32
	var bL, W, bM, aE, bN, bO, aF, bP, bQ, X, bR, bS, Y, bT, bU, bV int32
	var am, bW, bX, aG, bY, bZ, aH, aI, aJ, aK, Z, b0, b1, K, b2, b3 int32
	var b4, L, aa, b5, aL, b6, b7, b8, b9, ca, aM, cb, cc, F, an, cd int32
	var ce, cf, cg, ch, ci, cj, ao, ck, cl, aN, cm, N, aO, aP, cn, aQ int32
	var co, cp, cq, cr, cs, ap, ct, aR, cu, i, aq, cv, cw, cx, cy, aS int32
	var cz, aT, ar, cA, aU, cB, cC, aV, aW, O, cD, aX, aY, aZ, a0, cE int32
	var cF, cG, cH, cI, cJ, a1, cK, cL, cM, cN, cO, y, a2, s, cP, ab int32
	var cQ, a3, cR, cS, j, cT, cU, a4, ac, cV, cW, cX, P, as, ad, Q int32
	var cY, cZ, c0, c1, ae, c2, a5, c3, t, u, v, w, c4, c5, c6, k int32
	var l, n, o, p, q, r, c7, c8, c9, da, db, dc, C, dd, de, df int32
	_, _ = bX, bY
	G = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	c = l0
	R = l1
	D = l2
	at = G
	au = G
	av = G
	af = G
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	f = G
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	H = at
	S = au
	I = av
m:
	bs = m.G1
	ax = 0
	if base.B2i32(bs == ax)|base.B2i32(f == ax) != 0 {
		goto n
	}
	d = S
o:
	bv = m.G1
	if bv != 0 {
		goto p
	}
	g = base.B2i32(d == 0)
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	J = R
s:
	bx = m.G1
	if bx == 0 {
		goto t
	}
	U = J
	A = D
	V = H
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	ai = U
	aj = V
w:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	aD = A
y:
	al = ai
	h = aj
	x = aD
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	E = al
B:
	bF = m.G1
	if bF == 0 {
		goto C
	}
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	e = x
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
	B = E
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	W = c
J:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	aF = W
L:
	bP = m.G1
	if bP == 0 {
		goto M
	}
	X = aF
N:
	bR = m.G1
	if bR == 0 {
		goto O
	}
	Y = X
P:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	am = Y
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	aI = am
	aJ = B
T:
	aK = aI
	Z = aJ
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	K = aK
W:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	b4 = m.G1
	if b4 == 0 {
		t = K
		u = Z
		v = e
		w = h
		goto b
	}
	L = K
	aa = Z
Z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 6) != 0 {
		goto aa
	}
ab:
	cO = m.G1
	if cO == 0 {
		t = L
		u = aa
		v = e
		w = h
		goto b
	}
	y = L
	a2 = aa
	s = e
ac:
	cP = m.G1
	if cP != 0 {
		goto ad
	}
	ab = s + 1
ae:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	j = h
ag:
	cT = m.G1
	if cT == 0 {
		goto ah
	}
	ac = ab
ai:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
ak:
	cX = m.G1
	if cX == 0 {
		t = y
		u = ac
		v = s
		w = j
		goto b
	}
	P = y
	as = ac
	ad = s
	Q = j
d:
	cY = m.G1
	if cY == 0 {
		goto al
	}
	ae = as
am:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 9) != 0 {
		goto an
	}
ao:
	t = P
	u = ae
	v = ad
	w = Q
b:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
e:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	bc = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	be = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = bb
	R = bh
	D = bc
	at = bd
	au = be
	av = bf
	af = bg
	goto i
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = r
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = q
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 28
	m.StepsLeft = b
	return
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto k
l:
	bq = m.G0
	aw = bq - 16
	m.G0 = aw
	br = *(*int32)(unsafe.Add(a, uint32(D)))
	H = 0
	S = br
	I = aw
	goto m
n:
	ay = 0
	m.StepsLeft = b - 1
	bt = Fn2729(m, c, S, ay)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		k = c
		l = R
		n = D
		o = H
		p = S
		q = af
		r = ay
		goto a
	}
	d = bt
	goto o
p:
	g = af
	goto q
r:
	if g != 0 {
		goto e
	}
	J = base.B2i32(R != 2)
	goto s
t:
	if J != 0 {
		P = c
		as = J
		ad = D
		Q = H
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if T == 0 {
		t = c
		u = J
		v = T
		w = H
		goto b
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(T)+16)))
	aA = 514
	U = az
	A = T
	V = base.B2i32(az&aA != aA)
	goto u
v:
	if V != 0 {
		ag = V
		goto f
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+18)))
	aC = base.B2i32(aB != 1)
	if aB != 1 {
		ag = aC
		goto f
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)+8))
	al = U
	h = aC
	x = bz
	goto z
f:
	ah = U & 1
	if ah != 0 {
		t = c
		u = ah
		v = A
		w = ag
		goto b
	}
	ai = ah
	aj = ag
	goto w
x:
	ak = 1
	m.StepsLeft = b - 1
	bB = Fn1677(m, A, ak)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == ak {
		k = c
		l = ai
		n = A
		o = aj
		p = d
		q = g
		r = ak
		goto a
	}
	aD = bB
	goto y
A:
	if x == 0 {
		t = c
		u = al
		v = x
		w = h
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	E = base.B2i32(bE == 36)
	goto B
C:
	if E != 0 {
		y = c
		a2 = E
		s = x
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = x
	goto D
E:
	m.StepsLeft = b - 1
	bH = Fn1689(m, 16922461, I)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		k = c
		l = E
		n = x
		o = h
		p = d
		q = g
		r = 2
		goto a
	}
	e = bH
	goto F
G:
	if c == 0 {
		t = c
		u = E
		v = e
		w = h
		goto b
	}
	B = base.B2i32(e == 0)
	goto H
I:
	if B != 0 {
		L = c
		aa = B
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 1
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	W = bL
	goto J
K:
	aE = 1
	m.StepsLeft = b - 1
	bN = Fn1729(m, W, e, -1, aE, -1)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == aE {
		k = W
		l = B
		n = e
		o = h
		p = d
		q = g
		r = 3
		goto a
	}
	aF = bN
	goto L
M:
	bQ = *(*int32)(unsafe.Add(a, _consts[23]))
	X = base.B2i32(bQ == 0)
	goto N
O:
	if X != 0 {
		aK = X
		Z = B
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, _consts[24]))
	Y = bS
	goto P
Q:
	m.StepsLeft = b - 1
	bU = m.T0[Y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = Y
		l = B
		n = e
		o = h
		p = d
		q = g
		r = 4
		goto a
	}
	am = bU
	goto R
S:
	bX = 18699368
	aG = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = aG - am
	bY = 18699404
	bZ = *(*int32)(unsafe.Add(a, _consts[26]))
	aH = bZ - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = aH
	aI = aH
	aJ = aG
	goto T
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[27]))
	K = b1
	goto W
X:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		k = K
		l = Z
		n = e
		o = h
		p = d
		q = g
		r = 5
		goto a
	}
	goto Y
aa:
	aL = 0
	b6 = m.G1
	if b6 == 2 {
		goto as
	}
	F = L
	an = aL
at:
	cd = m.G1
	if cd == 2 {
		goto au
	}
	ao = aL
av:
	ck = m.G1
	cl = m.G1
	if cl != 0 {
		goto aw
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+17)))
	N = aN
	aO = base.B2i32(cm&144 == 0)
ax:
	if aO != 0 {
		goto ay
	}
	aP = 1
az:
	if aP != 0 {
		goto aA
	}
aB:
	cr = m.G1
	if cr == 0 {
		goto aC
	}
aD:
	ap = N
aE:
	ct = m.G1
	if ct == 0 {
		goto aF
	}
	i = F
	aq = ap
aG:
	cv = m.G1
	if cv == 0 {
		goto aH
	}
	ar = aq
aI:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ao == 1) != 0 {
		goto aJ
	}
aK:
	cC = m.G1
	if cC == 0 {
		goto aL
	}
c:
	cN = m.G1
	if cN == 1 {
		k = L
		l = aa
		n = e
		o = h
		p = d
		q = g
		r = 6
		goto a
	}
	goto ab
as:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aM)))
	cc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	F = cb
	an = cc
	goto at
g:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = a0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	goto c
au:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ao = cj
	goto av
aw:
	N = an
	aO = an
	goto ax
ay:
	aP = ck
	goto az
aA:
	cn = m.G1
	aQ = 0
	if base.B2i32(cn == aQ)|base.B2i32(ao == aQ) != 0 {
		goto aM
	}
aN:
	cp = m.G1
	if cp == 0 {
		goto aO
	}
	goto aB
aM:
	m.StepsLeft = b - 1
	Fn1730(m, N)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = F
		aZ = N
		a0 = 0
		goto g
	}
	goto aN
aO:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = cq
	goto aE
aC:
	cs = 1
	*(*uint16)(unsafe.Add(a, uint32(N)+16)) = uint16(cs)
	goto aD
aF:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = 7
	aR = *(*int32)(unsafe.Add(a, uint32(ap)+20))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+83)))
	i = aR
	aq = cu
	goto aG
aH:
	if aq != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+84)))
	if cw != 0 {
		goto c
	}
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+83)) = uint8(cx)
	cy = *(*int32)(unsafe.Add(a, uint32(i)+220))
	if 0 < cy {
		goto aP
	}
aQ:
	aS = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+332)) = uint16(aS)
	cz = *(*int32)(unsafe.Add(a, uint32(i)+328))
	*(*int32)(unsafe.Add(a, uint32(i)+328)) = cz + 1
	aT = *(*int32)(unsafe.Add(a, uint32(i)+288))
	if aT == aS {
		goto c
	}
	ar = aT
	goto aI
aP:
	*(*int32)(unsafe.Add(a, uint32(i)+320)) = 1
	goto aQ
aJ:
	m.StepsLeft = b - 1
	Fn1725(m, ar, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cB = m.G1
	if cB == aU {
		aY = i
		aZ = ar
		a0 = aU
		goto g
	}
	goto aK
aL:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+288))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = 7
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+164))
	if aW == 0 {
		goto c
	}
	O = aW
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 7
	cD = *(*int32)(unsafe.Add(a, uint32(O)+40))
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = cD + 1
	aX = *(*int32)(unsafe.Add(a, uint32(O)+164))
	if aX != 0 {
		O = aX
		goto aR
	}
	goto c
ad:
	ab = a2
	goto ae
af:
	a3 = 0
	m.StepsLeft = b - 1
	cR = Fn2186(m, d, a3, ab, a3)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = y
		l = ab
		n = s
		o = h
		p = d
		q = g
		r = 7
		goto a
	}
	j = cR
	goto ag
ah:
	cU = base.B2i32(uint32(j) < 4294967291)
	if uint32(j) < 4294967291 {
		P = y
		as = cU
		ad = s
		Q = j
		goto d
	}
	a4 = base.B2i32(j == -2)
	if j == -2 {
		t = y
		u = a4
		v = s
		w = j
		goto b
	}
	ac = a4
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2197(m, y, s, j)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		k = y
		l = ac
		n = s
		o = j
		p = d
		q = g
		r = 8
		goto a
	}
	goto ak
al:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+cZ))))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0&15<<2)+uint32(_consts[22])))
	ae = c1
	goto am
an:
	a5 = 1
	m.StepsLeft = b - 1
	Fn1800(m, P, ae, -1, a5, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == a5 {
		k = P
		l = ae
		n = ad
		o = Q
		p = d
		q = g
		r = 9
		goto a
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn2222(m, d)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		k = t
		l = u
		n = v
		o = w
		p = d
		q = g
		r = 10
		goto a
	}
	goto e
aq:
	m.G0 = I + 16
	goto ar
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, b0, b1, b2, b3, b4, g, b5, b6, b7, b8, b9, ca, cb, cc, f int32
	var aZ, Q, a0, al, R, J, K, cd, ce, cf, cg, ch, ci, cj, j, ck int32
	var a1, cl, S, T, cm, a2, cn, a3, am, co, cp, cq, cr, cs, U, ct int32
	var cu, cv, cw, V, q, a4, a5, cx, cy, cz, cA, cB, cC, cD, an, cE int32
	var cF, W, d, cG, cH, X, cI, a6, cJ, a7, cK, cL, cM, cN, cO, a8 int32
	var ao, cP, cQ, L, cR, a9, cS, cT, ba, cU, bb, cV, cW, bc, cX, bd int32
	var be, ap, cY, cZ, c0, c1, bf, bg, bh, c2, c3, c4, c5, c6, c7, Y int32
	var c8, c9, da, Z, db, aq, dc, ar, dd, de, bi, b, df, as, dg, bj int32
	var h, aa, dh, bk, bl, at, ab, di, dj, dk, au, ac, av, aw, ax, ay int32
	var az, dl, aA, dm, dn, bm, ad, aB, aC, e, do, dp, dq, ae, dr, af int32
	var ds, bn, ag, dt, aD, C, bo, bp, bq, br, aE, bs, bt, bu, aF, bv int32
	var bw, du, N, aG, aH, aI, aJ, aK, aL, dv, bx, by, bz, bA, aM, k int32
	var l, n, o, dw, dx, p, dy, dz, dA, dB, bB, bC, dC, bD, dD, dE int32
	var dF, dG, dH, aN, dI, dJ, dK, D, aO, aP, dL, dM, dN, dO, dP, dQ int32
	var dR, dS, bE, bF, dT, dU, bG, dV, dW, dX, dY, dZ, d0, d1, d2, aQ int32
	var d3, d4, d5, d6, d7, d8, d9, ea, eb, bH, ec, ed, ee, O, ef, bI int32
	var eg, bJ, eh, ei, ej, ek, el, aR, em, en, eo, E, aS, aT, ep, eq int32
	var er, es, et, eu, ev, ew, bK, bL, ex, ey, bM, ez, eA, eB, eC, eD int32
	var eE, eF, eG, aU, eH, eI, eJ, eK, eL, eM, eN, bN, eO, bO, bP, eP int32
	var eQ, ah, eR, eS, eT, aV, eU, eV, eW, eX, bQ, bR, eY, bS, eZ, e0 int32
	var e1, e2, e3, ai, e4, e5, e6, e7, r, aW, F, aX, e8, e9, fa, fb int32
	var fc, fd, fe, ff, bT, fg, fh, bU, fi, fj, fk, fl, fm, fn, fo, fp int32
	var fq, aj, fr, fs, ft, fu, fv, fw, fx, fy, s, t, u, v, w, x int32
	var y, z, fz, fA, fB, fC, fD, fE, i, fF, fG, fH int32
	var fI, P, ak, fJ, G, bV, H, bW, fK, I, bX, bY, fL, bZ, aY, fM int64
	var fN, A int64
	B = 0
	b0 = m.G1
	if b0 == 2 {
		goto n
	}
	f = l0
	aZ = l1
	Q = l2
	a0 = B
	al = B
	R = B
	J = B
	K = B
	P = 0
o:
	cd = m.G1
	if cd == 2 {
		goto p
	}
	j = B
q:
	ck = m.G1
	if ck == 0 {
		goto r
	}
	S = aZ
	T = a0
s:
	cm = m.G1
	if T != 0 {
		goto t
	}
	a2 = 1
u:
	if a2 != 0 {
		goto v
	}
	ar = S
w:
	dd = m.G1
	if dd == 0 {
		goto x
	}
	bi = ar
y:
	b = bi
z:
	df = m.G1
	if df != 0 {
		goto A
	}
	as = base.B2i32(b == 0)
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	h = as
	aa = al
D:
	dh = m.G1
	if dh == 0 {
		goto E
	}
	at = aa
	ab = R
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	aw = at
	ax = ab
	ay = J
	az = K
H:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 1) != 0 {
		goto I
	}
	bm = aw
J:
	ad = ax
	aB = ay
	aC = az
	e = bm
K:
	do = m.G1
	if do == 0 {
		goto L
	}
	aH = h
	aI = e
	aJ = ad
	aK = aB
	aL = aC
f:
	dv = m.G1
	if dv == 0 {
		goto M
	}
	by = aI
	bz = aK
	bA = aL
N:
	aM = aH
	k = by
	l = aJ
	n = bz
	o = bA
g:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	p = aM
P:
	dy = m.G1
	dz = m.G1
	if dz != 0 {
		goto Q
	}
	if p == 0 {
		goto R
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if uint64(ak) < 2 {
		H = ak
		goto e
	}
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+8))
	G = ak
	bB = base.B2i32(uint64(ak) < uint64(fJ))
S:
	if bB != 0 {
		goto T
	}
	bC = 1
U:
	if bC != 0 {
		goto V
	}
W:
	d8 = m.G1
	if d8 == 0 {
		goto X
	}
Y:
	H = G
e:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
aa:
	eb = m.G1
	bH = 0
	if n&base.B2i32(eb == bH) == bH {
		goto ab
	}
	aV = f
	bY = H
ac:
	eU = m.G1
	eV = m.G1
	if eV != 0 {
		goto ad
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eX = 64
	*(*uint8)(unsafe.Add(a, uint32(eW))) = uint8(eX)
	fL = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	aY = bZ
	bQ = base.B2i32(uint64(bZ+1) < uint64(fL))
ae:
	if bQ != 0 {
		goto af
	}
	bR = 1
ag:
	if bR != 0 {
		goto ah
	}
ai:
	fw = m.G1
	if fw == 0 {
		goto aj
	}
h:
	m.StepsLeft = c
	return
n:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 40
	b4 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fI = *(*int64)(unsafe.Add(a, uint32(g)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f = b5
	aZ = cc
	Q = b6
	a0 = b7
	al = b8
	R = b9
	J = ca
	K = cb
	P = fI
	goto o
a:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = z
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = y
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 40
	m.StepsLeft = c
	return
p:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	j = cj
	goto q
r:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cl = int32(*(*int16)(unsafe.Add(a, uint32(a1)+16)))
	S = a1
	T = base.B2i32(cl < 0)
	goto s
t:
	a2 = cm
	goto u
v:
	cn = m.G1
	a3 = 0
	if base.B2i32(cn == a3)|base.B2i32(j == a3) != 0 {
		goto ak
	}
	aq = S
al:
	dc = m.G1
	if dc == 0 {
		b = aq
		goto z
	}
	ar = aq
	goto w
ak:
	am = 0
	co = m.G1
	if co == 2 {
		goto am
	}
	V = f
	q = 128
	a4 = am
	a5 = am
an:
	cx = m.G1
	if cx == 2 {
		goto ao
	}
	an = am
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	W = a4
	d = a5
ar:
	cG = m.G1
	if cG == 0 {
		goto as
	}
	X = V
at:
	cI = m.G1
	if X != 0 {
		goto au
	}
	a6 = 1
av:
	if a6 != 0 {
		goto aw
	}
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
i:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	ao = X
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	L = W
aC:
	cR = m.G1
	if L != 0 {
		goto aD
	}
	a9 = 1
aE:
	if a9 != 0 {
		goto aF
	}
	bc = L
aG:
	cX = m.G1
	if cX == 0 {
		goto aH
	}
	be = bc
aI:
	ap = be
aJ:
	cY = m.G1
	if cY == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	db = m.G1
	if db == 1 {
		s = f
		t = S
		u = T
		v = al
		w = R
		x = J
		y = K
		A = P
		z = 0
		goto a
	}
	aq = Z
	goto al
am:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 16
	cs = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	cu = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = ct
	q = cu
	a4 = cw
	a5 = cv
	goto an
j:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = bh
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bf
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bg
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	Z = 0
	goto b
ao:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	an = cD
	goto ap
aq:
	cF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	W = base.B2i32(0 < q)
	d = cF
	goto ar
as:
	if W != 0 {
		ao = V
		goto aA
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	X = base.B2i32(cH&144 == 0)
	goto at
au:
	a6 = cI
	goto av
aw:
	cJ = m.G1
	a7 = 0
	if base.B2i32(cJ == a7)|base.B2i32(an == a7) != 0 {
		goto aL
	}
aM:
	cL = m.G1
	if cL == 0 {
		goto i
	}
	goto ax
aL:
	m.StepsLeft = c - 1
	Fn1730(m, d)
	a = m.M
	c = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		bf = X
		bg = W
		bh = 0
		goto j
	}
	goto aM
ay:
	cN = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cN)
	goto i
az:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a8
	Z = a8
	goto b
aB:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	L = base.B2i32(q <= cQ)
	goto aC
aD:
	a9 = cR
	goto aE
aF:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(an == 1) != 0 {
		goto aN
	}
	bb = L
aO:
	cV = m.G1
	if cV == 0 {
		goto aP
	}
	bc = bb
	goto aG
aN:
	m.StepsLeft = c - 1
	cT = Fn1726(m, d, q, 0)
	a = m.M
	c = m.StepsLeft
	ba = 1
	cU = m.G1
	if cU == ba {
		bf = ao
		bg = L
		bh = ba
		goto j
	}
	bb = cT
	goto aO
aP:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = cW
	goto aJ
aH:
	bd = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bd
	be = bd
	goto aI
aK:
	cZ = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cZ)
	c0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if ap == 0 {
		goto aQ
	}
	if q != 0 {
		goto aR
	}
aS:
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = c1
	goto b
aQ:
	Z = 0
	goto b
aR:
	base.MemoryFill(m, ap, int32(0), q)
	goto aS
x:
	de = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	bi = de
	goto y
A:
	as = T
	goto B
C:
	if as != 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Q)))
	h = bj
	aa = base.B2i32(bj == 0)
	goto D
E:
	if aa != 0 {
		aH = h
		aI = aa
		aJ = R
		aK = J
		aL = K
		goto f
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(h)+16)))
	bl = 514
	at = base.B2i32(bk&bl != bl)
	ab = bk
	goto F
G:
	if at != 0 {
		goto aT
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(h)+18)))
	if dj == 1 {
		dk = *(*int32)(unsafe.Add(a, uint32(h)+8))
		ad = ab
		aB = J
		aC = K
		e = dk
		goto K
	}
aT:
	au = 1
	ac = 0
	av = ab & au
	if av != 0 {
		aM = h
		k = ac
		l = av
		n = au
		o = ac
		goto g
	}
	aw = ac
	ax = av
	ay = au
	az = ac
	goto H
I:
	aA = 1
	m.StepsLeft = c - 1
	dm = Fn1677(m, h, aA)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == aA {
		s = f
		t = b
		u = h
		v = aw
		w = ax
		x = ay
		y = az
		A = P
		z = aA
		goto a
	}
	bm = dm
	goto J
L:
	dp = base.B2i32(e == 0)
	if e == 0 {
		aH = dp
		aI = e
		aJ = ad
		aK = aB
		aL = aC
		goto f
	}
	if e&3 == 0 {
		C = e
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if dq == 0 {
		goto aU
	}
	ae = e + 1
	if ae&3 == 0 {
		C = ae
		goto c
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dr == 0 {
		N = ae
		goto d
	}
	af = e + 2
	if af&3 == 0 {
		C = af
		goto c
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if ds == 0 {
		N = af
		goto d
	}
	bn = 3
	ag = e + bn
	if ag&bn == 0 {
		C = ag
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if dt == 0 {
		N = ag
		goto d
	}
	aD = e + 4
	if aD&3 != 0 {
		N = aD
		goto d
	}
	C = aD
c:
	bo = C - 5
	bp = C - 4
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = 4
	br = bo + bq
	aE = bp + bq
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	bt = -2139062144
	if (16843008-bs|bs)&bt == bt {
		bo = br
		bp = aE
		goto aV
	}
	bu = br
	aF = aE
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bv = 1
	bw = bu + bv
	du = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if du != 0 {
		bu = bw
		aF = aF + bv
		goto aW
	}
	N = bw
d:
	aG = N - e
aX:
	aM = aG
	k = e
	l = ad
	n = 0
	o = aG & 1073741823
	goto g
aU:
	aG = 0
	goto aX
M:
	bx = 0
	by = bx
	bz = 1
	bA = bx
	goto N
O:
	dx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = dx
	goto P
Q:
	G = P
	bB = l
	goto S
R:
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(dA)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 100
	dB = 31488
	*(*uint16)(unsafe.Add(a, uint32(b)+25)) = uint16(dB)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 26
	H = P
	goto e
T:
	bC = dy
	goto U
V:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(j == 2) != 0 {
		goto aY
	}
aZ:
	d7 = m.G1
	if d7 == 0 {
		H = G
		goto e
	}
	goto W
aY:
	bD = 0
	dD = m.G1
	if dD == 2 {
		goto a0
	}
	D = b
	aO = 44
	aP = bD
a1:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto a2
	}
	bE = bD
a3:
	if base.B2i32(dL == 0)|base.B2i32(bE == 0) != 0 {
		goto a4
	}
	bG = aP
a5:
	dV = m.G1
	if bG|dV == 0 {
		goto a6
	}
k:
	d6 = m.G1
	if d6 == 1 {
		s = f
		t = b
		u = p
		v = k
		w = l
		x = n
		y = o
		A = G
		z = 2
		goto a
	}
	goto aZ
a0:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 12
	dH = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aN)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	D = dI
	aO = dJ
	aP = dK
	goto a1
a7:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = 0
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = D
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = aP
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto k
a2:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bE = dS
	goto a3
a4:
	bF = 1
	m.StepsLeft = c - 1
	dT = Fn2210(m, D, bF)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == bF {
		goto a7
	}
	bG = dT
	goto a5
a6:
	bV = *(*int64)(unsafe.Add(a, uint32(D)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = bV + 1
	dW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*uint8)(unsafe.Add(a, uint32(dW+base.I32_wrap_i64(bV)))) = uint8(aO)
	goto k
X:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G + 1
	d9 = 44
	*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(G)+p))) = uint8(d9)
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto aa
ab:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 3) != 0 {
		goto a8
	}
a9:
	ee = m.G1
	if ee == 0 {
		goto ba
	}
	O = f
	I = H
bb:
	ef = m.G1
	if O != 0 {
		goto bc
	}
	bI = 1
bd:
	if bI != 0 {
		goto be
	}
bf:
	eM = m.G1
	if eM == 0 {
		goto bg
	}
	bO = O
bh:
	bP = bO
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	ah = bP
bk:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(j == 5) != 0 {
		goto bl
	}
bm:
	eT = m.G1
	if eT == 0 {
		goto bn
	}
	aV = ah
	bY = I
	goto ac
a8:
	m.StepsLeft = c - 1
	Fn2218(m, b, k, o)
	a = m.M
	c = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		s = f
		t = b
		u = p
		v = k
		w = l
		x = n
		y = o
		A = H
		z = 3
		goto a
	}
	goto a9
ba:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	fK = *(*int64)(unsafe.Add(a, uint32(b)+8))
	O = base.B2i32(uint64(bW) < uint64(fK))
	I = bW
	goto bb
bc:
	bI = ef
	goto bd
be:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(j == 4) != 0 {
		goto bo
	}
bp:
	eL = m.G1
	if eL == 0 {
		bP = O
		goto bi
	}
	goto bf
bo:
	bJ = 0
	eh = m.G1
	if eh == 2 {
		goto bq
	}
	E = b
	aS = 58
	aT = bJ
br:
	ep = m.G1
	eq = m.G1
	if eq == 2 {
		goto bs
	}
	bK = bJ
bt:
	if base.B2i32(ep == 0)|base.B2i32(bK == 0) != 0 {
		goto bu
	}
	bM = aT
bv:
	ez = m.G1
	if bM|ez == 0 {
		goto bw
	}
l:
	eK = m.G1
	if eK == 1 {
		s = O
		t = b
		u = p
		v = k
		w = l
		x = n
		y = o
		A = I
		z = 4
		goto a
	}
	goto bp
bq:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aR)))
	en = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	E = em
	aS = en
	aT = eo
	goto br
bx:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = E
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	goto l
bs:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bK = ew
	goto bt
bu:
	bL = 1
	m.StepsLeft = c - 1
	ex = Fn2210(m, E, bL)
	a = m.M
	c = m.StepsLeft
	ey = m.G1
	if ey == bL {
		goto bx
	}
	bM = ex
	goto bv
bw:
	bX = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = bX + 1
	eA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*uint8)(unsafe.Add(a, uint32(eA+base.I32_wrap_i64(bX)))) = uint8(aS)
	goto l
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I + 1
	eN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = eN + base.I32_wrap_i64(I)
	eO = 58
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(eO)
	bO = bN
	goto bh
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ah = eQ
	goto bk
bl:
	m.StepsLeft = c - 1
	Fn2732(m, b, ah)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		s = ah
		t = b
		u = p
		v = k
		w = l
		x = n
		y = o
		A = I
		z = 5
		goto a
	}
	goto bm
bn:
	m.StepsLeft = c
	return
ad:
	aY = bY
	bQ = aV
	goto ae
af:
	bR = eU
	goto ag
ah:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(j == 6) != 0 {
		goto by
	}
bz:
	fv = m.G1
	if fv == 0 {
		goto bA
	}
	goto ai
by:
	bS = 0
	eZ = m.G1
	if eZ == 2 {
		goto bB
	}
	r = b
	aW = 16938133
	F = 1
	aX = bS
bC:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bD
	}
	bT = bS
bE:
	if base.B2i32(e8 == 0)|base.B2i32(bT == 0) != 0 {
		goto bF
	}
	bU = aX
bG:
	fi = m.G1
	if bU|fi == 0 {
		goto bH
	}
m:
	fu = m.G1
	if fu == 1 {
		s = aV
		t = b
		u = p
		v = k
		w = l
		x = n
		y = o
		A = aY
		z = 6
		goto a
	}
	goto bz
bB:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 16
	e3 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	e5 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	r = e4
	aW = e5
	F = e6
	aX = e7
	goto bC
bI:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aX
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	goto m
bD:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bT = ff
	goto bE
bF:
	m.StepsLeft = c - 1
	fg = Fn2210(m, r, F)
	a = m.M
	c = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bI
	}
	bU = fg
	goto bG
bH:
	if F != 0 {
		goto bJ
	}
bK:
	fM = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = fM + base.I64_extend_i32_u(F)
	goto m
bJ:
	fj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	base.MemoryCopy(m, fj+fk, aW, F)
	goto bK
bA:
	m.StepsLeft = c
	return
aj:
	fx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fy = 64
	*(*uint8)(unsafe.Add(a, uint32(fx+base.I32_wrap_i64(aY)))) = uint8(fy)
	fN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fN + 1
	goto h
}
func Fn2874(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aO, aP, aQ, aR, aS, q, aT, aU, aV, aW, aX, aY, f, aj, ak int32
	var E, v, al, aZ, a0, a1, a2, a3, a4, a5, g, a6, a7, am, a8, W int32
	var x, a9, ba, F, e, bb, bc, an, X, bd, ao, be, bf, h, bg, bh int32
	var y, bi, bj, bk, G, bl, ap, bm, aq, bn, z, bo, bp, Y, ar, as int32
	var at, H, bq, br, I, bs, bt, J, bu, bv, bw, Z, bx, by, au, bz int32
	var bA, av, aw, ax, ay, aa, bB, bC, K, bD, bE, bF, bG, bH, az, L int32
	var N, w, bI, bJ, bK, bL, ab, bM, O, bN, bO, P, bP, bQ, aA, bR int32
	var Q, bS, R, c, r, bT, aB, bU, bV, bW, A, bX, bY, bZ, S, b0 int32
	var ac, b1, b2, b3, b4, ad, b5, b6, b7, b8, b9, aC, ca, cb, d, T int32
	var cc, cd, ce, cf, cg, ch, ci, aD, cj, ck, U, aE, cl, cm, aF, V int32
	var cn, aG, co, ae, af, ag, cp, aH, cq, cr, aI, cs, ct, cu, cv, cw int32
	var cx, cy, cz, aJ, cA, cB, cC, ah, cD, aK, B, cE, cF, i, j, k int32
	var l, n, cG, cH, cI, cJ, cK, cL, s, cM, cN, cO int32
	var cP, aL, p, C, cQ, aM, t, cR, aN, D, ai, o int64
	_, _ = by, bz
	u = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	f = l0
	aj = u
	ak = u
	E = u
	v = u
	al = u
	aL = 0
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	g = u
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	W = ak
	x = al
	p = aL
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	F = aj
	e = W
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	X = F
o:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(g == ao) != 0 {
		goto p
	}
	h = E
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	y = X
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	G = y
u:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	z = G
w:
	bo = m.G1
	if bo == 0 {
		goto x
	}
	ar = z
	as = v
y:
	at = ar
	H = as
z:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	I = at
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	J = I
D:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	Z = J
F:
	bx = m.G1
	if bx == 0 {
		goto G
	}
	aw = Z
	ax = H
H:
	ay = aw
	aa = ax
I:
	bB = m.G1
	if bB == 0 {
		goto J
	}
	K = ay
K:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	az = K
O:
	L = az
	N = h
	w = aa
P:
	bI = m.G1
	if bI != 0 {
		goto Q
	}
	C = 0
R:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	ab = L
T:
	bM = m.G1
	if bM != 0 {
		goto U
	}
	O = base.B2i32(ab != 100)
V:
	bN = m.G1
	if bN == 0 {
		goto W
	}
	P = O
X:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 5) != 0 {
		goto Y
	}
	aM = C
Z:
	aA = P
	t = aM
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
	R = aA
	c = e
	r = N
ac:
	bT = m.G1
	if R != 0 {
		goto ad
	}
	aB = 1
ae:
	if aB != 0 {
		goto af
	}
ag:
	bW = m.G1
	if bW != 0 {
		goto ah
	}
	A = 0
ai:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	S = w
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
am:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 8) != 0 {
		goto an
	}
	aK = A
ao:
	B = aK
	D = t
b:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
aq:
	ai = D
d:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 32
	aS = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cP = *(*int64)(unsafe.Add(a, uint32(q)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(q)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	f = aT
	aj = aY
	ak = aU
	E = aV
	v = aW
	al = aX
	aL = cP
	goto g
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = n
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = k
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = x
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 32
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
	g = a5
	goto i
j:
	a7 = m.G0
	am = a7 - 16
	m.G0 = am
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+44))
	W = a8
	x = am
	p = 0
	goto k
l:
	if W != 0 {
		ai = p
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)+100))
	F = ba
	e = f + 100
	goto m
n:
	if F != 0 {
		L = F
		N = E
		w = v
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	an = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	*(*int32)(unsafe.Add(a, uint32(x))) = an
	X = an
	goto o
p:
	m.StepsLeft = b - 1
	be = Fn1689(m, 16843724, x)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		i = X
		j = e
		k = E
		l = v
		o = p
		n = 0
		goto a
	}
	h = be
	goto q
r:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+44))
	y = bh
	goto s
t:
	if y == 0 {
		goto as
	}
	if h != 0 {
		at = y
		H = v
		goto z
	}
	B = y
	D = 0
	goto b
at:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	G = bk
	goto u
as:
	if h != 0 {
		goto at
	}
	B = 7
	D = 0
	goto b
v:
	ap = 0
	m.StepsLeft = b - 1
	bm = Fn1713(m, G, h, -1, 165, ap, e, ap)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bn = m.G1
	if bn == aq {
		i = G
		j = e
		k = h
		l = v
		o = p
		n = aq
		goto a
	}
	z = bm
	goto w
x:
	bp = base.B2i32(z == 1)
	if z == 1 {
		goto au
	}
	Y = z
av:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = Y
	ar = Y
	as = bp
	goto y
au:
	Y = 11
	goto av
A:
	br = *(*int32)(unsafe.Add(a, _consts[23]))
	I = base.B2i32(br == 0)
	goto B
C:
	if I != 0 {
		ay = I
		aa = H
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, _consts[24]))
	J = bt
	goto D
E:
	m.StepsLeft = b - 1
	bv = m.T0[J].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		i = J
		j = e
		k = h
		l = H
		o = p
		n = 2
		goto a
	}
	Z = bv
	goto F
G:
	by = 18699368
	au = *(*int32)(unsafe.Add(a, _consts[25]))
	*(*int32)(unsafe.Add(a, _consts[25])) = au - Z
	bz = 18699404
	bA = *(*int32)(unsafe.Add(a, _consts[26]))
	av = bA - 1
	*(*int32)(unsafe.Add(a, _consts[26])) = av
	aw = av
	ax = au
	goto H
J:
	bC = *(*int32)(unsafe.Add(a, _consts[27]))
	K = bC
	goto K
L:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		i = K
		j = e
		k = h
		l = aa
		o = p
		n = 3
		goto a
	}
	goto M
N:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+44))
	if bG != 0 {
		ai = p
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	az = bH
	goto O
Q:
	C = p
	goto R
S:
	m.StepsLeft = b - 1
	bK = Fn1714(m, L)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		i = L
		j = e
		k = N
		l = w
		o = C
		n = 4
		goto a
	}
	ab = bK
	goto T
U:
	O = ab
	goto V
W:
	if O != 0 {
		aA = O
		t = C
		goto aa
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	P = bO
	goto X
Y:
	m.StepsLeft = b - 1
	cQ = Fn1715(m, P, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		i = P
		j = e
		k = N
		l = w
		o = C
		n = 5
		goto a
	}
	aM = cQ
	goto Z
ab:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 0 {
		bS = *(*int32)(unsafe.Add(a, uint32(Q)))
		cR = *(*int64)(unsafe.Add(a, uint32(Q)+136))
		R = base.B2i32(cR <= 0)
		c = Q
		r = bS
		goto ac
	}
	B = 0
	D = t
	goto b
ad:
	aB = bT
	goto ae
af:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 6) != 0 {
		goto aw
	}
ax:
	goto ag
aw:
	m.StepsLeft = b - 1
	Fn1722(m, r, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		i = R
		j = c
		k = r
		l = w
		o = t
		n = 6
		goto a
	}
	goto ax
ah:
	A = R
	goto ai
aj:
	m.StepsLeft = b - 1
	bY = Fn1723(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		i = A
		j = c
		k = r
		l = w
		o = t
		n = 7
		goto a
	}
	S = bY
	goto ak
al:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ac
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(b1)
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	b2 = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(b2)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	if S == ac {
		goto ay
	}
az:
	goto am
ay:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+83)))
	if b3 == 0 {
		B = A
		D = t
		goto b
	}
	goto az
an:
	ad = 0
	b5 = m.G1
	if b5 == 2 {
		goto aA
	}
	d = r
	T = S
aB:
	cc = m.G1
	if cc == 2 {
		goto aC
	}
	aD = ad
aD:
	cj = m.G1
	if cj == 0 {
		goto aE
	}
	U = ad
	aE = ad
aF:
	cl = m.G1
	if cl == 0 {
		goto aG
	}
	ag = T
aH:
	cp = m.G1
	aH = 0
	if base.B2i32(cp == aH)|base.B2i32(aD == aH) != 0 {
		goto aI
	}
aJ:
	cr = m.G1
	if cr == 0 {
		goto aK
	}
	aI = ag
aL:
	cs = m.G1
	if cs == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cD = m.G1
	if cD == 1 {
		i = A
		j = c
		k = r
		l = S
		o = t
		n = 8
		goto a
	}
	aK = ah
	goto ao
aA:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 8
	b9 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	cb = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d = ca
	T = cb
	goto aB
aN:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = ag
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 8
	ah = 0
	goto c
aC:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aD = ci
	goto aD
aE:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	U = ck
	aE = base.B2i32(T == 3082)
	goto aF
aG:
	if aE|U&255 == 0 {
		aI = T
		goto aL
	}
	cm = base.B2i32(U&255 == 0)
	if U&255 == 0 {
		af = cm
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if aF != 0 {
		af = aF
		goto e
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = V
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(V)
	cn = *(*int32)(unsafe.Add(a, uint32(d)+328))
	aG = cn - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aG
	if aG == V {
		goto aO
	}
	ae = V
aP:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(ae)
	af = ae
e:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	ag = af
	goto aH
aO:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	ae = co
	goto aP
aI:
	m.StepsLeft = b - 1
	Fn1732(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto aN
	}
	goto aJ
aK:
	ah = 7
	goto c
aM:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+72))
	ah = aI & ct
	goto c
ap:
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = B
	goto aq
ar:
	m.G0 = x + 16
	m.StepsLeft = b
	return ai
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	bJ = Fn4460(m, w, t, u, an, v, U)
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
	Fn4461(m, g)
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
	Fn3067(m, b, 0, j, C, b)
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
	cf = Fn3083(m, d)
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
	Fn4467(m, b, e)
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
func Fn3150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7564(m, d)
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
	bg = Fn5901(m, v)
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
	bl = Fn5901(m, B)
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
	bq = Fn3220(m, d, w, C, R)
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
	Fn3075(m, d, E, F)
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
	bC = Fn6819(m, o, p, q, U, aI)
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
	bK = Fn3220(m, d, H, I, W)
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
	bQ = Fn5901(m, L)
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
	Fn3075(m, d, X, Y)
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
	Fn8601(m, ad, 2, 3)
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
	Fn4103(m, d)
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
func Fn3446(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bK, bL, bM, bN, bO, g, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var d, aK, aL, N, D, E, z, O, A, bY, bZ, b0, b1, b2, b3, b4 int32
	var h, b5, b6, P, aM, ag, c, b7, aN, ah, b8, b9, ca, cb, cc, aO int32
	var cd, ce, ai, aj, cf, cg, ch, ci, cj, ck, cl, ak, cm, aP, cn, co int32
	var al, cp, cq, aQ, cr, B, cs, aR, aS, ct, cu, cv, cw, cx, cy, aT int32
	var cz, cA, cB, aU, cC, F, cD, cE, am, cF, cG, an, cH, aV, cI, e int32
	var i, cJ, aW, cK, cL, ao, Q, cM, aX, aY, aZ, G, R, S, a0, a1 int32
	var cN, a2, T, H, cO, a3, cP, cQ, cR, cS, a4, I, cT, a5, U, a6 int32
	var a7, a8, a9, ap, x, k, l, y, cU, aq, cV, cW, cX, V, cY, ba int32
	var cZ, c0, c1, c2, c3, bb, c4, c5, W, bc, c6, c7, c8, c9, da, db int32
	var dc, bd, dd, de, ar, df, be, dg, dh, bf, di, dj, dk, dl, dm, dn int32
	var do, bg, dp, dq, dr, bh, ds, as, dt, bi, X, du, dv, dw, dx, dy int32
	var dz, dA, dB, Y, dC, dD, dE, dF, dG, dH, dI, dJ, bj, dK, dL, bk int32
	var dM, dN, dO, dP, dQ, dR, bl, dS, dT, dU, dV, dW, bm, dX, C, dY int32
	var dZ, bn, d0, d1, bo, d2, at, d3, au, bp, av, bq, d4, Z, d5, aw int32
	var d6, d7, br, d8, d9, aa, n, ea, bs, eb, ec, ax, ay, bt, bu, bv int32
	var J, ab, ac, bw, bx, ed, by, ad, K, ee, bz, ef, eg, eh, ei, bA int32
	var L, ej, bB, ae, bC, bD, bE, bF, az, aA, aB, aC, aD, ek, aE, el int32
	var aF, bG, aG, bH, em, af, en, aH, eo, ep, bI, eq, aI, er, bJ, es int32
	var et, eu, ev, aJ, ew, ex, ey, o, p, q, r, s, t, u, v, w int32
	var ez, eA, eB, eC, eD, eE, j, eF, eG, eH int32
	var eI int64
	f = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	d = l0
	aK = f
	aL = f
	N = f
	D = f
	E = f
	z = f
	O = f
	A = f
k:
	bY = m.G1
	if bY == 2 {
		goto l
	}
	h = f
m:
	b5 = m.G1
	if b5 == 0 {
		goto n
	}
	ag = aK
	c = aL
o:
	b7 = m.G1
	aN = 0
	if base.B2i32(b7 == aN)|base.B2i32(h == aN) != 0 {
		goto p
	}
	F = ag
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
s:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	an = F
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
	e = N
	i = O
w:
	cJ = m.G1
	if cJ == 0 {
		goto x
	}
	aX = an
	aY = D
	aZ = E
y:
	G = aX
	R = aY
	S = aZ
	a0 = z
	a1 = A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto A
	}
	T = a0
	H = a1
B:
	cO = m.G1
	a3 = 0
	if H&base.B2i32(cO == a3) == a3 {
		goto C
	}
	I = R
D:
	cT = m.G1
	if cT == 0 {
		goto E
	}
	a7 = G
	a8 = S
	a9 = T
F:
	ap = a7
	x = I
	k = a8
	l = a9
	y = H
b:
	cU = m.G1
	if cU == 0 {
		goto G
	}
	V = ap
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	as = V
J:
	dt = m.G1
	if dt == 0 {
		goto K
	}
	X = as
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	C = X
N:
	dY = m.G1
	if dY == 0 {
		goto O
	}
P:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
	bo = d
R:
	d2 = m.G1
	if d2 == 0 {
		goto S
	}
	aa = bo
	n = e
T:
	ea = m.G1
	if ea == 0 {
		goto U
	}
	bt = C
	bu = x
	bv = k
V:
	J = bt
	ab = bu
	ac = bv
	bw = l
	bx = i
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = m.G1
	if ed == 0 {
		goto X
	}
	ad = bw
	K = bx
Y:
	ee = m.G1
	if K != 0 {
		goto Z
	}
	bz = 1
aa:
	if bz != 0 {
		goto ab
	}
	L = ab
ac:
	ej = m.G1
	if ej == 0 {
		goto ad
	}
	bD = J
	bE = ac
	bF = ad
ae:
	az = bD
	aA = L
	aB = bE
	aC = bF
	aD = K
c:
	ek = m.G1
	if ek == 0 {
		goto af
	}
	aI = aa
ag:
	er = m.G1
	if aI != 0 {
		goto ah
	}
	bJ = 1
ai:
	if bJ != 0 {
		goto aj
	}
ak:
	ev = m.G1
	if ev == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 36
	bO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bP
	aK = bX
	aL = bQ
	N = bR
	D = bS
	E = bT
	z = bU
	O = bV
	A = bW
	goto k
a:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = w
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = v
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 36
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
	h = b4
	goto m
n:
	b6 = m.G0
	P = b6 - 16
	m.G0 = P
	aM = *(*int32)(unsafe.Add(a, _consts[29]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aM
	eI = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(P))) = eI
	ag = aM
	c = P
	goto o
p:
	ah = 0
	b8 = m.G1
	if b8 == 2 {
		goto am
	}
	ai = ah
	aj = ah
an:
	cf = m.G1
	if cf == 2 {
		goto ao
	}
	ak = ah
ap:
	cm = m.G1
	aP = 0
	if base.B2i32(cm == aP)|base.B2i32(ak == aP) != 0 {
		goto aq
	}
	al = aj
ar:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(ak == 1) != 0 {
		goto as
	}
	B = ai
at:
	cs = m.G1
	if cs == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		o = d
		p = ag
		q = N
		r = D
		s = E
		t = z
		u = O
		v = A
		w = 0
		goto a
	}
	F = aU
	goto q
am:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aO)))
	ce = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ai = cd
	aj = ce
	goto an
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aS
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = ai
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = aR
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	aU = 0
	goto d
ao:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ak = cl
	goto ap
aq:
	m.StepsLeft = b - 1
	cn = Fn4592(m, 48)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aR = aj
		aS = 0
		goto e
	}
	al = cn
	goto ar
as:
	m.StepsLeft = b - 1
	cq = Fn4592(m, 24)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cr = m.G1
	if cr == aQ {
		aR = al
		aS = aQ
		goto e
	}
	B = cq
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = al
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	aU = B
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto s
t:
	am = 1
	m.StepsLeft = b - 1
	cF = Fn7467(m, F, d, am)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == am {
		o = d
		p = F
		q = N
		r = D
		s = E
		t = z
		u = O
		v = A
		w = am
		goto a
	}
	an = cF
	goto u
v:
	aV = d + 56
	cI = *(*int32)(unsafe.Add(a, uint32(aV)))
	e = cI
	i = aV
	goto w
x:
	switch e {
	case 0, 6:
		ap = an
		x = D
		k = E
		l = z
		y = A
		goto b
	default:
	}
	aW = e + 12
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cK&4 != 0 {
		goto av
	}
	ao = aW
aw:
	Q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cM = base.B2i32(Q == 0)
	if Q == 0 {
		ap = ao
		x = Q
		k = cM
		l = z
		y = A
		goto b
	}
	aX = ao
	aY = Q
	aZ = 0
	goto y
av:
	cL = *(*int32)(unsafe.Add(a, uint32(aW)))
	ao = cL
	goto aw
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	T = a2
	H = base.B2i32(a2 == 0)
	goto B
C:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(h == 2) != 0 {
		goto ax
	}
ay:
	cR = m.G1
	if cR != 0 {
		goto az
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e+4)))
	a4 = cS
aA:
	I = a4
	goto D
ax:
	m.StepsLeft = b - 1
	Fn3447(m, T, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		o = d
		p = G
		q = e
		r = R
		s = S
		t = T
		u = i
		v = H
		w = 2
		goto a
	}
	goto ay
az:
	a4 = R
	goto aA
E:
	a5 = G + 4
	U = S + 1
	a6 = base.B2i32(uint32(U) < uint32(I))
	if uint32(U) < uint32(I) {
		G = a5
		R = I
		S = U
		a0 = a6
		a1 = H
		goto z
	}
	a7 = a5
	a8 = U
	a9 = a6
	goto F
G:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(aq+20)))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if !(5 <= uint32(cW)) {
	}
	m.StepsLeft = b - 1
	Fn4615(m, cV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, aq)
	a = m.M
	b = m.StepsLeft
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = cX
	goto H
I:
	ba = 0
	cZ = m.G1
	if cZ == 2 {
		goto aB
	}
	W = V
	bc = ba
aC:
	c6 = m.G1
	if c6 == 2 {
		goto aD
	}
	bd = ba
aE:
	dd = m.G1
	if dd == 0 {
		goto aF
	}
	ar = bc
aG:
	df = m.G1
	be = 0
	if base.B2i32(df == be)|base.B2i32(bd == be) != 0 {
		goto aH
	}
	bf = W
aI:
	di = m.G1
	if di == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ds = m.G1
	if ds == 1 {
		o = d
		p = V
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 3
		goto a
	}
	as = bh
	goto J
aB:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	W = c4
	bc = c5
	goto aC
aK:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = W
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ar
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 8
	bh = 0
	goto f
aD:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bd = dc
	goto aE
aF:
	de = *(*int32)(unsafe.Add(a, _consts[31]))
	ar = de
	goto aG
aH:
	m.StepsLeft = b - 1
	dg = Fn3063(m, ar, W)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto aK
	}
	bf = dg
	goto aI
aJ:
	bh = bf
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bi
	X = bi + 1
	goto L
M:
	dv = m.G1
	if dv == 2 {
		goto aL
	}
	Y = X
aM:
	dC = m.G1
	dD = m.G1
	if dD == 2 {
		goto aN
	}
	bj = 0
aO:
	if base.B2i32(dC == 0)|base.B2i32(bj == 0) != 0 {
		goto aP
	}
	bk = Y
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dX = m.G1
	if dX == 1 {
		o = d
		p = X
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 4
		goto a
	}
	C = bm
	goto N
aL:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	Y = dB
	goto aM
aS:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + bl
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = Y
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bl
	bm = 0
	goto g
aN:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bj = dJ
	goto aO
aP:
	m.StepsLeft = b - 1
	dK = Fn7452(m, 18082736, Y)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		goto aS
	}
	bk = dK
	goto aQ
aR:
	bm = bk
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = C
	goto P
Q:
	bn = 1
	m.StepsLeft = b - 1
	d0 = Fn7467(m, C, d, bn)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == bn {
		o = d
		p = C
		q = e
		r = x
		s = k
		t = l
		u = i
		v = y
		w = 5
		goto a
	}
	bo = d0
	goto R
S:
	at = 0
	d3 = m.G0
	au = d3 - 16
	m.G0 = au
	bp = *(*int32)(unsafe.Add(a, _consts[32]))
	if bp == at {
		goto aT
	}
	Z = bp
aU:
	if Z != 0 {
		goto aV
	}
aW:
	aw = Z
h:
	m.StepsLeft = b - 1
	d6 = Fn4448(m, aw)
	a = m.M
	b = m.StepsLeft
	br = d6
aX:
	d8 = *(*int32)(unsafe.Add(a, uint32(br+712)))
	m.G0 = au + 16
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	aa = d8
	n = d9
	goto T
aY:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z+328)))
	br = d7
	goto aX
aT:
	av = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = av
	if av == 0 {
		aw = at
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if bq == 0 {
		aw = at
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	Z = d4
	goto aU
aV:
	d5 = *(*int32)(unsafe.Add(a, _consts[33]))
	if d5 == 0 {
		goto aY
	}
	goto aW
U:
	switch n {
	case 0, 6:
		az = C
		aA = x
		aB = k
		aC = l
		aD = i
		goto c
	default:
	}
	bs = n + 12
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if eb&4 != 0 {
		goto aZ
	}
	ax = bs
a0:
	ay = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ay == 0 {
		az = ax
		aA = ay
		aB = k
		aC = l
		aD = i
		goto c
	}
	bt = ax
	bu = ay
	bv = 0
	goto V
aZ:
	ec = *(*int32)(unsafe.Add(a, uint32(bs)))
	ax = ec
	goto a0
X:
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	ad = by
	K = base.B2i32(by == 0)
	goto Y
Z:
	bz = ee
	goto aa
ab:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(h == 6) != 0 {
		goto a1
	}
a2:
	eh = m.G1
	if eh != 0 {
		goto a3
	}
	ei = *(*int32)(unsafe.Add(a, uint32(n+4)))
	bA = ei
a4:
	L = bA
	goto ac
a1:
	m.StepsLeft = b - 1
	Fn3447(m, ad, c)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		o = aa
		p = J
		q = n
		r = ab
		s = ac
		t = ad
		u = K
		v = y
		w = 6
		goto a
	}
	goto a2
a3:
	bA = ab
	goto a4
ad:
	bB = J + 4
	ae = ac + 1
	bC = base.B2i32(uint32(ae) < uint32(L))
	if uint32(ae) < uint32(L) {
		J = bB
		ab = L
		ac = ae
		bw = bC
		bx = K
		goto W
	}
	bD = bB
	bE = ae
	bF = bC
	goto ae
af:
	aE = 0
	el = m.G0
	aF = el - 16
	m.G0 = aF
	bG = *(*int32)(unsafe.Add(a, _consts[32]))
	if bG == aE {
		goto a5
	}
	af = bG
a6:
	if af != 0 {
		goto a7
	}
a8:
	aH = af
i:
	m.StepsLeft = b - 1
	eo = Fn4448(m, aH)
	a = m.M
	b = m.StepsLeft
	bI = eo
a9:
	eq = *(*int32)(unsafe.Add(a, uint32(bI+712)))
	m.G0 = aF + 16
	aI = base.B2i32(eq == aa)
	goto ag
ba:
	ep = *(*int32)(unsafe.Add(a, uint32(af+328)))
	bI = ep
	goto a9
a5:
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	if aG == 0 {
		aH = aE
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bH == 0 {
		aH = aE
		goto i
	}
	em = *(*int32)(unsafe.Add(a, uint32(bH+12)))
	af = em
	goto a6
a7:
	en = *(*int32)(unsafe.Add(a, _consts[33]))
	if en == 0 {
		goto ba
	}
	goto a8
ah:
	bJ = er
	goto ai
aj:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(h == 7) != 0 {
		goto bb
	}
bc:
	eu = m.G1
	if eu == 0 {
		goto bd
	}
	goto ak
bb:
	m.StepsLeft = b - 1
	Fn4013(m, 16801508, 0)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		o = aI
		p = az
		q = n
		r = aA
		s = aB
		t = aC
		u = aD
		v = y
		w = 7
		goto a
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if !(5 <= uint32(ex)) {
	}
be:
	m.StepsLeft = b - 1
	Fn4615(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, aJ)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ey
	goto be
}
func Fn3560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var o, H, p, c, q, r, ak, al, am, I, J, s, an, g, K, t int32
	var ao, ap, aq, L, ar, N, O, P, d, u, v, as, at, au, Q, R int32
	var w, av, h, S, e, aw, ax, T, ay, x, U, y, az, V, aA, W int32
	var X, aB, z, Y, Z, f, A, B, aC, aD, aE, aa, ab, C, aF, i int32
	var ac, D, aG, aH, aI, ad, aJ, ae, af, ag, E, j, F, aK, aL, aM int32
	var ah, ai, G, aN, k, aO, aj, aP, l, n int32
	o = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if p != 46 {
		goto k
	}
l:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = 46
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aq + L
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	N = ar + L
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if uint32((P-58)&255) < 246 {
		l = N
		goto a
	}
	d = P
	u = O
	v = 1
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((d-58)&255) <= 245 {
		goto n
	}
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(d)
	at = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = at + 1
	au = *(*int32)(unsafe.Add(a, uint32(l0)))
	Q = au
	R = 0
o:
	w = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	av = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	d = av
	u = w
	v = R
	goto m
b:
	m.StepsLeft = b
	return n
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = l - 1
	n = o
	goto b
c:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = aP
	goto a
d:
	if e&223 != 69 {
		D = e
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(e)
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax + T
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	x = ay + T
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	switch y - 43 {
	case 0, 2:
		goto p
	default:
		z = y
		Y = U
		Z = x
	}
q:
	if uint32((z-58)&255) < 246 {
		l = Z
		goto a
	}
	f = z
	A = Y
	B = 1
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((f-58)&255) <= 245 {
		goto s
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(f)
	aD = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aD + 1
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = aE
	ab = 0
t:
	C = aa + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	f = aF
	A = C
	B = ab
	goto r
k:
	if uint32((p-58)&255) < 246 {
		n = o
		goto b
	}
	c = p
	q = H
	r = 1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((c-58)&255) <= 245 {
		goto v
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(c)
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = am
	J = 0
w:
	s = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	an = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	c = an
	q = s
	r = J
	goto u
f:
	if t&255 != 46 {
		e = t
		goto d
	}
	goto l
g:
	g = q - 1
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 95 {
		g = g - 1
		goto x
	}
	t = K
	goto f
y:
	if r == 0 {
		t = c
		goto f
	}
	goto g
v:
	if c&255 != 95 {
		goto y
	}
	if r == 0 {
		I = q
		J = 1
		goto w
	}
	if l1 == 0 {
		goto g
	}
	n = o
	goto b
h:
	h = u - 1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 95 {
		h = h - 1
		goto z
	}
	e = S
	goto d
A:
	if l1 != 0 {
		goto c
	}
	goto h
B:
	if v == 0 {
		e = d
		goto d
	}
	goto h
n:
	if d&255 != 95 {
		goto B
	}
	if v != 0 {
		goto A
	}
	Q = u
	R = 1
	goto o
e:
	if D&255 != 47 {
		goto C
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l2)))
	aH = 47
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = aI + ad
	aJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	ae = aJ + ad
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if uint32((ag-58)&255) < 246 {
		l = ae
		goto a
	}
	E = af
	j = ag
	F = 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32((j-58)&255) <= 245 {
		goto E
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(j)
	aL = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = aL + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = aM
	ai = 0
F:
	G = ah + 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = G
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	E = G
	j = aN
	F = ai
	goto D
p:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(y)
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = az + V
	aA = *(*int32)(unsafe.Add(a, uint32(l2)))
	W = aA + V
	*(*int32)(unsafe.Add(a, uint32(l2))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	z = aB
	Y = X
	Z = W
	goto q
i:
	i = A - 1
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ac == 95 {
		i = i - 1
		goto G
	}
	D = ac
	goto e
H:
	if B == 0 {
		D = f
		goto e
	}
	goto i
s:
	if f&255 != 95 {
		goto H
	}
	if B == 0 {
		aa = A
		ab = 1
		goto t
	}
	if l1 == 0 {
		goto i
	}
	goto c
C:
	m.StepsLeft = b
	return 1
j:
	k = E - 1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = 1
	if aO == 95 {
		k = k - aj
		goto I
	}
	n = aj
	goto b
J:
	if l1 != 0 {
		goto c
	}
	goto j
K:
	if F != 0 {
		goto j
	}
	m.StepsLeft = b
	return 1
E:
	if j&255 != 95 {
		goto K
	}
	if F != 0 {
		goto J
	}
	ah = E
	ai = 1
	goto F
}
func Fn3600(m *base.Module, l0 int32, l1 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, _consts[35]))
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
	be = Fn7939(m, 16862160, 8)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = T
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
	bx = Fn8485(m, F, U, 2)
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
	bM = Fn5901(m, f)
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
	bR = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bU = Fn7939(m, 16862160, 8)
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
	*(*int32)(unsafe.Add(a, _consts[35])) = Z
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
	cd = Fn8485(m, K, aa, 2)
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
	cs = Fn5901(m, o)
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
	cv = Fn3601(m, d, c, n, p)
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
	cy = *(*int32)(unsafe.Add(a, _consts[34]))
	N = 0
	B = cy
	goto Q
R:
	m.StepsLeft = b - 1
	cA = Fn3568(m, d)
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
	cD = *(*int32)(unsafe.Add(a, _consts[36]))
	if cD <= aG {
		C = 0
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[37])))
	C = cE
f:
	cF = *(*int32)(unsafe.Add(a, _consts[38]))
	if cF != C {
		goto aC
	}
	aH = 16970554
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
	cI = Fn3568(m, c)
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
	cL = *(*int32)(unsafe.Add(a, _consts[36]))
	if cL <= aI {
		s = 0
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aI<<4)+uint32(_consts[37])))
	s = cM
g:
	aJ = 16970554
	aK = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn3993(m, B, 16814728, r)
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
func Fn4114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aQ, aR, aS, aT, aU, d, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, e, g, Q, h, l, C, i, R, at, au, av, aw int32
	var ax, a8, a9, ba, bb, bc, bd, be, j, bf, bg, aj, c, ak, bh, ay int32
	var D, bi, az, aA, bj, x, E, y, S, al, T, bk, bl, bm, bn, bo int32
	var bp, aB, aC, v, k, aD, aE, bq, aF, F, br, bs, bt, bu, bv, z int32
	var bw, bx, by, bz, bA, bB, A, w, am, aG, an, ao, bC, bD, bE, bF int32
	var bG, bH, bI, G, bJ, bK, aH, H, bL, aI, bM, bN, U, bO, aJ, I int32
	var J, bP, bQ, bR, bS, V, bT, ap, bU, bV, aK, bW, W, X, bX, bY int32
	var bZ, aq, b0, b1, ar, as, b2, aL, b3, b4, b5, Y, Z, aa, ab, ac int32
	var ad, b6, b7, b8, b9, ca, cb, B, cc, cd, ce, cf, cg, ch, ci, aM int32
	var cj, aN, K, ck, cl, cm, cn, ae, co, aO, cp, cq, cr, af, ag, cs int32
	var ct, cu, L, N, aP, ah, cv, cw, O, P, cx, cy, cz, cA, ai, cB int32
	var cC, cD, cE, cF, n, o, p, q, r, s, t, cG, cH, cI, cJ, cK int32
	var cL, f, cM, cN, cO int32
	var cP, cQ, cR, cS int64
	_ = b3
	u = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	e = l0
	g = l1
	Q = l2
	h = l3
	l = l4
	C = l5
	i = l6
	R = l7
	at = u
	au = u
	av = u
	aw = u
	ax = u
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	j = u
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	c = au
	ak = av
m:
	bh = m.G1
	if bh == 0 {
		goto n
	}
	x = Q
	E = R
	y = at
	S = ak
	al = aw
	T = ax
o:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto p
	}
	if S != 0 {
		L = e
		N = l
		aP = S
		ah = al
		goto q
	}
	if E == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 1831951131
	cP = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cP
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[41])))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bo)
	cQ = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cS
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[46])))
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(bp)
	aB = 42
	aC = c
s:
	v = aC
	k = aB
	aD = base.B2i32(h != 2)
t:
	if aD != 0 {
		goto u
	}
	aE = 1
v:
	if aE != 0 {
		goto w
	}
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aN = v
z:
	K = aN
A:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
C:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	ae = e
E:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
G:
	cq = m.G1
	if cq == 0 {
		goto H
	}
	af = ae
	ag = l
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
K:
	cu = m.G1
	if cu == 0 {
		goto c
	}
	L = af
	N = ag
	aP = K
	ah = k
q:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	O = i
	P = aP
M:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	cz = m.G1
	if cz == 0 {
		goto P
	}
	ai = g
Q:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 7) != 0 {
		goto T
	}
c:
	cF = m.G1
	if cF == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 52
	aU = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e = aV
	g = aW
	Q = aX
	h = aY
	l = aZ
	C = a0
	i = a1
	R = a2
	at = a7
	au = a3
	av = a4
	aw = a5
	ax = a6
	goto i
a:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = t
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 52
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
	j = be
	goto k
l:
	bg = m.G0
	aj = bg + -64
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = 0
	c = aj
	ak = base.B2i32(e == 2)
	goto m
n:
	if ak != 0 {
		goto c
	}
	if e == 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	D = e + 4
d:
	bi = *(*int32)(unsafe.Add(a, _consts[47]))
	if Q == 10 {
		goto W
	}
	az = Q
X:
	if R != 0 {
		goto Y
	}
	aA = c + 56
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj
	x = az
	E = C & -3
	y = bi
	S = base.B2i32(i == 0)
	al = D
	T = aA
	goto o
e:
	switch e {
	case 0:
		D = 18725124
		goto d
	default:
	case 6:
		goto aa
	}
	if e&1 != 0 {
		goto ab
	}
	ay = 18726620
ac:
	D = ay
	goto d
aa:
	D = 18725120
	goto d
ab:
	ay = 18725052
	goto ac
W:
	az = 2
	goto X
Y:
	aA = R
	goto Z
p:
	v = S
	k = al
	aD = u
	goto t
r:
	aB = 35
	aC = 17967552
	goto s
u:
	aE = bk
	goto v
w:
	bq = m.G1
	aF = 0
	if base.B2i32(bq == aF)|base.B2i32(j == aF) != 0 {
		goto ad
	}
ae:
	cg = m.G1
	if cg == 0 {
		K = v
		goto A
	}
	goto x
ad:
	F = 0
	br = m.G1
	if br == 2 {
		goto af
	}
	A = v
	w = k
	am = F
	aG = F
	an = F
	ao = F
ag:
	bC = m.G1
	if bC == 2 {
		goto ah
	}
	G = F
ai:
	bJ = m.G1
	if bJ == 0 {
		goto aj
	}
	H = aG
ak:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(G == aI) != 0 {
		goto al
	}
	U = am
am:
	bO = m.G1
	if bO == 0 {
		goto an
	}
	I = an
	J = ao
ao:
	bP = m.G1
	if bP == 0 {
		goto ap
	}
	V = U
aq:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(G == 1) != 0 {
		goto ar
	}
	aK = A
as:
	bW = m.G1
	if bW == 0 {
		goto f
	}
	W = aK
	X = V
at:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(G == 2) != 0 {
		goto au
	}
	aq = W
av:
	b0 = m.G1
	if b0 == 0 {
		goto aw
	}
	ar = aq
	as = w
ax:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(G == 3) != 0 {
		goto ay
	}
f:
	b5 = m.G1
	if b5 == 0 {
		goto az
	}
g:
	cf = m.G1
	if cf == 1 {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = 0
		goto a
	}
	goto ae
af:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	bx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	by = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = bw
	w = bB
	am = bx
	aG = by
	an = bz
	ao = bA
	goto ag
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ad
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	goto g
ah:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	G = bI
	goto ai
aj:
	bK = m.G0
	aH = bK - 16
	m.G0 = aH
	H = aH
	goto ak
al:
	m.StepsLeft = b - 1
	bM = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Y = A
		Z = w
		aa = am
		ab = an
		ac = ao
		ad = 0
		goto b
	}
	U = bM
	goto am
an:
	aJ = *(*int32)(unsafe.Add(a, _consts[48]))
	I = base.B2i32(U == aJ)
	J = aJ
	goto ao
ap:
	if I == 0 {
		goto aA
	}
aB:
	bS = *(*int32)(unsafe.Add(a, _consts[49]))
	V = bS
	goto aq
aA:
	bQ = *(*int32)(unsafe.Add(a, uint32(J+12)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+8)))
	if 0 <= bR {
		W = A
		X = U
		goto at
	}
	goto aB
ar:
	ap = 1
	m.StepsLeft = b - 1
	bU = Fn9814(m, A, ap, w, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == ap {
		Y = A
		Z = w
		aa = V
		ab = I
		ac = J
		ad = ap
		goto b
	}
	aK = bU
	goto as
au:
	m.StepsLeft = b - 1
	bY = Fn7543(m, W, w)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		Y = W
		Z = w
		aa = X
		ab = I
		ac = J
		ad = 2
		goto b
	}
	aq = bY
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aq
	b1 = *(*int32)(unsafe.Add(a, _consts[50]))
	ar = b1
	as = H + 12
	goto ax
ay:
	aL = 1
	m.StepsLeft = b - 1
	b3 = Fn8712(m, X, ar, aL, as)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aL {
		Y = ar
		Z = as
		aa = X
		ab = I
		ac = J
		ad = 3
		goto b
	}
	goto f
az:
	m.G0 = H + 16
	goto g
y:
	m.StepsLeft = b - 1
	ci = Fn7565(m, h, v, k)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cj = m.G1
	if cj == aM {
		n = e
		o = g
		p = l
		q = i
		r = v
		s = k
		t = aM
		goto a
	}
	aN = ci
	goto z
B:
	m.StepsLeft = b - 1
	Fn4115(m, e, h, l, C, i, y, T)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		n = e
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 2
		goto a
	}
	goto C
D:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ae = cn
	goto E
F:
	aO = 1
	m.StepsLeft = b - 1
	Fn4116(m, ae, x, h, aO, y)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aO {
		n = ae
		o = g
		p = l
		q = i
		r = K
		s = k
		t = 3
		goto a
	}
	goto G
H:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+60))
	af = base.B2i32(E != 0)
	ag = cr
	goto I
J:
	m.StepsLeft = b - 1
	Fn4117(m, ag, x, g, h, af)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		n = af
		o = g
		p = ag
		q = i
		r = K
		s = k
		t = 4
		goto a
	}
	goto K
L:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+60))
	O = base.B2i32(E != 0)
	P = cw
	goto M
N:
	m.StepsLeft = b - 1
	Fn4117(m, P, x, g, h, O)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		n = L
		o = g
		p = N
		q = O
		r = P
		s = ah
		t = 5
		goto a
	}
	goto O
P:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ai = cA
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4116(m, ai, x, h, 0, y)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 6
		goto a
	}
	goto S
T:
	m.StepsLeft = b - 1
	Fn4115(m, L, h, N, C, 0, y, T)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = L
		o = ai
		p = N
		q = O
		r = P
		s = ah
		t = 7
		goto a
	}
	goto c
U:
	m.G0 = c - -64
	goto V
}
func Fn4217(m *base.Module, l0 int32) int32 {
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
	Fn7564(m, c)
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
	x = 17967856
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
	Fn4019(m, W, x)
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
	Fn4020(m, t, ap)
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
	bm = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn4467(m, c, e)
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
	br = *(*int32)(unsafe.Add(a, _consts[51]))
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
	Fn3993(m, ac, 16995078, ab)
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
	Fn4103(m, z)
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
	dm = *(*int32)(unsafe.Add(a, _consts[51]))
	aE = dm
	goto aX
aY:
	bw = 0
	m.StepsLeft = b - 1
	Fn3993(m, aE, 16778589, bw)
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
	dE = *(*int32)(unsafe.Add(a, _consts[52]))
	if uint32(dE) <= uint32(I) {
		aL = af
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[53]))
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
	Fn3993(m, ad, 16995226, ah)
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
	bE = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bE
	dR = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	m.StepsLeft = b - 1
	bF = Fn8605(m, dR)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn4467(m, j, i)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[51]))
	al = d3
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, al, 16872264, d)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[51]))
	aW = d8
	aX = d + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, aW, 16995110, aX)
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
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dt = *(*int32)(unsafe.Add(a, _consts[54]))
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
	dw = Fn7939(m, 16856631, 7)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = a6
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
	dS = Fn8637(m, am, a8, a9, ba, bb, bU)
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
	ep = Fn6094(m, p, 5, 16860765, 3377)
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
	e1 = Fn3568(m, e)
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
	au = *(*int32)(unsafe.Add(a, _consts[55]))
	if au == n {
		q = e
		w = au
		x = n
		y = I
		goto d
	}
	m.StepsLeft = b - 1
	cg = Fn3621(m)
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
	e6 = Fn7542(m, e)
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
	e9 = Fn3575(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fa = Fn3575(m, J)
	a = m.M
	b = m.StepsLeft
	av = fa
	aw = e9
	goto bq
br:
	m.StepsLeft = b - 1
	fc = Fn7566(m, e, aw, av)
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
	ff = Fn4284(m, q)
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
	fi = Fn7572(m, ax)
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
	fy = *(*int32)(unsafe.Add(a, _consts[54]))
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
	fB = Fn7939(m, 16856631, 7)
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
	*(*int32)(unsafe.Add(a, _consts[54])) = bk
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
	fX = Fn8637(m, aA, bm, bn, bo, bp, cq)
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
	gv = Fn6094(m, r, 5, 16860765, 3377)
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
	g6 = Fn3568(m, f)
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
	aI = *(*int32)(unsafe.Add(a, _consts[55]))
	if aI == o {
		s = f
		A = aI
		B = o
		C = U
		goto e
	}
	m.StepsLeft = b - 1
	cK = Fn3621(m)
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
	hb = Fn7542(m, f)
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
	he = Fn3575(m, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hf = Fn3575(m, V)
	a = m.M
	b = m.StepsLeft
	aJ = hf
	aK = he
	goto ci
cj:
	m.StepsLeft = b - 1
	hh = Fn7566(m, f, aK, aJ)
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
	hk = Fn4284(m, s)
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
	hn = Fn7572(m, aL)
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
	hY = Fn6094(m, t, 5, 16860765, 3377)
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
	h3 = Fn7614(m, aP, af)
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
	cY = *(*int32)(unsafe.Add(a, _consts[56]))
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if h6 != 0 {
		bA = cY
		goto cO
	}
	aR = cY
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn3993(m, aR, 16868051, 0)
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
	Fn3993(m, bA, 16831979, 0)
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
	iL = Fn6094(m, u, 5, 16860765, 3377)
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
	iQ = Fn7614(m, aX, aj)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[56]))
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	if iT != 0 {
		bG = c7
		goto dg
	}
	aZ = c7
	goto da
db:
	m.StepsLeft = b - 1
	Fn3993(m, aZ, 16868051, 0)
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
	Fn3993(m, bG, 16831979, 0)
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
	jd = Fn8092(m, 2510, a3, -1, 0, 4)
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
	jh = *(*int32)(unsafe.Add(a, _consts[14]))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a4 = jj
	bL = jh
	bM = ji
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4429(m, 16877371, bL, bM, a4)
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
func Fn4453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, af, ag, ah, ai, aj, p, ak, al, am, q, J, r, an, ao, ap int32
	var aq, ar, as, at, s, au, av, K, c, L, aw, N, t, u, v, ax int32
	var w, ay, O, x, P, az, h, aA, y, aB, aC, Q, aD, R, z, aE int32
	var S, T, aF, aG, aH, aI, aJ, i, aK, aL, aM, aN, A, j, k, U int32
	var aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, d, aX, e, n, aY, V int32
	var aZ, W, a0, a1, X, a2, B, a3, a4, f, a5, C, a6, a7, Y, a8 int32
	var a9, D, ba, bb, bc, bd, E, F, G, be, bf, bg, bh, bi, bj, o int32
	var bk, bl, bm, bn, bo, H, bp, Z, bq, aa, br, bs, ab, ac, bt, bu int32
	var bv, bw, bx, by, I, bz, bA, bB int32
	var ad, ae int64
	_ = bb
	g = 0
	af = m.G1
	if af == 2 {
		goto d
	}
	q = l3
	J = g
	r = g
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	s = g
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	c = J
	L = g
	ae = 0
i:
	aw = m.G1
	if aw == 0 {
		goto j
	}
	z = r
k:
	aE = m.G1
	S = 0
	if base.B2i32(aE == S)|base.B2i32(s == S) != 0 {
		goto l
	}
m:
	bo = m.G1
	if bo == 0 {
		goto n
	}
	H = z
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	Z = H
q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(s == 1) != 0 {
		goto r
	}
s:
	bs = m.G1
	if bs == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 12
	aj = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	al = *(*int32)(unsafe.Add(a, uint32(p)+4))
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	q = ak
	J = al
	r = am
	goto e
b:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = ab
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 12
	m.StepsLeft = b
	return 0
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	s = at
	goto g
h:
	av = m.G0
	K = av - 16
	m.G0 = K
	ad = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	c = K
	L = base.I32_wrap_i64(int64(uint64(ad) >> 32))
	ae = ad
	goto i
j:
	if L == 0 {
		goto u
	}
	u = r
v:
	v = 0
	ax = m.G0
	w = ax - 16
	m.G0 = w
	ay = *(*int32)(unsafe.Add(a, _consts[57]))
	if ay != 0 {
		goto w
	}
	R = v
x:
	m.G0 = w + 16
	if R != 0 {
		Z = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	z = u
	goto k
u:
	N = base.I32_wrap_i64(ae)
	t = N + l2
	if uint32(N) <= uint32(t) {
		H = t
		goto o
	}
	u = t
	goto v
w:
	O = *(*int32)(unsafe.Add(a, _consts[32]))
	if O == 0 {
		goto y
	}
	h = O
z:
	if h != 0 {
		goto A
	}
B:
	y = h
c:
	m.StepsLeft = b - 1
	aB = Fn4448(m, y)
	a = m.M
	b = m.StepsLeft
	Q = aB
C:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(Q+16))))
	R = int32(uint32(aD)>>6) & 1
	goto x
D:
	aC = *(*int32)(unsafe.Add(a, uint32(h+328)))
	Q = aC
	goto C
y:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	if x == 0 {
		y = v
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(x+28)))
	if P == 0 {
		y = v
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(P+12)))
	h = az
	goto z
A:
	aA = *(*int32)(unsafe.Add(a, _consts[33]))
	if aA == 0 {
		goto D
	}
	goto B
l:
	T = 0
	aF = m.G1
	if aF == 2 {
		goto E
	}
	A = q
	j = 16784132
	k = c
	U = T
F:
	aO = m.G1
	if aO == 2 {
		goto G
	}
	l = T
H:
	aV = m.G1
	if aV == 0 {
		goto I
	}
	e = A
	n = U
J:
	aY = m.G1
	if e != 0 {
		goto K
	}
	V = 1
L:
	if V != 0 {
		goto M
	}
	B = e
N:
	a3 = m.G1
	if a3 == 0 {
		goto O
	}
	f = k
P:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(l == 1) != 0 {
		goto Q
	}
	Y = B
R:
	a8 = m.G1
	if a8 == 0 {
		goto S
	}
	D = Y
T:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(l == 2) != 0 {
		goto U
	}
V:
	bd = m.G1
	if bd == 0 {
		goto W
	}
X:
	bn = m.G1
	if bn == 1 {
		ab = z
		ac = 0
		goto b
	}
	goto m
E:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 16
	aJ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	aL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = aK
	j = aN
	k = aL
	U = aM
	goto F
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = G
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = E
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 16
	goto X
G:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto H
I:
	aW = m.G0
	d = aW - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	m.StepsLeft = b - 1
	aX = Fn8190(m)
	a = m.M
	b = m.StepsLeft
	e = base.B2i32(aX == 0)
	n = d
	goto J
K:
	V = aY
	goto L
M:
	aZ = m.G1
	W = 0
	if base.B2i32(aZ == W)|base.B2i32(l == W) != 0 {
		goto Y
	}
	X = e
Z:
	a2 = m.G1
	if a2 == 0 {
		goto aa
	}
	B = X
	goto N
Y:
	m.StepsLeft = b - 1
	a0 = Fn8105(m, 2521, n)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		E = e
		F = k
		G = 0
		goto a
	}
	X = a0
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	a4 = *(*int32)(unsafe.Add(a, _consts[49]))
	f = a4
	goto P
Q:
	C = 1
	m.StepsLeft = b - 1
	a6 = Fn9814(m, 16988211, 8, C, f)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == C {
		E = B
		F = f
		G = C
		goto a
	}
	Y = a6
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	D = a9
	goto T
U:
	m.StepsLeft = b - 1
	bb = Fn9677(m, f, j, D)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		E = D
		F = f
		G = 2
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = c + 16
	m.StepsLeft = b
	return H
r:
	m.StepsLeft = b - 1
	Fn4452(m)
	a = m.M
	b = m.StepsLeft
	aa = 1
	br = m.G1
	if br == aa {
		ab = Z
		ac = aa
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bh = 18721664
Y:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aw = 0
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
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
	cZ = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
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
	J = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bl = *(*int32)(unsafe.Add(a, _consts[33]))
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
	c0 = *(*int32)(unsafe.Add(a, _consts[57]))
	bm = c0 + 616
	c1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if c1 != 0 {
		bn = bm
		goto ag
	}
	goto ae
af:
	c2 = *(*int32)(unsafe.Add(a, _consts[57]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+328)))
	bo = c4
	goto ah
t:
	bq = 0
	br = 1
	m.StepsLeft = b - 1
	Fn8601(m, E, bq, br)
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
	aC = 17009158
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
	dz = Fn7558(m, 120)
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
	Fn7445(m, F, aI, aC, X)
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
	ea = *(*int32)(unsafe.Add(a, _consts[50]))
	ab = ea
	aM = aa + 12
	aN = aa
	goto aC
aD:
	bR = 1
	m.StepsLeft = b - 1
	ec = Fn8712(m, aK, ab, bR, aM)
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
	ad = 17010676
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
	eG = *(*int32)(unsafe.Add(a, _consts[59]))
	aR = eG
	goto aM
aN:
	bY = 0
	m.StepsLeft = b - 1
	eI = Fn7552(m, aR, ad, aQ, bY)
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
	fe = *(*int32)(unsafe.Add(a, _consts[50]))
	ah = fe
	aW = ag + 12
	aX = ag
	goto aW
aX:
	b5 = 1
	m.StepsLeft = b - 1
	fg = Fn8712(m, aU, ah, b5, aW)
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
	a0 = 17003160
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
	fV = Fn7558(m, 120)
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
	Fn7445(m, I, a6, a0, as)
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
	gx = *(*int32)(unsafe.Add(a, _consts[50]))
	bb = gx
	bc = au + 12
	bd = au
	goto bl
bm:
	cu = 1
	m.StepsLeft = b - 1
	gz = Fn8712(m, a9, bb, cu, bc)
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
func Fn5236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b7, b8, b9, ca, cb, i, cc, cd, ce, cf, cg, ch, ci, cj, ck int32
	var w, e, B, a7, a8, Z, aa, I, C, cl, cm, cn, co, cp, cq, cr int32
	var f, cs, ct, a9, cu, J, c, cv, aG, ba, cw, bb, aH, bc, cx, aI int32
	var D, K, L, cy, bd, aJ, cz, cA, cB, cC, cD, be, cE, cF, E, bf int32
	var cG, cH, cI, cJ, cK, cL, cM, aK, cN, bg, ab, bh, cO, ac, cP, bi int32
	var cQ, cR, aL, cS, N, bj, cT, cU, aM, cV, cW, bk, cX, bl, cY, bm int32
	var bn, bo, cZ, c0, c1, c2, c3, c4, bp, c5, c6, c7, aN, c8, ad, c9 int32
	var bq, aO, aP, aQ, aR, da, db, ae, dc, br, dd, de, j, aS, af, aT int32
	var d, df, bs, dg, O, aU, dh, aV, P, bt, di, Q, k, ag, x, F int32
	var l, dj, bu, dk, bv, dl, dm, dn, do, dp, bw, dq, dr, g, bx, ds int32
	var dt, du, dv, dw, dx, dy, by, dz, dA, aW, dB, bz, aX, dC, dD, y int32
	var dE, bA, dF, bB, ah, dG, dH, dI, dJ, dK, dL, bC, dM, dN, dO, R int32
	var dP, A, dQ, bD, ai, dR, dS, dT, aY, dU, aj, ak, dV, dW, aZ, dX int32
	var dY, dZ, d0, d1, a0, d2, d3, d4, h, bE, bF, d5, d6, d7, d8, d9 int32
	var ea, eb, S, ec, ed, bG, al, G, ee, ef, eg, T, eh, bH, ei, bI int32
	var ej, ek, a1, el, U, em, bJ, en, bK, eo, a2, ep, am, eq, er, es int32
	var bL, et, eu, bM, an, bN, ev, ew, ex, bO, ey, ao, ap, aq, ez, eA int32
	var eB, eC, eD, eE, a3, eF, eG, eH, bP, eI, a4, eJ, bQ, ar, as, at int32
	var V, W, eK, eL, eM, bR, a5, H, au, eN, bS, bT, a6, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, av, eW, eX, eY, eZ, e0, e1, e2, e3, bU, bV int32
	var e4, e5, bW, e6, e7, e8, e9, fa, fb, bX, fc, fd, fe, ff, fg, bY int32
	var fh, bZ, X, fi, fj, fk, fl, aw, ax, ay, az, fm, fn, fo, b0, b1 int32
	var b2, b3, b4, b5, fp, Y, aA, aB, aC, aD, aE, aF, fq, b6, fr, fs int32
	var n, o, p, q, r, s, t, u, ft, fu, fv, fw, fx, fy, v, fz int32
	var fA, fB int32
	z = 0
	b7 = m.G1
	if b7 == 2 {
		goto o
	}
	w = l0
	e = l1
	B = l2
	a7 = z
	a8 = z
	Z = z
	aa = z
	I = z
	C = z
p:
	cl = m.G1
	if cl == 2 {
		goto q
	}
	f = z
r:
	cs = m.G1
	if cs == 0 {
		goto s
	}
	J = a7
	c = a8
t:
	cv = m.G1
	if cv == 0 {
		goto u
	}
	D = J
	K = Z
	L = aa
v:
	cy = m.G1
	bd = 0
	if base.B2i32(cy == bd)|base.B2i32(f == bd) != 0 {
		goto w
	}
	ad = I
x:
	c9 = m.G1
	if c9 == 0 {
		goto y
	}
	aO = D
	aP = K
	aQ = L
	aR = ad
z:
	da = m.G1
	if da == 0 {
		goto A
	}
	ae = w
B:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	j = ae
	aS = aO
	af = aP
	aT = aQ
	d = aR
h:
	df = m.G1
	if df == 0 {
		goto F
	}
	Q = j
	k = e
	ag = aS
	x = af
	F = aT
	l = C
G:
	dj = m.G1
	if Q != 0 {
		goto H
	}
	bu = 1
I:
	if bu == 0 {
		aj = Q
		ak = ag
		goto i
	}
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 2) != 0 {
		goto J
	}
	A = Q
K:
	dQ = m.G1
	if dQ == 0 {
		goto L
	}
	ai = ag
M:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	aY = A
O:
	dU = m.G1
	if dU == 0 {
		b1 = aY
		b2 = k
		b3 = ai
		b4 = x
		b5 = F
		goto P
	}
	aj = aY
	ak = ai
i:
	dV = m.G1
	if dV == 0 {
		goto Q
	}
R:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	a4 = aj
T:
	eJ = m.G1
	if eJ == 0 {
		goto U
	}
	ar = a4
	as = k
	at = ak
	V = x
	W = F
V:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	eM = m.G1
	if eM == 0 {
		goto Y
	}
	a5 = ar
	H = as
	au = at
Z:
	eN = m.G1
	if eN == 0 {
		goto aa
	}
	a6 = a5
ab:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	bZ = a6
ad:
	X = bZ
j:
	fi = m.G1
	if fi == 0 {
		goto ae
	}
	aw = H
	ax = au
	ay = V
	az = W
af:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
	b0 = X
ah:
	b1 = b0
	b2 = aw
	b3 = ax
	b4 = ay
	b5 = az
P:
	fp = m.G1
	if fp == 0 {
		goto ai
	}
	Y = b1
	aA = b2
	aB = b3
	aC = b4
	aD = b5
	aE = d
	aF = l
d:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
ak:
	fs = m.G1
	if fs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 36
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+32))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = cc
	e = ck
	B = cd
	a7 = ce
	a8 = cf
	Z = cg
	aa = ch
	I = ci
	C = cj
	goto p
a:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = u
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 36
	m.StepsLeft = b
	return 0
q:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	f = cr
	goto r
s:
	ct = m.G0
	a9 = ct - 48
	m.G0 = a9
	cu = *(*int32)(unsafe.Add(a, uint32(B+12)))
	J = cu
	c = a9
	goto t
u:
	if J != 0 {
		aO = J
		aP = Z
		aQ = aa
		aR = I
		goto z
	}
	if w <= 0 {
		Y = w
		aA = e
		aB = J
		aC = Z
		aD = aa
		aE = I
		aF = C
		goto d
	}
	aG = 2
	ba = *(*int32)(unsafe.Add(a, uint32(w<<(uint(aG)%32)+e-4)))
	cw = m.G0
	bb = 16
	aH = cw - bb
	m.G0 = aH
	bc = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bc
	cx = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	aI = Fn8587(m, cx)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bb
	if aI != 0 {
		D = ba
		K = aG
		L = aI
		goto v
	}
	j = w
	aS = ba
	af = aG
	aT = aI
	d = 2
	goto h
w:
	aJ = 0
	cz = m.G1
	if cz == 2 {
		goto am
	}
	E = D
	bf = aJ
an:
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	aK = aJ
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	ab = bf
	bh = aJ
ar:
	cO = m.G1
	if cO == 0 {
		goto as
	}
	ac = ab
at:
	cP = m.G1
	bi = 0
	if base.B2i32(cP == bi)|base.B2i32(aK == bi) != 0 {
		goto au
	}
	aL = E
av:
	cS = m.G1
	if cS == 0 {
		goto aw
	}
	N = aL
	bj = ac
ax:
	cT = m.G1
	if cT == 0 {
		goto ay
	}
	aM = bj
az:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(aK == 1) != 0 {
		goto aA
	}
	bl = N
aB:
	cY = m.G1
	if cY == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c8 = m.G1
	if c8 == 1 {
		n = w
		o = e
		p = D
		q = K
		r = L
		s = I
		t = C
		u = 0
		goto a
	}
	ad = aN
	goto x
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 8
	cD = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(be)))
	cF = *(*int32)(unsafe.Add(a, uint32(be)+4))
	E = cE
	bf = cF
	goto an
k:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = bo
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bm
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	aN = 0
	goto e
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aK = cM
	goto ap
aq:
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = bg
	bh = bg & 32768
	goto ar
as:
	if bh != 0 {
		N = E
		bj = ab
		goto ax
	}
	ac = int32(uint32(ab)>>16) & 15
	goto at
au:
	m.StepsLeft = b - 1
	cQ = Fn4745(m, E, ac)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		bm = E
		bn = ac
		bo = 0
		goto k
	}
	aL = cQ
	goto av
aw:
	aN = aL
	goto e
ay:
	cU = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aM = cU
	goto az
aA:
	m.StepsLeft = b - 1
	cW = Fn4745(m, N, aM)
	a = m.M
	b = m.StepsLeft
	bk = 1
	cX = m.G1
	if cX == bk {
		bm = N
		bn = aM
		bo = bk
		goto k
	}
	bl = cW
	goto aB
aC:
	aN = bl
	goto e
y:
	bq = w - 1
	if bq != 0 {
		j = bq
		aS = D
		af = K
		aT = L
		d = ad
		goto h
	}
	Y = 0
	aA = e
	aB = D
	aC = K
	aD = L
	aE = ad
	aF = C
	goto d
A:
	db = *(*int32)(unsafe.Add(a, _consts[60]))
	ae = db
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16879961, 0)
	a = m.M
	b = m.StepsLeft
	br = 1
	dd = m.G1
	if dd == br {
		n = ae
		o = e
		p = aO
		q = aP
		r = aQ
		s = aR
		t = C
		u = br
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bs = 2
	if uint32(bs) <= uint32(j) {
		goto aD
	}
	O = 1
	aU = af
aE:
	if uint32(j) <= uint32(O) {
		aV = bs
		P = O
		goto aF
	}
	dh = *(*int32)(unsafe.Add(a, uint32(O<<2+e)))
	aV = dh
	P = O + 1
aF:
	bt = base.B2i32(P != j)
	if P != j {
		Y = j
		aA = e
		aB = bt
		aC = aU
		aD = P
		aE = d
		aF = aV
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = base.B2i32(2 < uint32(j))
	k = di
	ag = bt
	x = aU
	F = P
	l = aV
	goto G
aD:
	dg = *(*int32)(unsafe.Add(a, uint32(e+4)))
	O = 2
	aU = dg
	goto aE
H:
	bu = dj
	goto I
J:
	bv = 0
	dl = m.G1
	if dl == 2 {
		goto aG
	}
	g = k
	bx = bv
aH:
	ds = m.G1
	if ds == 2 {
		goto aI
	}
	by = bv
aJ:
	dz = m.G1
	if dz == 0 {
		goto aK
	}
	aW = bx
aL:
	dB = m.G1
	bz = 0
	if base.B2i32(dB == bz)|base.B2i32(by == bz) != 0 {
		goto aM
	}
	y = g
aN:
	dE = m.G1
	if dE == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dP = m.G1
	if dP == 1 {
		n = Q
		o = k
		p = ag
		q = x
		r = F
		s = d
		t = l
		u = 2
		goto a
	}
	A = R
	goto K
aG:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 8
	dp = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(bw)))
	dr = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	g = dq
	bx = dr
	goto aH
aP:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = aX
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = g
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aW
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 8
	R = 0
	goto b
aI:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	by = dy
	goto aJ
aK:
	if g&1 != 0 {
		goto aQ
	}
	if g == 0 {
		goto f
	}
	if g&2 != 0 {
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)))
	if dA&31 != 10 {
		goto f
	}
	R = g
	goto b
aQ:
	R = g
	goto b
f:
	aW = 2
	goto aL
aM:
	aX = 0
	m.StepsLeft = b - 1
	dC = Fn8762(m, g, 3345, aX, aX)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aP
	}
	y = dC
	goto aN
aO:
	if y == 10 {
		ah = aW
		goto g
	}
	if y&1 != 0 {
		goto aR
	}
	bA = 2
	if y == 0 {
		ah = bA
		goto g
	}
	if y&2 != 0 {
		ah = bA
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(y)))
	if dF&31 != 10 {
		goto aS
	}
	bB = y
aT:
	ah = bB
g:
	R = ah
	goto b
aR:
	R = y
	goto b
aS:
	bB = 2
	goto aT
L:
	bD = base.B2i32(A == 2)
	if A == 2 {
		aj = A
		ak = bD
		goto i
	}
	ai = bD
	goto M
N:
	m.StepsLeft = b - 1
	dS = Fn5240(m, B, A, x, d)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		n = A
		o = k
		p = ai
		q = x
		r = F
		s = d
		t = l
		u = 3
		goto a
	}
	aY = dS
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	goto R
S:
	aZ = 0
	dX = m.G1
	if dX == 2 {
		goto aU
	}
	h = k
	bE = aZ
	bF = aZ
aV:
	d5 = m.G1
	if d5 == 2 {
		goto aW
	}
	S = aZ
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
	al = bE
	G = bF
aZ:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	T = al
a1:
	eh = m.G1
	if T != 0 {
		goto a2
	}
	bH = 1
a3:
	if bH != 0 {
		goto a4
	}
	U = T
a5:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(S == 1) != 0 {
		goto a6
	}
	a2 = h
a7:
	ep = m.G1
	if ep == 0 {
		goto a8
	}
	am = a2
a9:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(S == 2) != 0 {
		goto ba
	}
	bL = am
bb:
	et = m.G1
	if et == 0 {
		goto bc
	}
	bM = bL
bd:
	an = bM
	bN = U
be:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(S == 3) != 0 {
		goto bf
	}
	bO = an
bg:
	ey = m.G1
	if ey == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eI = m.G1
	if eI == 1 {
		n = aj
		o = k
		p = ak
		q = x
		r = F
		s = d
		t = l
		u = 4
		goto a
	}
	a4 = bP
	goto T
aU:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 12
	d1 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	d3 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	h = d2
	bE = d4
	bF = d3
	goto aV
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = aq
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ao
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bP = 0
	goto l
aW:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	S = eb
	goto aX
aY:
	ed = m.G0
	bG = ed - 16
	m.G0 = bG
	al = base.B2i32(h == 0)
	G = bG
	goto aZ
a0:
	if al != 0 {
		goto m
	}
	if h&3 != 0 {
		goto m
	}
	ef = *(*int32)(unsafe.Add(a, uint32(h)))
	if ef&31 == 5 {
		an = h
		bN = al
		goto be
	}
m:
	eg = *(*int32)(unsafe.Add(a, _consts[54]))
	T = eg
	goto a1
a2:
	bH = eh
	goto a3
a4:
	ei = m.G1
	bI = 0
	if base.B2i32(ei == bI)|base.B2i32(S == bI) != 0 {
		goto bi
	}
	a1 = T
bj:
	el = m.G1
	if el == 0 {
		goto bk
	}
bl:
	U = a1
	goto a5
bi:
	m.StepsLeft = b - 1
	ej = Fn7939(m, 16856631, 7)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		ao = h
		ap = T
		aq = 0
		goto c
	}
	a1 = ej
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[54])) = a1
	goto bl
a6:
	bJ = 0
	m.StepsLeft = b - 1
	en = Fn8763(m, h, U, bJ, bJ, h)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eo = m.G1
	if eo == bK {
		ao = h
		ap = U
		aq = bK
		goto c
	}
	a2 = en
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = a2
	am = G + 12
	goto a9
ba:
	m.StepsLeft = b - 1
	er = Fn7606(m, am)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		ao = am
		ap = U
		aq = 2
		goto c
	}
	bL = er
	goto bb
bc:
	eu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bM = eu
	goto bd
bf:
	m.StepsLeft = b - 1
	ew = Fn4283(m, an)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		ao = an
		ap = bN
		aq = 3
		goto c
	}
	bO = ew
	goto bg
bh:
	m.G0 = G + 16
	bP = bO
	goto l
U:
	bQ = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ))) = a4
	ar = c + 40
	as = c + 36
	at = c + 32
	V = c + 12
	W = c + 28
	goto V
W:
	m.StepsLeft = b - 1
	Fn5066(m, ar, as, d, at, W, V)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		n = ar
		o = as
		p = at
		q = V
		r = W
		s = d
		t = l
		u = 5
		goto a
	}
	goto X
Y:
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a5 = 438
	H = bR
	au = base.B2i32(bR == 2)
	goto Z
aa:
	if au != 0 {
		X = a5
		goto j
	}
	bS = 0
	bT = base.B2i32(H&1 == bS)
	if bT != bS {
		a6 = bT
		goto ab
	}
	X = H >> 1
	goto j
ac:
	eP = m.G1
	if eP == 2 {
		goto bm
	}
	av = H
bn:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bo
	}
	bU = 0
bp:
	if base.B2i32(eW == 0)|base.B2i32(bU == 0) != 0 {
		goto bq
	}
	bW = av
br:
	e6 = m.G1
	if e6 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fh = m.G1
	if fh == 1 {
		n = a6
		o = H
		p = au
		q = V
		r = W
		s = d
		t = l
		u = 6
		goto a
	}
	bZ = bY
	goto ad
bm:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	av = eV
	goto bn
bt:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bV
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bX = 4
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + bX
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = av
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + bX
	bY = 0
	goto n
bo:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bU = e3
	goto bp
bq:
	bV = 0
	m.StepsLeft = b - 1
	e4 = Fn5926(m, av, bV)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bt
	}
	bW = e4
	goto br
bs:
	bY = bW
	goto n
ae:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aw = fl
	ax = fj
	ay = c + 12
	az = fk
	goto af
ag:
	m.StepsLeft = b - 1
	fn = Fn5070(m, B, aw, ax, az, ay, X)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		n = X
		o = aw
		p = ax
		q = ay
		r = az
		s = d
		t = l
		u = 7
		goto a
	}
	b0 = fn
	goto ah
ai:
	m.G0 = c + 48
	m.StepsLeft = b
	return B
aj:
	b6 = 1
	m.StepsLeft = b - 1
	Fn8601(m, Y, b6, 3)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == b6 {
		n = Y
		o = aA
		p = aB
		q = aC
		r = aD
		s = aE
		t = aF
		u = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5284(m *base.Module, l0 int32) int32 {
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
	c0 = Fn5036(m, g, k, i)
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
	dm = *(*int32)(unsafe.Add(a, _consts[14]))
	ai = dm
	aj = dl
	goto at
au:
	m.StepsLeft = b - 1
	do = Fn5020(m, ai, aj, 3)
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
	ds = *(*int32)(unsafe.Add(a, _consts[61]))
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
	Fn3993(m, ak, 16986324, 0)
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
	dx = Fn5901(m, h)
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
	Fn8088(m)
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
	dG = *(*int32)(unsafe.Add(a, _consts[51]))
	aX = dG
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3993(m, aX, 17969328, 0)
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
	d8 = Fn5034(m, g)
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
	ci = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = ci
	bm = ci
	bn = bl
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn8087(m, bm)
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
	eK = *(*int32)(unsafe.Add(a, _consts[51]))
	aN = eK
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, aN, 17969328, 0)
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
	cp = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = cp
	bz = cp
	bA = by
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn8087(m, bz)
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
	fj = *(*int32)(unsafe.Add(a, _consts[51]))
	bB = fj
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3993(m, bB, 17969328, 0)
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
func Fn5315(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bo, bp, bq, br, bs, i, bt, bu, bv, bw, bx, by, h, aE, aF int32
	var aG, aH, aI, bz, bA, bB, bC, bD, bE, bF, j, bG, aJ, bH, bI, bJ int32
	var K, L, k, l, n, bK, aK, bL, bM, o, bN, bO, N, v, bP, bQ int32
	var bR, bS, bT, bU, O, bV, bW, bX, bY, e, c, aL, aM, bZ, b0, b1 int32
	var b2, b3, b4, b5, p, b6, aN, g, w, b7, b8, ab, q, b9, aO, ac int32
	var ca, cb, cc, cd, ce, aP, cf, cg, d, aQ, ch, ci, cj, ck, cl, cm int32
	var cn, P, co, x, cp, cq, Q, R, aR, aS, cr, aT, cs, ct, cu, aU int32
	var y, cv, z, cw, aV, cx, cy, aW, cz, cA, ad, cB, cC, cD, ae, af int32
	var ag, cE, cF, cG, cH, cI, cJ, aX, cK, cL, cM, aY, cN, A, cO, cP int32
	var aZ, a0, ah, r, s, cQ, S, ai, aj, cR, a1, cS, cT, a2, cU, a3 int32
	var cV, T, cW, a4, U, ak, a5, a6, a7, a8, a9, V, W, B, X, cX int32
	var C, t, D, E, cY, cZ, c0, al, ba, am, an, c1, c2, Y, c3, c4 int32
	var c5, bb, bc, bd, be, c6, c7, ao, c8, c9, da, F, G, H, I, J int32
	var db, dc, dd, de, df, dg, Z, dh, di, dj, ap, bf, aq, ar, bg, as int32
	var at, bh, bi, dk, au, av, bj, aw, bk, bl, bm, dl, dm, aa, dn, do int32
	var dp, bn, dq, ax, ay, az, aA, aB, aC, aD, dr, ds, dt, du, dv, dw int32
	var u, dx, dy, dz int32
	f = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	h = l0
	aE = f
	aF = f
	aG = f
	aH = f
	aI = f
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	j = f
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	K = aE
	L = aF
	k = aG
	l = aH
	n = aI
n:
	bK = m.G1
	aK = 0
	if base.B2i32(bK == aK)|base.B2i32(j == aK) != 0 {
		goto o
	}
	o = L
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	N = h
	v = K
r:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	au = N
	av = v
	bj = o
	aw = k
	bk = j
	bl = l
	bm = n
t:
	dl = m.G1
	if dl == 0 {
		goto u
	}
	aa = au
v:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(bk == 2) != 0 {
		goto w
	}
	bn = aa
x:
	dq = m.G1
	if dq == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	bu = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+20))
	by = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h = bt
	aE = by
	aF = bu
	aG = bv
	aH = bw
	aI = bx
	goto j
b:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aD
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aC
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	m.StepsLeft = b
	return 0
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	j = bF
	goto l
m:
	aJ = h + 4
	bH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	K = aJ
	L = bJ
	k = h + 8
	l = bH
	n = bI
	goto n
o:
	m.StepsLeft = b - 1
	bL = Fn5312(m, L, l, n)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		ax = h
		ay = K
		az = L
		aA = k
		aB = l
		aC = n
		aD = 0
		goto b
	}
	o = bL
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	N = h + 16
	v = bO
	goto r
s:
	bQ = m.G1
	if bQ == 2 {
		goto z
	}
	e = v
	c = o
	aL = f
	aM = f
A:
	bZ = m.G1
	if bZ == 2 {
		goto B
	}
	p = f
C:
	b6 = m.G1
	if b6 == 0 {
		goto D
	}
	g = aL
	w = aM
E:
	b7 = m.G1
	if b7 == 0 {
		goto F
	}
	q = w
G:
	b9 = m.G1
	aO = 0
	if base.B2i32(b9 == aO)|base.B2i32(p == aO) != 0 {
		goto H
	}
	A = e
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	ah = A
	r = g
	s = q
K:
	cQ = m.G1
	if cQ == 0 {
		goto L
	}
	aj = ah
M:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 1) != 0 {
		goto N
	}
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	a2 = aj
Q:
	cU = m.G1
	if cU == 0 {
		goto R
	}
	a7 = a2
	a8 = c
	a9 = r
S:
	V = a7
	W = a8
	B = a9
	X = s
c:
	cX = m.G1
	if cX == 0 {
		ap = N
		bf = v
		aq = o
		ar = k
		bg = j
		as = l
		at = n
		bh = B
		goto g
	}
	C = V
	t = W
	D = B
	E = X
d:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(p == 2) != 0 {
		goto T
	}
U:
	c0 = m.G1
	if c0 == 0 {
		goto V
	}
	al = C
	ba = t
	am = D
	an = E
W:
	c1 = m.G1
	if c1 == 0 {
		goto X
	}
	Y = ba
Y:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(p == 3) != 0 {
		goto Z
	}
aa:
	c5 = m.G1
	if c5 == 0 {
		goto ab
	}
	bb = al
	bc = Y
	bd = am
	be = an
ac:
	c6 = m.G1
	if c6 == 0 {
		goto ad
	}
	ao = bc
ae:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(p == 4) != 0 {
		goto af
	}
ag:
	da = m.G1
	if da == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	dk = m.G1
	if dk == bi {
		ax = ap
		ay = bf
		az = aq
		aA = ar
		aB = as
		aC = at
		aD = bi
		goto b
	}
	au = ap
	av = bh
	bj = aq
	aw = ar
	bk = bg
	bl = as
	bm = at
	goto t
z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e = bY
	c = bV
	aL = bW
	aM = bX
	goto A
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = J
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = G
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = I
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	ap = N
	bf = v
	aq = o
	ar = k
	bg = j
	as = l
	at = n
	bh = 0
	goto g
B:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	p = b5
	goto C
D:
	aN = 0
	g = aN
	w = base.B2i32(e == aN)
	goto E
F:
	if w != 0 {
		V = e
		W = c
		B = g
		X = w
		goto c
	}
	if e&3 != 0 {
		V = e
		W = c
		B = g
		X = w
		goto c
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	ab = b8 & 8
	if ab != 0 {
		V = e
		W = c
		B = g
		X = ab
		goto c
	}
	q = ab
	goto G
H:
	ac = 0
	ca = m.G1
	if ca == 2 {
		goto ai
	}
	d = e
	aQ = ac
aj:
	ch = m.G1
	if ch == 2 {
		goto ak
	}
	P = ac
al:
	co = m.G1
	if co != 0 {
		goto am
	}
	x = base.B2i32(d == 0)
an:
	cp = m.G1
	cq = m.G1
	if cq != 0 {
		goto ao
	}
	if x != 0 {
		z = x
		goto e
	}
	if d&3 != 0 {
		z = x
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&2048 != 0 {
		z = Q
		goto e
	}
	R = Q
	aR = base.B2i32(Q&16415 != 16389)
ap:
	if aR != 0 {
		goto aq
	}
	aS = 1
ar:
	if aS != 0 {
		goto as
	}
	y = R
at:
	cv = m.G1
	if cv == 0 {
		goto au
	}
	z = y
e:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(P == 1) != 0 {
		goto av
	}
aw:
	cy = m.G1
	if cy == 0 {
		goto ax
	}
	aW = z
ay:
	cz = m.G1
	if cz == 0 {
		goto az
	}
	ad = d
aA:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(P == 2) != 0 {
		goto aB
	}
aC:
	cD = m.G1
	if cD == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cN = m.G1
	if cN == 1 {
		F = e
		G = c
		H = g
		I = q
		J = 0
		goto a
	}
	A = aY
	goto I
ai:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 8
	ce = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(aP)))
	cg = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	d = cf
	aQ = cg
	goto aj
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = ag
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ae
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = af
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 8
	aY = 0
	goto h
ak:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	P = cn
	goto al
am:
	x = aQ
	goto an
ao:
	R = x
	aR = ac
	goto ap
aq:
	aS = cp
	goto ar
as:
	cr = m.G1
	aT = 0
	if base.B2i32(cr == aT)|base.B2i32(P == aT) != 0 {
		goto aE
	}
aF:
	ct = m.G1
	if ct != 0 {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = cu
aH:
	y = aU
	goto at
aE:
	m.StepsLeft = b - 1
	Fn7564(m, d)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		ae = d
		af = R
		ag = 0
		goto f
	}
	goto aF
aG:
	aU = R
	goto aH
au:
	if y&524288 != 0 {
		aW = y
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y | 524288
	aY = d
	goto h
av:
	m.StepsLeft = b - 1
	Fn4103(m, d)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cx = m.G1
	if cx == aV {
		ae = d
		af = z
		ag = aV
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cA = *(*int32)(unsafe.Add(a, _consts[60]))
	ad = cA
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16860669, 0)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		ae = ad
		af = aW
		ag = 2
		goto f
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if c == 0 {
		C = A
		t = c
		D = g
		E = q
		goto d
	}
	if c&3 != 0 {
		C = A
		t = c
		D = g
		E = q
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if cP&31 != 12 {
		C = A
		t = c
		D = g
		E = q
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	ah = a0
	r = aZ
	s = a0
	goto K
L:
	S = ah
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 17969552 {
		a2 = S
		goto Q
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if ai != 0 {
		S = ai
		goto aI
	}
	aj = ai
	goto M
N:
	m.StepsLeft = b - 1
	Fn4019(m, s, 17969552)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cS = m.G1
	if cS == a1 {
		F = aj
		G = c
		H = r
		I = s
		J = a1
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	a3 = c + 20
	if r&1 == 0 {
		goto aJ
	}
	T = a3
aK:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(T+9))))
	a4 = cW & 2
	if a4 != 0 {
		al = T
		ba = a4
		am = r
		an = s
		goto W
	}
	U = T + 16
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if ak == -1 {
		bb = U
		bc = ak
		bd = r
		be = s
		goto ac
	}
	a5 = 1
	a6 = ak + a5
	*(*int32)(unsafe.Add(a, uint32(U))) = a6
	a7 = U
	a8 = a6
	a9 = a5
	goto S
aJ:
	cV = *(*int32)(unsafe.Add(a, uint32(a3)))
	T = cV
	goto aK
T:
	m.StepsLeft = b - 1
	Fn4020(m, t, 16829911)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		F = C
		G = t
		H = D
		I = E
		J = 2
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	c2 = *(*int32)(unsafe.Add(a, _consts[62]))
	Y = c2
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16985367, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		F = al
		G = Y
		H = am
		I = an
		J = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	c7 = *(*int32)(unsafe.Add(a, _consts[63]))
	ao = c7
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16985338, 0)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		F = bb
		G = ao
		H = bd
		I = be
		J = 4
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(av)
	dm = *(*int32)(unsafe.Add(a, uint32(aw)))
	aa = dm
	goto v
w:
	m.StepsLeft = b - 1
	do = Fn8777(m, aa)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ax = aa
		ay = av
		az = bj
		aA = aw
		aB = bl
		aC = bm
		aD = 2
		goto b
	}
	bn = do
	goto x
y:
	m.StepsLeft = b
	return bn
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bf, bg, bh, bi, bj, j, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var P, g, c, t, au, e, f, ag, d, bt, bu, bv, bw, bx, by, bz int32
	var h, bA, bB, av, x, bC, aw, bD, bE, i, bF, Q, bG, ax, ay, az int32
	var ah, bH, bI, bJ, bK, bL, bM, bN, bO, u, bP, bQ, bR, bS, bT, bU int32
	var bV, aA, bW, aB, bX, ai, bY, aC, aD, bZ, b0, b1, b2, b3, b4, b5 int32
	var aE, b6, b7, b8, b9, ca, aj, aF, cb, R, cc, S, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, T, cm, cn, co, cp, cq, cr, cs, ct, aG, aH int32
	var cu, cv, aI, cw, cx, cy, cz, cA, cB, aJ, cC, cD, cE, cF, cG, aK int32
	var cH, aL, A, cI, cJ, aM, v, cK, U, cL, ak, aN, cM, aO, aP, aQ int32
	var aR, B, C, V, aS, al, cN, cO, cP, aT, W, am, cQ, aU, X, D int32
	var cR, aV, aW, cS, aX, cT, cU, cV, cW, cX, aY, cY, cZ, Y, aZ, c0 int32
	var c1, c2, c3, c4, c5, c6, a0, c7, c8, Z, c9, a1, an, da, db, y int32
	var dc, a2, dd, a3, de, df, dg, dh, di, dj, a4, dk, dl, dm, a5, dn int32
	var a6, a7, ao, do, a8, z, dp, dq, dr, aa, E, F, ds, dt, du, dv int32
	var ab, G, H, I, J, dw, dx, ac, dy, dz, dA, a9, ap, aq, ar, as int32
	var dB, dC, ad, dD, dE, dF, ae, K, L, N, O, dG, dH, af, dI, dJ int32
	var dK, ba, bb, bc, bd, be, dL, dM, at, dN, dO, dP, k, l, n, o int32
	var p, q, r, dQ, dR, dS, dT, dU, dV, s, dW, dX, dY int32
	w = 0
	bf = m.G1
	if bf == 2 {
		goto h
	}
	P = l0
	g = l1
	c = l2
	t = l3
	au = w
	e = w
	f = w
	ag = w
	d = w
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	h = w
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	x = au
m:
	bC = m.G1
	aw = 0
	if base.B2i32(bC == aw)|base.B2i32(h == aw) != 0 {
		goto n
	}
	i = ag
o:
	bF = m.G1
	if bF != 0 {
		goto p
	}
	Q = base.B2i32(g == 0)
q:
	bG = m.G1
	if bG == 0 {
		goto r
	}
	ah = Q
s:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
	R = ah
u:
	cc = m.G1
	if cc == 0 {
		goto v
	}
	S = R
w:
	cd = m.G1
	if cd|S != 0 {
		goto x
	}
	A = c >> 1
y:
	cI = m.G1
	if cI == 0 {
		goto z
	}
	aP = S
	aQ = A
	aR = e
	B = f
A:
	C = aP
	V = aQ
	aS = aR
	al = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = m.G1
	if cN == 0 {
		goto C
	}
	W = C
	am = aS
D:
	cQ = m.G1
	if cQ == 0 {
		goto E
	}
	X = W
	D = V
F:
	cR = m.G1
	if cR|X == 0 {
		goto G
	}
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
	a6 = D
I:
	a7 = X
	ao = a6
J:
	do = m.G1
	if do == 0 {
		goto K
	}
	a8 = a7
	z = ao
L:
	dp = m.G1
	if dp == 0 {
		goto M
	}
	aa = a8
	E = am
	F = al
N:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
P:
	du = m.G1
	if du == 0 {
		goto Q
	}
	ab = aa
	G = z
	H = E
	I = B
	J = F
b:
	dw = m.G1
	if dw == 0 {
		goto R
	}
	ac = ab
S:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 5) != 0 {
		goto T
	}
U:
	dA = m.G1
	if dA == 0 {
		goto V
	}
	a9 = ac
	ap = G
	aq = H
	ar = I
	as = J
W:
	dB = m.G1
	if dB == 0 {
		goto X
	}
	ad = a9
Y:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
aa:
	dF = m.G1
	if dF == 0 {
		goto ab
	}
	ae = ad
	K = ap
	L = aq
	N = ar
	O = as
c:
	dG = m.G1
	if dG == 0 {
		goto ac
	}
	af = ae
ad:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(h == 7) != 0 {
		goto ae
	}
af:
	dK = m.G1
	if dK == 0 {
		goto ag
	}
	ba = af
	bb = K
	bc = L
	bd = N
	be = O
ah:
	dL = m.G1
	if dL == 0 {
		goto ai
	}
	at = ba
aj:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(h == 8) != 0 {
		goto ak
	}
al:
	dP = m.G1
	if dP == 0 {
		goto am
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
	j = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bq = *(*int32)(unsafe.Add(a, uint32(j)+28))
	br = *(*int32)(unsafe.Add(a, uint32(j)+32))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	P = bk
	g = bs
	c = bl
	t = bm
	au = bn
	e = bo
	f = bp
	ag = bq
	d = br
	goto i
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = r
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = q
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 36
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
	h = bz
	goto k
l:
	bB = m.G0
	av = bB - 16
	m.G0 = av
	x = av
	goto m
n:
	m.StepsLeft = b - 1
	bD = Fn5333(m, P)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = P
		l = c
		n = e
		o = f
		p = ag
		q = d
		r = 0
		goto a
	}
	i = bD
	goto o
p:
	Q = P
	goto q
r:
	if Q != 0 {
		ab = Q
		G = c
		H = e
		I = f
		J = d
		goto b
	}
	ax = g & 3
	if ax != 0 {
		ab = ax
		G = c
		H = e
		I = f
		J = d
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	az = base.B2i32(ay&31 != 7)
	if ay&31 != 7 {
		ab = az
		G = c
		H = e
		I = f
		J = d
		goto b
	}
	ah = az
	goto s
t:
	bI = m.G1
	if bI == 2 {
		goto an
	}
	u = c
ao:
	bP = m.G1
	if bP == 2 {
		goto ap
	}
	aA = 0
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	ai = u
as:
	bY = m.G1
	aC = 0
	if base.B2i32(bY == aC)|base.B2i32(aA == aC) != 0 {
		goto at
	}
au:
	b0 = m.G1
	if b0 == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cb = m.G1
	if cb == aF {
		k = ah
		l = c
		n = e
		o = f
		p = i
		q = d
		r = aF
		goto a
	}
	R = aj
	goto u
an:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	u = bO
	goto ao
aw:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aD
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + aE
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = ai
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aE
	aj = 0
	goto d
ap:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aA = bV
	goto aq
ar:
	if u&1 != 0 {
		goto ax
	}
	if u == 0 {
		goto e
	}
	if u&2 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB&31 != 10 {
		goto e
	}
	aj = base.B2i32(aB&8192 == 0)
	goto d
ax:
	aj = int32(uint32(u) >> 31)
	goto d
e:
	bX = *(*int32)(unsafe.Add(a, _consts[64]))
	ai = bX
	goto as
at:
	aD = 0
	m.StepsLeft = b - 1
	Fn3993(m, ai, 16829718, aD)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto aw
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if R != 0 {
		a9 = R
		ap = c
		aq = e
		ar = f
		as = d
		goto W
	}
	S = base.B2i32(c&1 == 0)
	goto w
x:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(h == 2) != 0 {
		goto ay
	}
	aL = c
az:
	A = aL
	goto y
ay:
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	T = c
aB:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto aC
	}
	aG = 0
aD:
	if base.B2i32(cm == 0)|base.B2i32(aG == 0) != 0 {
		goto aE
	}
	aI = T
aF:
	cw = m.G1
	if cw == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cH = m.G1
	if cH == 1 {
		k = S
		l = c
		n = e
		o = f
		p = i
		q = d
		r = 2
		goto a
	}
	aL = aK
	goto az
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	T = cl
	goto aB
aH:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aH
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aJ = 4
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aJ
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = T
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aJ
	aK = 0
	goto f
aC:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aG = ct
	goto aD
aE:
	aH = 0
	m.StepsLeft = b - 1
	cu = Fn5926(m, T, aH)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aH
	}
	aI = cu
	goto aF
aG:
	aK = aI
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = A
	cJ = base.B2i32(t == 0)
	if t == 0 {
		ae = cJ
		K = A
		L = e
		N = f
		O = d
		goto c
	}
	aM = t & 3
	if aM != 0 {
		ae = aM
		K = A
		L = e
		N = f
		O = d
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(t)))
	cK = base.B2i32(v&31 != 7)
	if v&31 != 7 {
		ae = cK
		K = v
		L = e
		N = f
		O = d
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U&8192 != 0 {
		goto aI
	}
	cL = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ak = cL
aJ:
	aN = base.B2i32(v&8192 == 0)
	if v&8192 == 0 {
		goto aK
	}
	aO = int32(uint32(v)>>15) & 127
aL:
	if aO != ak {
		ba = U
		bb = v
		bc = aN
		bd = ak
		be = d
		goto ah
	}
	aP = U
	aQ = 0
	aR = aN
	B = g + 12
	goto A
aI:
	ak = int32(uint32(U)>>15) & 127
	goto aJ
aK:
	cM = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aO = cM
	goto aL
C:
	cO = base.B2i32(C&8192 == 0)
	if C&8192 == 0 {
		goto aM
	}
	aT = int32(uint32(C)>>15) & 127
aN:
	W = base.B2i32(V < aT)
	am = cO
	goto D
aM:
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	aT = cP
	goto aN
E:
	if W != 0 {
		a8 = W
		z = V
		goto L
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	X = base.B2i32(1073741823 < uint32(aU))
	D = aU
	goto F
G:
	aV = 1
	aW = D << (uint(aV) % 32)
	a7 = aW
	ao = aW | aV
	goto J
H:
	aX = 0
	cT = m.G1
	if cT == 2 {
		goto aO
	}
	Y = D
	aZ = aX
aP:
	c0 = m.G1
	if c0 == 2 {
		goto aQ
	}
	a0 = aX
aR:
	c7 = m.G1
	if c7 == 0 {
		goto aS
	}
	Z = aZ
aT:
	c9 = m.G1
	a1 = 0
	if base.B2i32(c9 == a1)|base.B2i32(a0 == a1) != 0 {
		goto aU
	}
	y = Z
aV:
	dc = m.G1
	if dc == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dn = m.G1
	if dn == 1 {
		k = X
		l = D
		n = am
		o = B
		p = i
		q = al
		r = 3
		goto a
	}
	a6 = a5
	goto I
aO:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Y = cY
	aZ = cZ
	goto aP
aX:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = Y
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = Z
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	a5 = 0
	goto g
aQ:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	a0 = c6
	goto aR
aS:
	c8 = *(*int32)(unsafe.Add(a, _consts[65]))
	Z = c8
	goto aT
aU:
	an = 1
	m.StepsLeft = b - 1
	da = Fn3252(m, Z, an, an)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == an {
		goto aX
	}
	y = da
	goto aV
aW:
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if a2&16384 != 0 {
		goto aY
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = Y
	a3 = 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = a3
	a5 = y
	goto g
aY:
	*(*int32)(unsafe.Add(a, uint32(y))) = a2&-16744449 | 32768
	a3 = Y
	goto aZ
K:
	m.G0 = x + 16
	m.StepsLeft = b
	return ao
M:
	m.StepsLeft = b - 1
	dq = Fn3087(m, g, z)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	dr = Fn3087(m, t, z)
	a = m.M
	b = m.StepsLeft
	aa = dq
	E = x + 12
	F = dr
	goto N
O:
	m.StepsLeft = b - 1
	Fn5402(m, i, aa, E, F)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		k = aa
		l = z
		n = E
		o = B
		p = i
		q = F
		r = 4
		goto a
	}
	goto P
Q:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	C = dv
	V = z + 1
	aS = E
	al = F
	goto B
R:
	dx = *(*int32)(unsafe.Add(a, _consts[56]))
	ac = dx
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16984315, 0)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		k = ac
		l = G
		n = H
		o = I
		p = i
		q = J
		r = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	dC = *(*int32)(unsafe.Add(a, _consts[56]))
	ad = dC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, ad, 16985885, 0)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		k = ad
		l = ap
		n = aq
		o = ar
		p = i
		q = as
		r = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	dH = *(*int32)(unsafe.Add(a, _consts[56]))
	af = dH
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16984279, 0)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		k = af
		l = K
		n = L
		o = N
		p = i
		q = O
		r = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	dM = *(*int32)(unsafe.Add(a, _consts[56]))
	at = dM
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16985437, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = at
		l = bb
		n = bc
		o = bd
		p = i
		q = be
		r = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5385(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aR, aS, aT, aU, aV, o, aW, aX, aY, aZ, a0, a1, a2, c, A int32
	var ar, f, B, as, h, a3, a4, a5, a6, a7, a8, a9, i, ba, bb, at int32
	var x, j, bc, bd, au, av, W, I, g, be, J, X, Y, bf, aw, bg int32
	var bh, ax, bi, ay, bj, az, K, k, C, bk, bl, aA, bm, L, bn, bo int32
	var bp, aB, bq, aC, d, y, l, br, bs, bt, e, bu, bv, aD, aE, Z int32
	var N, O, bw, P, aa, ab, bx, by, bz, aF, bA, aG, bB, aH, aI, aJ int32
	var aK, Q, R, S, bC, T, bD, aL, bE, bF, aM, bG, bH, aN, bI, bJ int32
	var ac, ad, ae, af, aO, bK, bL, ag, aP, z, D, E, F, G, H, bM int32
	var bN, bO, aQ, ah, ai, aj, ak, al, bP, bQ, U, bR, bS, bT, am, an int32
	var ao, V, ap, aq, bU, bV, bW, p, q, r, s, t, u, v, bX, bY int32
	var bZ, b0, b1, b2, w, b3, b4, b5 int32
	n = 0
	aR = m.G1
	if aR == 2 {
		goto e
	}
	c = l0
	A = n
	ar = n
	f = n
	B = n
	as = n
	h = n
f:
	a3 = m.G1
	if a3 == 2 {
		goto g
	}
	i = n
h:
	ba = m.G1
	if ba == 0 {
		goto i
	}
	x = ar
	j = as
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	W = A
	I = x
	g = B
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	Y = W
n:
	bf = m.G1
	aw = 0
	if base.B2i32(bf == aw)|base.B2i32(i == aw) != 0 {
		goto o
	}
p:
	bh = m.G1
	if bh == 0 {
		goto q
	}
	ax = Y
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	K = c
	k = ax
	C = I
t:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	L = K
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
	d = L
	y = C
	l = h
x:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	e = f
z:
	bu = m.G1
	if bu == 0 {
		goto A
	}
	Z = k
	N = y
	O = g
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	ab = Z
D:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
F:
	bz = m.G1
	if bz == 0 {
		goto G
	}
	aF = ab
H:
	bA = m.G1
	if bA == 0 {
		goto I
	}
	z = d
	D = aF
	E = N
	F = e
	G = O
	H = l
b:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
K:
	bO = m.G1
	if bO == 0 {
		goto L
	}
	aQ = z
	ah = D
	ai = E
	aj = F
	ak = G
	al = H
M:
	bP = m.G1
	if bP == 0 {
		goto N
	}
	U = aQ
O:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 5) != 0 {
		goto P
	}
Q:
	bT = m.G1
	if bT == 0 {
		goto R
	}
	am = U
	an = ah
	ao = ai
	V = aj
	ap = ak
	aq = al
c:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 6) != 0 {
		goto S
	}
T:
	bW = m.G1
	if bW == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 28
	aV = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	c = aW
	A = aX
	ar = aY
	f = a2
	B = aZ
	as = a0
	h = a1
	goto f
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = v
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = p
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = u
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 28
	m.StepsLeft = b
	return 0
g:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto h
i:
	bb = m.G0
	at = bb - 16
	m.G0 = at
	x = base.B2i32(c == 0)
	j = at
	goto j
k:
	if x != 0 {
		z = c
		D = A
		E = x
		F = f
		G = B
		H = h
		goto b
	}
	if c&3 != 0 {
		z = c
		D = A
		E = x
		F = f
		G = B
		H = h
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd&31 != 12 {
		z = c
		D = A
		E = x
		F = f
		G = B
		H = h
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	av = au & -2
	W = av
	I = av
	g = au
	goto l
m:
	J = W
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 17969552 {
		ax = J
		goto r
	}
	X = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if X != 0 {
		J = X
		goto V
	}
	Y = X
	goto n
o:
	m.StepsLeft = b - 1
	Fn4019(m, I, 17969552)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		p = c
		q = Y
		r = I
		s = f
		t = g
		u = h
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ay = c + 20
	if g&1 == 0 {
		goto W
	}
	az = ay
X:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
	K = az
	k = j + 12
	C = j + 8
	goto t
W:
	bj = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bj
	goto X
u:
	m.StepsLeft = b - 1
	bl = Fn5324(m, K, k, C)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bm = m.G1
	if bm == aA {
		p = K
		q = k
		r = C
		s = f
		t = g
		u = h
		v = aA
		goto a
	}
	L = bl
	goto v
w:
	bo = base.B2i32(L == 0)
	if L == 0 {
		aQ = bo
		ah = k
		ai = C
		aj = f
		ak = g
		al = h
		goto M
	}
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bq = *(*int32)(unsafe.Add(a, _consts[66]))
	if uint32(aB) < uint32(bq) {
		goto Y
	}
	aC = 4
Z:
	d = aB
	y = aC
	l = bp
	goto x
Y:
	aC = 2
	goto Z
y:
	m.StepsLeft = b - 1
	bs = Fn5319(m, 0, d, y)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		p = d
		q = k
		r = y
		s = f
		t = g
		u = l
		v = 2
		goto a
	}
	e = bs
	goto z
A:
	if e&3 != 0 {
		am = d
		an = k
		ao = y
		V = e
		ap = g
		aq = l
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	if bv&31 != 12 {
		am = d
		an = k
		ao = y
		V = e
		ap = g
		aq = l
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aE = aD & -2
	Z = aE
	N = aE
	O = aD
	goto B
C:
	P = Z
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 17969552 {
		aF = P
		goto H
	}
	aa = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aa != 0 {
		P = aa
		goto aa
	}
	ab = aa
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, N, 17969552)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		p = d
		q = ab
		r = N
		s = e
		t = O
		u = l
		v = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aG = e + 20
	if O&1 == 0 {
		goto ab
	}
	aH = aG
ac:
	if d == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = d & 3
	aK = 0
	if 4 <= uint32(d) {
		goto ad
	}
	ad = aK
ae:
	ae = ad + l
	af = ad + aI
	aO = aJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	bL = bK ^ -1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bL)
	ag = 1
	aP = aO - ag
	if aP != 0 {
		ae = ae + ag
		af = af + ag
		aO = aP
		goto af
	}
d:
	m.G0 = j + 16
	m.StepsLeft = b
	return e
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = bB
	goto ac
ad:
	Q = aK
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = Q + aI
	S = Q + l
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	T = -1
	bD = bC ^ T
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(bD)
	aL = 1
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(S+aL))))
	bF = bE ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aL))) = uint8(bF)
	aM = 2
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(S+aM))))
	bH = bG ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aM))) = uint8(bH)
	aN = 3
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(S+aN))))
	bJ = bI ^ T
	*(*uint8)(unsafe.Add(a, uint32(R+aN))) = uint8(bJ)
	ac = Q + 4
	if d&-4 != ac {
		Q = ac
		goto ag
	}
	if aJ == 0 {
		goto d
	}
	ad = ac
	goto ae
J:
	m.StepsLeft = b - 1
	Fn4020(m, z, 16829911)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		p = z
		q = D
		r = E
		s = F
		t = G
		u = H
		v = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	bQ = *(*int32)(unsafe.Add(a, _consts[67]))
	U = bQ
	goto O
P:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		p = U
		q = ah
		r = ai
		s = aj
		t = ak
		u = al
		v = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn4020(m, V, 16829911)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		p = am
		q = an
		r = ao
		s = V
		t = ap
		u = aq
		v = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aI, aJ, aK, aL, aM, f, aN, aO, aP, aQ, aR, aS, aT, aU, d int32
	var n, g, k, c, X, Y, Z, aV, aW, aX, aY, aZ, a0, a1, r, a2 int32
	var a3, aa, ab, a4, a5, ac, D, ad, ae, af, ag, a6, a7, ah, a8, a9 int32
	var E, ai, s, aj, ba, t, ak, h, e, bb, al, bc, F, am, bd, G int32
	var be, u, bf, bg, an, bh, H, o, v, p, bi, ao, bj, bk, I, bl int32
	var i, w, x, bm, bn, ap, bo, J, y, z, bp, bq, aq, br, ar, K int32
	var q, as, bs, L, at, N, O, bt, P, au, av, aw, bu, bv, ax, bw int32
	var bx, A, B, ay, az, aA, by, bz, aB, aC, aD, Q, bA, bB, bC, R int32
	var aE, aF, aG, bD, bE, bF, S, T, U, V, W, bG, bH, bI, bJ, bK int32
	var bL, j, bM, bN, bO int32
	var C, aH int64
	l = 0
	aI = m.G1
	if aI == 2 {
		goto f
	}
	d = l0
	n = l1
	g = l2
	k = l3
	c = l4
	X = l
	Y = l
	Z = l
g:
	aV = m.G1
	if aV == 2 {
		goto h
	}
	r = l
i:
	a2 = m.G1
	if a2 == 0 {
		goto j
	}
	t = X
	ak = l
	h = Y
	e = Z
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	o = g
	v = t
	p = h
m:
	bi = m.G1
	ao = 0
	if base.B2i32(bi == ao)|base.B2i32(r == ao) != 0 {
		goto n
	}
	I = v
o:
	bl = m.G1
	if bl == 0 {
		K = o
		q = I
		as = p
		goto p
	}
	i = o
	w = I
	x = p
a:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	y = w
	z = x
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(r == 1) != 0 {
		goto s
	}
	ar = y
t:
	K = i
	q = ar
	as = z
p:
	bs = m.G1
	if bs == 0 {
		goto u
	}
	N = n
	O = as
v:
	bt = m.G1
	if bt == 0 {
		goto w
	}
	R = N
	aE = K
	aF = q
	aG = O
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(r == 2) != 0 {
		goto y
	}
c:
	bF = m.G1
	if bF == 0 {
		goto z
	}
A:
	m.StepsLeft = b
	return
f:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 32
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	d = aN
	n = aO
	g = aP
	k = aQ
	c = aR
	X = aS
	Y = aT
	Z = aU
	goto g
b:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = W
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = e
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 32
	m.StepsLeft = b
	return
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	r = a1
	goto i
j:
	a3 = m.G0
	aa = a3 - 32
	m.G0 = aa
	if c == 0 {
		s = d
		goto d
	}
	if c&1 != 0 {
		goto B
	}
	D = d
	ad = c
C:
	if c == 1 {
		s = D
		goto d
	}
	ae = D
	af = ad
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = 4
	a6 = *(*int32)(unsafe.Add(a, uint32(ae+ag)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+104)))
	ah = *(*int32)(unsafe.Add(a, uint32(a7+ag)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah+86))))
	if a8&32 != 0 {
		goto E
	}
	E = 0
F:
	ai = af - 2
	if ai != 0 {
		ae = E
		af = ai
		goto D
	}
	s = E
d:
	aj = *(*int32)(unsafe.Add(a, uint32(s+4)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(aj+86))))
	t = s
	ak = base.B2i32(ba&32 == 0)
	h = aj
	e = aa
	goto k
B:
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86))))
	if a4&32 != 0 {
		goto G
	}
	ac = 0
H:
	D = ac
	ad = c - 1
	goto C
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(ab+104)))
	ac = a5
	goto H
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(ah+104)))
	E = a9
	goto F
l:
	if ak == 0 {
		goto I
	}
J:
	C = *(*int64)(unsafe.Add(a, uint32(h+16)))
	F = base.I32_wrap_i64(C)
	aH = C & 1
	if aH == 0 {
		goto K
	}
	am = h + 17
L:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bd&64 == 0 {
		i = g
		w = F
		x = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aH == 0 {
		goto M
	}
	if C&16384 == 0 {
		u = 0
		goto e
	}
	u = base.I32_wrap_i64(int64(uint64(C)>>40))&255 - 1
e:
	bf = base.B2i32(G-u != k)
	if G-u != k {
		i = g
		w = bf
		x = G
		goto a
	}
	if g != 0 {
		goto N
	}
	an = -1
O:
	bh = *(*int32)(unsafe.Add(a, uint32(g+20)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c<<(uint(H)%32) | H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k<<(uint(H)%32) + 5
	o = e + 16
	v = an
	p = bh
	goto m
I:
	al = *(*int32)(unsafe.Add(a, uint32(h+108)))
	bc = base.B2i32(t != al)
	if t != al {
		i = g
		w = bc
		x = h
		goto a
	}
	goto J
K:
	am = F
	goto L
M:
	be = *(*int32)(unsafe.Add(a, uint32(F+20)))
	u = be
	goto e
N:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	an = bg >> 15
	goto O
n:
	m.StepsLeft = b - 1
	bj = Fn5417(m, d, v, p, 30, 2, o)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		S = n
		T = o
		U = v
		V = p
		W = 0
		goto b
	}
	I = bj
	goto o
q:
	if i != 0 {
		goto P
	}
	ap = -1
Q:
	bo = *(*int32)(unsafe.Add(a, uint32(i+20)))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c<<(uint(J)%32) | J
	*(*int32)(unsafe.Add(a, uint32(e))) = k<<(uint(J)%32) + 5
	y = ap
	z = bo
	goto r
P:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	ap = bn >> 15
	goto Q
s:
	m.StepsLeft = b - 1
	bq = Fn5417(m, d, y, z, 28, 2, e)
	a = m.M
	b = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		S = n
		T = i
		U = y
		V = z
		W = aq
		goto b
	}
	ar = bq
	goto t
u:
	L = n + 12
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = at
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(at+4))) = q
	N = base.B2i32(c <= 0)
	O = L
	goto v
w:
	if N != 0 {
		goto c
	}
	if c != 1 {
		goto R
	}
	ay = K
	az = d
	aA = O
S:
	by = *(*int32)(unsafe.Add(a, uint32(az+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by+104)))
	aB = ay
	aC = bz
	aD = aA
T:
	Q = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	bA = *(*int32)(unsafe.Add(a, uint32(Q+24)))
	bB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bC = *(*int32)(unsafe.Add(a, uint32(bA+(bB-k)<<2)))
	R = bC
	aE = aB
	aF = Q
	aG = aD
	goto x
R:
	P = c & 1
	au = d
	av = c & 2147483646
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = 4
	bu = *(*int32)(unsafe.Add(a, uint32(au+aw)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+104)))
	ax = *(*int32)(unsafe.Add(a, uint32(bv+aw)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ax+86))))
	if bw&32 != 0 {
		goto V
	}
	A = 0
W:
	B = av - 2
	if B != 0 {
		au = A
		av = B
		goto U
	}
	if P == 0 {
		aB = P
		aC = A
		aD = B
		goto T
	}
	ay = P
	az = A
	aA = B
	goto S
V:
	bx = *(*int32)(unsafe.Add(a, uint32(ax+104)))
	A = bx
	goto W
y:
	m.StepsLeft = b - 1
	Fn5427(m, d, c, R)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		S = R
		T = aE
		U = aF
		V = aG
		W = 2
		goto b
	}
	goto c
z:
	m.G0 = e + 32
	goto A
}
func Fn5494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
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
	cA = Fn4475(m, aU, 12)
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
	c5 = Fn4475(m, a0, 52)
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
	dk = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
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
	Fn4013(m, 16904414, c)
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
	dt = Fn5493(m, u, v, w, 0)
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
	bU = Fn9592(m, bb, ba-bb)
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
	a8 = Fn9322(m, am, 10, L-am)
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
	dB = Fn9259(m, N, 3125, F)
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
	Fn5496(m, c+16, c+72, an)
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
	dY = Fn9340(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, dW)
	a = m.M
	b = m.StepsLeft
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if dZ != 1 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d+120)))
	m.StepsLeft = b - 1
	Fn4541(m, d0)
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
	Fn9185(m, d1)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bg != 0 {
		goto bd
	}
be:
	d2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9300(m, d2)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = bh
	R = base.B2i32(bh == 0)
	goto a0
bb:
	m.StepsLeft = b - 1
	Fn9369(m, bf)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn9579(m, bg)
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
	Fn7578(m, S, Q)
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
	Fn7578(m, at, ar)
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
	eI = Fn9340(m, eH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, eG)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+128))))
	if eJ != 1 {
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e+120)))
	m.StepsLeft = b - 1
	Fn4541(m, eK)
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
	Fn9185(m, eL)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bu != 0 {
		goto bx
	}
by:
	eM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn9300(m, eM)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(e+28)))
	W = bv
	X = base.B2i32(bv == 0)
	goto bk
bv:
	m.StepsLeft = b - 1
	Fn9369(m, bt)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn9579(m, bu)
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
	Fn7578(m, Y, W)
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
	Fn7578(m, aA, ay)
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
	e7 = *(*int32)(unsafe.Add(a, _consts[60]))
	Z = e7
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, Z, 16901678, 0)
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
	fw = Fn9340(m, fv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, fu)
	a = m.M
	b = m.StepsLeft
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if fx != 1 {
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn4541(m, fy)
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
	Fn9185(m, fz)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bI != 0 {
		goto bR
	}
bS:
	fA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn9300(m, fA)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ac = bJ
	ad = base.B2i32(bJ == 0)
	goto bE
bP:
	m.StepsLeft = b - 1
	Fn9369(m, bH)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn9579(m, bI)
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
	Fn7578(m, ae, ac)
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
	Fn7578(m, aI, aG)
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
	Fn4134(m, aK, 6, 10)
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
func Fn5570(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, aU, S, l, ad, ae, af, ag, ah, ai, T, U, V, aV, aW, aX int32
	var aY, aZ, a0, a1, q, a2, a3, i, aj, c, W, ak, al, am, r, s int32
	var j, X, a4, an, ao, a5, a6, y, z, Y, A, e, B, C, a7, ap int32
	var a8, a9, aq, ba, Z, bb, ar, t, u, v, p, as, at, au, w, bc int32
	var bd, be, bf, bg, av, bh, D, n, o, bi, bj, aw, bk, aa, bl, ab int32
	var bm, ax, bn, E, bo, bp, bq, ay, f, az, br, aA, aB, aC, x, k int32
	var ac, bs, bt, bu, F, G, H, bv, bw, bx, aD, by, aE, bz, I, J int32
	var K, L, N, O, P, Q, R, bA, bB, bC, bD, bE, bF, g, bG, bH int32
	var bI int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto e
	}
	S = l0
	l = l1
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	T = h
	U = h
	V = h
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	q = h
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	y = S
	z = ad
	Y = ae
	A = af
	e = ag
	B = ah
	C = ai
j:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(q == ap) != 0 {
		goto k
	}
	aq = y
l:
	ba = m.G1
	if ba != 0 {
		goto m
	}
	Z = base.B2i32(B <= 0)
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	ar = Z
	t = T
	u = U
	v = V
p:
	p = ar
	as = z
	at = Y
	au = A
	w = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto r
	}
	D = as
	n = at
	o = au
s:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	aa = D
u:
	bl = m.G1
	if bl != 0 {
		goto v
	}
	ab = base.B2i32(aa == 0)
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	E = ab
y:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
	ay = o
A:
	f = E
	az = ay
B:
	br = m.G1
	if br == 0 {
		goto C
	}
	F = f
	G = n
	H = az
D:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(q == 3) != 0 {
		goto E
	}
	aD = F
F:
	by = m.G1
	if by == 0 {
		goto G
	}
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
e:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 44
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	S = aK
	l = aU
	ad = aL
	ae = aM
	af = aN
	ag = aO
	ah = aP
	ai = aQ
	T = aR
	U = aS
	V = aT
	goto f
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = R
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = Q
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 44
	m.StepsLeft = b
	return
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	q = a1
	goto h
i:
	a3 = m.G0
	i = a3 - 32
	m.G0 = i
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if aj&8192 != 0 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if 128 <= uint32(c) {
		goto K
	}
	W = c
L:
	r = W
	s = W
	j = 0
b:
	X = 1
	a4 = (r<<(uint(X)%32) | X) << (uint(j) % 32)
	*(*uint8)(unsafe.Add(a, uint32(i-j+19))) = uint8(a4)
	an = j ^ -1
	ao = S + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	y = a6
	z = j + X
	Y = an
	A = an + i + 20
	e = i
	B = s
	C = ao
	goto j
K:
	*(*uint8)(unsafe.Add(a, uint32(i)+19)) = uint8(c)
	ak = int32(uint32(c) >> 8)
	if uint32(c) < 16384 {
		r = ak
		s = c
		j = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+18)) = uint8(ak)
	al = int32(uint32(c) >> 16)
	if uint32(c) < 2097152 {
		r = al
		s = c
		j = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+17)) = uint8(al)
	am = int32(uint32(c) >> 24)
	if uint32(c) < 268435456 {
		r = am
		s = c
		j = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(am)
	r = 0
	s = c
	j = 4
	goto b
J:
	W = int32(uint32(aj)>>15) & 127
	goto L
k:
	m.StepsLeft = b - 1
	a8 = Fn7565(m, y, A, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		I = y
		J = z
		K = Y
		L = A
		N = B
		O = T
		P = U
		Q = V
		R = 0
		goto a
	}
	aq = a8
	goto l
m:
	Z = aq
	goto n
o:
	if Z != 0 {
		goto d
	}
	ar = 0
	t = l + 12
	u = e + 32
	v = l + 20
	goto p
r:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	be = *(*int32)(unsafe.Add(a, uint32(bd+4)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bf&32 != 0 {
		goto M
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	av = bg
N:
	bh = *(*int32)(unsafe.Add(a, uint32(av+p)))
	D = e + 20
	n = be
	o = bh
	goto s
M:
	av = t
	goto N
t:
	m.StepsLeft = b - 1
	bj = Fn7464(m, n, o, D)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bk = m.G1
	if bk == aw {
		I = p
		J = D
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = aw
		goto a
	}
	aa = bj
	goto u
v:
	ab = aa
	goto w
x:
	if ab == 0 {
		goto O
	}
P:
	bn = *(*int32)(unsafe.Add(a, uint32(n+12)))
	E = bn
	goto y
O:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if 0 <= ax {
		f = ax
		az = o
		goto B
	}
	goto P
z:
	m.StepsLeft = b - 1
	bp = Fn7467(m, n, o, E)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		I = p
		J = E
		K = n
		L = o
		N = w
		O = t
		P = u
		Q = v
		R = 2
		goto a
	}
	ay = bp
	goto A
C:
	if uint32(f) < 128 {
		x = f
		k = 0
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+31)) = uint8(f)
	aA = int32(uint32(f) >> 8)
	if uint32(f) < 16384 {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+30)) = uint8(aA)
	aB = int32(uint32(f) >> 16)
	if uint32(f) < 2097152 {
		goto R
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+29)) = uint8(aB)
	aC = int32(uint32(f) >> 24)
	if uint32(f) < 268435456 {
		goto S
	}
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(aC)
	x = 0
	k = 4
c:
	ac = 1
	bs = (x<<(uint(ac)%32) | ac) << (uint(k) % 32)
	*(*uint8)(unsafe.Add(a, uint32(e-k+31))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	F = bu
	G = k + ac
	H = u + (k ^ -1)
	goto D
Q:
	x = aA
	k = 1
	goto c
R:
	x = aB
	k = 2
	goto c
S:
	x = aC
	k = 3
	goto c
E:
	m.StepsLeft = b - 1
	bw = Fn7565(m, F, H, G)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		I = p
		J = F
		K = G
		L = H
		N = w
		O = t
		P = u
		Q = v
		R = 3
		goto a
	}
	aD = bw
	goto F
G:
	aE = w - 1
	if aE != 0 {
		p = p + 4
		as = aD
		at = G
		au = H
		w = aE
		goto q
	}
	goto d
H:
	m.G0 = e + 32
	goto I
}
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bb, bc, bd, be, bf, d, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, j, l, G, y, z, A, H, aD, aE, n, br, bs, bt int32
	var bu, bv, bw, bx, I, by, bz, J, B, aF, bA, bB, Y, bC, aG, bD int32
	var Z, aH, o, bE, aI, bF, aa, f, bG, aJ, bH, ab, ac, bI, ad, bJ int32
	var aK, bK, bL, aL, bM, p, K, bN, ae, g, bO, aM, bP, af, ag, bQ int32
	var ah, bR, aN, bS, bT, aO, bU, q, r, ai, aj, ak, h, bV, aP, bW int32
	var al, am, bX, an, bY, aQ, bZ, b0, aR, b1, s, L, N, aS, aT, C int32
	var O, D, E, aU, c, t, F, b2, b3, aV, ao, i, b4, aW, b5, ap int32
	var aq, b6, ar, b7, aX, b8, b9, aY, ca, u, P, aZ, as, v, cb, a0 int32
	var a1, cc, cd, ce, Q, R, at, cf, S, au, cg, a2, ch, a3, a4, ci int32
	var w, T, U, cj, ck, a5, cl, V, cm, a6, a7, a8, cn, co, av, W int32
	var aw, cp, X, cq, cr, cs, a9, ax, ay, ct, ba, cu, az, aA, aB, aC int32
	var cv, cw, cx, cy, cz, cA, e, cB, cC, cD int32
	x = 0
	bb = m.G1
	if bb == 2 {
		goto v
	}
	k = l0
	j = l1
	l = l2
	G = l3
	y = l4
	z = l5
	A = l6
	H = l7
	aD = x
	aE = x
	n = x
w:
	br = m.G1
	if br == 2 {
		goto x
	}
	I = x
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	aU = x
	c = aD
	t = aE
	F = n
A:
	b2 = m.G1
	if b2 == 0 {
		goto B
	}
	v = t
C:
	cb = m.G1
	a0 = 0
	if base.B2i32(cb == a0)|base.B2i32(I == a0) != 0 {
		goto D
	}
E:
	cd = m.G1
	if cd == 0 {
		goto F
	}
	T = j
	U = F
G:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(I == 1) != 0 {
		goto H
	}
	V = T
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	av = V
	W = v
	aw = U
n:
	cp = m.G1
	if cp != 0 {
		goto K
	}
	X = c + 28
L:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(I == 2) != 0 {
		goto M
	}
	a9 = X
N:
	ax = a9
	ay = W
o:
	ct = m.G1
	if ct == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 44
	bf = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bg
	j = bq
	l = bh
	G = bi
	y = bj
	z = bk
	A = bl
	H = bm
	aD = bn
	aE = bo
	n = bp
	goto w
g:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aC
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aB
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 44
	m.StepsLeft = b
	return 0
x:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	I = bx
	goto y
z:
	bz = m.G0
	J = bz - 32
	m.G0 = J
	B = 1
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = B
	if k == 0 {
		D = B
		E = n
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if uint32(aF) < 2 {
		D = B
		E = n
		goto f
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if bA&96 != 32 {
		D = B
		E = n
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(bB+aF<<2-4)))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if bC != 91 {
		D = B
		E = n
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y+16)))
	if aG != 0 {
		goto P
	}
	aT = n
Q:
	C = 0
	O = aT
h:
	*(*int32)(unsafe.Add(a, uint32(J)+28)) = C
	D = C
	E = O
f:
	aU = base.B2i32(j == 0)
	c = J
	t = D
	F = E
	goto A
P:
	bD = *(*int32)(unsafe.Add(a, uint32(Y+20)))
	Z = bD
	aH = aG
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(Z)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	switch bE - 8 {
	case 0:
		goto S
	case 1:
		goto T
	default:
		N = o
	}
i:
	aS = aH - 1
	if aS != 0 {
		Z = Z + 4
		aH = aS
		goto R
	}
	aT = N
	goto Q
T:
	ai = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = base.B2i32(ai == 0)
	if ai == 0 {
		N = aj
		goto i
	}
	ak = 0
	h = ai
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	switch bV - 6 {
	case 0:
		goto U
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		s = ak
		goto a
	case 31:
		goto V
	case 64:
		goto W
	case 79:
		goto X
	case 80:
		goto Y
	case 81:
		goto Z
	}
	s = 1
a:
	L = s
j:
	if L == 0 {
		N = aj
		goto i
	}
	C = 1
	O = aj
	goto h
S:
	aI = 1
	bF = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aa = 0
	f = bF
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	switch bG - 6 {
	case 0:
		goto aa
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		p = aa
		goto b
	case 31:
		goto ab
	case 64:
		goto ac
	case 79:
		goto ad
	case 80:
		goto ae
	case 81:
		goto af
	}
	p = 1
b:
	K = p
k:
	if K != 0 {
		C = aI
		O = o
		goto h
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ae = 0
	g = bN
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	switch bO - 6 {
	case 0:
		goto ag
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		q = ae
		goto c
	case 31:
		goto ah
	case 64:
		goto ai
	case 79:
		goto aj
	case 80:
		goto ak
	case 81:
		goto al
	}
	q = 1
c:
	r = q
l:
	if r != 0 {
		C = aI
		O = r
		goto h
	}
	N = r
	goto i
ac:
	bM = *(*int32)(unsafe.Add(a, uint32(f+16)))
	f = bM
	goto q
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aL != 0 {
		f = aL
		goto q
	}
	p = aa
	goto b
ad:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	K = int32(uint32(bL&32) >> 5)
	goto k
af:
	aK = 2
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(f+aK))))
	K = int32(uint32(bK&4) >> (uint(aK) % 32))
	goto k
ae:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	K = base.B2i32(bJ&16 == 0)
	goto k
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aJ == 0 {
		p = aa
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+20)))
	ab = bH
	ac = aJ - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.StepsLeft = b - 1
	ad = Fn5624(m, bI)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		p = ad
		goto b
	}
	if ac != 0 {
		ab = ab + 4
		ac = ac - 1
		goto am
	}
	p = ad
	goto b
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(g+16)))
	g = bU
	goto r
ah:
	aO = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aO != 0 {
		g = aO
		goto r
	}
	q = ae
	goto c
aj:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	r = int32(uint32(bT&32) >> 5)
	goto l
al:
	aN = 2
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(g+aN))))
	r = int32(uint32(bS&4) >> (uint(aN) % 32))
	goto l
ak:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	r = base.B2i32(bR&16 == 0)
	goto l
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aM == 0 {
		q = ae
		goto c
	}
	bP = *(*int32)(unsafe.Add(a, uint32(g+20)))
	af = bP
	ag = aM - 1
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(af)))
	m.StepsLeft = b - 1
	ah = Fn5624(m, bQ)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		q = ah
		goto c
	}
	if ag != 0 {
		af = af + 4
		ag = ag - 1
		goto an
	}
	q = ah
	goto c
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	h = b1
	goto p
V:
	aR = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aR != 0 {
		h = aR
		goto p
	}
	s = ak
	goto a
X:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	L = int32(uint32(b0&32) >> 5)
	goto j
Z:
	aQ = 2
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(h+aQ))))
	L = int32(uint32(bZ&4) >> (uint(aQ) % 32))
	goto j
Y:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	L = base.B2i32(bY&16 == 0)
	goto j
U:
	aP = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if aP == 0 {
		s = ak
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h+20)))
	al = bW
	am = aP - 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(al)))
	m.StepsLeft = b - 1
	an = Fn5624(m, bX)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		s = an
		goto a
	}
	if am != 0 {
		al = al + 4
		am = am - 1
		goto ao
	}
	s = an
	goto a
B:
	if aU != 0 {
		av = j
		W = t
		aw = F
		goto n
	}
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if b3 != 12 {
		av = j
		W = t
		aw = F
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+16)))
	if aV == 0 {
		as = t
		goto s
	}
	ao = 0
	i = aV
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	switch b4 - 6 {
	case 0:
		goto ap
	default:
	case 4, 24, 36, 46, 49, 57, 63, 74, 77, 87, 91, 102, 106, 118, 120, 128, 136, 138, 139:
		u = ao
		goto d
	case 31:
		goto aq
	case 64:
		goto ar
	case 79:
		goto as
	case 80:
		goto at
	case 81:
		goto au
	}
	u = 1
d:
	P = u
m:
	if P == 0 {
		as = t
		goto s
	}
	aZ = 3
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ
	as = aZ
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	v = as
	goto C
ar:
	ca = *(*int32)(unsafe.Add(a, uint32(i+16)))
	i = ca
	goto t
aq:
	aY = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aY != 0 {
		i = aY
		goto t
	}
	u = ao
	goto d
as:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+3))))
	P = int32(uint32(b9&32) >> 5)
	goto m
au:
	aX = 2
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(i+aX))))
	P = int32(uint32(b8&4) >> (uint(aX) % 32))
	goto m
at:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	P = base.B2i32(b7&16 == 0)
	goto m
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if aW == 0 {
		u = ao
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	ap = b5
	aq = aW - 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.StepsLeft = b - 1
	ar = Fn5624(m, b6)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		u = ar
		goto d
	}
	if aq != 0 {
		ap = ap + 4
		aq = aq - 1
		goto av
	}
	u = ar
	goto d
D:
	a1 = 0
	m.StepsLeft = b - 1
	Fn5444(m, y, j, c, a1, A)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		az = j
		aA = v
		aB = F
		aC = a1
		goto g
	}
	goto E
F:
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ce | 2
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if R == 0 {
		w = Q
		goto e
	}
	at = R
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cf = *(*int32)(unsafe.Add(a, uint32(at)))
	S = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if cf&-2 == 2 {
		goto ax
	}
	if S != 0 {
		at = S
		goto aw
	}
	w = Q
e:
	T = c + 28
	U = w
	goto G
ax:
	if S != 0 {
		goto ay
	}
az:
	ch = *(*int32)(unsafe.Add(a, uint32(R)))
	if ch != 2 {
		w = Q
		goto e
	}
	a3 = 0
	a4 = R + 12
	ci = *(*int32)(unsafe.Add(a, uint32(a4)))
	if ci != 30 {
		w = a3
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 32
	w = a3
	goto e
ay:
	au = S
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if cg&-2 == 2 {
		w = Q
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if a2 != 0 {
		au = a2
		goto aA
	}
	goto az
H:
	m.StepsLeft = b - 1
	ck = Fn5625(m, k, l, U, G, T, y, z, A, H)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cl = m.G1
	if cl == a5 {
		az = T
		aA = v
		aB = U
		aC = a5
		goto g
	}
	V = ck
	goto I
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a6 == 0 {
		ax = V
		ay = v
		goto o
	}
	a7 = z + 12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8+4))) = a6
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(co+8))) = a8
	ax = V
	ay = v
	goto o
K:
	X = av
	goto L
M:
	m.StepsLeft = b - 1
	cr = Fn5625(m, k, l, 0, G, X, y, z, A, H)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		az = X
		aA = W
		aB = aw
		aC = 2
		goto g
	}
	a9 = cr
	goto N
O:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if ba&1 == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ay == cu {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ba | 4096
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return ax
}
func Fn5843(m *base.Module, l0 int32, l1 int32) int32 {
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
	bp = Fn6117(m, w)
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
	ax = *(*int32)(unsafe.Add(a, _consts[69]))
	k = ax
	goto o
p:
	m.StepsLeft = c - 1
	Fn3993(m, k, 16805694, 0)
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
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Q
	aU = *(*int32)(unsafe.Add(a, _consts[70]))
	p = Q
	q = aU
	A = z
	goto J
K:
	m.StepsLeft = c - 1
	aW = Fn4462(m, p, q, 4, 20)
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
	Fn8431(m, g)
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
func Fn6207(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn6204(m, b, 17011661, C)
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
	bA = Fn4475(m, Z, 16)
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
	bE = Fn4475(m, J, az)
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
	Fn6369(m, b, j, K, h)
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
	Fn4013(m, 16891380, d)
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
	Fn4013(m, 16894700, ai)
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
func Fn6432(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bc, bd, be, bf, bg, n, bh, bi, bj, bk, bl, e, f, Y, Z int32
	var aa, bm, bn, bo, bp, bq, br, bs, B, bt, ab, o, t, bu, ac, C int32
	var bv, ad, ae, af, ag, p, u, bw, ah, D, bx, ai, E, F, aj, c int32
	var by, ak, al, am, bz, bA, G, bB, bC, H, I, an, ao, ap, g, aq int32
	var h, J, bD, bE, ar, bF, bG, as, at, bH, au, K, bI, bJ, bK, bL int32
	var bM, L, bN, bO, bP, q, av, aw, bQ, bR, bS, bT, bU, bV, bW, ax int32
	var bX, ay, bY, bZ, az, b0, N, v, b1, b2, O, b3, aA, b4, b5, aB int32
	var aC, b6, b7, b8, b9, ca, cb, cc, P, cd, ce, cf, aD, cg, i, ch int32
	var Q, ci, cj, ck, cl, cm, R, cn, co, cp, r, aE, aF, cq, cr, cs int32
	var ct, cu, cv, cw, aG, cx, aH, cy, cz, aI, cA, S, w, cB, cC, T int32
	var cD, aJ, cE, cF, aK, aL, cG, cH, cI, cJ, cK, cL, cM, U, cN, cO int32
	var cP, aM, aN, cQ, j, cR, aO, x, cS, y, aP, z, cT, aQ, V, cU int32
	var aR, cV, cW, aS, cX, cY, aT, cZ, c0, aU, c1, W, A, X, c2, aV int32
	var aW, c3, aX, aY, aZ, k, c4, a0, c5, c6, c7, a1, c8, c9, a2, a3 int32
	var a4, a5, a6, da, a7, db, dc, dd, a8, de, df, dg, a9, d, dh, ba int32
	var bb, di, dj, dk, dl, dm, dn, s, do, dp, dq int32
	var dr, ds, dt, du int64
	l = 0
	bc = m.G1
	if bc == 2 {
		goto n
	}
	e = l0
	f = l1
	Y = l
	Z = l
	aa = l
o:
	bm = m.G1
	if bm == 2 {
		goto p
	}
	B = l
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	F = Y
	aj = Z
	c = aa
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	g = F
	aq = l
	h = aj
	J = l
u:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto v
	}
	switch aq {
	case 0:
		goto w
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
b:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	a9 = 6
y:
	d = a9
a:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = bh
	f = bi
	Y = bj
	Z = bk
	aa = bl
	goto o
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bb
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	m.StepsLeft = b
	return 0
p:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	B = bs
	goto q
r:
	if e == 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	o = e + 4
d:
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto A
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bu&8220 != 0 {
		goto B
	}
	ad = t
C:
	ae = ad
D:
	af = 0
	if f == af {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	p = f + 4
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto E
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bw&8220 != 0 {
		goto F
	}
	ai = u
G:
	E = ai
H:
	F = base.B2i32(ae != E)
	aj = E
	c = af
	goto s
j:
	switch e {
	case 0:
		o = 18725124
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
	ab = 18726620
L:
	o = ab
	goto d
J:
	o = 18725120
	goto d
I:
	o = 18725116
	goto d
K:
	ab = 18725052
	goto L
A:
	ae = 0
	goto D
B:
	ac = t
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bv&8220 != 0 {
		ac = C
		goto M
	}
	ad = C
	goto C
k:
	switch f {
	case 0:
		p = 18725124
		goto e
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if f&1 != 0 {
		goto P
	}
	ag = 18726620
Q:
	p = ag
	goto e
O:
	p = 18725120
	goto e
N:
	p = 18725116
	goto e
P:
	ag = 18725052
	goto Q
E:
	E = 0
	goto H
F:
	ah = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bx&8220 != 0 {
		ah = D
		goto R
	}
	ai = D
	goto G
t:
	if F != 0 {
		d = c
		goto a
	}
	ak = 20
	al = e + ak
	am = f + ak
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bz&1 == 0 {
		goto S
	}
	G = al
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bB&1 == 0 {
		goto U
	}
	H = am
V:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if (I^an)&2816 != 0 {
		d = c
		goto a
	}
	ao = 255
	ap = I & ao
	if an&ao != ap {
		d = c
		goto a
	}
	g = G
	aq = ap
	h = H
	J = I
	goto u
S:
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	G = bA
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = bC
	goto V
g:
	dd = m.G1
	if dd == 0 {
		goto W
	}
X:
	goto b
h:
	da = m.G1
	if da == 0 {
		goto Y
	}
	goto g
f:
	c7 = m.G1
	if c7 == 0 {
		goto Z
	}
	goto h
v:
	as = J
aa:
	if as != 0 {
		goto ab
	}
	at = 1
ac:
	if at != 0 {
		goto ad
	}
ae:
	c4 = m.G1
	if c4 == 0 {
		goto af
	}
	goto f
w:
	ar = 8
	bF = *(*int32)(unsafe.Add(a, uint32(g+ar)))
	bG = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	if bF != bG {
		d = c
		goto a
	}
	as = base.B2i32(J&2048 == 0)
	goto aa
ab:
	at = bD
	goto ac
ad:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(B == au) != 0 {
		goto ag
	}
	i = e
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(B == 1) != 0 {
		goto ai
	}
	j = f
aj:
	cR = m.G1
	if cR == 0 {
		goto ak
	}
	goto ae
ag:
	K = 0
	bI = m.G1
	if bI == 2 {
		goto al
	}
	q = e
	av = K
	aw = K
am:
	bQ = m.G1
	if bQ == 2 {
		goto an
	}
	ax = K
ao:
	bX = m.G1
	if bX == 0 {
		goto ap
	}
	N = av
	v = aw
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	O = N
as:
	b3 = m.G1
	aA = 0
	if base.B2i32(b3 == aA)|base.B2i32(ax == aA) != 0 {
		goto at
	}
	aB = v
au:
	aC = aB
av:
	b6 = m.G1
	if b6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cg = m.G1
	if cg == 1 {
		ba = e
		bb = 0
		goto i
	}
	i = aD
	goto ah
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	q = bN
	av = bO
	aw = bP
	goto am
ax:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aD = 0
	goto l
an:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ax = bW
	goto ao
ap:
	ay = q + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if bY&1 != 0 {
		goto ay
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bZ
az:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	N = base.B2i32(b0&8 == 0)
	v = 2
	goto aq
ay:
	az = ay
	goto az
ar:
	if N != 0 {
		aC = v
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[71]))
	O = b2
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn8487(m, q, O)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ax
	}
	aB = b4
	goto au
aw:
	aD = aC
	goto l
ai:
	Q = 0
	ci = m.G1
	if ci == 2 {
		goto aA
	}
	r = f
	aE = Q
	aF = Q
aB:
	cq = m.G1
	if cq == 2 {
		goto aC
	}
	aG = Q
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	S = aE
	w = aF
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	T = S
aH:
	cD = m.G1
	aJ = 0
	if base.B2i32(cD == aJ)|base.B2i32(aG == aJ) != 0 {
		goto aI
	}
	aK = w
aJ:
	aL = aK
aK:
	cG = m.G1
	if cG == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aN = 1
	cQ = m.G1
	if cQ == aN {
		ba = i
		bb = aN
		goto i
	}
	j = aM
	goto aj
aA:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	co = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	r = cn
	aE = co
	aF = cp
	goto aB
aM:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aM = 0
	goto m
aC:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = cw
	goto aD
aE:
	aH = r + 20
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if cy&1 != 0 {
		goto aN
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cz
aO:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	S = base.B2i32(cA&8 == 0)
	w = 2
	goto aF
aN:
	aI = aH
	goto aO
aG:
	if S != 0 {
		aL = w
		goto aK
	}
	cC = *(*int32)(unsafe.Add(a, _consts[71]))
	T = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	cE = Fn8487(m, r, T)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aM
	}
	aK = cE
	goto aJ
aL:
	aM = aL
	goto m
ak:
	if i == j {
		k = 1
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	x = aO & 8192
	if x != 0 {
		goto aP
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	y = cS
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	z = aP & 8192
	if z != 0 {
		goto aR
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aQ = cT
aS:
	V = 0
	if y != aQ {
		k = V
		goto c
	}
	if x != 0 {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aR = cU
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if z != 0 {
		goto aV
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aS = cW
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cV != cX {
		k = V
		goto c
	}
	if x != 0 {
		goto aX
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aT = cY
aY:
	cZ = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if z != 0 {
		goto aZ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aU = c0
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if cZ != c1 {
		k = V
		goto c
	}
	if y < 4 {
		k = 1
		goto c
	}
	W = 12
	A = W
	X = y - 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x != 0 {
		goto a2
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aV = c2
a3:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+A)))
	if z != 0 {
		goto a4
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aX = c3
a5:
	aY = *(*int32)(unsafe.Add(a, uint32(aX+A)))
	aZ = base.B2i32(aW == aY)
	if aW != aY {
		k = aZ
		goto c
	}
	if X != 0 {
		A = A + 4
		X = X - 1
		goto a1
	}
	k = aZ
c:
	if k != 0 {
		goto b
	}
	d = c
	goto a
aP:
	y = int32(uint32(aO)>>15) & 127
	goto aQ
aR:
	aQ = int32(uint32(aP)>>15) & 127
	goto aS
aT:
	aR = i + 12
	goto aU
aV:
	aS = j + 12
	goto aW
aX:
	aT = i + 12
	goto aY
aZ:
	aU = j + 12
	goto a0
a2:
	aV = i + W
	goto a3
a4:
	aX = j + W
	goto a5
af:
	a0 = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(g+a0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h+a0)))
	if c5 == c6 {
		goto b
	}
	d = c
	goto a
Z:
	a1 = 12
	c8 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h+a1)))
	if c8 != c9 {
		d = c
		goto a
	}
	a2 = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(h+a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+a2)))
	if a3 == a4 {
		goto b
	}
	if g+24 != a4 {
		d = c
		goto a
	}
	if h+24 != a3 {
		d = c
		goto a
	}
	a5 = 16
	dr = *(*int64)(unsafe.Add(a, uint32(g+a5)))
	ds = *(*int64)(unsafe.Add(a, uint32(h+a5)))
	a6 = 24
	dt = *(*int64)(unsafe.Add(a, uint32(g+a6)))
	du = *(*int64)(unsafe.Add(a, uint32(h+a6)))
	if dr^ds|(dt^du) == 0 {
		goto b
	}
	d = c
	goto a
Y:
	a7 = 4
	db = *(*int32)(unsafe.Add(a, uint32(g+a7)))
	dc = *(*int32)(unsafe.Add(a, uint32(h+a7)))
	if db == dc {
		goto b
	}
	d = c
	goto a
W:
	a8 = 4
	de = *(*int32)(unsafe.Add(a, uint32(g+a8)))
	df = *(*int32)(unsafe.Add(a, uint32(h+a8)))
	if de != df {
		d = c
		goto a
	}
	goto X
x:
	a9 = c
	goto y
z:
	m.StepsLeft = b
	return d
}
func Fn6440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b2 = Fn7957(m, T)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[72]))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	W = E
	d = b7
	g = b6
	goto x
j:
	switch c {
	case 0:
		E = V
		F = 18725124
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
	a8 = 18726620
an:
	E = a7
	F = a8
	goto c
al:
	E = V
	F = 18725120
	goto c
ak:
	E = V
	F = 18725116
	goto c
am:
	a8 = 18725052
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
	ct = Fn7513(m, 18691688, Z, bb)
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
	Fn4013(m, 16847113, 0)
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
	Fn4013(m, 16847113, 0)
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
	da = Fn8618(m, J, aG, bk)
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
	dr = Fn8625(m, c, 158, 2, e)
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
	dv = Fn7932(m, h)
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
	dy = Fn6441(m, d, c, af, g)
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
	dX = Fn7536(m, 16978003, 41)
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
	d1 = Fn7536(m, 16977815, 40)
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
	Fn4121(m, aR, aQ, aN)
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
	ez = Fn8636(m, an, aX, aY, by)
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
	eQ = Fn6442(m, R, d, a2, P, Q, g, al, bD)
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
func Fn6480(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aY, aZ, a0, a1, a2, H, a3, a4, a5, e, Y, k, a6, a7, a8 int32
	var a9, ba, bb, bc, g, bd, i, be, bf, Z, aa, ab, q, j, bg, I int32
	var ac, bh, ad, bi, bj, bk, ae, bl, J, bm, bn, bo, r, l, bp, bq int32
	var br, bs, bt, bu, s, bv, bw, bx, by, K, af, t, ag, bz, bA, bB int32
	var bC, bD, bE, bF, L, bG, bH, ah, ai, bI, aj, ak, al, N, c, n int32
	var bJ, d, bK, o, O, am, an, bL, ao, bM, ap, aq, ar, bN, as, at int32
	var bO, au, av, bP, P, u, bQ, aw, bR, bS, Q, bT, R, v, ax, bU int32
	var bV, ay, az, w, x, aA, bW, bX, aB, aC, aD, bY, aE, aF, y, z int32
	var A, bZ, b0, aG, b1, b2, aH, B, b3, b4, b5, aI, aJ, aK, f, b6 int32
	var aL, aM, aN, aO, b7, b8, b9, ca, cb, cc, C, cd, ce, cf, aP, aQ int32
	var cg, D, aR, aS, aT, ch, aU, aV, aW, aX, S, p, E, F, G, ci int32
	var cj, ck, T, U, V, W, cl, cm, cn, co, cp, cq, X, cr, cs, ct int32
	h = 0
	aY = m.G1
	if aY == 2 {
		goto h
	}
	e = l0
	Y = h
	k = h
i:
	a6 = m.G1
	if a6 == 2 {
		goto j
	}
	g = h
k:
	bd = m.G1
	if bd != 0 {
		goto l
	}
	i = base.B2i32(e == 0)
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	ab = h
	q = i
	j = k
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
q:
	bh = m.G1
	ad = 0
	if base.B2i32(bh == ad)|base.B2i32(g == ad) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	r = e
	l = q
w:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	D = r
	aR = l
	aS = j
	aT = g
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	p = D
	E = aR
	F = aS
	G = aT
b:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(G == 2) != 0 {
		goto A
	}
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 12
	a2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	e = a3
	Y = a4
	k = a5
	goto i
c:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = W
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(X))) = T
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	m.StepsLeft = b
	return 0
j:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	g = bc
	goto k
l:
	i = Y
	goto m
n:
	if i != 0 {
		p = e
		E = i
		F = k
		G = g
		goto b
	}
	if e&3 != 0 {
		p = e
		E = i
		F = k
		G = g
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if bf&31 != 12 {
		p = e
		E = i
		F = k
		G = g
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aa = Z & -2
	ab = aa
	q = aa
	j = Z
	goto o
p:
	I = ab
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 18074624 {
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(I+52)))
	if ac != 0 {
		I = ac
		goto D
	}
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, q, 18074624)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		T = e
		U = q
		V = j
		W = 0
		goto c
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ae = e + 20
	if j&1 == 0 {
		goto E
	}
	J = ae
F:
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	bn = *(*int32)(unsafe.Add(a, _consts[73]))
	bo = *(*int32)(unsafe.Add(a, uint32(J+16)))
	r = bo
	l = bn + bm
	goto w
E:
	bl = *(*int32)(unsafe.Add(a, uint32(ae)))
	J = bl
	goto F
x:
	bq = m.G1
	if bq == 2 {
		goto G
	}
	K = r
	af = h
	t = l
	ag = h
H:
	bz = m.G1
	if bz == 2 {
		goto I
	}
	L = h
J:
	bG = m.G1
	if bG == 0 {
		goto K
	}
	N = K
	c = af
	n = ag
L:
	bJ = m.G1
	if bJ == 0 {
		goto M
	}
	P = N
	u = t
N:
	bQ = m.G1
	aw = 0
	if base.B2i32(bQ == aw)|base.B2i32(L == aw) != 0 {
		goto O
	}
	Q = c
P:
	bT = m.G1
	if bT == 0 {
		f = Q
		goto a
	}
	R = P
	v = Q
	ax = u
Q:
	bU = m.G1
	if bU == 0 {
		goto R
	}
	w = R
	x = v
	aA = ax
S:
	bW = m.G1
	if bW == 0 {
		goto T
	}
	y = w
	z = x
	A = aA
d:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
V:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(L == 1) != 0 {
		goto W
	}
X:
	b2 = m.G1
	if b2 == 0 {
		goto Y
	}
	aH = y
	B = z
Z:
	b3 = m.G1
	if b3 == 0 {
		goto aa
	}
	aK = B
ab:
	f = aK
a:
	b6 = m.G1
	if b6 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = 1
	cg = m.G1
	if cg == aQ {
		T = r
		U = l
		V = j
		W = aQ
		goto c
	}
	D = aP
	aR = l
	aS = j
	aT = g
	goto y
G:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 16
	bu = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	by = *(*int32)(unsafe.Add(a, uint32(s)+4))
	K = by
	af = bw
	t = bv
	ag = bx
	goto H
f:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aO
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aN
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = n
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aP = 0
	goto e
I:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	L = bF
	goto J
K:
	bH = m.G0
	ah = bH - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = 15
	ak = t + bI&aj
	al = int32(uint32(ak*-862048943)>>(uint(aj)%32)) | ak*1520566272 ^ t
	N = ai
	c = int32(uint32(al*461845907)>>21) | al*967612416
	n = ah
	goto L
M:
	d = N
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	o = bK & 15
	switch o {
	case 0:
		aH = d
		B = c
		goto Z
	case 1:
		goto ad
	case 2, 3:
		goto ae
	case 4:
	case 5, 7, 8:
		f = c
		goto a
	case 6:
		goto af
	case 9:
		w = d
		x = c
		aA = o
		goto S
	case 10:
		R = d
		v = c
		ax = o
		goto Q
	case 11:
		goto ag
	default:
		y = d
		z = c
		A = o
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d+8)))
	P = d
	u = bP
	goto N
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = c + bO
	av = int32(uint32(au*-862048943)>>15) | au*1520566272 ^ c
	f = int32(uint32(av*461845907)>>21) | av*967612416
	goto a
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ap = c + bM
	aq = int32(uint32(ap*-862048943)>>15) | ap*1520566272 ^ c
	ar = int32(uint32(aq*461845907)>>21) | aq*967612416
	bN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	as = ar + bN
	at = int32(uint32(as*-862048943)>>15) | as*1520566272 ^ ar
	f = int32(uint32(at*461845907)>>21) | at*967612416
	goto a
ah:
	f = c
	goto a
af:
	an = 8
	bL = *(*int32)(unsafe.Add(a, uint32(d+an)))
	ao = *(*int32)(unsafe.Add(a, uint32(bL+an)))
	if ao != 0 {
		d = ao
		goto g
	}
	goto ah
ag:
	O = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if O == 0 {
		y = O
		z = c
		A = o
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if am != 0 {
		d = am
		goto g
	}
	f = c
	goto a
O:
	m.StepsLeft = b - 1
	bR = Fn6435(m, c, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		aL = P
		aM = c
		aN = u
		aO = 0
		goto f
	}
	Q = bR
	goto P
R:
	bV = *(*int32)(unsafe.Add(a, uint32(R+32)))
	ay = v + bV
	az = int32(uint32(ay*-862048943)>>15) | ay*1520566272 ^ v
	f = int32(uint32(az*461845907)>>21) | az*967612416
	goto a
T:
	bX = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aB = x + bX
	aC = int32(uint32(aB*-862048943)>>15) | aB*1520566272 ^ x
	aD = int32(uint32(aC*461845907)>>21) | aC*967612416
	bY = *(*int32)(unsafe.Add(a, uint32(w+8)))
	aE = aD + bY
	aF = int32(uint32(aE*-862048943)>>15) | aE*1520566272 ^ aD
	f = int32(uint32(aF*461845907)>>21) | aF*967612416
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	goto V
W:
	m.StepsLeft = b - 1
	Fn4013(m, 16969453, n)
	a = m.M
	b = m.StepsLeft
	aG = 1
	b1 = m.G1
	if b1 == aG {
		aL = y
		aM = z
		aN = A
		aO = aG
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	b4 = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	aI = B + b5
	aJ = int32(uint32(aI*-862048943)>>15) | aI*1520566272 ^ B
	aK = int32(uint32(aJ*461845907)>>21) | aJ*967612416
	goto ab
ac:
	m.G0 = n + 16
	aP = f
	goto e
z:
	aU = 16
	aV = (int32(uint32(D)>>(uint(aU)%32)) ^ D) * -2048144789
	aW = (int32(uint32(aV)>>13) ^ aV) * -1028477387
	aX = int32(uint32(aW)>>(uint(aU)%32)) ^ aW
	S = 1
	m.StepsLeft = b
	return (int32(uint32(aX)>>(uint(S)%32))&1073741824|aX&1073741823)<<(uint(S)%32) | S
A:
	m.StepsLeft = b - 1
	Fn4020(m, p, 16892237)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		T = p
		U = E
		V = F
		W = 2
		goto c
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6521(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bz, bA, bB, bC, bD, ae, bE, bF, bG, u, aH, aI, bH, bI, bJ int32
	var bK, bL, bM, bN, v, bO, bP, aJ, w, aK, bQ, bR, n, bS, aL, bT int32
	var af, bU, aM, bV, bW, x, h, o, bX, aN, aO, bY, bZ, y, b0, b1 int32
	var aP, b2, ag, b3, ah, b4, b5, z, ai, b6, b7, b8, b9, ca, cb, i int32
	var cc, cd, ce, cf, cg, ch, A, aj, B, ak, C, aQ, ci, D, cj, ck int32
	var cl, cm, cn, co, cp, p, cq, aR, al, cr, cs, ct, cu, cv, aS, cw int32
	var cx, aT, am, cy, cz, cA, cB, cC, cD, cE, an, cF, cG, E, cH, aU int32
	var cI, cJ, e, cK, cL, ao, cM, cN, aV, cO, cP, cQ, aW, aX, aY, cR int32
	var cS, cT, cU, cV, cW, aZ, cX, cY, cZ, a0, c0, g, c1, a1, a2, a3 int32
	var ap, j, c2, a4, c3, aq, F, c4, a5, a6, a7, ar, q, a8, G, c5 int32
	var c6, a9, d, H, c7, c8, ba, I, c9, da, bb, db, J, dc, bc, bd int32
	var K, as, be, bf, bg, bh, bi, bj, at, au, av, aw, dd, de, df, ax int32
	var dg, ay, dh, di, dj, dk, dl, az, dm, dn, do, c, bk, r, dp, dq int32
	var dr, ds, dt, du, dv, s, dw, t, dx, L, N, O, dy, bl, dz, bm int32
	var dA, dB, dC, bn, k, dD, dE, P, bo, dF, bp, dG, dH, dI, bq, dJ int32
	var Q, R, dK, br, dL, dM, dN, S, T, dO, dP, dQ, U, V, W, dR int32
	var dS, dT, dU, dV, dW, aA, dX, dY, dZ, d0, bs, d1, X, Y, Z, aa int32
	var ab, ac, ad, d2, d3, d4, d5, d6, d7, l, d8, d9, ea, bt, bu, eb int32
	var aB, ec, aC, bv, ed, ee, bw, ef, eg, bx, by, eh, aD, aE, aF, ei int32
	var ej, ek, el, em, en, aG, eo, ep, eq int32
	_, _ = cN, da
	f = 0
	bz = m.G1
	if bz == 2 {
		goto j
	}
	u = l0
	aH = f
	aI = f
k:
	bH = m.G1
	if bH == 2 {
		goto l
	}
	v = f
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	x = u
	h = aH
	o = aI
o:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(v == aN) != 0 {
		goto p
	}
	y = x
q:
	b0 = m.G1
	if b0 == 0 {
		goto r
	}
	z = y
	ai = h
s:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	aB = z
u:
	ec = m.G1
	if ec == 0 {
		by = aB
		goto v
	}
	aC = aB
	bv = ai
w:
	ed = m.G1
	if ed == 0 {
		goto x
	}
y:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(v == 2) != 0 {
		goto z
	}
	bx = aC
A:
	by = bx
v:
	eh = m.G1
	if eh == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	bF = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	u = bE
	aH = bG
	aI = bF
	goto k
d:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = aF
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aD
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = o
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 12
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
	v = bN
	goto m
n:
	bP = m.G0
	aJ = 16
	w = bP - aJ
	m.G0 = w
	aK = u + 20
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(u+aJ))))
	if bQ&1 == 0 {
		goto C
	}
	n = aK
D:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bS == 3 {
		goto E
	}
	aM = n
F:
	bV = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+4)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bW
	x = w + 12
	h = n
	o = w
	goto o
C:
	bR = *(*int32)(unsafe.Add(a, uint32(aK)))
	n = bR
	goto D
E:
	aL = n
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	af = *(*int32)(unsafe.Add(a, uint32(bT+20)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if bU == 3 {
		aL = af
		goto G
	}
	aM = af
	goto F
p:
	aO = 0
	m.StepsLeft = b - 1
	bY = Fn6528(m, x, 153, aO)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		aD = x
		aE = h
		aF = aO
		goto d
	}
	y = bY
	goto q
r:
	if y != 0 {
		aC = y
		bv = h
		goto w
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if b1 == 3 {
		goto H
	}
	ah = h
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4+4)))
	z = b5
	ai = ah
	goto s
H:
	aP = h
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(b2+20)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if b3 == 3 {
		aP = ag
		goto J
	}
	ah = ag
	goto I
t:
	b7 = m.G1
	if b7 == 2 {
		goto K
	}
	A = z
	aj = f
	B = f
	ak = f
	C = f
	aQ = 0
L:
	ci = m.G1
	if ci != 0 {
		goto M
	}
	D = 0
N:
	cj = m.G1
	if cj == 2 {
		goto O
	}
	p = f
P:
	cq = m.G1
	aR = 0
	if base.B2i32(cq == aR)|base.B2i32(p == aR) != 0 {
		goto Q
	}
	g = aj
R:
	c1 = m.G1
	if c1 == 0 {
		goto S
	}
	ap = A
	j = ak
T:
	c2 = m.G1
	if c2 == 0 {
		goto U
	}
	aq = ap
	F = D
V:
	c4 = m.G1
	if c4 == 0 {
		goto W
	}
	a6 = F
	a7 = C
X:
	ar = aq
	q = a6
	a8 = B
	G = a7
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
	d = ar
	H = a8
aa:
	c7 = m.G1
	if c7 == 0 {
		goto ab
	}
	I = d
ac:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(p == 1) != 0 {
		goto ad
	}
ae:
	J = I
e:
	dc = m.G1
	if dc == 0 {
		goto af
	}
	bg = J
	bh = q
	bi = H
	bj = G
ag:
	at = bg
	au = bh
	av = bi
	aw = bj
ah:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(p == 2) != 0 {
		goto ai
	}
	ax = au
aj:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(p == 3) != 0 {
		goto ak
	}
al:
	bs = ax
am:
	d1 = m.G1
	if d1 == 0 {
		bt = bs
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bu = 1
	eb = m.G1
	if eb == bu {
		aD = z
		aE = ai
		aF = bu
		goto d
	}
	aB = bt
	goto u
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = ad
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ac
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 24
	bt = 0
	goto g
K:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 24
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	A = cc
	aj = cd
	B = ce
	ak = cf
	C = cg
	aQ = ch
	goto L
M:
	D = aQ
	goto N
O:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	p = cp
	goto P
Q:
	al = 0
	cr = m.G1
	if cr == 2 {
		goto an
	}
	aT = al
	am = al
ao:
	cy = m.G1
	if cy == 2 {
		goto ap
	}
	an = al
aq:
	cF = m.G1
	if cF == 0 {
		goto ar
	}
	E = aT
as:
	cH = m.G1
	aU = 0
	if base.B2i32(cH == aU)|base.B2i32(an == aU) != 0 {
		goto at
	}
	e = E
au:
	cK = m.G1
	if cK == 0 {
		goto av
	}
	ao = am
aw:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(an == 1) != 0 {
		goto ax
	}
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c0 = m.G1
	if c0 == 1 {
		X = A
		Y = D
		Z = aj
		aa = B
		ab = ak
		ac = C
		ad = 0
		goto a
	}
	g = a0
	goto R
an:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aS)))
	cx = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = cw
	am = cx
	goto ao
i:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aY
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aW
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	a0 = 0
	goto h
ap:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	an = cE
	goto aq
ar:
	cG = *(*int32)(unsafe.Add(a, _consts[74]))
	E = cG
	goto as
at:
	m.StepsLeft = b - 1
	cI = Fn4463(m, E, 8, 40)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		aW = E
		aX = am
		aY = 0
		goto i
	}
	e = cI
	goto au
av:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cL | 16777216
	ao = e + 16
	goto aw
ax:
	m.StepsLeft = b - 1
	cN = Fn7450(m, ao, 17968592, 0)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cO = m.G1
	if cO == aV {
		aW = e
		aX = ao
		aY = aV
		goto i
	}
	goto ay
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ | 32768
	m.StepsLeft = b - 1
	Fn4469(m)
	a = m.M
	b = m.StepsLeft
	a0 = e
	goto h
S:
	a1 = 4
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(g+a1))) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(A+a1)))
	ap = base.B2i32(a3 == a2)
	j = a3
	goto T
U:
	if ap != 0 {
		bs = D
		goto am
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	c3 = *(*int32)(unsafe.Add(a, uint32(a4+8)))
	aq = a4
	F = base.B2i32(c3 == 0)
	goto V
W:
	if F != 0 {
		at = aq
		au = F
		av = B
		aw = C
		goto ah
	}
	a5 = 0
	a6 = a5
	a7 = a5
	goto X
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(ar+24)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q+c6)))
	d = a9
	H = base.B2i32(a9 == 0)
	goto aa
ab:
	if H != 0 {
		J = d
		goto e
	}
	if base.B2i32(d&14 == 0)&base.B2i32(174 < uint32(d)) == 0 {
		J = d
		goto e
	}
	if base.B2i32(uint32(d-3904) < 144) == 0 {
		J = d
		goto e
	}
	if d&1 != 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	c8 = Fn7945(m, d)
	a = m.M
	b = m.StepsLeft
	ba = c8
aB:
	I = ba
	goto ac
aA:
	ba = d<<8 | 14
	goto aB
ad:
	m.StepsLeft = b - 1
	da = Fn4749(m, g, I, 4761, 0)
	a = m.M
	b = m.StepsLeft
	bb = 1
	db = m.G1
	if db == bb {
		X = I
		Y = q
		Z = g
		aa = H
		ab = j
		ac = G
		ad = bb
		goto a
	}
	goto ae
af:
	bc = 4
	bd = q + bc
	K = G + 1
	as = *(*int32)(unsafe.Add(a, uint32(j+bc)))
	be = *(*int32)(unsafe.Add(a, uint32(as+8)))
	bf = base.B2i32(uint32(K) < uint32(be))
	if uint32(K) < uint32(be) {
		ar = as
		q = bd
		a8 = bf
		G = K
		goto Y
	}
	bg = as
	bh = bd
	bi = bf
	bj = K
	goto ag
ai:
	m.StepsLeft = b - 1
	de = Fn4785(m, g)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		X = at
		Y = au
		Z = g
		aa = av
		ab = j
		ac = aw
		ad = 2
		goto a
	}
	ax = de
	goto aj
ak:
	ay = 0
	dh = m.G1
	if dh == 2 {
		goto aC
	}
	c = g
	bk = ay
	r = ay
aD:
	dp = m.G1
	if dp == 2 {
		goto aE
	}
	s = ay
aF:
	dw = m.G1
	if dw != 0 {
		goto aG
	}
	t = base.B2i32(c == 0)
aH:
	dx = m.G1
	if dx == 0 {
		goto aI
	}
	N = t
	O = r
aJ:
	dy = m.G1
	if O != 0 {
		goto aK
	}
	bl = 1
aL:
	if bl != 0 {
		goto aM
	}
	k = N
aN:
	dD = m.G1
	dE = m.G1
	if dE != 0 {
		goto aO
	}
	P = base.B2i32(uint32(k) < 33554432)
aP:
	if P != 0 {
		goto aQ
	}
	bo = 1
aR:
	if bo != 0 {
		goto aS
	}
aT:
	dI = m.G1
	if dI == 0 {
		goto aU
	}
	Q = k
	R = P
aV:
	dK = m.G1
	if R != 0 {
		goto aW
	}
	br = 1
aX:
	if br != 0 {
		goto aY
	}
aZ:
	dN = m.G1
	if dN == 0 {
		goto b
	}
	S = Q
	T = R
f:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(s == 3) != 0 {
		goto a0
	}
a1:
	dQ = m.G1
	if dQ == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d0 = m.G1
	if d0 == 1 {
		X = at
		Y = ax
		Z = g
		aa = av
		ab = j
		ac = aw
		ad = 3
		goto a
	}
	goto al
aC:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 12
	dl = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	dn = *(*int32)(unsafe.Add(a, uint32(az)+4))
	do = *(*int32)(unsafe.Add(a, uint32(az)+8))
	c = dm
	bk = dn
	r = do
	goto aD
c:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = W
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = c
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = V
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 12
	goto b
aE:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	s = dv
	goto aF
aG:
	t = bk
	goto aH
aI:
	if t != 0 {
		S = t
		T = r
		goto f
	}
	if c&3 != 0 {
		S = t
		T = r
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L&2048 != 0 {
		S = L
		T = r
		goto f
	}
	N = L
	O = base.B2i32(L&16415 != 16389)
	goto aJ
aK:
	bl = dy
	goto aL
aM:
	dz = m.G1
	bm = 0
	if base.B2i32(dz == bm)|base.B2i32(s == bm) != 0 {
		goto a3
	}
a4:
	dB = m.G1
	if dB != 0 {
		goto a5
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bn = dC
a6:
	k = bn
	goto aN
a3:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		U = N
		V = O
		W = 0
		goto c
	}
	goto a4
a5:
	bn = N
	goto a6
aO:
	P = O
	goto aP
aQ:
	bo = dD
	goto aR
aS:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 1) != 0 {
		goto a7
	}
a8:
	dH = m.G1
	if dH == 0 {
		goto b
	}
	goto aT
a7:
	m.StepsLeft = b - 1
	Fn4734(m, c, 2624, 0)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dG = m.G1
	if dG == bp {
		U = k
		V = P
		W = bp
		goto c
	}
	goto a8
aU:
	if k&32768 != 0 {
		bq = c + 16
		m.StepsLeft = b - 1
		Fn7459(m, bq)
		a = m.M
		b = m.StepsLeft
		dJ = *(*int32)(unsafe.Add(a, uint32(c)))
		Q = bq
		R = base.B2i32(dJ&-33521664 != 32768)
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k & 16809983
	goto b
aW:
	br = dK
	goto aX
aY:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(s == 2) != 0 {
		goto a9
	}
ba:
	goto aZ
a9:
	m.StepsLeft = b - 1
	Fn7491(m, Q)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		U = Q
		V = R
		W = 2
		goto c
	}
	goto ba
a0:
	m.StepsLeft = b - 1
	Fn4103(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		U = S
		V = T
		W = 3
		goto c
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1036558
	goto y
z:
	bw = 1
	m.StepsLeft = b - 1
	ef = Fn3065(m, bw, o)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bw {
		aD = aC
		aE = bv
		aF = 2
		goto d
	}
	bx = ef
	goto A
B:
	m.G0 = o + 16
	m.StepsLeft = b
	return by
}
func Fn6689(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bv, bw, bx, by, bz, d, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, h, aG, aH, aj, aI, ak, aJ, al, am, aK, an, bL, bM, bN int32
	var bO, bP, bQ, bR, i, bS, bT, aL, o, ao, bU, bV, bW, bX, bY, aM int32
	var bZ, j, ap, f, b0, aq, b1, ar, aN, as, aO, b2, L, b3, at, b4 int32
	var b5, aP, aQ, b6, aR, aS, aT, N, au, k, av, b7, aU, p, aV, q int32
	var r, s, l, aW, b8, b9, aX, O, P, ca, t, cb, aY, cc, aZ, a0 int32
	var a1, u, n, v, a2, a3, cd, ce, cf, Q, w, cg, a4, ch, ci, aw int32
	var cj, R, ck, cl, cm, S, cn, co, T, U, cp, a5, cq, ax, V, cr int32
	var a6, W, a7, a8, a9, ba, bb, cs, ct, bc, X, g, x, y, z, cu int32
	var Y, bd, be, bf, bg, ay, Z, aa, ab, ac, ad, cv, cw, bh, az, bi int32
	var cx, cy, aA, cz, bj, cA, ae, aB, cB, cC, af, cD, bk, cE, cF, aC int32
	var cG, bl, cH, aD, bm, ag, aE, A, cI, bn, bo, B, cJ, ah, cK, cL int32
	var cM, ai, bp, bq, br, bs, bt, cN, cO, bu, aF, cP, cQ, cR, C, D int32
	var E, F, G, H, I, J, K, cS, cT, cU, cV, cW, cX, e, cY, cZ int32
	var c0 int32
	c = 0
	bv = m.G1
	if bv == 2 {
		goto g
	}
	h = l0
	aG = c
	aH = c
	aj = c
	aI = c
	ak = c
	aJ = c
	al = c
	am = c
	aK = c
	an = c
h:
	bL = m.G1
	if bL == 2 {
		goto i
	}
	i = c
j:
	bS = m.G1
	if bS == 0 {
		goto k
	}
	ap = aG
	f = aI
l:
	b0 = m.G1
	if b0 == 0 {
		goto m
	}
	N = ap
	au = aH
	k = aJ
	av = aK
n:
	b7 = m.G1
	if b7 == 0 {
		goto o
	}
	aU = al
	p = an
p:
	aV = N
	q = au
	r = aj
	s = ak
	l = aU
	aW = am
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = m.G1
	if b8 == 0 {
		goto r
	}
	O = aV
	P = aW
s:
	ca = m.G1
	if ca == 0 {
		goto t
	}
	a0 = O
	a1 = q
	u = P
u:
	n = a0
	v = a1
	a2 = r
	a3 = s
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = m.G1
	if cd == 0 {
		goto w
	}
	Q = a2
	w = a3
x:
	cg = m.G1
	a4 = 0
	if base.B2i32(cg == a4)|base.B2i32(i == a4) != 0 {
		goto y
	}
	aw = Q
z:
	cj = m.G1
	if cj != 0 {
		goto A
	}
	R = base.B2i32(aw == 0)
B:
	ck = m.G1
	if ck == 0 {
		goto C
	}
	T = R
	U = w
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
F:
	ax = T
	V = U
e:
	cr = m.G1
	if cr == 0 {
		goto G
	}
	a9 = n
	ba = v
	bb = ax
H:
	cs = m.G1
	if cs == 0 {
		goto I
	}
	bc = ba
J:
	X = a9
	g = bc
	x = bb
	y = V
	z = u
d:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	be = X
	bf = l
L:
	bg = be
	ay = g
	Z = x
	aa = y
	ab = bf
	ac = z
	ad = p
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	ae = bg
	aB = ay
O:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	af = ae
Q:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 2) != 0 {
		goto R
	}
	aC = af
S:
	cG = m.G1
	if cG == 0 {
		goto T
	}
U:
	bl = aC
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	ag = h
	aE = bl
	A = aB
X:
	cI = m.G1
	if ag != 0 {
		goto Y
	}
	bn = 1
Z:
	if bn != 0 {
		goto aa
	}
	bs = ag
	bt = aE
ab:
	cN = m.G1
	if cN == 0 {
		goto ac
	}
	aF = bt
ad:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(i == 4) != 0 {
		goto ae
	}
a:
	cR = m.G1
	if cR == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
g:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = bA
	aG = bK
	aH = bB
	aj = bC
	aI = bD
	ak = bE
	aJ = bF
	al = bG
	am = bH
	aK = bI
	an = bJ
	goto h
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = K
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = J
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 44
	m.StepsLeft = b
	return
i:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	i = bR
	goto j
k:
	bT = m.G0
	aL = bT - 16
	m.G0 = aL
	o = 0
	ao = *(*int32)(unsafe.Add(a, _consts[57]))
	bU = *(*int32)(unsafe.Add(a, _consts[32]))
	if bU == o {
		goto ah
	}
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(ao+584)))
	if bW != 0 {
		j = o
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, _consts[75]))
	if bX != 0 {
		j = o
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if bY&1 != 0 {
		j = o
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(ao+32)))
	if aM == 0 {
		j = 1
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM+332)))
	j = base.B2i32(bZ == 0)
c:
	ap = j
	f = aL
	goto l
ah:
	bV = *(*int32)(unsafe.Add(a, uint32(ao+24)))
	if bV != 1 {
		j = o
		goto c
	}
	goto ai
m:
	if ap == 0 {
		goto aj
	}
ak:
	aR = *(*int32)(unsafe.Add(a, _consts[57]))
	aS = aR + 584
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	N = base.B2i32(aT == 0)
	au = aT
	k = aR
	av = aS
	goto n
aj:
	aq = 0
	b1 = m.G0
	ar = b1 - 16
	m.G0 = ar
	aN = *(*int32)(unsafe.Add(a, _consts[32]))
	if aN == aq {
		goto al
	}
	L = aN
am:
	if L != 0 {
		goto an
	}
ao:
	at = L
f:
	m.StepsLeft = b - 1
	b4 = Fn4448(m, at)
	a = m.M
	b = m.StepsLeft
	aP = b4
ap:
	aQ = 16
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(aP+aQ))))
	m.G0 = ar + aQ
	if int32(uint32(b6)>>7) == 0 {
		goto a
	}
	goto ak
aq:
	b5 = *(*int32)(unsafe.Add(a, uint32(L+328)))
	aP = b5
	goto ap
al:
	as = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = as
	if as == 0 {
		at = aq
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(as+28)))
	if aO == 0 {
		at = aq
		goto f
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	L = b2
	goto am
an:
	b3 = *(*int32)(unsafe.Add(a, _consts[33]))
	if b3 == 0 {
		goto aq
	}
	goto ao
o:
	if N != 0 {
		bg = N
		ay = au
		Z = aj
		aa = ak
		ab = al
		ac = am
		ad = an
		goto M
	}
	aU = 0
	p = k + 580
	goto p
r:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	aX = *(*int32)(unsafe.Add(a, uint32(b9+l*12+8)))
	O = aX
	P = base.B2i32(aX == 0)
	goto s
t:
	if P != 0 {
		X = O
		g = q
		x = r
		y = s
		z = P
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(O+288)))
	cb = base.B2i32(t == 0)
	if t == 0 {
		X = cb
		g = q
		x = r
		y = s
		z = t
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, _consts[77]))
	cc = base.B2i32(aY <= 0)
	if aY <= 0 {
		X = cc
		g = q
		x = r
		y = s
		z = t
		goto d
	}
	aZ = 0
	a0 = aZ
	a1 = aZ
	u = t
	goto u
w:
	ce = *(*int32)(unsafe.Add(a, _consts[78]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+n)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cf
	Q = f + 8
	w = f + 12
	goto x
y:
	m.StepsLeft = b - 1
	ch = Fn7475(m, u, Q, w)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		C = h
		D = n
		E = v
		F = Q
		G = w
		H = l
		I = u
		J = p
		K = 0
		goto b
	}
	aw = ch
	goto z
A:
	R = aw
	goto B
C:
	if R != 0 {
		ax = R
		V = w
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	S = *(*int32)(unsafe.Add(a, uint32(cm+4)))
	cn = base.B2i32(S == 0)
	if S == 0 {
		ax = S
		V = cn
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+12))
	T = S
	U = co
	goto D
E:
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32))(m, U)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cq = m.G1
	if cq == a5 {
		C = h
		D = n
		E = v
		F = T
		G = U
		H = l
		I = u
		J = p
		K = a5
		goto b
	}
	goto F
G:
	a6 = n + 4
	W = v + 1
	a7 = *(*int32)(unsafe.Add(a, _consts[77]))
	a8 = base.B2i32(W < a7)
	if W < a7 {
		n = a6
		v = W
		a2 = a8
		a3 = V
		goto v
	}
	a9 = a6
	ba = W
	bb = a8
	goto H
I:
	ct = *(*int32)(unsafe.Add(a, uint32(av)))
	bc = ct
	goto J
K:
	Y = l + 1
	bd = base.B2i32(uint32(Y) < uint32(g))
	if uint32(Y) < uint32(g) {
		aV = bd
		q = g
		r = x
		s = y
		l = Y
		aW = z
		goto q
	}
	be = bd
	bf = Y
	goto L
N:
	cw = *(*int32)(unsafe.Add(a, _consts[77]))
	if 0 < cw {
		goto ar
	}
	bj = ay
as:
	*(*int32)(unsafe.Add(a, _consts[77])) = 0
	cA = *(*int32)(unsafe.Add(a, _consts[79]))
	ae = base.B2i32(cA <= 16)
	aB = bj
	goto O
ar:
	bh = 0
	az = bh
	bi = bh
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, _consts[78]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+az)))
	m.StepsLeft = b - 1
	Fn4615(m, cy)
	a = m.M
	b = m.StepsLeft
	aA = bi + 1
	cz = *(*int32)(unsafe.Add(a, _consts[77]))
	if aA < cz {
		az = az + 4
		bi = aA
		goto at
	}
	bj = aA
	goto as
P:
	if ae != 0 {
		bl = ae
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 16
	cC = *(*int32)(unsafe.Add(a, _consts[78]))
	af = cC
	goto Q
R:
	bk = 16
	m.StepsLeft = b - 1
	cE = Fn4613(m, af, bk, 4, bk)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		C = h
		D = af
		E = aB
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = 2
		goto b
	}
	aC = cE
	goto S
T:
	*(*int32)(unsafe.Add(a, _consts[78])) = aC
	goto U
W:
	if h == 0 {
		goto a
	}
	aD = k + 8
	bm = *(*int32)(unsafe.Add(a, uint32(aD)))
	ag = base.B2i32(bm == aD)
	aE = bm
	A = aD
	goto X
Y:
	bn = cI
	goto Z
aa:
	bo = ag
	B = aE
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G1
	if cJ != 0 {
		goto av
	}
	ah = B - 268
aw:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 3) != 0 {
		goto ax
	}
ay:
	cM = m.G1
	if cM == 0 {
		goto az
	}
	bq = ah
	br = B
aA:
	bs = bq
	bt = br
	goto ab
av:
	ah = bo
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn6626(m, ah)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		C = ah
		D = B
		E = A
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = 3
		goto b
	}
	goto ay
az:
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	bp = base.B2i32(A != ai)
	if A != ai {
		bo = bp
		B = ai
		goto au
	}
	bq = bp
	br = ai
	goto aA
ac:
	cO = *(*int32)(unsafe.Add(a, uint32(k+24)))
	if cO != 0 {
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k+32)))
	if bu == 0 {
		goto a
	}
	aF = bu
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn6626(m, aF)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		C = bs
		D = aF
		E = A
		F = Z
		G = aa
		H = ab
		I = ac
		J = ad
		K = 4
		goto b
	}
	goto a
af:
	m.G0 = f + 16
	goto ag
}
func Fn6803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, _consts[80]))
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
	J = 18076100
	goto p
q:
	m.StepsLeft = b - 1
	b7 = Fn6773(m)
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
	if aj == 18076036 {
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
	aV = base.B2i32(z != 18076136)
	if z != 18076136 {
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
	cz = Fn6775(m, s, 16, x)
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
	cE = Fn3274(m, s, Q, 4, 0, 66)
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
	Fn9829(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cI = Fn6776(m, 18076100, x, R)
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
	Fn4467(m, O, A)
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
	cZ = Fn6806(m, v, H, d, e, c)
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
	c4 = Fn6777(m, d, V, 8)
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
	bj = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bj
	dH = *(*int32)(unsafe.Add(a, _consts[70]))
	aa = bj
	ab = dH
	aw = av
	goto aZ
a0:
	m.StepsLeft = b - 1
	dJ = Fn4462(m, aa, ab, 4, 20)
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
	Fn8431(m, t)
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
	d4 = *(*int32)(unsafe.Add(a, _consts[56]))
	ae = d4
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3993(m, ae, 16816607, q)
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
	er = *(*int32)(unsafe.Add(a, _consts[56]))
	aF = er
	aG = aE
	goto bd
be:
	m.StepsLeft = b - 1
	Fn3993(m, aF, 16997534, aG)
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
func Fn6871(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cS, cT, cU, cV, cW, z, cX, cY, cZ, c0, c1, f, i, bK, W int32
	var X, c2, c3, c4, c5, c6, c7, c8, l, c9, Y, da, bL, db, bM, Z int32
	var dc, bN, dd, de, aa, G, H, I, df, bO, dg, dh, ar, di, a4, dj int32
	var dk, dl, dm, dn, as, do, dp, dq, dr, J, A, bP, bQ, ds, dt, du int32
	var dv, dw, dx, dy, ab, dz, dA, bR, j, at, dB, bS, dC, bT, dD, dE int32
	var a5, dF, n, dG, ac, dH, dI, dJ, dK, bU, dL, a6, dM, ad, dN, au int32
	var av, dO, dP, dQ, dR, dS, aw, dT, bV, dU, dV, bW, a7, dW, ax, ay int32
	var az, aA, dX, dY, dZ, d0, d1, d2, aB, d3, d4, d5, bX, bY, d6, aC int32
	var d7, d8, aD, d9, ea, eb, a8, ec, o, k, bZ, aE, B, ed, ee, ae int32
	var ef, b0, g, a9, eg, eh, b1, b2, ei, p, b3, ej, b4, b5, b6, K int32
	var L, af, ag, ek, b7, el, em, en, eo, ep, ba, eq, er, c, b8, es int32
	var et, eu, ev, ew, ex, ey, N, ez, bb, eA, eB, b9, ca, bc, eC, cb int32
	var eD, eE, cc, eF, eG, O, eH, eI, cd, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, ce, eS, eT, cf, eU, ah, ai, eV, eW, eX, eY, eZ, e0, bd int32
	var e1, e2, e3, e4, e5, e6, aj, e7, cg, e8, e9, fa, fb, fc, be, fd int32
	var fe, d, ch, ff, fg, fh, fi, fj, fk, fl, P, fm, bf, fn, fo, ci int32
	var cj, bg, fp, ck, fq, fr, cl, fs, ft, Q, fu, fv, cm, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, cn, fF, fG, co, fH, ak, al, fI, fJ, fK int32
	var fL, fM, fN, bh, fO, fP, fQ, fR, fS, aF, am, aG, fT, fU, cp, bi int32
	var bj, fV, cq, bk, fW, aH, fX, fY, fZ, f0, f1, aI, f2, f3, f4, cr int32
	var cs, ct, f5, f6, f7, f8, f9, ga, gb, bl, gc, gd, bm, cu, ge, aJ int32
	var aK, bn, gf, cv, gg, gh, y, gi, bo, gj, gk, gl, cw, gm, gn, cx int32
	var cy, cz, gp, gq, gr, gs, gt, gu, aL, gv, gw, gx, cA, gy, bp, gz int32
	var R, cB, cC, cD, gA, cE, gB, cF, gC, gD, gE, aM, aN, aO, aP, gF int32
	var gG, gH, bq, gI, S, an, aQ, aR, aS, gJ, cG, gK, gL, gM, gN, gO int32
	var aT, gP, gQ, gR, gS, br, bs, bt, cH, gT, gU, gV, gW, gX, gY, gZ int32
	var bu, g0, g1, T, aU, aV, C, g2, cI, g3, g4, g5, g6, bv, g7, bw int32
	var g8, g9, cJ, ha, cK, cL, hb, hc, hd, he, hf, hg, aW, hh, hi, hj int32
	var cM, hk, cN, hl, q, r, s, t, u, v, hm, hn, ho, hp, hq, hr int32
	var D, hs, ht, hu int32
	var cO, hv, hw, h, e, hx, E, hy, hz, bx, by, hA, bz, bA, cP, hB float64
	var ao, U, aX, hC, F, hD, hE, bB, bC, hF, bD, bE, cQ, hG, ap, V float64
	var aY, aZ, a0, hH, cR, bF, bG, hI, a1, hJ, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cO = float64(0)
	cS = m.G1
	if cS == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	X = aq
	h = cO
	e = cO
u:
	c2 = m.G1
	if c2 == 2 {
		goto v
	}
	l = aq
w:
	c9 = m.G1
	if c9 != 0 {
		goto x
	}
	Y = i & 1
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	df = m.G1
	bO = 0
	if base.B2i32(df == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	aD = aa
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	o = a8
	k = aC
	bZ = G
	aE = H
	B = I
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ae = bZ
M:
	ef = m.G1
	if ef == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	aj = o
U:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fS = m.G1
	if fS == 0 {
		cp = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aG = ag
	aZ = aX
	a0 = aY
l:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cR = aZ
Z:
	cp = aF
	bi = am
	bj = aG
	bF = a0
	bG = cR
X:
	fV = m.G1
	if fV == 0 {
		goto aa
	}
	bk = cp
	a1 = bG
ab:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gz = m.G1
	if gz == 0 {
		goto ae
	}
	R = bp
	cB = g
	cC = bi
	cD = bj
	bI = a1
	bJ = bF
af:
	gA = m.G1
	if gA == 0 {
		goto ag
	}
	aM = k
	aN = cB
	aO = cC
	aP = cD
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gI = m.G1
	if gI == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	aS = aP
	a2 = bI
	a3 = bJ
j:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cN = S
am:
	hl = m.G1
	if hl == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 36
	cW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hv = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hw = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cX
	i = c1
	bK = cY
	W = cZ
	X = c0
	h = hv
	e = hw
	goto u
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = v
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
v:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	l = c8
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	dc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	dd = *(*int32)(unsafe.Add(a, uint32(bN)))
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = de
	H = dc
	I = dd
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	db = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		bZ = db
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 18725124
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 18726620
at:
	Z = bM
	goto g
ar:
	Z = 18725120
	goto g
aq:
	Z = 18725116
	goto g
as:
	bM = 18725052
	goto at
B:
	m.StepsLeft = b - 1
	dg = Fn5913(m, i, I)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		q = aa
		r = i
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 0
		goto a
	}
	ar = dg
	goto C
D:
	a4 = 0
	dj = m.G1
	if dj == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	ds = m.G1
	if ds == 2 {
		goto aw
	}
	ab = a4
ax:
	dz = m.G1
	if dz == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dB = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dG = m.G1
	if dG != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
aH:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dM = m.G1
	if dM == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dN = m.G1
	if dN == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	aw = au
aP:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bW = aw
aR:
	a7 = bW
n:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bY = 1
	d6 = m.G1
	if d6 == bY {
		q = aa
		r = ar
		s = G
		t = H
		u = I
		w = h
		x = e
		v = bY
		goto a
	}
	aC = bX
	goto E
au:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	dp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = do
	A = dr
	bP = dp
	bQ = dq
	goto av
h:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bX = 0
	goto o
aw:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ab = dy
	goto ax
ay:
	dA = m.G0
	bR = dA - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dB
	goto aB
aC:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dF = m.G1
	if dF == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dD = Fn5918(m, J, A)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dD
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if dI&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dK = Fn3309(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dL = m.G1
	if dL == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dK
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5883(m, au, av)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dS
	goto aP
aQ:
	bV = 1
	m.StepsLeft = b - 1
	dU = Fn8625(m, aw, 43, bV, j)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == bV {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bW = dU
	goto aR
aS:
	m.G0 = j + 16
	bX = a7
	goto o
F:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = d8
	goto G
H:
	m.StepsLeft = b - 1
	ea = Fn6872(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		q = aD
		r = aC
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 2
		goto a
	}
	a8 = ea
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = ee&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		aS = B
		a2 = h
		a3 = e
		goto j
	case 11:
		R = o
		cB = ae
		cC = aE
		cD = B
		bI = h
		bJ = e
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b0
	a9 = b0 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b3 = p & 1
	if b3 != 0 {
		aF = o
		am = p
		aG = b3
		aZ = h
		a0 = e
		goto l
	}
	ej = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = ej
		goto d
	}
	b4 = p & 2
	if b4 != 0 {
		K = p
		L = b4
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = base.B2i32(b5&31 == 10)
	if b5&31 == 10 {
		aF = o
		am = p
		aG = b6
		aZ = h
		a0 = e
		goto l
	}
	K = p
	L = b6
d:
	af = K
	ag = L
	goto Q
aV:
	eh = base.B2i32(g == 0)
	if g == 0 {
		K = eh
		L = B
		goto d
	}
	b1 = g & 2
	if b1 != 0 {
		K = b1
		L = B
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = base.B2i32(b2&31 != 10)
	if b2&31 != 10 {
		K = ei
		L = B
		goto d
	}
	goto aW
R:
	b7 = 0
	el = m.G1
	if el == 2 {
		goto aX
	}
	c = g
	b8 = b7
	E = float64(0)
aY:
	es = m.G1
	if es == 2 {
		goto aZ
	}
	N = b7
a0:
	ez = m.G1
	if ez != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
	bc = bb
a4:
	eC = m.G1
	cb = 0
	if base.B2i32(eC == cb)|base.B2i32(N == cb) != 0 {
		goto a5
	}
a6:
	eE = m.G1
	if eE == 0 {
		goto a7
	}
	cc = bc
a8:
	eF = m.G1
	if eF == 0 {
		goto a9
	}
	O = cc
ba:
	eH = m.G1
	if eH == 0 {
		goto bb
	}
bc:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	by = bx
bg:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eN = m.G1
	if eN == 0 {
		goto bj
	}
	bA = bz
bk:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eQ = m.G1
	if eQ == 0 {
		goto bn
	}
	cP = bA
bo:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cf = c
bq:
	eU = m.G1
	if eU == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e4 = m.G1
	if e4 == 1 {
		q = o
		r = k
		s = g
		t = af
		u = ag
		w = h
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ba)))
	er = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hx = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	c = eq
	b8 = er
	E = hx
	goto aY
e:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = ai
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	U = float64(0)
	goto b
aZ:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	N = ey
	goto a0
a1:
	bb = b8
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	b9 = 0
	ca = base.B2i32(c&1 == b9)
	if ca == b9 {
		goto bu
	}
	bc = ca
	goto a4
bs:
	eB = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cc = eB
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eG&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cP = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hy = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hy
	goto b
bd:
	m.StepsLeft = b - 1
	hz = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eJ = m.G1
	if eJ == cd {
		ah = O
		ao = E
		ai = cd
		goto e
	}
	bx = hz
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hA = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hA
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ce = 4
	m.StepsLeft = b - 1
	eS = Fn6094(m, c, ce, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ah = O
		ao = cP
		ai = ce
		goto e
	}
	cf = eS
	goto bq
br:
	hB = *(*float64)(unsafe.Add(a, uint32(cf+12)))
	U = hB
	goto b
T:
	e6 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e6
	goto U
V:
	cg = 0
	e8 = m.G1
	if e8 == 2 {
		goto bw
	}
	d = aj
	ch = cg
	F = float64(0)
bx:
	ff = m.G1
	if ff == 2 {
		goto by
	}
	P = cg
bz:
	fm = m.G1
	if fm != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fn = m.G1
	if fn == 0 {
		goto bC
	}
	bg = bf
bD:
	fp = m.G1
	ck = 0
	if base.B2i32(fp == ck)|base.B2i32(P == ck) != 0 {
		goto bE
	}
bF:
	fr = m.G1
	if fr == 0 {
		goto bG
	}
	cl = bg
bH:
	fs = m.G1
	if fs == 0 {
		goto bI
	}
	Q = cl
bJ:
	fu = m.G1
	if fu == 0 {
		goto bK
	}
bL:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fx = m.G1
	if fx == 0 {
		goto bO
	}
	bC = bB
bP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fA = m.G1
	if fA == 0 {
		goto bS
	}
	bE = bD
bT:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fD = m.G1
	if fD == 0 {
		goto bW
	}
	cQ = bE
bX:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	co = d
bZ:
	fH = m.G1
	if fH == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fR = m.G1
	if fR == 1 {
		q = aj
		r = k
		s = g
		t = af
		u = ag
		w = aX
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hC = *(*float64)(unsafe.Add(a, uint32(be)+8))
	d = fd
	ch = fe
	F = hC
	goto bx
f:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = al
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	V = float64(0)
	goto c
by:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	P = fl
	goto bz
bA:
	bf = ch
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	ci = 0
	cj = base.B2i32(d&1 == ci)
	if cj == ci {
		goto b3
	}
	bg = cj
	goto bD
b1:
	fo = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cl = fo
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ft&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cQ = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hD = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hD
	goto c
bM:
	m.StepsLeft = b - 1
	hE = Fn3300(m, d)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fw = m.G1
	if fw == cm {
		ak = Q
		ap = F
		al = cm
		goto f
	}
	bB = hE
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hF = Fn6115(m, d)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hF
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cn = 4
	m.StepsLeft = b - 1
	fF = Fn6094(m, d, cn, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ak = Q
		ap = cQ
		al = cn
		goto f
	}
	co = fF
	goto bZ
b0:
	hG = *(*float64)(unsafe.Add(a, uint32(co+12)))
	V = hG
	goto c
Y:
	m.StepsLeft = b - 1
	hH = Fn5942(m, g, am)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		q = aF
		r = k
		s = g
		t = am
		u = aG
		w = aZ
		x = a0
		v = 5
		goto a
	}
	cR = hH
	goto Z
aa:
	cq = k + 12
	hI = *(*float64)(unsafe.Add(a, uint32(cq)))
	bk = cq
	a1 = base.F64_add(bG, hI)
	goto ab
ac:
	aH = 0
	fX = m.G1
	if fX == 2 {
		goto b5
	}
	bH = a1
	cr = aH
	cs = aH
	ct = aH
b6:
	f5 = m.G1
	if f5 == 2 {
		goto b7
	}
	bl = aH
b8:
	gc = m.G1
	if gc == 0 {
		goto b9
	}
	aJ = cr
	aK = cs
	bn = ct
ca:
	gf = m.G1
	cv = 0
	if base.B2i32(gf == cv)|base.B2i32(bl == cv) != 0 {
		goto cb
	}
	y = aJ
cc:
	gi = m.G1
	if gi == 0 {
		goto cd
	}
	bo = aK
ce:
	gj = m.G1
	if gj == 0 {
		goto cf
	}
cg:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gn = m.G1
	if gn == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		q = bk
		r = k
		s = g
		t = bi
		u = bj
		w = a1
		x = bF
		v = 6
		goto a
	}
	bp = cA
	goto ad
b5:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f1)))
	hJ = *(*float64)(unsafe.Add(a, uint32(aI)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hJ
	cr = f4
	cs = f2
	ct = f3
	goto b6
q:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cz
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 20
	cA = 0
	goto p
b7:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bl = gb
	goto b8
b9:
	gd = m.G0
	bm = gd - 16
	m.G0 = bm
	cu = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cu
	ge = *(*int32)(unsafe.Add(a, _consts[70]))
	aJ = cu
	aK = ge
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gg = Fn4462(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		cx = aJ
		cy = aK
		cz = 0
		goto q
	}
	y = gg
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gk&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn8431(m, y)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gm = m.G1
	if gm == cw {
		cx = y
		cy = bo
		cz = cw
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cA = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cE = 12
	gB = *(*int32)(unsafe.Add(a, uint32(R+cE)))
	cF = 16
	gC = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	gD = *(*int32)(unsafe.Add(a, uint32(k+cE)))
	gE = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	aM = gE
	aN = gB
	aO = gC
	aP = gD
	goto ah
ai:
	m.StepsLeft = b - 1
	gG = Fn6873(m, R, aN, aO, aP, aM, 43)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		u = aP
		w = bI
		x = bJ
		v = 7
		goto a
	}
	bq = gG
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cG = 0
	gK = m.G1
	if gK == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 43
	cH = cG
ck:
	gT = m.G1
	if gT == 2 {
		goto cl
	}
	bu = cG
cm:
	g0 = m.G1
	if g0 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cH
co:
	g2 = m.G1
	cI = 0
	if base.B2i32(g2 == cI)|base.B2i32(bu == cI) != 0 {
		goto cp
	}
cq:
	g4 = m.G1
	if g4 == 0 {
		goto cr
	}
	bv = aU
cs:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cJ = aV
cu:
	ha = m.G1
	if ha == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hk = m.G1
	if hk == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		u = aS
		w = a2
		x = a3
		v = 8
		goto a
	}
	cN = cM
	goto am
cj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(aT)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gP
	bs = gQ
	bt = gR
	cH = gS
	goto ck
s:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cL
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cK
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cM = 0
	goto r
cl:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bu = gZ
	goto cm
cn:
	g1 = m.G0
	T = g1 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5883(m, aU, aV)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		cK = aU
		cL = 0
		goto s
	}
	goto cq
cr:
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g6
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	g8 = Fn8625(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == bw {
		cK = bv
		cL = bw
		goto s
	}
	cJ = g8
	goto cu
cv:
	m.G0 = C + 16
	cM = cJ
	goto r
an:
	m.StepsLeft = b
	return cN
}
func Fn6874(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cS, cT, cU, cV, cW, z, cX, cY, cZ, c0, c1, f, i, bK, W int32
	var X, c2, c3, c4, c5, c6, c7, c8, l, c9, Y, da, bL, db, bM, Z int32
	var dc, bN, dd, de, aa, G, H, I, df, bO, dg, dh, ar, di, a4, dj int32
	var dk, dl, dm, dn, as, do, dp, dq, dr, J, A, bP, bQ, ds, dt, du int32
	var dv, dw, dx, dy, ab, dz, dA, bR, j, at, dB, bS, dC, bT, dD, dE int32
	var a5, dF, n, dG, ac, dH, dI, dJ, dK, bU, dL, a6, dM, ad, dN, au int32
	var av, dO, dP, dQ, dR, dS, aw, dT, bV, dU, dV, bW, a7, dW, ax, ay int32
	var az, aA, dX, dY, dZ, d0, d1, d2, aB, d3, d4, d5, bX, bY, d6, aC int32
	var d7, d8, aD, d9, ea, eb, a8, ec, o, k, bZ, aE, B, ed, ee, ae int32
	var ef, b0, g, a9, eg, eh, b1, b2, ei, p, b3, ej, b4, b5, b6, K int32
	var L, af, ag, ek, b7, el, em, en, eo, ep, ba, eq, er, c, b8, es int32
	var et, eu, ev, ew, ex, ey, N, ez, bb, eA, eB, b9, ca, bc, eC, cb int32
	var eD, eE, cc, eF, eG, O, eH, eI, cd, eJ, eK, eL, eM, eN, eO, eP int32
	var eQ, eR, ce, eS, eT, cf, eU, ah, ai, eV, eW, eX, eY, eZ, e0, bd int32
	var e1, e2, e3, e4, e5, e6, aj, e7, cg, e8, e9, fa, fb, fc, be, fd int32
	var fe, d, ch, ff, fg, fh, fi, fj, fk, fl, P, fm, bf, fn, fo, ci int32
	var cj, bg, fp, ck, fq, fr, cl, fs, ft, Q, fu, fv, cm, fw, fx, fy int32
	var fz, fA, fB, fC, fD, fE, cn, fF, fG, co, fH, ak, al, fI, fJ, fK int32
	var fL, fM, fN, bh, fO, fP, fQ, fR, fS, aF, am, aG, fT, fU, cp, bi int32
	var bj, fV, cq, bk, fW, aH, fX, fY, fZ, f0, f1, aI, f2, f3, f4, cr int32
	var cs, ct, f5, f6, f7, f8, f9, ga, gb, bl, gc, gd, bm, cu, ge, aJ int32
	var aK, bn, gf, cv, gg, gh, y, gi, bo, gj, gk, gl, cw, gm, gn, cx int32
	var cy, cz, gp, gq, gr, gs, gt, gu, aL, gv, gw, gx, cA, gy, bp, gz int32
	var R, cB, cC, cD, gA, cE, gB, cF, gC, gD, gE, aM, aN, aO, aP, gF int32
	var gG, gH, bq, gI, S, an, aQ, aR, aS, gJ, cG, gK, gL, gM, gN, gO int32
	var aT, gP, gQ, gR, gS, br, bs, bt, cH, gT, gU, gV, gW, gX, gY, gZ int32
	var bu, g0, g1, T, aU, aV, C, g2, cI, g3, g4, g5, g6, bv, g7, bw int32
	var g8, g9, cJ, ha, cK, cL, hb, hc, hd, he, hf, hg, aW, hh, hi, hj int32
	var cM, hk, cN, hl, q, r, s, t, u, v, hm, hn, ho, hp, hq, hr int32
	var D, hs, ht, hu int32
	var cO, hv, hw, h, e, hx, E, hy, hz, bx, by, hA, bz, bA, cP, hB float64
	var ao, U, aX, hC, F, hD, hE, bB, bC, hF, bD, bE, cQ, hG, ap, V float64
	var aY, aZ, a0, hH, cR, bF, bG, hI, a1, hJ, bH, bI, bJ, a2, a3, w float64
	var x float64
	aq = 0
	cO = float64(0)
	cS = m.G1
	if cS == 2 {
		goto t
	}
	f = l0
	i = l1
	bK = aq
	W = aq
	X = aq
	h = cO
	e = cO
u:
	c2 = m.G1
	if c2 == 2 {
		goto v
	}
	l = aq
w:
	c9 = m.G1
	if c9 != 0 {
		goto x
	}
	Y = i & 1
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	aa = f
	G = Y
	H = W
	I = X
A:
	df = m.G1
	bO = 0
	if base.B2i32(df == bO)|base.B2i32(l == bO) != 0 {
		goto B
	}
	ar = i
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(l == 1) != 0 {
		goto D
	}
	aC = ar
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	aD = aa
G:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	a8 = aD
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	o = a8
	k = aC
	bZ = G
	aE = H
	B = I
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	ae = bZ
M:
	ef = m.G1
	if ef == 0 {
		goto N
	}
	g = ae
	a9 = aE
O:
	eg = m.G1
	if eg == 0 {
		goto P
	}
	af = a9
	ag = B
Q:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aX = h
S:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	aj = o
U:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	aY = e
W:
	fS = m.G1
	if fS == 0 {
		cp = aj
		bi = af
		bj = ag
		bF = aY
		bG = base.F64_div(aX, aY)
		goto X
	}
	aF = aj
	am = af
	aG = ag
	aZ = aX
	a0 = aY
l:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(l == 5) != 0 {
		goto Y
	}
	cR = aZ
Z:
	cp = aF
	bi = am
	bj = aG
	bF = a0
	bG = cR
X:
	fV = m.G1
	if fV == 0 {
		goto aa
	}
	bk = cp
	a1 = bG
ab:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(l == 6) != 0 {
		goto ac
	}
	bp = bk
ad:
	gz = m.G1
	if gz == 0 {
		goto ae
	}
	R = bp
	cB = g
	cC = bi
	cD = bj
	bI = a1
	bJ = bF
af:
	gA = m.G1
	if gA == 0 {
		goto ag
	}
	aM = k
	aN = cB
	aO = cC
	aP = cD
ah:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(l == 7) != 0 {
		goto ai
	}
	bq = R
aj:
	gI = m.G1
	if gI == 0 {
		goto ak
	}
	S = bq
	an = aM
	aQ = aN
	aR = aO
	aS = aP
	a2 = bI
	a3 = bJ
j:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(l == 8) != 0 {
		goto al
	}
	cN = S
am:
	hl = m.G1
	if hl == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 36
	cW = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	hv = *(*float64)(unsafe.Add(a, uint32(z)+20))
	hw = *(*float64)(unsafe.Add(a, uint32(z)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	f = cX
	i = c1
	bK = cY
	W = cZ
	X = c0
	h = hv
	e = hw
	goto u
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = v
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(D))) = q
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*float64)(unsafe.Add(a, uint32(D)+20)) = w
	*(*float64)(unsafe.Add(a, uint32(D)+28)) = x
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 36
	m.StepsLeft = b
	return 0
v:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	l = c8
	goto w
x:
	Y = bK
	goto y
z:
	if Y == 0 {
		goto ao
	}
ap:
	if f == 0 {
		goto m
	}
	if f&3 != 0 {
		goto m
	}
	Z = f + 4
g:
	dc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bN = f + 16
	dd = *(*int32)(unsafe.Add(a, uint32(bN)))
	de = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bN
	G = de
	H = dc
	I = dd
	goto A
ao:
	if i == 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	if i&2 != 0 {
		S = f
		an = i
		aQ = Y
		aR = W
		aS = X
		a2 = h
		a3 = e
		goto j
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i)))
	db = base.B2i32(bL&31 != 10)
	if bL&31 != 10 {
		o = f
		k = i
		bZ = db
		aE = W
		B = X
		goto K
	}
	goto ap
m:
	switch f {
	case 0:
		Z = 18725124
		goto g
	default:
	case 2:
		goto aq
	case 6:
		goto ar
	}
	if f&1 != 0 {
		goto as
	}
	bM = 18726620
at:
	Z = bM
	goto g
ar:
	Z = 18725120
	goto g
aq:
	Z = 18725116
	goto g
as:
	bM = 18725052
	goto at
B:
	m.StepsLeft = b - 1
	dg = Fn5913(m, i, I)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		q = aa
		r = i
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 0
		goto a
	}
	ar = dg
	goto C
D:
	a4 = 0
	dj = m.G1
	if dj == 2 {
		goto au
	}
	J = H
	A = ar
	bP = a4
	bQ = a4
av:
	ds = m.G1
	if ds == 2 {
		goto aw
	}
	ab = a4
ax:
	dz = m.G1
	if dz == 0 {
		goto ay
	}
	j = bP
	at = bQ
az:
	dB = m.G1
	if at != 0 {
		goto aA
	}
	bS = 1
aB:
	if bS != 0 {
		goto aC
	}
	n = J
aD:
	dG = m.G1
	if dG != 0 {
		goto aE
	}
	ac = base.B2i32(n == 0)
aF:
	dH = m.G1
	if dH == 0 {
		goto aG
	}
aH:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(ab == 1) != 0 {
		goto aI
	}
	a6 = n
aJ:
	dM = m.G1
	if dM == 0 {
		a7 = a6
		goto n
	}
	ad = a6
k:
	dN = m.G1
	if dN == 0 {
		goto aK
	}
	au = ad
	av = A
aL:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(ab == 2) != 0 {
		goto aM
	}
aN:
	dQ = m.G1
	if dQ == 0 {
		goto aO
	}
	aw = au
aP:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ab == 3) != 0 {
		goto aQ
	}
	bW = aw
aR:
	a7 = bW
n:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bY = 1
	d6 = m.G1
	if d6 == bY {
		q = aa
		r = ar
		s = G
		t = H
		u = I
		w = h
		x = e
		v = bY
		goto a
	}
	aC = bX
	goto E
au:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	dp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(as)+4))
	J = do
	A = dr
	bP = dp
	bQ = dq
	goto av
h:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aA
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = az
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	bX = 0
	goto o
aw:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	ab = dy
	goto ax
ay:
	dA = m.G0
	bR = dA - 16
	m.G0 = bR
	j = bR
	at = base.B2i32(J&1 == 0)
	goto az
aA:
	bS = dB
	goto aB
aC:
	dC = m.G1
	bT = 0
	if base.B2i32(dC == bT)|base.B2i32(ab == bT) != 0 {
		goto aT
	}
	a5 = J
aU:
	dF = m.G1
	if dF == 0 {
		a7 = a5
		goto n
	}
	n = a5
	goto aD
aT:
	m.StepsLeft = b - 1
	dD = Fn5919(m, J, A)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		ax = J
		ay = A
		az = at
		aA = 0
		goto h
	}
	a5 = dD
	goto aU
aE:
	ac = at
	goto aF
aG:
	if ac != 0 {
		ad = n
		goto k
	}
	if n&2 != 0 {
		ad = n
		goto k
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if dI&31 != 10 {
		ad = n
		goto k
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	dK = Fn3314(m, n, A)
	a = m.M
	b = m.StepsLeft
	bU = 1
	dL = m.G1
	if dL == bU {
		ax = n
		ay = A
		az = ac
		aA = bU
		goto h
	}
	a6 = dK
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	au = j + 12
	av = j + 8
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5883(m, au, av)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		ax = au
		ay = av
		az = ac
		aA = 2
		goto h
	}
	goto aN
aO:
	dR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aw = dS
	goto aP
aQ:
	bV = 1
	m.StepsLeft = b - 1
	dU = Fn8625(m, aw, 45, bV, j)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == bV {
		ax = aw
		ay = av
		az = ac
		aA = 3
		goto h
	}
	bW = dU
	goto aR
aS:
	m.G0 = j + 16
	bX = a7
	goto o
F:
	d8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	aD = d8
	goto G
H:
	m.StepsLeft = b - 1
	ea = Fn6872(m, G, aC, aD)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		q = aD
		r = aC
		s = G
		t = H
		u = I
		w = h
		x = e
		v = 2
		goto a
	}
	a8 = ea
	goto I
J:
	m.StepsLeft = b
	return a8
L:
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = ee&31 - 4
	goto M
N:
	switch ae {
	case 0:
	default:
		S = o
		an = k
		aQ = ae
		aR = aE
		aS = B
		a2 = h
		a3 = e
		goto j
	case 11:
		R = o
		cB = ae
		cC = aE
		cD = B
		bI = h
		bJ = e
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	g = b0
	a9 = b0 & 1
	goto O
P:
	if a9 == 0 {
		goto aV
	}
aW:
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	b3 = p & 1
	if b3 != 0 {
		aF = o
		am = p
		aG = b3
		aZ = h
		a0 = e
		goto l
	}
	ej = base.B2i32(p == 0)
	if p == 0 {
		K = p
		L = ej
		goto d
	}
	b4 = p & 2
	if b4 != 0 {
		K = p
		L = b4
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(p)))
	b6 = base.B2i32(b5&31 == 10)
	if b5&31 == 10 {
		aF = o
		am = p
		aG = b6
		aZ = h
		a0 = e
		goto l
	}
	K = p
	L = b6
d:
	af = K
	ag = L
	goto Q
aV:
	eh = base.B2i32(g == 0)
	if g == 0 {
		K = eh
		L = B
		goto d
	}
	b1 = g & 2
	if b1 != 0 {
		K = b1
		L = B
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	ei = base.B2i32(b2&31 != 10)
	if b2&31 != 10 {
		K = ei
		L = B
		goto d
	}
	goto aW
R:
	b7 = 0
	el = m.G1
	if el == 2 {
		goto aX
	}
	c = g
	b8 = b7
	E = float64(0)
aY:
	es = m.G1
	if es == 2 {
		goto aZ
	}
	N = b7
a0:
	ez = m.G1
	if ez != 0 {
		goto a1
	}
	bb = base.B2i32(c == 0)
a2:
	eA = m.G1
	if eA == 0 {
		goto a3
	}
	bc = bb
a4:
	eC = m.G1
	cb = 0
	if base.B2i32(eC == cb)|base.B2i32(N == cb) != 0 {
		goto a5
	}
a6:
	eE = m.G1
	if eE == 0 {
		goto a7
	}
	cc = bc
a8:
	eF = m.G1
	if eF == 0 {
		goto a9
	}
	O = cc
ba:
	eH = m.G1
	if eH == 0 {
		goto bb
	}
bc:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(N == 1) != 0 {
		goto bd
	}
	bx = E
be:
	eK = m.G1
	if eK == 0 {
		goto bf
	}
	by = bx
bg:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(N == 2) != 0 {
		goto bh
	}
	bz = by
bi:
	eN = m.G1
	if eN == 0 {
		goto bj
	}
	bA = bz
bk:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(N == 3) != 0 {
		goto bl
	}
bm:
	eQ = m.G1
	if eQ == 0 {
		goto bn
	}
	cP = bA
bo:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(N == 4) != 0 {
		goto bp
	}
	cf = c
bq:
	eU = m.G1
	if eU == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e4 = m.G1
	if e4 == 1 {
		q = o
		r = k
		s = g
		t = af
		u = ag
		w = h
		x = e
		v = 3
		goto a
	}
	aX = U
	goto S
aX:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ba)))
	er = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	hx = *(*float64)(unsafe.Add(a, uint32(ba)+8))
	c = eq
	b8 = er
	E = hx
	goto aY
e:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = ai
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = c
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(bd)+8)) = ao
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 16
	U = float64(0)
	goto b
aZ:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	N = ey
	goto a0
a1:
	bb = b8
	goto a2
a3:
	if bb == 0 {
		goto bs
	}
bt:
	b9 = 0
	ca = base.B2i32(c&1 == b9)
	if ca == b9 {
		goto bu
	}
	bc = ca
	goto a4
bs:
	eB = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		cc = eB
		goto a8
	}
	goto bt
bu:
	U = base.F64_convert_i32_s(c >> 1)
	goto b
a5:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		ah = bc
		ao = E
		ai = 0
		goto e
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	O = eG&31 - 4
	goto ba
bb:
	switch O {
	case 0:
		goto bv
	case 1:
		bA = E
		goto bk
	default:
		cP = E
		goto bo
	case 6:
	case 11:
		by = E
		goto bg
	}
	goto bc
bv:
	hy = *(*float64)(unsafe.Add(a, uint32(c+12)))
	U = hy
	goto b
bd:
	m.StepsLeft = b - 1
	hz = Fn3300(m, c)
	a = m.M
	b = m.StepsLeft
	cd = 1
	eJ = m.G1
	if eJ == cd {
		ah = O
		ao = E
		ai = cd
		goto e
	}
	bx = hz
	goto be
bf:
	U = bx
	goto b
bh:
	m.StepsLeft = b - 1
	hA = Fn6115(m, c)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		ah = O
		ao = by
		ai = 2
		goto e
	}
	bz = hA
	goto bi
bj:
	U = bz
	goto b
bl:
	m.StepsLeft = b - 1
	Fn4036(m, c, 16798879)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		ah = O
		ao = bA
		ai = 3
		goto e
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	ce = 4
	m.StepsLeft = b - 1
	eS = Fn6094(m, c, ce, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == 1 {
		ah = O
		ao = cP
		ai = ce
		goto e
	}
	cf = eS
	goto bq
br:
	hB = *(*float64)(unsafe.Add(a, uint32(cf+12)))
	U = hB
	goto b
T:
	e6 = *(*int32)(unsafe.Add(a, uint32(o+16)))
	aj = e6
	goto U
V:
	cg = 0
	e8 = m.G1
	if e8 == 2 {
		goto bw
	}
	d = aj
	ch = cg
	F = float64(0)
bx:
	ff = m.G1
	if ff == 2 {
		goto by
	}
	P = cg
bz:
	fm = m.G1
	if fm != 0 {
		goto bA
	}
	bf = base.B2i32(d == 0)
bB:
	fn = m.G1
	if fn == 0 {
		goto bC
	}
	bg = bf
bD:
	fp = m.G1
	ck = 0
	if base.B2i32(fp == ck)|base.B2i32(P == ck) != 0 {
		goto bE
	}
bF:
	fr = m.G1
	if fr == 0 {
		goto bG
	}
	cl = bg
bH:
	fs = m.G1
	if fs == 0 {
		goto bI
	}
	Q = cl
bJ:
	fu = m.G1
	if fu == 0 {
		goto bK
	}
bL:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(P == 1) != 0 {
		goto bM
	}
	bB = F
bN:
	fx = m.G1
	if fx == 0 {
		goto bO
	}
	bC = bB
bP:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(P == 2) != 0 {
		goto bQ
	}
	bD = bC
bR:
	fA = m.G1
	if fA == 0 {
		goto bS
	}
	bE = bD
bT:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(P == 3) != 0 {
		goto bU
	}
bV:
	fD = m.G1
	if fD == 0 {
		goto bW
	}
	cQ = bE
bX:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(P == 4) != 0 {
		goto bY
	}
	co = d
bZ:
	fH = m.G1
	if fH == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fR = m.G1
	if fR == 1 {
		q = aj
		r = k
		s = g
		t = af
		u = ag
		w = aX
		x = e
		v = 4
		goto a
	}
	aY = V
	goto W
bw:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 16
	fc = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(be)))
	fe = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hC = *(*float64)(unsafe.Add(a, uint32(be)+8))
	d = fd
	ch = fe
	F = hC
	goto bx
f:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = al
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ak
	*(*float64)(unsafe.Add(a, uint32(bh)+8)) = ap
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	V = float64(0)
	goto c
by:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	P = fl
	goto bz
bA:
	bf = ch
	goto bB
bC:
	if bf == 0 {
		goto b1
	}
b2:
	ci = 0
	cj = base.B2i32(d&1 == ci)
	if cj == ci {
		goto b3
	}
	bg = cj
	goto bD
b1:
	fo = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		cl = fo
		goto bH
	}
	goto b2
b3:
	V = base.F64_convert_i32_s(d >> 1)
	goto c
bE:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		ak = bg
		ap = F
		al = 0
		goto f
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	Q = ft&31 - 4
	goto bJ
bK:
	switch Q {
	case 0:
		goto b4
	case 1:
		bE = F
		goto bT
	default:
		cQ = F
		goto bX
	case 6:
	case 11:
		bC = F
		goto bP
	}
	goto bL
b4:
	hD = *(*float64)(unsafe.Add(a, uint32(d+12)))
	V = hD
	goto c
bM:
	m.StepsLeft = b - 1
	hE = Fn3300(m, d)
	a = m.M
	b = m.StepsLeft
	cm = 1
	fw = m.G1
	if fw == cm {
		ak = Q
		ap = F
		al = cm
		goto f
	}
	bB = hE
	goto bN
bO:
	V = bB
	goto c
bQ:
	m.StepsLeft = b - 1
	hF = Fn6115(m, d)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		ak = Q
		ap = bC
		al = 2
		goto f
	}
	bD = hF
	goto bR
bS:
	V = bD
	goto c
bU:
	m.StepsLeft = b - 1
	Fn4036(m, d, 16798879)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		ak = Q
		ap = bE
		al = 3
		goto f
	}
	goto bV
bW:
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cn = 4
	m.StepsLeft = b - 1
	fF = Fn6094(m, d, cn, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ak = Q
		ap = cQ
		al = cn
		goto f
	}
	co = fF
	goto bZ
b0:
	hG = *(*float64)(unsafe.Add(a, uint32(co+12)))
	V = hG
	goto c
Y:
	m.StepsLeft = b - 1
	hH = Fn5942(m, g, am)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		q = aF
		r = k
		s = g
		t = am
		u = aG
		w = aZ
		x = a0
		v = 5
		goto a
	}
	cR = hH
	goto Z
aa:
	cq = k + 12
	hI = *(*float64)(unsafe.Add(a, uint32(cq)))
	bk = cq
	a1 = base.F64_sub(bG, hI)
	goto ab
ac:
	aH = 0
	fX = m.G1
	if fX == 2 {
		goto b5
	}
	bH = a1
	cr = aH
	cs = aH
	ct = aH
b6:
	f5 = m.G1
	if f5 == 2 {
		goto b7
	}
	bl = aH
b8:
	gc = m.G1
	if gc == 0 {
		goto b9
	}
	aJ = cr
	aK = cs
	bn = ct
ca:
	gf = m.G1
	cv = 0
	if base.B2i32(gf == cv)|base.B2i32(bl == cv) != 0 {
		goto cb
	}
	y = aJ
cc:
	gi = m.G1
	if gi == 0 {
		goto cd
	}
	bo = aK
ce:
	gj = m.G1
	if gj == 0 {
		goto cf
	}
cg:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(bl == 1) != 0 {
		goto ch
	}
i:
	gn = m.G1
	if gn == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gy = m.G1
	if gy == 1 {
		q = bk
		r = k
		s = g
		t = bi
		u = bj
		w = a1
		x = bF
		v = 6
		goto a
	}
	bp = cA
	goto ad
b5:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f1)))
	hJ = *(*float64)(unsafe.Add(a, uint32(aI)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bH = hJ
	cr = f4
	cs = f2
	ct = f3
	goto b6
q:
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = cz
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt + 4
	gu = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*float64)(unsafe.Add(a, uint32(aL))) = bH
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cx
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cy
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bn
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 20
	cA = 0
	goto p
b7:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bl = gb
	goto b8
b9:
	gd = m.G0
	bm = gd - 16
	m.G0 = bm
	cu = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cu
	ge = *(*int32)(unsafe.Add(a, _consts[70]))
	aJ = cu
	aK = ge
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gg = Fn4462(m, aJ, aK, 4, 20)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		cx = aJ
		cy = aK
		cz = 0
		goto q
	}
	y = gg
	goto cc
cd:
	*(*float64)(unsafe.Add(a, uint32(y+12))) = bH
	bo = base.B2i32(y == 0)
	goto ce
cf:
	if bo != 0 {
		goto i
	}
	if y&3 != 0 {
		goto i
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if gk&8 != 0 {
		goto i
	}
	goto cg
ch:
	m.StepsLeft = b - 1
	Fn8431(m, y)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gm = m.G1
	if gm == cw {
		cx = y
		cy = bo
		cz = cw
		goto q
	}
	goto i
ci:
	m.G0 = bn + 16
	cA = y
	goto p
ae:
	m.StepsLeft = b
	return bp
ag:
	cE = 12
	gB = *(*int32)(unsafe.Add(a, uint32(R+cE)))
	cF = 16
	gC = *(*int32)(unsafe.Add(a, uint32(R+cF)))
	gD = *(*int32)(unsafe.Add(a, uint32(k+cE)))
	gE = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	aM = gE
	aN = gB
	aO = gC
	aP = gD
	goto ah
ai:
	m.StepsLeft = b - 1
	gG = Fn6873(m, R, aN, aO, aP, aM, 45)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		q = R
		r = aM
		s = aN
		t = aO
		u = aP
		w = bI
		x = bJ
		v = 7
		goto a
	}
	bq = gG
	goto aj
ak:
	m.StepsLeft = b
	return bq
al:
	cG = 0
	gK = m.G1
	if gK == 2 {
		goto cj
	}
	br = S
	bs = an
	bt = 45
	cH = cG
ck:
	gT = m.G1
	if gT == 2 {
		goto cl
	}
	bu = cG
cm:
	g0 = m.G1
	if g0 == 0 {
		goto cn
	}
	aU = br
	aV = bs
	C = cH
co:
	g2 = m.G1
	cI = 0
	if base.B2i32(g2 == cI)|base.B2i32(bu == cI) != 0 {
		goto cp
	}
cq:
	g4 = m.G1
	if g4 == 0 {
		goto cr
	}
	bv = aU
cs:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(bu == 1) != 0 {
		goto ct
	}
	cJ = aV
cu:
	ha = m.G1
	if ha == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hk = m.G1
	if hk == 1 {
		q = S
		r = an
		s = aQ
		t = aR
		u = aS
		w = a2
		x = a3
		v = 8
		goto a
	}
	cN = cM
	goto am
cj:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 16
	gO = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(aT)))
	gQ = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	br = gP
	bs = gQ
	bt = gR
	cH = gS
	goto ck
s:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = cL
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cK
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 16
	cM = 0
	goto r
cl:
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW - 4
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	bu = gZ
	goto cm
cn:
	g1 = m.G0
	T = g1 - 16
	m.G0 = T
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = br
	aU = T + 12
	aV = T + 8
	C = T
	goto co
cp:
	m.StepsLeft = b - 1
	Fn5883(m, aU, aV)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		cK = aU
		cL = 0
		goto s
	}
	goto cq
cr:
	g5 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C))) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bv = g6
	goto cs
ct:
	bw = 1
	m.StepsLeft = b - 1
	g8 = Fn8625(m, bv, bt, bw, C)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == bw {
		cK = bv
		cL = bw
		goto s
	}
	cJ = g8
	goto cu
cv:
	m.G0 = C + 16
	cM = cJ
	goto r
an:
	m.StepsLeft = b
	return cN
}
func Fn7100(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bn = Fn7102(m, q, j, r)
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
func Fn7172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, a1, a2, A, j, Q, x, f, ad, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, a3, a4, a5, a6, a7, a8, a9, i, ba int32
	var ao, R, S, T, bb, ap, aq, k, B, U, V, W, ar, X, u, g int32
	var l, y, bc, bd, Y, be, bf, bg, C, bh, as, bi, bj, at, bk, bl int32
	var au, e, z, bm, bn, D, bo, av, bp, bq, aw, br, ax, v, bs, bt int32
	var E, bu, bv, bw, Z, bx, by, F, G, bz, bA, bB, w, bC, bD, H int32
	var bE, bF, bG, aa, ay, bH, az, ab, bI, bJ, I, J, n, bK, bL, bM int32
	var K, bN, bO, L, bP, bQ, bR, ac, aA, bS, aB, aC, bT, aD, aE, aF int32
	var bU, aG, aH, N, O, P, bV, o, p, q, r, s, t, bW, bX, bY int32
	var bZ, b0, b1, d, b2, b3, b4 int32
	h = 0
	aI = m.G1
	if aI == 2 {
		goto c
	}
	A = l0
	j = l1
	Q = l2
	x = l3
	f = l4
	ad = h
	ae = h
	af = h
	ag = h
	ah = h
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
d:
	a3 = m.G1
	if a3 == 2 {
		goto e
	}
	i = h
f:
	ba = m.G1
	if ba == 0 {
		goto g
	}
	R = ag
	S = ah
	T = ai
h:
	bb = m.G1
	if bb == 0 {
		goto i
	}
	ap = R
	aq = T
	k = aj
	B = al
	U = am
	V = an
j:
	W = ad
	ar = ae
	X = af
	u = ap
	g = S
	l = aq
	y = ak
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto l
	}
	Y = ar
m:
	be = m.G1
	if be == 0 {
		goto n
	}
	C = Y
o:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(i == as) != 0 {
		goto p
	}
	at = C
q:
	bk = m.G1
	if bk != 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	au = bl
s:
	e = at
	z = au
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	D = W
v:
	bo = m.G1
	if D != 0 {
		goto w
	}
	av = 1
x:
	if av != 0 {
		goto y
	}
	v = z
z:
	bs = m.G1
	if bs == 0 {
		goto A
	}
	E = D
B:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	Z = E
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
	F = Z
	G = y
F:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
	w = G
H:
	bC = m.G1
	if bC == 0 {
		goto I
	}
	H = F
J:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
	aa = H
L:
	if aa != 0 {
		goto M
	}
	ay = -87
N:
	bH = m.G1
	if bH != 0 {
		goto O
	}
	az = ay
P:
	ab = az
Q:
	bI = m.G1
	if bI == 0 {
		goto R
	}
	I = ab
	J = v
	n = g
S:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
	K = I
U:
	bN = m.G1
	if bN == 0 {
		goto V
	}
	L = J
W:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 6) != 0 {
		goto X
	}
	ac = L
Y:
	if ac != 0 {
		goto Z
	}
	aA = -87
aa:
	bS = m.G1
	if bS != 0 {
		goto ab
	}
	aB = aA
ac:
	aC = aB
ad:
	bT = m.G1
	if bT == 0 {
		goto ae
	}
	aG = u
	aH = l
af:
	N = aG
	O = n
	P = aH
b:
	bV = m.G1
	if bV == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + -64
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aN
	j = a2
	Q = aO
	x = aP
	f = aQ
	ad = aR
	ae = aS
	af = aT
	ag = aU
	ah = aV
	ai = aW
	aj = aX
	ak = aY
	al = aZ
	am = a0
	an = a1
	goto d
a:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = t
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = V
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - -64
	m.StepsLeft = b
	return 0
e:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	i = a9
	goto f
g:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	R = base.B2i32(uint32(ao) < uint32(j))
	S = ao
	T = 0
	goto h
i:
	if R != 0 {
		ap = x
		aq = 0
		k = f + 48
		B = f + 8
		U = f + 12
		V = f + 20
		goto j
	}
	N = x
	O = S
	P = T
	goto b
l:
	if u != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(B)))
		Y = base.B2i32(bd != 1)
		goto m
	}
	N = -1
	O = g
	P = l
	goto b
n:
	if Y != 0 {
		bg = *(*int32)(unsafe.Add(a, uint32(V)))
		C = bg
		goto o
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = bf
	z = 1
	goto t
p:
	m.StepsLeft = b - 1
	bi = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		o = W
		p = C
		q = X
		r = g
		s = y
		t = 0
		goto a
	}
	at = bi
	goto q
r:
	au = X
	goto s
u:
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	D = base.B2i32(z == bn)
	goto v
w:
	av = bo
	goto x
y:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 1) != 0 {
		goto ah
	}
	ax = z
ai:
	v = ax
	goto z
ah:
	m.StepsLeft = b - 1
	bq = Fn7102(m, g, j, f)
	a = m.M
	b = m.StepsLeft
	aw = 1
	br = m.G1
	if br == aw {
		o = D
		p = e
		q = z
		r = g
		s = y
		t = aw
		goto a
	}
	ax = bq
	goto ai
A:
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	E = bt
	goto B
C:
	m.StepsLeft = b - 1
	bv = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, e, 11, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = E
		p = e
		q = v
		r = g
		s = y
		t = 2
		goto a
	}
	Z = bv
	goto D
E:
	if Z == 0 {
		N = u
		O = g
		P = l
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	F = -48
	G = by
	goto F
G:
	m.StepsLeft = b - 1
	bA = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = F
		p = e
		q = v
		r = g
		s = G
		t = 3
		goto a
	}
	w = bA
	goto H
I:
	if w != 0 {
		ab = F
		goto Q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	H = bD
	goto J
K:
	m.StepsLeft = b - 1
	bF = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		o = H
		p = e
		q = v
		r = g
		s = w
		t = 4
		goto a
	}
	aa = bF
	goto L
M:
	ay = -55
	goto N
O:
	az = aa
	goto P
R:
	if !(uint32(int32(uint32(ab+e^2147483632)>>4)) < uint32(l)) {
		bJ = *(*int32)(unsafe.Add(a, uint32(k)))
		I = bJ
		J = -48
		n = v + g
		goto S
	}
	m.StepsLeft = b
	return -1
T:
	m.StepsLeft = b - 1
	bL = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, e, 4, f)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		o = I
		p = e
		q = J
		r = n
		s = w
		t = 5
		goto a
	}
	K = bL
	goto U
V:
	if K != 0 {
		aC = J
		goto ad
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	L = bO
	goto W
X:
	m.StepsLeft = b - 1
	bQ = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, e, 10, f)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		o = K
		p = e
		q = L
		r = n
		s = w
		t = 6
		goto a
	}
	ac = bQ
	goto Y
Z:
	aA = -55
	goto aa
ab:
	aB = ac
	goto ac
ae:
	aD = u - 1
	aE = l << 4
	aF = e + aC + aE
	bU = base.B2i32(uint32(n) < uint32(j))
	if uint32(n) < uint32(j) {
		W = K
		ar = bU
		X = aE
		u = aD
		g = n
		l = aF
		y = w
		goto k
	}
	aG = aD
	aH = aF
	goto af
ag:
	if !(x-Q < N) {
		*(*int32)(unsafe.Add(a, uint32(A))) = O
		m.StepsLeft = b
		return P
	}
	m.StepsLeft = b
	return -2
}
func Fn7228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, bk, bl, bm, bn, bo, aq, bp, bq, e, ar, br, bs, bt, bu, bv int32
	var bw, bx, as, by, bz, at, au, d, bA, av, G, j, H, k, aw, ax int32
	var ay, I, J, az, K, l, L, bB, aA, N, aB, aC, aD, n, o, O int32
	var aE, aF, aG, aH, aI, aJ, P, p, Q, q, aK, aL, aM, R, S, aN int32
	var T, r, U, bC, aO, V, aP, aQ, aR, s, t, W, aS, aT, aU, aV int32
	var aW, aX, X, u, Y, v, aY, aZ, a0, Z, aa, a1, ab, w, ac, bD int32
	var a2, ad, a3, a4, a5, x, y, ae, a6, a7, a8, a9, ba, bb, bE, bc int32
	var z, bF, bG, bH, bI, bJ, g, bK, bL, bM, bN, bO, h, f, bd, be int32
	var af, bP, bQ, bR, bS, bT, bU, bV, A, bW, bX, bf, bY, bZ, ag, c int32
	var b0, B, b1, bg, b2, b3, C, b4, b5, D, b6, b7, bh, b8, ah, b9 int32
	var ca, cb, ai, aj, ak, cc, bi, cd, ce, cf, al, am, an, ao, ap, cg int32
	var ch, ci, cj, ck, cl, i, cm, cn, co, cp, E, cq, cr, cs, ct, cu int32
	var cv, cw, bj, cx, cy, cz int32
	_ = cd
	F = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	e = l2
	ar = F
o:
	br = m.G1
	if br == 2 {
		goto p
	}
	as = F
q:
	by = m.G1
	if by == 0 {
		goto r
	}
	au = F
	d = ar
s:
	bA = m.G1
	if bA == 0 {
		goto t
	}
u:
	bE = m.G1
	bc = 0
	if base.B2i32(bE == bc)|base.B2i32(as == bc) != 0 {
		goto v
	}
w:
	E = e
b:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(aq)))
	bq = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	e = bp
	ar = bq
	goto o
y:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = e
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = d
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 8
	m.StepsLeft = b
	return 0
p:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	as = bx
	goto q
r:
	bz = m.G0
	at = bz - 16
	m.G0 = at
	au = base.B2i32(14 < l1)
	d = at
	goto s
t:
	if au != 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	av = 101
	G = 16793770
	j = l0
	H = l1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if uint32(k-91) < 4294967270 {
		goto A
	}
	aw = k | 32
B:
	if base.I32_extend8_s(av) == aw {
		goto C
	}
	N = k
	aB = G
	aC = j
	aD = H
D:
	if base.B2i32(N != 95)&base.B2i32(N&255 != 45) != 0 {
		goto e
	}
	n = aB
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = n + 1
	O = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 4294967269 < uint32(O&-33-91) {
		n = o
		goto f
	}
	if 4294967285 < uint32(O-58) {
		n = o
		goto f
	}
	aE = O & 255
	if base.B2i32(aE != 95)&base.B2i32(aE != 45) != 0 {
		goto e
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aF == 0 {
		goto g
	}
	aG = 1
	aH = aD - aG
	if aH != 0 {
		av = aF
		G = o
		j = aC + aG
		H = aH
		goto z
	}
g:
	if l3 != 0 {
		goto E
	}
	aI = 0
F:
	E = e&-3 | aI
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	if l3 != 0 {
		goto G
	}
	bb = 16786040
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	goto u
e:
	if 7 < l1 {
		goto c
	}
	aJ = 99
	P = 16791764
	p = l0
	Q = l1
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if uint32(q-91) < 4294967270 {
		goto J
	}
	aK = q | 32
K:
	if base.I32_extend8_s(aJ) == aK {
		goto L
	}
	V = q
	aP = P
	aQ = p
	aR = Q
M:
	if base.B2i32(V != 95)&base.B2i32(V&255 != 45) != 0 {
		goto c
	}
	s = aP
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = s + 1
	W = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 4294967269 < uint32(W&-33-91) {
		s = t
		goto h
	}
	if 4294967285 < uint32(W-58) {
		s = t
		goto h
	}
	aS = W & 255
	if base.B2i32(aS != 95)&base.B2i32(aS != 45) != 0 {
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 0 {
		goto i
	}
	aU = 1
	aV = aR - aU
	if aV != 0 {
		aJ = aT
		P = t
		p = aQ + aU
		Q = aV
		goto I
	}
i:
	if l3 != 0 {
		goto N
	}
	aW = 0
O:
	E = e&-5 | aW
	goto b
A:
	aw = k
	goto B
C:
	ax = G
	ay = j
	I = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 1 {
		goto g
	}
	J = 1
	az = I - J
	K = ay + J
	l = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	L = ax + J
	bB = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if uint32(l-91) < 4294967270 {
		goto Q
	}
	aA = l | 32
R:
	if bB == aA {
		ax = L
		ay = K
		I = az
		goto P
	}
	N = l
	aB = L
	aC = K
	aD = az
	goto D
Q:
	aA = l
	goto R
E:
	aI = 2
	goto F
c:
	if 8 < l1 {
		goto a
	}
	aX = 111
	X = 16864728
	u = l0
	Y = l1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(u))))
	if uint32(v-91) < 4294967270 {
		goto T
	}
	aY = v | 32
U:
	if base.I32_extend8_s(aX) == aY {
		goto V
	}
	ad = v
	a3 = X
	a4 = u
	a5 = Y
W:
	if base.B2i32(ad != 95)&base.B2i32(ad&255 != 45) != 0 {
		goto a
	}
	x = a3
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = x + 1
	ae = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if 4294967269 < uint32(ae&-33-91) {
		x = y
		goto j
	}
	if 4294967285 < uint32(ae-58) {
		x = y
		goto j
	}
	a6 = ae & 255
	if base.B2i32(a6 != 95)&base.B2i32(a6 != 45) != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a7 == 0 {
		goto k
	}
	a8 = 1
	a9 = a5 - a8
	if a9 != 0 {
		aX = a7
		X = y
		u = a4 + a8
		Y = a9
		goto S
	}
k:
	if l3 != 0 {
		goto X
	}
	ba = 0
Y:
	E = e&-9 | ba
	goto b
J:
	aK = q
	goto K
L:
	aL = P
	aM = p
	R = Q
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if R == 1 {
		goto i
	}
	S = 1
	aN = R - S
	T = aM + S
	r = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	U = aL + S
	bC = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if uint32(r-91) < 4294967270 {
		goto aa
	}
	aO = r | 32
ab:
	if bC == aO {
		aL = U
		aM = T
		R = aN
		goto Z
	}
	V = r
	aP = U
	aQ = T
	aR = aN
	goto M
aa:
	aO = r
	goto ab
N:
	aW = 4
	goto O
T:
	aY = v
	goto U
V:
	aZ = X
	a0 = u
	Z = Y
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 1 {
		goto k
	}
	aa = 1
	a1 = Z - aa
	ab = a0 + aa
	w = int32(*(*int8)(unsafe.Add(a, uint32(ab))))
	ac = aZ + aa
	bD = int32(*(*int8)(unsafe.Add(a, uint32(ac))))
	if uint32(w-91) < 4294967270 {
		goto ad
	}
	a2 = w | 32
ae:
	if bD == a2 {
		aZ = ac
		a0 = ab
		Z = a1
		goto ac
	}
	ad = w
	a3 = ac
	a4 = ab
	a5 = a1
	goto W
ad:
	a2 = w
	goto ae
X:
	ba = 8
	goto Y
G:
	bb = 18080389
	goto H
v:
	z = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	h = 16977385
	f = d
	bd = z
	be = z
	af = z
ag:
	bP = m.G1
	if bP == 2 {
		goto ah
	}
	A = z
ai:
	bW = m.G1
	if bW == 0 {
		goto aj
	}
	ag = bd
	c = be
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	B = ag
am:
	b1 = m.G1
	bg = 0
	if base.B2i32(b1 == bg)|base.B2i32(A == bg) != 0 {
		goto an
	}
	C = B
ao:
	b4 = m.G1
	if b4 == 0 {
		goto ap
	}
	D = af
aq:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(A == 1) != 0 {
		goto ar
	}
	ah = f
as:
	b9 = m.G1
	if b9 == 0 {
		goto at
	}
	ai = h
	aj = ah
	ak = C
au:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(A == 2) != 0 {
		goto av
	}
l:
	cf = m.G1
	if cf == 0 {
		goto aw
	}
m:
	cp = m.G1
	if cp == 1 {
		goto y
	}
	goto w
af:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 20
	bJ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	h = bK
	f = bO
	bd = bL
	be = bM
	af = bN
	goto ag
d:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = ap
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ao
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	goto m
ah:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	A = bV
	goto ai
aj:
	bX = m.G0
	bf = bX - 16
	m.G0 = bf
	m.StepsLeft = b - 1
	bY = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ag = base.B2i32(bZ == 2)
	c = bf
	goto ak
al:
	if ag != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	B = c + 8
	goto am
an:
	m.StepsLeft = b - 1
	b2 = Fn8830(m, B)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		al = h
		am = f
		an = B
		ao = af
		ap = 0
		goto d
	}
	C = b2
	goto ao
ap:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = b5
	goto aq
ar:
	m.StepsLeft = b - 1
	b7 = Fn4000(m, 0, C, D, h, f)
	a = m.M
	b = m.StepsLeft
	bh = 1
	b8 = m.G1
	if b8 == bh {
		al = h
		am = f
		an = C
		ao = D
		ap = bh
		goto d
	}
	ah = b7
	goto as
at:
	ca = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ah
	cb = *(*int32)(unsafe.Add(a, _consts[2]))
	ai = ca
	aj = cb
	ak = c + 12
	goto au
av:
	bi = 1
	m.StepsLeft = b - 1
	cd = Fn8712(m, ai, aj, bi, ak)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == bi {
		al = ai
		am = aj
		an = ak
		ao = D
		ap = 2
		goto d
	}
	goto l
aw:
	m.G0 = c + 16
	goto m
x:
	m.G0 = d + 16
	m.StepsLeft = b
	return E
}
func Fn7323(m *base.Module, l0 int32, l1 int32) int32 {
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
	bV = Fn6067(m, ab)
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
	bY = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = bY
	goto r
s:
	m.StepsLeft = b - 1
	b0 = Fn6075(m, d, ac)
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
	Fn7304(m, d, 4108, c)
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
		H = 18725124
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
	aU = 18726620
aG:
	H = aU
	goto b
aE:
	H = 18725120
	goto b
aD:
	H = 18725116
	goto b
aF:
	aU = 18725052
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
	af = 18081180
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
	a1 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = a1
	cu = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv+328)))
	aG = cw
	aH = aF
	goto aN
aO:
	m.StepsLeft = b - 1
	cy = Fn4474(m, aG, aD, aE, af)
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
	cP = Fn7492(m, ag, 18081252, 0)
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
	if ah == 18081180 {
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
	Fn4019(m, s, 18081180)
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
	L = base.B2i32(cZ != 18081244)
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
	if aM == 18081180 {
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
	Fn4019(m, ak, 18081180)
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
	Q = base.B2i32(dq == 18081244)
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
	dt = Fn7373(m, g, 18081244)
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
	Fn4020(m, g, 16796388)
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
	dA = *(*int32)(unsafe.Add(a, _consts[60]))
	aN = dA
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn3993(m, aN, 16841481, 0)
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
	Fn7367(m, e, d)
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
	Fn7304(m, e, 4108, c)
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
	if as == 18081180 {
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
	Fn4019(m, U, 18081180)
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
	Fn7507(m, at)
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
	Fn4020(m, c, 16796388)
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
	Fn4020(m, c, 16796388)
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
func Fn7348(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[81]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn6075(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 18081180)
	if C == 18081180 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, U, 18081180)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18081180 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, z, 18081180)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) <= uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 18081180 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, G, 18081180)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if F&1 == 0 {
		goto as
	}
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn7304(m, d, 4109, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[56]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16796372, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn4020(m, B, 16796388)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
		i = I
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16796388)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn4020(m, av, 16796388)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aY, aZ, a0, a1, a2, o, a3, a4, a5, a6, a7, a8, a9, ba, c int32
	var d, aw, t, u, ax, v, p, bb, bc, bd, be, bf, bg, bh, e, bi int32
	var bj, ay, bk, T, w, bl, az, bm, bn, ac, bo, x, bp, bq, aA, aB int32
	var ad, y, U, br, C, aC, ae, af, ag, bs, aD, bt, bu, aE, D, bv int32
	var f, bw, aF, V, bx, aG, aH, ah, W, q, z, A, by, X, ai, aj int32
	var bz, bA, bB, aI, bC, aJ, bD, aK, bE, E, Y, bF, bG, aL, aM, ak int32
	var F, G, bH, Z, al, am, bI, bJ, bK, aN, bL, bM, an, aa, ao, bN int32
	var bO, bP, bQ, aO, aP, aQ, ap, aR, bR, aS, aq, ar, as, at, au, bS int32
	var bT, ab, bU, bV, bW, B, H, I, J, K, L, bX, bY, bZ, N, O int32
	var P, Q, R, S, b0, b1, b2, av, aT, aU, aV, aW, aX, b3, b4, b5 int32
	var g, h, i, j, k, l, n, b6, b7, b8, b9, ca, cb, r, cc, cd int32
	var ce int32
	s = 0
	aY = m.G1
	if aY == 2 {
		goto d
	}
	c = l0
	d = l1
	aw = s
	t = s
	u = s
	ax = s
	v = s
	p = s
e:
	bb = m.G1
	if bb == 2 {
		goto f
	}
	e = s
g:
	bi = m.G1
	if bi == 0 {
		goto h
	}
	T = aw
	w = ax
i:
	bl = m.G1
	az = 0
	if base.B2i32(bl == az)|base.B2i32(e == az) != 0 {
		goto j
	}
	ac = T
k:
	bo = m.G1
	if bo != 0 {
		goto l
	}
	x = base.B2i32(ac == 0)
m:
	bp = m.G1
	if bp == 0 {
		goto n
	}
	ad = x
	y = t
	U = u
o:
	br = m.G1
	if br == 0 {
		goto p
	}
	af = ad
	ag = v
q:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	bu = m.G1
	if bu == 0 {
		goto t
	}
	aE = af
	D = ag
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	ah = aE
	W = y
	q = U
	z = D
	A = p
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	aj = ah
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	aI = aj
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	E = aI
	Y = W
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	ak = c
	F = E
	G = Y
G:
	bH = m.G1
	if bH == 0 {
		goto H
	}
	am = ak
I:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = am
M:
	bL = m.G1
	if bL == 0 {
		goto N
	}
	aa = aN
	ao = q
O:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bP = m.G1
	if bP == 0 {
		goto R
	}
	aO = G
S:
	aP = aa
	aQ = F
	ap = aO
	aR = ao
T:
	bR = m.G1
	if bR == 0 {
		goto U
	}
	aS = aP
	aq = aQ
	ar = ap
	as = aR
	at = z
	au = A
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	ab = aS
X:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	B = ab
	H = aq
	I = ar
	J = as
	K = at
	L = au
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	N = B
	O = H
	P = I
	Q = J
	R = K
	S = L
c:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	b2 = m.G1
	if b2 == 0 {
		goto ag
	}
	av = N
	aT = O
	aU = P
	aV = Q
	aW = R
	aX = S
ah:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 32
	a2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = a3
	d = ba
	aw = a4
	t = a5
	u = a6
	ax = a7
	v = a8
	p = a9
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = n
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = l
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 32
	m.StepsLeft = b
	return 0
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	e = bh
	goto g
h:
	bj = m.G0
	ay = bj - 16
	m.G0 = ay
	bk = *(*int32)(unsafe.Add(a, _consts[81]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn6075(m, d, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		g = c
		h = T
		i = t
		j = u
		k = v
		l = p
		n = 0
		goto a
	}
	ac = bm
	goto k
l:
	x = ac
	goto m
n:
	if x != 0 {
		aS = c
		aq = x
		ar = t
		as = u
		at = v
		au = p
		goto V
	}
	if c == 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	if c&3 != 0 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		B = c
		H = x
		I = t
		J = u
		K = v
		L = p
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aB = aA & -2
	ad = aB
	y = aA
	U = aB
	goto o
p:
	C = ad
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = base.B2i32(C == 18081180)
	if C == 18081180 {
		aE = C
		D = aC
		goto u
	}
	ae = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if ae != 0 {
		C = ae
		goto al
	}
	af = ae
	ag = aC
	goto q
r:
	m.StepsLeft = b - 1
	Fn4019(m, U, 18081180)
	a = m.M
	b = m.StepsLeft
	aD = 1
	bt = m.G1
	if bt == aD {
		g = c
		h = af
		i = y
		j = U
		k = ag
		l = p
		n = aD
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	f = c + 20
	if y&1 != 0 {
		goto am
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = bw
an:
	V = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if d == 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	if d&3 != 0 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if bx&31 != 12 {
		N = c
		O = f
		P = y
		Q = f
		R = D
		S = V
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aH = aG & -2
	ah = aH
	W = aG
	q = f
	z = aH
	A = V
	goto w
am:
	aF = f
	goto an
x:
	X = ah
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18081180 {
		aI = X
		goto C
	}
	ai = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ai != 0 {
		X = ai
		goto ao
	}
	aj = ai
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, z, 18081180)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		g = c
		h = aj
		i = W
		j = q
		k = z
		l = A
		n = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aJ = d + 20
	if W&1 == 0 {
		goto ap
	}
	aK = aJ
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	E = base.B2i32(uint32(A) < uint32(bE))
	Y = 0
	goto E
ap:
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = bD
	goto aq
F:
	if E != 0 {
		aP = c
		aQ = E
		ap = Y
		aR = q
		goto T
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG&31 != 12 {
		av = c
		aT = E
		aU = Y
		aV = q
		aW = z
		aX = A
		goto ah
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aM = aL & -2
	ak = aM
	F = aL
	G = aM
	goto G
H:
	Z = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == 18081180 {
		aN = Z
		goto M
	}
	al = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if al != 0 {
		Z = al
		goto ar
	}
	am = al
	goto I
J:
	m.StepsLeft = b - 1
	Fn4019(m, G, 18081180)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		g = am
		h = F
		i = G
		j = q
		k = z
		l = A
		n = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	if F&1 == 0 {
		goto as
	}
	an = q
at:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = an
	aa = w + 8
	ao = an
	goto O
as:
	bM = *(*int32)(unsafe.Add(a, uint32(q)))
	an = bM
	goto at
P:
	m.StepsLeft = b - 1
	Fn7304(m, d, 4109, aa)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		g = aa
		h = F
		i = G
		j = ao
		k = z
		l = A
		n = 4
		goto a
	}
	goto Q
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aO = bQ
	goto S
U:
	m.G0 = w + 16
	m.StepsLeft = b
	return ap
W:
	bT = *(*int32)(unsafe.Add(a, _consts[56]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16796372, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		g = ab
		h = aq
		i = ar
		j = as
		k = at
		l = au
		n = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn4020(m, B, 16796388)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = B
		h = H
		i = I
		j = J
		k = K
		l = L
		n = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16796388)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = N
		h = O
		i = P
		j = Q
		k = R
		l = S
		n = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn4020(m, av, 16796388)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		g = av
		h = aT
		i = aU
		j = aV
		k = aW
		l = aX
		n = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bH, bI, bJ, bK, bL, d, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, f, L, y, U, N, V, A, B, aT, aU, W, au int32
	var O, bZ, b0, b1, b2, b3, b4, b5, j, b6, aV, aW, av, c, b7, aX int32
	var X, b8, b9, ca, cb, cc, aw, cd, ce, cf, g, aY, aZ, cg, ch, ci int32
	var cj, ck, cl, cm, a0, cn, a1, Y, ax, a2, co, a3, a4, ay, Z, cp int32
	var a5, az, cq, a6, cr, cs, aA, ct, cu, cv, cw, a7, a8, C, aB, cx int32
	var a9, cy, aC, ba, cz, cA, cB, cC, cD, cE, cF, cG, cH, aD, cI, cJ int32
	var cK, P, cL, aa, cM, cN, ab, cO, cP, bb, cQ, D, cR, aE, cS, cT int32
	var ac, ad, cU, cV, cW, h, cX, bc, bd, i, x, aF, be, bf, bg, k int32
	var cY, cZ, c0, ae, af, ag, E, F, c1, c2, c3, ah, c4, ai, c5, c6 int32
	var c7, l, G, c8, c9, da, db, dc, bh, aj, dd, de, H, ak, bi, aG int32
	var aH, al, am, Q, df, dg, dh, aI, di, an, ao, ap, aq, ar, dj, dk int32
	var dl, I, dm, dn, do, dp, dq, J, dr, ds, dt, du, dv, dw, n, bj int32
	var aJ, bk, bl, bm, dx, dy, dz, dA, dB, dC, dD, bn, dE, dF, dG, dH int32
	var bo, bp, dI, aK, bq, aL, dJ, br, bs, as, R, aM, bt, dK, dL, dM int32
	var aN, dN, bu, dO, dP, dQ, dR, aO, bv, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, K, d2, d3, d4, d5, d6, d7, d8, d9, bw, at, ea, eb int32
	var ec, ed, ee, ef, eg, eh, bx, ei, ej, S, T, ek, el, em, en, eo int32
	var ep, eq, aP, er, by, es, bz, bA, et, eu, bB, ev, aQ, ew, ex, aR int32
	var ey, ez, bC, eA, eB, bD, bE, bF, eC, eD, eE, eF, eG, eH, bG, eI int32
	var eJ, eK, eL, aS, eM, o, p, q, r, s, t, u, v, w, eN, eO int32
	var eP, eQ, eR, eS, e, eT, eU, eV int32
	_ = ez
	z = 0
	bH = m.G1
	if bH == 2 {
		goto j
	}
	f = l0
	L = l1
	y = l2
	U = l3
	N = l4
	V = l5
	A = l6
	B = l7
	aT = z
	aU = z
	W = z
	au = z
	O = z
k:
	bZ = m.G1
	if bZ == 2 {
		goto l
	}
	j = z
m:
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	av = aT
	c = aU
o:
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(j == aX) != 0 {
		goto p
	}
	aa = au
q:
	cM = m.G1
	if cM == 0 {
		goto r
	}
	ab = av
s:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	D = ab
u:
	cR = m.G1
	if cR == 0 {
		goto v
	}
	ac = N
	ad = W
w:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	h = A
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	bd = ac
	i = B
	x = O
A:
	aF = L
	be = bd
	bf = D
	bg = ad
	k = aa
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = m.G1
	if cY == 0 {
		goto C
	}
	af = aF
	ag = be
	E = bf
	F = bg
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
	ah = af
F:
	c4 = m.G1
	if c4 != 0 {
		goto G
	}
	ai = base.B2i32(ah != 2)
H:
	c5 = m.G1
	if c5 == 0 {
		goto I
	}
	l = ah
	G = ai
J:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(j == 4) != 0 {
		goto K
	}
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	aH = G
	al = E
	am = F
	Q = k
N:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
	aI = aH
P:
	di = m.G1
	if di == 0 {
		aF = l
		be = aI
		bf = al
		bg = am
		k = Q
		goto B
	}
	an = l
	ao = aI
	ap = al
	aq = am
	ar = Q
Q:
	dj = m.G1
	if dj == 0 {
		goto R
	}
S:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(j == 6) != 0 {
		goto T
	}
U:
	d6 = m.G1
	if d6 == 0 {
		goto V
	}
	at = an
W:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(j == 7) != 0 {
		goto X
	}
Y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(j == 8) != 0 {
		goto Z
	}
aa:
	aS = f
f:
	eM = m.G1
	if eM == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 52
	bL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+44))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = bM
	L = bY
	y = bN
	U = bO
	N = bP
	V = bQ
	A = bR
	B = bS
	aT = bT
	aU = bU
	W = bV
	au = bW
	O = bX
	goto k
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = w
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = v
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 52
	m.StepsLeft = b
	return 0
l:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	j = b5
	goto m
n:
	aV = m.G0
	aW = aV - 16
	m.G0 = aW
	av = aV
	c = aW
	goto o
p:
	X = 0
	b8 = m.G1
	if b8 == 2 {
		goto ac
	}
	g = f
	aY = X
	aZ = X
ad:
	cg = m.G1
	if cg == 2 {
		goto ae
	}
	a0 = X
af:
	cn = m.G1
	if cn == 0 {
		goto ag
	}
	Y = aY
	ax = aZ
	a2 = X
ah:
	co = m.G1
	if co == 0 {
		goto ai
	}
	ay = Y
	Z = ax
aj:
	cp = m.G1
	if Z != 0 {
		goto ak
	}
	a5 = 1
al:
	az = 0
	cq = m.G1
	if base.B2i32(cq == az)|base.B2i32(a0 == az) != 0 {
		goto am
	}
	a6 = az
an:
	if a6 != 0 {
		goto ao
	}
	aA = ay
ap:
	ct = m.G1
	if ct == 0 {
		goto aq
	}
	a7 = aA
	a8 = Z
ar:
	C = a7
	aB = a8
as:
	cx = m.G1
	if cx == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cL = m.G1
	if cL == 1 {
		o = L
		p = N
		q = A
		r = B
		s = av
		t = W
		u = au
		v = O
		w = 0
		goto a
	}
	aa = P
	goto q
ac:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aw)))
	ce = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	g = cd
	aY = ce
	aZ = cf
	goto ad
au:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = g
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = Z
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 12
	P = 0
	goto b
ae:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a0 = cm
	goto af
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = a1
	ax = -17
	a2 = base.B2i32(uint32(a1&532676608) < 12582912)
	goto ah
ai:
	if a2 != 0 {
		C = Y
		aB = ax
		goto as
	}
	a3 = 127
	a4 = int32(uint32(Y)>>22) & a3
	ay = a4
	Z = base.B2i32(a4 != a3)
	goto aj
ak:
	a5 = cp
	goto al
am:
	a6 = a5
	goto an
ao:
	m.StepsLeft = b - 1
	cr = Fn3568(m, g)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto au
	}
	aA = cr
	goto ap
aq:
	m.StepsLeft = b - 1
	cu = Fn3575(m, aA)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(cu+12)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	a7 = cw
	a8 = -16 - cv
	goto ar
at:
	if C&8192 == 0 {
		goto av
	}
	if C&1073745920 != 0 {
		goto aw
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g+20)))
	P = cB
	goto b
av:
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if C&31 != 26 {
		goto c
	}
	if C&118810 == 53274 {
		goto c
	}
	if C&131072 != 0 {
		goto ax
	}
	a9 = 1610612736
ay:
	aC = a9
az:
	ba = 66584576
	if aC&ba != ba {
		goto aA
	}
	m.StepsLeft = b - 1
	cz = Fn4458(m, g)
	a = m.M
	b = m.StepsLeft
	P = cz + aB
	goto b
c:
	cy = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aC = cy
	goto az
ax:
	a9 = 1879048193
	goto ay
aA:
	P = aB + (int32(uint32(aC)>>17)&508 + 12)
	goto b
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(g+12)))
	P = cA
	goto b
r:
	cN = *(*int32)(unsafe.Add(a, _consts[82]))
	ab = cN
	goto s
t:
	m.StepsLeft = b - 1
	cP = Fn6068(m, ab)
	a = m.M
	b = m.StepsLeft
	bb = 1
	cQ = m.G1
	if cQ == bb {
		o = L
		p = N
		q = A
		r = B
		s = ab
		t = W
		u = aa
		v = O
		w = bb
		goto a
	}
	D = cP
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	aE = 4
	*(*int32)(unsafe.Add(a, uint32(D+aE))) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(V+aE)))
	cT = *(*int32)(unsafe.Add(a, uint32(N+aE)))
	ac = cT
	ad = cS
	goto w
x:
	m.StepsLeft = b - 1
	cV = Fn8360(m, ac, ad, A, B)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		o = L
		p = ac
		q = A
		r = B
		s = D
		t = ad
		u = aa
		v = O
		w = 2
		goto a
	}
	h = cV
	goto y
z:
	if h != 0 {
		bc = D + 20
		*(*int32)(unsafe.Add(a, uint32(bc))) = h
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
		bd = bc
		i = f + 16
		x = y + U
		goto A
	}
	aS = 2
	goto f
C:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cZ&32 != 0 {
		goto aB
	}
	ae = i
aC:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF + ae
	af = c + 8
	ag = c + 4
	E = ae
	F = ae + k
	goto D
aB:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = c0
	goto aC
E:
	m.StepsLeft = b - 1
	c2 = Fn8342(m, h, af, x, ag, F, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		o = af
		p = ag
		q = h
		r = i
		s = E
		t = F
		u = k
		v = x
		w = 3
		goto a
	}
	ah = c2
	goto F
G:
	ai = ag
	goto H
I:
	if ai != 0 {
		an = ah
		ao = ai
		ap = E
		aq = F
		ar = k
		goto Q
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = c7 - E
	G = c6
	goto J
K:
	m.StepsLeft = b - 1
	Fn7561(m, f, l)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		o = l
		p = G
		q = h
		r = i
		s = E
		t = F
		u = k
		v = x
		w = 4
		goto a
	}
	goto L
M:
	db = base.B2i32(y == G)
	if y == G {
		H = k
		ak = db
		goto d
	}
	dc = base.B2i32(l == 0)
	if l == 0 {
		H = k
		ak = dc
		goto d
	}
	bh = G - y
	aj = U - bh
	dd = base.I32_div_u_s(int32(2147483647), l)
	if uint32(dd) <= uint32(aj) {
		H = k
		ak = aj
		goto d
	}
	de = base.I32_div_u_s(l*aj, bh)
	H = de
	ak = aj
d:
	bi = 2
	if uint32(H) <= uint32(bi) {
		goto aD
	}
	aG = H
aE:
	aH = aG
	al = H
	am = ak
	Q = k + aG
	goto N
aD:
	aG = bi
	goto aE
O:
	m.StepsLeft = b - 1
	dg = Fn7528(m, f, Q)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		o = l
		p = aH
		q = h
		r = i
		s = al
		t = am
		u = Q
		v = x
		w = 5
		goto a
	}
	aI = dg
	goto P
R:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(dk+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	goto S
T:
	I = 0
	dm = m.G1
	if dm == 2 {
		goto aF
	}
	n = h
	bj = I
	aJ = I
	bk = I
	bl = I
	bm = I
aG:
	dx = m.G1
	if dx == 2 {
		goto aH
	}
	bn = I
aI:
	dE = m.G1
	if dE == 0 {
		goto aJ
	}
	aK = bj
	bq = aJ
	aL = bm
aK:
	dJ = m.G1
	if dJ == 0 {
		goto aL
	}
	br = aK
	bs = bq
	as = bl
aM:
	R = br
	aM = bs
	bt = bk
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if dK == 0 {
		goto aO
	}
	aN = bt
aP:
	dN = m.G1
	bu = 0
	if base.B2i32(dN == bu)|base.B2i32(bn == bu) != 0 {
		goto aQ
	}
aR:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
g:
	dT = m.G1
	if dT == 0 {
		goto aT
	}
h:
	d5 = m.G1
	if d5 == 1 {
		o = an
		p = ao
		q = h
		r = i
		s = ap
		t = aq
		u = ar
		v = x
		w = 6
		goto a
	}
	goto U
aF:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(J)))
	ds = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	du = *(*int32)(unsafe.Add(a, uint32(J)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(J)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	n = dr
	bj = dw
	aJ = ds
	bk = dt
	bl = du
	bm = dv
	goto aG
aU:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(K))) = n
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = aL
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	goto h
aH:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	bn = dD
	goto aI
aJ:
	dF = *(*int32)(unsafe.Add(a, uint32(n+52)))
	if dF != 0 {
		goto aV
	}
	bo = aJ
aW:
	bp = n + 60
	dI = *(*int32)(unsafe.Add(a, uint32(bp)))
	aK = base.B2i32(dI <= 0)
	bq = bo
	aL = bp
	goto aK
aV:
	dG = *(*int32)(unsafe.Add(a, uint32(n+16)))
	dH = *(*int32)(unsafe.Add(a, uint32(n+24)))
	m.StepsLeft = b - 1
	Fn4615(m, dG)
	a = m.M
	b = m.StepsLeft
	bo = dH
	goto aW
aL:
	if aK != 0 {
		goto g
	}
	br = 16
	bs = 0
	as = n + 48
	goto aM
aO:
	dL = *(*int32)(unsafe.Add(a, uint32(as)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+R-16)))
	aN = dM
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn8341(m, aN)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		goto aU
	}
	goto aR
aS:
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ+R-12)))
	m.StepsLeft = b - 1
	Fn4615(m, dR)
	a = m.M
	b = m.StepsLeft
	aO = aM + 1
	bv = *(*int32)(unsafe.Add(a, uint32(aL)))
	dS = base.B2i32(aO < bv)
	if aO < bv {
		R = R + 24
		aM = aO
		bt = dS
		goto aN
	}
	goto g
aT:
	dU = *(*int32)(unsafe.Add(a, uint32(n+32)))
	m.StepsLeft = b - 1
	Fn4615(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(n+48)))
	m.StepsLeft = b - 1
	Fn4615(m, dV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, n)
	a = m.M
	b = m.StepsLeft
	goto h
V:
	if an != 4 {
		goto aX
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if d8&32 != 0 {
		goto aY
	}
	bw = i
aZ:
	at = d7 - bw
	goto W
aX:
	aS = 2
	goto f
aY:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)))
	bw = d9
	goto aZ
X:
	m.StepsLeft = b - 1
	Fn7561(m, f, at)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		o = at
		p = ao
		q = h
		r = i
		s = ap
		t = aq
		u = ar
		v = x
		w = 7
		goto a
	}
	goto Y
Z:
	ed = m.G1
	if ed == 2 {
		goto a0
	}
	S = f
	T = V
a1:
	ek = m.G1
	if ek == 2 {
		goto a2
	}
	aP = 0
a3:
	er = m.G1
	if T != 0 {
		goto a4
	}
	by = 1
a5:
	if by != 0 {
		goto a6
	}
	aQ = S
a7:
	ew = m.G1
	if ew == 0 {
		goto a8
	}
	aR = T
a9:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aP == 1) != 0 {
		goto ba
	}
bb:
	eB = m.G1
	if eB == 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eL = m.G1
	if eL == 1 {
		o = at
		p = ao
		q = h
		r = i
		s = ap
		t = aq
		u = ar
		v = x
		w = 8
		goto a
	}
	goto aa
a0:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bx)))
	ej = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	S = ei
	T = ej
	goto a1
i:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bF
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bD
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bE
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 8
	goto e
a2:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aP = eq
	goto a3
a4:
	by = er
	goto a5
a6:
	es = m.G1
	bz = 0
	if base.B2i32(es == bz)|base.B2i32(aP == bz) != 0 {
		goto bc
	}
	bB = S
bd:
	ev = m.G1
	if ev == 0 {
		goto e
	}
	aQ = bB
	goto a7
bc:
	bA = 0
	m.StepsLeft = b - 1
	et = Fn3597(m, S, bA)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		bD = S
		bE = T
		bF = bA
		goto i
	}
	bB = et
	goto bd
a8:
	ex = *(*int32)(unsafe.Add(a, uint32(T+68)))
	aR = ex & 16777215
	goto a9
ba:
	m.StepsLeft = b - 1
	ez = Fn3597(m, aQ, aR)
	a = m.M
	b = m.StepsLeft
	bC = 1
	eA = m.G1
	if eA == bC {
		bD = aQ
		bE = aR
		bF = bC
		goto i
	}
	goto bb
ab:
	m.G0 = c + 16
	m.StepsLeft = b
	return aS
}
func Fn7633(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bD, bE, bF, bG, bH, g, bI, bJ, bK, bL, bM, bN, bO, bP, e int32
	var c, aJ, al, B, aK, C, o, bQ, bR, bS, bT, bU, bV, bW, h, bX int32
	var aL, am, an, f, bY, aM, D, bZ, b0, b1, b2, b3, E, b4, b5, b6 int32
	var b7, b8, d, aN, aO, ao, ap, b9, ca, cb, cc, cd, ce, cf, I, cg int32
	var aP, J, K, ch, aQ, ci, aR, cj, ck, i, cl, L, aq, N, O, cm int32
	var aS, aT, P, Q, cn, aU, co, cp, aV, cq, aW, ar, cr, cs, aX, ct int32
	var aY, aZ, as, at, cu, cv, cw, cx, a0, p, cy, a1, au, av, aw, ax int32
	var ay, cz, cA, cB, cC, cD, cE, F, cF, cG, cH, cI, cJ, a2, R, S int32
	var cK, a3, a4, T, U, cL, a5, cM, cN, a6, cO, a7, V, cP, a8, a9 int32
	var ba, cQ, cR, az, cS, cT, cU, bb, W, X, Y, cV, cW, cX, aA, cY int32
	var cZ, bc, bd, j, y, be, c0, bf, Z, aa, c1, q, c2, bg, bh, bi int32
	var bj, c3, bk, c4, ab, ac, aB, aC, c5, bl, c6, c7, bm, c8, G, aD int32
	var H, aE, c9, aF, bn, bo, bp, da, bq, db, ad, ae, aG, aH, dc, br int32
	var dd, de, bs, df, bt, bu, bv, bw, k, z, A, af, ag, dg, bx, dh int32
	var by, bz, bA, di, ah, ai, aj, ak, dj, bB, dk, dl, dm, bC, aI, dn int32
	var do, dp, dq, dr, r, s, t, u, v, w, x, ds, dt, du, dv, dw int32
	var dx, l, dy, dz, dA int32
	_ = do
	n = 0
	bD = m.G1
	if bD == 2 {
		goto h
	}
	e = l0
	c = l1
	aJ = n
	al = n
	B = n
	aK = n
	C = n
	o = n
i:
	bQ = m.G1
	if bQ == 2 {
		goto j
	}
	h = n
k:
	bX = m.G1
	if bX == 0 {
		goto l
	}
	an = aJ
	f = aK
m:
	bY = m.G1
	aM = 0
	if base.B2i32(bY == aM)|base.B2i32(h == aM) != 0 {
		goto n
	}
o:
	cJ = m.G1
	if cJ == 0 {
		goto p
	}
	R = an
	S = al
q:
	cK = m.G1
	if cK == 0 {
		goto r
	}
	T = R
	U = S
s:
	cL = m.G1
	if U != 0 {
		goto t
	}
	a5 = 1
u:
	if a5 != 0 {
		goto v
	}
	V = T
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	W = V
	X = U
	Y = B
y:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	aA = W
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
	bd = X
C:
	j = aA
	y = bd
	be = Y
D:
	c0 = m.G1
	if c0 == 0 {
		goto E
	}
	Z = be
	aa = C
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	q = aa
H:
	c2 = m.G1
	if c2 == 0 {
		goto I
	}
	ab = c
	ac = j
	aB = y
	aC = Z
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	bm = ab
L:
	c8 = m.G1
	if c8 == 0 {
		goto M
	}
	G = bm
	aD = ac
	H = aB
	aE = aC
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	ad = G
	ae = aD
	aG = H
	aH = aE
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	bs = ad
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	k = bs
	z = ae
	A = aG
	af = aH
	ag = q
c:
	dg = m.G1
	if dg == 0 {
		goto T
	}
	ah = A
	ai = af
	aj = ag
	ak = o
U:
	dj = m.G1
	bB = 0
	if ak&base.B2i32(dj == bB) == bB {
		goto V
	}
	aI = ah
W:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 6) != 0 {
		goto X
	}
Y:
	dq = m.G1
	if dq == 0 {
		goto Z
	}
d:
	dr = m.G1
	if dr == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 32
	bH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = bI
	c = bP
	aJ = bJ
	al = bK
	B = bL
	aK = bM
	C = bN
	o = bO
	goto i
a:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = x
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = e
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = w
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 32
	m.StepsLeft = b
	return 0
j:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	h = bW
	goto k
l:
	aL = m.G0
	am = aL - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c
	an = aL
	f = am
	goto m
n:
	D = 0
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	d = e
	aN = D
	aO = D
	ao = D
	ap = D
ac:
	b9 = m.G1
	if b9 == 2 {
		goto ad
	}
	I = D
ae:
	cg = m.G1
	if cg == 0 {
		goto af
	}
	J = aN
	K = aO
ag:
	ch = m.G1
	if K != 0 {
		goto ah
	}
	aQ = 1
ai:
	if aQ == 0 {
		p = J
		goto b
	}
	ci = m.G1
	aR = 0
	if base.B2i32(ci == aR)|base.B2i32(I == aR) != 0 {
		goto aj
	}
ak:
	ck = m.G1
	if ck == 0 {
		goto al
	}
	L = J
	aq = K
	N = ao
	O = ap
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	P = L
	Q = aq
ao:
	cn = m.G1
	if Q != 0 {
		goto ap
	}
	aU = 1
aq:
	if aU != 0 {
		goto ar
	}
	ar = P
as:
	cr = m.G1
	if cr == 0 {
		goto at
	}
	aY = ar
	aZ = Q
au:
	as = aY
	at = aZ
av:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(I == 2) != 0 {
		goto aw
	}
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
	a0 = as
az:
	p = a0
b:
	cy = m.G1
	a1 = 3145728
	if base.B2i32(cy == 0)&base.B2i32(p&a1 == a1) != 0 {
		goto aA
	}
f:
	cI = m.G1
	if cI == 1 {
		r = c
		s = an
		t = al
		u = B
		v = C
		w = o
		x = 0
		goto a
	}
	goto o
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(E)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d = b4
	aN = b8
	aO = b5
	ao = b7
	ap = b6
	goto ac
e:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ay
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(F))) = d
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = aw
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 20
	goto f
ad:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	I = cf
	goto ae
af:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	J = aP
	K = base.B2i32(aP&1074288640 == 0)
	goto ag
ah:
	aQ = ch
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn7531(m, d)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		au = J
		av = K
		aw = ao
		ax = ap
		ay = 0
		goto e
	}
	goto ak
al:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i&8192 == 0 {
		p = i
		goto b
	}
	if d == 0 {
		p = i
		goto b
	}
	if d&3 != 0 {
		p = i
		goto b
	}
	if i&1073745920 == 0 {
		p = i
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d+12)))
	L = i
	aq = 1
	N = base.B2i32(uint32(i&532676608) < 12582912)
	O = cl
	goto am
an:
	if N != 0 {
		as = L
		at = aq
		goto av
	}
	aS = 127
	aT = int32(uint32(L)>>22) & aS
	P = aT
	Q = base.B2i32(aT != aS)
	goto ao
ap:
	aU = cn
	goto aq
ar:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(I == 1) != 0 {
		goto aB
	}
	aW = P
aC:
	ar = aW
	goto as
aB:
	m.StepsLeft = b - 1
	cp = Fn3568(m, d)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cq = m.G1
	if cq == aV {
		au = P
		av = Q
		aw = N
		ax = O
		ay = aV
		goto e
	}
	aW = cp
	goto aC
at:
	m.StepsLeft = b - 1
	cs = Fn3575(m, ar)
	a = m.M
	b = m.StepsLeft
	aX = cs + 12
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = ct
	goto au
aw:
	m.StepsLeft = b - 1
	Fn7521(m, d, O, 0, at)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		au = as
		av = at
		aw = N
		ax = O
		ay = 2
		goto e
	}
	goto ax
ay:
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = cx
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(d))) = p & -3145729
	goto f
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	R = a2 & 3145728
	S = a2
	goto q
r:
	if R != 0 {
		j = R
		y = S
		be = B
		goto D
	}
	a3 = 127
	a4 = int32(uint32(S)>>22) & a3
	T = a4
	U = base.B2i32(a4 != a3)
	goto s
t:
	a5 = cL
	goto u
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 1) != 0 {
		goto aD
	}
	a7 = T
aE:
	V = a7
	goto w
aD:
	m.StepsLeft = b - 1
	cN = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cO = m.G1
	if cO == a6 {
		r = c
		s = T
		t = U
		u = B
		v = C
		w = o
		x = a6
		goto a
	}
	a7 = cN
	goto aE
x:
	a8 = c + 16
	a9 = 0
	if V < a9 {
		az = a9
		goto g
	}
	ba = V & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[36]))
	if cQ <= ba {
		az = 0
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[37])))
	az = cR
g:
	cS = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cT&32 != 0 {
		goto aF
	}
	bb = a8
aG:
	W = az
	X = bb
	Y = cS
	goto y
aF:
	cU = *(*int32)(unsafe.Add(a, uint32(a8)))
	bb = cU
	goto aG
z:
	m.StepsLeft = b - 1
	cW = Fn7540(m, X, Y, W)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		r = c
		s = W
		t = X
		u = Y
		v = C
		w = o
		x = 2
		goto a
	}
	aA = cW
	goto A
B:
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = aA | cZ&-3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	bd = bc
	goto C
E:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = bf
	aa = base.B2i32(12582911 < uint32(bf&532676608))
	goto F
G:
	if aa != 0 {
		k = c
		z = j
		A = y
		af = Z
		ag = aa
		goto c
	}
	q = base.B2i32(j == 2097152)
	goto H
I:
	if q != 0 {
		G = c
		aD = j
		H = y
		aE = Z
		goto N
	}
	bg = base.B2i32(j != 1048576)
	if j != 1048576 {
		k = c
		z = j
		A = y
		af = bg
		ag = q
		goto c
	}
	bh = c + 16
	bi = 0
	bj = base.B2i32(y&8192 == bi)
	if bj == bi {
		goto aH
	}
	bk = bh
aI:
	c4 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = c4
	ac = bk
	aB = bj
	aC = bg
	goto J
aH:
	c3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bk = c3
	goto aI
K:
	bl = 1
	m.StepsLeft = b - 1
	c6 = Fn7563(m, e, ac, ab, bl)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bl {
		r = ab
		s = ac
		t = aB
		u = aC
		v = q
		w = o
		x = 3
		goto a
	}
	bm = c6
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
O:
	aF = (H ^ aE) & 532676608
	if aF != 0 {
		k = G
		z = aD
		A = H
		af = aF
		ag = q
		goto c
	}
	bn = G + 16
	bo = 0
	bp = base.B2i32(H&8192 == bo)
	if bp == bo {
		goto aJ
	}
	bq = bn
aK:
	db = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ad = db
	ae = bq
	aG = bp
	aH = aF
	goto P
aJ:
	da = *(*int32)(unsafe.Add(a, uint32(bn)))
	bq = da
	goto aK
Q:
	br = 1
	m.StepsLeft = b - 1
	dd = Fn7563(m, e, ae, ad, br)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == br {
		r = ad
		s = ae
		t = aG
		u = aH
		v = q
		w = o
		x = 4
		goto a
	}
	bs = dd
	goto R
S:
	bt = 2097152
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	bv = bu & 3145728
	if bv != bt {
		goto aL
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
aL:
	if bv == 1048576 {
		goto aN
	}
	bw = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(e))) = bu&-3145729 | bw
	goto aM
aN:
	bw = bt
	goto aO
T:
	bx = k + 16
	if A&8192 != 0 {
		goto aP
	}
	by = bx
aQ:
	bz = 127
	bA = int32(uint32(A)>>22) & bz
	di = *(*int32)(unsafe.Add(a, uint32(k+12)))
	ah = bA
	ai = by
	aj = di
	ak = base.B2i32(bA != bz)
	goto U
aP:
	dh = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = dh
	goto aQ
V:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 5) != 0 {
		goto aR
	}
	bC = ah
aS:
	aI = bC
	goto W
aR:
	m.StepsLeft = b - 1
	dl = Fn3568(m, k)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		r = k
		s = z
		t = ah
		u = ai
		v = aj
		w = ak
		x = 5
		goto a
	}
	bC = dl
	goto aS
X:
	m.StepsLeft = b - 1
	do = Fn7631(m, e, ai, aj, aI, z)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		r = k
		s = z
		t = aI
		u = ai
		v = aj
		w = ak
		x = 6
		goto a
	}
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	goto d
aa:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
}
func Fn7906(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bV, bW, bX, bY, bZ, h, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var E, ak, aI, O, o, aJ, P, F, p, b9, ca, cb, cc, cd, ce, cf int32
	var l, cg, ch, aK, ci, aL, al, aM, cj, ck, Q, i, cl, cm, am, aN int32
	var cn, aO, co, cp, R, aP, aQ, aR, cq, aS, aT, S, an, cr, aU, T int32
	var cs, ct, cu, cv, cw, z, cx, cy, cz, cA, cB, cC, U, ao, ap, aq int32
	var ar, aV, cD, cE, cF, cG, cH, cI, cJ, aW, cK, cL, as, cM, aX, cN int32
	var cO, aY, cP, cQ, cR, cS, cT, cU, cV, A, cW, cX, cY, aZ, cZ, at int32
	var c0, c, au, a0, c1, a1, G, V, c2, a2, av, c3, a3, a4, W, c4 int32
	var a5, c5, c6, c7, c8, c9, da, db, e, dc, dd, de, df, dg, dh, di int32
	var aw, dj, a6, dk, a7, dl, X, dm, Y, dn, do, a8, a9, ba, Z, dp int32
	var bb, dq, dr, aa, ax, ds, bc, dt, du, H, dv, dw, ay, dx, bd, dy int32
	var dz, be, bf, dA, dB, dC, dD, dE, bg, dF, dG, dH, dI, dJ, bh, bi int32
	var dK, d, dL, bj, dM, az, bk, dN, aA, I, J, K, dO, f, dP, dQ int32
	var dR, aB, dS, ab, dT, bl, bm, bn, ac, n, bo, L, bp, dU, bq, dV int32
	var dW, dX, dY, aC, br, bs, aD, ad, dZ, d0, d1, aE, d2, bt, bu, bv int32
	var bw, bx, d3, by, bz, bA, N, j, bB, B, bC, d4, bD, d5, d6, d7 int32
	var d8, bE, bF, d9, ae, C, ea, bG, eb, ec, ed, ee, ef, bH, eg, eh int32
	var af, bI, ei, ej, ek, el, em, en, eo, bJ, ep, eq, ag, ah, er, bK int32
	var es, et, bL, eu, ev, ew, ex, ey, ez, eA, bM, eB, eC, eD, bN, eE int32
	var ai, eF, eG, eH, aF, eI, aG, bO, bP, bQ, bR, bS, eJ, eK, bT, eL int32
	var bU, aj, aH, eM, eN, eO, D, eP, q, r, s, t, u, v, w, x int32
	var y, eQ, eR, eS, eT, eU, eV, k, eW, eX, eY int32
	g = 0
	bV = m.G1
	if bV == 2 {
		goto k
	}
	E = l0
	ak = g
	aI = g
	O = g
	o = g
	aJ = g
	P = g
	F = g
	p = g
l:
	b9 = m.G1
	if b9 == 2 {
		goto m
	}
	l = g
n:
	cg = m.G1
	if cg == 0 {
		goto o
	}
	Q = aI
	i = aJ
p:
	cl = m.G1
	if cl == 0 {
		goto q
	}
	S = ak
	an = Q
r:
	cr = m.G1
	aU = 0
	if base.B2i32(cr == aU)|base.B2i32(l == aU) != 0 {
		goto s
	}
	at = E
t:
	c0 = m.G1
	if c0 == 0 {
		D = at
		goto b
	}
	c = at
	au = S
	a0 = an
u:
	c1 = m.G1
	if c1 == 0 {
		goto v
	}
	W = a0
w:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	d = P
y:
	dL = m.G1
	if dL == 0 {
		goto z
	}
	I = au
	J = W
	K = O
A:
	dO = m.G1
	if dO == 0 {
		goto B
	}
	f = F
C:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(l == 2) != 0 {
		goto D
	}
	aB = J
E:
	dS = m.G1
	if dS != 0 {
		goto F
	}
	ab = base.B2i32(aB == 0)
G:
	dT = m.G1
	if dT == 0 {
		goto H
	}
	bm = I
	bn = K
	ac = p
I:
	n = bm
	bo = ab
	L = bn
	bp = o
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = m.G1
	if dU == 0 {
		goto K
	}
	aD = bo
	ad = bp
L:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(l == 3) != 0 {
		goto M
	}
	aE = aD
N:
	d2 = m.G1
	if d2 == 0 {
		goto O
	}
	bt = n
	bu = aE
	bv = L
	bw = ad
	bx = ac
P:
	d3 = m.G1
	if d3 == 0 {
		goto Q
	}
	bz = bt
	bA = bv
	N = bx
R:
	j = bz
	bB = bu
	B = bA
	bC = bw
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = m.G1
	if d4 == 0 {
		goto T
	}
	ae = bB
	C = bC
U:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	ai = ae
W:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
	aF = ai
Y:
	eI = m.G1
	if eI == 0 {
		goto Z
	}
	aG = j
	bO = aF
	bP = B
	bQ = C
	bR = f
	bS = N
aa:
	eJ = m.G1
	if eJ == 0 {
		goto ab
	}
	aj = c
	aH = bP
ac:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(l == 6) != 0 {
		goto ad
	}
ae:
	eO = m.G1
	if eO == 0 {
		goto af
	}
	D = aj
b:
	eP = m.G1
	if eP == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 36
	bZ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	E = b0
	ak = b1
	aI = b8
	O = b2
	o = b3
	aJ = b4
	P = b5
	F = b6
	p = b7
	goto l
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = y
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = x
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 36
	m.StepsLeft = b
	return 0
m:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	l = cf
	goto n
o:
	ch = m.G0
	aK = ch - 32
	m.G0 = aK
	ci = m.G0
	aL = 16
	al = ci - aL
	m.G0 = al
	aM = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aM
	cj = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	ck = Fn8588(m, cj)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + aL
	Q = base.B2i32(ck != 0)
	i = aK
	goto p
q:
	if Q != 0 {
		c = E
		au = ak
		a0 = Q
		goto u
	}
	cm = m.G0
	am = cm - 16
	m.G0 = am
	aN = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aN
	cn = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	aO = Fn8605(m, cn)
	a = m.M
	b = m.StepsLeft
	if aO != 0 {
		goto ah
	}
	R = 0
ai:
	m.G0 = am + 16
	aP = 0
	aQ = base.B2i32(R&1 == aP)
	if aQ == aP {
		goto aj
	}
	m.StepsLeft = b - 1
	cq = Fn7945(m, R)
	a = m.M
	b = m.StepsLeft
	aS = aQ
	aT = cq
ak:
	S = aT
	an = aS
	goto r
ah:
	co = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+32)))
	R = cp
	goto ai
aj:
	aR = R << 8
	aS = aR
	aT = aR | 14
	goto ak
s:
	T = 0
	cs = m.G1
	if cs == 2 {
		goto al
	}
	U = E
	ao = S
	ap = T
	aq = T
	ar = 4376
	aV = T
am:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	aW = T
ao:
	cK = m.G1
	if cK == 0 {
		goto ap
	}
	as = aV
aq:
	cM = m.G1
	aX = 0
	if base.B2i32(cM == aX)|base.B2i32(aW == aX) != 0 {
		goto ar
	}
	aY = U
as:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cZ = m.G1
	if cZ == 1 {
		q = E
		r = S
		s = an
		t = O
		u = o
		v = P
		w = F
		x = p
		y = 0
		goto a
	}
	at = aZ
	goto t
al:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(z)))
	cy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(z)+20))
	U = cx
	ao = cy
	ap = cz
	aq = cA
	ar = cB
	aV = cC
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
	A = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = as
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 24
	aZ = 0
	goto f
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aW = cJ
	goto ao
ap:
	m.StepsLeft = b - 1
	cL = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	as = cL
	goto aq
ar:
	m.StepsLeft = b - 1
	cN = Fn3843(m, U, ao, ap, aq, ar, as)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		goto au
	}
	aY = cN
	goto as
at:
	aZ = aY
	goto f
v:
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	G = c + 4
c:
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if V == 0 {
		goto av
	}
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if c2&8220 != 0 {
		goto aw
	}
	a3 = V
ax:
	a4 = a3
ay:
	W = a4
	goto w
g:
	switch c {
	case 0:
		G = 18725124
		goto c
	default:
	case 2:
		goto az
	case 6:
		goto aA
	}
	if c&1 != 0 {
		goto aB
	}
	a1 = 18726620
aC:
	G = a1
	goto c
aA:
	G = 18725120
	goto c
az:
	G = 18725116
	goto c
aB:
	a1 = 18725052
	goto aC
av:
	a4 = 0
	goto ay
aw:
	a2 = V
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(a2+20)))
	c3 = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if c3&8220 != 0 {
		a2 = av
		goto aD
	}
	a3 = av
	goto ax
x:
	a5 = 0
	c5 = m.G1
	if c5 == 2 {
		goto aE
	}
	e = W
aF:
	dc = m.G1
	if dc == 2 {
		goto aG
	}
	aw = a5
aH:
	dj = m.G1
	if dj != 0 {
		goto aI
	}
	a6 = base.B2i32(e == 0)
aJ:
	dk = m.G1
	if dk == 0 {
		goto aK
	}
aL:
	ds = m.G1
	bc = 0
	if base.B2i32(ds == bc)|base.B2i32(aw == bc) != 0 {
		goto aM
	}
aN:
	du = m.G1
	if du == 0 {
		goto aO
	}
	H = e
d:
	dv = m.G1
	if dv == 0 {
		goto aP
	}
	ay = H
aQ:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	dz = m.G1
	if dz == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = 1
	dK = m.G1
	if dK == bi {
		q = c
		r = au
		s = W
		t = O
		u = o
		v = P
		w = F
		x = p
		y = bi
		goto a
	}
	d = bh
	goto y
aE:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	e = db
	goto aF
i:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = bf
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bg
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = be
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + bg
	bh = 0
	goto h
aG:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aw = di
	goto aH
aI:
	a6 = a5
	goto aJ
aK:
	if a6 != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a7&31 != 2 {
		goto e
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(e+94))))
	if dl&32 == 0 {
		goto aU
	}
	a8 = e
	a9 = a7
aV:
	if a9&65536 != 0 {
		goto aW
	}
	ba = 96
aX:
	Z = *(*int32)(unsafe.Add(a, uint32(ba+a8)))
	dp = base.B2i32(Z == 2)
	if Z == 2 {
		H = dp
		goto d
	}
	bb = Z + 20
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(Z+16))))
	if dq&1 == 0 {
		goto aY
	}
	aa = bb
aZ:
	if aa == 0 {
		H = aa
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ax == 2 {
		H = ax
		goto d
	}
	bh = ax
	goto h
e:
	goto aL
aU:
	X = e
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(X)))
	if dm&8223 != 8194 {
		H = X
		goto d
	}
	m.StepsLeft = b - 1
	Y = Fn6056(m, X)
	a = m.M
	b = m.StepsLeft
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(Y+94))))
	if dn&32 == 0 {
		X = Y
		goto a0
	}
	do = *(*int32)(unsafe.Add(a, uint32(Y)))
	a8 = Y
	a9 = do
	goto aV
aW:
	ba = 104
	goto aX
aY:
	dr = *(*int32)(unsafe.Add(a, uint32(bb)))
	aa = dr
	goto aZ
aM:
	m.StepsLeft = b - 1
	Fn3996(m, e, 2)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		be = e
		bf = 0
		goto i
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	dw = *(*int32)(unsafe.Add(a, _consts[64]))
	ay = dw
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3993(m, ay, 16797055, 0)
	a = m.M
	b = m.StepsLeft
	bd = 1
	dy = m.G1
	if dy == bd {
		be = ay
		bf = bd
		goto i
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&1040384 != 0 {
		goto a1
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c+16)))
	az = dM
a2:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk&8192 != 0 {
		goto a3
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aA = dN
a4:
	I = aA
	J = base.B2i32(az != aA)
	K = az
	goto A
a1:
	az = int32(uint32(bj)>>13) & 127
	goto a2
a3:
	aA = int32(uint32(bk)>>15) & 127
	goto a4
B:
	if J != 0 {
		aG = I
		bO = J
		bP = K
		bQ = o
		bR = F
		bS = p
		goto aa
	}
	f = c + 16
	goto C
D:
	m.StepsLeft = b - 1
	dQ = Fn6427(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		q = c
		r = I
		s = J
		t = K
		u = o
		v = d
		w = f
		x = p
		y = 2
		goto a
	}
	aB = dQ
	goto E
F:
	ab = aB
	goto G
H:
	if ab != 0 {
		bt = I
		bu = ab
		bv = K
		bw = o
		bx = p
		goto P
	}
	bl = 0
	bm = bl
	bn = bl
	ac = c + 20
	goto I
K:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&1040384 == 0 {
		goto a5
	}
	if uint32(int32(uint32(bq)>>13)&127) <= uint32(n) {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	dY = Fn3087(m, d, n)
	a = m.M
	b = m.StepsLeft
	aC = dY
	br = f
a6:
	bs = *(*int32)(unsafe.Add(a, uint32(br+L)))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	aD = bs
	ad = aC
	goto L
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(f)))
	if dV <= n {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	dW = Fn3087(m, d, n)
	a = m.M
	b = m.StepsLeft
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	aC = dW
	br = dX
	goto a6
M:
	m.StepsLeft = b - 1
	d0 = Fn8779(m, 2, i)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		q = c
		r = n
		s = aD
		t = L
		u = ad
		v = d
		w = f
		x = ac
		y = 3
		goto a
	}
	aE = d0
	goto N
O:
	n = n + 1
	bo = aE
	L = L + 4
	bp = ad
	goto J
Q:
	by = 0
	bz = by
	bA = by
	N = c + 20
	goto R
T:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&1040384 == 0 {
		goto a7
	}
	if uint32(int32(uint32(bD)>>13)&127) <= uint32(j) {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	d8 = Fn3087(m, d, j)
	a = m.M
	b = m.StepsLeft
	bE = d8
	bF = f
a8:
	d9 = *(*int32)(unsafe.Add(a, uint32(bF+B)))
	ae = d9
	C = bE
	goto U
a7:
	d5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if d5 <= j {
		D = c
		goto b
	}
	m.StepsLeft = b - 1
	d6 = Fn3087(m, d, j)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(N)))
	bE = d6
	bF = d7
	goto a8
V:
	bG = 0
	eb = m.G1
	if eb == 2 {
		goto a9
	}
	af = ae
	bI = bG
ba:
	ei = m.G1
	if ei == 2 {
		goto bb
	}
	bJ = bG
bc:
	ep = m.G1
	if ep == 0 {
		goto bd
	}
	ah = bI
be:
	er = m.G1
	bK = 0
	if base.B2i32(er == bK)|base.B2i32(bJ == bK) != 0 {
		goto bf
	}
	bL = af
bg:
	eu = m.G1
	if eu == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eE = m.G1
	if eE == 1 {
		q = c
		r = j
		s = ae
		t = B
		u = C
		v = d
		w = f
		x = N
		y = 4
		goto a
	}
	ai = bN
	goto W
a9:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 8
	ef = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(bH)))
	eh = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	af = eg
	bI = eh
	goto ba
bi:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = 0
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 4
	eA = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = af
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ah
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 8
	bN = 0
	goto j
bb:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bJ = eo
	goto bc
bd:
	eq = m.G0
	ag = eq - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = C
	ah = ag
	goto be
bf:
	m.StepsLeft = b - 1
	es = Fn3065(m, 2, ah)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bi
	}
	bL = es
	goto bg
bh:
	m.G0 = ah + 16
	bN = bL
	goto j
X:
	m.StepsLeft = b - 1
	eG = Fn8777(m, ai)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		q = c
		r = j
		s = ai
		t = B
		u = C
		v = d
		w = f
		x = N
		y = 5
		goto a
	}
	aF = eG
	goto Y
Z:
	j = j + 1
	bB = aF
	B = B + 4
	bC = C
	goto S
ab:
	eK = *(*int32)(unsafe.Add(a, _consts[64]))
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if bT&1040384 != 0 {
		goto bj
	}
	eL = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bU = eL
bk:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bU
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aG
	aj = i + 16
	aH = eK
	goto ac
bj:
	bU = int32(uint32(bT)>>13) & 127
	goto bk
ad:
	m.StepsLeft = b - 1
	Fn3993(m, aH, 16965048, aj)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		q = aj
		r = aG
		s = bO
		t = aH
		u = bQ
		v = d
		w = bR
		x = bS
		y = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.G0 = i + 32
	m.StepsLeft = b
	return D
}
func Fn8193(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, b4, b5, b6, b7, b8, A, b9, ca, cb, cc, cd, ce, x, aG, aH int32
	var X, Y, Z, cf, cg, ch, ci, cj, ck, cl, f, cm, cn, aI, L, e int32
	var co, aJ, aa, cp, cq, cr, cs, ct, ab, cu, cv, cw, i, ac, aK, cx int32
	var cy, cz, cA, cB, cC, cD, aL, cE, cF, aM, B, cG, aN, aO, cH, cI int32
	var s, cJ, cK, cL, ad, aP, ae, aQ, aR, aS, aT, aU, C, aV, aW, aX int32
	var aY, cM, cN, cO, cP, cQ, cR, af, cS, cT, cU, aZ, cV, c, cW, cX int32
	var a0, t, g, cY, K, cZ, a1, c0, ag, c1, c2, c3, c4, c5, ah, c6 int32
	var c7, c8, j, ai, a2, c9, da, db, dc, dd, de, df, a3, dg, dh, a4 int32
	var D, di, a5, a6, dj, dk, u, dl, dm, dn, aj, a7, ak, a8, a9, ba int32
	var bb, bc, E, bd, be, bf, bg, do, dp, dq, dr, ds, dt, al, du, dv int32
	var dw, bh, bi, dx, am, dy, an, dz, bj, dA, dB, dC, dD, dE, dF, dG int32
	var N, dH, dI, dJ, dK, dL, dM, dN, dO, bk, bl, dP, dQ, bm, dR, dS int32
	var dT, dU, dV, dW, bn, dX, dY, dZ, d0, d1, bo, d2, bp, w, d3, d4 int32
	var d5, bq, O, d6, ao, ap, d7, d8, aq, d9, br, F, P, ea, bs, eb int32
	var bt, ar, ec, ed, ee, ef, eg, as, eh, ei, ej, k, at, bu, ek, el int32
	var em, en, eo, ep, eq, bv, er, es, bw, G, et, bx, by, eu, ev, v int32
	var ew, ex, ey, au, bz, av, bA, bB, bC, bD, bE, H, bF, bG, bH, bI int32
	var ez, eA, eB, eC, eD, eE, aw, eF, eG, eH, bJ, eI, d, eJ, bK, eK int32
	var eL, eM, eN, eO, eP, eQ, bL, eR, eS, eT, eU, eV, eW, eX, bM, eY int32
	var eZ, Q, e0, bN, e1, e2, ax, e3, e4, e5, e6, e7, e8, bO, e9, fa int32
	var fb, fc, fd, bP, fe, h, ff, fg, fh, bQ, R, fi, ay, az, fj, fk int32
	var aA, fl, bR, fm, aB, fn, bS, fo, fp, fq, fr, fs, ft, fu, S, fv int32
	var fw, fx, fy, fz, fA, fB, fC, bT, bU, fD, fE, bV, fF, fG, fH, fI int32
	var fJ, fK, bW, fL, fM, fN, fO, fP, bX, fQ, y, fR, fS, fT, bY, T int32
	var fU, aC, aD, fV, fW, aE, fX, bZ, fY, b0, b1, I, b2, fZ, f0, f1 int32
	var b3, aF, f2, f3, f4, f5, l, n, o, p, q, r, f6, f7, f8, f9 int32
	var ga, gb, J, gc, gd, ge int32
	var U, V, W int64
	z = 0
	b4 = m.G1
	if b4 == 2 {
		goto q
	}
	x = l0
	aG = z
	aH = z
	X = z
	Y = z
	Z = z
r:
	cf = m.G1
	if cf == 2 {
		goto s
	}
	f = z
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	L = aG
	e = aH
v:
	co = m.G1
	aJ = 0
	if base.B2i32(co == aJ)|base.B2i32(f == aJ) != 0 {
		goto w
	}
	c = Y
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	t = X
	g = Z
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	K = L
B:
	cZ = m.G1
	if K != 0 {
		goto C
	}
	a1 = 1
D:
	if a1 != 0 {
		goto E
	}
	an = K
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	bp = an
H:
	w = bp
c:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	O = x
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	ap = O
L:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	aq = ap
d:
	d9 = m.G1
	if d9 == 0 {
		goto O
	}
	F = aq
	P = w
P:
	ea = m.G1
	if F != 0 {
		goto Q
	}
	bs = 1
R:
	if bs != 0 {
		goto S
	}
	b1 = F
	I = P
	b2 = t
T:
	fZ = m.G1
	if fZ == 0 {
		goto U
	}
	aF = b1
V:
	f2 = m.G1
	if f2 == 0 {
		goto W
	}
X:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 9) != 0 {
		goto Y
	}
b:
	f5 = m.G1
	if f5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+4))
	x = b9
	aG = ce
	aH = ca
	X = cb
	Y = cc
	Z = cd
	goto r
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = l
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = q
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	m.StepsLeft = b
	return 0
s:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	f = cl
	goto t
u:
	cn = m.G0
	aI = cn - 16
	m.G0 = aI
	L = 0
	e = aI
	goto v
w:
	aa = 0
	cp = m.G1
	if cp == 2 {
		goto aa
	}
	i = 3
	ac = aa
	aK = aa
ab:
	cx = m.G1
	if cx == 2 {
		goto ac
	}
	aL = aa
ad:
	cE = m.G1
	if cE == 0 {
		goto ae
	}
	B = aK
af:
	cG = m.G1
	aN = 0
	if base.B2i32(cG == aN)|base.B2i32(aL == aN) != 0 {
		goto ag
	}
	s = ac
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cV = m.G1
	if cV == 1 {
		l = x
		n = L
		o = X
		p = Y
		q = Z
		r = 0
		goto a
	}
	c = aZ
	goto x
aa:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 12
	ct = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	cv = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	i = cu
	ac = cw
	aK = cv
	goto ab
aj:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aO
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(af))) = i
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = B
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	aZ = 0
	goto e
ac:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	aL = cD
	goto ad
ae:
	cF = m.G0
	aM = cF - 16
	m.G0 = aM
	B = aM
	goto af
ag:
	aO = 0
	m.StepsLeft = b - 1
	cH = Fn3063(m, aO, i)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aj
	}
	s = cH
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = s
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cK&32 != 0 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(s+20)))
	ad = cL
al:
	if i == 0 {
		goto f
	}
	aP = i & 7
	if aP == 0 {
		goto am
	}
	ae = ad
	aQ = aP
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 2
	aR = ae + 4
	aS = aQ - 1
	if aS != 0 {
		ae = aR
		aQ = aS
		goto an
	}
	aT = aR
	aU = i & -8
ao:
	if uint32(i) < 8 {
		goto f
	}
	C = aT
	aV = aU
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 8589934594
	*(*int64)(unsafe.Add(a, uint32(C))) = U
	*(*int64)(unsafe.Add(a, uint32(C+24))) = U
	*(*int64)(unsafe.Add(a, uint32(C+16))) = U
	aW = 8
	*(*int64)(unsafe.Add(a, uint32(C+aW))) = U
	aX = aV - aW
	if aX != 0 {
		C = C + 32
		aV = aX
		goto ap
	}
f:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = B + 12
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if aY&8192 != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = i
ar:
	m.G0 = B + 16
	aZ = s
	goto e
ak:
	ad = s + 12
	goto al
am:
	aT = ad
	aU = i
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(s))) = aY&-4161537 | i<<15
	goto ar
y:
	cX = *(*int32)(unsafe.Add(a, _consts[57]))
	a0 = *(*int32)(unsafe.Add(a, uint32(cX+572)))
	t = a0
	g = base.B2i32(a0&1 == 0)
	goto z
A:
	if g != 0 {
		w = L
		goto c
	}
	K = base.B2i32(x <= 0)
	goto B
C:
	a1 = cZ
	goto D
E:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 1) != 0 {
		goto as
	}
	am = K
at:
	dy = m.G1
	if dy == 0 {
		w = am
		goto c
	}
	an = am
	goto F
as:
	ag = 0
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	j = x
	ai = ag
	a2 = ag
av:
	c9 = m.G1
	if c9 == 2 {
		goto aw
	}
	a3 = ag
ax:
	dg = m.G1
	if dg == 0 {
		goto ay
	}
	D = a2
az:
	di = m.G1
	a5 = 0
	if base.B2i32(di == a5)|base.B2i32(a3 == a5) != 0 {
		goto aA
	}
	u = ai
aB:
	dl = m.G1
	if dl == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	dx = m.G1
	if dx == bi {
		l = x
		n = K
		o = t
		p = c
		q = g
		r = bi
		goto a
	}
	am = bh
	goto at
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	j = c6
	ai = c8
	a2 = c7
	goto av
aD:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(al))) = j
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = D
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 12
	bh = 0
	goto g
aw:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	a3 = df
	goto ax
ay:
	dh = m.G0
	a4 = dh - 16
	m.G0 = a4
	D = a4
	goto az
aA:
	a6 = 0
	m.StepsLeft = b - 1
	dj = Fn3063(m, a6, j)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aD
	}
	u = dj
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = u
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if dm&32 != 0 {
		goto aE
	}
	dn = *(*int32)(unsafe.Add(a, uint32(u+20)))
	aj = dn
aF:
	if j == 0 {
		goto h
	}
	a7 = j & 7
	if a7 == 0 {
		goto aG
	}
	ak = aj
	a8 = a7
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = 2
	a9 = ak + 4
	ba = a8 - 1
	if ba != 0 {
		ak = a9
		a8 = ba
		goto aH
	}
	bb = a9
	bc = j & -8
aI:
	if uint32(j) < 8 {
		goto h
	}
	E = bb
	bd = bc
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = 8589934594
	*(*int64)(unsafe.Add(a, uint32(E))) = V
	*(*int64)(unsafe.Add(a, uint32(E+24))) = V
	*(*int64)(unsafe.Add(a, uint32(E+16))) = V
	be = 8
	*(*int64)(unsafe.Add(a, uint32(E+be))) = V
	bf = bd - be
	if bf != 0 {
		E = E + 32
		bd = bf
		goto aJ
	}
h:
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = D + 12
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg&8192 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u+12))) = j
aL:
	m.G0 = D + 16
	bh = u
	goto g
aE:
	aj = u + 12
	goto aF
aG:
	bb = aj
	bc = j
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(u))) = bg&-4161537 | j<<15
	goto aL
G:
	bj = 0
	dA = m.G1
	if dA == 2 {
		goto aM
	}
	N = bj
aN:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aO
	}
	bk = bj
aP:
	if base.B2i32(dH == 0)|base.B2i32(bk == 0) != 0 {
		goto aQ
	}
	bm = N
aR:
	dR = m.G1
	if dR == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d2 = m.G1
	if d2 == 1 {
		l = x
		n = an
		o = t
		p = c
		q = g
		r = 2
		goto a
	}
	bp = bo
	goto H
aM:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	N = dG
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bl
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + bn
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = N
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + bn
	bo = 0
	goto i
aO:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bk = dO
	goto aP
aQ:
	bl = 0
	m.StepsLeft = b - 1
	dP = Fn3063(m, bl, N)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aT
	}
	bm = dP
	goto aR
aS:
	bo = bm
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d4&32 != 0 {
		goto aU
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = d5
aV:
	*(*int32)(unsafe.Add(a, uint32(bq))) = w
	O = base.B2i32(w == 0)
	goto J
aU:
	bq = c + 12
	goto aV
K:
	if O != 0 {
		aq = O
		goto d
	}
	ao = w & 3
	if ao != 0 {
		aq = ao
		goto d
	}
	ap = ao
	goto L
M:
	m.StepsLeft = b - 1
	Fn4467(m, c, w)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		l = ap
		n = w
		o = t
		p = c
		q = g
		r = 3
		goto a
	}
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	br = 0
	F = base.B2i32(t&2 == br)
	P = br
	goto P
Q:
	bs = ea
	goto R
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(f == 4) != 0 {
		goto aW
	}
	d = P
aX:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(f == 5) != 0 {
		goto aY
	}
	h = t
aZ:
	ff = m.G1
	if ff == 0 {
		goto a0
	}
	R = F
a1:
	fi = m.G1
	if fi == 0 {
		goto a2
	}
	az = R
a3:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 6) != 0 {
		goto a4
	}
a5:
	aA = az
j:
	fl = m.G1
	if fl == 0 {
		goto a6
	}
	aB = aA
a7:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(f == 7) != 0 {
		goto a8
	}
	y = h
a9:
	fR = m.G1
	if fR == 0 {
		goto ba
	}
	T = aB
bb:
	fU = m.G1
	if fU == 0 {
		goto bc
	}
	aD = T
bd:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(f == 8) != 0 {
		goto be
	}
bf:
	aE = aD
k:
	fX = m.G1
	if fX != 0 {
		goto bg
	}
	bZ = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bZ
	fY = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = fY
bh:
	b1 = b0
	I = d
	b2 = y
	goto T
aW:
	bt = 2
	ar = 0
	ec = m.G1
	if ec == bt {
		goto bi
	}
	k = bt
	at = ar
	bu = ar
bj:
	ek = m.G1
	if ek == 2 {
		goto bk
	}
	bv = ar
bl:
	er = m.G1
	if er == 0 {
		goto bm
	}
	G = bu
bn:
	et = m.G1
	bx = 0
	if base.B2i32(et == bx)|base.B2i32(bv == bx) != 0 {
		goto bo
	}
	v = at
bp:
	ew = m.G1
	if ew == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eI = m.G1
	if eI == 1 {
		l = F
		n = P
		o = t
		p = c
		q = g
		r = 4
		goto a
	}
	d = bJ
	goto aX
bi:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(as)))
	ei = *(*int32)(unsafe.Add(a, uint32(as)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(as)+4))
	k = eh
	at = ej
	bu = ei
	goto bj
br:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = by
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = k
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = G
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 12
	bJ = 0
	goto l
bk:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bv = eq
	goto bl
bm:
	es = m.G0
	bw = es - 16
	m.G0 = bw
	G = bw
	goto bn
bo:
	by = 0
	m.StepsLeft = b - 1
	eu = Fn3063(m, by, k)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		goto br
	}
	v = eu
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = v
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if ex&32 != 0 {
		goto bs
	}
	ey = *(*int32)(unsafe.Add(a, uint32(v+20)))
	au = ey
bt:
	if k == 0 {
		goto m
	}
	bz = k & 7
	if bz == 0 {
		goto bu
	}
	av = au
	bA = bz
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = 2
	bB = av + 4
	bC = bA - 1
	if bC != 0 {
		av = bB
		bA = bC
		goto bv
	}
	bD = bB
	bE = k & -8
bw:
	if uint32(k) < 8 {
		goto m
	}
	H = bD
	bF = bE
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = 8589934594
	*(*int64)(unsafe.Add(a, uint32(H))) = W
	*(*int64)(unsafe.Add(a, uint32(H+24))) = W
	*(*int64)(unsafe.Add(a, uint32(H+16))) = W
	bG = 8
	*(*int64)(unsafe.Add(a, uint32(H+bG))) = W
	bH = bF - bG
	if bH != 0 {
		H = H + 32
		bF = bH
		goto bx
	}
m:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = G + 12
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if bI&8192 != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v+12))) = k
bz:
	m.G0 = G + 16
	bJ = v
	goto l
bs:
	au = v + 12
	goto bt
bu:
	bD = au
	bE = k
	goto bw
by:
	*(*int32)(unsafe.Add(a, uint32(v))) = bI&-4161537 | k<<15
	goto bz
aY:
	bK = 0
	eK = m.G1
	if eK == 2 {
		goto bA
	}
	bL = bK
bB:
	eR = m.G1
	if eR == 2 {
		goto bC
	}
	bM = bK
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	Q = bL
bF:
	e0 = m.G1
	bN = 0
	if base.B2i32(e0 == bN)|base.B2i32(bM == bN) != 0 {
		goto bG
	}
	ax = Q
bH:
	e3 = m.G1
	if e3 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fe = m.G1
	if fe == 1 {
		l = F
		n = d
		o = t
		p = c
		q = g
		r = 5
		goto a
	}
	h = bP
	goto aZ
bA:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bL = eQ
	goto bB
bJ:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bO = 4
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + bO
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = Q
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + bO
	bP = 0
	goto n
bC:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	bM = eX
	goto bD
bE:
	eZ = *(*int32)(unsafe.Add(a, _consts[74]))
	Q = eZ
	goto bF
bG:
	m.StepsLeft = b - 1
	e1 = Fn4463(m, Q, 8, 40)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto bJ
	}
	ax = e1
	goto bH
bI:
	*(*int64)(unsafe.Add(a, uint32(ax+12))) = 2
	bP = ax
	goto n
a0:
	if h == 0 {
		goto o
	}
	if h&3 != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 0
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fg&32 != 0 {
		goto bK
	}
	fh = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bQ = fh
bL:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h
	R = base.B2i32(h == 0)
	goto a1
bK:
	bQ = d + 12
	goto bL
a2:
	if R != 0 {
		aA = R
		goto j
	}
	ay = h & 3
	if ay != 0 {
		aA = ay
		goto j
	}
	az = ay
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4467(m, d, h)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = az
		n = d
		o = h
		p = c
		q = g
		r = 6
		goto a
	}
	goto a5
a6:
	bR = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bR
	fm = *(*int32)(unsafe.Add(a, uint32(bR)))
	aB = fm
	goto a7
a8:
	bS = 0
	fo = m.G1
	if fo == 2 {
		goto bM
	}
	S = bS
bN:
	fv = m.G1
	fw = m.G1
	if fw == 2 {
		goto bO
	}
	bT = bS
bP:
	if base.B2i32(fv == 0)|base.B2i32(bT == 0) != 0 {
		goto bQ
	}
	bV = S
bR:
	fF = m.G1
	if fF == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	fQ = m.G1
	if fQ == 1 {
		l = aB
		n = d
		o = h
		p = c
		q = g
		r = 7
		goto a
	}
	y = bX
	goto a9
bM:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	S = fu
	goto bN
bT:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = bU
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bW = 4
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + bW
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = S
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + bW
	bX = 0
	goto p
bO:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	bT = fC
	goto bP
bQ:
	bU = 0
	m.StepsLeft = b - 1
	fD = Fn3063(m, bU, S)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bT
	}
	bV = fD
	goto bR
bS:
	bX = bV
	goto p
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if fS&32 != 0 {
		goto bU
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bY = fT
bV:
	*(*int32)(unsafe.Add(a, uint32(bY+4))) = y
	T = base.B2i32(y == 0)
	goto bb
bU:
	bY = d + 12
	goto bV
bc:
	if T != 0 {
		aE = T
		goto k
	}
	aC = y & 3
	if aC != 0 {
		aE = aC
		goto k
	}
	aD = aC
	goto bd
be:
	m.StepsLeft = b - 1
	Fn4467(m, d, y)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		l = aD
		n = d
		o = y
		p = c
		q = g
		r = 8
		goto a
	}
	goto bf
bg:
	b0 = aE
	goto bh
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if f0&32 != 0 {
		goto bW
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	b3 = f1
bX:
	*(*int32)(unsafe.Add(a, uint32(b3+4))) = I
	aF = base.B2i32(I == 0)
	goto V
bW:
	b3 = c + 12
	goto bX
W:
	if aF != 0 {
		goto b
	}
	if I&3 != 0 {
		goto b
	}
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4467(m, c, I)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		l = aF
		n = I
		o = b2
		p = c
		q = g
		r = 9
		goto a
	}
	goto b
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	m.G0 = e + 16
	m.StepsLeft = b
	return c
}
func Fn8251(m *base.Module, l0 int32) int32 {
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
	if R == 18085776 {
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
	Fn4019(m, I, 18085776)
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
	Fn4020(m, n, 16877298)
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
	bU = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	bV = Fn6057(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	ah = bU
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16996176, G)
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
	cd = Fn8215(m, c)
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
	ch = Fn8232(m, c)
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
	cl = Fn8233(m, c)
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
	aU = *(*int32)(unsafe.Add(a, _consts[83]))
	cr = base.B2i32(o == aU)
	if o == aU {
		Y = cr
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[84]))
	aW = base.B2i32(o == aV)
	if o == aV {
		Y = aW
		goto d
	}
	aq = aW
	goto I
J:
	m.StepsLeft = b - 1
	ct = Fn8294(m, o, c)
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
	cA = Fn8215(m, c)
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
	cE = Fn8232(m, c)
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
	cI = Fn8233(m, c)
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
	cP = Fn8267(m, c)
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
	cT = Fn3065(m, 10, e)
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
func Fn8290(m *base.Module, l0 int32) int32 {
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
	cD = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = cD
	e4 = *(*int32)(unsafe.Add(a, _consts[70]))
	aD = cD
	aE = e4
	bG = bF
	goto aS
aT:
	m.StepsLeft = b - 1
	e6 = Fn4462(m, aD, aE, 4, 20)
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
	Fn8431(m, Q)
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
	cN = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = cN
	fI = *(*int32)(unsafe.Add(a, _consts[70]))
	aJ = cN
	aK = fI
	bL = bK
	goto a6
a7:
	m.StepsLeft = b - 1
	fK = Fn4462(m, aJ, aK, 4, 20)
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
	Fn8431(m, R)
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
	cY = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = cY
	gk = *(*int32)(unsafe.Add(a, _consts[70]))
	aO = cY
	aP = gk
	bP = bO
	goto bk
bl:
	m.StepsLeft = b - 1
	gm = Fn4462(m, aO, aP, 4, 20)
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
	Fn8431(m, S)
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
	gZ = *(*int32)(unsafe.Add(a, _consts[65]))
	aS = gZ
	aT = c9 ^ ao - c9
	goto by
bz:
	bU = 1
	m.StepsLeft = b - 1
	g1 = Fn3252(m, aS, bU, bU)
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
	hC = Fn3505(m, i, U)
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
	hJ = Fn8712(m, i, 3729, b2, a2)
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
	hN = Fn6092(m, i, 15, 16851886, 16832083)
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
	hQ = Fn6879(m, b4, ab)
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
	iv = Fn3505(m, j, V)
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
	iC = Fn8712(m, j, 3729, cb, bd)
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
	iG = Fn6092(m, j, 15, 16851886, 16832083)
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
	iJ = Fn6879(m, cd, af)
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
	jg = Fn6111(m, bk, dJ)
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
	dQ = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ci)+12)) = dQ
	jN = *(*int32)(unsafe.Add(a, _consts[70]))
	bn = dQ
	bo = jN
	cj = ci
	goto cA
cB:
	m.StepsLeft = b - 1
	jP = Fn4462(m, bn, bo, 4, 20)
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
	Fn8431(m, W)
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
	ks = Fn3505(m, k, Y)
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
	kz = Fn8712(m, k, 3729, cp, bu)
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
	kD = Fn6092(m, k, 15, 16851886, 16832083)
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
	kG = Fn6879(m, cr, ah)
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
	le = *(*int32)(unsafe.Add(a, _consts[85]))
	ct = le
	goto c9
da:
	ef = 0
	m.StepsLeft = b - 1
	Fn3993(m, ct, 16951680, ef)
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
func Fn8317(m *base.Module, l0 int32, l1 int32) int32 {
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
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[86])))
	if ax == r {
		goto i
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(av-67908586878892801) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[14])) = 61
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
	aR = Fn9762(m, b)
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
	an = 18087512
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
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = 16936989
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 0
	I = l1
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return I
i:
	ay = 1
	*(*uint8)(unsafe.Add(a, _consts[86])) = uint8(ay)
	goto j
k:
	J = 0
	m.StepsLeft = c - 1
	Fn9760(m, l1+32, l1+36, J, l1+40)
	a = m.M
	c = m.StepsLeft
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	m.StepsLeft = c - 1
	az = Fn9759(m, av+aK, l1)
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
	A = 18087524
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
	ac = 18087512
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
	C = 18087524
	D = 364
	goto f
z:
	C = 18087512
	D = 365
	goto f
A:
	an = 18087524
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
func Fn8566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, b3, b4, b5, b6, b7, h, b8, b9, ca, cb, cc, cd, ce, cf, c int32
	var o, i, aS, U, aT, j, f, cg, ch, ci, cj, ck, cl, cm, s, cn int32
	var co, aU, V, t, cp, aV, W, aW, aB, X, cq, aX, aC, cr, aY, aD int32
	var cs, ct, cu, cv, cw, aZ, cx, cy, a0, a1, cz, cA, cB, cC, cD, cE int32
	var cF, a2, cG, cH, a3, cI, Y, Z, cJ, cK, a4, aa, cL, a5, cM, cN int32
	var a6, aE, cO, cP, cQ, cR, cS, cT, cU, a7, cV, cW, cX, a8, cY, g int32
	var cZ, c0, c1, c2, a9, u, ab, c3, aF, c4, ac, A, B, c5, c6, ba int32
	var c7, ad, c8, c9, bb, v, ae, af, ag, bc, da, bd, aG, aH, aI, ah int32
	var db, aJ, dc, be, dd, bf, bg, d, ai, w, x, y, de, k, df, dg int32
	var dh, di, aK, aL, bh, bi, dj, dk, dl, dm, aM, bj, bk, dn, do, bl int32
	var C, dp, dq, bm, dr, D, z, aj, E, ak, bn, ds, bo, bp, F, bq int32
	var br, bs, dt, bt, bu, bv, bw, aN, du, bx, by, bz, bA, bB, dv, dw int32
	var bC, dx, p, l, dy, G, al, dz, bD, dA, dB, dC, am, dD, H, dE int32
	var an, dF, dG, dH, dI, dJ, ao, dK, dL, dM, dN, e, ap, bE, bF, dO int32
	var dP, dQ, dR, dS, dT, dU, aO, dV, dW, bG, aq, I, dX, bH, bI, ar int32
	var bJ, dY, bK, dZ, J, d0, bL, d1, d2, as, d3, bM, at, au, d4, d5 int32
	var bN, d6, aP, d7, bO, bP, av, bQ, d8, K, aw, d9, ea, bR, bS, bT int32
	var eb, ec, bU, bV, ax, ed, bW, bX, bY, ee, ef, eg, eh, ei, ej, ay int32
	var ek, el, em, bZ, en, aQ, b0, eo, L, az, aR, ep, eq, er, aA, es int32
	var b1, q, et, N, O, P, Q, R, S, T, eu, ev, ew, ex, ey, ez int32
	var n, eA, eB, eC int32
	var b2, eD int64
	r = 0
	b3 = m.G1
	if b3 == 2 {
		goto w
	}
	c = l0
	o = l1
	i = l2
	aS = r
	U = r
	aT = r
	j = r
	f = r
x:
	cg = m.G1
	if cg == 2 {
		goto y
	}
	s = r
z:
	cn = m.G1
	if cn == 0 {
		goto A
	}
	V = aS
	t = aT
B:
	cp = m.G1
	if cp == 0 {
		goto C
	}
	aB = V
	X = U
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aC = aB
F:
	cr = m.G1
	aY = 0
	if base.B2i32(cr == aY)|base.B2i32(s == aY) != 0 {
		goto G
	}
	g = X
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	u = aC
	ab = j
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	ac = g
	A = ab
	B = f
L:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(s == 1) != 0 {
		goto M
	}
	ad = ac
N:
	c8 = m.G1
	if c8 == 0 {
		goto O
	}
	bb = u
P:
	v = bb
	ae = ad
	af = A
	ag = B
e:
	if v != 0 {
		goto Q
	}
	bc = c + 16
R:
	da = m.G1
	if da != 0 {
		goto S
	}
	bd = bc
T:
	aG = ae
	aH = af
	aI = ag
	ah = bd
i:
	db = m.G1
	if db == 0 {
		goto U
	}
	bf = c
	bg = ah
V:
	d = bf
	ai = bg
	w = aG
	x = aH
	y = aI
f:
	de = m.G1
	if de != 0 {
		goto W
	}
	k = base.B2i32(d == 0)
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	G = i
	al = k
Z:
	dz = m.G1
	if G != 0 {
		goto aa
	}
	bD = 1
ab:
	if bD == 0 {
		H = d
		goto j
	}
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(s == 2) != 0 {
		goto ac
	}
	am = d
ad:
	dD = m.G1
	if dD == 0 {
		goto ae
	}
	H = am
j:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(s == 3) != 0 {
		goto af
	}
	aQ = H
ag:
	b0 = 0
	eo = m.G1
	if eo == b0 {
		q = base.B2i32(aQ&5 != b0)
		goto a
	}
	L = aQ
	az = G
	aR = al
k:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(s == 4) != 0 {
		goto ah
	}
	aA = L
ai:
	es = m.G1
	if es != 0 {
		goto aj
	}
	if aA == 10 {
		q = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	b1 = 1
ak:
	q = b1
a:
	et = m.G1
	if et == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 32
	b7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = b8
	o = cf
	i = b9
	aS = ca
	U = cb
	aT = cc
	j = cd
	f = ce
	goto x
d:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = T
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = S
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 32
	m.StepsLeft = b
	return 0
y:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	s = cm
	goto z
A:
	co = m.G0
	aU = co - 16
	m.G0 = aU
	V = base.B2i32(c == 0)
	t = aU
	goto B
C:
	if V != 0 {
		d = c
		ai = V
		w = U
		x = j
		y = f
		goto f
	}
	aV = c & 3
	if aV != 0 {
		d = c
		ai = aV
		w = U
		x = j
		y = f
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = base.B2i32(W&31 != 28)
	if W&31 != 28 {
		d = c
		ai = W
		w = aW
		x = j
		y = f
		goto f
	}
	aB = base.B2i32(W&65536 == 0)
	X = aW
	goto D
E:
	if aB == 0 {
		goto am
	}
an:
	aG = X
	aH = j
	aI = f
	ah = c + 16
	goto i
ao:
	aC = aX
	goto F
am:
	aX = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aX != 0 {
		goto ao
	}
	goto an
G:
	aD = 0
	cs = m.G1
	if cs == 2 {
		goto ap
	}
	a0 = aD
	a1 = aD
aq:
	cz = m.G1
	if cz == 2 {
		goto ar
	}
	a2 = aD
as:
	cG = m.G1
	if cG == 0 {
		goto at
	}
	Y = a0
	Z = a1
au:
	cJ = m.G1
	if cJ == 0 {
		goto av
	}
	aa = Y
aw:
	cL = m.G1
	a5 = 0
	if base.B2i32(cL == a5)|base.B2i32(a2 == a5) != 0 {
		goto ax
	}
	a6 = aa
ay:
	aE = a6
l:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cY = m.G1
	if cY == 1 {
		N = c
		O = i
		P = aC
		Q = X
		R = j
		S = f
		T = 0
		goto d
	}
	g = a8
	goto H
ap:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cy = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	a0 = cx
	a1 = cy
	goto aq
aA:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = aa
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = Z
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	a8 = 0
	goto m
ar:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	a2 = cF
	goto as
at:
	cH = m.G0
	a3 = cH - 16
	m.G0 = a3
	cI = *(*int32)(unsafe.Add(a, _consts[87]))
	Y = cI
	Z = a3
	goto au
av:
	if Y == 0 {
		goto aB
	}
	cK = *(*int32)(unsafe.Add(a, _consts[88]))
	if cK == 0 {
		aE = Y
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a4
	aa = a4
	goto aw
aB:
	aE = 18709248
	goto l
ax:
	m.StepsLeft = b - 1
	cM = Fn8865(m, aa)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aA
	}
	a6 = cM
	goto ay
az:
	m.G0 = Z + 16
	a8 = aE
	goto m
I:
	if g == 0 {
		goto n
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(g+72))))
	if c0 != 0 {
		goto n
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g+73))))
	if c1 == 0 {
		aG = g
		aH = j
		aI = f
		ah = c + 16
		goto i
	}
n:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	a9 = 0
	u = a9
	ab = base.B2i32(c2&1 == a9)
	goto J
K:
	if ab != 0 {
		v = u
		ae = g
		af = ab
		ag = f
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aF == 0 {
		v = u
		ae = g
		af = aF
		ag = f
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	ac = c4
	A = aF
	B = t + 8
	goto L
M:
	m.StepsLeft = b - 1
	c6 = Fn7464(m, A, ac, B)
	a = m.M
	b = m.StepsLeft
	ba = 1
	c7 = m.G1
	if c7 == ba {
		N = c
		O = i
		P = u
		Q = ac
		R = A
		S = B
		T = ba
		goto d
	}
	ad = c6
	goto N
O:
	if ad == 0 {
		v = u
		ae = ad
		af = A
		ag = B
		goto e
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bb = c9
	goto P
Q:
	bc = v
	goto R
S:
	bd = v
	goto T
U:
	aJ = 0
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ah+78))))
	be = base.B2i32(dc&4 == aJ)
	if be == aJ {
		q = aJ
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bf = dd
	bg = be
	goto V
W:
	k = ai
	goto X
Y:
	if k != 0 {
		goto o
	}
	if d&3 != 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if dg&30 != 2 {
		l = k
		goto b
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if b2 == 0 {
		goto aC
	}
	dm = m.G0
	aM = dm - 16
	m.G0 = aM
	bj = *(*int32)(unsafe.Add(a, _consts[32]))
	if bj != 0 {
		goto aD
	}
	bk = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bk
	dn = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	do = *(*int32)(unsafe.Add(a, uint32(dn+12)))
	bl = do
aE:
	eD = *(*int64)(unsafe.Add(a, uint32(bl+8)))
	m.G0 = aM + 16
	if base.B2i32(b2 == eD) == 0 {
		goto p
	}
	l = k
b:
	if i != 0 {
		L = d
		az = i
		aR = l
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	G = base.B2i32(dy&30 != 2)
	al = l
	goto Z
p:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	if dp != 1 {
		goto q
	}
	if C&65536 == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d+96)))
	if dq != 0 {
		l = C
		goto b
	}
q:
	if C&31 != 26 {
		goto r
	}
	if C&127002 == 53274 {
		goto r
	}
	if C&131072 != 0 {
		goto aF
	}
	bm = 1610612736
aG:
	D = bm
aH:
	if D&67108864 != 0 {
		l = D
		goto b
	}
	z = 0
	if 174 < uint32(o) {
		goto aI
	}
	aj = o
aJ:
	E = *(*int32)(unsafe.Add(a, _consts[90]))
	ak = E + D&524287*20
	bn = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bn == 0 {
		goto s
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if uint32(ds) < 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, _consts[91]))
	bp = bo + bn<<4 - 16
	if bp == 0 {
		p = z
		goto c
	}
	F = bp
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = *(*int32)(unsafe.Add(a, uint32(F)))
	if aj != bq {
		goto aL
	}
	dt = *(*int32)(unsafe.Add(a, uint32(F+4)))
	bA = E + dt&524287*20
aM:
	bB = 20
	dv = base.I32_div_s(bA-E, bB)
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(E+dv&524287*bB+16))))
	bC = 1
	dx = dw - bC
	*(*uint8)(unsafe.Add(a, uint32(t+15))) = uint8(dx)
	p = bC
c:
	if p != 0 {
		l = D
		goto b
	}
	q = 0
	goto a
o:
	if i != 0 {
		L = d
		az = i
		aR = k
		goto k
	}
	q = 0
	goto a
aC:
	dh = *(*int32)(unsafe.Add(a, _consts[32]))
	if dh != 0 {
		l = k
		goto b
	}
	di = m.G0
	aK = 16
	aL = di - aK
	m.G0 = aL
	bh = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	dj = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	dk = *(*int32)(unsafe.Add(a, uint32(bi+aK)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+32)))
	m.G0 = aL + aK
	if dl == dj {
		l = k
		goto b
	}
	goto p
aD:
	bl = bj
	goto aE
r:
	dr = *(*int32)(unsafe.Add(a, uint32(d+8)))
	D = dr
	goto aH
aF:
	bm = 1879048193
	goto aG
aI:
	aj = int32(uint32(o) >> 4)
	goto aJ
s:
	bv = *(*int32)(unsafe.Add(a, uint32(ak+12)))
	if bv == 524287 {
		p = z
		goto c
	}
	bw = bv
	aN = ak
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	du = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	if du == aj {
		bA = aN
		goto aM
	}
	bx = 524287
	by = E + bw&bx*20
	bz = *(*int32)(unsafe.Add(a, uint32(by+12)))
	if bz != bx {
		bw = bz
		aN = by
		goto aN
	}
	p = z
	goto c
aO:
	p = z
	goto c
t:
	bu = bo + bt<<4 - 16
	if bu != 0 {
		F = bu
		goto aK
	}
	goto aO
aL:
	if uint32(aj) < uint32(bq) {
		goto aP
	}
	bs = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if bs != 0 {
		bt = bs
		goto t
	}
	p = z
	goto c
aP:
	br = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if br == 0 {
		p = z
		goto c
	}
	bt = br
	goto t
aa:
	bD = dz
	goto ab
ac:
	m.StepsLeft = b - 1
	dB = Fn8478(m, d)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		N = d
		O = G
		P = al
		Q = w
		R = x
		S = y
		T = 2
		goto d
	}
	am = dB
	goto ad
ae:
	if am != 0 {
		H = am
		goto j
	}
	q = 0
	goto a
af:
	an = 0
	dF = m.G1
	if dF == 2 {
		goto aQ
	}
	e = H
	ap = o
	bE = an
	bF = an
aR:
	dO = m.G1
	if dO == 2 {
		goto aS
	}
	aO = an
aT:
	dV = m.G1
	if dV == 0 {
		goto aU
	}
	aq = bE
	I = bF
aV:
	dX = m.G1
	if dX == 0 {
		goto aW
	}
	ar = aq
	bJ = an
aX:
	dY = m.G1
	if dY == 0 {
		goto aY
	}
	J = ar
aZ:
	d0 = m.G1
	bL = 0
	if base.B2i32(d0 == bL)|base.B2i32(aO == bL) != 0 {
		goto a0
	}
	as = e
a1:
	d3 = m.G1
	if d3 == 0 {
		goto a2
	}
	at = as
	au = J
a3:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(aO == 1) != 0 {
		goto a4
	}
	aP = at
a5:
	d7 = m.G1
	if d7 == 0 {
		goto a6
	}
	bP = aP
	av = au
a7:
	if av&131072 != 0 {
		goto a8
	}
	bQ = 1610612736
a9:
	d8 = m.G1
	if d8 == 0 {
		bS = av
		bT = bQ
		goto ba
	}
	K = bP
	aw = av
g:
	d9 = m.G1
	if d9 != 0 {
		goto bb
	}
	ea = *(*int32)(unsafe.Add(a, uint32(K+8)))
	bR = ea
bc:
	bS = aw
	bT = bR
ba:
	eb = m.G1
	if eb == 0 {
		goto bd
	}
	bV = bS
be:
	ax = bV
h:
	ed = m.G1
	if ed == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	en = m.G1
	if en == 1 {
		N = H
		O = G
		P = al
		Q = w
		R = x
		S = y
		T = 3
		goto d
	}
	aQ = bZ
	goto ag
aQ:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ao)))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	e = dK
	ap = dL
	bE = dM
	bF = dN
	goto aR
v:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = bY
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bW
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = I
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bZ = 0
	goto u
aS:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aO = dU
	goto aT
aU:
	dW = m.G0
	bG = dW - 16
	m.G0 = bG
	aq = base.B2i32(e == 0)
	I = bG
	goto aV
aW:
	if aq != 0 {
		K = e
		aw = aq
		goto g
	}
	bH = e & 3
	if bH != 0 {
		K = e
		aw = bH
		goto g
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	ar = bI
	bJ = base.B2i32(bI&31 != 26)
	goto aX
aY:
	if base.B2i32(bJ == 0)&base.B2i32(ar&127002 != 53274) != 0 {
		bP = e
		av = ar
		goto a7
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e+11))))
	dZ = base.B2i32(bK&4 == 0)
	if bK&4 == 0 {
		K = e
		aw = dZ
		goto g
	}
	J = 0
	goto aZ
a0:
	m.StepsLeft = b - 1
	d1 = Fn8478(m, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		bW = e
		bX = J
		bY = 0
		goto v
	}
	as = d1
	goto a1
a2:
	if as == 0 {
		ax = J
		goto h
	}
	bM = as + 12
	if bM == 0 {
		ax = J
		goto h
	}
	at = bM
	au = I + 12
	goto a3
a4:
	m.StepsLeft = b - 1
	d5 = Fn7464(m, at, ap, au)
	a = m.M
	b = m.StepsLeft
	bN = 1
	d6 = m.G1
	if d6 == bN {
		bW = at
		bX = au
		bY = bN
		goto v
	}
	aP = d5
	goto a5
a6:
	if aP != 0 {
		goto bg
	}
	bO = 0
bh:
	ax = bO
	goto h
bg:
	bO = 6
	goto bh
a8:
	bQ = 1879048193
	goto a9
bb:
	bR = K
	goto bc
bd:
	m.StepsLeft = b - 1
	ec = Fn7407(m, bT, ap, I+11)
	a = m.M
	b = m.StepsLeft
	if ec != 0 {
		goto bi
	}
	bU = 0
bj:
	bV = bU
	goto be
bi:
	bU = 6
	goto bj
bf:
	m.G0 = I + 16
	bZ = ax
	goto u
ah:
	m.StepsLeft = b - 1
	eq = Fn8485(m, L, o, 10)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		N = L
		O = az
		P = aR
		Q = w
		R = x
		S = y
		T = 4
		goto d
	}
	aA = eq
	goto ai
aj:
	b1 = aA
	goto ak
al:
	m.G0 = t + 16
	m.StepsLeft = b
	return q
}
func Fn8637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bq, br, bs, bt, bu, e, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, c, d, I, J, i, K, aG, aH, aI, aJ, aK, ad, bH int32
	var bI, bJ, bK, bL, bM, bN, k, bO, bP, ae, af, aL, aM, B, bQ, ag int32
	var ah, C, L, g, ai, bR, aN, aO, bS, bT, j, bU, N, bV, aP, D int32
	var O, aQ, aj, P, bW, bX, aR, bY, h, bZ, Q, b0, ak, b1, R, al int32
	var b2, am, aS, b3, b4, b5, b6, b7, S, b8, b9, ca, cb, x, T, aT int32
	var aU, cc, cd, ce, cf, cg, ch, ci, an, cj, ck, U, cl, V, W, cm int32
	var aV, cn, co, o, cp, cq, cr, cs, ao, ap, ct, cu, aW, cv, aX, aq int32
	var cw, aY, aZ, a0, a1, cx, cy, cz, cA, cB, cC, X, cD, cE, cF, a2 int32
	var cG, E, cH, F, cI, a3, l, cJ, cK, cL, y, cM, cN, a4, z, G int32
	var cO, cP, a5, a6, ar, as, a7, a8, a9, H, ba, at, cQ, cR, cS, bb int32
	var au, av, Y, aw, ax, cT, Z, aa, ay, az, aA, cU, cV, cW, bc, bd int32
	var be, bf, bg, cX, aB, cY, bh, bi, bj, cZ, aC, c0, c1, c2, c3, c4 int32
	var bk, c5, c6, p, A, c7, c8, c9, da, db, dc, dd, ab, de, df, bl int32
	var dg, ac, dh, bm, di, dj, aD, dk, bn, dl, dm, bo, dn, do, dp, dq int32
	var dr, ds, dt, du, aE, aF, dv, dw, dx, dy, dz, dA, bp, dB, dC, dD int32
	var dE, dF, q, r, s, t, u, v, w, dG, dH, dI, dJ, dK, dL, f int32
	var dM, dN, dO int32
	n = 0
	bq = m.G1
	if bq == 2 {
		goto l
	}
	c = l0
	d = l1
	I = l2
	J = l3
	i = l4
	K = l5
	aG = n
	aH = n
	aI = n
	aJ = n
	aK = n
	ad = n
m:
	bH = m.G1
	if bH == 2 {
		goto n
	}
	k = n
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	ah = aG
	C = aH
	L = aI
	g = aJ
	ai = aK
q:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(k == aN) != 0 {
		goto r
	}
	j = ad
s:
	bU = m.G1
	if bU != 0 {
		goto t
	}
	N = base.B2i32(j == 0)
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	aj = N
	P = C
w:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
	h = P
y:
	bZ = m.G1
	if bZ != 0 {
		goto z
	}
	Q = base.B2i32(h == 0)
A:
	b0 = m.G1
	if b0 == 0 {
		goto B
	}
	al = Q
C:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	E = al
E:
	cH = m.G1
	if cH == 0 {
		goto F
	}
	a3 = E
G:
	l = a3
b:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
	y = c
I:
	cM = m.G1
	if cM == 0 {
		goto J
	}
	z = y
	G = l
f:
	cO = m.G1
	if cO == 0 {
		goto K
	}
	at = i
L:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(k == 4) != 0 {
		goto M
	}
	bb = at
N:
	au = z
	av = d
	Y = bb
	aw = G
	ax = h
g:
	cT = m.G1
	if cT == 0 {
		goto O
	}
	Z = au
	aa = av
	ay = Y
	az = aw
	aA = ax
P:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(k == 5) != 0 {
		goto Q
	}
R:
	cW = m.G1
	if cW == 0 {
		goto S
	}
	bc = Z
	bd = aa
	be = ay
	bf = az
	bg = aA
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	bi = bc
	bj = bd
V:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(k == 6) != 0 {
		goto W
	}
X:
	dF = m.G1
	if dF == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 48
	bu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(e)))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	by = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bv
	d = bG
	I = bw
	J = bx
	i = by
	K = bz
	aG = bA
	aH = bB
	aI = bC
	aJ = bD
	aK = bE
	ad = bF
	goto m
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = w
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = v
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 48
	m.StepsLeft = b
	return 0
n:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	k = bN
	goto o
p:
	bP = m.G0
	ae = bP - 16
	m.G0 = ae
	af = 0
	aL = base.B2i32(c == af) | base.B2i32(c&3 != af)
	if aL == af {
		goto Z
	}
	switch c {
	case 0:
		B = 18725124
		goto c
	default:
	case 2:
		goto aa
	case 6:
		goto ab
	}
	if c&1 != 0 {
		goto ac
	}
	aM = 18726620
ad:
	B = aM
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = ag
	ah = ag
	C = aL
	L = bQ
	g = ag
	ai = ae
	goto q
Z:
	B = c + 4
	goto c
ab:
	B = 18725120
	goto c
aa:
	B = 18725116
	goto c
ac:
	aM = 18725052
	goto ad
r:
	aO = 1
	m.StepsLeft = b - 1
	bS = Fn8732(m, g, L, c, d, aO)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aO {
		q = c
		r = d
		s = i
		t = ah
		u = C
		v = ad
		w = 0
		goto a
	}
	j = bS
	goto s
t:
	N = ah
	goto u
v:
	if N != 0 {
		au = c
		av = d
		Y = i
		aw = N
		ax = C
		goto g
	}
	if C == 0 {
		goto ae
	}
	switch c {
	case 0:
		D = 18725124
		goto d
	default:
	case 2:
		goto af
	case 6:
		goto ag
	}
	if c&1 != 0 {
		goto ah
	}
	aP = 18726620
ai:
	D = aP
d:
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = base.B2i32(O == 0)
	if O == 0 {
		Z = c
		aa = d
		ay = i
		az = aQ
		aA = O
		goto P
	}
	aj = aQ
	P = O
	goto w
ae:
	D = c + 4
	goto d
ag:
	D = 18725120
	goto d
af:
	D = 18725116
	goto d
ah:
	aP = 18725052
	goto ai
x:
	m.StepsLeft = b - 1
	bX = Fn8618(m, P, d, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bY = m.G1
	if bY == aR {
		q = c
		r = d
		s = i
		t = aj
		u = P
		v = j
		w = aR
		goto a
	}
	h = bX
	goto y
z:
	Q = aj
	goto A
B:
	if Q != 0 {
		l = Q
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if ak == 0 {
		l = ak
		goto b
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	R = b1&15 - 7
	switch R {
	case 0:
		l = R
		goto b
	default:
		z = c
		G = R
		goto f
	case 4:
	}
	al = R
	goto C
D:
	am = 0
	aS = 2
	b3 = m.G1
	if b3 == aS {
		goto aj
	}
	x = h
	T = aS
	aT = am
	aU = am
ak:
	cc = m.G1
	if cc == 2 {
		goto al
	}
	an = am
am:
	cj = m.G1
	if cj == 0 {
		goto an
	}
	V = aT
	W = aU
ao:
	cm = m.G1
	aV = 0
	if base.B2i32(cm == aV)|base.B2i32(an == aV) != 0 {
		goto ap
	}
	o = T
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	ao = x
	ap = W
as:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(an == 1) != 0 {
		goto at
	}
	aX = o
au:
	aq = aX
h:
	cw = m.G1
	if cw == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cG = m.G1
	if cG == 1 {
		q = c
		r = d
		s = i
		t = al
		u = h
		v = j
		w = 2
		goto a
	}
	E = a2
	goto E
aj:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 16
	b7 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(S)))
	b9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	x = cb
	T = b8
	aT = b9
	aU = ca
	goto ak
j:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = a1
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = a0
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 16
	a2 = 0
	goto i
al:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	an = ci
	goto am
an:
	ck = m.G0
	U = ck - 16
	m.G0 = U
	cl = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = cl
	V = U
	W = U + 12
	goto ao
ap:
	m.StepsLeft = b - 1
	cn = Fn8716(m, T, x, W)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		aY = x
		aZ = T
		a0 = W
		a1 = 0
		goto j
	}
	o = cn
	goto aq
ar:
	if o == 0 {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cq != 0 {
		aq = o
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(x+12)))
	ao = cs
	ap = cr
	goto as
aw:
	aq = 0
	goto h
at:
	m.StepsLeft = b - 1
	cu = Fn8629(m, o, ao, ap)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cv = m.G1
	if cv == aW {
		aY = ao
		aZ = o
		a0 = ap
		a1 = aW
		goto j
	}
	aX = cu
	goto au
av:
	m.G0 = V + 16
	a2 = aq
	goto i
F:
	if E == 0 {
		l = E
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if F == 0 {
		l = F
		goto b
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cI&15 != 7 {
		z = c
		G = F
		goto f
	}
	a3 = F
	goto G
H:
	m.StepsLeft = b - 1
	cK = Fn8760(m, g, L, c, d, I, J, j, i, K)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = c
		r = d
		s = i
		t = l
		u = h
		v = j
		w = 3
		goto a
	}
	y = cK
	goto I
J:
	cN = base.B2i32(y == 10)
	if y == 10 {
		goto ax
	}
	a4 = y
ay:
	au = y
	av = cN
	Y = a4
	aw = l
	ax = h
	goto g
ax:
	a4 = i
	goto ay
K:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	a5 = cP & 2
	if a5 == 0 {
		goto az
	}
	ba = a5
aA:
	at = ba
	goto L
az:
	a6 = g + 104
	m.StepsLeft = b - 1
	Fn8091(m, a6)
	a = m.M
	b = m.StepsLeft
	ar = *(*int32)(unsafe.Add(a, uint32(a6)))
	as = *(*int32)(unsafe.Add(a, uint32(g+100)))
	if uint32(ar) < uint32(as) {
		goto aB
	}
	a7 = (ar-as)>>2 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(g+108)))
	a9 = int32(uint32(a8) >> 2)
	if a9 == 0 {
		goto aD
	}
	if uint32(a8) < 8196 {
		goto aE
	}
	H = base.B2i32(uint32(a9-2048) < uint32(a7))
k:
	if H != 0 {
		bc = z
		bd = d
		be = H
		bf = G
		bg = h
		goto T
	}
	ba = H
	goto aA
aB:
	a7 = (as - ar) >> 2
	goto aC
aD:
	H = 0
	goto k
aE:
	H = 1
	goto k
M:
	m.StepsLeft = b - 1
	cR = Fn8643(m, g, z, d, I, J, h, K)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		q = z
		r = d
		s = at
		t = G
		u = h
		v = j
		w = 4
		goto a
	}
	bb = cR
	goto N
O:
	m.G0 = ai + 16
	m.StepsLeft = b
	return Y
Q:
	m.StepsLeft = b - 1
	Fn8761(m, Z, aa)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = Z
		r = aa
		s = ay
		t = az
		u = aA
		v = j
		w = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	aB = g + 84
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	bh = cY | 2
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bh)
	bi = aB
	bj = bh
	goto V
W:
	aC = 0
	c0 = m.G1
	if c0 == 2 {
		goto aF
	}
	p = g
	A = aC
aG:
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	ab = aC
aI:
	de = m.G1
	if de == 0 {
		goto aJ
	}
	bl = aC
aK:
	dg = m.G1
	if dg == 0 {
		goto aL
	}
	ac = A
aM:
	dh = m.G1
	bm = 0
	if base.B2i32(dh == bm)|base.B2i32(ab == bm) != 0 {
		goto aN
	}
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	aD = ac
aQ:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(ab == 1) != 0 {
		goto aR
	}
aS:
	dm = m.G1
	if dm == 0 {
		goto aT
	}
	bo = aD
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
aW:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(ab == 2) != 0 {
		goto aX
	}
aY:
	du = m.G1
	if du == 0 {
		goto aZ
	}
a0:
	dE = m.G1
	if dE == 1 {
		q = bi
		r = bj
		s = be
		t = bf
		u = bg
		v = j
		w = 6
		goto a
	}
	goto X
aF:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	c6 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	p = c5
	A = c6
	goto aG
e:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aF
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = p
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aE
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 8
	goto a0
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	ab = dd
	goto aI
aJ:
	m.StepsLeft = b - 1
	df = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	bl = df
	goto aK
aL:
	if bl != 0 {
		aD = A
		goto aQ
	}
	if 2 <= uint32(A) {
		bo = A
		goto aU
	}
	ac = A ^ 1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn8597(m, p, ac)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aE = ac
		aF = 0
		goto e
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	Fn4013(m, 16939024, 0)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dl = m.G1
	if dl == bn {
		aE = aD
		aF = bn
		goto e
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	do = 2
	*(*uint8)(unsafe.Add(a, uint32(p+84))) = uint8(do)
	dp = *(*int32)(unsafe.Add(a, uint32(p+28)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq+216)))
	*(*int32)(unsafe.Add(a, uint32(p+76))) = dr
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4142(m, p, 6)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		aE = bo
		aF = 2
		goto e
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cU = *(*int32)(unsafe.Add(a, _consts[92]))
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
	Fn4103(m, W)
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
	Fn3401(m, X)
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
	Fn3996(m, Y, bx)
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
	dA = *(*int32)(unsafe.Add(a, _consts[32]))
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
	bE = *(*int32)(unsafe.Add(a, _consts[57]))
	bF = *(*int32)(unsafe.Add(a, _consts[32]))
	if bF != 0 {
		ad = bF
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[32]))
	if bN != 0 {
		aO = bN
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, _consts[16]))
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
	Fn9086(m, aP, af, ac)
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
	eg = Fn8684(m, c, e, g, B, ai, ah, bV, bV, y)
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
	ej = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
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
	H = 16997743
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
	eJ = Fn8728(m)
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
	eN = Fn8830(m, ap)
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
	eS = Fn4000(m, 0, aq, ar, H, C)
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
	eY = Fn8712(m, aU, aV, b4, aW)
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
	K = 16997743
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
	fx = Fn8728(m)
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
	fB = Fn8830(m, aw)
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
	fG = Fn4000(m, 0, ax, ay, K, D)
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
	fM = Fn8712(m, a5, a6, cc, a7)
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
	gq = Fn8439(m, aD)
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
	gu = Fn7947(m, gt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn4004(m, 3, 16806055, E)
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
	gL = *(*int32)(unsafe.Add(a, _consts[57]))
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
	Fn8191(m, i)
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
	gS = Fn7945(m, e)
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
	gW = Fn8686(m, bk, bm, bl)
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
func Fn9240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8))+uint32(_consts[93]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(W)%32))&31|bo<<5)+uint32(_consts[94]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|bp<<(uint(W)%32))+uint32(_consts[95]))))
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16831921
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16908904
	*(*int32)(unsafe.Add(a, uint32(i))) = 16983047
	x = i
	goto ae
af:
	m.StepsLeft = c - 1
	bJ = Fn9809(m, 18694048, 17011899, x)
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[96]))))
	if B != 0 {
		goto aD
	}
	p = C & int32(base.Ui32(int32(255))>>(uint(an)%32))
aE:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+B<<4)+uint32(_consts[97]))))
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
	Fn9753(m, 16951989, 16908904, 335, 16789062)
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
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>8))+uint32(_consts[93]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(as)%32))&31|cj<<5)+uint32(_consts[94]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j&7|ck<<(uint(as)%32))+uint32(_consts[95]))))
	au = 4
	q = base.B2i32(uint32(int32(uint32(at&240)>>(uint(au)%32))) <= uint32(z)) & int32(uint32(at&au)>>2)
	goto f
E:
	m.StepsLeft = c
	return e
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = Fn9462(m, e, o, ab)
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
	Fn9227(m, v, w, x, u, 295)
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
	bw = Fn9182(m, A, 32, 4)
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
func Fn9469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = Fn9462(m, e, o, ab)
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
	Fn9227(m, v, w, x, u, 295)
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
	bw = Fn9182(m, A, 32, 4)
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
func Fn9472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9753(m, 16864301, 16908837, 310, 16793404)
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
	Fn9231(m, I, G, K, J, 213, H)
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
	cj = Fn9182(m, N, 24, 4)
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
func Fn9578(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9192(m, n, I, p)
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
	aS = Fn9322(m, h, 114, ae-3)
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
	aT = Fn9322(m, ag, 114, af-3-ag)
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
	aX = Fn9322(m, ah, 32, aW)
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
	aZ = Fn9322(m, x, 32, ah+aW-x)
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
func Fn9722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[14])) = f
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
	Fn9861(m, i, 1000000000, bf, w, bf)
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
	Fn9861(m, j, 1000000000, bz, r, bz)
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
func Fn9737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bt = Fn9729(m, l, o, 18890516, 18890520, as)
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
	bx = *(*int32)(unsafe.Add(a, _consts[98]))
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
	A = 18890516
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
	bU = Fn9729(m, y, z, A, D, ax)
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
	bY = Fn9749(m, y, z, A)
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
		cd = *(*int32)(unsafe.Add(a, _consts[99]))
		F = cd
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = 44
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
	*(*int32)(unsafe.Add(a, _consts[14])) = aj
	a3 = -1
	goto as
E:
	m.G0 = n + 16
	m.StepsLeft = b
	return a6
}
