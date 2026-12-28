package p108

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p98"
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
	ci = Fn6044(m, k, ad)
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
	co = Fn6044(m, h, ag)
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
	ct = Fn6044(m, c, aj)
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
	cy = Fn5870(m, h)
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
	cD = Fn5870(m, c)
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
	Fn4005(m, d, 16798824)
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
	eA = Fn3269(m, d)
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
	eB = Fn6084(m, d)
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
	Fn4005(m, d, 16798824)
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
	dd = Fn6063(m, d, by, 16798824, 3505)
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
	U = 16898402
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
	dM = Fn8697(m)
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
	dQ = Fn8798(m, aq)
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
	dV = Fn3969(m, 0, ar, as, U, L)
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
	d1 = Fn8681(m, aU, aV, bI, aW)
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
	Fn8570(m, aG, 3, 4)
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
func Fn346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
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
	a9 = Fn8594(m, i, 60, al, I)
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
	aa = 18701352
ab:
	bT = *(*float64)(unsafe.Add(a, uint32(aa)))
	J = aa
	p = bT
	goto b
aa:
	aa = 18701344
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
	bf = Fn384(m, g, q, D, h, E, l, f+28, r)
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
	Fn348(m, K, j, F)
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
	bp = Fn8594(m, c, L, aw, f)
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
	Fn344(m, i, W, Q, k)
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
	Fn344(m, i, X, S, k)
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
	bE = Fn384(m, bD, ae, D, X, E, af, F, r)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 16780518
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = bt
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16977599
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
	aL = Fn9833(m, G)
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
	aK = Fn9836(m, p, G)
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
	ba = Fn9833(m, W)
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
	a9 = Fn9836(m, r, W)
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
func Fn1317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cn, co, cp, cq, cr, g, cs, ct, cu, cv, cw, cx, cy, cz, q int32
	var P, Q, a3, R, am, an, S, cA, cB, cC, cD, cE, cF, cG, i, cH int32
	var cI, a4, c, cJ, a5, T, cK, cL, cM, cN, cO, ao, cP, cQ, cR, d int32
	var F, a6, cS, cT, cU, cV, cW, cX, cY, G, cZ, r, c0, c1, a7, a8 int32
	var a9, s, t, c2, ap, ba, c3, bb, c4, c5, c6, bc, c7, H, bd, I int32
	var J, c8, be, c9, da, bf, aq, ar, db, dc, U, dd, de, df, bg, bh int32
	var bi, dg, dh, as, di, dj, dk, V, W, X, Y, dl, dm, dn, do, dp int32
	var dq, at, dr, ds, dt, bj, du, e, dv, Z, dw, bk, bl, bm, j, bn int32
	var au, k, l, dx, av, n, aa, dy, bo, bp, bq, aw, ax, dz, ay, dA int32
	var dB, dC, dD, dE, az, dF, dG, dH, f, br, aA, dI, dJ, dK, dL, dM int32
	var dN, dO, aB, dP, dQ, bs, bt, dR, aC, aD, dS, bu, aE, dT, dU, o int32
	var dV, aF, dW, dX, dY, dZ, bv, d0, bw, bx, d1, by, bz, bA, d2, d3 int32
	var d4, d5, d6, d7, aG, d8, d9, ea, aH, bB, eb, aI, ec, aJ, bC, ed int32
	var bD, K, ab, ee, bE, ac, bF, u, aK, aL, ef, bG, eg, eh, ei, ej int32
	var ek, bH, el, em, ad, bI, en, aM, eo, ep, eq, er, es, et, eu, ev int32
	var bJ, ew, ex, aN, ey, bK, ez, eA, aO, eB, eC, eD, eE, eF, eG, bL int32
	var eH, eI, eJ, bM, eK, ae, eL, eM, af, eN, eO, eP, eQ, eR, eS, aP int32
	var eT, eU, eV, ag, aQ, aR, eW, eX, eY, eZ, e0, e1, e2, e3, bN, bO int32
	var e4, e5, bP, e6, e7, e8, e9, fa, fb, fc, aS, fd, fe, ff, bQ, fg int32
	var aT, fh, v, aU, aV, fi, bR, fj, bS, bT, fk, bU, fl, ah, L, ai int32
	var N, fm, fn, fo, fp, fq, bV, bW, bX, aW, aj, bY, bZ, aX, O, aY int32
	var fr, b0, b1, b2, b3, b4, b5, aZ, b6, b7, fs, a0, b8, b9, ca, a1 int32
	var cb, ft, cc, fu, fv, fw, fx, fy, cd, fz, fA, ak, ce, fB, fC, fD int32
	var fE, fF, fG, fH, cf, fI, fJ, al, fK, cg, a2, fL, fM, w, fN, ch int32
	var fO, ci, fP, fQ, fR, fS, fT, fU, cj, fV, fW, fX, ck, fY, cl, cm int32
	var fZ, x, y, z, A, B, C, D, E, f0, f1, f2, f3, f4, f5, h int32
	var f6, f7, f8 int32
	p = 0
	cn = m.G1
	if cn == 2 {
		goto o
	}
	q = l0
	P = l1
	Q = l2
	a3 = p
	R = p
	am = p
	an = p
	S = p
p:
	cA = m.G1
	if cA == 2 {
		goto q
	}
	i = p
r:
	cH = m.G1
	if cH == 0 {
		goto s
	}
	c = a3
t:
	cJ = m.G1
	a5 = 0
	if base.B2i32(cJ == a5)|base.B2i32(i == a5) != 0 {
		goto u
	}
	e = an
v:
	dv = m.G1
	if dv != 0 {
		goto w
	}
	Z = base.B2i32(0 < q)
x:
	dw = m.G1
	if dw == 0 {
		goto y
	}
	bk = am
	bl = S
z:
	bm = q
	j = P
	bn = Z
	au = R
	k = bk
	l = bl
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = m.G1
	if dx == 0 {
		goto B
	}
	n = bm
	aa = bn
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	ax = aa
E:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(i == 1) != 0 {
		goto F
	}
	aI = n
G:
	ec = m.G1
	if ec == 0 {
		goto H
	}
I:
	aJ = aI
	bC = ax
J:
	ed = m.G1
	if ed == 0 {
		goto K
	}
	K = bC
	ab = au
L:
	ee = m.G1
	if ee == 0 {
		goto M
	}
	u = aJ
	aK = K
	aL = ab
N:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(i == 2) != 0 {
		goto O
	}
	ae = aK
P:
	eL = m.G1
	if eL == 0 {
		goto Q
	}
	af = aL
R:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	aT = u
T:
	fh = m.G1
	if fh == 0 {
		goto U
	}
V:
	v = aT
	aU = ae
	aV = af
f:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	ah = v
	L = j
	ai = aU
	N = aV
X:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(i == 4) != 0 {
		goto Y
	}
Z:
	fo = m.G1
	if fo == 0 {
		goto aa
	}
	bZ = ah
	aX = ai
	O = k
	aY = l
ab:
	fr = m.G1
	if fr == 0 {
		goto ac
	}
	b1 = bZ
ad:
	b2 = b1
	b3 = L
	b4 = aX
	b5 = N
	aZ = O
	b6 = aY
ae:
	b7 = 1
	fs = m.G1
	if fs == 0 {
		cm = aZ<<(uint(b7)%32) | b7
		goto af
	}
	a0 = b2
	b8 = b3
	b9 = b4
	ca = b5
	a1 = aZ
	cb = b6
ag:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(i == 5) != 0 {
		goto ah
	}
	cl = a0
ai:
	cm = cl
af:
	fZ = m.G1
	if fZ == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 32
	cr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = cs
	P = cz
	Q = ct
	a3 = cu
	R = cv
	am = cw
	an = cx
	S = cy
	goto p
a:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = E
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 32
	m.StepsLeft = b
	return 0
q:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	i = cG
	goto r
s:
	cI = m.G0
	a4 = cI - 16
	m.G0 = a4
	c = a4
	goto t
u:
	T = 0
	cK = m.G1
	if cK == 2 {
		goto ak
	}
	d = Q
	F = T
	a6 = T
al:
	cS = m.G1
	if cS == 2 {
		goto am
	}
	G = T
an:
	cZ = m.G1
	if cZ != 0 {
		goto ao
	}
	r = base.B2i32(d == 0)
ap:
	c0 = m.G1
	if c0 == 0 {
		goto aq
	}
	a9 = T
	s = F
	t = r
ar:
	c2 = m.G1
	if c2 == 0 {
		goto as
	}
at:
	c3 = m.G1
	bb = 0
	if base.B2i32(c3 == bb)|base.B2i32(G == bb) != 0 {
		goto au
	}
av:
	c5 = m.G1
	if c5 == 0 {
		goto aw
	}
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
	I = s
	J = t
c:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(G == 1) != 0 {
		goto az
	}
aA:
	da = m.G1
	if da == 0 {
		goto aB
	}
	bf = d
	aq = I
	ar = J
aC:
	db = m.G1
	if db == 0 {
		goto aD
	}
	U = bf
aE:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(G == 2) != 0 {
		goto aF
	}
aG:
	df = m.G1
	if df == 0 {
		goto aH
	}
	bg = U
	bh = aq
	bi = ar
aI:
	dg = m.G1
	if dg == 0 {
		goto aJ
	}
	as = bg
aK:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(G == 3) != 0 {
		goto aL
	}
aM:
	dk = m.G1
	if dk == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	du = m.G1
	if du == 1 {
		x = q
		y = P
		z = Q
		A = R
		B = am
		C = an
		D = S
		E = 0
		goto a
	}
	e = bj
	goto v
ak:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 12
	cO = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	cQ = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	d = cP
	F = cR
	a6 = cQ
	goto al
b:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = Y
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(at))) = V
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = W
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bj = 0
	goto g
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	G = cY
	goto an
ao:
	r = a6
	goto ap
aq:
	if r != 0 {
		I = F
		J = r
		goto c
	}
	if d&3 != 0 {
		I = F
		J = r
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c1&31 != 12 {
		I = F
		J = r
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = a7 & -2
	a9 = a8
	s = a7
	t = a8
	goto ar
as:
	ap = a9
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 17922672 {
		goto ax
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	if ba != 0 {
		ap = ba
		goto aO
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn3988(m, t, 17922672)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		V = d
		W = s
		X = t
		Y = 0
		goto b
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	bc = d + 20
	if s&1 == 0 {
		goto aP
	}
	H = bc
aQ:
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if bd&1 == 0 {
		bf = H
		aq = s
		ar = t
		goto aC
	}
	if bd&64 != 0 {
		bg = H
		bh = s
		bi = t
		goto aI
	}
	bj = H
	goto g
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	H = c7
	goto aQ
az:
	m.StepsLeft = b - 1
	Fn3989(m, d, 16878750)
	a = m.M
	b = m.StepsLeft
	be = 1
	c9 = m.G1
	if c9 == be {
		V = d
		W = I
		X = J
		Y = be
		goto b
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	dc = *(*int32)(unsafe.Add(a, _consts[6]))
	U = dc
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3962(m, U, 16847991, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		V = U
		W = aq
		X = ar
		Y = 2
		goto b
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dh = *(*int32)(unsafe.Add(a, _consts[7]))
	as = dh
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3962(m, as, 16802482, 0)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		V = as
		W = bh
		X = bi
		Y = 3
		goto b
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Z = Q
	goto x
y:
	if Z != 0 {
		bk = 0
		bl = q + 1
		goto z
	}
	b2 = q
	b3 = P
	b4 = Z
	b5 = R
	aZ = 0
	b6 = S
	goto ae
B:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	n = av
	aa = base.B2i32(av == 0)
	goto C
D:
	if aa != 0 {
		aw = aa
		goto h
	}
	bo = n & 3
	if bo != 0 {
		aw = bo
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	bq = base.B2i32(bp&31 == 5)
	if bp&31 == 5 {
		aJ = n
		bC = bq
		goto J
	}
	aw = bq
h:
	ax = aw
	goto E
F:
	ay = 0
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	f = n
	br = ay
	aA = ay
aS:
	dI = m.G1
	if dI == 2 {
		goto aT
	}
	aB = ay
aU:
	dP = m.G1
	if dP == 0 {
		goto aV
	}
	aD = br
aW:
	dS = m.G1
	bu = 0
	if base.B2i32(dS == bu)|base.B2i32(aB == bu) != 0 {
		goto aX
	}
	o = aD
aY:
	dV = m.G1
	if dV != 0 {
		goto aZ
	}
	aF = base.B2i32(o == 0)
a0:
	dW = m.G1
	if dW == 0 {
		goto a1
	}
a2:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aB == 1) != 0 {
		goto a3
	}
	bw = o
a4:
	bx = bw
a5:
	d1 = m.G1
	if d1 == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bB = 1
	eb = m.G1
	if eb == bB {
		x = n
		y = j
		z = ax
		A = au
		B = k
		C = e
		D = l
		E = bB
		goto a
	}
	aI = aH
	goto G
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	dG = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f = dF
	br = dH
	aA = dG
	goto aS
i:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bA
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = f
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bz
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 12
	aH = 0
	goto d
aT:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	aB = dO
	goto aU
aV:
	dQ = base.B2i32(f == 0)
	if f == 0 {
		aC = dQ
		goto e
	}
	bs = f & 3
	if bs != 0 {
		aC = bs
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	dR = base.B2i32(bt&31 != 5)
	if bt&31 != 5 {
		aC = dR
		goto e
	}
	aH = f
	goto d
e:
	aD = aC
	goto aW
aX:
	aE = 0
	m.StepsLeft = b - 1
	dT = Fn8594(m, f, 3473, aE, aE)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		by = aD
		bz = aA
		bA = aE
		goto i
	}
	o = dT
	goto aY
aZ:
	aF = aA
	goto a0
a1:
	if aF != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)))
	if dX&31 == 5 {
		bx = o
		goto a5
	}
j:
	goto a2
a3:
	m.StepsLeft = b - 1
	dZ = Fn6041(m, f)
	a = m.M
	b = m.StepsLeft
	bv = 1
	d0 = m.G1
	if d0 == bv {
		by = o
		bz = aF
		bA = bv
		goto i
	}
	bw = dZ
	goto a4
a6:
	aH = bx
	goto d
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	goto I
K:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+136))
	K = bD
	ab = base.B2i32(bD == 0)
	goto L
M:
	if ab != 0 {
		v = aJ
		aU = K
		aV = ab
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	bF = base.B2i32(ac == K)
	if ac == K {
		v = bE
		aU = bF
		aV = ac
		goto f
	}
	u = bE
	aK = bF
	aL = ac
	goto N
O:
	bG = 0
	eg = m.G1
	if eg == 2 {
		goto a7
	}
	ad = u
	bI = bG
a8:
	en = m.G1
	if en != 0 {
		goto a9
	}
	aM = 0
ba:
	eo = m.G1
	ep = m.G1
	if ep == 2 {
		goto bb
	}
	bJ = bG
bc:
	if base.B2i32(eo == 0)|base.B2i32(bJ == 0) != 0 {
		goto bd
	}
	aN = ad
be:
	ey = m.G1
	if ey == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eK = m.G1
	if eK == 1 {
		x = u
		y = j
		z = aK
		A = aL
		B = k
		C = e
		D = l
		E = 2
		goto a
	}
	ae = bM
	goto P
bg:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ad
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aM
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 8
	bM = 0
	goto k
a7:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 8
	ek = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(bH)))
	em = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ad = el
	bI = em
	goto a8
a9:
	aM = bI
	goto ba
bb:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bJ = ev
	goto bc
bd:
	m.StepsLeft = b - 1
	ew = Fn3537(m, ad)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		goto bg
	}
	aN = ew
	goto be
bf:
	if aN < 0 {
		aO = aM
		goto l
	}
	bK = aN & 16777215
	ez = *(*int32)(unsafe.Add(a, _consts[9]))
	if ez <= bK {
		aO = 0
		goto l
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bK<<4)+uint32(_consts[10])))
	aO = eA
l:
	bM = aO
	goto k
Q:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+136))
	af = eM
	goto R
S:
	eO = m.G1
	if eO == 2 {
		goto bh
	}
	ag = u
	aQ = ae
	aR = af
bi:
	eW = m.G1
	eX = m.G1
	if eX == 2 {
		goto bj
	}
	bN = 0
bk:
	if base.B2i32(eW == 0)|base.B2i32(bN == 0) != 0 {
		goto bl
	}
	bP = ag
bm:
	e6 = m.G1
	if e6 == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fg = m.G1
	if fg == 1 {
		x = u
		y = j
		z = ae
		A = af
		B = k
		C = e
		D = l
		E = 3
		goto a
	}
	aT = bQ
	goto T
bh:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aP)))
	eU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ag = eT
	aQ = eU
	aR = eV
	goto bi
bo:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bO
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ag
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 12
	bQ = 0
	goto m
bj:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bN = e3
	goto bk
bl:
	bO = 0
	m.StepsLeft = b - 1
	e4 = Fn7525(m, ag, aQ, aR, bO, 2)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		goto bo
	}
	bP = e4
	goto bm
bn:
	bQ = bP
	goto m
U:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	goto V
W:
	bR = v + 16
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	bS = 0
	bT = base.B2i32(fj&32 == bS)
	if bT == bS {
		goto bp
	}
	bU = bR
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ah = fl
	L = j + 4
	ai = bU
	N = bT
	goto X
bp:
	fk = *(*int32)(unsafe.Add(a, uint32(bR)))
	bU = fk
	goto bq
Y:
	m.StepsLeft = b - 1
	Fn1367(m, e, ai, ah)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		x = ah
		y = L
		z = ai
		A = N
		B = k
		C = e
		D = l
		E = 4
		goto a
	}
	goto Z
aa:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+12))
	bV = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = fq + k
	aW = 1
	aj = l - aW
	bY = base.B2i32(uint32(aW) < uint32(aj))
	if uint32(aW) < uint32(aj) {
		bm = bY
		j = L
		bn = bW
		au = N
		k = bX
		l = aj
		goto A
	}
	bZ = bY
	aX = bW
	O = bX
	aY = aj
	goto ab
ac:
	b0 = base.B2i32(1073741823 < uint32(O))
	if 1073741823 < uint32(O) {
		a0 = b0
		b8 = L
		b9 = aX
		ca = N
		a1 = O
		cb = aY
		goto ag
	}
	b1 = b0
	goto ad
ah:
	cc = 0
	fu = m.G1
	if fu == 2 {
		goto br
	}
	ak = a1
	ce = cc
bs:
	fB = m.G1
	if fB == 2 {
		goto bt
	}
	cf = cc
bu:
	fI = m.G1
	if fI == 0 {
		goto bv
	}
	al = ce
bw:
	fK = m.G1
	cg = 0
	if base.B2i32(fK == cg)|base.B2i32(cf == cg) != 0 {
		goto bx
	}
	w = al
by:
	fN = m.G1
	if fN == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		x = a0
		y = b8
		z = b9
		A = ca
		B = a1
		C = e
		D = cb
		E = 5
		goto a
	}
	cl = ck
	goto ai
br:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 8
	fy = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(cd)))
	fA = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	ak = fz
	ce = fA
	goto bs
bA:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = 0
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ak
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = al
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	ck = 0
	goto n
bt:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cf = fH
	goto bu
bv:
	fJ = *(*int32)(unsafe.Add(a, _consts[11]))
	al = fJ
	goto bw
bx:
	a2 = 1
	m.StepsLeft = b - 1
	fL = Fn3221(m, al, a2, a2)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == a2 {
		goto bA
	}
	w = fL
	goto by
bz:
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if ch&16384 != 0 {
		goto bB
	}
	fO = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = ak
	ci = 1
bC:
	*(*int32)(unsafe.Add(a, uint32(w+12))) = ci
	ck = w
	goto n
bB:
	*(*int32)(unsafe.Add(a, uint32(w))) = ch&-16744449 | 32768
	ci = ak
	goto bC
aj:
	m.G0 = c + 16
	m.StepsLeft = b
	return cm
}
func Fn1343(m *base.Module, l0 int32, l1 int32) {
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
	dZ = *(*int32)(unsafe.Add(a, uint32(bQ<<2)+uint32(_consts[12])))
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
	d1 = *(*int32)(unsafe.Add(a, _consts[14]))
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
	el = Fn9825(m, k)
	a = m.M
	b = m.StepsLeft
	l = bW
	aE = el
	goto a2
a3:
	m.StepsLeft = b - 1
	en = Fn7512(m, k, aE)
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
	er = Fn6056(m, aG, J, aC)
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
	Fn4103(m, aH, 6, 10)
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
	e9 = *(*int32)(unsafe.Add(a, _consts[15]))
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
	ft = Fn9825(m, n)
	a = m.M
	b = m.StepsLeft
	o = b8
	aL = ft
	goto bo
bp:
	m.StepsLeft = b - 1
	fv = Fn7512(m, n, aL)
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
	fz = Fn6056(m, aN, P, aJ)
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
	Fn4103(m, aO, 6, 10)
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
	gh = *(*int32)(unsafe.Add(a, _consts[16]))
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
	gC = Fn9825(m, p)
	a = m.M
	b = m.StepsLeft
	q = cj
	aS = gC
	goto bK
bL:
	m.StepsLeft = b - 1
	gE = Fn7512(m, p, aS)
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
	gI = Fn6056(m, aU, U, aQ)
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
	Fn4103(m, aV, 6, 10)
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
	hq = *(*int32)(unsafe.Add(a, _consts[17]))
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
	hK = Fn9825(m, r)
	a = m.M
	b = m.StepsLeft
	s = cu
	aZ = hK
	goto b6
b7:
	m.StepsLeft = b - 1
	hM = Fn7512(m, r, aZ)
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
	hQ = Fn6056(m, a1, Z, aX)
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
	Fn4103(m, a2, 6, 10)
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
	iz = *(*int32)(unsafe.Add(a, _consts[18]))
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
	iT = Fn9825(m, t)
	a = m.M
	b = m.StepsLeft
	u = cF
	a6 = iT
	goto cs
ct:
	m.StepsLeft = b - 1
	iV = Fn7512(m, t, a6)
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
	iZ = Fn6056(m, a8, ae, a4)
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
	Fn4103(m, a9, 6, 10)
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
	jH = *(*int32)(unsafe.Add(a, _consts[13]))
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
	j1 = Fn9825(m, v)
	a = m.M
	b = m.StepsLeft
	w = cQ
	bd = j1
	goto cO
cP:
	m.StepsLeft = b - 1
	j3 = Fn7512(m, v, bd)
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
	j7 = Fn6056(m, bf, aj, bb)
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
	Fn4103(m, bg, 6, 10)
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
	kP = *(*int32)(unsafe.Add(a, _consts[19]))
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
	k9 = Fn9825(m, x)
	a = m.M
	b = m.StepsLeft
	y = c1
	bk = k9
	goto da
db:
	m.StepsLeft = b - 1
	lb = Fn7512(m, x, bk)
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
	lf = Fn6056(m, bm, ao, bi)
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
	Fn4103(m, bn, 6, 10)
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
	mv = 18896756
	mw = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, _consts[20])) = 0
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
	bs = 17012021
dR:
	*(*int32)(unsafe.Add(a, uint32(A))) = bs
	bt = bs
	goto dI
dQ:
	bs = z
	goto dR
dJ:
	m.StepsLeft = b - 1
	Fn3982(m, 16950322, A)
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
	mC = Fn4061(m, B, bu)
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
	Fn4091(m, bw)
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
	m5 = *(*int32)(unsafe.Add(a, _consts[21]))
	C = m5
	goto aL
aM:
	at = 0
	m7 = m.G1
	if m7 == 2 {
		goto dS
	}
	by = 16818650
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
	nq = Fn7527(m, 120)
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
	Fn7414(m, i, bE, by, au)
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
	n0 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = n0
	aw = F + 8
	ax = F
	goto ec
ed:
	m.StepsLeft = b - 1
	n2 = Fn7575(m, aw)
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
	n6 = Fn6056(m, bJ, ay, bG)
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
	Fn4103(m, bM, 6, 10)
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
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aB, aC, aD, aE, aF, r, aG, aH, aI, aJ, aK, aL, Z, n, d int32
	var aa, ab, q, aM, aN, aO, aP, aQ, aR, aS, e, aT, aU, ac, ad, ae int32
	var aV, c, af, N, x, aW, aX, y, aY, ag, aZ, a0, o, a1, ah, O int32
	var ai, aj, a2, a3, z, a4, a5, ak, a6, v, a7, A, a8, a9, ba, bb int32
	var B, bc, bd, be, C, bf, al, am, P, Q, bg, D, bh, R, bi, bj int32
	var bk, bl, bm, S, bn, bo, bp, E, an, ao, bq, br, bs, bt, bu, bv int32
	var bw, ap, bx, by, F, T, G, bz, aq, ar, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, U, bJ, bK, bL, bM, bN, bO, p, f, as, bP, bQ, s int32
	var H, bR, at, bS, bT, V, bU, t, bV, bW, bX, au, av, bY, bZ, I int32
	var b0, b1, b2, J, b3, aw, ax, ay, W, b4, b5, K, b6, b7, b8, X int32
	var b9, L, ca, az, cb, aA, cc, cd, Y, ce, g, h, i, j, k, l int32
	var cf, cg, ch, ci, cj, ck, u, cl, cm, cn int32
	var co, cp, cq int64
	_ = bA
	w = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	Z = l0
	n = l1
	d = l2
	aa = w
	ab = w
	q = w
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	e = w
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	c = Z
	af = aa
j:
	N = af
	x = ab
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto k
	}
	y = N
l:
	aY = m.G1
	ag = 0
	if base.B2i32(aY == ag)|base.B2i32(e == ag) != 0 {
		goto m
	}
	o = y
n:
	a1 = m.G1
	if a1 == 0 {
		goto o
	}
	z = x
p:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto q
	}
	v = z
r:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
	A = o
t:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	ba = m.G1
	if ba == 0 {
		goto w
	}
	B = A
x:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(e == 3) != 0 {
		goto y
	}
	C = B
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	am = C
B:
	P = am
	Q = v
C:
	bg = m.G1
	if bg != 0 {
		goto D
	}
	D = c + 72
E:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	bN = m.G1
	if bN == 0 {
		goto H
	}
	p = D
	f = P
	as = Q
I:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	s = as
	H = q
K:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	V = H
M:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	t = V
O:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
	au = s
Q:
	av = au
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bY = m.G1
	if bY == 0 {
		goto S
	}
	I = av
T:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	J = I
V:
	b3 = m.G1
	if b3 == 0 {
		goto W
	}
	ay = J
X:
	W = ay
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	K = d
aa:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(e == 8) != 0 {
		goto ab
	}
	X = K
ac:
	b9 = m.G1
	if b9 == 0 {
		goto ad
	}
	aA = f
ae:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(e == 9) != 0 {
		goto af
	}
ag:
	Y = p
c:
	ce = m.G1
	if ce == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 24
	aF = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Z = aG
	n = aL
	d = aH
	aa = aI
	ab = aJ
	q = aK
	goto f
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = l
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = k
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	m.StepsLeft = b
	return 0
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto h
i:
	aU = m.G0
	ac = aU - 80
	m.G0 = ac
	ad = 0
	ae = base.B2i32(n == ad)
	if ae == ad {
		goto ai
	}
aj:
	aV = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(aV)
	c = ac
	af = ae
	goto j
ai:
	base.MemoryFill(m, d, int32(0), n)
	goto aj
k:
	aX = *(*int32)(unsafe.Add(a, _consts[24]))
	y = aX
	goto l
m:
	m.StepsLeft = b - 1
	aZ = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, 16847524, 67108864, 420)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		g = n
		h = d
		i = y
		j = x
		k = q
		l = 0
		goto a
	}
	o = aZ
	goto n
o:
	ah = 0
	O = base.B2i32(ah <= o)
	if O == ah {
		goto ak
	}
	a2 = base.B2i32(2 < uint32(o))
	if 2 < uint32(o) {
		p = n
		f = o
		as = a2
		goto I
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[25]))
	z = a3
	goto p
ak:
	ai = *(*int32)(unsafe.Add(a, _consts[20]))
	aj = base.B2i32(ai == 27)
	if ai == 27 {
		N = aj
		x = O
		goto b
	}
	P = aj
	Q = O
	goto C
q:
	m.StepsLeft = b - 1
	a5 = m.T0[z].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a6 = m.G1
	if a6 == ak {
		g = n
		h = d
		i = o
		j = z
		k = q
		l = ak
		goto a
	}
	v = a5
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16847524
	A = c - -64
	goto t
u:
	m.StepsLeft = b - 1
	Fn1651(m, 28, 16904680, A)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		g = n
		h = d
		i = A
		j = v
		k = q
		l = 2
		goto a
	}
	goto v
w:
	bb = *(*int32)(unsafe.Add(a, _consts[24]))
	B = bb
	goto x
y:
	m.StepsLeft = b - 1
	bd = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, 16848831, 67108864, 0)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		g = n
		h = d
		i = B
		j = v
		k = q
		l = 3
		goto a
	}
	C = bd
	goto z
A:
	al = base.B2i32(0 <= C)
	if 0 <= C {
		N = al
		x = v
		goto b
	}
	am = al
	goto B
D:
	D = n
	goto E
F:
	R = 0
	bi = m.G1
	if bi == 2 {
		goto al
	}
	E = D
	an = R
	ao = R
am:
	bq = m.G1
	if bq == 2 {
		goto an
	}
	ap = R
ao:
	bx = m.G1
	if bx == 0 {
		goto ap
	}
	T = an
	G = ao
aq:
	bz = m.G1
	aq = 0
	if base.B2i32(bz == aq)|base.B2i32(ap == aq) != 0 {
		goto ar
	}
as:
	bC = m.G1
	if bC == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		g = D
		h = d
		i = P
		j = Q
		k = q
		l = 4
		goto a
	}
	goto G
al:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(S)))
	bo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(S)+8))
	E = bn
	an = bp
	ao = bo
	goto am
au:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(U))) = E
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	goto d
an:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ap = bw
	goto ao
ap:
	by = m.G0
	F = by - 16
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = 0
	T = F + 8
	G = F
	goto aq
ar:
	ar = 0
	m.StepsLeft = b - 1
	bA = Fn9678(m, ar, 1000000000, T)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto au
	}
	goto as
at:
	co = *(*int64)(unsafe.Add(a, uint32(G)+8))
	cp = base.I64_div_u_s(co, int64(1000000000))
	if E != 0 {
		goto av
	}
aw:
	m.G0 = G + 16
	goto d
av:
	*(*int64)(unsafe.Add(a, uint32(E))) = cp
	goto aw
H:
	cq = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(d))) = cq
	bO = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO
	Y = 12
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	s = bQ
	H = c + 48
	goto K
L:
	at = 1
	m.StepsLeft = b - 1
	bS = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, at, H)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == at {
		g = p
		h = d
		i = f
		j = s
		k = H
		l = 5
		goto a
	}
	V = bS
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V | 1
	t = c + 32
	goto O
P:
	m.StepsLeft = b - 1
	bW = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, f, 2, t)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		g = p
		h = d
		i = f
		j = s
		k = t
		l = 6
		goto a
	}
	au = bW
	goto Q
S:
	bZ = *(*int32)(unsafe.Add(a, _consts[27]))
	I = bZ
	goto T
U:
	m.StepsLeft = b - 1
	b1 = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, d, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		g = p
		h = d
		i = f
		j = I
		k = t
		l = 7
		goto a
	}
	J = b1
	goto V
W:
	if 0 <= J {
		W = J
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, _consts[20]))
	ax = base.B2i32(aw == 27)
	if aw == 27 {
		av = ax
		goto R
	}
	ay = ax
	goto X
Z:
	b5 = *(*int32)(unsafe.Add(a, _consts[25]))
	K = b5
	goto aa
ab:
	m.StepsLeft = b - 1
	b7 = m.T0[K].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		g = p
		h = K
		i = f
		j = W
		k = t
		l = 8
		goto a
	}
	X = b7
	goto ac
ad:
	if X == 0 {
		Y = p
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[20]))
	ca = *(*int32)(unsafe.Add(a, _consts[28]))
	if ca != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = 18896836
ax:
	if uint32(L) <= 76 {
		goto ay
	}
	az = 0
az:
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(az<<1)+uint32(_consts[29]))))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = cb + 18658320
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17012021
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16871953
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 49066
	aA = L
	goto ae
ay:
	az = L
	goto az
af:
	m.StepsLeft = b - 1
	Fn1651(m, 4106, 16819247, c)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		g = p
		h = X
		i = aA
		j = W
		k = t
		l = 9
		goto a
	}
	goto ag
ah:
	m.G0 = c + 80
	m.StepsLeft = b
	return Y
}
func Fn1761(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, bz, bA, bB, bC, bD, e, bE, bF, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, b, i, aN, ay, aO, az, C, aP, D, E, bO, bP, bQ, bR, bS int32
	var bT, bU, t, bV, bW, aQ, aR, bX, u, F, v, bY, bZ, aS, b0, G int32
	var H, I, b1, aT, aA, b2, b3, J, b4, aU, aV, aW, aX, K, b5, aY int32
	var aZ, l, L, w, b6, b7, aB, b8, a0, a1, N, O, P, b9, ca, Q int32
	var R, cb, cc, a2, cd, a3, ce, cf, a4, aC, a5, cg, aD, aE, aF, aG int32
	var ch, x, d, a6, a7, a8, S, T, U, ci, a9, cj, V, W, g, ck int32
	var cl, ba, aH, cm, cn, bb, X, bc, bd, be, co, bf, cp, cq, cr, bg int32
	var cs, ct, Y, Z, n, o, p, cu, cv, cw, aa, cx, cy, cz, ab, cA int32
	var cB, ac, ad, cC, aI, cD, cE, cF, cG, cH, y, cI, cJ, cK, cL, cM int32
	var bh, z, aJ, bi, bj, cN, cO, cP, cQ, cR, cS, cT, bk, j, bl, bm int32
	var cU, bn, ae, q, cV, cW, bo, bp, aK, cX, bq, br, cY, cZ, r, c0 int32
	var bs, bt, af, ag, c1, bu, c2, c3, c4, c5, c6, c7, A, c8, c9, da int32
	var db, k, ah, ai, aj, ak, dc, bv, al, dd, am, an, ao, ap, aq, ar int32
	var as, at, au, de, df, dg, dh, di, dj, f, dk, dl, dm int32
	var dn, B, bw, do, aL, aM, av, bx, dp, by, s, dq, dr, aw, ax int64
	h = 0
	bz = m.G1
	if bz == 2 {
		goto g
	}
	b = l0
	i = l1
	aN = h
	ay = h
	aO = h
	az = h
	C = h
	aP = h
	D = h
	E = h
	B = 0
h:
	bO = m.G1
	if bO == 2 {
		goto i
	}
	t = h
j:
	bV = m.G1
	if bV == 0 {
		goto k
	}
	u = aN
	F = aO
	v = aP
l:
	bY = m.G1
	if bY == 0 {
		goto m
	}
	G = ay
	H = F
	I = az
n:
	b1 = m.G1
	aT = 0
	if base.B2i32(b1 == aT)|base.B2i32(t == aT) != 0 {
		goto o
	}
	J = u
p:
	b4 = m.G1
	if J != 0 {
		goto q
	}
	aU = 1
r:
	if aU == 0 {
		al = J
		goto b
	}
	aV = J
	aW = G
	aX = H
	K = I
s:
	b5 = m.G1
	if b5 == 0 {
		goto t
	}
	l = aV
	L = aW
	w = aX
u:
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	N = L
	O = w
	P = K
	aL = B
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	Q = l
	R = N
y:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(t == 1) != 0 {
		goto z
	}
	a3 = Q
A:
	ce = m.G1
	if ce == 0 {
		goto B
	}
	a4 = a3
C:
	aC = a4
	a5 = R
D:
	cg = m.G1
	if cg == 0 {
		goto E
	}
F:
	aD = aC
	aE = a5
	aF = O
	aG = P
	aM = aL
e:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	x = D
H:
	d = i
	a6 = aD
	a7 = aE
	a8 = aF
	S = aG
	T = C
	U = E
	av = aM
I:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ci = m.G1
	if ci == 0 {
		goto J
	}
	V = a6
	W = a7
	g = a8
K:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	Y = V
	Z = W
	n = S
	o = T
	p = U
	s = av
M:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto N
	}
	aa = Y
O:
	cx = m.G1
	if cx == 0 {
		goto P
	}
	ac = Z
	ad = n
Q:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(t == 3) != 0 {
		goto R
	}
S:
	k = aa
	ah = ac
	ai = ad
	aj = o
	ak = p
	aw = s
c:
	dc = m.G1
	if dc == 0 {
		goto T
	}
U:
	al = k
b:
	dd = m.G1
	if dd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 48
	bD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dn = *(*int64)(unsafe.Add(a, uint32(e)+36))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = bE
	i = bN
	aN = bF
	ay = bG
	aO = bH
	az = bI
	C = bJ
	aP = bK
	D = bL
	E = bM
	B = dn
	goto h
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = au
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = as
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = at
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 48
	m.StepsLeft = c
	return 0
i:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	t = bU
	goto j
k:
	bW = m.G0
	aQ = bW - 16
	m.G0 = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aR)))
	u = aR
	F = bX
	v = aQ
	goto l
m:
	if F != 0 {
		aV = u
		aW = ay
		aX = F
		K = az
		goto s
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aS)+24))
	G = bZ&17334113 | 30
	H = aS
	I = b0
	goto n
o:
	aA = 0
	m.StepsLeft = c - 1
	b2 = m.T0[I].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, H, aA, u, G, aA)
	a = m.M
	c = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		am = i
		an = u
		ao = G
		ap = H
		aq = I
		ar = C
		as = D
		at = E
		ax = B
		au = aA
		goto a
	}
	J = b2
	goto p
q:
	aU = b4
	goto r
t:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = aY
	L = base.B2i32(uint32(aY) <= uint32(aZ))
	w = aZ
	goto u
v:
	if L != 0 {
		aD = l
		aE = L
		aF = w
		aG = K
		aM = B
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if b7 == 0 {
		goto W
	}
X:
	bw = base.I64_extend_i32_u(l)
	do = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = bw * do
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	N = a1
	O = a0
	P = base.B2i32(a1 == 0)
	aL = bw
	goto w
W:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+24))
	b8 = base.B2i32(uint32(aB) <= uint32(w))
	if uint32(aB) <= uint32(w) {
		aD = l
		aE = aB
		aF = b8
		aG = K
		aM = B
		goto e
	}
	goto X
x:
	if P != 0 {
		aC = l
		a5 = N
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(N)+40))
	Q = v + 8
	R = ca
	goto y
z:
	m.StepsLeft = c - 1
	cc = m.T0[R].(func(*base.Module, int32, int32, int32) int32)(m, O, 5, Q)
	a = m.M
	c = m.StepsLeft
	a2 = 1
	cd = m.G1
	if cd == a2 {
		am = i
		an = Q
		ao = R
		ap = O
		aq = P
		ar = C
		as = D
		at = E
		ax = aL
		au = a2
		goto a
	}
	a3 = cc
	goto A
B:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a4 = cf
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aC
	goto F
G:
	if i != 0 {
		x = b + 112
		goto H
	}
	al = 0
	goto b
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	V = 0
	W = base.B2i32(uint32(cj) < uint32(a9))
	g = a9
	goto K
L:
	if W != 0 {
		k = V
		ah = W
		ai = S
		aj = T
		ak = U
		aw = av
		goto c
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	ba = cl & 16
	if ba != 0 {
		k = V
		ah = ba
		ai = S
		aj = T
		ak = U
		aw = av
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(b)+168))
	aH = 1
	cm = base.B2i32(g != aH)
	if g != aH {
		goto Y
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	X = 16711935
	bc = 8
	bd = 24
	be = base.I32_rotr(bb&X, bc) | base.I32_rotr(bb, bd)&X + 1
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bf = base.I32_rotr(be&X, bc) | base.I32_rotr(be, bd)&X
	*(*int32)(unsafe.Add(a, uint32(co)+24)) = bf
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cp)+92)) = bf
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(cq)+96)) = -1734529536
	dp = *(*int64)(unsafe.Add(a, uint32(b)+168))
	by = dp
Z:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cs = *(*int32)(unsafe.Add(a, uint32(bg)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	Y = bg
	Z = cm
	n = cr
	o = base.I32_wrap_i64(by)
	p = ct
	s = bx * base.I64_extend_i32_u(g-aH)
	goto M
Y:
	by = bx
	goto Z
N:
	m.StepsLeft = c - 1
	cv = m.T0[p].(func(*base.Module, int32, int32, int32, int64) int32)(m, Y, n, o, s)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		am = d
		an = Y
		ao = Z
		ap = g
		aq = n
		ar = o
		as = x
		at = p
		ax = s
		au = 2
		goto a
	}
	aa = cv
	goto O
P:
	if Z == 0 {
		goto aa
	}
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(cy) < uint32(g) {
		goto ac
	}
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cz + 1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cA = base.B2i32(ab == 0)
	if ab == 0 {
		k = aa
		ah = ab
		ai = cA
		aj = o
		ak = p
		aw = s
		goto c
	}
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ac = ab
	ad = cB
	goto Q
aa:
	dq = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(x))) = dr
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	goto ad
R:
	aI = 0
	cD = m.G1
	if cD == 2 {
		goto ae
	}
	bh = ac
	z = g
	aJ = ad
	bi = aI
	bj = aI
af:
	cN = m.G1
	if cN == 2 {
		goto ag
	}
	bk = aI
ah:
	j = bh
	bl = bi
	bm = bj
ai:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cU = m.G1
	if cU == 0 {
		goto aj
	}
	ae = bl
	q = bm
ak:
	cV = m.G1
	if cV == 0 {
		goto al
	}
	aK = ae
am:
	cX = m.G1
	bq = 0
	if base.B2i32(cX == bq)|base.B2i32(bk == bq) != 0 {
		goto an
	}
	r = aK
ao:
	c0 = m.G1
	if c0 == 0 {
		goto ap
	}
	bt = q
aq:
	af = r
	ag = bt
d:
	c1 = m.G1
	if c1 == 0 {
		goto ar
	}
f:
	db = m.G1
	if db == 1 {
		am = d
		an = aa
		ao = ac
		ap = g
		aq = ad
		ar = o
		as = x
		at = p
		ax = s
		au = 3
		goto a
	}
	goto S
ae:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 20
	cH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bh = cI
	z = cM
	aJ = cJ
	bi = cK
	bj = cL
	goto af
as:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = q
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 20
	goto f
ag:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bk = cT
	goto ah
aj:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+32))
	ae = bn
	q = base.B2i32(bn == 0)
	goto ak
al:
	if q == 0 {
		goto at
	}
au:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bp = base.B2i32(uint32(bo) <= uint32(z))
	if uint32(bo) <= uint32(z) {
		af = bp
		ag = q
		goto d
	}
	aK = bp
	goto am
at:
	cW = base.B2i32(1 < uint32(ae&255-5))
	if 1 < uint32(ae&255-5) {
		af = cW
		ag = q
		goto d
	}
	goto au
an:
	br = 1
	m.StepsLeft = c - 1
	cY = Fn1741(m, j, z, aJ, br)
	a = m.M
	c = m.StepsLeft
	cZ = m.G1
	if cZ == br {
		goto as
	}
	r = cY
	goto ao
ap:
	bs = base.B2i32(r == 0)
	if r == 0 {
		af = r
		ag = bs
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	bt = bs
	goto aq
ar:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if bu != 0 {
		j = bu
		bl = af
		bm = ag
		goto ai
	}
	goto f
T:
	if k != 0 {
		al = k
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bv != 0 {
		d = bv
		a6 = k
		a7 = ah
		a8 = g
		S = ai
		T = aj
		U = ak
		av = aw
		goto I
	}
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = c
	return al
}
func Fn1827(m *base.Module, l0 int32, l1 int32) int32 {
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
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[30]))))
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
	as = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))))
	if as&8 == B {
		e = B
		f = h
		goto b
	}
	C = 1
	D = (int32(uint32(base.I32_extend8_s(n<<(uint(C)%32)))>>7)&9 + n) & 15
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[30]))))
	if at&8 == 0 {
		e = D
		f = C
		goto b
	}
	E = 4
	F = (int32(uint32(base.I32_extend8_s(q<<1))>>7)&9+q)&15 | D<<(uint(E)%32)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(d+E))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))))
	if au&8 == 0 {
		goto o
	}
	G = (int32(uint32(base.I32_extend8_s(r<<1))>>7)&9+r)&15 | F<<4
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[30]))))
	if av&8 == 0 {
		e = G
		f = 3
		goto b
	}
	H = 4
	I = (int32(uint32(base.I32_extend8_s(s<<1))>>7)&9+s)&15 | G<<(uint(H)%32)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+6))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[30]))))
	if aw&8 == 0 {
		e = I
		f = H
		goto b
	}
	J = 7
	K = (int32(uint32(base.I32_extend8_s(t<<1))>>(uint(J)%32))&9+t)&15 | I<<4
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+J))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[30]))))
	if ax&8 == 0 {
		goto p
	}
	L = (int32(uint32(base.I32_extend8_s(u<<1))>>7)&9+u)&15 | K<<4
	ad = 8
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+ad))))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[30]))))
	if ay&ad == 0 {
		e = L
		f = 6
		goto b
	}
	N = 7
	O = 9
	P = (int32(uint32(base.I32_extend8_s(v<<1))>>(uint(N)%32))&O+v)&15 | L<<4
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+O))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[30]))))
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
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+uint32(_consts[30]))))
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
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, bj, bk, bl, bm, bn, b, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, bD, bE, g, p, j, E, aj, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, bF, bG, bH, bI, bJ, bK, bL int32
	var F, bM, bN, aw, ax, G, f, q, bO, bP, bQ, ay, az, aA, aB, bR int32
	var aC, H, aD, I, r, bS, aE, aF, aG, J, K, L, aH, aI, h, s int32
	var aJ, t, N, O, bT, bU, P, bV, bW, Q, u, aK, R, S, T, bX int32
	var aL, bY, bZ, U, b0, V, b1, aM, aN, v, aO, k, b2, W, aP, aQ int32
	var X, aR, Y, w, x, y, z, b3, aS, aT, aU, Z, A, l, aa, b4 int32
	var aV, B, b5, b6, aW, ab, ac, i, n, b7, C, b8, aX, b9, ca, aY int32
	var cb, aZ, ad, ae, af, a0, cc, a1, a2, a3, ag, a4, cd, a5, a6, ce int32
	var a7, ah, ai, cf, D, a8, a9, cg, ba, o, ch, bb, bc, bd, be, bf int32
	var bg, bh, bi, ci, cj, ck, cl, cm, cn, c, co, cp, cq int32
	e = 0
	bj = m.G1
	if bj == 2 {
		goto f
	}
	g = l0
	p = l1
	j = l2
	E = e
	aj = e
	ak = e
	al = e
	am = e
	an = e
	ao = e
	ap = e
	aq = e
	ar = e
	as = e
	at = e
	au = e
	av = e
g:
	bF = m.G1
	if bF == 2 {
		goto h
	}
	F = e
i:
	bM = m.G1
	if bM == 0 {
		goto j
	}
	G = aj
	f = ak
	q = ap
k:
	bO = m.G1
	if bO == 0 {
		goto l
	}
	H = G
	aD = al
	I = am
	r = as
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	aG = H
	J = aq
	K = at
	L = au
o:
	aH = E
	aI = aG
	h = aD
	s = I
	aJ = an
	t = ao
	N = ar
	O = av
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bT = m.G1
	if bT == 0 {
		goto q
	}
	P = aI
r:
	bV = m.G1
	if bV|P == 0 {
		goto s
	}
	R = aH
	S = P
	T = aJ
t:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(F == aL) != 0 {
		goto u
	}
	U = R
v:
	b0 = m.G1
	if b0 == 0 {
		goto w
	}
	aM = S
	aN = T
x:
	v = U
	aO = aM
	k = aN
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	Y = v
	w = aO
	x = k
	y = N
	z = O
A:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	aS = w
	aT = s
	aU = t
C:
	Z = Y
	A = aS
	l = aT
	aa = aU
D:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	ac = Z
	i = l
	n = aa
F:
	b7 = m.G1
	if b7 == 0 {
		goto G
	}
	C = ac
H:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(F == 1) != 0 {
		goto I
	}
J:
	ca = m.G1
	if ca == 0 {
		o = C
		goto a
	}
	aY = C
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	af = aY
	a0 = A
M:
	cc = m.G1
	if i != 0 {
		goto N
	}
	a1 = 1
O:
	if a1 == 0 {
		ah = af
		ai = i
		goto b
	}
	a2 = af
	a3 = a0
	ag = i
	a4 = n
P:
	cd = m.G1
	if cd == 0 {
		goto Q
	}
	a6 = a2
R:
	ce = m.G1
	if ce != 0 {
		goto S
	}
	a7 = 0
T:
	ah = a6
	ai = a7
b:
	cf = m.G1
	if cf == 0 {
		goto U
	}
	D = ah
V:
	a8 = 1
	if uint32(D) <= uint32(a8) {
		goto W
	}
	a9 = D
X:
	cg = m.G1
	if cg != 0 {
		goto Y
	}
	ba = a9
Z:
	o = ba
a:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 68
	bn = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(b)))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	br = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	by = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = bo
	p = bE
	j = bp
	E = bq
	aj = br
	ak = bs
	al = bt
	am = bu
	an = bv
	ao = bw
	ap = bx
	aq = by
	ar = bz
	as = bA
	at = bB
	au = bC
	av = bD
	goto g
c:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = bi
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bd
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bf
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bh
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 68
	m.StepsLeft = d
	return 0
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	F = bL
	goto i
j:
	bN = m.G0
	aw = bN - 32
	m.G0 = aw
	ax = *(*int32)(unsafe.Add(a, uint32(g)+68))
	G = base.B2i32(ax == 0)
	f = aw
	q = ax
	goto k
l:
	if G == 0 {
		goto ab
	}
ac:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	o = ay
	goto a
d:
	az = 33
	aA = 12
	aB = int32(uint32(q+az) >> (uint(aA) % 32))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+100))
	aC = int32(uint32(bR+az) >> (uint(aA) % 32))
	H = base.B2i32(uint32(aB) < uint32(aC))
	aD = aB
	I = 0
	r = aC
	goto m
ab:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(g)+40)))
	if bP != 0 {
		goto d
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+50)))
	if bQ != 0 {
		goto d
	}
	goto ac
n:
	if H != 0 {
		ah = E
		ai = I
		goto b
	}
	aE = p * 383
	aF = aE & 8191
	aG = aE
	J = aF << 1
	K = f + 24
	L = aF
	goto o
q:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	P = base.B2i32(bU <= h)
	goto r
s:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+32))
	Q = bW + h<<2
	u = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	aK = 0
	if u != 0 {
		v = aK
		aO = Q
		k = u
		goto y
	}
	R = aK
	S = Q
	T = u
	goto t
u:
	m.StepsLeft = d - 1
	bY = Fn1980(m, g, h, K)
	a = m.M
	d = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		bb = R
		bc = S
		bd = s
		be = T
		bf = t
		bg = N
		bh = O
		bi = 0
		goto c
	}
	U = bY
	goto v
w:
	V = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b1 = base.B2i32(V == 0)
	if V == 0 {
		D = U
		goto V
	}
	aM = b1
	aN = V
	goto x
z:
	W = k + 16384
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	if h == 0 {
		goto ad
	}
	aQ = k
	X = h<<12 - 34
ae:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = X
	if v != 0 {
		o = v
		goto a
	}
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(J+W))))
	Y = aR
	w = base.B2i32(aR == 0)
	x = aQ
	y = W
	z = X
	goto A
ad:
	aP = k + 136
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aP
	aQ = aP
	X = 0
	goto ae
B:
	if w != 0 {
		a2 = Y
		a3 = w
		ag = s
		a4 = t
		goto P
	}
	aS = L
	aT = 0
	aU = -8193
	goto C
E:
	aV = Z & 65535
	B = z + aV
	if uint32(q) < uint32(B) {
		ab = l
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if uint32(B) < uint32(b5) {
		ab = l
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(x+(aV-1)&4095<<2)))
	if b6 == p {
		goto af
	}
	aW = l
ag:
	ab = aW
e:
	ac = B
	i = ab
	n = aa + 1
	goto F
af:
	aW = B
	goto ag
G:
	if n != 0 {
		aY = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16945594
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 71931
	*(*int32)(unsafe.Add(a, uint32(f))) = 16837834
	C = 11
	goto H
I:
	m.StepsLeft = d - 1
	Fn1651(m, 11, 16912267, f)
	a = m.M
	d = m.StepsLeft
	aX = 1
	b9 = m.G1
	if b9 == aX {
		bb = C
		bc = A
		bd = i
		be = x
		bf = n
		bg = y
		bh = z
		bi = aX
		goto c
	}
	goto J
L:
	aZ = 1
	ad = (A + aZ) & 8191
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(y+ad<<(uint(aZ)%32)))))
	if ae != 0 {
		Z = ae
		A = ad
		l = i
		aa = n
		goto D
	}
	af = ae
	a0 = ad
	goto M
N:
	a1 = cc
	goto O
Q:
	a5 = base.B2i32(r < h)
	if r < h {
		aH = a5
		aI = a3
		h = h - 1
		s = ag
		aJ = x
		t = a4
		N = y
		O = z
		goto p
	}
	a6 = a5
	goto R
S:
	a7 = ag
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	o = 0
	goto a
W:
	a9 = a8
	goto X
Y:
	ba = D
	goto Z
aa:
	m.G0 = f + 32
	m.StepsLeft = d
	return o
}
func Fn2198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[31]))))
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
func Fn2286(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, d, l, ak int32
	var Q, al, am, aY, aZ, a0, a1, a2, a3, a4, n, a5, h, R, a6, S int32
	var a7, an, i, T, o, a8, ao, a9, ba, c, bb, U, V, bc, ap, p int32
	var v, q, aq, ar, bd, as, at, au, be, av, aw, ax, W, ay, j, w int32
	var bf, bg, f, az, X, aA, Y, Z, r, aB, bh, bi, aC, aD, x, aa int32
	var y, bj, bk, ab, aE, z, A, B, bl, s, ac, ad, bm, bn, bo, bp int32
	var bq, aF, aG, ae, C, af, ag, br, aH, bs, bt, t, u, D, E, bu int32
	var bv, F, bw, bx, G, by, bz, bA, ah, bB, bC, bD, bE, bF, aI, aJ int32
	var aK, aL, bG, bH, ai, bI, bJ, H, bK, I, J, K, L, N, O, P int32
	var bL, bM, bN, bO, bP, bQ, g, bR, bS, bT int32
	var bU, aM, aj int64
	_, _ = bC, bE
	k = 0
	aN = m.G1
	if aN == 2 {
		goto i
	}
	d = l0
	l = l1
	ak = k
	Q = k
	al = k
	am = k
	aM = 0
j:
	aY = m.G1
	if aY == 2 {
		goto k
	}
	n = k
l:
	a5 = m.G1
	if a5 == 0 {
		goto m
	}
	h = ak
	R = al
n:
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	i = l
	T = R
	o = am
	aj = aM
p:
	a8 = m.G1
	ao = 0
	if base.B2i32(a8 == ao)|base.B2i32(n == ao) != 0 {
		goto q
	}
	c = Q
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
	W = i
	ay = h
	j = T
	w = o
t:
	bf = m.G1
	if bf == 0 {
		goto u
	}
	ae = W
	C = ay
	af = j
	ag = w
v:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(n == 1) != 0 {
		goto w
	}
x:
	bt = m.G1
	if bt == 0 {
		goto y
	}
	t = ae
	u = C
	D = af
	E = ag
d:
	bu = m.G1
	if bu == 0 {
		goto z
	}
	F = d
A:
	bw = m.G1
	if bw == 0 {
		goto B
	}
	G = F
C:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(n == 2) != 0 {
		goto D
	}
	ah = t
E:
	bB = m.G1
	if bB == 0 {
		goto F
	}
	aJ = G
G:
	aK = aJ
	aL = ah
H:
	bG = m.G1
	if bG == 0 {
		goto I
	}
	ai = aK
J:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(n == 3) != 0 {
		goto K
	}
L:
	H = u
b:
	bK = m.G1
	if bK == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bU = *(*int64)(unsafe.Add(a, uint32(e)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aS
	l = aX
	ak = aT
	Q = aU
	al = aV
	am = aW
	aM = bU
	goto j
a:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = P
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aj
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 32
	m.StepsLeft = b
	return 0
k:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto l
m:
	h = -1
	R = base.B2i32(l == 0)
	goto n
o:
	if R != 0 {
		H = h
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	a7 = base.B2i32(S == 0)
	if S == 0 {
		H = h
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = an
	T = a7
	o = S
	aj = base.I64_extend_i32_u(an) + 1
	goto p
q:
	m.StepsLeft = b - 1
	a9 = Fn1677(m, d, aj)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		I = d
		J = i
		K = h
		L = Q
		N = T
		O = o
		P = 0
		goto a
	}
	c = a9
	goto r
s:
	if c == 0 {
		H = h
		goto b
	}
	if i != 0 {
		goto N
	}
O:
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(i+c))) = uint8(U)
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(V)+uint32(_consts[30]))))
	ap = base.B2i32(U <= bc)
	if ap == U {
		goto P
	}
	av = ap
	aw = o
Q:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = base.B2i32(0 < ax)
	ay = av
	j = ax - 1
	w = aw
	goto t
N:
	base.MemoryCopy(m, c, o, i)
	goto O
P:
	if V == 91 {
		goto R
	}
	p = V
S:
	v = 1
	q = c
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(v+c))))
	if aq == p {
		goto U
	}
	as = v
	at = aq
V:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(at)
	au = 1
	v = as + au
	q = q + au
	goto T
R:
	p = 93
	goto S
W:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(be)
	av = q
	aw = p
	goto Q
U:
	ar = v + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	if p != bd {
		goto W
	}
	as = ar
	at = p
	goto V
u:
	if W == 0 {
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	f = j
	az = w
	X = bg + j<<4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if aA == 0 {
		aD = az
		goto e
	}
	Y = aA
	Z = c
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if r == aB {
		goto aa
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[32]))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+uint32(_consts[32]))))
	if bh != bi {
		aD = r
		goto e
	}
ab:
	aC = 1
	Y = Y + aC
	Z = Z + aC
	goto Z
f:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(bm) <= uint32(c) {
		goto g
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(bn) <= uint32(c) {
		goto ac
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if uint32(c) < uint32(bp) {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)+360))
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = c
	m.StepsLeft = b
	return s
X:
	s = j
	ac = j
	ad = w
	goto f
ad:
	bl = base.B2i32(d == 0)
	if d == 0 {
		t = bl
		u = z
		D = A
		E = B
		goto d
	}
	s = z
	ac = A
	ad = B
	goto f
c:
	goto ad
e:
	if f != 0 {
		ab = aD
		goto h
	}
	x = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[33]))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+c))))
	if aa == y {
		goto af
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[32]))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[32]))))
	if bj != bk {
		ab = y
		goto h
	}
ag:
	x = x + 1
	goto ae
aa:
	if r != 0 {
		goto ab
	}
	z = f
	A = f
	B = r
	goto c
h:
	aE = f - 1
	if 0 < f {
		f = aE
		az = ab
		X = X - 16
		goto Y
	}
	z = -1
	A = aE
	B = ab
	goto c
af:
	if aa != 0 {
		goto ag
	}
	z = 0
	A = f
	B = y
	goto c
g:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+552))
	aG = base.B2i32(aF == 0)
	if aF == 0 {
		t = aG
		u = s
		D = ac
		E = ad
		goto d
	}
	ae = aG
	C = s
	af = ac
	ag = ad
	goto v
ac:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = c
	m.StepsLeft = b
	return s
w:
	m.StepsLeft = b - 1
	Fn1656(m, d, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bs = m.G1
	if bs == aH {
		I = d
		J = ae
		K = C
		L = c
		N = af
		O = ag
		P = aH
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return C
z:
	bv = *(*int32)(unsafe.Add(a, _consts[34]))
	F = base.B2i32(bv == 0)
	goto A
B:
	if F != 0 {
		aK = F
		aL = t
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, _consts[35]))
	G = bx
	goto C
D:
	m.StepsLeft = b - 1
	bz = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		I = G
		J = t
		K = u
		L = c
		N = D
		O = E
		P = 2
		goto a
	}
	ah = bz
	goto E
F:
	bC = 18705640
	bD = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = bD - ah
	bE = 18705676
	bF = *(*int32)(unsafe.Add(a, _consts[37]))
	aI = bF - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = aI
	aJ = aI
	goto G
I:
	bH = *(*int32)(unsafe.Add(a, _consts[38]))
	ai = bH
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		I = ai
		J = aL
		K = u
		L = c
		N = D
		O = E
		P = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b
	return H
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cn = Fn2304(m, r, C, ai, ai)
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
	Fn1657(m, r, t)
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
	cV = Fn1677(m, R, 72)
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
	Fn1657(m, R, E)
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
	dE = Fn1678(m, q, f, aL)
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
	Fn1857(m, q, f)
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
	Fn1657(m, q, G)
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
func Fn2699(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1723(m, d)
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
	cK = Fn1719(m, d, s, 0)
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
	Fn1829(m, T, 0)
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
	de = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[39]))))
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
	dl = Fn1831(m, di, V+8, dj, dk)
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
	eA = Fn1669(m, t)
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
	dw = Fn1790(m, Z)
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
	Fn1723(m, ab)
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
	Fn1718(m, aQ, 16779097, 0)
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
	em = Fn1722(m, aR, 16829146, -1, bI, -1)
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
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bt = Fn2722(m, c, S, ay)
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
	bB = Fn1670(m, A, ak)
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
	bH = Fn1682(m, 16921334, I)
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
	bN = Fn1722(m, W, e, -1, aE, -1)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
	X = base.B2i32(bQ == 0)
	goto N
O:
	if X != 0 {
		aK = X
		Z = B
		goto U
	}
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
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
	bX = 18705640
	aG = *(*int32)(unsafe.Add(a, _consts[36]))
	*(*int32)(unsafe.Add(a, _consts[36])) = aG - am
	bY = 18705676
	bZ = *(*int32)(unsafe.Add(a, _consts[37]))
	aH = bZ - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = aH
	aI = aH
	aJ = aG
	goto T
V:
	b1 = *(*int32)(unsafe.Add(a, _consts[38]))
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
	Fn1723(m, N)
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
	Fn1718(m, ar, 16779097, 0)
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
	cR = Fn2179(m, d, a3, ab, a3)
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
	Fn2190(m, y, s, j)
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
	c1 = *(*int32)(unsafe.Add(a, uint32(c0&15<<2)+uint32(_consts[40])))
	ae = c1
	goto am
an:
	a5 = 1
	m.StepsLeft = b - 1
	Fn1793(m, P, ae, -1, a5, 0)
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
	Fn2215(m, d)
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
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1723(m, d)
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
	cT = Fn1719(m, d, q, 0)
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
	dm = Fn1670(m, h, aA)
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
	dT = Fn2203(m, D, bF)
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
	Fn2211(m, b, k, o)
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
	ex = Fn2203(m, E, bL)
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
	Fn2725(m, b, ah)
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
	aW = 16936434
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
	fg = Fn2203(m, r, F)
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
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bx, by, bz, bA, bB, d, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, k, l, c, aR, aS, aT, r, s, aU, t, bM, bN, bO, bP, bQ int32
	var bR, bS, u, bT, bU, aV, aa, bV, aW, D, ab, n, v, bW, E, bX int32
	var aX, ac, aY, bY, bZ, ad, b0, F, ae, af, b1, aZ, ag, b2, a0, w int32
	var b3, b4, b5, b6, b7, x, b8, b9, ca, cb, cc, y, o, a1, a2, ah int32
	var cd, ce, cf, cg, ch, ci, cj, G, ck, cl, a3, cm, cn, ai, g, co int32
	var H, cp, a4, cq, cr, I, cs, ct, J, cu, cv, a5, cw, aj, cx, cy int32
	var cz, ak, al, am, cA, a6, cB, cC, cD, an, ao, ap, aq, ar, cE, cF int32
	var cG, cH, cI, cJ, z, cK, cL, cM, cN, cO, as, a7, a8, a9, A, K int32
	var B, ba, h, p, bb, cP, bc, cQ, cR, bd, cS, be, at, C, cT, au int32
	var cU, cV, av, cW, aw, L, ax, ay, az, aA, aB, aC, cX, bf, cY, cZ int32
	var bg, aD, aE, aF, bh, bi, bj, c0, aG, c1, aH, bk, N, bl, bm, aI int32
	var O, bn, i, q, bo, c2, aJ, c3, c4, bp, c5, P, aK, c6, c7, c8 int32
	var bq, c9, aL, aM, aN, da, db, br, aO, aP, bs, dc, bt, dd, bu, aQ int32
	var bv, Q, de, bw, j, df, R, S, T, U, V, W, X, Y, Z, dg int32
	var dh, di, dj, dk, dl, e, dm, dn, do int32
	_ = cB
	f = 0
	bx = m.G1
	if bx == 2 {
		goto g
	}
	k = l0
	l = l1
	c = l2
	aR = f
	aS = f
	aT = f
	r = f
	s = f
	aU = f
	t = f
h:
	bM = m.G1
	if bM == 2 {
		goto i
	}
	u = f
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	D = aR
	ab = aS
	n = aT
	v = aU
l:
	bW = m.G1
	if bW == 0 {
		goto m
	}
	F = k
	ae = D
	af = ab
n:
	b1 = m.G1
	if F != 0 {
		goto o
	}
	aZ = 1
p:
	ag = 0
	b2 = m.G1
	if base.B2i32(b2 == ag)|base.B2i32(u == ag) != 0 {
		goto q
	}
	a0 = ag
r:
	if a0 != 0 {
		goto s
	}
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	a7 = F
	a8 = af
	a9 = n
	A = s
	K = t
v:
	B = a7
	ba = ae
	h = a8
	p = a9
	bb = r
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto x
	}
	at = ba
	C = bb
y:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	av = at
A:
	cW = m.G1
	if cW == 0 {
		goto B
	}
	L = B
	ax = av
	ay = h
	az = p
	aA = C
	aB = A
	aC = K
C:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(u == 2) != 0 {
		goto D
	}
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	bg = L
	aD = ax
	aE = ay
	aF = az
	bh = aA
	bi = aB
	bj = aC
G:
	c0 = m.G1
	if c0 != 0 {
		goto H
	}
	aG = base.B2i32(aD == 0)
I:
	c1 = m.G1
	if c1 == 0 {
		goto J
	}
	bk = aG
	N = l
	bl = aE
	bm = aF
	aI = bi
K:
	O = bk
	bn = aD
	i = bl
	q = bm
	bo = bh
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = m.G1
	if c2 == 0 {
		goto M
	}
	P = bn
	aK = bo
N:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(u == 3) != 0 {
		goto O
	}
	bq = P
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	aM = i
	aN = q
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	Q = aM
c:
	de = m.G1
	if de != 0 {
		goto T
	}
	bw = 0
U:
	j = bw
a:
	df = m.G1
	if df == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 40
	bB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bC
	l = bL
	c = bD
	aR = bE
	aS = bF
	aT = bG
	r = bH
	s = bI
	aU = bJ
	t = bK
	goto h
b:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = Z
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 40
	m.StepsLeft = b
	return 0
i:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	u = bS
	goto j
k:
	bU = m.G0
	aV = bU - 16
	m.G0 = aV
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&8192 != 0 {
		goto W
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aW = bV
X:
	D = base.B2i32(2 <= uint32(k))
	ab = aa
	n = aW
	v = aV
	goto l
W:
	aW = int32(uint32(aa)>>15) & 127
	goto X
m:
	if D != 0 {
		L = k
		ax = D
		ay = ab
		az = n
		aA = r
		aB = s
		aC = t
		goto C
	}
	E = 0
	if n == E {
		j = E
		goto a
	}
	bX = m.G0
	aX = 16
	ac = bX - aX
	m.G0 = ac
	aY = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aY
	bY = *(*int32)(unsafe.Add(a, uint32(aY+8)))
	m.StepsLeft = b - 1
	bZ = Fn8557(m, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = ac + aX
	ad = base.B2i32(bZ != 0)
	b0 = base.B2i32(k == 0)
	if k == 0 {
		bg = b0
		aD = ad
		aE = E
		aF = n
		bh = r
		bi = s
		bj = t
		goto G
	}
	F = base.B2i32(ad == 0)
	ae = ad
	af = E
	goto n
o:
	aZ = b1
	goto p
q:
	a0 = aZ
	goto r
s:
	w = 0
	b3 = m.G1
	if b3 == 2 {
		goto Y
	}
	y = 16898063
	o = w
	a1 = w
	a2 = w
	ah = w
Z:
	cd = m.G1
	if cd == 2 {
		goto aa
	}
	G = w
ab:
	ck = m.G1
	if ck == 0 {
		goto ac
	}
	ai = a1
	g = a2
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	H = ai
af:
	cp = m.G1
	a4 = 0
	if base.B2i32(cp == a4)|base.B2i32(G == a4) != 0 {
		goto ag
	}
	I = H
ah:
	cs = m.G1
	if cs == 0 {
		goto ai
	}
	J = ah
aj:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(G == 1) != 0 {
		goto ak
	}
	aj = o
al:
	cx = m.G1
	if cx == 0 {
		goto am
	}
	ak = y
	al = aj
	am = I
an:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(G == 2) != 0 {
		goto ao
	}
e:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
f:
	cN = m.G1
	if cN == 1 {
		R = F
		S = l
		T = ae
		U = af
		V = n
		W = r
		X = s
		Y = t
		Z = 0
		goto b
	}
	goto t
Y:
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
	o = cc
	a1 = b9
	a2 = ca
	ah = cb
	goto Z
d:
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
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = aq
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	goto f
aa:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	G = cj
	goto ab
ac:
	cl = m.G0
	a3 = cl - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	cm = Fn8697(m)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ai = base.B2i32(cn == 2)
	g = a3
	goto ad
ae:
	if ai != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	H = g + 8
	goto af
ag:
	m.StepsLeft = b - 1
	cq = Fn8798(m, H)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		an = y
		ao = o
		ap = H
		aq = ah
		ar = 0
		goto d
	}
	I = cq
	goto ah
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+8))
	J = ct
	goto aj
ak:
	m.StepsLeft = b - 1
	cv = Fn3969(m, 0, I, J, y, o)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cw = m.G1
	if cw == a5 {
		an = y
		ao = o
		ap = I
		aq = J
		ar = a5
		goto d
	}
	aj = cv
	goto al
am:
	cy = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	cz = *(*int32)(unsafe.Add(a, _consts[2]))
	ak = cy
	al = cz
	am = g + 12
	goto an
ao:
	a6 = 1
	m.StepsLeft = b - 1
	cB = Fn8681(m, ak, al, a6, am)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == a6 {
		an = ak
		ao = al
		ap = am
		aq = J
		ar = 2
		goto d
	}
	goto e
ap:
	m.G0 = g + 16
	goto f
u:
	as = 0
	a7 = as
	a8 = as
	a9 = as
	A = c + 12
	K = c + 20
	goto v
x:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if bc&8192 == 0 {
		goto aq
	}
	if uint32(int32(uint32(bc)>>15)&127) <= uint32(p) {
		j = h
		goto a
	}
	bd = A
ar:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	be = *(*int32)(unsafe.Add(a, uint32(B+bd)))
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	at = be
	C = cS
	goto y
aq:
	cQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if cQ <= p {
		j = h
		goto a
	}
	cR = *(*int32)(unsafe.Add(a, uint32(K)))
	bd = cR
	goto ar
z:
	au = 1
	m.StepsLeft = b - 1
	cU = Fn8594(m, C, 141, au, v)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == au {
		R = B
		S = l
		T = at
		U = h
		V = p
		W = C
		X = A
		Y = K
		Z = au
		goto b
	}
	av = cU
	goto A
B:
	if av&-3 == 0 {
		goto as
	}
	if h != 0 {
		Q = h
		goto c
	}
	aw = 6
at:
	B = B + 4
	ba = aw
	h = aw
	p = p + 1
	bb = C
	goto w
as:
	aw = h
	goto at
D:
	bf = 1
	m.StepsLeft = b - 1
	Fn8570(m, L, 0, bf)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bf {
		R = L
		S = l
		T = ax
		U = ay
		V = az
		W = aA
		X = aB
		Y = aC
		Z = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aG = bg
	goto I
J:
	if aG != 0 {
		aM = aE
		aN = aF
		goto R
	}
	aH = 0
	bk = aH
	N = c + 12
	bl = aH
	bm = aH
	aI = c + 20
	goto K
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&8192 == 0 {
		goto au
	}
	if uint32(int32(uint32(aJ)>>15)&127) <= uint32(q) {
		j = i
		goto a
	}
	bp = N
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(O+bp)))
	P = c5
	aK = aJ
	goto N
au:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if c3 <= q {
		j = i
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	bp = c4
	goto av
O:
	m.StepsLeft = b - 1
	c7 = Fn8746(m, P)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		R = O
		S = N
		T = P
		U = i
		V = q
		W = aK
		X = aI
		Y = bj
		Z = 3
		goto b
	}
	bq = c7
	goto P
Q:
	if bq&-3 == 0 {
		goto aw
	}
	if i != 0 {
		Q = i
		goto c
	}
	aL = 6
ax:
	O = O + 4
	bn = aL
	i = aL
	q = q + 1
	bo = aK
	goto L
aw:
	aL = i
	goto ax
S:
	if aN <= 0 {
		j = aM
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	br = 0
	aO = br
	aP = br
	bs = aN
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if db&8192 != 0 {
		goto az
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bt = dc
aA:
	dd = *(*int32)(unsafe.Add(a, uint32(bt+aO)))
	if dd&-3 == 0 {
		goto aB
	}
	bu = 6
	if aP != 0 {
		Q = bu
		goto c
	}
	aQ = bu
aC:
	bv = bs - 1
	if bv != 0 {
		aO = aO + 4
		aP = aQ
		bs = bv
		goto ay
	}
	j = aQ
	goto a
az:
	bt = c + 12
	goto aA
aB:
	aQ = aP
	goto aC
T:
	bw = Q
	goto U
V:
	m.G0 = v + 16
	m.StepsLeft = b
	return j
}
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bg, bh, bi, bj, bk, d, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, t, h, R, aC, af, aD, i, ag, ah, j, k, bw, bx, by int32
	var bz, bA, bB, bC, q, bD, bE, aE, S, l, bF, aF, aG, aH, aI, bG int32
	var E, F, e, n, bH, aJ, bI, bJ, T, bK, aK, aL, bL, bM, r, bN int32
	var aM, bO, aN, aO, U, aP, bP, G, H, bQ, bR, aQ, bS, V, bT, bU int32
	var bV, o, bW, ai, aR, bX, bY, aS, aj, I, W, X, Y, Z, bZ, s int32
	var ak, b0, b1, J, aT, al, am, aa, b2, b3, an, ao, ap, b4, aU, aV int32
	var aW, aq, K, c, L, N, O, b5, P, ab, ar, as, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, aX, ce, cf, u, aY, cg, Q, aZ, ac, a0, a1, a2 int32
	var ch, ci, p, ad, cj, ck, a3, cl, at, au, cm, av, a4, cn, a5, a6 int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, a7, aw, ae, ax, ay, az, aA int32
	var cx, cy, aB, a8, a9, ba, bb, bc, bd, be, cz, cA, cB, cC, v, w int32
	var x, y, z, A, B, C, D, cD, cE, cF, cG, cH, cI, f, cJ, cK int32
	var cL int32
	var bf int64
	g = 0
	bg = m.G1
	if bg == 2 {
		goto i
	}
	t = l0
	h = l1
	R = l2
	aC = g
	af = g
	aD = g
	i = g
	ag = g
	ah = g
	j = g
	k = g
j:
	bw = m.G1
	if bw == 2 {
		goto k
	}
	q = g
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	S = aC
	l = aD
n:
	bF = m.G1
	if bF == 0 {
		goto o
	}
	E = S
	F = af
	e = ag
	n = ah
p:
	bH = m.G1
	if E != 0 {
		goto q
	}
	aJ = 1
r:
	if aJ == 0 {
		aw = t
		ae = E
		ax = F
		ay = i
		az = j
		aA = k
		goto c
	}
	bI = m.G1
	if bI == 0 {
		goto s
	}
	T = t
t:
	bK = m.G1
	aK = 0
	if base.B2i32(bK == aK)|base.B2i32(q == aK) != 0 {
		goto u
	}
	r = F
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	U = T
	aP = r
x:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	G = E
	H = aP
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(q == 1) != 0 {
		goto A
	}
	V = U
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	o = H
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	I = V
	W = G
	X = i
	Y = j
	Z = k
F:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
	al = I
	am = W
	aa = X
H:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(q == 3) != 0 {
		goto I
	}
J:
	an = al
	ao = am
	ap = aa
d:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
	aV = an
	aW = ao
L:
	aq = aV
	K = aW
	c = o
	L = ap
	N = Y
	O = Z
e:
	b5 = m.G1
	if b5 == 0 {
		goto M
	}
	ar = aq
	as = K
N:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(q == 4) != 0 {
		goto O
	}
P:
	cw = m.G1
	if cw != 0 {
		goto Q
	}
	a7 = c
R:
	aw = ar
	ae = a7
	ax = c
	ay = L
	az = N
	aA = O
c:
	cx = m.G1
	if cx == 0 {
		goto S
	}
	aB = aw
	a8 = ae
	a9 = ax
	ba = ay
	bb = e
	bc = n
	bd = az
	be = aA
T:
	cz = m.G1
	if cz == 0 {
		goto U
	}
V:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(q == 5) != 0 {
		goto W
	}
X:
	cC = m.G1
	if cC == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 44
	bk = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+24))
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = bl
	h = bv
	R = bm
	aC = bn
	af = bo
	aD = bp
	i = bq
	ag = br
	ah = bs
	j = bt
	k = bu
	goto j
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = D
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = C
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 44
	m.StepsLeft = b
	return 0
k:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	q = bC
	goto l
m:
	bE = m.G0
	aE = bE - 16
	m.G0 = aE
	S = base.B2i32(33 <= h)
	l = aE
	goto n
o:
	if S != 0 {
		aB = t
		a8 = S
		a9 = af
		ba = i
		bb = ag
		bc = ah
		bd = j
		be = k
		goto T
	}
	aF = 2
	aG = h << (uint(aF) % 32)
	aH = t - aF
	aI = aG + aH*132
	bG = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[41])))
	E = bG
	F = aG
	e = aH
	n = aI + 18706208
	goto p
q:
	aJ = bH
	goto r
s:
	if h != 0 {
		U = t
		aP = F
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[11]))
	T = bJ
	goto t
u:
	aL = 1
	m.StepsLeft = b - 1
	bL = Fn3221(m, T, 2, aL)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aL {
		v = T
		w = E
		x = F
		y = i
		z = e
		A = n
		B = j
		C = k
		D = 0
		goto a
	}
	r = bL
	goto v
w:
	aM = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[42])))
	bf = *(*int64)(unsafe.Add(a, uint32(e<<3)+uint32(_consts[43])))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bO&64 == 0 {
		aO = *(*int32)(unsafe.Add(a, uint32(r+16)))
		*(*int64)(unsafe.Add(a, uint32(aO))) = bf
		aq = aO
		K = aM
		c = r
		L = i
		N = j
		O = k
		goto e
	}
	aN = r + 12
	*(*int64)(unsafe.Add(a, uint32(aN))) = bf
	aq = aN
	K = aM
	c = r
	L = i
	N = j
	O = k
	goto e
y:
	G = h - 1
	H = l + 12
	goto z
A:
	m.StepsLeft = b - 1
	bR = Fn3253(m, U, G, H)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bS = m.G1
	if bS == aQ {
		v = U
		w = G
		x = H
		y = i
		z = e
		A = n
		B = j
		C = k
		D = aQ
		goto a
	}
	V = bR
	goto B
C:
	m.StepsLeft = b - 1
	bU = Fn3286(m, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		v = V
		w = G
		x = H
		y = i
		z = e
		A = n
		B = j
		C = k
		D = 2
		goto a
	}
	o = bU
	goto D
E:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	aR = ai & 16384
	if aR != 0 {
		goto Z
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o+16)))
	bY = *(*int32)(unsafe.Add(a, uint32(o+12)))
	aS = bX
	aj = bY
aa:
	I = aj
	W = aS
	X = base.B2i32(aj == 0)
	Y = ai
	Z = aR
	goto F
Z:
	aS = o + 12
	aj = int32(uint32(ai)>>15) & 511
	goto aa
G:
	if X != 0 {
		an = I
		ao = W
		ap = X
		goto d
	}
	s = I
	ak = I<<2 + W - 4
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if s == 1 {
		goto ac
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if b0 == 0 {
		s = s - 1
		ak = ak - 4
		goto ab
	}
ac:
	if Z == 0 {
		goto ad
	}
	J = int32(uint32(Y)>>15) & 511
ae:
	aT = base.B2i32(uint32(J) <= uint32(s))
	if uint32(J) <= uint32(s) {
		an = aT
		ao = J
		ap = s
		goto d
	}
	al = aT
	am = J
	aa = s
	goto H
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	J = b1
	goto ae
I:
	m.StepsLeft = b - 1
	Fn3229(m, o, aa)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		v = al
		w = am
		x = o
		y = aa
		z = e
		A = n
		B = Y
		C = Z
		D = 3
		goto a
	}
	goto J
K:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aV = aU
	aW = aU << 1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
f:
	*(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[44]))) = K
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	if P != 0 {
		goto af
	}
	ab = c
ag:
	*(*int32)(unsafe.Add(a, uint32(n))) = ab
	if P != 0 {
		aw = ab
		ae = P
		ax = c
		ay = L
		az = N
		aA = O
		goto c
	}
	ar = ab
	as = P
	goto N
af:
	ab = P
	goto ag
O:
	b7 = m.G1
	if b7 == 2 {
		goto ah
	}
	aX = 0
ai:
	ce = m.G1
	if ce == 0 {
		goto aj
	}
ak:
	cn = m.G1
	a5 = 0
	if base.B2i32(cn == a5)|base.B2i32(aX == a5) != 0 {
		goto al
	}
am:
	cp = m.G1
	if cp == 0 {
		goto an
	}
g:
	cv = m.G1
	if cv == 1 {
		v = ar
		w = as
		x = c
		y = L
		z = e
		A = n
		B = N
		C = O
		D = 4
		goto a
	}
	goto P
ao:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = a6
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	goto g
ah:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aX = cd
	goto ai
aj:
	cf = m.G0
	u = cf - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = c
	if c == 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&30 != 2 {
		goto h
	}
	if aY&4096 != 0 {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = cg
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = Q | 4096
	if aZ == Q {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q == ac {
		goto aq
	}
	a0 = ac
ar:
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if Q != ac {
		Q = ac
		goto ap
	}
h:
	a1 = *(*int32)(unsafe.Add(a, _consts[45]))
	if a1 == 0 {
		goto as
	}
	p = a1
at:
	ad = *(*int32)(unsafe.Add(a, uint32(p+132)))
	cj = *(*int32)(unsafe.Add(a, uint32(p+136)))
	if ad != cj {
		goto au
	}
	a3 = p + 128
	cl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if ad != 0 {
		goto av
	}
	at = 64
aw:
	m.StepsLeft = b - 1
	au = Fn9836(m, cl, at<<2)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p+136))) = at
	*(*int32)(unsafe.Add(a, uint32(a3))) = au
	cm = *(*int32)(unsafe.Add(a, uint32(p+132)))
	av = cm
	a4 = au
ax:
	*(*int32)(unsafe.Add(a, uint32(p+132))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(a4+av<<2))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + 8
b:
	m.G0 = u + 16
	goto g
aq:
	a0 = aZ
	goto ar
as:
	a2 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a2
	ch = *(*int32)(unsafe.Add(a, uint32(a2+28)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch+12)))
	p = ci
	goto at
au:
	ck = *(*int32)(unsafe.Add(a, uint32(p+128)))
	av = ad
	a4 = ck
	goto ax
av:
	at = ad << 1
	goto aw
al:
	a6 = 0
	m.StepsLeft = b - 1
	Fn3982(m, 16778779, a6)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		goto ao
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	a7 = as
	goto R
S:
	if R != 0 {
		goto ay
	}
az:
	m.G0 = l + 16
	m.StepsLeft = b
	return ae
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(e*132+h<<2)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(R))) = cy
	goto az
U:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	goto V
W:
	m.StepsLeft = b - 1
	Fn3982(m, 16967274, l)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		v = aB
		w = a8
		x = a9
		y = ba
		z = bb
		A = bc
		B = bd
		C = be
		D = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aN, aO, aP, aQ, aR, h, aS, aT, aU, aV, aW, aX, aY, d, k int32
	var p, aj, ak, al, am, aZ, a0, a1, a2, a3, a4, a5, s, a6, a7, an int32
	var ao, G, q, c, a8, t, u, ap, H, a9, aq, I, ar, as, J, at int32
	var v, K, au, av, L, N, O, P, Q, R, ba, aw, bb, bc, S, bd int32
	var ax, ay, i, az, T, U, V, be, bf, W, X, e, l, aA, bg, aB int32
	var w, f, bh, aC, x, aD, n, aE, aF, aG, aH, y, r, z, A, bi int32
	var aI, bj, B, Y, bk, aJ, bl, bm, C, D, bn, bo, bp, aK, E, Z int32
	var bq, aL, aa, ab, F, br, bs, bt, aM, g, bu, ac, ad, ae, af, ag int32
	var ah, ai, bv, bw, bx, by, bz, bA, j, bB, bC, bD int32
	var bE int64
	o = 0
	aN = m.G1
	if aN == 2 {
		goto h
	}
	d = l0
	k = l1
	p = l2
	aj = o
	ak = o
	al = o
	am = o
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	s = o
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	G = aj
	q = ak
	c = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	P = G
	Q = q
	R = am
o:
	ba = m.G1
	aw = 0
	if base.B2i32(ba == aw)|base.B2i32(s == aw) != 0 {
		goto p
	}
	S = P
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	y = p
	r = S
	z = Q
	A = R
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	B = d
	Y = r
u:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	C = B
	D = Y
y:
	bn = m.G1
	if bn == 0 {
		goto z
	}
	E = C
	Z = D
e:
	bq = m.G1
	if bq == 0 {
		goto A
	}
	aa = k
	ab = y
	F = Z
B:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	aM = F
D:
	g = aM
a:
	bu = m.G1
	if bu == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 28
	aR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aS
	k = aY
	p = aT
	aj = aU
	ak = aV
	al = aW
	am = aX
	goto i
b:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ah
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 28
	m.StepsLeft = b
	return 0
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	s = a5
	goto k
l:
	a7 = m.G0
	an = a7 - 16
	m.G0 = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	G = ao & 16384
	q = ao
	c = an
	goto m
n:
	if G == 0 {
		goto F
	}
	u = 1
	ap = q & 16744448
	if ap == 0 {
		g = u
		goto a
	}
	H = d + 12
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a9 != 0 {
		L = u
		N = q
		O = H
		goto c
	}
	if ap == 32768 {
		g = u
		goto a
	}
	aq = int32(uint32(q)>>15) & 511
	if aq == 0 {
		g = u
		goto a
	}
	J = aq
	at = H
G:
	v = at + J<<2 - 4
	K = J
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if au != 0 {
		L = v
		N = K
		O = au
		goto c
	}
	av = K - 1
	if av != 0 {
		v = v - 4
		K = av
		goto H
	}
	g = 1
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	P = L
	Q = N
	R = O
	goto o
I:
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		L = ar
		N = t
		O = I
		goto c
	}
	as = 1
	if t == as {
		g = as
		goto a
	}
	J = t
	at = I
	goto G
F:
	t = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if t != 0 {
		goto I
	}
	g = 1
	goto a
p:
	m.StepsLeft = b - 1
	bb = Fn6067(m, p)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ac = d
		ad = k
		ae = p
		af = P
		ag = Q
		ah = R
		ai = 0
		goto b
	}
	S = bb
	goto q
r:
	ax = c + 12
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	*(*int32)(unsafe.Add(a, uint32(ax))) = S
	ay = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if i&ay != 0 {
		goto J
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&8192 != 0 {
		goto K
	}
	V = -1
L:
	if U&16384 == 0 {
		goto M
	}
	W = int32(uint32(U)>>15) & 511
	X = V
	e = i + 12
f:
	l = W << 2
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(e) < uint32(e+l) {
		goto O
	}
P:
	aB = 0
	if l == aB {
		goto Q
	}
	if l != 0 {
		goto R
	}
	w = 0
S:
	f = l
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(f+e-1))))
	if bh != 0 {
		goto U
	}
	aC = f - 1
	if aC != 0 {
		f = aC
		goto T
	}
	x = 0
g:
	aD = 8 - x
	if aD == 0 {
		n = w
		goto d
	}
	base.MemoryFill(m, x+c, int32(0), aD)
	n = w
d:
	aE = 31
	aF = n >> (uint(aE) % 32)
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aH = int32(uint32(n) >> (uint(aE) % 32))
	y = aH
	r = base.B2i32(1 < uint32(aF^n-aF)) | base.B2i32(7 < uint32(aG))
	z = aG
	A = base.B2i32(aH == k)
	goto s
J:
	az = 1
	T = i >> 31
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i>>(uint(az)%32) ^ T - T
	W = ay
	X = T | az
	e = c + 8
	goto f
K:
	V = 1
	goto L
M:
	be = *(*int32)(unsafe.Add(a, uint32(i+12)))
	bf = *(*int32)(unsafe.Add(a, uint32(i+16)))
	W = be
	X = V
	e = bf
	goto f
O:
	aA = l - 4
	bg = *(*int32)(unsafe.Add(a, uint32(e+aA)))
	if bg == 0 {
		l = aA
		goto N
	}
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	n = aB
	goto d
R:
	w = X
	goto S
V:
	bE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bE
	n = w << 1
	goto d
U:
	if 8 < uint32(f) {
		goto V
	}
	if f == 0 {
		x = f
		goto g
	}
	base.MemoryCopy(m, c, e, f)
	x = f
	goto g
t:
	if A != 0 {
		C = d
		D = r
		goto y
	}
	aI = base.B2i32(r == 0)
	if r == 0 {
		E = d
		Z = aI
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, _consts[46]))
	B = bj
	Y = aI
	goto u
v:
	m.StepsLeft = b - 1
	Fn3962(m, B, 16862085, 0)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bl = m.G1
	if bl == aJ {
		ac = B
		ad = k
		ae = y
		af = Y
		ag = z
		ah = A
		ai = aJ
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bo = base.B2i32(D == 0)
	if D == 0 {
		E = C
		Z = bo
		goto e
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bp&32 != 0 {
		goto W
	}
	aK = -1
X:
	g = aK
	goto a
W:
	aK = 1
	goto X
A:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = k ^ y
	ab = z<<27 | int32(uint32(aL)>>5)
	F = aL & 31
	goto B
C:
	m.StepsLeft = b - 1
	bs = Fn3297(m, E, aa, ab, F)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ac = E
		ad = aa
		ae = ab
		af = F
		ag = z
		ah = A
		ai = 2
		goto b
	}
	aM = bs
	goto D
E:
	m.G0 = c + 16
	m.StepsLeft = b
	return g
}
func Fn3415(m *base.Module, l0 int32) int32 {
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
	aM = *(*int32)(unsafe.Add(a, _consts[47]))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aM
	eI = *(*int64)(unsafe.Add(a, _consts[48]))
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
	cn = Fn4561(m, 48)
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
	cq = Fn4561(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 18076176
	*(*int64)(unsafe.Add(a, uint32(B))) = 770
	aU = B
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	goto s
t:
	am = 1
	m.StepsLeft = b - 1
	cF = Fn7436(m, F, d, am)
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
	Fn3416(m, T, c)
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
	Fn4584(m, cV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, aq)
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
	de = *(*int32)(unsafe.Add(a, _consts[49]))
	ar = de
	goto aG
aH:
	m.StepsLeft = b - 1
	dg = Fn3032(m, ar, W)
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
	dK = Fn7421(m, 18076176, Y)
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
	d0 = Fn7436(m, C, d, bn)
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
	bp = *(*int32)(unsafe.Add(a, _consts[45]))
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
	d6 = Fn4417(m, aw)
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
	av = *(*int32)(unsafe.Add(a, _consts[22]))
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
	d5 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn3416(m, ad, c)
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
	bG = *(*int32)(unsafe.Add(a, _consts[45]))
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
	eo = Fn4417(m, aH)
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
	aG = *(*int32)(unsafe.Add(a, _consts[22]))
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
	en = *(*int32)(unsafe.Add(a, _consts[50]))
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
	Fn3982(m, 16801282, 0)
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
	Fn4584(m, ew)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, aJ)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = c + 16
	m.StepsLeft = b
	return ey
	goto be
}
func Fn3529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, bv, bw, bx, by, bz, i, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var g, j, o, h, aD, aE, aF, aG, aH, bJ, bK, bL, bM, bN, bO, bP int32
	var y, bQ, aI, U, V, bR, W, aJ, bS, bT, z, aK, bU, bV, A, aL int32
	var bW, bX, X, t, bY, bZ, B, C, d, e, D, q, b0, aM, b1, Y int32
	var b2, aN, aO, b3, b4, aP, aQ, Z, E, aa, b5, aR, b6, b7, ab, b8 int32
	var p, u, f, b9, F, ca, cb, cc, cd, aS, aT, ac, aU, v, ce, ad int32
	var cf, G, w, cg, aV, ch, H, ci, cj, ck, cl, cm, I, cn, co, cp int32
	var cq, k, aW, aX, ae, cr, cs, ct, cu, cv, cw, cx, af, cy, cz, aY int32
	var aZ, J, ag, cA, a0, ah, cB, a1, cC, cD, ai, cE, a2, cF, cG, cH int32
	var cI, a3, K, aj, ak, cJ, cK, a4, cL, al, cM, cN, a5, a6, a7, a8 int32
	var cO, cP, cQ, cR, cS, cT, L, cU, cV, cW, a9, ba, cX, bb, s, cY int32
	var am, cZ, an, c0, x, N, c1, bc, c2, O, c3, c4, c5, c6, c7, P int32
	var c8, c9, da, db, l, bd, be, ao, dc, dd, de, df, dg, dh, di, ap int32
	var dj, dk, bf, bg, Q, aq, dl, bh, ar, dm, bi, dn, do, as, dp, bj int32
	var dq, dr, ds, dt, bk, R, at, au, du, dv, bl, dw, av, dx, dy, bm int32
	var bn, bo, bp, dz, dA, dB, dC, dD, dE, S, dF, dG, dH, bq, dI, br int32
	var aw, dJ, bs, dK, bt, T, dL, bu, c, dM, ax, ay, az, aA, aB, aC int32
	var dN, dO, dP, dQ, dR, dS, n, dT, dU, dV int32
	r = 0
	bv = m.G1
	if bv == 2 {
		goto l
	}
	g = l0
	j = l1
	o = l2
	h = l3
	aD = r
	aE = r
	aF = r
	aG = r
	aH = r
m:
	bJ = m.G1
	if bJ == 2 {
		goto n
	}
	y = r
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	U = aD
	V = aE
q:
	bR = m.G1
	if bR == 0 {
		goto r
	}
	C = U
	d = V
	e = aF
	D = aG
	q = aH
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	Z = g
	E = C
	aa = D
u:
	b5 = m.G1
	aR = 0
	if base.B2i32(b5 == aR)|base.B2i32(y == aR) != 0 {
		goto v
	}
	ab = Z
w:
	b8 = m.G1
	if b8 == 0 {
		goto x
	}
	p = ab
	u = E
	f = aa
b:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
	ac = o
	aU = h
	v = u
z:
	ce = m.G1
	if ce == 0 {
		goto A
	}
	G = ac
	w = aU
B:
	cg = m.G1
	if w != 0 {
		goto C
	}
	aV = 1
D:
	if aV != 0 {
		goto E
	}
	s = w
F:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	am = base.B2i32(f&q == 0)
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	x = am
	N = v
J:
	c1 = m.G1
	if x != 0 {
		goto K
	}
	bc = 1
L:
	if bc != 0 {
		goto M
	}
	aw = x
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
	bs = N
P:
	dK = m.G1
	if dK == 0 {
		goto Q
	}
	bt = bs
R:
	T = bt
d:
	dL = m.G1
	if dL != 0 {
		goto S
	}
	bu = 0
T:
	c = bu
a:
	dM = m.G1
	if dM == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 36
	bz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g = bA
	j = bI
	o = bB
	h = bC
	aD = bD
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	goto m
e:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = aC
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aB
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = q
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 36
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
	y = bP
	goto o
p:
	aI = 0
	U = aI
	V = base.B2i32(o|h < aI)
	goto q
r:
	if V != 0 {
		c = U
		goto a
	}
	if o == h {
		goto V
	}
	z = 0
	if o < z {
		A = z
		goto f
	}
	aK = o & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[9]))
	if bU <= aK {
		A = 0
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[10])))
	A = bV
f:
	if h < 0 {
		X = z
		goto g
	}
	aL = h & 16777215
	bW = *(*int32)(unsafe.Add(a, _consts[9]))
	if bW <= aL {
		X = z
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[10])))
	X = bX
g:
	t = 0
	if j == t {
		B = t
		goto c
	}
	if j&3 != 0 {
		B = t
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if bY&31 != 5 {
		B = t
		goto c
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bZ != 0 {
		B = 1
		goto c
	}
	m.StepsLeft = b
	return A
V:
	W = 0
	if h < W {
		c = W
		goto a
	}
	aJ = h & 16777215
	bS = *(*int32)(unsafe.Add(a, _consts[9]))
	if bS <= aJ {
		c = W
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aJ<<4)+uint32(_consts[10])))
	m.StepsLeft = b
	return bT
c:
	C = base.B2i32(g == 0)
	d = A
	e = X
	D = t
	q = B
	goto s
t:
	if C != 0 {
		p = g
		u = C
		f = D
		goto b
	}
	aM = g & 3
	if aM != 0 {
		p = g
		u = aM
		f = D
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	Y = base.B2i32(b1&31 == 5)
	b2 = base.B2i32(q&Y == 0)
	if q&Y == 0 {
		p = g
		u = b2
		f = Y
		goto b
	}
	aN = 1
	aO = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aO != 0 {
		p = g
		u = aO
		f = aN
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if b3 != 1 {
		goto W
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	aP = 0
	aQ = base.B2i32(b4&1 == aP)
	if aQ == aP {
		goto X
	}
	Z = aQ
	E = d
	aa = aN
	goto u
W:
	m.StepsLeft = b
	return e
X:
	m.StepsLeft = b
	return e
v:
	m.StepsLeft = b - 1
	b6 = Fn7511(m, j)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		ax = Z
		ay = o
		az = h
		aA = E
		aB = aa
		aC = 0
		goto e
	}
	ab = b6
	goto w
x:
	if ab != 0 {
		c = E
		goto a
	}
	m.StepsLeft = b
	return e
y:
	F = 0
	ca = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ca != 1 {
		c = F
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d+71))))
	if cb&1 != 0 {
		c = F
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if cc != 1 {
		c = F
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	if cd&1 != 0 {
		c = F
		goto a
	}
	aS = base.B2i32(q == 0)
	if aS&base.B2i32(h == 2) != 0 {
		goto Y
	}
	aT = base.B2i32(f == 0)
	if aT&base.B2i32(o == 2) != 0 {
		goto Z
	}
	ac = base.B2i32(f|q == 0)
	aU = aT
	v = aS
	goto z
Y:
	m.StepsLeft = b
	return d
Z:
	m.StepsLeft = b
	return e
A:
	if ac != 0 {
		T = v
		goto d
	}
	if f != 0 {
		goto aa
	}
	ad = j
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	G = ad
	w = cf & 3145728
	goto B
aa:
	ad = p
	goto ab
C:
	aV = cg
	goto D
E:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(y == 1) != 0 {
		goto ac
	}
	bb = w
ad:
	s = bb
	goto F
ac:
	H = 0
	ci = m.G1
	if ci == 2 {
		goto ae
	}
	k = G
	aW = H
	aX = H
	ae = H
af:
	cr = m.G1
	if cr == 2 {
		goto ag
	}
	af = H
ah:
	cy = m.G1
	if cy == 0 {
		goto ai
	}
	J = aW
	ag = aX
aj:
	cA = m.G1
	if J != 0 {
		goto ak
	}
	a0 = 1
al:
	ah = 0
	cB = m.G1
	if base.B2i32(cB == ah)|base.B2i32(af == ah) != 0 {
		goto am
	}
	a1 = ah
an:
	if a1 != 0 {
		goto ao
	}
	ai = ag
ap:
	cE = m.G1
	if cE == 0 {
		goto aq
	}
	K = J
	aj = ai
	ak = ae
ar:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(af == 1) != 0 {
		goto as
	}
	al = K
at:
	cM = m.G1
	if cM == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ba = 1
	cX = m.G1
	if cX == ba {
		ax = p
		ay = G
		az = w
		aA = v
		aB = f
		aC = ba
		goto e
	}
	bb = a9
	goto ad
ae:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 16
	cm = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	co = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k = cn
	aW = cq
	aX = co
	ae = cp
	goto af
i:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = a8
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(L))) = k
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = a6
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a7
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	a9 = 0
	goto h
ag:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	af = cx
	goto ah
ai:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	aY = 127
	aZ = int32(uint32(cz)>>22) & aY
	J = base.B2i32(aZ != aY)
	ag = aZ
	goto aj
ak:
	a0 = cA
	goto al
am:
	a1 = a0
	goto an
ao:
	m.StepsLeft = b - 1
	cC = Fn3537(m, k)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		a5 = J
		a6 = ag
		a7 = ae
		a8 = 0
		goto i
	}
	ai = cC
	goto ap
aq:
	a2 = k + 16
	m.StepsLeft = b - 1
	cF = Fn3544(m, ai)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if cH&32 != 0 {
		goto av
	}
	a3 = a2
aw:
	K = a3
	aj = cF
	ak = cG
	goto ar
av:
	cI = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = cI
	goto aw
as:
	m.StepsLeft = b - 1
	cK = Fn7509(m, K, ak, aj)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cL = m.G1
	if cL == a4 {
		a5 = K
		a6 = aj
		a7 = ak
		a8 = a4
		goto i
	}
	al = cK
	goto at
au:
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = cN&-3145729 | al
	a9 = al
	goto h
G:
	am = G
	goto H
I:
	if am != 0 {
		bs = v
		goto P
	}
	if f != 0 {
		goto ax
	}
	an = p
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	x = c0 & 3145728
	N = an
	goto J
ax:
	an = j
	goto ay
K:
	bc = c1
	goto L
M:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(y == 2) != 0 {
		goto az
	}
	br = x
aA:
	aw = br
	goto N
az:
	O = 0
	c3 = m.G1
	if c3 == 2 {
		goto aB
	}
	l = N
	bd = O
	be = O
	ao = O
aC:
	dc = m.G1
	if dc == 2 {
		goto aD
	}
	ap = O
aE:
	dj = m.G1
	if dj == 0 {
		goto aF
	}
	Q = bd
	aq = be
aG:
	dl = m.G1
	if Q != 0 {
		goto aH
	}
	bh = 1
aI:
	ar = 0
	dm = m.G1
	if base.B2i32(dm == ar)|base.B2i32(ap == ar) != 0 {
		goto aJ
	}
	bi = ar
aK:
	if bi != 0 {
		goto aL
	}
	as = aq
aM:
	dp = m.G1
	if dp == 0 {
		goto aN
	}
	R = Q
	at = as
	au = ao
aO:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(ap == 1) != 0 {
		goto aP
	}
	av = R
aQ:
	dx = m.G1
	if dx == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = m.G1
	if dI == 1 {
		ax = p
		ay = x
		az = s
		aA = N
		aB = f
		aC = 2
		goto e
	}
	br = bq
	goto aA
aB:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 16
	c7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(P)))
	c9 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	da = *(*int32)(unsafe.Add(a, uint32(P)+12))
	db = *(*int32)(unsafe.Add(a, uint32(P)+4))
	l = c8
	bd = db
	be = c9
	ao = da
	goto aC
k:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bp
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(S))) = l
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = bo
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 16
	bq = 0
	goto j
aD:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	ap = di
	goto aE
aF:
	dk = *(*int32)(unsafe.Add(a, uint32(l)))
	bf = 127
	bg = int32(uint32(dk)>>22) & bf
	Q = base.B2i32(bg != bf)
	aq = bg
	goto aG
aH:
	bh = dl
	goto aI
aJ:
	bi = bh
	goto aK
aL:
	m.StepsLeft = b - 1
	dn = Fn3537(m, l)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bm = Q
		bn = aq
		bo = ao
		bp = 0
		goto k
	}
	as = dn
	goto aM
aN:
	bj = l + 16
	m.StepsLeft = b - 1
	dq = Fn3544(m, as)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if ds&32 != 0 {
		goto aS
	}
	bk = bj
aT:
	R = bk
	at = dq
	au = dr
	goto aO
aS:
	dt = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dt
	goto aT
aP:
	m.StepsLeft = b - 1
	dv = Fn7509(m, R, au, at)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dw = m.G1
	if dw == bl {
		bm = R
		bn = at
		bo = au
		bp = bl
		goto k
	}
	av = dv
	goto aQ
aR:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = dy&-3145729 | av
	bq = av
	goto j
O:
	if aw != s {
		goto aU
	}
	if s != 1048576 {
		T = d
		goto d
	}
	c = d
	goto a
aU:
	if s == 1048576 {
		c = e
		goto a
	}
	if aw != 1048576 {
		T = d
		goto d
	}
	c = d
	goto a
Q:
	if s == 1048576 {
		c = e
		goto a
	}
	bt = e
	goto R
S:
	bu = T
	goto T
U:
	m.StepsLeft = b
	return c
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	cP = *(*int64)(unsafe.Add(a, _consts[51]))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cP
	bm = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bm)
	bn = int32(*(*uint16)(unsafe.Add(a, _consts[53])))
	*(*uint16)(unsafe.Add(a, uint32(c)+13)) = uint16(bn)
	bo = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(bo)
	cQ = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cQ
	cR = *(*int64)(unsafe.Add(a, _consts[56]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR
	cS = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cS
	bp = int32(*(*uint16)(unsafe.Add(a, _consts[58])))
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
	bi = *(*int32)(unsafe.Add(a, _consts[59]))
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
		D = 18731348
		goto d
	default:
	case 6:
		goto aa
	}
	if e&1 != 0 {
		goto ab
	}
	ay = 18732892
ac:
	D = ay
	goto d
aa:
	D = 18731344
	goto d
ab:
	ay = 18731276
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
	aC = 17960992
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
	bM = Fn6617(m)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[60]))
	I = base.B2i32(U == aJ)
	J = aJ
	goto ao
ap:
	if I == 0 {
		goto aA
	}
aB:
	bS = *(*int32)(unsafe.Add(a, _consts[61]))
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
	bU = Fn9797(m, A, ap, w, V)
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
	bY = Fn7512(m, W, w)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[62]))
	ar = b1
	as = H + 12
	goto ax
ay:
	aL = 1
	m.StepsLeft = b - 1
	b3 = Fn8681(m, X, ar, aL, as)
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
	ci = Fn7534(m, h, v, k)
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
	Fn4084(m, e, h, l, C, i, y, T)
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
	Fn4085(m, ae, x, h, aO, y)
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
	Fn4086(m, ag, x, g, h, af)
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
	Fn4086(m, P, x, g, h, O)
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
	Fn4085(m, ai, x, h, 0, y)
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
	Fn4084(m, L, h, N, C, 0, y, T)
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
func Fn4186(m *base.Module, l0 int32) int32 {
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
	Fn7533(m, c)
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
	x = 17961296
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
	Fn3988(m, W, x)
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
	Fn3989(m, t, ap)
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
	bm = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn4436(m, c, e)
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
	br = *(*int32)(unsafe.Add(a, _consts[63]))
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
	Fn3962(m, ac, 16993223, ab)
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
	Fn4072(m, z)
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
	dm = *(*int32)(unsafe.Add(a, _consts[63]))
	aE = dm
	goto aX
aY:
	bw = 0
	m.StepsLeft = b - 1
	Fn3962(m, aE, 16778568, bw)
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
	dE = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(dE) <= uint32(I) {
		aL = af
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, _consts[65]))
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
	Fn3962(m, ad, 16993371, ah)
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
	bE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bE
	dR = *(*int32)(unsafe.Add(a, uint32(bE+8)))
	m.StepsLeft = b - 1
	bF = Fn8574(m, dR)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn4436(m, j, i)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[63]))
	al = d3
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3962(m, al, 16871731, d)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[63]))
	aW = d8
	aX = d + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3962(m, aW, 16993255, aX)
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
func Fn4354(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, cM, cN, cO, cP, cQ, y, cR, cS, cT, cU, cV, c, d, bB, bC int32
	var ab, cW, cX, cY, cZ, c0, c1, c2, f, c3, c4, aT, s, g, c5, ac int32
	var ad, ae, c6, bD, aU, c7, bE, c8, c9, af, da, bF, bG, bH, aV, db int32
	var z, A, dc, bI, dd, de, bJ, df, aW, dg, B, dh, aX, di, dj, dk int32
	var dl, dm, C, dn, do, dp, dq, dr, ag, aY, aZ, a0, a1, ds, dt, du int32
	var dv, dw, dx, dy, dz, bK, bL, dA, dB, bM, dC, dD, dE, dF, dG, dH int32
	var dI, D, dJ, dK, dL, bN, dM, a2, dN, ah, dO, a3, dP, dQ, dR, dS int32
	var dT, bO, dU, dV, ai, bP, dW, dX, dY, dZ, d0, d1, d2, bQ, d3, bR int32
	var o, bS, d4, d5, d6, bT, d7, d8, a4, d9, bU, ea, eb, ec, ed, ee int32
	var ef, eg, bV, eh, ei, ej, bW, ek, bX, el, em, bY, aj, a5, p, en int32
	var ak, eo, ep, eq, er, es, al, et, eu, ev, ew, e, bZ, b0, E, ex int32
	var ey, ez, eA, eB, eC, eD, t, eE, eF, b1, b2, am, a6, eG, b3, a7 int32
	var eH, b4, eI, eJ, n, eK, an, eL, ao, b5, b6, F, a8, eM, eN, b7 int32
	var eO, G, eP, eQ, eR, ap, aq, eS, eT, eU, b8, q, u, v, w, eV int32
	var eW, eX, ar, eY, eZ, e0, b9, e1, H, I, J, K, L, e2, e3, e4 int32
	var e5, e6, e7, as, e8, e9, fa, ca, fb, a9, fc, at, au, ba, fd, av int32
	var fe, ff, fg, fh, fi, bb, fj, fk, fl, N, cb, cc, fm, fn, fo, fp int32
	var fq, fr, fs, O, ft, fu, cd, ce, r, cf, P, fv, fw, fx, cg, fy int32
	var fz, bc, fA, aw, fB, Q, fC, fD, ch, fE, ax, fF, ci, fG, ay, fH int32
	var fI, fJ, bd, fK, be, fL, fM, fN, az, aA, aB, fO, fP, fQ, fR, fS int32
	var fT, bf, fU, fV, fW, cj, fX, aC, fY, x, fZ, aD, f0, f1, f2, f3 int32
	var f4, R, f5, f6, f7, f8, f9, S, bg, ck, cl, aE, ga, gb, gc, gd int32
	var ge, gf, gg, aF, gh, gi, cm, aG, T, gj, U, gk, cn, co, gl, gm int32
	var bh, gn, aH, cp, gp, gq, aI, aJ, gr, gs, cq, gt, cr, aK, cs, ct int32
	var gu, cu, bi, bj, gv, gw, aL, gx, gy, gz, cv, cw, gA, bk, bl, bm int32
	var bn, gB, gC, gD, gE, gF, gG, V, gH, gI, gJ, cx, gK, aM, gL, cy int32
	var gM, cz, cA, bo, aN, aO, gN, aP, bp, bq, gO, gP, gQ, cB, gR, cC int32
	var gS, br, cD, gT, W, X, Y, gU, gV, gW, cE, bs, bt, gX, gY, gZ int32
	var aQ, aR, g0, g1, g2, g3, g4, g5, bu, g6, g7, g8, aS, bv, bw, g9 int32
	var ha, hb, hc, hd, he, hf, bx, hg, cF, hh, hi, by, hj, cG, hk, hl int32
	var cH, cI, hm, hn, ho, hp, hq, hr, bz, hs, ht, hu, hv, hw, bA, cJ int32
	var cK, cL, hx, hy, hz, h, i, j, k, l, hA, hB, hC, hD, hE, hF int32
	var Z, hG, hH, hI int32
	aa = 0
	cM = m.G1
	if cM == 2 {
		goto p
	}
	c = l0
	d = l1
	bB = aa
	bC = aa
	ab = aa
q:
	cW = m.G1
	if cW == 2 {
		goto r
	}
	f = aa
s:
	c3 = m.G1
	if c3 == 0 {
		goto t
	}
	s = bB
	g = bC
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	ad = s
	ae = ab
w:
	c6 = m.G1
	if ad != 0 {
		goto x
	}
	bD = 1
y:
	aU = 0
	c7 = m.G1
	if base.B2i32(c7 == aU)|base.B2i32(f == aU) != 0 {
		goto z
	}
	bE = aU
A:
	if bE != 0 {
		goto B
	}
C:
	c9 = m.G1
	if c9 != 0 {
		goto D
	}
	af = base.B2i32(d == 0)
E:
	da = m.G1
	if da == 0 {
		goto F
	}
	z = af
	A = ae
G:
	dc = m.G1
	if A != 0 {
		goto H
	}
	bI = 1
I:
	if bI != 0 {
		goto J
	}
	B = A
K:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	a2 = d
M:
	dN = m.G1
	if dN == 0 {
		goto N
	}
	ah = a2
O:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(f == 3) != 0 {
		goto P
	}
	bX = ah
Q:
	el = m.G1
	if el == 0 {
		goto R
	}
	bY = bX
S:
	aj = bY
	a5 = z
	p = B
T:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	a9 = aj
V:
	fc = m.G1
	if fc == 0 {
		goto W
	}
	au = a9
	ba = a5
X:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(f == 5) != 0 {
		goto Y
	}
	aC = au
Z:
	fY = m.G1
	if fY != 0 {
		goto aa
	}
	x = g + 8
ab:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
	aM = aC
ad:
	gL = m.G1
	if gL == 0 {
		goto ae
	}
	bo = aM
	aN = x
	aO = p
af:
	gN = m.G1
	if gN == 0 {
		goto ag
	}
	bq = bo
ah:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
aj:
	gQ = m.G1
	if gQ == 0 {
		goto ak
	}
	cB = bq
al:
	gR = m.G1
	if gR == 0 {
		goto am
	}
	W = cB
	X = aN
	Y = aO
e:
	gU = m.G1
	if base.B2i32(gU == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
ao:
	gW = m.G1
	if gW == 0 {
		goto ap
	}
	cE = W
	bs = X
	bt = Y
aq:
	gX = m.G1
	if gX == 0 {
		goto ar
	}
	aQ = c
	aR = cE
as:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
au:
	hw = m.G1
	if hw == 0 {
		goto av
	}
	bA = aQ
	cJ = aR
	cK = bs
	cL = bt
aw:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
ay:
	hz = m.G1
	if hz == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(y)))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = cR
	d = cV
	bB = cS
	bC = cT
	ab = cU
	goto q
a:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = l
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = h
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = k
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 20
	m.StepsLeft = b
	return 0
r:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	f = c2
	goto s
t:
	c4 = m.G0
	aT = c4 - 160
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+156)) = d
	s = base.B2i32(c == 0)
	g = aT
	goto u
v:
	if s != 0 {
		W = d
		X = s
		Y = ab
		goto e
	}
	if c&3 != 0 {
		W = d
		X = s
		Y = ab
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac&2048 != 0 {
		W = d
		X = s
		Y = ac
		goto e
	}
	ad = base.B2i32(ac&16415 != 16389)
	ae = ac
	goto w
x:
	bD = c6
	goto y
z:
	bE = bD
	goto A
B:
	m.StepsLeft = b - 1
	Fn7533(m, c)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		h = c
		i = d
		j = ad
		k = ae
		l = 0
		goto a
	}
	goto C
D:
	af = ad
	goto E
F:
	if af != 0 {
		aV = af
		goto g
	}
	bF = d & 3
	if bF != 0 {
		aV = bF
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	bH = base.B2i32(bG&31 == 5)
	if bG&31 == 5 {
		aj = d
		a5 = bH
		p = ae
		goto T
	}
	aV = bH
g:
	db = *(*int32)(unsafe.Add(a, _consts[66]))
	z = aV
	A = db
	goto G
H:
	bI = dc
	goto I
J:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(f == 1) != 0 {
		goto aA
	}
	aW = A
aB:
	dg = m.G1
	if dg == 0 {
		goto aC
	}
aD:
	B = aW
	goto K
aA:
	m.StepsLeft = b - 1
	de = Fn7908(m, 16856143, 7)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	df = m.G1
	if df == bJ {
		h = c
		i = d
		j = z
		k = A
		l = bJ
		goto a
	}
	aW = de
	goto aB
aC:
	*(*int32)(unsafe.Add(a, _consts[66])) = aW
	goto aD
L:
	aX = 0
	di = m.G1
	if di == 2 {
		goto aE
	}
	ag = d
	aY = B
	aZ = aX
	a0 = aX
	a1 = d
aF:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	bK = aX
aH:
	if base.B2i32(ds == 0)|base.B2i32(bK == 0) != 0 {
		goto aI
	}
	bM = ag
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		h = c
		i = d
		j = z
		k = B
		l = 2
		goto a
	}
	a2 = bN
	goto M
aE:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(C)))
	do = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(C)+16))
	ag = dn
	aY = do
	aZ = dp
	a0 = dq
	a1 = dr
	goto aF
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = bL
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = a1
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	bN = 0
	goto h
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bK = dz
	goto aH
aI:
	bL = 0
	m.StepsLeft = b - 1
	dA = Fn8606(m, ag, aY, aZ, a0, a1, bL)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bM = dA
	goto aJ
aK:
	bN = bM
	goto h
N:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2
	ah = g + 8
	goto O
P:
	a3 = 0
	dP = m.G1
	if dP == 2 {
		goto aM
	}
	ai = ah
	bP = a3
aN:
	dW = m.G1
	if dW == 2 {
		goto aO
	}
	bQ = a3
aP:
	d3 = m.G1
	if d3 == 0 {
		goto aQ
	}
	o = bP
	bS = a3
aR:
	d4 = m.G1
	if d4 == 0 {
		goto aS
	}
aT:
	d6 = m.G1
	bT = 0
	if base.B2i32(d6 == bT)|base.B2i32(bQ == bT) != 0 {
		goto aU
	}
	a4 = o
aV:
	d9 = m.G1
	if d9 == 0 {
		goto aW
	}
aX:
	bU = a4
aY:
	ea = m.G1
	if ea == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ek = m.G1
	if ek == 1 {
		h = c
		i = ah
		j = z
		k = B
		l = 3
		goto a
	}
	bX = bW
	goto Q
aM:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 8
	dT = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(bO)))
	dV = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	ai = dU
	bP = dV
	goto aN
a0:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ai
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = o
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 8
	bW = 0
	goto i
aO:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bQ = d2
	goto aP
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(ai)))
	o = bR
	bS = base.B2i32(bR == 0)
	goto aR
aS:
	if bS != 0 {
		goto j
	}
	if o&3 != 0 {
		goto j
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if d5&31 == 5 {
		bU = o
		goto aY
	}
j:
	goto aT
aU:
	m.StepsLeft = b - 1
	d7 = Fn6063(m, o, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto a0
	}
	a4 = d7
	goto aV
aW:
	*(*int32)(unsafe.Add(a, uint32(ai))) = a4
	goto aX
aZ:
	bW = bU
	goto i
R:
	em = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bY = em
	goto S
U:
	ak = 0
	eo = m.G1
	if eo == 2 {
		goto a1
	}
	e = aj
	bZ = ak
	b0 = ak
	E = ak
a2:
	ex = m.G1
	if ex == 2 {
		goto a3
	}
	t = ak
a4:
	eE = m.G1
	if eE == 0 {
		goto a5
	}
	am = bZ
	a6 = b0
a6:
	eG = m.G1
	if am != 0 {
		goto a7
	}
	b3 = 1
a8:
	a7 = 0
	eH = m.G1
	if base.B2i32(eH == a7)|base.B2i32(t == a7) != 0 {
		goto a9
	}
	b4 = a7
ba:
	if b4 != 0 {
		goto bb
	}
	n = a6
bc:
	eK = m.G1
	if eK != 0 {
		goto bd
	}
	an = base.B2i32(n&-3 == 0)
be:
	eL = m.G1
	if eL == 0 {
		goto bf
	}
	F = an
	a8 = E
bg:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(t == 1) != 0 {
		goto bh
	}
	G = a8
bi:
	eP = m.G1
	if eP == 0 {
		goto bj
	}
	ap = F
	aq = n
bk:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(t == 2) != 0 {
		goto bl
	}
	b8 = e
bm:
	q = b8
	u = ap
	v = aq
	w = G
c:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(t == 3) != 0 {
		goto bn
	}
	ar = q
bo:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(t == 4) != 0 {
		goto bp
	}
	b9 = ar
bq:
	e1 = m.G1
	if e1 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fb = m.G1
	if fb == 1 {
		h = c
		i = aj
		j = a5
		k = p
		l = 4
		goto a
	}
	a9 = ca
	goto V
a1:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 16
	es = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(al)))
	eu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(al)+8))
	e = et
	bZ = eu
	b0 = ew
	E = ev
	goto a2
b:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = L
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(as))) = H
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = K
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 16
	ca = 0
	goto k
a3:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	t = eD
	goto a4
a5:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = 127
	b2 = int32(uint32(eF)>>22) & b1
	am = base.B2i32(b2 != b1)
	a6 = b2
	goto a6
a7:
	b3 = eG
	goto a8
a9:
	b4 = b3
	goto ba
bb:
	m.StepsLeft = b - 1
	eI = Fn3537(m, e)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		H = e
		I = am
		J = a6
		K = E
		L = 0
		goto b
	}
	n = eI
	goto bc
bd:
	an = am
	goto be
bf:
	if an != 0 {
		q = e
		u = an
		v = n
		w = E
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
	if ao == n {
		q = e
		u = ao
		v = n
		w = E
		goto c
	}
	m.StepsLeft = b - 1
	b5 = Fn3590(m)
	a = m.M
	b = m.StepsLeft
	b6 = base.B2i32(b5 == 0)
	if b5 == 0 {
		q = e
		u = ao
		v = n
		w = b6
		goto c
	}
	F = ao
	a8 = b6
	goto bg
bh:
	m.StepsLeft = b - 1
	eN = Fn7511(m, e)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	eO = m.G1
	if eO == b7 {
		H = e
		I = F
		J = n
		K = a8
		L = b7
		goto b
	}
	G = eN
	goto bi
bj:
	if G != 0 {
		q = e
		u = F
		v = n
		w = G
		goto c
	}
	m.StepsLeft = b - 1
	eQ = Fn3544(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eR = Fn3544(m, F)
	a = m.M
	b = m.StepsLeft
	ap = eR
	aq = eQ
	goto bk
bl:
	m.StepsLeft = b - 1
	eT = Fn7535(m, e, aq, ap)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		H = e
		I = ap
		J = aq
		K = G
		L = 2
		goto b
	}
	b8 = eT
	goto bm
bn:
	m.StepsLeft = b - 1
	eW = Fn4253(m, q)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		H = q
		I = u
		J = v
		K = w
		L = 3
		goto b
	}
	ar = eW
	goto bo
bp:
	m.StepsLeft = b - 1
	eZ = Fn7541(m, ar)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		H = ar
		I = u
		J = v
		K = w
		L = 4
		goto b
	}
	b9 = eZ
	goto bq
br:
	ca = b9
	goto k
W:
	at = g + 156
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(at))) = a9
	au = at
	ba = at
	goto X
Y:
	av = 0
	fe = m.G1
	if fe == 2 {
		goto bs
	}
	N = au
	cb = av
	cc = av
bt:
	fm = m.G1
	if fm == 2 {
		goto bu
	}
	O = av
bv:
	ft = m.G1
	if ft == 0 {
		goto bw
	}
	r = cb
	cf = av
	P = cc
bx:
	fv = m.G1
	if fv == 0 {
		goto by
	}
bz:
	fx = m.G1
	cg = 0
	if base.B2i32(fx == cg)|base.B2i32(O == cg) != 0 {
		goto bA
	}
	bc = r
bB:
	fA = m.G1
	if fA == 0 {
		goto bC
	}
bD:
	aw = bc
bE:
	fB = m.G1
	if fB != 0 {
		goto bF
	}
	Q = P + 12
bG:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(O == 1) != 0 {
		goto bH
	}
	ax = aw
bI:
	fF = m.G1
	if fF == 0 {
		goto bJ
	}
	ay = ax
bK:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(O == 2) != 0 {
		goto bL
	}
bM:
	fJ = m.G1
	if fJ == 0 {
		goto bN
	}
	bd = ay
bO:
	fK = m.G1
	if fK == 0 {
		goto bP
	}
	be = bd
bQ:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(O == 3) != 0 {
		goto bR
	}
bS:
	fN = m.G1
	if fN == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fX = m.G1
	if fX == 1 {
		h = c
		i = au
		j = ba
		k = p
		l = 5
		goto a
	}
	aC = cj
	goto Z
bs:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 12
	fi = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(bb)))
	fk = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	N = fj
	cb = fk
	cc = fl
	goto bt
d:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aB
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = az
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = P
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 12
	cj = 0
	goto l
bu:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	O = fs
	goto bv
bw:
	fu = m.G0
	cd = fu - 16
	m.G0 = cd
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	r = ce
	cf = base.B2i32(ce == 0)
	P = cd
	goto bx
by:
	if cf != 0 {
		goto m
	}
	if r&3 != 0 {
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(r)))
	if fw&31 == 5 {
		aw = r
		goto bE
	}
m:
	goto bz
bA:
	m.StepsLeft = b - 1
	fy = Fn6063(m, r, 5, 16860276, 3377)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		az = N
		aA = r
		aB = 0
		goto d
	}
	bc = fy
	goto bB
bC:
	*(*int32)(unsafe.Add(a, uint32(N))) = bc
	goto bD
bF:
	Q = N
	goto bG
bH:
	m.StepsLeft = b - 1
	fD = Fn7583(m, aw, Q)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fE = m.G1
	if fE == ch {
		az = Q
		aA = aw
		aB = ch
		goto d
	}
	ax = fD
	goto bI
bJ:
	if ax != 0 {
		bd = ax
		goto bO
	}
	ci = *(*int32)(unsafe.Add(a, _consts[68]))
	fG = *(*int32)(unsafe.Add(a, uint32(P)+12))
	if fG != 0 {
		be = ci
		goto bQ
	}
	ay = ci
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn3962(m, ay, 16867534, 0)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		az = Q
		aA = ay
		aB = 2
		goto d
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.G0 = P + 16
	cj = bd
	goto l
bR:
	m.StepsLeft = b - 1
	Fn3962(m, be, 16831703, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		az = Q
		aA = be
		aB = 3
		goto d
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	x = ba
	goto ab
ac:
	aD = 0
	f0 = m.G1
	if f0 == 2 {
		goto bU
	}
	S = aC
	bg = x
	ck = aD
	cl = aD
	aE = aD
bV:
	ga = m.G1
	if ga == 2 {
		goto bW
	}
	aF = aD
bX:
	gh = m.G1
	if gh == 0 {
		goto bY
	}
	aG = ck
	T = cl
bZ:
	gj = m.G1
	if gj == 0 {
		goto b0
	}
	U = aG
b1:
	gk = m.G1
	cn = 0
	if base.B2i32(gk == cn)|base.B2i32(aF == cn) != 0 {
		goto b2
	}
	bh = S
b3:
	gn = m.G1
	if gn == 0 {
		aK = bh
		cs = U
		ct = aE
		goto b4
	}
	aH = bh
	cp = U
b5:
	gp = m.G1
	if gp == 0 {
		goto b6
	}
	aI = cp
	aJ = aE
b7:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(aF == 1) != 0 {
		goto b8
	}
	cr = aH
b9:
	aK = cr
	cs = aI
	ct = aJ
b4:
	gu = m.G1
	if gu == 0 {
		goto ca
	}
	bi = cs
	bj = ct
cb:
	gv = m.G1
	if gv == 0 {
		goto cc
	}
	aL = bi
cd:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aF == 2) != 0 {
		goto ce
	}
	cv = aL
cf:
	cw = cv
cg:
	gA = m.G1
	if gA == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gK = m.G1
	if gK == 1 {
		h = c
		i = aC
		j = x
		k = p
		l = 6
		goto a
	}
	aM = cx
	goto ad
bU:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 20
	f4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(R)))
	f6 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f8 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = f5
	bg = f9
	ck = f6
	cl = f7
	aE = f8
	goto bV
f:
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = bn
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 4
	gG = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(V))) = bk
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = bm
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 20
	cx = 0
	goto n
bW:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 4
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	aF = gg
	goto bX
bY:
	gi = m.G0
	cm = gi - 16
	m.G0 = cm
	aG = 0
	T = cm
	goto bZ
b0:
	if aG != 0 {
		aH = S
		cp = aG
		goto b5
	}
	U = T + 12
	goto b1
b2:
	co = 1
	m.StepsLeft = b - 1
	gl = Fn9697(m, S, U, 18896788, 18896792, co)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == co {
		bk = S
		bl = U
		bm = aE
		bn = 0
		goto f
	}
	bh = gl
	goto b3
b6:
	gq = *(*int32)(unsafe.Add(a, _consts[69]))
	aI = T + 12
	aJ = gq
	goto b7
b8:
	m.StepsLeft = b - 1
	gs = Fn9716(m, aH, aI, 18896788, aJ)
	a = m.M
	b = m.StepsLeft
	cq = 1
	gt = m.G1
	if gt == cq {
		bk = aH
		bl = aI
		bm = aJ
		bn = cq
		goto f
	}
	cr = gs
	goto b9
ca:
	cu = -1
	bi = cu
	bj = base.B2i32(aK != cu)
	goto cb
cc:
	if bj != 0 {
		gw = *(*int32)(unsafe.Add(a, _consts[70]))
		aL = gw
		goto cd
	}
	*(*int32)(unsafe.Add(a, _consts[20])) = 44
	cw = bi
	goto cg
ce:
	m.StepsLeft = b - 1
	gy = Fn9689(m, aK, aL, bg, 0)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bk = aK
		bl = aL
		bm = bj
		bn = 2
		goto f
	}
	cv = gy
	goto cf
ch:
	m.G0 = T + 16
	cx = cw
	goto n
ae:
	cy = base.B2i32(aM == -1)
	if aM == -1 {
		cE = cy
		bs = x
		bt = p
		goto aq
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)))
	if gM&31 != 12 {
		bA = c
		cJ = cy
		cK = x
		cL = p
		goto aw
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cA = cz & -2
	bo = cA
	aN = cA
	aO = cz
	goto af
ag:
	aP = bo
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == 17961384 {
		cB = aP
		goto al
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aP+52)))
	if bp != 0 {
		aP = bp
		goto ci
	}
	bq = bp
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3988(m, aN, 17961384)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		h = c
		i = bq
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	cC = c + 20
	if aO&1 == 0 {
		goto cj
	}
	br = cC
ck:
	cD = 144
	base.MemoryCopy(m, br, g+8, cD)
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(br+cD))) = uint8(gT)
	m.G0 = g + 160
	m.StepsLeft = b
	return 2
cj:
	gS = *(*int32)(unsafe.Add(a, uint32(cC)))
	br = gS
	goto ck
an:
	m.StepsLeft = b - 1
	Fn4072(m, c)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		h = c
		i = W
		j = X
		k = Y
		l = 8
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	gY = *(*int32)(unsafe.Add(a, uint32(g)+156))
	gZ = *(*int32)(unsafe.Add(a, _consts[20]))
	aQ = gZ
	aR = gY
	goto as
at:
	g1 = m.G1
	if g1 == 2 {
		goto cl
	}
	aS = 16794143
	bv = aQ
	bw = aR
cm:
	g9 = m.G1
	if g9 == 2 {
		goto cn
	}
	bx = 0
co:
	hg = m.G1
	cF = 0
	if base.B2i32(hg == cF)|base.B2i32(bx == cF) != 0 {
		goto cp
	}
	by = aS
cq:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(bx == 1) != 0 {
		goto cr
	}
cs:
	hl = m.G1
	if hl == 0 {
		goto ct
	}
cu:
	hv = m.G1
	if hv == 1 {
		h = aQ
		i = aR
		j = bs
		k = bt
		l = 9
		goto a
	}
	goto au
cl:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 12
	g5 = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	aS = g6
	bv = g7
	bw = g8
	goto cm
o:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = cI
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = cH
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = bw
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 12
	goto cu
cn:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	bx = hf
	goto co
cp:
	m.StepsLeft = b - 1
	hh = Fn4068(m, aS, bv, bw)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		cH = aS
		cI = 0
		goto o
	}
	by = hh
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn4091(m, by)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hk = m.G1
	if hk == cG {
		cH = by
		cI = cG
		goto o
	}
	goto cs
ct:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn3989(m, bA, 16798681)
	a = m.M
	b = m.StepsLeft
	hy = m.G1
	if hy == 1 {
		h = bA
		i = cJ
		j = cK
		k = cL
		l = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5043(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var n, aJ, aK, aL, aM, aN, o, aO, aP, aQ, aR, aS, e, af, p, h int32
	var ag, aT, aU, aV, aW, aX, aY, aZ, i, a0, a1, ah, j, A, a2, a3 int32
	var ai, a4, q, B, a5, aj, a6, ak, a7, a8, r, a9, C, ba, D, al int32
	var bb, bc, am, V, an, bd, be, E, F, G, bf, s, bg, bh, bi, bj int32
	var bk, k, bl, bm, bn, bo, bp, bq, H, I, J, ao, W, ap, br, bs int32
	var bt, bu, bv, bw, bx, X, by, bz, aq, K, L, bA, ar, bB, bC, t int32
	var bD, bE, as, at, bF, bG, au, bH, N, bI, av, bJ, aw, bK, ax, bL int32
	var ay, Y, bM, az, aA, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV, aB int32
	var aC, bW, aD, bX, Z, O, u, bY, bZ, b, b0, b1, b2, P, b3, aa int32
	var Q, ab, b4, b5, b6, c, b7, ac, b8, aE, R, aF, aG, b9, S, T int32
	var U, ca, cb, cc, v, w, x, y, cd, ce, cf, cg, ch, ci, z, cj int32
	var ck, cl int32
	var aH, f, ad, cm, aI, g, ae, cn int64
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	e = l0
	af = n
	p = n
	h = n
	ag = n
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	i = n
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	j = af
	A = ag
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	q = j
	B = p
n:
	a5 = m.G1
	if q != 0 {
		goto o
	}
	aj = 1
p:
	if aj != 0 {
		goto q
	}
	aa = q
	Q = B
	ab = h
r:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(i == 3) != 0 {
		goto s
	}
	c = aa
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	aE = ab
v:
	R = c
	aF = Q
	aG = aE
w:
	b9 = m.G1
	if b9 == 0 {
		goto x
	}
	S = R
	T = aF
	U = aG
b:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(i == 4) != 0 {
		goto y
	}
z:
	cc = m.G1
	if cc == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e = aO
	af = aS
	p = aP
	h = aQ
	ag = aR
	goto h
a:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(z))) = e
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = A
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 20
	m.StepsLeft = d
	return 0
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	i = aZ
	goto j
k:
	a1 = m.G0
	ah = a1 - 16
	m.G0 = ah
	j = base.B2i32(e == 0)
	A = ah
	goto l
m:
	if j != 0 {
		S = j
		T = p
		U = h
		goto b
	}
	if e&3 != 0 {
		S = j
		T = p
		U = h
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3&31 != 11 {
		S = j
		T = p
		U = h
		goto b
	}
	ai = e + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	q = base.B2i32(a4 == 0)
	B = ai
	goto n
o:
	aj = a5
	goto p
q:
	a6 = m.G1
	ak = 0
	if base.B2i32(a6 == ak)|base.B2i32(i == ak) != 0 {
		goto B
	}
	r = q
C:
	a9 = m.G1
	if a9 != 0 {
		goto D
	}
	C = base.B2i32(r == 0)
E:
	ba = m.G1
	if ba == 0 {
		goto F
	}
	E = r
	F = C
	G = h
G:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 1) != 0 {
		goto H
	}
	aD = F
I:
	bX = m.G1
	if bX == 0 {
		goto J
	}
K:
	Z = E
	O = aD
	u = G
c:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	b = Z
M:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(i == 2) != 0 {
		goto N
	}
O:
	b2 = m.G1
	if b2 == 0 {
		goto P
	}
	aa = b
	Q = O
	ab = u
	goto r
B:
	m.StepsLeft = d - 1
	a7 = Fn5026(m, e)
	a = m.M
	d = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		v = q
		w = B
		x = h
		y = 0
		goto a
	}
	r = a7
	goto C
D:
	C = B
	goto E
F:
	if C != 0 {
		Z = r
		O = C
		u = h
		goto c
	}
	D = r + 16
	al = *(*int32)(unsafe.Add(a, uint32(D)))
	bb = base.B2i32(al == 0)
	if al == 0 {
		Z = D
		O = bb
		u = h
		goto c
	}
	bc = m.G0
	am = 16
	V = bc - am
	m.G0 = V
	an = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = an
	bd = *(*int32)(unsafe.Add(a, uint32(an+28)))
	*(*int32)(unsafe.Add(a, uint32(bd+144))) = 2
	m.G0 = V + am
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	E = D
	F = be
	G = A + 12
	goto G
H:
	s = 0
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	H = F
	I = G
	J = s
	ao = s
	W = s
	ap = s
R:
	br = m.G1
	if br == 2 {
		goto S
	}
	X = s
T:
	by = m.G1
	if by == 0 {
		goto U
	}
	K = ao
	L = ap
V:
	bA = m.G1
	ar = 0
	if base.B2i32(bA == ar)|base.B2i32(X == ar) != 0 {
		goto W
	}
	t = J
X:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto Y
	}
	as = base.B2i32(t == 2)
Z:
	if as != 0 {
		goto aa
	}
	at = 1
ab:
	if at == 0 {
		Y = K
		goto d
	}
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(X == 1) != 0 {
		goto ac
	}
	N = W
ad:
	bI = m.G1
	if bI == 0 {
		goto ae
	}
	ay = K
af:
	Y = ay
d:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	bW = m.G1
	if bW == aC {
		v = E
		w = F
		x = G
		y = aC
		goto a
	}
	aD = aB
	goto I
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 24
	bk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	H = bl
	I = bq
	J = bm
	ao = bn
	W = bp
	ap = bo
	goto R
f:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = aA
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = W
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 24
	aB = 0
	goto e
S:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	X = bx
	goto T
U:
	bz = m.G0
	aq = bz - 16
	m.G0 = aq
	K = 0
	L = aq
	goto V
W:
	m.StepsLeft = d - 1
	bB = Fn6503(m, H, J)
	a = m.M
	d = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		az = J
		aA = 0
		goto f
	}
	t = bB
	goto X
Y:
	as = H
	goto Z
aa:
	at = bD
	goto ab
ac:
	m.StepsLeft = d - 1
	bG = Fn3990(m, t, 18068268)
	a = m.M
	d = m.StepsLeft
	au = 1
	bH = m.G1
	if bH == au {
		az = t
		aA = au
		goto f
	}
	N = bG
	goto ad
ae:
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if I != 0 {
		goto ah
	}
ai:
	aw = -1
	if av == aw {
		goto aj
	}
	ax = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ax
	bL = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	*(*int32)(unsafe.Add(a, uint32(bL+144))) = t
	ay = av
	goto af
ah:
	bJ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	goto ai
aj:
	bK = *(*int32)(unsafe.Add(a, uint32(N+8)))
	*(*int32)(unsafe.Add(a, _consts[20])) = bK
	Y = aw
	goto d
ag:
	m.G0 = L + 16
	aB = Y
	goto e
J:
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	goto K
L:
	bZ = *(*int32)(unsafe.Add(a, uint32(e+12)))
	b = bZ
	goto M
N:
	m.StepsLeft = d - 1
	Fn5023(m, b)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		v = b
		w = O
		x = u
		y = 2
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	aH = 2
	*(*int64)(unsafe.Add(a, uint32(b))) = aH
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	ad = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b+20))) = ad
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	*(*int64)(unsafe.Add(a, uint32(b+52))) = f
	*(*int32)(unsafe.Add(a, uint32(b+60))) = 0
	*(*int64)(unsafe.Add(a, uint32(b+84))) = f
	*(*int64)(unsafe.Add(a, uint32(b+92))) = f
	*(*int64)(unsafe.Add(a, uint32(b+100))) = f
	*(*int64)(unsafe.Add(a, uint32(b+116))) = ad
	*(*int64)(unsafe.Add(a, uint32(b+108))) = aH
	*(*int64)(unsafe.Add(a, uint32(b - -64))) = f
	*(*int64)(unsafe.Add(a, uint32(b+72))) = f
	*(*int64)(unsafe.Add(a, uint32(b+124))) = 8589934594
	P = b + 132
	*(*int32)(unsafe.Add(a, uint32(b+136))) = P
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 2
	*(*int64)(unsafe.Add(a, uint32(b+140))) = ad
	*(*int32)(unsafe.Add(a, uint32(P))) = P
	b3 = *(*int32)(unsafe.Add(a, _consts[71]))
	cm = *(*int64)(unsafe.Add(a, uint32(b3+192)))
	*(*int64)(unsafe.Add(a, uint32(b+152))) = cm
	R = b
	aF = P
	aG = u
	goto w
s:
	m.StepsLeft = d - 1
	b5 = Fn4561(m, 160)
	a = m.M
	d = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		v = aa
		w = Q
		x = ab
		y = 3
		goto a
	}
	c = b5
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	aI = 2
	*(*int64)(unsafe.Add(a, uint32(c))) = aI
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = g
	ae = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = aI
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 2
	ac = c + 132
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+140)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(Q))) = c
	b8 = *(*int32)(unsafe.Add(a, _consts[71]))
	cn = *(*int64)(unsafe.Add(a, uint32(b8+192)))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = cn
	aE = ac
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(R))) = e
	m.G0 = A + 16
	m.StepsLeft = d
	return R
y:
	m.StepsLeft = d - 1
	Fn3965(m, e, 11)
	a = m.M
	d = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		v = S
		w = T
		x = U
		y = 4
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bc
	cx = *(*int32)(unsafe.Add(a, uint32(bc+8)))
	m.StepsLeft = b - 1
	aI = Fn8556(m, cx)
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
	cQ = Fn4714(m, E, ac)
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
	cW = Fn4714(m, N, aM)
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
	db = *(*int32)(unsafe.Add(a, _consts[72]))
	ae = db
	goto B
C:
	m.StepsLeft = b - 1
	Fn3962(m, ae, 16879396, 0)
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
	dC = Fn8731(m, g, 3345, aX, aX)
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
	dS = Fn5209(m, B, A, x, d)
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
	eg = *(*int32)(unsafe.Add(a, _consts[66]))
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
	ej = Fn7908(m, 16856143, 7)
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
	*(*int32)(unsafe.Add(a, _consts[66])) = a1
	goto bl
a6:
	bJ = 0
	m.StepsLeft = b - 1
	en = Fn8732(m, h, U, bJ, bJ, h)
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
	er = Fn7575(m, am)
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
	ew = Fn4252(m, an)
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
	Fn5035(m, ar, as, d, at, W, V)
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
	e4 = Fn5895(m, av, bV)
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
	fn = Fn5039(m, B, aw, ax, az, ay, X)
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
	Fn8570(m, Y, b6, 3)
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
	bL = Fn5281(m, L, l, n)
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
	Fn7533(m, d)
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
	Fn4072(m, d)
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
	cA = *(*int32)(unsafe.Add(a, _consts[72]))
	ad = cA
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3962(m, ad, 16860180, 0)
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
	if S == 17962992 {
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
	Fn3988(m, s, 17962992)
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
	Fn3989(m, t, 16829635)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[73]))
	Y = c2
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3962(m, Y, 16983512, 0)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[74]))
	ao = c7
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3962(m, ao, 16983483, 0)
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
	do = Fn8746(m, aa)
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
func Fn5354(m *base.Module, l0 int32) int32 {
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
	if J == 17962992 {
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
	Fn3988(m, I, 17962992)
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
	bl = Fn5293(m, K, k, C)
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
	bq = *(*int32)(unsafe.Add(a, _consts[75]))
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
	bs = Fn5288(m, 0, d, y)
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
	if P == 17962992 {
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
	Fn3988(m, N, 17962992)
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
	Fn3989(m, z, 16829635)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[76]))
	U = bQ
	goto O
P:
	m.StepsLeft = b - 1
	Fn3962(m, U, 16984764, 0)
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
	Fn3989(m, V, 16829635)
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
func Fn5392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	bj = Fn5386(m, d, v, p, 30, 2, o)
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
	bq = Fn5386(m, d, y, z, 28, 2, e)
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
	Fn5396(m, d, c, R)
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
func Fn5463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32 {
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
	cA = Fn4444(m, aU, 12)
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
	c5 = Fn4444(m, a0, 52)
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
	dk = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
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
	Fn3982(m, 16903678, c)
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
	dt = Fn5462(m, u, v, w, 0)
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
	bU = Fn9560(m, bb, ba-bb)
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
	a8 = Fn9290(m, am, 10, L-am)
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
	dB = Fn9227(m, N, 3102, F)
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
	Fn5465(m, c+16, c+72, an)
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
	dY = Fn9308(m, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, dW)
	a = m.M
	b = m.StepsLeft
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(d+128))))
	if dZ != 1 {
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d+120)))
	m.StepsLeft = b - 1
	Fn4510(m, d0)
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
	Fn9153(m, d1)
	a = m.M
	b = m.StepsLeft
	bg = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bg != 0 {
		goto bd
	}
be:
	d2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	m.StepsLeft = b - 1
	Fn9268(m, d2)
	a = m.M
	b = m.StepsLeft
	bh = *(*int32)(unsafe.Add(a, uint32(d+28)))
	Q = bh
	R = base.B2i32(bh == 0)
	goto a0
bb:
	m.StepsLeft = b - 1
	Fn9337(m, bf)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn9547(m, bg)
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
	Fn7547(m, S, Q)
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
	Fn7547(m, at, ar)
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
	eI = Fn9308(m, eH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, eG)
	a = m.M
	b = m.StepsLeft
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(e+128))))
	if eJ != 1 {
		goto j
	}
	eK = *(*int32)(unsafe.Add(a, uint32(e+120)))
	m.StepsLeft = b - 1
	Fn4510(m, eK)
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
	Fn9153(m, eL)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bu != 0 {
		goto bx
	}
by:
	eM = *(*int32)(unsafe.Add(a, uint32(e+8)))
	m.StepsLeft = b - 1
	Fn9268(m, eM)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(e+28)))
	W = bv
	X = base.B2i32(bv == 0)
	goto bk
bv:
	m.StepsLeft = b - 1
	Fn9337(m, bt)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn9547(m, bu)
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
	Fn7547(m, Y, W)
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
	Fn7547(m, aA, ay)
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
	e7 = *(*int32)(unsafe.Add(a, _consts[72]))
	Z = e7
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3962(m, Z, 16900950, 0)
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
	fw = Fn9308(m, fv)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, fu)
	a = m.M
	b = m.StepsLeft
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(f+128))))
	if fx != 1 {
		goto l
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f+120)))
	m.StepsLeft = b - 1
	Fn4510(m, fy)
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
	Fn9153(m, fz)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bI != 0 {
		goto bR
	}
bS:
	fA = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn9268(m, fA)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	ac = bJ
	ad = base.B2i32(bJ == 0)
	goto bE
bP:
	m.StepsLeft = b - 1
	Fn9337(m, bH)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn9547(m, bI)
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
	Fn7547(m, ae, ac)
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
	Fn7547(m, aI, aG)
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
	Fn4103(m, aK, 6, 10)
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
func Fn5539(m *base.Module, l0 int32, l1 int32) {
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
	a8 = Fn7534(m, y, A, z)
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
	bj = Fn7433(m, n, o, D)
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
	bp = Fn7436(m, n, o, E)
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
	bw = Fn7534(m, F, H, G)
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
func Fn5579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	ad = Fn5593(m, bI)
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
	ah = Fn5593(m, bQ)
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
	an = Fn5593(m, bX)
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
	ar = Fn5593(m, b6)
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
	Fn5413(m, y, j, c, a1, A)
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
	ck = Fn5594(m, k, l, U, G, T, y, z, A, H)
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
	cr = Fn5594(m, k, l, 0, G, X, y, z, A, H)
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
func Fn5653(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bp, bq, br, bs, bt, c, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, bH, Q, Z, aa, ab, I, J, al, A, K, ac, am int32
	var B, C, D, bI, bJ, bK, bL, bM, bN, bO, i, bP, aH, bQ, bR, h int32
	var bS, aI, bT, an, f, bU, ao, bV, bW, bX, bY, bZ, aJ, b0, b1, aK int32
	var ap, b2, b3, b4, b5, b6, b7, b8, aq, b9, ca, ad, cb, aL, cc, cd int32
	var j, ce, cf, ar, cg, ch, aM, ci, cj, ck, aN, aO, aP, cl, cm, cn int32
	var co, cp, cq, aQ, cr, cs, ct, aR, aS, cu, L, cv, aT, ae, R, g int32
	var cw, aU, cx, aV, aW, N, E, as, O, aX, cy, aY, l, S, cz, aZ int32
	var cA, cB, cC, af, cD, a0, at, cE, cF, cG, au, cH, cI, av, cJ, a1 int32
	var ag, aw, a2, a3, a4, a5, a6, a7, ax, ay, az, aA, aB, cK, T, a8 int32
	var U, V, W, a9, ba, bb, bc, bd, F, cL, cM, cN, cO, cP, be, aC int32
	var cQ, bf, aD, cR, cS, bg, bh, bi, P, G, H, bj, bk, cT, bl, X int32
	var Y, cU, ah, bm, k, aE, cV, cW, cX, ai, cY, bn, aF, cZ, bo, c0 int32
	var c1, aG, c2, c3, aj, ak, c4, n, o, p, q, r, s, t, u, v int32
	var w, x, y, z, c5, c6, c7, c8, c9, da, d, db, dc, dd int32
	_ = ch
	e = 0
	bp = m.G1
	if bp == 2 {
		goto h
	}
	Q = l0
	Z = l1
	aa = l2
	ab = e
	I = e
	J = e
	al = e
	A = e
	K = e
	ac = e
	am = e
	B = e
	C = e
	D = e
i:
	bI = m.G1
	if bI == 2 {
		goto j
	}
	i = e
k:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(i == aH) != 0 {
		goto l
	}
	h = am
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	an = Q
	f = al
o:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	L = an
q:
	cv = m.G1
	if cv == 0 {
		goto r
	}
	ae = L
	R = ab
	g = ac
s:
	cw = m.G1
	if cw == 0 {
		goto t
	}
	aV = ae
	aW = I
	N = K
u:
	E = aV
	as = R
	O = aW
	aX = J
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = m.G1
	if cy == 0 {
		goto w
	}
	l = as
	S = aX
x:
	cz = m.G1
	if S != 0 {
		goto y
	}
	aZ = 1
z:
	if aZ == 0 {
		av = S
		goto c
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	af = S
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	at = af
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	au = at
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
H:
	av = au
c:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	a4 = E
	a5 = l
	a6 = O
	a7 = av
J:
	ax = a4
	ay = a5
	az = a6
	aA = a7
	aB = N
d:
	cK = m.G1
	if cK == 0 {
		goto K
	}
	T = aA
	a8 = aB
	U = B
	V = C
	W = D
L:
	a9 = ax
	ba = ay
	bb = az
	bc = f
	bd = A
	F = a8
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = m.G1
	if cL == 0 {
		goto N
	}
	aC = a9
O:
	cQ = m.G1
	if cQ == 0 {
		goto P
	}
	bg = aC
	bh = ba
	bi = bb
	P = bc
Q:
	G = bg
	H = bh
	bj = bi
	bk = bd
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cT = m.G1
	if cT == 0 {
		goto S
	}
	X = bj
	Y = bk
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	k = X
	aE = Y
V:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(i == 5) != 0 {
		goto W
	}
	ai = aE
X:
	cY = m.G1
	if cY == 0 {
		goto Y
	}
	aF = ai
Z:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(i == 6) != 0 {
		goto aa
	}
	aG = aF
ab:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(i == 7) != 0 {
		goto ac
	}
ad:
	aj = k
	ak = aG
b:
	c4 = m.G1
	if c4 == 0 {
		goto ae
	}
af:
	m.StepsLeft = b
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 56
	bt = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = bu
	Z = bH
	aa = bv
	ab = bw
	I = bx
	J = bz
	al = by
	A = bA
	K = bB
	ac = bC
	am = bD
	B = bE
	C = bF
	D = bG
	goto i
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = z
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = y
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 56
	m.StepsLeft = b
	return
j:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	i = bO
	goto k
l:
	m.StepsLeft = b - 1
	bQ = Fn5397(m, Q)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = Q
		o = ab
		p = I
		q = J
		r = al
		s = A
		t = K
		u = ac
		v = am
		w = B
		x = C
		y = D
		z = 0
		goto a
	}
	h = bQ
	goto m
n:
	aI = Q + 4
	bT = *(*int32)(unsafe.Add(a, uint32(aI)))
	an = aI
	f = bT
	goto o
p:
	ao = 0
	bV = m.G1
	if bV == 2 {
		goto ag
	}
	aK = ao
	ap = ao
ah:
	b2 = m.G1
	if b2 == 2 {
		goto ai
	}
	aq = ao
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	ad = aK
al:
	cb = m.G1
	aL = 0
	if base.B2i32(cb == aL)|base.B2i32(aq == aL) != 0 {
		goto am
	}
	j = ad
an:
	ce = m.G1
	if ce == 0 {
		goto ao
	}
	ar = ap
ap:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aq == 1) != 0 {
		goto aq
	}
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aS = 1
	cu = m.G1
	if cu == aS {
		n = an
		o = ab
		p = I
		q = J
		r = f
		s = A
		t = K
		u = ac
		v = h
		w = B
		x = C
		y = D
		z = aS
		goto a
	}
	L = aR
	goto q
ag:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aK = b0
	ap = b1
	goto ah
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aP
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aN
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 8
	aR = 0
	goto e
ai:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aq = b8
	goto aj
ak:
	ca = *(*int32)(unsafe.Add(a, _consts[78]))
	ad = ca
	goto al
am:
	m.StepsLeft = b - 1
	cc = Fn4432(m, ad, 8, 40)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aN = ad
		aO = ap
		aP = 0
		goto f
	}
	j = cc
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(j+12))) = 2
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = cf | 16777216
	ar = j + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	ch = Fn7419(m, ar, 17962032, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ci = m.G1
	if ci == aM {
		aN = j
		aO = ar
		aP = aM
		goto f
	}
	goto ar
as:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ck | 32768
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	aR = j
	goto e
r:
	if L == 0 {
		goto g
	}
	if L&3 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L+4))) = 0
g:
	aT = *(*int32)(unsafe.Add(a, uint32(f+68)))
	ae = base.B2i32(aT == 0)
	R = aT
	g = L
	goto s
t:
	if ae != 0 {
		ax = ae
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = base.B2i32(aU == 0)
	if aU == 0 {
		ax = cx
		ay = R
		az = I
		aA = J
		aB = K
		goto d
	}
	aV = 8
	aW = 0
	N = f + 68
	goto u
w:
	aY = *(*int32)(unsafe.Add(a, uint32(E+as)))
	l = aY
	S = base.B2i32(aY == 0)
	goto x
y:
	aZ = cz
	goto z
A:
	m.StepsLeft = b - 1
	cB = Fn4729(m, g, l)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		n = E
		o = l
		p = O
		q = S
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 2
		goto a
	}
	af = cB
	goto B
C:
	a0 = base.B2i32(af != 2)
	if af != 2 {
		av = a0
		goto c
	}
	at = a0
	goto D
E:
	m.StepsLeft = b - 1
	cF = Fn4744(m, g, l, 6)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		n = E
		o = l
		p = O
		q = at
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 3
		goto a
	}
	au = cF
	goto F
G:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, l, aa)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		n = E
		o = l
		p = O
		q = au
		r = f
		s = A
		t = N
		u = g
		v = h
		w = B
		x = C
		y = D
		z = 4
		goto a
	}
	goto H
I:
	a1 = E + 24
	ag = O + 1
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	a3 = base.B2i32(uint32(ag) < uint32(a2))
	if uint32(ag) < uint32(a2) {
		E = a1
		as = aw
		O = ag
		aX = a3
		goto v
	}
	a4 = a1
	a5 = aw
	a6 = ag
	a7 = a3
	goto J
K:
	T = h + 4
	a8 = 0
	U = f + 86
	V = f + 88
	W = f + 80
	goto L
N:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if cM&128 == 0 {
		goto at
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+24)))
	be = cP
au:
	aC = base.B2i32(uint32(be) <= uint32(F))
	goto O
at:
	cN = *(*int32)(unsafe.Add(a, uint32(V)))
	be = cN & 8191
	goto au
P:
	if aC != 0 {
		goto af
	}
	bf = F << 2
	aD = *(*int32)(unsafe.Add(a, uint32(bf+h)))
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<1)+uint32(_consts[79]))))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[80]))))
	bg = cR + 17967968
	bh = T + bf
	bi = aD + 17967728
	P = cS
	goto Q
S:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	X = bl
	Y = base.B2i32(bl == 83)
	goto T
U:
	if Y == 0 {
		goto av
	}
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = base.B2i32(ah == 0)
	if ah == 0 {
		aj = ah
		ak = bm
		goto b
	}
	k = ah
	aE = bm
	goto V
av:
	if X != 0 {
		aj = X
		ak = Y
		goto b
	}
	a9 = G
	ba = H
	bb = X
	bc = P
	bd = Y
	F = P + F
	goto M
W:
	m.StepsLeft = b - 1
	cW = Fn4729(m, g, k)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aE
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 5
		goto a
	}
	ai = cW
	goto X
Y:
	bn = base.B2i32(ai != 2)
	if ai != 2 {
		aj = k
		ak = bn
		goto b
	}
	aF = bn
	goto Z
aa:
	bo = 6
	m.StepsLeft = b - 1
	c0 = Fn4744(m, g, k, bo)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aF
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = bo
		goto a
	}
	aG = c0
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[Z].(func(*base.Module, int32, int32))(m, k, aa)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		n = G
		o = H
		p = k
		q = T
		r = P
		s = aG
		t = F
		u = g
		v = h
		w = U
		x = V
		y = W
		z = 7
		goto a
	}
	goto ad
ae:
	G = G + 1
	H = H + 4
	bj = aj
	bk = ak
	goto R
}
func Fn5812(m *base.Module, l0 int32, l1 int32) int32 {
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
	bp = Fn6086(m, w)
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
	ax = *(*int32)(unsafe.Add(a, _consts[81]))
	k = ax
	goto o
p:
	m.StepsLeft = c - 1
	Fn3962(m, k, 16805440, 0)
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
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = Q
	aU = *(*int32)(unsafe.Add(a, _consts[82]))
	p = Q
	q = aU
	A = z
	goto J
K:
	m.StepsLeft = c - 1
	aW = Fn4431(m, p, q, 4, 20)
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
	Fn8400(m, g)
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
func Fn6401(m *base.Module, l0 int32, l1 int32) int32 {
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
		o = 18731348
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
	ab = 18732892
L:
	o = ab
	goto d
J:
	o = 18731344
	goto d
I:
	o = 18731340
	goto d
K:
	ab = 18731276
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
		p = 18731348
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
	ag = 18732892
Q:
	p = ag
	goto e
O:
	p = 18731344
	goto e
N:
	p = 18731340
	goto e
P:
	ag = 18731276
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
	b2 = *(*int32)(unsafe.Add(a, _consts[83]))
	O = b2
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn8456(m, q, O)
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
	cC = *(*int32)(unsafe.Add(a, _consts[83]))
	T = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	cE = Fn8456(m, r, T)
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
func Fn6409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b2 = Fn7926(m, T)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[84]))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)))
	W = E
	d = b7
	g = b6
	goto x
j:
	switch c {
	case 0:
		E = V
		F = 18731348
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
	a8 = 18732892
an:
	E = a7
	F = a8
	goto c
al:
	E = V
	F = 18731344
	goto c
ak:
	E = V
	F = 18731340
	goto c
am:
	a8 = 18731276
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
	ct = Fn7482(m, 18697976, Z, bb)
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
	Fn3982(m, 16846666, 0)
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
	Fn3982(m, 16846666, 0)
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
	da = Fn8587(m, J, aG, bk)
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
	dr = Fn8594(m, c, 158, 2, e)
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
	dv = Fn7901(m, h)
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
	dy = Fn6410(m, d, c, af, g)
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
	dX = Fn7505(m, 16976191, 41)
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
	d1 = Fn7505(m, 16976003, 40)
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
	Fn4090(m, aR, aQ, aN)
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
	ez = Fn8605(m, an, aX, aY, by)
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
	eQ = Fn6411(m, R, d, a2, P, Q, g, al, bD)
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
func Fn6449(m *base.Module, l0 int32) int32 {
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
	if I == 18068064 {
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
	Fn3988(m, q, 18068064)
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
	bn = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bR = Fn6404(m, c, u)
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
	Fn3982(m, 16967713, n)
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
	Fn3989(m, p, 16891610)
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
func Fn6490(m *base.Module, l0 int32) int32 {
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
	bY = Fn6497(m, x, 153, aO)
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
	cG = *(*int32)(unsafe.Add(a, _consts[78]))
	E = cG
	goto as
at:
	m.StepsLeft = b - 1
	cI = Fn4432(m, E, 8, 40)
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
	cN = Fn7419(m, ao, 17962032, 0)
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
	Fn4438(m)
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
	c8 = Fn7914(m, d)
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
	da = Fn4718(m, g, I, 4738, 0)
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
	de = Fn4754(m, g)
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
	Fn7533(m, c)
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
	Fn4703(m, c, 2601, 0)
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
		Fn7428(m, bq)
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
	Fn7460(m, Q)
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
	Fn4072(m, c)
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
	ef = Fn3034(m, bw, o)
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
func Fn6658(m *base.Module, l0 int32) {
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
	ao = *(*int32)(unsafe.Add(a, _consts[71]))
	bU = *(*int32)(unsafe.Add(a, _consts[45]))
	if bU == o {
		goto ah
	}
ai:
	bW = *(*int32)(unsafe.Add(a, uint32(ao+584)))
	if bW != 0 {
		j = o
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, _consts[86]))
	if bX != 0 {
		j = o
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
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
	aR = *(*int32)(unsafe.Add(a, _consts[71]))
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
	aN = *(*int32)(unsafe.Add(a, _consts[45]))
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
	b4 = Fn4417(m, at)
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
	as = *(*int32)(unsafe.Add(a, _consts[22]))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[50]))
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
	aY = *(*int32)(unsafe.Add(a, _consts[88]))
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
	ce = *(*int32)(unsafe.Add(a, _consts[89]))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+n)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cf
	Q = f + 8
	w = f + 12
	goto x
y:
	m.StepsLeft = b - 1
	ch = Fn7444(m, u, Q, w)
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
	a7 = *(*int32)(unsafe.Add(a, _consts[88]))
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
	cw = *(*int32)(unsafe.Add(a, _consts[88]))
	if 0 < cw {
		goto ar
	}
	bj = ay
as:
	*(*int32)(unsafe.Add(a, _consts[88])) = 0
	cA = *(*int32)(unsafe.Add(a, _consts[90]))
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
	cx = *(*int32)(unsafe.Add(a, _consts[89]))
	cy = *(*int32)(unsafe.Add(a, uint32(cx+az)))
	m.StepsLeft = b - 1
	Fn4584(m, cy)
	a = m.M
	b = m.StepsLeft
	aA = bi + 1
	cz = *(*int32)(unsafe.Add(a, _consts[88]))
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
	*(*int32)(unsafe.Add(a, _consts[90])) = 16
	cC = *(*int32)(unsafe.Add(a, _consts[89]))
	af = cC
	goto Q
R:
	bk = 16
	m.StepsLeft = b - 1
	cE = Fn4582(m, af, bk, 4, bk)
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
	*(*int32)(unsafe.Add(a, _consts[89])) = aC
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
	Fn6595(m, ah)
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
	Fn6595(m, aF)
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
func Fn6712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bq, br, bs, bt, bu, g, bv, bw, bx, by, bz, bA, bB, d, C int32
	var u, aA, aB, aC, Z, bC, bD, bE, bF, bG, bH, bI, h, bJ, bK, aa int32
	var aD, bL, bM, ab, aE, bN, ac, bO, O, c, ad, D, bP, aF, P, E int32
	var F, bQ, Q, bR, aG, aH, bS, bT, bU, bV, bW, ae, bX, bY, bZ, R int32
	var af, aI, b0, b1, b2, b3, b4, b5, b6, aJ, b7, b8, aK, w, b9, aL int32
	var aM, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ag, ck, cl, cm, cn int32
	var co, aN, aO, ah, cp, aP, cq, cr, ai, cs, aQ, e, ct, aj, aR, aS int32
	var aT, cu, aU, aV, ak, f, j, cv, cw, cx, S, cy, cz, aW, aX, al int32
	var cA, cB, cC, am, cD, G, cE, aY, cF, cG, cH, aZ, an, cI, cJ, cK int32
	var ao, cL, T, cM, cN, cO, U, cP, x, cQ, a0, a1, a2, a3, a4, cR int32
	var cS, ap, cT, cU, cV, k, l, n, o, p, q, cW, cX, cY, cZ, c0 int32
	var c1, i, c2, c3, c4 int32
	var a5, c5, c6, y, z, c7, aq, V, a6, H, a7, ar, a8, a9, ba, bb int64
	var as, W, bc, I, bd, at, be, bf, bg, bh, au, bi, c8, bj, bk, c9 int64
	var bl, av, J, X, aw, da, K, bm, ax, ay, az, L, r, A, db, v int64
	var bn, N, Y, bo, bp, s, t int64
	B = 0
	a5 = 0
	bq = m.G1
	if bq == 2 {
		goto g
	}
	d = l0
	C = l1
	u = l2
	aA = B
	aB = B
	aC = B
	Z = B
	y = a5
	z = a5
h:
	bC = m.G1
	if bC == 2 {
		goto i
	}
	h = B
j:
	bJ = m.G1
	if bJ == 0 {
		goto k
	}
	O = C
	c = aA
	ad = aB
	D = aC
l:
	bP = m.G1
	if bP == 0 {
		goto m
	}
	P = O
	E = ad
	F = Z
n:
	bQ = m.G1
	if bQ == 0 {
		goto o
	}
	Q = P
p:
	bR = m.G1
	aG = 0
	if base.B2i32(bR == aG)|base.B2i32(h == aG) != 0 {
		goto q
	}
r:
	co = m.G1
	if co == 0 {
		goto s
	}
	ah = Q
	X = y
	aw = z
t:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	K = aw
v:
	cr = m.G1
	if cr == 0 {
		goto w
	}
	ai = ah
	ay = X
	az = K
c:
	cs = m.G1
	if cs == 0 {
		goto x
	}
	aQ = ai
y:
	e = aQ
	L = ay
	r = az
d:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	ak = u
	f = E
	j = F
A:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	S = ak
C:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto D
	}
	aW = base.B2i32(S != 10)
E:
	if aW != 0 {
		goto F
	}
	aX = 1
G:
	if aX == 0 {
		x = S
		Y = L
		goto b
	}
	al = S
	A = L
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	am = al
J:
	cD = m.G1
	if cD == 0 {
		goto K
	}
	G = am
L:
	cE = m.G1
	if G != 0 {
		goto M
	}
	aY = 1
N:
	if aY == 0 {
		T = G
		N = A
		goto e
	}
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(h == 4) != 0 {
		goto O
	}
	v = A
P:
	cH = m.G1
	if cH == 0 {
		goto Q
	}
	an = G
R:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	ao = an
T:
	cL = m.G1
	if cL == 0 {
		x = ao
		Y = v
		goto b
	}
	T = ao
	N = v
e:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 6) != 0 {
		goto U
	}
	U = T
V:
	cP = m.G1
	if base.B2i32(cP == 0)&base.B2i32(U == 10) != 0 {
		al = U
		A = N
		goto H
	}
	x = U
	Y = N
b:
	cQ = m.G1
	if cQ == 0 {
		goto W
	}
	a1 = e
	a2 = x
	a3 = f
	a4 = j
	bo = Y
	bp = r
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	ap = d
Z:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(h == 7) != 0 {
		goto aa
	}
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 44
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	by = *(*int32)(unsafe.Add(a, uint32(g)+16))
	c5 = *(*int64)(unsafe.Add(a, uint32(g)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	c6 = *(*int64)(unsafe.Add(a, uint32(g)+32))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+40))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bv
	C = bB
	u = bw
	aA = bx
	aB = by
	aC = bz
	Z = bA
	y = c5
	z = c6
	goto h
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = q
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = D
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = p
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 44
	m.StepsLeft = b
	return 0
i:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	h = bI
	goto j
k:
	bK = m.G0
	aa = bK + -64
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+44)) = C
	aD = C + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(C+16))))
	if bL&1 == 0 {
		goto ad
	}
	ab = aD
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aE != 0 {
		goto af
	}
	ac = 0
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	O = base.B2i32(ac != bO)
	c = aa
	ad = ac
	D = ab
	goto l
ad:
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	ab = bM
	goto ae
af:
	bN = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	ac = bN
	goto ag
m:
	if O != 0 {
		a1 = O
		a2 = u
		a3 = ad
		a4 = Z
		bo = y
		bp = z
		goto X
	}
	aF = 0
	P = aF
	E = aF
	F = u - 1
	goto n
o:
	switch F {
	case 0:
		ai = P
		ay = y
		az = z
		goto c
	case 1:
		e = P
		L = y
		r = z
		goto d
	default:
	}
	Q = c + 48
	goto p
q:
	aH = 0
	bS = m.G1
	if bS == 2 {
		goto ah
	}
	R = Q
	af = u
	aI = aH
ai:
	b0 = m.G1
	if b0 == 2 {
		goto aj
	}
	aJ = aH
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
	w = aI
am:
	b9 = m.G1
	aL = 0
	if base.B2i32(b9 == aL)|base.B2i32(aJ == aL) != 0 {
		goto an
	}
ao:
	cb = m.G1
	if cb == 0 {
		goto ap
	}
f:
	cn = m.G1
	if cn == 1 {
		k = d
		l = Q
		n = u
		o = E
		p = F
		s = y
		t = z
		q = 0
		goto a
	}
	goto r
ah:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 12
	bW = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)))
	bY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	R = bX
	af = bY
	aI = bZ
	goto ai
aq:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = R
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = w
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	goto f
aj:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aJ = b6
	goto ak
al:
	b8 = m.G0
	aK = b8 - 16
	m.G0 = aK
	w = aK
	goto am
an:
	aM = 1
	m.StepsLeft = b - 1
	Fn8197(m, w, af, aM)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == aM {
		goto aq
	}
	goto ao
ap:
	cc = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c7 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(R))) = c7
	cd = base.I32_div_s(cc, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = base.I64_extend_i32_s(cd)
	m.G0 = w + 16
	goto f
s:
	aN = c + 16
	aq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	V = 0
	a6 = 1000000000
	H = 32
	a7 = int64(uint64(aq) >> (uint(H) % 64))
	ar = 4294967295
	a8 = aq & ar
	a9 = a6 * a8
	ba = int64(uint64(a9)>>(uint(H)%64)) + a6*a7
	bb = a8*V + ba&ar
	*(*int64)(unsafe.Add(a, uint32(aN)+8)) = aq*V + V + V*a7 + int64(uint64(ba)>>(uint(H)%64)) + int64(uint64(bb)>>(uint(H)%64))
	*(*int64)(unsafe.Add(a, uint32(aN))) = a9&ar | bb<<(uint(H)%64)
	as = *(*int64)(unsafe.Add(a, uint32(c)+56))
	W = 0
	bc = 1000
	I = 32
	bd = int64(uint64(as) >> (uint(I) % 64))
	at = 4294967295
	be = as & at
	bf = bc * be
	bg = int64(uint64(bf)>>(uint(I)%64)) + bc*bd
	bh = be*W + bg&at
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = as*W + W + W*bd + int64(uint64(bg)>>(uint(I)%64)) + int64(uint64(bh)>>(uint(I)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bf&at | bh<<(uint(I)%64)
	au = -1
	bi = *(*int64)(unsafe.Add(a, uint32(c)+16))
	c8 = *(*int64)(unsafe.Add(a, uint32(c)))
	bj = bi + c8
	if uint64(bj) < uint64(bi) {
		goto ar
	}
	bk = bj
as:
	c9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if c9 != 0 {
		goto at
	}
	bl = bk
au:
	av = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if av != 0 {
		goto av
	}
	J = bl
aw:
	aO = base.B2i32(J == 0)
	if J == 0 {
		ai = aO
		ay = J
		az = av
		goto c
	}
	ah = aO
	X = J
	aw = av
	goto t
ar:
	bk = au
	goto as
at:
	bl = au
	goto au
av:
	J = au
	goto aw
u:
	m.StepsLeft = b - 1
	da = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cq = m.G1
	if cq == aP {
		k = d
		l = ah
		n = u
		o = E
		p = F
		s = X
		t = aw
		q = aP
		goto a
	}
	K = da
	goto v
w:
	bm = X + K
	if uint64(bm) < uint64(K) {
		goto ax
	}
	ax = bm
ay:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax
	e = c + 32
	L = ax
	r = K
	goto d
ax:
	ax = -1
	goto ay
x:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	aQ = c + 32
	goto y
z:
	aj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aR = 0
	aS = base.B2i32(aj == aR)
	if aS == aR {
		goto az
	}
	aU = aj
	aV = E
aA:
	ak = aU
	f = aV
	j = aS
	goto A
az:
	aT = aj + 12
	cu = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = aT
	aV = cu
	goto aA
B:
	m.StepsLeft = b - 1
	cw = Fn6604(m, f, D)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		k = d
		l = e
		n = ak
		o = f
		p = j
		s = L
		t = r
		q = 2
		goto a
	}
	S = cw
	goto C
D:
	aW = j
	goto E
F:
	aX = cy
	goto G
I:
	m.StepsLeft = b - 1
	cB = Fn6605(m, d, f, e)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		k = d
		l = e
		n = al
		o = f
		p = j
		s = A
		t = r
		q = 3
		goto a
	}
	am = cB
	goto J
K:
	if am != 0 {
		G = base.B2i32(e == 0)
		goto L
	}
	x = 10
	Y = A
	goto b
M:
	aY = cE
	goto N
O:
	m.StepsLeft = b - 1
	db = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = d
		l = e
		n = G
		o = f
		p = j
		s = A
		t = r
		q = 4
		goto a
	}
	v = db
	goto P
Q:
	bn = *(*int64)(unsafe.Add(a, uint32(e)))
	aZ = base.B2i32(uint64(v) < uint64(bn))
	if uint64(v) < uint64(bn) {
		T = aZ
		N = v
		goto e
	}
	an = aZ
	goto R
S:
	m.StepsLeft = b - 1
	cJ = Fn6604(m, f, D)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		k = d
		l = e
		n = an
		o = f
		p = j
		s = v
		t = r
		q = 5
		goto a
	}
	ao = cJ
	goto T
U:
	m.StepsLeft = b - 1
	cN = Fn6604(m, f, D)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = d
		l = e
		n = T
		o = f
		p = j
		s = N
		t = r
		q = 6
		goto a
	}
	U = cN
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 44
	m.G0 = c - -64
	if x == 10 {
		goto aB
	}
	a0 = x
aC:
	m.StepsLeft = b
	return a0
aB:
	a0 = 2
	goto aC
Y:
	cS = *(*int32)(unsafe.Add(a, _consts[91]))
	ap = cS
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3962(m, ap, 16787600, 0)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = ap
		l = a1
		n = a2
		o = a3
		p = a4
		s = bo
		t = bp
		q = 7
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6840(m *base.Module, l0 int32, l1 int32) int32 {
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
		Z = 18731348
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
	bM = 18732892
at:
	Z = bM
	goto g
ar:
	Z = 18731344
	goto g
aq:
	Z = 18731340
	goto g
as:
	bM = 18731276
	goto at
B:
	m.StepsLeft = b - 1
	dg = Fn5882(m, i, I)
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
	dD = Fn5887(m, J, A)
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
	dK = Fn3278(m, n, A)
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
	Fn5852(m, au, av)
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
	dU = Fn8594(m, aw, 43, bV, j)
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
	ea = Fn6841(m, G, aC, aD)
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
	Fn4005(m, c, 16798824)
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
	hz = Fn3269(m, c)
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
	hA = Fn6084(m, c)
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
	Fn4005(m, c, 16798824)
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
	eS = Fn6063(m, c, ce, 16798824, 3505)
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
	Fn4005(m, d, 16798824)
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
	hE = Fn3269(m, d)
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
	hF = Fn6084(m, d)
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
	Fn4005(m, d, 16798824)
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
	fF = Fn6063(m, d, cn, 16798824, 3505)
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
	hH = Fn5911(m, g, am)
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
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cu
	ge = *(*int32)(unsafe.Add(a, _consts[82]))
	aJ = cu
	aK = ge
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gg = Fn4431(m, aJ, aK, 4, 20)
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
	Fn8400(m, y)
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
	gG = Fn6842(m, R, aN, aO, aP, aM, 43)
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
	Fn5852(m, aU, aV)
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
	g8 = Fn8594(m, bv, bt, bw, C)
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
func Fn6843(m *base.Module, l0 int32, l1 int32) int32 {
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
		Z = 18731348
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
	bM = 18732892
at:
	Z = bM
	goto g
ar:
	Z = 18731344
	goto g
aq:
	Z = 18731340
	goto g
as:
	bM = 18731276
	goto at
B:
	m.StepsLeft = b - 1
	dg = Fn5882(m, i, I)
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
	dD = Fn5888(m, J, A)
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
	dK = Fn3283(m, n, A)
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
	Fn5852(m, au, av)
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
	dU = Fn8594(m, aw, 45, bV, j)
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
	ea = Fn6841(m, G, aC, aD)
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
	Fn4005(m, c, 16798824)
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
	hz = Fn3269(m, c)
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
	hA = Fn6084(m, c)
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
	Fn4005(m, c, 16798824)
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
	eS = Fn6063(m, c, ce, 16798824, 3505)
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
	Fn4005(m, d, 16798824)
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
	hE = Fn3269(m, d)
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
	hF = Fn6084(m, d)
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
	Fn4005(m, d, 16798824)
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
	fF = Fn6063(m, d, cn, 16798824, 3505)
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
	hH = Fn5911(m, g, am)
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
	cu = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cu
	ge = *(*int32)(unsafe.Add(a, _consts[82]))
	aJ = cu
	aK = ge
	bn = bm
	goto ca
cb:
	m.StepsLeft = b - 1
	gg = Fn4431(m, aJ, aK, 4, 20)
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
	Fn8400(m, y)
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
	gG = Fn6842(m, R, aN, aO, aP, aM, 45)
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
	Fn5852(m, aU, aV)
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
	g8 = Fn8594(m, bv, bt, bw, C)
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
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	bq = Fn7071(m, g, j, f)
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
func Fn7197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	G = 16793736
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
	bb = 16786022
H:
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	goto u
e:
	if 7 < l1 {
		goto c
	}
	aJ = 99
	P = 16791730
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
	X = 16864224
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
	bb = 18073829
	goto H
v:
	z = 0
	bF = m.G1
	if bF == 2 {
		goto af
	}
	h = 16975573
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
	bY = Fn8697(m)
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
	b2 = Fn8798(m, B)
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
	b7 = Fn3969(m, 0, C, D, h, f)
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
	cd = Fn8681(m, ai, aj, bi, ak)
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
func Fn7316(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, d, c int32
	var av, o, p, aw, q, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ax int32
	var bh, R, r, bi, ay, bj, bk, aa, bl, s, bm, bn, az, aA, ab, t int32
	var u, bo, B, aB, ac, ad, ae, bp, aC, bq, br, aD, aE, bs, C, bt int32
	var aF, S, bu, aG, aH, af, T, U, v, bv, V, ag, ah, bw, bx, by int32
	var aI, bz, ai, bA, aJ, bB, w, W, D, bC, bD, aK, aL, aj, E, F int32
	var bE, X, ak, al, bF, bG, bH, aM, bI, bJ, am, Y, an, bK, bL, bM int32
	var bN, aN, aO, aP, ao, aQ, bO, ap, aq, ar, as, at, bP, bQ, Z, bR int32
	var bS, bT, z, G, H, I, J, K, bU, bV, bW, L, A, N, O, P int32
	var Q, bX, bY, bZ, aR, au, aS, aT, aU, aV, b0, b1, b2, f, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, x, b9, ca, cb int32
	y = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	d = l0
	c = l1
	av = y
	o = y
	p = y
	aw = y
	q = y
e:
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	e = y
g:
	bf = m.G1
	if bf == 0 {
		goto h
	}
	R = av
	r = aw
i:
	bi = m.G1
	ay = 0
	if base.B2i32(bi == ay)|base.B2i32(e == ay) != 0 {
		goto j
	}
	aa = R
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	s = base.B2i32(aa == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ab = s
	t = o
	u = p
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	ad = ab
	ae = q
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	aD = ad
	aE = ae
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	af = aD
	T = t
	U = u
	v = aE
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ah = af
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	aI = ah
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	w = aI
	W = T
	D = U
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	aj = c
	E = W
	F = D
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	al = aj
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	aM = al
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	Y = aM
	an = w
O:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	aN = E
S:
	aO = Y
	aP = an
	ao = aN
	aQ = F
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	ap = aO
	aq = aP
	ar = ao
	as = aQ
	at = v
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	Z = d
X:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	z = Z
	G = ap
	H = aq
	I = ar
	J = as
	K = at
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	L = z
	A = G
	N = H
	O = I
	P = J
	Q = K
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	aR = L
	au = A
	aS = N
	aT = O
	aU = P
	aV = Q
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a1
	c = a7
	av = a2
	o = a4
	p = a3
	aw = a5
	q = a6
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
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto g
h:
	bg = m.G0
	ax = bg - 16
	m.G0 = ax
	bh = *(*int32)(unsafe.Add(a, _consts[92]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn6044(m, c, R)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = d
		g = c
		h = R
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aa = bj
	goto k
l:
	s = aa
	goto m
n:
	if s != 0 {
		ap = c
		aq = s
		ar = o
		as = p
		at = q
		goto V
	}
	if d == 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	if d&3 != 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&31 != 12 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aA = az & -2
	ab = aA
	t = aA
	u = az
	goto o
p:
	B = ab
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(B == 18074620)
	if B == 18074620 {
		aD = B
		aE = aB
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ac != 0 {
		B = ac
		goto al
	}
	ad = ac
	ae = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn3988(m, t, 18074620)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bq = m.G1
	if bq == aC {
		f = d
		g = c
		h = ad
		i = t
		j = u
		k = ae
		l = aC
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = d + 20
	if u&1 != 0 {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bt
an:
	S = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if c == 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	if c&3 != 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	af = aH
	T = aG
	U = aH
	v = S
	goto w
am:
	aF = C
	goto an
x:
	V = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 18074620 {
		aI = V
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ag != 0 {
		V = ag
		goto ao
	}
	ah = ag
	goto y
z:
	m.StepsLeft = b - 1
	Fn3988(m, U, 18074620)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		f = d
		g = c
		h = ah
		i = T
		j = U
		k = v
		l = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = c + 20
	if T&1 != 0 {
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = bA
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	w = ai
	W = 0
	D = base.B2i32(uint32(bB) <= uint32(v))
	goto E
ap:
	aJ = ai
	goto aq
F:
	if D != 0 {
		aO = c
		aP = w
		ao = W
		aQ = D
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		aR = d
		au = c
		aS = w
		aT = W
		aU = D
		aV = v
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aj = aL
	E = aL
	F = aK
	goto G
H:
	X = aj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18074620 {
		aM = X
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ak != 0 {
		X = ak
		goto ar
	}
	al = ak
	goto I
J:
	m.StepsLeft = b - 1
	Fn3988(m, E, 18074620)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = al
		h = w
		i = E
		j = F
		k = v
		l = 3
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
	am = w
at:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	Y = r + 8
	an = am
	goto O
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	am = bJ
	goto at
P:
	m.StepsLeft = b - 1
	Fn7273(m, d, 4086, Y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = d
		g = Y
		h = an
		i = E
		j = F
		k = v
		l = 4
		goto a
	}
	goto Q
R:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = bN
	goto S
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return ao
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[68]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3962(m, Z, 16796317, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ap
		h = aq
		i = ar
		j = as
		k = at
		l = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn3989(m, z, 16796333)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = z
		g = G
		h = H
		i = I
		j = J
		k = K
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn3989(m, A, 16796333)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = L
		g = A
		h = N
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn3989(m, au, 16796333)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = aR
		g = au
		h = aS
		i = aT
		j = aU
		k = aV
		l = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7317(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, _consts[92]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn6044(m, d, T)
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
	aC = base.B2i32(C == 18074620)
	if C == 18074620 {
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
	Fn3988(m, U, 18074620)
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
	if X == 18074620 {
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
	Fn3988(m, z, 18074620)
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
	if Z == 18074620 {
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
	Fn3988(m, G, 18074620)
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
	Fn7273(m, d, 4086, aa)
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
	bT = *(*int32)(unsafe.Add(a, _consts[68]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3962(m, ab, 16796317, 0)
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
	Fn3989(m, B, 16796333)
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
	Fn3989(m, d, 16796333)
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
	Fn3989(m, av, 16796333)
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
func Fn7323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aW, aX, aY, aZ, a0, n, a1, a2, a3, a4, a5, a6, a7, d, c int32
	var av, o, p, aw, q, a8, a9, ba, bb, bc, bd, be, e, bf, bg, ax int32
	var bh, R, r, bi, ay, bj, bk, aa, bl, s, bm, bn, az, aA, ab, t int32
	var u, bo, B, aB, ac, ad, ae, bp, aC, bq, br, aD, aE, bs, C, bt int32
	var aF, S, bu, aG, aH, af, T, U, v, bv, V, ag, ah, bw, bx, by int32
	var aI, bz, ai, bA, aJ, bB, w, W, D, bC, bD, aK, aL, aj, E, F int32
	var bE, X, ak, al, bF, bG, bH, aM, bI, bJ, am, Y, an, bK, bL, bM int32
	var bN, aN, aO, aP, ao, aQ, bO, ap, aq, ar, as, at, bP, bQ, Z, bR int32
	var bS, bT, z, G, H, I, J, K, bU, bV, bW, L, A, N, O, P int32
	var Q, bX, bY, bZ, aR, au, aS, aT, aU, aV, b0, b1, b2, f, g, h int32
	var i, j, k, l, b3, b4, b5, b6, b7, b8, x, b9, ca, cb int32
	y = 0
	aW = m.G1
	if aW == 2 {
		goto d
	}
	d = l0
	c = l1
	av = y
	o = y
	p = y
	aw = y
	q = y
e:
	a8 = m.G1
	if a8 == 2 {
		goto f
	}
	e = y
g:
	bf = m.G1
	if bf == 0 {
		goto h
	}
	R = av
	r = aw
i:
	bi = m.G1
	ay = 0
	if base.B2i32(bi == ay)|base.B2i32(e == ay) != 0 {
		goto j
	}
	aa = R
k:
	bl = m.G1
	if bl != 0 {
		goto l
	}
	s = base.B2i32(aa == 0)
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	ab = s
	t = o
	u = p
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	ad = ab
	ae = q
q:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
s:
	br = m.G1
	if br == 0 {
		goto t
	}
	aD = ad
	aE = ae
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	af = aD
	T = t
	U = u
	v = aE
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	ah = af
y:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
A:
	by = m.G1
	if by == 0 {
		goto B
	}
	aI = ah
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	w = aI
	W = T
	D = U
E:
	bC = m.G1
	if bC == 0 {
		goto F
	}
	aj = c
	E = W
	F = D
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	al = aj
I:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
K:
	bH = m.G1
	if bH == 0 {
		goto L
	}
	aM = al
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	Y = aM
	an = w
O:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
Q:
	bM = m.G1
	if bM == 0 {
		goto R
	}
	aN = E
S:
	aO = Y
	aP = an
	ao = aN
	aQ = F
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	ap = aO
	aq = aP
	ar = ao
	as = aQ
	at = v
V:
	bP = m.G1
	if bP == 0 {
		goto W
	}
	Z = d
X:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(e == 5) != 0 {
		goto Y
	}
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
	z = Z
	G = ap
	H = aq
	I = ar
	J = as
	K = at
b:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto ab
	}
ac:
	bW = m.G1
	if bW == 0 {
		goto ad
	}
	L = z
	A = G
	N = H
	O = I
	P = J
	Q = K
c:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 7) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	aR = L
	au = A
	aS = N
	aT = O
	aU = P
	aV = Q
ah:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(e == 8) != 0 {
		goto ai
	}
aj:
	b2 = m.G1
	if b2 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 28
	a0 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d = a1
	c = a7
	av = a2
	o = a4
	p = a3
	aw = a5
	q = a6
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
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = k
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 28
	m.StepsLeft = b
	return 0
f:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto g
h:
	bg = m.G0
	ax = bg - 16
	m.G0 = ax
	bh = *(*int32)(unsafe.Add(a, _consts[92]))
	R = bh
	r = ax
	goto i
j:
	m.StepsLeft = b - 1
	bj = Fn6044(m, c, R)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		f = d
		g = c
		h = R
		i = o
		j = p
		k = q
		l = 0
		goto a
	}
	aa = bj
	goto k
l:
	s = aa
	goto m
n:
	if s != 0 {
		ap = c
		aq = s
		ar = o
		as = p
		at = q
		goto V
	}
	if d == 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	if d&3 != 0 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn&31 != 12 {
		z = d
		G = c
		H = s
		I = o
		J = p
		K = q
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aA = az & -2
	ab = aA
	t = aA
	u = az
	goto o
p:
	B = ab
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(B == 18074620)
	if B == 18074620 {
		aD = B
		aE = aB
		goto u
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if ac != 0 {
		B = ac
		goto al
	}
	ad = ac
	ae = aB
	goto q
r:
	m.StepsLeft = b - 1
	Fn3988(m, t, 18074620)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bq = m.G1
	if bq == aC {
		f = d
		g = c
		h = ad
		i = t
		j = u
		k = ae
		l = aC
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	C = d + 20
	if u&1 != 0 {
		goto am
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bt
an:
	S = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if c == 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	if c&3 != 0 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu&31 != 12 {
		L = d
		A = c
		N = C
		O = t
		P = u
		Q = S
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aH = aG & -2
	af = aH
	T = aG
	U = aH
	v = S
	goto w
am:
	aF = C
	goto an
x:
	V = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 18074620 {
		aI = V
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if ag != 0 {
		V = ag
		goto ao
	}
	ah = ag
	goto y
z:
	m.StepsLeft = b - 1
	Fn3988(m, U, 18074620)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		f = d
		g = c
		h = ah
		i = T
		j = U
		k = v
		l = 2
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ai = c + 20
	if T&1 != 0 {
		goto ap
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ai)))
	aJ = bA
aq:
	bB = *(*int32)(unsafe.Add(a, uint32(aJ+12)))
	w = ai
	W = 0
	D = base.B2i32(uint32(bB) < uint32(v))
	goto E
ap:
	aJ = ai
	goto aq
F:
	if D != 0 {
		aO = c
		aP = w
		ao = W
		aQ = D
		goto T
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&31 != 12 {
		aR = d
		au = c
		aS = w
		aT = W
		aU = D
		aV = v
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aL = aK & -2
	aj = aL
	E = aL
	F = aK
	goto G
H:
	X = aj
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 18074620 {
		aM = X
		goto M
	}
	ak = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if ak != 0 {
		X = ak
		goto ar
	}
	al = ak
	goto I
J:
	m.StepsLeft = b - 1
	Fn3988(m, E, 18074620)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		f = d
		g = al
		h = w
		i = E
		j = F
		k = v
		l = 3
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
	am = w
at:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 6
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = am
	Y = r + 8
	an = am
	goto O
as:
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	am = bJ
	goto at
P:
	m.StepsLeft = b - 1
	Fn7273(m, d, 4086, Y)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		f = d
		g = Y
		h = an
		i = E
		j = F
		k = v
		l = 4
		goto a
	}
	goto Q
R:
	bN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = bN
	goto S
U:
	m.G0 = r + 16
	m.StepsLeft = b
	return ao
W:
	bQ = *(*int32)(unsafe.Add(a, _consts[68]))
	Z = bQ
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3962(m, Z, 16796317, 0)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		f = Z
		g = ap
		h = aq
		i = ar
		j = as
		k = at
		l = 5
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn3989(m, z, 16796333)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		f = z
		g = G
		h = H
		i = I
		j = J
		k = K
		l = 6
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn3989(m, A, 16796333)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		f = L
		g = A
		h = N
		i = O
		j = P
		k = Q
		l = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	Fn3989(m, au, 16796333)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = aR
		g = au
		h = aS
		i = aT
		j = aU
		k = aV
		l = 8
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, _consts[92]))
	T = bk
	w = ay
	goto i
j:
	m.StepsLeft = b - 1
	bm = Fn6044(m, d, T)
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
	aC = base.B2i32(C == 18074620)
	if C == 18074620 {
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
	Fn3988(m, U, 18074620)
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
	if X == 18074620 {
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
	Fn3988(m, z, 18074620)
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
	if Z == 18074620 {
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
	Fn3988(m, G, 18074620)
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
	Fn7273(m, d, 4086, aa)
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
	bT = *(*int32)(unsafe.Add(a, _consts[68]))
	ab = bT
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3962(m, ab, 16796317, 0)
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
	Fn3989(m, B, 16796333)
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
	Fn3989(m, d, 16796333)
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
	Fn3989(m, av, 16796333)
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
func Fn7528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	cr = Fn3537(m, g)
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
	cu = Fn3544(m, aA)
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
	cz = Fn4427(m, g)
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
	cN = *(*int32)(unsafe.Add(a, _consts[93]))
	ab = cN
	goto s
t:
	m.StepsLeft = b - 1
	cP = Fn6037(m, ab)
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
	cV = Fn8329(m, ac, ad, A, B)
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
	c2 = Fn8311(m, h, af, x, ag, F, 0)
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
	Fn7530(m, f, l)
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
	dg = Fn7497(m, f, Q)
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
	Fn4584(m, dG)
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
	Fn8310(m, aN)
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
	Fn4584(m, dR)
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
	Fn4584(m, dU)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(n+48)))
	m.StepsLeft = b - 1
	Fn4584(m, dV)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4584(m, n)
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
	Fn7530(m, f, at)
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
	et = Fn3566(m, S, bA)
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
	ez = Fn3566(m, aQ, aR)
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
func Fn7559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ct, cu, cv, cw, cx, e, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var cH, i, c, Y, a9, K, L, ba, N, O, P, cI, cJ, cK, cL, cM int32
	var cN, cO, g, cP, cQ, Q, j, cR, bb, cS, bc, aF, cT, cU, cV, cW int32
	var cX, aG, cY, cZ, c0, k, aH, bd, c1, c2, c3, c4, c5, c6, c7, aI int32
	var c8, be, aJ, C, c9, da, db, bf, bg, dc, bh, dd, de, aK, df, aL int32
	var dg, dh, bi, di, bj, Z, dj, bk, bl, dk, dl, dm, dn, do, dp, aM int32
	var dq, dr, ds, bm, dt, aN, du, aO, bn, bo, dv, aa, bp, dw, bq, ab int32
	var aP, R, S, l, n, dx, br, bs, ac, ad, dy, bt, dz, dA, bu, dB int32
	var bv, ae, dC, bw, bx, dD, dE, aQ, by, dF, bz, bA, bB, aR, dG, aS int32
	var aT, dH, bC, af, aU, dI, aV, dJ, dK, dL, dM, dN, D, dO, dP, dQ int32
	var dR, dS, dT, aW, ag, ah, ai, bD, bE, dU, dV, dW, dX, dY, dZ, d0 int32
	var aX, d1, d2, aY, bF, d3, d4, d5, aj, ak, aZ, d6, bG, bH, d7, d8 int32
	var o, d9, ea, bI, al, am, a0, eb, bJ, bK, bL, ec, bM, bN, bO, bP int32
	var ed, bQ, ee, ef, bR, bS, bT, bU, eg, eh, ei, ej, ek, el, E, em int32
	var en, eo, bV, ep, d, eq, er, bW, bX, an, F, A, B, es, et, bY int32
	var bZ, ao, b0, b1, eu, ev, ew, b2, ap, ex, b3, b4, ey, ez, a1, eA int32
	var b5, T, eB, aq, b6, b7, eC, eD, ar, eE, eF, eG, U, eH, b8, eI int32
	var a2, eJ, eK, eL, b9, eM, V, W, as, at, au, G, av, aw, ax, eN int32
	var a3, eO, eP, eQ, eR, eS, H, eT, eU, eV, eW, eX, eY, a4, ay, az int32
	var aA, ca, cb, eZ, e0, e1, e2, e3, e4, e5, a5, e6, e7, a6, cc, e8 int32
	var e9, fa, aB, aC, a7, fb, cd, ce, fc, fd, p, fe, ff, cf, aD, aE int32
	var a8, fg, cg, ch, ci, fh, cj, ck, cl, cm, fi, cn, fj, fk, co, cp int32
	var cq, cr, fl, fm, fn, fo, fp, fq, I, fr, fs, ft, cs, fu, X, fv int32
	var fw, fx, J, fy, fz, q, r, s, t, u, v, w, x, y, z, fA int32
	var fB, fC, fD, fE, fF, f, fG, fH, fI int32
	h = 0
	ct = m.G1
	if ct == 2 {
		goto p
	}
	i = l0
	c = l1
	Y = l2
	a9 = h
	K = h
	L = h
	ba = h
	N = h
	O = h
	P = h
q:
	cI = m.G1
	if cI == 2 {
		goto r
	}
	g = h
s:
	cP = m.G1
	if cP == 0 {
		goto t
	}
	Q = a9
	j = ba
u:
	cR = m.G1
	if Q != 0 {
		goto v
	}
	bb = 1
w:
	if bb != 0 {
		goto x
	}
	bo = Q
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	ab = bo
	aP = K
	R = L
	S = N
	l = O
	n = P
A:
	dx = m.G1
	if dx == 0 {
		goto B
	}
	ac = ab
	ad = aP
C:
	dy = m.G1
	if ad != 0 {
		goto D
	}
	bt = 1
E:
	if bt != 0 {
		goto F
	}
	ae = ac
G:
	dC = m.G1
	if dC == 0 {
		goto H
	}
	bz = ae
	bA = ad
I:
	bB = bz
	aR = bA
J:
	dG = m.G1
	if dG == 0 {
		goto K
	}
	af = bB
	aU = aR
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
	d = i
N:
	eq = m.G1
	if eq == 0 {
		goto O
	}
	an = af
	F = aU
	A = j
	B = S
P:
	es = m.G1
	et = m.G1
	if et != 0 {
		goto Q
	}
	if B != 0 {
		T = R
		goto R
	}
	bY = 127
	bZ = int32(uint32(A)>>22) & bY
	ao = bZ
	b0 = base.B2i32(bZ != bY)
S:
	if b0 != 0 {
		goto T
	}
	b1 = 1
U:
	if b1 != 0 {
		goto V
	}
	ap = ao
W:
	ex = m.G1
	if ex == 0 {
		goto X
	}
	b5 = ap
Y:
	T = b5
R:
	eB = m.G1
	if eB == 0 {
		goto Z
	}
	ar = an
aa:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(g == 4) != 0 {
		goto ab
	}
	U = c
ac:
	eH = m.G1
	if eH == 0 {
		goto ad
	}
	a2 = A
ae:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 5) != 0 {
		goto af
	}
	b9 = U
ag:
	eM = m.G1
	if eM == 0 {
		J = d
		goto b
	}
	V = d
	W = b9
	as = ar
	at = F
	au = T
	G = a2
	av = B
	aw = l
	ax = n
f:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(g == 6) != 0 {
		goto ah
	}
	X = V
ai:
	fv = m.G1
	if fv == 0 {
		goto aj
	}
ak:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(g == 7) != 0 {
		goto al
	}
am:
	J = X
b:
	fy = m.G1
	if fy == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 40
	cx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = cy
	c = cH
	Y = cz
	a9 = cA
	K = cB
	L = cD
	ba = cC
	N = cE
	O = cF
	P = cG
	goto q
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = z
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = y
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 40
	m.StepsLeft = b
	return 0
r:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	g = cO
	goto s
t:
	cQ = *(*int32)(unsafe.Add(a, _consts[94]))
	Q = base.B2i32(Y == 0)
	j = cQ
	goto u
v:
	bb = cR
	goto w
x:
	cS = m.G1
	bc = 0
	if base.B2i32(cS == bc)|base.B2i32(g == bc) != 0 {
		goto ao
	}
	aN = Q
ap:
	du = m.G1
	if du == 0 {
		goto aq
	}
	bn = aN
ar:
	bo = bn
	goto y
ao:
	aF = 0
	cT = m.G1
	if cT == 2 {
		goto as
	}
	k = c
	aH = 174
	bd = aF
at:
	c1 = m.G1
	if c1 == 2 {
		goto au
	}
	aI = aF
av:
	c8 = m.G1
	if c8 == 0 {
		goto aw
	}
	aJ = aF
	C = bd
ax:
	c9 = m.G1
	da = m.G1
	if da != 0 {
		goto ay
	}
	if aJ != 0 {
		Z = C
		goto c
	}
	if k&3 != 0 {
		Z = C
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	bf = base.B2i32(db&30 != 2)
az:
	if bf != 0 {
		goto aA
	}
	bg = 1
aB:
	if bg != 0 {
		goto aC
	}
	aL = k
aD:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aI == 1) != 0 {
		goto aE
	}
	bj = C
aF:
	Z = bj
c:
	dj = m.G1
	if dj == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G1
	if dt == 1 {
		q = i
		r = c
		s = Q
		t = K
		u = L
		v = j
		w = N
		x = O
		y = P
		z = 0
		goto a
	}
	aN = bm
	goto ap
as:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aG)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	k = cY
	aH = cZ
	bd = c0
	goto at
h:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bl
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bk
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = C
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bm = 0
	goto g
au:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aI = c7
	goto av
aw:
	be = 0
	aJ = base.B2i32(k == be)
	C = be
	goto ax
ay:
	bf = aJ
	goto az
aA:
	bg = c9
	goto aB
aC:
	dc = m.G1
	bh = 0
	if base.B2i32(dc == bh)|base.B2i32(aI == bh) != 0 {
		goto aH
	}
	aK = k
aI:
	df = m.G1
	if df|aK == 0 {
		Z = C
		goto c
	}
	aL = aK
	goto aD
aH:
	m.StepsLeft = b - 1
	dd = Fn8447(m, k)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bk = k
		bl = 0
		goto h
	}
	aK = dd
	goto aI
aE:
	m.StepsLeft = b - 1
	dh = Fn8477(m, aL, aH)
	a = m.M
	b = m.StepsLeft
	bi = 1
	di = m.G1
	if di == bi {
		bk = aL
		bl = bi
		goto h
	}
	bj = dh
	goto aF
aG:
	bm = Z
	goto g
aq:
	aO = aN & -3
	if aO != 0 {
		V = i
		W = c
		as = aO
		at = K
		au = L
		G = j
		av = N
		aw = O
		ax = P
		goto f
	}
	bn = aO
	goto ar
z:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa&8192 != 0 {
		V = i
		W = c
		as = aa
		at = K
		au = L
		G = j
		av = N
		aw = O
		ax = P
		goto f
	}
	bp = c + 12
	dw = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = 1
	ab = aa
	aP = bq
	R = bq
	S = bp
	l = dw
	n = base.B2i32(uint32(aa&532676608) < 12582912)
	goto A
B:
	if n != 0 {
		bB = ab
		aR = aP
		goto J
	}
	br = 127
	bs = int32(uint32(ab)>>22) & br
	ac = bs
	ad = base.B2i32(bs != br)
	goto C
D:
	bt = dy
	goto E
F:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 1) != 0 {
		goto aJ
	}
	bv = ac
aK:
	ae = bv
	goto G
aJ:
	m.StepsLeft = b - 1
	dA = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dB = m.G1
	if dB == bu {
		q = i
		r = c
		s = ac
		t = ad
		u = R
		v = j
		w = S
		x = l
		y = n
		z = bu
		goto a
	}
	bv = dA
	goto aK
H:
	bw = 0
	if ae < bw {
		aQ = bw
		goto i
	}
	bx = ae & 16777215
	dD = *(*int32)(unsafe.Add(a, _consts[9]))
	if dD <= bx {
		aQ = 0
		goto i
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bx<<4)+uint32(_consts[10])))
	aQ = dE
i:
	by = aQ + 12
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = by
	bA = dF
	goto I
K:
	aS = aR + l + 16
	aT = 24
	dH = base.B2i32(uint32(aT) < uint32(aS))
	if uint32(aT) < uint32(aS) {
		goto aL
	}
	bC = aT
aM:
	af = bC
	aU = dH
	goto L
aL:
	bC = aS
	goto aM
M:
	aV = 0
	dJ = m.G1
	if dJ == 2 {
		goto aN
	}
	aW = i
	ag = j
	ah = 5
	ai = af
	bD = aV
	bE = aV
aO:
	dU = m.G1
	if dU == 2 {
		goto aP
	}
	aX = aV
aQ:
	d1 = m.G1
	if d1 == 0 {
		goto aR
	}
	aj = aW
	ak = bD
	aZ = bE
aS:
	d6 = m.G1
	bG = 0
	if base.B2i32(d6 == bG)|base.B2i32(aX == bG) != 0 {
		goto aT
	}
	o = aj
aU:
	d9 = m.G1
	ea = m.G1
	if ea != 0 {
		goto aV
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if o&3 != 0 {
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if al&31 != 26 {
		goto d
	}
	if al&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = al & -131078
	bK = al
	bL = bI
aW:
	ec = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	bM = bK
	bN = bL
	bO = base.B2i32(ec&64 == 0)
aX:
	if bO != 0 {
		goto aY
	}
	bP = 1
aZ:
	if bP != 0 {
		goto a0
	}
a1:
	ef = m.G1
	if ef == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ep = m.G1
	if ep == 1 {
		q = i
		r = c
		s = af
		t = aU
		u = R
		v = j
		w = S
		x = l
		y = n
		z = 2
		goto a
	}
	d = bV
	goto N
aN:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 24
	dN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(D)))
	dP = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aW = dO
	ag = dT
	ah = dP
	ai = dQ
	bD = dR
	bE = dS
	goto aO
k:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bU
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bS
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bT
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aZ
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	bV = 0
	goto j
aP:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aX = d0
	goto aQ
aR:
	d2 = m.G0
	aY = d2 - 16
	m.G0 = aY
	bF = 12
	d3 = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3+bF)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4+328)))
	aj = d5
	ak = aY
	aZ = aY + bF
	goto aS
aT:
	bH = 1
	m.StepsLeft = b - 1
	d7 = Fn4429(m, aj, ag, ah, bH, ai, aZ)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bH {
		bR = aj
		bS = ah
		bT = ai
		bU = 0
		goto k
	}
	o = d7
	goto aU
aV:
	bM = ah
	bN = ai
	bO = ag
	goto aX
d:
	am = int32(uint32(bI-12) >> 2)
	a0 = 127
	eb = base.B2i32(uint32(am) < uint32(a0))
	if uint32(am) < uint32(a0) {
		goto a3
	}
	bJ = a0
a4:
	*(*int32)(unsafe.Add(a, uint32(o+8))) = bJ<<19 | 1610612736
	bK = eb
	bL = am
	goto aW
a3:
	bJ = am
	goto a4
aY:
	bP = d9
	goto aZ
a0:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aX == 1) != 0 {
		goto a5
	}
a6:
	goto a1
a5:
	m.StepsLeft = b - 1
	Fn4430(m, o)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	ee = m.G1
	if ee == bQ {
		bR = o
		bS = bM
		bT = bN
		bU = bQ
		goto k
	}
	goto a6
a2:
	m.G0 = ak + 16
	bV = o
	goto j
O:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	bX = bW & 532676608
	an = er
	F = bX
	A = bW
	B = base.B2i32(uint32(bX) < 12582912)
	goto P
Q:
	ao = R
	b0 = B
	goto S
T:
	b1 = es
	goto U
V:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 3) != 0 {
		goto a7
	}
	b2 = ao
a8:
	ap = b2
	goto W
a7:
	m.StepsLeft = b - 1
	ev = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		q = d
		r = c
		s = an
		t = F
		u = ao
		v = A
		w = B
		x = l
		y = n
		z = 3
		goto a
	}
	b2 = ev
	goto a8
X:
	b3 = 0
	if ap < b3 {
		a1 = b3
		goto l
	}
	b4 = ap & 16777215
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	if ey <= b4 {
		a1 = 0
		goto l
	}
	ez = *(*int32)(unsafe.Add(a, uint32(b4<<4)+uint32(_consts[10])))
	a1 = ez
l:
	eA = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	b5 = eA
	goto Y
Z:
	aq = an + T
	if aq == 0 {
		goto m
	}
	if aq == 0 {
		goto m
	}
	b6 = 16
	base.MemoryCopy(m, d+b6, c+b6, aq)
m:
	b7 = 12
	eC = *(*int32)(unsafe.Add(a, uint32(c+b7)))
	*(*int32)(unsafe.Add(a, uint32(d+b7))) = eC
	if F == 532676608 {
		ar = aq
		goto aa
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = eD | A&535822336
	J = d
	goto b
ab:
	m.StepsLeft = b - 1
	eF = Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		q = d
		r = c
		s = ar
		t = F
		u = T
		v = A
		w = B
		x = l
		y = n
		z = 4
		goto a
	}
	U = eF
	goto ac
ad:
	b8 = A & 3145728
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b8 | eI
	if U == 0 {
		J = d
		goto b
	}
	a2 = b8
	goto ae
af:
	m.StepsLeft = b - 1
	eK = Fn3566(m, d, U)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		q = d
		r = U
		s = ar
		t = F
		u = T
		v = a2
		w = B
		x = l
		y = n
		z = 5
		goto a
	}
	b9 = eK
	goto ag
ah:
	a3 = 0
	eO = m.G1
	if eO == 2 {
		goto a9
	}
	a4 = V
	ay = G
	az = 8197
	aA = 24
	ca = a3
	cb = a3
ba:
	eZ = m.G1
	if eZ == 2 {
		goto bb
	}
	a5 = a3
bc:
	e6 = m.G1
	if e6 == 0 {
		goto bd
	}
	aB = a4
	aC = ca
	a7 = cb
be:
	fb = m.G1
	cd = 0
	if base.B2i32(fb == cd)|base.B2i32(a5 == cd) != 0 {
		goto bf
	}
	p = aB
bg:
	fe = m.G1
	ff = m.G1
	if ff != 0 {
		goto bh
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if p&3 != 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if aD&31 != 26 {
		goto e
	}
	if aD&127002 == 53274 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aD & -131078
	ch = aD
	ci = cf
bi:
	fh = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	cj = ch
	ck = ci
	cl = base.B2i32(fh&64 == 0)
bj:
	if cl != 0 {
		goto bk
	}
	cm = 1
bl:
	if cm != 0 {
		goto bm
	}
bn:
	fk = m.G1
	if fk == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fu = m.G1
	if fu == 1 {
		q = V
		r = W
		s = as
		t = at
		u = au
		v = G
		w = av
		x = aw
		y = ax
		z = 6
		goto a
	}
	X = cs
	goto ai
a9:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 24
	eS = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	eU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eX = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eY = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a4 = eT
	ay = eY
	az = eU
	aA = eV
	ca = eW
	cb = eX
	goto ba
o:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = cr
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = a7
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 24
	cs = 0
	goto n
bb:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	a5 = e5
	goto bc
bd:
	e7 = m.G0
	a6 = e7 - 16
	m.G0 = a6
	cc = 12
	e8 = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8+cc)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9+328)))
	aB = fa
	aC = a6
	a7 = a6 + cc
	goto be
bf:
	ce = 1
	m.StepsLeft = b - 1
	fc = Fn4429(m, aB, ay, az, ce, aA, a7)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == ce {
		co = aB
		cp = az
		cq = aA
		cr = 0
		goto o
	}
	p = fc
	goto bg
bh:
	cj = az
	ck = aA
	cl = ay
	goto bj
e:
	aE = int32(uint32(cf-12) >> 2)
	a8 = 127
	fg = base.B2i32(uint32(aE) < uint32(a8))
	if uint32(aE) < uint32(a8) {
		goto bp
	}
	cg = a8
bq:
	*(*int32)(unsafe.Add(a, uint32(p+8))) = cg<<19 | 1610612736
	ch = fg
	ci = aE
	goto bi
bp:
	cg = aE
	goto bq
bk:
	cm = fe
	goto bl
bm:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a5 == 1) != 0 {
		goto br
	}
bs:
	goto bn
br:
	m.StepsLeft = b - 1
	Fn4430(m, p)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fj = m.G1
	if fj == cn {
		co = p
		cp = cj
		cq = ck
		cr = cn
		goto o
	}
	goto bs
bo:
	m.G0 = aC + 16
	cs = p
	goto n
aj:
	*(*int64)(unsafe.Add(a, uint32(X+16))) = 0
	goto ak
al:
	m.StepsLeft = b - 1
	Fn7556(m, G, W, X)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		q = X
		r = W
		s = as
		t = at
		u = au
		v = G
		w = av
		x = aw
		y = ax
		z = 7
		goto a
	}
	goto am
an:
	if Y != 0 {
		goto bt
	}
bu:
	m.StepsLeft = b
	return J
bt:
	fz = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = fz | 16384
	goto bu
}
func Fn7602(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn7500(m, d)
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
	cp = Fn3537(m, d)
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
	cs = Fn3544(m, ar)
	a = m.M
	b = m.StepsLeft
	aX = cs + 12
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = aX
	aZ = ct
	goto au
aw:
	m.StepsLeft = b - 1
	Fn7490(m, d, O, 0, at)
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
	cN = Fn3537(m, c)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[9]))
	if cQ <= ba {
		az = 0
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[10])))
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
	cW = Fn7509(m, X, Y, W)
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
	c6 = Fn7532(m, e, ac, ab, bl)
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
	dd = Fn7532(m, e, ae, ad, br)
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
	dl = Fn3537(m, k)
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
	do = Fn7600(m, e, ai, aj, aI, z)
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
func Fn8000(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bu, bv, bw, bx, by, d, bz, bA, bB, bC, bD, v, az, aA, aB int32
	var aC, bE, bF, bG, bH, bI, bJ, bK, g, bL, bM, aD, bN, bO, Y, aE int32
	var aF, bP, bQ, Z, c, i, H, w, bR, aG, bS, aH, bT, bU, bV, bW int32
	var bX, aa, bY, bZ, b0, ab, aI, ac, b1, b2, b3, b4, b5, b6, b7, aJ int32
	var b8, b9, ad, ca, I, J, cb, aK, aL, cc, cd, aM, ce, cf, cg, ch int32
	var ci, cj, ck, ae, cl, cm, cn, aN, co, aO, cp, K, cq, L, cr, cs int32
	var aP, af, ct, cu, ag, x, y, z, A, cv, aQ, cw, aR, aS, cx, cy int32
	var cz, cA, cB, ah, cC, cD, cE, ai, aj, aT, cF, cG, cH, cI, cJ, cK int32
	var cL, aU, cM, cN, N, cO, O, P, cP, aV, cQ, cR, aW, cS, cT, cU int32
	var cV, cW, cX, cY, ak, cZ, c0, c1, aX, aY, c2, aZ, c3, al, c4, a0 int32
	var c5, c6, a1, B, Q, R, c7, S, c8, a2, c9, da, db, dc, dd, am int32
	var de, df, dg, T, an, a3, dh, di, dj, dk, dl, dm, dn, a4, do, dp int32
	var a5, j, dq, a6, a7, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, ao int32
	var dB, dC, dD, dE, dF, a8, a9, dG, C, dH, dI, dJ, dK, ba, dL, dM int32
	var dN, ap, bb, dO, bc, U, dP, k, l, n, o, p, dQ, dR, dS, dT int32
	var dU, dV, e, dW, dX, dY int32
	var aq, dZ, d0, d1, q, r, h, d2, ar, V, bd, D, be, as, bf, bg int64
	var bh, bi, at, W, bj, E, bk, au, bl, bm, bn, bo, d3, d4, F, X int64
	var d5, G, av, bp, aw, ax, bq, d6, br, d7, bs, ay, bt, s, t, u int64
	f = 0
	aq = 0
	bu = m.G1
	if bu == 2 {
		goto f
	}
	v = l0
	az = f
	aA = f
	aB = f
	aC = f
	q = aq
	r = aq
	h = aq
g:
	bE = m.G1
	if bE == 2 {
		goto h
	}
	g = f
i:
	bL = m.G1
	if bL == 0 {
		goto j
	}
	c = az
	i = aA
	H = aB
	w = aC
k:
	bR = m.G1
	aG = 0
	if w&base.B2i32(bR == aG) == aG {
		goto l
	}
	K = v
m:
	cq = m.G1
	if cq != 0 {
		goto n
	}
	L = base.B2i32(i != 2)
o:
	cr = m.G1
	if cr == 0 {
		goto p
	}
	x = K
	y = i
	z = L
	A = w
q:
	cv = m.G1
	aQ = 0
	if A&base.B2i32(cv == aQ) == aQ {
		goto r
	}
	al = x
s:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 2) != 0 {
		goto t
	}
u:
	c6 = m.G1
	if c6 == 0 {
		U = 6
		goto b
	}
	a1 = al
	B = y
	Q = z
	R = A
v:
	c7 = m.G1
	if c7 != 0 {
		goto w
	}
	S = c + 40
x:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	dF = m.G1
	if dF == 0 {
		goto A
	}
	C = S
	F = q
	X = r
B:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 4) != 0 {
		goto C
	}
	G = h
D:
	dJ = m.G1
	if dJ == 0 {
		goto E
	}
	ba = B
	ay = F
	bt = X
F:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 5) != 0 {
		goto G
	}
	ap = C
H:
	if ap != 0 {
		goto I
	}
	bb = 0
J:
	dO = m.G1
	if dO != 0 {
		goto K
	}
	bc = bb
L:
	U = bc
b:
	dP = m.G1
	if dP == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 44
	by = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	bA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dZ = *(*int64)(unsafe.Add(a, uint32(d)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	d0 = *(*int64)(unsafe.Add(a, uint32(d)+28))
	d1 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = bz
	az = bA
	aA = bD
	aB = bB
	aC = bC
	q = dZ
	r = d0
	h = d1
	goto g
a:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = p
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int64)(unsafe.Add(a, uint32(e)+36)) = u
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 44
	m.StepsLeft = b
	return 0
h:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	g = bK
	goto i
j:
	bM = m.G0
	aD = bM + -64
	m.G0 = aD
	bN = *(*int32)(unsafe.Add(a, uint32(v+4)))
	bO = m.G0
	Y = bO - 16
	m.G0 = Y
	aE = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(aE+28)))
	bP = *(*int32)(unsafe.Add(a, uint32(aF+248)))
	if bP == 0 {
		goto N
	}
	Z = 2
O:
	m.G0 = Y + 16
	c = aD
	i = bN
	H = Z
	w = base.B2i32(Z == 2)
	goto k
N:
	bQ = *(*int32)(unsafe.Add(a, uint32(aF+244)))
	Z = bQ
	goto O
l:
	bS = m.G1
	aH = 0
	if base.B2i32(bS == aH)|base.B2i32(g == aH) != 0 {
		goto P
	}
	aO = v
Q:
	cp = m.G1
	if cp == 0 {
		U = 6
		goto b
	}
	K = aO
	goto m
P:
	bT = m.G1
	if bT == 2 {
		goto R
	}
	ab = i
	aI = f
	ac = H
S:
	b1 = m.G1
	if b1 == 2 {
		goto T
	}
	aJ = f
U:
	b8 = m.G1
	if b8 == 0 {
		goto V
	}
	I = ab
	J = aI
W:
	cb = m.G1
	aK = 0
	if base.B2i32(cb == aK)|base.B2i32(aJ == aK) != 0 {
		goto X
	}
	aM = I
Y:
	ce = m.G1
	if ce == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	co = m.G1
	if co == 1 {
		k = v
		l = i
		n = H
		o = w
		s = q
		t = r
		u = h
		p = 0
		goto a
	}
	aO = aN
	goto Q
R:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 12
	bX = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(aa)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ab = bZ
	aI = b0
	ac = bY
	goto S
aa:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = J
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 12
	aN = 0
	goto c
T:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	aJ = b7
	goto U
V:
	b9 = m.G0
	ad = b9 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad))) = ab
	ca = *(*int32)(unsafe.Add(a, _consts[96]))
	I = ca
	J = ad
	goto W
X:
	aL = 1
	m.StepsLeft = b - 1
	cc = Fn8594(m, ac, I, aL, J)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == aL {
		goto aa
	}
	aM = cc
	goto Y
Z:
	m.G0 = J + 16
	aN = aM
	goto c
n:
	L = H
	goto o
p:
	if L != 0 {
		a1 = K
		B = i
		Q = L
		R = w
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(K)))
	aP = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aP
	af = *(*int32)(unsafe.Add(a, uint32(aP+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(af+248)))
	if ct != 0 {
		goto ab
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af+244)))
	ag = cu
ac:
	x = cs
	y = af
	z = ag
	A = base.B2i32(ag == 2)
	goto q
ab:
	ag = 2
	goto ac
r:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 1) != 0 {
		goto ad
	}
	aZ = x
ae:
	c3 = m.G1
	if c3 == 0 {
		U = 6
		goto b
	}
	al = aZ
	goto s
ad:
	aR = 2
	aS = 0
	cx = m.G1
	if cx == aR {
		goto af
	}
	ai = z
	aj = x
	aT = aS
ag:
	cF = m.G1
	if cF == 2 {
		goto ah
	}
	aU = aS
ai:
	cM = m.G1
	if cM == 0 {
		goto aj
	}
	O = aj
	P = aT
ak:
	cP = m.G1
	aV = 0
	if base.B2i32(cP == aV)|base.B2i32(aU == aV) != 0 {
		goto al
	}
	aW = O
am:
	cS = m.G1
	if cS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aY = 1
	c2 = m.G1
	if c2 == aY {
		k = x
		l = y
		n = z
		o = A
		s = q
		t = r
		u = h
		p = aY
		goto a
	}
	aZ = aX
	goto ae
af:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	cD = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ai = cC
	aj = cD
	aT = cE
	goto ag
ao:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = 0
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = P
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 12
	aX = 0
	goto d
ah:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aU = cL
	goto ai
aj:
	cN = m.G0
	N = cN - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N))) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aR
	cO = *(*int32)(unsafe.Add(a, _consts[97]))
	O = cO
	P = N
	goto ak
al:
	m.StepsLeft = b - 1
	cQ = Fn8594(m, ai, O, 2, P)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ao
	}
	aW = cQ
	goto am
an:
	m.G0 = P + 16
	aX = aW
	goto d
t:
	a0 = 1
	m.StepsLeft = b - 1
	Fn8053(m, y, a0)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == a0 {
		k = al
		l = y
		n = z
		o = A
		s = q
		t = r
		u = h
		p = 2
		goto a
	}
	goto u
w:
	S = a1
	goto x
y:
	a2 = 0
	c9 = m.G1
	if c9 == 2 {
		goto ap
	}
	T = S
	an = B
	a3 = a2
aq:
	dh = m.G1
	if dh == 2 {
		goto ar
	}
	a4 = a2
as:
	do = m.G1
	if do == 0 {
		goto at
	}
	j = a3
au:
	dq = m.G1
	a6 = 0
	if base.B2i32(dq == a6)|base.B2i32(a4 == a6) != 0 {
		goto av
	}
aw:
	ds = m.G1
	if ds == 0 {
		goto ax
	}
e:
	dE = m.G1
	if dE == 1 {
		k = S
		l = B
		n = Q
		o = R
		s = q
		t = r
		u = h
		p = 3
		goto a
	}
	goto z
ap:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 12
	dd = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(am)))
	df = *(*int32)(unsafe.Add(a, uint32(am)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(am)+8))
	T = de
	an = df
	a3 = dg
	goto aq
ay:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = 0
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = T
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = j
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	goto e
ar:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	a4 = dn
	goto as
at:
	dp = m.G0
	a5 = dp - 16
	m.G0 = a5
	j = a5
	goto au
av:
	a7 = 1
	m.StepsLeft = b - 1
	Fn8197(m, j, an, a7)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == a7 {
		goto ay
	}
	goto aw
ax:
	dt = *(*int32)(unsafe.Add(a, uint32(j)+8))
	d2 = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(T))) = d2
	du = base.I32_div_s(dt, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = base.I64_extend_i32_s(du)
	m.G0 = j + 16
	goto e
A:
	a8 = c + 16
	ar = *(*int64)(unsafe.Add(a, uint32(c)+40))
	V = 0
	bd = 1000000000
	D = 32
	be = int64(uint64(ar) >> (uint(D) % 64))
	as = 4294967295
	bf = ar & as
	bg = bd * bf
	bh = int64(uint64(bg)>>(uint(D)%64)) + bd*be
	bi = bf*V + bh&as
	*(*int64)(unsafe.Add(a, uint32(a8)+8)) = ar*V + V + V*be + int64(uint64(bh)>>(uint(D)%64)) + int64(uint64(bi)>>(uint(D)%64))
	*(*int64)(unsafe.Add(a, uint32(a8))) = bg&as | bi<<(uint(D)%64)
	at = *(*int64)(unsafe.Add(a, uint32(c)+48))
	W = 0
	bj = 1000
	E = 32
	bk = int64(uint64(at) >> (uint(E) % 64))
	au = 4294967295
	bl = at & au
	bm = bj * bl
	bn = int64(uint64(bm)>>(uint(E)%64)) + bj*bk
	bo = bl*W + bn&au
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at*W + W + W*bk + int64(uint64(bn)>>(uint(E)%64)) + int64(uint64(bo)>>(uint(E)%64))
	*(*int64)(unsafe.Add(a, uint32(c))) = bm&au | bo<<(uint(E)%64)
	a9 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = a9
	d3 = *(*int64)(unsafe.Add(a, uint32(c)))
	d4 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	dG = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	C = dG
	F = d4
	X = d3
	goto B
C:
	m.StepsLeft = b - 1
	d5 = Fn8022(m)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		k = C
		l = B
		n = Q
		o = R
		s = F
		t = X
		u = h
		p = 4
		goto a
	}
	G = d5
	goto D
E:
	av = F + X
	if uint64(av) < uint64(F) {
		goto az
	}
	bp = av
aA:
	aw = G + bp
	dK = base.B2i32(uint64(aw) < uint64(G))
	ax = -1
	if uint64(aw) < uint64(G) {
		goto aB
	}
	bq = aw
aC:
	d6 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if d6 != 0 {
		goto aD
	}
	br = bq
aE:
	d7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if d7 != 0 {
		goto aF
	}
	bs = br
aG:
	ba = dK
	ay = bs
	bt = av
	goto F
az:
	bp = -1
	goto aA
aB:
	bq = ax
	goto aC
aD:
	br = ax
	goto aE
aF:
	bs = ax
	goto aG
G:
	m.StepsLeft = b - 1
	dM = Fn8055(m, C, ay, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = C
		l = ba
		n = Q
		o = R
		s = ay
		t = bt
		u = G
		p = 5
		goto a
	}
	ap = dM
	goto H
I:
	bb = 6
	goto J
K:
	bc = ap
	goto L
M:
	m.G0 = c - -64
	m.StepsLeft = b
	return U
}
func Fn8162(m *base.Module, l0 int32) int32 {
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
	cH = Fn3032(m, aO, i)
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
	cX = *(*int32)(unsafe.Add(a, _consts[71]))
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
	dj = Fn3032(m, a6, j)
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
	dP = Fn3032(m, bl, N)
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
	Fn4436(m, c, w)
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
	eu = Fn3032(m, by, k)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = eZ
	goto bF
bG:
	m.StepsLeft = b - 1
	e1 = Fn4432(m, Q, 8, 40)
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
	Fn4436(m, d, h)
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
	fD = Fn3032(m, bU, S)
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
	Fn4436(m, d, y)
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
	Fn4436(m, c, I)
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
func Fn8220(m *base.Module, l0 int32) int32 {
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
	if R == 18079216 {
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
	Fn3988(m, I, 18079216)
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
	Fn3989(m, n, 16876733)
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
	bU = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	bV = Fn6026(m, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G))) = bV
	ah = bU
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn3962(m, ah, 16994321, G)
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
	cd = Fn8184(m, c)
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
	ch = Fn8201(m, c)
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
	cl = Fn8202(m, c)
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
	aU = *(*int32)(unsafe.Add(a, _consts[99]))
	cr = base.B2i32(o == aU)
	if o == aU {
		Y = cr
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, _consts[100]))
	aW = base.B2i32(o == aV)
	if o == aV {
		Y = aW
		goto d
	}
	aq = aW
	goto I
J:
	m.StepsLeft = b - 1
	ct = Fn8263(m, o, c)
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
	cA = Fn8184(m, c)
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
	cE = Fn8201(m, c)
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
	cI = Fn8202(m, c)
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
	cP = Fn8236(m, c)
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
	cT = Fn3034(m, 10, e)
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
func Fn8274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, b4, b5, b6, b7, b8, q, b9, ca, cb, cc, cd, ce, cf, cg, a0 int32
	var d, ag, a1, y, ah, f, g, ch, ci, cj, ck, cl, cm, cn, e, co int32
	var cp, a2, c, F, cq, aA, aB, G, ai, cr, a3, aC, cs, a4, ct, cu int32
	var H, cv, cw, cx, cy, cz, I, cA, cB, cC, cD, cE, r, J, K, a5 int32
	var a6, cF, cG, cH, cI, cJ, cK, cL, aj, cM, cN, a7, D, L, cO, cP int32
	var a8, a9, aD, N, O, cQ, ak, aE, aF, cR, ba, cS, cT, bb, cU, bc int32
	var cV, al, cW, P, Q, R, cX, bd, cY, cZ, be, bf, bg, c0, c1, c2 int32
	var aG, c3, c4, c5, aH, aI, aJ, aK, c6, c7, c8, c9, da, db, S, dc int32
	var dd, de, bh, bi, df, s, dg, bj, dh, bk, am, an, di, aL, dj, dk int32
	var dl, dm, dn, ao, do, dp, dq, dr, aM, T, bl, bm, ds, dt, du, dv int32
	var dw, dx, dy, bn, dz, dA, aN, dB, ap, aO, aq, dC, bo, dD, dE, aP int32
	var dF, bp, bq, dG, dH, dI, dJ, dK, dL, ar, dM, dN, dO, br, dP, as int32
	var dQ, dR, z, U, dS, dT, bs, dU, dV, dW, dX, dY, aQ, dZ, bt, d0 int32
	var d1, d2, d3, d4, d5, d6, bu, d7, bv, d8, at, d9, bw, bx, ea, eb int32
	var t, ec, by, bz, bA, ed, bB, ee, ef, eg, eh, ei, ej, ek, aR, el int32
	var em, en, aS, eo, aT, ep, bC, eq, V, W, A, er, es, et, au, av int32
	var aw, eu, ev, ew, bD, ax, ay, ex, bE, w, X, ey, ez, eA, eB, eC int32
	var bF, bG, eD, eE, eF, eG, Y, Z, aa, ab, ac, eH, eI, eJ, bH, bI int32
	var bJ, bK, bL, eK, eL, aU, eM, eN, eO, eP, eQ, eR, bM, eS, eT, az int32
	var aV, eU, eV, eW, eX, eY, eZ, e0, aW, e1, bN, e2, e3, aX, e4, bO int32
	var e5, e6, bP, bQ, e7, e8, e9, fa, fb, fc, bR, fd, fe, ff, fg, fh int32
	var h, i, j, k, l, n, o, fi, fj, fk, fl, fm, fn, u, fo, fp int32
	var fq int32
	var fr, v, bS, bT, bU, fs, bV, ad, ft, fu, B, bW, bX, x, bY, bZ int64
	var ae, b0, fv, fw, b1, aY, aZ, fx, b2, E, af, b3, p int64
	_ = eE
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	a0 = l0
	d = l1
	ag = l2
	a1 = C
	y = C
	ah = C
	f = C
	g = C
	v = 0
k:
	ch = m.G1
	if ch == 2 {
		goto l
	}
	e = C
m:
	co = m.G1
	if co == 0 {
		goto n
	}
	c = a0
	F = a1
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	G = F
	ai = ah
q:
	cr = m.G1
	if G != 0 {
		goto r
	}
	a3 = 1
s:
	aC = 0
	cs = m.G1
	if base.B2i32(cs == aC)|base.B2i32(e == aC) != 0 {
		goto t
	}
	a4 = aC
u:
	if a4 != 0 {
		goto v
	}
w:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	s = ai
y:
	dg = m.G1
	if dg == 0 {
		goto z
	}
	am = G
	an = y
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	as = am
C:
	dQ = m.G1
	if dQ == 0 {
		goto D
	}
	z = as
	U = an
	ad = v
E:
	dS = m.G1
	if dS|U != 0 {
		goto F
	}
	bZ = 1
	bC = U
	ae = ad<<(uint(bZ)%64) | bZ
G:
	eq = m.G1
	if eq == 0 {
		goto H
	}
	V = bC
	W = f
	A = g
I:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	et = m.G1
	if et == 0 {
		goto L
	}
	au = z
	av = V
	aw = W
	aZ = ae
M:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	ew = m.G1
	if ew != 0 {
		goto P
	}
	fx = *(*int64)(unsafe.Add(a, uint32(c)+72))
	b2 = fx
Q:
	bD = au
	ax = av
	ay = aw
	E = b2
R:
	ex = m.G1
	if ex == 0 {
		goto S
	}
	w = bD
	X = s
T:
	ey = m.G1
	if ey == 0 {
		goto U
	}
V:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
b:
	eB = m.G1
	eC = m.G1
	if eC != 0 {
		goto X
	}
	bF = base.B2i32(ag == 2)
Y:
	if bF != 0 {
		goto Z
	}
	bG = 1
aa:
	if bG != 0 {
		goto ab
	}
ac:
	eG = m.G1
	if eG == 0 {
		goto ad
	}
	Y = w
	Z = ax
	aa = X
	ab = ay
	ac = A
	af = E
c:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 8) != 0 {
		goto ae
	}
af:
	eJ = m.G1
	if eJ == 0 {
		goto ag
	}
	bH = Y
	bI = Z
	bJ = aa
	bK = ab
	bL = ac
	b3 = af
ah:
	eK = m.G1
	if eK == 0 {
		goto ai
	}
	aU = c
aj:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
al:
	fh = m.G1
	if fh == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 40
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fr = *(*int64)(unsafe.Add(a, uint32(q)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(q)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a0 = b9
	d = cg
	ag = ca
	a1 = cb
	y = cc
	ah = cd
	f = ce
	g = cf
	v = fr
	goto k
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = o
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = n
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 40
	m.StepsLeft = b
	return 0
l:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	e = cn
	goto m
n:
	cp = m.G0
	a2 = cp - 80
	m.G0 = a2
	c = a2
	F = base.B2i32(d == 0)
	goto o
p:
	if F != 0 {
		Y = F
		Z = y
		aa = ah
		ab = f
		ac = g
		af = v
		goto c
	}
	if d&3 != 0 {
		Y = F
		Z = y
		aa = ah
		ab = f
		ac = g
		af = v
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	aB = aA & 2048
	if aB != 0 {
		Y = aA
		Z = y
		aa = aB
		ab = f
		ac = g
		af = v
		goto c
	}
	G = base.B2i32(aA&16415 != 16389)
	ai = aB
	goto q
r:
	a3 = cr
	goto s
t:
	a4 = a3
	goto u
v:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		h = c
		i = G
		j = y
		k = ai
		l = f
		n = g
		p = v
		o = 0
		goto a
	}
	goto w
x:
	H = 0
	cv = m.G1
	if cv == 2 {
		goto an
	}
	r = d
	J = H
	K = H
	a5 = H
	a6 = H
ao:
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	aj = H
aq:
	cM = m.G1
	if cM == 0 {
		goto ar
	}
	D = a5
	L = a6
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	aD = J
	N = K
	O = D
au:
	cQ = m.G1
	if cQ == 0 {
		goto av
	}
	aF = aD
aw:
	cR = m.G1
	ba = 0
	if base.B2i32(cR == ba)|base.B2i32(aj == ba) != 0 {
		goto ax
	}
ay:
	cT = m.G1
	if cT == 0 {
		goto az
	}
	bb = aF
aA:
	cU = m.G1
	if cU == 0 {
		goto aB
	}
	P = bb
	Q = N
	R = O
d:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(aj == 1) != 0 {
		goto aC
	}
aD:
	cZ = m.G1
	if cZ == 0 {
		goto aE
	}
	be = P
	bf = Q
	bg = R
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
	aG = be
aH:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(aj == 2) != 0 {
		goto aI
	}
aJ:
	c5 = m.G1
	if c5 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = 1
	df = m.G1
	if df == bi {
		h = c
		i = G
		j = y
		k = ai
		l = f
		n = g
		p = v
		o = bi
		goto a
	}
	s = bh
	goto y
an:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+16))
	r = cA
	J = cB
	K = cE
	a5 = cC
	a6 = cD
	goto ao
e:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = aK
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(S))) = r
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = aI
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	bh = 0
	goto g
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aj = cL
	goto aq
ar:
	cN = m.G0
	a7 = cN - 16
	m.G0 = a7
	D = base.B2i32(r == 0)
	L = a7
	goto as
at:
	if D != 0 {
		P = J
		Q = K
		R = D
		goto d
	}
	if r&3 != 0 {
		P = J
		Q = K
		R = D
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if cP&31 != 12 {
		P = J
		Q = K
		R = D
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r+16)))
	a9 = a8 & -2
	aD = a9
	N = a8
	O = a9
	goto au
av:
	ak = aD
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 18079216 {
		bb = ak
		goto aA
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aE != 0 {
		ak = aE
		goto aL
	}
	aF = aE
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3988(m, O, 18079216)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		aH = aF
		aI = N
		aJ = O
		aK = 0
		goto e
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	bc = r + 20
	if N&1 == 0 {
		goto aM
	}
	al = bc
aN:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(al+28))))
	if cW&14336 != 6144 {
		be = al
		bf = N
		bg = O
		goto aF
	}
	m.G0 = L + 16
	bh = al
	goto g
aM:
	cV = *(*int32)(unsafe.Add(a, uint32(bc)))
	al = cV
	goto aN
aC:
	m.StepsLeft = b - 1
	Fn3989(m, r, 16876733)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cY = m.G1
	if cY == bd {
		aH = P
		aI = Q
		aJ = R
		aK = bd
		goto e
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	c1 = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	c2 = Fn6026(m, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	aG = c1
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3962(m, aG, 16994340, L)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		aH = aG
		aI = bf
		aJ = bg
		aK = 2
		goto e
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bj = s + 28
	dh = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	bk = dh & 34815
	*(*uint16)(unsafe.Add(a, uint32(bj))) = uint16(bk)
	am = c + 48
	an = bk
	goto A
B:
	aL = 0
	dj = m.G1
	if dj == 2 {
		goto aO
	}
	aM = 18658244
	T = am
	bl = aL
	bm = aL
aP:
	ds = m.G1
	if ds == 2 {
		goto aQ
	}
	bn = aL
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
	ap = aM
	aO = bl
	aq = bm
aT:
	dC = m.G1
	bo = 0
	if base.B2i32(dC == bo)|base.B2i32(bn == bo) != 0 {
		goto aU
	}
	aP = ap
aV:
	dF = m.G1
	if dF == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		h = c
		i = am
		j = an
		k = s
		l = f
		n = g
		p = v
		o = 2
		goto a
	}
	as = br
	goto C
aO:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	dp = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	aM = do
	T = dp
	bl = dr
	bm = dq
	goto aP
aX:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aO
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 16
	br = 0
	goto h
aQ:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	bn = dy
	goto aR
aS:
	dA = m.G0
	aN = dA - 16
	m.G0 = aN
	dB = *(*int32)(unsafe.Add(a, uint32(aM)))
	ap = dB
	aO = aN + 8
	aq = aN
	goto aT
aU:
	m.StepsLeft = b - 1
	dD = Fn9678(m, ap, 1, aO)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aX
	}
	aP = dD
	goto aV
aW:
	if aP != 0 {
		goto aY
	}
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = bp
	bS = *(*int64)(unsafe.Add(a, uint32(aq)+8))
	bT = 1000000000
	bU = base.I64_div_u_s(bS, bT)
	*(*int64)(unsafe.Add(a, uint32(T))) = bU
	fs = bS - bU*bT
	*(*uint32)(unsafe.Add(a, uint32(T)+8)) = uint32(fs)
	bq = bp
aZ:
	m.G0 = aq + 16
	br = bq
	goto h
aY:
	*(*int32)(unsafe.Add(a, _consts[20])) = aP
	bq = -1
	goto aZ
D:
	if as == -1 {
		bH = as
		bI = an
		bJ = s
		bK = f
		bL = g
		b3 = v
		goto ah
	}
	bV = *(*int64)(unsafe.Add(a, uint32(c)+48))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	z = dR
	U = base.B2i32(bV - -4611686018427387904 < 0)
	ad = bV
	goto E
F:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(e == 3) != 0 {
		goto a0
	}
	aT = U
a1:
	ep = m.G1
	if ep != 0 {
		goto a2
	}
	bY = base.I64_extend_i32_u(aT)
a3:
	bC = aT
	ae = bY
	goto G
a0:
	bs = 0
	dU = m.G1
	if dU == 2 {
		goto a4
	}
	B = ad
	bt = bs
	bW = 0
a5:
	d0 = m.G1
	if d0 == 2 {
		goto a6
	}
	bu = bs
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	at = bt
	x = bW
a9:
	d9 = m.G1
	bw = 0
	if base.B2i32(d9 == bw)|base.B2i32(bu == bw) != 0 {
		goto ba
	}
	t = at
bb:
	ec = m.G1
	if ec == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eo = m.G1
	if eo == 1 {
		h = c
		i = z
		j = U
		k = s
		l = f
		n = g
		p = ad
		o = 3
		goto a
	}
	aT = aS
	goto a1
a4:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 20
	dY = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ft = *(*int64)(unsafe.Add(a, uint32(aQ)))
	fu = *(*int64)(unsafe.Add(a, uint32(aQ)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	B = ft
	bt = dZ
	bW = fu
	goto a5
bd:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = B
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = at
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = x
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	aS = 0
	goto f
a6:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bu = d6
	goto a7
a8:
	if !(uint64(B+1073741824) <= 2147483647) {
		bX = B >> 63
		d8 = *(*int32)(unsafe.Add(a, _consts[11]))
		at = d8
		x = bX ^ B - bX
		goto a9
	}
	bv = 1
	aS = base.I32_wrap_i64(B)<<(uint(bv)%32) | bv
	goto f
ba:
	bx = 1
	m.StepsLeft = b - 1
	ea = Fn3221(m, at, 2, bx)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == bx {
		goto bd
	}
	t = ea
	goto bb
bc:
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if by&16384 != 0 {
		goto be
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*int64)(unsafe.Add(a, uint32(ed))) = x
	if 4294967296 <= uint64(x) {
		goto bf
	}
	bB = base.B2i32(base.I32_wrap_i64(x) != 0)
bg:
	*(*int32)(unsafe.Add(a, uint32(t+12))) = bB
bh:
	if B < 0 {
		goto bi
	}
bj:
	aS = t
	goto f
be:
	*(*int64)(unsafe.Add(a, uint32(t+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto bk
	}
	bz = 0
bl:
	if 4294967296 <= uint64(x) {
		goto bm
	}
	bA = bz
bn:
	*(*int32)(unsafe.Add(a, uint32(t))) = by&-16744449 | bA
	goto bh
bk:
	bz = 32768
	goto bl
bm:
	bA = 65536
	goto bn
bf:
	bB = 2
	goto bg
bi:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ee & -8193
	goto bj
a2:
	bY = ad
	goto a3
H:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ae
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ae
	b0 = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = b0
	V = c + 40
	W = c + 32
	A = c + 24
	goto I
J:
	m.StepsLeft = b - 1
	Fn8180(m, V, W, A)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		h = c
		i = z
		j = V
		k = s
		l = W
		n = A
		p = ae
		o = 4
		goto a
	}
	goto K
L:
	if z != 0 {
		fw = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = fw
		b1 = 1
		aY = base.I64_extend_i32_s(z)<<(uint(b1)%64) | b1
		*(*int64)(unsafe.Add(a, uint32(c)+64)) = aY
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
		au = c + 72
		av = c + 16
		aw = c + 8
		aZ = aY
		goto M
	}
	fv = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bD = z
	ax = V
	ay = W
	E = fv
	goto R
N:
	m.StepsLeft = b - 1
	Fn8181(m, au, av, aw)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = c
		i = au
		j = av
		k = s
		l = aw
		n = A
		p = aZ
		o = 5
		goto a
	}
	goto O
P:
	b2 = aZ
	goto Q
S:
	*(*int64)(unsafe.Add(a, uint32(s))) = E
	bE = base.I32_wrap_i64(E)
	w = bE
	X = bE & 1
	goto T
U:
	if X != 0 {
		goto b
	}
	if w == 0 {
		goto b
	}
	if w&2 != 0 {
		goto b
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn4436(m, d, w)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = c
		i = w
		j = ax
		k = X
		l = ay
		n = A
		p = E
		o = 6
		goto a
	}
	goto b
X:
	bF = w
	goto Y
Z:
	bG = eB
	goto aa
ab:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(e == 7) != 0 {
		goto bo
	}
bp:
	goto ac
bo:
	m.StepsLeft = b - 1
	eE = Fn8262(m, d, ag)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = c
		i = w
		j = ax
		k = X
		l = ay
		n = A
		p = E
		o = 7
		goto a
	}
	goto bp
ad:
	m.G0 = c + 80
	m.StepsLeft = b
	return d
ae:
	m.StepsLeft = b - 1
	Fn4072(m, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		h = c
		i = Y
		j = Z
		k = aa
		l = ab
		n = ac
		p = af
		o = 8
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eL = *(*int32)(unsafe.Add(a, _consts[20]))
	aU = eL
	goto aj
ak:
	eN = m.G1
	if eN == 2 {
		goto bq
	}
	az = aU
	aV = 16876485
br:
	eU = m.G1
	if eU == 2 {
		goto bs
	}
	aW = 0
bt:
	e1 = m.G1
	bN = 0
	if base.B2i32(e1 == bN)|base.B2i32(aW == bN) != 0 {
		goto bu
	}
	aX = az
bv:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(aW == 1) != 0 {
		goto bw
	}
bx:
	e6 = m.G1
	if e6 == 0 {
		goto by
	}
bz:
	fg = m.G1
	if fg == 1 {
		h = aU
		i = bH
		j = bI
		k = bJ
		l = bK
		n = bL
		p = b3
		o = 9
		goto a
	}
	goto al
bq:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bM)))
	eT = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	az = eS
	aV = eT
	goto br
i:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = bQ
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aV
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 8
	goto bz
bs:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	aW = e0
	goto bt
bu:
	m.StepsLeft = b - 1
	e2 = Fn4061(m, az, aV)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		bP = az
		bQ = 0
		goto i
	}
	aX = e2
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn4091(m, aX)
	a = m.M
	b = m.StepsLeft
	bO = 1
	e5 = m.G1
	if e5 == bO {
		bP = aX
		bQ = bO
		goto i
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8286(m *base.Module, l0 int32, l1 int32) int32 {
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
	ax = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if ax == r {
		goto i
	}
j:
	av = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18310926899920143615 <= uint64(av-67908586878892801) {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, _consts[20])) = 61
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
	aR = Fn9730(m, b)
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
	an = 18080952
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
	*(*int32)(unsafe.Add(a, uint32(l1+40))) = 16935276
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 0
	I = l1
b:
	m.G0 = b + 48
	m.StepsLeft = c
	return I
i:
	ay = 1
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(ay)
	goto j
k:
	J = 0
	m.StepsLeft = c - 1
	Fn9728(m, l1+32, l1+36, J, l1+40)
	a = m.M
	c = m.StepsLeft
	aK = int64(*(*int32)(unsafe.Add(a, uint32(l1)+36)))
	m.StepsLeft = c - 1
	az = Fn9727(m, av+aK, l1)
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
	A = 18080964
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
	ac = 18080952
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
	C = 18080964
	D = 364
	goto f
z:
	C = 18080952
	D = 365
	goto f
A:
	an = 18080964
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
func Fn8535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cI = *(*int32)(unsafe.Add(a, _consts[102]))
	Y = cI
	Z = a3
	goto au
av:
	if Y == 0 {
		goto aB
	}
	cK = *(*int32)(unsafe.Add(a, _consts[103]))
	if cK == 0 {
		aE = Y
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = a4
	aa = a4
	goto aw
aB:
	aE = 18715472
	goto l
ax:
	m.StepsLeft = b - 1
	cM = Fn8833(m, aa)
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
	c6 = Fn7433(m, A, ac, B)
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
	bj = *(*int32)(unsafe.Add(a, _consts[45]))
	if bj != 0 {
		goto aD
	}
	bk = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dp = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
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
	E = *(*int32)(unsafe.Add(a, _consts[105]))
	ak = E + D&524287*20
	bn = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	if bn == 0 {
		goto s
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if uint32(ds) < 10 {
		goto s
	}
	bo = *(*int32)(unsafe.Add(a, _consts[106]))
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
	dh = *(*int32)(unsafe.Add(a, _consts[45]))
	if dh != 0 {
		l = k
		goto b
	}
	di = m.G0
	aK = 16
	aL = di - aK
	m.G0 = aL
	bh = *(*int32)(unsafe.Add(a, _consts[22]))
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
	dB = Fn8447(m, d)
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
	d1 = Fn8447(m, e)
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
	d5 = Fn7433(m, at, ap, au)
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
	ec = Fn7376(m, bT, ap, I+11)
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
	eq = Fn8454(m, L, o, 10)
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
func Fn8603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var f, aZ, a0, a1, a2, a3, b, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var bd, be, bf, bg, bh, bi, bj, bk, h, i, p, j, L, ae, d, o int32
	var af, ap, aq, N, ar, as, O, at, P, bl, bm, bn, bo, bp, bq, br int32
	var q, bs, au, av, aw, bt, ax, bu, ag, Q, ah, R, S, bv, ay, ai int32
	var k, bw, bx, az, by, bz, u, T, bA, aA, aB, bB, bC, aj, bD, v int32
	var U, bE, bF, aC, bG, aD, w, l, x, bH, aE, ak, aF, aG, aH, aI int32
	var g, n, V, r, s, t, bI, al, bJ, bK, am, W, aJ, an, bL, bM int32
	var bN, X, y, Y, Z, bO, bP, bQ, aa, bR, bS, bT, bU, ab, ac, bV int32
	var bW, ad, bX, bY, bZ, aK, b0, aL, aM, aN, aO, aP, aQ, b1, aR, b2 int32
	var b3, b4, b5, b6, b7, b8, aS, b9, ca, cb, cc, cd, ce, cf, aT, cg int32
	var ch, aU, aV, ao, ci, aW, aX, cj, ck, cl, cm, cn, co, cp, aY, cq int32
	var cr, cs, ct, cu, cv, cw, z, A, B, C, D, E, F, G, H, I int32
	var J, K, cx, cy, cz, cA, cB, cC, c, cD, cE, cF int32
	_ = bY
	f = 0
	aZ = m.G1
	if aZ == 2 {
		goto d
	}
	h = l0
	i = l1
	p = l2
	j = l3
	L = l4
	ae = l5
	d = l6
	o = l7
	af = l8
	ap = f
	aq = f
	N = f
	ar = f
	as = f
	O = f
	at = f
	P = f
e:
	bl = m.G1
	if bl == 2 {
		goto f
	}
	q = f
g:
	bs = m.G1
	if bs == 0 {
		goto h
	}
	ag = ap
	Q = aq
	ah = ar
	R = as
	S = at
i:
	bv = m.G1
	if bv == 0 {
		goto j
	}
	ai = ag
	k = Q
k:
	bw = m.G1
	if bw == 0 {
		goto l
	}
	u = d
	T = ai
m:
	bA = m.G1
	aA = 0
	if base.B2i32(bA == aA)|base.B2i32(q == aA) != 0 {
		goto n
	}
	aj = T
o:
	bD = m.G1
	if bD == 0 {
		w = u
		l = aj
		x = k
		goto b
	}
	v = u
	U = aj
c:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
	aD = U
q:
	w = v
	l = aD
	x = k
b:
	bH = m.G1
	if bH == 0 {
		goto r
	}
	g = w
	n = x
	V = N
	r = R
	s = O
	t = P
s:
	bI = m.G1
	if bI == 0 {
		goto t
	}
	X = i
	y = p
	Y = o
	Z = V
u:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	aa = g
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	ab = X
	ac = j
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	ad = ab
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(q == 3) != 0 {
		goto B
	}
C:
	aK = ad
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	aL = aK
	aM = y
	aN = ac
	aO = aa
	aP = Y
	aQ = Z
F:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(q == 4) != 0 {
		goto G
	}
H:
	cw = m.G1
	if cw == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 68
	a3 = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	be = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = a4
	i = bk
	p = a5
	j = a6
	L = a7
	ae = a8
	d = a9
	o = ba
	af = bb
	ap = bc
	aq = bd
	N = be
	ar = bf
	as = bg
	O = bh
	at = bi
	P = bj
	goto e
a:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = K
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 68
	m.StepsLeft = e
	return 0
f:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	q = br
	goto g
h:
	au = 2
	av = 0
	aw = base.B2i32(j == av)
	if aw == av {
		goto J
	}
	ax = au
K:
	bu = *(*int32)(unsafe.Add(a, uint32(i+8)))
	ag = au
	Q = base.B2i32(d == 0)
	ah = ax
	R = aw
	S = bu
	goto i
J:
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	ax = bt
	goto K
j:
	if Q != 0 {
		w = d
		l = ag
		x = Q
		goto b
	}
	ay = d & 3
	ai = ay - 1
	k = ay
	goto k
l:
	switch ai {
	case 0, 2:
		goto L
	default:
	}
	bx = base.B2i32(d&255 == 14)
	if d&255 == 14 {
		v = d
		U = bx
		goto c
	}
	if k != 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	by = base.B2i32(az&31 == 20)
	if az&31 == 20 {
		v = d
		U = by
		goto c
	}
	w = d
	l = d
	x = k
	goto b
L:
	bz = *(*int32)(unsafe.Add(a, _consts[107]))
	u = d & -4
	T = bz
	goto m
M:
	w = d
	l = d
	x = k
	goto b
n:
	aB = 0
	m.StepsLeft = e - 1
	bB = Fn8573(m, h, u, T, aB)
	a = m.M
	e = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = i
		A = p
		B = j
		C = u
		D = o
		E = T
		F = k
		G = N
		H = R
		I = O
		J = P
		K = aB
		goto a
	}
	aj = bB
	goto o
p:
	m.StepsLeft = e - 1
	bF = Fn6386(m, v)
	a = m.M
	e = m.StepsLeft
	aC = 1
	bG = m.G1
	if bG == aC {
		z = i
		A = p
		B = j
		C = v
		D = o
		E = U
		F = k
		G = N
		H = R
		I = O
		J = P
		K = aC
		goto a
	}
	aD = bF
	goto q
r:
	aE = h + 8
	ak = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = 28
	aG = ak - aF
	aH = ak + 4
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	g = ak
	n = aI
	V = base.B2i32(uint32(aG) <= uint32(aI+aF))
	r = aE
	s = aG
	t = aH
	goto s
t:
	if V != 0 {
		aL = i
		aM = p
		aN = j
		aO = g
		aP = o
		aQ = V
		goto F
	}
	al = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(i+al)))
	bK = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int64)(unsafe.Add(a, uint32(g-al))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	am = n + al
	if o != 0 {
		goto N
	}
	W = 1717960833
O:
	if ae != 0 {
		goto P
	}
	aJ = W
Q:
	*(*int32)(unsafe.Add(a, uint32(am))) = aJ
	*(*int32)(unsafe.Add(a, uint32(n+4))) = bK | 1
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	an = 12
	*(*int32)(unsafe.Add(a, uint32(g-an))) = am
	*(*int32)(unsafe.Add(a, uint32(g-20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(g-24))) = n + an
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bL - af<<2
	*(*int32)(unsafe.Add(a, uint32(g-16))) = p
	bM = *(*int32)(unsafe.Add(a, uint32(S+8)))
	bN = *(*int32)(unsafe.Add(a, uint32(S+an)))
	X = bN
	y = bM
	Y = W
	Z = am
	goto u
N:
	W = 1717960897
	goto O
P:
	aJ = W | 1024
	goto Q
v:
	m.StepsLeft = e - 1
	bP = m.T0[y].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ah, X, j, L, l)
	a = m.M
	e = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		z = X
		A = y
		B = j
		C = g
		D = Y
		E = l
		F = n
		G = Z
		H = r
		I = s
		J = t
		K = 2
		goto a
	}
	aa = bP
	goto w
x:
	bS = *(*int32)(unsafe.Add(a, uint32(r)))
	bT = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bU = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ab = base.B2i32(bT&(bU^-1) == 0)
	ac = bS
	goto y
z:
	if ab != 0 {
		aK = ab
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(h+28)))
	ad = bW
	goto A
B:
	m.StepsLeft = e - 1
	bY = Fn7982(m, ad, 0)
	a = m.M
	e = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		z = ad
		A = y
		B = ac
		C = aa
		D = Y
		E = l
		F = n
		G = Z
		H = r
		I = s
		J = t
		K = 3
		goto a
	}
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = ac + 28
	m.StepsLeft = e
	return aa
G:
	aR = 0
	b2 = m.G1
	if b2 == 2 {
		goto R
	}
	aS = aR
S:
	b9 = m.G1
	if b9 == 2 {
		goto T
	}
	aT = aR
U:
	cg = m.G1
	if cg == 0 {
		goto V
	}
	ao = aS
W:
	ci = m.G1
	aW = 0
	if base.B2i32(ci == aW)|base.B2i32(aT == aW) != 0 {
		goto X
	}
Y:
	ck = m.G1
	if ck == 0 {
		goto Z
	}
aa:
	cv = m.G1
	if cv == 1 {
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = l
		F = n
		G = aQ
		H = r
		I = s
		J = t
		K = 4
		goto a
	}
	goto H
R:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aS = b8
	goto S
ab:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aY = 4
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aY
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ao
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + aY
	goto aa
T:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aT = cf
	goto U
V:
	ch = m.G0
	aU = ch - 16
	m.G0 = aU
	aV = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = aV
	ao = aV
	goto W
X:
	aX = 1
	m.StepsLeft = e - 1
	Fn8566(m, ao, aX)
	a = m.M
	e = m.StepsLeft
	cj = m.G1
	if cj == aX {
		goto ab
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
		B = 18731348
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
	aM = 18732892
ad:
	B = aM
c:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	ag = *(*int32)(unsafe.Add(a, _consts[22]))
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
	B = 18731344
	goto c
aa:
	B = 18731340
	goto c
ac:
	aM = 18731276
	goto ad
r:
	aO = 1
	m.StepsLeft = b - 1
	bS = Fn8701(m, g, L, c, d, aO)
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
		D = 18731348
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
	aP = 18732892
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
	D = 18731344
	goto d
af:
	D = 18731340
	goto d
ah:
	aP = 18731276
	goto ai
x:
	m.StepsLeft = b - 1
	bX = Fn8587(m, P, d, 0)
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
	cn = Fn8685(m, T, x, W)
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
	cu = Fn8598(m, o, ao, ap)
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
	cK = Fn8729(m, g, L, c, d, I, J, j, i, K)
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
	Fn8060(m, a6)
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
	cR = Fn8612(m, g, z, d, I, J, h, K)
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
	Fn8730(m, Z, aa)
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
	df = Fn4419(m)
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
	Fn8566(m, p, ac)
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
	Fn3982(m, 16937325, 0)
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
	Fn4111(m, p, 6)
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
func Fn8675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	cU = *(*int32)(unsafe.Add(a, _consts[108]))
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
	Fn4072(m, W)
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
	Fn3370(m, X)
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
	Fn3965(m, Y, bx)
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
	dA = *(*int32)(unsafe.Add(a, _consts[45]))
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
	bE = *(*int32)(unsafe.Add(a, _consts[71]))
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	if bF != 0 {
		ad = bF
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, _consts[22]))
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
	bN = *(*int32)(unsafe.Add(a, _consts[45]))
	if bN != 0 {
		aO = bN
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, _consts[22]))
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
	Fn9054(m, aP, af, ac)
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
	eg = Fn8653(m, c, e, g, B, ai, ah, bV, bV, y)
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
	ej = *(*int32)(unsafe.Add(a, _consts[45]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[71]))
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
	H = 16995888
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
	eJ = Fn8697(m)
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
	eN = Fn8798(m, ap)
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
	eS = Fn3969(m, 0, aq, ar, H, C)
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
	eY = Fn8681(m, aU, aV, b4, aW)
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
	K = 16995888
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
	fx = Fn8697(m)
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
	fB = Fn8798(m, aw)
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
	fG = Fn3969(m, 0, ax, ay, K, D)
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
	fM = Fn8681(m, a5, a6, cc, a7)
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
	gq = Fn8408(m, aD)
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
	gu = Fn7916(m, gt)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = gu
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn3973(m, 3, 16805801, E)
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
	gL = *(*int32)(unsafe.Add(a, _consts[71]))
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
	Fn8160(m, i)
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
	gS = Fn7914(m, e)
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
	gW = Fn8655(m, bk, bm, bl)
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
func Fn8775(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, cG, cH, cI, cJ, cK, i, cL, cM, cN, cO, cP, cQ, cR, cS, bj int32
	var bk, bl, aM, bm, W, aN, bn, cT, cU, cV, cW, cX, cY, cZ, o, c0 int32
	var c1, aO, A, X, c2, c3, bo, c4, c5, bp, B, j, bq, br, c6, c7 int32
	var C, bs, bt, bu, bv, Y, Z, aa, ab, ac, aP, ad, ae, af, D, E int32
	var c8, bw, aQ, c9, da, db, dc, dd, bx, de, df, by, aR, dg, dh, di int32
	var dj, dk, dl, dm, aS, dn, do, ag, dp, bz, dq, dr, f, ds, dt, aT int32
	var du, dv, bA, dw, dx, dy, bB, bC, bD, dz, dA, dB, dC, dD, dE, bE int32
	var dF, dG, dH, bF, dI, e, dJ, bG, ah, dK, bH, bI, bJ, bK, ai, g int32
	var aj, dL, bL, bM, ak, al, F, dM, aU, bN, dN, bO, bP, bQ, bR, G int32
	var aV, am, bS, dO, dP, bT, c, an, dQ, dR, dS, dT, dU, bU, ao, aW int32
	var dV, dW, bV, dX, bW, ap, aq, dY, bX, bY, ar, dZ, aX, bZ, b0, b1 int32
	var b2, b3, b4, aY, aZ, as, k, d0, at, au, d1, b5, d2, H, d3, b6 int32
	var a0, a1, a2, d4, b7, b8, b9, p, d5, d6, ca, I, cb, a3, d7, a4 int32
	var d8, d9, ea, av, q, aw, eb, J, ec, ed, ee, ef, eg, r, eh, ei int32
	var ej, ek, el, em, ax, a5, cc, cd, ce, cf, en, eo, ep, eq, er, es int32
	var et, cg, eu, ch, ci, ev, cj, ck, cl, a6, cm, ay, a7, cn, a8, ew int32
	var ex, co, n, a9, ey, ez, eA, eB, eC, cp, ba, bb, eD, cq, cr, eE int32
	var eF, eG, bc, cs, ct, eH, eI, eJ, eK, eL, eM, eN, eO, s, eP, eQ int32
	var eR, az, eS, cu, eT, bd, eU, aA, cv, eV, be, cw, cx, t, u, v int32
	var w, x, y, eW, eX, eY, bf, eZ, bg, e0, e1, e2, e3, e4, bh, e5 int32
	var e6, e7, d, cy, K, e8, e9, fa, fb, fc, fd, fe, L, ff, N, fg int32
	var aB, aC, aD, fh, cz, fi, cA, fj, fk, fl, cB, z, fm, fn, aE, cC int32
	var fo, cD, fp, fq, fr, cE, fs, aF, aG, ft, cF, fu, fv, fw, aH, aI int32
	var fx, fy, fz, aJ, aK, aL, fA, fB, fC, fD, fE, fF, bi, fG, fH, fI int32
	var fJ, fK, O, P, Q, R, S, T, U, V, fL, fM, fN, fO, fP, fQ int32
	var l, fR, fS, fT int32
	_, _ = dv, eE
	h = 0
	cG = m.G1
	if cG == 2 {
		goto m
	}
	bj = l0
	bk = h
	bl = h
	aM = h
	bm = h
	W = h
	aN = h
	bn = h
n:
	cT = m.G1
	if cT == 2 {
		goto o
	}
	o = h
p:
	c0 = m.G1
	if c0 == 0 {
		goto q
	}
	aP = bj
	ad = bk
	ae = bl
	af = aM
	D = bm
	E = bn
r:
	c8 = m.G1
	bw = 0
	if base.B2i32(c8 == bw)|base.B2i32(o == bw) != 0 {
		goto s
	}
	e = aN
t:
	dJ = m.G1
	if dJ == 0 {
		goto u
	}
	ah = aP
v:
	dK = m.G1
	if ah != 0 {
		goto w
	}
	bH = 1
x:
	if bH == 0 {
		t = ah
		u = ad
		v = ae
		w = af
		x = D
		y = W
		goto b
	}
	bI = ah
	bJ = ad
	bK = ae
	ai = af
	g = D
	aj = W
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto z
	}
	ak = bI
	al = bJ
	F = bK
A:
	dM = m.G1
	if dM == 0 {
		goto B
	}
	bP = ak
	bQ = al
	bR = ai
C:
	G = bP
	aV = bQ
	am = bR
	bS = aj
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = m.G1
	if dO == 0 {
		goto E
	}
	c = aV
	an = bS
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	ao = c
	aW = an
H:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	bW = ao
J:
	ap = bW
	aq = aW
g:
	dY = m.G1
	if dY == 0 {
		goto K
	}
	b1 = G
	b2 = ap
	b3 = am
	b4 = aq
L:
	aY = b1
	aZ = b2
	as = b3
	k = b4
j:
	d0 = m.G1
	if d0 == 0 {
		goto M
	}
	b7 = aY
	b8 = aZ
	b9 = F
	p = as
N:
	d5 = m.G1
	if d5 == 0 {
		goto O
	}
	ca = b7
P:
	I = ca
	cb = b8
	a3 = b9
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 == 0 {
		goto R
	}
	av = I
	q = cb
	aw = a3
S:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(o == 2) != 0 {
		goto T
	}
	cu = av
U:
	eT = m.G1
	if eT == 0 {
		goto V
	}
	cw = cu
	cx = aw
W:
	t = cw
	u = q
	v = cx
	w = p
	x = g
	y = k
b:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	bf = t
Y:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(o == 4) != 0 {
		goto Z
	}
aa:
	fK = m.G1
	if fK == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	cM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(i)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = cL
	bk = cS
	bl = cM
	aM = cN
	bm = cO
	W = cP
	aN = cR
	bn = cQ
	goto n
a:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = V
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = U
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 32
	m.StepsLeft = b
	return 0
o:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	o = cZ
	goto p
q:
	c1 = m.G0
	aO = c1 - 16
	m.G0 = aO
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = A
	X = *(*int32)(unsafe.Add(a, uint32(A+8)))
	c2 = *(*int32)(unsafe.Add(a, uint32(X+44)))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	bo = c3 & 128
	if bo == 0 {
		goto ac
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	c5 = *(*int32)(unsafe.Add(a, uint32(A+4)))
	bp = c5 << 2
	B = c4 + bp
	j = X + 72
	bq = bp
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 0
	c6 = base.B2i32(uint32(B) <= uint32(j-16))
	if uint32(B) <= uint32(j-16) {
		Y = j
		Z = bq
		aa = c6
		ab = B
		ac = br
		goto h
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	C = *(*int32)(unsafe.Add(a, uint32(c7)))
	bs = 0
	bt = base.B2i32(C&128 == bs)
	if bt == bs {
		goto ae
	}
	Y = j
	Z = C
	aa = bt
	ab = B
	ac = j - 16
h:
	aP = Y
	ad = Z
	ae = aa
	af = ab
	D = ac
	E = aO
	goto r
ac:
	Y = X
	Z = A
	aa = bo
	ab = aM
	ac = X + 28
	goto h
ae:
	bu = j + 28
	bv = C & 2048
	if bv != 0 {
		j = bu
		bq = C
		goto ad
	}
	Y = bu
	Z = C
	aa = bv
	ab = B
	ac = br
	goto h
s:
	aQ = 0
	c9 = m.G1
	if c9 == 2 {
		goto af
	}
	by = aQ
	aR = aQ
ag:
	dg = m.G1
	if dg == 2 {
		goto ah
	}
	aS = aQ
ai:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	ag = by
ak:
	dp = m.G1
	bz = 0
	if base.B2i32(dp == bz)|base.B2i32(aS == bz) != 0 {
		goto al
	}
	f = ag
am:
	ds = m.G1
	if ds == 0 {
		goto an
	}
	aT = aR
ao:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aS == 1) != 0 {
		goto ap
	}
aq:
	dx = m.G1
	if dx == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G1
	if dI == 1 {
		O = aP
		P = ad
		Q = ae
		R = af
		S = D
		T = W
		U = aN
		V = 0
		goto a
	}
	e = bF
	goto t
af:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(bx)))
	df = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	by = de
	aR = df
	goto ag
l:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = bD
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bF = 0
	goto k
ah:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aS = dm
	goto ai
aj:
	do = *(*int32)(unsafe.Add(a, _consts[78]))
	ag = do
	goto ak
al:
	m.StepsLeft = b - 1
	dq = Fn4432(m, ag, 8, 40)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bB = ag
		bC = aR
		bD = 0
		goto l
	}
	f = dq
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 2
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dt | 16777216
	aT = f + 16
	goto ao
ap:
	m.StepsLeft = b - 1
	dv = Fn7419(m, aT, 17962032, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	dw = m.G1
	if dw == bA {
		bB = f
		bC = aT
		bD = bA
		goto l
	}
	goto aq
ar:
	dy = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = dy | 32768
	m.StepsLeft = b - 1
	Fn4438(m)
	a = m.M
	b = m.StepsLeft
	bF = f
	goto k
u:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(e+4))) = bG
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = e
	ah = base.B2i32(D == bG)
	goto v
w:
	bH = dK
	goto x
z:
	bL = g + 8
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	ak = bM
	al = base.B2i32(bM == 0)
	F = bL
	goto A
B:
	if al != 0 {
		aY = ak
		aZ = al
		as = ai
		k = aj
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	dN = base.B2i32(bN == 0)
	if bN == 0 {
		aY = dN
		aZ = aU
		as = ai
		k = aj
		goto j
	}
	bO = 0
	bP = bO
	bQ = aU
	bR = bO
	goto C
E:
	dP = *(*int32)(unsafe.Add(a, uint32(aV+24)))
	bT = *(*int32)(unsafe.Add(a, uint32(dP+G)))
	c = bT
	an = base.B2i32(bT == 0)
	goto F
G:
	if an != 0 {
		ap = c
		aq = an
		goto g
	}
	dR = base.B2i32(base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) == 0)
	if base.B2i32(c&14 == 0)&base.B2i32(174 < uint32(c)) == 0 {
		ap = c
		aq = dR
		goto g
	}
	dS = base.B2i32(uint32(c-3904) < 144)
	if uint32(c-3904) < 144 {
		ap = c
		aq = dS
		goto g
	}
	dT = base.B2i32(c&1 == 0)
	if c&1 == 0 {
		goto as
	}
	bU = c<<8 | 14
at:
	ao = bU
	aW = dT
	goto H
as:
	m.StepsLeft = b - 1
	dU = Fn7914(m, c)
	a = m.M
	b = m.StepsLeft
	bU = dU
	goto at
I:
	m.StepsLeft = b - 1
	dW = Fn4718(m, e, ao, 4738, 0)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dX = m.G1
	if dX == bV {
		O = G
		P = ao
		Q = F
		R = am
		S = g
		T = aW
		U = e
		V = bV
		goto a
	}
	bW = dW
	goto J
K:
	bX = 4
	bY = G + bX
	ar = am + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	aX = *(*int32)(unsafe.Add(a, uint32(dZ+bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	b0 = base.B2i32(uint32(ar) < uint32(bZ))
	if uint32(ar) < uint32(bZ) {
		G = bY
		aV = aX
		am = ar
		bS = b0
		goto D
	}
	b1 = bY
	b2 = aX
	b3 = ar
	b4 = b0
	goto L
M:
	at = g + 16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if d1&2 != 0 {
		t = at
		u = au
		v = F
		w = as
		x = g
		y = k
		goto b
	}
	b5 = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(au-b5)))
	H = d2 & -4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	b6 = d3 & b5
	if b6 != 0 {
		b7 = at
		b8 = au
		b9 = b6
		p = H
		goto N
	}
	a0 = at
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = a0 + 28
	d4 = base.B2i32(a1 != H)
	if a1 != H {
		a0 = a2
		goto au
	}
	bI = a2
	bJ = a1
	bK = d4
	ai = H
	g = a2 - 44
	aj = k
	goto y
O:
	d6 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ca = d6
	goto P
R:
	a4 = I + 8
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8))))
	if d9&16 != 0 {
		t = I
		u = a4
		v = a3
		w = p
		x = g
		y = k
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(I+4)))
	av = ea
	q = a4
	aw = E + 8
	goto S
T:
	J = 0
	ec = m.G1
	if ec == 2 {
		goto av
	}
	ax = av
	a5 = aw
	cc = J
	cd = J
	ce = J
	cf = J
aw:
	en = m.G1
	if en == 2 {
		goto ax
	}
	cg = J
ay:
	eu = m.G1
	if eu == 0 {
		goto az
	}
	ck = ax
	cl = cc
	a6 = cd
	cm = cf
aA:
	ay = ck
	a7 = cl
	cn = ce
	a8 = cm
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = m.G1
	if ew == 0 {
		goto aC
	}
	n = a7
	a9 = cn
aD:
	ey = m.G1
	if ey == 0 {
		goto aE
	}
	ba = n
	bb = a9
aF:
	eD = m.G1
	cq = 0
	if base.B2i32(eD == cq)|base.B2i32(cg == cq) != 0 {
		goto aG
	}
c:
	eG = m.G1
	if eG == 0 {
		goto aH
	}
aI:
	eI = m.G1
	if eI == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eS = m.G1
	if eS == 1 {
		O = av
		P = q
		Q = aw
		R = p
		S = g
		T = k
		U = e
		V = 2
		goto a
	}
	cu = az
	goto U
av:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 24
	eg = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	ei = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(r)+12))
	el = *(*int32)(unsafe.Add(a, uint32(r)+16))
	em = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ax = eh
	a5 = ei
	cc = ej
	cd = em
	ce = ek
	cf = el
	goto aw
aK:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = cr
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = a6
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 24
	az = 0
	goto d
ax:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	cg = et
	goto ay
az:
	if ax == 0 {
		goto aL
	}
	ch = ax + 4
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	ev = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	if ev == 0 {
		goto aM
	}
	cj = 0
	ck = cj
	cl = ci
	a6 = ch
	cm = cj
	goto aA
aL:
	az = 0
	goto d
aM:
	az = 1
	goto d
aC:
	ex = *(*int32)(unsafe.Add(a, uint32(a7+24)))
	co = *(*int32)(unsafe.Add(a, uint32(ex+ay)))
	n = co
	a9 = base.B2i32(co == 0)
	goto aD
aE:
	if a9 != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	ez = Fn7923(m, n)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	eA = Fn6381(m, n)
	a = m.M
	b = m.StepsLeft
	if eA != 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a5)))
	if n&1 != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	eC = Fn7914(m, n)
	a = m.M
	b = m.StepsLeft
	cp = eC
aO:
	ba = cp
	bb = eB
	goto aF
aN:
	cp = n<<8 | 14
	goto aO
aG:
	cr = 0
	m.StepsLeft = b - 1
	eE = Fn4718(m, bb, ba, 4738, cr)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto aK
	}
	goto c
aH:
	bc = a8 + 1
	cs = *(*int32)(unsafe.Add(a, uint32(a6)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+8)))
	eH = base.B2i32(uint32(bc) < uint32(ct))
	if uint32(bc) < uint32(ct) {
		ay = ay + 4
		a7 = cs
		cn = eH
		a8 = bc
		goto aB
	}
	goto aI
aJ:
	az = 1
	goto d
V:
	bd = *(*int32)(unsafe.Add(a, uint32(q)))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	aA = eU & 2
	if aA != 0 {
		t = bd
		u = q
		v = aA
		w = p
		x = g
		y = k
		goto b
	}
	cv = 4
	eV = *(*int32)(unsafe.Add(a, uint32(bd-cv)))
	be = *(*int32)(unsafe.Add(a, uint32(eV&-4+cv)))
	if be != 0 {
		I = be
		cb = q
		a3 = aA
		goto Q
	}
	cw = be
	cx = aA
	goto W
X:
	m.StepsLeft = b - 1
	eX = Fn4754(m, e)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		O = t
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = e
		V = 3
		goto a
	}
	bf = eX
	goto Y
Z:
	bg = 0
	e0 = m.G1
	if e0 == 2 {
		goto aP
	}
	d = e
	cy = bg
	K = bg
aQ:
	e8 = m.G1
	if e8 == 2 {
		goto aR
	}
	L = bg
aS:
	ff = m.G1
	if ff != 0 {
		goto aT
	}
	N = base.B2i32(d == 0)
aU:
	fg = m.G1
	if fg == 0 {
		goto aV
	}
	aC = N
	aD = K
aW:
	fh = m.G1
	if aD != 0 {
		goto aX
	}
	cz = 1
aY:
	if cz != 0 {
		goto aZ
	}
	z = aC
a0:
	fm = m.G1
	fn = m.G1
	if fn != 0 {
		goto a1
	}
	aE = base.B2i32(uint32(z) < 33554432)
a2:
	if aE != 0 {
		goto a3
	}
	cC = 1
a4:
	if cC != 0 {
		goto a5
	}
a6:
	fr = m.G1
	if fr == 0 {
		goto a7
	}
	aF = z
	aG = aE
a8:
	ft = m.G1
	if aG != 0 {
		goto a9
	}
	cF = 1
ba:
	if cF != 0 {
		goto bb
	}
bc:
	fw = m.G1
	if fw == 0 {
		goto e
	}
	aH = aF
	aI = aG
i:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(L == 3) != 0 {
		goto bd
	}
be:
	fz = m.G1
	if fz == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fJ = m.G1
	if fJ == 1 {
		O = bf
		P = u
		Q = v
		R = w
		S = x
		T = y
		U = e
		V = 4
		goto a
	}
	goto aa
aP:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 12
	e4 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bh)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	d = e5
	cy = e6
	K = e7
	goto aQ
f:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = aL
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = d
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aK
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 12
	goto e
aR:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	L = fe
	goto aS
aT:
	N = cy
	goto aU
aV:
	if N != 0 {
		aH = N
		aI = K
		goto i
	}
	if d&3 != 0 {
		aH = N
		aI = K
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if aB&2048 != 0 {
		aH = aB
		aI = K
		goto i
	}
	aC = aB
	aD = base.B2i32(aB&16415 != 16389)
	goto aW
aX:
	cz = fh
	goto aY
aZ:
	fi = m.G1
	cA = 0
	if base.B2i32(fi == cA)|base.B2i32(L == cA) != 0 {
		goto bg
	}
bh:
	fk = m.G1
	if fk != 0 {
		goto bi
	}
	fl = *(*int32)(unsafe.Add(a, uint32(d)))
	cB = fl
bj:
	z = cB
	goto a0
bg:
	m.StepsLeft = b - 1
	Fn7533(m, d)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		aJ = aC
		aK = aD
		aL = 0
		goto f
	}
	goto bh
bi:
	cB = aC
	goto bj
a1:
	aE = aD
	goto a2
a3:
	cC = fm
	goto a4
a5:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(L == 1) != 0 {
		goto bk
	}
bl:
	fq = m.G1
	if fq == 0 {
		goto e
	}
	goto a6
bk:
	m.StepsLeft = b - 1
	Fn4703(m, d, 2601, 0)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fp = m.G1
	if fp == cD {
		aJ = z
		aK = aE
		aL = cD
		goto f
	}
	goto bl
a7:
	if z&32768 != 0 {
		cE = d + 16
		m.StepsLeft = b - 1
		Fn7428(m, cE)
		a = m.M
		b = m.StepsLeft
		fs = *(*int32)(unsafe.Add(a, uint32(d)))
		aF = cE
		aG = base.B2i32(fs&-33521664 != 32768)
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z & 16809983
	goto e
a9:
	cF = ft
	goto ba
bb:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(L == 2) != 0 {
		goto bm
	}
bn:
	goto bc
bm:
	m.StepsLeft = b - 1
	Fn7460(m, aF)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		aJ = aF
		aK = aG
		aL = 2
		goto f
	}
	goto bn
bd:
	m.StepsLeft = b - 1
	Fn4072(m, d)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		aJ = aH
		aK = aI
		aL = 3
		goto f
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.G0 = E + 16
	m.StepsLeft = b
	return bf
}
func Fn9208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>8))+uint32(_consts[109]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h)>>(uint(W)%32))&31|bo<<5)+uint32(_consts[110]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h&7|bp<<(uint(W)%32))+uint32(_consts[111]))))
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 16831645
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 16908125
	*(*int32)(unsafe.Add(a, uint32(i))) = 16981192
	x = i
	goto ae
af:
	m.StepsLeft = c - 1
	bJ = Fn9792(m, 18700336, 17010044, x)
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
	an = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[112]))))
	if B != 0 {
		goto aD
	}
	p = C & int32(base.Ui32(int32(255))>>(uint(an)%32))
aE:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+B<<4)+uint32(_consts[113]))))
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
	Fn9721(m, 16950255, 16908125, 335, 16789028)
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
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>8))+uint32(_consts[109]))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>(uint(as)%32))&31|cj<<5)+uint32(_consts[110]))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j&7|ck<<(uint(as)%32))+uint32(_consts[111]))))
	au = 4
	q = base.B2i32(uint32(int32(uint32(at&240)>>(uint(au)%32))) <= uint32(z)) & int32(uint32(at&au)>>2)
	goto f
E:
	m.StepsLeft = c
	return e
}
func Fn9440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9721(m, 16863797, 16908058, 310, 16793370)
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
	Fn9199(m, I, G, K, J, 213, H)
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
	cj = Fn9150(m, N, 24, 4)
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
func Fn9546(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9160(m, n, I, p)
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
	aS = Fn9290(m, h, 114, ae-3)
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
	aT = Fn9290(m, ag, 114, af-3-ag)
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
	aX = Fn9290(m, ah, 32, aW)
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
	aZ = Fn9290(m, x, 32, ah+aW-x)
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
func Fn9690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[20])) = f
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
	Fn9846(m, i, 1000000000, bf, w, bf)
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
	Fn9846(m, j, 1000000000, bz, r, bz)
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
